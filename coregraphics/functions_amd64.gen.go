//go:build darwin && amd64

// Code generated from Apple documentation for CoreGraphics. DO NOT EDIT.

package coregraphics

import (
	"github.com/tmc/apple/corefoundation"
)

var _cGContextAddEllipseInRect func(c CGContextRef, rect corefoundation.CGRect)
var _cGContextAddEllipseInRectErr error

// TryCGContextAddEllipseInRect is like [CGContextAddEllipseInRect] but returns an error
// instead of panicking if CGContextAddEllipseInRect is unavailable at run time.
func TryCGContextAddEllipseInRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextAddEllipseInRect == nil {
		return symbolCallError("CGContextAddEllipseInRect", "10.4", _cGContextAddEllipseInRectErr)
	}
	_cGContextAddEllipseInRect(c, rect)
	return nil
}

// CGContextAddEllipseInRect adds an ellipse that fits inside the specified rectangle.
//
// It panics if CGContextAddEllipseInRect is unavailable at run time;
// use [TryCGContextAddEllipseInRect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/addEllipse(in:)
func CGContextAddEllipseInRect(c CGContextRef, rect corefoundation.CGRect) {
	if callErr := TryCGContextAddEllipseInRect(c, rect); callErr != nil {
		panic(callErr)
	}
}

var _cGContextAddRect func(c CGContextRef, rect corefoundation.CGRect)
var _cGContextAddRectErr error

// TryCGContextAddRect is like [CGContextAddRect] but returns an error
// instead of panicking if CGContextAddRect is unavailable at run time.
func TryCGContextAddRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextAddRect == nil {
		return symbolCallError("CGContextAddRect", "10.0", _cGContextAddRectErr)
	}
	_cGContextAddRect(c, rect)
	return nil
}

// CGContextAddRect adds a rectangular path to the current path.
//
// It panics if CGContextAddRect is unavailable at run time;
// use [TryCGContextAddRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/addRect(_:)
func CGContextAddRect(c CGContextRef, rect corefoundation.CGRect) {
	if callErr := TryCGContextAddRect(c, rect); callErr != nil {
		panic(callErr)
	}
}

var _cGContextBeginTransparencyLayerWithRect func(c CGContextRef, rect corefoundation.CGRect, auxInfo corefoundation.CFDictionaryRef)
var _cGContextBeginTransparencyLayerWithRectErr error

// TryCGContextBeginTransparencyLayerWithRect is like [CGContextBeginTransparencyLayerWithRect] but returns an error
// instead of panicking if CGContextBeginTransparencyLayerWithRect is unavailable at run time.
func TryCGContextBeginTransparencyLayerWithRect(c CGContextRef, rect corefoundation.CGRect, auxInfo corefoundation.CFDictionaryRef) error {
	if _cGContextBeginTransparencyLayerWithRect == nil {
		return symbolCallError("CGContextBeginTransparencyLayerWithRect", "10.5", _cGContextBeginTransparencyLayerWithRectErr)
	}
	_cGContextBeginTransparencyLayerWithRect(c, rect, auxInfo)
	return nil
}

// CGContextBeginTransparencyLayerWithRect begins a transparency layer whose contents are bounded by the specified rectangle.
//
// It panics if CGContextBeginTransparencyLayerWithRect is unavailable at run time;
// use [TryCGContextBeginTransparencyLayerWithRect] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/beginTransparencyLayer(in:auxiliaryInfo:)
func CGContextBeginTransparencyLayerWithRect(c CGContextRef, rect corefoundation.CGRect, auxInfo corefoundation.CFDictionaryRef) {
	if callErr := TryCGContextBeginTransparencyLayerWithRect(c, rect, auxInfo); callErr != nil {
		panic(callErr)
	}
}

var _cGContextClearRect func(c CGContextRef, rect corefoundation.CGRect)
var _cGContextClearRectErr error

// TryCGContextClearRect is like [CGContextClearRect] but returns an error
// instead of panicking if CGContextClearRect is unavailable at run time.
func TryCGContextClearRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextClearRect == nil {
		return symbolCallError("CGContextClearRect", "10.0", _cGContextClearRectErr)
	}
	_cGContextClearRect(c, rect)
	return nil
}

// CGContextClearRect paints a transparent rectangle.
//
// It panics if CGContextClearRect is unavailable at run time;
// use [TryCGContextClearRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/clear(_:)
func CGContextClearRect(c CGContextRef, rect corefoundation.CGRect) {
	if callErr := TryCGContextClearRect(c, rect); callErr != nil {
		panic(callErr)
	}
}

var _cGContextClipToMask func(c CGContextRef, rect corefoundation.CGRect, mask CGImageRef)
var _cGContextClipToMaskErr error

// TryCGContextClipToMask is like [CGContextClipToMask] but returns an error
// instead of panicking if CGContextClipToMask is unavailable at run time.
func TryCGContextClipToMask(c CGContextRef, rect corefoundation.CGRect, mask CGImageRef) error {
	if _cGContextClipToMask == nil {
		return symbolCallError("CGContextClipToMask", "10.4", _cGContextClipToMaskErr)
	}
	_cGContextClipToMask(c, rect, mask)
	return nil
}

// CGContextClipToMask maps a mask into the specified rectangle and intersects it with the current clipping area of the graphics context.
//
// It panics if CGContextClipToMask is unavailable at run time;
// use [TryCGContextClipToMask] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/clip(to:mask:)
func CGContextClipToMask(c CGContextRef, rect corefoundation.CGRect, mask CGImageRef) {
	if callErr := TryCGContextClipToMask(c, rect, mask); callErr != nil {
		panic(callErr)
	}
}

var _cGContextClipToRect func(c CGContextRef, rect corefoundation.CGRect)
var _cGContextClipToRectErr error

// TryCGContextClipToRect is like [CGContextClipToRect] but returns an error
// instead of panicking if CGContextClipToRect is unavailable at run time.
func TryCGContextClipToRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextClipToRect == nil {
		return symbolCallError("CGContextClipToRect", "10.0", _cGContextClipToRectErr)
	}
	_cGContextClipToRect(c, rect)
	return nil
}

// CGContextClipToRect sets the clipping path to the intersection of the current clipping path with the area defined by the specified rectangle.
//
// It panics if CGContextClipToRect is unavailable at run time;
// use [TryCGContextClipToRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/clip(to:)-7cbwq
func CGContextClipToRect(c CGContextRef, rect corefoundation.CGRect) {
	if callErr := TryCGContextClipToRect(c, rect); callErr != nil {
		panic(callErr)
	}
}

var _cGContextConvertRectToDeviceSpace func(c CGContextRef, rect corefoundation.CGRect) corefoundation.CGRect
var _cGContextConvertRectToDeviceSpaceErr error

// TryCGContextConvertRectToDeviceSpace is like [CGContextConvertRectToDeviceSpace] but returns an error
// instead of panicking if CGContextConvertRectToDeviceSpace is unavailable at run time.
func TryCGContextConvertRectToDeviceSpace(c CGContextRef, rect corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _cGContextConvertRectToDeviceSpace == nil {
		return corefoundation.CGRect{}, symbolCallError("CGContextConvertRectToDeviceSpace", "10.4", _cGContextConvertRectToDeviceSpaceErr)
	}
	return _cGContextConvertRectToDeviceSpace(c, rect), nil
}

// CGContextConvertRectToDeviceSpace returns a rectangle that is transformed from user space coordinate to device space coordinates.
//
// It panics if CGContextConvertRectToDeviceSpace is unavailable at run time;
// use [TryCGContextConvertRectToDeviceSpace] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/convertToDeviceSpace(_:)-91x5g
func CGContextConvertRectToDeviceSpace(c CGContextRef, rect corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryCGContextConvertRectToDeviceSpace(c, rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextConvertRectToUserSpace func(c CGContextRef, rect corefoundation.CGRect) corefoundation.CGRect
var _cGContextConvertRectToUserSpaceErr error

// TryCGContextConvertRectToUserSpace is like [CGContextConvertRectToUserSpace] but returns an error
// instead of panicking if CGContextConvertRectToUserSpace is unavailable at run time.
func TryCGContextConvertRectToUserSpace(c CGContextRef, rect corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _cGContextConvertRectToUserSpace == nil {
		return corefoundation.CGRect{}, symbolCallError("CGContextConvertRectToUserSpace", "10.4", _cGContextConvertRectToUserSpaceErr)
	}
	return _cGContextConvertRectToUserSpace(c, rect), nil
}

// CGContextConvertRectToUserSpace returns a rectangle that is transformed from device space coordinate to user space coordinates.
//
// It panics if CGContextConvertRectToUserSpace is unavailable at run time;
// use [TryCGContextConvertRectToUserSpace] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/convertToUserSpace(_:)-1hk5r
func CGContextConvertRectToUserSpace(c CGContextRef, rect corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryCGContextConvertRectToUserSpace(c, rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextDrawImage func(c CGContextRef, rect corefoundation.CGRect, image CGImageRef)
var _cGContextDrawImageErr error

// TryCGContextDrawImage is like [CGContextDrawImage] but returns an error
// instead of panicking if CGContextDrawImage is unavailable at run time.
func TryCGContextDrawImage(c CGContextRef, rect corefoundation.CGRect, image CGImageRef) error {
	if _cGContextDrawImage == nil {
		return symbolCallError("CGContextDrawImage", "10.0", _cGContextDrawImageErr)
	}
	_cGContextDrawImage(c, rect, image)
	return nil
}

// CGContextDrawImage draws an image into a graphics context.
//
// It panics if CGContextDrawImage is unavailable at run time;
// use [TryCGContextDrawImage] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextDrawImage
func CGContextDrawImage(c CGContextRef, rect corefoundation.CGRect, image CGImageRef) {
	if callErr := TryCGContextDrawImage(c, rect, image); callErr != nil {
		panic(callErr)
	}
}

var _cGContextDrawImageApplyingToneMapping func(c CGContextRef, r corefoundation.CGRect, image CGImageRef, method CGToneMapping, options corefoundation.CFDictionaryRef) bool
var _cGContextDrawImageApplyingToneMappingErr error

// TryCGContextDrawImageApplyingToneMapping is like [CGContextDrawImageApplyingToneMapping] but returns an error
// instead of panicking if CGContextDrawImageApplyingToneMapping is unavailable at run time.
func TryCGContextDrawImageApplyingToneMapping(c CGContextRef, r corefoundation.CGRect, image CGImageRef, method CGToneMapping, options corefoundation.CFDictionaryRef) (bool, error) {
	if _cGContextDrawImageApplyingToneMapping == nil {
		return false, symbolCallError("CGContextDrawImageApplyingToneMapping", "15.0", _cGContextDrawImageApplyingToneMappingErr)
	}
	return _cGContextDrawImageApplyingToneMapping(c, r, image, method, options), nil
}

// CGContextDrawImageApplyingToneMapping.
//
// It panics if CGContextDrawImageApplyingToneMapping is unavailable at run time;
// use [TryCGContextDrawImageApplyingToneMapping] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextDrawImageApplyingToneMapping
func CGContextDrawImageApplyingToneMapping(c CGContextRef, r corefoundation.CGRect, image CGImageRef, method CGToneMapping, options corefoundation.CFDictionaryRef) bool {
	result, callErr := TryCGContextDrawImageApplyingToneMapping(c, r, image, method, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextDrawLayerInRect func(context CGContextRef, rect corefoundation.CGRect, layer CGLayerRef)
var _cGContextDrawLayerInRectErr error

// TryCGContextDrawLayerInRect is like [CGContextDrawLayerInRect] but returns an error
// instead of panicking if CGContextDrawLayerInRect is unavailable at run time.
func TryCGContextDrawLayerInRect(context CGContextRef, rect corefoundation.CGRect, layer CGLayerRef) error {
	if _cGContextDrawLayerInRect == nil {
		return symbolCallError("CGContextDrawLayerInRect", "10.4", _cGContextDrawLayerInRectErr)
	}
	_cGContextDrawLayerInRect(context, rect, layer)
	return nil
}

// CGContextDrawLayerInRect draws the contents of a layer object into the specified rectangle.
//
// It panics if CGContextDrawLayerInRect is unavailable at run time;
// use [TryCGContextDrawLayerInRect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextDrawLayerInRect
func CGContextDrawLayerInRect(context CGContextRef, rect corefoundation.CGRect, layer CGLayerRef) {
	if callErr := TryCGContextDrawLayerInRect(context, rect, layer); callErr != nil {
		panic(callErr)
	}
}

var _cGContextDrawPDFDocument func(c CGContextRef, rect corefoundation.CGRect, document CGPDFDocumentRef, page int32)
var _cGContextDrawPDFDocumentErr error

// TryCGContextDrawPDFDocument is like [CGContextDrawPDFDocument] but returns an error
// instead of panicking if CGContextDrawPDFDocument is unavailable at run time.
func TryCGContextDrawPDFDocument(c CGContextRef, rect corefoundation.CGRect, document CGPDFDocumentRef, page int32) error {
	if _cGContextDrawPDFDocument == nil {
		return symbolCallError("CGContextDrawPDFDocument", "10.0", _cGContextDrawPDFDocumentErr)
	}
	_cGContextDrawPDFDocument(c, rect, document, page)
	return nil
}

// CGContextDrawPDFDocument.
//
// It panics if CGContextDrawPDFDocument is unavailable at run time;
// use [TryCGContextDrawPDFDocument] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextDrawPDFDocument
func CGContextDrawPDFDocument(c CGContextRef, rect corefoundation.CGRect, document CGPDFDocumentRef, page int32) {
	if callErr := TryCGContextDrawPDFDocument(c, rect, document, page); callErr != nil {
		panic(callErr)
	}
}

var _cGContextDrawTiledImage func(c CGContextRef, rect corefoundation.CGRect, image CGImageRef)
var _cGContextDrawTiledImageErr error

// TryCGContextDrawTiledImage is like [CGContextDrawTiledImage] but returns an error
// instead of panicking if CGContextDrawTiledImage is unavailable at run time.
func TryCGContextDrawTiledImage(c CGContextRef, rect corefoundation.CGRect, image CGImageRef) error {
	if _cGContextDrawTiledImage == nil {
		return symbolCallError("CGContextDrawTiledImage", "10.5", _cGContextDrawTiledImageErr)
	}
	_cGContextDrawTiledImage(c, rect, image)
	return nil
}

// CGContextDrawTiledImage repeatedly draws an image, scaled to the provided rectangle, to fill the current clip region.
//
// It panics if CGContextDrawTiledImage is unavailable at run time;
// use [TryCGContextDrawTiledImage] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextDrawTiledImage
func CGContextDrawTiledImage(c CGContextRef, rect corefoundation.CGRect, image CGImageRef) {
	if callErr := TryCGContextDrawTiledImage(c, rect, image); callErr != nil {
		panic(callErr)
	}
}

var _cGContextFillEllipseInRect func(c CGContextRef, rect corefoundation.CGRect)
var _cGContextFillEllipseInRectErr error

// TryCGContextFillEllipseInRect is like [CGContextFillEllipseInRect] but returns an error
// instead of panicking if CGContextFillEllipseInRect is unavailable at run time.
func TryCGContextFillEllipseInRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextFillEllipseInRect == nil {
		return symbolCallError("CGContextFillEllipseInRect", "10.4", _cGContextFillEllipseInRectErr)
	}
	_cGContextFillEllipseInRect(c, rect)
	return nil
}

// CGContextFillEllipseInRect paints the area of the ellipse that fits inside the provided rectangle, using the fill color in the current graphics state.
//
// It panics if CGContextFillEllipseInRect is unavailable at run time;
// use [TryCGContextFillEllipseInRect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/fillEllipse(in:)
func CGContextFillEllipseInRect(c CGContextRef, rect corefoundation.CGRect) {
	if callErr := TryCGContextFillEllipseInRect(c, rect); callErr != nil {
		panic(callErr)
	}
}

var _cGContextFillRect func(c CGContextRef, rect corefoundation.CGRect)
var _cGContextFillRectErr error

// TryCGContextFillRect is like [CGContextFillRect] but returns an error
// instead of panicking if CGContextFillRect is unavailable at run time.
func TryCGContextFillRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextFillRect == nil {
		return symbolCallError("CGContextFillRect", "10.0", _cGContextFillRectErr)
	}
	_cGContextFillRect(c, rect)
	return nil
}

// CGContextFillRect paints the area contained within the provided rectangle, using the fill color in the current graphics state.
//
// It panics if CGContextFillRect is unavailable at run time;
// use [TryCGContextFillRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/fill(_:)-7a0rk
func CGContextFillRect(c CGContextRef, rect corefoundation.CGRect) {
	if callErr := TryCGContextFillRect(c, rect); callErr != nil {
		panic(callErr)
	}
}

var _cGContextGetClipBoundingBox func(c CGContextRef) corefoundation.CGRect
var _cGContextGetClipBoundingBoxErr error

// TryCGContextGetClipBoundingBox is like [CGContextGetClipBoundingBox] but returns an error
// instead of panicking if CGContextGetClipBoundingBox is unavailable at run time.
func TryCGContextGetClipBoundingBox(c CGContextRef) (corefoundation.CGRect, error) {
	if _cGContextGetClipBoundingBox == nil {
		return corefoundation.CGRect{}, symbolCallError("CGContextGetClipBoundingBox", "10.3", _cGContextGetClipBoundingBoxErr)
	}
	return _cGContextGetClipBoundingBox(c), nil
}

// CGContextGetClipBoundingBox returns the bounding box of a clipping path.
//
// It panics if CGContextGetClipBoundingBox is unavailable at run time;
// use [TryCGContextGetClipBoundingBox] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/boundingBoxOfClipPath
func CGContextGetClipBoundingBox(c CGContextRef) corefoundation.CGRect {
	result, callErr := TryCGContextGetClipBoundingBox(c)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextGetPathBoundingBox func(c CGContextRef) corefoundation.CGRect
var _cGContextGetPathBoundingBoxErr error

// TryCGContextGetPathBoundingBox is like [CGContextGetPathBoundingBox] but returns an error
// instead of panicking if CGContextGetPathBoundingBox is unavailable at run time.
func TryCGContextGetPathBoundingBox(c CGContextRef) (corefoundation.CGRect, error) {
	if _cGContextGetPathBoundingBox == nil {
		return corefoundation.CGRect{}, symbolCallError("CGContextGetPathBoundingBox", "10.0", _cGContextGetPathBoundingBoxErr)
	}
	return _cGContextGetPathBoundingBox(c), nil
}

// CGContextGetPathBoundingBox returns the smallest rectangle that contains the current path.
//
// It panics if CGContextGetPathBoundingBox is unavailable at run time;
// use [TryCGContextGetPathBoundingBox] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/boundingBoxOfPath
func CGContextGetPathBoundingBox(c CGContextRef) corefoundation.CGRect {
	result, callErr := TryCGContextGetPathBoundingBox(c)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextStrokeEllipseInRect func(c CGContextRef, rect corefoundation.CGRect)
var _cGContextStrokeEllipseInRectErr error

// TryCGContextStrokeEllipseInRect is like [CGContextStrokeEllipseInRect] but returns an error
// instead of panicking if CGContextStrokeEllipseInRect is unavailable at run time.
func TryCGContextStrokeEllipseInRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextStrokeEllipseInRect == nil {
		return symbolCallError("CGContextStrokeEllipseInRect", "10.4", _cGContextStrokeEllipseInRectErr)
	}
	_cGContextStrokeEllipseInRect(c, rect)
	return nil
}

// CGContextStrokeEllipseInRect strokes an ellipse that fits inside the specified rectangle.
//
// It panics if CGContextStrokeEllipseInRect is unavailable at run time;
// use [TryCGContextStrokeEllipseInRect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/strokeEllipse(in:)
func CGContextStrokeEllipseInRect(c CGContextRef, rect corefoundation.CGRect) {
	if callErr := TryCGContextStrokeEllipseInRect(c, rect); callErr != nil {
		panic(callErr)
	}
}

var _cGContextStrokeRect func(c CGContextRef, rect corefoundation.CGRect)
var _cGContextStrokeRectErr error

// TryCGContextStrokeRect is like [CGContextStrokeRect] but returns an error
// instead of panicking if CGContextStrokeRect is unavailable at run time.
func TryCGContextStrokeRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextStrokeRect == nil {
		return symbolCallError("CGContextStrokeRect", "10.0", _cGContextStrokeRectErr)
	}
	_cGContextStrokeRect(c, rect)
	return nil
}

// CGContextStrokeRect paints a rectangular path.
//
// It panics if CGContextStrokeRect is unavailable at run time;
// use [TryCGContextStrokeRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/stroke(_:)
func CGContextStrokeRect(c CGContextRef, rect corefoundation.CGRect) {
	if callErr := TryCGContextStrokeRect(c, rect); callErr != nil {
		panic(callErr)
	}
}

var _cGContextStrokeRectWithWidth func(c CGContextRef, rect corefoundation.CGRect, width float64)
var _cGContextStrokeRectWithWidthErr error

// TryCGContextStrokeRectWithWidth is like [CGContextStrokeRectWithWidth] but returns an error
// instead of panicking if CGContextStrokeRectWithWidth is unavailable at run time.
func TryCGContextStrokeRectWithWidth(c CGContextRef, rect corefoundation.CGRect, width float64) error {
	if _cGContextStrokeRectWithWidth == nil {
		return symbolCallError("CGContextStrokeRectWithWidth", "10.0", _cGContextStrokeRectWithWidthErr)
	}
	_cGContextStrokeRectWithWidth(c, rect, width)
	return nil
}

// CGContextStrokeRectWithWidth paints a rectangular path, using the specified line width.
//
// It panics if CGContextStrokeRectWithWidth is unavailable at run time;
// use [TryCGContextStrokeRectWithWidth] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/stroke(_:width:)
func CGContextStrokeRectWithWidth(c CGContextRef, rect corefoundation.CGRect, width float64) {
	if callErr := TryCGContextStrokeRectWithWidth(c, rect, width); callErr != nil {
		panic(callErr)
	}
}

var _cGDisplayBounds func(display CGDirectDisplayID) corefoundation.CGRect
var _cGDisplayBoundsErr error

// TryCGDisplayBounds is like [CGDisplayBounds] but returns an error
// instead of panicking if CGDisplayBounds is unavailable at run time.
func TryCGDisplayBounds(display CGDirectDisplayID) (corefoundation.CGRect, error) {
	if _cGDisplayBounds == nil {
		return corefoundation.CGRect{}, symbolCallError("CGDisplayBounds", "10.0", _cGDisplayBoundsErr)
	}
	return _cGDisplayBounds(display), nil
}

// CGDisplayBounds returns the bounds of a display in the global display coordinate space.
//
// It panics if CGDisplayBounds is unavailable at run time;
// use [TryCGDisplayBounds] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayBounds(_:)
func CGDisplayBounds(display CGDirectDisplayID) corefoundation.CGRect {
	result, callErr := TryCGDisplayBounds(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayCreateImageForRect func(display CGDirectDisplayID, rect corefoundation.CGRect) CGImageRef
var _cGDisplayCreateImageForRectErr error

// TryCGDisplayCreateImageForRect is like [CGDisplayCreateImageForRect] but returns an error
// instead of panicking if CGDisplayCreateImageForRect is unavailable at run time.
func TryCGDisplayCreateImageForRect(display CGDirectDisplayID, rect corefoundation.CGRect) (CGImageRef, error) {
	if _cGDisplayCreateImageForRect == nil {
		return *new(CGImageRef), symbolCallError("CGDisplayCreateImageForRect", "10.6", _cGDisplayCreateImageForRectErr)
	}
	return _cGDisplayCreateImageForRect(display, rect), nil
}

// CGDisplayCreateImageForRect returns an image containing the contents of a portion of the specified display.
//
// It panics if CGDisplayCreateImageForRect is unavailable at run time;
// use [TryCGDisplayCreateImageForRect] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 14.4. Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayCreateImage(_:rect:)
func CGDisplayCreateImageForRect(display CGDirectDisplayID, rect corefoundation.CGRect) CGImageRef {
	result, callErr := TryCGDisplayCreateImageForRect(display, rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetFontBBox func(font CGFontRef) corefoundation.CGRect
var _cGFontGetFontBBoxErr error

// TryCGFontGetFontBBox is like [CGFontGetFontBBox] but returns an error
// instead of panicking if CGFontGetFontBBox is unavailable at run time.
func TryCGFontGetFontBBox(font CGFontRef) (corefoundation.CGRect, error) {
	if _cGFontGetFontBBox == nil {
		return corefoundation.CGRect{}, symbolCallError("CGFontGetFontBBox", "10.5", _cGFontGetFontBBoxErr)
	}
	return _cGFontGetFontBBox(font), nil
}

// CGFontGetFontBBox returns the bounding box of a font.
//
// It panics if CGFontGetFontBBox is unavailable at run time;
// use [TryCGFontGetFontBBox] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/fontBBox
func CGFontGetFontBBox(font CGFontRef) corefoundation.CGRect {
	result, callErr := TryCGFontGetFontBBox(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGetDisplaysWithRect func(rect corefoundation.CGRect, maxDisplays uint32, displays *CGDirectDisplayID, matchingDisplayCount *uint32) CGError
var _cGGetDisplaysWithRectErr error

// TryCGGetDisplaysWithRect is like [CGGetDisplaysWithRect] but returns an error
// instead of panicking if CGGetDisplaysWithRect is unavailable at run time.
func TryCGGetDisplaysWithRect(rect corefoundation.CGRect, maxDisplays uint32, displays *CGDirectDisplayID, matchingDisplayCount *uint32) (CGError, error) {
	if _cGGetDisplaysWithRect == nil {
		return *new(CGError), symbolCallError("CGGetDisplaysWithRect", "10.0", _cGGetDisplaysWithRectErr)
	}
	return _cGGetDisplaysWithRect(rect, maxDisplays, displays, matchingDisplayCount), nil
}

// CGGetDisplaysWithRect gets a list of online displays with bounds that intersect the specified rectangle.
//
// It panics if CGGetDisplaysWithRect is unavailable at run time;
// use [TryCGGetDisplaysWithRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGetDisplaysWithRect(_:_:_:_:)
func CGGetDisplaysWithRect(rect corefoundation.CGRect, maxDisplays uint32, displays *CGDirectDisplayID, matchingDisplayCount *uint32) CGError {
	result, callErr := TryCGGetDisplaysWithRect(rect, maxDisplays, displays, matchingDisplayCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCreateWithImageInRect func(image CGImageRef, rect corefoundation.CGRect) CGImageRef
var _cGImageCreateWithImageInRectErr error

// TryCGImageCreateWithImageInRect is like [CGImageCreateWithImageInRect] but returns an error
// instead of panicking if CGImageCreateWithImageInRect is unavailable at run time.
func TryCGImageCreateWithImageInRect(image CGImageRef, rect corefoundation.CGRect) (CGImageRef, error) {
	if _cGImageCreateWithImageInRect == nil {
		return *new(CGImageRef), symbolCallError("CGImageCreateWithImageInRect", "10.4", _cGImageCreateWithImageInRectErr)
	}
	return _cGImageCreateWithImageInRect(image, rect), nil
}

// CGImageCreateWithImageInRect creates a bitmap image using the data contained within a subregion of an existing bitmap image.
//
// It panics if CGImageCreateWithImageInRect is unavailable at run time;
// use [TryCGImageCreateWithImageInRect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/cropping(to:)
func CGImageCreateWithImageInRect(image CGImageRef, rect corefoundation.CGRect) CGImageRef {
	result, callErr := TryCGImageCreateWithImageInRect(image, rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFContextSetDestinationForRect func(context CGContextRef, name corefoundation.CFStringRef, rect corefoundation.CGRect)
var _cGPDFContextSetDestinationForRectErr error

// TryCGPDFContextSetDestinationForRect is like [CGPDFContextSetDestinationForRect] but returns an error
// instead of panicking if CGPDFContextSetDestinationForRect is unavailable at run time.
func TryCGPDFContextSetDestinationForRect(context CGContextRef, name corefoundation.CFStringRef, rect corefoundation.CGRect) error {
	if _cGPDFContextSetDestinationForRect == nil {
		return symbolCallError("CGPDFContextSetDestinationForRect", "10.4", _cGPDFContextSetDestinationForRectErr)
	}
	_cGPDFContextSetDestinationForRect(context, name, rect)
	return nil
}

// CGPDFContextSetDestinationForRect sets a destination to jump to when a rectangle in the current PDF page is clicked.
//
// It panics if CGPDFContextSetDestinationForRect is unavailable at run time;
// use [TryCGPDFContextSetDestinationForRect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setDestination(_:for:)
func CGPDFContextSetDestinationForRect(context CGContextRef, name corefoundation.CFStringRef, rect corefoundation.CGRect) {
	if callErr := TryCGPDFContextSetDestinationForRect(context, name, rect); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFContextSetURLForRect func(context CGContextRef, url corefoundation.CFURLRef, rect corefoundation.CGRect)
var _cGPDFContextSetURLForRectErr error

// TryCGPDFContextSetURLForRect is like [CGPDFContextSetURLForRect] but returns an error
// instead of panicking if CGPDFContextSetURLForRect is unavailable at run time.
func TryCGPDFContextSetURLForRect(context CGContextRef, url corefoundation.CFURLRef, rect corefoundation.CGRect) error {
	if _cGPDFContextSetURLForRect == nil {
		return symbolCallError("CGPDFContextSetURLForRect", "10.4", _cGPDFContextSetURLForRectErr)
	}
	_cGPDFContextSetURLForRect(context, url, rect)
	return nil
}

// CGPDFContextSetURLForRect sets the URL associated with a rectangle in a PDF graphics context.
//
// It panics if CGPDFContextSetURLForRect is unavailable at run time;
// use [TryCGPDFContextSetURLForRect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setURL(_:for:)
func CGPDFContextSetURLForRect(context CGContextRef, url corefoundation.CFURLRef, rect corefoundation.CGRect) {
	if callErr := TryCGPDFContextSetURLForRect(context, url, rect); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFDocumentGetArtBox func(document CGPDFDocumentRef, page int32) corefoundation.CGRect
var _cGPDFDocumentGetArtBoxErr error

// TryCGPDFDocumentGetArtBox is like [CGPDFDocumentGetArtBox] but returns an error
// instead of panicking if CGPDFDocumentGetArtBox is unavailable at run time.
func TryCGPDFDocumentGetArtBox(document CGPDFDocumentRef, page int32) (corefoundation.CGRect, error) {
	if _cGPDFDocumentGetArtBox == nil {
		return corefoundation.CGRect{}, symbolCallError("CGPDFDocumentGetArtBox", "10.0", _cGPDFDocumentGetArtBoxErr)
	}
	return _cGPDFDocumentGetArtBox(document, page), nil
}

// CGPDFDocumentGetArtBox returns the art box of a page in a PDF document.
//
// It panics if CGPDFDocumentGetArtBox is unavailable at run time;
// use [TryCGPDFDocumentGetArtBox] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocumentGetArtBox
func CGPDFDocumentGetArtBox(document CGPDFDocumentRef, page int32) corefoundation.CGRect {
	result, callErr := TryCGPDFDocumentGetArtBox(document, page)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentGetBleedBox func(document CGPDFDocumentRef, page int32) corefoundation.CGRect
var _cGPDFDocumentGetBleedBoxErr error

// TryCGPDFDocumentGetBleedBox is like [CGPDFDocumentGetBleedBox] but returns an error
// instead of panicking if CGPDFDocumentGetBleedBox is unavailable at run time.
func TryCGPDFDocumentGetBleedBox(document CGPDFDocumentRef, page int32) (corefoundation.CGRect, error) {
	if _cGPDFDocumentGetBleedBox == nil {
		return corefoundation.CGRect{}, symbolCallError("CGPDFDocumentGetBleedBox", "10.0", _cGPDFDocumentGetBleedBoxErr)
	}
	return _cGPDFDocumentGetBleedBox(document, page), nil
}

// CGPDFDocumentGetBleedBox returns the bleed box of a page in a PDF document.
//
// It panics if CGPDFDocumentGetBleedBox is unavailable at run time;
// use [TryCGPDFDocumentGetBleedBox] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocumentGetBleedBox
func CGPDFDocumentGetBleedBox(document CGPDFDocumentRef, page int32) corefoundation.CGRect {
	result, callErr := TryCGPDFDocumentGetBleedBox(document, page)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentGetCropBox func(document CGPDFDocumentRef, page int32) corefoundation.CGRect
var _cGPDFDocumentGetCropBoxErr error

// TryCGPDFDocumentGetCropBox is like [CGPDFDocumentGetCropBox] but returns an error
// instead of panicking if CGPDFDocumentGetCropBox is unavailable at run time.
func TryCGPDFDocumentGetCropBox(document CGPDFDocumentRef, page int32) (corefoundation.CGRect, error) {
	if _cGPDFDocumentGetCropBox == nil {
		return corefoundation.CGRect{}, symbolCallError("CGPDFDocumentGetCropBox", "10.0", _cGPDFDocumentGetCropBoxErr)
	}
	return _cGPDFDocumentGetCropBox(document, page), nil
}

// CGPDFDocumentGetCropBox returns the crop box of a page in a PDF document.
//
// It panics if CGPDFDocumentGetCropBox is unavailable at run time;
// use [TryCGPDFDocumentGetCropBox] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocumentGetCropBox
func CGPDFDocumentGetCropBox(document CGPDFDocumentRef, page int32) corefoundation.CGRect {
	result, callErr := TryCGPDFDocumentGetCropBox(document, page)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentGetMediaBox func(document CGPDFDocumentRef, page int32) corefoundation.CGRect
var _cGPDFDocumentGetMediaBoxErr error

// TryCGPDFDocumentGetMediaBox is like [CGPDFDocumentGetMediaBox] but returns an error
// instead of panicking if CGPDFDocumentGetMediaBox is unavailable at run time.
func TryCGPDFDocumentGetMediaBox(document CGPDFDocumentRef, page int32) (corefoundation.CGRect, error) {
	if _cGPDFDocumentGetMediaBox == nil {
		return corefoundation.CGRect{}, symbolCallError("CGPDFDocumentGetMediaBox", "10.0", _cGPDFDocumentGetMediaBoxErr)
	}
	return _cGPDFDocumentGetMediaBox(document, page), nil
}

// CGPDFDocumentGetMediaBox returns the media box of a page in a PDF document.
//
// It panics if CGPDFDocumentGetMediaBox is unavailable at run time;
// use [TryCGPDFDocumentGetMediaBox] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocumentGetMediaBox
func CGPDFDocumentGetMediaBox(document CGPDFDocumentRef, page int32) corefoundation.CGRect {
	result, callErr := TryCGPDFDocumentGetMediaBox(document, page)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentGetTrimBox func(document CGPDFDocumentRef, page int32) corefoundation.CGRect
var _cGPDFDocumentGetTrimBoxErr error

// TryCGPDFDocumentGetTrimBox is like [CGPDFDocumentGetTrimBox] but returns an error
// instead of panicking if CGPDFDocumentGetTrimBox is unavailable at run time.
func TryCGPDFDocumentGetTrimBox(document CGPDFDocumentRef, page int32) (corefoundation.CGRect, error) {
	if _cGPDFDocumentGetTrimBox == nil {
		return corefoundation.CGRect{}, symbolCallError("CGPDFDocumentGetTrimBox", "10.0", _cGPDFDocumentGetTrimBoxErr)
	}
	return _cGPDFDocumentGetTrimBox(document, page), nil
}

// CGPDFDocumentGetTrimBox returns the trim box of a page in a PDF document.
//
// It panics if CGPDFDocumentGetTrimBox is unavailable at run time;
// use [TryCGPDFDocumentGetTrimBox] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocumentGetTrimBox
func CGPDFDocumentGetTrimBox(document CGPDFDocumentRef, page int32) corefoundation.CGRect {
	result, callErr := TryCGPDFDocumentGetTrimBox(document, page)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFPageGetBoxRect func(page CGPDFPageRef, box CGPDFBox) corefoundation.CGRect
var _cGPDFPageGetBoxRectErr error

// TryCGPDFPageGetBoxRect is like [CGPDFPageGetBoxRect] but returns an error
// instead of panicking if CGPDFPageGetBoxRect is unavailable at run time.
func TryCGPDFPageGetBoxRect(page CGPDFPageRef, box CGPDFBox) (corefoundation.CGRect, error) {
	if _cGPDFPageGetBoxRect == nil {
		return corefoundation.CGRect{}, symbolCallError("CGPDFPageGetBoxRect", "10.3", _cGPDFPageGetBoxRectErr)
	}
	return _cGPDFPageGetBoxRect(page, box), nil
}

// CGPDFPageGetBoxRect returns the rectangle that represents a type of box for a content region or page dimensions of a PDF page.
//
// It panics if CGPDFPageGetBoxRect is unavailable at run time;
// use [TryCGPDFPageGetBoxRect] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFPage/getBoxRect(_:)
func CGPDFPageGetBoxRect(page CGPDFPageRef, box CGPDFBox) corefoundation.CGRect {
	result, callErr := TryCGPDFPageGetBoxRect(page, box)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathAddEllipseInRect func(path CGMutablePathRef, m *corefoundation.CGAffineTransform, rect corefoundation.CGRect)
var _cGPathAddEllipseInRectErr error

// TryCGPathAddEllipseInRect is like [CGPathAddEllipseInRect] but returns an error
// instead of panicking if CGPathAddEllipseInRect is unavailable at run time.
func TryCGPathAddEllipseInRect(path CGMutablePathRef, m *corefoundation.CGAffineTransform, rect corefoundation.CGRect) error {
	if _cGPathAddEllipseInRect == nil {
		return symbolCallError("CGPathAddEllipseInRect", "10.4", _cGPathAddEllipseInRectErr)
	}
	_cGPathAddEllipseInRect(path, m, rect)
	return nil
}

// CGPathAddEllipseInRect adds to a path an ellipse that fits inside a rectangle.
//
// It panics if CGPathAddEllipseInRect is unavailable at run time;
// use [TryCGPathAddEllipseInRect] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathAddEllipseInRect
func CGPathAddEllipseInRect(path CGMutablePathRef, m *corefoundation.CGAffineTransform, rect corefoundation.CGRect) {
	if callErr := TryCGPathAddEllipseInRect(path, m, rect); callErr != nil {
		panic(callErr)
	}
}

var _cGPathAddRect func(path CGMutablePathRef, m *corefoundation.CGAffineTransform, rect corefoundation.CGRect)
var _cGPathAddRectErr error

// TryCGPathAddRect is like [CGPathAddRect] but returns an error
// instead of panicking if CGPathAddRect is unavailable at run time.
func TryCGPathAddRect(path CGMutablePathRef, m *corefoundation.CGAffineTransform, rect corefoundation.CGRect) error {
	if _cGPathAddRect == nil {
		return symbolCallError("CGPathAddRect", "10.2", _cGPathAddRectErr)
	}
	_cGPathAddRect(path, m, rect)
	return nil
}

// CGPathAddRect appends a rectangle to a mutable graphics path.
//
// It panics if CGPathAddRect is unavailable at run time;
// use [TryCGPathAddRect] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathAddRect
func CGPathAddRect(path CGMutablePathRef, m *corefoundation.CGAffineTransform, rect corefoundation.CGRect) {
	if callErr := TryCGPathAddRect(path, m, rect); callErr != nil {
		panic(callErr)
	}
}

var _cGPathAddRoundedRect func(path CGMutablePathRef, transform *corefoundation.CGAffineTransform, rect corefoundation.CGRect, cornerWidth float64, cornerHeight float64)
var _cGPathAddRoundedRectErr error

// TryCGPathAddRoundedRect is like [CGPathAddRoundedRect] but returns an error
// instead of panicking if CGPathAddRoundedRect is unavailable at run time.
func TryCGPathAddRoundedRect(path CGMutablePathRef, transform *corefoundation.CGAffineTransform, rect corefoundation.CGRect, cornerWidth float64, cornerHeight float64) error {
	if _cGPathAddRoundedRect == nil {
		return symbolCallError("CGPathAddRoundedRect", "10.9", _cGPathAddRoundedRectErr)
	}
	_cGPathAddRoundedRect(path, transform, rect, cornerWidth, cornerHeight)
	return nil
}

// CGPathAddRoundedRect appends a rounded rectangle to a mutable graphics path.
//
// It panics if CGPathAddRoundedRect is unavailable at run time;
// use [TryCGPathAddRoundedRect] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathAddRoundedRect
func CGPathAddRoundedRect(path CGMutablePathRef, transform *corefoundation.CGAffineTransform, rect corefoundation.CGRect, cornerWidth float64, cornerHeight float64) {
	if callErr := TryCGPathAddRoundedRect(path, transform, rect, cornerWidth, cornerHeight); callErr != nil {
		panic(callErr)
	}
}

var _cGPathCreateWithEllipseInRect func(rect corefoundation.CGRect, transform *corefoundation.CGAffineTransform) CGPathRef
var _cGPathCreateWithEllipseInRectErr error

// TryCGPathCreateWithEllipseInRect is like [CGPathCreateWithEllipseInRect] but returns an error
// instead of panicking if CGPathCreateWithEllipseInRect is unavailable at run time.
func TryCGPathCreateWithEllipseInRect(rect corefoundation.CGRect, transform *corefoundation.CGAffineTransform) (CGPathRef, error) {
	if _cGPathCreateWithEllipseInRect == nil {
		return *new(CGPathRef), symbolCallError("CGPathCreateWithEllipseInRect", "10.7", _cGPathCreateWithEllipseInRectErr)
	}
	return _cGPathCreateWithEllipseInRect(rect, transform), nil
}

// CGPathCreateWithEllipseInRect create an immutable path of an ellipse.
//
// It panics if CGPathCreateWithEllipseInRect is unavailable at run time;
// use [TryCGPathCreateWithEllipseInRect] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/init(ellipseIn:transform:)
func CGPathCreateWithEllipseInRect(rect corefoundation.CGRect, transform *corefoundation.CGAffineTransform) CGPathRef {
	result, callErr := TryCGPathCreateWithEllipseInRect(rect, transform)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateWithRect func(rect corefoundation.CGRect, transform *corefoundation.CGAffineTransform) CGPathRef
var _cGPathCreateWithRectErr error

// TryCGPathCreateWithRect is like [CGPathCreateWithRect] but returns an error
// instead of panicking if CGPathCreateWithRect is unavailable at run time.
func TryCGPathCreateWithRect(rect corefoundation.CGRect, transform *corefoundation.CGAffineTransform) (CGPathRef, error) {
	if _cGPathCreateWithRect == nil {
		return *new(CGPathRef), symbolCallError("CGPathCreateWithRect", "10.5", _cGPathCreateWithRectErr)
	}
	return _cGPathCreateWithRect(rect, transform), nil
}

// CGPathCreateWithRect create an immutable path of a rectangle.
//
// It panics if CGPathCreateWithRect is unavailable at run time;
// use [TryCGPathCreateWithRect] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/init(rect:transform:)
func CGPathCreateWithRect(rect corefoundation.CGRect, transform *corefoundation.CGAffineTransform) CGPathRef {
	result, callErr := TryCGPathCreateWithRect(rect, transform)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateWithRoundedRect func(rect corefoundation.CGRect, cornerWidth float64, cornerHeight float64, transform *corefoundation.CGAffineTransform) CGPathRef
var _cGPathCreateWithRoundedRectErr error

// TryCGPathCreateWithRoundedRect is like [CGPathCreateWithRoundedRect] but returns an error
// instead of panicking if CGPathCreateWithRoundedRect is unavailable at run time.
func TryCGPathCreateWithRoundedRect(rect corefoundation.CGRect, cornerWidth float64, cornerHeight float64, transform *corefoundation.CGAffineTransform) (CGPathRef, error) {
	if _cGPathCreateWithRoundedRect == nil {
		return *new(CGPathRef), symbolCallError("CGPathCreateWithRoundedRect", "10.9", _cGPathCreateWithRoundedRectErr)
	}
	return _cGPathCreateWithRoundedRect(rect, cornerWidth, cornerHeight, transform), nil
}

// CGPathCreateWithRoundedRect create an immutable path of a rounded rectangle.
//
// It panics if CGPathCreateWithRoundedRect is unavailable at run time;
// use [TryCGPathCreateWithRoundedRect] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/init(roundedRect:cornerWidth:cornerHeight:transform:)
func CGPathCreateWithRoundedRect(rect corefoundation.CGRect, cornerWidth float64, cornerHeight float64, transform *corefoundation.CGAffineTransform) CGPathRef {
	result, callErr := TryCGPathCreateWithRoundedRect(rect, cornerWidth, cornerHeight, transform)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathGetBoundingBox func(path CGPathRef) corefoundation.CGRect
var _cGPathGetBoundingBoxErr error

// TryCGPathGetBoundingBox is like [CGPathGetBoundingBox] but returns an error
// instead of panicking if CGPathGetBoundingBox is unavailable at run time.
func TryCGPathGetBoundingBox(path CGPathRef) (corefoundation.CGRect, error) {
	if _cGPathGetBoundingBox == nil {
		return corefoundation.CGRect{}, symbolCallError("CGPathGetBoundingBox", "10.2", _cGPathGetBoundingBoxErr)
	}
	return _cGPathGetBoundingBox(path), nil
}

// CGPathGetBoundingBox returns the bounding box containing all points in a graphics path.
//
// It panics if CGPathGetBoundingBox is unavailable at run time;
// use [TryCGPathGetBoundingBox] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/boundingBox
func CGPathGetBoundingBox(path CGPathRef) corefoundation.CGRect {
	result, callErr := TryCGPathGetBoundingBox(path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathGetPathBoundingBox func(path CGPathRef) corefoundation.CGRect
var _cGPathGetPathBoundingBoxErr error

// TryCGPathGetPathBoundingBox is like [CGPathGetPathBoundingBox] but returns an error
// instead of panicking if CGPathGetPathBoundingBox is unavailable at run time.
func TryCGPathGetPathBoundingBox(path CGPathRef) (corefoundation.CGRect, error) {
	if _cGPathGetPathBoundingBox == nil {
		return corefoundation.CGRect{}, symbolCallError("CGPathGetPathBoundingBox", "10.6", _cGPathGetPathBoundingBoxErr)
	}
	return _cGPathGetPathBoundingBox(path), nil
}

// CGPathGetPathBoundingBox returns the bounding box of a graphics path.
//
// It panics if CGPathGetPathBoundingBox is unavailable at run time;
// use [TryCGPathGetPathBoundingBox] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/boundingBoxOfPath
func CGPathGetPathBoundingBox(path CGPathRef) corefoundation.CGRect {
	result, callErr := TryCGPathGetPathBoundingBox(path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectContainsPoint func(rect corefoundation.CGRect, point corefoundation.CGPoint) bool
var _cGRectContainsPointErr error

// TryCGRectContainsPoint is like [CGRectContainsPoint] but returns an error
// instead of panicking if CGRectContainsPoint is unavailable at run time.
func TryCGRectContainsPoint(rect corefoundation.CGRect, point corefoundation.CGPoint) (bool, error) {
	if _cGRectContainsPoint == nil {
		return false, symbolCallError("CGRectContainsPoint", "10.0", _cGRectContainsPointErr)
	}
	return _cGRectContainsPoint(rect, point), nil
}

// CGRectContainsPoint returns whether a rectangle contains a specified point.
//
// It panics if CGRectContainsPoint is unavailable at run time;
// use [TryCGRectContainsPoint] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectContainsPoint(_:_:)
func CGRectContainsPoint(rect corefoundation.CGRect, point corefoundation.CGPoint) bool {
	result, callErr := TryCGRectContainsPoint(rect, point)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectContainsRect func(rect1 corefoundation.CGRect, rect2 corefoundation.CGRect) bool
var _cGRectContainsRectErr error

// TryCGRectContainsRect is like [CGRectContainsRect] but returns an error
// instead of panicking if CGRectContainsRect is unavailable at run time.
func TryCGRectContainsRect(rect1 corefoundation.CGRect, rect2 corefoundation.CGRect) (bool, error) {
	if _cGRectContainsRect == nil {
		return false, symbolCallError("CGRectContainsRect", "10.0", _cGRectContainsRectErr)
	}
	return _cGRectContainsRect(rect1, rect2), nil
}

// CGRectContainsRect returns whether the first rectangle contains the second rectangle.
//
// It panics if CGRectContainsRect is unavailable at run time;
// use [TryCGRectContainsRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectContainsRect(_:_:)
func CGRectContainsRect(rect1 corefoundation.CGRect, rect2 corefoundation.CGRect) bool {
	result, callErr := TryCGRectContainsRect(rect1, rect2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectCreateDictionaryRepresentation func(arg0 corefoundation.CGRect) corefoundation.CFDictionaryRef
var _cGRectCreateDictionaryRepresentationErr error

// TryCGRectCreateDictionaryRepresentation is like [CGRectCreateDictionaryRepresentation] but returns an error
// instead of panicking if CGRectCreateDictionaryRepresentation is unavailable at run time.
func TryCGRectCreateDictionaryRepresentation(arg0 corefoundation.CGRect) (corefoundation.CFDictionaryRef, error) {
	if _cGRectCreateDictionaryRepresentation == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CGRectCreateDictionaryRepresentation", "10.5", _cGRectCreateDictionaryRepresentationErr)
	}
	return _cGRectCreateDictionaryRepresentation(arg0), nil
}

// CGRectCreateDictionaryRepresentation returns a dictionary representation of the provided rectangle.
//
// It panics if CGRectCreateDictionaryRepresentation is unavailable at run time;
// use [TryCGRectCreateDictionaryRepresentation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectCreateDictionaryRepresentation(_:)
func CGRectCreateDictionaryRepresentation(arg0 corefoundation.CGRect) corefoundation.CFDictionaryRef {
	result, callErr := TryCGRectCreateDictionaryRepresentation(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectDivide func(rect corefoundation.CGRect, slice *corefoundation.CGRect, remainder *corefoundation.CGRect, amount float64, edge CGRectEdge)
var _cGRectDivideErr error

// TryCGRectDivide is like [CGRectDivide] but returns an error
// instead of panicking if CGRectDivide is unavailable at run time.
func TryCGRectDivide(rect corefoundation.CGRect, slice *corefoundation.CGRect, remainder *corefoundation.CGRect, amount float64, edge CGRectEdge) error {
	if _cGRectDivide == nil {
		return symbolCallError("CGRectDivide", "10.0", _cGRectDivideErr)
	}
	_cGRectDivide(rect, slice, remainder, amount, edge)
	return nil
}

// CGRectDivide divides a source rectangle into two component rectangles.
//
// It panics if CGRectDivide is unavailable at run time;
// use [TryCGRectDivide] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectDivide
func CGRectDivide(rect corefoundation.CGRect, slice *corefoundation.CGRect, remainder *corefoundation.CGRect, amount float64, edge CGRectEdge) {
	if callErr := TryCGRectDivide(rect, slice, remainder, amount, edge); callErr != nil {
		panic(callErr)
	}
}

var _cGRectEqualToRect func(rect1 corefoundation.CGRect, rect2 corefoundation.CGRect) bool
var _cGRectEqualToRectErr error

// TryCGRectEqualToRect is like [CGRectEqualToRect] but returns an error
// instead of panicking if CGRectEqualToRect is unavailable at run time.
func TryCGRectEqualToRect(rect1 corefoundation.CGRect, rect2 corefoundation.CGRect) (bool, error) {
	if _cGRectEqualToRect == nil {
		return false, symbolCallError("CGRectEqualToRect", "10.0", _cGRectEqualToRectErr)
	}
	return _cGRectEqualToRect(rect1, rect2), nil
}

// CGRectEqualToRect returns whether two rectangles are equal in size and position.
//
// It panics if CGRectEqualToRect is unavailable at run time;
// use [TryCGRectEqualToRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectEqualToRect(_:_:)
func CGRectEqualToRect(rect1 corefoundation.CGRect, rect2 corefoundation.CGRect) bool {
	result, callErr := TryCGRectEqualToRect(rect1, rect2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectGetHeight func(rect corefoundation.CGRect) float64
var _cGRectGetHeightErr error

// TryCGRectGetHeight is like [CGRectGetHeight] but returns an error
// instead of panicking if CGRectGetHeight is unavailable at run time.
func TryCGRectGetHeight(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetHeight == nil {
		return 0.0, symbolCallError("CGRectGetHeight", "10.0", _cGRectGetHeightErr)
	}
	return _cGRectGetHeight(rect), nil
}

// CGRectGetHeight returns the height of a rectangle.
//
// It panics if CGRectGetHeight is unavailable at run time;
// use [TryCGRectGetHeight] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectGetHeight(_:)
func CGRectGetHeight(rect corefoundation.CGRect) float64 {
	result, callErr := TryCGRectGetHeight(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectGetMaxX func(rect corefoundation.CGRect) float64
var _cGRectGetMaxXErr error

// TryCGRectGetMaxX is like [CGRectGetMaxX] but returns an error
// instead of panicking if CGRectGetMaxX is unavailable at run time.
func TryCGRectGetMaxX(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetMaxX == nil {
		return 0.0, symbolCallError("CGRectGetMaxX", "10.0", _cGRectGetMaxXErr)
	}
	return _cGRectGetMaxX(rect), nil
}

// CGRectGetMaxX returns the largest value of the x-coordinate for the rectangle.
//
// It panics if CGRectGetMaxX is unavailable at run time;
// use [TryCGRectGetMaxX] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectGetMaxX(_:)
func CGRectGetMaxX(rect corefoundation.CGRect) float64 {
	result, callErr := TryCGRectGetMaxX(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectGetMaxY func(rect corefoundation.CGRect) float64
var _cGRectGetMaxYErr error

// TryCGRectGetMaxY is like [CGRectGetMaxY] but returns an error
// instead of panicking if CGRectGetMaxY is unavailable at run time.
func TryCGRectGetMaxY(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetMaxY == nil {
		return 0.0, symbolCallError("CGRectGetMaxY", "10.0", _cGRectGetMaxYErr)
	}
	return _cGRectGetMaxY(rect), nil
}

// CGRectGetMaxY returns the largest value for the y-coordinate of the rectangle.
//
// It panics if CGRectGetMaxY is unavailable at run time;
// use [TryCGRectGetMaxY] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectGetMaxY(_:)
func CGRectGetMaxY(rect corefoundation.CGRect) float64 {
	result, callErr := TryCGRectGetMaxY(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectGetMidX func(rect corefoundation.CGRect) float64
var _cGRectGetMidXErr error

// TryCGRectGetMidX is like [CGRectGetMidX] but returns an error
// instead of panicking if CGRectGetMidX is unavailable at run time.
func TryCGRectGetMidX(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetMidX == nil {
		return 0.0, symbolCallError("CGRectGetMidX", "10.0", _cGRectGetMidXErr)
	}
	return _cGRectGetMidX(rect), nil
}

// CGRectGetMidX returns the x- coordinate that establishes the center of a rectangle.
//
// It panics if CGRectGetMidX is unavailable at run time;
// use [TryCGRectGetMidX] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectGetMidX(_:)
func CGRectGetMidX(rect corefoundation.CGRect) float64 {
	result, callErr := TryCGRectGetMidX(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectGetMidY func(rect corefoundation.CGRect) float64
var _cGRectGetMidYErr error

// TryCGRectGetMidY is like [CGRectGetMidY] but returns an error
// instead of panicking if CGRectGetMidY is unavailable at run time.
func TryCGRectGetMidY(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetMidY == nil {
		return 0.0, symbolCallError("CGRectGetMidY", "10.0", _cGRectGetMidYErr)
	}
	return _cGRectGetMidY(rect), nil
}

// CGRectGetMidY returns the y-coordinate that establishes the center of the rectangle.
//
// It panics if CGRectGetMidY is unavailable at run time;
// use [TryCGRectGetMidY] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectGetMidY(_:)
func CGRectGetMidY(rect corefoundation.CGRect) float64 {
	result, callErr := TryCGRectGetMidY(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectGetMinX func(rect corefoundation.CGRect) float64
var _cGRectGetMinXErr error

// TryCGRectGetMinX is like [CGRectGetMinX] but returns an error
// instead of panicking if CGRectGetMinX is unavailable at run time.
func TryCGRectGetMinX(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetMinX == nil {
		return 0.0, symbolCallError("CGRectGetMinX", "10.0", _cGRectGetMinXErr)
	}
	return _cGRectGetMinX(rect), nil
}

// CGRectGetMinX returns the smallest value for the x-coordinate of the rectangle.
//
// It panics if CGRectGetMinX is unavailable at run time;
// use [TryCGRectGetMinX] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectGetMinX(_:)
func CGRectGetMinX(rect corefoundation.CGRect) float64 {
	result, callErr := TryCGRectGetMinX(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectGetMinY func(rect corefoundation.CGRect) float64
var _cGRectGetMinYErr error

// TryCGRectGetMinY is like [CGRectGetMinY] but returns an error
// instead of panicking if CGRectGetMinY is unavailable at run time.
func TryCGRectGetMinY(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetMinY == nil {
		return 0.0, symbolCallError("CGRectGetMinY", "10.0", _cGRectGetMinYErr)
	}
	return _cGRectGetMinY(rect), nil
}

// CGRectGetMinY returns the smallest value for the y-coordinate of the rectangle.
//
// It panics if CGRectGetMinY is unavailable at run time;
// use [TryCGRectGetMinY] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectGetMinY(_:)
func CGRectGetMinY(rect corefoundation.CGRect) float64 {
	result, callErr := TryCGRectGetMinY(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectGetWidth func(rect corefoundation.CGRect) float64
var _cGRectGetWidthErr error

// TryCGRectGetWidth is like [CGRectGetWidth] but returns an error
// instead of panicking if CGRectGetWidth is unavailable at run time.
func TryCGRectGetWidth(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetWidth == nil {
		return 0.0, symbolCallError("CGRectGetWidth", "10.0", _cGRectGetWidthErr)
	}
	return _cGRectGetWidth(rect), nil
}

// CGRectGetWidth returns the width of a rectangle.
//
// It panics if CGRectGetWidth is unavailable at run time;
// use [TryCGRectGetWidth] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectGetWidth(_:)
func CGRectGetWidth(rect corefoundation.CGRect) float64 {
	result, callErr := TryCGRectGetWidth(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectInset func(rect corefoundation.CGRect, dx float64, dy float64) corefoundation.CGRect
var _cGRectInsetErr error

// TryCGRectInset is like [CGRectInset] but returns an error
// instead of panicking if CGRectInset is unavailable at run time.
func TryCGRectInset(rect corefoundation.CGRect, dx float64, dy float64) (corefoundation.CGRect, error) {
	if _cGRectInset == nil {
		return corefoundation.CGRect{}, symbolCallError("CGRectInset", "10.0", _cGRectInsetErr)
	}
	return _cGRectInset(rect, dx, dy), nil
}

// CGRectInset returns a rectangle that is smaller or larger than the source rectangle, with the same center point.
//
// It panics if CGRectInset is unavailable at run time;
// use [TryCGRectInset] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectInset(_:_:_:)
func CGRectInset(rect corefoundation.CGRect, dx float64, dy float64) corefoundation.CGRect {
	result, callErr := TryCGRectInset(rect, dx, dy)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectIntegral func(rect corefoundation.CGRect) corefoundation.CGRect
var _cGRectIntegralErr error

// TryCGRectIntegral is like [CGRectIntegral] but returns an error
// instead of panicking if CGRectIntegral is unavailable at run time.
func TryCGRectIntegral(rect corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _cGRectIntegral == nil {
		return corefoundation.CGRect{}, symbolCallError("CGRectIntegral", "10.0", _cGRectIntegralErr)
	}
	return _cGRectIntegral(rect), nil
}

// CGRectIntegral returns the smallest rectangle that results from converting the source rectangle values to integers.
//
// It panics if CGRectIntegral is unavailable at run time;
// use [TryCGRectIntegral] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectIntegral(_:)
func CGRectIntegral(rect corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryCGRectIntegral(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectIntersection func(r1 corefoundation.CGRect, r2 corefoundation.CGRect) corefoundation.CGRect
var _cGRectIntersectionErr error

// TryCGRectIntersection is like [CGRectIntersection] but returns an error
// instead of panicking if CGRectIntersection is unavailable at run time.
func TryCGRectIntersection(r1 corefoundation.CGRect, r2 corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _cGRectIntersection == nil {
		return corefoundation.CGRect{}, symbolCallError("CGRectIntersection", "10.0", _cGRectIntersectionErr)
	}
	return _cGRectIntersection(r1, r2), nil
}

// CGRectIntersection returns the intersection of two rectangles.
//
// It panics if CGRectIntersection is unavailable at run time;
// use [TryCGRectIntersection] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectIntersection(_:_:)
func CGRectIntersection(r1 corefoundation.CGRect, r2 corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryCGRectIntersection(r1, r2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectIntersectsRect func(rect1 corefoundation.CGRect, rect2 corefoundation.CGRect) bool
var _cGRectIntersectsRectErr error

// TryCGRectIntersectsRect is like [CGRectIntersectsRect] but returns an error
// instead of panicking if CGRectIntersectsRect is unavailable at run time.
func TryCGRectIntersectsRect(rect1 corefoundation.CGRect, rect2 corefoundation.CGRect) (bool, error) {
	if _cGRectIntersectsRect == nil {
		return false, symbolCallError("CGRectIntersectsRect", "10.0", _cGRectIntersectsRectErr)
	}
	return _cGRectIntersectsRect(rect1, rect2), nil
}

// CGRectIntersectsRect returns whether two rectangles intersect.
//
// It panics if CGRectIntersectsRect is unavailable at run time;
// use [TryCGRectIntersectsRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectIntersectsRect(_:_:)
func CGRectIntersectsRect(rect1 corefoundation.CGRect, rect2 corefoundation.CGRect) bool {
	result, callErr := TryCGRectIntersectsRect(rect1, rect2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectIsEmpty func(rect corefoundation.CGRect) bool
var _cGRectIsEmptyErr error

// TryCGRectIsEmpty is like [CGRectIsEmpty] but returns an error
// instead of panicking if CGRectIsEmpty is unavailable at run time.
func TryCGRectIsEmpty(rect corefoundation.CGRect) (bool, error) {
	if _cGRectIsEmpty == nil {
		return false, symbolCallError("CGRectIsEmpty", "10.0", _cGRectIsEmptyErr)
	}
	return _cGRectIsEmpty(rect), nil
}

// CGRectIsEmpty returns whether a rectangle has zero width or height, or is a null rectangle.
//
// It panics if CGRectIsEmpty is unavailable at run time;
// use [TryCGRectIsEmpty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectIsEmpty(_:)
func CGRectIsEmpty(rect corefoundation.CGRect) bool {
	result, callErr := TryCGRectIsEmpty(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectIsInfinite func(rect corefoundation.CGRect) bool
var _cGRectIsInfiniteErr error

// TryCGRectIsInfinite is like [CGRectIsInfinite] but returns an error
// instead of panicking if CGRectIsInfinite is unavailable at run time.
func TryCGRectIsInfinite(rect corefoundation.CGRect) (bool, error) {
	if _cGRectIsInfinite == nil {
		return false, symbolCallError("CGRectIsInfinite", "10.4", _cGRectIsInfiniteErr)
	}
	return _cGRectIsInfinite(rect), nil
}

// CGRectIsInfinite returns whether a rectangle is infinite.
//
// It panics if CGRectIsInfinite is unavailable at run time;
// use [TryCGRectIsInfinite] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectIsInfinite(_:)
func CGRectIsInfinite(rect corefoundation.CGRect) bool {
	result, callErr := TryCGRectIsInfinite(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectIsNull func(rect corefoundation.CGRect) bool
var _cGRectIsNullErr error

// TryCGRectIsNull is like [CGRectIsNull] but returns an error
// instead of panicking if CGRectIsNull is unavailable at run time.
func TryCGRectIsNull(rect corefoundation.CGRect) (bool, error) {
	if _cGRectIsNull == nil {
		return false, symbolCallError("CGRectIsNull", "10.0", _cGRectIsNullErr)
	}
	return _cGRectIsNull(rect), nil
}

// CGRectIsNull returns whether the rectangle is equal to the null rectangle.
//
// It panics if CGRectIsNull is unavailable at run time;
// use [TryCGRectIsNull] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectIsNull(_:)
func CGRectIsNull(rect corefoundation.CGRect) bool {
	result, callErr := TryCGRectIsNull(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectOffset func(rect corefoundation.CGRect, dx float64, dy float64) corefoundation.CGRect
var _cGRectOffsetErr error

// TryCGRectOffset is like [CGRectOffset] but returns an error
// instead of panicking if CGRectOffset is unavailable at run time.
func TryCGRectOffset(rect corefoundation.CGRect, dx float64, dy float64) (corefoundation.CGRect, error) {
	if _cGRectOffset == nil {
		return corefoundation.CGRect{}, symbolCallError("CGRectOffset", "10.0", _cGRectOffsetErr)
	}
	return _cGRectOffset(rect, dx, dy), nil
}

// CGRectOffset returns a rectangle with an origin that is offset from that of the source rectangle.
//
// It panics if CGRectOffset is unavailable at run time;
// use [TryCGRectOffset] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectOffset(_:_:_:)
func CGRectOffset(rect corefoundation.CGRect, dx float64, dy float64) corefoundation.CGRect {
	result, callErr := TryCGRectOffset(rect, dx, dy)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectStandardize func(rect corefoundation.CGRect) corefoundation.CGRect
var _cGRectStandardizeErr error

// TryCGRectStandardize is like [CGRectStandardize] but returns an error
// instead of panicking if CGRectStandardize is unavailable at run time.
func TryCGRectStandardize(rect corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _cGRectStandardize == nil {
		return corefoundation.CGRect{}, symbolCallError("CGRectStandardize", "10.0", _cGRectStandardizeErr)
	}
	return _cGRectStandardize(rect), nil
}

// CGRectStandardize returns a rectangle with a positive width and height.
//
// It panics if CGRectStandardize is unavailable at run time;
// use [TryCGRectStandardize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectStandardize(_:)
func CGRectStandardize(rect corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryCGRectStandardize(rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectUnion func(r1 corefoundation.CGRect, r2 corefoundation.CGRect) corefoundation.CGRect
var _cGRectUnionErr error

// TryCGRectUnion is like [CGRectUnion] but returns an error
// instead of panicking if CGRectUnion is unavailable at run time.
func TryCGRectUnion(r1 corefoundation.CGRect, r2 corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _cGRectUnion == nil {
		return corefoundation.CGRect{}, symbolCallError("CGRectUnion", "10.0", _cGRectUnionErr)
	}
	return _cGRectUnion(r1, r2), nil
}

// CGRectUnion returns the smallest rectangle that contains the two source rectangles.
//
// It panics if CGRectUnion is unavailable at run time;
// use [TryCGRectUnion] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectUnion(_:_:)
func CGRectUnion(r1 corefoundation.CGRect, r2 corefoundation.CGRect) corefoundation.CGRect {
	result, callErr := TryCGRectUnion(r1, r2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGSetDisplayTransferByFormula func(display CGDirectDisplayID, redMin CGGammaValue, redMax CGGammaValue, redGamma CGGammaValue, greenMin CGGammaValue, greenMax CGGammaValue, greenGamma CGGammaValue, blueMin CGGammaValue, blueMax CGGammaValue, blueGamma CGGammaValue) CGError
var _cGSetDisplayTransferByFormulaErr error

// TryCGSetDisplayTransferByFormula is like [CGSetDisplayTransferByFormula] but returns an error
// instead of panicking if CGSetDisplayTransferByFormula is unavailable at run time.
func TryCGSetDisplayTransferByFormula(display CGDirectDisplayID, redMin CGGammaValue, redMax CGGammaValue, redGamma CGGammaValue, greenMin CGGammaValue, greenMax CGGammaValue, greenGamma CGGammaValue, blueMin CGGammaValue, blueMax CGGammaValue, blueGamma CGGammaValue) (CGError, error) {
	if _cGSetDisplayTransferByFormula == nil {
		return *new(CGError), symbolCallError("CGSetDisplayTransferByFormula", "10.0", _cGSetDisplayTransferByFormulaErr)
	}
	return _cGSetDisplayTransferByFormula(display, redMin, redMax, redGamma, greenMin, greenMax, greenGamma, blueMin, blueMax, blueGamma), nil
}

// CGSetDisplayTransferByFormula sets the gamma function for a display by specifying the coefficients of the gamma transfer formula.
//
// It panics if CGSetDisplayTransferByFormula is unavailable at run time;
// use [TryCGSetDisplayTransferByFormula] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGSetDisplayTransferByFormula(_:_:_:_:_:_:_:_:_:_:)
func CGSetDisplayTransferByFormula(display CGDirectDisplayID, redMin CGGammaValue, redMax CGGammaValue, redGamma CGGammaValue, greenMin CGGammaValue, greenMax CGGammaValue, greenGamma CGGammaValue, blueMin CGGammaValue, blueMax CGGammaValue, blueGamma CGGammaValue) CGError {
	result, callErr := TryCGSetDisplayTransferByFormula(display, redMin, redMax, redGamma, greenMin, greenMax, greenGamma, blueMin, blueMax, blueGamma)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGWindowListCreateImage func(screenBounds corefoundation.CGRect, listOption CGWindowListOption, windowID CGWindowID, imageOption CGWindowImageOption) CGImageRef
var _cGWindowListCreateImageErr error

// TryCGWindowListCreateImage is like [CGWindowListCreateImage] but returns an error
// instead of panicking if CGWindowListCreateImage is unavailable at run time.
func TryCGWindowListCreateImage(screenBounds corefoundation.CGRect, listOption CGWindowListOption, windowID CGWindowID, imageOption CGWindowImageOption) (CGImageRef, error) {
	if _cGWindowListCreateImage == nil {
		return *new(CGImageRef), symbolCallError("CGWindowListCreateImage", "10.5", _cGWindowListCreateImageErr)
	}
	return _cGWindowListCreateImage(screenBounds, listOption, windowID, imageOption), nil
}

// CGWindowListCreateImage returns a composite image based on a dynamically generated list of windows.
//
// It panics if CGWindowListCreateImage is unavailable at run time;
// use [TryCGWindowListCreateImage] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 14.0. Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGWindowListCreateImage(_:_:_:_:)
func CGWindowListCreateImage(screenBounds corefoundation.CGRect, listOption CGWindowListOption, windowID CGWindowID, imageOption CGWindowImageOption) CGImageRef {
	result, callErr := TryCGWindowListCreateImage(screenBounds, listOption, windowID, imageOption)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGWindowListCreateImageFromArray func(screenBounds corefoundation.CGRect, windowArray corefoundation.CFArrayRef, imageOption CGWindowImageOption) CGImageRef
var _cGWindowListCreateImageFromArrayErr error

// TryCGWindowListCreateImageFromArray is like [CGWindowListCreateImageFromArray] but returns an error
// instead of panicking if CGWindowListCreateImageFromArray is unavailable at run time.
func TryCGWindowListCreateImageFromArray(screenBounds corefoundation.CGRect, windowArray corefoundation.CFArrayRef, imageOption CGWindowImageOption) (CGImageRef, error) {
	if _cGWindowListCreateImageFromArray == nil {
		return *new(CGImageRef), symbolCallError("CGWindowListCreateImageFromArray", "10.5", _cGWindowListCreateImageFromArrayErr)
	}
	return _cGWindowListCreateImageFromArray(screenBounds, windowArray, imageOption), nil
}

// CGWindowListCreateImageFromArray returns a composite image of the specified windows.
//
// It panics if CGWindowListCreateImageFromArray is unavailable at run time;
// use [TryCGWindowListCreateImageFromArray] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 14.0. Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/init(windowListFromArrayScreenBounds:windowArray:imageOption:)
func CGWindowListCreateImageFromArray(screenBounds corefoundation.CGRect, windowArray corefoundation.CFArrayRef, imageOption CGWindowImageOption) CGImageRef {
	result, callErr := TryCGWindowListCreateImageFromArray(screenBounds, windowArray, imageOption)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_cGContextAddEllipseInRect, &_cGContextAddEllipseInRectErr, frameworkHandle, "CGContextAddEllipseInRect", "10.4")
	registerFunc(&_cGContextAddRect, &_cGContextAddRectErr, frameworkHandle, "CGContextAddRect", "10.0")
	registerFunc(&_cGContextBeginTransparencyLayerWithRect, &_cGContextBeginTransparencyLayerWithRectErr, frameworkHandle, "CGContextBeginTransparencyLayerWithRect", "10.5")
	registerFunc(&_cGContextClearRect, &_cGContextClearRectErr, frameworkHandle, "CGContextClearRect", "10.0")
	registerFunc(&_cGContextClipToMask, &_cGContextClipToMaskErr, frameworkHandle, "CGContextClipToMask", "10.4")
	registerFunc(&_cGContextClipToRect, &_cGContextClipToRectErr, frameworkHandle, "CGContextClipToRect", "10.0")
	registerFunc(&_cGContextConvertRectToDeviceSpace, &_cGContextConvertRectToDeviceSpaceErr, frameworkHandle, "CGContextConvertRectToDeviceSpace", "10.4")
	registerFunc(&_cGContextConvertRectToUserSpace, &_cGContextConvertRectToUserSpaceErr, frameworkHandle, "CGContextConvertRectToUserSpace", "10.4")
	registerFunc(&_cGContextDrawImage, &_cGContextDrawImageErr, frameworkHandle, "CGContextDrawImage", "10.0")
	registerFunc(&_cGContextDrawImageApplyingToneMapping, &_cGContextDrawImageApplyingToneMappingErr, frameworkHandle, "CGContextDrawImageApplyingToneMapping", "15.0")
	registerFunc(&_cGContextDrawLayerInRect, &_cGContextDrawLayerInRectErr, frameworkHandle, "CGContextDrawLayerInRect", "10.4")
	registerFunc(&_cGContextDrawPDFDocument, &_cGContextDrawPDFDocumentErr, frameworkHandle, "CGContextDrawPDFDocument", "10.0")
	registerFunc(&_cGContextDrawTiledImage, &_cGContextDrawTiledImageErr, frameworkHandle, "CGContextDrawTiledImage", "10.5")
	registerFunc(&_cGContextFillEllipseInRect, &_cGContextFillEllipseInRectErr, frameworkHandle, "CGContextFillEllipseInRect", "10.4")
	registerFunc(&_cGContextFillRect, &_cGContextFillRectErr, frameworkHandle, "CGContextFillRect", "10.0")
	registerFunc(&_cGContextGetClipBoundingBox, &_cGContextGetClipBoundingBoxErr, frameworkHandle, "CGContextGetClipBoundingBox", "10.3")
	registerFunc(&_cGContextGetPathBoundingBox, &_cGContextGetPathBoundingBoxErr, frameworkHandle, "CGContextGetPathBoundingBox", "10.0")
	registerFunc(&_cGContextStrokeEllipseInRect, &_cGContextStrokeEllipseInRectErr, frameworkHandle, "CGContextStrokeEllipseInRect", "10.4")
	registerFunc(&_cGContextStrokeRect, &_cGContextStrokeRectErr, frameworkHandle, "CGContextStrokeRect", "10.0")
	registerFunc(&_cGContextStrokeRectWithWidth, &_cGContextStrokeRectWithWidthErr, frameworkHandle, "CGContextStrokeRectWithWidth", "10.0")
	registerFunc(&_cGDisplayBounds, &_cGDisplayBoundsErr, frameworkHandle, "CGDisplayBounds", "10.0")
	registerFunc(&_cGDisplayCreateImageForRect, &_cGDisplayCreateImageForRectErr, frameworkHandle, "CGDisplayCreateImageForRect", "10.6")
	registerFunc(&_cGFontGetFontBBox, &_cGFontGetFontBBoxErr, frameworkHandle, "CGFontGetFontBBox", "10.5")
	registerFunc(&_cGGetDisplaysWithRect, &_cGGetDisplaysWithRectErr, frameworkHandle, "CGGetDisplaysWithRect", "10.0")
	registerFunc(&_cGImageCreateWithImageInRect, &_cGImageCreateWithImageInRectErr, frameworkHandle, "CGImageCreateWithImageInRect", "10.4")
	registerFunc(&_cGPDFContextSetDestinationForRect, &_cGPDFContextSetDestinationForRectErr, frameworkHandle, "CGPDFContextSetDestinationForRect", "10.4")
	registerFunc(&_cGPDFContextSetURLForRect, &_cGPDFContextSetURLForRectErr, frameworkHandle, "CGPDFContextSetURLForRect", "10.4")
	registerFunc(&_cGPDFDocumentGetArtBox, &_cGPDFDocumentGetArtBoxErr, frameworkHandle, "CGPDFDocumentGetArtBox", "10.0")
	registerFunc(&_cGPDFDocumentGetBleedBox, &_cGPDFDocumentGetBleedBoxErr, frameworkHandle, "CGPDFDocumentGetBleedBox", "10.0")
	registerFunc(&_cGPDFDocumentGetCropBox, &_cGPDFDocumentGetCropBoxErr, frameworkHandle, "CGPDFDocumentGetCropBox", "10.0")
	registerFunc(&_cGPDFDocumentGetMediaBox, &_cGPDFDocumentGetMediaBoxErr, frameworkHandle, "CGPDFDocumentGetMediaBox", "10.0")
	registerFunc(&_cGPDFDocumentGetTrimBox, &_cGPDFDocumentGetTrimBoxErr, frameworkHandle, "CGPDFDocumentGetTrimBox", "10.0")
	registerFunc(&_cGPDFPageGetBoxRect, &_cGPDFPageGetBoxRectErr, frameworkHandle, "CGPDFPageGetBoxRect", "10.3")
	registerFunc(&_cGPathAddEllipseInRect, &_cGPathAddEllipseInRectErr, frameworkHandle, "CGPathAddEllipseInRect", "10.4")
	registerFunc(&_cGPathAddRect, &_cGPathAddRectErr, frameworkHandle, "CGPathAddRect", "10.2")
	registerFunc(&_cGPathAddRoundedRect, &_cGPathAddRoundedRectErr, frameworkHandle, "CGPathAddRoundedRect", "10.9")
	registerFunc(&_cGPathCreateWithEllipseInRect, &_cGPathCreateWithEllipseInRectErr, frameworkHandle, "CGPathCreateWithEllipseInRect", "10.7")
	registerFunc(&_cGPathCreateWithRect, &_cGPathCreateWithRectErr, frameworkHandle, "CGPathCreateWithRect", "10.5")
	registerFunc(&_cGPathCreateWithRoundedRect, &_cGPathCreateWithRoundedRectErr, frameworkHandle, "CGPathCreateWithRoundedRect", "10.9")
	registerFunc(&_cGPathGetBoundingBox, &_cGPathGetBoundingBoxErr, frameworkHandle, "CGPathGetBoundingBox", "10.2")
	registerFunc(&_cGPathGetPathBoundingBox, &_cGPathGetPathBoundingBoxErr, frameworkHandle, "CGPathGetPathBoundingBox", "10.6")
	registerFunc(&_cGRectContainsPoint, &_cGRectContainsPointErr, frameworkHandle, "CGRectContainsPoint", "10.0")
	registerFunc(&_cGRectContainsRect, &_cGRectContainsRectErr, frameworkHandle, "CGRectContainsRect", "10.0")
	registerFunc(&_cGRectCreateDictionaryRepresentation, &_cGRectCreateDictionaryRepresentationErr, frameworkHandle, "CGRectCreateDictionaryRepresentation", "10.5")
	registerFunc(&_cGRectDivide, &_cGRectDivideErr, frameworkHandle, "CGRectDivide", "10.0")
	registerFunc(&_cGRectEqualToRect, &_cGRectEqualToRectErr, frameworkHandle, "CGRectEqualToRect", "10.0")
	registerFunc(&_cGRectGetHeight, &_cGRectGetHeightErr, frameworkHandle, "CGRectGetHeight", "10.0")
	registerFunc(&_cGRectGetMaxX, &_cGRectGetMaxXErr, frameworkHandle, "CGRectGetMaxX", "10.0")
	registerFunc(&_cGRectGetMaxY, &_cGRectGetMaxYErr, frameworkHandle, "CGRectGetMaxY", "10.0")
	registerFunc(&_cGRectGetMidX, &_cGRectGetMidXErr, frameworkHandle, "CGRectGetMidX", "10.0")
	registerFunc(&_cGRectGetMidY, &_cGRectGetMidYErr, frameworkHandle, "CGRectGetMidY", "10.0")
	registerFunc(&_cGRectGetMinX, &_cGRectGetMinXErr, frameworkHandle, "CGRectGetMinX", "10.0")
	registerFunc(&_cGRectGetMinY, &_cGRectGetMinYErr, frameworkHandle, "CGRectGetMinY", "10.0")
	registerFunc(&_cGRectGetWidth, &_cGRectGetWidthErr, frameworkHandle, "CGRectGetWidth", "10.0")
	registerFunc(&_cGRectInset, &_cGRectInsetErr, frameworkHandle, "CGRectInset", "10.0")
	registerFunc(&_cGRectIntegral, &_cGRectIntegralErr, frameworkHandle, "CGRectIntegral", "10.0")
	registerFunc(&_cGRectIntersection, &_cGRectIntersectionErr, frameworkHandle, "CGRectIntersection", "10.0")
	registerFunc(&_cGRectIntersectsRect, &_cGRectIntersectsRectErr, frameworkHandle, "CGRectIntersectsRect", "10.0")
	registerFunc(&_cGRectIsEmpty, &_cGRectIsEmptyErr, frameworkHandle, "CGRectIsEmpty", "10.0")
	registerFunc(&_cGRectIsInfinite, &_cGRectIsInfiniteErr, frameworkHandle, "CGRectIsInfinite", "10.4")
	registerFunc(&_cGRectIsNull, &_cGRectIsNullErr, frameworkHandle, "CGRectIsNull", "10.0")
	registerFunc(&_cGRectOffset, &_cGRectOffsetErr, frameworkHandle, "CGRectOffset", "10.0")
	registerFunc(&_cGRectStandardize, &_cGRectStandardizeErr, frameworkHandle, "CGRectStandardize", "10.0")
	registerFunc(&_cGRectUnion, &_cGRectUnionErr, frameworkHandle, "CGRectUnion", "10.0")
	registerFunc(&_cGSetDisplayTransferByFormula, &_cGSetDisplayTransferByFormulaErr, frameworkHandle, "CGSetDisplayTransferByFormula", "10.0")
	registerFunc(&_cGWindowListCreateImage, &_cGWindowListCreateImageErr, frameworkHandle, "CGWindowListCreateImage", "10.5")
	registerFunc(&_cGWindowListCreateImageFromArray, &_cGWindowListCreateImageFromArrayErr, frameworkHandle, "CGWindowListCreateImageFromArray", "10.5")
}
