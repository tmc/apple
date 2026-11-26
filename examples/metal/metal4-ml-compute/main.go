//go:build darwin

// Command metal4-ml-compute evaluates the Metal 4 compute/ML fast path
// (via github.com/tmc/apple/x/metal4) side-by-side against a Metal 3
// MTLCommandBuffer baseline on a decode-loop RMSNorm + SiLU-gated residual
// micro-step.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal4"
)

func main() {
	batch := flag.Int("batch", 1, "decode batch size")
	hidden := flag.Int("hidden", 4096, "hidden dimension size")
	layers := flag.Int("layers", 4, "RMSNorm+SiLU layers per decode step")
	steps := flag.Int("steps", 200, "benchmark steps (N)")
	warmup := flag.Int("warmup", 20, "warmup steps")
	flag.Parse()

	device := metal.MTLCreateSystemDefaultDevice()
	if device.GetID() == 0 {
		fmt.Fprintln(os.Stderr, "metal4-ml-compute: no Metal device found")
		os.Exit(1)
	}

	osVersion := foundation.GetProcessInfoClass().ProcessInfo().OperatingSystemVersionString()
	caps := metal4.Probe(device)
	printCapabilities(osVersion, caps)

	if !caps.Ready() {
		fmt.Println("\nMetal 4 is not supported on this host; skipping Metal 4 benchmark.")
		return
	}

	lib, err := device.NewLibraryWithSourceOptionsError(decodeKernelSource, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-compute: compile MSL library: %v\n", err)
		os.Exit(1)
	}

	inputs := makeDecodeInputs(*batch, *hidden, *layers, 1e-5)
	cpuRef := cpuDecodeMicroStep(inputs)

	m3, err := NewMetal3Runner(device, lib, inputs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-compute: %v\n", err)
		os.Exit(1)
	}
	m4, err := NewMetal4Runner(device, lib, inputs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-compute: %v\n", err)
		os.Exit(1)
	}
	defer m4.Close()

	// 1. Numerical parity check.
	m3Out := m3.RunOnce()
	m4Out, err := m4.RunOnce()
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-compute: metal4 RunOnce: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n=== Numerical Parity (batch=%d, hidden=%d, layers=%d) ===\n", *batch, *hidden, *layers)
	fmt.Printf("  Metal 3 vs CPU:     %s\n", compareSlices(m3Out, cpuRef))
	fmt.Printf("  Metal 4 vs CPU:     %s\n", compareSlices(m4Out, cpuRef))
	fmt.Printf("  Metal 4 vs Metal 3: %s\n", compareSlices(m4Out, m3Out))

	// 2. MTLTensor + MTL4MachineLearningCommandEncoder probe.
	probeRes, err := ProbeTensorAndML(device)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-compute: tensor/ML probe: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("\n=== MTLTensor & MTL4MachineLearningCommandEncoder Probe ===\n")
	fmt.Printf("  MTLTensor shape:         %dx%d float32 (allocated=%d bytes)\n",
		probeRes.Shape[0], probeRes.Shape[1], probeRes.AllocatedBytes)
	fmt.Printf("  GPU CopyFromTensor:      exact_match=%v\n", probeRes.GPUCopyExactMatch)
	fmt.Printf("  Buffer-backed MTLTensor: %v\n", probeRes.BufferBackedTensor)
	fmt.Printf("  MTL4MLEncoder created:   %v\n", probeRes.MLEncoderCreated)
	fmt.Printf("  Note: %s\n", probeRes.MLDispatchNote)

	// 3. Latency & throughput benchmark.
	m3Sync := m3.BenchmarkSync(*warmup, *steps)
	m4Sync, err := m4.BenchmarkSync(*warmup, *steps)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-compute: metal4 sync bench: %v\n", err)
		os.Exit(1)
	}
	m3Pipe := m3.BenchmarkPipelined(*warmup, *steps)
	m4Pipe, err := m4.BenchmarkPipelined(*warmup, *steps)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metal4-ml-compute: metal4 pipelined bench: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n=== Decode Micro-Step Benchmark (N=%d steps, warmup=%d, %d dispatches/step) ===\n",
		*steps, *warmup, *layers*2)
	fmt.Printf("%-34s %9s %9s %9s %9s %9s\n", "Path", "encode", "mean", "p50", "p95", "p99")
	for _, st := range []StepStats{m3Sync, m4Sync, m3Pipe, m4Pipe} {
		fmt.Printf("%-34s %8.1fµs %8.1fµs %8.1fµs %8.1fµs %8.1fµs\n",
			st.Label,
			us(st.EncodeMean), us(st.Mean), us(st.P50), us(st.P95), us(st.P99))
	}

	syncSpeedup := float64(m3Sync.P50) / float64(m4Sync.P50)
	pipeSpeedup := float64(m3Pipe.Mean) / float64(m4Pipe.Mean)
	fmt.Printf("\nSummary:\n")
	fmt.Printf("  Sync p50 ratio (M3/M4):       %.2fx\n", syncSpeedup)
	fmt.Printf("  Pipelined mean ratio (M3/M4): %.2fx\n", pipeSpeedup)
	fmt.Printf("  MTL4CommandAllocator size (sync 1-alloc):   before=%d B, after=%d B (delta=%d B over %d resets)\n",
		m4Sync.AllocatorBytesBefore, m4Sync.AllocatorBytesAfter,
		int64(m4Sync.AllocatorBytesAfter)-int64(m4Sync.AllocatorBytesBefore), *steps)
	fmt.Printf("  MTL4CommandAllocator size (3-alloc ring):   before=%d B, after=%d B\n",
		m4Pipe.AllocatorBytesBefore, m4Pipe.AllocatorBytesAfter)
}

func printCapabilities(osVersion string, c metal4.Capabilities) {
	fmt.Println("=== Host OS & Metal 4 Capabilities ===")
	fmt.Printf("  OS:                             %s\n", osVersion)
	fmt.Printf("  GPU:                            %s\n", c.DeviceName)
	fmt.Printf("  Unified Memory:                 %v\n", c.UnifiedMemory)
	fmt.Printf("  Max Buffer Length:              %.1f GiB\n", float64(c.MaxBufferLength)/(1<<30))
	fmt.Printf("  Recommended Max Working Set:    %.1f GiB\n", float64(c.RecommendedMaxWorkingSetSize)/(1<<30))
	fmt.Printf("  Families:                       Apple9=%v Metal3=%v Metal4=%v\n",
		c.SupportsApple9, c.SupportsMetal3, c.SupportsMetal4)
	fmt.Printf("  MTL4CommandQueue:               %v\n", c.CommandQueue)
	fmt.Printf("  MTL4CommandAllocator:           %v\n", c.CommandAllocator)
	fmt.Printf("  MTL4ArgumentTable:              %v\n", c.ArgumentTable)
	fmt.Printf("  MTL4ComputeCommandEncoder:      %v\n", c.ComputeEncoder)
	fmt.Printf("  MTLResidencySet:                %v\n", c.ResidencySet)
	fmt.Printf("  MTLTensor:                      %v\n", c.Tensor)
	fmt.Printf("  MTL4MachineLearningCmdEncoder:  %v\n", c.MachineLearningEncoder)
	for _, note := range c.Notes {
		fmt.Printf("  Note: %s\n", note)
	}
}

func us(d time.Duration) float64 {
	return float64(d) / float64(time.Microsecond)
}
