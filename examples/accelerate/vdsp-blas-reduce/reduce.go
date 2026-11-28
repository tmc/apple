//go:build darwin

package main

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/accelerate"
)

// Op identifies an elementwise reduction operation matching x/jaccl.ReduceOp.
type Op int

const (
	OpSum Op = iota
	OpMin
	OpMax
)

func (op Op) String() string {
	switch op {
	case OpSum:
		return "Sum"
	case OpMin:
		return "Min"
	case OpMax:
		return "Max"
	default:
		return "Unknown"
	}
}

// DefaultFloat16TileElems is the number of elements converted per tile by
// Reducer.ReduceFloat16. Two float32 tiles of 32768 elements occupy 256 KiB
// total, staying resident in Apple Silicon L2 cache even on 64 MiB payloads.
const DefaultFloat16TileElems = 32768

// Direct Accelerate symbol addresses resolved once via purego.Dlsym so that
// all-GPR vDSP and vImage calls can invoke purego.SyscallN with 0 allocs/op
// (avoiding purego.RegisterFunc's reflect.MakeFunc per-call boxing).
var (
	symOnce     sync.Once
	symErr      error
	symVDSPvadd uintptr
	symVDSPvmin uintptr
	symVDSPvmax uintptr
	symVDSPsve  uintptr
	symF16ToF32 uintptr
	symF32ToF16 uintptr
)

func initSymbols() {
	symOnce.Do(func() {
		const path = "/System/Library/Frameworks/Accelerate.framework/Accelerate"
		h, err := purego.Dlopen(path, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			symErr = fmt.Errorf("dlopen Accelerate: %w", err)
			return
		}
		resolve := func(name string) uintptr {
			if symErr != nil {
				return 0
			}
			addr, err := purego.Dlsym(h, name)
			if err != nil {
				symErr = fmt.Errorf("dlsym %s: %w", name, err)
				return 0
			}
			return addr
		}
		symVDSPvadd = resolve("vDSP_vadd")
		symVDSPvmin = resolve("vDSP_vmin")
		symVDSPvmax = resolve("vDSP_vmax")
		symVDSPsve = resolve("vDSP_sve")
		symF16ToF32 = resolve("vImageConvert_Planar16FtoPlanarF")
		symF32ToF16 = resolve("vImageConvert_PlanarFtoPlanar16F")
	})
	if symErr != nil {
		panic(symErr)
	}
}

// Reducer holds reusable syscall argument slots, vImage_Buffer descriptors,
// and L2-sized float32 tile buffers so every vDSP and tiled float16 reduction
// runs with strictly 0 heap allocations per call. A Reducer is not safe for
// concurrent use by multiple goroutines.
type Reducer struct {
	args   [7]uintptr
	sveOut float32

	f16a  []float32
	f16b  []float32
	srcA  accelerate.VImage_Buffer
	dstFA accelerate.VImage_Buffer
	srcB  accelerate.VImage_Buffer
	dstFB accelerate.VImage_Buffer
}

// NewReducer allocates a reusable zero-allocation reduction workspace.
// If tileElems <= 0, DefaultFloat16TileElems is used.
func NewReducer(tileElems int) *Reducer {
	if tileElems <= 0 {
		tileElems = DefaultFloat16TileElems
	}
	initSymbols()
	return &Reducer{
		f16a: make([]float32, tileElems),
		f16b: make([]float32, tileElems),
	}
}

// ReduceFloat32 performs dst[i] = op(dst[i], src[i]) in-place using Apple
// Accelerate vDSP (vDSP_vadd, vDSP_vmin, vDSP_vmax) with 0 allocs/op.
func (r *Reducer) ReduceFloat32(dst, src []float32, op Op) {
	n := len(dst)
	if n == 0 {
		return
	}
	var fn uintptr
	switch op {
	case OpSum:
		fn = symVDSPvadd
	case OpMin:
		fn = symVDSPvmin
	case OpMax:
		fn = symVDSPvmax
	default:
		return
	}
	dstPtr := uintptr(unsafe.Pointer(&dst[0]))
	srcPtr := uintptr(unsafe.Pointer(&src[0]))
	r.args[0] = dstPtr
	r.args[1] = 1
	r.args[2] = srcPtr
	r.args[3] = 1
	r.args[4] = dstPtr
	r.args[5] = 1
	r.args[6] = uintptr(n)
	purego.SyscallN(fn, r.args[:7]...)
	runtime.KeepAlive(dst)
	runtime.KeepAlive(src)
	runtime.KeepAlive(r)
}

// HorizontalSumFloat32 computes the scalar sum of all elements in src via
// vDSP_sve with 0 allocs/op.
func (r *Reducer) HorizontalSumFloat32(src []float32) float32 {
	n := len(src)
	if n == 0 {
		return 0
	}
	r.args[0] = uintptr(unsafe.Pointer(&src[0]))
	r.args[1] = 1
	r.args[2] = uintptr(unsafe.Pointer(&r.sveOut))
	r.args[3] = uintptr(n)
	purego.SyscallN(symVDSPsve, r.args[:4]...)
	runtime.KeepAlive(src)
	runtime.KeepAlive(r)
	return r.sveOut
}

// ReduceFloat16 performs dst[i] = op(dst[i], src[i]) on IEEE 754 binary16
// slices by tiling fp16->fp32 conversion (vImageConvert_Planar16FtoPlanarF),
// vDSP vector reduction, and fp32->fp16 conversion
// (vImageConvert_PlanarFtoPlanar16F) with 0 allocs/op.
func (r *Reducer) ReduceFloat16(dst, src []uint16, op Op) {
	if len(dst) == 0 {
		return
	}
	tile := len(r.f16a)
	flags := uintptr(accelerate.KvImageNoFlagsValue)
	for off := 0; off < len(dst); off += tile {
		n := min(tile, len(dst)-off)
		fa := r.f16a[:n]
		fb := r.f16b[:n]

		r.srcA = accelerate.VImage_Buffer{
			Data:     unsafe.Pointer(&dst[off]),
			Height:   1,
			Width:    accelerate.VImagePixelCount(n),
			RowBytes: uintptr(n) * 2,
		}
		r.dstFA = accelerate.VImage_Buffer{
			Data:     unsafe.Pointer(&fa[0]),
			Height:   1,
			Width:    accelerate.VImagePixelCount(n),
			RowBytes: uintptr(n) * 4,
		}
		r.args[0] = uintptr(unsafe.Pointer(&r.srcA))
		r.args[1] = uintptr(unsafe.Pointer(&r.dstFA))
		r.args[2] = flags
		purego.SyscallN(symF16ToF32, r.args[:3]...)

		r.srcB = accelerate.VImage_Buffer{
			Data:     unsafe.Pointer(&src[off]),
			Height:   1,
			Width:    accelerate.VImagePixelCount(n),
			RowBytes: uintptr(n) * 2,
		}
		r.dstFB = accelerate.VImage_Buffer{
			Data:     unsafe.Pointer(&fb[0]),
			Height:   1,
			Width:    accelerate.VImagePixelCount(n),
			RowBytes: uintptr(n) * 4,
		}
		r.args[0] = uintptr(unsafe.Pointer(&r.srcB))
		r.args[1] = uintptr(unsafe.Pointer(&r.dstFB))
		r.args[2] = flags
		purego.SyscallN(symF16ToF32, r.args[:3]...)

		r.ReduceFloat32(fa, fb, op)

		r.args[0] = uintptr(unsafe.Pointer(&r.dstFA))
		r.args[1] = uintptr(unsafe.Pointer(&r.srcA))
		r.args[2] = flags
		purego.SyscallN(symF32ToF16, r.args[:3]...)
	}
	runtime.KeepAlive(dst)
	runtime.KeepAlive(src)
	runtime.KeepAlive(r)
}

// BLASAddFloat32 performs dst[i] += src[i] in-place using Apple Accelerate
// BLAS cblas_saxpy(n, 1.0, src, 1, dst, 1). Because cblas_saxpy passes ALPHA
// in an FP register, it uses accelerate.Cblas_saxpy (purego.RegisterFunc).
func BLASAddFloat32(dst, src []float32) {
	if len(dst) == 0 {
		return
	}
	accelerate.Cblas_saxpy(len(dst), 1.0, src, 1, dst, 1)
}

// ScalarReduceFloat32 performs dst[i] = op(dst[i], src[i]) in pure Go using
// the exact NaN and comparison semantics of x/jaccl/reduce.go.
func ScalarReduceFloat32(dst, src []float32, op Op) {
	switch op {
	case OpSum:
		for i := range dst {
			a, b := math.Float32bits(dst[i]), math.Float32bits(src[i])
			if nanBits, ok := float32SumNaN(a, b); ok {
				dst[i] = math.Float32frombits(nanBits)
				continue
			}
			dst[i] = dst[i] + src[i]
		}
	case OpMin:
		for i := range dst {
			if !(dst[i] < src[i]) {
				dst[i] = src[i]
			}
		}
	case OpMax:
		for i := range dst {
			if !(dst[i] > src[i]) {
				dst[i] = src[i]
			}
		}
	}
}

// ScalarReduceFloat16 performs dst[i] = op(dst[i], src[i]) on IEEE 754 binary16
// values stored as uint16, matching x/jaccl/reduce.go semantics.
func ScalarReduceFloat16(dst, src []uint16, op Op) {
	switch op {
	case OpSum:
		for i := range dst {
			a, b := dst[i], src[i]
			if nanBits, ok := halfSumNaN(a, b); ok {
				dst[i] = nanBits
				continue
			}
			dst[i] = float32ToHalf(halfToFloat32(a) + halfToFloat32(b))
		}
	case OpMin:
		for i := range dst {
			a, b := dst[i], src[i]
			if !(halfToFloat32(a) < halfToFloat32(b)) {
				dst[i] = b
			}
		}
	case OpMax:
		for i := range dst {
			a, b := dst[i], src[i]
			if !(halfToFloat32(a) > halfToFloat32(b)) {
				dst[i] = b
			}
		}
	}
}

func float32SumNaN(a, b uint32) (uint32, bool) {
	for _, value := range [2]uint32{a, b} {
		if value&0x7f800000 == 0x7f800000 && value&0x003fffff != 0 {
			return value | 0x00400000, true
		}
	}
	if a&0x7f800000 == 0x7f800000 && a&0x007fffff != 0 {
		return a, true
	}
	if b&0x7f800000 == 0x7f800000 && b&0x007fffff != 0 {
		return b, true
	}
	return 0, false
}

func halfSumNaN(a, b uint16) (uint16, bool) {
	for _, value := range [2]uint16{a, b} {
		if value&0x7c00 == 0x7c00 && value&0x03ff != 0 {
			return value | 0x0200, true
		}
	}
	return 0, false
}

func halfToFloat32(v uint16) float32 {
	sign, exp, frac := uint32(v&0x8000)<<16, uint32(v>>10)&31, uint32(v&0x3ff)
	if exp == 0 {
		if frac == 0 {
			return math.Float32frombits(sign)
		}
		e := int32(-14)
		for frac&0x400 == 0 {
			frac <<= 1
			e--
		}
		frac &= 0x3ff
		return math.Float32frombits(sign | uint32(e+127)<<23 | frac<<13)
	}
	if exp == 31 {
		return math.Float32frombits(sign | 0x7f800000 | frac<<13)
	}
	return math.Float32frombits(sign | (exp+112)<<23 | frac<<13)
}

func float32ToHalf(v float32) uint16 {
	b := math.Float32bits(v)
	sign := uint16(b>>16) & 0x8000
	exponent := int(b>>23) & 0xff
	frac := b & 0x7fffff
	if exponent == 0xff {
		if frac != 0 {
			return sign | 0x7e00
		}
		return sign | 0x7c00
	}
	exponent -= 127
	if exponent > 15 {
		return sign | 0x7c00
	}
	if exponent < -14 {
		if exponent < -24 {
			return sign
		}
		mantissa := frac | 0x800000
		shift := uint(-exponent - 1)
		return sign | uint16((mantissa+(1<<(shift-1))-1+((mantissa>>shift)&1))>>shift)
	}
	frac += 0xfff + ((frac >> 13) & 1)
	if frac&0x800000 != 0 {
		exponent++
		frac = 0
	}
	if exponent > 15 {
		return sign | 0x7c00
	}
	return sign | uint16(exponent+15)<<10 | uint16(frac>>13)
}
