//go:build darwin

// Command flighttrace demonstrates an always-on Go 1.27 runtime/trace
// FlightRecorder anomaly-triggered post-mortem bundle on Apple Silicon with
// zero cgo and zero TCC prompts.
//
// It pairs a caller-owned trace.FlightRecorder and x/unifiedtrace.Ring with a
// synthetic Metal compute decode loop instrumented with pprof.Do labels,
// x/metalcounters GPU dispatch timestamps, coarse x/signpost intervals, and a
// 5 Hz x/mempressure + x/thermal sampler. When an injected latency spike
// exceeds the configured threshold, it captures a bounded snapshot and writes
// a self-contained post-mortem bundle (trace.out, timeline.json.gz,
// heap.pb.gz, goroutine.pb.gz).
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	cfg := DefaultConfig()
	outDir := flag.String("out", "", "directory to write the post-mortem bundle (defaults to a temporary directory)")
	steps := flag.Int("steps", cfg.Steps, "number of synthetic decode steps")
	spikeStep := flag.Int("spike-step", cfg.SpikeStep, "step index on which to inject a latency spike")
	threshold := flag.Duration("threshold", cfg.Threshold, "step latency threshold that triggers a flight-recorder snapshot")
	cooldown := flag.Duration("cooldown", cfg.Cooldown, "minimum interval between snapshot triggers")
	elements := flag.Int("elements", cfg.Elements, "float32 elements per Metal compute dispatch")
	iters := flag.Uint("iters", uint(cfg.Iters), "inner FMA iterations per GPU thread")
	flag.Parse()

	cfg.OutDir = *outDir
	cfg.Steps = *steps
	cfg.SpikeStep = *spikeStep
	cfg.Threshold = *threshold
	cfg.Cooldown = *cooldown
	cfg.Elements = *elements
	cfg.Iters = uint32(*iters)

	if cfg.OutDir == "" {
		dir, err := os.MkdirTemp("", "flighttrace-*")
		if err != nil {
			log.Fatalf("flighttrace: create temp bundle dir: %v", err)
		}
		cfg.OutDir = dir
	}

	res, err := Run(cfg)
	if err != nil {
		log.Fatalf("flighttrace: %v", err)
	}

	PrintSummary(os.Stdout, res)
	fmt.Fprintf(os.Stdout, "\nBundle written to %s\n", res.BundleDir)
}
