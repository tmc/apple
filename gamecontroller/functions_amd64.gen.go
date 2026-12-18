//go:build darwin && amd64

// Code generated from Apple documentation for GameController. DO NOT EDIT.

package gamecontroller

import (
	"math"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/appleffi"
)

var _nSStringFromGCPoint2Symbol uintptr
var _nSStringFromGCPoint2Err error

// TryNSStringFromGCPoint2 is like [NSStringFromGCPoint2] but returns an error
// instead of panicking if NSStringFromGCPoint2 is unavailable at run time.
func TryNSStringFromGCPoint2(point GCPoint2) (*foundation.NSString, error) {
	if _nSStringFromGCPoint2Symbol == 0 {
		return nil, symbolCallError("NSStringFromGCPoint2", "14.3", _nSStringFromGCPoint2Err)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[2]float32)(unsafe.Pointer(&point))
	_args[0] = uintptr(uint64(math.Float32bits(_hfa0[0])) | uint64(math.Float32bits(_hfa0[1]))<<32)
	_r1, _, _ := appleffi.Call(_nSStringFromGCPoint2Symbol, 1, &_args, 0x1)
	return *(*(*foundation.NSString))(unsafe.Pointer(&_r1)), nil
}

// NSStringFromGCPoint2 returns a string representation of a point.
//
// It panics if NSStringFromGCPoint2 is unavailable at run time;
// use [TryNSStringFromGCPoint2] to get an error instead.
//
// Introduced in macOS 14.3.
//
// See: https://developer.apple.com/documentation/GameController/NSStringFromGCPoint2(_:)
func NSStringFromGCPoint2(point GCPoint2) *foundation.NSString {
	result, callErr := TryNSStringFromGCPoint2(point)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_nSStringFromGCPoint2Symbol, &_nSStringFromGCPoint2Err, frameworkHandle, "NSStringFromGCPoint2", "14.3")
}
