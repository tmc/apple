// Code generated from Apple documentation for Metal. DO NOT EDIT.

package metal

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/internal/appleffi"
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
		return fmt.Sprintf("Metal: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("Metal: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("Metal: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("Metal: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in Metal, whether or not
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
		return 0, fmt.Errorf("Metal: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the Metal C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the Metal C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the Metal symbol name into fptr, which must be a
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
			err = fmt.Errorf("Metal: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _mTLCopyAllDevices func() objc.ID
var _mTLCopyAllDevicesErr error

// TryMTLCopyAllDevices is like [MTLCopyAllDevices] but returns an error
// instead of panicking if MTLCopyAllDevices is unavailable at run time.
func TryMTLCopyAllDevices() ([]MTLDeviceObject, error) {
	if _mTLCopyAllDevices == nil {
		return nil, symbolCallError("MTLCopyAllDevices", "10.11", _mTLCopyAllDevicesErr)
	}
	arrID := _mTLCopyAllDevices()
	if arrID == 0 {
		return nil, nil
	}
	count := objc.Send[uint](arrID, objc.Sel("count"))
	result := make([]MTLDeviceObject, count)
	for i := uint(0); i < count; i++ {
		elemID := objc.Send[objc.ID](arrID, objc.Sel("objectAtIndex:"), i)
		result[i] = MTLDeviceObjectFromID(elemID)
	}
	return result, nil
}

// MTLCopyAllDevices returns an array of all the Metal device instances in the system.
//
// It panics if MTLCopyAllDevices is unavailable at run time;
// use [TryMTLCopyAllDevices] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/Metal/MTLCopyAllDevices()
func MTLCopyAllDevices() []MTLDeviceObject {
	result, callErr := TryMTLCopyAllDevices()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mTLCopyAllDevicesWithObserver func(observer objectivec.Object, handler unsafe.Pointer) objc.ID
var _mTLCopyAllDevicesWithObserverErr error

// TryMTLCopyAllDevicesWithObserver is like [MTLCopyAllDevicesWithObserver] but returns an error
// instead of panicking if MTLCopyAllDevicesWithObserver is unavailable at run time.
func TryMTLCopyAllDevicesWithObserver(observer objectivec.Object, handler MTLDeviceNotificationHandler) ([]MTLDeviceObject, error) {
	if _mTLCopyAllDevicesWithObserver == nil {
		return nil, symbolCallError("MTLCopyAllDevicesWithObserver", "10.13", _mTLCopyAllDevicesWithObserverErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 objc.ID, blockArg1 objc.ID) {
		handler(MTLDeviceObjectFromID(blockArg0), objc.IDToString(blockArg1))
	})
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	arrID := _mTLCopyAllDevicesWithObserver(observer, _block0)
	if arrID == 0 {
		return nil, nil
	}
	count := objc.Send[uint](arrID, objc.Sel("count"))
	result := make([]MTLDeviceObject, count)
	for i := uint(0); i < count; i++ {
		elemID := objc.Send[objc.ID](arrID, objc.Sel("objectAtIndex:"), i)
		result[i] = MTLDeviceObjectFromID(elemID)
	}
	return result, nil
}

// MTLCopyAllDevicesWithObserver returns an array of all the Metal GPU devices in the system and registers a notification handler that Metal calls when the device list changes.
//
// It panics if MTLCopyAllDevicesWithObserver is unavailable at run time;
// use [TryMTLCopyAllDevicesWithObserver] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/Metal/MTLCopyAllDevicesWithObserver
func MTLCopyAllDevicesWithObserver(observer objectivec.Object, handler MTLDeviceNotificationHandler) []MTLDeviceObject {
	result, callErr := TryMTLCopyAllDevicesWithObserver(observer, handler)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mTLCreateSystemDefaultDevice func() unsafe.Pointer
var _mTLCreateSystemDefaultDeviceErr error

// TryMTLCreateSystemDefaultDevice is like [MTLCreateSystemDefaultDevice] but returns an error
// instead of panicking if MTLCreateSystemDefaultDevice is unavailable at run time.
func TryMTLCreateSystemDefaultDevice() (MTLDeviceObject, error) {
	if _mTLCreateSystemDefaultDevice == nil {
		return *new(MTLDeviceObject), symbolCallError("MTLCreateSystemDefaultDevice", "10.11", _mTLCreateSystemDefaultDeviceErr)
	}
	rv := _mTLCreateSystemDefaultDevice()
	return MTLDeviceObjectFromID(objc.IDFrom(rv)), nil
}

// MTLCreateSystemDefaultDevice returns the device instance Metal selects as the default.
//
// It panics if MTLCreateSystemDefaultDevice is unavailable at run time;
// use [TryMTLCreateSystemDefaultDevice] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/Metal/MTLCreateSystemDefaultDevice()
func MTLCreateSystemDefaultDevice() MTLDeviceObject {
	result, callErr := TryMTLCreateSystemDefaultDevice()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mTLIOCompressionContextAppendData func(context MTLIOCompressionContext, data unsafe.Pointer, size uintptr)
var _mTLIOCompressionContextAppendDataErr error

// TryMTLIOCompressionContextAppendData is like [MTLIOCompressionContextAppendData] but returns an error
// instead of panicking if MTLIOCompressionContextAppendData is unavailable at run time.
func TryMTLIOCompressionContextAppendData(context MTLIOCompressionContext, data unsafe.Pointer, size uintptr) error {
	if _mTLIOCompressionContextAppendData == nil {
		return symbolCallError("MTLIOCompressionContextAppendData", "13.0", _mTLIOCompressionContextAppendDataErr)
	}
	_mTLIOCompressionContextAppendData(context, data, size)
	return nil
}

// MTLIOCompressionContextAppendData adds data to a compression context.
//
// It panics if MTLIOCompressionContextAppendData is unavailable at run time;
// use [TryMTLIOCompressionContextAppendData] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/Metal/MTLIOCompressionContextAppendData(_:_:_:)
func MTLIOCompressionContextAppendData(context MTLIOCompressionContext, data unsafe.Pointer, size uintptr) {
	if callErr := TryMTLIOCompressionContextAppendData(context, data, size); callErr != nil {
		panic(callErr)
	}
}

var _mTLIOCompressionContextDefaultChunkSizeSymbol uintptr
var _mTLIOCompressionContextDefaultChunkSizeErr error

// TryMTLIOCompressionContextDefaultChunkSize is like [MTLIOCompressionContextDefaultChunkSize] but returns an error
// instead of panicking if MTLIOCompressionContextDefaultChunkSize is unavailable at run time.
func TryMTLIOCompressionContextDefaultChunkSize() (uintptr, error) {
	if _mTLIOCompressionContextDefaultChunkSizeSymbol == 0 {
		return 0, symbolCallError("MTLIOCompressionContextDefaultChunkSize", "", _mTLIOCompressionContextDefaultChunkSizeErr)
	}
	_r1 := appleffi.Call0(_mTLIOCompressionContextDefaultChunkSizeSymbol)
	return _r1, nil
}

// MTLIOCompressionContextDefaultChunkSize returns a compression chunk size you can use as a default for creating a compression context.
//
// It panics if MTLIOCompressionContextDefaultChunkSize is unavailable at run time;
// use [TryMTLIOCompressionContextDefaultChunkSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/Metal/MTLIOCompressionContextDefaultChunkSize()
func MTLIOCompressionContextDefaultChunkSize() uintptr {
	result, callErr := TryMTLIOCompressionContextDefaultChunkSize()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mTLIOCreateCompressionContext func(path string, type_ MTLIOCompressionMethod, chunkSize uintptr) MTLIOCompressionContext
var _mTLIOCreateCompressionContextErr error

// TryMTLIOCreateCompressionContext is like [MTLIOCreateCompressionContext] but returns an error
// instead of panicking if MTLIOCreateCompressionContext is unavailable at run time.
func TryMTLIOCreateCompressionContext(path string, type_ MTLIOCompressionMethod, chunkSize uintptr) (MTLIOCompressionContext, error) {
	if _mTLIOCreateCompressionContext == nil {
		return *new(MTLIOCompressionContext), symbolCallError("MTLIOCreateCompressionContext", "13.0", _mTLIOCreateCompressionContextErr)
	}
	return _mTLIOCreateCompressionContext(path, type_, chunkSize), nil
}

// MTLIOCreateCompressionContext creates a compression context that you use to compress data into a single file.
//
// It panics if MTLIOCreateCompressionContext is unavailable at run time;
// use [TryMTLIOCreateCompressionContext] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/Metal/MTLIOCreateCompressionContext
func MTLIOCreateCompressionContext(path string, type_ MTLIOCompressionMethod, chunkSize uintptr) MTLIOCompressionContext {
	result, callErr := TryMTLIOCreateCompressionContext(path, type_, chunkSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mTLIOFlushAndDestroyCompressionContext func(context MTLIOCompressionContext) MTLIOCompressionStatus
var _mTLIOFlushAndDestroyCompressionContextErr error

// TryMTLIOFlushAndDestroyCompressionContext is like [MTLIOFlushAndDestroyCompressionContext] but returns an error
// instead of panicking if MTLIOFlushAndDestroyCompressionContext is unavailable at run time.
func TryMTLIOFlushAndDestroyCompressionContext(context MTLIOCompressionContext) (MTLIOCompressionStatus, error) {
	if _mTLIOFlushAndDestroyCompressionContext == nil {
		return *new(MTLIOCompressionStatus), symbolCallError("MTLIOFlushAndDestroyCompressionContext", "13.0", _mTLIOFlushAndDestroyCompressionContextErr)
	}
	return _mTLIOFlushAndDestroyCompressionContext(context), nil
}

// MTLIOFlushAndDestroyCompressionContext finishes compressing and saves the file that a compression context represents.
//
// It panics if MTLIOFlushAndDestroyCompressionContext is unavailable at run time;
// use [TryMTLIOFlushAndDestroyCompressionContext] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/Metal/MTLIOFlushAndDestroyCompressionContext(_:)
func MTLIOFlushAndDestroyCompressionContext(context MTLIOCompressionContext) MTLIOCompressionStatus {
	result, callErr := TryMTLIOFlushAndDestroyCompressionContext(context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mTLRemoveDeviceObserver func(observer objectivec.Object)
var _mTLRemoveDeviceObserverErr error

// TryMTLRemoveDeviceObserver is like [MTLRemoveDeviceObserver] but returns an error
// instead of panicking if MTLRemoveDeviceObserver is unavailable at run time.
func TryMTLRemoveDeviceObserver(observer objectivec.Object) error {
	if _mTLRemoveDeviceObserver == nil {
		return symbolCallError("MTLRemoveDeviceObserver", "10.13", _mTLRemoveDeviceObserverErr)
	}
	_mTLRemoveDeviceObserver(observer)
	return nil
}

// MTLRemoveDeviceObserver removes a registered observer of device notifications.
//
// It panics if MTLRemoveDeviceObserver is unavailable at run time;
// use [TryMTLRemoveDeviceObserver] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/Metal/MTLRemoveDeviceObserver(_:)
func MTLRemoveDeviceObserver(observer objectivec.Object) {
	if callErr := TryMTLRemoveDeviceObserver(observer); callErr != nil {
		panic(callErr)
	}
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_mTLCopyAllDevices, &_mTLCopyAllDevicesErr, frameworkHandle, "MTLCopyAllDevices", "10.11")
	registerFunc(&_mTLCopyAllDevicesWithObserver, &_mTLCopyAllDevicesWithObserverErr, frameworkHandle, "MTLCopyAllDevicesWithObserver", "10.13")
	registerFunc(&_mTLCreateSystemDefaultDevice, &_mTLCreateSystemDefaultDeviceErr, frameworkHandle, "MTLCreateSystemDefaultDevice", "10.11")
	registerFunc(&_mTLIOCompressionContextAppendData, &_mTLIOCompressionContextAppendDataErr, frameworkHandle, "MTLIOCompressionContextAppendData", "13.0")
	registerSymbol(&_mTLIOCompressionContextDefaultChunkSizeSymbol, &_mTLIOCompressionContextDefaultChunkSizeErr, frameworkHandle, "MTLIOCompressionContextDefaultChunkSize", "")
	registerFunc(&_mTLIOCreateCompressionContext, &_mTLIOCreateCompressionContextErr, frameworkHandle, "MTLIOCreateCompressionContext", "13.0")
	registerFunc(&_mTLIOFlushAndDestroyCompressionContext, &_mTLIOFlushAndDestroyCompressionContextErr, frameworkHandle, "MTLIOFlushAndDestroyCompressionContext", "13.0")
	registerFunc(&_mTLRemoveDeviceObserver, &_mTLRemoveDeviceObserverErr, frameworkHandle, "MTLRemoveDeviceObserver", "10.13")
}
