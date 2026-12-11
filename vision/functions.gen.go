// Code generated from Apple documentation for Vision. DO NOT EDIT.

package vision

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/internal/appleffi"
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
		return fmt.Sprintf("Vision: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("Vision: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("Vision: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("Vision: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in Vision, whether or not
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
		return 0, fmt.Errorf("Vision: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the Vision C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the Vision C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the Vision symbol name into fptr, which must be a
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
			err = fmt.Errorf("Vision: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _vNElementTypeSizeSymbol uintptr
var _vNElementTypeSizeErr error

// TryVNElementTypeSize is like [VNElementTypeSize] but returns an error
// instead of panicking if VNElementTypeSize is unavailable at run time.
func TryVNElementTypeSize(elementType VNElementType) (uint, error) {
	if _vNElementTypeSizeSymbol == 0 {
		return 0, symbolCallError("VNElementTypeSize", "10.15", _vNElementTypeSizeErr)
	}
	_r1 := appleffi.Call1(_vNElementTypeSizeSymbol, uintptr(elementType))
	return uint(_r1), nil
}

// VNElementTypeSize returns the size of a feature print element.
//
// It panics if VNElementTypeSize is unavailable at run time;
// use [TryVNElementTypeSize] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/Vision/VNElementTypeSize(_:)
func VNElementTypeSize(elementType VNElementType) uint {
	result, callErr := TryVNElementTypeSize(elementType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNImagePointForNormalizedPointSymbol uintptr
var _vNImagePointForNormalizedPointErr error

// TryVNImagePointForNormalizedPoint is like [VNImagePointForNormalizedPoint] but returns an error
// instead of panicking if VNImagePointForNormalizedPoint is unavailable at run time.
func TryVNImagePointForNormalizedPoint(normalizedPoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr) (corefoundation.CGPoint, error) {
	if _vNImagePointForNormalizedPointSymbol == 0 {
		return corefoundation.CGPoint{}, symbolCallError("VNImagePointForNormalizedPoint", "10.13", _vNImagePointForNormalizedPointErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[2]float64)(unsafe.Pointer(&normalizedPoint))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = imageWidth
	_args[3] = imageHeight
	_f1, _f2, _, _ := appleffi.CallFloat4(_vNImagePointForNormalizedPointSymbol, 4, &_args, 0x3)
	_ret := [2]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2))}
	return *(*corefoundation.CGPoint)(unsafe.Pointer(&_ret)), nil
}

// VNImagePointForNormalizedPoint projects a point in normalized coordinates into image coordinates.
//
// It panics if VNImagePointForNormalizedPoint is unavailable at run time;
// use [TryVNImagePointForNormalizedPoint] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/Vision/VNImagePointForNormalizedPoint(_:_:_:)
func VNImagePointForNormalizedPoint(normalizedPoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr) corefoundation.CGPoint {
	result, callErr := TryVNImagePointForNormalizedPoint(normalizedPoint, imageWidth, imageHeight)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _vNNormalizedPointForImagePointSymbol uintptr
var _vNNormalizedPointForImagePointErr error

// TryVNNormalizedPointForImagePoint is like [VNNormalizedPointForImagePoint] but returns an error
// instead of panicking if VNNormalizedPointForImagePoint is unavailable at run time.
func TryVNNormalizedPointForImagePoint(imagePoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr) (corefoundation.CGPoint, error) {
	if _vNNormalizedPointForImagePointSymbol == 0 {
		return corefoundation.CGPoint{}, symbolCallError("VNNormalizedPointForImagePoint", "11.0", _vNNormalizedPointForImagePointErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[2]float64)(unsafe.Pointer(&imagePoint))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_args[2] = imageWidth
	_args[3] = imageHeight
	_f1, _f2, _, _ := appleffi.CallFloat4(_vNNormalizedPointForImagePointSymbol, 4, &_args, 0x3)
	_ret := [2]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2))}
	return *(*corefoundation.CGPoint)(unsafe.Pointer(&_ret)), nil
}

// VNNormalizedPointForImagePoint projects a point from image coordinates into normalized coordinates.
//
// It panics if VNNormalizedPointForImagePoint is unavailable at run time;
// use [TryVNNormalizedPointForImagePoint] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Vision/VNNormalizedPointForImagePoint(_:_:_:)
func VNNormalizedPointForImagePoint(imagePoint corefoundation.CGPoint, imageWidth uintptr, imageHeight uintptr) corefoundation.CGPoint {
	result, callErr := TryVNNormalizedPointForImagePoint(imagePoint, imageWidth, imageHeight)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_vNElementTypeSizeSymbol, &_vNElementTypeSizeErr, frameworkHandle, "VNElementTypeSize", "10.15")
	registerSymbol(&_vNImagePointForNormalizedPointSymbol, &_vNImagePointForNormalizedPointErr, frameworkHandle, "VNImagePointForNormalizedPoint", "10.13")
	registerSymbol(&_vNNormalizedPointForImagePointSymbol, &_vNNormalizedPointForImagePointErr, frameworkHandle, "VNNormalizedPointForImagePoint", "11.0")
}
