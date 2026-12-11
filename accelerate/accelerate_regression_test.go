//go:build darwin

package accelerate_test

import (
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/tmc/apple/accelerate"
)

func TestVImageConvolveMultiKernelARGBFFFF(t *testing.T) {
	var _ func(
		*accelerate.VImage_Buffer,
		*accelerate.VImage_Buffer,
		unsafe.Pointer,
		accelerate.VImagePixelCount,
		accelerate.VImagePixelCount,
		*[4]*float32,
		uint32,
		uint32,
		*[4]float32,
		accelerate.Pixel_FFFF,
		accelerate.VImage_Flags,
	) accelerate.VImage_Error = accelerate.VImageConvolveMultiKernel_ARGBFFFF

	const w, h = 4, 4
	srcPix := make([]float32, w*h*4)
	dstPix := make([]float32, w*h*4)
	for i := range srcPix {
		srcPix[i] = float32(i+1) * 0.25
	}
	k := [1]float32{1.0}
	kernels := [4]*float32{&k[0], &k[0], &k[0], &k[0]}

	var p runtime.Pinner
	p.Pin(&srcPix[0])
	p.Pin(&dstPix[0])
	p.Pin(&k[0])
	p.Pin(&kernels)
	defer p.Unpin()

	src := accelerate.VImage_Buffer{
		Data:     unsafe.Pointer(&srcPix[0]),
		Height:   h,
		Width:    w,
		RowBytes: w * 4 * 4,
	}
	dst := accelerate.VImage_Buffer{
		Data:     unsafe.Pointer(&dstPix[0]),
		Height:   h,
		Width:    w,
		RowBytes: w * 4 * 4,
	}
	var biases [4]float32
	var bg accelerate.Pixel_FFFF

	verr := accelerate.VImageConvolveMultiKernel_ARGBFFFF(
		&src, &dst, nil, 0, 0, &kernels, 1, 1, &biases, bg,
		accelerate.VImage_Flags(accelerate.KvImageEdgeExtend),
	)
	if verr != 0 {
		t.Fatalf("VImageConvolveMultiKernel_ARGBFFFF = %d, want 0", verr)
	}
	for i := range srcPix {
		if math.Abs(float64(dstPix[i]-srcPix[i])) > 1e-5 {
			t.Fatalf("dstPix[%d] = %v, want %v", i, dstPix[i], srcPix[i])
		}
	}
}

func TestVImageHistogramCalculationARGB8888(t *testing.T) {
	const w, h = 4, 4
	pix := make([]byte, w*h*4)
	for i := 0; i < len(pix); i += 4 {
		pix[i+0] = 10
		pix[i+1] = 20
		pix[i+2] = 30
		pix[i+3] = 40
	}

	var p runtime.Pinner
	p.Pin(&pix[0])
	defer p.Unpin()

	buf := accelerate.VImage_Buffer{
		Data:     unsafe.Pointer(&pix[0]),
		Height:   h,
		Width:    w,
		RowBytes: w * 4,
	}
	var h0, h1, h2, h3 [256]accelerate.VImagePixelCount
	hist := [4]*accelerate.VImagePixelCount{&h0[0], &h1[0], &h2[0], &h3[0]}
	verr := accelerate.VImageHistogramCalculation_ARGB8888(&buf, &hist, accelerate.VImage_Flags(accelerate.KvImageNoFlags))
	if verr != 0 {
		t.Fatalf("VImageHistogramCalculation_ARGB8888 = %d, want 0", verr)
	}
	if h0[10] != 16 || h1[20] != 16 || h2[30] != 16 || h3[40] != 16 {
		t.Fatalf("histogram counts = (%d,%d,%d,%d), want (16,16,16,16)", h0[10], h1[20], h2[30], h3[40])
	}
}
