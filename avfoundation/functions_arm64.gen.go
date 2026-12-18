//go:build darwin && arm64

// Code generated from Apple documentation for AVFoundation. DO NOT EDIT.

package avfoundation

import (
	"math"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/internal/appleffi"
)

var _aVMakeRectWithAspectRatioInsideRectSymbol uintptr
var _aVMakeRectWithAspectRatioInsideRectErr error

// TryAVMakeRectWithAspectRatioInsideRect is like [AVMakeRectWithAspectRatioInsideRect] but returns an error
// instead of panicking if AVMakeRectWithAspectRatioInsideRect is unavailable at run time.
func TryAVMakeRectWithAspectRatioInsideRect(aspectRatio corefoundation.CGSize, boundingRect corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _aVMakeRectWithAspectRatioInsideRectSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("AVMakeRectWithAspectRatioInsideRect", "10.7", _aVMakeRectWithAspectRatioInsideRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[2]float64)(unsafe.Pointer(&aspectRatio))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&boundingRect))
	_args[2] = uintptr(math.Float64bits(_hfa1[0]))
	_args[3] = uintptr(math.Float64bits(_hfa1[1]))
	_args[4] = uintptr(math.Float64bits(_hfa1[2]))
	_args[5] = uintptr(math.Float64bits(_hfa1[3]))
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_aVMakeRectWithAspectRatioInsideRectSymbol, 6, &_args, 0x3f)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// AVMakeRectWithAspectRatioInsideRect returns a scaled rectangle that maintains the specified aspect ratio within a bounding rectangle.
//
// It panics if AVMakeRectWithAspectRatioInsideRect is unavailable at run time;
// use [TryAVMakeRectWithAspectRatioInsideRect] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/AVFoundation/AVMakeRect(aspectRatio:insideRect:)
func AVMakeRectWithAspectRatioInsideRect(aspectRatio corefoundation.CGSize, boundingRect corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryAVMakeRectWithAspectRatioInsideRect(aspectRatio, boundingRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_aVMakeRectWithAspectRatioInsideRectSymbol, &_aVMakeRectWithAspectRatioInsideRectErr, frameworkHandle, "AVMakeRectWithAspectRatioInsideRect", "10.7")
}
