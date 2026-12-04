//go:build darwin

package metal_test

import (
	"testing"
	"unsafe"

	apple "github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metal"
)

func TestThreads(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want apple.MTLSize
	}{
		{"exact", 2048, apple.MTLSize{Width: 2048, Height: 1, Depth: 1}},
		{"one", 1, apple.MTLSize{Width: 1, Height: 1, Depth: 1}},
		{"zero", 0, apple.MTLSize{Width: 1, Height: 1, Depth: 1}},
		{"negative", -8, apple.MTLSize{Width: 1, Height: 1, Depth: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := metal.Threads(tt.n); got != tt.want {
				t.Errorf("Threads(%d) = %+v, want %+v", tt.n, got, tt.want)
			}
		})
	}
}

func TestThreadgroups(t *testing.T) {
	tests := []struct {
		name       string
		n, group   int
		wantGroups uint
	}{
		{"exact", 1024, 128, 8},
		{"partial", 1025, 128, 9},
		{"smaller than group", 3, 128, 1},
		{"zero group", 100, 0, 100},
		{"zero threads", 0, 128, 1},
		{"negative threads", -5, 128, 1},
		{"negative group", 10, -4, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := metal.Threadgroups(tt.n, tt.group)
			want := apple.MTLSize{Width: tt.wantGroups, Height: 1, Depth: 1}
			if got != want {
				t.Errorf("Threadgroups(%d, %d) = %+v, want %+v", tt.n, tt.group, got, want)
			}
		})
	}
}

// TestSetScalarConstraints documents that [metal.Scalar] excludes int, uint,
// and float64, and accepts fixed-width integers and float32.
func TestSetScalarConstraints(t *testing.T) {
	// The commented calls below must not compile:
	//   var enc apple.MTLComputeCommandEncoder
	//   metal.SetScalar(enc, 1, 0)           // int
	//   metal.SetScalar(enc, uint(1), 0)     // uint
	//   metal.SetScalar(enc, float64(1), 0)  // float64 (MSL has no double)
	var _ func(apple.MTLComputeCommandEncoder, int8, int) = metal.SetScalar[int8]
	var _ func(apple.MTLComputeCommandEncoder, uint8, int) = metal.SetScalar[uint8]
	var _ func(apple.MTLComputeCommandEncoder, int16, int) = metal.SetScalar[int16]
	var _ func(apple.MTLComputeCommandEncoder, uint16, int) = metal.SetScalar[uint16]
	var _ func(apple.MTLComputeCommandEncoder, int32, int) = metal.SetScalar[int32]
	var _ func(apple.MTLComputeCommandEncoder, uint32, int) = metal.SetScalar[uint32]
	var _ func(apple.MTLComputeCommandEncoder, int64, int) = metal.SetScalar[int64]
	var _ func(apple.MTLComputeCommandEncoder, uint64, int) = metal.SetScalar[uint64]
	var _ func(apple.MTLComputeCommandEncoder, float32, int) = metal.SetScalar[float32]

	// Nil encoder, zero-ID encoder, and negative index must be safe no-ops.
	metal.SetScalar(nil, uint32(7), 0)
	metal.SetScalar(apple.MTLComputeCommandEncoderObject{}, uint32(7), 0)
	metal.SetScalar(nil, float32(1.5), -1)
}

const scaleAddKernel = `
#include <metal_stdlib>
using namespace metal;

kernel void scale_add(
    device float *out       [[buffer(0)]],
    constant float &scale   [[buffer(1)]],
    constant uint &bias     [[buffer(2)]],
    uint i                  [[thread_position_in_grid]]
) {
    out[i] = float(i) * scale + float(bias);
}
`

func TestDispatchComputeEndToEnd(t *testing.T) {
	dev, err := metal.NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	defer dev.Close()

	compiler, err := metal.NewCompiler(dev.Raw())
	if err != nil {
		t.Fatal(err)
	}
	defer compiler.Close()

	pso, err := compiler.Compile(scaleAddKernel, "scale_add")
	if err != nil {
		t.Fatal(err)
	}

	const n = 256
	buf, err := dev.AllocBuffer(n * 4)
	if err != nil {
		t.Fatal(err)
	}
	defer objectivec.ObjectFromID(buf.GetID()).Release()

	cb := dev.Queue().CommandBuffer()
	enc := cb.ComputeCommandEncoder()
	enc.SetComputePipelineState(pso)
	enc.SetBufferWithOffsetAtIndex(buf, 0, 0)
	metal.SetScalar(enc, float32(2.5), 1)
	metal.SetScalar(enc, uint32(10), 2)
	// Negative index must be a safe no-op even on a live encoder.
	metal.SetScalar(enc, uint32(99), -1)
	enc.DispatchThreadsThreadsPerThreadgroup(metal.Threads(n), metal.Threads(64))
	enc.EndEncoding()
	cb.Commit()

	if err := metal.WaitCommandBuffer(cb); err != nil {
		t.Fatalf("WaitCommandBuffer: %v", err)
	}

	timing, ok := metal.GPUTiming(cb)
	if !ok || timing.GPU() <= 0 {
		t.Errorf("GPUTiming = (%+v, %v), want valid positive GPU duration", timing, ok)
	}

	got := unsafe.Slice((*float32)(buf.Contents()), n)
	for i := range n {
		want := float32(i)*2.5 + 10
		if got[i] != want {
			t.Fatalf("out[%d] = %v, want %v", i, got[i], want)
		}
	}
}
