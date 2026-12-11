//go:build darwin && amd64

// Code generated from Apple documentation for kernel. DO NOT EDIT.

package kernel

import (
	"math"

	"github.com/tmc/apple/internal/appleffi"
)

var _dremSymbol uintptr
var _dremErr error

// TryDrem is like [Drem] but returns an error
// instead of panicking if drem is unavailable at run time.
func TryDrem(arg0 float64, arg1 float64) (float64, error) {
	if _dremSymbol == 0 {
		return 0.0, symbolCallError("drem", "10.0", _dremErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_args[1] = uintptr(math.Float64bits(arg1))
	_, _rf1 := appleffi.CallFloat(_dremSymbol, 2, &_args, 0x3)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Drem.
//
// It panics if drem is unavailable at run time;
// use [TryDrem] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1557204-drem
func Drem(arg0 float64, arg1 float64) float64 {
	result, callErr := TryDrem(arg0, arg1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _finiteSymbol uintptr
var _finiteErr error

// TryFinite is like [Finite] but returns an error
// instead of panicking if finite is unavailable at run time.
func TryFinite(arg0 float64) (int32, error) {
	if _finiteSymbol == 0 {
		return 0, symbolCallError("finite", "10.0", _finiteErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_finiteSymbol, 1, &_args, 0x1)
	return int32(_r1), nil
}

// Finite.
//
// It panics if finite is unavailable at run time;
// use [TryFinite] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1557318-finite
func Finite(arg0 float64) int32 {
	result, callErr := TryFinite(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _gammaSymbol uintptr
var _gammaErr error

// TryGamma is like [Gamma] but returns an error
// instead of panicking if gamma is unavailable at run time.
func TryGamma(arg0 float64) (float64, error) {
	if _gammaSymbol == 0 {
		return 0.0, symbolCallError("gamma", "10.0", _gammaErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_gammaSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Gamma.
//
// It panics if gamma is unavailable at run time;
// use [TryGamma] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1557256-gamma
func Gamma(arg0 float64) float64 {
	result, callErr := TryGamma(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _rinttolSymbol uintptr
var _rinttolErr error

// TryRinttol is like [Rinttol] but returns an error
// instead of panicking if rinttol is unavailable at run time.
func TryRinttol(arg0 float64) (int, error) {
	if _rinttolSymbol == 0 {
		return 0, symbolCallError("rinttol", "10.0", _rinttolErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_rinttolSymbol, 1, &_args, 0x1)
	return int(_r1), nil
}

// Rinttol.
//
// It panics if rinttol is unavailable at run time;
// use [TryRinttol] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1557213-rinttol
func Rinttol(arg0 float64) int {
	result, callErr := TryRinttol(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _roundtolSymbol uintptr
var _roundtolErr error

// TryRoundtol is like [Roundtol] but returns an error
// instead of panicking if roundtol is unavailable at run time.
func TryRoundtol(arg0 float64) (int, error) {
	if _roundtolSymbol == 0 {
		return 0, symbolCallError("roundtol", "10.0", _roundtolErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_r1, _, _ := appleffi.Call(_roundtolSymbol, 1, &_args, 0x1)
	return int(_r1), nil
}

// Roundtol.
//
// It panics if roundtol is unavailable at run time;
// use [TryRoundtol] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1557345-roundtol
func Roundtol(arg0 float64) int {
	result, callErr := TryRoundtol(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _significandSymbol uintptr
var _significandErr error

// TrySignificand is like [Significand] but returns an error
// instead of panicking if significand is unavailable at run time.
func TrySignificand(arg0 float64) (float64, error) {
	if _significandSymbol == 0 {
		return 0.0, symbolCallError("significand", "10.0", _significandErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(arg0))
	_, _rf1 := appleffi.CallFloat(_significandSymbol, 1, &_args, 0x1)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Significand.
//
// It panics if significand is unavailable at run time;
// use [TrySignificand] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/kernel/1557303-significand
func Significand(arg0 float64) float64 {
	result, callErr := TrySignificand(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_dremSymbol, &_dremErr, frameworkHandle, "drem", "10.0")
	registerSymbol(&_finiteSymbol, &_finiteErr, frameworkHandle, "finite", "10.0")
	registerSymbol(&_gammaSymbol, &_gammaErr, frameworkHandle, "gamma", "10.0")
	registerSymbol(&_rinttolSymbol, &_rinttolErr, frameworkHandle, "rinttol", "10.0")
	registerSymbol(&_roundtolSymbol, &_roundtolErr, frameworkHandle, "roundtol", "10.0")
	registerSymbol(&_significandSymbol, &_significandErr, frameworkHandle, "significand", "10.0")
}
