// Code generated from Apple documentation for CoreGraphics. DO NOT EDIT.

package coregraphics

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/internal/appleffi"
	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

type unavailableSymbolError struct {
	symbol     string
	introduced string
	cause      error
}

func (e *unavailableSymbolError) Error() string {
	if e == nil {
		return ""
	}
	if e.introduced != "" {
		return fmt.Sprintf("CoreGraphics: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("CoreGraphics: symbol %s unavailable on this system", e.symbol)
}

func (e *unavailableSymbolError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func missingSymbolError(name, introduced string, cause error) error {
	return &unavailableSymbolError{
		symbol:     name,
		introduced: introduced,
		cause:      cause,
	}
}

func symbolCallError(name, introduced string, err error) error {
	if err != nil {
		return err
	}
	if frameworkHandle == 0 {
		return fmt.Errorf("CoreGraphics: symbol %s unavailable because the framework could not be loaded", name)
	}
	return missingSymbolError(name, introduced, nil)
}

// registerFunc resolves a framework symbol and registers it as a Go function.
func registerFunc(fptr any, errDst *error, handle uintptr, name, introduced string) {
	sym, err := purego.Dlsym(handle, name)
	if err != nil || sym == 0 {
		*errDst = missingSymbolError(name, introduced, err)
		return
	}
	defer func() {
		if r := recover(); r != nil {
			*errDst = fmt.Errorf("CoreGraphics: register symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	*errDst = nil
}

// registerSymbol resolves a framework symbol and stores its raw address.
func registerSymbol(dst *uintptr, errDst *error, handle uintptr, name, introduced string) {
	sym, err := purego.Dlsym(handle, name)
	if err != nil || sym == 0 {
		*errDst = missingSymbolError(name, introduced, err)
		return
	}
	*dst = sym
	*errDst = nil
}

// SymbolAddress returns the address of name in CoreGraphics, whether or not
// this package generated a binding for it.
//
// What is generated is bounded by what is documented, and for a private
// framework that is whatever a manifest happened to enumerate. The dylib
// usually exports far more. Without this, a symbol nobody wrote down is
// unreachable from a package that has already loaded the image holding it, and
// the generated surface becomes a ceiling instead of a floor.
//
// The lookup is scoped to this framework's handle, not RTLD_DEFAULT, so a
// symbol some other loaded image exports is not reported as this one's.
func SymbolAddress(name string) (uintptr, error) {
	if frameworkHandle == 0 {
		return 0, fmt.Errorf("CoreGraphics: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the CoreGraphics C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the CoreGraphics C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the CoreGraphics symbol name into fptr, which must be a
// pointer to a func variable.
//
// The caller supplies the signature, and nothing checks it. A dylib records no
// argument count or types for a C symbol, so a wrong signature here is not a
// type error: it is the wrong number of machine words moved on a live stack,
// and the failure surfaces somewhere else entirely. Prefer a generated binding,
// whose signature carries recorded evidence, and reach for this only for a
// symbol that has none.
// purego.RegisterFunc panics on a signature it cannot lower; that is recovered
// and returned, because an escape hatch that takes down the process on a
// mistyped experiment is not one anybody can experiment with.
func BindFunc(fptr any, name string) (err error) {
	sym, err := SymbolAddress(name)
	if err != nil {
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("CoreGraphics: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

func ffiBoolToUintptr(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

var _cGAcquireDisplayFadeReservationSymbol uintptr
var _cGAcquireDisplayFadeReservationErr error

// TryCGAcquireDisplayFadeReservation is like [CGAcquireDisplayFadeReservation] but returns an error
// instead of panicking if CGAcquireDisplayFadeReservation is unavailable at run time.
func TryCGAcquireDisplayFadeReservation(seconds CGDisplayReservationInterval, token *CGDisplayFadeReservationToken) (CGError, error) {
	if _cGAcquireDisplayFadeReservationSymbol == 0 {
		return *new(CGError), symbolCallError("CGAcquireDisplayFadeReservation", "10.2", _cGAcquireDisplayFadeReservationErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if token != nil {
		_pinner.Pin(token)
	}
	_args[0] = uintptr(math.Float32bits(float32(seconds)))
	_args[1] = uintptr(unsafe.Pointer(token))
	_r1, _, _ := appleffi.Call(_cGAcquireDisplayFadeReservationSymbol, 2, &_args, 0x1)
	return CGError(_r1), nil
}

// CGAcquireDisplayFadeReservation reserves the fade hardware for a specified time interval.
//
// It panics if CGAcquireDisplayFadeReservation is unavailable at run time;
// use [TryCGAcquireDisplayFadeReservation] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAcquireDisplayFadeReservation(_:_:)
func CGAcquireDisplayFadeReservation(seconds CGDisplayReservationInterval, token *CGDisplayFadeReservationToken) CGError {
	result, callErr := TryCGAcquireDisplayFadeReservation(seconds, token)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformConcat func(t1 corefoundation.CGAffineTransform, t2 corefoundation.CGAffineTransform) corefoundation.CGAffineTransform
var _cGAffineTransformConcatErr error

// TryCGAffineTransformConcat is like [CGAffineTransformConcat] but returns an error
// instead of panicking if CGAffineTransformConcat is unavailable at run time.
func TryCGAffineTransformConcat(t1 corefoundation.CGAffineTransform, t2 corefoundation.CGAffineTransform) (corefoundation.CGAffineTransform, error) {
	if _cGAffineTransformConcat == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGAffineTransformConcat", "10.0", _cGAffineTransformConcatErr)
	}
	return _cGAffineTransformConcat(t1, t2), nil
}

// CGAffineTransformConcat returns an affine transformation matrix constructed by combining two existing affine transforms.
//
// It panics if CGAffineTransformConcat is unavailable at run time;
// use [TryCGAffineTransformConcat] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformConcat(_:_:)
func CGAffineTransformConcat(t1 corefoundation.CGAffineTransform, t2 corefoundation.CGAffineTransform) corefoundation.CGAffineTransform {
	result, callErr := TryCGAffineTransformConcat(t1, t2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformDecompose func(transform corefoundation.CGAffineTransform) corefoundation.CGAffineTransformComponents
var _cGAffineTransformDecomposeErr error

// TryCGAffineTransformDecompose is like [CGAffineTransformDecompose] but returns an error
// instead of panicking if CGAffineTransformDecompose is unavailable at run time.
func TryCGAffineTransformDecompose(transform corefoundation.CGAffineTransform) (corefoundation.CGAffineTransformComponents, error) {
	if _cGAffineTransformDecompose == nil {
		return corefoundation.CGAffineTransformComponents{}, symbolCallError("CGAffineTransformDecompose", "13.0", _cGAffineTransformDecomposeErr)
	}
	return _cGAffineTransformDecompose(transform), nil
}

// CGAffineTransformDecompose.
//
// It panics if CGAffineTransformDecompose is unavailable at run time;
// use [TryCGAffineTransformDecompose] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformDecompose
func CGAffineTransformDecompose(transform corefoundation.CGAffineTransform) corefoundation.CGAffineTransformComponents {
	result, callErr := TryCGAffineTransformDecompose(transform)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformEqualToTransform func(t1 corefoundation.CGAffineTransform, t2 corefoundation.CGAffineTransform) bool
var _cGAffineTransformEqualToTransformErr error

// TryCGAffineTransformEqualToTransform is like [CGAffineTransformEqualToTransform] but returns an error
// instead of panicking if CGAffineTransformEqualToTransform is unavailable at run time.
func TryCGAffineTransformEqualToTransform(t1 corefoundation.CGAffineTransform, t2 corefoundation.CGAffineTransform) (bool, error) {
	if _cGAffineTransformEqualToTransform == nil {
		return false, symbolCallError("CGAffineTransformEqualToTransform", "10.4", _cGAffineTransformEqualToTransformErr)
	}
	return _cGAffineTransformEqualToTransform(t1, t2), nil
}

// CGAffineTransformEqualToTransform checks whether two affine transforms are equal.
//
// It panics if CGAffineTransformEqualToTransform is unavailable at run time;
// use [TryCGAffineTransformEqualToTransform] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformEqualToTransform(_:_:)
func CGAffineTransformEqualToTransform(t1 corefoundation.CGAffineTransform, t2 corefoundation.CGAffineTransform) bool {
	result, callErr := TryCGAffineTransformEqualToTransform(t1, t2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformInvert func(t corefoundation.CGAffineTransform) corefoundation.CGAffineTransform
var _cGAffineTransformInvertErr error

// TryCGAffineTransformInvert is like [CGAffineTransformInvert] but returns an error
// instead of panicking if CGAffineTransformInvert is unavailable at run time.
func TryCGAffineTransformInvert(t corefoundation.CGAffineTransform) (corefoundation.CGAffineTransform, error) {
	if _cGAffineTransformInvert == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGAffineTransformInvert", "10.0", _cGAffineTransformInvertErr)
	}
	return _cGAffineTransformInvert(t), nil
}

// CGAffineTransformInvert returns an affine transformation matrix constructed by inverting an existing affine transform.
//
// It panics if CGAffineTransformInvert is unavailable at run time;
// use [TryCGAffineTransformInvert] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformInvert(_:)
func CGAffineTransformInvert(t corefoundation.CGAffineTransform) corefoundation.CGAffineTransform {
	result, callErr := TryCGAffineTransformInvert(t)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformIsIdentity func(t corefoundation.CGAffineTransform) bool
var _cGAffineTransformIsIdentityErr error

// TryCGAffineTransformIsIdentity is like [CGAffineTransformIsIdentity] but returns an error
// instead of panicking if CGAffineTransformIsIdentity is unavailable at run time.
func TryCGAffineTransformIsIdentity(t corefoundation.CGAffineTransform) (bool, error) {
	if _cGAffineTransformIsIdentity == nil {
		return false, symbolCallError("CGAffineTransformIsIdentity", "10.4", _cGAffineTransformIsIdentityErr)
	}
	return _cGAffineTransformIsIdentity(t), nil
}

// CGAffineTransformIsIdentity checks whether an affine transform is the identity transform.
//
// It panics if CGAffineTransformIsIdentity is unavailable at run time;
// use [TryCGAffineTransformIsIdentity] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformIsIdentity(_:)
func CGAffineTransformIsIdentity(t corefoundation.CGAffineTransform) bool {
	result, callErr := TryCGAffineTransformIsIdentity(t)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformMake func(a float64, b float64, c float64, d float64, tx float64, ty float64) corefoundation.CGAffineTransform
var _cGAffineTransformMakeErr error

// TryCGAffineTransformMake is like [CGAffineTransformMake] but returns an error
// instead of panicking if CGAffineTransformMake is unavailable at run time.
func TryCGAffineTransformMake(a float64, b float64, c float64, d float64, tx float64, ty float64) (corefoundation.CGAffineTransform, error) {
	if _cGAffineTransformMake == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGAffineTransformMake", "10.0", _cGAffineTransformMakeErr)
	}
	return _cGAffineTransformMake(a, b, c, d, tx, ty), nil
}

// CGAffineTransformMake returns an affine transformation matrix constructed from values you provide.
//
// It panics if CGAffineTransformMake is unavailable at run time;
// use [TryCGAffineTransformMake] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformMake(_:_:_:_:_:_:)
func CGAffineTransformMake(a float64, b float64, c float64, d float64, tx float64, ty float64) corefoundation.CGAffineTransform {
	result, callErr := TryCGAffineTransformMake(a, b, c, d, tx, ty)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformMakeRotation func(angle float64) corefoundation.CGAffineTransform
var _cGAffineTransformMakeRotationErr error

// TryCGAffineTransformMakeRotation is like [CGAffineTransformMakeRotation] but returns an error
// instead of panicking if CGAffineTransformMakeRotation is unavailable at run time.
func TryCGAffineTransformMakeRotation(angle float64) (corefoundation.CGAffineTransform, error) {
	if _cGAffineTransformMakeRotation == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGAffineTransformMakeRotation", "10.0", _cGAffineTransformMakeRotationErr)
	}
	return _cGAffineTransformMakeRotation(angle), nil
}

// CGAffineTransformMakeRotation returns an affine transformation matrix constructed from a rotation value you provide.
//
// It panics if CGAffineTransformMakeRotation is unavailable at run time;
// use [TryCGAffineTransformMakeRotation] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformMakeRotation(_:)
func CGAffineTransformMakeRotation(angle float64) corefoundation.CGAffineTransform {
	result, callErr := TryCGAffineTransformMakeRotation(angle)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformMakeScale func(sx float64, sy float64) corefoundation.CGAffineTransform
var _cGAffineTransformMakeScaleErr error

// TryCGAffineTransformMakeScale is like [CGAffineTransformMakeScale] but returns an error
// instead of panicking if CGAffineTransformMakeScale is unavailable at run time.
func TryCGAffineTransformMakeScale(sx float64, sy float64) (corefoundation.CGAffineTransform, error) {
	if _cGAffineTransformMakeScale == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGAffineTransformMakeScale", "10.0", _cGAffineTransformMakeScaleErr)
	}
	return _cGAffineTransformMakeScale(sx, sy), nil
}

// CGAffineTransformMakeScale returns an affine transformation matrix constructed from scaling values you provide.
//
// It panics if CGAffineTransformMakeScale is unavailable at run time;
// use [TryCGAffineTransformMakeScale] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformMakeScale(_:_:)
func CGAffineTransformMakeScale(sx float64, sy float64) corefoundation.CGAffineTransform {
	result, callErr := TryCGAffineTransformMakeScale(sx, sy)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformMakeTranslation func(tx float64, ty float64) corefoundation.CGAffineTransform
var _cGAffineTransformMakeTranslationErr error

// TryCGAffineTransformMakeTranslation is like [CGAffineTransformMakeTranslation] but returns an error
// instead of panicking if CGAffineTransformMakeTranslation is unavailable at run time.
func TryCGAffineTransformMakeTranslation(tx float64, ty float64) (corefoundation.CGAffineTransform, error) {
	if _cGAffineTransformMakeTranslation == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGAffineTransformMakeTranslation", "10.0", _cGAffineTransformMakeTranslationErr)
	}
	return _cGAffineTransformMakeTranslation(tx, ty), nil
}

// CGAffineTransformMakeTranslation returns an affine transformation matrix constructed from translation values you provide.
//
// It panics if CGAffineTransformMakeTranslation is unavailable at run time;
// use [TryCGAffineTransformMakeTranslation] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformMakeTranslation(_:_:)
func CGAffineTransformMakeTranslation(tx float64, ty float64) corefoundation.CGAffineTransform {
	result, callErr := TryCGAffineTransformMakeTranslation(tx, ty)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformMakeWithComponents func(components corefoundation.CGAffineTransformComponents) corefoundation.CGAffineTransform
var _cGAffineTransformMakeWithComponentsErr error

// TryCGAffineTransformMakeWithComponents is like [CGAffineTransformMakeWithComponents] but returns an error
// instead of panicking if CGAffineTransformMakeWithComponents is unavailable at run time.
func TryCGAffineTransformMakeWithComponents(components corefoundation.CGAffineTransformComponents) (corefoundation.CGAffineTransform, error) {
	if _cGAffineTransformMakeWithComponents == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGAffineTransformMakeWithComponents", "13.0", _cGAffineTransformMakeWithComponentsErr)
	}
	return _cGAffineTransformMakeWithComponents(components), nil
}

// CGAffineTransformMakeWithComponents.
//
// It panics if CGAffineTransformMakeWithComponents is unavailable at run time;
// use [TryCGAffineTransformMakeWithComponents] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformMakeWithComponents
func CGAffineTransformMakeWithComponents(components corefoundation.CGAffineTransformComponents) corefoundation.CGAffineTransform {
	result, callErr := TryCGAffineTransformMakeWithComponents(components)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformRotate func(t corefoundation.CGAffineTransform, angle float64) corefoundation.CGAffineTransform
var _cGAffineTransformRotateErr error

// TryCGAffineTransformRotate is like [CGAffineTransformRotate] but returns an error
// instead of panicking if CGAffineTransformRotate is unavailable at run time.
func TryCGAffineTransformRotate(t corefoundation.CGAffineTransform, angle float64) (corefoundation.CGAffineTransform, error) {
	if _cGAffineTransformRotate == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGAffineTransformRotate", "10.0", _cGAffineTransformRotateErr)
	}
	return _cGAffineTransformRotate(t, angle), nil
}

// CGAffineTransformRotate returns an affine transformation matrix constructed by rotating an existing affine transform.
//
// It panics if CGAffineTransformRotate is unavailable at run time;
// use [TryCGAffineTransformRotate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformRotate(_:_:)
func CGAffineTransformRotate(t corefoundation.CGAffineTransform, angle float64) corefoundation.CGAffineTransform {
	result, callErr := TryCGAffineTransformRotate(t, angle)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformScale func(t corefoundation.CGAffineTransform, sx float64, sy float64) corefoundation.CGAffineTransform
var _cGAffineTransformScaleErr error

// TryCGAffineTransformScale is like [CGAffineTransformScale] but returns an error
// instead of panicking if CGAffineTransformScale is unavailable at run time.
func TryCGAffineTransformScale(t corefoundation.CGAffineTransform, sx float64, sy float64) (corefoundation.CGAffineTransform, error) {
	if _cGAffineTransformScale == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGAffineTransformScale", "10.0", _cGAffineTransformScaleErr)
	}
	return _cGAffineTransformScale(t, sx, sy), nil
}

// CGAffineTransformScale returns an affine transformation matrix constructed by scaling an existing affine transform.
//
// It panics if CGAffineTransformScale is unavailable at run time;
// use [TryCGAffineTransformScale] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformScale(_:_:_:)
func CGAffineTransformScale(t corefoundation.CGAffineTransform, sx float64, sy float64) corefoundation.CGAffineTransform {
	result, callErr := TryCGAffineTransformScale(t, sx, sy)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAffineTransformTranslate func(t corefoundation.CGAffineTransform, tx float64, ty float64) corefoundation.CGAffineTransform
var _cGAffineTransformTranslateErr error

// TryCGAffineTransformTranslate is like [CGAffineTransformTranslate] but returns an error
// instead of panicking if CGAffineTransformTranslate is unavailable at run time.
func TryCGAffineTransformTranslate(t corefoundation.CGAffineTransform, tx float64, ty float64) (corefoundation.CGAffineTransform, error) {
	if _cGAffineTransformTranslate == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGAffineTransformTranslate", "10.0", _cGAffineTransformTranslateErr)
	}
	return _cGAffineTransformTranslate(t, tx, ty), nil
}

// CGAffineTransformTranslate returns an affine transformation matrix constructed by translating an existing affine transform.
//
// It panics if CGAffineTransformTranslate is unavailable at run time;
// use [TryCGAffineTransformTranslate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAffineTransformTranslate(_:_:_:)
func CGAffineTransformTranslate(t corefoundation.CGAffineTransform, tx float64, ty float64) corefoundation.CGAffineTransform {
	result, callErr := TryCGAffineTransformTranslate(t, tx, ty)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGAssociateMouseAndMouseCursorPositionSymbol uintptr
var _cGAssociateMouseAndMouseCursorPositionErr error

// TryCGAssociateMouseAndMouseCursorPosition is like [CGAssociateMouseAndMouseCursorPosition] but returns an error
// instead of panicking if CGAssociateMouseAndMouseCursorPosition is unavailable at run time.
func TryCGAssociateMouseAndMouseCursorPosition(connected int32) (CGError, error) {
	if _cGAssociateMouseAndMouseCursorPositionSymbol == 0 {
		return *new(CGError), symbolCallError("CGAssociateMouseAndMouseCursorPosition", "10.0", _cGAssociateMouseAndMouseCursorPositionErr)
	}
	_r1 := appleffi.Call1(_cGAssociateMouseAndMouseCursorPositionSymbol, uintptr(connected))
	return CGError(_r1), nil
}

// CGAssociateMouseAndMouseCursorPosition connects or disconnects the mouse and cursor while an application is in the foreground.
//
// It panics if CGAssociateMouseAndMouseCursorPosition is unavailable at run time;
// use [TryCGAssociateMouseAndMouseCursorPosition] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGAssociateMouseAndMouseCursorPosition(_:)
func CGAssociateMouseAndMouseCursorPosition(connected int32) CGError {
	result, callErr := TryCGAssociateMouseAndMouseCursorPosition(connected)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBeginDisplayConfigurationSymbol uintptr
var _cGBeginDisplayConfigurationErr error

// TryCGBeginDisplayConfiguration is like [CGBeginDisplayConfiguration] but returns an error
// instead of panicking if CGBeginDisplayConfiguration is unavailable at run time.
func TryCGBeginDisplayConfiguration(config *CGDisplayConfigRef) (CGError, error) {
	if _cGBeginDisplayConfigurationSymbol == 0 {
		return *new(CGError), symbolCallError("CGBeginDisplayConfiguration", "10.0", _cGBeginDisplayConfigurationErr)
	}
	_r1 := appleffi.Call1(_cGBeginDisplayConfigurationSymbol, uintptr(unsafe.Pointer(config)))
	return CGError(_r1), nil
}

// CGBeginDisplayConfiguration begins a new set of display configuration changes.
//
// It panics if CGBeginDisplayConfiguration is unavailable at run time;
// use [TryCGBeginDisplayConfiguration] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGBeginDisplayConfiguration(_:)
func CGBeginDisplayConfiguration(config *CGDisplayConfigRef) CGError {
	result, callErr := TryCGBeginDisplayConfiguration(config)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextCreate func(data unsafe.Pointer, width uintptr, height uintptr, bitsPerComponent uintptr, bytesPerRow uintptr, space CGColorSpaceRef, bitmapInfo CGBitmapInfo) CGContextRef
var _cGBitmapContextCreateErr error

// TryCGBitmapContextCreate is like [CGBitmapContextCreate] but returns an error
// instead of panicking if CGBitmapContextCreate is unavailable at run time.
func TryCGBitmapContextCreate(data unsafe.Pointer, width uintptr, height uintptr, bitsPerComponent uintptr, bytesPerRow uintptr, space CGColorSpaceRef, bitmapInfo CGBitmapInfo) (CGContextRef, error) {
	if _cGBitmapContextCreate == nil {
		return *new(CGContextRef), symbolCallError("CGBitmapContextCreate", "10.0", _cGBitmapContextCreateErr)
	}
	return _cGBitmapContextCreate(data, width, height, bitsPerComponent, bytesPerRow, space, bitmapInfo), nil
}

// CGBitmapContextCreate.
//
// It panics if CGBitmapContextCreate is unavailable at run time;
// use [TryCGBitmapContextCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/init(data:width:height:bitsPerComponent:bytesPerRow:space:bitmapInfo:)-10b3i
func CGBitmapContextCreate(data unsafe.Pointer, width uintptr, height uintptr, bitsPerComponent uintptr, bytesPerRow uintptr, space CGColorSpaceRef, bitmapInfo CGBitmapInfo) CGContextRef {
	result, callErr := TryCGBitmapContextCreate(data, width, height, bitsPerComponent, bytesPerRow, space, bitmapInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextCreateAdaptive func(width uintptr, height uintptr, auxiliaryInfo corefoundation.CFDictionaryRef, onResolve bool) CGContextRef
var _cGBitmapContextCreateAdaptiveErr error

// TryCGBitmapContextCreateAdaptive is like [CGBitmapContextCreateAdaptive] but returns an error
// instead of panicking if CGBitmapContextCreateAdaptive is unavailable at run time.
func TryCGBitmapContextCreateAdaptive(width uintptr, height uintptr, auxiliaryInfo corefoundation.CFDictionaryRef, onResolve bool) (CGContextRef, error) {
	if _cGBitmapContextCreateAdaptive == nil {
		return *new(CGContextRef), symbolCallError("CGBitmapContextCreateAdaptive", "26.0", _cGBitmapContextCreateAdaptiveErr)
	}
	return _cGBitmapContextCreateAdaptive(width, height, auxiliaryInfo, onResolve), nil
}

// CGBitmapContextCreateAdaptive.
//
// It panics if CGBitmapContextCreateAdaptive is unavailable at run time;
// use [TryCGBitmapContextCreateAdaptive] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGBitmapContextCreateAdaptive
func CGBitmapContextCreateAdaptive(width uintptr, height uintptr, auxiliaryInfo corefoundation.CFDictionaryRef, onResolve bool) CGContextRef {
	result, callErr := TryCGBitmapContextCreateAdaptive(width, height, auxiliaryInfo, onResolve)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextCreateImage func(context CGContextRef) CGImageRef
var _cGBitmapContextCreateImageErr error

// TryCGBitmapContextCreateImage is like [CGBitmapContextCreateImage] but returns an error
// instead of panicking if CGBitmapContextCreateImage is unavailable at run time.
func TryCGBitmapContextCreateImage(context CGContextRef) (CGImageRef, error) {
	if _cGBitmapContextCreateImage == nil {
		return *new(CGImageRef), symbolCallError("CGBitmapContextCreateImage", "10.4", _cGBitmapContextCreateImageErr)
	}
	return _cGBitmapContextCreateImage(context), nil
}

// CGBitmapContextCreateImage creates and returns a CGImage from the pixel data in a bitmap graphics context.
//
// It panics if CGBitmapContextCreateImage is unavailable at run time;
// use [TryCGBitmapContextCreateImage] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/makeImage()
func CGBitmapContextCreateImage(context CGContextRef) CGImageRef {
	result, callErr := TryCGBitmapContextCreateImage(context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextCreateWithData func(data unsafe.Pointer, width uintptr, height uintptr, bitsPerComponent uintptr, bytesPerRow uintptr, space CGColorSpaceRef, bitmapInfo CGBitmapInfo, releaseCallback CGBitmapContextReleaseDataCallback, releaseInfo unsafe.Pointer) CGContextRef
var _cGBitmapContextCreateWithDataErr error

// TryCGBitmapContextCreateWithData is like [CGBitmapContextCreateWithData] but returns an error
// instead of panicking if CGBitmapContextCreateWithData is unavailable at run time.
func TryCGBitmapContextCreateWithData(data unsafe.Pointer, width uintptr, height uintptr, bitsPerComponent uintptr, bytesPerRow uintptr, space CGColorSpaceRef, bitmapInfo CGBitmapInfo, releaseCallback CGBitmapContextReleaseDataCallback, releaseInfo unsafe.Pointer) (CGContextRef, error) {
	if _cGBitmapContextCreateWithData == nil {
		return *new(CGContextRef), symbolCallError("CGBitmapContextCreateWithData", "10.6", _cGBitmapContextCreateWithDataErr)
	}
	return _cGBitmapContextCreateWithData(data, width, height, bitsPerComponent, bytesPerRow, space, bitmapInfo, releaseCallback, releaseInfo), nil
}

// CGBitmapContextCreateWithData.
//
// It panics if CGBitmapContextCreateWithData is unavailable at run time;
// use [TryCGBitmapContextCreateWithData] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/init(data:width:height:bitsPerComponent:bytesPerRow:space:bitmapInfo:releaseCallback:releaseInfo:)-4yzt5
func CGBitmapContextCreateWithData(data unsafe.Pointer, width uintptr, height uintptr, bitsPerComponent uintptr, bytesPerRow uintptr, space CGColorSpaceRef, bitmapInfo CGBitmapInfo, releaseCallback CGBitmapContextReleaseDataCallback, releaseInfo unsafe.Pointer) CGContextRef {
	result, callErr := TryCGBitmapContextCreateWithData(data, width, height, bitsPerComponent, bytesPerRow, space, bitmapInfo, releaseCallback, releaseInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextGetAlphaInfo func(context CGContextRef) CGImageAlphaInfo
var _cGBitmapContextGetAlphaInfoErr error

// TryCGBitmapContextGetAlphaInfo is like [CGBitmapContextGetAlphaInfo] but returns an error
// instead of panicking if CGBitmapContextGetAlphaInfo is unavailable at run time.
func TryCGBitmapContextGetAlphaInfo(context CGContextRef) (CGImageAlphaInfo, error) {
	if _cGBitmapContextGetAlphaInfo == nil {
		return *new(CGImageAlphaInfo), symbolCallError("CGBitmapContextGetAlphaInfo", "10.2", _cGBitmapContextGetAlphaInfoErr)
	}
	return _cGBitmapContextGetAlphaInfo(context), nil
}

// CGBitmapContextGetAlphaInfo returns the alpha information associated with the context, which indicates how a bitmap context handles the alpha component.
//
// It panics if CGBitmapContextGetAlphaInfo is unavailable at run time;
// use [TryCGBitmapContextGetAlphaInfo] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/alphaInfo
func CGBitmapContextGetAlphaInfo(context CGContextRef) CGImageAlphaInfo {
	result, callErr := TryCGBitmapContextGetAlphaInfo(context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextGetBitmapInfo func(context CGContextRef) CGBitmapInfo
var _cGBitmapContextGetBitmapInfoErr error

// TryCGBitmapContextGetBitmapInfo is like [CGBitmapContextGetBitmapInfo] but returns an error
// instead of panicking if CGBitmapContextGetBitmapInfo is unavailable at run time.
func TryCGBitmapContextGetBitmapInfo(context CGContextRef) (CGBitmapInfo, error) {
	if _cGBitmapContextGetBitmapInfo == nil {
		return *new(CGBitmapInfo), symbolCallError("CGBitmapContextGetBitmapInfo", "10.4", _cGBitmapContextGetBitmapInfoErr)
	}
	return _cGBitmapContextGetBitmapInfo(context), nil
}

// CGBitmapContextGetBitmapInfo obtains the bitmap information associated with a bitmap graphics context.
//
// It panics if CGBitmapContextGetBitmapInfo is unavailable at run time;
// use [TryCGBitmapContextGetBitmapInfo] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/bitmapInfo
func CGBitmapContextGetBitmapInfo(context CGContextRef) CGBitmapInfo {
	result, callErr := TryCGBitmapContextGetBitmapInfo(context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextGetBitsPerComponent func(context CGContextRef) uintptr
var _cGBitmapContextGetBitsPerComponentErr error

// TryCGBitmapContextGetBitsPerComponent is like [CGBitmapContextGetBitsPerComponent] but returns an error
// instead of panicking if CGBitmapContextGetBitsPerComponent is unavailable at run time.
func TryCGBitmapContextGetBitsPerComponent(context CGContextRef) (uintptr, error) {
	if _cGBitmapContextGetBitsPerComponent == nil {
		return 0, symbolCallError("CGBitmapContextGetBitsPerComponent", "10.2", _cGBitmapContextGetBitsPerComponentErr)
	}
	return _cGBitmapContextGetBitsPerComponent(context), nil
}

// CGBitmapContextGetBitsPerComponent returns the bits per component of a bitmap context.
//
// It panics if CGBitmapContextGetBitsPerComponent is unavailable at run time;
// use [TryCGBitmapContextGetBitsPerComponent] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/bitsPerComponent
func CGBitmapContextGetBitsPerComponent(context CGContextRef) uintptr {
	result, callErr := TryCGBitmapContextGetBitsPerComponent(context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextGetBitsPerPixel func(context CGContextRef) uintptr
var _cGBitmapContextGetBitsPerPixelErr error

// TryCGBitmapContextGetBitsPerPixel is like [CGBitmapContextGetBitsPerPixel] but returns an error
// instead of panicking if CGBitmapContextGetBitsPerPixel is unavailable at run time.
func TryCGBitmapContextGetBitsPerPixel(context CGContextRef) (uintptr, error) {
	if _cGBitmapContextGetBitsPerPixel == nil {
		return 0, symbolCallError("CGBitmapContextGetBitsPerPixel", "10.2", _cGBitmapContextGetBitsPerPixelErr)
	}
	return _cGBitmapContextGetBitsPerPixel(context), nil
}

// CGBitmapContextGetBitsPerPixel returns the bits per pixel of a bitmap context.
//
// It panics if CGBitmapContextGetBitsPerPixel is unavailable at run time;
// use [TryCGBitmapContextGetBitsPerPixel] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/bitsPerPixel
func CGBitmapContextGetBitsPerPixel(context CGContextRef) uintptr {
	result, callErr := TryCGBitmapContextGetBitsPerPixel(context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextGetBytesPerRow func(context CGContextRef) uintptr
var _cGBitmapContextGetBytesPerRowErr error

// TryCGBitmapContextGetBytesPerRow is like [CGBitmapContextGetBytesPerRow] but returns an error
// instead of panicking if CGBitmapContextGetBytesPerRow is unavailable at run time.
func TryCGBitmapContextGetBytesPerRow(context CGContextRef) (uintptr, error) {
	if _cGBitmapContextGetBytesPerRow == nil {
		return 0, symbolCallError("CGBitmapContextGetBytesPerRow", "10.2", _cGBitmapContextGetBytesPerRowErr)
	}
	return _cGBitmapContextGetBytesPerRow(context), nil
}

// CGBitmapContextGetBytesPerRow returns the bytes per row of a bitmap context.
//
// It panics if CGBitmapContextGetBytesPerRow is unavailable at run time;
// use [TryCGBitmapContextGetBytesPerRow] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/bytesPerRow
func CGBitmapContextGetBytesPerRow(context CGContextRef) uintptr {
	result, callErr := TryCGBitmapContextGetBytesPerRow(context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextGetColorSpace func(context CGContextRef) CGColorSpaceRef
var _cGBitmapContextGetColorSpaceErr error

// TryCGBitmapContextGetColorSpace is like [CGBitmapContextGetColorSpace] but returns an error
// instead of panicking if CGBitmapContextGetColorSpace is unavailable at run time.
func TryCGBitmapContextGetColorSpace(context CGContextRef) (CGColorSpaceRef, error) {
	if _cGBitmapContextGetColorSpace == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGBitmapContextGetColorSpace", "10.2", _cGBitmapContextGetColorSpaceErr)
	}
	return _cGBitmapContextGetColorSpace(context), nil
}

// CGBitmapContextGetColorSpace returns the color space of a bitmap context.
//
// It panics if CGBitmapContextGetColorSpace is unavailable at run time;
// use [TryCGBitmapContextGetColorSpace] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/colorSpace
func CGBitmapContextGetColorSpace(context CGContextRef) CGColorSpaceRef {
	result, callErr := TryCGBitmapContextGetColorSpace(context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextGetData func(context CGContextRef) unsafe.Pointer
var _cGBitmapContextGetDataErr error

// TryCGBitmapContextGetData is like [CGBitmapContextGetData] but returns an error
// instead of panicking if CGBitmapContextGetData is unavailable at run time.
func TryCGBitmapContextGetData(context CGContextRef) (unsafe.Pointer, error) {
	if _cGBitmapContextGetData == nil {
		return nil, symbolCallError("CGBitmapContextGetData", "10.2", _cGBitmapContextGetDataErr)
	}
	return _cGBitmapContextGetData(context), nil
}

// CGBitmapContextGetData returns a pointer to the image data associated with a bitmap context.
//
// It panics if CGBitmapContextGetData is unavailable at run time;
// use [TryCGBitmapContextGetData] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/data
func CGBitmapContextGetData(context CGContextRef) unsafe.Pointer {
	result, callErr := TryCGBitmapContextGetData(context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextGetHeight func(context CGContextRef) uintptr
var _cGBitmapContextGetHeightErr error

// TryCGBitmapContextGetHeight is like [CGBitmapContextGetHeight] but returns an error
// instead of panicking if CGBitmapContextGetHeight is unavailable at run time.
func TryCGBitmapContextGetHeight(context CGContextRef) (uintptr, error) {
	if _cGBitmapContextGetHeight == nil {
		return 0, symbolCallError("CGBitmapContextGetHeight", "10.2", _cGBitmapContextGetHeightErr)
	}
	return _cGBitmapContextGetHeight(context), nil
}

// CGBitmapContextGetHeight returns the height in pixels of a bitmap context.
//
// It panics if CGBitmapContextGetHeight is unavailable at run time;
// use [TryCGBitmapContextGetHeight] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/height
func CGBitmapContextGetHeight(context CGContextRef) uintptr {
	result, callErr := TryCGBitmapContextGetHeight(context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGBitmapContextGetWidth func(context CGContextRef) uintptr
var _cGBitmapContextGetWidthErr error

// TryCGBitmapContextGetWidth is like [CGBitmapContextGetWidth] but returns an error
// instead of panicking if CGBitmapContextGetWidth is unavailable at run time.
func TryCGBitmapContextGetWidth(context CGContextRef) (uintptr, error) {
	if _cGBitmapContextGetWidth == nil {
		return 0, symbolCallError("CGBitmapContextGetWidth", "10.2", _cGBitmapContextGetWidthErr)
	}
	return _cGBitmapContextGetWidth(context), nil
}

// CGBitmapContextGetWidth returns the width in pixels of a bitmap context.
//
// It panics if CGBitmapContextGetWidth is unavailable at run time;
// use [TryCGBitmapContextGetWidth] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/width
func CGBitmapContextGetWidth(context CGContextRef) uintptr {
	result, callErr := TryCGBitmapContextGetWidth(context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGCancelDisplayConfiguration func(config CGDisplayConfigRef) CGError
var _cGCancelDisplayConfigurationErr error

// TryCGCancelDisplayConfiguration is like [CGCancelDisplayConfiguration] but returns an error
// instead of panicking if CGCancelDisplayConfiguration is unavailable at run time.
func TryCGCancelDisplayConfiguration(config CGDisplayConfigRef) (CGError, error) {
	if _cGCancelDisplayConfiguration == nil {
		return *new(CGError), symbolCallError("CGCancelDisplayConfiguration", "10.0", _cGCancelDisplayConfigurationErr)
	}
	return _cGCancelDisplayConfiguration(config), nil
}

// CGCancelDisplayConfiguration cancels a set of display configuration changes.
//
// It panics if CGCancelDisplayConfiguration is unavailable at run time;
// use [TryCGCancelDisplayConfiguration] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGCancelDisplayConfiguration(_:)
func CGCancelDisplayConfiguration(config CGDisplayConfigRef) CGError {
	result, callErr := TryCGCancelDisplayConfiguration(config)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGCaptureAllDisplaysSymbol uintptr
var _cGCaptureAllDisplaysErr error

// TryCGCaptureAllDisplays is like [CGCaptureAllDisplays] but returns an error
// instead of panicking if CGCaptureAllDisplays is unavailable at run time.
func TryCGCaptureAllDisplays() (CGError, error) {
	if _cGCaptureAllDisplaysSymbol == 0 {
		return *new(CGError), symbolCallError("CGCaptureAllDisplays", "10.0", _cGCaptureAllDisplaysErr)
	}
	_r1 := appleffi.Call0(_cGCaptureAllDisplaysSymbol)
	return CGError(_r1), nil
}

// CGCaptureAllDisplays obtains exclusive use of all active displays, preventing other applications and system services from using the display or changing its configuration.
//
// It panics if CGCaptureAllDisplays is unavailable at run time;
// use [TryCGCaptureAllDisplays] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGCaptureAllDisplays()
func CGCaptureAllDisplays() CGError {
	result, callErr := TryCGCaptureAllDisplays()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGCaptureAllDisplaysWithOptionsSymbol uintptr
var _cGCaptureAllDisplaysWithOptionsErr error

// TryCGCaptureAllDisplaysWithOptions is like [CGCaptureAllDisplaysWithOptions] but returns an error
// instead of panicking if CGCaptureAllDisplaysWithOptions is unavailable at run time.
func TryCGCaptureAllDisplaysWithOptions(options CGCaptureOptions) (CGError, error) {
	if _cGCaptureAllDisplaysWithOptionsSymbol == 0 {
		return *new(CGError), symbolCallError("CGCaptureAllDisplaysWithOptions", "10.3", _cGCaptureAllDisplaysWithOptionsErr)
	}
	_r1 := appleffi.Call1(_cGCaptureAllDisplaysWithOptionsSymbol, uintptr(options))
	return CGError(_r1), nil
}

// CGCaptureAllDisplaysWithOptions captures all attached displays, using the specified options.
//
// It panics if CGCaptureAllDisplaysWithOptions is unavailable at run time;
// use [TryCGCaptureAllDisplaysWithOptions] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGCaptureAllDisplaysWithOptions(_:)
func CGCaptureAllDisplaysWithOptions(options CGCaptureOptions) CGError {
	result, callErr := TryCGCaptureAllDisplaysWithOptions(options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorConversionInfoConvertData func(info CGColorConversionInfoRef, width uintptr, height uintptr, dst_data unsafe.Pointer, dst_format CGColorBufferFormat, src_data unsafe.Pointer, src_format CGColorBufferFormat, options corefoundation.CFDictionaryRef) bool
var _cGColorConversionInfoConvertDataErr error

// TryCGColorConversionInfoConvertData is like [CGColorConversionInfoConvertData] but returns an error
// instead of panicking if CGColorConversionInfoConvertData is unavailable at run time.
func TryCGColorConversionInfoConvertData(info CGColorConversionInfoRef, width uintptr, height uintptr, dst_data unsafe.Pointer, dst_format CGColorBufferFormat, src_data unsafe.Pointer, src_format CGColorBufferFormat, options corefoundation.CFDictionaryRef) (bool, error) {
	if _cGColorConversionInfoConvertData == nil {
		return false, symbolCallError("CGColorConversionInfoConvertData", "15.0", _cGColorConversionInfoConvertDataErr)
	}
	return _cGColorConversionInfoConvertData(info, width, height, dst_data, dst_format, src_data, src_format, options), nil
}

// CGColorConversionInfoConvertData.
//
// It panics if CGColorConversionInfoConvertData is unavailable at run time;
// use [TryCGColorConversionInfoConvertData] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorConversionInfo/convert(width:height:to:format:from:format:options:)
func CGColorConversionInfoConvertData(info CGColorConversionInfoRef, width uintptr, height uintptr, dst_data unsafe.Pointer, dst_format CGColorBufferFormat, src_data unsafe.Pointer, src_format CGColorBufferFormat, options corefoundation.CFDictionaryRef) bool {
	result, callErr := TryCGColorConversionInfoConvertData(info, width, height, dst_data, dst_format, src_data, src_format, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorConversionInfoCreate func(src CGColorSpaceRef, dst CGColorSpaceRef) CGColorConversionInfoRef
var _cGColorConversionInfoCreateErr error

// TryCGColorConversionInfoCreate is like [CGColorConversionInfoCreate] but returns an error
// instead of panicking if CGColorConversionInfoCreate is unavailable at run time.
func TryCGColorConversionInfoCreate(src CGColorSpaceRef, dst CGColorSpaceRef) (CGColorConversionInfoRef, error) {
	if _cGColorConversionInfoCreate == nil {
		return *new(CGColorConversionInfoRef), symbolCallError("CGColorConversionInfoCreate", "10.12", _cGColorConversionInfoCreateErr)
	}
	return _cGColorConversionInfoCreate(src, dst), nil
}

// CGColorConversionInfoCreate creates a conversion between two specified color spaces.
//
// It panics if CGColorConversionInfoCreate is unavailable at run time;
// use [TryCGColorConversionInfoCreate] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorConversionInfo/init(src:dst:)
func CGColorConversionInfoCreate(src CGColorSpaceRef, dst CGColorSpaceRef) CGColorConversionInfoRef {
	result, callErr := TryCGColorConversionInfoCreate(src, dst)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorConversionInfoCreateForToneMapping func(from CGColorSpaceRef, source_headroom float32, to CGColorSpaceRef, target_headroom float32, method CGToneMapping, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) CGColorConversionInfoRef
var _cGColorConversionInfoCreateForToneMappingErr error

// TryCGColorConversionInfoCreateForToneMapping is like [CGColorConversionInfoCreateForToneMapping] but returns an error
// instead of panicking if CGColorConversionInfoCreateForToneMapping is unavailable at run time.
func TryCGColorConversionInfoCreateForToneMapping(from CGColorSpaceRef, source_headroom float32, to CGColorSpaceRef, target_headroom float32, method CGToneMapping, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) (CGColorConversionInfoRef, error) {
	if _cGColorConversionInfoCreateForToneMapping == nil {
		return *new(CGColorConversionInfoRef), symbolCallError("CGColorConversionInfoCreateForToneMapping", "15.0", _cGColorConversionInfoCreateForToneMappingErr)
	}
	return _cGColorConversionInfoCreateForToneMapping(from, source_headroom, to, target_headroom, method, options, err), nil
}

// CGColorConversionInfoCreateForToneMapping.
//
// It panics if CGColorConversionInfoCreateForToneMapping is unavailable at run time;
// use [TryCGColorConversionInfoCreateForToneMapping] to get an error instead.
//
// Introduced in macOS 15.0.
//
// Deprecated: declared Swift name 'init(src:srcHeadroom:dst:dstHeadroom:toneMapping:options:)' was adjusted to 'init(src:srcHeadroom:dst:dstHeadroom:toneMapping:options:_:)' because it does not have the correct number of parameters (6 vs. 7); please report this to its maintainer
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorConversionInfo/init(src:srcHeadroom:dst:dstHeadroom:toneMapping:options:_:)
func CGColorConversionInfoCreateForToneMapping(from CGColorSpaceRef, source_headroom float32, to CGColorSpaceRef, target_headroom float32, method CGToneMapping, options corefoundation.CFDictionaryRef, err *corefoundation.CFErrorRef) CGColorConversionInfoRef {
	result, callErr := TryCGColorConversionInfoCreateForToneMapping(from, source_headroom, to, target_headroom, method, options, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorConversionInfoCreateFromList func(options corefoundation.CFDictionaryRef, arg1 CGColorSpaceRef, arg2 CGColorConversionInfoTransformType, arg3 CGColorRenderingIntent) CGColorConversionInfoRef
var _cGColorConversionInfoCreateFromListErr error

// TryCGColorConversionInfoCreateFromList is like [CGColorConversionInfoCreateFromList] but returns an error
// instead of panicking if CGColorConversionInfoCreateFromList is unavailable at run time.
func TryCGColorConversionInfoCreateFromList(options corefoundation.CFDictionaryRef, arg1 CGColorSpaceRef, arg2 CGColorConversionInfoTransformType, arg3 CGColorRenderingIntent) (CGColorConversionInfoRef, error) {
	if _cGColorConversionInfoCreateFromList == nil {
		return *new(CGColorConversionInfoRef), symbolCallError("CGColorConversionInfoCreateFromList", "10.12", _cGColorConversionInfoCreateFromListErr)
	}
	return _cGColorConversionInfoCreateFromList(options, arg1, arg2, arg3), nil
}

// CGColorConversionInfoCreateFromList creates a conversion between an arbitrary number of specified color spaces.
//
// It panics if CGColorConversionInfoCreateFromList is unavailable at run time;
// use [TryCGColorConversionInfoCreateFromList] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorConversionInfoCreateFromList
func CGColorConversionInfoCreateFromList(options corefoundation.CFDictionaryRef, arg1 CGColorSpaceRef, arg2 CGColorConversionInfoTransformType, arg3 CGColorRenderingIntent) CGColorConversionInfoRef {
	result, callErr := TryCGColorConversionInfoCreateFromList(options, arg1, arg2, arg3)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorConversionInfoCreateFromListWithArguments func(options corefoundation.CFDictionaryRef, arg1 CGColorSpaceRef, arg2 CGColorConversionInfoTransformType, arg3 CGColorRenderingIntent, arg4 kernel.Va_list) CGColorConversionInfoRef
var _cGColorConversionInfoCreateFromListWithArgumentsErr error

// TryCGColorConversionInfoCreateFromListWithArguments is like [CGColorConversionInfoCreateFromListWithArguments] but returns an error
// instead of panicking if CGColorConversionInfoCreateFromListWithArguments is unavailable at run time.
func TryCGColorConversionInfoCreateFromListWithArguments(options corefoundation.CFDictionaryRef, arg1 CGColorSpaceRef, arg2 CGColorConversionInfoTransformType, arg3 CGColorRenderingIntent, arg4 kernel.Va_list) (CGColorConversionInfoRef, error) {
	if _cGColorConversionInfoCreateFromListWithArguments == nil {
		return *new(CGColorConversionInfoRef), symbolCallError("CGColorConversionInfoCreateFromListWithArguments", "10.13", _cGColorConversionInfoCreateFromListWithArgumentsErr)
	}
	return _cGColorConversionInfoCreateFromListWithArguments(options, arg1, arg2, arg3, arg4), nil
}

// CGColorConversionInfoCreateFromListWithArguments.
//
// It panics if CGColorConversionInfoCreateFromListWithArguments is unavailable at run time;
// use [TryCGColorConversionInfoCreateFromListWithArguments] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorConversionInfoCreateFromListWithArguments
func CGColorConversionInfoCreateFromListWithArguments(options corefoundation.CFDictionaryRef, arg1 CGColorSpaceRef, arg2 CGColorConversionInfoTransformType, arg3 CGColorRenderingIntent, arg4 kernel.Va_list) CGColorConversionInfoRef {
	result, callErr := TryCGColorConversionInfoCreateFromListWithArguments(options, arg1, arg2, arg3, arg4)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorConversionInfoCreateWithOptions func(src CGColorSpaceRef, dst CGColorSpaceRef, options corefoundation.CFDictionaryRef) CGColorConversionInfoRef
var _cGColorConversionInfoCreateWithOptionsErr error

// TryCGColorConversionInfoCreateWithOptions is like [CGColorConversionInfoCreateWithOptions] but returns an error
// instead of panicking if CGColorConversionInfoCreateWithOptions is unavailable at run time.
func TryCGColorConversionInfoCreateWithOptions(src CGColorSpaceRef, dst CGColorSpaceRef, options corefoundation.CFDictionaryRef) (CGColorConversionInfoRef, error) {
	if _cGColorConversionInfoCreateWithOptions == nil {
		return *new(CGColorConversionInfoRef), symbolCallError("CGColorConversionInfoCreateWithOptions", "10.14.6", _cGColorConversionInfoCreateWithOptionsErr)
	}
	return _cGColorConversionInfoCreateWithOptions(src, dst, options), nil
}

// CGColorConversionInfoCreateWithOptions.
//
// It panics if CGColorConversionInfoCreateWithOptions is unavailable at run time;
// use [TryCGColorConversionInfoCreateWithOptions] to get an error instead.
//
// Introduced in macOS 10.14.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorConversionInfo/init(optionsSrc:dst:options:)
func CGColorConversionInfoCreateWithOptions(src CGColorSpaceRef, dst CGColorSpaceRef, options corefoundation.CFDictionaryRef) CGColorConversionInfoRef {
	result, callErr := TryCGColorConversionInfoCreateWithOptions(src, dst, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorConversionInfoGetTypeIDSymbol uintptr
var _cGColorConversionInfoGetTypeIDErr error

// TryCGColorConversionInfoGetTypeID is like [CGColorConversionInfoGetTypeID] but returns an error
// instead of panicking if CGColorConversionInfoGetTypeID is unavailable at run time.
func TryCGColorConversionInfoGetTypeID() (uint, error) {
	if _cGColorConversionInfoGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGColorConversionInfoGetTypeID", "", _cGColorConversionInfoGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGColorConversionInfoGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGColorConversionInfoGetTypeID returns the Core Foundation type identifier for a color conversion info data type.
//
// It panics if CGColorConversionInfoGetTypeID is unavailable at run time;
// use [TryCGColorConversionInfoGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorConversionInfo/typeID
func CGColorConversionInfoGetTypeID() uint {
	result, callErr := TryCGColorConversionInfoGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorCreate func(space CGColorSpaceRef, components *float64) CGColorRef
var _cGColorCreateErr error

// TryCGColorCreate is like [CGColorCreate] but returns an error
// instead of panicking if CGColorCreate is unavailable at run time.
func TryCGColorCreate(space CGColorSpaceRef, components *float64) (CGColorRef, error) {
	if _cGColorCreate == nil {
		return *new(CGColorRef), symbolCallError("CGColorCreate", "10.3", _cGColorCreateErr)
	}
	return _cGColorCreate(space, components), nil
}

// CGColorCreate creates a color using a list of intensity values (including alpha) and an associated color space.
//
// It panics if CGColorCreate is unavailable at run time;
// use [TryCGColorCreate] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/init(colorSpace:components:)
func CGColorCreate(space CGColorSpaceRef, components *float64) CGColorRef {
	result, callErr := TryCGColorCreate(space, components)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorCreateCopy func(color CGColorRef) CGColorRef
var _cGColorCreateCopyErr error

// TryCGColorCreateCopy is like [CGColorCreateCopy] but returns an error
// instead of panicking if CGColorCreateCopy is unavailable at run time.
func TryCGColorCreateCopy(color CGColorRef) (CGColorRef, error) {
	if _cGColorCreateCopy == nil {
		return *new(CGColorRef), symbolCallError("CGColorCreateCopy", "10.3", _cGColorCreateCopyErr)
	}
	return _cGColorCreateCopy(color), nil
}

// CGColorCreateCopy creates a copy of an existing color.
//
// It panics if CGColorCreateCopy is unavailable at run time;
// use [TryCGColorCreateCopy] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/copy()
func CGColorCreateCopy(color CGColorRef) CGColorRef {
	result, callErr := TryCGColorCreateCopy(color)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorCreateCopyByMatchingToColorSpace func(arg0 CGColorSpaceRef, intent CGColorRenderingIntent, color CGColorRef, options corefoundation.CFDictionaryRef) CGColorRef
var _cGColorCreateCopyByMatchingToColorSpaceErr error

// TryCGColorCreateCopyByMatchingToColorSpace is like [CGColorCreateCopyByMatchingToColorSpace] but returns an error
// instead of panicking if CGColorCreateCopyByMatchingToColorSpace is unavailable at run time.
func TryCGColorCreateCopyByMatchingToColorSpace(arg0 CGColorSpaceRef, intent CGColorRenderingIntent, color CGColorRef, options corefoundation.CFDictionaryRef) (CGColorRef, error) {
	if _cGColorCreateCopyByMatchingToColorSpace == nil {
		return *new(CGColorRef), symbolCallError("CGColorCreateCopyByMatchingToColorSpace", "10.11", _cGColorCreateCopyByMatchingToColorSpaceErr)
	}
	return _cGColorCreateCopyByMatchingToColorSpace(arg0, intent, color, options), nil
}

// CGColorCreateCopyByMatchingToColorSpace creates a new color in a different color space that matches the provided color.
//
// It panics if CGColorCreateCopyByMatchingToColorSpace is unavailable at run time;
// use [TryCGColorCreateCopyByMatchingToColorSpace] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/converted(to:intent:options:)
func CGColorCreateCopyByMatchingToColorSpace(arg0 CGColorSpaceRef, intent CGColorRenderingIntent, color CGColorRef, options corefoundation.CFDictionaryRef) CGColorRef {
	result, callErr := TryCGColorCreateCopyByMatchingToColorSpace(arg0, intent, color, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorCreateCopyWithAlpha func(color CGColorRef, alpha float64) CGColorRef
var _cGColorCreateCopyWithAlphaErr error

// TryCGColorCreateCopyWithAlpha is like [CGColorCreateCopyWithAlpha] but returns an error
// instead of panicking if CGColorCreateCopyWithAlpha is unavailable at run time.
func TryCGColorCreateCopyWithAlpha(color CGColorRef, alpha float64) (CGColorRef, error) {
	if _cGColorCreateCopyWithAlpha == nil {
		return *new(CGColorRef), symbolCallError("CGColorCreateCopyWithAlpha", "10.3", _cGColorCreateCopyWithAlphaErr)
	}
	return _cGColorCreateCopyWithAlpha(color, alpha), nil
}

// CGColorCreateCopyWithAlpha creates a copy of an existing color, substituting a new alpha value.
//
// It panics if CGColorCreateCopyWithAlpha is unavailable at run time;
// use [TryCGColorCreateCopyWithAlpha] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/copy(alpha:)
func CGColorCreateCopyWithAlpha(color CGColorRef, alpha float64) CGColorRef {
	result, callErr := TryCGColorCreateCopyWithAlpha(color, alpha)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorCreateGenericCMYK func(cyan float64, magenta float64, yellow float64, black float64, alpha float64) CGColorRef
var _cGColorCreateGenericCMYKErr error

// TryCGColorCreateGenericCMYK is like [CGColorCreateGenericCMYK] but returns an error
// instead of panicking if CGColorCreateGenericCMYK is unavailable at run time.
func TryCGColorCreateGenericCMYK(cyan float64, magenta float64, yellow float64, black float64, alpha float64) (CGColorRef, error) {
	if _cGColorCreateGenericCMYK == nil {
		return *new(CGColorRef), symbolCallError("CGColorCreateGenericCMYK", "10.5", _cGColorCreateGenericCMYKErr)
	}
	return _cGColorCreateGenericCMYK(cyan, magenta, yellow, black, alpha), nil
}

// CGColorCreateGenericCMYK creates a color in the Generic CMYK color space.
//
// It panics if CGColorCreateGenericCMYK is unavailable at run time;
// use [TryCGColorCreateGenericCMYK] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/init(genericCMYKCyan:magenta:yellow:black:alpha:)
func CGColorCreateGenericCMYK(cyan float64, magenta float64, yellow float64, black float64, alpha float64) CGColorRef {
	result, callErr := TryCGColorCreateGenericCMYK(cyan, magenta, yellow, black, alpha)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorCreateGenericGray func(gray float64, alpha float64) CGColorRef
var _cGColorCreateGenericGrayErr error

// TryCGColorCreateGenericGray is like [CGColorCreateGenericGray] but returns an error
// instead of panicking if CGColorCreateGenericGray is unavailable at run time.
func TryCGColorCreateGenericGray(gray float64, alpha float64) (CGColorRef, error) {
	if _cGColorCreateGenericGray == nil {
		return *new(CGColorRef), symbolCallError("CGColorCreateGenericGray", "10.5", _cGColorCreateGenericGrayErr)
	}
	return _cGColorCreateGenericGray(gray, alpha), nil
}

// CGColorCreateGenericGray creates a color in the Generic gray color space.
//
// It panics if CGColorCreateGenericGray is unavailable at run time;
// use [TryCGColorCreateGenericGray] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/init(gray:alpha:)
func CGColorCreateGenericGray(gray float64, alpha float64) CGColorRef {
	result, callErr := TryCGColorCreateGenericGray(gray, alpha)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorCreateGenericGrayGamma2_2 func(gray float64, alpha float64) CGColorRef
var _cGColorCreateGenericGrayGamma2_2Err error

// TryCGColorCreateGenericGrayGamma2_2 is like [CGColorCreateGenericGrayGamma2_2] but returns an error
// instead of panicking if CGColorCreateGenericGrayGamma2_2 is unavailable at run time.
func TryCGColorCreateGenericGrayGamma2_2(gray float64, alpha float64) (CGColorRef, error) {
	if _cGColorCreateGenericGrayGamma2_2 == nil {
		return *new(CGColorRef), symbolCallError("CGColorCreateGenericGrayGamma2_2", "10.15", _cGColorCreateGenericGrayGamma2_2Err)
	}
	return _cGColorCreateGenericGrayGamma2_2(gray, alpha), nil
}

// CGColorCreateGenericGrayGamma2_2 creates a color in the Generic gray color space with a gamma ramp of 2.2.
//
// It panics if CGColorCreateGenericGrayGamma2_2 is unavailable at run time;
// use [TryCGColorCreateGenericGrayGamma2_2] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/init(genericGrayGamma2_2Gray:alpha:)
func CGColorCreateGenericGrayGamma2_2(gray float64, alpha float64) CGColorRef {
	result, callErr := TryCGColorCreateGenericGrayGamma2_2(gray, alpha)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorCreateGenericRGB func(red float64, green float64, blue float64, alpha float64) CGColorRef
var _cGColorCreateGenericRGBErr error

// TryCGColorCreateGenericRGB is like [CGColorCreateGenericRGB] but returns an error
// instead of panicking if CGColorCreateGenericRGB is unavailable at run time.
func TryCGColorCreateGenericRGB(red float64, green float64, blue float64, alpha float64) (CGColorRef, error) {
	if _cGColorCreateGenericRGB == nil {
		return *new(CGColorRef), symbolCallError("CGColorCreateGenericRGB", "10.5", _cGColorCreateGenericRGBErr)
	}
	return _cGColorCreateGenericRGB(red, green, blue, alpha), nil
}

// CGColorCreateGenericRGB creates a color in the Generic RGB color space.
//
// It panics if CGColorCreateGenericRGB is unavailable at run time;
// use [TryCGColorCreateGenericRGB] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/init(red:green:blue:alpha:)
func CGColorCreateGenericRGB(red float64, green float64, blue float64, alpha float64) CGColorRef {
	result, callErr := TryCGColorCreateGenericRGB(red, green, blue, alpha)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorCreateSRGB func(red float64, green float64, blue float64, alpha float64) CGColorRef
var _cGColorCreateSRGBErr error

// TryCGColorCreateSRGB is like [CGColorCreateSRGB] but returns an error
// instead of panicking if CGColorCreateSRGB is unavailable at run time.
func TryCGColorCreateSRGB(red float64, green float64, blue float64, alpha float64) (CGColorRef, error) {
	if _cGColorCreateSRGB == nil {
		return *new(CGColorRef), symbolCallError("CGColorCreateSRGB", "10.15", _cGColorCreateSRGBErr)
	}
	return _cGColorCreateSRGB(red, green, blue, alpha), nil
}

// CGColorCreateSRGB creates a color in the sRGB color space.
//
// It panics if CGColorCreateSRGB is unavailable at run time;
// use [TryCGColorCreateSRGB] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/init(srgbRed:green:blue:alpha:)
func CGColorCreateSRGB(red float64, green float64, blue float64, alpha float64) CGColorRef {
	result, callErr := TryCGColorCreateSRGB(red, green, blue, alpha)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorCreateWithContentHeadroom func(headroom float32, space CGColorSpaceRef, red float64, green float64, blue float64, alpha float64) CGColorRef
var _cGColorCreateWithContentHeadroomErr error

// TryCGColorCreateWithContentHeadroom is like [CGColorCreateWithContentHeadroom] but returns an error
// instead of panicking if CGColorCreateWithContentHeadroom is unavailable at run time.
func TryCGColorCreateWithContentHeadroom(headroom float32, space CGColorSpaceRef, red float64, green float64, blue float64, alpha float64) (CGColorRef, error) {
	if _cGColorCreateWithContentHeadroom == nil {
		return *new(CGColorRef), symbolCallError("CGColorCreateWithContentHeadroom", "26.0", _cGColorCreateWithContentHeadroomErr)
	}
	return _cGColorCreateWithContentHeadroom(headroom, space, red, green, blue, alpha), nil
}

// CGColorCreateWithContentHeadroom.
//
// It panics if CGColorCreateWithContentHeadroom is unavailable at run time;
// use [TryCGColorCreateWithContentHeadroom] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/init(headroom:colorSpace:red:green:blue:alpha:)
func CGColorCreateWithContentHeadroom(headroom float32, space CGColorSpaceRef, red float64, green float64, blue float64, alpha float64) CGColorRef {
	result, callErr := TryCGColorCreateWithContentHeadroom(headroom, space, red, green, blue, alpha)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorCreateWithPattern func(space CGColorSpaceRef, pattern CGPatternRef, components *float64) CGColorRef
var _cGColorCreateWithPatternErr error

// TryCGColorCreateWithPattern is like [CGColorCreateWithPattern] but returns an error
// instead of panicking if CGColorCreateWithPattern is unavailable at run time.
func TryCGColorCreateWithPattern(space CGColorSpaceRef, pattern CGPatternRef, components *float64) (CGColorRef, error) {
	if _cGColorCreateWithPattern == nil {
		return *new(CGColorRef), symbolCallError("CGColorCreateWithPattern", "10.3", _cGColorCreateWithPatternErr)
	}
	return _cGColorCreateWithPattern(space, pattern, components), nil
}

// CGColorCreateWithPattern creates a color using a list of intensity values (including alpha), a pattern color space, and a pattern.
//
// It panics if CGColorCreateWithPattern is unavailable at run time;
// use [TryCGColorCreateWithPattern] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/init(patternSpace:pattern:components:)
func CGColorCreateWithPattern(space CGColorSpaceRef, pattern CGPatternRef, components *float64) CGColorRef {
	result, callErr := TryCGColorCreateWithPattern(space, pattern, components)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorEqualToColor func(color1 CGColorRef, color2 CGColorRef) bool
var _cGColorEqualToColorErr error

// TryCGColorEqualToColor is like [CGColorEqualToColor] but returns an error
// instead of panicking if CGColorEqualToColor is unavailable at run time.
func TryCGColorEqualToColor(color1 CGColorRef, color2 CGColorRef) (bool, error) {
	if _cGColorEqualToColor == nil {
		return false, symbolCallError("CGColorEqualToColor", "10.3", _cGColorEqualToColorErr)
	}
	return _cGColorEqualToColor(color1, color2), nil
}

// CGColorEqualToColor indicates whether two colors are equal.
//
// It panics if CGColorEqualToColor is unavailable at run time;
// use [TryCGColorEqualToColor] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorEqualToColor
func CGColorEqualToColor(color1 CGColorRef, color2 CGColorRef) bool {
	result, callErr := TryCGColorEqualToColor(color1, color2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorGetAlpha func(color CGColorRef) float64
var _cGColorGetAlphaErr error

// TryCGColorGetAlpha is like [CGColorGetAlpha] but returns an error
// instead of panicking if CGColorGetAlpha is unavailable at run time.
func TryCGColorGetAlpha(color CGColorRef) (float64, error) {
	if _cGColorGetAlpha == nil {
		return 0.0, symbolCallError("CGColorGetAlpha", "10.3", _cGColorGetAlphaErr)
	}
	return _cGColorGetAlpha(color), nil
}

// CGColorGetAlpha returns the value of the alpha component associated with a color.
//
// It panics if CGColorGetAlpha is unavailable at run time;
// use [TryCGColorGetAlpha] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/alpha
func CGColorGetAlpha(color CGColorRef) float64 {
	result, callErr := TryCGColorGetAlpha(color)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorGetColorSpace func(color CGColorRef) CGColorSpaceRef
var _cGColorGetColorSpaceErr error

// TryCGColorGetColorSpace is like [CGColorGetColorSpace] but returns an error
// instead of panicking if CGColorGetColorSpace is unavailable at run time.
func TryCGColorGetColorSpace(color CGColorRef) (CGColorSpaceRef, error) {
	if _cGColorGetColorSpace == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorGetColorSpace", "10.3", _cGColorGetColorSpaceErr)
	}
	return _cGColorGetColorSpace(color), nil
}

// CGColorGetColorSpace returns the color space associated with a color.
//
// It panics if CGColorGetColorSpace is unavailable at run time;
// use [TryCGColorGetColorSpace] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/colorSpace
func CGColorGetColorSpace(color CGColorRef) CGColorSpaceRef {
	result, callErr := TryCGColorGetColorSpace(color)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorGetComponents func(color CGColorRef) *float64
var _cGColorGetComponentsErr error

// TryCGColorGetComponents is like [CGColorGetComponents] but returns an error
// instead of panicking if CGColorGetComponents is unavailable at run time.
func TryCGColorGetComponents(color CGColorRef) (*float64, error) {
	if _cGColorGetComponents == nil {
		return nil, symbolCallError("CGColorGetComponents", "10.3", _cGColorGetComponentsErr)
	}
	return _cGColorGetComponents(color), nil
}

// CGColorGetComponents returns the values of the color components (including alpha) associated with a color.
//
// It panics if CGColorGetComponents is unavailable at run time;
// use [TryCGColorGetComponents] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorGetComponents
func CGColorGetComponents(color CGColorRef) *float64 {
	result, callErr := TryCGColorGetComponents(color)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorGetConstantColor func(colorName corefoundation.CFStringRef) CGColorRef
var _cGColorGetConstantColorErr error

// TryCGColorGetConstantColor is like [CGColorGetConstantColor] but returns an error
// instead of panicking if CGColorGetConstantColor is unavailable at run time.
func TryCGColorGetConstantColor(colorName corefoundation.CFStringRef) (CGColorRef, error) {
	if _cGColorGetConstantColor == nil {
		return *new(CGColorRef), symbolCallError("CGColorGetConstantColor", "10.5", _cGColorGetConstantColorErr)
	}
	return _cGColorGetConstantColor(colorName), nil
}

// CGColorGetConstantColor returns a color object that represents a constant color.
//
// It panics if CGColorGetConstantColor is unavailable at run time;
// use [TryCGColorGetConstantColor] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorGetConstantColor
func CGColorGetConstantColor(colorName corefoundation.CFStringRef) CGColorRef {
	result, callErr := TryCGColorGetConstantColor(colorName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorGetContentHeadroom func(color CGColorRef) float32
var _cGColorGetContentHeadroomErr error

// TryCGColorGetContentHeadroom is like [CGColorGetContentHeadroom] but returns an error
// instead of panicking if CGColorGetContentHeadroom is unavailable at run time.
func TryCGColorGetContentHeadroom(color CGColorRef) (float32, error) {
	if _cGColorGetContentHeadroom == nil {
		return 0.0, symbolCallError("CGColorGetContentHeadroom", "26.0", _cGColorGetContentHeadroomErr)
	}
	return _cGColorGetContentHeadroom(color), nil
}

// CGColorGetContentHeadroom.
//
// It panics if CGColorGetContentHeadroom is unavailable at run time;
// use [TryCGColorGetContentHeadroom] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/contentHeadroom
func CGColorGetContentHeadroom(color CGColorRef) float32 {
	result, callErr := TryCGColorGetContentHeadroom(color)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorGetNumberOfComponents func(color CGColorRef) uintptr
var _cGColorGetNumberOfComponentsErr error

// TryCGColorGetNumberOfComponents is like [CGColorGetNumberOfComponents] but returns an error
// instead of panicking if CGColorGetNumberOfComponents is unavailable at run time.
func TryCGColorGetNumberOfComponents(color CGColorRef) (uintptr, error) {
	if _cGColorGetNumberOfComponents == nil {
		return 0, symbolCallError("CGColorGetNumberOfComponents", "10.3", _cGColorGetNumberOfComponentsErr)
	}
	return _cGColorGetNumberOfComponents(color), nil
}

// CGColorGetNumberOfComponents returns the number of color components (including alpha) associated with a color.
//
// It panics if CGColorGetNumberOfComponents is unavailable at run time;
// use [TryCGColorGetNumberOfComponents] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/numberOfComponents
func CGColorGetNumberOfComponents(color CGColorRef) uintptr {
	result, callErr := TryCGColorGetNumberOfComponents(color)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorGetPattern func(color CGColorRef) CGPatternRef
var _cGColorGetPatternErr error

// TryCGColorGetPattern is like [CGColorGetPattern] but returns an error
// instead of panicking if CGColorGetPattern is unavailable at run time.
func TryCGColorGetPattern(color CGColorRef) (CGPatternRef, error) {
	if _cGColorGetPattern == nil {
		return *new(CGPatternRef), symbolCallError("CGColorGetPattern", "10.3", _cGColorGetPatternErr)
	}
	return _cGColorGetPattern(color), nil
}

// CGColorGetPattern returns the pattern associated with a color in a pattern color space.
//
// It panics if CGColorGetPattern is unavailable at run time;
// use [TryCGColorGetPattern] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/pattern
func CGColorGetPattern(color CGColorRef) CGPatternRef {
	result, callErr := TryCGColorGetPattern(color)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorGetTypeIDSymbol uintptr
var _cGColorGetTypeIDErr error

// TryCGColorGetTypeID is like [CGColorGetTypeID] but returns an error
// instead of panicking if CGColorGetTypeID is unavailable at run time.
func TryCGColorGetTypeID() (uint, error) {
	if _cGColorGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGColorGetTypeID", "10.3", _cGColorGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGColorGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGColorGetTypeID returns the Core Foundation type identifier for a color data type.
//
// It panics if CGColorGetTypeID is unavailable at run time;
// use [TryCGColorGetTypeID] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColor/typeID
func CGColorGetTypeID() uint {
	result, callErr := TryCGColorGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorRelease func(color CGColorRef)
var _cGColorReleaseErr error

// TryCGColorRelease is like [CGColorRelease] but returns an error
// instead of panicking if CGColorRelease is unavailable at run time.
func TryCGColorRelease(color CGColorRef) error {
	if _cGColorRelease == nil {
		return symbolCallError("CGColorRelease", "10.3", _cGColorReleaseErr)
	}
	_cGColorRelease(color)
	return nil
}

// CGColorRelease decrements the retain count of a color.
//
// It panics if CGColorRelease is unavailable at run time;
// use [TryCGColorRelease] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorRelease
func CGColorRelease(color CGColorRef) {
	if callErr := TryCGColorRelease(color); callErr != nil {
		panic(callErr)
	}
}

var _cGColorRetain func(color CGColorRef) CGColorRef
var _cGColorRetainErr error

// TryCGColorRetain is like [CGColorRetain] but returns an error
// instead of panicking if CGColorRetain is unavailable at run time.
func TryCGColorRetain(color CGColorRef) (CGColorRef, error) {
	if _cGColorRetain == nil {
		return *new(CGColorRef), symbolCallError("CGColorRetain", "10.3", _cGColorRetainErr)
	}
	return _cGColorRetain(color), nil
}

// CGColorRetain increments the retain count of a color.
//
// It panics if CGColorRetain is unavailable at run time;
// use [TryCGColorRetain] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorRetain
func CGColorRetain(color CGColorRef) CGColorRef {
	result, callErr := TryCGColorRetain(color)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCopyBaseColorSpace func(space CGColorSpaceRef) CGColorSpaceRef
var _cGColorSpaceCopyBaseColorSpaceErr error

// TryCGColorSpaceCopyBaseColorSpace is like [CGColorSpaceCopyBaseColorSpace] but returns an error
// instead of panicking if CGColorSpaceCopyBaseColorSpace is unavailable at run time.
func TryCGColorSpaceCopyBaseColorSpace(space CGColorSpaceRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceCopyBaseColorSpace == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCopyBaseColorSpace", "15.0", _cGColorSpaceCopyBaseColorSpaceErr)
	}
	return _cGColorSpaceCopyBaseColorSpace(space), nil
}

// CGColorSpaceCopyBaseColorSpace.
//
// It panics if CGColorSpaceCopyBaseColorSpace is unavailable at run time;
// use [TryCGColorSpaceCopyBaseColorSpace] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceCopyBaseColorSpace(_:)
func CGColorSpaceCopyBaseColorSpace(space CGColorSpaceRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCopyBaseColorSpace(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCopyICCData func(space CGColorSpaceRef) corefoundation.CFDataRef
var _cGColorSpaceCopyICCDataErr error

// TryCGColorSpaceCopyICCData is like [CGColorSpaceCopyICCData] but returns an error
// instead of panicking if CGColorSpaceCopyICCData is unavailable at run time.
func TryCGColorSpaceCopyICCData(space CGColorSpaceRef) (corefoundation.CFDataRef, error) {
	if _cGColorSpaceCopyICCData == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("CGColorSpaceCopyICCData", "10.12", _cGColorSpaceCopyICCDataErr)
	}
	return _cGColorSpaceCopyICCData(space), nil
}

// CGColorSpaceCopyICCData returns a copy of the ICC profile data of the provided color space.
//
// It panics if CGColorSpaceCopyICCData is unavailable at run time;
// use [TryCGColorSpaceCopyICCData] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/copyICCData()
func CGColorSpaceCopyICCData(space CGColorSpaceRef) corefoundation.CFDataRef {
	result, callErr := TryCGColorSpaceCopyICCData(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCopyICCProfile func(space CGColorSpaceRef) corefoundation.CFDataRef
var _cGColorSpaceCopyICCProfileErr error

// TryCGColorSpaceCopyICCProfile is like [CGColorSpaceCopyICCProfile] but returns an error
// instead of panicking if CGColorSpaceCopyICCProfile is unavailable at run time.
func TryCGColorSpaceCopyICCProfile(space CGColorSpaceRef) (corefoundation.CFDataRef, error) {
	if _cGColorSpaceCopyICCProfile == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("CGColorSpaceCopyICCProfile", "10.5", _cGColorSpaceCopyICCProfileErr)
	}
	return _cGColorSpaceCopyICCProfile(space), nil
}

// CGColorSpaceCopyICCProfile returns a copy of the ICC profile of the provided color space.
//
// It panics if CGColorSpaceCopyICCProfile is unavailable at run time;
// use [TryCGColorSpaceCopyICCProfile] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 10.13. Use [copyICCData()](<https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/copyICCData()>) instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/iccData
func CGColorSpaceCopyICCProfile(space CGColorSpaceRef) corefoundation.CFDataRef {
	result, callErr := TryCGColorSpaceCopyICCProfile(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCopyName func(space CGColorSpaceRef) corefoundation.CFStringRef
var _cGColorSpaceCopyNameErr error

// TryCGColorSpaceCopyName is like [CGColorSpaceCopyName] but returns an error
// instead of panicking if CGColorSpaceCopyName is unavailable at run time.
func TryCGColorSpaceCopyName(space CGColorSpaceRef) (corefoundation.CFStringRef, error) {
	if _cGColorSpaceCopyName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGColorSpaceCopyName", "10.6", _cGColorSpaceCopyNameErr)
	}
	return _cGColorSpaceCopyName(space), nil
}

// CGColorSpaceCopyName returns the name used to create the specified color space.
//
// It panics if CGColorSpaceCopyName is unavailable at run time;
// use [TryCGColorSpaceCopyName] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/name
func CGColorSpaceCopyName(space CGColorSpaceRef) corefoundation.CFStringRef {
	result, callErr := TryCGColorSpaceCopyName(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCopyPropertyList func(space CGColorSpaceRef) corefoundation.CFPropertyListRef
var _cGColorSpaceCopyPropertyListErr error

// TryCGColorSpaceCopyPropertyList is like [CGColorSpaceCopyPropertyList] but returns an error
// instead of panicking if CGColorSpaceCopyPropertyList is unavailable at run time.
func TryCGColorSpaceCopyPropertyList(space CGColorSpaceRef) (corefoundation.CFPropertyListRef, error) {
	if _cGColorSpaceCopyPropertyList == nil {
		return *new(corefoundation.CFPropertyListRef), symbolCallError("CGColorSpaceCopyPropertyList", "10.12", _cGColorSpaceCopyPropertyListErr)
	}
	return _cGColorSpaceCopyPropertyList(space), nil
}

// CGColorSpaceCopyPropertyList returns a copy of the color space’s properties.
//
// It panics if CGColorSpaceCopyPropertyList is unavailable at run time;
// use [TryCGColorSpaceCopyPropertyList] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/copyPropertyList()
func CGColorSpaceCopyPropertyList(space CGColorSpaceRef) corefoundation.CFPropertyListRef {
	result, callErr := TryCGColorSpaceCopyPropertyList(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateCalibratedGray func(whitePoint *float64, blackPoint *float64, gamma float64) CGColorSpaceRef
var _cGColorSpaceCreateCalibratedGrayErr error

// TryCGColorSpaceCreateCalibratedGray is like [CGColorSpaceCreateCalibratedGray] but returns an error
// instead of panicking if CGColorSpaceCreateCalibratedGray is unavailable at run time.
func TryCGColorSpaceCreateCalibratedGray(whitePoint *float64, blackPoint *float64, gamma float64) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateCalibratedGray == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateCalibratedGray", "10.0", _cGColorSpaceCreateCalibratedGrayErr)
	}
	return _cGColorSpaceCreateCalibratedGray(whitePoint, blackPoint, gamma), nil
}

// CGColorSpaceCreateCalibratedGray creates a calibrated grayscale color space.
//
// It panics if CGColorSpaceCreateCalibratedGray is unavailable at run time;
// use [TryCGColorSpaceCreateCalibratedGray] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/init(calibratedGrayWhitePoint:blackPoint:gamma:)
func CGColorSpaceCreateCalibratedGray(whitePoint *float64, blackPoint *float64, gamma float64) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateCalibratedGray(whitePoint, blackPoint, gamma)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateCalibratedRGB func(whitePoint *float64, blackPoint *float64, gamma *float64, matrix *float64) CGColorSpaceRef
var _cGColorSpaceCreateCalibratedRGBErr error

// TryCGColorSpaceCreateCalibratedRGB is like [CGColorSpaceCreateCalibratedRGB] but returns an error
// instead of panicking if CGColorSpaceCreateCalibratedRGB is unavailable at run time.
func TryCGColorSpaceCreateCalibratedRGB(whitePoint *float64, blackPoint *float64, gamma *float64, matrix *float64) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateCalibratedRGB == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateCalibratedRGB", "10.0", _cGColorSpaceCreateCalibratedRGBErr)
	}
	return _cGColorSpaceCreateCalibratedRGB(whitePoint, blackPoint, gamma, matrix), nil
}

// CGColorSpaceCreateCalibratedRGB creates a calibrated RGB color space.
//
// It panics if CGColorSpaceCreateCalibratedRGB is unavailable at run time;
// use [TryCGColorSpaceCreateCalibratedRGB] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/init(calibratedRGBWhitePoint:blackPoint:gamma:matrix:)
func CGColorSpaceCreateCalibratedRGB(whitePoint *float64, blackPoint *float64, gamma *float64, matrix *float64) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateCalibratedRGB(whitePoint, blackPoint, gamma, matrix)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateCopyWithStandardRange func(space CGColorSpaceRef) CGColorSpaceRef
var _cGColorSpaceCreateCopyWithStandardRangeErr error

// TryCGColorSpaceCreateCopyWithStandardRange is like [CGColorSpaceCreateCopyWithStandardRange] but returns an error
// instead of panicking if CGColorSpaceCreateCopyWithStandardRange is unavailable at run time.
func TryCGColorSpaceCreateCopyWithStandardRange(space CGColorSpaceRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateCopyWithStandardRange == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateCopyWithStandardRange", "13.0", _cGColorSpaceCreateCopyWithStandardRangeErr)
	}
	return _cGColorSpaceCreateCopyWithStandardRange(space), nil
}

// CGColorSpaceCreateCopyWithStandardRange.
//
// It panics if CGColorSpaceCreateCopyWithStandardRange is unavailable at run time;
// use [TryCGColorSpaceCreateCopyWithStandardRange] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceCreateCopyWithStandardRange(_:)
func CGColorSpaceCreateCopyWithStandardRange(space CGColorSpaceRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateCopyWithStandardRange(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateDeviceCMYK func() CGColorSpaceRef
var _cGColorSpaceCreateDeviceCMYKErr error

// TryCGColorSpaceCreateDeviceCMYK is like [CGColorSpaceCreateDeviceCMYK] but returns an error
// instead of panicking if CGColorSpaceCreateDeviceCMYK is unavailable at run time.
func TryCGColorSpaceCreateDeviceCMYK() (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateDeviceCMYK == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateDeviceCMYK", "10.0", _cGColorSpaceCreateDeviceCMYKErr)
	}
	return _cGColorSpaceCreateDeviceCMYK(), nil
}

// CGColorSpaceCreateDeviceCMYK creates a device-dependent CMYK color space.
//
// It panics if CGColorSpaceCreateDeviceCMYK is unavailable at run time;
// use [TryCGColorSpaceCreateDeviceCMYK] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceCreateDeviceCMYK()
func CGColorSpaceCreateDeviceCMYK() CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateDeviceCMYK()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateDeviceGray func() CGColorSpaceRef
var _cGColorSpaceCreateDeviceGrayErr error

// TryCGColorSpaceCreateDeviceGray is like [CGColorSpaceCreateDeviceGray] but returns an error
// instead of panicking if CGColorSpaceCreateDeviceGray is unavailable at run time.
func TryCGColorSpaceCreateDeviceGray() (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateDeviceGray == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateDeviceGray", "10.0", _cGColorSpaceCreateDeviceGrayErr)
	}
	return _cGColorSpaceCreateDeviceGray(), nil
}

// CGColorSpaceCreateDeviceGray creates a device-dependent grayscale color space.
//
// It panics if CGColorSpaceCreateDeviceGray is unavailable at run time;
// use [TryCGColorSpaceCreateDeviceGray] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceCreateDeviceGray()
func CGColorSpaceCreateDeviceGray() CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateDeviceGray()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateDeviceRGB func() CGColorSpaceRef
var _cGColorSpaceCreateDeviceRGBErr error

// TryCGColorSpaceCreateDeviceRGB is like [CGColorSpaceCreateDeviceRGB] but returns an error
// instead of panicking if CGColorSpaceCreateDeviceRGB is unavailable at run time.
func TryCGColorSpaceCreateDeviceRGB() (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateDeviceRGB == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateDeviceRGB", "10.0", _cGColorSpaceCreateDeviceRGBErr)
	}
	return _cGColorSpaceCreateDeviceRGB(), nil
}

// CGColorSpaceCreateDeviceRGB creates a device-dependent RGB color space.
//
// It panics if CGColorSpaceCreateDeviceRGB is unavailable at run time;
// use [TryCGColorSpaceCreateDeviceRGB] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceCreateDeviceRGB()
func CGColorSpaceCreateDeviceRGB() CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateDeviceRGB()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateExtended func(space CGColorSpaceRef) CGColorSpaceRef
var _cGColorSpaceCreateExtendedErr error

// TryCGColorSpaceCreateExtended is like [CGColorSpaceCreateExtended] but returns an error
// instead of panicking if CGColorSpaceCreateExtended is unavailable at run time.
func TryCGColorSpaceCreateExtended(space CGColorSpaceRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateExtended == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateExtended", "11.0", _cGColorSpaceCreateExtendedErr)
	}
	return _cGColorSpaceCreateExtended(space), nil
}

// CGColorSpaceCreateExtended.
//
// It panics if CGColorSpaceCreateExtended is unavailable at run time;
// use [TryCGColorSpaceCreateExtended] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceCreateExtended(_:)
func CGColorSpaceCreateExtended(space CGColorSpaceRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateExtended(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateExtendedLinearized func(space CGColorSpaceRef) CGColorSpaceRef
var _cGColorSpaceCreateExtendedLinearizedErr error

// TryCGColorSpaceCreateExtendedLinearized is like [CGColorSpaceCreateExtendedLinearized] but returns an error
// instead of panicking if CGColorSpaceCreateExtendedLinearized is unavailable at run time.
func TryCGColorSpaceCreateExtendedLinearized(space CGColorSpaceRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateExtendedLinearized == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateExtendedLinearized", "11.0", _cGColorSpaceCreateExtendedLinearizedErr)
	}
	return _cGColorSpaceCreateExtendedLinearized(space), nil
}

// CGColorSpaceCreateExtendedLinearized.
//
// It panics if CGColorSpaceCreateExtendedLinearized is unavailable at run time;
// use [TryCGColorSpaceCreateExtendedLinearized] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceCreateExtendedLinearized(_:)
func CGColorSpaceCreateExtendedLinearized(space CGColorSpaceRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateExtendedLinearized(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateICCBased func(nComponents uintptr, range_ *float64, profile CGDataProviderRef, alternate CGColorSpaceRef) CGColorSpaceRef
var _cGColorSpaceCreateICCBasedErr error

// TryCGColorSpaceCreateICCBased is like [CGColorSpaceCreateICCBased] but returns an error
// instead of panicking if CGColorSpaceCreateICCBased is unavailable at run time.
func TryCGColorSpaceCreateICCBased(nComponents uintptr, range_ *float64, profile CGDataProviderRef, alternate CGColorSpaceRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateICCBased == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateICCBased", "10.0", _cGColorSpaceCreateICCBasedErr)
	}
	return _cGColorSpaceCreateICCBased(nComponents, range_, profile, alternate), nil
}

// CGColorSpaceCreateICCBased creates a device-independent color space that is defined according to the ICC color profile specification.
//
// It panics if CGColorSpaceCreateICCBased is unavailable at run time;
// use [TryCGColorSpaceCreateICCBased] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/init(iccBasedNComponents:range:profile:alternate:)
func CGColorSpaceCreateICCBased(nComponents uintptr, range_ *float64, profile CGDataProviderRef, alternate CGColorSpaceRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateICCBased(nComponents, range_, profile, alternate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateIndexed func(baseSpace CGColorSpaceRef, lastIndex uintptr, colorTable *byte) CGColorSpaceRef
var _cGColorSpaceCreateIndexedErr error

// TryCGColorSpaceCreateIndexed is like [CGColorSpaceCreateIndexed] but returns an error
// instead of panicking if CGColorSpaceCreateIndexed is unavailable at run time.
func TryCGColorSpaceCreateIndexed(baseSpace CGColorSpaceRef, lastIndex uintptr, colorTable []byte) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateIndexed == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateIndexed", "10.0", _cGColorSpaceCreateIndexedErr)
	}
	return _cGColorSpaceCreateIndexed(baseSpace, lastIndex, unsafe.SliceData(colorTable)), nil
}

// CGColorSpaceCreateIndexed creates an indexed color space, consisting of colors specified by a color lookup table.
//
// It panics if CGColorSpaceCreateIndexed is unavailable at run time;
// use [TryCGColorSpaceCreateIndexed] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/init(indexedBaseSpace:last:colorTable:)
func CGColorSpaceCreateIndexed(baseSpace CGColorSpaceRef, lastIndex uintptr, colorTable []byte) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateIndexed(baseSpace, lastIndex, colorTable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateLab func(whitePoint *float64, blackPoint *float64, range_ *float64) CGColorSpaceRef
var _cGColorSpaceCreateLabErr error

// TryCGColorSpaceCreateLab is like [CGColorSpaceCreateLab] but returns an error
// instead of panicking if CGColorSpaceCreateLab is unavailable at run time.
func TryCGColorSpaceCreateLab(whitePoint *float64, blackPoint *float64, range_ *float64) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateLab == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateLab", "10.0", _cGColorSpaceCreateLabErr)
	}
	return _cGColorSpaceCreateLab(whitePoint, blackPoint, range_), nil
}

// CGColorSpaceCreateLab creates a device-independent color space that is relative to human color perception, according to the CIE L*a*b* standard.
//
// It panics if CGColorSpaceCreateLab is unavailable at run time;
// use [TryCGColorSpaceCreateLab] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/init(labWhitePoint:blackPoint:range:)
func CGColorSpaceCreateLab(whitePoint *float64, blackPoint *float64, range_ *float64) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateLab(whitePoint, blackPoint, range_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateLinearized func(space CGColorSpaceRef) CGColorSpaceRef
var _cGColorSpaceCreateLinearizedErr error

// TryCGColorSpaceCreateLinearized is like [CGColorSpaceCreateLinearized] but returns an error
// instead of panicking if CGColorSpaceCreateLinearized is unavailable at run time.
func TryCGColorSpaceCreateLinearized(space CGColorSpaceRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateLinearized == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateLinearized", "11.0", _cGColorSpaceCreateLinearizedErr)
	}
	return _cGColorSpaceCreateLinearized(space), nil
}

// CGColorSpaceCreateLinearized.
//
// It panics if CGColorSpaceCreateLinearized is unavailable at run time;
// use [TryCGColorSpaceCreateLinearized] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceCreateLinearized(_:)
func CGColorSpaceCreateLinearized(space CGColorSpaceRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateLinearized(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreatePattern func(baseSpace CGColorSpaceRef) CGColorSpaceRef
var _cGColorSpaceCreatePatternErr error

// TryCGColorSpaceCreatePattern is like [CGColorSpaceCreatePattern] but returns an error
// instead of panicking if CGColorSpaceCreatePattern is unavailable at run time.
func TryCGColorSpaceCreatePattern(baseSpace CGColorSpaceRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreatePattern == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreatePattern", "10.0", _cGColorSpaceCreatePatternErr)
	}
	return _cGColorSpaceCreatePattern(baseSpace), nil
}

// CGColorSpaceCreatePattern creates a pattern color space.
//
// It panics if CGColorSpaceCreatePattern is unavailable at run time;
// use [TryCGColorSpaceCreatePattern] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/init(patternBaseSpace:)
func CGColorSpaceCreatePattern(baseSpace CGColorSpaceRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreatePattern(baseSpace)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateWithColorSyncProfile func(arg0 ColorSyncProfileRef, options corefoundation.CFDictionaryRef) CGColorSpaceRef
var _cGColorSpaceCreateWithColorSyncProfileErr error

// TryCGColorSpaceCreateWithColorSyncProfile is like [CGColorSpaceCreateWithColorSyncProfile] but returns an error
// instead of panicking if CGColorSpaceCreateWithColorSyncProfile is unavailable at run time.
func TryCGColorSpaceCreateWithColorSyncProfile(arg0 ColorSyncProfileRef, options corefoundation.CFDictionaryRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateWithColorSyncProfile == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateWithColorSyncProfile", "12.0", _cGColorSpaceCreateWithColorSyncProfileErr)
	}
	return _cGColorSpaceCreateWithColorSyncProfile(arg0, options), nil
}

// CGColorSpaceCreateWithColorSyncProfile.
//
// It panics if CGColorSpaceCreateWithColorSyncProfile is unavailable at run time;
// use [TryCGColorSpaceCreateWithColorSyncProfile] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceCreateWithColorSyncProfile(_:_:)
func CGColorSpaceCreateWithColorSyncProfile(arg0 ColorSyncProfileRef, options corefoundation.CFDictionaryRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateWithColorSyncProfile(arg0, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateWithICCData func(data corefoundation.CFTypeRef) CGColorSpaceRef
var _cGColorSpaceCreateWithICCDataErr error

// TryCGColorSpaceCreateWithICCData is like [CGColorSpaceCreateWithICCData] but returns an error
// instead of panicking if CGColorSpaceCreateWithICCData is unavailable at run time.
func TryCGColorSpaceCreateWithICCData(data corefoundation.CFTypeRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateWithICCData == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateWithICCData", "10.12", _cGColorSpaceCreateWithICCDataErr)
	}
	return _cGColorSpaceCreateWithICCData(data), nil
}

// CGColorSpaceCreateWithICCData creates an ICC-based color space using the ICC profile contained in the specified data.
//
// It panics if CGColorSpaceCreateWithICCData is unavailable at run time;
// use [TryCGColorSpaceCreateWithICCData] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/init(iccData:)
func CGColorSpaceCreateWithICCData(data corefoundation.CFTypeRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateWithICCData(data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateWithICCProfile func(data corefoundation.CFDataRef) CGColorSpaceRef
var _cGColorSpaceCreateWithICCProfileErr error

// TryCGColorSpaceCreateWithICCProfile is like [CGColorSpaceCreateWithICCProfile] but returns an error
// instead of panicking if CGColorSpaceCreateWithICCProfile is unavailable at run time.
func TryCGColorSpaceCreateWithICCProfile(data corefoundation.CFDataRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateWithICCProfile == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateWithICCProfile", "10.5", _cGColorSpaceCreateWithICCProfileErr)
	}
	return _cGColorSpaceCreateWithICCProfile(data), nil
}

// CGColorSpaceCreateWithICCProfile creates an ICC-based color space using the ICC profile contained in the specified data.
//
// It panics if CGColorSpaceCreateWithICCProfile is unavailable at run time;
// use [TryCGColorSpaceCreateWithICCProfile] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 10.13. Use [init(iccData:)](<https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/init(iccData:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/init(iccProfileData:)
func CGColorSpaceCreateWithICCProfile(data corefoundation.CFDataRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateWithICCProfile(data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateWithName func(name corefoundation.CFStringRef) CGColorSpaceRef
var _cGColorSpaceCreateWithNameErr error

// TryCGColorSpaceCreateWithName is like [CGColorSpaceCreateWithName] but returns an error
// instead of panicking if CGColorSpaceCreateWithName is unavailable at run time.
func TryCGColorSpaceCreateWithName(name corefoundation.CFStringRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateWithName == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateWithName", "10.2", _cGColorSpaceCreateWithNameErr)
	}
	return _cGColorSpaceCreateWithName(name), nil
}

// CGColorSpaceCreateWithName creates a specified type of Quartz color space.
//
// It panics if CGColorSpaceCreateWithName is unavailable at run time;
// use [TryCGColorSpaceCreateWithName] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/init(name:)
func CGColorSpaceCreateWithName(name corefoundation.CFStringRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateWithName(name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateWithPlatformColorSpace func(ref unsafe.Pointer) CGColorSpaceRef
var _cGColorSpaceCreateWithPlatformColorSpaceErr error

// TryCGColorSpaceCreateWithPlatformColorSpace is like [CGColorSpaceCreateWithPlatformColorSpace] but returns an error
// instead of panicking if CGColorSpaceCreateWithPlatformColorSpace is unavailable at run time.
func TryCGColorSpaceCreateWithPlatformColorSpace(ref unsafe.Pointer) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateWithPlatformColorSpace == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateWithPlatformColorSpace", "10.0", _cGColorSpaceCreateWithPlatformColorSpaceErr)
	}
	return _cGColorSpaceCreateWithPlatformColorSpace(ref), nil
}

// CGColorSpaceCreateWithPlatformColorSpace creates a platform-specific color space.
//
// It panics if CGColorSpaceCreateWithPlatformColorSpace is unavailable at run time;
// use [TryCGColorSpaceCreateWithPlatformColorSpace] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 12.0. No longer supported
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/init(platformColorSpaceRef:)
func CGColorSpaceCreateWithPlatformColorSpace(ref unsafe.Pointer) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateWithPlatformColorSpace(ref)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceCreateWithPropertyList func(plist corefoundation.CFPropertyListRef) CGColorSpaceRef
var _cGColorSpaceCreateWithPropertyListErr error

// TryCGColorSpaceCreateWithPropertyList is like [CGColorSpaceCreateWithPropertyList] but returns an error
// instead of panicking if CGColorSpaceCreateWithPropertyList is unavailable at run time.
func TryCGColorSpaceCreateWithPropertyList(plist corefoundation.CFPropertyListRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceCreateWithPropertyList == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceCreateWithPropertyList", "10.12", _cGColorSpaceCreateWithPropertyListErr)
	}
	return _cGColorSpaceCreateWithPropertyList(plist), nil
}

// CGColorSpaceCreateWithPropertyList creates a color space from a property list.
//
// It panics if CGColorSpaceCreateWithPropertyList is unavailable at run time;
// use [TryCGColorSpaceCreateWithPropertyList] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/init(propertyListPlist:)
func CGColorSpaceCreateWithPropertyList(plist corefoundation.CFPropertyListRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceCreateWithPropertyList(plist)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceGetBaseColorSpace func(space CGColorSpaceRef) CGColorSpaceRef
var _cGColorSpaceGetBaseColorSpaceErr error

// TryCGColorSpaceGetBaseColorSpace is like [CGColorSpaceGetBaseColorSpace] but returns an error
// instead of panicking if CGColorSpaceGetBaseColorSpace is unavailable at run time.
func TryCGColorSpaceGetBaseColorSpace(space CGColorSpaceRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceGetBaseColorSpace == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceGetBaseColorSpace", "10.5", _cGColorSpaceGetBaseColorSpaceErr)
	}
	return _cGColorSpaceGetBaseColorSpace(space), nil
}

// CGColorSpaceGetBaseColorSpace returns the base color space of a pattern or indexed color space.
//
// It panics if CGColorSpaceGetBaseColorSpace is unavailable at run time;
// use [TryCGColorSpaceGetBaseColorSpace] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/baseColorSpace
func CGColorSpaceGetBaseColorSpace(space CGColorSpaceRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceGetBaseColorSpace(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceGetColorTable func(space CGColorSpaceRef, table *byte)
var _cGColorSpaceGetColorTableErr error

// TryCGColorSpaceGetColorTable is like [CGColorSpaceGetColorTable] but returns an error
// instead of panicking if CGColorSpaceGetColorTable is unavailable at run time.
func TryCGColorSpaceGetColorTable(space CGColorSpaceRef, table []byte) error {
	if _cGColorSpaceGetColorTable == nil {
		return symbolCallError("CGColorSpaceGetColorTable", "10.5", _cGColorSpaceGetColorTableErr)
	}
	_cGColorSpaceGetColorTable(space, unsafe.SliceData(table))
	return nil
}

// CGColorSpaceGetColorTable copies the entries in the color table of an indexed color space.
//
// It panics if CGColorSpaceGetColorTable is unavailable at run time;
// use [TryCGColorSpaceGetColorTable] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceGetColorTable
func CGColorSpaceGetColorTable(space CGColorSpaceRef, table []byte) {
	if callErr := TryCGColorSpaceGetColorTable(space, table); callErr != nil {
		panic(callErr)
	}
}

var _cGColorSpaceGetColorTableCount func(space CGColorSpaceRef) uintptr
var _cGColorSpaceGetColorTableCountErr error

// TryCGColorSpaceGetColorTableCount is like [CGColorSpaceGetColorTableCount] but returns an error
// instead of panicking if CGColorSpaceGetColorTableCount is unavailable at run time.
func TryCGColorSpaceGetColorTableCount(space CGColorSpaceRef) (uintptr, error) {
	if _cGColorSpaceGetColorTableCount == nil {
		return 0, symbolCallError("CGColorSpaceGetColorTableCount", "10.5", _cGColorSpaceGetColorTableCountErr)
	}
	return _cGColorSpaceGetColorTableCount(space), nil
}

// CGColorSpaceGetColorTableCount returns the number of entries in the color table of an indexed color space.
//
// It panics if CGColorSpaceGetColorTableCount is unavailable at run time;
// use [TryCGColorSpaceGetColorTableCount] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceGetColorTableCount
func CGColorSpaceGetColorTableCount(space CGColorSpaceRef) uintptr {
	result, callErr := TryCGColorSpaceGetColorTableCount(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceGetModel func(space CGColorSpaceRef) CGColorSpaceModel
var _cGColorSpaceGetModelErr error

// TryCGColorSpaceGetModel is like [CGColorSpaceGetModel] but returns an error
// instead of panicking if CGColorSpaceGetModel is unavailable at run time.
func TryCGColorSpaceGetModel(space CGColorSpaceRef) (CGColorSpaceModel, error) {
	if _cGColorSpaceGetModel == nil {
		return *new(CGColorSpaceModel), symbolCallError("CGColorSpaceGetModel", "10.5", _cGColorSpaceGetModelErr)
	}
	return _cGColorSpaceGetModel(space), nil
}

// CGColorSpaceGetModel returns the color space model of the provided color space.
//
// It panics if CGColorSpaceGetModel is unavailable at run time;
// use [TryCGColorSpaceGetModel] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/model
func CGColorSpaceGetModel(space CGColorSpaceRef) CGColorSpaceModel {
	result, callErr := TryCGColorSpaceGetModel(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceGetName func(space CGColorSpaceRef) corefoundation.CFStringRef
var _cGColorSpaceGetNameErr error

// TryCGColorSpaceGetName is like [CGColorSpaceGetName] but returns an error
// instead of panicking if CGColorSpaceGetName is unavailable at run time.
func TryCGColorSpaceGetName(space CGColorSpaceRef) (corefoundation.CFStringRef, error) {
	if _cGColorSpaceGetName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGColorSpaceGetName", "10.13", _cGColorSpaceGetNameErr)
	}
	return _cGColorSpaceGetName(space), nil
}

// CGColorSpaceGetName.
//
// It panics if CGColorSpaceGetName is unavailable at run time;
// use [TryCGColorSpaceGetName] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceGetName
func CGColorSpaceGetName(space CGColorSpaceRef) corefoundation.CFStringRef {
	result, callErr := TryCGColorSpaceGetName(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceGetNumberOfComponents func(space CGColorSpaceRef) uintptr
var _cGColorSpaceGetNumberOfComponentsErr error

// TryCGColorSpaceGetNumberOfComponents is like [CGColorSpaceGetNumberOfComponents] but returns an error
// instead of panicking if CGColorSpaceGetNumberOfComponents is unavailable at run time.
func TryCGColorSpaceGetNumberOfComponents(space CGColorSpaceRef) (uintptr, error) {
	if _cGColorSpaceGetNumberOfComponents == nil {
		return 0, symbolCallError("CGColorSpaceGetNumberOfComponents", "10.0", _cGColorSpaceGetNumberOfComponentsErr)
	}
	return _cGColorSpaceGetNumberOfComponents(space), nil
}

// CGColorSpaceGetNumberOfComponents returns the number of color components in a color space.
//
// It panics if CGColorSpaceGetNumberOfComponents is unavailable at run time;
// use [TryCGColorSpaceGetNumberOfComponents] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/numberOfComponents
func CGColorSpaceGetNumberOfComponents(space CGColorSpaceRef) uintptr {
	result, callErr := TryCGColorSpaceGetNumberOfComponents(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceGetTypeIDSymbol uintptr
var _cGColorSpaceGetTypeIDErr error

// TryCGColorSpaceGetTypeID is like [CGColorSpaceGetTypeID] but returns an error
// instead of panicking if CGColorSpaceGetTypeID is unavailable at run time.
func TryCGColorSpaceGetTypeID() (uint, error) {
	if _cGColorSpaceGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGColorSpaceGetTypeID", "10.2", _cGColorSpaceGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGColorSpaceGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGColorSpaceGetTypeID returns the Core Foundation type identifier for Quartz color spaces.
//
// It panics if CGColorSpaceGetTypeID is unavailable at run time;
// use [TryCGColorSpaceGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/typeID
func CGColorSpaceGetTypeID() uint {
	result, callErr := TryCGColorSpaceGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceIsHDR func(arg0 CGColorSpaceRef) bool
var _cGColorSpaceIsHDRErr error

// TryCGColorSpaceIsHDR is like [CGColorSpaceIsHDR] but returns an error
// instead of panicking if CGColorSpaceIsHDR is unavailable at run time.
func TryCGColorSpaceIsHDR(arg0 CGColorSpaceRef) (bool, error) {
	if _cGColorSpaceIsHDR == nil {
		return false, symbolCallError("CGColorSpaceIsHDR", "10.15", _cGColorSpaceIsHDRErr)
	}
	return _cGColorSpaceIsHDR(arg0), nil
}

// CGColorSpaceIsHDR.
//
// It panics if CGColorSpaceIsHDR is unavailable at run time;
// use [TryCGColorSpaceIsHDR] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/isHDR()
func CGColorSpaceIsHDR(arg0 CGColorSpaceRef) bool {
	result, callErr := TryCGColorSpaceIsHDR(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceIsHLGBased func(s CGColorSpaceRef) bool
var _cGColorSpaceIsHLGBasedErr error

// TryCGColorSpaceIsHLGBased is like [CGColorSpaceIsHLGBased] but returns an error
// instead of panicking if CGColorSpaceIsHLGBased is unavailable at run time.
func TryCGColorSpaceIsHLGBased(s CGColorSpaceRef) (bool, error) {
	if _cGColorSpaceIsHLGBased == nil {
		return false, symbolCallError("CGColorSpaceIsHLGBased", "12.0", _cGColorSpaceIsHLGBasedErr)
	}
	return _cGColorSpaceIsHLGBased(s), nil
}

// CGColorSpaceIsHLGBased.
//
// It panics if CGColorSpaceIsHLGBased is unavailable at run time;
// use [TryCGColorSpaceIsHLGBased] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceIsHLGBased(_:)
func CGColorSpaceIsHLGBased(s CGColorSpaceRef) bool {
	result, callErr := TryCGColorSpaceIsHLGBased(s)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceIsPQBased func(s CGColorSpaceRef) bool
var _cGColorSpaceIsPQBasedErr error

// TryCGColorSpaceIsPQBased is like [CGColorSpaceIsPQBased] but returns an error
// instead of panicking if CGColorSpaceIsPQBased is unavailable at run time.
func TryCGColorSpaceIsPQBased(s CGColorSpaceRef) (bool, error) {
	if _cGColorSpaceIsPQBased == nil {
		return false, symbolCallError("CGColorSpaceIsPQBased", "12.0", _cGColorSpaceIsPQBasedErr)
	}
	return _cGColorSpaceIsPQBased(s), nil
}

// CGColorSpaceIsPQBased.
//
// It panics if CGColorSpaceIsPQBased is unavailable at run time;
// use [TryCGColorSpaceIsPQBased] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceIsPQBased(_:)
func CGColorSpaceIsPQBased(s CGColorSpaceRef) bool {
	result, callErr := TryCGColorSpaceIsPQBased(s)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceIsWideGamutRGB func(arg0 CGColorSpaceRef) bool
var _cGColorSpaceIsWideGamutRGBErr error

// TryCGColorSpaceIsWideGamutRGB is like [CGColorSpaceIsWideGamutRGB] but returns an error
// instead of panicking if CGColorSpaceIsWideGamutRGB is unavailable at run time.
func TryCGColorSpaceIsWideGamutRGB(arg0 CGColorSpaceRef) (bool, error) {
	if _cGColorSpaceIsWideGamutRGB == nil {
		return false, symbolCallError("CGColorSpaceIsWideGamutRGB", "10.12", _cGColorSpaceIsWideGamutRGBErr)
	}
	return _cGColorSpaceIsWideGamutRGB(arg0), nil
}

// CGColorSpaceIsWideGamutRGB returns whether the RGB color space covers a significant portion of the NTSC color gamut.
//
// It panics if CGColorSpaceIsWideGamutRGB is unavailable at run time;
// use [TryCGColorSpaceIsWideGamutRGB] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/isWideGamutRGB
func CGColorSpaceIsWideGamutRGB(arg0 CGColorSpaceRef) bool {
	result, callErr := TryCGColorSpaceIsWideGamutRGB(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceRelease func(space CGColorSpaceRef)
var _cGColorSpaceReleaseErr error

// TryCGColorSpaceRelease is like [CGColorSpaceRelease] but returns an error
// instead of panicking if CGColorSpaceRelease is unavailable at run time.
func TryCGColorSpaceRelease(space CGColorSpaceRef) error {
	if _cGColorSpaceRelease == nil {
		return symbolCallError("CGColorSpaceRelease", "10.0", _cGColorSpaceReleaseErr)
	}
	_cGColorSpaceRelease(space)
	return nil
}

// CGColorSpaceRelease decrements the retain count of a color space.
//
// It panics if CGColorSpaceRelease is unavailable at run time;
// use [TryCGColorSpaceRelease] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceRelease
func CGColorSpaceRelease(space CGColorSpaceRef) {
	if callErr := TryCGColorSpaceRelease(space); callErr != nil {
		panic(callErr)
	}
}

var _cGColorSpaceRetain func(space CGColorSpaceRef) CGColorSpaceRef
var _cGColorSpaceRetainErr error

// TryCGColorSpaceRetain is like [CGColorSpaceRetain] but returns an error
// instead of panicking if CGColorSpaceRetain is unavailable at run time.
func TryCGColorSpaceRetain(space CGColorSpaceRef) (CGColorSpaceRef, error) {
	if _cGColorSpaceRetain == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGColorSpaceRetain", "10.0", _cGColorSpaceRetainErr)
	}
	return _cGColorSpaceRetain(space), nil
}

// CGColorSpaceRetain increments the retain count of a color space.
//
// It panics if CGColorSpaceRetain is unavailable at run time;
// use [TryCGColorSpaceRetain] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceRetain
func CGColorSpaceRetain(space CGColorSpaceRef) CGColorSpaceRef {
	result, callErr := TryCGColorSpaceRetain(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceSupportsOutput func(space CGColorSpaceRef) bool
var _cGColorSpaceSupportsOutputErr error

// TryCGColorSpaceSupportsOutput is like [CGColorSpaceSupportsOutput] but returns an error
// instead of panicking if CGColorSpaceSupportsOutput is unavailable at run time.
func TryCGColorSpaceSupportsOutput(space CGColorSpaceRef) (bool, error) {
	if _cGColorSpaceSupportsOutput == nil {
		return false, symbolCallError("CGColorSpaceSupportsOutput", "10.12", _cGColorSpaceSupportsOutputErr)
	}
	return _cGColorSpaceSupportsOutput(space), nil
}

// CGColorSpaceSupportsOutput returns a Boolean indicating whether the color space can be used as a destination color space.
//
// It panics if CGColorSpaceSupportsOutput is unavailable at run time;
// use [TryCGColorSpaceSupportsOutput] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpace/supportsOutput
func CGColorSpaceSupportsOutput(space CGColorSpaceRef) bool {
	result, callErr := TryCGColorSpaceSupportsOutput(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceUsesExtendedRange func(space CGColorSpaceRef) bool
var _cGColorSpaceUsesExtendedRangeErr error

// TryCGColorSpaceUsesExtendedRange is like [CGColorSpaceUsesExtendedRange] but returns an error
// instead of panicking if CGColorSpaceUsesExtendedRange is unavailable at run time.
func TryCGColorSpaceUsesExtendedRange(space CGColorSpaceRef) (bool, error) {
	if _cGColorSpaceUsesExtendedRange == nil {
		return false, symbolCallError("CGColorSpaceUsesExtendedRange", "10.12", _cGColorSpaceUsesExtendedRangeErr)
	}
	return _cGColorSpaceUsesExtendedRange(space), nil
}

// CGColorSpaceUsesExtendedRange.
//
// It panics if CGColorSpaceUsesExtendedRange is unavailable at run time;
// use [TryCGColorSpaceUsesExtendedRange] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceUsesExtendedRange(_:)
func CGColorSpaceUsesExtendedRange(space CGColorSpaceRef) bool {
	result, callErr := TryCGColorSpaceUsesExtendedRange(space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGColorSpaceUsesITUR_2100TF func(arg0 CGColorSpaceRef) bool
var _cGColorSpaceUsesITUR_2100TFErr error

// TryCGColorSpaceUsesITUR_2100TF is like [CGColorSpaceUsesITUR_2100TF] but returns an error
// instead of panicking if CGColorSpaceUsesITUR_2100TF is unavailable at run time.
func TryCGColorSpaceUsesITUR_2100TF(arg0 CGColorSpaceRef) (bool, error) {
	if _cGColorSpaceUsesITUR_2100TF == nil {
		return false, symbolCallError("CGColorSpaceUsesITUR_2100TF", "11.0", _cGColorSpaceUsesITUR_2100TFErr)
	}
	return _cGColorSpaceUsesITUR_2100TF(arg0), nil
}

// CGColorSpaceUsesITUR_2100TF.
//
// It panics if CGColorSpaceUsesITUR_2100TF is unavailable at run time;
// use [TryCGColorSpaceUsesITUR_2100TF] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGColorSpaceUsesITUR_2100TF(_:)
func CGColorSpaceUsesITUR_2100TF(arg0 CGColorSpaceRef) bool {
	result, callErr := TryCGColorSpaceUsesITUR_2100TF(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGCompleteDisplayConfiguration func(config CGDisplayConfigRef, option CGConfigureOption) CGError
var _cGCompleteDisplayConfigurationErr error

// TryCGCompleteDisplayConfiguration is like [CGCompleteDisplayConfiguration] but returns an error
// instead of panicking if CGCompleteDisplayConfiguration is unavailable at run time.
func TryCGCompleteDisplayConfiguration(config CGDisplayConfigRef, option CGConfigureOption) (CGError, error) {
	if _cGCompleteDisplayConfiguration == nil {
		return *new(CGError), symbolCallError("CGCompleteDisplayConfiguration", "10.0", _cGCompleteDisplayConfigurationErr)
	}
	return _cGCompleteDisplayConfiguration(config, option), nil
}

// CGCompleteDisplayConfiguration completes a set of display configuration changes.
//
// It panics if CGCompleteDisplayConfiguration is unavailable at run time;
// use [TryCGCompleteDisplayConfiguration] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGCompleteDisplayConfiguration(_:_:)
func CGCompleteDisplayConfiguration(config CGDisplayConfigRef, option CGConfigureOption) CGError {
	result, callErr := TryCGCompleteDisplayConfiguration(config, option)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGConfigureDisplayFadeEffect func(config CGDisplayConfigRef, fadeOutSeconds CGDisplayFadeInterval, fadeInSeconds CGDisplayFadeInterval, fadeRed float32, fadeGreen float32, fadeBlue float32) CGError
var _cGConfigureDisplayFadeEffectErr error

// TryCGConfigureDisplayFadeEffect is like [CGConfigureDisplayFadeEffect] but returns an error
// instead of panicking if CGConfigureDisplayFadeEffect is unavailable at run time.
func TryCGConfigureDisplayFadeEffect(config CGDisplayConfigRef, fadeOutSeconds CGDisplayFadeInterval, fadeInSeconds CGDisplayFadeInterval, fadeRed float32, fadeGreen float32, fadeBlue float32) (CGError, error) {
	if _cGConfigureDisplayFadeEffect == nil {
		return *new(CGError), symbolCallError("CGConfigureDisplayFadeEffect", "10.2", _cGConfigureDisplayFadeEffectErr)
	}
	return _cGConfigureDisplayFadeEffect(config, fadeOutSeconds, fadeInSeconds, fadeRed, fadeGreen, fadeBlue), nil
}

// CGConfigureDisplayFadeEffect modifies the settings of the built-in fade effect that occurs during a display configuration.
//
// It panics if CGConfigureDisplayFadeEffect is unavailable at run time;
// use [TryCGConfigureDisplayFadeEffect] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGConfigureDisplayFadeEffect(_:_:_:_:_:_:)
func CGConfigureDisplayFadeEffect(config CGDisplayConfigRef, fadeOutSeconds CGDisplayFadeInterval, fadeInSeconds CGDisplayFadeInterval, fadeRed float32, fadeGreen float32, fadeBlue float32) CGError {
	result, callErr := TryCGConfigureDisplayFadeEffect(config, fadeOutSeconds, fadeInSeconds, fadeRed, fadeGreen, fadeBlue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGConfigureDisplayMirrorOfDisplay func(config CGDisplayConfigRef, display CGDirectDisplayID, master CGDirectDisplayID) CGError
var _cGConfigureDisplayMirrorOfDisplayErr error

// TryCGConfigureDisplayMirrorOfDisplay is like [CGConfigureDisplayMirrorOfDisplay] but returns an error
// instead of panicking if CGConfigureDisplayMirrorOfDisplay is unavailable at run time.
func TryCGConfigureDisplayMirrorOfDisplay(config CGDisplayConfigRef, display CGDirectDisplayID, master CGDirectDisplayID) (CGError, error) {
	if _cGConfigureDisplayMirrorOfDisplay == nil {
		return *new(CGError), symbolCallError("CGConfigureDisplayMirrorOfDisplay", "10.2", _cGConfigureDisplayMirrorOfDisplayErr)
	}
	return _cGConfigureDisplayMirrorOfDisplay(config, display, master), nil
}

// CGConfigureDisplayMirrorOfDisplay changes the configuration of a mirroring set.
//
// It panics if CGConfigureDisplayMirrorOfDisplay is unavailable at run time;
// use [TryCGConfigureDisplayMirrorOfDisplay] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGConfigureDisplayMirrorOfDisplay(_:_:_:)
func CGConfigureDisplayMirrorOfDisplay(config CGDisplayConfigRef, display CGDirectDisplayID, master CGDirectDisplayID) CGError {
	result, callErr := TryCGConfigureDisplayMirrorOfDisplay(config, display, master)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGConfigureDisplayOrigin func(config CGDisplayConfigRef, display CGDirectDisplayID, x int32, y int32) CGError
var _cGConfigureDisplayOriginErr error

// TryCGConfigureDisplayOrigin is like [CGConfigureDisplayOrigin] but returns an error
// instead of panicking if CGConfigureDisplayOrigin is unavailable at run time.
func TryCGConfigureDisplayOrigin(config CGDisplayConfigRef, display CGDirectDisplayID, x int32, y int32) (CGError, error) {
	if _cGConfigureDisplayOrigin == nil {
		return *new(CGError), symbolCallError("CGConfigureDisplayOrigin", "10.0", _cGConfigureDisplayOriginErr)
	}
	return _cGConfigureDisplayOrigin(config, display, x, y), nil
}

// CGConfigureDisplayOrigin configures the origin of a display relative to the global display coordinate space.
//
// It panics if CGConfigureDisplayOrigin is unavailable at run time;
// use [TryCGConfigureDisplayOrigin] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGConfigureDisplayOrigin(_:_:_:_:)
func CGConfigureDisplayOrigin(config CGDisplayConfigRef, display CGDirectDisplayID, x int32, y int32) CGError {
	result, callErr := TryCGConfigureDisplayOrigin(config, display, x, y)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGConfigureDisplayStereoOperation func(config CGDisplayConfigRef, display CGDirectDisplayID, stereo int32, forceBlueLine int32) CGError
var _cGConfigureDisplayStereoOperationErr error

// TryCGConfigureDisplayStereoOperation is like [CGConfigureDisplayStereoOperation] but returns an error
// instead of panicking if CGConfigureDisplayStereoOperation is unavailable at run time.
func TryCGConfigureDisplayStereoOperation(config CGDisplayConfigRef, display CGDirectDisplayID, stereo int32, forceBlueLine int32) (CGError, error) {
	if _cGConfigureDisplayStereoOperation == nil {
		return *new(CGError), symbolCallError("CGConfigureDisplayStereoOperation", "10.4", _cGConfigureDisplayStereoOperationErr)
	}
	return _cGConfigureDisplayStereoOperation(config, display, stereo, forceBlueLine), nil
}

// CGConfigureDisplayStereoOperation enables or disables stereo operation for a display, as part of a display configuration.
//
// It panics if CGConfigureDisplayStereoOperation is unavailable at run time;
// use [TryCGConfigureDisplayStereoOperation] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGConfigureDisplayStereoOperation(_:_:_:_:)
func CGConfigureDisplayStereoOperation(config CGDisplayConfigRef, display CGDirectDisplayID, stereo int32, forceBlueLine int32) CGError {
	result, callErr := TryCGConfigureDisplayStereoOperation(config, display, stereo, forceBlueLine)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGConfigureDisplayWithDisplayMode func(config CGDisplayConfigRef, display CGDirectDisplayID, mode CGDisplayModeRef, options corefoundation.CFDictionaryRef) CGError
var _cGConfigureDisplayWithDisplayModeErr error

// TryCGConfigureDisplayWithDisplayMode is like [CGConfigureDisplayWithDisplayMode] but returns an error
// instead of panicking if CGConfigureDisplayWithDisplayMode is unavailable at run time.
func TryCGConfigureDisplayWithDisplayMode(config CGDisplayConfigRef, display CGDirectDisplayID, mode CGDisplayModeRef, options corefoundation.CFDictionaryRef) (CGError, error) {
	if _cGConfigureDisplayWithDisplayMode == nil {
		return *new(CGError), symbolCallError("CGConfigureDisplayWithDisplayMode", "10.6", _cGConfigureDisplayWithDisplayModeErr)
	}
	return _cGConfigureDisplayWithDisplayMode(config, display, mode, options), nil
}

// CGConfigureDisplayWithDisplayMode configures the display mode of a display.
//
// It panics if CGConfigureDisplayWithDisplayMode is unavailable at run time;
// use [TryCGConfigureDisplayWithDisplayMode] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGConfigureDisplayWithDisplayMode(_:_:_:_:)
func CGConfigureDisplayWithDisplayMode(config CGDisplayConfigRef, display CGDirectDisplayID, mode CGDisplayModeRef, options corefoundation.CFDictionaryRef) CGError {
	result, callErr := TryCGConfigureDisplayWithDisplayMode(config, display, mode, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextAddArc func(c CGContextRef, x float64, y float64, radius float64, startAngle float64, endAngle float64, clockwise int32)
var _cGContextAddArcErr error

// TryCGContextAddArc is like [CGContextAddArc] but returns an error
// instead of panicking if CGContextAddArc is unavailable at run time.
func TryCGContextAddArc(c CGContextRef, x float64, y float64, radius float64, startAngle float64, endAngle float64, clockwise int32) error {
	if _cGContextAddArc == nil {
		return symbolCallError("CGContextAddArc", "10.0", _cGContextAddArcErr)
	}
	_cGContextAddArc(c, x, y, radius, startAngle, endAngle, clockwise)
	return nil
}

// CGContextAddArc adds an arc of a circle to the current path, possibly preceded by a straight line segment
//
// It panics if CGContextAddArc is unavailable at run time;
// use [TryCGContextAddArc] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextAddArc
func CGContextAddArc(c CGContextRef, x float64, y float64, radius float64, startAngle float64, endAngle float64, clockwise int32) {
	if callErr := TryCGContextAddArc(c, x, y, radius, startAngle, endAngle, clockwise); callErr != nil {
		panic(callErr)
	}
}

var _cGContextAddArcToPoint func(c CGContextRef, x1 float64, y1 float64, x2 float64, y2 float64, radius float64)
var _cGContextAddArcToPointErr error

// TryCGContextAddArcToPoint is like [CGContextAddArcToPoint] but returns an error
// instead of panicking if CGContextAddArcToPoint is unavailable at run time.
func TryCGContextAddArcToPoint(c CGContextRef, x1 float64, y1 float64, x2 float64, y2 float64, radius float64) error {
	if _cGContextAddArcToPoint == nil {
		return symbolCallError("CGContextAddArcToPoint", "10.0", _cGContextAddArcToPointErr)
	}
	_cGContextAddArcToPoint(c, x1, y1, x2, y2, radius)
	return nil
}

// CGContextAddArcToPoint adds an arc of a circle to the current path, using a radius and tangent points.
//
// It panics if CGContextAddArcToPoint is unavailable at run time;
// use [TryCGContextAddArcToPoint] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextAddArcToPoint
func CGContextAddArcToPoint(c CGContextRef, x1 float64, y1 float64, x2 float64, y2 float64, radius float64) {
	if callErr := TryCGContextAddArcToPoint(c, x1, y1, x2, y2, radius); callErr != nil {
		panic(callErr)
	}
}

var _cGContextAddCurveToPoint func(c CGContextRef, cp1x float64, cp1y float64, cp2x float64, cp2y float64, x float64, y float64)
var _cGContextAddCurveToPointErr error

// TryCGContextAddCurveToPoint is like [CGContextAddCurveToPoint] but returns an error
// instead of panicking if CGContextAddCurveToPoint is unavailable at run time.
func TryCGContextAddCurveToPoint(c CGContextRef, cp1x float64, cp1y float64, cp2x float64, cp2y float64, x float64, y float64) error {
	if _cGContextAddCurveToPoint == nil {
		return symbolCallError("CGContextAddCurveToPoint", "10.0", _cGContextAddCurveToPointErr)
	}
	_cGContextAddCurveToPoint(c, cp1x, cp1y, cp2x, cp2y, x, y)
	return nil
}

// CGContextAddCurveToPoint appends a cubic Bézier curve from the current point, using the provided control points and end point .
//
// It panics if CGContextAddCurveToPoint is unavailable at run time;
// use [TryCGContextAddCurveToPoint] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextAddCurveToPoint
func CGContextAddCurveToPoint(c CGContextRef, cp1x float64, cp1y float64, cp2x float64, cp2y float64, x float64, y float64) {
	if callErr := TryCGContextAddCurveToPoint(c, cp1x, cp1y, cp2x, cp2y, x, y); callErr != nil {
		panic(callErr)
	}
}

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

var _cGContextAddLineToPoint func(c CGContextRef, x float64, y float64)
var _cGContextAddLineToPointErr error

// TryCGContextAddLineToPoint is like [CGContextAddLineToPoint] but returns an error
// instead of panicking if CGContextAddLineToPoint is unavailable at run time.
func TryCGContextAddLineToPoint(c CGContextRef, x float64, y float64) error {
	if _cGContextAddLineToPoint == nil {
		return symbolCallError("CGContextAddLineToPoint", "10.0", _cGContextAddLineToPointErr)
	}
	_cGContextAddLineToPoint(c, x, y)
	return nil
}

// CGContextAddLineToPoint appends a straight line segment from the current point to the provided point .
//
// It panics if CGContextAddLineToPoint is unavailable at run time;
// use [TryCGContextAddLineToPoint] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextAddLineToPoint
func CGContextAddLineToPoint(c CGContextRef, x float64, y float64) {
	if callErr := TryCGContextAddLineToPoint(c, x, y); callErr != nil {
		panic(callErr)
	}
}

var _cGContextAddLines func(c CGContextRef, points *corefoundation.CGPoint, count uintptr)
var _cGContextAddLinesErr error

// TryCGContextAddLines is like [CGContextAddLines] but returns an error
// instead of panicking if CGContextAddLines is unavailable at run time.
func TryCGContextAddLines(c CGContextRef, points *corefoundation.CGPoint, count uintptr) error {
	if _cGContextAddLines == nil {
		return symbolCallError("CGContextAddLines", "10.0", _cGContextAddLinesErr)
	}
	_cGContextAddLines(c, points, count)
	return nil
}

// CGContextAddLines adds a sequence of connected straight-line segments to the current path.
//
// It panics if CGContextAddLines is unavailable at run time;
// use [TryCGContextAddLines] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextAddLines
func CGContextAddLines(c CGContextRef, points *corefoundation.CGPoint, count uintptr) {
	if callErr := TryCGContextAddLines(c, points, count); callErr != nil {
		panic(callErr)
	}
}

var _cGContextAddPath func(c CGContextRef, path CGPathRef)
var _cGContextAddPathErr error

// TryCGContextAddPath is like [CGContextAddPath] but returns an error
// instead of panicking if CGContextAddPath is unavailable at run time.
func TryCGContextAddPath(c CGContextRef, path CGPathRef) error {
	if _cGContextAddPath == nil {
		return symbolCallError("CGContextAddPath", "10.2", _cGContextAddPathErr)
	}
	_cGContextAddPath(c, path)
	return nil
}

// CGContextAddPath adds a previously created path object to the current path in a graphics context.
//
// It panics if CGContextAddPath is unavailable at run time;
// use [TryCGContextAddPath] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/addPath(_:)
func CGContextAddPath(c CGContextRef, path CGPathRef) {
	if callErr := TryCGContextAddPath(c, path); callErr != nil {
		panic(callErr)
	}
}

var _cGContextAddQuadCurveToPoint func(c CGContextRef, cpx float64, cpy float64, x float64, y float64)
var _cGContextAddQuadCurveToPointErr error

// TryCGContextAddQuadCurveToPoint is like [CGContextAddQuadCurveToPoint] but returns an error
// instead of panicking if CGContextAddQuadCurveToPoint is unavailable at run time.
func TryCGContextAddQuadCurveToPoint(c CGContextRef, cpx float64, cpy float64, x float64, y float64) error {
	if _cGContextAddQuadCurveToPoint == nil {
		return symbolCallError("CGContextAddQuadCurveToPoint", "10.0", _cGContextAddQuadCurveToPointErr)
	}
	_cGContextAddQuadCurveToPoint(c, cpx, cpy, x, y)
	return nil
}

// CGContextAddQuadCurveToPoint appends a quadratic Bézier curve from the current point, using a control point and an end point you specify.
//
// It panics if CGContextAddQuadCurveToPoint is unavailable at run time;
// use [TryCGContextAddQuadCurveToPoint] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextAddQuadCurveToPoint
func CGContextAddQuadCurveToPoint(c CGContextRef, cpx float64, cpy float64, x float64, y float64) {
	if callErr := TryCGContextAddQuadCurveToPoint(c, cpx, cpy, x, y); callErr != nil {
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

var _cGContextAddRects func(c CGContextRef, rects *corefoundation.CGRect, count uintptr)
var _cGContextAddRectsErr error

// TryCGContextAddRects is like [CGContextAddRects] but returns an error
// instead of panicking if CGContextAddRects is unavailable at run time.
func TryCGContextAddRects(c CGContextRef, rects *corefoundation.CGRect, count uintptr) error {
	if _cGContextAddRects == nil {
		return symbolCallError("CGContextAddRects", "10.0", _cGContextAddRectsErr)
	}
	_cGContextAddRects(c, rects, count)
	return nil
}

// CGContextAddRects adds a set of rectangular paths to the current path.
//
// It panics if CGContextAddRects is unavailable at run time;
// use [TryCGContextAddRects] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextAddRects
func CGContextAddRects(c CGContextRef, rects *corefoundation.CGRect, count uintptr) {
	if callErr := TryCGContextAddRects(c, rects, count); callErr != nil {
		panic(callErr)
	}
}

var _cGContextBeginPage func(c CGContextRef, mediaBox *corefoundation.CGRect)
var _cGContextBeginPageErr error

// TryCGContextBeginPage is like [CGContextBeginPage] but returns an error
// instead of panicking if CGContextBeginPage is unavailable at run time.
func TryCGContextBeginPage(c CGContextRef, mediaBox *corefoundation.CGRect) error {
	if _cGContextBeginPage == nil {
		return symbolCallError("CGContextBeginPage", "10.0", _cGContextBeginPageErr)
	}
	_cGContextBeginPage(c, mediaBox)
	return nil
}

// CGContextBeginPage starts a new page in a page-based graphics context.
//
// It panics if CGContextBeginPage is unavailable at run time;
// use [TryCGContextBeginPage] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/beginPage(mediaBox:)
func CGContextBeginPage(c CGContextRef, mediaBox *corefoundation.CGRect) {
	if callErr := TryCGContextBeginPage(c, mediaBox); callErr != nil {
		panic(callErr)
	}
}

var _cGContextBeginPath func(c CGContextRef)
var _cGContextBeginPathErr error

// TryCGContextBeginPath is like [CGContextBeginPath] but returns an error
// instead of panicking if CGContextBeginPath is unavailable at run time.
func TryCGContextBeginPath(c CGContextRef) error {
	if _cGContextBeginPath == nil {
		return symbolCallError("CGContextBeginPath", "10.0", _cGContextBeginPathErr)
	}
	_cGContextBeginPath(c)
	return nil
}

// CGContextBeginPath creates a new empty path in a graphics context.
//
// It panics if CGContextBeginPath is unavailable at run time;
// use [TryCGContextBeginPath] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/beginPath()
func CGContextBeginPath(c CGContextRef) {
	if callErr := TryCGContextBeginPath(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextBeginTransparencyLayer func(c CGContextRef, auxiliaryInfo corefoundation.CFDictionaryRef)
var _cGContextBeginTransparencyLayerErr error

// TryCGContextBeginTransparencyLayer is like [CGContextBeginTransparencyLayer] but returns an error
// instead of panicking if CGContextBeginTransparencyLayer is unavailable at run time.
func TryCGContextBeginTransparencyLayer(c CGContextRef, auxiliaryInfo corefoundation.CFDictionaryRef) error {
	if _cGContextBeginTransparencyLayer == nil {
		return symbolCallError("CGContextBeginTransparencyLayer", "10.3", _cGContextBeginTransparencyLayerErr)
	}
	_cGContextBeginTransparencyLayer(c, auxiliaryInfo)
	return nil
}

// CGContextBeginTransparencyLayer begins a transparency layer.
//
// It panics if CGContextBeginTransparencyLayer is unavailable at run time;
// use [TryCGContextBeginTransparencyLayer] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/beginTransparencyLayer(auxiliaryInfo:)
func CGContextBeginTransparencyLayer(c CGContextRef, auxiliaryInfo corefoundation.CFDictionaryRef) {
	if callErr := TryCGContextBeginTransparencyLayer(c, auxiliaryInfo); callErr != nil {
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

var _cGContextClip func(c CGContextRef)
var _cGContextClipErr error

// TryCGContextClip is like [CGContextClip] but returns an error
// instead of panicking if CGContextClip is unavailable at run time.
func TryCGContextClip(c CGContextRef) error {
	if _cGContextClip == nil {
		return symbolCallError("CGContextClip", "10.0", _cGContextClipErr)
	}
	_cGContextClip(c)
	return nil
}

// CGContextClip modifies the current clipping path, using the nonzero winding number rule.
//
// It panics if CGContextClip is unavailable at run time;
// use [TryCGContextClip] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextClip
func CGContextClip(c CGContextRef) {
	if callErr := TryCGContextClip(c); callErr != nil {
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

var _cGContextClipToRects func(c CGContextRef, rects *corefoundation.CGRect, count uintptr)
var _cGContextClipToRectsErr error

// TryCGContextClipToRects is like [CGContextClipToRects] but returns an error
// instead of panicking if CGContextClipToRects is unavailable at run time.
func TryCGContextClipToRects(c CGContextRef, rects *corefoundation.CGRect, count uintptr) error {
	if _cGContextClipToRects == nil {
		return symbolCallError("CGContextClipToRects", "10.0", _cGContextClipToRectsErr)
	}
	_cGContextClipToRects(c, rects, count)
	return nil
}

// CGContextClipToRects sets the clipping path to the intersection of the current clipping path with the region defined by an array of rectangles.
//
// It panics if CGContextClipToRects is unavailable at run time;
// use [TryCGContextClipToRects] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextClipToRects
func CGContextClipToRects(c CGContextRef, rects *corefoundation.CGRect, count uintptr) {
	if callErr := TryCGContextClipToRects(c, rects, count); callErr != nil {
		panic(callErr)
	}
}

var _cGContextClosePath func(c CGContextRef)
var _cGContextClosePathErr error

// TryCGContextClosePath is like [CGContextClosePath] but returns an error
// instead of panicking if CGContextClosePath is unavailable at run time.
func TryCGContextClosePath(c CGContextRef) error {
	if _cGContextClosePath == nil {
		return symbolCallError("CGContextClosePath", "10.0", _cGContextClosePathErr)
	}
	_cGContextClosePath(c)
	return nil
}

// CGContextClosePath closes and terminates the current path’s subpath.
//
// It panics if CGContextClosePath is unavailable at run time;
// use [TryCGContextClosePath] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/closePath()
func CGContextClosePath(c CGContextRef) {
	if callErr := TryCGContextClosePath(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextConcatCTM func(c CGContextRef, transform corefoundation.CGAffineTransform)
var _cGContextConcatCTMErr error

// TryCGContextConcatCTM is like [CGContextConcatCTM] but returns an error
// instead of panicking if CGContextConcatCTM is unavailable at run time.
func TryCGContextConcatCTM(c CGContextRef, transform corefoundation.CGAffineTransform) error {
	if _cGContextConcatCTM == nil {
		return symbolCallError("CGContextConcatCTM", "10.0", _cGContextConcatCTMErr)
	}
	_cGContextConcatCTM(c, transform)
	return nil
}

// CGContextConcatCTM transforms the user coordinate system in a context using a specified matrix.
//
// It panics if CGContextConcatCTM is unavailable at run time;
// use [TryCGContextConcatCTM] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/concatenate(_:)
func CGContextConcatCTM(c CGContextRef, transform corefoundation.CGAffineTransform) {
	if callErr := TryCGContextConcatCTM(c, transform); callErr != nil {
		panic(callErr)
	}
}

var _cGContextConvertPointToDeviceSpace func(c CGContextRef, point corefoundation.CGPoint) corefoundation.CGPoint
var _cGContextConvertPointToDeviceSpaceErr error

// TryCGContextConvertPointToDeviceSpace is like [CGContextConvertPointToDeviceSpace] but returns an error
// instead of panicking if CGContextConvertPointToDeviceSpace is unavailable at run time.
func TryCGContextConvertPointToDeviceSpace(c CGContextRef, point corefoundation.CGPoint) (corefoundation.CGPoint, error) {
	if _cGContextConvertPointToDeviceSpace == nil {
		return corefoundation.CGPoint{}, symbolCallError("CGContextConvertPointToDeviceSpace", "10.4", _cGContextConvertPointToDeviceSpaceErr)
	}
	return _cGContextConvertPointToDeviceSpace(c, point), nil
}

// CGContextConvertPointToDeviceSpace returns a point that is transformed from user space coordinates to device space coordinates.
//
// It panics if CGContextConvertPointToDeviceSpace is unavailable at run time;
// use [TryCGContextConvertPointToDeviceSpace] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/convertToDeviceSpace(_:)-53m7u
func CGContextConvertPointToDeviceSpace(c CGContextRef, point corefoundation.CGPoint) corefoundation.CGPoint {
	result, callErr := TryCGContextConvertPointToDeviceSpace(c, point)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextConvertPointToUserSpace func(c CGContextRef, point corefoundation.CGPoint) corefoundation.CGPoint
var _cGContextConvertPointToUserSpaceErr error

// TryCGContextConvertPointToUserSpace is like [CGContextConvertPointToUserSpace] but returns an error
// instead of panicking if CGContextConvertPointToUserSpace is unavailable at run time.
func TryCGContextConvertPointToUserSpace(c CGContextRef, point corefoundation.CGPoint) (corefoundation.CGPoint, error) {
	if _cGContextConvertPointToUserSpace == nil {
		return corefoundation.CGPoint{}, symbolCallError("CGContextConvertPointToUserSpace", "10.4", _cGContextConvertPointToUserSpaceErr)
	}
	return _cGContextConvertPointToUserSpace(c, point), nil
}

// CGContextConvertPointToUserSpace returns a point that is transformed from device space coordinates to user space coordinates.
//
// It panics if CGContextConvertPointToUserSpace is unavailable at run time;
// use [TryCGContextConvertPointToUserSpace] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/convertToUserSpace(_:)-3mtg3
func CGContextConvertPointToUserSpace(c CGContextRef, point corefoundation.CGPoint) corefoundation.CGPoint {
	result, callErr := TryCGContextConvertPointToUserSpace(c, point)
	if callErr != nil {
		panic(callErr)
	}
	return result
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

var _cGContextConvertSizeToDeviceSpace func(c CGContextRef, size corefoundation.CGSize) corefoundation.CGSize
var _cGContextConvertSizeToDeviceSpaceErr error

// TryCGContextConvertSizeToDeviceSpace is like [CGContextConvertSizeToDeviceSpace] but returns an error
// instead of panicking if CGContextConvertSizeToDeviceSpace is unavailable at run time.
func TryCGContextConvertSizeToDeviceSpace(c CGContextRef, size corefoundation.CGSize) (corefoundation.CGSize, error) {
	if _cGContextConvertSizeToDeviceSpace == nil {
		return corefoundation.CGSize{}, symbolCallError("CGContextConvertSizeToDeviceSpace", "10.4", _cGContextConvertSizeToDeviceSpaceErr)
	}
	return _cGContextConvertSizeToDeviceSpace(c, size), nil
}

// CGContextConvertSizeToDeviceSpace returns a size that is transformed from user space coordinates to device space coordinates.
//
// It panics if CGContextConvertSizeToDeviceSpace is unavailable at run time;
// use [TryCGContextConvertSizeToDeviceSpace] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/convertToDeviceSpace(_:)-224h2
func CGContextConvertSizeToDeviceSpace(c CGContextRef, size corefoundation.CGSize) corefoundation.CGSize {
	result, callErr := TryCGContextConvertSizeToDeviceSpace(c, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextConvertSizeToUserSpace func(c CGContextRef, size corefoundation.CGSize) corefoundation.CGSize
var _cGContextConvertSizeToUserSpaceErr error

// TryCGContextConvertSizeToUserSpace is like [CGContextConvertSizeToUserSpace] but returns an error
// instead of panicking if CGContextConvertSizeToUserSpace is unavailable at run time.
func TryCGContextConvertSizeToUserSpace(c CGContextRef, size corefoundation.CGSize) (corefoundation.CGSize, error) {
	if _cGContextConvertSizeToUserSpace == nil {
		return corefoundation.CGSize{}, symbolCallError("CGContextConvertSizeToUserSpace", "10.4", _cGContextConvertSizeToUserSpaceErr)
	}
	return _cGContextConvertSizeToUserSpace(c, size), nil
}

// CGContextConvertSizeToUserSpace returns a size that is transformed from device space coordinates to user space coordinates.
//
// It panics if CGContextConvertSizeToUserSpace is unavailable at run time;
// use [TryCGContextConvertSizeToUserSpace] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/convertToUserSpace(_:)-693ur
func CGContextConvertSizeToUserSpace(c CGContextRef, size corefoundation.CGSize) corefoundation.CGSize {
	result, callErr := TryCGContextConvertSizeToUserSpace(c, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextCopyPath func(c CGContextRef) CGPathRef
var _cGContextCopyPathErr error

// TryCGContextCopyPath is like [CGContextCopyPath] but returns an error
// instead of panicking if CGContextCopyPath is unavailable at run time.
func TryCGContextCopyPath(c CGContextRef) (CGPathRef, error) {
	if _cGContextCopyPath == nil {
		return *new(CGPathRef), symbolCallError("CGContextCopyPath", "10.2", _cGContextCopyPathErr)
	}
	return _cGContextCopyPath(c), nil
}

// CGContextCopyPath returns a path object built from the current path information in a graphics context.
//
// It panics if CGContextCopyPath is unavailable at run time;
// use [TryCGContextCopyPath] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/path
func CGContextCopyPath(c CGContextRef) CGPathRef {
	result, callErr := TryCGContextCopyPath(c)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextDrawConicGradient func(c CGContextRef, gradient CGGradientRef, center corefoundation.CGPoint, angle float64)
var _cGContextDrawConicGradientErr error

// TryCGContextDrawConicGradient is like [CGContextDrawConicGradient] but returns an error
// instead of panicking if CGContextDrawConicGradient is unavailable at run time.
func TryCGContextDrawConicGradient(c CGContextRef, gradient CGGradientRef, center corefoundation.CGPoint, angle float64) error {
	if _cGContextDrawConicGradient == nil {
		return symbolCallError("CGContextDrawConicGradient", "14.0", _cGContextDrawConicGradientErr)
	}
	_cGContextDrawConicGradient(c, gradient, center, angle)
	return nil
}

// CGContextDrawConicGradient.
//
// It panics if CGContextDrawConicGradient is unavailable at run time;
// use [TryCGContextDrawConicGradient] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextDrawConicGradient(_:_:_:_:)
func CGContextDrawConicGradient(c CGContextRef, gradient CGGradientRef, center corefoundation.CGPoint, angle float64) {
	if callErr := TryCGContextDrawConicGradient(c, gradient, center, angle); callErr != nil {
		panic(callErr)
	}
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

var _cGContextDrawLayerAtPoint func(context CGContextRef, point corefoundation.CGPoint, layer CGLayerRef)
var _cGContextDrawLayerAtPointErr error

// TryCGContextDrawLayerAtPoint is like [CGContextDrawLayerAtPoint] but returns an error
// instead of panicking if CGContextDrawLayerAtPoint is unavailable at run time.
func TryCGContextDrawLayerAtPoint(context CGContextRef, point corefoundation.CGPoint, layer CGLayerRef) error {
	if _cGContextDrawLayerAtPoint == nil {
		return symbolCallError("CGContextDrawLayerAtPoint", "10.4", _cGContextDrawLayerAtPointErr)
	}
	_cGContextDrawLayerAtPoint(context, point, layer)
	return nil
}

// CGContextDrawLayerAtPoint draws the contents of a CGLayer object at the specified point.
//
// It panics if CGContextDrawLayerAtPoint is unavailable at run time;
// use [TryCGContextDrawLayerAtPoint] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextDrawLayerAtPoint
func CGContextDrawLayerAtPoint(context CGContextRef, point corefoundation.CGPoint, layer CGLayerRef) {
	if callErr := TryCGContextDrawLayerAtPoint(context, point, layer); callErr != nil {
		panic(callErr)
	}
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

var _cGContextDrawLinearGradient func(c CGContextRef, gradient CGGradientRef, startPoint corefoundation.CGPoint, endPoint corefoundation.CGPoint, options CGGradientDrawingOptions)
var _cGContextDrawLinearGradientErr error

// TryCGContextDrawLinearGradient is like [CGContextDrawLinearGradient] but returns an error
// instead of panicking if CGContextDrawLinearGradient is unavailable at run time.
func TryCGContextDrawLinearGradient(c CGContextRef, gradient CGGradientRef, startPoint corefoundation.CGPoint, endPoint corefoundation.CGPoint, options CGGradientDrawingOptions) error {
	if _cGContextDrawLinearGradient == nil {
		return symbolCallError("CGContextDrawLinearGradient", "10.5", _cGContextDrawLinearGradientErr)
	}
	_cGContextDrawLinearGradient(c, gradient, startPoint, endPoint, options)
	return nil
}

// CGContextDrawLinearGradient paints a gradient fill that varies along the line defined by the provided starting and ending points.
//
// It panics if CGContextDrawLinearGradient is unavailable at run time;
// use [TryCGContextDrawLinearGradient] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/drawLinearGradient(_:start:end:options:)
func CGContextDrawLinearGradient(c CGContextRef, gradient CGGradientRef, startPoint corefoundation.CGPoint, endPoint corefoundation.CGPoint, options CGGradientDrawingOptions) {
	if callErr := TryCGContextDrawLinearGradient(c, gradient, startPoint, endPoint, options); callErr != nil {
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

var _cGContextDrawPDFPage func(c CGContextRef, page CGPDFPageRef)
var _cGContextDrawPDFPageErr error

// TryCGContextDrawPDFPage is like [CGContextDrawPDFPage] but returns an error
// instead of panicking if CGContextDrawPDFPage is unavailable at run time.
func TryCGContextDrawPDFPage(c CGContextRef, page CGPDFPageRef) error {
	if _cGContextDrawPDFPage == nil {
		return symbolCallError("CGContextDrawPDFPage", "10.3", _cGContextDrawPDFPageErr)
	}
	_cGContextDrawPDFPage(c, page)
	return nil
}

// CGContextDrawPDFPage draws the content of a PDF page into the current graphics context.
//
// It panics if CGContextDrawPDFPage is unavailable at run time;
// use [TryCGContextDrawPDFPage] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/drawPDFPage(_:)
func CGContextDrawPDFPage(c CGContextRef, page CGPDFPageRef) {
	if callErr := TryCGContextDrawPDFPage(c, page); callErr != nil {
		panic(callErr)
	}
}

var _cGContextDrawPath func(c CGContextRef, mode CGPathDrawingMode)
var _cGContextDrawPathErr error

// TryCGContextDrawPath is like [CGContextDrawPath] but returns an error
// instead of panicking if CGContextDrawPath is unavailable at run time.
func TryCGContextDrawPath(c CGContextRef, mode CGPathDrawingMode) error {
	if _cGContextDrawPath == nil {
		return symbolCallError("CGContextDrawPath", "10.0", _cGContextDrawPathErr)
	}
	_cGContextDrawPath(c, mode)
	return nil
}

// CGContextDrawPath draws the current path using the provided drawing mode.
//
// It panics if CGContextDrawPath is unavailable at run time;
// use [TryCGContextDrawPath] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/drawPath(using:)
func CGContextDrawPath(c CGContextRef, mode CGPathDrawingMode) {
	if callErr := TryCGContextDrawPath(c, mode); callErr != nil {
		panic(callErr)
	}
}

var _cGContextDrawRadialGradient func(c CGContextRef, gradient CGGradientRef, startCenter corefoundation.CGPoint, startRadius float64, endCenter corefoundation.CGPoint, endRadius float64, options CGGradientDrawingOptions)
var _cGContextDrawRadialGradientErr error

// TryCGContextDrawRadialGradient is like [CGContextDrawRadialGradient] but returns an error
// instead of panicking if CGContextDrawRadialGradient is unavailable at run time.
func TryCGContextDrawRadialGradient(c CGContextRef, gradient CGGradientRef, startCenter corefoundation.CGPoint, startRadius float64, endCenter corefoundation.CGPoint, endRadius float64, options CGGradientDrawingOptions) error {
	if _cGContextDrawRadialGradient == nil {
		return symbolCallError("CGContextDrawRadialGradient", "10.5", _cGContextDrawRadialGradientErr)
	}
	_cGContextDrawRadialGradient(c, gradient, startCenter, startRadius, endCenter, endRadius, options)
	return nil
}

// CGContextDrawRadialGradient paints a gradient fill that varies along the area defined by the provided starting and ending circles.
//
// It panics if CGContextDrawRadialGradient is unavailable at run time;
// use [TryCGContextDrawRadialGradient] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/drawRadialGradient(_:startCenter:startRadius:endCenter:endRadius:options:)
func CGContextDrawRadialGradient(c CGContextRef, gradient CGGradientRef, startCenter corefoundation.CGPoint, startRadius float64, endCenter corefoundation.CGPoint, endRadius float64, options CGGradientDrawingOptions) {
	if callErr := TryCGContextDrawRadialGradient(c, gradient, startCenter, startRadius, endCenter, endRadius, options); callErr != nil {
		panic(callErr)
	}
}

var _cGContextDrawShading func(c CGContextRef, shading CGShadingRef)
var _cGContextDrawShadingErr error

// TryCGContextDrawShading is like [CGContextDrawShading] but returns an error
// instead of panicking if CGContextDrawShading is unavailable at run time.
func TryCGContextDrawShading(c CGContextRef, shading CGShadingRef) error {
	if _cGContextDrawShading == nil {
		return symbolCallError("CGContextDrawShading", "10.2", _cGContextDrawShadingErr)
	}
	_cGContextDrawShading(c, shading)
	return nil
}

// CGContextDrawShading fills the clipping path of a context with the specified shading.
//
// It panics if CGContextDrawShading is unavailable at run time;
// use [TryCGContextDrawShading] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/drawShading(_:)
func CGContextDrawShading(c CGContextRef, shading CGShadingRef) {
	if callErr := TryCGContextDrawShading(c, shading); callErr != nil {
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

var _cGContextEOClip func(c CGContextRef)
var _cGContextEOClipErr error

// TryCGContextEOClip is like [CGContextEOClip] but returns an error
// instead of panicking if CGContextEOClip is unavailable at run time.
func TryCGContextEOClip(c CGContextRef) error {
	if _cGContextEOClip == nil {
		return symbolCallError("CGContextEOClip", "10.0", _cGContextEOClipErr)
	}
	_cGContextEOClip(c)
	return nil
}

// CGContextEOClip modifies the current clipping path, using the even-odd rule.
//
// It panics if CGContextEOClip is unavailable at run time;
// use [TryCGContextEOClip] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextEOClip
func CGContextEOClip(c CGContextRef) {
	if callErr := TryCGContextEOClip(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextEOFillPath func(c CGContextRef)
var _cGContextEOFillPathErr error

// TryCGContextEOFillPath is like [CGContextEOFillPath] but returns an error
// instead of panicking if CGContextEOFillPath is unavailable at run time.
func TryCGContextEOFillPath(c CGContextRef) error {
	if _cGContextEOFillPath == nil {
		return symbolCallError("CGContextEOFillPath", "10.0", _cGContextEOFillPathErr)
	}
	_cGContextEOFillPath(c)
	return nil
}

// CGContextEOFillPath paints the area within the current path, using the even-odd fill rule.
//
// It panics if CGContextEOFillPath is unavailable at run time;
// use [TryCGContextEOFillPath] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextEOFillPath
func CGContextEOFillPath(c CGContextRef) {
	if callErr := TryCGContextEOFillPath(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextEndPage func(c CGContextRef)
var _cGContextEndPageErr error

// TryCGContextEndPage is like [CGContextEndPage] but returns an error
// instead of panicking if CGContextEndPage is unavailable at run time.
func TryCGContextEndPage(c CGContextRef) error {
	if _cGContextEndPage == nil {
		return symbolCallError("CGContextEndPage", "10.0", _cGContextEndPageErr)
	}
	_cGContextEndPage(c)
	return nil
}

// CGContextEndPage ends the current page in a page-based graphics context.
//
// It panics if CGContextEndPage is unavailable at run time;
// use [TryCGContextEndPage] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/endPage()
func CGContextEndPage(c CGContextRef) {
	if callErr := TryCGContextEndPage(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextEndTransparencyLayer func(c CGContextRef)
var _cGContextEndTransparencyLayerErr error

// TryCGContextEndTransparencyLayer is like [CGContextEndTransparencyLayer] but returns an error
// instead of panicking if CGContextEndTransparencyLayer is unavailable at run time.
func TryCGContextEndTransparencyLayer(c CGContextRef) error {
	if _cGContextEndTransparencyLayer == nil {
		return symbolCallError("CGContextEndTransparencyLayer", "10.3", _cGContextEndTransparencyLayerErr)
	}
	_cGContextEndTransparencyLayer(c)
	return nil
}

// CGContextEndTransparencyLayer ends a transparency layer.
//
// It panics if CGContextEndTransparencyLayer is unavailable at run time;
// use [TryCGContextEndTransparencyLayer] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/endTransparencyLayer()
func CGContextEndTransparencyLayer(c CGContextRef) {
	if callErr := TryCGContextEndTransparencyLayer(c); callErr != nil {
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

var _cGContextFillPath func(c CGContextRef)
var _cGContextFillPathErr error

// TryCGContextFillPath is like [CGContextFillPath] but returns an error
// instead of panicking if CGContextFillPath is unavailable at run time.
func TryCGContextFillPath(c CGContextRef) error {
	if _cGContextFillPath == nil {
		return symbolCallError("CGContextFillPath", "10.0", _cGContextFillPathErr)
	}
	_cGContextFillPath(c)
	return nil
}

// CGContextFillPath paints the area within the current path, using the nonzero winding number rule.
//
// It panics if CGContextFillPath is unavailable at run time;
// use [TryCGContextFillPath] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextFillPath
func CGContextFillPath(c CGContextRef) {
	if callErr := TryCGContextFillPath(c); callErr != nil {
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

var _cGContextFillRects func(c CGContextRef, rects *corefoundation.CGRect, count uintptr)
var _cGContextFillRectsErr error

// TryCGContextFillRects is like [CGContextFillRects] but returns an error
// instead of panicking if CGContextFillRects is unavailable at run time.
func TryCGContextFillRects(c CGContextRef, rects *corefoundation.CGRect, count uintptr) error {
	if _cGContextFillRects == nil {
		return symbolCallError("CGContextFillRects", "10.0", _cGContextFillRectsErr)
	}
	_cGContextFillRects(c, rects, count)
	return nil
}

// CGContextFillRects paints the areas contained within the provided rectangles, using the fill color in the current graphics state.
//
// It panics if CGContextFillRects is unavailable at run time;
// use [TryCGContextFillRects] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextFillRects
func CGContextFillRects(c CGContextRef, rects *corefoundation.CGRect, count uintptr) {
	if callErr := TryCGContextFillRects(c, rects, count); callErr != nil {
		panic(callErr)
	}
}

var _cGContextFlush func(c CGContextRef)
var _cGContextFlushErr error

// TryCGContextFlush is like [CGContextFlush] but returns an error
// instead of panicking if CGContextFlush is unavailable at run time.
func TryCGContextFlush(c CGContextRef) error {
	if _cGContextFlush == nil {
		return symbolCallError("CGContextFlush", "10.0", _cGContextFlushErr)
	}
	_cGContextFlush(c)
	return nil
}

// CGContextFlush forces all pending drawing operations in a window context to be rendered immediately to the destination device.
//
// It panics if CGContextFlush is unavailable at run time;
// use [TryCGContextFlush] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/flush()
func CGContextFlush(c CGContextRef) {
	if callErr := TryCGContextFlush(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextGetCTM func(c CGContextRef) corefoundation.CGAffineTransform
var _cGContextGetCTMErr error

// TryCGContextGetCTM is like [CGContextGetCTM] but returns an error
// instead of panicking if CGContextGetCTM is unavailable at run time.
func TryCGContextGetCTM(c CGContextRef) (corefoundation.CGAffineTransform, error) {
	if _cGContextGetCTM == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGContextGetCTM", "10.0", _cGContextGetCTMErr)
	}
	return _cGContextGetCTM(c), nil
}

// CGContextGetCTM returns the current transformation matrix.
//
// It panics if CGContextGetCTM is unavailable at run time;
// use [TryCGContextGetCTM] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/ctm
func CGContextGetCTM(c CGContextRef) corefoundation.CGAffineTransform {
	result, callErr := TryCGContextGetCTM(c)
	if callErr != nil {
		panic(callErr)
	}
	return result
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

var _cGContextGetContentToneMappingInfo func(c CGContextRef) CGContentToneMappingInfo
var _cGContextGetContentToneMappingInfoErr error

// TryCGContextGetContentToneMappingInfo is like [CGContextGetContentToneMappingInfo] but returns an error
// instead of panicking if CGContextGetContentToneMappingInfo is unavailable at run time.
func TryCGContextGetContentToneMappingInfo(c CGContextRef) (CGContentToneMappingInfo, error) {
	if _cGContextGetContentToneMappingInfo == nil {
		return CGContentToneMappingInfo{}, symbolCallError("CGContextGetContentToneMappingInfo", "26.0", _cGContextGetContentToneMappingInfoErr)
	}
	return _cGContextGetContentToneMappingInfo(c), nil
}

// CGContextGetContentToneMappingInfo.
//
// It panics if CGContextGetContentToneMappingInfo is unavailable at run time;
// use [TryCGContextGetContentToneMappingInfo] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextGetContentToneMappingInfo
func CGContextGetContentToneMappingInfo(c CGContextRef) CGContentToneMappingInfo {
	result, callErr := TryCGContextGetContentToneMappingInfo(c)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextGetEDRTargetHeadroom func(c CGContextRef) float32
var _cGContextGetEDRTargetHeadroomErr error

// TryCGContextGetEDRTargetHeadroom is like [CGContextGetEDRTargetHeadroom] but returns an error
// instead of panicking if CGContextGetEDRTargetHeadroom is unavailable at run time.
func TryCGContextGetEDRTargetHeadroom(c CGContextRef) (float32, error) {
	if _cGContextGetEDRTargetHeadroom == nil {
		return 0.0, symbolCallError("CGContextGetEDRTargetHeadroom", "15.0", _cGContextGetEDRTargetHeadroomErr)
	}
	return _cGContextGetEDRTargetHeadroom(c), nil
}

// CGContextGetEDRTargetHeadroom.
//
// It panics if CGContextGetEDRTargetHeadroom is unavailable at run time;
// use [TryCGContextGetEDRTargetHeadroom] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextGetEDRTargetHeadroom(_:)
func CGContextGetEDRTargetHeadroom(c CGContextRef) float32 {
	result, callErr := TryCGContextGetEDRTargetHeadroom(c)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextGetInterpolationQuality func(c CGContextRef) CGInterpolationQuality
var _cGContextGetInterpolationQualityErr error

// TryCGContextGetInterpolationQuality is like [CGContextGetInterpolationQuality] but returns an error
// instead of panicking if CGContextGetInterpolationQuality is unavailable at run time.
func TryCGContextGetInterpolationQuality(c CGContextRef) (CGInterpolationQuality, error) {
	if _cGContextGetInterpolationQuality == nil {
		return *new(CGInterpolationQuality), symbolCallError("CGContextGetInterpolationQuality", "10.0", _cGContextGetInterpolationQualityErr)
	}
	return _cGContextGetInterpolationQuality(c), nil
}

// CGContextGetInterpolationQuality returns the current level of interpolation quality for a graphics context.
//
// It panics if CGContextGetInterpolationQuality is unavailable at run time;
// use [TryCGContextGetInterpolationQuality] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/interpolationQuality
func CGContextGetInterpolationQuality(c CGContextRef) CGInterpolationQuality {
	result, callErr := TryCGContextGetInterpolationQuality(c)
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

var _cGContextGetPathCurrentPoint func(c CGContextRef) corefoundation.CGPoint
var _cGContextGetPathCurrentPointErr error

// TryCGContextGetPathCurrentPoint is like [CGContextGetPathCurrentPoint] but returns an error
// instead of panicking if CGContextGetPathCurrentPoint is unavailable at run time.
func TryCGContextGetPathCurrentPoint(c CGContextRef) (corefoundation.CGPoint, error) {
	if _cGContextGetPathCurrentPoint == nil {
		return corefoundation.CGPoint{}, symbolCallError("CGContextGetPathCurrentPoint", "10.0", _cGContextGetPathCurrentPointErr)
	}
	return _cGContextGetPathCurrentPoint(c), nil
}

// CGContextGetPathCurrentPoint returns the current point in a non-empty path.
//
// It panics if CGContextGetPathCurrentPoint is unavailable at run time;
// use [TryCGContextGetPathCurrentPoint] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/currentPointOfPath
func CGContextGetPathCurrentPoint(c CGContextRef) corefoundation.CGPoint {
	result, callErr := TryCGContextGetPathCurrentPoint(c)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextGetTextMatrix func(c CGContextRef) corefoundation.CGAffineTransform
var _cGContextGetTextMatrixErr error

// TryCGContextGetTextMatrix is like [CGContextGetTextMatrix] but returns an error
// instead of panicking if CGContextGetTextMatrix is unavailable at run time.
func TryCGContextGetTextMatrix(c CGContextRef) (corefoundation.CGAffineTransform, error) {
	if _cGContextGetTextMatrix == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGContextGetTextMatrix", "10.0", _cGContextGetTextMatrixErr)
	}
	return _cGContextGetTextMatrix(c), nil
}

// CGContextGetTextMatrix returns the current text matrix.
//
// It panics if CGContextGetTextMatrix is unavailable at run time;
// use [TryCGContextGetTextMatrix] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/textMatrix
func CGContextGetTextMatrix(c CGContextRef) corefoundation.CGAffineTransform {
	result, callErr := TryCGContextGetTextMatrix(c)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextGetTextPosition func(c CGContextRef) corefoundation.CGPoint
var _cGContextGetTextPositionErr error

// TryCGContextGetTextPosition is like [CGContextGetTextPosition] but returns an error
// instead of panicking if CGContextGetTextPosition is unavailable at run time.
func TryCGContextGetTextPosition(c CGContextRef) (corefoundation.CGPoint, error) {
	if _cGContextGetTextPosition == nil {
		return corefoundation.CGPoint{}, symbolCallError("CGContextGetTextPosition", "10.0", _cGContextGetTextPositionErr)
	}
	return _cGContextGetTextPosition(c), nil
}

// CGContextGetTextPosition.
//
// It panics if CGContextGetTextPosition is unavailable at run time;
// use [TryCGContextGetTextPosition] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextGetTextPosition
func CGContextGetTextPosition(c CGContextRef) corefoundation.CGPoint {
	result, callErr := TryCGContextGetTextPosition(c)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextGetTypeIDSymbol uintptr
var _cGContextGetTypeIDErr error

// TryCGContextGetTypeID is like [CGContextGetTypeID] but returns an error
// instead of panicking if CGContextGetTypeID is unavailable at run time.
func TryCGContextGetTypeID() (uint, error) {
	if _cGContextGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGContextGetTypeID", "10.2", _cGContextGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGContextGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGContextGetTypeID returns the type identifier for a graphics context.
//
// It panics if CGContextGetTypeID is unavailable at run time;
// use [TryCGContextGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/typeID
func CGContextGetTypeID() uint {
	result, callErr := TryCGContextGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextGetUserSpaceToDeviceSpaceTransform func(c CGContextRef) corefoundation.CGAffineTransform
var _cGContextGetUserSpaceToDeviceSpaceTransformErr error

// TryCGContextGetUserSpaceToDeviceSpaceTransform is like [CGContextGetUserSpaceToDeviceSpaceTransform] but returns an error
// instead of panicking if CGContextGetUserSpaceToDeviceSpaceTransform is unavailable at run time.
func TryCGContextGetUserSpaceToDeviceSpaceTransform(c CGContextRef) (corefoundation.CGAffineTransform, error) {
	if _cGContextGetUserSpaceToDeviceSpaceTransform == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGContextGetUserSpaceToDeviceSpaceTransform", "10.4", _cGContextGetUserSpaceToDeviceSpaceTransformErr)
	}
	return _cGContextGetUserSpaceToDeviceSpaceTransform(c), nil
}

// CGContextGetUserSpaceToDeviceSpaceTransform returns an affine transform that maps user space coordinates to device space coordinates.
//
// It panics if CGContextGetUserSpaceToDeviceSpaceTransform is unavailable at run time;
// use [TryCGContextGetUserSpaceToDeviceSpaceTransform] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/userSpaceToDeviceSpaceTransform
func CGContextGetUserSpaceToDeviceSpaceTransform(c CGContextRef) corefoundation.CGAffineTransform {
	result, callErr := TryCGContextGetUserSpaceToDeviceSpaceTransform(c)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextIsPathEmpty func(c CGContextRef) bool
var _cGContextIsPathEmptyErr error

// TryCGContextIsPathEmpty is like [CGContextIsPathEmpty] but returns an error
// instead of panicking if CGContextIsPathEmpty is unavailable at run time.
func TryCGContextIsPathEmpty(c CGContextRef) (bool, error) {
	if _cGContextIsPathEmpty == nil {
		return false, symbolCallError("CGContextIsPathEmpty", "10.0", _cGContextIsPathEmptyErr)
	}
	return _cGContextIsPathEmpty(c), nil
}

// CGContextIsPathEmpty indicates whether the current path contains any subpaths.
//
// It panics if CGContextIsPathEmpty is unavailable at run time;
// use [TryCGContextIsPathEmpty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/isPathEmpty
func CGContextIsPathEmpty(c CGContextRef) bool {
	result, callErr := TryCGContextIsPathEmpty(c)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextMoveToPoint func(c CGContextRef, x float64, y float64)
var _cGContextMoveToPointErr error

// TryCGContextMoveToPoint is like [CGContextMoveToPoint] but returns an error
// instead of panicking if CGContextMoveToPoint is unavailable at run time.
func TryCGContextMoveToPoint(c CGContextRef, x float64, y float64) error {
	if _cGContextMoveToPoint == nil {
		return symbolCallError("CGContextMoveToPoint", "10.0", _cGContextMoveToPointErr)
	}
	_cGContextMoveToPoint(c, x, y)
	return nil
}

// CGContextMoveToPoint begins a new subpath at the point you specify.
//
// It panics if CGContextMoveToPoint is unavailable at run time;
// use [TryCGContextMoveToPoint] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextMoveToPoint
func CGContextMoveToPoint(c CGContextRef, x float64, y float64) {
	if callErr := TryCGContextMoveToPoint(c, x, y); callErr != nil {
		panic(callErr)
	}
}

var _cGContextPathContainsPoint func(c CGContextRef, point corefoundation.CGPoint, mode CGPathDrawingMode) bool
var _cGContextPathContainsPointErr error

// TryCGContextPathContainsPoint is like [CGContextPathContainsPoint] but returns an error
// instead of panicking if CGContextPathContainsPoint is unavailable at run time.
func TryCGContextPathContainsPoint(c CGContextRef, point corefoundation.CGPoint, mode CGPathDrawingMode) (bool, error) {
	if _cGContextPathContainsPoint == nil {
		return false, symbolCallError("CGContextPathContainsPoint", "10.4", _cGContextPathContainsPointErr)
	}
	return _cGContextPathContainsPoint(c, point, mode), nil
}

// CGContextPathContainsPoint checks to see whether the specified point is contained in the current path.
//
// It panics if CGContextPathContainsPoint is unavailable at run time;
// use [TryCGContextPathContainsPoint] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/pathContains(_:mode:)
func CGContextPathContainsPoint(c CGContextRef, point corefoundation.CGPoint, mode CGPathDrawingMode) bool {
	result, callErr := TryCGContextPathContainsPoint(c, point, mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextRelease func(c CGContextRef)
var _cGContextReleaseErr error

// TryCGContextRelease is like [CGContextRelease] but returns an error
// instead of panicking if CGContextRelease is unavailable at run time.
func TryCGContextRelease(c CGContextRef) error {
	if _cGContextRelease == nil {
		return symbolCallError("CGContextRelease", "10.0", _cGContextReleaseErr)
	}
	_cGContextRelease(c)
	return nil
}

// CGContextRelease decrements the retain count of a graphics context.
//
// It panics if CGContextRelease is unavailable at run time;
// use [TryCGContextRelease] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextRelease
func CGContextRelease(c CGContextRef) {
	if callErr := TryCGContextRelease(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextReplacePathWithStrokedPath func(c CGContextRef)
var _cGContextReplacePathWithStrokedPathErr error

// TryCGContextReplacePathWithStrokedPath is like [CGContextReplacePathWithStrokedPath] but returns an error
// instead of panicking if CGContextReplacePathWithStrokedPath is unavailable at run time.
func TryCGContextReplacePathWithStrokedPath(c CGContextRef) error {
	if _cGContextReplacePathWithStrokedPath == nil {
		return symbolCallError("CGContextReplacePathWithStrokedPath", "10.4", _cGContextReplacePathWithStrokedPathErr)
	}
	_cGContextReplacePathWithStrokedPath(c)
	return nil
}

// CGContextReplacePathWithStrokedPath replaces the path in the graphics context with the stroked version of the path.
//
// It panics if CGContextReplacePathWithStrokedPath is unavailable at run time;
// use [TryCGContextReplacePathWithStrokedPath] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/replacePathWithStrokedPath()
func CGContextReplacePathWithStrokedPath(c CGContextRef) {
	if callErr := TryCGContextReplacePathWithStrokedPath(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextResetClip func(c CGContextRef)
var _cGContextResetClipErr error

// TryCGContextResetClip is like [CGContextResetClip] but returns an error
// instead of panicking if CGContextResetClip is unavailable at run time.
func TryCGContextResetClip(c CGContextRef) error {
	if _cGContextResetClip == nil {
		return symbolCallError("CGContextResetClip", "", _cGContextResetClipErr)
	}
	_cGContextResetClip(c)
	return nil
}

// CGContextResetClip.
//
// It panics if CGContextResetClip is unavailable at run time;
// use [TryCGContextResetClip] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/resetClip()
func CGContextResetClip(c CGContextRef) {
	if callErr := TryCGContextResetClip(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextRestoreGState func(c CGContextRef)
var _cGContextRestoreGStateErr error

// TryCGContextRestoreGState is like [CGContextRestoreGState] but returns an error
// instead of panicking if CGContextRestoreGState is unavailable at run time.
func TryCGContextRestoreGState(c CGContextRef) error {
	if _cGContextRestoreGState == nil {
		return symbolCallError("CGContextRestoreGState", "10.0", _cGContextRestoreGStateErr)
	}
	_cGContextRestoreGState(c)
	return nil
}

// CGContextRestoreGState sets the current graphics state to the state most recently saved.
//
// It panics if CGContextRestoreGState is unavailable at run time;
// use [TryCGContextRestoreGState] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/restoreGState()
func CGContextRestoreGState(c CGContextRef) {
	if callErr := TryCGContextRestoreGState(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextRetain func(c CGContextRef) CGContextRef
var _cGContextRetainErr error

// TryCGContextRetain is like [CGContextRetain] but returns an error
// instead of panicking if CGContextRetain is unavailable at run time.
func TryCGContextRetain(c CGContextRef) (CGContextRef, error) {
	if _cGContextRetain == nil {
		return *new(CGContextRef), symbolCallError("CGContextRetain", "10.0", _cGContextRetainErr)
	}
	return _cGContextRetain(c), nil
}

// CGContextRetain increments the retain count of a graphics context.
//
// It panics if CGContextRetain is unavailable at run time;
// use [TryCGContextRetain] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextRetain
func CGContextRetain(c CGContextRef) CGContextRef {
	result, callErr := TryCGContextRetain(c)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextRotateCTM func(c CGContextRef, angle float64)
var _cGContextRotateCTMErr error

// TryCGContextRotateCTM is like [CGContextRotateCTM] but returns an error
// instead of panicking if CGContextRotateCTM is unavailable at run time.
func TryCGContextRotateCTM(c CGContextRef, angle float64) error {
	if _cGContextRotateCTM == nil {
		return symbolCallError("CGContextRotateCTM", "10.0", _cGContextRotateCTMErr)
	}
	_cGContextRotateCTM(c, angle)
	return nil
}

// CGContextRotateCTM rotates the user coordinate system in a context.
//
// It panics if CGContextRotateCTM is unavailable at run time;
// use [TryCGContextRotateCTM] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/rotate(by:)
func CGContextRotateCTM(c CGContextRef, angle float64) {
	if callErr := TryCGContextRotateCTM(c, angle); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSaveGState func(c CGContextRef)
var _cGContextSaveGStateErr error

// TryCGContextSaveGState is like [CGContextSaveGState] but returns an error
// instead of panicking if CGContextSaveGState is unavailable at run time.
func TryCGContextSaveGState(c CGContextRef) error {
	if _cGContextSaveGState == nil {
		return symbolCallError("CGContextSaveGState", "10.0", _cGContextSaveGStateErr)
	}
	_cGContextSaveGState(c)
	return nil
}

// CGContextSaveGState pushes a copy of the current graphics state onto the graphics state stack for the context.
//
// It panics if CGContextSaveGState is unavailable at run time;
// use [TryCGContextSaveGState] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/saveGState()
func CGContextSaveGState(c CGContextRef) {
	if callErr := TryCGContextSaveGState(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextScaleCTM func(c CGContextRef, sx float64, sy float64)
var _cGContextScaleCTMErr error

// TryCGContextScaleCTM is like [CGContextScaleCTM] but returns an error
// instead of panicking if CGContextScaleCTM is unavailable at run time.
func TryCGContextScaleCTM(c CGContextRef, sx float64, sy float64) error {
	if _cGContextScaleCTM == nil {
		return symbolCallError("CGContextScaleCTM", "10.0", _cGContextScaleCTMErr)
	}
	_cGContextScaleCTM(c, sx, sy)
	return nil
}

// CGContextScaleCTM changes the scale of the user coordinate system in a context.
//
// It panics if CGContextScaleCTM is unavailable at run time;
// use [TryCGContextScaleCTM] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/scaleBy(x:y:)
func CGContextScaleCTM(c CGContextRef, sx float64, sy float64) {
	if callErr := TryCGContextScaleCTM(c, sx, sy); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetAllowsAntialiasing func(c CGContextRef, allowsAntialiasing bool)
var _cGContextSetAllowsAntialiasingErr error

// TryCGContextSetAllowsAntialiasing is like [CGContextSetAllowsAntialiasing] but returns an error
// instead of panicking if CGContextSetAllowsAntialiasing is unavailable at run time.
func TryCGContextSetAllowsAntialiasing(c CGContextRef, allowsAntialiasing bool) error {
	if _cGContextSetAllowsAntialiasing == nil {
		return symbolCallError("CGContextSetAllowsAntialiasing", "10.4", _cGContextSetAllowsAntialiasingErr)
	}
	_cGContextSetAllowsAntialiasing(c, allowsAntialiasing)
	return nil
}

// CGContextSetAllowsAntialiasing sets whether or not to allow antialiasing for a graphics context.
//
// It panics if CGContextSetAllowsAntialiasing is unavailable at run time;
// use [TryCGContextSetAllowsAntialiasing] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setAllowsAntialiasing(_:)
func CGContextSetAllowsAntialiasing(c CGContextRef, allowsAntialiasing bool) {
	if callErr := TryCGContextSetAllowsAntialiasing(c, allowsAntialiasing); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetAllowsFontSmoothing func(c CGContextRef, allowsFontSmoothing bool)
var _cGContextSetAllowsFontSmoothingErr error

// TryCGContextSetAllowsFontSmoothing is like [CGContextSetAllowsFontSmoothing] but returns an error
// instead of panicking if CGContextSetAllowsFontSmoothing is unavailable at run time.
func TryCGContextSetAllowsFontSmoothing(c CGContextRef, allowsFontSmoothing bool) error {
	if _cGContextSetAllowsFontSmoothing == nil {
		return symbolCallError("CGContextSetAllowsFontSmoothing", "10.2", _cGContextSetAllowsFontSmoothingErr)
	}
	_cGContextSetAllowsFontSmoothing(c, allowsFontSmoothing)
	return nil
}

// CGContextSetAllowsFontSmoothing sets whether or not to allow font smoothing for a graphics context.
//
// It panics if CGContextSetAllowsFontSmoothing is unavailable at run time;
// use [TryCGContextSetAllowsFontSmoothing] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setAllowsFontSmoothing(_:)
func CGContextSetAllowsFontSmoothing(c CGContextRef, allowsFontSmoothing bool) {
	if callErr := TryCGContextSetAllowsFontSmoothing(c, allowsFontSmoothing); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetAllowsFontSubpixelPositioning func(c CGContextRef, allowsFontSubpixelPositioning bool)
var _cGContextSetAllowsFontSubpixelPositioningErr error

// TryCGContextSetAllowsFontSubpixelPositioning is like [CGContextSetAllowsFontSubpixelPositioning] but returns an error
// instead of panicking if CGContextSetAllowsFontSubpixelPositioning is unavailable at run time.
func TryCGContextSetAllowsFontSubpixelPositioning(c CGContextRef, allowsFontSubpixelPositioning bool) error {
	if _cGContextSetAllowsFontSubpixelPositioning == nil {
		return symbolCallError("CGContextSetAllowsFontSubpixelPositioning", "10.5", _cGContextSetAllowsFontSubpixelPositioningErr)
	}
	_cGContextSetAllowsFontSubpixelPositioning(c, allowsFontSubpixelPositioning)
	return nil
}

// CGContextSetAllowsFontSubpixelPositioning sets whether or not to allow subpixel positioning for a graphics context.
//
// It panics if CGContextSetAllowsFontSubpixelPositioning is unavailable at run time;
// use [TryCGContextSetAllowsFontSubpixelPositioning] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setAllowsFontSubpixelPositioning(_:)
func CGContextSetAllowsFontSubpixelPositioning(c CGContextRef, allowsFontSubpixelPositioning bool) {
	if callErr := TryCGContextSetAllowsFontSubpixelPositioning(c, allowsFontSubpixelPositioning); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetAllowsFontSubpixelQuantization func(c CGContextRef, allowsFontSubpixelQuantization bool)
var _cGContextSetAllowsFontSubpixelQuantizationErr error

// TryCGContextSetAllowsFontSubpixelQuantization is like [CGContextSetAllowsFontSubpixelQuantization] but returns an error
// instead of panicking if CGContextSetAllowsFontSubpixelQuantization is unavailable at run time.
func TryCGContextSetAllowsFontSubpixelQuantization(c CGContextRef, allowsFontSubpixelQuantization bool) error {
	if _cGContextSetAllowsFontSubpixelQuantization == nil {
		return symbolCallError("CGContextSetAllowsFontSubpixelQuantization", "10.5", _cGContextSetAllowsFontSubpixelQuantizationErr)
	}
	_cGContextSetAllowsFontSubpixelQuantization(c, allowsFontSubpixelQuantization)
	return nil
}

// CGContextSetAllowsFontSubpixelQuantization sets whether or not to allow subpixel quantization for a graphics context.
//
// It panics if CGContextSetAllowsFontSubpixelQuantization is unavailable at run time;
// use [TryCGContextSetAllowsFontSubpixelQuantization] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setAllowsFontSubpixelQuantization(_:)
func CGContextSetAllowsFontSubpixelQuantization(c CGContextRef, allowsFontSubpixelQuantization bool) {
	if callErr := TryCGContextSetAllowsFontSubpixelQuantization(c, allowsFontSubpixelQuantization); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetAlpha func(c CGContextRef, alpha float64)
var _cGContextSetAlphaErr error

// TryCGContextSetAlpha is like [CGContextSetAlpha] but returns an error
// instead of panicking if CGContextSetAlpha is unavailable at run time.
func TryCGContextSetAlpha(c CGContextRef, alpha float64) error {
	if _cGContextSetAlpha == nil {
		return symbolCallError("CGContextSetAlpha", "10.0", _cGContextSetAlphaErr)
	}
	_cGContextSetAlpha(c, alpha)
	return nil
}

// CGContextSetAlpha sets the opacity level for objects drawn in a graphics context.
//
// It panics if CGContextSetAlpha is unavailable at run time;
// use [TryCGContextSetAlpha] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setAlpha(_:)
func CGContextSetAlpha(c CGContextRef, alpha float64) {
	if callErr := TryCGContextSetAlpha(c, alpha); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetBlendMode func(c CGContextRef, mode CGBlendMode)
var _cGContextSetBlendModeErr error

// TryCGContextSetBlendMode is like [CGContextSetBlendMode] but returns an error
// instead of panicking if CGContextSetBlendMode is unavailable at run time.
func TryCGContextSetBlendMode(c CGContextRef, mode CGBlendMode) error {
	if _cGContextSetBlendMode == nil {
		return symbolCallError("CGContextSetBlendMode", "10.4", _cGContextSetBlendModeErr)
	}
	_cGContextSetBlendMode(c, mode)
	return nil
}

// CGContextSetBlendMode sets how sample values are composited by a graphics context.
//
// It panics if CGContextSetBlendMode is unavailable at run time;
// use [TryCGContextSetBlendMode] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setBlendMode(_:)
func CGContextSetBlendMode(c CGContextRef, mode CGBlendMode) {
	if callErr := TryCGContextSetBlendMode(c, mode); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetCMYKFillColor func(c CGContextRef, cyan float64, magenta float64, yellow float64, black float64, alpha float64)
var _cGContextSetCMYKFillColorErr error

// TryCGContextSetCMYKFillColor is like [CGContextSetCMYKFillColor] but returns an error
// instead of panicking if CGContextSetCMYKFillColor is unavailable at run time.
func TryCGContextSetCMYKFillColor(c CGContextRef, cyan float64, magenta float64, yellow float64, black float64, alpha float64) error {
	if _cGContextSetCMYKFillColor == nil {
		return symbolCallError("CGContextSetCMYKFillColor", "10.0", _cGContextSetCMYKFillColorErr)
	}
	_cGContextSetCMYKFillColor(c, cyan, magenta, yellow, black, alpha)
	return nil
}

// CGContextSetCMYKFillColor sets the current fill color to a value in the DeviceCMYK color space.
//
// It panics if CGContextSetCMYKFillColor is unavailable at run time;
// use [TryCGContextSetCMYKFillColor] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setFillColor(cyan:magenta:yellow:black:alpha:)
func CGContextSetCMYKFillColor(c CGContextRef, cyan float64, magenta float64, yellow float64, black float64, alpha float64) {
	if callErr := TryCGContextSetCMYKFillColor(c, cyan, magenta, yellow, black, alpha); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetCMYKStrokeColor func(c CGContextRef, cyan float64, magenta float64, yellow float64, black float64, alpha float64)
var _cGContextSetCMYKStrokeColorErr error

// TryCGContextSetCMYKStrokeColor is like [CGContextSetCMYKStrokeColor] but returns an error
// instead of panicking if CGContextSetCMYKStrokeColor is unavailable at run time.
func TryCGContextSetCMYKStrokeColor(c CGContextRef, cyan float64, magenta float64, yellow float64, black float64, alpha float64) error {
	if _cGContextSetCMYKStrokeColor == nil {
		return symbolCallError("CGContextSetCMYKStrokeColor", "10.0", _cGContextSetCMYKStrokeColorErr)
	}
	_cGContextSetCMYKStrokeColor(c, cyan, magenta, yellow, black, alpha)
	return nil
}

// CGContextSetCMYKStrokeColor sets the current stroke color to a value in the DeviceCMYK color space.
//
// It panics if CGContextSetCMYKStrokeColor is unavailable at run time;
// use [TryCGContextSetCMYKStrokeColor] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setStrokeColor(cyan:magenta:yellow:black:alpha:)
func CGContextSetCMYKStrokeColor(c CGContextRef, cyan float64, magenta float64, yellow float64, black float64, alpha float64) {
	if callErr := TryCGContextSetCMYKStrokeColor(c, cyan, magenta, yellow, black, alpha); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetCharacterSpacing func(c CGContextRef, spacing float64)
var _cGContextSetCharacterSpacingErr error

// TryCGContextSetCharacterSpacing is like [CGContextSetCharacterSpacing] but returns an error
// instead of panicking if CGContextSetCharacterSpacing is unavailable at run time.
func TryCGContextSetCharacterSpacing(c CGContextRef, spacing float64) error {
	if _cGContextSetCharacterSpacing == nil {
		return symbolCallError("CGContextSetCharacterSpacing", "10.0", _cGContextSetCharacterSpacingErr)
	}
	_cGContextSetCharacterSpacing(c, spacing)
	return nil
}

// CGContextSetCharacterSpacing sets the current character spacing.
//
// It panics if CGContextSetCharacterSpacing is unavailable at run time;
// use [TryCGContextSetCharacterSpacing] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setCharacterSpacing(_:)
func CGContextSetCharacterSpacing(c CGContextRef, spacing float64) {
	if callErr := TryCGContextSetCharacterSpacing(c, spacing); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetContentToneMappingInfo func(c CGContextRef, info CGContentToneMappingInfo)
var _cGContextSetContentToneMappingInfoErr error

// TryCGContextSetContentToneMappingInfo is like [CGContextSetContentToneMappingInfo] but returns an error
// instead of panicking if CGContextSetContentToneMappingInfo is unavailable at run time.
func TryCGContextSetContentToneMappingInfo(c CGContextRef, info CGContentToneMappingInfo) error {
	if _cGContextSetContentToneMappingInfo == nil {
		return symbolCallError("CGContextSetContentToneMappingInfo", "26.0", _cGContextSetContentToneMappingInfoErr)
	}
	_cGContextSetContentToneMappingInfo(c, info)
	return nil
}

// CGContextSetContentToneMappingInfo.
//
// It panics if CGContextSetContentToneMappingInfo is unavailable at run time;
// use [TryCGContextSetContentToneMappingInfo] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextSetContentToneMappingInfo
func CGContextSetContentToneMappingInfo(c CGContextRef, info CGContentToneMappingInfo) {
	if callErr := TryCGContextSetContentToneMappingInfo(c, info); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetEDRTargetHeadroom func(c CGContextRef, headroom float32) bool
var _cGContextSetEDRTargetHeadroomErr error

// TryCGContextSetEDRTargetHeadroom is like [CGContextSetEDRTargetHeadroom] but returns an error
// instead of panicking if CGContextSetEDRTargetHeadroom is unavailable at run time.
func TryCGContextSetEDRTargetHeadroom(c CGContextRef, headroom float32) (bool, error) {
	if _cGContextSetEDRTargetHeadroom == nil {
		return false, symbolCallError("CGContextSetEDRTargetHeadroom", "15.0", _cGContextSetEDRTargetHeadroomErr)
	}
	return _cGContextSetEDRTargetHeadroom(c, headroom), nil
}

// CGContextSetEDRTargetHeadroom.
//
// It panics if CGContextSetEDRTargetHeadroom is unavailable at run time;
// use [TryCGContextSetEDRTargetHeadroom] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setEDRTargetHeadroom(_:)
func CGContextSetEDRTargetHeadroom(c CGContextRef, headroom float32) bool {
	result, callErr := TryCGContextSetEDRTargetHeadroom(c, headroom)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGContextSetFillColor func(c CGContextRef, components *float64)
var _cGContextSetFillColorErr error

// TryCGContextSetFillColor is like [CGContextSetFillColor] but returns an error
// instead of panicking if CGContextSetFillColor is unavailable at run time.
func TryCGContextSetFillColor(c CGContextRef, components *float64) error {
	if _cGContextSetFillColor == nil {
		return symbolCallError("CGContextSetFillColor", "10.0", _cGContextSetFillColorErr)
	}
	_cGContextSetFillColor(c, components)
	return nil
}

// CGContextSetFillColor sets the current fill color.
//
// It panics if CGContextSetFillColor is unavailable at run time;
// use [TryCGContextSetFillColor] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setFillColor(_:)-756dy
func CGContextSetFillColor(c CGContextRef, components *float64) {
	if callErr := TryCGContextSetFillColor(c, components); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetFillColorSpace func(c CGContextRef, space CGColorSpaceRef)
var _cGContextSetFillColorSpaceErr error

// TryCGContextSetFillColorSpace is like [CGContextSetFillColorSpace] but returns an error
// instead of panicking if CGContextSetFillColorSpace is unavailable at run time.
func TryCGContextSetFillColorSpace(c CGContextRef, space CGColorSpaceRef) error {
	if _cGContextSetFillColorSpace == nil {
		return symbolCallError("CGContextSetFillColorSpace", "10.0", _cGContextSetFillColorSpaceErr)
	}
	_cGContextSetFillColorSpace(c, space)
	return nil
}

// CGContextSetFillColorSpace sets the fill color space in a graphics context.
//
// It panics if CGContextSetFillColorSpace is unavailable at run time;
// use [TryCGContextSetFillColorSpace] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setFillColorSpace(_:)
func CGContextSetFillColorSpace(c CGContextRef, space CGColorSpaceRef) {
	if callErr := TryCGContextSetFillColorSpace(c, space); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetFillColorWithColor func(c CGContextRef, color CGColorRef)
var _cGContextSetFillColorWithColorErr error

// TryCGContextSetFillColorWithColor is like [CGContextSetFillColorWithColor] but returns an error
// instead of panicking if CGContextSetFillColorWithColor is unavailable at run time.
func TryCGContextSetFillColorWithColor(c CGContextRef, color CGColorRef) error {
	if _cGContextSetFillColorWithColor == nil {
		return symbolCallError("CGContextSetFillColorWithColor", "10.3", _cGContextSetFillColorWithColorErr)
	}
	_cGContextSetFillColorWithColor(c, color)
	return nil
}

// CGContextSetFillColorWithColor sets the current fill color in a graphics context, using a CGColor.
//
// It panics if CGContextSetFillColorWithColor is unavailable at run time;
// use [TryCGContextSetFillColorWithColor] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setFillColor(_:)-8lhn8
func CGContextSetFillColorWithColor(c CGContextRef, color CGColorRef) {
	if callErr := TryCGContextSetFillColorWithColor(c, color); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetFillPattern func(c CGContextRef, pattern CGPatternRef, components *float64)
var _cGContextSetFillPatternErr error

// TryCGContextSetFillPattern is like [CGContextSetFillPattern] but returns an error
// instead of panicking if CGContextSetFillPattern is unavailable at run time.
func TryCGContextSetFillPattern(c CGContextRef, pattern CGPatternRef, components *float64) error {
	if _cGContextSetFillPattern == nil {
		return symbolCallError("CGContextSetFillPattern", "10.0", _cGContextSetFillPatternErr)
	}
	_cGContextSetFillPattern(c, pattern, components)
	return nil
}

// CGContextSetFillPattern sets the fill pattern in the specified graphics context.
//
// It panics if CGContextSetFillPattern is unavailable at run time;
// use [TryCGContextSetFillPattern] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setFillPattern(_:colorComponents:)
func CGContextSetFillPattern(c CGContextRef, pattern CGPatternRef, components *float64) {
	if callErr := TryCGContextSetFillPattern(c, pattern, components); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetFlatness func(c CGContextRef, flatness float64)
var _cGContextSetFlatnessErr error

// TryCGContextSetFlatness is like [CGContextSetFlatness] but returns an error
// instead of panicking if CGContextSetFlatness is unavailable at run time.
func TryCGContextSetFlatness(c CGContextRef, flatness float64) error {
	if _cGContextSetFlatness == nil {
		return symbolCallError("CGContextSetFlatness", "10.0", _cGContextSetFlatnessErr)
	}
	_cGContextSetFlatness(c, flatness)
	return nil
}

// CGContextSetFlatness sets the accuracy of curved paths in a graphics context.
//
// It panics if CGContextSetFlatness is unavailable at run time;
// use [TryCGContextSetFlatness] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setFlatness(_:)
func CGContextSetFlatness(c CGContextRef, flatness float64) {
	if callErr := TryCGContextSetFlatness(c, flatness); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetFont func(c CGContextRef, font CGFontRef)
var _cGContextSetFontErr error

// TryCGContextSetFont is like [CGContextSetFont] but returns an error
// instead of panicking if CGContextSetFont is unavailable at run time.
func TryCGContextSetFont(c CGContextRef, font CGFontRef) error {
	if _cGContextSetFont == nil {
		return symbolCallError("CGContextSetFont", "10.0", _cGContextSetFontErr)
	}
	_cGContextSetFont(c, font)
	return nil
}

// CGContextSetFont sets the platform font in a graphics context.
//
// It panics if CGContextSetFont is unavailable at run time;
// use [TryCGContextSetFont] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setFont(_:)
func CGContextSetFont(c CGContextRef, font CGFontRef) {
	if callErr := TryCGContextSetFont(c, font); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetFontSize func(c CGContextRef, size float64)
var _cGContextSetFontSizeErr error

// TryCGContextSetFontSize is like [CGContextSetFontSize] but returns an error
// instead of panicking if CGContextSetFontSize is unavailable at run time.
func TryCGContextSetFontSize(c CGContextRef, size float64) error {
	if _cGContextSetFontSize == nil {
		return symbolCallError("CGContextSetFontSize", "10.0", _cGContextSetFontSizeErr)
	}
	_cGContextSetFontSize(c, size)
	return nil
}

// CGContextSetFontSize sets the current font size.
//
// It panics if CGContextSetFontSize is unavailable at run time;
// use [TryCGContextSetFontSize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setFontSize(_:)
func CGContextSetFontSize(c CGContextRef, size float64) {
	if callErr := TryCGContextSetFontSize(c, size); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetGrayFillColor func(c CGContextRef, gray float64, alpha float64)
var _cGContextSetGrayFillColorErr error

// TryCGContextSetGrayFillColor is like [CGContextSetGrayFillColor] but returns an error
// instead of panicking if CGContextSetGrayFillColor is unavailable at run time.
func TryCGContextSetGrayFillColor(c CGContextRef, gray float64, alpha float64) error {
	if _cGContextSetGrayFillColor == nil {
		return symbolCallError("CGContextSetGrayFillColor", "10.0", _cGContextSetGrayFillColorErr)
	}
	_cGContextSetGrayFillColor(c, gray, alpha)
	return nil
}

// CGContextSetGrayFillColor sets the current fill color to a value in the DeviceGray color space.
//
// It panics if CGContextSetGrayFillColor is unavailable at run time;
// use [TryCGContextSetGrayFillColor] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setFillColor(gray:alpha:)
func CGContextSetGrayFillColor(c CGContextRef, gray float64, alpha float64) {
	if callErr := TryCGContextSetGrayFillColor(c, gray, alpha); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetGrayStrokeColor func(c CGContextRef, gray float64, alpha float64)
var _cGContextSetGrayStrokeColorErr error

// TryCGContextSetGrayStrokeColor is like [CGContextSetGrayStrokeColor] but returns an error
// instead of panicking if CGContextSetGrayStrokeColor is unavailable at run time.
func TryCGContextSetGrayStrokeColor(c CGContextRef, gray float64, alpha float64) error {
	if _cGContextSetGrayStrokeColor == nil {
		return symbolCallError("CGContextSetGrayStrokeColor", "10.0", _cGContextSetGrayStrokeColorErr)
	}
	_cGContextSetGrayStrokeColor(c, gray, alpha)
	return nil
}

// CGContextSetGrayStrokeColor sets the current stroke color to a value in the DeviceGray color space.
//
// It panics if CGContextSetGrayStrokeColor is unavailable at run time;
// use [TryCGContextSetGrayStrokeColor] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setStrokeColor(gray:alpha:)
func CGContextSetGrayStrokeColor(c CGContextRef, gray float64, alpha float64) {
	if callErr := TryCGContextSetGrayStrokeColor(c, gray, alpha); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetInterpolationQuality func(c CGContextRef, quality CGInterpolationQuality)
var _cGContextSetInterpolationQualityErr error

// TryCGContextSetInterpolationQuality is like [CGContextSetInterpolationQuality] but returns an error
// instead of panicking if CGContextSetInterpolationQuality is unavailable at run time.
func TryCGContextSetInterpolationQuality(c CGContextRef, quality CGInterpolationQuality) error {
	if _cGContextSetInterpolationQuality == nil {
		return symbolCallError("CGContextSetInterpolationQuality", "10.0", _cGContextSetInterpolationQualityErr)
	}
	_cGContextSetInterpolationQuality(c, quality)
	return nil
}

// CGContextSetInterpolationQuality sets the level of interpolation quality for a graphics context.
//
// It panics if CGContextSetInterpolationQuality is unavailable at run time;
// use [TryCGContextSetInterpolationQuality] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextSetInterpolationQuality
func CGContextSetInterpolationQuality(c CGContextRef, quality CGInterpolationQuality) {
	if callErr := TryCGContextSetInterpolationQuality(c, quality); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetLineCap func(c CGContextRef, cap_ CGLineCap)
var _cGContextSetLineCapErr error

// TryCGContextSetLineCap is like [CGContextSetLineCap] but returns an error
// instead of panicking if CGContextSetLineCap is unavailable at run time.
func TryCGContextSetLineCap(c CGContextRef, cap_ CGLineCap) error {
	if _cGContextSetLineCap == nil {
		return symbolCallError("CGContextSetLineCap", "10.0", _cGContextSetLineCapErr)
	}
	_cGContextSetLineCap(c, cap_)
	return nil
}

// CGContextSetLineCap sets the style for the endpoints of lines drawn in a graphics context.
//
// It panics if CGContextSetLineCap is unavailable at run time;
// use [TryCGContextSetLineCap] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setLineCap(_:)
func CGContextSetLineCap(c CGContextRef, cap_ CGLineCap) {
	if callErr := TryCGContextSetLineCap(c, cap_); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetLineDash func(c CGContextRef, phase float64, lengths *float64, count uintptr)
var _cGContextSetLineDashErr error

// TryCGContextSetLineDash is like [CGContextSetLineDash] but returns an error
// instead of panicking if CGContextSetLineDash is unavailable at run time.
func TryCGContextSetLineDash(c CGContextRef, phase float64, lengths *float64, count uintptr) error {
	if _cGContextSetLineDash == nil {
		return symbolCallError("CGContextSetLineDash", "10.0", _cGContextSetLineDashErr)
	}
	_cGContextSetLineDash(c, phase, lengths, count)
	return nil
}

// CGContextSetLineDash sets the pattern for dashed lines in a graphics context.
//
// It panics if CGContextSetLineDash is unavailable at run time;
// use [TryCGContextSetLineDash] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextSetLineDash
func CGContextSetLineDash(c CGContextRef, phase float64, lengths *float64, count uintptr) {
	if callErr := TryCGContextSetLineDash(c, phase, lengths, count); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetLineJoin func(c CGContextRef, join CGLineJoin)
var _cGContextSetLineJoinErr error

// TryCGContextSetLineJoin is like [CGContextSetLineJoin] but returns an error
// instead of panicking if CGContextSetLineJoin is unavailable at run time.
func TryCGContextSetLineJoin(c CGContextRef, join CGLineJoin) error {
	if _cGContextSetLineJoin == nil {
		return symbolCallError("CGContextSetLineJoin", "10.0", _cGContextSetLineJoinErr)
	}
	_cGContextSetLineJoin(c, join)
	return nil
}

// CGContextSetLineJoin sets the style for the joins of connected lines in a graphics context.
//
// It panics if CGContextSetLineJoin is unavailable at run time;
// use [TryCGContextSetLineJoin] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setLineJoin(_:)
func CGContextSetLineJoin(c CGContextRef, join CGLineJoin) {
	if callErr := TryCGContextSetLineJoin(c, join); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetLineWidth func(c CGContextRef, width float64)
var _cGContextSetLineWidthErr error

// TryCGContextSetLineWidth is like [CGContextSetLineWidth] but returns an error
// instead of panicking if CGContextSetLineWidth is unavailable at run time.
func TryCGContextSetLineWidth(c CGContextRef, width float64) error {
	if _cGContextSetLineWidth == nil {
		return symbolCallError("CGContextSetLineWidth", "10.0", _cGContextSetLineWidthErr)
	}
	_cGContextSetLineWidth(c, width)
	return nil
}

// CGContextSetLineWidth sets the line width for a graphics context.
//
// It panics if CGContextSetLineWidth is unavailable at run time;
// use [TryCGContextSetLineWidth] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setLineWidth(_:)
func CGContextSetLineWidth(c CGContextRef, width float64) {
	if callErr := TryCGContextSetLineWidth(c, width); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetMiterLimit func(c CGContextRef, limit float64)
var _cGContextSetMiterLimitErr error

// TryCGContextSetMiterLimit is like [CGContextSetMiterLimit] but returns an error
// instead of panicking if CGContextSetMiterLimit is unavailable at run time.
func TryCGContextSetMiterLimit(c CGContextRef, limit float64) error {
	if _cGContextSetMiterLimit == nil {
		return symbolCallError("CGContextSetMiterLimit", "10.0", _cGContextSetMiterLimitErr)
	}
	_cGContextSetMiterLimit(c, limit)
	return nil
}

// CGContextSetMiterLimit sets the miter limit for the joins of connected lines in a graphics context.
//
// It panics if CGContextSetMiterLimit is unavailable at run time;
// use [TryCGContextSetMiterLimit] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setMiterLimit(_:)
func CGContextSetMiterLimit(c CGContextRef, limit float64) {
	if callErr := TryCGContextSetMiterLimit(c, limit); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetPatternPhase func(c CGContextRef, phase corefoundation.CGSize)
var _cGContextSetPatternPhaseErr error

// TryCGContextSetPatternPhase is like [CGContextSetPatternPhase] but returns an error
// instead of panicking if CGContextSetPatternPhase is unavailable at run time.
func TryCGContextSetPatternPhase(c CGContextRef, phase corefoundation.CGSize) error {
	if _cGContextSetPatternPhase == nil {
		return symbolCallError("CGContextSetPatternPhase", "10.0", _cGContextSetPatternPhaseErr)
	}
	_cGContextSetPatternPhase(c, phase)
	return nil
}

// CGContextSetPatternPhase sets the pattern phase of a context.
//
// It panics if CGContextSetPatternPhase is unavailable at run time;
// use [TryCGContextSetPatternPhase] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setPatternPhase(_:)
func CGContextSetPatternPhase(c CGContextRef, phase corefoundation.CGSize) {
	if callErr := TryCGContextSetPatternPhase(c, phase); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetRGBFillColor func(c CGContextRef, red float64, green float64, blue float64, alpha float64)
var _cGContextSetRGBFillColorErr error

// TryCGContextSetRGBFillColor is like [CGContextSetRGBFillColor] but returns an error
// instead of panicking if CGContextSetRGBFillColor is unavailable at run time.
func TryCGContextSetRGBFillColor(c CGContextRef, red float64, green float64, blue float64, alpha float64) error {
	if _cGContextSetRGBFillColor == nil {
		return symbolCallError("CGContextSetRGBFillColor", "10.0", _cGContextSetRGBFillColorErr)
	}
	_cGContextSetRGBFillColor(c, red, green, blue, alpha)
	return nil
}

// CGContextSetRGBFillColor sets the current fill color to a value in the DeviceRGB color space.
//
// It panics if CGContextSetRGBFillColor is unavailable at run time;
// use [TryCGContextSetRGBFillColor] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setFillColor(red:green:blue:alpha:)
func CGContextSetRGBFillColor(c CGContextRef, red float64, green float64, blue float64, alpha float64) {
	if callErr := TryCGContextSetRGBFillColor(c, red, green, blue, alpha); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetRGBStrokeColor func(c CGContextRef, red float64, green float64, blue float64, alpha float64)
var _cGContextSetRGBStrokeColorErr error

// TryCGContextSetRGBStrokeColor is like [CGContextSetRGBStrokeColor] but returns an error
// instead of panicking if CGContextSetRGBStrokeColor is unavailable at run time.
func TryCGContextSetRGBStrokeColor(c CGContextRef, red float64, green float64, blue float64, alpha float64) error {
	if _cGContextSetRGBStrokeColor == nil {
		return symbolCallError("CGContextSetRGBStrokeColor", "10.0", _cGContextSetRGBStrokeColorErr)
	}
	_cGContextSetRGBStrokeColor(c, red, green, blue, alpha)
	return nil
}

// CGContextSetRGBStrokeColor sets the current stroke color to a value in the DeviceRGB color space.
//
// It panics if CGContextSetRGBStrokeColor is unavailable at run time;
// use [TryCGContextSetRGBStrokeColor] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setStrokeColor(red:green:blue:alpha:)
func CGContextSetRGBStrokeColor(c CGContextRef, red float64, green float64, blue float64, alpha float64) {
	if callErr := TryCGContextSetRGBStrokeColor(c, red, green, blue, alpha); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetRenderingIntent func(c CGContextRef, intent CGColorRenderingIntent)
var _cGContextSetRenderingIntentErr error

// TryCGContextSetRenderingIntent is like [CGContextSetRenderingIntent] but returns an error
// instead of panicking if CGContextSetRenderingIntent is unavailable at run time.
func TryCGContextSetRenderingIntent(c CGContextRef, intent CGColorRenderingIntent) error {
	if _cGContextSetRenderingIntent == nil {
		return symbolCallError("CGContextSetRenderingIntent", "10.0", _cGContextSetRenderingIntentErr)
	}
	_cGContextSetRenderingIntent(c, intent)
	return nil
}

// CGContextSetRenderingIntent sets the rendering intent in the current graphics state.
//
// It panics if CGContextSetRenderingIntent is unavailable at run time;
// use [TryCGContextSetRenderingIntent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setRenderingIntent(_:)
func CGContextSetRenderingIntent(c CGContextRef, intent CGColorRenderingIntent) {
	if callErr := TryCGContextSetRenderingIntent(c, intent); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetShadow func(c CGContextRef, offset corefoundation.CGSize, blur float64)
var _cGContextSetShadowErr error

// TryCGContextSetShadow is like [CGContextSetShadow] but returns an error
// instead of panicking if CGContextSetShadow is unavailable at run time.
func TryCGContextSetShadow(c CGContextRef, offset corefoundation.CGSize, blur float64) error {
	if _cGContextSetShadow == nil {
		return symbolCallError("CGContextSetShadow", "10.3", _cGContextSetShadowErr)
	}
	_cGContextSetShadow(c, offset, blur)
	return nil
}

// CGContextSetShadow enables shadowing in a graphics context.
//
// It panics if CGContextSetShadow is unavailable at run time;
// use [TryCGContextSetShadow] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setShadow(offset:blur:)
func CGContextSetShadow(c CGContextRef, offset corefoundation.CGSize, blur float64) {
	if callErr := TryCGContextSetShadow(c, offset, blur); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetShadowWithColor func(c CGContextRef, offset corefoundation.CGSize, blur float64, color CGColorRef)
var _cGContextSetShadowWithColorErr error

// TryCGContextSetShadowWithColor is like [CGContextSetShadowWithColor] but returns an error
// instead of panicking if CGContextSetShadowWithColor is unavailable at run time.
func TryCGContextSetShadowWithColor(c CGContextRef, offset corefoundation.CGSize, blur float64, color CGColorRef) error {
	if _cGContextSetShadowWithColor == nil {
		return symbolCallError("CGContextSetShadowWithColor", "10.3", _cGContextSetShadowWithColorErr)
	}
	_cGContextSetShadowWithColor(c, offset, blur, color)
	return nil
}

// CGContextSetShadowWithColor enables shadowing with color a graphics context.
//
// It panics if CGContextSetShadowWithColor is unavailable at run time;
// use [TryCGContextSetShadowWithColor] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setShadow(offset:blur:color:)
func CGContextSetShadowWithColor(c CGContextRef, offset corefoundation.CGSize, blur float64, color CGColorRef) {
	if callErr := TryCGContextSetShadowWithColor(c, offset, blur, color); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetShouldAntialias func(c CGContextRef, shouldAntialias bool)
var _cGContextSetShouldAntialiasErr error

// TryCGContextSetShouldAntialias is like [CGContextSetShouldAntialias] but returns an error
// instead of panicking if CGContextSetShouldAntialias is unavailable at run time.
func TryCGContextSetShouldAntialias(c CGContextRef, shouldAntialias bool) error {
	if _cGContextSetShouldAntialias == nil {
		return symbolCallError("CGContextSetShouldAntialias", "10.0", _cGContextSetShouldAntialiasErr)
	}
	_cGContextSetShouldAntialias(c, shouldAntialias)
	return nil
}

// CGContextSetShouldAntialias sets antialiasing on or off for a graphics context.
//
// It panics if CGContextSetShouldAntialias is unavailable at run time;
// use [TryCGContextSetShouldAntialias] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setShouldAntialias(_:)
func CGContextSetShouldAntialias(c CGContextRef, shouldAntialias bool) {
	if callErr := TryCGContextSetShouldAntialias(c, shouldAntialias); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetShouldSmoothFonts func(c CGContextRef, shouldSmoothFonts bool)
var _cGContextSetShouldSmoothFontsErr error

// TryCGContextSetShouldSmoothFonts is like [CGContextSetShouldSmoothFonts] but returns an error
// instead of panicking if CGContextSetShouldSmoothFonts is unavailable at run time.
func TryCGContextSetShouldSmoothFonts(c CGContextRef, shouldSmoothFonts bool) error {
	if _cGContextSetShouldSmoothFonts == nil {
		return symbolCallError("CGContextSetShouldSmoothFonts", "10.2", _cGContextSetShouldSmoothFontsErr)
	}
	_cGContextSetShouldSmoothFonts(c, shouldSmoothFonts)
	return nil
}

// CGContextSetShouldSmoothFonts enables or disables font smoothing in a graphics context.
//
// It panics if CGContextSetShouldSmoothFonts is unavailable at run time;
// use [TryCGContextSetShouldSmoothFonts] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setShouldSmoothFonts(_:)
func CGContextSetShouldSmoothFonts(c CGContextRef, shouldSmoothFonts bool) {
	if callErr := TryCGContextSetShouldSmoothFonts(c, shouldSmoothFonts); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetShouldSubpixelPositionFonts func(c CGContextRef, shouldSubpixelPositionFonts bool)
var _cGContextSetShouldSubpixelPositionFontsErr error

// TryCGContextSetShouldSubpixelPositionFonts is like [CGContextSetShouldSubpixelPositionFonts] but returns an error
// instead of panicking if CGContextSetShouldSubpixelPositionFonts is unavailable at run time.
func TryCGContextSetShouldSubpixelPositionFonts(c CGContextRef, shouldSubpixelPositionFonts bool) error {
	if _cGContextSetShouldSubpixelPositionFonts == nil {
		return symbolCallError("CGContextSetShouldSubpixelPositionFonts", "10.5", _cGContextSetShouldSubpixelPositionFontsErr)
	}
	_cGContextSetShouldSubpixelPositionFonts(c, shouldSubpixelPositionFonts)
	return nil
}

// CGContextSetShouldSubpixelPositionFonts enables or disables subpixel positioning in a graphics context.
//
// It panics if CGContextSetShouldSubpixelPositionFonts is unavailable at run time;
// use [TryCGContextSetShouldSubpixelPositionFonts] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setShouldSubpixelPositionFonts(_:)
func CGContextSetShouldSubpixelPositionFonts(c CGContextRef, shouldSubpixelPositionFonts bool) {
	if callErr := TryCGContextSetShouldSubpixelPositionFonts(c, shouldSubpixelPositionFonts); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetShouldSubpixelQuantizeFonts func(c CGContextRef, shouldSubpixelQuantizeFonts bool)
var _cGContextSetShouldSubpixelQuantizeFontsErr error

// TryCGContextSetShouldSubpixelQuantizeFonts is like [CGContextSetShouldSubpixelQuantizeFonts] but returns an error
// instead of panicking if CGContextSetShouldSubpixelQuantizeFonts is unavailable at run time.
func TryCGContextSetShouldSubpixelQuantizeFonts(c CGContextRef, shouldSubpixelQuantizeFonts bool) error {
	if _cGContextSetShouldSubpixelQuantizeFonts == nil {
		return symbolCallError("CGContextSetShouldSubpixelQuantizeFonts", "10.5", _cGContextSetShouldSubpixelQuantizeFontsErr)
	}
	_cGContextSetShouldSubpixelQuantizeFonts(c, shouldSubpixelQuantizeFonts)
	return nil
}

// CGContextSetShouldSubpixelQuantizeFonts enables or disables subpixel quantization in a graphics context.
//
// It panics if CGContextSetShouldSubpixelQuantizeFonts is unavailable at run time;
// use [TryCGContextSetShouldSubpixelQuantizeFonts] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setShouldSubpixelQuantizeFonts(_:)
func CGContextSetShouldSubpixelQuantizeFonts(c CGContextRef, shouldSubpixelQuantizeFonts bool) {
	if callErr := TryCGContextSetShouldSubpixelQuantizeFonts(c, shouldSubpixelQuantizeFonts); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetStrokeColor func(c CGContextRef, components *float64)
var _cGContextSetStrokeColorErr error

// TryCGContextSetStrokeColor is like [CGContextSetStrokeColor] but returns an error
// instead of panicking if CGContextSetStrokeColor is unavailable at run time.
func TryCGContextSetStrokeColor(c CGContextRef, components *float64) error {
	if _cGContextSetStrokeColor == nil {
		return symbolCallError("CGContextSetStrokeColor", "10.0", _cGContextSetStrokeColorErr)
	}
	_cGContextSetStrokeColor(c, components)
	return nil
}

// CGContextSetStrokeColor sets the current stroke color.
//
// It panics if CGContextSetStrokeColor is unavailable at run time;
// use [TryCGContextSetStrokeColor] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setStrokeColor(_:)-4pd8p
func CGContextSetStrokeColor(c CGContextRef, components *float64) {
	if callErr := TryCGContextSetStrokeColor(c, components); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetStrokeColorSpace func(c CGContextRef, space CGColorSpaceRef)
var _cGContextSetStrokeColorSpaceErr error

// TryCGContextSetStrokeColorSpace is like [CGContextSetStrokeColorSpace] but returns an error
// instead of panicking if CGContextSetStrokeColorSpace is unavailable at run time.
func TryCGContextSetStrokeColorSpace(c CGContextRef, space CGColorSpaceRef) error {
	if _cGContextSetStrokeColorSpace == nil {
		return symbolCallError("CGContextSetStrokeColorSpace", "10.0", _cGContextSetStrokeColorSpaceErr)
	}
	_cGContextSetStrokeColorSpace(c, space)
	return nil
}

// CGContextSetStrokeColorSpace sets the stroke color space in a graphics context.
//
// It panics if CGContextSetStrokeColorSpace is unavailable at run time;
// use [TryCGContextSetStrokeColorSpace] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setStrokeColorSpace(_:)
func CGContextSetStrokeColorSpace(c CGContextRef, space CGColorSpaceRef) {
	if callErr := TryCGContextSetStrokeColorSpace(c, space); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetStrokeColorWithColor func(c CGContextRef, color CGColorRef)
var _cGContextSetStrokeColorWithColorErr error

// TryCGContextSetStrokeColorWithColor is like [CGContextSetStrokeColorWithColor] but returns an error
// instead of panicking if CGContextSetStrokeColorWithColor is unavailable at run time.
func TryCGContextSetStrokeColorWithColor(c CGContextRef, color CGColorRef) error {
	if _cGContextSetStrokeColorWithColor == nil {
		return symbolCallError("CGContextSetStrokeColorWithColor", "10.3", _cGContextSetStrokeColorWithColorErr)
	}
	_cGContextSetStrokeColorWithColor(c, color)
	return nil
}

// CGContextSetStrokeColorWithColor sets the current stroke color in a context, using a CGColor.
//
// It panics if CGContextSetStrokeColorWithColor is unavailable at run time;
// use [TryCGContextSetStrokeColorWithColor] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setStrokeColor(_:)-1sskg
func CGContextSetStrokeColorWithColor(c CGContextRef, color CGColorRef) {
	if callErr := TryCGContextSetStrokeColorWithColor(c, color); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetStrokePattern func(c CGContextRef, pattern CGPatternRef, components *float64)
var _cGContextSetStrokePatternErr error

// TryCGContextSetStrokePattern is like [CGContextSetStrokePattern] but returns an error
// instead of panicking if CGContextSetStrokePattern is unavailable at run time.
func TryCGContextSetStrokePattern(c CGContextRef, pattern CGPatternRef, components *float64) error {
	if _cGContextSetStrokePattern == nil {
		return symbolCallError("CGContextSetStrokePattern", "10.0", _cGContextSetStrokePatternErr)
	}
	_cGContextSetStrokePattern(c, pattern, components)
	return nil
}

// CGContextSetStrokePattern sets the stroke pattern in the specified graphics context.
//
// It panics if CGContextSetStrokePattern is unavailable at run time;
// use [TryCGContextSetStrokePattern] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setStrokePattern(_:colorComponents:)
func CGContextSetStrokePattern(c CGContextRef, pattern CGPatternRef, components *float64) {
	if callErr := TryCGContextSetStrokePattern(c, pattern, components); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetTextDrawingMode func(c CGContextRef, mode CGTextDrawingMode)
var _cGContextSetTextDrawingModeErr error

// TryCGContextSetTextDrawingMode is like [CGContextSetTextDrawingMode] but returns an error
// instead of panicking if CGContextSetTextDrawingMode is unavailable at run time.
func TryCGContextSetTextDrawingMode(c CGContextRef, mode CGTextDrawingMode) error {
	if _cGContextSetTextDrawingMode == nil {
		return symbolCallError("CGContextSetTextDrawingMode", "10.0", _cGContextSetTextDrawingModeErr)
	}
	_cGContextSetTextDrawingMode(c, mode)
	return nil
}

// CGContextSetTextDrawingMode sets the current text drawing mode.
//
// It panics if CGContextSetTextDrawingMode is unavailable at run time;
// use [TryCGContextSetTextDrawingMode] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/setTextDrawingMode(_:)
func CGContextSetTextDrawingMode(c CGContextRef, mode CGTextDrawingMode) {
	if callErr := TryCGContextSetTextDrawingMode(c, mode); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetTextMatrix func(c CGContextRef, t corefoundation.CGAffineTransform)
var _cGContextSetTextMatrixErr error

// TryCGContextSetTextMatrix is like [CGContextSetTextMatrix] but returns an error
// instead of panicking if CGContextSetTextMatrix is unavailable at run time.
func TryCGContextSetTextMatrix(c CGContextRef, t corefoundation.CGAffineTransform) error {
	if _cGContextSetTextMatrix == nil {
		return symbolCallError("CGContextSetTextMatrix", "10.0", _cGContextSetTextMatrixErr)
	}
	_cGContextSetTextMatrix(c, t)
	return nil
}

// CGContextSetTextMatrix sets the current text matrix.
//
// It panics if CGContextSetTextMatrix is unavailable at run time;
// use [TryCGContextSetTextMatrix] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextSetTextMatrix
func CGContextSetTextMatrix(c CGContextRef, t corefoundation.CGAffineTransform) {
	if callErr := TryCGContextSetTextMatrix(c, t); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSetTextPosition func(c CGContextRef, x float64, y float64)
var _cGContextSetTextPositionErr error

// TryCGContextSetTextPosition is like [CGContextSetTextPosition] but returns an error
// instead of panicking if CGContextSetTextPosition is unavailable at run time.
func TryCGContextSetTextPosition(c CGContextRef, x float64, y float64) error {
	if _cGContextSetTextPosition == nil {
		return symbolCallError("CGContextSetTextPosition", "10.0", _cGContextSetTextPositionErr)
	}
	_cGContextSetTextPosition(c, x, y)
	return nil
}

// CGContextSetTextPosition sets the location at which text is drawn.
//
// It panics if CGContextSetTextPosition is unavailable at run time;
// use [TryCGContextSetTextPosition] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextSetTextPosition
func CGContextSetTextPosition(c CGContextRef, x float64, y float64) {
	if callErr := TryCGContextSetTextPosition(c, x, y); callErr != nil {
		panic(callErr)
	}
}

var _cGContextShowGlyphsAtPositions func(c CGContextRef, glyphs *CGGlyph, Lpositions *corefoundation.CGPoint, count uintptr)
var _cGContextShowGlyphsAtPositionsErr error

// TryCGContextShowGlyphsAtPositions is like [CGContextShowGlyphsAtPositions] but returns an error
// instead of panicking if CGContextShowGlyphsAtPositions is unavailable at run time.
func TryCGContextShowGlyphsAtPositions(c CGContextRef, glyphs *CGGlyph, Lpositions *corefoundation.CGPoint, count uintptr) error {
	if _cGContextShowGlyphsAtPositions == nil {
		return symbolCallError("CGContextShowGlyphsAtPositions", "10.5", _cGContextShowGlyphsAtPositionsErr)
	}
	_cGContextShowGlyphsAtPositions(c, glyphs, Lpositions, count)
	return nil
}

// CGContextShowGlyphsAtPositions draws glyphs at the provided position.
//
// It panics if CGContextShowGlyphsAtPositions is unavailable at run time;
// use [TryCGContextShowGlyphsAtPositions] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextShowGlyphsAtPositions
func CGContextShowGlyphsAtPositions(c CGContextRef, glyphs *CGGlyph, Lpositions *corefoundation.CGPoint, count uintptr) {
	if callErr := TryCGContextShowGlyphsAtPositions(c, glyphs, Lpositions, count); callErr != nil {
		panic(callErr)
	}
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

var _cGContextStrokeLineSegments func(c CGContextRef, points *corefoundation.CGPoint, count uintptr)
var _cGContextStrokeLineSegmentsErr error

// TryCGContextStrokeLineSegments is like [CGContextStrokeLineSegments] but returns an error
// instead of panicking if CGContextStrokeLineSegments is unavailable at run time.
func TryCGContextStrokeLineSegments(c CGContextRef, points *corefoundation.CGPoint, count uintptr) error {
	if _cGContextStrokeLineSegments == nil {
		return symbolCallError("CGContextStrokeLineSegments", "10.4", _cGContextStrokeLineSegmentsErr)
	}
	_cGContextStrokeLineSegments(c, points, count)
	return nil
}

// CGContextStrokeLineSegments strokes a sequence of line segments.
//
// It panics if CGContextStrokeLineSegments is unavailable at run time;
// use [TryCGContextStrokeLineSegments] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContextStrokeLineSegments
func CGContextStrokeLineSegments(c CGContextRef, points *corefoundation.CGPoint, count uintptr) {
	if callErr := TryCGContextStrokeLineSegments(c, points, count); callErr != nil {
		panic(callErr)
	}
}

var _cGContextStrokePath func(c CGContextRef)
var _cGContextStrokePathErr error

// TryCGContextStrokePath is like [CGContextStrokePath] but returns an error
// instead of panicking if CGContextStrokePath is unavailable at run time.
func TryCGContextStrokePath(c CGContextRef) error {
	if _cGContextStrokePath == nil {
		return symbolCallError("CGContextStrokePath", "10.0", _cGContextStrokePathErr)
	}
	_cGContextStrokePath(c)
	return nil
}

// CGContextStrokePath paints a line along the current path.
//
// It panics if CGContextStrokePath is unavailable at run time;
// use [TryCGContextStrokePath] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/strokePath()
func CGContextStrokePath(c CGContextRef) {
	if callErr := TryCGContextStrokePath(c); callErr != nil {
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

var _cGContextSynchronize func(c CGContextRef)
var _cGContextSynchronizeErr error

// TryCGContextSynchronize is like [CGContextSynchronize] but returns an error
// instead of panicking if CGContextSynchronize is unavailable at run time.
func TryCGContextSynchronize(c CGContextRef) error {
	if _cGContextSynchronize == nil {
		return symbolCallError("CGContextSynchronize", "10.0", _cGContextSynchronizeErr)
	}
	_cGContextSynchronize(c)
	return nil
}

// CGContextSynchronize marks a window context for update.
//
// It panics if CGContextSynchronize is unavailable at run time;
// use [TryCGContextSynchronize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/synchronize()
func CGContextSynchronize(c CGContextRef) {
	if callErr := TryCGContextSynchronize(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextSynchronizeAttributes func(c CGContextRef)
var _cGContextSynchronizeAttributesErr error

// TryCGContextSynchronizeAttributes is like [CGContextSynchronizeAttributes] but returns an error
// instead of panicking if CGContextSynchronizeAttributes is unavailable at run time.
func TryCGContextSynchronizeAttributes(c CGContextRef) error {
	if _cGContextSynchronizeAttributes == nil {
		return symbolCallError("CGContextSynchronizeAttributes", "26.0", _cGContextSynchronizeAttributesErr)
	}
	_cGContextSynchronizeAttributes(c)
	return nil
}

// CGContextSynchronizeAttributes.
//
// It panics if CGContextSynchronizeAttributes is unavailable at run time;
// use [TryCGContextSynchronizeAttributes] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/synchronizeAttributes()
func CGContextSynchronizeAttributes(c CGContextRef) {
	if callErr := TryCGContextSynchronizeAttributes(c); callErr != nil {
		panic(callErr)
	}
}

var _cGContextTranslateCTM func(c CGContextRef, tx float64, ty float64)
var _cGContextTranslateCTMErr error

// TryCGContextTranslateCTM is like [CGContextTranslateCTM] but returns an error
// instead of panicking if CGContextTranslateCTM is unavailable at run time.
func TryCGContextTranslateCTM(c CGContextRef, tx float64, ty float64) error {
	if _cGContextTranslateCTM == nil {
		return symbolCallError("CGContextTranslateCTM", "10.0", _cGContextTranslateCTMErr)
	}
	_cGContextTranslateCTM(c, tx, ty)
	return nil
}

// CGContextTranslateCTM changes the origin of the user coordinate system in a context.
//
// It panics if CGContextTranslateCTM is unavailable at run time;
// use [TryCGContextTranslateCTM] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/translateBy(x:y:)
func CGContextTranslateCTM(c CGContextRef, tx float64, ty float64) {
	if callErr := TryCGContextTranslateCTM(c, tx, ty); callErr != nil {
		panic(callErr)
	}
}

var _cGConvertColorDataWithFormat func(width uintptr, height uintptr, dst_data unsafe.Pointer, dst_format CGColorDataFormat, src_data unsafe.Pointer, src_format CGColorDataFormat, options corefoundation.CFDictionaryRef) bool
var _cGConvertColorDataWithFormatErr error

// TryCGConvertColorDataWithFormat is like [CGConvertColorDataWithFormat] but returns an error
// instead of panicking if CGConvertColorDataWithFormat is unavailable at run time.
func TryCGConvertColorDataWithFormat(width uintptr, height uintptr, dst_data unsafe.Pointer, dst_format CGColorDataFormat, src_data unsafe.Pointer, src_format CGColorDataFormat, options corefoundation.CFDictionaryRef) (bool, error) {
	if _cGConvertColorDataWithFormat == nil {
		return false, symbolCallError("CGConvertColorDataWithFormat", "", _cGConvertColorDataWithFormatErr)
	}
	return _cGConvertColorDataWithFormat(width, height, dst_data, dst_format, src_data, src_format, options), nil
}

// CGConvertColorDataWithFormat.
//
// It panics if CGConvertColorDataWithFormat is unavailable at run time;
// use [TryCGConvertColorDataWithFormat] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGConvertColorDataWithFormat(_:_:_:_:_:_:_:)
func CGConvertColorDataWithFormat(width uintptr, height uintptr, dst_data unsafe.Pointer, dst_format CGColorDataFormat, src_data unsafe.Pointer, src_format CGColorDataFormat, options corefoundation.CFDictionaryRef) bool {
	result, callErr := TryCGConvertColorDataWithFormat(width, height, dst_data, dst_format, src_data, src_format, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataConsumerCreate func(info unsafe.Pointer, cbks *CGDataConsumerCallbacks) CGDataConsumerRef
var _cGDataConsumerCreateErr error

// TryCGDataConsumerCreate is like [CGDataConsumerCreate] but returns an error
// instead of panicking if CGDataConsumerCreate is unavailable at run time.
func TryCGDataConsumerCreate(info unsafe.Pointer, cbks *CGDataConsumerCallbacks) (CGDataConsumerRef, error) {
	if _cGDataConsumerCreate == nil {
		return *new(CGDataConsumerRef), symbolCallError("CGDataConsumerCreate", "10.0", _cGDataConsumerCreateErr)
	}
	return _cGDataConsumerCreate(info, cbks), nil
}

// CGDataConsumerCreate creates a data consumer that uses callback functions to write data.
//
// It panics if CGDataConsumerCreate is unavailable at run time;
// use [TryCGDataConsumerCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataConsumer/init(info:cbks:)
func CGDataConsumerCreate(info unsafe.Pointer, cbks *CGDataConsumerCallbacks) CGDataConsumerRef {
	result, callErr := TryCGDataConsumerCreate(info, cbks)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataConsumerCreateWithCFData func(data corefoundation.CFMutableDataRef) CGDataConsumerRef
var _cGDataConsumerCreateWithCFDataErr error

// TryCGDataConsumerCreateWithCFData is like [CGDataConsumerCreateWithCFData] but returns an error
// instead of panicking if CGDataConsumerCreateWithCFData is unavailable at run time.
func TryCGDataConsumerCreateWithCFData(data corefoundation.CFMutableDataRef) (CGDataConsumerRef, error) {
	if _cGDataConsumerCreateWithCFData == nil {
		return *new(CGDataConsumerRef), symbolCallError("CGDataConsumerCreateWithCFData", "10.4", _cGDataConsumerCreateWithCFDataErr)
	}
	return _cGDataConsumerCreateWithCFData(data), nil
}

// CGDataConsumerCreateWithCFData creates a data consumer that writes to a CFData object.
//
// It panics if CGDataConsumerCreateWithCFData is unavailable at run time;
// use [TryCGDataConsumerCreateWithCFData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataConsumer/init(data:)
func CGDataConsumerCreateWithCFData(data corefoundation.CFMutableDataRef) CGDataConsumerRef {
	result, callErr := TryCGDataConsumerCreateWithCFData(data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataConsumerCreateWithURL func(url corefoundation.CFURLRef) CGDataConsumerRef
var _cGDataConsumerCreateWithURLErr error

// TryCGDataConsumerCreateWithURL is like [CGDataConsumerCreateWithURL] but returns an error
// instead of panicking if CGDataConsumerCreateWithURL is unavailable at run time.
func TryCGDataConsumerCreateWithURL(url corefoundation.CFURLRef) (CGDataConsumerRef, error) {
	if _cGDataConsumerCreateWithURL == nil {
		return *new(CGDataConsumerRef), symbolCallError("CGDataConsumerCreateWithURL", "10.0", _cGDataConsumerCreateWithURLErr)
	}
	return _cGDataConsumerCreateWithURL(url), nil
}

// CGDataConsumerCreateWithURL creates a data consumer that writes data to a location specified by a URL.
//
// It panics if CGDataConsumerCreateWithURL is unavailable at run time;
// use [TryCGDataConsumerCreateWithURL] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataConsumer/init(url:)
func CGDataConsumerCreateWithURL(url corefoundation.CFURLRef) CGDataConsumerRef {
	result, callErr := TryCGDataConsumerCreateWithURL(url)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataConsumerGetTypeIDSymbol uintptr
var _cGDataConsumerGetTypeIDErr error

// TryCGDataConsumerGetTypeID is like [CGDataConsumerGetTypeID] but returns an error
// instead of panicking if CGDataConsumerGetTypeID is unavailable at run time.
func TryCGDataConsumerGetTypeID() (uint, error) {
	if _cGDataConsumerGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGDataConsumerGetTypeID", "10.2", _cGDataConsumerGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGDataConsumerGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGDataConsumerGetTypeID returns the Core Foundation type identifier for Core Graphics data consumers.
//
// It panics if CGDataConsumerGetTypeID is unavailable at run time;
// use [TryCGDataConsumerGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataConsumer/typeID
func CGDataConsumerGetTypeID() uint {
	result, callErr := TryCGDataConsumerGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataConsumerRelease func(consumer CGDataConsumerRef)
var _cGDataConsumerReleaseErr error

// TryCGDataConsumerRelease is like [CGDataConsumerRelease] but returns an error
// instead of panicking if CGDataConsumerRelease is unavailable at run time.
func TryCGDataConsumerRelease(consumer CGDataConsumerRef) error {
	if _cGDataConsumerRelease == nil {
		return symbolCallError("CGDataConsumerRelease", "10.0", _cGDataConsumerReleaseErr)
	}
	_cGDataConsumerRelease(consumer)
	return nil
}

// CGDataConsumerRelease decrements the retain count of a data consumer.
//
// It panics if CGDataConsumerRelease is unavailable at run time;
// use [TryCGDataConsumerRelease] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataConsumerRelease
func CGDataConsumerRelease(consumer CGDataConsumerRef) {
	if callErr := TryCGDataConsumerRelease(consumer); callErr != nil {
		panic(callErr)
	}
}

var _cGDataConsumerRetain func(consumer CGDataConsumerRef) CGDataConsumerRef
var _cGDataConsumerRetainErr error

// TryCGDataConsumerRetain is like [CGDataConsumerRetain] but returns an error
// instead of panicking if CGDataConsumerRetain is unavailable at run time.
func TryCGDataConsumerRetain(consumer CGDataConsumerRef) (CGDataConsumerRef, error) {
	if _cGDataConsumerRetain == nil {
		return *new(CGDataConsumerRef), symbolCallError("CGDataConsumerRetain", "10.0", _cGDataConsumerRetainErr)
	}
	return _cGDataConsumerRetain(consumer), nil
}

// CGDataConsumerRetain increments the retain count of a data consumer.
//
// It panics if CGDataConsumerRetain is unavailable at run time;
// use [TryCGDataConsumerRetain] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataConsumerRetain
func CGDataConsumerRetain(consumer CGDataConsumerRef) CGDataConsumerRef {
	result, callErr := TryCGDataConsumerRetain(consumer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataProviderCopyData func(provider CGDataProviderRef) corefoundation.CFDataRef
var _cGDataProviderCopyDataErr error

// TryCGDataProviderCopyData is like [CGDataProviderCopyData] but returns an error
// instead of panicking if CGDataProviderCopyData is unavailable at run time.
func TryCGDataProviderCopyData(provider CGDataProviderRef) (corefoundation.CFDataRef, error) {
	if _cGDataProviderCopyData == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("CGDataProviderCopyData", "10.3", _cGDataProviderCopyDataErr)
	}
	return _cGDataProviderCopyData(provider), nil
}

// CGDataProviderCopyData returns a copy of the provider’s data.
//
// It panics if CGDataProviderCopyData is unavailable at run time;
// use [TryCGDataProviderCopyData] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataProvider/data
func CGDataProviderCopyData(provider CGDataProviderRef) corefoundation.CFDataRef {
	result, callErr := TryCGDataProviderCopyData(provider)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataProviderCreateDirect func(info unsafe.Pointer, size int64, callbacks *CGDataProviderDirectCallbacks) CGDataProviderRef
var _cGDataProviderCreateDirectErr error

// TryCGDataProviderCreateDirect is like [CGDataProviderCreateDirect] but returns an error
// instead of panicking if CGDataProviderCreateDirect is unavailable at run time.
func TryCGDataProviderCreateDirect(info unsafe.Pointer, size int64, callbacks *CGDataProviderDirectCallbacks) (CGDataProviderRef, error) {
	if _cGDataProviderCreateDirect == nil {
		return *new(CGDataProviderRef), symbolCallError("CGDataProviderCreateDirect", "10.5", _cGDataProviderCreateDirectErr)
	}
	return _cGDataProviderCreateDirect(info, size, callbacks), nil
}

// CGDataProviderCreateDirect creates a direct-access data provider.
//
// It panics if CGDataProviderCreateDirect is unavailable at run time;
// use [TryCGDataProviderCreateDirect] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataProvider/init(directInfo:size:callbacks:)
func CGDataProviderCreateDirect(info unsafe.Pointer, size int64, callbacks *CGDataProviderDirectCallbacks) CGDataProviderRef {
	result, callErr := TryCGDataProviderCreateDirect(info, size, callbacks)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataProviderCreateSequential func(info unsafe.Pointer, callbacks *CGDataProviderSequentialCallbacks) CGDataProviderRef
var _cGDataProviderCreateSequentialErr error

// TryCGDataProviderCreateSequential is like [CGDataProviderCreateSequential] but returns an error
// instead of panicking if CGDataProviderCreateSequential is unavailable at run time.
func TryCGDataProviderCreateSequential(info unsafe.Pointer, callbacks *CGDataProviderSequentialCallbacks) (CGDataProviderRef, error) {
	if _cGDataProviderCreateSequential == nil {
		return *new(CGDataProviderRef), symbolCallError("CGDataProviderCreateSequential", "10.5", _cGDataProviderCreateSequentialErr)
	}
	return _cGDataProviderCreateSequential(info, callbacks), nil
}

// CGDataProviderCreateSequential creates a sequential-access data provider.
//
// It panics if CGDataProviderCreateSequential is unavailable at run time;
// use [TryCGDataProviderCreateSequential] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataProvider/init(sequentialInfo:callbacks:)
func CGDataProviderCreateSequential(info unsafe.Pointer, callbacks *CGDataProviderSequentialCallbacks) CGDataProviderRef {
	result, callErr := TryCGDataProviderCreateSequential(info, callbacks)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataProviderCreateWithCFData func(data corefoundation.CFDataRef) CGDataProviderRef
var _cGDataProviderCreateWithCFDataErr error

// TryCGDataProviderCreateWithCFData is like [CGDataProviderCreateWithCFData] but returns an error
// instead of panicking if CGDataProviderCreateWithCFData is unavailable at run time.
func TryCGDataProviderCreateWithCFData(data corefoundation.CFDataRef) (CGDataProviderRef, error) {
	if _cGDataProviderCreateWithCFData == nil {
		return *new(CGDataProviderRef), symbolCallError("CGDataProviderCreateWithCFData", "10.4", _cGDataProviderCreateWithCFDataErr)
	}
	return _cGDataProviderCreateWithCFData(data), nil
}

// CGDataProviderCreateWithCFData creates a data provider that reads from a CFData object.
//
// It panics if CGDataProviderCreateWithCFData is unavailable at run time;
// use [TryCGDataProviderCreateWithCFData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataProvider/init(data:)
func CGDataProviderCreateWithCFData(data corefoundation.CFDataRef) CGDataProviderRef {
	result, callErr := TryCGDataProviderCreateWithCFData(data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataProviderCreateWithData func(info unsafe.Pointer, data unsafe.Pointer, size uintptr, releaseData CGDataProviderReleaseDataCallback) CGDataProviderRef
var _cGDataProviderCreateWithDataErr error

// TryCGDataProviderCreateWithData is like [CGDataProviderCreateWithData] but returns an error
// instead of panicking if CGDataProviderCreateWithData is unavailable at run time.
func TryCGDataProviderCreateWithData(info unsafe.Pointer, data unsafe.Pointer, size uintptr, releaseData CGDataProviderReleaseDataCallback) (CGDataProviderRef, error) {
	if _cGDataProviderCreateWithData == nil {
		return *new(CGDataProviderRef), symbolCallError("CGDataProviderCreateWithData", "10.0", _cGDataProviderCreateWithDataErr)
	}
	return _cGDataProviderCreateWithData(info, data, size, releaseData), nil
}

// CGDataProviderCreateWithData creates a direct-access data provider that uses data your program supplies.
//
// It panics if CGDataProviderCreateWithData is unavailable at run time;
// use [TryCGDataProviderCreateWithData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataProvider/init(dataInfo:data:size:releaseData:)
func CGDataProviderCreateWithData(info unsafe.Pointer, data unsafe.Pointer, size uintptr, releaseData CGDataProviderReleaseDataCallback) CGDataProviderRef {
	result, callErr := TryCGDataProviderCreateWithData(info, data, size, releaseData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataProviderCreateWithFilename func(filename string) CGDataProviderRef
var _cGDataProviderCreateWithFilenameErr error

// TryCGDataProviderCreateWithFilename is like [CGDataProviderCreateWithFilename] but returns an error
// instead of panicking if CGDataProviderCreateWithFilename is unavailable at run time.
func TryCGDataProviderCreateWithFilename(filename string) (CGDataProviderRef, error) {
	if _cGDataProviderCreateWithFilename == nil {
		return *new(CGDataProviderRef), symbolCallError("CGDataProviderCreateWithFilename", "10.0", _cGDataProviderCreateWithFilenameErr)
	}
	return _cGDataProviderCreateWithFilename(filename), nil
}

// CGDataProviderCreateWithFilename creates a direct-access data provider that uses a file to supply data.
//
// It panics if CGDataProviderCreateWithFilename is unavailable at run time;
// use [TryCGDataProviderCreateWithFilename] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataProvider/init(filename:)
func CGDataProviderCreateWithFilename(filename string) CGDataProviderRef {
	result, callErr := TryCGDataProviderCreateWithFilename(filename)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataProviderCreateWithURL func(url corefoundation.CFURLRef) CGDataProviderRef
var _cGDataProviderCreateWithURLErr error

// TryCGDataProviderCreateWithURL is like [CGDataProviderCreateWithURL] but returns an error
// instead of panicking if CGDataProviderCreateWithURL is unavailable at run time.
func TryCGDataProviderCreateWithURL(url corefoundation.CFURLRef) (CGDataProviderRef, error) {
	if _cGDataProviderCreateWithURL == nil {
		return *new(CGDataProviderRef), symbolCallError("CGDataProviderCreateWithURL", "10.0", _cGDataProviderCreateWithURLErr)
	}
	return _cGDataProviderCreateWithURL(url), nil
}

// CGDataProviderCreateWithURL creates a direct-access data provider that uses a URL to supply data.
//
// It panics if CGDataProviderCreateWithURL is unavailable at run time;
// use [TryCGDataProviderCreateWithURL] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataProvider/init(url:)
func CGDataProviderCreateWithURL(url corefoundation.CFURLRef) CGDataProviderRef {
	result, callErr := TryCGDataProviderCreateWithURL(url)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataProviderGetInfo func(provider CGDataProviderRef) unsafe.Pointer
var _cGDataProviderGetInfoErr error

// TryCGDataProviderGetInfo is like [CGDataProviderGetInfo] but returns an error
// instead of panicking if CGDataProviderGetInfo is unavailable at run time.
func TryCGDataProviderGetInfo(provider CGDataProviderRef) (unsafe.Pointer, error) {
	if _cGDataProviderGetInfo == nil {
		return nil, symbolCallError("CGDataProviderGetInfo", "10.13", _cGDataProviderGetInfoErr)
	}
	return _cGDataProviderGetInfo(provider), nil
}

// CGDataProviderGetInfo.
//
// It panics if CGDataProviderGetInfo is unavailable at run time;
// use [TryCGDataProviderGetInfo] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataProvider/info
func CGDataProviderGetInfo(provider CGDataProviderRef) unsafe.Pointer {
	result, callErr := TryCGDataProviderGetInfo(provider)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataProviderGetTypeIDSymbol uintptr
var _cGDataProviderGetTypeIDErr error

// TryCGDataProviderGetTypeID is like [CGDataProviderGetTypeID] but returns an error
// instead of panicking if CGDataProviderGetTypeID is unavailable at run time.
func TryCGDataProviderGetTypeID() (uint, error) {
	if _cGDataProviderGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGDataProviderGetTypeID", "10.2", _cGDataProviderGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGDataProviderGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGDataProviderGetTypeID returns the Core Foundation type identifier for data providers.
//
// It panics if CGDataProviderGetTypeID is unavailable at run time;
// use [TryCGDataProviderGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataProvider/typeID
func CGDataProviderGetTypeID() uint {
	result, callErr := TryCGDataProviderGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDataProviderRelease func(provider CGDataProviderRef)
var _cGDataProviderReleaseErr error

// TryCGDataProviderRelease is like [CGDataProviderRelease] but returns an error
// instead of panicking if CGDataProviderRelease is unavailable at run time.
func TryCGDataProviderRelease(provider CGDataProviderRef) error {
	if _cGDataProviderRelease == nil {
		return symbolCallError("CGDataProviderRelease", "10.0", _cGDataProviderReleaseErr)
	}
	_cGDataProviderRelease(provider)
	return nil
}

// CGDataProviderRelease decrements the retain count of a data provider.
//
// It panics if CGDataProviderRelease is unavailable at run time;
// use [TryCGDataProviderRelease] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataProviderRelease
func CGDataProviderRelease(provider CGDataProviderRef) {
	if callErr := TryCGDataProviderRelease(provider); callErr != nil {
		panic(callErr)
	}
}

var _cGDataProviderRetain func(provider CGDataProviderRef) CGDataProviderRef
var _cGDataProviderRetainErr error

// TryCGDataProviderRetain is like [CGDataProviderRetain] but returns an error
// instead of panicking if CGDataProviderRetain is unavailable at run time.
func TryCGDataProviderRetain(provider CGDataProviderRef) (CGDataProviderRef, error) {
	if _cGDataProviderRetain == nil {
		return *new(CGDataProviderRef), symbolCallError("CGDataProviderRetain", "10.0", _cGDataProviderRetainErr)
	}
	return _cGDataProviderRetain(provider), nil
}

// CGDataProviderRetain increments the retain count of a data provider.
//
// It panics if CGDataProviderRetain is unavailable at run time;
// use [TryCGDataProviderRetain] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDataProviderRetain
func CGDataProviderRetain(provider CGDataProviderRef) CGDataProviderRef {
	result, callErr := TryCGDataProviderRetain(provider)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDirectDisplayCopyCurrentMetalDevice func(display CGDirectDisplayID) unsafe.Pointer
var _cGDirectDisplayCopyCurrentMetalDeviceErr error

// TryCGDirectDisplayCopyCurrentMetalDevice is like [CGDirectDisplayCopyCurrentMetalDevice] but returns an error
// instead of panicking if CGDirectDisplayCopyCurrentMetalDevice is unavailable at run time.
func TryCGDirectDisplayCopyCurrentMetalDevice(display CGDirectDisplayID) (objectivec.IObject, error) {
	if _cGDirectDisplayCopyCurrentMetalDevice == nil {
		return nil, symbolCallError("CGDirectDisplayCopyCurrentMetalDevice", "10.11", _cGDirectDisplayCopyCurrentMetalDeviceErr)
	}
	rv := _cGDirectDisplayCopyCurrentMetalDevice(display)
	return objectivec.ObjectFromID(objc.IDFrom(rv)), nil
}

// CGDirectDisplayCopyCurrentMetalDevice returns the GPU device instance that’s currently driving a display.
//
// It panics if CGDirectDisplayCopyCurrentMetalDevice is unavailable at run time;
// use [TryCGDirectDisplayCopyCurrentMetalDevice] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDirectDisplayCopyCurrentMetalDevice(_:)
func CGDirectDisplayCopyCurrentMetalDevice(display CGDirectDisplayID) objectivec.IObject {
	result, callErr := TryCGDirectDisplayCopyCurrentMetalDevice(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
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

var _cGDisplayCaptureSymbol uintptr
var _cGDisplayCaptureErr error

// TryCGDisplayCapture is like [CGDisplayCapture] but returns an error
// instead of panicking if CGDisplayCapture is unavailable at run time.
func TryCGDisplayCapture(display CGDirectDisplayID) (CGError, error) {
	if _cGDisplayCaptureSymbol == 0 {
		return *new(CGError), symbolCallError("CGDisplayCapture", "10.0", _cGDisplayCaptureErr)
	}
	_r1 := appleffi.Call1(_cGDisplayCaptureSymbol, uintptr(display))
	return CGError(_r1), nil
}

// CGDisplayCapture obtains exclusive use of a display, preventing other applications and system services from using the display or changing its configuration.
//
// It panics if CGDisplayCapture is unavailable at run time;
// use [TryCGDisplayCapture] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayCapture(_:)
func CGDisplayCapture(display CGDirectDisplayID) CGError {
	result, callErr := TryCGDisplayCapture(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayCaptureWithOptionsSymbol uintptr
var _cGDisplayCaptureWithOptionsErr error

// TryCGDisplayCaptureWithOptions is like [CGDisplayCaptureWithOptions] but returns an error
// instead of panicking if CGDisplayCaptureWithOptions is unavailable at run time.
func TryCGDisplayCaptureWithOptions(display CGDirectDisplayID, options CGCaptureOptions) (CGError, error) {
	if _cGDisplayCaptureWithOptionsSymbol == 0 {
		return *new(CGError), symbolCallError("CGDisplayCaptureWithOptions", "10.3", _cGDisplayCaptureWithOptionsErr)
	}
	_r1 := appleffi.Call2(_cGDisplayCaptureWithOptionsSymbol, uintptr(display), uintptr(options))
	return CGError(_r1), nil
}

// CGDisplayCaptureWithOptions obtains exclusive use of a display for an application using the options you specify.
//
// It panics if CGDisplayCaptureWithOptions is unavailable at run time;
// use [TryCGDisplayCaptureWithOptions] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayCaptureWithOptions(_:_:)
func CGDisplayCaptureWithOptions(display CGDirectDisplayID, options CGCaptureOptions) CGError {
	result, callErr := TryCGDisplayCaptureWithOptions(display, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayCopyAllDisplayModesSymbol uintptr
var _cGDisplayCopyAllDisplayModesErr error

// TryCGDisplayCopyAllDisplayModes is like [CGDisplayCopyAllDisplayModes] but returns an error
// instead of panicking if CGDisplayCopyAllDisplayModes is unavailable at run time.
func TryCGDisplayCopyAllDisplayModes(display CGDirectDisplayID, options corefoundation.CFDictionaryRef) (corefoundation.CFArrayRef, error) {
	if _cGDisplayCopyAllDisplayModesSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("CGDisplayCopyAllDisplayModes", "10.6", _cGDisplayCopyAllDisplayModesErr)
	}
	_r1 := appleffi.Call2(_cGDisplayCopyAllDisplayModesSymbol, uintptr(display), uintptr(options))
	return corefoundation.CFArrayRef(_r1), nil
}

// CGDisplayCopyAllDisplayModes returns information about the currently available display modes.
//
// It panics if CGDisplayCopyAllDisplayModes is unavailable at run time;
// use [TryCGDisplayCopyAllDisplayModes] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayCopyAllDisplayModes(_:_:)
func CGDisplayCopyAllDisplayModes(display CGDirectDisplayID, options corefoundation.CFDictionaryRef) corefoundation.CFArrayRef {
	result, callErr := TryCGDisplayCopyAllDisplayModes(display, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayCopyColorSpace func(display CGDirectDisplayID) CGColorSpaceRef
var _cGDisplayCopyColorSpaceErr error

// TryCGDisplayCopyColorSpace is like [CGDisplayCopyColorSpace] but returns an error
// instead of panicking if CGDisplayCopyColorSpace is unavailable at run time.
func TryCGDisplayCopyColorSpace(display CGDirectDisplayID) (CGColorSpaceRef, error) {
	if _cGDisplayCopyColorSpace == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGDisplayCopyColorSpace", "10.5", _cGDisplayCopyColorSpaceErr)
	}
	return _cGDisplayCopyColorSpace(display), nil
}

// CGDisplayCopyColorSpace returns the color space for a display.
//
// It panics if CGDisplayCopyColorSpace is unavailable at run time;
// use [TryCGDisplayCopyColorSpace] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayCopyColorSpace(_:)
func CGDisplayCopyColorSpace(display CGDirectDisplayID) CGColorSpaceRef {
	result, callErr := TryCGDisplayCopyColorSpace(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayCopyDisplayMode func(display CGDirectDisplayID) CGDisplayModeRef
var _cGDisplayCopyDisplayModeErr error

// TryCGDisplayCopyDisplayMode is like [CGDisplayCopyDisplayMode] but returns an error
// instead of panicking if CGDisplayCopyDisplayMode is unavailable at run time.
func TryCGDisplayCopyDisplayMode(display CGDirectDisplayID) (CGDisplayModeRef, error) {
	if _cGDisplayCopyDisplayMode == nil {
		return *new(CGDisplayModeRef), symbolCallError("CGDisplayCopyDisplayMode", "10.6", _cGDisplayCopyDisplayModeErr)
	}
	return _cGDisplayCopyDisplayMode(display), nil
}

// CGDisplayCopyDisplayMode returns information about a display’s current configuration.
//
// It panics if CGDisplayCopyDisplayMode is unavailable at run time;
// use [TryCGDisplayCopyDisplayMode] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayCopyDisplayMode(_:)
func CGDisplayCopyDisplayMode(display CGDirectDisplayID) CGDisplayModeRef {
	result, callErr := TryCGDisplayCopyDisplayMode(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayCreateImage func(displayID CGDirectDisplayID) CGImageRef
var _cGDisplayCreateImageErr error

// TryCGDisplayCreateImage is like [CGDisplayCreateImage] but returns an error
// instead of panicking if CGDisplayCreateImage is unavailable at run time.
func TryCGDisplayCreateImage(displayID CGDirectDisplayID) (CGImageRef, error) {
	if _cGDisplayCreateImage == nil {
		return *new(CGImageRef), symbolCallError("CGDisplayCreateImage", "", _cGDisplayCreateImageErr)
	}
	return _cGDisplayCreateImage(displayID), nil
}

// CGDisplayCreateImage returns an image containing the contents of the specified display.
//
// It panics if CGDisplayCreateImage is unavailable at run time;
// use [TryCGDisplayCreateImage] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayCreateImage(_:)
func CGDisplayCreateImage(displayID CGDirectDisplayID) CGImageRef {
	result, callErr := TryCGDisplayCreateImage(displayID)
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
		return *new(CGImageRef), symbolCallError("CGDisplayCreateImageForRect", "", _cGDisplayCreateImageForRectErr)
	}
	return _cGDisplayCreateImageForRect(display, rect), nil
}

// CGDisplayCreateImageForRect returns an image containing the contents of a portion of the specified display.
//
// It panics if CGDisplayCreateImageForRect is unavailable at run time;
// use [TryCGDisplayCreateImageForRect] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayCreateImage(_:rect:)
func CGDisplayCreateImageForRect(display CGDirectDisplayID, rect corefoundation.CGRect) CGImageRef {
	result, callErr := TryCGDisplayCreateImageForRect(display, rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayFadeSymbol uintptr
var _cGDisplayFadeErr error

// TryCGDisplayFade is like [CGDisplayFade] but returns an error
// instead of panicking if CGDisplayFade is unavailable at run time.
func TryCGDisplayFade(token CGDisplayFadeReservationToken, duration CGDisplayFadeInterval, startBlend CGDisplayBlendFraction, endBlend CGDisplayBlendFraction, redBlend float32, greenBlend float32, blueBlend float32, synchronous int32) (CGError, error) {
	if _cGDisplayFadeSymbol == 0 {
		return *new(CGError), symbolCallError("CGDisplayFade", "10.2", _cGDisplayFadeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(token)
	_args[1] = uintptr(math.Float32bits(float32(duration)))
	_args[2] = uintptr(math.Float32bits(float32(startBlend)))
	_args[3] = uintptr(math.Float32bits(float32(endBlend)))
	_args[4] = uintptr(math.Float32bits(redBlend))
	_args[5] = uintptr(math.Float32bits(greenBlend))
	_args[6] = uintptr(math.Float32bits(blueBlend))
	_args[7] = uintptr(synchronous)
	_r1, _, _ := appleffi.Call(_cGDisplayFadeSymbol, 8, &_args, 0x7e)
	return CGError(_r1), nil
}

// CGDisplayFade performs a single fade operation.
//
// It panics if CGDisplayFade is unavailable at run time;
// use [TryCGDisplayFade] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayFade(_:_:_:_:_:_:_:_:)
func CGDisplayFade(token CGDisplayFadeReservationToken, duration CGDisplayFadeInterval, startBlend CGDisplayBlendFraction, endBlend CGDisplayBlendFraction, redBlend float32, greenBlend float32, blueBlend float32, synchronous int32) CGError {
	result, callErr := TryCGDisplayFade(token, duration, startBlend, endBlend, redBlend, greenBlend, blueBlend, synchronous)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayGammaTableCapacitySymbol uintptr
var _cGDisplayGammaTableCapacityErr error

// TryCGDisplayGammaTableCapacity is like [CGDisplayGammaTableCapacity] but returns an error
// instead of panicking if CGDisplayGammaTableCapacity is unavailable at run time.
func TryCGDisplayGammaTableCapacity(display CGDirectDisplayID) (uint32, error) {
	if _cGDisplayGammaTableCapacitySymbol == 0 {
		return 0, symbolCallError("CGDisplayGammaTableCapacity", "10.3", _cGDisplayGammaTableCapacityErr)
	}
	_r1 := appleffi.Call1(_cGDisplayGammaTableCapacitySymbol, uintptr(display))
	return uint32(_r1), nil
}

// CGDisplayGammaTableCapacity returns the capacity, or number of entries, in the gamma table for a display.
//
// It panics if CGDisplayGammaTableCapacity is unavailable at run time;
// use [TryCGDisplayGammaTableCapacity] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayGammaTableCapacity(_:)
func CGDisplayGammaTableCapacity(display CGDirectDisplayID) uint32 {
	result, callErr := TryCGDisplayGammaTableCapacity(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayGetDrawingContext func(display CGDirectDisplayID) CGContextRef
var _cGDisplayGetDrawingContextErr error

// TryCGDisplayGetDrawingContext is like [CGDisplayGetDrawingContext] but returns an error
// instead of panicking if CGDisplayGetDrawingContext is unavailable at run time.
func TryCGDisplayGetDrawingContext(display CGDirectDisplayID) (CGContextRef, error) {
	if _cGDisplayGetDrawingContext == nil {
		return *new(CGContextRef), symbolCallError("CGDisplayGetDrawingContext", "10.3", _cGDisplayGetDrawingContextErr)
	}
	return _cGDisplayGetDrawingContext(display), nil
}

// CGDisplayGetDrawingContext returns a graphics context suitable for drawing to a captured display.
//
// It panics if CGDisplayGetDrawingContext is unavailable at run time;
// use [TryCGDisplayGetDrawingContext] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayGetDrawingContext(_:)
func CGDisplayGetDrawingContext(display CGDirectDisplayID) CGContextRef {
	result, callErr := TryCGDisplayGetDrawingContext(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayHideCursorSymbol uintptr
var _cGDisplayHideCursorErr error

// TryCGDisplayHideCursor is like [CGDisplayHideCursor] but returns an error
// instead of panicking if CGDisplayHideCursor is unavailable at run time.
func TryCGDisplayHideCursor(display CGDirectDisplayID) (CGError, error) {
	if _cGDisplayHideCursorSymbol == 0 {
		return *new(CGError), symbolCallError("CGDisplayHideCursor", "10.0", _cGDisplayHideCursorErr)
	}
	_r1 := appleffi.Call1(_cGDisplayHideCursorSymbol, uintptr(display))
	return CGError(_r1), nil
}

// CGDisplayHideCursor hides the mouse cursor, and increments the hide cursor count.
//
// It panics if CGDisplayHideCursor is unavailable at run time;
// use [TryCGDisplayHideCursor] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayHideCursor(_:)
func CGDisplayHideCursor(display CGDirectDisplayID) CGError {
	result, callErr := TryCGDisplayHideCursor(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayIDToOpenGLDisplayMaskSymbol uintptr
var _cGDisplayIDToOpenGLDisplayMaskErr error

// TryCGDisplayIDToOpenGLDisplayMask is like [CGDisplayIDToOpenGLDisplayMask] but returns an error
// instead of panicking if CGDisplayIDToOpenGLDisplayMask is unavailable at run time.
func TryCGDisplayIDToOpenGLDisplayMask(display CGDirectDisplayID) (CGOpenGLDisplayMask, error) {
	if _cGDisplayIDToOpenGLDisplayMaskSymbol == 0 {
		return *new(CGOpenGLDisplayMask), symbolCallError("CGDisplayIDToOpenGLDisplayMask", "10.0", _cGDisplayIDToOpenGLDisplayMaskErr)
	}
	_r1 := appleffi.Call1(_cGDisplayIDToOpenGLDisplayMaskSymbol, uintptr(display))
	return CGOpenGLDisplayMask(_r1), nil
}

// CGDisplayIDToOpenGLDisplayMask maps a display ID to an OpenGL display mask.
//
// It panics if CGDisplayIDToOpenGLDisplayMask is unavailable at run time;
// use [TryCGDisplayIDToOpenGLDisplayMask] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayIDToOpenGLDisplayMask(_:)
func CGDisplayIDToOpenGLDisplayMask(display CGDirectDisplayID) CGOpenGLDisplayMask {
	result, callErr := TryCGDisplayIDToOpenGLDisplayMask(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayIsActiveSymbol uintptr
var _cGDisplayIsActiveErr error

// TryCGDisplayIsActive is like [CGDisplayIsActive] but returns an error
// instead of panicking if CGDisplayIsActive is unavailable at run time.
func TryCGDisplayIsActive(display CGDirectDisplayID) (int32, error) {
	if _cGDisplayIsActiveSymbol == 0 {
		return 0, symbolCallError("CGDisplayIsActive", "10.2", _cGDisplayIsActiveErr)
	}
	_r1 := appleffi.Call1(_cGDisplayIsActiveSymbol, uintptr(display))
	return int32(_r1), nil
}

// CGDisplayIsActive returns a Boolean value indicating whether a display is active.
//
// It panics if CGDisplayIsActive is unavailable at run time;
// use [TryCGDisplayIsActive] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayIsActive(_:)
func CGDisplayIsActive(display CGDirectDisplayID) int32 {
	result, callErr := TryCGDisplayIsActive(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayIsAlwaysInMirrorSetSymbol uintptr
var _cGDisplayIsAlwaysInMirrorSetErr error

// TryCGDisplayIsAlwaysInMirrorSet is like [CGDisplayIsAlwaysInMirrorSet] but returns an error
// instead of panicking if CGDisplayIsAlwaysInMirrorSet is unavailable at run time.
func TryCGDisplayIsAlwaysInMirrorSet(display CGDirectDisplayID) (int32, error) {
	if _cGDisplayIsAlwaysInMirrorSetSymbol == 0 {
		return 0, symbolCallError("CGDisplayIsAlwaysInMirrorSet", "10.2", _cGDisplayIsAlwaysInMirrorSetErr)
	}
	_r1 := appleffi.Call1(_cGDisplayIsAlwaysInMirrorSetSymbol, uintptr(display))
	return int32(_r1), nil
}

// CGDisplayIsAlwaysInMirrorSet returns a Boolean value indicating whether a display is always in a mirroring set.
//
// It panics if CGDisplayIsAlwaysInMirrorSet is unavailable at run time;
// use [TryCGDisplayIsAlwaysInMirrorSet] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayIsAlwaysInMirrorSet(_:)
func CGDisplayIsAlwaysInMirrorSet(display CGDirectDisplayID) int32 {
	result, callErr := TryCGDisplayIsAlwaysInMirrorSet(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayIsAsleepSymbol uintptr
var _cGDisplayIsAsleepErr error

// TryCGDisplayIsAsleep is like [CGDisplayIsAsleep] but returns an error
// instead of panicking if CGDisplayIsAsleep is unavailable at run time.
func TryCGDisplayIsAsleep(display CGDirectDisplayID) (int32, error) {
	if _cGDisplayIsAsleepSymbol == 0 {
		return 0, symbolCallError("CGDisplayIsAsleep", "10.2", _cGDisplayIsAsleepErr)
	}
	_r1 := appleffi.Call1(_cGDisplayIsAsleepSymbol, uintptr(display))
	return int32(_r1), nil
}

// CGDisplayIsAsleep returns a Boolean value indicating whether a display is sleeping (and is therefore not drawable).
//
// It panics if CGDisplayIsAsleep is unavailable at run time;
// use [TryCGDisplayIsAsleep] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayIsAsleep(_:)
func CGDisplayIsAsleep(display CGDirectDisplayID) int32 {
	result, callErr := TryCGDisplayIsAsleep(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayIsBuiltinSymbol uintptr
var _cGDisplayIsBuiltinErr error

// TryCGDisplayIsBuiltin is like [CGDisplayIsBuiltin] but returns an error
// instead of panicking if CGDisplayIsBuiltin is unavailable at run time.
func TryCGDisplayIsBuiltin(display CGDirectDisplayID) (int32, error) {
	if _cGDisplayIsBuiltinSymbol == 0 {
		return 0, symbolCallError("CGDisplayIsBuiltin", "10.2", _cGDisplayIsBuiltinErr)
	}
	_r1 := appleffi.Call1(_cGDisplayIsBuiltinSymbol, uintptr(display))
	return int32(_r1), nil
}

// CGDisplayIsBuiltin returns a Boolean value indicating whether a display is built-in, such as the internal display in portable systems.
//
// It panics if CGDisplayIsBuiltin is unavailable at run time;
// use [TryCGDisplayIsBuiltin] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayIsBuiltin(_:)
func CGDisplayIsBuiltin(display CGDirectDisplayID) int32 {
	result, callErr := TryCGDisplayIsBuiltin(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayIsInHWMirrorSetSymbol uintptr
var _cGDisplayIsInHWMirrorSetErr error

// TryCGDisplayIsInHWMirrorSet is like [CGDisplayIsInHWMirrorSet] but returns an error
// instead of panicking if CGDisplayIsInHWMirrorSet is unavailable at run time.
func TryCGDisplayIsInHWMirrorSet(display CGDirectDisplayID) (int32, error) {
	if _cGDisplayIsInHWMirrorSetSymbol == 0 {
		return 0, symbolCallError("CGDisplayIsInHWMirrorSet", "10.2", _cGDisplayIsInHWMirrorSetErr)
	}
	_r1 := appleffi.Call1(_cGDisplayIsInHWMirrorSetSymbol, uintptr(display))
	return int32(_r1), nil
}

// CGDisplayIsInHWMirrorSet returns a Boolean value indicating whether a display is in a hardware mirroring set.
//
// It panics if CGDisplayIsInHWMirrorSet is unavailable at run time;
// use [TryCGDisplayIsInHWMirrorSet] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayIsInHWMirrorSet(_:)
func CGDisplayIsInHWMirrorSet(display CGDirectDisplayID) int32 {
	result, callErr := TryCGDisplayIsInHWMirrorSet(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayIsInMirrorSetSymbol uintptr
var _cGDisplayIsInMirrorSetErr error

// TryCGDisplayIsInMirrorSet is like [CGDisplayIsInMirrorSet] but returns an error
// instead of panicking if CGDisplayIsInMirrorSet is unavailable at run time.
func TryCGDisplayIsInMirrorSet(display CGDirectDisplayID) (int32, error) {
	if _cGDisplayIsInMirrorSetSymbol == 0 {
		return 0, symbolCallError("CGDisplayIsInMirrorSet", "10.2", _cGDisplayIsInMirrorSetErr)
	}
	_r1 := appleffi.Call1(_cGDisplayIsInMirrorSetSymbol, uintptr(display))
	return int32(_r1), nil
}

// CGDisplayIsInMirrorSet returns a Boolean value indicating whether a display is in a mirroring set.
//
// It panics if CGDisplayIsInMirrorSet is unavailable at run time;
// use [TryCGDisplayIsInMirrorSet] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayIsInMirrorSet(_:)
func CGDisplayIsInMirrorSet(display CGDirectDisplayID) int32 {
	result, callErr := TryCGDisplayIsInMirrorSet(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayIsMainSymbol uintptr
var _cGDisplayIsMainErr error

// TryCGDisplayIsMain is like [CGDisplayIsMain] but returns an error
// instead of panicking if CGDisplayIsMain is unavailable at run time.
func TryCGDisplayIsMain(display CGDirectDisplayID) (int32, error) {
	if _cGDisplayIsMainSymbol == 0 {
		return 0, symbolCallError("CGDisplayIsMain", "10.2", _cGDisplayIsMainErr)
	}
	_r1 := appleffi.Call1(_cGDisplayIsMainSymbol, uintptr(display))
	return int32(_r1), nil
}

// CGDisplayIsMain returns a Boolean value indicating whether a display is the main display.
//
// It panics if CGDisplayIsMain is unavailable at run time;
// use [TryCGDisplayIsMain] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayIsMain(_:)
func CGDisplayIsMain(display CGDirectDisplayID) int32 {
	result, callErr := TryCGDisplayIsMain(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayIsOnlineSymbol uintptr
var _cGDisplayIsOnlineErr error

// TryCGDisplayIsOnline is like [CGDisplayIsOnline] but returns an error
// instead of panicking if CGDisplayIsOnline is unavailable at run time.
func TryCGDisplayIsOnline(display CGDirectDisplayID) (int32, error) {
	if _cGDisplayIsOnlineSymbol == 0 {
		return 0, symbolCallError("CGDisplayIsOnline", "10.2", _cGDisplayIsOnlineErr)
	}
	_r1 := appleffi.Call1(_cGDisplayIsOnlineSymbol, uintptr(display))
	return int32(_r1), nil
}

// CGDisplayIsOnline returns a Boolean value indicating whether a display is connected or online.
//
// It panics if CGDisplayIsOnline is unavailable at run time;
// use [TryCGDisplayIsOnline] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayIsOnline(_:)
func CGDisplayIsOnline(display CGDirectDisplayID) int32 {
	result, callErr := TryCGDisplayIsOnline(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayIsStereoSymbol uintptr
var _cGDisplayIsStereoErr error

// TryCGDisplayIsStereo is like [CGDisplayIsStereo] but returns an error
// instead of panicking if CGDisplayIsStereo is unavailable at run time.
func TryCGDisplayIsStereo(display CGDirectDisplayID) (int32, error) {
	if _cGDisplayIsStereoSymbol == 0 {
		return 0, symbolCallError("CGDisplayIsStereo", "10.4", _cGDisplayIsStereoErr)
	}
	_r1 := appleffi.Call1(_cGDisplayIsStereoSymbol, uintptr(display))
	return int32(_r1), nil
}

// CGDisplayIsStereo returns a Boolean value indicating whether a display is running in a stereo graphics mode.
//
// It panics if CGDisplayIsStereo is unavailable at run time;
// use [TryCGDisplayIsStereo] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayIsStereo(_:)
func CGDisplayIsStereo(display CGDirectDisplayID) int32 {
	result, callErr := TryCGDisplayIsStereo(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayMirrorsDisplaySymbol uintptr
var _cGDisplayMirrorsDisplayErr error

// TryCGDisplayMirrorsDisplay is like [CGDisplayMirrorsDisplay] but returns an error
// instead of panicking if CGDisplayMirrorsDisplay is unavailable at run time.
func TryCGDisplayMirrorsDisplay(display CGDirectDisplayID) (CGDirectDisplayID, error) {
	if _cGDisplayMirrorsDisplaySymbol == 0 {
		return *new(CGDirectDisplayID), symbolCallError("CGDisplayMirrorsDisplay", "10.2", _cGDisplayMirrorsDisplayErr)
	}
	_r1 := appleffi.Call1(_cGDisplayMirrorsDisplaySymbol, uintptr(display))
	return CGDirectDisplayID(_r1), nil
}

// CGDisplayMirrorsDisplay for a secondary display in a mirroring set, returns the primary display.
//
// It panics if CGDisplayMirrorsDisplay is unavailable at run time;
// use [TryCGDisplayMirrorsDisplay] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayMirrorsDisplay(_:)
func CGDisplayMirrorsDisplay(display CGDirectDisplayID) CGDirectDisplayID {
	result, callErr := TryCGDisplayMirrorsDisplay(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayModeCopyPixelEncoding func(mode CGDisplayModeRef) corefoundation.CFStringRef
var _cGDisplayModeCopyPixelEncodingErr error

// TryCGDisplayModeCopyPixelEncoding is like [CGDisplayModeCopyPixelEncoding] but returns an error
// instead of panicking if CGDisplayModeCopyPixelEncoding is unavailable at run time.
func TryCGDisplayModeCopyPixelEncoding(mode CGDisplayModeRef) (corefoundation.CFStringRef, error) {
	if _cGDisplayModeCopyPixelEncoding == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGDisplayModeCopyPixelEncoding", "10.6", _cGDisplayModeCopyPixelEncodingErr)
	}
	return _cGDisplayModeCopyPixelEncoding(mode), nil
}

// CGDisplayModeCopyPixelEncoding returns the pixel encoding of the specified display mode.
//
// It panics if CGDisplayModeCopyPixelEncoding is unavailable at run time;
// use [TryCGDisplayModeCopyPixelEncoding] to get an error instead.
//
// Introduced in macOS 10.6.
//
// Deprecated: Deprecated since macOS 10.11. No longer supported
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayMode/pixelEncoding
func CGDisplayModeCopyPixelEncoding(mode CGDisplayModeRef) corefoundation.CFStringRef {
	result, callErr := TryCGDisplayModeCopyPixelEncoding(mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayModeGetHeight func(mode CGDisplayModeRef) uintptr
var _cGDisplayModeGetHeightErr error

// TryCGDisplayModeGetHeight is like [CGDisplayModeGetHeight] but returns an error
// instead of panicking if CGDisplayModeGetHeight is unavailable at run time.
func TryCGDisplayModeGetHeight(mode CGDisplayModeRef) (uintptr, error) {
	if _cGDisplayModeGetHeight == nil {
		return 0, symbolCallError("CGDisplayModeGetHeight", "10.6", _cGDisplayModeGetHeightErr)
	}
	return _cGDisplayModeGetHeight(mode), nil
}

// CGDisplayModeGetHeight returns the height of the specified display mode.
//
// It panics if CGDisplayModeGetHeight is unavailable at run time;
// use [TryCGDisplayModeGetHeight] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayMode/height
func CGDisplayModeGetHeight(mode CGDisplayModeRef) uintptr {
	result, callErr := TryCGDisplayModeGetHeight(mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayModeGetIODisplayModeID func(mode CGDisplayModeRef) int32
var _cGDisplayModeGetIODisplayModeIDErr error

// TryCGDisplayModeGetIODisplayModeID is like [CGDisplayModeGetIODisplayModeID] but returns an error
// instead of panicking if CGDisplayModeGetIODisplayModeID is unavailable at run time.
func TryCGDisplayModeGetIODisplayModeID(mode CGDisplayModeRef) (int32, error) {
	if _cGDisplayModeGetIODisplayModeID == nil {
		return 0, symbolCallError("CGDisplayModeGetIODisplayModeID", "10.6", _cGDisplayModeGetIODisplayModeIDErr)
	}
	return _cGDisplayModeGetIODisplayModeID(mode), nil
}

// CGDisplayModeGetIODisplayModeID returns the I/O Kit display mode ID of the specified display mode.
//
// It panics if CGDisplayModeGetIODisplayModeID is unavailable at run time;
// use [TryCGDisplayModeGetIODisplayModeID] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayMode/ioDisplayModeID
func CGDisplayModeGetIODisplayModeID(mode CGDisplayModeRef) int32 {
	result, callErr := TryCGDisplayModeGetIODisplayModeID(mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayModeGetIOFlags func(mode CGDisplayModeRef) uint32
var _cGDisplayModeGetIOFlagsErr error

// TryCGDisplayModeGetIOFlags is like [CGDisplayModeGetIOFlags] but returns an error
// instead of panicking if CGDisplayModeGetIOFlags is unavailable at run time.
func TryCGDisplayModeGetIOFlags(mode CGDisplayModeRef) (uint32, error) {
	if _cGDisplayModeGetIOFlags == nil {
		return 0, symbolCallError("CGDisplayModeGetIOFlags", "10.6", _cGDisplayModeGetIOFlagsErr)
	}
	return _cGDisplayModeGetIOFlags(mode), nil
}

// CGDisplayModeGetIOFlags returns the I/O Kit flags of the specified display mode.
//
// It panics if CGDisplayModeGetIOFlags is unavailable at run time;
// use [TryCGDisplayModeGetIOFlags] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayMode/ioFlags
func CGDisplayModeGetIOFlags(mode CGDisplayModeRef) uint32 {
	result, callErr := TryCGDisplayModeGetIOFlags(mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayModeGetPixelHeight func(mode CGDisplayModeRef) uintptr
var _cGDisplayModeGetPixelHeightErr error

// TryCGDisplayModeGetPixelHeight is like [CGDisplayModeGetPixelHeight] but returns an error
// instead of panicking if CGDisplayModeGetPixelHeight is unavailable at run time.
func TryCGDisplayModeGetPixelHeight(mode CGDisplayModeRef) (uintptr, error) {
	if _cGDisplayModeGetPixelHeight == nil {
		return 0, symbolCallError("CGDisplayModeGetPixelHeight", "10.8", _cGDisplayModeGetPixelHeightErr)
	}
	return _cGDisplayModeGetPixelHeight(mode), nil
}

// CGDisplayModeGetPixelHeight.
//
// It panics if CGDisplayModeGetPixelHeight is unavailable at run time;
// use [TryCGDisplayModeGetPixelHeight] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayMode/pixelHeight
func CGDisplayModeGetPixelHeight(mode CGDisplayModeRef) uintptr {
	result, callErr := TryCGDisplayModeGetPixelHeight(mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayModeGetPixelWidth func(mode CGDisplayModeRef) uintptr
var _cGDisplayModeGetPixelWidthErr error

// TryCGDisplayModeGetPixelWidth is like [CGDisplayModeGetPixelWidth] but returns an error
// instead of panicking if CGDisplayModeGetPixelWidth is unavailable at run time.
func TryCGDisplayModeGetPixelWidth(mode CGDisplayModeRef) (uintptr, error) {
	if _cGDisplayModeGetPixelWidth == nil {
		return 0, symbolCallError("CGDisplayModeGetPixelWidth", "10.8", _cGDisplayModeGetPixelWidthErr)
	}
	return _cGDisplayModeGetPixelWidth(mode), nil
}

// CGDisplayModeGetPixelWidth.
//
// It panics if CGDisplayModeGetPixelWidth is unavailable at run time;
// use [TryCGDisplayModeGetPixelWidth] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayMode/pixelWidth
func CGDisplayModeGetPixelWidth(mode CGDisplayModeRef) uintptr {
	result, callErr := TryCGDisplayModeGetPixelWidth(mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayModeGetRefreshRate func(mode CGDisplayModeRef) float64
var _cGDisplayModeGetRefreshRateErr error

// TryCGDisplayModeGetRefreshRate is like [CGDisplayModeGetRefreshRate] but returns an error
// instead of panicking if CGDisplayModeGetRefreshRate is unavailable at run time.
func TryCGDisplayModeGetRefreshRate(mode CGDisplayModeRef) (float64, error) {
	if _cGDisplayModeGetRefreshRate == nil {
		return 0.0, symbolCallError("CGDisplayModeGetRefreshRate", "10.6", _cGDisplayModeGetRefreshRateErr)
	}
	return _cGDisplayModeGetRefreshRate(mode), nil
}

// CGDisplayModeGetRefreshRate returns the refresh rate of the specified display mode.
//
// It panics if CGDisplayModeGetRefreshRate is unavailable at run time;
// use [TryCGDisplayModeGetRefreshRate] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayMode/refreshRate
func CGDisplayModeGetRefreshRate(mode CGDisplayModeRef) float64 {
	result, callErr := TryCGDisplayModeGetRefreshRate(mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayModeGetTypeIDSymbol uintptr
var _cGDisplayModeGetTypeIDErr error

// TryCGDisplayModeGetTypeID is like [CGDisplayModeGetTypeID] but returns an error
// instead of panicking if CGDisplayModeGetTypeID is unavailable at run time.
func TryCGDisplayModeGetTypeID() (uint, error) {
	if _cGDisplayModeGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGDisplayModeGetTypeID", "10.6", _cGDisplayModeGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGDisplayModeGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGDisplayModeGetTypeID returns the type identifier of Quartz display modes.
//
// It panics if CGDisplayModeGetTypeID is unavailable at run time;
// use [TryCGDisplayModeGetTypeID] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayMode/typeID
func CGDisplayModeGetTypeID() uint {
	result, callErr := TryCGDisplayModeGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayModeGetWidth func(mode CGDisplayModeRef) uintptr
var _cGDisplayModeGetWidthErr error

// TryCGDisplayModeGetWidth is like [CGDisplayModeGetWidth] but returns an error
// instead of panicking if CGDisplayModeGetWidth is unavailable at run time.
func TryCGDisplayModeGetWidth(mode CGDisplayModeRef) (uintptr, error) {
	if _cGDisplayModeGetWidth == nil {
		return 0, symbolCallError("CGDisplayModeGetWidth", "10.6", _cGDisplayModeGetWidthErr)
	}
	return _cGDisplayModeGetWidth(mode), nil
}

// CGDisplayModeGetWidth returns the width of the specified display mode.
//
// It panics if CGDisplayModeGetWidth is unavailable at run time;
// use [TryCGDisplayModeGetWidth] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayMode/width
func CGDisplayModeGetWidth(mode CGDisplayModeRef) uintptr {
	result, callErr := TryCGDisplayModeGetWidth(mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayModeIsUsableForDesktopGUI func(mode CGDisplayModeRef) bool
var _cGDisplayModeIsUsableForDesktopGUIErr error

// TryCGDisplayModeIsUsableForDesktopGUI is like [CGDisplayModeIsUsableForDesktopGUI] but returns an error
// instead of panicking if CGDisplayModeIsUsableForDesktopGUI is unavailable at run time.
func TryCGDisplayModeIsUsableForDesktopGUI(mode CGDisplayModeRef) (bool, error) {
	if _cGDisplayModeIsUsableForDesktopGUI == nil {
		return false, symbolCallError("CGDisplayModeIsUsableForDesktopGUI", "10.6", _cGDisplayModeIsUsableForDesktopGUIErr)
	}
	return _cGDisplayModeIsUsableForDesktopGUI(mode), nil
}

// CGDisplayModeIsUsableForDesktopGUI returns a Boolean value indicating whether the specified display mode is usable for a desktop graphical user interface.
//
// It panics if CGDisplayModeIsUsableForDesktopGUI is unavailable at run time;
// use [TryCGDisplayModeIsUsableForDesktopGUI] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayMode/isUsableForDesktopGUI()
func CGDisplayModeIsUsableForDesktopGUI(mode CGDisplayModeRef) bool {
	result, callErr := TryCGDisplayModeIsUsableForDesktopGUI(mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayModeRelease func(mode CGDisplayModeRef)
var _cGDisplayModeReleaseErr error

// TryCGDisplayModeRelease is like [CGDisplayModeRelease] but returns an error
// instead of panicking if CGDisplayModeRelease is unavailable at run time.
func TryCGDisplayModeRelease(mode CGDisplayModeRef) error {
	if _cGDisplayModeRelease == nil {
		return symbolCallError("CGDisplayModeRelease", "10.6", _cGDisplayModeReleaseErr)
	}
	_cGDisplayModeRelease(mode)
	return nil
}

// CGDisplayModeRelease releases a Core Graphics display mode.
//
// It panics if CGDisplayModeRelease is unavailable at run time;
// use [TryCGDisplayModeRelease] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayModeRelease
func CGDisplayModeRelease(mode CGDisplayModeRef) {
	if callErr := TryCGDisplayModeRelease(mode); callErr != nil {
		panic(callErr)
	}
}

var _cGDisplayModeRetain func(mode CGDisplayModeRef) CGDisplayModeRef
var _cGDisplayModeRetainErr error

// TryCGDisplayModeRetain is like [CGDisplayModeRetain] but returns an error
// instead of panicking if CGDisplayModeRetain is unavailable at run time.
func TryCGDisplayModeRetain(mode CGDisplayModeRef) (CGDisplayModeRef, error) {
	if _cGDisplayModeRetain == nil {
		return *new(CGDisplayModeRef), symbolCallError("CGDisplayModeRetain", "10.6", _cGDisplayModeRetainErr)
	}
	return _cGDisplayModeRetain(mode), nil
}

// CGDisplayModeRetain retains a Core Graphics display mode.
//
// It panics if CGDisplayModeRetain is unavailable at run time;
// use [TryCGDisplayModeRetain] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayModeRetain
func CGDisplayModeRetain(mode CGDisplayModeRef) CGDisplayModeRef {
	result, callErr := TryCGDisplayModeRetain(mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayModelNumberSymbol uintptr
var _cGDisplayModelNumberErr error

// TryCGDisplayModelNumber is like [CGDisplayModelNumber] but returns an error
// instead of panicking if CGDisplayModelNumber is unavailable at run time.
func TryCGDisplayModelNumber(display CGDirectDisplayID) (uint32, error) {
	if _cGDisplayModelNumberSymbol == 0 {
		return 0, symbolCallError("CGDisplayModelNumber", "10.2", _cGDisplayModelNumberErr)
	}
	_r1 := appleffi.Call1(_cGDisplayModelNumberSymbol, uintptr(display))
	return uint32(_r1), nil
}

// CGDisplayModelNumber returns the model number of a display monitor.
//
// It panics if CGDisplayModelNumber is unavailable at run time;
// use [TryCGDisplayModelNumber] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayModelNumber(_:)
func CGDisplayModelNumber(display CGDirectDisplayID) uint32 {
	result, callErr := TryCGDisplayModelNumber(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayMoveCursorToPoint func(display CGDirectDisplayID, point corefoundation.CGPoint) CGError
var _cGDisplayMoveCursorToPointErr error

// TryCGDisplayMoveCursorToPoint is like [CGDisplayMoveCursorToPoint] but returns an error
// instead of panicking if CGDisplayMoveCursorToPoint is unavailable at run time.
func TryCGDisplayMoveCursorToPoint(display CGDirectDisplayID, point corefoundation.CGPoint) (CGError, error) {
	if _cGDisplayMoveCursorToPoint == nil {
		return *new(CGError), symbolCallError("CGDisplayMoveCursorToPoint", "10.0", _cGDisplayMoveCursorToPointErr)
	}
	return _cGDisplayMoveCursorToPoint(display, point), nil
}

// CGDisplayMoveCursorToPoint moves the mouse cursor to a specified point relative to the upper-left corner of the display.
//
// It panics if CGDisplayMoveCursorToPoint is unavailable at run time;
// use [TryCGDisplayMoveCursorToPoint] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayMoveCursorToPoint(_:_:)
func CGDisplayMoveCursorToPoint(display CGDirectDisplayID, point corefoundation.CGPoint) CGError {
	result, callErr := TryCGDisplayMoveCursorToPoint(display, point)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayPixelsHighSymbol uintptr
var _cGDisplayPixelsHighErr error

// TryCGDisplayPixelsHigh is like [CGDisplayPixelsHigh] but returns an error
// instead of panicking if CGDisplayPixelsHigh is unavailable at run time.
func TryCGDisplayPixelsHigh(display CGDirectDisplayID) (uintptr, error) {
	if _cGDisplayPixelsHighSymbol == 0 {
		return 0, symbolCallError("CGDisplayPixelsHigh", "10.0", _cGDisplayPixelsHighErr)
	}
	_r1 := appleffi.Call1(_cGDisplayPixelsHighSymbol, uintptr(display))
	return _r1, nil
}

// CGDisplayPixelsHigh returns the display height in pixel units.
//
// It panics if CGDisplayPixelsHigh is unavailable at run time;
// use [TryCGDisplayPixelsHigh] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayPixelsHigh(_:)
func CGDisplayPixelsHigh(display CGDirectDisplayID) uintptr {
	result, callErr := TryCGDisplayPixelsHigh(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayPixelsWideSymbol uintptr
var _cGDisplayPixelsWideErr error

// TryCGDisplayPixelsWide is like [CGDisplayPixelsWide] but returns an error
// instead of panicking if CGDisplayPixelsWide is unavailable at run time.
func TryCGDisplayPixelsWide(display CGDirectDisplayID) (uintptr, error) {
	if _cGDisplayPixelsWideSymbol == 0 {
		return 0, symbolCallError("CGDisplayPixelsWide", "10.0", _cGDisplayPixelsWideErr)
	}
	_r1 := appleffi.Call1(_cGDisplayPixelsWideSymbol, uintptr(display))
	return _r1, nil
}

// CGDisplayPixelsWide returns the display width in pixel units.
//
// It panics if CGDisplayPixelsWide is unavailable at run time;
// use [TryCGDisplayPixelsWide] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayPixelsWide(_:)
func CGDisplayPixelsWide(display CGDirectDisplayID) uintptr {
	result, callErr := TryCGDisplayPixelsWide(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayPrimaryDisplaySymbol uintptr
var _cGDisplayPrimaryDisplayErr error

// TryCGDisplayPrimaryDisplay is like [CGDisplayPrimaryDisplay] but returns an error
// instead of panicking if CGDisplayPrimaryDisplay is unavailable at run time.
func TryCGDisplayPrimaryDisplay(display CGDirectDisplayID) (CGDirectDisplayID, error) {
	if _cGDisplayPrimaryDisplaySymbol == 0 {
		return *new(CGDirectDisplayID), symbolCallError("CGDisplayPrimaryDisplay", "10.2", _cGDisplayPrimaryDisplayErr)
	}
	_r1 := appleffi.Call1(_cGDisplayPrimaryDisplaySymbol, uintptr(display))
	return CGDirectDisplayID(_r1), nil
}

// CGDisplayPrimaryDisplay returns the primary display in a hardware mirroring set.
//
// It panics if CGDisplayPrimaryDisplay is unavailable at run time;
// use [TryCGDisplayPrimaryDisplay] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayPrimaryDisplay(_:)
func CGDisplayPrimaryDisplay(display CGDirectDisplayID) CGDirectDisplayID {
	result, callErr := TryCGDisplayPrimaryDisplay(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayRegisterReconfigurationCallback func(callback CGDisplayReconfigurationCallBack, userInfo unsafe.Pointer) CGError
var _cGDisplayRegisterReconfigurationCallbackErr error

// TryCGDisplayRegisterReconfigurationCallback is like [CGDisplayRegisterReconfigurationCallback] but returns an error
// instead of panicking if CGDisplayRegisterReconfigurationCallback is unavailable at run time.
func TryCGDisplayRegisterReconfigurationCallback(callback CGDisplayReconfigurationCallBack, userInfo unsafe.Pointer) (CGError, error) {
	if _cGDisplayRegisterReconfigurationCallback == nil {
		return *new(CGError), symbolCallError("CGDisplayRegisterReconfigurationCallback", "10.3", _cGDisplayRegisterReconfigurationCallbackErr)
	}
	return _cGDisplayRegisterReconfigurationCallback(callback, userInfo), nil
}

// CGDisplayRegisterReconfigurationCallback registers a callback function to be invoked whenever a local display is reconfigured.
//
// It panics if CGDisplayRegisterReconfigurationCallback is unavailable at run time;
// use [TryCGDisplayRegisterReconfigurationCallback] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayRegisterReconfigurationCallback(_:_:)
func CGDisplayRegisterReconfigurationCallback(callback CGDisplayReconfigurationCallBack, userInfo unsafe.Pointer) CGError {
	result, callErr := TryCGDisplayRegisterReconfigurationCallback(callback, userInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayReleaseSymbol uintptr
var _cGDisplayReleaseErr error

// TryCGDisplayRelease is like [CGDisplayRelease] but returns an error
// instead of panicking if CGDisplayRelease is unavailable at run time.
func TryCGDisplayRelease(display CGDirectDisplayID) (CGError, error) {
	if _cGDisplayReleaseSymbol == 0 {
		return *new(CGError), symbolCallError("CGDisplayRelease", "10.0", _cGDisplayReleaseErr)
	}
	_r1 := appleffi.Call1(_cGDisplayReleaseSymbol, uintptr(display))
	return CGError(_r1), nil
}

// CGDisplayRelease releases a captured display.
//
// It panics if CGDisplayRelease is unavailable at run time;
// use [TryCGDisplayRelease] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayRelease(_:)
func CGDisplayRelease(display CGDirectDisplayID) CGError {
	result, callErr := TryCGDisplayRelease(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayRemoveReconfigurationCallback func(callback CGDisplayReconfigurationCallBack, userInfo unsafe.Pointer) CGError
var _cGDisplayRemoveReconfigurationCallbackErr error

// TryCGDisplayRemoveReconfigurationCallback is like [CGDisplayRemoveReconfigurationCallback] but returns an error
// instead of panicking if CGDisplayRemoveReconfigurationCallback is unavailable at run time.
func TryCGDisplayRemoveReconfigurationCallback(callback CGDisplayReconfigurationCallBack, userInfo unsafe.Pointer) (CGError, error) {
	if _cGDisplayRemoveReconfigurationCallback == nil {
		return *new(CGError), symbolCallError("CGDisplayRemoveReconfigurationCallback", "10.3", _cGDisplayRemoveReconfigurationCallbackErr)
	}
	return _cGDisplayRemoveReconfigurationCallback(callback, userInfo), nil
}

// CGDisplayRemoveReconfigurationCallback removes the registration of a callback function that’s invoked whenever a local display is reconfigured.
//
// It panics if CGDisplayRemoveReconfigurationCallback is unavailable at run time;
// use [TryCGDisplayRemoveReconfigurationCallback] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayRemoveReconfigurationCallback(_:_:)
func CGDisplayRemoveReconfigurationCallback(callback CGDisplayReconfigurationCallBack, userInfo unsafe.Pointer) CGError {
	result, callErr := TryCGDisplayRemoveReconfigurationCallback(callback, userInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayRestoreColorSyncSettingsSymbol uintptr
var _cGDisplayRestoreColorSyncSettingsErr error

// TryCGDisplayRestoreColorSyncSettings is like [CGDisplayRestoreColorSyncSettings] but returns an error
// instead of panicking if CGDisplayRestoreColorSyncSettings is unavailable at run time.
func TryCGDisplayRestoreColorSyncSettings() error {
	if _cGDisplayRestoreColorSyncSettingsSymbol == 0 {
		return symbolCallError("CGDisplayRestoreColorSyncSettings", "10.0", _cGDisplayRestoreColorSyncSettingsErr)
	}
	appleffi.Call0(_cGDisplayRestoreColorSyncSettingsSymbol)
	return nil
}

// CGDisplayRestoreColorSyncSettings restores the gamma tables to the values in the user’s ColorSync display profile.
//
// It panics if CGDisplayRestoreColorSyncSettings is unavailable at run time;
// use [TryCGDisplayRestoreColorSyncSettings] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayRestoreColorSyncSettings()
func CGDisplayRestoreColorSyncSettings() {
	if callErr := TryCGDisplayRestoreColorSyncSettings(); callErr != nil {
		panic(callErr)
	}
}

var _cGDisplayRotationSymbol uintptr
var _cGDisplayRotationErr error

// TryCGDisplayRotation is like [CGDisplayRotation] but returns an error
// instead of panicking if CGDisplayRotation is unavailable at run time.
func TryCGDisplayRotation(display CGDirectDisplayID) (float64, error) {
	if _cGDisplayRotationSymbol == 0 {
		return 0.0, symbolCallError("CGDisplayRotation", "10.5", _cGDisplayRotationErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(display)
	_, _rf1 := appleffi.CallFloat(_cGDisplayRotationSymbol, 1, &_args, 0)
	return math.Float64frombits(uint64(_rf1)), nil
}

// CGDisplayRotation returns the rotation angle of a display in degrees.
//
// It panics if CGDisplayRotation is unavailable at run time;
// use [TryCGDisplayRotation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayRotation(_:)
func CGDisplayRotation(display CGDirectDisplayID) float64 {
	result, callErr := TryCGDisplayRotation(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayScreenSize func(display CGDirectDisplayID) corefoundation.CGSize
var _cGDisplayScreenSizeErr error

// TryCGDisplayScreenSize is like [CGDisplayScreenSize] but returns an error
// instead of panicking if CGDisplayScreenSize is unavailable at run time.
func TryCGDisplayScreenSize(display CGDirectDisplayID) (corefoundation.CGSize, error) {
	if _cGDisplayScreenSize == nil {
		return corefoundation.CGSize{}, symbolCallError("CGDisplayScreenSize", "10.3", _cGDisplayScreenSizeErr)
	}
	return _cGDisplayScreenSize(display), nil
}

// CGDisplayScreenSize returns the width and height of a display in millimeters.
//
// It panics if CGDisplayScreenSize is unavailable at run time;
// use [TryCGDisplayScreenSize] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayScreenSize(_:)
func CGDisplayScreenSize(display CGDirectDisplayID) corefoundation.CGSize {
	result, callErr := TryCGDisplayScreenSize(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplaySerialNumberSymbol uintptr
var _cGDisplaySerialNumberErr error

// TryCGDisplaySerialNumber is like [CGDisplaySerialNumber] but returns an error
// instead of panicking if CGDisplaySerialNumber is unavailable at run time.
func TryCGDisplaySerialNumber(display CGDirectDisplayID) (uint32, error) {
	if _cGDisplaySerialNumberSymbol == 0 {
		return 0, symbolCallError("CGDisplaySerialNumber", "10.2", _cGDisplaySerialNumberErr)
	}
	_r1 := appleffi.Call1(_cGDisplaySerialNumberSymbol, uintptr(display))
	return uint32(_r1), nil
}

// CGDisplaySerialNumber returns the serial number of a display monitor.
//
// It panics if CGDisplaySerialNumber is unavailable at run time;
// use [TryCGDisplaySerialNumber] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplaySerialNumber(_:)
func CGDisplaySerialNumber(display CGDirectDisplayID) uint32 {
	result, callErr := TryCGDisplaySerialNumber(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplaySetDisplayMode func(display CGDirectDisplayID, mode CGDisplayModeRef, options corefoundation.CFDictionaryRef) CGError
var _cGDisplaySetDisplayModeErr error

// TryCGDisplaySetDisplayMode is like [CGDisplaySetDisplayMode] but returns an error
// instead of panicking if CGDisplaySetDisplayMode is unavailable at run time.
func TryCGDisplaySetDisplayMode(display CGDirectDisplayID, mode CGDisplayModeRef, options corefoundation.CFDictionaryRef) (CGError, error) {
	if _cGDisplaySetDisplayMode == nil {
		return *new(CGError), symbolCallError("CGDisplaySetDisplayMode", "10.6", _cGDisplaySetDisplayModeErr)
	}
	return _cGDisplaySetDisplayMode(display, mode, options), nil
}

// CGDisplaySetDisplayMode switches a display to a different mode.
//
// It panics if CGDisplaySetDisplayMode is unavailable at run time;
// use [TryCGDisplaySetDisplayMode] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplaySetDisplayMode(_:_:_:)
func CGDisplaySetDisplayMode(display CGDirectDisplayID, mode CGDisplayModeRef, options corefoundation.CFDictionaryRef) CGError {
	result, callErr := TryCGDisplaySetDisplayMode(display, mode, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplaySetStereoOperationSymbol uintptr
var _cGDisplaySetStereoOperationErr error

// TryCGDisplaySetStereoOperation is like [CGDisplaySetStereoOperation] but returns an error
// instead of panicking if CGDisplaySetStereoOperation is unavailable at run time.
func TryCGDisplaySetStereoOperation(display CGDirectDisplayID, stereo int32, forceBlueLine int32, option CGConfigureOption) (CGError, error) {
	if _cGDisplaySetStereoOperationSymbol == 0 {
		return *new(CGError), symbolCallError("CGDisplaySetStereoOperation", "10.4", _cGDisplaySetStereoOperationErr)
	}
	_r1 := appleffi.Call4(_cGDisplaySetStereoOperationSymbol, uintptr(display), uintptr(stereo), uintptr(forceBlueLine), uintptr(option))
	return CGError(_r1), nil
}

// CGDisplaySetStereoOperation immediately enables or disables stereo operation for a display.
//
// It panics if CGDisplaySetStereoOperation is unavailable at run time;
// use [TryCGDisplaySetStereoOperation] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplaySetStereoOperation(_:_:_:_:)
func CGDisplaySetStereoOperation(display CGDirectDisplayID, stereo int32, forceBlueLine int32, option CGConfigureOption) CGError {
	result, callErr := TryCGDisplaySetStereoOperation(display, stereo, forceBlueLine, option)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayShowCursorSymbol uintptr
var _cGDisplayShowCursorErr error

// TryCGDisplayShowCursor is like [CGDisplayShowCursor] but returns an error
// instead of panicking if CGDisplayShowCursor is unavailable at run time.
func TryCGDisplayShowCursor(display CGDirectDisplayID) (CGError, error) {
	if _cGDisplayShowCursorSymbol == 0 {
		return *new(CGError), symbolCallError("CGDisplayShowCursor", "10.0", _cGDisplayShowCursorErr)
	}
	_r1 := appleffi.Call1(_cGDisplayShowCursorSymbol, uintptr(display))
	return CGError(_r1), nil
}

// CGDisplayShowCursor decrements the hide cursor count, and shows the mouse cursor if the count is `0`.
//
// It panics if CGDisplayShowCursor is unavailable at run time;
// use [TryCGDisplayShowCursor] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayShowCursor(_:)
func CGDisplayShowCursor(display CGDirectDisplayID) CGError {
	result, callErr := TryCGDisplayShowCursor(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayStreamCreate func(display CGDirectDisplayID, outputWidth uintptr, outputHeight uintptr, pixelFormat int32, properties corefoundation.CFDictionaryRef, handler unsafe.Pointer) CGDisplayStreamRef
var _cGDisplayStreamCreateErr error

// TryCGDisplayStreamCreate is like [CGDisplayStreamCreate] but returns an error
// instead of panicking if CGDisplayStreamCreate is unavailable at run time.
func TryCGDisplayStreamCreate(display CGDirectDisplayID, outputWidth uintptr, outputHeight uintptr, pixelFormat int32, properties corefoundation.CFDictionaryRef, handler CGDisplayStreamFrameAvailableHandler) (CGDisplayStreamRef, error) {
	if _cGDisplayStreamCreate == nil {
		return *new(CGDisplayStreamRef), symbolCallError("CGDisplayStreamCreate", "", _cGDisplayStreamCreateErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 CGDisplayStreamFrameStatus, blockArg1 uint64, blockArg2 unsafe.Pointer, blockArg3 *CGDisplayStreamUpdateRef) {
		handler(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cGDisplayStreamCreate(display, outputWidth, outputHeight, pixelFormat, properties, _block0), nil
}

// CGDisplayStreamCreate creates a new display stream to be used with a [CFRunloop].
//
// It panics if CGDisplayStreamCreate is unavailable at run time;
// use [TryCGDisplayStreamCreate] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayStream/init(display:outputWidth:outputHeight:pixelFormat:properties:handler:)
func CGDisplayStreamCreate(display CGDirectDisplayID, outputWidth uintptr, outputHeight uintptr, pixelFormat int32, properties corefoundation.CFDictionaryRef, handler CGDisplayStreamFrameAvailableHandler) CGDisplayStreamRef {
	result, callErr := TryCGDisplayStreamCreate(display, outputWidth, outputHeight, pixelFormat, properties, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayStreamCreateWithDispatchQueue func(display CGDirectDisplayID, outputWidth uintptr, outputHeight uintptr, pixelFormat int32, properties corefoundation.CFDictionaryRef, queue uintptr, handler unsafe.Pointer) CGDisplayStreamRef
var _cGDisplayStreamCreateWithDispatchQueueErr error

// TryCGDisplayStreamCreateWithDispatchQueue is like [CGDisplayStreamCreateWithDispatchQueue] but returns an error
// instead of panicking if CGDisplayStreamCreateWithDispatchQueue is unavailable at run time.
func TryCGDisplayStreamCreateWithDispatchQueue(display CGDirectDisplayID, outputWidth uintptr, outputHeight uintptr, pixelFormat int32, properties corefoundation.CFDictionaryRef, queue dispatch.Queue, handler CGDisplayStreamFrameAvailableHandler) (CGDisplayStreamRef, error) {
	if _cGDisplayStreamCreateWithDispatchQueue == nil {
		return *new(CGDisplayStreamRef), symbolCallError("CGDisplayStreamCreateWithDispatchQueue", "", _cGDisplayStreamCreateWithDispatchQueueErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 CGDisplayStreamFrameStatus, blockArg1 uint64, blockArg2 unsafe.Pointer, blockArg3 *CGDisplayStreamUpdateRef) {
		handler(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _cGDisplayStreamCreateWithDispatchQueue(display, outputWidth, outputHeight, pixelFormat, properties, uintptr(queue.Handle()), _block0), nil
}

// CGDisplayStreamCreateWithDispatchQueue creates a new display stream whose updates are delivered to a dispatch queue.
//
// It panics if CGDisplayStreamCreateWithDispatchQueue is unavailable at run time;
// use [TryCGDisplayStreamCreateWithDispatchQueue] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayStream/init(dispatchQueueDisplay:outputWidth:outputHeight:pixelFormat:properties:queue:handler:)
func CGDisplayStreamCreateWithDispatchQueue(display CGDirectDisplayID, outputWidth uintptr, outputHeight uintptr, pixelFormat int32, properties corefoundation.CFDictionaryRef, queue dispatch.Queue, handler CGDisplayStreamFrameAvailableHandler) CGDisplayStreamRef {
	result, callErr := TryCGDisplayStreamCreateWithDispatchQueue(display, outputWidth, outputHeight, pixelFormat, properties, queue, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayStreamGetRunLoopSource func(displayStream CGDisplayStreamRef) corefoundation.CFRunLoopSourceRef
var _cGDisplayStreamGetRunLoopSourceErr error

// TryCGDisplayStreamGetRunLoopSource is like [CGDisplayStreamGetRunLoopSource] but returns an error
// instead of panicking if CGDisplayStreamGetRunLoopSource is unavailable at run time.
func TryCGDisplayStreamGetRunLoopSource(displayStream CGDisplayStreamRef) (corefoundation.CFRunLoopSourceRef, error) {
	if _cGDisplayStreamGetRunLoopSource == nil {
		return *new(corefoundation.CFRunLoopSourceRef), symbolCallError("CGDisplayStreamGetRunLoopSource", "", _cGDisplayStreamGetRunLoopSourceErr)
	}
	return _cGDisplayStreamGetRunLoopSource(displayStream), nil
}

// CGDisplayStreamGetRunLoopSource gets the run loop source for a display stream.
//
// It panics if CGDisplayStreamGetRunLoopSource is unavailable at run time;
// use [TryCGDisplayStreamGetRunLoopSource] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayStream/runLoopSource
func CGDisplayStreamGetRunLoopSource(displayStream CGDisplayStreamRef) corefoundation.CFRunLoopSourceRef {
	result, callErr := TryCGDisplayStreamGetRunLoopSource(displayStream)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayStreamGetTypeIDSymbol uintptr
var _cGDisplayStreamGetTypeIDErr error

// TryCGDisplayStreamGetTypeID is like [CGDisplayStreamGetTypeID] but returns an error
// instead of panicking if CGDisplayStreamGetTypeID is unavailable at run time.
func TryCGDisplayStreamGetTypeID() (uint, error) {
	if _cGDisplayStreamGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGDisplayStreamGetTypeID", "", _cGDisplayStreamGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGDisplayStreamGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGDisplayStreamGetTypeID returns the type identifier of a Quartz display stream.
//
// It panics if CGDisplayStreamGetTypeID is unavailable at run time;
// use [TryCGDisplayStreamGetTypeID] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayStream/typeID
func CGDisplayStreamGetTypeID() uint {
	result, callErr := TryCGDisplayStreamGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayStreamStart func(displayStream CGDisplayStreamRef) CGError
var _cGDisplayStreamStartErr error

// TryCGDisplayStreamStart is like [CGDisplayStreamStart] but returns an error
// instead of panicking if CGDisplayStreamStart is unavailable at run time.
func TryCGDisplayStreamStart(displayStream CGDisplayStreamRef) (CGError, error) {
	if _cGDisplayStreamStart == nil {
		return *new(CGError), symbolCallError("CGDisplayStreamStart", "", _cGDisplayStreamStartErr)
	}
	return _cGDisplayStreamStart(displayStream), nil
}

// CGDisplayStreamStart tells a stream to start sending updates.
//
// It panics if CGDisplayStreamStart is unavailable at run time;
// use [TryCGDisplayStreamStart] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayStream/start()
func CGDisplayStreamStart(displayStream CGDisplayStreamRef) CGError {
	result, callErr := TryCGDisplayStreamStart(displayStream)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayStreamStop func(displayStream CGDisplayStreamRef) CGError
var _cGDisplayStreamStopErr error

// TryCGDisplayStreamStop is like [CGDisplayStreamStop] but returns an error
// instead of panicking if CGDisplayStreamStop is unavailable at run time.
func TryCGDisplayStreamStop(displayStream CGDisplayStreamRef) (CGError, error) {
	if _cGDisplayStreamStop == nil {
		return *new(CGError), symbolCallError("CGDisplayStreamStop", "", _cGDisplayStreamStopErr)
	}
	return _cGDisplayStreamStop(displayStream), nil
}

// CGDisplayStreamStop tells a stream to stop sending updates.
//
// It panics if CGDisplayStreamStop is unavailable at run time;
// use [TryCGDisplayStreamStop] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayStream/stop()
func CGDisplayStreamStop(displayStream CGDisplayStreamRef) CGError {
	result, callErr := TryCGDisplayStreamStop(displayStream)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayStreamUpdateCreateMergedUpdateSymbol uintptr
var _cGDisplayStreamUpdateCreateMergedUpdateErr error

// TryCGDisplayStreamUpdateCreateMergedUpdate is like [CGDisplayStreamUpdateCreateMergedUpdate] but returns an error
// instead of panicking if CGDisplayStreamUpdateCreateMergedUpdate is unavailable at run time.
func TryCGDisplayStreamUpdateCreateMergedUpdate(firstUpdate CGDisplayStreamUpdateRef, secondUpdate CGDisplayStreamUpdateRef) (CGDisplayStreamUpdateRef, error) {
	if _cGDisplayStreamUpdateCreateMergedUpdateSymbol == 0 {
		return *new(CGDisplayStreamUpdateRef), symbolCallError("CGDisplayStreamUpdateCreateMergedUpdate", "", _cGDisplayStreamUpdateCreateMergedUpdateErr)
	}
	_r1 := appleffi.Call2(_cGDisplayStreamUpdateCreateMergedUpdateSymbol, uintptr(firstUpdate), uintptr(secondUpdate))
	return CGDisplayStreamUpdateRef(_r1), nil
}

// CGDisplayStreamUpdateCreateMergedUpdate combines two updates into a new update that includes the metadata for both source updates.
//
// It panics if CGDisplayStreamUpdateCreateMergedUpdate is unavailable at run time;
// use [TryCGDisplayStreamUpdateCreateMergedUpdate] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayStreamUpdate/init(mergedUpdateFirstUpdate:secondUpdate:)
func CGDisplayStreamUpdateCreateMergedUpdate(firstUpdate CGDisplayStreamUpdateRef, secondUpdate CGDisplayStreamUpdateRef) CGDisplayStreamUpdateRef {
	result, callErr := TryCGDisplayStreamUpdateCreateMergedUpdate(firstUpdate, secondUpdate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayStreamUpdateGetDropCountSymbol uintptr
var _cGDisplayStreamUpdateGetDropCountErr error

// TryCGDisplayStreamUpdateGetDropCount is like [CGDisplayStreamUpdateGetDropCount] but returns an error
// instead of panicking if CGDisplayStreamUpdateGetDropCount is unavailable at run time.
func TryCGDisplayStreamUpdateGetDropCount(updateRef CGDisplayStreamUpdateRef) (uintptr, error) {
	if _cGDisplayStreamUpdateGetDropCountSymbol == 0 {
		return 0, symbolCallError("CGDisplayStreamUpdateGetDropCount", "", _cGDisplayStreamUpdateGetDropCountErr)
	}
	_r1 := appleffi.Call1(_cGDisplayStreamUpdateGetDropCountSymbol, uintptr(updateRef))
	return _r1, nil
}

// CGDisplayStreamUpdateGetDropCount returns the number of frames that have been dropped since the last call to your update handler.
//
// It panics if CGDisplayStreamUpdateGetDropCount is unavailable at run time;
// use [TryCGDisplayStreamUpdateGetDropCount] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayStreamUpdate/dropCount
func CGDisplayStreamUpdateGetDropCount(updateRef CGDisplayStreamUpdateRef) uintptr {
	result, callErr := TryCGDisplayStreamUpdateGetDropCount(updateRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayStreamUpdateGetMovedRectsDeltaSymbol uintptr
var _cGDisplayStreamUpdateGetMovedRectsDeltaErr error

// TryCGDisplayStreamUpdateGetMovedRectsDelta is like [CGDisplayStreamUpdateGetMovedRectsDelta] but returns an error
// instead of panicking if CGDisplayStreamUpdateGetMovedRectsDelta is unavailable at run time.
func TryCGDisplayStreamUpdateGetMovedRectsDelta(updateRef CGDisplayStreamUpdateRef, dx *float64, dy *float64) error {
	if _cGDisplayStreamUpdateGetMovedRectsDeltaSymbol == 0 {
		return symbolCallError("CGDisplayStreamUpdateGetMovedRectsDelta", "", _cGDisplayStreamUpdateGetMovedRectsDeltaErr)
	}
	appleffi.Call3(_cGDisplayStreamUpdateGetMovedRectsDeltaSymbol, uintptr(updateRef), uintptr(unsafe.Pointer(dx)), uintptr(unsafe.Pointer(dy)))
	return nil
}

// CGDisplayStreamUpdateGetMovedRectsDelta return the movement delta values for a single update.
//
// It panics if CGDisplayStreamUpdateGetMovedRectsDelta is unavailable at run time;
// use [TryCGDisplayStreamUpdateGetMovedRectsDelta] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayStreamUpdate/getMovedRectsDelta(dx:dy:)
func CGDisplayStreamUpdateGetMovedRectsDelta(updateRef CGDisplayStreamUpdateRef, dx *float64, dy *float64) {
	if callErr := TryCGDisplayStreamUpdateGetMovedRectsDelta(updateRef, dx, dy); callErr != nil {
		panic(callErr)
	}
}

var _cGDisplayStreamUpdateGetRectsSymbol uintptr
var _cGDisplayStreamUpdateGetRectsErr error

// TryCGDisplayStreamUpdateGetRects is like [CGDisplayStreamUpdateGetRects] but returns an error
// instead of panicking if CGDisplayStreamUpdateGetRects is unavailable at run time.
func TryCGDisplayStreamUpdateGetRects(updateRef CGDisplayStreamUpdateRef, rectType CGDisplayStreamUpdateRectType, rectCount *uintptr) (*corefoundation.CGRect, error) {
	if _cGDisplayStreamUpdateGetRectsSymbol == 0 {
		return nil, symbolCallError("CGDisplayStreamUpdateGetRects", "", _cGDisplayStreamUpdateGetRectsErr)
	}
	_r1 := appleffi.Call3(_cGDisplayStreamUpdateGetRectsSymbol, uintptr(updateRef), uintptr(rectType), uintptr(unsafe.Pointer(rectCount)))
	return *(*(*corefoundation.CGRect))(unsafe.Pointer(&_r1)), nil
}

// CGDisplayStreamUpdateGetRects returns an array of rectangles that describe where the frame has changed since the previous frame.
//
// It panics if CGDisplayStreamUpdateGetRects is unavailable at run time;
// use [TryCGDisplayStreamUpdateGetRects] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayStreamUpdate/getRects(_:rectCount:)
func CGDisplayStreamUpdateGetRects(updateRef CGDisplayStreamUpdateRef, rectType CGDisplayStreamUpdateRectType, rectCount *uintptr) *corefoundation.CGRect {
	result, callErr := TryCGDisplayStreamUpdateGetRects(updateRef, rectType, rectCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayStreamUpdateGetTypeIDSymbol uintptr
var _cGDisplayStreamUpdateGetTypeIDErr error

// TryCGDisplayStreamUpdateGetTypeID is like [CGDisplayStreamUpdateGetTypeID] but returns an error
// instead of panicking if CGDisplayStreamUpdateGetTypeID is unavailable at run time.
func TryCGDisplayStreamUpdateGetTypeID() (uint, error) {
	if _cGDisplayStreamUpdateGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGDisplayStreamUpdateGetTypeID", "", _cGDisplayStreamUpdateGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGDisplayStreamUpdateGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGDisplayStreamUpdateGetTypeID returns the type identifier of a Quartz display stream update.
//
// It panics if CGDisplayStreamUpdateGetTypeID is unavailable at run time;
// use [TryCGDisplayStreamUpdateGetTypeID] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayStreamUpdate/typeID
func CGDisplayStreamUpdateGetTypeID() uint {
	result, callErr := TryCGDisplayStreamUpdateGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayUnitNumberSymbol uintptr
var _cGDisplayUnitNumberErr error

// TryCGDisplayUnitNumber is like [CGDisplayUnitNumber] but returns an error
// instead of panicking if CGDisplayUnitNumber is unavailable at run time.
func TryCGDisplayUnitNumber(display CGDirectDisplayID) (uint32, error) {
	if _cGDisplayUnitNumberSymbol == 0 {
		return 0, symbolCallError("CGDisplayUnitNumber", "10.2", _cGDisplayUnitNumberErr)
	}
	_r1 := appleffi.Call1(_cGDisplayUnitNumberSymbol, uintptr(display))
	return uint32(_r1), nil
}

// CGDisplayUnitNumber returns the logical unit number of a display.
//
// It panics if CGDisplayUnitNumber is unavailable at run time;
// use [TryCGDisplayUnitNumber] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayUnitNumber(_:)
func CGDisplayUnitNumber(display CGDirectDisplayID) uint32 {
	result, callErr := TryCGDisplayUnitNumber(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayUsesOpenGLAccelerationSymbol uintptr
var _cGDisplayUsesOpenGLAccelerationErr error

// TryCGDisplayUsesOpenGLAcceleration is like [CGDisplayUsesOpenGLAcceleration] but returns an error
// instead of panicking if CGDisplayUsesOpenGLAcceleration is unavailable at run time.
func TryCGDisplayUsesOpenGLAcceleration(display CGDirectDisplayID) (int32, error) {
	if _cGDisplayUsesOpenGLAccelerationSymbol == 0 {
		return 0, symbolCallError("CGDisplayUsesOpenGLAcceleration", "10.2", _cGDisplayUsesOpenGLAccelerationErr)
	}
	_r1 := appleffi.Call1(_cGDisplayUsesOpenGLAccelerationSymbol, uintptr(display))
	return int32(_r1), nil
}

// CGDisplayUsesOpenGLAcceleration returns a Boolean value indicating whether Quartz is using OpenGL-based window acceleration (Quartz Extreme) to render in a display.
//
// It panics if CGDisplayUsesOpenGLAcceleration is unavailable at run time;
// use [TryCGDisplayUsesOpenGLAcceleration] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayUsesOpenGLAcceleration(_:)
func CGDisplayUsesOpenGLAcceleration(display CGDirectDisplayID) int32 {
	result, callErr := TryCGDisplayUsesOpenGLAcceleration(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGDisplayVendorNumberSymbol uintptr
var _cGDisplayVendorNumberErr error

// TryCGDisplayVendorNumber is like [CGDisplayVendorNumber] but returns an error
// instead of panicking if CGDisplayVendorNumber is unavailable at run time.
func TryCGDisplayVendorNumber(display CGDirectDisplayID) (uint32, error) {
	if _cGDisplayVendorNumberSymbol == 0 {
		return 0, symbolCallError("CGDisplayVendorNumber", "10.2", _cGDisplayVendorNumberErr)
	}
	_r1 := appleffi.Call1(_cGDisplayVendorNumberSymbol, uintptr(display))
	return uint32(_r1), nil
}

// CGDisplayVendorNumber returns the vendor number of the specified display’s monitor.
//
// It panics if CGDisplayVendorNumber is unavailable at run time;
// use [TryCGDisplayVendorNumber] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGDisplayVendorNumber(_:)
func CGDisplayVendorNumber(display CGDirectDisplayID) uint32 {
	result, callErr := TryCGDisplayVendorNumber(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEXRToneMappingGammaGetDefaultOptionsSymbol uintptr
var _cGEXRToneMappingGammaGetDefaultOptionsErr error

// TryCGEXRToneMappingGammaGetDefaultOptions is like [CGEXRToneMappingGammaGetDefaultOptions] but returns an error
// instead of panicking if CGEXRToneMappingGammaGetDefaultOptions is unavailable at run time.
func TryCGEXRToneMappingGammaGetDefaultOptions() (corefoundation.CFDictionaryRef, error) {
	if _cGEXRToneMappingGammaGetDefaultOptionsSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CGEXRToneMappingGammaGetDefaultOptions", "26.0", _cGEXRToneMappingGammaGetDefaultOptionsErr)
	}
	_r1 := appleffi.Call0(_cGEXRToneMappingGammaGetDefaultOptionsSymbol)
	return corefoundation.CFDictionaryRef(_r1), nil
}

// CGEXRToneMappingGammaGetDefaultOptions.
//
// It panics if CGEXRToneMappingGammaGetDefaultOptions is unavailable at run time;
// use [TryCGEXRToneMappingGammaGetDefaultOptions] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEXRToneMappingGammaGetDefaultOptions
func CGEXRToneMappingGammaGetDefaultOptions() corefoundation.CFDictionaryRef {
	result, callErr := TryCGEXRToneMappingGammaGetDefaultOptions()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGErrorSetCallback func(callback CGErrorCallback)
var _cGErrorSetCallbackErr error

// TryCGErrorSetCallback is like [CGErrorSetCallback] but returns an error
// instead of panicking if CGErrorSetCallback is unavailable at run time.
func TryCGErrorSetCallback(callback CGErrorCallback) error {
	if _cGErrorSetCallback == nil {
		return symbolCallError("CGErrorSetCallback", "", _cGErrorSetCallbackErr)
	}
	_cGErrorSetCallback(callback)
	return nil
}

// CGErrorSetCallback.
//
// It panics if CGErrorSetCallback is unavailable at run time;
// use [TryCGErrorSetCallback] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGErrorSetCallback(_:)
func CGErrorSetCallback(callback CGErrorCallback) {
	if callErr := TryCGErrorSetCallback(callback); callErr != nil {
		panic(callErr)
	}
}

var _cGEventCreate func(source CGEventSourceRef) CGEventRef
var _cGEventCreateErr error

// TryCGEventCreate is like [CGEventCreate] but returns an error
// instead of panicking if CGEventCreate is unavailable at run time.
func TryCGEventCreate(source CGEventSourceRef) (CGEventRef, error) {
	if _cGEventCreate == nil {
		return *new(CGEventRef), symbolCallError("CGEventCreate", "10.4", _cGEventCreateErr)
	}
	return _cGEventCreate(source), nil
}

// CGEventCreate returns a new Quartz event.
//
// It panics if CGEventCreate is unavailable at run time;
// use [TryCGEventCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/init(source:)
func CGEventCreate(source CGEventSourceRef) CGEventRef {
	result, callErr := TryCGEventCreate(source)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventCreateCopy func(event CGEventRef) CGEventRef
var _cGEventCreateCopyErr error

// TryCGEventCreateCopy is like [CGEventCreateCopy] but returns an error
// instead of panicking if CGEventCreateCopy is unavailable at run time.
func TryCGEventCreateCopy(event CGEventRef) (CGEventRef, error) {
	if _cGEventCreateCopy == nil {
		return *new(CGEventRef), symbolCallError("CGEventCreateCopy", "10.4", _cGEventCreateCopyErr)
	}
	return _cGEventCreateCopy(event), nil
}

// CGEventCreateCopy returns a copy of an existing Quartz event.
//
// It panics if CGEventCreateCopy is unavailable at run time;
// use [TryCGEventCreateCopy] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/copy()
func CGEventCreateCopy(event CGEventRef) CGEventRef {
	result, callErr := TryCGEventCreateCopy(event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventCreateData func(allocator corefoundation.CFAllocatorRef, event CGEventRef) corefoundation.CFDataRef
var _cGEventCreateDataErr error

// TryCGEventCreateData is like [CGEventCreateData] but returns an error
// instead of panicking if CGEventCreateData is unavailable at run time.
func TryCGEventCreateData(allocator corefoundation.CFAllocatorRef, event CGEventRef) (corefoundation.CFDataRef, error) {
	if _cGEventCreateData == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("CGEventCreateData", "10.4", _cGEventCreateDataErr)
	}
	return _cGEventCreateData(allocator, event), nil
}

// CGEventCreateData returns a flattened data representation of a Quartz event.
//
// It panics if CGEventCreateData is unavailable at run time;
// use [TryCGEventCreateData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventCreateData
func CGEventCreateData(allocator corefoundation.CFAllocatorRef, event CGEventRef) corefoundation.CFDataRef {
	result, callErr := TryCGEventCreateData(allocator, event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventCreateFromData func(allocator corefoundation.CFAllocatorRef, data corefoundation.CFDataRef) CGEventRef
var _cGEventCreateFromDataErr error

// TryCGEventCreateFromData is like [CGEventCreateFromData] but returns an error
// instead of panicking if CGEventCreateFromData is unavailable at run time.
func TryCGEventCreateFromData(allocator corefoundation.CFAllocatorRef, data corefoundation.CFDataRef) (CGEventRef, error) {
	if _cGEventCreateFromData == nil {
		return *new(CGEventRef), symbolCallError("CGEventCreateFromData", "10.4", _cGEventCreateFromDataErr)
	}
	return _cGEventCreateFromData(allocator, data), nil
}

// CGEventCreateFromData returns a Quartz event created from a flattened data representation of the event.
//
// It panics if CGEventCreateFromData is unavailable at run time;
// use [TryCGEventCreateFromData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/init(withDataAllocator:data:)
func CGEventCreateFromData(allocator corefoundation.CFAllocatorRef, data corefoundation.CFDataRef) CGEventRef {
	result, callErr := TryCGEventCreateFromData(allocator, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventCreateKeyboardEvent func(source CGEventSourceRef, virtualKey CGKeyCode, keyDown bool) CGEventRef
var _cGEventCreateKeyboardEventErr error

// TryCGEventCreateKeyboardEvent is like [CGEventCreateKeyboardEvent] but returns an error
// instead of panicking if CGEventCreateKeyboardEvent is unavailable at run time.
func TryCGEventCreateKeyboardEvent(source CGEventSourceRef, virtualKey CGKeyCode, keyDown bool) (CGEventRef, error) {
	if _cGEventCreateKeyboardEvent == nil {
		return *new(CGEventRef), symbolCallError("CGEventCreateKeyboardEvent", "10.4", _cGEventCreateKeyboardEventErr)
	}
	return _cGEventCreateKeyboardEvent(source, virtualKey, keyDown), nil
}

// CGEventCreateKeyboardEvent returns a new Quartz keyboard event.
//
// It panics if CGEventCreateKeyboardEvent is unavailable at run time;
// use [TryCGEventCreateKeyboardEvent] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/init(keyboardEventSource:virtualKey:keyDown:)
func CGEventCreateKeyboardEvent(source CGEventSourceRef, virtualKey CGKeyCode, keyDown bool) CGEventRef {
	result, callErr := TryCGEventCreateKeyboardEvent(source, virtualKey, keyDown)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventCreateMouseEvent func(source CGEventSourceRef, mouseType CGEventType, mouseCursorPosition corefoundation.CGPoint, mouseButton CGMouseButton) CGEventRef
var _cGEventCreateMouseEventErr error

// TryCGEventCreateMouseEvent is like [CGEventCreateMouseEvent] but returns an error
// instead of panicking if CGEventCreateMouseEvent is unavailable at run time.
func TryCGEventCreateMouseEvent(source CGEventSourceRef, mouseType CGEventType, mouseCursorPosition corefoundation.CGPoint, mouseButton CGMouseButton) (CGEventRef, error) {
	if _cGEventCreateMouseEvent == nil {
		return *new(CGEventRef), symbolCallError("CGEventCreateMouseEvent", "10.4", _cGEventCreateMouseEventErr)
	}
	return _cGEventCreateMouseEvent(source, mouseType, mouseCursorPosition, mouseButton), nil
}

// CGEventCreateMouseEvent returns a new Quartz mouse event.
//
// It panics if CGEventCreateMouseEvent is unavailable at run time;
// use [TryCGEventCreateMouseEvent] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/init(mouseEventSource:mouseType:mouseCursorPosition:mouseButton:)
func CGEventCreateMouseEvent(source CGEventSourceRef, mouseType CGEventType, mouseCursorPosition corefoundation.CGPoint, mouseButton CGMouseButton) CGEventRef {
	result, callErr := TryCGEventCreateMouseEvent(source, mouseType, mouseCursorPosition, mouseButton)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventCreateScrollWheelEvent func(source CGEventSourceRef, units CGScrollEventUnit, wheelCount uint32, wheel1 int32) CGEventRef
var _cGEventCreateScrollWheelEventErr error

// TryCGEventCreateScrollWheelEvent is like [CGEventCreateScrollWheelEvent] but returns an error
// instead of panicking if CGEventCreateScrollWheelEvent is unavailable at run time.
func TryCGEventCreateScrollWheelEvent(source CGEventSourceRef, units CGScrollEventUnit, wheelCount uint32, wheel1 int32) (CGEventRef, error) {
	if _cGEventCreateScrollWheelEvent == nil {
		return *new(CGEventRef), symbolCallError("CGEventCreateScrollWheelEvent", "10.5", _cGEventCreateScrollWheelEventErr)
	}
	return _cGEventCreateScrollWheelEvent(source, units, wheelCount, wheel1), nil
}

// CGEventCreateScrollWheelEvent returns a new Quartz scrolling event.
//
// It panics if CGEventCreateScrollWheelEvent is unavailable at run time;
// use [TryCGEventCreateScrollWheelEvent] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventCreateScrollWheelEvent
func CGEventCreateScrollWheelEvent(source CGEventSourceRef, units CGScrollEventUnit, wheelCount uint32, wheel1 int32) CGEventRef {
	result, callErr := TryCGEventCreateScrollWheelEvent(source, units, wheelCount, wheel1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventCreateScrollWheelEvent2 func(source CGEventSourceRef, units CGScrollEventUnit, wheelCount uint32, wheel1 int32, wheel2 int32, wheel3 int32) CGEventRef
var _cGEventCreateScrollWheelEvent2Err error

// TryCGEventCreateScrollWheelEvent2 is like [CGEventCreateScrollWheelEvent2] but returns an error
// instead of panicking if CGEventCreateScrollWheelEvent2 is unavailable at run time.
func TryCGEventCreateScrollWheelEvent2(source CGEventSourceRef, units CGScrollEventUnit, wheelCount uint32, wheel1 int32, wheel2 int32, wheel3 int32) (CGEventRef, error) {
	if _cGEventCreateScrollWheelEvent2 == nil {
		return *new(CGEventRef), symbolCallError("CGEventCreateScrollWheelEvent2", "10.13", _cGEventCreateScrollWheelEvent2Err)
	}
	return _cGEventCreateScrollWheelEvent2(source, units, wheelCount, wheel1, wheel2, wheel3), nil
}

// CGEventCreateScrollWheelEvent2.
//
// It panics if CGEventCreateScrollWheelEvent2 is unavailable at run time;
// use [TryCGEventCreateScrollWheelEvent2] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/init(scrollWheelEvent2Source:units:wheelCount:wheel1:wheel2:wheel3:)
func CGEventCreateScrollWheelEvent2(source CGEventSourceRef, units CGScrollEventUnit, wheelCount uint32, wheel1 int32, wheel2 int32, wheel3 int32) CGEventRef {
	result, callErr := TryCGEventCreateScrollWheelEvent2(source, units, wheelCount, wheel1, wheel2, wheel3)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventCreateSourceFromEvent func(event CGEventRef) CGEventSourceRef
var _cGEventCreateSourceFromEventErr error

// TryCGEventCreateSourceFromEvent is like [CGEventCreateSourceFromEvent] but returns an error
// instead of panicking if CGEventCreateSourceFromEvent is unavailable at run time.
func TryCGEventCreateSourceFromEvent(event CGEventRef) (CGEventSourceRef, error) {
	if _cGEventCreateSourceFromEvent == nil {
		return *new(CGEventSourceRef), symbolCallError("CGEventCreateSourceFromEvent", "10.4", _cGEventCreateSourceFromEventErr)
	}
	return _cGEventCreateSourceFromEvent(event), nil
}

// CGEventCreateSourceFromEvent returns a Quartz event source created from an existing Quartz event.
//
// It panics if CGEventCreateSourceFromEvent is unavailable at run time;
// use [TryCGEventCreateSourceFromEvent] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/init(event:)
func CGEventCreateSourceFromEvent(event CGEventRef) CGEventSourceRef {
	result, callErr := TryCGEventCreateSourceFromEvent(event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventGetDoubleValueField func(event CGEventRef, field CGEventField) float64
var _cGEventGetDoubleValueFieldErr error

// TryCGEventGetDoubleValueField is like [CGEventGetDoubleValueField] but returns an error
// instead of panicking if CGEventGetDoubleValueField is unavailable at run time.
func TryCGEventGetDoubleValueField(event CGEventRef, field CGEventField) (float64, error) {
	if _cGEventGetDoubleValueField == nil {
		return 0.0, symbolCallError("CGEventGetDoubleValueField", "10.4", _cGEventGetDoubleValueFieldErr)
	}
	return _cGEventGetDoubleValueField(event, field), nil
}

// CGEventGetDoubleValueField returns the floating-point value of a field in a Quartz event.
//
// It panics if CGEventGetDoubleValueField is unavailable at run time;
// use [TryCGEventGetDoubleValueField] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/getDoubleValueField(_:)
func CGEventGetDoubleValueField(event CGEventRef, field CGEventField) float64 {
	result, callErr := TryCGEventGetDoubleValueField(event, field)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventGetFlags func(event CGEventRef) CGEventFlags
var _cGEventGetFlagsErr error

// TryCGEventGetFlags is like [CGEventGetFlags] but returns an error
// instead of panicking if CGEventGetFlags is unavailable at run time.
func TryCGEventGetFlags(event CGEventRef) (CGEventFlags, error) {
	if _cGEventGetFlags == nil {
		return *new(CGEventFlags), symbolCallError("CGEventGetFlags", "10.4", _cGEventGetFlagsErr)
	}
	return _cGEventGetFlags(event), nil
}

// CGEventGetFlags returns the event flags of a Quartz event.
//
// It panics if CGEventGetFlags is unavailable at run time;
// use [TryCGEventGetFlags] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/flags
func CGEventGetFlags(event CGEventRef) CGEventFlags {
	result, callErr := TryCGEventGetFlags(event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventGetIntegerValueField func(event CGEventRef, field CGEventField) int64
var _cGEventGetIntegerValueFieldErr error

// TryCGEventGetIntegerValueField is like [CGEventGetIntegerValueField] but returns an error
// instead of panicking if CGEventGetIntegerValueField is unavailable at run time.
func TryCGEventGetIntegerValueField(event CGEventRef, field CGEventField) (int64, error) {
	if _cGEventGetIntegerValueField == nil {
		return 0, symbolCallError("CGEventGetIntegerValueField", "10.4", _cGEventGetIntegerValueFieldErr)
	}
	return _cGEventGetIntegerValueField(event, field), nil
}

// CGEventGetIntegerValueField returns the integer value of a field in a Quartz event.
//
// It panics if CGEventGetIntegerValueField is unavailable at run time;
// use [TryCGEventGetIntegerValueField] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/getIntegerValueField(_:)
func CGEventGetIntegerValueField(event CGEventRef, field CGEventField) int64 {
	result, callErr := TryCGEventGetIntegerValueField(event, field)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventGetLocation func(event CGEventRef) corefoundation.CGPoint
var _cGEventGetLocationErr error

// TryCGEventGetLocation is like [CGEventGetLocation] but returns an error
// instead of panicking if CGEventGetLocation is unavailable at run time.
func TryCGEventGetLocation(event CGEventRef) (corefoundation.CGPoint, error) {
	if _cGEventGetLocation == nil {
		return corefoundation.CGPoint{}, symbolCallError("CGEventGetLocation", "10.4", _cGEventGetLocationErr)
	}
	return _cGEventGetLocation(event), nil
}

// CGEventGetLocation returns the location of a Quartz mouse event.
//
// It panics if CGEventGetLocation is unavailable at run time;
// use [TryCGEventGetLocation] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/location
func CGEventGetLocation(event CGEventRef) corefoundation.CGPoint {
	result, callErr := TryCGEventGetLocation(event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventGetTimestamp func(event CGEventRef) CGEventTimestamp
var _cGEventGetTimestampErr error

// TryCGEventGetTimestamp is like [CGEventGetTimestamp] but returns an error
// instead of panicking if CGEventGetTimestamp is unavailable at run time.
func TryCGEventGetTimestamp(event CGEventRef) (CGEventTimestamp, error) {
	if _cGEventGetTimestamp == nil {
		return *new(CGEventTimestamp), symbolCallError("CGEventGetTimestamp", "10.4", _cGEventGetTimestampErr)
	}
	return _cGEventGetTimestamp(event), nil
}

// CGEventGetTimestamp returns the timestamp of a Quartz event.
//
// It panics if CGEventGetTimestamp is unavailable at run time;
// use [TryCGEventGetTimestamp] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/timestamp
func CGEventGetTimestamp(event CGEventRef) CGEventTimestamp {
	result, callErr := TryCGEventGetTimestamp(event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventGetType func(event CGEventRef) CGEventType
var _cGEventGetTypeErr error

// TryCGEventGetType is like [CGEventGetType] but returns an error
// instead of panicking if CGEventGetType is unavailable at run time.
func TryCGEventGetType(event CGEventRef) (CGEventType, error) {
	if _cGEventGetType == nil {
		return *new(CGEventType), symbolCallError("CGEventGetType", "10.4", _cGEventGetTypeErr)
	}
	return _cGEventGetType(event), nil
}

// CGEventGetType returns the event type of a Quartz event (left mouse down, for example).
//
// It panics if CGEventGetType is unavailable at run time;
// use [TryCGEventGetType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/type
func CGEventGetType(event CGEventRef) CGEventType {
	result, callErr := TryCGEventGetType(event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventGetTypeIDSymbol uintptr
var _cGEventGetTypeIDErr error

// TryCGEventGetTypeID is like [CGEventGetTypeID] but returns an error
// instead of panicking if CGEventGetTypeID is unavailable at run time.
func TryCGEventGetTypeID() (uint, error) {
	if _cGEventGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGEventGetTypeID", "10.4", _cGEventGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGEventGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGEventGetTypeID returns the type identifier for the opaque type [CGEventRef].
//
// It panics if CGEventGetTypeID is unavailable at run time;
// use [TryCGEventGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/typeID
func CGEventGetTypeID() uint {
	result, callErr := TryCGEventGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventGetUnflippedLocation func(event CGEventRef) corefoundation.CGPoint
var _cGEventGetUnflippedLocationErr error

// TryCGEventGetUnflippedLocation is like [CGEventGetUnflippedLocation] but returns an error
// instead of panicking if CGEventGetUnflippedLocation is unavailable at run time.
func TryCGEventGetUnflippedLocation(event CGEventRef) (corefoundation.CGPoint, error) {
	if _cGEventGetUnflippedLocation == nil {
		return corefoundation.CGPoint{}, symbolCallError("CGEventGetUnflippedLocation", "10.5", _cGEventGetUnflippedLocationErr)
	}
	return _cGEventGetUnflippedLocation(event), nil
}

// CGEventGetUnflippedLocation returns the location of a Quartz mouse event.
//
// It panics if CGEventGetUnflippedLocation is unavailable at run time;
// use [TryCGEventGetUnflippedLocation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/unflippedLocation
func CGEventGetUnflippedLocation(event CGEventRef) corefoundation.CGPoint {
	result, callErr := TryCGEventGetUnflippedLocation(event)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventKeyboardGetUnicodeString func(event CGEventRef, maxStringLength uint, actualStringLength *uint, unicodeString *uint16)
var _cGEventKeyboardGetUnicodeStringErr error

// TryCGEventKeyboardGetUnicodeString is like [CGEventKeyboardGetUnicodeString] but returns an error
// instead of panicking if CGEventKeyboardGetUnicodeString is unavailable at run time.
func TryCGEventKeyboardGetUnicodeString(event CGEventRef, maxStringLength uint, actualStringLength *uint, unicodeString *uint16) error {
	if _cGEventKeyboardGetUnicodeString == nil {
		return symbolCallError("CGEventKeyboardGetUnicodeString", "10.4", _cGEventKeyboardGetUnicodeStringErr)
	}
	_cGEventKeyboardGetUnicodeString(event, maxStringLength, actualStringLength, unicodeString)
	return nil
}

// CGEventKeyboardGetUnicodeString returns the Unicode string associated with a Quartz keyboard event.
//
// It panics if CGEventKeyboardGetUnicodeString is unavailable at run time;
// use [TryCGEventKeyboardGetUnicodeString] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/keyboardGetUnicodeString(maxStringLength:actualStringLength:unicodeString:)
func CGEventKeyboardGetUnicodeString(event CGEventRef, maxStringLength uint, actualStringLength *uint, unicodeString *uint16) {
	if callErr := TryCGEventKeyboardGetUnicodeString(event, maxStringLength, actualStringLength, unicodeString); callErr != nil {
		panic(callErr)
	}
}

var _cGEventKeyboardSetUnicodeString func(event CGEventRef, stringLength uint, unicodeString *uint16)
var _cGEventKeyboardSetUnicodeStringErr error

// TryCGEventKeyboardSetUnicodeString is like [CGEventKeyboardSetUnicodeString] but returns an error
// instead of panicking if CGEventKeyboardSetUnicodeString is unavailable at run time.
func TryCGEventKeyboardSetUnicodeString(event CGEventRef, stringLength uint, unicodeString *uint16) error {
	if _cGEventKeyboardSetUnicodeString == nil {
		return symbolCallError("CGEventKeyboardSetUnicodeString", "10.4", _cGEventKeyboardSetUnicodeStringErr)
	}
	_cGEventKeyboardSetUnicodeString(event, stringLength, unicodeString)
	return nil
}

// CGEventKeyboardSetUnicodeString sets the Unicode string associated with a Quartz keyboard event.
//
// It panics if CGEventKeyboardSetUnicodeString is unavailable at run time;
// use [TryCGEventKeyboardSetUnicodeString] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/keyboardSetUnicodeString(stringLength:unicodeString:)
func CGEventKeyboardSetUnicodeString(event CGEventRef, stringLength uint, unicodeString *uint16) {
	if callErr := TryCGEventKeyboardSetUnicodeString(event, stringLength, unicodeString); callErr != nil {
		panic(callErr)
	}
}

var _cGEventPost func(tap CGEventTapLocation, event CGEventRef)
var _cGEventPostErr error

// TryCGEventPost is like [CGEventPost] but returns an error
// instead of panicking if CGEventPost is unavailable at run time.
func TryCGEventPost(tap CGEventTapLocation, event CGEventRef) error {
	if _cGEventPost == nil {
		return symbolCallError("CGEventPost", "10.4", _cGEventPostErr)
	}
	_cGEventPost(tap, event)
	return nil
}

// CGEventPost posts a Quartz event into the event stream at a specified location.
//
// It panics if CGEventPost is unavailable at run time;
// use [TryCGEventPost] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/post(tap:)
func CGEventPost(tap CGEventTapLocation, event CGEventRef) {
	if callErr := TryCGEventPost(tap, event); callErr != nil {
		panic(callErr)
	}
}

var _cGEventPostToPSN func(processSerialNumber unsafe.Pointer, event CGEventRef)
var _cGEventPostToPSNErr error

// TryCGEventPostToPSN is like [CGEventPostToPSN] but returns an error
// instead of panicking if CGEventPostToPSN is unavailable at run time.
func TryCGEventPostToPSN(processSerialNumber unsafe.Pointer, event CGEventRef) error {
	if _cGEventPostToPSN == nil {
		return symbolCallError("CGEventPostToPSN", "10.4", _cGEventPostToPSNErr)
	}
	_cGEventPostToPSN(processSerialNumber, event)
	return nil
}

// CGEventPostToPSN posts a Quartz event into the event stream for a specific application.
//
// It panics if CGEventPostToPSN is unavailable at run time;
// use [TryCGEventPostToPSN] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/postToPSN(processSerialNumber:)
func CGEventPostToPSN(processSerialNumber unsafe.Pointer, event CGEventRef) {
	if callErr := TryCGEventPostToPSN(processSerialNumber, event); callErr != nil {
		panic(callErr)
	}
}

var _cGEventPostToPid func(pid int32, event CGEventRef)
var _cGEventPostToPidErr error

// TryCGEventPostToPid is like [CGEventPostToPid] but returns an error
// instead of panicking if CGEventPostToPid is unavailable at run time.
func TryCGEventPostToPid(pid int32, event CGEventRef) error {
	if _cGEventPostToPid == nil {
		return symbolCallError("CGEventPostToPid", "10.11", _cGEventPostToPidErr)
	}
	_cGEventPostToPid(pid, event)
	return nil
}

// CGEventPostToPid.
//
// It panics if CGEventPostToPid is unavailable at run time;
// use [TryCGEventPostToPid] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/postToPid(_:)
func CGEventPostToPid(pid int32, event CGEventRef) {
	if callErr := TryCGEventPostToPid(pid, event); callErr != nil {
		panic(callErr)
	}
}

var _cGEventSetDoubleValueField func(event CGEventRef, field CGEventField, value float64)
var _cGEventSetDoubleValueFieldErr error

// TryCGEventSetDoubleValueField is like [CGEventSetDoubleValueField] but returns an error
// instead of panicking if CGEventSetDoubleValueField is unavailable at run time.
func TryCGEventSetDoubleValueField(event CGEventRef, field CGEventField, value float64) error {
	if _cGEventSetDoubleValueField == nil {
		return symbolCallError("CGEventSetDoubleValueField", "10.4", _cGEventSetDoubleValueFieldErr)
	}
	_cGEventSetDoubleValueField(event, field, value)
	return nil
}

// CGEventSetDoubleValueField sets the floating-point value of a field in a Quartz event.
//
// It panics if CGEventSetDoubleValueField is unavailable at run time;
// use [TryCGEventSetDoubleValueField] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/setDoubleValueField(_:value:)
func CGEventSetDoubleValueField(event CGEventRef, field CGEventField, value float64) {
	if callErr := TryCGEventSetDoubleValueField(event, field, value); callErr != nil {
		panic(callErr)
	}
}

var _cGEventSetFlags func(event CGEventRef, flags CGEventFlags)
var _cGEventSetFlagsErr error

// TryCGEventSetFlags is like [CGEventSetFlags] but returns an error
// instead of panicking if CGEventSetFlags is unavailable at run time.
func TryCGEventSetFlags(event CGEventRef, flags CGEventFlags) error {
	if _cGEventSetFlags == nil {
		return symbolCallError("CGEventSetFlags", "10.4", _cGEventSetFlagsErr)
	}
	_cGEventSetFlags(event, flags)
	return nil
}

// CGEventSetFlags sets the event flags of a Quartz event.
//
// It panics if CGEventSetFlags is unavailable at run time;
// use [TryCGEventSetFlags] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSetFlags
func CGEventSetFlags(event CGEventRef, flags CGEventFlags) {
	if callErr := TryCGEventSetFlags(event, flags); callErr != nil {
		panic(callErr)
	}
}

var _cGEventSetIntegerValueField func(event CGEventRef, field CGEventField, value int64)
var _cGEventSetIntegerValueFieldErr error

// TryCGEventSetIntegerValueField is like [CGEventSetIntegerValueField] but returns an error
// instead of panicking if CGEventSetIntegerValueField is unavailable at run time.
func TryCGEventSetIntegerValueField(event CGEventRef, field CGEventField, value int64) error {
	if _cGEventSetIntegerValueField == nil {
		return symbolCallError("CGEventSetIntegerValueField", "10.4", _cGEventSetIntegerValueFieldErr)
	}
	_cGEventSetIntegerValueField(event, field, value)
	return nil
}

// CGEventSetIntegerValueField sets the integer value of a field in a Quartz event.
//
// It panics if CGEventSetIntegerValueField is unavailable at run time;
// use [TryCGEventSetIntegerValueField] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/setIntegerValueField(_:value:)
func CGEventSetIntegerValueField(event CGEventRef, field CGEventField, value int64) {
	if callErr := TryCGEventSetIntegerValueField(event, field, value); callErr != nil {
		panic(callErr)
	}
}

var _cGEventSetLocation func(event CGEventRef, location corefoundation.CGPoint)
var _cGEventSetLocationErr error

// TryCGEventSetLocation is like [CGEventSetLocation] but returns an error
// instead of panicking if CGEventSetLocation is unavailable at run time.
func TryCGEventSetLocation(event CGEventRef, location corefoundation.CGPoint) error {
	if _cGEventSetLocation == nil {
		return symbolCallError("CGEventSetLocation", "10.4", _cGEventSetLocationErr)
	}
	_cGEventSetLocation(event, location)
	return nil
}

// CGEventSetLocation sets the location of a Quartz mouse event.
//
// It panics if CGEventSetLocation is unavailable at run time;
// use [TryCGEventSetLocation] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSetLocation
func CGEventSetLocation(event CGEventRef, location corefoundation.CGPoint) {
	if callErr := TryCGEventSetLocation(event, location); callErr != nil {
		panic(callErr)
	}
}

var _cGEventSetSource func(event CGEventRef, source CGEventSourceRef)
var _cGEventSetSourceErr error

// TryCGEventSetSource is like [CGEventSetSource] but returns an error
// instead of panicking if CGEventSetSource is unavailable at run time.
func TryCGEventSetSource(event CGEventRef, source CGEventSourceRef) error {
	if _cGEventSetSource == nil {
		return symbolCallError("CGEventSetSource", "10.4", _cGEventSetSourceErr)
	}
	_cGEventSetSource(event, source)
	return nil
}

// CGEventSetSource sets the event source of a Quartz event.
//
// It panics if CGEventSetSource is unavailable at run time;
// use [TryCGEventSetSource] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/setSource(_:)
func CGEventSetSource(event CGEventRef, source CGEventSourceRef) {
	if callErr := TryCGEventSetSource(event, source); callErr != nil {
		panic(callErr)
	}
}

var _cGEventSetTimestamp func(event CGEventRef, timestamp CGEventTimestamp)
var _cGEventSetTimestampErr error

// TryCGEventSetTimestamp is like [CGEventSetTimestamp] but returns an error
// instead of panicking if CGEventSetTimestamp is unavailable at run time.
func TryCGEventSetTimestamp(event CGEventRef, timestamp CGEventTimestamp) error {
	if _cGEventSetTimestamp == nil {
		return symbolCallError("CGEventSetTimestamp", "10.4", _cGEventSetTimestampErr)
	}
	_cGEventSetTimestamp(event, timestamp)
	return nil
}

// CGEventSetTimestamp sets the timestamp of a Quartz event.
//
// It panics if CGEventSetTimestamp is unavailable at run time;
// use [TryCGEventSetTimestamp] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSetTimestamp
func CGEventSetTimestamp(event CGEventRef, timestamp CGEventTimestamp) {
	if callErr := TryCGEventSetTimestamp(event, timestamp); callErr != nil {
		panic(callErr)
	}
}

var _cGEventSetType func(event CGEventRef, type_ CGEventType)
var _cGEventSetTypeErr error

// TryCGEventSetType is like [CGEventSetType] but returns an error
// instead of panicking if CGEventSetType is unavailable at run time.
func TryCGEventSetType(event CGEventRef, type_ CGEventType) error {
	if _cGEventSetType == nil {
		return symbolCallError("CGEventSetType", "10.4", _cGEventSetTypeErr)
	}
	_cGEventSetType(event, type_)
	return nil
}

// CGEventSetType sets the event type of a Quartz event (left mouse down, for example).
//
// It panics if CGEventSetType is unavailable at run time;
// use [TryCGEventSetType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSetType
func CGEventSetType(event CGEventRef, type_ CGEventType) {
	if callErr := TryCGEventSetType(event, type_); callErr != nil {
		panic(callErr)
	}
}

var _cGEventSourceButtonStateSymbol uintptr
var _cGEventSourceButtonStateErr error

// TryCGEventSourceButtonState is like [CGEventSourceButtonState] but returns an error
// instead of panicking if CGEventSourceButtonState is unavailable at run time.
func TryCGEventSourceButtonState(stateID CGEventSourceStateID, button CGMouseButton) (bool, error) {
	if _cGEventSourceButtonStateSymbol == 0 {
		return false, symbolCallError("CGEventSourceButtonState", "10.4", _cGEventSourceButtonStateErr)
	}
	_r1 := appleffi.Call2(_cGEventSourceButtonStateSymbol, uintptr(stateID), uintptr(button))
	return byte(_r1) != 0, nil
}

// CGEventSourceButtonState returns a Boolean value indicating the current button state of a Quartz event source.
//
// It panics if CGEventSourceButtonState is unavailable at run time;
// use [TryCGEventSourceButtonState] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/buttonState(_:button:)
func CGEventSourceButtonState(stateID CGEventSourceStateID, button CGMouseButton) bool {
	result, callErr := TryCGEventSourceButtonState(stateID, button)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceCounterForEventTypeSymbol uintptr
var _cGEventSourceCounterForEventTypeErr error

// TryCGEventSourceCounterForEventType is like [CGEventSourceCounterForEventType] but returns an error
// instead of panicking if CGEventSourceCounterForEventType is unavailable at run time.
func TryCGEventSourceCounterForEventType(stateID CGEventSourceStateID, eventType CGEventType) (uint32, error) {
	if _cGEventSourceCounterForEventTypeSymbol == 0 {
		return 0, symbolCallError("CGEventSourceCounterForEventType", "10.4", _cGEventSourceCounterForEventTypeErr)
	}
	_r1 := appleffi.Call2(_cGEventSourceCounterForEventTypeSymbol, uintptr(stateID), uintptr(eventType))
	return uint32(_r1), nil
}

// CGEventSourceCounterForEventType returns a count of events of a given type seen since the window server started.
//
// It panics if CGEventSourceCounterForEventType is unavailable at run time;
// use [TryCGEventSourceCounterForEventType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/counterForEventType(_:eventType:)
func CGEventSourceCounterForEventType(stateID CGEventSourceStateID, eventType CGEventType) uint32 {
	result, callErr := TryCGEventSourceCounterForEventType(stateID, eventType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceCreate func(stateID CGEventSourceStateID) CGEventSourceRef
var _cGEventSourceCreateErr error

// TryCGEventSourceCreate is like [CGEventSourceCreate] but returns an error
// instead of panicking if CGEventSourceCreate is unavailable at run time.
func TryCGEventSourceCreate(stateID CGEventSourceStateID) (CGEventSourceRef, error) {
	if _cGEventSourceCreate == nil {
		return *new(CGEventSourceRef), symbolCallError("CGEventSourceCreate", "10.4", _cGEventSourceCreateErr)
	}
	return _cGEventSourceCreate(stateID), nil
}

// CGEventSourceCreate returns a Quartz event source created with a specified source state.
//
// It panics if CGEventSourceCreate is unavailable at run time;
// use [TryCGEventSourceCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/init(stateID:)
func CGEventSourceCreate(stateID CGEventSourceStateID) CGEventSourceRef {
	result, callErr := TryCGEventSourceCreate(stateID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceFlagsStateSymbol uintptr
var _cGEventSourceFlagsStateErr error

// TryCGEventSourceFlagsState is like [CGEventSourceFlagsState] but returns an error
// instead of panicking if CGEventSourceFlagsState is unavailable at run time.
func TryCGEventSourceFlagsState(stateID CGEventSourceStateID) (CGEventFlags, error) {
	if _cGEventSourceFlagsStateSymbol == 0 {
		return *new(CGEventFlags), symbolCallError("CGEventSourceFlagsState", "10.4", _cGEventSourceFlagsStateErr)
	}
	_r1 := appleffi.Call1(_cGEventSourceFlagsStateSymbol, uintptr(stateID))
	return CGEventFlags(_r1), nil
}

// CGEventSourceFlagsState returns the current flags of a Quartz event source.
//
// It panics if CGEventSourceFlagsState is unavailable at run time;
// use [TryCGEventSourceFlagsState] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/flagsState(_:)
func CGEventSourceFlagsState(stateID CGEventSourceStateID) CGEventFlags {
	result, callErr := TryCGEventSourceFlagsState(stateID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceGetKeyboardType func(source CGEventSourceRef) CGEventSourceKeyboardType
var _cGEventSourceGetKeyboardTypeErr error

// TryCGEventSourceGetKeyboardType is like [CGEventSourceGetKeyboardType] but returns an error
// instead of panicking if CGEventSourceGetKeyboardType is unavailable at run time.
func TryCGEventSourceGetKeyboardType(source CGEventSourceRef) (CGEventSourceKeyboardType, error) {
	if _cGEventSourceGetKeyboardType == nil {
		return *new(CGEventSourceKeyboardType), symbolCallError("CGEventSourceGetKeyboardType", "10.4", _cGEventSourceGetKeyboardTypeErr)
	}
	return _cGEventSourceGetKeyboardType(source), nil
}

// CGEventSourceGetKeyboardType returns the keyboard type to be used with a Quartz event source.
//
// It panics if CGEventSourceGetKeyboardType is unavailable at run time;
// use [TryCGEventSourceGetKeyboardType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/keyboardType
func CGEventSourceGetKeyboardType(source CGEventSourceRef) CGEventSourceKeyboardType {
	result, callErr := TryCGEventSourceGetKeyboardType(source)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceGetLocalEventsFilterDuringSuppressionState func(source CGEventSourceRef, state CGEventSuppressionState) CGEventFilterMask
var _cGEventSourceGetLocalEventsFilterDuringSuppressionStateErr error

// TryCGEventSourceGetLocalEventsFilterDuringSuppressionState is like [CGEventSourceGetLocalEventsFilterDuringSuppressionState] but returns an error
// instead of panicking if CGEventSourceGetLocalEventsFilterDuringSuppressionState is unavailable at run time.
func TryCGEventSourceGetLocalEventsFilterDuringSuppressionState(source CGEventSourceRef, state CGEventSuppressionState) (CGEventFilterMask, error) {
	if _cGEventSourceGetLocalEventsFilterDuringSuppressionState == nil {
		return *new(CGEventFilterMask), symbolCallError("CGEventSourceGetLocalEventsFilterDuringSuppressionState", "10.4", _cGEventSourceGetLocalEventsFilterDuringSuppressionStateErr)
	}
	return _cGEventSourceGetLocalEventsFilterDuringSuppressionState(source, state), nil
}

// CGEventSourceGetLocalEventsFilterDuringSuppressionState returns the mask that indicates which classes of local hardware events are enabled during event suppression.
//
// It panics if CGEventSourceGetLocalEventsFilterDuringSuppressionState is unavailable at run time;
// use [TryCGEventSourceGetLocalEventsFilterDuringSuppressionState] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/getLocalEventsFilterDuringSuppressionState(_:)
func CGEventSourceGetLocalEventsFilterDuringSuppressionState(source CGEventSourceRef, state CGEventSuppressionState) CGEventFilterMask {
	result, callErr := TryCGEventSourceGetLocalEventsFilterDuringSuppressionState(source, state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceGetLocalEventsSuppressionInterval func(source CGEventSourceRef) corefoundation.CFTimeInterval
var _cGEventSourceGetLocalEventsSuppressionIntervalErr error

// TryCGEventSourceGetLocalEventsSuppressionInterval is like [CGEventSourceGetLocalEventsSuppressionInterval] but returns an error
// instead of panicking if CGEventSourceGetLocalEventsSuppressionInterval is unavailable at run time.
func TryCGEventSourceGetLocalEventsSuppressionInterval(source CGEventSourceRef) (corefoundation.CFTimeInterval, error) {
	if _cGEventSourceGetLocalEventsSuppressionInterval == nil {
		return *new(corefoundation.CFTimeInterval), symbolCallError("CGEventSourceGetLocalEventsSuppressionInterval", "10.4", _cGEventSourceGetLocalEventsSuppressionIntervalErr)
	}
	return _cGEventSourceGetLocalEventsSuppressionInterval(source), nil
}

// CGEventSourceGetLocalEventsSuppressionInterval returns the interval that local hardware events may be suppressed following the posting of a Quartz event.
//
// It panics if CGEventSourceGetLocalEventsSuppressionInterval is unavailable at run time;
// use [TryCGEventSourceGetLocalEventsSuppressionInterval] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/localEventsSuppressionInterval
func CGEventSourceGetLocalEventsSuppressionInterval(source CGEventSourceRef) corefoundation.CFTimeInterval {
	result, callErr := TryCGEventSourceGetLocalEventsSuppressionInterval(source)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceGetPixelsPerLine func(source CGEventSourceRef) float64
var _cGEventSourceGetPixelsPerLineErr error

// TryCGEventSourceGetPixelsPerLine is like [CGEventSourceGetPixelsPerLine] but returns an error
// instead of panicking if CGEventSourceGetPixelsPerLine is unavailable at run time.
func TryCGEventSourceGetPixelsPerLine(source CGEventSourceRef) (float64, error) {
	if _cGEventSourceGetPixelsPerLine == nil {
		return 0.0, symbolCallError("CGEventSourceGetPixelsPerLine", "10.5", _cGEventSourceGetPixelsPerLineErr)
	}
	return _cGEventSourceGetPixelsPerLine(source), nil
}

// CGEventSourceGetPixelsPerLine gets the scale of pixels per line in a scrolling event source.
//
// It panics if CGEventSourceGetPixelsPerLine is unavailable at run time;
// use [TryCGEventSourceGetPixelsPerLine] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/pixelsPerLine
func CGEventSourceGetPixelsPerLine(source CGEventSourceRef) float64 {
	result, callErr := TryCGEventSourceGetPixelsPerLine(source)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceGetSourceStateID func(source CGEventSourceRef) CGEventSourceStateID
var _cGEventSourceGetSourceStateIDErr error

// TryCGEventSourceGetSourceStateID is like [CGEventSourceGetSourceStateID] but returns an error
// instead of panicking if CGEventSourceGetSourceStateID is unavailable at run time.
func TryCGEventSourceGetSourceStateID(source CGEventSourceRef) (CGEventSourceStateID, error) {
	if _cGEventSourceGetSourceStateID == nil {
		return *new(CGEventSourceStateID), symbolCallError("CGEventSourceGetSourceStateID", "10.4", _cGEventSourceGetSourceStateIDErr)
	}
	return _cGEventSourceGetSourceStateID(source), nil
}

// CGEventSourceGetSourceStateID returns the source state associated with a Quartz event source.
//
// It panics if CGEventSourceGetSourceStateID is unavailable at run time;
// use [TryCGEventSourceGetSourceStateID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/sourceStateID
func CGEventSourceGetSourceStateID(source CGEventSourceRef) CGEventSourceStateID {
	result, callErr := TryCGEventSourceGetSourceStateID(source)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceGetTypeIDSymbol uintptr
var _cGEventSourceGetTypeIDErr error

// TryCGEventSourceGetTypeID is like [CGEventSourceGetTypeID] but returns an error
// instead of panicking if CGEventSourceGetTypeID is unavailable at run time.
func TryCGEventSourceGetTypeID() (uint, error) {
	if _cGEventSourceGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGEventSourceGetTypeID", "10.4", _cGEventSourceGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGEventSourceGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGEventSourceGetTypeID returns the type identifier for the opaque type [CGEventSourceRef].
//
// It panics if CGEventSourceGetTypeID is unavailable at run time;
// use [TryCGEventSourceGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/typeID
func CGEventSourceGetTypeID() uint {
	result, callErr := TryCGEventSourceGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceGetUserData func(source CGEventSourceRef) int64
var _cGEventSourceGetUserDataErr error

// TryCGEventSourceGetUserData is like [CGEventSourceGetUserData] but returns an error
// instead of panicking if CGEventSourceGetUserData is unavailable at run time.
func TryCGEventSourceGetUserData(source CGEventSourceRef) (int64, error) {
	if _cGEventSourceGetUserData == nil {
		return 0, symbolCallError("CGEventSourceGetUserData", "10.4", _cGEventSourceGetUserDataErr)
	}
	return _cGEventSourceGetUserData(source), nil
}

// CGEventSourceGetUserData returns the 64-bit user-specified data for a Quartz event source.
//
// It panics if CGEventSourceGetUserData is unavailable at run time;
// use [TryCGEventSourceGetUserData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/userData
func CGEventSourceGetUserData(source CGEventSourceRef) int64 {
	result, callErr := TryCGEventSourceGetUserData(source)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceKeyStateSymbol uintptr
var _cGEventSourceKeyStateErr error

// TryCGEventSourceKeyState is like [CGEventSourceKeyState] but returns an error
// instead of panicking if CGEventSourceKeyState is unavailable at run time.
func TryCGEventSourceKeyState(stateID CGEventSourceStateID, key CGKeyCode) (bool, error) {
	if _cGEventSourceKeyStateSymbol == 0 {
		return false, symbolCallError("CGEventSourceKeyState", "10.4", _cGEventSourceKeyStateErr)
	}
	_r1 := appleffi.Call2(_cGEventSourceKeyStateSymbol, uintptr(stateID), uintptr(key))
	return byte(_r1) != 0, nil
}

// CGEventSourceKeyState returns a Boolean value indicating the current keyboard state of a Quartz event source.
//
// It panics if CGEventSourceKeyState is unavailable at run time;
// use [TryCGEventSourceKeyState] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/keyState(_:key:)
func CGEventSourceKeyState(stateID CGEventSourceStateID, key CGKeyCode) bool {
	result, callErr := TryCGEventSourceKeyState(stateID, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceSecondsSinceLastEventType func(stateID CGEventSourceStateID, eventType CGEventType) corefoundation.CFTimeInterval
var _cGEventSourceSecondsSinceLastEventTypeErr error

// TryCGEventSourceSecondsSinceLastEventType is like [CGEventSourceSecondsSinceLastEventType] but returns an error
// instead of panicking if CGEventSourceSecondsSinceLastEventType is unavailable at run time.
func TryCGEventSourceSecondsSinceLastEventType(stateID CGEventSourceStateID, eventType CGEventType) (corefoundation.CFTimeInterval, error) {
	if _cGEventSourceSecondsSinceLastEventType == nil {
		return *new(corefoundation.CFTimeInterval), symbolCallError("CGEventSourceSecondsSinceLastEventType", "10.4", _cGEventSourceSecondsSinceLastEventTypeErr)
	}
	return _cGEventSourceSecondsSinceLastEventType(stateID, eventType), nil
}

// CGEventSourceSecondsSinceLastEventType returns the elapsed time since the last event for a Quartz event source.
//
// It panics if CGEventSourceSecondsSinceLastEventType is unavailable at run time;
// use [TryCGEventSourceSecondsSinceLastEventType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/secondsSinceLastEventType(_:eventType:)
func CGEventSourceSecondsSinceLastEventType(stateID CGEventSourceStateID, eventType CGEventType) corefoundation.CFTimeInterval {
	result, callErr := TryCGEventSourceSecondsSinceLastEventType(stateID, eventType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventSourceSetKeyboardType func(source CGEventSourceRef, keyboardType CGEventSourceKeyboardType)
var _cGEventSourceSetKeyboardTypeErr error

// TryCGEventSourceSetKeyboardType is like [CGEventSourceSetKeyboardType] but returns an error
// instead of panicking if CGEventSourceSetKeyboardType is unavailable at run time.
func TryCGEventSourceSetKeyboardType(source CGEventSourceRef, keyboardType CGEventSourceKeyboardType) error {
	if _cGEventSourceSetKeyboardType == nil {
		return symbolCallError("CGEventSourceSetKeyboardType", "10.4", _cGEventSourceSetKeyboardTypeErr)
	}
	_cGEventSourceSetKeyboardType(source, keyboardType)
	return nil
}

// CGEventSourceSetKeyboardType sets the keyboard type to be used with a Quartz event source.
//
// It panics if CGEventSourceSetKeyboardType is unavailable at run time;
// use [TryCGEventSourceSetKeyboardType] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSourceSetKeyboardType
func CGEventSourceSetKeyboardType(source CGEventSourceRef, keyboardType CGEventSourceKeyboardType) {
	if callErr := TryCGEventSourceSetKeyboardType(source, keyboardType); callErr != nil {
		panic(callErr)
	}
}

var _cGEventSourceSetLocalEventsFilterDuringSuppressionState func(source CGEventSourceRef, filter CGEventFilterMask, state CGEventSuppressionState)
var _cGEventSourceSetLocalEventsFilterDuringSuppressionStateErr error

// TryCGEventSourceSetLocalEventsFilterDuringSuppressionState is like [CGEventSourceSetLocalEventsFilterDuringSuppressionState] but returns an error
// instead of panicking if CGEventSourceSetLocalEventsFilterDuringSuppressionState is unavailable at run time.
func TryCGEventSourceSetLocalEventsFilterDuringSuppressionState(source CGEventSourceRef, filter CGEventFilterMask, state CGEventSuppressionState) error {
	if _cGEventSourceSetLocalEventsFilterDuringSuppressionState == nil {
		return symbolCallError("CGEventSourceSetLocalEventsFilterDuringSuppressionState", "10.4", _cGEventSourceSetLocalEventsFilterDuringSuppressionStateErr)
	}
	_cGEventSourceSetLocalEventsFilterDuringSuppressionState(source, filter, state)
	return nil
}

// CGEventSourceSetLocalEventsFilterDuringSuppressionState sets the mask that indicates which classes of local hardware events are enabled during event suppression.
//
// It panics if CGEventSourceSetLocalEventsFilterDuringSuppressionState is unavailable at run time;
// use [TryCGEventSourceSetLocalEventsFilterDuringSuppressionState] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSource/setLocalEventsFilterDuringSuppressionState(_:state:)
func CGEventSourceSetLocalEventsFilterDuringSuppressionState(source CGEventSourceRef, filter CGEventFilterMask, state CGEventSuppressionState) {
	if callErr := TryCGEventSourceSetLocalEventsFilterDuringSuppressionState(source, filter, state); callErr != nil {
		panic(callErr)
	}
}

var _cGEventSourceSetLocalEventsSuppressionInterval func(source CGEventSourceRef, seconds corefoundation.CFTimeInterval)
var _cGEventSourceSetLocalEventsSuppressionIntervalErr error

// TryCGEventSourceSetLocalEventsSuppressionInterval is like [CGEventSourceSetLocalEventsSuppressionInterval] but returns an error
// instead of panicking if CGEventSourceSetLocalEventsSuppressionInterval is unavailable at run time.
func TryCGEventSourceSetLocalEventsSuppressionInterval(source CGEventSourceRef, seconds corefoundation.CFTimeInterval) error {
	if _cGEventSourceSetLocalEventsSuppressionInterval == nil {
		return symbolCallError("CGEventSourceSetLocalEventsSuppressionInterval", "10.4", _cGEventSourceSetLocalEventsSuppressionIntervalErr)
	}
	_cGEventSourceSetLocalEventsSuppressionInterval(source, seconds)
	return nil
}

// CGEventSourceSetLocalEventsSuppressionInterval sets the interval that local hardware events may be suppressed following the posting of a Quartz event.
//
// It panics if CGEventSourceSetLocalEventsSuppressionInterval is unavailable at run time;
// use [TryCGEventSourceSetLocalEventsSuppressionInterval] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSourceSetLocalEventsSuppressionInterval
func CGEventSourceSetLocalEventsSuppressionInterval(source CGEventSourceRef, seconds corefoundation.CFTimeInterval) {
	if callErr := TryCGEventSourceSetLocalEventsSuppressionInterval(source, seconds); callErr != nil {
		panic(callErr)
	}
}

var _cGEventSourceSetPixelsPerLine func(source CGEventSourceRef, pixelsPerLine float64)
var _cGEventSourceSetPixelsPerLineErr error

// TryCGEventSourceSetPixelsPerLine is like [CGEventSourceSetPixelsPerLine] but returns an error
// instead of panicking if CGEventSourceSetPixelsPerLine is unavailable at run time.
func TryCGEventSourceSetPixelsPerLine(source CGEventSourceRef, pixelsPerLine float64) error {
	if _cGEventSourceSetPixelsPerLine == nil {
		return symbolCallError("CGEventSourceSetPixelsPerLine", "10.5", _cGEventSourceSetPixelsPerLineErr)
	}
	_cGEventSourceSetPixelsPerLine(source, pixelsPerLine)
	return nil
}

// CGEventSourceSetPixelsPerLine sets the scale of pixels per line in a scrolling event source.
//
// It panics if CGEventSourceSetPixelsPerLine is unavailable at run time;
// use [TryCGEventSourceSetPixelsPerLine] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSourceSetPixelsPerLine
func CGEventSourceSetPixelsPerLine(source CGEventSourceRef, pixelsPerLine float64) {
	if callErr := TryCGEventSourceSetPixelsPerLine(source, pixelsPerLine); callErr != nil {
		panic(callErr)
	}
}

var _cGEventSourceSetUserData func(source CGEventSourceRef, userData int64)
var _cGEventSourceSetUserDataErr error

// TryCGEventSourceSetUserData is like [CGEventSourceSetUserData] but returns an error
// instead of panicking if CGEventSourceSetUserData is unavailable at run time.
func TryCGEventSourceSetUserData(source CGEventSourceRef, userData int64) error {
	if _cGEventSourceSetUserData == nil {
		return symbolCallError("CGEventSourceSetUserData", "10.4", _cGEventSourceSetUserDataErr)
	}
	_cGEventSourceSetUserData(source, userData)
	return nil
}

// CGEventSourceSetUserData sets the 64-bit user-specified data for a Quartz event source.
//
// It panics if CGEventSourceSetUserData is unavailable at run time;
// use [TryCGEventSourceSetUserData] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEventSourceSetUserData
func CGEventSourceSetUserData(source CGEventSourceRef, userData int64) {
	if callErr := TryCGEventSourceSetUserData(source, userData); callErr != nil {
		panic(callErr)
	}
}

var _cGEventTapCreate func(tap CGEventTapLocation, place CGEventTapPlacement, options CGEventTapOptions, eventsOfInterest CGEventMask, callback CGEventTapCallBack, userInfo unsafe.Pointer) corefoundation.CFMachPort
var _cGEventTapCreateErr error

// TryCGEventTapCreate is like [CGEventTapCreate] but returns an error
// instead of panicking if CGEventTapCreate is unavailable at run time.
func TryCGEventTapCreate(tap CGEventTapLocation, place CGEventTapPlacement, options CGEventTapOptions, eventsOfInterest CGEventMask, callback CGEventTapCallBack, userInfo unsafe.Pointer) (corefoundation.CFMachPort, error) {
	if _cGEventTapCreate == nil {
		return *new(corefoundation.CFMachPort), symbolCallError("CGEventTapCreate", "10.4", _cGEventTapCreateErr)
	}
	return _cGEventTapCreate(tap, place, options, eventsOfInterest, callback, userInfo), nil
}

// CGEventTapCreate creates an event tap.
//
// It panics if CGEventTapCreate is unavailable at run time;
// use [TryCGEventTapCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/tapCreate(tap:place:options:eventsOfInterest:callback:userInfo:)
func CGEventTapCreate(tap CGEventTapLocation, place CGEventTapPlacement, options CGEventTapOptions, eventsOfInterest CGEventMask, callback CGEventTapCallBack, userInfo unsafe.Pointer) corefoundation.CFMachPort {
	result, callErr := TryCGEventTapCreate(tap, place, options, eventsOfInterest, callback, userInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventTapCreateForPSN func(processSerialNumber unsafe.Pointer, place CGEventTapPlacement, options CGEventTapOptions, eventsOfInterest CGEventMask, callback CGEventTapCallBack, userInfo unsafe.Pointer) corefoundation.CFMachPort
var _cGEventTapCreateForPSNErr error

// TryCGEventTapCreateForPSN is like [CGEventTapCreateForPSN] but returns an error
// instead of panicking if CGEventTapCreateForPSN is unavailable at run time.
func TryCGEventTapCreateForPSN(processSerialNumber unsafe.Pointer, place CGEventTapPlacement, options CGEventTapOptions, eventsOfInterest CGEventMask, callback CGEventTapCallBack, userInfo unsafe.Pointer) (corefoundation.CFMachPort, error) {
	if _cGEventTapCreateForPSN == nil {
		return *new(corefoundation.CFMachPort), symbolCallError("CGEventTapCreateForPSN", "10.4", _cGEventTapCreateForPSNErr)
	}
	return _cGEventTapCreateForPSN(processSerialNumber, place, options, eventsOfInterest, callback, userInfo), nil
}

// CGEventTapCreateForPSN creates an event tap for a specified process.
//
// It panics if CGEventTapCreateForPSN is unavailable at run time;
// use [TryCGEventTapCreateForPSN] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/tapCreateForPSN(processSerialNumber:place:options:eventsOfInterest:callback:userInfo:)
func CGEventTapCreateForPSN(processSerialNumber unsafe.Pointer, place CGEventTapPlacement, options CGEventTapOptions, eventsOfInterest CGEventMask, callback CGEventTapCallBack, userInfo unsafe.Pointer) corefoundation.CFMachPort {
	result, callErr := TryCGEventTapCreateForPSN(processSerialNumber, place, options, eventsOfInterest, callback, userInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventTapCreateForPid func(pid int32, place CGEventTapPlacement, options CGEventTapOptions, eventsOfInterest CGEventMask, callback CGEventTapCallBack, userInfo unsafe.Pointer) corefoundation.CFMachPort
var _cGEventTapCreateForPidErr error

// TryCGEventTapCreateForPid is like [CGEventTapCreateForPid] but returns an error
// instead of panicking if CGEventTapCreateForPid is unavailable at run time.
func TryCGEventTapCreateForPid(pid int32, place CGEventTapPlacement, options CGEventTapOptions, eventsOfInterest CGEventMask, callback CGEventTapCallBack, userInfo unsafe.Pointer) (corefoundation.CFMachPort, error) {
	if _cGEventTapCreateForPid == nil {
		return *new(corefoundation.CFMachPort), symbolCallError("CGEventTapCreateForPid", "10.11", _cGEventTapCreateForPidErr)
	}
	return _cGEventTapCreateForPid(pid, place, options, eventsOfInterest, callback, userInfo), nil
}

// CGEventTapCreateForPid.
//
// It panics if CGEventTapCreateForPid is unavailable at run time;
// use [TryCGEventTapCreateForPid] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/tapCreateForPid(pid:place:options:eventsOfInterest:callback:userInfo:)
func CGEventTapCreateForPid(pid int32, place CGEventTapPlacement, options CGEventTapOptions, eventsOfInterest CGEventMask, callback CGEventTapCallBack, userInfo unsafe.Pointer) corefoundation.CFMachPort {
	result, callErr := TryCGEventTapCreateForPid(pid, place, options, eventsOfInterest, callback, userInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventTapEnableSymbol uintptr
var _cGEventTapEnableErr error

// TryCGEventTapEnable is like [CGEventTapEnable] but returns an error
// instead of panicking if CGEventTapEnable is unavailable at run time.
func TryCGEventTapEnable(tap corefoundation.CFMachPortRef, enable bool) error {
	if _cGEventTapEnableSymbol == 0 {
		return symbolCallError("CGEventTapEnable", "10.4", _cGEventTapEnableErr)
	}
	appleffi.Call2(_cGEventTapEnableSymbol, uintptr(tap), ffiBoolToUintptr(enable))
	return nil
}

// CGEventTapEnable enables or disables an event tap.
//
// It panics if CGEventTapEnable is unavailable at run time;
// use [TryCGEventTapEnable] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/tapEnable(tap:enable:)
func CGEventTapEnable(tap corefoundation.CFMachPortRef, enable bool) {
	if callErr := TryCGEventTapEnable(tap, enable); callErr != nil {
		panic(callErr)
	}
}

var _cGEventTapIsEnabledSymbol uintptr
var _cGEventTapIsEnabledErr error

// TryCGEventTapIsEnabled is like [CGEventTapIsEnabled] but returns an error
// instead of panicking if CGEventTapIsEnabled is unavailable at run time.
func TryCGEventTapIsEnabled(tap corefoundation.CFMachPortRef) (bool, error) {
	if _cGEventTapIsEnabledSymbol == 0 {
		return false, symbolCallError("CGEventTapIsEnabled", "10.4", _cGEventTapIsEnabledErr)
	}
	_r1 := appleffi.Call1(_cGEventTapIsEnabledSymbol, uintptr(tap))
	return byte(_r1) != 0, nil
}

// CGEventTapIsEnabled returns a Boolean value indicating whether an event tap is enabled.
//
// It panics if CGEventTapIsEnabled is unavailable at run time;
// use [TryCGEventTapIsEnabled] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/tapIsEnabled(tap:)
func CGEventTapIsEnabled(tap corefoundation.CFMachPortRef) bool {
	result, callErr := TryCGEventTapIsEnabled(tap)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGEventTapPostEvent func(proxy CGEventTapProxy, event CGEventRef)
var _cGEventTapPostEventErr error

// TryCGEventTapPostEvent is like [CGEventTapPostEvent] but returns an error
// instead of panicking if CGEventTapPostEvent is unavailable at run time.
func TryCGEventTapPostEvent(proxy CGEventTapProxy, event CGEventRef) error {
	if _cGEventTapPostEvent == nil {
		return symbolCallError("CGEventTapPostEvent", "10.4", _cGEventTapPostEventErr)
	}
	_cGEventTapPostEvent(proxy, event)
	return nil
}

// CGEventTapPostEvent posts a Quartz event from an event tap into the event stream.
//
// It panics if CGEventTapPostEvent is unavailable at run time;
// use [TryCGEventTapPostEvent] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGEvent/tapPostEvent(_:)
func CGEventTapPostEvent(proxy CGEventTapProxy, event CGEventRef) {
	if callErr := TryCGEventTapPostEvent(proxy, event); callErr != nil {
		panic(callErr)
	}
}

var _cGFontCanCreatePostScriptSubset func(font CGFontRef, format CGFontPostScriptFormat) bool
var _cGFontCanCreatePostScriptSubsetErr error

// TryCGFontCanCreatePostScriptSubset is like [CGFontCanCreatePostScriptSubset] but returns an error
// instead of panicking if CGFontCanCreatePostScriptSubset is unavailable at run time.
func TryCGFontCanCreatePostScriptSubset(font CGFontRef, format CGFontPostScriptFormat) (bool, error) {
	if _cGFontCanCreatePostScriptSubset == nil {
		return false, symbolCallError("CGFontCanCreatePostScriptSubset", "10.4", _cGFontCanCreatePostScriptSubsetErr)
	}
	return _cGFontCanCreatePostScriptSubset(font, format), nil
}

// CGFontCanCreatePostScriptSubset determines whether Core Graphics can create a subset of the font in PostScript format.
//
// It panics if CGFontCanCreatePostScriptSubset is unavailable at run time;
// use [TryCGFontCanCreatePostScriptSubset] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/canCreatePostScriptSubset(_:)
func CGFontCanCreatePostScriptSubset(font CGFontRef, format CGFontPostScriptFormat) bool {
	result, callErr := TryCGFontCanCreatePostScriptSubset(font, format)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCopyFullName func(font CGFontRef) corefoundation.CFStringRef
var _cGFontCopyFullNameErr error

// TryCGFontCopyFullName is like [CGFontCopyFullName] but returns an error
// instead of panicking if CGFontCopyFullName is unavailable at run time.
func TryCGFontCopyFullName(font CGFontRef) (corefoundation.CFStringRef, error) {
	if _cGFontCopyFullName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGFontCopyFullName", "10.5", _cGFontCopyFullNameErr)
	}
	return _cGFontCopyFullName(font), nil
}

// CGFontCopyFullName returns the full name associated with a font object.
//
// It panics if CGFontCopyFullName is unavailable at run time;
// use [TryCGFontCopyFullName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/fullName
func CGFontCopyFullName(font CGFontRef) corefoundation.CFStringRef {
	result, callErr := TryCGFontCopyFullName(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCopyGlyphNameForGlyph func(font CGFontRef, glyph CGGlyph) corefoundation.CFStringRef
var _cGFontCopyGlyphNameForGlyphErr error

// TryCGFontCopyGlyphNameForGlyph is like [CGFontCopyGlyphNameForGlyph] but returns an error
// instead of panicking if CGFontCopyGlyphNameForGlyph is unavailable at run time.
func TryCGFontCopyGlyphNameForGlyph(font CGFontRef, glyph CGGlyph) (corefoundation.CFStringRef, error) {
	if _cGFontCopyGlyphNameForGlyph == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGFontCopyGlyphNameForGlyph", "10.5", _cGFontCopyGlyphNameForGlyphErr)
	}
	return _cGFontCopyGlyphNameForGlyph(font, glyph), nil
}

// CGFontCopyGlyphNameForGlyph returns the glyph name of the specified glyph in the specified font.
//
// It panics if CGFontCopyGlyphNameForGlyph is unavailable at run time;
// use [TryCGFontCopyGlyphNameForGlyph] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/name(for:)
func CGFontCopyGlyphNameForGlyph(font CGFontRef, glyph CGGlyph) corefoundation.CFStringRef {
	result, callErr := TryCGFontCopyGlyphNameForGlyph(font, glyph)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCopyPostScriptName func(font CGFontRef) corefoundation.CFStringRef
var _cGFontCopyPostScriptNameErr error

// TryCGFontCopyPostScriptName is like [CGFontCopyPostScriptName] but returns an error
// instead of panicking if CGFontCopyPostScriptName is unavailable at run time.
func TryCGFontCopyPostScriptName(font CGFontRef) (corefoundation.CFStringRef, error) {
	if _cGFontCopyPostScriptName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGFontCopyPostScriptName", "10.4", _cGFontCopyPostScriptNameErr)
	}
	return _cGFontCopyPostScriptName(font), nil
}

// CGFontCopyPostScriptName obtains the PostScript name of a font.
//
// It panics if CGFontCopyPostScriptName is unavailable at run time;
// use [TryCGFontCopyPostScriptName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/postScriptName
func CGFontCopyPostScriptName(font CGFontRef) corefoundation.CFStringRef {
	result, callErr := TryCGFontCopyPostScriptName(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCopyTableForTag func(font CGFontRef, tag uint32) corefoundation.CFDataRef
var _cGFontCopyTableForTagErr error

// TryCGFontCopyTableForTag is like [CGFontCopyTableForTag] but returns an error
// instead of panicking if CGFontCopyTableForTag is unavailable at run time.
func TryCGFontCopyTableForTag(font CGFontRef, tag uint32) (corefoundation.CFDataRef, error) {
	if _cGFontCopyTableForTag == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("CGFontCopyTableForTag", "10.5", _cGFontCopyTableForTagErr)
	}
	return _cGFontCopyTableForTag(font, tag), nil
}

// CGFontCopyTableForTag returns the font table that corresponds to the provided tag.
//
// It panics if CGFontCopyTableForTag is unavailable at run time;
// use [TryCGFontCopyTableForTag] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/table(for:)
func CGFontCopyTableForTag(font CGFontRef, tag uint32) corefoundation.CFDataRef {
	result, callErr := TryCGFontCopyTableForTag(font, tag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCopyTableTags func(font CGFontRef) corefoundation.CFArrayRef
var _cGFontCopyTableTagsErr error

// TryCGFontCopyTableTags is like [CGFontCopyTableTags] but returns an error
// instead of panicking if CGFontCopyTableTags is unavailable at run time.
func TryCGFontCopyTableTags(font CGFontRef) (corefoundation.CFArrayRef, error) {
	if _cGFontCopyTableTags == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CGFontCopyTableTags", "10.5", _cGFontCopyTableTagsErr)
	}
	return _cGFontCopyTableTags(font), nil
}

// CGFontCopyTableTags returns an array of tags that correspond to the font tables for a font.
//
// It panics if CGFontCopyTableTags is unavailable at run time;
// use [TryCGFontCopyTableTags] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/tableTags
func CGFontCopyTableTags(font CGFontRef) corefoundation.CFArrayRef {
	result, callErr := TryCGFontCopyTableTags(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCopyVariationAxes func(font CGFontRef) corefoundation.CFArrayRef
var _cGFontCopyVariationAxesErr error

// TryCGFontCopyVariationAxes is like [CGFontCopyVariationAxes] but returns an error
// instead of panicking if CGFontCopyVariationAxes is unavailable at run time.
func TryCGFontCopyVariationAxes(font CGFontRef) (corefoundation.CFArrayRef, error) {
	if _cGFontCopyVariationAxes == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CGFontCopyVariationAxes", "10.4", _cGFontCopyVariationAxesErr)
	}
	return _cGFontCopyVariationAxes(font), nil
}

// CGFontCopyVariationAxes returns an array of the variation axis dictionaries for a font.
//
// It panics if CGFontCopyVariationAxes is unavailable at run time;
// use [TryCGFontCopyVariationAxes] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/variationAxes
func CGFontCopyVariationAxes(font CGFontRef) corefoundation.CFArrayRef {
	result, callErr := TryCGFontCopyVariationAxes(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCopyVariations func(font CGFontRef) corefoundation.CFDictionaryRef
var _cGFontCopyVariationsErr error

// TryCGFontCopyVariations is like [CGFontCopyVariations] but returns an error
// instead of panicking if CGFontCopyVariations is unavailable at run time.
func TryCGFontCopyVariations(font CGFontRef) (corefoundation.CFDictionaryRef, error) {
	if _cGFontCopyVariations == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CGFontCopyVariations", "10.4", _cGFontCopyVariationsErr)
	}
	return _cGFontCopyVariations(font), nil
}

// CGFontCopyVariations returns the variation specification dictionary for a font.
//
// It panics if CGFontCopyVariations is unavailable at run time;
// use [TryCGFontCopyVariations] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/variations
func CGFontCopyVariations(font CGFontRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCGFontCopyVariations(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCreateCopyWithVariations func(font CGFontRef, variations corefoundation.CFDictionaryRef) CGFontRef
var _cGFontCreateCopyWithVariationsErr error

// TryCGFontCreateCopyWithVariations is like [CGFontCreateCopyWithVariations] but returns an error
// instead of panicking if CGFontCreateCopyWithVariations is unavailable at run time.
func TryCGFontCreateCopyWithVariations(font CGFontRef, variations corefoundation.CFDictionaryRef) (CGFontRef, error) {
	if _cGFontCreateCopyWithVariations == nil {
		return *new(CGFontRef), symbolCallError("CGFontCreateCopyWithVariations", "10.4", _cGFontCreateCopyWithVariationsErr)
	}
	return _cGFontCreateCopyWithVariations(font, variations), nil
}

// CGFontCreateCopyWithVariations creates a copy of a font using a variation specification dictionary.
//
// It panics if CGFontCreateCopyWithVariations is unavailable at run time;
// use [TryCGFontCreateCopyWithVariations] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/copy(withVariations:)
func CGFontCreateCopyWithVariations(font CGFontRef, variations corefoundation.CFDictionaryRef) CGFontRef {
	result, callErr := TryCGFontCreateCopyWithVariations(font, variations)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCreatePostScriptEncoding func(font CGFontRef, encoding *CGGlyph) corefoundation.CFDataRef
var _cGFontCreatePostScriptEncodingErr error

// TryCGFontCreatePostScriptEncoding is like [CGFontCreatePostScriptEncoding] but returns an error
// instead of panicking if CGFontCreatePostScriptEncoding is unavailable at run time.
func TryCGFontCreatePostScriptEncoding(font CGFontRef, encoding *CGGlyph) (corefoundation.CFDataRef, error) {
	if _cGFontCreatePostScriptEncoding == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("CGFontCreatePostScriptEncoding", "10.4", _cGFontCreatePostScriptEncodingErr)
	}
	return _cGFontCreatePostScriptEncoding(font, encoding), nil
}

// CGFontCreatePostScriptEncoding creates a PostScript encoding of a font.
//
// It panics if CGFontCreatePostScriptEncoding is unavailable at run time;
// use [TryCGFontCreatePostScriptEncoding] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/createPostScriptEncoding(encoding:)
func CGFontCreatePostScriptEncoding(font CGFontRef, encoding *CGGlyph) corefoundation.CFDataRef {
	result, callErr := TryCGFontCreatePostScriptEncoding(font, encoding)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCreatePostScriptSubset func(font CGFontRef, subsetName corefoundation.CFStringRef, format CGFontPostScriptFormat, glyphs *CGGlyph, count uintptr, encoding *CGGlyph) corefoundation.CFDataRef
var _cGFontCreatePostScriptSubsetErr error

// TryCGFontCreatePostScriptSubset is like [CGFontCreatePostScriptSubset] but returns an error
// instead of panicking if CGFontCreatePostScriptSubset is unavailable at run time.
func TryCGFontCreatePostScriptSubset(font CGFontRef, subsetName corefoundation.CFStringRef, format CGFontPostScriptFormat, glyphs *CGGlyph, count uintptr, encoding *CGGlyph) (corefoundation.CFDataRef, error) {
	if _cGFontCreatePostScriptSubset == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("CGFontCreatePostScriptSubset", "10.4", _cGFontCreatePostScriptSubsetErr)
	}
	return _cGFontCreatePostScriptSubset(font, subsetName, format, glyphs, count, encoding), nil
}

// CGFontCreatePostScriptSubset creates a subset of the font in the specified PostScript format.
//
// It panics if CGFontCreatePostScriptSubset is unavailable at run time;
// use [TryCGFontCreatePostScriptSubset] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/createPostScriptSubset(subsetName:format:glyphs:count:encoding:)
func CGFontCreatePostScriptSubset(font CGFontRef, subsetName corefoundation.CFStringRef, format CGFontPostScriptFormat, glyphs *CGGlyph, count uintptr, encoding *CGGlyph) corefoundation.CFDataRef {
	result, callErr := TryCGFontCreatePostScriptSubset(font, subsetName, format, glyphs, count, encoding)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCreateWithDataProvider func(provider CGDataProviderRef) CGFontRef
var _cGFontCreateWithDataProviderErr error

// TryCGFontCreateWithDataProvider is like [CGFontCreateWithDataProvider] but returns an error
// instead of panicking if CGFontCreateWithDataProvider is unavailable at run time.
func TryCGFontCreateWithDataProvider(provider CGDataProviderRef) (CGFontRef, error) {
	if _cGFontCreateWithDataProvider == nil {
		return *new(CGFontRef), symbolCallError("CGFontCreateWithDataProvider", "10.5", _cGFontCreateWithDataProviderErr)
	}
	return _cGFontCreateWithDataProvider(provider), nil
}

// CGFontCreateWithDataProvider creates a font object from data supplied from a data provider.
//
// It panics if CGFontCreateWithDataProvider is unavailable at run time;
// use [TryCGFontCreateWithDataProvider] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/init(_:)-9aour
func CGFontCreateWithDataProvider(provider CGDataProviderRef) CGFontRef {
	result, callErr := TryCGFontCreateWithDataProvider(provider)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCreateWithFontName func(name corefoundation.CFStringRef) CGFontRef
var _cGFontCreateWithFontNameErr error

// TryCGFontCreateWithFontName is like [CGFontCreateWithFontName] but returns an error
// instead of panicking if CGFontCreateWithFontName is unavailable at run time.
func TryCGFontCreateWithFontName(name corefoundation.CFStringRef) (CGFontRef, error) {
	if _cGFontCreateWithFontName == nil {
		return *new(CGFontRef), symbolCallError("CGFontCreateWithFontName", "10.5", _cGFontCreateWithFontNameErr)
	}
	return _cGFontCreateWithFontName(name), nil
}

// CGFontCreateWithFontName creates a font object corresponding to the font specified by a PostScript or full name.
//
// It panics if CGFontCreateWithFontName is unavailable at run time;
// use [TryCGFontCreateWithFontName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/init(_:)-1p4b
func CGFontCreateWithFontName(name corefoundation.CFStringRef) CGFontRef {
	result, callErr := TryCGFontCreateWithFontName(name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontCreateWithPlatformFont func(platformFontReference unsafe.Pointer) CGFontRef
var _cGFontCreateWithPlatformFontErr error

// TryCGFontCreateWithPlatformFont is like [CGFontCreateWithPlatformFont] but returns an error
// instead of panicking if CGFontCreateWithPlatformFont is unavailable at run time.
func TryCGFontCreateWithPlatformFont(platformFontReference unsafe.Pointer) (CGFontRef, error) {
	if _cGFontCreateWithPlatformFont == nil {
		return *new(CGFontRef), symbolCallError("CGFontCreateWithPlatformFont", "10.0", _cGFontCreateWithPlatformFontErr)
	}
	return _cGFontCreateWithPlatformFont(platformFontReference), nil
}

// CGFontCreateWithPlatformFont creates a font object from an Apple Type Services (ATS) font.
//
// It panics if CGFontCreateWithPlatformFont is unavailable at run time;
// use [TryCGFontCreateWithPlatformFont] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6. Use Core Text, documented in [Core Text](<https://developer.apple.com/documentation/CoreText>), instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFontCreateWithPlatformFont
func CGFontCreateWithPlatformFont(platformFontReference unsafe.Pointer) CGFontRef {
	result, callErr := TryCGFontCreateWithPlatformFont(platformFontReference)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetAscent func(font CGFontRef) int32
var _cGFontGetAscentErr error

// TryCGFontGetAscent is like [CGFontGetAscent] but returns an error
// instead of panicking if CGFontGetAscent is unavailable at run time.
func TryCGFontGetAscent(font CGFontRef) (int32, error) {
	if _cGFontGetAscent == nil {
		return 0, symbolCallError("CGFontGetAscent", "10.5", _cGFontGetAscentErr)
	}
	return _cGFontGetAscent(font), nil
}

// CGFontGetAscent returns the ascent of a font.
//
// It panics if CGFontGetAscent is unavailable at run time;
// use [TryCGFontGetAscent] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/ascent
func CGFontGetAscent(font CGFontRef) int32 {
	result, callErr := TryCGFontGetAscent(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetCapHeight func(font CGFontRef) int32
var _cGFontGetCapHeightErr error

// TryCGFontGetCapHeight is like [CGFontGetCapHeight] but returns an error
// instead of panicking if CGFontGetCapHeight is unavailable at run time.
func TryCGFontGetCapHeight(font CGFontRef) (int32, error) {
	if _cGFontGetCapHeight == nil {
		return 0, symbolCallError("CGFontGetCapHeight", "10.5", _cGFontGetCapHeightErr)
	}
	return _cGFontGetCapHeight(font), nil
}

// CGFontGetCapHeight returns the cap height of a font.
//
// It panics if CGFontGetCapHeight is unavailable at run time;
// use [TryCGFontGetCapHeight] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/capHeight
func CGFontGetCapHeight(font CGFontRef) int32 {
	result, callErr := TryCGFontGetCapHeight(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetDescent func(font CGFontRef) int32
var _cGFontGetDescentErr error

// TryCGFontGetDescent is like [CGFontGetDescent] but returns an error
// instead of panicking if CGFontGetDescent is unavailable at run time.
func TryCGFontGetDescent(font CGFontRef) (int32, error) {
	if _cGFontGetDescent == nil {
		return 0, symbolCallError("CGFontGetDescent", "10.5", _cGFontGetDescentErr)
	}
	return _cGFontGetDescent(font), nil
}

// CGFontGetDescent returns the descent of a font.
//
// It panics if CGFontGetDescent is unavailable at run time;
// use [TryCGFontGetDescent] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/descent
func CGFontGetDescent(font CGFontRef) int32 {
	result, callErr := TryCGFontGetDescent(font)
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

var _cGFontGetGlyphAdvances func(font CGFontRef, glyphs *CGGlyph, count uintptr, advances *int32) bool
var _cGFontGetGlyphAdvancesErr error

// TryCGFontGetGlyphAdvances is like [CGFontGetGlyphAdvances] but returns an error
// instead of panicking if CGFontGetGlyphAdvances is unavailable at run time.
func TryCGFontGetGlyphAdvances(font CGFontRef, glyphs *CGGlyph, count uintptr, advances *int32) (bool, error) {
	if _cGFontGetGlyphAdvances == nil {
		return false, symbolCallError("CGFontGetGlyphAdvances", "10.0", _cGFontGetGlyphAdvancesErr)
	}
	return _cGFontGetGlyphAdvances(font, glyphs, count, advances), nil
}

// CGFontGetGlyphAdvances gets the advance width of each glyph in the provided array.
//
// It panics if CGFontGetGlyphAdvances is unavailable at run time;
// use [TryCGFontGetGlyphAdvances] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/getGlyphAdvances(glyphs:count:advances:)
func CGFontGetGlyphAdvances(font CGFontRef, glyphs *CGGlyph, count uintptr, advances *int32) bool {
	result, callErr := TryCGFontGetGlyphAdvances(font, glyphs, count, advances)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetGlyphBBoxes func(font CGFontRef, glyphs *CGGlyph, count uintptr, bboxes *corefoundation.CGRect) bool
var _cGFontGetGlyphBBoxesErr error

// TryCGFontGetGlyphBBoxes is like [CGFontGetGlyphBBoxes] but returns an error
// instead of panicking if CGFontGetGlyphBBoxes is unavailable at run time.
func TryCGFontGetGlyphBBoxes(font CGFontRef, glyphs *CGGlyph, count uintptr, bboxes *corefoundation.CGRect) (bool, error) {
	if _cGFontGetGlyphBBoxes == nil {
		return false, symbolCallError("CGFontGetGlyphBBoxes", "10.5", _cGFontGetGlyphBBoxesErr)
	}
	return _cGFontGetGlyphBBoxes(font, glyphs, count, bboxes), nil
}

// CGFontGetGlyphBBoxes get the bounding box of each glyph in an array.
//
// It panics if CGFontGetGlyphBBoxes is unavailable at run time;
// use [TryCGFontGetGlyphBBoxes] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/getGlyphBBoxes(glyphs:count:bboxes:)
func CGFontGetGlyphBBoxes(font CGFontRef, glyphs *CGGlyph, count uintptr, bboxes *corefoundation.CGRect) bool {
	result, callErr := TryCGFontGetGlyphBBoxes(font, glyphs, count, bboxes)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetGlyphWithGlyphName func(font CGFontRef, name corefoundation.CFStringRef) CGGlyph
var _cGFontGetGlyphWithGlyphNameErr error

// TryCGFontGetGlyphWithGlyphName is like [CGFontGetGlyphWithGlyphName] but returns an error
// instead of panicking if CGFontGetGlyphWithGlyphName is unavailable at run time.
func TryCGFontGetGlyphWithGlyphName(font CGFontRef, name corefoundation.CFStringRef) (CGGlyph, error) {
	if _cGFontGetGlyphWithGlyphName == nil {
		return *new(CGGlyph), symbolCallError("CGFontGetGlyphWithGlyphName", "10.5", _cGFontGetGlyphWithGlyphNameErr)
	}
	return _cGFontGetGlyphWithGlyphName(font, name), nil
}

// CGFontGetGlyphWithGlyphName returns the glyph for the glyph name associated with the specified font object.
//
// It panics if CGFontGetGlyphWithGlyphName is unavailable at run time;
// use [TryCGFontGetGlyphWithGlyphName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/getGlyphWithGlyphName(name:)
func CGFontGetGlyphWithGlyphName(font CGFontRef, name corefoundation.CFStringRef) CGGlyph {
	result, callErr := TryCGFontGetGlyphWithGlyphName(font, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetItalicAngle func(font CGFontRef) float64
var _cGFontGetItalicAngleErr error

// TryCGFontGetItalicAngle is like [CGFontGetItalicAngle] but returns an error
// instead of panicking if CGFontGetItalicAngle is unavailable at run time.
func TryCGFontGetItalicAngle(font CGFontRef) (float64, error) {
	if _cGFontGetItalicAngle == nil {
		return 0.0, symbolCallError("CGFontGetItalicAngle", "10.5", _cGFontGetItalicAngleErr)
	}
	return _cGFontGetItalicAngle(font), nil
}

// CGFontGetItalicAngle returns the italic angle of a font.
//
// It panics if CGFontGetItalicAngle is unavailable at run time;
// use [TryCGFontGetItalicAngle] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/italicAngle
func CGFontGetItalicAngle(font CGFontRef) float64 {
	result, callErr := TryCGFontGetItalicAngle(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetLeading func(font CGFontRef) int32
var _cGFontGetLeadingErr error

// TryCGFontGetLeading is like [CGFontGetLeading] but returns an error
// instead of panicking if CGFontGetLeading is unavailable at run time.
func TryCGFontGetLeading(font CGFontRef) (int32, error) {
	if _cGFontGetLeading == nil {
		return 0, symbolCallError("CGFontGetLeading", "10.5", _cGFontGetLeadingErr)
	}
	return _cGFontGetLeading(font), nil
}

// CGFontGetLeading returns the leading of a font.
//
// It panics if CGFontGetLeading is unavailable at run time;
// use [TryCGFontGetLeading] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/leading
func CGFontGetLeading(font CGFontRef) int32 {
	result, callErr := TryCGFontGetLeading(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetNumberOfGlyphs func(font CGFontRef) uintptr
var _cGFontGetNumberOfGlyphsErr error

// TryCGFontGetNumberOfGlyphs is like [CGFontGetNumberOfGlyphs] but returns an error
// instead of panicking if CGFontGetNumberOfGlyphs is unavailable at run time.
func TryCGFontGetNumberOfGlyphs(font CGFontRef) (uintptr, error) {
	if _cGFontGetNumberOfGlyphs == nil {
		return 0, symbolCallError("CGFontGetNumberOfGlyphs", "10.0", _cGFontGetNumberOfGlyphsErr)
	}
	return _cGFontGetNumberOfGlyphs(font), nil
}

// CGFontGetNumberOfGlyphs returns the number of glyphs in a font.
//
// It panics if CGFontGetNumberOfGlyphs is unavailable at run time;
// use [TryCGFontGetNumberOfGlyphs] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/numberOfGlyphs
func CGFontGetNumberOfGlyphs(font CGFontRef) uintptr {
	result, callErr := TryCGFontGetNumberOfGlyphs(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetStemV func(font CGFontRef) float64
var _cGFontGetStemVErr error

// TryCGFontGetStemV is like [CGFontGetStemV] but returns an error
// instead of panicking if CGFontGetStemV is unavailable at run time.
func TryCGFontGetStemV(font CGFontRef) (float64, error) {
	if _cGFontGetStemV == nil {
		return 0.0, symbolCallError("CGFontGetStemV", "10.5", _cGFontGetStemVErr)
	}
	return _cGFontGetStemV(font), nil
}

// CGFontGetStemV returns the thickness of the dominant vertical stems of glyphs in a font.
//
// It panics if CGFontGetStemV is unavailable at run time;
// use [TryCGFontGetStemV] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/stemV
func CGFontGetStemV(font CGFontRef) float64 {
	result, callErr := TryCGFontGetStemV(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetTypeIDSymbol uintptr
var _cGFontGetTypeIDErr error

// TryCGFontGetTypeID is like [CGFontGetTypeID] but returns an error
// instead of panicking if CGFontGetTypeID is unavailable at run time.
func TryCGFontGetTypeID() (uint, error) {
	if _cGFontGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGFontGetTypeID", "10.2", _cGFontGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGFontGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGFontGetTypeID returns the Core Foundation type identifier for Core Graphics fonts.
//
// It panics if CGFontGetTypeID is unavailable at run time;
// use [TryCGFontGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/typeID
func CGFontGetTypeID() uint {
	result, callErr := TryCGFontGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetUnitsPerEm func(font CGFontRef) int32
var _cGFontGetUnitsPerEmErr error

// TryCGFontGetUnitsPerEm is like [CGFontGetUnitsPerEm] but returns an error
// instead of panicking if CGFontGetUnitsPerEm is unavailable at run time.
func TryCGFontGetUnitsPerEm(font CGFontRef) (int32, error) {
	if _cGFontGetUnitsPerEm == nil {
		return 0, symbolCallError("CGFontGetUnitsPerEm", "10.0", _cGFontGetUnitsPerEmErr)
	}
	return _cGFontGetUnitsPerEm(font), nil
}

// CGFontGetUnitsPerEm returns the number of glyph space units per em for the provided font.
//
// It panics if CGFontGetUnitsPerEm is unavailable at run time;
// use [TryCGFontGetUnitsPerEm] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/unitsPerEm
func CGFontGetUnitsPerEm(font CGFontRef) int32 {
	result, callErr := TryCGFontGetUnitsPerEm(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontGetXHeight func(font CGFontRef) int32
var _cGFontGetXHeightErr error

// TryCGFontGetXHeight is like [CGFontGetXHeight] but returns an error
// instead of panicking if CGFontGetXHeight is unavailable at run time.
func TryCGFontGetXHeight(font CGFontRef) (int32, error) {
	if _cGFontGetXHeight == nil {
		return 0, symbolCallError("CGFontGetXHeight", "10.5", _cGFontGetXHeightErr)
	}
	return _cGFontGetXHeight(font), nil
}

// CGFontGetXHeight returns the x-height of a font.
//
// It panics if CGFontGetXHeight is unavailable at run time;
// use [TryCGFontGetXHeight] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFont/xHeight
func CGFontGetXHeight(font CGFontRef) int32 {
	result, callErr := TryCGFontGetXHeight(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFontRelease func(font CGFontRef)
var _cGFontReleaseErr error

// TryCGFontRelease is like [CGFontRelease] but returns an error
// instead of panicking if CGFontRelease is unavailable at run time.
func TryCGFontRelease(font CGFontRef) error {
	if _cGFontRelease == nil {
		return symbolCallError("CGFontRelease", "10.0", _cGFontReleaseErr)
	}
	_cGFontRelease(font)
	return nil
}

// CGFontRelease decrements the retain count of a font.
//
// It panics if CGFontRelease is unavailable at run time;
// use [TryCGFontRelease] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFontRelease
func CGFontRelease(font CGFontRef) {
	if callErr := TryCGFontRelease(font); callErr != nil {
		panic(callErr)
	}
}

var _cGFontRetain func(font CGFontRef) CGFontRef
var _cGFontRetainErr error

// TryCGFontRetain is like [CGFontRetain] but returns an error
// instead of panicking if CGFontRetain is unavailable at run time.
func TryCGFontRetain(font CGFontRef) (CGFontRef, error) {
	if _cGFontRetain == nil {
		return *new(CGFontRef), symbolCallError("CGFontRetain", "10.0", _cGFontRetainErr)
	}
	return _cGFontRetain(font), nil
}

// CGFontRetain increments the retain count of a font.
//
// It panics if CGFontRetain is unavailable at run time;
// use [TryCGFontRetain] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFontRetain
func CGFontRetain(font CGFontRef) CGFontRef {
	result, callErr := TryCGFontRetain(font)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFunctionCreate func(info unsafe.Pointer, domainDimension uintptr, domain *float64, rangeDimension uintptr, range_ *float64, callbacks *CGFunctionCallbacks) CGFunctionRef
var _cGFunctionCreateErr error

// TryCGFunctionCreate is like [CGFunctionCreate] but returns an error
// instead of panicking if CGFunctionCreate is unavailable at run time.
func TryCGFunctionCreate(info unsafe.Pointer, domainDimension uintptr, domain *float64, rangeDimension uintptr, range_ *float64, callbacks *CGFunctionCallbacks) (CGFunctionRef, error) {
	if _cGFunctionCreate == nil {
		return *new(CGFunctionRef), symbolCallError("CGFunctionCreate", "10.2", _cGFunctionCreateErr)
	}
	return _cGFunctionCreate(info, domainDimension, domain, rangeDimension, range_, callbacks), nil
}

// CGFunctionCreate creates a Core Graphics function.
//
// It panics if CGFunctionCreate is unavailable at run time;
// use [TryCGFunctionCreate] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFunction/init(info:domainDimension:domain:rangeDimension:range:callbacks:)
func CGFunctionCreate(info unsafe.Pointer, domainDimension uintptr, domain *float64, rangeDimension uintptr, range_ *float64, callbacks *CGFunctionCallbacks) CGFunctionRef {
	result, callErr := TryCGFunctionCreate(info, domainDimension, domain, rangeDimension, range_, callbacks)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFunctionGetTypeIDSymbol uintptr
var _cGFunctionGetTypeIDErr error

// TryCGFunctionGetTypeID is like [CGFunctionGetTypeID] but returns an error
// instead of panicking if CGFunctionGetTypeID is unavailable at run time.
func TryCGFunctionGetTypeID() (uint, error) {
	if _cGFunctionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGFunctionGetTypeID", "10.2", _cGFunctionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGFunctionGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGFunctionGetTypeID returns the type identifier for Core Graphics function objects.
//
// It panics if CGFunctionGetTypeID is unavailable at run time;
// use [TryCGFunctionGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFunction/typeID
func CGFunctionGetTypeID() uint {
	result, callErr := TryCGFunctionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGFunctionRelease func(function CGFunctionRef)
var _cGFunctionReleaseErr error

// TryCGFunctionRelease is like [CGFunctionRelease] but returns an error
// instead of panicking if CGFunctionRelease is unavailable at run time.
func TryCGFunctionRelease(function CGFunctionRef) error {
	if _cGFunctionRelease == nil {
		return symbolCallError("CGFunctionRelease", "10.2", _cGFunctionReleaseErr)
	}
	_cGFunctionRelease(function)
	return nil
}

// CGFunctionRelease decrements the retain count of a function object.
//
// It panics if CGFunctionRelease is unavailable at run time;
// use [TryCGFunctionRelease] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFunctionRelease
func CGFunctionRelease(function CGFunctionRef) {
	if callErr := TryCGFunctionRelease(function); callErr != nil {
		panic(callErr)
	}
}

var _cGFunctionRetain func(function CGFunctionRef) CGFunctionRef
var _cGFunctionRetainErr error

// TryCGFunctionRetain is like [CGFunctionRetain] but returns an error
// instead of panicking if CGFunctionRetain is unavailable at run time.
func TryCGFunctionRetain(function CGFunctionRef) (CGFunctionRef, error) {
	if _cGFunctionRetain == nil {
		return *new(CGFunctionRef), symbolCallError("CGFunctionRetain", "10.2", _cGFunctionRetainErr)
	}
	return _cGFunctionRetain(function), nil
}

// CGFunctionRetain increments the retain count of a function object.
//
// It panics if CGFunctionRetain is unavailable at run time;
// use [TryCGFunctionRetain] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGFunctionRetain
func CGFunctionRetain(function CGFunctionRef) CGFunctionRef {
	result, callErr := TryCGFunctionRetain(function)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGetActiveDisplayListSymbol uintptr
var _cGGetActiveDisplayListErr error

// TryCGGetActiveDisplayList is like [CGGetActiveDisplayList] but returns an error
// instead of panicking if CGGetActiveDisplayList is unavailable at run time.
func TryCGGetActiveDisplayList(maxDisplays uint32, activeDisplays *CGDirectDisplayID, displayCount *uint32) (CGError, error) {
	if _cGGetActiveDisplayListSymbol == 0 {
		return *new(CGError), symbolCallError("CGGetActiveDisplayList", "10.0", _cGGetActiveDisplayListErr)
	}
	_r1 := appleffi.Call3(_cGGetActiveDisplayListSymbol, uintptr(maxDisplays), uintptr(unsafe.Pointer(activeDisplays)), uintptr(unsafe.Pointer(displayCount)))
	return CGError(_r1), nil
}

// CGGetActiveDisplayList provides a list of displays that are active for drawing.
//
// It panics if CGGetActiveDisplayList is unavailable at run time;
// use [TryCGGetActiveDisplayList] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGetActiveDisplayList(_:_:_:)
func CGGetActiveDisplayList(maxDisplays uint32, activeDisplays *CGDirectDisplayID, displayCount *uint32) CGError {
	result, callErr := TryCGGetActiveDisplayList(maxDisplays, activeDisplays, displayCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGetDisplayTransferByFormulaSymbol uintptr
var _cGGetDisplayTransferByFormulaErr error

// TryCGGetDisplayTransferByFormula is like [CGGetDisplayTransferByFormula] but returns an error
// instead of panicking if CGGetDisplayTransferByFormula is unavailable at run time.
func TryCGGetDisplayTransferByFormula(display CGDirectDisplayID, redMin *CGGammaValue, redMax *CGGammaValue, redGamma *CGGammaValue, greenMin *CGGammaValue, greenMax *CGGammaValue, greenGamma *CGGammaValue, blueMin *CGGammaValue, blueMax *CGGammaValue, blueGamma *CGGammaValue) (CGError, error) {
	if _cGGetDisplayTransferByFormulaSymbol == 0 {
		return *new(CGError), symbolCallError("CGGetDisplayTransferByFormula", "10.0", _cGGetDisplayTransferByFormulaErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if redMin != nil {
		_pinner.Pin(redMin)
	}
	if redMax != nil {
		_pinner.Pin(redMax)
	}
	if redGamma != nil {
		_pinner.Pin(redGamma)
	}
	if greenMin != nil {
		_pinner.Pin(greenMin)
	}
	if greenMax != nil {
		_pinner.Pin(greenMax)
	}
	if greenGamma != nil {
		_pinner.Pin(greenGamma)
	}
	if blueMin != nil {
		_pinner.Pin(blueMin)
	}
	if blueMax != nil {
		_pinner.Pin(blueMax)
	}
	if blueGamma != nil {
		_pinner.Pin(blueGamma)
	}
	_args[0] = uintptr(display)
	_args[1] = uintptr(unsafe.Pointer(redMin))
	_args[2] = uintptr(unsafe.Pointer(redMax))
	_args[3] = uintptr(unsafe.Pointer(redGamma))
	_args[4] = uintptr(unsafe.Pointer(greenMin))
	_args[5] = uintptr(unsafe.Pointer(greenMax))
	_args[6] = uintptr(unsafe.Pointer(greenGamma))
	_args[7] = uintptr(unsafe.Pointer(blueMin))
	_args[8] = uintptr(unsafe.Pointer(blueMax))
	_args[9] = uintptr(unsafe.Pointer(blueGamma))
	_r1, _, _ := appleffi.Call(_cGGetDisplayTransferByFormulaSymbol, 10, &_args, 0)
	return CGError(_r1), nil
}

// CGGetDisplayTransferByFormula gets the coefficients of the gamma transfer formula for a display.
//
// It panics if CGGetDisplayTransferByFormula is unavailable at run time;
// use [TryCGGetDisplayTransferByFormula] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGetDisplayTransferByFormula(_:_:_:_:_:_:_:_:_:_:)
func CGGetDisplayTransferByFormula(display CGDirectDisplayID, redMin *CGGammaValue, redMax *CGGammaValue, redGamma *CGGammaValue, greenMin *CGGammaValue, greenMax *CGGammaValue, greenGamma *CGGammaValue, blueMin *CGGammaValue, blueMax *CGGammaValue, blueGamma *CGGammaValue) CGError {
	result, callErr := TryCGGetDisplayTransferByFormula(display, redMin, redMax, redGamma, greenMin, greenMax, greenGamma, blueMin, blueMax, blueGamma)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGetDisplayTransferByTableSymbol uintptr
var _cGGetDisplayTransferByTableErr error

// TryCGGetDisplayTransferByTable is like [CGGetDisplayTransferByTable] but returns an error
// instead of panicking if CGGetDisplayTransferByTable is unavailable at run time.
func TryCGGetDisplayTransferByTable(display CGDirectDisplayID, capacity uint32, redTable *CGGammaValue, greenTable *CGGammaValue, blueTable *CGGammaValue, sampleCount *uint32) (CGError, error) {
	if _cGGetDisplayTransferByTableSymbol == 0 {
		return *new(CGError), symbolCallError("CGGetDisplayTransferByTable", "10.0", _cGGetDisplayTransferByTableErr)
	}
	_r1 := appleffi.Call6(_cGGetDisplayTransferByTableSymbol, uintptr(display), uintptr(capacity), uintptr(unsafe.Pointer(redTable)), uintptr(unsafe.Pointer(greenTable)), uintptr(unsafe.Pointer(blueTable)), uintptr(unsafe.Pointer(sampleCount)))
	return CGError(_r1), nil
}

// CGGetDisplayTransferByTable gets the values in the RGB gamma tables for a display.
//
// It panics if CGGetDisplayTransferByTable is unavailable at run time;
// use [TryCGGetDisplayTransferByTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGetDisplayTransferByTable(_:_:_:_:_:_:)
func CGGetDisplayTransferByTable(display CGDirectDisplayID, capacity uint32, redTable *CGGammaValue, greenTable *CGGammaValue, blueTable *CGGammaValue, sampleCount *uint32) CGError {
	result, callErr := TryCGGetDisplayTransferByTable(display, capacity, redTable, greenTable, blueTable, sampleCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGetDisplaysWithOpenGLDisplayMaskSymbol uintptr
var _cGGetDisplaysWithOpenGLDisplayMaskErr error

// TryCGGetDisplaysWithOpenGLDisplayMask is like [CGGetDisplaysWithOpenGLDisplayMask] but returns an error
// instead of panicking if CGGetDisplaysWithOpenGLDisplayMask is unavailable at run time.
func TryCGGetDisplaysWithOpenGLDisplayMask(mask CGOpenGLDisplayMask, maxDisplays uint32, displays *CGDirectDisplayID, matchingDisplayCount *uint32) (CGError, error) {
	if _cGGetDisplaysWithOpenGLDisplayMaskSymbol == 0 {
		return *new(CGError), symbolCallError("CGGetDisplaysWithOpenGLDisplayMask", "10.0", _cGGetDisplaysWithOpenGLDisplayMaskErr)
	}
	_r1 := appleffi.Call4(_cGGetDisplaysWithOpenGLDisplayMaskSymbol, uintptr(mask), uintptr(maxDisplays), uintptr(unsafe.Pointer(displays)), uintptr(unsafe.Pointer(matchingDisplayCount)))
	return CGError(_r1), nil
}

// CGGetDisplaysWithOpenGLDisplayMask provides a list of displays that corresponds to the bits set in an OpenGL display mask.
//
// It panics if CGGetDisplaysWithOpenGLDisplayMask is unavailable at run time;
// use [TryCGGetDisplaysWithOpenGLDisplayMask] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGetDisplaysWithOpenGLDisplayMask(_:_:_:_:)
func CGGetDisplaysWithOpenGLDisplayMask(mask CGOpenGLDisplayMask, maxDisplays uint32, displays *CGDirectDisplayID, matchingDisplayCount *uint32) CGError {
	result, callErr := TryCGGetDisplaysWithOpenGLDisplayMask(mask, maxDisplays, displays, matchingDisplayCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGetDisplaysWithPoint func(point corefoundation.CGPoint, maxDisplays uint32, displays *CGDirectDisplayID, matchingDisplayCount *uint32) CGError
var _cGGetDisplaysWithPointErr error

// TryCGGetDisplaysWithPoint is like [CGGetDisplaysWithPoint] but returns an error
// instead of panicking if CGGetDisplaysWithPoint is unavailable at run time.
func TryCGGetDisplaysWithPoint(point corefoundation.CGPoint, maxDisplays uint32, displays *CGDirectDisplayID, matchingDisplayCount *uint32) (CGError, error) {
	if _cGGetDisplaysWithPoint == nil {
		return *new(CGError), symbolCallError("CGGetDisplaysWithPoint", "10.0", _cGGetDisplaysWithPointErr)
	}
	return _cGGetDisplaysWithPoint(point, maxDisplays, displays, matchingDisplayCount), nil
}

// CGGetDisplaysWithPoint provides a list of online displays with bounds that include the specified point.
//
// It panics if CGGetDisplaysWithPoint is unavailable at run time;
// use [TryCGGetDisplaysWithPoint] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGetDisplaysWithPoint(_:_:_:_:)
func CGGetDisplaysWithPoint(point corefoundation.CGPoint, maxDisplays uint32, displays *CGDirectDisplayID, matchingDisplayCount *uint32) CGError {
	result, callErr := TryCGGetDisplaysWithPoint(point, maxDisplays, displays, matchingDisplayCount)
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

var _cGGetEventTapListSymbol uintptr
var _cGGetEventTapListErr error

// TryCGGetEventTapList is like [CGGetEventTapList] but returns an error
// instead of panicking if CGGetEventTapList is unavailable at run time.
func TryCGGetEventTapList(maxNumberOfTaps uint32, tapList *CGEventTapInformation, eventTapCount *uint32) (CGError, error) {
	if _cGGetEventTapListSymbol == 0 {
		return *new(CGError), symbolCallError("CGGetEventTapList", "10.4", _cGGetEventTapListErr)
	}
	_r1 := appleffi.Call3(_cGGetEventTapListSymbol, uintptr(maxNumberOfTaps), uintptr(unsafe.Pointer(tapList)), uintptr(unsafe.Pointer(eventTapCount)))
	return CGError(_r1), nil
}

// CGGetEventTapList gets a list of currently installed event taps.
//
// It panics if CGGetEventTapList is unavailable at run time;
// use [TryCGGetEventTapList] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGetEventTapList(_:_:_:)
func CGGetEventTapList(maxNumberOfTaps uint32, tapList *CGEventTapInformation, eventTapCount *uint32) CGError {
	result, callErr := TryCGGetEventTapList(maxNumberOfTaps, tapList, eventTapCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGetLastMouseDeltaSymbol uintptr
var _cGGetLastMouseDeltaErr error

// TryCGGetLastMouseDelta is like [CGGetLastMouseDelta] but returns an error
// instead of panicking if CGGetLastMouseDelta is unavailable at run time.
func TryCGGetLastMouseDelta(deltaX *int32, deltaY *int32) error {
	if _cGGetLastMouseDeltaSymbol == 0 {
		return symbolCallError("CGGetLastMouseDelta", "10.0", _cGGetLastMouseDeltaErr)
	}
	appleffi.Call2(_cGGetLastMouseDeltaSymbol, uintptr(unsafe.Pointer(deltaX)), uintptr(unsafe.Pointer(deltaY)))
	return nil
}

// CGGetLastMouseDelta reports the change in mouse position since the last mouse movement event received by the application.
//
// It panics if CGGetLastMouseDelta is unavailable at run time;
// use [TryCGGetLastMouseDelta] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGetLastMouseDelta
func CGGetLastMouseDelta(deltaX *int32, deltaY *int32) {
	if callErr := TryCGGetLastMouseDelta(deltaX, deltaY); callErr != nil {
		panic(callErr)
	}
}

var _cGGetOnlineDisplayListSymbol uintptr
var _cGGetOnlineDisplayListErr error

// TryCGGetOnlineDisplayList is like [CGGetOnlineDisplayList] but returns an error
// instead of panicking if CGGetOnlineDisplayList is unavailable at run time.
func TryCGGetOnlineDisplayList(maxDisplays uint32, onlineDisplays *CGDirectDisplayID, displayCount *uint32) (CGError, error) {
	if _cGGetOnlineDisplayListSymbol == 0 {
		return *new(CGError), symbolCallError("CGGetOnlineDisplayList", "10.2", _cGGetOnlineDisplayListErr)
	}
	_r1 := appleffi.Call3(_cGGetOnlineDisplayListSymbol, uintptr(maxDisplays), uintptr(unsafe.Pointer(onlineDisplays)), uintptr(unsafe.Pointer(displayCount)))
	return CGError(_r1), nil
}

// CGGetOnlineDisplayList provides a list of displays that are online (active, mirrored, or sleeping).
//
// It panics if CGGetOnlineDisplayList is unavailable at run time;
// use [TryCGGetOnlineDisplayList] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGetOnlineDisplayList(_:_:_:)
func CGGetOnlineDisplayList(maxDisplays uint32, onlineDisplays *CGDirectDisplayID, displayCount *uint32) CGError {
	result, callErr := TryCGGetOnlineDisplayList(maxDisplays, onlineDisplays, displayCount)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGradientCreateWithColorComponents func(space CGColorSpaceRef, components *float64, locations *float64, count uintptr) CGGradientRef
var _cGGradientCreateWithColorComponentsErr error

// TryCGGradientCreateWithColorComponents is like [CGGradientCreateWithColorComponents] but returns an error
// instead of panicking if CGGradientCreateWithColorComponents is unavailable at run time.
func TryCGGradientCreateWithColorComponents(space CGColorSpaceRef, components *float64, locations *float64, count uintptr) (CGGradientRef, error) {
	if _cGGradientCreateWithColorComponents == nil {
		return *new(CGGradientRef), symbolCallError("CGGradientCreateWithColorComponents", "10.5", _cGGradientCreateWithColorComponentsErr)
	}
	return _cGGradientCreateWithColorComponents(space, components, locations, count), nil
}

// CGGradientCreateWithColorComponents creates a CGGradient object from a color space and the provided color components and locations.
//
// It panics if CGGradientCreateWithColorComponents is unavailable at run time;
// use [TryCGGradientCreateWithColorComponents] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGradient/init(colorSpace:colorComponents:locations:count:)
func CGGradientCreateWithColorComponents(space CGColorSpaceRef, components *float64, locations *float64, count uintptr) CGGradientRef {
	result, callErr := TryCGGradientCreateWithColorComponents(space, components, locations, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGradientCreateWithColors func(space CGColorSpaceRef, colors corefoundation.CFArrayRef, locations *float64) CGGradientRef
var _cGGradientCreateWithColorsErr error

// TryCGGradientCreateWithColors is like [CGGradientCreateWithColors] but returns an error
// instead of panicking if CGGradientCreateWithColors is unavailable at run time.
func TryCGGradientCreateWithColors(space CGColorSpaceRef, colors corefoundation.CFArrayRef, locations *float64) (CGGradientRef, error) {
	if _cGGradientCreateWithColors == nil {
		return *new(CGGradientRef), symbolCallError("CGGradientCreateWithColors", "10.5", _cGGradientCreateWithColorsErr)
	}
	return _cGGradientCreateWithColors(space, colors, locations), nil
}

// CGGradientCreateWithColors creates a gradient object from a color space and the provided color objects and locations.
//
// It panics if CGGradientCreateWithColors is unavailable at run time;
// use [TryCGGradientCreateWithColors] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGradient/init(colorsSpace:colors:locations:)
func CGGradientCreateWithColors(space CGColorSpaceRef, colors corefoundation.CFArrayRef, locations *float64) CGGradientRef {
	result, callErr := TryCGGradientCreateWithColors(space, colors, locations)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGradientCreateWithContentHeadroom func(headroom float32, space CGColorSpaceRef, components *float64, locations *float64, count uintptr) CGGradientRef
var _cGGradientCreateWithContentHeadroomErr error

// TryCGGradientCreateWithContentHeadroom is like [CGGradientCreateWithContentHeadroom] but returns an error
// instead of panicking if CGGradientCreateWithContentHeadroom is unavailable at run time.
func TryCGGradientCreateWithContentHeadroom(headroom float32, space CGColorSpaceRef, components *float64, locations *float64, count uintptr) (CGGradientRef, error) {
	if _cGGradientCreateWithContentHeadroom == nil {
		return *new(CGGradientRef), symbolCallError("CGGradientCreateWithContentHeadroom", "26.0", _cGGradientCreateWithContentHeadroomErr)
	}
	return _cGGradientCreateWithContentHeadroom(headroom, space, components, locations, count), nil
}

// CGGradientCreateWithContentHeadroom.
//
// It panics if CGGradientCreateWithContentHeadroom is unavailable at run time;
// use [TryCGGradientCreateWithContentHeadroom] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGradient/init(headroom:colorSpace:colorComponents:locations:count:)
func CGGradientCreateWithContentHeadroom(headroom float32, space CGColorSpaceRef, components *float64, locations *float64, count uintptr) CGGradientRef {
	result, callErr := TryCGGradientCreateWithContentHeadroom(headroom, space, components, locations, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGradientGetContentHeadroom func(gradient CGGradientRef) float32
var _cGGradientGetContentHeadroomErr error

// TryCGGradientGetContentHeadroom is like [CGGradientGetContentHeadroom] but returns an error
// instead of panicking if CGGradientGetContentHeadroom is unavailable at run time.
func TryCGGradientGetContentHeadroom(gradient CGGradientRef) (float32, error) {
	if _cGGradientGetContentHeadroom == nil {
		return 0.0, symbolCallError("CGGradientGetContentHeadroom", "26.0", _cGGradientGetContentHeadroomErr)
	}
	return _cGGradientGetContentHeadroom(gradient), nil
}

// CGGradientGetContentHeadroom.
//
// It panics if CGGradientGetContentHeadroom is unavailable at run time;
// use [TryCGGradientGetContentHeadroom] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGradient/contentHeadroom
func CGGradientGetContentHeadroom(gradient CGGradientRef) float32 {
	result, callErr := TryCGGradientGetContentHeadroom(gradient)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGradientGetTypeIDSymbol uintptr
var _cGGradientGetTypeIDErr error

// TryCGGradientGetTypeID is like [CGGradientGetTypeID] but returns an error
// instead of panicking if CGGradientGetTypeID is unavailable at run time.
func TryCGGradientGetTypeID() (uint, error) {
	if _cGGradientGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGGradientGetTypeID", "10.5", _cGGradientGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGGradientGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGGradientGetTypeID returns the Core Foundation type identifier for CGGradient objects.
//
// It panics if CGGradientGetTypeID is unavailable at run time;
// use [TryCGGradientGetTypeID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGradient/typeID
func CGGradientGetTypeID() uint {
	result, callErr := TryCGGradientGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGGradientRelease func(gradient CGGradientRef)
var _cGGradientReleaseErr error

// TryCGGradientRelease is like [CGGradientRelease] but returns an error
// instead of panicking if CGGradientRelease is unavailable at run time.
func TryCGGradientRelease(gradient CGGradientRef) error {
	if _cGGradientRelease == nil {
		return symbolCallError("CGGradientRelease", "10.5", _cGGradientReleaseErr)
	}
	_cGGradientRelease(gradient)
	return nil
}

// CGGradientRelease decrements the retain count of a CGGradient object.
//
// It panics if CGGradientRelease is unavailable at run time;
// use [TryCGGradientRelease] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGradientRelease
func CGGradientRelease(gradient CGGradientRef) {
	if callErr := TryCGGradientRelease(gradient); callErr != nil {
		panic(callErr)
	}
}

var _cGGradientRetain func(gradient CGGradientRef) CGGradientRef
var _cGGradientRetainErr error

// TryCGGradientRetain is like [CGGradientRetain] but returns an error
// instead of panicking if CGGradientRetain is unavailable at run time.
func TryCGGradientRetain(gradient CGGradientRef) (CGGradientRef, error) {
	if _cGGradientRetain == nil {
		return *new(CGGradientRef), symbolCallError("CGGradientRetain", "10.5", _cGGradientRetainErr)
	}
	return _cGGradientRetain(gradient), nil
}

// CGGradientRetain increments the retain count of a CGGradient object.
//
// It panics if CGGradientRetain is unavailable at run time;
// use [TryCGGradientRetain] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGGradientRetain
func CGGradientRetain(gradient CGGradientRef) CGGradientRef {
	result, callErr := TryCGGradientRetain(gradient)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCalculateContentAverageLightLevel func(image CGImageRef) float32
var _cGImageCalculateContentAverageLightLevelErr error

// TryCGImageCalculateContentAverageLightLevel is like [CGImageCalculateContentAverageLightLevel] but returns an error
// instead of panicking if CGImageCalculateContentAverageLightLevel is unavailable at run time.
func TryCGImageCalculateContentAverageLightLevel(image CGImageRef) (float32, error) {
	if _cGImageCalculateContentAverageLightLevel == nil {
		return 0.0, symbolCallError("CGImageCalculateContentAverageLightLevel", "26.0", _cGImageCalculateContentAverageLightLevelErr)
	}
	return _cGImageCalculateContentAverageLightLevel(image), nil
}

// CGImageCalculateContentAverageLightLevel.
//
// It panics if CGImageCalculateContentAverageLightLevel is unavailable at run time;
// use [TryCGImageCalculateContentAverageLightLevel] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/calculatedContentAverageLightLevel
func CGImageCalculateContentAverageLightLevel(image CGImageRef) float32 {
	result, callErr := TryCGImageCalculateContentAverageLightLevel(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCalculateContentHeadroom func(image CGImageRef) float32
var _cGImageCalculateContentHeadroomErr error

// TryCGImageCalculateContentHeadroom is like [CGImageCalculateContentHeadroom] but returns an error
// instead of panicking if CGImageCalculateContentHeadroom is unavailable at run time.
func TryCGImageCalculateContentHeadroom(image CGImageRef) (float32, error) {
	if _cGImageCalculateContentHeadroom == nil {
		return 0.0, symbolCallError("CGImageCalculateContentHeadroom", "26.0", _cGImageCalculateContentHeadroomErr)
	}
	return _cGImageCalculateContentHeadroom(image), nil
}

// CGImageCalculateContentHeadroom.
//
// It panics if CGImageCalculateContentHeadroom is unavailable at run time;
// use [TryCGImageCalculateContentHeadroom] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/calculatedContentHeadroom
func CGImageCalculateContentHeadroom(image CGImageRef) float32 {
	result, callErr := TryCGImageCalculateContentHeadroom(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageContainsImageSpecificToneMappingMetadata func(image CGImageRef) bool
var _cGImageContainsImageSpecificToneMappingMetadataErr error

// TryCGImageContainsImageSpecificToneMappingMetadata is like [CGImageContainsImageSpecificToneMappingMetadata] but returns an error
// instead of panicking if CGImageContainsImageSpecificToneMappingMetadata is unavailable at run time.
func TryCGImageContainsImageSpecificToneMappingMetadata(image CGImageRef) (bool, error) {
	if _cGImageContainsImageSpecificToneMappingMetadata == nil {
		return false, symbolCallError("CGImageContainsImageSpecificToneMappingMetadata", "15.0", _cGImageContainsImageSpecificToneMappingMetadataErr)
	}
	return _cGImageContainsImageSpecificToneMappingMetadata(image), nil
}

// CGImageContainsImageSpecificToneMappingMetadata.
//
// It panics if CGImageContainsImageSpecificToneMappingMetadata is unavailable at run time;
// use [TryCGImageContainsImageSpecificToneMappingMetadata] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/containsImageSpecificToneMappingMetadata
func CGImageContainsImageSpecificToneMappingMetadata(image CGImageRef) bool {
	result, callErr := TryCGImageContainsImageSpecificToneMappingMetadata(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCreate func(width uintptr, height uintptr, bitsPerComponent uintptr, bitsPerPixel uintptr, bytesPerRow uintptr, space CGColorSpaceRef, bitmapInfo CGBitmapInfo, provider CGDataProviderRef, decode *float64, shouldInterpolate bool, intent CGColorRenderingIntent) CGImageRef
var _cGImageCreateErr error

// TryCGImageCreate is like [CGImageCreate] but returns an error
// instead of panicking if CGImageCreate is unavailable at run time.
func TryCGImageCreate(width uintptr, height uintptr, bitsPerComponent uintptr, bitsPerPixel uintptr, bytesPerRow uintptr, space CGColorSpaceRef, bitmapInfo CGBitmapInfo, provider CGDataProviderRef, decode *float64, shouldInterpolate bool, intent CGColorRenderingIntent) (CGImageRef, error) {
	if _cGImageCreate == nil {
		return *new(CGImageRef), symbolCallError("CGImageCreate", "10.0", _cGImageCreateErr)
	}
	return _cGImageCreate(width, height, bitsPerComponent, bitsPerPixel, bytesPerRow, space, bitmapInfo, provider, decode, shouldInterpolate, intent), nil
}

// CGImageCreate creates a bitmap image from data supplied by a data provider.
//
// It panics if CGImageCreate is unavailable at run time;
// use [TryCGImageCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/init(width:height:bitsPerComponent:bitsPerPixel:bytesPerRow:space:bitmapInfo:provider:decode:shouldInterpolate:intent:)
func CGImageCreate(width uintptr, height uintptr, bitsPerComponent uintptr, bitsPerPixel uintptr, bytesPerRow uintptr, space CGColorSpaceRef, bitmapInfo CGBitmapInfo, provider CGDataProviderRef, decode *float64, shouldInterpolate bool, intent CGColorRenderingIntent) CGImageRef {
	result, callErr := TryCGImageCreate(width, height, bitsPerComponent, bitsPerPixel, bytesPerRow, space, bitmapInfo, provider, decode, shouldInterpolate, intent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCreateCopy func(image CGImageRef) CGImageRef
var _cGImageCreateCopyErr error

// TryCGImageCreateCopy is like [CGImageCreateCopy] but returns an error
// instead of panicking if CGImageCreateCopy is unavailable at run time.
func TryCGImageCreateCopy(image CGImageRef) (CGImageRef, error) {
	if _cGImageCreateCopy == nil {
		return *new(CGImageRef), symbolCallError("CGImageCreateCopy", "10.4", _cGImageCreateCopyErr)
	}
	return _cGImageCreateCopy(image), nil
}

// CGImageCreateCopy creates a copy of a bitmap image.
//
// It panics if CGImageCreateCopy is unavailable at run time;
// use [TryCGImageCreateCopy] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/copy()
func CGImageCreateCopy(image CGImageRef) CGImageRef {
	result, callErr := TryCGImageCreateCopy(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCreateCopyWithCalculatedHDRStats func(image CGImageRef) CGImageRef
var _cGImageCreateCopyWithCalculatedHDRStatsErr error

// TryCGImageCreateCopyWithCalculatedHDRStats is like [CGImageCreateCopyWithCalculatedHDRStats] but returns an error
// instead of panicking if CGImageCreateCopyWithCalculatedHDRStats is unavailable at run time.
func TryCGImageCreateCopyWithCalculatedHDRStats(image CGImageRef) (CGImageRef, error) {
	if _cGImageCreateCopyWithCalculatedHDRStats == nil {
		return *new(CGImageRef), symbolCallError("CGImageCreateCopyWithCalculatedHDRStats", "26.0", _cGImageCreateCopyWithCalculatedHDRStatsErr)
	}
	return _cGImageCreateCopyWithCalculatedHDRStats(image), nil
}

// CGImageCreateCopyWithCalculatedHDRStats.
//
// It panics if CGImageCreateCopyWithCalculatedHDRStats is unavailable at run time;
// use [TryCGImageCreateCopyWithCalculatedHDRStats] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/copyWithCalculatedHDRStats()
func CGImageCreateCopyWithCalculatedHDRStats(image CGImageRef) CGImageRef {
	result, callErr := TryCGImageCreateCopyWithCalculatedHDRStats(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCreateCopyWithColorSpace func(image CGImageRef, space CGColorSpaceRef) CGImageRef
var _cGImageCreateCopyWithColorSpaceErr error

// TryCGImageCreateCopyWithColorSpace is like [CGImageCreateCopyWithColorSpace] but returns an error
// instead of panicking if CGImageCreateCopyWithColorSpace is unavailable at run time.
func TryCGImageCreateCopyWithColorSpace(image CGImageRef, space CGColorSpaceRef) (CGImageRef, error) {
	if _cGImageCreateCopyWithColorSpace == nil {
		return *new(CGImageRef), symbolCallError("CGImageCreateCopyWithColorSpace", "10.3", _cGImageCreateCopyWithColorSpaceErr)
	}
	return _cGImageCreateCopyWithColorSpace(image, space), nil
}

// CGImageCreateCopyWithColorSpace creates a copy of a bitmap image, replacing its colorspace.
//
// It panics if CGImageCreateCopyWithColorSpace is unavailable at run time;
// use [TryCGImageCreateCopyWithColorSpace] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/copy(colorSpace:)
func CGImageCreateCopyWithColorSpace(image CGImageRef, space CGColorSpaceRef) CGImageRef {
	result, callErr := TryCGImageCreateCopyWithColorSpace(image, space)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCreateCopyWithContentAverageLightLevel func(image CGImageRef, avll float32) CGImageRef
var _cGImageCreateCopyWithContentAverageLightLevelErr error

// TryCGImageCreateCopyWithContentAverageLightLevel is like [CGImageCreateCopyWithContentAverageLightLevel] but returns an error
// instead of panicking if CGImageCreateCopyWithContentAverageLightLevel is unavailable at run time.
func TryCGImageCreateCopyWithContentAverageLightLevel(image CGImageRef, avll float32) (CGImageRef, error) {
	if _cGImageCreateCopyWithContentAverageLightLevel == nil {
		return *new(CGImageRef), symbolCallError("CGImageCreateCopyWithContentAverageLightLevel", "26.0", _cGImageCreateCopyWithContentAverageLightLevelErr)
	}
	return _cGImageCreateCopyWithContentAverageLightLevel(image, avll), nil
}

// CGImageCreateCopyWithContentAverageLightLevel.
//
// It panics if CGImageCreateCopyWithContentAverageLightLevel is unavailable at run time;
// use [TryCGImageCreateCopyWithContentAverageLightLevel] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/copy(contentAverageLightLevel:)
func CGImageCreateCopyWithContentAverageLightLevel(image CGImageRef, avll float32) CGImageRef {
	result, callErr := TryCGImageCreateCopyWithContentAverageLightLevel(image, avll)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCreateCopyWithContentHeadroom func(headroom float32, image CGImageRef) CGImageRef
var _cGImageCreateCopyWithContentHeadroomErr error

// TryCGImageCreateCopyWithContentHeadroom is like [CGImageCreateCopyWithContentHeadroom] but returns an error
// instead of panicking if CGImageCreateCopyWithContentHeadroom is unavailable at run time.
func TryCGImageCreateCopyWithContentHeadroom(headroom float32, image CGImageRef) (CGImageRef, error) {
	if _cGImageCreateCopyWithContentHeadroom == nil {
		return *new(CGImageRef), symbolCallError("CGImageCreateCopyWithContentHeadroom", "15.0", _cGImageCreateCopyWithContentHeadroomErr)
	}
	return _cGImageCreateCopyWithContentHeadroom(headroom, image), nil
}

// CGImageCreateCopyWithContentHeadroom.
//
// It panics if CGImageCreateCopyWithContentHeadroom is unavailable at run time;
// use [TryCGImageCreateCopyWithContentHeadroom] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImageCreateCopyWithContentHeadroom(_:_:)
func CGImageCreateCopyWithContentHeadroom(headroom float32, image CGImageRef) CGImageRef {
	result, callErr := TryCGImageCreateCopyWithContentHeadroom(headroom, image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCreateWithContentHeadroom func(headroom float32, width uintptr, height uintptr, bitsPerComponent uintptr, bitsPerPixel uintptr, bytesPerRow uintptr, space CGColorSpaceRef, bitmapInfo CGBitmapInfo, provider CGDataProviderRef, decode *float64, shouldInterpolate bool, intent CGColorRenderingIntent) CGImageRef
var _cGImageCreateWithContentHeadroomErr error

// TryCGImageCreateWithContentHeadroom is like [CGImageCreateWithContentHeadroom] but returns an error
// instead of panicking if CGImageCreateWithContentHeadroom is unavailable at run time.
func TryCGImageCreateWithContentHeadroom(headroom float32, width uintptr, height uintptr, bitsPerComponent uintptr, bitsPerPixel uintptr, bytesPerRow uintptr, space CGColorSpaceRef, bitmapInfo CGBitmapInfo, provider CGDataProviderRef, decode *float64, shouldInterpolate bool, intent CGColorRenderingIntent) (CGImageRef, error) {
	if _cGImageCreateWithContentHeadroom == nil {
		return *new(CGImageRef), symbolCallError("CGImageCreateWithContentHeadroom", "15.0", _cGImageCreateWithContentHeadroomErr)
	}
	return _cGImageCreateWithContentHeadroom(headroom, width, height, bitsPerComponent, bitsPerPixel, bytesPerRow, space, bitmapInfo, provider, decode, shouldInterpolate, intent), nil
}

// CGImageCreateWithContentHeadroom.
//
// It panics if CGImageCreateWithContentHeadroom is unavailable at run time;
// use [TryCGImageCreateWithContentHeadroom] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/init(headroom:width:height:bitsPerComponent:bitsPerPixel:bytesPerRow:space:bitmapInfo:provider:decode:shouldInterpolate:intent:)
func CGImageCreateWithContentHeadroom(headroom float32, width uintptr, height uintptr, bitsPerComponent uintptr, bitsPerPixel uintptr, bytesPerRow uintptr, space CGColorSpaceRef, bitmapInfo CGBitmapInfo, provider CGDataProviderRef, decode *float64, shouldInterpolate bool, intent CGColorRenderingIntent) CGImageRef {
	result, callErr := TryCGImageCreateWithContentHeadroom(headroom, width, height, bitsPerComponent, bitsPerPixel, bytesPerRow, space, bitmapInfo, provider, decode, shouldInterpolate, intent)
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

var _cGImageCreateWithJPEGDataProvider func(source CGDataProviderRef, decode *float64, shouldInterpolate bool, intent CGColorRenderingIntent) CGImageRef
var _cGImageCreateWithJPEGDataProviderErr error

// TryCGImageCreateWithJPEGDataProvider is like [CGImageCreateWithJPEGDataProvider] but returns an error
// instead of panicking if CGImageCreateWithJPEGDataProvider is unavailable at run time.
func TryCGImageCreateWithJPEGDataProvider(source CGDataProviderRef, decode *float64, shouldInterpolate bool, intent CGColorRenderingIntent) (CGImageRef, error) {
	if _cGImageCreateWithJPEGDataProvider == nil {
		return *new(CGImageRef), symbolCallError("CGImageCreateWithJPEGDataProvider", "10.1", _cGImageCreateWithJPEGDataProviderErr)
	}
	return _cGImageCreateWithJPEGDataProvider(source, decode, shouldInterpolate, intent), nil
}

// CGImageCreateWithJPEGDataProvider creates a bitmap image using JPEG-encoded data supplied by a data provider.
//
// It panics if CGImageCreateWithJPEGDataProvider is unavailable at run time;
// use [TryCGImageCreateWithJPEGDataProvider] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/init(jpegDataProviderSource:decode:shouldInterpolate:intent:)
func CGImageCreateWithJPEGDataProvider(source CGDataProviderRef, decode *float64, shouldInterpolate bool, intent CGColorRenderingIntent) CGImageRef {
	result, callErr := TryCGImageCreateWithJPEGDataProvider(source, decode, shouldInterpolate, intent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCreateWithMask func(image CGImageRef, mask CGImageRef) CGImageRef
var _cGImageCreateWithMaskErr error

// TryCGImageCreateWithMask is like [CGImageCreateWithMask] but returns an error
// instead of panicking if CGImageCreateWithMask is unavailable at run time.
func TryCGImageCreateWithMask(image CGImageRef, mask CGImageRef) (CGImageRef, error) {
	if _cGImageCreateWithMask == nil {
		return *new(CGImageRef), symbolCallError("CGImageCreateWithMask", "10.4", _cGImageCreateWithMaskErr)
	}
	return _cGImageCreateWithMask(image, mask), nil
}

// CGImageCreateWithMask creates a bitmap image from an existing image and an image mask.
//
// It panics if CGImageCreateWithMask is unavailable at run time;
// use [TryCGImageCreateWithMask] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/masking(_:)
func CGImageCreateWithMask(image CGImageRef, mask CGImageRef) CGImageRef {
	result, callErr := TryCGImageCreateWithMask(image, mask)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCreateWithMaskingColors func(image CGImageRef, components *float64) CGImageRef
var _cGImageCreateWithMaskingColorsErr error

// TryCGImageCreateWithMaskingColors is like [CGImageCreateWithMaskingColors] but returns an error
// instead of panicking if CGImageCreateWithMaskingColors is unavailable at run time.
func TryCGImageCreateWithMaskingColors(image CGImageRef, components *float64) (CGImageRef, error) {
	if _cGImageCreateWithMaskingColors == nil {
		return *new(CGImageRef), symbolCallError("CGImageCreateWithMaskingColors", "10.4", _cGImageCreateWithMaskingColorsErr)
	}
	return _cGImageCreateWithMaskingColors(image, components), nil
}

// CGImageCreateWithMaskingColors creates a bitmap image by masking an existing bitmap image with the provided color values.
//
// It panics if CGImageCreateWithMaskingColors is unavailable at run time;
// use [TryCGImageCreateWithMaskingColors] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImageCreateWithMaskingColors
func CGImageCreateWithMaskingColors(image CGImageRef, components *float64) CGImageRef {
	result, callErr := TryCGImageCreateWithMaskingColors(image, components)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageCreateWithPNGDataProvider func(source CGDataProviderRef, decode *float64, shouldInterpolate bool, intent CGColorRenderingIntent) CGImageRef
var _cGImageCreateWithPNGDataProviderErr error

// TryCGImageCreateWithPNGDataProvider is like [CGImageCreateWithPNGDataProvider] but returns an error
// instead of panicking if CGImageCreateWithPNGDataProvider is unavailable at run time.
func TryCGImageCreateWithPNGDataProvider(source CGDataProviderRef, decode *float64, shouldInterpolate bool, intent CGColorRenderingIntent) (CGImageRef, error) {
	if _cGImageCreateWithPNGDataProvider == nil {
		return *new(CGImageRef), symbolCallError("CGImageCreateWithPNGDataProvider", "10.2", _cGImageCreateWithPNGDataProviderErr)
	}
	return _cGImageCreateWithPNGDataProvider(source, decode, shouldInterpolate, intent), nil
}

// CGImageCreateWithPNGDataProvider creates a bitmap image using PNG-encoded data supplied by a data provider.
//
// It panics if CGImageCreateWithPNGDataProvider is unavailable at run time;
// use [TryCGImageCreateWithPNGDataProvider] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/init(pngDataProviderSource:decode:shouldInterpolate:intent:)
func CGImageCreateWithPNGDataProvider(source CGDataProviderRef, decode *float64, shouldInterpolate bool, intent CGColorRenderingIntent) CGImageRef {
	result, callErr := TryCGImageCreateWithPNGDataProvider(source, decode, shouldInterpolate, intent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetAlphaInfo func(image CGImageRef) CGImageAlphaInfo
var _cGImageGetAlphaInfoErr error

// TryCGImageGetAlphaInfo is like [CGImageGetAlphaInfo] but returns an error
// instead of panicking if CGImageGetAlphaInfo is unavailable at run time.
func TryCGImageGetAlphaInfo(image CGImageRef) (CGImageAlphaInfo, error) {
	if _cGImageGetAlphaInfo == nil {
		return *new(CGImageAlphaInfo), symbolCallError("CGImageGetAlphaInfo", "10.0", _cGImageGetAlphaInfoErr)
	}
	return _cGImageGetAlphaInfo(image), nil
}

// CGImageGetAlphaInfo returns the alpha channel information for a bitmap image.
//
// It panics if CGImageGetAlphaInfo is unavailable at run time;
// use [TryCGImageGetAlphaInfo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/alphaInfo
func CGImageGetAlphaInfo(image CGImageRef) CGImageAlphaInfo {
	result, callErr := TryCGImageGetAlphaInfo(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetBitmapInfo func(image CGImageRef) CGBitmapInfo
var _cGImageGetBitmapInfoErr error

// TryCGImageGetBitmapInfo is like [CGImageGetBitmapInfo] but returns an error
// instead of panicking if CGImageGetBitmapInfo is unavailable at run time.
func TryCGImageGetBitmapInfo(image CGImageRef) (CGBitmapInfo, error) {
	if _cGImageGetBitmapInfo == nil {
		return *new(CGBitmapInfo), symbolCallError("CGImageGetBitmapInfo", "10.4", _cGImageGetBitmapInfoErr)
	}
	return _cGImageGetBitmapInfo(image), nil
}

// CGImageGetBitmapInfo returns the bitmap information for a bitmap image.
//
// It panics if CGImageGetBitmapInfo is unavailable at run time;
// use [TryCGImageGetBitmapInfo] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/bitmapInfo
func CGImageGetBitmapInfo(image CGImageRef) CGBitmapInfo {
	result, callErr := TryCGImageGetBitmapInfo(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetBitsPerComponent func(image CGImageRef) uintptr
var _cGImageGetBitsPerComponentErr error

// TryCGImageGetBitsPerComponent is like [CGImageGetBitsPerComponent] but returns an error
// instead of panicking if CGImageGetBitsPerComponent is unavailable at run time.
func TryCGImageGetBitsPerComponent(image CGImageRef) (uintptr, error) {
	if _cGImageGetBitsPerComponent == nil {
		return 0, symbolCallError("CGImageGetBitsPerComponent", "10.0", _cGImageGetBitsPerComponentErr)
	}
	return _cGImageGetBitsPerComponent(image), nil
}

// CGImageGetBitsPerComponent returns the number of bits allocated for a single color component of a bitmap image.
//
// It panics if CGImageGetBitsPerComponent is unavailable at run time;
// use [TryCGImageGetBitsPerComponent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/bitsPerComponent
func CGImageGetBitsPerComponent(image CGImageRef) uintptr {
	result, callErr := TryCGImageGetBitsPerComponent(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetBitsPerPixel func(image CGImageRef) uintptr
var _cGImageGetBitsPerPixelErr error

// TryCGImageGetBitsPerPixel is like [CGImageGetBitsPerPixel] but returns an error
// instead of panicking if CGImageGetBitsPerPixel is unavailable at run time.
func TryCGImageGetBitsPerPixel(image CGImageRef) (uintptr, error) {
	if _cGImageGetBitsPerPixel == nil {
		return 0, symbolCallError("CGImageGetBitsPerPixel", "10.0", _cGImageGetBitsPerPixelErr)
	}
	return _cGImageGetBitsPerPixel(image), nil
}

// CGImageGetBitsPerPixel returns the number of bits allocated for a single pixel in a bitmap image.
//
// It panics if CGImageGetBitsPerPixel is unavailable at run time;
// use [TryCGImageGetBitsPerPixel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/bitsPerPixel
func CGImageGetBitsPerPixel(image CGImageRef) uintptr {
	result, callErr := TryCGImageGetBitsPerPixel(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetByteOrderInfo func(image CGImageRef) CGImageByteOrderInfo
var _cGImageGetByteOrderInfoErr error

// TryCGImageGetByteOrderInfo is like [CGImageGetByteOrderInfo] but returns an error
// instead of panicking if CGImageGetByteOrderInfo is unavailable at run time.
func TryCGImageGetByteOrderInfo(image CGImageRef) (CGImageByteOrderInfo, error) {
	if _cGImageGetByteOrderInfo == nil {
		return *new(CGImageByteOrderInfo), symbolCallError("CGImageGetByteOrderInfo", "10.14", _cGImageGetByteOrderInfoErr)
	}
	return _cGImageGetByteOrderInfo(image), nil
}

// CGImageGetByteOrderInfo.
//
// It panics if CGImageGetByteOrderInfo is unavailable at run time;
// use [TryCGImageGetByteOrderInfo] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/byteOrderInfo
func CGImageGetByteOrderInfo(image CGImageRef) CGImageByteOrderInfo {
	result, callErr := TryCGImageGetByteOrderInfo(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetBytesPerRow func(image CGImageRef) uintptr
var _cGImageGetBytesPerRowErr error

// TryCGImageGetBytesPerRow is like [CGImageGetBytesPerRow] but returns an error
// instead of panicking if CGImageGetBytesPerRow is unavailable at run time.
func TryCGImageGetBytesPerRow(image CGImageRef) (uintptr, error) {
	if _cGImageGetBytesPerRow == nil {
		return 0, symbolCallError("CGImageGetBytesPerRow", "10.0", _cGImageGetBytesPerRowErr)
	}
	return _cGImageGetBytesPerRow(image), nil
}

// CGImageGetBytesPerRow returns the number of bytes allocated for a single row of a bitmap image.
//
// It panics if CGImageGetBytesPerRow is unavailable at run time;
// use [TryCGImageGetBytesPerRow] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/bytesPerRow
func CGImageGetBytesPerRow(image CGImageRef) uintptr {
	result, callErr := TryCGImageGetBytesPerRow(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetColorSpace func(image CGImageRef) CGColorSpaceRef
var _cGImageGetColorSpaceErr error

// TryCGImageGetColorSpace is like [CGImageGetColorSpace] but returns an error
// instead of panicking if CGImageGetColorSpace is unavailable at run time.
func TryCGImageGetColorSpace(image CGImageRef) (CGColorSpaceRef, error) {
	if _cGImageGetColorSpace == nil {
		return *new(CGColorSpaceRef), symbolCallError("CGImageGetColorSpace", "10.0", _cGImageGetColorSpaceErr)
	}
	return _cGImageGetColorSpace(image), nil
}

// CGImageGetColorSpace return the color space for a bitmap image.
//
// It panics if CGImageGetColorSpace is unavailable at run time;
// use [TryCGImageGetColorSpace] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/colorSpace
func CGImageGetColorSpace(image CGImageRef) CGColorSpaceRef {
	result, callErr := TryCGImageGetColorSpace(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetContentAverageLightLevel func(image CGImageRef) float32
var _cGImageGetContentAverageLightLevelErr error

// TryCGImageGetContentAverageLightLevel is like [CGImageGetContentAverageLightLevel] but returns an error
// instead of panicking if CGImageGetContentAverageLightLevel is unavailable at run time.
func TryCGImageGetContentAverageLightLevel(image CGImageRef) (float32, error) {
	if _cGImageGetContentAverageLightLevel == nil {
		return 0.0, symbolCallError("CGImageGetContentAverageLightLevel", "26.0", _cGImageGetContentAverageLightLevelErr)
	}
	return _cGImageGetContentAverageLightLevel(image), nil
}

// CGImageGetContentAverageLightLevel.
//
// It panics if CGImageGetContentAverageLightLevel is unavailable at run time;
// use [TryCGImageGetContentAverageLightLevel] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/contentAverageLightLevel
func CGImageGetContentAverageLightLevel(image CGImageRef) float32 {
	result, callErr := TryCGImageGetContentAverageLightLevel(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetContentHeadroom func(image CGImageRef) float32
var _cGImageGetContentHeadroomErr error

// TryCGImageGetContentHeadroom is like [CGImageGetContentHeadroom] but returns an error
// instead of panicking if CGImageGetContentHeadroom is unavailable at run time.
func TryCGImageGetContentHeadroom(image CGImageRef) (float32, error) {
	if _cGImageGetContentHeadroom == nil {
		return 0.0, symbolCallError("CGImageGetContentHeadroom", "15.0", _cGImageGetContentHeadroomErr)
	}
	return _cGImageGetContentHeadroom(image), nil
}

// CGImageGetContentHeadroom.
//
// It panics if CGImageGetContentHeadroom is unavailable at run time;
// use [TryCGImageGetContentHeadroom] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/contentHeadroom
func CGImageGetContentHeadroom(image CGImageRef) float32 {
	result, callErr := TryCGImageGetContentHeadroom(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetDataProvider func(image CGImageRef) CGDataProviderRef
var _cGImageGetDataProviderErr error

// TryCGImageGetDataProvider is like [CGImageGetDataProvider] but returns an error
// instead of panicking if CGImageGetDataProvider is unavailable at run time.
func TryCGImageGetDataProvider(image CGImageRef) (CGDataProviderRef, error) {
	if _cGImageGetDataProvider == nil {
		return *new(CGDataProviderRef), symbolCallError("CGImageGetDataProvider", "10.0", _cGImageGetDataProviderErr)
	}
	return _cGImageGetDataProvider(image), nil
}

// CGImageGetDataProvider returns the data provider for a bitmap image or image mask.
//
// It panics if CGImageGetDataProvider is unavailable at run time;
// use [TryCGImageGetDataProvider] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/dataProvider
func CGImageGetDataProvider(image CGImageRef) CGDataProviderRef {
	result, callErr := TryCGImageGetDataProvider(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetDecode func(image CGImageRef) *float64
var _cGImageGetDecodeErr error

// TryCGImageGetDecode is like [CGImageGetDecode] but returns an error
// instead of panicking if CGImageGetDecode is unavailable at run time.
func TryCGImageGetDecode(image CGImageRef) (*float64, error) {
	if _cGImageGetDecode == nil {
		return nil, symbolCallError("CGImageGetDecode", "10.0", _cGImageGetDecodeErr)
	}
	return _cGImageGetDecode(image), nil
}

// CGImageGetDecode returns the decode array for a bitmap image.
//
// It panics if CGImageGetDecode is unavailable at run time;
// use [TryCGImageGetDecode] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/decode
func CGImageGetDecode(image CGImageRef) *float64 {
	result, callErr := TryCGImageGetDecode(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetHeight func(image CGImageRef) uintptr
var _cGImageGetHeightErr error

// TryCGImageGetHeight is like [CGImageGetHeight] but returns an error
// instead of panicking if CGImageGetHeight is unavailable at run time.
func TryCGImageGetHeight(image CGImageRef) (uintptr, error) {
	if _cGImageGetHeight == nil {
		return 0, symbolCallError("CGImageGetHeight", "10.0", _cGImageGetHeightErr)
	}
	return _cGImageGetHeight(image), nil
}

// CGImageGetHeight returns the height of a bitmap image.
//
// It panics if CGImageGetHeight is unavailable at run time;
// use [TryCGImageGetHeight] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/height
func CGImageGetHeight(image CGImageRef) uintptr {
	result, callErr := TryCGImageGetHeight(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetPixelFormatInfo func(image CGImageRef) CGImagePixelFormatInfo
var _cGImageGetPixelFormatInfoErr error

// TryCGImageGetPixelFormatInfo is like [CGImageGetPixelFormatInfo] but returns an error
// instead of panicking if CGImageGetPixelFormatInfo is unavailable at run time.
func TryCGImageGetPixelFormatInfo(image CGImageRef) (CGImagePixelFormatInfo, error) {
	if _cGImageGetPixelFormatInfo == nil {
		return *new(CGImagePixelFormatInfo), symbolCallError("CGImageGetPixelFormatInfo", "10.14", _cGImageGetPixelFormatInfoErr)
	}
	return _cGImageGetPixelFormatInfo(image), nil
}

// CGImageGetPixelFormatInfo.
//
// It panics if CGImageGetPixelFormatInfo is unavailable at run time;
// use [TryCGImageGetPixelFormatInfo] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/pixelFormatInfo
func CGImageGetPixelFormatInfo(image CGImageRef) CGImagePixelFormatInfo {
	result, callErr := TryCGImageGetPixelFormatInfo(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetRenderingIntent func(image CGImageRef) CGColorRenderingIntent
var _cGImageGetRenderingIntentErr error

// TryCGImageGetRenderingIntent is like [CGImageGetRenderingIntent] but returns an error
// instead of panicking if CGImageGetRenderingIntent is unavailable at run time.
func TryCGImageGetRenderingIntent(image CGImageRef) (CGColorRenderingIntent, error) {
	if _cGImageGetRenderingIntent == nil {
		return *new(CGColorRenderingIntent), symbolCallError("CGImageGetRenderingIntent", "10.0", _cGImageGetRenderingIntentErr)
	}
	return _cGImageGetRenderingIntent(image), nil
}

// CGImageGetRenderingIntent returns the rendering intent setting for a bitmap image.
//
// It panics if CGImageGetRenderingIntent is unavailable at run time;
// use [TryCGImageGetRenderingIntent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/renderingIntent
func CGImageGetRenderingIntent(image CGImageRef) CGColorRenderingIntent {
	result, callErr := TryCGImageGetRenderingIntent(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetShouldInterpolate func(image CGImageRef) bool
var _cGImageGetShouldInterpolateErr error

// TryCGImageGetShouldInterpolate is like [CGImageGetShouldInterpolate] but returns an error
// instead of panicking if CGImageGetShouldInterpolate is unavailable at run time.
func TryCGImageGetShouldInterpolate(image CGImageRef) (bool, error) {
	if _cGImageGetShouldInterpolate == nil {
		return false, symbolCallError("CGImageGetShouldInterpolate", "10.0", _cGImageGetShouldInterpolateErr)
	}
	return _cGImageGetShouldInterpolate(image), nil
}

// CGImageGetShouldInterpolate returns the interpolation setting for a bitmap image.
//
// It panics if CGImageGetShouldInterpolate is unavailable at run time;
// use [TryCGImageGetShouldInterpolate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/shouldInterpolate
func CGImageGetShouldInterpolate(image CGImageRef) bool {
	result, callErr := TryCGImageGetShouldInterpolate(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetTypeIDSymbol uintptr
var _cGImageGetTypeIDErr error

// TryCGImageGetTypeID is like [CGImageGetTypeID] but returns an error
// instead of panicking if CGImageGetTypeID is unavailable at run time.
func TryCGImageGetTypeID() (uint, error) {
	if _cGImageGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGImageGetTypeID", "10.2", _cGImageGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGImageGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGImageGetTypeID returns the type identifier for CGImage objects.
//
// It panics if CGImageGetTypeID is unavailable at run time;
// use [TryCGImageGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/typeID
func CGImageGetTypeID() uint {
	result, callErr := TryCGImageGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetUTType func(image CGImageRef) corefoundation.CFStringRef
var _cGImageGetUTTypeErr error

// TryCGImageGetUTType is like [CGImageGetUTType] but returns an error
// instead of panicking if CGImageGetUTType is unavailable at run time.
func TryCGImageGetUTType(image CGImageRef) (corefoundation.CFStringRef, error) {
	if _cGImageGetUTType == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGImageGetUTType", "10.11", _cGImageGetUTTypeErr)
	}
	return _cGImageGetUTType(image), nil
}

// CGImageGetUTType the Universal Type Identifier for the image.
//
// It panics if CGImageGetUTType is unavailable at run time;
// use [TryCGImageGetUTType] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/utType
func CGImageGetUTType(image CGImageRef) corefoundation.CFStringRef {
	result, callErr := TryCGImageGetUTType(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageGetWidth func(image CGImageRef) uintptr
var _cGImageGetWidthErr error

// TryCGImageGetWidth is like [CGImageGetWidth] but returns an error
// instead of panicking if CGImageGetWidth is unavailable at run time.
func TryCGImageGetWidth(image CGImageRef) (uintptr, error) {
	if _cGImageGetWidth == nil {
		return 0, symbolCallError("CGImageGetWidth", "10.0", _cGImageGetWidthErr)
	}
	return _cGImageGetWidth(image), nil
}

// CGImageGetWidth returns the width of a bitmap image, in pixels.
//
// It panics if CGImageGetWidth is unavailable at run time;
// use [TryCGImageGetWidth] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/width
func CGImageGetWidth(image CGImageRef) uintptr {
	result, callErr := TryCGImageGetWidth(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageIsMask func(image CGImageRef) bool
var _cGImageIsMaskErr error

// TryCGImageIsMask is like [CGImageIsMask] but returns an error
// instead of panicking if CGImageIsMask is unavailable at run time.
func TryCGImageIsMask(image CGImageRef) (bool, error) {
	if _cGImageIsMask == nil {
		return false, symbolCallError("CGImageIsMask", "10.0", _cGImageIsMaskErr)
	}
	return _cGImageIsMask(image), nil
}

// CGImageIsMask returns whether a bitmap image is an image mask.
//
// It panics if CGImageIsMask is unavailable at run time;
// use [TryCGImageIsMask] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/isMask
func CGImageIsMask(image CGImageRef) bool {
	result, callErr := TryCGImageIsMask(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageMaskCreate func(width uintptr, height uintptr, bitsPerComponent uintptr, bitsPerPixel uintptr, bytesPerRow uintptr, provider CGDataProviderRef, decode *float64, shouldInterpolate bool) CGImageRef
var _cGImageMaskCreateErr error

// TryCGImageMaskCreate is like [CGImageMaskCreate] but returns an error
// instead of panicking if CGImageMaskCreate is unavailable at run time.
func TryCGImageMaskCreate(width uintptr, height uintptr, bitsPerComponent uintptr, bitsPerPixel uintptr, bytesPerRow uintptr, provider CGDataProviderRef, decode *float64, shouldInterpolate bool) (CGImageRef, error) {
	if _cGImageMaskCreate == nil {
		return *new(CGImageRef), symbolCallError("CGImageMaskCreate", "10.0", _cGImageMaskCreateErr)
	}
	return _cGImageMaskCreate(width, height, bitsPerComponent, bitsPerPixel, bytesPerRow, provider, decode, shouldInterpolate), nil
}

// CGImageMaskCreate creates a bitmap image mask from data supplied by a data provider.
//
// It panics if CGImageMaskCreate is unavailable at run time;
// use [TryCGImageMaskCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/init(maskWidth:height:bitsPerComponent:bitsPerPixel:bytesPerRow:provider:decode:shouldInterpolate:)
func CGImageMaskCreate(width uintptr, height uintptr, bitsPerComponent uintptr, bitsPerPixel uintptr, bytesPerRow uintptr, provider CGDataProviderRef, decode *float64, shouldInterpolate bool) CGImageRef {
	result, callErr := TryCGImageMaskCreate(width, height, bitsPerComponent, bitsPerPixel, bytesPerRow, provider, decode, shouldInterpolate)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageRelease func(image CGImageRef)
var _cGImageReleaseErr error

// TryCGImageRelease is like [CGImageRelease] but returns an error
// instead of panicking if CGImageRelease is unavailable at run time.
func TryCGImageRelease(image CGImageRef) error {
	if _cGImageRelease == nil {
		return symbolCallError("CGImageRelease", "10.0", _cGImageReleaseErr)
	}
	_cGImageRelease(image)
	return nil
}

// CGImageRelease decrements the retain count of a bitmap image.
//
// It panics if CGImageRelease is unavailable at run time;
// use [TryCGImageRelease] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImageRelease
func CGImageRelease(image CGImageRef) {
	if callErr := TryCGImageRelease(image); callErr != nil {
		panic(callErr)
	}
}

var _cGImageRetain func(image CGImageRef) CGImageRef
var _cGImageRetainErr error

// TryCGImageRetain is like [CGImageRetain] but returns an error
// instead of panicking if CGImageRetain is unavailable at run time.
func TryCGImageRetain(image CGImageRef) (CGImageRef, error) {
	if _cGImageRetain == nil {
		return *new(CGImageRef), symbolCallError("CGImageRetain", "10.0", _cGImageRetainErr)
	}
	return _cGImageRetain(image), nil
}

// CGImageRetain increments the retain count of a bitmap image.
//
// It panics if CGImageRetain is unavailable at run time;
// use [TryCGImageRetain] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImageRetain
func CGImageRetain(image CGImageRef) CGImageRef {
	result, callErr := TryCGImageRetain(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGImageShouldToneMap func(image CGImageRef) bool
var _cGImageShouldToneMapErr error

// TryCGImageShouldToneMap is like [CGImageShouldToneMap] but returns an error
// instead of panicking if CGImageShouldToneMap is unavailable at run time.
func TryCGImageShouldToneMap(image CGImageRef) (bool, error) {
	if _cGImageShouldToneMap == nil {
		return false, symbolCallError("CGImageShouldToneMap", "15.0", _cGImageShouldToneMapErr)
	}
	return _cGImageShouldToneMap(image), nil
}

// CGImageShouldToneMap.
//
// It panics if CGImageShouldToneMap is unavailable at run time;
// use [TryCGImageShouldToneMap] to get an error instead.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/shouldToneMap
func CGImageShouldToneMap(image CGImageRef) bool {
	result, callErr := TryCGImageShouldToneMap(image)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGLayerCreateWithContext func(context CGContextRef, size corefoundation.CGSize, auxiliaryInfo corefoundation.CFDictionaryRef) CGLayerRef
var _cGLayerCreateWithContextErr error

// TryCGLayerCreateWithContext is like [CGLayerCreateWithContext] but returns an error
// instead of panicking if CGLayerCreateWithContext is unavailable at run time.
func TryCGLayerCreateWithContext(context CGContextRef, size corefoundation.CGSize, auxiliaryInfo corefoundation.CFDictionaryRef) (CGLayerRef, error) {
	if _cGLayerCreateWithContext == nil {
		return *new(CGLayerRef), symbolCallError("CGLayerCreateWithContext", "10.4", _cGLayerCreateWithContextErr)
	}
	return _cGLayerCreateWithContext(context, size, auxiliaryInfo), nil
}

// CGLayerCreateWithContext creates a layer object that is associated with a graphics context.
//
// It panics if CGLayerCreateWithContext is unavailable at run time;
// use [TryCGLayerCreateWithContext] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGLayer/init(_:size:auxiliaryInfo:)
func CGLayerCreateWithContext(context CGContextRef, size corefoundation.CGSize, auxiliaryInfo corefoundation.CFDictionaryRef) CGLayerRef {
	result, callErr := TryCGLayerCreateWithContext(context, size, auxiliaryInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGLayerGetContext func(layer CGLayerRef) CGContextRef
var _cGLayerGetContextErr error

// TryCGLayerGetContext is like [CGLayerGetContext] but returns an error
// instead of panicking if CGLayerGetContext is unavailable at run time.
func TryCGLayerGetContext(layer CGLayerRef) (CGContextRef, error) {
	if _cGLayerGetContext == nil {
		return *new(CGContextRef), symbolCallError("CGLayerGetContext", "10.4", _cGLayerGetContextErr)
	}
	return _cGLayerGetContext(layer), nil
}

// CGLayerGetContext returns the graphics context associated with a layer object.
//
// It panics if CGLayerGetContext is unavailable at run time;
// use [TryCGLayerGetContext] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGLayer/context
func CGLayerGetContext(layer CGLayerRef) CGContextRef {
	result, callErr := TryCGLayerGetContext(layer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGLayerGetSize func(layer CGLayerRef) corefoundation.CGSize
var _cGLayerGetSizeErr error

// TryCGLayerGetSize is like [CGLayerGetSize] but returns an error
// instead of panicking if CGLayerGetSize is unavailable at run time.
func TryCGLayerGetSize(layer CGLayerRef) (corefoundation.CGSize, error) {
	if _cGLayerGetSize == nil {
		return corefoundation.CGSize{}, symbolCallError("CGLayerGetSize", "10.4", _cGLayerGetSizeErr)
	}
	return _cGLayerGetSize(layer), nil
}

// CGLayerGetSize returns the width and height of a layer object.
//
// It panics if CGLayerGetSize is unavailable at run time;
// use [TryCGLayerGetSize] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGLayer/size
func CGLayerGetSize(layer CGLayerRef) corefoundation.CGSize {
	result, callErr := TryCGLayerGetSize(layer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGLayerGetTypeIDSymbol uintptr
var _cGLayerGetTypeIDErr error

// TryCGLayerGetTypeID is like [CGLayerGetTypeID] but returns an error
// instead of panicking if CGLayerGetTypeID is unavailable at run time.
func TryCGLayerGetTypeID() (uint, error) {
	if _cGLayerGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGLayerGetTypeID", "10.4", _cGLayerGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGLayerGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGLayerGetTypeID returns the unique type identifier used for CGLayer objects.
//
// It panics if CGLayerGetTypeID is unavailable at run time;
// use [TryCGLayerGetTypeID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGLayer/typeID
func CGLayerGetTypeID() uint {
	result, callErr := TryCGLayerGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGLayerRelease func(layer CGLayerRef)
var _cGLayerReleaseErr error

// TryCGLayerRelease is like [CGLayerRelease] but returns an error
// instead of panicking if CGLayerRelease is unavailable at run time.
func TryCGLayerRelease(layer CGLayerRef) error {
	if _cGLayerRelease == nil {
		return symbolCallError("CGLayerRelease", "10.4", _cGLayerReleaseErr)
	}
	_cGLayerRelease(layer)
	return nil
}

// CGLayerRelease decrements the retain count of a layer object.
//
// It panics if CGLayerRelease is unavailable at run time;
// use [TryCGLayerRelease] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGLayerRelease
func CGLayerRelease(layer CGLayerRef) {
	if callErr := TryCGLayerRelease(layer); callErr != nil {
		panic(callErr)
	}
}

var _cGLayerRetain func(layer CGLayerRef) CGLayerRef
var _cGLayerRetainErr error

// TryCGLayerRetain is like [CGLayerRetain] but returns an error
// instead of panicking if CGLayerRetain is unavailable at run time.
func TryCGLayerRetain(layer CGLayerRef) (CGLayerRef, error) {
	if _cGLayerRetain == nil {
		return *new(CGLayerRef), symbolCallError("CGLayerRetain", "10.4", _cGLayerRetainErr)
	}
	return _cGLayerRetain(layer), nil
}

// CGLayerRetain increments the retain count of a layer object.
//
// It panics if CGLayerRetain is unavailable at run time;
// use [TryCGLayerRetain] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGLayerRetain
func CGLayerRetain(layer CGLayerRef) CGLayerRef {
	result, callErr := TryCGLayerRetain(layer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGMainDisplayIDSymbol uintptr
var _cGMainDisplayIDErr error

// TryCGMainDisplayID is like [CGMainDisplayID] but returns an error
// instead of panicking if CGMainDisplayID is unavailable at run time.
func TryCGMainDisplayID() (CGDirectDisplayID, error) {
	if _cGMainDisplayIDSymbol == 0 {
		return *new(CGDirectDisplayID), symbolCallError("CGMainDisplayID", "10.2", _cGMainDisplayIDErr)
	}
	_r1 := appleffi.Call0(_cGMainDisplayIDSymbol)
	return CGDirectDisplayID(_r1), nil
}

// CGMainDisplayID returns the display ID of the main display.
//
// It panics if CGMainDisplayID is unavailable at run time;
// use [TryCGMainDisplayID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGMainDisplayID()
func CGMainDisplayID() CGDirectDisplayID {
	result, callErr := TryCGMainDisplayID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGOpenGLDisplayMaskToDisplayIDSymbol uintptr
var _cGOpenGLDisplayMaskToDisplayIDErr error

// TryCGOpenGLDisplayMaskToDisplayID is like [CGOpenGLDisplayMaskToDisplayID] but returns an error
// instead of panicking if CGOpenGLDisplayMaskToDisplayID is unavailable at run time.
func TryCGOpenGLDisplayMaskToDisplayID(mask CGOpenGLDisplayMask) (CGDirectDisplayID, error) {
	if _cGOpenGLDisplayMaskToDisplayIDSymbol == 0 {
		return *new(CGDirectDisplayID), symbolCallError("CGOpenGLDisplayMaskToDisplayID", "10.2", _cGOpenGLDisplayMaskToDisplayIDErr)
	}
	_r1 := appleffi.Call1(_cGOpenGLDisplayMaskToDisplayIDSymbol, uintptr(mask))
	return CGDirectDisplayID(_r1), nil
}

// CGOpenGLDisplayMaskToDisplayID maps an OpenGL display mask to a display ID.
//
// It panics if CGOpenGLDisplayMaskToDisplayID is unavailable at run time;
// use [TryCGOpenGLDisplayMaskToDisplayID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGOpenGLDisplayMaskToDisplayID(_:)
func CGOpenGLDisplayMaskToDisplayID(mask CGOpenGLDisplayMask) CGDirectDisplayID {
	result, callErr := TryCGOpenGLDisplayMaskToDisplayID(mask)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFArrayApplyBlock func(array CGPDFArrayRef, block unsafe.Pointer, info unsafe.Pointer)
var _cGPDFArrayApplyBlockErr error

// TryCGPDFArrayApplyBlock is like [CGPDFArrayApplyBlock] but returns an error
// instead of panicking if CGPDFArrayApplyBlock is unavailable at run time.
func TryCGPDFArrayApplyBlock(array CGPDFArrayRef, block CGPDFArrayApplierBlock, info unsafe.Pointer) error {
	if _cGPDFArrayApplyBlock == nil {
		return symbolCallError("CGPDFArrayApplyBlock", "10.14", _cGPDFArrayApplyBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 uint64, blockArg1 *CGPDFObjectRef, blockArg2 unsafe.Pointer) bool {
		return block(blockArg0, blockArg1, blockArg2)
	})
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	_cGPDFArrayApplyBlock(array, _block0, info)
	return nil
}

// CGPDFArrayApplyBlock.
//
// It panics if CGPDFArrayApplyBlock is unavailable at run time;
// use [TryCGPDFArrayApplyBlock] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFArrayApplyBlock(_:_:_:)
func CGPDFArrayApplyBlock(array CGPDFArrayRef, block CGPDFArrayApplierBlock, info unsafe.Pointer) {
	if callErr := TryCGPDFArrayApplyBlock(array, block, info); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFArrayGetArray func(array CGPDFArrayRef, index uintptr, value *CGPDFArrayRef) bool
var _cGPDFArrayGetArrayErr error

// TryCGPDFArrayGetArray is like [CGPDFArrayGetArray] but returns an error
// instead of panicking if CGPDFArrayGetArray is unavailable at run time.
func TryCGPDFArrayGetArray(array CGPDFArrayRef, index uintptr, value *CGPDFArrayRef) (bool, error) {
	if _cGPDFArrayGetArray == nil {
		return false, symbolCallError("CGPDFArrayGetArray", "10.3", _cGPDFArrayGetArrayErr)
	}
	return _cGPDFArrayGetArray(array, index, value), nil
}

// CGPDFArrayGetArray returns whether an object at a given index in a PDF array is another PDF array and, if so, retrieves that array.
//
// It panics if CGPDFArrayGetArray is unavailable at run time;
// use [TryCGPDFArrayGetArray] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFArrayGetArray(_:_:_:)
func CGPDFArrayGetArray(array CGPDFArrayRef, index uintptr, value *CGPDFArrayRef) bool {
	result, callErr := TryCGPDFArrayGetArray(array, index, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFArrayGetBoolean func(array CGPDFArrayRef, index uintptr, value *CGPDFBoolean) bool
var _cGPDFArrayGetBooleanErr error

// TryCGPDFArrayGetBoolean is like [CGPDFArrayGetBoolean] but returns an error
// instead of panicking if CGPDFArrayGetBoolean is unavailable at run time.
func TryCGPDFArrayGetBoolean(array CGPDFArrayRef, index uintptr, value *CGPDFBoolean) (bool, error) {
	if _cGPDFArrayGetBoolean == nil {
		return false, symbolCallError("CGPDFArrayGetBoolean", "10.3", _cGPDFArrayGetBooleanErr)
	}
	return _cGPDFArrayGetBoolean(array, index, value), nil
}

// CGPDFArrayGetBoolean returns whether an object at a given index in a PDF array is a PDF Boolean and, if so, retrieves that Boolean.
//
// It panics if CGPDFArrayGetBoolean is unavailable at run time;
// use [TryCGPDFArrayGetBoolean] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFArrayGetBoolean(_:_:_:)
func CGPDFArrayGetBoolean(array CGPDFArrayRef, index uintptr, value *CGPDFBoolean) bool {
	result, callErr := TryCGPDFArrayGetBoolean(array, index, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFArrayGetCount func(array CGPDFArrayRef) uintptr
var _cGPDFArrayGetCountErr error

// TryCGPDFArrayGetCount is like [CGPDFArrayGetCount] but returns an error
// instead of panicking if CGPDFArrayGetCount is unavailable at run time.
func TryCGPDFArrayGetCount(array CGPDFArrayRef) (uintptr, error) {
	if _cGPDFArrayGetCount == nil {
		return 0, symbolCallError("CGPDFArrayGetCount", "10.3", _cGPDFArrayGetCountErr)
	}
	return _cGPDFArrayGetCount(array), nil
}

// CGPDFArrayGetCount returns the number of items in a PDF array.
//
// It panics if CGPDFArrayGetCount is unavailable at run time;
// use [TryCGPDFArrayGetCount] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFArrayGetCount(_:)
func CGPDFArrayGetCount(array CGPDFArrayRef) uintptr {
	result, callErr := TryCGPDFArrayGetCount(array)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFArrayGetDictionary func(array CGPDFArrayRef, index uintptr, value *CGPDFDictionaryRef) bool
var _cGPDFArrayGetDictionaryErr error

// TryCGPDFArrayGetDictionary is like [CGPDFArrayGetDictionary] but returns an error
// instead of panicking if CGPDFArrayGetDictionary is unavailable at run time.
func TryCGPDFArrayGetDictionary(array CGPDFArrayRef, index uintptr, value *CGPDFDictionaryRef) (bool, error) {
	if _cGPDFArrayGetDictionary == nil {
		return false, symbolCallError("CGPDFArrayGetDictionary", "10.3", _cGPDFArrayGetDictionaryErr)
	}
	return _cGPDFArrayGetDictionary(array, index, value), nil
}

// CGPDFArrayGetDictionary returns whether an object at a given index in a PDF array is a PDF dictionary and, if so, retrieves that dictionary.
//
// It panics if CGPDFArrayGetDictionary is unavailable at run time;
// use [TryCGPDFArrayGetDictionary] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFArrayGetDictionary(_:_:_:)
func CGPDFArrayGetDictionary(array CGPDFArrayRef, index uintptr, value *CGPDFDictionaryRef) bool {
	result, callErr := TryCGPDFArrayGetDictionary(array, index, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFArrayGetInteger func(array CGPDFArrayRef, index uintptr, value *CGPDFInteger) bool
var _cGPDFArrayGetIntegerErr error

// TryCGPDFArrayGetInteger is like [CGPDFArrayGetInteger] but returns an error
// instead of panicking if CGPDFArrayGetInteger is unavailable at run time.
func TryCGPDFArrayGetInteger(array CGPDFArrayRef, index uintptr, value *CGPDFInteger) (bool, error) {
	if _cGPDFArrayGetInteger == nil {
		return false, symbolCallError("CGPDFArrayGetInteger", "10.3", _cGPDFArrayGetIntegerErr)
	}
	return _cGPDFArrayGetInteger(array, index, value), nil
}

// CGPDFArrayGetInteger returns whether an object at a given index in a PDF array is a PDF integer and, if so, retrieves that object.
//
// It panics if CGPDFArrayGetInteger is unavailable at run time;
// use [TryCGPDFArrayGetInteger] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFArrayGetInteger(_:_:_:)
func CGPDFArrayGetInteger(array CGPDFArrayRef, index uintptr, value *CGPDFInteger) bool {
	result, callErr := TryCGPDFArrayGetInteger(array, index, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFArrayGetName func(array CGPDFArrayRef, index uintptr, value **byte) bool
var _cGPDFArrayGetNameErr error

// TryCGPDFArrayGetName is like [CGPDFArrayGetName] but returns an error
// instead of panicking if CGPDFArrayGetName is unavailable at run time.
func TryCGPDFArrayGetName(array CGPDFArrayRef, index uintptr, value **byte) (bool, error) {
	if _cGPDFArrayGetName == nil {
		return false, symbolCallError("CGPDFArrayGetName", "10.3", _cGPDFArrayGetNameErr)
	}
	return _cGPDFArrayGetName(array, index, value), nil
}

// CGPDFArrayGetName returns whether an object at a given index in a PDF array is a PDF name reference (represented as a constant C string) and, if so, retrieves that name.
//
// It panics if CGPDFArrayGetName is unavailable at run time;
// use [TryCGPDFArrayGetName] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFArrayGetName(_:_:_:)
func CGPDFArrayGetName(array CGPDFArrayRef, index uintptr, value **byte) bool {
	result, callErr := TryCGPDFArrayGetName(array, index, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFArrayGetNull func(array CGPDFArrayRef, index uintptr) bool
var _cGPDFArrayGetNullErr error

// TryCGPDFArrayGetNull is like [CGPDFArrayGetNull] but returns an error
// instead of panicking if CGPDFArrayGetNull is unavailable at run time.
func TryCGPDFArrayGetNull(array CGPDFArrayRef, index uintptr) (bool, error) {
	if _cGPDFArrayGetNull == nil {
		return false, symbolCallError("CGPDFArrayGetNull", "10.3", _cGPDFArrayGetNullErr)
	}
	return _cGPDFArrayGetNull(array, index), nil
}

// CGPDFArrayGetNull returns whether an object at a given index in a Quartz PDF array is a PDF null.
//
// It panics if CGPDFArrayGetNull is unavailable at run time;
// use [TryCGPDFArrayGetNull] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFArrayGetNull(_:_:)
func CGPDFArrayGetNull(array CGPDFArrayRef, index uintptr) bool {
	result, callErr := TryCGPDFArrayGetNull(array, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFArrayGetNumber func(array CGPDFArrayRef, index uintptr, value *CGPDFReal) bool
var _cGPDFArrayGetNumberErr error

// TryCGPDFArrayGetNumber is like [CGPDFArrayGetNumber] but returns an error
// instead of panicking if CGPDFArrayGetNumber is unavailable at run time.
func TryCGPDFArrayGetNumber(array CGPDFArrayRef, index uintptr, value *CGPDFReal) (bool, error) {
	if _cGPDFArrayGetNumber == nil {
		return false, symbolCallError("CGPDFArrayGetNumber", "10.3", _cGPDFArrayGetNumberErr)
	}
	return _cGPDFArrayGetNumber(array, index, value), nil
}

// CGPDFArrayGetNumber returns whether an object at a given index in a PDF array is a PDF number and, if so, retrieves that object.
//
// It panics if CGPDFArrayGetNumber is unavailable at run time;
// use [TryCGPDFArrayGetNumber] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFArrayGetNumber(_:_:_:)
func CGPDFArrayGetNumber(array CGPDFArrayRef, index uintptr, value *CGPDFReal) bool {
	result, callErr := TryCGPDFArrayGetNumber(array, index, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFArrayGetObject func(array CGPDFArrayRef, index uintptr, value *CGPDFObjectRef) bool
var _cGPDFArrayGetObjectErr error

// TryCGPDFArrayGetObject is like [CGPDFArrayGetObject] but returns an error
// instead of panicking if CGPDFArrayGetObject is unavailable at run time.
func TryCGPDFArrayGetObject(array CGPDFArrayRef, index uintptr, value *CGPDFObjectRef) (bool, error) {
	if _cGPDFArrayGetObject == nil {
		return false, symbolCallError("CGPDFArrayGetObject", "10.3", _cGPDFArrayGetObjectErr)
	}
	return _cGPDFArrayGetObject(array, index, value), nil
}

// CGPDFArrayGetObject returns whether an object at a given index in a PDF array is a PDF object and, if so, retrieves that object.
//
// It panics if CGPDFArrayGetObject is unavailable at run time;
// use [TryCGPDFArrayGetObject] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFArrayGetObject(_:_:_:)
func CGPDFArrayGetObject(array CGPDFArrayRef, index uintptr, value *CGPDFObjectRef) bool {
	result, callErr := TryCGPDFArrayGetObject(array, index, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFArrayGetStream func(array CGPDFArrayRef, index uintptr, value *CGPDFStreamRef) bool
var _cGPDFArrayGetStreamErr error

// TryCGPDFArrayGetStream is like [CGPDFArrayGetStream] but returns an error
// instead of panicking if CGPDFArrayGetStream is unavailable at run time.
func TryCGPDFArrayGetStream(array CGPDFArrayRef, index uintptr, value *CGPDFStreamRef) (bool, error) {
	if _cGPDFArrayGetStream == nil {
		return false, symbolCallError("CGPDFArrayGetStream", "10.3", _cGPDFArrayGetStreamErr)
	}
	return _cGPDFArrayGetStream(array, index, value), nil
}

// CGPDFArrayGetStream returns whether an object at a given index in a PDF array is a PDF stream and, if so, retrieves that stream.
//
// It panics if CGPDFArrayGetStream is unavailable at run time;
// use [TryCGPDFArrayGetStream] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFArrayGetStream(_:_:_:)
func CGPDFArrayGetStream(array CGPDFArrayRef, index uintptr, value *CGPDFStreamRef) bool {
	result, callErr := TryCGPDFArrayGetStream(array, index, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFArrayGetString func(array CGPDFArrayRef, index uintptr, value *CGPDFStringRef) bool
var _cGPDFArrayGetStringErr error

// TryCGPDFArrayGetString is like [CGPDFArrayGetString] but returns an error
// instead of panicking if CGPDFArrayGetString is unavailable at run time.
func TryCGPDFArrayGetString(array CGPDFArrayRef, index uintptr, value *CGPDFStringRef) (bool, error) {
	if _cGPDFArrayGetString == nil {
		return false, symbolCallError("CGPDFArrayGetString", "10.3", _cGPDFArrayGetStringErr)
	}
	return _cGPDFArrayGetString(array, index, value), nil
}

// CGPDFArrayGetString returns whether an object at a given index in a PDF array is a PDF string and, if so, retrieves that string.
//
// It panics if CGPDFArrayGetString is unavailable at run time;
// use [TryCGPDFArrayGetString] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFArrayGetString(_:_:_:)
func CGPDFArrayGetString(array CGPDFArrayRef, index uintptr, value *CGPDFStringRef) bool {
	result, callErr := TryCGPDFArrayGetString(array, index, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFContentStreamCreateWithPage func(page CGPDFPageRef) CGPDFContentStreamRef
var _cGPDFContentStreamCreateWithPageErr error

// TryCGPDFContentStreamCreateWithPage is like [CGPDFContentStreamCreateWithPage] but returns an error
// instead of panicking if CGPDFContentStreamCreateWithPage is unavailable at run time.
func TryCGPDFContentStreamCreateWithPage(page CGPDFPageRef) (CGPDFContentStreamRef, error) {
	if _cGPDFContentStreamCreateWithPage == nil {
		return *new(CGPDFContentStreamRef), symbolCallError("CGPDFContentStreamCreateWithPage", "10.4", _cGPDFContentStreamCreateWithPageErr)
	}
	return _cGPDFContentStreamCreateWithPage(page), nil
}

// CGPDFContentStreamCreateWithPage creates a content stream object from a PDF page object.
//
// It panics if CGPDFContentStreamCreateWithPage is unavailable at run time;
// use [TryCGPDFContentStreamCreateWithPage] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFContentStreamCreateWithPage(_:)
func CGPDFContentStreamCreateWithPage(page CGPDFPageRef) CGPDFContentStreamRef {
	result, callErr := TryCGPDFContentStreamCreateWithPage(page)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFContentStreamCreateWithStream func(stream CGPDFStreamRef, streamResources CGPDFDictionaryRef, parent CGPDFContentStreamRef) CGPDFContentStreamRef
var _cGPDFContentStreamCreateWithStreamErr error

// TryCGPDFContentStreamCreateWithStream is like [CGPDFContentStreamCreateWithStream] but returns an error
// instead of panicking if CGPDFContentStreamCreateWithStream is unavailable at run time.
func TryCGPDFContentStreamCreateWithStream(stream CGPDFStreamRef, streamResources CGPDFDictionaryRef, parent CGPDFContentStreamRef) (CGPDFContentStreamRef, error) {
	if _cGPDFContentStreamCreateWithStream == nil {
		return *new(CGPDFContentStreamRef), symbolCallError("CGPDFContentStreamCreateWithStream", "10.4", _cGPDFContentStreamCreateWithStreamErr)
	}
	return _cGPDFContentStreamCreateWithStream(stream, streamResources, parent), nil
}

// CGPDFContentStreamCreateWithStream creates a PDF content stream object from an existing PDF content stream object.
//
// It panics if CGPDFContentStreamCreateWithStream is unavailable at run time;
// use [TryCGPDFContentStreamCreateWithStream] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFContentStreamCreateWithStream(_:_:_:)
func CGPDFContentStreamCreateWithStream(stream CGPDFStreamRef, streamResources CGPDFDictionaryRef, parent CGPDFContentStreamRef) CGPDFContentStreamRef {
	result, callErr := TryCGPDFContentStreamCreateWithStream(stream, streamResources, parent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFContentStreamGetResource func(cs CGPDFContentStreamRef, category string, name string) CGPDFObjectRef
var _cGPDFContentStreamGetResourceErr error

// TryCGPDFContentStreamGetResource is like [CGPDFContentStreamGetResource] but returns an error
// instead of panicking if CGPDFContentStreamGetResource is unavailable at run time.
func TryCGPDFContentStreamGetResource(cs CGPDFContentStreamRef, category string, name string) (CGPDFObjectRef, error) {
	if _cGPDFContentStreamGetResource == nil {
		return *new(CGPDFObjectRef), symbolCallError("CGPDFContentStreamGetResource", "10.4", _cGPDFContentStreamGetResourceErr)
	}
	return _cGPDFContentStreamGetResource(cs, category, name), nil
}

// CGPDFContentStreamGetResource gets the specified resource from a PDF content stream object.
//
// It panics if CGPDFContentStreamGetResource is unavailable at run time;
// use [TryCGPDFContentStreamGetResource] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFContentStreamGetResource(_:_:_:)
func CGPDFContentStreamGetResource(cs CGPDFContentStreamRef, category string, name string) CGPDFObjectRef {
	result, callErr := TryCGPDFContentStreamGetResource(cs, category, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFContentStreamGetStreams func(cs CGPDFContentStreamRef) corefoundation.CFArrayRef
var _cGPDFContentStreamGetStreamsErr error

// TryCGPDFContentStreamGetStreams is like [CGPDFContentStreamGetStreams] but returns an error
// instead of panicking if CGPDFContentStreamGetStreams is unavailable at run time.
func TryCGPDFContentStreamGetStreams(cs CGPDFContentStreamRef) (corefoundation.CFArrayRef, error) {
	if _cGPDFContentStreamGetStreams == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("CGPDFContentStreamGetStreams", "10.4", _cGPDFContentStreamGetStreamsErr)
	}
	return _cGPDFContentStreamGetStreams(cs), nil
}

// CGPDFContentStreamGetStreams gets the array of PDF content streams contained in a PDF content stream object.
//
// It panics if CGPDFContentStreamGetStreams is unavailable at run time;
// use [TryCGPDFContentStreamGetStreams] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFContentStreamGetStreams(_:)
func CGPDFContentStreamGetStreams(cs CGPDFContentStreamRef) corefoundation.CFArrayRef {
	result, callErr := TryCGPDFContentStreamGetStreams(cs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFContentStreamRelease func(cs CGPDFContentStreamRef)
var _cGPDFContentStreamReleaseErr error

// TryCGPDFContentStreamRelease is like [CGPDFContentStreamRelease] but returns an error
// instead of panicking if CGPDFContentStreamRelease is unavailable at run time.
func TryCGPDFContentStreamRelease(cs CGPDFContentStreamRef) error {
	if _cGPDFContentStreamRelease == nil {
		return symbolCallError("CGPDFContentStreamRelease", "10.4", _cGPDFContentStreamReleaseErr)
	}
	_cGPDFContentStreamRelease(cs)
	return nil
}

// CGPDFContentStreamRelease decrements the retain count of a PDF content stream object.
//
// It panics if CGPDFContentStreamRelease is unavailable at run time;
// use [TryCGPDFContentStreamRelease] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFContentStreamRelease(_:)
func CGPDFContentStreamRelease(cs CGPDFContentStreamRef) {
	if callErr := TryCGPDFContentStreamRelease(cs); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFContentStreamRetain func(cs CGPDFContentStreamRef) CGPDFContentStreamRef
var _cGPDFContentStreamRetainErr error

// TryCGPDFContentStreamRetain is like [CGPDFContentStreamRetain] but returns an error
// instead of panicking if CGPDFContentStreamRetain is unavailable at run time.
func TryCGPDFContentStreamRetain(cs CGPDFContentStreamRef) (CGPDFContentStreamRef, error) {
	if _cGPDFContentStreamRetain == nil {
		return *new(CGPDFContentStreamRef), symbolCallError("CGPDFContentStreamRetain", "10.4", _cGPDFContentStreamRetainErr)
	}
	return _cGPDFContentStreamRetain(cs), nil
}

// CGPDFContentStreamRetain increments the retain count of a PDF content stream object.
//
// It panics if CGPDFContentStreamRetain is unavailable at run time;
// use [TryCGPDFContentStreamRetain] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFContentStreamRetain(_:)
func CGPDFContentStreamRetain(cs CGPDFContentStreamRef) CGPDFContentStreamRef {
	result, callErr := TryCGPDFContentStreamRetain(cs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFContextAddDestinationAtPoint func(context CGContextRef, name corefoundation.CFStringRef, point corefoundation.CGPoint)
var _cGPDFContextAddDestinationAtPointErr error

// TryCGPDFContextAddDestinationAtPoint is like [CGPDFContextAddDestinationAtPoint] but returns an error
// instead of panicking if CGPDFContextAddDestinationAtPoint is unavailable at run time.
func TryCGPDFContextAddDestinationAtPoint(context CGContextRef, name corefoundation.CFStringRef, point corefoundation.CGPoint) error {
	if _cGPDFContextAddDestinationAtPoint == nil {
		return symbolCallError("CGPDFContextAddDestinationAtPoint", "10.4", _cGPDFContextAddDestinationAtPointErr)
	}
	_cGPDFContextAddDestinationAtPoint(context, name, point)
	return nil
}

// CGPDFContextAddDestinationAtPoint sets a destination to jump to when a point in the current page of a PDF graphics context is clicked.
//
// It panics if CGPDFContextAddDestinationAtPoint is unavailable at run time;
// use [TryCGPDFContextAddDestinationAtPoint] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/addDestination(_:at:)
func CGPDFContextAddDestinationAtPoint(context CGContextRef, name corefoundation.CFStringRef, point corefoundation.CGPoint) {
	if callErr := TryCGPDFContextAddDestinationAtPoint(context, name, point); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFContextAddDocumentMetadata func(context CGContextRef, metadata corefoundation.CFDataRef)
var _cGPDFContextAddDocumentMetadataErr error

// TryCGPDFContextAddDocumentMetadata is like [CGPDFContextAddDocumentMetadata] but returns an error
// instead of panicking if CGPDFContextAddDocumentMetadata is unavailable at run time.
func TryCGPDFContextAddDocumentMetadata(context CGContextRef, metadata corefoundation.CFDataRef) error {
	if _cGPDFContextAddDocumentMetadata == nil {
		return symbolCallError("CGPDFContextAddDocumentMetadata", "10.7", _cGPDFContextAddDocumentMetadataErr)
	}
	_cGPDFContextAddDocumentMetadata(context, metadata)
	return nil
}

// CGPDFContextAddDocumentMetadata associates custom metadata with the PDF document.
//
// It panics if CGPDFContextAddDocumentMetadata is unavailable at run time;
// use [TryCGPDFContextAddDocumentMetadata] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/addDocumentMetadata(_:)
func CGPDFContextAddDocumentMetadata(context CGContextRef, metadata corefoundation.CFDataRef) {
	if callErr := TryCGPDFContextAddDocumentMetadata(context, metadata); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFContextBeginPage func(context CGContextRef, pageInfo corefoundation.CFDictionaryRef)
var _cGPDFContextBeginPageErr error

// TryCGPDFContextBeginPage is like [CGPDFContextBeginPage] but returns an error
// instead of panicking if CGPDFContextBeginPage is unavailable at run time.
func TryCGPDFContextBeginPage(context CGContextRef, pageInfo corefoundation.CFDictionaryRef) error {
	if _cGPDFContextBeginPage == nil {
		return symbolCallError("CGPDFContextBeginPage", "10.4", _cGPDFContextBeginPageErr)
	}
	_cGPDFContextBeginPage(context, pageInfo)
	return nil
}

// CGPDFContextBeginPage begins a new page in a PDF graphics context.
//
// It panics if CGPDFContextBeginPage is unavailable at run time;
// use [TryCGPDFContextBeginPage] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/beginPDFPage(_:)
func CGPDFContextBeginPage(context CGContextRef, pageInfo corefoundation.CFDictionaryRef) {
	if callErr := TryCGPDFContextBeginPage(context, pageInfo); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFContextBeginTag func(context CGContextRef, tagType CGPDFTagType, tagProperties corefoundation.CFDictionaryRef)
var _cGPDFContextBeginTagErr error

// TryCGPDFContextBeginTag is like [CGPDFContextBeginTag] but returns an error
// instead of panicking if CGPDFContextBeginTag is unavailable at run time.
func TryCGPDFContextBeginTag(context CGContextRef, tagType CGPDFTagType, tagProperties corefoundation.CFDictionaryRef) error {
	if _cGPDFContextBeginTag == nil {
		return symbolCallError("CGPDFContextBeginTag", "10.15", _cGPDFContextBeginTagErr)
	}
	_cGPDFContextBeginTag(context, tagType, tagProperties)
	return nil
}

// CGPDFContextBeginTag.
//
// It panics if CGPDFContextBeginTag is unavailable at run time;
// use [TryCGPDFContextBeginTag] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFContextBeginTag(_:_:_:)
func CGPDFContextBeginTag(context CGContextRef, tagType CGPDFTagType, tagProperties corefoundation.CFDictionaryRef) {
	if callErr := TryCGPDFContextBeginTag(context, tagType, tagProperties); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFContextClose func(context CGContextRef)
var _cGPDFContextCloseErr error

// TryCGPDFContextClose is like [CGPDFContextClose] but returns an error
// instead of panicking if CGPDFContextClose is unavailable at run time.
func TryCGPDFContextClose(context CGContextRef) error {
	if _cGPDFContextClose == nil {
		return symbolCallError("CGPDFContextClose", "10.5", _cGPDFContextCloseErr)
	}
	_cGPDFContextClose(context)
	return nil
}

// CGPDFContextClose closes a PDF document.
//
// It panics if CGPDFContextClose is unavailable at run time;
// use [TryCGPDFContextClose] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/closePDF()
func CGPDFContextClose(context CGContextRef) {
	if callErr := TryCGPDFContextClose(context); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFContextCreate func(consumer CGDataConsumerRef, mediaBox *corefoundation.CGRect, auxiliaryInfo corefoundation.CFDictionaryRef) CGContextRef
var _cGPDFContextCreateErr error

// TryCGPDFContextCreate is like [CGPDFContextCreate] but returns an error
// instead of panicking if CGPDFContextCreate is unavailable at run time.
func TryCGPDFContextCreate(consumer CGDataConsumerRef, mediaBox *corefoundation.CGRect, auxiliaryInfo corefoundation.CFDictionaryRef) (CGContextRef, error) {
	if _cGPDFContextCreate == nil {
		return *new(CGContextRef), symbolCallError("CGPDFContextCreate", "10.0", _cGPDFContextCreateErr)
	}
	return _cGPDFContextCreate(consumer, mediaBox, auxiliaryInfo), nil
}

// CGPDFContextCreate creates a PDF graphics context.
//
// It panics if CGPDFContextCreate is unavailable at run time;
// use [TryCGPDFContextCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/init(consumer:mediaBox:_:)
func CGPDFContextCreate(consumer CGDataConsumerRef, mediaBox *corefoundation.CGRect, auxiliaryInfo corefoundation.CFDictionaryRef) CGContextRef {
	result, callErr := TryCGPDFContextCreate(consumer, mediaBox, auxiliaryInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFContextCreateWithURL func(url corefoundation.CFURLRef, mediaBox *corefoundation.CGRect, auxiliaryInfo corefoundation.CFDictionaryRef) CGContextRef
var _cGPDFContextCreateWithURLErr error

// TryCGPDFContextCreateWithURL is like [CGPDFContextCreateWithURL] but returns an error
// instead of panicking if CGPDFContextCreateWithURL is unavailable at run time.
func TryCGPDFContextCreateWithURL(url corefoundation.CFURLRef, mediaBox *corefoundation.CGRect, auxiliaryInfo corefoundation.CFDictionaryRef) (CGContextRef, error) {
	if _cGPDFContextCreateWithURL == nil {
		return *new(CGContextRef), symbolCallError("CGPDFContextCreateWithURL", "10.0", _cGPDFContextCreateWithURLErr)
	}
	return _cGPDFContextCreateWithURL(url, mediaBox, auxiliaryInfo), nil
}

// CGPDFContextCreateWithURL creates a URL-based PDF graphics context.
//
// It panics if CGPDFContextCreateWithURL is unavailable at run time;
// use [TryCGPDFContextCreateWithURL] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/init(_:mediaBox:_:)
func CGPDFContextCreateWithURL(url corefoundation.CFURLRef, mediaBox *corefoundation.CGRect, auxiliaryInfo corefoundation.CFDictionaryRef) CGContextRef {
	result, callErr := TryCGPDFContextCreateWithURL(url, mediaBox, auxiliaryInfo)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFContextEndPage func(context CGContextRef)
var _cGPDFContextEndPageErr error

// TryCGPDFContextEndPage is like [CGPDFContextEndPage] but returns an error
// instead of panicking if CGPDFContextEndPage is unavailable at run time.
func TryCGPDFContextEndPage(context CGContextRef) error {
	if _cGPDFContextEndPage == nil {
		return symbolCallError("CGPDFContextEndPage", "10.4", _cGPDFContextEndPageErr)
	}
	_cGPDFContextEndPage(context)
	return nil
}

// CGPDFContextEndPage ends the current page in the PDF graphics context.
//
// It panics if CGPDFContextEndPage is unavailable at run time;
// use [TryCGPDFContextEndPage] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGContext/endPDFPage()
func CGPDFContextEndPage(context CGContextRef) {
	if callErr := TryCGPDFContextEndPage(context); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFContextEndTag func(context CGContextRef)
var _cGPDFContextEndTagErr error

// TryCGPDFContextEndTag is like [CGPDFContextEndTag] but returns an error
// instead of panicking if CGPDFContextEndTag is unavailable at run time.
func TryCGPDFContextEndTag(context CGContextRef) error {
	if _cGPDFContextEndTag == nil {
		return symbolCallError("CGPDFContextEndTag", "10.15", _cGPDFContextEndTagErr)
	}
	_cGPDFContextEndTag(context)
	return nil
}

// CGPDFContextEndTag.
//
// It panics if CGPDFContextEndTag is unavailable at run time;
// use [TryCGPDFContextEndTag] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFContextEndTag(_:)
func CGPDFContextEndTag(context CGContextRef) {
	if callErr := TryCGPDFContextEndTag(context); callErr != nil {
		panic(callErr)
	}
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

var _cGPDFContextSetIDTree func(context CGContextRef, IDTreeDictionary CGPDFDictionaryRef)
var _cGPDFContextSetIDTreeErr error

// TryCGPDFContextSetIDTree is like [CGPDFContextSetIDTree] but returns an error
// instead of panicking if CGPDFContextSetIDTree is unavailable at run time.
func TryCGPDFContextSetIDTree(context CGContextRef, IDTreeDictionary CGPDFDictionaryRef) error {
	if _cGPDFContextSetIDTree == nil {
		return symbolCallError("CGPDFContextSetIDTree", "", _cGPDFContextSetIDTreeErr)
	}
	_cGPDFContextSetIDTree(context, IDTreeDictionary)
	return nil
}

// CGPDFContextSetIDTree.
//
// It panics if CGPDFContextSetIDTree is unavailable at run time;
// use [TryCGPDFContextSetIDTree] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFContextSetIDTree(_:_:)
func CGPDFContextSetIDTree(context CGContextRef, IDTreeDictionary CGPDFDictionaryRef) {
	if callErr := TryCGPDFContextSetIDTree(context, IDTreeDictionary); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFContextSetOutline func(context CGContextRef, outline corefoundation.CFDictionaryRef)
var _cGPDFContextSetOutlineErr error

// TryCGPDFContextSetOutline is like [CGPDFContextSetOutline] but returns an error
// instead of panicking if CGPDFContextSetOutline is unavailable at run time.
func TryCGPDFContextSetOutline(context CGContextRef, outline corefoundation.CFDictionaryRef) error {
	if _cGPDFContextSetOutline == nil {
		return symbolCallError("CGPDFContextSetOutline", "10.13", _cGPDFContextSetOutlineErr)
	}
	_cGPDFContextSetOutline(context, outline)
	return nil
}

// CGPDFContextSetOutline.
//
// It panics if CGPDFContextSetOutline is unavailable at run time;
// use [TryCGPDFContextSetOutline] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFContextSetOutline(_:_:)
func CGPDFContextSetOutline(context CGContextRef, outline corefoundation.CFDictionaryRef) {
	if callErr := TryCGPDFContextSetOutline(context, outline); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFContextSetPageTagStructureTree func(context CGContextRef, pageTagStructureTreeDictionary corefoundation.CFDictionaryRef)
var _cGPDFContextSetPageTagStructureTreeErr error

// TryCGPDFContextSetPageTagStructureTree is like [CGPDFContextSetPageTagStructureTree] but returns an error
// instead of panicking if CGPDFContextSetPageTagStructureTree is unavailable at run time.
func TryCGPDFContextSetPageTagStructureTree(context CGContextRef, pageTagStructureTreeDictionary corefoundation.CFDictionaryRef) error {
	if _cGPDFContextSetPageTagStructureTree == nil {
		return symbolCallError("CGPDFContextSetPageTagStructureTree", "", _cGPDFContextSetPageTagStructureTreeErr)
	}
	_cGPDFContextSetPageTagStructureTree(context, pageTagStructureTreeDictionary)
	return nil
}

// CGPDFContextSetPageTagStructureTree.
//
// It panics if CGPDFContextSetPageTagStructureTree is unavailable at run time;
// use [TryCGPDFContextSetPageTagStructureTree] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFContextSetPageTagStructureTree(_:_:)
func CGPDFContextSetPageTagStructureTree(context CGContextRef, pageTagStructureTreeDictionary corefoundation.CFDictionaryRef) {
	if callErr := TryCGPDFContextSetPageTagStructureTree(context, pageTagStructureTreeDictionary); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFContextSetParentTree func(context CGContextRef, parentTreeDictionary CGPDFDictionaryRef)
var _cGPDFContextSetParentTreeErr error

// TryCGPDFContextSetParentTree is like [CGPDFContextSetParentTree] but returns an error
// instead of panicking if CGPDFContextSetParentTree is unavailable at run time.
func TryCGPDFContextSetParentTree(context CGContextRef, parentTreeDictionary CGPDFDictionaryRef) error {
	if _cGPDFContextSetParentTree == nil {
		return symbolCallError("CGPDFContextSetParentTree", "", _cGPDFContextSetParentTreeErr)
	}
	_cGPDFContextSetParentTree(context, parentTreeDictionary)
	return nil
}

// CGPDFContextSetParentTree.
//
// It panics if CGPDFContextSetParentTree is unavailable at run time;
// use [TryCGPDFContextSetParentTree] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFContextSetParentTree(_:_:)
func CGPDFContextSetParentTree(context CGContextRef, parentTreeDictionary CGPDFDictionaryRef) {
	if callErr := TryCGPDFContextSetParentTree(context, parentTreeDictionary); callErr != nil {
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

var _cGPDFDictionaryApplyBlock func(dict CGPDFDictionaryRef, block unsafe.Pointer, info unsafe.Pointer)
var _cGPDFDictionaryApplyBlockErr error

// TryCGPDFDictionaryApplyBlock is like [CGPDFDictionaryApplyBlock] but returns an error
// instead of panicking if CGPDFDictionaryApplyBlock is unavailable at run time.
func TryCGPDFDictionaryApplyBlock(dict CGPDFDictionaryRef, block CGPDFDictionaryApplierBlock, info unsafe.Pointer) error {
	if _cGPDFDictionaryApplyBlock == nil {
		return symbolCallError("CGPDFDictionaryApplyBlock", "10.14", _cGPDFDictionaryApplyBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *byte, blockArg1 *CGPDFObjectRef, blockArg2 unsafe.Pointer) bool {
		return block(objc.GoString(blockArg0), blockArg1, blockArg2)
	})
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	_cGPDFDictionaryApplyBlock(dict, _block0, info)
	return nil
}

// CGPDFDictionaryApplyBlock.
//
// It panics if CGPDFDictionaryApplyBlock is unavailable at run time;
// use [TryCGPDFDictionaryApplyBlock] to get an error instead.
//
// Introduced in macOS 10.14.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDictionaryApplyBlock(_:_:_:)
func CGPDFDictionaryApplyBlock(dict CGPDFDictionaryRef, block CGPDFDictionaryApplierBlock, info unsafe.Pointer) {
	if callErr := TryCGPDFDictionaryApplyBlock(dict, block, info); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFDictionaryApplyFunction func(dict CGPDFDictionaryRef, function CGPDFDictionaryApplierFunction, info unsafe.Pointer)
var _cGPDFDictionaryApplyFunctionErr error

// TryCGPDFDictionaryApplyFunction is like [CGPDFDictionaryApplyFunction] but returns an error
// instead of panicking if CGPDFDictionaryApplyFunction is unavailable at run time.
func TryCGPDFDictionaryApplyFunction(dict CGPDFDictionaryRef, function CGPDFDictionaryApplierFunction, info unsafe.Pointer) error {
	if _cGPDFDictionaryApplyFunction == nil {
		return symbolCallError("CGPDFDictionaryApplyFunction", "10.3", _cGPDFDictionaryApplyFunctionErr)
	}
	_cGPDFDictionaryApplyFunction(dict, function, info)
	return nil
}

// CGPDFDictionaryApplyFunction applies a function to each entry in a dictionary.
//
// It panics if CGPDFDictionaryApplyFunction is unavailable at run time;
// use [TryCGPDFDictionaryApplyFunction] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDictionaryApplyFunction(_:_:_:)
func CGPDFDictionaryApplyFunction(dict CGPDFDictionaryRef, function CGPDFDictionaryApplierFunction, info unsafe.Pointer) {
	if callErr := TryCGPDFDictionaryApplyFunction(dict, function, info); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFDictionaryGetArray func(dict CGPDFDictionaryRef, key string, value *CGPDFArrayRef) bool
var _cGPDFDictionaryGetArrayErr error

// TryCGPDFDictionaryGetArray is like [CGPDFDictionaryGetArray] but returns an error
// instead of panicking if CGPDFDictionaryGetArray is unavailable at run time.
func TryCGPDFDictionaryGetArray(dict CGPDFDictionaryRef, key string, value *CGPDFArrayRef) (bool, error) {
	if _cGPDFDictionaryGetArray == nil {
		return false, symbolCallError("CGPDFDictionaryGetArray", "10.3", _cGPDFDictionaryGetArrayErr)
	}
	return _cGPDFDictionaryGetArray(dict, key, value), nil
}

// CGPDFDictionaryGetArray returns whether there is a PDF array associated with a specified key in a PDF dictionary and, if so, retrieves that array.
//
// It panics if CGPDFDictionaryGetArray is unavailable at run time;
// use [TryCGPDFDictionaryGetArray] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDictionaryGetArray(_:_:_:)
func CGPDFDictionaryGetArray(dict CGPDFDictionaryRef, key string, value *CGPDFArrayRef) bool {
	result, callErr := TryCGPDFDictionaryGetArray(dict, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDictionaryGetBoolean func(dict CGPDFDictionaryRef, key string, value *CGPDFBoolean) bool
var _cGPDFDictionaryGetBooleanErr error

// TryCGPDFDictionaryGetBoolean is like [CGPDFDictionaryGetBoolean] but returns an error
// instead of panicking if CGPDFDictionaryGetBoolean is unavailable at run time.
func TryCGPDFDictionaryGetBoolean(dict CGPDFDictionaryRef, key string, value *CGPDFBoolean) (bool, error) {
	if _cGPDFDictionaryGetBoolean == nil {
		return false, symbolCallError("CGPDFDictionaryGetBoolean", "10.3", _cGPDFDictionaryGetBooleanErr)
	}
	return _cGPDFDictionaryGetBoolean(dict, key, value), nil
}

// CGPDFDictionaryGetBoolean returns whether there is a PDF Boolean value associated with a specified key in a PDF dictionary and, if so, retrieves the Boolean value.
//
// It panics if CGPDFDictionaryGetBoolean is unavailable at run time;
// use [TryCGPDFDictionaryGetBoolean] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDictionaryGetBoolean(_:_:_:)
func CGPDFDictionaryGetBoolean(dict CGPDFDictionaryRef, key string, value *CGPDFBoolean) bool {
	result, callErr := TryCGPDFDictionaryGetBoolean(dict, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDictionaryGetCount func(dict CGPDFDictionaryRef) uintptr
var _cGPDFDictionaryGetCountErr error

// TryCGPDFDictionaryGetCount is like [CGPDFDictionaryGetCount] but returns an error
// instead of panicking if CGPDFDictionaryGetCount is unavailable at run time.
func TryCGPDFDictionaryGetCount(dict CGPDFDictionaryRef) (uintptr, error) {
	if _cGPDFDictionaryGetCount == nil {
		return 0, symbolCallError("CGPDFDictionaryGetCount", "10.3", _cGPDFDictionaryGetCountErr)
	}
	return _cGPDFDictionaryGetCount(dict), nil
}

// CGPDFDictionaryGetCount returns the number of entries in a PDF dictionary.
//
// It panics if CGPDFDictionaryGetCount is unavailable at run time;
// use [TryCGPDFDictionaryGetCount] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDictionaryGetCount(_:)
func CGPDFDictionaryGetCount(dict CGPDFDictionaryRef) uintptr {
	result, callErr := TryCGPDFDictionaryGetCount(dict)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDictionaryGetDictionary func(dict CGPDFDictionaryRef, key string, value *CGPDFDictionaryRef) bool
var _cGPDFDictionaryGetDictionaryErr error

// TryCGPDFDictionaryGetDictionary is like [CGPDFDictionaryGetDictionary] but returns an error
// instead of panicking if CGPDFDictionaryGetDictionary is unavailable at run time.
func TryCGPDFDictionaryGetDictionary(dict CGPDFDictionaryRef, key string, value *CGPDFDictionaryRef) (bool, error) {
	if _cGPDFDictionaryGetDictionary == nil {
		return false, symbolCallError("CGPDFDictionaryGetDictionary", "10.3", _cGPDFDictionaryGetDictionaryErr)
	}
	return _cGPDFDictionaryGetDictionary(dict, key, value), nil
}

// CGPDFDictionaryGetDictionary returns whether there is another PDF dictionary associated with a specified key in a PDF dictionary and, if so, retrieves that dictionary.
//
// It panics if CGPDFDictionaryGetDictionary is unavailable at run time;
// use [TryCGPDFDictionaryGetDictionary] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDictionaryGetDictionary(_:_:_:)
func CGPDFDictionaryGetDictionary(dict CGPDFDictionaryRef, key string, value *CGPDFDictionaryRef) bool {
	result, callErr := TryCGPDFDictionaryGetDictionary(dict, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDictionaryGetInteger func(dict CGPDFDictionaryRef, key string, value *CGPDFInteger) bool
var _cGPDFDictionaryGetIntegerErr error

// TryCGPDFDictionaryGetInteger is like [CGPDFDictionaryGetInteger] but returns an error
// instead of panicking if CGPDFDictionaryGetInteger is unavailable at run time.
func TryCGPDFDictionaryGetInteger(dict CGPDFDictionaryRef, key string, value *CGPDFInteger) (bool, error) {
	if _cGPDFDictionaryGetInteger == nil {
		return false, symbolCallError("CGPDFDictionaryGetInteger", "10.3", _cGPDFDictionaryGetIntegerErr)
	}
	return _cGPDFDictionaryGetInteger(dict, key, value), nil
}

// CGPDFDictionaryGetInteger returns whether there is a PDF integer associated with a specified key in a PDF dictionary and, if so, retrieves that integer.
//
// It panics if CGPDFDictionaryGetInteger is unavailable at run time;
// use [TryCGPDFDictionaryGetInteger] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDictionaryGetInteger(_:_:_:)
func CGPDFDictionaryGetInteger(dict CGPDFDictionaryRef, key string, value *CGPDFInteger) bool {
	result, callErr := TryCGPDFDictionaryGetInteger(dict, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDictionaryGetName func(dict CGPDFDictionaryRef, key string, value **byte) bool
var _cGPDFDictionaryGetNameErr error

// TryCGPDFDictionaryGetName is like [CGPDFDictionaryGetName] but returns an error
// instead of panicking if CGPDFDictionaryGetName is unavailable at run time.
func TryCGPDFDictionaryGetName(dict CGPDFDictionaryRef, key string, value **byte) (bool, error) {
	if _cGPDFDictionaryGetName == nil {
		return false, symbolCallError("CGPDFDictionaryGetName", "10.3", _cGPDFDictionaryGetNameErr)
	}
	return _cGPDFDictionaryGetName(dict, key, value), nil
}

// CGPDFDictionaryGetName returns whether an object with a specified key in a PDF dictionary is a PDF name reference (represented as a constant C string) and, if so, retrieves that name.
//
// It panics if CGPDFDictionaryGetName is unavailable at run time;
// use [TryCGPDFDictionaryGetName] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDictionaryGetName(_:_:_:)
func CGPDFDictionaryGetName(dict CGPDFDictionaryRef, key string, value **byte) bool {
	result, callErr := TryCGPDFDictionaryGetName(dict, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDictionaryGetNumber func(dict CGPDFDictionaryRef, key string, value *CGPDFReal) bool
var _cGPDFDictionaryGetNumberErr error

// TryCGPDFDictionaryGetNumber is like [CGPDFDictionaryGetNumber] but returns an error
// instead of panicking if CGPDFDictionaryGetNumber is unavailable at run time.
func TryCGPDFDictionaryGetNumber(dict CGPDFDictionaryRef, key string, value *CGPDFReal) (bool, error) {
	if _cGPDFDictionaryGetNumber == nil {
		return false, symbolCallError("CGPDFDictionaryGetNumber", "10.3", _cGPDFDictionaryGetNumberErr)
	}
	return _cGPDFDictionaryGetNumber(dict, key, value), nil
}

// CGPDFDictionaryGetNumber returns whether there is a PDF number associated with a specified key in a PDF dictionary and, if so, retrieves that number.
//
// It panics if CGPDFDictionaryGetNumber is unavailable at run time;
// use [TryCGPDFDictionaryGetNumber] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDictionaryGetNumber(_:_:_:)
func CGPDFDictionaryGetNumber(dict CGPDFDictionaryRef, key string, value *CGPDFReal) bool {
	result, callErr := TryCGPDFDictionaryGetNumber(dict, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDictionaryGetObject func(dict CGPDFDictionaryRef, key string, value *CGPDFObjectRef) bool
var _cGPDFDictionaryGetObjectErr error

// TryCGPDFDictionaryGetObject is like [CGPDFDictionaryGetObject] but returns an error
// instead of panicking if CGPDFDictionaryGetObject is unavailable at run time.
func TryCGPDFDictionaryGetObject(dict CGPDFDictionaryRef, key string, value *CGPDFObjectRef) (bool, error) {
	if _cGPDFDictionaryGetObject == nil {
		return false, symbolCallError("CGPDFDictionaryGetObject", "10.3", _cGPDFDictionaryGetObjectErr)
	}
	return _cGPDFDictionaryGetObject(dict, key, value), nil
}

// CGPDFDictionaryGetObject returns whether there is a PDF object associated with a specified key in a PDF dictionary and, if so, retrieves that object.
//
// It panics if CGPDFDictionaryGetObject is unavailable at run time;
// use [TryCGPDFDictionaryGetObject] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDictionaryGetObject(_:_:_:)
func CGPDFDictionaryGetObject(dict CGPDFDictionaryRef, key string, value *CGPDFObjectRef) bool {
	result, callErr := TryCGPDFDictionaryGetObject(dict, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDictionaryGetStream func(dict CGPDFDictionaryRef, key string, value *CGPDFStreamRef) bool
var _cGPDFDictionaryGetStreamErr error

// TryCGPDFDictionaryGetStream is like [CGPDFDictionaryGetStream] but returns an error
// instead of panicking if CGPDFDictionaryGetStream is unavailable at run time.
func TryCGPDFDictionaryGetStream(dict CGPDFDictionaryRef, key string, value *CGPDFStreamRef) (bool, error) {
	if _cGPDFDictionaryGetStream == nil {
		return false, symbolCallError("CGPDFDictionaryGetStream", "10.3", _cGPDFDictionaryGetStreamErr)
	}
	return _cGPDFDictionaryGetStream(dict, key, value), nil
}

// CGPDFDictionaryGetStream returns whether there is a PDF stream associated with a specified key in a PDF dictionary and, if so, retrieves that stream.
//
// It panics if CGPDFDictionaryGetStream is unavailable at run time;
// use [TryCGPDFDictionaryGetStream] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDictionaryGetStream(_:_:_:)
func CGPDFDictionaryGetStream(dict CGPDFDictionaryRef, key string, value *CGPDFStreamRef) bool {
	result, callErr := TryCGPDFDictionaryGetStream(dict, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDictionaryGetString func(dict CGPDFDictionaryRef, key string, value *CGPDFStringRef) bool
var _cGPDFDictionaryGetStringErr error

// TryCGPDFDictionaryGetString is like [CGPDFDictionaryGetString] but returns an error
// instead of panicking if CGPDFDictionaryGetString is unavailable at run time.
func TryCGPDFDictionaryGetString(dict CGPDFDictionaryRef, key string, value *CGPDFStringRef) (bool, error) {
	if _cGPDFDictionaryGetString == nil {
		return false, symbolCallError("CGPDFDictionaryGetString", "10.3", _cGPDFDictionaryGetStringErr)
	}
	return _cGPDFDictionaryGetString(dict, key, value), nil
}

// CGPDFDictionaryGetString returns whether there is a PDF string associated with a specified key in a PDF dictionary and, if so, retrieves that string.
//
// It panics if CGPDFDictionaryGetString is unavailable at run time;
// use [TryCGPDFDictionaryGetString] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDictionaryGetString(_:_:_:)
func CGPDFDictionaryGetString(dict CGPDFDictionaryRef, key string, value *CGPDFStringRef) bool {
	result, callErr := TryCGPDFDictionaryGetString(dict, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentAllowsCopying func(document CGPDFDocumentRef) bool
var _cGPDFDocumentAllowsCopyingErr error

// TryCGPDFDocumentAllowsCopying is like [CGPDFDocumentAllowsCopying] but returns an error
// instead of panicking if CGPDFDocumentAllowsCopying is unavailable at run time.
func TryCGPDFDocumentAllowsCopying(document CGPDFDocumentRef) (bool, error) {
	if _cGPDFDocumentAllowsCopying == nil {
		return false, symbolCallError("CGPDFDocumentAllowsCopying", "10.2", _cGPDFDocumentAllowsCopyingErr)
	}
	return _cGPDFDocumentAllowsCopying(document), nil
}

// CGPDFDocumentAllowsCopying returns whether the specified PDF document allows copying.
//
// It panics if CGPDFDocumentAllowsCopying is unavailable at run time;
// use [TryCGPDFDocumentAllowsCopying] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/allowsCopying
func CGPDFDocumentAllowsCopying(document CGPDFDocumentRef) bool {
	result, callErr := TryCGPDFDocumentAllowsCopying(document)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentAllowsPrinting func(document CGPDFDocumentRef) bool
var _cGPDFDocumentAllowsPrintingErr error

// TryCGPDFDocumentAllowsPrinting is like [CGPDFDocumentAllowsPrinting] but returns an error
// instead of panicking if CGPDFDocumentAllowsPrinting is unavailable at run time.
func TryCGPDFDocumentAllowsPrinting(document CGPDFDocumentRef) (bool, error) {
	if _cGPDFDocumentAllowsPrinting == nil {
		return false, symbolCallError("CGPDFDocumentAllowsPrinting", "10.2", _cGPDFDocumentAllowsPrintingErr)
	}
	return _cGPDFDocumentAllowsPrinting(document), nil
}

// CGPDFDocumentAllowsPrinting returns whether a PDF document allows printing.
//
// It panics if CGPDFDocumentAllowsPrinting is unavailable at run time;
// use [TryCGPDFDocumentAllowsPrinting] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/allowsPrinting
func CGPDFDocumentAllowsPrinting(document CGPDFDocumentRef) bool {
	result, callErr := TryCGPDFDocumentAllowsPrinting(document)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentCreateWithProvider func(provider CGDataProviderRef) CGPDFDocumentRef
var _cGPDFDocumentCreateWithProviderErr error

// TryCGPDFDocumentCreateWithProvider is like [CGPDFDocumentCreateWithProvider] but returns an error
// instead of panicking if CGPDFDocumentCreateWithProvider is unavailable at run time.
func TryCGPDFDocumentCreateWithProvider(provider CGDataProviderRef) (CGPDFDocumentRef, error) {
	if _cGPDFDocumentCreateWithProvider == nil {
		return *new(CGPDFDocumentRef), symbolCallError("CGPDFDocumentCreateWithProvider", "10.0", _cGPDFDocumentCreateWithProviderErr)
	}
	return _cGPDFDocumentCreateWithProvider(provider), nil
}

// CGPDFDocumentCreateWithProvider creates a Core Graphics PDF document using a data provider.
//
// It panics if CGPDFDocumentCreateWithProvider is unavailable at run time;
// use [TryCGPDFDocumentCreateWithProvider] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/init(_:)-gbq6
func CGPDFDocumentCreateWithProvider(provider CGDataProviderRef) CGPDFDocumentRef {
	result, callErr := TryCGPDFDocumentCreateWithProvider(provider)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentCreateWithURL func(url corefoundation.CFURLRef) CGPDFDocumentRef
var _cGPDFDocumentCreateWithURLErr error

// TryCGPDFDocumentCreateWithURL is like [CGPDFDocumentCreateWithURL] but returns an error
// instead of panicking if CGPDFDocumentCreateWithURL is unavailable at run time.
func TryCGPDFDocumentCreateWithURL(url corefoundation.CFURLRef) (CGPDFDocumentRef, error) {
	if _cGPDFDocumentCreateWithURL == nil {
		return *new(CGPDFDocumentRef), symbolCallError("CGPDFDocumentCreateWithURL", "10.0", _cGPDFDocumentCreateWithURLErr)
	}
	return _cGPDFDocumentCreateWithURL(url), nil
}

// CGPDFDocumentCreateWithURL creates a Core Graphics PDF document using data specified by a URL.
//
// It panics if CGPDFDocumentCreateWithURL is unavailable at run time;
// use [TryCGPDFDocumentCreateWithURL] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/init(_:)-2gtsd
func CGPDFDocumentCreateWithURL(url corefoundation.CFURLRef) CGPDFDocumentRef {
	result, callErr := TryCGPDFDocumentCreateWithURL(url)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentGetAccessPermissions func(document CGPDFDocumentRef) CGPDFAccessPermissions
var _cGPDFDocumentGetAccessPermissionsErr error

// TryCGPDFDocumentGetAccessPermissions is like [CGPDFDocumentGetAccessPermissions] but returns an error
// instead of panicking if CGPDFDocumentGetAccessPermissions is unavailable at run time.
func TryCGPDFDocumentGetAccessPermissions(document CGPDFDocumentRef) (CGPDFAccessPermissions, error) {
	if _cGPDFDocumentGetAccessPermissions == nil {
		return *new(CGPDFAccessPermissions), symbolCallError("CGPDFDocumentGetAccessPermissions", "10.13", _cGPDFDocumentGetAccessPermissionsErr)
	}
	return _cGPDFDocumentGetAccessPermissions(document), nil
}

// CGPDFDocumentGetAccessPermissions.
//
// It panics if CGPDFDocumentGetAccessPermissions is unavailable at run time;
// use [TryCGPDFDocumentGetAccessPermissions] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/accessPermissions
func CGPDFDocumentGetAccessPermissions(document CGPDFDocumentRef) CGPDFAccessPermissions {
	result, callErr := TryCGPDFDocumentGetAccessPermissions(document)
	if callErr != nil {
		panic(callErr)
	}
	return result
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

var _cGPDFDocumentGetCatalog func(document CGPDFDocumentRef) CGPDFDictionaryRef
var _cGPDFDocumentGetCatalogErr error

// TryCGPDFDocumentGetCatalog is like [CGPDFDocumentGetCatalog] but returns an error
// instead of panicking if CGPDFDocumentGetCatalog is unavailable at run time.
func TryCGPDFDocumentGetCatalog(document CGPDFDocumentRef) (CGPDFDictionaryRef, error) {
	if _cGPDFDocumentGetCatalog == nil {
		return *new(CGPDFDictionaryRef), symbolCallError("CGPDFDocumentGetCatalog", "10.3", _cGPDFDocumentGetCatalogErr)
	}
	return _cGPDFDocumentGetCatalog(document), nil
}

// CGPDFDocumentGetCatalog returns the document catalog of a Core Graphics PDF document.
//
// It panics if CGPDFDocumentGetCatalog is unavailable at run time;
// use [TryCGPDFDocumentGetCatalog] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/catalog
func CGPDFDocumentGetCatalog(document CGPDFDocumentRef) CGPDFDictionaryRef {
	result, callErr := TryCGPDFDocumentGetCatalog(document)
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

var _cGPDFDocumentGetID func(document CGPDFDocumentRef) CGPDFArrayRef
var _cGPDFDocumentGetIDErr error

// TryCGPDFDocumentGetID is like [CGPDFDocumentGetID] but returns an error
// instead of panicking if CGPDFDocumentGetID is unavailable at run time.
func TryCGPDFDocumentGetID(document CGPDFDocumentRef) (CGPDFArrayRef, error) {
	if _cGPDFDocumentGetID == nil {
		return *new(CGPDFArrayRef), symbolCallError("CGPDFDocumentGetID", "10.4", _cGPDFDocumentGetIDErr)
	}
	return _cGPDFDocumentGetID(document), nil
}

// CGPDFDocumentGetID gets the file identifier for a PDF document.
//
// It panics if CGPDFDocumentGetID is unavailable at run time;
// use [TryCGPDFDocumentGetID] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/fileIdentifier
func CGPDFDocumentGetID(document CGPDFDocumentRef) CGPDFArrayRef {
	result, callErr := TryCGPDFDocumentGetID(document)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentGetInfo func(document CGPDFDocumentRef) CGPDFDictionaryRef
var _cGPDFDocumentGetInfoErr error

// TryCGPDFDocumentGetInfo is like [CGPDFDocumentGetInfo] but returns an error
// instead of panicking if CGPDFDocumentGetInfo is unavailable at run time.
func TryCGPDFDocumentGetInfo(document CGPDFDocumentRef) (CGPDFDictionaryRef, error) {
	if _cGPDFDocumentGetInfo == nil {
		return *new(CGPDFDictionaryRef), symbolCallError("CGPDFDocumentGetInfo", "10.4", _cGPDFDocumentGetInfoErr)
	}
	return _cGPDFDocumentGetInfo(document), nil
}

// CGPDFDocumentGetInfo gets the information dictionary for a PDF document.
//
// It panics if CGPDFDocumentGetInfo is unavailable at run time;
// use [TryCGPDFDocumentGetInfo] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/info
func CGPDFDocumentGetInfo(document CGPDFDocumentRef) CGPDFDictionaryRef {
	result, callErr := TryCGPDFDocumentGetInfo(document)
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

var _cGPDFDocumentGetNumberOfPages func(document CGPDFDocumentRef) uintptr
var _cGPDFDocumentGetNumberOfPagesErr error

// TryCGPDFDocumentGetNumberOfPages is like [CGPDFDocumentGetNumberOfPages] but returns an error
// instead of panicking if CGPDFDocumentGetNumberOfPages is unavailable at run time.
func TryCGPDFDocumentGetNumberOfPages(document CGPDFDocumentRef) (uintptr, error) {
	if _cGPDFDocumentGetNumberOfPages == nil {
		return 0, symbolCallError("CGPDFDocumentGetNumberOfPages", "10.0", _cGPDFDocumentGetNumberOfPagesErr)
	}
	return _cGPDFDocumentGetNumberOfPages(document), nil
}

// CGPDFDocumentGetNumberOfPages returns the number of pages in a PDF document.
//
// It panics if CGPDFDocumentGetNumberOfPages is unavailable at run time;
// use [TryCGPDFDocumentGetNumberOfPages] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/numberOfPages
func CGPDFDocumentGetNumberOfPages(document CGPDFDocumentRef) uintptr {
	result, callErr := TryCGPDFDocumentGetNumberOfPages(document)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentGetOutline func(document CGPDFDocumentRef) corefoundation.CFDictionaryRef
var _cGPDFDocumentGetOutlineErr error

// TryCGPDFDocumentGetOutline is like [CGPDFDocumentGetOutline] but returns an error
// instead of panicking if CGPDFDocumentGetOutline is unavailable at run time.
func TryCGPDFDocumentGetOutline(document CGPDFDocumentRef) (corefoundation.CFDictionaryRef, error) {
	if _cGPDFDocumentGetOutline == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CGPDFDocumentGetOutline", "10.13", _cGPDFDocumentGetOutlineErr)
	}
	return _cGPDFDocumentGetOutline(document), nil
}

// CGPDFDocumentGetOutline.
//
// It panics if CGPDFDocumentGetOutline is unavailable at run time;
// use [TryCGPDFDocumentGetOutline] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/outline
func CGPDFDocumentGetOutline(document CGPDFDocumentRef) corefoundation.CFDictionaryRef {
	result, callErr := TryCGPDFDocumentGetOutline(document)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentGetPage func(document CGPDFDocumentRef, pageNumber uintptr) CGPDFPageRef
var _cGPDFDocumentGetPageErr error

// TryCGPDFDocumentGetPage is like [CGPDFDocumentGetPage] but returns an error
// instead of panicking if CGPDFDocumentGetPage is unavailable at run time.
func TryCGPDFDocumentGetPage(document CGPDFDocumentRef, pageNumber uintptr) (CGPDFPageRef, error) {
	if _cGPDFDocumentGetPage == nil {
		return *new(CGPDFPageRef), symbolCallError("CGPDFDocumentGetPage", "10.3", _cGPDFDocumentGetPageErr)
	}
	return _cGPDFDocumentGetPage(document, pageNumber), nil
}

// CGPDFDocumentGetPage returns a page from a Core Graphics PDF document.
//
// It panics if CGPDFDocumentGetPage is unavailable at run time;
// use [TryCGPDFDocumentGetPage] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/page(at:)
func CGPDFDocumentGetPage(document CGPDFDocumentRef, pageNumber uintptr) CGPDFPageRef {
	result, callErr := TryCGPDFDocumentGetPage(document, pageNumber)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentGetRotationAngle func(document CGPDFDocumentRef, page int32) int32
var _cGPDFDocumentGetRotationAngleErr error

// TryCGPDFDocumentGetRotationAngle is like [CGPDFDocumentGetRotationAngle] but returns an error
// instead of panicking if CGPDFDocumentGetRotationAngle is unavailable at run time.
func TryCGPDFDocumentGetRotationAngle(document CGPDFDocumentRef, page int32) (int32, error) {
	if _cGPDFDocumentGetRotationAngle == nil {
		return 0, symbolCallError("CGPDFDocumentGetRotationAngle", "10.0", _cGPDFDocumentGetRotationAngleErr)
	}
	return _cGPDFDocumentGetRotationAngle(document, page), nil
}

// CGPDFDocumentGetRotationAngle returns the rotation angle of a page in a PDF document.
//
// It panics if CGPDFDocumentGetRotationAngle is unavailable at run time;
// use [TryCGPDFDocumentGetRotationAngle] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocumentGetRotationAngle
func CGPDFDocumentGetRotationAngle(document CGPDFDocumentRef, page int32) int32 {
	result, callErr := TryCGPDFDocumentGetRotationAngle(document, page)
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

var _cGPDFDocumentGetTypeIDSymbol uintptr
var _cGPDFDocumentGetTypeIDErr error

// TryCGPDFDocumentGetTypeID is like [CGPDFDocumentGetTypeID] but returns an error
// instead of panicking if CGPDFDocumentGetTypeID is unavailable at run time.
func TryCGPDFDocumentGetTypeID() (uint, error) {
	if _cGPDFDocumentGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGPDFDocumentGetTypeID", "10.2", _cGPDFDocumentGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGPDFDocumentGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGPDFDocumentGetTypeID returns the type identifier for Core Graphics PDF documents.
//
// It panics if CGPDFDocumentGetTypeID is unavailable at run time;
// use [TryCGPDFDocumentGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/typeID
func CGPDFDocumentGetTypeID() uint {
	result, callErr := TryCGPDFDocumentGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentGetVersion func(document CGPDFDocumentRef, majorVersion *int32, minorVersion *int32)
var _cGPDFDocumentGetVersionErr error

// TryCGPDFDocumentGetVersion is like [CGPDFDocumentGetVersion] but returns an error
// instead of panicking if CGPDFDocumentGetVersion is unavailable at run time.
func TryCGPDFDocumentGetVersion(document CGPDFDocumentRef, majorVersion *int32, minorVersion *int32) error {
	if _cGPDFDocumentGetVersion == nil {
		return symbolCallError("CGPDFDocumentGetVersion", "10.3", _cGPDFDocumentGetVersionErr)
	}
	_cGPDFDocumentGetVersion(document, majorVersion, minorVersion)
	return nil
}

// CGPDFDocumentGetVersion returns the major and minor version numbers of a Core Graphics PDF document.
//
// It panics if CGPDFDocumentGetVersion is unavailable at run time;
// use [TryCGPDFDocumentGetVersion] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/getVersion(majorVersion:minorVersion:)
func CGPDFDocumentGetVersion(document CGPDFDocumentRef, majorVersion *int32, minorVersion *int32) {
	if callErr := TryCGPDFDocumentGetVersion(document, majorVersion, minorVersion); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFDocumentIsEncrypted func(document CGPDFDocumentRef) bool
var _cGPDFDocumentIsEncryptedErr error

// TryCGPDFDocumentIsEncrypted is like [CGPDFDocumentIsEncrypted] but returns an error
// instead of panicking if CGPDFDocumentIsEncrypted is unavailable at run time.
func TryCGPDFDocumentIsEncrypted(document CGPDFDocumentRef) (bool, error) {
	if _cGPDFDocumentIsEncrypted == nil {
		return false, symbolCallError("CGPDFDocumentIsEncrypted", "10.2", _cGPDFDocumentIsEncryptedErr)
	}
	return _cGPDFDocumentIsEncrypted(document), nil
}

// CGPDFDocumentIsEncrypted returns whether the specified PDF file is encrypted.
//
// It panics if CGPDFDocumentIsEncrypted is unavailable at run time;
// use [TryCGPDFDocumentIsEncrypted] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/isEncrypted
func CGPDFDocumentIsEncrypted(document CGPDFDocumentRef) bool {
	result, callErr := TryCGPDFDocumentIsEncrypted(document)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentIsUnlocked func(document CGPDFDocumentRef) bool
var _cGPDFDocumentIsUnlockedErr error

// TryCGPDFDocumentIsUnlocked is like [CGPDFDocumentIsUnlocked] but returns an error
// instead of panicking if CGPDFDocumentIsUnlocked is unavailable at run time.
func TryCGPDFDocumentIsUnlocked(document CGPDFDocumentRef) (bool, error) {
	if _cGPDFDocumentIsUnlocked == nil {
		return false, symbolCallError("CGPDFDocumentIsUnlocked", "10.2", _cGPDFDocumentIsUnlockedErr)
	}
	return _cGPDFDocumentIsUnlocked(document), nil
}

// CGPDFDocumentIsUnlocked returns whether the specified PDF document is currently unlocked.
//
// It panics if CGPDFDocumentIsUnlocked is unavailable at run time;
// use [TryCGPDFDocumentIsUnlocked] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/isUnlocked
func CGPDFDocumentIsUnlocked(document CGPDFDocumentRef) bool {
	result, callErr := TryCGPDFDocumentIsUnlocked(document)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentRelease func(document CGPDFDocumentRef)
var _cGPDFDocumentReleaseErr error

// TryCGPDFDocumentRelease is like [CGPDFDocumentRelease] but returns an error
// instead of panicking if CGPDFDocumentRelease is unavailable at run time.
func TryCGPDFDocumentRelease(document CGPDFDocumentRef) error {
	if _cGPDFDocumentRelease == nil {
		return symbolCallError("CGPDFDocumentRelease", "10.0", _cGPDFDocumentReleaseErr)
	}
	_cGPDFDocumentRelease(document)
	return nil
}

// CGPDFDocumentRelease decrements the retain count of a PDF document.
//
// It panics if CGPDFDocumentRelease is unavailable at run time;
// use [TryCGPDFDocumentRelease] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocumentRelease
func CGPDFDocumentRelease(document CGPDFDocumentRef) {
	if callErr := TryCGPDFDocumentRelease(document); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFDocumentRetain func(document CGPDFDocumentRef) CGPDFDocumentRef
var _cGPDFDocumentRetainErr error

// TryCGPDFDocumentRetain is like [CGPDFDocumentRetain] but returns an error
// instead of panicking if CGPDFDocumentRetain is unavailable at run time.
func TryCGPDFDocumentRetain(document CGPDFDocumentRef) (CGPDFDocumentRef, error) {
	if _cGPDFDocumentRetain == nil {
		return *new(CGPDFDocumentRef), symbolCallError("CGPDFDocumentRetain", "10.0", _cGPDFDocumentRetainErr)
	}
	return _cGPDFDocumentRetain(document), nil
}

// CGPDFDocumentRetain increments the retain count of a Core Graphics PDF document.
//
// It panics if CGPDFDocumentRetain is unavailable at run time;
// use [TryCGPDFDocumentRetain] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocumentRetain
func CGPDFDocumentRetain(document CGPDFDocumentRef) CGPDFDocumentRef {
	result, callErr := TryCGPDFDocumentRetain(document)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFDocumentUnlockWithPassword func(document CGPDFDocumentRef, password string) bool
var _cGPDFDocumentUnlockWithPasswordErr error

// TryCGPDFDocumentUnlockWithPassword is like [CGPDFDocumentUnlockWithPassword] but returns an error
// instead of panicking if CGPDFDocumentUnlockWithPassword is unavailable at run time.
func TryCGPDFDocumentUnlockWithPassword(document CGPDFDocumentRef, password string) (bool, error) {
	if _cGPDFDocumentUnlockWithPassword == nil {
		return false, symbolCallError("CGPDFDocumentUnlockWithPassword", "10.2", _cGPDFDocumentUnlockWithPasswordErr)
	}
	return _cGPDFDocumentUnlockWithPassword(document, password), nil
}

// CGPDFDocumentUnlockWithPassword unlocks an encrypted PDF document when a valid password is supplied.
//
// It panics if CGPDFDocumentUnlockWithPassword is unavailable at run time;
// use [TryCGPDFDocumentUnlockWithPassword] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFDocument/unlockWithPassword(_:)
func CGPDFDocumentUnlockWithPassword(document CGPDFDocumentRef, password string) bool {
	result, callErr := TryCGPDFDocumentUnlockWithPassword(document, password)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFObjectGetType func(object CGPDFObjectRef) CGPDFObjectType
var _cGPDFObjectGetTypeErr error

// TryCGPDFObjectGetType is like [CGPDFObjectGetType] but returns an error
// instead of panicking if CGPDFObjectGetType is unavailable at run time.
func TryCGPDFObjectGetType(object CGPDFObjectRef) (CGPDFObjectType, error) {
	if _cGPDFObjectGetType == nil {
		return *new(CGPDFObjectType), symbolCallError("CGPDFObjectGetType", "10.3", _cGPDFObjectGetTypeErr)
	}
	return _cGPDFObjectGetType(object), nil
}

// CGPDFObjectGetType returns the PDF type identifier of an object.
//
// It panics if CGPDFObjectGetType is unavailable at run time;
// use [TryCGPDFObjectGetType] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFObjectGetType(_:)
func CGPDFObjectGetType(object CGPDFObjectRef) CGPDFObjectType {
	result, callErr := TryCGPDFObjectGetType(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFObjectGetValue func(object CGPDFObjectRef, type_ CGPDFObjectType, value unsafe.Pointer) bool
var _cGPDFObjectGetValueErr error

// TryCGPDFObjectGetValue is like [CGPDFObjectGetValue] but returns an error
// instead of panicking if CGPDFObjectGetValue is unavailable at run time.
func TryCGPDFObjectGetValue(object CGPDFObjectRef, type_ CGPDFObjectType, value unsafe.Pointer) (bool, error) {
	if _cGPDFObjectGetValue == nil {
		return false, symbolCallError("CGPDFObjectGetValue", "10.3", _cGPDFObjectGetValueErr)
	}
	return _cGPDFObjectGetValue(object, type_, value), nil
}

// CGPDFObjectGetValue returns whether an object is of a given type and if it is, retrieves its value.
//
// It panics if CGPDFObjectGetValue is unavailable at run time;
// use [TryCGPDFObjectGetValue] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFObjectGetValue(_:_:_:)
func CGPDFObjectGetValue(object CGPDFObjectRef, type_ CGPDFObjectType, value unsafe.Pointer) bool {
	result, callErr := TryCGPDFObjectGetValue(object, type_, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFOperatorTableCreate func() CGPDFOperatorTableRef
var _cGPDFOperatorTableCreateErr error

// TryCGPDFOperatorTableCreate is like [CGPDFOperatorTableCreate] but returns an error
// instead of panicking if CGPDFOperatorTableCreate is unavailable at run time.
func TryCGPDFOperatorTableCreate() (CGPDFOperatorTableRef, error) {
	if _cGPDFOperatorTableCreate == nil {
		return *new(CGPDFOperatorTableRef), symbolCallError("CGPDFOperatorTableCreate", "10.4", _cGPDFOperatorTableCreateErr)
	}
	return _cGPDFOperatorTableCreate(), nil
}

// CGPDFOperatorTableCreate creates an empty PDF operator table.
//
// It panics if CGPDFOperatorTableCreate is unavailable at run time;
// use [TryCGPDFOperatorTableCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFOperatorTableCreate()
func CGPDFOperatorTableCreate() CGPDFOperatorTableRef {
	result, callErr := TryCGPDFOperatorTableCreate()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFOperatorTableRelease func(table CGPDFOperatorTableRef)
var _cGPDFOperatorTableReleaseErr error

// TryCGPDFOperatorTableRelease is like [CGPDFOperatorTableRelease] but returns an error
// instead of panicking if CGPDFOperatorTableRelease is unavailable at run time.
func TryCGPDFOperatorTableRelease(table CGPDFOperatorTableRef) error {
	if _cGPDFOperatorTableRelease == nil {
		return symbolCallError("CGPDFOperatorTableRelease", "10.4", _cGPDFOperatorTableReleaseErr)
	}
	_cGPDFOperatorTableRelease(table)
	return nil
}

// CGPDFOperatorTableRelease decrements the retain count of a CGPDFOperatorTable object.
//
// It panics if CGPDFOperatorTableRelease is unavailable at run time;
// use [TryCGPDFOperatorTableRelease] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFOperatorTableRelease(_:)
func CGPDFOperatorTableRelease(table CGPDFOperatorTableRef) {
	if callErr := TryCGPDFOperatorTableRelease(table); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFOperatorTableRetain func(table CGPDFOperatorTableRef) CGPDFOperatorTableRef
var _cGPDFOperatorTableRetainErr error

// TryCGPDFOperatorTableRetain is like [CGPDFOperatorTableRetain] but returns an error
// instead of panicking if CGPDFOperatorTableRetain is unavailable at run time.
func TryCGPDFOperatorTableRetain(table CGPDFOperatorTableRef) (CGPDFOperatorTableRef, error) {
	if _cGPDFOperatorTableRetain == nil {
		return *new(CGPDFOperatorTableRef), symbolCallError("CGPDFOperatorTableRetain", "10.4", _cGPDFOperatorTableRetainErr)
	}
	return _cGPDFOperatorTableRetain(table), nil
}

// CGPDFOperatorTableRetain increments the retain count of a CGPDFOperatorTable object.
//
// It panics if CGPDFOperatorTableRetain is unavailable at run time;
// use [TryCGPDFOperatorTableRetain] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFOperatorTableRetain(_:)
func CGPDFOperatorTableRetain(table CGPDFOperatorTableRef) CGPDFOperatorTableRef {
	result, callErr := TryCGPDFOperatorTableRetain(table)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFOperatorTableSetCallback func(table CGPDFOperatorTableRef, name string, callback CGPDFOperatorCallback)
var _cGPDFOperatorTableSetCallbackErr error

// TryCGPDFOperatorTableSetCallback is like [CGPDFOperatorTableSetCallback] but returns an error
// instead of panicking if CGPDFOperatorTableSetCallback is unavailable at run time.
func TryCGPDFOperatorTableSetCallback(table CGPDFOperatorTableRef, name string, callback CGPDFOperatorCallback) error {
	if _cGPDFOperatorTableSetCallback == nil {
		return symbolCallError("CGPDFOperatorTableSetCallback", "10.4", _cGPDFOperatorTableSetCallbackErr)
	}
	_cGPDFOperatorTableSetCallback(table, name, callback)
	return nil
}

// CGPDFOperatorTableSetCallback sets a callback function for a PDF operator.
//
// It panics if CGPDFOperatorTableSetCallback is unavailable at run time;
// use [TryCGPDFOperatorTableSetCallback] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFOperatorTableSetCallback(_:_:_:)
func CGPDFOperatorTableSetCallback(table CGPDFOperatorTableRef, name string, callback CGPDFOperatorCallback) {
	if callErr := TryCGPDFOperatorTableSetCallback(table, name, callback); callErr != nil {
		panic(callErr)
	}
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

var _cGPDFPageGetDictionary func(page CGPDFPageRef) CGPDFDictionaryRef
var _cGPDFPageGetDictionaryErr error

// TryCGPDFPageGetDictionary is like [CGPDFPageGetDictionary] but returns an error
// instead of panicking if CGPDFPageGetDictionary is unavailable at run time.
func TryCGPDFPageGetDictionary(page CGPDFPageRef) (CGPDFDictionaryRef, error) {
	if _cGPDFPageGetDictionary == nil {
		return *new(CGPDFDictionaryRef), symbolCallError("CGPDFPageGetDictionary", "10.3", _cGPDFPageGetDictionaryErr)
	}
	return _cGPDFPageGetDictionary(page), nil
}

// CGPDFPageGetDictionary returns the dictionary of a PDF page.
//
// It panics if CGPDFPageGetDictionary is unavailable at run time;
// use [TryCGPDFPageGetDictionary] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFPage/dictionary
func CGPDFPageGetDictionary(page CGPDFPageRef) CGPDFDictionaryRef {
	result, callErr := TryCGPDFPageGetDictionary(page)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFPageGetDocument func(page CGPDFPageRef) CGPDFDocumentRef
var _cGPDFPageGetDocumentErr error

// TryCGPDFPageGetDocument is like [CGPDFPageGetDocument] but returns an error
// instead of panicking if CGPDFPageGetDocument is unavailable at run time.
func TryCGPDFPageGetDocument(page CGPDFPageRef) (CGPDFDocumentRef, error) {
	if _cGPDFPageGetDocument == nil {
		return *new(CGPDFDocumentRef), symbolCallError("CGPDFPageGetDocument", "10.3", _cGPDFPageGetDocumentErr)
	}
	return _cGPDFPageGetDocument(page), nil
}

// CGPDFPageGetDocument returns the document for a page.
//
// It panics if CGPDFPageGetDocument is unavailable at run time;
// use [TryCGPDFPageGetDocument] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFPage/document
func CGPDFPageGetDocument(page CGPDFPageRef) CGPDFDocumentRef {
	result, callErr := TryCGPDFPageGetDocument(page)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFPageGetDrawingTransform func(page CGPDFPageRef, box CGPDFBox, rect corefoundation.CGRect, rotate int32, preserveAspectRatio bool) corefoundation.CGAffineTransform
var _cGPDFPageGetDrawingTransformErr error

// TryCGPDFPageGetDrawingTransform is like [CGPDFPageGetDrawingTransform] but returns an error
// instead of panicking if CGPDFPageGetDrawingTransform is unavailable at run time.
func TryCGPDFPageGetDrawingTransform(page CGPDFPageRef, box CGPDFBox, rect corefoundation.CGRect, rotate int32, preserveAspectRatio bool) (corefoundation.CGAffineTransform, error) {
	if _cGPDFPageGetDrawingTransform == nil {
		return corefoundation.CGAffineTransform{}, symbolCallError("CGPDFPageGetDrawingTransform", "10.3", _cGPDFPageGetDrawingTransformErr)
	}
	return _cGPDFPageGetDrawingTransform(page, box, rect, rotate, preserveAspectRatio), nil
}

// CGPDFPageGetDrawingTransform returns the affine transform that maps a box to a given rectangle on a PDF page.
//
// It panics if CGPDFPageGetDrawingTransform is unavailable at run time;
// use [TryCGPDFPageGetDrawingTransform] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFPage/getDrawingTransform(_:rect:rotate:preserveAspectRatio:)
func CGPDFPageGetDrawingTransform(page CGPDFPageRef, box CGPDFBox, rect corefoundation.CGRect, rotate int32, preserveAspectRatio bool) corefoundation.CGAffineTransform {
	result, callErr := TryCGPDFPageGetDrawingTransform(page, box, rect, rotate, preserveAspectRatio)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFPageGetPageNumber func(page CGPDFPageRef) uintptr
var _cGPDFPageGetPageNumberErr error

// TryCGPDFPageGetPageNumber is like [CGPDFPageGetPageNumber] but returns an error
// instead of panicking if CGPDFPageGetPageNumber is unavailable at run time.
func TryCGPDFPageGetPageNumber(page CGPDFPageRef) (uintptr, error) {
	if _cGPDFPageGetPageNumber == nil {
		return 0, symbolCallError("CGPDFPageGetPageNumber", "10.3", _cGPDFPageGetPageNumberErr)
	}
	return _cGPDFPageGetPageNumber(page), nil
}

// CGPDFPageGetPageNumber returns the page number of the specified PDF page.
//
// It panics if CGPDFPageGetPageNumber is unavailable at run time;
// use [TryCGPDFPageGetPageNumber] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFPage/pageNumber
func CGPDFPageGetPageNumber(page CGPDFPageRef) uintptr {
	result, callErr := TryCGPDFPageGetPageNumber(page)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFPageGetRotationAngle func(page CGPDFPageRef) int32
var _cGPDFPageGetRotationAngleErr error

// TryCGPDFPageGetRotationAngle is like [CGPDFPageGetRotationAngle] but returns an error
// instead of panicking if CGPDFPageGetRotationAngle is unavailable at run time.
func TryCGPDFPageGetRotationAngle(page CGPDFPageRef) (int32, error) {
	if _cGPDFPageGetRotationAngle == nil {
		return 0, symbolCallError("CGPDFPageGetRotationAngle", "10.3", _cGPDFPageGetRotationAngleErr)
	}
	return _cGPDFPageGetRotationAngle(page), nil
}

// CGPDFPageGetRotationAngle returns the rotation angle of a PDF page, in degrees.
//
// It panics if CGPDFPageGetRotationAngle is unavailable at run time;
// use [TryCGPDFPageGetRotationAngle] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFPage/rotationAngle
func CGPDFPageGetRotationAngle(page CGPDFPageRef) int32 {
	result, callErr := TryCGPDFPageGetRotationAngle(page)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFPageGetTypeIDSymbol uintptr
var _cGPDFPageGetTypeIDErr error

// TryCGPDFPageGetTypeID is like [CGPDFPageGetTypeID] but returns an error
// instead of panicking if CGPDFPageGetTypeID is unavailable at run time.
func TryCGPDFPageGetTypeID() (uint, error) {
	if _cGPDFPageGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGPDFPageGetTypeID", "10.3", _cGPDFPageGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGPDFPageGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGPDFPageGetTypeID returns the CFType ID for PDF page objects.
//
// It panics if CGPDFPageGetTypeID is unavailable at run time;
// use [TryCGPDFPageGetTypeID] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFPage/typeID
func CGPDFPageGetTypeID() uint {
	result, callErr := TryCGPDFPageGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFPageRelease func(page CGPDFPageRef)
var _cGPDFPageReleaseErr error

// TryCGPDFPageRelease is like [CGPDFPageRelease] but returns an error
// instead of panicking if CGPDFPageRelease is unavailable at run time.
func TryCGPDFPageRelease(page CGPDFPageRef) error {
	if _cGPDFPageRelease == nil {
		return symbolCallError("CGPDFPageRelease", "10.3", _cGPDFPageReleaseErr)
	}
	_cGPDFPageRelease(page)
	return nil
}

// CGPDFPageRelease decrements the retain count of a PDF page.
//
// It panics if CGPDFPageRelease is unavailable at run time;
// use [TryCGPDFPageRelease] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFPageRelease
func CGPDFPageRelease(page CGPDFPageRef) {
	if callErr := TryCGPDFPageRelease(page); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFPageRetain func(page CGPDFPageRef) CGPDFPageRef
var _cGPDFPageRetainErr error

// TryCGPDFPageRetain is like [CGPDFPageRetain] but returns an error
// instead of panicking if CGPDFPageRetain is unavailable at run time.
func TryCGPDFPageRetain(page CGPDFPageRef) (CGPDFPageRef, error) {
	if _cGPDFPageRetain == nil {
		return *new(CGPDFPageRef), symbolCallError("CGPDFPageRetain", "10.3", _cGPDFPageRetainErr)
	}
	return _cGPDFPageRetain(page), nil
}

// CGPDFPageRetain increments the retain count of a PDF page.
//
// It panics if CGPDFPageRetain is unavailable at run time;
// use [TryCGPDFPageRetain] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFPageRetain
func CGPDFPageRetain(page CGPDFPageRef) CGPDFPageRef {
	result, callErr := TryCGPDFPageRetain(page)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerCreate func(cs CGPDFContentStreamRef, table CGPDFOperatorTableRef, info unsafe.Pointer) CGPDFScannerRef
var _cGPDFScannerCreateErr error

// TryCGPDFScannerCreate is like [CGPDFScannerCreate] but returns an error
// instead of panicking if CGPDFScannerCreate is unavailable at run time.
func TryCGPDFScannerCreate(cs CGPDFContentStreamRef, table CGPDFOperatorTableRef, info unsafe.Pointer) (CGPDFScannerRef, error) {
	if _cGPDFScannerCreate == nil {
		return *new(CGPDFScannerRef), symbolCallError("CGPDFScannerCreate", "10.4", _cGPDFScannerCreateErr)
	}
	return _cGPDFScannerCreate(cs, table, info), nil
}

// CGPDFScannerCreate creates a PDF scanner.
//
// It panics if CGPDFScannerCreate is unavailable at run time;
// use [TryCGPDFScannerCreate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerCreate(_:_:_:)
func CGPDFScannerCreate(cs CGPDFContentStreamRef, table CGPDFOperatorTableRef, info unsafe.Pointer) CGPDFScannerRef {
	result, callErr := TryCGPDFScannerCreate(cs, table, info)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerGetContentStream func(scanner CGPDFScannerRef) CGPDFContentStreamRef
var _cGPDFScannerGetContentStreamErr error

// TryCGPDFScannerGetContentStream is like [CGPDFScannerGetContentStream] but returns an error
// instead of panicking if CGPDFScannerGetContentStream is unavailable at run time.
func TryCGPDFScannerGetContentStream(scanner CGPDFScannerRef) (CGPDFContentStreamRef, error) {
	if _cGPDFScannerGetContentStream == nil {
		return *new(CGPDFContentStreamRef), symbolCallError("CGPDFScannerGetContentStream", "10.4", _cGPDFScannerGetContentStreamErr)
	}
	return _cGPDFScannerGetContentStream(scanner), nil
}

// CGPDFScannerGetContentStream returns the content stream associated with a PDF scanner object.
//
// It panics if CGPDFScannerGetContentStream is unavailable at run time;
// use [TryCGPDFScannerGetContentStream] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerGetContentStream(_:)
func CGPDFScannerGetContentStream(scanner CGPDFScannerRef) CGPDFContentStreamRef {
	result, callErr := TryCGPDFScannerGetContentStream(scanner)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerPopArray func(scanner CGPDFScannerRef, value *CGPDFArrayRef) bool
var _cGPDFScannerPopArrayErr error

// TryCGPDFScannerPopArray is like [CGPDFScannerPopArray] but returns an error
// instead of panicking if CGPDFScannerPopArray is unavailable at run time.
func TryCGPDFScannerPopArray(scanner CGPDFScannerRef, value *CGPDFArrayRef) (bool, error) {
	if _cGPDFScannerPopArray == nil {
		return false, symbolCallError("CGPDFScannerPopArray", "10.4", _cGPDFScannerPopArrayErr)
	}
	return _cGPDFScannerPopArray(scanner, value), nil
}

// CGPDFScannerPopArray retrieves an array object from the scanner stack.
//
// It panics if CGPDFScannerPopArray is unavailable at run time;
// use [TryCGPDFScannerPopArray] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerPopArray(_:_:)
func CGPDFScannerPopArray(scanner CGPDFScannerRef, value *CGPDFArrayRef) bool {
	result, callErr := TryCGPDFScannerPopArray(scanner, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerPopBoolean func(scanner CGPDFScannerRef, value *CGPDFBoolean) bool
var _cGPDFScannerPopBooleanErr error

// TryCGPDFScannerPopBoolean is like [CGPDFScannerPopBoolean] but returns an error
// instead of panicking if CGPDFScannerPopBoolean is unavailable at run time.
func TryCGPDFScannerPopBoolean(scanner CGPDFScannerRef, value *CGPDFBoolean) (bool, error) {
	if _cGPDFScannerPopBoolean == nil {
		return false, symbolCallError("CGPDFScannerPopBoolean", "10.4", _cGPDFScannerPopBooleanErr)
	}
	return _cGPDFScannerPopBoolean(scanner, value), nil
}

// CGPDFScannerPopBoolean retrieves a Boolean object from the scanner stack.
//
// It panics if CGPDFScannerPopBoolean is unavailable at run time;
// use [TryCGPDFScannerPopBoolean] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerPopBoolean(_:_:)
func CGPDFScannerPopBoolean(scanner CGPDFScannerRef, value *CGPDFBoolean) bool {
	result, callErr := TryCGPDFScannerPopBoolean(scanner, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerPopDictionary func(scanner CGPDFScannerRef, value *CGPDFDictionaryRef) bool
var _cGPDFScannerPopDictionaryErr error

// TryCGPDFScannerPopDictionary is like [CGPDFScannerPopDictionary] but returns an error
// instead of panicking if CGPDFScannerPopDictionary is unavailable at run time.
func TryCGPDFScannerPopDictionary(scanner CGPDFScannerRef, value *CGPDFDictionaryRef) (bool, error) {
	if _cGPDFScannerPopDictionary == nil {
		return false, symbolCallError("CGPDFScannerPopDictionary", "10.4", _cGPDFScannerPopDictionaryErr)
	}
	return _cGPDFScannerPopDictionary(scanner, value), nil
}

// CGPDFScannerPopDictionary retrieves a PDF dictionary object from the scanner stack.
//
// It panics if CGPDFScannerPopDictionary is unavailable at run time;
// use [TryCGPDFScannerPopDictionary] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerPopDictionary(_:_:)
func CGPDFScannerPopDictionary(scanner CGPDFScannerRef, value *CGPDFDictionaryRef) bool {
	result, callErr := TryCGPDFScannerPopDictionary(scanner, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerPopInteger func(scanner CGPDFScannerRef, value *CGPDFInteger) bool
var _cGPDFScannerPopIntegerErr error

// TryCGPDFScannerPopInteger is like [CGPDFScannerPopInteger] but returns an error
// instead of panicking if CGPDFScannerPopInteger is unavailable at run time.
func TryCGPDFScannerPopInteger(scanner CGPDFScannerRef, value *CGPDFInteger) (bool, error) {
	if _cGPDFScannerPopInteger == nil {
		return false, symbolCallError("CGPDFScannerPopInteger", "10.4", _cGPDFScannerPopIntegerErr)
	}
	return _cGPDFScannerPopInteger(scanner, value), nil
}

// CGPDFScannerPopInteger retrieves an integer object from the scanner stack.
//
// It panics if CGPDFScannerPopInteger is unavailable at run time;
// use [TryCGPDFScannerPopInteger] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerPopInteger(_:_:)
func CGPDFScannerPopInteger(scanner CGPDFScannerRef, value *CGPDFInteger) bool {
	result, callErr := TryCGPDFScannerPopInteger(scanner, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerPopName func(scanner CGPDFScannerRef, value **byte) bool
var _cGPDFScannerPopNameErr error

// TryCGPDFScannerPopName is like [CGPDFScannerPopName] but returns an error
// instead of panicking if CGPDFScannerPopName is unavailable at run time.
func TryCGPDFScannerPopName(scanner CGPDFScannerRef, value **byte) (bool, error) {
	if _cGPDFScannerPopName == nil {
		return false, symbolCallError("CGPDFScannerPopName", "10.4", _cGPDFScannerPopNameErr)
	}
	return _cGPDFScannerPopName(scanner, value), nil
}

// CGPDFScannerPopName retrieves a character string from the scanner stack.
//
// It panics if CGPDFScannerPopName is unavailable at run time;
// use [TryCGPDFScannerPopName] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerPopName(_:_:)
func CGPDFScannerPopName(scanner CGPDFScannerRef, value **byte) bool {
	result, callErr := TryCGPDFScannerPopName(scanner, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerPopNumber func(scanner CGPDFScannerRef, value *CGPDFReal) bool
var _cGPDFScannerPopNumberErr error

// TryCGPDFScannerPopNumber is like [CGPDFScannerPopNumber] but returns an error
// instead of panicking if CGPDFScannerPopNumber is unavailable at run time.
func TryCGPDFScannerPopNumber(scanner CGPDFScannerRef, value *CGPDFReal) (bool, error) {
	if _cGPDFScannerPopNumber == nil {
		return false, symbolCallError("CGPDFScannerPopNumber", "10.4", _cGPDFScannerPopNumberErr)
	}
	return _cGPDFScannerPopNumber(scanner, value), nil
}

// CGPDFScannerPopNumber retrieves a real value object from the scanner stack.
//
// It panics if CGPDFScannerPopNumber is unavailable at run time;
// use [TryCGPDFScannerPopNumber] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerPopNumber(_:_:)
func CGPDFScannerPopNumber(scanner CGPDFScannerRef, value *CGPDFReal) bool {
	result, callErr := TryCGPDFScannerPopNumber(scanner, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerPopObject func(scanner CGPDFScannerRef, value *CGPDFObjectRef) bool
var _cGPDFScannerPopObjectErr error

// TryCGPDFScannerPopObject is like [CGPDFScannerPopObject] but returns an error
// instead of panicking if CGPDFScannerPopObject is unavailable at run time.
func TryCGPDFScannerPopObject(scanner CGPDFScannerRef, value *CGPDFObjectRef) (bool, error) {
	if _cGPDFScannerPopObject == nil {
		return false, symbolCallError("CGPDFScannerPopObject", "10.4", _cGPDFScannerPopObjectErr)
	}
	return _cGPDFScannerPopObject(scanner, value), nil
}

// CGPDFScannerPopObject retrieves an object from the scanner stack.
//
// It panics if CGPDFScannerPopObject is unavailable at run time;
// use [TryCGPDFScannerPopObject] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerPopObject(_:_:)
func CGPDFScannerPopObject(scanner CGPDFScannerRef, value *CGPDFObjectRef) bool {
	result, callErr := TryCGPDFScannerPopObject(scanner, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerPopStream func(scanner CGPDFScannerRef, value *CGPDFStreamRef) bool
var _cGPDFScannerPopStreamErr error

// TryCGPDFScannerPopStream is like [CGPDFScannerPopStream] but returns an error
// instead of panicking if CGPDFScannerPopStream is unavailable at run time.
func TryCGPDFScannerPopStream(scanner CGPDFScannerRef, value *CGPDFStreamRef) (bool, error) {
	if _cGPDFScannerPopStream == nil {
		return false, symbolCallError("CGPDFScannerPopStream", "10.4", _cGPDFScannerPopStreamErr)
	}
	return _cGPDFScannerPopStream(scanner, value), nil
}

// CGPDFScannerPopStream retrieves a PDF stream object from the scanner stack.
//
// It panics if CGPDFScannerPopStream is unavailable at run time;
// use [TryCGPDFScannerPopStream] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerPopStream(_:_:)
func CGPDFScannerPopStream(scanner CGPDFScannerRef, value *CGPDFStreamRef) bool {
	result, callErr := TryCGPDFScannerPopStream(scanner, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerPopString func(scanner CGPDFScannerRef, value *CGPDFStringRef) bool
var _cGPDFScannerPopStringErr error

// TryCGPDFScannerPopString is like [CGPDFScannerPopString] but returns an error
// instead of panicking if CGPDFScannerPopString is unavailable at run time.
func TryCGPDFScannerPopString(scanner CGPDFScannerRef, value *CGPDFStringRef) (bool, error) {
	if _cGPDFScannerPopString == nil {
		return false, symbolCallError("CGPDFScannerPopString", "10.4", _cGPDFScannerPopStringErr)
	}
	return _cGPDFScannerPopString(scanner, value), nil
}

// CGPDFScannerPopString retrieves a string object from the scanner stack.
//
// It panics if CGPDFScannerPopString is unavailable at run time;
// use [TryCGPDFScannerPopString] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerPopString(_:_:)
func CGPDFScannerPopString(scanner CGPDFScannerRef, value *CGPDFStringRef) bool {
	result, callErr := TryCGPDFScannerPopString(scanner, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerRelease func(scanner CGPDFScannerRef)
var _cGPDFScannerReleaseErr error

// TryCGPDFScannerRelease is like [CGPDFScannerRelease] but returns an error
// instead of panicking if CGPDFScannerRelease is unavailable at run time.
func TryCGPDFScannerRelease(scanner CGPDFScannerRef) error {
	if _cGPDFScannerRelease == nil {
		return symbolCallError("CGPDFScannerRelease", "10.4", _cGPDFScannerReleaseErr)
	}
	_cGPDFScannerRelease(scanner)
	return nil
}

// CGPDFScannerRelease decrements the retain count of a scanner object.
//
// It panics if CGPDFScannerRelease is unavailable at run time;
// use [TryCGPDFScannerRelease] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerRelease(_:)
func CGPDFScannerRelease(scanner CGPDFScannerRef) {
	if callErr := TryCGPDFScannerRelease(scanner); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFScannerRetain func(scanner CGPDFScannerRef) CGPDFScannerRef
var _cGPDFScannerRetainErr error

// TryCGPDFScannerRetain is like [CGPDFScannerRetain] but returns an error
// instead of panicking if CGPDFScannerRetain is unavailable at run time.
func TryCGPDFScannerRetain(scanner CGPDFScannerRef) (CGPDFScannerRef, error) {
	if _cGPDFScannerRetain == nil {
		return *new(CGPDFScannerRef), symbolCallError("CGPDFScannerRetain", "10.4", _cGPDFScannerRetainErr)
	}
	return _cGPDFScannerRetain(scanner), nil
}

// CGPDFScannerRetain increments the retain count of a scanner object.
//
// It panics if CGPDFScannerRetain is unavailable at run time;
// use [TryCGPDFScannerRetain] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerRetain(_:)
func CGPDFScannerRetain(scanner CGPDFScannerRef) CGPDFScannerRef {
	result, callErr := TryCGPDFScannerRetain(scanner)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerScan func(scanner CGPDFScannerRef) bool
var _cGPDFScannerScanErr error

// TryCGPDFScannerScan is like [CGPDFScannerScan] but returns an error
// instead of panicking if CGPDFScannerScan is unavailable at run time.
func TryCGPDFScannerScan(scanner CGPDFScannerRef) (bool, error) {
	if _cGPDFScannerScan == nil {
		return false, symbolCallError("CGPDFScannerScan", "10.4", _cGPDFScannerScanErr)
	}
	return _cGPDFScannerScan(scanner), nil
}

// CGPDFScannerScan parses the content stream of a PDF scanner object.
//
// It panics if CGPDFScannerScan is unavailable at run time;
// use [TryCGPDFScannerScan] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerScan(_:)
func CGPDFScannerScan(scanner CGPDFScannerRef) bool {
	result, callErr := TryCGPDFScannerScan(scanner)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFScannerStop func(s CGPDFScannerRef)
var _cGPDFScannerStopErr error

// TryCGPDFScannerStop is like [CGPDFScannerStop] but returns an error
// instead of panicking if CGPDFScannerStop is unavailable at run time.
func TryCGPDFScannerStop(s CGPDFScannerRef) error {
	if _cGPDFScannerStop == nil {
		return symbolCallError("CGPDFScannerStop", "", _cGPDFScannerStopErr)
	}
	_cGPDFScannerStop(s)
	return nil
}

// CGPDFScannerStop.
//
// It panics if CGPDFScannerStop is unavailable at run time;
// use [TryCGPDFScannerStop] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFScannerStop(_:)
func CGPDFScannerStop(s CGPDFScannerRef) {
	if callErr := TryCGPDFScannerStop(s); callErr != nil {
		panic(callErr)
	}
}

var _cGPDFStreamCopyData func(stream CGPDFStreamRef, format *CGPDFDataFormat) corefoundation.CFDataRef
var _cGPDFStreamCopyDataErr error

// TryCGPDFStreamCopyData is like [CGPDFStreamCopyData] but returns an error
// instead of panicking if CGPDFStreamCopyData is unavailable at run time.
func TryCGPDFStreamCopyData(stream CGPDFStreamRef, format *CGPDFDataFormat) (corefoundation.CFDataRef, error) {
	if _cGPDFStreamCopyData == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("CGPDFStreamCopyData", "10.3", _cGPDFStreamCopyDataErr)
	}
	return _cGPDFStreamCopyData(stream, format), nil
}

// CGPDFStreamCopyData returns the data associated with a PDF stream.
//
// It panics if CGPDFStreamCopyData is unavailable at run time;
// use [TryCGPDFStreamCopyData] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFStreamCopyData(_:_:)
func CGPDFStreamCopyData(stream CGPDFStreamRef, format *CGPDFDataFormat) corefoundation.CFDataRef {
	result, callErr := TryCGPDFStreamCopyData(stream, format)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFStreamGetDictionary func(stream CGPDFStreamRef) CGPDFDictionaryRef
var _cGPDFStreamGetDictionaryErr error

// TryCGPDFStreamGetDictionary is like [CGPDFStreamGetDictionary] but returns an error
// instead of panicking if CGPDFStreamGetDictionary is unavailable at run time.
func TryCGPDFStreamGetDictionary(stream CGPDFStreamRef) (CGPDFDictionaryRef, error) {
	if _cGPDFStreamGetDictionary == nil {
		return *new(CGPDFDictionaryRef), symbolCallError("CGPDFStreamGetDictionary", "10.3", _cGPDFStreamGetDictionaryErr)
	}
	return _cGPDFStreamGetDictionary(stream), nil
}

// CGPDFStreamGetDictionary returns the dictionary associated with a PDF stream.
//
// It panics if CGPDFStreamGetDictionary is unavailable at run time;
// use [TryCGPDFStreamGetDictionary] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFStreamGetDictionary(_:)
func CGPDFStreamGetDictionary(stream CGPDFStreamRef) CGPDFDictionaryRef {
	result, callErr := TryCGPDFStreamGetDictionary(stream)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFStringCopyDate func(string_ CGPDFStringRef) corefoundation.CFDateRef
var _cGPDFStringCopyDateErr error

// TryCGPDFStringCopyDate is like [CGPDFStringCopyDate] but returns an error
// instead of panicking if CGPDFStringCopyDate is unavailable at run time.
func TryCGPDFStringCopyDate(string_ CGPDFStringRef) (corefoundation.CFDateRef, error) {
	if _cGPDFStringCopyDate == nil {
		return *new(corefoundation.CFDateRef), symbolCallError("CGPDFStringCopyDate", "10.4", _cGPDFStringCopyDateErr)
	}
	return _cGPDFStringCopyDate(string_), nil
}

// CGPDFStringCopyDate converts a string to a date.
//
// It panics if CGPDFStringCopyDate is unavailable at run time;
// use [TryCGPDFStringCopyDate] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFStringCopyDate(_:)
func CGPDFStringCopyDate(string_ CGPDFStringRef) corefoundation.CFDateRef {
	result, callErr := TryCGPDFStringCopyDate(string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFStringCopyTextString func(string_ CGPDFStringRef) corefoundation.CFStringRef
var _cGPDFStringCopyTextStringErr error

// TryCGPDFStringCopyTextString is like [CGPDFStringCopyTextString] but returns an error
// instead of panicking if CGPDFStringCopyTextString is unavailable at run time.
func TryCGPDFStringCopyTextString(string_ CGPDFStringRef) (corefoundation.CFStringRef, error) {
	if _cGPDFStringCopyTextString == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("CGPDFStringCopyTextString", "10.3", _cGPDFStringCopyTextStringErr)
	}
	return _cGPDFStringCopyTextString(string_), nil
}

// CGPDFStringCopyTextString returns a CFString object that represents a PDF string as a text string.
//
// It panics if CGPDFStringCopyTextString is unavailable at run time;
// use [TryCGPDFStringCopyTextString] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFStringCopyTextString(_:)
func CGPDFStringCopyTextString(string_ CGPDFStringRef) corefoundation.CFStringRef {
	result, callErr := TryCGPDFStringCopyTextString(string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFStringGetBytePtr func(string_ CGPDFStringRef) *byte
var _cGPDFStringGetBytePtrErr error

// TryCGPDFStringGetBytePtr is like [CGPDFStringGetBytePtr] but returns an error
// instead of panicking if CGPDFStringGetBytePtr is unavailable at run time.
func TryCGPDFStringGetBytePtr(string_ CGPDFStringRef) (*byte, error) {
	if _cGPDFStringGetBytePtr == nil {
		return nil, symbolCallError("CGPDFStringGetBytePtr", "10.3", _cGPDFStringGetBytePtrErr)
	}
	return _cGPDFStringGetBytePtr(string_), nil
}

// CGPDFStringGetBytePtr returns a pointer to the bytes of a PDF string.
//
// It panics if CGPDFStringGetBytePtr is unavailable at run time;
// use [TryCGPDFStringGetBytePtr] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFStringGetBytePtr(_:)
func CGPDFStringGetBytePtr(string_ CGPDFStringRef) *byte {
	result, callErr := TryCGPDFStringGetBytePtr(string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFStringGetLength func(string_ CGPDFStringRef) uintptr
var _cGPDFStringGetLengthErr error

// TryCGPDFStringGetLength is like [CGPDFStringGetLength] but returns an error
// instead of panicking if CGPDFStringGetLength is unavailable at run time.
func TryCGPDFStringGetLength(string_ CGPDFStringRef) (uintptr, error) {
	if _cGPDFStringGetLength == nil {
		return 0, symbolCallError("CGPDFStringGetLength", "10.3", _cGPDFStringGetLengthErr)
	}
	return _cGPDFStringGetLength(string_), nil
}

// CGPDFStringGetLength returns the number of bytes in a PDF string.
//
// It panics if CGPDFStringGetLength is unavailable at run time;
// use [TryCGPDFStringGetLength] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFStringGetLength(_:)
func CGPDFStringGetLength(string_ CGPDFStringRef) uintptr {
	result, callErr := TryCGPDFStringGetLength(string_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPDFTagTypeGetNameSymbol uintptr
var _cGPDFTagTypeGetNameErr error

// TryCGPDFTagTypeGetName is like [CGPDFTagTypeGetName] but returns an error
// instead of panicking if CGPDFTagTypeGetName is unavailable at run time.
func TryCGPDFTagTypeGetName(tagType CGPDFTagType) (*byte, error) {
	if _cGPDFTagTypeGetNameSymbol == 0 {
		return nil, symbolCallError("CGPDFTagTypeGetName", "10.15", _cGPDFTagTypeGetNameErr)
	}
	_r1 := appleffi.Call1(_cGPDFTagTypeGetNameSymbol, uintptr(tagType))
	return *(*(*byte))(unsafe.Pointer(&_r1)), nil
}

// CGPDFTagTypeGetName.
//
// It panics if CGPDFTagTypeGetName is unavailable at run time;
// use [TryCGPDFTagTypeGetName] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPDFTagType/name
func CGPDFTagTypeGetName(tagType CGPDFTagType) *byte {
	result, callErr := TryCGPDFTagTypeGetName(tagType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPSConverterAbort func(converter CGPSConverterRef) bool
var _cGPSConverterAbortErr error

// TryCGPSConverterAbort is like [CGPSConverterAbort] but returns an error
// instead of panicking if CGPSConverterAbort is unavailable at run time.
func TryCGPSConverterAbort(converter CGPSConverterRef) (bool, error) {
	if _cGPSConverterAbort == nil {
		return false, symbolCallError("CGPSConverterAbort", "10.3", _cGPSConverterAbortErr)
	}
	return _cGPSConverterAbort(converter), nil
}

// CGPSConverterAbort tells a PostScript converter to abort a conversion at the next available opportunity.
//
// It panics if CGPSConverterAbort is unavailable at run time;
// use [TryCGPSConverterAbort] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPSConverter/abort()
func CGPSConverterAbort(converter CGPSConverterRef) bool {
	result, callErr := TryCGPSConverterAbort(converter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPSConverterConvert func(converter CGPSConverterRef, provider CGDataProviderRef, consumer CGDataConsumerRef, options corefoundation.CFDictionaryRef) bool
var _cGPSConverterConvertErr error

// TryCGPSConverterConvert is like [CGPSConverterConvert] but returns an error
// instead of panicking if CGPSConverterConvert is unavailable at run time.
func TryCGPSConverterConvert(converter CGPSConverterRef, provider CGDataProviderRef, consumer CGDataConsumerRef, options corefoundation.CFDictionaryRef) (bool, error) {
	if _cGPSConverterConvert == nil {
		return false, symbolCallError("CGPSConverterConvert", "10.3", _cGPSConverterConvertErr)
	}
	return _cGPSConverterConvert(converter, provider, consumer, options), nil
}

// CGPSConverterConvert uses a PostScript converter to convert PostScript data to PDF data.
//
// It panics if CGPSConverterConvert is unavailable at run time;
// use [TryCGPSConverterConvert] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPSConverter/convert(_:consumer:options:)
func CGPSConverterConvert(converter CGPSConverterRef, provider CGDataProviderRef, consumer CGDataConsumerRef, options corefoundation.CFDictionaryRef) bool {
	result, callErr := TryCGPSConverterConvert(converter, provider, consumer, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPSConverterCreate func(info unsafe.Pointer, callbacks *CGPSConverterCallbacks, options corefoundation.CFDictionaryRef) CGPSConverterRef
var _cGPSConverterCreateErr error

// TryCGPSConverterCreate is like [CGPSConverterCreate] but returns an error
// instead of panicking if CGPSConverterCreate is unavailable at run time.
func TryCGPSConverterCreate(info unsafe.Pointer, callbacks *CGPSConverterCallbacks, options corefoundation.CFDictionaryRef) (CGPSConverterRef, error) {
	if _cGPSConverterCreate == nil {
		return *new(CGPSConverterRef), symbolCallError("CGPSConverterCreate", "10.3", _cGPSConverterCreateErr)
	}
	return _cGPSConverterCreate(info, callbacks, options), nil
}

// CGPSConverterCreate creates a new PostScript converter.
//
// It panics if CGPSConverterCreate is unavailable at run time;
// use [TryCGPSConverterCreate] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPSConverter/init(info:callbacks:options:)
func CGPSConverterCreate(info unsafe.Pointer, callbacks *CGPSConverterCallbacks, options corefoundation.CFDictionaryRef) CGPSConverterRef {
	result, callErr := TryCGPSConverterCreate(info, callbacks, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPSConverterGetTypeIDSymbol uintptr
var _cGPSConverterGetTypeIDErr error

// TryCGPSConverterGetTypeID is like [CGPSConverterGetTypeID] but returns an error
// instead of panicking if CGPSConverterGetTypeID is unavailable at run time.
func TryCGPSConverterGetTypeID() (uint, error) {
	if _cGPSConverterGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGPSConverterGetTypeID", "10.3", _cGPSConverterGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGPSConverterGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGPSConverterGetTypeID returns the Core Foundation type identifier for PostScript converters.
//
// It panics if CGPSConverterGetTypeID is unavailable at run time;
// use [TryCGPSConverterGetTypeID] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPSConverter/typeID
func CGPSConverterGetTypeID() uint {
	result, callErr := TryCGPSConverterGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPSConverterIsConverting func(converter CGPSConverterRef) bool
var _cGPSConverterIsConvertingErr error

// TryCGPSConverterIsConverting is like [CGPSConverterIsConverting] but returns an error
// instead of panicking if CGPSConverterIsConverting is unavailable at run time.
func TryCGPSConverterIsConverting(converter CGPSConverterRef) (bool, error) {
	if _cGPSConverterIsConverting == nil {
		return false, symbolCallError("CGPSConverterIsConverting", "10.3", _cGPSConverterIsConvertingErr)
	}
	return _cGPSConverterIsConverting(converter), nil
}

// CGPSConverterIsConverting checks whether the converter is currently converting data.
//
// It panics if CGPSConverterIsConverting is unavailable at run time;
// use [TryCGPSConverterIsConverting] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPSConverter/isConverting
func CGPSConverterIsConverting(converter CGPSConverterRef) bool {
	result, callErr := TryCGPSConverterIsConverting(converter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathAddArc func(path CGMutablePathRef, m *corefoundation.CGAffineTransform, x float64, y float64, radius float64, startAngle float64, endAngle float64, clockwise bool)
var _cGPathAddArcErr error

// TryCGPathAddArc is like [CGPathAddArc] but returns an error
// instead of panicking if CGPathAddArc is unavailable at run time.
func TryCGPathAddArc(path CGMutablePathRef, m *corefoundation.CGAffineTransform, x float64, y float64, radius float64, startAngle float64, endAngle float64, clockwise bool) error {
	if _cGPathAddArc == nil {
		return symbolCallError("CGPathAddArc", "10.2", _cGPathAddArcErr)
	}
	_cGPathAddArc(path, m, x, y, radius, startAngle, endAngle, clockwise)
	return nil
}

// CGPathAddArc appends an arc to a mutable graphics path, possibly preceded by a straight line segment.
//
// It panics if CGPathAddArc is unavailable at run time;
// use [TryCGPathAddArc] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathAddArc
func CGPathAddArc(path CGMutablePathRef, m *corefoundation.CGAffineTransform, x float64, y float64, radius float64, startAngle float64, endAngle float64, clockwise bool) {
	if callErr := TryCGPathAddArc(path, m, x, y, radius, startAngle, endAngle, clockwise); callErr != nil {
		panic(callErr)
	}
}

var _cGPathAddArcToPoint func(path CGMutablePathRef, m *corefoundation.CGAffineTransform, x1 float64, y1 float64, x2 float64, y2 float64, radius float64)
var _cGPathAddArcToPointErr error

// TryCGPathAddArcToPoint is like [CGPathAddArcToPoint] but returns an error
// instead of panicking if CGPathAddArcToPoint is unavailable at run time.
func TryCGPathAddArcToPoint(path CGMutablePathRef, m *corefoundation.CGAffineTransform, x1 float64, y1 float64, x2 float64, y2 float64, radius float64) error {
	if _cGPathAddArcToPoint == nil {
		return symbolCallError("CGPathAddArcToPoint", "10.2", _cGPathAddArcToPointErr)
	}
	_cGPathAddArcToPoint(path, m, x1, y1, x2, y2, radius)
	return nil
}

// CGPathAddArcToPoint appends an arc to a mutable graphics path, possibly preceded by a straight line segment.
//
// It panics if CGPathAddArcToPoint is unavailable at run time;
// use [TryCGPathAddArcToPoint] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathAddArcToPoint
func CGPathAddArcToPoint(path CGMutablePathRef, m *corefoundation.CGAffineTransform, x1 float64, y1 float64, x2 float64, y2 float64, radius float64) {
	if callErr := TryCGPathAddArcToPoint(path, m, x1, y1, x2, y2, radius); callErr != nil {
		panic(callErr)
	}
}

var _cGPathAddCurveToPoint func(path CGMutablePathRef, m *corefoundation.CGAffineTransform, cp1x float64, cp1y float64, cp2x float64, cp2y float64, x float64, y float64)
var _cGPathAddCurveToPointErr error

// TryCGPathAddCurveToPoint is like [CGPathAddCurveToPoint] but returns an error
// instead of panicking if CGPathAddCurveToPoint is unavailable at run time.
func TryCGPathAddCurveToPoint(path CGMutablePathRef, m *corefoundation.CGAffineTransform, cp1x float64, cp1y float64, cp2x float64, cp2y float64, x float64, y float64) error {
	if _cGPathAddCurveToPoint == nil {
		return symbolCallError("CGPathAddCurveToPoint", "10.2", _cGPathAddCurveToPointErr)
	}
	_cGPathAddCurveToPoint(path, m, cp1x, cp1y, cp2x, cp2y, x, y)
	return nil
}

// CGPathAddCurveToPoint appends a cubic Bézier curve to a mutable graphics path.
//
// It panics if CGPathAddCurveToPoint is unavailable at run time;
// use [TryCGPathAddCurveToPoint] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathAddCurveToPoint
func CGPathAddCurveToPoint(path CGMutablePathRef, m *corefoundation.CGAffineTransform, cp1x float64, cp1y float64, cp2x float64, cp2y float64, x float64, y float64) {
	if callErr := TryCGPathAddCurveToPoint(path, m, cp1x, cp1y, cp2x, cp2y, x, y); callErr != nil {
		panic(callErr)
	}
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

var _cGPathAddLineToPoint func(path CGMutablePathRef, m *corefoundation.CGAffineTransform, x float64, y float64)
var _cGPathAddLineToPointErr error

// TryCGPathAddLineToPoint is like [CGPathAddLineToPoint] but returns an error
// instead of panicking if CGPathAddLineToPoint is unavailable at run time.
func TryCGPathAddLineToPoint(path CGMutablePathRef, m *corefoundation.CGAffineTransform, x float64, y float64) error {
	if _cGPathAddLineToPoint == nil {
		return symbolCallError("CGPathAddLineToPoint", "10.2", _cGPathAddLineToPointErr)
	}
	_cGPathAddLineToPoint(path, m, x, y)
	return nil
}

// CGPathAddLineToPoint appends a line segment to a mutable graphics path.
//
// It panics if CGPathAddLineToPoint is unavailable at run time;
// use [TryCGPathAddLineToPoint] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathAddLineToPoint
func CGPathAddLineToPoint(path CGMutablePathRef, m *corefoundation.CGAffineTransform, x float64, y float64) {
	if callErr := TryCGPathAddLineToPoint(path, m, x, y); callErr != nil {
		panic(callErr)
	}
}

var _cGPathAddLines func(path CGMutablePathRef, m *corefoundation.CGAffineTransform, points *corefoundation.CGPoint, count uintptr)
var _cGPathAddLinesErr error

// TryCGPathAddLines is like [CGPathAddLines] but returns an error
// instead of panicking if CGPathAddLines is unavailable at run time.
func TryCGPathAddLines(path CGMutablePathRef, m *corefoundation.CGAffineTransform, points *corefoundation.CGPoint, count uintptr) error {
	if _cGPathAddLines == nil {
		return symbolCallError("CGPathAddLines", "10.2", _cGPathAddLinesErr)
	}
	_cGPathAddLines(path, m, points, count)
	return nil
}

// CGPathAddLines appends an array of new line segments to a mutable graphics path.
//
// It panics if CGPathAddLines is unavailable at run time;
// use [TryCGPathAddLines] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathAddLines
func CGPathAddLines(path CGMutablePathRef, m *corefoundation.CGAffineTransform, points *corefoundation.CGPoint, count uintptr) {
	if callErr := TryCGPathAddLines(path, m, points, count); callErr != nil {
		panic(callErr)
	}
}

var _cGPathAddPath func(path1 CGMutablePathRef, m *corefoundation.CGAffineTransform, path2 CGPathRef)
var _cGPathAddPathErr error

// TryCGPathAddPath is like [CGPathAddPath] but returns an error
// instead of panicking if CGPathAddPath is unavailable at run time.
func TryCGPathAddPath(path1 CGMutablePathRef, m *corefoundation.CGAffineTransform, path2 CGPathRef) error {
	if _cGPathAddPath == nil {
		return symbolCallError("CGPathAddPath", "10.2", _cGPathAddPathErr)
	}
	_cGPathAddPath(path1, m, path2)
	return nil
}

// CGPathAddPath appends a path to onto a mutable graphics path.
//
// It panics if CGPathAddPath is unavailable at run time;
// use [TryCGPathAddPath] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathAddPath
func CGPathAddPath(path1 CGMutablePathRef, m *corefoundation.CGAffineTransform, path2 CGPathRef) {
	if callErr := TryCGPathAddPath(path1, m, path2); callErr != nil {
		panic(callErr)
	}
}

var _cGPathAddQuadCurveToPoint func(path CGMutablePathRef, m *corefoundation.CGAffineTransform, cpx float64, cpy float64, x float64, y float64)
var _cGPathAddQuadCurveToPointErr error

// TryCGPathAddQuadCurveToPoint is like [CGPathAddQuadCurveToPoint] but returns an error
// instead of panicking if CGPathAddQuadCurveToPoint is unavailable at run time.
func TryCGPathAddQuadCurveToPoint(path CGMutablePathRef, m *corefoundation.CGAffineTransform, cpx float64, cpy float64, x float64, y float64) error {
	if _cGPathAddQuadCurveToPoint == nil {
		return symbolCallError("CGPathAddQuadCurveToPoint", "10.2", _cGPathAddQuadCurveToPointErr)
	}
	_cGPathAddQuadCurveToPoint(path, m, cpx, cpy, x, y)
	return nil
}

// CGPathAddQuadCurveToPoint appends a quadratic Bézier curve to a mutable graphics path.
//
// It panics if CGPathAddQuadCurveToPoint is unavailable at run time;
// use [TryCGPathAddQuadCurveToPoint] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathAddQuadCurveToPoint
func CGPathAddQuadCurveToPoint(path CGMutablePathRef, m *corefoundation.CGAffineTransform, cpx float64, cpy float64, x float64, y float64) {
	if callErr := TryCGPathAddQuadCurveToPoint(path, m, cpx, cpy, x, y); callErr != nil {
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

var _cGPathAddRects func(path CGMutablePathRef, m *corefoundation.CGAffineTransform, rects *corefoundation.CGRect, count uintptr)
var _cGPathAddRectsErr error

// TryCGPathAddRects is like [CGPathAddRects] but returns an error
// instead of panicking if CGPathAddRects is unavailable at run time.
func TryCGPathAddRects(path CGMutablePathRef, m *corefoundation.CGAffineTransform, rects *corefoundation.CGRect, count uintptr) error {
	if _cGPathAddRects == nil {
		return symbolCallError("CGPathAddRects", "10.2", _cGPathAddRectsErr)
	}
	_cGPathAddRects(path, m, rects, count)
	return nil
}

// CGPathAddRects appends an array of rectangles to a mutable graphics path.
//
// It panics if CGPathAddRects is unavailable at run time;
// use [TryCGPathAddRects] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathAddRects
func CGPathAddRects(path CGMutablePathRef, m *corefoundation.CGAffineTransform, rects *corefoundation.CGRect, count uintptr) {
	if callErr := TryCGPathAddRects(path, m, rects, count); callErr != nil {
		panic(callErr)
	}
}

var _cGPathAddRelativeArc func(path CGMutablePathRef, matrix *corefoundation.CGAffineTransform, x float64, y float64, radius float64, startAngle float64, delta float64)
var _cGPathAddRelativeArcErr error

// TryCGPathAddRelativeArc is like [CGPathAddRelativeArc] but returns an error
// instead of panicking if CGPathAddRelativeArc is unavailable at run time.
func TryCGPathAddRelativeArc(path CGMutablePathRef, matrix *corefoundation.CGAffineTransform, x float64, y float64, radius float64, startAngle float64, delta float64) error {
	if _cGPathAddRelativeArc == nil {
		return symbolCallError("CGPathAddRelativeArc", "10.7", _cGPathAddRelativeArcErr)
	}
	_cGPathAddRelativeArc(path, matrix, x, y, radius, startAngle, delta)
	return nil
}

// CGPathAddRelativeArc appends an arc to a mutable graphics path, possibly preceded by a straight line segment.
//
// It panics if CGPathAddRelativeArc is unavailable at run time;
// use [TryCGPathAddRelativeArc] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathAddRelativeArc
func CGPathAddRelativeArc(path CGMutablePathRef, matrix *corefoundation.CGAffineTransform, x float64, y float64, radius float64, startAngle float64, delta float64) {
	if callErr := TryCGPathAddRelativeArc(path, matrix, x, y, radius, startAngle, delta); callErr != nil {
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

var _cGPathApply func(path CGPathRef, info unsafe.Pointer, function CGPathApplierFunction)
var _cGPathApplyErr error

// TryCGPathApply is like [CGPathApply] but returns an error
// instead of panicking if CGPathApply is unavailable at run time.
func TryCGPathApply(path CGPathRef, info unsafe.Pointer, function CGPathApplierFunction) error {
	if _cGPathApply == nil {
		return symbolCallError("CGPathApply", "10.2", _cGPathApplyErr)
	}
	_cGPathApply(path, info, function)
	return nil
}

// CGPathApply for each element in a graphics path, calls a custom applier function.
//
// It panics if CGPathApply is unavailable at run time;
// use [TryCGPathApply] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/apply(info:function:)
func CGPathApply(path CGPathRef, info unsafe.Pointer, function CGPathApplierFunction) {
	if callErr := TryCGPathApply(path, info, function); callErr != nil {
		panic(callErr)
	}
}

var _cGPathApplyWithBlock func(path CGPathRef, block unsafe.Pointer)
var _cGPathApplyWithBlockErr error

// TryCGPathApplyWithBlock is like [CGPathApplyWithBlock] but returns an error
// instead of panicking if CGPathApplyWithBlock is unavailable at run time.
func TryCGPathApplyWithBlock(path CGPathRef, block CGPathApplyBlock) error {
	if _cGPathApplyWithBlock == nil {
		return symbolCallError("CGPathApplyWithBlock", "10.13", _cGPathApplyWithBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *CGPathElement) { block(blockArg0) })
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	_cGPathApplyWithBlock(path, _block0)
	return nil
}

// CGPathApplyWithBlock.
//
// It panics if CGPathApplyWithBlock is unavailable at run time;
// use [TryCGPathApplyWithBlock] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/applyWithBlock(_:)
func CGPathApplyWithBlock(path CGPathRef, block CGPathApplyBlock) {
	if callErr := TryCGPathApplyWithBlock(path, block); callErr != nil {
		panic(callErr)
	}
}

var _cGPathCloseSubpath func(path CGMutablePathRef)
var _cGPathCloseSubpathErr error

// TryCGPathCloseSubpath is like [CGPathCloseSubpath] but returns an error
// instead of panicking if CGPathCloseSubpath is unavailable at run time.
func TryCGPathCloseSubpath(path CGMutablePathRef) error {
	if _cGPathCloseSubpath == nil {
		return symbolCallError("CGPathCloseSubpath", "10.2", _cGPathCloseSubpathErr)
	}
	_cGPathCloseSubpath(path)
	return nil
}

// CGPathCloseSubpath closes and completes a subpath in a mutable graphics path.
//
// It panics if CGPathCloseSubpath is unavailable at run time;
// use [TryCGPathCloseSubpath] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGMutablePath/closeSubpath()
func CGPathCloseSubpath(path CGMutablePathRef) {
	if callErr := TryCGPathCloseSubpath(path); callErr != nil {
		panic(callErr)
	}
}

var _cGPathContainsPoint func(path CGPathRef, m *corefoundation.CGAffineTransform, point corefoundation.CGPoint, eoFill bool) bool
var _cGPathContainsPointErr error

// TryCGPathContainsPoint is like [CGPathContainsPoint] but returns an error
// instead of panicking if CGPathContainsPoint is unavailable at run time.
func TryCGPathContainsPoint(path CGPathRef, m *corefoundation.CGAffineTransform, point corefoundation.CGPoint, eoFill bool) (bool, error) {
	if _cGPathContainsPoint == nil {
		return false, symbolCallError("CGPathContainsPoint", "10.4", _cGPathContainsPointErr)
	}
	return _cGPathContainsPoint(path, m, point, eoFill), nil
}

// CGPathContainsPoint checks whether a point is contained in a graphics path.
//
// It panics if CGPathContainsPoint is unavailable at run time;
// use [TryCGPathContainsPoint] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathContainsPoint
func CGPathContainsPoint(path CGPathRef, m *corefoundation.CGAffineTransform, point corefoundation.CGPoint, eoFill bool) bool {
	result, callErr := TryCGPathContainsPoint(path, m, point, eoFill)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateCopySymbol uintptr
var _cGPathCreateCopyErr error

// TryCGPathCreateCopy is like [CGPathCreateCopy] but returns an error
// instead of panicking if CGPathCreateCopy is unavailable at run time.
func TryCGPathCreateCopy(path CGPathRef) (CGPathRef, error) {
	if _cGPathCreateCopySymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateCopy", "10.2", _cGPathCreateCopyErr)
	}
	_r1 := appleffi.Call1(_cGPathCreateCopySymbol, uintptr(path))
	return CGPathRef(_r1), nil
}

// CGPathCreateCopy creates an immutable copy of a graphics path.
//
// It panics if CGPathCreateCopy is unavailable at run time;
// use [TryCGPathCreateCopy] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/copy()
func CGPathCreateCopy(path CGPathRef) CGPathRef {
	result, callErr := TryCGPathCreateCopy(path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateCopyByDashingPathSymbol uintptr
var _cGPathCreateCopyByDashingPathErr error

// TryCGPathCreateCopyByDashingPath is like [CGPathCreateCopyByDashingPath] but returns an error
// instead of panicking if CGPathCreateCopyByDashingPath is unavailable at run time.
func TryCGPathCreateCopyByDashingPath(path CGPathRef, transform *corefoundation.CGAffineTransform, phase float64, lengths *float64, count uintptr) (CGPathRef, error) {
	if _cGPathCreateCopyByDashingPathSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateCopyByDashingPath", "10.7", _cGPathCreateCopyByDashingPathErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if transform != nil {
		_pinner.Pin(transform)
	}
	if lengths != nil {
		_pinner.Pin(lengths)
	}
	_args[0] = uintptr(path)
	_args[1] = uintptr(unsafe.Pointer(transform))
	_args[2] = uintptr(math.Float64bits(phase))
	_args[3] = uintptr(unsafe.Pointer(lengths))
	_args[4] = count
	_r1, _, _ := appleffi.Call(_cGPathCreateCopyByDashingPathSymbol, 5, &_args, 0x4)
	return CGPathRef(_r1), nil
}

// CGPathCreateCopyByDashingPath creates a dashed copy of another path.
//
// It panics if CGPathCreateCopyByDashingPath is unavailable at run time;
// use [TryCGPathCreateCopyByDashingPath] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathCreateCopyByDashingPath
func CGPathCreateCopyByDashingPath(path CGPathRef, transform *corefoundation.CGAffineTransform, phase float64, lengths *float64, count uintptr) CGPathRef {
	result, callErr := TryCGPathCreateCopyByDashingPath(path, transform, phase, lengths, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateCopyByFlatteningSymbol uintptr
var _cGPathCreateCopyByFlatteningErr error

// TryCGPathCreateCopyByFlattening is like [CGPathCreateCopyByFlattening] but returns an error
// instead of panicking if CGPathCreateCopyByFlattening is unavailable at run time.
func TryCGPathCreateCopyByFlattening(path CGPathRef, flatteningThreshold float64) (CGPathRef, error) {
	if _cGPathCreateCopyByFlatteningSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateCopyByFlattening", "13.0", _cGPathCreateCopyByFlatteningErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(path)
	_args[1] = uintptr(math.Float64bits(flatteningThreshold))
	_r1, _, _ := appleffi.Call(_cGPathCreateCopyByFlatteningSymbol, 2, &_args, 0x2)
	return CGPathRef(_r1), nil
}

// CGPathCreateCopyByFlattening.
//
// It panics if CGPathCreateCopyByFlattening is unavailable at run time;
// use [TryCGPathCreateCopyByFlattening] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathCreateCopyByFlattening
func CGPathCreateCopyByFlattening(path CGPathRef, flatteningThreshold float64) CGPathRef {
	result, callErr := TryCGPathCreateCopyByFlattening(path, flatteningThreshold)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateCopyByIntersectingPathSymbol uintptr
var _cGPathCreateCopyByIntersectingPathErr error

// TryCGPathCreateCopyByIntersectingPath is like [CGPathCreateCopyByIntersectingPath] but returns an error
// instead of panicking if CGPathCreateCopyByIntersectingPath is unavailable at run time.
func TryCGPathCreateCopyByIntersectingPath(path CGPathRef, maskPath CGPathRef, evenOddFillRule bool) (CGPathRef, error) {
	if _cGPathCreateCopyByIntersectingPathSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateCopyByIntersectingPath", "13.0", _cGPathCreateCopyByIntersectingPathErr)
	}
	_r1 := appleffi.Call3(_cGPathCreateCopyByIntersectingPathSymbol, uintptr(path), uintptr(maskPath), ffiBoolToUintptr(evenOddFillRule))
	return CGPathRef(_r1), nil
}

// CGPathCreateCopyByIntersectingPath.
//
// It panics if CGPathCreateCopyByIntersectingPath is unavailable at run time;
// use [TryCGPathCreateCopyByIntersectingPath] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathCreateCopyByIntersectingPath
func CGPathCreateCopyByIntersectingPath(path CGPathRef, maskPath CGPathRef, evenOddFillRule bool) CGPathRef {
	result, callErr := TryCGPathCreateCopyByIntersectingPath(path, maskPath, evenOddFillRule)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateCopyByNormalizingSymbol uintptr
var _cGPathCreateCopyByNormalizingErr error

// TryCGPathCreateCopyByNormalizing is like [CGPathCreateCopyByNormalizing] but returns an error
// instead of panicking if CGPathCreateCopyByNormalizing is unavailable at run time.
func TryCGPathCreateCopyByNormalizing(path CGPathRef, evenOddFillRule bool) (CGPathRef, error) {
	if _cGPathCreateCopyByNormalizingSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateCopyByNormalizing", "13.0", _cGPathCreateCopyByNormalizingErr)
	}
	_r1 := appleffi.Call2(_cGPathCreateCopyByNormalizingSymbol, uintptr(path), ffiBoolToUintptr(evenOddFillRule))
	return CGPathRef(_r1), nil
}

// CGPathCreateCopyByNormalizing.
//
// It panics if CGPathCreateCopyByNormalizing is unavailable at run time;
// use [TryCGPathCreateCopyByNormalizing] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathCreateCopyByNormalizing
func CGPathCreateCopyByNormalizing(path CGPathRef, evenOddFillRule bool) CGPathRef {
	result, callErr := TryCGPathCreateCopyByNormalizing(path, evenOddFillRule)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateCopyByStrokingPathSymbol uintptr
var _cGPathCreateCopyByStrokingPathErr error

// TryCGPathCreateCopyByStrokingPath is like [CGPathCreateCopyByStrokingPath] but returns an error
// instead of panicking if CGPathCreateCopyByStrokingPath is unavailable at run time.
func TryCGPathCreateCopyByStrokingPath(path CGPathRef, transform *corefoundation.CGAffineTransform, lineWidth float64, lineCap CGLineCap, lineJoin CGLineJoin, miterLimit float64) (CGPathRef, error) {
	if _cGPathCreateCopyByStrokingPathSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateCopyByStrokingPath", "10.7", _cGPathCreateCopyByStrokingPathErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if transform != nil {
		_pinner.Pin(transform)
	}
	_args[0] = uintptr(path)
	_args[1] = uintptr(unsafe.Pointer(transform))
	_args[2] = uintptr(math.Float64bits(lineWidth))
	_args[3] = uintptr(lineCap)
	_args[4] = uintptr(lineJoin)
	_args[5] = uintptr(math.Float64bits(miterLimit))
	_r1, _, _ := appleffi.Call(_cGPathCreateCopyByStrokingPathSymbol, 6, &_args, 0x24)
	return CGPathRef(_r1), nil
}

// CGPathCreateCopyByStrokingPath creates a stroked copy of another path.
//
// It panics if CGPathCreateCopyByStrokingPath is unavailable at run time;
// use [TryCGPathCreateCopyByStrokingPath] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathCreateCopyByStrokingPath
func CGPathCreateCopyByStrokingPath(path CGPathRef, transform *corefoundation.CGAffineTransform, lineWidth float64, lineCap CGLineCap, lineJoin CGLineJoin, miterLimit float64) CGPathRef {
	result, callErr := TryCGPathCreateCopyByStrokingPath(path, transform, lineWidth, lineCap, lineJoin, miterLimit)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateCopyBySubtractingPathSymbol uintptr
var _cGPathCreateCopyBySubtractingPathErr error

// TryCGPathCreateCopyBySubtractingPath is like [CGPathCreateCopyBySubtractingPath] but returns an error
// instead of panicking if CGPathCreateCopyBySubtractingPath is unavailable at run time.
func TryCGPathCreateCopyBySubtractingPath(path CGPathRef, maskPath CGPathRef, evenOddFillRule bool) (CGPathRef, error) {
	if _cGPathCreateCopyBySubtractingPathSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateCopyBySubtractingPath", "13.0", _cGPathCreateCopyBySubtractingPathErr)
	}
	_r1 := appleffi.Call3(_cGPathCreateCopyBySubtractingPathSymbol, uintptr(path), uintptr(maskPath), ffiBoolToUintptr(evenOddFillRule))
	return CGPathRef(_r1), nil
}

// CGPathCreateCopyBySubtractingPath.
//
// It panics if CGPathCreateCopyBySubtractingPath is unavailable at run time;
// use [TryCGPathCreateCopyBySubtractingPath] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathCreateCopyBySubtractingPath
func CGPathCreateCopyBySubtractingPath(path CGPathRef, maskPath CGPathRef, evenOddFillRule bool) CGPathRef {
	result, callErr := TryCGPathCreateCopyBySubtractingPath(path, maskPath, evenOddFillRule)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateCopyBySymmetricDifferenceOfPathSymbol uintptr
var _cGPathCreateCopyBySymmetricDifferenceOfPathErr error

// TryCGPathCreateCopyBySymmetricDifferenceOfPath is like [CGPathCreateCopyBySymmetricDifferenceOfPath] but returns an error
// instead of panicking if CGPathCreateCopyBySymmetricDifferenceOfPath is unavailable at run time.
func TryCGPathCreateCopyBySymmetricDifferenceOfPath(path CGPathRef, maskPath CGPathRef, evenOddFillRule bool) (CGPathRef, error) {
	if _cGPathCreateCopyBySymmetricDifferenceOfPathSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateCopyBySymmetricDifferenceOfPath", "13.0", _cGPathCreateCopyBySymmetricDifferenceOfPathErr)
	}
	_r1 := appleffi.Call3(_cGPathCreateCopyBySymmetricDifferenceOfPathSymbol, uintptr(path), uintptr(maskPath), ffiBoolToUintptr(evenOddFillRule))
	return CGPathRef(_r1), nil
}

// CGPathCreateCopyBySymmetricDifferenceOfPath.
//
// It panics if CGPathCreateCopyBySymmetricDifferenceOfPath is unavailable at run time;
// use [TryCGPathCreateCopyBySymmetricDifferenceOfPath] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathCreateCopyBySymmetricDifferenceOfPath
func CGPathCreateCopyBySymmetricDifferenceOfPath(path CGPathRef, maskPath CGPathRef, evenOddFillRule bool) CGPathRef {
	result, callErr := TryCGPathCreateCopyBySymmetricDifferenceOfPath(path, maskPath, evenOddFillRule)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateCopyByTransformingPathSymbol uintptr
var _cGPathCreateCopyByTransformingPathErr error

// TryCGPathCreateCopyByTransformingPath is like [CGPathCreateCopyByTransformingPath] but returns an error
// instead of panicking if CGPathCreateCopyByTransformingPath is unavailable at run time.
func TryCGPathCreateCopyByTransformingPath(path CGPathRef, transform *corefoundation.CGAffineTransform) (CGPathRef, error) {
	if _cGPathCreateCopyByTransformingPathSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateCopyByTransformingPath", "10.7", _cGPathCreateCopyByTransformingPathErr)
	}
	_r1 := appleffi.Call2(_cGPathCreateCopyByTransformingPathSymbol, uintptr(path), uintptr(unsafe.Pointer(transform)))
	return CGPathRef(_r1), nil
}

// CGPathCreateCopyByTransformingPath creates an immutable copy of a graphics path transformed by a transformation matrix.
//
// It panics if CGPathCreateCopyByTransformingPath is unavailable at run time;
// use [TryCGPathCreateCopyByTransformingPath] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/copy(using:)
func CGPathCreateCopyByTransformingPath(path CGPathRef, transform *corefoundation.CGAffineTransform) CGPathRef {
	result, callErr := TryCGPathCreateCopyByTransformingPath(path, transform)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateCopyByUnioningPathSymbol uintptr
var _cGPathCreateCopyByUnioningPathErr error

// TryCGPathCreateCopyByUnioningPath is like [CGPathCreateCopyByUnioningPath] but returns an error
// instead of panicking if CGPathCreateCopyByUnioningPath is unavailable at run time.
func TryCGPathCreateCopyByUnioningPath(path CGPathRef, maskPath CGPathRef, evenOddFillRule bool) (CGPathRef, error) {
	if _cGPathCreateCopyByUnioningPathSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateCopyByUnioningPath", "13.0", _cGPathCreateCopyByUnioningPathErr)
	}
	_r1 := appleffi.Call3(_cGPathCreateCopyByUnioningPathSymbol, uintptr(path), uintptr(maskPath), ffiBoolToUintptr(evenOddFillRule))
	return CGPathRef(_r1), nil
}

// CGPathCreateCopyByUnioningPath.
//
// It panics if CGPathCreateCopyByUnioningPath is unavailable at run time;
// use [TryCGPathCreateCopyByUnioningPath] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathCreateCopyByUnioningPath
func CGPathCreateCopyByUnioningPath(path CGPathRef, maskPath CGPathRef, evenOddFillRule bool) CGPathRef {
	result, callErr := TryCGPathCreateCopyByUnioningPath(path, maskPath, evenOddFillRule)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateCopyOfLineByIntersectingPathSymbol uintptr
var _cGPathCreateCopyOfLineByIntersectingPathErr error

// TryCGPathCreateCopyOfLineByIntersectingPath is like [CGPathCreateCopyOfLineByIntersectingPath] but returns an error
// instead of panicking if CGPathCreateCopyOfLineByIntersectingPath is unavailable at run time.
func TryCGPathCreateCopyOfLineByIntersectingPath(path CGPathRef, maskPath CGPathRef, evenOddFillRule bool) (CGPathRef, error) {
	if _cGPathCreateCopyOfLineByIntersectingPathSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateCopyOfLineByIntersectingPath", "13.0", _cGPathCreateCopyOfLineByIntersectingPathErr)
	}
	_r1 := appleffi.Call3(_cGPathCreateCopyOfLineByIntersectingPathSymbol, uintptr(path), uintptr(maskPath), ffiBoolToUintptr(evenOddFillRule))
	return CGPathRef(_r1), nil
}

// CGPathCreateCopyOfLineByIntersectingPath.
//
// It panics if CGPathCreateCopyOfLineByIntersectingPath is unavailable at run time;
// use [TryCGPathCreateCopyOfLineByIntersectingPath] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathCreateCopyOfLineByIntersectingPath
func CGPathCreateCopyOfLineByIntersectingPath(path CGPathRef, maskPath CGPathRef, evenOddFillRule bool) CGPathRef {
	result, callErr := TryCGPathCreateCopyOfLineByIntersectingPath(path, maskPath, evenOddFillRule)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateCopyOfLineBySubtractingPathSymbol uintptr
var _cGPathCreateCopyOfLineBySubtractingPathErr error

// TryCGPathCreateCopyOfLineBySubtractingPath is like [CGPathCreateCopyOfLineBySubtractingPath] but returns an error
// instead of panicking if CGPathCreateCopyOfLineBySubtractingPath is unavailable at run time.
func TryCGPathCreateCopyOfLineBySubtractingPath(path CGPathRef, maskPath CGPathRef, evenOddFillRule bool) (CGPathRef, error) {
	if _cGPathCreateCopyOfLineBySubtractingPathSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathCreateCopyOfLineBySubtractingPath", "13.0", _cGPathCreateCopyOfLineBySubtractingPathErr)
	}
	_r1 := appleffi.Call3(_cGPathCreateCopyOfLineBySubtractingPathSymbol, uintptr(path), uintptr(maskPath), ffiBoolToUintptr(evenOddFillRule))
	return CGPathRef(_r1), nil
}

// CGPathCreateCopyOfLineBySubtractingPath.
//
// It panics if CGPathCreateCopyOfLineBySubtractingPath is unavailable at run time;
// use [TryCGPathCreateCopyOfLineBySubtractingPath] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathCreateCopyOfLineBySubtractingPath
func CGPathCreateCopyOfLineBySubtractingPath(path CGPathRef, maskPath CGPathRef, evenOddFillRule bool) CGPathRef {
	result, callErr := TryCGPathCreateCopyOfLineBySubtractingPath(path, maskPath, evenOddFillRule)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateMutable func() CGMutablePathRef
var _cGPathCreateMutableErr error

// TryCGPathCreateMutable is like [CGPathCreateMutable] but returns an error
// instead of panicking if CGPathCreateMutable is unavailable at run time.
func TryCGPathCreateMutable() (CGMutablePathRef, error) {
	if _cGPathCreateMutable == nil {
		return *new(CGMutablePathRef), symbolCallError("CGPathCreateMutable", "10.2", _cGPathCreateMutableErr)
	}
	return _cGPathCreateMutable(), nil
}

// CGPathCreateMutable creates a mutable graphics path.
//
// It panics if CGPathCreateMutable is unavailable at run time;
// use [TryCGPathCreateMutable] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGMutablePath/init()
func CGPathCreateMutable() CGMutablePathRef {
	result, callErr := TryCGPathCreateMutable()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateMutableCopy func(path CGPathRef) CGMutablePathRef
var _cGPathCreateMutableCopyErr error

// TryCGPathCreateMutableCopy is like [CGPathCreateMutableCopy] but returns an error
// instead of panicking if CGPathCreateMutableCopy is unavailable at run time.
func TryCGPathCreateMutableCopy(path CGPathRef) (CGMutablePathRef, error) {
	if _cGPathCreateMutableCopy == nil {
		return *new(CGMutablePathRef), symbolCallError("CGPathCreateMutableCopy", "10.2", _cGPathCreateMutableCopyErr)
	}
	return _cGPathCreateMutableCopy(path), nil
}

// CGPathCreateMutableCopy creates a mutable copy of an existing graphics path.
//
// It panics if CGPathCreateMutableCopy is unavailable at run time;
// use [TryCGPathCreateMutableCopy] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/mutableCopy()
func CGPathCreateMutableCopy(path CGPathRef) CGMutablePathRef {
	result, callErr := TryCGPathCreateMutableCopy(path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateMutableCopyByTransformingPath func(path CGPathRef, transform *corefoundation.CGAffineTransform) CGMutablePathRef
var _cGPathCreateMutableCopyByTransformingPathErr error

// TryCGPathCreateMutableCopyByTransformingPath is like [CGPathCreateMutableCopyByTransformingPath] but returns an error
// instead of panicking if CGPathCreateMutableCopyByTransformingPath is unavailable at run time.
func TryCGPathCreateMutableCopyByTransformingPath(path CGPathRef, transform *corefoundation.CGAffineTransform) (CGMutablePathRef, error) {
	if _cGPathCreateMutableCopyByTransformingPath == nil {
		return *new(CGMutablePathRef), symbolCallError("CGPathCreateMutableCopyByTransformingPath", "10.7", _cGPathCreateMutableCopyByTransformingPathErr)
	}
	return _cGPathCreateMutableCopyByTransformingPath(path, transform), nil
}

// CGPathCreateMutableCopyByTransformingPath creates a mutable copy of a graphics path transformed by a transformation matrix.
//
// It panics if CGPathCreateMutableCopyByTransformingPath is unavailable at run time;
// use [TryCGPathCreateMutableCopyByTransformingPath] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/mutableCopy(using:)
func CGPathCreateMutableCopyByTransformingPath(path CGPathRef, transform *corefoundation.CGAffineTransform) CGMutablePathRef {
	result, callErr := TryCGPathCreateMutableCopyByTransformingPath(path, transform)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathCreateSeparateComponentsSymbol uintptr
var _cGPathCreateSeparateComponentsErr error

// TryCGPathCreateSeparateComponents is like [CGPathCreateSeparateComponents] but returns an error
// instead of panicking if CGPathCreateSeparateComponents is unavailable at run time.
func TryCGPathCreateSeparateComponents(path CGPathRef, evenOddFillRule bool) (corefoundation.CFArrayRef, error) {
	if _cGPathCreateSeparateComponentsSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("CGPathCreateSeparateComponents", "13.0", _cGPathCreateSeparateComponentsErr)
	}
	_r1 := appleffi.Call2(_cGPathCreateSeparateComponentsSymbol, uintptr(path), ffiBoolToUintptr(evenOddFillRule))
	return corefoundation.CFArrayRef(_r1), nil
}

// CGPathCreateSeparateComponents.
//
// It panics if CGPathCreateSeparateComponents is unavailable at run time;
// use [TryCGPathCreateSeparateComponents] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathCreateSeparateComponents
func CGPathCreateSeparateComponents(path CGPathRef, evenOddFillRule bool) corefoundation.CFArrayRef {
	result, callErr := TryCGPathCreateSeparateComponents(path, evenOddFillRule)
	if callErr != nil {
		panic(callErr)
	}
	return result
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

var _cGPathEqualToPathSymbol uintptr
var _cGPathEqualToPathErr error

// TryCGPathEqualToPath is like [CGPathEqualToPath] but returns an error
// instead of panicking if CGPathEqualToPath is unavailable at run time.
func TryCGPathEqualToPath(path1 CGPathRef, path2 CGPathRef) (bool, error) {
	if _cGPathEqualToPathSymbol == 0 {
		return false, symbolCallError("CGPathEqualToPath", "10.2", _cGPathEqualToPathErr)
	}
	_r1 := appleffi.Call2(_cGPathEqualToPathSymbol, uintptr(path1), uintptr(path2))
	return byte(_r1) != 0, nil
}

// CGPathEqualToPath indicates whether two graphics paths are equivalent.
//
// It panics if CGPathEqualToPath is unavailable at run time;
// use [TryCGPathEqualToPath] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathEqualToPath
func CGPathEqualToPath(path1 CGPathRef, path2 CGPathRef) bool {
	result, callErr := TryCGPathEqualToPath(path1, path2)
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

var _cGPathGetCurrentPoint func(path CGPathRef) corefoundation.CGPoint
var _cGPathGetCurrentPointErr error

// TryCGPathGetCurrentPoint is like [CGPathGetCurrentPoint] but returns an error
// instead of panicking if CGPathGetCurrentPoint is unavailable at run time.
func TryCGPathGetCurrentPoint(path CGPathRef) (corefoundation.CGPoint, error) {
	if _cGPathGetCurrentPoint == nil {
		return corefoundation.CGPoint{}, symbolCallError("CGPathGetCurrentPoint", "10.2", _cGPathGetCurrentPointErr)
	}
	return _cGPathGetCurrentPoint(path), nil
}

// CGPathGetCurrentPoint returns the current point in a graphics path.
//
// It panics if CGPathGetCurrentPoint is unavailable at run time;
// use [TryCGPathGetCurrentPoint] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/currentPoint
func CGPathGetCurrentPoint(path CGPathRef) corefoundation.CGPoint {
	result, callErr := TryCGPathGetCurrentPoint(path)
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

var _cGPathGetTypeIDSymbol uintptr
var _cGPathGetTypeIDErr error

// TryCGPathGetTypeID is like [CGPathGetTypeID] but returns an error
// instead of panicking if CGPathGetTypeID is unavailable at run time.
func TryCGPathGetTypeID() (uint, error) {
	if _cGPathGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGPathGetTypeID", "10.2", _cGPathGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGPathGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGPathGetTypeID returns the Core Foundation type identifier for Core Graphics paths.
//
// It panics if CGPathGetTypeID is unavailable at run time;
// use [TryCGPathGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/typeID
func CGPathGetTypeID() uint {
	result, callErr := TryCGPathGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathIntersectsPathSymbol uintptr
var _cGPathIntersectsPathErr error

// TryCGPathIntersectsPath is like [CGPathIntersectsPath] but returns an error
// instead of panicking if CGPathIntersectsPath is unavailable at run time.
func TryCGPathIntersectsPath(path1 CGPathRef, path2 CGPathRef, evenOddFillRule bool) (bool, error) {
	if _cGPathIntersectsPathSymbol == 0 {
		return false, symbolCallError("CGPathIntersectsPath", "13.0", _cGPathIntersectsPathErr)
	}
	_r1 := appleffi.Call3(_cGPathIntersectsPathSymbol, uintptr(path1), uintptr(path2), ffiBoolToUintptr(evenOddFillRule))
	return byte(_r1) != 0, nil
}

// CGPathIntersectsPath.
//
// It panics if CGPathIntersectsPath is unavailable at run time;
// use [TryCGPathIntersectsPath] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathIntersectsPath
func CGPathIntersectsPath(path1 CGPathRef, path2 CGPathRef, evenOddFillRule bool) bool {
	result, callErr := TryCGPathIntersectsPath(path1, path2, evenOddFillRule)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathIsEmptySymbol uintptr
var _cGPathIsEmptyErr error

// TryCGPathIsEmpty is like [CGPathIsEmpty] but returns an error
// instead of panicking if CGPathIsEmpty is unavailable at run time.
func TryCGPathIsEmpty(path CGPathRef) (bool, error) {
	if _cGPathIsEmptySymbol == 0 {
		return false, symbolCallError("CGPathIsEmpty", "10.2", _cGPathIsEmptyErr)
	}
	_r1 := appleffi.Call1(_cGPathIsEmptySymbol, uintptr(path))
	return byte(_r1) != 0, nil
}

// CGPathIsEmpty indicates whether or not a graphics path is empty.
//
// It panics if CGPathIsEmpty is unavailable at run time;
// use [TryCGPathIsEmpty] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/isEmpty
func CGPathIsEmpty(path CGPathRef) bool {
	result, callErr := TryCGPathIsEmpty(path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathIsRectSymbol uintptr
var _cGPathIsRectErr error

// TryCGPathIsRect is like [CGPathIsRect] but returns an error
// instead of panicking if CGPathIsRect is unavailable at run time.
func TryCGPathIsRect(path CGPathRef, rect *corefoundation.CGRect) (bool, error) {
	if _cGPathIsRectSymbol == 0 {
		return false, symbolCallError("CGPathIsRect", "10.2", _cGPathIsRectErr)
	}
	_r1 := appleffi.Call2(_cGPathIsRectSymbol, uintptr(path), uintptr(unsafe.Pointer(rect)))
	return byte(_r1) != 0, nil
}

// CGPathIsRect indicates whether or not a graphics path represents a rectangle.
//
// It panics if CGPathIsRect is unavailable at run time;
// use [TryCGPathIsRect] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPath/isRect(_:)
func CGPathIsRect(path CGPathRef, rect *corefoundation.CGRect) bool {
	result, callErr := TryCGPathIsRect(path, rect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPathMoveToPoint func(path CGMutablePathRef, m *corefoundation.CGAffineTransform, x float64, y float64)
var _cGPathMoveToPointErr error

// TryCGPathMoveToPoint is like [CGPathMoveToPoint] but returns an error
// instead of panicking if CGPathMoveToPoint is unavailable at run time.
func TryCGPathMoveToPoint(path CGMutablePathRef, m *corefoundation.CGAffineTransform, x float64, y float64) error {
	if _cGPathMoveToPoint == nil {
		return symbolCallError("CGPathMoveToPoint", "10.2", _cGPathMoveToPointErr)
	}
	_cGPathMoveToPoint(path, m, x, y)
	return nil
}

// CGPathMoveToPoint starts a new subpath at a specified location in a mutable graphics path.
//
// It panics if CGPathMoveToPoint is unavailable at run time;
// use [TryCGPathMoveToPoint] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathMoveToPoint
func CGPathMoveToPoint(path CGMutablePathRef, m *corefoundation.CGAffineTransform, x float64, y float64) {
	if callErr := TryCGPathMoveToPoint(path, m, x, y); callErr != nil {
		panic(callErr)
	}
}

var _cGPathReleaseSymbol uintptr
var _cGPathReleaseErr error

// TryCGPathRelease is like [CGPathRelease] but returns an error
// instead of panicking if CGPathRelease is unavailable at run time.
func TryCGPathRelease(path CGPathRef) error {
	if _cGPathReleaseSymbol == 0 {
		return symbolCallError("CGPathRelease", "10.2", _cGPathReleaseErr)
	}
	appleffi.Call1(_cGPathReleaseSymbol, uintptr(path))
	return nil
}

// CGPathRelease decrements the retain count of a graphics path.
//
// It panics if CGPathRelease is unavailable at run time;
// use [TryCGPathRelease] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathRelease
func CGPathRelease(path CGPathRef) {
	if callErr := TryCGPathRelease(path); callErr != nil {
		panic(callErr)
	}
}

var _cGPathRetainSymbol uintptr
var _cGPathRetainErr error

// TryCGPathRetain is like [CGPathRetain] but returns an error
// instead of panicking if CGPathRetain is unavailable at run time.
func TryCGPathRetain(path CGPathRef) (CGPathRef, error) {
	if _cGPathRetainSymbol == 0 {
		return *new(CGPathRef), symbolCallError("CGPathRetain", "10.2", _cGPathRetainErr)
	}
	_r1 := appleffi.Call1(_cGPathRetainSymbol, uintptr(path))
	return CGPathRef(_r1), nil
}

// CGPathRetain increments the retain count of a graphics path.
//
// It panics if CGPathRetain is unavailable at run time;
// use [TryCGPathRetain] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPathRetain
func CGPathRetain(path CGPathRef) CGPathRef {
	result, callErr := TryCGPathRetain(path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPatternCreate func(info unsafe.Pointer, bounds corefoundation.CGRect, matrix corefoundation.CGAffineTransform, xStep float64, yStep float64, tiling CGPatternTiling, isColored bool, callbacks *CGPatternCallbacks) CGPatternRef
var _cGPatternCreateErr error

// TryCGPatternCreate is like [CGPatternCreate] but returns an error
// instead of panicking if CGPatternCreate is unavailable at run time.
func TryCGPatternCreate(info unsafe.Pointer, bounds corefoundation.CGRect, matrix corefoundation.CGAffineTransform, xStep float64, yStep float64, tiling CGPatternTiling, isColored bool, callbacks *CGPatternCallbacks) (CGPatternRef, error) {
	if _cGPatternCreate == nil {
		return *new(CGPatternRef), symbolCallError("CGPatternCreate", "10.0", _cGPatternCreateErr)
	}
	return _cGPatternCreate(info, bounds, matrix, xStep, yStep, tiling, isColored, callbacks), nil
}

// CGPatternCreate creates a pattern object.
//
// It panics if CGPatternCreate is unavailable at run time;
// use [TryCGPatternCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPattern/init(info:bounds:matrix:xStep:yStep:tiling:isColored:callbacks:)
func CGPatternCreate(info unsafe.Pointer, bounds corefoundation.CGRect, matrix corefoundation.CGAffineTransform, xStep float64, yStep float64, tiling CGPatternTiling, isColored bool, callbacks *CGPatternCallbacks) CGPatternRef {
	result, callErr := TryCGPatternCreate(info, bounds, matrix, xStep, yStep, tiling, isColored, callbacks)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPatternGetTypeIDSymbol uintptr
var _cGPatternGetTypeIDErr error

// TryCGPatternGetTypeID is like [CGPatternGetTypeID] but returns an error
// instead of panicking if CGPatternGetTypeID is unavailable at run time.
func TryCGPatternGetTypeID() (uint, error) {
	if _cGPatternGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGPatternGetTypeID", "10.2", _cGPatternGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGPatternGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGPatternGetTypeID returns the type identifier for Core Graphics patterns.
//
// It panics if CGPatternGetTypeID is unavailable at run time;
// use [TryCGPatternGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPattern/typeID
func CGPatternGetTypeID() uint {
	result, callErr := TryCGPatternGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPatternRelease func(pattern CGPatternRef)
var _cGPatternReleaseErr error

// TryCGPatternRelease is like [CGPatternRelease] but returns an error
// instead of panicking if CGPatternRelease is unavailable at run time.
func TryCGPatternRelease(pattern CGPatternRef) error {
	if _cGPatternRelease == nil {
		return symbolCallError("CGPatternRelease", "10.0", _cGPatternReleaseErr)
	}
	_cGPatternRelease(pattern)
	return nil
}

// CGPatternRelease decrements the retain count of a Core Graphics pattern.
//
// It panics if CGPatternRelease is unavailable at run time;
// use [TryCGPatternRelease] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPatternRelease
func CGPatternRelease(pattern CGPatternRef) {
	if callErr := TryCGPatternRelease(pattern); callErr != nil {
		panic(callErr)
	}
}

var _cGPatternRetain func(pattern CGPatternRef) CGPatternRef
var _cGPatternRetainErr error

// TryCGPatternRetain is like [CGPatternRetain] but returns an error
// instead of panicking if CGPatternRetain is unavailable at run time.
func TryCGPatternRetain(pattern CGPatternRef) (CGPatternRef, error) {
	if _cGPatternRetain == nil {
		return *new(CGPatternRef), symbolCallError("CGPatternRetain", "10.0", _cGPatternRetainErr)
	}
	return _cGPatternRetain(pattern), nil
}

// CGPatternRetain increments the retain count of a Core Graphics pattern.
//
// It panics if CGPatternRetain is unavailable at run time;
// use [TryCGPatternRetain] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPatternRetain
func CGPatternRetain(pattern CGPatternRef) CGPatternRef {
	result, callErr := TryCGPatternRetain(pattern)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPointApplyAffineTransform func(point corefoundation.CGPoint, t corefoundation.CGAffineTransform) corefoundation.CGPoint
var _cGPointApplyAffineTransformErr error

// TryCGPointApplyAffineTransform is like [CGPointApplyAffineTransform] but returns an error
// instead of panicking if CGPointApplyAffineTransform is unavailable at run time.
func TryCGPointApplyAffineTransform(point corefoundation.CGPoint, t corefoundation.CGAffineTransform) (corefoundation.CGPoint, error) {
	if _cGPointApplyAffineTransform == nil {
		return corefoundation.CGPoint{}, symbolCallError("CGPointApplyAffineTransform", "10.0", _cGPointApplyAffineTransformErr)
	}
	return _cGPointApplyAffineTransform(point, t), nil
}

// CGPointApplyAffineTransform returns the point resulting from an affine transformation of an existing point.
//
// It panics if CGPointApplyAffineTransform is unavailable at run time;
// use [TryCGPointApplyAffineTransform] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPointApplyAffineTransform(_:_:)
func CGPointApplyAffineTransform(point corefoundation.CGPoint, t corefoundation.CGAffineTransform) corefoundation.CGPoint {
	result, callErr := TryCGPointApplyAffineTransform(point, t)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPointCreateDictionaryRepresentation func(point corefoundation.CGPoint) corefoundation.CFDictionaryRef
var _cGPointCreateDictionaryRepresentationErr error

// TryCGPointCreateDictionaryRepresentation is like [CGPointCreateDictionaryRepresentation] but returns an error
// instead of panicking if CGPointCreateDictionaryRepresentation is unavailable at run time.
func TryCGPointCreateDictionaryRepresentation(point corefoundation.CGPoint) (corefoundation.CFDictionaryRef, error) {
	if _cGPointCreateDictionaryRepresentation == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CGPointCreateDictionaryRepresentation", "10.5", _cGPointCreateDictionaryRepresentationErr)
	}
	return _cGPointCreateDictionaryRepresentation(point), nil
}

// CGPointCreateDictionaryRepresentation returns a dictionary representation of the specified point.
//
// It panics if CGPointCreateDictionaryRepresentation is unavailable at run time;
// use [TryCGPointCreateDictionaryRepresentation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPointCreateDictionaryRepresentation(_:)
func CGPointCreateDictionaryRepresentation(point corefoundation.CGPoint) corefoundation.CFDictionaryRef {
	result, callErr := TryCGPointCreateDictionaryRepresentation(point)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPointEqualToPoint func(point1 corefoundation.CGPoint, point2 corefoundation.CGPoint) bool
var _cGPointEqualToPointErr error

// TryCGPointEqualToPoint is like [CGPointEqualToPoint] but returns an error
// instead of panicking if CGPointEqualToPoint is unavailable at run time.
func TryCGPointEqualToPoint(point1 corefoundation.CGPoint, point2 corefoundation.CGPoint) (bool, error) {
	if _cGPointEqualToPoint == nil {
		return false, symbolCallError("CGPointEqualToPoint", "10.0", _cGPointEqualToPointErr)
	}
	return _cGPointEqualToPoint(point1, point2), nil
}

// CGPointEqualToPoint returns whether two points are equal.
//
// It panics if CGPointEqualToPoint is unavailable at run time;
// use [TryCGPointEqualToPoint] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: The [CGPoint](<https://developer.apple.com/documentation/CoreFoundation/CGPoint>) type adopts the [Equatable] protocol; use the `==` operator instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPointEqualToPoint(_:_:)
func CGPointEqualToPoint(point1 corefoundation.CGPoint, point2 corefoundation.CGPoint) bool {
	result, callErr := TryCGPointEqualToPoint(point1, point2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPointMakeWithDictionaryRepresentationSymbol uintptr
var _cGPointMakeWithDictionaryRepresentationErr error

// TryCGPointMakeWithDictionaryRepresentation is like [CGPointMakeWithDictionaryRepresentation] but returns an error
// instead of panicking if CGPointMakeWithDictionaryRepresentation is unavailable at run time.
func TryCGPointMakeWithDictionaryRepresentation(dict corefoundation.CFDictionaryRef, point *corefoundation.CGPoint) (bool, error) {
	if _cGPointMakeWithDictionaryRepresentationSymbol == 0 {
		return false, symbolCallError("CGPointMakeWithDictionaryRepresentation", "10.5", _cGPointMakeWithDictionaryRepresentationErr)
	}
	_r1 := appleffi.Call2(_cGPointMakeWithDictionaryRepresentationSymbol, uintptr(dict), uintptr(unsafe.Pointer(point)))
	return byte(_r1) != 0, nil
}

// CGPointMakeWithDictionaryRepresentation fills in a point using the contents of the specified dictionary.
//
// It panics if CGPointMakeWithDictionaryRepresentation is unavailable at run time;
// use [TryCGPointMakeWithDictionaryRepresentation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPointMakeWithDictionaryRepresentation(_:_:)
func CGPointMakeWithDictionaryRepresentation(dict corefoundation.CFDictionaryRef, point *corefoundation.CGPoint) bool {
	result, callErr := TryCGPointMakeWithDictionaryRepresentation(dict, point)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPostMouseEvent func(mouseCursorPosition corefoundation.CGPoint, updateMouseCursorPosition int32, buttonCount CGButtonCount, mouseButtonDown int32) CGError
var _cGPostMouseEventErr error

// TryCGPostMouseEvent is like [CGPostMouseEvent] but returns an error
// instead of panicking if CGPostMouseEvent is unavailable at run time.
func TryCGPostMouseEvent(mouseCursorPosition corefoundation.CGPoint, updateMouseCursorPosition int32, buttonCount CGButtonCount, mouseButtonDown int32) (CGError, error) {
	if _cGPostMouseEvent == nil {
		return *new(CGError), symbolCallError("CGPostMouseEvent", "10.0", _cGPostMouseEventErr)
	}
	return _cGPostMouseEvent(mouseCursorPosition, updateMouseCursorPosition, buttonCount, mouseButtonDown), nil
}

// CGPostMouseEvent synthesizes a low-level mouse-button event on the local machine.
//
// It panics if CGPostMouseEvent is unavailable at run time;
// use [TryCGPostMouseEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPostMouseEvent
func CGPostMouseEvent(mouseCursorPosition corefoundation.CGPoint, updateMouseCursorPosition int32, buttonCount CGButtonCount, mouseButtonDown int32) CGError {
	result, callErr := TryCGPostMouseEvent(mouseCursorPosition, updateMouseCursorPosition, buttonCount, mouseButtonDown)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPostScrollWheelEventSymbol uintptr
var _cGPostScrollWheelEventErr error

// TryCGPostScrollWheelEvent is like [CGPostScrollWheelEvent] but returns an error
// instead of panicking if CGPostScrollWheelEvent is unavailable at run time.
func TryCGPostScrollWheelEvent(wheelCount CGWheelCount, wheel1 int32) (CGError, error) {
	if _cGPostScrollWheelEventSymbol == 0 {
		return *new(CGError), symbolCallError("CGPostScrollWheelEvent", "10.0", _cGPostScrollWheelEventErr)
	}
	_r1 := appleffi.Call2(_cGPostScrollWheelEventSymbol, uintptr(wheelCount), uintptr(wheel1))
	return CGError(_r1), nil
}

// CGPostScrollWheelEvent synthesizes a low-level scrolling event on the local machine.
//
// It panics if CGPostScrollWheelEvent is unavailable at run time;
// use [TryCGPostScrollWheelEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPostScrollWheelEvent
func CGPostScrollWheelEvent(wheelCount CGWheelCount, wheel1 int32) CGError {
	result, callErr := TryCGPostScrollWheelEvent(wheelCount, wheel1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPreflightListenEventAccessSymbol uintptr
var _cGPreflightListenEventAccessErr error

// TryCGPreflightListenEventAccess is like [CGPreflightListenEventAccess] but returns an error
// instead of panicking if CGPreflightListenEventAccess is unavailable at run time.
func TryCGPreflightListenEventAccess() (bool, error) {
	if _cGPreflightListenEventAccessSymbol == 0 {
		return false, symbolCallError("CGPreflightListenEventAccess", "10.15", _cGPreflightListenEventAccessErr)
	}
	_r1 := appleffi.Call0(_cGPreflightListenEventAccessSymbol)
	return byte(_r1) != 0, nil
}

// CGPreflightListenEventAccess.
//
// It panics if CGPreflightListenEventAccess is unavailable at run time;
// use [TryCGPreflightListenEventAccess] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPreflightListenEventAccess()
func CGPreflightListenEventAccess() bool {
	result, callErr := TryCGPreflightListenEventAccess()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPreflightPostEventAccessSymbol uintptr
var _cGPreflightPostEventAccessErr error

// TryCGPreflightPostEventAccess is like [CGPreflightPostEventAccess] but returns an error
// instead of panicking if CGPreflightPostEventAccess is unavailable at run time.
func TryCGPreflightPostEventAccess() (bool, error) {
	if _cGPreflightPostEventAccessSymbol == 0 {
		return false, symbolCallError("CGPreflightPostEventAccess", "10.15", _cGPreflightPostEventAccessErr)
	}
	_r1 := appleffi.Call0(_cGPreflightPostEventAccessSymbol)
	return byte(_r1) != 0, nil
}

// CGPreflightPostEventAccess.
//
// It panics if CGPreflightPostEventAccess is unavailable at run time;
// use [TryCGPreflightPostEventAccess] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPreflightPostEventAccess()
func CGPreflightPostEventAccess() bool {
	result, callErr := TryCGPreflightPostEventAccess()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGPreflightScreenCaptureAccessSymbol uintptr
var _cGPreflightScreenCaptureAccessErr error

// TryCGPreflightScreenCaptureAccess is like [CGPreflightScreenCaptureAccess] but returns an error
// instead of panicking if CGPreflightScreenCaptureAccess is unavailable at run time.
func TryCGPreflightScreenCaptureAccess() (bool, error) {
	if _cGPreflightScreenCaptureAccessSymbol == 0 {
		return false, symbolCallError("CGPreflightScreenCaptureAccess", "10.15", _cGPreflightScreenCaptureAccessErr)
	}
	_r1 := appleffi.Call0(_cGPreflightScreenCaptureAccessSymbol)
	return byte(_r1) != 0, nil
}

// CGPreflightScreenCaptureAccess.
//
// It panics if CGPreflightScreenCaptureAccess is unavailable at run time;
// use [TryCGPreflightScreenCaptureAccess] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGPreflightScreenCaptureAccess()
func CGPreflightScreenCaptureAccess() bool {
	result, callErr := TryCGPreflightScreenCaptureAccess()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRectApplyAffineTransform func(rect corefoundation.CGRect, t corefoundation.CGAffineTransform) corefoundation.CGRect
var _cGRectApplyAffineTransformErr error

// TryCGRectApplyAffineTransform is like [CGRectApplyAffineTransform] but returns an error
// instead of panicking if CGRectApplyAffineTransform is unavailable at run time.
func TryCGRectApplyAffineTransform(rect corefoundation.CGRect, t corefoundation.CGAffineTransform) (corefoundation.CGRect, error) {
	if _cGRectApplyAffineTransform == nil {
		return corefoundation.CGRect{}, symbolCallError("CGRectApplyAffineTransform", "10.4", _cGRectApplyAffineTransformErr)
	}
	return _cGRectApplyAffineTransform(rect, t), nil
}

// CGRectApplyAffineTransform applies an affine transform to a rectangle.
//
// It panics if CGRectApplyAffineTransform is unavailable at run time;
// use [TryCGRectApplyAffineTransform] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectApplyAffineTransform(_:_:)
func CGRectApplyAffineTransform(rect corefoundation.CGRect, t corefoundation.CGAffineTransform) corefoundation.CGRect {
	result, callErr := TryCGRectApplyAffineTransform(rect, t)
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
// Deprecated: The [CGRect](<https://developer.apple.com/documentation/CoreFoundation/CGRect>) type adopts the [Equatable] protocol; use the `==` operator instead.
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

var _cGRectMakeWithDictionaryRepresentationSymbol uintptr
var _cGRectMakeWithDictionaryRepresentationErr error

// TryCGRectMakeWithDictionaryRepresentation is like [CGRectMakeWithDictionaryRepresentation] but returns an error
// instead of panicking if CGRectMakeWithDictionaryRepresentation is unavailable at run time.
func TryCGRectMakeWithDictionaryRepresentation(dict corefoundation.CFDictionaryRef, rect *corefoundation.CGRect) (bool, error) {
	if _cGRectMakeWithDictionaryRepresentationSymbol == 0 {
		return false, symbolCallError("CGRectMakeWithDictionaryRepresentation", "10.5", _cGRectMakeWithDictionaryRepresentationErr)
	}
	_r1 := appleffi.Call2(_cGRectMakeWithDictionaryRepresentationSymbol, uintptr(dict), uintptr(unsafe.Pointer(rect)))
	return byte(_r1) != 0, nil
}

// CGRectMakeWithDictionaryRepresentation fills in a rectangle using the contents of the specified dictionary.
//
// It panics if CGRectMakeWithDictionaryRepresentation is unavailable at run time;
// use [TryCGRectMakeWithDictionaryRepresentation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRectMakeWithDictionaryRepresentation(_:_:)
func CGRectMakeWithDictionaryRepresentation(dict corefoundation.CFDictionaryRef, rect *corefoundation.CGRect) bool {
	result, callErr := TryCGRectMakeWithDictionaryRepresentation(dict, rect)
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

var _cGReleaseAllDisplaysSymbol uintptr
var _cGReleaseAllDisplaysErr error

// TryCGReleaseAllDisplays is like [CGReleaseAllDisplays] but returns an error
// instead of panicking if CGReleaseAllDisplays is unavailable at run time.
func TryCGReleaseAllDisplays() (CGError, error) {
	if _cGReleaseAllDisplaysSymbol == 0 {
		return *new(CGError), symbolCallError("CGReleaseAllDisplays", "10.0", _cGReleaseAllDisplaysErr)
	}
	_r1 := appleffi.Call0(_cGReleaseAllDisplaysSymbol)
	return CGError(_r1), nil
}

// CGReleaseAllDisplays releases all captured displays.
//
// It panics if CGReleaseAllDisplays is unavailable at run time;
// use [TryCGReleaseAllDisplays] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGReleaseAllDisplays()
func CGReleaseAllDisplays() CGError {
	result, callErr := TryCGReleaseAllDisplays()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGReleaseDisplayFadeReservationSymbol uintptr
var _cGReleaseDisplayFadeReservationErr error

// TryCGReleaseDisplayFadeReservation is like [CGReleaseDisplayFadeReservation] but returns an error
// instead of panicking if CGReleaseDisplayFadeReservation is unavailable at run time.
func TryCGReleaseDisplayFadeReservation(token CGDisplayFadeReservationToken) (CGError, error) {
	if _cGReleaseDisplayFadeReservationSymbol == 0 {
		return *new(CGError), symbolCallError("CGReleaseDisplayFadeReservation", "10.2", _cGReleaseDisplayFadeReservationErr)
	}
	_r1 := appleffi.Call1(_cGReleaseDisplayFadeReservationSymbol, uintptr(token))
	return CGError(_r1), nil
}

// CGReleaseDisplayFadeReservation releases a display fade reservation, and unfades the display if needed.
//
// It panics if CGReleaseDisplayFadeReservation is unavailable at run time;
// use [TryCGReleaseDisplayFadeReservation] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGReleaseDisplayFadeReservation(_:)
func CGReleaseDisplayFadeReservation(token CGDisplayFadeReservationToken) CGError {
	result, callErr := TryCGReleaseDisplayFadeReservation(token)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRenderingBufferLockBytePtr func(provider CGRenderingBufferProviderRef) unsafe.Pointer
var _cGRenderingBufferLockBytePtrErr error

// TryCGRenderingBufferLockBytePtr is like [CGRenderingBufferLockBytePtr] but returns an error
// instead of panicking if CGRenderingBufferLockBytePtr is unavailable at run time.
func TryCGRenderingBufferLockBytePtr(provider CGRenderingBufferProviderRef) (unsafe.Pointer, error) {
	if _cGRenderingBufferLockBytePtr == nil {
		return nil, symbolCallError("CGRenderingBufferLockBytePtr", "26.0", _cGRenderingBufferLockBytePtrErr)
	}
	return _cGRenderingBufferLockBytePtr(provider), nil
}

// CGRenderingBufferLockBytePtr.
//
// It panics if CGRenderingBufferLockBytePtr is unavailable at run time;
// use [TryCGRenderingBufferLockBytePtr] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRenderingBufferLockBytePtr
func CGRenderingBufferLockBytePtr(provider CGRenderingBufferProviderRef) unsafe.Pointer {
	result, callErr := TryCGRenderingBufferLockBytePtr(provider)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRenderingBufferProviderCreate func(info unsafe.Pointer, size uintptr, lockPointer unsafe.Pointer) CGRenderingBufferProviderRef
var _cGRenderingBufferProviderCreateErr error

// TryCGRenderingBufferProviderCreate is like [CGRenderingBufferProviderCreate] but returns an error
// instead of panicking if CGRenderingBufferProviderCreate is unavailable at run time.
func TryCGRenderingBufferProviderCreate(info unsafe.Pointer, size uintptr, lockPointer unsafe.Pointer) (CGRenderingBufferProviderRef, error) {
	if _cGRenderingBufferProviderCreate == nil {
		return *new(CGRenderingBufferProviderRef), symbolCallError("CGRenderingBufferProviderCreate", "26.0", _cGRenderingBufferProviderCreateErr)
	}
	return _cGRenderingBufferProviderCreate(info, size, lockPointer), nil
}

// CGRenderingBufferProviderCreate.
//
// It panics if CGRenderingBufferProviderCreate is unavailable at run time;
// use [TryCGRenderingBufferProviderCreate] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRenderingBufferProviderCreate
func CGRenderingBufferProviderCreate(info unsafe.Pointer, size uintptr, lockPointer unsafe.Pointer) CGRenderingBufferProviderRef {
	result, callErr := TryCGRenderingBufferProviderCreate(info, size, lockPointer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRenderingBufferProviderCreateWithCFData func(data corefoundation.CFMutableDataRef) CGRenderingBufferProviderRef
var _cGRenderingBufferProviderCreateWithCFDataErr error

// TryCGRenderingBufferProviderCreateWithCFData is like [CGRenderingBufferProviderCreateWithCFData] but returns an error
// instead of panicking if CGRenderingBufferProviderCreateWithCFData is unavailable at run time.
func TryCGRenderingBufferProviderCreateWithCFData(data corefoundation.CFMutableDataRef) (CGRenderingBufferProviderRef, error) {
	if _cGRenderingBufferProviderCreateWithCFData == nil {
		return *new(CGRenderingBufferProviderRef), symbolCallError("CGRenderingBufferProviderCreateWithCFData", "26.0", _cGRenderingBufferProviderCreateWithCFDataErr)
	}
	return _cGRenderingBufferProviderCreateWithCFData(data), nil
}

// CGRenderingBufferProviderCreateWithCFData.
//
// It panics if CGRenderingBufferProviderCreateWithCFData is unavailable at run time;
// use [TryCGRenderingBufferProviderCreateWithCFData] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRenderingBufferProviderCreateWithCFData
func CGRenderingBufferProviderCreateWithCFData(data corefoundation.CFMutableDataRef) CGRenderingBufferProviderRef {
	result, callErr := TryCGRenderingBufferProviderCreateWithCFData(data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRenderingBufferProviderGetSize func(provider CGRenderingBufferProviderRef) uintptr
var _cGRenderingBufferProviderGetSizeErr error

// TryCGRenderingBufferProviderGetSize is like [CGRenderingBufferProviderGetSize] but returns an error
// instead of panicking if CGRenderingBufferProviderGetSize is unavailable at run time.
func TryCGRenderingBufferProviderGetSize(provider CGRenderingBufferProviderRef) (uintptr, error) {
	if _cGRenderingBufferProviderGetSize == nil {
		return 0, symbolCallError("CGRenderingBufferProviderGetSize", "26.0", _cGRenderingBufferProviderGetSizeErr)
	}
	return _cGRenderingBufferProviderGetSize(provider), nil
}

// CGRenderingBufferProviderGetSize.
//
// It panics if CGRenderingBufferProviderGetSize is unavailable at run time;
// use [TryCGRenderingBufferProviderGetSize] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRenderingBufferProviderGetSize
func CGRenderingBufferProviderGetSize(provider CGRenderingBufferProviderRef) uintptr {
	result, callErr := TryCGRenderingBufferProviderGetSize(provider)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRenderingBufferProviderGetTypeIDSymbol uintptr
var _cGRenderingBufferProviderGetTypeIDErr error

// TryCGRenderingBufferProviderGetTypeID is like [CGRenderingBufferProviderGetTypeID] but returns an error
// instead of panicking if CGRenderingBufferProviderGetTypeID is unavailable at run time.
func TryCGRenderingBufferProviderGetTypeID() (uint, error) {
	if _cGRenderingBufferProviderGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGRenderingBufferProviderGetTypeID", "26.0", _cGRenderingBufferProviderGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGRenderingBufferProviderGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGRenderingBufferProviderGetTypeID.
//
// It panics if CGRenderingBufferProviderGetTypeID is unavailable at run time;
// use [TryCGRenderingBufferProviderGetTypeID] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRenderingBufferProviderGetTypeID
func CGRenderingBufferProviderGetTypeID() uint {
	result, callErr := TryCGRenderingBufferProviderGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRenderingBufferUnlockBytePtr func(provider CGRenderingBufferProviderRef)
var _cGRenderingBufferUnlockBytePtrErr error

// TryCGRenderingBufferUnlockBytePtr is like [CGRenderingBufferUnlockBytePtr] but returns an error
// instead of panicking if CGRenderingBufferUnlockBytePtr is unavailable at run time.
func TryCGRenderingBufferUnlockBytePtr(provider CGRenderingBufferProviderRef) error {
	if _cGRenderingBufferUnlockBytePtr == nil {
		return symbolCallError("CGRenderingBufferUnlockBytePtr", "26.0", _cGRenderingBufferUnlockBytePtrErr)
	}
	_cGRenderingBufferUnlockBytePtr(provider)
	return nil
}

// CGRenderingBufferUnlockBytePtr.
//
// It panics if CGRenderingBufferUnlockBytePtr is unavailable at run time;
// use [TryCGRenderingBufferUnlockBytePtr] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRenderingBufferUnlockBytePtr
func CGRenderingBufferUnlockBytePtr(provider CGRenderingBufferProviderRef) {
	if callErr := TryCGRenderingBufferUnlockBytePtr(provider); callErr != nil {
		panic(callErr)
	}
}

var _cGRequestListenEventAccessSymbol uintptr
var _cGRequestListenEventAccessErr error

// TryCGRequestListenEventAccess is like [CGRequestListenEventAccess] but returns an error
// instead of panicking if CGRequestListenEventAccess is unavailable at run time.
func TryCGRequestListenEventAccess() (bool, error) {
	if _cGRequestListenEventAccessSymbol == 0 {
		return false, symbolCallError("CGRequestListenEventAccess", "10.15", _cGRequestListenEventAccessErr)
	}
	_r1 := appleffi.Call0(_cGRequestListenEventAccessSymbol)
	return byte(_r1) != 0, nil
}

// CGRequestListenEventAccess.
//
// It panics if CGRequestListenEventAccess is unavailable at run time;
// use [TryCGRequestListenEventAccess] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRequestListenEventAccess()
func CGRequestListenEventAccess() bool {
	result, callErr := TryCGRequestListenEventAccess()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRequestPostEventAccessSymbol uintptr
var _cGRequestPostEventAccessErr error

// TryCGRequestPostEventAccess is like [CGRequestPostEventAccess] but returns an error
// instead of panicking if CGRequestPostEventAccess is unavailable at run time.
func TryCGRequestPostEventAccess() (bool, error) {
	if _cGRequestPostEventAccessSymbol == 0 {
		return false, symbolCallError("CGRequestPostEventAccess", "10.15", _cGRequestPostEventAccessErr)
	}
	_r1 := appleffi.Call0(_cGRequestPostEventAccessSymbol)
	return byte(_r1) != 0, nil
}

// CGRequestPostEventAccess.
//
// It panics if CGRequestPostEventAccess is unavailable at run time;
// use [TryCGRequestPostEventAccess] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRequestPostEventAccess()
func CGRequestPostEventAccess() bool {
	result, callErr := TryCGRequestPostEventAccess()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRequestScreenCaptureAccessSymbol uintptr
var _cGRequestScreenCaptureAccessErr error

// TryCGRequestScreenCaptureAccess is like [CGRequestScreenCaptureAccess] but returns an error
// instead of panicking if CGRequestScreenCaptureAccess is unavailable at run time.
func TryCGRequestScreenCaptureAccess() (bool, error) {
	if _cGRequestScreenCaptureAccessSymbol == 0 {
		return false, symbolCallError("CGRequestScreenCaptureAccess", "10.15", _cGRequestScreenCaptureAccessErr)
	}
	_r1 := appleffi.Call0(_cGRequestScreenCaptureAccessSymbol)
	return byte(_r1) != 0, nil
}

// CGRequestScreenCaptureAccess.
//
// It panics if CGRequestScreenCaptureAccess is unavailable at run time;
// use [TryCGRequestScreenCaptureAccess] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRequestScreenCaptureAccess()
func CGRequestScreenCaptureAccess() bool {
	result, callErr := TryCGRequestScreenCaptureAccess()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGRestorePermanentDisplayConfigurationSymbol uintptr
var _cGRestorePermanentDisplayConfigurationErr error

// TryCGRestorePermanentDisplayConfiguration is like [CGRestorePermanentDisplayConfiguration] but returns an error
// instead of panicking if CGRestorePermanentDisplayConfiguration is unavailable at run time.
func TryCGRestorePermanentDisplayConfiguration() error {
	if _cGRestorePermanentDisplayConfigurationSymbol == 0 {
		return symbolCallError("CGRestorePermanentDisplayConfiguration", "10.2", _cGRestorePermanentDisplayConfigurationErr)
	}
	appleffi.Call0(_cGRestorePermanentDisplayConfigurationSymbol)
	return nil
}

// CGRestorePermanentDisplayConfiguration restores the permanent display configuration settings for the current user.
//
// It panics if CGRestorePermanentDisplayConfiguration is unavailable at run time;
// use [TryCGRestorePermanentDisplayConfiguration] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGRestorePermanentDisplayConfiguration()
func CGRestorePermanentDisplayConfiguration() {
	if callErr := TryCGRestorePermanentDisplayConfiguration(); callErr != nil {
		panic(callErr)
	}
}

var _cGSessionCopyCurrentDictionarySymbol uintptr
var _cGSessionCopyCurrentDictionaryErr error

// TryCGSessionCopyCurrentDictionary is like [CGSessionCopyCurrentDictionary] but returns an error
// instead of panicking if CGSessionCopyCurrentDictionary is unavailable at run time.
func TryCGSessionCopyCurrentDictionary() (corefoundation.CFDictionaryRef, error) {
	if _cGSessionCopyCurrentDictionarySymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CGSessionCopyCurrentDictionary", "10.3", _cGSessionCopyCurrentDictionaryErr)
	}
	_r1 := appleffi.Call0(_cGSessionCopyCurrentDictionarySymbol)
	return corefoundation.CFDictionaryRef(_r1), nil
}

// CGSessionCopyCurrentDictionary returns information about the caller’s window server session.
//
// It panics if CGSessionCopyCurrentDictionary is unavailable at run time;
// use [TryCGSessionCopyCurrentDictionary] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGSessionCopyCurrentDictionary()
func CGSessionCopyCurrentDictionary() corefoundation.CFDictionaryRef {
	result, callErr := TryCGSessionCopyCurrentDictionary()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGSetDisplayTransferByByteTable func(display CGDirectDisplayID, tableSize uint32, redTable *byte, greenTable *byte, blueTable *byte) CGError
var _cGSetDisplayTransferByByteTableErr error

// TryCGSetDisplayTransferByByteTable is like [CGSetDisplayTransferByByteTable] but returns an error
// instead of panicking if CGSetDisplayTransferByByteTable is unavailable at run time.
func TryCGSetDisplayTransferByByteTable(display CGDirectDisplayID, tableSize uint32, redTable []byte, greenTable []byte, blueTable []byte) (CGError, error) {
	if _cGSetDisplayTransferByByteTable == nil {
		return *new(CGError), symbolCallError("CGSetDisplayTransferByByteTable", "10.0", _cGSetDisplayTransferByByteTableErr)
	}
	return _cGSetDisplayTransferByByteTable(display, tableSize, unsafe.SliceData(redTable), unsafe.SliceData(greenTable), unsafe.SliceData(blueTable)), nil
}

// CGSetDisplayTransferByByteTable sets the byte values in the 8-bit RGB gamma tables for a display.
//
// It panics if CGSetDisplayTransferByByteTable is unavailable at run time;
// use [TryCGSetDisplayTransferByByteTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGSetDisplayTransferByByteTable(_:_:_:_:_:)
func CGSetDisplayTransferByByteTable(display CGDirectDisplayID, tableSize uint32, redTable []byte, greenTable []byte, blueTable []byte) CGError {
	result, callErr := TryCGSetDisplayTransferByByteTable(display, tableSize, redTable, greenTable, blueTable)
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

var _cGSetDisplayTransferByTableSymbol uintptr
var _cGSetDisplayTransferByTableErr error

// TryCGSetDisplayTransferByTable is like [CGSetDisplayTransferByTable] but returns an error
// instead of panicking if CGSetDisplayTransferByTable is unavailable at run time.
func TryCGSetDisplayTransferByTable(display CGDirectDisplayID, tableSize uint32, redTable *CGGammaValue, greenTable *CGGammaValue, blueTable *CGGammaValue) (CGError, error) {
	if _cGSetDisplayTransferByTableSymbol == 0 {
		return *new(CGError), symbolCallError("CGSetDisplayTransferByTable", "10.0", _cGSetDisplayTransferByTableErr)
	}
	_r1 := appleffi.Call5(_cGSetDisplayTransferByTableSymbol, uintptr(display), uintptr(tableSize), uintptr(unsafe.Pointer(redTable)), uintptr(unsafe.Pointer(greenTable)), uintptr(unsafe.Pointer(blueTable)))
	return CGError(_r1), nil
}

// CGSetDisplayTransferByTable sets the color gamma function for a display by specifying the values in the RGB gamma tables.
//
// It panics if CGSetDisplayTransferByTable is unavailable at run time;
// use [TryCGSetDisplayTransferByTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGSetDisplayTransferByTable(_:_:_:_:_:)
func CGSetDisplayTransferByTable(display CGDirectDisplayID, tableSize uint32, redTable *CGGammaValue, greenTable *CGGammaValue, blueTable *CGGammaValue) CGError {
	result, callErr := TryCGSetDisplayTransferByTable(display, tableSize, redTable, greenTable, blueTable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGShadingCreateAxial func(space CGColorSpaceRef, start corefoundation.CGPoint, end corefoundation.CGPoint, function CGFunctionRef, extendStart bool, extendEnd bool) CGShadingRef
var _cGShadingCreateAxialErr error

// TryCGShadingCreateAxial is like [CGShadingCreateAxial] but returns an error
// instead of panicking if CGShadingCreateAxial is unavailable at run time.
func TryCGShadingCreateAxial(space CGColorSpaceRef, start corefoundation.CGPoint, end corefoundation.CGPoint, function CGFunctionRef, extendStart bool, extendEnd bool) (CGShadingRef, error) {
	if _cGShadingCreateAxial == nil {
		return *new(CGShadingRef), symbolCallError("CGShadingCreateAxial", "10.2", _cGShadingCreateAxialErr)
	}
	return _cGShadingCreateAxial(space, start, end, function, extendStart, extendEnd), nil
}

// CGShadingCreateAxial creates a shading object to use for axial shading.
//
// It panics if CGShadingCreateAxial is unavailable at run time;
// use [TryCGShadingCreateAxial] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGShading/init(axialSpace:start:end:function:extendStart:extendEnd:)
func CGShadingCreateAxial(space CGColorSpaceRef, start corefoundation.CGPoint, end corefoundation.CGPoint, function CGFunctionRef, extendStart bool, extendEnd bool) CGShadingRef {
	result, callErr := TryCGShadingCreateAxial(space, start, end, function, extendStart, extendEnd)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGShadingCreateAxialWithContentHeadroom func(headroom float32, space CGColorSpaceRef, start corefoundation.CGPoint, end corefoundation.CGPoint, function CGFunctionRef, extendStart bool, extendEnd bool) CGShadingRef
var _cGShadingCreateAxialWithContentHeadroomErr error

// TryCGShadingCreateAxialWithContentHeadroom is like [CGShadingCreateAxialWithContentHeadroom] but returns an error
// instead of panicking if CGShadingCreateAxialWithContentHeadroom is unavailable at run time.
func TryCGShadingCreateAxialWithContentHeadroom(headroom float32, space CGColorSpaceRef, start corefoundation.CGPoint, end corefoundation.CGPoint, function CGFunctionRef, extendStart bool, extendEnd bool) (CGShadingRef, error) {
	if _cGShadingCreateAxialWithContentHeadroom == nil {
		return *new(CGShadingRef), symbolCallError("CGShadingCreateAxialWithContentHeadroom", "26.0", _cGShadingCreateAxialWithContentHeadroomErr)
	}
	return _cGShadingCreateAxialWithContentHeadroom(headroom, space, start, end, function, extendStart, extendEnd), nil
}

// CGShadingCreateAxialWithContentHeadroom.
//
// It panics if CGShadingCreateAxialWithContentHeadroom is unavailable at run time;
// use [TryCGShadingCreateAxialWithContentHeadroom] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGShading/init(axialHeadroom:space:start:end:function:extendStart:extendEnd:)
func CGShadingCreateAxialWithContentHeadroom(headroom float32, space CGColorSpaceRef, start corefoundation.CGPoint, end corefoundation.CGPoint, function CGFunctionRef, extendStart bool, extendEnd bool) CGShadingRef {
	result, callErr := TryCGShadingCreateAxialWithContentHeadroom(headroom, space, start, end, function, extendStart, extendEnd)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGShadingCreateRadial func(space CGColorSpaceRef, start corefoundation.CGPoint, startRadius float64, end corefoundation.CGPoint, endRadius float64, function CGFunctionRef, extendStart bool, extendEnd bool) CGShadingRef
var _cGShadingCreateRadialErr error

// TryCGShadingCreateRadial is like [CGShadingCreateRadial] but returns an error
// instead of panicking if CGShadingCreateRadial is unavailable at run time.
func TryCGShadingCreateRadial(space CGColorSpaceRef, start corefoundation.CGPoint, startRadius float64, end corefoundation.CGPoint, endRadius float64, function CGFunctionRef, extendStart bool, extendEnd bool) (CGShadingRef, error) {
	if _cGShadingCreateRadial == nil {
		return *new(CGShadingRef), symbolCallError("CGShadingCreateRadial", "10.2", _cGShadingCreateRadialErr)
	}
	return _cGShadingCreateRadial(space, start, startRadius, end, endRadius, function, extendStart, extendEnd), nil
}

// CGShadingCreateRadial creates a shading object to use for radial shading.
//
// It panics if CGShadingCreateRadial is unavailable at run time;
// use [TryCGShadingCreateRadial] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGShading/init(radialSpace:start:startRadius:end:endRadius:function:extendStart:extendEnd:)
func CGShadingCreateRadial(space CGColorSpaceRef, start corefoundation.CGPoint, startRadius float64, end corefoundation.CGPoint, endRadius float64, function CGFunctionRef, extendStart bool, extendEnd bool) CGShadingRef {
	result, callErr := TryCGShadingCreateRadial(space, start, startRadius, end, endRadius, function, extendStart, extendEnd)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGShadingCreateRadialWithContentHeadroom func(headroom float32, space CGColorSpaceRef, start corefoundation.CGPoint, startRadius float64, end corefoundation.CGPoint, endRadius float64, function CGFunctionRef, extendStart bool, extendEnd bool) CGShadingRef
var _cGShadingCreateRadialWithContentHeadroomErr error

// TryCGShadingCreateRadialWithContentHeadroom is like [CGShadingCreateRadialWithContentHeadroom] but returns an error
// instead of panicking if CGShadingCreateRadialWithContentHeadroom is unavailable at run time.
func TryCGShadingCreateRadialWithContentHeadroom(headroom float32, space CGColorSpaceRef, start corefoundation.CGPoint, startRadius float64, end corefoundation.CGPoint, endRadius float64, function CGFunctionRef, extendStart bool, extendEnd bool) (CGShadingRef, error) {
	if _cGShadingCreateRadialWithContentHeadroom == nil {
		return *new(CGShadingRef), symbolCallError("CGShadingCreateRadialWithContentHeadroom", "26.0", _cGShadingCreateRadialWithContentHeadroomErr)
	}
	return _cGShadingCreateRadialWithContentHeadroom(headroom, space, start, startRadius, end, endRadius, function, extendStart, extendEnd), nil
}

// CGShadingCreateRadialWithContentHeadroom.
//
// It panics if CGShadingCreateRadialWithContentHeadroom is unavailable at run time;
// use [TryCGShadingCreateRadialWithContentHeadroom] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGShading/init(radialHeadroom:space:start:startRadius:end:endRadius:function:extendStart:extendEnd:)
func CGShadingCreateRadialWithContentHeadroom(headroom float32, space CGColorSpaceRef, start corefoundation.CGPoint, startRadius float64, end corefoundation.CGPoint, endRadius float64, function CGFunctionRef, extendStart bool, extendEnd bool) CGShadingRef {
	result, callErr := TryCGShadingCreateRadialWithContentHeadroom(headroom, space, start, startRadius, end, endRadius, function, extendStart, extendEnd)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGShadingGetContentHeadroom func(shading CGShadingRef) float32
var _cGShadingGetContentHeadroomErr error

// TryCGShadingGetContentHeadroom is like [CGShadingGetContentHeadroom] but returns an error
// instead of panicking if CGShadingGetContentHeadroom is unavailable at run time.
func TryCGShadingGetContentHeadroom(shading CGShadingRef) (float32, error) {
	if _cGShadingGetContentHeadroom == nil {
		return 0.0, symbolCallError("CGShadingGetContentHeadroom", "26.0", _cGShadingGetContentHeadroomErr)
	}
	return _cGShadingGetContentHeadroom(shading), nil
}

// CGShadingGetContentHeadroom.
//
// It panics if CGShadingGetContentHeadroom is unavailable at run time;
// use [TryCGShadingGetContentHeadroom] to get an error instead.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGShading/contentHeadroom
func CGShadingGetContentHeadroom(shading CGShadingRef) float32 {
	result, callErr := TryCGShadingGetContentHeadroom(shading)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGShadingGetTypeIDSymbol uintptr
var _cGShadingGetTypeIDErr error

// TryCGShadingGetTypeID is like [CGShadingGetTypeID] but returns an error
// instead of panicking if CGShadingGetTypeID is unavailable at run time.
func TryCGShadingGetTypeID() (uint, error) {
	if _cGShadingGetTypeIDSymbol == 0 {
		return 0, symbolCallError("CGShadingGetTypeID", "10.2", _cGShadingGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_cGShadingGetTypeIDSymbol)
	return uint(_r1), nil
}

// CGShadingGetTypeID returns the Core Foundation type identifier for Core Graphics shading objects.
//
// It panics if CGShadingGetTypeID is unavailable at run time;
// use [TryCGShadingGetTypeID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGShading/typeID
func CGShadingGetTypeID() uint {
	result, callErr := TryCGShadingGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGShadingRelease func(shading CGShadingRef)
var _cGShadingReleaseErr error

// TryCGShadingRelease is like [CGShadingRelease] but returns an error
// instead of panicking if CGShadingRelease is unavailable at run time.
func TryCGShadingRelease(shading CGShadingRef) error {
	if _cGShadingRelease == nil {
		return symbolCallError("CGShadingRelease", "10.2", _cGShadingReleaseErr)
	}
	_cGShadingRelease(shading)
	return nil
}

// CGShadingRelease decrements the retain count of a shading object.
//
// It panics if CGShadingRelease is unavailable at run time;
// use [TryCGShadingRelease] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGShadingRelease
func CGShadingRelease(shading CGShadingRef) {
	if callErr := TryCGShadingRelease(shading); callErr != nil {
		panic(callErr)
	}
}

var _cGShadingRetain func(shading CGShadingRef) CGShadingRef
var _cGShadingRetainErr error

// TryCGShadingRetain is like [CGShadingRetain] but returns an error
// instead of panicking if CGShadingRetain is unavailable at run time.
func TryCGShadingRetain(shading CGShadingRef) (CGShadingRef, error) {
	if _cGShadingRetain == nil {
		return *new(CGShadingRef), symbolCallError("CGShadingRetain", "10.2", _cGShadingRetainErr)
	}
	return _cGShadingRetain(shading), nil
}

// CGShadingRetain increments the retain count of a shading object.
//
// It panics if CGShadingRetain is unavailable at run time;
// use [TryCGShadingRetain] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGShadingRetain
func CGShadingRetain(shading CGShadingRef) CGShadingRef {
	result, callErr := TryCGShadingRetain(shading)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGShieldingWindowIDSymbol uintptr
var _cGShieldingWindowIDErr error

// TryCGShieldingWindowID is like [CGShieldingWindowID] but returns an error
// instead of panicking if CGShieldingWindowID is unavailable at run time.
func TryCGShieldingWindowID(display CGDirectDisplayID) (CGWindowID, error) {
	if _cGShieldingWindowIDSymbol == 0 {
		return *new(CGWindowID), symbolCallError("CGShieldingWindowID", "10.0", _cGShieldingWindowIDErr)
	}
	_r1 := appleffi.Call1(_cGShieldingWindowIDSymbol, uintptr(display))
	return CGWindowID(_r1), nil
}

// CGShieldingWindowID returns the window ID of the shield window for a captured display.
//
// It panics if CGShieldingWindowID is unavailable at run time;
// use [TryCGShieldingWindowID] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGShieldingWindowID(_:)
func CGShieldingWindowID(display CGDirectDisplayID) CGWindowID {
	result, callErr := TryCGShieldingWindowID(display)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGShieldingWindowLevelSymbol uintptr
var _cGShieldingWindowLevelErr error

// TryCGShieldingWindowLevel is like [CGShieldingWindowLevel] but returns an error
// instead of panicking if CGShieldingWindowLevel is unavailable at run time.
func TryCGShieldingWindowLevel() (CGWindowLevel, error) {
	if _cGShieldingWindowLevelSymbol == 0 {
		return *new(CGWindowLevel), symbolCallError("CGShieldingWindowLevel", "10.0", _cGShieldingWindowLevelErr)
	}
	_r1 := appleffi.Call0(_cGShieldingWindowLevelSymbol)
	return CGWindowLevel(_r1), nil
}

// CGShieldingWindowLevel returns the window level of the shield window for a captured display.
//
// It panics if CGShieldingWindowLevel is unavailable at run time;
// use [TryCGShieldingWindowLevel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGShieldingWindowLevel()
func CGShieldingWindowLevel() CGWindowLevel {
	result, callErr := TryCGShieldingWindowLevel()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGSizeApplyAffineTransform func(size corefoundation.CGSize, t corefoundation.CGAffineTransform) corefoundation.CGSize
var _cGSizeApplyAffineTransformErr error

// TryCGSizeApplyAffineTransform is like [CGSizeApplyAffineTransform] but returns an error
// instead of panicking if CGSizeApplyAffineTransform is unavailable at run time.
func TryCGSizeApplyAffineTransform(size corefoundation.CGSize, t corefoundation.CGAffineTransform) (corefoundation.CGSize, error) {
	if _cGSizeApplyAffineTransform == nil {
		return corefoundation.CGSize{}, symbolCallError("CGSizeApplyAffineTransform", "10.0", _cGSizeApplyAffineTransformErr)
	}
	return _cGSizeApplyAffineTransform(size, t), nil
}

// CGSizeApplyAffineTransform returns the height and width resulting from a transformation of an existing height and width.
//
// It panics if CGSizeApplyAffineTransform is unavailable at run time;
// use [TryCGSizeApplyAffineTransform] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGSizeApplyAffineTransform(_:_:)
func CGSizeApplyAffineTransform(size corefoundation.CGSize, t corefoundation.CGAffineTransform) corefoundation.CGSize {
	result, callErr := TryCGSizeApplyAffineTransform(size, t)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGSizeCreateDictionaryRepresentation func(size corefoundation.CGSize) corefoundation.CFDictionaryRef
var _cGSizeCreateDictionaryRepresentationErr error

// TryCGSizeCreateDictionaryRepresentation is like [CGSizeCreateDictionaryRepresentation] but returns an error
// instead of panicking if CGSizeCreateDictionaryRepresentation is unavailable at run time.
func TryCGSizeCreateDictionaryRepresentation(size corefoundation.CGSize) (corefoundation.CFDictionaryRef, error) {
	if _cGSizeCreateDictionaryRepresentation == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("CGSizeCreateDictionaryRepresentation", "10.5", _cGSizeCreateDictionaryRepresentationErr)
	}
	return _cGSizeCreateDictionaryRepresentation(size), nil
}

// CGSizeCreateDictionaryRepresentation returns a dictionary representation of the specified size.
//
// It panics if CGSizeCreateDictionaryRepresentation is unavailable at run time;
// use [TryCGSizeCreateDictionaryRepresentation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGSizeCreateDictionaryRepresentation(_:)
func CGSizeCreateDictionaryRepresentation(size corefoundation.CGSize) corefoundation.CFDictionaryRef {
	result, callErr := TryCGSizeCreateDictionaryRepresentation(size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGSizeEqualToSize func(size1 corefoundation.CGSize, size2 corefoundation.CGSize) bool
var _cGSizeEqualToSizeErr error

// TryCGSizeEqualToSize is like [CGSizeEqualToSize] but returns an error
// instead of panicking if CGSizeEqualToSize is unavailable at run time.
func TryCGSizeEqualToSize(size1 corefoundation.CGSize, size2 corefoundation.CGSize) (bool, error) {
	if _cGSizeEqualToSize == nil {
		return false, symbolCallError("CGSizeEqualToSize", "10.0", _cGSizeEqualToSizeErr)
	}
	return _cGSizeEqualToSize(size1, size2), nil
}

// CGSizeEqualToSize returns whether two sizes are equal.
//
// It panics if CGSizeEqualToSize is unavailable at run time;
// use [TryCGSizeEqualToSize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: The [CGSize](<https://developer.apple.com/documentation/CoreFoundation/CGSize>) type adopts the [Equatable] protocol; use the `==` operator instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGSizeEqualToSize(_:_:)
func CGSizeEqualToSize(size1 corefoundation.CGSize, size2 corefoundation.CGSize) bool {
	result, callErr := TryCGSizeEqualToSize(size1, size2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGSizeMakeWithDictionaryRepresentationSymbol uintptr
var _cGSizeMakeWithDictionaryRepresentationErr error

// TryCGSizeMakeWithDictionaryRepresentation is like [CGSizeMakeWithDictionaryRepresentation] but returns an error
// instead of panicking if CGSizeMakeWithDictionaryRepresentation is unavailable at run time.
func TryCGSizeMakeWithDictionaryRepresentation(dict corefoundation.CFDictionaryRef, size *corefoundation.CGSize) (bool, error) {
	if _cGSizeMakeWithDictionaryRepresentationSymbol == 0 {
		return false, symbolCallError("CGSizeMakeWithDictionaryRepresentation", "10.5", _cGSizeMakeWithDictionaryRepresentationErr)
	}
	_r1 := appleffi.Call2(_cGSizeMakeWithDictionaryRepresentationSymbol, uintptr(dict), uintptr(unsafe.Pointer(size)))
	return byte(_r1) != 0, nil
}

// CGSizeMakeWithDictionaryRepresentation fills in a size using the contents of the specified dictionary.
//
// It panics if CGSizeMakeWithDictionaryRepresentation is unavailable at run time;
// use [TryCGSizeMakeWithDictionaryRepresentation] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGSizeMakeWithDictionaryRepresentation(_:_:)
func CGSizeMakeWithDictionaryRepresentation(dict corefoundation.CFDictionaryRef, size *corefoundation.CGSize) bool {
	result, callErr := TryCGSizeMakeWithDictionaryRepresentation(dict, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGWarpMouseCursorPosition func(newCursorPosition corefoundation.CGPoint) CGError
var _cGWarpMouseCursorPositionErr error

// TryCGWarpMouseCursorPosition is like [CGWarpMouseCursorPosition] but returns an error
// instead of panicking if CGWarpMouseCursorPosition is unavailable at run time.
func TryCGWarpMouseCursorPosition(newCursorPosition corefoundation.CGPoint) (CGError, error) {
	if _cGWarpMouseCursorPosition == nil {
		return *new(CGError), symbolCallError("CGWarpMouseCursorPosition", "10.0", _cGWarpMouseCursorPositionErr)
	}
	return _cGWarpMouseCursorPosition(newCursorPosition), nil
}

// CGWarpMouseCursorPosition moves the mouse cursor without generating events.
//
// It panics if CGWarpMouseCursorPosition is unavailable at run time;
// use [TryCGWarpMouseCursorPosition] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGWarpMouseCursorPosition(_:)
func CGWarpMouseCursorPosition(newCursorPosition corefoundation.CGPoint) CGError {
	result, callErr := TryCGWarpMouseCursorPosition(newCursorPosition)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGWindowLevelForKeySymbol uintptr
var _cGWindowLevelForKeyErr error

// TryCGWindowLevelForKey is like [CGWindowLevelForKey] but returns an error
// instead of panicking if CGWindowLevelForKey is unavailable at run time.
func TryCGWindowLevelForKey(key CGWindowLevelKey) (CGWindowLevel, error) {
	if _cGWindowLevelForKeySymbol == 0 {
		return *new(CGWindowLevel), symbolCallError("CGWindowLevelForKey", "10.0", _cGWindowLevelForKeyErr)
	}
	_r1 := appleffi.Call1(_cGWindowLevelForKeySymbol, uintptr(key))
	return CGWindowLevel(_r1), nil
}

// CGWindowLevelForKey returns the window level that corresponds to one of the standard window types.
//
// It panics if CGWindowLevelForKey is unavailable at run time;
// use [TryCGWindowLevelForKey] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGWindowLevelForKey(_:)
func CGWindowLevelForKey(key CGWindowLevelKey) CGWindowLevel {
	result, callErr := TryCGWindowLevelForKey(key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGWindowListCopyWindowInfoSymbol uintptr
var _cGWindowListCopyWindowInfoErr error

// TryCGWindowListCopyWindowInfo is like [CGWindowListCopyWindowInfo] but returns an error
// instead of panicking if CGWindowListCopyWindowInfo is unavailable at run time.
func TryCGWindowListCopyWindowInfo(option CGWindowListOption, relativeToWindow CGWindowID) (corefoundation.CFArrayRef, error) {
	if _cGWindowListCopyWindowInfoSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("CGWindowListCopyWindowInfo", "10.5", _cGWindowListCopyWindowInfoErr)
	}
	_r1 := appleffi.Call2(_cGWindowListCopyWindowInfoSymbol, uintptr(option), uintptr(relativeToWindow))
	return corefoundation.CFArrayRef(_r1), nil
}

// CGWindowListCopyWindowInfo generates and returns information about the selected windows in the current user session.
//
// It panics if CGWindowListCopyWindowInfo is unavailable at run time;
// use [TryCGWindowListCopyWindowInfo] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGWindowListCopyWindowInfo(_:_:)
func CGWindowListCopyWindowInfo(option CGWindowListOption, relativeToWindow CGWindowID) corefoundation.CFArrayRef {
	result, callErr := TryCGWindowListCopyWindowInfo(option, relativeToWindow)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGWindowListCreateSymbol uintptr
var _cGWindowListCreateErr error

// TryCGWindowListCreate is like [CGWindowListCreate] but returns an error
// instead of panicking if CGWindowListCreate is unavailable at run time.
func TryCGWindowListCreate(option CGWindowListOption, relativeToWindow CGWindowID) (corefoundation.CFArrayRef, error) {
	if _cGWindowListCreateSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("CGWindowListCreate", "10.5", _cGWindowListCreateErr)
	}
	_r1 := appleffi.Call2(_cGWindowListCreateSymbol, uintptr(option), uintptr(relativeToWindow))
	return corefoundation.CFArrayRef(_r1), nil
}

// CGWindowListCreate returns the list of window IDs associated with the specified windows in the current user session.
//
// It panics if CGWindowListCreate is unavailable at run time;
// use [TryCGWindowListCreate] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGWindowListCreate
func CGWindowListCreate(option CGWindowListOption, relativeToWindow CGWindowID) corefoundation.CFArrayRef {
	result, callErr := TryCGWindowListCreate(option, relativeToWindow)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGWindowListCreateDescriptionFromArraySymbol uintptr
var _cGWindowListCreateDescriptionFromArrayErr error

// TryCGWindowListCreateDescriptionFromArray is like [CGWindowListCreateDescriptionFromArray] but returns an error
// instead of panicking if CGWindowListCreateDescriptionFromArray is unavailable at run time.
func TryCGWindowListCreateDescriptionFromArray(windowArray corefoundation.CFArrayRef) (corefoundation.CFArrayRef, error) {
	if _cGWindowListCreateDescriptionFromArraySymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("CGWindowListCreateDescriptionFromArray", "10.5", _cGWindowListCreateDescriptionFromArrayErr)
	}
	_r1 := appleffi.Call1(_cGWindowListCreateDescriptionFromArraySymbol, uintptr(windowArray))
	return corefoundation.CFArrayRef(_r1), nil
}

// CGWindowListCreateDescriptionFromArray generates and returns information about windows with the specified window IDs.
//
// It panics if CGWindowListCreateDescriptionFromArray is unavailable at run time;
// use [TryCGWindowListCreateDescriptionFromArray] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGWindowListCreateDescriptionFromArray(_:)
func CGWindowListCreateDescriptionFromArray(windowArray corefoundation.CFArrayRef) corefoundation.CFArrayRef {
	result, callErr := TryCGWindowListCreateDescriptionFromArray(windowArray)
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
		return *new(CGImageRef), symbolCallError("CGWindowListCreateImage", "", _cGWindowListCreateImageErr)
	}
	return _cGWindowListCreateImage(screenBounds, listOption, windowID, imageOption), nil
}

// CGWindowListCreateImage returns a composite image based on a dynamically generated list of windows.
//
// It panics if CGWindowListCreateImage is unavailable at run time;
// use [TryCGWindowListCreateImage] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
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
		return *new(CGImageRef), symbolCallError("CGWindowListCreateImageFromArray", "", _cGWindowListCreateImageFromArrayErr)
	}
	return _cGWindowListCreateImageFromArray(screenBounds, windowArray, imageOption), nil
}

// CGWindowListCreateImageFromArray returns a composite image of the specified windows.
//
// It panics if CGWindowListCreateImageFromArray is unavailable at run time;
// use [TryCGWindowListCreateImageFromArray] to get an error instead.
//
// Deprecated: Please use ScreenCaptureKit instead.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGImage/init(windowListFromArrayScreenBounds:windowArray:imageOption:)
func CGWindowListCreateImageFromArray(screenBounds corefoundation.CGRect, windowArray corefoundation.CFArrayRef, imageOption CGWindowImageOption) CGImageRef {
	result, callErr := TryCGWindowListCreateImageFromArray(screenBounds, windowArray, imageOption)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cGWindowServerCreateServerPortSymbol uintptr
var _cGWindowServerCreateServerPortErr error

// TryCGWindowServerCreateServerPort is like [CGWindowServerCreateServerPort] but returns an error
// instead of panicking if CGWindowServerCreateServerPort is unavailable at run time.
func TryCGWindowServerCreateServerPort() (corefoundation.CFMachPort, error) {
	if _cGWindowServerCreateServerPortSymbol == 0 {
		return *new(corefoundation.CFMachPort), symbolCallError("CGWindowServerCreateServerPort", "10.8", _cGWindowServerCreateServerPortErr)
	}
	_r1 := appleffi.Call0(_cGWindowServerCreateServerPortSymbol)
	return corefoundation.CFMachPort(_r1), nil
}

// CGWindowServerCreateServerPort.
//
// It panics if CGWindowServerCreateServerPort is unavailable at run time;
// use [TryCGWindowServerCreateServerPort] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/CoreGraphics/CGWindowServerCreateServerPort()
func CGWindowServerCreateServerPort() corefoundation.CFMachPort {
	result, callErr := TryCGWindowServerCreateServerPort()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_cGAcquireDisplayFadeReservationSymbol, &_cGAcquireDisplayFadeReservationErr, frameworkHandle, "CGAcquireDisplayFadeReservation", "10.2")
	registerFunc(&_cGAffineTransformConcat, &_cGAffineTransformConcatErr, frameworkHandle, "CGAffineTransformConcat", "10.0")
	registerFunc(&_cGAffineTransformDecompose, &_cGAffineTransformDecomposeErr, frameworkHandle, "CGAffineTransformDecompose", "13.0")
	registerFunc(&_cGAffineTransformEqualToTransform, &_cGAffineTransformEqualToTransformErr, frameworkHandle, "CGAffineTransformEqualToTransform", "10.4")
	registerFunc(&_cGAffineTransformInvert, &_cGAffineTransformInvertErr, frameworkHandle, "CGAffineTransformInvert", "10.0")
	registerFunc(&_cGAffineTransformIsIdentity, &_cGAffineTransformIsIdentityErr, frameworkHandle, "CGAffineTransformIsIdentity", "10.4")
	registerFunc(&_cGAffineTransformMake, &_cGAffineTransformMakeErr, frameworkHandle, "CGAffineTransformMake", "10.0")
	registerFunc(&_cGAffineTransformMakeRotation, &_cGAffineTransformMakeRotationErr, frameworkHandle, "CGAffineTransformMakeRotation", "10.0")
	registerFunc(&_cGAffineTransformMakeScale, &_cGAffineTransformMakeScaleErr, frameworkHandle, "CGAffineTransformMakeScale", "10.0")
	registerFunc(&_cGAffineTransformMakeTranslation, &_cGAffineTransformMakeTranslationErr, frameworkHandle, "CGAffineTransformMakeTranslation", "10.0")
	registerFunc(&_cGAffineTransformMakeWithComponents, &_cGAffineTransformMakeWithComponentsErr, frameworkHandle, "CGAffineTransformMakeWithComponents", "13.0")
	registerFunc(&_cGAffineTransformRotate, &_cGAffineTransformRotateErr, frameworkHandle, "CGAffineTransformRotate", "10.0")
	registerFunc(&_cGAffineTransformScale, &_cGAffineTransformScaleErr, frameworkHandle, "CGAffineTransformScale", "10.0")
	registerFunc(&_cGAffineTransformTranslate, &_cGAffineTransformTranslateErr, frameworkHandle, "CGAffineTransformTranslate", "10.0")
	registerSymbol(&_cGAssociateMouseAndMouseCursorPositionSymbol, &_cGAssociateMouseAndMouseCursorPositionErr, frameworkHandle, "CGAssociateMouseAndMouseCursorPosition", "10.0")
	registerSymbol(&_cGBeginDisplayConfigurationSymbol, &_cGBeginDisplayConfigurationErr, frameworkHandle, "CGBeginDisplayConfiguration", "10.0")
	registerFunc(&_cGBitmapContextCreate, &_cGBitmapContextCreateErr, frameworkHandle, "CGBitmapContextCreate", "10.0")
	registerFunc(&_cGBitmapContextCreateAdaptive, &_cGBitmapContextCreateAdaptiveErr, frameworkHandle, "CGBitmapContextCreateAdaptive", "26.0")
	registerFunc(&_cGBitmapContextCreateImage, &_cGBitmapContextCreateImageErr, frameworkHandle, "CGBitmapContextCreateImage", "10.4")
	registerFunc(&_cGBitmapContextCreateWithData, &_cGBitmapContextCreateWithDataErr, frameworkHandle, "CGBitmapContextCreateWithData", "10.6")
	registerFunc(&_cGBitmapContextGetAlphaInfo, &_cGBitmapContextGetAlphaInfoErr, frameworkHandle, "CGBitmapContextGetAlphaInfo", "10.2")
	registerFunc(&_cGBitmapContextGetBitmapInfo, &_cGBitmapContextGetBitmapInfoErr, frameworkHandle, "CGBitmapContextGetBitmapInfo", "10.4")
	registerFunc(&_cGBitmapContextGetBitsPerComponent, &_cGBitmapContextGetBitsPerComponentErr, frameworkHandle, "CGBitmapContextGetBitsPerComponent", "10.2")
	registerFunc(&_cGBitmapContextGetBitsPerPixel, &_cGBitmapContextGetBitsPerPixelErr, frameworkHandle, "CGBitmapContextGetBitsPerPixel", "10.2")
	registerFunc(&_cGBitmapContextGetBytesPerRow, &_cGBitmapContextGetBytesPerRowErr, frameworkHandle, "CGBitmapContextGetBytesPerRow", "10.2")
	registerFunc(&_cGBitmapContextGetColorSpace, &_cGBitmapContextGetColorSpaceErr, frameworkHandle, "CGBitmapContextGetColorSpace", "10.2")
	registerFunc(&_cGBitmapContextGetData, &_cGBitmapContextGetDataErr, frameworkHandle, "CGBitmapContextGetData", "10.2")
	registerFunc(&_cGBitmapContextGetHeight, &_cGBitmapContextGetHeightErr, frameworkHandle, "CGBitmapContextGetHeight", "10.2")
	registerFunc(&_cGBitmapContextGetWidth, &_cGBitmapContextGetWidthErr, frameworkHandle, "CGBitmapContextGetWidth", "10.2")
	registerFunc(&_cGCancelDisplayConfiguration, &_cGCancelDisplayConfigurationErr, frameworkHandle, "CGCancelDisplayConfiguration", "10.0")
	registerSymbol(&_cGCaptureAllDisplaysSymbol, &_cGCaptureAllDisplaysErr, frameworkHandle, "CGCaptureAllDisplays", "10.0")
	registerSymbol(&_cGCaptureAllDisplaysWithOptionsSymbol, &_cGCaptureAllDisplaysWithOptionsErr, frameworkHandle, "CGCaptureAllDisplaysWithOptions", "10.3")
	registerFunc(&_cGColorConversionInfoConvertData, &_cGColorConversionInfoConvertDataErr, frameworkHandle, "CGColorConversionInfoConvertData", "15.0")
	registerFunc(&_cGColorConversionInfoCreate, &_cGColorConversionInfoCreateErr, frameworkHandle, "CGColorConversionInfoCreate", "10.12")
	registerFunc(&_cGColorConversionInfoCreateForToneMapping, &_cGColorConversionInfoCreateForToneMappingErr, frameworkHandle, "CGColorConversionInfoCreateForToneMapping", "15.0")
	registerFunc(&_cGColorConversionInfoCreateFromList, &_cGColorConversionInfoCreateFromListErr, frameworkHandle, "CGColorConversionInfoCreateFromList", "10.12")
	registerFunc(&_cGColorConversionInfoCreateFromListWithArguments, &_cGColorConversionInfoCreateFromListWithArgumentsErr, frameworkHandle, "CGColorConversionInfoCreateFromListWithArguments", "10.13")
	registerFunc(&_cGColorConversionInfoCreateWithOptions, &_cGColorConversionInfoCreateWithOptionsErr, frameworkHandle, "CGColorConversionInfoCreateWithOptions", "10.14.6")
	registerSymbol(&_cGColorConversionInfoGetTypeIDSymbol, &_cGColorConversionInfoGetTypeIDErr, frameworkHandle, "CGColorConversionInfoGetTypeID", "")
	registerFunc(&_cGColorCreate, &_cGColorCreateErr, frameworkHandle, "CGColorCreate", "10.3")
	registerFunc(&_cGColorCreateCopy, &_cGColorCreateCopyErr, frameworkHandle, "CGColorCreateCopy", "10.3")
	registerFunc(&_cGColorCreateCopyByMatchingToColorSpace, &_cGColorCreateCopyByMatchingToColorSpaceErr, frameworkHandle, "CGColorCreateCopyByMatchingToColorSpace", "10.11")
	registerFunc(&_cGColorCreateCopyWithAlpha, &_cGColorCreateCopyWithAlphaErr, frameworkHandle, "CGColorCreateCopyWithAlpha", "10.3")
	registerFunc(&_cGColorCreateGenericCMYK, &_cGColorCreateGenericCMYKErr, frameworkHandle, "CGColorCreateGenericCMYK", "10.5")
	registerFunc(&_cGColorCreateGenericGray, &_cGColorCreateGenericGrayErr, frameworkHandle, "CGColorCreateGenericGray", "10.5")
	registerFunc(&_cGColorCreateGenericGrayGamma2_2, &_cGColorCreateGenericGrayGamma2_2Err, frameworkHandle, "CGColorCreateGenericGrayGamma2_2", "10.15")
	registerFunc(&_cGColorCreateGenericRGB, &_cGColorCreateGenericRGBErr, frameworkHandle, "CGColorCreateGenericRGB", "10.5")
	registerFunc(&_cGColorCreateSRGB, &_cGColorCreateSRGBErr, frameworkHandle, "CGColorCreateSRGB", "10.15")
	registerFunc(&_cGColorCreateWithContentHeadroom, &_cGColorCreateWithContentHeadroomErr, frameworkHandle, "CGColorCreateWithContentHeadroom", "26.0")
	registerFunc(&_cGColorCreateWithPattern, &_cGColorCreateWithPatternErr, frameworkHandle, "CGColorCreateWithPattern", "10.3")
	registerFunc(&_cGColorEqualToColor, &_cGColorEqualToColorErr, frameworkHandle, "CGColorEqualToColor", "10.3")
	registerFunc(&_cGColorGetAlpha, &_cGColorGetAlphaErr, frameworkHandle, "CGColorGetAlpha", "10.3")
	registerFunc(&_cGColorGetColorSpace, &_cGColorGetColorSpaceErr, frameworkHandle, "CGColorGetColorSpace", "10.3")
	registerFunc(&_cGColorGetComponents, &_cGColorGetComponentsErr, frameworkHandle, "CGColorGetComponents", "10.3")
	registerFunc(&_cGColorGetConstantColor, &_cGColorGetConstantColorErr, frameworkHandle, "CGColorGetConstantColor", "10.5")
	registerFunc(&_cGColorGetContentHeadroom, &_cGColorGetContentHeadroomErr, frameworkHandle, "CGColorGetContentHeadroom", "26.0")
	registerFunc(&_cGColorGetNumberOfComponents, &_cGColorGetNumberOfComponentsErr, frameworkHandle, "CGColorGetNumberOfComponents", "10.3")
	registerFunc(&_cGColorGetPattern, &_cGColorGetPatternErr, frameworkHandle, "CGColorGetPattern", "10.3")
	registerSymbol(&_cGColorGetTypeIDSymbol, &_cGColorGetTypeIDErr, frameworkHandle, "CGColorGetTypeID", "10.3")
	registerFunc(&_cGColorRelease, &_cGColorReleaseErr, frameworkHandle, "CGColorRelease", "10.3")
	registerFunc(&_cGColorRetain, &_cGColorRetainErr, frameworkHandle, "CGColorRetain", "10.3")
	registerFunc(&_cGColorSpaceCopyBaseColorSpace, &_cGColorSpaceCopyBaseColorSpaceErr, frameworkHandle, "CGColorSpaceCopyBaseColorSpace", "15.0")
	registerFunc(&_cGColorSpaceCopyICCData, &_cGColorSpaceCopyICCDataErr, frameworkHandle, "CGColorSpaceCopyICCData", "10.12")
	registerFunc(&_cGColorSpaceCopyICCProfile, &_cGColorSpaceCopyICCProfileErr, frameworkHandle, "CGColorSpaceCopyICCProfile", "10.5")
	registerFunc(&_cGColorSpaceCopyName, &_cGColorSpaceCopyNameErr, frameworkHandle, "CGColorSpaceCopyName", "10.6")
	registerFunc(&_cGColorSpaceCopyPropertyList, &_cGColorSpaceCopyPropertyListErr, frameworkHandle, "CGColorSpaceCopyPropertyList", "10.12")
	registerFunc(&_cGColorSpaceCreateCalibratedGray, &_cGColorSpaceCreateCalibratedGrayErr, frameworkHandle, "CGColorSpaceCreateCalibratedGray", "10.0")
	registerFunc(&_cGColorSpaceCreateCalibratedRGB, &_cGColorSpaceCreateCalibratedRGBErr, frameworkHandle, "CGColorSpaceCreateCalibratedRGB", "10.0")
	registerFunc(&_cGColorSpaceCreateCopyWithStandardRange, &_cGColorSpaceCreateCopyWithStandardRangeErr, frameworkHandle, "CGColorSpaceCreateCopyWithStandardRange", "13.0")
	registerFunc(&_cGColorSpaceCreateDeviceCMYK, &_cGColorSpaceCreateDeviceCMYKErr, frameworkHandle, "CGColorSpaceCreateDeviceCMYK", "10.0")
	registerFunc(&_cGColorSpaceCreateDeviceGray, &_cGColorSpaceCreateDeviceGrayErr, frameworkHandle, "CGColorSpaceCreateDeviceGray", "10.0")
	registerFunc(&_cGColorSpaceCreateDeviceRGB, &_cGColorSpaceCreateDeviceRGBErr, frameworkHandle, "CGColorSpaceCreateDeviceRGB", "10.0")
	registerFunc(&_cGColorSpaceCreateExtended, &_cGColorSpaceCreateExtendedErr, frameworkHandle, "CGColorSpaceCreateExtended", "11.0")
	registerFunc(&_cGColorSpaceCreateExtendedLinearized, &_cGColorSpaceCreateExtendedLinearizedErr, frameworkHandle, "CGColorSpaceCreateExtendedLinearized", "11.0")
	registerFunc(&_cGColorSpaceCreateICCBased, &_cGColorSpaceCreateICCBasedErr, frameworkHandle, "CGColorSpaceCreateICCBased", "10.0")
	registerFunc(&_cGColorSpaceCreateIndexed, &_cGColorSpaceCreateIndexedErr, frameworkHandle, "CGColorSpaceCreateIndexed", "10.0")
	registerFunc(&_cGColorSpaceCreateLab, &_cGColorSpaceCreateLabErr, frameworkHandle, "CGColorSpaceCreateLab", "10.0")
	registerFunc(&_cGColorSpaceCreateLinearized, &_cGColorSpaceCreateLinearizedErr, frameworkHandle, "CGColorSpaceCreateLinearized", "11.0")
	registerFunc(&_cGColorSpaceCreatePattern, &_cGColorSpaceCreatePatternErr, frameworkHandle, "CGColorSpaceCreatePattern", "10.0")
	registerFunc(&_cGColorSpaceCreateWithColorSyncProfile, &_cGColorSpaceCreateWithColorSyncProfileErr, frameworkHandle, "CGColorSpaceCreateWithColorSyncProfile", "12.0")
	registerFunc(&_cGColorSpaceCreateWithICCData, &_cGColorSpaceCreateWithICCDataErr, frameworkHandle, "CGColorSpaceCreateWithICCData", "10.12")
	registerFunc(&_cGColorSpaceCreateWithICCProfile, &_cGColorSpaceCreateWithICCProfileErr, frameworkHandle, "CGColorSpaceCreateWithICCProfile", "10.5")
	registerFunc(&_cGColorSpaceCreateWithName, &_cGColorSpaceCreateWithNameErr, frameworkHandle, "CGColorSpaceCreateWithName", "10.2")
	registerFunc(&_cGColorSpaceCreateWithPlatformColorSpace, &_cGColorSpaceCreateWithPlatformColorSpaceErr, frameworkHandle, "CGColorSpaceCreateWithPlatformColorSpace", "10.0")
	registerFunc(&_cGColorSpaceCreateWithPropertyList, &_cGColorSpaceCreateWithPropertyListErr, frameworkHandle, "CGColorSpaceCreateWithPropertyList", "10.12")
	registerFunc(&_cGColorSpaceGetBaseColorSpace, &_cGColorSpaceGetBaseColorSpaceErr, frameworkHandle, "CGColorSpaceGetBaseColorSpace", "10.5")
	registerFunc(&_cGColorSpaceGetColorTable, &_cGColorSpaceGetColorTableErr, frameworkHandle, "CGColorSpaceGetColorTable", "10.5")
	registerFunc(&_cGColorSpaceGetColorTableCount, &_cGColorSpaceGetColorTableCountErr, frameworkHandle, "CGColorSpaceGetColorTableCount", "10.5")
	registerFunc(&_cGColorSpaceGetModel, &_cGColorSpaceGetModelErr, frameworkHandle, "CGColorSpaceGetModel", "10.5")
	registerFunc(&_cGColorSpaceGetName, &_cGColorSpaceGetNameErr, frameworkHandle, "CGColorSpaceGetName", "10.13")
	registerFunc(&_cGColorSpaceGetNumberOfComponents, &_cGColorSpaceGetNumberOfComponentsErr, frameworkHandle, "CGColorSpaceGetNumberOfComponents", "10.0")
	registerSymbol(&_cGColorSpaceGetTypeIDSymbol, &_cGColorSpaceGetTypeIDErr, frameworkHandle, "CGColorSpaceGetTypeID", "10.2")
	registerFunc(&_cGColorSpaceIsHDR, &_cGColorSpaceIsHDRErr, frameworkHandle, "CGColorSpaceIsHDR", "10.15")
	registerFunc(&_cGColorSpaceIsHLGBased, &_cGColorSpaceIsHLGBasedErr, frameworkHandle, "CGColorSpaceIsHLGBased", "12.0")
	registerFunc(&_cGColorSpaceIsPQBased, &_cGColorSpaceIsPQBasedErr, frameworkHandle, "CGColorSpaceIsPQBased", "12.0")
	registerFunc(&_cGColorSpaceIsWideGamutRGB, &_cGColorSpaceIsWideGamutRGBErr, frameworkHandle, "CGColorSpaceIsWideGamutRGB", "10.12")
	registerFunc(&_cGColorSpaceRelease, &_cGColorSpaceReleaseErr, frameworkHandle, "CGColorSpaceRelease", "10.0")
	registerFunc(&_cGColorSpaceRetain, &_cGColorSpaceRetainErr, frameworkHandle, "CGColorSpaceRetain", "10.0")
	registerFunc(&_cGColorSpaceSupportsOutput, &_cGColorSpaceSupportsOutputErr, frameworkHandle, "CGColorSpaceSupportsOutput", "10.12")
	registerFunc(&_cGColorSpaceUsesExtendedRange, &_cGColorSpaceUsesExtendedRangeErr, frameworkHandle, "CGColorSpaceUsesExtendedRange", "10.12")
	registerFunc(&_cGColorSpaceUsesITUR_2100TF, &_cGColorSpaceUsesITUR_2100TFErr, frameworkHandle, "CGColorSpaceUsesITUR_2100TF", "11.0")
	registerFunc(&_cGCompleteDisplayConfiguration, &_cGCompleteDisplayConfigurationErr, frameworkHandle, "CGCompleteDisplayConfiguration", "10.0")
	registerFunc(&_cGConfigureDisplayFadeEffect, &_cGConfigureDisplayFadeEffectErr, frameworkHandle, "CGConfigureDisplayFadeEffect", "10.2")
	registerFunc(&_cGConfigureDisplayMirrorOfDisplay, &_cGConfigureDisplayMirrorOfDisplayErr, frameworkHandle, "CGConfigureDisplayMirrorOfDisplay", "10.2")
	registerFunc(&_cGConfigureDisplayOrigin, &_cGConfigureDisplayOriginErr, frameworkHandle, "CGConfigureDisplayOrigin", "10.0")
	registerFunc(&_cGConfigureDisplayStereoOperation, &_cGConfigureDisplayStereoOperationErr, frameworkHandle, "CGConfigureDisplayStereoOperation", "10.4")
	registerFunc(&_cGConfigureDisplayWithDisplayMode, &_cGConfigureDisplayWithDisplayModeErr, frameworkHandle, "CGConfigureDisplayWithDisplayMode", "10.6")
	registerFunc(&_cGContextAddArc, &_cGContextAddArcErr, frameworkHandle, "CGContextAddArc", "10.0")
	registerFunc(&_cGContextAddArcToPoint, &_cGContextAddArcToPointErr, frameworkHandle, "CGContextAddArcToPoint", "10.0")
	registerFunc(&_cGContextAddCurveToPoint, &_cGContextAddCurveToPointErr, frameworkHandle, "CGContextAddCurveToPoint", "10.0")
	registerFunc(&_cGContextAddEllipseInRect, &_cGContextAddEllipseInRectErr, frameworkHandle, "CGContextAddEllipseInRect", "10.4")
	registerFunc(&_cGContextAddLineToPoint, &_cGContextAddLineToPointErr, frameworkHandle, "CGContextAddLineToPoint", "10.0")
	registerFunc(&_cGContextAddLines, &_cGContextAddLinesErr, frameworkHandle, "CGContextAddLines", "10.0")
	registerFunc(&_cGContextAddPath, &_cGContextAddPathErr, frameworkHandle, "CGContextAddPath", "10.2")
	registerFunc(&_cGContextAddQuadCurveToPoint, &_cGContextAddQuadCurveToPointErr, frameworkHandle, "CGContextAddQuadCurveToPoint", "10.0")
	registerFunc(&_cGContextAddRect, &_cGContextAddRectErr, frameworkHandle, "CGContextAddRect", "10.0")
	registerFunc(&_cGContextAddRects, &_cGContextAddRectsErr, frameworkHandle, "CGContextAddRects", "10.0")
	registerFunc(&_cGContextBeginPage, &_cGContextBeginPageErr, frameworkHandle, "CGContextBeginPage", "10.0")
	registerFunc(&_cGContextBeginPath, &_cGContextBeginPathErr, frameworkHandle, "CGContextBeginPath", "10.0")
	registerFunc(&_cGContextBeginTransparencyLayer, &_cGContextBeginTransparencyLayerErr, frameworkHandle, "CGContextBeginTransparencyLayer", "10.3")
	registerFunc(&_cGContextBeginTransparencyLayerWithRect, &_cGContextBeginTransparencyLayerWithRectErr, frameworkHandle, "CGContextBeginTransparencyLayerWithRect", "10.5")
	registerFunc(&_cGContextClearRect, &_cGContextClearRectErr, frameworkHandle, "CGContextClearRect", "10.0")
	registerFunc(&_cGContextClip, &_cGContextClipErr, frameworkHandle, "CGContextClip", "10.0")
	registerFunc(&_cGContextClipToMask, &_cGContextClipToMaskErr, frameworkHandle, "CGContextClipToMask", "10.4")
	registerFunc(&_cGContextClipToRect, &_cGContextClipToRectErr, frameworkHandle, "CGContextClipToRect", "10.0")
	registerFunc(&_cGContextClipToRects, &_cGContextClipToRectsErr, frameworkHandle, "CGContextClipToRects", "10.0")
	registerFunc(&_cGContextClosePath, &_cGContextClosePathErr, frameworkHandle, "CGContextClosePath", "10.0")
	registerFunc(&_cGContextConcatCTM, &_cGContextConcatCTMErr, frameworkHandle, "CGContextConcatCTM", "10.0")
	registerFunc(&_cGContextConvertPointToDeviceSpace, &_cGContextConvertPointToDeviceSpaceErr, frameworkHandle, "CGContextConvertPointToDeviceSpace", "10.4")
	registerFunc(&_cGContextConvertPointToUserSpace, &_cGContextConvertPointToUserSpaceErr, frameworkHandle, "CGContextConvertPointToUserSpace", "10.4")
	registerFunc(&_cGContextConvertRectToDeviceSpace, &_cGContextConvertRectToDeviceSpaceErr, frameworkHandle, "CGContextConvertRectToDeviceSpace", "10.4")
	registerFunc(&_cGContextConvertRectToUserSpace, &_cGContextConvertRectToUserSpaceErr, frameworkHandle, "CGContextConvertRectToUserSpace", "10.4")
	registerFunc(&_cGContextConvertSizeToDeviceSpace, &_cGContextConvertSizeToDeviceSpaceErr, frameworkHandle, "CGContextConvertSizeToDeviceSpace", "10.4")
	registerFunc(&_cGContextConvertSizeToUserSpace, &_cGContextConvertSizeToUserSpaceErr, frameworkHandle, "CGContextConvertSizeToUserSpace", "10.4")
	registerFunc(&_cGContextCopyPath, &_cGContextCopyPathErr, frameworkHandle, "CGContextCopyPath", "10.2")
	registerFunc(&_cGContextDrawConicGradient, &_cGContextDrawConicGradientErr, frameworkHandle, "CGContextDrawConicGradient", "14.0")
	registerFunc(&_cGContextDrawImage, &_cGContextDrawImageErr, frameworkHandle, "CGContextDrawImage", "10.0")
	registerFunc(&_cGContextDrawImageApplyingToneMapping, &_cGContextDrawImageApplyingToneMappingErr, frameworkHandle, "CGContextDrawImageApplyingToneMapping", "15.0")
	registerFunc(&_cGContextDrawLayerAtPoint, &_cGContextDrawLayerAtPointErr, frameworkHandle, "CGContextDrawLayerAtPoint", "10.4")
	registerFunc(&_cGContextDrawLayerInRect, &_cGContextDrawLayerInRectErr, frameworkHandle, "CGContextDrawLayerInRect", "10.4")
	registerFunc(&_cGContextDrawLinearGradient, &_cGContextDrawLinearGradientErr, frameworkHandle, "CGContextDrawLinearGradient", "10.5")
	registerFunc(&_cGContextDrawPDFDocument, &_cGContextDrawPDFDocumentErr, frameworkHandle, "CGContextDrawPDFDocument", "10.0")
	registerFunc(&_cGContextDrawPDFPage, &_cGContextDrawPDFPageErr, frameworkHandle, "CGContextDrawPDFPage", "10.3")
	registerFunc(&_cGContextDrawPath, &_cGContextDrawPathErr, frameworkHandle, "CGContextDrawPath", "10.0")
	registerFunc(&_cGContextDrawRadialGradient, &_cGContextDrawRadialGradientErr, frameworkHandle, "CGContextDrawRadialGradient", "10.5")
	registerFunc(&_cGContextDrawShading, &_cGContextDrawShadingErr, frameworkHandle, "CGContextDrawShading", "10.2")
	registerFunc(&_cGContextDrawTiledImage, &_cGContextDrawTiledImageErr, frameworkHandle, "CGContextDrawTiledImage", "10.5")
	registerFunc(&_cGContextEOClip, &_cGContextEOClipErr, frameworkHandle, "CGContextEOClip", "10.0")
	registerFunc(&_cGContextEOFillPath, &_cGContextEOFillPathErr, frameworkHandle, "CGContextEOFillPath", "10.0")
	registerFunc(&_cGContextEndPage, &_cGContextEndPageErr, frameworkHandle, "CGContextEndPage", "10.0")
	registerFunc(&_cGContextEndTransparencyLayer, &_cGContextEndTransparencyLayerErr, frameworkHandle, "CGContextEndTransparencyLayer", "10.3")
	registerFunc(&_cGContextFillEllipseInRect, &_cGContextFillEllipseInRectErr, frameworkHandle, "CGContextFillEllipseInRect", "10.4")
	registerFunc(&_cGContextFillPath, &_cGContextFillPathErr, frameworkHandle, "CGContextFillPath", "10.0")
	registerFunc(&_cGContextFillRect, &_cGContextFillRectErr, frameworkHandle, "CGContextFillRect", "10.0")
	registerFunc(&_cGContextFillRects, &_cGContextFillRectsErr, frameworkHandle, "CGContextFillRects", "10.0")
	registerFunc(&_cGContextFlush, &_cGContextFlushErr, frameworkHandle, "CGContextFlush", "10.0")
	registerFunc(&_cGContextGetCTM, &_cGContextGetCTMErr, frameworkHandle, "CGContextGetCTM", "10.0")
	registerFunc(&_cGContextGetClipBoundingBox, &_cGContextGetClipBoundingBoxErr, frameworkHandle, "CGContextGetClipBoundingBox", "10.3")
	registerFunc(&_cGContextGetContentToneMappingInfo, &_cGContextGetContentToneMappingInfoErr, frameworkHandle, "CGContextGetContentToneMappingInfo", "26.0")
	registerFunc(&_cGContextGetEDRTargetHeadroom, &_cGContextGetEDRTargetHeadroomErr, frameworkHandle, "CGContextGetEDRTargetHeadroom", "15.0")
	registerFunc(&_cGContextGetInterpolationQuality, &_cGContextGetInterpolationQualityErr, frameworkHandle, "CGContextGetInterpolationQuality", "10.0")
	registerFunc(&_cGContextGetPathBoundingBox, &_cGContextGetPathBoundingBoxErr, frameworkHandle, "CGContextGetPathBoundingBox", "10.0")
	registerFunc(&_cGContextGetPathCurrentPoint, &_cGContextGetPathCurrentPointErr, frameworkHandle, "CGContextGetPathCurrentPoint", "10.0")
	registerFunc(&_cGContextGetTextMatrix, &_cGContextGetTextMatrixErr, frameworkHandle, "CGContextGetTextMatrix", "10.0")
	registerFunc(&_cGContextGetTextPosition, &_cGContextGetTextPositionErr, frameworkHandle, "CGContextGetTextPosition", "10.0")
	registerSymbol(&_cGContextGetTypeIDSymbol, &_cGContextGetTypeIDErr, frameworkHandle, "CGContextGetTypeID", "10.2")
	registerFunc(&_cGContextGetUserSpaceToDeviceSpaceTransform, &_cGContextGetUserSpaceToDeviceSpaceTransformErr, frameworkHandle, "CGContextGetUserSpaceToDeviceSpaceTransform", "10.4")
	registerFunc(&_cGContextIsPathEmpty, &_cGContextIsPathEmptyErr, frameworkHandle, "CGContextIsPathEmpty", "10.0")
	registerFunc(&_cGContextMoveToPoint, &_cGContextMoveToPointErr, frameworkHandle, "CGContextMoveToPoint", "10.0")
	registerFunc(&_cGContextPathContainsPoint, &_cGContextPathContainsPointErr, frameworkHandle, "CGContextPathContainsPoint", "10.4")
	registerFunc(&_cGContextRelease, &_cGContextReleaseErr, frameworkHandle, "CGContextRelease", "10.0")
	registerFunc(&_cGContextReplacePathWithStrokedPath, &_cGContextReplacePathWithStrokedPathErr, frameworkHandle, "CGContextReplacePathWithStrokedPath", "10.4")
	registerFunc(&_cGContextResetClip, &_cGContextResetClipErr, frameworkHandle, "CGContextResetClip", "")
	registerFunc(&_cGContextRestoreGState, &_cGContextRestoreGStateErr, frameworkHandle, "CGContextRestoreGState", "10.0")
	registerFunc(&_cGContextRetain, &_cGContextRetainErr, frameworkHandle, "CGContextRetain", "10.0")
	registerFunc(&_cGContextRotateCTM, &_cGContextRotateCTMErr, frameworkHandle, "CGContextRotateCTM", "10.0")
	registerFunc(&_cGContextSaveGState, &_cGContextSaveGStateErr, frameworkHandle, "CGContextSaveGState", "10.0")
	registerFunc(&_cGContextScaleCTM, &_cGContextScaleCTMErr, frameworkHandle, "CGContextScaleCTM", "10.0")
	registerFunc(&_cGContextSetAllowsAntialiasing, &_cGContextSetAllowsAntialiasingErr, frameworkHandle, "CGContextSetAllowsAntialiasing", "10.4")
	registerFunc(&_cGContextSetAllowsFontSmoothing, &_cGContextSetAllowsFontSmoothingErr, frameworkHandle, "CGContextSetAllowsFontSmoothing", "10.2")
	registerFunc(&_cGContextSetAllowsFontSubpixelPositioning, &_cGContextSetAllowsFontSubpixelPositioningErr, frameworkHandle, "CGContextSetAllowsFontSubpixelPositioning", "10.5")
	registerFunc(&_cGContextSetAllowsFontSubpixelQuantization, &_cGContextSetAllowsFontSubpixelQuantizationErr, frameworkHandle, "CGContextSetAllowsFontSubpixelQuantization", "10.5")
	registerFunc(&_cGContextSetAlpha, &_cGContextSetAlphaErr, frameworkHandle, "CGContextSetAlpha", "10.0")
	registerFunc(&_cGContextSetBlendMode, &_cGContextSetBlendModeErr, frameworkHandle, "CGContextSetBlendMode", "10.4")
	registerFunc(&_cGContextSetCMYKFillColor, &_cGContextSetCMYKFillColorErr, frameworkHandle, "CGContextSetCMYKFillColor", "10.0")
	registerFunc(&_cGContextSetCMYKStrokeColor, &_cGContextSetCMYKStrokeColorErr, frameworkHandle, "CGContextSetCMYKStrokeColor", "10.0")
	registerFunc(&_cGContextSetCharacterSpacing, &_cGContextSetCharacterSpacingErr, frameworkHandle, "CGContextSetCharacterSpacing", "10.0")
	registerFunc(&_cGContextSetContentToneMappingInfo, &_cGContextSetContentToneMappingInfoErr, frameworkHandle, "CGContextSetContentToneMappingInfo", "26.0")
	registerFunc(&_cGContextSetEDRTargetHeadroom, &_cGContextSetEDRTargetHeadroomErr, frameworkHandle, "CGContextSetEDRTargetHeadroom", "15.0")
	registerFunc(&_cGContextSetFillColor, &_cGContextSetFillColorErr, frameworkHandle, "CGContextSetFillColor", "10.0")
	registerFunc(&_cGContextSetFillColorSpace, &_cGContextSetFillColorSpaceErr, frameworkHandle, "CGContextSetFillColorSpace", "10.0")
	registerFunc(&_cGContextSetFillColorWithColor, &_cGContextSetFillColorWithColorErr, frameworkHandle, "CGContextSetFillColorWithColor", "10.3")
	registerFunc(&_cGContextSetFillPattern, &_cGContextSetFillPatternErr, frameworkHandle, "CGContextSetFillPattern", "10.0")
	registerFunc(&_cGContextSetFlatness, &_cGContextSetFlatnessErr, frameworkHandle, "CGContextSetFlatness", "10.0")
	registerFunc(&_cGContextSetFont, &_cGContextSetFontErr, frameworkHandle, "CGContextSetFont", "10.0")
	registerFunc(&_cGContextSetFontSize, &_cGContextSetFontSizeErr, frameworkHandle, "CGContextSetFontSize", "10.0")
	registerFunc(&_cGContextSetGrayFillColor, &_cGContextSetGrayFillColorErr, frameworkHandle, "CGContextSetGrayFillColor", "10.0")
	registerFunc(&_cGContextSetGrayStrokeColor, &_cGContextSetGrayStrokeColorErr, frameworkHandle, "CGContextSetGrayStrokeColor", "10.0")
	registerFunc(&_cGContextSetInterpolationQuality, &_cGContextSetInterpolationQualityErr, frameworkHandle, "CGContextSetInterpolationQuality", "10.0")
	registerFunc(&_cGContextSetLineCap, &_cGContextSetLineCapErr, frameworkHandle, "CGContextSetLineCap", "10.0")
	registerFunc(&_cGContextSetLineDash, &_cGContextSetLineDashErr, frameworkHandle, "CGContextSetLineDash", "10.0")
	registerFunc(&_cGContextSetLineJoin, &_cGContextSetLineJoinErr, frameworkHandle, "CGContextSetLineJoin", "10.0")
	registerFunc(&_cGContextSetLineWidth, &_cGContextSetLineWidthErr, frameworkHandle, "CGContextSetLineWidth", "10.0")
	registerFunc(&_cGContextSetMiterLimit, &_cGContextSetMiterLimitErr, frameworkHandle, "CGContextSetMiterLimit", "10.0")
	registerFunc(&_cGContextSetPatternPhase, &_cGContextSetPatternPhaseErr, frameworkHandle, "CGContextSetPatternPhase", "10.0")
	registerFunc(&_cGContextSetRGBFillColor, &_cGContextSetRGBFillColorErr, frameworkHandle, "CGContextSetRGBFillColor", "10.0")
	registerFunc(&_cGContextSetRGBStrokeColor, &_cGContextSetRGBStrokeColorErr, frameworkHandle, "CGContextSetRGBStrokeColor", "10.0")
	registerFunc(&_cGContextSetRenderingIntent, &_cGContextSetRenderingIntentErr, frameworkHandle, "CGContextSetRenderingIntent", "10.0")
	registerFunc(&_cGContextSetShadow, &_cGContextSetShadowErr, frameworkHandle, "CGContextSetShadow", "10.3")
	registerFunc(&_cGContextSetShadowWithColor, &_cGContextSetShadowWithColorErr, frameworkHandle, "CGContextSetShadowWithColor", "10.3")
	registerFunc(&_cGContextSetShouldAntialias, &_cGContextSetShouldAntialiasErr, frameworkHandle, "CGContextSetShouldAntialias", "10.0")
	registerFunc(&_cGContextSetShouldSmoothFonts, &_cGContextSetShouldSmoothFontsErr, frameworkHandle, "CGContextSetShouldSmoothFonts", "10.2")
	registerFunc(&_cGContextSetShouldSubpixelPositionFonts, &_cGContextSetShouldSubpixelPositionFontsErr, frameworkHandle, "CGContextSetShouldSubpixelPositionFonts", "10.5")
	registerFunc(&_cGContextSetShouldSubpixelQuantizeFonts, &_cGContextSetShouldSubpixelQuantizeFontsErr, frameworkHandle, "CGContextSetShouldSubpixelQuantizeFonts", "10.5")
	registerFunc(&_cGContextSetStrokeColor, &_cGContextSetStrokeColorErr, frameworkHandle, "CGContextSetStrokeColor", "10.0")
	registerFunc(&_cGContextSetStrokeColorSpace, &_cGContextSetStrokeColorSpaceErr, frameworkHandle, "CGContextSetStrokeColorSpace", "10.0")
	registerFunc(&_cGContextSetStrokeColorWithColor, &_cGContextSetStrokeColorWithColorErr, frameworkHandle, "CGContextSetStrokeColorWithColor", "10.3")
	registerFunc(&_cGContextSetStrokePattern, &_cGContextSetStrokePatternErr, frameworkHandle, "CGContextSetStrokePattern", "10.0")
	registerFunc(&_cGContextSetTextDrawingMode, &_cGContextSetTextDrawingModeErr, frameworkHandle, "CGContextSetTextDrawingMode", "10.0")
	registerFunc(&_cGContextSetTextMatrix, &_cGContextSetTextMatrixErr, frameworkHandle, "CGContextSetTextMatrix", "10.0")
	registerFunc(&_cGContextSetTextPosition, &_cGContextSetTextPositionErr, frameworkHandle, "CGContextSetTextPosition", "10.0")
	registerFunc(&_cGContextShowGlyphsAtPositions, &_cGContextShowGlyphsAtPositionsErr, frameworkHandle, "CGContextShowGlyphsAtPositions", "10.5")
	registerFunc(&_cGContextStrokeEllipseInRect, &_cGContextStrokeEllipseInRectErr, frameworkHandle, "CGContextStrokeEllipseInRect", "10.4")
	registerFunc(&_cGContextStrokeLineSegments, &_cGContextStrokeLineSegmentsErr, frameworkHandle, "CGContextStrokeLineSegments", "10.4")
	registerFunc(&_cGContextStrokePath, &_cGContextStrokePathErr, frameworkHandle, "CGContextStrokePath", "10.0")
	registerFunc(&_cGContextStrokeRect, &_cGContextStrokeRectErr, frameworkHandle, "CGContextStrokeRect", "10.0")
	registerFunc(&_cGContextStrokeRectWithWidth, &_cGContextStrokeRectWithWidthErr, frameworkHandle, "CGContextStrokeRectWithWidth", "10.0")
	registerFunc(&_cGContextSynchronize, &_cGContextSynchronizeErr, frameworkHandle, "CGContextSynchronize", "10.0")
	registerFunc(&_cGContextSynchronizeAttributes, &_cGContextSynchronizeAttributesErr, frameworkHandle, "CGContextSynchronizeAttributes", "26.0")
	registerFunc(&_cGContextTranslateCTM, &_cGContextTranslateCTMErr, frameworkHandle, "CGContextTranslateCTM", "10.0")
	registerFunc(&_cGConvertColorDataWithFormat, &_cGConvertColorDataWithFormatErr, frameworkHandle, "CGConvertColorDataWithFormat", "")
	registerFunc(&_cGDataConsumerCreate, &_cGDataConsumerCreateErr, frameworkHandle, "CGDataConsumerCreate", "10.0")
	registerFunc(&_cGDataConsumerCreateWithCFData, &_cGDataConsumerCreateWithCFDataErr, frameworkHandle, "CGDataConsumerCreateWithCFData", "10.4")
	registerFunc(&_cGDataConsumerCreateWithURL, &_cGDataConsumerCreateWithURLErr, frameworkHandle, "CGDataConsumerCreateWithURL", "10.0")
	registerSymbol(&_cGDataConsumerGetTypeIDSymbol, &_cGDataConsumerGetTypeIDErr, frameworkHandle, "CGDataConsumerGetTypeID", "10.2")
	registerFunc(&_cGDataConsumerRelease, &_cGDataConsumerReleaseErr, frameworkHandle, "CGDataConsumerRelease", "10.0")
	registerFunc(&_cGDataConsumerRetain, &_cGDataConsumerRetainErr, frameworkHandle, "CGDataConsumerRetain", "10.0")
	registerFunc(&_cGDataProviderCopyData, &_cGDataProviderCopyDataErr, frameworkHandle, "CGDataProviderCopyData", "10.3")
	registerFunc(&_cGDataProviderCreateDirect, &_cGDataProviderCreateDirectErr, frameworkHandle, "CGDataProviderCreateDirect", "10.5")
	registerFunc(&_cGDataProviderCreateSequential, &_cGDataProviderCreateSequentialErr, frameworkHandle, "CGDataProviderCreateSequential", "10.5")
	registerFunc(&_cGDataProviderCreateWithCFData, &_cGDataProviderCreateWithCFDataErr, frameworkHandle, "CGDataProviderCreateWithCFData", "10.4")
	registerFunc(&_cGDataProviderCreateWithData, &_cGDataProviderCreateWithDataErr, frameworkHandle, "CGDataProviderCreateWithData", "10.0")
	registerFunc(&_cGDataProviderCreateWithFilename, &_cGDataProviderCreateWithFilenameErr, frameworkHandle, "CGDataProviderCreateWithFilename", "10.0")
	registerFunc(&_cGDataProviderCreateWithURL, &_cGDataProviderCreateWithURLErr, frameworkHandle, "CGDataProviderCreateWithURL", "10.0")
	registerFunc(&_cGDataProviderGetInfo, &_cGDataProviderGetInfoErr, frameworkHandle, "CGDataProviderGetInfo", "10.13")
	registerSymbol(&_cGDataProviderGetTypeIDSymbol, &_cGDataProviderGetTypeIDErr, frameworkHandle, "CGDataProviderGetTypeID", "10.2")
	registerFunc(&_cGDataProviderRelease, &_cGDataProviderReleaseErr, frameworkHandle, "CGDataProviderRelease", "10.0")
	registerFunc(&_cGDataProviderRetain, &_cGDataProviderRetainErr, frameworkHandle, "CGDataProviderRetain", "10.0")
	registerFunc(&_cGDirectDisplayCopyCurrentMetalDevice, &_cGDirectDisplayCopyCurrentMetalDeviceErr, frameworkHandle, "CGDirectDisplayCopyCurrentMetalDevice", "10.11")
	registerFunc(&_cGDisplayBounds, &_cGDisplayBoundsErr, frameworkHandle, "CGDisplayBounds", "10.0")
	registerSymbol(&_cGDisplayCaptureSymbol, &_cGDisplayCaptureErr, frameworkHandle, "CGDisplayCapture", "10.0")
	registerSymbol(&_cGDisplayCaptureWithOptionsSymbol, &_cGDisplayCaptureWithOptionsErr, frameworkHandle, "CGDisplayCaptureWithOptions", "10.3")
	registerSymbol(&_cGDisplayCopyAllDisplayModesSymbol, &_cGDisplayCopyAllDisplayModesErr, frameworkHandle, "CGDisplayCopyAllDisplayModes", "10.6")
	registerFunc(&_cGDisplayCopyColorSpace, &_cGDisplayCopyColorSpaceErr, frameworkHandle, "CGDisplayCopyColorSpace", "10.5")
	registerFunc(&_cGDisplayCopyDisplayMode, &_cGDisplayCopyDisplayModeErr, frameworkHandle, "CGDisplayCopyDisplayMode", "10.6")
	registerFunc(&_cGDisplayCreateImage, &_cGDisplayCreateImageErr, frameworkHandle, "CGDisplayCreateImage", "")
	registerFunc(&_cGDisplayCreateImageForRect, &_cGDisplayCreateImageForRectErr, frameworkHandle, "CGDisplayCreateImageForRect", "")
	registerSymbol(&_cGDisplayFadeSymbol, &_cGDisplayFadeErr, frameworkHandle, "CGDisplayFade", "10.2")
	registerSymbol(&_cGDisplayGammaTableCapacitySymbol, &_cGDisplayGammaTableCapacityErr, frameworkHandle, "CGDisplayGammaTableCapacity", "10.3")
	registerFunc(&_cGDisplayGetDrawingContext, &_cGDisplayGetDrawingContextErr, frameworkHandle, "CGDisplayGetDrawingContext", "10.3")
	registerSymbol(&_cGDisplayHideCursorSymbol, &_cGDisplayHideCursorErr, frameworkHandle, "CGDisplayHideCursor", "10.0")
	registerSymbol(&_cGDisplayIDToOpenGLDisplayMaskSymbol, &_cGDisplayIDToOpenGLDisplayMaskErr, frameworkHandle, "CGDisplayIDToOpenGLDisplayMask", "10.0")
	registerSymbol(&_cGDisplayIsActiveSymbol, &_cGDisplayIsActiveErr, frameworkHandle, "CGDisplayIsActive", "10.2")
	registerSymbol(&_cGDisplayIsAlwaysInMirrorSetSymbol, &_cGDisplayIsAlwaysInMirrorSetErr, frameworkHandle, "CGDisplayIsAlwaysInMirrorSet", "10.2")
	registerSymbol(&_cGDisplayIsAsleepSymbol, &_cGDisplayIsAsleepErr, frameworkHandle, "CGDisplayIsAsleep", "10.2")
	registerSymbol(&_cGDisplayIsBuiltinSymbol, &_cGDisplayIsBuiltinErr, frameworkHandle, "CGDisplayIsBuiltin", "10.2")
	registerSymbol(&_cGDisplayIsInHWMirrorSetSymbol, &_cGDisplayIsInHWMirrorSetErr, frameworkHandle, "CGDisplayIsInHWMirrorSet", "10.2")
	registerSymbol(&_cGDisplayIsInMirrorSetSymbol, &_cGDisplayIsInMirrorSetErr, frameworkHandle, "CGDisplayIsInMirrorSet", "10.2")
	registerSymbol(&_cGDisplayIsMainSymbol, &_cGDisplayIsMainErr, frameworkHandle, "CGDisplayIsMain", "10.2")
	registerSymbol(&_cGDisplayIsOnlineSymbol, &_cGDisplayIsOnlineErr, frameworkHandle, "CGDisplayIsOnline", "10.2")
	registerSymbol(&_cGDisplayIsStereoSymbol, &_cGDisplayIsStereoErr, frameworkHandle, "CGDisplayIsStereo", "10.4")
	registerSymbol(&_cGDisplayMirrorsDisplaySymbol, &_cGDisplayMirrorsDisplayErr, frameworkHandle, "CGDisplayMirrorsDisplay", "10.2")
	registerFunc(&_cGDisplayModeCopyPixelEncoding, &_cGDisplayModeCopyPixelEncodingErr, frameworkHandle, "CGDisplayModeCopyPixelEncoding", "10.6")
	registerFunc(&_cGDisplayModeGetHeight, &_cGDisplayModeGetHeightErr, frameworkHandle, "CGDisplayModeGetHeight", "10.6")
	registerFunc(&_cGDisplayModeGetIODisplayModeID, &_cGDisplayModeGetIODisplayModeIDErr, frameworkHandle, "CGDisplayModeGetIODisplayModeID", "10.6")
	registerFunc(&_cGDisplayModeGetIOFlags, &_cGDisplayModeGetIOFlagsErr, frameworkHandle, "CGDisplayModeGetIOFlags", "10.6")
	registerFunc(&_cGDisplayModeGetPixelHeight, &_cGDisplayModeGetPixelHeightErr, frameworkHandle, "CGDisplayModeGetPixelHeight", "10.8")
	registerFunc(&_cGDisplayModeGetPixelWidth, &_cGDisplayModeGetPixelWidthErr, frameworkHandle, "CGDisplayModeGetPixelWidth", "10.8")
	registerFunc(&_cGDisplayModeGetRefreshRate, &_cGDisplayModeGetRefreshRateErr, frameworkHandle, "CGDisplayModeGetRefreshRate", "10.6")
	registerSymbol(&_cGDisplayModeGetTypeIDSymbol, &_cGDisplayModeGetTypeIDErr, frameworkHandle, "CGDisplayModeGetTypeID", "10.6")
	registerFunc(&_cGDisplayModeGetWidth, &_cGDisplayModeGetWidthErr, frameworkHandle, "CGDisplayModeGetWidth", "10.6")
	registerFunc(&_cGDisplayModeIsUsableForDesktopGUI, &_cGDisplayModeIsUsableForDesktopGUIErr, frameworkHandle, "CGDisplayModeIsUsableForDesktopGUI", "10.6")
	registerFunc(&_cGDisplayModeRelease, &_cGDisplayModeReleaseErr, frameworkHandle, "CGDisplayModeRelease", "10.6")
	registerFunc(&_cGDisplayModeRetain, &_cGDisplayModeRetainErr, frameworkHandle, "CGDisplayModeRetain", "10.6")
	registerSymbol(&_cGDisplayModelNumberSymbol, &_cGDisplayModelNumberErr, frameworkHandle, "CGDisplayModelNumber", "10.2")
	registerFunc(&_cGDisplayMoveCursorToPoint, &_cGDisplayMoveCursorToPointErr, frameworkHandle, "CGDisplayMoveCursorToPoint", "10.0")
	registerSymbol(&_cGDisplayPixelsHighSymbol, &_cGDisplayPixelsHighErr, frameworkHandle, "CGDisplayPixelsHigh", "10.0")
	registerSymbol(&_cGDisplayPixelsWideSymbol, &_cGDisplayPixelsWideErr, frameworkHandle, "CGDisplayPixelsWide", "10.0")
	registerSymbol(&_cGDisplayPrimaryDisplaySymbol, &_cGDisplayPrimaryDisplayErr, frameworkHandle, "CGDisplayPrimaryDisplay", "10.2")
	registerFunc(&_cGDisplayRegisterReconfigurationCallback, &_cGDisplayRegisterReconfigurationCallbackErr, frameworkHandle, "CGDisplayRegisterReconfigurationCallback", "10.3")
	registerSymbol(&_cGDisplayReleaseSymbol, &_cGDisplayReleaseErr, frameworkHandle, "CGDisplayRelease", "10.0")
	registerFunc(&_cGDisplayRemoveReconfigurationCallback, &_cGDisplayRemoveReconfigurationCallbackErr, frameworkHandle, "CGDisplayRemoveReconfigurationCallback", "10.3")
	registerSymbol(&_cGDisplayRestoreColorSyncSettingsSymbol, &_cGDisplayRestoreColorSyncSettingsErr, frameworkHandle, "CGDisplayRestoreColorSyncSettings", "10.0")
	registerSymbol(&_cGDisplayRotationSymbol, &_cGDisplayRotationErr, frameworkHandle, "CGDisplayRotation", "10.5")
	registerFunc(&_cGDisplayScreenSize, &_cGDisplayScreenSizeErr, frameworkHandle, "CGDisplayScreenSize", "10.3")
	registerSymbol(&_cGDisplaySerialNumberSymbol, &_cGDisplaySerialNumberErr, frameworkHandle, "CGDisplaySerialNumber", "10.2")
	registerFunc(&_cGDisplaySetDisplayMode, &_cGDisplaySetDisplayModeErr, frameworkHandle, "CGDisplaySetDisplayMode", "10.6")
	registerSymbol(&_cGDisplaySetStereoOperationSymbol, &_cGDisplaySetStereoOperationErr, frameworkHandle, "CGDisplaySetStereoOperation", "10.4")
	registerSymbol(&_cGDisplayShowCursorSymbol, &_cGDisplayShowCursorErr, frameworkHandle, "CGDisplayShowCursor", "10.0")
	registerFunc(&_cGDisplayStreamCreate, &_cGDisplayStreamCreateErr, frameworkHandle, "CGDisplayStreamCreate", "")
	registerFunc(&_cGDisplayStreamCreateWithDispatchQueue, &_cGDisplayStreamCreateWithDispatchQueueErr, frameworkHandle, "CGDisplayStreamCreateWithDispatchQueue", "")
	registerFunc(&_cGDisplayStreamGetRunLoopSource, &_cGDisplayStreamGetRunLoopSourceErr, frameworkHandle, "CGDisplayStreamGetRunLoopSource", "")
	registerSymbol(&_cGDisplayStreamGetTypeIDSymbol, &_cGDisplayStreamGetTypeIDErr, frameworkHandle, "CGDisplayStreamGetTypeID", "")
	registerFunc(&_cGDisplayStreamStart, &_cGDisplayStreamStartErr, frameworkHandle, "CGDisplayStreamStart", "")
	registerFunc(&_cGDisplayStreamStop, &_cGDisplayStreamStopErr, frameworkHandle, "CGDisplayStreamStop", "")
	registerSymbol(&_cGDisplayStreamUpdateCreateMergedUpdateSymbol, &_cGDisplayStreamUpdateCreateMergedUpdateErr, frameworkHandle, "CGDisplayStreamUpdateCreateMergedUpdate", "")
	registerSymbol(&_cGDisplayStreamUpdateGetDropCountSymbol, &_cGDisplayStreamUpdateGetDropCountErr, frameworkHandle, "CGDisplayStreamUpdateGetDropCount", "")
	registerSymbol(&_cGDisplayStreamUpdateGetMovedRectsDeltaSymbol, &_cGDisplayStreamUpdateGetMovedRectsDeltaErr, frameworkHandle, "CGDisplayStreamUpdateGetMovedRectsDelta", "")
	registerSymbol(&_cGDisplayStreamUpdateGetRectsSymbol, &_cGDisplayStreamUpdateGetRectsErr, frameworkHandle, "CGDisplayStreamUpdateGetRects", "")
	registerSymbol(&_cGDisplayStreamUpdateGetTypeIDSymbol, &_cGDisplayStreamUpdateGetTypeIDErr, frameworkHandle, "CGDisplayStreamUpdateGetTypeID", "")
	registerSymbol(&_cGDisplayUnitNumberSymbol, &_cGDisplayUnitNumberErr, frameworkHandle, "CGDisplayUnitNumber", "10.2")
	registerSymbol(&_cGDisplayUsesOpenGLAccelerationSymbol, &_cGDisplayUsesOpenGLAccelerationErr, frameworkHandle, "CGDisplayUsesOpenGLAcceleration", "10.2")
	registerSymbol(&_cGDisplayVendorNumberSymbol, &_cGDisplayVendorNumberErr, frameworkHandle, "CGDisplayVendorNumber", "10.2")
	registerSymbol(&_cGEXRToneMappingGammaGetDefaultOptionsSymbol, &_cGEXRToneMappingGammaGetDefaultOptionsErr, frameworkHandle, "CGEXRToneMappingGammaGetDefaultOptions", "26.0")
	registerFunc(&_cGErrorSetCallback, &_cGErrorSetCallbackErr, frameworkHandle, "CGErrorSetCallback", "")
	registerFunc(&_cGEventCreate, &_cGEventCreateErr, frameworkHandle, "CGEventCreate", "10.4")
	registerFunc(&_cGEventCreateCopy, &_cGEventCreateCopyErr, frameworkHandle, "CGEventCreateCopy", "10.4")
	registerFunc(&_cGEventCreateData, &_cGEventCreateDataErr, frameworkHandle, "CGEventCreateData", "10.4")
	registerFunc(&_cGEventCreateFromData, &_cGEventCreateFromDataErr, frameworkHandle, "CGEventCreateFromData", "10.4")
	registerFunc(&_cGEventCreateKeyboardEvent, &_cGEventCreateKeyboardEventErr, frameworkHandle, "CGEventCreateKeyboardEvent", "10.4")
	registerFunc(&_cGEventCreateMouseEvent, &_cGEventCreateMouseEventErr, frameworkHandle, "CGEventCreateMouseEvent", "10.4")
	registerFunc(&_cGEventCreateScrollWheelEvent, &_cGEventCreateScrollWheelEventErr, frameworkHandle, "CGEventCreateScrollWheelEvent", "10.5")
	registerFunc(&_cGEventCreateScrollWheelEvent2, &_cGEventCreateScrollWheelEvent2Err, frameworkHandle, "CGEventCreateScrollWheelEvent2", "10.13")
	registerFunc(&_cGEventCreateSourceFromEvent, &_cGEventCreateSourceFromEventErr, frameworkHandle, "CGEventCreateSourceFromEvent", "10.4")
	registerFunc(&_cGEventGetDoubleValueField, &_cGEventGetDoubleValueFieldErr, frameworkHandle, "CGEventGetDoubleValueField", "10.4")
	registerFunc(&_cGEventGetFlags, &_cGEventGetFlagsErr, frameworkHandle, "CGEventGetFlags", "10.4")
	registerFunc(&_cGEventGetIntegerValueField, &_cGEventGetIntegerValueFieldErr, frameworkHandle, "CGEventGetIntegerValueField", "10.4")
	registerFunc(&_cGEventGetLocation, &_cGEventGetLocationErr, frameworkHandle, "CGEventGetLocation", "10.4")
	registerFunc(&_cGEventGetTimestamp, &_cGEventGetTimestampErr, frameworkHandle, "CGEventGetTimestamp", "10.4")
	registerFunc(&_cGEventGetType, &_cGEventGetTypeErr, frameworkHandle, "CGEventGetType", "10.4")
	registerSymbol(&_cGEventGetTypeIDSymbol, &_cGEventGetTypeIDErr, frameworkHandle, "CGEventGetTypeID", "10.4")
	registerFunc(&_cGEventGetUnflippedLocation, &_cGEventGetUnflippedLocationErr, frameworkHandle, "CGEventGetUnflippedLocation", "10.5")
	registerFunc(&_cGEventKeyboardGetUnicodeString, &_cGEventKeyboardGetUnicodeStringErr, frameworkHandle, "CGEventKeyboardGetUnicodeString", "10.4")
	registerFunc(&_cGEventKeyboardSetUnicodeString, &_cGEventKeyboardSetUnicodeStringErr, frameworkHandle, "CGEventKeyboardSetUnicodeString", "10.4")
	registerFunc(&_cGEventPost, &_cGEventPostErr, frameworkHandle, "CGEventPost", "10.4")
	registerFunc(&_cGEventPostToPSN, &_cGEventPostToPSNErr, frameworkHandle, "CGEventPostToPSN", "10.4")
	registerFunc(&_cGEventPostToPid, &_cGEventPostToPidErr, frameworkHandle, "CGEventPostToPid", "10.11")
	registerFunc(&_cGEventSetDoubleValueField, &_cGEventSetDoubleValueFieldErr, frameworkHandle, "CGEventSetDoubleValueField", "10.4")
	registerFunc(&_cGEventSetFlags, &_cGEventSetFlagsErr, frameworkHandle, "CGEventSetFlags", "10.4")
	registerFunc(&_cGEventSetIntegerValueField, &_cGEventSetIntegerValueFieldErr, frameworkHandle, "CGEventSetIntegerValueField", "10.4")
	registerFunc(&_cGEventSetLocation, &_cGEventSetLocationErr, frameworkHandle, "CGEventSetLocation", "10.4")
	registerFunc(&_cGEventSetSource, &_cGEventSetSourceErr, frameworkHandle, "CGEventSetSource", "10.4")
	registerFunc(&_cGEventSetTimestamp, &_cGEventSetTimestampErr, frameworkHandle, "CGEventSetTimestamp", "10.4")
	registerFunc(&_cGEventSetType, &_cGEventSetTypeErr, frameworkHandle, "CGEventSetType", "10.4")
	registerSymbol(&_cGEventSourceButtonStateSymbol, &_cGEventSourceButtonStateErr, frameworkHandle, "CGEventSourceButtonState", "10.4")
	registerSymbol(&_cGEventSourceCounterForEventTypeSymbol, &_cGEventSourceCounterForEventTypeErr, frameworkHandle, "CGEventSourceCounterForEventType", "10.4")
	registerFunc(&_cGEventSourceCreate, &_cGEventSourceCreateErr, frameworkHandle, "CGEventSourceCreate", "10.4")
	registerSymbol(&_cGEventSourceFlagsStateSymbol, &_cGEventSourceFlagsStateErr, frameworkHandle, "CGEventSourceFlagsState", "10.4")
	registerFunc(&_cGEventSourceGetKeyboardType, &_cGEventSourceGetKeyboardTypeErr, frameworkHandle, "CGEventSourceGetKeyboardType", "10.4")
	registerFunc(&_cGEventSourceGetLocalEventsFilterDuringSuppressionState, &_cGEventSourceGetLocalEventsFilterDuringSuppressionStateErr, frameworkHandle, "CGEventSourceGetLocalEventsFilterDuringSuppressionState", "10.4")
	registerFunc(&_cGEventSourceGetLocalEventsSuppressionInterval, &_cGEventSourceGetLocalEventsSuppressionIntervalErr, frameworkHandle, "CGEventSourceGetLocalEventsSuppressionInterval", "10.4")
	registerFunc(&_cGEventSourceGetPixelsPerLine, &_cGEventSourceGetPixelsPerLineErr, frameworkHandle, "CGEventSourceGetPixelsPerLine", "10.5")
	registerFunc(&_cGEventSourceGetSourceStateID, &_cGEventSourceGetSourceStateIDErr, frameworkHandle, "CGEventSourceGetSourceStateID", "10.4")
	registerSymbol(&_cGEventSourceGetTypeIDSymbol, &_cGEventSourceGetTypeIDErr, frameworkHandle, "CGEventSourceGetTypeID", "10.4")
	registerFunc(&_cGEventSourceGetUserData, &_cGEventSourceGetUserDataErr, frameworkHandle, "CGEventSourceGetUserData", "10.4")
	registerSymbol(&_cGEventSourceKeyStateSymbol, &_cGEventSourceKeyStateErr, frameworkHandle, "CGEventSourceKeyState", "10.4")
	registerFunc(&_cGEventSourceSecondsSinceLastEventType, &_cGEventSourceSecondsSinceLastEventTypeErr, frameworkHandle, "CGEventSourceSecondsSinceLastEventType", "10.4")
	registerFunc(&_cGEventSourceSetKeyboardType, &_cGEventSourceSetKeyboardTypeErr, frameworkHandle, "CGEventSourceSetKeyboardType", "10.4")
	registerFunc(&_cGEventSourceSetLocalEventsFilterDuringSuppressionState, &_cGEventSourceSetLocalEventsFilterDuringSuppressionStateErr, frameworkHandle, "CGEventSourceSetLocalEventsFilterDuringSuppressionState", "10.4")
	registerFunc(&_cGEventSourceSetLocalEventsSuppressionInterval, &_cGEventSourceSetLocalEventsSuppressionIntervalErr, frameworkHandle, "CGEventSourceSetLocalEventsSuppressionInterval", "10.4")
	registerFunc(&_cGEventSourceSetPixelsPerLine, &_cGEventSourceSetPixelsPerLineErr, frameworkHandle, "CGEventSourceSetPixelsPerLine", "10.5")
	registerFunc(&_cGEventSourceSetUserData, &_cGEventSourceSetUserDataErr, frameworkHandle, "CGEventSourceSetUserData", "10.4")
	registerFunc(&_cGEventTapCreate, &_cGEventTapCreateErr, frameworkHandle, "CGEventTapCreate", "10.4")
	registerFunc(&_cGEventTapCreateForPSN, &_cGEventTapCreateForPSNErr, frameworkHandle, "CGEventTapCreateForPSN", "10.4")
	registerFunc(&_cGEventTapCreateForPid, &_cGEventTapCreateForPidErr, frameworkHandle, "CGEventTapCreateForPid", "10.11")
	registerSymbol(&_cGEventTapEnableSymbol, &_cGEventTapEnableErr, frameworkHandle, "CGEventTapEnable", "10.4")
	registerSymbol(&_cGEventTapIsEnabledSymbol, &_cGEventTapIsEnabledErr, frameworkHandle, "CGEventTapIsEnabled", "10.4")
	registerFunc(&_cGEventTapPostEvent, &_cGEventTapPostEventErr, frameworkHandle, "CGEventTapPostEvent", "10.4")
	registerFunc(&_cGFontCanCreatePostScriptSubset, &_cGFontCanCreatePostScriptSubsetErr, frameworkHandle, "CGFontCanCreatePostScriptSubset", "10.4")
	registerFunc(&_cGFontCopyFullName, &_cGFontCopyFullNameErr, frameworkHandle, "CGFontCopyFullName", "10.5")
	registerFunc(&_cGFontCopyGlyphNameForGlyph, &_cGFontCopyGlyphNameForGlyphErr, frameworkHandle, "CGFontCopyGlyphNameForGlyph", "10.5")
	registerFunc(&_cGFontCopyPostScriptName, &_cGFontCopyPostScriptNameErr, frameworkHandle, "CGFontCopyPostScriptName", "10.4")
	registerFunc(&_cGFontCopyTableForTag, &_cGFontCopyTableForTagErr, frameworkHandle, "CGFontCopyTableForTag", "10.5")
	registerFunc(&_cGFontCopyTableTags, &_cGFontCopyTableTagsErr, frameworkHandle, "CGFontCopyTableTags", "10.5")
	registerFunc(&_cGFontCopyVariationAxes, &_cGFontCopyVariationAxesErr, frameworkHandle, "CGFontCopyVariationAxes", "10.4")
	registerFunc(&_cGFontCopyVariations, &_cGFontCopyVariationsErr, frameworkHandle, "CGFontCopyVariations", "10.4")
	registerFunc(&_cGFontCreateCopyWithVariations, &_cGFontCreateCopyWithVariationsErr, frameworkHandle, "CGFontCreateCopyWithVariations", "10.4")
	registerFunc(&_cGFontCreatePostScriptEncoding, &_cGFontCreatePostScriptEncodingErr, frameworkHandle, "CGFontCreatePostScriptEncoding", "10.4")
	registerFunc(&_cGFontCreatePostScriptSubset, &_cGFontCreatePostScriptSubsetErr, frameworkHandle, "CGFontCreatePostScriptSubset", "10.4")
	registerFunc(&_cGFontCreateWithDataProvider, &_cGFontCreateWithDataProviderErr, frameworkHandle, "CGFontCreateWithDataProvider", "10.5")
	registerFunc(&_cGFontCreateWithFontName, &_cGFontCreateWithFontNameErr, frameworkHandle, "CGFontCreateWithFontName", "10.5")
	registerFunc(&_cGFontCreateWithPlatformFont, &_cGFontCreateWithPlatformFontErr, frameworkHandle, "CGFontCreateWithPlatformFont", "10.0")
	registerFunc(&_cGFontGetAscent, &_cGFontGetAscentErr, frameworkHandle, "CGFontGetAscent", "10.5")
	registerFunc(&_cGFontGetCapHeight, &_cGFontGetCapHeightErr, frameworkHandle, "CGFontGetCapHeight", "10.5")
	registerFunc(&_cGFontGetDescent, &_cGFontGetDescentErr, frameworkHandle, "CGFontGetDescent", "10.5")
	registerFunc(&_cGFontGetFontBBox, &_cGFontGetFontBBoxErr, frameworkHandle, "CGFontGetFontBBox", "10.5")
	registerFunc(&_cGFontGetGlyphAdvances, &_cGFontGetGlyphAdvancesErr, frameworkHandle, "CGFontGetGlyphAdvances", "10.0")
	registerFunc(&_cGFontGetGlyphBBoxes, &_cGFontGetGlyphBBoxesErr, frameworkHandle, "CGFontGetGlyphBBoxes", "10.5")
	registerFunc(&_cGFontGetGlyphWithGlyphName, &_cGFontGetGlyphWithGlyphNameErr, frameworkHandle, "CGFontGetGlyphWithGlyphName", "10.5")
	registerFunc(&_cGFontGetItalicAngle, &_cGFontGetItalicAngleErr, frameworkHandle, "CGFontGetItalicAngle", "10.5")
	registerFunc(&_cGFontGetLeading, &_cGFontGetLeadingErr, frameworkHandle, "CGFontGetLeading", "10.5")
	registerFunc(&_cGFontGetNumberOfGlyphs, &_cGFontGetNumberOfGlyphsErr, frameworkHandle, "CGFontGetNumberOfGlyphs", "10.0")
	registerFunc(&_cGFontGetStemV, &_cGFontGetStemVErr, frameworkHandle, "CGFontGetStemV", "10.5")
	registerSymbol(&_cGFontGetTypeIDSymbol, &_cGFontGetTypeIDErr, frameworkHandle, "CGFontGetTypeID", "10.2")
	registerFunc(&_cGFontGetUnitsPerEm, &_cGFontGetUnitsPerEmErr, frameworkHandle, "CGFontGetUnitsPerEm", "10.0")
	registerFunc(&_cGFontGetXHeight, &_cGFontGetXHeightErr, frameworkHandle, "CGFontGetXHeight", "10.5")
	registerFunc(&_cGFontRelease, &_cGFontReleaseErr, frameworkHandle, "CGFontRelease", "10.0")
	registerFunc(&_cGFontRetain, &_cGFontRetainErr, frameworkHandle, "CGFontRetain", "10.0")
	registerFunc(&_cGFunctionCreate, &_cGFunctionCreateErr, frameworkHandle, "CGFunctionCreate", "10.2")
	registerSymbol(&_cGFunctionGetTypeIDSymbol, &_cGFunctionGetTypeIDErr, frameworkHandle, "CGFunctionGetTypeID", "10.2")
	registerFunc(&_cGFunctionRelease, &_cGFunctionReleaseErr, frameworkHandle, "CGFunctionRelease", "10.2")
	registerFunc(&_cGFunctionRetain, &_cGFunctionRetainErr, frameworkHandle, "CGFunctionRetain", "10.2")
	registerSymbol(&_cGGetActiveDisplayListSymbol, &_cGGetActiveDisplayListErr, frameworkHandle, "CGGetActiveDisplayList", "10.0")
	registerSymbol(&_cGGetDisplayTransferByFormulaSymbol, &_cGGetDisplayTransferByFormulaErr, frameworkHandle, "CGGetDisplayTransferByFormula", "10.0")
	registerSymbol(&_cGGetDisplayTransferByTableSymbol, &_cGGetDisplayTransferByTableErr, frameworkHandle, "CGGetDisplayTransferByTable", "10.0")
	registerSymbol(&_cGGetDisplaysWithOpenGLDisplayMaskSymbol, &_cGGetDisplaysWithOpenGLDisplayMaskErr, frameworkHandle, "CGGetDisplaysWithOpenGLDisplayMask", "10.0")
	registerFunc(&_cGGetDisplaysWithPoint, &_cGGetDisplaysWithPointErr, frameworkHandle, "CGGetDisplaysWithPoint", "10.0")
	registerFunc(&_cGGetDisplaysWithRect, &_cGGetDisplaysWithRectErr, frameworkHandle, "CGGetDisplaysWithRect", "10.0")
	registerSymbol(&_cGGetEventTapListSymbol, &_cGGetEventTapListErr, frameworkHandle, "CGGetEventTapList", "10.4")
	registerSymbol(&_cGGetLastMouseDeltaSymbol, &_cGGetLastMouseDeltaErr, frameworkHandle, "CGGetLastMouseDelta", "10.0")
	registerSymbol(&_cGGetOnlineDisplayListSymbol, &_cGGetOnlineDisplayListErr, frameworkHandle, "CGGetOnlineDisplayList", "10.2")
	registerFunc(&_cGGradientCreateWithColorComponents, &_cGGradientCreateWithColorComponentsErr, frameworkHandle, "CGGradientCreateWithColorComponents", "10.5")
	registerFunc(&_cGGradientCreateWithColors, &_cGGradientCreateWithColorsErr, frameworkHandle, "CGGradientCreateWithColors", "10.5")
	registerFunc(&_cGGradientCreateWithContentHeadroom, &_cGGradientCreateWithContentHeadroomErr, frameworkHandle, "CGGradientCreateWithContentHeadroom", "26.0")
	registerFunc(&_cGGradientGetContentHeadroom, &_cGGradientGetContentHeadroomErr, frameworkHandle, "CGGradientGetContentHeadroom", "26.0")
	registerSymbol(&_cGGradientGetTypeIDSymbol, &_cGGradientGetTypeIDErr, frameworkHandle, "CGGradientGetTypeID", "10.5")
	registerFunc(&_cGGradientRelease, &_cGGradientReleaseErr, frameworkHandle, "CGGradientRelease", "10.5")
	registerFunc(&_cGGradientRetain, &_cGGradientRetainErr, frameworkHandle, "CGGradientRetain", "10.5")
	registerFunc(&_cGImageCalculateContentAverageLightLevel, &_cGImageCalculateContentAverageLightLevelErr, frameworkHandle, "CGImageCalculateContentAverageLightLevel", "26.0")
	registerFunc(&_cGImageCalculateContentHeadroom, &_cGImageCalculateContentHeadroomErr, frameworkHandle, "CGImageCalculateContentHeadroom", "26.0")
	registerFunc(&_cGImageContainsImageSpecificToneMappingMetadata, &_cGImageContainsImageSpecificToneMappingMetadataErr, frameworkHandle, "CGImageContainsImageSpecificToneMappingMetadata", "15.0")
	registerFunc(&_cGImageCreate, &_cGImageCreateErr, frameworkHandle, "CGImageCreate", "10.0")
	registerFunc(&_cGImageCreateCopy, &_cGImageCreateCopyErr, frameworkHandle, "CGImageCreateCopy", "10.4")
	registerFunc(&_cGImageCreateCopyWithCalculatedHDRStats, &_cGImageCreateCopyWithCalculatedHDRStatsErr, frameworkHandle, "CGImageCreateCopyWithCalculatedHDRStats", "26.0")
	registerFunc(&_cGImageCreateCopyWithColorSpace, &_cGImageCreateCopyWithColorSpaceErr, frameworkHandle, "CGImageCreateCopyWithColorSpace", "10.3")
	registerFunc(&_cGImageCreateCopyWithContentAverageLightLevel, &_cGImageCreateCopyWithContentAverageLightLevelErr, frameworkHandle, "CGImageCreateCopyWithContentAverageLightLevel", "26.0")
	registerFunc(&_cGImageCreateCopyWithContentHeadroom, &_cGImageCreateCopyWithContentHeadroomErr, frameworkHandle, "CGImageCreateCopyWithContentHeadroom", "15.0")
	registerFunc(&_cGImageCreateWithContentHeadroom, &_cGImageCreateWithContentHeadroomErr, frameworkHandle, "CGImageCreateWithContentHeadroom", "15.0")
	registerFunc(&_cGImageCreateWithImageInRect, &_cGImageCreateWithImageInRectErr, frameworkHandle, "CGImageCreateWithImageInRect", "10.4")
	registerFunc(&_cGImageCreateWithJPEGDataProvider, &_cGImageCreateWithJPEGDataProviderErr, frameworkHandle, "CGImageCreateWithJPEGDataProvider", "10.1")
	registerFunc(&_cGImageCreateWithMask, &_cGImageCreateWithMaskErr, frameworkHandle, "CGImageCreateWithMask", "10.4")
	registerFunc(&_cGImageCreateWithMaskingColors, &_cGImageCreateWithMaskingColorsErr, frameworkHandle, "CGImageCreateWithMaskingColors", "10.4")
	registerFunc(&_cGImageCreateWithPNGDataProvider, &_cGImageCreateWithPNGDataProviderErr, frameworkHandle, "CGImageCreateWithPNGDataProvider", "10.2")
	registerFunc(&_cGImageGetAlphaInfo, &_cGImageGetAlphaInfoErr, frameworkHandle, "CGImageGetAlphaInfo", "10.0")
	registerFunc(&_cGImageGetBitmapInfo, &_cGImageGetBitmapInfoErr, frameworkHandle, "CGImageGetBitmapInfo", "10.4")
	registerFunc(&_cGImageGetBitsPerComponent, &_cGImageGetBitsPerComponentErr, frameworkHandle, "CGImageGetBitsPerComponent", "10.0")
	registerFunc(&_cGImageGetBitsPerPixel, &_cGImageGetBitsPerPixelErr, frameworkHandle, "CGImageGetBitsPerPixel", "10.0")
	registerFunc(&_cGImageGetByteOrderInfo, &_cGImageGetByteOrderInfoErr, frameworkHandle, "CGImageGetByteOrderInfo", "10.14")
	registerFunc(&_cGImageGetBytesPerRow, &_cGImageGetBytesPerRowErr, frameworkHandle, "CGImageGetBytesPerRow", "10.0")
	registerFunc(&_cGImageGetColorSpace, &_cGImageGetColorSpaceErr, frameworkHandle, "CGImageGetColorSpace", "10.0")
	registerFunc(&_cGImageGetContentAverageLightLevel, &_cGImageGetContentAverageLightLevelErr, frameworkHandle, "CGImageGetContentAverageLightLevel", "26.0")
	registerFunc(&_cGImageGetContentHeadroom, &_cGImageGetContentHeadroomErr, frameworkHandle, "CGImageGetContentHeadroom", "15.0")
	registerFunc(&_cGImageGetDataProvider, &_cGImageGetDataProviderErr, frameworkHandle, "CGImageGetDataProvider", "10.0")
	registerFunc(&_cGImageGetDecode, &_cGImageGetDecodeErr, frameworkHandle, "CGImageGetDecode", "10.0")
	registerFunc(&_cGImageGetHeight, &_cGImageGetHeightErr, frameworkHandle, "CGImageGetHeight", "10.0")
	registerFunc(&_cGImageGetPixelFormatInfo, &_cGImageGetPixelFormatInfoErr, frameworkHandle, "CGImageGetPixelFormatInfo", "10.14")
	registerFunc(&_cGImageGetRenderingIntent, &_cGImageGetRenderingIntentErr, frameworkHandle, "CGImageGetRenderingIntent", "10.0")
	registerFunc(&_cGImageGetShouldInterpolate, &_cGImageGetShouldInterpolateErr, frameworkHandle, "CGImageGetShouldInterpolate", "10.0")
	registerSymbol(&_cGImageGetTypeIDSymbol, &_cGImageGetTypeIDErr, frameworkHandle, "CGImageGetTypeID", "10.2")
	registerFunc(&_cGImageGetUTType, &_cGImageGetUTTypeErr, frameworkHandle, "CGImageGetUTType", "10.11")
	registerFunc(&_cGImageGetWidth, &_cGImageGetWidthErr, frameworkHandle, "CGImageGetWidth", "10.0")
	registerFunc(&_cGImageIsMask, &_cGImageIsMaskErr, frameworkHandle, "CGImageIsMask", "10.0")
	registerFunc(&_cGImageMaskCreate, &_cGImageMaskCreateErr, frameworkHandle, "CGImageMaskCreate", "10.0")
	registerFunc(&_cGImageRelease, &_cGImageReleaseErr, frameworkHandle, "CGImageRelease", "10.0")
	registerFunc(&_cGImageRetain, &_cGImageRetainErr, frameworkHandle, "CGImageRetain", "10.0")
	registerFunc(&_cGImageShouldToneMap, &_cGImageShouldToneMapErr, frameworkHandle, "CGImageShouldToneMap", "15.0")
	registerFunc(&_cGLayerCreateWithContext, &_cGLayerCreateWithContextErr, frameworkHandle, "CGLayerCreateWithContext", "10.4")
	registerFunc(&_cGLayerGetContext, &_cGLayerGetContextErr, frameworkHandle, "CGLayerGetContext", "10.4")
	registerFunc(&_cGLayerGetSize, &_cGLayerGetSizeErr, frameworkHandle, "CGLayerGetSize", "10.4")
	registerSymbol(&_cGLayerGetTypeIDSymbol, &_cGLayerGetTypeIDErr, frameworkHandle, "CGLayerGetTypeID", "10.4")
	registerFunc(&_cGLayerRelease, &_cGLayerReleaseErr, frameworkHandle, "CGLayerRelease", "10.4")
	registerFunc(&_cGLayerRetain, &_cGLayerRetainErr, frameworkHandle, "CGLayerRetain", "10.4")
	registerSymbol(&_cGMainDisplayIDSymbol, &_cGMainDisplayIDErr, frameworkHandle, "CGMainDisplayID", "10.2")
	registerSymbol(&_cGOpenGLDisplayMaskToDisplayIDSymbol, &_cGOpenGLDisplayMaskToDisplayIDErr, frameworkHandle, "CGOpenGLDisplayMaskToDisplayID", "10.2")
	registerFunc(&_cGPDFArrayApplyBlock, &_cGPDFArrayApplyBlockErr, frameworkHandle, "CGPDFArrayApplyBlock", "10.14")
	registerFunc(&_cGPDFArrayGetArray, &_cGPDFArrayGetArrayErr, frameworkHandle, "CGPDFArrayGetArray", "10.3")
	registerFunc(&_cGPDFArrayGetBoolean, &_cGPDFArrayGetBooleanErr, frameworkHandle, "CGPDFArrayGetBoolean", "10.3")
	registerFunc(&_cGPDFArrayGetCount, &_cGPDFArrayGetCountErr, frameworkHandle, "CGPDFArrayGetCount", "10.3")
	registerFunc(&_cGPDFArrayGetDictionary, &_cGPDFArrayGetDictionaryErr, frameworkHandle, "CGPDFArrayGetDictionary", "10.3")
	registerFunc(&_cGPDFArrayGetInteger, &_cGPDFArrayGetIntegerErr, frameworkHandle, "CGPDFArrayGetInteger", "10.3")
	registerFunc(&_cGPDFArrayGetName, &_cGPDFArrayGetNameErr, frameworkHandle, "CGPDFArrayGetName", "10.3")
	registerFunc(&_cGPDFArrayGetNull, &_cGPDFArrayGetNullErr, frameworkHandle, "CGPDFArrayGetNull", "10.3")
	registerFunc(&_cGPDFArrayGetNumber, &_cGPDFArrayGetNumberErr, frameworkHandle, "CGPDFArrayGetNumber", "10.3")
	registerFunc(&_cGPDFArrayGetObject, &_cGPDFArrayGetObjectErr, frameworkHandle, "CGPDFArrayGetObject", "10.3")
	registerFunc(&_cGPDFArrayGetStream, &_cGPDFArrayGetStreamErr, frameworkHandle, "CGPDFArrayGetStream", "10.3")
	registerFunc(&_cGPDFArrayGetString, &_cGPDFArrayGetStringErr, frameworkHandle, "CGPDFArrayGetString", "10.3")
	registerFunc(&_cGPDFContentStreamCreateWithPage, &_cGPDFContentStreamCreateWithPageErr, frameworkHandle, "CGPDFContentStreamCreateWithPage", "10.4")
	registerFunc(&_cGPDFContentStreamCreateWithStream, &_cGPDFContentStreamCreateWithStreamErr, frameworkHandle, "CGPDFContentStreamCreateWithStream", "10.4")
	registerFunc(&_cGPDFContentStreamGetResource, &_cGPDFContentStreamGetResourceErr, frameworkHandle, "CGPDFContentStreamGetResource", "10.4")
	registerFunc(&_cGPDFContentStreamGetStreams, &_cGPDFContentStreamGetStreamsErr, frameworkHandle, "CGPDFContentStreamGetStreams", "10.4")
	registerFunc(&_cGPDFContentStreamRelease, &_cGPDFContentStreamReleaseErr, frameworkHandle, "CGPDFContentStreamRelease", "10.4")
	registerFunc(&_cGPDFContentStreamRetain, &_cGPDFContentStreamRetainErr, frameworkHandle, "CGPDFContentStreamRetain", "10.4")
	registerFunc(&_cGPDFContextAddDestinationAtPoint, &_cGPDFContextAddDestinationAtPointErr, frameworkHandle, "CGPDFContextAddDestinationAtPoint", "10.4")
	registerFunc(&_cGPDFContextAddDocumentMetadata, &_cGPDFContextAddDocumentMetadataErr, frameworkHandle, "CGPDFContextAddDocumentMetadata", "10.7")
	registerFunc(&_cGPDFContextBeginPage, &_cGPDFContextBeginPageErr, frameworkHandle, "CGPDFContextBeginPage", "10.4")
	registerFunc(&_cGPDFContextBeginTag, &_cGPDFContextBeginTagErr, frameworkHandle, "CGPDFContextBeginTag", "10.15")
	registerFunc(&_cGPDFContextClose, &_cGPDFContextCloseErr, frameworkHandle, "CGPDFContextClose", "10.5")
	registerFunc(&_cGPDFContextCreate, &_cGPDFContextCreateErr, frameworkHandle, "CGPDFContextCreate", "10.0")
	registerFunc(&_cGPDFContextCreateWithURL, &_cGPDFContextCreateWithURLErr, frameworkHandle, "CGPDFContextCreateWithURL", "10.0")
	registerFunc(&_cGPDFContextEndPage, &_cGPDFContextEndPageErr, frameworkHandle, "CGPDFContextEndPage", "10.4")
	registerFunc(&_cGPDFContextEndTag, &_cGPDFContextEndTagErr, frameworkHandle, "CGPDFContextEndTag", "10.15")
	registerFunc(&_cGPDFContextSetDestinationForRect, &_cGPDFContextSetDestinationForRectErr, frameworkHandle, "CGPDFContextSetDestinationForRect", "10.4")
	registerFunc(&_cGPDFContextSetIDTree, &_cGPDFContextSetIDTreeErr, frameworkHandle, "CGPDFContextSetIDTree", "")
	registerFunc(&_cGPDFContextSetOutline, &_cGPDFContextSetOutlineErr, frameworkHandle, "CGPDFContextSetOutline", "10.13")
	registerFunc(&_cGPDFContextSetPageTagStructureTree, &_cGPDFContextSetPageTagStructureTreeErr, frameworkHandle, "CGPDFContextSetPageTagStructureTree", "")
	registerFunc(&_cGPDFContextSetParentTree, &_cGPDFContextSetParentTreeErr, frameworkHandle, "CGPDFContextSetParentTree", "")
	registerFunc(&_cGPDFContextSetURLForRect, &_cGPDFContextSetURLForRectErr, frameworkHandle, "CGPDFContextSetURLForRect", "10.4")
	registerFunc(&_cGPDFDictionaryApplyBlock, &_cGPDFDictionaryApplyBlockErr, frameworkHandle, "CGPDFDictionaryApplyBlock", "10.14")
	registerFunc(&_cGPDFDictionaryApplyFunction, &_cGPDFDictionaryApplyFunctionErr, frameworkHandle, "CGPDFDictionaryApplyFunction", "10.3")
	registerFunc(&_cGPDFDictionaryGetArray, &_cGPDFDictionaryGetArrayErr, frameworkHandle, "CGPDFDictionaryGetArray", "10.3")
	registerFunc(&_cGPDFDictionaryGetBoolean, &_cGPDFDictionaryGetBooleanErr, frameworkHandle, "CGPDFDictionaryGetBoolean", "10.3")
	registerFunc(&_cGPDFDictionaryGetCount, &_cGPDFDictionaryGetCountErr, frameworkHandle, "CGPDFDictionaryGetCount", "10.3")
	registerFunc(&_cGPDFDictionaryGetDictionary, &_cGPDFDictionaryGetDictionaryErr, frameworkHandle, "CGPDFDictionaryGetDictionary", "10.3")
	registerFunc(&_cGPDFDictionaryGetInteger, &_cGPDFDictionaryGetIntegerErr, frameworkHandle, "CGPDFDictionaryGetInteger", "10.3")
	registerFunc(&_cGPDFDictionaryGetName, &_cGPDFDictionaryGetNameErr, frameworkHandle, "CGPDFDictionaryGetName", "10.3")
	registerFunc(&_cGPDFDictionaryGetNumber, &_cGPDFDictionaryGetNumberErr, frameworkHandle, "CGPDFDictionaryGetNumber", "10.3")
	registerFunc(&_cGPDFDictionaryGetObject, &_cGPDFDictionaryGetObjectErr, frameworkHandle, "CGPDFDictionaryGetObject", "10.3")
	registerFunc(&_cGPDFDictionaryGetStream, &_cGPDFDictionaryGetStreamErr, frameworkHandle, "CGPDFDictionaryGetStream", "10.3")
	registerFunc(&_cGPDFDictionaryGetString, &_cGPDFDictionaryGetStringErr, frameworkHandle, "CGPDFDictionaryGetString", "10.3")
	registerFunc(&_cGPDFDocumentAllowsCopying, &_cGPDFDocumentAllowsCopyingErr, frameworkHandle, "CGPDFDocumentAllowsCopying", "10.2")
	registerFunc(&_cGPDFDocumentAllowsPrinting, &_cGPDFDocumentAllowsPrintingErr, frameworkHandle, "CGPDFDocumentAllowsPrinting", "10.2")
	registerFunc(&_cGPDFDocumentCreateWithProvider, &_cGPDFDocumentCreateWithProviderErr, frameworkHandle, "CGPDFDocumentCreateWithProvider", "10.0")
	registerFunc(&_cGPDFDocumentCreateWithURL, &_cGPDFDocumentCreateWithURLErr, frameworkHandle, "CGPDFDocumentCreateWithURL", "10.0")
	registerFunc(&_cGPDFDocumentGetAccessPermissions, &_cGPDFDocumentGetAccessPermissionsErr, frameworkHandle, "CGPDFDocumentGetAccessPermissions", "10.13")
	registerFunc(&_cGPDFDocumentGetArtBox, &_cGPDFDocumentGetArtBoxErr, frameworkHandle, "CGPDFDocumentGetArtBox", "10.0")
	registerFunc(&_cGPDFDocumentGetBleedBox, &_cGPDFDocumentGetBleedBoxErr, frameworkHandle, "CGPDFDocumentGetBleedBox", "10.0")
	registerFunc(&_cGPDFDocumentGetCatalog, &_cGPDFDocumentGetCatalogErr, frameworkHandle, "CGPDFDocumentGetCatalog", "10.3")
	registerFunc(&_cGPDFDocumentGetCropBox, &_cGPDFDocumentGetCropBoxErr, frameworkHandle, "CGPDFDocumentGetCropBox", "10.0")
	registerFunc(&_cGPDFDocumentGetID, &_cGPDFDocumentGetIDErr, frameworkHandle, "CGPDFDocumentGetID", "10.4")
	registerFunc(&_cGPDFDocumentGetInfo, &_cGPDFDocumentGetInfoErr, frameworkHandle, "CGPDFDocumentGetInfo", "10.4")
	registerFunc(&_cGPDFDocumentGetMediaBox, &_cGPDFDocumentGetMediaBoxErr, frameworkHandle, "CGPDFDocumentGetMediaBox", "10.0")
	registerFunc(&_cGPDFDocumentGetNumberOfPages, &_cGPDFDocumentGetNumberOfPagesErr, frameworkHandle, "CGPDFDocumentGetNumberOfPages", "10.0")
	registerFunc(&_cGPDFDocumentGetOutline, &_cGPDFDocumentGetOutlineErr, frameworkHandle, "CGPDFDocumentGetOutline", "10.13")
	registerFunc(&_cGPDFDocumentGetPage, &_cGPDFDocumentGetPageErr, frameworkHandle, "CGPDFDocumentGetPage", "10.3")
	registerFunc(&_cGPDFDocumentGetRotationAngle, &_cGPDFDocumentGetRotationAngleErr, frameworkHandle, "CGPDFDocumentGetRotationAngle", "10.0")
	registerFunc(&_cGPDFDocumentGetTrimBox, &_cGPDFDocumentGetTrimBoxErr, frameworkHandle, "CGPDFDocumentGetTrimBox", "10.0")
	registerSymbol(&_cGPDFDocumentGetTypeIDSymbol, &_cGPDFDocumentGetTypeIDErr, frameworkHandle, "CGPDFDocumentGetTypeID", "10.2")
	registerFunc(&_cGPDFDocumentGetVersion, &_cGPDFDocumentGetVersionErr, frameworkHandle, "CGPDFDocumentGetVersion", "10.3")
	registerFunc(&_cGPDFDocumentIsEncrypted, &_cGPDFDocumentIsEncryptedErr, frameworkHandle, "CGPDFDocumentIsEncrypted", "10.2")
	registerFunc(&_cGPDFDocumentIsUnlocked, &_cGPDFDocumentIsUnlockedErr, frameworkHandle, "CGPDFDocumentIsUnlocked", "10.2")
	registerFunc(&_cGPDFDocumentRelease, &_cGPDFDocumentReleaseErr, frameworkHandle, "CGPDFDocumentRelease", "10.0")
	registerFunc(&_cGPDFDocumentRetain, &_cGPDFDocumentRetainErr, frameworkHandle, "CGPDFDocumentRetain", "10.0")
	registerFunc(&_cGPDFDocumentUnlockWithPassword, &_cGPDFDocumentUnlockWithPasswordErr, frameworkHandle, "CGPDFDocumentUnlockWithPassword", "10.2")
	registerFunc(&_cGPDFObjectGetType, &_cGPDFObjectGetTypeErr, frameworkHandle, "CGPDFObjectGetType", "10.3")
	registerFunc(&_cGPDFObjectGetValue, &_cGPDFObjectGetValueErr, frameworkHandle, "CGPDFObjectGetValue", "10.3")
	registerFunc(&_cGPDFOperatorTableCreate, &_cGPDFOperatorTableCreateErr, frameworkHandle, "CGPDFOperatorTableCreate", "10.4")
	registerFunc(&_cGPDFOperatorTableRelease, &_cGPDFOperatorTableReleaseErr, frameworkHandle, "CGPDFOperatorTableRelease", "10.4")
	registerFunc(&_cGPDFOperatorTableRetain, &_cGPDFOperatorTableRetainErr, frameworkHandle, "CGPDFOperatorTableRetain", "10.4")
	registerFunc(&_cGPDFOperatorTableSetCallback, &_cGPDFOperatorTableSetCallbackErr, frameworkHandle, "CGPDFOperatorTableSetCallback", "10.4")
	registerFunc(&_cGPDFPageGetBoxRect, &_cGPDFPageGetBoxRectErr, frameworkHandle, "CGPDFPageGetBoxRect", "10.3")
	registerFunc(&_cGPDFPageGetDictionary, &_cGPDFPageGetDictionaryErr, frameworkHandle, "CGPDFPageGetDictionary", "10.3")
	registerFunc(&_cGPDFPageGetDocument, &_cGPDFPageGetDocumentErr, frameworkHandle, "CGPDFPageGetDocument", "10.3")
	registerFunc(&_cGPDFPageGetDrawingTransform, &_cGPDFPageGetDrawingTransformErr, frameworkHandle, "CGPDFPageGetDrawingTransform", "10.3")
	registerFunc(&_cGPDFPageGetPageNumber, &_cGPDFPageGetPageNumberErr, frameworkHandle, "CGPDFPageGetPageNumber", "10.3")
	registerFunc(&_cGPDFPageGetRotationAngle, &_cGPDFPageGetRotationAngleErr, frameworkHandle, "CGPDFPageGetRotationAngle", "10.3")
	registerSymbol(&_cGPDFPageGetTypeIDSymbol, &_cGPDFPageGetTypeIDErr, frameworkHandle, "CGPDFPageGetTypeID", "10.3")
	registerFunc(&_cGPDFPageRelease, &_cGPDFPageReleaseErr, frameworkHandle, "CGPDFPageRelease", "10.3")
	registerFunc(&_cGPDFPageRetain, &_cGPDFPageRetainErr, frameworkHandle, "CGPDFPageRetain", "10.3")
	registerFunc(&_cGPDFScannerCreate, &_cGPDFScannerCreateErr, frameworkHandle, "CGPDFScannerCreate", "10.4")
	registerFunc(&_cGPDFScannerGetContentStream, &_cGPDFScannerGetContentStreamErr, frameworkHandle, "CGPDFScannerGetContentStream", "10.4")
	registerFunc(&_cGPDFScannerPopArray, &_cGPDFScannerPopArrayErr, frameworkHandle, "CGPDFScannerPopArray", "10.4")
	registerFunc(&_cGPDFScannerPopBoolean, &_cGPDFScannerPopBooleanErr, frameworkHandle, "CGPDFScannerPopBoolean", "10.4")
	registerFunc(&_cGPDFScannerPopDictionary, &_cGPDFScannerPopDictionaryErr, frameworkHandle, "CGPDFScannerPopDictionary", "10.4")
	registerFunc(&_cGPDFScannerPopInteger, &_cGPDFScannerPopIntegerErr, frameworkHandle, "CGPDFScannerPopInteger", "10.4")
	registerFunc(&_cGPDFScannerPopName, &_cGPDFScannerPopNameErr, frameworkHandle, "CGPDFScannerPopName", "10.4")
	registerFunc(&_cGPDFScannerPopNumber, &_cGPDFScannerPopNumberErr, frameworkHandle, "CGPDFScannerPopNumber", "10.4")
	registerFunc(&_cGPDFScannerPopObject, &_cGPDFScannerPopObjectErr, frameworkHandle, "CGPDFScannerPopObject", "10.4")
	registerFunc(&_cGPDFScannerPopStream, &_cGPDFScannerPopStreamErr, frameworkHandle, "CGPDFScannerPopStream", "10.4")
	registerFunc(&_cGPDFScannerPopString, &_cGPDFScannerPopStringErr, frameworkHandle, "CGPDFScannerPopString", "10.4")
	registerFunc(&_cGPDFScannerRelease, &_cGPDFScannerReleaseErr, frameworkHandle, "CGPDFScannerRelease", "10.4")
	registerFunc(&_cGPDFScannerRetain, &_cGPDFScannerRetainErr, frameworkHandle, "CGPDFScannerRetain", "10.4")
	registerFunc(&_cGPDFScannerScan, &_cGPDFScannerScanErr, frameworkHandle, "CGPDFScannerScan", "10.4")
	registerFunc(&_cGPDFScannerStop, &_cGPDFScannerStopErr, frameworkHandle, "CGPDFScannerStop", "")
	registerFunc(&_cGPDFStreamCopyData, &_cGPDFStreamCopyDataErr, frameworkHandle, "CGPDFStreamCopyData", "10.3")
	registerFunc(&_cGPDFStreamGetDictionary, &_cGPDFStreamGetDictionaryErr, frameworkHandle, "CGPDFStreamGetDictionary", "10.3")
	registerFunc(&_cGPDFStringCopyDate, &_cGPDFStringCopyDateErr, frameworkHandle, "CGPDFStringCopyDate", "10.4")
	registerFunc(&_cGPDFStringCopyTextString, &_cGPDFStringCopyTextStringErr, frameworkHandle, "CGPDFStringCopyTextString", "10.3")
	registerFunc(&_cGPDFStringGetBytePtr, &_cGPDFStringGetBytePtrErr, frameworkHandle, "CGPDFStringGetBytePtr", "10.3")
	registerFunc(&_cGPDFStringGetLength, &_cGPDFStringGetLengthErr, frameworkHandle, "CGPDFStringGetLength", "10.3")
	registerSymbol(&_cGPDFTagTypeGetNameSymbol, &_cGPDFTagTypeGetNameErr, frameworkHandle, "CGPDFTagTypeGetName", "10.15")
	registerFunc(&_cGPSConverterAbort, &_cGPSConverterAbortErr, frameworkHandle, "CGPSConverterAbort", "10.3")
	registerFunc(&_cGPSConverterConvert, &_cGPSConverterConvertErr, frameworkHandle, "CGPSConverterConvert", "10.3")
	registerFunc(&_cGPSConverterCreate, &_cGPSConverterCreateErr, frameworkHandle, "CGPSConverterCreate", "10.3")
	registerSymbol(&_cGPSConverterGetTypeIDSymbol, &_cGPSConverterGetTypeIDErr, frameworkHandle, "CGPSConverterGetTypeID", "10.3")
	registerFunc(&_cGPSConverterIsConverting, &_cGPSConverterIsConvertingErr, frameworkHandle, "CGPSConverterIsConverting", "10.3")
	registerFunc(&_cGPathAddArc, &_cGPathAddArcErr, frameworkHandle, "CGPathAddArc", "10.2")
	registerFunc(&_cGPathAddArcToPoint, &_cGPathAddArcToPointErr, frameworkHandle, "CGPathAddArcToPoint", "10.2")
	registerFunc(&_cGPathAddCurveToPoint, &_cGPathAddCurveToPointErr, frameworkHandle, "CGPathAddCurveToPoint", "10.2")
	registerFunc(&_cGPathAddEllipseInRect, &_cGPathAddEllipseInRectErr, frameworkHandle, "CGPathAddEllipseInRect", "10.4")
	registerFunc(&_cGPathAddLineToPoint, &_cGPathAddLineToPointErr, frameworkHandle, "CGPathAddLineToPoint", "10.2")
	registerFunc(&_cGPathAddLines, &_cGPathAddLinesErr, frameworkHandle, "CGPathAddLines", "10.2")
	registerFunc(&_cGPathAddPath, &_cGPathAddPathErr, frameworkHandle, "CGPathAddPath", "10.2")
	registerFunc(&_cGPathAddQuadCurveToPoint, &_cGPathAddQuadCurveToPointErr, frameworkHandle, "CGPathAddQuadCurveToPoint", "10.2")
	registerFunc(&_cGPathAddRect, &_cGPathAddRectErr, frameworkHandle, "CGPathAddRect", "10.2")
	registerFunc(&_cGPathAddRects, &_cGPathAddRectsErr, frameworkHandle, "CGPathAddRects", "10.2")
	registerFunc(&_cGPathAddRelativeArc, &_cGPathAddRelativeArcErr, frameworkHandle, "CGPathAddRelativeArc", "10.7")
	registerFunc(&_cGPathAddRoundedRect, &_cGPathAddRoundedRectErr, frameworkHandle, "CGPathAddRoundedRect", "10.9")
	registerFunc(&_cGPathApply, &_cGPathApplyErr, frameworkHandle, "CGPathApply", "10.2")
	registerFunc(&_cGPathApplyWithBlock, &_cGPathApplyWithBlockErr, frameworkHandle, "CGPathApplyWithBlock", "10.13")
	registerFunc(&_cGPathCloseSubpath, &_cGPathCloseSubpathErr, frameworkHandle, "CGPathCloseSubpath", "10.2")
	registerFunc(&_cGPathContainsPoint, &_cGPathContainsPointErr, frameworkHandle, "CGPathContainsPoint", "10.4")
	registerSymbol(&_cGPathCreateCopySymbol, &_cGPathCreateCopyErr, frameworkHandle, "CGPathCreateCopy", "10.2")
	registerSymbol(&_cGPathCreateCopyByDashingPathSymbol, &_cGPathCreateCopyByDashingPathErr, frameworkHandle, "CGPathCreateCopyByDashingPath", "10.7")
	registerSymbol(&_cGPathCreateCopyByFlatteningSymbol, &_cGPathCreateCopyByFlatteningErr, frameworkHandle, "CGPathCreateCopyByFlattening", "13.0")
	registerSymbol(&_cGPathCreateCopyByIntersectingPathSymbol, &_cGPathCreateCopyByIntersectingPathErr, frameworkHandle, "CGPathCreateCopyByIntersectingPath", "13.0")
	registerSymbol(&_cGPathCreateCopyByNormalizingSymbol, &_cGPathCreateCopyByNormalizingErr, frameworkHandle, "CGPathCreateCopyByNormalizing", "13.0")
	registerSymbol(&_cGPathCreateCopyByStrokingPathSymbol, &_cGPathCreateCopyByStrokingPathErr, frameworkHandle, "CGPathCreateCopyByStrokingPath", "10.7")
	registerSymbol(&_cGPathCreateCopyBySubtractingPathSymbol, &_cGPathCreateCopyBySubtractingPathErr, frameworkHandle, "CGPathCreateCopyBySubtractingPath", "13.0")
	registerSymbol(&_cGPathCreateCopyBySymmetricDifferenceOfPathSymbol, &_cGPathCreateCopyBySymmetricDifferenceOfPathErr, frameworkHandle, "CGPathCreateCopyBySymmetricDifferenceOfPath", "13.0")
	registerSymbol(&_cGPathCreateCopyByTransformingPathSymbol, &_cGPathCreateCopyByTransformingPathErr, frameworkHandle, "CGPathCreateCopyByTransformingPath", "10.7")
	registerSymbol(&_cGPathCreateCopyByUnioningPathSymbol, &_cGPathCreateCopyByUnioningPathErr, frameworkHandle, "CGPathCreateCopyByUnioningPath", "13.0")
	registerSymbol(&_cGPathCreateCopyOfLineByIntersectingPathSymbol, &_cGPathCreateCopyOfLineByIntersectingPathErr, frameworkHandle, "CGPathCreateCopyOfLineByIntersectingPath", "13.0")
	registerSymbol(&_cGPathCreateCopyOfLineBySubtractingPathSymbol, &_cGPathCreateCopyOfLineBySubtractingPathErr, frameworkHandle, "CGPathCreateCopyOfLineBySubtractingPath", "13.0")
	registerFunc(&_cGPathCreateMutable, &_cGPathCreateMutableErr, frameworkHandle, "CGPathCreateMutable", "10.2")
	registerFunc(&_cGPathCreateMutableCopy, &_cGPathCreateMutableCopyErr, frameworkHandle, "CGPathCreateMutableCopy", "10.2")
	registerFunc(&_cGPathCreateMutableCopyByTransformingPath, &_cGPathCreateMutableCopyByTransformingPathErr, frameworkHandle, "CGPathCreateMutableCopyByTransformingPath", "10.7")
	registerSymbol(&_cGPathCreateSeparateComponentsSymbol, &_cGPathCreateSeparateComponentsErr, frameworkHandle, "CGPathCreateSeparateComponents", "13.0")
	registerFunc(&_cGPathCreateWithEllipseInRect, &_cGPathCreateWithEllipseInRectErr, frameworkHandle, "CGPathCreateWithEllipseInRect", "10.7")
	registerFunc(&_cGPathCreateWithRect, &_cGPathCreateWithRectErr, frameworkHandle, "CGPathCreateWithRect", "10.5")
	registerFunc(&_cGPathCreateWithRoundedRect, &_cGPathCreateWithRoundedRectErr, frameworkHandle, "CGPathCreateWithRoundedRect", "10.9")
	registerSymbol(&_cGPathEqualToPathSymbol, &_cGPathEqualToPathErr, frameworkHandle, "CGPathEqualToPath", "10.2")
	registerFunc(&_cGPathGetBoundingBox, &_cGPathGetBoundingBoxErr, frameworkHandle, "CGPathGetBoundingBox", "10.2")
	registerFunc(&_cGPathGetCurrentPoint, &_cGPathGetCurrentPointErr, frameworkHandle, "CGPathGetCurrentPoint", "10.2")
	registerFunc(&_cGPathGetPathBoundingBox, &_cGPathGetPathBoundingBoxErr, frameworkHandle, "CGPathGetPathBoundingBox", "10.6")
	registerSymbol(&_cGPathGetTypeIDSymbol, &_cGPathGetTypeIDErr, frameworkHandle, "CGPathGetTypeID", "10.2")
	registerSymbol(&_cGPathIntersectsPathSymbol, &_cGPathIntersectsPathErr, frameworkHandle, "CGPathIntersectsPath", "13.0")
	registerSymbol(&_cGPathIsEmptySymbol, &_cGPathIsEmptyErr, frameworkHandle, "CGPathIsEmpty", "10.2")
	registerSymbol(&_cGPathIsRectSymbol, &_cGPathIsRectErr, frameworkHandle, "CGPathIsRect", "10.2")
	registerFunc(&_cGPathMoveToPoint, &_cGPathMoveToPointErr, frameworkHandle, "CGPathMoveToPoint", "10.2")
	registerSymbol(&_cGPathReleaseSymbol, &_cGPathReleaseErr, frameworkHandle, "CGPathRelease", "10.2")
	registerSymbol(&_cGPathRetainSymbol, &_cGPathRetainErr, frameworkHandle, "CGPathRetain", "10.2")
	registerFunc(&_cGPatternCreate, &_cGPatternCreateErr, frameworkHandle, "CGPatternCreate", "10.0")
	registerSymbol(&_cGPatternGetTypeIDSymbol, &_cGPatternGetTypeIDErr, frameworkHandle, "CGPatternGetTypeID", "10.2")
	registerFunc(&_cGPatternRelease, &_cGPatternReleaseErr, frameworkHandle, "CGPatternRelease", "10.0")
	registerFunc(&_cGPatternRetain, &_cGPatternRetainErr, frameworkHandle, "CGPatternRetain", "10.0")
	registerFunc(&_cGPointApplyAffineTransform, &_cGPointApplyAffineTransformErr, frameworkHandle, "CGPointApplyAffineTransform", "10.0")
	registerFunc(&_cGPointCreateDictionaryRepresentation, &_cGPointCreateDictionaryRepresentationErr, frameworkHandle, "CGPointCreateDictionaryRepresentation", "10.5")
	registerFunc(&_cGPointEqualToPoint, &_cGPointEqualToPointErr, frameworkHandle, "CGPointEqualToPoint", "10.0")
	registerSymbol(&_cGPointMakeWithDictionaryRepresentationSymbol, &_cGPointMakeWithDictionaryRepresentationErr, frameworkHandle, "CGPointMakeWithDictionaryRepresentation", "10.5")
	registerFunc(&_cGPostMouseEvent, &_cGPostMouseEventErr, frameworkHandle, "CGPostMouseEvent", "10.0")
	registerSymbol(&_cGPostScrollWheelEventSymbol, &_cGPostScrollWheelEventErr, frameworkHandle, "CGPostScrollWheelEvent", "10.0")
	registerSymbol(&_cGPreflightListenEventAccessSymbol, &_cGPreflightListenEventAccessErr, frameworkHandle, "CGPreflightListenEventAccess", "10.15")
	registerSymbol(&_cGPreflightPostEventAccessSymbol, &_cGPreflightPostEventAccessErr, frameworkHandle, "CGPreflightPostEventAccess", "10.15")
	registerSymbol(&_cGPreflightScreenCaptureAccessSymbol, &_cGPreflightScreenCaptureAccessErr, frameworkHandle, "CGPreflightScreenCaptureAccess", "10.15")
	registerFunc(&_cGRectApplyAffineTransform, &_cGRectApplyAffineTransformErr, frameworkHandle, "CGRectApplyAffineTransform", "10.4")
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
	registerSymbol(&_cGRectMakeWithDictionaryRepresentationSymbol, &_cGRectMakeWithDictionaryRepresentationErr, frameworkHandle, "CGRectMakeWithDictionaryRepresentation", "10.5")
	registerFunc(&_cGRectOffset, &_cGRectOffsetErr, frameworkHandle, "CGRectOffset", "10.0")
	registerFunc(&_cGRectStandardize, &_cGRectStandardizeErr, frameworkHandle, "CGRectStandardize", "10.0")
	registerFunc(&_cGRectUnion, &_cGRectUnionErr, frameworkHandle, "CGRectUnion", "10.0")
	registerSymbol(&_cGReleaseAllDisplaysSymbol, &_cGReleaseAllDisplaysErr, frameworkHandle, "CGReleaseAllDisplays", "10.0")
	registerSymbol(&_cGReleaseDisplayFadeReservationSymbol, &_cGReleaseDisplayFadeReservationErr, frameworkHandle, "CGReleaseDisplayFadeReservation", "10.2")
	registerFunc(&_cGRenderingBufferLockBytePtr, &_cGRenderingBufferLockBytePtrErr, frameworkHandle, "CGRenderingBufferLockBytePtr", "26.0")
	registerFunc(&_cGRenderingBufferProviderCreate, &_cGRenderingBufferProviderCreateErr, frameworkHandle, "CGRenderingBufferProviderCreate", "26.0")
	registerFunc(&_cGRenderingBufferProviderCreateWithCFData, &_cGRenderingBufferProviderCreateWithCFDataErr, frameworkHandle, "CGRenderingBufferProviderCreateWithCFData", "26.0")
	registerFunc(&_cGRenderingBufferProviderGetSize, &_cGRenderingBufferProviderGetSizeErr, frameworkHandle, "CGRenderingBufferProviderGetSize", "26.0")
	registerSymbol(&_cGRenderingBufferProviderGetTypeIDSymbol, &_cGRenderingBufferProviderGetTypeIDErr, frameworkHandle, "CGRenderingBufferProviderGetTypeID", "26.0")
	registerFunc(&_cGRenderingBufferUnlockBytePtr, &_cGRenderingBufferUnlockBytePtrErr, frameworkHandle, "CGRenderingBufferUnlockBytePtr", "26.0")
	registerSymbol(&_cGRequestListenEventAccessSymbol, &_cGRequestListenEventAccessErr, frameworkHandle, "CGRequestListenEventAccess", "10.15")
	registerSymbol(&_cGRequestPostEventAccessSymbol, &_cGRequestPostEventAccessErr, frameworkHandle, "CGRequestPostEventAccess", "10.15")
	registerSymbol(&_cGRequestScreenCaptureAccessSymbol, &_cGRequestScreenCaptureAccessErr, frameworkHandle, "CGRequestScreenCaptureAccess", "10.15")
	registerSymbol(&_cGRestorePermanentDisplayConfigurationSymbol, &_cGRestorePermanentDisplayConfigurationErr, frameworkHandle, "CGRestorePermanentDisplayConfiguration", "10.2")
	registerSymbol(&_cGSessionCopyCurrentDictionarySymbol, &_cGSessionCopyCurrentDictionaryErr, frameworkHandle, "CGSessionCopyCurrentDictionary", "10.3")
	registerFunc(&_cGSetDisplayTransferByByteTable, &_cGSetDisplayTransferByByteTableErr, frameworkHandle, "CGSetDisplayTransferByByteTable", "10.0")
	registerFunc(&_cGSetDisplayTransferByFormula, &_cGSetDisplayTransferByFormulaErr, frameworkHandle, "CGSetDisplayTransferByFormula", "10.0")
	registerSymbol(&_cGSetDisplayTransferByTableSymbol, &_cGSetDisplayTransferByTableErr, frameworkHandle, "CGSetDisplayTransferByTable", "10.0")
	registerFunc(&_cGShadingCreateAxial, &_cGShadingCreateAxialErr, frameworkHandle, "CGShadingCreateAxial", "10.2")
	registerFunc(&_cGShadingCreateAxialWithContentHeadroom, &_cGShadingCreateAxialWithContentHeadroomErr, frameworkHandle, "CGShadingCreateAxialWithContentHeadroom", "26.0")
	registerFunc(&_cGShadingCreateRadial, &_cGShadingCreateRadialErr, frameworkHandle, "CGShadingCreateRadial", "10.2")
	registerFunc(&_cGShadingCreateRadialWithContentHeadroom, &_cGShadingCreateRadialWithContentHeadroomErr, frameworkHandle, "CGShadingCreateRadialWithContentHeadroom", "26.0")
	registerFunc(&_cGShadingGetContentHeadroom, &_cGShadingGetContentHeadroomErr, frameworkHandle, "CGShadingGetContentHeadroom", "26.0")
	registerSymbol(&_cGShadingGetTypeIDSymbol, &_cGShadingGetTypeIDErr, frameworkHandle, "CGShadingGetTypeID", "10.2")
	registerFunc(&_cGShadingRelease, &_cGShadingReleaseErr, frameworkHandle, "CGShadingRelease", "10.2")
	registerFunc(&_cGShadingRetain, &_cGShadingRetainErr, frameworkHandle, "CGShadingRetain", "10.2")
	registerSymbol(&_cGShieldingWindowIDSymbol, &_cGShieldingWindowIDErr, frameworkHandle, "CGShieldingWindowID", "10.0")
	registerSymbol(&_cGShieldingWindowLevelSymbol, &_cGShieldingWindowLevelErr, frameworkHandle, "CGShieldingWindowLevel", "10.0")
	registerFunc(&_cGSizeApplyAffineTransform, &_cGSizeApplyAffineTransformErr, frameworkHandle, "CGSizeApplyAffineTransform", "10.0")
	registerFunc(&_cGSizeCreateDictionaryRepresentation, &_cGSizeCreateDictionaryRepresentationErr, frameworkHandle, "CGSizeCreateDictionaryRepresentation", "10.5")
	registerFunc(&_cGSizeEqualToSize, &_cGSizeEqualToSizeErr, frameworkHandle, "CGSizeEqualToSize", "10.0")
	registerSymbol(&_cGSizeMakeWithDictionaryRepresentationSymbol, &_cGSizeMakeWithDictionaryRepresentationErr, frameworkHandle, "CGSizeMakeWithDictionaryRepresentation", "10.5")
	registerFunc(&_cGWarpMouseCursorPosition, &_cGWarpMouseCursorPositionErr, frameworkHandle, "CGWarpMouseCursorPosition", "10.0")
	registerSymbol(&_cGWindowLevelForKeySymbol, &_cGWindowLevelForKeyErr, frameworkHandle, "CGWindowLevelForKey", "10.0")
	registerSymbol(&_cGWindowListCopyWindowInfoSymbol, &_cGWindowListCopyWindowInfoErr, frameworkHandle, "CGWindowListCopyWindowInfo", "10.5")
	registerSymbol(&_cGWindowListCreateSymbol, &_cGWindowListCreateErr, frameworkHandle, "CGWindowListCreate", "10.5")
	registerSymbol(&_cGWindowListCreateDescriptionFromArraySymbol, &_cGWindowListCreateDescriptionFromArrayErr, frameworkHandle, "CGWindowListCreateDescriptionFromArray", "10.5")
	registerFunc(&_cGWindowListCreateImage, &_cGWindowListCreateImageErr, frameworkHandle, "CGWindowListCreateImage", "")
	registerFunc(&_cGWindowListCreateImageFromArray, &_cGWindowListCreateImageFromArrayErr, frameworkHandle, "CGWindowListCreateImageFromArray", "")
	registerSymbol(&_cGWindowServerCreateServerPortSymbol, &_cGWindowServerCreateServerPortErr, frameworkHandle, "CGWindowServerCreateServerPort", "10.8")
}
