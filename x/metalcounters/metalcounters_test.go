//go:build darwin

package metalcounters_test

import (
	"errors"
	"testing"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metalcounters"
)

func release(obj objectivec.IObject) {
	if obj != nil && obj.GetID() != 0 {
		objectivec.ObjectFromID(obj.GetID()).Release()
	}
}

const testKernelSource = `
#include <metal_stdlib>
using namespace metal;

kernel void add_one(device float *data [[buffer(0)]],
                    uint gid [[thread_position_in_grid]]) {
    float v = data[gid];
    for (int i = 0; i < 64; i++) {
        v = fma(v, 1.0001f, 0.0001f);
    }
    data[gid] = v;
}
`

func compileTestPipeline(t *testing.T, dev metal.MTLDevice) metal.MTLComputePipelineState {
	t.Helper()
	lib, err := dev.NewLibraryWithSourceOptionsError(testKernelSource, nil)
	if err != nil {
		t.Fatalf("compile Metal library: %v", err)
	}
	t.Cleanup(func() { release(lib) })

	fn := lib.NewFunctionWithName("add_one")
	if fn == nil || fn.GetID() == 0 {
		t.Fatal("NewFunctionWithName returned nil")
	}
	t.Cleanup(func() { release(fn) })

	pso, err := dev.NewComputePipelineStateWithFunctionError(fn)
	if err != nil {
		t.Fatalf("NewComputePipelineStateWithFunctionError: %v", err)
	}
	t.Cleanup(func() { release(pso) })
	return pso
}

func TestProbeNilDevice(t *testing.T) {
	caps := metalcounters.Probe(nil)
	if caps.Ready() {
		t.Fatalf("Probe(nil).Ready() = true, want false")
	}
	if len(caps.Notes) == 0 {
		t.Fatalf("Probe(nil).Notes is empty, want diagnostic note")
	}
}

func TestProbeDevice(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	caps := metalcounters.Probe(dev)
	t.Logf("device=%q sets=%v timestamp=%v stage=%v dispatch=%v m3=%v m4=%v m4EntrySize=%d freq=%dHz notes=%v",
		caps.DeviceName, caps.CounterSets, caps.TimestampCounterSet,
		caps.StageBoundary, caps.DispatchBoundary,
		caps.Metal3SampleBuffer, caps.Metal4CounterHeap, caps.Metal4TimestampEntrySize,
		caps.TimestampFrequency, caps.Notes)
	if !caps.Ready() {
		t.Fatalf("expected timestamp counter support on %q", caps.DeviceName)
	}
}

func TestErrorsAndValidation(t *testing.T) {
	if _, err := metalcounters.NewSampler(nil, 4); !errors.Is(err, metalcounters.ErrUnsupported) {
		t.Fatalf("NewSampler(nil, 4) = %v, want ErrUnsupported", err)
	}
	if _, err := metalcounters.NewSampler(nil, 0); !errors.Is(err, metalcounters.ErrInvalidCapacity) {
		t.Fatalf("NewSampler(nil, 0) = %v, want ErrInvalidCapacity", err)
	}
	if _, err := metalcounters.NewHeapSampler(nil, 4); !errors.Is(err, metalcounters.ErrUnsupported) {
		t.Fatalf("NewHeapSampler(nil, 4) = %v, want ErrUnsupported", err)
	}
	if _, err := metalcounters.NewHeapSampler(nil, -1); !errors.Is(err, metalcounters.ErrInvalidCapacity) {
		t.Fatalf("NewHeapSampler(nil, -1) = %v, want ErrInvalidCapacity", err)
	}

	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	s, err := metalcounters.NewSampler(dev, 4)
	if err != nil {
		t.Fatalf("NewSampler: %v", err)
	}
	if _, err := s.ResolveRange(-1, 2); !errors.Is(err, metalcounters.ErrIndexOutOfRange) {
		t.Fatalf("ResolveRange(-1, 2) = %v, want ErrIndexOutOfRange", err)
	}
	if _, err := s.ResolveRange(2, 3); !errors.Is(err, metalcounters.ErrIndexOutOfRange) {
		t.Fatalf("ResolveRange(2, 3) = %v, want ErrIndexOutOfRange", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := s.Resolve(); !errors.Is(err, metalcounters.ErrClosed) {
		t.Fatalf("Resolve after Close = %v, want ErrClosed", err)
	}
}

func TestCalibration(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	cal := metalcounters.Calibrate(dev)
	if cal.Start.CPU == 0 || cal.Start.GPU == 0 {
		t.Fatalf("unexpected zero start timestamps: %+v", cal.Start)
	}
	if cal.End.CPU <= cal.Start.CPU || cal.End.GPU <= cal.Start.GPU {
		t.Fatalf("expected monotonic timestamps: start=%+v end=%+v", cal.Start, cal.End)
	}
	scale := cal.Scale()
	if scale <= 0 || scale > 1e6 {
		t.Fatalf("implausible calibration scale: %v", scale)
	}
	t.Logf("cal start=(cpu=%d gpu=%d) end=(cpu=%d gpu=%d) scale=%.6f",
		cal.Start.CPU, cal.Start.GPU, cal.End.CPU, cal.End.GPU, scale)
}

func TestSampleBufferPerDispatchAndPassAttachments(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	caps := metalcounters.Probe(dev)
	if !caps.Metal3SampleBuffer {
		t.Skip("Metal 3 MTLCounterSampleBuffer not supported")
	}

	pso := compileTestPipeline(t, dev)
	const elems = 1 << 16
	buf := dev.NewBufferWithLengthOptions(elems*4, metal.MTLResourceStorageModeShared)
	t.Cleanup(func() { release(buf) })

	// Initialize buffer.
	ptr := unsafe.Slice((*float32)(buf.Contents()), elems)
	for i := range ptr {
		ptr[i] = float32(i % 17)
	}

	const dispatches = 4
	// Slots 0,1 = pass start/end; slots 2..(2+dispatches) = per-dispatch boundaries.
	sampler, err := metalcounters.NewSampler(dev, 2+dispatches+1)
	if err != nil {
		t.Fatalf("NewSampler: %v", err)
	}
	defer sampler.Close()

	q := dev.NewCommandQueue()
	defer release(q)

	cal := metalcounters.BeginCalibration(dev)

	cb := q.CommandBuffer()
	passDesc := metal.NewMTLComputePassDescriptor()
	defer passDesc.Release()
	passDesc.SetDispatchType(metal.MTLDispatchTypeSerial)
	if err := sampler.AttachComputePass(passDesc, 0, 1); err != nil {
		t.Fatalf("AttachComputePass: %v", err)
	}

	enc := cb.ComputeCommandEncoderWithDescriptor(passDesc)
	enc.SetComputePipelineState(pso)
	enc.SetBufferWithOffsetAtIndex(buf, 0, 0)

	grid := metal.MTLSize{Width: elems, Height: 1, Depth: 1}
	tg := metal.MTLSize{Width: 256, Height: 1, Depth: 1}

	if caps.DispatchBoundary {
		if err := sampler.Sample(enc, 2); err != nil {
			t.Fatalf("Sample(2): %v", err)
		}
	}
	for i := range dispatches {
		enc.DispatchThreadsThreadsPerThreadgroup(grid, tg)
		if caps.DispatchBoundary {
			if err := sampler.Sample(enc, 3+i); err != nil {
				t.Fatalf("Sample(%d): %v", 3+i, err)
			}
		}
	}
	enc.EndEncoding()
	cb.Commit()
	cb.WaitUntilCompleted()
	cal.Finish(dev)

	raw, err := sampler.ResolveRange(0, 2)
	if err != nil {
		t.Fatalf("ResolveRange(0, 2): %v", err)
	}
	if raw[0] == 0 || raw[1] == 0 || raw[0] == metalcounters.ErrorTimestamp || raw[1] == metalcounters.ErrorTimestamp {
		t.Fatalf("invalid pass timestamps: %v", raw)
	}
	if raw[1] < raw[0] {
		t.Fatalf("non-monotonic pass timestamps: start=%d end=%d", raw[0], raw[1])
	}
	passDur := cal.Duration(raw[0], raw[1])
	cbDur := cb.GPUEndTime() - cb.GPUStartTime()
	t.Logf("pass_dur=%v cb_gpu_dur=%.3fµs", passDur, cbDur*1e6)

	if caps.DispatchBoundary {
		nanos, err := sampler.ResolveRangeNanos(cal, 2, dispatches+1)
		if err != nil {
			t.Fatalf("ResolveRangeNanos: %v", err)
		}
		for i := range dispatches {
			if nanos[i+1] < nanos[i] {
				t.Fatalf("dispatch %d non-monotonic: %d -> %d", i, nanos[i], nanos[i+1])
			}
			t.Logf("dispatch[%d]: %.2fµs", i, float64(nanos[i+1]-nanos[i])/1e3)
		}
	}
}

func TestMetal4CounterHeap(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	caps := metalcounters.Probe(dev)
	if !caps.Metal4CounterHeap {
		t.Skip("Metal 4 MTL4CounterHeap not supported on this device")
	}

	sampler, err := metalcounters.NewHeapSampler(dev, 4)
	if err != nil {
		t.Fatalf("NewHeapSampler: %v", err)
	}
	defer sampler.Close()

	if sampler.Backend() != metalcounters.BackendCounterHeap {
		t.Fatalf("Backend() = %v, want BackendCounterHeap", sampler.Backend())
	}

	pso := compileTestPipeline(t, dev)
	const elems = 1 << 16
	buf := dev.NewBufferWithLengthOptions(elems*4, metal.MTLResourceStorageModeShared)
	t.Cleanup(func() { release(buf) })

	rsDesc := metal.NewMTLResidencySetDescriptor()
	defer rsDesc.Release()
	rsDesc.SetInitialCapacity(4)
	rs, err := dev.NewResidencySetWithDescriptorError(rsDesc)
	if err != nil {
		t.Fatalf("NewResidencySetWithDescriptorError: %v", err)
	}
	defer release(rs)
	rs.AddAllocation(buf)
	rs.Commit()
	rs.RequestResidency()
	defer rs.EndResidency()

	atDesc := metal.NewMTL4ArgumentTableDescriptor()
	defer atDesc.Release()
	atDesc.SetMaxBufferBindCount(2)
	at, err := dev.NewArgumentTableWithDescriptorError(atDesc)
	if err != nil {
		t.Fatalf("NewArgumentTableWithDescriptorError: %v", err)
	}
	defer release(at)
	at.SetAddressAtIndex(buf.GpuAddress(), 0)

	q := dev.NewMTL4CommandQueue()
	if q == nil || q.GetID() == 0 {
		t.Skip("NewMTL4CommandQueue returned nil")
	}
	defer release(q)
	q.AddResidencySet(rs)
	defer q.RemoveResidencySet(rs)

	alloc := dev.NewCommandAllocator()
	if alloc == nil || alloc.GetID() == 0 {
		t.Skip("NewCommandAllocator returned nil")
	}
	defer release(alloc)

	cb := dev.NewCommandBuffer()
	if cb == nil || cb.GetID() == 0 {
		t.Skip("MTL4 NewCommandBuffer returned nil")
	}
	defer release(cb)

	ev := dev.NewSharedEvent()
	defer release(ev)

	cal := metalcounters.BeginCalibration(dev)

	cb.BeginCommandBufferWithAllocator(alloc)
	if err := sampler.WriteCommandBufferTimestamp(cb, 0); err != nil {
		t.Fatalf("WriteCommandBufferTimestamp(0): %v", err)
	}
	enc := cb.ComputeCommandEncoder()
	enc.SetComputePipelineState(pso)
	enc.SetArgumentTable(at)
	if err := sampler.WriteTimestamp(enc, metal.MTL4TimestampGranularityPrecise, 1); err != nil {
		t.Fatalf("WriteTimestamp(1): %v", err)
	}
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: elems, Height: 1, Depth: 1},
		metal.MTLSize{Width: 256, Height: 1, Depth: 1},
	)
	if err := sampler.WriteTimestamp(enc, metal.MTL4TimestampGranularityPrecise, 2); err != nil {
		t.Fatalf("WriteTimestamp(2): %v", err)
	}
	enc.EndEncoding()
	if err := sampler.WriteCommandBufferTimestamp(cb, 3); err != nil {
		t.Fatalf("WriteCommandBufferTimestamp(3): %v", err)
	}
	cb.EndCommandBuffer()

	q.CommitCount([]metal.MTL4CommandBuffer{cb}, 1)
	q.SignalEventValue(ev, 1)
	if !ev.WaitUntilSignaledValueTimeoutMS(1, 5000) {
		t.Fatal("Metal 4 command buffer timed out")
	}
	cal.Finish(dev)

	nanos, err := sampler.ResolveNanos(cal)
	if err != nil {
		t.Fatalf("ResolveNanos: %v", err)
	}
	if len(nanos) != 4 {
		t.Fatalf("len(nanos) = %d, want 4", len(nanos))
	}
	for i, v := range nanos {
		if v == 0 {
			t.Fatalf("Metal 4 timestamp slot %d is zero: %v", i, nanos)
		}
	}
	if nanos[2] < nanos[1] {
		t.Fatalf("compute dispatch timestamps non-monotonic: start=%d end=%d", nanos[1], nanos[2])
	}
	if nanos[3] < nanos[0] {
		t.Fatalf("command buffer timestamps non-monotonic: start=%d end=%d", nanos[0], nanos[3])
	}
	if err := sampler.Invalidate(0, 4); err != nil {
		t.Fatalf("Invalidate: %v", err)
	}
	t.Logf("metal4 heap freq=%dHz dispatch=%.2fµs total_cb=%.2fµs",
		sampler.TimestampFrequency(),
		float64(nanos[2]-nanos[1])/1e3,
		float64(nanos[3]-nanos[0])/1e3)
}
