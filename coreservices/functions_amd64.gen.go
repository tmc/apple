//go:build darwin && amd64

// Code generated from Apple documentation for coreservices. DO NOT EDIT.

package coreservices

var _dec2numl func(d *Decimal) float64
var _dec2numlErr error

// TryDec2numl is like [Dec2numl] but returns an error
// instead of panicking if dec2numl is unavailable at run time.
func TryDec2numl(d *Decimal) (float64, error) {
	if _dec2numl == nil {
		return 0.0, symbolCallError("dec2numl", "10.0", _dec2numlErr)
	}
	return _dec2numl(d), nil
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

var _num2decl func(f *Decform, x float64, d *Decimal)
var _num2declErr error

// TryNum2decl is like [Num2decl] but returns an error
// instead of panicking if num2decl is unavailable at run time.
func TryNum2decl(f *Decform, x float64, d *Decimal) error {
	if _num2decl == nil {
		return symbolCallError("num2decl", "10.0", _num2declErr)
	}
	_num2decl(f, x, d)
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

var _relationl func(x float64, y float64) Relop
var _relationlErr error

// TryRelationl is like [Relationl] but returns an error
// instead of panicking if relationl is unavailable at run time.
func TryRelationl(x float64, y float64) (Relop, error) {
	if _relationl == nil {
		return *new(Relop), symbolCallError("relationl", "10.0", _relationlErr)
	}
	return _relationl(x, y), nil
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
	registerFunc(&_dec2numl, &_dec2numlErr, frameworkHandle, "dec2numl", "10.0")
	registerFunc(&_num2decl, &_num2declErr, frameworkHandle, "num2decl", "10.0")
	registerFunc(&_relationl, &_relationlErr, frameworkHandle, "relationl", "10.0")
}
