//go:build darwin && arm64

// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"math"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/internal/appleffi"
)

var _vNImagePointForNormalizedPointUsingRegionOfInterestSymbol uintptr
var _vNImagePointForNormalizedPointUsingRegionOfInterestErr error

// TryVNImagePointForNormalizedPointUsingRegionOfInterest is like [VNImagePointForNormalizedPointUsingRegionOfInterest] but returns an error
// instead of panicking if VNImagePointForNormalizedPointUsingRegionOfInterest is unavailable at run time.
func TryVNImagePointForNormalizedPointUsingRegionOfInterest(normalizedPoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) (corefoundation.CGPoint, error) {
	if _vNImagePointForNormalizedPointUsingRegionOfInterestSymbol == 0 {
		return corefoundation.CGPoint{}, symbolCallError("VNImagePointForNormalizedPointUsingRegionOfInterest", "12.0", _vNImagePointForNormalizedPointUsingRegionOfInterestErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[2]float64)(unsafe.Pointer(&normalizedPoint))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = imageWidth
	_args[3] = imageHeight
	_hfa3 := *(*[4]float64)(unsafe.Pointer(&roi))
	_args[4] = uintptr(math.Float64bits(_hfa3[0]))
	_args[5] = uintptr(math.Float64bits(_hfa3[1]))
	_args[6] = uintptr(math.Float64bits(_hfa3[2]))
	_args[7] = uintptr(math.Float64bits(_hfa3[3]))
	_f1, _f2, _, _ := appleffi.CallFloat4(_vNImagePointForNormalizedPointUsingRegionOfInterestSymbol, 8, &_args, 0xf3)
	_ret := [2]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2))}
	return *(*corefoundation.CGPoint)(unsafe.Pointer(&_ret)), nil
}

// VNImagePointForNormalizedPointUsingRegionOfInterest projects a point from a region of interest within the normalized coordinates into image coordinates.
//
// It panics if VNImagePointForNormalizedPointUsingRegionOfInterest is unavailable at run time;
// use [TryVNImagePointForNormalizedPointUsingRegionOfInterest] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Vision/VNImagePointForNormalizedPointUsingRegionOfInterest(_:_:_:_:)
func VNImagePointForNormalizedPointUsingRegionOfInterest(normalizedPoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) corefoundation.CGPoint {
	result, callErr := TryVNImagePointForNormalizedPointUsingRegionOfInterest(normalizedPoint, imageWidth, imageHeight, roi)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNImageRectForNormalizedRectSymbol uintptr
var _vNImageRectForNormalizedRectErr error

// TryVNImageRectForNormalizedRect is like [VNImageRectForNormalizedRect] but returns an error
// instead of panicking if VNImageRectForNormalizedRect is unavailable at run time.
func TryVNImageRectForNormalizedRect(normalizedRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr) (corefoundation.CGRect, error) {
	if _vNImageRectForNormalizedRectSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("VNImageRectForNormalizedRect", "10.13", _vNImageRectForNormalizedRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&normalizedRect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = imageWidth
	_args[5] = imageHeight
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_vNImageRectForNormalizedRectSymbol, 6, &_args, 0xf)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// VNImageRectForNormalizedRect projects a rectangle from normalized coordinates into image coordinates.
//
// It panics if VNImageRectForNormalizedRect is unavailable at run time;
// use [TryVNImageRectForNormalizedRect] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRectForNormalizedRect(_:_:_:)
func VNImageRectForNormalizedRect(normalizedRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr) corefoundation.CGRect {
	result, callErr := TryVNImageRectForNormalizedRect(normalizedRect, imageWidth, imageHeight)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNImageRectForNormalizedRectUsingRegionOfInterestSymbol uintptr
var _vNImageRectForNormalizedRectUsingRegionOfInterestErr error

// TryVNImageRectForNormalizedRectUsingRegionOfInterest is like [VNImageRectForNormalizedRectUsingRegionOfInterest] but returns an error
// instead of panicking if VNImageRectForNormalizedRectUsingRegionOfInterest is unavailable at run time.
func TryVNImageRectForNormalizedRectUsingRegionOfInterest(normalizedRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _vNImageRectForNormalizedRectUsingRegionOfInterestSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("VNImageRectForNormalizedRectUsingRegionOfInterest", "12.0", _vNImageRectForNormalizedRectUsingRegionOfInterestErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&normalizedRect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = imageWidth
	_args[5] = imageHeight
	_hfa3 := *(*[4]float64)(unsafe.Pointer(&roi))
	_args[6] = uintptr(math.Float64bits(_hfa3[0]))
	_args[7] = uintptr(math.Float64bits(_hfa3[1]))
	_args[8] = uintptr(math.Float64bits(_hfa3[2]))
	_args[9] = uintptr(math.Float64bits(_hfa3[3]))
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_vNImageRectForNormalizedRectUsingRegionOfInterestSymbol, 10, &_args, 0x3cf)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// VNImageRectForNormalizedRectUsingRegionOfInterest projects a rectangle from a region of interest within the normalized coordinates into image coordinates.
//
// It panics if VNImageRectForNormalizedRectUsingRegionOfInterest is unavailable at run time;
// use [TryVNImageRectForNormalizedRectUsingRegionOfInterest] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Vision/VNImageRectForNormalizedRectUsingRegionOfInterest(_:_:_:_:)
func VNImageRectForNormalizedRectUsingRegionOfInterest(normalizedRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryVNImageRectForNormalizedRectUsingRegionOfInterest(normalizedRect, imageWidth, imageHeight, roi)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNNormalizedPointForImagePointUsingRegionOfInterestSymbol uintptr
var _vNNormalizedPointForImagePointUsingRegionOfInterestErr error

// TryVNNormalizedPointForImagePointUsingRegionOfInterest is like [VNNormalizedPointForImagePointUsingRegionOfInterest] but returns an error
// instead of panicking if VNNormalizedPointForImagePointUsingRegionOfInterest is unavailable at run time.
func TryVNNormalizedPointForImagePointUsingRegionOfInterest(imagePoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) (corefoundation.CGPoint, error) {
	if _vNNormalizedPointForImagePointUsingRegionOfInterestSymbol == 0 {
		return corefoundation.CGPoint{}, symbolCallError("VNNormalizedPointForImagePointUsingRegionOfInterest", "12.0", _vNNormalizedPointForImagePointUsingRegionOfInterestErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[2]float64)(unsafe.Pointer(&imagePoint))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = imageWidth
	_args[3] = imageHeight
	_hfa3 := *(*[4]float64)(unsafe.Pointer(&roi))
	_args[4] = uintptr(math.Float64bits(_hfa3[0]))
	_args[5] = uintptr(math.Float64bits(_hfa3[1]))
	_args[6] = uintptr(math.Float64bits(_hfa3[2]))
	_args[7] = uintptr(math.Float64bits(_hfa3[3]))
	_f1, _f2, _, _ := appleffi.CallFloat4(_vNNormalizedPointForImagePointUsingRegionOfInterestSymbol, 8, &_args, 0xf3)
	_ret := [2]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2))}
	return *(*corefoundation.CGPoint)(unsafe.Pointer(&_ret)), nil
}

// VNNormalizedPointForImagePointUsingRegionOfInterest projects a point from a region of interest within the image coordinates into normalized coordinates.
//
// It panics if VNNormalizedPointForImagePointUsingRegionOfInterest is unavailable at run time;
// use [TryVNNormalizedPointForImagePointUsingRegionOfInterest] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Vision/VNNormalizedPointForImagePointUsingRegionOfInterest(_:_:_:_:)
func VNNormalizedPointForImagePointUsingRegionOfInterest(imagePoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) corefoundation.CGPoint {
	result, callErr := TryVNNormalizedPointForImagePointUsingRegionOfInterest(imagePoint, imageWidth, imageHeight, roi)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNNormalizedRectForImageRectSymbol uintptr
var _vNNormalizedRectForImageRectErr error

// TryVNNormalizedRectForImageRect is like [VNNormalizedRectForImageRect] but returns an error
// instead of panicking if VNNormalizedRectForImageRect is unavailable at run time.
func TryVNNormalizedRectForImageRect(imageRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr) (corefoundation.CGRect, error) {
	if _vNNormalizedRectForImageRectSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("VNNormalizedRectForImageRect", "10.13", _vNNormalizedRectForImageRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&imageRect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = imageWidth
	_args[5] = imageHeight
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_vNNormalizedRectForImageRectSymbol, 6, &_args, 0xf)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// VNNormalizedRectForImageRect projects a rectangle from image coordinates into normalized coordinates.
//
// It panics if VNNormalizedRectForImageRect is unavailable at run time;
// use [TryVNNormalizedRectForImageRect] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/Vision/VNNormalizedRectForImageRect(_:_:_:)
func VNNormalizedRectForImageRect(imageRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr) corefoundation.CGRect {
	result, callErr := TryVNNormalizedRectForImageRect(imageRect, imageWidth, imageHeight)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNNormalizedRectForImageRectUsingRegionOfInterestSymbol uintptr
var _vNNormalizedRectForImageRectUsingRegionOfInterestErr error

// TryVNNormalizedRectForImageRectUsingRegionOfInterest is like [VNNormalizedRectForImageRectUsingRegionOfInterest] but returns an error
// instead of panicking if VNNormalizedRectForImageRectUsingRegionOfInterest is unavailable at run time.
func TryVNNormalizedRectForImageRectUsingRegionOfInterest(imageRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _vNNormalizedRectForImageRectUsingRegionOfInterestSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("VNNormalizedRectForImageRectUsingRegionOfInterest", "12.0", _vNNormalizedRectForImageRectUsingRegionOfInterestErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&imageRect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = imageWidth
	_args[5] = imageHeight
	_hfa3 := *(*[4]float64)(unsafe.Pointer(&roi))
	_args[6] = uintptr(math.Float64bits(_hfa3[0]))
	_args[7] = uintptr(math.Float64bits(_hfa3[1]))
	_args[8] = uintptr(math.Float64bits(_hfa3[2]))
	_args[9] = uintptr(math.Float64bits(_hfa3[3]))
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_vNNormalizedRectForImageRectUsingRegionOfInterestSymbol, 10, &_args, 0x3cf)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// VNNormalizedRectForImageRectUsingRegionOfInterest projects a rectangle from a region of interest within the image coordinates space into normalized coordinates.
//
// It panics if VNNormalizedRectForImageRectUsingRegionOfInterest is unavailable at run time;
// use [TryVNNormalizedRectForImageRectUsingRegionOfInterest] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Vision/VNNormalizedRectForImageRectUsingRegionOfInterest(_:_:_:_:)
func VNNormalizedRectForImageRectUsingRegionOfInterest(imageRect corefoundation.CGRect, imageWidth uintptr, imageHeight uintptr, roi corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryVNNormalizedRectForImageRectUsingRegionOfInterest(imageRect, imageWidth, imageHeight, roi)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNNormalizedRectIsIdentityRectSymbol uintptr
var _vNNormalizedRectIsIdentityRectErr error

// TryVNNormalizedRectIsIdentityRect is like [VNNormalizedRectIsIdentityRect] but returns an error
// instead of panicking if VNNormalizedRectIsIdentityRect is unavailable at run time.
func TryVNNormalizedRectIsIdentityRect(normalizedRect corefoundation.CGRect) (bool, error) {
	if _vNNormalizedRectIsIdentityRectSymbol == 0 {
		return false, symbolCallError("VNNormalizedRectIsIdentityRect", "10.13", _vNNormalizedRectIsIdentityRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&normalizedRect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_r1, _, _ := appleffi.Call(_vNNormalizedRectIsIdentityRectSymbol, 4, &_args, 0xf)
	return byte(_r1) != 0, nil
}

// VNNormalizedRectIsIdentityRect returns a Boolean value that indicates whether the rectangle has an origin of zero and unit length and width.
//
// It panics if VNNormalizedRectIsIdentityRect is unavailable at run time;
// use [TryVNNormalizedRectIsIdentityRect] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/Vision/VNNormalizedRectIsIdentityRect(_:)
func VNNormalizedRectIsIdentityRect(normalizedRect corefoundation.CGRect) bool {
	result, callErr := TryVNNormalizedRectIsIdentityRect(normalizedRect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_vNImagePointForNormalizedPointUsingRegionOfInterestSymbol, &_vNImagePointForNormalizedPointUsingRegionOfInterestErr, frameworkHandle, "VNImagePointForNormalizedPointUsingRegionOfInterest", "12.0")
	registerSymbol(&_vNImageRectForNormalizedRectSymbol, &_vNImageRectForNormalizedRectErr, frameworkHandle, "VNImageRectForNormalizedRect", "10.13")
	registerSymbol(&_vNImageRectForNormalizedRectUsingRegionOfInterestSymbol, &_vNImageRectForNormalizedRectUsingRegionOfInterestErr, frameworkHandle, "VNImageRectForNormalizedRectUsingRegionOfInterest", "12.0")
	registerSymbol(&_vNNormalizedPointForImagePointUsingRegionOfInterestSymbol, &_vNNormalizedPointForImagePointUsingRegionOfInterestErr, frameworkHandle, "VNNormalizedPointForImagePointUsingRegionOfInterest", "12.0")
	registerSymbol(&_vNNormalizedRectForImageRectSymbol, &_vNNormalizedRectForImageRectErr, frameworkHandle, "VNNormalizedRectForImageRect", "10.13")
	registerSymbol(&_vNNormalizedRectForImageRectUsingRegionOfInterestSymbol, &_vNNormalizedRectForImageRectUsingRegionOfInterestErr, frameworkHandle, "VNNormalizedRectForImageRectUsingRegionOfInterest", "12.0")
	registerSymbol(&_vNNormalizedRectIsIdentityRectSymbol, &_vNNormalizedRectIsIdentityRectErr, frameworkHandle, "VNNormalizedRectIsIdentityRect", "10.13")
}
