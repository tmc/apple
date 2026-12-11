//go:build darwin && arm64

// Code generated from Apple documentation for CoreGraphics. DO NOT EDIT.

package coregraphics

import (
	"math"
	"runtime"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/internal/appleffi"
)

var _cGContextAddEllipseInRectSymbol uintptr
var _cGContextAddEllipseInRectErr error

// TryCGContextAddEllipseInRect is like [CGContextAddEllipseInRect] but returns an error
// instead of panicking if CGContextAddEllipseInRect is unavailable at run time.
func TryCGContextAddEllipseInRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextAddEllipseInRectSymbol == 0 {
		return symbolCallError("CGContextAddEllipseInRect", "10.4", _cGContextAddEllipseInRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_cGContextAddEllipseInRectSymbol, 5, &_args, 0x1e)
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

var _cGContextAddRectSymbol uintptr
var _cGContextAddRectErr error

// TryCGContextAddRect is like [CGContextAddRect] but returns an error
// instead of panicking if CGContextAddRect is unavailable at run time.
func TryCGContextAddRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextAddRectSymbol == 0 {
		return symbolCallError("CGContextAddRect", "10.0", _cGContextAddRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_cGContextAddRectSymbol, 5, &_args, 0x1e)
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

var _cGContextBeginTransparencyLayerWithRectSymbol uintptr
var _cGContextBeginTransparencyLayerWithRectErr error

// TryCGContextBeginTransparencyLayerWithRect is like [CGContextBeginTransparencyLayerWithRect] but returns an error
// instead of panicking if CGContextBeginTransparencyLayerWithRect is unavailable at run time.
func TryCGContextBeginTransparencyLayerWithRect(c CGContextRef, rect corefoundation.CGRect, auxInfo corefoundation.CFDictionaryRef) error {
	if _cGContextBeginTransparencyLayerWithRectSymbol == 0 {
		return symbolCallError("CGContextBeginTransparencyLayerWithRect", "10.5", _cGContextBeginTransparencyLayerWithRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_args[5] = uintptr(auxInfo)
	appleffi.Call(_cGContextBeginTransparencyLayerWithRectSymbol, 6, &_args, 0x1e)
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

var _cGContextClearRectSymbol uintptr
var _cGContextClearRectErr error

// TryCGContextClearRect is like [CGContextClearRect] but returns an error
// instead of panicking if CGContextClearRect is unavailable at run time.
func TryCGContextClearRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextClearRectSymbol == 0 {
		return symbolCallError("CGContextClearRect", "10.0", _cGContextClearRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_cGContextClearRectSymbol, 5, &_args, 0x1e)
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

var _cGContextClipToMaskSymbol uintptr
var _cGContextClipToMaskErr error

// TryCGContextClipToMask is like [CGContextClipToMask] but returns an error
// instead of panicking if CGContextClipToMask is unavailable at run time.
func TryCGContextClipToMask(c CGContextRef, rect corefoundation.CGRect, mask CGImageRef) error {
	if _cGContextClipToMaskSymbol == 0 {
		return symbolCallError("CGContextClipToMask", "10.4", _cGContextClipToMaskErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_args[5] = uintptr(mask)
	appleffi.Call(_cGContextClipToMaskSymbol, 6, &_args, 0x1e)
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

var _cGContextClipToRectSymbol uintptr
var _cGContextClipToRectErr error

// TryCGContextClipToRect is like [CGContextClipToRect] but returns an error
// instead of panicking if CGContextClipToRect is unavailable at run time.
func TryCGContextClipToRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextClipToRectSymbol == 0 {
		return symbolCallError("CGContextClipToRect", "10.0", _cGContextClipToRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_cGContextClipToRectSymbol, 5, &_args, 0x1e)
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

var _cGContextConvertRectToDeviceSpaceSymbol uintptr
var _cGContextConvertRectToDeviceSpaceErr error

// TryCGContextConvertRectToDeviceSpace is like [CGContextConvertRectToDeviceSpace] but returns an error
// instead of panicking if CGContextConvertRectToDeviceSpace is unavailable at run time.
func TryCGContextConvertRectToDeviceSpace(c CGContextRef, rect corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _cGContextConvertRectToDeviceSpaceSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGContextConvertRectToDeviceSpace", "10.4", _cGContextConvertRectToDeviceSpaceErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGContextConvertRectToDeviceSpaceSymbol, 5, &_args, 0x1e)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGContextConvertRectToUserSpaceSymbol uintptr
var _cGContextConvertRectToUserSpaceErr error

// TryCGContextConvertRectToUserSpace is like [CGContextConvertRectToUserSpace] but returns an error
// instead of panicking if CGContextConvertRectToUserSpace is unavailable at run time.
func TryCGContextConvertRectToUserSpace(c CGContextRef, rect corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _cGContextConvertRectToUserSpaceSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGContextConvertRectToUserSpace", "10.4", _cGContextConvertRectToUserSpaceErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGContextConvertRectToUserSpaceSymbol, 5, &_args, 0x1e)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGContextDrawImageSymbol uintptr
var _cGContextDrawImageErr error

// TryCGContextDrawImage is like [CGContextDrawImage] but returns an error
// instead of panicking if CGContextDrawImage is unavailable at run time.
func TryCGContextDrawImage(c CGContextRef, rect corefoundation.CGRect, image CGImageRef) error {
	if _cGContextDrawImageSymbol == 0 {
		return symbolCallError("CGContextDrawImage", "10.0", _cGContextDrawImageErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_args[5] = uintptr(image)
	appleffi.Call(_cGContextDrawImageSymbol, 6, &_args, 0x1e)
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

var _cGContextDrawImageApplyingToneMappingSymbol uintptr
var _cGContextDrawImageApplyingToneMappingErr error

// TryCGContextDrawImageApplyingToneMapping is like [CGContextDrawImageApplyingToneMapping] but returns an error
// instead of panicking if CGContextDrawImageApplyingToneMapping is unavailable at run time.
func TryCGContextDrawImageApplyingToneMapping(c CGContextRef, r corefoundation.CGRect, image CGImageRef, method CGToneMapping, options corefoundation.CFDictionaryRef) (bool, error) {
	if _cGContextDrawImageApplyingToneMappingSymbol == 0 {
		return false, symbolCallError("CGContextDrawImageApplyingToneMapping", "15.0", _cGContextDrawImageApplyingToneMappingErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&r))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_args[5] = uintptr(image)
	_args[6] = uintptr(method)
	_args[7] = uintptr(options)
	_r1, _, _ := appleffi.Call(_cGContextDrawImageApplyingToneMappingSymbol, 8, &_args, 0x1e)
	return byte(_r1) != 0, nil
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

var _cGContextDrawLayerInRectSymbol uintptr
var _cGContextDrawLayerInRectErr error

// TryCGContextDrawLayerInRect is like [CGContextDrawLayerInRect] but returns an error
// instead of panicking if CGContextDrawLayerInRect is unavailable at run time.
func TryCGContextDrawLayerInRect(context CGContextRef, rect corefoundation.CGRect, layer CGLayerRef) error {
	if _cGContextDrawLayerInRectSymbol == 0 {
		return symbolCallError("CGContextDrawLayerInRect", "10.4", _cGContextDrawLayerInRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(context)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_args[5] = uintptr(layer)
	appleffi.Call(_cGContextDrawLayerInRectSymbol, 6, &_args, 0x1e)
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

var _cGContextDrawPDFDocumentSymbol uintptr
var _cGContextDrawPDFDocumentErr error

// TryCGContextDrawPDFDocument is like [CGContextDrawPDFDocument] but returns an error
// instead of panicking if CGContextDrawPDFDocument is unavailable at run time.
func TryCGContextDrawPDFDocument(c CGContextRef, rect corefoundation.CGRect, document CGPDFDocumentRef, page int32) error {
	if _cGContextDrawPDFDocumentSymbol == 0 {
		return symbolCallError("CGContextDrawPDFDocument", "10.0", _cGContextDrawPDFDocumentErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_args[5] = uintptr(document)
	_args[6] = uintptr(page)
	appleffi.Call(_cGContextDrawPDFDocumentSymbol, 7, &_args, 0x1e)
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

var _cGContextDrawTiledImageSymbol uintptr
var _cGContextDrawTiledImageErr error

// TryCGContextDrawTiledImage is like [CGContextDrawTiledImage] but returns an error
// instead of panicking if CGContextDrawTiledImage is unavailable at run time.
func TryCGContextDrawTiledImage(c CGContextRef, rect corefoundation.CGRect, image CGImageRef) error {
	if _cGContextDrawTiledImageSymbol == 0 {
		return symbolCallError("CGContextDrawTiledImage", "10.5", _cGContextDrawTiledImageErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_args[5] = uintptr(image)
	appleffi.Call(_cGContextDrawTiledImageSymbol, 6, &_args, 0x1e)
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

var _cGContextFillEllipseInRectSymbol uintptr
var _cGContextFillEllipseInRectErr error

// TryCGContextFillEllipseInRect is like [CGContextFillEllipseInRect] but returns an error
// instead of panicking if CGContextFillEllipseInRect is unavailable at run time.
func TryCGContextFillEllipseInRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextFillEllipseInRectSymbol == 0 {
		return symbolCallError("CGContextFillEllipseInRect", "10.4", _cGContextFillEllipseInRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_cGContextFillEllipseInRectSymbol, 5, &_args, 0x1e)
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

var _cGContextFillRectSymbol uintptr
var _cGContextFillRectErr error

// TryCGContextFillRect is like [CGContextFillRect] but returns an error
// instead of panicking if CGContextFillRect is unavailable at run time.
func TryCGContextFillRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextFillRectSymbol == 0 {
		return symbolCallError("CGContextFillRect", "10.0", _cGContextFillRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_cGContextFillRectSymbol, 5, &_args, 0x1e)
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

var _cGContextGetClipBoundingBoxSymbol uintptr
var _cGContextGetClipBoundingBoxErr error

// TryCGContextGetClipBoundingBox is like [CGContextGetClipBoundingBox] but returns an error
// instead of panicking if CGContextGetClipBoundingBox is unavailable at run time.
func TryCGContextGetClipBoundingBox(c CGContextRef) (corefoundation.CGRect, error) {
	if _cGContextGetClipBoundingBoxSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGContextGetClipBoundingBox", "10.3", _cGContextGetClipBoundingBoxErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGContextGetClipBoundingBoxSymbol, 1, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGContextGetPathBoundingBoxSymbol uintptr
var _cGContextGetPathBoundingBoxErr error

// TryCGContextGetPathBoundingBox is like [CGContextGetPathBoundingBox] but returns an error
// instead of panicking if CGContextGetPathBoundingBox is unavailable at run time.
func TryCGContextGetPathBoundingBox(c CGContextRef) (corefoundation.CGRect, error) {
	if _cGContextGetPathBoundingBoxSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGContextGetPathBoundingBox", "10.0", _cGContextGetPathBoundingBoxErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGContextGetPathBoundingBoxSymbol, 1, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGContextStrokeEllipseInRectSymbol uintptr
var _cGContextStrokeEllipseInRectErr error

// TryCGContextStrokeEllipseInRect is like [CGContextStrokeEllipseInRect] but returns an error
// instead of panicking if CGContextStrokeEllipseInRect is unavailable at run time.
func TryCGContextStrokeEllipseInRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextStrokeEllipseInRectSymbol == 0 {
		return symbolCallError("CGContextStrokeEllipseInRect", "10.4", _cGContextStrokeEllipseInRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_cGContextStrokeEllipseInRectSymbol, 5, &_args, 0x1e)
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

var _cGContextStrokeRectSymbol uintptr
var _cGContextStrokeRectErr error

// TryCGContextStrokeRect is like [CGContextStrokeRect] but returns an error
// instead of panicking if CGContextStrokeRect is unavailable at run time.
func TryCGContextStrokeRect(c CGContextRef, rect corefoundation.CGRect) error {
	if _cGContextStrokeRectSymbol == 0 {
		return symbolCallError("CGContextStrokeRect", "10.0", _cGContextStrokeRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_cGContextStrokeRectSymbol, 5, &_args, 0x1e)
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

var _cGContextStrokeRectWithWidthSymbol uintptr
var _cGContextStrokeRectWithWidthErr error

// TryCGContextStrokeRectWithWidth is like [CGContextStrokeRectWithWidth] but returns an error
// instead of panicking if CGContextStrokeRectWithWidth is unavailable at run time.
func TryCGContextStrokeRectWithWidth(c CGContextRef, rect corefoundation.CGRect, width float64) error {
	if _cGContextStrokeRectWithWidthSymbol == 0 {
		return symbolCallError("CGContextStrokeRectWithWidth", "10.0", _cGContextStrokeRectWithWidthErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(c)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_args[5] = uintptr(math.Float64bits(width))
	appleffi.Call(_cGContextStrokeRectWithWidthSymbol, 6, &_args, 0x3e)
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

var _cGDisplayBoundsSymbol uintptr
var _cGDisplayBoundsErr error

// TryCGDisplayBounds is like [CGDisplayBounds] but returns an error
// instead of panicking if CGDisplayBounds is unavailable at run time.
func TryCGDisplayBounds(display CGDirectDisplayID) (corefoundation.CGRect, error) {
	if _cGDisplayBoundsSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGDisplayBounds", "10.0", _cGDisplayBoundsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(display)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGDisplayBoundsSymbol, 1, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGDisplayCreateImageForRectSymbol uintptr
var _cGDisplayCreateImageForRectErr error

// TryCGDisplayCreateImageForRect is like [CGDisplayCreateImageForRect] but returns an error
// instead of panicking if CGDisplayCreateImageForRect is unavailable at run time.
func TryCGDisplayCreateImageForRect(display CGDirectDisplayID, rect corefoundation.CGRect) (CGImageRef, error) {
	if _cGDisplayCreateImageForRectSymbol == 0 {
		return *new(CGImageRef), symbolCallError("CGDisplayCreateImageForRect", "10.6", _cGDisplayCreateImageForRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(display)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_r1, _, _ := appleffi.Call(_cGDisplayCreateImageForRectSymbol, 5, &_args, 0x1e)
	return CGImageRef(_r1), nil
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

var _cGFontGetFontBBoxSymbol uintptr
var _cGFontGetFontBBoxErr error

// TryCGFontGetFontBBox is like [CGFontGetFontBBox] but returns an error
// instead of panicking if CGFontGetFontBBox is unavailable at run time.
func TryCGFontGetFontBBox(font CGFontRef) (corefoundation.CGRect, error) {
	if _cGFontGetFontBBoxSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGFontGetFontBBox", "10.5", _cGFontGetFontBBoxErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(font)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGFontGetFontBBoxSymbol, 1, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGGetDisplaysWithRectSymbol uintptr
var _cGGetDisplaysWithRectErr error

// TryCGGetDisplaysWithRect is like [CGGetDisplaysWithRect] but returns an error
// instead of panicking if CGGetDisplaysWithRect is unavailable at run time.
func TryCGGetDisplaysWithRect(rect corefoundation.CGRect, maxDisplays uint32, displays *CGDirectDisplayID, matchingDisplayCount *uint32) (CGError, error) {
	if _cGGetDisplaysWithRectSymbol == 0 {
		return *new(CGError), symbolCallError("CGGetDisplaysWithRect", "10.0", _cGGetDisplaysWithRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if displays != nil {
		_pinner.Pin(displays)
	}
	if matchingDisplayCount != nil {
		_pinner.Pin(matchingDisplayCount)
	}
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = uintptr(maxDisplays)
	_args[5] = uintptr(unsafe.Pointer(displays))
	_args[6] = uintptr(unsafe.Pointer(matchingDisplayCount))
	_r1, _, _ := appleffi.Call(_cGGetDisplaysWithRectSymbol, 7, &_args, 0xf)
	return CGError(_r1), nil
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

var _cGImageCreateWithImageInRectSymbol uintptr
var _cGImageCreateWithImageInRectErr error

// TryCGImageCreateWithImageInRect is like [CGImageCreateWithImageInRect] but returns an error
// instead of panicking if CGImageCreateWithImageInRect is unavailable at run time.
func TryCGImageCreateWithImageInRect(image CGImageRef, rect corefoundation.CGRect) (CGImageRef, error) {
	if _cGImageCreateWithImageInRectSymbol == 0 {
		return *new(CGImageRef), symbolCallError("CGImageCreateWithImageInRect", "10.4", _cGImageCreateWithImageInRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(image)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_r1, _, _ := appleffi.Call(_cGImageCreateWithImageInRectSymbol, 5, &_args, 0x1e)
	return CGImageRef(_r1), nil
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

var _cGPDFContextSetDestinationForRectSymbol uintptr
var _cGPDFContextSetDestinationForRectErr error

// TryCGPDFContextSetDestinationForRect is like [CGPDFContextSetDestinationForRect] but returns an error
// instead of panicking if CGPDFContextSetDestinationForRect is unavailable at run time.
func TryCGPDFContextSetDestinationForRect(context CGContextRef, name corefoundation.CFStringRef, rect corefoundation.CGRect) error {
	if _cGPDFContextSetDestinationForRectSymbol == 0 {
		return symbolCallError("CGPDFContextSetDestinationForRect", "10.4", _cGPDFContextSetDestinationForRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(context)
	_args[1] = uintptr(name)
	_hfa2 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[2] = uintptr(math.Float64bits(_hfa2[0]))
	_args[3] = uintptr(math.Float64bits(_hfa2[1]))
	_args[4] = uintptr(math.Float64bits(_hfa2[2]))
	_args[5] = uintptr(math.Float64bits(_hfa2[3]))
	appleffi.Call(_cGPDFContextSetDestinationForRectSymbol, 6, &_args, 0x3c)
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

var _cGPDFContextSetURLForRectSymbol uintptr
var _cGPDFContextSetURLForRectErr error

// TryCGPDFContextSetURLForRect is like [CGPDFContextSetURLForRect] but returns an error
// instead of panicking if CGPDFContextSetURLForRect is unavailable at run time.
func TryCGPDFContextSetURLForRect(context CGContextRef, url corefoundation.CFURLRef, rect corefoundation.CGRect) error {
	if _cGPDFContextSetURLForRectSymbol == 0 {
		return symbolCallError("CGPDFContextSetURLForRect", "10.4", _cGPDFContextSetURLForRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(context)
	_args[1] = uintptr(url)
	_hfa2 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[2] = uintptr(math.Float64bits(_hfa2[0]))
	_args[3] = uintptr(math.Float64bits(_hfa2[1]))
	_args[4] = uintptr(math.Float64bits(_hfa2[2]))
	_args[5] = uintptr(math.Float64bits(_hfa2[3]))
	appleffi.Call(_cGPDFContextSetURLForRectSymbol, 6, &_args, 0x3c)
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

var _cGPDFDocumentGetArtBoxSymbol uintptr
var _cGPDFDocumentGetArtBoxErr error

// TryCGPDFDocumentGetArtBox is like [CGPDFDocumentGetArtBox] but returns an error
// instead of panicking if CGPDFDocumentGetArtBox is unavailable at run time.
func TryCGPDFDocumentGetArtBox(document CGPDFDocumentRef, page int32) (corefoundation.CGRect, error) {
	if _cGPDFDocumentGetArtBoxSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGPDFDocumentGetArtBox", "10.0", _cGPDFDocumentGetArtBoxErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(document)
	_args[1] = uintptr(page)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGPDFDocumentGetArtBoxSymbol, 2, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGPDFDocumentGetBleedBoxSymbol uintptr
var _cGPDFDocumentGetBleedBoxErr error

// TryCGPDFDocumentGetBleedBox is like [CGPDFDocumentGetBleedBox] but returns an error
// instead of panicking if CGPDFDocumentGetBleedBox is unavailable at run time.
func TryCGPDFDocumentGetBleedBox(document CGPDFDocumentRef, page int32) (corefoundation.CGRect, error) {
	if _cGPDFDocumentGetBleedBoxSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGPDFDocumentGetBleedBox", "10.0", _cGPDFDocumentGetBleedBoxErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(document)
	_args[1] = uintptr(page)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGPDFDocumentGetBleedBoxSymbol, 2, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGPDFDocumentGetCropBoxSymbol uintptr
var _cGPDFDocumentGetCropBoxErr error

// TryCGPDFDocumentGetCropBox is like [CGPDFDocumentGetCropBox] but returns an error
// instead of panicking if CGPDFDocumentGetCropBox is unavailable at run time.
func TryCGPDFDocumentGetCropBox(document CGPDFDocumentRef, page int32) (corefoundation.CGRect, error) {
	if _cGPDFDocumentGetCropBoxSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGPDFDocumentGetCropBox", "10.0", _cGPDFDocumentGetCropBoxErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(document)
	_args[1] = uintptr(page)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGPDFDocumentGetCropBoxSymbol, 2, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGPDFDocumentGetMediaBoxSymbol uintptr
var _cGPDFDocumentGetMediaBoxErr error

// TryCGPDFDocumentGetMediaBox is like [CGPDFDocumentGetMediaBox] but returns an error
// instead of panicking if CGPDFDocumentGetMediaBox is unavailable at run time.
func TryCGPDFDocumentGetMediaBox(document CGPDFDocumentRef, page int32) (corefoundation.CGRect, error) {
	if _cGPDFDocumentGetMediaBoxSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGPDFDocumentGetMediaBox", "10.0", _cGPDFDocumentGetMediaBoxErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(document)
	_args[1] = uintptr(page)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGPDFDocumentGetMediaBoxSymbol, 2, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGPDFDocumentGetTrimBoxSymbol uintptr
var _cGPDFDocumentGetTrimBoxErr error

// TryCGPDFDocumentGetTrimBox is like [CGPDFDocumentGetTrimBox] but returns an error
// instead of panicking if CGPDFDocumentGetTrimBox is unavailable at run time.
func TryCGPDFDocumentGetTrimBox(document CGPDFDocumentRef, page int32) (corefoundation.CGRect, error) {
	if _cGPDFDocumentGetTrimBoxSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGPDFDocumentGetTrimBox", "10.0", _cGPDFDocumentGetTrimBoxErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(document)
	_args[1] = uintptr(page)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGPDFDocumentGetTrimBoxSymbol, 2, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGPDFPageGetBoxRectSymbol uintptr
var _cGPDFPageGetBoxRectErr error

// TryCGPDFPageGetBoxRect is like [CGPDFPageGetBoxRect] but returns an error
// instead of panicking if CGPDFPageGetBoxRect is unavailable at run time.
func TryCGPDFPageGetBoxRect(page CGPDFPageRef, box CGPDFBox) (corefoundation.CGRect, error) {
	if _cGPDFPageGetBoxRectSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGPDFPageGetBoxRect", "10.3", _cGPDFPageGetBoxRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(page)
	_args[1] = uintptr(box)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGPDFPageGetBoxRectSymbol, 2, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGPathAddEllipseInRectSymbol uintptr
var _cGPathAddEllipseInRectErr error

// TryCGPathAddEllipseInRect is like [CGPathAddEllipseInRect] but returns an error
// instead of panicking if CGPathAddEllipseInRect is unavailable at run time.
func TryCGPathAddEllipseInRect(path CGMutablePathRef, m *corefoundation.CGAffineTransform, rect corefoundation.CGRect) error {
	if _cGPathAddEllipseInRectSymbol == 0 {
		return symbolCallError("CGPathAddEllipseInRect", "10.4", _cGPathAddEllipseInRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if m != nil {
		_pinner.Pin(m)
	}
	_args[0] = uintptr(path)
	_args[1] = uintptr(unsafe.Pointer(m))
	_hfa2 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[2] = uintptr(math.Float64bits(_hfa2[0]))
	_args[3] = uintptr(math.Float64bits(_hfa2[1]))
	_args[4] = uintptr(math.Float64bits(_hfa2[2]))
	_args[5] = uintptr(math.Float64bits(_hfa2[3]))
	appleffi.Call(_cGPathAddEllipseInRectSymbol, 6, &_args, 0x3c)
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

var _cGPathAddRectSymbol uintptr
var _cGPathAddRectErr error

// TryCGPathAddRect is like [CGPathAddRect] but returns an error
// instead of panicking if CGPathAddRect is unavailable at run time.
func TryCGPathAddRect(path CGMutablePathRef, m *corefoundation.CGAffineTransform, rect corefoundation.CGRect) error {
	if _cGPathAddRectSymbol == 0 {
		return symbolCallError("CGPathAddRect", "10.2", _cGPathAddRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if m != nil {
		_pinner.Pin(m)
	}
	_args[0] = uintptr(path)
	_args[1] = uintptr(unsafe.Pointer(m))
	_hfa2 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[2] = uintptr(math.Float64bits(_hfa2[0]))
	_args[3] = uintptr(math.Float64bits(_hfa2[1]))
	_args[4] = uintptr(math.Float64bits(_hfa2[2]))
	_args[5] = uintptr(math.Float64bits(_hfa2[3]))
	appleffi.Call(_cGPathAddRectSymbol, 6, &_args, 0x3c)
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

var _cGPathAddRoundedRectSymbol uintptr
var _cGPathAddRoundedRectErr error

// TryCGPathAddRoundedRect is like [CGPathAddRoundedRect] but returns an error
// instead of panicking if CGPathAddRoundedRect is unavailable at run time.
func TryCGPathAddRoundedRect(path CGMutablePathRef, transform *corefoundation.CGAffineTransform, rect corefoundation.CGRect, cornerWidth float64, cornerHeight float64) error {
	if _cGPathAddRoundedRectSymbol == 0 {
		return symbolCallError("CGPathAddRoundedRect", "10.9", _cGPathAddRoundedRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if transform != nil {
		_pinner.Pin(transform)
	}
	_args[0] = uintptr(path)
	_args[1] = uintptr(unsafe.Pointer(transform))
	_hfa2 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[2] = uintptr(math.Float64bits(_hfa2[0]))
	_args[3] = uintptr(math.Float64bits(_hfa2[1]))
	_args[4] = uintptr(math.Float64bits(_hfa2[2]))
	_args[5] = uintptr(math.Float64bits(_hfa2[3]))
	_args[6] = uintptr(math.Float64bits(cornerWidth))
	_args[7] = uintptr(math.Float64bits(cornerHeight))
	appleffi.Call(_cGPathAddRoundedRectSymbol, 8, &_args, 0xfc)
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

var _cGPathCreateWithEllipseInRectSymbol uintptr
var _cGPathCreateWithEllipseInRectErr error

// TryCGPathCreateWithEllipseInRect is like [CGPathCreateWithEllipseInRect] but returns an error
// instead of panicking if CGPathCreateWithEllipseInRect is unavailable at run time.
func TryCGPathCreateWithEllipseInRect(rect corefoundation.CGRect, transform *corefoundation.CGAffineTransform) (CGPathRef, error) {
	if _cGPathCreateWithEllipseInRectSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateWithEllipseInRect", "10.7", _cGPathCreateWithEllipseInRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if transform != nil {
		_pinner.Pin(transform)
	}
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = uintptr(unsafe.Pointer(transform))
	_r1, _, _ := appleffi.Call(_cGPathCreateWithEllipseInRectSymbol, 5, &_args, 0xf)
	return CGPathRef(_r1), nil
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

var _cGPathCreateWithRectSymbol uintptr
var _cGPathCreateWithRectErr error

// TryCGPathCreateWithRect is like [CGPathCreateWithRect] but returns an error
// instead of panicking if CGPathCreateWithRect is unavailable at run time.
func TryCGPathCreateWithRect(rect corefoundation.CGRect, transform *corefoundation.CGAffineTransform) (CGPathRef, error) {
	if _cGPathCreateWithRectSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateWithRect", "10.5", _cGPathCreateWithRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if transform != nil {
		_pinner.Pin(transform)
	}
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = uintptr(unsafe.Pointer(transform))
	_r1, _, _ := appleffi.Call(_cGPathCreateWithRectSymbol, 5, &_args, 0xf)
	return CGPathRef(_r1), nil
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

var _cGPathCreateWithRoundedRectSymbol uintptr
var _cGPathCreateWithRoundedRectErr error

// TryCGPathCreateWithRoundedRect is like [CGPathCreateWithRoundedRect] but returns an error
// instead of panicking if CGPathCreateWithRoundedRect is unavailable at run time.
func TryCGPathCreateWithRoundedRect(rect corefoundation.CGRect, cornerWidth float64, cornerHeight float64, transform *corefoundation.CGAffineTransform) (CGPathRef, error) {
	if _cGPathCreateWithRoundedRectSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateWithRoundedRect", "10.9", _cGPathCreateWithRoundedRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if transform != nil {
		_pinner.Pin(transform)
	}
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = uintptr(math.Float64bits(cornerWidth))
	_args[5] = uintptr(math.Float64bits(cornerHeight))
	_args[6] = uintptr(unsafe.Pointer(transform))
	_r1, _, _ := appleffi.Call(_cGPathCreateWithRoundedRectSymbol, 7, &_args, 0x3f)
	return CGPathRef(_r1), nil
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

var _cGPathGetBoundingBoxSymbol uintptr
var _cGPathGetBoundingBoxErr error

// TryCGPathGetBoundingBox is like [CGPathGetBoundingBox] but returns an error
// instead of panicking if CGPathGetBoundingBox is unavailable at run time.
func TryCGPathGetBoundingBox(path CGPathRef) (corefoundation.CGRect, error) {
	if _cGPathGetBoundingBoxSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGPathGetBoundingBox", "10.2", _cGPathGetBoundingBoxErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(path)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGPathGetBoundingBoxSymbol, 1, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGPathGetPathBoundingBoxSymbol uintptr
var _cGPathGetPathBoundingBoxErr error

// TryCGPathGetPathBoundingBox is like [CGPathGetPathBoundingBox] but returns an error
// instead of panicking if CGPathGetPathBoundingBox is unavailable at run time.
func TryCGPathGetPathBoundingBox(path CGPathRef) (corefoundation.CGRect, error) {
	if _cGPathGetPathBoundingBoxSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGPathGetPathBoundingBox", "10.6", _cGPathGetPathBoundingBoxErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(path)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGPathGetPathBoundingBoxSymbol, 1, &_args, 0)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGRectContainsPointSymbol uintptr
var _cGRectContainsPointErr error

// TryCGRectContainsPoint is like [CGRectContainsPoint] but returns an error
// instead of panicking if CGRectContainsPoint is unavailable at run time.
func TryCGRectContainsPoint(rect corefoundation.CGRect, point corefoundation.CGPoint) (bool, error) {
	if _cGRectContainsPointSymbol == 0 {
		return false, symbolCallError("CGRectContainsPoint", "10.0", _cGRectContainsPointErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[2]float64)(unsafe.Pointer(&point))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_r1, _, _ := appleffi.Call(_cGRectContainsPointSymbol, 6, &_args, 0x3f)
	return byte(_r1) != 0, nil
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

var _cGRectContainsRectSymbol uintptr
var _cGRectContainsRectErr error

// TryCGRectContainsRect is like [CGRectContainsRect] but returns an error
// instead of panicking if CGRectContainsRect is unavailable at run time.
func TryCGRectContainsRect(rect1 corefoundation.CGRect, rect2 corefoundation.CGRect) (bool, error) {
	if _cGRectContainsRectSymbol == 0 {
		return false, symbolCallError("CGRectContainsRect", "10.0", _cGRectContainsRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect1))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect2))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	_r1, _, _ := appleffi.Call(_cGRectContainsRectSymbol, 8, &_args, 0xff)
	return byte(_r1) != 0, nil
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

var _cGRectCreateDictionaryRepresentationSymbol uintptr
var _cGRectCreateDictionaryRepresentationErr error

// TryCGRectCreateDictionaryRepresentation is like [CGRectCreateDictionaryRepresentation] but returns an error
// instead of panicking if CGRectCreateDictionaryRepresentation is unavailable at run time.
func TryCGRectCreateDictionaryRepresentation(arg0 corefoundation.CGRect) (corefoundation.CFDictionaryRef, error) {
	if _cGRectCreateDictionaryRepresentationSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CGRectCreateDictionaryRepresentation", "10.5", _cGRectCreateDictionaryRepresentationErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&arg0))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_r1, _, _ := appleffi.Call(_cGRectCreateDictionaryRepresentationSymbol, 4, &_args, 0xf)
	return corefoundation.CFDictionaryRef(_r1), nil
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

var _cGRectDivideSymbol uintptr
var _cGRectDivideErr error

// TryCGRectDivide is like [CGRectDivide] but returns an error
// instead of panicking if CGRectDivide is unavailable at run time.
func TryCGRectDivide(rect corefoundation.CGRect, slice *corefoundation.CGRect, remainder *corefoundation.CGRect, amount float64, edge CGRectEdge) error {
	if _cGRectDivideSymbol == 0 {
		return symbolCallError("CGRectDivide", "10.0", _cGRectDivideErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if slice != nil {
		_pinner.Pin(slice)
	}
	if remainder != nil {
		_pinner.Pin(remainder)
	}
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = uintptr(unsafe.Pointer(slice))
	_args[5] = uintptr(unsafe.Pointer(remainder))
	_args[6] = uintptr(math.Float64bits(amount))
	_args[7] = uintptr(edge)
	appleffi.Call(_cGRectDivideSymbol, 8, &_args, 0x4f)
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

var _cGRectEqualToRectSymbol uintptr
var _cGRectEqualToRectErr error

// TryCGRectEqualToRect is like [CGRectEqualToRect] but returns an error
// instead of panicking if CGRectEqualToRect is unavailable at run time.
func TryCGRectEqualToRect(rect1 corefoundation.CGRect, rect2 corefoundation.CGRect) (bool, error) {
	if _cGRectEqualToRectSymbol == 0 {
		return false, symbolCallError("CGRectEqualToRect", "10.0", _cGRectEqualToRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect1))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect2))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	_r1, _, _ := appleffi.Call(_cGRectEqualToRectSymbol, 8, &_args, 0xff)
	return byte(_r1) != 0, nil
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

var _cGRectGetHeightSymbol uintptr
var _cGRectGetHeightErr error

// TryCGRectGetHeight is like [CGRectGetHeight] but returns an error
// instead of panicking if CGRectGetHeight is unavailable at run time.
func TryCGRectGetHeight(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetHeightSymbol == 0 {
		return 0.0, symbolCallError("CGRectGetHeight", "10.0", _cGRectGetHeightErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_, _rf1 := appleffi.CallFloat(_cGRectGetHeightSymbol, 4, &_args, 0xf)
	return math.Float64frombits(uint64(_rf1)), nil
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

var _cGRectGetMaxXSymbol uintptr
var _cGRectGetMaxXErr error

// TryCGRectGetMaxX is like [CGRectGetMaxX] but returns an error
// instead of panicking if CGRectGetMaxX is unavailable at run time.
func TryCGRectGetMaxX(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetMaxXSymbol == 0 {
		return 0.0, symbolCallError("CGRectGetMaxX", "10.0", _cGRectGetMaxXErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_, _rf1 := appleffi.CallFloat(_cGRectGetMaxXSymbol, 4, &_args, 0xf)
	return math.Float64frombits(uint64(_rf1)), nil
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

var _cGRectGetMaxYSymbol uintptr
var _cGRectGetMaxYErr error

// TryCGRectGetMaxY is like [CGRectGetMaxY] but returns an error
// instead of panicking if CGRectGetMaxY is unavailable at run time.
func TryCGRectGetMaxY(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetMaxYSymbol == 0 {
		return 0.0, symbolCallError("CGRectGetMaxY", "10.0", _cGRectGetMaxYErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_, _rf1 := appleffi.CallFloat(_cGRectGetMaxYSymbol, 4, &_args, 0xf)
	return math.Float64frombits(uint64(_rf1)), nil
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

var _cGRectGetMidXSymbol uintptr
var _cGRectGetMidXErr error

// TryCGRectGetMidX is like [CGRectGetMidX] but returns an error
// instead of panicking if CGRectGetMidX is unavailable at run time.
func TryCGRectGetMidX(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetMidXSymbol == 0 {
		return 0.0, symbolCallError("CGRectGetMidX", "10.0", _cGRectGetMidXErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_, _rf1 := appleffi.CallFloat(_cGRectGetMidXSymbol, 4, &_args, 0xf)
	return math.Float64frombits(uint64(_rf1)), nil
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

var _cGRectGetMidYSymbol uintptr
var _cGRectGetMidYErr error

// TryCGRectGetMidY is like [CGRectGetMidY] but returns an error
// instead of panicking if CGRectGetMidY is unavailable at run time.
func TryCGRectGetMidY(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetMidYSymbol == 0 {
		return 0.0, symbolCallError("CGRectGetMidY", "10.0", _cGRectGetMidYErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_, _rf1 := appleffi.CallFloat(_cGRectGetMidYSymbol, 4, &_args, 0xf)
	return math.Float64frombits(uint64(_rf1)), nil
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

var _cGRectGetMinXSymbol uintptr
var _cGRectGetMinXErr error

// TryCGRectGetMinX is like [CGRectGetMinX] but returns an error
// instead of panicking if CGRectGetMinX is unavailable at run time.
func TryCGRectGetMinX(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetMinXSymbol == 0 {
		return 0.0, symbolCallError("CGRectGetMinX", "10.0", _cGRectGetMinXErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_, _rf1 := appleffi.CallFloat(_cGRectGetMinXSymbol, 4, &_args, 0xf)
	return math.Float64frombits(uint64(_rf1)), nil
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

var _cGRectGetMinYSymbol uintptr
var _cGRectGetMinYErr error

// TryCGRectGetMinY is like [CGRectGetMinY] but returns an error
// instead of panicking if CGRectGetMinY is unavailable at run time.
func TryCGRectGetMinY(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetMinYSymbol == 0 {
		return 0.0, symbolCallError("CGRectGetMinY", "10.0", _cGRectGetMinYErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_, _rf1 := appleffi.CallFloat(_cGRectGetMinYSymbol, 4, &_args, 0xf)
	return math.Float64frombits(uint64(_rf1)), nil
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

var _cGRectGetWidthSymbol uintptr
var _cGRectGetWidthErr error

// TryCGRectGetWidth is like [CGRectGetWidth] but returns an error
// instead of panicking if CGRectGetWidth is unavailable at run time.
func TryCGRectGetWidth(rect corefoundation.CGRect) (float64, error) {
	if _cGRectGetWidthSymbol == 0 {
		return 0.0, symbolCallError("CGRectGetWidth", "10.0", _cGRectGetWidthErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_, _rf1 := appleffi.CallFloat(_cGRectGetWidthSymbol, 4, &_args, 0xf)
	return math.Float64frombits(uint64(_rf1)), nil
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

var _cGRectInsetSymbol uintptr
var _cGRectInsetErr error

// TryCGRectInset is like [CGRectInset] but returns an error
// instead of panicking if CGRectInset is unavailable at run time.
func TryCGRectInset(rect corefoundation.CGRect, dx float64, dy float64) (corefoundation.CGRect, error) {
	if _cGRectInsetSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGRectInset", "10.0", _cGRectInsetErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = uintptr(math.Float64bits(dx))
	_args[5] = uintptr(math.Float64bits(dy))
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGRectInsetSymbol, 6, &_args, 0x3f)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGRectIntegralSymbol uintptr
var _cGRectIntegralErr error

// TryCGRectIntegral is like [CGRectIntegral] but returns an error
// instead of panicking if CGRectIntegral is unavailable at run time.
func TryCGRectIntegral(rect corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _cGRectIntegralSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGRectIntegral", "10.0", _cGRectIntegralErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGRectIntegralSymbol, 4, &_args, 0xf)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGRectIntersectionSymbol uintptr
var _cGRectIntersectionErr error

// TryCGRectIntersection is like [CGRectIntersection] but returns an error
// instead of panicking if CGRectIntersection is unavailable at run time.
func TryCGRectIntersection(r1 corefoundation.CGRect, r2 corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _cGRectIntersectionSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGRectIntersection", "10.0", _cGRectIntersectionErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&r1))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&r2))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGRectIntersectionSymbol, 8, &_args, 0xff)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGRectIntersectsRectSymbol uintptr
var _cGRectIntersectsRectErr error

// TryCGRectIntersectsRect is like [CGRectIntersectsRect] but returns an error
// instead of panicking if CGRectIntersectsRect is unavailable at run time.
func TryCGRectIntersectsRect(rect1 corefoundation.CGRect, rect2 corefoundation.CGRect) (bool, error) {
	if _cGRectIntersectsRectSymbol == 0 {
		return false, symbolCallError("CGRectIntersectsRect", "10.0", _cGRectIntersectsRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect1))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&rect2))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	_r1, _, _ := appleffi.Call(_cGRectIntersectsRectSymbol, 8, &_args, 0xff)
	return byte(_r1) != 0, nil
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

var _cGRectIsEmptySymbol uintptr
var _cGRectIsEmptyErr error

// TryCGRectIsEmpty is like [CGRectIsEmpty] but returns an error
// instead of panicking if CGRectIsEmpty is unavailable at run time.
func TryCGRectIsEmpty(rect corefoundation.CGRect) (bool, error) {
	if _cGRectIsEmptySymbol == 0 {
		return false, symbolCallError("CGRectIsEmpty", "10.0", _cGRectIsEmptyErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_r1, _, _ := appleffi.Call(_cGRectIsEmptySymbol, 4, &_args, 0xf)
	return byte(_r1) != 0, nil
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

var _cGRectIsInfiniteSymbol uintptr
var _cGRectIsInfiniteErr error

// TryCGRectIsInfinite is like [CGRectIsInfinite] but returns an error
// instead of panicking if CGRectIsInfinite is unavailable at run time.
func TryCGRectIsInfinite(rect corefoundation.CGRect) (bool, error) {
	if _cGRectIsInfiniteSymbol == 0 {
		return false, symbolCallError("CGRectIsInfinite", "10.4", _cGRectIsInfiniteErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_r1, _, _ := appleffi.Call(_cGRectIsInfiniteSymbol, 4, &_args, 0xf)
	return byte(_r1) != 0, nil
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

var _cGRectIsNullSymbol uintptr
var _cGRectIsNullErr error

// TryCGRectIsNull is like [CGRectIsNull] but returns an error
// instead of panicking if CGRectIsNull is unavailable at run time.
func TryCGRectIsNull(rect corefoundation.CGRect) (bool, error) {
	if _cGRectIsNullSymbol == 0 {
		return false, symbolCallError("CGRectIsNull", "10.0", _cGRectIsNullErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_r1, _, _ := appleffi.Call(_cGRectIsNullSymbol, 4, &_args, 0xf)
	return byte(_r1) != 0, nil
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

var _cGRectOffsetSymbol uintptr
var _cGRectOffsetErr error

// TryCGRectOffset is like [CGRectOffset] but returns an error
// instead of panicking if CGRectOffset is unavailable at run time.
func TryCGRectOffset(rect corefoundation.CGRect, dx float64, dy float64) (corefoundation.CGRect, error) {
	if _cGRectOffsetSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGRectOffset", "10.0", _cGRectOffsetErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = uintptr(math.Float64bits(dx))
	_args[5] = uintptr(math.Float64bits(dy))
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGRectOffsetSymbol, 6, &_args, 0x3f)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGRectStandardizeSymbol uintptr
var _cGRectStandardizeErr error

// TryCGRectStandardize is like [CGRectStandardize] but returns an error
// instead of panicking if CGRectStandardize is unavailable at run time.
func TryCGRectStandardize(rect corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _cGRectStandardizeSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGRectStandardize", "10.0", _cGRectStandardizeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGRectStandardizeSymbol, 4, &_args, 0xf)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGRectUnionSymbol uintptr
var _cGRectUnionErr error

// TryCGRectUnion is like [CGRectUnion] but returns an error
// instead of panicking if CGRectUnion is unavailable at run time.
func TryCGRectUnion(r1 corefoundation.CGRect, r2 corefoundation.CGRect) (corefoundation.CGRect, error) {
	if _cGRectUnionSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("CGRectUnion", "10.0", _cGRectUnionErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&r1))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&r2))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_cGRectUnionSymbol, 8, &_args, 0xff)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _cGSetDisplayTransferByFormulaSymbol uintptr
var _cGSetDisplayTransferByFormulaErr error

// TryCGSetDisplayTransferByFormula is like [CGSetDisplayTransferByFormula] but returns an error
// instead of panicking if CGSetDisplayTransferByFormula is unavailable at run time.
func TryCGSetDisplayTransferByFormula(display CGDirectDisplayID, redMin CGGammaValue, redMax CGGammaValue, redGamma CGGammaValue, greenMin CGGammaValue, greenMax CGGammaValue, greenGamma CGGammaValue, blueMin CGGammaValue, blueMax CGGammaValue, blueGamma CGGammaValue) (CGError, error) {
	if _cGSetDisplayTransferByFormulaSymbol == 0 {
		return *new(CGError), symbolCallError("CGSetDisplayTransferByFormula", "10.0", _cGSetDisplayTransferByFormulaErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(display)
	_args[1] = uintptr(math.Float32bits(float32(redMin)))
	_args[2] = uintptr(math.Float32bits(float32(redMax)))
	_args[3] = uintptr(math.Float32bits(float32(redGamma)))
	_args[4] = uintptr(math.Float32bits(float32(greenMin)))
	_args[5] = uintptr(math.Float32bits(float32(greenMax)))
	_args[6] = uintptr(math.Float32bits(float32(greenGamma)))
	_args[7] = uintptr(math.Float32bits(float32(blueMin)))
	_args[8] = uintptr(math.Float32bits(float32(blueMax)))
	_args[16] = uintptr(math.Float32bits(float32(blueGamma)))
	_r1, _, _ := appleffi.CallWidths(_cGSetDisplayTransferByFormulaSymbol, 17, &_args, 0x1fe, 0x30003ffff)
	return CGError(_r1), nil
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

var _cGWindowListCreateImageSymbol uintptr
var _cGWindowListCreateImageErr error

// TryCGWindowListCreateImage is like [CGWindowListCreateImage] but returns an error
// instead of panicking if CGWindowListCreateImage is unavailable at run time.
func TryCGWindowListCreateImage(screenBounds corefoundation.CGRect, listOption CGWindowListOption, windowID CGWindowID, imageOption CGWindowImageOption) (CGImageRef, error) {
	if _cGWindowListCreateImageSymbol == 0 {
		return *new(CGImageRef), symbolCallError("CGWindowListCreateImage", "10.5", _cGWindowListCreateImageErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&screenBounds))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = uintptr(listOption)
	_args[5] = uintptr(windowID)
	_args[6] = uintptr(imageOption)
	_r1, _, _ := appleffi.Call(_cGWindowListCreateImageSymbol, 7, &_args, 0xf)
	return CGImageRef(_r1), nil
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

var _cGWindowListCreateImageFromArraySymbol uintptr
var _cGWindowListCreateImageFromArrayErr error

// TryCGWindowListCreateImageFromArray is like [CGWindowListCreateImageFromArray] but returns an error
// instead of panicking if CGWindowListCreateImageFromArray is unavailable at run time.
func TryCGWindowListCreateImageFromArray(screenBounds corefoundation.CGRect, windowArray corefoundation.CFArrayRef, imageOption CGWindowImageOption) (CGImageRef, error) {
	if _cGWindowListCreateImageFromArraySymbol == 0 {
		return *new(CGImageRef), symbolCallError("CGWindowListCreateImageFromArray", "10.5", _cGWindowListCreateImageFromArrayErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&screenBounds))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = uintptr(windowArray)
	_args[5] = uintptr(imageOption)
	_r1, _, _ := appleffi.Call(_cGWindowListCreateImageFromArraySymbol, 6, &_args, 0xf)
	return CGImageRef(_r1), nil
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
	registerSymbol(&_cGContextAddEllipseInRectSymbol, &_cGContextAddEllipseInRectErr, frameworkHandle, "CGContextAddEllipseInRect", "10.4")
	registerSymbol(&_cGContextAddRectSymbol, &_cGContextAddRectErr, frameworkHandle, "CGContextAddRect", "10.0")
	registerSymbol(&_cGContextBeginTransparencyLayerWithRectSymbol, &_cGContextBeginTransparencyLayerWithRectErr, frameworkHandle, "CGContextBeginTransparencyLayerWithRect", "10.5")
	registerSymbol(&_cGContextClearRectSymbol, &_cGContextClearRectErr, frameworkHandle, "CGContextClearRect", "10.0")
	registerSymbol(&_cGContextClipToMaskSymbol, &_cGContextClipToMaskErr, frameworkHandle, "CGContextClipToMask", "10.4")
	registerSymbol(&_cGContextClipToRectSymbol, &_cGContextClipToRectErr, frameworkHandle, "CGContextClipToRect", "10.0")
	registerSymbol(&_cGContextConvertRectToDeviceSpaceSymbol, &_cGContextConvertRectToDeviceSpaceErr, frameworkHandle, "CGContextConvertRectToDeviceSpace", "10.4")
	registerSymbol(&_cGContextConvertRectToUserSpaceSymbol, &_cGContextConvertRectToUserSpaceErr, frameworkHandle, "CGContextConvertRectToUserSpace", "10.4")
	registerSymbol(&_cGContextDrawImageSymbol, &_cGContextDrawImageErr, frameworkHandle, "CGContextDrawImage", "10.0")
	registerSymbol(&_cGContextDrawImageApplyingToneMappingSymbol, &_cGContextDrawImageApplyingToneMappingErr, frameworkHandle, "CGContextDrawImageApplyingToneMapping", "15.0")
	registerSymbol(&_cGContextDrawLayerInRectSymbol, &_cGContextDrawLayerInRectErr, frameworkHandle, "CGContextDrawLayerInRect", "10.4")
	registerSymbol(&_cGContextDrawPDFDocumentSymbol, &_cGContextDrawPDFDocumentErr, frameworkHandle, "CGContextDrawPDFDocument", "10.0")
	registerSymbol(&_cGContextDrawTiledImageSymbol, &_cGContextDrawTiledImageErr, frameworkHandle, "CGContextDrawTiledImage", "10.5")
	registerSymbol(&_cGContextFillEllipseInRectSymbol, &_cGContextFillEllipseInRectErr, frameworkHandle, "CGContextFillEllipseInRect", "10.4")
	registerSymbol(&_cGContextFillRectSymbol, &_cGContextFillRectErr, frameworkHandle, "CGContextFillRect", "10.0")
	registerSymbol(&_cGContextGetClipBoundingBoxSymbol, &_cGContextGetClipBoundingBoxErr, frameworkHandle, "CGContextGetClipBoundingBox", "10.3")
	registerSymbol(&_cGContextGetPathBoundingBoxSymbol, &_cGContextGetPathBoundingBoxErr, frameworkHandle, "CGContextGetPathBoundingBox", "10.0")
	registerSymbol(&_cGContextStrokeEllipseInRectSymbol, &_cGContextStrokeEllipseInRectErr, frameworkHandle, "CGContextStrokeEllipseInRect", "10.4")
	registerSymbol(&_cGContextStrokeRectSymbol, &_cGContextStrokeRectErr, frameworkHandle, "CGContextStrokeRect", "10.0")
	registerSymbol(&_cGContextStrokeRectWithWidthSymbol, &_cGContextStrokeRectWithWidthErr, frameworkHandle, "CGContextStrokeRectWithWidth", "10.0")
	registerSymbol(&_cGDisplayBoundsSymbol, &_cGDisplayBoundsErr, frameworkHandle, "CGDisplayBounds", "10.0")
	registerSymbol(&_cGDisplayCreateImageForRectSymbol, &_cGDisplayCreateImageForRectErr, frameworkHandle, "CGDisplayCreateImageForRect", "10.6")
	registerSymbol(&_cGFontGetFontBBoxSymbol, &_cGFontGetFontBBoxErr, frameworkHandle, "CGFontGetFontBBox", "10.5")
	registerSymbol(&_cGGetDisplaysWithRectSymbol, &_cGGetDisplaysWithRectErr, frameworkHandle, "CGGetDisplaysWithRect", "10.0")
	registerSymbol(&_cGImageCreateWithImageInRectSymbol, &_cGImageCreateWithImageInRectErr, frameworkHandle, "CGImageCreateWithImageInRect", "10.4")
	registerSymbol(&_cGPDFContextSetDestinationForRectSymbol, &_cGPDFContextSetDestinationForRectErr, frameworkHandle, "CGPDFContextSetDestinationForRect", "10.4")
	registerSymbol(&_cGPDFContextSetURLForRectSymbol, &_cGPDFContextSetURLForRectErr, frameworkHandle, "CGPDFContextSetURLForRect", "10.4")
	registerSymbol(&_cGPDFDocumentGetArtBoxSymbol, &_cGPDFDocumentGetArtBoxErr, frameworkHandle, "CGPDFDocumentGetArtBox", "10.0")
	registerSymbol(&_cGPDFDocumentGetBleedBoxSymbol, &_cGPDFDocumentGetBleedBoxErr, frameworkHandle, "CGPDFDocumentGetBleedBox", "10.0")
	registerSymbol(&_cGPDFDocumentGetCropBoxSymbol, &_cGPDFDocumentGetCropBoxErr, frameworkHandle, "CGPDFDocumentGetCropBox", "10.0")
	registerSymbol(&_cGPDFDocumentGetMediaBoxSymbol, &_cGPDFDocumentGetMediaBoxErr, frameworkHandle, "CGPDFDocumentGetMediaBox", "10.0")
	registerSymbol(&_cGPDFDocumentGetTrimBoxSymbol, &_cGPDFDocumentGetTrimBoxErr, frameworkHandle, "CGPDFDocumentGetTrimBox", "10.0")
	registerSymbol(&_cGPDFPageGetBoxRectSymbol, &_cGPDFPageGetBoxRectErr, frameworkHandle, "CGPDFPageGetBoxRect", "10.3")
	registerSymbol(&_cGPathAddEllipseInRectSymbol, &_cGPathAddEllipseInRectErr, frameworkHandle, "CGPathAddEllipseInRect", "10.4")
	registerSymbol(&_cGPathAddRectSymbol, &_cGPathAddRectErr, frameworkHandle, "CGPathAddRect", "10.2")
	registerSymbol(&_cGPathAddRoundedRectSymbol, &_cGPathAddRoundedRectErr, frameworkHandle, "CGPathAddRoundedRect", "10.9")
	registerSymbol(&_cGPathCreateWithEllipseInRectSymbol, &_cGPathCreateWithEllipseInRectErr, frameworkHandle, "CGPathCreateWithEllipseInRect", "10.7")
	registerSymbol(&_cGPathCreateWithRectSymbol, &_cGPathCreateWithRectErr, frameworkHandle, "CGPathCreateWithRect", "10.5")
	registerSymbol(&_cGPathCreateWithRoundedRectSymbol, &_cGPathCreateWithRoundedRectErr, frameworkHandle, "CGPathCreateWithRoundedRect", "10.9")
	registerSymbol(&_cGPathGetBoundingBoxSymbol, &_cGPathGetBoundingBoxErr, frameworkHandle, "CGPathGetBoundingBox", "10.2")
	registerSymbol(&_cGPathGetPathBoundingBoxSymbol, &_cGPathGetPathBoundingBoxErr, frameworkHandle, "CGPathGetPathBoundingBox", "10.6")
	registerSymbol(&_cGRectContainsPointSymbol, &_cGRectContainsPointErr, frameworkHandle, "CGRectContainsPoint", "10.0")
	registerSymbol(&_cGRectContainsRectSymbol, &_cGRectContainsRectErr, frameworkHandle, "CGRectContainsRect", "10.0")
	registerSymbol(&_cGRectCreateDictionaryRepresentationSymbol, &_cGRectCreateDictionaryRepresentationErr, frameworkHandle, "CGRectCreateDictionaryRepresentation", "10.5")
	registerSymbol(&_cGRectDivideSymbol, &_cGRectDivideErr, frameworkHandle, "CGRectDivide", "10.0")
	registerSymbol(&_cGRectEqualToRectSymbol, &_cGRectEqualToRectErr, frameworkHandle, "CGRectEqualToRect", "10.0")
	registerSymbol(&_cGRectGetHeightSymbol, &_cGRectGetHeightErr, frameworkHandle, "CGRectGetHeight", "10.0")
	registerSymbol(&_cGRectGetMaxXSymbol, &_cGRectGetMaxXErr, frameworkHandle, "CGRectGetMaxX", "10.0")
	registerSymbol(&_cGRectGetMaxYSymbol, &_cGRectGetMaxYErr, frameworkHandle, "CGRectGetMaxY", "10.0")
	registerSymbol(&_cGRectGetMidXSymbol, &_cGRectGetMidXErr, frameworkHandle, "CGRectGetMidX", "10.0")
	registerSymbol(&_cGRectGetMidYSymbol, &_cGRectGetMidYErr, frameworkHandle, "CGRectGetMidY", "10.0")
	registerSymbol(&_cGRectGetMinXSymbol, &_cGRectGetMinXErr, frameworkHandle, "CGRectGetMinX", "10.0")
	registerSymbol(&_cGRectGetMinYSymbol, &_cGRectGetMinYErr, frameworkHandle, "CGRectGetMinY", "10.0")
	registerSymbol(&_cGRectGetWidthSymbol, &_cGRectGetWidthErr, frameworkHandle, "CGRectGetWidth", "10.0")
	registerSymbol(&_cGRectInsetSymbol, &_cGRectInsetErr, frameworkHandle, "CGRectInset", "10.0")
	registerSymbol(&_cGRectIntegralSymbol, &_cGRectIntegralErr, frameworkHandle, "CGRectIntegral", "10.0")
	registerSymbol(&_cGRectIntersectionSymbol, &_cGRectIntersectionErr, frameworkHandle, "CGRectIntersection", "10.0")
	registerSymbol(&_cGRectIntersectsRectSymbol, &_cGRectIntersectsRectErr, frameworkHandle, "CGRectIntersectsRect", "10.0")
	registerSymbol(&_cGRectIsEmptySymbol, &_cGRectIsEmptyErr, frameworkHandle, "CGRectIsEmpty", "10.0")
	registerSymbol(&_cGRectIsInfiniteSymbol, &_cGRectIsInfiniteErr, frameworkHandle, "CGRectIsInfinite", "10.4")
	registerSymbol(&_cGRectIsNullSymbol, &_cGRectIsNullErr, frameworkHandle, "CGRectIsNull", "10.0")
	registerSymbol(&_cGRectOffsetSymbol, &_cGRectOffsetErr, frameworkHandle, "CGRectOffset", "10.0")
	registerSymbol(&_cGRectStandardizeSymbol, &_cGRectStandardizeErr, frameworkHandle, "CGRectStandardize", "10.0")
	registerSymbol(&_cGRectUnionSymbol, &_cGRectUnionErr, frameworkHandle, "CGRectUnion", "10.0")
	registerSymbol(&_cGSetDisplayTransferByFormulaSymbol, &_cGSetDisplayTransferByFormulaErr, frameworkHandle, "CGSetDisplayTransferByFormula", "10.0")
	registerSymbol(&_cGWindowListCreateImageSymbol, &_cGWindowListCreateImageErr, frameworkHandle, "CGWindowListCreateImage", "10.5")
	registerSymbol(&_cGWindowListCreateImageFromArraySymbol, &_cGWindowListCreateImageFromArrayErr, frameworkHandle, "CGWindowListCreateImageFromArray", "10.5")
}
