//go:build darwin && arm64

package metal_test

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	applemetal "github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	swiftmetal "github.com/tmc/apple/swift/metal"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftasync"
	"github.com/tmc/swiftgo/swiftobjc"
	"github.com/tmc/swiftgo/swiftruntime"
)

// Run on one OS thread. Values used after pool returns must have an
// independent ownership reference. The tests never add a compensating retain.
func pool(t *testing.T, f func()) {
	t.Helper()
	if err := swiftruntime.WithAutoreleasePool(func() error { f(); return nil }); err != nil {
		t.Fatal(err)
	}
}

func release(t *testing.T, obj objectivec.IObject) {
	t.Helper()
	if obj != nil {
		if err := swiftobjc.Release(uintptr(obj.GetID())); err != nil {
			t.Error(err)
		}
	}
}

const kernelName = "transform"
const source = `#include <metal_stdlib>
using namespace metal;
kernel void transform(device uint *values [[buffer(0)]],
                      uint i [[thread_position_in_grid]]) {
    values[i] = values[i] * 3 + i;
}`

func TestCompilerOwnedResultsLive(t *testing.T) {
	if !swiftgo.MacOSAtLeast(26, 0) {
		t.Skip("NOT_RUN: Metal 4 needs macOS 26")
	}
	pool(t, func() {
		device := applemetal.MTLCreateSystemDefaultDevice()
		if device.GetID() == 0 {
			t.Skip("NOT_RUN: no Metal device")
		}
		defer release(t, device)
		var pipelines [2]applemetal.MTLComputePipelineState
		defer func() {
			for _, p := range pipelines {
				release(t, p)
			}
		}()
		pool(t, func() { compile(t, device, &pipelines) })
		// Descriptors, library, compiler and Swift wrapper have all been
		// released. Both pipeline results still carry their original +1.
		runtime.GC()
		for i, p := range pipelines {
			if p == nil || p.GetID() == 0 || p.ThreadExecutionWidth() == 0 {
				t.Fatalf("invalid pipeline %d after pool drain", i)
			}
			pool(t, func() { runPipeline(t, device, p) })
		}
	})
}

func compile(t *testing.T, device applemetal.MTLDevice, pipelines *[2]applemetal.MTLComputePipelineState) {
	t.Helper()
	lib, err := swiftmetal.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	desc := applemetal.NewMTL4CompilerDescriptor()
	defer release(t, desc)
	compiler, err := device.NewCompilerWithDescriptorError(desc)
	defer release(t, compiler)
	if err != nil || compiler == nil || compiler.GetID() == 0 {
		t.Fatalf("new compiler: %v", err)
	}
	for _, when := range []string{"before", "after"} {
		t.Run("cancel-"+when+"-enqueue", func(t *testing.T) {
			checkCancelledCompile(t, compiler, when)
		})
	}
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	var library applemetal.MTLLibrary
	defer func() { release(t, library) }()
	pool(t, func() {
		input := applemetal.NewMTL4LibraryDescriptor()
		defer release(t, input)
		input.SetSource(source)
		library, err = lib.MTL4CompilerMakeLibrary(ctx, compiler, input)
		if err != nil || library == nil || library.GetID() == 0 {
			t.Fatalf("compile: %v", err)
		}

		input.SetSource("not valid metal source")
		bad, err := lib.MTL4CompilerMakeLibrary(ctx, compiler, input)
		defer release(t, bad)
		var thrown *swiftasync.Error
		if bad != nil || !errors.As(err, &thrown) || thrown.Description == "" {
			t.Fatalf("invalid source returned %v, %v", bad, err)
		}
		t.Logf("invalid source rejected by %s", thrown.TypeName)
	})
	runtime.GC()
	if names := library.FunctionNames(); len(names) != 1 || names[0] != kernelName {
		t.Fatalf("functions after pool drain = %v, want [%s]", names, kernelName)
	}
	pool(t, func() {
		fn := applemetal.NewMTL4LibraryFunctionDescriptor()
		defer release(t, fn)
		fn.SetLibrary(library)
		fn.SetName(kernelName)
		pipeline := applemetal.NewMTL4ComputePipelineDescriptor()
		defer release(t, pipeline)
		pipeline.SetComputeFunctionDescriptor(fn)
		pipelines[0], err = lib.MTL4CompilerMakeComputePipelineStateDescriptorDynamicLinkingDescriptorCompilerTaskOptions(compiler, pipeline, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		pipelines[1], err = lib.MTL4CompilerMakeComputePipelineStateDescriptorDynamicLinkingDescriptorCompilerTaskOptionsAsync(ctx, compiler, pipeline, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
	})
	if err := lib.Close(); err != nil {
		t.Fatal(err)
	}
	input := applemetal.NewMTL4LibraryDescriptor()
	defer release(t, input)
	got, err := lib.MTL4CompilerMakeLibrary(ctx, compiler, input)
	defer release(t, got)
	if got != nil || !errors.Is(err, swiftgo.ErrClosed) {
		t.Fatalf("compiler on closed Swift library: %v, %v", got, err)
	}
}

// SwiftGo v0.2.2 checks Err before enqueueing the task and watches Done
// afterward. Cancel at the latter boundary without guessing a compile time.
type cancelOnWatch struct {
	context.Context
	watch func()
}

func (c cancelOnWatch) Done() <-chan struct{} {
	c.watch()
	return c.Context.Done()
}

func checkCancelledCompile(t *testing.T, compiler applemetal.MTL4Compiler, when string) {
	before := swiftasync.RuntimeStats()
	lib, err := swiftmetal.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	closed := make(chan error, 1)
	if when == "before" {
		cancel()
	} else {
		ctx = cancelOnWatch{ctx, sync.OnceFunc(func() {
			if swiftasync.CallsLive() != before.Live+1 {
				t.Error("no registered Swift call during cancellation")
			}
			cancel()
			// Close waits for the outstanding task, so run it separately.
			go func() { closed <- lib.Close() }()
		})}
	}
	var result applemetal.MTLLibrary
	defer func() { release(t, result) }()
	pool(t, func() {
		input := applemetal.NewMTL4LibraryDescriptor()
		defer release(t, input)
		input.SetSource(source)
		result, err = lib.MTL4CompilerMakeLibrary(ctx, compiler, input)
	})
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatal("context was never cancelled")
	}
	if when == "before" {
		closed <- lib.Close()
	}
	select {
	case closeErr := <-closed:
		if closeErr != nil {
			t.Fatal(closeErr)
		}
	case <-time.After(time.Minute):
		t.Fatal("library did not close")
	}
	if got := swiftasync.RuntimeStats(); got != before {
		t.Fatalf("Swift async registry = %+v, want %+v", got, before)
	}
	// Cancellation is cooperative. A successful result still carries +1.
	if err != nil {
		var native *swiftasync.Error
		cancelled := errors.Is(err, context.Canceled) ||
			errors.As(err, &native) && strings.Contains(native.Error(), "CancellationError")
		if result != nil || !cancelled {
			t.Fatalf("cancel returned %v, %v", result, err)
		}
		t.Logf("compile returned %v", err)
		return
	}
	if result == nil || result.GetID() == 0 {
		t.Fatal("compile returned neither library nor error")
	}
	pool(t, func() {
		if names := result.FunctionNames(); len(names) != 1 || names[0] != kernelName {
			t.Fatalf("functions after cancellation = %v", names)
		}
	})
	t.Log("verified owned library after cancellation and shutdown")
}

func runPipeline(t *testing.T, device applemetal.MTLDevice, pipeline applemetal.MTLComputePipelineState) {
	t.Helper()
	const count = 64
	queue := device.NewCommandQueue()
	defer release(t, queue)
	if queue == nil || queue.GetID() == 0 {
		t.Fatal("nil queue")
	}
	buffer := device.NewBufferWithLengthOptions(4*count, applemetal.MTLResourceStorageModeShared)
	defer release(t, buffer)
	if buffer == nil || buffer.GetID() == 0 || buffer.Contents() == nil {
		t.Fatal("nil buffer")
	}
	values := unsafe.Slice((*uint32)(buffer.Contents()), count)
	for i := range values {
		values[i] = uint32(i + 7)
	}
	cmd := queue.CommandBuffer()
	if cmd == nil || cmd.GetID() == 0 {
		t.Fatal("nil command buffer")
	}
	enc := cmd.ComputeCommandEncoder()
	if enc == nil || enc.GetID() == 0 {
		t.Fatal("nil compute encoder")
	}
	enc.SetComputePipelineState(pipeline)
	enc.SetBufferWithOffsetAtIndex(buffer, 0, 0)
	grid := applemetal.MTLSize{Width: count, Height: 1, Depth: 1}
	group := applemetal.MTLSize{Width: pipeline.ThreadExecutionWidth(), Height: 1, Depth: 1}
	enc.DispatchThreadsThreadsPerThreadgroup(grid, group)
	enc.EndEncoding()
	cmd.Commit()
	cmd.WaitUntilCompleted()
	if status := cmd.Status(); status != applemetal.MTLCommandBufferStatusCompleted {
		t.Fatalf("compute status %v", status)
	}
	for i, got := range values {
		if want := uint32(3*(i+7) + i); got != want {
			t.Fatalf("value[%d] = %d, want %d", i, got, want)
		}
	}
	t.Logf("verified %d results after pool drain, execution width %d", count, group.Width)
}
