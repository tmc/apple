//go:build darwin

// Command zerocopy-handoff demonstrates zero-copy IOSurface <-> MTLBuffer
// page aliasing and bidirectional GPU <-> ANE Mach-port shared-event handoff
// using github.com/tmc/apple/x/zerocopy.
package main

import (
	"fmt"
	"log"
	"unsafe"

	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/zerocopy"
)

const kernelSource = `
#include <metal_stdlib>
using namespace metal;
kernel void scale_by_two(device float *v [[buffer(0)]],
                         uint i [[thread_position_in_grid]]) {
	v[i] = v[i] * 2.0f;
}
`

func main() {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		log.Fatalf("NewSurfacePool: %v", err)
	}
	defer pool.Close()

	const count = 1024
	slab, err := pool.Acquire(count * 4)
	if err != nil {
		log.Fatalf("Acquire: %v", err)
	}
	if err := slab.Verify(); err != nil {
		log.Fatalf("Verify: %v", err)
	}
	fmt.Printf("device=%s slab=%dB surface=%#x event_port=%d aliased=true\n",
		pool.Device().Name(), slab.Size(), slab.Surface(), pool.EventPort())

	// Seed input through the Metal-side slice.
	vals := unsafe.Slice((*float32)(unsafe.Pointer(&slab.Bytes()[0])), count)
	for i := range vals {
		vals[i] = float32(i + 1)
	}

	dev := pool.Device()
	lib, err := dev.NewLibraryWithSourceOptionsError(kernelSource, nil)
	if err != nil {
		log.Fatalf("compile shader: %v", err)
	}
	pipeline, err := dev.NewComputePipelineStateWithFunctionError(lib.NewFunctionWithName("scale_by_two"))
	if err != nil {
		log.Fatalf("pipeline: %v", err)
	}
	queue := dev.NewCommandQueue()

	// Phase 1: GPU -> ANE/IOSurface handoff.
	gpuDone := pool.NextEventValue()
	cb1 := queue.CommandBuffer()
	encodeScale(cb1, pipeline, slab.Buffer(), count)
	cb1.EncodeSignalEventValue(pool.MetalEvent(), gpuDone)
	cb1.Commit()

	if !pool.SharedEvent().WaitUntilSignaledValueTimeoutMS(gpuDone, 2000) {
		log.Fatalf("timed out waiting for GPU signal %d", gpuDone)
	}
	got0, got1 := inspectAndBumpSurface(slab.Surface(), 1.0)
	fmt.Printf("gpu->ane handoff: event=%d surface[0..1]=[%.1f, %.1f] (bumped [0] by +1.0)\n",
		pool.SignaledValue(), got0, got1)

	// Phase 2: ANE/IOSurface -> GPU handoff.
	aneDone := pool.NextEventValue()
	gpuRound2 := pool.NextEventValue()
	cb2 := queue.CommandBuffer()
	cb2.EncodeWaitForEventValue(pool.MetalEvent(), aneDone)
	encodeScale(cb2, pipeline, slab.Buffer(), count)
	cb2.EncodeSignalEventValue(pool.MetalEvent(), gpuRound2)
	cb2.Commit()

	// Signal from the IOSurfaceSharedEvent side to release the waiting GPU pass.
	pool.SharedEvent().SetSignaledValue(aneDone)
	if !pool.SharedEvent().WaitUntilSignaledValueTimeoutMS(gpuRound2, 2000) {
		log.Fatalf("timed out waiting for GPU round-2 signal %d", gpuRound2)
	}
	fmt.Printf("ane->gpu handoff: event=%d buffer[0..1]=[%.1f, %.1f] (want [6.0, 8.0])\n",
		pool.SignaledValue(), vals[0], vals[1])
	if vals[0] != 6.0 || vals[1] != 8.0 {
		log.Fatalf("unexpected handoff result: got [%.1f, %.1f], want [6.0, 8.0]", vals[0], vals[1])
	}

	// Phase 3: Pool reuse check.
	orig := slab.Surface()
	slab.Release()
	reused, err := pool.Acquire(count * 4)
	if err != nil {
		log.Fatalf("re-acquire: %v", err)
	}
	defer reused.Release()
	fmt.Printf("pool reuse: same_surface=%v (%#x)\n", reused.Surface() == orig, reused.Surface())
}

func encodeScale(cb metal.MTLCommandBuffer, pipe metal.MTLComputePipelineState, buf metal.MTLBuffer, n int) {
	enc := cb.ComputeCommandEncoder()
	enc.SetComputePipelineState(pipe)
	enc.SetBufferWithOffsetAtIndex(buf, 0, 0)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(n), Height: 1, Depth: 1},
		metal.MTLSize{Width: 64, Height: 1, Depth: 1},
	)
	enc.EndEncoding()
}

func inspectAndBumpSurface(surf iosurface.IOSurfaceRef, add float32) (float32, float32) {
	if rc := iosurface.IOSurfaceLock(surf, 0, nil); rc != 0 {
		log.Fatalf("IOSurfaceLock: rc=%d", rc)
	}
	defer iosurface.IOSurfaceUnlock(surf, 0, nil)
	data := unsafe.Slice((*float32)(iosurface.IOSurfaceGetBaseAddress(surf)), 2)
	v0, v1 := data[0], data[1]
	data[0] += add
	return v0, v1
}
