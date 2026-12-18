// Code generated from Apple documentation for CoreMediaIO. DO NOT EDIT.

package coremediaio

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/internal/appleffi"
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
		return fmt.Sprintf("CoreMediaIO: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("CoreMediaIO: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("CoreMediaIO: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("CoreMediaIO: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in CoreMediaIO, whether or not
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
		return 0, fmt.Errorf("CoreMediaIO: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the CoreMediaIO C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the CoreMediaIO C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the CoreMediaIO symbol name into fptr, which must be a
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
			err = fmt.Errorf("CoreMediaIO: bind symbol %s: %v", name, r)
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

var _cMIODeviceProcessAVCCommandSymbol uintptr
var _cMIODeviceProcessAVCCommandErr error

// TryCMIODeviceProcessAVCCommand is like [CMIODeviceProcessAVCCommand] but returns an error
// instead of panicking if CMIODeviceProcessAVCCommand is unavailable at run time.
func TryCMIODeviceProcessAVCCommand(deviceID CMIODeviceID, ioAVCCommand *CMIODeviceAVCCommand) (int32, error) {
	if _cMIODeviceProcessAVCCommandSymbol == 0 {
		return 0, symbolCallError("CMIODeviceProcessAVCCommand", "10.7", _cMIODeviceProcessAVCCommandErr)
	}
	_r1 := appleffi.Call2(_cMIODeviceProcessAVCCommandSymbol, uintptr(deviceID), uintptr(unsafe.Pointer(ioAVCCommand)))
	return int32(_r1), nil
}

// CMIODeviceProcessAVCCommand.
//
// It panics if CMIODeviceProcessAVCCommand is unavailable at run time;
// use [TryCMIODeviceProcessAVCCommand] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIODeviceProcessAVCCommand(_:_:)
func CMIODeviceProcessAVCCommand(deviceID CMIODeviceID, ioAVCCommand *CMIODeviceAVCCommand) int32 {
	result, callErr := TryCMIODeviceProcessAVCCommand(deviceID, ioAVCCommand)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIODeviceProcessRS422CommandSymbol uintptr
var _cMIODeviceProcessRS422CommandErr error

// TryCMIODeviceProcessRS422Command is like [CMIODeviceProcessRS422Command] but returns an error
// instead of panicking if CMIODeviceProcessRS422Command is unavailable at run time.
func TryCMIODeviceProcessRS422Command(deviceID CMIODeviceID, ioRS422Command *CMIODeviceRS422Command) (int32, error) {
	if _cMIODeviceProcessRS422CommandSymbol == 0 {
		return 0, symbolCallError("CMIODeviceProcessRS422Command", "10.7", _cMIODeviceProcessRS422CommandErr)
	}
	_r1 := appleffi.Call2(_cMIODeviceProcessRS422CommandSymbol, uintptr(deviceID), uintptr(unsafe.Pointer(ioRS422Command)))
	return int32(_r1), nil
}

// CMIODeviceProcessRS422Command.
//
// It panics if CMIODeviceProcessRS422Command is unavailable at run time;
// use [TryCMIODeviceProcessRS422Command] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIODeviceProcessRS422Command(_:_:)
func CMIODeviceProcessRS422Command(deviceID CMIODeviceID, ioRS422Command *CMIODeviceRS422Command) int32 {
	result, callErr := TryCMIODeviceProcessRS422Command(deviceID, ioRS422Command)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIODeviceStartStreamSymbol uintptr
var _cMIODeviceStartStreamErr error

// TryCMIODeviceStartStream is like [CMIODeviceStartStream] but returns an error
// instead of panicking if CMIODeviceStartStream is unavailable at run time.
func TryCMIODeviceStartStream(deviceID CMIODeviceID, streamID CMIOStreamID) (int32, error) {
	if _cMIODeviceStartStreamSymbol == 0 {
		return 0, symbolCallError("CMIODeviceStartStream", "10.7", _cMIODeviceStartStreamErr)
	}
	_r1 := appleffi.Call2(_cMIODeviceStartStreamSymbol, uintptr(deviceID), uintptr(streamID))
	return int32(_r1), nil
}

// CMIODeviceStartStream.
//
// It panics if CMIODeviceStartStream is unavailable at run time;
// use [TryCMIODeviceStartStream] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIODeviceStartStream(_:_:)
func CMIODeviceStartStream(deviceID CMIODeviceID, streamID CMIOStreamID) int32 {
	result, callErr := TryCMIODeviceStartStream(deviceID, streamID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIODeviceStopStreamSymbol uintptr
var _cMIODeviceStopStreamErr error

// TryCMIODeviceStopStream is like [CMIODeviceStopStream] but returns an error
// instead of panicking if CMIODeviceStopStream is unavailable at run time.
func TryCMIODeviceStopStream(deviceID CMIODeviceID, streamID CMIOStreamID) (int32, error) {
	if _cMIODeviceStopStreamSymbol == 0 {
		return 0, symbolCallError("CMIODeviceStopStream", "10.7", _cMIODeviceStopStreamErr)
	}
	_r1 := appleffi.Call2(_cMIODeviceStopStreamSymbol, uintptr(deviceID), uintptr(streamID))
	return int32(_r1), nil
}

// CMIODeviceStopStream.
//
// It panics if CMIODeviceStopStream is unavailable at run time;
// use [TryCMIODeviceStopStream] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIODeviceStopStream(_:_:)
func CMIODeviceStopStream(deviceID CMIODeviceID, streamID CMIOStreamID) int32 {
	result, callErr := TryCMIODeviceStopStream(deviceID, streamID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOObjectAddPropertyListener func(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, listener CMIOObjectPropertyListenerProc, clientData unsafe.Pointer) int32
var _cMIOObjectAddPropertyListenerErr error

// TryCMIOObjectAddPropertyListener is like [CMIOObjectAddPropertyListener] but returns an error
// instead of panicking if CMIOObjectAddPropertyListener is unavailable at run time.
func TryCMIOObjectAddPropertyListener(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, listener CMIOObjectPropertyListenerProc, clientData unsafe.Pointer) (int32, error) {
	if _cMIOObjectAddPropertyListener == nil {
		return 0, symbolCallError("CMIOObjectAddPropertyListener", "10.7", _cMIOObjectAddPropertyListenerErr)
	}
	return _cMIOObjectAddPropertyListener(objectID, address, listener, clientData), nil
}

// CMIOObjectAddPropertyListener.
//
// It panics if CMIOObjectAddPropertyListener is unavailable at run time;
// use [TryCMIOObjectAddPropertyListener] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectAddPropertyListener(_:_:_:_:)
func CMIOObjectAddPropertyListener(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, listener CMIOObjectPropertyListenerProc, clientData unsafe.Pointer) int32 {
	result, callErr := TryCMIOObjectAddPropertyListener(objectID, address, listener, clientData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOObjectAddPropertyListenerBlock func(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, dispatchQueue uintptr, listener unsafe.Pointer) int32
var _cMIOObjectAddPropertyListenerBlockErr error

// TryCMIOObjectAddPropertyListenerBlock is like [CMIOObjectAddPropertyListenerBlock] but returns an error
// instead of panicking if CMIOObjectAddPropertyListenerBlock is unavailable at run time.
func TryCMIOObjectAddPropertyListenerBlock(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, dispatchQueue dispatch.Queue, listener CMIOObjectPropertyListenerBlock) (int32, error) {
	if _cMIOObjectAddPropertyListenerBlock == nil {
		return 0, symbolCallError("CMIOObjectAddPropertyListenerBlock", "10.8", _cMIOObjectAddPropertyListenerBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 uint32, blockArg1 *CMIOObjectPropertyAddress) {
		listener(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _cMIOObjectAddPropertyListenerBlock(objectID, address, uintptr(dispatchQueue.Handle()), _block0), nil
}

// CMIOObjectAddPropertyListenerBlock.
//
// It panics if CMIOObjectAddPropertyListenerBlock is unavailable at run time;
// use [TryCMIOObjectAddPropertyListenerBlock] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectAddPropertyListenerBlock(_:_:_:_:)
func CMIOObjectAddPropertyListenerBlock(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, dispatchQueue dispatch.Queue, listener CMIOObjectPropertyListenerBlock) int32 {
	result, callErr := TryCMIOObjectAddPropertyListenerBlock(objectID, address, dispatchQueue, listener)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOObjectCreateSymbol uintptr
var _cMIOObjectCreateErr error

// TryCMIOObjectCreate is like [CMIOObjectCreate] but returns an error
// instead of panicking if CMIOObjectCreate is unavailable at run time.
func TryCMIOObjectCreate(owningPlugIn CMIOHardwarePlugInRef, owningObjectID CMIOObjectID, classID CMIOClassID, objectID *CMIOObjectID) (int32, error) {
	if _cMIOObjectCreateSymbol == 0 {
		return 0, symbolCallError("CMIOObjectCreate", "10.7", _cMIOObjectCreateErr)
	}
	_r1 := appleffi.Call4(_cMIOObjectCreateSymbol, uintptr(unsafe.Pointer(owningPlugIn)), uintptr(owningObjectID), uintptr(classID), uintptr(unsafe.Pointer(objectID)))
	return int32(_r1), nil
}

// CMIOObjectCreate.
//
// It panics if CMIOObjectCreate is unavailable at run time;
// use [TryCMIOObjectCreate] to get an error instead.
//
// Introduced in macOS 10.7.
//
// Deprecated: Deprecated since macOS 12.3.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectCreate
func CMIOObjectCreate(owningPlugIn CMIOHardwarePlugInRef, owningObjectID CMIOObjectID, classID CMIOClassID, objectID *CMIOObjectID) int32 {
	result, callErr := TryCMIOObjectCreate(owningPlugIn, owningObjectID, classID, objectID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOObjectGetPropertyDataSymbol uintptr
var _cMIOObjectGetPropertyDataErr error

// TryCMIOObjectGetPropertyData is like [CMIOObjectGetPropertyData] but returns an error
// instead of panicking if CMIOObjectGetPropertyData is unavailable at run time.
func TryCMIOObjectGetPropertyData(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, qualifierDataSize uint32, qualifierData unsafe.Pointer, dataSize uint32, dataUsed *uint32, data unsafe.Pointer) (int32, error) {
	if _cMIOObjectGetPropertyDataSymbol == 0 {
		return 0, symbolCallError("CMIOObjectGetPropertyData", "10.7", _cMIOObjectGetPropertyDataErr)
	}
	_r1 := appleffi.Call7(_cMIOObjectGetPropertyDataSymbol, uintptr(objectID), uintptr(unsafe.Pointer(address)), uintptr(qualifierDataSize), uintptr(qualifierData), uintptr(dataSize), uintptr(unsafe.Pointer(dataUsed)), uintptr(data))
	return int32(_r1), nil
}

// CMIOObjectGetPropertyData.
//
// It panics if CMIOObjectGetPropertyData is unavailable at run time;
// use [TryCMIOObjectGetPropertyData] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectGetPropertyData(_:_:_:_:_:_:_:)
func CMIOObjectGetPropertyData(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, qualifierDataSize uint32, qualifierData unsafe.Pointer, dataSize uint32, dataUsed *uint32, data unsafe.Pointer) int32 {
	result, callErr := TryCMIOObjectGetPropertyData(objectID, address, qualifierDataSize, qualifierData, dataSize, dataUsed, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOObjectGetPropertyDataSizeSymbol uintptr
var _cMIOObjectGetPropertyDataSizeErr error

// TryCMIOObjectGetPropertyDataSize is like [CMIOObjectGetPropertyDataSize] but returns an error
// instead of panicking if CMIOObjectGetPropertyDataSize is unavailable at run time.
func TryCMIOObjectGetPropertyDataSize(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, qualifierDataSize uint32, qualifierData unsafe.Pointer, dataSize *uint32) (int32, error) {
	if _cMIOObjectGetPropertyDataSizeSymbol == 0 {
		return 0, symbolCallError("CMIOObjectGetPropertyDataSize", "10.7", _cMIOObjectGetPropertyDataSizeErr)
	}
	_r1 := appleffi.Call5(_cMIOObjectGetPropertyDataSizeSymbol, uintptr(objectID), uintptr(unsafe.Pointer(address)), uintptr(qualifierDataSize), uintptr(qualifierData), uintptr(unsafe.Pointer(dataSize)))
	return int32(_r1), nil
}

// CMIOObjectGetPropertyDataSize.
//
// It panics if CMIOObjectGetPropertyDataSize is unavailable at run time;
// use [TryCMIOObjectGetPropertyDataSize] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectGetPropertyDataSize(_:_:_:_:_:)
func CMIOObjectGetPropertyDataSize(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, qualifierDataSize uint32, qualifierData unsafe.Pointer, dataSize *uint32) int32 {
	result, callErr := TryCMIOObjectGetPropertyDataSize(objectID, address, qualifierDataSize, qualifierData, dataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOObjectHasPropertySymbol uintptr
var _cMIOObjectHasPropertyErr error

// TryCMIOObjectHasProperty is like [CMIOObjectHasProperty] but returns an error
// instead of panicking if CMIOObjectHasProperty is unavailable at run time.
func TryCMIOObjectHasProperty(objectID CMIOObjectID, address *CMIOObjectPropertyAddress) (bool, error) {
	if _cMIOObjectHasPropertySymbol == 0 {
		return false, symbolCallError("CMIOObjectHasProperty", "10.7", _cMIOObjectHasPropertyErr)
	}
	_r1 := appleffi.Call2(_cMIOObjectHasPropertySymbol, uintptr(objectID), uintptr(unsafe.Pointer(address)))
	return byte(_r1) != 0, nil
}

// CMIOObjectHasProperty.
//
// It panics if CMIOObjectHasProperty is unavailable at run time;
// use [TryCMIOObjectHasProperty] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectHasProperty(_:_:)
func CMIOObjectHasProperty(objectID CMIOObjectID, address *CMIOObjectPropertyAddress) bool {
	result, callErr := TryCMIOObjectHasProperty(objectID, address)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOObjectIsPropertySettableSymbol uintptr
var _cMIOObjectIsPropertySettableErr error

// TryCMIOObjectIsPropertySettable is like [CMIOObjectIsPropertySettable] but returns an error
// instead of panicking if CMIOObjectIsPropertySettable is unavailable at run time.
func TryCMIOObjectIsPropertySettable(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, isSettable *bool) (int32, error) {
	if _cMIOObjectIsPropertySettableSymbol == 0 {
		return 0, symbolCallError("CMIOObjectIsPropertySettable", "10.7", _cMIOObjectIsPropertySettableErr)
	}
	_r1 := appleffi.Call3(_cMIOObjectIsPropertySettableSymbol, uintptr(objectID), uintptr(unsafe.Pointer(address)), uintptr(unsafe.Pointer(isSettable)))
	return int32(_r1), nil
}

// CMIOObjectIsPropertySettable.
//
// It panics if CMIOObjectIsPropertySettable is unavailable at run time;
// use [TryCMIOObjectIsPropertySettable] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectIsPropertySettable(_:_:_:)
func CMIOObjectIsPropertySettable(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, isSettable *bool) int32 {
	result, callErr := TryCMIOObjectIsPropertySettable(objectID, address, isSettable)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOObjectPropertiesChangedSymbol uintptr
var _cMIOObjectPropertiesChangedErr error

// TryCMIOObjectPropertiesChanged is like [CMIOObjectPropertiesChanged] but returns an error
// instead of panicking if CMIOObjectPropertiesChanged is unavailable at run time.
func TryCMIOObjectPropertiesChanged(owningPlugIn CMIOHardwarePlugInRef, objectID CMIOObjectID, numberAddresses uint32, addresses *CMIOObjectPropertyAddress) (int32, error) {
	if _cMIOObjectPropertiesChangedSymbol == 0 {
		return 0, symbolCallError("CMIOObjectPropertiesChanged", "10.7", _cMIOObjectPropertiesChangedErr)
	}
	_r1 := appleffi.Call4(_cMIOObjectPropertiesChangedSymbol, uintptr(unsafe.Pointer(owningPlugIn)), uintptr(objectID), uintptr(numberAddresses), uintptr(unsafe.Pointer(addresses)))
	return int32(_r1), nil
}

// CMIOObjectPropertiesChanged.
//
// It panics if CMIOObjectPropertiesChanged is unavailable at run time;
// use [TryCMIOObjectPropertiesChanged] to get an error instead.
//
// Introduced in macOS 10.7.
//
// Deprecated: Deprecated since macOS 12.3.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectPropertiesChanged
func CMIOObjectPropertiesChanged(owningPlugIn CMIOHardwarePlugInRef, objectID CMIOObjectID, numberAddresses uint32, addresses *CMIOObjectPropertyAddress) int32 {
	result, callErr := TryCMIOObjectPropertiesChanged(owningPlugIn, objectID, numberAddresses, addresses)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOObjectRemovePropertyListener func(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, listener CMIOObjectPropertyListenerProc, clientData unsafe.Pointer) int32
var _cMIOObjectRemovePropertyListenerErr error

// TryCMIOObjectRemovePropertyListener is like [CMIOObjectRemovePropertyListener] but returns an error
// instead of panicking if CMIOObjectRemovePropertyListener is unavailable at run time.
func TryCMIOObjectRemovePropertyListener(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, listener CMIOObjectPropertyListenerProc, clientData unsafe.Pointer) (int32, error) {
	if _cMIOObjectRemovePropertyListener == nil {
		return 0, symbolCallError("CMIOObjectRemovePropertyListener", "10.7", _cMIOObjectRemovePropertyListenerErr)
	}
	return _cMIOObjectRemovePropertyListener(objectID, address, listener, clientData), nil
}

// CMIOObjectRemovePropertyListener.
//
// It panics if CMIOObjectRemovePropertyListener is unavailable at run time;
// use [TryCMIOObjectRemovePropertyListener] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectRemovePropertyListener(_:_:_:_:)
func CMIOObjectRemovePropertyListener(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, listener CMIOObjectPropertyListenerProc, clientData unsafe.Pointer) int32 {
	result, callErr := TryCMIOObjectRemovePropertyListener(objectID, address, listener, clientData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOObjectRemovePropertyListenerBlock func(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, dispatchQueue uintptr, listener unsafe.Pointer) int32
var _cMIOObjectRemovePropertyListenerBlockErr error

// TryCMIOObjectRemovePropertyListenerBlock is like [CMIOObjectRemovePropertyListenerBlock] but returns an error
// instead of panicking if CMIOObjectRemovePropertyListenerBlock is unavailable at run time.
func TryCMIOObjectRemovePropertyListenerBlock(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, dispatchQueue dispatch.Queue, listener CMIOObjectPropertyListenerBlock) (int32, error) {
	if _cMIOObjectRemovePropertyListenerBlock == nil {
		return 0, symbolCallError("CMIOObjectRemovePropertyListenerBlock", "10.8", _cMIOObjectRemovePropertyListenerBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 uint32, blockArg1 *CMIOObjectPropertyAddress) {
		listener(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _cMIOObjectRemovePropertyListenerBlock(objectID, address, uintptr(dispatchQueue.Handle()), _block0), nil
}

// CMIOObjectRemovePropertyListenerBlock.
//
// It panics if CMIOObjectRemovePropertyListenerBlock is unavailable at run time;
// use [TryCMIOObjectRemovePropertyListenerBlock] to get an error instead.
//
// Introduced in macOS 10.8.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectRemovePropertyListenerBlock(_:_:_:_:)
func CMIOObjectRemovePropertyListenerBlock(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, dispatchQueue dispatch.Queue, listener CMIOObjectPropertyListenerBlock) int32 {
	result, callErr := TryCMIOObjectRemovePropertyListenerBlock(objectID, address, dispatchQueue, listener)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOObjectSetPropertyDataSymbol uintptr
var _cMIOObjectSetPropertyDataErr error

// TryCMIOObjectSetPropertyData is like [CMIOObjectSetPropertyData] but returns an error
// instead of panicking if CMIOObjectSetPropertyData is unavailable at run time.
func TryCMIOObjectSetPropertyData(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, qualifierDataSize uint32, qualifierData unsafe.Pointer, dataSize uint32, data unsafe.Pointer) (int32, error) {
	if _cMIOObjectSetPropertyDataSymbol == 0 {
		return 0, symbolCallError("CMIOObjectSetPropertyData", "10.7", _cMIOObjectSetPropertyDataErr)
	}
	_r1 := appleffi.Call6(_cMIOObjectSetPropertyDataSymbol, uintptr(objectID), uintptr(unsafe.Pointer(address)), uintptr(qualifierDataSize), uintptr(qualifierData), uintptr(dataSize), uintptr(data))
	return int32(_r1), nil
}

// CMIOObjectSetPropertyData.
//
// It panics if CMIOObjectSetPropertyData is unavailable at run time;
// use [TryCMIOObjectSetPropertyData] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectSetPropertyData(_:_:_:_:_:_:)
func CMIOObjectSetPropertyData(objectID CMIOObjectID, address *CMIOObjectPropertyAddress, qualifierDataSize uint32, qualifierData unsafe.Pointer, dataSize uint32, data unsafe.Pointer) int32 {
	result, callErr := TryCMIOObjectSetPropertyData(objectID, address, qualifierDataSize, qualifierData, dataSize, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOObjectShowSymbol uintptr
var _cMIOObjectShowErr error

// TryCMIOObjectShow is like [CMIOObjectShow] but returns an error
// instead of panicking if CMIOObjectShow is unavailable at run time.
func TryCMIOObjectShow(objectID CMIOObjectID) error {
	if _cMIOObjectShowSymbol == 0 {
		return symbolCallError("CMIOObjectShow", "10.7", _cMIOObjectShowErr)
	}
	appleffi.Call1(_cMIOObjectShowSymbol, uintptr(objectID))
	return nil
}

// CMIOObjectShow.
//
// It panics if CMIOObjectShow is unavailable at run time;
// use [TryCMIOObjectShow] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectShow(_:)
func CMIOObjectShow(objectID CMIOObjectID) {
	if callErr := TryCMIOObjectShow(objectID); callErr != nil {
		panic(callErr)
	}
}

var _cMIOObjectsPublishedAndDiedSymbol uintptr
var _cMIOObjectsPublishedAndDiedErr error

// TryCMIOObjectsPublishedAndDied is like [CMIOObjectsPublishedAndDied] but returns an error
// instead of panicking if CMIOObjectsPublishedAndDied is unavailable at run time.
func TryCMIOObjectsPublishedAndDied(owningPlugIn CMIOHardwarePlugInRef, owningObjectID CMIOObjectID, numberPublishedCMIOObjects uint32, publishedCMIOObjects *CMIOObjectID, numberDeadCMIOObjects uint32, deadCMIOObjects *CMIOObjectID) (int32, error) {
	if _cMIOObjectsPublishedAndDiedSymbol == 0 {
		return 0, symbolCallError("CMIOObjectsPublishedAndDied", "10.7", _cMIOObjectsPublishedAndDiedErr)
	}
	_r1 := appleffi.Call6(_cMIOObjectsPublishedAndDiedSymbol, uintptr(unsafe.Pointer(owningPlugIn)), uintptr(owningObjectID), uintptr(numberPublishedCMIOObjects), uintptr(unsafe.Pointer(publishedCMIOObjects)), uintptr(numberDeadCMIOObjects), uintptr(unsafe.Pointer(deadCMIOObjects)))
	return int32(_r1), nil
}

// CMIOObjectsPublishedAndDied.
//
// It panics if CMIOObjectsPublishedAndDied is unavailable at run time;
// use [TryCMIOObjectsPublishedAndDied] to get an error instead.
//
// Introduced in macOS 10.7.
//
// Deprecated: Deprecated since macOS 12.3.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOObjectsPublishedAndDied
func CMIOObjectsPublishedAndDied(owningPlugIn CMIOHardwarePlugInRef, owningObjectID CMIOObjectID, numberPublishedCMIOObjects uint32, publishedCMIOObjects *CMIOObjectID, numberDeadCMIOObjects uint32, deadCMIOObjects *CMIOObjectID) int32 {
	result, callErr := TryCMIOObjectsPublishedAndDied(owningPlugIn, owningObjectID, numberPublishedCMIOObjects, publishedCMIOObjects, numberDeadCMIOObjects, deadCMIOObjects)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOSampleBufferCopyNonRequiredAttachmentsSymbol uintptr
var _cMIOSampleBufferCopyNonRequiredAttachmentsErr error

// TryCMIOSampleBufferCopyNonRequiredAttachments is like [CMIOSampleBufferCopyNonRequiredAttachments] but returns an error
// instead of panicking if CMIOSampleBufferCopyNonRequiredAttachments is unavailable at run time.
func TryCMIOSampleBufferCopyNonRequiredAttachments(sourceSBuf uintptr, destSBuf uintptr, attachmentMode uint32) (int32, error) {
	if _cMIOSampleBufferCopyNonRequiredAttachmentsSymbol == 0 {
		return 0, symbolCallError("CMIOSampleBufferCopyNonRequiredAttachments", "10.7", _cMIOSampleBufferCopyNonRequiredAttachmentsErr)
	}
	_r1 := appleffi.Call3(_cMIOSampleBufferCopyNonRequiredAttachmentsSymbol, sourceSBuf, destSBuf, uintptr(attachmentMode))
	return int32(_r1), nil
}

// CMIOSampleBufferCopyNonRequiredAttachments.
//
// It panics if CMIOSampleBufferCopyNonRequiredAttachments is unavailable at run time;
// use [TryCMIOSampleBufferCopyNonRequiredAttachments] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOSampleBufferCopyNonRequiredAttachments
func CMIOSampleBufferCopyNonRequiredAttachments(sourceSBuf uintptr, destSBuf uintptr, attachmentMode uint32) int32 {
	result, callErr := TryCMIOSampleBufferCopyNonRequiredAttachments(sourceSBuf, destSBuf, attachmentMode)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOSampleBufferCopySampleAttachmentsSymbol uintptr
var _cMIOSampleBufferCopySampleAttachmentsErr error

// TryCMIOSampleBufferCopySampleAttachments is like [CMIOSampleBufferCopySampleAttachments] but returns an error
// instead of panicking if CMIOSampleBufferCopySampleAttachments is unavailable at run time.
func TryCMIOSampleBufferCopySampleAttachments(sourceSBuf uintptr, destSBuf uintptr) (int32, error) {
	if _cMIOSampleBufferCopySampleAttachmentsSymbol == 0 {
		return 0, symbolCallError("CMIOSampleBufferCopySampleAttachments", "10.7", _cMIOSampleBufferCopySampleAttachmentsErr)
	}
	_r1 := appleffi.Call2(_cMIOSampleBufferCopySampleAttachmentsSymbol, sourceSBuf, destSBuf)
	return int32(_r1), nil
}

// CMIOSampleBufferCopySampleAttachments.
//
// It panics if CMIOSampleBufferCopySampleAttachments is unavailable at run time;
// use [TryCMIOSampleBufferCopySampleAttachments] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOSampleBufferCopySampleAttachments
func CMIOSampleBufferCopySampleAttachments(sourceSBuf uintptr, destSBuf uintptr) int32 {
	result, callErr := TryCMIOSampleBufferCopySampleAttachments(sourceSBuf, destSBuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOSampleBufferCreateSymbol uintptr
var _cMIOSampleBufferCreateErr error

// TryCMIOSampleBufferCreate is like [CMIOSampleBufferCreate] but returns an error
// instead of panicking if CMIOSampleBufferCreate is unavailable at run time.
func TryCMIOSampleBufferCreate(allocator corefoundation.CFAllocatorRef, dataBuffer coremedia.CMBlockBufferRef, formatDescription uintptr, numSamples uint32, numSampleTimingEntries uint32, sampleTimingArray *coremedia.CMSampleTimingInfo, numSampleSizeEntries uint32, sampleSizeArray *uintptr, sequenceNumber uint64, discontinuityFlags uint32, sBufOut *coremedia.CMSampleBufferRef) (int32, error) {
	if _cMIOSampleBufferCreateSymbol == 0 {
		return 0, symbolCallError("CMIOSampleBufferCreate", "10.7", _cMIOSampleBufferCreateErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if sampleTimingArray != nil {
		_pinner.Pin(sampleTimingArray)
	}
	if sampleSizeArray != nil {
		_pinner.Pin(sampleSizeArray)
	}
	if sBufOut != nil {
		_pinner.Pin(sBufOut)
	}
	_args[0] = uintptr(allocator)
	_args[1] = uintptr(dataBuffer)
	_args[2] = formatDescription
	_args[3] = uintptr(numSamples)
	_args[4] = uintptr(numSampleTimingEntries)
	_args[5] = uintptr(unsafe.Pointer(sampleTimingArray))
	_args[6] = uintptr(numSampleSizeEntries)
	_args[7] = uintptr(unsafe.Pointer(sampleSizeArray))
	_args[8] = uintptr(sequenceNumber)
	_args[9] = uintptr(discontinuityFlags)
	_args[10] = uintptr(unsafe.Pointer(sBufOut))
	_r1, _, _ := appleffi.CallWidths(_cMIOSampleBufferCreateSymbol, 11, &_args, 0, 0xc33c0)
	return int32(_r1), nil
}

// CMIOSampleBufferCreate.
//
// It panics if CMIOSampleBufferCreate is unavailable at run time;
// use [TryCMIOSampleBufferCreate] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOSampleBufferCreate
func CMIOSampleBufferCreate(allocator corefoundation.CFAllocatorRef, dataBuffer coremedia.CMBlockBufferRef, formatDescription uintptr, numSamples uint32, numSampleTimingEntries uint32, sampleTimingArray *coremedia.CMSampleTimingInfo, numSampleSizeEntries uint32, sampleSizeArray *uintptr, sequenceNumber uint64, discontinuityFlags uint32, sBufOut *coremedia.CMSampleBufferRef) int32 {
	result, callErr := TryCMIOSampleBufferCreate(allocator, dataBuffer, formatDescription, numSamples, numSampleTimingEntries, sampleTimingArray, numSampleSizeEntries, sampleSizeArray, sequenceNumber, discontinuityFlags, sBufOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOSampleBufferCreateForImageBuffer func(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, formatDescription uintptr, sampleTiming *coremedia.CMSampleTimingInfo, sequenceNumber uint64, discontinuityFlags uint32, sBufOut *coremedia.CMSampleBufferRef) int32
var _cMIOSampleBufferCreateForImageBufferErr error

// TryCMIOSampleBufferCreateForImageBuffer is like [CMIOSampleBufferCreateForImageBuffer] but returns an error
// instead of panicking if CMIOSampleBufferCreateForImageBuffer is unavailable at run time.
func TryCMIOSampleBufferCreateForImageBuffer(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, formatDescription uintptr, sampleTiming *coremedia.CMSampleTimingInfo, sequenceNumber uint64, discontinuityFlags uint32, sBufOut *coremedia.CMSampleBufferRef) (int32, error) {
	if _cMIOSampleBufferCreateForImageBuffer == nil {
		return 0, symbolCallError("CMIOSampleBufferCreateForImageBuffer", "10.7", _cMIOSampleBufferCreateForImageBufferErr)
	}
	return _cMIOSampleBufferCreateForImageBuffer(allocator, imageBuffer, formatDescription, sampleTiming, sequenceNumber, discontinuityFlags, sBufOut), nil
}

// CMIOSampleBufferCreateForImageBuffer.
//
// It panics if CMIOSampleBufferCreateForImageBuffer is unavailable at run time;
// use [TryCMIOSampleBufferCreateForImageBuffer] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOSampleBufferCreateForImageBuffer
func CMIOSampleBufferCreateForImageBuffer(allocator corefoundation.CFAllocatorRef, imageBuffer corevideo.CVImageBufferRef, formatDescription uintptr, sampleTiming *coremedia.CMSampleTimingInfo, sequenceNumber uint64, discontinuityFlags uint32, sBufOut *coremedia.CMSampleBufferRef) int32 {
	result, callErr := TryCMIOSampleBufferCreateForImageBuffer(allocator, imageBuffer, formatDescription, sampleTiming, sequenceNumber, discontinuityFlags, sBufOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOSampleBufferCreateNoDataMarkerSymbol uintptr
var _cMIOSampleBufferCreateNoDataMarkerErr error

// TryCMIOSampleBufferCreateNoDataMarker is like [CMIOSampleBufferCreateNoDataMarker] but returns an error
// instead of panicking if CMIOSampleBufferCreateNoDataMarker is unavailable at run time.
func TryCMIOSampleBufferCreateNoDataMarker(allocator corefoundation.CFAllocatorRef, noDataEvent uint32, formatDescription uintptr, sequenceNumber uint64, discontinuityFlags uint32, sBufOut *coremedia.CMSampleBufferRef) (int32, error) {
	if _cMIOSampleBufferCreateNoDataMarkerSymbol == 0 {
		return 0, symbolCallError("CMIOSampleBufferCreateNoDataMarker", "10.7", _cMIOSampleBufferCreateNoDataMarkerErr)
	}
	_r1 := appleffi.Call6(_cMIOSampleBufferCreateNoDataMarkerSymbol, uintptr(allocator), uintptr(noDataEvent), formatDescription, uintptr(sequenceNumber), uintptr(discontinuityFlags), uintptr(unsafe.Pointer(sBufOut)))
	return int32(_r1), nil
}

// CMIOSampleBufferCreateNoDataMarker.
//
// It panics if CMIOSampleBufferCreateNoDataMarker is unavailable at run time;
// use [TryCMIOSampleBufferCreateNoDataMarker] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOSampleBufferCreateNoDataMarker
func CMIOSampleBufferCreateNoDataMarker(allocator corefoundation.CFAllocatorRef, noDataEvent uint32, formatDescription uintptr, sequenceNumber uint64, discontinuityFlags uint32, sBufOut *coremedia.CMSampleBufferRef) int32 {
	result, callErr := TryCMIOSampleBufferCreateNoDataMarker(allocator, noDataEvent, formatDescription, sequenceNumber, discontinuityFlags, sBufOut)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOSampleBufferGetDiscontinuityFlagsSymbol uintptr
var _cMIOSampleBufferGetDiscontinuityFlagsErr error

// TryCMIOSampleBufferGetDiscontinuityFlags is like [CMIOSampleBufferGetDiscontinuityFlags] but returns an error
// instead of panicking if CMIOSampleBufferGetDiscontinuityFlags is unavailable at run time.
func TryCMIOSampleBufferGetDiscontinuityFlags(sbuf uintptr) (uint32, error) {
	if _cMIOSampleBufferGetDiscontinuityFlagsSymbol == 0 {
		return 0, symbolCallError("CMIOSampleBufferGetDiscontinuityFlags", "10.7", _cMIOSampleBufferGetDiscontinuityFlagsErr)
	}
	_r1 := appleffi.Call1(_cMIOSampleBufferGetDiscontinuityFlagsSymbol, sbuf)
	return uint32(_r1), nil
}

// CMIOSampleBufferGetDiscontinuityFlags.
//
// It panics if CMIOSampleBufferGetDiscontinuityFlags is unavailable at run time;
// use [TryCMIOSampleBufferGetDiscontinuityFlags] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOSampleBufferGetDiscontinuityFlags
func CMIOSampleBufferGetDiscontinuityFlags(sbuf uintptr) uint32 {
	result, callErr := TryCMIOSampleBufferGetDiscontinuityFlags(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOSampleBufferGetSequenceNumberSymbol uintptr
var _cMIOSampleBufferGetSequenceNumberErr error

// TryCMIOSampleBufferGetSequenceNumber is like [CMIOSampleBufferGetSequenceNumber] but returns an error
// instead of panicking if CMIOSampleBufferGetSequenceNumber is unavailable at run time.
func TryCMIOSampleBufferGetSequenceNumber(sbuf uintptr) (uint64, error) {
	if _cMIOSampleBufferGetSequenceNumberSymbol == 0 {
		return 0, symbolCallError("CMIOSampleBufferGetSequenceNumber", "10.7", _cMIOSampleBufferGetSequenceNumberErr)
	}
	_r1 := appleffi.Call1(_cMIOSampleBufferGetSequenceNumberSymbol, sbuf)
	return uint64(_r1), nil
}

// CMIOSampleBufferGetSequenceNumber.
//
// It panics if CMIOSampleBufferGetSequenceNumber is unavailable at run time;
// use [TryCMIOSampleBufferGetSequenceNumber] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOSampleBufferGetSequenceNumber
func CMIOSampleBufferGetSequenceNumber(sbuf uintptr) uint64 {
	result, callErr := TryCMIOSampleBufferGetSequenceNumber(sbuf)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOSampleBufferSetDiscontinuityFlagsSymbol uintptr
var _cMIOSampleBufferSetDiscontinuityFlagsErr error

// TryCMIOSampleBufferSetDiscontinuityFlags is like [CMIOSampleBufferSetDiscontinuityFlags] but returns an error
// instead of panicking if CMIOSampleBufferSetDiscontinuityFlags is unavailable at run time.
func TryCMIOSampleBufferSetDiscontinuityFlags(allocator corefoundation.CFAllocatorRef, sbuf uintptr, discontinuityFlags uint32) error {
	if _cMIOSampleBufferSetDiscontinuityFlagsSymbol == 0 {
		return symbolCallError("CMIOSampleBufferSetDiscontinuityFlags", "10.7", _cMIOSampleBufferSetDiscontinuityFlagsErr)
	}
	appleffi.Call3(_cMIOSampleBufferSetDiscontinuityFlagsSymbol, uintptr(allocator), sbuf, uintptr(discontinuityFlags))
	return nil
}

// CMIOSampleBufferSetDiscontinuityFlags.
//
// It panics if CMIOSampleBufferSetDiscontinuityFlags is unavailable at run time;
// use [TryCMIOSampleBufferSetDiscontinuityFlags] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOSampleBufferSetDiscontinuityFlags
func CMIOSampleBufferSetDiscontinuityFlags(allocator corefoundation.CFAllocatorRef, sbuf uintptr, discontinuityFlags uint32) {
	if callErr := TryCMIOSampleBufferSetDiscontinuityFlags(allocator, sbuf, discontinuityFlags); callErr != nil {
		panic(callErr)
	}
}

var _cMIOSampleBufferSetSequenceNumberSymbol uintptr
var _cMIOSampleBufferSetSequenceNumberErr error

// TryCMIOSampleBufferSetSequenceNumber is like [CMIOSampleBufferSetSequenceNumber] but returns an error
// instead of panicking if CMIOSampleBufferSetSequenceNumber is unavailable at run time.
func TryCMIOSampleBufferSetSequenceNumber(allocator corefoundation.CFAllocatorRef, sbuf uintptr, sequenceNumber uint64) error {
	if _cMIOSampleBufferSetSequenceNumberSymbol == 0 {
		return symbolCallError("CMIOSampleBufferSetSequenceNumber", "10.7", _cMIOSampleBufferSetSequenceNumberErr)
	}
	appleffi.Call3(_cMIOSampleBufferSetSequenceNumberSymbol, uintptr(allocator), sbuf, uintptr(sequenceNumber))
	return nil
}

// CMIOSampleBufferSetSequenceNumber.
//
// It panics if CMIOSampleBufferSetSequenceNumber is unavailable at run time;
// use [TryCMIOSampleBufferSetSequenceNumber] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOSampleBufferSetSequenceNumber
func CMIOSampleBufferSetSequenceNumber(allocator corefoundation.CFAllocatorRef, sbuf uintptr, sequenceNumber uint64) {
	if callErr := TryCMIOSampleBufferSetSequenceNumber(allocator, sbuf, sequenceNumber); callErr != nil {
		panic(callErr)
	}
}

var _cMIOStreamClockConvertHostTimeToDeviceTime func(hostTime uint64, clock corefoundation.CFTypeRef) coremedia.CMTime
var _cMIOStreamClockConvertHostTimeToDeviceTimeErr error

// TryCMIOStreamClockConvertHostTimeToDeviceTime is like [CMIOStreamClockConvertHostTimeToDeviceTime] but returns an error
// instead of panicking if CMIOStreamClockConvertHostTimeToDeviceTime is unavailable at run time.
func TryCMIOStreamClockConvertHostTimeToDeviceTime(hostTime uint64, clock corefoundation.CFTypeRef) (coremedia.CMTime, error) {
	if _cMIOStreamClockConvertHostTimeToDeviceTime == nil {
		return coremedia.CMTime{}, symbolCallError("CMIOStreamClockConvertHostTimeToDeviceTime", "10.7", _cMIOStreamClockConvertHostTimeToDeviceTimeErr)
	}
	return _cMIOStreamClockConvertHostTimeToDeviceTime(hostTime, clock), nil
}

// CMIOStreamClockConvertHostTimeToDeviceTime.
//
// It panics if CMIOStreamClockConvertHostTimeToDeviceTime is unavailable at run time;
// use [TryCMIOStreamClockConvertHostTimeToDeviceTime] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOStreamClockConvertHostTimeToDeviceTime(_:_:)
func CMIOStreamClockConvertHostTimeToDeviceTime(hostTime uint64, clock corefoundation.CFTypeRef) coremedia.CMTime {
	result, callErr := TryCMIOStreamClockConvertHostTimeToDeviceTime(hostTime, clock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOStreamClockCreate func(allocator corefoundation.CFAllocatorRef, clockName corefoundation.CFStringRef, sourceIdentifier unsafe.Pointer, getTimeCallMinimumInterval coremedia.CMTime, numberOfEventsForRateSmoothing uint32, numberOfAveragesForRateSmoothing uint32, clock *corefoundation.CFTypeRef) int32
var _cMIOStreamClockCreateErr error

// TryCMIOStreamClockCreate is like [CMIOStreamClockCreate] but returns an error
// instead of panicking if CMIOStreamClockCreate is unavailable at run time.
func TryCMIOStreamClockCreate(allocator corefoundation.CFAllocatorRef, clockName corefoundation.CFStringRef, sourceIdentifier unsafe.Pointer, getTimeCallMinimumInterval coremedia.CMTime, numberOfEventsForRateSmoothing uint32, numberOfAveragesForRateSmoothing uint32, clock *corefoundation.CFTypeRef) (int32, error) {
	if _cMIOStreamClockCreate == nil {
		return 0, symbolCallError("CMIOStreamClockCreate", "10.7", _cMIOStreamClockCreateErr)
	}
	return _cMIOStreamClockCreate(allocator, clockName, sourceIdentifier, getTimeCallMinimumInterval, numberOfEventsForRateSmoothing, numberOfAveragesForRateSmoothing, clock), nil
}

// CMIOStreamClockCreate.
//
// It panics if CMIOStreamClockCreate is unavailable at run time;
// use [TryCMIOStreamClockCreate] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOStreamClockCreate(_:_:_:_:_:_:_:)
func CMIOStreamClockCreate(allocator corefoundation.CFAllocatorRef, clockName corefoundation.CFStringRef, sourceIdentifier unsafe.Pointer, getTimeCallMinimumInterval coremedia.CMTime, numberOfEventsForRateSmoothing uint32, numberOfAveragesForRateSmoothing uint32, clock *corefoundation.CFTypeRef) int32 {
	result, callErr := TryCMIOStreamClockCreate(allocator, clockName, sourceIdentifier, getTimeCallMinimumInterval, numberOfEventsForRateSmoothing, numberOfAveragesForRateSmoothing, clock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOStreamClockInvalidate func(clock corefoundation.CFTypeRef) int32
var _cMIOStreamClockInvalidateErr error

// TryCMIOStreamClockInvalidate is like [CMIOStreamClockInvalidate] but returns an error
// instead of panicking if CMIOStreamClockInvalidate is unavailable at run time.
func TryCMIOStreamClockInvalidate(clock corefoundation.CFTypeRef) (int32, error) {
	if _cMIOStreamClockInvalidate == nil {
		return 0, symbolCallError("CMIOStreamClockInvalidate", "10.7", _cMIOStreamClockInvalidateErr)
	}
	return _cMIOStreamClockInvalidate(clock), nil
}

// CMIOStreamClockInvalidate.
//
// It panics if CMIOStreamClockInvalidate is unavailable at run time;
// use [TryCMIOStreamClockInvalidate] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOStreamClockInvalidate(_:)
func CMIOStreamClockInvalidate(clock corefoundation.CFTypeRef) int32 {
	result, callErr := TryCMIOStreamClockInvalidate(clock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOStreamClockPostTimingEvent func(eventTime coremedia.CMTime, hostTime uint64, resynchronize bool, clock corefoundation.CFTypeRef) int32
var _cMIOStreamClockPostTimingEventErr error

// TryCMIOStreamClockPostTimingEvent is like [CMIOStreamClockPostTimingEvent] but returns an error
// instead of panicking if CMIOStreamClockPostTimingEvent is unavailable at run time.
func TryCMIOStreamClockPostTimingEvent(eventTime coremedia.CMTime, hostTime uint64, resynchronize bool, clock corefoundation.CFTypeRef) (int32, error) {
	if _cMIOStreamClockPostTimingEvent == nil {
		return 0, symbolCallError("CMIOStreamClockPostTimingEvent", "10.7", _cMIOStreamClockPostTimingEventErr)
	}
	return _cMIOStreamClockPostTimingEvent(eventTime, hostTime, resynchronize, clock), nil
}

// CMIOStreamClockPostTimingEvent.
//
// It panics if CMIOStreamClockPostTimingEvent is unavailable at run time;
// use [TryCMIOStreamClockPostTimingEvent] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOStreamClockPostTimingEvent(_:_:_:_:)
func CMIOStreamClockPostTimingEvent(eventTime coremedia.CMTime, hostTime uint64, resynchronize bool, clock corefoundation.CFTypeRef) int32 {
	result, callErr := TryCMIOStreamClockPostTimingEvent(eventTime, hostTime, resynchronize, clock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOStreamCopyBufferQueue func(streamID CMIOStreamID, queueAlteredProc CMIODeviceStreamQueueAlteredProc, queueAlteredRefCon unsafe.Pointer, queue *coremedia.CMSimpleQueueRef) int32
var _cMIOStreamCopyBufferQueueErr error

// TryCMIOStreamCopyBufferQueue is like [CMIOStreamCopyBufferQueue] but returns an error
// instead of panicking if CMIOStreamCopyBufferQueue is unavailable at run time.
func TryCMIOStreamCopyBufferQueue(streamID CMIOStreamID, queueAlteredProc CMIODeviceStreamQueueAlteredProc, queueAlteredRefCon unsafe.Pointer, queue *coremedia.CMSimpleQueueRef) (int32, error) {
	if _cMIOStreamCopyBufferQueue == nil {
		return 0, symbolCallError("CMIOStreamCopyBufferQueue", "10.7", _cMIOStreamCopyBufferQueueErr)
	}
	return _cMIOStreamCopyBufferQueue(streamID, queueAlteredProc, queueAlteredRefCon, queue), nil
}

// CMIOStreamCopyBufferQueue.
//
// It panics if CMIOStreamCopyBufferQueue is unavailable at run time;
// use [TryCMIOStreamCopyBufferQueue] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOStreamCopyBufferQueue(_:_:_:_:)
func CMIOStreamCopyBufferQueue(streamID CMIOStreamID, queueAlteredProc CMIODeviceStreamQueueAlteredProc, queueAlteredRefCon unsafe.Pointer, queue *coremedia.CMSimpleQueueRef) int32 {
	result, callErr := TryCMIOStreamCopyBufferQueue(streamID, queueAlteredProc, queueAlteredRefCon, queue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOStreamDeckCueToSymbol uintptr
var _cMIOStreamDeckCueToErr error

// TryCMIOStreamDeckCueTo is like [CMIOStreamDeckCueTo] but returns an error
// instead of panicking if CMIOStreamDeckCueTo is unavailable at run time.
func TryCMIOStreamDeckCueTo(streamID CMIOStreamID, frameNumber uint64, playOnCue bool) (int32, error) {
	if _cMIOStreamDeckCueToSymbol == 0 {
		return 0, symbolCallError("CMIOStreamDeckCueTo", "10.7", _cMIOStreamDeckCueToErr)
	}
	_r1 := appleffi.Call3(_cMIOStreamDeckCueToSymbol, uintptr(streamID), uintptr(frameNumber), ffiBoolToUintptr(playOnCue))
	return int32(_r1), nil
}

// CMIOStreamDeckCueTo.
//
// It panics if CMIOStreamDeckCueTo is unavailable at run time;
// use [TryCMIOStreamDeckCueTo] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOStreamDeckCueTo(_:_:_:)
func CMIOStreamDeckCueTo(streamID CMIOStreamID, frameNumber uint64, playOnCue bool) int32 {
	result, callErr := TryCMIOStreamDeckCueTo(streamID, frameNumber, playOnCue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOStreamDeckJogSymbol uintptr
var _cMIOStreamDeckJogErr error

// TryCMIOStreamDeckJog is like [CMIOStreamDeckJog] but returns an error
// instead of panicking if CMIOStreamDeckJog is unavailable at run time.
func TryCMIOStreamDeckJog(streamID CMIOStreamID, speed int32) (int32, error) {
	if _cMIOStreamDeckJogSymbol == 0 {
		return 0, symbolCallError("CMIOStreamDeckJog", "10.7", _cMIOStreamDeckJogErr)
	}
	_r1 := appleffi.Call2(_cMIOStreamDeckJogSymbol, uintptr(streamID), uintptr(speed))
	return int32(_r1), nil
}

// CMIOStreamDeckJog.
//
// It panics if CMIOStreamDeckJog is unavailable at run time;
// use [TryCMIOStreamDeckJog] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOStreamDeckJog(_:_:)
func CMIOStreamDeckJog(streamID CMIOStreamID, speed int32) int32 {
	result, callErr := TryCMIOStreamDeckJog(streamID, speed)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOStreamDeckPlaySymbol uintptr
var _cMIOStreamDeckPlayErr error

// TryCMIOStreamDeckPlay is like [CMIOStreamDeckPlay] but returns an error
// instead of panicking if CMIOStreamDeckPlay is unavailable at run time.
func TryCMIOStreamDeckPlay(streamID CMIOStreamID) (int32, error) {
	if _cMIOStreamDeckPlaySymbol == 0 {
		return 0, symbolCallError("CMIOStreamDeckPlay", "10.7", _cMIOStreamDeckPlayErr)
	}
	_r1 := appleffi.Call1(_cMIOStreamDeckPlaySymbol, uintptr(streamID))
	return int32(_r1), nil
}

// CMIOStreamDeckPlay.
//
// It panics if CMIOStreamDeckPlay is unavailable at run time;
// use [TryCMIOStreamDeckPlay] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOStreamDeckPlay(_:)
func CMIOStreamDeckPlay(streamID CMIOStreamID) int32 {
	result, callErr := TryCMIOStreamDeckPlay(streamID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _cMIOStreamDeckStopSymbol uintptr
var _cMIOStreamDeckStopErr error

// TryCMIOStreamDeckStop is like [CMIOStreamDeckStop] but returns an error
// instead of panicking if CMIOStreamDeckStop is unavailable at run time.
func TryCMIOStreamDeckStop(streamID CMIOStreamID) (int32, error) {
	if _cMIOStreamDeckStopSymbol == 0 {
		return 0, symbolCallError("CMIOStreamDeckStop", "10.7", _cMIOStreamDeckStopErr)
	}
	_r1 := appleffi.Call1(_cMIOStreamDeckStopSymbol, uintptr(streamID))
	return int32(_r1), nil
}

// CMIOStreamDeckStop.
//
// It panics if CMIOStreamDeckStop is unavailable at run time;
// use [TryCMIOStreamDeckStop] to get an error instead.
//
// Introduced in macOS 10.7.
//
// See: https://developer.apple.com/documentation/CoreMediaIO/CMIOStreamDeckStop(_:)
func CMIOStreamDeckStop(streamID CMIOStreamID) int32 {
	result, callErr := TryCMIOStreamDeckStop(streamID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_cMIODeviceProcessAVCCommandSymbol, &_cMIODeviceProcessAVCCommandErr, frameworkHandle, "CMIODeviceProcessAVCCommand", "10.7")
	registerSymbol(&_cMIODeviceProcessRS422CommandSymbol, &_cMIODeviceProcessRS422CommandErr, frameworkHandle, "CMIODeviceProcessRS422Command", "10.7")
	registerSymbol(&_cMIODeviceStartStreamSymbol, &_cMIODeviceStartStreamErr, frameworkHandle, "CMIODeviceStartStream", "10.7")
	registerSymbol(&_cMIODeviceStopStreamSymbol, &_cMIODeviceStopStreamErr, frameworkHandle, "CMIODeviceStopStream", "10.7")
	registerFunc(&_cMIOObjectAddPropertyListener, &_cMIOObjectAddPropertyListenerErr, frameworkHandle, "CMIOObjectAddPropertyListener", "10.7")
	registerFunc(&_cMIOObjectAddPropertyListenerBlock, &_cMIOObjectAddPropertyListenerBlockErr, frameworkHandle, "CMIOObjectAddPropertyListenerBlock", "10.8")
	registerSymbol(&_cMIOObjectCreateSymbol, &_cMIOObjectCreateErr, frameworkHandle, "CMIOObjectCreate", "10.7")
	registerSymbol(&_cMIOObjectGetPropertyDataSymbol, &_cMIOObjectGetPropertyDataErr, frameworkHandle, "CMIOObjectGetPropertyData", "10.7")
	registerSymbol(&_cMIOObjectGetPropertyDataSizeSymbol, &_cMIOObjectGetPropertyDataSizeErr, frameworkHandle, "CMIOObjectGetPropertyDataSize", "10.7")
	registerSymbol(&_cMIOObjectHasPropertySymbol, &_cMIOObjectHasPropertyErr, frameworkHandle, "CMIOObjectHasProperty", "10.7")
	registerSymbol(&_cMIOObjectIsPropertySettableSymbol, &_cMIOObjectIsPropertySettableErr, frameworkHandle, "CMIOObjectIsPropertySettable", "10.7")
	registerSymbol(&_cMIOObjectPropertiesChangedSymbol, &_cMIOObjectPropertiesChangedErr, frameworkHandle, "CMIOObjectPropertiesChanged", "10.7")
	registerFunc(&_cMIOObjectRemovePropertyListener, &_cMIOObjectRemovePropertyListenerErr, frameworkHandle, "CMIOObjectRemovePropertyListener", "10.7")
	registerFunc(&_cMIOObjectRemovePropertyListenerBlock, &_cMIOObjectRemovePropertyListenerBlockErr, frameworkHandle, "CMIOObjectRemovePropertyListenerBlock", "10.8")
	registerSymbol(&_cMIOObjectSetPropertyDataSymbol, &_cMIOObjectSetPropertyDataErr, frameworkHandle, "CMIOObjectSetPropertyData", "10.7")
	registerSymbol(&_cMIOObjectShowSymbol, &_cMIOObjectShowErr, frameworkHandle, "CMIOObjectShow", "10.7")
	registerSymbol(&_cMIOObjectsPublishedAndDiedSymbol, &_cMIOObjectsPublishedAndDiedErr, frameworkHandle, "CMIOObjectsPublishedAndDied", "10.7")
	registerSymbol(&_cMIOSampleBufferCopyNonRequiredAttachmentsSymbol, &_cMIOSampleBufferCopyNonRequiredAttachmentsErr, frameworkHandle, "CMIOSampleBufferCopyNonRequiredAttachments", "10.7")
	registerSymbol(&_cMIOSampleBufferCopySampleAttachmentsSymbol, &_cMIOSampleBufferCopySampleAttachmentsErr, frameworkHandle, "CMIOSampleBufferCopySampleAttachments", "10.7")
	registerSymbol(&_cMIOSampleBufferCreateSymbol, &_cMIOSampleBufferCreateErr, frameworkHandle, "CMIOSampleBufferCreate", "10.7")
	registerFunc(&_cMIOSampleBufferCreateForImageBuffer, &_cMIOSampleBufferCreateForImageBufferErr, frameworkHandle, "CMIOSampleBufferCreateForImageBuffer", "10.7")
	registerSymbol(&_cMIOSampleBufferCreateNoDataMarkerSymbol, &_cMIOSampleBufferCreateNoDataMarkerErr, frameworkHandle, "CMIOSampleBufferCreateNoDataMarker", "10.7")
	registerSymbol(&_cMIOSampleBufferGetDiscontinuityFlagsSymbol, &_cMIOSampleBufferGetDiscontinuityFlagsErr, frameworkHandle, "CMIOSampleBufferGetDiscontinuityFlags", "10.7")
	registerSymbol(&_cMIOSampleBufferGetSequenceNumberSymbol, &_cMIOSampleBufferGetSequenceNumberErr, frameworkHandle, "CMIOSampleBufferGetSequenceNumber", "10.7")
	registerSymbol(&_cMIOSampleBufferSetDiscontinuityFlagsSymbol, &_cMIOSampleBufferSetDiscontinuityFlagsErr, frameworkHandle, "CMIOSampleBufferSetDiscontinuityFlags", "10.7")
	registerSymbol(&_cMIOSampleBufferSetSequenceNumberSymbol, &_cMIOSampleBufferSetSequenceNumberErr, frameworkHandle, "CMIOSampleBufferSetSequenceNumber", "10.7")
	registerFunc(&_cMIOStreamClockConvertHostTimeToDeviceTime, &_cMIOStreamClockConvertHostTimeToDeviceTimeErr, frameworkHandle, "CMIOStreamClockConvertHostTimeToDeviceTime", "10.7")
	registerFunc(&_cMIOStreamClockCreate, &_cMIOStreamClockCreateErr, frameworkHandle, "CMIOStreamClockCreate", "10.7")
	registerFunc(&_cMIOStreamClockInvalidate, &_cMIOStreamClockInvalidateErr, frameworkHandle, "CMIOStreamClockInvalidate", "10.7")
	registerFunc(&_cMIOStreamClockPostTimingEvent, &_cMIOStreamClockPostTimingEventErr, frameworkHandle, "CMIOStreamClockPostTimingEvent", "10.7")
	registerFunc(&_cMIOStreamCopyBufferQueue, &_cMIOStreamCopyBufferQueueErr, frameworkHandle, "CMIOStreamCopyBufferQueue", "10.7")
	registerSymbol(&_cMIOStreamDeckCueToSymbol, &_cMIOStreamDeckCueToErr, frameworkHandle, "CMIOStreamDeckCueTo", "10.7")
	registerSymbol(&_cMIOStreamDeckJogSymbol, &_cMIOStreamDeckJogErr, frameworkHandle, "CMIOStreamDeckJog", "10.7")
	registerSymbol(&_cMIOStreamDeckPlaySymbol, &_cMIOStreamDeckPlayErr, frameworkHandle, "CMIOStreamDeckPlay", "10.7")
	registerSymbol(&_cMIOStreamDeckStopSymbol, &_cMIOStreamDeckStopErr, frameworkHandle, "CMIOStreamDeckStop", "10.7")
}
