//go:build darwin

package metalmem_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metalmem"
)

func testDevice(t *testing.T) metal.MTLDevice {
	t.Helper()
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	return dev
}

func compileTestPipeline(t *testing.T, dev metal.MTLDevice, src, kernel string) (metal.MTLComputePipelineState, func()) {
	t.Helper()
	lib, err := dev.NewLibraryWithSourceOptionsError(src, nil)
	if err != nil {
		t.Fatalf("compile library: %v", err)
	}
	fn := lib.NewFunctionWithName(kernel)
	if fn == nil || fn.GetID() == 0 {
		objectivec.ObjectFromID(lib.GetID()).Release()
		t.Fatalf("kernel function %q not found", kernel)
	}
	pso, err := dev.NewComputePipelineStateWithFunctionError(fn)
	if err != nil {
		objectivec.ObjectFromID(fn.GetID()).Release()
		objectivec.ObjectFromID(lib.GetID()).Release()
		t.Fatalf("create pipeline %q: %v", kernel, err)
	}
	return pso, func() {
		objectivec.ObjectFromID(pso.GetID()).Release()
		objectivec.ObjectFromID(fn.GetID()).Release()
		objectivec.ObjectFromID(lib.GetID()).Release()
	}
}

func TestElementConstraintTypes(t *testing.T) {
	dev := testDevice(t)

	type namedFloat32 float32

	check := func(name string, gotLen, wantLen, gotBytes, wantBytes int) {
		t.Helper()
		if gotLen != wantLen || gotBytes != wantBytes {
			t.Fatalf("%s: len=%d bytes=%d, want len=%d bytes=%d", name, gotLen, gotBytes, wantLen, wantBytes)
		}
	}

	sI8, err := metalmem.Alloc[int8](dev, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer sI8.Close()
	check("int8", sI8.Len(), 4, sI8.ByteLen(), 4)

	sU8, err := metalmem.Alloc[uint8](dev, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer sU8.Close()
	check("uint8", sU8.Len(), 4, sU8.ByteLen(), 4)

	sI16, err := metalmem.Alloc[int16](dev, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer sI16.Close()
	check("int16", sI16.Len(), 4, sI16.ByteLen(), 8)

	sU16, err := metalmem.Alloc[uint16](dev, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer sU16.Close()
	check("uint16", sU16.Len(), 4, sU16.ByteLen(), 8)

	sI32, err := metalmem.Alloc[int32](dev, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer sI32.Close()
	check("int32", sI32.Len(), 4, sI32.ByteLen(), 16)

	sU32, err := metalmem.Alloc[uint32](dev, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer sU32.Close()
	check("uint32", sU32.Len(), 4, sU32.ByteLen(), 16)

	sI64, err := metalmem.Alloc[int64](dev, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer sI64.Close()
	check("int64", sI64.Len(), 4, sI64.ByteLen(), 32)

	sU64, err := metalmem.Alloc[uint64](dev, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer sU64.Close()
	check("uint64", sU64.Len(), 4, sU64.ByteLen(), 32)

	sF32, err := metalmem.Alloc[float32](dev, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer sF32.Close()
	check("float32", sF32.Len(), 4, sF32.ByteLen(), 16)

	sF64, err := metalmem.Alloc[float64](dev, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer sF64.Close()
	check("float64", sF64.Len(), 4, sF64.ByteLen(), 32)

	sNamed, err := metalmem.AllocFromSlice(dev, []namedFloat32{1, 2})
	if err != nil {
		t.Fatal(err)
	}
	defer sNamed.Close()
	check("namedFloat32", sNamed.Len(), 2, sNamed.ByteLen(), 8)
}

func TestAllocationInputsFailClosed(t *testing.T) {
	dev := testDevice(t)
	var zeroDev metal.MTLDeviceObject
	tooMany := int(^uint(0)>>1)/8 + 1

	path := filepath.Join(t.TempDir(), "small")
	if err := os.WriteFile(path, []byte{1, 2, 3, 4}, 0o400); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	tests := []struct {
		name string
		fn   func() error
		want string
	}{
		{
			name: "alloc nil device even for zero count",
			fn: func() error {
				_, err := metalmem.Alloc[float32](nil, 0)
				return err
			},
			want: "nil device",
		},
		{
			name: "alloc zero-id device",
			fn: func() error {
				_, err := metalmem.Alloc[float32](zeroDev, 4)
				return err
			},
			want: "nil device",
		},
		{
			name: "alloc negative count",
			fn: func() error {
				_, err := metalmem.Alloc[float32](dev, -1)
				return err
			},
			want: "negative allocation count",
		},
		{
			name: "alloc byte count overflows int",
			fn: func() error {
				_, err := metalmem.Alloc[uint64](dev, tooMany)
				return err
			},
			want: "allocation size overflows",
		},
		{
			name: "alloc from slice nil device even for empty slice",
			fn: func() error {
				_, err := metalmem.AllocFromSlice[float32](nil, nil)
				return err
			},
			want: "nil device",
		},
		{
			name: "mmap nil device",
			fn: func() error {
				_, err := metalmem.AllocMMapZeroCopy[byte](nil, f, 0, 1)
				return err
			},
			want: "nil device",
		},
		{
			name: "mmap zero-id device",
			fn: func() error {
				_, err := metalmem.AllocMMapZeroCopy[byte](zeroDev, f, 0, 1)
				return err
			},
			want: "nil device",
		},
		{
			name: "mmap nil file",
			fn: func() error {
				_, err := metalmem.AllocMMapZeroCopy[byte](dev, nil, 0, 1)
				return err
			},
			want: "nil mmap file",
		},
		{
			name: "mmap negative offset",
			fn: func() error {
				_, err := metalmem.AllocMMapZeroCopy[byte](dev, f, -1, 1)
				return err
			},
			want: "negative mmap offset",
		},
		{
			name: "mmap negative count",
			fn: func() error {
				_, err := metalmem.AllocMMapZeroCopy[byte](dev, f, 0, -1)
				return err
			},
			want: "negative allocation count",
		},
		{
			name: "mmap byte count overflows int",
			fn: func() error {
				_, err := metalmem.AllocMMapZeroCopy[uint64](dev, f, 0, tooMany)
				return err
			},
			want: "allocation size overflows",
		},
		{
			name: "mmap unaligned offset for uint32",
			fn: func() error {
				_, err := metalmem.AllocMMapZeroCopy[uint32](dev, f, 1, 1)
				return err
			},
			want: "not aligned for element",
		},
		{
			name: "mmap range past EOF",
			fn: func() error {
				_, err := metalmem.AllocMMapZeroCopy[byte](dev, f, 0, 5)
				return err
			},
			want: "exceeds file size",
		},
		{
			name: "mmap offset past EOF",
			fn: func() error {
				_, err := metalmem.AllocMMapZeroCopy[byte](dev, f, 8, 1)
				return err
			},
			want: "exceeds file size",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.fn()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestAllocZeroCountAndEmptySlice(t *testing.T) {
	dev := testDevice(t)

	s1, err := metalmem.Alloc[float32](dev, 0)
	if err != nil {
		t.Fatalf("Alloc(0): %v", err)
	}
	s2, err := metalmem.AllocFromSlice[float32](dev, nil)
	if err != nil {
		t.Fatalf("AllocFromSlice(nil): %v", err)
	}
	for _, s := range []metalmem.Slice[float32]{s1, s2} {
		if s.Buffer() != nil || s.Len() != 0 || s.Cap() != 0 || s.ByteLen() != 0 || s.HostSlice() != nil {
			t.Fatalf("empty slice not zero: buf=%v len=%d cap=%d bytes=%d", s.Buffer(), s.Len(), s.Cap(), s.ByteLen())
		}
		if err := s.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
	}
}

func TestAllocAndCopies(t *testing.T) {
	dev := testDevice(t)

	s, err := metalmem.Alloc[float32](dev, 64)
	if err != nil {
		t.Fatalf("Alloc: %v", err)
	}
	defer s.Close()

	if s.Len() != 64 || s.Cap() != 64 || s.ByteLen() != 256 || s.Offset() != 0 {
		t.Fatalf("unexpected slice metadata: len=%d cap=%d bytes=%d off=%d", s.Len(), s.Cap(), s.ByteLen(), s.Offset())
	}

	src := make([]float32, 64)
	for i := range src {
		src[i] = float32(i) * 1.5
	}
	if err := s.CopyFromHost(src); err != nil {
		t.Fatalf("CopyFromHost: %v", err)
	}

	sub, err := s.Slice(10, 20)
	if err != nil {
		t.Fatalf("Slice(10, 20): %v", err)
	}
	if sub.Len() != 10 || sub.Cap() != 54 || sub.Offset() != 40 || sub.ByteLen() != 40 {
		t.Fatalf("sub metadata: len=%d cap=%d off=%d bytes=%d", sub.Len(), sub.Cap(), sub.Offset(), sub.ByteLen())
	}

	dst := make([]float32, 10)
	if err := sub.CopyToHost(dst); err != nil {
		t.Fatalf("CopyToHost: %v", err)
	}
	for i := range dst {
		if dst[i] != src[10+i] {
			t.Fatalf("sub[%d] = %v, want %v", i, dst[i], src[10+i])
		}
	}

	if _, err := s.Slice(-1, 5); err == nil {
		t.Fatal("negative low bound succeeded")
	}
	if _, err := s.Slice(5, 4); err == nil {
		t.Fatal("high < low succeeded")
	}
	if _, err := s.Slice(0, 65); err == nil {
		t.Fatal("high > cap succeeded")
	}
	if err := s.CopyFromHost(make([]float32, 65)); err == nil {
		t.Fatal("CopyFromHost oversized succeeded")
	}
	if err := s.CopyToHost(make([]float32, 63)); err == nil {
		t.Fatal("CopyToHost undersized succeeded")
	}
	if err := s.CopyToHost(nil); err == nil {
		t.Fatal("CopyToHost nil destination succeeded")
	}
}

func TestClosedSliceFailsClosed(t *testing.T) {
	dev := testDevice(t)

	s, err := metalmem.Alloc[uint32](dev, 4)
	if err != nil {
		t.Fatal(err)
	}
	sub, err := s.Slice(1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := sub.Close(); err != nil {
		t.Fatalf("second Close via sub-slice: %v", err)
	}
	if s.Buffer() != nil || sub.Buffer() != nil || s.HostSlice() != nil || sub.HostSlice() != nil {
		t.Fatal("closed allocation remains accessible")
	}
	if _, err := sub.Slice(0, 1); err == nil {
		t.Fatal("Slice on closed allocation succeeded")
	}
	if err := sub.CopyFromHost([]uint32{1}); err == nil {
		t.Fatal("CopyFromHost on closed allocation succeeded")
	}
	if err := sub.CopyToHost(make([]uint32, 2)); err == nil {
		t.Fatal("CopyToHost on closed allocation succeeded")
	}
}

func TestZeroSliceIsSafe(t *testing.T) {
	var s metalmem.Slice[float32]
	if s.Buffer() != nil {
		t.Error("zero Slice has non-nil Buffer")
	}
	if s.HostSlice() != nil {
		t.Error("zero Slice has non-nil HostSlice")
	}
	if s.ByteLen() != 0 || s.Len() != 0 || s.Cap() != 0 || s.Offset() != 0 {
		t.Errorf("zero Slice metadata non-zero")
	}
	if err := s.CopyFromHost(nil); err != nil {
		t.Errorf("CopyFromHost(nil) = %v, want nil", err)
	}
	if err := s.CopyToHost(nil); err != nil {
		t.Errorf("CopyToHost(nil) = %v, want nil", err)
	}
	if err := s.Close(); err != nil {
		t.Errorf("Close() = %v, want nil", err)
	}
}

func TestAllocMMapZeroCopyLiveGPUAndDeallocator(t *testing.T) {
	dev := testDevice(t)

	path := filepath.Join(t.TempDir(), "weights.bin")
	contents := make([]byte, os.Getpagesize()-7)
	contents[17] = 0x29
	if err := os.WriteFile(path, contents, 0o400); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	// Zero-count mmap within file bounds succeeds and returns zero Slice.
	empty, err := metalmem.AllocMMapZeroCopy[byte](dev, f, 0, 0)
	if err != nil {
		t.Fatalf("zero-count mmap: %v", err)
	}
	if empty.Buffer() != nil || empty.Len() != 0 {
		t.Fatalf("zero-count mmap returned non-zero slice")
	}

	s, err := metalmem.AllocMMapZeroCopy[byte](dev, f, 0, len(contents))
	if err != nil {
		t.Fatalf("AllocMMapZeroCopy: %v", err)
	}
	if got := s.HostSlice()[17]; got != 0x29 {
		s.Close()
		t.Fatalf("mapped byte = %#x, want 0x29", got)
	}

	out, err := metalmem.Alloc[byte](dev, 1)
	if err != nil {
		s.Close()
		t.Fatal(err)
	}
	defer out.Close()

	pso, cleanup := compileTestPipeline(t, dev, `
#include <metal_stdlib>
using namespace metal;
kernel void read_and_mark(device uchar *src [[buffer(0)]], device uchar *dst [[buffer(1)]]) {
	dst[0] = src[17];
	src[17] = 0x5a;
}
`, "read_and_mark")
	defer cleanup()

	queue := dev.NewCommandQueue()
	defer objectivec.ObjectFromID(queue.GetID()).Release()

	cb := queue.CommandBuffer()
	enc := cb.ComputeCommandEncoder()
	enc.SetComputePipelineState(pso)
	enc.SetBufferWithOffsetAtIndex(s.Buffer(), s.Offset(), 0)
	enc.SetBufferWithOffsetAtIndex(out.Buffer(), out.Offset(), 1)
	one := metal.MTLSize{Width: 1, Height: 1, Depth: 1}
	enc.DispatchThreadsThreadsPerThreadgroup(one, one)
	enc.EndEncoding()
	cb.Commit()

	// Close s immediately after Commit while the command buffer still retains
	// the MTLBuffer. Because munmap runs inside Metal's deallocator block,
	// the GPU can still safely read and write the mapped pages until completion.
	if err := s.Close(); err != nil {
		t.Fatalf("s.Close: %v", err)
	}
	cb.WaitUntilCompleted()
	if cb.Status() != metal.MTLCommandBufferStatusCompleted {
		t.Fatalf("command buffer status = %v, want Completed", cb.Status())
	}

	var got [1]byte
	if err := out.CopyToHost(got[:]); err != nil {
		t.Fatal(err)
	}
	if got[0] != 0x29 {
		t.Fatalf("GPU read byte = %#x, want 0x29", got[0])
	}

	// Private mapping must not modify the underlying file.
	b := []byte{0}
	if _, err := f.ReadAt(b, 17); err != nil {
		t.Fatal(err)
	}
	if b[0] != 0x29 {
		t.Fatalf("file byte modified to %#x, want 0x29", b[0])
	}
}

func TestAllocMMapZeroCopyNonPageOffset(t *testing.T) {
	dev := testDevice(t)

	path := filepath.Join(t.TempDir(), "offset.bin")
	contents := make([]byte, os.Getpagesize())
	contents[37] = 0x6b
	if err := os.WriteFile(path, contents, 0o400); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	s, err := metalmem.AllocMMapZeroCopy[byte](dev, f, 37, 1)
	if err != nil {
		t.Fatalf("AllocMMapZeroCopy: %v", err)
	}
	defer s.Close()

	if s.Offset() != 37 || s.Len() != 1 || s.Cap() != 1 || s.ByteLen() != 1 || s.HostSlice()[0] != 0x6b {
		t.Fatalf("offset=%d len=%d cap=%d bytes=%d data=%#x", s.Offset(), s.Len(), s.Cap(), s.ByteLen(), s.HostSlice()[0])
	}
}
