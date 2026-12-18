// Code generated from Apple documentation for iokit. DO NOT EDIT.

package iokit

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
		return fmt.Sprintf("iokit: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("iokit: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("iokit: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("iokit: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in iokit, whether or not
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
		return 0, fmt.Errorf("iokit: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the iokit C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the iokit C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the iokit symbol name into fptr, which must be a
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
			err = fmt.Errorf("iokit: bind symbol %s: %v", name, r)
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

var _iOAccelFindAccelerator func(framebuffer uint32, pAccelerator *uint32, pFramebufferIndex *uint32) kernel.IOReturn
var _iOAccelFindAcceleratorErr error

// TryIOAccelFindAccelerator is like [IOAccelFindAccelerator] but returns an error
// instead of panicking if IOAccelFindAccelerator is unavailable at run time.
func TryIOAccelFindAccelerator(framebuffer uint32, pAccelerator *uint32, pFramebufferIndex *uint32) (kernel.IOReturn, error) {
	if _iOAccelFindAccelerator == nil {
		return *new(kernel.IOReturn), symbolCallError("IOAccelFindAccelerator", "10.0", _iOAccelFindAcceleratorErr)
	}
	return _iOAccelFindAccelerator(framebuffer, pAccelerator, pFramebufferIndex), nil
}

// IOAccelFindAccelerator.
//
// It panics if IOAccelFindAccelerator is unavailable at run time;
// use [TryIOAccelFindAccelerator] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1502405-ioaccelfindaccelerator
func IOAccelFindAccelerator(framebuffer uint32, pAccelerator *uint32, pFramebufferIndex *uint32) kernel.IOReturn {
	result, callErr := TryIOAccelFindAccelerator(framebuffer, pAccelerator, pFramebufferIndex)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOAllowPowerChange func(kernelPort uint32, notificationID int) kernel.IOReturn
var _iOAllowPowerChangeErr error

// TryIOAllowPowerChange is like [IOAllowPowerChange] but returns an error
// instead of panicking if IOAllowPowerChange is unavailable at run time.
func TryIOAllowPowerChange(kernelPort uint32, notificationID int) (kernel.IOReturn, error) {
	if _iOAllowPowerChange == nil {
		return *new(kernel.IOReturn), symbolCallError("IOAllowPowerChange", "10.0", _iOAllowPowerChangeErr)
	}
	return _iOAllowPowerChange(kernelPort, notificationID), nil
}

// IOAllowPowerChange the caller acknowledges notification of a power state change on a device it has registered for notifications for via IORegisterForSystemPower or IORegisterApp.
//
// It panics if IOAllowPowerChange is unavailable at run time;
// use [TryIOAllowPowerChange] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1557064-ioallowpowerchange
func IOAllowPowerChange(kernelPort uint32, notificationID int) kernel.IOReturn {
	result, callErr := TryIOAllowPowerChange(kernelPort, notificationID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBSDNameMatching func(mainPort uint32, options uint32, bsdName string) corefoundation.CFMutableDictionary
var _iOBSDNameMatchingErr error

// TryIOBSDNameMatching is like [IOBSDNameMatching] but returns an error
// instead of panicking if IOBSDNameMatching is unavailable at run time.
func TryIOBSDNameMatching(mainPort uint32, options uint32, bsdName string) (corefoundation.CFMutableDictionary, error) {
	if _iOBSDNameMatching == nil {
		return *new(corefoundation.CFMutableDictionary), symbolCallError("IOBSDNameMatching", "10.0", _iOBSDNameMatchingErr)
	}
	return _iOBSDNameMatching(mainPort, options, bsdName), nil
}

// IOBSDNameMatching create a matching dictionary that specifies an IOService match based on BSD device name.
//
// It panics if IOBSDNameMatching is unavailable at run time;
// use [TryIOBSDNameMatching] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514486-iobsdnamematching
func IOBSDNameMatching(mainPort uint32, options uint32, bsdName string) corefoundation.CFMutableDictionary {
	result, callErr := TryIOBSDNameMatching(mainPort, options, bsdName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCFSerialize func(object corefoundation.CFTypeRef, options uint) corefoundation.CFDataRef
var _iOCFSerializeErr error

// TryIOCFSerialize is like [IOCFSerialize] but returns an error
// instead of panicking if IOCFSerialize is unavailable at run time.
func TryIOCFSerialize(object corefoundation.CFTypeRef, options uint) (corefoundation.CFDataRef, error) {
	if _iOCFSerialize == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("IOCFSerialize", "10.0", _iOCFSerializeErr)
	}
	return _iOCFSerialize(object, options), nil
}

// IOCFSerialize.
//
// It panics if IOCFSerialize is unavailable at run time;
// use [TryIOCFSerialize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1403329-iocfserialize
func IOCFSerialize(object corefoundation.CFTypeRef, options uint) corefoundation.CFDataRef {
	result, callErr := TryIOCFSerialize(object, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCFUnserialize func(buffer string, allocator corefoundation.CFAllocatorRef, options uint, errorString *corefoundation.CFStringRef) corefoundation.CFTypeRef
var _iOCFUnserializeErr error

// TryIOCFUnserialize is like [IOCFUnserialize] but returns an error
// instead of panicking if IOCFUnserialize is unavailable at run time.
func TryIOCFUnserialize(buffer string, allocator corefoundation.CFAllocatorRef, options uint, errorString *corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _iOCFUnserialize == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOCFUnserialize", "10.0", _iOCFUnserializeErr)
	}
	return _iOCFUnserialize(buffer, allocator, options, errorString), nil
}

// IOCFUnserialize.
//
// It panics if IOCFUnserialize is unavailable at run time;
// use [TryIOCFUnserialize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514265-iocfunserialize
func IOCFUnserialize(buffer string, allocator corefoundation.CFAllocatorRef, options uint, errorString *corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryIOCFUnserialize(buffer, allocator, options, errorString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCFUnserializeBinary func(buffer string, bufferSize unsafe.Pointer, allocator corefoundation.CFAllocatorRef, options uint, errorString *corefoundation.CFStringRef) corefoundation.CFTypeRef
var _iOCFUnserializeBinaryErr error

// TryIOCFUnserializeBinary is like [IOCFUnserializeBinary] but returns an error
// instead of panicking if IOCFUnserializeBinary is unavailable at run time.
func TryIOCFUnserializeBinary(buffer string, bufferSize unsafe.Pointer, allocator corefoundation.CFAllocatorRef, options uint, errorString *corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _iOCFUnserializeBinary == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOCFUnserializeBinary", "10.10", _iOCFUnserializeBinaryErr)
	}
	return _iOCFUnserializeBinary(buffer, bufferSize, allocator, options, errorString), nil
}

// IOCFUnserializeBinary.
//
// It panics if IOCFUnserializeBinary is unavailable at run time;
// use [TryIOCFUnserializeBinary] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/iokit/1514876-iocfunserializebinary
func IOCFUnserializeBinary(buffer string, bufferSize unsafe.Pointer, allocator corefoundation.CFAllocatorRef, options uint, errorString *corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryIOCFUnserializeBinary(buffer, bufferSize, allocator, options, errorString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCFUnserializeWithSize func(buffer string, bufferSize unsafe.Pointer, allocator corefoundation.CFAllocatorRef, options uint, errorString *corefoundation.CFStringRef) corefoundation.CFTypeRef
var _iOCFUnserializeWithSizeErr error

// TryIOCFUnserializeWithSize is like [IOCFUnserializeWithSize] but returns an error
// instead of panicking if IOCFUnserializeWithSize is unavailable at run time.
func TryIOCFUnserializeWithSize(buffer string, bufferSize unsafe.Pointer, allocator corefoundation.CFAllocatorRef, options uint, errorString *corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _iOCFUnserializeWithSize == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOCFUnserializeWithSize", "10.10", _iOCFUnserializeWithSizeErr)
	}
	return _iOCFUnserializeWithSize(buffer, bufferSize, allocator, options, errorString), nil
}

// IOCFUnserializeWithSize.
//
// It panics if IOCFUnserializeWithSize is unavailable at run time;
// use [TryIOCFUnserializeWithSize] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/iokit/1514745-iocfunserializewithsize
func IOCFUnserializeWithSize(buffer string, bufferSize unsafe.Pointer, allocator corefoundation.CFAllocatorRef, options uint, errorString *corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryIOCFUnserializeWithSize(buffer, bufferSize, allocator, options, errorString)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCancelPowerChange func(kernelPort uint32, notificationID int) kernel.IOReturn
var _iOCancelPowerChangeErr error

// TryIOCancelPowerChange is like [IOCancelPowerChange] but returns an error
// instead of panicking if IOCancelPowerChange is unavailable at run time.
func TryIOCancelPowerChange(kernelPort uint32, notificationID int) (kernel.IOReturn, error) {
	if _iOCancelPowerChange == nil {
		return *new(kernel.IOReturn), symbolCallError("IOCancelPowerChange", "10.0", _iOCancelPowerChangeErr)
	}
	return _iOCancelPowerChange(kernelPort, notificationID), nil
}

// IOCancelPowerChange the caller denies an idle system sleep power state change.
//
// It panics if IOCancelPowerChange is unavailable at run time;
// use [TryIOCancelPowerChange] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1557115-iocancelpowerchange
func IOCancelPowerChange(kernelPort uint32, notificationID int) kernel.IOReturn {
	result, callErr := TryIOCancelPowerChange(kernelPort, notificationID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCatalogueGetDataSymbol uintptr
var _iOCatalogueGetDataErr error

// TryIOCatalogueGetData is like [IOCatalogueGetData] but returns an error
// instead of panicking if IOCatalogueGetData is unavailable at run time.
func TryIOCatalogueGetData(mainPort uint32, flag uint32, buffer **byte, size *uint32) (int32, error) {
	if _iOCatalogueGetDataSymbol == 0 {
		return 0, symbolCallError("IOCatalogueGetData", "10.0", _iOCatalogueGetDataErr)
	}
	_r1 := appleffi.Call4(_iOCatalogueGetDataSymbol, uintptr(mainPort), uintptr(flag), uintptr(unsafe.Pointer(buffer)), uintptr(unsafe.Pointer(size)))
	return int32(_r1), nil
}

// IOCatalogueGetData.
//
// It panics if IOCatalogueGetData is unavailable at run time;
// use [TryIOCatalogueGetData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514233-iocataloguegetdata
func IOCatalogueGetData(mainPort uint32, flag uint32, buffer **byte, size *uint32) int32 {
	result, callErr := TryIOCatalogueGetData(mainPort, flag, buffer, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCatalogueModuleLoaded func(mainPort uint32, name unsafe.Pointer) int32
var _iOCatalogueModuleLoadedErr error

// TryIOCatalogueModuleLoaded is like [IOCatalogueModuleLoaded] but returns an error
// instead of panicking if IOCatalogueModuleLoaded is unavailable at run time.
func TryIOCatalogueModuleLoaded(mainPort uint32, name unsafe.Pointer) (int32, error) {
	if _iOCatalogueModuleLoaded == nil {
		return 0, symbolCallError("IOCatalogueModuleLoaded", "10.0", _iOCatalogueModuleLoadedErr)
	}
	return _iOCatalogueModuleLoaded(mainPort, name), nil
}

// IOCatalogueModuleLoaded.
//
// It panics if IOCatalogueModuleLoaded is unavailable at run time;
// use [TryIOCatalogueModuleLoaded] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514886-iocataloguemoduleloaded
func IOCatalogueModuleLoaded(mainPort uint32, name unsafe.Pointer) int32 {
	result, callErr := TryIOCatalogueModuleLoaded(mainPort, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCatalogueResetSymbol uintptr
var _iOCatalogueResetErr error

// TryIOCatalogueReset is like [IOCatalogueReset] but returns an error
// instead of panicking if IOCatalogueReset is unavailable at run time.
func TryIOCatalogueReset(mainPort uint32, flag uint32) (int32, error) {
	if _iOCatalogueResetSymbol == 0 {
		return 0, symbolCallError("IOCatalogueReset", "10.0", _iOCatalogueResetErr)
	}
	_r1 := appleffi.Call2(_iOCatalogueResetSymbol, uintptr(mainPort), uintptr(flag))
	return int32(_r1), nil
}

// IOCatalogueReset.
//
// It panics if IOCatalogueReset is unavailable at run time;
// use [TryIOCatalogueReset] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514702-iocataloguereset
func IOCatalogueReset(mainPort uint32, flag uint32) int32 {
	result, callErr := TryIOCatalogueReset(mainPort, flag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCatalogueSendDataSymbol uintptr
var _iOCatalogueSendDataErr error

// TryIOCatalogueSendData is like [IOCatalogueSendData] but returns an error
// instead of panicking if IOCatalogueSendData is unavailable at run time.
func TryIOCatalogueSendData(mainPort uint32, flag uint32, buffer *byte, size uint32) (int32, error) {
	if _iOCatalogueSendDataSymbol == 0 {
		return 0, symbolCallError("IOCatalogueSendData", "10.0", _iOCatalogueSendDataErr)
	}
	_r1 := appleffi.Call4(_iOCatalogueSendDataSymbol, uintptr(mainPort), uintptr(flag), uintptr(unsafe.Pointer(buffer)), uintptr(size))
	return int32(_r1), nil
}

// IOCatalogueSendData.
//
// It panics if IOCatalogueSendData is unavailable at run time;
// use [TryIOCatalogueSendData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514405-iocataloguesenddata
func IOCatalogueSendData(mainPort uint32, flag uint32, buffer *byte, size uint32) int32 {
	result, callErr := TryIOCatalogueSendData(mainPort, flag, buffer, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCatalogueTerminate func(mainPort uint32, flag uint32, description unsafe.Pointer) int32
var _iOCatalogueTerminateErr error

// TryIOCatalogueTerminate is like [IOCatalogueTerminate] but returns an error
// instead of panicking if IOCatalogueTerminate is unavailable at run time.
func TryIOCatalogueTerminate(mainPort uint32, flag uint32, description unsafe.Pointer) (int32, error) {
	if _iOCatalogueTerminate == nil {
		return 0, symbolCallError("IOCatalogueTerminate", "10.0", _iOCatalogueTerminateErr)
	}
	return _iOCatalogueTerminate(mainPort, flag, description), nil
}

// IOCatalogueTerminate.
//
// It panics if IOCatalogueTerminate is unavailable at run time;
// use [TryIOCatalogueTerminate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514665-iocatalogueterminate
func IOCatalogueTerminate(mainPort uint32, flag uint32, description unsafe.Pointer) int32 {
	result, callErr := TryIOCatalogueTerminate(mainPort, flag, description)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectAddClientSymbol uintptr
var _iOConnectAddClientErr error

// TryIOConnectAddClient is like [IOConnectAddClient] but returns an error
// instead of panicking if IOConnectAddClient is unavailable at run time.
func TryIOConnectAddClient(connect uint32, client uint32) (int32, error) {
	if _iOConnectAddClientSymbol == 0 {
		return 0, symbolCallError("IOConnectAddClient", "10.0", _iOConnectAddClientErr)
	}
	_r1 := appleffi.Call2(_iOConnectAddClientSymbol, uintptr(connect), uintptr(client))
	return int32(_r1), nil
}

// IOConnectAddClient inform a connection of a second connection.
//
// It panics if IOConnectAddClient is unavailable at run time;
// use [TryIOConnectAddClient] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514609-ioconnectaddclient
func IOConnectAddClient(connect uint32, client uint32) int32 {
	result, callErr := TryIOConnectAddClient(connect, client)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectAddRefSymbol uintptr
var _iOConnectAddRefErr error

// TryIOConnectAddRef is like [IOConnectAddRef] but returns an error
// instead of panicking if IOConnectAddRef is unavailable at run time.
func TryIOConnectAddRef(connect uint32) (int32, error) {
	if _iOConnectAddRefSymbol == 0 {
		return 0, symbolCallError("IOConnectAddRef", "10.0", _iOConnectAddRefErr)
	}
	_r1 := appleffi.Call1(_iOConnectAddRefSymbol, uintptr(connect))
	return int32(_r1), nil
}

// IOConnectAddRef adds a reference to the connect handle.
//
// It panics if IOConnectAddRef is unavailable at run time;
// use [TryIOConnectAddRef] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514739-ioconnectaddref
func IOConnectAddRef(connect uint32) int32 {
	result, callErr := TryIOConnectAddRef(connect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectCallAsyncMethodSymbol uintptr
var _iOConnectCallAsyncMethodErr error

// TryIOConnectCallAsyncMethod is like [IOConnectCallAsyncMethod] but returns an error
// instead of panicking if IOConnectCallAsyncMethod is unavailable at run time.
func TryIOConnectCallAsyncMethod(connection uint32, selector uint32, wake_port uint32, reference *uint64, referenceCnt uint32, input *uint64, inputCnt uint32, inputStruct unsafe.Pointer, inputStructCnt uintptr, output *uint64, outputCnt *uint32, outputStruct unsafe.Pointer, outputStructCnt *uintptr) (int32, error) {
	if _iOConnectCallAsyncMethodSymbol == 0 {
		return 0, symbolCallError("IOConnectCallAsyncMethod", "10.5", _iOConnectCallAsyncMethodErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if reference != nil {
		_pinner.Pin(reference)
	}
	if input != nil {
		_pinner.Pin(input)
	}
	if inputStruct != nil {
		_pinner.Pin(inputStruct)
	}
	if output != nil {
		_pinner.Pin(output)
	}
	if outputCnt != nil {
		_pinner.Pin(outputCnt)
	}
	if outputStruct != nil {
		_pinner.Pin(outputStruct)
	}
	if outputStructCnt != nil {
		_pinner.Pin(outputStructCnt)
	}
	_args[0] = uintptr(connection)
	_args[1] = uintptr(selector)
	_args[2] = uintptr(wake_port)
	_args[3] = uintptr(unsafe.Pointer(reference))
	_args[4] = uintptr(referenceCnt)
	_args[5] = uintptr(unsafe.Pointer(input))
	_args[6] = uintptr(inputCnt)
	_args[7] = uintptr(inputStruct)
	_args[8] = inputStructCnt
	_args[9] = uintptr(unsafe.Pointer(output))
	_args[10] = uintptr(unsafe.Pointer(outputCnt))
	_args[11] = uintptr(outputStruct)
	_args[12] = uintptr(unsafe.Pointer(outputStructCnt))
	_r1, _, _ := appleffi.Call(_iOConnectCallAsyncMethodSymbol, 13, &_args, 0)
	return int32(_r1), nil
}

// IOConnectCallAsyncMethod.
//
// It panics if IOConnectCallAsyncMethod is unavailable at run time;
// use [TryIOConnectCallAsyncMethod] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1514418-ioconnectcallasyncmethod
func IOConnectCallAsyncMethod(connection uint32, selector uint32, wake_port uint32, reference *uint64, referenceCnt uint32, input *uint64, inputCnt uint32, inputStruct unsafe.Pointer, inputStructCnt uintptr, output *uint64, outputCnt *uint32, outputStruct unsafe.Pointer, outputStructCnt *uintptr) int32 {
	result, callErr := TryIOConnectCallAsyncMethod(connection, selector, wake_port, reference, referenceCnt, input, inputCnt, inputStruct, inputStructCnt, output, outputCnt, outputStruct, outputStructCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectCallAsyncScalarMethodSymbol uintptr
var _iOConnectCallAsyncScalarMethodErr error

// TryIOConnectCallAsyncScalarMethod is like [IOConnectCallAsyncScalarMethod] but returns an error
// instead of panicking if IOConnectCallAsyncScalarMethod is unavailable at run time.
func TryIOConnectCallAsyncScalarMethod(connection uint32, selector uint32, wake_port uint32, reference *uint64, referenceCnt uint32, input *uint64, inputCnt uint32, output *uint64, outputCnt *uint32) (int32, error) {
	if _iOConnectCallAsyncScalarMethodSymbol == 0 {
		return 0, symbolCallError("IOConnectCallAsyncScalarMethod", "10.5", _iOConnectCallAsyncScalarMethodErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if reference != nil {
		_pinner.Pin(reference)
	}
	if input != nil {
		_pinner.Pin(input)
	}
	if output != nil {
		_pinner.Pin(output)
	}
	if outputCnt != nil {
		_pinner.Pin(outputCnt)
	}
	_args[0] = uintptr(connection)
	_args[1] = uintptr(selector)
	_args[2] = uintptr(wake_port)
	_args[3] = uintptr(unsafe.Pointer(reference))
	_args[4] = uintptr(referenceCnt)
	_args[5] = uintptr(unsafe.Pointer(input))
	_args[6] = uintptr(inputCnt)
	_args[7] = uintptr(unsafe.Pointer(output))
	_args[8] = uintptr(unsafe.Pointer(outputCnt))
	_r1, _, _ := appleffi.Call(_iOConnectCallAsyncScalarMethodSymbol, 9, &_args, 0)
	return int32(_r1), nil
}

// IOConnectCallAsyncScalarMethod.
//
// It panics if IOConnectCallAsyncScalarMethod is unavailable at run time;
// use [TryIOConnectCallAsyncScalarMethod] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1514884-ioconnectcallasyncscalarmethod
func IOConnectCallAsyncScalarMethod(connection uint32, selector uint32, wake_port uint32, reference *uint64, referenceCnt uint32, input *uint64, inputCnt uint32, output *uint64, outputCnt *uint32) int32 {
	result, callErr := TryIOConnectCallAsyncScalarMethod(connection, selector, wake_port, reference, referenceCnt, input, inputCnt, output, outputCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectCallAsyncStructMethodSymbol uintptr
var _iOConnectCallAsyncStructMethodErr error

// TryIOConnectCallAsyncStructMethod is like [IOConnectCallAsyncStructMethod] but returns an error
// instead of panicking if IOConnectCallAsyncStructMethod is unavailable at run time.
func TryIOConnectCallAsyncStructMethod(connection uint32, selector uint32, wake_port uint32, reference *uint64, referenceCnt uint32, inputStruct unsafe.Pointer, inputStructCnt uintptr, outputStruct unsafe.Pointer, outputStructCnt *uintptr) (int32, error) {
	if _iOConnectCallAsyncStructMethodSymbol == 0 {
		return 0, symbolCallError("IOConnectCallAsyncStructMethod", "10.5", _iOConnectCallAsyncStructMethodErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if reference != nil {
		_pinner.Pin(reference)
	}
	if inputStruct != nil {
		_pinner.Pin(inputStruct)
	}
	if outputStruct != nil {
		_pinner.Pin(outputStruct)
	}
	if outputStructCnt != nil {
		_pinner.Pin(outputStructCnt)
	}
	_args[0] = uintptr(connection)
	_args[1] = uintptr(selector)
	_args[2] = uintptr(wake_port)
	_args[3] = uintptr(unsafe.Pointer(reference))
	_args[4] = uintptr(referenceCnt)
	_args[5] = uintptr(inputStruct)
	_args[6] = inputStructCnt
	_args[7] = uintptr(outputStruct)
	_args[8] = uintptr(unsafe.Pointer(outputStructCnt))
	_r1, _, _ := appleffi.Call(_iOConnectCallAsyncStructMethodSymbol, 9, &_args, 0)
	return int32(_r1), nil
}

// IOConnectCallAsyncStructMethod.
//
// It panics if IOConnectCallAsyncStructMethod is unavailable at run time;
// use [TryIOConnectCallAsyncStructMethod] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1514403-ioconnectcallasyncstructmethod
func IOConnectCallAsyncStructMethod(connection uint32, selector uint32, wake_port uint32, reference *uint64, referenceCnt uint32, inputStruct unsafe.Pointer, inputStructCnt uintptr, outputStruct unsafe.Pointer, outputStructCnt *uintptr) int32 {
	result, callErr := TryIOConnectCallAsyncStructMethod(connection, selector, wake_port, reference, referenceCnt, inputStruct, inputStructCnt, outputStruct, outputStructCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectCallMethodSymbol uintptr
var _iOConnectCallMethodErr error

// TryIOConnectCallMethod is like [IOConnectCallMethod] but returns an error
// instead of panicking if IOConnectCallMethod is unavailable at run time.
func TryIOConnectCallMethod(connection uint32, selector uint32, input *uint64, inputCnt uint32, inputStruct unsafe.Pointer, inputStructCnt uintptr, output *uint64, outputCnt *uint32, outputStruct unsafe.Pointer, outputStructCnt *uintptr) (int32, error) {
	if _iOConnectCallMethodSymbol == 0 {
		return 0, symbolCallError("IOConnectCallMethod", "10.5", _iOConnectCallMethodErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if input != nil {
		_pinner.Pin(input)
	}
	if inputStruct != nil {
		_pinner.Pin(inputStruct)
	}
	if output != nil {
		_pinner.Pin(output)
	}
	if outputCnt != nil {
		_pinner.Pin(outputCnt)
	}
	if outputStruct != nil {
		_pinner.Pin(outputStruct)
	}
	if outputStructCnt != nil {
		_pinner.Pin(outputStructCnt)
	}
	_args[0] = uintptr(connection)
	_args[1] = uintptr(selector)
	_args[2] = uintptr(unsafe.Pointer(input))
	_args[3] = uintptr(inputCnt)
	_args[4] = uintptr(inputStruct)
	_args[5] = inputStructCnt
	_args[6] = uintptr(unsafe.Pointer(output))
	_args[7] = uintptr(unsafe.Pointer(outputCnt))
	_args[8] = uintptr(outputStruct)
	_args[9] = uintptr(unsafe.Pointer(outputStructCnt))
	_r1, _, _ := appleffi.Call(_iOConnectCallMethodSymbol, 10, &_args, 0)
	return int32(_r1), nil
}

// IOConnectCallMethod.
//
// It panics if IOConnectCallMethod is unavailable at run time;
// use [TryIOConnectCallMethod] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1514240-ioconnectcallmethod
func IOConnectCallMethod(connection uint32, selector uint32, input *uint64, inputCnt uint32, inputStruct unsafe.Pointer, inputStructCnt uintptr, output *uint64, outputCnt *uint32, outputStruct unsafe.Pointer, outputStructCnt *uintptr) int32 {
	result, callErr := TryIOConnectCallMethod(connection, selector, input, inputCnt, inputStruct, inputStructCnt, output, outputCnt, outputStruct, outputStructCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectCallScalarMethodSymbol uintptr
var _iOConnectCallScalarMethodErr error

// TryIOConnectCallScalarMethod is like [IOConnectCallScalarMethod] but returns an error
// instead of panicking if IOConnectCallScalarMethod is unavailable at run time.
func TryIOConnectCallScalarMethod(connection uint32, selector uint32, input *uint64, inputCnt uint32, output *uint64, outputCnt *uint32) (int32, error) {
	if _iOConnectCallScalarMethodSymbol == 0 {
		return 0, symbolCallError("IOConnectCallScalarMethod", "10.5", _iOConnectCallScalarMethodErr)
	}
	_r1 := appleffi.Call6(_iOConnectCallScalarMethodSymbol, uintptr(connection), uintptr(selector), uintptr(unsafe.Pointer(input)), uintptr(inputCnt), uintptr(unsafe.Pointer(output)), uintptr(unsafe.Pointer(outputCnt)))
	return int32(_r1), nil
}

// IOConnectCallScalarMethod.
//
// It panics if IOConnectCallScalarMethod is unavailable at run time;
// use [TryIOConnectCallScalarMethod] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1514793-ioconnectcallscalarmethod
func IOConnectCallScalarMethod(connection uint32, selector uint32, input *uint64, inputCnt uint32, output *uint64, outputCnt *uint32) int32 {
	result, callErr := TryIOConnectCallScalarMethod(connection, selector, input, inputCnt, output, outputCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectCallStructMethodSymbol uintptr
var _iOConnectCallStructMethodErr error

// TryIOConnectCallStructMethod is like [IOConnectCallStructMethod] but returns an error
// instead of panicking if IOConnectCallStructMethod is unavailable at run time.
func TryIOConnectCallStructMethod(connection uint32, selector uint32, inputStruct unsafe.Pointer, inputStructCnt uintptr, outputStruct unsafe.Pointer, outputStructCnt *uintptr) (int32, error) {
	if _iOConnectCallStructMethodSymbol == 0 {
		return 0, symbolCallError("IOConnectCallStructMethod", "10.5", _iOConnectCallStructMethodErr)
	}
	_r1 := appleffi.Call6(_iOConnectCallStructMethodSymbol, uintptr(connection), uintptr(selector), uintptr(inputStruct), inputStructCnt, uintptr(outputStruct), uintptr(unsafe.Pointer(outputStructCnt)))
	return int32(_r1), nil
}

// IOConnectCallStructMethod.
//
// It panics if IOConnectCallStructMethod is unavailable at run time;
// use [TryIOConnectCallStructMethod] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1514274-ioconnectcallstructmethod
func IOConnectCallStructMethod(connection uint32, selector uint32, inputStruct unsafe.Pointer, inputStructCnt uintptr, outputStruct unsafe.Pointer, outputStructCnt *uintptr) int32 {
	result, callErr := TryIOConnectCallStructMethod(connection, selector, inputStruct, inputStructCnt, outputStruct, outputStructCnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectGetServiceSymbol uintptr
var _iOConnectGetServiceErr error

// TryIOConnectGetService is like [IOConnectGetService] but returns an error
// instead of panicking if IOConnectGetService is unavailable at run time.
func TryIOConnectGetService(connect uint32, service *uint32) (int32, error) {
	if _iOConnectGetServiceSymbol == 0 {
		return 0, symbolCallError("IOConnectGetService", "10.0", _iOConnectGetServiceErr)
	}
	_r1 := appleffi.Call2(_iOConnectGetServiceSymbol, uintptr(connect), uintptr(unsafe.Pointer(service)))
	return int32(_r1), nil
}

// IOConnectGetService returns the IOService a connect handle was opened on.
//
// It panics if IOConnectGetService is unavailable at run time;
// use [TryIOConnectGetService] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514438-ioconnectgetservice
func IOConnectGetService(connect uint32, service *uint32) int32 {
	result, callErr := TryIOConnectGetService(connect, service)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectMapMemorySymbol uintptr
var _iOConnectMapMemoryErr error

// TryIOConnectMapMemory is like [IOConnectMapMemory] but returns an error
// instead of panicking if IOConnectMapMemory is unavailable at run time.
func TryIOConnectMapMemory(connect uint32, memoryType uint32, intoTask uint32, atAddress *uint64, ofSize *uint64, options uint32) (int32, error) {
	if _iOConnectMapMemorySymbol == 0 {
		return 0, symbolCallError("IOConnectMapMemory", "10.0", _iOConnectMapMemoryErr)
	}
	_r1 := appleffi.Call6(_iOConnectMapMemorySymbol, uintptr(connect), uintptr(memoryType), uintptr(intoTask), uintptr(unsafe.Pointer(atAddress)), uintptr(unsafe.Pointer(ofSize)), uintptr(options))
	return int32(_r1), nil
}

// IOConnectMapMemory map hardware or shared memory into the caller's task.
//
// It panics if IOConnectMapMemory is unavailable at run time;
// use [TryIOConnectMapMemory] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514377-ioconnectmapmemory
func IOConnectMapMemory(connect uint32, memoryType uint32, intoTask uint32, atAddress *uint64, ofSize *uint64, options uint32) int32 {
	result, callErr := TryIOConnectMapMemory(connect, memoryType, intoTask, atAddress, ofSize, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectMapMemory64Symbol uintptr
var _iOConnectMapMemory64Err error

// TryIOConnectMapMemory64 is like [IOConnectMapMemory64] but returns an error
// instead of panicking if IOConnectMapMemory64 is unavailable at run time.
func TryIOConnectMapMemory64(connect uint32, memoryType uint32, intoTask uint32, atAddress *uint64, ofSize *uint64, options uint32) (int32, error) {
	if _iOConnectMapMemory64Symbol == 0 {
		return 0, symbolCallError("IOConnectMapMemory64", "10.5", _iOConnectMapMemory64Err)
	}
	_r1 := appleffi.Call6(_iOConnectMapMemory64Symbol, uintptr(connect), uintptr(memoryType), uintptr(intoTask), uintptr(unsafe.Pointer(atAddress)), uintptr(unsafe.Pointer(ofSize)), uintptr(options))
	return int32(_r1), nil
}

// IOConnectMapMemory64 map hardware or shared memory into the caller's task.
//
// It panics if IOConnectMapMemory64 is unavailable at run time;
// use [TryIOConnectMapMemory64] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1514862-ioconnectmapmemory64
func IOConnectMapMemory64(connect uint32, memoryType uint32, intoTask uint32, atAddress *uint64, ofSize *uint64, options uint32) int32 {
	result, callErr := TryIOConnectMapMemory64(connect, memoryType, intoTask, atAddress, ofSize, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectReleaseSymbol uintptr
var _iOConnectReleaseErr error

// TryIOConnectRelease is like [IOConnectRelease] but returns an error
// instead of panicking if IOConnectRelease is unavailable at run time.
func TryIOConnectRelease(connect uint32) (int32, error) {
	if _iOConnectReleaseSymbol == 0 {
		return 0, symbolCallError("IOConnectRelease", "10.0", _iOConnectReleaseErr)
	}
	_r1 := appleffi.Call1(_iOConnectReleaseSymbol, uintptr(connect))
	return int32(_r1), nil
}

// IOConnectRelease remove a reference to the connect handle.
//
// It panics if IOConnectRelease is unavailable at run time;
// use [TryIOConnectRelease] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514511-ioconnectrelease
func IOConnectRelease(connect uint32) int32 {
	result, callErr := TryIOConnectRelease(connect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectSetCFProperties func(connect uint32, properties corefoundation.CFTypeRef) int32
var _iOConnectSetCFPropertiesErr error

// TryIOConnectSetCFProperties is like [IOConnectSetCFProperties] but returns an error
// instead of panicking if IOConnectSetCFProperties is unavailable at run time.
func TryIOConnectSetCFProperties(connect uint32, properties corefoundation.CFTypeRef) (int32, error) {
	if _iOConnectSetCFProperties == nil {
		return 0, symbolCallError("IOConnectSetCFProperties", "10.0", _iOConnectSetCFPropertiesErr)
	}
	return _iOConnectSetCFProperties(connect, properties), nil
}

// IOConnectSetCFProperties set CF container based properties on a connection.
//
// It panics if IOConnectSetCFProperties is unavailable at run time;
// use [TryIOConnectSetCFProperties] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514713-ioconnectsetcfproperties
func IOConnectSetCFProperties(connect uint32, properties corefoundation.CFTypeRef) int32 {
	result, callErr := TryIOConnectSetCFProperties(connect, properties)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectSetCFProperty func(connect uint32, propertyName corefoundation.CFStringRef, property corefoundation.CFTypeRef) int32
var _iOConnectSetCFPropertyErr error

// TryIOConnectSetCFProperty is like [IOConnectSetCFProperty] but returns an error
// instead of panicking if IOConnectSetCFProperty is unavailable at run time.
func TryIOConnectSetCFProperty(connect uint32, propertyName corefoundation.CFStringRef, property corefoundation.CFTypeRef) (int32, error) {
	if _iOConnectSetCFProperty == nil {
		return 0, symbolCallError("IOConnectSetCFProperty", "10.0", _iOConnectSetCFPropertyErr)
	}
	return _iOConnectSetCFProperty(connect, propertyName, property), nil
}

// IOConnectSetCFProperty set a CF container based property on a connection.
//
// It panics if IOConnectSetCFProperty is unavailable at run time;
// use [TryIOConnectSetCFProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514796-ioconnectsetcfproperty
func IOConnectSetCFProperty(connect uint32, propertyName corefoundation.CFStringRef, property corefoundation.CFTypeRef) int32 {
	result, callErr := TryIOConnectSetCFProperty(connect, propertyName, property)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectSetNotificationPortSymbol uintptr
var _iOConnectSetNotificationPortErr error

// TryIOConnectSetNotificationPort is like [IOConnectSetNotificationPort] but returns an error
// instead of panicking if IOConnectSetNotificationPort is unavailable at run time.
func TryIOConnectSetNotificationPort(connect uint32, type_ uint32, port uint32, reference uintptr) (int32, error) {
	if _iOConnectSetNotificationPortSymbol == 0 {
		return 0, symbolCallError("IOConnectSetNotificationPort", "10.0", _iOConnectSetNotificationPortErr)
	}
	_r1 := appleffi.Call4(_iOConnectSetNotificationPortSymbol, uintptr(connect), uintptr(type_), uintptr(port), reference)
	return int32(_r1), nil
}

// IOConnectSetNotificationPort set a port to receive family specific notifications.
//
// It panics if IOConnectSetNotificationPort is unavailable at run time;
// use [TryIOConnectSetNotificationPort] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514541-ioconnectsetnotificationport
func IOConnectSetNotificationPort(connect uint32, type_ uint32, port uint32, reference uintptr) int32 {
	result, callErr := TryIOConnectSetNotificationPort(connect, type_, port, reference)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectTrap0Symbol uintptr
var _iOConnectTrap0Err error

// TryIOConnectTrap0 is like [IOConnectTrap0] but returns an error
// instead of panicking if IOConnectTrap0 is unavailable at run time.
func TryIOConnectTrap0(connect uint32, index uint32) (int32, error) {
	if _iOConnectTrap0Symbol == 0 {
		return 0, symbolCallError("IOConnectTrap0", "10.0", _iOConnectTrap0Err)
	}
	_r1 := appleffi.Call2(_iOConnectTrap0Symbol, uintptr(connect), uintptr(index))
	return int32(_r1), nil
}

// IOConnectTrap0.
//
// It panics if IOConnectTrap0 is unavailable at run time;
// use [TryIOConnectTrap0] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514674-ioconnecttrap0
func IOConnectTrap0(connect uint32, index uint32) int32 {
	result, callErr := TryIOConnectTrap0(connect, index)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectTrap1Symbol uintptr
var _iOConnectTrap1Err error

// TryIOConnectTrap1 is like [IOConnectTrap1] but returns an error
// instead of panicking if IOConnectTrap1 is unavailable at run time.
func TryIOConnectTrap1(connect uint32, index uint32, p1 uintptr) (int32, error) {
	if _iOConnectTrap1Symbol == 0 {
		return 0, symbolCallError("IOConnectTrap1", "10.0", _iOConnectTrap1Err)
	}
	_r1 := appleffi.Call3(_iOConnectTrap1Symbol, uintptr(connect), uintptr(index), p1)
	return int32(_r1), nil
}

// IOConnectTrap1.
//
// It panics if IOConnectTrap1 is unavailable at run time;
// use [TryIOConnectTrap1] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514816-ioconnecttrap1
func IOConnectTrap1(connect uint32, index uint32, p1 uintptr) int32 {
	result, callErr := TryIOConnectTrap1(connect, index, p1)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectTrap2Symbol uintptr
var _iOConnectTrap2Err error

// TryIOConnectTrap2 is like [IOConnectTrap2] but returns an error
// instead of panicking if IOConnectTrap2 is unavailable at run time.
func TryIOConnectTrap2(connect uint32, index uint32, p1 uintptr, p2 uintptr) (int32, error) {
	if _iOConnectTrap2Symbol == 0 {
		return 0, symbolCallError("IOConnectTrap2", "10.0", _iOConnectTrap2Err)
	}
	_r1 := appleffi.Call4(_iOConnectTrap2Symbol, uintptr(connect), uintptr(index), p1, p2)
	return int32(_r1), nil
}

// IOConnectTrap2.
//
// It panics if IOConnectTrap2 is unavailable at run time;
// use [TryIOConnectTrap2] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514354-ioconnecttrap2
func IOConnectTrap2(connect uint32, index uint32, p1 uintptr, p2 uintptr) int32 {
	result, callErr := TryIOConnectTrap2(connect, index, p1, p2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectTrap3Symbol uintptr
var _iOConnectTrap3Err error

// TryIOConnectTrap3 is like [IOConnectTrap3] but returns an error
// instead of panicking if IOConnectTrap3 is unavailable at run time.
func TryIOConnectTrap3(connect uint32, index uint32, p1 uintptr, p2 uintptr, p3 uintptr) (int32, error) {
	if _iOConnectTrap3Symbol == 0 {
		return 0, symbolCallError("IOConnectTrap3", "10.0", _iOConnectTrap3Err)
	}
	_r1 := appleffi.Call5(_iOConnectTrap3Symbol, uintptr(connect), uintptr(index), p1, p2, p3)
	return int32(_r1), nil
}

// IOConnectTrap3.
//
// It panics if IOConnectTrap3 is unavailable at run time;
// use [TryIOConnectTrap3] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514833-ioconnecttrap3
func IOConnectTrap3(connect uint32, index uint32, p1 uintptr, p2 uintptr, p3 uintptr) int32 {
	result, callErr := TryIOConnectTrap3(connect, index, p1, p2, p3)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectTrap4Symbol uintptr
var _iOConnectTrap4Err error

// TryIOConnectTrap4 is like [IOConnectTrap4] but returns an error
// instead of panicking if IOConnectTrap4 is unavailable at run time.
func TryIOConnectTrap4(connect uint32, index uint32, p1 uintptr, p2 uintptr, p3 uintptr, p4 uintptr) (int32, error) {
	if _iOConnectTrap4Symbol == 0 {
		return 0, symbolCallError("IOConnectTrap4", "10.0", _iOConnectTrap4Err)
	}
	_r1 := appleffi.Call6(_iOConnectTrap4Symbol, uintptr(connect), uintptr(index), p1, p2, p3, p4)
	return int32(_r1), nil
}

// IOConnectTrap4.
//
// It panics if IOConnectTrap4 is unavailable at run time;
// use [TryIOConnectTrap4] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514410-ioconnecttrap4
func IOConnectTrap4(connect uint32, index uint32, p1 uintptr, p2 uintptr, p3 uintptr, p4 uintptr) int32 {
	result, callErr := TryIOConnectTrap4(connect, index, p1, p2, p3, p4)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectTrap5Symbol uintptr
var _iOConnectTrap5Err error

// TryIOConnectTrap5 is like [IOConnectTrap5] but returns an error
// instead of panicking if IOConnectTrap5 is unavailable at run time.
func TryIOConnectTrap5(connect uint32, index uint32, p1 uintptr, p2 uintptr, p3 uintptr, p4 uintptr, p5 uintptr) (int32, error) {
	if _iOConnectTrap5Symbol == 0 {
		return 0, symbolCallError("IOConnectTrap5", "10.0", _iOConnectTrap5Err)
	}
	_r1 := appleffi.Call7(_iOConnectTrap5Symbol, uintptr(connect), uintptr(index), p1, p2, p3, p4, p5)
	return int32(_r1), nil
}

// IOConnectTrap5.
//
// It panics if IOConnectTrap5 is unavailable at run time;
// use [TryIOConnectTrap5] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514346-ioconnecttrap5
func IOConnectTrap5(connect uint32, index uint32, p1 uintptr, p2 uintptr, p3 uintptr, p4 uintptr, p5 uintptr) int32 {
	result, callErr := TryIOConnectTrap5(connect, index, p1, p2, p3, p4, p5)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectTrap6Symbol uintptr
var _iOConnectTrap6Err error

// TryIOConnectTrap6 is like [IOConnectTrap6] but returns an error
// instead of panicking if IOConnectTrap6 is unavailable at run time.
func TryIOConnectTrap6(connect uint32, index uint32, p1 uintptr, p2 uintptr, p3 uintptr, p4 uintptr, p5 uintptr, p6 uintptr) (int32, error) {
	if _iOConnectTrap6Symbol == 0 {
		return 0, symbolCallError("IOConnectTrap6", "10.0", _iOConnectTrap6Err)
	}
	_r1 := appleffi.Call8(_iOConnectTrap6Symbol, uintptr(connect), uintptr(index), p1, p2, p3, p4, p5, p6)
	return int32(_r1), nil
}

// IOConnectTrap6.
//
// It panics if IOConnectTrap6 is unavailable at run time;
// use [TryIOConnectTrap6] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514493-ioconnecttrap6
func IOConnectTrap6(connect uint32, index uint32, p1 uintptr, p2 uintptr, p3 uintptr, p4 uintptr, p5 uintptr, p6 uintptr) int32 {
	result, callErr := TryIOConnectTrap6(connect, index, p1, p2, p3, p4, p5, p6)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectUnmapMemorySymbol uintptr
var _iOConnectUnmapMemoryErr error

// TryIOConnectUnmapMemory is like [IOConnectUnmapMemory] but returns an error
// instead of panicking if IOConnectUnmapMemory is unavailable at run time.
func TryIOConnectUnmapMemory(connect uint32, memoryType uint32, fromTask uint32, atAddress uint64) (int32, error) {
	if _iOConnectUnmapMemorySymbol == 0 {
		return 0, symbolCallError("IOConnectUnmapMemory", "10.0", _iOConnectUnmapMemoryErr)
	}
	_r1 := appleffi.Call4(_iOConnectUnmapMemorySymbol, uintptr(connect), uintptr(memoryType), uintptr(fromTask), uintptr(atAddress))
	return int32(_r1), nil
}

// IOConnectUnmapMemory remove a mapping made with IOConnectMapMemory.
//
// It panics if IOConnectUnmapMemory is unavailable at run time;
// use [TryIOConnectUnmapMemory] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514527-ioconnectunmapmemory
func IOConnectUnmapMemory(connect uint32, memoryType uint32, fromTask uint32, atAddress uint64) int32 {
	result, callErr := TryIOConnectUnmapMemory(connect, memoryType, fromTask, atAddress)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOConnectUnmapMemory64Symbol uintptr
var _iOConnectUnmapMemory64Err error

// TryIOConnectUnmapMemory64 is like [IOConnectUnmapMemory64] but returns an error
// instead of panicking if IOConnectUnmapMemory64 is unavailable at run time.
func TryIOConnectUnmapMemory64(connect uint32, memoryType uint32, fromTask uint32, atAddress uint64) (int32, error) {
	if _iOConnectUnmapMemory64Symbol == 0 {
		return 0, symbolCallError("IOConnectUnmapMemory64", "10.5", _iOConnectUnmapMemory64Err)
	}
	_r1 := appleffi.Call4(_iOConnectUnmapMemory64Symbol, uintptr(connect), uintptr(memoryType), uintptr(fromTask), uintptr(atAddress))
	return int32(_r1), nil
}

// IOConnectUnmapMemory64 remove a mapping made with IOConnectMapMemory64.
//
// It panics if IOConnectUnmapMemory64 is unavailable at run time;
// use [TryIOConnectUnmapMemory64] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1514760-ioconnectunmapmemory64
func IOConnectUnmapMemory64(connect uint32, memoryType uint32, fromTask uint32, atAddress uint64) int32 {
	result, callErr := TryIOConnectUnmapMemory64(connect, memoryType, fromTask, atAddress)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCopySystemLoadAdvisoryDetailedSymbol uintptr
var _iOCopySystemLoadAdvisoryDetailedErr error

// TryIOCopySystemLoadAdvisoryDetailed is like [IOCopySystemLoadAdvisoryDetailed] but returns an error
// instead of panicking if IOCopySystemLoadAdvisoryDetailed is unavailable at run time.
func TryIOCopySystemLoadAdvisoryDetailed() (corefoundation.CFDictionaryRef, error) {
	if _iOCopySystemLoadAdvisoryDetailedSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("IOCopySystemLoadAdvisoryDetailed", "10.6", _iOCopySystemLoadAdvisoryDetailedErr)
	}
	_r1 := appleffi.Call0(_iOCopySystemLoadAdvisoryDetailedSymbol)
	return corefoundation.CFDictionaryRef(_r1), nil
}

// IOCopySystemLoadAdvisoryDetailed indicates how user activity, battery level, and thermal level each contribute to the overall "SystemLoadAdvisory" level.
//
// It panics if IOCopySystemLoadAdvisoryDetailed is unavailable at run time;
// use [TryIOCopySystemLoadAdvisoryDetailed] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1557099-iocopysystemloadadvisorydetailed
func IOCopySystemLoadAdvisoryDetailed() corefoundation.CFDictionaryRef {
	result, callErr := TryIOCopySystemLoadAdvisoryDetailed()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCreatePlugInInterfaceForServiceSymbol uintptr
var _iOCreatePlugInInterfaceForServiceErr error

// TryIOCreatePlugInInterfaceForService is like [IOCreatePlugInInterfaceForService] but returns an error
// instead of panicking if IOCreatePlugInInterfaceForService is unavailable at run time.
func TryIOCreatePlugInInterfaceForService(service uint32, pluginType corefoundation.CFUUIDRef, interfaceType corefoundation.CFUUIDRef, theInterface ***IOCFPlugInInterface, theScore *int32) (int32, error) {
	if _iOCreatePlugInInterfaceForServiceSymbol == 0 {
		return 0, symbolCallError("IOCreatePlugInInterfaceForService", "10.0", _iOCreatePlugInInterfaceForServiceErr)
	}
	_r1 := appleffi.Call5(_iOCreatePlugInInterfaceForServiceSymbol, uintptr(service), uintptr(pluginType), uintptr(interfaceType), uintptr(unsafe.Pointer(theInterface)), uintptr(unsafe.Pointer(theScore)))
	return int32(_r1), nil
}

// IOCreatePlugInInterfaceForService.
//
// It panics if IOCreatePlugInInterfaceForService is unavailable at run time;
// use [TryIOCreatePlugInInterfaceForService] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1412429-iocreateplugininterfaceforservic
func IOCreatePlugInInterfaceForService(service uint32, pluginType corefoundation.CFUUIDRef, interfaceType corefoundation.CFUUIDRef, theInterface ***IOCFPlugInInterface, theScore *int32) int32 {
	result, callErr := TryIOCreatePlugInInterfaceForService(service, pluginType, interfaceType, theInterface, theScore)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOCreateReceivePortSymbol uintptr
var _iOCreateReceivePortErr error

// TryIOCreateReceivePort is like [IOCreateReceivePort] but returns an error
// instead of panicking if IOCreateReceivePort is unavailable at run time.
func TryIOCreateReceivePort(msgType uint32, recvPort *uint32) (int32, error) {
	if _iOCreateReceivePortSymbol == 0 {
		return 0, symbolCallError("IOCreateReceivePort", "10.0", _iOCreateReceivePortErr)
	}
	_r1 := appleffi.Call2(_iOCreateReceivePortSymbol, uintptr(msgType), uintptr(unsafe.Pointer(recvPort)))
	return int32(_r1), nil
}

// IOCreateReceivePort creates and returns a mach port suitable for receiving IOKit messages of the specified type.
//
// It panics if IOCreateReceivePort is unavailable at run time;
// use [TryIOCreateReceivePort] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514698-iocreatereceiveport
func IOCreateReceivePort(msgType uint32, recvPort *uint32) int32 {
	result, callErr := TryIOCreateReceivePort(msgType, recvPort)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODataQueueAllocateNotificationPortSymbol uintptr
var _iODataQueueAllocateNotificationPortErr error

// TryIODataQueueAllocateNotificationPort is like [IODataQueueAllocateNotificationPort] but returns an error
// instead of panicking if IODataQueueAllocateNotificationPort is unavailable at run time.
func TryIODataQueueAllocateNotificationPort() (uint32, error) {
	if _iODataQueueAllocateNotificationPortSymbol == 0 {
		return 0, symbolCallError("IODataQueueAllocateNotificationPort", "10.0", _iODataQueueAllocateNotificationPortErr)
	}
	_r1 := appleffi.Call0(_iODataQueueAllocateNotificationPortSymbol)
	return uint32(_r1), nil
}

// IODataQueueAllocateNotificationPort allocates and returns a new mach port able to receive data available notifications from an IODataQueue.
//
// It panics if IODataQueueAllocateNotificationPort is unavailable at run time;
// use [TryIODataQueueAllocateNotificationPort] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514495-iodataqueueallocatenotificationp
func IODataQueueAllocateNotificationPort() uint32 {
	result, callErr := TryIODataQueueAllocateNotificationPort()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODataQueueDataAvailableSymbol uintptr
var _iODataQueueDataAvailableErr error

// TryIODataQueueDataAvailable is like [IODataQueueDataAvailable] but returns an error
// instead of panicking if IODataQueueDataAvailable is unavailable at run time.
func TryIODataQueueDataAvailable(dataQueue *IODataQueueMemory) (bool, error) {
	if _iODataQueueDataAvailableSymbol == 0 {
		return false, symbolCallError("IODataQueueDataAvailable", "10.0", _iODataQueueDataAvailableErr)
	}
	_r1 := appleffi.Call1(_iODataQueueDataAvailableSymbol, uintptr(unsafe.Pointer(dataQueue)))
	return byte(_r1) != 0, nil
}

// IODataQueueDataAvailable used to determine if more data is avilable on the queue.
//
// It panics if IODataQueueDataAvailable is unavailable at run time;
// use [TryIODataQueueDataAvailable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514386-iodataqueuedataavailable
func IODataQueueDataAvailable(dataQueue *IODataQueueMemory) bool {
	result, callErr := TryIODataQueueDataAvailable(dataQueue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODataQueueDequeue func(dataQueue *IODataQueueMemory, data unsafe.Pointer, dataSize *uint32) kernel.IOReturn
var _iODataQueueDequeueErr error

// TryIODataQueueDequeue is like [IODataQueueDequeue] but returns an error
// instead of panicking if IODataQueueDequeue is unavailable at run time.
func TryIODataQueueDequeue(dataQueue *IODataQueueMemory, data unsafe.Pointer, dataSize *uint32) (kernel.IOReturn, error) {
	if _iODataQueueDequeue == nil {
		return *new(kernel.IOReturn), symbolCallError("IODataQueueDequeue", "10.0", _iODataQueueDequeueErr)
	}
	return _iODataQueueDequeue(dataQueue, data, dataSize), nil
}

// IODataQueueDequeue dequeues the next available entry on the queue and copies it into the given data pointer.
//
// It panics if IODataQueueDequeue is unavailable at run time;
// use [TryIODataQueueDequeue] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514287-iodataqueuedequeue
func IODataQueueDequeue(dataQueue *IODataQueueMemory, data unsafe.Pointer, dataSize *uint32) kernel.IOReturn {
	result, callErr := TryIODataQueueDequeue(dataQueue, data, dataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODataQueueEnqueue func(dataQueue *IODataQueueMemory, data unsafe.Pointer, dataSize uint32) kernel.IOReturn
var _iODataQueueEnqueueErr error

// TryIODataQueueEnqueue is like [IODataQueueEnqueue] but returns an error
// instead of panicking if IODataQueueEnqueue is unavailable at run time.
func TryIODataQueueEnqueue(dataQueue *IODataQueueMemory, data unsafe.Pointer, dataSize uint32) (kernel.IOReturn, error) {
	if _iODataQueueEnqueue == nil {
		return *new(kernel.IOReturn), symbolCallError("IODataQueueEnqueue", "10.5", _iODataQueueEnqueueErr)
	}
	return _iODataQueueEnqueue(dataQueue, data, dataSize), nil
}

// IODataQueueEnqueue enqueues a new entry on the queue.
//
// It panics if IODataQueueEnqueue is unavailable at run time;
// use [TryIODataQueueEnqueue] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1514482-iodataqueueenqueue
func IODataQueueEnqueue(dataQueue *IODataQueueMemory, data unsafe.Pointer, dataSize uint32) kernel.IOReturn {
	result, callErr := TryIODataQueueEnqueue(dataQueue, data, dataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODataQueuePeekSymbol uintptr
var _iODataQueuePeekErr error

// TryIODataQueuePeek is like [IODataQueuePeek] but returns an error
// instead of panicking if IODataQueuePeek is unavailable at run time.
func TryIODataQueuePeek(dataQueue *IODataQueueMemory) (*IODataQueueEntry, error) {
	if _iODataQueuePeekSymbol == 0 {
		return nil, symbolCallError("IODataQueuePeek", "10.0", _iODataQueuePeekErr)
	}
	_r1 := appleffi.Call1(_iODataQueuePeekSymbol, uintptr(unsafe.Pointer(dataQueue)))
	return *(*(*IODataQueueEntry))(unsafe.Pointer(&_r1)), nil
}

// IODataQueuePeek used to peek at the next entry on the queue.
//
// It panics if IODataQueuePeek is unavailable at run time;
// use [TryIODataQueuePeek] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514649-iodataqueuepeek
func IODataQueuePeek(dataQueue *IODataQueueMemory) *IODataQueueEntry {
	result, callErr := TryIODataQueuePeek(dataQueue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODataQueueSetNotificationPort func(dataQueue *IODataQueueMemory, notifyPort uint32) kernel.IOReturn
var _iODataQueueSetNotificationPortErr error

// TryIODataQueueSetNotificationPort is like [IODataQueueSetNotificationPort] but returns an error
// instead of panicking if IODataQueueSetNotificationPort is unavailable at run time.
func TryIODataQueueSetNotificationPort(dataQueue *IODataQueueMemory, notifyPort uint32) (kernel.IOReturn, error) {
	if _iODataQueueSetNotificationPort == nil {
		return *new(kernel.IOReturn), symbolCallError("IODataQueueSetNotificationPort", "10.5", _iODataQueueSetNotificationPortErr)
	}
	return _iODataQueueSetNotificationPort(dataQueue, notifyPort), nil
}

// IODataQueueSetNotificationPort creates a simple mach message targeting the mach port specified in port.
//
// It panics if IODataQueueSetNotificationPort is unavailable at run time;
// use [TryIODataQueueSetNotificationPort] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1514301-iodataqueuesetnotificationport
func IODataQueueSetNotificationPort(dataQueue *IODataQueueMemory, notifyPort uint32) kernel.IOReturn {
	result, callErr := TryIODataQueueSetNotificationPort(dataQueue, notifyPort)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODataQueueWaitForAvailableData func(dataQueue *IODataQueueMemory, notificationPort uint32) kernel.IOReturn
var _iODataQueueWaitForAvailableDataErr error

// TryIODataQueueWaitForAvailableData is like [IODataQueueWaitForAvailableData] but returns an error
// instead of panicking if IODataQueueWaitForAvailableData is unavailable at run time.
func TryIODataQueueWaitForAvailableData(dataQueue *IODataQueueMemory, notificationPort uint32) (kernel.IOReturn, error) {
	if _iODataQueueWaitForAvailableData == nil {
		return *new(kernel.IOReturn), symbolCallError("IODataQueueWaitForAvailableData", "10.0", _iODataQueueWaitForAvailableDataErr)
	}
	return _iODataQueueWaitForAvailableData(dataQueue, notificationPort), nil
}

// IODataQueueWaitForAvailableData wait for an incoming dataAvailable message on the given notifyPort.
//
// It panics if IODataQueueWaitForAvailableData is unavailable at run time;
// use [TryIODataQueueWaitForAvailableData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514696-iodataqueuewaitforavailabledata
func IODataQueueWaitForAvailableData(dataQueue *IODataQueueMemory, notificationPort uint32) kernel.IOReturn {
	result, callErr := TryIODataQueueWaitForAvailableData(dataQueue, notificationPort)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODeregisterApp func(notifier *uint32) kernel.IOReturn
var _iODeregisterAppErr error

// TryIODeregisterApp is like [IODeregisterApp] but returns an error
// instead of panicking if IODeregisterApp is unavailable at run time.
func TryIODeregisterApp(notifier *uint32) (kernel.IOReturn, error) {
	if _iODeregisterApp == nil {
		return *new(kernel.IOReturn), symbolCallError("IODeregisterApp", "10.0", _iODeregisterAppErr)
	}
	return _iODeregisterApp(notifier), nil
}

// IODeregisterApp disconnects the caller from an IOService after receiving power state change notifications from the IOService.
//
// It panics if IODeregisterApp is unavailable at run time;
// use [TryIODeregisterApp] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1557129-ioderegisterapp
func IODeregisterApp(notifier *uint32) kernel.IOReturn {
	result, callErr := TryIODeregisterApp(notifier)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODeregisterForSystemPower func(notifier *uint32) kernel.IOReturn
var _iODeregisterForSystemPowerErr error

// TryIODeregisterForSystemPower is like [IODeregisterForSystemPower] but returns an error
// instead of panicking if IODeregisterForSystemPower is unavailable at run time.
func TryIODeregisterForSystemPower(notifier *uint32) (kernel.IOReturn, error) {
	if _iODeregisterForSystemPower == nil {
		return *new(kernel.IOReturn), symbolCallError("IODeregisterForSystemPower", "10.0", _iODeregisterForSystemPowerErr)
	}
	return _iODeregisterForSystemPower(notifier), nil
}

// IODeregisterForSystemPower disconnects the caller from the Root Power Domain IOService after receiving system power state change notifications.
//
// It panics if IODeregisterForSystemPower is unavailable at run time;
// use [TryIODeregisterForSystemPower] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1557132-ioderegisterforsystempower
func IODeregisterForSystemPower(notifier *uint32) kernel.IOReturn {
	result, callErr := TryIODeregisterForSystemPower(notifier)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODestroyPlugInInterfaceSymbol uintptr
var _iODestroyPlugInInterfaceErr error

// TryIODestroyPlugInInterface is like [IODestroyPlugInInterface] but returns an error
// instead of panicking if IODestroyPlugInInterface is unavailable at run time.
func TryIODestroyPlugInInterface(interface_ **IOCFPlugInInterface) (int32, error) {
	if _iODestroyPlugInInterfaceSymbol == 0 {
		return 0, symbolCallError("IODestroyPlugInInterface", "10.0", _iODestroyPlugInInterfaceErr)
	}
	_r1 := appleffi.Call1(_iODestroyPlugInInterfaceSymbol, uintptr(unsafe.Pointer(interface_)))
	return int32(_r1), nil
}

// IODestroyPlugInInterface.
//
// It panics if IODestroyPlugInInterface is unavailable at run time;
// use [TryIODestroyPlugInInterface] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1412425-iodestroyplugininterface
func IODestroyPlugInInterface(interface_ **IOCFPlugInInterface) int32 {
	result, callErr := TryIODestroyPlugInInterface(interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODispatchCalloutFromMessageSymbol uintptr
var _iODispatchCalloutFromMessageErr error

// TryIODispatchCalloutFromMessage is like [IODispatchCalloutFromMessage] but returns an error
// instead of panicking if IODispatchCalloutFromMessage is unavailable at run time.
func TryIODispatchCalloutFromMessage(unused unsafe.Pointer, msg *kernel.MachMsgHeader, reference unsafe.Pointer) error {
	if _iODispatchCalloutFromMessageSymbol == 0 {
		return symbolCallError("IODispatchCalloutFromMessage", "10.0", _iODispatchCalloutFromMessageErr)
	}
	appleffi.Call3(_iODispatchCalloutFromMessageSymbol, uintptr(unused), uintptr(unsafe.Pointer(msg)), uintptr(reference))
	return nil
}

// IODispatchCalloutFromMessage dispatches callback notifications from a mach message.
//
// It panics if IODispatchCalloutFromMessage is unavailable at run time;
// use [TryIODispatchCalloutFromMessage] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514775-iodispatchcalloutfrommessage
func IODispatchCalloutFromMessage(unused unsafe.Pointer, msg *kernel.MachMsgHeader, reference unsafe.Pointer) {
	if callErr := TryIODispatchCalloutFromMessage(unused, msg, reference); callErr != nil {
		panic(callErr)
	}
}

var _iODisplayCommitParameters func(service uint32, options uint32) kernel.IOReturn
var _iODisplayCommitParametersErr error

// TryIODisplayCommitParameters is like [IODisplayCommitParameters] but returns an error
// instead of panicking if IODisplayCommitParameters is unavailable at run time.
func TryIODisplayCommitParameters(service uint32, options uint32) (kernel.IOReturn, error) {
	if _iODisplayCommitParameters == nil {
		return *new(kernel.IOReturn), symbolCallError("IODisplayCommitParameters", "10.0", _iODisplayCommitParametersErr)
	}
	return _iODisplayCommitParameters(service, options), nil
}

// IODisplayCommitParameters.
//
// It panics if IODisplayCommitParameters is unavailable at run time;
// use [TryIODisplayCommitParameters] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1574906-iodisplaycommitparameters
func IODisplayCommitParameters(service uint32, options uint32) kernel.IOReturn {
	result, callErr := TryIODisplayCommitParameters(service, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODisplayCopyFloatParameters func(service uint32, options uint32, params *corefoundation.CFDictionaryRef) kernel.IOReturn
var _iODisplayCopyFloatParametersErr error

// TryIODisplayCopyFloatParameters is like [IODisplayCopyFloatParameters] but returns an error
// instead of panicking if IODisplayCopyFloatParameters is unavailable at run time.
func TryIODisplayCopyFloatParameters(service uint32, options uint32, params *corefoundation.CFDictionaryRef) (kernel.IOReturn, error) {
	if _iODisplayCopyFloatParameters == nil {
		return *new(kernel.IOReturn), symbolCallError("IODisplayCopyFloatParameters", "10.0", _iODisplayCopyFloatParametersErr)
	}
	return _iODisplayCopyFloatParameters(service, options, params), nil
}

// IODisplayCopyFloatParameters.
//
// It panics if IODisplayCopyFloatParameters is unavailable at run time;
// use [TryIODisplayCopyFloatParameters] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1574891-iodisplaycopyfloatparameters
func IODisplayCopyFloatParameters(service uint32, options uint32, params *corefoundation.CFDictionaryRef) kernel.IOReturn {
	result, callErr := TryIODisplayCopyFloatParameters(service, options, params)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODisplayCopyParameters func(service uint32, options uint32, params *corefoundation.CFDictionaryRef) kernel.IOReturn
var _iODisplayCopyParametersErr error

// TryIODisplayCopyParameters is like [IODisplayCopyParameters] but returns an error
// instead of panicking if IODisplayCopyParameters is unavailable at run time.
func TryIODisplayCopyParameters(service uint32, options uint32, params *corefoundation.CFDictionaryRef) (kernel.IOReturn, error) {
	if _iODisplayCopyParameters == nil {
		return *new(kernel.IOReturn), symbolCallError("IODisplayCopyParameters", "10.0", _iODisplayCopyParametersErr)
	}
	return _iODisplayCopyParameters(service, options, params), nil
}

// IODisplayCopyParameters.
//
// It panics if IODisplayCopyParameters is unavailable at run time;
// use [TryIODisplayCopyParameters] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1574865-iodisplaycopyparameters
func IODisplayCopyParameters(service uint32, options uint32, params *corefoundation.CFDictionaryRef) kernel.IOReturn {
	result, callErr := TryIODisplayCopyParameters(service, options, params)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODisplayCreateInfoDictionarySymbol uintptr
var _iODisplayCreateInfoDictionaryErr error

// TryIODisplayCreateInfoDictionary is like [IODisplayCreateInfoDictionary] but returns an error
// instead of panicking if IODisplayCreateInfoDictionary is unavailable at run time.
func TryIODisplayCreateInfoDictionary(framebuffer uint32, options uint32) (corefoundation.CFDictionaryRef, error) {
	if _iODisplayCreateInfoDictionarySymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("IODisplayCreateInfoDictionary", "10.0", _iODisplayCreateInfoDictionaryErr)
	}
	_r1 := appleffi.Call2(_iODisplayCreateInfoDictionarySymbol, uintptr(framebuffer), uintptr(options))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// IODisplayCreateInfoDictionary create a CFDictionary with information about display hardware.
//
// It panics if IODisplayCreateInfoDictionary is unavailable at run time;
// use [TryIODisplayCreateInfoDictionary] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1574917-iodisplaycreateinfodictionary
func IODisplayCreateInfoDictionary(framebuffer uint32, options uint32) corefoundation.CFDictionaryRef {
	result, callErr := TryIODisplayCreateInfoDictionary(framebuffer, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODisplayForFramebufferSymbol uintptr
var _iODisplayForFramebufferErr error

// TryIODisplayForFramebuffer is like [IODisplayForFramebuffer] but returns an error
// instead of panicking if IODisplayForFramebuffer is unavailable at run time.
func TryIODisplayForFramebuffer(framebuffer uint32, options uint32) (uint32, error) {
	if _iODisplayForFramebufferSymbol == 0 {
		return 0, symbolCallError("IODisplayForFramebuffer", "10.7", _iODisplayForFramebufferErr)
	}
	_r1 := appleffi.Call2(_iODisplayForFramebufferSymbol, uintptr(framebuffer), uintptr(options))
	return uint32(_r1), nil
}

// IODisplayForFramebuffer.
//
// It panics if IODisplayForFramebuffer is unavailable at run time;
// use [TryIODisplayForFramebuffer] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1574899-iodisplayforframebuffer
func IODisplayForFramebuffer(framebuffer uint32, options uint32) uint32 {
	result, callErr := TryIODisplayForFramebuffer(framebuffer, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODisplayGetFloatParameter func(service uint32, options uint32, parameterName corefoundation.CFStringRef, value *float32) kernel.IOReturn
var _iODisplayGetFloatParameterErr error

// TryIODisplayGetFloatParameter is like [IODisplayGetFloatParameter] but returns an error
// instead of panicking if IODisplayGetFloatParameter is unavailable at run time.
func TryIODisplayGetFloatParameter(service uint32, options uint32, parameterName corefoundation.CFStringRef, value []float32) (kernel.IOReturn, error) {
	if _iODisplayGetFloatParameter == nil {
		return *new(kernel.IOReturn), symbolCallError("IODisplayGetFloatParameter", "10.0", _iODisplayGetFloatParameterErr)
	}
	return _iODisplayGetFloatParameter(service, options, parameterName, unsafe.SliceData(value)), nil
}

// IODisplayGetFloatParameter.
//
// It panics if IODisplayGetFloatParameter is unavailable at run time;
// use [TryIODisplayGetFloatParameter] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1574900-iodisplaygetfloatparameter
func IODisplayGetFloatParameter(service uint32, options uint32, parameterName corefoundation.CFStringRef, value []float32) kernel.IOReturn {
	result, callErr := TryIODisplayGetFloatParameter(service, options, parameterName, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODisplayGetIntegerRangeParameter func(service uint32, options uint32, parameterName corefoundation.CFStringRef, value *int32, min *int32, max *int32) kernel.IOReturn
var _iODisplayGetIntegerRangeParameterErr error

// TryIODisplayGetIntegerRangeParameter is like [IODisplayGetIntegerRangeParameter] but returns an error
// instead of panicking if IODisplayGetIntegerRangeParameter is unavailable at run time.
func TryIODisplayGetIntegerRangeParameter(service uint32, options uint32, parameterName corefoundation.CFStringRef, value *int32, min *int32, max *int32) (kernel.IOReturn, error) {
	if _iODisplayGetIntegerRangeParameter == nil {
		return *new(kernel.IOReturn), symbolCallError("IODisplayGetIntegerRangeParameter", "10.0", _iODisplayGetIntegerRangeParameterErr)
	}
	return _iODisplayGetIntegerRangeParameter(service, options, parameterName, value, min, max), nil
}

// IODisplayGetIntegerRangeParameter.
//
// It panics if IODisplayGetIntegerRangeParameter is unavailable at run time;
// use [TryIODisplayGetIntegerRangeParameter] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1574908-iodisplaygetintegerrangeparamete
func IODisplayGetIntegerRangeParameter(service uint32, options uint32, parameterName corefoundation.CFStringRef, value *int32, min *int32, max *int32) kernel.IOReturn {
	result, callErr := TryIODisplayGetIntegerRangeParameter(service, options, parameterName, value, min, max)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODisplayMatchDictionariesSymbol uintptr
var _iODisplayMatchDictionariesErr error

// TryIODisplayMatchDictionaries is like [IODisplayMatchDictionaries] but returns an error
// instead of panicking if IODisplayMatchDictionaries is unavailable at run time.
func TryIODisplayMatchDictionaries(matching1 corefoundation.CFDictionaryRef, matching2 corefoundation.CFDictionaryRef, options uint32) (int32, error) {
	if _iODisplayMatchDictionariesSymbol == 0 {
		return 0, symbolCallError("IODisplayMatchDictionaries", "10.0", _iODisplayMatchDictionariesErr)
	}
	_r1 := appleffi.Call3(_iODisplayMatchDictionariesSymbol, uintptr(matching1), uintptr(matching2), uintptr(options))
	return int32(_r1), nil
}

// IODisplayMatchDictionaries match two display information dictionaries to see if they are for the same display.
//
// It panics if IODisplayMatchDictionaries is unavailable at run time;
// use [TryIODisplayMatchDictionaries] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1574879-iodisplaymatchdictionaries
func IODisplayMatchDictionaries(matching1 corefoundation.CFDictionaryRef, matching2 corefoundation.CFDictionaryRef, options uint32) int32 {
	result, callErr := TryIODisplayMatchDictionaries(matching1, matching2, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODisplaySetFloatParameter func(service uint32, options uint32, parameterName corefoundation.CFStringRef, value float32) kernel.IOReturn
var _iODisplaySetFloatParameterErr error

// TryIODisplaySetFloatParameter is like [IODisplaySetFloatParameter] but returns an error
// instead of panicking if IODisplaySetFloatParameter is unavailable at run time.
func TryIODisplaySetFloatParameter(service uint32, options uint32, parameterName corefoundation.CFStringRef, value float32) (kernel.IOReturn, error) {
	if _iODisplaySetFloatParameter == nil {
		return *new(kernel.IOReturn), symbolCallError("IODisplaySetFloatParameter", "10.0", _iODisplaySetFloatParameterErr)
	}
	return _iODisplaySetFloatParameter(service, options, parameterName, value), nil
}

// IODisplaySetFloatParameter.
//
// It panics if IODisplaySetFloatParameter is unavailable at run time;
// use [TryIODisplaySetFloatParameter] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1574926-iodisplaysetfloatparameter
func IODisplaySetFloatParameter(service uint32, options uint32, parameterName corefoundation.CFStringRef, value float32) kernel.IOReturn {
	result, callErr := TryIODisplaySetFloatParameter(service, options, parameterName, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODisplaySetIntegerParameter func(service uint32, options uint32, parameterName corefoundation.CFStringRef, value int32) kernel.IOReturn
var _iODisplaySetIntegerParameterErr error

// TryIODisplaySetIntegerParameter is like [IODisplaySetIntegerParameter] but returns an error
// instead of panicking if IODisplaySetIntegerParameter is unavailable at run time.
func TryIODisplaySetIntegerParameter(service uint32, options uint32, parameterName corefoundation.CFStringRef, value int32) (kernel.IOReturn, error) {
	if _iODisplaySetIntegerParameter == nil {
		return *new(kernel.IOReturn), symbolCallError("IODisplaySetIntegerParameter", "10.0", _iODisplaySetIntegerParameterErr)
	}
	return _iODisplaySetIntegerParameter(service, options, parameterName, value), nil
}

// IODisplaySetIntegerParameter.
//
// It panics if IODisplaySetIntegerParameter is unavailable at run time;
// use [TryIODisplaySetIntegerParameter] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1574915-iodisplaysetintegerparameter
func IODisplaySetIntegerParameter(service uint32, options uint32, parameterName corefoundation.CFStringRef, value int32) kernel.IOReturn {
	result, callErr := TryIODisplaySetIntegerParameter(service, options, parameterName, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iODisplaySetParameters func(service uint32, options uint32, params corefoundation.CFDictionaryRef) kernel.IOReturn
var _iODisplaySetParametersErr error

// TryIODisplaySetParameters is like [IODisplaySetParameters] but returns an error
// instead of panicking if IODisplaySetParameters is unavailable at run time.
func TryIODisplaySetParameters(service uint32, options uint32, params corefoundation.CFDictionaryRef) (kernel.IOReturn, error) {
	if _iODisplaySetParameters == nil {
		return *new(kernel.IOReturn), symbolCallError("IODisplaySetParameters", "10.0", _iODisplaySetParametersErr)
	}
	return _iODisplaySetParameters(service, options, params), nil
}

// IODisplaySetParameters.
//
// It panics if IODisplaySetParameters is unavailable at run time;
// use [TryIODisplaySetParameters] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1574878-iodisplaysetparameters
func IODisplaySetParameters(service uint32, options uint32, params corefoundation.CFDictionaryRef) kernel.IOReturn {
	result, callErr := TryIODisplaySetParameters(service, options, params)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOFBCopyI2CInterfaceForBus func(framebuffer uint32, bus uint32, interface_ *uint32) kernel.IOReturn
var _iOFBCopyI2CInterfaceForBusErr error

// TryIOFBCopyI2CInterfaceForBus is like [IOFBCopyI2CInterfaceForBus] but returns an error
// instead of panicking if IOFBCopyI2CInterfaceForBus is unavailable at run time.
func TryIOFBCopyI2CInterfaceForBus(framebuffer uint32, bus uint32, interface_ *uint32) (kernel.IOReturn, error) {
	if _iOFBCopyI2CInterfaceForBus == nil {
		return *new(kernel.IOReturn), symbolCallError("IOFBCopyI2CInterfaceForBus", "10.3", _iOFBCopyI2CInterfaceForBusErr)
	}
	return _iOFBCopyI2CInterfaceForBus(framebuffer, bus, interface_), nil
}

// IOFBCopyI2CInterfaceForBus returns an instance of an I2C bus interface, associated with an IOFramebuffer instance / bus index pair.
//
// It panics if IOFBCopyI2CInterfaceForBus is unavailable at run time;
// use [TryIOFBCopyI2CInterfaceForBus] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/iokit/1410345-iofbcopyi2cinterfaceforbus
func IOFBCopyI2CInterfaceForBus(framebuffer uint32, bus uint32, interface_ *uint32) kernel.IOReturn {
	result, callErr := TryIOFBCopyI2CInterfaceForBus(framebuffer, bus, interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOFBGetI2CInterfaceCount func(framebuffer uint32, count *uint32) kernel.IOReturn
var _iOFBGetI2CInterfaceCountErr error

// TryIOFBGetI2CInterfaceCount is like [IOFBGetI2CInterfaceCount] but returns an error
// instead of panicking if IOFBGetI2CInterfaceCount is unavailable at run time.
func TryIOFBGetI2CInterfaceCount(framebuffer uint32, count *uint32) (kernel.IOReturn, error) {
	if _iOFBGetI2CInterfaceCount == nil {
		return *new(kernel.IOReturn), symbolCallError("IOFBGetI2CInterfaceCount", "10.3", _iOFBGetI2CInterfaceCountErr)
	}
	return _iOFBGetI2CInterfaceCount(framebuffer, count), nil
}

// IOFBGetI2CInterfaceCount returns a count of I2C interfaces available associated with an IOFramebuffer instance.
//
// It panics if IOFBGetI2CInterfaceCount is unavailable at run time;
// use [TryIOFBGetI2CInterfaceCount] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/iokit/1410333-iofbgeti2cinterfacecount
func IOFBGetI2CInterfaceCount(framebuffer uint32, count *uint32) kernel.IOReturn {
	result, callErr := TryIOFBGetI2CInterfaceCount(framebuffer, count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOFramebufferOpenSymbol uintptr
var _iOFramebufferOpenErr error

// TryIOFramebufferOpen is like [IOFramebufferOpen] but returns an error
// instead of panicking if IOFramebufferOpen is unavailable at run time.
func TryIOFramebufferOpen(service uint32, owningTask uint32, type_ uint32, connect *uint32) (int32, error) {
	if _iOFramebufferOpenSymbol == 0 {
		return 0, symbolCallError("IOFramebufferOpen", "10.0", _iOFramebufferOpenErr)
	}
	_r1 := appleffi.Call4(_iOFramebufferOpenSymbol, uintptr(service), uintptr(owningTask), uintptr(type_), uintptr(unsafe.Pointer(connect)))
	return int32(_r1), nil
}

// IOFramebufferOpen.
//
// It panics if IOFramebufferOpen is unavailable at run time;
// use [TryIOFramebufferOpen] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1574872-ioframebufferopen
func IOFramebufferOpen(service uint32, owningTask uint32, type_ uint32, connect *uint32) int32 {
	result, callErr := TryIOFramebufferOpen(service, owningTask, type_, connect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOGetSystemLoadAdvisorySymbol uintptr
var _iOGetSystemLoadAdvisoryErr error

// TryIOGetSystemLoadAdvisory is like [IOGetSystemLoadAdvisory] but returns an error
// instead of panicking if IOGetSystemLoadAdvisory is unavailable at run time.
func TryIOGetSystemLoadAdvisory() (IOSystemLoadAdvisoryLevel, error) {
	if _iOGetSystemLoadAdvisorySymbol == 0 {
		return *new(IOSystemLoadAdvisoryLevel), symbolCallError("IOGetSystemLoadAdvisory", "10.6", _iOGetSystemLoadAdvisoryErr)
	}
	_r1 := appleffi.Call0(_iOGetSystemLoadAdvisorySymbol)
	return IOSystemLoadAdvisoryLevel(_r1), nil
}

// IOGetSystemLoadAdvisory returns a hint about whether now would be a good time to perform time-insensitive work.
//
// It panics if IOGetSystemLoadAdvisory is unavailable at run time;
// use [TryIOGetSystemLoadAdvisory] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1557110-iogetsystemloadadvisory
func IOGetSystemLoadAdvisory() IOSystemLoadAdvisoryLevel {
	result, callErr := TryIOGetSystemLoadAdvisory()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDAccessCheckAuditToken func(requestType IOHIDRequestType, token struct{ Val [8]uint32 }) bool
var _iOHIDAccessCheckAuditTokenErr error

// TryIOHIDAccessCheckAuditToken is like [IOHIDAccessCheckAuditToken] but returns an error
// instead of panicking if IOHIDAccessCheckAuditToken is unavailable at run time.
func TryIOHIDAccessCheckAuditToken(requestType IOHIDRequestType, token struct{ Val [8]uint32 }) (bool, error) {
	if _iOHIDAccessCheckAuditToken == nil {
		return false, symbolCallError("IOHIDAccessCheckAuditToken", "10.15", _iOHIDAccessCheckAuditTokenErr)
	}
	return _iOHIDAccessCheckAuditToken(requestType, token), nil
}

// IOHIDAccessCheckAuditToken.
//
// It panics if IOHIDAccessCheckAuditToken is unavailable at run time;
// use [TryIOHIDAccessCheckAuditToken] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/4423108-iohidaccesscheckaudittoken
func IOHIDAccessCheckAuditToken(requestType IOHIDRequestType, token struct{ Val [8]uint32 }) bool {
	result, callErr := TryIOHIDAccessCheckAuditToken(requestType, token)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDCheckAccessSymbol uintptr
var _iOHIDCheckAccessErr error

// TryIOHIDCheckAccess is like [IOHIDCheckAccess] but returns an error
// instead of panicking if IOHIDCheckAccess is unavailable at run time.
func TryIOHIDCheckAccess(requestType IOHIDRequestType) (IOHIDAccessType, error) {
	if _iOHIDCheckAccessSymbol == 0 {
		return *new(IOHIDAccessType), symbolCallError("IOHIDCheckAccess", "10.15", _iOHIDCheckAccessErr)
	}
	_r1 := appleffi.Call1(_iOHIDCheckAccessSymbol, uintptr(requestType))
	return IOHIDAccessType(_r1), nil
}

// IOHIDCheckAccess.
//
// It panics if IOHIDCheckAccess is unavailable at run time;
// use [TryIOHIDCheckAccess] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3181573-iohidcheckaccess
func IOHIDCheckAccess(requestType IOHIDRequestType) IOHIDAccessType {
	result, callErr := TryIOHIDCheckAccess(requestType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDCopyCFTypeParameterSymbol uintptr
var _iOHIDCopyCFTypeParameterErr error

// TryIOHIDCopyCFTypeParameter is like [IOHIDCopyCFTypeParameter] but returns an error
// instead of panicking if IOHIDCopyCFTypeParameter is unavailable at run time.
func TryIOHIDCopyCFTypeParameter(handle uint32, key corefoundation.CFStringRef, parameter *corefoundation.CFTypeRef) (int32, error) {
	if _iOHIDCopyCFTypeParameterSymbol == 0 {
		return 0, symbolCallError("IOHIDCopyCFTypeParameter", "10.3", _iOHIDCopyCFTypeParameterErr)
	}
	_r1 := appleffi.Call3(_iOHIDCopyCFTypeParameterSymbol, uintptr(handle), uintptr(key), uintptr(unsafe.Pointer(parameter)))
	return int32(_r1), nil
}

// IOHIDCopyCFTypeParameter.
//
// It panics if IOHIDCopyCFTypeParameter is unavailable at run time;
// use [TryIOHIDCopyCFTypeParameter] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/iokit/1555415-iohidcopycftypeparameter
func IOHIDCopyCFTypeParameter(handle uint32, key corefoundation.CFStringRef, parameter *corefoundation.CFTypeRef) int32 {
	result, callErr := TryIOHIDCopyCFTypeParameter(handle, key, parameter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDCreateSharedMemorySymbol uintptr
var _iOHIDCreateSharedMemoryErr error

// TryIOHIDCreateSharedMemory is like [IOHIDCreateSharedMemory] but returns an error
// instead of panicking if IOHIDCreateSharedMemory is unavailable at run time.
func TryIOHIDCreateSharedMemory(connect uint32, version uint32) (int32, error) {
	if _iOHIDCreateSharedMemorySymbol == 0 {
		return 0, symbolCallError("IOHIDCreateSharedMemory", "10.0", _iOHIDCreateSharedMemoryErr)
	}
	_r1 := appleffi.Call2(_iOHIDCreateSharedMemorySymbol, uintptr(connect), uintptr(version))
	return int32(_r1), nil
}

// IOHIDCreateSharedMemory.
//
// It panics if IOHIDCreateSharedMemory is unavailable at run time;
// use [TryIOHIDCreateSharedMemory] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1555393-iohidcreatesharedmemory
func IOHIDCreateSharedMemory(connect uint32, version uint32) int32 {
	result, callErr := TryIOHIDCreateSharedMemory(connect, version)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceActivate func(device IOHIDDeviceRef)
var _iOHIDDeviceActivateErr error

// TryIOHIDDeviceActivate is like [IOHIDDeviceActivate] but returns an error
// instead of panicking if IOHIDDeviceActivate is unavailable at run time.
func TryIOHIDDeviceActivate(device IOHIDDeviceRef) error {
	if _iOHIDDeviceActivate == nil {
		return symbolCallError("IOHIDDeviceActivate", "10.15", _iOHIDDeviceActivateErr)
	}
	_iOHIDDeviceActivate(device)
	return nil
}

// IOHIDDeviceActivate.
//
// It panics if IOHIDDeviceActivate is unavailable at run time;
// use [TryIOHIDDeviceActivate] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042781-iohiddeviceactivate
func IOHIDDeviceActivate(device IOHIDDeviceRef) {
	if callErr := TryIOHIDDeviceActivate(device); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDDeviceCancel func(device IOHIDDeviceRef)
var _iOHIDDeviceCancelErr error

// TryIOHIDDeviceCancel is like [IOHIDDeviceCancel] but returns an error
// instead of panicking if IOHIDDeviceCancel is unavailable at run time.
func TryIOHIDDeviceCancel(device IOHIDDeviceRef) error {
	if _iOHIDDeviceCancel == nil {
		return symbolCallError("IOHIDDeviceCancel", "10.15", _iOHIDDeviceCancelErr)
	}
	_iOHIDDeviceCancel(device)
	return nil
}

// IOHIDDeviceCancel.
//
// It panics if IOHIDDeviceCancel is unavailable at run time;
// use [TryIOHIDDeviceCancel] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042782-iohiddevicecancel
func IOHIDDeviceCancel(device IOHIDDeviceRef) {
	if callErr := TryIOHIDDeviceCancel(device); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDDeviceClose func(device IOHIDDeviceRef, options uint32) kernel.IOReturn
var _iOHIDDeviceCloseErr error

// TryIOHIDDeviceClose is like [IOHIDDeviceClose] but returns an error
// instead of panicking if IOHIDDeviceClose is unavailable at run time.
func TryIOHIDDeviceClose(device IOHIDDeviceRef, options uint32) (kernel.IOReturn, error) {
	if _iOHIDDeviceClose == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceClose", "10.5", _iOHIDDeviceCloseErr)
	}
	return _iOHIDDeviceClose(device, options), nil
}

// IOHIDDeviceClose closes communication with a HID device.
//
// It panics if IOHIDDeviceClose is unavailable at run time;
// use [TryIOHIDDeviceClose] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588668-iohiddeviceclose
func IOHIDDeviceClose(device IOHIDDeviceRef, options uint32) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceClose(device, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceConformsTo func(device IOHIDDeviceRef, usagePage uint32, usage uint32) bool
var _iOHIDDeviceConformsToErr error

// TryIOHIDDeviceConformsTo is like [IOHIDDeviceConformsTo] but returns an error
// instead of panicking if IOHIDDeviceConformsTo is unavailable at run time.
func TryIOHIDDeviceConformsTo(device IOHIDDeviceRef, usagePage uint32, usage uint32) (bool, error) {
	if _iOHIDDeviceConformsTo == nil {
		return false, symbolCallError("IOHIDDeviceConformsTo", "10.5", _iOHIDDeviceConformsToErr)
	}
	return _iOHIDDeviceConformsTo(device, usagePage, usage), nil
}

// IOHIDDeviceConformsTo convenience function that scans the Application Collection elements to see if it conforms to the provided usagePage and usage.
//
// It panics if IOHIDDeviceConformsTo is unavailable at run time;
// use [TryIOHIDDeviceConformsTo] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588665-iohiddeviceconformsto
func IOHIDDeviceConformsTo(device IOHIDDeviceRef, usagePage uint32, usage uint32) bool {
	result, callErr := TryIOHIDDeviceConformsTo(device, usagePage, usage)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceCopyMatchingElements func(device IOHIDDeviceRef, matching corefoundation.CFDictionaryRef, options uint32) corefoundation.CFArrayRef
var _iOHIDDeviceCopyMatchingElementsErr error

// TryIOHIDDeviceCopyMatchingElements is like [IOHIDDeviceCopyMatchingElements] but returns an error
// instead of panicking if IOHIDDeviceCopyMatchingElements is unavailable at run time.
func TryIOHIDDeviceCopyMatchingElements(device IOHIDDeviceRef, matching corefoundation.CFDictionaryRef, options uint32) (corefoundation.CFArrayRef, error) {
	if _iOHIDDeviceCopyMatchingElements == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("IOHIDDeviceCopyMatchingElements", "10.5", _iOHIDDeviceCopyMatchingElementsErr)
	}
	return _iOHIDDeviceCopyMatchingElements(device, matching, options), nil
}

// IOHIDDeviceCopyMatchingElements obtains HID elements that match the criteria contained in the matching dictionary.
//
// It panics if IOHIDDeviceCopyMatchingElements is unavailable at run time;
// use [TryIOHIDDeviceCopyMatchingElements] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588671-iohiddevicecopymatchingelements
func IOHIDDeviceCopyMatchingElements(device IOHIDDeviceRef, matching corefoundation.CFDictionaryRef, options uint32) corefoundation.CFArrayRef {
	result, callErr := TryIOHIDDeviceCopyMatchingElements(device, matching, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceCopyValueMultiple func(device IOHIDDeviceRef, elements corefoundation.CFArrayRef, pMultiple *corefoundation.CFDictionaryRef) kernel.IOReturn
var _iOHIDDeviceCopyValueMultipleErr error

// TryIOHIDDeviceCopyValueMultiple is like [IOHIDDeviceCopyValueMultiple] but returns an error
// instead of panicking if IOHIDDeviceCopyValueMultiple is unavailable at run time.
func TryIOHIDDeviceCopyValueMultiple(device IOHIDDeviceRef, elements corefoundation.CFArrayRef, pMultiple *corefoundation.CFDictionaryRef) (kernel.IOReturn, error) {
	if _iOHIDDeviceCopyValueMultiple == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceCopyValueMultiple", "10.5", _iOHIDDeviceCopyValueMultipleErr)
	}
	return _iOHIDDeviceCopyValueMultiple(device, elements, pMultiple), nil
}

// IOHIDDeviceCopyValueMultiple copies a values for multiple elements.
//
// It panics if IOHIDDeviceCopyValueMultiple is unavailable at run time;
// use [TryIOHIDDeviceCopyValueMultiple] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588652-iohiddevicecopyvaluemultiple
func IOHIDDeviceCopyValueMultiple(device IOHIDDeviceRef, elements corefoundation.CFArrayRef, pMultiple *corefoundation.CFDictionaryRef) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceCopyValueMultiple(device, elements, pMultiple)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceCopyValueMultipleWithCallback func(device IOHIDDeviceRef, elements corefoundation.CFArrayRef, pMultiple *corefoundation.CFDictionaryRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn
var _iOHIDDeviceCopyValueMultipleWithCallbackErr error

// TryIOHIDDeviceCopyValueMultipleWithCallback is like [IOHIDDeviceCopyValueMultipleWithCallback] but returns an error
// instead of panicking if IOHIDDeviceCopyValueMultipleWithCallback is unavailable at run time.
func TryIOHIDDeviceCopyValueMultipleWithCallback(device IOHIDDeviceRef, elements corefoundation.CFArrayRef, pMultiple *corefoundation.CFDictionaryRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) (kernel.IOReturn, error) {
	if _iOHIDDeviceCopyValueMultipleWithCallback == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceCopyValueMultipleWithCallback", "10.5", _iOHIDDeviceCopyValueMultipleWithCallbackErr)
	}
	return _iOHIDDeviceCopyValueMultipleWithCallback(device, elements, pMultiple, timeout, callback, context), nil
}

// IOHIDDeviceCopyValueMultipleWithCallback copies a values for multiple elements and returns status via a completion callback.
//
// It panics if IOHIDDeviceCopyValueMultipleWithCallback is unavailable at run time;
// use [TryIOHIDDeviceCopyValueMultipleWithCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588655-iohiddevicecopyvaluemultiplewith
func IOHIDDeviceCopyValueMultipleWithCallback(device IOHIDDeviceRef, elements corefoundation.CFArrayRef, pMultiple *corefoundation.CFDictionaryRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceCopyValueMultipleWithCallback(device, elements, pMultiple, timeout, callback, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceCreate func(allocator corefoundation.CFAllocatorRef, service uint32) IOHIDDeviceRef
var _iOHIDDeviceCreateErr error

// TryIOHIDDeviceCreate is like [IOHIDDeviceCreate] but returns an error
// instead of panicking if IOHIDDeviceCreate is unavailable at run time.
func TryIOHIDDeviceCreate(allocator corefoundation.CFAllocatorRef, service uint32) (IOHIDDeviceRef, error) {
	if _iOHIDDeviceCreate == nil {
		return *new(IOHIDDeviceRef), symbolCallError("IOHIDDeviceCreate", "10.5", _iOHIDDeviceCreateErr)
	}
	return _iOHIDDeviceCreate(allocator, service), nil
}

// IOHIDDeviceCreate creates an element from an io_service_t.
//
// It panics if IOHIDDeviceCreate is unavailable at run time;
// use [TryIOHIDDeviceCreate] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588663-iohiddevicecreate
func IOHIDDeviceCreate(allocator corefoundation.CFAllocatorRef, service uint32) IOHIDDeviceRef {
	result, callErr := TryIOHIDDeviceCreate(allocator, service)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceGetProperty func(device IOHIDDeviceRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef
var _iOHIDDeviceGetPropertyErr error

// TryIOHIDDeviceGetProperty is like [IOHIDDeviceGetProperty] but returns an error
// instead of panicking if IOHIDDeviceGetProperty is unavailable at run time.
func TryIOHIDDeviceGetProperty(device IOHIDDeviceRef, key corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _iOHIDDeviceGetProperty == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOHIDDeviceGetProperty", "10.5", _iOHIDDeviceGetPropertyErr)
	}
	return _iOHIDDeviceGetProperty(device, key), nil
}

// IOHIDDeviceGetProperty obtains a property from an IOHIDDevice.
//
// It panics if IOHIDDeviceGetProperty is unavailable at run time;
// use [TryIOHIDDeviceGetProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588648-iohiddevicegetproperty
func IOHIDDeviceGetProperty(device IOHIDDeviceRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryIOHIDDeviceGetProperty(device, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceGetReport func(device IOHIDDeviceRef, reportType IOHIDReportType, reportID corefoundation.CFIndex, report *byte, pReportLength *int) kernel.IOReturn
var _iOHIDDeviceGetReportErr error

// TryIOHIDDeviceGetReport is like [IOHIDDeviceGetReport] but returns an error
// instead of panicking if IOHIDDeviceGetReport is unavailable at run time.
func TryIOHIDDeviceGetReport(device IOHIDDeviceRef, reportType IOHIDReportType, reportID corefoundation.CFIndex, report []byte, pReportLength *int) (kernel.IOReturn, error) {
	if _iOHIDDeviceGetReport == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceGetReport", "10.5", _iOHIDDeviceGetReportErr)
	}
	return _iOHIDDeviceGetReport(device, reportType, reportID, unsafe.SliceData(report), pReportLength), nil
}

// IOHIDDeviceGetReport obtains a report from the device.
//
// It panics if IOHIDDeviceGetReport is unavailable at run time;
// use [TryIOHIDDeviceGetReport] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588659-iohiddevicegetreport
func IOHIDDeviceGetReport(device IOHIDDeviceRef, reportType IOHIDReportType, reportID corefoundation.CFIndex, report []byte, pReportLength *int) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceGetReport(device, reportType, reportID, report, pReportLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceGetReportWithCallback func(device IOHIDDeviceRef, reportType IOHIDReportType, reportID corefoundation.CFIndex, report *byte, pReportLength *int, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn
var _iOHIDDeviceGetReportWithCallbackErr error

// TryIOHIDDeviceGetReportWithCallback is like [IOHIDDeviceGetReportWithCallback] but returns an error
// instead of panicking if IOHIDDeviceGetReportWithCallback is unavailable at run time.
func TryIOHIDDeviceGetReportWithCallback(device IOHIDDeviceRef, reportType IOHIDReportType, reportID corefoundation.CFIndex, report []byte, pReportLength *int, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) (kernel.IOReturn, error) {
	if _iOHIDDeviceGetReportWithCallback == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceGetReportWithCallback", "10.5", _iOHIDDeviceGetReportWithCallbackErr)
	}
	return _iOHIDDeviceGetReportWithCallback(device, reportType, reportID, unsafe.SliceData(report), pReportLength, timeout, callback, context), nil
}

// IOHIDDeviceGetReportWithCallback obtains a report from the device.
//
// It panics if IOHIDDeviceGetReportWithCallback is unavailable at run time;
// use [TryIOHIDDeviceGetReportWithCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588662-iohiddevicegetreportwithcallback
func IOHIDDeviceGetReportWithCallback(device IOHIDDeviceRef, reportType IOHIDReportType, reportID corefoundation.CFIndex, report []byte, pReportLength *int, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceGetReportWithCallback(device, reportType, reportID, report, pReportLength, timeout, callback, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceGetService func(device IOHIDDeviceRef) uint32
var _iOHIDDeviceGetServiceErr error

// TryIOHIDDeviceGetService is like [IOHIDDeviceGetService] but returns an error
// instead of panicking if IOHIDDeviceGetService is unavailable at run time.
func TryIOHIDDeviceGetService(device IOHIDDeviceRef) (uint32, error) {
	if _iOHIDDeviceGetService == nil {
		return 0, symbolCallError("IOHIDDeviceGetService", "10.6", _iOHIDDeviceGetServiceErr)
	}
	return _iOHIDDeviceGetService(device), nil
}

// IOHIDDeviceGetService returns the io_service_t for an IOHIDDevice, if it has one.
//
// It panics if IOHIDDeviceGetService is unavailable at run time;
// use [TryIOHIDDeviceGetService] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1588646-iohiddevicegetservice
func IOHIDDeviceGetService(device IOHIDDeviceRef) uint32 {
	result, callErr := TryIOHIDDeviceGetService(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceGetTypeIDSymbol uintptr
var _iOHIDDeviceGetTypeIDErr error

// TryIOHIDDeviceGetTypeID is like [IOHIDDeviceGetTypeID] but returns an error
// instead of panicking if IOHIDDeviceGetTypeID is unavailable at run time.
func TryIOHIDDeviceGetTypeID() (uint, error) {
	if _iOHIDDeviceGetTypeIDSymbol == 0 {
		return 0, symbolCallError("IOHIDDeviceGetTypeID", "10.5", _iOHIDDeviceGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_iOHIDDeviceGetTypeIDSymbol)
	return uint(_r1), nil
}

// IOHIDDeviceGetTypeID returns the type identifier of all IOHIDDevice instances.
//
// It panics if IOHIDDeviceGetTypeID is unavailable at run time;
// use [TryIOHIDDeviceGetTypeID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588664-iohiddevicegettypeid
func IOHIDDeviceGetTypeID() uint {
	result, callErr := TryIOHIDDeviceGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceGetValue func(device IOHIDDeviceRef, element IOHIDElementRef, pValue *IOHIDValueRef) kernel.IOReturn
var _iOHIDDeviceGetValueErr error

// TryIOHIDDeviceGetValue is like [IOHIDDeviceGetValue] but returns an error
// instead of panicking if IOHIDDeviceGetValue is unavailable at run time.
func TryIOHIDDeviceGetValue(device IOHIDDeviceRef, element IOHIDElementRef, pValue *IOHIDValueRef) (kernel.IOReturn, error) {
	if _iOHIDDeviceGetValue == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceGetValue", "10.5", _iOHIDDeviceGetValueErr)
	}
	return _iOHIDDeviceGetValue(device, element, pValue), nil
}

// IOHIDDeviceGetValue gets a value for an element.
//
// It panics if IOHIDDeviceGetValue is unavailable at run time;
// use [TryIOHIDDeviceGetValue] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588657-iohiddevicegetvalue
func IOHIDDeviceGetValue(device IOHIDDeviceRef, element IOHIDElementRef, pValue *IOHIDValueRef) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceGetValue(device, element, pValue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceGetValueWithCallback func(device IOHIDDeviceRef, element IOHIDElementRef, pValue *IOHIDValueRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn
var _iOHIDDeviceGetValueWithCallbackErr error

// TryIOHIDDeviceGetValueWithCallback is like [IOHIDDeviceGetValueWithCallback] but returns an error
// instead of panicking if IOHIDDeviceGetValueWithCallback is unavailable at run time.
func TryIOHIDDeviceGetValueWithCallback(device IOHIDDeviceRef, element IOHIDElementRef, pValue *IOHIDValueRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) (kernel.IOReturn, error) {
	if _iOHIDDeviceGetValueWithCallback == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceGetValueWithCallback", "10.5", _iOHIDDeviceGetValueWithCallbackErr)
	}
	return _iOHIDDeviceGetValueWithCallback(device, element, pValue, timeout, callback, context), nil
}

// IOHIDDeviceGetValueWithCallback gets a value for an element and returns status via a completion callback.
//
// It panics if IOHIDDeviceGetValueWithCallback is unavailable at run time;
// use [TryIOHIDDeviceGetValueWithCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588647-iohiddevicegetvaluewithcallback
func IOHIDDeviceGetValueWithCallback(device IOHIDDeviceRef, element IOHIDElementRef, pValue *IOHIDValueRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceGetValueWithCallback(device, element, pValue, timeout, callback, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceGetValueWithOptions func(device IOHIDDeviceRef, element IOHIDElementRef, pValue *IOHIDValueRef, options uint32) kernel.IOReturn
var _iOHIDDeviceGetValueWithOptionsErr error

// TryIOHIDDeviceGetValueWithOptions is like [IOHIDDeviceGetValueWithOptions] but returns an error
// instead of panicking if IOHIDDeviceGetValueWithOptions is unavailable at run time.
func TryIOHIDDeviceGetValueWithOptions(device IOHIDDeviceRef, element IOHIDElementRef, pValue *IOHIDValueRef, options uint32) (kernel.IOReturn, error) {
	if _iOHIDDeviceGetValueWithOptions == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceGetValueWithOptions", "10.13", _iOHIDDeviceGetValueWithOptionsErr)
	}
	return _iOHIDDeviceGetValueWithOptions(device, element, pValue, options), nil
}

// IOHIDDeviceGetValueWithOptions.
//
// It panics if IOHIDDeviceGetValueWithOptions is unavailable at run time;
// use [TryIOHIDDeviceGetValueWithOptions] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/iokit/2937933-iohiddevicegetvaluewithoptions
func IOHIDDeviceGetValueWithOptions(device IOHIDDeviceRef, element IOHIDElementRef, pValue *IOHIDValueRef, options uint32) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceGetValueWithOptions(device, element, pValue, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceOpen func(device IOHIDDeviceRef, options uint32) kernel.IOReturn
var _iOHIDDeviceOpenErr error

// TryIOHIDDeviceOpen is like [IOHIDDeviceOpen] but returns an error
// instead of panicking if IOHIDDeviceOpen is unavailable at run time.
func TryIOHIDDeviceOpen(device IOHIDDeviceRef, options uint32) (kernel.IOReturn, error) {
	if _iOHIDDeviceOpen == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceOpen", "10.5", _iOHIDDeviceOpenErr)
	}
	return _iOHIDDeviceOpen(device, options), nil
}

// IOHIDDeviceOpen opens a HID device for communication.
//
// It panics if IOHIDDeviceOpen is unavailable at run time;
// use [TryIOHIDDeviceOpen] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588670-iohiddeviceopen
func IOHIDDeviceOpen(device IOHIDDeviceRef, options uint32) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceOpen(device, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceRegisterInputReportCallback func(device IOHIDDeviceRef, report *byte, reportLength corefoundation.CFIndex, callback unsafe.Pointer, context unsafe.Pointer)
var _iOHIDDeviceRegisterInputReportCallbackErr error

// TryIOHIDDeviceRegisterInputReportCallback is like [IOHIDDeviceRegisterInputReportCallback] but returns an error
// instead of panicking if IOHIDDeviceRegisterInputReportCallback is unavailable at run time.
func TryIOHIDDeviceRegisterInputReportCallback(device IOHIDDeviceRef, report []byte, reportLength corefoundation.CFIndex, callback unsafe.Pointer, context unsafe.Pointer) error {
	if _iOHIDDeviceRegisterInputReportCallback == nil {
		return symbolCallError("IOHIDDeviceRegisterInputReportCallback", "10.5", _iOHIDDeviceRegisterInputReportCallbackErr)
	}
	_iOHIDDeviceRegisterInputReportCallback(device, unsafe.SliceData(report), reportLength, callback, context)
	return nil
}

// IOHIDDeviceRegisterInputReportCallback registers a callback to be used when an input report is issued by the device.
//
// It panics if IOHIDDeviceRegisterInputReportCallback is unavailable at run time;
// use [TryIOHIDDeviceRegisterInputReportCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588666-iohiddeviceregisterinputreportca
func IOHIDDeviceRegisterInputReportCallback(device IOHIDDeviceRef, report []byte, reportLength corefoundation.CFIndex, callback unsafe.Pointer, context unsafe.Pointer) {
	if callErr := TryIOHIDDeviceRegisterInputReportCallback(device, report, reportLength, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDDeviceRegisterInputReportWithTimeStampCallback func(device IOHIDDeviceRef, report *byte, reportLength corefoundation.CFIndex, callback unsafe.Pointer, context unsafe.Pointer)
var _iOHIDDeviceRegisterInputReportWithTimeStampCallbackErr error

// TryIOHIDDeviceRegisterInputReportWithTimeStampCallback is like [IOHIDDeviceRegisterInputReportWithTimeStampCallback] but returns an error
// instead of panicking if IOHIDDeviceRegisterInputReportWithTimeStampCallback is unavailable at run time.
func TryIOHIDDeviceRegisterInputReportWithTimeStampCallback(device IOHIDDeviceRef, report []byte, reportLength corefoundation.CFIndex, callback unsafe.Pointer, context unsafe.Pointer) error {
	if _iOHIDDeviceRegisterInputReportWithTimeStampCallback == nil {
		return symbolCallError("IOHIDDeviceRegisterInputReportWithTimeStampCallback", "10.10", _iOHIDDeviceRegisterInputReportWithTimeStampCallbackErr)
	}
	_iOHIDDeviceRegisterInputReportWithTimeStampCallback(device, unsafe.SliceData(report), reportLength, callback, context)
	return nil
}

// IOHIDDeviceRegisterInputReportWithTimeStampCallback.
//
// It panics if IOHIDDeviceRegisterInputReportWithTimeStampCallback is unavailable at run time;
// use [TryIOHIDDeviceRegisterInputReportWithTimeStampCallback] to get an error instead.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/iokit/1588649-iohiddeviceregisterinputreportwi
func IOHIDDeviceRegisterInputReportWithTimeStampCallback(device IOHIDDeviceRef, report []byte, reportLength corefoundation.CFIndex, callback unsafe.Pointer, context unsafe.Pointer) {
	if callErr := TryIOHIDDeviceRegisterInputReportWithTimeStampCallback(device, report, reportLength, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDDeviceRegisterInputValueCallback func(device IOHIDDeviceRef, callback unsafe.Pointer, context unsafe.Pointer)
var _iOHIDDeviceRegisterInputValueCallbackErr error

// TryIOHIDDeviceRegisterInputValueCallback is like [IOHIDDeviceRegisterInputValueCallback] but returns an error
// instead of panicking if IOHIDDeviceRegisterInputValueCallback is unavailable at run time.
func TryIOHIDDeviceRegisterInputValueCallback(device IOHIDDeviceRef, callback unsafe.Pointer, context unsafe.Pointer) error {
	if _iOHIDDeviceRegisterInputValueCallback == nil {
		return symbolCallError("IOHIDDeviceRegisterInputValueCallback", "10.5", _iOHIDDeviceRegisterInputValueCallbackErr)
	}
	_iOHIDDeviceRegisterInputValueCallback(device, callback, context)
	return nil
}

// IOHIDDeviceRegisterInputValueCallback registers a callback to be used when an input value is issued by the device.
//
// It panics if IOHIDDeviceRegisterInputValueCallback is unavailable at run time;
// use [TryIOHIDDeviceRegisterInputValueCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588672-iohiddeviceregisterinputvaluecal
func IOHIDDeviceRegisterInputValueCallback(device IOHIDDeviceRef, callback unsafe.Pointer, context unsafe.Pointer) {
	if callErr := TryIOHIDDeviceRegisterInputValueCallback(device, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDDeviceRegisterRemovalCallback func(device IOHIDDeviceRef, callback unsafe.Pointer, context unsafe.Pointer)
var _iOHIDDeviceRegisterRemovalCallbackErr error

// TryIOHIDDeviceRegisterRemovalCallback is like [IOHIDDeviceRegisterRemovalCallback] but returns an error
// instead of panicking if IOHIDDeviceRegisterRemovalCallback is unavailable at run time.
func TryIOHIDDeviceRegisterRemovalCallback(device IOHIDDeviceRef, callback unsafe.Pointer, context unsafe.Pointer) error {
	if _iOHIDDeviceRegisterRemovalCallback == nil {
		return symbolCallError("IOHIDDeviceRegisterRemovalCallback", "10.5", _iOHIDDeviceRegisterRemovalCallbackErr)
	}
	_iOHIDDeviceRegisterRemovalCallback(device, callback, context)
	return nil
}

// IOHIDDeviceRegisterRemovalCallback registers a callback to be used when a IOHIDDevice is removed.
//
// It panics if IOHIDDeviceRegisterRemovalCallback is unavailable at run time;
// use [TryIOHIDDeviceRegisterRemovalCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588673-iohiddeviceregisterremovalcallba
func IOHIDDeviceRegisterRemovalCallback(device IOHIDDeviceRef, callback unsafe.Pointer, context unsafe.Pointer) {
	if callErr := TryIOHIDDeviceRegisterRemovalCallback(device, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDDeviceScheduleWithRunLoop func(device IOHIDDeviceRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef)
var _iOHIDDeviceScheduleWithRunLoopErr error

// TryIOHIDDeviceScheduleWithRunLoop is like [IOHIDDeviceScheduleWithRunLoop] but returns an error
// instead of panicking if IOHIDDeviceScheduleWithRunLoop is unavailable at run time.
func TryIOHIDDeviceScheduleWithRunLoop(device IOHIDDeviceRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _iOHIDDeviceScheduleWithRunLoop == nil {
		return symbolCallError("IOHIDDeviceScheduleWithRunLoop", "10.5", _iOHIDDeviceScheduleWithRunLoopErr)
	}
	_iOHIDDeviceScheduleWithRunLoop(device, runLoop, runLoopMode)
	return nil
}

// IOHIDDeviceScheduleWithRunLoop schedules HID device with run loop.
//
// It panics if IOHIDDeviceScheduleWithRunLoop is unavailable at run time;
// use [TryIOHIDDeviceScheduleWithRunLoop] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588660-iohiddeviceschedulewithrunloop
func IOHIDDeviceScheduleWithRunLoop(device IOHIDDeviceRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryIOHIDDeviceScheduleWithRunLoop(device, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDDeviceSetCancelHandler func(device IOHIDDeviceRef, handler unsafe.Pointer)
var _iOHIDDeviceSetCancelHandlerErr error

// TryIOHIDDeviceSetCancelHandler is like [IOHIDDeviceSetCancelHandler] but returns an error
// instead of panicking if IOHIDDeviceSetCancelHandler is unavailable at run time.
func TryIOHIDDeviceSetCancelHandler(device IOHIDDeviceRef, handler unsafe.Pointer) error {
	if _iOHIDDeviceSetCancelHandler == nil {
		return symbolCallError("IOHIDDeviceSetCancelHandler", "10.15", _iOHIDDeviceSetCancelHandlerErr)
	}
	_iOHIDDeviceSetCancelHandler(device, handler)
	return nil
}

// IOHIDDeviceSetCancelHandler.
//
// It panics if IOHIDDeviceSetCancelHandler is unavailable at run time;
// use [TryIOHIDDeviceSetCancelHandler] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042783-iohiddevicesetcancelhandler
func IOHIDDeviceSetCancelHandler(device IOHIDDeviceRef, handler unsafe.Pointer) {
	if callErr := TryIOHIDDeviceSetCancelHandler(device, handler); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDDeviceSetDispatchQueue func(device IOHIDDeviceRef, queue uintptr)
var _iOHIDDeviceSetDispatchQueueErr error

// TryIOHIDDeviceSetDispatchQueue is like [IOHIDDeviceSetDispatchQueue] but returns an error
// instead of panicking if IOHIDDeviceSetDispatchQueue is unavailable at run time.
func TryIOHIDDeviceSetDispatchQueue(device IOHIDDeviceRef, queue dispatch.Queue) error {
	if _iOHIDDeviceSetDispatchQueue == nil {
		return symbolCallError("IOHIDDeviceSetDispatchQueue", "10.15", _iOHIDDeviceSetDispatchQueueErr)
	}
	_iOHIDDeviceSetDispatchQueue(device, uintptr(queue.Handle()))
	return nil
}

// IOHIDDeviceSetDispatchQueue.
//
// It panics if IOHIDDeviceSetDispatchQueue is unavailable at run time;
// use [TryIOHIDDeviceSetDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042784-iohiddevicesetdispatchqueue
func IOHIDDeviceSetDispatchQueue(device IOHIDDeviceRef, queue dispatch.Queue) {
	if callErr := TryIOHIDDeviceSetDispatchQueue(device, queue); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDDeviceSetInputValueMatching func(device IOHIDDeviceRef, matching corefoundation.CFDictionaryRef)
var _iOHIDDeviceSetInputValueMatchingErr error

// TryIOHIDDeviceSetInputValueMatching is like [IOHIDDeviceSetInputValueMatching] but returns an error
// instead of panicking if IOHIDDeviceSetInputValueMatching is unavailable at run time.
func TryIOHIDDeviceSetInputValueMatching(device IOHIDDeviceRef, matching corefoundation.CFDictionaryRef) error {
	if _iOHIDDeviceSetInputValueMatching == nil {
		return symbolCallError("IOHIDDeviceSetInputValueMatching", "10.5", _iOHIDDeviceSetInputValueMatchingErr)
	}
	_iOHIDDeviceSetInputValueMatching(device, matching)
	return nil
}

// IOHIDDeviceSetInputValueMatching sets matching criteria for input values received via IOHIDDeviceRegisterInputValueCallback.
//
// It panics if IOHIDDeviceSetInputValueMatching is unavailable at run time;
// use [TryIOHIDDeviceSetInputValueMatching] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588654-iohiddevicesetinputvaluematching
func IOHIDDeviceSetInputValueMatching(device IOHIDDeviceRef, matching corefoundation.CFDictionaryRef) {
	if callErr := TryIOHIDDeviceSetInputValueMatching(device, matching); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDDeviceSetInputValueMatchingMultiple func(device IOHIDDeviceRef, multiple corefoundation.CFArrayRef)
var _iOHIDDeviceSetInputValueMatchingMultipleErr error

// TryIOHIDDeviceSetInputValueMatchingMultiple is like [IOHIDDeviceSetInputValueMatchingMultiple] but returns an error
// instead of panicking if IOHIDDeviceSetInputValueMatchingMultiple is unavailable at run time.
func TryIOHIDDeviceSetInputValueMatchingMultiple(device IOHIDDeviceRef, multiple corefoundation.CFArrayRef) error {
	if _iOHIDDeviceSetInputValueMatchingMultiple == nil {
		return symbolCallError("IOHIDDeviceSetInputValueMatchingMultiple", "10.5", _iOHIDDeviceSetInputValueMatchingMultipleErr)
	}
	_iOHIDDeviceSetInputValueMatchingMultiple(device, multiple)
	return nil
}

// IOHIDDeviceSetInputValueMatchingMultiple sets multiple matching criteria for input values received via IOHIDDeviceRegisterInputValueCallback.
//
// It panics if IOHIDDeviceSetInputValueMatchingMultiple is unavailable at run time;
// use [TryIOHIDDeviceSetInputValueMatchingMultiple] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588645-iohiddevicesetinputvaluematching
func IOHIDDeviceSetInputValueMatchingMultiple(device IOHIDDeviceRef, multiple corefoundation.CFArrayRef) {
	if callErr := TryIOHIDDeviceSetInputValueMatchingMultiple(device, multiple); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDDeviceSetProperty func(device IOHIDDeviceRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) bool
var _iOHIDDeviceSetPropertyErr error

// TryIOHIDDeviceSetProperty is like [IOHIDDeviceSetProperty] but returns an error
// instead of panicking if IOHIDDeviceSetProperty is unavailable at run time.
func TryIOHIDDeviceSetProperty(device IOHIDDeviceRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) (bool, error) {
	if _iOHIDDeviceSetProperty == nil {
		return false, symbolCallError("IOHIDDeviceSetProperty", "10.5", _iOHIDDeviceSetPropertyErr)
	}
	return _iOHIDDeviceSetProperty(device, key, property), nil
}

// IOHIDDeviceSetProperty sets a property for an IOHIDDevice.
//
// It panics if IOHIDDeviceSetProperty is unavailable at run time;
// use [TryIOHIDDeviceSetProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588653-iohiddevicesetproperty
func IOHIDDeviceSetProperty(device IOHIDDeviceRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) bool {
	result, callErr := TryIOHIDDeviceSetProperty(device, key, property)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceSetReport func(device IOHIDDeviceRef, reportType IOHIDReportType, reportID corefoundation.CFIndex, report *byte, reportLength corefoundation.CFIndex) kernel.IOReturn
var _iOHIDDeviceSetReportErr error

// TryIOHIDDeviceSetReport is like [IOHIDDeviceSetReport] but returns an error
// instead of panicking if IOHIDDeviceSetReport is unavailable at run time.
func TryIOHIDDeviceSetReport(device IOHIDDeviceRef, reportType IOHIDReportType, reportID corefoundation.CFIndex, report []byte, reportLength corefoundation.CFIndex) (kernel.IOReturn, error) {
	if _iOHIDDeviceSetReport == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceSetReport", "10.5", _iOHIDDeviceSetReportErr)
	}
	return _iOHIDDeviceSetReport(device, reportType, reportID, unsafe.SliceData(report), reportLength), nil
}

// IOHIDDeviceSetReport sends a report to the device.
//
// It panics if IOHIDDeviceSetReport is unavailable at run time;
// use [TryIOHIDDeviceSetReport] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588656-iohiddevicesetreport
func IOHIDDeviceSetReport(device IOHIDDeviceRef, reportType IOHIDReportType, reportID corefoundation.CFIndex, report []byte, reportLength corefoundation.CFIndex) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceSetReport(device, reportType, reportID, report, reportLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceSetReportWithCallback func(device IOHIDDeviceRef, reportType IOHIDReportType, reportID corefoundation.CFIndex, report *byte, reportLength corefoundation.CFIndex, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn
var _iOHIDDeviceSetReportWithCallbackErr error

// TryIOHIDDeviceSetReportWithCallback is like [IOHIDDeviceSetReportWithCallback] but returns an error
// instead of panicking if IOHIDDeviceSetReportWithCallback is unavailable at run time.
func TryIOHIDDeviceSetReportWithCallback(device IOHIDDeviceRef, reportType IOHIDReportType, reportID corefoundation.CFIndex, report []byte, reportLength corefoundation.CFIndex, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) (kernel.IOReturn, error) {
	if _iOHIDDeviceSetReportWithCallback == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceSetReportWithCallback", "10.5", _iOHIDDeviceSetReportWithCallbackErr)
	}
	return _iOHIDDeviceSetReportWithCallback(device, reportType, reportID, unsafe.SliceData(report), reportLength, timeout, callback, context), nil
}

// IOHIDDeviceSetReportWithCallback sends a report to the device.
//
// It panics if IOHIDDeviceSetReportWithCallback is unavailable at run time;
// use [TryIOHIDDeviceSetReportWithCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588661-iohiddevicesetreportwithcallback
func IOHIDDeviceSetReportWithCallback(device IOHIDDeviceRef, reportType IOHIDReportType, reportID corefoundation.CFIndex, report []byte, reportLength corefoundation.CFIndex, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceSetReportWithCallback(device, reportType, reportID, report, reportLength, timeout, callback, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceSetValue func(device IOHIDDeviceRef, element IOHIDElementRef, value IOHIDValueRef) kernel.IOReturn
var _iOHIDDeviceSetValueErr error

// TryIOHIDDeviceSetValue is like [IOHIDDeviceSetValue] but returns an error
// instead of panicking if IOHIDDeviceSetValue is unavailable at run time.
func TryIOHIDDeviceSetValue(device IOHIDDeviceRef, element IOHIDElementRef, value IOHIDValueRef) (kernel.IOReturn, error) {
	if _iOHIDDeviceSetValue == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceSetValue", "10.5", _iOHIDDeviceSetValueErr)
	}
	return _iOHIDDeviceSetValue(device, element, value), nil
}

// IOHIDDeviceSetValue sets a value for an element.
//
// It panics if IOHIDDeviceSetValue is unavailable at run time;
// use [TryIOHIDDeviceSetValue] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588651-iohiddevicesetvalue
func IOHIDDeviceSetValue(device IOHIDDeviceRef, element IOHIDElementRef, value IOHIDValueRef) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceSetValue(device, element, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceSetValueMultiple func(device IOHIDDeviceRef, multiple corefoundation.CFDictionaryRef) kernel.IOReturn
var _iOHIDDeviceSetValueMultipleErr error

// TryIOHIDDeviceSetValueMultiple is like [IOHIDDeviceSetValueMultiple] but returns an error
// instead of panicking if IOHIDDeviceSetValueMultiple is unavailable at run time.
func TryIOHIDDeviceSetValueMultiple(device IOHIDDeviceRef, multiple corefoundation.CFDictionaryRef) (kernel.IOReturn, error) {
	if _iOHIDDeviceSetValueMultiple == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceSetValueMultiple", "10.5", _iOHIDDeviceSetValueMultipleErr)
	}
	return _iOHIDDeviceSetValueMultiple(device, multiple), nil
}

// IOHIDDeviceSetValueMultiple sets multiple values for multiple elements.
//
// It panics if IOHIDDeviceSetValueMultiple is unavailable at run time;
// use [TryIOHIDDeviceSetValueMultiple] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588669-iohiddevicesetvaluemultiple
func IOHIDDeviceSetValueMultiple(device IOHIDDeviceRef, multiple corefoundation.CFDictionaryRef) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceSetValueMultiple(device, multiple)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceSetValueMultipleWithCallback func(device IOHIDDeviceRef, multiple corefoundation.CFDictionaryRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn
var _iOHIDDeviceSetValueMultipleWithCallbackErr error

// TryIOHIDDeviceSetValueMultipleWithCallback is like [IOHIDDeviceSetValueMultipleWithCallback] but returns an error
// instead of panicking if IOHIDDeviceSetValueMultipleWithCallback is unavailable at run time.
func TryIOHIDDeviceSetValueMultipleWithCallback(device IOHIDDeviceRef, multiple corefoundation.CFDictionaryRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) (kernel.IOReturn, error) {
	if _iOHIDDeviceSetValueMultipleWithCallback == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceSetValueMultipleWithCallback", "10.5", _iOHIDDeviceSetValueMultipleWithCallbackErr)
	}
	return _iOHIDDeviceSetValueMultipleWithCallback(device, multiple, timeout, callback, context), nil
}

// IOHIDDeviceSetValueMultipleWithCallback sets multiple values for multiple elements and returns status via a completion callback.
//
// It panics if IOHIDDeviceSetValueMultipleWithCallback is unavailable at run time;
// use [TryIOHIDDeviceSetValueMultipleWithCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588658-iohiddevicesetvaluemultiplewithc
func IOHIDDeviceSetValueMultipleWithCallback(device IOHIDDeviceRef, multiple corefoundation.CFDictionaryRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceSetValueMultipleWithCallback(device, multiple, timeout, callback, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceSetValueWithCallback func(device IOHIDDeviceRef, element IOHIDElementRef, value IOHIDValueRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn
var _iOHIDDeviceSetValueWithCallbackErr error

// TryIOHIDDeviceSetValueWithCallback is like [IOHIDDeviceSetValueWithCallback] but returns an error
// instead of panicking if IOHIDDeviceSetValueWithCallback is unavailable at run time.
func TryIOHIDDeviceSetValueWithCallback(device IOHIDDeviceRef, element IOHIDElementRef, value IOHIDValueRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) (kernel.IOReturn, error) {
	if _iOHIDDeviceSetValueWithCallback == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDDeviceSetValueWithCallback", "10.5", _iOHIDDeviceSetValueWithCallbackErr)
	}
	return _iOHIDDeviceSetValueWithCallback(device, element, value, timeout, callback, context), nil
}

// IOHIDDeviceSetValueWithCallback sets a value for an element and returns status via a completion callback.
//
// It panics if IOHIDDeviceSetValueWithCallback is unavailable at run time;
// use [TryIOHIDDeviceSetValueWithCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588667-iohiddevicesetvaluewithcallback
func IOHIDDeviceSetValueWithCallback(device IOHIDDeviceRef, element IOHIDElementRef, value IOHIDValueRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn {
	result, callErr := TryIOHIDDeviceSetValueWithCallback(device, element, value, timeout, callback, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDDeviceUnscheduleFromRunLoop func(device IOHIDDeviceRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef)
var _iOHIDDeviceUnscheduleFromRunLoopErr error

// TryIOHIDDeviceUnscheduleFromRunLoop is like [IOHIDDeviceUnscheduleFromRunLoop] but returns an error
// instead of panicking if IOHIDDeviceUnscheduleFromRunLoop is unavailable at run time.
func TryIOHIDDeviceUnscheduleFromRunLoop(device IOHIDDeviceRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _iOHIDDeviceUnscheduleFromRunLoop == nil {
		return symbolCallError("IOHIDDeviceUnscheduleFromRunLoop", "10.5", _iOHIDDeviceUnscheduleFromRunLoopErr)
	}
	_iOHIDDeviceUnscheduleFromRunLoop(device, runLoop, runLoopMode)
	return nil
}

// IOHIDDeviceUnscheduleFromRunLoop unschedules HID device with run loop.
//
// It panics if IOHIDDeviceUnscheduleFromRunLoop is unavailable at run time;
// use [TryIOHIDDeviceUnscheduleFromRunLoop] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1588650-iohiddeviceunschedulefromrunloop
func IOHIDDeviceUnscheduleFromRunLoop(device IOHIDDeviceRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryIOHIDDeviceUnscheduleFromRunLoop(device, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDElementAttach func(element IOHIDElementRef, toAttach IOHIDElementRef)
var _iOHIDElementAttachErr error

// TryIOHIDElementAttach is like [IOHIDElementAttach] but returns an error
// instead of panicking if IOHIDElementAttach is unavailable at run time.
func TryIOHIDElementAttach(element IOHIDElementRef, toAttach IOHIDElementRef) error {
	if _iOHIDElementAttach == nil {
		return symbolCallError("IOHIDElementAttach", "10.5", _iOHIDElementAttachErr)
	}
	_iOHIDElementAttach(element, toAttach)
	return nil
}

// IOHIDElementAttach establish a relationship between one or more elements.
//
// It panics if IOHIDElementAttach is unavailable at run time;
// use [TryIOHIDElementAttach] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564146-iohidelementattach
func IOHIDElementAttach(element IOHIDElementRef, toAttach IOHIDElementRef) {
	if callErr := TryIOHIDElementAttach(element, toAttach); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDElementCopyAttached func(element IOHIDElementRef) corefoundation.CFArrayRef
var _iOHIDElementCopyAttachedErr error

// TryIOHIDElementCopyAttached is like [IOHIDElementCopyAttached] but returns an error
// instead of panicking if IOHIDElementCopyAttached is unavailable at run time.
func TryIOHIDElementCopyAttached(element IOHIDElementRef) (corefoundation.CFArrayRef, error) {
	if _iOHIDElementCopyAttached == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("IOHIDElementCopyAttached", "10.5", _iOHIDElementCopyAttachedErr)
	}
	return _iOHIDElementCopyAttached(element), nil
}

// IOHIDElementCopyAttached obtain attached elements.
//
// It panics if IOHIDElementCopyAttached is unavailable at run time;
// use [TryIOHIDElementCopyAttached] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564123-iohidelementcopyattached
func IOHIDElementCopyAttached(element IOHIDElementRef) corefoundation.CFArrayRef {
	result, callErr := TryIOHIDElementCopyAttached(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementCreateWithDictionary func(allocator corefoundation.CFAllocatorRef, dictionary corefoundation.CFDictionaryRef) IOHIDElementRef
var _iOHIDElementCreateWithDictionaryErr error

// TryIOHIDElementCreateWithDictionary is like [IOHIDElementCreateWithDictionary] but returns an error
// instead of panicking if IOHIDElementCreateWithDictionary is unavailable at run time.
func TryIOHIDElementCreateWithDictionary(allocator corefoundation.CFAllocatorRef, dictionary corefoundation.CFDictionaryRef) (IOHIDElementRef, error) {
	if _iOHIDElementCreateWithDictionary == nil {
		return *new(IOHIDElementRef), symbolCallError("IOHIDElementCreateWithDictionary", "10.5", _iOHIDElementCreateWithDictionaryErr)
	}
	return _iOHIDElementCreateWithDictionary(allocator, dictionary), nil
}

// IOHIDElementCreateWithDictionary creates an element from a dictionary.
//
// It panics if IOHIDElementCreateWithDictionary is unavailable at run time;
// use [TryIOHIDElementCreateWithDictionary] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564115-iohidelementcreatewithdictionary
func IOHIDElementCreateWithDictionary(allocator corefoundation.CFAllocatorRef, dictionary corefoundation.CFDictionaryRef) IOHIDElementRef {
	result, callErr := TryIOHIDElementCreateWithDictionary(allocator, dictionary)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementDetach func(element IOHIDElementRef, toDetach IOHIDElementRef)
var _iOHIDElementDetachErr error

// TryIOHIDElementDetach is like [IOHIDElementDetach] but returns an error
// instead of panicking if IOHIDElementDetach is unavailable at run time.
func TryIOHIDElementDetach(element IOHIDElementRef, toDetach IOHIDElementRef) error {
	if _iOHIDElementDetach == nil {
		return symbolCallError("IOHIDElementDetach", "10.5", _iOHIDElementDetachErr)
	}
	_iOHIDElementDetach(element, toDetach)
	return nil
}

// IOHIDElementDetach remove a relationship between one or more elements.
//
// It panics if IOHIDElementDetach is unavailable at run time;
// use [TryIOHIDElementDetach] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564116-iohidelementdetach
func IOHIDElementDetach(element IOHIDElementRef, toDetach IOHIDElementRef) {
	if callErr := TryIOHIDElementDetach(element, toDetach); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDElementGetChildren func(element IOHIDElementRef) corefoundation.CFArrayRef
var _iOHIDElementGetChildrenErr error

// TryIOHIDElementGetChildren is like [IOHIDElementGetChildren] but returns an error
// instead of panicking if IOHIDElementGetChildren is unavailable at run time.
func TryIOHIDElementGetChildren(element IOHIDElementRef) (corefoundation.CFArrayRef, error) {
	if _iOHIDElementGetChildren == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("IOHIDElementGetChildren", "10.5", _iOHIDElementGetChildrenErr)
	}
	return _iOHIDElementGetChildren(element), nil
}

// IOHIDElementGetChildren returns the children for the element.
//
// It panics if IOHIDElementGetChildren is unavailable at run time;
// use [TryIOHIDElementGetChildren] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564119-iohidelementgetchildren
func IOHIDElementGetChildren(element IOHIDElementRef) corefoundation.CFArrayRef {
	result, callErr := TryIOHIDElementGetChildren(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetCollectionType func(element IOHIDElementRef) IOHIDElementCollectionType
var _iOHIDElementGetCollectionTypeErr error

// TryIOHIDElementGetCollectionType is like [IOHIDElementGetCollectionType] but returns an error
// instead of panicking if IOHIDElementGetCollectionType is unavailable at run time.
func TryIOHIDElementGetCollectionType(element IOHIDElementRef) (IOHIDElementCollectionType, error) {
	if _iOHIDElementGetCollectionType == nil {
		return *new(IOHIDElementCollectionType), symbolCallError("IOHIDElementGetCollectionType", "10.5", _iOHIDElementGetCollectionTypeErr)
	}
	return _iOHIDElementGetCollectionType(element), nil
}

// IOHIDElementGetCollectionType retrieves the collection type for the element.
//
// It panics if IOHIDElementGetCollectionType is unavailable at run time;
// use [TryIOHIDElementGetCollectionType] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564132-iohidelementgetcollectiontype
func IOHIDElementGetCollectionType(element IOHIDElementRef) IOHIDElementCollectionType {
	result, callErr := TryIOHIDElementGetCollectionType(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetCookie func(element IOHIDElementRef) kernel.IOHIDElementCookie
var _iOHIDElementGetCookieErr error

// TryIOHIDElementGetCookie is like [IOHIDElementGetCookie] but returns an error
// instead of panicking if IOHIDElementGetCookie is unavailable at run time.
func TryIOHIDElementGetCookie(element IOHIDElementRef) (kernel.IOHIDElementCookie, error) {
	if _iOHIDElementGetCookie == nil {
		return *new(kernel.IOHIDElementCookie), symbolCallError("IOHIDElementGetCookie", "10.5", _iOHIDElementGetCookieErr)
	}
	return _iOHIDElementGetCookie(element), nil
}

// IOHIDElementGetCookie retrieves the cookie for the element.
//
// It panics if IOHIDElementGetCookie is unavailable at run time;
// use [TryIOHIDElementGetCookie] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564124-iohidelementgetcookie
func IOHIDElementGetCookie(element IOHIDElementRef) kernel.IOHIDElementCookie {
	result, callErr := TryIOHIDElementGetCookie(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetDevice func(element IOHIDElementRef) IOHIDDeviceRef
var _iOHIDElementGetDeviceErr error

// TryIOHIDElementGetDevice is like [IOHIDElementGetDevice] but returns an error
// instead of panicking if IOHIDElementGetDevice is unavailable at run time.
func TryIOHIDElementGetDevice(element IOHIDElementRef) (IOHIDDeviceRef, error) {
	if _iOHIDElementGetDevice == nil {
		return *new(IOHIDDeviceRef), symbolCallError("IOHIDElementGetDevice", "10.5", _iOHIDElementGetDeviceErr)
	}
	return _iOHIDElementGetDevice(element), nil
}

// IOHIDElementGetDevice obtain the device associated with the element.
//
// It panics if IOHIDElementGetDevice is unavailable at run time;
// use [TryIOHIDElementGetDevice] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564139-iohidelementgetdevice
func IOHIDElementGetDevice(element IOHIDElementRef) IOHIDDeviceRef {
	result, callErr := TryIOHIDElementGetDevice(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetLogicalMax func(element IOHIDElementRef) corefoundation.CFIndex
var _iOHIDElementGetLogicalMaxErr error

// TryIOHIDElementGetLogicalMax is like [IOHIDElementGetLogicalMax] but returns an error
// instead of panicking if IOHIDElementGetLogicalMax is unavailable at run time.
func TryIOHIDElementGetLogicalMax(element IOHIDElementRef) (corefoundation.CFIndex, error) {
	if _iOHIDElementGetLogicalMax == nil {
		return *new(corefoundation.CFIndex), symbolCallError("IOHIDElementGetLogicalMax", "10.5", _iOHIDElementGetLogicalMaxErr)
	}
	return _iOHIDElementGetLogicalMax(element), nil
}

// IOHIDElementGetLogicalMax returns the maximum value possible for the element.
//
// It panics if IOHIDElementGetLogicalMax is unavailable at run time;
// use [TryIOHIDElementGetLogicalMax] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564143-iohidelementgetlogicalmax
func IOHIDElementGetLogicalMax(element IOHIDElementRef) corefoundation.CFIndex {
	result, callErr := TryIOHIDElementGetLogicalMax(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetLogicalMin func(element IOHIDElementRef) corefoundation.CFIndex
var _iOHIDElementGetLogicalMinErr error

// TryIOHIDElementGetLogicalMin is like [IOHIDElementGetLogicalMin] but returns an error
// instead of panicking if IOHIDElementGetLogicalMin is unavailable at run time.
func TryIOHIDElementGetLogicalMin(element IOHIDElementRef) (corefoundation.CFIndex, error) {
	if _iOHIDElementGetLogicalMin == nil {
		return *new(corefoundation.CFIndex), symbolCallError("IOHIDElementGetLogicalMin", "10.5", _iOHIDElementGetLogicalMinErr)
	}
	return _iOHIDElementGetLogicalMin(element), nil
}

// IOHIDElementGetLogicalMin returns the minimum value possible for the element.
//
// It panics if IOHIDElementGetLogicalMin is unavailable at run time;
// use [TryIOHIDElementGetLogicalMin] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564137-iohidelementgetlogicalmin
func IOHIDElementGetLogicalMin(element IOHIDElementRef) corefoundation.CFIndex {
	result, callErr := TryIOHIDElementGetLogicalMin(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetName func(element IOHIDElementRef) corefoundation.CFStringRef
var _iOHIDElementGetNameErr error

// TryIOHIDElementGetName is like [IOHIDElementGetName] but returns an error
// instead of panicking if IOHIDElementGetName is unavailable at run time.
func TryIOHIDElementGetName(element IOHIDElementRef) (corefoundation.CFStringRef, error) {
	if _iOHIDElementGetName == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("IOHIDElementGetName", "10.5", _iOHIDElementGetNameErr)
	}
	return _iOHIDElementGetName(element), nil
}

// IOHIDElementGetName returns the name for the element.
//
// It panics if IOHIDElementGetName is unavailable at run time;
// use [TryIOHIDElementGetName] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564117-iohidelementgetname
func IOHIDElementGetName(element IOHIDElementRef) corefoundation.CFStringRef {
	result, callErr := TryIOHIDElementGetName(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetParent func(element IOHIDElementRef) IOHIDElementRef
var _iOHIDElementGetParentErr error

// TryIOHIDElementGetParent is like [IOHIDElementGetParent] but returns an error
// instead of panicking if IOHIDElementGetParent is unavailable at run time.
func TryIOHIDElementGetParent(element IOHIDElementRef) (IOHIDElementRef, error) {
	if _iOHIDElementGetParent == nil {
		return *new(IOHIDElementRef), symbolCallError("IOHIDElementGetParent", "10.5", _iOHIDElementGetParentErr)
	}
	return _iOHIDElementGetParent(element), nil
}

// IOHIDElementGetParent returns the parent for the element.
//
// It panics if IOHIDElementGetParent is unavailable at run time;
// use [TryIOHIDElementGetParent] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564144-iohidelementgetparent
func IOHIDElementGetParent(element IOHIDElementRef) IOHIDElementRef {
	result, callErr := TryIOHIDElementGetParent(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetPhysicalMax func(element IOHIDElementRef) corefoundation.CFIndex
var _iOHIDElementGetPhysicalMaxErr error

// TryIOHIDElementGetPhysicalMax is like [IOHIDElementGetPhysicalMax] but returns an error
// instead of panicking if IOHIDElementGetPhysicalMax is unavailable at run time.
func TryIOHIDElementGetPhysicalMax(element IOHIDElementRef) (corefoundation.CFIndex, error) {
	if _iOHIDElementGetPhysicalMax == nil {
		return *new(corefoundation.CFIndex), symbolCallError("IOHIDElementGetPhysicalMax", "10.5", _iOHIDElementGetPhysicalMaxErr)
	}
	return _iOHIDElementGetPhysicalMax(element), nil
}

// IOHIDElementGetPhysicalMax returns the scaled maximum value possible for the element.
//
// It panics if IOHIDElementGetPhysicalMax is unavailable at run time;
// use [TryIOHIDElementGetPhysicalMax] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564134-iohidelementgetphysicalmax
func IOHIDElementGetPhysicalMax(element IOHIDElementRef) corefoundation.CFIndex {
	result, callErr := TryIOHIDElementGetPhysicalMax(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetPhysicalMin func(element IOHIDElementRef) corefoundation.CFIndex
var _iOHIDElementGetPhysicalMinErr error

// TryIOHIDElementGetPhysicalMin is like [IOHIDElementGetPhysicalMin] but returns an error
// instead of panicking if IOHIDElementGetPhysicalMin is unavailable at run time.
func TryIOHIDElementGetPhysicalMin(element IOHIDElementRef) (corefoundation.CFIndex, error) {
	if _iOHIDElementGetPhysicalMin == nil {
		return *new(corefoundation.CFIndex), symbolCallError("IOHIDElementGetPhysicalMin", "10.5", _iOHIDElementGetPhysicalMinErr)
	}
	return _iOHIDElementGetPhysicalMin(element), nil
}

// IOHIDElementGetPhysicalMin returns the scaled minimum value possible for the element.
//
// It panics if IOHIDElementGetPhysicalMin is unavailable at run time;
// use [TryIOHIDElementGetPhysicalMin] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564140-iohidelementgetphysicalmin
func IOHIDElementGetPhysicalMin(element IOHIDElementRef) corefoundation.CFIndex {
	result, callErr := TryIOHIDElementGetPhysicalMin(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetProperty func(element IOHIDElementRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef
var _iOHIDElementGetPropertyErr error

// TryIOHIDElementGetProperty is like [IOHIDElementGetProperty] but returns an error
// instead of panicking if IOHIDElementGetProperty is unavailable at run time.
func TryIOHIDElementGetProperty(element IOHIDElementRef, key corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _iOHIDElementGetProperty == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOHIDElementGetProperty", "10.5", _iOHIDElementGetPropertyErr)
	}
	return _iOHIDElementGetProperty(element, key), nil
}

// IOHIDElementGetProperty returns the an element property.
//
// It panics if IOHIDElementGetProperty is unavailable at run time;
// use [TryIOHIDElementGetProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564118-iohidelementgetproperty
func IOHIDElementGetProperty(element IOHIDElementRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryIOHIDElementGetProperty(element, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetReportCount func(element IOHIDElementRef) uint32
var _iOHIDElementGetReportCountErr error

// TryIOHIDElementGetReportCount is like [IOHIDElementGetReportCount] but returns an error
// instead of panicking if IOHIDElementGetReportCount is unavailable at run time.
func TryIOHIDElementGetReportCount(element IOHIDElementRef) (uint32, error) {
	if _iOHIDElementGetReportCount == nil {
		return 0, symbolCallError("IOHIDElementGetReportCount", "10.5", _iOHIDElementGetReportCountErr)
	}
	return _iOHIDElementGetReportCount(element), nil
}

// IOHIDElementGetReportCount returns the report count for the element.
//
// It panics if IOHIDElementGetReportCount is unavailable at run time;
// use [TryIOHIDElementGetReportCount] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564142-iohidelementgetreportcount
func IOHIDElementGetReportCount(element IOHIDElementRef) uint32 {
	result, callErr := TryIOHIDElementGetReportCount(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetReportID func(element IOHIDElementRef) uint32
var _iOHIDElementGetReportIDErr error

// TryIOHIDElementGetReportID is like [IOHIDElementGetReportID] but returns an error
// instead of panicking if IOHIDElementGetReportID is unavailable at run time.
func TryIOHIDElementGetReportID(element IOHIDElementRef) (uint32, error) {
	if _iOHIDElementGetReportID == nil {
		return 0, symbolCallError("IOHIDElementGetReportID", "10.5", _iOHIDElementGetReportIDErr)
	}
	return _iOHIDElementGetReportID(element), nil
}

// IOHIDElementGetReportID returns the report ID for the element.
//
// It panics if IOHIDElementGetReportID is unavailable at run time;
// use [TryIOHIDElementGetReportID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564122-iohidelementgetreportid
func IOHIDElementGetReportID(element IOHIDElementRef) uint32 {
	result, callErr := TryIOHIDElementGetReportID(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetReportSize func(element IOHIDElementRef) uint32
var _iOHIDElementGetReportSizeErr error

// TryIOHIDElementGetReportSize is like [IOHIDElementGetReportSize] but returns an error
// instead of panicking if IOHIDElementGetReportSize is unavailable at run time.
func TryIOHIDElementGetReportSize(element IOHIDElementRef) (uint32, error) {
	if _iOHIDElementGetReportSize == nil {
		return 0, symbolCallError("IOHIDElementGetReportSize", "10.5", _iOHIDElementGetReportSizeErr)
	}
	return _iOHIDElementGetReportSize(element), nil
}

// IOHIDElementGetReportSize returns the report size in bits for the element.
//
// It panics if IOHIDElementGetReportSize is unavailable at run time;
// use [TryIOHIDElementGetReportSize] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564130-iohidelementgetreportsize
func IOHIDElementGetReportSize(element IOHIDElementRef) uint32 {
	result, callErr := TryIOHIDElementGetReportSize(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetType func(element IOHIDElementRef) IOHIDElementType
var _iOHIDElementGetTypeErr error

// TryIOHIDElementGetType is like [IOHIDElementGetType] but returns an error
// instead of panicking if IOHIDElementGetType is unavailable at run time.
func TryIOHIDElementGetType(element IOHIDElementRef) (IOHIDElementType, error) {
	if _iOHIDElementGetType == nil {
		return *new(IOHIDElementType), symbolCallError("IOHIDElementGetType", "10.5", _iOHIDElementGetTypeErr)
	}
	return _iOHIDElementGetType(element), nil
}

// IOHIDElementGetType retrieves the type for the element.
//
// It panics if IOHIDElementGetType is unavailable at run time;
// use [TryIOHIDElementGetType] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564135-iohidelementgettype
func IOHIDElementGetType(element IOHIDElementRef) IOHIDElementType {
	result, callErr := TryIOHIDElementGetType(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetTypeIDSymbol uintptr
var _iOHIDElementGetTypeIDErr error

// TryIOHIDElementGetTypeID is like [IOHIDElementGetTypeID] but returns an error
// instead of panicking if IOHIDElementGetTypeID is unavailable at run time.
func TryIOHIDElementGetTypeID() (uint, error) {
	if _iOHIDElementGetTypeIDSymbol == 0 {
		return 0, symbolCallError("IOHIDElementGetTypeID", "10.5", _iOHIDElementGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_iOHIDElementGetTypeIDSymbol)
	return uint(_r1), nil
}

// IOHIDElementGetTypeID returns the type identifier of all IOHIDElement instances.
//
// It panics if IOHIDElementGetTypeID is unavailable at run time;
// use [TryIOHIDElementGetTypeID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564120-iohidelementgettypeid
func IOHIDElementGetTypeID() uint {
	result, callErr := TryIOHIDElementGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetUnit func(element IOHIDElementRef) uint32
var _iOHIDElementGetUnitErr error

// TryIOHIDElementGetUnit is like [IOHIDElementGetUnit] but returns an error
// instead of panicking if IOHIDElementGetUnit is unavailable at run time.
func TryIOHIDElementGetUnit(element IOHIDElementRef) (uint32, error) {
	if _iOHIDElementGetUnit == nil {
		return 0, symbolCallError("IOHIDElementGetUnit", "10.5", _iOHIDElementGetUnitErr)
	}
	return _iOHIDElementGetUnit(element), nil
}

// IOHIDElementGetUnit returns the unit property for the element.
//
// It panics if IOHIDElementGetUnit is unavailable at run time;
// use [TryIOHIDElementGetUnit] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564136-iohidelementgetunit
func IOHIDElementGetUnit(element IOHIDElementRef) uint32 {
	result, callErr := TryIOHIDElementGetUnit(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetUnitExponent func(element IOHIDElementRef) uint32
var _iOHIDElementGetUnitExponentErr error

// TryIOHIDElementGetUnitExponent is like [IOHIDElementGetUnitExponent] but returns an error
// instead of panicking if IOHIDElementGetUnitExponent is unavailable at run time.
func TryIOHIDElementGetUnitExponent(element IOHIDElementRef) (uint32, error) {
	if _iOHIDElementGetUnitExponent == nil {
		return 0, symbolCallError("IOHIDElementGetUnitExponent", "10.5", _iOHIDElementGetUnitExponentErr)
	}
	return _iOHIDElementGetUnitExponent(element), nil
}

// IOHIDElementGetUnitExponent returns the unit exponenet in base 10 for the element.
//
// It panics if IOHIDElementGetUnitExponent is unavailable at run time;
// use [TryIOHIDElementGetUnitExponent] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564121-iohidelementgetunitexponent
func IOHIDElementGetUnitExponent(element IOHIDElementRef) uint32 {
	result, callErr := TryIOHIDElementGetUnitExponent(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetUsage func(element IOHIDElementRef) uint32
var _iOHIDElementGetUsageErr error

// TryIOHIDElementGetUsage is like [IOHIDElementGetUsage] but returns an error
// instead of panicking if IOHIDElementGetUsage is unavailable at run time.
func TryIOHIDElementGetUsage(element IOHIDElementRef) (uint32, error) {
	if _iOHIDElementGetUsage == nil {
		return 0, symbolCallError("IOHIDElementGetUsage", "10.5", _iOHIDElementGetUsageErr)
	}
	return _iOHIDElementGetUsage(element), nil
}

// IOHIDElementGetUsage retrieves the usage for an element.
//
// It panics if IOHIDElementGetUsage is unavailable at run time;
// use [TryIOHIDElementGetUsage] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564126-iohidelementgetusage
func IOHIDElementGetUsage(element IOHIDElementRef) uint32 {
	result, callErr := TryIOHIDElementGetUsage(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementGetUsagePage func(element IOHIDElementRef) uint32
var _iOHIDElementGetUsagePageErr error

// TryIOHIDElementGetUsagePage is like [IOHIDElementGetUsagePage] but returns an error
// instead of panicking if IOHIDElementGetUsagePage is unavailable at run time.
func TryIOHIDElementGetUsagePage(element IOHIDElementRef) (uint32, error) {
	if _iOHIDElementGetUsagePage == nil {
		return 0, symbolCallError("IOHIDElementGetUsagePage", "10.5", _iOHIDElementGetUsagePageErr)
	}
	return _iOHIDElementGetUsagePage(element), nil
}

// IOHIDElementGetUsagePage retrieves the usage page for an element.
//
// It panics if IOHIDElementGetUsagePage is unavailable at run time;
// use [TryIOHIDElementGetUsagePage] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564128-iohidelementgetusagepage
func IOHIDElementGetUsagePage(element IOHIDElementRef) uint32 {
	result, callErr := TryIOHIDElementGetUsagePage(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementHasNullState func(element IOHIDElementRef) bool
var _iOHIDElementHasNullStateErr error

// TryIOHIDElementHasNullState is like [IOHIDElementHasNullState] but returns an error
// instead of panicking if IOHIDElementHasNullState is unavailable at run time.
func TryIOHIDElementHasNullState(element IOHIDElementRef) (bool, error) {
	if _iOHIDElementHasNullState == nil {
		return false, symbolCallError("IOHIDElementHasNullState", "10.5", _iOHIDElementHasNullStateErr)
	}
	return _iOHIDElementHasNullState(element), nil
}

// IOHIDElementHasNullState returns the null state property for the element.
//
// It panics if IOHIDElementHasNullState is unavailable at run time;
// use [TryIOHIDElementHasNullState] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564145-iohidelementhasnullstate
func IOHIDElementHasNullState(element IOHIDElementRef) bool {
	result, callErr := TryIOHIDElementHasNullState(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementHasPreferredState func(element IOHIDElementRef) bool
var _iOHIDElementHasPreferredStateErr error

// TryIOHIDElementHasPreferredState is like [IOHIDElementHasPreferredState] but returns an error
// instead of panicking if IOHIDElementHasPreferredState is unavailable at run time.
func TryIOHIDElementHasPreferredState(element IOHIDElementRef) (bool, error) {
	if _iOHIDElementHasPreferredState == nil {
		return false, symbolCallError("IOHIDElementHasPreferredState", "10.5", _iOHIDElementHasPreferredStateErr)
	}
	return _iOHIDElementHasPreferredState(element), nil
}

// IOHIDElementHasPreferredState returns the preferred state property for the element.
//
// It panics if IOHIDElementHasPreferredState is unavailable at run time;
// use [TryIOHIDElementHasPreferredState] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564141-iohidelementhaspreferredstate
func IOHIDElementHasPreferredState(element IOHIDElementRef) bool {
	result, callErr := TryIOHIDElementHasPreferredState(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementIsArray func(element IOHIDElementRef) bool
var _iOHIDElementIsArrayErr error

// TryIOHIDElementIsArray is like [IOHIDElementIsArray] but returns an error
// instead of panicking if IOHIDElementIsArray is unavailable at run time.
func TryIOHIDElementIsArray(element IOHIDElementRef) (bool, error) {
	if _iOHIDElementIsArray == nil {
		return false, symbolCallError("IOHIDElementIsArray", "10.5", _iOHIDElementIsArrayErr)
	}
	return _iOHIDElementIsArray(element), nil
}

// IOHIDElementIsArray returns the array property for the element.
//
// It panics if IOHIDElementIsArray is unavailable at run time;
// use [TryIOHIDElementIsArray] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564133-iohidelementisarray
func IOHIDElementIsArray(element IOHIDElementRef) bool {
	result, callErr := TryIOHIDElementIsArray(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementIsNonLinear func(element IOHIDElementRef) bool
var _iOHIDElementIsNonLinearErr error

// TryIOHIDElementIsNonLinear is like [IOHIDElementIsNonLinear] but returns an error
// instead of panicking if IOHIDElementIsNonLinear is unavailable at run time.
func TryIOHIDElementIsNonLinear(element IOHIDElementRef) (bool, error) {
	if _iOHIDElementIsNonLinear == nil {
		return false, symbolCallError("IOHIDElementIsNonLinear", "10.5", _iOHIDElementIsNonLinearErr)
	}
	return _iOHIDElementIsNonLinear(element), nil
}

// IOHIDElementIsNonLinear returns the linear property for the element.
//
// It panics if IOHIDElementIsNonLinear is unavailable at run time;
// use [TryIOHIDElementIsNonLinear] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564131-iohidelementisnonlinear
func IOHIDElementIsNonLinear(element IOHIDElementRef) bool {
	result, callErr := TryIOHIDElementIsNonLinear(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementIsRelative func(element IOHIDElementRef) bool
var _iOHIDElementIsRelativeErr error

// TryIOHIDElementIsRelative is like [IOHIDElementIsRelative] but returns an error
// instead of panicking if IOHIDElementIsRelative is unavailable at run time.
func TryIOHIDElementIsRelative(element IOHIDElementRef) (bool, error) {
	if _iOHIDElementIsRelative == nil {
		return false, symbolCallError("IOHIDElementIsRelative", "10.5", _iOHIDElementIsRelativeErr)
	}
	return _iOHIDElementIsRelative(element), nil
}

// IOHIDElementIsRelative returns the relative property for the element.
//
// It panics if IOHIDElementIsRelative is unavailable at run time;
// use [TryIOHIDElementIsRelative] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564129-iohidelementisrelative
func IOHIDElementIsRelative(element IOHIDElementRef) bool {
	result, callErr := TryIOHIDElementIsRelative(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementIsVirtual func(element IOHIDElementRef) bool
var _iOHIDElementIsVirtualErr error

// TryIOHIDElementIsVirtual is like [IOHIDElementIsVirtual] but returns an error
// instead of panicking if IOHIDElementIsVirtual is unavailable at run time.
func TryIOHIDElementIsVirtual(element IOHIDElementRef) (bool, error) {
	if _iOHIDElementIsVirtual == nil {
		return false, symbolCallError("IOHIDElementIsVirtual", "10.5", _iOHIDElementIsVirtualErr)
	}
	return _iOHIDElementIsVirtual(element), nil
}

// IOHIDElementIsVirtual returns the virtual property for the element.
//
// It panics if IOHIDElementIsVirtual is unavailable at run time;
// use [TryIOHIDElementIsVirtual] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564125-iohidelementisvirtual
func IOHIDElementIsVirtual(element IOHIDElementRef) bool {
	result, callErr := TryIOHIDElementIsVirtual(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementIsWrapping func(element IOHIDElementRef) bool
var _iOHIDElementIsWrappingErr error

// TryIOHIDElementIsWrapping is like [IOHIDElementIsWrapping] but returns an error
// instead of panicking if IOHIDElementIsWrapping is unavailable at run time.
func TryIOHIDElementIsWrapping(element IOHIDElementRef) (bool, error) {
	if _iOHIDElementIsWrapping == nil {
		return false, symbolCallError("IOHIDElementIsWrapping", "10.5", _iOHIDElementIsWrappingErr)
	}
	return _iOHIDElementIsWrapping(element), nil
}

// IOHIDElementIsWrapping returns the wrap property for the element.
//
// It panics if IOHIDElementIsWrapping is unavailable at run time;
// use [TryIOHIDElementIsWrapping] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564127-iohidelementiswrapping
func IOHIDElementIsWrapping(element IOHIDElementRef) bool {
	result, callErr := TryIOHIDElementIsWrapping(element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDElementSetProperty func(element IOHIDElementRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) bool
var _iOHIDElementSetPropertyErr error

// TryIOHIDElementSetProperty is like [IOHIDElementSetProperty] but returns an error
// instead of panicking if IOHIDElementSetProperty is unavailable at run time.
func TryIOHIDElementSetProperty(element IOHIDElementRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) (bool, error) {
	if _iOHIDElementSetProperty == nil {
		return false, symbolCallError("IOHIDElementSetProperty", "10.5", _iOHIDElementSetPropertyErr)
	}
	return _iOHIDElementSetProperty(element, key, property), nil
}

// IOHIDElementSetProperty sets an element property.
//
// It panics if IOHIDElementSetProperty is unavailable at run time;
// use [TryIOHIDElementSetProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1564138-iohidelementsetproperty
func IOHIDElementSetProperty(element IOHIDElementRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) bool {
	result, callErr := TryIOHIDElementSetProperty(element, key, property)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDEventSystemClientCopyProperty func(client IOHIDEventSystemClientRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef
var _iOHIDEventSystemClientCopyPropertyErr error

// TryIOHIDEventSystemClientCopyProperty is like [IOHIDEventSystemClientCopyProperty] but returns an error
// instead of panicking if IOHIDEventSystemClientCopyProperty is unavailable at run time.
func TryIOHIDEventSystemClientCopyProperty(client IOHIDEventSystemClientRef, key corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _iOHIDEventSystemClientCopyProperty == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOHIDEventSystemClientCopyProperty", "10.12", _iOHIDEventSystemClientCopyPropertyErr)
	}
	return _iOHIDEventSystemClientCopyProperty(client, key), nil
}

// IOHIDEventSystemClientCopyProperty.
//
// It panics if IOHIDEventSystemClientCopyProperty is unavailable at run time;
// use [TryIOHIDEventSystemClientCopyProperty] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/2269513-iohideventsystemclientcopyproper
func IOHIDEventSystemClientCopyProperty(client IOHIDEventSystemClientRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryIOHIDEventSystemClientCopyProperty(client, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDEventSystemClientCopyServices func(client IOHIDEventSystemClientRef) corefoundation.CFArrayRef
var _iOHIDEventSystemClientCopyServicesErr error

// TryIOHIDEventSystemClientCopyServices is like [IOHIDEventSystemClientCopyServices] but returns an error
// instead of panicking if IOHIDEventSystemClientCopyServices is unavailable at run time.
func TryIOHIDEventSystemClientCopyServices(client IOHIDEventSystemClientRef) (corefoundation.CFArrayRef, error) {
	if _iOHIDEventSystemClientCopyServices == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("IOHIDEventSystemClientCopyServices", "10.12", _iOHIDEventSystemClientCopyServicesErr)
	}
	return _iOHIDEventSystemClientCopyServices(client), nil
}

// IOHIDEventSystemClientCopyServices.
//
// It panics if IOHIDEventSystemClientCopyServices is unavailable at run time;
// use [TryIOHIDEventSystemClientCopyServices] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/2269511-iohideventsystemclientcopyservic
func IOHIDEventSystemClientCopyServices(client IOHIDEventSystemClientRef) corefoundation.CFArrayRef {
	result, callErr := TryIOHIDEventSystemClientCopyServices(client)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDEventSystemClientCreateSimpleClient func(allocator corefoundation.CFAllocatorRef) IOHIDEventSystemClientRef
var _iOHIDEventSystemClientCreateSimpleClientErr error

// TryIOHIDEventSystemClientCreateSimpleClient is like [IOHIDEventSystemClientCreateSimpleClient] but returns an error
// instead of panicking if IOHIDEventSystemClientCreateSimpleClient is unavailable at run time.
func TryIOHIDEventSystemClientCreateSimpleClient(allocator corefoundation.CFAllocatorRef) (IOHIDEventSystemClientRef, error) {
	if _iOHIDEventSystemClientCreateSimpleClient == nil {
		return *new(IOHIDEventSystemClientRef), symbolCallError("IOHIDEventSystemClientCreateSimpleClient", "10.12", _iOHIDEventSystemClientCreateSimpleClientErr)
	}
	return _iOHIDEventSystemClientCreateSimpleClient(allocator), nil
}

// IOHIDEventSystemClientCreateSimpleClient.
//
// It panics if IOHIDEventSystemClientCreateSimpleClient is unavailable at run time;
// use [TryIOHIDEventSystemClientCreateSimpleClient] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/2269514-iohideventsystemclientcreatesimp
func IOHIDEventSystemClientCreateSimpleClient(allocator corefoundation.CFAllocatorRef) IOHIDEventSystemClientRef {
	result, callErr := TryIOHIDEventSystemClientCreateSimpleClient(allocator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDEventSystemClientGetTypeIDSymbol uintptr
var _iOHIDEventSystemClientGetTypeIDErr error

// TryIOHIDEventSystemClientGetTypeID is like [IOHIDEventSystemClientGetTypeID] but returns an error
// instead of panicking if IOHIDEventSystemClientGetTypeID is unavailable at run time.
func TryIOHIDEventSystemClientGetTypeID() (uint, error) {
	if _iOHIDEventSystemClientGetTypeIDSymbol == 0 {
		return 0, symbolCallError("IOHIDEventSystemClientGetTypeID", "10.12", _iOHIDEventSystemClientGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_iOHIDEventSystemClientGetTypeIDSymbol)
	return uint(_r1), nil
}

// IOHIDEventSystemClientGetTypeID.
//
// It panics if IOHIDEventSystemClientGetTypeID is unavailable at run time;
// use [TryIOHIDEventSystemClientGetTypeID] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/2269512-iohideventsystemclientgettypeid
func IOHIDEventSystemClientGetTypeID() uint {
	result, callErr := TryIOHIDEventSystemClientGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDEventSystemClientSetProperty func(client IOHIDEventSystemClientRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) bool
var _iOHIDEventSystemClientSetPropertyErr error

// TryIOHIDEventSystemClientSetProperty is like [IOHIDEventSystemClientSetProperty] but returns an error
// instead of panicking if IOHIDEventSystemClientSetProperty is unavailable at run time.
func TryIOHIDEventSystemClientSetProperty(client IOHIDEventSystemClientRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) (bool, error) {
	if _iOHIDEventSystemClientSetProperty == nil {
		return false, symbolCallError("IOHIDEventSystemClientSetProperty", "10.12", _iOHIDEventSystemClientSetPropertyErr)
	}
	return _iOHIDEventSystemClientSetProperty(client, key, property), nil
}

// IOHIDEventSystemClientSetProperty.
//
// It panics if IOHIDEventSystemClientSetProperty is unavailable at run time;
// use [TryIOHIDEventSystemClientSetProperty] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/2269517-iohideventsystemclientsetpropert
func IOHIDEventSystemClientSetProperty(client IOHIDEventSystemClientRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) bool {
	result, callErr := TryIOHIDEventSystemClientSetProperty(client, key, property)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDGetAccelerationWithKey func(handle uint32, key corefoundation.CFStringRef, acceleration *float64) int32
var _iOHIDGetAccelerationWithKeyErr error

// TryIOHIDGetAccelerationWithKey is like [IOHIDGetAccelerationWithKey] but returns an error
// instead of panicking if IOHIDGetAccelerationWithKey is unavailable at run time.
func TryIOHIDGetAccelerationWithKey(handle uint32, key corefoundation.CFStringRef, acceleration []float64) (int32, error) {
	if _iOHIDGetAccelerationWithKey == nil {
		return 0, symbolCallError("IOHIDGetAccelerationWithKey", "10.0", _iOHIDGetAccelerationWithKeyErr)
	}
	return _iOHIDGetAccelerationWithKey(handle, key, unsafe.SliceData(acceleration)), nil
}

// IOHIDGetAccelerationWithKey.
//
// It panics if IOHIDGetAccelerationWithKey is unavailable at run time;
// use [TryIOHIDGetAccelerationWithKey] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1555418-iohidgetaccelerationwithkey
func IOHIDGetAccelerationWithKey(handle uint32, key corefoundation.CFStringRef, acceleration []float64) int32 {
	result, callErr := TryIOHIDGetAccelerationWithKey(handle, key, acceleration)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDGetActivityStateSymbol uintptr
var _iOHIDGetActivityStateErr error

// TryIOHIDGetActivityState is like [IOHIDGetActivityState] but returns an error
// instead of panicking if IOHIDGetActivityState is unavailable at run time.
func TryIOHIDGetActivityState(handle uint32, hidActivityIdle *bool) (int32, error) {
	if _iOHIDGetActivityStateSymbol == 0 {
		return 0, symbolCallError("IOHIDGetActivityState", "10.9", _iOHIDGetActivityStateErr)
	}
	_r1 := appleffi.Call2(_iOHIDGetActivityStateSymbol, uintptr(handle), uintptr(unsafe.Pointer(hidActivityIdle)))
	return int32(_r1), nil
}

// IOHIDGetActivityState.
//
// It panics if IOHIDGetActivityState is unavailable at run time;
// use [TryIOHIDGetActivityState] to get an error instead.
//
// Introduced in macOS 10.9.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/iokit/1555412-iohidgetactivitystate
func IOHIDGetActivityState(handle uint32, hidActivityIdle *bool) int32 {
	result, callErr := TryIOHIDGetActivityState(handle, hidActivityIdle)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDGetButtonEventNumSymbol uintptr
var _iOHIDGetButtonEventNumErr error

// TryIOHIDGetButtonEventNum is like [IOHIDGetButtonEventNum] but returns an error
// instead of panicking if IOHIDGetButtonEventNum is unavailable at run time.
func TryIOHIDGetButtonEventNum(connect uint32, button NXMouseButton, eventNum *int32) (int32, error) {
	if _iOHIDGetButtonEventNumSymbol == 0 {
		return 0, symbolCallError("IOHIDGetButtonEventNum", "10.0", _iOHIDGetButtonEventNumErr)
	}
	_r1 := appleffi.Call3(_iOHIDGetButtonEventNumSymbol, uintptr(connect), uintptr(button), uintptr(unsafe.Pointer(eventNum)))
	return int32(_r1), nil
}

// IOHIDGetButtonEventNum.
//
// It panics if IOHIDGetButtonEventNum is unavailable at run time;
// use [TryIOHIDGetButtonEventNum] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1555407-iohidgetbuttoneventnum
func IOHIDGetButtonEventNum(connect uint32, button NXMouseButton, eventNum *int32) int32 {
	result, callErr := TryIOHIDGetButtonEventNum(connect, button, eventNum)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDGetModifierLockStateSymbol uintptr
var _iOHIDGetModifierLockStateErr error

// TryIOHIDGetModifierLockState is like [IOHIDGetModifierLockState] but returns an error
// instead of panicking if IOHIDGetModifierLockState is unavailable at run time.
func TryIOHIDGetModifierLockState(handle uint32, selector int32, state *bool) (int32, error) {
	if _iOHIDGetModifierLockStateSymbol == 0 {
		return 0, symbolCallError("IOHIDGetModifierLockState", "10.6", _iOHIDGetModifierLockStateErr)
	}
	_r1 := appleffi.Call3(_iOHIDGetModifierLockStateSymbol, uintptr(handle), uintptr(selector), uintptr(unsafe.Pointer(state)))
	return int32(_r1), nil
}

// IOHIDGetModifierLockState.
//
// It panics if IOHIDGetModifierLockState is unavailable at run time;
// use [TryIOHIDGetModifierLockState] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1555400-iohidgetmodifierlockstate
func IOHIDGetModifierLockState(handle uint32, selector int32, state *bool) int32 {
	result, callErr := TryIOHIDGetModifierLockState(handle, selector, state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDGetMouseAcceleration func(handle uint32, acceleration *float64) int32
var _iOHIDGetMouseAccelerationErr error

// TryIOHIDGetMouseAcceleration is like [IOHIDGetMouseAcceleration] but returns an error
// instead of panicking if IOHIDGetMouseAcceleration is unavailable at run time.
func TryIOHIDGetMouseAcceleration(handle uint32, acceleration []float64) (int32, error) {
	if _iOHIDGetMouseAcceleration == nil {
		return 0, symbolCallError("IOHIDGetMouseAcceleration", "10.0", _iOHIDGetMouseAccelerationErr)
	}
	return _iOHIDGetMouseAcceleration(handle, unsafe.SliceData(acceleration)), nil
}

// IOHIDGetMouseAcceleration.
//
// It panics if IOHIDGetMouseAcceleration is unavailable at run time;
// use [TryIOHIDGetMouseAcceleration] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1555417-iohidgetmouseacceleration
func IOHIDGetMouseAcceleration(handle uint32, acceleration []float64) int32 {
	result, callErr := TryIOHIDGetMouseAcceleration(handle, acceleration)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDGetMouseButtonModeSymbol uintptr
var _iOHIDGetMouseButtonModeErr error

// TryIOHIDGetMouseButtonMode is like [IOHIDGetMouseButtonMode] but returns an error
// instead of panicking if IOHIDGetMouseButtonMode is unavailable at run time.
func TryIOHIDGetMouseButtonMode(handle uint32, mode *int32) (int32, error) {
	if _iOHIDGetMouseButtonModeSymbol == 0 {
		return 0, symbolCallError("IOHIDGetMouseButtonMode", "10.2", _iOHIDGetMouseButtonModeErr)
	}
	_r1 := appleffi.Call2(_iOHIDGetMouseButtonModeSymbol, uintptr(handle), uintptr(unsafe.Pointer(mode)))
	return int32(_r1), nil
}

// IOHIDGetMouseButtonMode.
//
// It panics if IOHIDGetMouseButtonMode is unavailable at run time;
// use [TryIOHIDGetMouseButtonMode] to get an error instead.
//
// Introduced in macOS 10.2.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/iokit/1555413-iohidgetmousebuttonmode
func IOHIDGetMouseButtonMode(handle uint32, mode *int32) int32 {
	result, callErr := TryIOHIDGetMouseButtonMode(handle, mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDGetParameterSymbol uintptr
var _iOHIDGetParameterErr error

// TryIOHIDGetParameter is like [IOHIDGetParameter] but returns an error
// instead of panicking if IOHIDGetParameter is unavailable at run time.
func TryIOHIDGetParameter(handle uint32, key corefoundation.CFStringRef, maxSize uint, bytes unsafe.Pointer, actualSize *IOByteCount) (int32, error) {
	if _iOHIDGetParameterSymbol == 0 {
		return 0, symbolCallError("IOHIDGetParameter", "10.0", _iOHIDGetParameterErr)
	}
	_r1 := appleffi.Call5(_iOHIDGetParameterSymbol, uintptr(handle), uintptr(key), uintptr(maxSize), uintptr(bytes), uintptr(unsafe.Pointer(actualSize)))
	return int32(_r1), nil
}

// IOHIDGetParameter.
//
// It panics if IOHIDGetParameter is unavailable at run time;
// use [TryIOHIDGetParameter] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1555405-iohidgetparameter
func IOHIDGetParameter(handle uint32, key corefoundation.CFStringRef, maxSize uint, bytes unsafe.Pointer, actualSize *IOByteCount) int32 {
	result, callErr := TryIOHIDGetParameter(handle, key, maxSize, bytes, actualSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDGetScrollAcceleration func(handle uint32, acceleration *float64) int32
var _iOHIDGetScrollAccelerationErr error

// TryIOHIDGetScrollAcceleration is like [IOHIDGetScrollAcceleration] but returns an error
// instead of panicking if IOHIDGetScrollAcceleration is unavailable at run time.
func TryIOHIDGetScrollAcceleration(handle uint32, acceleration []float64) (int32, error) {
	if _iOHIDGetScrollAcceleration == nil {
		return 0, symbolCallError("IOHIDGetScrollAcceleration", "10.0", _iOHIDGetScrollAccelerationErr)
	}
	return _iOHIDGetScrollAcceleration(handle, unsafe.SliceData(acceleration)), nil
}

// IOHIDGetScrollAcceleration.
//
// It panics if IOHIDGetScrollAcceleration is unavailable at run time;
// use [TryIOHIDGetScrollAcceleration] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1555389-iohidgetscrollacceleration
func IOHIDGetScrollAcceleration(handle uint32, acceleration []float64) int32 {
	result, callErr := TryIOHIDGetScrollAcceleration(handle, acceleration)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDGetStateForSelectorSymbol uintptr
var _iOHIDGetStateForSelectorErr error

// TryIOHIDGetStateForSelector is like [IOHIDGetStateForSelector] but returns an error
// instead of panicking if IOHIDGetStateForSelector is unavailable at run time.
func TryIOHIDGetStateForSelector(handle uint32, selector int32, state *uint32) (int32, error) {
	if _iOHIDGetStateForSelectorSymbol == 0 {
		return 0, symbolCallError("IOHIDGetStateForSelector", "10.9", _iOHIDGetStateForSelectorErr)
	}
	_r1 := appleffi.Call3(_iOHIDGetStateForSelectorSymbol, uintptr(handle), uintptr(selector), uintptr(unsafe.Pointer(state)))
	return int32(_r1), nil
}

// IOHIDGetStateForSelector.
//
// It panics if IOHIDGetStateForSelector is unavailable at run time;
// use [TryIOHIDGetStateForSelector] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/iokit/1555411-iohidgetstateforselector
func IOHIDGetStateForSelector(handle uint32, selector int32, state *uint32) int32 {
	result, callErr := TryIOHIDGetStateForSelector(handle, selector, state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDManagerActivate func(manager IOHIDManagerRef)
var _iOHIDManagerActivateErr error

// TryIOHIDManagerActivate is like [IOHIDManagerActivate] but returns an error
// instead of panicking if IOHIDManagerActivate is unavailable at run time.
func TryIOHIDManagerActivate(manager IOHIDManagerRef) error {
	if _iOHIDManagerActivate == nil {
		return symbolCallError("IOHIDManagerActivate", "10.15", _iOHIDManagerActivateErr)
	}
	_iOHIDManagerActivate(manager)
	return nil
}

// IOHIDManagerActivate.
//
// It panics if IOHIDManagerActivate is unavailable at run time;
// use [TryIOHIDManagerActivate] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042786-iohidmanageractivate
func IOHIDManagerActivate(manager IOHIDManagerRef) {
	if callErr := TryIOHIDManagerActivate(manager); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerCancel func(manager IOHIDManagerRef)
var _iOHIDManagerCancelErr error

// TryIOHIDManagerCancel is like [IOHIDManagerCancel] but returns an error
// instead of panicking if IOHIDManagerCancel is unavailable at run time.
func TryIOHIDManagerCancel(manager IOHIDManagerRef) error {
	if _iOHIDManagerCancel == nil {
		return symbolCallError("IOHIDManagerCancel", "10.15", _iOHIDManagerCancelErr)
	}
	_iOHIDManagerCancel(manager)
	return nil
}

// IOHIDManagerCancel.
//
// It panics if IOHIDManagerCancel is unavailable at run time;
// use [TryIOHIDManagerCancel] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042787-iohidmanagercancel
func IOHIDManagerCancel(manager IOHIDManagerRef) {
	if callErr := TryIOHIDManagerCancel(manager); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerClose func(manager IOHIDManagerRef, options uint32) kernel.IOReturn
var _iOHIDManagerCloseErr error

// TryIOHIDManagerClose is like [IOHIDManagerClose] but returns an error
// instead of panicking if IOHIDManagerClose is unavailable at run time.
func TryIOHIDManagerClose(manager IOHIDManagerRef, options uint32) (kernel.IOReturn, error) {
	if _iOHIDManagerClose == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDManagerClose", "10.5", _iOHIDManagerCloseErr)
	}
	return _iOHIDManagerClose(manager, options), nil
}

// IOHIDManagerClose closes the IOHIDManager.
//
// It panics if IOHIDManagerClose is unavailable at run time;
// use [TryIOHIDManagerClose] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438405-iohidmanagerclose
func IOHIDManagerClose(manager IOHIDManagerRef, options uint32) kernel.IOReturn {
	result, callErr := TryIOHIDManagerClose(manager, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDManagerCopyDevices func(manager IOHIDManagerRef) corefoundation.CFSet
var _iOHIDManagerCopyDevicesErr error

// TryIOHIDManagerCopyDevices is like [IOHIDManagerCopyDevices] but returns an error
// instead of panicking if IOHIDManagerCopyDevices is unavailable at run time.
func TryIOHIDManagerCopyDevices(manager IOHIDManagerRef) (corefoundation.CFSet, error) {
	if _iOHIDManagerCopyDevices == nil {
		return *new(corefoundation.CFSet), symbolCallError("IOHIDManagerCopyDevices", "10.5", _iOHIDManagerCopyDevicesErr)
	}
	return _iOHIDManagerCopyDevices(manager), nil
}

// IOHIDManagerCopyDevices obtains currently enumerated devices.
//
// It panics if IOHIDManagerCopyDevices is unavailable at run time;
// use [TryIOHIDManagerCopyDevices] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438391-iohidmanagercopydevices
func IOHIDManagerCopyDevices(manager IOHIDManagerRef) corefoundation.CFSet {
	result, callErr := TryIOHIDManagerCopyDevices(manager)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDManagerCreate func(allocator corefoundation.CFAllocatorRef, options uint32) IOHIDManagerRef
var _iOHIDManagerCreateErr error

// TryIOHIDManagerCreate is like [IOHIDManagerCreate] but returns an error
// instead of panicking if IOHIDManagerCreate is unavailable at run time.
func TryIOHIDManagerCreate(allocator corefoundation.CFAllocatorRef, options uint32) (IOHIDManagerRef, error) {
	if _iOHIDManagerCreate == nil {
		return *new(IOHIDManagerRef), symbolCallError("IOHIDManagerCreate", "10.5", _iOHIDManagerCreateErr)
	}
	return _iOHIDManagerCreate(allocator, options), nil
}

// IOHIDManagerCreate creates an IOHIDManager object.
//
// It panics if IOHIDManagerCreate is unavailable at run time;
// use [TryIOHIDManagerCreate] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438383-iohidmanagercreate
func IOHIDManagerCreate(allocator corefoundation.CFAllocatorRef, options uint32) IOHIDManagerRef {
	result, callErr := TryIOHIDManagerCreate(allocator, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDManagerGetProperty func(manager IOHIDManagerRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef
var _iOHIDManagerGetPropertyErr error

// TryIOHIDManagerGetProperty is like [IOHIDManagerGetProperty] but returns an error
// instead of panicking if IOHIDManagerGetProperty is unavailable at run time.
func TryIOHIDManagerGetProperty(manager IOHIDManagerRef, key corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _iOHIDManagerGetProperty == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOHIDManagerGetProperty", "10.5", _iOHIDManagerGetPropertyErr)
	}
	return _iOHIDManagerGetProperty(manager, key), nil
}

// IOHIDManagerGetProperty obtains a property of an IOHIDManager.
//
// It panics if IOHIDManagerGetProperty is unavailable at run time;
// use [TryIOHIDManagerGetProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438403-iohidmanagergetproperty
func IOHIDManagerGetProperty(manager IOHIDManagerRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryIOHIDManagerGetProperty(manager, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDManagerGetTypeIDSymbol uintptr
var _iOHIDManagerGetTypeIDErr error

// TryIOHIDManagerGetTypeID is like [IOHIDManagerGetTypeID] but returns an error
// instead of panicking if IOHIDManagerGetTypeID is unavailable at run time.
func TryIOHIDManagerGetTypeID() (uint, error) {
	if _iOHIDManagerGetTypeIDSymbol == 0 {
		return 0, symbolCallError("IOHIDManagerGetTypeID", "10.5", _iOHIDManagerGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_iOHIDManagerGetTypeIDSymbol)
	return uint(_r1), nil
}

// IOHIDManagerGetTypeID returns the type identifier of all IOHIDManager instances.
//
// It panics if IOHIDManagerGetTypeID is unavailable at run time;
// use [TryIOHIDManagerGetTypeID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438375-iohidmanagergettypeid
func IOHIDManagerGetTypeID() uint {
	result, callErr := TryIOHIDManagerGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDManagerOpen func(manager IOHIDManagerRef, options uint32) kernel.IOReturn
var _iOHIDManagerOpenErr error

// TryIOHIDManagerOpen is like [IOHIDManagerOpen] but returns an error
// instead of panicking if IOHIDManagerOpen is unavailable at run time.
func TryIOHIDManagerOpen(manager IOHIDManagerRef, options uint32) (kernel.IOReturn, error) {
	if _iOHIDManagerOpen == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDManagerOpen", "10.5", _iOHIDManagerOpenErr)
	}
	return _iOHIDManagerOpen(manager, options), nil
}

// IOHIDManagerOpen opens the IOHIDManager.
//
// It panics if IOHIDManagerOpen is unavailable at run time;
// use [TryIOHIDManagerOpen] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438369-iohidmanageropen
func IOHIDManagerOpen(manager IOHIDManagerRef, options uint32) kernel.IOReturn {
	result, callErr := TryIOHIDManagerOpen(manager, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDManagerRegisterDeviceMatchingCallback func(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer)
var _iOHIDManagerRegisterDeviceMatchingCallbackErr error

// TryIOHIDManagerRegisterDeviceMatchingCallback is like [IOHIDManagerRegisterDeviceMatchingCallback] but returns an error
// instead of panicking if IOHIDManagerRegisterDeviceMatchingCallback is unavailable at run time.
func TryIOHIDManagerRegisterDeviceMatchingCallback(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer) error {
	if _iOHIDManagerRegisterDeviceMatchingCallback == nil {
		return symbolCallError("IOHIDManagerRegisterDeviceMatchingCallback", "10.5", _iOHIDManagerRegisterDeviceMatchingCallbackErr)
	}
	_iOHIDManagerRegisterDeviceMatchingCallback(manager, callback, context)
	return nil
}

// IOHIDManagerRegisterDeviceMatchingCallback registers a callback to be used a device is enumerated.
//
// It panics if IOHIDManagerRegisterDeviceMatchingCallback is unavailable at run time;
// use [TryIOHIDManagerRegisterDeviceMatchingCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438399-iohidmanagerregisterdevicematchi
func IOHIDManagerRegisterDeviceMatchingCallback(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer) {
	if callErr := TryIOHIDManagerRegisterDeviceMatchingCallback(manager, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerRegisterDeviceRemovalCallback func(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer)
var _iOHIDManagerRegisterDeviceRemovalCallbackErr error

// TryIOHIDManagerRegisterDeviceRemovalCallback is like [IOHIDManagerRegisterDeviceRemovalCallback] but returns an error
// instead of panicking if IOHIDManagerRegisterDeviceRemovalCallback is unavailable at run time.
func TryIOHIDManagerRegisterDeviceRemovalCallback(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer) error {
	if _iOHIDManagerRegisterDeviceRemovalCallback == nil {
		return symbolCallError("IOHIDManagerRegisterDeviceRemovalCallback", "10.5", _iOHIDManagerRegisterDeviceRemovalCallbackErr)
	}
	_iOHIDManagerRegisterDeviceRemovalCallback(manager, callback, context)
	return nil
}

// IOHIDManagerRegisterDeviceRemovalCallback registers a callback to be used when any enumerated device is removed.
//
// It panics if IOHIDManagerRegisterDeviceRemovalCallback is unavailable at run time;
// use [TryIOHIDManagerRegisterDeviceRemovalCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438376-iohidmanagerregisterdeviceremova
func IOHIDManagerRegisterDeviceRemovalCallback(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer) {
	if callErr := TryIOHIDManagerRegisterDeviceRemovalCallback(manager, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerRegisterInputReportCallback func(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer)
var _iOHIDManagerRegisterInputReportCallbackErr error

// TryIOHIDManagerRegisterInputReportCallback is like [IOHIDManagerRegisterInputReportCallback] but returns an error
// instead of panicking if IOHIDManagerRegisterInputReportCallback is unavailable at run time.
func TryIOHIDManagerRegisterInputReportCallback(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer) error {
	if _iOHIDManagerRegisterInputReportCallback == nil {
		return symbolCallError("IOHIDManagerRegisterInputReportCallback", "10.5", _iOHIDManagerRegisterInputReportCallbackErr)
	}
	_iOHIDManagerRegisterInputReportCallback(manager, callback, context)
	return nil
}

// IOHIDManagerRegisterInputReportCallback registers a callback to be used when an input report is issued by any enumerated device.
//
// It panics if IOHIDManagerRegisterInputReportCallback is unavailable at run time;
// use [TryIOHIDManagerRegisterInputReportCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438397-iohidmanagerregisterinputreportc
func IOHIDManagerRegisterInputReportCallback(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer) {
	if callErr := TryIOHIDManagerRegisterInputReportCallback(manager, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerRegisterInputReportWithTimeStampCallback func(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer)
var _iOHIDManagerRegisterInputReportWithTimeStampCallbackErr error

// TryIOHIDManagerRegisterInputReportWithTimeStampCallback is like [IOHIDManagerRegisterInputReportWithTimeStampCallback] but returns an error
// instead of panicking if IOHIDManagerRegisterInputReportWithTimeStampCallback is unavailable at run time.
func TryIOHIDManagerRegisterInputReportWithTimeStampCallback(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer) error {
	if _iOHIDManagerRegisterInputReportWithTimeStampCallback == nil {
		return symbolCallError("IOHIDManagerRegisterInputReportWithTimeStampCallback", "10.15", _iOHIDManagerRegisterInputReportWithTimeStampCallbackErr)
	}
	_iOHIDManagerRegisterInputReportWithTimeStampCallback(manager, callback, context)
	return nil
}

// IOHIDManagerRegisterInputReportWithTimeStampCallback.
//
// It panics if IOHIDManagerRegisterInputReportWithTimeStampCallback is unavailable at run time;
// use [TryIOHIDManagerRegisterInputReportWithTimeStampCallback] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042788-iohidmanagerregisterinputreportw
func IOHIDManagerRegisterInputReportWithTimeStampCallback(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer) {
	if callErr := TryIOHIDManagerRegisterInputReportWithTimeStampCallback(manager, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerRegisterInputValueCallback func(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer)
var _iOHIDManagerRegisterInputValueCallbackErr error

// TryIOHIDManagerRegisterInputValueCallback is like [IOHIDManagerRegisterInputValueCallback] but returns an error
// instead of panicking if IOHIDManagerRegisterInputValueCallback is unavailable at run time.
func TryIOHIDManagerRegisterInputValueCallback(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer) error {
	if _iOHIDManagerRegisterInputValueCallback == nil {
		return symbolCallError("IOHIDManagerRegisterInputValueCallback", "10.5", _iOHIDManagerRegisterInputValueCallbackErr)
	}
	_iOHIDManagerRegisterInputValueCallback(manager, callback, context)
	return nil
}

// IOHIDManagerRegisterInputValueCallback registers a callback to be used when an input value is issued by any enumerated device.
//
// It panics if IOHIDManagerRegisterInputValueCallback is unavailable at run time;
// use [TryIOHIDManagerRegisterInputValueCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438367-iohidmanagerregisterinputvalueca
func IOHIDManagerRegisterInputValueCallback(manager IOHIDManagerRef, callback unsafe.Pointer, context unsafe.Pointer) {
	if callErr := TryIOHIDManagerRegisterInputValueCallback(manager, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerSaveToPropertyDomain func(manager IOHIDManagerRef, applicationID corefoundation.CFStringRef, userName corefoundation.CFStringRef, hostName corefoundation.CFStringRef, options uint32)
var _iOHIDManagerSaveToPropertyDomainErr error

// TryIOHIDManagerSaveToPropertyDomain is like [IOHIDManagerSaveToPropertyDomain] but returns an error
// instead of panicking if IOHIDManagerSaveToPropertyDomain is unavailable at run time.
func TryIOHIDManagerSaveToPropertyDomain(manager IOHIDManagerRef, applicationID corefoundation.CFStringRef, userName corefoundation.CFStringRef, hostName corefoundation.CFStringRef, options uint32) error {
	if _iOHIDManagerSaveToPropertyDomain == nil {
		return symbolCallError("IOHIDManagerSaveToPropertyDomain", "10.6", _iOHIDManagerSaveToPropertyDomainErr)
	}
	_iOHIDManagerSaveToPropertyDomain(manager, applicationID, userName, hostName, options)
	return nil
}

// IOHIDManagerSaveToPropertyDomain used to write out the current properties to a specific domain.
//
// It panics if IOHIDManagerSaveToPropertyDomain is unavailable at run time;
// use [TryIOHIDManagerSaveToPropertyDomain] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1438395-iohidmanagersavetopropertydomain
func IOHIDManagerSaveToPropertyDomain(manager IOHIDManagerRef, applicationID corefoundation.CFStringRef, userName corefoundation.CFStringRef, hostName corefoundation.CFStringRef, options uint32) {
	if callErr := TryIOHIDManagerSaveToPropertyDomain(manager, applicationID, userName, hostName, options); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerScheduleWithRunLoop func(manager IOHIDManagerRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef)
var _iOHIDManagerScheduleWithRunLoopErr error

// TryIOHIDManagerScheduleWithRunLoop is like [IOHIDManagerScheduleWithRunLoop] but returns an error
// instead of panicking if IOHIDManagerScheduleWithRunLoop is unavailable at run time.
func TryIOHIDManagerScheduleWithRunLoop(manager IOHIDManagerRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _iOHIDManagerScheduleWithRunLoop == nil {
		return symbolCallError("IOHIDManagerScheduleWithRunLoop", "10.5", _iOHIDManagerScheduleWithRunLoopErr)
	}
	_iOHIDManagerScheduleWithRunLoop(manager, runLoop, runLoopMode)
	return nil
}

// IOHIDManagerScheduleWithRunLoop schedules HID manager with run loop.
//
// It panics if IOHIDManagerScheduleWithRunLoop is unavailable at run time;
// use [TryIOHIDManagerScheduleWithRunLoop] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438409-iohidmanagerschedulewithrunloop
func IOHIDManagerScheduleWithRunLoop(manager IOHIDManagerRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryIOHIDManagerScheduleWithRunLoop(manager, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerSetCancelHandler func(manager IOHIDManagerRef, handler unsafe.Pointer)
var _iOHIDManagerSetCancelHandlerErr error

// TryIOHIDManagerSetCancelHandler is like [IOHIDManagerSetCancelHandler] but returns an error
// instead of panicking if IOHIDManagerSetCancelHandler is unavailable at run time.
func TryIOHIDManagerSetCancelHandler(manager IOHIDManagerRef, handler unsafe.Pointer) error {
	if _iOHIDManagerSetCancelHandler == nil {
		return symbolCallError("IOHIDManagerSetCancelHandler", "10.15", _iOHIDManagerSetCancelHandlerErr)
	}
	_iOHIDManagerSetCancelHandler(manager, handler)
	return nil
}

// IOHIDManagerSetCancelHandler.
//
// It panics if IOHIDManagerSetCancelHandler is unavailable at run time;
// use [TryIOHIDManagerSetCancelHandler] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042789-iohidmanagersetcancelhandler
func IOHIDManagerSetCancelHandler(manager IOHIDManagerRef, handler unsafe.Pointer) {
	if callErr := TryIOHIDManagerSetCancelHandler(manager, handler); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerSetDeviceMatching func(manager IOHIDManagerRef, matching corefoundation.CFDictionaryRef)
var _iOHIDManagerSetDeviceMatchingErr error

// TryIOHIDManagerSetDeviceMatching is like [IOHIDManagerSetDeviceMatching] but returns an error
// instead of panicking if IOHIDManagerSetDeviceMatching is unavailable at run time.
func TryIOHIDManagerSetDeviceMatching(manager IOHIDManagerRef, matching corefoundation.CFDictionaryRef) error {
	if _iOHIDManagerSetDeviceMatching == nil {
		return symbolCallError("IOHIDManagerSetDeviceMatching", "10.5", _iOHIDManagerSetDeviceMatchingErr)
	}
	_iOHIDManagerSetDeviceMatching(manager, matching)
	return nil
}

// IOHIDManagerSetDeviceMatching sets matching criteria for device enumeration.
//
// It panics if IOHIDManagerSetDeviceMatching is unavailable at run time;
// use [TryIOHIDManagerSetDeviceMatching] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438371-iohidmanagersetdevicematching
func IOHIDManagerSetDeviceMatching(manager IOHIDManagerRef, matching corefoundation.CFDictionaryRef) {
	if callErr := TryIOHIDManagerSetDeviceMatching(manager, matching); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerSetDeviceMatchingMultiple func(manager IOHIDManagerRef, multiple corefoundation.CFArrayRef)
var _iOHIDManagerSetDeviceMatchingMultipleErr error

// TryIOHIDManagerSetDeviceMatchingMultiple is like [IOHIDManagerSetDeviceMatchingMultiple] but returns an error
// instead of panicking if IOHIDManagerSetDeviceMatchingMultiple is unavailable at run time.
func TryIOHIDManagerSetDeviceMatchingMultiple(manager IOHIDManagerRef, multiple corefoundation.CFArrayRef) error {
	if _iOHIDManagerSetDeviceMatchingMultiple == nil {
		return symbolCallError("IOHIDManagerSetDeviceMatchingMultiple", "10.5", _iOHIDManagerSetDeviceMatchingMultipleErr)
	}
	_iOHIDManagerSetDeviceMatchingMultiple(manager, multiple)
	return nil
}

// IOHIDManagerSetDeviceMatchingMultiple sets multiple matching criteria for device enumeration.
//
// It panics if IOHIDManagerSetDeviceMatchingMultiple is unavailable at run time;
// use [TryIOHIDManagerSetDeviceMatchingMultiple] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438387-iohidmanagersetdevicematchingmul
func IOHIDManagerSetDeviceMatchingMultiple(manager IOHIDManagerRef, multiple corefoundation.CFArrayRef) {
	if callErr := TryIOHIDManagerSetDeviceMatchingMultiple(manager, multiple); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerSetDispatchQueue func(manager IOHIDManagerRef, queue uintptr)
var _iOHIDManagerSetDispatchQueueErr error

// TryIOHIDManagerSetDispatchQueue is like [IOHIDManagerSetDispatchQueue] but returns an error
// instead of panicking if IOHIDManagerSetDispatchQueue is unavailable at run time.
func TryIOHIDManagerSetDispatchQueue(manager IOHIDManagerRef, queue dispatch.Queue) error {
	if _iOHIDManagerSetDispatchQueue == nil {
		return symbolCallError("IOHIDManagerSetDispatchQueue", "10.15", _iOHIDManagerSetDispatchQueueErr)
	}
	_iOHIDManagerSetDispatchQueue(manager, uintptr(queue.Handle()))
	return nil
}

// IOHIDManagerSetDispatchQueue.
//
// It panics if IOHIDManagerSetDispatchQueue is unavailable at run time;
// use [TryIOHIDManagerSetDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042790-iohidmanagersetdispatchqueue
func IOHIDManagerSetDispatchQueue(manager IOHIDManagerRef, queue dispatch.Queue) {
	if callErr := TryIOHIDManagerSetDispatchQueue(manager, queue); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerSetInputValueMatching func(manager IOHIDManagerRef, matching corefoundation.CFDictionaryRef)
var _iOHIDManagerSetInputValueMatchingErr error

// TryIOHIDManagerSetInputValueMatching is like [IOHIDManagerSetInputValueMatching] but returns an error
// instead of panicking if IOHIDManagerSetInputValueMatching is unavailable at run time.
func TryIOHIDManagerSetInputValueMatching(manager IOHIDManagerRef, matching corefoundation.CFDictionaryRef) error {
	if _iOHIDManagerSetInputValueMatching == nil {
		return symbolCallError("IOHIDManagerSetInputValueMatching", "10.5", _iOHIDManagerSetInputValueMatchingErr)
	}
	_iOHIDManagerSetInputValueMatching(manager, matching)
	return nil
}

// IOHIDManagerSetInputValueMatching sets matching criteria for input values received via IOHIDManagerRegisterInputValueCallback.
//
// It panics if IOHIDManagerSetInputValueMatching is unavailable at run time;
// use [TryIOHIDManagerSetInputValueMatching] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438389-iohidmanagersetinputvaluematchin
func IOHIDManagerSetInputValueMatching(manager IOHIDManagerRef, matching corefoundation.CFDictionaryRef) {
	if callErr := TryIOHIDManagerSetInputValueMatching(manager, matching); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerSetInputValueMatchingMultiple func(manager IOHIDManagerRef, multiple corefoundation.CFArrayRef)
var _iOHIDManagerSetInputValueMatchingMultipleErr error

// TryIOHIDManagerSetInputValueMatchingMultiple is like [IOHIDManagerSetInputValueMatchingMultiple] but returns an error
// instead of panicking if IOHIDManagerSetInputValueMatchingMultiple is unavailable at run time.
func TryIOHIDManagerSetInputValueMatchingMultiple(manager IOHIDManagerRef, multiple corefoundation.CFArrayRef) error {
	if _iOHIDManagerSetInputValueMatchingMultiple == nil {
		return symbolCallError("IOHIDManagerSetInputValueMatchingMultiple", "10.5", _iOHIDManagerSetInputValueMatchingMultipleErr)
	}
	_iOHIDManagerSetInputValueMatchingMultiple(manager, multiple)
	return nil
}

// IOHIDManagerSetInputValueMatchingMultiple sets multiple matching criteria for input values received via IOHIDManagerRegisterInputValueCallback.
//
// It panics if IOHIDManagerSetInputValueMatchingMultiple is unavailable at run time;
// use [TryIOHIDManagerSetInputValueMatchingMultiple] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438379-iohidmanagersetinputvaluematchin
func IOHIDManagerSetInputValueMatchingMultiple(manager IOHIDManagerRef, multiple corefoundation.CFArrayRef) {
	if callErr := TryIOHIDManagerSetInputValueMatchingMultiple(manager, multiple); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDManagerSetProperty func(manager IOHIDManagerRef, key corefoundation.CFStringRef, value corefoundation.CFTypeRef) bool
var _iOHIDManagerSetPropertyErr error

// TryIOHIDManagerSetProperty is like [IOHIDManagerSetProperty] but returns an error
// instead of panicking if IOHIDManagerSetProperty is unavailable at run time.
func TryIOHIDManagerSetProperty(manager IOHIDManagerRef, key corefoundation.CFStringRef, value corefoundation.CFTypeRef) (bool, error) {
	if _iOHIDManagerSetProperty == nil {
		return false, symbolCallError("IOHIDManagerSetProperty", "10.5", _iOHIDManagerSetPropertyErr)
	}
	return _iOHIDManagerSetProperty(manager, key, value), nil
}

// IOHIDManagerSetProperty sets a property for an IOHIDManager.
//
// It panics if IOHIDManagerSetProperty is unavailable at run time;
// use [TryIOHIDManagerSetProperty] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438401-iohidmanagersetproperty
func IOHIDManagerSetProperty(manager IOHIDManagerRef, key corefoundation.CFStringRef, value corefoundation.CFTypeRef) bool {
	result, callErr := TryIOHIDManagerSetProperty(manager, key, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDManagerUnscheduleFromRunLoop func(manager IOHIDManagerRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef)
var _iOHIDManagerUnscheduleFromRunLoopErr error

// TryIOHIDManagerUnscheduleFromRunLoop is like [IOHIDManagerUnscheduleFromRunLoop] but returns an error
// instead of panicking if IOHIDManagerUnscheduleFromRunLoop is unavailable at run time.
func TryIOHIDManagerUnscheduleFromRunLoop(manager IOHIDManagerRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _iOHIDManagerUnscheduleFromRunLoop == nil {
		return symbolCallError("IOHIDManagerUnscheduleFromRunLoop", "10.5", _iOHIDManagerUnscheduleFromRunLoopErr)
	}
	_iOHIDManagerUnscheduleFromRunLoop(manager, runLoop, runLoopMode)
	return nil
}

// IOHIDManagerUnscheduleFromRunLoop unschedules HID manager with run loop.
//
// It panics if IOHIDManagerUnscheduleFromRunLoop is unavailable at run time;
// use [TryIOHIDManagerUnscheduleFromRunLoop] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1438378-iohidmanagerunschedulefromrunloo
func IOHIDManagerUnscheduleFromRunLoop(manager IOHIDManagerRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryIOHIDManagerUnscheduleFromRunLoop(manager, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDPostEvent func(connect uint32, eventType uint32, location IOGPoint, eventData *kernel.NXEventData, eventDataVersion uint32, eventFlags uint32, options uint32) int32
var _iOHIDPostEventErr error

// TryIOHIDPostEvent is like [IOHIDPostEvent] but returns an error
// instead of panicking if IOHIDPostEvent is unavailable at run time.
func TryIOHIDPostEvent(connect uint32, eventType uint32, location IOGPoint, eventData *kernel.NXEventData, eventDataVersion uint32, eventFlags uint32, options uint32) (int32, error) {
	if _iOHIDPostEvent == nil {
		return 0, symbolCallError("IOHIDPostEvent", "10.0", _iOHIDPostEventErr)
	}
	return _iOHIDPostEvent(connect, eventType, location, eventData, eventDataVersion, eventFlags, options), nil
}

// IOHIDPostEvent.
//
// It panics if IOHIDPostEvent is unavailable at run time;
// use [TryIOHIDPostEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/iokit/1555406-iohidpostevent
func IOHIDPostEvent(connect uint32, eventType uint32, location IOGPoint, eventData *kernel.NXEventData, eventDataVersion uint32, eventFlags uint32, options uint32) int32 {
	result, callErr := TryIOHIDPostEvent(connect, eventType, location, eventData, eventDataVersion, eventFlags, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDQueueActivate func(queue IOHIDQueueRef)
var _iOHIDQueueActivateErr error

// TryIOHIDQueueActivate is like [IOHIDQueueActivate] but returns an error
// instead of panicking if IOHIDQueueActivate is unavailable at run time.
func TryIOHIDQueueActivate(queue IOHIDQueueRef) error {
	if _iOHIDQueueActivate == nil {
		return symbolCallError("IOHIDQueueActivate", "10.15", _iOHIDQueueActivateErr)
	}
	_iOHIDQueueActivate(queue)
	return nil
}

// IOHIDQueueActivate.
//
// It panics if IOHIDQueueActivate is unavailable at run time;
// use [TryIOHIDQueueActivate] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042791-iohidqueueactivate
func IOHIDQueueActivate(queue IOHIDQueueRef) {
	if callErr := TryIOHIDQueueActivate(queue); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDQueueAddElement func(queue IOHIDQueueRef, element IOHIDElementRef)
var _iOHIDQueueAddElementErr error

// TryIOHIDQueueAddElement is like [IOHIDQueueAddElement] but returns an error
// instead of panicking if IOHIDQueueAddElement is unavailable at run time.
func TryIOHIDQueueAddElement(queue IOHIDQueueRef, element IOHIDElementRef) error {
	if _iOHIDQueueAddElement == nil {
		return symbolCallError("IOHIDQueueAddElement", "10.5", _iOHIDQueueAddElementErr)
	}
	_iOHIDQueueAddElement(queue, element)
	return nil
}

// IOHIDQueueAddElement adds an element to the queue
//
// It panics if IOHIDQueueAddElement is unavailable at run time;
// use [TryIOHIDQueueAddElement] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545835-iohidqueueaddelement
func IOHIDQueueAddElement(queue IOHIDQueueRef, element IOHIDElementRef) {
	if callErr := TryIOHIDQueueAddElement(queue, element); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDQueueCancel func(queue IOHIDQueueRef)
var _iOHIDQueueCancelErr error

// TryIOHIDQueueCancel is like [IOHIDQueueCancel] but returns an error
// instead of panicking if IOHIDQueueCancel is unavailable at run time.
func TryIOHIDQueueCancel(queue IOHIDQueueRef) error {
	if _iOHIDQueueCancel == nil {
		return symbolCallError("IOHIDQueueCancel", "10.15", _iOHIDQueueCancelErr)
	}
	_iOHIDQueueCancel(queue)
	return nil
}

// IOHIDQueueCancel.
//
// It panics if IOHIDQueueCancel is unavailable at run time;
// use [TryIOHIDQueueCancel] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042792-iohidqueuecancel
func IOHIDQueueCancel(queue IOHIDQueueRef) {
	if callErr := TryIOHIDQueueCancel(queue); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDQueueContainsElement func(queue IOHIDQueueRef, element IOHIDElementRef) bool
var _iOHIDQueueContainsElementErr error

// TryIOHIDQueueContainsElement is like [IOHIDQueueContainsElement] but returns an error
// instead of panicking if IOHIDQueueContainsElement is unavailable at run time.
func TryIOHIDQueueContainsElement(queue IOHIDQueueRef, element IOHIDElementRef) (bool, error) {
	if _iOHIDQueueContainsElement == nil {
		return false, symbolCallError("IOHIDQueueContainsElement", "10.5", _iOHIDQueueContainsElementErr)
	}
	return _iOHIDQueueContainsElement(queue, element), nil
}

// IOHIDQueueContainsElement queries the queue to determine if elemement has been added.
//
// It panics if IOHIDQueueContainsElement is unavailable at run time;
// use [TryIOHIDQueueContainsElement] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545842-iohidqueuecontainselement
func IOHIDQueueContainsElement(queue IOHIDQueueRef, element IOHIDElementRef) bool {
	result, callErr := TryIOHIDQueueContainsElement(queue, element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDQueueCopyNextValue func(queue IOHIDQueueRef) IOHIDValueRef
var _iOHIDQueueCopyNextValueErr error

// TryIOHIDQueueCopyNextValue is like [IOHIDQueueCopyNextValue] but returns an error
// instead of panicking if IOHIDQueueCopyNextValue is unavailable at run time.
func TryIOHIDQueueCopyNextValue(queue IOHIDQueueRef) (IOHIDValueRef, error) {
	if _iOHIDQueueCopyNextValue == nil {
		return *new(IOHIDValueRef), symbolCallError("IOHIDQueueCopyNextValue", "10.5", _iOHIDQueueCopyNextValueErr)
	}
	return _iOHIDQueueCopyNextValue(queue), nil
}

// IOHIDQueueCopyNextValue dequeues a retained copy of an element value from the head of an IOHIDQueue.
//
// It panics if IOHIDQueueCopyNextValue is unavailable at run time;
// use [TryIOHIDQueueCopyNextValue] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545844-iohidqueuecopynextvalue
func IOHIDQueueCopyNextValue(queue IOHIDQueueRef) IOHIDValueRef {
	result, callErr := TryIOHIDQueueCopyNextValue(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDQueueCopyNextValueWithTimeout func(queue IOHIDQueueRef, timeout corefoundation.CFTimeInterval) IOHIDValueRef
var _iOHIDQueueCopyNextValueWithTimeoutErr error

// TryIOHIDQueueCopyNextValueWithTimeout is like [IOHIDQueueCopyNextValueWithTimeout] but returns an error
// instead of panicking if IOHIDQueueCopyNextValueWithTimeout is unavailable at run time.
func TryIOHIDQueueCopyNextValueWithTimeout(queue IOHIDQueueRef, timeout corefoundation.CFTimeInterval) (IOHIDValueRef, error) {
	if _iOHIDQueueCopyNextValueWithTimeout == nil {
		return *new(IOHIDValueRef), symbolCallError("IOHIDQueueCopyNextValueWithTimeout", "10.5", _iOHIDQueueCopyNextValueWithTimeoutErr)
	}
	return _iOHIDQueueCopyNextValueWithTimeout(queue, timeout), nil
}

// IOHIDQueueCopyNextValueWithTimeout dequeues a retained copy of an element value from the head of an IOHIDQueue.
//
// It panics if IOHIDQueueCopyNextValueWithTimeout is unavailable at run time;
// use [TryIOHIDQueueCopyNextValueWithTimeout] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545832-iohidqueuecopynextvaluewithtimeo
func IOHIDQueueCopyNextValueWithTimeout(queue IOHIDQueueRef, timeout corefoundation.CFTimeInterval) IOHIDValueRef {
	result, callErr := TryIOHIDQueueCopyNextValueWithTimeout(queue, timeout)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDQueueCreate func(allocator corefoundation.CFAllocatorRef, device IOHIDDeviceRef, depth corefoundation.CFIndex, options uint32) IOHIDQueueRef
var _iOHIDQueueCreateErr error

// TryIOHIDQueueCreate is like [IOHIDQueueCreate] but returns an error
// instead of panicking if IOHIDQueueCreate is unavailable at run time.
func TryIOHIDQueueCreate(allocator corefoundation.CFAllocatorRef, device IOHIDDeviceRef, depth corefoundation.CFIndex, options uint32) (IOHIDQueueRef, error) {
	if _iOHIDQueueCreate == nil {
		return *new(IOHIDQueueRef), symbolCallError("IOHIDQueueCreate", "10.5", _iOHIDQueueCreateErr)
	}
	return _iOHIDQueueCreate(allocator, device, depth, options), nil
}

// IOHIDQueueCreate creates an IOHIDQueue object for the specified device.
//
// It panics if IOHIDQueueCreate is unavailable at run time;
// use [TryIOHIDQueueCreate] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545840-iohidqueuecreate
func IOHIDQueueCreate(allocator corefoundation.CFAllocatorRef, device IOHIDDeviceRef, depth corefoundation.CFIndex, options uint32) IOHIDQueueRef {
	result, callErr := TryIOHIDQueueCreate(allocator, device, depth, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDQueueGetDepth func(queue IOHIDQueueRef) corefoundation.CFIndex
var _iOHIDQueueGetDepthErr error

// TryIOHIDQueueGetDepth is like [IOHIDQueueGetDepth] but returns an error
// instead of panicking if IOHIDQueueGetDepth is unavailable at run time.
func TryIOHIDQueueGetDepth(queue IOHIDQueueRef) (corefoundation.CFIndex, error) {
	if _iOHIDQueueGetDepth == nil {
		return *new(corefoundation.CFIndex), symbolCallError("IOHIDQueueGetDepth", "10.5", _iOHIDQueueGetDepthErr)
	}
	return _iOHIDQueueGetDepth(queue), nil
}

// IOHIDQueueGetDepth obtain the depth of the queue.
//
// It panics if IOHIDQueueGetDepth is unavailable at run time;
// use [TryIOHIDQueueGetDepth] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545833-iohidqueuegetdepth
func IOHIDQueueGetDepth(queue IOHIDQueueRef) corefoundation.CFIndex {
	result, callErr := TryIOHIDQueueGetDepth(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDQueueGetDevice func(queue IOHIDQueueRef) IOHIDDeviceRef
var _iOHIDQueueGetDeviceErr error

// TryIOHIDQueueGetDevice is like [IOHIDQueueGetDevice] but returns an error
// instead of panicking if IOHIDQueueGetDevice is unavailable at run time.
func TryIOHIDQueueGetDevice(queue IOHIDQueueRef) (IOHIDDeviceRef, error) {
	if _iOHIDQueueGetDevice == nil {
		return *new(IOHIDDeviceRef), symbolCallError("IOHIDQueueGetDevice", "10.5", _iOHIDQueueGetDeviceErr)
	}
	return _iOHIDQueueGetDevice(queue), nil
}

// IOHIDQueueGetDevice obtain the device associated with the queue.
//
// It panics if IOHIDQueueGetDevice is unavailable at run time;
// use [TryIOHIDQueueGetDevice] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545839-iohidqueuegetdevice
func IOHIDQueueGetDevice(queue IOHIDQueueRef) IOHIDDeviceRef {
	result, callErr := TryIOHIDQueueGetDevice(queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDQueueGetTypeIDSymbol uintptr
var _iOHIDQueueGetTypeIDErr error

// TryIOHIDQueueGetTypeID is like [IOHIDQueueGetTypeID] but returns an error
// instead of panicking if IOHIDQueueGetTypeID is unavailable at run time.
func TryIOHIDQueueGetTypeID() (uint, error) {
	if _iOHIDQueueGetTypeIDSymbol == 0 {
		return 0, symbolCallError("IOHIDQueueGetTypeID", "10.5", _iOHIDQueueGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_iOHIDQueueGetTypeIDSymbol)
	return uint(_r1), nil
}

// IOHIDQueueGetTypeID returns the type identifier of all IOHIDQueue instances.
//
// It panics if IOHIDQueueGetTypeID is unavailable at run time;
// use [TryIOHIDQueueGetTypeID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545836-iohidqueuegettypeid
func IOHIDQueueGetTypeID() uint {
	result, callErr := TryIOHIDQueueGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDQueueRegisterValueAvailableCallback func(queue IOHIDQueueRef, callback unsafe.Pointer, context unsafe.Pointer)
var _iOHIDQueueRegisterValueAvailableCallbackErr error

// TryIOHIDQueueRegisterValueAvailableCallback is like [IOHIDQueueRegisterValueAvailableCallback] but returns an error
// instead of panicking if IOHIDQueueRegisterValueAvailableCallback is unavailable at run time.
func TryIOHIDQueueRegisterValueAvailableCallback(queue IOHIDQueueRef, callback unsafe.Pointer, context unsafe.Pointer) error {
	if _iOHIDQueueRegisterValueAvailableCallback == nil {
		return symbolCallError("IOHIDQueueRegisterValueAvailableCallback", "10.5", _iOHIDQueueRegisterValueAvailableCallbackErr)
	}
	_iOHIDQueueRegisterValueAvailableCallback(queue, callback, context)
	return nil
}

// IOHIDQueueRegisterValueAvailableCallback sets callback to be used when the queue transitions to non-empty.
//
// It panics if IOHIDQueueRegisterValueAvailableCallback is unavailable at run time;
// use [TryIOHIDQueueRegisterValueAvailableCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545829-iohidqueueregistervalueavailable
func IOHIDQueueRegisterValueAvailableCallback(queue IOHIDQueueRef, callback unsafe.Pointer, context unsafe.Pointer) {
	if callErr := TryIOHIDQueueRegisterValueAvailableCallback(queue, callback, context); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDQueueRemoveElement func(queue IOHIDQueueRef, element IOHIDElementRef)
var _iOHIDQueueRemoveElementErr error

// TryIOHIDQueueRemoveElement is like [IOHIDQueueRemoveElement] but returns an error
// instead of panicking if IOHIDQueueRemoveElement is unavailable at run time.
func TryIOHIDQueueRemoveElement(queue IOHIDQueueRef, element IOHIDElementRef) error {
	if _iOHIDQueueRemoveElement == nil {
		return symbolCallError("IOHIDQueueRemoveElement", "10.5", _iOHIDQueueRemoveElementErr)
	}
	_iOHIDQueueRemoveElement(queue, element)
	return nil
}

// IOHIDQueueRemoveElement removes an element from the queue
//
// It panics if IOHIDQueueRemoveElement is unavailable at run time;
// use [TryIOHIDQueueRemoveElement] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545838-iohidqueueremoveelement
func IOHIDQueueRemoveElement(queue IOHIDQueueRef, element IOHIDElementRef) {
	if callErr := TryIOHIDQueueRemoveElement(queue, element); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDQueueScheduleWithRunLoop func(queue IOHIDQueueRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef)
var _iOHIDQueueScheduleWithRunLoopErr error

// TryIOHIDQueueScheduleWithRunLoop is like [IOHIDQueueScheduleWithRunLoop] but returns an error
// instead of panicking if IOHIDQueueScheduleWithRunLoop is unavailable at run time.
func TryIOHIDQueueScheduleWithRunLoop(queue IOHIDQueueRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _iOHIDQueueScheduleWithRunLoop == nil {
		return symbolCallError("IOHIDQueueScheduleWithRunLoop", "10.5", _iOHIDQueueScheduleWithRunLoopErr)
	}
	_iOHIDQueueScheduleWithRunLoop(queue, runLoop, runLoopMode)
	return nil
}

// IOHIDQueueScheduleWithRunLoop schedules queue with run loop.
//
// It panics if IOHIDQueueScheduleWithRunLoop is unavailable at run time;
// use [TryIOHIDQueueScheduleWithRunLoop] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545841-iohidqueueschedulewithrunloop
func IOHIDQueueScheduleWithRunLoop(queue IOHIDQueueRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryIOHIDQueueScheduleWithRunLoop(queue, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDQueueSetCancelHandler func(queue IOHIDQueueRef, handler unsafe.Pointer)
var _iOHIDQueueSetCancelHandlerErr error

// TryIOHIDQueueSetCancelHandler is like [IOHIDQueueSetCancelHandler] but returns an error
// instead of panicking if IOHIDQueueSetCancelHandler is unavailable at run time.
func TryIOHIDQueueSetCancelHandler(queue IOHIDQueueRef, handler unsafe.Pointer) error {
	if _iOHIDQueueSetCancelHandler == nil {
		return symbolCallError("IOHIDQueueSetCancelHandler", "10.15", _iOHIDQueueSetCancelHandlerErr)
	}
	_iOHIDQueueSetCancelHandler(queue, handler)
	return nil
}

// IOHIDQueueSetCancelHandler.
//
// It panics if IOHIDQueueSetCancelHandler is unavailable at run time;
// use [TryIOHIDQueueSetCancelHandler] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042793-iohidqueuesetcancelhandler
func IOHIDQueueSetCancelHandler(queue IOHIDQueueRef, handler unsafe.Pointer) {
	if callErr := TryIOHIDQueueSetCancelHandler(queue, handler); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDQueueSetDepth func(queue IOHIDQueueRef, depth corefoundation.CFIndex)
var _iOHIDQueueSetDepthErr error

// TryIOHIDQueueSetDepth is like [IOHIDQueueSetDepth] but returns an error
// instead of panicking if IOHIDQueueSetDepth is unavailable at run time.
func TryIOHIDQueueSetDepth(queue IOHIDQueueRef, depth corefoundation.CFIndex) error {
	if _iOHIDQueueSetDepth == nil {
		return symbolCallError("IOHIDQueueSetDepth", "10.5", _iOHIDQueueSetDepthErr)
	}
	_iOHIDQueueSetDepth(queue, depth)
	return nil
}

// IOHIDQueueSetDepth sets the depth of the queue.
//
// It panics if IOHIDQueueSetDepth is unavailable at run time;
// use [TryIOHIDQueueSetDepth] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545846-iohidqueuesetdepth
func IOHIDQueueSetDepth(queue IOHIDQueueRef, depth corefoundation.CFIndex) {
	if callErr := TryIOHIDQueueSetDepth(queue, depth); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDQueueSetDispatchQueue func(queue IOHIDQueueRef, dispatchQueue uintptr)
var _iOHIDQueueSetDispatchQueueErr error

// TryIOHIDQueueSetDispatchQueue is like [IOHIDQueueSetDispatchQueue] but returns an error
// instead of panicking if IOHIDQueueSetDispatchQueue is unavailable at run time.
func TryIOHIDQueueSetDispatchQueue(queue IOHIDQueueRef, dispatchQueue dispatch.Queue) error {
	if _iOHIDQueueSetDispatchQueue == nil {
		return symbolCallError("IOHIDQueueSetDispatchQueue", "10.15", _iOHIDQueueSetDispatchQueueErr)
	}
	_iOHIDQueueSetDispatchQueue(queue, uintptr(dispatchQueue.Handle()))
	return nil
}

// IOHIDQueueSetDispatchQueue.
//
// It panics if IOHIDQueueSetDispatchQueue is unavailable at run time;
// use [TryIOHIDQueueSetDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3042794-iohidqueuesetdispatchqueue
func IOHIDQueueSetDispatchQueue(queue IOHIDQueueRef, dispatchQueue dispatch.Queue) {
	if callErr := TryIOHIDQueueSetDispatchQueue(queue, dispatchQueue); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDQueueStart func(queue IOHIDQueueRef)
var _iOHIDQueueStartErr error

// TryIOHIDQueueStart is like [IOHIDQueueStart] but returns an error
// instead of panicking if IOHIDQueueStart is unavailable at run time.
func TryIOHIDQueueStart(queue IOHIDQueueRef) error {
	if _iOHIDQueueStart == nil {
		return symbolCallError("IOHIDQueueStart", "10.5", _iOHIDQueueStartErr)
	}
	_iOHIDQueueStart(queue)
	return nil
}

// IOHIDQueueStart starts element value delivery to the queue.
//
// It panics if IOHIDQueueStart is unavailable at run time;
// use [TryIOHIDQueueStart] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545843-iohidqueuestart
func IOHIDQueueStart(queue IOHIDQueueRef) {
	if callErr := TryIOHIDQueueStart(queue); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDQueueStop func(queue IOHIDQueueRef)
var _iOHIDQueueStopErr error

// TryIOHIDQueueStop is like [IOHIDQueueStop] but returns an error
// instead of panicking if IOHIDQueueStop is unavailable at run time.
func TryIOHIDQueueStop(queue IOHIDQueueRef) error {
	if _iOHIDQueueStop == nil {
		return symbolCallError("IOHIDQueueStop", "10.5", _iOHIDQueueStopErr)
	}
	_iOHIDQueueStop(queue)
	return nil
}

// IOHIDQueueStop stops element value delivery to the queue.
//
// It panics if IOHIDQueueStop is unavailable at run time;
// use [TryIOHIDQueueStop] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545830-iohidqueuestop
func IOHIDQueueStop(queue IOHIDQueueRef) {
	if callErr := TryIOHIDQueueStop(queue); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDQueueUnscheduleFromRunLoop func(queue IOHIDQueueRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef)
var _iOHIDQueueUnscheduleFromRunLoopErr error

// TryIOHIDQueueUnscheduleFromRunLoop is like [IOHIDQueueUnscheduleFromRunLoop] but returns an error
// instead of panicking if IOHIDQueueUnscheduleFromRunLoop is unavailable at run time.
func TryIOHIDQueueUnscheduleFromRunLoop(queue IOHIDQueueRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _iOHIDQueueUnscheduleFromRunLoop == nil {
		return symbolCallError("IOHIDQueueUnscheduleFromRunLoop", "10.5", _iOHIDQueueUnscheduleFromRunLoopErr)
	}
	_iOHIDQueueUnscheduleFromRunLoop(queue, runLoop, runLoopMode)
	return nil
}

// IOHIDQueueUnscheduleFromRunLoop unschedules queue with run loop.
//
// It panics if IOHIDQueueUnscheduleFromRunLoop is unavailable at run time;
// use [TryIOHIDQueueUnscheduleFromRunLoop] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1545834-iohidqueueunschedulefromrunloop
func IOHIDQueueUnscheduleFromRunLoop(queue IOHIDQueueRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryIOHIDQueueUnscheduleFromRunLoop(queue, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDRegisterVirtualDisplaySymbol uintptr
var _iOHIDRegisterVirtualDisplayErr error

// TryIOHIDRegisterVirtualDisplay is like [IOHIDRegisterVirtualDisplay] but returns an error
// instead of panicking if IOHIDRegisterVirtualDisplay is unavailable at run time.
func TryIOHIDRegisterVirtualDisplay(handle uint32, display_token *uint32) (int32, error) {
	if _iOHIDRegisterVirtualDisplaySymbol == 0 {
		return 0, symbolCallError("IOHIDRegisterVirtualDisplay", "10.0", _iOHIDRegisterVirtualDisplayErr)
	}
	_r1 := appleffi.Call2(_iOHIDRegisterVirtualDisplaySymbol, uintptr(handle), uintptr(unsafe.Pointer(display_token)))
	return int32(_r1), nil
}

// IOHIDRegisterVirtualDisplay.
//
// It panics if IOHIDRegisterVirtualDisplay is unavailable at run time;
// use [TryIOHIDRegisterVirtualDisplay] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/iokit/1555416-iohidregistervirtualdisplay
func IOHIDRegisterVirtualDisplay(handle uint32, display_token *uint32) int32 {
	result, callErr := TryIOHIDRegisterVirtualDisplay(handle, display_token)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDRequestAccessSymbol uintptr
var _iOHIDRequestAccessErr error

// TryIOHIDRequestAccess is like [IOHIDRequestAccess] but returns an error
// instead of panicking if IOHIDRequestAccess is unavailable at run time.
func TryIOHIDRequestAccess(requestType IOHIDRequestType) (bool, error) {
	if _iOHIDRequestAccessSymbol == 0 {
		return false, symbolCallError("IOHIDRequestAccess", "10.15", _iOHIDRequestAccessErr)
	}
	_r1 := appleffi.Call1(_iOHIDRequestAccessSymbol, uintptr(requestType))
	return byte(_r1) != 0, nil
}

// IOHIDRequestAccess.
//
// It panics if IOHIDRequestAccess is unavailable at run time;
// use [TryIOHIDRequestAccess] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3181574-iohidrequestaccess
func IOHIDRequestAccess(requestType IOHIDRequestType) bool {
	result, callErr := TryIOHIDRequestAccess(requestType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDServiceClientConformsTo func(service IOHIDServiceClientRef, usagePage uint32, usage uint32) int32
var _iOHIDServiceClientConformsToErr error

// TryIOHIDServiceClientConformsTo is like [IOHIDServiceClientConformsTo] but returns an error
// instead of panicking if IOHIDServiceClientConformsTo is unavailable at run time.
func TryIOHIDServiceClientConformsTo(service IOHIDServiceClientRef, usagePage uint32, usage uint32) (int32, error) {
	if _iOHIDServiceClientConformsTo == nil {
		return 0, symbolCallError("IOHIDServiceClientConformsTo", "10.12", _iOHIDServiceClientConformsToErr)
	}
	return _iOHIDServiceClientConformsTo(service, usagePage, usage), nil
}

// IOHIDServiceClientConformsTo.
//
// It panics if IOHIDServiceClientConformsTo is unavailable at run time;
// use [TryIOHIDServiceClientConformsTo] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/2269428-iohidserviceclientconformsto
func IOHIDServiceClientConformsTo(service IOHIDServiceClientRef, usagePage uint32, usage uint32) int32 {
	result, callErr := TryIOHIDServiceClientConformsTo(service, usagePage, usage)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDServiceClientCopyProperty func(service IOHIDServiceClientRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef
var _iOHIDServiceClientCopyPropertyErr error

// TryIOHIDServiceClientCopyProperty is like [IOHIDServiceClientCopyProperty] but returns an error
// instead of panicking if IOHIDServiceClientCopyProperty is unavailable at run time.
func TryIOHIDServiceClientCopyProperty(service IOHIDServiceClientRef, key corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _iOHIDServiceClientCopyProperty == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOHIDServiceClientCopyProperty", "10.12", _iOHIDServiceClientCopyPropertyErr)
	}
	return _iOHIDServiceClientCopyProperty(service, key), nil
}

// IOHIDServiceClientCopyProperty.
//
// It panics if IOHIDServiceClientCopyProperty is unavailable at run time;
// use [TryIOHIDServiceClientCopyProperty] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/2269430-iohidserviceclientcopyproperty
func IOHIDServiceClientCopyProperty(service IOHIDServiceClientRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryIOHIDServiceClientCopyProperty(service, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDServiceClientGetRegistryID func(service IOHIDServiceClientRef) corefoundation.CFTypeRef
var _iOHIDServiceClientGetRegistryIDErr error

// TryIOHIDServiceClientGetRegistryID is like [IOHIDServiceClientGetRegistryID] but returns an error
// instead of panicking if IOHIDServiceClientGetRegistryID is unavailable at run time.
func TryIOHIDServiceClientGetRegistryID(service IOHIDServiceClientRef) (corefoundation.CFTypeRef, error) {
	if _iOHIDServiceClientGetRegistryID == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOHIDServiceClientGetRegistryID", "10.12", _iOHIDServiceClientGetRegistryIDErr)
	}
	return _iOHIDServiceClientGetRegistryID(service), nil
}

// IOHIDServiceClientGetRegistryID.
//
// It panics if IOHIDServiceClientGetRegistryID is unavailable at run time;
// use [TryIOHIDServiceClientGetRegistryID] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/2269426-iohidserviceclientgetregistryid
func IOHIDServiceClientGetRegistryID(service IOHIDServiceClientRef) corefoundation.CFTypeRef {
	result, callErr := TryIOHIDServiceClientGetRegistryID(service)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDServiceClientGetTypeIDSymbol uintptr
var _iOHIDServiceClientGetTypeIDErr error

// TryIOHIDServiceClientGetTypeID is like [IOHIDServiceClientGetTypeID] but returns an error
// instead of panicking if IOHIDServiceClientGetTypeID is unavailable at run time.
func TryIOHIDServiceClientGetTypeID() (uint, error) {
	if _iOHIDServiceClientGetTypeIDSymbol == 0 {
		return 0, symbolCallError("IOHIDServiceClientGetTypeID", "10.12", _iOHIDServiceClientGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_iOHIDServiceClientGetTypeIDSymbol)
	return uint(_r1), nil
}

// IOHIDServiceClientGetTypeID.
//
// It panics if IOHIDServiceClientGetTypeID is unavailable at run time;
// use [TryIOHIDServiceClientGetTypeID] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/2269431-iohidserviceclientgettypeid
func IOHIDServiceClientGetTypeID() uint {
	result, callErr := TryIOHIDServiceClientGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDServiceClientSetProperty func(service IOHIDServiceClientRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) bool
var _iOHIDServiceClientSetPropertyErr error

// TryIOHIDServiceClientSetProperty is like [IOHIDServiceClientSetProperty] but returns an error
// instead of panicking if IOHIDServiceClientSetProperty is unavailable at run time.
func TryIOHIDServiceClientSetProperty(service IOHIDServiceClientRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) (bool, error) {
	if _iOHIDServiceClientSetProperty == nil {
		return false, symbolCallError("IOHIDServiceClientSetProperty", "10.12", _iOHIDServiceClientSetPropertyErr)
	}
	return _iOHIDServiceClientSetProperty(service, key, property), nil
}

// IOHIDServiceClientSetProperty.
//
// It panics if IOHIDServiceClientSetProperty is unavailable at run time;
// use [TryIOHIDServiceClientSetProperty] to get an error instead.
//
// Introduced in macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/2269429-iohidserviceclientsetproperty
func IOHIDServiceClientSetProperty(service IOHIDServiceClientRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) bool {
	result, callErr := TryIOHIDServiceClientSetProperty(service, key, property)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDSetAccelerationWithKeySymbol uintptr
var _iOHIDSetAccelerationWithKeyErr error

// TryIOHIDSetAccelerationWithKey is like [IOHIDSetAccelerationWithKey] but returns an error
// instead of panicking if IOHIDSetAccelerationWithKey is unavailable at run time.
func TryIOHIDSetAccelerationWithKey(handle uint32, key corefoundation.CFStringRef, acceleration float64) (int32, error) {
	if _iOHIDSetAccelerationWithKeySymbol == 0 {
		return 0, symbolCallError("IOHIDSetAccelerationWithKey", "10.0", _iOHIDSetAccelerationWithKeyErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(handle)
	_args[1] = uintptr(key)
	_args[2] = uintptr(math.Float64bits(acceleration))
	_r1, _, _ := appleffi.Call(_iOHIDSetAccelerationWithKeySymbol, 3, &_args, 0x4)
	return int32(_r1), nil
}

// IOHIDSetAccelerationWithKey.
//
// It panics if IOHIDSetAccelerationWithKey is unavailable at run time;
// use [TryIOHIDSetAccelerationWithKey] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1555398-iohidsetaccelerationwithkey
func IOHIDSetAccelerationWithKey(handle uint32, key corefoundation.CFStringRef, acceleration float64) int32 {
	result, callErr := TryIOHIDSetAccelerationWithKey(handle, key, acceleration)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDSetCFTypeParameter func(handle uint32, key corefoundation.CFStringRef, parameter corefoundation.CFTypeRef) int32
var _iOHIDSetCFTypeParameterErr error

// TryIOHIDSetCFTypeParameter is like [IOHIDSetCFTypeParameter] but returns an error
// instead of panicking if IOHIDSetCFTypeParameter is unavailable at run time.
func TryIOHIDSetCFTypeParameter(handle uint32, key corefoundation.CFStringRef, parameter corefoundation.CFTypeRef) (int32, error) {
	if _iOHIDSetCFTypeParameter == nil {
		return 0, symbolCallError("IOHIDSetCFTypeParameter", "10.3", _iOHIDSetCFTypeParameterErr)
	}
	return _iOHIDSetCFTypeParameter(handle, key, parameter), nil
}

// IOHIDSetCFTypeParameter.
//
// It panics if IOHIDSetCFTypeParameter is unavailable at run time;
// use [TryIOHIDSetCFTypeParameter] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/iokit/1555395-iohidsetcftypeparameter
func IOHIDSetCFTypeParameter(handle uint32, key corefoundation.CFStringRef, parameter corefoundation.CFTypeRef) int32 {
	result, callErr := TryIOHIDSetCFTypeParameter(handle, key, parameter)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDSetCursorEnableSymbol uintptr
var _iOHIDSetCursorEnableErr error

// TryIOHIDSetCursorEnable is like [IOHIDSetCursorEnable] but returns an error
// instead of panicking if IOHIDSetCursorEnable is unavailable at run time.
func TryIOHIDSetCursorEnable(connect uint32, enable int32) (int32, error) {
	if _iOHIDSetCursorEnableSymbol == 0 {
		return 0, symbolCallError("IOHIDSetCursorEnable", "10.0", _iOHIDSetCursorEnableErr)
	}
	_r1 := appleffi.Call2(_iOHIDSetCursorEnableSymbol, uintptr(connect), uintptr(enable))
	return int32(_r1), nil
}

// IOHIDSetCursorEnable.
//
// It panics if IOHIDSetCursorEnable is unavailable at run time;
// use [TryIOHIDSetCursorEnable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/iokit/1555409-iohidsetcursorenable
func IOHIDSetCursorEnable(connect uint32, enable int32) int32 {
	result, callErr := TryIOHIDSetCursorEnable(connect, enable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDSetEventsEnableSymbol uintptr
var _iOHIDSetEventsEnableErr error

// TryIOHIDSetEventsEnable is like [IOHIDSetEventsEnable] but returns an error
// instead of panicking if IOHIDSetEventsEnable is unavailable at run time.
func TryIOHIDSetEventsEnable(connect uint32, enable int32) (int32, error) {
	if _iOHIDSetEventsEnableSymbol == 0 {
		return 0, symbolCallError("IOHIDSetEventsEnable", "10.0", _iOHIDSetEventsEnableErr)
	}
	_r1 := appleffi.Call2(_iOHIDSetEventsEnableSymbol, uintptr(connect), uintptr(enable))
	return int32(_r1), nil
}

// IOHIDSetEventsEnable.
//
// It panics if IOHIDSetEventsEnable is unavailable at run time;
// use [TryIOHIDSetEventsEnable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1555396-iohidseteventsenable
func IOHIDSetEventsEnable(connect uint32, enable int32) int32 {
	result, callErr := TryIOHIDSetEventsEnable(connect, enable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDSetModifierLockStateSymbol uintptr
var _iOHIDSetModifierLockStateErr error

// TryIOHIDSetModifierLockState is like [IOHIDSetModifierLockState] but returns an error
// instead of panicking if IOHIDSetModifierLockState is unavailable at run time.
func TryIOHIDSetModifierLockState(handle uint32, selector int32, state bool) (int32, error) {
	if _iOHIDSetModifierLockStateSymbol == 0 {
		return 0, symbolCallError("IOHIDSetModifierLockState", "10.6", _iOHIDSetModifierLockStateErr)
	}
	_r1 := appleffi.Call3(_iOHIDSetModifierLockStateSymbol, uintptr(handle), uintptr(selector), ffiBoolToUintptr(state))
	return int32(_r1), nil
}

// IOHIDSetModifierLockState.
//
// It panics if IOHIDSetModifierLockState is unavailable at run time;
// use [TryIOHIDSetModifierLockState] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1555420-iohidsetmodifierlockstate
func IOHIDSetModifierLockState(handle uint32, selector int32, state bool) int32 {
	result, callErr := TryIOHIDSetModifierLockState(handle, selector, state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDSetMouseAccelerationSymbol uintptr
var _iOHIDSetMouseAccelerationErr error

// TryIOHIDSetMouseAcceleration is like [IOHIDSetMouseAcceleration] but returns an error
// instead of panicking if IOHIDSetMouseAcceleration is unavailable at run time.
func TryIOHIDSetMouseAcceleration(handle uint32, acceleration float64) (int32, error) {
	if _iOHIDSetMouseAccelerationSymbol == 0 {
		return 0, symbolCallError("IOHIDSetMouseAcceleration", "10.0", _iOHIDSetMouseAccelerationErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(handle)
	_args[1] = uintptr(math.Float64bits(acceleration))
	_r1, _, _ := appleffi.Call(_iOHIDSetMouseAccelerationSymbol, 2, &_args, 0x2)
	return int32(_r1), nil
}

// IOHIDSetMouseAcceleration.
//
// It panics if IOHIDSetMouseAcceleration is unavailable at run time;
// use [TryIOHIDSetMouseAcceleration] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1555390-iohidsetmouseacceleration
func IOHIDSetMouseAcceleration(handle uint32, acceleration float64) int32 {
	result, callErr := TryIOHIDSetMouseAcceleration(handle, acceleration)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDSetMouseButtonModeSymbol uintptr
var _iOHIDSetMouseButtonModeErr error

// TryIOHIDSetMouseButtonMode is like [IOHIDSetMouseButtonMode] but returns an error
// instead of panicking if IOHIDSetMouseButtonMode is unavailable at run time.
func TryIOHIDSetMouseButtonMode(handle uint32, mode int32) (int32, error) {
	if _iOHIDSetMouseButtonModeSymbol == 0 {
		return 0, symbolCallError("IOHIDSetMouseButtonMode", "10.0", _iOHIDSetMouseButtonModeErr)
	}
	_r1 := appleffi.Call2(_iOHIDSetMouseButtonModeSymbol, uintptr(handle), uintptr(mode))
	return int32(_r1), nil
}

// IOHIDSetMouseButtonMode.
//
// It panics if IOHIDSetMouseButtonMode is unavailable at run time;
// use [TryIOHIDSetMouseButtonMode] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1555399-iohidsetmousebuttonmode
func IOHIDSetMouseButtonMode(handle uint32, mode int32) int32 {
	result, callErr := TryIOHIDSetMouseButtonMode(handle, mode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDSetMouseLocationSymbol uintptr
var _iOHIDSetMouseLocationErr error

// TryIOHIDSetMouseLocation is like [IOHIDSetMouseLocation] but returns an error
// instead of panicking if IOHIDSetMouseLocation is unavailable at run time.
func TryIOHIDSetMouseLocation(connect uint32, x int32, y int32) (int32, error) {
	if _iOHIDSetMouseLocationSymbol == 0 {
		return 0, symbolCallError("IOHIDSetMouseLocation", "10.0", _iOHIDSetMouseLocationErr)
	}
	_r1 := appleffi.Call3(_iOHIDSetMouseLocationSymbol, uintptr(connect), uintptr(x), uintptr(y))
	return int32(_r1), nil
}

// IOHIDSetMouseLocation.
//
// It panics if IOHIDSetMouseLocation is unavailable at run time;
// use [TryIOHIDSetMouseLocation] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/iokit/1555402-iohidsetmouselocation
func IOHIDSetMouseLocation(connect uint32, x int32, y int32) int32 {
	result, callErr := TryIOHIDSetMouseLocation(connect, x, y)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDSetParameterSymbol uintptr
var _iOHIDSetParameterErr error

// TryIOHIDSetParameter is like [IOHIDSetParameter] but returns an error
// instead of panicking if IOHIDSetParameter is unavailable at run time.
func TryIOHIDSetParameter(handle uint32, key corefoundation.CFStringRef, bytes unsafe.Pointer, size uint) (int32, error) {
	if _iOHIDSetParameterSymbol == 0 {
		return 0, symbolCallError("IOHIDSetParameter", "10.0", _iOHIDSetParameterErr)
	}
	_r1 := appleffi.Call4(_iOHIDSetParameterSymbol, uintptr(handle), uintptr(key), uintptr(bytes), uintptr(size))
	return int32(_r1), nil
}

// IOHIDSetParameter.
//
// It panics if IOHIDSetParameter is unavailable at run time;
// use [TryIOHIDSetParameter] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1555394-iohidsetparameter
func IOHIDSetParameter(handle uint32, key corefoundation.CFStringRef, bytes unsafe.Pointer, size uint) int32 {
	result, callErr := TryIOHIDSetParameter(handle, key, bytes, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDSetScrollAccelerationSymbol uintptr
var _iOHIDSetScrollAccelerationErr error

// TryIOHIDSetScrollAcceleration is like [IOHIDSetScrollAcceleration] but returns an error
// instead of panicking if IOHIDSetScrollAcceleration is unavailable at run time.
func TryIOHIDSetScrollAcceleration(handle uint32, acceleration float64) (int32, error) {
	if _iOHIDSetScrollAccelerationSymbol == 0 {
		return 0, symbolCallError("IOHIDSetScrollAcceleration", "10.0", _iOHIDSetScrollAccelerationErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(handle)
	_args[1] = uintptr(math.Float64bits(acceleration))
	_r1, _, _ := appleffi.Call(_iOHIDSetScrollAccelerationSymbol, 2, &_args, 0x2)
	return int32(_r1), nil
}

// IOHIDSetScrollAcceleration.
//
// It panics if IOHIDSetScrollAcceleration is unavailable at run time;
// use [TryIOHIDSetScrollAcceleration] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1555391-iohidsetscrollacceleration
func IOHIDSetScrollAcceleration(handle uint32, acceleration float64) int32 {
	result, callErr := TryIOHIDSetScrollAcceleration(handle, acceleration)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDSetStateForSelectorSymbol uintptr
var _iOHIDSetStateForSelectorErr error

// TryIOHIDSetStateForSelector is like [IOHIDSetStateForSelector] but returns an error
// instead of panicking if IOHIDSetStateForSelector is unavailable at run time.
func TryIOHIDSetStateForSelector(handle uint32, selector int32, state uint32) (int32, error) {
	if _iOHIDSetStateForSelectorSymbol == 0 {
		return 0, symbolCallError("IOHIDSetStateForSelector", "10.9", _iOHIDSetStateForSelectorErr)
	}
	_r1 := appleffi.Call3(_iOHIDSetStateForSelectorSymbol, uintptr(handle), uintptr(selector), uintptr(state))
	return int32(_r1), nil
}

// IOHIDSetStateForSelector.
//
// It panics if IOHIDSetStateForSelector is unavailable at run time;
// use [TryIOHIDSetStateForSelector] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/iokit/1555397-iohidsetstateforselector
func IOHIDSetStateForSelector(handle uint32, selector int32, state uint32) int32 {
	result, callErr := TryIOHIDSetStateForSelector(handle, selector, state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDSetVirtualDisplayBoundsSymbol uintptr
var _iOHIDSetVirtualDisplayBoundsErr error

// TryIOHIDSetVirtualDisplayBounds is like [IOHIDSetVirtualDisplayBounds] but returns an error
// instead of panicking if IOHIDSetVirtualDisplayBounds is unavailable at run time.
func TryIOHIDSetVirtualDisplayBounds(handle uint32, display_token uint32, bounds *IOGBounds) (int32, error) {
	if _iOHIDSetVirtualDisplayBoundsSymbol == 0 {
		return 0, symbolCallError("IOHIDSetVirtualDisplayBounds", "10.0", _iOHIDSetVirtualDisplayBoundsErr)
	}
	_r1 := appleffi.Call3(_iOHIDSetVirtualDisplayBoundsSymbol, uintptr(handle), uintptr(display_token), uintptr(unsafe.Pointer(bounds)))
	return int32(_r1), nil
}

// IOHIDSetVirtualDisplayBounds.
//
// It panics if IOHIDSetVirtualDisplayBounds is unavailable at run time;
// use [TryIOHIDSetVirtualDisplayBounds] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/iokit/1555392-iohidsetvirtualdisplaybounds
func IOHIDSetVirtualDisplayBounds(handle uint32, display_token uint32, bounds *IOGBounds) int32 {
	result, callErr := TryIOHIDSetVirtualDisplayBounds(handle, display_token, bounds)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDTransactionAddElement func(transaction IOHIDTransactionRef, element IOHIDElementRef)
var _iOHIDTransactionAddElementErr error

// TryIOHIDTransactionAddElement is like [IOHIDTransactionAddElement] but returns an error
// instead of panicking if IOHIDTransactionAddElement is unavailable at run time.
func TryIOHIDTransactionAddElement(transaction IOHIDTransactionRef, element IOHIDElementRef) error {
	if _iOHIDTransactionAddElement == nil {
		return symbolCallError("IOHIDTransactionAddElement", "10.5", _iOHIDTransactionAddElementErr)
	}
	_iOHIDTransactionAddElement(transaction, element)
	return nil
}

// IOHIDTransactionAddElement adds an element to the transaction @disussion To minimize device traffic it is important to add elements that share a common report type and report id.
//
// It panics if IOHIDTransactionAddElement is unavailable at run time;
// use [TryIOHIDTransactionAddElement] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561679-iohidtransactionaddelement
func IOHIDTransactionAddElement(transaction IOHIDTransactionRef, element IOHIDElementRef) {
	if callErr := TryIOHIDTransactionAddElement(transaction, element); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDTransactionClear func(transaction IOHIDTransactionRef)
var _iOHIDTransactionClearErr error

// TryIOHIDTransactionClear is like [IOHIDTransactionClear] but returns an error
// instead of panicking if IOHIDTransactionClear is unavailable at run time.
func TryIOHIDTransactionClear(transaction IOHIDTransactionRef) error {
	if _iOHIDTransactionClear == nil {
		return symbolCallError("IOHIDTransactionClear", "10.5", _iOHIDTransactionClearErr)
	}
	_iOHIDTransactionClear(transaction)
	return nil
}

// IOHIDTransactionClear clears element transaction values.
//
// It panics if IOHIDTransactionClear is unavailable at run time;
// use [TryIOHIDTransactionClear] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561687-iohidtransactionclear
func IOHIDTransactionClear(transaction IOHIDTransactionRef) {
	if callErr := TryIOHIDTransactionClear(transaction); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDTransactionCommit func(transaction IOHIDTransactionRef) kernel.IOReturn
var _iOHIDTransactionCommitErr error

// TryIOHIDTransactionCommit is like [IOHIDTransactionCommit] but returns an error
// instead of panicking if IOHIDTransactionCommit is unavailable at run time.
func TryIOHIDTransactionCommit(transaction IOHIDTransactionRef) (kernel.IOReturn, error) {
	if _iOHIDTransactionCommit == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDTransactionCommit", "10.5", _iOHIDTransactionCommitErr)
	}
	return _iOHIDTransactionCommit(transaction), nil
}

// IOHIDTransactionCommit synchronously commits element transaction to the device.
//
// It panics if IOHIDTransactionCommit is unavailable at run time;
// use [TryIOHIDTransactionCommit] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561681-iohidtransactioncommit
func IOHIDTransactionCommit(transaction IOHIDTransactionRef) kernel.IOReturn {
	result, callErr := TryIOHIDTransactionCommit(transaction)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDTransactionCommitWithCallback func(transaction IOHIDTransactionRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn
var _iOHIDTransactionCommitWithCallbackErr error

// TryIOHIDTransactionCommitWithCallback is like [IOHIDTransactionCommitWithCallback] but returns an error
// instead of panicking if IOHIDTransactionCommitWithCallback is unavailable at run time.
func TryIOHIDTransactionCommitWithCallback(transaction IOHIDTransactionRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) (kernel.IOReturn, error) {
	if _iOHIDTransactionCommitWithCallback == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDTransactionCommitWithCallback", "10.5", _iOHIDTransactionCommitWithCallbackErr)
	}
	return _iOHIDTransactionCommitWithCallback(transaction, timeout, callback, context), nil
}

// IOHIDTransactionCommitWithCallback commits element transaction to the device.
//
// It panics if IOHIDTransactionCommitWithCallback is unavailable at run time;
// use [TryIOHIDTransactionCommitWithCallback] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561677-iohidtransactioncommitwithcallba
func IOHIDTransactionCommitWithCallback(transaction IOHIDTransactionRef, timeout corefoundation.CFTimeInterval, callback unsafe.Pointer, context unsafe.Pointer) kernel.IOReturn {
	result, callErr := TryIOHIDTransactionCommitWithCallback(transaction, timeout, callback, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDTransactionContainsElement func(transaction IOHIDTransactionRef, element IOHIDElementRef) bool
var _iOHIDTransactionContainsElementErr error

// TryIOHIDTransactionContainsElement is like [IOHIDTransactionContainsElement] but returns an error
// instead of panicking if IOHIDTransactionContainsElement is unavailable at run time.
func TryIOHIDTransactionContainsElement(transaction IOHIDTransactionRef, element IOHIDElementRef) (bool, error) {
	if _iOHIDTransactionContainsElement == nil {
		return false, symbolCallError("IOHIDTransactionContainsElement", "10.5", _iOHIDTransactionContainsElementErr)
	}
	return _iOHIDTransactionContainsElement(transaction, element), nil
}

// IOHIDTransactionContainsElement queries the transaction to determine if elemement has been added.
//
// It panics if IOHIDTransactionContainsElement is unavailable at run time;
// use [TryIOHIDTransactionContainsElement] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561680-iohidtransactioncontainselement
func IOHIDTransactionContainsElement(transaction IOHIDTransactionRef, element IOHIDElementRef) bool {
	result, callErr := TryIOHIDTransactionContainsElement(transaction, element)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDTransactionCreate func(allocator corefoundation.CFAllocatorRef, device IOHIDDeviceRef, direction IOHIDTransactionDirectionType, options uint32) IOHIDTransactionRef
var _iOHIDTransactionCreateErr error

// TryIOHIDTransactionCreate is like [IOHIDTransactionCreate] but returns an error
// instead of panicking if IOHIDTransactionCreate is unavailable at run time.
func TryIOHIDTransactionCreate(allocator corefoundation.CFAllocatorRef, device IOHIDDeviceRef, direction IOHIDTransactionDirectionType, options uint32) (IOHIDTransactionRef, error) {
	if _iOHIDTransactionCreate == nil {
		return *new(IOHIDTransactionRef), symbolCallError("IOHIDTransactionCreate", "10.5", _iOHIDTransactionCreateErr)
	}
	return _iOHIDTransactionCreate(allocator, device, direction, options), nil
}

// IOHIDTransactionCreate creates an IOHIDTransaction object for the specified device.
//
// It panics if IOHIDTransactionCreate is unavailable at run time;
// use [TryIOHIDTransactionCreate] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561689-iohidtransactioncreate
func IOHIDTransactionCreate(allocator corefoundation.CFAllocatorRef, device IOHIDDeviceRef, direction IOHIDTransactionDirectionType, options uint32) IOHIDTransactionRef {
	result, callErr := TryIOHIDTransactionCreate(allocator, device, direction, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDTransactionGetDevice func(transaction IOHIDTransactionRef) IOHIDDeviceRef
var _iOHIDTransactionGetDeviceErr error

// TryIOHIDTransactionGetDevice is like [IOHIDTransactionGetDevice] but returns an error
// instead of panicking if IOHIDTransactionGetDevice is unavailable at run time.
func TryIOHIDTransactionGetDevice(transaction IOHIDTransactionRef) (IOHIDDeviceRef, error) {
	if _iOHIDTransactionGetDevice == nil {
		return *new(IOHIDDeviceRef), symbolCallError("IOHIDTransactionGetDevice", "10.5", _iOHIDTransactionGetDeviceErr)
	}
	return _iOHIDTransactionGetDevice(transaction), nil
}

// IOHIDTransactionGetDevice obtain the device associated with the transaction.
//
// It panics if IOHIDTransactionGetDevice is unavailable at run time;
// use [TryIOHIDTransactionGetDevice] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561685-iohidtransactiongetdevice
func IOHIDTransactionGetDevice(transaction IOHIDTransactionRef) IOHIDDeviceRef {
	result, callErr := TryIOHIDTransactionGetDevice(transaction)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDTransactionGetDirection func(transaction IOHIDTransactionRef) IOHIDTransactionDirectionType
var _iOHIDTransactionGetDirectionErr error

// TryIOHIDTransactionGetDirection is like [IOHIDTransactionGetDirection] but returns an error
// instead of panicking if IOHIDTransactionGetDirection is unavailable at run time.
func TryIOHIDTransactionGetDirection(transaction IOHIDTransactionRef) (IOHIDTransactionDirectionType, error) {
	if _iOHIDTransactionGetDirection == nil {
		return *new(IOHIDTransactionDirectionType), symbolCallError("IOHIDTransactionGetDirection", "10.5", _iOHIDTransactionGetDirectionErr)
	}
	return _iOHIDTransactionGetDirection(transaction), nil
}

// IOHIDTransactionGetDirection obtain the direction of the transaction.
//
// It panics if IOHIDTransactionGetDirection is unavailable at run time;
// use [TryIOHIDTransactionGetDirection] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561674-iohidtransactiongetdirection
func IOHIDTransactionGetDirection(transaction IOHIDTransactionRef) IOHIDTransactionDirectionType {
	result, callErr := TryIOHIDTransactionGetDirection(transaction)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDTransactionGetTypeIDSymbol uintptr
var _iOHIDTransactionGetTypeIDErr error

// TryIOHIDTransactionGetTypeID is like [IOHIDTransactionGetTypeID] but returns an error
// instead of panicking if IOHIDTransactionGetTypeID is unavailable at run time.
func TryIOHIDTransactionGetTypeID() (uint, error) {
	if _iOHIDTransactionGetTypeIDSymbol == 0 {
		return 0, symbolCallError("IOHIDTransactionGetTypeID", "10.5", _iOHIDTransactionGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_iOHIDTransactionGetTypeIDSymbol)
	return uint(_r1), nil
}

// IOHIDTransactionGetTypeID returns the type identifier of all IOHIDTransaction instances.
//
// It panics if IOHIDTransactionGetTypeID is unavailable at run time;
// use [TryIOHIDTransactionGetTypeID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561678-iohidtransactiongettypeid
func IOHIDTransactionGetTypeID() uint {
	result, callErr := TryIOHIDTransactionGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDTransactionGetValue func(transaction IOHIDTransactionRef, element IOHIDElementRef, options uint32) IOHIDValueRef
var _iOHIDTransactionGetValueErr error

// TryIOHIDTransactionGetValue is like [IOHIDTransactionGetValue] but returns an error
// instead of panicking if IOHIDTransactionGetValue is unavailable at run time.
func TryIOHIDTransactionGetValue(transaction IOHIDTransactionRef, element IOHIDElementRef, options uint32) (IOHIDValueRef, error) {
	if _iOHIDTransactionGetValue == nil {
		return *new(IOHIDValueRef), symbolCallError("IOHIDTransactionGetValue", "10.5", _iOHIDTransactionGetValueErr)
	}
	return _iOHIDTransactionGetValue(transaction, element, options), nil
}

// IOHIDTransactionGetValue obtains the value for a transaction element.
//
// It panics if IOHIDTransactionGetValue is unavailable at run time;
// use [TryIOHIDTransactionGetValue] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561683-iohidtransactiongetvalue
func IOHIDTransactionGetValue(transaction IOHIDTransactionRef, element IOHIDElementRef, options uint32) IOHIDValueRef {
	result, callErr := TryIOHIDTransactionGetValue(transaction, element, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDTransactionRemoveElement func(transaction IOHIDTransactionRef, element IOHIDElementRef)
var _iOHIDTransactionRemoveElementErr error

// TryIOHIDTransactionRemoveElement is like [IOHIDTransactionRemoveElement] but returns an error
// instead of panicking if IOHIDTransactionRemoveElement is unavailable at run time.
func TryIOHIDTransactionRemoveElement(transaction IOHIDTransactionRef, element IOHIDElementRef) error {
	if _iOHIDTransactionRemoveElement == nil {
		return symbolCallError("IOHIDTransactionRemoveElement", "10.5", _iOHIDTransactionRemoveElementErr)
	}
	_iOHIDTransactionRemoveElement(transaction, element)
	return nil
}

// IOHIDTransactionRemoveElement removes an element to the transaction
//
// It panics if IOHIDTransactionRemoveElement is unavailable at run time;
// use [TryIOHIDTransactionRemoveElement] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561686-iohidtransactionremoveelement
func IOHIDTransactionRemoveElement(transaction IOHIDTransactionRef, element IOHIDElementRef) {
	if callErr := TryIOHIDTransactionRemoveElement(transaction, element); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDTransactionScheduleWithRunLoop func(transaction IOHIDTransactionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef)
var _iOHIDTransactionScheduleWithRunLoopErr error

// TryIOHIDTransactionScheduleWithRunLoop is like [IOHIDTransactionScheduleWithRunLoop] but returns an error
// instead of panicking if IOHIDTransactionScheduleWithRunLoop is unavailable at run time.
func TryIOHIDTransactionScheduleWithRunLoop(transaction IOHIDTransactionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _iOHIDTransactionScheduleWithRunLoop == nil {
		return symbolCallError("IOHIDTransactionScheduleWithRunLoop", "10.5", _iOHIDTransactionScheduleWithRunLoopErr)
	}
	_iOHIDTransactionScheduleWithRunLoop(transaction, runLoop, runLoopMode)
	return nil
}

// IOHIDTransactionScheduleWithRunLoop schedules transaction with run loop.
//
// It panics if IOHIDTransactionScheduleWithRunLoop is unavailable at run time;
// use [TryIOHIDTransactionScheduleWithRunLoop] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561675-iohidtransactionschedulewithrunl
func IOHIDTransactionScheduleWithRunLoop(transaction IOHIDTransactionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryIOHIDTransactionScheduleWithRunLoop(transaction, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDTransactionSetDirection func(transaction IOHIDTransactionRef, direction IOHIDTransactionDirectionType)
var _iOHIDTransactionSetDirectionErr error

// TryIOHIDTransactionSetDirection is like [IOHIDTransactionSetDirection] but returns an error
// instead of panicking if IOHIDTransactionSetDirection is unavailable at run time.
func TryIOHIDTransactionSetDirection(transaction IOHIDTransactionRef, direction IOHIDTransactionDirectionType) error {
	if _iOHIDTransactionSetDirection == nil {
		return symbolCallError("IOHIDTransactionSetDirection", "10.5", _iOHIDTransactionSetDirectionErr)
	}
	_iOHIDTransactionSetDirection(transaction, direction)
	return nil
}

// IOHIDTransactionSetDirection sets the direction of the transaction @disussion This method is useful for manipulating bi-direction (feature) elements such that you can set or get element values without creating an additional transaction object.
//
// It panics if IOHIDTransactionSetDirection is unavailable at run time;
// use [TryIOHIDTransactionSetDirection] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561688-iohidtransactionsetdirection
func IOHIDTransactionSetDirection(transaction IOHIDTransactionRef, direction IOHIDTransactionDirectionType) {
	if callErr := TryIOHIDTransactionSetDirection(transaction, direction); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDTransactionSetValue func(transaction IOHIDTransactionRef, element IOHIDElementRef, value IOHIDValueRef, options uint32)
var _iOHIDTransactionSetValueErr error

// TryIOHIDTransactionSetValue is like [IOHIDTransactionSetValue] but returns an error
// instead of panicking if IOHIDTransactionSetValue is unavailable at run time.
func TryIOHIDTransactionSetValue(transaction IOHIDTransactionRef, element IOHIDElementRef, value IOHIDValueRef, options uint32) error {
	if _iOHIDTransactionSetValue == nil {
		return symbolCallError("IOHIDTransactionSetValue", "10.5", _iOHIDTransactionSetValueErr)
	}
	_iOHIDTransactionSetValue(transaction, element, value, options)
	return nil
}

// IOHIDTransactionSetValue sets the value for a transaction element.
//
// It panics if IOHIDTransactionSetValue is unavailable at run time;
// use [TryIOHIDTransactionSetValue] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561676-iohidtransactionsetvalue
func IOHIDTransactionSetValue(transaction IOHIDTransactionRef, element IOHIDElementRef, value IOHIDValueRef, options uint32) {
	if callErr := TryIOHIDTransactionSetValue(transaction, element, value, options); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDTransactionUnscheduleFromRunLoop func(transaction IOHIDTransactionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef)
var _iOHIDTransactionUnscheduleFromRunLoopErr error

// TryIOHIDTransactionUnscheduleFromRunLoop is like [IOHIDTransactionUnscheduleFromRunLoop] but returns an error
// instead of panicking if IOHIDTransactionUnscheduleFromRunLoop is unavailable at run time.
func TryIOHIDTransactionUnscheduleFromRunLoop(transaction IOHIDTransactionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) error {
	if _iOHIDTransactionUnscheduleFromRunLoop == nil {
		return symbolCallError("IOHIDTransactionUnscheduleFromRunLoop", "10.5", _iOHIDTransactionUnscheduleFromRunLoopErr)
	}
	_iOHIDTransactionUnscheduleFromRunLoop(transaction, runLoop, runLoopMode)
	return nil
}

// IOHIDTransactionUnscheduleFromRunLoop unschedules transaction with run loop.
//
// It panics if IOHIDTransactionUnscheduleFromRunLoop is unavailable at run time;
// use [TryIOHIDTransactionUnscheduleFromRunLoop] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1561682-iohidtransactionunschedulefromru
func IOHIDTransactionUnscheduleFromRunLoop(transaction IOHIDTransactionRef, runLoop corefoundation.CFRunLoopRef, runLoopMode corefoundation.CFStringRef) {
	if callErr := TryIOHIDTransactionUnscheduleFromRunLoop(transaction, runLoop, runLoopMode); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDUnregisterVirtualDisplaySymbol uintptr
var _iOHIDUnregisterVirtualDisplayErr error

// TryIOHIDUnregisterVirtualDisplay is like [IOHIDUnregisterVirtualDisplay] but returns an error
// instead of panicking if IOHIDUnregisterVirtualDisplay is unavailable at run time.
func TryIOHIDUnregisterVirtualDisplay(handle uint32, display_token uint32) (int32, error) {
	if _iOHIDUnregisterVirtualDisplaySymbol == 0 {
		return 0, symbolCallError("IOHIDUnregisterVirtualDisplay", "10.0", _iOHIDUnregisterVirtualDisplayErr)
	}
	_r1 := appleffi.Call2(_iOHIDUnregisterVirtualDisplaySymbol, uintptr(handle), uintptr(display_token))
	return int32(_r1), nil
}

// IOHIDUnregisterVirtualDisplay.
//
// It panics if IOHIDUnregisterVirtualDisplay is unavailable at run time;
// use [TryIOHIDUnregisterVirtualDisplay] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/iokit/1555410-iohidunregistervirtualdisplay
func IOHIDUnregisterVirtualDisplay(handle uint32, display_token uint32) int32 {
	result, callErr := TryIOHIDUnregisterVirtualDisplay(handle, display_token)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDUserDeviceActivate func(device IOHIDUserDeviceRef)
var _iOHIDUserDeviceActivateErr error

// TryIOHIDUserDeviceActivate is like [IOHIDUserDeviceActivate] but returns an error
// instead of panicking if IOHIDUserDeviceActivate is unavailable at run time.
func TryIOHIDUserDeviceActivate(device IOHIDUserDeviceRef) error {
	if _iOHIDUserDeviceActivate == nil {
		return symbolCallError("IOHIDUserDeviceActivate", "10.15", _iOHIDUserDeviceActivateErr)
	}
	_iOHIDUserDeviceActivate(device)
	return nil
}

// IOHIDUserDeviceActivate.
//
// It panics if IOHIDUserDeviceActivate is unavailable at run time;
// use [TryIOHIDUserDeviceActivate] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3334949-iohiduserdeviceactivate
func IOHIDUserDeviceActivate(device IOHIDUserDeviceRef) {
	if callErr := TryIOHIDUserDeviceActivate(device); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDUserDeviceCancel func(device IOHIDUserDeviceRef)
var _iOHIDUserDeviceCancelErr error

// TryIOHIDUserDeviceCancel is like [IOHIDUserDeviceCancel] but returns an error
// instead of panicking if IOHIDUserDeviceCancel is unavailable at run time.
func TryIOHIDUserDeviceCancel(device IOHIDUserDeviceRef) error {
	if _iOHIDUserDeviceCancel == nil {
		return symbolCallError("IOHIDUserDeviceCancel", "10.15", _iOHIDUserDeviceCancelErr)
	}
	_iOHIDUserDeviceCancel(device)
	return nil
}

// IOHIDUserDeviceCancel.
//
// It panics if IOHIDUserDeviceCancel is unavailable at run time;
// use [TryIOHIDUserDeviceCancel] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3334950-iohiduserdevicecancel
func IOHIDUserDeviceCancel(device IOHIDUserDeviceRef) {
	if callErr := TryIOHIDUserDeviceCancel(device); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDUserDeviceCopyProperty func(device IOHIDUserDeviceRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef
var _iOHIDUserDeviceCopyPropertyErr error

// TryIOHIDUserDeviceCopyProperty is like [IOHIDUserDeviceCopyProperty] but returns an error
// instead of panicking if IOHIDUserDeviceCopyProperty is unavailable at run time.
func TryIOHIDUserDeviceCopyProperty(device IOHIDUserDeviceRef, key corefoundation.CFStringRef) (corefoundation.CFTypeRef, error) {
	if _iOHIDUserDeviceCopyProperty == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOHIDUserDeviceCopyProperty", "10.15", _iOHIDUserDeviceCopyPropertyErr)
	}
	return _iOHIDUserDeviceCopyProperty(device, key), nil
}

// IOHIDUserDeviceCopyProperty.
//
// It panics if IOHIDUserDeviceCopyProperty is unavailable at run time;
// use [TryIOHIDUserDeviceCopyProperty] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3334951-iohiduserdevicecopyproperty
func IOHIDUserDeviceCopyProperty(device IOHIDUserDeviceRef, key corefoundation.CFStringRef) corefoundation.CFTypeRef {
	result, callErr := TryIOHIDUserDeviceCopyProperty(device, key)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDUserDeviceCreateWithProperties func(allocator corefoundation.CFAllocatorRef, properties corefoundation.CFDictionaryRef, options uint32) IOHIDUserDeviceRef
var _iOHIDUserDeviceCreateWithPropertiesErr error

// TryIOHIDUserDeviceCreateWithProperties is like [IOHIDUserDeviceCreateWithProperties] but returns an error
// instead of panicking if IOHIDUserDeviceCreateWithProperties is unavailable at run time.
func TryIOHIDUserDeviceCreateWithProperties(allocator corefoundation.CFAllocatorRef, properties corefoundation.CFDictionaryRef, options uint32) (IOHIDUserDeviceRef, error) {
	if _iOHIDUserDeviceCreateWithProperties == nil {
		return *new(IOHIDUserDeviceRef), symbolCallError("IOHIDUserDeviceCreateWithProperties", "10.15", _iOHIDUserDeviceCreateWithPropertiesErr)
	}
	return _iOHIDUserDeviceCreateWithProperties(allocator, properties, options), nil
}

// IOHIDUserDeviceCreateWithProperties.
//
// It panics if IOHIDUserDeviceCreateWithProperties is unavailable at run time;
// use [TryIOHIDUserDeviceCreateWithProperties] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3334952-iohiduserdevicecreatewithpropert
func IOHIDUserDeviceCreateWithProperties(allocator corefoundation.CFAllocatorRef, properties corefoundation.CFDictionaryRef, options uint32) IOHIDUserDeviceRef {
	result, callErr := TryIOHIDUserDeviceCreateWithProperties(allocator, properties, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDUserDeviceGetTypeIDSymbol uintptr
var _iOHIDUserDeviceGetTypeIDErr error

// TryIOHIDUserDeviceGetTypeID is like [IOHIDUserDeviceGetTypeID] but returns an error
// instead of panicking if IOHIDUserDeviceGetTypeID is unavailable at run time.
func TryIOHIDUserDeviceGetTypeID() (uint, error) {
	if _iOHIDUserDeviceGetTypeIDSymbol == 0 {
		return 0, symbolCallError("IOHIDUserDeviceGetTypeID", "10.15", _iOHIDUserDeviceGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_iOHIDUserDeviceGetTypeIDSymbol)
	return uint(_r1), nil
}

// IOHIDUserDeviceGetTypeID.
//
// It panics if IOHIDUserDeviceGetTypeID is unavailable at run time;
// use [TryIOHIDUserDeviceGetTypeID] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3334954-iohiduserdevicegettypeid
func IOHIDUserDeviceGetTypeID() uint {
	result, callErr := TryIOHIDUserDeviceGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDUserDeviceHandleReportWithTimeStamp func(device IOHIDUserDeviceRef, timestamp uint64, report *byte, reportLength corefoundation.CFIndex) kernel.IOReturn
var _iOHIDUserDeviceHandleReportWithTimeStampErr error

// TryIOHIDUserDeviceHandleReportWithTimeStamp is like [IOHIDUserDeviceHandleReportWithTimeStamp] but returns an error
// instead of panicking if IOHIDUserDeviceHandleReportWithTimeStamp is unavailable at run time.
func TryIOHIDUserDeviceHandleReportWithTimeStamp(device IOHIDUserDeviceRef, timestamp uint64, report []byte, reportLength corefoundation.CFIndex) (kernel.IOReturn, error) {
	if _iOHIDUserDeviceHandleReportWithTimeStamp == nil {
		return *new(kernel.IOReturn), symbolCallError("IOHIDUserDeviceHandleReportWithTimeStamp", "10.15", _iOHIDUserDeviceHandleReportWithTimeStampErr)
	}
	return _iOHIDUserDeviceHandleReportWithTimeStamp(device, timestamp, unsafe.SliceData(report), reportLength), nil
}

// IOHIDUserDeviceHandleReportWithTimeStamp.
//
// It panics if IOHIDUserDeviceHandleReportWithTimeStamp is unavailable at run time;
// use [TryIOHIDUserDeviceHandleReportWithTimeStamp] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3334955-iohiduserdevicehandlereportwitht
func IOHIDUserDeviceHandleReportWithTimeStamp(device IOHIDUserDeviceRef, timestamp uint64, report []byte, reportLength corefoundation.CFIndex) kernel.IOReturn {
	result, callErr := TryIOHIDUserDeviceHandleReportWithTimeStamp(device, timestamp, report, reportLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDUserDeviceRegisterGetReportBlock func(device IOHIDUserDeviceRef, block unsafe.Pointer)
var _iOHIDUserDeviceRegisterGetReportBlockErr error

// TryIOHIDUserDeviceRegisterGetReportBlock is like [IOHIDUserDeviceRegisterGetReportBlock] but returns an error
// instead of panicking if IOHIDUserDeviceRegisterGetReportBlock is unavailable at run time.
func TryIOHIDUserDeviceRegisterGetReportBlock(device IOHIDUserDeviceRef, block IOHIDUserDeviceGetReportBlock) error {
	if _iOHIDUserDeviceRegisterGetReportBlock == nil {
		return symbolCallError("IOHIDUserDeviceRegisterGetReportBlock", "10.15", _iOHIDUserDeviceRegisterGetReportBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 IOHIDReportType, blockArg1 uint32, blockArg2 *uint8, blockArg3 unsafe.Pointer) int32 {
		return block(blockArg0, blockArg1, blockArg2, (*corefoundation.CFIndex)(blockArg3))
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	_iOHIDUserDeviceRegisterGetReportBlock(device, _block0)
	return nil
}

// IOHIDUserDeviceRegisterGetReportBlock.
//
// It panics if IOHIDUserDeviceRegisterGetReportBlock is unavailable at run time;
// use [TryIOHIDUserDeviceRegisterGetReportBlock] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3334959-iohiduserdeviceregistergetreport
func IOHIDUserDeviceRegisterGetReportBlock(device IOHIDUserDeviceRef, block IOHIDUserDeviceGetReportBlock) {
	if callErr := TryIOHIDUserDeviceRegisterGetReportBlock(device, block); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDUserDeviceRegisterSetReportBlock func(device IOHIDUserDeviceRef, block unsafe.Pointer)
var _iOHIDUserDeviceRegisterSetReportBlockErr error

// TryIOHIDUserDeviceRegisterSetReportBlock is like [IOHIDUserDeviceRegisterSetReportBlock] but returns an error
// instead of panicking if IOHIDUserDeviceRegisterSetReportBlock is unavailable at run time.
func TryIOHIDUserDeviceRegisterSetReportBlock(device IOHIDUserDeviceRef, block IOHIDUserDeviceSetReportBlock) error {
	if _iOHIDUserDeviceRegisterSetReportBlock == nil {
		return symbolCallError("IOHIDUserDeviceRegisterSetReportBlock", "10.15", _iOHIDUserDeviceRegisterSetReportBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 IOHIDReportType, blockArg1 uint32, blockArg2 *uint8, blockArg3 corefoundation.CFIndex) int32 {
		return block(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	_iOHIDUserDeviceRegisterSetReportBlock(device, _block0)
	return nil
}

// IOHIDUserDeviceRegisterSetReportBlock.
//
// It panics if IOHIDUserDeviceRegisterSetReportBlock is unavailable at run time;
// use [TryIOHIDUserDeviceRegisterSetReportBlock] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3334960-iohiduserdeviceregistersetreport
func IOHIDUserDeviceRegisterSetReportBlock(device IOHIDUserDeviceRef, block IOHIDUserDeviceSetReportBlock) {
	if callErr := TryIOHIDUserDeviceRegisterSetReportBlock(device, block); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDUserDeviceSetCancelHandler func(device IOHIDUserDeviceRef, handler unsafe.Pointer)
var _iOHIDUserDeviceSetCancelHandlerErr error

// TryIOHIDUserDeviceSetCancelHandler is like [IOHIDUserDeviceSetCancelHandler] but returns an error
// instead of panicking if IOHIDUserDeviceSetCancelHandler is unavailable at run time.
func TryIOHIDUserDeviceSetCancelHandler(device IOHIDUserDeviceRef, handler unsafe.Pointer) error {
	if _iOHIDUserDeviceSetCancelHandler == nil {
		return symbolCallError("IOHIDUserDeviceSetCancelHandler", "10.15", _iOHIDUserDeviceSetCancelHandlerErr)
	}
	_iOHIDUserDeviceSetCancelHandler(device, handler)
	return nil
}

// IOHIDUserDeviceSetCancelHandler.
//
// It panics if IOHIDUserDeviceSetCancelHandler is unavailable at run time;
// use [TryIOHIDUserDeviceSetCancelHandler] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3334961-iohiduserdevicesetcancelhandler
func IOHIDUserDeviceSetCancelHandler(device IOHIDUserDeviceRef, handler unsafe.Pointer) {
	if callErr := TryIOHIDUserDeviceSetCancelHandler(device, handler); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDUserDeviceSetDispatchQueue func(device IOHIDUserDeviceRef, queue uintptr)
var _iOHIDUserDeviceSetDispatchQueueErr error

// TryIOHIDUserDeviceSetDispatchQueue is like [IOHIDUserDeviceSetDispatchQueue] but returns an error
// instead of panicking if IOHIDUserDeviceSetDispatchQueue is unavailable at run time.
func TryIOHIDUserDeviceSetDispatchQueue(device IOHIDUserDeviceRef, queue dispatch.Queue) error {
	if _iOHIDUserDeviceSetDispatchQueue == nil {
		return symbolCallError("IOHIDUserDeviceSetDispatchQueue", "10.15", _iOHIDUserDeviceSetDispatchQueueErr)
	}
	_iOHIDUserDeviceSetDispatchQueue(device, uintptr(queue.Handle()))
	return nil
}

// IOHIDUserDeviceSetDispatchQueue.
//
// It panics if IOHIDUserDeviceSetDispatchQueue is unavailable at run time;
// use [TryIOHIDUserDeviceSetDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3334962-iohiduserdevicesetdispatchqueue
func IOHIDUserDeviceSetDispatchQueue(device IOHIDUserDeviceRef, queue dispatch.Queue) {
	if callErr := TryIOHIDUserDeviceSetDispatchQueue(device, queue); callErr != nil {
		panic(callErr)
	}
}

var _iOHIDUserDeviceSetProperty func(device IOHIDUserDeviceRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) bool
var _iOHIDUserDeviceSetPropertyErr error

// TryIOHIDUserDeviceSetProperty is like [IOHIDUserDeviceSetProperty] but returns an error
// instead of panicking if IOHIDUserDeviceSetProperty is unavailable at run time.
func TryIOHIDUserDeviceSetProperty(device IOHIDUserDeviceRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) (bool, error) {
	if _iOHIDUserDeviceSetProperty == nil {
		return false, symbolCallError("IOHIDUserDeviceSetProperty", "10.15", _iOHIDUserDeviceSetPropertyErr)
	}
	return _iOHIDUserDeviceSetProperty(device, key, property), nil
}

// IOHIDUserDeviceSetProperty.
//
// It panics if IOHIDUserDeviceSetProperty is unavailable at run time;
// use [TryIOHIDUserDeviceSetProperty] to get an error instead.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/iokit/3334963-iohiduserdevicesetproperty
func IOHIDUserDeviceSetProperty(device IOHIDUserDeviceRef, key corefoundation.CFStringRef, property corefoundation.CFTypeRef) bool {
	result, callErr := TryIOHIDUserDeviceSetProperty(device, key, property)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDValueCreateWithBytes func(allocator corefoundation.CFAllocatorRef, element IOHIDElementRef, timeStamp uint64, bytes *byte, length corefoundation.CFIndex) IOHIDValueRef
var _iOHIDValueCreateWithBytesErr error

// TryIOHIDValueCreateWithBytes is like [IOHIDValueCreateWithBytes] but returns an error
// instead of panicking if IOHIDValueCreateWithBytes is unavailable at run time.
func TryIOHIDValueCreateWithBytes(allocator corefoundation.CFAllocatorRef, element IOHIDElementRef, timeStamp uint64, bytes []byte, length corefoundation.CFIndex) (IOHIDValueRef, error) {
	if _iOHIDValueCreateWithBytes == nil {
		return *new(IOHIDValueRef), symbolCallError("IOHIDValueCreateWithBytes", "10.5", _iOHIDValueCreateWithBytesErr)
	}
	return _iOHIDValueCreateWithBytes(allocator, element, timeStamp, unsafe.SliceData(bytes), length), nil
}

// IOHIDValueCreateWithBytes creates a new element value using byte data.
//
// It panics if IOHIDValueCreateWithBytes is unavailable at run time;
// use [TryIOHIDValueCreateWithBytes] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1433290-iohidvaluecreatewithbytes
func IOHIDValueCreateWithBytes(allocator corefoundation.CFAllocatorRef, element IOHIDElementRef, timeStamp uint64, bytes []byte, length corefoundation.CFIndex) IOHIDValueRef {
	result, callErr := TryIOHIDValueCreateWithBytes(allocator, element, timeStamp, bytes, length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDValueCreateWithBytesNoCopy func(allocator corefoundation.CFAllocatorRef, element IOHIDElementRef, timeStamp uint64, bytes *byte, length corefoundation.CFIndex) IOHIDValueRef
var _iOHIDValueCreateWithBytesNoCopyErr error

// TryIOHIDValueCreateWithBytesNoCopy is like [IOHIDValueCreateWithBytesNoCopy] but returns an error
// instead of panicking if IOHIDValueCreateWithBytesNoCopy is unavailable at run time.
func TryIOHIDValueCreateWithBytesNoCopy(allocator corefoundation.CFAllocatorRef, element IOHIDElementRef, timeStamp uint64, bytes []byte, length corefoundation.CFIndex) (IOHIDValueRef, error) {
	if _iOHIDValueCreateWithBytesNoCopy == nil {
		return *new(IOHIDValueRef), symbolCallError("IOHIDValueCreateWithBytesNoCopy", "10.5", _iOHIDValueCreateWithBytesNoCopyErr)
	}
	return _iOHIDValueCreateWithBytesNoCopy(allocator, element, timeStamp, unsafe.SliceData(bytes), length), nil
}

// IOHIDValueCreateWithBytesNoCopy creates a new element value using byte data without performing a copy.
//
// It panics if IOHIDValueCreateWithBytesNoCopy is unavailable at run time;
// use [TryIOHIDValueCreateWithBytesNoCopy] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1433287-iohidvaluecreatewithbytesnocopy
func IOHIDValueCreateWithBytesNoCopy(allocator corefoundation.CFAllocatorRef, element IOHIDElementRef, timeStamp uint64, bytes []byte, length corefoundation.CFIndex) IOHIDValueRef {
	result, callErr := TryIOHIDValueCreateWithBytesNoCopy(allocator, element, timeStamp, bytes, length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDValueCreateWithIntegerValue func(allocator corefoundation.CFAllocatorRef, element IOHIDElementRef, timeStamp uint64, value corefoundation.CFIndex) IOHIDValueRef
var _iOHIDValueCreateWithIntegerValueErr error

// TryIOHIDValueCreateWithIntegerValue is like [IOHIDValueCreateWithIntegerValue] but returns an error
// instead of panicking if IOHIDValueCreateWithIntegerValue is unavailable at run time.
func TryIOHIDValueCreateWithIntegerValue(allocator corefoundation.CFAllocatorRef, element IOHIDElementRef, timeStamp uint64, value corefoundation.CFIndex) (IOHIDValueRef, error) {
	if _iOHIDValueCreateWithIntegerValue == nil {
		return *new(IOHIDValueRef), symbolCallError("IOHIDValueCreateWithIntegerValue", "10.5", _iOHIDValueCreateWithIntegerValueErr)
	}
	return _iOHIDValueCreateWithIntegerValue(allocator, element, timeStamp, value), nil
}

// IOHIDValueCreateWithIntegerValue creates a new element value using an integer value.
//
// It panics if IOHIDValueCreateWithIntegerValue is unavailable at run time;
// use [TryIOHIDValueCreateWithIntegerValue] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1433294-iohidvaluecreatewithintegervalue
func IOHIDValueCreateWithIntegerValue(allocator corefoundation.CFAllocatorRef, element IOHIDElementRef, timeStamp uint64, value corefoundation.CFIndex) IOHIDValueRef {
	result, callErr := TryIOHIDValueCreateWithIntegerValue(allocator, element, timeStamp, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDValueGetBytePtr func(value IOHIDValueRef) *uint8
var _iOHIDValueGetBytePtrErr error

// TryIOHIDValueGetBytePtr is like [IOHIDValueGetBytePtr] but returns an error
// instead of panicking if IOHIDValueGetBytePtr is unavailable at run time.
func TryIOHIDValueGetBytePtr(value IOHIDValueRef) (*uint8, error) {
	if _iOHIDValueGetBytePtr == nil {
		return nil, symbolCallError("IOHIDValueGetBytePtr", "10.5", _iOHIDValueGetBytePtrErr)
	}
	return _iOHIDValueGetBytePtr(value), nil
}

// IOHIDValueGetBytePtr returns a byte pointer to the value contained in this IOHIDValueRef.
//
// It panics if IOHIDValueGetBytePtr is unavailable at run time;
// use [TryIOHIDValueGetBytePtr] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1433292-iohidvaluegetbyteptr
func IOHIDValueGetBytePtr(value IOHIDValueRef) *uint8 {
	result, callErr := TryIOHIDValueGetBytePtr(value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDValueGetElement func(value IOHIDValueRef) IOHIDElementRef
var _iOHIDValueGetElementErr error

// TryIOHIDValueGetElement is like [IOHIDValueGetElement] but returns an error
// instead of panicking if IOHIDValueGetElement is unavailable at run time.
func TryIOHIDValueGetElement(value IOHIDValueRef) (IOHIDElementRef, error) {
	if _iOHIDValueGetElement == nil {
		return *new(IOHIDElementRef), symbolCallError("IOHIDValueGetElement", "10.5", _iOHIDValueGetElementErr)
	}
	return _iOHIDValueGetElement(value), nil
}

// IOHIDValueGetElement returns the element value associated with this IOHIDValueRef.
//
// It panics if IOHIDValueGetElement is unavailable at run time;
// use [TryIOHIDValueGetElement] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1433285-iohidvaluegetelement
func IOHIDValueGetElement(value IOHIDValueRef) IOHIDElementRef {
	result, callErr := TryIOHIDValueGetElement(value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDValueGetIntegerValue func(value IOHIDValueRef) corefoundation.CFIndex
var _iOHIDValueGetIntegerValueErr error

// TryIOHIDValueGetIntegerValue is like [IOHIDValueGetIntegerValue] but returns an error
// instead of panicking if IOHIDValueGetIntegerValue is unavailable at run time.
func TryIOHIDValueGetIntegerValue(value IOHIDValueRef) (corefoundation.CFIndex, error) {
	if _iOHIDValueGetIntegerValue == nil {
		return *new(corefoundation.CFIndex), symbolCallError("IOHIDValueGetIntegerValue", "10.5", _iOHIDValueGetIntegerValueErr)
	}
	return _iOHIDValueGetIntegerValue(value), nil
}

// IOHIDValueGetIntegerValue returns an integer representaion of the value contained in this IOHIDValueRef.
//
// It panics if IOHIDValueGetIntegerValue is unavailable at run time;
// use [TryIOHIDValueGetIntegerValue] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1433289-iohidvaluegetintegervalue
func IOHIDValueGetIntegerValue(value IOHIDValueRef) corefoundation.CFIndex {
	result, callErr := TryIOHIDValueGetIntegerValue(value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDValueGetLength func(value IOHIDValueRef) corefoundation.CFIndex
var _iOHIDValueGetLengthErr error

// TryIOHIDValueGetLength is like [IOHIDValueGetLength] but returns an error
// instead of panicking if IOHIDValueGetLength is unavailable at run time.
func TryIOHIDValueGetLength(value IOHIDValueRef) (corefoundation.CFIndex, error) {
	if _iOHIDValueGetLength == nil {
		return *new(corefoundation.CFIndex), symbolCallError("IOHIDValueGetLength", "10.5", _iOHIDValueGetLengthErr)
	}
	return _iOHIDValueGetLength(value), nil
}

// IOHIDValueGetLength returns the size, in bytes, of the value contained in this IOHIDValueRef.
//
// It panics if IOHIDValueGetLength is unavailable at run time;
// use [TryIOHIDValueGetLength] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1433291-iohidvaluegetlength
func IOHIDValueGetLength(value IOHIDValueRef) corefoundation.CFIndex {
	result, callErr := TryIOHIDValueGetLength(value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDValueGetScaledValue func(value IOHIDValueRef, type_ kernel.IOHIDValueScaleType) float64
var _iOHIDValueGetScaledValueErr error

// TryIOHIDValueGetScaledValue is like [IOHIDValueGetScaledValue] but returns an error
// instead of panicking if IOHIDValueGetScaledValue is unavailable at run time.
func TryIOHIDValueGetScaledValue(value IOHIDValueRef, type_ kernel.IOHIDValueScaleType) (float64, error) {
	if _iOHIDValueGetScaledValue == nil {
		return 0.0, symbolCallError("IOHIDValueGetScaledValue", "10.5", _iOHIDValueGetScaledValueErr)
	}
	return _iOHIDValueGetScaledValue(value, type_), nil
}

// IOHIDValueGetScaledValue returns an scaled representaion of the value contained in this IOHIDValueRef based on the scale type.
//
// It panics if IOHIDValueGetScaledValue is unavailable at run time;
// use [TryIOHIDValueGetScaledValue] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1433288-iohidvaluegetscaledvalue
func IOHIDValueGetScaledValue(value IOHIDValueRef, type_ kernel.IOHIDValueScaleType) float64 {
	result, callErr := TryIOHIDValueGetScaledValue(value, type_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDValueGetTimeStamp func(value IOHIDValueRef) uint64
var _iOHIDValueGetTimeStampErr error

// TryIOHIDValueGetTimeStamp is like [IOHIDValueGetTimeStamp] but returns an error
// instead of panicking if IOHIDValueGetTimeStamp is unavailable at run time.
func TryIOHIDValueGetTimeStamp(value IOHIDValueRef) (uint64, error) {
	if _iOHIDValueGetTimeStamp == nil {
		return 0, symbolCallError("IOHIDValueGetTimeStamp", "10.5", _iOHIDValueGetTimeStampErr)
	}
	return _iOHIDValueGetTimeStamp(value), nil
}

// IOHIDValueGetTimeStamp returns the timestamp value contained in this IOHIDValueRef.
//
// It panics if IOHIDValueGetTimeStamp is unavailable at run time;
// use [TryIOHIDValueGetTimeStamp] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1433286-iohidvaluegettimestamp
func IOHIDValueGetTimeStamp(value IOHIDValueRef) uint64 {
	result, callErr := TryIOHIDValueGetTimeStamp(value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOHIDValueGetTypeIDSymbol uintptr
var _iOHIDValueGetTypeIDErr error

// TryIOHIDValueGetTypeID is like [IOHIDValueGetTypeID] but returns an error
// instead of panicking if IOHIDValueGetTypeID is unavailable at run time.
func TryIOHIDValueGetTypeID() (uint, error) {
	if _iOHIDValueGetTypeIDSymbol == 0 {
		return 0, symbolCallError("IOHIDValueGetTypeID", "10.5", _iOHIDValueGetTypeIDErr)
	}
	_r1 := appleffi.Call0(_iOHIDValueGetTypeIDSymbol)
	return uint(_r1), nil
}

// IOHIDValueGetTypeID returns the type identifier of all IOHIDValue instances.
//
// It panics if IOHIDValueGetTypeID is unavailable at run time;
// use [TryIOHIDValueGetTypeID] to get an error instead.
//
// Introduced in macOS 10.5.
//
// See: https://developer.apple.com/documentation/iokit/1433293-iohidvaluegettypeid
func IOHIDValueGetTypeID() uint {
	result, callErr := TryIOHIDValueGetTypeID()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOI2CCopyInterfaceForID func(identifier corefoundation.CFTypeRef, interface_ *uint32) kernel.IOReturn
var _iOI2CCopyInterfaceForIDErr error

// TryIOI2CCopyInterfaceForID is like [IOI2CCopyInterfaceForID] but returns an error
// instead of panicking if IOI2CCopyInterfaceForID is unavailable at run time.
func TryIOI2CCopyInterfaceForID(identifier corefoundation.CFTypeRef, interface_ *uint32) (kernel.IOReturn, error) {
	if _iOI2CCopyInterfaceForID == nil {
		return *new(kernel.IOReturn), symbolCallError("IOI2CCopyInterfaceForID", "10.3", _iOI2CCopyInterfaceForIDErr)
	}
	return _iOI2CCopyInterfaceForID(identifier, interface_), nil
}

// IOI2CCopyInterfaceForID.
//
// It panics if IOI2CCopyInterfaceForID is unavailable at run time;
// use [TryIOI2CCopyInterfaceForID] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/iokit/1410384-ioi2ccopyinterfaceforid
func IOI2CCopyInterfaceForID(identifier corefoundation.CFTypeRef, interface_ *uint32) kernel.IOReturn {
	result, callErr := TryIOI2CCopyInterfaceForID(identifier, interface_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOI2CInterfaceClose func(connect IOI2CConnectRef, options uint32) kernel.IOReturn
var _iOI2CInterfaceCloseErr error

// TryIOI2CInterfaceClose is like [IOI2CInterfaceClose] but returns an error
// instead of panicking if IOI2CInterfaceClose is unavailable at run time.
func TryIOI2CInterfaceClose(connect IOI2CConnectRef, options uint32) (kernel.IOReturn, error) {
	if _iOI2CInterfaceClose == nil {
		return *new(kernel.IOReturn), symbolCallError("IOI2CInterfaceClose", "10.3", _iOI2CInterfaceCloseErr)
	}
	return _iOI2CInterfaceClose(connect, options), nil
}

// IOI2CInterfaceClose closes an IOI2CConnectRef.
//
// It panics if IOI2CInterfaceClose is unavailable at run time;
// use [TryIOI2CInterfaceClose] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/iokit/1410390-ioi2cinterfaceclose
func IOI2CInterfaceClose(connect IOI2CConnectRef, options uint32) kernel.IOReturn {
	result, callErr := TryIOI2CInterfaceClose(connect, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOI2CInterfaceOpen func(interface_ uint32, options uint32, connect *IOI2CConnectRef) kernel.IOReturn
var _iOI2CInterfaceOpenErr error

// TryIOI2CInterfaceOpen is like [IOI2CInterfaceOpen] but returns an error
// instead of panicking if IOI2CInterfaceOpen is unavailable at run time.
func TryIOI2CInterfaceOpen(interface_ uint32, options uint32, connect *IOI2CConnectRef) (kernel.IOReturn, error) {
	if _iOI2CInterfaceOpen == nil {
		return *new(kernel.IOReturn), symbolCallError("IOI2CInterfaceOpen", "10.3", _iOI2CInterfaceOpenErr)
	}
	return _iOI2CInterfaceOpen(interface_, options, connect), nil
}

// IOI2CInterfaceOpen opens an instance of an I2C bus interface, allowing I2C requests to be made.
//
// It panics if IOI2CInterfaceOpen is unavailable at run time;
// use [TryIOI2CInterfaceOpen] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/iokit/1410388-ioi2cinterfaceopen
func IOI2CInterfaceOpen(interface_ uint32, options uint32, connect *IOI2CConnectRef) kernel.IOReturn {
	result, callErr := TryIOI2CInterfaceOpen(interface_, options, connect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOI2CSendRequest func(connect IOI2CConnectRef, options uint32, request *IOI2CRequest) kernel.IOReturn
var _iOI2CSendRequestErr error

// TryIOI2CSendRequest is like [IOI2CSendRequest] but returns an error
// instead of panicking if IOI2CSendRequest is unavailable at run time.
func TryIOI2CSendRequest(connect IOI2CConnectRef, options uint32, request *IOI2CRequest) (kernel.IOReturn, error) {
	if _iOI2CSendRequest == nil {
		return *new(kernel.IOReturn), symbolCallError("IOI2CSendRequest", "10.3", _iOI2CSendRequestErr)
	}
	return _iOI2CSendRequest(connect, options, request), nil
}

// IOI2CSendRequest carries out the I2C transaction specified by an IOI2CRequest structure.
//
// It panics if IOI2CSendRequest is unavailable at run time;
// use [TryIOI2CSendRequest] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/iokit/1410373-ioi2csendrequest
func IOI2CSendRequest(connect IOI2CConnectRef, options uint32, request *IOI2CRequest) kernel.IOReturn {
	result, callErr := TryIOI2CSendRequest(connect, options, request)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOIteratorIsValidSymbol uintptr
var _iOIteratorIsValidErr error

// TryIOIteratorIsValid is like [IOIteratorIsValid] but returns an error
// instead of panicking if IOIteratorIsValid is unavailable at run time.
func TryIOIteratorIsValid(iterator uint32) (int32, error) {
	if _iOIteratorIsValidSymbol == 0 {
		return 0, symbolCallError("IOIteratorIsValid", "10.0", _iOIteratorIsValidErr)
	}
	_r1 := appleffi.Call1(_iOIteratorIsValidSymbol, uintptr(iterator))
	return int32(_r1), nil
}

// IOIteratorIsValid checks an iterator is still valid.
//
// It panics if IOIteratorIsValid is unavailable at run time;
// use [TryIOIteratorIsValid] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514556-ioiteratorisvalid
func IOIteratorIsValid(iterator uint32) int32 {
	result, callErr := TryIOIteratorIsValid(iterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOIteratorNextSymbol uintptr
var _iOIteratorNextErr error

// TryIOIteratorNext is like [IOIteratorNext] but returns an error
// instead of panicking if IOIteratorNext is unavailable at run time.
func TryIOIteratorNext(iterator uint32) (uint32, error) {
	if _iOIteratorNextSymbol == 0 {
		return 0, symbolCallError("IOIteratorNext", "10.0", _iOIteratorNextErr)
	}
	_r1 := appleffi.Call1(_iOIteratorNextSymbol, uintptr(iterator))
	return uint32(_r1), nil
}

// IOIteratorNext returns the next object in an iteration.
//
// It panics if IOIteratorNext is unavailable at run time;
// use [TryIOIteratorNext] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514741-ioiteratornext
func IOIteratorNext(iterator uint32) uint32 {
	result, callErr := TryIOIteratorNext(iterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOIteratorResetSymbol uintptr
var _iOIteratorResetErr error

// TryIOIteratorReset is like [IOIteratorReset] but returns an error
// instead of panicking if IOIteratorReset is unavailable at run time.
func TryIOIteratorReset(iterator uint32) error {
	if _iOIteratorResetSymbol == 0 {
		return symbolCallError("IOIteratorReset", "10.0", _iOIteratorResetErr)
	}
	appleffi.Call1(_iOIteratorResetSymbol, uintptr(iterator))
	return nil
}

// IOIteratorReset resets an iteration back to the beginning.
//
// It panics if IOIteratorReset is unavailable at run time;
// use [TryIOIteratorReset] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514379-ioiteratorreset
func IOIteratorReset(iterator uint32) {
	if callErr := TryIOIteratorReset(iterator); callErr != nil {
		panic(callErr)
	}
}

var _iOKitGetBusyStateSymbol uintptr
var _iOKitGetBusyStateErr error

// TryIOKitGetBusyState is like [IOKitGetBusyState] but returns an error
// instead of panicking if IOKitGetBusyState is unavailable at run time.
func TryIOKitGetBusyState(mainPort uint32, busyState *uint32) (int32, error) {
	if _iOKitGetBusyStateSymbol == 0 {
		return 0, symbolCallError("IOKitGetBusyState", "10.0", _iOKitGetBusyStateErr)
	}
	_r1 := appleffi.Call2(_iOKitGetBusyStateSymbol, uintptr(mainPort), uintptr(unsafe.Pointer(busyState)))
	return int32(_r1), nil
}

// IOKitGetBusyState returns the busyState of all IOServices.
//
// It panics if IOKitGetBusyState is unavailable at run time;
// use [TryIOKitGetBusyState] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514460-iokitgetbusystate
func IOKitGetBusyState(mainPort uint32, busyState *uint32) int32 {
	result, callErr := TryIOKitGetBusyState(mainPort, busyState)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOKitWaitQuietSymbol uintptr
var _iOKitWaitQuietErr error

// TryIOKitWaitQuiet is like [IOKitWaitQuiet] but returns an error
// instead of panicking if IOKitWaitQuiet is unavailable at run time.
func TryIOKitWaitQuiet(mainPort uint32, waitTime *kernel.MachTimespec) (int32, error) {
	if _iOKitWaitQuietSymbol == 0 {
		return 0, symbolCallError("IOKitWaitQuiet", "10.0", _iOKitWaitQuietErr)
	}
	_r1 := appleffi.Call2(_iOKitWaitQuietSymbol, uintptr(mainPort), uintptr(unsafe.Pointer(waitTime)))
	return int32(_r1), nil
}

// IOKitWaitQuiet wait for a all IOServices' busyState to be zero.
//
// It panics if IOKitWaitQuiet is unavailable at run time;
// use [TryIOKitWaitQuiet] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514440-iokitwaitquiet
func IOKitWaitQuiet(mainPort uint32, waitTime *kernel.MachTimespec) int32 {
	result, callErr := TryIOKitWaitQuiet(mainPort, waitTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOMainPortSymbol uintptr
var _iOMainPortErr error

// TryIOMainPort is like [IOMainPort] but returns an error
// instead of panicking if IOMainPort is unavailable at run time.
func TryIOMainPort(bootstrapPort uint32, mainPort *uint32) (int32, error) {
	if _iOMainPortSymbol == 0 {
		return 0, symbolCallError("IOMainPort", "12.0", _iOMainPortErr)
	}
	_r1 := appleffi.Call2(_iOMainPortSymbol, uintptr(bootstrapPort), uintptr(unsafe.Pointer(mainPort)))
	return int32(_r1), nil
}

// IOMainPort.
//
// It panics if IOMainPort is unavailable at run time;
// use [TryIOMainPort] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/iokit/3753260-iomainport
func IOMainPort(bootstrapPort uint32, mainPort *uint32) int32 {
	result, callErr := TryIOMainPort(bootstrapPort, mainPort)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOMasterPortSymbol uintptr
var _iOMasterPortErr error

// TryIOMasterPort is like [IOMasterPort] but returns an error
// instead of panicking if IOMasterPort is unavailable at run time.
func TryIOMasterPort(bootstrapPort uint32, mainPort *uint32) (int32, error) {
	if _iOMasterPortSymbol == 0 {
		return 0, symbolCallError("IOMasterPort", "10.0", _iOMasterPortErr)
	}
	_r1 := appleffi.Call2(_iOMasterPortSymbol, uintptr(bootstrapPort), uintptr(unsafe.Pointer(mainPort)))
	return int32(_r1), nil
}

// IOMasterPort returns the mach port used to initiate communication with IOKit.
//
// It panics if IOMasterPort is unavailable at run time;
// use [TryIOMasterPort] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 12.0.
//
// See: https://developer.apple.com/documentation/iokit/1514652-iomasterport
func IOMasterPort(bootstrapPort uint32, mainPort *uint32) int32 {
	result, callErr := TryIOMasterPort(bootstrapPort, mainPort)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONetworkClose func(con uint32) kernel.IOReturn
var _iONetworkCloseErr error

// TryIONetworkClose is like [IONetworkClose] but returns an error
// instead of panicking if IONetworkClose is unavailable at run time.
func TryIONetworkClose(con uint32) (kernel.IOReturn, error) {
	if _iONetworkClose == nil {
		return *new(kernel.IOReturn), symbolCallError("IONetworkClose", "10.0", _iONetworkCloseErr)
	}
	return _iONetworkClose(con), nil
}

// IONetworkClose close the connection to an IONetworkInterface object.
//
// It panics if IONetworkClose is unavailable at run time;
// use [TryIONetworkClose] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1572704-ionetworkclose
func IONetworkClose(con uint32) kernel.IOReturn {
	result, callErr := TryIONetworkClose(con)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONetworkGetDataCapacity func(conObject uint32, dataHandle IONDHandle, capacityP *uint32) kernel.IOReturn
var _iONetworkGetDataCapacityErr error

// TryIONetworkGetDataCapacity is like [IONetworkGetDataCapacity] but returns an error
// instead of panicking if IONetworkGetDataCapacity is unavailable at run time.
func TryIONetworkGetDataCapacity(conObject uint32, dataHandle IONDHandle, capacityP *uint32) (kernel.IOReturn, error) {
	if _iONetworkGetDataCapacity == nil {
		return *new(kernel.IOReturn), symbolCallError("IONetworkGetDataCapacity", "10.0", _iONetworkGetDataCapacityErr)
	}
	return _iONetworkGetDataCapacity(conObject, dataHandle, capacityP), nil
}

// IONetworkGetDataCapacity get the capacity (in bytes) of a network data object.
//
// It panics if IONetworkGetDataCapacity is unavailable at run time;
// use [TryIONetworkGetDataCapacity] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1572712-ionetworkgetdatacapacity
func IONetworkGetDataCapacity(conObject uint32, dataHandle IONDHandle, capacityP *uint32) kernel.IOReturn {
	result, callErr := TryIONetworkGetDataCapacity(conObject, dataHandle, capacityP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONetworkGetDataHandle func(conObject uint32, dataName string, dataHandleP *IONDHandle) kernel.IOReturn
var _iONetworkGetDataHandleErr error

// TryIONetworkGetDataHandle is like [IONetworkGetDataHandle] but returns an error
// instead of panicking if IONetworkGetDataHandle is unavailable at run time.
func TryIONetworkGetDataHandle(conObject uint32, dataName string, dataHandleP *IONDHandle) (kernel.IOReturn, error) {
	if _iONetworkGetDataHandle == nil {
		return *new(kernel.IOReturn), symbolCallError("IONetworkGetDataHandle", "10.0", _iONetworkGetDataHandleErr)
	}
	return _iONetworkGetDataHandle(conObject, dataName, dataHandleP), nil
}

// IONetworkGetDataHandle get the handle of a network data object with the given name.
//
// It panics if IONetworkGetDataHandle is unavailable at run time;
// use [TryIONetworkGetDataHandle] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1572708-ionetworkgetdatahandle
func IONetworkGetDataHandle(conObject uint32, dataName string, dataHandleP *IONDHandle) kernel.IOReturn {
	result, callErr := TryIONetworkGetDataHandle(conObject, dataName, dataHandleP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONetworkGetPacketFiltersMask func(connect uint32, filterGroup unsafe.Pointer, filtersMask *uint32, options uint32) kernel.IOReturn
var _iONetworkGetPacketFiltersMaskErr error

// TryIONetworkGetPacketFiltersMask is like [IONetworkGetPacketFiltersMask] but returns an error
// instead of panicking if IONetworkGetPacketFiltersMask is unavailable at run time.
func TryIONetworkGetPacketFiltersMask(connect uint32, filterGroup unsafe.Pointer, filtersMask *uint32, options uint32) (kernel.IOReturn, error) {
	if _iONetworkGetPacketFiltersMask == nil {
		return *new(kernel.IOReturn), symbolCallError("IONetworkGetPacketFiltersMask", "10.1", _iONetworkGetPacketFiltersMaskErr)
	}
	return _iONetworkGetPacketFiltersMask(connect, filterGroup, filtersMask, options), nil
}

// IONetworkGetPacketFiltersMask get the packet filters for a given filter group.
//
// It panics if IONetworkGetPacketFiltersMask is unavailable at run time;
// use [TryIONetworkGetPacketFiltersMask] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/iokit/1572711-ionetworkgetpacketfiltersmask
func IONetworkGetPacketFiltersMask(connect uint32, filterGroup unsafe.Pointer, filtersMask *uint32, options uint32) kernel.IOReturn {
	result, callErr := TryIONetworkGetPacketFiltersMask(connect, filterGroup, filtersMask, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONetworkOpen func(obj uint32, con *uint32) kernel.IOReturn
var _iONetworkOpenErr error

// TryIONetworkOpen is like [IONetworkOpen] but returns an error
// instead of panicking if IONetworkOpen is unavailable at run time.
func TryIONetworkOpen(obj uint32, con *uint32) (kernel.IOReturn, error) {
	if _iONetworkOpen == nil {
		return *new(kernel.IOReturn), symbolCallError("IONetworkOpen", "10.0", _iONetworkOpenErr)
	}
	return _iONetworkOpen(obj, con), nil
}

// IONetworkOpen open a connection to an IONetworkInterface object.
//
// It panics if IONetworkOpen is unavailable at run time;
// use [TryIONetworkOpen] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1572709-ionetworkopen
func IONetworkOpen(obj uint32, con *uint32) kernel.IOReturn {
	result, callErr := TryIONetworkOpen(obj, con)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONetworkReadData func(conObj uint32, dataHandle IONDHandle, destBuf *byte, inOutSizeP *uint32) kernel.IOReturn
var _iONetworkReadDataErr error

// TryIONetworkReadData is like [IONetworkReadData] but returns an error
// instead of panicking if IONetworkReadData is unavailable at run time.
func TryIONetworkReadData(conObj uint32, dataHandle IONDHandle, destBuf []byte, inOutSizeP *uint32) (kernel.IOReturn, error) {
	if _iONetworkReadData == nil {
		return *new(kernel.IOReturn), symbolCallError("IONetworkReadData", "10.0", _iONetworkReadDataErr)
	}
	return _iONetworkReadData(conObj, dataHandle, unsafe.SliceData(destBuf), inOutSizeP), nil
}

// IONetworkReadData read the buffer of a network data object.
//
// It panics if IONetworkReadData is unavailable at run time;
// use [TryIONetworkReadData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1572706-ionetworkreaddata
func IONetworkReadData(conObj uint32, dataHandle IONDHandle, destBuf []byte, inOutSizeP *uint32) kernel.IOReturn {
	result, callErr := TryIONetworkReadData(conObj, dataHandle, destBuf, inOutSizeP)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONetworkResetData func(conObject uint32, dataHandle IONDHandle) kernel.IOReturn
var _iONetworkResetDataErr error

// TryIONetworkResetData is like [IONetworkResetData] but returns an error
// instead of panicking if IONetworkResetData is unavailable at run time.
func TryIONetworkResetData(conObject uint32, dataHandle IONDHandle) (kernel.IOReturn, error) {
	if _iONetworkResetData == nil {
		return *new(kernel.IOReturn), symbolCallError("IONetworkResetData", "10.0", _iONetworkResetDataErr)
	}
	return _iONetworkResetData(conObject, dataHandle), nil
}

// IONetworkResetData fill the buffer of a network data object with zeroes.
//
// It panics if IONetworkResetData is unavailable at run time;
// use [TryIONetworkResetData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1572710-ionetworkresetdata
func IONetworkResetData(conObject uint32, dataHandle IONDHandle) kernel.IOReturn {
	result, callErr := TryIONetworkResetData(conObject, dataHandle)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONetworkSetPacketFiltersMask func(connect uint32, filterGroup unsafe.Pointer, filtersMask uint32, options uint32) kernel.IOReturn
var _iONetworkSetPacketFiltersMaskErr error

// TryIONetworkSetPacketFiltersMask is like [IONetworkSetPacketFiltersMask] but returns an error
// instead of panicking if IONetworkSetPacketFiltersMask is unavailable at run time.
func TryIONetworkSetPacketFiltersMask(connect uint32, filterGroup unsafe.Pointer, filtersMask uint32, options uint32) (kernel.IOReturn, error) {
	if _iONetworkSetPacketFiltersMask == nil {
		return *new(kernel.IOReturn), symbolCallError("IONetworkSetPacketFiltersMask", "10.1", _iONetworkSetPacketFiltersMaskErr)
	}
	return _iONetworkSetPacketFiltersMask(connect, filterGroup, filtersMask, options), nil
}

// IONetworkSetPacketFiltersMask set the packet filters for a given filter group.
//
// It panics if IONetworkSetPacketFiltersMask is unavailable at run time;
// use [TryIONetworkSetPacketFiltersMask] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/iokit/1572703-ionetworksetpacketfiltersmask
func IONetworkSetPacketFiltersMask(connect uint32, filterGroup unsafe.Pointer, filtersMask uint32, options uint32) kernel.IOReturn {
	result, callErr := TryIONetworkSetPacketFiltersMask(connect, filterGroup, filtersMask, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONetworkWriteData func(conObj uint32, dataHandle IONDHandle, srcBuf *byte, inSize uint32) kernel.IOReturn
var _iONetworkWriteDataErr error

// TryIONetworkWriteData is like [IONetworkWriteData] but returns an error
// instead of panicking if IONetworkWriteData is unavailable at run time.
func TryIONetworkWriteData(conObj uint32, dataHandle IONDHandle, srcBuf []byte, inSize uint32) (kernel.IOReturn, error) {
	if _iONetworkWriteData == nil {
		return *new(kernel.IOReturn), symbolCallError("IONetworkWriteData", "10.0", _iONetworkWriteDataErr)
	}
	return _iONetworkWriteData(conObj, dataHandle, unsafe.SliceData(srcBuf), inSize), nil
}

// IONetworkWriteData write to the buffer of a network data object.
//
// It panics if IONetworkWriteData is unavailable at run time;
// use [TryIONetworkWriteData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1572707-ionetworkwritedata
func IONetworkWriteData(conObj uint32, dataHandle IONDHandle, srcBuf []byte, inSize uint32) kernel.IOReturn {
	result, callErr := TryIONetworkWriteData(conObj, dataHandle, srcBuf, inSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONotificationPortCreate func(mainPort uint32) IONotificationPortRef
var _iONotificationPortCreateErr error

// TryIONotificationPortCreate is like [IONotificationPortCreate] but returns an error
// instead of panicking if IONotificationPortCreate is unavailable at run time.
func TryIONotificationPortCreate(mainPort uint32) (IONotificationPortRef, error) {
	if _iONotificationPortCreate == nil {
		return *new(IONotificationPortRef), symbolCallError("IONotificationPortCreate", "10.0", _iONotificationPortCreateErr)
	}
	return _iONotificationPortCreate(mainPort), nil
}

// IONotificationPortCreate creates and returns a notification object for receiving IOKit notifications of new devices or state changes.
//
// It panics if IONotificationPortCreate is unavailable at run time;
// use [TryIONotificationPortCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514480-ionotificationportcreate
func IONotificationPortCreate(mainPort uint32) IONotificationPortRef {
	result, callErr := TryIONotificationPortCreate(mainPort)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONotificationPortDestroy func(notify IONotificationPortRef)
var _iONotificationPortDestroyErr error

// TryIONotificationPortDestroy is like [IONotificationPortDestroy] but returns an error
// instead of panicking if IONotificationPortDestroy is unavailable at run time.
func TryIONotificationPortDestroy(notify IONotificationPortRef) error {
	if _iONotificationPortDestroy == nil {
		return symbolCallError("IONotificationPortDestroy", "10.0", _iONotificationPortDestroyErr)
	}
	_iONotificationPortDestroy(notify)
	return nil
}

// IONotificationPortDestroy destroys a notification object created with IONotificationPortCreate.
//
// It panics if IONotificationPortDestroy is unavailable at run time;
// use [TryIONotificationPortDestroy] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514751-ionotificationportdestroy
func IONotificationPortDestroy(notify IONotificationPortRef) {
	if callErr := TryIONotificationPortDestroy(notify); callErr != nil {
		panic(callErr)
	}
}

var _iONotificationPortGetMachPort func(notify IONotificationPortRef) uint32
var _iONotificationPortGetMachPortErr error

// TryIONotificationPortGetMachPort is like [IONotificationPortGetMachPort] but returns an error
// instead of panicking if IONotificationPortGetMachPort is unavailable at run time.
func TryIONotificationPortGetMachPort(notify IONotificationPortRef) (uint32, error) {
	if _iONotificationPortGetMachPort == nil {
		return 0, symbolCallError("IONotificationPortGetMachPort", "10.0", _iONotificationPortGetMachPortErr)
	}
	return _iONotificationPortGetMachPort(notify), nil
}

// IONotificationPortGetMachPort returns a mach_port to be used to listen for notifications.
//
// It panics if IONotificationPortGetMachPort is unavailable at run time;
// use [TryIONotificationPortGetMachPort] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514875-ionotificationportgetmachport
func IONotificationPortGetMachPort(notify IONotificationPortRef) uint32 {
	result, callErr := TryIONotificationPortGetMachPort(notify)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONotificationPortGetRunLoopSource func(notify IONotificationPortRef) corefoundation.CFRunLoopSourceRef
var _iONotificationPortGetRunLoopSourceErr error

// TryIONotificationPortGetRunLoopSource is like [IONotificationPortGetRunLoopSource] but returns an error
// instead of panicking if IONotificationPortGetRunLoopSource is unavailable at run time.
func TryIONotificationPortGetRunLoopSource(notify IONotificationPortRef) (corefoundation.CFRunLoopSourceRef, error) {
	if _iONotificationPortGetRunLoopSource == nil {
		return *new(corefoundation.CFRunLoopSourceRef), symbolCallError("IONotificationPortGetRunLoopSource", "10.0", _iONotificationPortGetRunLoopSourceErr)
	}
	return _iONotificationPortGetRunLoopSource(notify), nil
}

// IONotificationPortGetRunLoopSource returns a CFRunLoopSource to be used to listen for notifications.
//
// It panics if IONotificationPortGetRunLoopSource is unavailable at run time;
// use [TryIONotificationPortGetRunLoopSource] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514599-ionotificationportgetrunloopsour
func IONotificationPortGetRunLoopSource(notify IONotificationPortRef) corefoundation.CFRunLoopSourceRef {
	result, callErr := TryIONotificationPortGetRunLoopSource(notify)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iONotificationPortSetDispatchQueue func(notify IONotificationPortRef, queue uintptr)
var _iONotificationPortSetDispatchQueueErr error

// TryIONotificationPortSetDispatchQueue is like [IONotificationPortSetDispatchQueue] but returns an error
// instead of panicking if IONotificationPortSetDispatchQueue is unavailable at run time.
func TryIONotificationPortSetDispatchQueue(notify IONotificationPortRef, queue dispatch.Queue) error {
	if _iONotificationPortSetDispatchQueue == nil {
		return symbolCallError("IONotificationPortSetDispatchQueue", "10.6", _iONotificationPortSetDispatchQueueErr)
	}
	_iONotificationPortSetDispatchQueue(notify, uintptr(queue.Handle()))
	return nil
}

// IONotificationPortSetDispatchQueue sets a dispatch queue to be used to listen for notifications.
//
// It panics if IONotificationPortSetDispatchQueue is unavailable at run time;
// use [TryIONotificationPortSetDispatchQueue] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1514596-ionotificationportsetdispatchque
func IONotificationPortSetDispatchQueue(notify IONotificationPortRef, queue dispatch.Queue) {
	if callErr := TryIONotificationPortSetDispatchQueue(notify, queue); callErr != nil {
		panic(callErr)
	}
}

var _iONotificationPortSetImportanceReceiver func(notify IONotificationPortRef) int32
var _iONotificationPortSetImportanceReceiverErr error

// TryIONotificationPortSetImportanceReceiver is like [IONotificationPortSetImportanceReceiver] but returns an error
// instead of panicking if IONotificationPortSetImportanceReceiver is unavailable at run time.
func TryIONotificationPortSetImportanceReceiver(notify IONotificationPortRef) (int32, error) {
	if _iONotificationPortSetImportanceReceiver == nil {
		return 0, symbolCallError("IONotificationPortSetImportanceReceiver", "10.13", _iONotificationPortSetImportanceReceiverErr)
	}
	return _iONotificationPortSetImportanceReceiver(notify), nil
}

// IONotificationPortSetImportanceReceiver.
//
// It panics if IONotificationPortSetImportanceReceiver is unavailable at run time;
// use [TryIONotificationPortSetImportanceReceiver] to get an error instead.
//
// Introduced in macOS 10.13.
//
// See: https://developer.apple.com/documentation/iokit/2870065-ionotificationportsetimportancer
func IONotificationPortSetImportanceReceiver(notify IONotificationPortRef) int32 {
	result, callErr := TryIONotificationPortSetImportanceReceiver(notify)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOObjectConformsTo func(object uint32, className unsafe.Pointer) int32
var _iOObjectConformsToErr error

// TryIOObjectConformsTo is like [IOObjectConformsTo] but returns an error
// instead of panicking if IOObjectConformsTo is unavailable at run time.
func TryIOObjectConformsTo(object uint32, className unsafe.Pointer) (int32, error) {
	if _iOObjectConformsTo == nil {
		return 0, symbolCallError("IOObjectConformsTo", "10.0", _iOObjectConformsToErr)
	}
	return _iOObjectConformsTo(object, className), nil
}

// IOObjectConformsTo performs an OSDynamicCast operation on an IOKit object.
//
// It panics if IOObjectConformsTo is unavailable at run time;
// use [TryIOObjectConformsTo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514505-ioobjectconformsto
func IOObjectConformsTo(object uint32, className unsafe.Pointer) int32 {
	result, callErr := TryIOObjectConformsTo(object, className)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOObjectCopyBundleIdentifierForClassSymbol uintptr
var _iOObjectCopyBundleIdentifierForClassErr error

// TryIOObjectCopyBundleIdentifierForClass is like [IOObjectCopyBundleIdentifierForClass] but returns an error
// instead of panicking if IOObjectCopyBundleIdentifierForClass is unavailable at run time.
func TryIOObjectCopyBundleIdentifierForClass(classname corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _iOObjectCopyBundleIdentifierForClassSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("IOObjectCopyBundleIdentifierForClass", "10.4", _iOObjectCopyBundleIdentifierForClassErr)
	}
	_r1 := appleffi.Call1(_iOObjectCopyBundleIdentifierForClassSymbol, uintptr(classname))
	return corefoundation.CFStringRef(_r1), nil
}

// IOObjectCopyBundleIdentifierForClass return the bundle identifier of the given class.
//
// It panics if IOObjectCopyBundleIdentifierForClass is unavailable at run time;
// use [TryIOObjectCopyBundleIdentifierForClass] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/iokit/1514375-ioobjectcopybundleidentifierforc
func IOObjectCopyBundleIdentifierForClass(classname corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TryIOObjectCopyBundleIdentifierForClass(classname)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOObjectCopyClassSymbol uintptr
var _iOObjectCopyClassErr error

// TryIOObjectCopyClass is like [IOObjectCopyClass] but returns an error
// instead of panicking if IOObjectCopyClass is unavailable at run time.
func TryIOObjectCopyClass(object uint32) (corefoundation.CFStringRef, error) {
	if _iOObjectCopyClassSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("IOObjectCopyClass", "10.4", _iOObjectCopyClassErr)
	}
	_r1 := appleffi.Call1(_iOObjectCopyClassSymbol, uintptr(object))
	return corefoundation.CFStringRef(_r1), nil
}

// IOObjectCopyClass return the class name of an IOKit object.
//
// It panics if IOObjectCopyClass is unavailable at run time;
// use [TryIOObjectCopyClass] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/iokit/1514781-ioobjectcopyclass
func IOObjectCopyClass(object uint32) corefoundation.CFStringRef {
	result, callErr := TryIOObjectCopyClass(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOObjectCopySuperclassForClassSymbol uintptr
var _iOObjectCopySuperclassForClassErr error

// TryIOObjectCopySuperclassForClass is like [IOObjectCopySuperclassForClass] but returns an error
// instead of panicking if IOObjectCopySuperclassForClass is unavailable at run time.
func TryIOObjectCopySuperclassForClass(classname corefoundation.CFStringRef) (corefoundation.CFStringRef, error) {
	if _iOObjectCopySuperclassForClassSymbol == 0 {
		return *new(corefoundation.CFStringRef), symbolCallError("IOObjectCopySuperclassForClass", "10.4", _iOObjectCopySuperclassForClassErr)
	}
	_r1 := appleffi.Call1(_iOObjectCopySuperclassForClassSymbol, uintptr(classname))
	return corefoundation.CFStringRef(_r1), nil
}

// IOObjectCopySuperclassForClass return the superclass name of the given class.
//
// It panics if IOObjectCopySuperclassForClass is unavailable at run time;
// use [TryIOObjectCopySuperclassForClass] to get an error instead.
//
// Introduced in macOS 10.4.
//
// See: https://developer.apple.com/documentation/iokit/1514635-ioobjectcopysuperclassforclass
func IOObjectCopySuperclassForClass(classname corefoundation.CFStringRef) corefoundation.CFStringRef {
	result, callErr := TryIOObjectCopySuperclassForClass(classname)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOObjectGetClass func(object uint32, className unsafe.Pointer) int32
var _iOObjectGetClassErr error

// TryIOObjectGetClass is like [IOObjectGetClass] but returns an error
// instead of panicking if IOObjectGetClass is unavailable at run time.
func TryIOObjectGetClass(object uint32, className unsafe.Pointer) (int32, error) {
	if _iOObjectGetClass == nil {
		return 0, symbolCallError("IOObjectGetClass", "10.0", _iOObjectGetClassErr)
	}
	return _iOObjectGetClass(object, className), nil
}

// IOObjectGetClass return the class name of an IOKit object.
//
// It panics if IOObjectGetClass is unavailable at run time;
// use [TryIOObjectGetClass] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514756-ioobjectgetclass
func IOObjectGetClass(object uint32, className unsafe.Pointer) int32 {
	result, callErr := TryIOObjectGetClass(object, className)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOObjectGetKernelRetainCountSymbol uintptr
var _iOObjectGetKernelRetainCountErr error

// TryIOObjectGetKernelRetainCount is like [IOObjectGetKernelRetainCount] but returns an error
// instead of panicking if IOObjectGetKernelRetainCount is unavailable at run time.
func TryIOObjectGetKernelRetainCount(object uint32) (uint32, error) {
	if _iOObjectGetKernelRetainCountSymbol == 0 {
		return 0, symbolCallError("IOObjectGetKernelRetainCount", "10.6", _iOObjectGetKernelRetainCountErr)
	}
	_r1 := appleffi.Call1(_iOObjectGetKernelRetainCountSymbol, uintptr(object))
	return uint32(_r1), nil
}

// IOObjectGetKernelRetainCount returns kernel retain count of an IOKit object.
//
// It panics if IOObjectGetKernelRetainCount is unavailable at run time;
// use [TryIOObjectGetKernelRetainCount] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1514325-ioobjectgetkernelretaincount
func IOObjectGetKernelRetainCount(object uint32) uint32 {
	result, callErr := TryIOObjectGetKernelRetainCount(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOObjectGetRetainCountSymbol uintptr
var _iOObjectGetRetainCountErr error

// TryIOObjectGetRetainCount is like [IOObjectGetRetainCount] but returns an error
// instead of panicking if IOObjectGetRetainCount is unavailable at run time.
func TryIOObjectGetRetainCount(object uint32) (uint32, error) {
	if _iOObjectGetRetainCountSymbol == 0 {
		return 0, symbolCallError("IOObjectGetRetainCount", "10.0", _iOObjectGetRetainCountErr)
	}
	_r1 := appleffi.Call1(_iOObjectGetRetainCountSymbol, uintptr(object))
	return uint32(_r1), nil
}

// IOObjectGetRetainCount returns kernel retain count of an IOKit object.
//
// It panics if IOObjectGetRetainCount is unavailable at run time;
// use [TryIOObjectGetRetainCount] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514824-ioobjectgetretaincount
func IOObjectGetRetainCount(object uint32) uint32 {
	result, callErr := TryIOObjectGetRetainCount(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOObjectGetUserRetainCountSymbol uintptr
var _iOObjectGetUserRetainCountErr error

// TryIOObjectGetUserRetainCount is like [IOObjectGetUserRetainCount] but returns an error
// instead of panicking if IOObjectGetUserRetainCount is unavailable at run time.
func TryIOObjectGetUserRetainCount(object uint32) (uint32, error) {
	if _iOObjectGetUserRetainCountSymbol == 0 {
		return 0, symbolCallError("IOObjectGetUserRetainCount", "10.6", _iOObjectGetUserRetainCountErr)
	}
	_r1 := appleffi.Call1(_iOObjectGetUserRetainCountSymbol, uintptr(object))
	return uint32(_r1), nil
}

// IOObjectGetUserRetainCount returns the retain count for the current process of an IOKit object.
//
// It panics if IOObjectGetUserRetainCount is unavailable at run time;
// use [TryIOObjectGetUserRetainCount] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1514464-ioobjectgetuserretaincount
func IOObjectGetUserRetainCount(object uint32) uint32 {
	result, callErr := TryIOObjectGetUserRetainCount(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOObjectIsEqualToSymbol uintptr
var _iOObjectIsEqualToErr error

// TryIOObjectIsEqualTo is like [IOObjectIsEqualTo] but returns an error
// instead of panicking if IOObjectIsEqualTo is unavailable at run time.
func TryIOObjectIsEqualTo(object uint32, anObject uint32) (int32, error) {
	if _iOObjectIsEqualToSymbol == 0 {
		return 0, symbolCallError("IOObjectIsEqualTo", "10.0", _iOObjectIsEqualToErr)
	}
	_r1 := appleffi.Call2(_iOObjectIsEqualToSymbol, uintptr(object), uintptr(anObject))
	return int32(_r1), nil
}

// IOObjectIsEqualTo checks two object handles to see if they represent the same kernel object.
//
// It panics if IOObjectIsEqualTo is unavailable at run time;
// use [TryIOObjectIsEqualTo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514563-ioobjectisequalto
func IOObjectIsEqualTo(object uint32, anObject uint32) int32 {
	result, callErr := TryIOObjectIsEqualTo(object, anObject)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOObjectReleaseSymbol uintptr
var _iOObjectReleaseErr error

// TryIOObjectRelease is like [IOObjectRelease] but returns an error
// instead of panicking if IOObjectRelease is unavailable at run time.
func TryIOObjectRelease(object uint32) (int32, error) {
	if _iOObjectReleaseSymbol == 0 {
		return 0, symbolCallError("IOObjectRelease", "10.0", _iOObjectReleaseErr)
	}
	_r1 := appleffi.Call1(_iOObjectReleaseSymbol, uintptr(object))
	return int32(_r1), nil
}

// IOObjectRelease releases an object handle previously returned by IOKitLib.
//
// It panics if IOObjectRelease is unavailable at run time;
// use [TryIOObjectRelease] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514627-ioobjectrelease
func IOObjectRelease(object uint32) int32 {
	result, callErr := TryIOObjectRelease(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOObjectRetainSymbol uintptr
var _iOObjectRetainErr error

// TryIOObjectRetain is like [IOObjectRetain] but returns an error
// instead of panicking if IOObjectRetain is unavailable at run time.
func TryIOObjectRetain(object uint32) (int32, error) {
	if _iOObjectRetainSymbol == 0 {
		return 0, symbolCallError("IOObjectRetain", "10.1", _iOObjectRetainErr)
	}
	_r1 := appleffi.Call1(_iOObjectRetainSymbol, uintptr(object))
	return int32(_r1), nil
}

// IOObjectRetain retains an object handle previously returned by IOKitLib.
//
// It panics if IOObjectRetain is unavailable at run time;
// use [TryIOObjectRetain] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/iokit/1514769-ioobjectretain
func IOObjectRetain(object uint32) int32 {
	result, callErr := TryIOObjectRetain(object)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOOpenFirmwarePathMatching func(mainPort uint32, options uint32, path string) corefoundation.CFMutableDictionary
var _iOOpenFirmwarePathMatchingErr error

// TryIOOpenFirmwarePathMatching is like [IOOpenFirmwarePathMatching] but returns an error
// instead of panicking if IOOpenFirmwarePathMatching is unavailable at run time.
func TryIOOpenFirmwarePathMatching(mainPort uint32, options uint32, path string) (corefoundation.CFMutableDictionary, error) {
	if _iOOpenFirmwarePathMatching == nil {
		return *new(corefoundation.CFMutableDictionary), symbolCallError("IOOpenFirmwarePathMatching", "10.0", _iOOpenFirmwarePathMatchingErr)
	}
	return _iOOpenFirmwarePathMatching(mainPort, options, path), nil
}

// IOOpenFirmwarePathMatching.
//
// It panics if IOOpenFirmwarePathMatching is unavailable at run time;
// use [TryIOOpenFirmwarePathMatching] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/iokit/1514715-ioopenfirmwarepathmatching
func IOOpenFirmwarePathMatching(mainPort uint32, options uint32, path string) corefoundation.CFMutableDictionary {
	result, callErr := TryIOOpenFirmwarePathMatching(mainPort, options, path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMAssertionCopyPropertiesSymbol uintptr
var _iOPMAssertionCopyPropertiesErr error

// TryIOPMAssertionCopyProperties is like [IOPMAssertionCopyProperties] but returns an error
// instead of panicking if IOPMAssertionCopyProperties is unavailable at run time.
func TryIOPMAssertionCopyProperties(theAssertion IOPMAssertionID) (corefoundation.CFDictionaryRef, error) {
	if _iOPMAssertionCopyPropertiesSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("IOPMAssertionCopyProperties", "10.7", _iOPMAssertionCopyPropertiesErr)
	}
	_r1 := appleffi.Call1(_iOPMAssertionCopyPropertiesSymbol, uintptr(theAssertion))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// IOPMAssertionCopyProperties copies details about an [IOPMAssertion]
//
// It panics if IOPMAssertionCopyProperties is unavailable at run time;
// use [TryIOPMAssertionCopyProperties] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1557066-iopmassertioncopyproperties
func IOPMAssertionCopyProperties(theAssertion IOPMAssertionID) corefoundation.CFDictionaryRef {
	result, callErr := TryIOPMAssertionCopyProperties(theAssertion)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMAssertionCreate func(AssertionType corefoundation.CFStringRef, AssertionLevel IOPMAssertionLevel, AssertionID *IOPMAssertionID) kernel.IOReturn
var _iOPMAssertionCreateErr error

// TryIOPMAssertionCreate is like [IOPMAssertionCreate] but returns an error
// instead of panicking if IOPMAssertionCreate is unavailable at run time.
func TryIOPMAssertionCreate(AssertionType corefoundation.CFStringRef, AssertionLevel IOPMAssertionLevel, AssertionID *IOPMAssertionID) (kernel.IOReturn, error) {
	if _iOPMAssertionCreate == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMAssertionCreate", "10.5", _iOPMAssertionCreateErr)
	}
	return _iOPMAssertionCreate(AssertionType, AssertionLevel, AssertionID), nil
}

// IOPMAssertionCreate dynamically requests a system behavior from the power management system.
//
// It panics if IOPMAssertionCreate is unavailable at run time;
// use [TryIOPMAssertionCreate] to get an error instead.
//
// Introduced in macOS 10.5.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1557118-iopmassertioncreate
func IOPMAssertionCreate(AssertionType corefoundation.CFStringRef, AssertionLevel IOPMAssertionLevel, AssertionID *IOPMAssertionID) kernel.IOReturn {
	result, callErr := TryIOPMAssertionCreate(AssertionType, AssertionLevel, AssertionID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMAssertionCreateWithDescription func(AssertionType corefoundation.CFStringRef, Name corefoundation.CFStringRef, Details corefoundation.CFStringRef, HumanReadableReason corefoundation.CFStringRef, LocalizationBundlePath corefoundation.CFStringRef, Timeout corefoundation.CFTimeInterval, TimeoutAction corefoundation.CFStringRef, AssertionID *IOPMAssertionID) kernel.IOReturn
var _iOPMAssertionCreateWithDescriptionErr error

// TryIOPMAssertionCreateWithDescription is like [IOPMAssertionCreateWithDescription] but returns an error
// instead of panicking if IOPMAssertionCreateWithDescription is unavailable at run time.
func TryIOPMAssertionCreateWithDescription(AssertionType corefoundation.CFStringRef, Name corefoundation.CFStringRef, Details corefoundation.CFStringRef, HumanReadableReason corefoundation.CFStringRef, LocalizationBundlePath corefoundation.CFStringRef, Timeout corefoundation.CFTimeInterval, TimeoutAction corefoundation.CFStringRef, AssertionID *IOPMAssertionID) (kernel.IOReturn, error) {
	if _iOPMAssertionCreateWithDescription == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMAssertionCreateWithDescription", "10.7", _iOPMAssertionCreateWithDescriptionErr)
	}
	return _iOPMAssertionCreateWithDescription(AssertionType, Name, Details, HumanReadableReason, LocalizationBundlePath, Timeout, TimeoutAction, AssertionID), nil
}

// IOPMAssertionCreateWithDescription.
//
// It panics if IOPMAssertionCreateWithDescription is unavailable at run time;
// use [TryIOPMAssertionCreateWithDescription] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1557078-iopmassertioncreatewithdescripti
func IOPMAssertionCreateWithDescription(AssertionType corefoundation.CFStringRef, Name corefoundation.CFStringRef, Details corefoundation.CFStringRef, HumanReadableReason corefoundation.CFStringRef, LocalizationBundlePath corefoundation.CFStringRef, Timeout corefoundation.CFTimeInterval, TimeoutAction corefoundation.CFStringRef, AssertionID *IOPMAssertionID) kernel.IOReturn {
	result, callErr := TryIOPMAssertionCreateWithDescription(AssertionType, Name, Details, HumanReadableReason, LocalizationBundlePath, Timeout, TimeoutAction, AssertionID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMAssertionCreateWithName func(AssertionType corefoundation.CFStringRef, AssertionLevel IOPMAssertionLevel, AssertionName corefoundation.CFStringRef, AssertionID *IOPMAssertionID) kernel.IOReturn
var _iOPMAssertionCreateWithNameErr error

// TryIOPMAssertionCreateWithName is like [IOPMAssertionCreateWithName] but returns an error
// instead of panicking if IOPMAssertionCreateWithName is unavailable at run time.
func TryIOPMAssertionCreateWithName(AssertionType corefoundation.CFStringRef, AssertionLevel IOPMAssertionLevel, AssertionName corefoundation.CFStringRef, AssertionID *IOPMAssertionID) (kernel.IOReturn, error) {
	if _iOPMAssertionCreateWithName == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMAssertionCreateWithName", "10.6", _iOPMAssertionCreateWithNameErr)
	}
	return _iOPMAssertionCreateWithName(AssertionType, AssertionLevel, AssertionName, AssertionID), nil
}

// IOPMAssertionCreateWithName dynamically requests a system behavior from the power management system.
//
// It panics if IOPMAssertionCreateWithName is unavailable at run time;
// use [TryIOPMAssertionCreateWithName] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1557134-iopmassertioncreatewithname
func IOPMAssertionCreateWithName(AssertionType corefoundation.CFStringRef, AssertionLevel IOPMAssertionLevel, AssertionName corefoundation.CFStringRef, AssertionID *IOPMAssertionID) kernel.IOReturn {
	result, callErr := TryIOPMAssertionCreateWithName(AssertionType, AssertionLevel, AssertionName, AssertionID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMAssertionCreateWithProperties func(AssertionProperties corefoundation.CFDictionaryRef, AssertionID *IOPMAssertionID) kernel.IOReturn
var _iOPMAssertionCreateWithPropertiesErr error

// TryIOPMAssertionCreateWithProperties is like [IOPMAssertionCreateWithProperties] but returns an error
// instead of panicking if IOPMAssertionCreateWithProperties is unavailable at run time.
func TryIOPMAssertionCreateWithProperties(AssertionProperties corefoundation.CFDictionaryRef, AssertionID *IOPMAssertionID) (kernel.IOReturn, error) {
	if _iOPMAssertionCreateWithProperties == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMAssertionCreateWithProperties", "10.7", _iOPMAssertionCreateWithPropertiesErr)
	}
	return _iOPMAssertionCreateWithProperties(AssertionProperties, AssertionID), nil
}

// IOPMAssertionCreateWithProperties creates an IOPMAssertion with more flexibility than IOPMAssertionCreateWithDescription.
//
// It panics if IOPMAssertionCreateWithProperties is unavailable at run time;
// use [TryIOPMAssertionCreateWithProperties] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1557082-iopmassertioncreatewithpropertie
func IOPMAssertionCreateWithProperties(AssertionProperties corefoundation.CFDictionaryRef, AssertionID *IOPMAssertionID) kernel.IOReturn {
	result, callErr := TryIOPMAssertionCreateWithProperties(AssertionProperties, AssertionID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMAssertionDeclareUserActivity func(AssertionName corefoundation.CFStringRef, userType IOPMUserActiveType, AssertionID *IOPMAssertionID) kernel.IOReturn
var _iOPMAssertionDeclareUserActivityErr error

// TryIOPMAssertionDeclareUserActivity is like [IOPMAssertionDeclareUserActivity] but returns an error
// instead of panicking if IOPMAssertionDeclareUserActivity is unavailable at run time.
func TryIOPMAssertionDeclareUserActivity(AssertionName corefoundation.CFStringRef, userType IOPMUserActiveType, AssertionID *IOPMAssertionID) (kernel.IOReturn, error) {
	if _iOPMAssertionDeclareUserActivity == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMAssertionDeclareUserActivity", "10.7", _iOPMAssertionDeclareUserActivityErr)
	}
	return _iOPMAssertionDeclareUserActivity(AssertionName, userType, AssertionID), nil
}

// IOPMAssertionDeclareUserActivity declares that the user is active on the system.
//
// It panics if IOPMAssertionDeclareUserActivity is unavailable at run time;
// use [TryIOPMAssertionDeclareUserActivity] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1557127-iopmassertiondeclareuseractivity
func IOPMAssertionDeclareUserActivity(AssertionName corefoundation.CFStringRef, userType IOPMUserActiveType, AssertionID *IOPMAssertionID) kernel.IOReturn {
	result, callErr := TryIOPMAssertionDeclareUserActivity(AssertionName, userType, AssertionID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMAssertionRelease func(AssertionID IOPMAssertionID) kernel.IOReturn
var _iOPMAssertionReleaseErr error

// TryIOPMAssertionRelease is like [IOPMAssertionRelease] but returns an error
// instead of panicking if IOPMAssertionRelease is unavailable at run time.
func TryIOPMAssertionRelease(AssertionID IOPMAssertionID) (kernel.IOReturn, error) {
	if _iOPMAssertionRelease == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMAssertionRelease", "10.7", _iOPMAssertionReleaseErr)
	}
	return _iOPMAssertionRelease(AssertionID), nil
}

// IOPMAssertionRelease decrements the assertion's retain count.
//
// It panics if IOPMAssertionRelease is unavailable at run time;
// use [TryIOPMAssertionRelease] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1557090-iopmassertionrelease
func IOPMAssertionRelease(AssertionID IOPMAssertionID) kernel.IOReturn {
	result, callErr := TryIOPMAssertionRelease(AssertionID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMAssertionRetainSymbol uintptr
var _iOPMAssertionRetainErr error

// TryIOPMAssertionRetain is like [IOPMAssertionRetain] but returns an error
// instead of panicking if IOPMAssertionRetain is unavailable at run time.
func TryIOPMAssertionRetain(theAssertion IOPMAssertionID) error {
	if _iOPMAssertionRetainSymbol == 0 {
		return symbolCallError("IOPMAssertionRetain", "10.7", _iOPMAssertionRetainErr)
	}
	appleffi.Call1(_iOPMAssertionRetainSymbol, uintptr(theAssertion))
	return nil
}

// IOPMAssertionRetain increments the assertion's retain count.
//
// It panics if IOPMAssertionRetain is unavailable at run time;
// use [TryIOPMAssertionRetain] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1557071-iopmassertionretain
func IOPMAssertionRetain(theAssertion IOPMAssertionID) {
	if callErr := TryIOPMAssertionRetain(theAssertion); callErr != nil {
		panic(callErr)
	}
}

var _iOPMAssertionSetProperty func(theAssertion IOPMAssertionID, theProperty corefoundation.CFStringRef, theValue corefoundation.CFTypeRef) kernel.IOReturn
var _iOPMAssertionSetPropertyErr error

// TryIOPMAssertionSetProperty is like [IOPMAssertionSetProperty] but returns an error
// instead of panicking if IOPMAssertionSetProperty is unavailable at run time.
func TryIOPMAssertionSetProperty(theAssertion IOPMAssertionID, theProperty corefoundation.CFStringRef, theValue corefoundation.CFTypeRef) (kernel.IOReturn, error) {
	if _iOPMAssertionSetProperty == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMAssertionSetProperty", "10.7", _iOPMAssertionSetPropertyErr)
	}
	return _iOPMAssertionSetProperty(theAssertion, theProperty, theValue), nil
}

// IOPMAssertionSetProperty sets a property in the assertion.
//
// It panics if IOPMAssertionSetProperty is unavailable at run time;
// use [TryIOPMAssertionSetProperty] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1557107-iopmassertionsetproperty
func IOPMAssertionSetProperty(theAssertion IOPMAssertionID, theProperty corefoundation.CFStringRef, theValue corefoundation.CFTypeRef) kernel.IOReturn {
	result, callErr := TryIOPMAssertionSetProperty(theAssertion, theProperty, theValue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMCancelScheduledPowerEvent func(time_to_wake corefoundation.CFDateRef, my_id corefoundation.CFStringRef, type_ corefoundation.CFStringRef) kernel.IOReturn
var _iOPMCancelScheduledPowerEventErr error

// TryIOPMCancelScheduledPowerEvent is like [IOPMCancelScheduledPowerEvent] but returns an error
// instead of panicking if IOPMCancelScheduledPowerEvent is unavailable at run time.
func TryIOPMCancelScheduledPowerEvent(time_to_wake corefoundation.CFDateRef, my_id corefoundation.CFStringRef, type_ corefoundation.CFStringRef) (kernel.IOReturn, error) {
	if _iOPMCancelScheduledPowerEvent == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMCancelScheduledPowerEvent", "10.3", _iOPMCancelScheduledPowerEventErr)
	}
	return _iOPMCancelScheduledPowerEvent(time_to_wake, my_id, type_), nil
}

// IOPMCancelScheduledPowerEvent cancel a previously scheduled power event.
//
// It panics if IOPMCancelScheduledPowerEvent is unavailable at run time;
// use [TryIOPMCancelScheduledPowerEvent] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/iokit/1557116-iopmcancelscheduledpowerevent
func IOPMCancelScheduledPowerEvent(time_to_wake corefoundation.CFDateRef, my_id corefoundation.CFStringRef, type_ corefoundation.CFStringRef) kernel.IOReturn {
	result, callErr := TryIOPMCancelScheduledPowerEvent(time_to_wake, my_id, type_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMCopyAssertionsByProcess func(AssertionsByPID *corefoundation.CFDictionaryRef) kernel.IOReturn
var _iOPMCopyAssertionsByProcessErr error

// TryIOPMCopyAssertionsByProcess is like [IOPMCopyAssertionsByProcess] but returns an error
// instead of panicking if IOPMCopyAssertionsByProcess is unavailable at run time.
func TryIOPMCopyAssertionsByProcess(AssertionsByPID *corefoundation.CFDictionaryRef) (kernel.IOReturn, error) {
	if _iOPMCopyAssertionsByProcess == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMCopyAssertionsByProcess", "10.7", _iOPMCopyAssertionsByProcessErr)
	}
	return _iOPMCopyAssertionsByProcess(AssertionsByPID), nil
}

// IOPMCopyAssertionsByProcess returns a dictionary listing all assertions, grouped by their owning process.
//
// It panics if IOPMCopyAssertionsByProcess is unavailable at run time;
// use [TryIOPMCopyAssertionsByProcess] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1557130-iopmcopyassertionsbyprocess
func IOPMCopyAssertionsByProcess(AssertionsByPID *corefoundation.CFDictionaryRef) kernel.IOReturn {
	result, callErr := TryIOPMCopyAssertionsByProcess(AssertionsByPID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMCopyAssertionsStatus func(AssertionsStatus *corefoundation.CFDictionaryRef) kernel.IOReturn
var _iOPMCopyAssertionsStatusErr error

// TryIOPMCopyAssertionsStatus is like [IOPMCopyAssertionsStatus] but returns an error
// instead of panicking if IOPMCopyAssertionsStatus is unavailable at run time.
func TryIOPMCopyAssertionsStatus(AssertionsStatus *corefoundation.CFDictionaryRef) (kernel.IOReturn, error) {
	if _iOPMCopyAssertionsStatus == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMCopyAssertionsStatus", "10.7", _iOPMCopyAssertionsStatusErr)
	}
	return _iOPMCopyAssertionsStatus(AssertionsStatus), nil
}

// IOPMCopyAssertionsStatus returns a list of available assertions and their system-wide levels.
//
// It panics if IOPMCopyAssertionsStatus is unavailable at run time;
// use [TryIOPMCopyAssertionsStatus] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1557072-iopmcopyassertionsstatus
func IOPMCopyAssertionsStatus(AssertionsStatus *corefoundation.CFDictionaryRef) kernel.IOReturn {
	result, callErr := TryIOPMCopyAssertionsStatus(AssertionsStatus)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMCopyBatteryInfo func(masterPort uint32, info *corefoundation.CFArrayRef) kernel.IOReturn
var _iOPMCopyBatteryInfoErr error

// TryIOPMCopyBatteryInfo is like [IOPMCopyBatteryInfo] but returns an error
// instead of panicking if IOPMCopyBatteryInfo is unavailable at run time.
func TryIOPMCopyBatteryInfo(masterPort uint32, info *corefoundation.CFArrayRef) (kernel.IOReturn, error) {
	if _iOPMCopyBatteryInfo == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMCopyBatteryInfo", "10.0", _iOPMCopyBatteryInfoErr)
	}
	return _iOPMCopyBatteryInfo(masterPort, info), nil
}

// IOPMCopyBatteryInfo request raw battery data from the system.
//
// It panics if IOPMCopyBatteryInfo is unavailable at run time;
// use [TryIOPMCopyBatteryInfo] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1557138-iopmcopybatteryinfo
func IOPMCopyBatteryInfo(masterPort uint32, info *corefoundation.CFArrayRef) kernel.IOReturn {
	result, callErr := TryIOPMCopyBatteryInfo(masterPort, info)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMCopyCPUPowerStatus func(cpuPowerStatus *corefoundation.CFDictionaryRef) kernel.IOReturn
var _iOPMCopyCPUPowerStatusErr error

// TryIOPMCopyCPUPowerStatus is like [IOPMCopyCPUPowerStatus] but returns an error
// instead of panicking if IOPMCopyCPUPowerStatus is unavailable at run time.
func TryIOPMCopyCPUPowerStatus(cpuPowerStatus *corefoundation.CFDictionaryRef) (kernel.IOReturn, error) {
	if _iOPMCopyCPUPowerStatus == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMCopyCPUPowerStatus", "10.7", _iOPMCopyCPUPowerStatusErr)
	}
	return _iOPMCopyCPUPowerStatus(cpuPowerStatus), nil
}

// IOPMCopyCPUPowerStatus copy status of all current CPU power levels.
//
// It panics if IOPMCopyCPUPowerStatus is unavailable at run time;
// use [TryIOPMCopyCPUPowerStatus] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1557079-iopmcopycpupowerstatus
func IOPMCopyCPUPowerStatus(cpuPowerStatus *corefoundation.CFDictionaryRef) kernel.IOReturn {
	result, callErr := TryIOPMCopyCPUPowerStatus(cpuPowerStatus)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMCopyScheduledPowerEventsSymbol uintptr
var _iOPMCopyScheduledPowerEventsErr error

// TryIOPMCopyScheduledPowerEvents is like [IOPMCopyScheduledPowerEvents] but returns an error
// instead of panicking if IOPMCopyScheduledPowerEvents is unavailable at run time.
func TryIOPMCopyScheduledPowerEvents() (corefoundation.CFArrayRef, error) {
	if _iOPMCopyScheduledPowerEventsSymbol == 0 {
		return *new(corefoundation.CFArrayRef), symbolCallError("IOPMCopyScheduledPowerEvents", "10.3", _iOPMCopyScheduledPowerEventsErr)
	}
	_r1 := appleffi.Call0(_iOPMCopyScheduledPowerEventsSymbol)
	return corefoundation.CFArrayRef(_r1), nil
}

// IOPMCopyScheduledPowerEvents list all scheduled system power events
//
// It panics if IOPMCopyScheduledPowerEvents is unavailable at run time;
// use [TryIOPMCopyScheduledPowerEvents] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/iokit/1557109-iopmcopyscheduledpowerevents
func IOPMCopyScheduledPowerEvents() corefoundation.CFArrayRef {
	result, callErr := TryIOPMCopyScheduledPowerEvents()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMDeclareNetworkClientActivity func(AssertionName corefoundation.CFStringRef, AssertionID *IOPMAssertionID) kernel.IOReturn
var _iOPMDeclareNetworkClientActivityErr error

// TryIOPMDeclareNetworkClientActivity is like [IOPMDeclareNetworkClientActivity] but returns an error
// instead of panicking if IOPMDeclareNetworkClientActivity is unavailable at run time.
func TryIOPMDeclareNetworkClientActivity(AssertionName corefoundation.CFStringRef, AssertionID *IOPMAssertionID) (kernel.IOReturn, error) {
	if _iOPMDeclareNetworkClientActivity == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMDeclareNetworkClientActivity", "10.9", _iOPMDeclareNetworkClientActivityErr)
	}
	return _iOPMDeclareNetworkClientActivity(AssertionName, AssertionID), nil
}

// IOPMDeclareNetworkClientActivity.
//
// It panics if IOPMDeclareNetworkClientActivity is unavailable at run time;
// use [TryIOPMDeclareNetworkClientActivity] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/iokit/1557137-iopmdeclarenetworkclientactivity
func IOPMDeclareNetworkClientActivity(AssertionName corefoundation.CFStringRef, AssertionID *IOPMAssertionID) kernel.IOReturn {
	result, callErr := TryIOPMDeclareNetworkClientActivity(AssertionName, AssertionID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMFindPowerManagementSymbol uintptr
var _iOPMFindPowerManagementErr error

// TryIOPMFindPowerManagement is like [IOPMFindPowerManagement] but returns an error
// instead of panicking if IOPMFindPowerManagement is unavailable at run time.
func TryIOPMFindPowerManagement(master_device_port uint32) (uint32, error) {
	if _iOPMFindPowerManagementSymbol == 0 {
		return 0, symbolCallError("IOPMFindPowerManagement", "10.0", _iOPMFindPowerManagementErr)
	}
	_r1 := appleffi.Call1(_iOPMFindPowerManagementSymbol, uintptr(master_device_port))
	return uint32(_r1), nil
}

// IOPMFindPowerManagement finds the Root Power Domain IOService.
//
// It panics if IOPMFindPowerManagement is unavailable at run time;
// use [TryIOPMFindPowerManagement] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1557133-iopmfindpowermanagement
func IOPMFindPowerManagement(master_device_port uint32) uint32 {
	result, callErr := TryIOPMFindPowerManagement(master_device_port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMGetAggressiveness func(fb uint32, type_ uint, aggressiveness *uint) kernel.IOReturn
var _iOPMGetAggressivenessErr error

// TryIOPMGetAggressiveness is like [IOPMGetAggressiveness] but returns an error
// instead of panicking if IOPMGetAggressiveness is unavailable at run time.
func TryIOPMGetAggressiveness(fb uint32, type_ uint, aggressiveness *uint) (kernel.IOReturn, error) {
	if _iOPMGetAggressiveness == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMGetAggressiveness", "10.0", _iOPMGetAggressivenessErr)
	}
	return _iOPMGetAggressiveness(fb, type_, aggressiveness), nil
}

// IOPMGetAggressiveness retrieves the current value of one of the aggressiveness factors in IOKit Power Management.
//
// It panics if IOPMGetAggressiveness is unavailable at run time;
// use [TryIOPMGetAggressiveness] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1557117-iopmgetaggressiveness
func IOPMGetAggressiveness(fb uint32, type_ uint, aggressiveness *uint) kernel.IOReturn {
	result, callErr := TryIOPMGetAggressiveness(fb, type_, aggressiveness)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMGetThermalWarningLevel func(thermalLevel *uint32) kernel.IOReturn
var _iOPMGetThermalWarningLevelErr error

// TryIOPMGetThermalWarningLevel is like [IOPMGetThermalWarningLevel] but returns an error
// instead of panicking if IOPMGetThermalWarningLevel is unavailable at run time.
func TryIOPMGetThermalWarningLevel(thermalLevel *uint32) (kernel.IOReturn, error) {
	if _iOPMGetThermalWarningLevel == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMGetThermalWarningLevel", "10.7", _iOPMGetThermalWarningLevelErr)
	}
	return _iOPMGetThermalWarningLevel(thermalLevel), nil
}

// IOPMGetThermalWarningLevel get thermal warning level of the system.
//
// It panics if IOPMGetThermalWarningLevel is unavailable at run time;
// use [TryIOPMGetThermalWarningLevel] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1557103-iopmgetthermalwarninglevel
func IOPMGetThermalWarningLevel(thermalLevel *uint32) kernel.IOReturn {
	result, callErr := TryIOPMGetThermalWarningLevel(thermalLevel)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMSchedulePowerEvent func(time_to_wake corefoundation.CFDateRef, my_id corefoundation.CFStringRef, type_ corefoundation.CFStringRef) kernel.IOReturn
var _iOPMSchedulePowerEventErr error

// TryIOPMSchedulePowerEvent is like [IOPMSchedulePowerEvent] but returns an error
// instead of panicking if IOPMSchedulePowerEvent is unavailable at run time.
func TryIOPMSchedulePowerEvent(time_to_wake corefoundation.CFDateRef, my_id corefoundation.CFStringRef, type_ corefoundation.CFStringRef) (kernel.IOReturn, error) {
	if _iOPMSchedulePowerEvent == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMSchedulePowerEvent", "10.3", _iOPMSchedulePowerEventErr)
	}
	return _iOPMSchedulePowerEvent(time_to_wake, my_id, type_), nil
}

// IOPMSchedulePowerEvent schedule the machine to wake from sleep, power on, go to sleep, or shutdown.
//
// It panics if IOPMSchedulePowerEvent is unavailable at run time;
// use [TryIOPMSchedulePowerEvent] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/iokit/1557076-iopmschedulepowerevent
func IOPMSchedulePowerEvent(time_to_wake corefoundation.CFDateRef, my_id corefoundation.CFStringRef, type_ corefoundation.CFStringRef) kernel.IOReturn {
	result, callErr := TryIOPMSchedulePowerEvent(time_to_wake, my_id, type_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMSetAggressiveness func(fb uint32, type_ uint, aggressiveness uint) kernel.IOReturn
var _iOPMSetAggressivenessErr error

// TryIOPMSetAggressiveness is like [IOPMSetAggressiveness] but returns an error
// instead of panicking if IOPMSetAggressiveness is unavailable at run time.
func TryIOPMSetAggressiveness(fb uint32, type_ uint, aggressiveness uint) (kernel.IOReturn, error) {
	if _iOPMSetAggressiveness == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMSetAggressiveness", "10.0", _iOPMSetAggressivenessErr)
	}
	return _iOPMSetAggressiveness(fb, type_, aggressiveness), nil
}

// IOPMSetAggressiveness sets one of the aggressiveness factors in IOKit Power Management.
//
// It panics if IOPMSetAggressiveness is unavailable at run time;
// use [TryIOPMSetAggressiveness] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1557098-iopmsetaggressiveness
func IOPMSetAggressiveness(fb uint32, type_ uint, aggressiveness uint) kernel.IOReturn {
	result, callErr := TryIOPMSetAggressiveness(fb, type_, aggressiveness)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMSleepEnabledSymbol uintptr
var _iOPMSleepEnabledErr error

// TryIOPMSleepEnabled is like [IOPMSleepEnabled] but returns an error
// instead of panicking if IOPMSleepEnabled is unavailable at run time.
func TryIOPMSleepEnabled() (int32, error) {
	if _iOPMSleepEnabledSymbol == 0 {
		return 0, symbolCallError("IOPMSleepEnabled", "10.0", _iOPMSleepEnabledErr)
	}
	_r1 := appleffi.Call0(_iOPMSleepEnabledSymbol)
	return int32(_r1), nil
}

// IOPMSleepEnabled tells whether the system supports full sleep, or just doze
//
// It panics if IOPMSleepEnabled is unavailable at run time;
// use [TryIOPMSleepEnabled] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1557074-iopmsleepenabled
func IOPMSleepEnabled() int32 {
	result, callErr := TryIOPMSleepEnabled()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPMSleepSystem func(fb uint32) kernel.IOReturn
var _iOPMSleepSystemErr error

// TryIOPMSleepSystem is like [IOPMSleepSystem] but returns an error
// instead of panicking if IOPMSleepSystem is unavailable at run time.
func TryIOPMSleepSystem(fb uint32) (kernel.IOReturn, error) {
	if _iOPMSleepSystem == nil {
		return *new(kernel.IOReturn), symbolCallError("IOPMSleepSystem", "10.0", _iOPMSleepSystemErr)
	}
	return _iOPMSleepSystem(fb), nil
}

// IOPMSleepSystem request that the system initiate sleep.
//
// It panics if IOPMSleepSystem is unavailable at run time;
// use [TryIOPMSleepSystem] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1557121-iopmsleepsystem
func IOPMSleepSystem(fb uint32) kernel.IOReturn {
	result, callErr := TryIOPMSleepSystem(fb)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPSCopyExternalPowerAdapterDetailsSymbol uintptr
var _iOPSCopyExternalPowerAdapterDetailsErr error

// TryIOPSCopyExternalPowerAdapterDetails is like [IOPSCopyExternalPowerAdapterDetails] but returns an error
// instead of panicking if IOPSCopyExternalPowerAdapterDetails is unavailable at run time.
func TryIOPSCopyExternalPowerAdapterDetails() (corefoundation.CFDictionaryRef, error) {
	if _iOPSCopyExternalPowerAdapterDetailsSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("IOPSCopyExternalPowerAdapterDetails", "10.6", _iOPSCopyExternalPowerAdapterDetailsErr)
	}
	_r1 := appleffi.Call0(_iOPSCopyExternalPowerAdapterDetailsSymbol)
	return corefoundation.CFDictionaryRef(_r1), nil
}

// IOPSCopyExternalPowerAdapterDetails returns a CFDictionary that describes the attached (AC) external power adapter (if any external power adapter is attached.
//
// It panics if IOPSCopyExternalPowerAdapterDetails is unavailable at run time;
// use [TryIOPSCopyExternalPowerAdapterDetails] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1523866-iopscopyexternalpoweradapterdeta
func IOPSCopyExternalPowerAdapterDetails() corefoundation.CFDictionaryRef {
	result, callErr := TryIOPSCopyExternalPowerAdapterDetails()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPSCopyPowerSourcesInfo func() corefoundation.CFTypeRef
var _iOPSCopyPowerSourcesInfoErr error

// TryIOPSCopyPowerSourcesInfo is like [IOPSCopyPowerSourcesInfo] but returns an error
// instead of panicking if IOPSCopyPowerSourcesInfo is unavailable at run time.
func TryIOPSCopyPowerSourcesInfo() (corefoundation.CFTypeRef, error) {
	if _iOPSCopyPowerSourcesInfo == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOPSCopyPowerSourcesInfo", "10.2", _iOPSCopyPowerSourcesInfoErr)
	}
	return _iOPSCopyPowerSourcesInfo(), nil
}

// IOPSCopyPowerSourcesInfo returns a blob of Power Source information in an opaque CFTypeRef.
//
// It panics if IOPSCopyPowerSourcesInfo is unavailable at run time;
// use [TryIOPSCopyPowerSourcesInfo] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/iokit/1523839-iopscopypowersourcesinfo
func IOPSCopyPowerSourcesInfo() corefoundation.CFTypeRef {
	result, callErr := TryIOPSCopyPowerSourcesInfo()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPSCopyPowerSourcesList func(blob corefoundation.CFTypeRef) corefoundation.CFArrayRef
var _iOPSCopyPowerSourcesListErr error

// TryIOPSCopyPowerSourcesList is like [IOPSCopyPowerSourcesList] but returns an error
// instead of panicking if IOPSCopyPowerSourcesList is unavailable at run time.
func TryIOPSCopyPowerSourcesList(blob corefoundation.CFTypeRef) (corefoundation.CFArrayRef, error) {
	if _iOPSCopyPowerSourcesList == nil {
		return *new(corefoundation.CFArrayRef), symbolCallError("IOPSCopyPowerSourcesList", "10.2", _iOPSCopyPowerSourcesListErr)
	}
	return _iOPSCopyPowerSourcesList(blob), nil
}

// IOPSCopyPowerSourcesList returns a CFArray of Power Source handles, each of type CFTypeRef.
//
// It panics if IOPSCopyPowerSourcesList is unavailable at run time;
// use [TryIOPSCopyPowerSourcesList] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/iokit/1523856-iopscopypowersourceslist
func IOPSCopyPowerSourcesList(blob corefoundation.CFTypeRef) corefoundation.CFArrayRef {
	result, callErr := TryIOPSCopyPowerSourcesList(blob)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPSCreateLimitedPowerNotificationSymbol uintptr
var _iOPSCreateLimitedPowerNotificationErr error

// TryIOPSCreateLimitedPowerNotification is like [IOPSCreateLimitedPowerNotification] but returns an error
// instead of panicking if IOPSCreateLimitedPowerNotification is unavailable at run time.
func TryIOPSCreateLimitedPowerNotification(callback unsafe.Pointer, context unsafe.Pointer) (corefoundation.CFRunLoopSourceRef, error) {
	if _iOPSCreateLimitedPowerNotificationSymbol == 0 {
		return *new(corefoundation.CFRunLoopSourceRef), symbolCallError("IOPSCreateLimitedPowerNotification", "10.9", _iOPSCreateLimitedPowerNotificationErr)
	}
	_r1 := appleffi.Call2(_iOPSCreateLimitedPowerNotificationSymbol, uintptr(callback), uintptr(context))
	return corefoundation.CFRunLoopSourceRef(_r1), nil
}

// IOPSCreateLimitedPowerNotification.
//
// It panics if IOPSCreateLimitedPowerNotification is unavailable at run time;
// use [TryIOPSCreateLimitedPowerNotification] to get an error instead.
//
// Introduced in macOS 10.9.
//
// See: https://developer.apple.com/documentation/iokit/1523865-iopscreatelimitedpowernotificati
func IOPSCreateLimitedPowerNotification(callback unsafe.Pointer, context unsafe.Pointer) corefoundation.CFRunLoopSourceRef {
	result, callErr := TryIOPSCreateLimitedPowerNotification(callback, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPSGetBatteryWarningLevelSymbol uintptr
var _iOPSGetBatteryWarningLevelErr error

// TryIOPSGetBatteryWarningLevel is like [IOPSGetBatteryWarningLevel] but returns an error
// instead of panicking if IOPSGetBatteryWarningLevel is unavailable at run time.
func TryIOPSGetBatteryWarningLevel() (IOPSLowBatteryWarningLevel, error) {
	if _iOPSGetBatteryWarningLevelSymbol == 0 {
		return *new(IOPSLowBatteryWarningLevel), symbolCallError("IOPSGetBatteryWarningLevel", "10.6", _iOPSGetBatteryWarningLevelErr)
	}
	_r1 := appleffi.Call0(_iOPSGetBatteryWarningLevelSymbol)
	return IOPSLowBatteryWarningLevel(_r1), nil
}

// IOPSGetBatteryWarningLevel indicates whether the system is at a low battery warning level.
//
// It panics if IOPSGetBatteryWarningLevel is unavailable at run time;
// use [TryIOPSGetBatteryWarningLevel] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1523851-iopsgetbatterywarninglevel
func IOPSGetBatteryWarningLevel() IOPSLowBatteryWarningLevel {
	result, callErr := TryIOPSGetBatteryWarningLevel()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPSGetPowerSourceDescription func(blob corefoundation.CFTypeRef, ps corefoundation.CFTypeRef) corefoundation.CFDictionaryRef
var _iOPSGetPowerSourceDescriptionErr error

// TryIOPSGetPowerSourceDescription is like [IOPSGetPowerSourceDescription] but returns an error
// instead of panicking if IOPSGetPowerSourceDescription is unavailable at run time.
func TryIOPSGetPowerSourceDescription(blob corefoundation.CFTypeRef, ps corefoundation.CFTypeRef) (corefoundation.CFDictionaryRef, error) {
	if _iOPSGetPowerSourceDescription == nil {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("IOPSGetPowerSourceDescription", "10.2", _iOPSGetPowerSourceDescriptionErr)
	}
	return _iOPSGetPowerSourceDescription(blob, ps), nil
}

// IOPSGetPowerSourceDescription returns a CFDictionary with readable information about the specific power source.
//
// It panics if IOPSGetPowerSourceDescription is unavailable at run time;
// use [TryIOPSGetPowerSourceDescription] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/iokit/1523867-iopsgetpowersourcedescription
func IOPSGetPowerSourceDescription(blob corefoundation.CFTypeRef, ps corefoundation.CFTypeRef) corefoundation.CFDictionaryRef {
	result, callErr := TryIOPSGetPowerSourceDescription(blob, ps)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPSGetProvidingPowerSourceType func(snapshot corefoundation.CFTypeRef) corefoundation.CFStringRef
var _iOPSGetProvidingPowerSourceTypeErr error

// TryIOPSGetProvidingPowerSourceType is like [IOPSGetProvidingPowerSourceType] but returns an error
// instead of panicking if IOPSGetProvidingPowerSourceType is unavailable at run time.
func TryIOPSGetProvidingPowerSourceType(snapshot corefoundation.CFTypeRef) (corefoundation.CFStringRef, error) {
	if _iOPSGetProvidingPowerSourceType == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("IOPSGetProvidingPowerSourceType", "10.7", _iOPSGetProvidingPowerSourceTypeErr)
	}
	return _iOPSGetProvidingPowerSourceType(snapshot), nil
}

// IOPSGetProvidingPowerSourceType.
//
// It panics if IOPSGetProvidingPowerSourceType is unavailable at run time;
// use [TryIOPSGetProvidingPowerSourceType] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1523858-iopsgetprovidingpowersourcetype
func IOPSGetProvidingPowerSourceType(snapshot corefoundation.CFTypeRef) corefoundation.CFStringRef {
	result, callErr := TryIOPSGetProvidingPowerSourceType(snapshot)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPSGetTimeRemainingEstimate func() corefoundation.CFTimeInterval
var _iOPSGetTimeRemainingEstimateErr error

// TryIOPSGetTimeRemainingEstimate is like [IOPSGetTimeRemainingEstimate] but returns an error
// instead of panicking if IOPSGetTimeRemainingEstimate is unavailable at run time.
func TryIOPSGetTimeRemainingEstimate() (corefoundation.CFTimeInterval, error) {
	if _iOPSGetTimeRemainingEstimate == nil {
		return *new(corefoundation.CFTimeInterval), symbolCallError("IOPSGetTimeRemainingEstimate", "10.7", _iOPSGetTimeRemainingEstimateErr)
	}
	return _iOPSGetTimeRemainingEstimate(), nil
}

// IOPSGetTimeRemainingEstimate returns the estimated minutes remaining until all power sources (battery and/or UPS's) are empty, or returns kIOPSTimeRemainingUnlimited if attached to an unlimited power source.
//
// It panics if IOPSGetTimeRemainingEstimate is unavailable at run time;
// use [TryIOPSGetTimeRemainingEstimate] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1523835-iopsgettimeremainingestimate
func IOPSGetTimeRemainingEstimate() corefoundation.CFTimeInterval {
	result, callErr := TryIOPSGetTimeRemainingEstimate()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOPSNotificationCreateRunLoopSourceSymbol uintptr
var _iOPSNotificationCreateRunLoopSourceErr error

// TryIOPSNotificationCreateRunLoopSource is like [IOPSNotificationCreateRunLoopSource] but returns an error
// instead of panicking if IOPSNotificationCreateRunLoopSource is unavailable at run time.
func TryIOPSNotificationCreateRunLoopSource(callback unsafe.Pointer, context unsafe.Pointer) (corefoundation.CFRunLoopSourceRef, error) {
	if _iOPSNotificationCreateRunLoopSourceSymbol == 0 {
		return *new(corefoundation.CFRunLoopSourceRef), symbolCallError("IOPSNotificationCreateRunLoopSource", "10.2", _iOPSNotificationCreateRunLoopSourceErr)
	}
	_r1 := appleffi.Call2(_iOPSNotificationCreateRunLoopSourceSymbol, uintptr(callback), uintptr(context))
	return corefoundation.CFRunLoopSourceRef(_r1), nil
}

// IOPSNotificationCreateRunLoopSource returns a CFRunLoopSourceRef that notifies the caller when power source information changes.
//
// It panics if IOPSNotificationCreateRunLoopSource is unavailable at run time;
// use [TryIOPSNotificationCreateRunLoopSource] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/iokit/1523868-iopsnotificationcreaterunloopsou
func IOPSNotificationCreateRunLoopSource(callback unsafe.Pointer, context unsafe.Pointer) corefoundation.CFRunLoopSourceRef {
	result, callErr := TryIOPSNotificationCreateRunLoopSource(callback, context)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegisterApp func(refcon uintptr, theDriver uint32, thePortRef *IONotificationPortRef, callback unsafe.Pointer, notifier *uint32) uint32
var _iORegisterAppErr error

// TryIORegisterApp is like [IORegisterApp] but returns an error
// instead of panicking if IORegisterApp is unavailable at run time.
func TryIORegisterApp(refcon uintptr, theDriver uint32, thePortRef *IONotificationPortRef, callback IOServiceInterestCallback, notifier *uint32) (uint32, error) {
	if _iORegisterApp == nil {
		return 0, symbolCallError("IORegisterApp", "10.0", _iORegisterAppErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer, blockArg1 uint32, blockArg2 uint32, blockArg3 unsafe.Pointer) {
		callback(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _iORegisterApp(refcon, theDriver, thePortRef, _block0, notifier), nil
}

// IORegisterApp connects the caller to an IOService for the purpose of receiving power state change notifications for the device controlled by the IOService.
//
// It panics if IORegisterApp is unavailable at run time;
// use [TryIORegisterApp] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/iokit/1557102-ioregisterapp
func IORegisterApp(refcon uintptr, theDriver uint32, thePortRef *IONotificationPortRef, callback IOServiceInterestCallback, notifier *uint32) uint32 {
	result, callErr := TryIORegisterApp(refcon, theDriver, thePortRef, callback, notifier)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegisterForSystemPower func(refcon uintptr, thePortRef *IONotificationPortRef, callback unsafe.Pointer, notifier *uint32) uint32
var _iORegisterForSystemPowerErr error

// TryIORegisterForSystemPower is like [IORegisterForSystemPower] but returns an error
// instead of panicking if IORegisterForSystemPower is unavailable at run time.
func TryIORegisterForSystemPower(refcon uintptr, thePortRef *IONotificationPortRef, callback IOServiceInterestCallback, notifier *uint32) (uint32, error) {
	if _iORegisterForSystemPower == nil {
		return 0, symbolCallError("IORegisterForSystemPower", "10.0", _iORegisterForSystemPowerErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer, blockArg1 uint32, blockArg2 uint32, blockArg3 unsafe.Pointer) {
		callback(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _iORegisterForSystemPower(refcon, thePortRef, _block0, notifier), nil
}

// IORegisterForSystemPower connects the caller to the Root Power Domain IOService for the purpose of receiving sleep & wake notifications for the system.
//
// It panics if IORegisterForSystemPower is unavailable at run time;
// use [TryIORegisterForSystemPower] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1557114-ioregisterforsystempower
func IORegisterForSystemPower(refcon uintptr, thePortRef *IONotificationPortRef, callback IOServiceInterestCallback, notifier *uint32) uint32 {
	result, callErr := TryIORegisterForSystemPower(refcon, thePortRef, callback, notifier)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryCreateIterator func(mainPort uint32, plane unsafe.Pointer, options uint32, iterator *uint32) int32
var _iORegistryCreateIteratorErr error

// TryIORegistryCreateIterator is like [IORegistryCreateIterator] but returns an error
// instead of panicking if IORegistryCreateIterator is unavailable at run time.
func TryIORegistryCreateIterator(mainPort uint32, plane unsafe.Pointer, options uint32, iterator *uint32) (int32, error) {
	if _iORegistryCreateIterator == nil {
		return 0, symbolCallError("IORegistryCreateIterator", "10.0", _iORegistryCreateIteratorErr)
	}
	return _iORegistryCreateIterator(mainPort, plane, options, iterator), nil
}

// IORegistryCreateIterator create an iterator rooted at the registry root.
//
// It panics if IORegistryCreateIterator is unavailable at run time;
// use [TryIORegistryCreateIterator] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514238-ioregistrycreateiterator
func IORegistryCreateIterator(mainPort uint32, plane unsafe.Pointer, options uint32, iterator *uint32) int32 {
	result, callErr := TryIORegistryCreateIterator(mainPort, plane, options, iterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryCopyFromPathSymbol uintptr
var _iORegistryEntryCopyFromPathErr error

// TryIORegistryEntryCopyFromPath is like [IORegistryEntryCopyFromPath] but returns an error
// instead of panicking if IORegistryEntryCopyFromPath is unavailable at run time.
func TryIORegistryEntryCopyFromPath(mainPort uint32, path corefoundation.CFStringRef) (uint32, error) {
	if _iORegistryEntryCopyFromPathSymbol == 0 {
		return 0, symbolCallError("IORegistryEntryCopyFromPath", "10.11", _iORegistryEntryCopyFromPathErr)
	}
	_r1 := appleffi.Call2(_iORegistryEntryCopyFromPathSymbol, uintptr(mainPort), uintptr(path))
	return uint32(_r1), nil
}

// IORegistryEntryCopyFromPath.
//
// It panics if IORegistryEntryCopyFromPath is unavailable at run time;
// use [TryIORegistryEntryCopyFromPath] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/iokit/1514248-ioregistryentrycopyfrompath
func IORegistryEntryCopyFromPath(mainPort uint32, path corefoundation.CFStringRef) uint32 {
	result, callErr := TryIORegistryEntryCopyFromPath(mainPort, path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryCopyPath func(entry uint32, plane unsafe.Pointer) corefoundation.CFStringRef
var _iORegistryEntryCopyPathErr error

// TryIORegistryEntryCopyPath is like [IORegistryEntryCopyPath] but returns an error
// instead of panicking if IORegistryEntryCopyPath is unavailable at run time.
func TryIORegistryEntryCopyPath(entry uint32, plane unsafe.Pointer) (corefoundation.CFStringRef, error) {
	if _iORegistryEntryCopyPath == nil {
		return *new(corefoundation.CFStringRef), symbolCallError("IORegistryEntryCopyPath", "10.11", _iORegistryEntryCopyPathErr)
	}
	return _iORegistryEntryCopyPath(entry, plane), nil
}

// IORegistryEntryCopyPath.
//
// It panics if IORegistryEntryCopyPath is unavailable at run time;
// use [TryIORegistryEntryCopyPath] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/iokit/1514853-ioregistryentrycopypath
func IORegistryEntryCopyPath(entry uint32, plane unsafe.Pointer) corefoundation.CFStringRef {
	result, callErr := TryIORegistryEntryCopyPath(entry, plane)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryCreateCFPropertiesSymbol uintptr
var _iORegistryEntryCreateCFPropertiesErr error

// TryIORegistryEntryCreateCFProperties is like [IORegistryEntryCreateCFProperties] but returns an error
// instead of panicking if IORegistryEntryCreateCFProperties is unavailable at run time.
func TryIORegistryEntryCreateCFProperties(entry uint32, properties *corefoundation.CFMutableDictionaryRef, allocator corefoundation.CFAllocatorRef, options uint32) (int32, error) {
	if _iORegistryEntryCreateCFPropertiesSymbol == 0 {
		return 0, symbolCallError("IORegistryEntryCreateCFProperties", "10.0", _iORegistryEntryCreateCFPropertiesErr)
	}
	_r1 := appleffi.Call4(_iORegistryEntryCreateCFPropertiesSymbol, uintptr(entry), uintptr(unsafe.Pointer(properties)), uintptr(allocator), uintptr(options))
	return int32(_r1), nil
}

// IORegistryEntryCreateCFProperties create a CF dictionary representation of a registry entry's property table.
//
// It panics if IORegistryEntryCreateCFProperties is unavailable at run time;
// use [TryIORegistryEntryCreateCFProperties] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514310-ioregistryentrycreatecfpropertie
func IORegistryEntryCreateCFProperties(entry uint32, properties *corefoundation.CFMutableDictionaryRef, allocator corefoundation.CFAllocatorRef, options uint32) int32 {
	result, callErr := TryIORegistryEntryCreateCFProperties(entry, properties, allocator, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryCreateCFProperty func(entry uint32, key corefoundation.CFStringRef, allocator corefoundation.CFAllocatorRef, options uint32) corefoundation.CFTypeRef
var _iORegistryEntryCreateCFPropertyErr error

// TryIORegistryEntryCreateCFProperty is like [IORegistryEntryCreateCFProperty] but returns an error
// instead of panicking if IORegistryEntryCreateCFProperty is unavailable at run time.
func TryIORegistryEntryCreateCFProperty(entry uint32, key corefoundation.CFStringRef, allocator corefoundation.CFAllocatorRef, options uint32) (corefoundation.CFTypeRef, error) {
	if _iORegistryEntryCreateCFProperty == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IORegistryEntryCreateCFProperty", "10.0", _iORegistryEntryCreateCFPropertyErr)
	}
	return _iORegistryEntryCreateCFProperty(entry, key, allocator, options), nil
}

// IORegistryEntryCreateCFProperty create a CF representation of a registry entry's property.
//
// It panics if IORegistryEntryCreateCFProperty is unavailable at run time;
// use [TryIORegistryEntryCreateCFProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514293-ioregistryentrycreatecfproperty
func IORegistryEntryCreateCFProperty(entry uint32, key corefoundation.CFStringRef, allocator corefoundation.CFAllocatorRef, options uint32) corefoundation.CFTypeRef {
	result, callErr := TryIORegistryEntryCreateCFProperty(entry, key, allocator, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryCreateIterator func(entry uint32, plane unsafe.Pointer, options uint32, iterator *uint32) int32
var _iORegistryEntryCreateIteratorErr error

// TryIORegistryEntryCreateIterator is like [IORegistryEntryCreateIterator] but returns an error
// instead of panicking if IORegistryEntryCreateIterator is unavailable at run time.
func TryIORegistryEntryCreateIterator(entry uint32, plane unsafe.Pointer, options uint32, iterator *uint32) (int32, error) {
	if _iORegistryEntryCreateIterator == nil {
		return 0, symbolCallError("IORegistryEntryCreateIterator", "10.0", _iORegistryEntryCreateIteratorErr)
	}
	return _iORegistryEntryCreateIterator(entry, plane, options, iterator), nil
}

// IORegistryEntryCreateIterator create an iterator rooted at a given registry entry.
//
// It panics if IORegistryEntryCreateIterator is unavailable at run time;
// use [TryIORegistryEntryCreateIterator] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514318-ioregistryentrycreateiterator
func IORegistryEntryCreateIterator(entry uint32, plane unsafe.Pointer, options uint32, iterator *uint32) int32 {
	result, callErr := TryIORegistryEntryCreateIterator(entry, plane, options, iterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryFromPath func(mainPort uint32, path unsafe.Pointer) uint32
var _iORegistryEntryFromPathErr error

// TryIORegistryEntryFromPath is like [IORegistryEntryFromPath] but returns an error
// instead of panicking if IORegistryEntryFromPath is unavailable at run time.
func TryIORegistryEntryFromPath(mainPort uint32, path unsafe.Pointer) (uint32, error) {
	if _iORegistryEntryFromPath == nil {
		return 0, symbolCallError("IORegistryEntryFromPath", "10.0", _iORegistryEntryFromPathErr)
	}
	return _iORegistryEntryFromPath(mainPort, path), nil
}

// IORegistryEntryFromPath looks up a registry entry by path.
//
// It panics if IORegistryEntryFromPath is unavailable at run time;
// use [TryIORegistryEntryFromPath] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514802-ioregistryentryfrompath
func IORegistryEntryFromPath(mainPort uint32, path unsafe.Pointer) uint32 {
	result, callErr := TryIORegistryEntryFromPath(mainPort, path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryGetChildEntry func(entry uint32, plane unsafe.Pointer, child *uint32) int32
var _iORegistryEntryGetChildEntryErr error

// TryIORegistryEntryGetChildEntry is like [IORegistryEntryGetChildEntry] but returns an error
// instead of panicking if IORegistryEntryGetChildEntry is unavailable at run time.
func TryIORegistryEntryGetChildEntry(entry uint32, plane unsafe.Pointer, child *uint32) (int32, error) {
	if _iORegistryEntryGetChildEntry == nil {
		return 0, symbolCallError("IORegistryEntryGetChildEntry", "10.0", _iORegistryEntryGetChildEntryErr)
	}
	return _iORegistryEntryGetChildEntry(entry, plane, child), nil
}

// IORegistryEntryGetChildEntry returns the first child of a registry entry in a plane.
//
// It panics if IORegistryEntryGetChildEntry is unavailable at run time;
// use [TryIORegistryEntryGetChildEntry] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514496-ioregistryentrygetchildentry
func IORegistryEntryGetChildEntry(entry uint32, plane unsafe.Pointer, child *uint32) int32 {
	result, callErr := TryIORegistryEntryGetChildEntry(entry, plane, child)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryGetChildIterator func(entry uint32, plane unsafe.Pointer, iterator *uint32) int32
var _iORegistryEntryGetChildIteratorErr error

// TryIORegistryEntryGetChildIterator is like [IORegistryEntryGetChildIterator] but returns an error
// instead of panicking if IORegistryEntryGetChildIterator is unavailable at run time.
func TryIORegistryEntryGetChildIterator(entry uint32, plane unsafe.Pointer, iterator *uint32) (int32, error) {
	if _iORegistryEntryGetChildIterator == nil {
		return 0, symbolCallError("IORegistryEntryGetChildIterator", "10.0", _iORegistryEntryGetChildIteratorErr)
	}
	return _iORegistryEntryGetChildIterator(entry, plane, iterator), nil
}

// IORegistryEntryGetChildIterator returns an iterator over a registry entry’s child entries in a plane.
//
// It panics if IORegistryEntryGetChildIterator is unavailable at run time;
// use [TryIORegistryEntryGetChildIterator] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514703-ioregistryentrygetchilditerator
func IORegistryEntryGetChildIterator(entry uint32, plane unsafe.Pointer, iterator *uint32) int32 {
	result, callErr := TryIORegistryEntryGetChildIterator(entry, plane, iterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryGetLocationInPlane func(entry uint32, plane unsafe.Pointer, location unsafe.Pointer) int32
var _iORegistryEntryGetLocationInPlaneErr error

// TryIORegistryEntryGetLocationInPlane is like [IORegistryEntryGetLocationInPlane] but returns an error
// instead of panicking if IORegistryEntryGetLocationInPlane is unavailable at run time.
func TryIORegistryEntryGetLocationInPlane(entry uint32, plane unsafe.Pointer, location unsafe.Pointer) (int32, error) {
	if _iORegistryEntryGetLocationInPlane == nil {
		return 0, symbolCallError("IORegistryEntryGetLocationInPlane", "10.1", _iORegistryEntryGetLocationInPlaneErr)
	}
	return _iORegistryEntryGetLocationInPlane(entry, plane, location), nil
}

// IORegistryEntryGetLocationInPlane returns a C-string location assigned to a registry entry, in a specified plane.
//
// It panics if IORegistryEntryGetLocationInPlane is unavailable at run time;
// use [TryIORegistryEntryGetLocationInPlane] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/iokit/1514340-ioregistryentrygetlocationinplan
func IORegistryEntryGetLocationInPlane(entry uint32, plane unsafe.Pointer, location unsafe.Pointer) int32 {
	result, callErr := TryIORegistryEntryGetLocationInPlane(entry, plane, location)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryGetName func(entry uint32, name unsafe.Pointer) int32
var _iORegistryEntryGetNameErr error

// TryIORegistryEntryGetName is like [IORegistryEntryGetName] but returns an error
// instead of panicking if IORegistryEntryGetName is unavailable at run time.
func TryIORegistryEntryGetName(entry uint32, name unsafe.Pointer) (int32, error) {
	if _iORegistryEntryGetName == nil {
		return 0, symbolCallError("IORegistryEntryGetName", "10.0", _iORegistryEntryGetNameErr)
	}
	return _iORegistryEntryGetName(entry, name), nil
}

// IORegistryEntryGetName returns a C-string name assigned to a registry entry.
//
// It panics if IORegistryEntryGetName is unavailable at run time;
// use [TryIORegistryEntryGetName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514323-ioregistryentrygetname
func IORegistryEntryGetName(entry uint32, name unsafe.Pointer) int32 {
	result, callErr := TryIORegistryEntryGetName(entry, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryGetNameInPlane func(entry uint32, plane unsafe.Pointer, name unsafe.Pointer) int32
var _iORegistryEntryGetNameInPlaneErr error

// TryIORegistryEntryGetNameInPlane is like [IORegistryEntryGetNameInPlane] but returns an error
// instead of panicking if IORegistryEntryGetNameInPlane is unavailable at run time.
func TryIORegistryEntryGetNameInPlane(entry uint32, plane unsafe.Pointer, name unsafe.Pointer) (int32, error) {
	if _iORegistryEntryGetNameInPlane == nil {
		return 0, symbolCallError("IORegistryEntryGetNameInPlane", "10.0", _iORegistryEntryGetNameInPlaneErr)
	}
	return _iORegistryEntryGetNameInPlane(entry, plane, name), nil
}

// IORegistryEntryGetNameInPlane returns a C-string name assigned to a registry entry, in a specified plane.
//
// It panics if IORegistryEntryGetNameInPlane is unavailable at run time;
// use [TryIORegistryEntryGetNameInPlane] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514475-ioregistryentrygetnameinplane
func IORegistryEntryGetNameInPlane(entry uint32, plane unsafe.Pointer, name unsafe.Pointer) int32 {
	result, callErr := TryIORegistryEntryGetNameInPlane(entry, plane, name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryGetParentEntry func(entry uint32, plane unsafe.Pointer, parent *uint32) int32
var _iORegistryEntryGetParentEntryErr error

// TryIORegistryEntryGetParentEntry is like [IORegistryEntryGetParentEntry] but returns an error
// instead of panicking if IORegistryEntryGetParentEntry is unavailable at run time.
func TryIORegistryEntryGetParentEntry(entry uint32, plane unsafe.Pointer, parent *uint32) (int32, error) {
	if _iORegistryEntryGetParentEntry == nil {
		return 0, symbolCallError("IORegistryEntryGetParentEntry", "10.0", _iORegistryEntryGetParentEntryErr)
	}
	return _iORegistryEntryGetParentEntry(entry, plane, parent), nil
}

// IORegistryEntryGetParentEntry returns the first parent of a registry entry in a plane.
//
// It panics if IORegistryEntryGetParentEntry is unavailable at run time;
// use [TryIORegistryEntryGetParentEntry] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514454-ioregistryentrygetparententry
func IORegistryEntryGetParentEntry(entry uint32, plane unsafe.Pointer, parent *uint32) int32 {
	result, callErr := TryIORegistryEntryGetParentEntry(entry, plane, parent)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryGetParentIterator func(entry uint32, plane unsafe.Pointer, iterator *uint32) int32
var _iORegistryEntryGetParentIteratorErr error

// TryIORegistryEntryGetParentIterator is like [IORegistryEntryGetParentIterator] but returns an error
// instead of panicking if IORegistryEntryGetParentIterator is unavailable at run time.
func TryIORegistryEntryGetParentIterator(entry uint32, plane unsafe.Pointer, iterator *uint32) (int32, error) {
	if _iORegistryEntryGetParentIterator == nil {
		return 0, symbolCallError("IORegistryEntryGetParentIterator", "10.0", _iORegistryEntryGetParentIteratorErr)
	}
	return _iORegistryEntryGetParentIterator(entry, plane, iterator), nil
}

// IORegistryEntryGetParentIterator returns an iterator over a registry entry’s parent entries in a plane.
//
// It panics if IORegistryEntryGetParentIterator is unavailable at run time;
// use [TryIORegistryEntryGetParentIterator] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514366-ioregistryentrygetparentiterator
func IORegistryEntryGetParentIterator(entry uint32, plane unsafe.Pointer, iterator *uint32) int32 {
	result, callErr := TryIORegistryEntryGetParentIterator(entry, plane, iterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryGetPath func(entry uint32, plane unsafe.Pointer, path unsafe.Pointer) int32
var _iORegistryEntryGetPathErr error

// TryIORegistryEntryGetPath is like [IORegistryEntryGetPath] but returns an error
// instead of panicking if IORegistryEntryGetPath is unavailable at run time.
func TryIORegistryEntryGetPath(entry uint32, plane unsafe.Pointer, path unsafe.Pointer) (int32, error) {
	if _iORegistryEntryGetPath == nil {
		return 0, symbolCallError("IORegistryEntryGetPath", "10.0", _iORegistryEntryGetPathErr)
	}
	return _iORegistryEntryGetPath(entry, plane, path), nil
}

// IORegistryEntryGetPath create a path for a registry entry.
//
// It panics if IORegistryEntryGetPath is unavailable at run time;
// use [TryIORegistryEntryGetPath] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514229-ioregistryentrygetpath
func IORegistryEntryGetPath(entry uint32, plane unsafe.Pointer, path unsafe.Pointer) int32 {
	result, callErr := TryIORegistryEntryGetPath(entry, plane, path)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryGetProperty func(entry uint32, propertyName unsafe.Pointer, buffer unsafe.Pointer, size *uint32) int32
var _iORegistryEntryGetPropertyErr error

// TryIORegistryEntryGetProperty is like [IORegistryEntryGetProperty] but returns an error
// instead of panicking if IORegistryEntryGetProperty is unavailable at run time.
func TryIORegistryEntryGetProperty(entry uint32, propertyName unsafe.Pointer, buffer unsafe.Pointer, size *uint32) (int32, error) {
	if _iORegistryEntryGetProperty == nil {
		return 0, symbolCallError("IORegistryEntryGetProperty", "10.0", _iORegistryEntryGetPropertyErr)
	}
	return _iORegistryEntryGetProperty(entry, propertyName, buffer, size), nil
}

// IORegistryEntryGetProperty.
//
// It panics if IORegistryEntryGetProperty is unavailable at run time;
// use [TryIORegistryEntryGetProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514254-ioregistryentrygetproperty
func IORegistryEntryGetProperty(entry uint32, propertyName unsafe.Pointer, buffer unsafe.Pointer, size *uint32) int32 {
	result, callErr := TryIORegistryEntryGetProperty(entry, propertyName, buffer, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryGetRegistryEntryIDSymbol uintptr
var _iORegistryEntryGetRegistryEntryIDErr error

// TryIORegistryEntryGetRegistryEntryID is like [IORegistryEntryGetRegistryEntryID] but returns an error
// instead of panicking if IORegistryEntryGetRegistryEntryID is unavailable at run time.
func TryIORegistryEntryGetRegistryEntryID(entry uint32, entryID *uint64) (int32, error) {
	if _iORegistryEntryGetRegistryEntryIDSymbol == 0 {
		return 0, symbolCallError("IORegistryEntryGetRegistryEntryID", "10.6", _iORegistryEntryGetRegistryEntryIDErr)
	}
	_r1 := appleffi.Call2(_iORegistryEntryGetRegistryEntryIDSymbol, uintptr(entry), uintptr(unsafe.Pointer(entryID)))
	return int32(_r1), nil
}

// IORegistryEntryGetRegistryEntryID returns an ID for the registry entry that is global to all tasks.
//
// It panics if IORegistryEntryGetRegistryEntryID is unavailable at run time;
// use [TryIORegistryEntryGetRegistryEntryID] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1514719-ioregistryentrygetregistryentryi
func IORegistryEntryGetRegistryEntryID(entry uint32, entryID *uint64) int32 {
	result, callErr := TryIORegistryEntryGetRegistryEntryID(entry, entryID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryIDMatchingSymbol uintptr
var _iORegistryEntryIDMatchingErr error

// TryIORegistryEntryIDMatching is like [IORegistryEntryIDMatching] but returns an error
// instead of panicking if IORegistryEntryIDMatching is unavailable at run time.
func TryIORegistryEntryIDMatching(entryID uint64) (corefoundation.CFMutableDictionary, error) {
	if _iORegistryEntryIDMatchingSymbol == 0 {
		return *new(corefoundation.CFMutableDictionary), symbolCallError("IORegistryEntryIDMatching", "10.6", _iORegistryEntryIDMatchingErr)
	}
	_r1 := appleffi.Call1(_iORegistryEntryIDMatchingSymbol, uintptr(entryID))
	return corefoundation.CFMutableDictionary(_r1), nil
}

// IORegistryEntryIDMatching create a matching dictionary that specifies an IOService match based on a registry entry ID.
//
// It panics if IORegistryEntryIDMatching is unavailable at run time;
// use [TryIORegistryEntryIDMatching] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1514880-ioregistryentryidmatching
func IORegistryEntryIDMatching(entryID uint64) corefoundation.CFMutableDictionary {
	result, callErr := TryIORegistryEntryIDMatching(entryID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntryInPlane func(entry uint32, plane unsafe.Pointer) int32
var _iORegistryEntryInPlaneErr error

// TryIORegistryEntryInPlane is like [IORegistryEntryInPlane] but returns an error
// instead of panicking if IORegistryEntryInPlane is unavailable at run time.
func TryIORegistryEntryInPlane(entry uint32, plane unsafe.Pointer) (int32, error) {
	if _iORegistryEntryInPlane == nil {
		return 0, symbolCallError("IORegistryEntryInPlane", "10.0", _iORegistryEntryInPlaneErr)
	}
	return _iORegistryEntryInPlane(entry, plane), nil
}

// IORegistryEntryInPlane determines if the registry entry is attached in a plane.
//
// It panics if IORegistryEntryInPlane is unavailable at run time;
// use [TryIORegistryEntryInPlane] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514668-ioregistryentryinplane
func IORegistryEntryInPlane(entry uint32, plane unsafe.Pointer) int32 {
	result, callErr := TryIORegistryEntryInPlane(entry, plane)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntrySearchCFProperty func(entry uint32, plane unsafe.Pointer, key corefoundation.CFStringRef, allocator corefoundation.CFAllocatorRef, options uint32) corefoundation.CFTypeRef
var _iORegistryEntrySearchCFPropertyErr error

// TryIORegistryEntrySearchCFProperty is like [IORegistryEntrySearchCFProperty] but returns an error
// instead of panicking if IORegistryEntrySearchCFProperty is unavailable at run time.
func TryIORegistryEntrySearchCFProperty(entry uint32, plane unsafe.Pointer, key corefoundation.CFStringRef, allocator corefoundation.CFAllocatorRef, options uint32) (corefoundation.CFTypeRef, error) {
	if _iORegistryEntrySearchCFProperty == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IORegistryEntrySearchCFProperty", "10.1", _iORegistryEntrySearchCFPropertyErr)
	}
	return _iORegistryEntrySearchCFProperty(entry, plane, key, allocator, options), nil
}

// IORegistryEntrySearchCFProperty create a CF representation of a registry entry's property.
//
// It panics if IORegistryEntrySearchCFProperty is unavailable at run time;
// use [TryIORegistryEntrySearchCFProperty] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/iokit/1514537-ioregistryentrysearchcfproperty
func IORegistryEntrySearchCFProperty(entry uint32, plane unsafe.Pointer, key corefoundation.CFStringRef, allocator corefoundation.CFAllocatorRef, options uint32) corefoundation.CFTypeRef {
	result, callErr := TryIORegistryEntrySearchCFProperty(entry, plane, key, allocator, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntrySetCFProperties func(entry uint32, properties corefoundation.CFTypeRef) int32
var _iORegistryEntrySetCFPropertiesErr error

// TryIORegistryEntrySetCFProperties is like [IORegistryEntrySetCFProperties] but returns an error
// instead of panicking if IORegistryEntrySetCFProperties is unavailable at run time.
func TryIORegistryEntrySetCFProperties(entry uint32, properties corefoundation.CFTypeRef) (int32, error) {
	if _iORegistryEntrySetCFProperties == nil {
		return 0, symbolCallError("IORegistryEntrySetCFProperties", "10.0", _iORegistryEntrySetCFPropertiesErr)
	}
	return _iORegistryEntrySetCFProperties(entry, properties), nil
}

// IORegistryEntrySetCFProperties set CF container based properties in a registry entry.
//
// It panics if IORegistryEntrySetCFProperties is unavailable at run time;
// use [TryIORegistryEntrySetCFProperties] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514414-ioregistryentrysetcfproperties
func IORegistryEntrySetCFProperties(entry uint32, properties corefoundation.CFTypeRef) int32 {
	result, callErr := TryIORegistryEntrySetCFProperties(entry, properties)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryEntrySetCFProperty func(entry uint32, propertyName corefoundation.CFStringRef, property corefoundation.CFTypeRef) int32
var _iORegistryEntrySetCFPropertyErr error

// TryIORegistryEntrySetCFProperty is like [IORegistryEntrySetCFProperty] but returns an error
// instead of panicking if IORegistryEntrySetCFProperty is unavailable at run time.
func TryIORegistryEntrySetCFProperty(entry uint32, propertyName corefoundation.CFStringRef, property corefoundation.CFTypeRef) (int32, error) {
	if _iORegistryEntrySetCFProperty == nil {
		return 0, symbolCallError("IORegistryEntrySetCFProperty", "10.0", _iORegistryEntrySetCFPropertyErr)
	}
	return _iORegistryEntrySetCFProperty(entry, propertyName, property), nil
}

// IORegistryEntrySetCFProperty set a CF container based property in a registry entry.
//
// It panics if IORegistryEntrySetCFProperty is unavailable at run time;
// use [TryIORegistryEntrySetCFProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514882-ioregistryentrysetcfproperty
func IORegistryEntrySetCFProperty(entry uint32, propertyName corefoundation.CFStringRef, property corefoundation.CFTypeRef) int32 {
	result, callErr := TryIORegistryEntrySetCFProperty(entry, propertyName, property)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryGetRootEntrySymbol uintptr
var _iORegistryGetRootEntryErr error

// TryIORegistryGetRootEntry is like [IORegistryGetRootEntry] but returns an error
// instead of panicking if IORegistryGetRootEntry is unavailable at run time.
func TryIORegistryGetRootEntry(mainPort uint32) (uint32, error) {
	if _iORegistryGetRootEntrySymbol == 0 {
		return 0, symbolCallError("IORegistryGetRootEntry", "10.0", _iORegistryGetRootEntryErr)
	}
	_r1 := appleffi.Call1(_iORegistryGetRootEntrySymbol, uintptr(mainPort))
	return uint32(_r1), nil
}

// IORegistryGetRootEntry return a handle to the registry root.
//
// It panics if IORegistryGetRootEntry is unavailable at run time;
// use [TryIORegistryGetRootEntry] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514878-ioregistrygetrootentry
func IORegistryGetRootEntry(mainPort uint32) uint32 {
	result, callErr := TryIORegistryGetRootEntry(mainPort)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryIteratorEnterEntrySymbol uintptr
var _iORegistryIteratorEnterEntryErr error

// TryIORegistryIteratorEnterEntry is like [IORegistryIteratorEnterEntry] but returns an error
// instead of panicking if IORegistryIteratorEnterEntry is unavailable at run time.
func TryIORegistryIteratorEnterEntry(iterator uint32) (int32, error) {
	if _iORegistryIteratorEnterEntrySymbol == 0 {
		return 0, symbolCallError("IORegistryIteratorEnterEntry", "10.0", _iORegistryIteratorEnterEntryErr)
	}
	_r1 := appleffi.Call1(_iORegistryIteratorEnterEntrySymbol, uintptr(iterator))
	return int32(_r1), nil
}

// IORegistryIteratorEnterEntry recurse into the current entry in the registry iteration.
//
// It panics if IORegistryIteratorEnterEntry is unavailable at run time;
// use [TryIORegistryIteratorEnterEntry] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514822-ioregistryiteratorenterentry
func IORegistryIteratorEnterEntry(iterator uint32) int32 {
	result, callErr := TryIORegistryIteratorEnterEntry(iterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iORegistryIteratorExitEntrySymbol uintptr
var _iORegistryIteratorExitEntryErr error

// TryIORegistryIteratorExitEntry is like [IORegistryIteratorExitEntry] but returns an error
// instead of panicking if IORegistryIteratorExitEntry is unavailable at run time.
func TryIORegistryIteratorExitEntry(iterator uint32) (int32, error) {
	if _iORegistryIteratorExitEntrySymbol == 0 {
		return 0, symbolCallError("IORegistryIteratorExitEntry", "10.0", _iORegistryIteratorExitEntryErr)
	}
	_r1 := appleffi.Call1(_iORegistryIteratorExitEntrySymbol, uintptr(iterator))
	return int32(_r1), nil
}

// IORegistryIteratorExitEntry exits a level of recursion, restoring the current entry.
//
// It panics if IORegistryIteratorExitEntry is unavailable at run time;
// use [TryIORegistryIteratorExitEntry] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514334-ioregistryiteratorexitentry
func IORegistryIteratorExitEntry(iterator uint32) int32 {
	result, callErr := TryIORegistryIteratorExitEntry(iterator)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceAddInterestNotification func(notifyPort IONotificationPortRef, service uint32, interestType unsafe.Pointer, callback unsafe.Pointer, refCon uintptr, notification *uint32) int32
var _iOServiceAddInterestNotificationErr error

// TryIOServiceAddInterestNotification is like [IOServiceAddInterestNotification] but returns an error
// instead of panicking if IOServiceAddInterestNotification is unavailable at run time.
func TryIOServiceAddInterestNotification(notifyPort IONotificationPortRef, service uint32, interestType unsafe.Pointer, callback IOServiceInterestCallback, refCon uintptr, notification *uint32) (int32, error) {
	if _iOServiceAddInterestNotification == nil {
		return 0, symbolCallError("IOServiceAddInterestNotification", "10.0", _iOServiceAddInterestNotificationErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer, blockArg1 uint32, blockArg2 uint32, blockArg3 unsafe.Pointer) {
		callback(blockArg0, blockArg1, blockArg2, blockArg3)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _iOServiceAddInterestNotification(notifyPort, service, interestType, _block0, refCon, notification), nil
}

// IOServiceAddInterestNotification register for notification of state changes in an IOService.
//
// It panics if IOServiceAddInterestNotification is unavailable at run time;
// use [TryIOServiceAddInterestNotification] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514866-ioserviceaddinterestnotification
func IOServiceAddInterestNotification(notifyPort IONotificationPortRef, service uint32, interestType unsafe.Pointer, callback IOServiceInterestCallback, refCon uintptr, notification *uint32) int32 {
	result, callErr := TryIOServiceAddInterestNotification(notifyPort, service, interestType, callback, refCon, notification)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceAddMatchingNotification func(notifyPort IONotificationPortRef, notificationType unsafe.Pointer, matching corefoundation.CFDictionaryRef, callback unsafe.Pointer, refCon uintptr, notification *uint32) int32
var _iOServiceAddMatchingNotificationErr error

// TryIOServiceAddMatchingNotification is like [IOServiceAddMatchingNotification] but returns an error
// instead of panicking if IOServiceAddMatchingNotification is unavailable at run time.
func TryIOServiceAddMatchingNotification(notifyPort IONotificationPortRef, notificationType unsafe.Pointer, matching corefoundation.CFDictionaryRef, callback IOServiceMatchingCallback, refCon uintptr, notification *uint32) (int32, error) {
	if _iOServiceAddMatchingNotification == nil {
		return 0, symbolCallError("IOServiceAddMatchingNotification", "10.0", _iOServiceAddMatchingNotificationErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 unsafe.Pointer, blockArg1 uint32) { callback(blockArg0, blockArg1) })
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _iOServiceAddMatchingNotification(notifyPort, notificationType, matching, _block0, refCon, notification), nil
}

// IOServiceAddMatchingNotification look up registered IOService objects that match a matching dictionary, and install a notification request of new IOServices that match.
//
// It panics if IOServiceAddMatchingNotification is unavailable at run time;
// use [TryIOServiceAddMatchingNotification] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514362-ioserviceaddmatchingnotification
func IOServiceAddMatchingNotification(notifyPort IONotificationPortRef, notificationType unsafe.Pointer, matching corefoundation.CFDictionaryRef, callback IOServiceMatchingCallback, refCon uintptr, notification *uint32) int32 {
	result, callErr := TryIOServiceAddMatchingNotification(notifyPort, notificationType, matching, callback, refCon, notification)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceAddNotification func(mainPort uint32, notificationType unsafe.Pointer, matching corefoundation.CFDictionaryRef, wakePort uint32, reference uintptr, notification *uint32) int32
var _iOServiceAddNotificationErr error

// TryIOServiceAddNotification is like [IOServiceAddNotification] but returns an error
// instead of panicking if IOServiceAddNotification is unavailable at run time.
func TryIOServiceAddNotification(mainPort uint32, notificationType unsafe.Pointer, matching corefoundation.CFDictionaryRef, wakePort uint32, reference uintptr, notification *uint32) (int32, error) {
	if _iOServiceAddNotification == nil {
		return 0, symbolCallError("IOServiceAddNotification", "10.0", _iOServiceAddNotificationErr)
	}
	return _iOServiceAddNotification(mainPort, notificationType, matching, wakePort, reference, notification), nil
}

// IOServiceAddNotification.
//
// It panics if IOServiceAddNotification is unavailable at run time;
// use [TryIOServiceAddNotification] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1514382-ioserviceaddnotification
func IOServiceAddNotification(mainPort uint32, notificationType unsafe.Pointer, matching corefoundation.CFDictionaryRef, wakePort uint32, reference uintptr, notification *uint32) int32 {
	result, callErr := TryIOServiceAddNotification(mainPort, notificationType, matching, wakePort, reference, notification)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceAuthorizeSymbol uintptr
var _iOServiceAuthorizeErr error

// TryIOServiceAuthorize is like [IOServiceAuthorize] but returns an error
// instead of panicking if IOServiceAuthorize is unavailable at run time.
func TryIOServiceAuthorize(service uint32, options uint32) (int32, error) {
	if _iOServiceAuthorizeSymbol == 0 {
		return 0, symbolCallError("IOServiceAuthorize", "10.0", _iOServiceAuthorizeErr)
	}
	_r1 := appleffi.Call2(_iOServiceAuthorizeSymbol, uintptr(service), uintptr(options))
	return int32(_r1), nil
}

// IOServiceAuthorize.
//
// It panics if IOServiceAuthorize is unavailable at run time;
// use [TryIOServiceAuthorize] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514533-ioserviceauthorize
func IOServiceAuthorize(service uint32, options uint32) int32 {
	result, callErr := TryIOServiceAuthorize(service, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceCloseSymbol uintptr
var _iOServiceCloseErr error

// TryIOServiceClose is like [IOServiceClose] but returns an error
// instead of panicking if IOServiceClose is unavailable at run time.
func TryIOServiceClose(connect uint32) (int32, error) {
	if _iOServiceCloseSymbol == 0 {
		return 0, symbolCallError("IOServiceClose", "10.0", _iOServiceCloseErr)
	}
	_r1 := appleffi.Call1(_iOServiceCloseSymbol, uintptr(connect))
	return int32(_r1), nil
}

// IOServiceClose close a connection to an IOService and destroy the connect handle.
//
// It panics if IOServiceClose is unavailable at run time;
// use [TryIOServiceClose] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514646-ioserviceclose
func IOServiceClose(connect uint32) int32 {
	result, callErr := TryIOServiceClose(connect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceGetBusyStateSymbol uintptr
var _iOServiceGetBusyStateErr error

// TryIOServiceGetBusyState is like [IOServiceGetBusyState] but returns an error
// instead of panicking if IOServiceGetBusyState is unavailable at run time.
func TryIOServiceGetBusyState(service uint32, busyState *uint32) (int32, error) {
	if _iOServiceGetBusyStateSymbol == 0 {
		return 0, symbolCallError("IOServiceGetBusyState", "10.0", _iOServiceGetBusyStateErr)
	}
	_r1 := appleffi.Call2(_iOServiceGetBusyStateSymbol, uintptr(service), uintptr(unsafe.Pointer(busyState)))
	return int32(_r1), nil
}

// IOServiceGetBusyState returns the busyState of an IOService.
//
// It panics if IOServiceGetBusyState is unavailable at run time;
// use [TryIOServiceGetBusyState] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514607-ioservicegetbusystate
func IOServiceGetBusyState(service uint32, busyState *uint32) int32 {
	result, callErr := TryIOServiceGetBusyState(service, busyState)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceGetMatchingServiceSymbol uintptr
var _iOServiceGetMatchingServiceErr error

// TryIOServiceGetMatchingService is like [IOServiceGetMatchingService] but returns an error
// instead of panicking if IOServiceGetMatchingService is unavailable at run time.
func TryIOServiceGetMatchingService(mainPort uint32, matching corefoundation.CFDictionaryRef) (uint32, error) {
	if _iOServiceGetMatchingServiceSymbol == 0 {
		return 0, symbolCallError("IOServiceGetMatchingService", "10.2", _iOServiceGetMatchingServiceErr)
	}
	_r1 := appleffi.Call2(_iOServiceGetMatchingServiceSymbol, uintptr(mainPort), uintptr(matching))
	return uint32(_r1), nil
}

// IOServiceGetMatchingService look up a registered IOService object that matches a matching dictionary.
//
// It panics if IOServiceGetMatchingService is unavailable at run time;
// use [TryIOServiceGetMatchingService] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/iokit/1514535-ioservicegetmatchingservice
func IOServiceGetMatchingService(mainPort uint32, matching corefoundation.CFDictionaryRef) uint32 {
	result, callErr := TryIOServiceGetMatchingService(mainPort, matching)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceGetMatchingServicesSymbol uintptr
var _iOServiceGetMatchingServicesErr error

// TryIOServiceGetMatchingServices is like [IOServiceGetMatchingServices] but returns an error
// instead of panicking if IOServiceGetMatchingServices is unavailable at run time.
func TryIOServiceGetMatchingServices(mainPort uint32, matching corefoundation.CFDictionaryRef, existing *uint32) (int32, error) {
	if _iOServiceGetMatchingServicesSymbol == 0 {
		return 0, symbolCallError("IOServiceGetMatchingServices", "10.0", _iOServiceGetMatchingServicesErr)
	}
	_r1 := appleffi.Call3(_iOServiceGetMatchingServicesSymbol, uintptr(mainPort), uintptr(matching), uintptr(unsafe.Pointer(existing)))
	return int32(_r1), nil
}

// IOServiceGetMatchingServices look up registered IOService objects that match a matching dictionary.
//
// It panics if IOServiceGetMatchingServices is unavailable at run time;
// use [TryIOServiceGetMatchingServices] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514494-ioservicegetmatchingservices
func IOServiceGetMatchingServices(mainPort uint32, matching corefoundation.CFDictionaryRef, existing *uint32) int32 {
	result, callErr := TryIOServiceGetMatchingServices(mainPort, matching, existing)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceMatchPropertyTableSymbol uintptr
var _iOServiceMatchPropertyTableErr error

// TryIOServiceMatchPropertyTable is like [IOServiceMatchPropertyTable] but returns an error
// instead of panicking if IOServiceMatchPropertyTable is unavailable at run time.
func TryIOServiceMatchPropertyTable(service uint32, matching corefoundation.CFDictionaryRef, matches *bool) (int32, error) {
	if _iOServiceMatchPropertyTableSymbol == 0 {
		return 0, symbolCallError("IOServiceMatchPropertyTable", "10.0", _iOServiceMatchPropertyTableErr)
	}
	_r1 := appleffi.Call3(_iOServiceMatchPropertyTableSymbol, uintptr(service), uintptr(matching), uintptr(unsafe.Pointer(matches)))
	return int32(_r1), nil
}

// IOServiceMatchPropertyTable match an IOService objects with matching dictionary.
//
// It panics if IOServiceMatchPropertyTable is unavailable at run time;
// use [TryIOServiceMatchPropertyTable] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514685-ioservicematchpropertytable
func IOServiceMatchPropertyTable(service uint32, matching corefoundation.CFDictionaryRef, matches *bool) int32 {
	result, callErr := TryIOServiceMatchPropertyTable(service, matching, matches)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceMatching func(name string) corefoundation.CFMutableDictionary
var _iOServiceMatchingErr error

// TryIOServiceMatching is like [IOServiceMatching] but returns an error
// instead of panicking if IOServiceMatching is unavailable at run time.
func TryIOServiceMatching(name string) (corefoundation.CFMutableDictionary, error) {
	if _iOServiceMatching == nil {
		return *new(corefoundation.CFMutableDictionary), symbolCallError("IOServiceMatching", "10.0", _iOServiceMatchingErr)
	}
	return _iOServiceMatching(name), nil
}

// IOServiceMatching create a matching dictionary that specifies an IOService class match.
//
// It panics if IOServiceMatching is unavailable at run time;
// use [TryIOServiceMatching] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514687-ioservicematching
func IOServiceMatching(name string) corefoundation.CFMutableDictionary {
	result, callErr := TryIOServiceMatching(name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceNameMatching func(name string) corefoundation.CFMutableDictionary
var _iOServiceNameMatchingErr error

// TryIOServiceNameMatching is like [IOServiceNameMatching] but returns an error
// instead of panicking if IOServiceNameMatching is unavailable at run time.
func TryIOServiceNameMatching(name string) (corefoundation.CFMutableDictionary, error) {
	if _iOServiceNameMatching == nil {
		return *new(corefoundation.CFMutableDictionary), symbolCallError("IOServiceNameMatching", "10.0", _iOServiceNameMatchingErr)
	}
	return _iOServiceNameMatching(name), nil
}

// IOServiceNameMatching create a matching dictionary that specifies an IOService name match.
//
// It panics if IOServiceNameMatching is unavailable at run time;
// use [TryIOServiceNameMatching] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514416-ioservicenamematching
func IOServiceNameMatching(name string) corefoundation.CFMutableDictionary {
	result, callErr := TryIOServiceNameMatching(name)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceOFPathToBSDName func(mainPort uint32, openFirmwarePath unsafe.Pointer, bsdName unsafe.Pointer) int32
var _iOServiceOFPathToBSDNameErr error

// TryIOServiceOFPathToBSDName is like [IOServiceOFPathToBSDName] but returns an error
// instead of panicking if IOServiceOFPathToBSDName is unavailable at run time.
func TryIOServiceOFPathToBSDName(mainPort uint32, openFirmwarePath unsafe.Pointer, bsdName unsafe.Pointer) (int32, error) {
	if _iOServiceOFPathToBSDName == nil {
		return 0, symbolCallError("IOServiceOFPathToBSDName", "10.0", _iOServiceOFPathToBSDNameErr)
	}
	return _iOServiceOFPathToBSDName(mainPort, openFirmwarePath, bsdName), nil
}

// IOServiceOFPathToBSDName.
//
// It panics if IOServiceOFPathToBSDName is unavailable at run time;
// use [TryIOServiceOFPathToBSDName] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.8.
//
// See: https://developer.apple.com/documentation/iokit/1514661-ioserviceofpathtobsdname
func IOServiceOFPathToBSDName(mainPort uint32, openFirmwarePath unsafe.Pointer, bsdName unsafe.Pointer) int32 {
	result, callErr := TryIOServiceOFPathToBSDName(mainPort, openFirmwarePath, bsdName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceOpenSymbol uintptr
var _iOServiceOpenErr error

// TryIOServiceOpen is like [IOServiceOpen] but returns an error
// instead of panicking if IOServiceOpen is unavailable at run time.
func TryIOServiceOpen(service uint32, owningTask uint32, type_ uint32, connect *uint32) (int32, error) {
	if _iOServiceOpenSymbol == 0 {
		return 0, symbolCallError("IOServiceOpen", "10.0", _iOServiceOpenErr)
	}
	_r1 := appleffi.Call4(_iOServiceOpenSymbol, uintptr(service), uintptr(owningTask), uintptr(type_), uintptr(unsafe.Pointer(connect)))
	return int32(_r1), nil
}

// IOServiceOpen a request to create a connection to an IOService.
//
// It panics if IOServiceOpen is unavailable at run time;
// use [TryIOServiceOpen] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514515-ioserviceopen
func IOServiceOpen(service uint32, owningTask uint32, type_ uint32, connect *uint32) int32 {
	result, callErr := TryIOServiceOpen(service, owningTask, type_, connect)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceOpenAsFileDescriptorSymbol uintptr
var _iOServiceOpenAsFileDescriptorErr error

// TryIOServiceOpenAsFileDescriptor is like [IOServiceOpenAsFileDescriptor] but returns an error
// instead of panicking if IOServiceOpenAsFileDescriptor is unavailable at run time.
func TryIOServiceOpenAsFileDescriptor(service uint32, oflag int32) (int32, error) {
	if _iOServiceOpenAsFileDescriptorSymbol == 0 {
		return 0, symbolCallError("IOServiceOpenAsFileDescriptor", "10.0", _iOServiceOpenAsFileDescriptorErr)
	}
	_r1 := appleffi.Call2(_iOServiceOpenAsFileDescriptorSymbol, uintptr(service), uintptr(oflag))
	return int32(_r1), nil
}

// IOServiceOpenAsFileDescriptor.
//
// It panics if IOServiceOpenAsFileDescriptor is unavailable at run time;
// use [TryIOServiceOpenAsFileDescriptor] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514879-ioserviceopenasfiledescriptor
func IOServiceOpenAsFileDescriptor(service uint32, oflag int32) int32 {
	result, callErr := TryIOServiceOpenAsFileDescriptor(service, oflag)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceRequestProbeSymbol uintptr
var _iOServiceRequestProbeErr error

// TryIOServiceRequestProbe is like [IOServiceRequestProbe] but returns an error
// instead of panicking if IOServiceRequestProbe is unavailable at run time.
func TryIOServiceRequestProbe(service uint32, options uint32) (int32, error) {
	if _iOServiceRequestProbeSymbol == 0 {
		return 0, symbolCallError("IOServiceRequestProbe", "10.0", _iOServiceRequestProbeErr)
	}
	_r1 := appleffi.Call2(_iOServiceRequestProbeSymbol, uintptr(service), uintptr(options))
	return int32(_r1), nil
}

// IOServiceRequestProbe a request to rescan a bus for device changes.
//
// It panics if IOServiceRequestProbe is unavailable at run time;
// use [TryIOServiceRequestProbe] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514364-ioservicerequestprobe
func IOServiceRequestProbe(service uint32, options uint32) int32 {
	result, callErr := TryIOServiceRequestProbe(service, options)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOServiceWaitQuietSymbol uintptr
var _iOServiceWaitQuietErr error

// TryIOServiceWaitQuiet is like [IOServiceWaitQuiet] but returns an error
// instead of panicking if IOServiceWaitQuiet is unavailable at run time.
func TryIOServiceWaitQuiet(service uint32, waitTime *kernel.MachTimespec) (int32, error) {
	if _iOServiceWaitQuietSymbol == 0 {
		return 0, symbolCallError("IOServiceWaitQuiet", "10.0", _iOServiceWaitQuietErr)
	}
	_r1 := appleffi.Call2(_iOServiceWaitQuietSymbol, uintptr(service), uintptr(unsafe.Pointer(waitTime)))
	return int32(_r1), nil
}

// IOServiceWaitQuiet wait for an IOService's busyState to be zero.
//
// It panics if IOServiceWaitQuiet is unavailable at run time;
// use [TryIOServiceWaitQuiet] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514573-ioservicewaitquiet
func IOServiceWaitQuiet(service uint32, waitTime *kernel.MachTimespec) int32 {
	result, callErr := TryIOServiceWaitQuiet(service, waitTime)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOURLCreateDataAndPropertiesFromResourceSymbol uintptr
var _iOURLCreateDataAndPropertiesFromResourceErr error

// TryIOURLCreateDataAndPropertiesFromResource is like [IOURLCreateDataAndPropertiesFromResource] but returns an error
// instead of panicking if IOURLCreateDataAndPropertiesFromResource is unavailable at run time.
func TryIOURLCreateDataAndPropertiesFromResource(alloc corefoundation.CFAllocatorRef, url corefoundation.CFURLRef, resourceData *corefoundation.CFDataRef, properties *corefoundation.CFDictionaryRef, desiredProperties corefoundation.CFArrayRef, errorCode *int32) (bool, error) {
	if _iOURLCreateDataAndPropertiesFromResourceSymbol == 0 {
		return false, symbolCallError("IOURLCreateDataAndPropertiesFromResource", "10.0", _iOURLCreateDataAndPropertiesFromResourceErr)
	}
	_r1 := appleffi.Call6(_iOURLCreateDataAndPropertiesFromResourceSymbol, uintptr(alloc), uintptr(url), uintptr(unsafe.Pointer(resourceData)), uintptr(unsafe.Pointer(properties)), uintptr(desiredProperties), uintptr(unsafe.Pointer(errorCode)))
	return byte(_r1) != 0, nil
}

// IOURLCreateDataAndPropertiesFromResource.
//
// It panics if IOURLCreateDataAndPropertiesFromResource is unavailable at run time;
// use [TryIOURLCreateDataAndPropertiesFromResource] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1390335-iourlcreatedataandpropertiesfrom
func IOURLCreateDataAndPropertiesFromResource(alloc corefoundation.CFAllocatorRef, url corefoundation.CFURLRef, resourceData *corefoundation.CFDataRef, properties *corefoundation.CFDictionaryRef, desiredProperties corefoundation.CFArrayRef, errorCode *int32) bool {
	result, callErr := TryIOURLCreateDataAndPropertiesFromResource(alloc, url, resourceData, properties, desiredProperties, errorCode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOURLCreatePropertyFromResource func(alloc corefoundation.CFAllocatorRef, url corefoundation.CFURLRef, property corefoundation.CFStringRef, errorCode *int32) corefoundation.CFTypeRef
var _iOURLCreatePropertyFromResourceErr error

// TryIOURLCreatePropertyFromResource is like [IOURLCreatePropertyFromResource] but returns an error
// instead of panicking if IOURLCreatePropertyFromResource is unavailable at run time.
func TryIOURLCreatePropertyFromResource(alloc corefoundation.CFAllocatorRef, url corefoundation.CFURLRef, property corefoundation.CFStringRef, errorCode *int32) (corefoundation.CFTypeRef, error) {
	if _iOURLCreatePropertyFromResource == nil {
		return *new(corefoundation.CFTypeRef), symbolCallError("IOURLCreatePropertyFromResource", "10.0", _iOURLCreatePropertyFromResourceErr)
	}
	return _iOURLCreatePropertyFromResource(alloc, url, property, errorCode), nil
}

// IOURLCreatePropertyFromResource.
//
// It panics if IOURLCreatePropertyFromResource is unavailable at run time;
// use [TryIOURLCreatePropertyFromResource] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1390322-iourlcreatepropertyfromresource
func IOURLCreatePropertyFromResource(alloc corefoundation.CFAllocatorRef, url corefoundation.CFURLRef, property corefoundation.CFStringRef, errorCode *int32) corefoundation.CFTypeRef {
	result, callErr := TryIOURLCreatePropertyFromResource(alloc, url, property, errorCode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kextManagerCopyLoadedKextInfoSymbol uintptr
var _kextManagerCopyLoadedKextInfoErr error

// TryKextManagerCopyLoadedKextInfo is like [KextManagerCopyLoadedKextInfo] but returns an error
// instead of panicking if KextManagerCopyLoadedKextInfo is unavailable at run time.
func TryKextManagerCopyLoadedKextInfo(kextIdentifiers corefoundation.CFArrayRef, infoKeys corefoundation.CFArrayRef) (corefoundation.CFDictionaryRef, error) {
	if _kextManagerCopyLoadedKextInfoSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("KextManagerCopyLoadedKextInfo", "10.7", _kextManagerCopyLoadedKextInfoErr)
	}
	_r1 := appleffi.Call2(_kextManagerCopyLoadedKextInfoSymbol, uintptr(kextIdentifiers), uintptr(infoKeys))
	return corefoundation.CFDictionaryRef(_r1), nil
}

// KextManagerCopyLoadedKextInfo returns information about loaded kexts in a dictionary.
//
// It panics if KextManagerCopyLoadedKextInfo is unavailable at run time;
// use [TryKextManagerCopyLoadedKextInfo] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1562908-kextmanagercopyloadedkextinfo
func KextManagerCopyLoadedKextInfo(kextIdentifiers corefoundation.CFArrayRef, infoKeys corefoundation.CFArrayRef) corefoundation.CFDictionaryRef {
	result, callErr := TryKextManagerCopyLoadedKextInfo(kextIdentifiers, infoKeys)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kextManagerCreateURLForBundleIdentifierSymbol uintptr
var _kextManagerCreateURLForBundleIdentifierErr error

// TryKextManagerCreateURLForBundleIdentifier is like [KextManagerCreateURLForBundleIdentifier] but returns an error
// instead of panicking if KextManagerCreateURLForBundleIdentifier is unavailable at run time.
func TryKextManagerCreateURLForBundleIdentifier(allocator corefoundation.CFAllocatorRef, kextIdentifier corefoundation.CFStringRef) (corefoundation.CFURLRef, error) {
	if _kextManagerCreateURLForBundleIdentifierSymbol == 0 {
		return *new(corefoundation.CFURLRef), symbolCallError("KextManagerCreateURLForBundleIdentifier", "10.2", _kextManagerCreateURLForBundleIdentifierErr)
	}
	_r1 := appleffi.Call2(_kextManagerCreateURLForBundleIdentifierSymbol, uintptr(allocator), uintptr(kextIdentifier))
	return corefoundation.CFURLRef(_r1), nil
}

// KextManagerCreateURLForBundleIdentifier create a URL locating a kext with a given bundle identifier.
//
// It panics if KextManagerCreateURLForBundleIdentifier is unavailable at run time;
// use [TryKextManagerCreateURLForBundleIdentifier] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/iokit/1562905-kextmanagercreateurlforbundleide
func KextManagerCreateURLForBundleIdentifier(allocator corefoundation.CFAllocatorRef, kextIdentifier corefoundation.CFStringRef) corefoundation.CFURLRef {
	result, callErr := TryKextManagerCreateURLForBundleIdentifier(allocator, kextIdentifier)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kextManagerLoadKextWithIdentifierSymbol uintptr
var _kextManagerLoadKextWithIdentifierErr error

// TryKextManagerLoadKextWithIdentifier is like [KextManagerLoadKextWithIdentifier] but returns an error
// instead of panicking if KextManagerLoadKextWithIdentifier is unavailable at run time.
func TryKextManagerLoadKextWithIdentifier(kextIdentifier corefoundation.CFStringRef, dependencyKextAndFolderURLs corefoundation.CFArrayRef) (int32, error) {
	if _kextManagerLoadKextWithIdentifierSymbol == 0 {
		return 0, symbolCallError("KextManagerLoadKextWithIdentifier", "10.6", _kextManagerLoadKextWithIdentifierErr)
	}
	_r1 := appleffi.Call2(_kextManagerLoadKextWithIdentifierSymbol, uintptr(kextIdentifier), uintptr(dependencyKextAndFolderURLs))
	return int32(_r1), nil
}

// KextManagerLoadKextWithIdentifier request the kext loading system to load a kext with a given bundle identifier.
//
// It panics if KextManagerLoadKextWithIdentifier is unavailable at run time;
// use [TryKextManagerLoadKextWithIdentifier] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1562907-kextmanagerloadkextwithidentifie
func KextManagerLoadKextWithIdentifier(kextIdentifier corefoundation.CFStringRef, dependencyKextAndFolderURLs corefoundation.CFArrayRef) int32 {
	result, callErr := TryKextManagerLoadKextWithIdentifier(kextIdentifier, dependencyKextAndFolderURLs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kextManagerLoadKextWithURLSymbol uintptr
var _kextManagerLoadKextWithURLErr error

// TryKextManagerLoadKextWithURL is like [KextManagerLoadKextWithURL] but returns an error
// instead of panicking if KextManagerLoadKextWithURL is unavailable at run time.
func TryKextManagerLoadKextWithURL(kextURL corefoundation.CFURLRef, dependencyKextAndFolderURLs corefoundation.CFArrayRef) (int32, error) {
	if _kextManagerLoadKextWithURLSymbol == 0 {
		return 0, symbolCallError("KextManagerLoadKextWithURL", "10.6", _kextManagerLoadKextWithURLErr)
	}
	_r1 := appleffi.Call2(_kextManagerLoadKextWithURLSymbol, uintptr(kextURL), uintptr(dependencyKextAndFolderURLs))
	return int32(_r1), nil
}

// KextManagerLoadKextWithURL request the kext loading system to load a kext with a given URL.
//
// It panics if KextManagerLoadKextWithURL is unavailable at run time;
// use [TryKextManagerLoadKextWithURL] to get an error instead.
//
// Introduced in macOS 10.6.
//
// See: https://developer.apple.com/documentation/iokit/1562906-kextmanagerloadkextwithurl
func KextManagerLoadKextWithURL(kextURL corefoundation.CFURLRef, dependencyKextAndFolderURLs corefoundation.CFArrayRef) int32 {
	result, callErr := TryKextManagerLoadKextWithURL(kextURL, dependencyKextAndFolderURLs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _kextManagerUnloadKextWithIdentifierSymbol uintptr
var _kextManagerUnloadKextWithIdentifierErr error

// TryKextManagerUnloadKextWithIdentifier is like [KextManagerUnloadKextWithIdentifier] but returns an error
// instead of panicking if KextManagerUnloadKextWithIdentifier is unavailable at run time.
func TryKextManagerUnloadKextWithIdentifier(kextIdentifier corefoundation.CFStringRef) (int32, error) {
	if _kextManagerUnloadKextWithIdentifierSymbol == 0 {
		return 0, symbolCallError("KextManagerUnloadKextWithIdentifier", "10.7", _kextManagerUnloadKextWithIdentifierErr)
	}
	_r1 := appleffi.Call1(_kextManagerUnloadKextWithIdentifierSymbol, uintptr(kextIdentifier))
	return int32(_r1), nil
}

// KextManagerUnloadKextWithIdentifier request the kernel to unload a kext with a given bundle identifier.
//
// It panics if KextManagerUnloadKextWithIdentifier is unavailable at run time;
// use [TryKextManagerUnloadKextWithIdentifier] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/iokit/1562904-kextmanagerunloadkextwithidentif
func KextManagerUnloadKextWithIdentifier(kextIdentifier corefoundation.CFStringRef) int32 {
	result, callErr := TryKextManagerUnloadKextWithIdentifier(kextIdentifier)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXClickTimeSymbol uintptr
var _nXClickTimeErr error

// TryNXClickTime is like [NXClickTime] but returns an error
// instead of panicking if NXClickTime is unavailable at run time.
func TryNXClickTime(handle NXEventHandle) (float64, error) {
	if _nXClickTimeSymbol == 0 {
		return 0.0, symbolCallError("NXClickTime", "10.0", _nXClickTimeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(handle)
	_, _rf1 := appleffi.CallFloat(_nXClickTimeSymbol, 1, &_args, 0)
	return math.Float64frombits(uint64(_rf1)), nil
}

// NXClickTime.
//
// It panics if NXClickTime is unavailable at run time;
// use [TryNXClickTime] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574526-nxclicktime
func NXClickTime(handle NXEventHandle) float64 {
	result, callErr := TryNXClickTime(handle)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXCloseEventStatusSymbol uintptr
var _nXCloseEventStatusErr error

// TryNXCloseEventStatus is like [NXCloseEventStatus] but returns an error
// instead of panicking if NXCloseEventStatus is unavailable at run time.
func TryNXCloseEventStatus(handle NXEventHandle) error {
	if _nXCloseEventStatusSymbol == 0 {
		return symbolCallError("NXCloseEventStatus", "10.0", _nXCloseEventStatusErr)
	}
	appleffi.Call1(_nXCloseEventStatusSymbol, uintptr(handle))
	return nil
}

// NXCloseEventStatus.
//
// It panics if NXCloseEventStatus is unavailable at run time;
// use [TryNXCloseEventStatus] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574524-nxcloseeventstatus
func NXCloseEventStatus(handle NXEventHandle) {
	if callErr := TryNXCloseEventStatus(handle); callErr != nil {
		panic(callErr)
	}
}

var _nXEventSystemInfo func(handle NXEventHandle, flavor string, evs_info *int32, evs_info_cnt *uint32) NXEventSystemInfoType
var _nXEventSystemInfoErr error

// TryNXEventSystemInfo is like [NXEventSystemInfo] but returns an error
// instead of panicking if NXEventSystemInfo is unavailable at run time.
func TryNXEventSystemInfo(handle NXEventHandle, flavor string, evs_info *int32, evs_info_cnt *uint32) (NXEventSystemInfoType, error) {
	if _nXEventSystemInfo == nil {
		return *new(NXEventSystemInfoType), symbolCallError("NXEventSystemInfo", "10.3", _nXEventSystemInfoErr)
	}
	return _nXEventSystemInfo(handle, flavor, evs_info, evs_info_cnt), nil
}

// NXEventSystemInfo.
//
// It panics if NXEventSystemInfo is unavailable at run time;
// use [TryNXEventSystemInfo] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574527-nxeventsysteminfo
func NXEventSystemInfo(handle NXEventHandle, flavor string, evs_info *int32, evs_info_cnt *uint32) NXEventSystemInfoType {
	result, callErr := TryNXEventSystemInfo(handle, flavor, evs_info, evs_info_cnt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXGetClickSpaceSymbol uintptr
var _nXGetClickSpaceErr error

// TryNXGetClickSpace is like [NXGetClickSpace] but returns an error
// instead of panicking if NXGetClickSpace is unavailable at run time.
func TryNXGetClickSpace(handle NXEventHandle, area *NXSize) error {
	if _nXGetClickSpaceSymbol == 0 {
		return symbolCallError("NXGetClickSpace", "10.0", _nXGetClickSpaceErr)
	}
	appleffi.Call2(_nXGetClickSpaceSymbol, uintptr(handle), uintptr(unsafe.Pointer(area)))
	return nil
}

// NXGetClickSpace.
//
// It panics if NXGetClickSpace is unavailable at run time;
// use [TryNXGetClickSpace] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574518-nxgetclickspace
func NXGetClickSpace(handle NXEventHandle, area *NXSize) {
	if callErr := TryNXGetClickSpace(handle, area); callErr != nil {
		panic(callErr)
	}
}

var _nXKeyRepeatIntervalSymbol uintptr
var _nXKeyRepeatIntervalErr error

// TryNXKeyRepeatInterval is like [NXKeyRepeatInterval] but returns an error
// instead of panicking if NXKeyRepeatInterval is unavailable at run time.
func TryNXKeyRepeatInterval(handle NXEventHandle) (float64, error) {
	if _nXKeyRepeatIntervalSymbol == 0 {
		return 0.0, symbolCallError("NXKeyRepeatInterval", "10.0", _nXKeyRepeatIntervalErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(handle)
	_, _rf1 := appleffi.CallFloat(_nXKeyRepeatIntervalSymbol, 1, &_args, 0)
	return math.Float64frombits(uint64(_rf1)), nil
}

// NXKeyRepeatInterval.
//
// It panics if NXKeyRepeatInterval is unavailable at run time;
// use [TryNXKeyRepeatInterval] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574515-nxkeyrepeatinterval
func NXKeyRepeatInterval(handle NXEventHandle) float64 {
	result, callErr := TryNXKeyRepeatInterval(handle)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXKeyRepeatThresholdSymbol uintptr
var _nXKeyRepeatThresholdErr error

// TryNXKeyRepeatThreshold is like [NXKeyRepeatThreshold] but returns an error
// instead of panicking if NXKeyRepeatThreshold is unavailable at run time.
func TryNXKeyRepeatThreshold(handle NXEventHandle) (float64, error) {
	if _nXKeyRepeatThresholdSymbol == 0 {
		return 0.0, symbolCallError("NXKeyRepeatThreshold", "10.0", _nXKeyRepeatThresholdErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(handle)
	_, _rf1 := appleffi.CallFloat(_nXKeyRepeatThresholdSymbol, 1, &_args, 0)
	return math.Float64frombits(uint64(_rf1)), nil
}

// NXKeyRepeatThreshold.
//
// It panics if NXKeyRepeatThreshold is unavailable at run time;
// use [TryNXKeyRepeatThreshold] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574514-nxkeyrepeatthreshold
func NXKeyRepeatThreshold(handle NXEventHandle) float64 {
	result, callErr := TryNXKeyRepeatThreshold(handle)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXOpenEventStatusSymbol uintptr
var _nXOpenEventStatusErr error

// TryNXOpenEventStatus is like [NXOpenEventStatus] but returns an error
// instead of panicking if NXOpenEventStatus is unavailable at run time.
func TryNXOpenEventStatus() (NXEventHandle, error) {
	if _nXOpenEventStatusSymbol == 0 {
		return *new(NXEventHandle), symbolCallError("NXOpenEventStatus", "10.0", _nXOpenEventStatusErr)
	}
	_r1 := appleffi.Call0(_nXOpenEventStatusSymbol)
	return NXEventHandle(_r1), nil
}

// NXOpenEventStatus.
//
// It panics if NXOpenEventStatus is unavailable at run time;
// use [TryNXOpenEventStatus] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574517-nxopeneventstatus
func NXOpenEventStatus() NXEventHandle {
	result, callErr := TryNXOpenEventStatus()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _nXResetKeyboardSymbol uintptr
var _nXResetKeyboardErr error

// TryNXResetKeyboard is like [NXResetKeyboard] but returns an error
// instead of panicking if NXResetKeyboard is unavailable at run time.
func TryNXResetKeyboard(handle NXEventHandle) error {
	if _nXResetKeyboardSymbol == 0 {
		return symbolCallError("NXResetKeyboard", "10.3", _nXResetKeyboardErr)
	}
	appleffi.Call1(_nXResetKeyboardSymbol, uintptr(handle))
	return nil
}

// NXResetKeyboard.
//
// It panics if NXResetKeyboard is unavailable at run time;
// use [TryNXResetKeyboard] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574523-nxresetkeyboard
func NXResetKeyboard(handle NXEventHandle) {
	if callErr := TryNXResetKeyboard(handle); callErr != nil {
		panic(callErr)
	}
}

var _nXResetMouseSymbol uintptr
var _nXResetMouseErr error

// TryNXResetMouse is like [NXResetMouse] but returns an error
// instead of panicking if NXResetMouse is unavailable at run time.
func TryNXResetMouse(handle NXEventHandle) error {
	if _nXResetMouseSymbol == 0 {
		return symbolCallError("NXResetMouse", "10.3", _nXResetMouseErr)
	}
	appleffi.Call1(_nXResetMouseSymbol, uintptr(handle))
	return nil
}

// NXResetMouse.
//
// It panics if NXResetMouse is unavailable at run time;
// use [TryNXResetMouse] to get an error instead.
//
// Introduced in macOS 10.3.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574520-nxresetmouse
func NXResetMouse(handle NXEventHandle) {
	if callErr := TryNXResetMouse(handle); callErr != nil {
		panic(callErr)
	}
}

var _nXSetClickSpaceSymbol uintptr
var _nXSetClickSpaceErr error

// TryNXSetClickSpace is like [NXSetClickSpace] but returns an error
// instead of panicking if NXSetClickSpace is unavailable at run time.
func TryNXSetClickSpace(handle NXEventHandle, area *NXSize) error {
	if _nXSetClickSpaceSymbol == 0 {
		return symbolCallError("NXSetClickSpace", "10.0", _nXSetClickSpaceErr)
	}
	appleffi.Call2(_nXSetClickSpaceSymbol, uintptr(handle), uintptr(unsafe.Pointer(area)))
	return nil
}

// NXSetClickSpace.
//
// It panics if NXSetClickSpace is unavailable at run time;
// use [TryNXSetClickSpace] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574525-nxsetclickspace
func NXSetClickSpace(handle NXEventHandle, area *NXSize) {
	if callErr := TryNXSetClickSpace(handle, area); callErr != nil {
		panic(callErr)
	}
}

var _nXSetClickTimeSymbol uintptr
var _nXSetClickTimeErr error

// TryNXSetClickTime is like [NXSetClickTime] but returns an error
// instead of panicking if NXSetClickTime is unavailable at run time.
func TryNXSetClickTime(handle NXEventHandle, seconds float64) error {
	if _nXSetClickTimeSymbol == 0 {
		return symbolCallError("NXSetClickTime", "10.0", _nXSetClickTimeErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(handle)
	_args[1] = uintptr(math.Float64bits(seconds))
	appleffi.Call(_nXSetClickTimeSymbol, 2, &_args, 0x2)
	return nil
}

// NXSetClickTime.
//
// It panics if NXSetClickTime is unavailable at run time;
// use [TryNXSetClickTime] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574522-nxsetclicktime
func NXSetClickTime(handle NXEventHandle, seconds float64) {
	if callErr := TryNXSetClickTime(handle, seconds); callErr != nil {
		panic(callErr)
	}
}

var _nXSetKeyRepeatIntervalSymbol uintptr
var _nXSetKeyRepeatIntervalErr error

// TryNXSetKeyRepeatInterval is like [NXSetKeyRepeatInterval] but returns an error
// instead of panicking if NXSetKeyRepeatInterval is unavailable at run time.
func TryNXSetKeyRepeatInterval(handle NXEventHandle, seconds float64) error {
	if _nXSetKeyRepeatIntervalSymbol == 0 {
		return symbolCallError("NXSetKeyRepeatInterval", "10.0", _nXSetKeyRepeatIntervalErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(handle)
	_args[1] = uintptr(math.Float64bits(seconds))
	appleffi.Call(_nXSetKeyRepeatIntervalSymbol, 2, &_args, 0x2)
	return nil
}

// NXSetKeyRepeatInterval.
//
// It panics if NXSetKeyRepeatInterval is unavailable at run time;
// use [TryNXSetKeyRepeatInterval] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574519-nxsetkeyrepeatinterval
func NXSetKeyRepeatInterval(handle NXEventHandle, seconds float64) {
	if callErr := TryNXSetKeyRepeatInterval(handle, seconds); callErr != nil {
		panic(callErr)
	}
}

var _nXSetKeyRepeatThresholdSymbol uintptr
var _nXSetKeyRepeatThresholdErr error

// TryNXSetKeyRepeatThreshold is like [NXSetKeyRepeatThreshold] but returns an error
// instead of panicking if NXSetKeyRepeatThreshold is unavailable at run time.
func TryNXSetKeyRepeatThreshold(handle NXEventHandle, threshold float64) error {
	if _nXSetKeyRepeatThresholdSymbol == 0 {
		return symbolCallError("NXSetKeyRepeatThreshold", "10.0", _nXSetKeyRepeatThresholdErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	_args[0] = uintptr(handle)
	_args[1] = uintptr(math.Float64bits(threshold))
	appleffi.Call(_nXSetKeyRepeatThresholdSymbol, 2, &_args, 0x2)
	return nil
}

// NXSetKeyRepeatThreshold.
//
// It panics if NXSetKeyRepeatThreshold is unavailable at run time;
// use [TryNXSetKeyRepeatThreshold] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.12.
//
// See: https://developer.apple.com/documentation/iokit/1574516-nxsetkeyrepeatthreshold
func NXSetKeyRepeatThreshold(handle NXEventHandle, threshold float64) {
	if callErr := TryNXSetKeyRepeatThreshold(handle, threshold); callErr != nil {
		panic(callErr)
	}
}

var _oSGetNotificationFromMessageSymbol uintptr
var _oSGetNotificationFromMessageErr error

// TryOSGetNotificationFromMessage is like [OSGetNotificationFromMessage] but returns an error
// instead of panicking if OSGetNotificationFromMessage is unavailable at run time.
func TryOSGetNotificationFromMessage(msg *kernel.MachMsgHeader, index uint32, type_ *uint32, reference *uintptr, content unsafe.Pointer, size *uintptr) (int32, error) {
	if _oSGetNotificationFromMessageSymbol == 0 {
		return 0, symbolCallError("OSGetNotificationFromMessage", "10.0", _oSGetNotificationFromMessageErr)
	}
	_r1 := appleffi.Call6(_oSGetNotificationFromMessageSymbol, uintptr(unsafe.Pointer(msg)), uintptr(index), uintptr(unsafe.Pointer(type_)), uintptr(unsafe.Pointer(reference)), uintptr(content), uintptr(unsafe.Pointer(size)))
	return int32(_r1), nil
}

// OSGetNotificationFromMessage.
//
// It panics if OSGetNotificationFromMessage is unavailable at run time;
// use [TryOSGetNotificationFromMessage] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/iokit/1514263-osgetnotificationfrommessage
func OSGetNotificationFromMessage(msg *kernel.MachMsgHeader, index uint32, type_ *uint32, reference *uintptr, content unsafe.Pointer, size *uintptr) int32 {
	result, callErr := TryOSGetNotificationFromMessage(msg, index, type_, reference, content, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_iOAccelFindAccelerator, &_iOAccelFindAcceleratorErr, frameworkHandle, "IOAccelFindAccelerator", "10.0")
	registerFunc(&_iOAllowPowerChange, &_iOAllowPowerChangeErr, frameworkHandle, "IOAllowPowerChange", "10.0")
	registerFunc(&_iOBSDNameMatching, &_iOBSDNameMatchingErr, frameworkHandle, "IOBSDNameMatching", "10.0")
	registerFunc(&_iOCFSerialize, &_iOCFSerializeErr, frameworkHandle, "IOCFSerialize", "10.0")
	registerFunc(&_iOCFUnserialize, &_iOCFUnserializeErr, frameworkHandle, "IOCFUnserialize", "10.0")
	registerFunc(&_iOCFUnserializeBinary, &_iOCFUnserializeBinaryErr, frameworkHandle, "IOCFUnserializeBinary", "10.10")
	registerFunc(&_iOCFUnserializeWithSize, &_iOCFUnserializeWithSizeErr, frameworkHandle, "IOCFUnserializeWithSize", "10.10")
	registerFunc(&_iOCancelPowerChange, &_iOCancelPowerChangeErr, frameworkHandle, "IOCancelPowerChange", "10.0")
	registerSymbol(&_iOCatalogueGetDataSymbol, &_iOCatalogueGetDataErr, frameworkHandle, "IOCatalogueGetData", "10.0")
	registerFunc(&_iOCatalogueModuleLoaded, &_iOCatalogueModuleLoadedErr, frameworkHandle, "IOCatalogueModuleLoaded", "10.0")
	registerSymbol(&_iOCatalogueResetSymbol, &_iOCatalogueResetErr, frameworkHandle, "IOCatalogueReset", "10.0")
	registerSymbol(&_iOCatalogueSendDataSymbol, &_iOCatalogueSendDataErr, frameworkHandle, "IOCatalogueSendData", "10.0")
	registerFunc(&_iOCatalogueTerminate, &_iOCatalogueTerminateErr, frameworkHandle, "IOCatalogueTerminate", "10.0")
	registerSymbol(&_iOConnectAddClientSymbol, &_iOConnectAddClientErr, frameworkHandle, "IOConnectAddClient", "10.0")
	registerSymbol(&_iOConnectAddRefSymbol, &_iOConnectAddRefErr, frameworkHandle, "IOConnectAddRef", "10.0")
	registerSymbol(&_iOConnectCallAsyncMethodSymbol, &_iOConnectCallAsyncMethodErr, frameworkHandle, "IOConnectCallAsyncMethod", "10.5")
	registerSymbol(&_iOConnectCallAsyncScalarMethodSymbol, &_iOConnectCallAsyncScalarMethodErr, frameworkHandle, "IOConnectCallAsyncScalarMethod", "10.5")
	registerSymbol(&_iOConnectCallAsyncStructMethodSymbol, &_iOConnectCallAsyncStructMethodErr, frameworkHandle, "IOConnectCallAsyncStructMethod", "10.5")
	registerSymbol(&_iOConnectCallMethodSymbol, &_iOConnectCallMethodErr, frameworkHandle, "IOConnectCallMethod", "10.5")
	registerSymbol(&_iOConnectCallScalarMethodSymbol, &_iOConnectCallScalarMethodErr, frameworkHandle, "IOConnectCallScalarMethod", "10.5")
	registerSymbol(&_iOConnectCallStructMethodSymbol, &_iOConnectCallStructMethodErr, frameworkHandle, "IOConnectCallStructMethod", "10.5")
	registerSymbol(&_iOConnectGetServiceSymbol, &_iOConnectGetServiceErr, frameworkHandle, "IOConnectGetService", "10.0")
	registerSymbol(&_iOConnectMapMemorySymbol, &_iOConnectMapMemoryErr, frameworkHandle, "IOConnectMapMemory", "10.0")
	registerSymbol(&_iOConnectMapMemory64Symbol, &_iOConnectMapMemory64Err, frameworkHandle, "IOConnectMapMemory64", "10.5")
	registerSymbol(&_iOConnectReleaseSymbol, &_iOConnectReleaseErr, frameworkHandle, "IOConnectRelease", "10.0")
	registerFunc(&_iOConnectSetCFProperties, &_iOConnectSetCFPropertiesErr, frameworkHandle, "IOConnectSetCFProperties", "10.0")
	registerFunc(&_iOConnectSetCFProperty, &_iOConnectSetCFPropertyErr, frameworkHandle, "IOConnectSetCFProperty", "10.0")
	registerSymbol(&_iOConnectSetNotificationPortSymbol, &_iOConnectSetNotificationPortErr, frameworkHandle, "IOConnectSetNotificationPort", "10.0")
	registerSymbol(&_iOConnectTrap0Symbol, &_iOConnectTrap0Err, frameworkHandle, "IOConnectTrap0", "10.0")
	registerSymbol(&_iOConnectTrap1Symbol, &_iOConnectTrap1Err, frameworkHandle, "IOConnectTrap1", "10.0")
	registerSymbol(&_iOConnectTrap2Symbol, &_iOConnectTrap2Err, frameworkHandle, "IOConnectTrap2", "10.0")
	registerSymbol(&_iOConnectTrap3Symbol, &_iOConnectTrap3Err, frameworkHandle, "IOConnectTrap3", "10.0")
	registerSymbol(&_iOConnectTrap4Symbol, &_iOConnectTrap4Err, frameworkHandle, "IOConnectTrap4", "10.0")
	registerSymbol(&_iOConnectTrap5Symbol, &_iOConnectTrap5Err, frameworkHandle, "IOConnectTrap5", "10.0")
	registerSymbol(&_iOConnectTrap6Symbol, &_iOConnectTrap6Err, frameworkHandle, "IOConnectTrap6", "10.0")
	registerSymbol(&_iOConnectUnmapMemorySymbol, &_iOConnectUnmapMemoryErr, frameworkHandle, "IOConnectUnmapMemory", "10.0")
	registerSymbol(&_iOConnectUnmapMemory64Symbol, &_iOConnectUnmapMemory64Err, frameworkHandle, "IOConnectUnmapMemory64", "10.5")
	registerSymbol(&_iOCopySystemLoadAdvisoryDetailedSymbol, &_iOCopySystemLoadAdvisoryDetailedErr, frameworkHandle, "IOCopySystemLoadAdvisoryDetailed", "10.6")
	registerSymbol(&_iOCreatePlugInInterfaceForServiceSymbol, &_iOCreatePlugInInterfaceForServiceErr, frameworkHandle, "IOCreatePlugInInterfaceForService", "10.0")
	registerSymbol(&_iOCreateReceivePortSymbol, &_iOCreateReceivePortErr, frameworkHandle, "IOCreateReceivePort", "10.0")
	registerSymbol(&_iODataQueueAllocateNotificationPortSymbol, &_iODataQueueAllocateNotificationPortErr, frameworkHandle, "IODataQueueAllocateNotificationPort", "10.0")
	registerSymbol(&_iODataQueueDataAvailableSymbol, &_iODataQueueDataAvailableErr, frameworkHandle, "IODataQueueDataAvailable", "10.0")
	registerFunc(&_iODataQueueDequeue, &_iODataQueueDequeueErr, frameworkHandle, "IODataQueueDequeue", "10.0")
	registerFunc(&_iODataQueueEnqueue, &_iODataQueueEnqueueErr, frameworkHandle, "IODataQueueEnqueue", "10.5")
	registerSymbol(&_iODataQueuePeekSymbol, &_iODataQueuePeekErr, frameworkHandle, "IODataQueuePeek", "10.0")
	registerFunc(&_iODataQueueSetNotificationPort, &_iODataQueueSetNotificationPortErr, frameworkHandle, "IODataQueueSetNotificationPort", "10.5")
	registerFunc(&_iODataQueueWaitForAvailableData, &_iODataQueueWaitForAvailableDataErr, frameworkHandle, "IODataQueueWaitForAvailableData", "10.0")
	registerFunc(&_iODeregisterApp, &_iODeregisterAppErr, frameworkHandle, "IODeregisterApp", "10.0")
	registerFunc(&_iODeregisterForSystemPower, &_iODeregisterForSystemPowerErr, frameworkHandle, "IODeregisterForSystemPower", "10.0")
	registerSymbol(&_iODestroyPlugInInterfaceSymbol, &_iODestroyPlugInInterfaceErr, frameworkHandle, "IODestroyPlugInInterface", "10.0")
	registerSymbol(&_iODispatchCalloutFromMessageSymbol, &_iODispatchCalloutFromMessageErr, frameworkHandle, "IODispatchCalloutFromMessage", "10.0")
	registerFunc(&_iODisplayCommitParameters, &_iODisplayCommitParametersErr, frameworkHandle, "IODisplayCommitParameters", "10.0")
	registerFunc(&_iODisplayCopyFloatParameters, &_iODisplayCopyFloatParametersErr, frameworkHandle, "IODisplayCopyFloatParameters", "10.0")
	registerFunc(&_iODisplayCopyParameters, &_iODisplayCopyParametersErr, frameworkHandle, "IODisplayCopyParameters", "10.0")
	registerSymbol(&_iODisplayCreateInfoDictionarySymbol, &_iODisplayCreateInfoDictionaryErr, frameworkHandle, "IODisplayCreateInfoDictionary", "10.0")
	registerSymbol(&_iODisplayForFramebufferSymbol, &_iODisplayForFramebufferErr, frameworkHandle, "IODisplayForFramebuffer", "10.7")
	registerFunc(&_iODisplayGetFloatParameter, &_iODisplayGetFloatParameterErr, frameworkHandle, "IODisplayGetFloatParameter", "10.0")
	registerFunc(&_iODisplayGetIntegerRangeParameter, &_iODisplayGetIntegerRangeParameterErr, frameworkHandle, "IODisplayGetIntegerRangeParameter", "10.0")
	registerSymbol(&_iODisplayMatchDictionariesSymbol, &_iODisplayMatchDictionariesErr, frameworkHandle, "IODisplayMatchDictionaries", "10.0")
	registerFunc(&_iODisplaySetFloatParameter, &_iODisplaySetFloatParameterErr, frameworkHandle, "IODisplaySetFloatParameter", "10.0")
	registerFunc(&_iODisplaySetIntegerParameter, &_iODisplaySetIntegerParameterErr, frameworkHandle, "IODisplaySetIntegerParameter", "10.0")
	registerFunc(&_iODisplaySetParameters, &_iODisplaySetParametersErr, frameworkHandle, "IODisplaySetParameters", "10.0")
	registerFunc(&_iOFBCopyI2CInterfaceForBus, &_iOFBCopyI2CInterfaceForBusErr, frameworkHandle, "IOFBCopyI2CInterfaceForBus", "10.3")
	registerFunc(&_iOFBGetI2CInterfaceCount, &_iOFBGetI2CInterfaceCountErr, frameworkHandle, "IOFBGetI2CInterfaceCount", "10.3")
	registerSymbol(&_iOFramebufferOpenSymbol, &_iOFramebufferOpenErr, frameworkHandle, "IOFramebufferOpen", "10.0")
	registerSymbol(&_iOGetSystemLoadAdvisorySymbol, &_iOGetSystemLoadAdvisoryErr, frameworkHandle, "IOGetSystemLoadAdvisory", "10.6")
	registerFunc(&_iOHIDAccessCheckAuditToken, &_iOHIDAccessCheckAuditTokenErr, frameworkHandle, "IOHIDAccessCheckAuditToken", "10.15")
	registerSymbol(&_iOHIDCheckAccessSymbol, &_iOHIDCheckAccessErr, frameworkHandle, "IOHIDCheckAccess", "10.15")
	registerSymbol(&_iOHIDCopyCFTypeParameterSymbol, &_iOHIDCopyCFTypeParameterErr, frameworkHandle, "IOHIDCopyCFTypeParameter", "10.3")
	registerSymbol(&_iOHIDCreateSharedMemorySymbol, &_iOHIDCreateSharedMemoryErr, frameworkHandle, "IOHIDCreateSharedMemory", "10.0")
	registerFunc(&_iOHIDDeviceActivate, &_iOHIDDeviceActivateErr, frameworkHandle, "IOHIDDeviceActivate", "10.15")
	registerFunc(&_iOHIDDeviceCancel, &_iOHIDDeviceCancelErr, frameworkHandle, "IOHIDDeviceCancel", "10.15")
	registerFunc(&_iOHIDDeviceClose, &_iOHIDDeviceCloseErr, frameworkHandle, "IOHIDDeviceClose", "10.5")
	registerFunc(&_iOHIDDeviceConformsTo, &_iOHIDDeviceConformsToErr, frameworkHandle, "IOHIDDeviceConformsTo", "10.5")
	registerFunc(&_iOHIDDeviceCopyMatchingElements, &_iOHIDDeviceCopyMatchingElementsErr, frameworkHandle, "IOHIDDeviceCopyMatchingElements", "10.5")
	registerFunc(&_iOHIDDeviceCopyValueMultiple, &_iOHIDDeviceCopyValueMultipleErr, frameworkHandle, "IOHIDDeviceCopyValueMultiple", "10.5")
	registerFunc(&_iOHIDDeviceCopyValueMultipleWithCallback, &_iOHIDDeviceCopyValueMultipleWithCallbackErr, frameworkHandle, "IOHIDDeviceCopyValueMultipleWithCallback", "10.5")
	registerFunc(&_iOHIDDeviceCreate, &_iOHIDDeviceCreateErr, frameworkHandle, "IOHIDDeviceCreate", "10.5")
	registerFunc(&_iOHIDDeviceGetProperty, &_iOHIDDeviceGetPropertyErr, frameworkHandle, "IOHIDDeviceGetProperty", "10.5")
	registerFunc(&_iOHIDDeviceGetReport, &_iOHIDDeviceGetReportErr, frameworkHandle, "IOHIDDeviceGetReport", "10.5")
	registerFunc(&_iOHIDDeviceGetReportWithCallback, &_iOHIDDeviceGetReportWithCallbackErr, frameworkHandle, "IOHIDDeviceGetReportWithCallback", "10.5")
	registerFunc(&_iOHIDDeviceGetService, &_iOHIDDeviceGetServiceErr, frameworkHandle, "IOHIDDeviceGetService", "10.6")
	registerSymbol(&_iOHIDDeviceGetTypeIDSymbol, &_iOHIDDeviceGetTypeIDErr, frameworkHandle, "IOHIDDeviceGetTypeID", "10.5")
	registerFunc(&_iOHIDDeviceGetValue, &_iOHIDDeviceGetValueErr, frameworkHandle, "IOHIDDeviceGetValue", "10.5")
	registerFunc(&_iOHIDDeviceGetValueWithCallback, &_iOHIDDeviceGetValueWithCallbackErr, frameworkHandle, "IOHIDDeviceGetValueWithCallback", "10.5")
	registerFunc(&_iOHIDDeviceGetValueWithOptions, &_iOHIDDeviceGetValueWithOptionsErr, frameworkHandle, "IOHIDDeviceGetValueWithOptions", "10.13")
	registerFunc(&_iOHIDDeviceOpen, &_iOHIDDeviceOpenErr, frameworkHandle, "IOHIDDeviceOpen", "10.5")
	registerFunc(&_iOHIDDeviceRegisterInputReportCallback, &_iOHIDDeviceRegisterInputReportCallbackErr, frameworkHandle, "IOHIDDeviceRegisterInputReportCallback", "10.5")
	registerFunc(&_iOHIDDeviceRegisterInputReportWithTimeStampCallback, &_iOHIDDeviceRegisterInputReportWithTimeStampCallbackErr, frameworkHandle, "IOHIDDeviceRegisterInputReportWithTimeStampCallback", "10.10")
	registerFunc(&_iOHIDDeviceRegisterInputValueCallback, &_iOHIDDeviceRegisterInputValueCallbackErr, frameworkHandle, "IOHIDDeviceRegisterInputValueCallback", "10.5")
	registerFunc(&_iOHIDDeviceRegisterRemovalCallback, &_iOHIDDeviceRegisterRemovalCallbackErr, frameworkHandle, "IOHIDDeviceRegisterRemovalCallback", "10.5")
	registerFunc(&_iOHIDDeviceScheduleWithRunLoop, &_iOHIDDeviceScheduleWithRunLoopErr, frameworkHandle, "IOHIDDeviceScheduleWithRunLoop", "10.5")
	registerFunc(&_iOHIDDeviceSetCancelHandler, &_iOHIDDeviceSetCancelHandlerErr, frameworkHandle, "IOHIDDeviceSetCancelHandler", "10.15")
	registerFunc(&_iOHIDDeviceSetDispatchQueue, &_iOHIDDeviceSetDispatchQueueErr, frameworkHandle, "IOHIDDeviceSetDispatchQueue", "10.15")
	registerFunc(&_iOHIDDeviceSetInputValueMatching, &_iOHIDDeviceSetInputValueMatchingErr, frameworkHandle, "IOHIDDeviceSetInputValueMatching", "10.5")
	registerFunc(&_iOHIDDeviceSetInputValueMatchingMultiple, &_iOHIDDeviceSetInputValueMatchingMultipleErr, frameworkHandle, "IOHIDDeviceSetInputValueMatchingMultiple", "10.5")
	registerFunc(&_iOHIDDeviceSetProperty, &_iOHIDDeviceSetPropertyErr, frameworkHandle, "IOHIDDeviceSetProperty", "10.5")
	registerFunc(&_iOHIDDeviceSetReport, &_iOHIDDeviceSetReportErr, frameworkHandle, "IOHIDDeviceSetReport", "10.5")
	registerFunc(&_iOHIDDeviceSetReportWithCallback, &_iOHIDDeviceSetReportWithCallbackErr, frameworkHandle, "IOHIDDeviceSetReportWithCallback", "10.5")
	registerFunc(&_iOHIDDeviceSetValue, &_iOHIDDeviceSetValueErr, frameworkHandle, "IOHIDDeviceSetValue", "10.5")
	registerFunc(&_iOHIDDeviceSetValueMultiple, &_iOHIDDeviceSetValueMultipleErr, frameworkHandle, "IOHIDDeviceSetValueMultiple", "10.5")
	registerFunc(&_iOHIDDeviceSetValueMultipleWithCallback, &_iOHIDDeviceSetValueMultipleWithCallbackErr, frameworkHandle, "IOHIDDeviceSetValueMultipleWithCallback", "10.5")
	registerFunc(&_iOHIDDeviceSetValueWithCallback, &_iOHIDDeviceSetValueWithCallbackErr, frameworkHandle, "IOHIDDeviceSetValueWithCallback", "10.5")
	registerFunc(&_iOHIDDeviceUnscheduleFromRunLoop, &_iOHIDDeviceUnscheduleFromRunLoopErr, frameworkHandle, "IOHIDDeviceUnscheduleFromRunLoop", "10.5")
	registerFunc(&_iOHIDElementAttach, &_iOHIDElementAttachErr, frameworkHandle, "IOHIDElementAttach", "10.5")
	registerFunc(&_iOHIDElementCopyAttached, &_iOHIDElementCopyAttachedErr, frameworkHandle, "IOHIDElementCopyAttached", "10.5")
	registerFunc(&_iOHIDElementCreateWithDictionary, &_iOHIDElementCreateWithDictionaryErr, frameworkHandle, "IOHIDElementCreateWithDictionary", "10.5")
	registerFunc(&_iOHIDElementDetach, &_iOHIDElementDetachErr, frameworkHandle, "IOHIDElementDetach", "10.5")
	registerFunc(&_iOHIDElementGetChildren, &_iOHIDElementGetChildrenErr, frameworkHandle, "IOHIDElementGetChildren", "10.5")
	registerFunc(&_iOHIDElementGetCollectionType, &_iOHIDElementGetCollectionTypeErr, frameworkHandle, "IOHIDElementGetCollectionType", "10.5")
	registerFunc(&_iOHIDElementGetCookie, &_iOHIDElementGetCookieErr, frameworkHandle, "IOHIDElementGetCookie", "10.5")
	registerFunc(&_iOHIDElementGetDevice, &_iOHIDElementGetDeviceErr, frameworkHandle, "IOHIDElementGetDevice", "10.5")
	registerFunc(&_iOHIDElementGetLogicalMax, &_iOHIDElementGetLogicalMaxErr, frameworkHandle, "IOHIDElementGetLogicalMax", "10.5")
	registerFunc(&_iOHIDElementGetLogicalMin, &_iOHIDElementGetLogicalMinErr, frameworkHandle, "IOHIDElementGetLogicalMin", "10.5")
	registerFunc(&_iOHIDElementGetName, &_iOHIDElementGetNameErr, frameworkHandle, "IOHIDElementGetName", "10.5")
	registerFunc(&_iOHIDElementGetParent, &_iOHIDElementGetParentErr, frameworkHandle, "IOHIDElementGetParent", "10.5")
	registerFunc(&_iOHIDElementGetPhysicalMax, &_iOHIDElementGetPhysicalMaxErr, frameworkHandle, "IOHIDElementGetPhysicalMax", "10.5")
	registerFunc(&_iOHIDElementGetPhysicalMin, &_iOHIDElementGetPhysicalMinErr, frameworkHandle, "IOHIDElementGetPhysicalMin", "10.5")
	registerFunc(&_iOHIDElementGetProperty, &_iOHIDElementGetPropertyErr, frameworkHandle, "IOHIDElementGetProperty", "10.5")
	registerFunc(&_iOHIDElementGetReportCount, &_iOHIDElementGetReportCountErr, frameworkHandle, "IOHIDElementGetReportCount", "10.5")
	registerFunc(&_iOHIDElementGetReportID, &_iOHIDElementGetReportIDErr, frameworkHandle, "IOHIDElementGetReportID", "10.5")
	registerFunc(&_iOHIDElementGetReportSize, &_iOHIDElementGetReportSizeErr, frameworkHandle, "IOHIDElementGetReportSize", "10.5")
	registerFunc(&_iOHIDElementGetType, &_iOHIDElementGetTypeErr, frameworkHandle, "IOHIDElementGetType", "10.5")
	registerSymbol(&_iOHIDElementGetTypeIDSymbol, &_iOHIDElementGetTypeIDErr, frameworkHandle, "IOHIDElementGetTypeID", "10.5")
	registerFunc(&_iOHIDElementGetUnit, &_iOHIDElementGetUnitErr, frameworkHandle, "IOHIDElementGetUnit", "10.5")
	registerFunc(&_iOHIDElementGetUnitExponent, &_iOHIDElementGetUnitExponentErr, frameworkHandle, "IOHIDElementGetUnitExponent", "10.5")
	registerFunc(&_iOHIDElementGetUsage, &_iOHIDElementGetUsageErr, frameworkHandle, "IOHIDElementGetUsage", "10.5")
	registerFunc(&_iOHIDElementGetUsagePage, &_iOHIDElementGetUsagePageErr, frameworkHandle, "IOHIDElementGetUsagePage", "10.5")
	registerFunc(&_iOHIDElementHasNullState, &_iOHIDElementHasNullStateErr, frameworkHandle, "IOHIDElementHasNullState", "10.5")
	registerFunc(&_iOHIDElementHasPreferredState, &_iOHIDElementHasPreferredStateErr, frameworkHandle, "IOHIDElementHasPreferredState", "10.5")
	registerFunc(&_iOHIDElementIsArray, &_iOHIDElementIsArrayErr, frameworkHandle, "IOHIDElementIsArray", "10.5")
	registerFunc(&_iOHIDElementIsNonLinear, &_iOHIDElementIsNonLinearErr, frameworkHandle, "IOHIDElementIsNonLinear", "10.5")
	registerFunc(&_iOHIDElementIsRelative, &_iOHIDElementIsRelativeErr, frameworkHandle, "IOHIDElementIsRelative", "10.5")
	registerFunc(&_iOHIDElementIsVirtual, &_iOHIDElementIsVirtualErr, frameworkHandle, "IOHIDElementIsVirtual", "10.5")
	registerFunc(&_iOHIDElementIsWrapping, &_iOHIDElementIsWrappingErr, frameworkHandle, "IOHIDElementIsWrapping", "10.5")
	registerFunc(&_iOHIDElementSetProperty, &_iOHIDElementSetPropertyErr, frameworkHandle, "IOHIDElementSetProperty", "10.5")
	registerFunc(&_iOHIDEventSystemClientCopyProperty, &_iOHIDEventSystemClientCopyPropertyErr, frameworkHandle, "IOHIDEventSystemClientCopyProperty", "10.12")
	registerFunc(&_iOHIDEventSystemClientCopyServices, &_iOHIDEventSystemClientCopyServicesErr, frameworkHandle, "IOHIDEventSystemClientCopyServices", "10.12")
	registerFunc(&_iOHIDEventSystemClientCreateSimpleClient, &_iOHIDEventSystemClientCreateSimpleClientErr, frameworkHandle, "IOHIDEventSystemClientCreateSimpleClient", "10.12")
	registerSymbol(&_iOHIDEventSystemClientGetTypeIDSymbol, &_iOHIDEventSystemClientGetTypeIDErr, frameworkHandle, "IOHIDEventSystemClientGetTypeID", "10.12")
	registerFunc(&_iOHIDEventSystemClientSetProperty, &_iOHIDEventSystemClientSetPropertyErr, frameworkHandle, "IOHIDEventSystemClientSetProperty", "10.12")
	registerFunc(&_iOHIDGetAccelerationWithKey, &_iOHIDGetAccelerationWithKeyErr, frameworkHandle, "IOHIDGetAccelerationWithKey", "10.0")
	registerSymbol(&_iOHIDGetActivityStateSymbol, &_iOHIDGetActivityStateErr, frameworkHandle, "IOHIDGetActivityState", "10.9")
	registerSymbol(&_iOHIDGetButtonEventNumSymbol, &_iOHIDGetButtonEventNumErr, frameworkHandle, "IOHIDGetButtonEventNum", "10.0")
	registerSymbol(&_iOHIDGetModifierLockStateSymbol, &_iOHIDGetModifierLockStateErr, frameworkHandle, "IOHIDGetModifierLockState", "10.6")
	registerFunc(&_iOHIDGetMouseAcceleration, &_iOHIDGetMouseAccelerationErr, frameworkHandle, "IOHIDGetMouseAcceleration", "10.0")
	registerSymbol(&_iOHIDGetMouseButtonModeSymbol, &_iOHIDGetMouseButtonModeErr, frameworkHandle, "IOHIDGetMouseButtonMode", "10.2")
	registerSymbol(&_iOHIDGetParameterSymbol, &_iOHIDGetParameterErr, frameworkHandle, "IOHIDGetParameter", "10.0")
	registerFunc(&_iOHIDGetScrollAcceleration, &_iOHIDGetScrollAccelerationErr, frameworkHandle, "IOHIDGetScrollAcceleration", "10.0")
	registerSymbol(&_iOHIDGetStateForSelectorSymbol, &_iOHIDGetStateForSelectorErr, frameworkHandle, "IOHIDGetStateForSelector", "10.9")
	registerFunc(&_iOHIDManagerActivate, &_iOHIDManagerActivateErr, frameworkHandle, "IOHIDManagerActivate", "10.15")
	registerFunc(&_iOHIDManagerCancel, &_iOHIDManagerCancelErr, frameworkHandle, "IOHIDManagerCancel", "10.15")
	registerFunc(&_iOHIDManagerClose, &_iOHIDManagerCloseErr, frameworkHandle, "IOHIDManagerClose", "10.5")
	registerFunc(&_iOHIDManagerCopyDevices, &_iOHIDManagerCopyDevicesErr, frameworkHandle, "IOHIDManagerCopyDevices", "10.5")
	registerFunc(&_iOHIDManagerCreate, &_iOHIDManagerCreateErr, frameworkHandle, "IOHIDManagerCreate", "10.5")
	registerFunc(&_iOHIDManagerGetProperty, &_iOHIDManagerGetPropertyErr, frameworkHandle, "IOHIDManagerGetProperty", "10.5")
	registerSymbol(&_iOHIDManagerGetTypeIDSymbol, &_iOHIDManagerGetTypeIDErr, frameworkHandle, "IOHIDManagerGetTypeID", "10.5")
	registerFunc(&_iOHIDManagerOpen, &_iOHIDManagerOpenErr, frameworkHandle, "IOHIDManagerOpen", "10.5")
	registerFunc(&_iOHIDManagerRegisterDeviceMatchingCallback, &_iOHIDManagerRegisterDeviceMatchingCallbackErr, frameworkHandle, "IOHIDManagerRegisterDeviceMatchingCallback", "10.5")
	registerFunc(&_iOHIDManagerRegisterDeviceRemovalCallback, &_iOHIDManagerRegisterDeviceRemovalCallbackErr, frameworkHandle, "IOHIDManagerRegisterDeviceRemovalCallback", "10.5")
	registerFunc(&_iOHIDManagerRegisterInputReportCallback, &_iOHIDManagerRegisterInputReportCallbackErr, frameworkHandle, "IOHIDManagerRegisterInputReportCallback", "10.5")
	registerFunc(&_iOHIDManagerRegisterInputReportWithTimeStampCallback, &_iOHIDManagerRegisterInputReportWithTimeStampCallbackErr, frameworkHandle, "IOHIDManagerRegisterInputReportWithTimeStampCallback", "10.15")
	registerFunc(&_iOHIDManagerRegisterInputValueCallback, &_iOHIDManagerRegisterInputValueCallbackErr, frameworkHandle, "IOHIDManagerRegisterInputValueCallback", "10.5")
	registerFunc(&_iOHIDManagerSaveToPropertyDomain, &_iOHIDManagerSaveToPropertyDomainErr, frameworkHandle, "IOHIDManagerSaveToPropertyDomain", "10.6")
	registerFunc(&_iOHIDManagerScheduleWithRunLoop, &_iOHIDManagerScheduleWithRunLoopErr, frameworkHandle, "IOHIDManagerScheduleWithRunLoop", "10.5")
	registerFunc(&_iOHIDManagerSetCancelHandler, &_iOHIDManagerSetCancelHandlerErr, frameworkHandle, "IOHIDManagerSetCancelHandler", "10.15")
	registerFunc(&_iOHIDManagerSetDeviceMatching, &_iOHIDManagerSetDeviceMatchingErr, frameworkHandle, "IOHIDManagerSetDeviceMatching", "10.5")
	registerFunc(&_iOHIDManagerSetDeviceMatchingMultiple, &_iOHIDManagerSetDeviceMatchingMultipleErr, frameworkHandle, "IOHIDManagerSetDeviceMatchingMultiple", "10.5")
	registerFunc(&_iOHIDManagerSetDispatchQueue, &_iOHIDManagerSetDispatchQueueErr, frameworkHandle, "IOHIDManagerSetDispatchQueue", "10.15")
	registerFunc(&_iOHIDManagerSetInputValueMatching, &_iOHIDManagerSetInputValueMatchingErr, frameworkHandle, "IOHIDManagerSetInputValueMatching", "10.5")
	registerFunc(&_iOHIDManagerSetInputValueMatchingMultiple, &_iOHIDManagerSetInputValueMatchingMultipleErr, frameworkHandle, "IOHIDManagerSetInputValueMatchingMultiple", "10.5")
	registerFunc(&_iOHIDManagerSetProperty, &_iOHIDManagerSetPropertyErr, frameworkHandle, "IOHIDManagerSetProperty", "10.5")
	registerFunc(&_iOHIDManagerUnscheduleFromRunLoop, &_iOHIDManagerUnscheduleFromRunLoopErr, frameworkHandle, "IOHIDManagerUnscheduleFromRunLoop", "10.5")
	registerFunc(&_iOHIDPostEvent, &_iOHIDPostEventErr, frameworkHandle, "IOHIDPostEvent", "10.0")
	registerFunc(&_iOHIDQueueActivate, &_iOHIDQueueActivateErr, frameworkHandle, "IOHIDQueueActivate", "10.15")
	registerFunc(&_iOHIDQueueAddElement, &_iOHIDQueueAddElementErr, frameworkHandle, "IOHIDQueueAddElement", "10.5")
	registerFunc(&_iOHIDQueueCancel, &_iOHIDQueueCancelErr, frameworkHandle, "IOHIDQueueCancel", "10.15")
	registerFunc(&_iOHIDQueueContainsElement, &_iOHIDQueueContainsElementErr, frameworkHandle, "IOHIDQueueContainsElement", "10.5")
	registerFunc(&_iOHIDQueueCopyNextValue, &_iOHIDQueueCopyNextValueErr, frameworkHandle, "IOHIDQueueCopyNextValue", "10.5")
	registerFunc(&_iOHIDQueueCopyNextValueWithTimeout, &_iOHIDQueueCopyNextValueWithTimeoutErr, frameworkHandle, "IOHIDQueueCopyNextValueWithTimeout", "10.5")
	registerFunc(&_iOHIDQueueCreate, &_iOHIDQueueCreateErr, frameworkHandle, "IOHIDQueueCreate", "10.5")
	registerFunc(&_iOHIDQueueGetDepth, &_iOHIDQueueGetDepthErr, frameworkHandle, "IOHIDQueueGetDepth", "10.5")
	registerFunc(&_iOHIDQueueGetDevice, &_iOHIDQueueGetDeviceErr, frameworkHandle, "IOHIDQueueGetDevice", "10.5")
	registerSymbol(&_iOHIDQueueGetTypeIDSymbol, &_iOHIDQueueGetTypeIDErr, frameworkHandle, "IOHIDQueueGetTypeID", "10.5")
	registerFunc(&_iOHIDQueueRegisterValueAvailableCallback, &_iOHIDQueueRegisterValueAvailableCallbackErr, frameworkHandle, "IOHIDQueueRegisterValueAvailableCallback", "10.5")
	registerFunc(&_iOHIDQueueRemoveElement, &_iOHIDQueueRemoveElementErr, frameworkHandle, "IOHIDQueueRemoveElement", "10.5")
	registerFunc(&_iOHIDQueueScheduleWithRunLoop, &_iOHIDQueueScheduleWithRunLoopErr, frameworkHandle, "IOHIDQueueScheduleWithRunLoop", "10.5")
	registerFunc(&_iOHIDQueueSetCancelHandler, &_iOHIDQueueSetCancelHandlerErr, frameworkHandle, "IOHIDQueueSetCancelHandler", "10.15")
	registerFunc(&_iOHIDQueueSetDepth, &_iOHIDQueueSetDepthErr, frameworkHandle, "IOHIDQueueSetDepth", "10.5")
	registerFunc(&_iOHIDQueueSetDispatchQueue, &_iOHIDQueueSetDispatchQueueErr, frameworkHandle, "IOHIDQueueSetDispatchQueue", "10.15")
	registerFunc(&_iOHIDQueueStart, &_iOHIDQueueStartErr, frameworkHandle, "IOHIDQueueStart", "10.5")
	registerFunc(&_iOHIDQueueStop, &_iOHIDQueueStopErr, frameworkHandle, "IOHIDQueueStop", "10.5")
	registerFunc(&_iOHIDQueueUnscheduleFromRunLoop, &_iOHIDQueueUnscheduleFromRunLoopErr, frameworkHandle, "IOHIDQueueUnscheduleFromRunLoop", "10.5")
	registerSymbol(&_iOHIDRegisterVirtualDisplaySymbol, &_iOHIDRegisterVirtualDisplayErr, frameworkHandle, "IOHIDRegisterVirtualDisplay", "10.0")
	registerSymbol(&_iOHIDRequestAccessSymbol, &_iOHIDRequestAccessErr, frameworkHandle, "IOHIDRequestAccess", "10.15")
	registerFunc(&_iOHIDServiceClientConformsTo, &_iOHIDServiceClientConformsToErr, frameworkHandle, "IOHIDServiceClientConformsTo", "10.12")
	registerFunc(&_iOHIDServiceClientCopyProperty, &_iOHIDServiceClientCopyPropertyErr, frameworkHandle, "IOHIDServiceClientCopyProperty", "10.12")
	registerFunc(&_iOHIDServiceClientGetRegistryID, &_iOHIDServiceClientGetRegistryIDErr, frameworkHandle, "IOHIDServiceClientGetRegistryID", "10.12")
	registerSymbol(&_iOHIDServiceClientGetTypeIDSymbol, &_iOHIDServiceClientGetTypeIDErr, frameworkHandle, "IOHIDServiceClientGetTypeID", "10.12")
	registerFunc(&_iOHIDServiceClientSetProperty, &_iOHIDServiceClientSetPropertyErr, frameworkHandle, "IOHIDServiceClientSetProperty", "10.12")
	registerSymbol(&_iOHIDSetAccelerationWithKeySymbol, &_iOHIDSetAccelerationWithKeyErr, frameworkHandle, "IOHIDSetAccelerationWithKey", "10.0")
	registerFunc(&_iOHIDSetCFTypeParameter, &_iOHIDSetCFTypeParameterErr, frameworkHandle, "IOHIDSetCFTypeParameter", "10.3")
	registerSymbol(&_iOHIDSetCursorEnableSymbol, &_iOHIDSetCursorEnableErr, frameworkHandle, "IOHIDSetCursorEnable", "10.0")
	registerSymbol(&_iOHIDSetEventsEnableSymbol, &_iOHIDSetEventsEnableErr, frameworkHandle, "IOHIDSetEventsEnable", "10.0")
	registerSymbol(&_iOHIDSetModifierLockStateSymbol, &_iOHIDSetModifierLockStateErr, frameworkHandle, "IOHIDSetModifierLockState", "10.6")
	registerSymbol(&_iOHIDSetMouseAccelerationSymbol, &_iOHIDSetMouseAccelerationErr, frameworkHandle, "IOHIDSetMouseAcceleration", "10.0")
	registerSymbol(&_iOHIDSetMouseButtonModeSymbol, &_iOHIDSetMouseButtonModeErr, frameworkHandle, "IOHIDSetMouseButtonMode", "10.0")
	registerSymbol(&_iOHIDSetMouseLocationSymbol, &_iOHIDSetMouseLocationErr, frameworkHandle, "IOHIDSetMouseLocation", "10.0")
	registerSymbol(&_iOHIDSetParameterSymbol, &_iOHIDSetParameterErr, frameworkHandle, "IOHIDSetParameter", "10.0")
	registerSymbol(&_iOHIDSetScrollAccelerationSymbol, &_iOHIDSetScrollAccelerationErr, frameworkHandle, "IOHIDSetScrollAcceleration", "10.0")
	registerSymbol(&_iOHIDSetStateForSelectorSymbol, &_iOHIDSetStateForSelectorErr, frameworkHandle, "IOHIDSetStateForSelector", "10.9")
	registerSymbol(&_iOHIDSetVirtualDisplayBoundsSymbol, &_iOHIDSetVirtualDisplayBoundsErr, frameworkHandle, "IOHIDSetVirtualDisplayBounds", "10.0")
	registerFunc(&_iOHIDTransactionAddElement, &_iOHIDTransactionAddElementErr, frameworkHandle, "IOHIDTransactionAddElement", "10.5")
	registerFunc(&_iOHIDTransactionClear, &_iOHIDTransactionClearErr, frameworkHandle, "IOHIDTransactionClear", "10.5")
	registerFunc(&_iOHIDTransactionCommit, &_iOHIDTransactionCommitErr, frameworkHandle, "IOHIDTransactionCommit", "10.5")
	registerFunc(&_iOHIDTransactionCommitWithCallback, &_iOHIDTransactionCommitWithCallbackErr, frameworkHandle, "IOHIDTransactionCommitWithCallback", "10.5")
	registerFunc(&_iOHIDTransactionContainsElement, &_iOHIDTransactionContainsElementErr, frameworkHandle, "IOHIDTransactionContainsElement", "10.5")
	registerFunc(&_iOHIDTransactionCreate, &_iOHIDTransactionCreateErr, frameworkHandle, "IOHIDTransactionCreate", "10.5")
	registerFunc(&_iOHIDTransactionGetDevice, &_iOHIDTransactionGetDeviceErr, frameworkHandle, "IOHIDTransactionGetDevice", "10.5")
	registerFunc(&_iOHIDTransactionGetDirection, &_iOHIDTransactionGetDirectionErr, frameworkHandle, "IOHIDTransactionGetDirection", "10.5")
	registerSymbol(&_iOHIDTransactionGetTypeIDSymbol, &_iOHIDTransactionGetTypeIDErr, frameworkHandle, "IOHIDTransactionGetTypeID", "10.5")
	registerFunc(&_iOHIDTransactionGetValue, &_iOHIDTransactionGetValueErr, frameworkHandle, "IOHIDTransactionGetValue", "10.5")
	registerFunc(&_iOHIDTransactionRemoveElement, &_iOHIDTransactionRemoveElementErr, frameworkHandle, "IOHIDTransactionRemoveElement", "10.5")
	registerFunc(&_iOHIDTransactionScheduleWithRunLoop, &_iOHIDTransactionScheduleWithRunLoopErr, frameworkHandle, "IOHIDTransactionScheduleWithRunLoop", "10.5")
	registerFunc(&_iOHIDTransactionSetDirection, &_iOHIDTransactionSetDirectionErr, frameworkHandle, "IOHIDTransactionSetDirection", "10.5")
	registerFunc(&_iOHIDTransactionSetValue, &_iOHIDTransactionSetValueErr, frameworkHandle, "IOHIDTransactionSetValue", "10.5")
	registerFunc(&_iOHIDTransactionUnscheduleFromRunLoop, &_iOHIDTransactionUnscheduleFromRunLoopErr, frameworkHandle, "IOHIDTransactionUnscheduleFromRunLoop", "10.5")
	registerSymbol(&_iOHIDUnregisterVirtualDisplaySymbol, &_iOHIDUnregisterVirtualDisplayErr, frameworkHandle, "IOHIDUnregisterVirtualDisplay", "10.0")
	registerFunc(&_iOHIDUserDeviceActivate, &_iOHIDUserDeviceActivateErr, frameworkHandle, "IOHIDUserDeviceActivate", "10.15")
	registerFunc(&_iOHIDUserDeviceCancel, &_iOHIDUserDeviceCancelErr, frameworkHandle, "IOHIDUserDeviceCancel", "10.15")
	registerFunc(&_iOHIDUserDeviceCopyProperty, &_iOHIDUserDeviceCopyPropertyErr, frameworkHandle, "IOHIDUserDeviceCopyProperty", "10.15")
	registerFunc(&_iOHIDUserDeviceCreateWithProperties, &_iOHIDUserDeviceCreateWithPropertiesErr, frameworkHandle, "IOHIDUserDeviceCreateWithProperties", "10.15")
	registerSymbol(&_iOHIDUserDeviceGetTypeIDSymbol, &_iOHIDUserDeviceGetTypeIDErr, frameworkHandle, "IOHIDUserDeviceGetTypeID", "10.15")
	registerFunc(&_iOHIDUserDeviceHandleReportWithTimeStamp, &_iOHIDUserDeviceHandleReportWithTimeStampErr, frameworkHandle, "IOHIDUserDeviceHandleReportWithTimeStamp", "10.15")
	registerFunc(&_iOHIDUserDeviceRegisterGetReportBlock, &_iOHIDUserDeviceRegisterGetReportBlockErr, frameworkHandle, "IOHIDUserDeviceRegisterGetReportBlock", "10.15")
	registerFunc(&_iOHIDUserDeviceRegisterSetReportBlock, &_iOHIDUserDeviceRegisterSetReportBlockErr, frameworkHandle, "IOHIDUserDeviceRegisterSetReportBlock", "10.15")
	registerFunc(&_iOHIDUserDeviceSetCancelHandler, &_iOHIDUserDeviceSetCancelHandlerErr, frameworkHandle, "IOHIDUserDeviceSetCancelHandler", "10.15")
	registerFunc(&_iOHIDUserDeviceSetDispatchQueue, &_iOHIDUserDeviceSetDispatchQueueErr, frameworkHandle, "IOHIDUserDeviceSetDispatchQueue", "10.15")
	registerFunc(&_iOHIDUserDeviceSetProperty, &_iOHIDUserDeviceSetPropertyErr, frameworkHandle, "IOHIDUserDeviceSetProperty", "10.15")
	registerFunc(&_iOHIDValueCreateWithBytes, &_iOHIDValueCreateWithBytesErr, frameworkHandle, "IOHIDValueCreateWithBytes", "10.5")
	registerFunc(&_iOHIDValueCreateWithBytesNoCopy, &_iOHIDValueCreateWithBytesNoCopyErr, frameworkHandle, "IOHIDValueCreateWithBytesNoCopy", "10.5")
	registerFunc(&_iOHIDValueCreateWithIntegerValue, &_iOHIDValueCreateWithIntegerValueErr, frameworkHandle, "IOHIDValueCreateWithIntegerValue", "10.5")
	registerFunc(&_iOHIDValueGetBytePtr, &_iOHIDValueGetBytePtrErr, frameworkHandle, "IOHIDValueGetBytePtr", "10.5")
	registerFunc(&_iOHIDValueGetElement, &_iOHIDValueGetElementErr, frameworkHandle, "IOHIDValueGetElement", "10.5")
	registerFunc(&_iOHIDValueGetIntegerValue, &_iOHIDValueGetIntegerValueErr, frameworkHandle, "IOHIDValueGetIntegerValue", "10.5")
	registerFunc(&_iOHIDValueGetLength, &_iOHIDValueGetLengthErr, frameworkHandle, "IOHIDValueGetLength", "10.5")
	registerFunc(&_iOHIDValueGetScaledValue, &_iOHIDValueGetScaledValueErr, frameworkHandle, "IOHIDValueGetScaledValue", "10.5")
	registerFunc(&_iOHIDValueGetTimeStamp, &_iOHIDValueGetTimeStampErr, frameworkHandle, "IOHIDValueGetTimeStamp", "10.5")
	registerSymbol(&_iOHIDValueGetTypeIDSymbol, &_iOHIDValueGetTypeIDErr, frameworkHandle, "IOHIDValueGetTypeID", "10.5")
	registerFunc(&_iOI2CCopyInterfaceForID, &_iOI2CCopyInterfaceForIDErr, frameworkHandle, "IOI2CCopyInterfaceForID", "10.3")
	registerFunc(&_iOI2CInterfaceClose, &_iOI2CInterfaceCloseErr, frameworkHandle, "IOI2CInterfaceClose", "10.3")
	registerFunc(&_iOI2CInterfaceOpen, &_iOI2CInterfaceOpenErr, frameworkHandle, "IOI2CInterfaceOpen", "10.3")
	registerFunc(&_iOI2CSendRequest, &_iOI2CSendRequestErr, frameworkHandle, "IOI2CSendRequest", "10.3")
	registerSymbol(&_iOIteratorIsValidSymbol, &_iOIteratorIsValidErr, frameworkHandle, "IOIteratorIsValid", "10.0")
	registerSymbol(&_iOIteratorNextSymbol, &_iOIteratorNextErr, frameworkHandle, "IOIteratorNext", "10.0")
	registerSymbol(&_iOIteratorResetSymbol, &_iOIteratorResetErr, frameworkHandle, "IOIteratorReset", "10.0")
	registerSymbol(&_iOKitGetBusyStateSymbol, &_iOKitGetBusyStateErr, frameworkHandle, "IOKitGetBusyState", "10.0")
	registerSymbol(&_iOKitWaitQuietSymbol, &_iOKitWaitQuietErr, frameworkHandle, "IOKitWaitQuiet", "10.0")
	registerSymbol(&_iOMainPortSymbol, &_iOMainPortErr, frameworkHandle, "IOMainPort", "12.0")
	registerSymbol(&_iOMasterPortSymbol, &_iOMasterPortErr, frameworkHandle, "IOMasterPort", "10.0")
	registerFunc(&_iONetworkClose, &_iONetworkCloseErr, frameworkHandle, "IONetworkClose", "10.0")
	registerFunc(&_iONetworkGetDataCapacity, &_iONetworkGetDataCapacityErr, frameworkHandle, "IONetworkGetDataCapacity", "10.0")
	registerFunc(&_iONetworkGetDataHandle, &_iONetworkGetDataHandleErr, frameworkHandle, "IONetworkGetDataHandle", "10.0")
	registerFunc(&_iONetworkGetPacketFiltersMask, &_iONetworkGetPacketFiltersMaskErr, frameworkHandle, "IONetworkGetPacketFiltersMask", "10.1")
	registerFunc(&_iONetworkOpen, &_iONetworkOpenErr, frameworkHandle, "IONetworkOpen", "10.0")
	registerFunc(&_iONetworkReadData, &_iONetworkReadDataErr, frameworkHandle, "IONetworkReadData", "10.0")
	registerFunc(&_iONetworkResetData, &_iONetworkResetDataErr, frameworkHandle, "IONetworkResetData", "10.0")
	registerFunc(&_iONetworkSetPacketFiltersMask, &_iONetworkSetPacketFiltersMaskErr, frameworkHandle, "IONetworkSetPacketFiltersMask", "10.1")
	registerFunc(&_iONetworkWriteData, &_iONetworkWriteDataErr, frameworkHandle, "IONetworkWriteData", "10.0")
	registerFunc(&_iONotificationPortCreate, &_iONotificationPortCreateErr, frameworkHandle, "IONotificationPortCreate", "10.0")
	registerFunc(&_iONotificationPortDestroy, &_iONotificationPortDestroyErr, frameworkHandle, "IONotificationPortDestroy", "10.0")
	registerFunc(&_iONotificationPortGetMachPort, &_iONotificationPortGetMachPortErr, frameworkHandle, "IONotificationPortGetMachPort", "10.0")
	registerFunc(&_iONotificationPortGetRunLoopSource, &_iONotificationPortGetRunLoopSourceErr, frameworkHandle, "IONotificationPortGetRunLoopSource", "10.0")
	registerFunc(&_iONotificationPortSetDispatchQueue, &_iONotificationPortSetDispatchQueueErr, frameworkHandle, "IONotificationPortSetDispatchQueue", "10.6")
	registerFunc(&_iONotificationPortSetImportanceReceiver, &_iONotificationPortSetImportanceReceiverErr, frameworkHandle, "IONotificationPortSetImportanceReceiver", "10.13")
	registerFunc(&_iOObjectConformsTo, &_iOObjectConformsToErr, frameworkHandle, "IOObjectConformsTo", "10.0")
	registerSymbol(&_iOObjectCopyBundleIdentifierForClassSymbol, &_iOObjectCopyBundleIdentifierForClassErr, frameworkHandle, "IOObjectCopyBundleIdentifierForClass", "10.4")
	registerSymbol(&_iOObjectCopyClassSymbol, &_iOObjectCopyClassErr, frameworkHandle, "IOObjectCopyClass", "10.4")
	registerSymbol(&_iOObjectCopySuperclassForClassSymbol, &_iOObjectCopySuperclassForClassErr, frameworkHandle, "IOObjectCopySuperclassForClass", "10.4")
	registerFunc(&_iOObjectGetClass, &_iOObjectGetClassErr, frameworkHandle, "IOObjectGetClass", "10.0")
	registerSymbol(&_iOObjectGetKernelRetainCountSymbol, &_iOObjectGetKernelRetainCountErr, frameworkHandle, "IOObjectGetKernelRetainCount", "10.6")
	registerSymbol(&_iOObjectGetRetainCountSymbol, &_iOObjectGetRetainCountErr, frameworkHandle, "IOObjectGetRetainCount", "10.0")
	registerSymbol(&_iOObjectGetUserRetainCountSymbol, &_iOObjectGetUserRetainCountErr, frameworkHandle, "IOObjectGetUserRetainCount", "10.6")
	registerSymbol(&_iOObjectIsEqualToSymbol, &_iOObjectIsEqualToErr, frameworkHandle, "IOObjectIsEqualTo", "10.0")
	registerSymbol(&_iOObjectReleaseSymbol, &_iOObjectReleaseErr, frameworkHandle, "IOObjectRelease", "10.0")
	registerSymbol(&_iOObjectRetainSymbol, &_iOObjectRetainErr, frameworkHandle, "IOObjectRetain", "10.1")
	registerFunc(&_iOOpenFirmwarePathMatching, &_iOOpenFirmwarePathMatchingErr, frameworkHandle, "IOOpenFirmwarePathMatching", "10.0")
	registerSymbol(&_iOPMAssertionCopyPropertiesSymbol, &_iOPMAssertionCopyPropertiesErr, frameworkHandle, "IOPMAssertionCopyProperties", "10.7")
	registerFunc(&_iOPMAssertionCreate, &_iOPMAssertionCreateErr, frameworkHandle, "IOPMAssertionCreate", "10.5")
	registerFunc(&_iOPMAssertionCreateWithDescription, &_iOPMAssertionCreateWithDescriptionErr, frameworkHandle, "IOPMAssertionCreateWithDescription", "10.7")
	registerFunc(&_iOPMAssertionCreateWithName, &_iOPMAssertionCreateWithNameErr, frameworkHandle, "IOPMAssertionCreateWithName", "10.6")
	registerFunc(&_iOPMAssertionCreateWithProperties, &_iOPMAssertionCreateWithPropertiesErr, frameworkHandle, "IOPMAssertionCreateWithProperties", "10.7")
	registerFunc(&_iOPMAssertionDeclareUserActivity, &_iOPMAssertionDeclareUserActivityErr, frameworkHandle, "IOPMAssertionDeclareUserActivity", "10.7")
	registerFunc(&_iOPMAssertionRelease, &_iOPMAssertionReleaseErr, frameworkHandle, "IOPMAssertionRelease", "10.7")
	registerSymbol(&_iOPMAssertionRetainSymbol, &_iOPMAssertionRetainErr, frameworkHandle, "IOPMAssertionRetain", "10.7")
	registerFunc(&_iOPMAssertionSetProperty, &_iOPMAssertionSetPropertyErr, frameworkHandle, "IOPMAssertionSetProperty", "10.7")
	registerFunc(&_iOPMCancelScheduledPowerEvent, &_iOPMCancelScheduledPowerEventErr, frameworkHandle, "IOPMCancelScheduledPowerEvent", "10.3")
	registerFunc(&_iOPMCopyAssertionsByProcess, &_iOPMCopyAssertionsByProcessErr, frameworkHandle, "IOPMCopyAssertionsByProcess", "10.7")
	registerFunc(&_iOPMCopyAssertionsStatus, &_iOPMCopyAssertionsStatusErr, frameworkHandle, "IOPMCopyAssertionsStatus", "10.7")
	registerFunc(&_iOPMCopyBatteryInfo, &_iOPMCopyBatteryInfoErr, frameworkHandle, "IOPMCopyBatteryInfo", "10.0")
	registerFunc(&_iOPMCopyCPUPowerStatus, &_iOPMCopyCPUPowerStatusErr, frameworkHandle, "IOPMCopyCPUPowerStatus", "10.7")
	registerSymbol(&_iOPMCopyScheduledPowerEventsSymbol, &_iOPMCopyScheduledPowerEventsErr, frameworkHandle, "IOPMCopyScheduledPowerEvents", "10.3")
	registerFunc(&_iOPMDeclareNetworkClientActivity, &_iOPMDeclareNetworkClientActivityErr, frameworkHandle, "IOPMDeclareNetworkClientActivity", "10.9")
	registerSymbol(&_iOPMFindPowerManagementSymbol, &_iOPMFindPowerManagementErr, frameworkHandle, "IOPMFindPowerManagement", "10.0")
	registerFunc(&_iOPMGetAggressiveness, &_iOPMGetAggressivenessErr, frameworkHandle, "IOPMGetAggressiveness", "10.0")
	registerFunc(&_iOPMGetThermalWarningLevel, &_iOPMGetThermalWarningLevelErr, frameworkHandle, "IOPMGetThermalWarningLevel", "10.7")
	registerFunc(&_iOPMSchedulePowerEvent, &_iOPMSchedulePowerEventErr, frameworkHandle, "IOPMSchedulePowerEvent", "10.3")
	registerFunc(&_iOPMSetAggressiveness, &_iOPMSetAggressivenessErr, frameworkHandle, "IOPMSetAggressiveness", "10.0")
	registerSymbol(&_iOPMSleepEnabledSymbol, &_iOPMSleepEnabledErr, frameworkHandle, "IOPMSleepEnabled", "10.0")
	registerFunc(&_iOPMSleepSystem, &_iOPMSleepSystemErr, frameworkHandle, "IOPMSleepSystem", "10.0")
	registerSymbol(&_iOPSCopyExternalPowerAdapterDetailsSymbol, &_iOPSCopyExternalPowerAdapterDetailsErr, frameworkHandle, "IOPSCopyExternalPowerAdapterDetails", "10.6")
	registerFunc(&_iOPSCopyPowerSourcesInfo, &_iOPSCopyPowerSourcesInfoErr, frameworkHandle, "IOPSCopyPowerSourcesInfo", "10.2")
	registerFunc(&_iOPSCopyPowerSourcesList, &_iOPSCopyPowerSourcesListErr, frameworkHandle, "IOPSCopyPowerSourcesList", "10.2")
	registerSymbol(&_iOPSCreateLimitedPowerNotificationSymbol, &_iOPSCreateLimitedPowerNotificationErr, frameworkHandle, "IOPSCreateLimitedPowerNotification", "10.9")
	registerSymbol(&_iOPSGetBatteryWarningLevelSymbol, &_iOPSGetBatteryWarningLevelErr, frameworkHandle, "IOPSGetBatteryWarningLevel", "10.6")
	registerFunc(&_iOPSGetPowerSourceDescription, &_iOPSGetPowerSourceDescriptionErr, frameworkHandle, "IOPSGetPowerSourceDescription", "10.2")
	registerFunc(&_iOPSGetProvidingPowerSourceType, &_iOPSGetProvidingPowerSourceTypeErr, frameworkHandle, "IOPSGetProvidingPowerSourceType", "10.7")
	registerFunc(&_iOPSGetTimeRemainingEstimate, &_iOPSGetTimeRemainingEstimateErr, frameworkHandle, "IOPSGetTimeRemainingEstimate", "10.7")
	registerSymbol(&_iOPSNotificationCreateRunLoopSourceSymbol, &_iOPSNotificationCreateRunLoopSourceErr, frameworkHandle, "IOPSNotificationCreateRunLoopSource", "10.2")
	registerFunc(&_iORegisterApp, &_iORegisterAppErr, frameworkHandle, "IORegisterApp", "10.0")
	registerFunc(&_iORegisterForSystemPower, &_iORegisterForSystemPowerErr, frameworkHandle, "IORegisterForSystemPower", "10.0")
	registerFunc(&_iORegistryCreateIterator, &_iORegistryCreateIteratorErr, frameworkHandle, "IORegistryCreateIterator", "10.0")
	registerSymbol(&_iORegistryEntryCopyFromPathSymbol, &_iORegistryEntryCopyFromPathErr, frameworkHandle, "IORegistryEntryCopyFromPath", "10.11")
	registerFunc(&_iORegistryEntryCopyPath, &_iORegistryEntryCopyPathErr, frameworkHandle, "IORegistryEntryCopyPath", "10.11")
	registerSymbol(&_iORegistryEntryCreateCFPropertiesSymbol, &_iORegistryEntryCreateCFPropertiesErr, frameworkHandle, "IORegistryEntryCreateCFProperties", "10.0")
	registerFunc(&_iORegistryEntryCreateCFProperty, &_iORegistryEntryCreateCFPropertyErr, frameworkHandle, "IORegistryEntryCreateCFProperty", "10.0")
	registerFunc(&_iORegistryEntryCreateIterator, &_iORegistryEntryCreateIteratorErr, frameworkHandle, "IORegistryEntryCreateIterator", "10.0")
	registerFunc(&_iORegistryEntryFromPath, &_iORegistryEntryFromPathErr, frameworkHandle, "IORegistryEntryFromPath", "10.0")
	registerFunc(&_iORegistryEntryGetChildEntry, &_iORegistryEntryGetChildEntryErr, frameworkHandle, "IORegistryEntryGetChildEntry", "10.0")
	registerFunc(&_iORegistryEntryGetChildIterator, &_iORegistryEntryGetChildIteratorErr, frameworkHandle, "IORegistryEntryGetChildIterator", "10.0")
	registerFunc(&_iORegistryEntryGetLocationInPlane, &_iORegistryEntryGetLocationInPlaneErr, frameworkHandle, "IORegistryEntryGetLocationInPlane", "10.1")
	registerFunc(&_iORegistryEntryGetName, &_iORegistryEntryGetNameErr, frameworkHandle, "IORegistryEntryGetName", "10.0")
	registerFunc(&_iORegistryEntryGetNameInPlane, &_iORegistryEntryGetNameInPlaneErr, frameworkHandle, "IORegistryEntryGetNameInPlane", "10.0")
	registerFunc(&_iORegistryEntryGetParentEntry, &_iORegistryEntryGetParentEntryErr, frameworkHandle, "IORegistryEntryGetParentEntry", "10.0")
	registerFunc(&_iORegistryEntryGetParentIterator, &_iORegistryEntryGetParentIteratorErr, frameworkHandle, "IORegistryEntryGetParentIterator", "10.0")
	registerFunc(&_iORegistryEntryGetPath, &_iORegistryEntryGetPathErr, frameworkHandle, "IORegistryEntryGetPath", "10.0")
	registerFunc(&_iORegistryEntryGetProperty, &_iORegistryEntryGetPropertyErr, frameworkHandle, "IORegistryEntryGetProperty", "10.0")
	registerSymbol(&_iORegistryEntryGetRegistryEntryIDSymbol, &_iORegistryEntryGetRegistryEntryIDErr, frameworkHandle, "IORegistryEntryGetRegistryEntryID", "10.6")
	registerSymbol(&_iORegistryEntryIDMatchingSymbol, &_iORegistryEntryIDMatchingErr, frameworkHandle, "IORegistryEntryIDMatching", "10.6")
	registerFunc(&_iORegistryEntryInPlane, &_iORegistryEntryInPlaneErr, frameworkHandle, "IORegistryEntryInPlane", "10.0")
	registerFunc(&_iORegistryEntrySearchCFProperty, &_iORegistryEntrySearchCFPropertyErr, frameworkHandle, "IORegistryEntrySearchCFProperty", "10.1")
	registerFunc(&_iORegistryEntrySetCFProperties, &_iORegistryEntrySetCFPropertiesErr, frameworkHandle, "IORegistryEntrySetCFProperties", "10.0")
	registerFunc(&_iORegistryEntrySetCFProperty, &_iORegistryEntrySetCFPropertyErr, frameworkHandle, "IORegistryEntrySetCFProperty", "10.0")
	registerSymbol(&_iORegistryGetRootEntrySymbol, &_iORegistryGetRootEntryErr, frameworkHandle, "IORegistryGetRootEntry", "10.0")
	registerSymbol(&_iORegistryIteratorEnterEntrySymbol, &_iORegistryIteratorEnterEntryErr, frameworkHandle, "IORegistryIteratorEnterEntry", "10.0")
	registerSymbol(&_iORegistryIteratorExitEntrySymbol, &_iORegistryIteratorExitEntryErr, frameworkHandle, "IORegistryIteratorExitEntry", "10.0")
	registerFunc(&_iOServiceAddInterestNotification, &_iOServiceAddInterestNotificationErr, frameworkHandle, "IOServiceAddInterestNotification", "10.0")
	registerFunc(&_iOServiceAddMatchingNotification, &_iOServiceAddMatchingNotificationErr, frameworkHandle, "IOServiceAddMatchingNotification", "10.0")
	registerFunc(&_iOServiceAddNotification, &_iOServiceAddNotificationErr, frameworkHandle, "IOServiceAddNotification", "10.0")
	registerSymbol(&_iOServiceAuthorizeSymbol, &_iOServiceAuthorizeErr, frameworkHandle, "IOServiceAuthorize", "10.0")
	registerSymbol(&_iOServiceCloseSymbol, &_iOServiceCloseErr, frameworkHandle, "IOServiceClose", "10.0")
	registerSymbol(&_iOServiceGetBusyStateSymbol, &_iOServiceGetBusyStateErr, frameworkHandle, "IOServiceGetBusyState", "10.0")
	registerSymbol(&_iOServiceGetMatchingServiceSymbol, &_iOServiceGetMatchingServiceErr, frameworkHandle, "IOServiceGetMatchingService", "10.2")
	registerSymbol(&_iOServiceGetMatchingServicesSymbol, &_iOServiceGetMatchingServicesErr, frameworkHandle, "IOServiceGetMatchingServices", "10.0")
	registerSymbol(&_iOServiceMatchPropertyTableSymbol, &_iOServiceMatchPropertyTableErr, frameworkHandle, "IOServiceMatchPropertyTable", "10.0")
	registerFunc(&_iOServiceMatching, &_iOServiceMatchingErr, frameworkHandle, "IOServiceMatching", "10.0")
	registerFunc(&_iOServiceNameMatching, &_iOServiceNameMatchingErr, frameworkHandle, "IOServiceNameMatching", "10.0")
	registerFunc(&_iOServiceOFPathToBSDName, &_iOServiceOFPathToBSDNameErr, frameworkHandle, "IOServiceOFPathToBSDName", "10.0")
	registerSymbol(&_iOServiceOpenSymbol, &_iOServiceOpenErr, frameworkHandle, "IOServiceOpen", "10.0")
	registerSymbol(&_iOServiceOpenAsFileDescriptorSymbol, &_iOServiceOpenAsFileDescriptorErr, frameworkHandle, "IOServiceOpenAsFileDescriptor", "10.0")
	registerSymbol(&_iOServiceRequestProbeSymbol, &_iOServiceRequestProbeErr, frameworkHandle, "IOServiceRequestProbe", "10.0")
	registerSymbol(&_iOServiceWaitQuietSymbol, &_iOServiceWaitQuietErr, frameworkHandle, "IOServiceWaitQuiet", "10.0")
	registerSymbol(&_iOURLCreateDataAndPropertiesFromResourceSymbol, &_iOURLCreateDataAndPropertiesFromResourceErr, frameworkHandle, "IOURLCreateDataAndPropertiesFromResource", "10.0")
	registerFunc(&_iOURLCreatePropertyFromResource, &_iOURLCreatePropertyFromResourceErr, frameworkHandle, "IOURLCreatePropertyFromResource", "10.0")
	registerSymbol(&_kextManagerCopyLoadedKextInfoSymbol, &_kextManagerCopyLoadedKextInfoErr, frameworkHandle, "KextManagerCopyLoadedKextInfo", "10.7")
	registerSymbol(&_kextManagerCreateURLForBundleIdentifierSymbol, &_kextManagerCreateURLForBundleIdentifierErr, frameworkHandle, "KextManagerCreateURLForBundleIdentifier", "10.2")
	registerSymbol(&_kextManagerLoadKextWithIdentifierSymbol, &_kextManagerLoadKextWithIdentifierErr, frameworkHandle, "KextManagerLoadKextWithIdentifier", "10.6")
	registerSymbol(&_kextManagerLoadKextWithURLSymbol, &_kextManagerLoadKextWithURLErr, frameworkHandle, "KextManagerLoadKextWithURL", "10.6")
	registerSymbol(&_kextManagerUnloadKextWithIdentifierSymbol, &_kextManagerUnloadKextWithIdentifierErr, frameworkHandle, "KextManagerUnloadKextWithIdentifier", "10.7")
	registerSymbol(&_nXClickTimeSymbol, &_nXClickTimeErr, frameworkHandle, "NXClickTime", "10.0")
	registerSymbol(&_nXCloseEventStatusSymbol, &_nXCloseEventStatusErr, frameworkHandle, "NXCloseEventStatus", "10.0")
	registerFunc(&_nXEventSystemInfo, &_nXEventSystemInfoErr, frameworkHandle, "NXEventSystemInfo", "10.3")
	registerSymbol(&_nXGetClickSpaceSymbol, &_nXGetClickSpaceErr, frameworkHandle, "NXGetClickSpace", "10.0")
	registerSymbol(&_nXKeyRepeatIntervalSymbol, &_nXKeyRepeatIntervalErr, frameworkHandle, "NXKeyRepeatInterval", "10.0")
	registerSymbol(&_nXKeyRepeatThresholdSymbol, &_nXKeyRepeatThresholdErr, frameworkHandle, "NXKeyRepeatThreshold", "10.0")
	registerSymbol(&_nXOpenEventStatusSymbol, &_nXOpenEventStatusErr, frameworkHandle, "NXOpenEventStatus", "10.0")
	registerSymbol(&_nXResetKeyboardSymbol, &_nXResetKeyboardErr, frameworkHandle, "NXResetKeyboard", "10.3")
	registerSymbol(&_nXResetMouseSymbol, &_nXResetMouseErr, frameworkHandle, "NXResetMouse", "10.3")
	registerSymbol(&_nXSetClickSpaceSymbol, &_nXSetClickSpaceErr, frameworkHandle, "NXSetClickSpace", "10.0")
	registerSymbol(&_nXSetClickTimeSymbol, &_nXSetClickTimeErr, frameworkHandle, "NXSetClickTime", "10.0")
	registerSymbol(&_nXSetKeyRepeatIntervalSymbol, &_nXSetKeyRepeatIntervalErr, frameworkHandle, "NXSetKeyRepeatInterval", "10.0")
	registerSymbol(&_nXSetKeyRepeatThresholdSymbol, &_nXSetKeyRepeatThresholdErr, frameworkHandle, "NXSetKeyRepeatThreshold", "10.0")
	registerSymbol(&_oSGetNotificationFromMessageSymbol, &_oSGetNotificationFromMessageErr, frameworkHandle, "OSGetNotificationFromMessage", "10.0")
}
