// Code generated from Apple documentation for IOSurface. DO NOT EDIT.

package iosurface

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/xpc"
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
		return fmt.Sprintf("IOSurface: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("IOSurface: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("IOSurface: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("IOSurface: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in IOSurface, whether or not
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
		return 0, fmt.Errorf("IOSurface: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// BindFunc binds the IOSurface symbol name into fptr, which must be a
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
			err = fmt.Errorf("IOSurface: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _iOSurfaceAlignProperty func(property corefoundation.CFStringRef, value uintptr) uintptr
var _iOSurfaceAlignPropertyErr error

// TryIOSurfaceAlignProperty is like [IOSurfaceAlignProperty] but returns an error
// instead of panicking if IOSurfaceAlignProperty is unavailable at run time.
func TryIOSurfaceAlignProperty(property corefoundation.CFStringRef, value uintptr) (uintptr, error) {
	if _iOSurfaceAlignProperty == nil {
		return 0, symbolCallError("IOSurfaceAlignProperty", "10.6", _iOSurfaceAlignPropertyErr)
	}
	return _iOSurfaceAlignProperty(property, value), nil
}

// IOSurfaceAlignProperty returns the smallest aligned value greater than or equal to the specified value.
//
// It panics if IOSurfaceAlignProperty is unavailable at run time;
// use [TryIOSurfaceAlignProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceAlignProperty(_:_:)
func IOSurfaceAlignProperty(property corefoundation.CFStringRef, value uintptr) uintptr {
	result, callErr := TryIOSurfaceAlignProperty(property, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceAllowsPixelSizeCasting func(buffer IOSurfaceRef) bool
var _iOSurfaceAllowsPixelSizeCastingErr error

// TryIOSurfaceAllowsPixelSizeCasting is like [IOSurfaceAllowsPixelSizeCasting] but returns an error
// instead of panicking if IOSurfaceAllowsPixelSizeCasting is unavailable at run time.
func TryIOSurfaceAllowsPixelSizeCasting(buffer IOSurfaceRef) (bool, error) {
	if _iOSurfaceAllowsPixelSizeCasting == nil {
		return false, symbolCallError("IOSurfaceAllowsPixelSizeCasting", "10.12", _iOSurfaceAllowsPixelSizeCastingErr)
	}
	return _iOSurfaceAllowsPixelSizeCasting(buffer), nil
}

// IOSurfaceAllowsPixelSizeCasting.
//
// It panics if IOSurfaceAllowsPixelSizeCasting is unavailable at run time;
// use [TryIOSurfaceAllowsPixelSizeCasting] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceAllowsPixelSizeCasting(_:)
func IOSurfaceAllowsPixelSizeCasting(buffer IOSurfaceRef) bool {
	result, callErr := TryIOSurfaceAllowsPixelSizeCasting(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceCopyAllValues func(buffer IOSurfaceRef) corefoundation.CFDictionaryRef
var _iOSurfaceCopyAllValuesErr error

// TryIOSurfaceCopyAllValues is like [IOSurfaceCopyAllValues] but returns an error
// instead of panicking if IOSurfaceCopyAllValues is unavailable at run time.
func TryIOSurfaceCopyAllValues(buffer IOSurfaceRef) (corefoundation.CFDictionaryRef, error) {
	if _iOSurfaceCopyAllValues == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("IOSurfaceCopyAllValues", "10.6", _iOSurfaceCopyAllValuesErr)
	}
	return _iOSurfaceCopyAllValues(buffer), nil
}

// IOSurfaceCopyAllValues.
//
// It panics if IOSurfaceCopyAllValues is unavailable at run time;
// use [TryIOSurfaceCopyAllValues] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceCopyAllValues(_:)
func IOSurfaceCopyAllValues(buffer IOSurfaceRef) corefoundation.CFDictionaryRef {
	result, callErr := TryIOSurfaceCopyAllValues(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceCopyValue func(buffer IOSurfaceRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef
var _iOSurfaceCopyValueErr error

// TryIOSurfaceCopyValue is like [IOSurfaceCopyValue] but returns an error
// instead of panicking if IOSurfaceCopyValue is unavailable at run time.
func TryIOSurfaceCopyValue(buffer IOSurfaceRef, key corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _iOSurfaceCopyValue == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOSurfaceCopyValue", "10.6", _iOSurfaceCopyValueErr)
	}
	return _iOSurfaceCopyValue(buffer, key), nil
}

// IOSurfaceCopyValue retrieves a value from the dictionary associated with the buffer.
//
// It panics if IOSurfaceCopyValue is unavailable at run time;
// use [TryIOSurfaceCopyValue] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceCopyValue(_:_:)
func IOSurfaceCopyValue(buffer IOSurfaceRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryIOSurfaceCopyValue(buffer, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceCreate func(properties corefoundation.CFDictionaryRef) IOSurfaceRef
var _iOSurfaceCreateErr error

// TryIOSurfaceCreate is like [IOSurfaceCreate] but returns an error
// instead of panicking if IOSurfaceCreate is unavailable at run time.
func TryIOSurfaceCreate(properties corefoundation.CFDictionaryRef) (IOSurfaceRef, error) {
	if _iOSurfaceCreate == nil {
		return *new(IOSurfaceRef), symbolCallError("IOSurfaceCreate", "10.6", _iOSurfaceCreateErr)
	}
	return _iOSurfaceCreate(properties), nil
}

// IOSurfaceCreate creates a brand new IOSurface object
//
// It panics if IOSurfaceCreate is unavailable at run time;
// use [TryIOSurfaceCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceCreate(_:)
func IOSurfaceCreate(properties corefoundation.CFDictionaryRef) IOSurfaceRef {
	result, callErr := TryIOSurfaceCreate(properties)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceCreateMachPort func(buffer IOSurfaceRef) uint32
var _iOSurfaceCreateMachPortErr error

// TryIOSurfaceCreateMachPort is like [IOSurfaceCreateMachPort] but returns an error
// instead of panicking if IOSurfaceCreateMachPort is unavailable at run time.
func TryIOSurfaceCreateMachPort(buffer IOSurfaceRef) (uint32, error) {
	if _iOSurfaceCreateMachPort == nil {
		return 0, symbolCallError("IOSurfaceCreateMachPort", "10.6", _iOSurfaceCreateMachPortErr)
	}
	return _iOSurfaceCreateMachPort(buffer), nil
}

// IOSurfaceCreateMachPort returns a mach_port_t that holds a reference to the IOSurface.
//
// It panics if IOSurfaceCreateMachPort is unavailable at run time;
// use [TryIOSurfaceCreateMachPort] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceCreateMachPort(_:)
func IOSurfaceCreateMachPort(buffer IOSurfaceRef) uint32 {
	result, callErr := TryIOSurfaceCreateMachPort(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceCreateXPCObject func(aSurface IOSurfaceRef) xpc.Xpc_object_t
var _iOSurfaceCreateXPCObjectErr error

// TryIOSurfaceCreateXPCObject is like [IOSurfaceCreateXPCObject] but returns an error
// instead of panicking if IOSurfaceCreateXPCObject is unavailable at run time.
func TryIOSurfaceCreateXPCObject(aSurface IOSurfaceRef) (xpc.Xpc_object_t, error) {
	if _iOSurfaceCreateXPCObject == nil {
		return *new(xpc.Xpc_object_t), symbolCallError("IOSurfaceCreateXPCObject", "10.7", _iOSurfaceCreateXPCObjectErr)
	}
	return _iOSurfaceCreateXPCObject(aSurface), nil
}

// IOSurfaceCreateXPCObject returns an xpc_object_t that holds a reference to the IOSurface.
//
// It panics if IOSurfaceCreateXPCObject is unavailable at run time;
// use [TryIOSurfaceCreateXPCObject] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceCreateXPCObject(_:)
func IOSurfaceCreateXPCObject(aSurface IOSurfaceRef) xpc.Xpc_object_t {
	result, callErr := TryIOSurfaceCreateXPCObject(aSurface)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceDecrementUseCount func(buffer IOSurfaceRef)
var _iOSurfaceDecrementUseCountErr error

// TryIOSurfaceDecrementUseCount is like [IOSurfaceDecrementUseCount] but returns an error
// instead of panicking if IOSurfaceDecrementUseCount is unavailable at run time.
func TryIOSurfaceDecrementUseCount(buffer IOSurfaceRef) error {
	if _iOSurfaceDecrementUseCount == nil {
		return symbolCallError("IOSurfaceDecrementUseCount", "10.6", _iOSurfaceDecrementUseCountErr)
	}
	_iOSurfaceDecrementUseCount(buffer)
	return nil
}

// IOSurfaceDecrementUseCount decrements the per-process usage count for an IOSurface.
//
// It panics if IOSurfaceDecrementUseCount is unavailable at run time;
// use [TryIOSurfaceDecrementUseCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceDecrementUseCount(_:)
func IOSurfaceDecrementUseCount(buffer IOSurfaceRef) {
	if callErr := TryIOSurfaceDecrementUseCount(buffer); callErr != nil {
		panic(callErr)
	}
}

var _iOSurfaceGetAllocSize func(buffer IOSurfaceRef) uintptr
var _iOSurfaceGetAllocSizeErr error

// TryIOSurfaceGetAllocSize is like [IOSurfaceGetAllocSize] but returns an error
// instead of panicking if IOSurfaceGetAllocSize is unavailable at run time.
func TryIOSurfaceGetAllocSize(buffer IOSurfaceRef) (uintptr, error) {
	if _iOSurfaceGetAllocSize == nil {
		return 0, symbolCallError("IOSurfaceGetAllocSize", "10.6", _iOSurfaceGetAllocSizeErr)
	}
	return _iOSurfaceGetAllocSize(buffer), nil
}

// IOSurfaceGetAllocSize returns the total allocation size of the buffer including all planes.
//
// It panics if IOSurfaceGetAllocSize is unavailable at run time;
// use [TryIOSurfaceGetAllocSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetAllocSize(_:)
func IOSurfaceGetAllocSize(buffer IOSurfaceRef) uintptr {
	result, callErr := TryIOSurfaceGetAllocSize(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetBaseAddress func(buffer IOSurfaceRef) unsafe.Pointer
var _iOSurfaceGetBaseAddressErr error

// TryIOSurfaceGetBaseAddress is like [IOSurfaceGetBaseAddress] but returns an error
// instead of panicking if IOSurfaceGetBaseAddress is unavailable at run time.
func TryIOSurfaceGetBaseAddress(buffer IOSurfaceRef) (unsafe.Pointer, error) {
	if _iOSurfaceGetBaseAddress == nil {
		return nil, symbolCallError("IOSurfaceGetBaseAddress", "10.6", _iOSurfaceGetBaseAddressErr)
	}
	return _iOSurfaceGetBaseAddress(buffer), nil
}

// IOSurfaceGetBaseAddress returns the address of the first byte of data in a particular buffer.
//
// It panics if IOSurfaceGetBaseAddress is unavailable at run time;
// use [TryIOSurfaceGetBaseAddress] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetBaseAddress(_:)
func IOSurfaceGetBaseAddress(buffer IOSurfaceRef) unsafe.Pointer {
	result, callErr := TryIOSurfaceGetBaseAddress(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetBaseAddressOfPlane func(buffer IOSurfaceRef, planeIndex uintptr) unsafe.Pointer
var _iOSurfaceGetBaseAddressOfPlaneErr error

// TryIOSurfaceGetBaseAddressOfPlane is like [IOSurfaceGetBaseAddressOfPlane] but returns an error
// instead of panicking if IOSurfaceGetBaseAddressOfPlane is unavailable at run time.
func TryIOSurfaceGetBaseAddressOfPlane(buffer IOSurfaceRef, planeIndex uintptr) (unsafe.Pointer, error) {
	if _iOSurfaceGetBaseAddressOfPlane == nil {
		return nil, symbolCallError("IOSurfaceGetBaseAddressOfPlane", "10.6", _iOSurfaceGetBaseAddressOfPlaneErr)
	}
	return _iOSurfaceGetBaseAddressOfPlane(buffer, planeIndex), nil
}

// IOSurfaceGetBaseAddressOfPlane returns the address of the first byte of data in the specified plane.
//
// It panics if IOSurfaceGetBaseAddressOfPlane is unavailable at run time;
// use [TryIOSurfaceGetBaseAddressOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetBaseAddressOfPlane(_:_:)
func IOSurfaceGetBaseAddressOfPlane(buffer IOSurfaceRef, planeIndex uintptr) unsafe.Pointer {
	result, callErr := TryIOSurfaceGetBaseAddressOfPlane(buffer, planeIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetBitDepthOfComponentOfPlane func(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) uintptr
var _iOSurfaceGetBitDepthOfComponentOfPlaneErr error

// TryIOSurfaceGetBitDepthOfComponentOfPlane is like [IOSurfaceGetBitDepthOfComponentOfPlane] but returns an error
// instead of panicking if IOSurfaceGetBitDepthOfComponentOfPlane is unavailable at run time.
func TryIOSurfaceGetBitDepthOfComponentOfPlane(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) (uintptr, error) {
	if _iOSurfaceGetBitDepthOfComponentOfPlane == nil {
		return 0, symbolCallError("IOSurfaceGetBitDepthOfComponentOfPlane", "10.13", _iOSurfaceGetBitDepthOfComponentOfPlaneErr)
	}
	return _iOSurfaceGetBitDepthOfComponentOfPlane(buffer, planeIndex, componentIndex), nil
}

// IOSurfaceGetBitDepthOfComponentOfPlane.
//
// It panics if IOSurfaceGetBitDepthOfComponentOfPlane is unavailable at run time;
// use [TryIOSurfaceGetBitDepthOfComponentOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetBitDepthOfComponentOfPlane(_:_:_:)
func IOSurfaceGetBitDepthOfComponentOfPlane(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) uintptr {
	result, callErr := TryIOSurfaceGetBitDepthOfComponentOfPlane(buffer, planeIndex, componentIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetBitOffsetOfComponentOfPlane func(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) uintptr
var _iOSurfaceGetBitOffsetOfComponentOfPlaneErr error

// TryIOSurfaceGetBitOffsetOfComponentOfPlane is like [IOSurfaceGetBitOffsetOfComponentOfPlane] but returns an error
// instead of panicking if IOSurfaceGetBitOffsetOfComponentOfPlane is unavailable at run time.
func TryIOSurfaceGetBitOffsetOfComponentOfPlane(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) (uintptr, error) {
	if _iOSurfaceGetBitOffsetOfComponentOfPlane == nil {
		return 0, symbolCallError("IOSurfaceGetBitOffsetOfComponentOfPlane", "10.13", _iOSurfaceGetBitOffsetOfComponentOfPlaneErr)
	}
	return _iOSurfaceGetBitOffsetOfComponentOfPlane(buffer, planeIndex, componentIndex), nil
}

// IOSurfaceGetBitOffsetOfComponentOfPlane.
//
// It panics if IOSurfaceGetBitOffsetOfComponentOfPlane is unavailable at run time;
// use [TryIOSurfaceGetBitOffsetOfComponentOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetBitOffsetOfComponentOfPlane(_:_:_:)
func IOSurfaceGetBitOffsetOfComponentOfPlane(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) uintptr {
	result, callErr := TryIOSurfaceGetBitOffsetOfComponentOfPlane(buffer, planeIndex, componentIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetBytesPerElement func(buffer IOSurfaceRef) uintptr
var _iOSurfaceGetBytesPerElementErr error

// TryIOSurfaceGetBytesPerElement is like [IOSurfaceGetBytesPerElement] but returns an error
// instead of panicking if IOSurfaceGetBytesPerElement is unavailable at run time.
func TryIOSurfaceGetBytesPerElement(buffer IOSurfaceRef) (uintptr, error) {
	if _iOSurfaceGetBytesPerElement == nil {
		return 0, symbolCallError("IOSurfaceGetBytesPerElement", "10.6", _iOSurfaceGetBytesPerElementErr)
	}
	return _iOSurfaceGetBytesPerElement(buffer), nil
}

// IOSurfaceGetBytesPerElement returns the length (in bytes) of each element in a particular buffer.
//
// It panics if IOSurfaceGetBytesPerElement is unavailable at run time;
// use [TryIOSurfaceGetBytesPerElement] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetBytesPerElement(_:)
func IOSurfaceGetBytesPerElement(buffer IOSurfaceRef) uintptr {
	result, callErr := TryIOSurfaceGetBytesPerElement(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetBytesPerElementOfPlane func(buffer IOSurfaceRef, planeIndex uintptr) uintptr
var _iOSurfaceGetBytesPerElementOfPlaneErr error

// TryIOSurfaceGetBytesPerElementOfPlane is like [IOSurfaceGetBytesPerElementOfPlane] but returns an error
// instead of panicking if IOSurfaceGetBytesPerElementOfPlane is unavailable at run time.
func TryIOSurfaceGetBytesPerElementOfPlane(buffer IOSurfaceRef, planeIndex uintptr) (uintptr, error) {
	if _iOSurfaceGetBytesPerElementOfPlane == nil {
		return 0, symbolCallError("IOSurfaceGetBytesPerElementOfPlane", "10.6", _iOSurfaceGetBytesPerElementOfPlaneErr)
	}
	return _iOSurfaceGetBytesPerElementOfPlane(buffer, planeIndex), nil
}

// IOSurfaceGetBytesPerElementOfPlane returns the size of each element (in bytes) in the specified plane.
//
// It panics if IOSurfaceGetBytesPerElementOfPlane is unavailable at run time;
// use [TryIOSurfaceGetBytesPerElementOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetBytesPerElementOfPlane(_:_:)
func IOSurfaceGetBytesPerElementOfPlane(buffer IOSurfaceRef, planeIndex uintptr) uintptr {
	result, callErr := TryIOSurfaceGetBytesPerElementOfPlane(buffer, planeIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetBytesPerRow func(buffer IOSurfaceRef) uintptr
var _iOSurfaceGetBytesPerRowErr error

// TryIOSurfaceGetBytesPerRow is like [IOSurfaceGetBytesPerRow] but returns an error
// instead of panicking if IOSurfaceGetBytesPerRow is unavailable at run time.
func TryIOSurfaceGetBytesPerRow(buffer IOSurfaceRef) (uintptr, error) {
	if _iOSurfaceGetBytesPerRow == nil {
		return 0, symbolCallError("IOSurfaceGetBytesPerRow", "10.6", _iOSurfaceGetBytesPerRowErr)
	}
	return _iOSurfaceGetBytesPerRow(buffer), nil
}

// IOSurfaceGetBytesPerRow returns the length (in bytes) of each row in a particular buffer.
//
// It panics if IOSurfaceGetBytesPerRow is unavailable at run time;
// use [TryIOSurfaceGetBytesPerRow] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetBytesPerRow(_:)
func IOSurfaceGetBytesPerRow(buffer IOSurfaceRef) uintptr {
	result, callErr := TryIOSurfaceGetBytesPerRow(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetBytesPerRowOfPlane func(buffer IOSurfaceRef, planeIndex uintptr) uintptr
var _iOSurfaceGetBytesPerRowOfPlaneErr error

// TryIOSurfaceGetBytesPerRowOfPlane is like [IOSurfaceGetBytesPerRowOfPlane] but returns an error
// instead of panicking if IOSurfaceGetBytesPerRowOfPlane is unavailable at run time.
func TryIOSurfaceGetBytesPerRowOfPlane(buffer IOSurfaceRef, planeIndex uintptr) (uintptr, error) {
	if _iOSurfaceGetBytesPerRowOfPlane == nil {
		return 0, symbolCallError("IOSurfaceGetBytesPerRowOfPlane", "10.6", _iOSurfaceGetBytesPerRowOfPlaneErr)
	}
	return _iOSurfaceGetBytesPerRowOfPlane(buffer, planeIndex), nil
}

// IOSurfaceGetBytesPerRowOfPlane returns the size of each row (in bytes) in the specified plane.
//
// It panics if IOSurfaceGetBytesPerRowOfPlane is unavailable at run time;
// use [TryIOSurfaceGetBytesPerRowOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetBytesPerRowOfPlane(_:_:)
func IOSurfaceGetBytesPerRowOfPlane(buffer IOSurfaceRef, planeIndex uintptr) uintptr {
	result, callErr := TryIOSurfaceGetBytesPerRowOfPlane(buffer, planeIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetElementHeight func(buffer IOSurfaceRef) uintptr
var _iOSurfaceGetElementHeightErr error

// TryIOSurfaceGetElementHeight is like [IOSurfaceGetElementHeight] but returns an error
// instead of panicking if IOSurfaceGetElementHeight is unavailable at run time.
func TryIOSurfaceGetElementHeight(buffer IOSurfaceRef) (uintptr, error) {
	if _iOSurfaceGetElementHeight == nil {
		return 0, symbolCallError("IOSurfaceGetElementHeight", "10.6", _iOSurfaceGetElementHeightErr)
	}
	return _iOSurfaceGetElementHeight(buffer), nil
}

// IOSurfaceGetElementHeight returns the height (in pixels) of each element in a particular buffer.
//
// It panics if IOSurfaceGetElementHeight is unavailable at run time;
// use [TryIOSurfaceGetElementHeight] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetElementHeight(_:)
func IOSurfaceGetElementHeight(buffer IOSurfaceRef) uintptr {
	result, callErr := TryIOSurfaceGetElementHeight(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetElementHeightOfPlane func(buffer IOSurfaceRef, planeIndex uintptr) uintptr
var _iOSurfaceGetElementHeightOfPlaneErr error

// TryIOSurfaceGetElementHeightOfPlane is like [IOSurfaceGetElementHeightOfPlane] but returns an error
// instead of panicking if IOSurfaceGetElementHeightOfPlane is unavailable at run time.
func TryIOSurfaceGetElementHeightOfPlane(buffer IOSurfaceRef, planeIndex uintptr) (uintptr, error) {
	if _iOSurfaceGetElementHeightOfPlane == nil {
		return 0, symbolCallError("IOSurfaceGetElementHeightOfPlane", "10.6", _iOSurfaceGetElementHeightOfPlaneErr)
	}
	return _iOSurfaceGetElementHeightOfPlane(buffer, planeIndex), nil
}

// IOSurfaceGetElementHeightOfPlane returns the height (in pixels) of each element in the specified plane.
//
// It panics if IOSurfaceGetElementHeightOfPlane is unavailable at run time;
// use [TryIOSurfaceGetElementHeightOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetElementHeightOfPlane(_:_:)
func IOSurfaceGetElementHeightOfPlane(buffer IOSurfaceRef, planeIndex uintptr) uintptr {
	result, callErr := TryIOSurfaceGetElementHeightOfPlane(buffer, planeIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetElementWidth func(buffer IOSurfaceRef) uintptr
var _iOSurfaceGetElementWidthErr error

// TryIOSurfaceGetElementWidth is like [IOSurfaceGetElementWidth] but returns an error
// instead of panicking if IOSurfaceGetElementWidth is unavailable at run time.
func TryIOSurfaceGetElementWidth(buffer IOSurfaceRef) (uintptr, error) {
	if _iOSurfaceGetElementWidth == nil {
		return 0, symbolCallError("IOSurfaceGetElementWidth", "10.6", _iOSurfaceGetElementWidthErr)
	}
	return _iOSurfaceGetElementWidth(buffer), nil
}

// IOSurfaceGetElementWidth returns the width (in pixels) of each element in a particular buffer.
//
// It panics if IOSurfaceGetElementWidth is unavailable at run time;
// use [TryIOSurfaceGetElementWidth] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetElementWidth(_:)
func IOSurfaceGetElementWidth(buffer IOSurfaceRef) uintptr {
	result, callErr := TryIOSurfaceGetElementWidth(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetElementWidthOfPlane func(buffer IOSurfaceRef, planeIndex uintptr) uintptr
var _iOSurfaceGetElementWidthOfPlaneErr error

// TryIOSurfaceGetElementWidthOfPlane is like [IOSurfaceGetElementWidthOfPlane] but returns an error
// instead of panicking if IOSurfaceGetElementWidthOfPlane is unavailable at run time.
func TryIOSurfaceGetElementWidthOfPlane(buffer IOSurfaceRef, planeIndex uintptr) (uintptr, error) {
	if _iOSurfaceGetElementWidthOfPlane == nil {
		return 0, symbolCallError("IOSurfaceGetElementWidthOfPlane", "10.6", _iOSurfaceGetElementWidthOfPlaneErr)
	}
	return _iOSurfaceGetElementWidthOfPlane(buffer, planeIndex), nil
}

// IOSurfaceGetElementWidthOfPlane returns the width (in pixels) of each element in the specified plane.
//
// It panics if IOSurfaceGetElementWidthOfPlane is unavailable at run time;
// use [TryIOSurfaceGetElementWidthOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetElementWidthOfPlane(_:_:)
func IOSurfaceGetElementWidthOfPlane(buffer IOSurfaceRef, planeIndex uintptr) uintptr {
	result, callErr := TryIOSurfaceGetElementWidthOfPlane(buffer, planeIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetHeight func(buffer IOSurfaceRef) uintptr
var _iOSurfaceGetHeightErr error

// TryIOSurfaceGetHeight is like [IOSurfaceGetHeight] but returns an error
// instead of panicking if IOSurfaceGetHeight is unavailable at run time.
func TryIOSurfaceGetHeight(buffer IOSurfaceRef) (uintptr, error) {
	if _iOSurfaceGetHeight == nil {
		return 0, symbolCallError("IOSurfaceGetHeight", "10.6", _iOSurfaceGetHeightErr)
	}
	return _iOSurfaceGetHeight(buffer), nil
}

// IOSurfaceGetHeight returns the height of the IOSurface buffer in pixels.
//
// It panics if IOSurfaceGetHeight is unavailable at run time;
// use [TryIOSurfaceGetHeight] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetHeight(_:)
func IOSurfaceGetHeight(buffer IOSurfaceRef) uintptr {
	result, callErr := TryIOSurfaceGetHeight(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetHeightOfPlane func(buffer IOSurfaceRef, planeIndex uintptr) uintptr
var _iOSurfaceGetHeightOfPlaneErr error

// TryIOSurfaceGetHeightOfPlane is like [IOSurfaceGetHeightOfPlane] but returns an error
// instead of panicking if IOSurfaceGetHeightOfPlane is unavailable at run time.
func TryIOSurfaceGetHeightOfPlane(buffer IOSurfaceRef, planeIndex uintptr) (uintptr, error) {
	if _iOSurfaceGetHeightOfPlane == nil {
		return 0, symbolCallError("IOSurfaceGetHeightOfPlane", "10.6", _iOSurfaceGetHeightOfPlaneErr)
	}
	return _iOSurfaceGetHeightOfPlane(buffer, planeIndex), nil
}

// IOSurfaceGetHeightOfPlane returns the height of the specified plane (in pixels).
//
// It panics if IOSurfaceGetHeightOfPlane is unavailable at run time;
// use [TryIOSurfaceGetHeightOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetHeightOfPlane(_:_:)
func IOSurfaceGetHeightOfPlane(buffer IOSurfaceRef, planeIndex uintptr) uintptr {
	result, callErr := TryIOSurfaceGetHeightOfPlane(buffer, planeIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetID func(buffer IOSurfaceRef) uint32
var _iOSurfaceGetIDErr error

// TryIOSurfaceGetID is like [IOSurfaceGetID] but returns an error
// instead of panicking if IOSurfaceGetID is unavailable at run time.
func TryIOSurfaceGetID(buffer IOSurfaceRef) (uint32, error) {
	if _iOSurfaceGetID == nil {
		return 0, symbolCallError("IOSurfaceGetID", "10.6", _iOSurfaceGetIDErr)
	}
	return _iOSurfaceGetID(buffer), nil
}

// IOSurfaceGetID retrieves the unique IOSurfaceID value for an IOSurface.
//
// It panics if IOSurfaceGetID is unavailable at run time;
// use [TryIOSurfaceGetID] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetID(_:)
func IOSurfaceGetID(buffer IOSurfaceRef) uint32 {
	result, callErr := TryIOSurfaceGetID(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetNameOfComponentOfPlane func(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) IOSurfaceComponentName
var _iOSurfaceGetNameOfComponentOfPlaneErr error

// TryIOSurfaceGetNameOfComponentOfPlane is like [IOSurfaceGetNameOfComponentOfPlane] but returns an error
// instead of panicking if IOSurfaceGetNameOfComponentOfPlane is unavailable at run time.
func TryIOSurfaceGetNameOfComponentOfPlane(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) (IOSurfaceComponentName, error) {
	if _iOSurfaceGetNameOfComponentOfPlane == nil {
		return *new(IOSurfaceComponentName), symbolCallError("IOSurfaceGetNameOfComponentOfPlane", "10.13", _iOSurfaceGetNameOfComponentOfPlaneErr)
	}
	return _iOSurfaceGetNameOfComponentOfPlane(buffer, planeIndex, componentIndex), nil
}

// IOSurfaceGetNameOfComponentOfPlane.
//
// It panics if IOSurfaceGetNameOfComponentOfPlane is unavailable at run time;
// use [TryIOSurfaceGetNameOfComponentOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetNameOfComponentOfPlane(_:_:_:)
func IOSurfaceGetNameOfComponentOfPlane(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) IOSurfaceComponentName {
	result, callErr := TryIOSurfaceGetNameOfComponentOfPlane(buffer, planeIndex, componentIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetNumberOfComponentsOfPlane func(buffer IOSurfaceRef, planeIndex uintptr) uintptr
var _iOSurfaceGetNumberOfComponentsOfPlaneErr error

// TryIOSurfaceGetNumberOfComponentsOfPlane is like [IOSurfaceGetNumberOfComponentsOfPlane] but returns an error
// instead of panicking if IOSurfaceGetNumberOfComponentsOfPlane is unavailable at run time.
func TryIOSurfaceGetNumberOfComponentsOfPlane(buffer IOSurfaceRef, planeIndex uintptr) (uintptr, error) {
	if _iOSurfaceGetNumberOfComponentsOfPlane == nil {
		return 0, symbolCallError("IOSurfaceGetNumberOfComponentsOfPlane", "10.13", _iOSurfaceGetNumberOfComponentsOfPlaneErr)
	}
	return _iOSurfaceGetNumberOfComponentsOfPlane(buffer, planeIndex), nil
}

// IOSurfaceGetNumberOfComponentsOfPlane.
//
// It panics if IOSurfaceGetNumberOfComponentsOfPlane is unavailable at run time;
// use [TryIOSurfaceGetNumberOfComponentsOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetNumberOfComponentsOfPlane(_:_:)
func IOSurfaceGetNumberOfComponentsOfPlane(buffer IOSurfaceRef, planeIndex uintptr) uintptr {
	result, callErr := TryIOSurfaceGetNumberOfComponentsOfPlane(buffer, planeIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetPixelFormat func(buffer IOSurfaceRef) uint32
var _iOSurfaceGetPixelFormatErr error

// TryIOSurfaceGetPixelFormat is like [IOSurfaceGetPixelFormat] but returns an error
// instead of panicking if IOSurfaceGetPixelFormat is unavailable at run time.
func TryIOSurfaceGetPixelFormat(buffer IOSurfaceRef) (uint32, error) {
	if _iOSurfaceGetPixelFormat == nil {
		return 0, symbolCallError("IOSurfaceGetPixelFormat", "10.6", _iOSurfaceGetPixelFormatErr)
	}
	return _iOSurfaceGetPixelFormat(buffer), nil
}

// IOSurfaceGetPixelFormat returns an unsigned integer that contains the traditional macOS buffer format.
//
// It panics if IOSurfaceGetPixelFormat is unavailable at run time;
// use [TryIOSurfaceGetPixelFormat] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetPixelFormat(_:)
func IOSurfaceGetPixelFormat(buffer IOSurfaceRef) uint32 {
	result, callErr := TryIOSurfaceGetPixelFormat(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetPlaneCount func(buffer IOSurfaceRef) uintptr
var _iOSurfaceGetPlaneCountErr error

// TryIOSurfaceGetPlaneCount is like [IOSurfaceGetPlaneCount] but returns an error
// instead of panicking if IOSurfaceGetPlaneCount is unavailable at run time.
func TryIOSurfaceGetPlaneCount(buffer IOSurfaceRef) (uintptr, error) {
	if _iOSurfaceGetPlaneCount == nil {
		return 0, symbolCallError("IOSurfaceGetPlaneCount", "10.6", _iOSurfaceGetPlaneCountErr)
	}
	return _iOSurfaceGetPlaneCount(buffer), nil
}

// IOSurfaceGetPlaneCount.
//
// It panics if IOSurfaceGetPlaneCount is unavailable at run time;
// use [TryIOSurfaceGetPlaneCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetPlaneCount(_:)
func IOSurfaceGetPlaneCount(buffer IOSurfaceRef) uintptr {
	result, callErr := TryIOSurfaceGetPlaneCount(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetPropertyAlignment func(property corefoundation.CFStringRef) uintptr
var _iOSurfaceGetPropertyAlignmentErr error

// TryIOSurfaceGetPropertyAlignment is like [IOSurfaceGetPropertyAlignment] but returns an error
// instead of panicking if IOSurfaceGetPropertyAlignment is unavailable at run time.
func TryIOSurfaceGetPropertyAlignment(property corefoundation.CFStringRef) (uintptr, error) {
	if _iOSurfaceGetPropertyAlignment == nil {
		return 0, symbolCallError("IOSurfaceGetPropertyAlignment", "10.6", _iOSurfaceGetPropertyAlignmentErr)
	}
	return _iOSurfaceGetPropertyAlignment(property), nil
}

// IOSurfaceGetPropertyAlignment returns the alignment requirements for a property (if any).
//
// It panics if IOSurfaceGetPropertyAlignment is unavailable at run time;
// use [TryIOSurfaceGetPropertyAlignment] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetPropertyAlignment(_:)
func IOSurfaceGetPropertyAlignment(property corefoundation.CFStringRef) uintptr {
	result, callErr := TryIOSurfaceGetPropertyAlignment(property)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetPropertyMaximum func(property corefoundation.CFStringRef) uintptr
var _iOSurfaceGetPropertyMaximumErr error

// TryIOSurfaceGetPropertyMaximum is like [IOSurfaceGetPropertyMaximum] but returns an error
// instead of panicking if IOSurfaceGetPropertyMaximum is unavailable at run time.
func TryIOSurfaceGetPropertyMaximum(property corefoundation.CFStringRef) (uintptr, error) {
	if _iOSurfaceGetPropertyMaximum == nil {
		return 0, symbolCallError("IOSurfaceGetPropertyMaximum", "10.6", _iOSurfaceGetPropertyMaximumErr)
	}
	return _iOSurfaceGetPropertyMaximum(property), nil
}

// IOSurfaceGetPropertyMaximum returns the maximum value for a given property that is guaranteed to be compatible with all of the current devices (GPUs, etc.) in the system.
//
// It panics if IOSurfaceGetPropertyMaximum is unavailable at run time;
// use [TryIOSurfaceGetPropertyMaximum] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetPropertyMaximum(_:)
func IOSurfaceGetPropertyMaximum(property corefoundation.CFStringRef) uintptr {
	result, callErr := TryIOSurfaceGetPropertyMaximum(property)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetRangeOfComponentOfPlane func(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) IOSurfaceComponentRange
var _iOSurfaceGetRangeOfComponentOfPlaneErr error

// TryIOSurfaceGetRangeOfComponentOfPlane is like [IOSurfaceGetRangeOfComponentOfPlane] but returns an error
// instead of panicking if IOSurfaceGetRangeOfComponentOfPlane is unavailable at run time.
func TryIOSurfaceGetRangeOfComponentOfPlane(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) (IOSurfaceComponentRange, error) {
	if _iOSurfaceGetRangeOfComponentOfPlane == nil {
		return *new(IOSurfaceComponentRange), symbolCallError("IOSurfaceGetRangeOfComponentOfPlane", "10.13", _iOSurfaceGetRangeOfComponentOfPlaneErr)
	}
	return _iOSurfaceGetRangeOfComponentOfPlane(buffer, planeIndex, componentIndex), nil
}

// IOSurfaceGetRangeOfComponentOfPlane.
//
// It panics if IOSurfaceGetRangeOfComponentOfPlane is unavailable at run time;
// use [TryIOSurfaceGetRangeOfComponentOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetRangeOfComponentOfPlane(_:_:_:)
func IOSurfaceGetRangeOfComponentOfPlane(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) IOSurfaceComponentRange {
	result, callErr := TryIOSurfaceGetRangeOfComponentOfPlane(buffer, planeIndex, componentIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetSeed func(buffer IOSurfaceRef) uint32
var _iOSurfaceGetSeedErr error

// TryIOSurfaceGetSeed is like [IOSurfaceGetSeed] but returns an error
// instead of panicking if IOSurfaceGetSeed is unavailable at run time.
func TryIOSurfaceGetSeed(buffer IOSurfaceRef) (uint32, error) {
	if _iOSurfaceGetSeed == nil {
		return 0, symbolCallError("IOSurfaceGetSeed", "10.6", _iOSurfaceGetSeedErr)
	}
	return _iOSurfaceGetSeed(buffer), nil
}

// IOSurfaceGetSeed.
//
// It panics if IOSurfaceGetSeed is unavailable at run time;
// use [TryIOSurfaceGetSeed] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetSeed(_:)
func IOSurfaceGetSeed(buffer IOSurfaceRef) uint32 {
	result, callErr := TryIOSurfaceGetSeed(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetSubsampling func(buffer IOSurfaceRef) IOSurfaceSubsampling
var _iOSurfaceGetSubsamplingErr error

// TryIOSurfaceGetSubsampling is like [IOSurfaceGetSubsampling] but returns an error
// instead of panicking if IOSurfaceGetSubsampling is unavailable at run time.
func TryIOSurfaceGetSubsampling(buffer IOSurfaceRef) (IOSurfaceSubsampling, error) {
	if _iOSurfaceGetSubsampling == nil {
		return *new(IOSurfaceSubsampling), symbolCallError("IOSurfaceGetSubsampling", "10.13", _iOSurfaceGetSubsamplingErr)
	}
	return _iOSurfaceGetSubsampling(buffer), nil
}

// IOSurfaceGetSubsampling.
//
// It panics if IOSurfaceGetSubsampling is unavailable at run time;
// use [TryIOSurfaceGetSubsampling] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetSubsampling(_:)
func IOSurfaceGetSubsampling(buffer IOSurfaceRef) IOSurfaceSubsampling {
	result, callErr := TryIOSurfaceGetSubsampling(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetTypeID func() uint
var _iOSurfaceGetTypeIDErr error

// TryIOSurfaceGetTypeID is like [IOSurfaceGetTypeID] but returns an error
// instead of panicking if IOSurfaceGetTypeID is unavailable at run time.
func TryIOSurfaceGetTypeID() (uint, error) {
	if _iOSurfaceGetTypeID == nil {
		return 0, symbolCallError("IOSurfaceGetTypeID", "10.6", _iOSurfaceGetTypeIDErr)
	}
	return _iOSurfaceGetTypeID(), nil
}

// IOSurfaceGetTypeID.
//
// It panics if IOSurfaceGetTypeID is unavailable at run time;
// use [TryIOSurfaceGetTypeID] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetTypeID()
func IOSurfaceGetTypeID() uint {
	result, callErr := TryIOSurfaceGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetTypeOfComponentOfPlane func(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) IOSurfaceComponentType
var _iOSurfaceGetTypeOfComponentOfPlaneErr error

// TryIOSurfaceGetTypeOfComponentOfPlane is like [IOSurfaceGetTypeOfComponentOfPlane] but returns an error
// instead of panicking if IOSurfaceGetTypeOfComponentOfPlane is unavailable at run time.
func TryIOSurfaceGetTypeOfComponentOfPlane(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) (IOSurfaceComponentType, error) {
	if _iOSurfaceGetTypeOfComponentOfPlane == nil {
		return *new(IOSurfaceComponentType), symbolCallError("IOSurfaceGetTypeOfComponentOfPlane", "10.13", _iOSurfaceGetTypeOfComponentOfPlaneErr)
	}
	return _iOSurfaceGetTypeOfComponentOfPlane(buffer, planeIndex, componentIndex), nil
}

// IOSurfaceGetTypeOfComponentOfPlane.
//
// It panics if IOSurfaceGetTypeOfComponentOfPlane is unavailable at run time;
// use [TryIOSurfaceGetTypeOfComponentOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetTypeOfComponentOfPlane(_:_:_:)
func IOSurfaceGetTypeOfComponentOfPlane(buffer IOSurfaceRef, planeIndex uintptr, componentIndex uintptr) IOSurfaceComponentType {
	result, callErr := TryIOSurfaceGetTypeOfComponentOfPlane(buffer, planeIndex, componentIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetUseCount func(buffer IOSurfaceRef) int32
var _iOSurfaceGetUseCountErr error

// TryIOSurfaceGetUseCount is like [IOSurfaceGetUseCount] but returns an error
// instead of panicking if IOSurfaceGetUseCount is unavailable at run time.
func TryIOSurfaceGetUseCount(buffer IOSurfaceRef) (int32, error) {
	if _iOSurfaceGetUseCount == nil {
		return 0, symbolCallError("IOSurfaceGetUseCount", "10.6", _iOSurfaceGetUseCountErr)
	}
	return _iOSurfaceGetUseCount(buffer), nil
}

// IOSurfaceGetUseCount returns the per-process usage count for an IOSurface.
//
// It panics if IOSurfaceGetUseCount is unavailable at run time;
// use [TryIOSurfaceGetUseCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetUseCount(_:)
func IOSurfaceGetUseCount(buffer IOSurfaceRef) int32 {
	result, callErr := TryIOSurfaceGetUseCount(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetWidth func(buffer IOSurfaceRef) uintptr
var _iOSurfaceGetWidthErr error

// TryIOSurfaceGetWidth is like [IOSurfaceGetWidth] but returns an error
// instead of panicking if IOSurfaceGetWidth is unavailable at run time.
func TryIOSurfaceGetWidth(buffer IOSurfaceRef) (uintptr, error) {
	if _iOSurfaceGetWidth == nil {
		return 0, symbolCallError("IOSurfaceGetWidth", "10.6", _iOSurfaceGetWidthErr)
	}
	return _iOSurfaceGetWidth(buffer), nil
}

// IOSurfaceGetWidth returns the width of the IOSurface buffer in pixels.
//
// It panics if IOSurfaceGetWidth is unavailable at run time;
// use [TryIOSurfaceGetWidth] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetWidth(_:)
func IOSurfaceGetWidth(buffer IOSurfaceRef) uintptr {
	result, callErr := TryIOSurfaceGetWidth(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceGetWidthOfPlane func(buffer IOSurfaceRef, planeIndex uintptr) uintptr
var _iOSurfaceGetWidthOfPlaneErr error

// TryIOSurfaceGetWidthOfPlane is like [IOSurfaceGetWidthOfPlane] but returns an error
// instead of panicking if IOSurfaceGetWidthOfPlane is unavailable at run time.
func TryIOSurfaceGetWidthOfPlane(buffer IOSurfaceRef, planeIndex uintptr) (uintptr, error) {
	if _iOSurfaceGetWidthOfPlane == nil {
		return 0, symbolCallError("IOSurfaceGetWidthOfPlane", "10.6", _iOSurfaceGetWidthOfPlaneErr)
	}
	return _iOSurfaceGetWidthOfPlane(buffer, planeIndex), nil
}

// IOSurfaceGetWidthOfPlane returns the width of the specified plane (in pixels).
//
// It panics if IOSurfaceGetWidthOfPlane is unavailable at run time;
// use [TryIOSurfaceGetWidthOfPlane] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceGetWidthOfPlane(_:_:)
func IOSurfaceGetWidthOfPlane(buffer IOSurfaceRef, planeIndex uintptr) uintptr {
	result, callErr := TryIOSurfaceGetWidthOfPlane(buffer, planeIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceIncrementUseCount func(buffer IOSurfaceRef)
var _iOSurfaceIncrementUseCountErr error

// TryIOSurfaceIncrementUseCount is like [IOSurfaceIncrementUseCount] but returns an error
// instead of panicking if IOSurfaceIncrementUseCount is unavailable at run time.
func TryIOSurfaceIncrementUseCount(buffer IOSurfaceRef) error {
	if _iOSurfaceIncrementUseCount == nil {
		return symbolCallError("IOSurfaceIncrementUseCount", "10.6", _iOSurfaceIncrementUseCountErr)
	}
	_iOSurfaceIncrementUseCount(buffer)
	return nil
}

// IOSurfaceIncrementUseCount increments the per-process usage count for an IOSurface.
//
// It panics if IOSurfaceIncrementUseCount is unavailable at run time;
// use [TryIOSurfaceIncrementUseCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceIncrementUseCount(_:)
func IOSurfaceIncrementUseCount(buffer IOSurfaceRef) {
	if callErr := TryIOSurfaceIncrementUseCount(buffer); callErr != nil {
		panic(callErr)
	}
}

var _iOSurfaceIsInUse func(buffer IOSurfaceRef) bool
var _iOSurfaceIsInUseErr error

// TryIOSurfaceIsInUse is like [IOSurfaceIsInUse] but returns an error
// instead of panicking if IOSurfaceIsInUse is unavailable at run time.
func TryIOSurfaceIsInUse(buffer IOSurfaceRef) (bool, error) {
	if _iOSurfaceIsInUse == nil {
		return false, symbolCallError("IOSurfaceIsInUse", "10.6", _iOSurfaceIsInUseErr)
	}
	return _iOSurfaceIsInUse(buffer), nil
}

// IOSurfaceIsInUse returns true of an IOSurface is in use by any process in the system, otherwise false.
//
// It panics if IOSurfaceIsInUse is unavailable at run time;
// use [TryIOSurfaceIsInUse] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceIsInUse(_:)
func IOSurfaceIsInUse(buffer IOSurfaceRef) bool {
	result, callErr := TryIOSurfaceIsInUse(buffer)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceLock func(buffer IOSurfaceRef, options IOSurfaceLockOptions, seed *uint32) int32
var _iOSurfaceLockErr error

// TryIOSurfaceLock is like [IOSurfaceLock] but returns an error
// instead of panicking if IOSurfaceLock is unavailable at run time.
func TryIOSurfaceLock(buffer IOSurfaceRef, options IOSurfaceLockOptions, seed *uint32) (int32, error) {
	if _iOSurfaceLock == nil {
		return 0, symbolCallError("IOSurfaceLock", "10.6", _iOSurfaceLockErr)
	}
	return _iOSurfaceLock(buffer, options, seed), nil
}

// IOSurfaceLock “Lock” an IOSurface for reading or writing.
//
// It panics if IOSurfaceLock is unavailable at run time;
// use [TryIOSurfaceLock] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceLock(_:_:_:)
func IOSurfaceLock(buffer IOSurfaceRef, options IOSurfaceLockOptions, seed *uint32) int32 {
	result, callErr := TryIOSurfaceLock(buffer, options, seed)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceLookup func(csid uint32) IOSurfaceRef
var _iOSurfaceLookupErr error

// TryIOSurfaceLookup is like [IOSurfaceLookup] but returns an error
// instead of panicking if IOSurfaceLookup is unavailable at run time.
func TryIOSurfaceLookup(csid uint32) (IOSurfaceRef, error) {
	if _iOSurfaceLookup == nil {
		return *new(IOSurfaceRef), symbolCallError("IOSurfaceLookup", "10.6", _iOSurfaceLookupErr)
	}
	return _iOSurfaceLookup(csid), nil
}

// IOSurfaceLookup performs an atomic lookup and retain of an IOSurface by its IOSurfaceID.
//
// It panics if IOSurfaceLookup is unavailable at run time;
// use [TryIOSurfaceLookup] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceLookup(_:)
func IOSurfaceLookup(csid uint32) IOSurfaceRef {
	result, callErr := TryIOSurfaceLookup(csid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceLookupFromMachPort func(port uint32) IOSurfaceRef
var _iOSurfaceLookupFromMachPortErr error

// TryIOSurfaceLookupFromMachPort is like [IOSurfaceLookupFromMachPort] but returns an error
// instead of panicking if IOSurfaceLookupFromMachPort is unavailable at run time.
func TryIOSurfaceLookupFromMachPort(port uint32) (IOSurfaceRef, error) {
	if _iOSurfaceLookupFromMachPort == nil {
		return *new(IOSurfaceRef), symbolCallError("IOSurfaceLookupFromMachPort", "10.6", _iOSurfaceLookupFromMachPortErr)
	}
	return _iOSurfaceLookupFromMachPort(port), nil
}

// IOSurfaceLookupFromMachPort recreates an IOSurfaceRef from a mach port.
//
// It panics if IOSurfaceLookupFromMachPort is unavailable at run time;
// use [TryIOSurfaceLookupFromMachPort] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceLookupFromMachPort(_:)
func IOSurfaceLookupFromMachPort(port uint32) IOSurfaceRef {
	result, callErr := TryIOSurfaceLookupFromMachPort(port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceLookupFromXPCObject func(xobj xpc.Xpc_object_t) IOSurfaceRef
var _iOSurfaceLookupFromXPCObjectErr error

// TryIOSurfaceLookupFromXPCObject is like [IOSurfaceLookupFromXPCObject] but returns an error
// instead of panicking if IOSurfaceLookupFromXPCObject is unavailable at run time.
func TryIOSurfaceLookupFromXPCObject(xobj xpc.Xpc_object_t) (IOSurfaceRef, error) {
	if _iOSurfaceLookupFromXPCObject == nil {
		return *new(IOSurfaceRef), symbolCallError("IOSurfaceLookupFromXPCObject", "10.7", _iOSurfaceLookupFromXPCObjectErr)
	}
	return _iOSurfaceLookupFromXPCObject(xobj), nil
}

// IOSurfaceLookupFromXPCObject.
//
// It panics if IOSurfaceLookupFromXPCObject is unavailable at run time;
// use [TryIOSurfaceLookupFromXPCObject] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceLookupFromXPCObject(_:)
func IOSurfaceLookupFromXPCObject(xobj xpc.Xpc_object_t) IOSurfaceRef {
	result, callErr := TryIOSurfaceLookupFromXPCObject(xobj)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceRemoveAllValues func(buffer IOSurfaceRef)
var _iOSurfaceRemoveAllValuesErr error

// TryIOSurfaceRemoveAllValues is like [IOSurfaceRemoveAllValues] but returns an error
// instead of panicking if IOSurfaceRemoveAllValues is unavailable at run time.
func TryIOSurfaceRemoveAllValues(buffer IOSurfaceRef) error {
	if _iOSurfaceRemoveAllValues == nil {
		return symbolCallError("IOSurfaceRemoveAllValues", "10.6", _iOSurfaceRemoveAllValuesErr)
	}
	_iOSurfaceRemoveAllValues(buffer)
	return nil
}

// IOSurfaceRemoveAllValues.
//
// It panics if IOSurfaceRemoveAllValues is unavailable at run time;
// use [TryIOSurfaceRemoveAllValues] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceRemoveAllValues(_:)
func IOSurfaceRemoveAllValues(buffer IOSurfaceRef) {
	if callErr := TryIOSurfaceRemoveAllValues(buffer); callErr != nil {
		panic(callErr)
	}
}

var _iOSurfaceRemoveValue func(buffer IOSurfaceRef, key corefoundation.CFStringRef)
var _iOSurfaceRemoveValueErr error

// TryIOSurfaceRemoveValue is like [IOSurfaceRemoveValue] but returns an error
// instead of panicking if IOSurfaceRemoveValue is unavailable at run time.
func TryIOSurfaceRemoveValue(buffer IOSurfaceRef, key corefoundation.CFStringRef) error {
	if _iOSurfaceRemoveValue == nil {
		return symbolCallError("IOSurfaceRemoveValue", "10.6", _iOSurfaceRemoveValueErr)
	}
	_iOSurfaceRemoveValue(buffer, key)
	return nil
}

// IOSurfaceRemoveValue deletes a value in the dictionary associated with the buffer.
//
// It panics if IOSurfaceRemoveValue is unavailable at run time;
// use [TryIOSurfaceRemoveValue] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceRemoveValue(_:_:)
func IOSurfaceRemoveValue(buffer IOSurfaceRef, key corefoundation.CFStringRef) {
	if callErr := TryIOSurfaceRemoveValue(buffer, key); callErr != nil {
		panic(callErr)
	}
}

var _iOSurfaceSetOwnershipIdentity func(buffer IOSurfaceRef, task_id_token kernel.Task_id_token_t, newLedgerTag int32, newLedgerOptions uint32) int32
var _iOSurfaceSetOwnershipIdentityErr error

// TryIOSurfaceSetOwnershipIdentity is like [IOSurfaceSetOwnershipIdentity] but returns an error
// instead of panicking if IOSurfaceSetOwnershipIdentity is unavailable at run time.
func TryIOSurfaceSetOwnershipIdentity(buffer IOSurfaceRef, task_id_token kernel.Task_id_token_t, newLedgerTag int32, newLedgerOptions uint32) (int32, error) {
	if _iOSurfaceSetOwnershipIdentity == nil {
		return 0, symbolCallError("IOSurfaceSetOwnershipIdentity", "14.4", _iOSurfaceSetOwnershipIdentityErr)
	}
	return _iOSurfaceSetOwnershipIdentity(buffer, task_id_token, newLedgerTag, newLedgerOptions), nil
}

// IOSurfaceSetOwnershipIdentity.
//
// It panics if IOSurfaceSetOwnershipIdentity is unavailable at run time;
// use [TryIOSurfaceSetOwnershipIdentity] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceSetOwnershipIdentity(_:_:_:_:)
func IOSurfaceSetOwnershipIdentity(buffer IOSurfaceRef, task_id_token kernel.Task_id_token_t, newLedgerTag int32, newLedgerOptions uint32) int32 {
	result, callErr := TryIOSurfaceSetOwnershipIdentity(buffer, task_id_token, newLedgerTag, newLedgerOptions)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceSetPurgeable func(buffer IOSurfaceRef, newState uint32, oldState *uint32) int32
var _iOSurfaceSetPurgeableErr error

// TryIOSurfaceSetPurgeable is like [IOSurfaceSetPurgeable] but returns an error
// instead of panicking if IOSurfaceSetPurgeable is unavailable at run time.
func TryIOSurfaceSetPurgeable(buffer IOSurfaceRef, newState uint32, oldState *uint32) (int32, error) {
	if _iOSurfaceSetPurgeable == nil {
		return 0, symbolCallError("IOSurfaceSetPurgeable", "10.12", _iOSurfaceSetPurgeableErr)
	}
	return _iOSurfaceSetPurgeable(buffer, newState, oldState), nil
}

// IOSurfaceSetPurgeable.
//
// It panics if IOSurfaceSetPurgeable is unavailable at run time;
// use [TryIOSurfaceSetPurgeable] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceSetPurgeable(_:_:_:)
func IOSurfaceSetPurgeable(buffer IOSurfaceRef, newState uint32, oldState *uint32) int32 {
	result, callErr := TryIOSurfaceSetPurgeable(buffer, newState, oldState)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOSurfaceSetValue func(buffer IOSurfaceRef, key corefoundation.CFStringRef, value corefoundation.CFTypeRef)
var _iOSurfaceSetValueErr error

// TryIOSurfaceSetValue is like [IOSurfaceSetValue] but returns an error
// instead of panicking if IOSurfaceSetValue is unavailable at run time.
func TryIOSurfaceSetValue(buffer IOSurfaceRef, key corefoundation.CFStringRef, value corefoundation.CFTypeRef) error {
	if _iOSurfaceSetValue == nil {
		return symbolCallError("IOSurfaceSetValue", "10.6", _iOSurfaceSetValueErr)
	}
	_iOSurfaceSetValue(buffer, key, value)
	return nil
}

// IOSurfaceSetValue sets a value in the dictionary associated with the buffer.
//
// It panics if IOSurfaceSetValue is unavailable at run time;
// use [TryIOSurfaceSetValue] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceSetValue(_:_:_:)
func IOSurfaceSetValue(buffer IOSurfaceRef, key corefoundation.CFStringRef, value corefoundation.CFTypeRef) {
	if callErr := TryIOSurfaceSetValue(buffer, key, value); callErr != nil {
		panic(callErr)
	}
}

var _iOSurfaceSetValues func(buffer IOSurfaceRef, keysAndValues corefoundation.CFDictionaryRef)
var _iOSurfaceSetValuesErr error

// TryIOSurfaceSetValues is like [IOSurfaceSetValues] but returns an error
// instead of panicking if IOSurfaceSetValues is unavailable at run time.
func TryIOSurfaceSetValues(buffer IOSurfaceRef, keysAndValues corefoundation.CFDictionaryRef) error {
	if _iOSurfaceSetValues == nil {
		return symbolCallError("IOSurfaceSetValues", "10.6", _iOSurfaceSetValuesErr)
	}
	_iOSurfaceSetValues(buffer, keysAndValues)
	return nil
}

// IOSurfaceSetValues.
//
// It panics if IOSurfaceSetValues is unavailable at run time;
// use [TryIOSurfaceSetValues] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceSetValues(_:_:)
func IOSurfaceSetValues(buffer IOSurfaceRef, keysAndValues corefoundation.CFDictionaryRef) {
	if callErr := TryIOSurfaceSetValues(buffer, keysAndValues); callErr != nil {
		panic(callErr)
	}
}

var _iOSurfaceUnlock func(buffer IOSurfaceRef, options IOSurfaceLockOptions, seed *uint32) int32
var _iOSurfaceUnlockErr error

// TryIOSurfaceUnlock is like [IOSurfaceUnlock] but returns an error
// instead of panicking if IOSurfaceUnlock is unavailable at run time.
func TryIOSurfaceUnlock(buffer IOSurfaceRef, options IOSurfaceLockOptions, seed *uint32) (int32, error) {
	if _iOSurfaceUnlock == nil {
		return 0, symbolCallError("IOSurfaceUnlock", "10.6", _iOSurfaceUnlockErr)
	}
	return _iOSurfaceUnlock(buffer, options, seed), nil
}

// IOSurfaceUnlock “Unlock” an IOSurface for reading or writing.
//
// It panics if IOSurfaceUnlock is unavailable at run time;
// use [TryIOSurfaceUnlock] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOSurface/IOSurfaceUnlock(_:_:_:)
func IOSurfaceUnlock(buffer IOSurfaceRef, options IOSurfaceLockOptions, seed *uint32) int32 {
	result, callErr := TryIOSurfaceUnlock(buffer, options, seed)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_iOSurfaceAlignProperty, &_iOSurfaceAlignPropertyErr, frameworkHandle, "IOSurfaceAlignProperty", "10.6")
	registerFunc(&_iOSurfaceAllowsPixelSizeCasting, &_iOSurfaceAllowsPixelSizeCastingErr, frameworkHandle, "IOSurfaceAllowsPixelSizeCasting", "10.12")
	registerFunc(&_iOSurfaceCopyAllValues, &_iOSurfaceCopyAllValuesErr, frameworkHandle, "IOSurfaceCopyAllValues", "10.6")
	registerFunc(&_iOSurfaceCopyValue, &_iOSurfaceCopyValueErr, frameworkHandle, "IOSurfaceCopyValue", "10.6")
	registerFunc(&_iOSurfaceCreate, &_iOSurfaceCreateErr, frameworkHandle, "IOSurfaceCreate", "10.6")
	registerFunc(&_iOSurfaceCreateMachPort, &_iOSurfaceCreateMachPortErr, frameworkHandle, "IOSurfaceCreateMachPort", "10.6")
	registerFunc(&_iOSurfaceCreateXPCObject, &_iOSurfaceCreateXPCObjectErr, frameworkHandle, "IOSurfaceCreateXPCObject", "10.7")
	registerFunc(&_iOSurfaceDecrementUseCount, &_iOSurfaceDecrementUseCountErr, frameworkHandle, "IOSurfaceDecrementUseCount", "10.6")
	registerFunc(&_iOSurfaceGetAllocSize, &_iOSurfaceGetAllocSizeErr, frameworkHandle, "IOSurfaceGetAllocSize", "10.6")
	registerFunc(&_iOSurfaceGetBaseAddress, &_iOSurfaceGetBaseAddressErr, frameworkHandle, "IOSurfaceGetBaseAddress", "10.6")
	registerFunc(&_iOSurfaceGetBaseAddressOfPlane, &_iOSurfaceGetBaseAddressOfPlaneErr, frameworkHandle, "IOSurfaceGetBaseAddressOfPlane", "10.6")
	registerFunc(&_iOSurfaceGetBitDepthOfComponentOfPlane, &_iOSurfaceGetBitDepthOfComponentOfPlaneErr, frameworkHandle, "IOSurfaceGetBitDepthOfComponentOfPlane", "10.13")
	registerFunc(&_iOSurfaceGetBitOffsetOfComponentOfPlane, &_iOSurfaceGetBitOffsetOfComponentOfPlaneErr, frameworkHandle, "IOSurfaceGetBitOffsetOfComponentOfPlane", "10.13")
	registerFunc(&_iOSurfaceGetBytesPerElement, &_iOSurfaceGetBytesPerElementErr, frameworkHandle, "IOSurfaceGetBytesPerElement", "10.6")
	registerFunc(&_iOSurfaceGetBytesPerElementOfPlane, &_iOSurfaceGetBytesPerElementOfPlaneErr, frameworkHandle, "IOSurfaceGetBytesPerElementOfPlane", "10.6")
	registerFunc(&_iOSurfaceGetBytesPerRow, &_iOSurfaceGetBytesPerRowErr, frameworkHandle, "IOSurfaceGetBytesPerRow", "10.6")
	registerFunc(&_iOSurfaceGetBytesPerRowOfPlane, &_iOSurfaceGetBytesPerRowOfPlaneErr, frameworkHandle, "IOSurfaceGetBytesPerRowOfPlane", "10.6")
	registerFunc(&_iOSurfaceGetElementHeight, &_iOSurfaceGetElementHeightErr, frameworkHandle, "IOSurfaceGetElementHeight", "10.6")
	registerFunc(&_iOSurfaceGetElementHeightOfPlane, &_iOSurfaceGetElementHeightOfPlaneErr, frameworkHandle, "IOSurfaceGetElementHeightOfPlane", "10.6")
	registerFunc(&_iOSurfaceGetElementWidth, &_iOSurfaceGetElementWidthErr, frameworkHandle, "IOSurfaceGetElementWidth", "10.6")
	registerFunc(&_iOSurfaceGetElementWidthOfPlane, &_iOSurfaceGetElementWidthOfPlaneErr, frameworkHandle, "IOSurfaceGetElementWidthOfPlane", "10.6")
	registerFunc(&_iOSurfaceGetHeight, &_iOSurfaceGetHeightErr, frameworkHandle, "IOSurfaceGetHeight", "10.6")
	registerFunc(&_iOSurfaceGetHeightOfPlane, &_iOSurfaceGetHeightOfPlaneErr, frameworkHandle, "IOSurfaceGetHeightOfPlane", "10.6")
	registerFunc(&_iOSurfaceGetID, &_iOSurfaceGetIDErr, frameworkHandle, "IOSurfaceGetID", "10.6")
	registerFunc(&_iOSurfaceGetNameOfComponentOfPlane, &_iOSurfaceGetNameOfComponentOfPlaneErr, frameworkHandle, "IOSurfaceGetNameOfComponentOfPlane", "10.13")
	registerFunc(&_iOSurfaceGetNumberOfComponentsOfPlane, &_iOSurfaceGetNumberOfComponentsOfPlaneErr, frameworkHandle, "IOSurfaceGetNumberOfComponentsOfPlane", "10.13")
	registerFunc(&_iOSurfaceGetPixelFormat, &_iOSurfaceGetPixelFormatErr, frameworkHandle, "IOSurfaceGetPixelFormat", "10.6")
	registerFunc(&_iOSurfaceGetPlaneCount, &_iOSurfaceGetPlaneCountErr, frameworkHandle, "IOSurfaceGetPlaneCount", "10.6")
	registerFunc(&_iOSurfaceGetPropertyAlignment, &_iOSurfaceGetPropertyAlignmentErr, frameworkHandle, "IOSurfaceGetPropertyAlignment", "10.6")
	registerFunc(&_iOSurfaceGetPropertyMaximum, &_iOSurfaceGetPropertyMaximumErr, frameworkHandle, "IOSurfaceGetPropertyMaximum", "10.6")
	registerFunc(&_iOSurfaceGetRangeOfComponentOfPlane, &_iOSurfaceGetRangeOfComponentOfPlaneErr, frameworkHandle, "IOSurfaceGetRangeOfComponentOfPlane", "10.13")
	registerFunc(&_iOSurfaceGetSeed, &_iOSurfaceGetSeedErr, frameworkHandle, "IOSurfaceGetSeed", "10.6")
	registerFunc(&_iOSurfaceGetSubsampling, &_iOSurfaceGetSubsamplingErr, frameworkHandle, "IOSurfaceGetSubsampling", "10.13")
	registerFunc(&_iOSurfaceGetTypeID, &_iOSurfaceGetTypeIDErr, frameworkHandle, "IOSurfaceGetTypeID", "10.6")
	registerFunc(&_iOSurfaceGetTypeOfComponentOfPlane, &_iOSurfaceGetTypeOfComponentOfPlaneErr, frameworkHandle, "IOSurfaceGetTypeOfComponentOfPlane", "10.13")
	registerFunc(&_iOSurfaceGetUseCount, &_iOSurfaceGetUseCountErr, frameworkHandle, "IOSurfaceGetUseCount", "10.6")
	registerFunc(&_iOSurfaceGetWidth, &_iOSurfaceGetWidthErr, frameworkHandle, "IOSurfaceGetWidth", "10.6")
	registerFunc(&_iOSurfaceGetWidthOfPlane, &_iOSurfaceGetWidthOfPlaneErr, frameworkHandle, "IOSurfaceGetWidthOfPlane", "10.6")
	registerFunc(&_iOSurfaceIncrementUseCount, &_iOSurfaceIncrementUseCountErr, frameworkHandle, "IOSurfaceIncrementUseCount", "10.6")
	registerFunc(&_iOSurfaceIsInUse, &_iOSurfaceIsInUseErr, frameworkHandle, "IOSurfaceIsInUse", "10.6")
	registerFunc(&_iOSurfaceLock, &_iOSurfaceLockErr, frameworkHandle, "IOSurfaceLock", "10.6")
	registerFunc(&_iOSurfaceLookup, &_iOSurfaceLookupErr, frameworkHandle, "IOSurfaceLookup", "10.6")
	registerFunc(&_iOSurfaceLookupFromMachPort, &_iOSurfaceLookupFromMachPortErr, frameworkHandle, "IOSurfaceLookupFromMachPort", "10.6")
	registerFunc(&_iOSurfaceLookupFromXPCObject, &_iOSurfaceLookupFromXPCObjectErr, frameworkHandle, "IOSurfaceLookupFromXPCObject", "10.7")
	registerFunc(&_iOSurfaceRemoveAllValues, &_iOSurfaceRemoveAllValuesErr, frameworkHandle, "IOSurfaceRemoveAllValues", "10.6")
	registerFunc(&_iOSurfaceRemoveValue, &_iOSurfaceRemoveValueErr, frameworkHandle, "IOSurfaceRemoveValue", "10.6")
	registerFunc(&_iOSurfaceSetOwnershipIdentity, &_iOSurfaceSetOwnershipIdentityErr, frameworkHandle, "IOSurfaceSetOwnershipIdentity", "14.4")
	registerFunc(&_iOSurfaceSetPurgeable, &_iOSurfaceSetPurgeableErr, frameworkHandle, "IOSurfaceSetPurgeable", "10.12")
	registerFunc(&_iOSurfaceSetValue, &_iOSurfaceSetValueErr, frameworkHandle, "IOSurfaceSetValue", "10.6")
	registerFunc(&_iOSurfaceSetValues, &_iOSurfaceSetValuesErr, frameworkHandle, "IOSurfaceSetValues", "10.6")
	registerFunc(&_iOSurfaceUnlock, &_iOSurfaceUnlockErr, frameworkHandle, "IOSurfaceUnlock", "10.6")
}
