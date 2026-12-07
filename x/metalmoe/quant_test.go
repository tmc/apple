package metalmoe

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/tmc/apple/x/metalmoe/quant"
)

func TestQuantForwardCorrectness(t *testing.T) {
	const quantTol = 1e-3

	formats := []QuantFormat{QuantMiraiM, QuantMiraiS}
	configs := []struct {
		name string
		cfg  Config
	}{
		{"small_norm", SmallConfig()},
		{"small_unnorm", func() Config {
			c := SmallConfig()
			c.NormalizeTopK = false
			c.Seed ^= 0x2222
			return c
		}()},
	}

	for _, f := range formats {
		for _, tc := range configs {
			t.Run(fmt.Sprintf("%s/%s", f, tc.name), func(t *testing.T) {
				qw, err := NewSyntheticQuantWeights(tc.cfg, f)
				if err != nil {
					t.Fatalf("NewSyntheticQuantWeights: %v", err)
				}
				input := NewSyntheticInput(tc.cfg.HiddenDim, tc.cfg.Seed^0x55aa)

				ref, err := ForwardQuantCPU(tc.cfg, qw, input)
				if err != nil {
					t.Fatalf("ForwardQuantCPU: %v", err)
				}

				qe, err := NewQuantEngine(tc.cfg, qw)
				if err != nil {
					t.Fatalf("NewQuantEngine: %v", err)
				}

				outP, stP, err := qe.Run(input, ModePersistent)
				if err != nil {
					t.Fatalf("Run(persistent): %v", err)
				}
				mP, err := checkStrictTolerance(outP, ref.Output, quantTol)
				if err != nil {
					t.Fatalf("persistent vs CPU failed: %v", err)
				}

				outB, stB, err := qe.Run(input, ModeBaseline)
				if err != nil {
					t.Fatalf("Run(baseline): %v", err)
				}
				mB, err := checkStrictTolerance(outB, ref.Output, quantTol)
				if err != nil {
					t.Fatalf("baseline vs CPU failed: %v", err)
				}

				mPB, err := checkStrictTolerance(outP, outB, 5e-4)
				if err != nil {
					t.Fatalf("persistent vs baseline mismatch: %v", err)
				}

				t.Logf("format=%s device=%q | persistent: max_abs=%.2e max_rel=%.2e (%v) | baseline: max_abs=%.2e max_rel=%.2e (%v) | p-vs-b=%.2e",
					f, stP.DeviceName, mP.maxAbs, mP.maxRel, stP.GPUPerLayer, mB.maxAbs, mB.maxRel, stB.GPUPerLayer, mPB.maxAbs)
			})
		}
	}
}

func TestQuantMutationTurnsRed(t *testing.T) {
	const quantTol = 1e-3

	cfg := SmallConfig()
	mutations := []struct {
		name string
		flag MutationFlags
	}{
		{"skip_shared_scalar_gate", MutateSkipScalarGate},
		{"wrong_topk_routing", MutateWrongTopKRouting},
		{"zero_routed_weights", MutateZeroRoutedWeights},
		{"skip_shared_expert", MutateSkipSharedExpert},
	}

	for _, f := range []QuantFormat{QuantMiraiM, QuantMiraiS} {
		t.Run(f.String(), func(t *testing.T) {
			qw, err := NewSyntheticQuantWeights(cfg, f)
			if err != nil {
				t.Fatalf("NewSyntheticQuantWeights: %v", err)
			}
			input := NewSyntheticInput(cfg.HiddenDim, cfg.Seed^0xbeef)
			ref, err := ForwardQuantCPU(cfg, qw, input)
			if err != nil {
				t.Fatalf("ForwardQuantCPU: %v", err)
			}
			qe, err := NewQuantEngine(cfg, qw)
			if err != nil {
				t.Fatalf("NewQuantEngine: %v", err)
			}

			// Control: unmutated MUST be GREEN.
			for _, mode := range []Mode{ModePersistent, ModeBaseline} {
				out, _, err := qe.RunWithMutation(input, mode, MutateNone)
				if err != nil {
					t.Fatalf("control Run(%s): %v", mode, err)
				}
				if _, err := checkStrictTolerance(out, ref.Output, quantTol); err != nil {
					t.Fatalf("control Run(%s) unexpectedly RED: %v", mode, err)
				}
			}

			for _, mut := range mutations {
				for _, mode := range []Mode{ModePersistent, ModeBaseline} {
					t.Run(fmt.Sprintf("%s/%s", mode, mut.name), func(t *testing.T) {
						out, _, err := qe.RunWithMutation(input, mode, mut.flag)
						if err != nil {
							t.Fatalf("RunWithMutation: %v", err)
						}
						m, checkErr := checkStrictTolerance(out, ref.Output, quantTol)
						if checkErr == nil {
							t.Fatalf("MUTATION ESCAPED: %s/%s/%s passed tol=%.1e (max_abs=%.6g)",
								f, mode, mut.name, quantTol, m.maxAbs)
						}
						t.Logf("RED as expected (%s/%s/%s): max_abs_err=%.6g (> tol=%.1e)",
							f, mode, mut.name, m.maxAbs, quantTol)
					})
				}
			}
			if f == QuantMiraiS {
				t.Run("persistent/corrupt_t4_decode", func(t *testing.T) {
					out, _, err := qe.RunWithMutation(input, ModePersistent, MutateCorruptT4Decode)
					if err != nil {
						t.Fatalf("RunWithMutation: %v", err)
					}
					m, checkErr := checkStrictTolerance(out, ref.Output, quantTol)
					if checkErr == nil {
						t.Fatalf("MUTATION ESCAPED: %s/persistent/corrupt_t4_decode passed tol=%.1e (max_abs=%.6g)",
							f, quantTol, m.maxAbs)
					}
					t.Logf("RED as expected (%s/persistent/corrupt_t4_decode): max_abs_err=%.6g (> tol=%.1e)",
						f, m.maxAbs, quantTol)
				})
			}
		})
	}
}

func TestRealQwen4Layer0MoE(t *testing.T) {
	snap, err := quant.FindHFSnapshot("trymirai/Qwen4-35B-A3B-S")
	if err != nil {
		t.Skipf("trymirai/Qwen4-35B-A3B-S snapshot not present on disk: %v", err)
	}

	sf, err := quant.OpenSafetensors(filepath.Join(snap, "model.safetensors"))
	if err != nil {
		t.Fatalf("OpenSafetensors: %v", err)
	}
	defer sf.Close()

	layer, err := quant.LoadUzuMoELayer(sf, 0)
	if err != nil {
		t.Fatalf("LoadUzuMoELayer(0): %v", err)
	}

	cfg, qw, err := FromUzuMoELayer(layer, 8)
	if err != nil {
		t.Fatalf("FromUzuMoELayer: %v", err)
	}

	input := NewSyntheticInput(cfg.HiddenDim, 0x20261206)
	ref, err := ForwardQuantCPU(cfg, qw, input)
	if err != nil {
		t.Fatalf("ForwardQuantCPU(real layer 0): %v", err)
	}

	qe, err := NewQuantEngine(cfg, qw)
	if err != nil {
		t.Fatalf("NewQuantEngine(real layer 0): %v", err)
	}

	const realTol = 2e-3
	outP, stP, err := qe.Run(input, ModePersistent)
	if err != nil {
		t.Fatalf("Run(persistent): %v", err)
	}
	mP, err := checkStrictTolerance(outP, ref.Output, realTol)
	if err != nil {
		t.Fatalf("real layer 0 persistent vs CPU failed: %v", err)
	}

	outB, _, err := qe.Run(input, ModeBaseline)
	if err != nil {
		t.Fatalf("Run(baseline): %v", err)
	}
	mB, err := checkStrictTolerance(outB, ref.Output, realTol)
	if err != nil {
		t.Fatalf("real layer 0 baseline vs CPU failed: %v", err)
	}

	mPB, err := checkStrictTolerance(outP, outB, 5e-4)
	if err != nil {
		t.Fatalf("real layer 0 persistent vs baseline mismatch: %v", err)
	}

	t.Logf("REAL Qwen4-35B-A3B-S Layer 0: H=%d E=%d K=%d MI=%d SI=%d | total=%.2f MiB | active=%.2f MiB | gpu_alloc=%.2f MiB | persistent_tgs=%d",
		cfg.HiddenDim, cfg.NumExperts, cfg.TopK, cfg.MoEInterDim, cfg.SharedInterDim,
		float64(qw.TotalWeightBytes())/(1<<20), float64(qw.ActiveBytes(cfg))/(1<<20),
		float64(stP.AllocatedBytes)/(1<<20), stP.PersistentTGs)
	t.Logf("REAL Layer 0 correctness (tol=%.1e): persistent max_abs=%.2e max_rel=%.2e | baseline max_abs=%.2e max_rel=%.2e | p-vs-b=%.2e",
		realTol, mP.maxAbs, mP.maxRel, mB.maxAbs, mB.maxRel, mPB.maxAbs)

	runQuantABBA(t, "real-qwen4-layer0-mirai-s", qe, cfg, qw.ActiveBytes(cfg), input, ref.Output, realTol)
}

func TestQuantTrellisHeterogeneousT(t *testing.T) {
	// Verify heterogeneous per-expert transition bit widths T in [3..10]
	// covering T=4 fast path, T=10 fast path, and decode_general_half (3,5,6,7,8,9).
	const quantTol = 1e-3
	cfg := SmallConfig() // H=128, E=16, K=4, MI=64, SI=64
	qw, err := NewSyntheticQuantWeights(cfg, QuantMiraiS)
	if err != nil {
		t.Fatalf("NewSyntheticQuantWeights: %v", err)
	}
	tWidths := []int{3, 4, 5, 6, 7, 8, 9, 10}
	rebuildBank := func(orig *TrellisExpertBank, sharedT int) *TrellisExpertBank {
		meta := make([]TrellisExpertMeta, orig.NumExperts)
		var codes []byte
		for ex := range orig.NumExperts {
			tb := sharedT
			if tb == 0 {
				tb = tWidths[ex%len(tWidths)]
			}
			f := quant.TrellisFormat{VectorWidth: orig.VectorWidth, TransitionBits: tb, RestartColumns: 0}
			rowBytes := f.RowBytes(orig.Cols)
			expertBytes := ((orig.Rows*rowBytes + 15) / 16) * 16
			meta[ex] = TrellisExpertMeta{
				ByteOffset:     uint32(len(codes)),
				TransitionBits: uint32(tb),
			}
			chunk := make([]byte, expertBytes)
			for i := range chunk {
				chunk[i] = byte((ex*37 + i*13 + tb*7) & 0xFF)
			}
			codes = append(codes, chunk...)
		}
		codes = append(codes, make([]byte, 16)...)
		return &TrellisExpertBank{
			NumExperts:     orig.NumExperts,
			Rows:           orig.Rows,
			Cols:           orig.Cols,
			VectorWidth:    orig.VectorWidth,
			RestartColumns: 0,
			Codebook:       orig.Codebook,
			Meta:           meta,
			Codes:          codes,
			RowScales:      orig.RowScales,
			Signs:          orig.Signs,
		}
	}
	qw.TrSharedGate = rebuildBank(qw.TrSharedGate, 10)
	qw.TrSharedUp = rebuildBank(qw.TrSharedUp, 10)
	qw.TrSharedDown = rebuildBank(qw.TrSharedDown, 10)
	qw.TrExpertGate = rebuildBank(qw.TrExpertGate, 0)
	qw.TrExpertUp = rebuildBank(qw.TrExpertUp, 0)
	qw.TrExpertDown = rebuildBank(qw.TrExpertDown, 0)

	input := NewSyntheticInput(cfg.HiddenDim, cfg.Seed^0x7777)
	ref, err := ForwardQuantCPU(cfg, qw, input)
	if err != nil {
		t.Fatalf("ForwardQuantCPU(heterogeneous T): %v", err)
	}
	qe, err := NewQuantEngine(cfg, qw)
	if err != nil {
		t.Fatalf("NewQuantEngine(heterogeneous T): %v", err)
	}
	outP, stP, err := qe.Run(input, ModePersistent)
	if err != nil {
		t.Fatalf("Run(persistent): %v", err)
	}
	mP, err := checkStrictTolerance(outP, ref.Output, quantTol)
	if err != nil {
		t.Fatalf("heterogeneous T persistent vs CPU failed: %v", err)
	}
	outB, stB, err := qe.Run(input, ModeBaseline)
	if err != nil {
		t.Fatalf("Run(baseline): %v", err)
	}
	mB, err := checkStrictTolerance(outB, ref.Output, quantTol)
	if err != nil {
		t.Fatalf("heterogeneous T baseline vs CPU failed: %v", err)
	}
	mPB, err := checkStrictTolerance(outP, outB, 5e-4)
	if err != nil {
		t.Fatalf("heterogeneous T persistent vs baseline mismatch: %v", err)
	}
	t.Logf("Heterogeneous T in [3..10] (shared T=10, topk=%v): persistent max_abs=%.2e (%v) | baseline max_abs=%.2e (%v) | p-vs-b=%.2e",
		ref.TopKIndices, mP.maxAbs, stP.GPUPerLayer, mB.maxAbs, stB.GPUPerLayer, mPB.maxAbs)
}

func TestRealQwen4PSweepAndColdCache(t *testing.T) {
	snap, err := quant.FindHFSnapshot("trymirai/Qwen4-35B-A3B-S")
	if err != nil {
		t.Skipf("trymirai/Qwen4-35B-A3B-S snapshot not present on disk: %v", err)
	}
	sf, err := quant.OpenSafetensors(filepath.Join(snap, "model.safetensors"))
	if err != nil {
		t.Fatalf("OpenSafetensors: %v", err)
	}
	defer sf.Close()

	// 1. P-sweep (80 / 120 / 160) on Real Layer 0.
	layer0, err := quant.LoadUzuMoELayer(sf, 0)
	if err != nil {
		t.Fatalf("LoadUzuMoELayer(0): %v", err)
	}
	cfg0, qw0, err := FromUzuMoELayer(layer0, 8)
	if err != nil {
		t.Fatalf("FromUzuMoELayer(0): %v", err)
	}
	input := NewSyntheticInput(cfg0.HiddenDim, 0x20261206)
	ref0, err := ForwardQuantCPU(cfg0, qw0, input)
	if err != nil {
		t.Fatalf("ForwardQuantCPU(0): %v", err)
	}
	qe0, err := NewQuantEngine(cfg0, qw0)
	if err != nil {
		t.Fatalf("NewQuantEngine(0): %v", err)
	}
	const realTol = 2e-3
	for _, p := range []int{80, 120, 160} {
		qe0.SetPersistentTGs(p)
		for range 3 {
			if _, _, err := qe0.RunBatch(input, ModePersistent, 100); err != nil {
				t.Fatalf("warmup P=%d: %v", p, err)
			}
		}
		var gpuUS []float64
		for range 10 {
			out, st, err := qe0.RunBatch(input, ModePersistent, 100)
			if err != nil {
				t.Fatalf("RunBatch P=%d: %v", p, err)
			}
			if _, err := checkStrictTolerance(out, ref0.Output, realTol); err != nil {
				t.Fatalf("P=%d correctness failed: %v", p, err)
			}
			gpuUS = append(gpuUS, float64(st.GPUPerLayer)/float64(time.Microsecond))
		}
		s := summarize(gpuUS)
		t.Logf("[P-sweep Layer 0] P=%3d: GPU median=%.2f µs/layer (IQR=%.2f, IQR/med=%.2f%%, p95=%.2f, min=%.2f) | eff_bw=%.2f GB/s",
			p, s.median, s.iqr, 100*s.iqr/s.median, s.p95, s.min, float64(qw0.ActiveBytes(cfg0))/1e9/(s.median*1e-6))
	}

	// 2. DRAM-cold 8-layer streaming benchmark (Layers 0..7 = ~80.4 MiB active > 48 MiB M4 Max SLC).
	const numLayers = 8
	engines := make([]*QuantEngine, numLayers)
	var totalActiveBytes int64
	engines[0] = qe0
	qe0.SetPersistentTGs(160)
	totalActiveBytes += qw0.ActiveBytes(cfg0)
	for li := 1; li < numLayers; li++ {
		ly, err := quant.LoadUzuMoELayer(sf, li)
		if err != nil {
			t.Fatalf("LoadUzuMoELayer(%d): %v", li, err)
		}
		c, qw, err := FromUzuMoELayer(ly, 8)
		if err != nil {
			t.Fatalf("FromUzuMoELayer(%d): %v", li, err)
		}
		eng, err := NewQuantEngine(c, qw)
		if err != nil {
			t.Fatalf("NewQuantEngine(%d): %v", li, err)
		}
		engines[li] = eng
		totalActiveBytes += qw.ActiveBytes(c)
	}
	avgActiveGB := (float64(totalActiveBytes) / float64(numLayers)) / 1e9

	// Run 8 layers back-to-back in a single command buffer x 12 sweeps (96 layer dispatches/trial)
	// so every layer is evicted from M4 Max's 48 MiB SLC before it is read again!
	const (
		coldWarmup = 3
		coldBlocks = 10
		coldSweeps = 12
	)
	runColdTrial := func(mode Mode) float64 {
		gpuDur, err := RunMultiLayerBatch(engines, input, mode, coldSweeps)
		if err != nil {
			t.Fatalf("RunMultiLayerBatch(%s): %v", mode, err)
		}
		// Anti-DCE check on layer 0 output.
		out0 := engines[0].LastOutput()
		if _, err := checkStrictTolerance(out0, ref0.Output, realTol); err != nil {
			t.Fatalf("cold multi-layer anti-DCE check (%s): %v", mode, err)
		}
		return float64(gpuDur) / float64(numLayers*coldSweeps) / float64(time.Microsecond)
	}
	for range coldWarmup {
		_ = runColdTrial(ModeBaseline)
		_ = runColdTrial(ModePersistent)
	}
	var baseCold, persCold, coldRatio []float64
	for range coldBlocks {
		a1 := runColdTrial(ModeBaseline)
		b1 := runColdTrial(ModePersistent)
		b2 := runColdTrial(ModePersistent)
		a2 := runColdTrial(ModeBaseline)
		baseCold = append(baseCold, a1, a2)
		persCold = append(persCold, b1, b2)
		coldRatio = append(coldRatio, (0.5*(a1+a2))/(0.5*(b1+b2)))
	}
	sBC := summarize(baseCold)
	sPC := summarize(persCold)
	sCR := summarize(coldRatio)
	t.Logf("[DRAM-cold 8-layer streaming (L0..L7, %.1f MiB active > 48 MiB SLC)] ABBA (W=%d, K=%d, N=%d, %d layers/trial):",
		float64(totalActiveBytes)/(1<<20), coldWarmup, coldBlocks, len(baseCold), numLayers*coldSweeps)
	t.Logf("  Baseline   GPU : median=%.2f µs/layer (IQR=%.2f, IQR/med=%.2f%%, p95=%.2f, min=%.2f) | eff_bw=%.2f GB/s | 40L MoE ceiling=%.1f tok/s",
		sBC.median, sBC.iqr, 100*sBC.iqr/sBC.median, sBC.p95, sBC.min, avgActiveGB/(sBC.median*1e-6), 1e6/(40.0*sBC.median))
	t.Logf("  Persistent GPU : median=%.2f µs/layer (IQR=%.2f, IQR/med=%.2f%%, p95=%.2f, min=%.2f) | eff_bw=%.2f GB/s | 40L MoE ceiling=%.1f tok/s",
		sPC.median, sPC.iqr, 100*sPC.iqr/sPC.median, sPC.p95, sPC.min, avgActiveGB/(sPC.median*1e-6), 1e6/(40.0*sPC.median))
	t.Logf("  Paired GPU speedup (baseline/persistent): median=%.3fx (IQR=%.3f)", sCR.median, sCR.iqr)
}

func TestQwen435BA3B_ABBA_FP32_And_Quant(t *testing.T) {
	cfg := Qwen435BA3BConfig()
	input := NewSyntheticInput(cfg.HiddenDim, cfg.Seed^0xfeed)

	t.Run("fp32", func(t *testing.T) {
		const fp32Tol = 1e-4
		weights, err := NewSyntheticWeights(cfg)
		if err != nil {
			t.Fatalf("NewSyntheticWeights: %v", err)
		}
		ref, err := ForwardCPU(cfg, weights, input)
		if err != nil {
			t.Fatalf("ForwardCPU: %v", err)
		}
		eng, err := NewEngine(cfg, weights)
		if err != nil {
			t.Fatalf("NewEngine: %v", err)
		}

		outP, initSt, err := eng.Run(input, ModePersistent)
		if err != nil {
			t.Fatalf("Run(persistent): %v", err)
		}
		mP, err := checkStrictTolerance(outP, ref.Output, fp32Tol)
		if err != nil {
			t.Fatalf("FP32 persistent vs CPU failed: %v", err)
		}
		outB, _, err := eng.Run(input, ModeBaseline)
		if err != nil {
			t.Fatalf("Run(baseline): %v", err)
		}
		mB, err := checkStrictTolerance(outB, ref.Output, fp32Tol)
		if err != nil {
			t.Fatalf("FP32 baseline vs CPU failed: %v", err)
		}
		t.Logf("Qwen4-35B-A3B FP32: H=%d E=%d K=%d MI=%d SI=%d | total=%.2f MiB | active=%.2f MiB | gpu_alloc=%.2f MiB | P=%d TG=%d | err P=%.2e B=%.2e",
			cfg.HiddenDim, cfg.NumExperts, cfg.TopK, cfg.MoEInterDim, cfg.SharedInterDim,
			float64(cfg.TotalWeightBytes())/(1<<20), float64(cfg.ActiveBytes())/(1<<20),
			float64(initSt.AllocatedBytes)/(1<<20), initSt.PersistentTGs, initSt.ThreadsPerTG, mP.maxAbs, mB.maxAbs)

		runFP32ABBA(t, eng, cfg.ActiveBytes(), input, ref.Output, fp32Tol)
	})

	for _, f := range []QuantFormat{QuantMiraiM, QuantMiraiS} {
		t.Run(f.String(), func(t *testing.T) {
			const quantTol = 1e-3
			qw, err := NewSyntheticQuantWeights(cfg, f)
			if err != nil {
				t.Fatalf("NewSyntheticQuantWeights: %v", err)
			}
			ref, err := ForwardQuantCPU(cfg, qw, input)
			if err != nil {
				t.Fatalf("ForwardQuantCPU: %v", err)
			}
			qe, err := NewQuantEngine(cfg, qw)
			if err != nil {
				t.Fatalf("NewQuantEngine: %v", err)
			}
			outP, initSt, err := qe.Run(input, ModePersistent)
			if err != nil {
				t.Fatalf("Run(persistent): %v", err)
			}
			mP, err := checkStrictTolerance(outP, ref.Output, quantTol)
			if err != nil {
				t.Fatalf("%s persistent vs CPU failed: %v", f, err)
			}
			outB, _, err := qe.Run(input, ModeBaseline)
			if err != nil {
				t.Fatalf("Run(baseline): %v", err)
			}
			mB, err := checkStrictTolerance(outB, ref.Output, quantTol)
			if err != nil {
				t.Fatalf("%s baseline vs CPU failed: %v", f, err)
			}
			t.Logf("Qwen4-35B-A3B %s: H=%d E=%d K=%d MI=%d SI=%d | total=%.2f MiB | active=%.2f MiB | gpu_alloc=%.2f MiB | P=%d TG=%d | err P=%.2e B=%.2e",
				f, cfg.HiddenDim, cfg.NumExperts, cfg.TopK, cfg.MoEInterDim, cfg.SharedInterDim,
				float64(qw.TotalWeightBytes())/(1<<20), float64(qw.ActiveBytes(cfg))/(1<<20),
				float64(initSt.AllocatedBytes)/(1<<20), initSt.PersistentTGs, initSt.ThreadsPerTG, mP.maxAbs, mB.maxAbs)

			runQuantABBA(t, f.String(), qe, cfg, qw.ActiveBytes(cfg), input, ref.Output, quantTol)
		})
	}
}

func runFP32ABBA(t *testing.T, eng *Engine, activeBytes int64, input, refOut []float32, tol float64) {
	t.Helper()
	const (
		warmupRuns = 3
		abbaBlocks = 10
		batchIters = 100
	)
	for range warmupRuns {
		if _, _, err := eng.RunBatch(input, ModeBaseline, batchIters); err != nil {
			t.Fatalf("warmup baseline: %v", err)
		}
		if _, _, err := eng.RunBatch(input, ModePersistent, batchIters); err != nil {
			t.Fatalf("warmup persistent: %v", err)
		}
	}
	var baseGPU, persGPU, baseHost, persHost, gpuRatio []float64
	runTrial := func(mode Mode) (hostUS, gpuUS float64) {
		out, st, err := eng.RunBatch(input, mode, batchIters)
		if err != nil {
			t.Fatalf("RunBatch(%s): %v", mode, err)
		}
		if _, err := checkStrictTolerance(out, refOut, tol); err != nil {
			t.Fatalf("post-trial check (%s): %v", mode, err)
		}
		return float64(st.HostPerLayer) / float64(time.Microsecond),
			float64(st.GPUPerLayer) / float64(time.Microsecond)
	}
	for range abbaBlocks {
		a1H, a1G := runTrial(ModeBaseline)
		b1H, b1G := runTrial(ModePersistent)
		b2H, b2G := runTrial(ModePersistent)
		a2H, a2G := runTrial(ModeBaseline)
		baseHost = append(baseHost, a1H, a2H)
		persHost = append(persHost, b1H, b2H)
		baseGPU = append(baseGPU, a1G, a2G)
		persGPU = append(persGPU, b1G, b2G)
		gpuRatio = append(gpuRatio, (0.5*(a1G+a2G))/(0.5*(b1G+b2G)))
	}
	logABBASummary(t, "fp32", activeBytes, warmupRuns, abbaBlocks, batchIters, baseGPU, persGPU, baseHost, persHost, gpuRatio)
}

func runQuantABBA(t *testing.T, label string, qe *QuantEngine, cfg Config, activeBytes int64, input, refOut []float32, tol float64) {
	t.Helper()
	const (
		warmupRuns = 3
		abbaBlocks = 10
		batchIters = 100
	)
	for range warmupRuns {
		if _, _, err := qe.RunBatch(input, ModeBaseline, batchIters); err != nil {
			t.Fatalf("warmup baseline: %v", err)
		}
		if _, _, err := qe.RunBatch(input, ModePersistent, batchIters); err != nil {
			t.Fatalf("warmup persistent: %v", err)
		}
	}
	var baseGPU, persGPU, baseHost, persHost, gpuRatio []float64
	runTrial := func(mode Mode) (hostUS, gpuUS float64) {
		out, st, err := qe.RunBatch(input, mode, batchIters)
		if err != nil {
			t.Fatalf("RunBatch(%s): %v", mode, err)
		}
		if _, err := checkStrictTolerance(out, refOut, tol); err != nil {
			t.Fatalf("post-trial check (%s): %v", mode, err)
		}
		return float64(st.HostPerLayer) / float64(time.Microsecond),
			float64(st.GPUPerLayer) / float64(time.Microsecond)
	}
	for range abbaBlocks {
		a1H, a1G := runTrial(ModeBaseline)
		b1H, b1G := runTrial(ModePersistent)
		b2H, b2G := runTrial(ModePersistent)
		a2H, a2G := runTrial(ModeBaseline)
		baseHost = append(baseHost, a1H, a2H)
		persHost = append(persHost, b1H, b2H)
		baseGPU = append(baseGPU, a1G, a2G)
		persGPU = append(persGPU, b1G, b2G)
		gpuRatio = append(gpuRatio, (0.5*(a1G+a2G))/(0.5*(b1G+b2G)))
	}
	logABBASummary(t, label, activeBytes, warmupRuns, abbaBlocks, batchIters, baseGPU, persGPU, baseHost, persHost, gpuRatio)
}

func logABBASummary(
	t *testing.T,
	label string,
	activeBytes int64,
	warmupRuns, abbaBlocks, batchIters int,
	baseGPU, persGPU, baseHost, persHost, gpuRatio []float64,
) {
	t.Helper()
	activeGB := float64(activeBytes) / 1e9
	sBG := summarize(baseGPU)
	sPG := summarize(persGPU)
	sBH := summarize(baseHost)
	sPH := summarize(persHost)
	sR := summarize(gpuRatio)
	baseCeilingTokS := 1e6 / (40.0 * sBG.median)
	persCeilingTokS := 1e6 / (40.0 * sPG.median)

	t.Logf("[%s] ABBA (W=%d, K=%d blocks, N=%d trials/variant, %d iters/trial):",
		label, warmupRuns, abbaBlocks, len(baseGPU), batchIters)
	t.Logf("  Baseline   GPU : median=%.2f µs/layer (IQR=%.2f, IQR/med=%.2f%%, p95=%.2f, min=%.2f, max=%.2f) | eff_bw=%.2f GB/s | 40L MoE ceiling=%.1f tok/s",
		sBG.median, sBG.iqr, 100*sBG.iqr/sBG.median, sBG.p95, sBG.min, sBG.max,
		activeGB/(sBG.median*1e-6), baseCeilingTokS)
	t.Logf("  Persistent GPU : median=%.2f µs/layer (IQR=%.2f, IQR/med=%.2f%%, p95=%.2f, min=%.2f, max=%.2f) | eff_bw=%.2f GB/s | 40L MoE ceiling=%.1f tok/s",
		sPG.median, sPG.iqr, 100*sPG.iqr/sPG.median, sPG.p95, sPG.min, sPG.max,
		activeGB/(sPG.median*1e-6), persCeilingTokS)
	t.Logf("  Baseline   host: median=%.2f µs/layer (IQR=%.2f, IQR/med=%.2f%%, p95=%.2f)",
		sBH.median, sBH.iqr, 100*sBH.iqr/sBH.median, sBH.p95)
	t.Logf("  Persistent host: median=%.2f µs/layer (IQR=%.2f, IQR/med=%.2f%%, p95=%.2f)",
		sPH.median, sPH.iqr, 100*sPH.iqr/sPH.median, sPH.p95)
	t.Logf("  Paired GPU speedup (baseline/persistent): median=%.3fx (IQR=%.3f, min=%.3fx, max=%.3fx)",
		sR.median, sR.iqr, sR.min, sR.max)
}

// TestQuantTrellisUnpaddedBoundary packs every expert's trellis codes back
// to back with no alignment padding, as Uzu's files do, and runs T=4 on
// expert input widths that are and are not multiples of 64. The 16-column
// kernel consumes 64 input columns per step, so an unaligned width must be
// rejected rather than silently truncated.
func TestQuantTrellisUnpaddedBoundary(t *testing.T) {
	const quantTol = 1e-3
	for _, tc := range []struct {
		name       string
		interDim   int
		wantReject bool
	}{
		{"aligned-64", 64, false},
		{"unaligned-32", 32, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The synthetic generator only builds 64-aligned widths, so build
			// at 64 and shrink the expert banks to interDim.
			cfg := SmallConfig()
			qw, err := NewSyntheticQuantWeights(cfg, QuantMiraiS)
			if err != nil {
				t.Fatalf("NewSyntheticQuantWeights: %v", err)
			}
			mi := cfg.MoEInterDim
			cfg.MoEInterDim = tc.interDim
			cfg.SharedInterDim = tc.interDim
			unpadded := func(orig *TrellisExpertBank) *TrellisExpertBank {
				b := *orig
				if b.Cols == cfg.HiddenDim {
					b.Rows = b.Rows / mi * tc.interDim // gate/up rows scale with the width
				} else {
					b.Cols = tc.interDim
					b.Signs = orig.Signs[:tc.interDim]
				}
				b.RowScales = orig.RowScales[:b.NumExperts*b.Rows]
				f := quant.TrellisFormat{VectorWidth: b.VectorWidth, TransitionBits: 4}
				rowBytes := f.RowBytes(b.Cols)
				b.Meta = make([]TrellisExpertMeta, b.NumExperts)
				b.Codes = make([]byte, b.NumExperts*b.Rows*rowBytes)
				for i := range b.Codes {
					b.Codes[i] = byte((i*29 + 11) & 0xFF)
				}
				for ex := range b.Meta {
					b.Meta[ex] = TrellisExpertMeta{ByteOffset: uint32(ex * b.Rows * rowBytes), TransitionBits: 4}
				}
				return &b
			}
			qw.TrSharedGate = unpadded(qw.TrSharedGate)
			qw.TrSharedUp = unpadded(qw.TrSharedUp)
			qw.TrSharedDown = unpadded(qw.TrSharedDown)
			qw.TrExpertGate = unpadded(qw.TrExpertGate)
			qw.TrExpertUp = unpadded(qw.TrExpertUp)
			qw.TrExpertDown = unpadded(qw.TrExpertDown)

			qe, err := NewQuantEngine(cfg, qw)
			if tc.wantReject {
				if err == nil {
					input := NewSyntheticInput(cfg.HiddenDim, cfg.Seed^0x5151)
					ref, rerr := ForwardQuantCPU(cfg, qw, input)
					if rerr != nil {
						t.Fatal(rerr)
					}
					out, _, rerr := qe.Run(input, ModePersistent)
					if rerr != nil {
						t.Fatal(rerr)
					}
					d, _ := quant.MaxAbsErr(ref.Output, out)
					t.Fatalf("NewQuantEngine accepted MoEInterDim=%d (persistent max_abs_err %.6f vs CPU)", tc.interDim, d)
				}
				t.Logf("rejected: %v", err)
				return
			}
			if err != nil {
				t.Fatalf("NewQuantEngine: %v", err)
			}
			input := NewSyntheticInput(cfg.HiddenDim, cfg.Seed^0x5151)
			ref, err := ForwardQuantCPU(cfg, qw, input)
			if err != nil {
				t.Fatal(err)
			}
			for _, mode := range []Mode{ModePersistent, ModeBaseline} {
				out, _, err := qe.Run(input, mode)
				if err != nil {
					t.Fatal(err)
				}
				d, _ := quant.MaxAbsErr(ref.Output, out)
				t.Logf("%v: max_abs_err %.6f", mode, d)
				if d > quantTol {
					t.Errorf("%v: max_abs_err %.6f > %g", mode, d, quantTol)
				}
			}
		})
	}
}
