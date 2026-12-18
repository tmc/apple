// Code generated from Apple documentation for CoreLocation. DO NOT EDIT.

package corelocation

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/ebitengine/purego"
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
		return fmt.Sprintf("CoreLocation: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("CoreLocation: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("CoreLocation: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("CoreLocation: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in CoreLocation, whether or not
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
		return 0, fmt.Errorf("CoreLocation: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the CoreLocation C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the CoreLocation C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the CoreLocation symbol name into fptr, which must be a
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
			err = fmt.Errorf("CoreLocation: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _cLLocationCoordinate2DIsValidSymbol uintptr
var _cLLocationCoordinate2DIsValidErr error

// TryCLLocationCoordinate2DIsValid is like [CLLocationCoordinate2DIsValid] but returns an error
// instead of panicking if CLLocationCoordinate2DIsValid is unavailable at run time.
func TryCLLocationCoordinate2DIsValid(coord CLLocationCoordinate2D) (bool, error) {
	if _cLLocationCoordinate2DIsValidSymbol == 0 {
		return false, symbolCallError("CLLocationCoordinate2DIsValid", "10.7", _cLLocationCoordinate2DIsValidErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_hfa0 := *(*[2]float64)(unsafe.Pointer(&coord))
	_args[0] = uintptr(math.Float64bits(_hfa0[0]))
	_args[1] = uintptr(math.Float64bits(_hfa0[1]))
	_r1, _, _ := appleffi.Call(_cLLocationCoordinate2DIsValidSymbol, 2, &_args, 0x3)
	return byte(_r1) != 0, nil
}

// CLLocationCoordinate2DIsValid returns a Boolean value indicating whether the specified coordinate is valid.
//
// It panics if CLLocationCoordinate2DIsValid is unavailable at run time;
// use [TryCLLocationCoordinate2DIsValid] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLLocationCoordinate2DIsValid(_:)
func CLLocationCoordinate2DIsValid(coord CLLocationCoordinate2D) bool {
	result, callErr := TryCLLocationCoordinate2DIsValid(coord)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cLLocationCoordinate2DMakeSymbol uintptr
var _cLLocationCoordinate2DMakeErr error

// TryCLLocationCoordinate2DMake is like [CLLocationCoordinate2DMake] but returns an error
// instead of panicking if CLLocationCoordinate2DMake is unavailable at run time.
func TryCLLocationCoordinate2DMake(latitude CLLocationDegrees, longitude CLLocationDegrees) (CLLocationCoordinate2D, error) {
	if _cLLocationCoordinate2DMakeSymbol == 0 {
		return CLLocationCoordinate2D{}, symbolCallError("CLLocationCoordinate2DMake", "10.7", _cLLocationCoordinate2DMakeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(math.Float64bits(float64(latitude)))
	_args[1] = uintptr(math.Float64bits(float64(longitude)))
	_f1, _f2, _, _ := appleffi.CallFloat4(_cLLocationCoordinate2DMakeSymbol, 2, &_args, 0x3)
	_ret := [2]float64{math.Float64frombits(uint64(_f1)), math.Float64frombits(uint64(_f2))}
	return *(*CLLocationCoordinate2D)(unsafe.Pointer(&_ret)), nil
}

// CLLocationCoordinate2DMake formats a latitude and longitude value into a coordinate data structure format.
//
// It panics if CLLocationCoordinate2DMake is unavailable at run time;
// use [TryCLLocationCoordinate2DMake] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreLocation/CLLocationCoordinate2DMake(_:_:)
func CLLocationCoordinate2DMake(latitude CLLocationDegrees, longitude CLLocationDegrees) CLLocationCoordinate2D {
	result, callErr := TryCLLocationCoordinate2DMake(latitude, longitude)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_cLLocationCoordinate2DIsValidSymbol, &_cLLocationCoordinate2DIsValidErr, frameworkHandle, "CLLocationCoordinate2DIsValid", "10.7")
	registerSymbol(&_cLLocationCoordinate2DMakeSymbol, &_cLLocationCoordinate2DMakeErr, frameworkHandle, "CLLocationCoordinate2DMake", "10.7")
}
