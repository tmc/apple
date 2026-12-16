//go:build darwin

// Command hybriddecode probes hybrid ANE prefill to Metal GPU decode with
// zero-copy IOSurface KV-cache handoff, multi-step CPU-oracle parity checks,
// an intentionally stale-cache negative control, placement evidence, and
// matched-work latency/throughput comparisons.
//
//	go run ./examples/ane/hybriddecode
//	go run ./examples/ane/hybriddecode -dim 64 -heads 4 -prefill 16 -decode 6 -iters 10
package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"slices"
	"time"

	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/telemetry"
)

func main() {
	log.SetFlags(0)
	dim := flag.Int("dim", 64, "model width")
	heads := flag.Int("heads", 4, "attention heads")
	hidden := flag.Int("hidden", 128, "FFN hidden width")
	vocab := flag.Int("vocab", 128, "vocabulary size")
	prefill := flag.Int("prefill", 16, "prompt length for ANE prefill")
	decode := flag.Int("decode", 6, "forced decode tokens after prefill")
	warmup := flag.Int("warmup", 2, "warmup iterations before explicit state reset")
	iters := flag.Int("iters", 10, "timed benchmark iterations")
	tol := flag.Float64("tol", 0.08, "max abs logit tolerance vs float64 CPU oracle (fp16 ANE prefill)")
	flag.Parse()

	if *dim <= 0 || *heads <= 0 || *dim%*heads != 0 {
		log.Fatalf("dim (%d) must be positive and divisible by heads (%d)", *dim, *heads)
	}
	if *hidden <= 0 || *vocab <= 0 || *prefill <= 0 || *decode <= 0 {
		log.Fatalf("hidden, vocab, prefill, and decode must all be positive")
	}

	cfg := modelConfig{
		Dim:        *dim,
		Heads:      *heads,
		Hidden:     *hidden,
		Vocab:      *vocab,
		PrefillLen: *prefill,
		DecodeLen:  *decode,
	}
	if err := run(cfg, *warmup, *iters, *tol); err != nil {
		log.Fatal(err)
	}
}

func run(cfg modelConfig, warmup, iters int, tol float64) error {
	// 1. Placement probe before compilation.
	info, err := ane.Probe()
	if err != nil {
		return fmt.Errorf("ane probe: %w", err)
	}
	fmt.Printf("placement: product=%q arch=%q hasANE=%v cores=%d numANEs=%d isVM=%v\n",
		info.Product, info.Architecture, info.HasANE, info.NumCores, info.NumANEs, info.IsVM)
	if !info.HasANE {
		return fmt.Errorf("CPU_FALLBACK: host reports no ANE hardware (hasANE=false)")
	}
	if info.IsVM {
		fmt.Printf("WARNING: running in a VM (isVM=true); ANE execution may be virtualized or fallback\n")
	}

	weights := newModelWeights(cfg)
	prompt := makePromptTokens(cfg.Vocab, cfg.PrefillLen, 0)
	stalePrompt := makePromptTokens(cfg.Vocab, cfg.PrefillLen, 7)
	forced := makeForcedTokens(cfg.Vocab, cfg.DecodeLen)

	fmt.Printf("model: dim=%d heads=%d hidden=%d vocab=%d prefill=%d decode=%d\n",
		cfg.Dim, cfg.Heads, cfg.Hidden, cfg.Vocab, cfg.PrefillLen, cfg.DecodeLen)

	// 2. Build hybrid ANE prefill + Metal decode engine.
	eng, err := newHybridEngine(cfg, weights)
	if err != nil {
		return err
	}
	defer eng.Close()

	ci := telemetry.ProbeClientInfo(eng.aneClient)
	diag := telemetry.ProbeDiagnostics(eng.prefill)
	fmt.Printf("ane client: arch=%q cores=%d numANEs=%d boardType=%d\n",
		ci.ArchitectureStr, ci.NumCores, ci.NumANEs, ci.BoardType)
	fmt.Printf("ane model: class=%q handle=0x%x state=%d inputs=%d outputs=%d\n",
		diag.ProgramClass, diag.ProgramHandle, diag.ModelState,
		eng.prefill.NumInputs(), eng.prefill.NumOutputs())
	fmt.Printf("ane surfaces: k_cache=%d(stride=%d) out=%d(stride=%d) v_cache=%d(stride=%d)\n",
		eng.kIdx, eng.kLayout.PlaneStride, eng.outIdx, eng.outLayout.PlaneStride,
		eng.vIdx, eng.vLayout.PlaneStride)
	fmt.Printf("metal device: %s\n", eng.devName)

	// Prove zero-copy IOSurface <-> Metal buffer page aliasing.
	if err := eng.verifyZeroCopyHandoff(); err != nil {
		return fmt.Errorf("zero-copy handoff verification failed: %w", err)
	}
	fmt.Println("handoff: zero-copy IOSurface<->MTLBuffer aliasing verified for k_cache, v_cache, out")

	// Direct ANE hardware telemetry sample (note: HWExecutionNS is 0 on unentitled hosts).
	hwStats, hwErr := telemetry.EvalWithStats(eng.prefill)
	if hwErr != nil {
		fmt.Printf("ane telemetry: EvalWithStats error: %v\n", hwErr)
	} else {
		fmt.Printf("ane telemetry: hw_exec_ns=%d entries=%d counters=%d (hw_exec_ns=0 is expected on unentitled hosts; ModelTypeMIL dispatches directly to _ANEInMemoryModel without CoreML CPU fallback)\n",
			hwStats.HWExecutionNS, hwStats.PerfStatsEntries, len(hwStats.PerfCounters))
	}

	// 3. CPU baseline oracle.
	oracle := cpuRun(cfg, weights, prompt, forced)

	// 4. Warmup hybrid path, then explicitly reset all state.
	for i := 0; i < warmup; i++ {
		if _, err := eng.run(prompt, forced); err != nil {
			return fmt.Errorf("warmup %d: %w", i, err)
		}
	}
	if err := eng.resetState(); err != nil {
		return fmt.Errorf("post-warmup reset: %w", err)
	}
	fmt.Printf("warmup: completed %d iteration(s) and explicitly reset KV/scratch state\n\n", warmup)

	// 5. Verified hybrid run: check boundary (step 0) + all forced decode tokens.
	got, err := eng.run(prompt, forced)
	if err != nil {
		return fmt.Errorf("verified hybrid run: %w", err)
	}

	fmt.Println("parity vs float64 CPU oracle:")
	for step := range oracle.Logits {
		m := compareLogits(got.Logits[step], oracle.Logits[step])
		label := "boundary (token 0)"
		if step > 0 {
			label = fmt.Sprintf("decode step %d (tok=%d)", step, forced[step-1])
		}
		fmt.Printf("  %-24s max|diff|=%.5f rms=%.5f cos=%.6f top1=%d/%d match=%v\n",
			label, m.maxAbs, m.rms, m.cosine, m.gotArgmax, m.wantArgmax, m.gotArgmax == m.wantArgmax)
		if m.maxAbs > tol {
			return fmt.Errorf("parity failed at %s: max|diff|=%.5f > tol=%.5f", label, m.maxAbs, tol)
		}
	}

	// 6. Intentionally stale-cache negative control.
	// Prefill a different prompt into ANE's IOSurfaces, clear only Metal's
	// decode scratch, and run Metal decode for the target prompt's forced
	// tokens WITHOUT re-running target prefill. Parity MUST fail.
	if err := eng.resetState(); err != nil {
		return fmt.Errorf("stale-control reset: %w", err)
	}
	if _, err := eng.runPrefill(stalePrompt); err != nil {
		return fmt.Errorf("stale-control prefill: %w", err)
	}
	staleLogits, _, _ := eng.runDecodeFromCurrentCache(forced)

	staleBoundary := compareLogits(staleLogits[0], oracle.Logits[0])
	maxStaleDecode := 0.0
	for step := 1; step < len(oracle.Logits); step++ {
		m := compareLogits(staleLogits[step], oracle.Logits[step])
		if m.maxAbs > maxStaleDecode {
			maxStaleDecode = m.maxAbs
		}
	}
	fmt.Printf("\nnegative control (stale ANE KV cache from different prompt):\n")
	fmt.Printf("  boundary max|diff|=%.5f (tol=%.5f), max decode max|diff|=%.5f\n",
		staleBoundary.maxAbs, tol, maxStaleDecode)
	if staleBoundary.maxAbs <= tol || maxStaleDecode <= tol {
		return fmt.Errorf("negative control FAILED: stale KV cache still matched oracle (boundary=%.5f decode=%.5f tol=%.5f); test is not sensitive to broken cache handoff",
			staleBoundary.maxAbs, maxStaleDecode, tol)
	}
	fmt.Println("  PASS: stale KV cache cleanly failed parity at both boundary and decode steps")

	// 7. Matched-work latency and throughput benchmark.
	if iters <= 0 {
		return nil
	}
	cpuPrefill := make([]time.Duration, 0, iters)
	cpuDecode := make([]time.Duration, 0, iters)
	cpuTotal := make([]time.Duration, 0, iters)

	hybPrefill := make([]time.Duration, 0, iters)
	hybHandoff := make([]time.Duration, 0, iters)
	hybDecode := make([]time.Duration, 0, iters)
	hybTotal := make([]time.Duration, 0, iters)

	for i := 0; i < iters; i++ {
		cRes := cpuRun(cfg, weights, prompt, forced)
		cpuPrefill = append(cpuPrefill, cRes.PrefillDur)
		cpuDecode = append(cpuDecode, cRes.DecodeDur)
		cpuTotal = append(cpuTotal, cRes.TotalDur)

		if err := eng.resetState(); err != nil {
			return fmt.Errorf("bench iter %d reset: %w", i, err)
		}
		hRes, err := eng.run(prompt, forced)
		if err != nil {
			return fmt.Errorf("bench iter %d hybrid: %w", i, err)
		}
		hybPrefill = append(hybPrefill, hRes.PrefillDur)
		hybHandoff = append(hybHandoff, hRes.HandoffDur)
		hybDecode = append(hybDecode, hRes.DecodeDur)
		hybTotal = append(hybTotal, hRes.TotalDur)
	}

	totalToks := float64(cfg.PrefillLen + cfg.DecodeLen)
	decodeToks := float64(cfg.DecodeLen)

	cMedTotal := medianDur(cpuTotal)
	cMedDec := medianDur(cpuDecode)
	hMedTotal := medianDur(hybTotal)
	hMedDec := medianDur(hybDecode)

	fmt.Printf("\nmatched-work benchmark (%d iterations, prefill=%d + decode=%d tokens, includes packing/transfers):\n",
		iters, cfg.PrefillLen, cfg.DecodeLen)
	fmt.Printf("  CPU baseline: prefill p50=%v  decode p50=%v  total p50=%v (p95=%v)  decode=%.1f tok/s  total=%.1f tok/s\n",
		medianDur(cpuPrefill), cMedDec, cMedTotal, p95Dur(cpuTotal),
		decodeToks/cMedDec.Seconds(), totalToks/cMedTotal.Seconds())
	fmt.Printf("  Hybrid ANE+Metal: prefill p50=%v  handoff+step0 p50=%v  decode p50=%v  total p50=%v (p95=%v)  decode=%.1f tok/s  total=%.1f tok/s\n",
		medianDur(hybPrefill), medianDur(hybHandoff), hMedDec, hMedTotal, p95Dur(hybTotal),
		decodeToks/hMedDec.Seconds(), totalToks/hMedTotal.Seconds())

	return nil
}

type logitMetrics struct {
	maxAbs     float64
	rms        float64
	cosine     float64
	gotArgmax  int
	wantArgmax int
}

func compareLogits(got, want []float32) logitMetrics {
	var maxAbs, sumSq, dot, normG, normW float64
	gMax, wMax := 0, 0
	for i := range want {
		g, w := float64(got[i]), float64(want[i])
		d := math.Abs(g - w)
		if d > maxAbs {
			maxAbs = d
		}
		sumSq += d * d
		dot += g * w
		normG += g * g
		normW += w * w
		if got[i] > got[gMax] {
			gMax = i
		}
		if want[i] > want[wMax] {
			wMax = i
		}
	}
	cos := 0.0
	if normG > 0 && normW > 0 {
		cos = dot / (math.Sqrt(normG) * math.Sqrt(normW))
	}
	return logitMetrics{
		maxAbs:     maxAbs,
		rms:        math.Sqrt(sumSq / float64(len(want))),
		cosine:     cos,
		gotArgmax:  gMax,
		wantArgmax: wMax,
	}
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
