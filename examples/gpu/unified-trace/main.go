//go:build darwin

// Command unified-trace correlates Go runtime/trace (goroutines, GC STW pauses,
// lock waits, user regions), x/signpost intervals, and Metal GPU timestamps
// calibrated via MTLDevice.SampleTimestamps onto a single monotonic Mach clock
// using github.com/tmc/apple/x/unifiedtrace with zero cgo.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	cfg := DefaultConfig()
	steps := flag.Int("steps", cfg.Steps, "number of synthetic decode steps")
	elements := flag.Int("elements", cfg.Elements, "float32 elements per Metal dispatch")
	iters := flag.Uint("iters", uint(cfg.Iters), "inner FMA iterations per GPU thread")
	traceOut := flag.String("trace-out", "", "path to write Chrome Trace Event JSON (Perfetto / chrome://tracing)")
	goTraceOut := flag.String("gotrace-out", "", "optional path to write raw Go runtime/trace binary")
	flag.Parse()

	cfg.Steps = *steps
	cfg.Elements = *elements
	cfg.Iters = uint32(*iters)

	res, err := RunDecodeWorkload(cfg)
	if err != nil {
		log.Fatalf("unified-trace: %v", err)
	}

	sum := Summarize(res)
	PrintSummary(os.Stdout, res, sum)

	if *traceOut != "" {
		f, err := os.Create(*traceOut)
		if err != nil {
			log.Fatalf("unified-trace: create chrome trace: %v", err)
		}
		if err := res.Timeline.WriteChromeTrace(f); err != nil {
			f.Close()
			log.Fatalf("unified-trace: write chrome trace: %v", err)
		}
		if err := f.Close(); err != nil {
			log.Fatalf("unified-trace: close chrome trace: %v", err)
		}
		fmt.Fprintf(os.Stdout, "Wrote Chrome Trace Event JSON (%d events) to %s\n",
			len(res.Timeline.ChromeTrace().TraceEvents), *traceOut)
	}

	if *goTraceOut != "" {
		if err := os.WriteFile(*goTraceOut, res.Timeline.RawGoTrace, 0o644); err != nil {
			log.Fatalf("unified-trace: write go trace: %v", err)
		}
		fmt.Fprintf(os.Stdout, "Wrote raw Go runtime/trace (%d bytes) to %s\n",
			len(res.Timeline.RawGoTrace), *goTraceOut)
	}
}
