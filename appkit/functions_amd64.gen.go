//go:build darwin && amd64

// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
)

var _nSCopyBits func(srcGState int, srcRect corefoundation.CGRect, destPoint corefoundation.CGPoint)
var _nSCopyBitsErr error

// TryNSCopyBits is like [NSCopyBits] but returns an error
// instead of panicking if NSCopyBits is unavailable at run time.
func TryNSCopyBits(srcGState int, srcRect corefoundation.CGRect, destPoint corefoundation.CGPoint) error {
	if _nSCopyBits == nil {
		return symbolCallError("NSCopyBits", "10.0", _nSCopyBitsErr)
	}
	_nSCopyBits(srcGState, srcRect, destPoint)
	return nil
}

// NSCopyBits copies a bitmap image to the location specified by a destination point.
//
// It panics if NSCopyBits is unavailable at run time;
// use [TryNSCopyBits] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.10.
//
// See: https://developer.apple.com/documentation/AppKit/NSCopyBits(_:_:_:)
func NSCopyBits(srcGState int, srcRect corefoundation.CGRect, destPoint corefoundation.CGPoint) {
	if callErr := TryNSCopyBits(srcGState, srcRect, destPoint); callErr != nil {
		panic(callErr)
	}
}

var _nSDottedFrameRect func(rect corefoundation.CGRect)
var _nSDottedFrameRectErr error

// TryNSDottedFrameRect is like [NSDottedFrameRect] but returns an error
// instead of panicking if NSDottedFrameRect is unavailable at run time.
func TryNSDottedFrameRect(rect corefoundation.CGRect) error {
	if _nSDottedFrameRect == nil {
		return symbolCallError("NSDottedFrameRect", "", _nSDottedFrameRectErr)
	}
	_nSDottedFrameRect(rect)
	return nil
}

// NSDottedFrameRect draws a bordered rectangle.
//
// It panics if NSDottedFrameRect is unavailable at run time;
// use [TryNSDottedFrameRect] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDottedFrameRect(_:)
func NSDottedFrameRect(rect corefoundation.CGRect) {
	if callErr := TryNSDottedFrameRect(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawButton func(rect corefoundation.CGRect, clipRect corefoundation.CGRect)
var _nSDrawButtonErr error

// TryNSDrawButton is like [NSDrawButton] but returns an error
// instead of panicking if NSDrawButton is unavailable at run time.
func TryNSDrawButton(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawButton == nil {
		return symbolCallError("NSDrawButton", "", _nSDrawButtonErr)
	}
	_nSDrawButton(rect, clipRect)
	return nil
}

// NSDrawButton draws a gray-filled rectangle representing a user-interface button.
//
// It panics if NSDrawButton is unavailable at run time;
// use [TryNSDrawButton] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawButton(_:_:)
func NSDrawButton(rect corefoundation.CGRect, clipRect corefoundation.CGRect) {
	if callErr := TryNSDrawButton(rect, clipRect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawColorTiledRects func(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, colors *NSColor, count int) corefoundation.CGRect
var _nSDrawColorTiledRectsErr error

// TryNSDrawColorTiledRects is like [NSDrawColorTiledRects] but returns an error
// instead of panicking if NSDrawColorTiledRects is unavailable at run time.
func TryNSDrawColorTiledRects(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, colors *NSColor, count int) (corefoundation.CGRect, error) {
	if _nSDrawColorTiledRects == nil {
		return corefoundation.CGRect{}, symbolCallError("NSDrawColorTiledRects", "", _nSDrawColorTiledRectsErr)
	}
	return _nSDrawColorTiledRects(boundsRect, clipRect, sides, colors, count), nil
}

// NSDrawColorTiledRects draws a single-color, bordered rectangle.
//
// It panics if NSDrawColorTiledRects is unavailable at run time;
// use [TryNSDrawColorTiledRects] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawColorTiledRects(_:_:_:_:_:)
func NSDrawColorTiledRects(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, colors *NSColor, count int) corefoundation.CGRect {
	result, callErr := TryNSDrawColorTiledRects(boundsRect, clipRect, sides, colors, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDrawDarkBezel func(rect corefoundation.CGRect, clipRect corefoundation.CGRect)
var _nSDrawDarkBezelErr error

// TryNSDrawDarkBezel is like [NSDrawDarkBezel] but returns an error
// instead of panicking if NSDrawDarkBezel is unavailable at run time.
func TryNSDrawDarkBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawDarkBezel == nil {
		return symbolCallError("NSDrawDarkBezel", "", _nSDrawDarkBezelErr)
	}
	_nSDrawDarkBezel(rect, clipRect)
	return nil
}

// NSDrawDarkBezel draws a dark gray-filled rectangle with a bezel border.
//
// It panics if NSDrawDarkBezel is unavailable at run time;
// use [TryNSDrawDarkBezel] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawDarkBezel(_:_:)
func NSDrawDarkBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) {
	if callErr := TryNSDrawDarkBezel(rect, clipRect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawGrayBezel func(rect corefoundation.CGRect, clipRect corefoundation.CGRect)
var _nSDrawGrayBezelErr error

// TryNSDrawGrayBezel is like [NSDrawGrayBezel] but returns an error
// instead of panicking if NSDrawGrayBezel is unavailable at run time.
func TryNSDrawGrayBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawGrayBezel == nil {
		return symbolCallError("NSDrawGrayBezel", "", _nSDrawGrayBezelErr)
	}
	_nSDrawGrayBezel(rect, clipRect)
	return nil
}

// NSDrawGrayBezel draws a gray-filled rectangle with a bezel border.
//
// It panics if NSDrawGrayBezel is unavailable at run time;
// use [TryNSDrawGrayBezel] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawGrayBezel(_:_:)
func NSDrawGrayBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) {
	if callErr := TryNSDrawGrayBezel(rect, clipRect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawGroove func(rect corefoundation.CGRect, clipRect corefoundation.CGRect)
var _nSDrawGrooveErr error

// TryNSDrawGroove is like [NSDrawGroove] but returns an error
// instead of panicking if NSDrawGroove is unavailable at run time.
func TryNSDrawGroove(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawGroove == nil {
		return symbolCallError("NSDrawGroove", "", _nSDrawGrooveErr)
	}
	_nSDrawGroove(rect, clipRect)
	return nil
}

// NSDrawGroove draws a gray-filled rectangle with a groove border.
//
// It panics if NSDrawGroove is unavailable at run time;
// use [TryNSDrawGroove] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawGroove(_:_:)
func NSDrawGroove(rect corefoundation.CGRect, clipRect corefoundation.CGRect) {
	if callErr := TryNSDrawGroove(rect, clipRect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawLightBezel func(rect corefoundation.CGRect, clipRect corefoundation.CGRect)
var _nSDrawLightBezelErr error

// TryNSDrawLightBezel is like [NSDrawLightBezel] but returns an error
// instead of panicking if NSDrawLightBezel is unavailable at run time.
func TryNSDrawLightBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawLightBezel == nil {
		return symbolCallError("NSDrawLightBezel", "", _nSDrawLightBezelErr)
	}
	_nSDrawLightBezel(rect, clipRect)
	return nil
}

// NSDrawLightBezel draws a white-filled rectangle with a bezel border.
//
// It panics if NSDrawLightBezel is unavailable at run time;
// use [TryNSDrawLightBezel] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawLightBezel(_:_:)
func NSDrawLightBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) {
	if callErr := TryNSDrawLightBezel(rect, clipRect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawTiledRects func(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, grays *float64, count int) corefoundation.CGRect
var _nSDrawTiledRectsErr error

// TryNSDrawTiledRects is like [NSDrawTiledRects] but returns an error
// instead of panicking if NSDrawTiledRects is unavailable at run time.
func TryNSDrawTiledRects(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, grays *float64, count int) (corefoundation.CGRect, error) {
	if _nSDrawTiledRects == nil {
		return corefoundation.CGRect{}, symbolCallError("NSDrawTiledRects", "", _nSDrawTiledRectsErr)
	}
	return _nSDrawTiledRects(boundsRect, clipRect, sides, grays, count), nil
}

// NSDrawTiledRects draws rectangles with borders.
//
// It panics if NSDrawTiledRects is unavailable at run time;
// use [TryNSDrawTiledRects] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawTiledRects(_:_:_:_:_:)
func NSDrawTiledRects(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, grays *float64, count int) corefoundation.CGRect {
	result, callErr := TryNSDrawTiledRects(boundsRect, clipRect, sides, grays, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nSDrawWhiteBezel func(rect corefoundation.CGRect, clipRect corefoundation.CGRect)
var _nSDrawWhiteBezelErr error

// TryNSDrawWhiteBezel is like [NSDrawWhiteBezel] but returns an error
// instead of panicking if NSDrawWhiteBezel is unavailable at run time.
func TryNSDrawWhiteBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawWhiteBezel == nil {
		return symbolCallError("NSDrawWhiteBezel", "", _nSDrawWhiteBezelErr)
	}
	_nSDrawWhiteBezel(rect, clipRect)
	return nil
}

// NSDrawWhiteBezel draws a white-filled rectangle with a bezel border.
//
// It panics if NSDrawWhiteBezel is unavailable at run time;
// use [TryNSDrawWhiteBezel] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawWhiteBezel(_:_:)
func NSDrawWhiteBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) {
	if callErr := TryNSDrawWhiteBezel(rect, clipRect); callErr != nil {
		panic(callErr)
	}
}

var _nSDrawWindowBackground func(rect corefoundation.CGRect)
var _nSDrawWindowBackgroundErr error

// TryNSDrawWindowBackground is like [NSDrawWindowBackground] but returns an error
// instead of panicking if NSDrawWindowBackground is unavailable at run time.
func TryNSDrawWindowBackground(rect corefoundation.CGRect) error {
	if _nSDrawWindowBackground == nil {
		return symbolCallError("NSDrawWindowBackground", "", _nSDrawWindowBackgroundErr)
	}
	_nSDrawWindowBackground(rect)
	return nil
}

// NSDrawWindowBackground draws the window’s default background pattern into the specified rectangle of the currently focused view.
//
// It panics if NSDrawWindowBackground is unavailable at run time;
// use [TryNSDrawWindowBackground] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSDrawWindowBackground(_:)
func NSDrawWindowBackground(rect corefoundation.CGRect) {
	if callErr := TryNSDrawWindowBackground(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSEraseRect func(rect corefoundation.CGRect)
var _nSEraseRectErr error

// TryNSEraseRect is like [NSEraseRect] but returns an error
// instead of panicking if NSEraseRect is unavailable at run time.
func TryNSEraseRect(rect corefoundation.CGRect) error {
	if _nSEraseRect == nil {
		return symbolCallError("NSEraseRect", "", _nSEraseRectErr)
	}
	_nSEraseRect(rect)
	return nil
}

// NSEraseRect erases the specified rect by filling it with white.
//
// It panics if NSEraseRect is unavailable at run time;
// use [TryNSEraseRect] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSEraseRect(_:)
func NSEraseRect(rect corefoundation.CGRect) {
	if callErr := TryNSEraseRect(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSFrameRect func(rect corefoundation.CGRect)
var _nSFrameRectErr error

// TryNSFrameRect is like [NSFrameRect] but returns an error
// instead of panicking if NSFrameRect is unavailable at run time.
func TryNSFrameRect(rect corefoundation.CGRect) error {
	if _nSFrameRect == nil {
		return symbolCallError("NSFrameRect", "", _nSFrameRectErr)
	}
	_nSFrameRect(rect)
	return nil
}

// NSFrameRect draws a bordered rectangle.
//
// It panics if NSFrameRect is unavailable at run time;
// use [TryNSFrameRect] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSFrameRect
func NSFrameRect(rect corefoundation.CGRect) {
	if callErr := TryNSFrameRect(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSFrameRectWithWidth func(rect corefoundation.CGRect, frameWidth float64)
var _nSFrameRectWithWidthErr error

// TryNSFrameRectWithWidth is like [NSFrameRectWithWidth] but returns an error
// instead of panicking if NSFrameRectWithWidth is unavailable at run time.
func TryNSFrameRectWithWidth(rect corefoundation.CGRect, frameWidth float64) error {
	if _nSFrameRectWithWidth == nil {
		return symbolCallError("NSFrameRectWithWidth", "", _nSFrameRectWithWidthErr)
	}
	_nSFrameRectWithWidth(rect, frameWidth)
	return nil
}

// NSFrameRectWithWidth draws a bordered rectangle.
//
// It panics if NSFrameRectWithWidth is unavailable at run time;
// use [TryNSFrameRectWithWidth] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSFrameRectWithWidth
func NSFrameRectWithWidth(rect corefoundation.CGRect, frameWidth float64) {
	if callErr := TryNSFrameRectWithWidth(rect, frameWidth); callErr != nil {
		panic(callErr)
	}
}

var _nSFrameRectWithWidthUsingOperation func(rect corefoundation.CGRect, frameWidth float64, op NSCompositingOperation)
var _nSFrameRectWithWidthUsingOperationErr error

// TryNSFrameRectWithWidthUsingOperation is like [NSFrameRectWithWidthUsingOperation] but returns an error
// instead of panicking if NSFrameRectWithWidthUsingOperation is unavailable at run time.
func TryNSFrameRectWithWidthUsingOperation(rect corefoundation.CGRect, frameWidth float64, op NSCompositingOperation) error {
	if _nSFrameRectWithWidthUsingOperation == nil {
		return symbolCallError("NSFrameRectWithWidthUsingOperation", "", _nSFrameRectWithWidthUsingOperationErr)
	}
	_nSFrameRectWithWidthUsingOperation(rect, frameWidth, op)
	return nil
}

// NSFrameRectWithWidthUsingOperation draws a bordered rectangle using the specified compositing operation.
//
// It panics if NSFrameRectWithWidthUsingOperation is unavailable at run time;
// use [TryNSFrameRectWithWidthUsingOperation] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSFrameRectWithWidthUsingOperation
func NSFrameRectWithWidthUsingOperation(rect corefoundation.CGRect, frameWidth float64, op NSCompositingOperation) {
	if callErr := TryNSFrameRectWithWidthUsingOperation(rect, frameWidth, op); callErr != nil {
		panic(callErr)
	}
}

var _nSHighlightRect func(rect corefoundation.CGRect)
var _nSHighlightRectErr error

// TryNSHighlightRect is like [NSHighlightRect] but returns an error
// instead of panicking if NSHighlightRect is unavailable at run time.
func TryNSHighlightRect(rect corefoundation.CGRect) error {
	if _nSHighlightRect == nil {
		return symbolCallError("NSHighlightRect", "10.0", _nSHighlightRectErr)
	}
	_nSHighlightRect(rect)
	return nil
}

// NSHighlightRect highlights the specified rect by filling it with white.
//
// It panics if NSHighlightRect is unavailable at run time;
// use [TryNSHighlightRect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.0.
//
// See: https://developer.apple.com/documentation/AppKit/NSHighlightRect
func NSHighlightRect(rect corefoundation.CGRect) {
	if callErr := TryNSHighlightRect(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSRectClip func(rect corefoundation.CGRect)
var _nSRectClipErr error

// TryNSRectClip is like [NSRectClip] but returns an error
// instead of panicking if NSRectClip is unavailable at run time.
func TryNSRectClip(rect corefoundation.CGRect) error {
	if _nSRectClip == nil {
		return symbolCallError("NSRectClip", "", _nSRectClipErr)
	}
	_nSRectClip(rect)
	return nil
}

// NSRectClip modifies the current clipping path by intersecting it with the passed rect.
//
// It panics if NSRectClip is unavailable at run time;
// use [TryNSRectClip] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRectClip
func NSRectClip(rect corefoundation.CGRect) {
	if callErr := TryNSRectClip(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSRectFill func(rect corefoundation.CGRect)
var _nSRectFillErr error

// TryNSRectFill is like [NSRectFill] but returns an error
// instead of panicking if NSRectFill is unavailable at run time.
func TryNSRectFill(rect corefoundation.CGRect) error {
	if _nSRectFill == nil {
		return symbolCallError("NSRectFill", "", _nSRectFillErr)
	}
	_nSRectFill(rect)
	return nil
}

// NSRectFill fills the passed rectangle with the current color.
//
// It panics if NSRectFill is unavailable at run time;
// use [TryNSRectFill] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRectFill
func NSRectFill(rect corefoundation.CGRect) {
	if callErr := TryNSRectFill(rect); callErr != nil {
		panic(callErr)
	}
}

var _nSRectFillUsingOperation func(rect corefoundation.CGRect, op NSCompositingOperation)
var _nSRectFillUsingOperationErr error

// TryNSRectFillUsingOperation is like [NSRectFillUsingOperation] but returns an error
// instead of panicking if NSRectFillUsingOperation is unavailable at run time.
func TryNSRectFillUsingOperation(rect corefoundation.CGRect, op NSCompositingOperation) error {
	if _nSRectFillUsingOperation == nil {
		return symbolCallError("NSRectFillUsingOperation", "", _nSRectFillUsingOperationErr)
	}
	_nSRectFillUsingOperation(rect, op)
	return nil
}

// NSRectFillUsingOperation fills a rectangle using the current fill color and the specified compositing operation.
//
// It panics if NSRectFillUsingOperation is unavailable at run time;
// use [TryNSRectFillUsingOperation] to get an error instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSRectFillUsingOperation
func NSRectFillUsingOperation(rect corefoundation.CGRect, op NSCompositingOperation) {
	if callErr := TryNSRectFillUsingOperation(rect, op); callErr != nil {
		panic(callErr)
	}
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_nSCopyBits, &_nSCopyBitsErr, frameworkHandle, "NSCopyBits", "10.0")
	registerFunc(&_nSDottedFrameRect, &_nSDottedFrameRectErr, frameworkHandle, "NSDottedFrameRect", "")
	registerFunc(&_nSDrawButton, &_nSDrawButtonErr, frameworkHandle, "NSDrawButton", "")
	registerFunc(&_nSDrawColorTiledRects, &_nSDrawColorTiledRectsErr, frameworkHandle, "NSDrawColorTiledRects", "")
	registerFunc(&_nSDrawDarkBezel, &_nSDrawDarkBezelErr, frameworkHandle, "NSDrawDarkBezel", "")
	registerFunc(&_nSDrawGrayBezel, &_nSDrawGrayBezelErr, frameworkHandle, "NSDrawGrayBezel", "")
	registerFunc(&_nSDrawGroove, &_nSDrawGrooveErr, frameworkHandle, "NSDrawGroove", "")
	registerFunc(&_nSDrawLightBezel, &_nSDrawLightBezelErr, frameworkHandle, "NSDrawLightBezel", "")
	registerFunc(&_nSDrawTiledRects, &_nSDrawTiledRectsErr, frameworkHandle, "NSDrawTiledRects", "")
	registerFunc(&_nSDrawWhiteBezel, &_nSDrawWhiteBezelErr, frameworkHandle, "NSDrawWhiteBezel", "")
	registerFunc(&_nSDrawWindowBackground, &_nSDrawWindowBackgroundErr, frameworkHandle, "NSDrawWindowBackground", "")
	registerFunc(&_nSEraseRect, &_nSEraseRectErr, frameworkHandle, "NSEraseRect", "")
	registerFunc(&_nSFrameRect, &_nSFrameRectErr, frameworkHandle, "NSFrameRect", "")
	registerFunc(&_nSFrameRectWithWidth, &_nSFrameRectWithWidthErr, frameworkHandle, "NSFrameRectWithWidth", "")
	registerFunc(&_nSFrameRectWithWidthUsingOperation, &_nSFrameRectWithWidthUsingOperationErr, frameworkHandle, "NSFrameRectWithWidthUsingOperation", "")
	registerFunc(&_nSHighlightRect, &_nSHighlightRectErr, frameworkHandle, "NSHighlightRect", "10.0")
	registerFunc(&_nSRectClip, &_nSRectClipErr, frameworkHandle, "NSRectClip", "")
	registerFunc(&_nSRectFill, &_nSRectFillErr, frameworkHandle, "NSRectFill", "")
	registerFunc(&_nSRectFillUsingOperation, &_nSRectFillUsingOperationErr, frameworkHandle, "NSRectFillUsingOperation", "")
}
