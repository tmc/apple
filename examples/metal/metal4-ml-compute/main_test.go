//go:build darwin

package main

import (
	"testing"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal4"
)

func requireMetal4Device(t *testing.T) (metal.MTLDevice, metal.MTLLibrary) {
	t.Helper()
	device := metal.MTLCreateSystemDefaultDevice()
	if device.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	if !metal4.Probe(device).Ready() {
		t.Skipf("device %q does not support Metal 4", device.Name())
	}
	lib, err := device.NewLibraryWithSourceOptionsError(decodeKernelSource, nil)
	if err != nil {
		t.Fatalf("compile MSL library: %v", err)
	}
	return device, lib
}

func TestHostCapabilities(t *testing.T) {
	device := metal.MTLCreateSystemDefaultDevice()
	if device.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	caps := metal4.Probe(device)
	t.Logf("GPU=%s Metal3=%v Metal4=%v Queue=%v Alloc=%v ArgTable=%v Compute=%v ResidencySet=%v Tensor=%v MLEncoder=%v",
		caps.DeviceName, caps.SupportsMetal3, caps.SupportsMetal4,
		caps.CommandQueue, caps.CommandAllocator, caps.ArgumentTable,
		caps.ComputeEncoder, caps.ResidencySet, caps.Tensor, caps.MachineLearningEncoder)

	if caps.DeviceName == "" {
		t.Fatal("expected non-empty Metal device name")
	}
	if caps.SupportsMetal4 && !caps.Ready() {
		t.Fatalf("Metal 4 reported supported, but core primitives missing: %+v", caps)
	}
}

func TestNumericalParity(t *testing.T) {
	device, lib := requireMetal4Device(t)

	cases := []struct {
		name   string
		batch  int
		hidden int
		layers int
	}{
		{"small_single_layer", 1, 256, 1},
		{"decode_4096_4layers", 1, 4096, 4},
		{"batched_1024_3layers", 4, 1024, 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := makeDecodeInputs(tc.batch, tc.hidden, tc.layers, 1e-5)
			cpuRef := cpuDecodeMicroStep(in)

			m3, err := NewMetal3Runner(device, lib, in)
			if err != nil {
				t.Fatalf("NewMetal3Runner: %v", err)
			}
			m4, err := NewMetal4Runner(device, lib, in)
			if err != nil {
				t.Fatalf("NewMetal4Runner: %v", err)
			}
			defer m4.Close()

			m3Out := m3.RunOnce()
			m4Out, err := m4.RunOnce()
			if err != nil {
				t.Fatalf("Metal4 RunOnce: %v", err)
			}

			m3Diff := compareSlices(m3Out, cpuRef)
			m4Diff := compareSlices(m4Out, cpuRef)
			crossDiff := compareSlices(m4Out, m3Out)

			t.Logf("M3 vs CPU: %s", m3Diff)
			t.Logf("M4 vs CPU: %s", m4Diff)
			t.Logf("M4 vs M3:  %s", crossDiff)

			const tol = 1e-5
			if m3Diff.MaxAbsErr > tol {
				t.Errorf("Metal 3 vs CPU max_abs=%g exceeds %g", m3Diff.MaxAbsErr, tol)
			}
			if m4Diff.MaxAbsErr > tol {
				t.Errorf("Metal 4 vs CPU max_abs=%g exceeds %g", m4Diff.MaxAbsErr, tol)
			}
			if crossDiff.MaxAbsErr > 1e-6 {
				t.Errorf("Metal 4 vs Metal 3 max_abs=%g exceeds 1e-6", crossDiff.MaxAbsErr)
			}
		})
	}
}

func TestAllocatorReuseBounded(t *testing.T) {
	device, lib := requireMetal4Device(t)

	in := makeDecodeInputs(1, 2048, 2, 1e-5)
	m4, err := NewMetal4Runner(device, lib, in)
	if err != nil {
		t.Fatalf("NewMetal4Runner: %v", err)
	}
	defer m4.Close()

	st, err := m4.BenchmarkSync(10, 120)
	if err != nil {
		t.Fatalf("BenchmarkSync: %v", err)
	}
	t.Logf("allocator allocatedSize: before=%d B after=%d B across %d resets",
		st.AllocatorBytesBefore, st.AllocatorBytesAfter, st.Steps)

	if st.AllocatorBytesBefore == 0 {
		t.Errorf("expected non-zero allocator size after warmup")
	}
	if st.AllocatorBytesAfter != st.AllocatorBytesBefore {
		t.Errorf("expected stable allocator size across %d resets: before=%d after=%d",
			st.Steps, st.AllocatorBytesBefore, st.AllocatorBytesAfter)
	}
}

func TestMTLTensorCopyAndMLProbe(t *testing.T) {
	device, _ := requireMetal4Device(t)

	res, err := ProbeTensorAndML(device)
	if err != nil {
		t.Fatalf("ProbeTensorAndML: %v", err)
	}
	t.Logf("MTLTensor %dx%d allocated=%d B gpu_copy_exact=%v buffer_backed=%v ml_encoder=%v",
		res.Shape[0], res.Shape[1], res.AllocatedBytes,
		res.GPUCopyExactMatch, res.BufferBackedTensor, res.MLEncoderCreated)

	if !res.GPUCopyExactMatch {
		t.Fatal("MTLTensor GPU copy readback did not match input")
	}
	if !res.MLEncoderCreated {
		t.Fatal("expected MTL4MachineLearningCommandEncoder to be created on Metal 4 host")
	}
}

func TestBenchmarkMetal4VsMetal3(t *testing.T) {
	device, lib := requireMetal4Device(t)

	in := makeDecodeInputs(1, 4096, 4, 1e-5)
	m3, err := NewMetal3Runner(device, lib, in)
	if err != nil {
		t.Fatalf("NewMetal3Runner: %v", err)
	}
	m4, err := NewMetal4Runner(device, lib, in)
	if err != nil {
		t.Fatalf("NewMetal4Runner: %v", err)
	}
	defer m4.Close()

	const (
		warmup = 20
		steps  = 150
	)
	m3Sync := m3.BenchmarkSync(warmup, steps)
	m4Sync, err := m4.BenchmarkSync(warmup, steps)
	if err != nil {
		t.Fatalf("Metal4 BenchmarkSync: %v", err)
	}
	m3Pipe := m3.BenchmarkPipelined(warmup, steps)
	m4Pipe, err := m4.BenchmarkPipelined(warmup, steps)
	if err != nil {
		t.Fatalf("Metal4 BenchmarkPipelined: %v", err)
	}

	for _, st := range []StepStats{m3Sync, m4Sync, m3Pipe, m4Pipe} {
		t.Logf("%-34s encode=%6.1fµs mean=%6.1fµs p50=%6.1fµs p95=%6.1fµs p99=%6.1fµs",
			st.Label, us(st.EncodeMean), us(st.Mean), us(st.P50), us(st.P95), us(st.P99))
		if st.Mean <= 0 || st.P50 <= 0 {
			t.Errorf("%s produced non-positive latency: %+v", st.Label, st)
		}
	}
}
