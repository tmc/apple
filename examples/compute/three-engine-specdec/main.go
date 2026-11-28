//go:build darwin

// Command three-engine-specdec demonstrates a zero-cgo, three-engine Apple
// Silicon speculative decoding pipeline composing:
//
//   - AMX/CPU (x/bnnsgraph + x/coremlcompiler): low-latency batch=1 autoregressive
//     draft block with a preallocated workspace (0 heap allocs/step).
//   - Apple Neural Engine (x/ane + x/zerocopy.SurfacePool): parallel K-token
//     FFN verification over zero-copy IOSurfaces.
//   - Metal 4 GPU (x/metal4 + x/metalcounters): concurrent draft scoring and
//     zero-copy target residual/RMSNorm + LM-head logits scoring via reusable
//     MTL4CommandAllocator rings and MTL4CounterHeap GPU timestamps.
//   - Unified Timeline (x/unifiedtrace): correlates Go runtime/trace, x/signpost,
//     and Metal 4 GPU timestamps onto one monotonic Mach clock with optional
//     Perfetto Chrome Trace Event JSON export (-trace-out).
//
//	go run ./examples/compute/three-engine-specdec
//	go run ./examples/compute/three-engine-specdec -k 4 -steps 32 -trace-out specdec.json
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"text/tabwriter"

	"github.com/tmc/apple/foundation"
)

func main() {
	cfg := DefaultConfig()
	dim := flag.Int("dim", cfg.Dim, "hidden dimension")
	hidden := flag.Int("hidden", cfg.Hidden, "AMX draft MLP intermediate dimension")
	vocab := flag.Int("vocab", cfg.Vocab, "LM head vocabulary size")
	k := flag.Int("k", cfg.K, "speculative draft tokens per round (K)")
	steps := flag.Int("steps", cfg.Steps, "measured speculative decode rounds")
	warmup := flag.Int("warmup", cfg.Warmup, "warmup rounds before measurement")
	draftDelta := flag.Float64("draft-delta", float64(cfg.DraftDelta), "draft vs target LM-head perturbation")
	traceOut := flag.String("trace-out", "", "optional path to write Perfetto / Chrome Trace Event JSON")
	goTraceOut := flag.String("gotrace-out", "", "optional path to write raw Go runtime/trace binary")
	flag.Parse()

	cfg.Dim = *dim
	cfg.Hidden = *hidden
	cfg.Vocab = *vocab
	cfg.K = *k
	cfg.Steps = *steps
	cfg.Warmup = *warmup
	cfg.DraftDelta = float32(*draftDelta)

	rep, err := RunThreeEngineSpecDec(cfg)
	if err != nil {
		log.Fatalf("three-engine-specdec: %v", err)
	}

	osVersion := foundation.GetProcessInfoClass().ProcessInfo().OperatingSystemVersionString()
	printReport(os.Stdout, osVersion, rep)

	if *traceOut != "" {
		f, err := os.Create(*traceOut)
		if err != nil {
			log.Fatalf("three-engine-specdec: create trace file: %v", err)
		}
		if err := rep.Timeline.WriteChromeTrace(f); err != nil {
			f.Close()
			log.Fatalf("three-engine-specdec: write chrome trace: %v", err)
		}
		if err := f.Close(); err != nil {
			log.Fatalf("three-engine-specdec: close trace file: %v", err)
		}
		fmt.Printf("\nWrote Perfetto / Chrome Trace Event JSON (%d events) to %s\n",
			len(rep.Timeline.ChromeTrace().TraceEvents), *traceOut)
	}

	if *goTraceOut != "" {
		if err := os.WriteFile(*goTraceOut, rep.Timeline.RawGoTrace, 0o644); err != nil {
			log.Fatalf("three-engine-specdec: write go trace: %v", err)
		}
		fmt.Printf("Wrote raw Go runtime/trace (%d bytes) to %s\n",
			len(rep.Timeline.RawGoTrace), *goTraceOut)
	}
}

func printReport(w io.Writer, osVersion string, rep *RunReport) {
	c := rep.Config
	fmt.Fprintf(w, "=== Three-Engine Apple Silicon Speculative Decode (CGO_ENABLED=0) ===\n")
	fmt.Fprintf(w, "Host OS:   %s\n", osVersion)
	fmt.Fprintf(w, "Device:    %s | K=%d | dim=%d | hidden=%d | vocab=%d | rounds=%d (warmup=%d)\n",
		rep.DeviceName, c.K, c.Dim, c.Hidden, c.Vocab, c.Steps, c.Warmup)
	fmt.Fprintf(w, "Engines:   AMX (x/bnnsgraph %d B, ws %d B, %.2f allocs/step) -> ANE (fp%d, spatial=%d) + Metal 4 (MTL4CounterHeap=%v)\n",
		rep.BNNSGraphBytes, rep.BNNSWorkspaceBytes, rep.BNNSAllocsPerStep,
		rep.ANEElemSize*8, rep.ANESpatial, rep.CounterHeapActive)
	fmt.Fprintf(w, "Zero-Copy: x/zerocopy.SurfacePool page aliasing verified=%v | MTL4CommandAllocator bytes: before=%d after=%d (delta=%d)\n\n",
		rep.ZeroCopyVerified, rep.AllocatorBytesBefore, rep.AllocatorBytesAfter,
		int64(rep.AllocatorBytesAfter)-int64(rep.AllocatorBytesBefore))

	fmt.Fprintf(w, "=== Numerical Parity vs float64 CPU Reference ===\n")
	fmt.Fprintf(w, "  AMX Draft (x/bnnsgraph, fp32):      max_abs_err = %.3e\n", rep.Parity.AMXDraftMaxErr)
	fmt.Fprintf(w, "  ANE FFN (x/ane, fp%d):              max_abs_err = %.3e\n", rep.Parity.ANEElemSize*8, rep.Parity.ANEFFNMaxErr)
	fmt.Fprintf(w, "  Metal 4 RMSNorm (zero-copy, fp32):  max_abs_err = %.3e\n", rep.Parity.Metal4VerifiedMaxErr)
	fmt.Fprintf(w, "  Metal 4 Logits (zero-copy, fp32):   max_abs_err = %.3e\n", rep.Parity.Metal4TargetLogitMaxErr)
	fmt.Fprintf(w, "  End-to-End Logits (incl. ANE fp%d): max_abs_err = %.3e\n", rep.Parity.ANEElemSize*8, rep.Parity.EndToEndLogitMaxErr)
	fmt.Fprintf(w, "  Token Parity:                       draft=%d/%d target=%d/%d exact_acceptance=%v\n\n",
		rep.Parity.DraftTokenMatches, rep.Parity.TotalCheckedTokens,
		rep.Parity.TargetTokenMatches, rep.Parity.TotalCheckedTokens,
		rep.Parity.ExactAcceptanceMatch)

	fmt.Fprintf(w, "=== Speculative Acceptance Summary ===\n")
	fmt.Fprintf(w, "  Drafted: %d | Accepted: %d (%.1f%%) | Emitted (incl. bonus): %d (%.2f tokens/round)\n\n",
		rep.TotalDraftedTokens, rep.TotalAcceptedTokens, rep.AcceptanceRate*100.0,
		rep.TotalEmittedTokens, rep.MeanTokensPerRound)

	fmt.Fprintf(w, "=== Per-Engine Latency Breakdown (µs) ===\n")
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "STAGE\tMEAN (µs)\tP50 (µs)\tP95 (µs)\tP99 (µs)")
	fmt.Fprintln(tw, "-----\t---------\t--------\t--------\t--------")
	rows := []struct {
		name string
		st   LatencyStats
	}{
		{"AMX Draft (per token, batch=1)", rep.AMXDraftPerToken},
		{fmt.Sprintf("AMX Draft (K=%d tokens + surface)", c.K), rep.AMXDraftPerRound},
		{"ANE Parallel Verify FFN (x/ane)", rep.ANEEval},
		{"Metal 4 Draft Score (GPU counter)", rep.Metal4DraftGPU},
		{"Metal 4 Verify + Logits (GPU counter)", rep.Metal4VerifyGPU},
		{"Full SpecDec Round (wall)", rep.RoundWall},
	}
	for _, r := range rows {
		fmt.Fprintf(tw, "%s\t%.2f\t%.2f\t%.2f\t%.2f\n",
			r.name, r.st.MeanUS, r.st.P50US, r.st.P95US, r.st.P99US)
	}
	tw.Flush()

	tl := rep.Timeline
	tlSum := tl.Summarize()
	fmt.Fprintf(w, "\n=== Unified Timeline & Cross-Engine Overlap (x/unifiedtrace) ===\n")
	fmt.Fprintf(w, "  Clock Calibration (%d samples): slope=%.9f drift=%+.2f ppm rms_res=%.1f ns monotonic=(cpu:%t gpu:%t)\n",
		len(tl.Calibration.Samples), tl.Calibration.Slope, tl.Calibration.DriftPPM,
		tl.Calibration.RMSResidualNS, tl.Calibration.MonotonicCPU, tl.Calibration.MonotonicGPU)
	fmt.Fprintf(w, "  Correlated Events:  signposts=%d gpu_events=%d go_regions=%d stw_pauses=%d\n",
		tlSum.SignpostCount, tlSum.GPUEventCount, tlSum.UserRegionCount, tlSum.STWCount)
	fmt.Fprintf(w, "  ANE || Metal 4 Overlap: GPU=%.1f µs (%.1f%% of Metal 4 draft GPU time) | Wall=%.1f µs (%.1f%% of ANE time)\n",
		float64(rep.Overlap.TotalGPUOverlapNS)/1e3,
		rep.Overlap.GPUOverlapFractionMetal*100.0,
		float64(rep.Overlap.TotalWallOverlapNS)/1e3,
		rep.Overlap.WallOverlapFractionANE*100.0)
	fmt.Fprintf(w, "  Go STW Overlap w/ GPU:  %.1f µs (wall=%.2f ms)\n",
		float64(rep.Overlap.STWOverlapGPUNS)/1e3, float64(tlSum.WallNS)/1e6)
}
