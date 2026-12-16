//go:build darwin

package main

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/x/ane"
)

var (
	cfReleaseOnce sync.Once
	cfReleaseFn   func(uintptr)
)

func cfRelease(ref uintptr) {
	if ref == 0 {
		return
	}
	cfReleaseOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&cfReleaseFn, lib, "CFRelease")
	})
	if cfReleaseFn != nil {
		cfReleaseFn(ref)
	}
}

// allocFP16Surface allocates a caller-owned IOSurface matching a compiled
// model's fp16 TensorLayout and returns its ref along with a release function.
func allocFP16Surface(layout ane.TensorLayout) (coregraphics.IOSurfaceRef, func(), error) {
	if layout.ElemSize != 2 {
		return 0, nil, fmt.Errorf("expected fp16 ElemSize=2, got %d", layout.ElemSize)
	}
	if layout.RowStride%64 != 0 || layout.RowStride < ane.RowStrideFor(layout.Width, layout.ElemSize) {
		return 0, nil, fmt.Errorf("invalid RowStride %d for width %d", layout.RowStride, layout.Width)
	}
	alloc := layout.AllocSize()
	surfHeight := layout.Channels * layout.Height
	keys := [6]corefoundation.CFStringRef{
		cfString("IOSurfaceWidth"),
		cfString("IOSurfaceHeight"),
		cfString("IOSurfaceBytesPerElement"),
		cfString("IOSurfaceBytesPerRow"),
		cfString("IOSurfaceAllocSize"),
		cfString("IOSurfacePixelFormat"),
	}
	values := [6]corefoundation.CFNumberRef{
		cfInt(layout.Width),
		cfInt(surfHeight),
		cfInt(layout.ElemSize),
		cfInt(layout.RowStride),
		cfInt(alloc),
		cfInt(0),
	}
	dict := corefoundation.CFDictionaryCreate(
		0,
		unsafe.Pointer(&keys[0]),
		unsafe.Pointer(&values[0]),
		6,
		nil,
		nil,
	)
	ref := iosurface.IOSurfaceCreate(corefoundation.CFDictionaryRef(dict))
	cfRelease(uintptr(dict))
	for i := range keys {
		cfRelease(uintptr(keys[i]))
		cfRelease(uintptr(values[i]))
	}
	if ref == 0 {
		return 0, nil, fmt.Errorf("IOSurfaceCreate failed for layout [%d,%d,%d] alloc=%d",
			layout.Channels, layout.Height, layout.Width, alloc)
	}
	release := func() {
		cfRelease(uintptr(ref))
	}
	return coregraphics.IOSurfaceRef(ref), release, nil
}

func cfString(s string) corefoundation.CFStringRef {
	return corefoundation.CFStringCreateWithCString(0, s, 0x08000100) // kCFStringEncodingUTF8
}

func cfInt(v int) corefoundation.CFNumberRef {
	val := int64(v)
	return corefoundation.CFNumberCreate(0, corefoundation.KCFNumberSInt64Type, unsafe.Pointer(&val))
}

// writeSurfaceFP16 writes channel-first float32 data into a caller-owned fp16
// IOSurface respecting RowStride and PlaneStride.
func writeSurfaceFP16(ref coregraphics.IOSurfaceRef, layout ane.TensorLayout, data []float32) error {
	want := layout.LogicalElements()
	if len(data) != want {
		return fmt.Errorf("writeSurfaceFP16: got %d elements, want %d", len(data), want)
	}
	surfRef := iosurface.IOSurfaceRef(ref)
	iosurface.IOSurfaceLock(surfRef, 0, nil)
	defer iosurface.IOSurfaceUnlock(surfRef, 0, nil)
	base := iosurface.IOSurfaceGetBaseAddress(surfRef)
	if base == nil {
		return fmt.Errorf("writeSurfaceFP16: nil base address")
	}
	raw := unsafe.Slice((*byte)(base), layout.AllocSize())
	hw := layout.Height * layout.Width
	for c := range layout.Channels {
		for h := range layout.Height {
			off := c*layout.PlaneStride + h*layout.RowStride
			src := data[c*hw+h*layout.Width : c*hw+(h+1)*layout.Width]
			for w, v := range src {
				bits := ane.Float32ToFP16(v)
				raw[off+2*w] = byte(bits)
				raw[off+2*w+1] = byte(bits >> 8)
			}
		}
	}
	return nil
}

// readSurfaceFP16 reads channel-first fp16 values from a caller-owned IOSurface
// into dst respecting RowStride and PlaneStride.
func readSurfaceFP16(ref coregraphics.IOSurfaceRef, layout ane.TensorLayout, dst []float32) error {
	want := layout.LogicalElements()
	if len(dst) != want {
		return fmt.Errorf("readSurfaceFP16: got %d elements, want %d", len(dst), want)
	}
	surfRef := iosurface.IOSurfaceRef(ref)
	iosurface.IOSurfaceLock(surfRef, iosurface.KIOSurfaceLockReadOnly, nil)
	defer iosurface.IOSurfaceUnlock(surfRef, iosurface.KIOSurfaceLockReadOnly, nil)
	base := iosurface.IOSurfaceGetBaseAddress(surfRef)
	if base == nil {
		return fmt.Errorf("readSurfaceFP16: nil base address")
	}
	raw := unsafe.Slice((*byte)(base), layout.AllocSize())
	hw := layout.Height * layout.Width
	for c := range layout.Channels {
		for h := range layout.Height {
			off := c*layout.PlaneStride + h*layout.RowStride
			out := dst[c*hw+h*layout.Width : c*hw+(h+1)*layout.Width]
			for w := range out {
				bits := uint16(raw[off+2*w]) | uint16(raw[off+2*w+1])<<8
				out[w] = ane.FP16ToFloat32(bits)
			}
		}
	}
	return nil
}

// findInputIndexByName locates a compiled model input by its MIL parameter name.
// Multi-input ANE models can reorder input symbols relative to MIL declaration
// order, so callers should always resolve inputs by name when available.
func findInputIndexByName(m *ane.Model, name string) (int, error) {
	for i := range m.NumInputs() {
		if m.InputName(i) == name {
			return i, nil
		}
	}
	names := make([]string, m.NumInputs())
	for i := range names {
		names[i] = m.InputName(i)
	}
	return -1, fmt.Errorf("input %q not found in model inputs %v", name, names)
}
