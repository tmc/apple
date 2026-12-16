//go:build darwin

package main

import (
	"fmt"
	"math"
	"time"

	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/mil"
)

type residualReport struct {
	Dim                  int           `json:"dim"`
	Hidden               int           `json:"hidden"`
	Spatial              int           `json:"spatial"`
	SplitParity          parityMetrics `json:"split_parity"`
	FusedParity          parityMetrics `json:"fused_parity"`
	FusedVsSplitDiff     float64       `json:"fused_vs_split_diff"`
	NoResMaxErr          float64       `json:"no_residual_max_err"`
	DoubleResMaxErr      float64       `json:"double_residual_max_err"`
	ResidualAddedOnceOK  bool          `json:"residual_added_once_ok"`
	WeightMutParity      parityMetrics `json:"weight_mutation_parity"`
	WeightMutDelta       float64       `json:"weight_mutation_delta"`
	WeightMutMaterialOK  bool          `json:"weight_mutation_material_ok"`
	SplitDispatches      int           `json:"split_dispatches"`
	FusedDispatches      int           `json:"fused_dispatches"`
	SplitE2EUS           float64       `json:"split_e2e_us"`
	FusedE2EUS           float64       `json:"fused_e2e_us"`
	E2ESpeedup           float64       `json:"e2e_speedup"`
	OK                   bool          `json:"ok"`
}

type chunkedFFNReport struct {
	Dim                   int           `json:"dim"`
	TotalHidden           int           `json:"total_hidden"`
	ChunkSize             int           `json:"chunk_size"`
	Chunks                []int         `json:"chunks"`
	HasNonDivisibleTail   bool          `json:"has_non_divisible_tail"`
	Spatial               int           `json:"spatial"`
	MonolithicParity      parityMetrics `json:"monolithic_parity"`
	ChunkedParity         parityMetrics `json:"chunked_parity"`
	ChunkedVsMonoDiff     float64       `json:"chunked_vs_monolithic_diff"`
	TailContributionDelta float64       `json:"tail_contribution_delta"`
	TailContributedOK     bool          `json:"tail_contributed_ok"`
	MonolithicDispatches  int           `json:"monolithic_dispatches"`
	ChunkedDispatches     int           `json:"chunked_dispatches"`
	MonolithicE2EUS       float64       `json:"monolithic_e2e_us"`
	ChunkedE2EUS          float64       `json:"chunked_e2e_us"`
	ChunkedEvalOnlyUS     float64       `json:"chunked_eval_only_us"`
	OK                    bool          `json:"ok"`
}

func runResidualProbe(c *ane.Client, cfg probeConfig) (*residualReport, error) {
	dim := cfg.dim
	hidden := dim * 2
	spatial := cfg.spatial

	// Scale weights like examples/ane/modelchain so FFN output and residual have
	// comparable magnitude (neither masks the other).
	inScale := 1.0 / math.Sqrt(float64(dim))
	downScale := 1.0 / math.Sqrt(float64(hidden))
	wg := randomSlice(hidden*dim, inScale, uint64(cfg.seed)+401)
	wu := randomSlice(hidden*dim, inScale, uint64(cfg.seed)+402)
	wd := randomSlice(dim*hidden, downScale, uint64(cfg.seed)+403)
	wdMut := randomSlice(dim*hidden, downScale, uint64(cfg.seed)+499)

	xNorm := randomSlice(dim*spatial, 1.0, uint64(cfg.seed)+404)
	xRes := randomSlice(dim*spatial, 0.8, uint64(cfg.seed)+405)

	bg, err := mil.BuildWeightBlob(wg, hidden, dim)
	if err != nil {
		return nil, fmt.Errorf("residual wg blob: %w", err)
	}
	bu, err := mil.BuildWeightBlob(wu, hidden, dim)
	if err != nil {
		return nil, fmt.Errorf("residual wu blob: %w", err)
	}
	bd, err := mil.BuildWeightBlob(wd, dim, hidden)
	if err != nil {
		return nil, fmt.Errorf("residual wd blob: %w", err)
	}
	bdMut, err := mil.BuildWeightBlob(wdMut, dim, hidden)
	if err != nil {
		return nil, fmt.Errorf("residual wdMut blob: %w", err)
	}

	// CPU float64 oracles: exact (1x residual), 0x residual, 2x residual, and mutated weights.
	ffnRef := cpuSwiGLUFFN(xNorm, wg, wu, wd, dim, hidden, spatial)
	want := make([]float64, dim*spatial)
	wantDoubleRes := make([]float64, dim*spatial)
	for i := range want {
		want[i] = float64(xRes[i]) + ffnRef[i]
		wantDoubleRes[i] = 2*float64(xRes[i]) + ffnRef[i]
	}

	ffnRefMut := cpuSwiGLUFFN(xNorm, wg, wu, wdMut, dim, hidden, spatial)
	wantMut := make([]float64, dim*spatial)
	for i := range wantMut {
		wantMut[i] = float64(xRes[i]) + ffnRefMut[i]
	}

	// Split path: ANE FFN + CPU residual add.
	mSplit, err := c.Compile(ane.CompileOptions{
		ModelType: ane.ModelTypeMIL,
		MILText:   []byte(genSwiGLUFFNFP16(dim, hidden, spatial)),
		WeightFiles: []ane.WeightFile{
			{Path: "@model_path/weights/wg.bin", Blob: bg},
			{Path: "@model_path/weights/wu.bin", Blob: bu},
			{Path: "@model_path/weights/wd.bin", Blob: bd},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("residual compile split: %w", err)
	}
	defer mSplit.Close()

	splitFFN, err := evalModelOnce(mSplit, xNorm, dim*spatial)
	if err != nil {
		return nil, fmt.Errorf("residual eval split: %w", err)
	}
	splitOut := make([]float32, dim*spatial)
	for i := range splitOut {
		splitOut[i] = xRes[i] + splitFFN[i]
	}

	// Fused path: single ANE dispatch taking (xnorm, xres).
	mFused, err := c.Compile(ane.CompileOptions{
		ModelType: ane.ModelTypeMIL,
		MILText:   []byte(genSwiGLUFFNResAddFP16(dim, hidden, spatial)),
		WeightFiles: []ane.WeightFile{
			{Path: "@model_path/weights/wg.bin", Blob: bg},
			{Path: "@model_path/weights/wu.bin", Blob: bu},
			{Path: "@model_path/weights/wd.bin", Blob: bd},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("residual compile fused: %w", err)
	}
	defer mFused.Close()

	idxNorm, err := findInputIndexByName(mFused, "xnorm")
	if err != nil {
		return nil, fmt.Errorf("residual fused input xnorm: %w", err)
	}
	idxRes, err := findInputIndexByName(mFused, "xres")
	if err != nil {
		return nil, fmt.Errorf("residual fused input xres: %w", err)
	}

	fusedOut, err := evalFusedResOnce(mFused, idxNorm, idxRes, xNorm, xRes)
	if err != nil {
		return nil, fmt.Errorf("residual eval fused: %w", err)
	}

	// Weight-mutation control: compile fused model with mutated Wd, run same inputs.
	mMut, err := c.Compile(ane.CompileOptions{
		ModelType: ane.ModelTypeMIL,
		MILText:   []byte(genSwiGLUFFNResAddFP16(dim, hidden, spatial)),
		WeightFiles: []ane.WeightFile{
			{Path: "@model_path/weights/wg.bin", Blob: bg},
			{Path: "@model_path/weights/wu.bin", Blob: bu},
			{Path: "@model_path/weights/wd.bin", Blob: bdMut},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("residual compile mutated: %w", err)
	}
	idxNormMut, err := findInputIndexByName(mMut, "xnorm")
	if err != nil {
		mMut.Close()
		return nil, fmt.Errorf("residual mutated input xnorm: %w", err)
	}
	idxResMut, err := findInputIndexByName(mMut, "xres")
	if err != nil {
		mMut.Close()
		return nil, fmt.Errorf("residual mutated input xres: %w", err)
	}
	mutOut, err := evalFusedResOnce(mMut, idxNormMut, idxResMut, xNorm, xRes)
	mMut.Close()
	if err != nil {
		return nil, fmt.Errorf("residual eval mutated: %w", err)
	}

	splitParity := compareOracle(splitOut, want)
	fusedParity := compareOracle(fusedOut, want)
	noResParity := compareOracle(fusedOut, ffnRef)
	doubleResParity := compareOracle(fusedOut, wantDoubleRes)
	mutParity := compareOracle(mutOut, wantMut)
	mutDelta := maxAbsDiffF32(fusedOut, mutOut)

	// Residual is added exactly once iff fusedOut matches 1x residual AND fails
	// both 0x residual and 2x residual checks.
	resOnceOK := fusedParity.OK && !noResParity.OK && !doubleResParity.OK
	// Weight change is material iff mutOut matches its new oracle and moves
	// well beyond fp16 noise relative to the reference peak.
	mutMaterialOK := mutParity.OK && mutDelta > 0.2*fusedParity.RefPeak && mutDelta > fusedParity.Tolerance*4

	// Benchmark split vs fused end-to-end latency.
	splitE2E, err := benchSplitResidual(mSplit, xNorm, xRes, cfg.warmup, cfg.iters)
	if err != nil {
		return nil, fmt.Errorf("bench split residual: %w", err)
	}
	fusedE2E, err := benchFusedResidual(mFused, idxNorm, idxRes, xNorm, xRes, cfg.warmup, cfg.iters)
	if err != nil {
		return nil, fmt.Errorf("bench fused residual: %w", err)
	}

	rep := &residualReport{
		Dim:                 dim,
		Hidden:              hidden,
		Spatial:             spatial,
		SplitParity:         splitParity,
		FusedParity:         fusedParity,
		FusedVsSplitDiff:    maxAbsDiffF32(fusedOut, splitOut),
		NoResMaxErr:         noResParity.MaxAbsErr,
		DoubleResMaxErr:     doubleResParity.MaxAbsErr,
		ResidualAddedOnceOK: resOnceOK,
		WeightMutParity:     mutParity,
		WeightMutDelta:      mutDelta,
		WeightMutMaterialOK: mutMaterialOK,
		SplitDispatches:     1,
		FusedDispatches:     1,
		SplitE2EUS:          splitE2E,
		FusedE2EUS:          fusedE2E,
		OK:                  splitParity.OK && fusedParity.OK && resOnceOK && mutMaterialOK,
	}
	if fusedE2E > 0 {
		rep.E2ESpeedup = splitE2E / fusedE2E
	}
	if !rep.OK {
		return rep, fmt.Errorf("residual probe verification failed")
	}
	return rep, nil
}

func evalFusedResOnce(m *ane.Model, idxNorm, idxRes int, xNorm, xRes []float32) ([]float32, error) {
	if err := m.WriteInputFP16(idxNorm, xNorm); err != nil {
		return nil, err
	}
	if err := m.WriteInputFP16(idxRes, xRes); err != nil {
		return nil, err
	}
	if err := m.Eval(); err != nil {
		return nil, err
	}
	out := make([]float32, len(xNorm))
	if err := m.ReadOutputFP16(0, out); err != nil {
		return nil, err
	}
	return out, nil
}

func benchSplitResidual(m *ane.Model, xNorm, xRes []float32, warmup, iters int) (float64, error) {
	ffn := make([]float32, len(xNorm))
	out := make([]float32, len(xNorm))
	step := func() (time.Duration, error) {
		t0 := time.Now()
		if err := m.WriteInputFP16(0, xNorm); err != nil {
			return 0, err
		}
		if err := m.Eval(); err != nil {
			return 0, err
		}
		if err := m.ReadOutputFP16(0, ffn); err != nil {
			return 0, err
		}
		for i := range out {
			out[i] = xRes[i] + ffn[i]
		}
		return time.Since(t0), nil
	}
	for range warmup {
		if _, err := step(); err != nil {
			return 0, err
		}
	}
	samples := make([]time.Duration, iters)
	for i := range iters {
		d, err := step()
		if err != nil {
			return 0, err
		}
		samples[i] = d
	}
	return medianDurationUS(samples), nil
}

func benchFusedResidual(m *ane.Model, idxNorm, idxRes int, xNorm, xRes []float32, warmup, iters int) (float64, error) {
	out := make([]float32, len(xNorm))
	step := func() (time.Duration, error) {
		t0 := time.Now()
		if err := m.WriteInputFP16(idxNorm, xNorm); err != nil {
			return 0, err
		}
		if err := m.WriteInputFP16(idxRes, xRes); err != nil {
			return 0, err
		}
		if err := m.Eval(); err != nil {
			return 0, err
		}
		if err := m.ReadOutputFP16(0, out); err != nil {
			return 0, err
		}
		return time.Since(t0), nil
	}
	for range warmup {
		if _, err := step(); err != nil {
			return 0, err
		}
	}
	samples := make([]time.Duration, iters)
	for i := range iters {
		d, err := step()
		if err != nil {
			return 0, err
		}
		samples[i] = d
	}
	return medianDurationUS(samples), nil
}

func runChunkedFFNProbe(c *ane.Client, cfg probeConfig) (*chunkedFFNReport, error) {
	dim := cfg.dim
	totalHidden := cfg.ffnHidden
	chunkSize := cfg.ffnChunk
	spatial := cfg.spatial
	if totalHidden <= 0 || chunkSize <= 0 || chunkSize >= totalHidden {
		return nil, fmt.Errorf("ffn requires 0 < ffn-chunk (%d) < ffn-hidden (%d)", chunkSize, totalHidden)
	}

	var chunks []int
	for rem := totalHidden; rem > 0; {
		sz := min(chunkSize, rem)
		chunks = append(chunks, sz)
		rem -= sz
	}
	hasTail := totalHidden%chunkSize != 0

	inScale := 1.0 / math.Sqrt(float64(dim))
	downScale := 1.0 / math.Sqrt(float64(totalHidden))
	wg := randomSlice(totalHidden*dim, inScale, uint64(cfg.seed)+501)
	wu := randomSlice(totalHidden*dim, inScale, uint64(cfg.seed)+502)
	wd := randomSlice(dim*totalHidden, downScale, uint64(cfg.seed)+503)
	x := randomSlice(dim*spatial, 1.0, uint64(cfg.seed)+504)

	want := cpuSwiGLUFFN(x, wg, wu, wd, dim, totalHidden, spatial)

	// 1. Monolithic FFN baseline (1 dispatch). Close after bench so live model
	// count stays small.
	bgAll, err := mil.BuildWeightBlob(wg, totalHidden, dim)
	if err != nil {
		return nil, fmt.Errorf("ffn monolithic wg blob: %w", err)
	}
	buAll, err := mil.BuildWeightBlob(wu, totalHidden, dim)
	if err != nil {
		return nil, fmt.Errorf("ffn monolithic wu blob: %w", err)
	}
	bdAll, err := mil.BuildWeightBlob(wd, dim, totalHidden)
	if err != nil {
		return nil, fmt.Errorf("ffn monolithic wd blob: %w", err)
	}

	mMono, err := c.Compile(ane.CompileOptions{
		ModelType: ane.ModelTypeMIL,
		MILText:   []byte(genSwiGLUFFNFP16(dim, totalHidden, spatial)),
		WeightFiles: []ane.WeightFile{
			{Path: "@model_path/weights/wg.bin", Blob: bgAll},
			{Path: "@model_path/weights/wu.bin", Blob: buAll},
			{Path: "@model_path/weights/wd.bin", Blob: bdAll},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("ffn compile monolithic: %w", err)
	}
	monoOut, err := evalModelOnce(mMono, x, dim*spatial)
	if err != nil {
		mMono.Close()
		return nil, fmt.Errorf("ffn eval monolithic: %w", err)
	}
	monoE2E, err := benchMonolithicFFN(mMono, x, cfg.warmup, cfg.iters)
	mMono.Close()
	if err != nil {
		return nil, fmt.Errorf("ffn bench monolithic: %w", err)
	}

	// 2. Chunked accumulator-chain FFN (len(chunks) dispatches, non-divisible tail).
	chunkModels := make([]*ane.Model, len(chunks))
	defer func() {
		for _, m := range chunkModels {
			if m != nil {
				m.Close()
			}
		}
	}()

	offset := 0
	for i, ch := range chunks {
		wgChunk := wg[offset*dim : (offset+ch)*dim]
		wuChunk := wu[offset*dim : (offset+ch)*dim]
		wdChunk := sliceCols(wd, dim, totalHidden, offset, ch)

		bg, err := mil.BuildWeightBlob(wgChunk, ch, dim)
		if err != nil {
			return nil, fmt.Errorf("ffn chunk[%d] wg blob: %w", i, err)
		}
		bu, err := mil.BuildWeightBlob(wuChunk, ch, dim)
		if err != nil {
			return nil, fmt.Errorf("ffn chunk[%d] wu blob: %w", i, err)
		}
		bd, err := mil.BuildWeightBlob(wdChunk, dim, ch)
		if err != nil {
			return nil, fmt.Errorf("ffn chunk[%d] wd blob: %w", i, err)
		}

		cm, err := c.Compile(ane.CompileOptions{
			ModelType: ane.ModelTypeMIL,
			MILText:   []byte(genChunkedFFNAccumFP16(dim, ch, spatial)),
			WeightFiles: []ane.WeightFile{
				{Path: "@model_path/weights/wg.bin", Blob: bg},
				{Path: "@model_path/weights/wu.bin", Blob: bu},
				{Path: "@model_path/weights/wd.bin", Blob: bd},
			},
		})
		if err != nil {
			return nil, fmt.Errorf("ffn compile chunk[%d] (hidden=%d): %w", i, ch, err)
		}
		chunkModels[i] = cm
		offset += ch
	}

	preTailOut, chunkedOut, err := evalChunkedFFN(chunkModels, x, dim*spatial)
	if err != nil {
		return nil, fmt.Errorf("ffn eval chunked: %w", err)
	}

	chunkedE2E, chunkedEvalOnly, err := benchChunkedFFN(chunkModels, x, dim*spatial, cfg.warmup, cfg.iters)
	if err != nil {
		return nil, fmt.Errorf("ffn bench chunked: %w", err)
	}

	monoParity := compareOracle(monoOut, want)
	chunkedParity := compareOracle(chunkedOut, want)
	tailDelta := maxAbsDiffF32(preTailOut, chunkedOut)
	tailOK := tailDelta > chunkedParity.Tolerance*2

	rep := &chunkedFFNReport{
		Dim:                   dim,
		TotalHidden:           totalHidden,
		ChunkSize:             chunkSize,
		Chunks:                chunks,
		HasNonDivisibleTail:   hasTail,
		Spatial:               spatial,
		MonolithicParity:      monoParity,
		ChunkedParity:         chunkedParity,
		ChunkedVsMonoDiff:     maxAbsDiffF32(chunkedOut, monoOut),
		TailContributionDelta: tailDelta,
		TailContributedOK:     tailOK,
		MonolithicDispatches:  1,
		ChunkedDispatches:     len(chunks),
		MonolithicE2EUS:       monoE2E,
		ChunkedE2EUS:          chunkedE2E,
		ChunkedEvalOnlyUS:     chunkedEvalOnly,
		OK:                    monoParity.OK && chunkedParity.OK && tailOK && hasTail,
	}
	if !rep.OK {
		return rep, fmt.Errorf("chunked FFN probe verification failed")
	}
	return rep, nil
}

// sliceCols extracts columns [colStart, colStart+colWidth) from a row-major
// [rows, totalCols] matrix.
func sliceCols(mat []float32, rows, totalCols, colStart, colWidth int) []float32 {
	out := make([]float32, rows*colWidth)
	for r := range rows {
		copy(out[r*colWidth:(r+1)*colWidth], mat[r*totalCols+colStart:r*totalCols+colStart+colWidth])
	}
	return out
}

func evalChunkedFFN(models []*ane.Model, x []float32, acts int) (preTail, final []float32, err error) {
	packed := make([]float32, 2*acts)
	acc := make([]float32, acts)
	preTail = make([]float32, acts)
	copy(packed[:acts], x)

	for i, m := range models {
		if i == len(models)-1 {
			copy(preTail, acc)
		}
		copy(packed[acts:], acc)
		if err := m.WriteInputFP16(0, packed); err != nil {
			return nil, nil, fmt.Errorf("chunk[%d] write: %w", i, err)
		}
		if err := m.Eval(); err != nil {
			return nil, nil, fmt.Errorf("chunk[%d] eval: %w", i, err)
		}
		if err := m.ReadOutputFP16(0, acc); err != nil {
			return nil, nil, fmt.Errorf("chunk[%d] read: %w", i, err)
		}
	}
	return preTail, acc, nil
}

func benchMonolithicFFN(m *ane.Model, x []float32, warmup, iters int) (float64, error) {
	out := make([]float32, len(x))
	step := func() (time.Duration, error) {
		t0 := time.Now()
		if err := m.WriteInputFP16(0, x); err != nil {
			return 0, err
		}
		if err := m.Eval(); err != nil {
			return 0, err
		}
		if err := m.ReadOutputFP16(0, out); err != nil {
			return 0, err
		}
		return time.Since(t0), nil
	}
	for range warmup {
		if _, err := step(); err != nil {
			return 0, err
		}
	}
	samples := make([]time.Duration, iters)
	for i := range iters {
		d, err := step()
		if err != nil {
			return 0, err
		}
		samples[i] = d
	}
	return medianDurationUS(samples), nil
}

func benchChunkedFFN(models []*ane.Model, x []float32, acts, warmup, iters int) (e2eUS, evalOnlyUS float64, err error) {
	packed := make([]float32, 2*acts)
	acc := make([]float32, acts)
	step := func() (time.Duration, time.Duration, error) {
		t0 := time.Now()
		var evalSum time.Duration
		copy(packed[:acts], x)
		clear(acc)
		for i, m := range models {
			copy(packed[acts:], acc)
			if err := m.WriteInputFP16(0, packed); err != nil {
				return 0, 0, fmt.Errorf("chunk[%d] write: %w", i, err)
			}
			te := time.Now()
			if err := m.Eval(); err != nil {
				return 0, 0, fmt.Errorf("chunk[%d] eval: %w", i, err)
			}
			evalSum += time.Since(te)
			if err := m.ReadOutputFP16(0, acc); err != nil {
				return 0, 0, fmt.Errorf("chunk[%d] read: %w", i, err)
			}
		}
		return time.Since(t0), evalSum, nil
	}
	for range warmup {
		if _, _, err := step(); err != nil {
			return 0, 0, err
		}
	}
	e2e := make([]time.Duration, iters)
	ev := make([]time.Duration, iters)
	for i := range iters {
		d1, d2, err := step()
		if err != nil {
			return 0, 0, err
		}
		e2e[i] = d1
		ev[i] = d2
	}
	return medianDurationUS(e2e), medianDurationUS(ev), nil
}

func printResidualReport(rep *residualReport) {
	fmt.Printf("=== Mode 4a: Fused Residual Add vs Split (dim=%d, hidden=%d, spatial=%d) ===\n",
		rep.Dim, rep.Hidden, rep.Spatial)
	fmt.Printf("  split parity:    ok=%-5v max_err=%.5f tol=%.5f\n",
		rep.SplitParity.OK, rep.SplitParity.MaxAbsErr, rep.SplitParity.Tolerance)
	fmt.Printf("  fused parity:    ok=%-5v max_err=%.5f tol=%.5f fused_vs_split=%.6f\n",
		rep.FusedParity.OK, rep.FusedParity.MaxAbsErr, rep.FusedParity.Tolerance, rep.FusedVsSplitDiff)
	fmt.Printf("  residual 1x:     ok=%-5v (err_vs_0x=%.4f, err_vs_2x=%.4f)\n",
		rep.ResidualAddedOnceOK, rep.NoResMaxErr, rep.DoubleResMaxErr)
	fmt.Printf("  weight mutation: ok=%-5v delta=%.4f mutated_oracle_err=%.5f\n",
		rep.WeightMutMaterialOK, rep.WeightMutDelta, rep.WeightMutParity.MaxAbsErr)
	fmt.Printf("  latency:         split(%d disp + CPU add)=%.1f us  fused(%d disp)=%.1f us  speedup=%.2fx\n\n",
		rep.SplitDispatches, rep.SplitE2EUS, rep.FusedDispatches, rep.FusedE2EUS, rep.E2ESpeedup)
}

func printChunkedFFNReport(rep *chunkedFFNReport) {
	fmt.Printf("=== Mode 4b: Chunked FFN with Non-Divisible Tail (dim=%d, hidden=%d, chunks=%v, spatial=%d) ===\n",
		rep.Dim, rep.TotalHidden, rep.Chunks, rep.Spatial)
	fmt.Printf("  monolithic parity: ok=%-5v max_err=%.5f tol=%.5f\n",
		rep.MonolithicParity.OK, rep.MonolithicParity.MaxAbsErr, rep.MonolithicParity.Tolerance)
	fmt.Printf("  chunked parity:    ok=%-5v max_err=%.5f tol=%.5f vs_mono=%.6f\n",
		rep.ChunkedParity.OK, rep.ChunkedParity.MaxAbsErr, rep.ChunkedParity.Tolerance, rep.ChunkedVsMonoDiff)
	fmt.Printf("  non-divisible tail: has_tail=%v tail_delta=%.4f contributed_ok=%v\n",
		rep.HasNonDivisibleTail, rep.TailContributionDelta, rep.TailContributedOK)
	fmt.Printf("  monolithic (%d disp):  e2e=%.1f us\n",
		rep.MonolithicDispatches, rep.MonolithicE2EUS)
	fmt.Printf("  chunked (%d disps):    e2e=%.1f us (incl. host packing)  eval_only=%.1f us\n\n",
		rep.ChunkedDispatches, rep.ChunkedE2EUS, rep.ChunkedEvalOnlyUS)
}
