//go:build darwin

// Command metal4-ml-network compiles a 2-layer ReLU MLP in pure Go via
// x/coremlcompiler, converts it to a Metal 4 .mtlpackage, and executes it
// natively through x/metal4's MTL4MachineLearningCommandEncoder and MTLTensor
// APIs, verifying numerical parity against CPU and Metal 4 compute references
// and benchmarking p50/p95/p99 latency.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal4"
)

func main() {
	batch := flag.Int("batch", 16, "batch size")
	inDim := flag.Int("in", 128, "input feature dimension")
	hiddenDim := flag.Int("hidden", 256, "hidden layer dimension")
	outDim := flag.Int("out", 128, "output feature dimension")
	steps := flag.Int("steps", 200, "benchmark steps (N)")
	warmup := flag.Int("warmup", 20, "warmup steps")
	flag.Parse()

	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		fmt.Fprintln(os.Stderr, "metal4-ml-network: no Metal device found")
		os.Exit(1)
	}

	osVersion := foundation.GetProcessInfoClass().ProcessInfo().OperatingSystemVersionString()
	caps := metal4.Probe(dev)
	fmt.Printf("=== Metal 4 ML Network Demo ===\n")
	fmt.Printf("  macOS:                  %s\n", osVersion)
	fmt.Printf("  GPU:                    %s (unified=%v)\n", caps.DeviceName, caps.UnifiedMemory)
	fmt.Printf("  Metal 4 Ready:          %v (Tensor=%v, MLEncoder=%v)\n",
		caps.Ready(), caps.Tensor, caps.MachineLearningEncoder)

	if !caps.Ready() || !caps.Tensor || !caps.MachineLearningEncoder {
		fmt.Println("\nMetal 4 ML encoder/tensor support is not available on this host.")
		return
	}

	cfg := MLPConfig{Batch: *batch, In: *inDim, Hidden: *hiddenDim, Out: *outDim}
	params := MakeMLPParams(cfg)

	tmpDir, err := os.MkdirTemp("", "metal4-ml-network-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-network: mktemp: %v\n", err)
		os.Exit(1)
	}
	defer os.RemoveAll(tmpDir)

	mlpkgPath := filepath.Join(tmpDir, "mlp.mlpackage")
	mtlpkgPath := filepath.Join(tmpDir, "mlp.mtlpackage")

	tBuild := time.Now()
	if err := WriteMLPPackage(mlpkgPath, params); err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-network: write .mlpackage: %v\n", err)
		os.Exit(1)
	}
	if err := metal4.BuildMLPackage(mlpkgPath, mtlpkgPath); err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-network: build .mtlpackage: %v\n", err)
		os.Exit(1)
	}
	buildDur := time.Since(tBuild)

	tCompile := time.Now()
	mlRunner, err := NewMLNetworkRunner(dev, mtlpkgPath, params)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-network: init ML runner: %v\n", err)
		os.Exit(1)
	}
	defer mlRunner.Close()
	compileDur := time.Since(tCompile)

	computeRunner, err := NewComputeRunner(dev, params)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-network: init compute runner: %v\n", err)
		os.Exit(1)
	}
	defer computeRunner.Close()

	fmt.Printf("\n=== Compiled 2-Layer ReLU MLP ([%d,%d] -> [%d,%d] -> [%d,%d]) ===\n",
		cfg.Batch, cfg.In, cfg.Batch, cfg.Hidden, cfg.Batch, cfg.Out)
	fmt.Printf("  .mlpackage -> .mtlpackage: %s\n", buildDur.Round(time.Millisecond))
	fmt.Printf("  MTL4Compiler ML PSO:       %s\n", compileDur.Round(time.Millisecond))
	fmt.Printf("  IntermediatesHeapSize:     %d bytes\n", mlRunner.IntermediatesHeapSize())
	for _, b := range mlRunner.Bindings() {
		fmt.Printf("  Binding[%d]:                name=%q access=%s dtype=%s shape=%v\n",
			b.Index, b.Name, b.Access, b.DType, b.Shape)
	}

	// 1. Numerical parity check.
	cpuOut := CPUForward(params)
	compOut, err := computeRunner.RunOnce()
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-network: compute RunOnce: %v\n", err)
		os.Exit(1)
	}
	mlOut, err := mlRunner.RunOnce()
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-network: ML RunOnce: %v\n", err)
		os.Exit(1)
	}

	mlVsCPU, mlVsCPURMS := compareSlices(mlOut, cpuOut)
	compVsCPU, compVsCPURMS := compareSlices(compOut, cpuOut)
	mlVsComp, mlVsCompRMS := compareSlices(mlOut, compOut)

	fmt.Printf("\n=== Numerical Parity ===\n")
	fmt.Printf("  Metal 4 ML vs CPU:      max_abs=%.3e rms=%.3e\n", mlVsCPU, mlVsCPURMS)
	fmt.Printf("  Metal 4 Compute vs CPU: max_abs=%.3e rms=%.3e\n", compVsCPU, compVsCPURMS)
	fmt.Printf("  Metal 4 ML vs Compute:  max_abs=%.3e rms=%.3e\n", mlVsComp, mlVsCompRMS)

	// 2. Latency & throughput benchmarks.
	compSync, err := computeRunner.BenchmarkSync(*warmup, *steps)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-network: compute sync bench: %v\n", err)
		os.Exit(1)
	}
	mlSync, err := mlRunner.BenchmarkSync(*warmup, *steps)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-network: ML sync bench: %v\n", err)
		os.Exit(1)
	}
	compPipe, err := computeRunner.BenchmarkPipelined(*warmup, *steps)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-network: compute pipelined bench: %v\n", err)
		os.Exit(1)
	}
	mlPipe, err := mlRunner.BenchmarkPipelined(*warmup, *steps)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-network: ML pipelined bench: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n=== Inference Latency Benchmark (N=%d steps, warmup=%d) ===\n", *steps, *warmup)
	fmt.Printf("%-30s %9s %9s %9s %9s %9s\n", "Path", "encode", "mean", "p50", "p95", "p99")
	for _, st := range []StepStats{compSync, mlSync, compPipe, mlPipe} {
		fmt.Printf("%-30s %8.1fµs %8.1fµs %8.1fµs %8.1fµs %8.1fµs\n",
			st.Label,
			us(st.EncodeMean), us(st.Mean), us(st.P50), us(st.P95), us(st.P99))
	}

	fmt.Printf("\nSummary:\n")
	fmt.Printf("  Sync p50 ratio (Compute/ML):       %.2fx\n", float64(compSync.P50)/float64(mlSync.P50))
	fmt.Printf("  Pipelined mean ratio (Compute/ML): %.2fx\n", float64(compPipe.Mean)/float64(mlPipe.Mean))
	fmt.Printf("  MTL4CommandAllocator size (ML sync): before=%d B, after=%d B (delta=%d B over %d resets)\n",
		mlSync.AllocatorBytesBefore, mlSync.AllocatorBytesAfter,
		int64(mlSync.AllocatorBytesAfter)-int64(mlSync.AllocatorBytesBefore), *steps)
}

func us(d time.Duration) float64 { return float64(d) / float64(time.Microsecond) }
