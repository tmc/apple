//go:build darwin && arm64

// Code generated from Apple documentation for CoreText. DO NOT EDIT.

package coretext

import (
	"math"
	"runtime"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/internal/appleffi"
)

var _cTFontGetBoundingBoxSymbol uintptr
var _cTFontGetBoundingBoxErr error

// TryCTFontGetBoundingBox is like [CTFontGetBoundingBox] but returns an error
// instead of panicking if CTFontGetBoundingBox is unavailable at run time.
func TryCTFontGetBoundingBox(font CTFontRef) (corefoundation.CGRect, error) {
	if _cTFontGetBoundingBoxSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CTFontGetBoundingBox", "10.5", _cTFontGetBoundingBoxErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(font)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cTFontGetBoundingBoxSymbol, 1, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// CTFontGetBoundingBox returns the scaled bounding box of the given font.
//
// It panics if CTFontGetBoundingBox is unavailable at run time;
// use [TryCTFontGetBoundingBox] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetBoundingBox(_:)
func CTFontGetBoundingBox(font CTFontRef) corefoundation.CGRect {
	result, callErr := TryCTFontGetBoundingBox(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetBoundingRectsForGlyphsSymbol uintptr
var _cTFontGetBoundingRectsForGlyphsErr error

// TryCTFontGetBoundingRectsForGlyphs is like [CTFontGetBoundingRectsForGlyphs] but returns an error
// instead of panicking if CTFontGetBoundingRectsForGlyphs is unavailable at run time.
func TryCTFontGetBoundingRectsForGlyphs(font CTFontRef, orientation CTFontOrientation, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int) (corefoundation.CGRect, error) {
	if _cTFontGetBoundingRectsForGlyphsSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CTFontGetBoundingRectsForGlyphs", "10.5", _cTFontGetBoundingRectsForGlyphsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if glyphs != nil {
		_pinner.Pin(glyphs)
	}
	if boundingRects != nil {
		_pinner.Pin(boundingRects)
	}
	_args[0] = uintptr(font)
	_args[1] = uintptr(orientation)
	_args[2] = uintptr(glyphs)
	_args[3] = uintptr(unsafe.Pointer(boundingRects))
	_args[4] = uintptr(count)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cTFontGetBoundingRectsForGlyphsSymbol, 5, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// CTFontGetBoundingRectsForGlyphs calculates the bounding rects for an array of glyphs and returns the overall bounding rectangle for the glyph run.
//
// It panics if CTFontGetBoundingRectsForGlyphs is unavailable at run time;
// use [TryCTFontGetBoundingRectsForGlyphs] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetBoundingRectsForGlyphs(_:_:_:_:_:)
func CTFontGetBoundingRectsForGlyphs(font CTFontRef, orientation CTFontOrientation, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int) corefoundation.CGRect {
	result, callErr := TryCTFontGetBoundingRectsForGlyphs(font, orientation, glyphs, boundingRects, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetOpticalBoundsForGlyphsSymbol uintptr
var _cTFontGetOpticalBoundsForGlyphsErr error

// TryCTFontGetOpticalBoundsForGlyphs is like [CTFontGetOpticalBoundsForGlyphs] but returns an error
// instead of panicking if CTFontGetOpticalBoundsForGlyphs is unavailable at run time.
func TryCTFontGetOpticalBoundsForGlyphs(font CTFontRef, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int, options uint) (corefoundation.CGRect, error) {
	if _cTFontGetOpticalBoundsForGlyphsSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CTFontGetOpticalBoundsForGlyphs", "10.8", _cTFontGetOpticalBoundsForGlyphsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if glyphs != nil {
		_pinner.Pin(glyphs)
	}
	if boundingRects != nil {
		_pinner.Pin(boundingRects)
	}
	_args[0] = uintptr(font)
	_args[1] = uintptr(glyphs)
	_args[2] = uintptr(unsafe.Pointer(boundingRects))
	_args[3] = uintptr(count)
	_args[4] = uintptr(options)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cTFontGetOpticalBoundsForGlyphsSymbol, 5, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// CTFontGetOpticalBoundsForGlyphs calculates the optical bounds for an array of glyphs and returns the overall optical bounds for the run.
//
// It panics if CTFontGetOpticalBoundsForGlyphs is unavailable at run time;
// use [TryCTFontGetOpticalBoundsForGlyphs] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetOpticalBoundsForGlyphs(_:_:_:_:_:)
func CTFontGetOpticalBoundsForGlyphs(font CTFontRef, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int, options uint) corefoundation.CGRect {
	result, callErr := TryCTFontGetOpticalBoundsForGlyphs(font, glyphs, boundingRects, count, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTFontGetTypographicBoundsForAdaptiveImageProviderSymbol uintptr
var _cTFontGetTypographicBoundsForAdaptiveImageProviderErr error

// TryCTFontGetTypographicBoundsForAdaptiveImageProvider is like [CTFontGetTypographicBoundsForAdaptiveImageProvider] but returns an error
// instead of panicking if CTFontGetTypographicBoundsForAdaptiveImageProvider is unavailable at run time.
func TryCTFontGetTypographicBoundsForAdaptiveImageProvider(font CTFontRef, provider CTAdaptiveImageProvidingObject) (corefoundation.CGRect, error) {
	if _cTFontGetTypographicBoundsForAdaptiveImageProviderSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CTFontGetTypographicBoundsForAdaptiveImageProvider", "15.0", _cTFontGetTypographicBoundsForAdaptiveImageProviderErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(font)
	_args[1] = uintptr(provider.GetID())
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cTFontGetTypographicBoundsForAdaptiveImageProviderSymbol, 2, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// CTFontGetTypographicBoundsForAdaptiveImageProvider.
//
// It panics if CTFontGetTypographicBoundsForAdaptiveImageProvider is unavailable at run time;
// use [TryCTFontGetTypographicBoundsForAdaptiveImageProvider] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreText/CTFontGetTypographicBoundsForAdaptiveImageProvider(_:_:)
func CTFontGetTypographicBoundsForAdaptiveImageProvider(font CTFontRef, provider CTAdaptiveImageProvidingObject) corefoundation.CGRect {
	result, callErr := TryCTFontGetTypographicBoundsForAdaptiveImageProvider(font, provider)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineGetBoundsWithOptionsSymbol uintptr
var _cTLineGetBoundsWithOptionsErr error

// TryCTLineGetBoundsWithOptions is like [CTLineGetBoundsWithOptions] but returns an error
// instead of panicking if CTLineGetBoundsWithOptions is unavailable at run time.
func TryCTLineGetBoundsWithOptions(line CTLineRef, options CTLineBoundsOptions) (corefoundation.CGRect, error) {
	if _cTLineGetBoundsWithOptionsSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CTLineGetBoundsWithOptions", "10.8", _cTLineGetBoundsWithOptionsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(line)
	_args[1] = uintptr(options)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cTLineGetBoundsWithOptionsSymbol, 2, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// CTLineGetBoundsWithOptions calculates the bounds for a line.
//
// It panics if CTLineGetBoundsWithOptions is unavailable at run time;
// use [TryCTLineGetBoundsWithOptions] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetBoundsWithOptions(_:_:)
func CTLineGetBoundsWithOptions(line CTLineRef, options CTLineBoundsOptions) corefoundation.CGRect {
	result, callErr := TryCTLineGetBoundsWithOptions(line, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cTLineGetImageBoundsSymbol uintptr
var _cTLineGetImageBoundsErr error

// TryCTLineGetImageBounds is like [CTLineGetImageBounds] but returns an error
// instead of panicking if CTLineGetImageBounds is unavailable at run time.
func TryCTLineGetImageBounds(line CTLineRef, context coregraphics.CGContextRef) (corefoundation.CGRect, error) {
	if _cTLineGetImageBoundsSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CTLineGetImageBounds", "10.5", _cTLineGetImageBoundsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(line)
	_args[1] = uintptr(context)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cTLineGetImageBoundsSymbol, 2, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
}

// CTLineGetImageBounds calculates the image bounds for a line.
//
// It panics if CTLineGetImageBounds is unavailable at run time;
// use [TryCTLineGetImageBounds] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreText/CTLineGetImageBounds(_:_:)
func CTLineGetImageBounds(line CTLineRef, context coregraphics.CGContextRef) corefoundation.CGRect {
	result, callErr := TryCTLineGetImageBounds(line, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_cTFontGetBoundingBoxSymbol, &_cTFontGetBoundingBoxErr, frameworkHandle, "CTFontGetBoundingBox", "10.5")
	registerSymbol(&_cTFontGetBoundingRectsForGlyphsSymbol, &_cTFontGetBoundingRectsForGlyphsErr, frameworkHandle, "CTFontGetBoundingRectsForGlyphs", "10.5")
	registerSymbol(&_cTFontGetOpticalBoundsForGlyphsSymbol, &_cTFontGetOpticalBoundsForGlyphsErr, frameworkHandle, "CTFontGetOpticalBoundsForGlyphs", "10.8")
	registerSymbol(&_cTFontGetTypographicBoundsForAdaptiveImageProviderSymbol, &_cTFontGetTypographicBoundsForAdaptiveImageProviderErr, frameworkHandle, "CTFontGetTypographicBoundsForAdaptiveImageProvider", "15.0")
	registerSymbol(&_cTLineGetBoundsWithOptionsSymbol, &_cTLineGetBoundsWithOptionsErr, frameworkHandle, "CTLineGetBoundsWithOptions", "10.8")
	registerSymbol(&_cTLineGetImageBoundsSymbol, &_cTLineGetImageBoundsErr, frameworkHandle, "CTLineGetImageBounds", "10.5")
}
