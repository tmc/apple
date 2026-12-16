//go:build darwin

package main

import (
	"fmt"
	"math"
	"time"

	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/mil"
)

type qkvBoundaryCheck struct {
	Boundary       string  `json:"boundary"`
	LeftMaxErr     float64 `json:"left_max_err"`
	RightMaxErr    float64 `json:"right_max_err"`
	AdjacentSep    float64 `json:"adjacent_separation"`
	Distinguishable bool   `json:"distinguishable"`
	OK             bool    `json:"ok"`
}

type qkvReport struct {
	InDim              int                `json:"in_dim"`
	QOut               int                `json:"q_out"`
	KOut               int                `json:"k_out"`
	VOut               int                `json:"v_out"`
	Spatial            int                `json:"spatial"`
	SplitQParity       parityMetrics      `json:"split_q_parity"`
	SplitKParity       parityMetrics      `json:"split_k_parity"`
	SplitVParity       parityMetrics      `json:"split_v_parity"`
	FusedQParity       parityMetrics      `json:"fused_q_parity"`
	FusedKParity       parityMetrics      `json:"fused_k_parity"`
	FusedVParity       parityMetrics      `json:"fused_v_parity"`
	FusedVsSplitQDiff  float64            `json:"fused_vs_split_q_diff"`
	FusedVsSplitKDiff  float64            `json:"fused_vs_split_k_diff"`
	FusedVsSplitVDiff  float64            `json:"fused_vs_split_v_diff"`
	Boundaries         []qkvBoundaryCheck `json:"boundaries"`
	ValidationPassed   bool               `json:"validation_passed"`
	SplitDispatches    int                `json:"split_dispatches"`
	FusedDispatches    int                `json:"fused_dispatches"`
	SplitE2EUS         float64            `json:"split_e2e_us"`
	SplitEvalOnlyUS    float64            `json:"split_eval_only_us"`
	FusedE2EUS         float64            `json:"fused_e2e_us"`
	FusedEvalOnlyUS    float64            `json:"fused_eval_only_us"`
	E2ESpeedup         float64            `json:"e2e_speedup"`
	OK                 bool               `json:"ok"`
}

func runQKVProbe(c *ane.Client, cfg probeConfig) (*qkvReport, error) {
	inDim := cfg.dim
	qOut := inDim
	kOut := max(16, inDim/2)
	vOut := max(24, (inDim*3)/4)
	if vOut == kOut {
		vOut += 8
	}
	if vOut == qOut {
		vOut -= 8
	}
	spatial := cfg.spatial

	scale := 1.0 / math.Sqrt(float64(inDim))
	wq := randomSlice(qOut*inDim, scale, uint64(cfg.seed)+301)
	wk := randomSlice(kOut*inDim, scale*1.2, uint64(cfg.seed)+302)
	wv := randomSlice(vOut*inDim, scale*0.8, uint64(cfg.seed)+303)

	// Make boundary channels strongly distinct so any off-by-one channel
	// slice mismatch between Q|K or K|V fails immediately.
	for i := range inDim {
		wq[(qOut-1)*inDim+i] = float32(1.5 * scale)
		wk[0*inDim+i] = float32(-1.5 * scale)
		wk[(kOut-1)*inDim+i] = float32(-1.4 * scale)
		wv[0*inDim+i] = float32(1.4 * scale)
	}

	bq, err := mil.BuildWeightBlob(wq, qOut, inDim)
	if err != nil {
		return nil, fmt.Errorf("qkv wq blob: %w", err)
	}
	bk, err := mil.BuildWeightBlob(wk, kOut, inDim)
	if err != nil {
		return nil, fmt.Errorf("qkv wk blob: %w", err)
	}
	bv, err := mil.BuildWeightBlob(wv, vOut, inDim)
	if err != nil {
		return nil, fmt.Errorf("qkv wv blob: %w", err)
	}

	mQ, err := c.Compile(ane.CompileOptions{
		ModelType:   ane.ModelTypeMIL,
		MILText:     []byte(genConvFP16(inDim, qOut, spatial)),
		WeightFiles: []ane.WeightFile{{Path: "@model_path/weights/weight.bin", Blob: bq}},
	})
	if err != nil {
		return nil, fmt.Errorf("qkv compile split Q: %w", err)
	}
	defer mQ.Close()

	mK, err := c.Compile(ane.CompileOptions{
		ModelType:   ane.ModelTypeMIL,
		MILText:     []byte(genConvFP16(inDim, kOut, spatial)),
		WeightFiles: []ane.WeightFile{{Path: "@model_path/weights/weight.bin", Blob: bk}},
	})
	if err != nil {
		return nil, fmt.Errorf("qkv compile split K: %w", err)
	}
	defer mK.Close()

	mV, err := c.Compile(ane.CompileOptions{
		ModelType:   ane.ModelTypeMIL,
		MILText:     []byte(genConvFP16(inDim, vOut, spatial)),
		WeightFiles: []ane.WeightFile{{Path: "@model_path/weights/weight.bin", Blob: bv}},
	})
	if err != nil {
		return nil, fmt.Errorf("qkv compile split V: %w", err)
	}
	defer mV.Close()

	mFused, err := c.Compile(ane.CompileOptions{
		ModelType: ane.ModelTypeMIL,
		MILText:   []byte(genFusedQKVFP16(inDim, qOut, kOut, vOut, spatial)),
		WeightFiles: []ane.WeightFile{
			{Path: "@model_path/weights/wq.bin", Blob: bq},
			{Path: "@model_path/weights/wk.bin", Blob: bk},
			{Path: "@model_path/weights/wv.bin", Blob: bv},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("qkv compile fused: %w", err)
	}
	defer mFused.Close()

	x := randomSlice(inDim*spatial, 1.0, uint64(cfg.seed)+309)
	// Bias channel 0 slightly positive so the signed boundary rows separate clearly.
	for s := range spatial {
		x[s] += 0.75
	}

	wantQ := cpuProject(x, wq, qOut, inDim, spatial)
	wantK := cpuProject(x, wk, kOut, inDim, spatial)
	wantV := cpuProject(x, wv, vOut, inDim, spatial)

	// Step 1: Validate correctness and exact channel boundaries BEFORE benchmarking.
	splitQ, err := evalModelOnce(mQ, x, qOut*spatial)
	if err != nil {
		return nil, fmt.Errorf("qkv eval split Q: %w", err)
	}
	splitK, err := evalModelOnce(mK, x, kOut*spatial)
	if err != nil {
		return nil, fmt.Errorf("qkv eval split K: %w", err)
	}
	splitV, err := evalModelOnce(mV, x, vOut*spatial)
	if err != nil {
		return nil, fmt.Errorf("qkv eval split V: %w", err)
	}

	totalOut := qOut + kOut + vOut
	fusedRaw, err := evalModelOnce(mFused, x, totalOut*spatial)
	if err != nil {
		return nil, fmt.Errorf("qkv eval fused: %w", err)
	}
	fusedQ := fusedRaw[:qOut*spatial]
	fusedK := fusedRaw[qOut*spatial : (qOut+kOut)*spatial]
	fusedV := fusedRaw[(qOut+kOut)*spatial:]

	rep := &qkvReport{
		InDim:             inDim,
		QOut:              qOut,
		KOut:              kOut,
		VOut:              vOut,
		Spatial:           spatial,
		SplitQParity:      compareOracle(splitQ, wantQ),
		SplitKParity:      compareOracle(splitK, wantK),
		SplitVParity:      compareOracle(splitV, wantV),
		FusedQParity:      compareOracle(fusedQ, wantQ),
		FusedKParity:      compareOracle(fusedK, wantK),
		FusedVParity:      compareOracle(fusedV, wantV),
		FusedVsSplitQDiff: maxAbsDiffF32(fusedQ, splitQ),
		FusedVsSplitKDiff: maxAbsDiffF32(fusedK, splitK),
		FusedVsSplitVDiff: maxAbsDiffF32(fusedV, splitV),
		SplitDispatches:   3,
		FusedDispatches:   1,
	}

	// Verify exact Q|K and K|V channel boundaries.
	qkBound := checkChannelBoundary(
		fmt.Sprintf("Q[%d]|K[0]", qOut-1),
		fusedQ[(qOut-1)*spatial:qOut*spatial], wantQ[(qOut-1)*spatial:qOut*spatial],
		fusedK[0:spatial], wantK[0:spatial],
	)
	kvBound := checkChannelBoundary(
		fmt.Sprintf("K[%d]|V[0]", kOut-1),
		fusedK[(kOut-1)*spatial:kOut*spatial], wantK[(kOut-1)*spatial:kOut*spatial],
		fusedV[0:spatial], wantV[0:spatial],
	)
	rep.Boundaries = []qkvBoundaryCheck{qkBound, kvBound}

	rep.ValidationPassed = rep.SplitQParity.OK && rep.SplitKParity.OK && rep.SplitVParity.OK &&
		rep.FusedQParity.OK && rep.FusedKParity.OK && rep.FusedVParity.OK &&
		qkBound.OK && kvBound.OK
	if !rep.ValidationPassed {
		return rep, fmt.Errorf("qkv validation failed before timing")
	}

	// Step 2: Benchmark split (3 dispatches) vs fused (1 dispatch, including unpack).
	splitE2E, splitEval, err := benchSplitQKV(mQ, mK, mV, x, qOut*spatial, kOut*spatial, vOut*spatial, cfg.warmup, cfg.iters)
	if err != nil {
		return rep, fmt.Errorf("bench split qkv: %w", err)
	}
	fusedE2E, fusedEval, err := benchFusedQKV(mFused, x, qOut*spatial, kOut*spatial, vOut*spatial, cfg.warmup, cfg.iters)
	if err != nil {
		return rep, fmt.Errorf("bench fused qkv: %w", err)
	}

	rep.SplitE2EUS = splitE2E
	rep.SplitEvalOnlyUS = splitEval
	rep.FusedE2EUS = fusedE2E
	rep.FusedEvalOnlyUS = fusedEval
	if fusedE2E > 0 {
		rep.E2ESpeedup = splitE2E / fusedE2E
	}
	rep.OK = rep.ValidationPassed
	return rep, nil
}

func checkChannelBoundary(label string, leftGot []float32, leftWant []float64, rightGot []float32, rightWant []float64) qkvBoundaryCheck {
	lp := compareOracle(leftGot, leftWant)
	rp := compareOracle(rightGot, rightWant)
	sep := maxAbsDiffF32(leftGot, rightGot)
	distinguishable := sep > 0.1
	return qkvBoundaryCheck{
		Boundary:        label,
		LeftMaxErr:      lp.MaxAbsErr,
		RightMaxErr:     rp.MaxAbsErr,
		AdjacentSep:     sep,
		Distinguishable: distinguishable,
		OK:              lp.OK && rp.OK && distinguishable,
	}
}

func benchSplitQKV(mQ, mK, mV *ane.Model, x []float32, qLen, kLen, vLen, warmup, iters int) (e2eUS, evalOnlyUS float64, err error) {
	outQ := make([]float32, qLen)
	outK := make([]float32, kLen)
	outV := make([]float32, vLen)
	step := func() (time.Duration, time.Duration, error) {
		t0 := time.Now()
		var evalSum time.Duration
		if err := mQ.WriteInputFP16(0, x); err != nil {
			return 0, 0, err
		}
		te := time.Now()
		if err := mQ.Eval(); err != nil {
			return 0, 0, err
		}
		evalSum += time.Since(te)
		if err := mQ.ReadOutputFP16(0, outQ); err != nil {
			return 0, 0, err
		}

		if err := mK.WriteInputFP16(0, x); err != nil {
			return 0, 0, err
		}
		te = time.Now()
		if err := mK.Eval(); err != nil {
			return 0, 0, err
		}
		evalSum += time.Since(te)
		if err := mK.ReadOutputFP16(0, outK); err != nil {
			return 0, 0, err
		}

		if err := mV.WriteInputFP16(0, x); err != nil {
			return 0, 0, err
		}
		te = time.Now()
		if err := mV.Eval(); err != nil {
			return 0, 0, err
		}
		evalSum += time.Since(te)
		if err := mV.ReadOutputFP16(0, outV); err != nil {
			return 0, 0, err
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

func benchFusedQKV(mFused *ane.Model, x []float32, qLen, kLen, vLen, warmup, iters int) (e2eUS, evalOnlyUS float64, err error) {
	raw := make([]float32, qLen+kLen+vLen)
	outQ := make([]float32, qLen)
	outK := make([]float32, kLen)
	outV := make([]float32, vLen)
	step := func() (time.Duration, time.Duration, error) {
		t0 := time.Now()
		if err := mFused.WriteInputFP16(0, x); err != nil {
			return 0, 0, err
		}
		te := time.Now()
		if err := mFused.Eval(); err != nil {
			return 0, 0, err
		}
		evalDur := time.Since(te)
		if err := mFused.ReadOutputFP16(0, raw); err != nil {
			return 0, 0, err
		}
		// Include explicit host unpacking into separate Q, K, V buffers.
		copy(outQ, raw[:qLen])
		copy(outK, raw[qLen:qLen+kLen])
		copy(outV, raw[qLen+kLen:])
		return time.Since(t0), evalDur, nil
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

func printQKVReport(rep *qkvReport) {
	fmt.Printf("=== Mode 3: Fused QKV Validation Before Optimization (in=%d, Q=%d, K=%d, V=%d, spatial=%d) ===\n",
		rep.InDim, rep.QOut, rep.KOut, rep.VOut, rep.Spatial)
	fmt.Printf("  validation_passed=%v\n", rep.ValidationPassed)
	fmt.Printf("    Q: split_err=%.5f fused_err=%.5f fused_vs_split=%.6f\n",
		rep.SplitQParity.MaxAbsErr, rep.FusedQParity.MaxAbsErr, rep.FusedVsSplitQDiff)
	fmt.Printf("    K: split_err=%.5f fused_err=%.5f fused_vs_split=%.6f\n",
		rep.SplitKParity.MaxAbsErr, rep.FusedKParity.MaxAbsErr, rep.FusedVsSplitKDiff)
	fmt.Printf("    V: split_err=%.5f fused_err=%.5f fused_vs_split=%.6f\n",
		rep.SplitVParity.MaxAbsErr, rep.FusedVParity.MaxAbsErr, rep.FusedVsSplitVDiff)
	for _, b := range rep.Boundaries {
		fmt.Printf("    boundary %-12s ok=%-5v left_err=%.5f right_err=%.5f sep=%.4f\n",
			b.Boundary, b.OK, b.LeftMaxErr, b.RightMaxErr, b.AdjacentSep)
	}
	fmt.Printf("  split (%d dispatches): e2e=%.1f us  eval_only=%.1f us\n",
		rep.SplitDispatches, rep.SplitE2EUS, rep.SplitEvalOnlyUS)
	fmt.Printf("  fused (%d dispatch):   e2e=%.1f us  eval_only=%.1f us  speedup=%.2fx (incl. unpack)\n\n",
		rep.FusedDispatches, rep.FusedE2EUS, rep.FusedEvalOnlyUS, rep.E2ESpeedup)
}
