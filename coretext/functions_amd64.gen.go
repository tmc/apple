//go:build darwin && amd64

// Code generated from Apple documentation for CoreText. DO NOT EDIT.

package coretext

import (
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
)

var _cTFontGetBoundingBox func(font CTFontRef) corefoundation.CGRect
var _cTFontGetBoundingBoxErr error

// TryCTFontGetBoundingBox is like [CTFontGetBoundingBox] but returns an error
// instead of panicking if CTFontGetBoundingBox is unavailable at run time.
func TryCTFontGetBoundingBox(font CTFontRef) (corefoundation.CGRect, error) {
	if _cTFontGetBoundingBox == nil {
		return corefoundation.CGRect{}, symbolCallError("CTFontGetBoundingBox", "10.5", _cTFontGetBoundingBoxErr)
	}
	return _cTFontGetBoundingBox(font), nil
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

var _cTFontGetBoundingRectsForGlyphs func(font CTFontRef, orientation CTFontOrientation, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int) corefoundation.CGRect
var _cTFontGetBoundingRectsForGlyphsErr error

// TryCTFontGetBoundingRectsForGlyphs is like [CTFontGetBoundingRectsForGlyphs] but returns an error
// instead of panicking if CTFontGetBoundingRectsForGlyphs is unavailable at run time.
func TryCTFontGetBoundingRectsForGlyphs(font CTFontRef, orientation CTFontOrientation, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int) (corefoundation.CGRect, error) {
	if _cTFontGetBoundingRectsForGlyphs == nil {
		return corefoundation.CGRect{}, symbolCallError("CTFontGetBoundingRectsForGlyphs", "10.5", _cTFontGetBoundingRectsForGlyphsErr)
	}
	return _cTFontGetBoundingRectsForGlyphs(font, orientation, glyphs, boundingRects, count), nil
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

var _cTFontGetOpticalBoundsForGlyphs func(font CTFontRef, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int, options uint) corefoundation.CGRect
var _cTFontGetOpticalBoundsForGlyphsErr error

// TryCTFontGetOpticalBoundsForGlyphs is like [CTFontGetOpticalBoundsForGlyphs] but returns an error
// instead of panicking if CTFontGetOpticalBoundsForGlyphs is unavailable at run time.
func TryCTFontGetOpticalBoundsForGlyphs(font CTFontRef, glyphs unsafe.Pointer, boundingRects *corefoundation.CGRect, count int, options uint) (corefoundation.CGRect, error) {
	if _cTFontGetOpticalBoundsForGlyphs == nil {
		return corefoundation.CGRect{}, symbolCallError("CTFontGetOpticalBoundsForGlyphs", "10.8", _cTFontGetOpticalBoundsForGlyphsErr)
	}
	return _cTFontGetOpticalBoundsForGlyphs(font, glyphs, boundingRects, count, options), nil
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

var _cTFontGetTypographicBoundsForAdaptiveImageProvider func(font CTFontRef, provider CTAdaptiveImageProvidingObject) corefoundation.CGRect
var _cTFontGetTypographicBoundsForAdaptiveImageProviderErr error

// TryCTFontGetTypographicBoundsForAdaptiveImageProvider is like [CTFontGetTypographicBoundsForAdaptiveImageProvider] but returns an error
// instead of panicking if CTFontGetTypographicBoundsForAdaptiveImageProvider is unavailable at run time.
func TryCTFontGetTypographicBoundsForAdaptiveImageProvider(font CTFontRef, provider CTAdaptiveImageProvidingObject) (corefoundation.CGRect, error) {
	if _cTFontGetTypographicBoundsForAdaptiveImageProvider == nil {
		return corefoundation.CGRect{}, symbolCallError("CTFontGetTypographicBoundsForAdaptiveImageProvider", "15.0", _cTFontGetTypographicBoundsForAdaptiveImageProviderErr)
	}
	return _cTFontGetTypographicBoundsForAdaptiveImageProvider(font, provider), nil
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

var _cTLineGetBoundsWithOptions func(line CTLineRef, options CTLineBoundsOptions) corefoundation.CGRect
var _cTLineGetBoundsWithOptionsErr error

// TryCTLineGetBoundsWithOptions is like [CTLineGetBoundsWithOptions] but returns an error
// instead of panicking if CTLineGetBoundsWithOptions is unavailable at run time.
func TryCTLineGetBoundsWithOptions(line CTLineRef, options CTLineBoundsOptions) (corefoundation.CGRect, error) {
	if _cTLineGetBoundsWithOptions == nil {
		return corefoundation.CGRect{}, symbolCallError("CTLineGetBoundsWithOptions", "10.8", _cTLineGetBoundsWithOptionsErr)
	}
	return _cTLineGetBoundsWithOptions(line, options), nil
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

var _cTLineGetImageBounds func(line CTLineRef, context coregraphics.CGContextRef) corefoundation.CGRect
var _cTLineGetImageBoundsErr error

// TryCTLineGetImageBounds is like [CTLineGetImageBounds] but returns an error
// instead of panicking if CTLineGetImageBounds is unavailable at run time.
func TryCTLineGetImageBounds(line CTLineRef, context coregraphics.CGContextRef) (corefoundation.CGRect, error) {
	if _cTLineGetImageBounds == nil {
		return corefoundation.CGRect{}, symbolCallError("CTLineGetImageBounds", "10.5", _cTLineGetImageBoundsErr)
	}
	return _cTLineGetImageBounds(line, context), nil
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
	registerFunc(&_cTFontGetBoundingBox, &_cTFontGetBoundingBoxErr, frameworkHandle, "CTFontGetBoundingBox", "10.5")
	registerFunc(&_cTFontGetBoundingRectsForGlyphs, &_cTFontGetBoundingRectsForGlyphsErr, frameworkHandle, "CTFontGetBoundingRectsForGlyphs", "10.5")
	registerFunc(&_cTFontGetOpticalBoundsForGlyphs, &_cTFontGetOpticalBoundsForGlyphsErr, frameworkHandle, "CTFontGetOpticalBoundsForGlyphs", "10.8")
	registerFunc(&_cTFontGetTypographicBoundsForAdaptiveImageProvider, &_cTFontGetTypographicBoundsForAdaptiveImageProviderErr, frameworkHandle, "CTFontGetTypographicBoundsForAdaptiveImageProvider", "15.0")
	registerFunc(&_cTLineGetBoundsWithOptions, &_cTLineGetBoundsWithOptionsErr, frameworkHandle, "CTLineGetBoundsWithOptions", "10.8")
	registerFunc(&_cTLineGetImageBounds, &_cTLineGetImageBoundsErr, frameworkHandle, "CTLineGetImageBounds", "10.5")
}
