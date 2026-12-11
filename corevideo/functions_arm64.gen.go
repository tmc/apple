//go:build darwin && arm64

// Code generated from Apple documentation for CoreVideo. DO NOT EDIT.

package corevideo

import (
	"math"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/internal/appleffi"
)

var _cVImageBufferGetCleanRectSymbol uintptr
var _cVImageBufferGetCleanRectErr error

// TryCVImageBufferGetCleanRect is like [CVImageBufferGetCleanRect] but returns an error
// instead of panicking if CVImageBufferGetCleanRect is unavailable at run time.
func TryCVImageBufferGetCleanRect(imageBuffer CVImageBufferRef) (corefoundation.CGRect, error) {
	if _cVImageBufferGetCleanRectSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CVImageBufferGetCleanRect", "10.4", _cVImageBufferGetCleanRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(imageBuffer)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cVImageBufferGetCleanRectSymbol, 1, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// CVImageBufferGetCleanRect returns the source rectangle of a Core Video image buffer that represents the clean aperture of the buffer in encoded pixels.
//
// It panics if CVImageBufferGetCleanRect is unavailable at run time;
// use [TryCVImageBufferGetCleanRect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreVideo/CVImageBufferGetCleanRect(_:)
func CVImageBufferGetCleanRect(imageBuffer CVImageBufferRef) corefoundation.CGRect {
	result, callErr := TryCVImageBufferGetCleanRect(imageBuffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_cVImageBufferGetCleanRectSymbol, &_cVImageBufferGetCleanRectErr, frameworkHandle, "CVImageBufferGetCleanRect", "10.4")
}
