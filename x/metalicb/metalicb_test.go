//go:build darwin

package metalicb_test

import (
	"errors"
	"math"
	"testing"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metalicb"
)

const testKernelMSL = `
#include <metal_stdlib>
using namespace metal;

struct LayerParam {
    float scale;
    float bias;
};

kernel void affine_step(device const float *in  [[buffer(0)]],
                        device float       *out [[buffer(1)]],
                        constant LayerParam &p  [[buffer(2)]],
                        uint gid [[thread_position_in_grid]]) {
    out[gid] = fma(in[gid], p.scale, p.bias);
}

kernel void fill_slot(device float *out [[buffer(0)]],
                      constant uint &slot [[buffer(1)]],
                      uint gid [[thread_position_in_grid]]) {
    out[slot * 64 + gid] = float(slot + 1) + float(gid) * 0.25f;
}
`

type layerParam struct {
	scale float32
	bias  float32
}

func compileTestPipeline(t *testing.T, dev metal.MTLDevice, name string, icbSupport bool) metal.MTLComputePipelineState {
	t.Helper()
	lib, err := dev.NewLibraryWithSourceOptionsError(testKernelMSL, nil)
	if err != nil {
		t.Fatalf("NewLibraryWithSourceOptionsError: %v", err)
	}
	defer objectivec.ObjectFromID(lib.GetID()).Release()

	fn := lib.NewFunctionWithName(name)
	if fn == nil || fn.GetID() == 0 {
		t.Fatalf("NewFunctionWithName(%q) returned nil", name)
	}
	defer objectivec.ObjectFromID(fn.GetID()).Release()

	if icbSupport {
		pso, err := metalicb.NewComputePipeline(dev, fn)
		if err != nil {
			t.Fatalf("NewComputePipeline(%q): %v", name, err)
		}
		return pso
	}

	pso, err := dev.NewComputePipelineStateWithFunctionError(fn)
	if err != nil {
		t.Fatalf("NewComputePipelineStateWithFunctionError(%q): %v", name, err)
	}
	return pso
}

func TestValidationAndErrors(t *testing.T) {
	if metalicb.SupportsComputeICB(nil) {
		t.Fatal("SupportsComputeICB(nil) = true, want false")
	}

	if _, err := metalicb.NewGraph(nil, metalicb.Config{MaxCommands: 4}); !errors.Is(err, metalicb.ErrUnsupported) {
		t.Fatalf("NewGraph(nil) err = %v, want ErrUnsupported", err)
	}

	dev := metal.MTLCreateSystemDefaultDevice()
	if !metalicb.SupportsComputeICB(dev) {
		t.Skip("device does not support compute ICBs")
	}

	if _, err := metalicb.NewGraph(dev, metalicb.Config{MaxCommands: 0}); !errors.Is(err, metalicb.ErrInvalidConfig) {
		t.Fatalf("NewGraph(MaxCommands=0) err = %v, want ErrInvalidConfig", err)
	}
	if _, err := metalicb.NewGraph(dev, metalicb.Config{MaxCommands: 4, MaxKernelBuffers: -1}); !errors.Is(err, metalicb.ErrInvalidConfig) {
		t.Fatalf("NewGraph(MaxKernelBuffers=-1) err = %v, want ErrInvalidConfig", err)
	}

	g, err := metalicb.NewGraph(dev, metalicb.Config{
		MaxCommands:      4,
		MaxKernelBuffers: 2,
	})
	if err != nil {
		t.Fatalf("NewGraph: %v", err)
	}
	defer g.Close()

	if g.Size() != 4 {
		t.Fatalf("Size() = %d, want 4", g.Size())
	}

	nonICBPipe := compileTestPipeline(t, dev, "affine_step", false)
	defer objectivec.ObjectFromID(nonICBPipe.GetID()).Release()

	grid := metal.MTLSize{Width: 1, Height: 1, Depth: 1}
	tg := metal.MTLSize{Width: 64, Height: 1, Depth: 1}

	if err := g.SetComputeDispatch(0, nonICBPipe, nil, grid, tg); !errors.Is(err, metalicb.ErrPipelineUnsupported) {
		t.Fatalf("SetComputeDispatch with non-ICB pipeline err = %v, want ErrPipelineUnsupported", err)
	}

	icbPipe := compileTestPipeline(t, dev, "affine_step", true)
	defer objectivec.ObjectFromID(icbPipe.GetID()).Release()

	if err := g.SetComputeDispatch(-1, icbPipe, nil, grid, tg); !errors.Is(err, metalicb.ErrIndexOutOfRange) {
		t.Fatalf("SetComputeDispatch(-1) err = %v, want ErrIndexOutOfRange", err)
	}
	if err := g.SetComputeDispatch(4, icbPipe, nil, grid, tg); !errors.Is(err, metalicb.ErrIndexOutOfRange) {
		t.Fatalf("SetComputeDispatch(4) err = %v, want ErrIndexOutOfRange", err)
	}
	tooMany := make([]metalicb.BufferBinding, 3)
	if err := g.SetComputeDispatch(0, icbPipe, tooMany, grid, tg); !errors.Is(err, metalicb.ErrInvalidConfig) {
		t.Fatalf("SetComputeDispatch(3 buffers > max 2) err = %v, want ErrInvalidConfig", err)
	}

	if err := g.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Close is idempotent.
	if err := g.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if g.Size() != 0 || g.Buffer() != nil {
		t.Fatalf("closed graph should report Size()=0 and Buffer()=nil")
	}
	if err := g.Reset(); !errors.Is(err, metalicb.ErrClosed) {
		t.Fatalf("Reset after Close err = %v, want ErrClosed", err)
	}
}

func TestSequentialChainReplayAndOptimize(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if !metalicb.SupportsComputeICB(dev) {
		t.Skip("device does not support compute ICBs")
	}

	const (
		layers = 16
		n      = 256
		tgSize = 64
	)

	pipe := compileTestPipeline(t, dev, "affine_step", true)
	defer objectivec.ObjectFromID(pipe.GetID()).Release()

	queue := dev.NewCommandQueue()
	if queue == nil || queue.GetID() == 0 {
		t.Fatal("NewCommandQueue returned nil")
	}
	defer objectivec.ObjectFromID(queue.GetID()).Release()

	bufBytes := uint(n * 4)
	actA := dev.NewBufferWithLengthOptions(bufBytes, metal.MTLResourceStorageModeShared)
	actB := dev.NewBufferWithLengthOptions(bufBytes, metal.MTLResourceStorageModeShared)
	defer objectivec.ObjectFromID(actA.GetID()).Release()
	defer objectivec.ObjectFromID(actB.GetID()).Release()

	// Align each LayerParam to 256 bytes so per-layer buffer offsets are valid
	// across all Metal GPUs.
	const paramStride = 256
	paramBuf := dev.NewBufferWithLengthOptions(uint(layers*paramStride), metal.MTLResourceStorageModeShared)
	defer objectivec.ObjectFromID(paramBuf.GetID()).Release()

	params := make([]layerParam, layers)
	paramBase := (*byte)(paramBuf.Contents())
	for i := range layers {
		params[i] = layerParam{
			scale: 1.0 + float32(i+1)*0.01,
			bias:  float32(i+1) * 0.1,
		}
		dst := (*layerParam)(unsafe.Add(unsafe.Pointer(paramBase), i*paramStride))
		*dst = params[i]
	}

	g, err := metalicb.NewGraph(dev, metalicb.Config{
		MaxCommands:      layers,
		MaxKernelBuffers: 3,
		Label:            "test-sequential-chain",
	})
	if err != nil {
		t.Fatalf("NewGraph: %v", err)
	}
	defer g.Close()

	grid := metal.MTLSize{Width: n / tgSize, Height: 1, Depth: 1}
	tg := metal.MTLSize{Width: tgSize, Height: 1, Depth: 1}

	for i := range layers {
		inBuf, outBuf := actA, actB
		if i%2 == 1 {
			inBuf, outBuf = actB, actA
		}
		bindings := []metalicb.BufferBinding{
			{Buffer: inBuf},
			{Buffer: outBuf},
			{Buffer: paramBuf, Offset: uint(i * paramStride)},
		}
		if err := g.SetComputeDispatch(i, pipe, bindings, grid, tg); err != nil {
			t.Fatalf("SetComputeDispatch(%d): %v", i, err)
		}
	}
	if g.EncodedCount() != layers {
		t.Fatalf("EncodedCount() = %d, want %d", g.EncodedCount(), layers)
	}

	// Optimize ICB once on GPU.
	optCB := queue.CommandBuffer()
	if err := g.Optimize(optCB); err != nil {
		t.Fatalf("Optimize: %v", err)
	}
	optCB.Commit()
	optCB.WaitUntilCompleted()

	resources := []metalicb.ResourceUsage{
		{Resource: actA, Usage: metal.MTLResourceUsageRead | metal.MTLResourceUsageWrite},
		{Resource: actB, Usage: metal.MTLResourceUsageRead | metal.MTLResourceUsageWrite},
		{Resource: paramBuf, Usage: metal.MTLResourceUsageRead},
	}

	// Replay twice with different initial inputs to confirm reusability.
	for run := range 2 {
		inSlice := unsafe.Slice((*float32)(actA.Contents()), n)
		for j := range n {
			inSlice[j] = float32(j)*0.01 + float32(run)
		}

		cb := queue.CommandBuffer()
		enc := cb.ComputeCommandEncoder()
		if err := g.Replay(enc, resources); err != nil {
			t.Fatalf("Replay(run=%d): %v", run, err)
		}
		enc.EndEncoding()
		cb.Commit()
		cb.WaitUntilCompleted()

		// Even number of layers -> final output lands back in actA.
		got := unsafe.Slice((*float32)(actA.Contents()), n)
		for j := range n {
			want := float32(j)*0.01 + float32(run)
			for i := range layers {
				want = float32(math.FMA(float64(want), float64(params[i].scale), float64(params[i].bias)))
			}
			diff := math.Abs(float64(got[j] - want))
			if diff > 1e-4 {
				t.Fatalf("run %d elem %d: got %g, want %g (diff %g)", run, j, got[j], want, diff)
			}
		}
	}

	// Reset and verify EncodedCount resets cleanly.
	if err := g.Reset(); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if g.EncodedCount() != 0 {
		t.Fatalf("EncodedCount() after Reset = %d, want 0", g.EncodedCount())
	}
}

func TestConcurrentDispatchMode(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if !metalicb.SupportsComputeICB(dev) {
		t.Skip("device does not support compute ICBs")
	}

	const (
		slots  = 8
		tgSize = 64
	)

	pipe := compileTestPipeline(t, dev, "fill_slot", true)
	defer objectivec.ObjectFromID(pipe.GetID()).Release()

	queue := dev.NewCommandQueue()
	defer objectivec.ObjectFromID(queue.GetID()).Release()

	outBuf := dev.NewBufferWithLengthOptions(uint(slots*tgSize*4), metal.MTLResourceStorageModeShared)
	defer objectivec.ObjectFromID(outBuf.GetID()).Release()

	const stride = 256
	slotBuf := dev.NewBufferWithLengthOptions(uint(slots*stride), metal.MTLResourceStorageModeShared)
	defer objectivec.ObjectFromID(slotBuf.GetID()).Release()
	for i := range slots {
		*(*uint32)(unsafe.Add(slotBuf.Contents(), i*stride)) = uint32(i)
	}

	g, err := metalicb.NewGraph(dev, metalicb.Config{
		MaxCommands:        slots,
		MaxKernelBuffers:   2,
		ConcurrentDispatch: true,
	})
	if err != nil {
		t.Fatalf("NewGraph: %v", err)
	}
	defer g.Close()

	grid := metal.MTLSize{Width: 1, Height: 1, Depth: 1}
	tg := metal.MTLSize{Width: tgSize, Height: 1, Depth: 1}
	for i := range slots {
		if err := g.SetComputeDispatch(i, pipe, []metalicb.BufferBinding{
			{Buffer: outBuf},
			{Buffer: slotBuf, Offset: uint(i * stride)},
		}, grid, tg); err != nil {
			t.Fatalf("SetComputeDispatch(%d): %v", i, err)
		}
	}

	cb := queue.CommandBuffer()
	enc := cb.ComputeCommandEncoder()
	if err := g.Replay(enc, []metalicb.ResourceUsage{
		{Resource: outBuf, Usage: metal.MTLResourceUsageWrite},
		{Resource: slotBuf, Usage: metal.MTLResourceUsageRead},
	}); err != nil {
		t.Fatalf("Replay: %v", err)
	}
	enc.EndEncoding()
	cb.Commit()
	cb.WaitUntilCompleted()

	got := unsafe.Slice((*float32)(outBuf.Contents()), slots*tgSize)
	for s := range slots {
		for j := range tgSize {
			want := float32(s+1) + float32(j)*0.25
			if got[s*tgSize+j] != want {
				t.Fatalf("slot %d elem %d: got %g, want %g", s, j, got[s*tgSize+j], want)
			}
		}
	}
}
