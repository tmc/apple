//go:build darwin

package screentensor_test

import (
	"math"
	"testing"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/screentensor"
)

func createTestSurface(t *testing.T, w, h int) iosurface.IOSurfaceRef {
	t.Helper()
	bpr := (w*4 + 15) &^ 15
	allocSize := bpr * h
	const bgraFourCC = 0x42475241 // 'BGRA'

	keys := [6]unsafe.Pointer{
		cfStr("IOSurfaceWidth"),
		cfStr("IOSurfaceHeight"),
		cfStr("IOSurfaceBytesPerElement"),
		cfStr("IOSurfaceBytesPerRow"),
		cfStr("IOSurfaceAllocSize"),
		cfStr("IOSurfacePixelFormat"),
	}
	vals := [6]unsafe.Pointer{
		cfInt32(int32(w)),
		cfInt32(int32(h)),
		cfInt32(4),
		cfInt32(int32(bpr)),
		cfInt32(int32(allocSize)),
		cfInt32(int32(bgraFourCC)),
	}
	dict := corefoundation.CFDictionaryCreate(
		0,
		unsafe.Pointer(&keys[0]),
		unsafe.Pointer(&vals[0]),
		corefoundation.CFIndex(len(keys)),
		&corefoundation.KCFTypeDictionaryKeyCallBacks,
		&corefoundation.KCFTypeDictionaryValueCallBacks,
	)
	surf := iosurface.IOSurfaceCreate(dict)
	cfRelease(uintptr(dict))
	for i := range keys {
		cfRelease(uintptr(keys[i]))
		cfRelease(uintptr(vals[i]))
	}
	if surf == 0 {
		t.Fatalf("IOSurfaceCreate(%dx%d) returned 0", w, h)
	}
	t.Cleanup(func() { cfRelease(uintptr(surf)) })
	return surf
}

func fillSurfaceSolid(t *testing.T, surf iosurface.IOSurfaceRef, r, g, b byte) {
	t.Helper()
	if rc := iosurface.IOSurfaceLock(surf, 0, nil); rc != 0 {
		t.Fatalf("IOSurfaceLock: %d", rc)
	}
	defer iosurface.IOSurfaceUnlock(surf, 0, nil)

	w := int(iosurface.IOSurfaceGetWidth(surf))
	h := int(iosurface.IOSurfaceGetHeight(surf))
	bpr := int(iosurface.IOSurfaceGetBytesPerRow(surf))
	base := iosurface.IOSurfaceGetBaseAddress(surf)
	buf := unsafe.Slice((*byte)(base), bpr*h)

	for y := 0; y < h; y++ {
		row := buf[y*bpr : y*bpr+w*4]
		for x := 0; x < w; x++ {
			off := x * 4
			row[off+0] = b
			row[off+1] = g
			row[off+2] = r
			row[off+3] = 255
		}
	}
}

func fillSurfaceRect(t *testing.T, surf iosurface.IOSurfaceRef, x0, y0, rw, rh int, r, g, b byte) {
	t.Helper()
	if rc := iosurface.IOSurfaceLock(surf, 0, nil); rc != 0 {
		t.Fatalf("IOSurfaceLock: %d", rc)
	}
	defer iosurface.IOSurfaceUnlock(surf, 0, nil)

	w := int(iosurface.IOSurfaceGetWidth(surf))
	h := int(iosurface.IOSurfaceGetHeight(surf))
	bpr := int(iosurface.IOSurfaceGetBytesPerRow(surf))
	base := iosurface.IOSurfaceGetBaseAddress(surf)
	buf := unsafe.Slice((*byte)(base), bpr*h)

	for y := y0; y < y0+rh && y < h; y++ {
		if y < 0 {
			continue
		}
		row := buf[y*bpr : y*bpr+w*4]
		for x := x0; x < x0+rw && x < w; x++ {
			if x < 0 {
				continue
			}
			off := x * 4
			row[off+0] = b
			row[off+1] = g
			row[off+2] = r
			row[off+3] = 255
		}
	}
}

func float16ToFloat32(h uint16) float32 {
	sign := uint32(h>>15) << 31
	exp := uint32((h >> 10) & 0x1f)
	frac := uint32(h & 0x3ff)
	switch exp {
	case 0:
		if frac == 0 {
			return math.Float32frombits(sign)
		}
		// Subnormal
		f := float32(frac) / (1 << 24)
		if sign != 0 {
			return -f
		}
		return f
	case 31:
		if frac == 0 {
			return math.Float32frombits(sign | 0x7f800000)
		}
		return math.Float32frombits(sign | 0x7fc00000 | (frac << 13))
	default:
		return math.Float32frombits(sign | ((exp + 112) << 23) | (frac << 13))
	}
}

func TestConfigValidation(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device")
	}

	cases := []struct {
		name string
		cfg  screentensor.Config
	}{
		{"negative width", screentensor.Config{Width: -1, Height: 224}},
		{"zero height with width", screentensor.Config{Width: 224, Height: 0}},
		{"negative std", screentensor.Config{Width: 64, Height: 64, Std: [3]float32{1, -1, 1}}},
		{"bad dtype", screentensor.Config{Width: 64, Height: 64, DType: screentensor.DType(99)}},
		{"negative tile", screentensor.Config{Width: 64, Height: 64, TileSize: -8}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := screentensor.NewPipeline(dev, tc.cfg)
			if err == nil {
				p.Close()
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestNormalizeFP32AndFP16(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device")
	}

	surf := createTestSurface(t, 256, 256)
	const rVal, gVal, bVal byte = 200, 120, 40
	fillSurfaceSolid(t, surf, rVal, gVal, bVal)

	wantR := (float32(rVal)/255.0 - screentensor.CLIPMean[0]) / screentensor.CLIPStd[0]
	wantG := (float32(gVal)/255.0 - screentensor.CLIPMean[1]) / screentensor.CLIPStd[1]
	wantB := (float32(bVal)/255.0 - screentensor.CLIPMean[2]) / screentensor.CLIPStd[2]

	for _, tc := range []struct {
		name  string
		dtype screentensor.DType
		tol   float32
	}{
		{"fp32", screentensor.FP32, 1e-5},
		{"fp16", screentensor.FP16, 1e-3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := screentensor.NewPipeline(dev, screentensor.Config{
				Width:  64,
				Height: 64,
				DType:  tc.dtype,
			})
			if err != nil {
				t.Fatalf("NewPipeline: %v", err)
			}
			defer p.Close()

			res, err := p.ProcessSurface(surf)
			if err != nil {
				t.Fatalf("ProcessSurface: %v", err)
			}
			if !res.Changed {
				t.Fatalf("expected Changed=true")
			}
			if res.Buffer == nil || res.Buffer.GetID() == 0 {
				t.Fatalf("expected valid output Metal buffer")
			}

			plane := 64 * 64
			var maxErr float32
			for c, want := range [3]float32{wantR, wantG, wantB} {
				for i := 0; i < plane; i++ {
					idx := c*plane + i
					var got float32
					if tc.dtype == screentensor.FP32 {
						got = unsafe.Slice((*float32)(res.Buffer.Contents()), 3*plane)[idx]
					} else {
						bits := unsafe.Slice((*uint16)(res.Buffer.Contents()), 3*plane)[idx]
						got = float16ToFloat32(bits)
					}
					d := float32(math.Abs(float64(got - want)))
					if d > maxErr {
						maxErr = d
					}
				}
			}
			if maxErr > tc.tol {
				t.Errorf("%s max abs error = %g, want <= %g", tc.name, maxErr, tc.tol)
			}
			t.Logf("%s max_abs_err=%g gpu=%v", tc.name, maxErr, res.GPUDuration)
		})
	}
}

func TestTileDiffChangeGate(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device")
	}

	surf := createTestSurface(t, 640, 360)
	fillSurfaceSolid(t, surf, 30, 60, 90)

	p, err := screentensor.NewPipeline(dev, screentensor.Config{
		Width:         128,
		Height:        128,
		DType:         screentensor.FP16,
		DiffThreshold: 0.005,
		TileSize:      32,
	})
	if err != nil {
		t.Fatalf("NewPipeline: %v", err)
	}
	defer p.Close()

	// Frame 0: initial keyframe must be marked changed.
	r0, err := p.ProcessSurface(surf)
	if err != nil {
		t.Fatalf("frame 0: %v", err)
	}
	if !r0.Changed || r0.DiffScore != 1.0 {
		t.Fatalf("frame 0: got Changed=%v DiffScore=%v, want true, 1.0", r0.Changed, r0.DiffScore)
	}

	// Frame 1: identical surface must be skipped with DiffScore == 0.
	r1, err := p.ProcessSurface(surf)
	if err != nil {
		t.Fatalf("frame 1: %v", err)
	}
	if r1.Changed || r1.DiffScore != 0 {
		t.Fatalf("frame 1 (static): got Changed=%v DiffScore=%v, want false, 0", r1.Changed, r1.DiffScore)
	}

	// Frame 2: localized cursor-sized 16x16 update must trigger a tile-diff hit.
	fillSurfaceRect(t, surf, 100, 100, 16, 16, 250, 250, 250)
	r2, err := p.ProcessSurface(surf)
	if err != nil {
		t.Fatalf("frame 2: %v", err)
	}
	if !r2.Changed || r2.DiffScore < 0.005 {
		t.Fatalf("frame 2 (cursor update): got Changed=%v DiffScore=%v, want true, >=0.005", r2.Changed, r2.DiffScore)
	}

	// Frame 3: unchanged after cursor update must be skipped again.
	r3, err := p.ProcessSurface(surf)
	if err != nil {
		t.Fatalf("frame 3: %v", err)
	}
	if r3.Changed || r3.DiffScore != 0 {
		t.Fatalf("frame 3 (static after update): got Changed=%v DiffScore=%v, want false, 0", r3.Changed, r3.DiffScore)
	}

	// Reset forces next frame to be a keyframe even if pixels did not change.
	p.Reset()
	r4, err := p.ProcessSurface(surf)
	if err != nil {
		t.Fatalf("frame 4 (after reset): %v", err)
	}
	if !r4.Changed {
		t.Fatalf("frame 4 (after reset): expected Changed=true")
	}
	t.Logf("keyframe=%v static=%v cursor_diff=%.4f cursor=%v", r0.GPUDuration, r1.GPUDuration, r2.DiffScore, r2.GPUDuration)
}

func cfStr(s string) unsafe.Pointer {
	ref := corefoundation.CFStringCreateWithCString(0, s, 0x08000100)
	return refPtr(uintptr(ref))
}

func cfInt32(v int32) unsafe.Pointer {
	ref := corefoundation.CFNumberCreate(0, corefoundation.KCFNumberSInt32Type, unsafe.Pointer(&v))
	return refPtr(uintptr(ref))
}

func refPtr(p uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&p))
}

func cfRelease(p uintptr) {
	if p != 0 {
		corefoundation.CFRelease(refPtr(p))
	}
}
