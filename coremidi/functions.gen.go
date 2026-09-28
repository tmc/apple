// Code generated from Apple documentation for CoreMIDI. DO NOT EDIT.

package coremidi

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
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

var _mIDIBluetoothDriverActivateAllConnections func() int32
var _mIDIBluetoothDriverActivateAllConnectionsErr error

// TryMIDIBluetoothDriverActivateAllConnections is like [MIDIBluetoothDriverActivateAllConnections] but returns an error
// instead of panicking if MIDIBluetoothDriverActivateAllConnections is unavailable at run time.
func TryMIDIBluetoothDriverActivateAllConnections() (int32, error) {
	if _mIDIBluetoothDriverActivateAllConnections == nil {
		return 0, symbolCallError("MIDIBluetoothDriverActivateAllConnections", "13.0", _mIDIBluetoothDriverActivateAllConnectionsErr)
	}
	return _mIDIBluetoothDriverActivateAllConnections(), nil
}

// MIDIBluetoothDriverActivateAllConnections promote all active Bluetooth connections into an online MIDI device capable of input and output.
//
// It panics if MIDIBluetoothDriverActivateAllConnections is unavailable at run time;
// use [TryMIDIBluetoothDriverActivateAllConnections] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIBluetoothDriverActivateAllConnections()
func MIDIBluetoothDriverActivateAllConnections() int32 {
	result, callErr := TryMIDIBluetoothDriverActivateAllConnections()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIBluetoothDriverDisconnect func(uuid corefoundation.CFStringRef) int32
var _mIDIBluetoothDriverDisconnectErr error

// TryMIDIBluetoothDriverDisconnect is like [MIDIBluetoothDriverDisconnect] but returns an error
// instead of panicking if MIDIBluetoothDriverDisconnect is unavailable at run time.
func TryMIDIBluetoothDriverDisconnect(uuid corefoundation.CFStringRef) (int32, error) {
	if _mIDIBluetoothDriverDisconnect == nil {
		return 0, symbolCallError("MIDIBluetoothDriverDisconnect", "13.0", _mIDIBluetoothDriverDisconnectErr)
	}
	return _mIDIBluetoothDriverDisconnect(uuid), nil
}

// MIDIBluetoothDriverDisconnect disconnect the Bluetooth MIDI driver from a Bluetooth Low Energy MIDI peripheral.
//
// It panics if MIDIBluetoothDriverDisconnect is unavailable at run time;
// use [TryMIDIBluetoothDriverDisconnect] to get an error instead.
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
	_block0Value := objc.NewBlock(func(_ objc.Block, blockArg0 *MIDINotification) { notifyBlock(blockArg0) })
	defer _block0Value.Release()
	_block0 := unsafe.Pointer(_block0Value)
	return _mIDIClientCreateWithBlock(name, outClient, _block0), nil
}

// MIDIClientCreateWithBlock creates a MIDI client with a callback block.
//
// It panics if MIDIClientCreateWithBlock is unavailable at run time;
// use [TryMIDIClientCreateWithBlock] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIClientCreateWithBlock(_:_:_:)
func MIDIClientCreateWithBlock(name corefoundation.CFStringRef, outClient *MIDIClientRef, notifyBlock MIDINotifyBlock) int32 {
	result, callErr := TryMIDIClientCreateWithBlock(name, outClient, notifyBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIClientDispose func(client MIDIClientRef) int32
var _mIDIClientDisposeErr error

// TryMIDIClientDispose is like [MIDIClientDispose] but returns an error
// instead of panicking if MIDIClientDispose is unavailable at run time.
func TryMIDIClientDispose(client MIDIClientRef) (int32, error) {
	if _mIDIClientDispose == nil {
		return 0, symbolCallError("MIDIClientDispose", "10.0", _mIDIClientDisposeErr)
	}
	return _mIDIClientDispose(client), nil
}

// MIDIClientDispose disposes of a MIDI client.
//
// It panics if MIDIClientDispose is unavailable at run time;
// use [TryMIDIClientDispose] to get an error instead.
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
	_block0 := unsafe.Pointer(_block0Value)
	return _mIDIDestinationCreateWithBlock(client, name, outDest, _block0), nil
}

// MIDIDestinationCreateWithBlock creates a virtual destination in a client.
//
// It panics if MIDIDestinationCreateWithBlock is unavailable at run time;
// use [TryMIDIDestinationCreateWithBlock] to get an error instead.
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
	_block0 := unsafe.Pointer(_block0Value)
	return _mIDIDestinationCreateWithProtocol(client, name, protocol_, outDest, _block0), nil
}

// MIDIDestinationCreateWithProtocol creates a virtual destination in a client.
//
// It panics if MIDIDestinationCreateWithProtocol is unavailable at run time;
// use [TryMIDIDestinationCreateWithProtocol] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDestinationCreateWithProtocol(_:_:_:_:_:)
func MIDIDestinationCreateWithProtocol(client MIDIClientRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, outDest *MIDIEndpointRef, readBlock MIDIReceiveBlock) int32 {
	result, callErr := TryMIDIDestinationCreateWithProtocol(client, name, protocol_, outDest, readBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceAddEntity func(device MIDIDeviceRef, name corefoundation.CFStringRef, embedded bool, numSourceEndpoints uint, numDestinationEndpoints uint, newEntity *MIDIEntityRef) int32
var _mIDIDeviceAddEntityErr error

// TryMIDIDeviceAddEntity is like [MIDIDeviceAddEntity] but returns an error
// instead of panicking if MIDIDeviceAddEntity is unavailable at run time.
func TryMIDIDeviceAddEntity(device MIDIDeviceRef, name corefoundation.CFStringRef, embedded bool, numSourceEndpoints uint, numDestinationEndpoints uint, newEntity *MIDIEntityRef) (int32, error) {
	if _mIDIDeviceAddEntity == nil {
		return 0, symbolCallError("MIDIDeviceAddEntity", "10.0", _mIDIDeviceAddEntityErr)
	}
	return _mIDIDeviceAddEntity(device, name, embedded, numSourceEndpoints, numDestinationEndpoints, newEntity), nil
}

// MIDIDeviceAddEntity specifies one of the entities that make up a device.
//
// It panics if MIDIDeviceAddEntity is unavailable at run time;
// use [TryMIDIDeviceAddEntity] to get an error instead.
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

var _mIDIDeviceCreate func(owner MIDIDriverRef, name corefoundation.CFStringRef, manufacturer corefoundation.CFStringRef, model corefoundation.CFStringRef, outDevice *MIDIDeviceRef) int32
var _mIDIDeviceCreateErr error

// TryMIDIDeviceCreate is like [MIDIDeviceCreate] but returns an error
// instead of panicking if MIDIDeviceCreate is unavailable at run time.
func TryMIDIDeviceCreate(owner MIDIDriverRef, name corefoundation.CFStringRef, manufacturer corefoundation.CFStringRef, model corefoundation.CFStringRef, outDevice *MIDIDeviceRef) (int32, error) {
	if _mIDIDeviceCreate == nil {
		return 0, symbolCallError("MIDIDeviceCreate", "10.0", _mIDIDeviceCreateErr)
	}
	return _mIDIDeviceCreate(owner, name, manufacturer, model, outDevice), nil
}

// MIDIDeviceCreate creates a new device object that corresponds to the available hardware.
//
// It panics if MIDIDeviceCreate is unavailable at run time;
// use [TryMIDIDeviceCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceCreate(_:_:_:_:_:)
func MIDIDeviceCreate(owner MIDIDriverRef, name corefoundation.CFStringRef, manufacturer corefoundation.CFStringRef, model corefoundation.CFStringRef, outDevice *MIDIDeviceRef) int32 {
	result, callErr := TryMIDIDeviceCreate(owner, name, manufacturer, model, outDevice)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceDispose func(device MIDIDeviceRef) int32
var _mIDIDeviceDisposeErr error

// TryMIDIDeviceDispose is like [MIDIDeviceDispose] but returns an error
// instead of panicking if MIDIDeviceDispose is unavailable at run time.
func TryMIDIDeviceDispose(device MIDIDeviceRef) (int32, error) {
	if _mIDIDeviceDispose == nil {
		return 0, symbolCallError("MIDIDeviceDispose", "10.3", _mIDIDeviceDisposeErr)
	}
	return _mIDIDeviceDispose(device), nil
}

// MIDIDeviceDispose disposes of a MIDI device.
//
// It panics if MIDIDeviceDispose is unavailable at run time;
// use [TryMIDIDeviceDispose] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceDispose(_:)
func MIDIDeviceDispose(device MIDIDeviceRef) int32 {
	result, callErr := TryMIDIDeviceDispose(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceGetEntity func(device MIDIDeviceRef, entityIndex0 uint) MIDIEntityRef
var _mIDIDeviceGetEntityErr error

// TryMIDIDeviceGetEntity is like [MIDIDeviceGetEntity] but returns an error
// instead of panicking if MIDIDeviceGetEntity is unavailable at run time.
func TryMIDIDeviceGetEntity(device MIDIDeviceRef, entityIndex0 uint) (MIDIEntityRef, error) {
	if _mIDIDeviceGetEntity == nil {
		return *new(MIDIEntityRef), symbolCallError("MIDIDeviceGetEntity", "10.0", _mIDIDeviceGetEntityErr)
	}
	return _mIDIDeviceGetEntity(device, entityIndex0), nil
}

// MIDIDeviceGetEntity returns the device’s entity at a specific index.
//
// It panics if MIDIDeviceGetEntity is unavailable at run time;
// use [TryMIDIDeviceGetEntity] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceGetEntity(_:_:)
func MIDIDeviceGetEntity(device MIDIDeviceRef, entityIndex0 uint) MIDIEntityRef {
	result, callErr := TryMIDIDeviceGetEntity(device, entityIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceGetNumberOfEntities func(device MIDIDeviceRef) uint
var _mIDIDeviceGetNumberOfEntitiesErr error

// TryMIDIDeviceGetNumberOfEntities is like [MIDIDeviceGetNumberOfEntities] but returns an error
// instead of panicking if MIDIDeviceGetNumberOfEntities is unavailable at run time.
func TryMIDIDeviceGetNumberOfEntities(device MIDIDeviceRef) (uint, error) {
	if _mIDIDeviceGetNumberOfEntities == nil {
		return 0, symbolCallError("MIDIDeviceGetNumberOfEntities", "10.0", _mIDIDeviceGetNumberOfEntitiesErr)
	}
	return _mIDIDeviceGetNumberOfEntities(device), nil
}

// MIDIDeviceGetNumberOfEntities returns the number of entities in a device.
//
// It panics if MIDIDeviceGetNumberOfEntities is unavailable at run time;
// use [TryMIDIDeviceGetNumberOfEntities] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceGetNumberOfEntities(_:)
func MIDIDeviceGetNumberOfEntities(device MIDIDeviceRef) uint {
	result, callErr := TryMIDIDeviceGetNumberOfEntities(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceListAddDevice func(devList MIDIDeviceListRef, dev MIDIDeviceRef) int32
var _mIDIDeviceListAddDeviceErr error

// TryMIDIDeviceListAddDevice is like [MIDIDeviceListAddDevice] but returns an error
// instead of panicking if MIDIDeviceListAddDevice is unavailable at run time.
func TryMIDIDeviceListAddDevice(devList MIDIDeviceListRef, dev MIDIDeviceRef) (int32, error) {
	if _mIDIDeviceListAddDevice == nil {
		return 0, symbolCallError("MIDIDeviceListAddDevice", "10.0", _mIDIDeviceListAddDeviceErr)
	}
	return _mIDIDeviceListAddDevice(devList, dev), nil
}

// MIDIDeviceListAddDevice adds the specified device to the device list.
//
// It panics if MIDIDeviceListAddDevice is unavailable at run time;
// use [TryMIDIDeviceListAddDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceListAddDevice(_:_:)
func MIDIDeviceListAddDevice(devList MIDIDeviceListRef, dev MIDIDeviceRef) int32 {
	result, callErr := TryMIDIDeviceListAddDevice(devList, dev)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceListDispose func(devList MIDIDeviceListRef) int32
var _mIDIDeviceListDisposeErr error

// TryMIDIDeviceListDispose is like [MIDIDeviceListDispose] but returns an error
// instead of panicking if MIDIDeviceListDispose is unavailable at run time.
func TryMIDIDeviceListDispose(devList MIDIDeviceListRef) (int32, error) {
	if _mIDIDeviceListDispose == nil {
		return 0, symbolCallError("MIDIDeviceListDispose", "10.1", _mIDIDeviceListDisposeErr)
	}
	return _mIDIDeviceListDispose(devList), nil
}

// MIDIDeviceListDispose disposes of a device list, but not its devices.
//
// It panics if MIDIDeviceListDispose is unavailable at run time;
// use [TryMIDIDeviceListDispose] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceListDispose(_:)
func MIDIDeviceListDispose(devList MIDIDeviceListRef) int32 {
	result, callErr := TryMIDIDeviceListDispose(devList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceListGetDevice func(devList MIDIDeviceListRef, index0 uint) MIDIDeviceRef
var _mIDIDeviceListGetDeviceErr error

// TryMIDIDeviceListGetDevice is like [MIDIDeviceListGetDevice] but returns an error
// instead of panicking if MIDIDeviceListGetDevice is unavailable at run time.
func TryMIDIDeviceListGetDevice(devList MIDIDeviceListRef, index0 uint) (MIDIDeviceRef, error) {
	if _mIDIDeviceListGetDevice == nil {
		return *new(MIDIDeviceRef), symbolCallError("MIDIDeviceListGetDevice", "10.0", _mIDIDeviceListGetDeviceErr)
	}
	return _mIDIDeviceListGetDevice(devList, index0), nil
}

// MIDIDeviceListGetDevice retrieves a MIDI device from a device list.
//
// It panics if MIDIDeviceListGetDevice is unavailable at run time;
// use [TryMIDIDeviceListGetDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceListGetDevice(_:_:)
func MIDIDeviceListGetDevice(devList MIDIDeviceListRef, index0 uint) MIDIDeviceRef {
	result, callErr := TryMIDIDeviceListGetDevice(devList, index0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceListGetNumberOfDevices func(devList MIDIDeviceListRef) uint
var _mIDIDeviceListGetNumberOfDevicesErr error

// TryMIDIDeviceListGetNumberOfDevices is like [MIDIDeviceListGetNumberOfDevices] but returns an error
// instead of panicking if MIDIDeviceListGetNumberOfDevices is unavailable at run time.
func TryMIDIDeviceListGetNumberOfDevices(devList MIDIDeviceListRef) (uint, error) {
	if _mIDIDeviceListGetNumberOfDevices == nil {
		return 0, symbolCallError("MIDIDeviceListGetNumberOfDevices", "10.0", _mIDIDeviceListGetNumberOfDevicesErr)
	}
	return _mIDIDeviceListGetNumberOfDevices(devList), nil
}

// MIDIDeviceListGetNumberOfDevices retrieves the number of devices in a device list.
//
// It panics if MIDIDeviceListGetNumberOfDevices is unavailable at run time;
// use [TryMIDIDeviceListGetNumberOfDevices] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceListGetNumberOfDevices(_:)
func MIDIDeviceListGetNumberOfDevices(devList MIDIDeviceListRef) uint {
	result, callErr := TryMIDIDeviceListGetNumberOfDevices(devList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceNewEntity func(device MIDIDeviceRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, embedded bool, numSourceEndpoints uint, numDestinationEndpoints uint, newEntity *MIDIEntityRef) int32
var _mIDIDeviceNewEntityErr error

// TryMIDIDeviceNewEntity is like [MIDIDeviceNewEntity] but returns an error
// instead of panicking if MIDIDeviceNewEntity is unavailable at run time.
func TryMIDIDeviceNewEntity(device MIDIDeviceRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, embedded bool, numSourceEndpoints uint, numDestinationEndpoints uint, newEntity *MIDIEntityRef) (int32, error) {
	if _mIDIDeviceNewEntity == nil {
		return 0, symbolCallError("MIDIDeviceNewEntity", "11.0", _mIDIDeviceNewEntityErr)
	}
	return _mIDIDeviceNewEntity(device, name, protocol_, embedded, numSourceEndpoints, numDestinationEndpoints, newEntity), nil
}

// MIDIDeviceNewEntity adds a new entity to a device.
//
// It panics if MIDIDeviceNewEntity is unavailable at run time;
// use [TryMIDIDeviceNewEntity] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceNewEntity(_:_:_:_:_:_:_:)
func MIDIDeviceNewEntity(device MIDIDeviceRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, embedded bool, numSourceEndpoints uint, numDestinationEndpoints uint, newEntity *MIDIEntityRef) int32 {
	result, callErr := TryMIDIDeviceNewEntity(device, name, protocol_, embedded, numSourceEndpoints, numDestinationEndpoints, newEntity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDeviceRemoveEntity func(device MIDIDeviceRef, entity MIDIEntityRef) int32
var _mIDIDeviceRemoveEntityErr error

// TryMIDIDeviceRemoveEntity is like [MIDIDeviceRemoveEntity] but returns an error
// instead of panicking if MIDIDeviceRemoveEntity is unavailable at run time.
func TryMIDIDeviceRemoveEntity(device MIDIDeviceRef, entity MIDIEntityRef) (int32, error) {
	if _mIDIDeviceRemoveEntity == nil {
		return 0, symbolCallError("MIDIDeviceRemoveEntity", "10.1", _mIDIDeviceRemoveEntityErr)
	}
	return _mIDIDeviceRemoveEntity(device, entity), nil
}

// MIDIDeviceRemoveEntity removes an entity from a device.
//
// It panics if MIDIDeviceRemoveEntity is unavailable at run time;
// use [TryMIDIDeviceRemoveEntity] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDeviceRemoveEntity(_:_:)
func MIDIDeviceRemoveEntity(device MIDIDeviceRef, entity MIDIEntityRef) int32 {
	result, callErr := TryMIDIDeviceRemoveEntity(device, entity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIDriverEnableMonitoring func(driver MIDIDriverRef, enabled bool) int32
var _mIDIDriverEnableMonitoringErr error

// TryMIDIDriverEnableMonitoring is like [MIDIDriverEnableMonitoring] but returns an error
// instead of panicking if MIDIDriverEnableMonitoring is unavailable at run time.
func TryMIDIDriverEnableMonitoring(driver MIDIDriverRef, enabled bool) (int32, error) {
	if _mIDIDriverEnableMonitoring == nil {
		return 0, symbolCallError("MIDIDriverEnableMonitoring", "10.1", _mIDIDriverEnableMonitoringErr)
	}
	return _mIDIDriverEnableMonitoring(driver, enabled), nil
}

// MIDIDriverEnableMonitoring enables monitoring of all outgoing MIDI packets.
//
// It panics if MIDIDriverEnableMonitoring is unavailable at run time;
// use [TryMIDIDriverEnableMonitoring] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIDriverEnableMonitoring(_:_:)
func MIDIDriverEnableMonitoring(driver MIDIDriverRef, enabled bool) int32 {
	result, callErr := TryMIDIDriverEnableMonitoring(driver, enabled)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEndpointDispose func(endpt MIDIEndpointRef) int32
var _mIDIEndpointDisposeErr error

// TryMIDIEndpointDispose is like [MIDIEndpointDispose] but returns an error
// instead of panicking if MIDIEndpointDispose is unavailable at run time.
func TryMIDIEndpointDispose(endpt MIDIEndpointRef) (int32, error) {
	if _mIDIEndpointDispose == nil {
		return 0, symbolCallError("MIDIEndpointDispose", "10.0", _mIDIEndpointDisposeErr)
	}
	return _mIDIEndpointDispose(endpt), nil
}

// MIDIEndpointDispose disposes of a virtual source or destination.
//
// It panics if MIDIEndpointDispose is unavailable at run time;
// use [TryMIDIEndpointDispose] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEndpointDispose(_:)
func MIDIEndpointDispose(endpt MIDIEndpointRef) int32 {
	result, callErr := TryMIDIEndpointDispose(endpt)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEndpointGetEntity func(inEndpoint MIDIEndpointRef, outEntity *MIDIEntityRef) int32
var _mIDIEndpointGetEntityErr error

// TryMIDIEndpointGetEntity is like [MIDIEndpointGetEntity] but returns an error
// instead of panicking if MIDIEndpointGetEntity is unavailable at run time.
func TryMIDIEndpointGetEntity(inEndpoint MIDIEndpointRef, outEntity *MIDIEntityRef) (int32, error) {
	if _mIDIEndpointGetEntity == nil {
		return 0, symbolCallError("MIDIEndpointGetEntity", "10.2", _mIDIEndpointGetEntityErr)
	}
	return _mIDIEndpointGetEntity(inEndpoint, outEntity), nil
}

// MIDIEndpointGetEntity returns an endpoint’s entity.
//
// It panics if MIDIEndpointGetEntity is unavailable at run time;
// use [TryMIDIEndpointGetEntity] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEndpointGetEntity(_:_:)
func MIDIEndpointGetEntity(inEndpoint MIDIEndpointRef, outEntity *MIDIEntityRef) int32 {
	result, callErr := TryMIDIEndpointGetEntity(inEndpoint, outEntity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEndpointGetRefCons func(endpt MIDIEndpointRef, ref1 unsafe.Pointer, ref2 unsafe.Pointer) int32
var _mIDIEndpointGetRefConsErr error

// TryMIDIEndpointGetRefCons is like [MIDIEndpointGetRefCons] but returns an error
// instead of panicking if MIDIEndpointGetRefCons is unavailable at run time.
func TryMIDIEndpointGetRefCons(endpt MIDIEndpointRef, ref1 unsafe.Pointer, ref2 unsafe.Pointer) (int32, error) {
	if _mIDIEndpointGetRefCons == nil {
		return 0, symbolCallError("MIDIEndpointGetRefCons", "10.0", _mIDIEndpointGetRefConsErr)
	}
	return _mIDIEndpointGetRefCons(endpt, ref1, ref2), nil
}

// MIDIEndpointGetRefCons returns contextual data assigned to an endpoint.
//
// It panics if MIDIEndpointGetRefCons is unavailable at run time;
// use [TryMIDIEndpointGetRefCons] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEndpointGetRefCons(_:_:_:)
func MIDIEndpointGetRefCons(endpt MIDIEndpointRef, ref1 unsafe.Pointer, ref2 unsafe.Pointer) int32 {
	result, callErr := TryMIDIEndpointGetRefCons(endpt, ref1, ref2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEndpointSetRefCons func(endpt MIDIEndpointRef, ref1 unsafe.Pointer, ref2 unsafe.Pointer) int32
var _mIDIEndpointSetRefConsErr error

// TryMIDIEndpointSetRefCons is like [MIDIEndpointSetRefCons] but returns an error
// instead of panicking if MIDIEndpointSetRefCons is unavailable at run time.
func TryMIDIEndpointSetRefCons(endpt MIDIEndpointRef, ref1 unsafe.Pointer, ref2 unsafe.Pointer) (int32, error) {
	if _mIDIEndpointSetRefCons == nil {
		return 0, symbolCallError("MIDIEndpointSetRefCons", "10.0", _mIDIEndpointSetRefConsErr)
	}
	return _mIDIEndpointSetRefCons(endpt, ref1, ref2), nil
}

// MIDIEndpointSetRefCons sets contextual data on an endpoint.
//
// It panics if MIDIEndpointSetRefCons is unavailable at run time;
// use [TryMIDIEndpointSetRefCons] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEndpointSetRefCons(_:_:_:)
func MIDIEndpointSetRefCons(endpt MIDIEndpointRef, ref1 unsafe.Pointer, ref2 unsafe.Pointer) int32 {
	result, callErr := TryMIDIEndpointSetRefCons(endpt, ref1, ref2)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEntityAddOrRemoveEndpoints func(entity MIDIEntityRef, numSourceEndpoints uint, numDestinationEndpoints uint) int32
var _mIDIEntityAddOrRemoveEndpointsErr error

// TryMIDIEntityAddOrRemoveEndpoints is like [MIDIEntityAddOrRemoveEndpoints] but returns an error
// instead of panicking if MIDIEntityAddOrRemoveEndpoints is unavailable at run time.
func TryMIDIEntityAddOrRemoveEndpoints(entity MIDIEntityRef, numSourceEndpoints uint, numDestinationEndpoints uint) (int32, error) {
	if _mIDIEntityAddOrRemoveEndpoints == nil {
		return 0, symbolCallError("MIDIEntityAddOrRemoveEndpoints", "10.2", _mIDIEntityAddOrRemoveEndpointsErr)
	}
	return _mIDIEntityAddOrRemoveEndpoints(entity, numSourceEndpoints, numDestinationEndpoints), nil
}

// MIDIEntityAddOrRemoveEndpoints adds or removes an entity’s endpoints.
//
// It panics if MIDIEntityAddOrRemoveEndpoints is unavailable at run time;
// use [TryMIDIEntityAddOrRemoveEndpoints] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEntityAddOrRemoveEndpoints(_:_:_:)
func MIDIEntityAddOrRemoveEndpoints(entity MIDIEntityRef, numSourceEndpoints uint, numDestinationEndpoints uint) int32 {
	result, callErr := TryMIDIEntityAddOrRemoveEndpoints(entity, numSourceEndpoints, numDestinationEndpoints)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEntityGetDestination func(entity MIDIEntityRef, destIndex0 uint) MIDIEndpointRef
var _mIDIEntityGetDestinationErr error

// TryMIDIEntityGetDestination is like [MIDIEntityGetDestination] but returns an error
// instead of panicking if MIDIEntityGetDestination is unavailable at run time.
func TryMIDIEntityGetDestination(entity MIDIEntityRef, destIndex0 uint) (MIDIEndpointRef, error) {
	if _mIDIEntityGetDestination == nil {
		return *new(MIDIEndpointRef), symbolCallError("MIDIEntityGetDestination", "10.0", _mIDIEntityGetDestinationErr)
	}
	return _mIDIEntityGetDestination(entity, destIndex0), nil
}

// MIDIEntityGetDestination returns one of an entity’s destinations.
//
// It panics if MIDIEntityGetDestination is unavailable at run time;
// use [TryMIDIEntityGetDestination] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEntityGetDestination(_:_:)
func MIDIEntityGetDestination(entity MIDIEntityRef, destIndex0 uint) MIDIEndpointRef {
	result, callErr := TryMIDIEntityGetDestination(entity, destIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEntityGetDevice func(inEntity MIDIEntityRef, outDevice *MIDIDeviceRef) int32
var _mIDIEntityGetDeviceErr error

// TryMIDIEntityGetDevice is like [MIDIEntityGetDevice] but returns an error
// instead of panicking if MIDIEntityGetDevice is unavailable at run time.
func TryMIDIEntityGetDevice(inEntity MIDIEntityRef, outDevice *MIDIDeviceRef) (int32, error) {
	if _mIDIEntityGetDevice == nil {
		return 0, symbolCallError("MIDIEntityGetDevice", "10.2", _mIDIEntityGetDeviceErr)
	}
	return _mIDIEntityGetDevice(inEntity, outDevice), nil
}

// MIDIEntityGetDevice returns an entity’s device.
//
// It panics if MIDIEntityGetDevice is unavailable at run time;
// use [TryMIDIEntityGetDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEntityGetDevice(_:_:)
func MIDIEntityGetDevice(inEntity MIDIEntityRef, outDevice *MIDIDeviceRef) int32 {
	result, callErr := TryMIDIEntityGetDevice(inEntity, outDevice)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEntityGetNumberOfDestinations func(entity MIDIEntityRef) uint
var _mIDIEntityGetNumberOfDestinationsErr error

// TryMIDIEntityGetNumberOfDestinations is like [MIDIEntityGetNumberOfDestinations] but returns an error
// instead of panicking if MIDIEntityGetNumberOfDestinations is unavailable at run time.
func TryMIDIEntityGetNumberOfDestinations(entity MIDIEntityRef) (uint, error) {
	if _mIDIEntityGetNumberOfDestinations == nil {
		return 0, symbolCallError("MIDIEntityGetNumberOfDestinations", "10.0", _mIDIEntityGetNumberOfDestinationsErr)
	}
	return _mIDIEntityGetNumberOfDestinations(entity), nil
}

// MIDIEntityGetNumberOfDestinations returns the number of destinations in an entity.
//
// It panics if MIDIEntityGetNumberOfDestinations is unavailable at run time;
// use [TryMIDIEntityGetNumberOfDestinations] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEntityGetNumberOfDestinations(_:)
func MIDIEntityGetNumberOfDestinations(entity MIDIEntityRef) uint {
	result, callErr := TryMIDIEntityGetNumberOfDestinations(entity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEntityGetNumberOfSources func(entity MIDIEntityRef) uint
var _mIDIEntityGetNumberOfSourcesErr error

// TryMIDIEntityGetNumberOfSources is like [MIDIEntityGetNumberOfSources] but returns an error
// instead of panicking if MIDIEntityGetNumberOfSources is unavailable at run time.
func TryMIDIEntityGetNumberOfSources(entity MIDIEntityRef) (uint, error) {
	if _mIDIEntityGetNumberOfSources == nil {
		return 0, symbolCallError("MIDIEntityGetNumberOfSources", "10.0", _mIDIEntityGetNumberOfSourcesErr)
	}
	return _mIDIEntityGetNumberOfSources(entity), nil
}

// MIDIEntityGetNumberOfSources returns the number of sources in an entity.
//
// It panics if MIDIEntityGetNumberOfSources is unavailable at run time;
// use [TryMIDIEntityGetNumberOfSources] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEntityGetNumberOfSources(_:)
func MIDIEntityGetNumberOfSources(entity MIDIEntityRef) uint {
	result, callErr := TryMIDIEntityGetNumberOfSources(entity)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEntityGetSource func(entity MIDIEntityRef, sourceIndex0 uint) MIDIEndpointRef
var _mIDIEntityGetSourceErr error

// TryMIDIEntityGetSource is like [MIDIEntityGetSource] but returns an error
// instead of panicking if MIDIEntityGetSource is unavailable at run time.
func TryMIDIEntityGetSource(entity MIDIEntityRef, sourceIndex0 uint) (MIDIEndpointRef, error) {
	if _mIDIEntityGetSource == nil {
		return *new(MIDIEndpointRef), symbolCallError("MIDIEntityGetSource", "10.0", _mIDIEntityGetSourceErr)
	}
	return _mIDIEntityGetSource(entity, sourceIndex0), nil
}

// MIDIEntityGetSource returns one of an entity’s sources.
//
// It panics if MIDIEntityGetSource is unavailable at run time;
// use [TryMIDIEntityGetSource] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEntityGetSource(_:_:)
func MIDIEntityGetSource(entity MIDIEntityRef, sourceIndex0 uint) MIDIEndpointRef {
	result, callErr := TryMIDIEntityGetSource(entity, sourceIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEventListAdd func(evtlist *MIDIEventList, listSize uint, curPacket *MIDIEventPacket, time MIDITimeStamp, wordCount uint, words *uint32) *MIDIEventPacket
var _mIDIEventListAddErr error

// TryMIDIEventListAdd is like [MIDIEventListAdd] but returns an error
// instead of panicking if MIDIEventListAdd is unavailable at run time.
func TryMIDIEventListAdd(evtlist *MIDIEventList, listSize uint, curPacket *MIDIEventPacket, time MIDITimeStamp, wordCount uint, words *uint32) (*MIDIEventPacket, error) {
	if _mIDIEventListAdd == nil {
		return nil, symbolCallError("MIDIEventListAdd", "11.0", _mIDIEventListAddErr)
	}
	return _mIDIEventListAdd(evtlist, listSize, curPacket, time, wordCount, words), nil
}

// MIDIEventListAdd adds an event to an event list.
//
// It panics if MIDIEventListAdd is unavailable at run time;
// use [TryMIDIEventListAdd] to get an error instead.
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
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEventListForEachEvent(_:_:_:)
func MIDIEventListForEachEvent(evtlist *MIDIEventList, visitor MIDIEventVisitor, visitorContext unsafe.Pointer) {
	if callErr := TryMIDIEventListForEachEvent(evtlist, visitor, visitorContext); callErr != nil {
		panic(callErr)
	}
}

var _mIDIEventListInit func(evtlist *MIDIEventList, protocol_ MIDIProtocolID) *MIDIEventPacket
var _mIDIEventListInitErr error

// TryMIDIEventListInit is like [MIDIEventListInit] but returns an error
// instead of panicking if MIDIEventListInit is unavailable at run time.
func TryMIDIEventListInit(evtlist *MIDIEventList, protocol_ MIDIProtocolID) (*MIDIEventPacket, error) {
	if _mIDIEventListInit == nil {
		return nil, symbolCallError("MIDIEventListInit", "11.0", _mIDIEventListInitErr)
	}
	return _mIDIEventListInit(evtlist, protocol_), nil
}

// MIDIEventListInit initializes an event list.
//
// It panics if MIDIEventListInit is unavailable at run time;
// use [TryMIDIEventListInit] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEventListInit(_:_:)
func MIDIEventListInit(evtlist *MIDIEventList, protocol_ MIDIProtocolID) *MIDIEventPacket {
	result, callErr := TryMIDIEventListInit(evtlist, protocol_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIEventPacketSysexBytesForGroup func(pkt *MIDIEventPacket, groupIndex uint8, outData *corefoundation.CFDataRef) int32
var _mIDIEventPacketSysexBytesForGroupErr error

// TryMIDIEventPacketSysexBytesForGroup is like [MIDIEventPacketSysexBytesForGroup] but returns an error
// instead of panicking if MIDIEventPacketSysexBytesForGroup is unavailable at run time.
func TryMIDIEventPacketSysexBytesForGroup(pkt *MIDIEventPacket, groupIndex uint8, outData *corefoundation.CFDataRef) (int32, error) {
	if _mIDIEventPacketSysexBytesForGroup == nil {
		return 0, symbolCallError("MIDIEventPacketSysexBytesForGroup", "14.0", _mIDIEventPacketSysexBytesForGroupErr)
	}
	return _mIDIEventPacketSysexBytesForGroup(pkt, groupIndex, outData), nil
}

// MIDIEventPacketSysexBytesForGroup gets MIDI 1.0 system-exclusive (SysEx) bytes on the indicated group.
//
// It panics if MIDIEventPacketSysexBytesForGroup is unavailable at run time;
// use [TryMIDIEventPacketSysexBytesForGroup] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIEventPacketSysexBytesForGroup(_:_:_:)
func MIDIEventPacketSysexBytesForGroup(pkt *MIDIEventPacket, groupIndex uint8, outData *corefoundation.CFDataRef) int32 {
	result, callErr := TryMIDIEventPacketSysexBytesForGroup(pkt, groupIndex, outData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIExternalDeviceCreate func(name corefoundation.CFStringRef, manufacturer corefoundation.CFStringRef, model corefoundation.CFStringRef, outDevice *MIDIDeviceRef) int32
var _mIDIExternalDeviceCreateErr error

// TryMIDIExternalDeviceCreate is like [MIDIExternalDeviceCreate] but returns an error
// instead of panicking if MIDIExternalDeviceCreate is unavailable at run time.
func TryMIDIExternalDeviceCreate(name corefoundation.CFStringRef, manufacturer corefoundation.CFStringRef, model corefoundation.CFStringRef, outDevice *MIDIDeviceRef) (int32, error) {
	if _mIDIExternalDeviceCreate == nil {
		return 0, symbolCallError("MIDIExternalDeviceCreate", "10.1", _mIDIExternalDeviceCreateErr)
	}
	return _mIDIExternalDeviceCreate(name, manufacturer, model, outDevice), nil
}

// MIDIExternalDeviceCreate creates an external MIDI device.
//
// It panics if MIDIExternalDeviceCreate is unavailable at run time;
// use [TryMIDIExternalDeviceCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIExternalDeviceCreate(_:_:_:_:)
func MIDIExternalDeviceCreate(name corefoundation.CFStringRef, manufacturer corefoundation.CFStringRef, model corefoundation.CFStringRef, outDevice *MIDIDeviceRef) int32 {
	result, callErr := TryMIDIExternalDeviceCreate(name, manufacturer, model, outDevice)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIFlushOutput func(dest MIDIEndpointRef) int32
var _mIDIFlushOutputErr error

// TryMIDIFlushOutput is like [MIDIFlushOutput] but returns an error
// instead of panicking if MIDIFlushOutput is unavailable at run time.
func TryMIDIFlushOutput(dest MIDIEndpointRef) (int32, error) {
	if _mIDIFlushOutput == nil {
		return 0, symbolCallError("MIDIFlushOutput", "10.1", _mIDIFlushOutputErr)
	}
	return _mIDIFlushOutput(dest), nil
}

// MIDIFlushOutput cancels all pending events that were previously scheduled to send.
//
// It panics if MIDIFlushOutput is unavailable at run time;
// use [TryMIDIFlushOutput] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIFlushOutput(_:)
func MIDIFlushOutput(dest MIDIEndpointRef) int32 {
	result, callErr := TryMIDIFlushOutput(dest)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetDestination func(destIndex0 uint) MIDIEndpointRef
var _mIDIGetDestinationErr error

// TryMIDIGetDestination is like [MIDIGetDestination] but returns an error
// instead of panicking if MIDIGetDestination is unavailable at run time.
func TryMIDIGetDestination(destIndex0 uint) (MIDIEndpointRef, error) {
	if _mIDIGetDestination == nil {
		return *new(MIDIEndpointRef), symbolCallError("MIDIGetDestination", "10.0", _mIDIGetDestinationErr)
	}
	return _mIDIGetDestination(destIndex0), nil
}

// MIDIGetDestination returns a destination in the system.
//
// It panics if MIDIGetDestination is unavailable at run time;
// use [TryMIDIGetDestination] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetDestination(_:)
func MIDIGetDestination(destIndex0 uint) MIDIEndpointRef {
	result, callErr := TryMIDIGetDestination(destIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetDevice func(deviceIndex0 uint) MIDIDeviceRef
var _mIDIGetDeviceErr error

// TryMIDIGetDevice is like [MIDIGetDevice] but returns an error
// instead of panicking if MIDIGetDevice is unavailable at run time.
func TryMIDIGetDevice(deviceIndex0 uint) (MIDIDeviceRef, error) {
	if _mIDIGetDevice == nil {
		return *new(MIDIDeviceRef), symbolCallError("MIDIGetDevice", "10.0", _mIDIGetDeviceErr)
	}
	return _mIDIGetDevice(deviceIndex0), nil
}

// MIDIGetDevice returns a device from the system.
//
// It panics if MIDIGetDevice is unavailable at run time;
// use [TryMIDIGetDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetDevice(_:)
func MIDIGetDevice(deviceIndex0 uint) MIDIDeviceRef {
	result, callErr := TryMIDIGetDevice(deviceIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetDriverDeviceList func(driver MIDIDriverRef) MIDIDeviceListRef
var _mIDIGetDriverDeviceListErr error

// TryMIDIGetDriverDeviceList is like [MIDIGetDriverDeviceList] but returns an error
// instead of panicking if MIDIGetDriverDeviceList is unavailable at run time.
func TryMIDIGetDriverDeviceList(driver MIDIDriverRef) (MIDIDeviceListRef, error) {
	if _mIDIGetDriverDeviceList == nil {
		return *new(MIDIDeviceListRef), symbolCallError("MIDIGetDriverDeviceList", "10.1", _mIDIGetDriverDeviceListErr)
	}
	return _mIDIGetDriverDeviceList(driver), nil
}

// MIDIGetDriverDeviceList returns the list of driver-created devices in the current MIDI setup.
//
// It panics if MIDIGetDriverDeviceList is unavailable at run time;
// use [TryMIDIGetDriverDeviceList] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetDriverDeviceList(_:)
func MIDIGetDriverDeviceList(driver MIDIDriverRef) MIDIDeviceListRef {
	result, callErr := TryMIDIGetDriverDeviceList(driver)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetDriverIORunLoop func() corefoundation.CFRunLoopRef
var _mIDIGetDriverIORunLoopErr error

// TryMIDIGetDriverIORunLoop is like [MIDIGetDriverIORunLoop] but returns an error
// instead of panicking if MIDIGetDriverIORunLoop is unavailable at run time.
func TryMIDIGetDriverIORunLoop() (corefoundation.CFRunLoopRef, error) {
	if _mIDIGetDriverIORunLoop == nil {
		return *new(corefoundation.CFRunLoopRef), symbolCallError("MIDIGetDriverIORunLoop", "10.0", _mIDIGetDriverIORunLoopErr)
	}
	return _mIDIGetDriverIORunLoop(), nil
}

// MIDIGetDriverIORunLoop returns the server’s driver I/O thread.
//
// It panics if MIDIGetDriverIORunLoop is unavailable at run time;
// use [TryMIDIGetDriverIORunLoop] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetDriverIORunLoop()
func MIDIGetDriverIORunLoop() corefoundation.CFRunLoopRef {
	result, callErr := TryMIDIGetDriverIORunLoop()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetExternalDevice func(deviceIndex0 uint) MIDIDeviceRef
var _mIDIGetExternalDeviceErr error

// TryMIDIGetExternalDevice is like [MIDIGetExternalDevice] but returns an error
// instead of panicking if MIDIGetExternalDevice is unavailable at run time.
func TryMIDIGetExternalDevice(deviceIndex0 uint) (MIDIDeviceRef, error) {
	if _mIDIGetExternalDevice == nil {
		return *new(MIDIDeviceRef), symbolCallError("MIDIGetExternalDevice", "10.1", _mIDIGetExternalDeviceErr)
	}
	return _mIDIGetExternalDevice(deviceIndex0), nil
}

// MIDIGetExternalDevice returns one of the external devices in the system.
//
// It panics if MIDIGetExternalDevice is unavailable at run time;
// use [TryMIDIGetExternalDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetExternalDevice(_:)
func MIDIGetExternalDevice(deviceIndex0 uint) MIDIDeviceRef {
	result, callErr := TryMIDIGetExternalDevice(deviceIndex0)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetNumberOfDestinations func() uint
var _mIDIGetNumberOfDestinationsErr error

// TryMIDIGetNumberOfDestinations is like [MIDIGetNumberOfDestinations] but returns an error
// instead of panicking if MIDIGetNumberOfDestinations is unavailable at run time.
func TryMIDIGetNumberOfDestinations() (uint, error) {
	if _mIDIGetNumberOfDestinations == nil {
		return 0, symbolCallError("MIDIGetNumberOfDestinations", "10.0", _mIDIGetNumberOfDestinationsErr)
	}
	return _mIDIGetNumberOfDestinations(), nil
}

// MIDIGetNumberOfDestinations returns the number of destinations in the system.
//
// It panics if MIDIGetNumberOfDestinations is unavailable at run time;
// use [TryMIDIGetNumberOfDestinations] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetNumberOfDestinations()
func MIDIGetNumberOfDestinations() uint {
	result, callErr := TryMIDIGetNumberOfDestinations()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetNumberOfDevices func() uint
var _mIDIGetNumberOfDevicesErr error

// TryMIDIGetNumberOfDevices is like [MIDIGetNumberOfDevices] but returns an error
// instead of panicking if MIDIGetNumberOfDevices is unavailable at run time.
func TryMIDIGetNumberOfDevices() (uint, error) {
	if _mIDIGetNumberOfDevices == nil {
		return 0, symbolCallError("MIDIGetNumberOfDevices", "10.0", _mIDIGetNumberOfDevicesErr)
	}
	return _mIDIGetNumberOfDevices(), nil
}

// MIDIGetNumberOfDevices returns the number of devices in the system.
//
// It panics if MIDIGetNumberOfDevices is unavailable at run time;
// use [TryMIDIGetNumberOfDevices] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetNumberOfDevices()
func MIDIGetNumberOfDevices() uint {
	result, callErr := TryMIDIGetNumberOfDevices()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetNumberOfExternalDevices func() uint
var _mIDIGetNumberOfExternalDevicesErr error

// TryMIDIGetNumberOfExternalDevices is like [MIDIGetNumberOfExternalDevices] but returns an error
// instead of panicking if MIDIGetNumberOfExternalDevices is unavailable at run time.
func TryMIDIGetNumberOfExternalDevices() (uint, error) {
	if _mIDIGetNumberOfExternalDevices == nil {
		return 0, symbolCallError("MIDIGetNumberOfExternalDevices", "10.1", _mIDIGetNumberOfExternalDevicesErr)
	}
	return _mIDIGetNumberOfExternalDevices(), nil
}

// MIDIGetNumberOfExternalDevices returns the number of external MIDI devices in the system.
//
// It panics if MIDIGetNumberOfExternalDevices is unavailable at run time;
// use [TryMIDIGetNumberOfExternalDevices] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetNumberOfExternalDevices()
func MIDIGetNumberOfExternalDevices() uint {
	result, callErr := TryMIDIGetNumberOfExternalDevices()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetNumberOfSources func() uint
var _mIDIGetNumberOfSourcesErr error

// TryMIDIGetNumberOfSources is like [MIDIGetNumberOfSources] but returns an error
// instead of panicking if MIDIGetNumberOfSources is unavailable at run time.
func TryMIDIGetNumberOfSources() (uint, error) {
	if _mIDIGetNumberOfSources == nil {
		return 0, symbolCallError("MIDIGetNumberOfSources", "10.0", _mIDIGetNumberOfSourcesErr)
	}
	return _mIDIGetNumberOfSources(), nil
}

// MIDIGetNumberOfSources returns the number of sources in the system.
//
// It panics if MIDIGetNumberOfSources is unavailable at run time;
// use [TryMIDIGetNumberOfSources] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIGetNumberOfSources()
func MIDIGetNumberOfSources() uint {
	result, callErr := TryMIDIGetNumberOfSources()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIGetSerialPortDrivers func(outDriverNames *corefoundation.CFArrayRef) int32
var _mIDIGetSerialPortDriversErr error

// TryMIDIGetSerialPortDrivers is like [MIDIGetSerialPortDrivers] but returns an error
// instead of panicking if MIDIGetSerialPortDrivers is unavailable at run time.
func TryMIDIGetSerialPortDrivers(outDriverNames *corefoundation.CFArrayRef) (int32, error) {
	if _mIDIGetSerialPortDrivers == nil {
		return 0, symbolCallError("MIDIGetSerialPortDrivers", "10.1", _mIDIGetSerialPortDriversErr)
	}
	return _mIDIGetSerialPortDrivers(outDriverNames), nil
}

// MIDIGetSerialPortDrivers returns a list of installed MIDI drivers for serial port MIDI devices.
//
// It panics if MIDIGetSerialPortDrivers is unavailable at run time;
// use [TryMIDIGetSerialPortDrivers] to get an error instead.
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

var _mIDIGetSerialPortOwner func(portName corefoundation.CFStringRef, outDriverName *corefoundation.CFStringRef) int32
var _mIDIGetSerialPortOwnerErr error

// TryMIDIGetSerialPortOwner is like [MIDIGetSerialPortOwner] but returns an error
// instead of panicking if MIDIGetSerialPortOwner is unavailable at run time.
func TryMIDIGetSerialPortOwner(portName corefoundation.CFStringRef, outDriverName *corefoundation.CFStringRef) (int32, error) {
	if _mIDIGetSerialPortOwner == nil {
		return 0, symbolCallError("MIDIGetSerialPortOwner", "10.1", _mIDIGetSerialPortOwnerErr)
	}
	return _mIDIGetSerialPortOwner(portName, outDriverName), nil
}

// MIDIGetSerialPortOwner returns the MIDI driver that owns a serial port.
//
// It panics if MIDIGetSerialPortOwner is unavailable at run time;
// use [TryMIDIGetSerialPortOwner] to get an error instead.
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

var _mIDIGetSource func(sourceIndex0 uint) MIDIEndpointRef
var _mIDIGetSourceErr error

// TryMIDIGetSource is like [MIDIGetSource] but returns an error
// instead of panicking if MIDIGetSource is unavailable at run time.
func TryMIDIGetSource(sourceIndex0 uint) (MIDIEndpointRef, error) {
	if _mIDIGetSource == nil {
		return *new(MIDIEndpointRef), symbolCallError("MIDIGetSource", "10.0", _mIDIGetSourceErr)
	}
	return _mIDIGetSource(sourceIndex0), nil
}

// MIDIGetSource returns a source in the system.
//
// It panics if MIDIGetSource is unavailable at run time;
// use [TryMIDIGetSource] to get an error instead.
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
	_block0 := unsafe.Pointer(_block0Value)
	return _mIDIInputPortCreateWithBlock(client, portName, outPort, _block0), nil
}

// MIDIInputPortCreateWithBlock creates an input port through which the client may receive incoming MIDI messages from any MIDI source.
//
// It panics if MIDIInputPortCreateWithBlock is unavailable at run time;
// use [TryMIDIInputPortCreateWithBlock] to get an error instead.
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
	_block0 := unsafe.Pointer(_block0Value)
	return _mIDIInputPortCreateWithProtocol(client, portName, protocol_, outPort, _block0), nil
}

// MIDIInputPortCreateWithProtocol creates an input port through which the client may receive incoming MIDI messages from any MIDI source.
//
// It panics if MIDIInputPortCreateWithProtocol is unavailable at run time;
// use [TryMIDIInputPortCreateWithProtocol] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIInputPortCreateWithProtocol(_:_:_:_:_:)
func MIDIInputPortCreateWithProtocol(client MIDIClientRef, portName corefoundation.CFStringRef, protocol_ MIDIProtocolID, outPort *MIDIPortRef, receiveBlock MIDIReceiveBlock) int32 {
	result, callErr := TryMIDIInputPortCreateWithProtocol(client, portName, protocol_, outPort, receiveBlock)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectFindByUniqueID func(inUniqueID MIDIUniqueID, outObject *MIDIObjectRef, outObjectType *MIDIObjectType) int32
var _mIDIObjectFindByUniqueIDErr error

// TryMIDIObjectFindByUniqueID is like [MIDIObjectFindByUniqueID] but returns an error
// instead of panicking if MIDIObjectFindByUniqueID is unavailable at run time.
func TryMIDIObjectFindByUniqueID(inUniqueID MIDIUniqueID, outObject *MIDIObjectRef, outObjectType *MIDIObjectType) (int32, error) {
	if _mIDIObjectFindByUniqueID == nil {
		return 0, symbolCallError("MIDIObjectFindByUniqueID", "10.2", _mIDIObjectFindByUniqueIDErr)
	}
	return _mIDIObjectFindByUniqueID(inUniqueID, outObject, outObjectType), nil
}

// MIDIObjectFindByUniqueID locates a device, entity, or endpoint by its unique identifier.
//
// It panics if MIDIObjectFindByUniqueID is unavailable at run time;
// use [TryMIDIObjectFindByUniqueID] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectFindByUniqueID(_:_:_:)
func MIDIObjectFindByUniqueID(inUniqueID MIDIUniqueID, outObject *MIDIObjectRef, outObjectType *MIDIObjectType) int32 {
	result, callErr := TryMIDIObjectFindByUniqueID(inUniqueID, outObject, outObjectType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectGetDataProperty func(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outData *corefoundation.CFDataRef) int32
var _mIDIObjectGetDataPropertyErr error

// TryMIDIObjectGetDataProperty is like [MIDIObjectGetDataProperty] but returns an error
// instead of panicking if MIDIObjectGetDataProperty is unavailable at run time.
func TryMIDIObjectGetDataProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outData *corefoundation.CFDataRef) (int32, error) {
	if _mIDIObjectGetDataProperty == nil {
		return 0, symbolCallError("MIDIObjectGetDataProperty", "10.0", _mIDIObjectGetDataPropertyErr)
	}
	return _mIDIObjectGetDataProperty(obj, propertyID, outData), nil
}

// MIDIObjectGetDataProperty gets an object’s data-type property.
//
// It panics if MIDIObjectGetDataProperty is unavailable at run time;
// use [TryMIDIObjectGetDataProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectGetDataProperty(_:_:_:)
func MIDIObjectGetDataProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outData *corefoundation.CFDataRef) int32 {
	result, callErr := TryMIDIObjectGetDataProperty(obj, propertyID, outData)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectGetDictionaryProperty func(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outDict *corefoundation.CFDictionaryRef) int32
var _mIDIObjectGetDictionaryPropertyErr error

// TryMIDIObjectGetDictionaryProperty is like [MIDIObjectGetDictionaryProperty] but returns an error
// instead of panicking if MIDIObjectGetDictionaryProperty is unavailable at run time.
func TryMIDIObjectGetDictionaryProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outDict *corefoundation.CFDictionaryRef) (int32, error) {
	if _mIDIObjectGetDictionaryProperty == nil {
		return 0, symbolCallError("MIDIObjectGetDictionaryProperty", "10.2", _mIDIObjectGetDictionaryPropertyErr)
	}
	return _mIDIObjectGetDictionaryProperty(obj, propertyID, outDict), nil
}

// MIDIObjectGetDictionaryProperty gets an object’s dictionary-type property.
//
// It panics if MIDIObjectGetDictionaryProperty is unavailable at run time;
// use [TryMIDIObjectGetDictionaryProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectGetDictionaryProperty(_:_:_:)
func MIDIObjectGetDictionaryProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outDict *corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryMIDIObjectGetDictionaryProperty(obj, propertyID, outDict)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectGetIntegerProperty func(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outValue *int32) int32
var _mIDIObjectGetIntegerPropertyErr error

// TryMIDIObjectGetIntegerProperty is like [MIDIObjectGetIntegerProperty] but returns an error
// instead of panicking if MIDIObjectGetIntegerProperty is unavailable at run time.
func TryMIDIObjectGetIntegerProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outValue *int32) (int32, error) {
	if _mIDIObjectGetIntegerProperty == nil {
		return 0, symbolCallError("MIDIObjectGetIntegerProperty", "10.0", _mIDIObjectGetIntegerPropertyErr)
	}
	return _mIDIObjectGetIntegerProperty(obj, propertyID, outValue), nil
}

// MIDIObjectGetIntegerProperty gets an object’s integer-type property.
//
// It panics if MIDIObjectGetIntegerProperty is unavailable at run time;
// use [TryMIDIObjectGetIntegerProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectGetIntegerProperty(_:_:_:)
func MIDIObjectGetIntegerProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, outValue *int32) int32 {
	result, callErr := TryMIDIObjectGetIntegerProperty(obj, propertyID, outValue)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectGetProperties func(obj MIDIObjectRef, outProperties *corefoundation.CFPropertyListRef, deep bool) int32
var _mIDIObjectGetPropertiesErr error

// TryMIDIObjectGetProperties is like [MIDIObjectGetProperties] but returns an error
// instead of panicking if MIDIObjectGetProperties is unavailable at run time.
func TryMIDIObjectGetProperties(obj MIDIObjectRef, outProperties *corefoundation.CFPropertyListRef, deep bool) (int32, error) {
	if _mIDIObjectGetProperties == nil {
		return 0, symbolCallError("MIDIObjectGetProperties", "10.1", _mIDIObjectGetPropertiesErr)
	}
	return _mIDIObjectGetProperties(obj, outProperties, deep), nil
}

// MIDIObjectGetProperties returns all properties of an object.
//
// It panics if MIDIObjectGetProperties is unavailable at run time;
// use [TryMIDIObjectGetProperties] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectGetProperties(_:_:_:)
func MIDIObjectGetProperties(obj MIDIObjectRef, outProperties *corefoundation.CFPropertyListRef, deep bool) int32 {
	result, callErr := TryMIDIObjectGetProperties(obj, outProperties, deep)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectGetStringProperty func(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, str *corefoundation.CFStringRef) int32
var _mIDIObjectGetStringPropertyErr error

// TryMIDIObjectGetStringProperty is like [MIDIObjectGetStringProperty] but returns an error
// instead of panicking if MIDIObjectGetStringProperty is unavailable at run time.
func TryMIDIObjectGetStringProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, str *corefoundation.CFStringRef) (int32, error) {
	if _mIDIObjectGetStringProperty == nil {
		return 0, symbolCallError("MIDIObjectGetStringProperty", "10.0", _mIDIObjectGetStringPropertyErr)
	}
	return _mIDIObjectGetStringProperty(obj, propertyID, str), nil
}

// MIDIObjectGetStringProperty gets an object’s string-type property.
//
// It panics if MIDIObjectGetStringProperty is unavailable at run time;
// use [TryMIDIObjectGetStringProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectGetStringProperty(_:_:_:)
func MIDIObjectGetStringProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, str *corefoundation.CFStringRef) int32 {
	result, callErr := TryMIDIObjectGetStringProperty(obj, propertyID, str)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectRemoveProperty func(obj MIDIObjectRef, propertyID corefoundation.CFStringRef) int32
var _mIDIObjectRemovePropertyErr error

// TryMIDIObjectRemoveProperty is like [MIDIObjectRemoveProperty] but returns an error
// instead of panicking if MIDIObjectRemoveProperty is unavailable at run time.
func TryMIDIObjectRemoveProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef) (int32, error) {
	if _mIDIObjectRemoveProperty == nil {
		return 0, symbolCallError("MIDIObjectRemoveProperty", "10.2", _mIDIObjectRemovePropertyErr)
	}
	return _mIDIObjectRemoveProperty(obj, propertyID), nil
}

// MIDIObjectRemoveProperty removes an object’s property.
//
// It panics if MIDIObjectRemoveProperty is unavailable at run time;
// use [TryMIDIObjectRemoveProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectRemoveProperty(_:_:)
func MIDIObjectRemoveProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef) int32 {
	result, callErr := TryMIDIObjectRemoveProperty(obj, propertyID)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectSetDataProperty func(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, data corefoundation.CFDataRef) int32
var _mIDIObjectSetDataPropertyErr error

// TryMIDIObjectSetDataProperty is like [MIDIObjectSetDataProperty] but returns an error
// instead of panicking if MIDIObjectSetDataProperty is unavailable at run time.
func TryMIDIObjectSetDataProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, data corefoundation.CFDataRef) (int32, error) {
	if _mIDIObjectSetDataProperty == nil {
		return 0, symbolCallError("MIDIObjectSetDataProperty", "10.0", _mIDIObjectSetDataPropertyErr)
	}
	return _mIDIObjectSetDataProperty(obj, propertyID, data), nil
}

// MIDIObjectSetDataProperty sets an object’s data-type property.
//
// It panics if MIDIObjectSetDataProperty is unavailable at run time;
// use [TryMIDIObjectSetDataProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectSetDataProperty(_:_:_:)
func MIDIObjectSetDataProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, data corefoundation.CFDataRef) int32 {
	result, callErr := TryMIDIObjectSetDataProperty(obj, propertyID, data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectSetDictionaryProperty func(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, dict corefoundation.CFDictionaryRef) int32
var _mIDIObjectSetDictionaryPropertyErr error

// TryMIDIObjectSetDictionaryProperty is like [MIDIObjectSetDictionaryProperty] but returns an error
// instead of panicking if MIDIObjectSetDictionaryProperty is unavailable at run time.
func TryMIDIObjectSetDictionaryProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, dict corefoundation.CFDictionaryRef) (int32, error) {
	if _mIDIObjectSetDictionaryProperty == nil {
		return 0, symbolCallError("MIDIObjectSetDictionaryProperty", "10.2", _mIDIObjectSetDictionaryPropertyErr)
	}
	return _mIDIObjectSetDictionaryProperty(obj, propertyID, dict), nil
}

// MIDIObjectSetDictionaryProperty sets an object’s dictionary-type property.
//
// It panics if MIDIObjectSetDictionaryProperty is unavailable at run time;
// use [TryMIDIObjectSetDictionaryProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectSetDictionaryProperty(_:_:_:)
func MIDIObjectSetDictionaryProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, dict corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryMIDIObjectSetDictionaryProperty(obj, propertyID, dict)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectSetIntegerProperty func(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, value int32) int32
var _mIDIObjectSetIntegerPropertyErr error

// TryMIDIObjectSetIntegerProperty is like [MIDIObjectSetIntegerProperty] but returns an error
// instead of panicking if MIDIObjectSetIntegerProperty is unavailable at run time.
func TryMIDIObjectSetIntegerProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, value int32) (int32, error) {
	if _mIDIObjectSetIntegerProperty == nil {
		return 0, symbolCallError("MIDIObjectSetIntegerProperty", "10.0", _mIDIObjectSetIntegerPropertyErr)
	}
	return _mIDIObjectSetIntegerProperty(obj, propertyID, value), nil
}

// MIDIObjectSetIntegerProperty sets an object’s integer-type property.
//
// It panics if MIDIObjectSetIntegerProperty is unavailable at run time;
// use [TryMIDIObjectSetIntegerProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectSetIntegerProperty(_:_:_:)
func MIDIObjectSetIntegerProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, value int32) int32 {
	result, callErr := TryMIDIObjectSetIntegerProperty(obj, propertyID, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIObjectSetStringProperty func(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, str corefoundation.CFStringRef) int32
var _mIDIObjectSetStringPropertyErr error

// TryMIDIObjectSetStringProperty is like [MIDIObjectSetStringProperty] but returns an error
// instead of panicking if MIDIObjectSetStringProperty is unavailable at run time.
func TryMIDIObjectSetStringProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, str corefoundation.CFStringRef) (int32, error) {
	if _mIDIObjectSetStringProperty == nil {
		return 0, symbolCallError("MIDIObjectSetStringProperty", "10.0", _mIDIObjectSetStringPropertyErr)
	}
	return _mIDIObjectSetStringProperty(obj, propertyID, str), nil
}

// MIDIObjectSetStringProperty sets an object’s string-type property.
//
// It panics if MIDIObjectSetStringProperty is unavailable at run time;
// use [TryMIDIObjectSetStringProperty] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIObjectSetStringProperty(_:_:_:)
func MIDIObjectSetStringProperty(obj MIDIObjectRef, propertyID corefoundation.CFStringRef, str corefoundation.CFStringRef) int32 {
	result, callErr := TryMIDIObjectSetStringProperty(obj, propertyID, str)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIOutputPortCreate func(client MIDIClientRef, portName corefoundation.CFStringRef, outPort *MIDIPortRef) int32
var _mIDIOutputPortCreateErr error

// TryMIDIOutputPortCreate is like [MIDIOutputPortCreate] but returns an error
// instead of panicking if MIDIOutputPortCreate is unavailable at run time.
func TryMIDIOutputPortCreate(client MIDIClientRef, portName corefoundation.CFStringRef, outPort *MIDIPortRef) (int32, error) {
	if _mIDIOutputPortCreate == nil {
		return 0, symbolCallError("MIDIOutputPortCreate", "10.0", _mIDIOutputPortCreateErr)
	}
	return _mIDIOutputPortCreate(client, portName, outPort), nil
}

// MIDIOutputPortCreate creates an output port through which a client sends outgoing MIDI messages to any MIDI destination.
//
// It panics if MIDIOutputPortCreate is unavailable at run time;
// use [TryMIDIOutputPortCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIOutputPortCreate(_:_:_:)
func MIDIOutputPortCreate(client MIDIClientRef, portName corefoundation.CFStringRef, outPort *MIDIPortRef) int32 {
	result, callErr := TryMIDIOutputPortCreate(client, portName, outPort)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIPacketListAdd func(pktlist *MIDIPacketList, listSize uint, curPacket *MIDIPacket, time MIDITimeStamp, nData uint, data *uint8) *MIDIPacket
var _mIDIPacketListAddErr error

// TryMIDIPacketListAdd is like [MIDIPacketListAdd] but returns an error
// instead of panicking if MIDIPacketListAdd is unavailable at run time.
func TryMIDIPacketListAdd(pktlist *MIDIPacketList, listSize uint, curPacket *MIDIPacket, time MIDITimeStamp, nData uint, data *uint8) (*MIDIPacket, error) {
	if _mIDIPacketListAdd == nil {
		return nil, symbolCallError("MIDIPacketListAdd", "10.0", _mIDIPacketListAddErr)
	}
	return _mIDIPacketListAdd(pktlist, listSize, curPacket, time, nData, data), nil
}

// MIDIPacketListAdd adds a MIDI event to a MIDIPacketList.
//
// It panics if MIDIPacketListAdd is unavailable at run time;
// use [TryMIDIPacketListAdd] to get an error instead.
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

var _mIDIPacketListInit func(pktlist *MIDIPacketList) *MIDIPacket
var _mIDIPacketListInitErr error

// TryMIDIPacketListInit is like [MIDIPacketListInit] but returns an error
// instead of panicking if MIDIPacketListInit is unavailable at run time.
func TryMIDIPacketListInit(pktlist *MIDIPacketList) (*MIDIPacket, error) {
	if _mIDIPacketListInit == nil {
		return nil, symbolCallError("MIDIPacketListInit", "10.0", _mIDIPacketListInitErr)
	}
	return _mIDIPacketListInit(pktlist), nil
}

// MIDIPacketListInit prepares a MIDIPacketList to be built up dynamically.
//
// It panics if MIDIPacketListInit is unavailable at run time;
// use [TryMIDIPacketListInit] to get an error instead.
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

var _mIDIPortConnectSource func(port MIDIPortRef, source MIDIEndpointRef, connRefCon unsafe.Pointer) int32
var _mIDIPortConnectSourceErr error

// TryMIDIPortConnectSource is like [MIDIPortConnectSource] but returns an error
// instead of panicking if MIDIPortConnectSource is unavailable at run time.
func TryMIDIPortConnectSource(port MIDIPortRef, source MIDIEndpointRef, connRefCon unsafe.Pointer) (int32, error) {
	if _mIDIPortConnectSource == nil {
		return 0, symbolCallError("MIDIPortConnectSource", "10.0", _mIDIPortConnectSourceErr)
	}
	return _mIDIPortConnectSource(port, source, connRefCon), nil
}

// MIDIPortConnectSource makes a connection from a source to a client input port.
//
// It panics if MIDIPortConnectSource is unavailable at run time;
// use [TryMIDIPortConnectSource] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIPortConnectSource(_:_:_:)
func MIDIPortConnectSource(port MIDIPortRef, source MIDIEndpointRef, connRefCon unsafe.Pointer) int32 {
	result, callErr := TryMIDIPortConnectSource(port, source, connRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIPortDisconnectSource func(port MIDIPortRef, source MIDIEndpointRef) int32
var _mIDIPortDisconnectSourceErr error

// TryMIDIPortDisconnectSource is like [MIDIPortDisconnectSource] but returns an error
// instead of panicking if MIDIPortDisconnectSource is unavailable at run time.
func TryMIDIPortDisconnectSource(port MIDIPortRef, source MIDIEndpointRef) (int32, error) {
	if _mIDIPortDisconnectSource == nil {
		return 0, symbolCallError("MIDIPortDisconnectSource", "10.0", _mIDIPortDisconnectSourceErr)
	}
	return _mIDIPortDisconnectSource(port, source), nil
}

// MIDIPortDisconnectSource closes a previously established source-to-input port connection.
//
// It panics if MIDIPortDisconnectSource is unavailable at run time;
// use [TryMIDIPortDisconnectSource] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIPortDisconnectSource(_:_:)
func MIDIPortDisconnectSource(port MIDIPortRef, source MIDIEndpointRef) int32 {
	result, callErr := TryMIDIPortDisconnectSource(port, source)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIPortDispose func(port MIDIPortRef) int32
var _mIDIPortDisposeErr error

// TryMIDIPortDispose is like [MIDIPortDispose] but returns an error
// instead of panicking if MIDIPortDispose is unavailable at run time.
func TryMIDIPortDispose(port MIDIPortRef) (int32, error) {
	if _mIDIPortDispose == nil {
		return 0, symbolCallError("MIDIPortDispose", "10.0", _mIDIPortDisposeErr)
	}
	return _mIDIPortDispose(port), nil
}

// MIDIPortDispose disposes of a MIDI port.
//
// It panics if MIDIPortDispose is unavailable at run time;
// use [TryMIDIPortDispose] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIPortDispose(_:)
func MIDIPortDispose(port MIDIPortRef) int32 {
	result, callErr := TryMIDIPortDispose(port)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIReceived func(src MIDIEndpointRef, pktlist *MIDIPacketList) int32
var _mIDIReceivedErr error

// TryMIDIReceived is like [MIDIReceived] but returns an error
// instead of panicking if MIDIReceived is unavailable at run time.
func TryMIDIReceived(src MIDIEndpointRef, pktlist *MIDIPacketList) (int32, error) {
	if _mIDIReceived == nil {
		return 0, symbolCallError("MIDIReceived", "10.0", _mIDIReceivedErr)
	}
	return _mIDIReceived(src, pktlist), nil
}

// MIDIReceived distributes incoming MIDI from a source to the client input ports which are connected to that source.
//
// It panics if MIDIReceived is unavailable at run time;
// use [TryMIDIReceived] to get an error instead.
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

var _mIDIReceivedEventList func(src MIDIEndpointRef, evtlist *MIDIEventList) int32
var _mIDIReceivedEventListErr error

// TryMIDIReceivedEventList is like [MIDIReceivedEventList] but returns an error
// instead of panicking if MIDIReceivedEventList is unavailable at run time.
func TryMIDIReceivedEventList(src MIDIEndpointRef, evtlist *MIDIEventList) (int32, error) {
	if _mIDIReceivedEventList == nil {
		return 0, symbolCallError("MIDIReceivedEventList", "11.0", _mIDIReceivedEventListErr)
	}
	return _mIDIReceivedEventList(src, evtlist), nil
}

// MIDIReceivedEventList distributes incoming MIDI events from a source to its connected client input ports.
//
// It panics if MIDIReceivedEventList is unavailable at run time;
// use [TryMIDIReceivedEventList] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIReceivedEventList(_:_:)
func MIDIReceivedEventList(src MIDIEndpointRef, evtlist *MIDIEventList) int32 {
	result, callErr := TryMIDIReceivedEventList(src, evtlist)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIRestart func() int32
var _mIDIRestartErr error

// TryMIDIRestart is like [MIDIRestart] but returns an error
// instead of panicking if MIDIRestart is unavailable at run time.
func TryMIDIRestart() (int32, error) {
	if _mIDIRestart == nil {
		return 0, symbolCallError("MIDIRestart", "10.1", _mIDIRestartErr)
	}
	return _mIDIRestart(), nil
}

// MIDIRestart stops and restarts MIDI I/O.
//
// It panics if MIDIRestart is unavailable at run time;
// use [TryMIDIRestart] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIRestart()
func MIDIRestart() int32 {
	result, callErr := TryMIDIRestart()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISend func(port MIDIPortRef, dest MIDIEndpointRef, pktlist *MIDIPacketList) int32
var _mIDISendErr error

// TryMIDISend is like [MIDISend] but returns an error
// instead of panicking if MIDISend is unavailable at run time.
func TryMIDISend(port MIDIPortRef, dest MIDIEndpointRef, pktlist *MIDIPacketList) (int32, error) {
	if _mIDISend == nil {
		return 0, symbolCallError("MIDISend", "10.0", _mIDISendErr)
	}
	return _mIDISend(port, dest, pktlist), nil
}

// MIDISend sends MIDI to a destination.
//
// It panics if MIDISend is unavailable at run time;
// use [TryMIDISend] to get an error instead.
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

var _mIDISendEventList func(port MIDIPortRef, dest MIDIEndpointRef, evtlist *MIDIEventList) int32
var _mIDISendEventListErr error

// TryMIDISendEventList is like [MIDISendEventList] but returns an error
// instead of panicking if MIDISendEventList is unavailable at run time.
func TryMIDISendEventList(port MIDIPortRef, dest MIDIEndpointRef, evtlist *MIDIEventList) (int32, error) {
	if _mIDISendEventList == nil {
		return 0, symbolCallError("MIDISendEventList", "11.0", _mIDISendEventListErr)
	}
	return _mIDISendEventList(port, dest, evtlist), nil
}

// MIDISendEventList sends MIDI events to a destination.
//
// It panics if MIDISendEventList is unavailable at run time;
// use [TryMIDISendEventList] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISendEventList(_:_:_:)
func MIDISendEventList(port MIDIPortRef, dest MIDIEndpointRef, evtlist *MIDIEventList) int32 {
	result, callErr := TryMIDISendEventList(port, dest, evtlist)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISendSysex func(request *MIDISysexSendRequest) int32
var _mIDISendSysexErr error

// TryMIDISendSysex is like [MIDISendSysex] but returns an error
// instead of panicking if MIDISendSysex is unavailable at run time.
func TryMIDISendSysex(request *MIDISysexSendRequest) (int32, error) {
	if _mIDISendSysex == nil {
		return 0, symbolCallError("MIDISendSysex", "10.0", _mIDISendSysexErr)
	}
	return _mIDISendSysex(request), nil
}

// MIDISendSysex asynchronously sends a single system-exclusive (SysEx) event.
//
// It panics if MIDISendSysex is unavailable at run time;
// use [TryMIDISendSysex] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISendSysex(_:)
func MIDISendSysex(request *MIDISysexSendRequest) int32 {
	result, callErr := TryMIDISendSysex(request)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISendUMPSysex func(umpRequest *MIDISysexSendRequestUMP) int32
var _mIDISendUMPSysexErr error

// TryMIDISendUMPSysex is like [MIDISendUMPSysex] but returns an error
// instead of panicking if MIDISendUMPSysex is unavailable at run time.
func TryMIDISendUMPSysex(umpRequest *MIDISysexSendRequestUMP) (int32, error) {
	if _mIDISendUMPSysex == nil {
		return 0, symbolCallError("MIDISendUMPSysex", "14.0", _mIDISendUMPSysexErr)
	}
	return _mIDISendUMPSysex(umpRequest), nil
}

// MIDISendUMPSysex asynchronously sends a single universal MIDI packet (UMP) system-exclusive (SysEx) event.
//
// It panics if MIDISendUMPSysex is unavailable at run time;
// use [TryMIDISendUMPSysex] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISendUMPSysex(_:)
func MIDISendUMPSysex(umpRequest *MIDISysexSendRequestUMP) int32 {
	result, callErr := TryMIDISendUMPSysex(umpRequest)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISendUMPSysex8 func(umpRequest *MIDISysexSendRequestUMP) int32
var _mIDISendUMPSysex8Err error

// TryMIDISendUMPSysex8 is like [MIDISendUMPSysex8] but returns an error
// instead of panicking if MIDISendUMPSysex8 is unavailable at run time.
func TryMIDISendUMPSysex8(umpRequest *MIDISysexSendRequestUMP) (int32, error) {
	if _mIDISendUMPSysex8 == nil {
		return 0, symbolCallError("MIDISendUMPSysex8", "14.0", _mIDISendUMPSysex8Err)
	}
	return _mIDISendUMPSysex8(umpRequest), nil
}

// MIDISendUMPSysex8 asynchronously sends a single universal MIDI packet (UMP) system-exclusive (SysEx) event with an 8-bit message.
//
// It panics if MIDISendUMPSysex8 is unavailable at run time;
// use [TryMIDISendUMPSysex8] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISendUMPSysex8(_:)
func MIDISendUMPSysex8(umpRequest *MIDISysexSendRequestUMP) int32 {
	result, callErr := TryMIDISendUMPSysex8(umpRequest)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetSerialPortOwner func(portName corefoundation.CFStringRef, driverName corefoundation.CFStringRef) int32
var _mIDISetSerialPortOwnerErr error

// TryMIDISetSerialPortOwner is like [MIDISetSerialPortOwner] but returns an error
// instead of panicking if MIDISetSerialPortOwner is unavailable at run time.
func TryMIDISetSerialPortOwner(portName corefoundation.CFStringRef, driverName corefoundation.CFStringRef) (int32, error) {
	if _mIDISetSerialPortOwner == nil {
		return 0, symbolCallError("MIDISetSerialPortOwner", "10.1", _mIDISetSerialPortOwnerErr)
	}
	return _mIDISetSerialPortOwner(portName, driverName), nil
}

// MIDISetSerialPortOwner specifies the MIDI driver that owns a serial port.
//
// It panics if MIDISetSerialPortOwner is unavailable at run time;
// use [TryMIDISetSerialPortOwner] to get an error instead.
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

var _mIDISetupAddDevice func(device MIDIDeviceRef) int32
var _mIDISetupAddDeviceErr error

// TryMIDISetupAddDevice is like [MIDISetupAddDevice] but returns an error
// instead of panicking if MIDISetupAddDevice is unavailable at run time.
func TryMIDISetupAddDevice(device MIDIDeviceRef) (int32, error) {
	if _mIDISetupAddDevice == nil {
		return 0, symbolCallError("MIDISetupAddDevice", "10.1", _mIDISetupAddDeviceErr)
	}
	return _mIDISetupAddDevice(device), nil
}

// MIDISetupAddDevice adds a driver-owned MIDI device to the current MIDI setup.
//
// It panics if MIDISetupAddDevice is unavailable at run time;
// use [TryMIDISetupAddDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupAddDevice(_:)
func MIDISetupAddDevice(device MIDIDeviceRef) int32 {
	result, callErr := TryMIDISetupAddDevice(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupAddExternalDevice func(device MIDIDeviceRef) int32
var _mIDISetupAddExternalDeviceErr error

// TryMIDISetupAddExternalDevice is like [MIDISetupAddExternalDevice] but returns an error
// instead of panicking if MIDISetupAddExternalDevice is unavailable at run time.
func TryMIDISetupAddExternalDevice(device MIDIDeviceRef) (int32, error) {
	if _mIDISetupAddExternalDevice == nil {
		return 0, symbolCallError("MIDISetupAddExternalDevice", "10.1", _mIDISetupAddExternalDeviceErr)
	}
	return _mIDISetupAddExternalDevice(device), nil
}

// MIDISetupAddExternalDevice adds an external MIDI device to the current MIDI setup.
//
// It panics if MIDISetupAddExternalDevice is unavailable at run time;
// use [TryMIDISetupAddExternalDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupAddExternalDevice(_:)
func MIDISetupAddExternalDevice(device MIDIDeviceRef) int32 {
	result, callErr := TryMIDISetupAddExternalDevice(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupCreate func(outSetup *MIDISetupRef) int32
var _mIDISetupCreateErr error

// TryMIDISetupCreate is like [MIDISetupCreate] but returns an error
// instead of panicking if MIDISetupCreate is unavailable at run time.
func TryMIDISetupCreate(outSetup *MIDISetupRef) (int32, error) {
	if _mIDISetupCreate == nil {
		return 0, symbolCallError("MIDISetupCreate", "10.0", _mIDISetupCreateErr)
	}
	return _mIDISetupCreate(outSetup), nil
}

// MIDISetupCreate queries drivers to discover what hardware is available.
//
// It panics if MIDISetupCreate is unavailable at run time;
// use [TryMIDISetupCreate] to get an error instead.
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

var _mIDISetupDispose func(setup MIDISetupRef) int32
var _mIDISetupDisposeErr error

// TryMIDISetupDispose is like [MIDISetupDispose] but returns an error
// instead of panicking if MIDISetupDispose is unavailable at run time.
func TryMIDISetupDispose(setup MIDISetupRef) (int32, error) {
	if _mIDISetupDispose == nil {
		return 0, symbolCallError("MIDISetupDispose", "10.0", _mIDISetupDisposeErr)
	}
	return _mIDISetupDispose(setup), nil
}

// MIDISetupDispose disposes the specified setup object.
//
// It panics if MIDISetupDispose is unavailable at run time;
// use [TryMIDISetupDispose] to get an error instead.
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

var _mIDISetupFromData func(data corefoundation.CFDataRef, outSetup *MIDISetupRef) int32
var _mIDISetupFromDataErr error

// TryMIDISetupFromData is like [MIDISetupFromData] but returns an error
// instead of panicking if MIDISetupFromData is unavailable at run time.
func TryMIDISetupFromData(data corefoundation.CFDataRef, outSetup *MIDISetupRef) (int32, error) {
	if _mIDISetupFromData == nil {
		return 0, symbolCallError("MIDISetupFromData", "10.0", _mIDISetupFromDataErr)
	}
	return _mIDISetupFromData(data, outSetup), nil
}

// MIDISetupFromData creates a MIDISetup object from an XML stream.
//
// It panics if MIDISetupFromData is unavailable at run time;
// use [TryMIDISetupFromData] to get an error instead.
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

var _mIDISetupGetCurrent func(outSetup *MIDISetupRef) int32
var _mIDISetupGetCurrentErr error

// TryMIDISetupGetCurrent is like [MIDISetupGetCurrent] but returns an error
// instead of panicking if MIDISetupGetCurrent is unavailable at run time.
func TryMIDISetupGetCurrent(outSetup *MIDISetupRef) (int32, error) {
	if _mIDISetupGetCurrent == nil {
		return 0, symbolCallError("MIDISetupGetCurrent", "10.0", _mIDISetupGetCurrentErr)
	}
	return _mIDISetupGetCurrent(outSetup), nil
}

// MIDISetupGetCurrent returns the system’s current MIDISetup.
//
// It panics if MIDISetupGetCurrent is unavailable at run time;
// use [TryMIDISetupGetCurrent] to get an error instead.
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

var _mIDISetupInstall func(setup MIDISetupRef) int32
var _mIDISetupInstallErr error

// TryMIDISetupInstall is like [MIDISetupInstall] but returns an error
// instead of panicking if MIDISetupInstall is unavailable at run time.
func TryMIDISetupInstall(setup MIDISetupRef) (int32, error) {
	if _mIDISetupInstall == nil {
		return 0, symbolCallError("MIDISetupInstall", "10.0", _mIDISetupInstallErr)
	}
	return _mIDISetupInstall(setup), nil
}

// MIDISetupInstall installs a MIDISetup as the system’s current state.
//
// It panics if MIDISetupInstall is unavailable at run time;
// use [TryMIDISetupInstall] to get an error instead.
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

var _mIDISetupRemoveDevice func(device MIDIDeviceRef) int32
var _mIDISetupRemoveDeviceErr error

// TryMIDISetupRemoveDevice is like [MIDISetupRemoveDevice] but returns an error
// instead of panicking if MIDISetupRemoveDevice is unavailable at run time.
func TryMIDISetupRemoveDevice(device MIDIDeviceRef) (int32, error) {
	if _mIDISetupRemoveDevice == nil {
		return 0, symbolCallError("MIDISetupRemoveDevice", "10.1", _mIDISetupRemoveDeviceErr)
	}
	return _mIDISetupRemoveDevice(device), nil
}

// MIDISetupRemoveDevice removes a driver-owned MIDI device from the current MIDI setup.
//
// It panics if MIDISetupRemoveDevice is unavailable at run time;
// use [TryMIDISetupRemoveDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupRemoveDevice(_:)
func MIDISetupRemoveDevice(device MIDIDeviceRef) int32 {
	result, callErr := TryMIDISetupRemoveDevice(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupRemoveExternalDevice func(device MIDIDeviceRef) int32
var _mIDISetupRemoveExternalDeviceErr error

// TryMIDISetupRemoveExternalDevice is like [MIDISetupRemoveExternalDevice] but returns an error
// instead of panicking if MIDISetupRemoveExternalDevice is unavailable at run time.
func TryMIDISetupRemoveExternalDevice(device MIDIDeviceRef) (int32, error) {
	if _mIDISetupRemoveExternalDevice == nil {
		return 0, symbolCallError("MIDISetupRemoveExternalDevice", "10.1", _mIDISetupRemoveExternalDeviceErr)
	}
	return _mIDISetupRemoveExternalDevice(device), nil
}

// MIDISetupRemoveExternalDevice removes an external MIDI device from the current MIDI setup.
//
// It panics if MIDISetupRemoveExternalDevice is unavailable at run time;
// use [TryMIDISetupRemoveExternalDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISetupRemoveExternalDevice(_:)
func MIDISetupRemoveExternalDevice(device MIDIDeviceRef) int32 {
	result, callErr := TryMIDISetupRemoveExternalDevice(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDISetupToData func(setup MIDISetupRef, outData *corefoundation.CFDataRef) int32
var _mIDISetupToDataErr error

// TryMIDISetupToData is like [MIDISetupToData] but returns an error
// instead of panicking if MIDISetupToData is unavailable at run time.
func TryMIDISetupToData(setup MIDISetupRef, outData *corefoundation.CFDataRef) (int32, error) {
	if _mIDISetupToData == nil {
		return 0, symbolCallError("MIDISetupToData", "10.0", _mIDISetupToDataErr)
	}
	return _mIDISetupToData(setup, outData), nil
}

// MIDISetupToData creates an XML representation of a MIDISetup object.
//
// It panics if MIDISetupToData is unavailable at run time;
// use [TryMIDISetupToData] to get an error instead.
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

var _mIDISourceCreate func(client MIDIClientRef, name corefoundation.CFStringRef, outSrc *MIDIEndpointRef) int32
var _mIDISourceCreateErr error

// TryMIDISourceCreate is like [MIDISourceCreate] but returns an error
// instead of panicking if MIDISourceCreate is unavailable at run time.
func TryMIDISourceCreate(client MIDIClientRef, name corefoundation.CFStringRef, outSrc *MIDIEndpointRef) (int32, error) {
	if _mIDISourceCreate == nil {
		return 0, symbolCallError("MIDISourceCreate", "10.0", _mIDISourceCreateErr)
	}
	return _mIDISourceCreate(client, name, outSrc), nil
}

// MIDISourceCreate creates a virtual source in a client.
//
// It panics if MIDISourceCreate is unavailable at run time;
// use [TryMIDISourceCreate] to get an error instead.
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

var _mIDISourceCreateWithProtocol func(client MIDIClientRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, outSrc *MIDIEndpointRef) int32
var _mIDISourceCreateWithProtocolErr error

// TryMIDISourceCreateWithProtocol is like [MIDISourceCreateWithProtocol] but returns an error
// instead of panicking if MIDISourceCreateWithProtocol is unavailable at run time.
func TryMIDISourceCreateWithProtocol(client MIDIClientRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, outSrc *MIDIEndpointRef) (int32, error) {
	if _mIDISourceCreateWithProtocol == nil {
		return 0, symbolCallError("MIDISourceCreateWithProtocol", "11.0", _mIDISourceCreateWithProtocolErr)
	}
	return _mIDISourceCreateWithProtocol(client, name, protocol_, outSrc), nil
}

// MIDISourceCreateWithProtocol creates a virtual source in a client.
//
// It panics if MIDISourceCreateWithProtocol is unavailable at run time;
// use [TryMIDISourceCreateWithProtocol] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDISourceCreateWithProtocol(_:_:_:_:)
func MIDISourceCreateWithProtocol(client MIDIClientRef, name corefoundation.CFStringRef, protocol_ MIDIProtocolID, outSrc *MIDIEndpointRef) int32 {
	result, callErr := TryMIDISourceCreateWithProtocol(client, name, protocol_, outSrc)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIThruConnectionCreate func(inPersistentOwnerID corefoundation.CFStringRef, inConnectionParams corefoundation.CFDataRef, outConnection *MIDIThruConnectionRef) int32
var _mIDIThruConnectionCreateErr error

// TryMIDIThruConnectionCreate is like [MIDIThruConnectionCreate] but returns an error
// instead of panicking if MIDIThruConnectionCreate is unavailable at run time.
func TryMIDIThruConnectionCreate(inPersistentOwnerID corefoundation.CFStringRef, inConnectionParams corefoundation.CFDataRef, outConnection *MIDIThruConnectionRef) (int32, error) {
	if _mIDIThruConnectionCreate == nil {
		return 0, symbolCallError("MIDIThruConnectionCreate", "10.2", _mIDIThruConnectionCreateErr)
	}
	return _mIDIThruConnectionCreate(inPersistentOwnerID, inConnectionParams, outConnection), nil
}

// MIDIThruConnectionCreate creates a MIDI thru connection.
//
// It panics if MIDIThruConnectionCreate is unavailable at run time;
// use [TryMIDIThruConnectionCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIThruConnectionCreate(_:_:_:)
func MIDIThruConnectionCreate(inPersistentOwnerID corefoundation.CFStringRef, inConnectionParams corefoundation.CFDataRef, outConnection *MIDIThruConnectionRef) int32 {
	result, callErr := TryMIDIThruConnectionCreate(inPersistentOwnerID, inConnectionParams, outConnection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIThruConnectionDispose func(connection MIDIThruConnectionRef) int32
var _mIDIThruConnectionDisposeErr error

// TryMIDIThruConnectionDispose is like [MIDIThruConnectionDispose] but returns an error
// instead of panicking if MIDIThruConnectionDispose is unavailable at run time.
func TryMIDIThruConnectionDispose(connection MIDIThruConnectionRef) (int32, error) {
	if _mIDIThruConnectionDispose == nil {
		return 0, symbolCallError("MIDIThruConnectionDispose", "10.2", _mIDIThruConnectionDisposeErr)
	}
	return _mIDIThruConnectionDispose(connection), nil
}

// MIDIThruConnectionDispose disposes a MIDI thru connection.
//
// It panics if MIDIThruConnectionDispose is unavailable at run time;
// use [TryMIDIThruConnectionDispose] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIThruConnectionDispose(_:)
func MIDIThruConnectionDispose(connection MIDIThruConnectionRef) int32 {
	result, callErr := TryMIDIThruConnectionDispose(connection)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIThruConnectionFind func(inPersistentOwnerID corefoundation.CFStringRef, outConnectionList *corefoundation.CFDataRef) int32
var _mIDIThruConnectionFindErr error

// TryMIDIThruConnectionFind is like [MIDIThruConnectionFind] but returns an error
// instead of panicking if MIDIThruConnectionFind is unavailable at run time.
func TryMIDIThruConnectionFind(inPersistentOwnerID corefoundation.CFStringRef, outConnectionList *corefoundation.CFDataRef) (int32, error) {
	if _mIDIThruConnectionFind == nil {
		return 0, symbolCallError("MIDIThruConnectionFind", "10.2", _mIDIThruConnectionFindErr)
	}
	return _mIDIThruConnectionFind(inPersistentOwnerID, outConnectionList), nil
}

// MIDIThruConnectionFind finds the persistent thru connections for the specified client.
//
// It panics if MIDIThruConnectionFind is unavailable at run time;
// use [TryMIDIThruConnectionFind] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIThruConnectionFind(_:_:)
func MIDIThruConnectionFind(inPersistentOwnerID corefoundation.CFStringRef, outConnectionList *corefoundation.CFDataRef) int32 {
	result, callErr := TryMIDIThruConnectionFind(inPersistentOwnerID, outConnectionList)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIThruConnectionGetParams func(connection MIDIThruConnectionRef, outConnectionParams *corefoundation.CFDataRef) int32
var _mIDIThruConnectionGetParamsErr error

// TryMIDIThruConnectionGetParams is like [MIDIThruConnectionGetParams] but returns an error
// instead of panicking if MIDIThruConnectionGetParams is unavailable at run time.
func TryMIDIThruConnectionGetParams(connection MIDIThruConnectionRef, outConnectionParams *corefoundation.CFDataRef) (int32, error) {
	if _mIDIThruConnectionGetParams == nil {
		return 0, symbolCallError("MIDIThruConnectionGetParams", "10.2", _mIDIThruConnectionGetParamsErr)
	}
	return _mIDIThruConnectionGetParams(connection, outConnectionParams), nil
}

// MIDIThruConnectionGetParams returns the thru connection’s parameters.
//
// It panics if MIDIThruConnectionGetParams is unavailable at run time;
// use [TryMIDIThruConnectionGetParams] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIThruConnectionGetParams(_:_:)
func MIDIThruConnectionGetParams(connection MIDIThruConnectionRef, outConnectionParams *corefoundation.CFDataRef) int32 {
	result, callErr := TryMIDIThruConnectionGetParams(connection, outConnectionParams)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _mIDIThruConnectionParamsInitialize func(inConnectionParams *MIDIThruConnectionParams)
var _mIDIThruConnectionParamsInitializeErr error

// TryMIDIThruConnectionParamsInitialize is like [MIDIThruConnectionParamsInitialize] but returns an error
// instead of panicking if MIDIThruConnectionParamsInitialize is unavailable at run time.
func TryMIDIThruConnectionParamsInitialize(inConnectionParams *MIDIThruConnectionParams) error {
	if _mIDIThruConnectionParamsInitialize == nil {
		return symbolCallError("MIDIThruConnectionParamsInitialize", "10.2", _mIDIThruConnectionParamsInitializeErr)
	}
	_mIDIThruConnectionParamsInitialize(inConnectionParams)
	return nil
}

// MIDIThruConnectionParamsInitialize initializes a parameters object with its default values.
//
// It panics if MIDIThruConnectionParamsInitialize is unavailable at run time;
// use [TryMIDIThruConnectionParamsInitialize] to get an error instead.
//
// See: https://developer.apple.com/documentation/CoreMIDI/MIDIThruConnectionParamsInitialize(_:)
func MIDIThruConnectionParamsInitialize(inConnectionParams *MIDIThruConnectionParams) {
	if callErr := TryMIDIThruConnectionParamsInitialize(inConnectionParams); callErr != nil {
		panic(callErr)
	}
}

var _mIDIThruConnectionSetParams func(connection MIDIThruConnectionRef, inConnectionParams corefoundation.CFDataRef) int32
var _mIDIThruConnectionSetParamsErr error

// TryMIDIThruConnectionSetParams is like [MIDIThruConnectionSetParams] but returns an error
// instead of panicking if MIDIThruConnectionSetParams is unavailable at run time.
func TryMIDIThruConnectionSetParams(connection MIDIThruConnectionRef, inConnectionParams corefoundation.CFDataRef) (int32, error) {
	if _mIDIThruConnectionSetParams == nil {
		return 0, symbolCallError("MIDIThruConnectionSetParams", "10.2", _mIDIThruConnectionSetParamsErr)
	}
	return _mIDIThruConnectionSetParams(connection, inConnectionParams), nil
}

// MIDIThruConnectionSetParams updates a thru connection’s parameters.
//
// It panics if MIDIThruConnectionSetParams is unavailable at run time;
// use [TryMIDIThruConnectionSetParams] to get an error instead.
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
	registerFunc(&_mIDIBluetoothDriverActivateAllConnections, &_mIDIBluetoothDriverActivateAllConnectionsErr, frameworkHandle, "MIDIBluetoothDriverActivateAllConnections", "13.0")
	registerFunc(&_mIDIBluetoothDriverDisconnect, &_mIDIBluetoothDriverDisconnectErr, frameworkHandle, "MIDIBluetoothDriverDisconnect", "13.0")
	registerFunc(&_mIDIClientCreate, &_mIDIClientCreateErr, frameworkHandle, "MIDIClientCreate", "10.0")
	registerFunc(&_mIDIClientCreateWithBlock, &_mIDIClientCreateWithBlockErr, frameworkHandle, "MIDIClientCreateWithBlock", "10.11")
	registerFunc(&_mIDIClientDispose, &_mIDIClientDisposeErr, frameworkHandle, "MIDIClientDispose", "10.0")
	registerFunc(&_mIDIDestinationCreate, &_mIDIDestinationCreateErr, frameworkHandle, "MIDIDestinationCreate", "10.0")
	registerFunc(&_mIDIDestinationCreateWithBlock, &_mIDIDestinationCreateWithBlockErr, frameworkHandle, "MIDIDestinationCreateWithBlock", "10.11")
	registerFunc(&_mIDIDestinationCreateWithProtocol, &_mIDIDestinationCreateWithProtocolErr, frameworkHandle, "MIDIDestinationCreateWithProtocol", "11.0")
	registerFunc(&_mIDIDeviceAddEntity, &_mIDIDeviceAddEntityErr, frameworkHandle, "MIDIDeviceAddEntity", "10.0")
	registerFunc(&_mIDIDeviceCreate, &_mIDIDeviceCreateErr, frameworkHandle, "MIDIDeviceCreate", "10.0")
	registerFunc(&_mIDIDeviceDispose, &_mIDIDeviceDisposeErr, frameworkHandle, "MIDIDeviceDispose", "10.3")
	registerFunc(&_mIDIDeviceGetEntity, &_mIDIDeviceGetEntityErr, frameworkHandle, "MIDIDeviceGetEntity", "10.0")
	registerFunc(&_mIDIDeviceGetNumberOfEntities, &_mIDIDeviceGetNumberOfEntitiesErr, frameworkHandle, "MIDIDeviceGetNumberOfEntities", "10.0")
	registerFunc(&_mIDIDeviceListAddDevice, &_mIDIDeviceListAddDeviceErr, frameworkHandle, "MIDIDeviceListAddDevice", "10.0")
	registerFunc(&_mIDIDeviceListDispose, &_mIDIDeviceListDisposeErr, frameworkHandle, "MIDIDeviceListDispose", "10.1")
	registerFunc(&_mIDIDeviceListGetDevice, &_mIDIDeviceListGetDeviceErr, frameworkHandle, "MIDIDeviceListGetDevice", "10.0")
	registerFunc(&_mIDIDeviceListGetNumberOfDevices, &_mIDIDeviceListGetNumberOfDevicesErr, frameworkHandle, "MIDIDeviceListGetNumberOfDevices", "10.0")
	registerFunc(&_mIDIDeviceNewEntity, &_mIDIDeviceNewEntityErr, frameworkHandle, "MIDIDeviceNewEntity", "11.0")
	registerFunc(&_mIDIDeviceRemoveEntity, &_mIDIDeviceRemoveEntityErr, frameworkHandle, "MIDIDeviceRemoveEntity", "10.1")
	registerFunc(&_mIDIDriverEnableMonitoring, &_mIDIDriverEnableMonitoringErr, frameworkHandle, "MIDIDriverEnableMonitoring", "10.1")
	registerFunc(&_mIDIEndpointDispose, &_mIDIEndpointDisposeErr, frameworkHandle, "MIDIEndpointDispose", "10.0")
	registerFunc(&_mIDIEndpointGetEntity, &_mIDIEndpointGetEntityErr, frameworkHandle, "MIDIEndpointGetEntity", "10.2")
	registerFunc(&_mIDIEndpointGetRefCons, &_mIDIEndpointGetRefConsErr, frameworkHandle, "MIDIEndpointGetRefCons", "10.0")
	registerFunc(&_mIDIEndpointSetRefCons, &_mIDIEndpointSetRefConsErr, frameworkHandle, "MIDIEndpointSetRefCons", "10.0")
	registerFunc(&_mIDIEntityAddOrRemoveEndpoints, &_mIDIEntityAddOrRemoveEndpointsErr, frameworkHandle, "MIDIEntityAddOrRemoveEndpoints", "10.2")
	registerFunc(&_mIDIEntityGetDestination, &_mIDIEntityGetDestinationErr, frameworkHandle, "MIDIEntityGetDestination", "10.0")
	registerFunc(&_mIDIEntityGetDevice, &_mIDIEntityGetDeviceErr, frameworkHandle, "MIDIEntityGetDevice", "10.2")
	registerFunc(&_mIDIEntityGetNumberOfDestinations, &_mIDIEntityGetNumberOfDestinationsErr, frameworkHandle, "MIDIEntityGetNumberOfDestinations", "10.0")
	registerFunc(&_mIDIEntityGetNumberOfSources, &_mIDIEntityGetNumberOfSourcesErr, frameworkHandle, "MIDIEntityGetNumberOfSources", "10.0")
	registerFunc(&_mIDIEntityGetSource, &_mIDIEntityGetSourceErr, frameworkHandle, "MIDIEntityGetSource", "10.0")
	registerFunc(&_mIDIEventListAdd, &_mIDIEventListAddErr, frameworkHandle, "MIDIEventListAdd", "11.0")
	registerFunc(&_mIDIEventListForEachEvent, &_mIDIEventListForEachEventErr, frameworkHandle, "MIDIEventListForEachEvent", "12.0")
	registerFunc(&_mIDIEventListInit, &_mIDIEventListInitErr, frameworkHandle, "MIDIEventListInit", "11.0")
	registerFunc(&_mIDIEventPacketSysexBytesForGroup, &_mIDIEventPacketSysexBytesForGroupErr, frameworkHandle, "MIDIEventPacketSysexBytesForGroup", "14.0")
	registerFunc(&_mIDIExternalDeviceCreate, &_mIDIExternalDeviceCreateErr, frameworkHandle, "MIDIExternalDeviceCreate", "10.1")
	registerFunc(&_mIDIFlushOutput, &_mIDIFlushOutputErr, frameworkHandle, "MIDIFlushOutput", "10.1")
	registerFunc(&_mIDIGetDestination, &_mIDIGetDestinationErr, frameworkHandle, "MIDIGetDestination", "10.0")
	registerFunc(&_mIDIGetDevice, &_mIDIGetDeviceErr, frameworkHandle, "MIDIGetDevice", "10.0")
	registerFunc(&_mIDIGetDriverDeviceList, &_mIDIGetDriverDeviceListErr, frameworkHandle, "MIDIGetDriverDeviceList", "10.1")
	registerFunc(&_mIDIGetDriverIORunLoop, &_mIDIGetDriverIORunLoopErr, frameworkHandle, "MIDIGetDriverIORunLoop", "10.0")
	registerFunc(&_mIDIGetExternalDevice, &_mIDIGetExternalDeviceErr, frameworkHandle, "MIDIGetExternalDevice", "10.1")
	registerFunc(&_mIDIGetNumberOfDestinations, &_mIDIGetNumberOfDestinationsErr, frameworkHandle, "MIDIGetNumberOfDestinations", "10.0")
	registerFunc(&_mIDIGetNumberOfDevices, &_mIDIGetNumberOfDevicesErr, frameworkHandle, "MIDIGetNumberOfDevices", "10.0")
	registerFunc(&_mIDIGetNumberOfExternalDevices, &_mIDIGetNumberOfExternalDevicesErr, frameworkHandle, "MIDIGetNumberOfExternalDevices", "10.1")
	registerFunc(&_mIDIGetNumberOfSources, &_mIDIGetNumberOfSourcesErr, frameworkHandle, "MIDIGetNumberOfSources", "10.0")
	registerFunc(&_mIDIGetSerialPortDrivers, &_mIDIGetSerialPortDriversErr, frameworkHandle, "MIDIGetSerialPortDrivers", "10.1")
	registerFunc(&_mIDIGetSerialPortOwner, &_mIDIGetSerialPortOwnerErr, frameworkHandle, "MIDIGetSerialPortOwner", "10.1")
	registerFunc(&_mIDIGetSource, &_mIDIGetSourceErr, frameworkHandle, "MIDIGetSource", "10.0")
	registerFunc(&_mIDIInputPortCreate, &_mIDIInputPortCreateErr, frameworkHandle, "MIDIInputPortCreate", "10.0")
	registerFunc(&_mIDIInputPortCreateWithBlock, &_mIDIInputPortCreateWithBlockErr, frameworkHandle, "MIDIInputPortCreateWithBlock", "10.11")
	registerFunc(&_mIDIInputPortCreateWithProtocol, &_mIDIInputPortCreateWithProtocolErr, frameworkHandle, "MIDIInputPortCreateWithProtocol", "11.0")
	registerFunc(&_mIDIObjectFindByUniqueID, &_mIDIObjectFindByUniqueIDErr, frameworkHandle, "MIDIObjectFindByUniqueID", "10.2")
	registerFunc(&_mIDIObjectGetDataProperty, &_mIDIObjectGetDataPropertyErr, frameworkHandle, "MIDIObjectGetDataProperty", "10.0")
	registerFunc(&_mIDIObjectGetDictionaryProperty, &_mIDIObjectGetDictionaryPropertyErr, frameworkHandle, "MIDIObjectGetDictionaryProperty", "10.2")
	registerFunc(&_mIDIObjectGetIntegerProperty, &_mIDIObjectGetIntegerPropertyErr, frameworkHandle, "MIDIObjectGetIntegerProperty", "10.0")
	registerFunc(&_mIDIObjectGetProperties, &_mIDIObjectGetPropertiesErr, frameworkHandle, "MIDIObjectGetProperties", "10.1")
	registerFunc(&_mIDIObjectGetStringProperty, &_mIDIObjectGetStringPropertyErr, frameworkHandle, "MIDIObjectGetStringProperty", "10.0")
	registerFunc(&_mIDIObjectRemoveProperty, &_mIDIObjectRemovePropertyErr, frameworkHandle, "MIDIObjectRemoveProperty", "10.2")
	registerFunc(&_mIDIObjectSetDataProperty, &_mIDIObjectSetDataPropertyErr, frameworkHandle, "MIDIObjectSetDataProperty", "10.0")
	registerFunc(&_mIDIObjectSetDictionaryProperty, &_mIDIObjectSetDictionaryPropertyErr, frameworkHandle, "MIDIObjectSetDictionaryProperty", "10.2")
	registerFunc(&_mIDIObjectSetIntegerProperty, &_mIDIObjectSetIntegerPropertyErr, frameworkHandle, "MIDIObjectSetIntegerProperty", "10.0")
	registerFunc(&_mIDIObjectSetStringProperty, &_mIDIObjectSetStringPropertyErr, frameworkHandle, "MIDIObjectSetStringProperty", "10.0")
	registerFunc(&_mIDIOutputPortCreate, &_mIDIOutputPortCreateErr, frameworkHandle, "MIDIOutputPortCreate", "10.0")
	registerFunc(&_mIDIPacketListAdd, &_mIDIPacketListAddErr, frameworkHandle, "MIDIPacketListAdd", "10.0")
	registerFunc(&_mIDIPacketListInit, &_mIDIPacketListInitErr, frameworkHandle, "MIDIPacketListInit", "10.0")
	registerFunc(&_mIDIPortConnectSource, &_mIDIPortConnectSourceErr, frameworkHandle, "MIDIPortConnectSource", "10.0")
	registerFunc(&_mIDIPortDisconnectSource, &_mIDIPortDisconnectSourceErr, frameworkHandle, "MIDIPortDisconnectSource", "10.0")
	registerFunc(&_mIDIPortDispose, &_mIDIPortDisposeErr, frameworkHandle, "MIDIPortDispose", "10.0")
	registerFunc(&_mIDIReceived, &_mIDIReceivedErr, frameworkHandle, "MIDIReceived", "10.0")
	registerFunc(&_mIDIReceivedEventList, &_mIDIReceivedEventListErr, frameworkHandle, "MIDIReceivedEventList", "11.0")
	registerFunc(&_mIDIRestart, &_mIDIRestartErr, frameworkHandle, "MIDIRestart", "10.1")
	registerFunc(&_mIDISend, &_mIDISendErr, frameworkHandle, "MIDISend", "10.0")
	registerFunc(&_mIDISendEventList, &_mIDISendEventListErr, frameworkHandle, "MIDISendEventList", "11.0")
	registerFunc(&_mIDISendSysex, &_mIDISendSysexErr, frameworkHandle, "MIDISendSysex", "10.0")
	registerFunc(&_mIDISendUMPSysex, &_mIDISendUMPSysexErr, frameworkHandle, "MIDISendUMPSysex", "14.0")
	registerFunc(&_mIDISendUMPSysex8, &_mIDISendUMPSysex8Err, frameworkHandle, "MIDISendUMPSysex8", "14.0")
	registerFunc(&_mIDISetSerialPortOwner, &_mIDISetSerialPortOwnerErr, frameworkHandle, "MIDISetSerialPortOwner", "10.1")
	registerFunc(&_mIDISetupAddDevice, &_mIDISetupAddDeviceErr, frameworkHandle, "MIDISetupAddDevice", "10.1")
	registerFunc(&_mIDISetupAddExternalDevice, &_mIDISetupAddExternalDeviceErr, frameworkHandle, "MIDISetupAddExternalDevice", "10.1")
	registerFunc(&_mIDISetupCreate, &_mIDISetupCreateErr, frameworkHandle, "MIDISetupCreate", "10.0")
	registerFunc(&_mIDISetupDispose, &_mIDISetupDisposeErr, frameworkHandle, "MIDISetupDispose", "10.0")
	registerFunc(&_mIDISetupFromData, &_mIDISetupFromDataErr, frameworkHandle, "MIDISetupFromData", "10.0")
	registerFunc(&_mIDISetupGetCurrent, &_mIDISetupGetCurrentErr, frameworkHandle, "MIDISetupGetCurrent", "10.0")
	registerFunc(&_mIDISetupInstall, &_mIDISetupInstallErr, frameworkHandle, "MIDISetupInstall", "10.0")
	registerFunc(&_mIDISetupRemoveDevice, &_mIDISetupRemoveDeviceErr, frameworkHandle, "MIDISetupRemoveDevice", "10.1")
	registerFunc(&_mIDISetupRemoveExternalDevice, &_mIDISetupRemoveExternalDeviceErr, frameworkHandle, "MIDISetupRemoveExternalDevice", "10.1")
	registerFunc(&_mIDISetupToData, &_mIDISetupToDataErr, frameworkHandle, "MIDISetupToData", "10.0")
	registerFunc(&_mIDISourceCreate, &_mIDISourceCreateErr, frameworkHandle, "MIDISourceCreate", "10.0")
	registerFunc(&_mIDISourceCreateWithProtocol, &_mIDISourceCreateWithProtocolErr, frameworkHandle, "MIDISourceCreateWithProtocol", "11.0")
	registerFunc(&_mIDIThruConnectionCreate, &_mIDIThruConnectionCreateErr, frameworkHandle, "MIDIThruConnectionCreate", "10.2")
	registerFunc(&_mIDIThruConnectionDispose, &_mIDIThruConnectionDisposeErr, frameworkHandle, "MIDIThruConnectionDispose", "10.2")
	registerFunc(&_mIDIThruConnectionFind, &_mIDIThruConnectionFindErr, frameworkHandle, "MIDIThruConnectionFind", "10.2")
	registerFunc(&_mIDIThruConnectionGetParams, &_mIDIThruConnectionGetParamsErr, frameworkHandle, "MIDIThruConnectionGetParams", "10.2")
	registerFunc(&_mIDIThruConnectionParamsInitialize, &_mIDIThruConnectionParamsInitializeErr, frameworkHandle, "MIDIThruConnectionParamsInitialize", "10.2")
	registerFunc(&_mIDIThruConnectionSetParams, &_mIDIThruConnectionSetParamsErr, frameworkHandle, "MIDIThruConnectionSetParams", "10.2")
}
