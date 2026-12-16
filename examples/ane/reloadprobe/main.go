//go:build darwin

// Command reloadprobe tests Orion-style on-disk weight-file reloading on
// disposable temp directories against fresh ANE compilation and
// x/ane/dynamicmatmul input-backed weights.
//
// It runs three experiments:
//  1. Weight-file reload correctness: unloads an ANEInMemoryModel, patches its
//     weight blob on disk, reloads without recompiling, and checks whether the
//     output actually changes to match a float64 CPU oracle for the new weights.
//  2. Corrupted write handling and recovery: writes a truncated/corrupted blob
//     to the disposable staging directory, observes load/eval behavior, then
//     atomically restores valid weights and verifies recovery against the oracle.
//  3. End-to-end latency comparison (including blob encoding, file I/O, packing,
//     and evaluation) across weight-file reload, fresh compile, and
//     x/ane/dynamicmatmul.
//
//	go run ./examples/ane/reloadprobe
//	go run ./examples/ane/reloadprobe -dim 64 -batch 32 -iters 5
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/private/appleneuralengine"
	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/dynamicmatmul"
	"github.com/tmc/apple/x/ane/mil"
	"github.com/tmc/apple/x/ane/telemetry"
)

const defaultQoS = uint32(21)

func main() {
	log.SetFlags(0)
	dim := flag.Int("dim", 64, "matrix width (inDim == outDim)")
	batch := flag.Int("batch", 32, "batch/spatial dimension")
	iters := flag.Int("iters", 5, "timed iterations per arm (keep modest for ANE compile budget)")
	tol := flag.Float64("tol", 0.05, "max abs tolerance vs float64 CPU oracle (fp16)")
	flag.Parse()

	if *dim <= 0 || *batch <= 0 || *iters <= 0 {
		log.Fatalf("dim (%d), batch (%d), and iters (%d) must be positive", *dim, *batch, *iters)
	}
	if err := run(*dim, *batch, *iters, *tol); err != nil {
		log.Fatal(err)
	}
}

func run(dim, batch, iters int, tol float64) error {
	info, err := ane.Probe()
	if err != nil {
		return fmt.Errorf("ane probe: %w", err)
	}
	fmt.Printf("placement: product=%q arch=%q hasANE=%v cores=%d isVM=%v\n",
		info.Product, info.Architecture, info.HasANE, info.NumCores, info.IsVM)
	if !info.HasANE {
		return fmt.Errorf("CPU_FALLBACK: host reports no ANE hardware")
	}

	client, err := ane.Open()
	if err != nil {
		return fmt.Errorf("ane open: %w", err)
	}
	defer client.Close()

	ci := telemetry.ProbeClientInfo(client)
	fmt.Printf("ane client: arch=%q cores=%d numANEs=%d\n", ci.ArchitectureStr, ci.NumCores, ci.NumANEs)
	fmt.Printf("workload: y = x * W, batch=%d inDim=%d outDim=%d iters=%d\n\n", batch, dim, dim, iters)

	xRowMajor := makeInput(batch, dim)
	xCF := transposeRowToCF(xRowMajor, batch, dim)

	w1 := makeWeights(dim, dim, 0x1111)
	w2 := makeWeights(dim, dim, 0x2222)
	w3 := makeWeights(dim, dim, 0x3333)

	want1 := cpuMatmul(xRowMajor, w1, batch, dim, dim)
	want2 := cpuMatmul(xRowMajor, w2, batch, dim, dim)
	want3 := cpuMatmul(xRowMajor, w3, batch, dim, dim)
	if d := maxAbsDiff(want1, want2); d <= tol*10 {
		return fmt.Errorf("test setup error: W1 and W2 outputs too close (%.5f)", d)
	}

	milText := []byte(mil.GenConvFP16IO(dim, dim, batch))
	blob1, err := buildConvWeightBlob(w1, dim, dim)
	if err != nil {
		return err
	}
	blob2, err := buildConvWeightBlob(w2, dim, dim)
	if err != nil {
		return err
	}
	blob3, err := buildConvWeightBlob(w3, dim, dim)
	if err != nil {
		return err
	}

	// =========================================================================
	// Experiment A: Orion-style weight-file reload correctness
	// =========================================================================
	fmt.Println("=== Experiment A: Orion-style weight-file reload ===")
	m, err := client.Compile(ane.CompileOptions{
		ModelType:  ane.ModelTypeMIL,
		MILText:    milText,
		WeightBlob: blob1,
	})
	if err != nil {
		return fmt.Errorf("initial compile: %w", err)
	}
	defer m.Close()

	got1, err := evalConv(m, xCF, dim, batch)
	if err != nil {
		return fmt.Errorf("eval W1: %w", err)
	}
	d1 := maxAbsDiff(got1, want1)
	fmt.Printf("  initial W1 eval: max|diff vs W1|=%.5f (tol=%.5f)\n", d1, tol)
	if d1 > tol {
		return fmt.Errorf("initial W1 eval failed parity: %.5f > %.5f", d1, tol)
	}

	imm := appleneuralengine.ANEInMemoryModelFromID(objc.ID(m.InMemModelObjcID()))
	req := appleneuralengine.ANERequestFromID(objc.ID(m.RawRequest()))
	hexID := imm.HexStringIdentifier()
	if hexID == "" {
		return fmt.Errorf("ANEInMemoryModel returned empty hexStringIdentifier")
	}
	stagingDir := filepath.Join(os.TempDir(), hexID)
	files := listDirSummary(stagingDir)
	fmt.Printf("  disposable staging dir: %s\n", stagingDir)
	fmt.Printf("  staging contents: %s\n", strings.Join(files, ", "))

	weightPath := filepath.Join(stagingDir, "weights", "weight.bin")
	dataPath := filepath.Join(stagingDir, "data")
	_, dataExistsErr := os.Stat(dataPath)
	hasDataFile := dataExistsErr == nil

	// Snapshot all non-weight files in stagingDir before unload so we can
	// observe whether UnloadWithQoSError deletes stagingDir and restore
	// compiled artifacts (model.mil, net.plist, etc.) if it does.
	snapshot, err := snapshotStagingDir(stagingDir, "weights/weight.bin")
	if err != nil {
		return fmt.Errorf("snapshot staging dir: %w", err)
	}

	// Subtest A1: Unload, patch weights/weight.bin only, reload without compile.
	patchDataToo := false
	reloadSupported := true
	reloadedA1, unloadRemovedDir, err := reloadWithBlob(imm, req, stagingDir, snapshot, weightPath, "", blob2)
	if unloadRemovedDir {
		fmt.Println("  finding: UnloadWithQoSError removed the staging directory; recreated stagingDir + restored snapshot (model.mil, net.plist) before reload")
	} else {
		fmt.Println("  finding: staging directory persisted across UnloadWithQoSError")
	}
	reloadChangesOutput := false
	if err != nil {
		reloadSupported = false
		fmt.Printf("  A1 (patch weights/weight.bin only): reload FAILED (%v)\n", err)
	} else {
		gotA1, err := evalConv(m, xCF, dim, batch)
		if err != nil {
			return fmt.Errorf("eval A1: %w", err)
		}
		dA1vsW2 := maxAbsDiff(gotA1, want2)
		dA1vsW1 := maxAbsDiff(gotA1, want1)
		fmt.Printf("  A1 (patch weights/weight.bin only, %v): max|diff vs W2|=%.5f  max|diff vs W1|=%.5f\n",
			reloadedA1, dA1vsW2, dA1vsW1)

		reloadChangesOutput = dA1vsW2 <= tol
		if reloadChangesOutput {
			fmt.Println("  A1 verdict: OUTPUT CHANGED to match W2 (weights/weight.bin is live on reload)")
		} else if dA1vsW1 <= tol {
			fmt.Println("  A1 verdict: STALE (output still matches W1; weights/weight.bin alone was ignored)")
		} else {
			fmt.Println("  A1 verdict: MISMATCH (output matches neither W1 nor W2)")
		}
	}

	// Subtest A2: If A1 did not update and staging dir has a top-level "data"
	// file (as Orion's delta patcher writes), test patching both files.
	if reloadSupported && !reloadChangesOutput && hasDataFile {
		if _, _, err := reloadWithBlob(imm, req, stagingDir, snapshot, weightPath, dataPath, blob2); err != nil {
			fmt.Printf("  A2 (patch weights/weight.bin + data): reload error: %v\n", err)
		} else {
			gotA2, err := evalConv(m, xCF, dim, batch)
			if err != nil {
				return fmt.Errorf("eval A2: %w", err)
			}
			dA2vsW2 := maxAbsDiff(gotA2, want2)
			dA2vsW1 := maxAbsDiff(gotA2, want1)
			fmt.Printf("  A2 (patch weights/weight.bin + data): max|diff vs W2|=%.5f  max|diff vs W1|=%.5f\n",
				dA2vsW2, dA2vsW1)
			if dA2vsW2 <= tol {
				reloadChangesOutput = true
				patchDataToo = true
				fmt.Println("  A2 verdict: OUTPUT CHANGED to match W2 (patching data file is required)")
			} else if dA2vsW1 <= tol {
				fmt.Println("  A2 verdict: STALE (aned served cached compiled program; on-disk patch ignored without recompile)")
			} else {
				fmt.Println("  A2 verdict: MISMATCH (output matches neither W1 nor W2)")
			}
		}
	}

	// =========================================================================
	// Experiment B: Failed/corrupted write handling and recovery
	// =========================================================================
	fmt.Println("\n=== Experiment B: Corrupted write handling and recovery ===")
	corruptBlob := []byte{
		0xDE, 0xAD, 0xFA, 0x11, 0x00, 0x00, 0x00, 0x00,
		0xFF, 0xFF, 0xFF, 0xFF, 0x13, 0x37, 0xBA, 0xAD,
	}
	corruptDataTarget := ""
	if patchDataToo {
		corruptDataTarget = dataPath
	}
	_, _, corruptLoadErr := reloadWithBlob(imm, req, stagingDir, snapshot, weightPath, corruptDataTarget, corruptBlob)
	if corruptLoadErr != nil {
		fmt.Printf("  corrupted blob reload: REJECTED at load (%v)\n", corruptLoadErr)
	} else {
		gotCorrupt, evalErr := evalConv(m, xCF, dim, batch)
		if evalErr != nil {
			fmt.Printf("  corrupted blob reload: load succeeded, REJECTED at eval (%v)\n", evalErr)
		} else {
			dCvsW2 := maxAbsDiff(gotCorrupt, want2)
			dCvsW1 := maxAbsDiff(gotCorrupt, want1)
			fmt.Printf("  corrupted blob reload: load+eval succeeded (max|diff vs W2|=%.5f, vs W1|=%.5f — cached program likely served)\n",
				dCvsW2, dCvsW1)
		}
	}

	// Recovery: atomically write valid W3 and verify we can recover cleanly.
	recoveredVia := "reload"
	if _, _, err := reloadWithBlob(imm, req, stagingDir, snapshot, weightPath, corruptDataTarget, blob3); err != nil {
		fmt.Printf("  recovery via reload failed (%v); falling back to fresh compile\n", err)
		recoveredVia = "fresh-compile"
	} else {
		gotRec, err := evalConv(m, xCF, dim, batch)
		if err != nil || maxAbsDiff(gotRec, want3) > tol {
			if err != nil {
				fmt.Printf("  recovery reload eval error (%v); verifying fresh-compile recovery\n", err)
			} else {
				fmt.Printf("  recovery reload output did not match W3 (max|diff|=%.5f); verifying fresh-compile recovery\n",
					maxAbsDiff(gotRec, want3))
			}
			recoveredVia = "fresh-compile"
		} else {
			fmt.Printf("  recovery via atomic reload: PASS (max|diff vs W3|=%.5f <= %.5f)\n",
				maxAbsDiff(gotRec, want3), tol)
		}
	}
	if recoveredVia == "fresh-compile" {
		mRec, err := client.Compile(ane.CompileOptions{
			ModelType:  ane.ModelTypeMIL,
			MILText:    milText,
			WeightBlob: blob3,
		})
		if err != nil {
			return fmt.Errorf("fresh-compile recovery failed: %w", err)
		}
		gotRec, evalErr := evalConv(mRec, xCF, dim, batch)
		mRec.Close()
		if evalErr != nil {
			return fmt.Errorf("fresh-compile recovery eval: %w", evalErr)
		}
		dRec := maxAbsDiff(gotRec, want3)
		if dRec > tol {
			return fmt.Errorf("fresh-compile recovery parity failed: %.5f > %.5f", dRec, tol)
		}
		fmt.Printf("  recovery via fresh compile: PASS (max|diff vs W3|=%.5f <= %.5f)\n", dRec, tol)
	}

	// =========================================================================
	// Experiment C: End-to-end latency comparison
	// =========================================================================
	fmt.Printf("\n=== Experiment C: End-to-end latency (%d iterations, includes I/O + packing + eval) ===\n", iters)

	iterWeights := make([][]float32, iters)
	iterOracles := make([][]float32, iters)
	for i := 0; i < iters; i++ {
		iterWeights[i] = makeWeights(dim, dim, uint64(0x5000+i))
		iterOracles[i] = cpuMatmul(xRowMajor, iterWeights[i], batch, dim, dim)
	}

	// Arm 1: Orion-style weight-file reload (unload + restore/patch + reload + eval).
	reloadDurs := make([]time.Duration, 0, iters)
	reloadMatches := 0
	var reloadArmErr error
	if reloadSupported {
		for i := 0; i < iters; i++ {
			t0 := time.Now()
			blob, err := buildConvWeightBlob(iterWeights[i], dim, dim)
			if err != nil {
				return err
			}
			if _, _, err := reloadWithBlob(imm, req, stagingDir, snapshot, weightPath, corruptDataTarget, blob); err != nil {
				reloadArmErr = fmt.Errorf("iter %d: %w", i, err)
				break
			}
			got, err := evalConv(m, xCF, dim, batch)
			if err != nil {
				reloadArmErr = fmt.Errorf("eval iter %d: %w", i, err)
				break
			}
			reloadDurs = append(reloadDurs, time.Since(t0))
			if maxAbsDiff(got, iterOracles[i]) <= tol {
				reloadMatches++
			}
		}
	} else {
		reloadArmErr = fmt.Errorf("reload without recompile unsupported on this host (failed in Experiment A)")
	}

	// Arm 2: Fresh compile per weight update (encode + compile + load + eval + close).
	freshDurs := make([]time.Duration, 0, iters)
	freshMatches := 0
	for i := 0; i < iters; i++ {
		t0 := time.Now()
		blob, err := buildConvWeightBlob(iterWeights[i], dim, dim)
		if err != nil {
			return err
		}
		mf, err := client.Compile(ane.CompileOptions{
			ModelType:  ane.ModelTypeMIL,
			MILText:    milText,
			WeightBlob: blob,
		})
		if err != nil {
			return fmt.Errorf("arm2 fresh compile iter %d: %w", i, err)
		}
		got, evalErr := evalConv(mf, xCF, dim, batch)
		closeErr := mf.Close()
		if evalErr != nil {
			return fmt.Errorf("arm2 eval iter %d: %w", i, evalErr)
		}
		if closeErr != nil {
			return fmt.Errorf("arm2 close iter %d: %w", i, closeErr)
		}
		freshDurs = append(freshDurs, time.Since(t0))
		if maxAbsDiff(got, iterOracles[i]) <= tol {
			freshMatches++
		}
	}

	// Arm 3: x/ane/dynamicmatmul (one-time compile, then input-backed weights per eval).
	dynCompileStart := time.Now()
	dynExec, err := dynamicmatmul.New(batch, dim, dim, dynamicmatmul.Options{QoS: defaultQoS})
	if err != nil {
		return fmt.Errorf("arm3 dynamicmatmul.New: %w", err)
	}
	defer dynExec.Close()
	dynCompileDur := time.Since(dynCompileStart)

	dynDurs := make([]time.Duration, 0, iters)
	dynMatches := 0
	for i := 0; i < iters; i++ {
		t0 := time.Now()
		got, err := dynExec.Eval(xRowMajor, iterWeights[i])
		if err != nil {
			return fmt.Errorf("arm3 dynamicmatmul eval iter %d: %w", i, err)
		}
		dynDurs = append(dynDurs, time.Since(t0))
		if maxAbsDiff(got, iterOracles[i]) <= tol {
			dynMatches++
		}
	}

	medFresh := medianDur(freshDurs)
	medDyn := medianDur(dynDurs)

	if reloadArmErr != nil {
		fmt.Printf("  Arm 1 (weight-file reload):  FAILED (%v)\n", reloadArmErr)
	} else {
		medReload := medianDur(reloadDurs)
		fmt.Printf("  Arm 1 (weight-file reload):  p50=%v  p95=%v  oracle_match=%d/%d  (effective=%v)\n",
			medReload, p95Dur(reloadDurs), reloadMatches, iters, reloadChangesOutput)
	}
	fmt.Printf("  Arm 2 (fresh compile):       p50=%v  p95=%v  oracle_match=%d/%d\n",
		medFresh, p95Dur(freshDurs), freshMatches, iters)
	fmt.Printf("  Arm 3 (dynamicmatmul):       p50=%v  p95=%v  oracle_match=%d/%d  (one-time compile=%v)\n",
		medDyn, p95Dur(dynDurs), dynMatches, iters, dynCompileDur)
	if medDyn > 0 {
		if reloadArmErr == nil {
			medReload := medianDur(reloadDurs)
			fmt.Printf("  speedup: dynamicmatmul is %.1fx faster than fresh compile, %.1fx faster than weight-file reload\n",
				float64(medFresh)/float64(medDyn), float64(medReload)/float64(medDyn))
		} else {
			fmt.Printf("  speedup: dynamicmatmul is %.1fx faster than fresh compile\n",
				float64(medFresh)/float64(medDyn))
		}
	}
	if freshMatches != iters {
		return fmt.Errorf("fresh compile arm failed oracle parity (%d/%d)", freshMatches, iters)
	}
	if dynMatches != iters {
		return fmt.Errorf("dynamicmatmul arm failed oracle parity (%d/%d)", dynMatches, iters)
	}
	return nil
}

// snapshotStagingDir reads all files under root except skipRel (slash-separated)
// so compiled artifacts (model.mil, net.plist, etc.) can be restored if
// UnloadWithQoSError deletes the staging directory.
func snapshotStagingDir(root, skipRel string) (map[string][]byte, error) {
	snap := make(map[string][]byte)
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if relSlash == skipRel {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		snap[relSlash] = data
		return nil
	})
	return snap, err
}

// reloadWithBlob unmaps and unloads imm, checks whether unload removed
// stagingDir (restoring snapshot files if so), atomically replaces weightPath
// (and optional dataPath) on disk, then reloads and remaps IOSurfaces without
// recompiling.
func reloadWithBlob(
	imm appleneuralengine.ANEInMemoryModel,
	req appleneuralengine.ANERequest,
	stagingDir string,
	snapshot map[string][]byte,
	weightPath, dataPath string,
	blob []byte,
) (time.Duration, bool, error) {
	pool := foundation.NewNSAutoreleasePool()
	defer pool.Drain()

	start := time.Now()
	imm.UnmapIOSurfacesWithRequest(req)
	_, _ = imm.UnloadWithQoSError(defaultQoS)

	_, dirErr := os.Stat(stagingDir)
	_, wDirErr := os.Stat(filepath.Dir(weightPath))
	removedDir := os.IsNotExist(dirErr) || os.IsNotExist(wDirErr)
	if removedDir {
		for relSlash, data := range snapshot {
			dst := filepath.Join(stagingDir, filepath.FromSlash(relSlash))
			if err := atomicWriteFile(dst, data); err != nil {
				return 0, true, fmt.Errorf("restore %s: %w", relSlash, err)
			}
		}
	}

	if err := atomicWriteFile(weightPath, blob); err != nil {
		return 0, removedDir, fmt.Errorf("write %s: %w", weightPath, err)
	}
	if dataPath != "" {
		if err := atomicWriteFile(dataPath, blob); err != nil {
			return 0, removedDir, fmt.Errorf("write %s: %w", dataPath, err)
		}
	}

	emptyOpts := foundation.NewNSMutableDictionary()
	ok, err := imm.LoadWithQoSOptionsError(defaultQoS, emptyOpts)
	if err != nil || !ok {
		return time.Since(start), removedDir, fmt.Errorf("load after weight patch failed (ok=%v): %w", ok, err)
	}
	ok, err = imm.MapIOSurfacesWithRequestCacheInferenceError(req, true)
	if err != nil || !ok {
		ok, err = imm.MapIOSurfacesWithRequestCacheInferenceError(req, false)
		if err != nil || !ok {
			return time.Since(start), removedDir, fmt.Errorf("remap IOSurfaces failed (ok=%v): %w", ok, err)
		}
	}
	return time.Since(start), removedDir, nil
}

func atomicWriteFile(target string, data []byte) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".patch-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func listDirSummary(root string) []string {
	var out []string
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || p == root {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() {
			out = append(out, rel+"/")
			return nil
		}
		if fi, err := d.Info(); err == nil {
			out = append(out, fmt.Sprintf("%s(%dB)", rel, fi.Size()))
		} else {
			out = append(out, rel)
		}
		return nil
	})
	return out
}

func evalConv(m *ane.Model, xCF []float32, dim, batch int) ([]float32, error) {
	if err := m.WriteInputFP16(0, xCF); err != nil {
		return nil, fmt.Errorf("write input: %w", err)
	}
	if err := m.Eval(); err != nil {
		return nil, fmt.Errorf("eval: %w", err)
	}
	yCF := make([]float32, dim*batch)
	if err := m.ReadOutputFP16(0, yCF); err != nil {
		return nil, fmt.Errorf("read output: %w", err)
	}
	return transposeCFToRow(yCF, dim, batch), nil
}

// buildConvWeightBlob transposes row-major [inDim, outDim] weights into OIHW
// [outDim, inDim, 1, 1] layout and encodes a MIL Blob Storage v2 weight file.
func buildConvWeightBlob(w []float32, inDim, outDim int) ([]byte, error) {
	oihw := make([]float32, outDim*inDim)
	for j := 0; j < outDim; j++ {
		for k := 0; k < inDim; k++ {
			oihw[j*inDim+k] = w[k*outDim+j]
		}
	}
	return mil.BuildWeightBlob(oihw, outDim, inDim)
}

func makeInput(batch, dim int) []float32 {
	x := make([]float32, batch*dim)
	for i := range x {
		x[i] = float32(0.5 * math.Sin(float64(i)*0.17+0.3))
	}
	return x
}

func makeWeights(inDim, outDim int, seed uint64) []float32 {
	scale := float32(1.0 / math.Sqrt(float64(inDim)))
	w := make([]float32, inDim*outDim)
	s := seed
	for i := range w {
		s += 0x9e3779b97f4a7c15
		z := s
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		z = z ^ (z >> 31)
		u := float64(z>>11)*(1.0/float64(1<<53))*2.0 - 1.0
		w[i] = float32(u) * scale
	}
	return w
}

func transposeRowToCF(x []float32, batch, dim int) []float32 {
	out := make([]float32, dim*batch)
	for b := 0; b < batch; b++ {
		for c := 0; c < dim; c++ {
			out[c*batch+b] = x[b*dim+c]
		}
	}
	return out
}

func transposeCFToRow(yCF []float32, dim, batch int) []float32 {
	out := make([]float32, batch*dim)
	for b := 0; b < batch; b++ {
		for c := 0; c < dim; c++ {
			out[b*dim+c] = yCF[c*batch+b]
		}
	}
	return out
}

func cpuMatmul(x, w []float32, batch, inDim, outDim int) []float32 {
	y := make([]float32, batch*outDim)
	for b := 0; b < batch; b++ {
		for j := 0; j < outDim; j++ {
			var acc float64
			for k := 0; k < inDim; k++ {
				acc += float64(x[b*inDim+k]) * float64(w[k*outDim+j])
			}
			y[b*outDim+j] = float32(acc)
		}
	}
	return y
}

func maxAbsDiff(a, b []float32) float64 {
	var worst float64
	for i := range a {
		d := math.Abs(float64(a[i]) - float64(b[i]))
		if d > worst {
			worst = d
		}
	}
	return worst
}

func medianDur(d []time.Duration) time.Duration {
	if len(d) == 0 {
		return 0
	}
	cp := slices.Clone(d)
	slices.Sort(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid]
	}
	return (cp[mid-1] + cp[mid]) / 2
}

func p95Dur(d []time.Duration) time.Duration {
	if len(d) == 0 {
		return 0
	}
	cp := slices.Clone(d)
	slices.Sort(cp)
	idx := int(math.Ceil(0.95*float64(len(cp)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	return cp[idx]
}
