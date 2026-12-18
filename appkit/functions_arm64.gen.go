//go:build darwin && arm64

// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"math"
	"runtime"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/appleffi"
)

var _nSCopyBitsSymbol uintptr
var _nSCopyBitsErr error

// TryNSCopyBits is like [NSCopyBits] but returns an error
// instead of panicking if NSCopyBits is unavailable at run time.
func TryNSCopyBits(srcGState int, srcRect corefoundation.CGRect, destPoint corefoundation.CGPoint) error {
	if _nSCopyBitsSymbol == 0 {
		return symbolCallError("NSCopyBits", "10.0", _nSCopyBitsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(srcGState)
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&srcRect))
	_args[1] = uintptr(math.Float64bits(_hfa1[0]))
	_args[2] = uintptr(math.Float64bits(_hfa1[1]))
	_args[3] = uintptr(math.Float64bits(_hfa1[2]))
	_args[4] = uintptr(math.Float64bits(_hfa1[3]))
	_hfa2 := *(*[2]float64)(unsafe.Pointer(&destPoint))
	_args[5] = uintptr(math.Float64bits(_hfa2[0]))
	_args[6] = uintptr(math.Float64bits(_hfa2[1]))
	appleffi.Call(_nSCopyBitsSymbol, 7, &_args, 0x7e)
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

var _nSDottedFrameRectSymbol uintptr
var _nSDottedFrameRectErr error

// TryNSDottedFrameRect is like [NSDottedFrameRect] but returns an error
// instead of panicking if NSDottedFrameRect is unavailable at run time.
func TryNSDottedFrameRect(rect corefoundation.CGRect) error {
	if _nSDottedFrameRectSymbol == 0 {
		return symbolCallError("NSDottedFrameRect", "", _nSDottedFrameRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	appleffi.Call(_nSDottedFrameRectSymbol, 4, &_args, 0xf)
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

var _nSDrawButtonSymbol uintptr
var _nSDrawButtonErr error

// TryNSDrawButton is like [NSDrawButton] but returns an error
// instead of panicking if NSDrawButton is unavailable at run time.
func TryNSDrawButton(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawButtonSymbol == 0 {
		return symbolCallError("NSDrawButton", "", _nSDrawButtonErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&clipRect))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_nSDrawButtonSymbol, 8, &_args, 0xff)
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

var _nSDrawColorTiledRectsSymbol uintptr
var _nSDrawColorTiledRectsErr error

// TryNSDrawColorTiledRects is like [NSDrawColorTiledRects] but returns an error
// instead of panicking if NSDrawColorTiledRects is unavailable at run time.
func TryNSDrawColorTiledRects(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, colors *NSColor, count int) (corefoundation.CGRect, error) {
	if _nSDrawColorTiledRectsSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("NSDrawColorTiledRects", "", _nSDrawColorTiledRectsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if sides != nil {
		_pinner.Pin(sides)
	}
	if colors != nil {
		_pinner.Pin(colors)
	}
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&boundsRect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&clipRect))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	_args[8] = uintptr(unsafe.Pointer(sides))
	_args[9] = uintptr(unsafe.Pointer(colors))
	_args[10] = uintptr(count)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_nSDrawColorTiledRectsSymbol, 11, &_args, 0xff)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _nSDrawDarkBezelSymbol uintptr
var _nSDrawDarkBezelErr error

// TryNSDrawDarkBezel is like [NSDrawDarkBezel] but returns an error
// instead of panicking if NSDrawDarkBezel is unavailable at run time.
func TryNSDrawDarkBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawDarkBezelSymbol == 0 {
		return symbolCallError("NSDrawDarkBezel", "", _nSDrawDarkBezelErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&clipRect))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_nSDrawDarkBezelSymbol, 8, &_args, 0xff)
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

var _nSDrawGrayBezelSymbol uintptr
var _nSDrawGrayBezelErr error

// TryNSDrawGrayBezel is like [NSDrawGrayBezel] but returns an error
// instead of panicking if NSDrawGrayBezel is unavailable at run time.
func TryNSDrawGrayBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawGrayBezelSymbol == 0 {
		return symbolCallError("NSDrawGrayBezel", "", _nSDrawGrayBezelErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&clipRect))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_nSDrawGrayBezelSymbol, 8, &_args, 0xff)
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

var _nSDrawGrooveSymbol uintptr
var _nSDrawGrooveErr error

// TryNSDrawGroove is like [NSDrawGroove] but returns an error
// instead of panicking if NSDrawGroove is unavailable at run time.
func TryNSDrawGroove(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawGrooveSymbol == 0 {
		return symbolCallError("NSDrawGroove", "", _nSDrawGrooveErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&clipRect))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_nSDrawGrooveSymbol, 8, &_args, 0xff)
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

var _nSDrawLightBezelSymbol uintptr
var _nSDrawLightBezelErr error

// TryNSDrawLightBezel is like [NSDrawLightBezel] but returns an error
// instead of panicking if NSDrawLightBezel is unavailable at run time.
func TryNSDrawLightBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawLightBezelSymbol == 0 {
		return symbolCallError("NSDrawLightBezel", "", _nSDrawLightBezelErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&clipRect))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_nSDrawLightBezelSymbol, 8, &_args, 0xff)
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

var _nSDrawTiledRectsSymbol uintptr
var _nSDrawTiledRectsErr error

// TryNSDrawTiledRects is like [NSDrawTiledRects] but returns an error
// instead of panicking if NSDrawTiledRects is unavailable at run time.
func TryNSDrawTiledRects(boundsRect corefoundation.CGRect, clipRect corefoundation.CGRect, sides *foundation.NSRectEdge, grays *float64, count int) (corefoundation.CGRect, error) {
	if _nSDrawTiledRectsSymbol == 0 {
		return corefoundation.CGRect{}, symbolCallError("NSDrawTiledRects", "", _nSDrawTiledRectsErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if sides != nil {
		_pinner.Pin(sides)
	}
	if grays != nil {
		_pinner.Pin(grays)
	}
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&boundsRect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&clipRect))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	_args[8] = uintptr(unsafe.Pointer(sides))
	_args[9] = uintptr(unsafe.Pointer(grays))
	_args[10] = uintptr(count)
	_f1, _f2, _f3, _f4 := appleffi.CallFloat4(_nSDrawTiledRectsSymbol, 11, &_args, 0xff)
	_ret := [4]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2)), math.Float64frombits(uint64(_f3)), math.Float64frombits(uint64(_f4))}
	return *(*corefoundation.CGRect)(unsafe.Pointer(&_ret)), nil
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

var _nSDrawWhiteBezelSymbol uintptr
var _nSDrawWhiteBezelErr error

// TryNSDrawWhiteBezel is like [NSDrawWhiteBezel] but returns an error
// instead of panicking if NSDrawWhiteBezel is unavailable at run time.
func TryNSDrawWhiteBezel(rect corefoundation.CGRect, clipRect corefoundation.CGRect) error {
	if _nSDrawWhiteBezelSymbol == 0 {
		return symbolCallError("NSDrawWhiteBezel", "", _nSDrawWhiteBezelErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_hfa1 := *(*[4]float64)(unsafe.Pointer(&clipRect))
	_args[4] = uintptr(math.Float64bits(_hfa1[0]))
	_args[5] = uintptr(math.Float64bits(_hfa1[1]))
	_args[6] = uintptr(math.Float64bits(_hfa1[2]))
	_args[7] = uintptr(math.Float64bits(_hfa1[3]))
	appleffi.Call(_nSDrawWhiteBezelSymbol, 8, &_args, 0xff)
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

var _nSDrawWindowBackgroundSymbol uintptr
var _nSDrawWindowBackgroundErr error

// TryNSDrawWindowBackground is like [NSDrawWindowBackground] but returns an error
// instead of panicking if NSDrawWindowBackground is unavailable at run time.
func TryNSDrawWindowBackground(rect corefoundation.CGRect) error {
	if _nSDrawWindowBackgroundSymbol == 0 {
		return symbolCallError("NSDrawWindowBackground", "", _nSDrawWindowBackgroundErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	appleffi.Call(_nSDrawWindowBackgroundSymbol, 4, &_args, 0xf)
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

var _nSEraseRectSymbol uintptr
var _nSEraseRectErr error

// TryNSEraseRect is like [NSEraseRect] but returns an error
// instead of panicking if NSEraseRect is unavailable at run time.
func TryNSEraseRect(rect corefoundation.CGRect) error {
	if _nSEraseRectSymbol == 0 {
		return symbolCallError("NSEraseRect", "", _nSEraseRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	appleffi.Call(_nSEraseRectSymbol, 4, &_args, 0xf)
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

var _nSFrameRectSymbol uintptr
var _nSFrameRectErr error

// TryNSFrameRect is like [NSFrameRect] but returns an error
// instead of panicking if NSFrameRect is unavailable at run time.
func TryNSFrameRect(rect corefoundation.CGRect) error {
	if _nSFrameRectSymbol == 0 {
		return symbolCallError("NSFrameRect", "", _nSFrameRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	appleffi.Call(_nSFrameRectSymbol, 4, &_args, 0xf)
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

var _nSFrameRectWithWidthSymbol uintptr
var _nSFrameRectWithWidthErr error

// TryNSFrameRectWithWidth is like [NSFrameRectWithWidth] but returns an error
// instead of panicking if NSFrameRectWithWidth is unavailable at run time.
func TryNSFrameRectWithWidth(rect corefoundation.CGRect, frameWidth float64) error {
	if _nSFrameRectWithWidthSymbol == 0 {
		return symbolCallError("NSFrameRectWithWidth", "", _nSFrameRectWithWidthErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = uintptr(math.Float64bits(frameWidth))
	appleffi.Call(_nSFrameRectWithWidthSymbol, 5, &_args, 0x1f)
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

var _nSFrameRectWithWidthUsingOperationSymbol uintptr
var _nSFrameRectWithWidthUsingOperationErr error

// TryNSFrameRectWithWidthUsingOperation is like [NSFrameRectWithWidthUsingOperation] but returns an error
// instead of panicking if NSFrameRectWithWidthUsingOperation is unavailable at run time.
func TryNSFrameRectWithWidthUsingOperation(rect corefoundation.CGRect, frameWidth float64, op NSCompositingOperation) error {
	if _nSFrameRectWithWidthUsingOperationSymbol == 0 {
		return symbolCallError("NSFrameRectWithWidthUsingOperation", "", _nSFrameRectWithWidthUsingOperationErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = uintptr(math.Float64bits(frameWidth))
	_args[5] = uintptr(op)
	appleffi.Call(_nSFrameRectWithWidthUsingOperationSymbol, 6, &_args, 0x1f)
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

var _nSHighlightRectSymbol uintptr
var _nSHighlightRectErr error

// TryNSHighlightRect is like [NSHighlightRect] but returns an error
// instead of panicking if NSHighlightRect is unavailable at run time.
func TryNSHighlightRect(rect corefoundation.CGRect) error {
	if _nSHighlightRectSymbol == 0 {
		return symbolCallError("NSHighlightRect", "10.0", _nSHighlightRectErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	appleffi.Call(_nSHighlightRectSymbol, 4, &_args, 0xf)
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

var _nSRectClipSymbol uintptr
var _nSRectClipErr error

// TryNSRectClip is like [NSRectClip] but returns an error
// instead of panicking if NSRectClip is unavailable at run time.
func TryNSRectClip(rect corefoundation.CGRect) error {
	if _nSRectClipSymbol == 0 {
		return symbolCallError("NSRectClip", "", _nSRectClipErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	appleffi.Call(_nSRectClipSymbol, 4, &_args, 0xf)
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

var _nSRectFillSymbol uintptr
var _nSRectFillErr error

// TryNSRectFill is like [NSRectFill] but returns an error
// instead of panicking if NSRectFill is unavailable at run time.
func TryNSRectFill(rect corefoundation.CGRect) error {
	if _nSRectFillSymbol == 0 {
		return symbolCallError("NSRectFill", "", _nSRectFillErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	appleffi.Call(_nSRectFillSymbol, 4, &_args, 0xf)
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

var _nSRectFillUsingOperationSymbol uintptr
var _nSRectFillUsingOperationErr error

// TryNSRectFillUsingOperation is like [NSRectFillUsingOperation] but returns an error
// instead of panicking if NSRectFillUsingOperation is unavailable at run time.
func TryNSRectFillUsingOperation(rect corefoundation.CGRect, op NSCompositingOperation) error {
	if _nSRectFillUsingOperationSymbol == 0 {
		return symbolCallError("NSRectFillUsingOperation", "", _nSRectFillUsingOperationErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[4]float64)(unsafe.Pointer(&rect))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = uintptr(math.Float64bits(_hfa0[2]))
	_args[3] = uintptr(math.Float64bits(_hfa0[3]))
	_args[4] = uintptr(op)
	appleffi.Call(_nSRectFillUsingOperationSymbol, 5, &_args, 0xf)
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
	registerSymbol(&_nSCopyBitsSymbol, &_nSCopyBitsErr, frameworkHandle, "NSCopyBits", "10.0")
	registerSymbol(&_nSDottedFrameRectSymbol, &_nSDottedFrameRectErr, frameworkHandle, "NSDottedFrameRect", "")
	registerSymbol(&_nSDrawButtonSymbol, &_nSDrawButtonErr, frameworkHandle, "NSDrawButton", "")
	registerSymbol(&_nSDrawColorTiledRectsSymbol, &_nSDrawColorTiledRectsErr, frameworkHandle, "NSDrawColorTiledRects", "")
	registerSymbol(&_nSDrawDarkBezelSymbol, &_nSDrawDarkBezelErr, frameworkHandle, "NSDrawDarkBezel", "")
	registerSymbol(&_nSDrawGrayBezelSymbol, &_nSDrawGrayBezelErr, frameworkHandle, "NSDrawGrayBezel", "")
	registerSymbol(&_nSDrawGrooveSymbol, &_nSDrawGrooveErr, frameworkHandle, "NSDrawGroove", "")
	registerSymbol(&_nSDrawLightBezelSymbol, &_nSDrawLightBezelErr, frameworkHandle, "NSDrawLightBezel", "")
	registerSymbol(&_nSDrawTiledRectsSymbol, &_nSDrawTiledRectsErr, frameworkHandle, "NSDrawTiledRects", "")
	registerSymbol(&_nSDrawWhiteBezelSymbol, &_nSDrawWhiteBezelErr, frameworkHandle, "NSDrawWhiteBezel", "")
	registerSymbol(&_nSDrawWindowBackgroundSymbol, &_nSDrawWindowBackgroundErr, frameworkHandle, "NSDrawWindowBackground", "")
	registerSymbol(&_nSEraseRectSymbol, &_nSEraseRectErr, frameworkHandle, "NSEraseRect", "")
	registerSymbol(&_nSFrameRectSymbol, &_nSFrameRectErr, frameworkHandle, "NSFrameRect", "")
	registerSymbol(&_nSFrameRectWithWidthSymbol, &_nSFrameRectWithWidthErr, frameworkHandle, "NSFrameRectWithWidth", "")
	registerSymbol(&_nSFrameRectWithWidthUsingOperationSymbol, &_nSFrameRectWithWidthUsingOperationErr, frameworkHandle, "NSFrameRectWithWidthUsingOperation", "")
	registerSymbol(&_nSHighlightRectSymbol, &_nSHighlightRectErr, frameworkHandle, "NSHighlightRect", "10.0")
	registerSymbol(&_nSRectClipSymbol, &_nSRectClipErr, frameworkHandle, "NSRectClip", "")
	registerSymbol(&_nSRectFillSymbol, &_nSRectFillErr, frameworkHandle, "NSRectFill", "")
	registerSymbol(&_nSRectFillUsingOperationSymbol, &_nSRectFillUsingOperationErr, frameworkHandle, "NSRectFillUsingOperation", "")
}
