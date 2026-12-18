// Code generated from Apple documentation for CoreMIDI. DO NOT EDIT.

package coremidi

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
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
		return fmt.Sprintf("CoreMIDI: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("CoreMIDI: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("CoreMIDI: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("CoreMIDI: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in CoreMIDI, whether or not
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
		return 0, fmt.Errorf("CoreMIDI: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the CoreMIDI C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the CoreMIDI C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the CoreMIDI symbol name into fptr, which must be a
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
			err = fmt.Errorf("CoreMIDI: bind symbol %s: %v", name, r)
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

var _mIDIBluetoothDriverActivateAllConnectionsSymbol uintptr
var _mIDIBluetoothDriverActivateAllConnectionsErr error

// TryMIDIBluetoothDriverActivateAllConnections is like [MIDIBluetoothDriverActivateAllConnections] but returns an error
// instead of panicking if MIDIBluetoothDriverActivateAllConnections is unavailable at run time.
func TryMIDIBluetoothDriverActivateAllConnections() (int32, error) {
	if _mIDIBluetoothDriverActivateAllConnectionsSymbol == 0 {
		return 0, symbolCallError("MIDIBluetoothDriverActivateAllConnections", "13.0", _mIDIBluetoothDriverActivateAllConnectionsErr)
	}
	_r1 := appleffi.Call0(_mIDIBluetoothDriverActivateAllConnectionsSymbol)
	return int32(_r1), nil
}

// MIDIBluetoothDriverActivateAllConnections promote all active Bluetooth connections into an online MIDI device capable of input and output.
//
// It panics if MIDIBluetoothDriverActivateAllConnections is unavailable at run time;
// use [TryMIDIBluetoothDriverActivateAllConnections] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIBluetoothDriverActivateAllConnections()
func MIDIBluetoothDriverActivateAllConnections() int32 {
	result, callErr := TryMIDIBluetoothDriverActivateAllConnections()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIBluetoothDriverDisconnectSymbol uintptr
var _mIDIBluetoothDriverDisconnectErr error

// TryMIDIBluetoothDriverDisconnect is like [MIDIBluetoothDriverDisconnect] but returns an error
// instead of panicking if MIDIBluetoothDriverDisconnect is unavailable at run time.
func TryMIDIBluetoothDriverDisconnect(uuid corefoundation.CFStringRef) (int32, error) {
	if _mIDIBluetoothDriverDisconnectSymbol == 0 {
		return 0, symbolCallError("MIDIBluetoothDriverDisconnect", "13.0", _mIDIBluetoothDriverDisconnectErr)
	}
	_r1 := appleffi.Call1(_mIDIBluetoothDriverDisconnectSymbol, uintptr(uuid))
	return int32(_r1), nil
}

// MIDIBluetoothDriverDisconnect disconnect the Bluetooth MIDI driver from a Bluetooth Low Energy MIDI peripheral.
//
// It panics if MIDIBluetoothDriverDisconnect is unavailable at run time;
// use [TryMIDIBluetoothDriverDisconnect] to get an error instead.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIBluetoothDriverDisconnect(_:)
func MIDIBluetoothDriverDisconnect(uuid corefoundation.CFStringRef) int32 {
	result, callErr := TryMIDIBluetoothDriverDisconnect(uuid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIClientCreate func(name corefoundation.CFStringRef, notifyProc MIDINotifyProc, notifyRefCon unsafe.Pointer, outClient *MIDIClientRef) int32
var _mIDIClientCreateErr error

// TryMIDIClientCreate is like [MIDIClientCreate] but returns an error
// instead of panicking if MIDIClientCreate is unavailable at run time.
func TryMIDIClientCreate(name corefoundation.CFStringRef, notifyProc MIDINotifyProc, notifyRefCon unsafe.Pointer, outClient *MIDIClientRef) (int32, error) {
	if _mIDIClientCreate == nil {
		return 0, symbolCallError("MIDIClientCreate", "10.0", _mIDIClientCreateErr)
	}
	return _mIDIClientCreate(name, notifyProc, notifyRefCon, outClient), nil
}

// MIDIClientCreate creates a MIDI client.
//
// It panics if MIDIClientCreate is unavailable at run time;
// use [TryMIDIClientCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIClientCreate(_:_:_:_:)
func MIDIClientCreate(name corefoundation.CFStringRef, notifyProc MIDINotifyProc, notifyRefCon unsafe.Pointer, outClient *MIDIClientRef) int32 {
	result, callErr := TryMIDIClientCreate(name, notifyProc, notifyRefCon, outClient)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIClientCreateWithBlock func(name corefoundation.CFStringRef, outClient *MIDIClientRef, notifyBlock unsafe.Pointer) int32
var _mIDIClientCreateWithBlockErr error

// TryMIDIClientCreateWithBlock is like [MIDIClientCreateWithBlock] but returns an error
// instead of panicking if MIDIClientCreateWithBlock is unavailable at run time.
func TryMIDIClientCreateWithBlock(name corefoundation.CFStringRef, outClient *MIDIClientRef, notifyBlock MIDINotifyBlock) (int32, error) {
	if _mIDIClientCreateWithBlock == nil {
		return 0, symbolCallError("MIDIClientCreateWithBlock", "10.11", _mIDIClientCreateWithBlockErr)
	}
	var _block0 unsafe.Pointer
	if notifyBlock != nil {
		_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *MIDINotification) { notifyBlock(blockArg0) })
		defer _block0Value.Release()
		_block0 = *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	}
	return _mIDIClientCreateWithBlock(name, outClient, _block0), nil
}

// MIDIClientCreateWithBlock creates a MIDI client with a callback block.
//
// It panics if MIDIClientCreateWithBlock is unavailable at run time;
// use [TryMIDIClientCreateWithBlock] to get an error instead.
//
// Introduced in macOS 10.11.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIClientCreateWithBlock(_:_:_:)
func MIDIClientCreateWithBlock(name corefoundation.CFStringRef, outClient *MIDIClientRef, notifyBlock MIDINotifyBlock) int32 {
	result, callErr := TryMIDIClientCreateWithBlock(name, outClient, notifyBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIClientDisposeSymbol uintptr
var _mIDIClientDisposeErr error

// TryMIDIClientDispose is like [MIDIClientDispose] but returns an error
// instead of panicking if MIDIClientDispose is unavailable at run time.
func TryMIDIClientDispose(client MIDIClientRef) (int32, error) {
	if _mIDIClientDisposeSymbol == 0 {
		return 0, symbolCallError("MIDIClientDispose", "10.0", _mIDIClientDisposeErr)
	}
	_r1 := appleffi.Call1(_mIDIClientDisposeSymbol, uintptr(client))
	return int32(_r1), nil
}

// MIDIClientDispose disposes of a MIDI client.
//
// It panics if MIDIClientDispose is unavailable at run time;
// use [TryMIDIClientDispose] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIClientDispose(_:)
func MIDIClientDispose(client MIDIClientRef) int32 {
	result, callErr := TryMIDIClientDispose(client)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDestinationCreate func(client MIDIClientRef, name corefoundation.CFStringRef, readProc MIDIReadProc, refCon uintptr, outDest *MIDIEndpointRef) int32
var _mIDIDestinationCreateErr error

// TryMIDIDestinationCreate is like [MIDIDestinationCreate] but returns an error
// instead of panicking if MIDIDestinationCreate is unavailable at run time.
func TryMIDIDestinationCreate(client MIDIClientRef, name corefoundation.CFStringRef, readProc MIDIReadProc, refCon uintptr, outDest *MIDIEndpointRef) (int32, error) {
	if _mIDIDestinationCreate == nil {
		return 0, symbolCallError("MIDIDestinationCreate", "10.0", _mIDIDestinationCreateErr)
	}
	return _mIDIDestinationCreate(client, name, readProc, refCon, outDest), nil
}

// MIDIDestinationCreate creates a virtual destination in a client.
//
// It panics if MIDIDestinationCreate is unavailable at run time;
// use [TryMIDIDestinationCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0. Use [MIDIDestinationCreateWithProtocol(_:_:_:_:_:)](<https://developer.apple.com/documentation/CoreMIDI/MIDIDestinationCreateWithProtocol(_:_:_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDestinationCreate(_:_:_:_:_:)
func MIDIDestinationCreate(client MIDIClientRef, name corefoundation.CFStringRef, readProc MIDIReadProc, refCon uintptr, outDest *MIDIEndpointRef) int32 {
	result, callErr := TryMIDIDestinationCreate(client, name, readProc, refCon, outDest)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDestinationCreateWithBlock func(client MIDIClientRef, name corefoundation.CFStringRef, outDest *MIDIEndpointRef, readBlock unsafe.Pointer) int32
var _mIDIDestinationCreateWithBlockErr error

// TryMIDIDestinationCreateWithBlock is like [MIDIDestinationCreateWithBlock] but returns an error
// instead of panicking if MIDIDestinationCreateWithBlock is unavailable at run time.
func TryMIDIDestinationCreateWithBlock(client MIDIClientRef, name corefoundation.CFStringRef, outDest *MIDIEndpointRef, readBlock MIDIReadBlock) (int32, error) {
	if _mIDIDestinationCreateWithBlock == nil {
		return 0, symbolCallError("MIDIDestinationCreateWithBlock", "10.11", _mIDIDestinationCreateWithBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *MIDIPacketList, blockArg1 unsafe.Pointer) {
		readBlock(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _mIDIDestinationCreateWithBlock(client, name, outDest, _block0), nil
}

// MIDIDestinationCreateWithBlock creates a virtual destination in a client.
//
// It panics if MIDIDestinationCreateWithBlock is unavailable at run time;
// use [TryMIDIDestinationCreateWithBlock] to get an error instead.
//
// Introduced in macOS 10.11.
//
// Deprecated: Deprecated since macOS 11.0. Use [MIDIDestinationCreateWithProtocol(_:_:_:_:_:)](<https://developer.apple.com/documentation/CoreMIDI/MIDIDestinationCreateWithProtocol(_:_:_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDestinationCreateWithBlock(_:_:_:_:)
func MIDIDestinationCreateWithBlock(client MIDIClientRef, name corefoundation.CFStringRef, outDest *MIDIEndpointRef, readBlock MIDIReadBlock) int32 {
	result, callErr := TryMIDIDestinationCreateWithBlock(client, name, outDest, readBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDestinationCreateWithProtocol func(client MIDIClientRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, outDest *MIDIEndpointRef, readBlock unsafe.Pointer) int32
var _mIDIDestinationCreateWithProtocolErr error

// TryMIDIDestinationCreateWithProtocol is like [MIDIDestinationCreateWithProtocol] but returns an error
// instead of panicking if MIDIDestinationCreateWithProtocol is unavailable at run time.
func TryMIDIDestinationCreateWithProtocol(client MIDIClientRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, outDest *MIDIEndpointRef, readBlock MIDIReceiveBlock) (int32, error) {
	if _mIDIDestinationCreateWithProtocol == nil {
		return 0, symbolCallError("MIDIDestinationCreateWithProtocol", "11.0", _mIDIDestinationCreateWithProtocolErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *MIDIEventList, blockArg1 unsafe.Pointer) {
		readBlock(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _mIDIDestinationCreateWithProtocol(client, name, protocol_, outDest, _block0), nil
}

// MIDIDestinationCreateWithProtocol creates a virtual destination in a client.
//
// It panics if MIDIDestinationCreateWithProtocol is unavailable at run time;
// use [TryMIDIDestinationCreateWithProtocol] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDestinationCreateWithProtocol(_:_:_:_:_:)
func MIDIDestinationCreateWithProtocol(client MIDIClientRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, outDest *MIDIEndpointRef, readBlock MIDIReceiveBlock) int32 {
	result, callErr := TryMIDIDestinationCreateWithProtocol(client, name, protocol_, outDest, readBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceAddEntitySymbol uintptr
var _mIDIDeviceAddEntityErr error

// TryMIDIDeviceAddEntity is like [MIDIDeviceAddEntity] but returns an error
// instead of panicking if MIDIDeviceAddEntity is unavailable at run time.
func TryMIDIDeviceAddEntity(device MIDIDeviceRef, name corefoundation.CFStringRef, embedded bool, numSourceEndpoints uint, numDestinationEndpoints uint, newEntity *MIDIEntityRef) (int32, error) {
	if _mIDIDeviceAddEntitySymbol == 0 {
		return 0, symbolCallError("MIDIDeviceAddEntity", "10.0", _mIDIDeviceAddEntityErr)
	}
	_r1 := appleffi.Call6(_mIDIDeviceAddEntitySymbol, uintptr(device), uintptr(name), ffiBoolToUintptr(embedded), uintptr(numSourceEndpoints), uintptr(numDestinationEndpoints), uintptr(unsafe.Pointer(newEntity)))
	return int32(_r1), nil
}

// MIDIDeviceAddEntity specifies one of the entities that make up a device.
//
// It panics if MIDIDeviceAddEntity is unavailable at run time;
// use [TryMIDIDeviceAddEntity] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceAddEntity(_:_:_:_:_:_:)
func MIDIDeviceAddEntity(device MIDIDeviceRef, name corefoundation.CFStringRef, embedded bool, numSourceEndpoints uint, numDestinationEndpoints uint, newEntity *MIDIEntityRef) int32 {
	result, callErr := TryMIDIDeviceAddEntity(device, name, embedded, numSourceEndpoints, numDestinationEndpoints, newEntity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceCreateSymbol uintptr
var _mIDIDeviceCreateErr error

// TryMIDIDeviceCreate is like [MIDIDeviceCreate] but returns an error
// instead of panicking if MIDIDeviceCreate is unavailable at run time.
func TryMIDIDeviceCreate(owner MIDIDriverRef, name corefoundation.CFStringRef, manufacturer corefoundation.CFStringRef, model corefoundation.CFStringRef, outDevice *MIDIDeviceRef) (int32, error) {
	if _mIDIDeviceCreateSymbol == 0 {
		return 0, symbolCallError("MIDIDeviceCreate", "10.0", _mIDIDeviceCreateErr)
	}
	_r1 := appleffi.Call5(_mIDIDeviceCreateSymbol, uintptr(unsafe.Pointer(owner)), uintptr(name), uintptr(manufacturer), uintptr(model), uintptr(unsafe.Pointer(outDevice)))
	return int32(_r1), nil
}

// MIDIDeviceCreate creates a new device object that corresponds to the available hardware.
//
// It panics if MIDIDeviceCreate is unavailable at run time;
// use [TryMIDIDeviceCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceCreate(_:_:_:_:_:)
func MIDIDeviceCreate(owner MIDIDriverRef, name corefoundation.CFStringRef, manufacturer corefoundation.CFStringRef, model corefoundation.CFStringRef, outDevice *MIDIDeviceRef) int32 {
	result, callErr := TryMIDIDeviceCreate(owner, name, manufacturer, model, outDevice)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceDisposeSymbol uintptr
var _mIDIDeviceDisposeErr error

// TryMIDIDeviceDispose is like [MIDIDeviceDispose] but returns an error
// instead of panicking if MIDIDeviceDispose is unavailable at run time.
func TryMIDIDeviceDispose(device MIDIDeviceRef) (int32, error) {
	if _mIDIDeviceDisposeSymbol == 0 {
		return 0, symbolCallError("MIDIDeviceDispose", "10.3", _mIDIDeviceDisposeErr)
	}
	_r1 := appleffi.Call1(_mIDIDeviceDisposeSymbol, uintptr(device))
	return int32(_r1), nil
}

// MIDIDeviceDispose disposes of a MIDI device.
//
// It panics if MIDIDeviceDispose is unavailable at run time;
// use [TryMIDIDeviceDispose] to get an error instead.
//
// Introduced in macOS 10.3.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceDispose(_:)
func MIDIDeviceDispose(device MIDIDeviceRef) int32 {
	result, callErr := TryMIDIDeviceDispose(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceGetEntitySymbol uintptr
var _mIDIDeviceGetEntityErr error

// TryMIDIDeviceGetEntity is like [MIDIDeviceGetEntity] but returns an error
// instead of panicking if MIDIDeviceGetEntity is unavailable at run time.
func TryMIDIDeviceGetEntity(device MIDIDeviceRef, entityIndex0 uint) (MIDIEntityRef, error) {
	if _mIDIDeviceGetEntitySymbol == 0 {
		return *new(MIDIEntityRef), symbolCallError("MIDIDeviceGetEntity", "10.0", _mIDIDeviceGetEntityErr)
	}
	_r1 := appleffi.Call2(_mIDIDeviceGetEntitySymbol, uintptr(device), uintptr(entityIndex0))
	return MIDIEntityRef(_r1), nil
}

// MIDIDeviceGetEntity returns the device’s entity at a specific index.
//
// It panics if MIDIDeviceGetEntity is unavailable at run time;
// use [TryMIDIDeviceGetEntity] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceGetEntity(_:_:)
func MIDIDeviceGetEntity(device MIDIDeviceRef, entityIndex0 uint) MIDIEntityRef {
	result, callErr := TryMIDIDeviceGetEntity(device, entityIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceGetNumberOfEntitiesSymbol uintptr
var _mIDIDeviceGetNumberOfEntitiesErr error

// TryMIDIDeviceGetNumberOfEntities is like [MIDIDeviceGetNumberOfEntities] but returns an error
// instead of panicking if MIDIDeviceGetNumberOfEntities is unavailable at run time.
func TryMIDIDeviceGetNumberOfEntities(device MIDIDeviceRef) (uint, error) {
	if _mIDIDeviceGetNumberOfEntitiesSymbol == 0 {
		return 0, symbolCallError("MIDIDeviceGetNumberOfEntities", "10.0", _mIDIDeviceGetNumberOfEntitiesErr)
	}
	_r1 := appleffi.Call1(_mIDIDeviceGetNumberOfEntitiesSymbol, uintptr(device))
	return uint(_r1), nil
}

// MIDIDeviceGetNumberOfEntities returns the number of entities in a device.
//
// It panics if MIDIDeviceGetNumberOfEntities is unavailable at run time;
// use [TryMIDIDeviceGetNumberOfEntities] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceGetNumberOfEntities(_:)
func MIDIDeviceGetNumberOfEntities(device MIDIDeviceRef) uint {
	result, callErr := TryMIDIDeviceGetNumberOfEntities(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceListAddDeviceSymbol uintptr
var _mIDIDeviceListAddDeviceErr error

// TryMIDIDeviceListAddDevice is like [MIDIDeviceListAddDevice] but returns an error
// instead of panicking if MIDIDeviceListAddDevice is unavailable at run time.
func TryMIDIDeviceListAddDevice(devList MIDIDeviceListRef, dev MIDIDeviceRef) (int32, error) {
	if _mIDIDeviceListAddDeviceSymbol == 0 {
		return 0, symbolCallError("MIDIDeviceListAddDevice", "10.0", _mIDIDeviceListAddDeviceErr)
	}
	_r1 := appleffi.Call2(_mIDIDeviceListAddDeviceSymbol, uintptr(devList), uintptr(dev))
	return int32(_r1), nil
}

// MIDIDeviceListAddDevice adds the specified device to the device list.
//
// It panics if MIDIDeviceListAddDevice is unavailable at run time;
// use [TryMIDIDeviceListAddDevice] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceListAddDevice(_:_:)
func MIDIDeviceListAddDevice(devList MIDIDeviceListRef, dev MIDIDeviceRef) int32 {
	result, callErr := TryMIDIDeviceListAddDevice(devList, dev)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceListDisposeSymbol uintptr
var _mIDIDeviceListDisposeErr error

// TryMIDIDeviceListDispose is like [MIDIDeviceListDispose] but returns an error
// instead of panicking if MIDIDeviceListDispose is unavailable at run time.
func TryMIDIDeviceListDispose(devList MIDIDeviceListRef) (int32, error) {
	if _mIDIDeviceListDisposeSymbol == 0 {
		return 0, symbolCallError("MIDIDeviceListDispose", "10.1", _mIDIDeviceListDisposeErr)
	}
	_r1 := appleffi.Call1(_mIDIDeviceListDisposeSymbol, uintptr(devList))
	return int32(_r1), nil
}

// MIDIDeviceListDispose disposes of a device list, but not its devices.
//
// It panics if MIDIDeviceListDispose is unavailable at run time;
// use [TryMIDIDeviceListDispose] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceListDispose(_:)
func MIDIDeviceListDispose(devList MIDIDeviceListRef) int32 {
	result, callErr := TryMIDIDeviceListDispose(devList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceListGetDeviceSymbol uintptr
var _mIDIDeviceListGetDeviceErr error

// TryMIDIDeviceListGetDevice is like [MIDIDeviceListGetDevice] but returns an error
// instead of panicking if MIDIDeviceListGetDevice is unavailable at run time.
func TryMIDIDeviceListGetDevice(devList MIDIDeviceListRef, index0 uint) (MIDIDeviceRef, error) {
	if _mIDIDeviceListGetDeviceSymbol == 0 {
		return *new(MIDIDeviceRef), symbolCallError("MIDIDeviceListGetDevice", "10.0", _mIDIDeviceListGetDeviceErr)
	}
	_r1 := appleffi.Call2(_mIDIDeviceListGetDeviceSymbol, uintptr(devList), uintptr(index0))
	return MIDIDeviceRef(_r1), nil
}

// MIDIDeviceListGetDevice retrieves a MIDI device from a device list.
//
// It panics if MIDIDeviceListGetDevice is unavailable at run time;
// use [TryMIDIDeviceListGetDevice] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceListGetDevice(_:_:)
func MIDIDeviceListGetDevice(devList MIDIDeviceListRef, index0 uint) MIDIDeviceRef {
	result, callErr := TryMIDIDeviceListGetDevice(devList, index0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceListGetNumberOfDevicesSymbol uintptr
var _mIDIDeviceListGetNumberOfDevicesErr error

// TryMIDIDeviceListGetNumberOfDevices is like [MIDIDeviceListGetNumberOfDevices] but returns an error
// instead of panicking if MIDIDeviceListGetNumberOfDevices is unavailable at run time.
func TryMIDIDeviceListGetNumberOfDevices(devList MIDIDeviceListRef) (uint, error) {
	if _mIDIDeviceListGetNumberOfDevicesSymbol == 0 {
		return 0, symbolCallError("MIDIDeviceListGetNumberOfDevices", "10.0", _mIDIDeviceListGetNumberOfDevicesErr)
	}
	_r1 := appleffi.Call1(_mIDIDeviceListGetNumberOfDevicesSymbol, uintptr(devList))
	return uint(_r1), nil
}

// MIDIDeviceListGetNumberOfDevices retrieves the number of devices in a device list.
//
// It panics if MIDIDeviceListGetNumberOfDevices is unavailable at run time;
// use [TryMIDIDeviceListGetNumberOfDevices] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceListGetNumberOfDevices(_:)
func MIDIDeviceListGetNumberOfDevices(devList MIDIDeviceListRef) uint {
	result, callErr := TryMIDIDeviceListGetNumberOfDevices(devList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceNewEntitySymbol uintptr
var _mIDIDeviceNewEntityErr error

// TryMIDIDeviceNewEntity is like [MIDIDeviceNewEntity] but returns an error
// instead of panicking if MIDIDeviceNewEntity is unavailable at run time.
func TryMIDIDeviceNewEntity(device MIDIDeviceRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, embedded bool, numSourceEndpoints uint, numDestinationEndpoints uint, newEntity *MIDIEntityRef) (int32, error) {
	if _mIDIDeviceNewEntitySymbol == 0 {
		return 0, symbolCallError("MIDIDeviceNewEntity", "11.0", _mIDIDeviceNewEntityErr)
	}
	_r1 := appleffi.Call7(_mIDIDeviceNewEntitySymbol, uintptr(device), uintptr(name), uintptr(protocol_), ffiBoolToUintptr(embedded), uintptr(numSourceEndpoints), uintptr(numDestinationEndpoints), uintptr(unsafe.Pointer(newEntity)))
	return int32(_r1), nil
}

// MIDIDeviceNewEntity adds a new entity to a device.
//
// It panics if MIDIDeviceNewEntity is unavailable at run time;
// use [TryMIDIDeviceNewEntity] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceNewEntity(_:_:_:_:_:_:_:)
func MIDIDeviceNewEntity(device MIDIDeviceRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, embedded bool, numSourceEndpoints uint, numDestinationEndpoints uint, newEntity *MIDIEntityRef) int32 {
	result, callErr := TryMIDIDeviceNewEntity(device, name, protocol_, embedded, numSourceEndpoints, numDestinationEndpoints, newEntity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceRemoveEntitySymbol uintptr
var _mIDIDeviceRemoveEntityErr error

// TryMIDIDeviceRemoveEntity is like [MIDIDeviceRemoveEntity] but returns an error
// instead of panicking if MIDIDeviceRemoveEntity is unavailable at run time.
func TryMIDIDeviceRemoveEntity(device MIDIDeviceRef, entity MIDIEntityRef) (int32, error) {
	if _mIDIDeviceRemoveEntitySymbol == 0 {
		return 0, symbolCallError("MIDIDeviceRemoveEntity", "10.1", _mIDIDeviceRemoveEntityErr)
	}
	_r1 := appleffi.Call2(_mIDIDeviceRemoveEntitySymbol, uintptr(device), uintptr(entity))
	return int32(_r1), nil
}

// MIDIDeviceRemoveEntity removes an entity from a device.
//
// It panics if MIDIDeviceRemoveEntity is unavailable at run time;
// use [TryMIDIDeviceRemoveEntity] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceRemoveEntity(_:_:)
func MIDIDeviceRemoveEntity(device MIDIDeviceRef, entity MIDIEntityRef) int32 {
	result, callErr := TryMIDIDeviceRemoveEntity(device, entity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDriverEnableMonitoringSymbol uintptr
var _mIDIDriverEnableMonitoringErr error

// TryMIDIDriverEnableMonitoring is like [MIDIDriverEnableMonitoring] but returns an error
// instead of panicking if MIDIDriverEnableMonitoring is unavailable at run time.
func TryMIDIDriverEnableMonitoring(driver MIDIDriverRef, enabled bool) (int32, error) {
	if _mIDIDriverEnableMonitoringSymbol == 0 {
		return 0, symbolCallError("MIDIDriverEnableMonitoring", "10.1", _mIDIDriverEnableMonitoringErr)
	}
	_r1 := appleffi.Call2(_mIDIDriverEnableMonitoringSymbol, uintptr(unsafe.Pointer(driver)), ffiBoolToUintptr(enabled))
	return int32(_r1), nil
}

// MIDIDriverEnableMonitoring enables monitoring of all outgoing MIDI packets.
//
// It panics if MIDIDriverEnableMonitoring is unavailable at run time;
// use [TryMIDIDriverEnableMonitoring] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDriverEnableMonitoring(_:_:)
func MIDIDriverEnableMonitoring(driver MIDIDriverRef, enabled bool) int32 {
	result, callErr := TryMIDIDriverEnableMonitoring(driver, enabled)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEndpointDisposeSymbol uintptr
var _mIDIEndpointDisposeErr error

// TryMIDIEndpointDispose is like [MIDIEndpointDispose] but returns an error
// instead of panicking if MIDIEndpointDispose is unavailable at run time.
func TryMIDIEndpointDispose(endpt MIDIEndpointRef) (int32, error) {
	if _mIDIEndpointDisposeSymbol == 0 {
		return 0, symbolCallError("MIDIEndpointDispose", "10.0", _mIDIEndpointDisposeErr)
	}
	_r1 := appleffi.Call1(_mIDIEndpointDisposeSymbol, uintptr(endpt))
	return int32(_r1), nil
}

// MIDIEndpointDispose disposes of a virtual source or destination.
//
// It panics if MIDIEndpointDispose is unavailable at run time;
// use [TryMIDIEndpointDispose] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEndpointDispose(_:)
func MIDIEndpointDispose(endpt MIDIEndpointRef) int32 {
	result, callErr := TryMIDIEndpointDispose(endpt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEndpointGetEntitySymbol uintptr
var _mIDIEndpointGetEntityErr error

// TryMIDIEndpointGetEntity is like [MIDIEndpointGetEntity] but returns an error
// instead of panicking if MIDIEndpointGetEntity is unavailable at run time.
func TryMIDIEndpointGetEntity(inEndpoint MIDIEndpointRef, outEntity *MIDIEntityRef) (int32, error) {
	if _mIDIEndpointGetEntitySymbol == 0 {
		return 0, symbolCallError("MIDIEndpointGetEntity", "10.2", _mIDIEndpointGetEntityErr)
	}
	_r1 := appleffi.Call2(_mIDIEndpointGetEntitySymbol, uintptr(inEndpoint), uintptr(unsafe.Pointer(outEntity)))
	return int32(_r1), nil
}

// MIDIEndpointGetEntity returns an endpoint’s entity.
//
// It panics if MIDIEndpointGetEntity is unavailable at run time;
// use [TryMIDIEndpointGetEntity] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEndpointGetEntity(_:_:)
func MIDIEndpointGetEntity(inEndpoint MIDIEndpointRef, outEntity *MIDIEntityRef) int32 {
	result, callErr := TryMIDIEndpointGetEntity(inEndpoint, outEntity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEndpointGetRefConsSymbol uintptr
var _mIDIEndpointGetRefConsErr error

// TryMIDIEndpointGetRefCons is like [MIDIEndpointGetRefCons] but returns an error
// instead of panicking if MIDIEndpointGetRefCons is unavailable at run time.
func TryMIDIEndpointGetRefCons(endpt MIDIEndpointRef, ref1 unsafe.Pointer, ref2 unsafe.Pointer) (int32, error) {
	if _mIDIEndpointGetRefConsSymbol == 0 {
		return 0, symbolCallError("MIDIEndpointGetRefCons", "10.0", _mIDIEndpointGetRefConsErr)
	}
	_r1 := appleffi.Call3(_mIDIEndpointGetRefConsSymbol, uintptr(endpt), uintptr(ref1), uintptr(ref2))
	return int32(_r1), nil
}

// MIDIEndpointGetRefCons returns contextual data assigned to an endpoint.
//
// It panics if MIDIEndpointGetRefCons is unavailable at run time;
// use [TryMIDIEndpointGetRefCons] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEndpointGetRefCons(_:_:_:)
func MIDIEndpointGetRefCons(endpt MIDIEndpointRef, ref1 unsafe.Pointer, ref2 unsafe.Pointer) int32 {
	result, callErr := TryMIDIEndpointGetRefCons(endpt, ref1, ref2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEndpointSetRefConsSymbol uintptr
var _mIDIEndpointSetRefConsErr error

// TryMIDIEndpointSetRefCons is like [MIDIEndpointSetRefCons] but returns an error
// instead of panicking if MIDIEndpointSetRefCons is unavailable at run time.
func TryMIDIEndpointSetRefCons(endpt MIDIEndpointRef, ref1 unsafe.Pointer, ref2 unsafe.Pointer) (int32, error) {
	if _mIDIEndpointSetRefConsSymbol == 0 {
		return 0, symbolCallError("MIDIEndpointSetRefCons", "10.0", _mIDIEndpointSetRefConsErr)
	}
	_r1 := appleffi.Call3(_mIDIEndpointSetRefConsSymbol, uintptr(endpt), uintptr(ref1), uintptr(ref2))
	return int32(_r1), nil
}

// MIDIEndpointSetRefCons sets contextual data on an endpoint.
//
// It panics if MIDIEndpointSetRefCons is unavailable at run time;
// use [TryMIDIEndpointSetRefCons] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEndpointSetRefCons(_:_:_:)
func MIDIEndpointSetRefCons(endpt MIDIEndpointRef, ref1 unsafe.Pointer, ref2 unsafe.Pointer) int32 {
	result, callErr := TryMIDIEndpointSetRefCons(endpt, ref1, ref2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEntityAddOrRemoveEndpointsSymbol uintptr
var _mIDIEntityAddOrRemoveEndpointsErr error

// TryMIDIEntityAddOrRemoveEndpoints is like [MIDIEntityAddOrRemoveEndpoints] but returns an error
// instead of panicking if MIDIEntityAddOrRemoveEndpoints is unavailable at run time.
func TryMIDIEntityAddOrRemoveEndpoints(entity MIDIEntityRef, numSourceEndpoints uint, numDestinationEndpoints uint) (int32, error) {
	if _mIDIEntityAddOrRemoveEndpointsSymbol == 0 {
		return 0, symbolCallError("MIDIEntityAddOrRemoveEndpoints", "10.2", _mIDIEntityAddOrRemoveEndpointsErr)
	}
	_r1 := appleffi.Call3(_mIDIEntityAddOrRemoveEndpointsSymbol, uintptr(entity), uintptr(numSourceEndpoints), uintptr(numDestinationEndpoints))
	return int32(_r1), nil
}

// MIDIEntityAddOrRemoveEndpoints adds or removes an entity’s endpoints.
//
// It panics if MIDIEntityAddOrRemoveEndpoints is unavailable at run time;
// use [TryMIDIEntityAddOrRemoveEndpoints] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEntityAddOrRemoveEndpoints(_:_:_:)
func MIDIEntityAddOrRemoveEndpoints(entity MIDIEntityRef, numSourceEndpoints uint, numDestinationEndpoints uint) int32 {
	result, callErr := TryMIDIEntityAddOrRemoveEndpoints(entity, numSourceEndpoints, numDestinationEndpoints)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEntityGetDestinationSymbol uintptr
var _mIDIEntityGetDestinationErr error

// TryMIDIEntityGetDestination is like [MIDIEntityGetDestination] but returns an error
// instead of panicking if MIDIEntityGetDestination is unavailable at run time.
func TryMIDIEntityGetDestination(entity MIDIEntityRef, destIndex0 uint) (MIDIEndpointRef, error) {
	if _mIDIEntityGetDestinationSymbol == 0 {
		return *new(MIDIEndpointRef), symbolCallError("MIDIEntityGetDestination", "10.0", _mIDIEntityGetDestinationErr)
	}
	_r1 := appleffi.Call2(_mIDIEntityGetDestinationSymbol, uintptr(entity), uintptr(destIndex0))
	return MIDIEndpointRef(_r1), nil
}

// MIDIEntityGetDestination returns one of an entity’s destinations.
//
// It panics if MIDIEntityGetDestination is unavailable at run time;
// use [TryMIDIEntityGetDestination] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEntityGetDestination(_:_:)
func MIDIEntityGetDestination(entity MIDIEntityRef, destIndex0 uint) MIDIEndpointRef {
	result, callErr := TryMIDIEntityGetDestination(entity, destIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEntityGetDeviceSymbol uintptr
var _mIDIEntityGetDeviceErr error

// TryMIDIEntityGetDevice is like [MIDIEntityGetDevice] but returns an error
// instead of panicking if MIDIEntityGetDevice is unavailable at run time.
func TryMIDIEntityGetDevice(inEntity MIDIEntityRef, outDevice *MIDIDeviceRef) (int32, error) {
	if _mIDIEntityGetDeviceSymbol == 0 {
		return 0, symbolCallError("MIDIEntityGetDevice", "10.2", _mIDIEntityGetDeviceErr)
	}
	_r1 := appleffi.Call2(_mIDIEntityGetDeviceSymbol, uintptr(inEntity), uintptr(unsafe.Pointer(outDevice)))
	return int32(_r1), nil
}

// MIDIEntityGetDevice returns an entity’s device.
//
// It panics if MIDIEntityGetDevice is unavailable at run time;
// use [TryMIDIEntityGetDevice] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEntityGetDevice(_:_:)
func MIDIEntityGetDevice(inEntity MIDIEntityRef, outDevice *MIDIDeviceRef) int32 {
	result, callErr := TryMIDIEntityGetDevice(inEntity, outDevice)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEntityGetNumberOfDestinationsSymbol uintptr
var _mIDIEntityGetNumberOfDestinationsErr error

// TryMIDIEntityGetNumberOfDestinations is like [MIDIEntityGetNumberOfDestinations] but returns an error
// instead of panicking if MIDIEntityGetNumberOfDestinations is unavailable at run time.
func TryMIDIEntityGetNumberOfDestinations(entity MIDIEntityRef) (uint, error) {
	if _mIDIEntityGetNumberOfDestinationsSymbol == 0 {
		return 0, symbolCallError("MIDIEntityGetNumberOfDestinations", "10.0", _mIDIEntityGetNumberOfDestinationsErr)
	}
	_r1 := appleffi.Call1(_mIDIEntityGetNumberOfDestinationsSymbol, uintptr(entity))
	return uint(_r1), nil
}

// MIDIEntityGetNumberOfDestinations returns the number of destinations in an entity.
//
// It panics if MIDIEntityGetNumberOfDestinations is unavailable at run time;
// use [TryMIDIEntityGetNumberOfDestinations] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEntityGetNumberOfDestinations(_:)
func MIDIEntityGetNumberOfDestinations(entity MIDIEntityRef) uint {
	result, callErr := TryMIDIEntityGetNumberOfDestinations(entity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEntityGetNumberOfSourcesSymbol uintptr
var _mIDIEntityGetNumberOfSourcesErr error

// TryMIDIEntityGetNumberOfSources is like [MIDIEntityGetNumberOfSources] but returns an error
// instead of panicking if MIDIEntityGetNumberOfSources is unavailable at run time.
func TryMIDIEntityGetNumberOfSources(entity MIDIEntityRef) (uint, error) {
	if _mIDIEntityGetNumberOfSourcesSymbol == 0 {
		return 0, symbolCallError("MIDIEntityGetNumberOfSources", "10.0", _mIDIEntityGetNumberOfSourcesErr)
	}
	_r1 := appleffi.Call1(_mIDIEntityGetNumberOfSourcesSymbol, uintptr(entity))
	return uint(_r1), nil
}

// MIDIEntityGetNumberOfSources returns the number of sources in an entity.
//
// It panics if MIDIEntityGetNumberOfSources is unavailable at run time;
// use [TryMIDIEntityGetNumberOfSources] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEntityGetNumberOfSources(_:)
func MIDIEntityGetNumberOfSources(entity MIDIEntityRef) uint {
	result, callErr := TryMIDIEntityGetNumberOfSources(entity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEntityGetSourceSymbol uintptr
var _mIDIEntityGetSourceErr error

// TryMIDIEntityGetSource is like [MIDIEntityGetSource] but returns an error
// instead of panicking if MIDIEntityGetSource is unavailable at run time.
func TryMIDIEntityGetSource(entity MIDIEntityRef, sourceIndex0 uint) (MIDIEndpointRef, error) {
	if _mIDIEntityGetSourceSymbol == 0 {
		return *new(MIDIEndpointRef), symbolCallError("MIDIEntityGetSource", "10.0", _mIDIEntityGetSourceErr)
	}
	_r1 := appleffi.Call2(_mIDIEntityGetSourceSymbol, uintptr(entity), uintptr(sourceIndex0))
	return MIDIEndpointRef(_r1), nil
}

// MIDIEntityGetSource returns one of an entity’s sources.
//
// It panics if MIDIEntityGetSource is unavailable at run time;
// use [TryMIDIEntityGetSource] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEntityGetSource(_:_:)
func MIDIEntityGetSource(entity MIDIEntityRef, sourceIndex0 uint) MIDIEndpointRef {
	result, callErr := TryMIDIEntityGetSource(entity, sourceIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEventListAddSymbol uintptr
var _mIDIEventListAddErr error

// TryMIDIEventListAdd is like [MIDIEventListAdd] but returns an error
// instead of panicking if MIDIEventListAdd is unavailable at run time.
func TryMIDIEventListAdd(evtlist *MIDIEventList, listSize uint, curPacket *MIDIEventPacket, time MIDITimeStamp, wordCount uint, words *uint32) (*MIDIEventPacket, error) {
	if _mIDIEventListAddSymbol == 0 {
		return nil, symbolCallError("MIDIEventListAdd", "11.0", _mIDIEventListAddErr)
	}
	_r1 := appleffi.Call6(_mIDIEventListAddSymbol, uintptr(unsafe.Pointer(evtlist)), uintptr(listSize), uintptr(unsafe.Pointer(curPacket)), uintptr(time), uintptr(wordCount), uintptr(unsafe.Pointer(words)))
	return *(*(*MIDIEventPacket))(unsafe.Pointer(&_r1)), nil
}

// MIDIEventListAdd adds an event to an event list.
//
// It panics if MIDIEventListAdd is unavailable at run time;
// use [TryMIDIEventListAdd] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEventListAdd(_:_:_:_:_:_:)
func MIDIEventListAdd(evtlist *MIDIEventList, listSize uint, curPacket *MIDIEventPacket, time MIDITimeStamp, wordCount uint, words *uint32) *MIDIEventPacket {
	result, callErr := TryMIDIEventListAdd(evtlist, listSize, curPacket, time, wordCount, words)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEventListForEachEvent func(evtlist *MIDIEventList, visitor MIDIEventVisitor, visitorContext unsafe.Pointer)
var _mIDIEventListForEachEventErr error

// TryMIDIEventListForEachEvent is like [MIDIEventListForEachEvent] but returns an error
// instead of panicking if MIDIEventListForEachEvent is unavailable at run time.
func TryMIDIEventListForEachEvent(evtlist *MIDIEventList, visitor MIDIEventVisitor, visitorContext unsafe.Pointer) error {
	if _mIDIEventListForEachEvent == nil {
		return symbolCallError("MIDIEventListForEachEvent", "12.0", _mIDIEventListForEachEventErr)
	}
	_mIDIEventListForEachEvent(evtlist, visitor, visitorContext)
	return nil
}

// MIDIEventListForEachEvent.
//
// It panics if MIDIEventListForEachEvent is unavailable at run time;
// use [TryMIDIEventListForEachEvent] to get an error instead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEventListForEachEvent(_:_:_:)
func MIDIEventListForEachEvent(evtlist *MIDIEventList, visitor MIDIEventVisitor, visitorContext unsafe.Pointer) {
	if callErr := TryMIDIEventListForEachEvent(evtlist, visitor, visitorContext); callErr != nil {
		panic(callErr)
	}
}

var _mIDIEventListInitSymbol uintptr
var _mIDIEventListInitErr error

// TryMIDIEventListInit is like [MIDIEventListInit] but returns an error
// instead of panicking if MIDIEventListInit is unavailable at run time.
func TryMIDIEventListInit(evtlist *MIDIEventList, protocol_ MIDIProtocolID) (*MIDIEventPacket, error) {
	if _mIDIEventListInitSymbol == 0 {
		return nil, symbolCallError("MIDIEventListInit", "11.0", _mIDIEventListInitErr)
	}
	_r1 := appleffi.Call2(_mIDIEventListInitSymbol, uintptr(unsafe.Pointer(evtlist)), uintptr(protocol_))
	return *(*(*MIDIEventPacket))(unsafe.Pointer(&_r1)), nil
}

// MIDIEventListInit initializes an event list.
//
// It panics if MIDIEventListInit is unavailable at run time;
// use [TryMIDIEventListInit] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEventListInit(_:_:)
func MIDIEventListInit(evtlist *MIDIEventList, protocol_ MIDIProtocolID) *MIDIEventPacket {
	result, callErr := TryMIDIEventListInit(evtlist, protocol_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEventPacketSysexBytesForGroupSymbol uintptr
var _mIDIEventPacketSysexBytesForGroupErr error

// TryMIDIEventPacketSysexBytesForGroup is like [MIDIEventPacketSysexBytesForGroup] but returns an error
// instead of panicking if MIDIEventPacketSysexBytesForGroup is unavailable at run time.
func TryMIDIEventPacketSysexBytesForGroup(pkt *MIDIEventPacket, groupIndex uint8, outData *corefoundation.CFDataRef) (int32, error) {
	if _mIDIEventPacketSysexBytesForGroupSymbol == 0 {
		return 0, symbolCallError("MIDIEventPacketSysexBytesForGroup", "14.0", _mIDIEventPacketSysexBytesForGroupErr)
	}
	_r1 := appleffi.Call3(_mIDIEventPacketSysexBytesForGroupSymbol, uintptr(unsafe.Pointer(pkt)), uintptr(groupIndex), uintptr(unsafe.Pointer(outData)))
	return int32(_r1), nil
}

// MIDIEventPacketSysexBytesForGroup gets MIDI 1.0 system-exclusive (SysEx) bytes on the indicated group.
//
// It panics if MIDIEventPacketSysexBytesForGroup is unavailable at run time;
// use [TryMIDIEventPacketSysexBytesForGroup] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEventPacketSysexBytesForGroup(_:_:_:)
func MIDIEventPacketSysexBytesForGroup(pkt *MIDIEventPacket, groupIndex uint8, outData *corefoundation.CFDataRef) int32 {
	result, callErr := TryMIDIEventPacketSysexBytesForGroup(pkt, groupIndex, outData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIExternalDeviceCreateSymbol uintptr
var _mIDIExternalDeviceCreateErr error

// TryMIDIExternalDeviceCreate is like [MIDIExternalDeviceCreate] but returns an error
// instead of panicking if MIDIExternalDeviceCreate is unavailable at run time.
func TryMIDIExternalDeviceCreate(name corefoundation.CFStringRef, manufacturer corefoundation.CFStringRef, model corefoundation.CFStringRef, outDevice *MIDIDeviceRef) (int32, error) {
	if _mIDIExternalDeviceCreateSymbol == 0 {
		return 0, symbolCallError("MIDIExternalDeviceCreate", "10.1", _mIDIExternalDeviceCreateErr)
	}
	_r1 := appleffi.Call4(_mIDIExternalDeviceCreateSymbol, uintptr(name), uintptr(manufacturer), uintptr(model), uintptr(unsafe.Pointer(outDevice)))
	return int32(_r1), nil
}

// MIDIExternalDeviceCreate creates an external MIDI device.
//
// It panics if MIDIExternalDeviceCreate is unavailable at run time;
// use [TryMIDIExternalDeviceCreate] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIExternalDeviceCreate(_:_:_:_:)
func MIDIExternalDeviceCreate(name corefoundation.CFStringRef, manufacturer corefoundation.CFStringRef, model corefoundation.CFStringRef, outDevice *MIDIDeviceRef) int32 {
	result, callErr := TryMIDIExternalDeviceCreate(name, manufacturer, model, outDevice)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIFlushOutputSymbol uintptr
var _mIDIFlushOutputErr error

// TryMIDIFlushOutput is like [MIDIFlushOutput] but returns an error
// instead of panicking if MIDIFlushOutput is unavailable at run time.
func TryMIDIFlushOutput(dest MIDIEndpointRef) (int32, error) {
	if _mIDIFlushOutputSymbol == 0 {
		return 0, symbolCallError("MIDIFlushOutput", "10.1", _mIDIFlushOutputErr)
	}
	_r1 := appleffi.Call1(_mIDIFlushOutputSymbol, uintptr(dest))
	return int32(_r1), nil
}

// MIDIFlushOutput cancels all pending events that were previously scheduled to send.
//
// It panics if MIDIFlushOutput is unavailable at run time;
// use [TryMIDIFlushOutput] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIFlushOutput(_:)
func MIDIFlushOutput(dest MIDIEndpointRef) int32 {
	result, callErr := TryMIDIFlushOutput(dest)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetDestinationSymbol uintptr
var _mIDIGetDestinationErr error

// TryMIDIGetDestination is like [MIDIGetDestination] but returns an error
// instead of panicking if MIDIGetDestination is unavailable at run time.
func TryMIDIGetDestination(destIndex0 uint) (MIDIEndpointRef, error) {
	if _mIDIGetDestinationSymbol == 0 {
		return *new(MIDIEndpointRef), symbolCallError("MIDIGetDestination", "10.0", _mIDIGetDestinationErr)
	}
	_r1 := appleffi.Call1(_mIDIGetDestinationSymbol, uintptr(destIndex0))
	return MIDIEndpointRef(_r1), nil
}

// MIDIGetDestination returns a destination in the system.
//
// It panics if MIDIGetDestination is unavailable at run time;
// use [TryMIDIGetDestination] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetDestination(_:)
func MIDIGetDestination(destIndex0 uint) MIDIEndpointRef {
	result, callErr := TryMIDIGetDestination(destIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetDeviceSymbol uintptr
var _mIDIGetDeviceErr error

// TryMIDIGetDevice is like [MIDIGetDevice] but returns an error
// instead of panicking if MIDIGetDevice is unavailable at run time.
func TryMIDIGetDevice(deviceIndex0 uint) (MIDIDeviceRef, error) {
	if _mIDIGetDeviceSymbol == 0 {
		return *new(MIDIDeviceRef), symbolCallError("MIDIGetDevice", "10.0", _mIDIGetDeviceErr)
	}
	_r1 := appleffi.Call1(_mIDIGetDeviceSymbol, uintptr(deviceIndex0))
	return MIDIDeviceRef(_r1), nil
}

// MIDIGetDevice returns a device from the system.
//
// It panics if MIDIGetDevice is unavailable at run time;
// use [TryMIDIGetDevice] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetDevice(_:)
func MIDIGetDevice(deviceIndex0 uint) MIDIDeviceRef {
	result, callErr := TryMIDIGetDevice(deviceIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetDriverDeviceListSymbol uintptr
var _mIDIGetDriverDeviceListErr error

// TryMIDIGetDriverDeviceList is like [MIDIGetDriverDeviceList] but returns an error
// instead of panicking if MIDIGetDriverDeviceList is unavailable at run time.
func TryMIDIGetDriverDeviceList(driver MIDIDriverRef) (MIDIDeviceListRef, error) {
	if _mIDIGetDriverDeviceListSymbol == 0 {
		return *new(MIDIDeviceListRef), symbolCallError("MIDIGetDriverDeviceList", "10.1", _mIDIGetDriverDeviceListErr)
	}
	_r1 := appleffi.Call1(_mIDIGetDriverDeviceListSymbol, uintptr(unsafe.Pointer(driver)))
	return MIDIDeviceListRef(_r1), nil
}

// MIDIGetDriverDeviceList returns the list of driver-created devices in the current MIDI setup.
//
// It panics if MIDIGetDriverDeviceList is unavailable at run time;
// use [TryMIDIGetDriverDeviceList] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetDriverDeviceList(_:)
func MIDIGetDriverDeviceList(driver MIDIDriverRef) MIDIDeviceListRef {
	result, callErr := TryMIDIGetDriverDeviceList(driver)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetDriverIORunLoopSymbol uintptr
var _mIDIGetDriverIORunLoopErr error

// TryMIDIGetDriverIORunLoop is like [MIDIGetDriverIORunLoop] but returns an error
// instead of panicking if MIDIGetDriverIORunLoop is unavailable at run time.
func TryMIDIGetDriverIORunLoop() (corefoundation.CFRunLoopRef, error) {
	if _mIDIGetDriverIORunLoopSymbol == 0 {
		return *new(corefoundation.CFRunLoopRef), symbolCallError("MIDIGetDriverIORunLoop", "10.0", _mIDIGetDriverIORunLoopErr)
	}
	_r1 := appleffi.Call0(_mIDIGetDriverIORunLoopSymbol)
	return corefoundation.CFRunLoopRef(_r1), nil
}

// MIDIGetDriverIORunLoop returns the server’s driver I/O thread.
//
// It panics if MIDIGetDriverIORunLoop is unavailable at run time;
// use [TryMIDIGetDriverIORunLoop] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetDriverIORunLoop()
func MIDIGetDriverIORunLoop() corefoundation.CFRunLoopRef {
	result, callErr := TryMIDIGetDriverIORunLoop()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetExternalDeviceSymbol uintptr
var _mIDIGetExternalDeviceErr error

// TryMIDIGetExternalDevice is like [MIDIGetExternalDevice] but returns an error
// instead of panicking if MIDIGetExternalDevice is unavailable at run time.
func TryMIDIGetExternalDevice(deviceIndex0 uint) (MIDIDeviceRef, error) {
	if _mIDIGetExternalDeviceSymbol == 0 {
		return *new(MIDIDeviceRef), symbolCallError("MIDIGetExternalDevice", "10.1", _mIDIGetExternalDeviceErr)
	}
	_r1 := appleffi.Call1(_mIDIGetExternalDeviceSymbol, uintptr(deviceIndex0))
	return MIDIDeviceRef(_r1), nil
}

// MIDIGetExternalDevice returns one of the external devices in the system.
//
// It panics if MIDIGetExternalDevice is unavailable at run time;
// use [TryMIDIGetExternalDevice] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetExternalDevice(_:)
func MIDIGetExternalDevice(deviceIndex0 uint) MIDIDeviceRef {
	result, callErr := TryMIDIGetExternalDevice(deviceIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetNumberOfDestinationsSymbol uintptr
var _mIDIGetNumberOfDestinationsErr error

// TryMIDIGetNumberOfDestinations is like [MIDIGetNumberOfDestinations] but returns an error
// instead of panicking if MIDIGetNumberOfDestinations is unavailable at run time.
func TryMIDIGetNumberOfDestinations() (uint, error) {
	if _mIDIGetNumberOfDestinationsSymbol == 0 {
		return 0, symbolCallError("MIDIGetNumberOfDestinations", "10.0", _mIDIGetNumberOfDestinationsErr)
	}
	_r1 := appleffi.Call0(_mIDIGetNumberOfDestinationsSymbol)
	return uint(_r1), nil
}

// MIDIGetNumberOfDestinations returns the number of destinations in the system.
//
// It panics if MIDIGetNumberOfDestinations is unavailable at run time;
// use [TryMIDIGetNumberOfDestinations] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetNumberOfDestinations()
func MIDIGetNumberOfDestinations() uint {
	result, callErr := TryMIDIGetNumberOfDestinations()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetNumberOfDevicesSymbol uintptr
var _mIDIGetNumberOfDevicesErr error

// TryMIDIGetNumberOfDevices is like [MIDIGetNumberOfDevices] but returns an error
// instead of panicking if MIDIGetNumberOfDevices is unavailable at run time.
func TryMIDIGetNumberOfDevices() (uint, error) {
	if _mIDIGetNumberOfDevicesSymbol == 0 {
		return 0, symbolCallError("MIDIGetNumberOfDevices", "10.0", _mIDIGetNumberOfDevicesErr)
	}
	_r1 := appleffi.Call0(_mIDIGetNumberOfDevicesSymbol)
	return uint(_r1), nil
}

// MIDIGetNumberOfDevices returns the number of devices in the system.
//
// It panics if MIDIGetNumberOfDevices is unavailable at run time;
// use [TryMIDIGetNumberOfDevices] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetNumberOfDevices()
func MIDIGetNumberOfDevices() uint {
	result, callErr := TryMIDIGetNumberOfDevices()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetNumberOfExternalDevicesSymbol uintptr
var _mIDIGetNumberOfExternalDevicesErr error

// TryMIDIGetNumberOfExternalDevices is like [MIDIGetNumberOfExternalDevices] but returns an error
// instead of panicking if MIDIGetNumberOfExternalDevices is unavailable at run time.
func TryMIDIGetNumberOfExternalDevices() (uint, error) {
	if _mIDIGetNumberOfExternalDevicesSymbol == 0 {
		return 0, symbolCallError("MIDIGetNumberOfExternalDevices", "10.1", _mIDIGetNumberOfExternalDevicesErr)
	}
	_r1 := appleffi.Call0(_mIDIGetNumberOfExternalDevicesSymbol)
	return uint(_r1), nil
}

// MIDIGetNumberOfExternalDevices returns the number of external MIDI devices in the system.
//
// It panics if MIDIGetNumberOfExternalDevices is unavailable at run time;
// use [TryMIDIGetNumberOfExternalDevices] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetNumberOfExternalDevices()
func MIDIGetNumberOfExternalDevices() uint {
	result, callErr := TryMIDIGetNumberOfExternalDevices()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetNumberOfSourcesSymbol uintptr
var _mIDIGetNumberOfSourcesErr error

// TryMIDIGetNumberOfSources is like [MIDIGetNumberOfSources] but returns an error
// instead of panicking if MIDIGetNumberOfSources is unavailable at run time.
func TryMIDIGetNumberOfSources() (uint, error) {
	if _mIDIGetNumberOfSourcesSymbol == 0 {
		return 0, symbolCallError("MIDIGetNumberOfSources", "10.0", _mIDIGetNumberOfSourcesErr)
	}
	_r1 := appleffi.Call0(_mIDIGetNumberOfSourcesSymbol)
	return uint(_r1), nil
}

// MIDIGetNumberOfSources returns the number of sources in the system.
//
// It panics if MIDIGetNumberOfSources is unavailable at run time;
// use [TryMIDIGetNumberOfSources] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetNumberOfSources()
func MIDIGetNumberOfSources() uint {
	result, callErr := TryMIDIGetNumberOfSources()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetSerialPortDriversSymbol uintptr
var _mIDIGetSerialPortDriversErr error

// TryMIDIGetSerialPortDrivers is like [MIDIGetSerialPortDrivers] but returns an error
// instead of panicking if MIDIGetSerialPortDrivers is unavailable at run time.
func TryMIDIGetSerialPortDrivers(outDriverNames *corefoundation.CFArrayRef) (int32, error) {
	if _mIDIGetSerialPortDriversSymbol == 0 {
		return 0, symbolCallError("MIDIGetSerialPortDrivers", "10.1", _mIDIGetSerialPortDriversErr)
	}
	_r1 := appleffi.Call1(_mIDIGetSerialPortDriversSymbol, uintptr(unsafe.Pointer(outDriverNames)))
	return int32(_r1), nil
}

// MIDIGetSerialPortDrivers returns a list of installed MIDI drivers for serial port MIDI devices.
//
// It panics if MIDIGetSerialPortDrivers is unavailable at run time;
// use [TryMIDIGetSerialPortDrivers] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetSerialPortDrivers
func MIDIGetSerialPortDrivers(outDriverNames *corefoundation.CFArrayRef) int32 {
	result, callErr := TryMIDIGetSerialPortDrivers(outDriverNames)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetSerialPortOwnerSymbol uintptr
var _mIDIGetSerialPortOwnerErr error

// TryMIDIGetSerialPortOwner is like [MIDIGetSerialPortOwner] but returns an error
// instead of panicking if MIDIGetSerialPortOwner is unavailable at run time.
func TryMIDIGetSerialPortOwner(portName corefoundation.CFStringRef, outDriverName *corefoundation.CFStringRef) (int32, error) {
	if _mIDIGetSerialPortOwnerSymbol == 0 {
		return 0, symbolCallError("MIDIGetSerialPortOwner", "10.1", _mIDIGetSerialPortOwnerErr)
	}
	_r1 := appleffi.Call2(_mIDIGetSerialPortOwnerSymbol, uintptr(portName), uintptr(unsafe.Pointer(outDriverName)))
	return int32(_r1), nil
}

// MIDIGetSerialPortOwner returns the MIDI driver that owns a serial port.
//
// It panics if MIDIGetSerialPortOwner is unavailable at run time;
// use [TryMIDIGetSerialPortOwner] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetSerialPortOwner
func MIDIGetSerialPortOwner(portName corefoundation.CFStringRef, outDriverName *corefoundation.CFStringRef) int32 {
	result, callErr := TryMIDIGetSerialPortOwner(portName, outDriverName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetSourceSymbol uintptr
var _mIDIGetSourceErr error

// TryMIDIGetSource is like [MIDIGetSource] but returns an error
// instead of panicking if MIDIGetSource is unavailable at run time.
func TryMIDIGetSource(sourceIndex0 uint) (MIDIEndpointRef, error) {
	if _mIDIGetSourceSymbol == 0 {
		return *new(MIDIEndpointRef), symbolCallError("MIDIGetSource", "10.0", _mIDIGetSourceErr)
	}
	_r1 := appleffi.Call1(_mIDIGetSourceSymbol, uintptr(sourceIndex0))
	return MIDIEndpointRef(_r1), nil
}

// MIDIGetSource returns a source in the system.
//
// It panics if MIDIGetSource is unavailable at run time;
// use [TryMIDIGetSource] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetSource(_:)
func MIDIGetSource(sourceIndex0 uint) MIDIEndpointRef {
	result, callErr := TryMIDIGetSource(sourceIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIInputPortCreate func(client MIDIClientRef, portName corefoundation.CFStringRef, readProc MIDIReadProc, refCon uintptr, outPort *MIDIPortRef) int32
var _mIDIInputPortCreateErr error

// TryMIDIInputPortCreate is like [MIDIInputPortCreate] but returns an error
// instead of panicking if MIDIInputPortCreate is unavailable at run time.
func TryMIDIInputPortCreate(client MIDIClientRef, portName corefoundation.CFStringRef, readProc MIDIReadProc, refCon uintptr, outPort *MIDIPortRef) (int32, error) {
	if _mIDIInputPortCreate == nil {
		return 0, symbolCallError("MIDIInputPortCreate", "10.0", _mIDIInputPortCreateErr)
	}
	return _mIDIInputPortCreate(client, portName, readProc, refCon, outPort), nil
}

// MIDIInputPortCreate creates an input port through which the client may receive incoming MIDI messages from any MIDI source.
//
// It panics if MIDIInputPortCreate is unavailable at run time;
// use [TryMIDIInputPortCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0. Use [MIDIInputPortCreateWithProtocol(_:_:_:_:_:)](<https://developer.apple.com/documentation/CoreMIDI/MIDIInputPortCreateWithProtocol(_:_:_:_:_:)>) intead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIInputPortCreate(_:_:_:_:_:)
func MIDIInputPortCreate(client MIDIClientRef, portName corefoundation.CFStringRef, readProc MIDIReadProc, refCon uintptr, outPort *MIDIPortRef) int32 {
	result, callErr := TryMIDIInputPortCreate(client, portName, readProc, refCon, outPort)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIInputPortCreateWithBlock func(client MIDIClientRef, portName corefoundation.CFStringRef, outPort *MIDIPortRef, readBlock unsafe.Pointer) int32
var _mIDIInputPortCreateWithBlockErr error

// TryMIDIInputPortCreateWithBlock is like [MIDIInputPortCreateWithBlock] but returns an error
// instead of panicking if MIDIInputPortCreateWithBlock is unavailable at run time.
func TryMIDIInputPortCreateWithBlock(client MIDIClientRef, portName corefoundation.CFStringRef, outPort *MIDIPortRef, readBlock MIDIReadBlock) (int32, error) {
	if _mIDIInputPortCreateWithBlock == nil {
		return 0, symbolCallError("MIDIInputPortCreateWithBlock", "10.11", _mIDIInputPortCreateWithBlockErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *MIDIPacketList, blockArg1 unsafe.Pointer) {
		readBlock(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _mIDIInputPortCreateWithBlock(client, portName, outPort, _block0), nil
}

// MIDIInputPortCreateWithBlock creates an input port through which the client may receive incoming MIDI messages from any MIDI source.
//
// It panics if MIDIInputPortCreateWithBlock is unavailable at run time;
// use [TryMIDIInputPortCreateWithBlock] to get an error instead.
//
// Introduced in macOS 10.11.
//
// Deprecated: Deprecated since macOS 11.0. Use [MIDIInputPortCreateWithProtocol(_:_:_:_:_:)](<https://developer.apple.com/documentation/CoreMIDI/MIDIInputPortCreateWithProtocol(_:_:_:_:_:)>) intead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIInputPortCreateWithBlock(_:_:_:_:)
func MIDIInputPortCreateWithBlock(client MIDIClientRef, portName corefoundation.CFStringRef, outPort *MIDIPortRef, readBlock MIDIReadBlock) int32 {
	result, callErr := TryMIDIInputPortCreateWithBlock(client, portName, outPort, readBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIInputPortCreateWithProtocol func(client MIDIClientRef, portName corefoundation.CFStringRef, protocol_ MIDIProtocolID, outPort *MIDIPortRef, receiveBlock unsafe.Pointer) int32
var _mIDIInputPortCreateWithProtocolErr error

// TryMIDIInputPortCreateWithProtocol is like [MIDIInputPortCreateWithProtocol] but returns an error
// instead of panicking if MIDIInputPortCreateWithProtocol is unavailable at run time.
func TryMIDIInputPortCreateWithProtocol(client MIDIClientRef, portName corefoundation.CFStringRef, protocol_ MIDIProtocolID, outPort *MIDIPortRef, receiveBlock MIDIReceiveBlock) (int32, error) {
	if _mIDIInputPortCreateWithProtocol == nil {
		return 0, symbolCallError("MIDIInputPortCreateWithProtocol", "11.0", _mIDIInputPortCreateWithProtocolErr)
	}
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *MIDIEventList, blockArg1 unsafe.Pointer) {
		receiveBlock(blockArg0, blockArg1)
	})
	defer _block0Value.Release()
	_block0 := *(*unsafe.Pointer)(unsafe.Pointer(&_block0Value))
	return _mIDIInputPortCreateWithProtocol(client, portName, protocol_, outPort, _block0), nil
}

// MIDIInputPortCreateWithProtocol creates an input port through which the client may receive incoming MIDI messages from any MIDI source.
//
// It panics if MIDIInputPortCreateWithProtocol is unavailable at run time;
// use [TryMIDIInputPortCreateWithProtocol] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIInputPortCreateWithProtocol(_:_:_:_:_:)
func MIDIInputPortCreateWithProtocol(client MIDIClientRef, portName corefoundation.CFStringRef, protocol_ MIDIProtocolID, outPort *MIDIPortRef, receiveBlock MIDIReceiveBlock) int32 {
	result, callErr := TryMIDIInputPortCreateWithProtocol(client, portName, protocol_, outPort, receiveBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectFindByUniqueIDSymbol uintptr
var _mIDIObjectFindByUniqueIDErr error

// TryMIDIObjectFindByUniqueID is like [MIDIObjectFindByUniqueID] but returns an error
// instead of panicking if MIDIObjectFindByUniqueID is unavailable at run time.
func TryMIDIObjectFindByUniqueID(inUniqueID MIDIUniqueID, outObject *MIDIObjectRef, outObjectType *MIDIObjectType) (int32, error) {
	if _mIDIObjectFindByUniqueIDSymbol == 0 {
		return 0, symbolCallError("MIDIObjectFindByUniqueID", "10.2", _mIDIObjectFindByUniqueIDErr)
	}
	_r1 := appleffi.Call3(_mIDIObjectFindByUniqueIDSymbol, uintptr(inUniqueID), uintptr(unsafe.Pointer(outObject)), uintptr(unsafe.Pointer(outObjectType)))
	return int32(_r1), nil
}

// MIDIObjectFindByUniqueID locates a device, entity, or endpoint by its unique identifier.
//
// It panics if MIDIObjectFindByUniqueID is unavailable at run time;
// use [TryMIDIObjectFindByUniqueID] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectFindByUniqueID(_:_:_:)
func MIDIObjectFindByUniqueID(inUniqueID MIDIUniqueID, outObject *MIDIObjectRef, outObjectType *MIDIObjectType) int32 {
	result, callErr := TryMIDIObjectFindByUniqueID(inUniqueID, outObject, outObjectType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectGetDataPropertySymbol uintptr
var _mIDIObjectGetDataPropertyErr error

// TryMIDIObjectGetDataProperty is like [MIDIObjectGetDataProperty] but returns an error
// instead of panicking if MIDIObjectGetDataProperty is unavailable at run time.
func TryMIDIObjectGetDataProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outData *corefoundation.CFDataRef) (int32, error) {
	if _mIDIObjectGetDataPropertySymbol == 0 {
		return 0, symbolCallError("MIDIObjectGetDataProperty", "10.0", _mIDIObjectGetDataPropertyErr)
	}
	_r1 := appleffi.Call3(_mIDIObjectGetDataPropertySymbol, uintptr(obj), uintptr(propertyID), uintptr(unsafe.Pointer(outData)))
	return int32(_r1), nil
}

// MIDIObjectGetDataProperty gets an object’s data-type property.
//
// It panics if MIDIObjectGetDataProperty is unavailable at run time;
// use [TryMIDIObjectGetDataProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectGetDataProperty(_:_:_:)
func MIDIObjectGetDataProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outData *corefoundation.CFDataRef) int32 {
	result, callErr := TryMIDIObjectGetDataProperty(obj, propertyID, outData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectGetDictionaryPropertySymbol uintptr
var _mIDIObjectGetDictionaryPropertyErr error

// TryMIDIObjectGetDictionaryProperty is like [MIDIObjectGetDictionaryProperty] but returns an error
// instead of panicking if MIDIObjectGetDictionaryProperty is unavailable at run time.
func TryMIDIObjectGetDictionaryProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outDict *corefoundation.CFDictionaryRef) (int32, error) {
	if _mIDIObjectGetDictionaryPropertySymbol == 0 {
		return 0, symbolCallError("MIDIObjectGetDictionaryProperty", "10.2", _mIDIObjectGetDictionaryPropertyErr)
	}
	_r1 := appleffi.Call3(_mIDIObjectGetDictionaryPropertySymbol, uintptr(obj), uintptr(propertyID), uintptr(unsafe.Pointer(outDict)))
	return int32(_r1), nil
}

// MIDIObjectGetDictionaryProperty gets an object’s dictionary-type property.
//
// It panics if MIDIObjectGetDictionaryProperty is unavailable at run time;
// use [TryMIDIObjectGetDictionaryProperty] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectGetDictionaryProperty(_:_:_:)
func MIDIObjectGetDictionaryProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outDict *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryMIDIObjectGetDictionaryProperty(obj, propertyID, outDict)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectGetIntegerPropertySymbol uintptr
var _mIDIObjectGetIntegerPropertyErr error

// TryMIDIObjectGetIntegerProperty is like [MIDIObjectGetIntegerProperty] but returns an error
// instead of panicking if MIDIObjectGetIntegerProperty is unavailable at run time.
func TryMIDIObjectGetIntegerProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outValue *int32) (int32, error) {
	if _mIDIObjectGetIntegerPropertySymbol == 0 {
		return 0, symbolCallError("MIDIObjectGetIntegerProperty", "10.0", _mIDIObjectGetIntegerPropertyErr)
	}
	_r1 := appleffi.Call3(_mIDIObjectGetIntegerPropertySymbol, uintptr(obj), uintptr(propertyID), uintptr(unsafe.Pointer(outValue)))
	return int32(_r1), nil
}

// MIDIObjectGetIntegerProperty gets an object’s integer-type property.
//
// It panics if MIDIObjectGetIntegerProperty is unavailable at run time;
// use [TryMIDIObjectGetIntegerProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectGetIntegerProperty(_:_:_:)
func MIDIObjectGetIntegerProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outValue *int32) int32 {
	result, callErr := TryMIDIObjectGetIntegerProperty(obj, propertyID, outValue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectGetPropertiesSymbol uintptr
var _mIDIObjectGetPropertiesErr error

// TryMIDIObjectGetProperties is like [MIDIObjectGetProperties] but returns an error
// instead of panicking if MIDIObjectGetProperties is unavailable at run time.
func TryMIDIObjectGetProperties(obj MIDIObjectRef, outProperties *corefoundation.CFPropertyListRef, deep bool) (int32, error) {
	if _mIDIObjectGetPropertiesSymbol == 0 {
		return 0, symbolCallError("MIDIObjectGetProperties", "10.1", _mIDIObjectGetPropertiesErr)
	}
	_r1 := appleffi.Call3(_mIDIObjectGetPropertiesSymbol, uintptr(obj), uintptr(unsafe.Pointer(outProperties)), ffiBoolToUintptr(deep))
	return int32(_r1), nil
}

// MIDIObjectGetProperties returns all properties of an object.
//
// It panics if MIDIObjectGetProperties is unavailable at run time;
// use [TryMIDIObjectGetProperties] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectGetProperties(_:_:_:)
func MIDIObjectGetProperties(obj MIDIObjectRef, outProperties *corefoundation.CFPropertyListRef, deep bool) int32 {
	result, callErr := TryMIDIObjectGetProperties(obj, outProperties, deep)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectGetStringPropertySymbol uintptr
var _mIDIObjectGetStringPropertyErr error

// TryMIDIObjectGetStringProperty is like [MIDIObjectGetStringProperty] but returns an error
// instead of panicking if MIDIObjectGetStringProperty is unavailable at run time.
func TryMIDIObjectGetStringProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, str *corefoundation.CFStringRef) (int32, error) {
	if _mIDIObjectGetStringPropertySymbol == 0 {
		return 0, symbolCallError("MIDIObjectGetStringProperty", "10.0", _mIDIObjectGetStringPropertyErr)
	}
	_r1 := appleffi.Call3(_mIDIObjectGetStringPropertySymbol, uintptr(obj), uintptr(propertyID), uintptr(unsafe.Pointer(str)))
	return int32(_r1), nil
}

// MIDIObjectGetStringProperty gets an object’s string-type property.
//
// It panics if MIDIObjectGetStringProperty is unavailable at run time;
// use [TryMIDIObjectGetStringProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectGetStringProperty(_:_:_:)
func MIDIObjectGetStringProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, str *corefoundation.CFStringRef) int32 {
	result, callErr := TryMIDIObjectGetStringProperty(obj, propertyID, str)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectRemovePropertySymbol uintptr
var _mIDIObjectRemovePropertyErr error

// TryMIDIObjectRemoveProperty is like [MIDIObjectRemoveProperty] but returns an error
// instead of panicking if MIDIObjectRemoveProperty is unavailable at run time.
func TryMIDIObjectRemoveProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef) (int32, error) {
	if _mIDIObjectRemovePropertySymbol == 0 {
		return 0, symbolCallError("MIDIObjectRemoveProperty", "10.2", _mIDIObjectRemovePropertyErr)
	}
	_r1 := appleffi.Call2(_mIDIObjectRemovePropertySymbol, uintptr(obj), uintptr(propertyID))
	return int32(_r1), nil
}

// MIDIObjectRemoveProperty removes an object’s property.
//
// It panics if MIDIObjectRemoveProperty is unavailable at run time;
// use [TryMIDIObjectRemoveProperty] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectRemoveProperty(_:_:)
func MIDIObjectRemoveProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef) int32 {
	result, callErr := TryMIDIObjectRemoveProperty(obj, propertyID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectSetDataPropertySymbol uintptr
var _mIDIObjectSetDataPropertyErr error

// TryMIDIObjectSetDataProperty is like [MIDIObjectSetDataProperty] but returns an error
// instead of panicking if MIDIObjectSetDataProperty is unavailable at run time.
func TryMIDIObjectSetDataProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, data corefoundation.CFDataRef) (int32, error) {
	if _mIDIObjectSetDataPropertySymbol == 0 {
		return 0, symbolCallError("MIDIObjectSetDataProperty", "10.0", _mIDIObjectSetDataPropertyErr)
	}
	_r1 := appleffi.Call3(_mIDIObjectSetDataPropertySymbol, uintptr(obj), uintptr(propertyID), uintptr(data))
	return int32(_r1), nil
}

// MIDIObjectSetDataProperty sets an object’s data-type property.
//
// It panics if MIDIObjectSetDataProperty is unavailable at run time;
// use [TryMIDIObjectSetDataProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectSetDataProperty(_:_:_:)
func MIDIObjectSetDataProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, data corefoundation.CFDataRef) int32 {
	result, callErr := TryMIDIObjectSetDataProperty(obj, propertyID, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectSetDictionaryPropertySymbol uintptr
var _mIDIObjectSetDictionaryPropertyErr error

// TryMIDIObjectSetDictionaryProperty is like [MIDIObjectSetDictionaryProperty] but returns an error
// instead of panicking if MIDIObjectSetDictionaryProperty is unavailable at run time.
func TryMIDIObjectSetDictionaryProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, dict corefoundation.CFDictionaryRef) (int32, error) {
	if _mIDIObjectSetDictionaryPropertySymbol == 0 {
		return 0, symbolCallError("MIDIObjectSetDictionaryProperty", "10.2", _mIDIObjectSetDictionaryPropertyErr)
	}
	_r1 := appleffi.Call3(_mIDIObjectSetDictionaryPropertySymbol, uintptr(obj), uintptr(propertyID), uintptr(dict))
	return int32(_r1), nil
}

// MIDIObjectSetDictionaryProperty sets an object’s dictionary-type property.
//
// It panics if MIDIObjectSetDictionaryProperty is unavailable at run time;
// use [TryMIDIObjectSetDictionaryProperty] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectSetDictionaryProperty(_:_:_:)
func MIDIObjectSetDictionaryProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, dict corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryMIDIObjectSetDictionaryProperty(obj, propertyID, dict)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectSetIntegerPropertySymbol uintptr
var _mIDIObjectSetIntegerPropertyErr error

// TryMIDIObjectSetIntegerProperty is like [MIDIObjectSetIntegerProperty] but returns an error
// instead of panicking if MIDIObjectSetIntegerProperty is unavailable at run time.
func TryMIDIObjectSetIntegerProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, value int32) (int32, error) {
	if _mIDIObjectSetIntegerPropertySymbol == 0 {
		return 0, symbolCallError("MIDIObjectSetIntegerProperty", "10.0", _mIDIObjectSetIntegerPropertyErr)
	}
	_r1 := appleffi.Call3(_mIDIObjectSetIntegerPropertySymbol, uintptr(obj), uintptr(propertyID), uintptr(value))
	return int32(_r1), nil
}

// MIDIObjectSetIntegerProperty sets an object’s integer-type property.
//
// It panics if MIDIObjectSetIntegerProperty is unavailable at run time;
// use [TryMIDIObjectSetIntegerProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectSetIntegerProperty(_:_:_:)
func MIDIObjectSetIntegerProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, value int32) int32 {
	result, callErr := TryMIDIObjectSetIntegerProperty(obj, propertyID, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectSetStringPropertySymbol uintptr
var _mIDIObjectSetStringPropertyErr error

// TryMIDIObjectSetStringProperty is like [MIDIObjectSetStringProperty] but returns an error
// instead of panicking if MIDIObjectSetStringProperty is unavailable at run time.
func TryMIDIObjectSetStringProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, str corefoundation.CFStringRef) (int32, error) {
	if _mIDIObjectSetStringPropertySymbol == 0 {
		return 0, symbolCallError("MIDIObjectSetStringProperty", "10.0", _mIDIObjectSetStringPropertyErr)
	}
	_r1 := appleffi.Call3(_mIDIObjectSetStringPropertySymbol, uintptr(obj), uintptr(propertyID), uintptr(str))
	return int32(_r1), nil
}

// MIDIObjectSetStringProperty sets an object’s string-type property.
//
// It panics if MIDIObjectSetStringProperty is unavailable at run time;
// use [TryMIDIObjectSetStringProperty] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectSetStringProperty(_:_:_:)
func MIDIObjectSetStringProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, str corefoundation.CFStringRef) int32 {
	result, callErr := TryMIDIObjectSetStringProperty(obj, propertyID, str)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIOutputPortCreateSymbol uintptr
var _mIDIOutputPortCreateErr error

// TryMIDIOutputPortCreate is like [MIDIOutputPortCreate] but returns an error
// instead of panicking if MIDIOutputPortCreate is unavailable at run time.
func TryMIDIOutputPortCreate(client MIDIClientRef, portName corefoundation.CFStringRef, outPort *MIDIPortRef) (int32, error) {
	if _mIDIOutputPortCreateSymbol == 0 {
		return 0, symbolCallError("MIDIOutputPortCreate", "10.0", _mIDIOutputPortCreateErr)
	}
	_r1 := appleffi.Call3(_mIDIOutputPortCreateSymbol, uintptr(client), uintptr(portName), uintptr(unsafe.Pointer(outPort)))
	return int32(_r1), nil
}

// MIDIOutputPortCreate creates an output port through which a client sends outgoing MIDI messages to any MIDI destination.
//
// It panics if MIDIOutputPortCreate is unavailable at run time;
// use [TryMIDIOutputPortCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIOutputPortCreate(_:_:_:)
func MIDIOutputPortCreate(client MIDIClientRef, portName corefoundation.CFStringRef, outPort *MIDIPortRef) int32 {
	result, callErr := TryMIDIOutputPortCreate(client, portName, outPort)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIPacketListAddSymbol uintptr
var _mIDIPacketListAddErr error

// TryMIDIPacketListAdd is like [MIDIPacketListAdd] but returns an error
// instead of panicking if MIDIPacketListAdd is unavailable at run time.
func TryMIDIPacketListAdd(pktlist *MIDIPacketList, listSize uint, curPacket *MIDIPacket, time MIDITimeStamp, nData uint, data *uint8) (*MIDIPacket, error) {
	if _mIDIPacketListAddSymbol == 0 {
		return nil, symbolCallError("MIDIPacketListAdd", "10.0", _mIDIPacketListAddErr)
	}
	_r1 := appleffi.Call6(_mIDIPacketListAddSymbol, uintptr(unsafe.Pointer(pktlist)), uintptr(listSize), uintptr(unsafe.Pointer(curPacket)), uintptr(time), uintptr(nData), uintptr(unsafe.Pointer(data)))
	return *(*(*MIDIPacket))(unsafe.Pointer(&_r1)), nil
}

// MIDIPacketListAdd adds a MIDI event to a MIDIPacketList.
//
// It panics if MIDIPacketListAdd is unavailable at run time;
// use [TryMIDIPacketListAdd] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0. Use [MIDIEventListAdd(_:_:_:_:_:_:)](<https://developer.apple.com/documentation/CoreMIDI/MIDIEventListAdd(_:_:_:_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIPacketListAdd(_:_:_:_:_:_:)
func MIDIPacketListAdd(pktlist *MIDIPacketList, listSize uint, curPacket *MIDIPacket, time MIDITimeStamp, nData uint, data *uint8) *MIDIPacket {
	result, callErr := TryMIDIPacketListAdd(pktlist, listSize, curPacket, time, nData, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIPacketListInitSymbol uintptr
var _mIDIPacketListInitErr error

// TryMIDIPacketListInit is like [MIDIPacketListInit] but returns an error
// instead of panicking if MIDIPacketListInit is unavailable at run time.
func TryMIDIPacketListInit(pktlist *MIDIPacketList) (*MIDIPacket, error) {
	if _mIDIPacketListInitSymbol == 0 {
		return nil, symbolCallError("MIDIPacketListInit", "10.0", _mIDIPacketListInitErr)
	}
	_r1 := appleffi.Call1(_mIDIPacketListInitSymbol, uintptr(unsafe.Pointer(pktlist)))
	return *(*(*MIDIPacket))(unsafe.Pointer(&_r1)), nil
}

// MIDIPacketListInit prepares a MIDIPacketList to be built up dynamically.
//
// It panics if MIDIPacketListInit is unavailable at run time;
// use [TryMIDIPacketListInit] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0. Use [MIDIEventListInit(_:_:)](<https://developer.apple.com/documentation/CoreMIDI/MIDIEventListInit(_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIPacketListInit(_:)
func MIDIPacketListInit(pktlist *MIDIPacketList) *MIDIPacket {
	result, callErr := TryMIDIPacketListInit(pktlist)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIPortConnectSourceSymbol uintptr
var _mIDIPortConnectSourceErr error

// TryMIDIPortConnectSource is like [MIDIPortConnectSource] but returns an error
// instead of panicking if MIDIPortConnectSource is unavailable at run time.
func TryMIDIPortConnectSource(port MIDIPortRef, source MIDIEndpointRef, connRefCon unsafe.Pointer) (int32, error) {
	if _mIDIPortConnectSourceSymbol == 0 {
		return 0, symbolCallError("MIDIPortConnectSource", "10.0", _mIDIPortConnectSourceErr)
	}
	_r1 := appleffi.Call3(_mIDIPortConnectSourceSymbol, uintptr(port), uintptr(source), uintptr(connRefCon))
	return int32(_r1), nil
}

// MIDIPortConnectSource makes a connection from a source to a client input port.
//
// It panics if MIDIPortConnectSource is unavailable at run time;
// use [TryMIDIPortConnectSource] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIPortConnectSource(_:_:_:)
func MIDIPortConnectSource(port MIDIPortRef, source MIDIEndpointRef, connRefCon unsafe.Pointer) int32 {
	result, callErr := TryMIDIPortConnectSource(port, source, connRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIPortDisconnectSourceSymbol uintptr
var _mIDIPortDisconnectSourceErr error

// TryMIDIPortDisconnectSource is like [MIDIPortDisconnectSource] but returns an error
// instead of panicking if MIDIPortDisconnectSource is unavailable at run time.
func TryMIDIPortDisconnectSource(port MIDIPortRef, source MIDIEndpointRef) (int32, error) {
	if _mIDIPortDisconnectSourceSymbol == 0 {
		return 0, symbolCallError("MIDIPortDisconnectSource", "10.0", _mIDIPortDisconnectSourceErr)
	}
	_r1 := appleffi.Call2(_mIDIPortDisconnectSourceSymbol, uintptr(port), uintptr(source))
	return int32(_r1), nil
}

// MIDIPortDisconnectSource closes a previously established source-to-input port connection.
//
// It panics if MIDIPortDisconnectSource is unavailable at run time;
// use [TryMIDIPortDisconnectSource] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIPortDisconnectSource(_:_:)
func MIDIPortDisconnectSource(port MIDIPortRef, source MIDIEndpointRef) int32 {
	result, callErr := TryMIDIPortDisconnectSource(port, source)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIPortDisposeSymbol uintptr
var _mIDIPortDisposeErr error

// TryMIDIPortDispose is like [MIDIPortDispose] but returns an error
// instead of panicking if MIDIPortDispose is unavailable at run time.
func TryMIDIPortDispose(port MIDIPortRef) (int32, error) {
	if _mIDIPortDisposeSymbol == 0 {
		return 0, symbolCallError("MIDIPortDispose", "10.0", _mIDIPortDisposeErr)
	}
	_r1 := appleffi.Call1(_mIDIPortDisposeSymbol, uintptr(port))
	return int32(_r1), nil
}

// MIDIPortDispose disposes of a MIDI port.
//
// It panics if MIDIPortDispose is unavailable at run time;
// use [TryMIDIPortDispose] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIPortDispose(_:)
func MIDIPortDispose(port MIDIPortRef) int32 {
	result, callErr := TryMIDIPortDispose(port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIReceivedSymbol uintptr
var _mIDIReceivedErr error

// TryMIDIReceived is like [MIDIReceived] but returns an error
// instead of panicking if MIDIReceived is unavailable at run time.
func TryMIDIReceived(src MIDIEndpointRef, pktlist *MIDIPacketList) (int32, error) {
	if _mIDIReceivedSymbol == 0 {
		return 0, symbolCallError("MIDIReceived", "10.0", _mIDIReceivedErr)
	}
	_r1 := appleffi.Call2(_mIDIReceivedSymbol, uintptr(src), uintptr(unsafe.Pointer(pktlist)))
	return int32(_r1), nil
}

// MIDIReceived distributes incoming MIDI from a source to the client input ports which are connected to that source.
//
// It panics if MIDIReceived is unavailable at run time;
// use [TryMIDIReceived] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0. Use [MIDIReceivedEventList(_:_:)](<https://developer.apple.com/documentation/CoreMIDI/MIDIReceivedEventList(_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIReceived(_:_:)
func MIDIReceived(src MIDIEndpointRef, pktlist *MIDIPacketList) int32 {
	result, callErr := TryMIDIReceived(src, pktlist)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIReceivedEventListSymbol uintptr
var _mIDIReceivedEventListErr error

// TryMIDIReceivedEventList is like [MIDIReceivedEventList] but returns an error
// instead of panicking if MIDIReceivedEventList is unavailable at run time.
func TryMIDIReceivedEventList(src MIDIEndpointRef, evtlist *MIDIEventList) (int32, error) {
	if _mIDIReceivedEventListSymbol == 0 {
		return 0, symbolCallError("MIDIReceivedEventList", "11.0", _mIDIReceivedEventListErr)
	}
	_r1 := appleffi.Call2(_mIDIReceivedEventListSymbol, uintptr(src), uintptr(unsafe.Pointer(evtlist)))
	return int32(_r1), nil
}

// MIDIReceivedEventList distributes incoming MIDI events from a source to its connected client input ports.
//
// It panics if MIDIReceivedEventList is unavailable at run time;
// use [TryMIDIReceivedEventList] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIReceivedEventList(_:_:)
func MIDIReceivedEventList(src MIDIEndpointRef, evtlist *MIDIEventList) int32 {
	result, callErr := TryMIDIReceivedEventList(src, evtlist)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIRestartSymbol uintptr
var _mIDIRestartErr error

// TryMIDIRestart is like [MIDIRestart] but returns an error
// instead of panicking if MIDIRestart is unavailable at run time.
func TryMIDIRestart() (int32, error) {
	if _mIDIRestartSymbol == 0 {
		return 0, symbolCallError("MIDIRestart", "10.1", _mIDIRestartErr)
	}
	_r1 := appleffi.Call0(_mIDIRestartSymbol)
	return int32(_r1), nil
}

// MIDIRestart stops and restarts MIDI I/O.
//
// It panics if MIDIRestart is unavailable at run time;
// use [TryMIDIRestart] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIRestart()
func MIDIRestart() int32 {
	result, callErr := TryMIDIRestart()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISendSymbol uintptr
var _mIDISendErr error

// TryMIDISend is like [MIDISend] but returns an error
// instead of panicking if MIDISend is unavailable at run time.
func TryMIDISend(port MIDIPortRef, dest MIDIEndpointRef, pktlist *MIDIPacketList) (int32, error) {
	if _mIDISendSymbol == 0 {
		return 0, symbolCallError("MIDISend", "10.0", _mIDISendErr)
	}
	_r1 := appleffi.Call3(_mIDISendSymbol, uintptr(port), uintptr(dest), uintptr(unsafe.Pointer(pktlist)))
	return int32(_r1), nil
}

// MIDISend sends MIDI to a destination.
//
// It panics if MIDISend is unavailable at run time;
// use [TryMIDISend] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0. Use [MIDISendEventList(_:_:_:)](<https://developer.apple.com/documentation/CoreMIDI/MIDISendEventList(_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISend(_:_:_:)
func MIDISend(port MIDIPortRef, dest MIDIEndpointRef, pktlist *MIDIPacketList) int32 {
	result, callErr := TryMIDISend(port, dest, pktlist)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISendEventListSymbol uintptr
var _mIDISendEventListErr error

// TryMIDISendEventList is like [MIDISendEventList] but returns an error
// instead of panicking if MIDISendEventList is unavailable at run time.
func TryMIDISendEventList(port MIDIPortRef, dest MIDIEndpointRef, evtlist *MIDIEventList) (int32, error) {
	if _mIDISendEventListSymbol == 0 {
		return 0, symbolCallError("MIDISendEventList", "11.0", _mIDISendEventListErr)
	}
	_r1 := appleffi.Call3(_mIDISendEventListSymbol, uintptr(port), uintptr(dest), uintptr(unsafe.Pointer(evtlist)))
	return int32(_r1), nil
}

// MIDISendEventList sends MIDI events to a destination.
//
// It panics if MIDISendEventList is unavailable at run time;
// use [TryMIDISendEventList] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISendEventList(_:_:_:)
func MIDISendEventList(port MIDIPortRef, dest MIDIEndpointRef, evtlist *MIDIEventList) int32 {
	result, callErr := TryMIDISendEventList(port, dest, evtlist)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISendSysexSymbol uintptr
var _mIDISendSysexErr error

// TryMIDISendSysex is like [MIDISendSysex] but returns an error
// instead of panicking if MIDISendSysex is unavailable at run time.
func TryMIDISendSysex(request *MIDISysexSendRequest) (int32, error) {
	if _mIDISendSysexSymbol == 0 {
		return 0, symbolCallError("MIDISendSysex", "10.0", _mIDISendSysexErr)
	}
	_r1 := appleffi.Call1(_mIDISendSysexSymbol, uintptr(unsafe.Pointer(request)))
	return int32(_r1), nil
}

// MIDISendSysex asynchronously sends a single system-exclusive (SysEx) event.
//
// It panics if MIDISendSysex is unavailable at run time;
// use [TryMIDISendSysex] to get an error instead.
//
// Introduced in macOS 10.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISendSysex(_:)
func MIDISendSysex(request *MIDISysexSendRequest) int32 {
	result, callErr := TryMIDISendSysex(request)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISendUMPSysexSymbol uintptr
var _mIDISendUMPSysexErr error

// TryMIDISendUMPSysex is like [MIDISendUMPSysex] but returns an error
// instead of panicking if MIDISendUMPSysex is unavailable at run time.
func TryMIDISendUMPSysex(umpRequest *MIDISysexSendRequestUMP) (int32, error) {
	if _mIDISendUMPSysexSymbol == 0 {
		return 0, symbolCallError("MIDISendUMPSysex", "14.0", _mIDISendUMPSysexErr)
	}
	_r1 := appleffi.Call1(_mIDISendUMPSysexSymbol, uintptr(unsafe.Pointer(umpRequest)))
	return int32(_r1), nil
}

// MIDISendUMPSysex asynchronously sends a single universal MIDI packet (UMP) system-exclusive (SysEx) event.
//
// It panics if MIDISendUMPSysex is unavailable at run time;
// use [TryMIDISendUMPSysex] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISendUMPSysex(_:)
func MIDISendUMPSysex(umpRequest *MIDISysexSendRequestUMP) int32 {
	result, callErr := TryMIDISendUMPSysex(umpRequest)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISendUMPSysex8Symbol uintptr
var _mIDISendUMPSysex8Err error

// TryMIDISendUMPSysex8 is like [MIDISendUMPSysex8] but returns an error
// instead of panicking if MIDISendUMPSysex8 is unavailable at run time.
func TryMIDISendUMPSysex8(umpRequest *MIDISysexSendRequestUMP) (int32, error) {
	if _mIDISendUMPSysex8Symbol == 0 {
		return 0, symbolCallError("MIDISendUMPSysex8", "14.0", _mIDISendUMPSysex8Err)
	}
	_r1 := appleffi.Call1(_mIDISendUMPSysex8Symbol, uintptr(unsafe.Pointer(umpRequest)))
	return int32(_r1), nil
}

// MIDISendUMPSysex8 asynchronously sends a single universal MIDI packet (UMP) system-exclusive (SysEx) event with an 8-bit message.
//
// It panics if MIDISendUMPSysex8 is unavailable at run time;
// use [TryMIDISendUMPSysex8] to get an error instead.
//
// Introduced in macOS 14.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISendUMPSysex8(_:)
func MIDISendUMPSysex8(umpRequest *MIDISysexSendRequestUMP) int32 {
	result, callErr := TryMIDISendUMPSysex8(umpRequest)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetSerialPortOwnerSymbol uintptr
var _mIDISetSerialPortOwnerErr error

// TryMIDISetSerialPortOwner is like [MIDISetSerialPortOwner] but returns an error
// instead of panicking if MIDISetSerialPortOwner is unavailable at run time.
func TryMIDISetSerialPortOwner(portName corefoundation.CFStringRef, driverName corefoundation.CFStringRef) (int32, error) {
	if _mIDISetSerialPortOwnerSymbol == 0 {
		return 0, symbolCallError("MIDISetSerialPortOwner", "10.1", _mIDISetSerialPortOwnerErr)
	}
	_r1 := appleffi.Call2(_mIDISetSerialPortOwnerSymbol, uintptr(portName), uintptr(driverName))
	return int32(_r1), nil
}

// MIDISetSerialPortOwner specifies the MIDI driver that owns a serial port.
//
// It panics if MIDISetSerialPortOwner is unavailable at run time;
// use [TryMIDISetSerialPortOwner] to get an error instead.
//
// Introduced in macOS 10.1.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetSerialPortOwner
func MIDISetSerialPortOwner(portName corefoundation.CFStringRef, driverName corefoundation.CFStringRef) int32 {
	result, callErr := TryMIDISetSerialPortOwner(portName, driverName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupAddDeviceSymbol uintptr
var _mIDISetupAddDeviceErr error

// TryMIDISetupAddDevice is like [MIDISetupAddDevice] but returns an error
// instead of panicking if MIDISetupAddDevice is unavailable at run time.
func TryMIDISetupAddDevice(device MIDIDeviceRef) (int32, error) {
	if _mIDISetupAddDeviceSymbol == 0 {
		return 0, symbolCallError("MIDISetupAddDevice", "10.1", _mIDISetupAddDeviceErr)
	}
	_r1 := appleffi.Call1(_mIDISetupAddDeviceSymbol, uintptr(device))
	return int32(_r1), nil
}

// MIDISetupAddDevice adds a driver-owned MIDI device to the current MIDI setup.
//
// It panics if MIDISetupAddDevice is unavailable at run time;
// use [TryMIDISetupAddDevice] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupAddDevice(_:)
func MIDISetupAddDevice(device MIDIDeviceRef) int32 {
	result, callErr := TryMIDISetupAddDevice(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupAddExternalDeviceSymbol uintptr
var _mIDISetupAddExternalDeviceErr error

// TryMIDISetupAddExternalDevice is like [MIDISetupAddExternalDevice] but returns an error
// instead of panicking if MIDISetupAddExternalDevice is unavailable at run time.
func TryMIDISetupAddExternalDevice(device MIDIDeviceRef) (int32, error) {
	if _mIDISetupAddExternalDeviceSymbol == 0 {
		return 0, symbolCallError("MIDISetupAddExternalDevice", "10.1", _mIDISetupAddExternalDeviceErr)
	}
	_r1 := appleffi.Call1(_mIDISetupAddExternalDeviceSymbol, uintptr(device))
	return int32(_r1), nil
}

// MIDISetupAddExternalDevice adds an external MIDI device to the current MIDI setup.
//
// It panics if MIDISetupAddExternalDevice is unavailable at run time;
// use [TryMIDISetupAddExternalDevice] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupAddExternalDevice(_:)
func MIDISetupAddExternalDevice(device MIDIDeviceRef) int32 {
	result, callErr := TryMIDISetupAddExternalDevice(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupCreateSymbol uintptr
var _mIDISetupCreateErr error

// TryMIDISetupCreate is like [MIDISetupCreate] but returns an error
// instead of panicking if MIDISetupCreate is unavailable at run time.
func TryMIDISetupCreate(outSetup *MIDISetupRef) (int32, error) {
	if _mIDISetupCreateSymbol == 0 {
		return 0, symbolCallError("MIDISetupCreate", "10.0", _mIDISetupCreateErr)
	}
	_r1 := appleffi.Call1(_mIDISetupCreateSymbol, uintptr(unsafe.Pointer(outSetup)))
	return int32(_r1), nil
}

// MIDISetupCreate queries drivers to discover what hardware is available.
//
// It panics if MIDISetupCreate is unavailable at run time;
// use [TryMIDISetupCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupCreate
func MIDISetupCreate(outSetup *MIDISetupRef) int32 {
	result, callErr := TryMIDISetupCreate(outSetup)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupDisposeSymbol uintptr
var _mIDISetupDisposeErr error

// TryMIDISetupDispose is like [MIDISetupDispose] but returns an error
// instead of panicking if MIDISetupDispose is unavailable at run time.
func TryMIDISetupDispose(setup MIDISetupRef) (int32, error) {
	if _mIDISetupDisposeSymbol == 0 {
		return 0, symbolCallError("MIDISetupDispose", "10.0", _mIDISetupDisposeErr)
	}
	_r1 := appleffi.Call1(_mIDISetupDisposeSymbol, uintptr(setup))
	return int32(_r1), nil
}

// MIDISetupDispose disposes the specified setup object.
//
// It panics if MIDISetupDispose is unavailable at run time;
// use [TryMIDISetupDispose] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupDispose
func MIDISetupDispose(setup MIDISetupRef) int32 {
	result, callErr := TryMIDISetupDispose(setup)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupFromDataSymbol uintptr
var _mIDISetupFromDataErr error

// TryMIDISetupFromData is like [MIDISetupFromData] but returns an error
// instead of panicking if MIDISetupFromData is unavailable at run time.
func TryMIDISetupFromData(data corefoundation.CFDataRef, outSetup *MIDISetupRef) (int32, error) {
	if _mIDISetupFromDataSymbol == 0 {
		return 0, symbolCallError("MIDISetupFromData", "10.0", _mIDISetupFromDataErr)
	}
	_r1 := appleffi.Call2(_mIDISetupFromDataSymbol, uintptr(data), uintptr(unsafe.Pointer(outSetup)))
	return int32(_r1), nil
}

// MIDISetupFromData creates a MIDISetup object from an XML stream.
//
// It panics if MIDISetupFromData is unavailable at run time;
// use [TryMIDISetupFromData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupFromData
func MIDISetupFromData(data corefoundation.CFDataRef, outSetup *MIDISetupRef) int32 {
	result, callErr := TryMIDISetupFromData(data, outSetup)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupGetCurrentSymbol uintptr
var _mIDISetupGetCurrentErr error

// TryMIDISetupGetCurrent is like [MIDISetupGetCurrent] but returns an error
// instead of panicking if MIDISetupGetCurrent is unavailable at run time.
func TryMIDISetupGetCurrent(outSetup *MIDISetupRef) (int32, error) {
	if _mIDISetupGetCurrentSymbol == 0 {
		return 0, symbolCallError("MIDISetupGetCurrent", "10.0", _mIDISetupGetCurrentErr)
	}
	_r1 := appleffi.Call1(_mIDISetupGetCurrentSymbol, uintptr(unsafe.Pointer(outSetup)))
	return int32(_r1), nil
}

// MIDISetupGetCurrent returns the system’s current MIDISetup.
//
// It panics if MIDISetupGetCurrent is unavailable at run time;
// use [TryMIDISetupGetCurrent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupGetCurrent
func MIDISetupGetCurrent(outSetup *MIDISetupRef) int32 {
	result, callErr := TryMIDISetupGetCurrent(outSetup)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupInstallSymbol uintptr
var _mIDISetupInstallErr error

// TryMIDISetupInstall is like [MIDISetupInstall] but returns an error
// instead of panicking if MIDISetupInstall is unavailable at run time.
func TryMIDISetupInstall(setup MIDISetupRef) (int32, error) {
	if _mIDISetupInstallSymbol == 0 {
		return 0, symbolCallError("MIDISetupInstall", "10.0", _mIDISetupInstallErr)
	}
	_r1 := appleffi.Call1(_mIDISetupInstallSymbol, uintptr(setup))
	return int32(_r1), nil
}

// MIDISetupInstall installs a MIDISetup as the system’s current state.
//
// It panics if MIDISetupInstall is unavailable at run time;
// use [TryMIDISetupInstall] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupInstall
func MIDISetupInstall(setup MIDISetupRef) int32 {
	result, callErr := TryMIDISetupInstall(setup)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupRemoveDeviceSymbol uintptr
var _mIDISetupRemoveDeviceErr error

// TryMIDISetupRemoveDevice is like [MIDISetupRemoveDevice] but returns an error
// instead of panicking if MIDISetupRemoveDevice is unavailable at run time.
func TryMIDISetupRemoveDevice(device MIDIDeviceRef) (int32, error) {
	if _mIDISetupRemoveDeviceSymbol == 0 {
		return 0, symbolCallError("MIDISetupRemoveDevice", "10.1", _mIDISetupRemoveDeviceErr)
	}
	_r1 := appleffi.Call1(_mIDISetupRemoveDeviceSymbol, uintptr(device))
	return int32(_r1), nil
}

// MIDISetupRemoveDevice removes a driver-owned MIDI device from the current MIDI setup.
//
// It panics if MIDISetupRemoveDevice is unavailable at run time;
// use [TryMIDISetupRemoveDevice] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupRemoveDevice(_:)
func MIDISetupRemoveDevice(device MIDIDeviceRef) int32 {
	result, callErr := TryMIDISetupRemoveDevice(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupRemoveExternalDeviceSymbol uintptr
var _mIDISetupRemoveExternalDeviceErr error

// TryMIDISetupRemoveExternalDevice is like [MIDISetupRemoveExternalDevice] but returns an error
// instead of panicking if MIDISetupRemoveExternalDevice is unavailable at run time.
func TryMIDISetupRemoveExternalDevice(device MIDIDeviceRef) (int32, error) {
	if _mIDISetupRemoveExternalDeviceSymbol == 0 {
		return 0, symbolCallError("MIDISetupRemoveExternalDevice", "10.1", _mIDISetupRemoveExternalDeviceErr)
	}
	_r1 := appleffi.Call1(_mIDISetupRemoveExternalDeviceSymbol, uintptr(device))
	return int32(_r1), nil
}

// MIDISetupRemoveExternalDevice removes an external MIDI device from the current MIDI setup.
//
// It panics if MIDISetupRemoveExternalDevice is unavailable at run time;
// use [TryMIDISetupRemoveExternalDevice] to get an error instead.
//
// Introduced in macOS 10.1.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupRemoveExternalDevice(_:)
func MIDISetupRemoveExternalDevice(device MIDIDeviceRef) int32 {
	result, callErr := TryMIDISetupRemoveExternalDevice(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupToDataSymbol uintptr
var _mIDISetupToDataErr error

// TryMIDISetupToData is like [MIDISetupToData] but returns an error
// instead of panicking if MIDISetupToData is unavailable at run time.
func TryMIDISetupToData(setup MIDISetupRef, outData *corefoundation.CFDataRef) (int32, error) {
	if _mIDISetupToDataSymbol == 0 {
		return 0, symbolCallError("MIDISetupToData", "10.0", _mIDISetupToDataErr)
	}
	_r1 := appleffi.Call2(_mIDISetupToDataSymbol, uintptr(setup), uintptr(unsafe.Pointer(outData)))
	return int32(_r1), nil
}

// MIDISetupToData creates an XML representation of a MIDISetup object.
//
// It panics if MIDISetupToData is unavailable at run time;
// use [TryMIDISetupToData] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupToData
func MIDISetupToData(setup MIDISetupRef, outData *corefoundation.CFDataRef) int32 {
	result, callErr := TryMIDISetupToData(setup, outData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISourceCreateSymbol uintptr
var _mIDISourceCreateErr error

// TryMIDISourceCreate is like [MIDISourceCreate] but returns an error
// instead of panicking if MIDISourceCreate is unavailable at run time.
func TryMIDISourceCreate(client MIDIClientRef, name corefoundation.CFStringRef, outSrc *MIDIEndpointRef) (int32, error) {
	if _mIDISourceCreateSymbol == 0 {
		return 0, symbolCallError("MIDISourceCreate", "10.0", _mIDISourceCreateErr)
	}
	_r1 := appleffi.Call3(_mIDISourceCreateSymbol, uintptr(client), uintptr(name), uintptr(unsafe.Pointer(outSrc)))
	return int32(_r1), nil
}

// MIDISourceCreate creates a virtual source in a client.
//
// It panics if MIDISourceCreate is unavailable at run time;
// use [TryMIDISourceCreate] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 11.0. Use [MIDISourceCreateWithProtocol(_:_:_:_:)](<https://developer.apple.com/documentation/CoreMIDI/MIDISourceCreateWithProtocol(_:_:_:_:)>) instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISourceCreate(_:_:_:)
func MIDISourceCreate(client MIDIClientRef, name corefoundation.CFStringRef, outSrc *MIDIEndpointRef) int32 {
	result, callErr := TryMIDISourceCreate(client, name, outSrc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISourceCreateWithProtocolSymbol uintptr
var _mIDISourceCreateWithProtocolErr error

// TryMIDISourceCreateWithProtocol is like [MIDISourceCreateWithProtocol] but returns an error
// instead of panicking if MIDISourceCreateWithProtocol is unavailable at run time.
func TryMIDISourceCreateWithProtocol(client MIDIClientRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, outSrc *MIDIEndpointRef) (int32, error) {
	if _mIDISourceCreateWithProtocolSymbol == 0 {
		return 0, symbolCallError("MIDISourceCreateWithProtocol", "11.0", _mIDISourceCreateWithProtocolErr)
	}
	_r1 := appleffi.Call4(_mIDISourceCreateWithProtocolSymbol, uintptr(client), uintptr(name), uintptr(protocol_), uintptr(unsafe.Pointer(outSrc)))
	return int32(_r1), nil
}

// MIDISourceCreateWithProtocol creates a virtual source in a client.
//
// It panics if MIDISourceCreateWithProtocol is unavailable at run time;
// use [TryMIDISourceCreateWithProtocol] to get an error instead.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISourceCreateWithProtocol(_:_:_:_:)
func MIDISourceCreateWithProtocol(client MIDIClientRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, outSrc *MIDIEndpointRef) int32 {
	result, callErr := TryMIDISourceCreateWithProtocol(client, name, protocol_, outSrc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIThruConnectionCreateSymbol uintptr
var _mIDIThruConnectionCreateErr error

// TryMIDIThruConnectionCreate is like [MIDIThruConnectionCreate] but returns an error
// instead of panicking if MIDIThruConnectionCreate is unavailable at run time.
func TryMIDIThruConnectionCreate(inPersistentOwnerID corefoundation.CFStringRef, inConnectionParams corefoundation.CFDataRef, outConnection *MIDIThruConnectionRef) (int32, error) {
	if _mIDIThruConnectionCreateSymbol == 0 {
		return 0, symbolCallError("MIDIThruConnectionCreate", "10.2", _mIDIThruConnectionCreateErr)
	}
	_r1 := appleffi.Call3(_mIDIThruConnectionCreateSymbol, uintptr(inPersistentOwnerID), uintptr(inConnectionParams), uintptr(unsafe.Pointer(outConnection)))
	return int32(_r1), nil
}

// MIDIThruConnectionCreate creates a MIDI thru connection.
//
// It panics if MIDIThruConnectionCreate is unavailable at run time;
// use [TryMIDIThruConnectionCreate] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIThruConnectionCreate(_:_:_:)
func MIDIThruConnectionCreate(inPersistentOwnerID corefoundation.CFStringRef, inConnectionParams corefoundation.CFDataRef, outConnection *MIDIThruConnectionRef) int32 {
	result, callErr := TryMIDIThruConnectionCreate(inPersistentOwnerID, inConnectionParams, outConnection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIThruConnectionDisposeSymbol uintptr
var _mIDIThruConnectionDisposeErr error

// TryMIDIThruConnectionDispose is like [MIDIThruConnectionDispose] but returns an error
// instead of panicking if MIDIThruConnectionDispose is unavailable at run time.
func TryMIDIThruConnectionDispose(connection MIDIThruConnectionRef) (int32, error) {
	if _mIDIThruConnectionDisposeSymbol == 0 {
		return 0, symbolCallError("MIDIThruConnectionDispose", "10.2", _mIDIThruConnectionDisposeErr)
	}
	_r1 := appleffi.Call1(_mIDIThruConnectionDisposeSymbol, uintptr(connection))
	return int32(_r1), nil
}

// MIDIThruConnectionDispose disposes a MIDI thru connection.
//
// It panics if MIDIThruConnectionDispose is unavailable at run time;
// use [TryMIDIThruConnectionDispose] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIThruConnectionDispose(_:)
func MIDIThruConnectionDispose(connection MIDIThruConnectionRef) int32 {
	result, callErr := TryMIDIThruConnectionDispose(connection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIThruConnectionFindSymbol uintptr
var _mIDIThruConnectionFindErr error

// TryMIDIThruConnectionFind is like [MIDIThruConnectionFind] but returns an error
// instead of panicking if MIDIThruConnectionFind is unavailable at run time.
func TryMIDIThruConnectionFind(inPersistentOwnerID corefoundation.CFStringRef, outConnectionList *corefoundation.CFDataRef) (int32, error) {
	if _mIDIThruConnectionFindSymbol == 0 {
		return 0, symbolCallError("MIDIThruConnectionFind", "10.2", _mIDIThruConnectionFindErr)
	}
	_r1 := appleffi.Call2(_mIDIThruConnectionFindSymbol, uintptr(inPersistentOwnerID), uintptr(unsafe.Pointer(outConnectionList)))
	return int32(_r1), nil
}

// MIDIThruConnectionFind finds the persistent thru connections for the specified client.
//
// It panics if MIDIThruConnectionFind is unavailable at run time;
// use [TryMIDIThruConnectionFind] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIThruConnectionFind(_:_:)
func MIDIThruConnectionFind(inPersistentOwnerID corefoundation.CFStringRef, outConnectionList *corefoundation.CFDataRef) int32 {
	result, callErr := TryMIDIThruConnectionFind(inPersistentOwnerID, outConnectionList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIThruConnectionGetParamsSymbol uintptr
var _mIDIThruConnectionGetParamsErr error

// TryMIDIThruConnectionGetParams is like [MIDIThruConnectionGetParams] but returns an error
// instead of panicking if MIDIThruConnectionGetParams is unavailable at run time.
func TryMIDIThruConnectionGetParams(connection MIDIThruConnectionRef, outConnectionParams *corefoundation.CFDataRef) (int32, error) {
	if _mIDIThruConnectionGetParamsSymbol == 0 {
		return 0, symbolCallError("MIDIThruConnectionGetParams", "10.2", _mIDIThruConnectionGetParamsErr)
	}
	_r1 := appleffi.Call2(_mIDIThruConnectionGetParamsSymbol, uintptr(connection), uintptr(unsafe.Pointer(outConnectionParams)))
	return int32(_r1), nil
}

// MIDIThruConnectionGetParams returns the thru connection’s parameters.
//
// It panics if MIDIThruConnectionGetParams is unavailable at run time;
// use [TryMIDIThruConnectionGetParams] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIThruConnectionGetParams(_:_:)
func MIDIThruConnectionGetParams(connection MIDIThruConnectionRef, outConnectionParams *corefoundation.CFDataRef) int32 {
	result, callErr := TryMIDIThruConnectionGetParams(connection, outConnectionParams)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIThruConnectionParamsInitializeSymbol uintptr
var _mIDIThruConnectionParamsInitializeErr error

// TryMIDIThruConnectionParamsInitialize is like [MIDIThruConnectionParamsInitialize] but returns an error
// instead of panicking if MIDIThruConnectionParamsInitialize is unavailable at run time.
func TryMIDIThruConnectionParamsInitialize(inConnectionParams *MIDIThruConnectionParams) error {
	if _mIDIThruConnectionParamsInitializeSymbol == 0 {
		return symbolCallError("MIDIThruConnectionParamsInitialize", "10.2", _mIDIThruConnectionParamsInitializeErr)
	}
	appleffi.Call1(_mIDIThruConnectionParamsInitializeSymbol, uintptr(unsafe.Pointer(inConnectionParams)))
	return nil
}

// MIDIThruConnectionParamsInitialize initializes a parameters object with its default values.
//
// It panics if MIDIThruConnectionParamsInitialize is unavailable at run time;
// use [TryMIDIThruConnectionParamsInitialize] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIThruConnectionParamsInitialize(_:)
func MIDIThruConnectionParamsInitialize(inConnectionParams *MIDIThruConnectionParams) {
	if callErr := TryMIDIThruConnectionParamsInitialize(inConnectionParams); callErr != nil {
		panic(callErr)
	}
}

var _mIDIThruConnectionSetParamsSymbol uintptr
var _mIDIThruConnectionSetParamsErr error

// TryMIDIThruConnectionSetParams is like [MIDIThruConnectionSetParams] but returns an error
// instead of panicking if MIDIThruConnectionSetParams is unavailable at run time.
func TryMIDIThruConnectionSetParams(connection MIDIThruConnectionRef, inConnectionParams corefoundation.CFDataRef) (int32, error) {
	if _mIDIThruConnectionSetParamsSymbol == 0 {
		return 0, symbolCallError("MIDIThruConnectionSetParams", "10.2", _mIDIThruConnectionSetParamsErr)
	}
	_r1 := appleffi.Call2(_mIDIThruConnectionSetParamsSymbol, uintptr(connection), uintptr(inConnectionParams))
	return int32(_r1), nil
}

// MIDIThruConnectionSetParams updates a thru connection’s parameters.
//
// It panics if MIDIThruConnectionSetParams is unavailable at run time;
// use [TryMIDIThruConnectionSetParams] to get an error instead.
//
// Introduced in macOS 10.2.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIThruConnectionSetParams(_:_:)
func MIDIThruConnectionSetParams(connection MIDIThruConnectionRef, inConnectionParams corefoundation.CFDataRef) int32 {
	result, callErr := TryMIDIThruConnectionSetParams(connection, inConnectionParams)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_mIDIBluetoothDriverActivateAllConnectionsSymbol, &_mIDIBluetoothDriverActivateAllConnectionsErr, frameworkHandle, "MIDIBluetoothDriverActivateAllConnections", "13.0")
	registerSymbol(&_mIDIBluetoothDriverDisconnectSymbol, &_mIDIBluetoothDriverDisconnectErr, frameworkHandle, "MIDIBluetoothDriverDisconnect", "13.0")
	registerFunc(&_mIDIClientCreate, &_mIDIClientCreateErr, frameworkHandle, "MIDIClientCreate", "10.0")
	registerFunc(&_mIDIClientCreateWithBlock, &_mIDIClientCreateWithBlockErr, frameworkHandle, "MIDIClientCreateWithBlock", "10.11")
	registerSymbol(&_mIDIClientDisposeSymbol, &_mIDIClientDisposeErr, frameworkHandle, "MIDIClientDispose", "10.0")
	registerFunc(&_mIDIDestinationCreate, &_mIDIDestinationCreateErr, frameworkHandle, "MIDIDestinationCreate", "10.0")
	registerFunc(&_mIDIDestinationCreateWithBlock, &_mIDIDestinationCreateWithBlockErr, frameworkHandle, "MIDIDestinationCreateWithBlock", "10.11")
	registerFunc(&_mIDIDestinationCreateWithProtocol, &_mIDIDestinationCreateWithProtocolErr, frameworkHandle, "MIDIDestinationCreateWithProtocol", "11.0")
	registerSymbol(&_mIDIDeviceAddEntitySymbol, &_mIDIDeviceAddEntityErr, frameworkHandle, "MIDIDeviceAddEntity", "10.0")
	registerSymbol(&_mIDIDeviceCreateSymbol, &_mIDIDeviceCreateErr, frameworkHandle, "MIDIDeviceCreate", "10.0")
	registerSymbol(&_mIDIDeviceDisposeSymbol, &_mIDIDeviceDisposeErr, frameworkHandle, "MIDIDeviceDispose", "10.3")
	registerSymbol(&_mIDIDeviceGetEntitySymbol, &_mIDIDeviceGetEntityErr, frameworkHandle, "MIDIDeviceGetEntity", "10.0")
	registerSymbol(&_mIDIDeviceGetNumberOfEntitiesSymbol, &_mIDIDeviceGetNumberOfEntitiesErr, frameworkHandle, "MIDIDeviceGetNumberOfEntities", "10.0")
	registerSymbol(&_mIDIDeviceListAddDeviceSymbol, &_mIDIDeviceListAddDeviceErr, frameworkHandle, "MIDIDeviceListAddDevice", "10.0")
	registerSymbol(&_mIDIDeviceListDisposeSymbol, &_mIDIDeviceListDisposeErr, frameworkHandle, "MIDIDeviceListDispose", "10.1")
	registerSymbol(&_mIDIDeviceListGetDeviceSymbol, &_mIDIDeviceListGetDeviceErr, frameworkHandle, "MIDIDeviceListGetDevice", "10.0")
	registerSymbol(&_mIDIDeviceListGetNumberOfDevicesSymbol, &_mIDIDeviceListGetNumberOfDevicesErr, frameworkHandle, "MIDIDeviceListGetNumberOfDevices", "10.0")
	registerSymbol(&_mIDIDeviceNewEntitySymbol, &_mIDIDeviceNewEntityErr, frameworkHandle, "MIDIDeviceNewEntity", "11.0")
	registerSymbol(&_mIDIDeviceRemoveEntitySymbol, &_mIDIDeviceRemoveEntityErr, frameworkHandle, "MIDIDeviceRemoveEntity", "10.1")
	registerSymbol(&_mIDIDriverEnableMonitoringSymbol, &_mIDIDriverEnableMonitoringErr, frameworkHandle, "MIDIDriverEnableMonitoring", "10.1")
	registerSymbol(&_mIDIEndpointDisposeSymbol, &_mIDIEndpointDisposeErr, frameworkHandle, "MIDIEndpointDispose", "10.0")
	registerSymbol(&_mIDIEndpointGetEntitySymbol, &_mIDIEndpointGetEntityErr, frameworkHandle, "MIDIEndpointGetEntity", "10.2")
	registerSymbol(&_mIDIEndpointGetRefConsSymbol, &_mIDIEndpointGetRefConsErr, frameworkHandle, "MIDIEndpointGetRefCons", "10.0")
	registerSymbol(&_mIDIEndpointSetRefConsSymbol, &_mIDIEndpointSetRefConsErr, frameworkHandle, "MIDIEndpointSetRefCons", "10.0")
	registerSymbol(&_mIDIEntityAddOrRemoveEndpointsSymbol, &_mIDIEntityAddOrRemoveEndpointsErr, frameworkHandle, "MIDIEntityAddOrRemoveEndpoints", "10.2")
	registerSymbol(&_mIDIEntityGetDestinationSymbol, &_mIDIEntityGetDestinationErr, frameworkHandle, "MIDIEntityGetDestination", "10.0")
	registerSymbol(&_mIDIEntityGetDeviceSymbol, &_mIDIEntityGetDeviceErr, frameworkHandle, "MIDIEntityGetDevice", "10.2")
	registerSymbol(&_mIDIEntityGetNumberOfDestinationsSymbol, &_mIDIEntityGetNumberOfDestinationsErr, frameworkHandle, "MIDIEntityGetNumberOfDestinations", "10.0")
	registerSymbol(&_mIDIEntityGetNumberOfSourcesSymbol, &_mIDIEntityGetNumberOfSourcesErr, frameworkHandle, "MIDIEntityGetNumberOfSources", "10.0")
	registerSymbol(&_mIDIEntityGetSourceSymbol, &_mIDIEntityGetSourceErr, frameworkHandle, "MIDIEntityGetSource", "10.0")
	registerSymbol(&_mIDIEventListAddSymbol, &_mIDIEventListAddErr, frameworkHandle, "MIDIEventListAdd", "11.0")
	registerFunc(&_mIDIEventListForEachEvent, &_mIDIEventListForEachEventErr, frameworkHandle, "MIDIEventListForEachEvent", "12.0")
	registerSymbol(&_mIDIEventListInitSymbol, &_mIDIEventListInitErr, frameworkHandle, "MIDIEventListInit", "11.0")
	registerSymbol(&_mIDIEventPacketSysexBytesForGroupSymbol, &_mIDIEventPacketSysexBytesForGroupErr, frameworkHandle, "MIDIEventPacketSysexBytesForGroup", "14.0")
	registerSymbol(&_mIDIExternalDeviceCreateSymbol, &_mIDIExternalDeviceCreateErr, frameworkHandle, "MIDIExternalDeviceCreate", "10.1")
	registerSymbol(&_mIDIFlushOutputSymbol, &_mIDIFlushOutputErr, frameworkHandle, "MIDIFlushOutput", "10.1")
	registerSymbol(&_mIDIGetDestinationSymbol, &_mIDIGetDestinationErr, frameworkHandle, "MIDIGetDestination", "10.0")
	registerSymbol(&_mIDIGetDeviceSymbol, &_mIDIGetDeviceErr, frameworkHandle, "MIDIGetDevice", "10.0")
	registerSymbol(&_mIDIGetDriverDeviceListSymbol, &_mIDIGetDriverDeviceListErr, frameworkHandle, "MIDIGetDriverDeviceList", "10.1")
	registerSymbol(&_mIDIGetDriverIORunLoopSymbol, &_mIDIGetDriverIORunLoopErr, frameworkHandle, "MIDIGetDriverIORunLoop", "10.0")
	registerSymbol(&_mIDIGetExternalDeviceSymbol, &_mIDIGetExternalDeviceErr, frameworkHandle, "MIDIGetExternalDevice", "10.1")
	registerSymbol(&_mIDIGetNumberOfDestinationsSymbol, &_mIDIGetNumberOfDestinationsErr, frameworkHandle, "MIDIGetNumberOfDestinations", "10.0")
	registerSymbol(&_mIDIGetNumberOfDevicesSymbol, &_mIDIGetNumberOfDevicesErr, frameworkHandle, "MIDIGetNumberOfDevices", "10.0")
	registerSymbol(&_mIDIGetNumberOfExternalDevicesSymbol, &_mIDIGetNumberOfExternalDevicesErr, frameworkHandle, "MIDIGetNumberOfExternalDevices", "10.1")
	registerSymbol(&_mIDIGetNumberOfSourcesSymbol, &_mIDIGetNumberOfSourcesErr, frameworkHandle, "MIDIGetNumberOfSources", "10.0")
	registerSymbol(&_mIDIGetSerialPortDriversSymbol, &_mIDIGetSerialPortDriversErr, frameworkHandle, "MIDIGetSerialPortDrivers", "10.1")
	registerSymbol(&_mIDIGetSerialPortOwnerSymbol, &_mIDIGetSerialPortOwnerErr, frameworkHandle, "MIDIGetSerialPortOwner", "10.1")
	registerSymbol(&_mIDIGetSourceSymbol, &_mIDIGetSourceErr, frameworkHandle, "MIDIGetSource", "10.0")
	registerFunc(&_mIDIInputPortCreate, &_mIDIInputPortCreateErr, frameworkHandle, "MIDIInputPortCreate", "10.0")
	registerFunc(&_mIDIInputPortCreateWithBlock, &_mIDIInputPortCreateWithBlockErr, frameworkHandle, "MIDIInputPortCreateWithBlock", "10.11")
	registerFunc(&_mIDIInputPortCreateWithProtocol, &_mIDIInputPortCreateWithProtocolErr, frameworkHandle, "MIDIInputPortCreateWithProtocol", "11.0")
	registerSymbol(&_mIDIObjectFindByUniqueIDSymbol, &_mIDIObjectFindByUniqueIDErr, frameworkHandle, "MIDIObjectFindByUniqueID", "10.2")
	registerSymbol(&_mIDIObjectGetDataPropertySymbol, &_mIDIObjectGetDataPropertyErr, frameworkHandle, "MIDIObjectGetDataProperty", "10.0")
	registerSymbol(&_mIDIObjectGetDictionaryPropertySymbol, &_mIDIObjectGetDictionaryPropertyErr, frameworkHandle, "MIDIObjectGetDictionaryProperty", "10.2")
	registerSymbol(&_mIDIObjectGetIntegerPropertySymbol, &_mIDIObjectGetIntegerPropertyErr, frameworkHandle, "MIDIObjectGetIntegerProperty", "10.0")
	registerSymbol(&_mIDIObjectGetPropertiesSymbol, &_mIDIObjectGetPropertiesErr, frameworkHandle, "MIDIObjectGetProperties", "10.1")
	registerSymbol(&_mIDIObjectGetStringPropertySymbol, &_mIDIObjectGetStringPropertyErr, frameworkHandle, "MIDIObjectGetStringProperty", "10.0")
	registerSymbol(&_mIDIObjectRemovePropertySymbol, &_mIDIObjectRemovePropertyErr, frameworkHandle, "MIDIObjectRemoveProperty", "10.2")
	registerSymbol(&_mIDIObjectSetDataPropertySymbol, &_mIDIObjectSetDataPropertyErr, frameworkHandle, "MIDIObjectSetDataProperty", "10.0")
	registerSymbol(&_mIDIObjectSetDictionaryPropertySymbol, &_mIDIObjectSetDictionaryPropertyErr, frameworkHandle, "MIDIObjectSetDictionaryProperty", "10.2")
	registerSymbol(&_mIDIObjectSetIntegerPropertySymbol, &_mIDIObjectSetIntegerPropertyErr, frameworkHandle, "MIDIObjectSetIntegerProperty", "10.0")
	registerSymbol(&_mIDIObjectSetStringPropertySymbol, &_mIDIObjectSetStringPropertyErr, frameworkHandle, "MIDIObjectSetStringProperty", "10.0")
	registerSymbol(&_mIDIOutputPortCreateSymbol, &_mIDIOutputPortCreateErr, frameworkHandle, "MIDIOutputPortCreate", "10.0")
	registerSymbol(&_mIDIPacketListAddSymbol, &_mIDIPacketListAddErr, frameworkHandle, "MIDIPacketListAdd", "10.0")
	registerSymbol(&_mIDIPacketListInitSymbol, &_mIDIPacketListInitErr, frameworkHandle, "MIDIPacketListInit", "10.0")
	registerSymbol(&_mIDIPortConnectSourceSymbol, &_mIDIPortConnectSourceErr, frameworkHandle, "MIDIPortConnectSource", "10.0")
	registerSymbol(&_mIDIPortDisconnectSourceSymbol, &_mIDIPortDisconnectSourceErr, frameworkHandle, "MIDIPortDisconnectSource", "10.0")
	registerSymbol(&_mIDIPortDisposeSymbol, &_mIDIPortDisposeErr, frameworkHandle, "MIDIPortDispose", "10.0")
	registerSymbol(&_mIDIReceivedSymbol, &_mIDIReceivedErr, frameworkHandle, "MIDIReceived", "10.0")
	registerSymbol(&_mIDIReceivedEventListSymbol, &_mIDIReceivedEventListErr, frameworkHandle, "MIDIReceivedEventList", "11.0")
	registerSymbol(&_mIDIRestartSymbol, &_mIDIRestartErr, frameworkHandle, "MIDIRestart", "10.1")
	registerSymbol(&_mIDISendSymbol, &_mIDISendErr, frameworkHandle, "MIDISend", "10.0")
	registerSymbol(&_mIDISendEventListSymbol, &_mIDISendEventListErr, frameworkHandle, "MIDISendEventList", "11.0")
	registerSymbol(&_mIDISendSysexSymbol, &_mIDISendSysexErr, frameworkHandle, "MIDISendSysex", "10.0")
	registerSymbol(&_mIDISendUMPSysexSymbol, &_mIDISendUMPSysexErr, frameworkHandle, "MIDISendUMPSysex", "14.0")
	registerSymbol(&_mIDISendUMPSysex8Symbol, &_mIDISendUMPSysex8Err, frameworkHandle, "MIDISendUMPSysex8", "14.0")
	registerSymbol(&_mIDISetSerialPortOwnerSymbol, &_mIDISetSerialPortOwnerErr, frameworkHandle, "MIDISetSerialPortOwner", "10.1")
	registerSymbol(&_mIDISetupAddDeviceSymbol, &_mIDISetupAddDeviceErr, frameworkHandle, "MIDISetupAddDevice", "10.1")
	registerSymbol(&_mIDISetupAddExternalDeviceSymbol, &_mIDISetupAddExternalDeviceErr, frameworkHandle, "MIDISetupAddExternalDevice", "10.1")
	registerSymbol(&_mIDISetupCreateSymbol, &_mIDISetupCreateErr, frameworkHandle, "MIDISetupCreate", "10.0")
	registerSymbol(&_mIDISetupDisposeSymbol, &_mIDISetupDisposeErr, frameworkHandle, "MIDISetupDispose", "10.0")
	registerSymbol(&_mIDISetupFromDataSymbol, &_mIDISetupFromDataErr, frameworkHandle, "MIDISetupFromData", "10.0")
	registerSymbol(&_mIDISetupGetCurrentSymbol, &_mIDISetupGetCurrentErr, frameworkHandle, "MIDISetupGetCurrent", "10.0")
	registerSymbol(&_mIDISetupInstallSymbol, &_mIDISetupInstallErr, frameworkHandle, "MIDISetupInstall", "10.0")
	registerSymbol(&_mIDISetupRemoveDeviceSymbol, &_mIDISetupRemoveDeviceErr, frameworkHandle, "MIDISetupRemoveDevice", "10.1")
	registerSymbol(&_mIDISetupRemoveExternalDeviceSymbol, &_mIDISetupRemoveExternalDeviceErr, frameworkHandle, "MIDISetupRemoveExternalDevice", "10.1")
	registerSymbol(&_mIDISetupToDataSymbol, &_mIDISetupToDataErr, frameworkHandle, "MIDISetupToData", "10.0")
	registerSymbol(&_mIDISourceCreateSymbol, &_mIDISourceCreateErr, frameworkHandle, "MIDISourceCreate", "10.0")
	registerSymbol(&_mIDISourceCreateWithProtocolSymbol, &_mIDISourceCreateWithProtocolErr, frameworkHandle, "MIDISourceCreateWithProtocol", "11.0")
	registerSymbol(&_mIDIThruConnectionCreateSymbol, &_mIDIThruConnectionCreateErr, frameworkHandle, "MIDIThruConnectionCreate", "10.2")
	registerSymbol(&_mIDIThruConnectionDisposeSymbol, &_mIDIThruConnectionDisposeErr, frameworkHandle, "MIDIThruConnectionDispose", "10.2")
	registerSymbol(&_mIDIThruConnectionFindSymbol, &_mIDIThruConnectionFindErr, frameworkHandle, "MIDIThruConnectionFind", "10.2")
	registerSymbol(&_mIDIThruConnectionGetParamsSymbol, &_mIDIThruConnectionGetParamsErr, frameworkHandle, "MIDIThruConnectionGetParams", "10.2")
	registerSymbol(&_mIDIThruConnectionParamsInitializeSymbol, &_mIDIThruConnectionParamsInitializeErr, frameworkHandle, "MIDIThruConnectionParamsInitialize", "10.2")
	registerSymbol(&_mIDIThruConnectionSetParamsSymbol, &_mIDIThruConnectionSetParamsErr, frameworkHandle, "MIDIThruConnectionSetParams", "10.2")
}
