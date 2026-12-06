package metalmoe

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"
)

type errorMetrics struct {
	maxAbs float64
	maxRel float64
	hasNaN bool
	hasInf bool
}

func compareOutputs(got, want []float32) errorMetrics {
	var m errorMetrics
	for i := range want {
		g := float64(got[i])
		w := float64(want[i])
		if math.IsNaN(g) || math.IsNaN(w) {
			m.hasNaN = true
			continue
		}
		if math.IsInf(g, 0) || math.IsInf(w, 0) {
			m.hasInf = true
			continue
		}
		absErr := math.Abs(g - w)
		if absErr > m.maxAbs {
			m.maxAbs = absErr
		}
		if math.Abs(w) > 1e-3 {
			relErr := absErr / math.Abs(w)
			if relErr > m.maxRel {
				m.maxRel = relErr
			}
		}
	}
	return m
}

func checkStrictTolerance(got, want []float32, tol float64) (errorMetrics, error) {
	if len(got) != len(want) {
		return errorMetrics{}, fmt.Errorf("length mismatch: got %d want %d", len(got), len(want))
	}
	m := compareOutputs(got, want)
	if m.hasNaN {
		return m, fmt.Errorf("output contains NaN")
	}
	if m.hasInf {
		return m, fmt.Errorf("output contains Inf")
	}
	if m.maxAbs > tol {
		return m, fmt.Errorf("max_abs_err=%.6g exceeds tol=%.6g (max_rel_err=%.6g)", m.maxAbs, tol, m.maxRel)
	}
	return m, nil
}

func TestForwardCorrectness(t *testing.T) {
	const fp32Tol = 1e-4

	cases := []struct {
		name string
		cfg  Config
	}{
		{
			name: "small_normalized",
			cfg:  SmallConfig(),
		},
		{
			name: "small_unnormalized",
			cfg: func() Config {
				c := SmallConfig()
				c.NormalizeTopK = false
				c.Seed ^= 0x1111
				return c
			}(),
		},
		{
			name: "asymmetric_32e_k6",
			cfg: Config{
				HiddenDim:      256,
				NumExperts:     32,
				TopK:           6,
				MoEInterDim:    96,
				SharedInterDim: 128,
				NormalizeTopK:  true,
				Seed:           0xabcdef0123456789,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			weights, err := NewSyntheticWeights(tc.cfg)
			if err != nil {
				t.Fatalf("NewSyntheticWeights: %v", err)
			}
			input := NewSyntheticInput(tc.cfg.HiddenDim, tc.cfg.Seed^0x55aa)

			ref, err := ForwardCPU(tc.cfg, weights, input)
			if err != nil {
				t.Fatalf("ForwardCPU: %v", err)
			}

			eng, err := NewEngine(tc.cfg, weights)
			if err != nil {
				t.Fatalf("NewEngine: %v", err)
			}

			outPersist, statsP, err := eng.Run(input, ModePersistent)
			if err != nil {
				t.Fatalf("Run(persistent): %v", err)
			}
			mP, err := checkStrictTolerance(outPersist, ref.Output, fp32Tol)
			if err != nil {
				t.Fatalf("persistent vs CPU failed: %v", err)
			}

			outBase, statsB, err := eng.Run(input, ModeBaseline)
			if err != nil {
				t.Fatalf("Run(baseline): %v", err)
			}
			mB, err := checkStrictTolerance(outBase, ref.Output, fp32Tol)
			if err != nil {
				t.Fatalf("baseline vs CPU failed: %v", err)
			}

			mPB, err := checkStrictTolerance(outPersist, outBase, 1e-5)
			if err != nil {
				t.Fatalf("persistent vs baseline mismatch: %v", err)
			}

			t.Logf("device=%q topk=%v scalar_gate=%.4f | persistent: max_abs=%.2e max_rel=%.2e (%v) | baseline: max_abs=%.2e max_rel=%.2e (%v) | p-vs-b max_abs=%.2e",
				statsP.DeviceName, ref.TopKIndices, ref.SharedScalarGate,
				mP.maxAbs, mP.maxRel, statsP.HostPerLayer,
				mB.maxAbs, mB.maxRel, statsB.HostPerLayer,
				mPB.maxAbs)
		})
	}
}

// TestMutationTurnsRed proves that deliberate semantic bugs injected into the
// Metal MoE kernels reliably fail the strict CPU-vs-GPU correctness check (RED).
func TestMutationTurnsRed(t *testing.T) {
	const fp32Tol = 1e-4

	cfg := SmallConfig()
	weights, err := NewSyntheticWeights(cfg)
	if err != nil {
		t.Fatalf("NewSyntheticWeights: %v", err)
	}
	input := NewSyntheticInput(cfg.HiddenDim, cfg.Seed^0xbeef)

	ref, err := ForwardCPU(cfg, weights, input)
	if err != nil {
		t.Fatalf("ForwardCPU: %v", err)
	}

	eng, err := NewEngine(cfg, weights)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	// Control: unmutated run MUST be GREEN.
	for _, mode := range []Mode{ModePersistent, ModeBaseline} {
		out, _, err := eng.RunWithMutation(input, mode, MutateNone)
		if err != nil {
			t.Fatalf("control Run(%s): %v", mode, err)
		}
		if _, err := checkStrictTolerance(out, ref.Output, fp32Tol); err != nil {
			t.Fatalf("control Run(%s) unexpectedly RED: %v", mode, err)
		}
	}

	mutations := []struct {
		name string
		flag MutationFlags
	}{
		{"skip_shared_scalar_gate", MutateSkipScalarGate},
		{"wrong_topk_routing", MutateWrongTopKRouting},
		{"zero_routed_weights", MutateZeroRoutedWeights},
		{"skip_shared_expert", MutateSkipSharedExpert},
	}

	for _, mut := range mutations {
		for _, mode := range []Mode{ModePersistent, ModeBaseline} {
			t.Run(fmt.Sprintf("%s/%s", mode, mut.name), func(t *testing.T) {
				out, _, err := eng.RunWithMutation(input, mode, mut.flag)
				if err != nil {
					t.Fatalf("RunWithMutation: %v", err)
				}
				m, checkErr := checkStrictTolerance(out, ref.Output, fp32Tol)
				if checkErr == nil {
					t.Fatalf("MUTATION ESCAPED: %s (%s) passed tolerance %.1e (max_abs=%.6g)",
						mut.name, mode, fp32Tol, m.maxAbs)
				}
				t.Logf("RED as expected (%s/%s): max_abs_err=%.6g max_rel_err=%.6g (> tol=%.1e)",
					mode, mut.name, m.maxAbs, m.maxRel, fp32Tol)
			})
		}
	}
}

type summaryStats struct {
	median float64
	iqr    float64
	p95    float64
	min    float64
	max    float64
}

func summarize(vals []float64) summaryStats {
	s := slices.Clone(vals)
	slices.Sort(s)
	n := len(s)
	pct := func(p float64) float64 {
		idx := p * float64(n-1)
		lo := int(math.Floor(idx))
		hi := int(math.Ceil(idx))
		if lo == hi {
			return s[lo]
		}
		frac := idx - float64(lo)
		return s[lo]*(1-frac) + s[hi]*frac
	}
	return summaryStats{
		median: pct(0.50),
		iqr:    pct(0.75) - pct(0.25),
		p95:    pct(0.95),
		min:    s[0],
		max:    s[n-1],
	}
}

// TestQwenA3BDecodeCorrectnessAndABBA verifies elementwise correctness on the
// Qwen-A3B-like decode shape (H=2048, E=64, K=8, MI=768, SI=768) and runs an
// ABBA-interleaved microbenchmark comparing ModeBaseline (A) vs ModePersistent (B).
func TestQwenA3BDecodeCorrectnessAndABBA(t *testing.T) {
	const (
		fp32Tol    = 1e-4
		warmupRuns = 3
		abbaBlocks = 10 // K=10 blocks -> N=20 trials per variant (A, B, B, A)
		batchIters = 100
	)

	cfg := QwenA3BDecodeConfig()
	weights, err := NewSyntheticWeights(cfg)
	if err != nil {
		t.Fatalf("NewSyntheticWeights: %v", err)
	}
	input := NewSyntheticInput(cfg.HiddenDim, cfg.Seed^0xfeed)

	ref, err := ForwardCPU(cfg, weights, input)
	if err != nil {
		t.Fatalf("ForwardCPU: %v", err)
	}

	eng, err := NewEngine(cfg, weights)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	// 1. Strict correctness verification on the full decode shape.
	outP, initStats, err := eng.Run(input, ModePersistent)
	if err != nil {
		t.Fatalf("Run(persistent): %v", err)
	}
	mP, err := checkStrictTolerance(outP, ref.Output, fp32Tol)
	if err != nil {
		t.Fatalf("Qwen-A3B persistent vs CPU failed: %v", err)
	}

	outB, _, err := eng.Run(input, ModeBaseline)
	if err != nil {
		t.Fatalf("Run(baseline): %v", err)
	}
	mB, err := checkStrictTolerance(outB, ref.Output, fp32Tol)
	if err != nil {
		t.Fatalf("Qwen-A3B baseline vs CPU failed: %v", err)
	}

	t.Logf("Qwen-A3B shape: H=%d E=%d K=%d MI=%d SI=%d | total_weights=%.2f MiB | active_bytes=%.2f MiB | gpu_alloc=%.2f MiB | device=%q | persistent_tgs=%d threads_per_tg=%d",
		cfg.HiddenDim, cfg.NumExperts, cfg.TopK, cfg.MoEInterDim, cfg.SharedInterDim,
		float64(cfg.TotalWeightBytes())/(1<<20),
		float64(cfg.ActiveBytes())/(1<<20),
		float64(initStats.AllocatedBytes)/(1<<20),
		initStats.DeviceName, initStats.PersistentTGs, initStats.ThreadsPerTG)
	t.Logf("Correctness vs CPU (tol=%.1e): persistent max_abs=%.2e max_rel=%.2e | baseline max_abs=%.2e max_rel=%.2e",
		fp32Tol, mP.maxAbs, mP.maxRel, mB.maxAbs, mB.maxRel)

	// 2. Warmup W=3 per variant.
	for range warmupRuns {
		if _, _, err := eng.RunBatch(input, ModeBaseline, batchIters); err != nil {
			t.Fatalf("warmup baseline: %v", err)
		}
		if _, _, err := eng.RunBatch(input, ModePersistent, batchIters); err != nil {
			t.Fatalf("warmup persistent: %v", err)
		}
	}

	// 3. K=10 ABBA blocks (A=baseline, B=persistent).
	var (
		baseHostUS []float64
		persHostUS []float64
		baseGPUUS  []float64
		persGPUUS  []float64
		blockRatio []float64
	)

	runTrial := func(mode Mode) (hostUS, gpuUS float64) {
		out, st, err := eng.RunBatch(input, mode, batchIters)
		if err != nil {
			t.Fatalf("RunBatch(%s): %v", mode, err)
		}
		// Anti-DCE: verify output matches CPU reference after every timed trial.
		if _, err := checkStrictTolerance(out, ref.Output, fp32Tol); err != nil {
			t.Fatalf("post-trial verification failed (%s): %v", mode, err)
		}
		return float64(st.HostPerLayer) / float64(time.Microsecond),
			float64(st.GPUPerLayer) / float64(time.Microsecond)
	}

	for range abbaBlocks {
		a1H, a1G := runTrial(ModeBaseline)
		b1H, b1G := runTrial(ModePersistent)
		b2H, b2G := runTrial(ModePersistent)
		a2H, a2G := runTrial(ModeBaseline)

		baseHostUS = append(baseHostUS, a1H, a2H)
		persHostUS = append(persHostUS, b1H, b2H)
		baseGPUUS = append(baseGPUUS, a1G, a2G)
		persGPUUS = append(persGPUUS, b1G, b2G)

		meanA := 0.5 * (a1H + a2H)
		meanB := 0.5 * (b1H + b2H)
		blockRatio = append(blockRatio, meanA/meanB)
	}

	activeGB := float64(cfg.ActiveBytes()) / 1e9
	sBaseH := summarize(baseHostUS)
	sPersH := summarize(persHostUS)
	sBaseG := summarize(baseGPUUS)
	sPersG := summarize(persGPUUS)
	sRatio := summarize(blockRatio)

	t.Logf("ABBA Microbenchmark (W=%d, K=%d blocks, N=%d trials/variant, %d iters/trial):",
		warmupRuns, abbaBlocks, len(baseHostUS), batchIters)
	t.Logf("  Baseline   host: median=%.2f µs/layer (IQR=%.2f, IQR/med=%.2f%%, p95=%.2f, min=%.2f, max=%.2f) | eff_bw=%.2f GB/s",
		sBaseH.median, sBaseH.iqr, 100*sBaseH.iqr/sBaseH.median, sBaseH.p95, sBaseH.min, sBaseH.max,
		activeGB/(sBaseH.median*1e-6))
	t.Logf("  Persistent host: median=%.2f µs/layer (IQR=%.2f, IQR/med=%.2f%%, p95=%.2f, min=%.2f, max=%.2f) | eff_bw=%.2f GB/s",
		sPersH.median, sPersH.iqr, 100*sPersH.iqr/sPersH.median, sPersH.p95, sPersH.min, sPersH.max,
		activeGB/(sPersH.median*1e-6))
	t.Logf("  Baseline   GPU : median=%.2f µs/layer (IQR=%.2f, p95=%.2f) | eff_bw=%.2f GB/s",
		sBaseG.median, sBaseG.iqr, sBaseG.p95, activeGB/(sBaseG.median*1e-6))
	t.Logf("  Persistent GPU : median=%.2f µs/layer (IQR=%.2f, p95=%.2f) | eff_bw=%.2f GB/s",
		sPersG.median, sPersG.iqr, sPersG.p95, activeGB/(sPersG.median*1e-6))
	t.Logf("  Paired speedup (baseline/persistent): median=%.3fx (IQR=%.3f, min=%.3fx, max=%.3fx)",
		sRatio.median, sRatio.iqr, sRatio.min, sRatio.max)
}

func BenchmarkPersistentMoE(b *testing.B) {
	benchmarkMode(b, ModePersistent)
}

func BenchmarkBaselineMoE(b *testing.B) {
	benchmarkMode(b, ModeBaseline)
}

func benchmarkMode(b *testing.B, mode Mode) {
	cfg := QwenA3BDecodeConfig()
	weights, err := NewSyntheticWeights(cfg)
	if err != nil {
		b.Fatalf("NewSyntheticWeights: %v", err)
	}
	input := NewSyntheticInput(cfg.HiddenDim, cfg.Seed^0xfeed)
	eng, err := NewEngine(cfg, weights)
	if err != nil {
		b.Fatalf("NewEngine: %v", err)
	}
	// Warmup
	if _, _, err := eng.RunBatch(input, mode, 10); err != nil {
		b.Fatalf("warmup: %v", err)
	}
	b.ResetTimer()
	const batch = 20
	for range b.N {
		if _, _, err := eng.RunBatch(input, mode, batch); err != nil {
			b.Fatalf("RunBatch: %v", err)
		}
	}
	b.StopTimer()
	totalLayers := float64(b.N * batch)
	usPerLayer := float64(b.Elapsed().Microseconds()) / totalLayers
	effGBs := (float64(cfg.ActiveBytes()) / 1e9) / (usPerLayer * 1e-6)
	b.ReportMetric(usPerLayer, "µs/layer")
	b.ReportMetric(effGBs, "eff-GB/s")
}
