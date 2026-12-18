//go:build darwin && amd64

// Code generated from Apple documentation for QuartzCore. DO NOT EDIT.

package quartzcore

import (
	"math"
	"unsafe"

	"github.com/tmc/apple/internal/appleffi"
)

var _cAFrameRateRangeIsEqualToRangeSymbol uintptr
var _cAFrameRateRangeIsEqualToRangeErr error

// TryCAFrameRateRangeIsEqualToRange is like [CAFrameRateRangeIsEqualToRange] but returns an error
// instead of panicking if CAFrameRateRangeIsEqualToRange is unavailable at run time.
func TryCAFrameRateRangeIsEqualToRange(range_ CAFrameRateRange, other CAFrameRateRange) (bool, error) {
	if _cAFrameRateRangeIsEqualToRangeSymbol == 0 {
		return false, symbolCallError("CAFrameRateRangeIsEqualToRange", "12.0", _cAFrameRateRangeIsEqualToRangeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[3]float32)(unsafe.Pointer(&range_))
	_args[0] = uintptr(uint64(math.Float32bits(_hfa0[0])) | uint64(math.Float32bits(_hfa0[1]))<<32)
	_args[1] = uintptr(math.Float32bits(_hfa0[2]))
	_hfa1 := *(*[3]float32)(unsafe.Pointer(&other))
	_args[2] = uintptr(uint64(math.Float32bits(_hfa1[0])) | uint64(math.Float32bits(_hfa1[1]))<<32)
	_args[3] = uintptr(math.Float32bits(_hfa1[2]))
	_r1, _, _ := appleffi.Call(_cAFrameRateRangeIsEqualToRangeSymbol, 4, &_args, 0xf)
	return byte(_r1) != 0, nil
}

// CAFrameRateRangeIsEqualToRange.
//
// It panics if CAFrameRateRangeIsEqualToRange is unavailable at run time;
// use [TryCAFrameRateRangeIsEqualToRange] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/QuartzCore/CAFrameRateRangeIsEqualToRange
func CAFrameRateRangeIsEqualToRange(range_ CAFrameRateRange, other CAFrameRateRange) bool {
	result, callErr := TryCAFrameRateRangeIsEqualToRange(range_, other)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cAFrameRateRangeMakeSymbol uintptr
var _cAFrameRateRangeMakeErr error

// TryCAFrameRateRangeMake is like [CAFrameRateRangeMake] but returns an error
// instead of panicking if CAFrameRateRangeMake is unavailable at run time.
func TryCAFrameRateRangeMake(minimum float32, maximum float32, preferred float32) (CAFrameRateRange, error) {
	if _cAFrameRateRangeMakeSymbol == 0 {
		return CAFrameRateRange{}, symbolCallError("CAFrameRateRangeMake", "12.0", _cAFrameRateRangeMakeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float32bits(minimum))
	_args[1] = uintptr(math.Float32bits(maximum))
	_args[2] = uintptr(math.Float32bits(preferred))
	_f1, _f2, _, _ := appleffi.CallFloat4Widths(_cAFrameRateRangeMakeSymbol, 3, &_args, 0x7, 0x3f)
	_ret := [3]float32{math.Float32frombits(uint32(uint64(_f1))), math.Float32frombits(uint32(uint64(_f1) >> 32)), math.Float32frombits(uint32(uint64(_f2)))}
	return *(*CAFrameRateRange)(unsafe.Pointer(&_ret)), nil
}

// CAFrameRateRangeMake.
//
// It panics if CAFrameRateRangeMake is unavailable at run time;
// use [TryCAFrameRateRangeMake] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/QuartzCore/CAFrameRateRangeMake
func CAFrameRateRangeMake(minimum float32, maximum float32, preferred float32) CAFrameRateRange {
	result, callErr := TryCAFrameRateRangeMake(minimum, maximum, preferred)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_cAFrameRateRangeIsEqualToRangeSymbol, &_cAFrameRateRangeIsEqualToRangeErr, frameworkHandle, "CAFrameRateRangeIsEqualToRange", "12.0")
	registerSymbol(&_cAFrameRateRangeMakeSymbol, &_cAFrameRateRangeMakeErr, frameworkHandle, "CAFrameRateRangeMake", "12.0")
}
