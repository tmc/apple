//go:build darwin

package main

import (
	"errors"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal4"
)

func TestMLPParityAndBenchmark(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	caps := metal4.Probe(dev)
	if !caps.Ready() || !caps.Tensor || !caps.MachineLearningEncoder {
		t.Skipf("Metal 4 ML encoder not supported on %s", caps.DeviceName)
	}
	if _, err := exec.LookPath("xcrun"); err != nil {
		t.Skip("xcrun not available")
	}

	cfg := MLPConfig{Batch: 8, In: 64, Hidden: 128, Out: 64}
	params := MakeMLPParams(cfg)

	dir := t.TempDir()
	mlpkgPath := filepath.Join(dir, "mlp.mlpackage")
	mtlpkgPath := filepath.Join(dir, "mlp.mtlpackage")
	if err := WriteMLPPackage(mlpkgPath, params); err != nil {
		t.Fatalf("WriteMLPPackage: %v", err)
	}
	if err := metal4.BuildMLPackage(mlpkgPath, mtlpkgPath); err != nil {
		if errors.Is(err, metal4.ErrToolNotFound) {
			t.Skip(err)
		}
		t.Fatalf("BuildMLPackage: %v", err)
	}

	mlRunner, err := NewMLNetworkRunner(dev, mtlpkgPath, params)
	if err != nil {
		t.Fatalf("NewMLNetworkRunner: %v", err)
	}
	defer mlRunner.Close()

	computeRunner, err := NewComputeRunner(dev, params)
	if err != nil {
		t.Fatalf("NewComputeRunner: %v", err)
	}
	defer computeRunner.Close()

	if len(mlRunner.Bindings()) < 2 {
		t.Errorf("expected at least 2 reflected bindings, got %d", len(mlRunner.Bindings()))
	}

	cpuOut := CPUForward(params)
	compOut, err := computeRunner.RunOnce()
	if err != nil {
		t.Fatalf("computeRunner.RunOnce: %v", err)
	}
	mlOut, err := mlRunner.RunOnce()
	if err != nil {
		t.Fatalf("mlRunner.RunOnce: %v", err)
	}

	mlVsCPU, _ := compareSlices(mlOut, cpuOut)
	compVsCPU, _ := compareSlices(compOut, cpuOut)
	mlVsComp, _ := compareSlices(mlOut, compOut)
	t.Logf("max_abs: ML-vs-CPU=%.3e Compute-vs-CPU=%.3e ML-vs-Compute=%.3e heap=%d B",
		mlVsCPU, compVsCPU, mlVsComp, mlRunner.IntermediatesHeapSize())

	if mlVsCPU > 1e-4 {
		t.Fatalf("ML vs CPU max_abs %.3e > 1e-4", mlVsCPU)
	}
	if compVsCPU > 1e-4 {
		t.Fatalf("Compute vs CPU max_abs %.3e > 1e-4", compVsCPU)
	}

	// Smoke-test sync and pipelined benchmark paths.
	syncSt, err := mlRunner.BenchmarkSync(2, 10)
	if err != nil {
		t.Fatalf("BenchmarkSync: %v", err)
	}
	pipeSt, err := mlRunner.BenchmarkPipelined(2, 10)
	if err != nil {
		t.Fatalf("BenchmarkPipelined: %v", err)
	}
	t.Logf("ML sync p50=%.1fµs, pipelined mean=%.1fµs, alloc=%d->%d B",
		us(syncSt.P50), us(pipeSt.Mean), syncSt.AllocatorBytesBefore, syncSt.AllocatorBytesAfter)
}
