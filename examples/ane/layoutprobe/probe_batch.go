//go:build darwin

package main

import (
	"fmt"
	"math"
	"time"

	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/mil"
)

type batchCheckResult struct {
	Name            string        `json:"name"`
	ActiveLanes     int           `json:"active_lanes"`
	LaneIndices     []int         `json:"lane_indices,omitempty"`
	OracleParity    parityMetrics `json:"oracle_parity"`
	MaxDiffVsIndiv  float64       `json:"max_diff_vs_indiv"`
	PaddingLeakDiff float64       `json:"padding_leak_diff,omitempty"`
	OK              bool          `json:"ok"`
}

type multiSurfaceResult struct {
	PlanAParity     parityMetrics `json:"plan_a_parity"`
	PlanBParity     parityMetrics `json:"plan_b_parity"`
	PlanAReuseDiff  float64       `json:"plan_a_reuse_diff"`
	IsolatedFromB   bool          `json:"isolated_from_b"`
	OK              bool          `json:"ok"`
}

type batchReport struct {
	Dim                   int                `json:"dim"`
	Spatial               int                `json:"spatial"`
	BatchSize             int                `json:"batch_size"`
	IndivOracleParity     parityMetrics      `json:"indiv_oracle_parity"`
	Checks                []batchCheckResult `json:"checks"`
	MultiSurface          multiSurfaceResult `json:"multi_surface"`
	SingleReqE2EUS        float64            `json:"single_req_e2e_us"`
	SingleReqEvalOnlyUS   float64            `json:"single_req_eval_only_us"`
	BatchedCallE2EUS      float64            `json:"batched_call_e2e_us"`
	BatchedCallEvalOnlyUS float64            `json:"batched_call_eval_only_us"`
	SingleThroughputVPS   float64            `json:"single_throughput_vec_per_s"`
	BatchedThroughputVPS  float64            `json:"batched_throughput_vec_per_s"`
	ThroughputSpeedup     float64            `json:"throughput_speedup"`
	LatencyRatio          float64            `json:"latency_ratio"`
	OK                    bool               `json:"ok"`
}

func runBatchProbe(c *ane.Client, cfg probeConfig) (*batchReport, error) {
	dim := cfg.dim
	spatial := cfg.spatial
	batch := cfg.batchSize
	if batch < 4 {
		batch = 4
	}
	if batch > spatial {
		batch = spatial
	}

	w := randomSlice(dim*dim, 1.0/math.Sqrt(float64(dim)), uint64(cfg.seed)+201)
	wBlob, err := mil.BuildWeightBlob(w, dim, dim)
	if err != nil {
		return nil, fmt.Errorf("batch weight blob: %w", err)
	}

	m, err := c.Compile(ane.CompileOptions{
		ModelType: ane.ModelTypeMIL,
		MILText:   []byte(genConvFP16(dim, dim, spatial)),
		WeightFiles: []ane.WeightFile{
			{Path: "@model_path/weights/weight.bin", Blob: wBlob},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("batch compile: %w", err)
	}
	defer m.Close()

	// Create K distinct input vectors with distinct seeds and scales.
	vecs := make([][]float32, batch)
	oracles := make([][]float64, batch)
	for b := range batch {
		scale := 0.5 + 0.15*float64(b)
		vecs[b] = randomSlice(dim, scale, uint64(cfg.seed)+uint64(b*97+13))
		oracles[b] = cpuProject(vecs[b], w, dim, dim, 1)
	}

	// Baseline: individual ANE evaluations (each vector alone in lane 0).
	indivOuts := make([][]float32, batch)
	packed := make([]float32, dim*spatial)
	rawOut := make([]float32, dim*spatial)
	var indivAllGot []float32
	var indivAllWant []float64
	for b := range batch {
		packLanes(packed, dim, spatial, [][]float32{vecs[b]}, []int{0}, false)
		if err := m.WriteInputFP16(0, packed); err != nil {
			return nil, fmt.Errorf("batch indiv[%d] write: %w", b, err)
		}
		if err := m.Eval(); err != nil {
			return nil, fmt.Errorf("batch indiv[%d] eval: %w", b, err)
		}
		if err := m.ReadOutputFP16(0, rawOut); err != nil {
			return nil, fmt.Errorf("batch indiv[%d] read: %w", b, err)
		}
		indivOuts[b] = extractLane(rawOut, dim, spatial, 0)
		indivAllGot = append(indivAllGot, indivOuts[b]...)
		indivAllWant = append(indivAllWant, oracles[b]...)
	}
	indivParity := compareOracle(indivAllGot, indivAllWant)

	rep := &batchReport{
		Dim:               dim,
		Spatial:           spatial,
		BatchSize:         batch,
		IndivOracleParity: indivParity,
	}

	// Sub-check 2a: distinct rows packed in lanes [0..batch-1] with poison padding.
	contiguousLanes := make([]int, batch)
	for i := range batch {
		contiguousLanes[i] = i
	}
	packLanes(packed, dim, spatial, vecs, contiguousLanes, true)
	gotContig, err := evalModelOnce(m, packed, dim*spatial)
	if err != nil {
		return nil, fmt.Errorf("batch distinct_rows: %w", err)
	}
	chkDistinct := checkBatchedLanes("distinct_rows_poison_pad", gotContig, dim, spatial, contiguousLanes, indivOuts, oracles)
	rep.Checks = append(rep.Checks, chkDistinct)

	// Sub-check 2b: partially filled batch (P = 3) with zero vs poison padding.
	partialN := min(3, batch-1)
	partialLanes := make([]int, partialN)
	for i := range partialN {
		partialLanes[i] = i
	}
	packLanes(packed, dim, spatial, vecs[:partialN], partialLanes, false)
	gotPartialZero, err := evalModelOnce(m, packed, dim*spatial)
	if err != nil {
		return nil, fmt.Errorf("batch partial_zero: %w", err)
	}
	packLanes(packed, dim, spatial, vecs[:partialN], partialLanes, true)
	gotPartialPoison, err := evalModelOnce(m, packed, dim*spatial)
	if err != nil {
		return nil, fmt.Errorf("batch partial_poison: %w", err)
	}
	chkPartial := checkBatchedLanes("partial_batch_poison_pad", gotPartialPoison, dim, spatial, partialLanes, indivOuts[:partialN], oracles[:partialN])
	var leakDiff float64
	for _, lane := range partialLanes {
		a := extractLane(gotPartialZero, dim, spatial, lane)
		b := extractLane(gotPartialPoison, dim, spatial, lane)
		d := maxAbsDiffF32(a, b)
		if d < 0 {
			leakDiff = -1
			break
		}
		if d > leakDiff {
			leakDiff = d
		}
	}
	chkPartial.PaddingLeakDiff = leakDiff
	chkPartial.OK = chkPartial.OK && leakDiff >= 0 && leakDiff <= 1e-4
	rep.Checks = append(rep.Checks, chkPartial)

	// Sub-check 2c: reordered non-contiguous lanes spanning the full width.
	permLanes := buildPermutedLanes(batch, spatial)
	packLanes(packed, dim, spatial, vecs, permLanes, true)
	gotPerm, err := evalModelOnce(m, packed, dim*spatial)
	if err != nil {
		return nil, fmt.Errorf("batch reordered_lanes: %w", err)
	}
	chkPerm := checkBatchedLanes("reordered_lanes_poison_pad", gotPerm, dim, spatial, permLanes, indivOuts, oracles)
	rep.Checks = append(rep.Checks, chkPerm)

	// Sub-check 2d: multi-surface reuse via ane.NewMultiSurfaceEvalPlan.
	msRes, err := runMultiSurfaceReuse(m, dim, spatial, vecs, oracles)
	if err != nil {
		return nil, fmt.Errorf("batch multi_surface_reuse: %w", err)
	}
	rep.MultiSurface = msRes

	// Timing: single-request latency vs batched throughput (reported separately).
	singleE2E, singleEval, err := benchBatchPath(m, dim, spatial, vecs[:1], []int{0}, cfg.warmup, cfg.iters)
	if err != nil {
		return nil, fmt.Errorf("bench single: %w", err)
	}
	batchedE2E, batchedEval, err := benchBatchPath(m, dim, spatial, vecs, contiguousLanes, cfg.warmup, cfg.iters)
	if err != nil {
		return nil, fmt.Errorf("bench batched: %w", err)
	}

	rep.SingleReqE2EUS = singleE2E
	rep.SingleReqEvalOnlyUS = singleEval
	rep.BatchedCallE2EUS = batchedE2E
	rep.BatchedCallEvalOnlyUS = batchedEval
	if singleE2E > 0 {
		rep.SingleThroughputVPS = 1e6 / singleE2E
	}
	if batchedE2E > 0 {
		rep.BatchedThroughputVPS = float64(batch) * 1e6 / batchedE2E
	}
	if rep.SingleThroughputVPS > 0 {
		rep.ThroughputSpeedup = rep.BatchedThroughputVPS / rep.SingleThroughputVPS
	}
	if singleE2E > 0 {
		rep.LatencyRatio = batchedE2E / singleE2E
	}

	rep.OK = rep.IndivOracleParity.OK && rep.MultiSurface.OK
	for _, chk := range rep.Checks {
		if !chk.OK {
			rep.OK = false
		}
	}
	if !rep.OK {
		return rep, fmt.Errorf("batch probe verification failed")
	}
	return rep, nil
}

func runMultiSurfaceReuse(m *ane.Model, dim, spatial int, vecs [][]float32, oracles [][]float64) (multiSurfaceResult, error) {
	inL := m.InputLayout(0)
	outL := m.OutputLayout(0)

	inA, relInA, err := allocFP16Surface(inL)
	if err != nil {
		return multiSurfaceResult{}, err
	}
	defer relInA()
	outA, relOutA, err := allocFP16Surface(outL)
	if err != nil {
		return multiSurfaceResult{}, err
	}
	defer relOutA()
	inB, relInB, err := allocFP16Surface(inL)
	if err != nil {
		return multiSurfaceResult{}, err
	}
	defer relInB()
	outB, relOutB, err := allocFP16Surface(outL)
	if err != nil {
		return multiSurfaceResult{}, err
	}
	defer relOutB()

	cfgPlan := ane.DefaultMultiSurfaceEvalPlanConfig()
	planA, err := ane.NewMultiSurfaceEvalPlan(
		m,
		[]ane.SurfaceBinding{{Surface: inA, SymbolIndex: m.InputSymbolIndex(0)}},
		[]ane.SurfaceBinding{{Surface: outA, SymbolIndex: m.OutputSymbolIndex(0)}},
		cfgPlan,
	)
	if err != nil {
		return multiSurfaceResult{}, fmt.Errorf("create plan A: %w", err)
	}
	defer planA.Close()

	planB, err := ane.NewMultiSurfaceEvalPlan(
		m,
		[]ane.SurfaceBinding{{Surface: inB, SymbolIndex: m.InputSymbolIndex(0)}},
		[]ane.SurfaceBinding{{Surface: outB, SymbolIndex: m.OutputSymbolIndex(0)}},
		cfgPlan,
	)
	if err != nil {
		return multiSurfaceResult{}, fmt.Errorf("create plan B: %w", err)
	}
	defer planB.Close()

	half := len(vecs) / 2
	lanesA := make([]int, half)
	for i := range half {
		lanesA[i] = i
	}
	lanesB := make([]int, len(vecs)-half)
	for i := range lanesB {
		lanesB[i] = i
	}

	bufA := make([]float32, dim*spatial)
	bufB := make([]float32, dim*spatial)
	packLanes(bufA, dim, spatial, vecs[:half], lanesA, true)
	packLanes(bufB, dim, spatial, vecs[half:], lanesB, true)

	if err := writeSurfaceFP16(inA, inL, bufA); err != nil {
		return multiSurfaceResult{}, err
	}
	if err := writeSurfaceFP16(inB, inL, bufB); err != nil {
		return multiSurfaceResult{}, err
	}

	// Eval plan A, then plan B, then verify outA was untouched by plan B,
	// then re-eval plan A to verify plan reuse.
	if err := planA.Eval(); err != nil {
		return multiSurfaceResult{}, fmt.Errorf("eval plan A (1st): %w", err)
	}
	gotA1 := make([]float32, dim*spatial)
	if err := readSurfaceFP16(outA, outL, gotA1); err != nil {
		return multiSurfaceResult{}, err
	}

	if err := planB.Eval(); err != nil {
		return multiSurfaceResult{}, fmt.Errorf("eval plan B: %w", err)
	}
	gotB := make([]float32, dim*spatial)
	if err := readSurfaceFP16(outB, outL, gotB); err != nil {
		return multiSurfaceResult{}, err
	}
	gotAAfterB := make([]float32, dim*spatial)
	if err := readSurfaceFP16(outA, outL, gotAAfterB); err != nil {
		return multiSurfaceResult{}, err
	}
	isolated := maxAbsDiffF32(gotA1, gotAAfterB) == 0

	if err := planA.Eval(); err != nil {
		return multiSurfaceResult{}, fmt.Errorf("eval plan A (reuse): %w", err)
	}
	gotA2 := make([]float32, dim*spatial)
	if err := readSurfaceFP16(outA, outL, gotA2); err != nil {
		return multiSurfaceResult{}, err
	}

	var aGot, bGot []float32
	var aWant, bWant []float64
	for i, lane := range lanesA {
		aGot = append(aGot, extractLane(gotA2, dim, spatial, lane)...)
		aWant = append(aWant, oracles[i]...)
	}
	for i, lane := range lanesB {
		bGot = append(bGot, extractLane(gotB, dim, spatial, lane)...)
		bWant = append(bWant, oracles[half+i]...)
	}

	pA := compareOracle(aGot, aWant)
	pB := compareOracle(bGot, bWant)
	reuseDiff := maxAbsDiffF32(gotA1, gotA2)
	return multiSurfaceResult{
		PlanAParity:    pA,
		PlanBParity:    pB,
		PlanAReuseDiff: reuseDiff,
		IsolatedFromB:  isolated,
		OK:             pA.OK && pB.OK && isolated && reuseDiff >= 0 && reuseDiff <= 1e-4,
	}, nil
}

func evalModelOnce(m *ane.Model, input []float32, outLen int) ([]float32, error) {
	if err := m.WriteInputFP16(0, input); err != nil {
		return nil, err
	}
	if err := m.Eval(); err != nil {
		return nil, err
	}
	out := make([]float32, outLen)
	if err := m.ReadOutputFP16(0, out); err != nil {
		return nil, err
	}
	return out, nil
}

func benchBatchPath(m *ane.Model, dim, spatial int, vecs [][]float32, lanes []int, warmup, iters int) (e2eUS, evalOnlyUS float64, err error) {
	packed := make([]float32, dim*spatial)
	rawOut := make([]float32, dim*spatial)
	unpacked := make([][]float32, len(lanes))
	for i := range unpacked {
		unpacked[i] = make([]float32, dim)
	}

	step := func() (time.Duration, time.Duration, error) {
		t0 := time.Now()
		packLanes(packed, dim, spatial, vecs, lanes, false)
		if err := m.WriteInputFP16(0, packed); err != nil {
			return 0, 0, err
		}
		tEval := time.Now()
		if err := m.Eval(); err != nil {
			return 0, 0, err
		}
		evalDur := time.Since(tEval)
		if err := m.ReadOutputFP16(0, rawOut); err != nil {
			return 0, 0, err
		}
		for i, lane := range lanes {
			for c := range dim {
				unpacked[i][c] = rawOut[c*spatial+lane]
			}
		}
		return time.Since(t0), evalDur, nil
	}

	for range warmup {
		if _, _, err := step(); err != nil {
			return 0, 0, err
		}
	}
	e2eSamples := make([]time.Duration, iters)
	evalSamples := make([]time.Duration, iters)
	for i := range iters {
		dE2E, dEval, err := step()
		if err != nil {
			return 0, 0, err
		}
		e2eSamples[i] = dE2E
		evalSamples[i] = dEval
	}
	return medianDurationUS(e2eSamples), medianDurationUS(evalSamples), nil
}

func packLanes(dst []float32, dim, spatial int, vecs [][]float32, lanes []int, poison bool) {
	if poison {
		for c := range dim {
			row := dst[c*spatial : (c+1)*spatial]
			for s := range spatial {
				if (c+s)%2 == 0 {
					row[s] = 7.5
				} else {
					row[s] = -6.25
				}
			}
		}
	} else {
		clear(dst)
	}
	for i, lane := range lanes {
		v := vecs[i]
		for c := range dim {
			dst[c*spatial+lane] = v[c]
		}
	}
}

func extractLane(raw []float32, dim, spatial, lane int) []float32 {
	out := make([]float32, dim)
	for c := range dim {
		out[c] = raw[c*spatial+lane]
	}
	return out
}

func checkBatchedLanes(name string, raw []float32, dim, spatial int, lanes []int, indivOuts [][]float32, oracles [][]float64) batchCheckResult {
	var allGot []float32
	var allWant []float64
	var maxVsIndiv float64
	for i, lane := range lanes {
		got := extractLane(raw, dim, spatial, lane)
		allGot = append(allGot, got...)
		allWant = append(allWant, oracles[i]...)
		d := maxAbsDiffF32(got, indivOuts[i])
		if d < 0 {
			maxVsIndiv = -1
			break
		}
		if d > maxVsIndiv {
			maxVsIndiv = d
		}
	}
	parity := compareOracle(allGot, allWant)
	return batchCheckResult{
		Name:           name,
		ActiveLanes:    len(lanes),
		LaneIndices:    append([]int(nil), lanes...),
		OracleParity:   parity,
		MaxDiffVsIndiv: maxVsIndiv,
		OK:             parity.OK && maxVsIndiv >= 0 && maxVsIndiv <= 1e-3,
	}
}

func buildPermutedLanes(batch, spatial int) []int {
	// Include lane 0, boundaries around spatial/2, and the final lane spatial-1.
	candidates := []int{spatial - 1, 0, spatial / 2, spatial/2 - 1, 3, spatial - 4, 7, 19, 11, 27, 15, 43}
	used := make([]bool, spatial)
	var lanes []int
	for _, c := range candidates {
		if len(lanes) == batch {
			break
		}
		if c >= 0 && c < spatial && !used[c] {
			used[c] = true
			lanes = append(lanes, c)
		}
	}
	for s := 0; s < spatial && len(lanes) < batch; s++ {
		if !used[s] {
			used[s] = true
			lanes = append(lanes, s)
		}
	}
	return lanes
}

func printBatchReport(rep *batchReport) {
	fmt.Printf("=== Mode 2: Width-Lane Batching & Multi-Surface Reuse (dim=%d, spatial=%d, batch=%d) ===\n",
		rep.Dim, rep.Spatial, rep.BatchSize)
	fmt.Printf("  individual evals vs CPU oracle: ok=%v max_err=%.5f tol=%.5f\n",
		rep.IndivOracleParity.OK, rep.IndivOracleParity.MaxAbsErr, rep.IndivOracleParity.Tolerance)
	for _, chk := range rep.Checks {
		extra := ""
		if chk.Name == "partial_batch_poison_pad" {
			extra = fmt.Sprintf(" pad_leak_diff=%.6f", chk.PaddingLeakDiff)
		}
		fmt.Printf("  %-26s ok=%-5v lanes=%d max_oracle_err=%.5f max_vs_indiv=%.6f%s\n",
			chk.Name, chk.OK, chk.ActiveLanes, chk.OracleParity.MaxAbsErr, chk.MaxDiffVsIndiv, extra)
	}
	fmt.Printf("  %-26s ok=%-5v planA_err=%.5f planB_err=%.5f reuse_diff=%.6f isolated=%v\n",
		"multi_surface_reuse", rep.MultiSurface.OK,
		rep.MultiSurface.PlanAParity.MaxAbsErr, rep.MultiSurface.PlanBParity.MaxAbsErr,
		rep.MultiSurface.PlanAReuseDiff, rep.MultiSurface.IsolatedFromB)
	fmt.Printf("  latency (single-request):   e2e=%.1f us  eval_only=%.1f us  throughput=%.0f vec/s\n",
		rep.SingleReqE2EUS, rep.SingleReqEvalOnlyUS, rep.SingleThroughputVPS)
	fmt.Printf("  latency (batched k=%d):      e2e=%.1f us  eval_only=%.1f us  throughput=%.0f vec/s\n",
		rep.BatchSize, rep.BatchedCallE2EUS, rep.BatchedCallEvalOnlyUS, rep.BatchedThroughputVPS)
	fmt.Printf("  batching tradeoff:          throughput_speedup=%.2fx  per_call_latency_ratio=%.2fx\n\n",
		rep.ThroughputSpeedup, rep.LatencyRatio)
}
