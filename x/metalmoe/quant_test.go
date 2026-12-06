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

				mPB, err := checkStrictTolerance(outP, outB, 1e-4)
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

	mPB, err := checkStrictTolerance(outP, outB, 1e-4)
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
