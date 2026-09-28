// Code generated from Apple documentation for ParavirtualizedGraphics. DO NOT EDIT.

package paravirtualizedgraphics

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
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
		return fmt.Sprintf("ParavirtualizedGraphics: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("ParavirtualizedGraphics: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("ParavirtualizedGraphics: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("ParavirtualizedGraphics: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in ParavirtualizedGraphics, whether or not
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
		return 0, fmt.Errorf("ParavirtualizedGraphics: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// BindFunc binds the ParavirtualizedGraphics symbol name into fptr, which must be a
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
			err = fmt.Errorf("ParavirtualizedGraphics: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _pGCopyOptionROMURL func() *foundation.NSURL
var _pGCopyOptionROMURLErr error

// TryPGCopyOptionROMURL is like [PGCopyOptionROMURL] but returns an error
// instead of panicking if PGCopyOptionROMURL is unavailable at run time.
func TryPGCopyOptionROMURL() (*foundation.NSURL, error) {
	if _pGCopyOptionROMURL == nil {
		return nil, symbolCallError("PGCopyOptionROMURL", "11.0", _pGCopyOptionROMURLErr)
	}
	return _pGCopyOptionROMURL(), nil
}

// PGCopyOptionROMURL copies the URL of the ROM image to use on the guest graphics device.
//
// It panics if PGCopyOptionROMURL is unavailable at run time;
// use [TryPGCopyOptionROMURL] to get an error instead.
//
// See: https://developer.apple.com/documentation/ParavirtualizedGraphics/PGCopyOptionROMURL()
func PGCopyOptionROMURL() *foundation.NSURL {
	result, callErr := TryPGCopyOptionROMURL()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pGCreateDeviceWithDescriptor func(descriptor PGDeviceDescriptor) unsafe.Pointer
var _pGCreateDeviceWithDescriptorErr error

// TryPGCreateDeviceWithDescriptor is like [PGCreateDeviceWithDescriptor] but returns an error
// instead of panicking if PGCreateDeviceWithDescriptor is unavailable at run time.
func TryPGCreateDeviceWithDescriptor(descriptor PGDeviceDescriptor) (PGDeviceObject, error) {
	if _pGCreateDeviceWithDescriptor == nil {
		return *new(PGDeviceObject), symbolCallError("PGCreateDeviceWithDescriptor", "15.2", _pGCreateDeviceWithDescriptorErr)
	}
	rv := _pGCreateDeviceWithDescriptor(descriptor)
	return PGDeviceObjectFromID(objc.IDFrom(rv)), nil
}

// PGCreateDeviceWithDescriptor.
//
// It panics if PGCreateDeviceWithDescriptor is unavailable at run time;
// use [TryPGCreateDeviceWithDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/ParavirtualizedGraphics/PGCreateDeviceWithDescriptor(_:)
func PGCreateDeviceWithDescriptor(descriptor PGDeviceDescriptor) PGDeviceObject {
	result, callErr := TryPGCreateDeviceWithDescriptor(descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pGMaxDisplayPortCount func() uint32
var _pGMaxDisplayPortCountErr error

// TryPGMaxDisplayPortCount is like [PGMaxDisplayPortCount] but returns an error
// instead of panicking if PGMaxDisplayPortCount is unavailable at run time.
func TryPGMaxDisplayPortCount() (uint32, error) {
	if _pGMaxDisplayPortCount == nil {
		return 0, symbolCallError("PGMaxDisplayPortCount", "13.0", _pGMaxDisplayPortCountErr)
	}
	return _pGMaxDisplayPortCount(), nil
}

// PGMaxDisplayPortCount.
//
// It panics if PGMaxDisplayPortCount is unavailable at run time;
// use [TryPGMaxDisplayPortCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/ParavirtualizedGraphics/PGMaxDisplayPortCount()
func PGMaxDisplayPortCount() uint32 {
	result, callErr := TryPGMaxDisplayPortCount()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _pGNewDeviceWithDescriptor func(descriptor PGDeviceDescriptor) unsafe.Pointer
var _pGNewDeviceWithDescriptorErr error

// TryPGNewDeviceWithDescriptor is like [PGNewDeviceWithDescriptor] but returns an error
// instead of panicking if PGNewDeviceWithDescriptor is unavailable at run time.
func TryPGNewDeviceWithDescriptor(descriptor PGDeviceDescriptor) (PGDeviceObject, error) {
	if _pGNewDeviceWithDescriptor == nil {
		return *new(PGDeviceObject), symbolCallError("PGNewDeviceWithDescriptor", "11.0", _pGNewDeviceWithDescriptorErr)
	}
	rv := _pGNewDeviceWithDescriptor(descriptor)
	return PGDeviceObjectFromID(objc.IDFrom(rv)), nil
}

// PGNewDeviceWithDescriptor creates a new paravirtualized graphics device.
//
// It panics if PGNewDeviceWithDescriptor is unavailable at run time;
// use [TryPGNewDeviceWithDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/ParavirtualizedGraphics/PGNewDeviceWithDescriptor(_:)
func PGNewDeviceWithDescriptor(descriptor PGDeviceDescriptor) PGDeviceObject {
	result, callErr := TryPGNewDeviceWithDescriptor(descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_pGCopyOptionROMURL, &_pGCopyOptionROMURLErr, frameworkHandle, "PGCopyOptionROMURL", "11.0")
	registerFunc(&_pGCreateDeviceWithDescriptor, &_pGCreateDeviceWithDescriptorErr, frameworkHandle, "PGCreateDeviceWithDescriptor", "15.2")
	registerFunc(&_pGMaxDisplayPortCount, &_pGMaxDisplayPortCountErr, frameworkHandle, "PGMaxDisplayPortCount", "13.0")
	registerFunc(&_pGNewDeviceWithDescriptor, &_pGNewDeviceWithDescriptorErr, frameworkHandle, "PGNewDeviceWithDescriptor", "11.0")
}
