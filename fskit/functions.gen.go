// Code generated from Apple documentation for FSKit. DO NOT EDIT.

package fskit

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/foundation"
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
		return fmt.Sprintf("FSKit: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("FSKit: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("FSKit: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("FSKit: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in FSKit, whether or not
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
		return 0, fmt.Errorf("FSKit: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the FSKit C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the FSKit C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the FSKit symbol name into fptr, which must be a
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
			err = fmt.Errorf("FSKit: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _fs_errorForCocoaErrorSymbol uintptr
var _fs_errorForCocoaErrorErr error

// TryFs_errorForCocoaError is like [Fs_errorForCocoaError] but returns an error
// instead of panicking if fs_errorForCocoaError is unavailable at run time.
func TryFs_errorForCocoaError(errorCode int32) (*foundation.NSError, error) {
	if _fs_errorForCocoaErrorSymbol == 0 {
		return nil, symbolCallError("fs_errorForCocoaError", "15.4", _fs_errorForCocoaErrorErr)
	}
	_r1 := appleffi.Call1(_fs_errorForCocoaErrorSymbol, uintptr(errorCode))
	return *(*(*foundation.NSError))(unsafe.Pointer(&_r1)), nil
}

// Fs_errorForCocoaError creates an error object for the given Cocoa error code.
//
// It panics if fs_errorForCocoaError is unavailable at run time;
// use [TryFs_errorForCocoaError] to get an error instead.
//
// Introduced in macOS 15.4.
//
// See: https://developer.apple.com/documentation/FSKit/fs_errorForCocoaError(_:)
func Fs_errorForCocoaError(errorCode int32) *foundation.NSError {
	result, callErr := TryFs_errorForCocoaError(errorCode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fs_errorForMachErrorSymbol uintptr
var _fs_errorForMachErrorErr error

// TryFs_errorForMachError is like [Fs_errorForMachError] but returns an error
// instead of panicking if fs_errorForMachError is unavailable at run time.
func TryFs_errorForMachError(errorCode int32) (*foundation.NSError, error) {
	if _fs_errorForMachErrorSymbol == 0 {
		return nil, symbolCallError("fs_errorForMachError", "15.4", _fs_errorForMachErrorErr)
	}
	_r1 := appleffi.Call1(_fs_errorForMachErrorSymbol, uintptr(errorCode))
	return *(*(*foundation.NSError))(unsafe.Pointer(&_r1)), nil
}

// Fs_errorForMachError creates an error object for the given Mach error code.
//
// It panics if fs_errorForMachError is unavailable at run time;
// use [TryFs_errorForMachError] to get an error instead.
//
// Introduced in macOS 15.4.
//
// See: https://developer.apple.com/documentation/FSKit/fs_errorForMachError(_:)
func Fs_errorForMachError(errorCode int32) *foundation.NSError {
	result, callErr := TryFs_errorForMachError(errorCode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _fs_errorForPOSIXErrorSymbol uintptr
var _fs_errorForPOSIXErrorErr error

// TryFs_errorForPOSIXError is like [Fs_errorForPOSIXError] but returns an error
// instead of panicking if fs_errorForPOSIXError is unavailable at run time.
func TryFs_errorForPOSIXError(arg0 int32) (*foundation.NSError, error) {
	if _fs_errorForPOSIXErrorSymbol == 0 {
		return nil, symbolCallError("fs_errorForPOSIXError", "15.4", _fs_errorForPOSIXErrorErr)
	}
	_r1 := appleffi.Call1(_fs_errorForPOSIXErrorSymbol, uintptr(arg0))
	return *(*(*foundation.NSError))(unsafe.Pointer(&_r1)), nil
}

// Fs_errorForPOSIXError creates an error object for the given POSIX error code.
//
// It panics if fs_errorForPOSIXError is unavailable at run time;
// use [TryFs_errorForPOSIXError] to get an error instead.
//
// Introduced in macOS 15.4.
//
// See: https://developer.apple.com/documentation/FSKit/fs_errorForPOSIXError(_:)
func Fs_errorForPOSIXError(arg0 int32) *foundation.NSError {
	result, callErr := TryFs_errorForPOSIXError(arg0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_fs_errorForCocoaErrorSymbol, &_fs_errorForCocoaErrorErr, frameworkHandle, "fs_errorForCocoaError", "15.4")
	registerSymbol(&_fs_errorForMachErrorSymbol, &_fs_errorForMachErrorErr, frameworkHandle, "fs_errorForMachError", "15.4")
	registerSymbol(&_fs_errorForPOSIXErrorSymbol, &_fs_errorForPOSIXErrorErr, frameworkHandle, "fs_errorForPOSIXError", "15.4")
}
