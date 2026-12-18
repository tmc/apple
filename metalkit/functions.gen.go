// Code generated from Apple documentation for MetalKit. DO NOT EDIT.

package metalkit

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/appleffi"
	"github.com/tmc/apple/metal"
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
		return fmt.Sprintf("MetalKit: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("MetalKit: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("MetalKit: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("MetalKit: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in MetalKit, whether or not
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
		return 0, fmt.Errorf("MetalKit: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the MetalKit C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the MetalKit C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the MetalKit symbol name into fptr, which must be a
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
			err = fmt.Errorf("MetalKit: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _mTKMetalVertexDescriptorFromModelIOSymbol uintptr
var _mTKMetalVertexDescriptorFromModelIOErr error

// TryMTKMetalVertexDescriptorFromModelIO is like [MTKMetalVertexDescriptorFromModelIO] but returns an error
// instead of panicking if MTKMetalVertexDescriptorFromModelIO is unavailable at run time.
func TryMTKMetalVertexDescriptorFromModelIO(modelIODescriptor *objc.ID) (*metal.MTLVertexDescriptor, error) {
	if _mTKMetalVertexDescriptorFromModelIOSymbol == 0 {
		return nil, symbolCallError("MTKMetalVertexDescriptorFromModelIO", "10.11", _mTKMetalVertexDescriptorFromModelIOErr)
	}
	_r1 := appleffi.Call1(_mTKMetalVertexDescriptorFromModelIOSymbol, uintptr(unsafe.Pointer(modelIODescriptor)))
	return *(*(*metal.MTLVertexDescriptor))(unsafe.Pointer(&_r1)), nil
}

// MTKMetalVertexDescriptorFromModelIO returns a partially converted Metal vertex descriptor.
//
// It panics if MTKMetalVertexDescriptorFromModelIO is unavailable at run time;
// use [TryMTKMetalVertexDescriptorFromModelIO] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/MetalKit/MTKMetalVertexDescriptorFromModelIO(_:)
func MTKMetalVertexDescriptorFromModelIO(modelIODescriptor *objc.ID) *metal.MTLVertexDescriptor {
	result, callErr := TryMTKMetalVertexDescriptorFromModelIO(modelIODescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mTKMetalVertexDescriptorFromModelIOWithErrorSymbol uintptr
var _mTKMetalVertexDescriptorFromModelIOWithErrorErr error

// TryMTKMetalVertexDescriptorFromModelIOWithError is like [MTKMetalVertexDescriptorFromModelIOWithError] but returns an error
// instead of panicking if MTKMetalVertexDescriptorFromModelIOWithError is unavailable at run time.
func TryMTKMetalVertexDescriptorFromModelIOWithError(modelIODescriptor *objc.ID, err *foundation.NSError) (*metal.MTLVertexDescriptor, error) {
	if _mTKMetalVertexDescriptorFromModelIOWithErrorSymbol == 0 {
		return nil, symbolCallError("MTKMetalVertexDescriptorFromModelIOWithError", "10.12", _mTKMetalVertexDescriptorFromModelIOWithErrorErr)
	}
	_r1 := appleffi.Call2(_mTKMetalVertexDescriptorFromModelIOWithErrorSymbol, uintptr(unsafe.Pointer(modelIODescriptor)), uintptr(unsafe.Pointer(err)))
	return *(*(*metal.MTLVertexDescriptor))(unsafe.Pointer(&_r1)), nil
}

// MTKMetalVertexDescriptorFromModelIOWithError returns a partially converted Metal vertex descriptor, reporting any error that occurs.
//
// It panics if MTKMetalVertexDescriptorFromModelIOWithError is unavailable at run time;
// use [TryMTKMetalVertexDescriptorFromModelIOWithError] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/MetalKit/MTKMetalVertexDescriptorFromModelIOWithError
func MTKMetalVertexDescriptorFromModelIOWithError(modelIODescriptor *objc.ID, err *foundation.NSError) *metal.MTLVertexDescriptor {
	result, callErr := TryMTKMetalVertexDescriptorFromModelIOWithError(modelIODescriptor, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mTKMetalVertexFormatFromModelIOSymbol uintptr
var _mTKMetalVertexFormatFromModelIOErr error

// TryMTKMetalVertexFormatFromModelIO is like [MTKMetalVertexFormatFromModelIO] but returns an error
// instead of panicking if MTKMetalVertexFormatFromModelIO is unavailable at run time.
func TryMTKMetalVertexFormatFromModelIO(vertexFormat uint) (metal.MTLVertexFormat, error) {
	if _mTKMetalVertexFormatFromModelIOSymbol == 0 {
		return *new(metal.MTLVertexFormat), symbolCallError("MTKMetalVertexFormatFromModelIO", "10.11", _mTKMetalVertexFormatFromModelIOErr)
	}
	_r1 := appleffi.Call1(_mTKMetalVertexFormatFromModelIOSymbol, uintptr(vertexFormat))
	return metal.MTLVertexFormat(_r1), nil
}

// MTKMetalVertexFormatFromModelIO returns a converted Metal vertex format.
//
// It panics if MTKMetalVertexFormatFromModelIO is unavailable at run time;
// use [TryMTKMetalVertexFormatFromModelIO] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/MetalKit/MTKMetalVertexFormatFromModelIO(_:)
func MTKMetalVertexFormatFromModelIO(vertexFormat uint) metal.MTLVertexFormat {
	result, callErr := TryMTKMetalVertexFormatFromModelIO(vertexFormat)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mTKModelIOVertexDescriptorFromMetalSymbol uintptr
var _mTKModelIOVertexDescriptorFromMetalErr error

// TryMTKModelIOVertexDescriptorFromMetal is like [MTKModelIOVertexDescriptorFromMetal] but returns an error
// instead of panicking if MTKModelIOVertexDescriptorFromMetal is unavailable at run time.
func TryMTKModelIOVertexDescriptorFromMetal(metalDescriptor *metal.MTLVertexDescriptor) (*objc.ID, error) {
	if _mTKModelIOVertexDescriptorFromMetalSymbol == 0 {
		return nil, symbolCallError("MTKModelIOVertexDescriptorFromMetal", "10.11", _mTKModelIOVertexDescriptorFromMetalErr)
	}
	_r1 := appleffi.Call1(_mTKModelIOVertexDescriptorFromMetalSymbol, uintptr(unsafe.Pointer(metalDescriptor)))
	return *(*(*objc.ID))(unsafe.Pointer(&_r1)), nil
}

// MTKModelIOVertexDescriptorFromMetal returns a partially converted Model I/O vertex descriptor.
//
// It panics if MTKModelIOVertexDescriptorFromMetal is unavailable at run time;
// use [TryMTKModelIOVertexDescriptorFromMetal] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/MetalKit/MTKModelIOVertexDescriptorFromMetal(_:)
func MTKModelIOVertexDescriptorFromMetal(metalDescriptor *metal.MTLVertexDescriptor) *objc.ID {
	result, callErr := TryMTKModelIOVertexDescriptorFromMetal(metalDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mTKModelIOVertexDescriptorFromMetalWithErrorSymbol uintptr
var _mTKModelIOVertexDescriptorFromMetalWithErrorErr error

// TryMTKModelIOVertexDescriptorFromMetalWithError is like [MTKModelIOVertexDescriptorFromMetalWithError] but returns an error
// instead of panicking if MTKModelIOVertexDescriptorFromMetalWithError is unavailable at run time.
func TryMTKModelIOVertexDescriptorFromMetalWithError(metalDescriptor *metal.MTLVertexDescriptor, err *foundation.NSError) (*objc.ID, error) {
	if _mTKModelIOVertexDescriptorFromMetalWithErrorSymbol == 0 {
		return nil, symbolCallError("MTKModelIOVertexDescriptorFromMetalWithError", "10.12", _mTKModelIOVertexDescriptorFromMetalWithErrorErr)
	}
	_r1 := appleffi.Call2(_mTKModelIOVertexDescriptorFromMetalWithErrorSymbol, uintptr(unsafe.Pointer(metalDescriptor)), uintptr(unsafe.Pointer(err)))
	return *(*(*objc.ID))(unsafe.Pointer(&_r1)), nil
}

// MTKModelIOVertexDescriptorFromMetalWithError returns a partially converted Model I/O vertex descriptor, reporting any error that occurs.
//
// It panics if MTKModelIOVertexDescriptorFromMetalWithError is unavailable at run time;
// use [TryMTKModelIOVertexDescriptorFromMetalWithError] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/MetalKit/MTKModelIOVertexDescriptorFromMetalWithError
func MTKModelIOVertexDescriptorFromMetalWithError(metalDescriptor *metal.MTLVertexDescriptor, err *foundation.NSError) *objc.ID {
	result, callErr := TryMTKModelIOVertexDescriptorFromMetalWithError(metalDescriptor, err)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mTKModelIOVertexFormatFromMetalSymbol uintptr
var _mTKModelIOVertexFormatFromMetalErr error

// TryMTKModelIOVertexFormatFromMetal is like [MTKModelIOVertexFormatFromMetal] but returns an error
// instead of panicking if MTKModelIOVertexFormatFromMetal is unavailable at run time.
func TryMTKModelIOVertexFormatFromMetal(vertexFormat metal.MTLVertexFormat) (uint, error) {
	if _mTKModelIOVertexFormatFromMetalSymbol == 0 {
		return 0, symbolCallError("MTKModelIOVertexFormatFromMetal", "10.11", _mTKModelIOVertexFormatFromMetalErr)
	}
	_r1 := appleffi.Call1(_mTKModelIOVertexFormatFromMetalSymbol, uintptr(vertexFormat))
	return uint(_r1), nil
}

// MTKModelIOVertexFormatFromMetal returns a converted Model I/O vertex format.
//
// It panics if MTKModelIOVertexFormatFromMetal is unavailable at run time;
// use [TryMTKModelIOVertexFormatFromMetal] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/MetalKit/MTKModelIOVertexFormatFromMetal(_:)
func MTKModelIOVertexFormatFromMetal(vertexFormat metal.MTLVertexFormat) uint {
	result, callErr := TryMTKModelIOVertexFormatFromMetal(vertexFormat)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_mTKMetalVertexDescriptorFromModelIOSymbol, &_mTKMetalVertexDescriptorFromModelIOErr, frameworkHandle, "MTKMetalVertexDescriptorFromModelIO", "10.11")
	registerSymbol(&_mTKMetalVertexDescriptorFromModelIOWithErrorSymbol, &_mTKMetalVertexDescriptorFromModelIOWithErrorErr, frameworkHandle, "MTKMetalVertexDescriptorFromModelIOWithError", "10.12")
	registerSymbol(&_mTKMetalVertexFormatFromModelIOSymbol, &_mTKMetalVertexFormatFromModelIOErr, frameworkHandle, "MTKMetalVertexFormatFromModelIO", "10.11")
	registerSymbol(&_mTKModelIOVertexDescriptorFromMetalSymbol, &_mTKModelIOVertexDescriptorFromMetalErr, frameworkHandle, "MTKModelIOVertexDescriptorFromMetal", "10.11")
	registerSymbol(&_mTKModelIOVertexDescriptorFromMetalWithErrorSymbol, &_mTKModelIOVertexDescriptorFromMetalWithErrorErr, frameworkHandle, "MTKModelIOVertexDescriptorFromMetalWithError", "10.12")
	registerSymbol(&_mTKModelIOVertexFormatFromMetalSymbol, &_mTKModelIOVertexFormatFromMetalErr, frameworkHandle, "MTKModelIOVertexFormatFromMetal", "10.11")
}
