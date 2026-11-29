//go:build darwin

package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"syscall"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/unifiedtrace"
)

const metalKernelSource = `
#include <metal_stdlib>
using namespace metal;

struct FillParams {
	uint rank;
	uint count;
};

// fill_tensor populates a float32 tensor in-place with deterministic
// rank-dependent values so every element and rank contribution is verifiable.
kernel void fill_tensor(device float *data [[buffer(0)]],
                        constant FillParams &params [[buffer(1)]],
                        uint gid [[thread_position_in_grid]]) {
	if (gid >= params.count) {
		return;
	}
	data[gid] = float(params.rank + 1) + float(gid % 251) * 0.25f;
}

// reduce_add adds src into dst in-place (ring allreduce sum step).
kernel void reduce_add(device float *dst [[buffer(0)]],
                       device const float *src [[buffer(1)]],
                       constant uint &count [[buffer(2)]],
                       uint gid [[thread_position_in_grid]]) {
	if (gid >= count) {
		return;
	}
	dst[gid] += src[gid];
}
`

// MetalSlab is a page-aligned anonymous mmap region wrapped zero-copy as an
// MTLBuffer via newBufferWithBytesNoCopy:length:options:deallocator:.
//
// Because the Metal buffer shares the exact virtual address and physical pages
// of the mmap slab, GPU kernels, CPU slices, and RDMA ibv_reg_mr all address
// the same memory with zero copies.
type MetalSlab struct {
	raw      []byte
	elemLen  int
	pageSize int
	buf      metal.MTLBuffer
}

// NewMetalSlab allocates a page-aligned slab large enough for elemCount float32
// elements and wraps it zero-copy as a shared-storage MTLBuffer.
func NewMetalSlab(device metal.MTLDeviceObject, elemCount int) (*MetalSlab, error) {
	if elemCount <= 0 {
		return nil, fmt.Errorf("metal slab: element count must be positive, got %d", elemCount)
	}
	pageSize := os.Getpagesize()
	rawBytes := elemCount * 4
	alignedBytes := alignUp(rawBytes, pageSize)

	raw, err := syscall.Mmap(-1, 0, alignedBytes, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		return nil, fmt.Errorf("mmap %d bytes: %w", alignedBytes, err)
	}

	ptr := unsafe.Pointer(unsafe.SliceData(raw))
	if uintptr(ptr)%uintptr(pageSize) != 0 {
		_ = syscall.Munmap(raw)
		return nil, fmt.Errorf("mmap address %#x is not aligned to page size %d", uintptr(ptr), pageSize)
	}

	buf := device.NewBufferWithBytesNoCopyLengthOptionsDeallocator(
		ptr,
		uint(alignedBytes),
		metal.MTLResourceStorageModeShared,
		nil,
	)
	if buf.GetID() == 0 {
		_ = syscall.Munmap(raw)
		return nil, fmt.Errorf("newBufferWithBytesNoCopy returned nil for %d bytes at %#x", alignedBytes, uintptr(ptr))
	}

	if got := uintptr(buf.Contents()); got != uintptr(ptr) {
		_ = syscall.Munmap(raw)
		return nil, fmt.Errorf("zero-copy invariant violated: MTLBuffer.Contents=%#x != mmap=%#x", got, uintptr(ptr))
	}

	return &MetalSlab{
		raw:      raw,
		elemLen:  elemCount,
		pageSize: pageSize,
		buf:      buf,
	}, nil
}

// Close releases the underlying mmap slab. Callers must ensure no GPU work or
// RDMA memory region still references the slab before calling Close.
func (s *MetalSlab) Close() error {
	if s == nil || s.raw == nil {
		return nil
	}
	raw := s.raw
	s.raw = nil
	s.buf = nil
	return syscall.Munmap(raw)
}

// Addr returns the page-aligned virtual address shared by mmap, MTLBuffer, and RDMA.
func (s *MetalSlab) Addr() uintptr {
	if s == nil || len(s.raw) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(unsafe.SliceData(s.raw)))
}

// Bytes returns the full page-aligned byte slice backing the Metal buffer.
func (s *MetalSlab) Bytes() []byte { return s.raw }

// PayloadBytes returns the active float32 tensor byte slice (elemLen * 4).
func (s *MetalSlab) PayloadBytes() []byte { return s.raw[:s.elemLen*4] }

// Float32s returns a zero-copy float32 view over the slab's active elements.
func (s *MetalSlab) Float32s() []float32 {
	if s == nil || s.elemLen == 0 {
		return nil
	}
	return unsafe.Slice((*float32)(unsafe.Pointer(unsafe.SliceData(s.raw))), s.elemLen)
}

// Buffer returns the zero-copy MTLBuffer handle.
func (s *MetalSlab) Buffer() metal.MTLBuffer { return s.buf }

// AlignedBytes returns the total page-aligned byte capacity.
func (s *MetalSlab) AlignedBytes() int { return len(s.raw) }

// PageSize returns the system page size used for alignment.
func (s *MetalSlab) PageSize() int { return s.pageSize }

// GPUContext holds the Metal device, command queue, and compiled compute pipelines.
type GPUContext struct {
	Device     metal.MTLDeviceObject
	DeviceName string
	Queue      metal.MTLCommandQueue
	Recorder   *unifiedtrace.Recorder
	fillPipe   metal.MTLComputePipelineState
	reducePipe metal.MTLComputePipelineState
}

// NewGPUContext initializes the default Metal device and compiles the demo kernels.
func NewGPUContext() (*GPUContext, error) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return nil, fmt.Errorf("no Metal device available")
	}
	queue := dev.NewCommandQueue()
	if queue.GetID() == 0 {
		return nil, fmt.Errorf("failed to create Metal command queue")
	}

	lib, err := dev.NewLibraryWithSourceOptionsError(metalKernelSource, nil)
	if err != nil {
		return nil, fmt.Errorf("compile Metal shaders: %w", err)
	}

	fillFn := lib.NewFunctionWithName("fill_tensor")
	if fillFn.GetID() == 0 {
		return nil, fmt.Errorf("Metal kernel fill_tensor not found")
	}
	fillPipe, err := dev.NewComputePipelineStateWithFunctionError(fillFn)
	if err != nil {
		return nil, fmt.Errorf("create fill_tensor pipeline: %w", err)
	}

	reduceFn := lib.NewFunctionWithName("reduce_add")
	if reduceFn.GetID() == 0 {
		return nil, fmt.Errorf("Metal kernel reduce_add not found")
	}
	reducePipe, err := dev.NewComputePipelineStateWithFunctionError(reduceFn)
	if err != nil {
		return nil, fmt.Errorf("create reduce_add pipeline: %w", err)
	}

	return &GPUContext{
		Device:     dev,
		DeviceName: dev.Name(),
		Queue:      queue,
		fillPipe:   fillPipe,
		reducePipe: reducePipe,
	}, nil
}

// FillTensor dispatches the fill_tensor GPU kernel in-place on slab.
func (g *GPUContext) FillTensor(slab *MetalSlab, rank uint32) error {
	var paramBytes [8]byte
	binary.LittleEndian.PutUint32(paramBytes[0:4], rank)
	binary.LittleEndian.PutUint32(paramBytes[4:8], uint32(slab.elemLen))

	cb := g.Queue.CommandBuffer()
	enc := cb.ComputeCommandEncoder()
	enc.SetComputePipelineState(g.fillPipe)
	enc.SetBufferWithOffsetAtIndex(slab.Buffer(), 0, 0)
	enc.SetBytesLengthAtIndex(paramBytes[:], 1)

	tg := g.fillPipe.MaxTotalThreadsPerThreadgroup()
	if tg > uint(slab.elemLen) {
		tg = uint(slab.elemLen)
	}
	if tg == 0 {
		tg = 1
	}
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(slab.elemLen), Height: 1, Depth: 1},
		metal.MTLSize{Width: tg, Height: 1, Depth: 1},
	)
	enc.EndEncoding()
	var commitNS uint64
	if g.Recorder != nil {
		commitNS = g.Recorder.Clock().AbsoluteNowNS()
	}
	cb.Commit()
	cb.WaitUntilCompleted()
	if g.Recorder != nil {
		g.Recorder.RecordCommandBuffer("metal.fill_tensor", commitNS, cb, map[string]any{
			"rank":  rank,
			"elems": slab.elemLen,
		})
	}
	return nil
}

// ReduceAdd dispatches the reduce_add GPU kernel in-place: dst[i] += src[i].
func (g *GPUContext) ReduceAdd(dst, src *MetalSlab) error {
	if dst.elemLen != src.elemLen {
		return fmt.Errorf("reduce_add length mismatch: dst=%d src=%d", dst.elemLen, src.elemLen)
	}
	var countBytes [4]byte
	binary.LittleEndian.PutUint32(countBytes[:], uint32(dst.elemLen))

	cb := g.Queue.CommandBuffer()
	enc := cb.ComputeCommandEncoder()
	enc.SetComputePipelineState(g.reducePipe)
	enc.SetBufferWithOffsetAtIndex(dst.Buffer(), 0, 0)
	enc.SetBufferWithOffsetAtIndex(src.Buffer(), 0, 1)
	enc.SetBytesLengthAtIndex(countBytes[:], 2)

	tg := g.reducePipe.MaxTotalThreadsPerThreadgroup()
	if tg > uint(dst.elemLen) {
		tg = uint(dst.elemLen)
	}
	if tg == 0 {
		tg = 1
	}
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(dst.elemLen), Height: 1, Depth: 1},
		metal.MTLSize{Width: tg, Height: 1, Depth: 1},
	)
	enc.EndEncoding()
	var commitNS uint64
	if g.Recorder != nil {
		commitNS = g.Recorder.Clock().AbsoluteNowNS()
	}
	cb.Commit()
	cb.WaitUntilCompleted()
	if g.Recorder != nil {
		g.Recorder.RecordCommandBuffer("metal.reduce_add", commitNS, cb, map[string]any{
			"elems": dst.elemLen,
		})
	}
	return nil
}

// ExpectedRankValue returns the deterministic float32 written by fill_tensor.
func ExpectedRankValue(rank uint32, idx int) float32 {
	return float32(rank+1) + float32(idx%251)*0.25
}

// VerifyTensor checks every element against wantFn and returns the float64 sum.
func VerifyTensor(data []float32, wantFn func(i int) float32) (float64, error) {
	var sum float64
	for i, got := range data {
		want := wantFn(i)
		if math.Abs(float64(got-want)) > 1e-5 {
			return 0, fmt.Errorf("element[%d]: got %g, want %g", i, got, want)
		}
		sum += float64(got)
	}
	return sum, nil
}

func alignUp(n, align int) int {
	if align <= 1 {
		return n
	}
	return (n + align - 1) &^ (align - 1)
}
