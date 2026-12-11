//go:build darwin && arm64

// Code generated from Apple documentation for CoreMedia. DO NOT EDIT.

package coremedia

import (
	"math"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/internal/appleffi"
)

var _cMVideoFormatDescriptionGetCleanApertureSymbol uintptr
var _cMVideoFormatDescriptionGetCleanApertureErr error

// TryCMVideoFormatDescriptionGetCleanAperture is like [CMVideoFormatDescriptionGetCleanAperture] but returns an error
// instead of panicking if CMVideoFormatDescriptionGetCleanAperture is unavailable at run time.
func TryCMVideoFormatDescriptionGetCleanAperture(videoDesc CMVideoFormatDescriptionRef, originIsAtTopLeft bool) (corefoundation.CGRect, error) {
	if _cMVideoFormatDescriptionGetCleanApertureSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CMVideoFormatDescriptionGetCleanAperture", "10.7", _cMVideoFormatDescriptionGetCleanApertureErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(videoDesc)
	_args[1] = ffiBoolToUintptr(originIsAtTopLeft)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cMVideoFormatDescriptionGetCleanApertureSymbol, 2, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// CMVideoFormatDescriptionGetCleanAperture returns a rectangle that defines the portion of the encoded pixel dimensions that represent the image data that’s valid for displaying.
//
// It panics if CMVideoFormatDescriptionGetCleanAperture is unavailable at run time;
// use [TryCMVideoFormatDescriptionGetCleanAperture] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMedia/CMVideoFormatDescriptionGetCleanAperture(_:originIsAtTopLeft:)
func CMVideoFormatDescriptionGetCleanAperture(videoDesc CMVideoFormatDescriptionRef, originIsAtTopLeft bool) corefoundation.CGRect {
	result, callErr := TryCMVideoFormatDescriptionGetCleanAperture(videoDesc, originIsAtTopLeft)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_cMVideoFormatDescriptionGetCleanApertureSymbol, &_cMVideoFormatDescriptionGetCleanApertureErr, frameworkHandle, "CMVideoFormatDescriptionGetCleanAperture", "10.7")
}
