//go:build darwin

package metal4_test

import (
	"errors"
	"testing"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal4"
)

const addOneShader = `
#include <metal_stdlib>
using namespace metal;

kernel void add_one(
    device const float *in  [[buffer(0)]],
    device float       *out [[buffer(1)]],
    uint gid [[thread_position_in_grid]])
{
    out[gid] = in[gid] + 1.0f;
}
`

func requireMetal4(t *testing.T) metal.MTLDevice {
	t.Helper()
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	if !metal4.Probe(dev).Ready() {
		t.Skipf("device %q does not support Metal 4", dev.Name())
	}
	return dev
}

func TestProbeNilDevice(t *testing.T) {
	caps := metal4.Probe(nil)
	if caps.Ready() {
		t.Fatalf("Probe(nil).Ready() = true, want false")
	}
	if len(caps.Notes) == 0 {
		t.Fatalf("expected diagnostic note for nil device")
	}
}

func TestConstructorsRejectInvalidArgs(t *testing.T) {
	if _, err := metal4.NewAllocatorPool(nil, 1, ""); err == nil {
		t.Error("NewAllocatorPool(nil) succeeded, want error")
	}
	if _, err := metal4.NewCommandContext(nil, metal4.Options{}); err == nil {
		t.Error("NewCommandContext(nil) succeeded, want error")
	}

	var nilPool *metal4.AllocatorPool
	if err := nilPool.Close(); err != nil {
		t.Errorf("nil AllocatorPool.Close() = %v, want nil", err)
	}
	if _, err := nilPool.Acquire(0); !errors.Is(err, metal4.ErrClosed) {
		t.Errorf("nil AllocatorPool.Acquire() = %v, want ErrClosed", err)
	}

	var nilCtx *metal4.CommandContext
	if err := nilCtx.Close(); err != nil {
		t.Errorf("nil CommandContext.Close() = %v, want nil", err)
	}
	if _, err := nilCtx.Acquire(0); !errors.Is(err, metal4.ErrClosed) {
		t.Errorf("nil CommandContext.Acquire() = %v, want ErrClosed", err)
	}

	// DispatchBarrier on nil encoder must not panic.
	metal4.DispatchBarrier(nil)
}

func TestProbeHardware(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	caps := metal4.Probe(dev)
	t.Logf("GPU=%s Metal3=%v Metal4=%v Ready=%v Queue=%v Alloc=%v ArgTable=%v Compute=%v Residency=%v Tensor=%v ML=%v",
		caps.DeviceName, caps.SupportsMetal3, caps.SupportsMetal4, caps.Ready(),
		caps.CommandQueue, caps.CommandAllocator, caps.ArgumentTable,
		caps.ComputeEncoder, caps.ResidencySet, caps.Tensor, caps.MachineLearningEncoder)

	if caps.DeviceName == "" {
		t.Fatal("expected non-empty DeviceName")
	}
	if caps.SupportsMetal4 && !caps.Ready() {
		t.Fatalf("SupportsMetal4 is true but Ready() is false: %+v", caps)
	}
}

func TestCommandContextDispatchAndClose(t *testing.T) {
	dev := requireMetal4(t)

	if _, err := metal4.NewAllocatorPool(dev, -1, "bad"); err == nil {
		t.Fatal("NewAllocatorPool with negative depth succeeded, want error")
	}

	ctx, err := metal4.NewCommandContext(dev, metal4.Options{
		RingDepth: 3,
		Label:     "test-dispatch",
	})
	if err != nil {
		t.Fatalf("NewCommandContext: %v", err)
	}
	defer ctx.Close()

	if ctx.Pool().Depth() != 3 {
		t.Fatalf("Pool().Depth() = %d, want 3", ctx.Pool().Depth())
	}

	lib, err := dev.NewLibraryWithSourceOptionsError(addOneShader, nil)
	if err != nil {
		t.Fatalf("compile shader: %v", err)
	}
	pso, err := ctx.NewComputePipeline(lib, "add_one")
	if err != nil {
		t.Fatalf("NewComputePipeline: %v", err)
	}

	const n = 256
	inData := make([]float32, n)
	for i := range inData {
		inData[i] = float32(i)
	}
	inBuf := dev.NewBufferWithBytesLengthOptions(unsafe.Pointer(&inData[0]), uint(n*4), metal.MTLResourceStorageModeShared)
	outBuf := dev.NewBufferWithLengthOptions(uint(n*4), metal.MTLResourceStorageModeShared)

	if err := ctx.AddAllocations(inBuf, outBuf); err != nil {
		t.Fatalf("AddAllocations: %v", err)
	}
	args, err := ctx.NewArgumentTable("add-one-args", inBuf, outBuf)
	if err != nil {
		t.Fatalf("NewArgumentTable: %v", err)
	}

	// Exercise pipelined ring wraparound (10 steps across 3 slots).
	for range 10 {
		slot, err := ctx.Acquire(metal4.DefaultTimeout)
		if err != nil {
			t.Fatalf("Acquire: %v", err)
		}
		slot.Begin()
		enc := slot.CommandBuffer.ComputeCommandEncoder()
		enc.SetComputePipelineState(pso)
		enc.SetArgumentTable(args)
		enc.DispatchThreadsThreadsPerThreadgroup(
			metal.MTLSize{Width: n, Height: 1, Depth: 1},
			metal.MTLSize{Width: 64, Height: 1, Depth: 1},
		)
		metal4.DispatchBarrier(enc)
		enc.EndEncoding()
		slot.End()
		if _, err := ctx.Commit(slot); err != nil {
			t.Fatalf("Commit: %v", err)
		}
	}
	if err := ctx.Drain(metal4.DefaultTimeout); err != nil {
		t.Fatalf("Drain: %v", err)
	}

	got := unsafe.Slice((*float32)(outBuf.Contents()), n)
	for i := range n {
		if want := float32(i) + 1.0; got[i] != want {
			t.Fatalf("out[%d] = %g, want %g", i, got[i], want)
		}
	}

	// Verify allocator memory stays bounded across repeated single-slot resets.
	before := ctx.Pool().SlotAllocatedSize(0)
	for range 50 {
		slot, err := ctx.AcquireSlot(0, metal4.DefaultTimeout)
		if err != nil {
			t.Fatalf("AcquireSlot: %v", err)
		}
		slot.Begin()
		enc := slot.CommandBuffer.ComputeCommandEncoder()
		enc.SetComputePipelineState(pso)
		enc.SetArgumentTable(args)
		enc.DispatchThreadsThreadsPerThreadgroup(
			metal.MTLSize{Width: n, Height: 1, Depth: 1},
			metal.MTLSize{Width: 64, Height: 1, Depth: 1},
		)
		enc.EndEncoding()
		slot.End()
		if err := ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
			t.Fatalf("CommitAndWait: %v", err)
		}
	}
	after := ctx.Pool().SlotAllocatedSize(0)
	t.Logf("slot 0 allocated size: before=%d B after=%d B (50 resets)", before, after)
	if before == 0 || after != before {
		t.Errorf("allocator size changed across 50 resets: before=%d after=%d", before, after)
	}

	// Verify Close is idempotent and subsequent operations return ErrClosed.
	if err := ctx.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := ctx.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := ctx.Acquire(0); !errors.Is(err, metal4.ErrClosed) {
		t.Errorf("Acquire after Close = %v, want ErrClosed", err)
	}
	if err := ctx.AddAllocations(inBuf); !errors.Is(err, metal4.ErrClosed) {
		t.Errorf("AddAllocations after Close = %v, want ErrClosed", err)
	}
}
