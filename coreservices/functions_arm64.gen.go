//go:build darwin && arm64

// Code generated from Apple documentation for coreservices. DO NOT EDIT.

package coreservices

import (
	"math"
	"runtime"
	"unsafe"

	"github.com/tmc/apple/internal/appleffi"
)

var _dec2numlSymbol uintptr
var _dec2numlErr error

// TryDec2numl is like [Dec2numl] but returns an error
// instead of panicking if dec2numl is unavailable at run time.
func TryDec2numl(d *Decimal) (float64, error) {
	if _dec2numlSymbol == 0 {
		return 0.0, symbolCallError("dec2numl", "10.0", _dec2numlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if d != nil {
		_pinner.Pin(d)
	}
	_args[0] = uintptr(unsafe.Pointer(d))
	_, _rf1 := appleffi.CallFloat(_dec2numlSymbol, 1, &_args, 0)
	return math.Float64frombits(uint64(_rf1)), nil
}

// Dec2numl.
//
// It panics if dec2numl is unavailable at run time;
// use [TryDec2numl] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/coreservices/1492631-dec2numl
func Dec2numl(d *Decimal) float64 {
	result, callErr := TryDec2numl(d)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _num2declSymbol uintptr
var _num2declErr error

// TryNum2decl is like [Num2decl] but returns an error
// instead of panicking if num2decl is unavailable at run time.
func TryNum2decl(f *Decform, x float64, d *Decimal) error {
	if _num2declSymbol == 0 {
		return symbolCallError("num2decl", "10.0", _num2declErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if f != nil {
		_pinner.Pin(f)
	}
	if d != nil {
		_pinner.Pin(d)
	}
	_args[0] = uintptr(unsafe.Pointer(f))
	_args[1] = uintptr(math.Float64bits(x))
	_args[2] = uintptr(unsafe.Pointer(d))
	appleffi.Call(_num2declSymbol, 3, &_args, 0x2)
	return nil
}

// Num2decl.
//
// It panics if num2decl is unavailable at run time;
// use [TryNum2decl] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/coreservices/1492642-num2decl
func Num2decl(f *Decform, x float64, d *Decimal) {
	if callErr := TryNum2decl(f, x, d); callErr != nil {
		panic(callErr)
	}
}

var _relationlSymbol uintptr
var _relationlErr error

// TryRelationl is like [Relationl] but returns an error
// instead of panicking if relationl is unavailable at run time.
func TryRelationl(x float64, y float64) (Relop, error) {
	if _relationlSymbol == 0 {
		return *new(Relop), symbolCallError("relationl", "10.0", _relationlErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(x))
	_args[1] = uintptr(math.Float64bits(y))
	_r1, _, _ := appleffi.Call(_relationlSymbol, 2, &_args, 0x3)
	return Relop(_r1), nil
}

// Relationl.
//
// It panics if relationl is unavailable at run time;
// use [TryRelationl] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/coreservices/1492627-relationl
func Relationl(x float64, y float64) Relop {
	result, callErr := TryRelationl(x, y)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_dec2numlSymbol, &_dec2numlErr, frameworkHandle, "dec2numl", "10.0")
	registerSymbol(&_num2declSymbol, &_num2declErr, frameworkHandle, "num2decl", "10.0")
	registerSymbol(&_relationlSymbol, &_relationlErr, frameworkHandle, "relationl", "10.0")
}
