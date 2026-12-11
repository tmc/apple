// Code generated from Apple documentation for IOBluetooth. DO NOT EDIT.

package iobluetooth

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/appleffi"
	"github.com/tmc/apple/kernel"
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
		return fmt.Sprintf("IOBluetooth: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("IOBluetooth: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("IOBluetooth: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("IOBluetooth: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in IOBluetooth, whether or not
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
		return 0, fmt.Errorf("IOBluetooth: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the IOBluetooth C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the IOBluetooth C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the IOBluetooth symbol name into fptr, which must be a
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
			err = fmt.Errorf("IOBluetooth: bind symbol %s: %v", name, r)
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

var _iOBluetoothAddSCOAudioDevice func(device IOBluetoothDeviceRef, configDict corefoundation.CFDictionaryRef) int32
var _iOBluetoothAddSCOAudioDeviceErr error

// TryIOBluetoothAddSCOAudioDevice is like [IOBluetoothAddSCOAudioDevice] but returns an error
// instead of panicking if IOBluetoothAddSCOAudioDevice is unavailable at run time.
func TryIOBluetoothAddSCOAudioDevice(device IOBluetoothDeviceRef, configDict corefoundation.CFDictionaryRef) (int32, error) {
	if _iOBluetoothAddSCOAudioDevice == nil {
		return 0, symbolCallError("IOBluetoothAddSCOAudioDevice", "10.0", _iOBluetoothAddSCOAudioDeviceErr)
	}
	return _iOBluetoothAddSCOAudioDevice(device, configDict), nil
}

// IOBluetoothAddSCOAudioDevice creates a persistent audio driver that will route audio data to/from the specified device.
//
// It panics if IOBluetoothAddSCOAudioDevice is unavailable at run time;
// use [TryIOBluetoothAddSCOAudioDevice] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothAddSCOAudioDevice
func IOBluetoothAddSCOAudioDevice(device IOBluetoothDeviceRef, configDict corefoundation.CFDictionaryRef) int32 {
	result, callErr := TryIOBluetoothAddSCOAudioDevice(device, configDict)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothFindNumberOfRegistryEntriesOfClassName func(deviceType string) int
var _iOBluetoothFindNumberOfRegistryEntriesOfClassNameErr error

// TryIOBluetoothFindNumberOfRegistryEntriesOfClassName is like [IOBluetoothFindNumberOfRegistryEntriesOfClassName] but returns an error
// instead of panicking if IOBluetoothFindNumberOfRegistryEntriesOfClassName is unavailable at run time.
func TryIOBluetoothFindNumberOfRegistryEntriesOfClassName(deviceType string) (int, error) {
	if _iOBluetoothFindNumberOfRegistryEntriesOfClassName == nil {
		return 0, symbolCallError("IOBluetoothFindNumberOfRegistryEntriesOfClassName", "", _iOBluetoothFindNumberOfRegistryEntriesOfClassNameErr)
	}
	return _iOBluetoothFindNumberOfRegistryEntriesOfClassName(deviceType), nil
}

// IOBluetoothFindNumberOfRegistryEntriesOfClassName the number of registry entries with a device classname.
//
// It panics if IOBluetoothFindNumberOfRegistryEntriesOfClassName is unavailable at run time;
// use [TryIOBluetoothFindNumberOfRegistryEntriesOfClassName] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothFindNumberOfRegistryEntriesOfClassName(_:)
func IOBluetoothFindNumberOfRegistryEntriesOfClassName(deviceType string) int {
	result, callErr := TryIOBluetoothFindNumberOfRegistryEntriesOfClassName(deviceType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothGetUniqueFileNameAndPathSymbol uintptr
var _iOBluetoothGetUniqueFileNameAndPathErr error

// TryIOBluetoothGetUniqueFileNameAndPath is like [IOBluetoothGetUniqueFileNameAndPath] but returns an error
// instead of panicking if IOBluetoothGetUniqueFileNameAndPath is unavailable at run time.
func TryIOBluetoothGetUniqueFileNameAndPath(inName *foundation.NSString, inPath *foundation.NSString) (*foundation.NSString, error) {
	if _iOBluetoothGetUniqueFileNameAndPathSymbol == 0 {
		return nil, symbolCallError("IOBluetoothGetUniqueFileNameAndPath", "", _iOBluetoothGetUniqueFileNameAndPathErr)
	}
	_r1 := appleffi.Call2(_iOBluetoothGetUniqueFileNameAndPathSymbol, uintptr(unsafe.Pointer(inName)), uintptr(unsafe.Pointer(inPath)))
	return *(*(*foundation.NSString))(unsafe.Pointer(&_r1)), nil
}

// IOBluetoothGetUniqueFileNameAndPath.
//
// It panics if IOBluetoothGetUniqueFileNameAndPath is unavailable at run time;
// use [TryIOBluetoothGetUniqueFileNameAndPath] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothGetUniqueFileNameAndPath(_:_:)
func IOBluetoothGetUniqueFileNameAndPath(inName *foundation.NSString, inPath *foundation.NSString) *foundation.NSString {
	result, callErr := TryIOBluetoothGetUniqueFileNameAndPath(inName, inPath)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothIgnoreHIDDevice func(device IOBluetoothDeviceRef)
var _iOBluetoothIgnoreHIDDeviceErr error

// TryIOBluetoothIgnoreHIDDevice is like [IOBluetoothIgnoreHIDDevice] but returns an error
// instead of panicking if IOBluetoothIgnoreHIDDevice is unavailable at run time.
func TryIOBluetoothIgnoreHIDDevice(device IOBluetoothDeviceRef) error {
	if _iOBluetoothIgnoreHIDDevice == nil {
		return symbolCallError("IOBluetoothIgnoreHIDDevice", "", _iOBluetoothIgnoreHIDDeviceErr)
	}
	_iOBluetoothIgnoreHIDDevice(device)
	return nil
}

// IOBluetoothIgnoreHIDDevice hints that the macOS Bluetooth software should ignore a HID device that connects up.
//
// It panics if IOBluetoothIgnoreHIDDevice is unavailable at run time;
// use [TryIOBluetoothIgnoreHIDDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothIgnoreHIDDevice(_:)
func IOBluetoothIgnoreHIDDevice(device IOBluetoothDeviceRef) {
	if callErr := TryIOBluetoothIgnoreHIDDevice(device); callErr != nil {
		panic(callErr)
	}
}

var _iOBluetoothIsFileAppleDesignatedPIMDataSymbol uintptr
var _iOBluetoothIsFileAppleDesignatedPIMDataErr error

// TryIOBluetoothIsFileAppleDesignatedPIMData is like [IOBluetoothIsFileAppleDesignatedPIMData] but returns an error
// instead of panicking if IOBluetoothIsFileAppleDesignatedPIMData is unavailable at run time.
func TryIOBluetoothIsFileAppleDesignatedPIMData(inFileName *foundation.NSString) (bool, error) {
	if _iOBluetoothIsFileAppleDesignatedPIMDataSymbol == 0 {
		return false, symbolCallError("IOBluetoothIsFileAppleDesignatedPIMData", "", _iOBluetoothIsFileAppleDesignatedPIMDataErr)
	}
	_r1 := appleffi.Call1(_iOBluetoothIsFileAppleDesignatedPIMDataSymbol, uintptr(unsafe.Pointer(inFileName)))
	return byte(_r1) != 0, nil
}

// IOBluetoothIsFileAppleDesignatedPIMData apple designated PIM data is classified as: .vcard, .vcal, .vcf, .vnote, .vmsg, .vcs
//
// It panics if IOBluetoothIsFileAppleDesignatedPIMData is unavailable at run time;
// use [TryIOBluetoothIsFileAppleDesignatedPIMData] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothIsFileAppleDesignatedPIMData(_:)
func IOBluetoothIsFileAppleDesignatedPIMData(inFileName *foundation.NSString) bool {
	result, callErr := TryIOBluetoothIsFileAppleDesignatedPIMData(inFileName)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothL2CAPChannelRegisterForChannelCloseNotification func(channel IOBluetoothL2CAPChannelRef, callback IOBluetoothUserNotificationCallback, inRefCon unsafe.Pointer) IOBluetoothUserNotificationRef
var _iOBluetoothL2CAPChannelRegisterForChannelCloseNotificationErr error

// TryIOBluetoothL2CAPChannelRegisterForChannelCloseNotification is like [IOBluetoothL2CAPChannelRegisterForChannelCloseNotification] but returns an error
// instead of panicking if IOBluetoothL2CAPChannelRegisterForChannelCloseNotification is unavailable at run time.
func TryIOBluetoothL2CAPChannelRegisterForChannelCloseNotification(channel IOBluetoothL2CAPChannelRef, callback IOBluetoothUserNotificationCallback, inRefCon unsafe.Pointer) (IOBluetoothUserNotificationRef, error) {
	if _iOBluetoothL2CAPChannelRegisterForChannelCloseNotification == nil {
		return *new(IOBluetoothUserNotificationRef), symbolCallError("IOBluetoothL2CAPChannelRegisterForChannelCloseNotification", "", _iOBluetoothL2CAPChannelRegisterForChannelCloseNotificationErr)
	}
	return _iOBluetoothL2CAPChannelRegisterForChannelCloseNotification(channel, callback, inRefCon), nil
}

// IOBluetoothL2CAPChannelRegisterForChannelCloseNotification allows a client to register for a channel close notification.
//
// It panics if IOBluetoothL2CAPChannelRegisterForChannelCloseNotification is unavailable at run time;
// use [TryIOBluetoothL2CAPChannelRegisterForChannelCloseNotification] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothL2CAPChannelRegisterForChannelCloseNotification(_:_:_:)
func IOBluetoothL2CAPChannelRegisterForChannelCloseNotification(channel IOBluetoothL2CAPChannelRef, callback IOBluetoothUserNotificationCallback, inRefCon unsafe.Pointer) IOBluetoothUserNotificationRef {
	result, callErr := TryIOBluetoothL2CAPChannelRegisterForChannelCloseNotification(channel, callback, inRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothNSStringFromDeviceAddressSymbol uintptr
var _iOBluetoothNSStringFromDeviceAddressErr error

// TryIOBluetoothNSStringFromDeviceAddress is like [IOBluetoothNSStringFromDeviceAddress] but returns an error
// instead of panicking if IOBluetoothNSStringFromDeviceAddress is unavailable at run time.
func TryIOBluetoothNSStringFromDeviceAddress(deviceAddress *BluetoothDeviceAddress) (*foundation.NSString, error) {
	if _iOBluetoothNSStringFromDeviceAddressSymbol == 0 {
		return nil, symbolCallError("IOBluetoothNSStringFromDeviceAddress", "", _iOBluetoothNSStringFromDeviceAddressErr)
	}
	_r1 := appleffi.Call1(_iOBluetoothNSStringFromDeviceAddressSymbol, uintptr(unsafe.Pointer(deviceAddress)))
	return *(*(*foundation.NSString))(unsafe.Pointer(&_r1)), nil
}

// IOBluetoothNSStringFromDeviceAddress convenience routine to take a device address structure and create an NSString.
//
// It panics if IOBluetoothNSStringFromDeviceAddress is unavailable at run time;
// use [TryIOBluetoothNSStringFromDeviceAddress] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothNSStringFromDeviceAddress(_:)
func IOBluetoothNSStringFromDeviceAddress(deviceAddress *BluetoothDeviceAddress) *foundation.NSString {
	result, callErr := TryIOBluetoothNSStringFromDeviceAddress(deviceAddress)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothNSStringFromDeviceAddressColonSymbol uintptr
var _iOBluetoothNSStringFromDeviceAddressColonErr error

// TryIOBluetoothNSStringFromDeviceAddressColon is like [IOBluetoothNSStringFromDeviceAddressColon] but returns an error
// instead of panicking if IOBluetoothNSStringFromDeviceAddressColon is unavailable at run time.
func TryIOBluetoothNSStringFromDeviceAddressColon(deviceAddress *BluetoothDeviceAddress) (*foundation.NSString, error) {
	if _iOBluetoothNSStringFromDeviceAddressColonSymbol == 0 {
		return nil, symbolCallError("IOBluetoothNSStringFromDeviceAddressColon", "", _iOBluetoothNSStringFromDeviceAddressColonErr)
	}
	_r1 := appleffi.Call1(_iOBluetoothNSStringFromDeviceAddressColonSymbol, uintptr(unsafe.Pointer(deviceAddress)))
	return *(*(*foundation.NSString))(unsafe.Pointer(&_r1)), nil
}

// IOBluetoothNSStringFromDeviceAddressColon.
//
// It panics if IOBluetoothNSStringFromDeviceAddressColon is unavailable at run time;
// use [TryIOBluetoothNSStringFromDeviceAddressColon] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothNSStringFromDeviceAddressColon(_:)
func IOBluetoothNSStringFromDeviceAddressColon(deviceAddress *BluetoothDeviceAddress) *foundation.NSString {
	result, callErr := TryIOBluetoothNSStringFromDeviceAddressColon(deviceAddress)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothNSStringToDeviceAddressSymbol uintptr
var _iOBluetoothNSStringToDeviceAddressErr error

// TryIOBluetoothNSStringToDeviceAddress is like [IOBluetoothNSStringToDeviceAddress] but returns an error
// instead of panicking if IOBluetoothNSStringToDeviceAddress is unavailable at run time.
func TryIOBluetoothNSStringToDeviceAddress(inNameString *foundation.NSString, outDeviceAddress *BluetoothDeviceAddress) (int32, error) {
	if _iOBluetoothNSStringToDeviceAddressSymbol == 0 {
		return 0, symbolCallError("IOBluetoothNSStringToDeviceAddress", "", _iOBluetoothNSStringToDeviceAddressErr)
	}
	_r1 := appleffi.Call2(_iOBluetoothNSStringToDeviceAddressSymbol, uintptr(unsafe.Pointer(inNameString)), uintptr(unsafe.Pointer(outDeviceAddress)))
	return int32(_r1), nil
}

// IOBluetoothNSStringToDeviceAddress convenience routine to take an NSString and turn it into a BluetoothDeviceAddress structure.
//
// It panics if IOBluetoothNSStringToDeviceAddress is unavailable at run time;
// use [TryIOBluetoothNSStringToDeviceAddress] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothNSStringToDeviceAddress(_:_:)
func IOBluetoothNSStringToDeviceAddress(inNameString *foundation.NSString, outDeviceAddress *BluetoothDeviceAddress) int32 {
	result, callErr := TryIOBluetoothNSStringToDeviceAddress(inNameString, outDeviceAddress)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothNumberOfAvailableHIDDevicesSymbol uintptr
var _iOBluetoothNumberOfAvailableHIDDevicesErr error

// TryIOBluetoothNumberOfAvailableHIDDevices is like [IOBluetoothNumberOfAvailableHIDDevices] but returns an error
// instead of panicking if IOBluetoothNumberOfAvailableHIDDevices is unavailable at run time.
func TryIOBluetoothNumberOfAvailableHIDDevices() (int, error) {
	if _iOBluetoothNumberOfAvailableHIDDevicesSymbol == 0 {
		return 0, symbolCallError("IOBluetoothNumberOfAvailableHIDDevices", "", _iOBluetoothNumberOfAvailableHIDDevicesErr)
	}
	_r1 := appleffi.Call0(_iOBluetoothNumberOfAvailableHIDDevicesSymbol)
	return int(_r1), nil
}

// IOBluetoothNumberOfAvailableHIDDevices returns total number of HID devices on the system (Bluetooth + USB)
//
// It panics if IOBluetoothNumberOfAvailableHIDDevices is unavailable at run time;
// use [TryIOBluetoothNumberOfAvailableHIDDevices] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothNumberOfAvailableHIDDevices()
func IOBluetoothNumberOfAvailableHIDDevices() int {
	result, callErr := TryIOBluetoothNumberOfAvailableHIDDevices()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothNumberOfKeyboardHIDDevicesSymbol uintptr
var _iOBluetoothNumberOfKeyboardHIDDevicesErr error

// TryIOBluetoothNumberOfKeyboardHIDDevices is like [IOBluetoothNumberOfKeyboardHIDDevices] but returns an error
// instead of panicking if IOBluetoothNumberOfKeyboardHIDDevices is unavailable at run time.
func TryIOBluetoothNumberOfKeyboardHIDDevices() (int, error) {
	if _iOBluetoothNumberOfKeyboardHIDDevicesSymbol == 0 {
		return 0, symbolCallError("IOBluetoothNumberOfKeyboardHIDDevices", "", _iOBluetoothNumberOfKeyboardHIDDevicesErr)
	}
	_r1 := appleffi.Call0(_iOBluetoothNumberOfKeyboardHIDDevicesSymbol)
	return int(_r1), nil
}

// IOBluetoothNumberOfKeyboardHIDDevices returns number of keyboard HID devices on the system (Bluetooth + USB)
//
// It panics if IOBluetoothNumberOfKeyboardHIDDevices is unavailable at run time;
// use [TryIOBluetoothNumberOfKeyboardHIDDevices] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothNumberOfKeyboardHIDDevices()
func IOBluetoothNumberOfKeyboardHIDDevices() int {
	result, callErr := TryIOBluetoothNumberOfKeyboardHIDDevices()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothNumberOfPointingHIDDevicesSymbol uintptr
var _iOBluetoothNumberOfPointingHIDDevicesErr error

// TryIOBluetoothNumberOfPointingHIDDevices is like [IOBluetoothNumberOfPointingHIDDevices] but returns an error
// instead of panicking if IOBluetoothNumberOfPointingHIDDevices is unavailable at run time.
func TryIOBluetoothNumberOfPointingHIDDevices() (int, error) {
	if _iOBluetoothNumberOfPointingHIDDevicesSymbol == 0 {
		return 0, symbolCallError("IOBluetoothNumberOfPointingHIDDevices", "", _iOBluetoothNumberOfPointingHIDDevicesErr)
	}
	_r1 := appleffi.Call0(_iOBluetoothNumberOfPointingHIDDevicesSymbol)
	return int(_r1), nil
}

// IOBluetoothNumberOfPointingHIDDevices returns number of “pointing” HID devices on the system (Bluetooth + USB)
//
// It panics if IOBluetoothNumberOfPointingHIDDevices is unavailable at run time;
// use [TryIOBluetoothNumberOfPointingHIDDevices] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothNumberOfPointingHIDDevices()
func IOBluetoothNumberOfPointingHIDDevices() int {
	result, callErr := TryIOBluetoothNumberOfPointingHIDDevices()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothNumberOfTabletHIDDevicesSymbol uintptr
var _iOBluetoothNumberOfTabletHIDDevicesErr error

// TryIOBluetoothNumberOfTabletHIDDevices is like [IOBluetoothNumberOfTabletHIDDevices] but returns an error
// instead of panicking if IOBluetoothNumberOfTabletHIDDevices is unavailable at run time.
func TryIOBluetoothNumberOfTabletHIDDevices() (int, error) {
	if _iOBluetoothNumberOfTabletHIDDevicesSymbol == 0 {
		return 0, symbolCallError("IOBluetoothNumberOfTabletHIDDevices", "", _iOBluetoothNumberOfTabletHIDDevicesErr)
	}
	_r1 := appleffi.Call0(_iOBluetoothNumberOfTabletHIDDevicesSymbol)
	return int(_r1), nil
}

// IOBluetoothNumberOfTabletHIDDevices returns number of “Tablet” HID devices on the system (Bluetooth + USB)
//
// It panics if IOBluetoothNumberOfTabletHIDDevices is unavailable at run time;
// use [TryIOBluetoothNumberOfTabletHIDDevices] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothNumberOfTabletHIDDevices()
func IOBluetoothNumberOfTabletHIDDevices() int {
	result, callErr := TryIOBluetoothNumberOfTabletHIDDevices()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber func(inDeviceRef IOBluetoothDeviceRef, inChannelID kernel.BluetoothRFCOMMChannelID, outSessionRef *OBEXSessionRef) OBEXError
var _iOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumberErr error

// TryIOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber is like [IOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber] but returns an error
// instead of panicking if IOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber is unavailable at run time.
func TryIOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber(inDeviceRef IOBluetoothDeviceRef, inChannelID kernel.BluetoothRFCOMMChannelID, outSessionRef *OBEXSessionRef) (OBEXError, error) {
	if _iOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber == nil {
		return *new(OBEXError), symbolCallError("IOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber", "10.0", _iOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumberErr)
	}
	return _iOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber(inDeviceRef, inChannelID, outSessionRef), nil
}

// IOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber create an OBEX session with a device ref and an RFCOMM channel ID.
//
// It panics if IOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber is unavailable at run time;
// use [TryIOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber
func IOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber(inDeviceRef IOBluetoothDeviceRef, inChannelID kernel.BluetoothRFCOMMChannelID, outSessionRef *OBEXSessionRef) OBEXError {
	result, callErr := TryIOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber(inDeviceRef, inChannelID, outSessionRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef func(inSDPServiceRef IOBluetoothSDPServiceRecordRef, outSessionRef *OBEXSessionRef) OBEXError
var _iOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRefErr error

// TryIOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef is like [IOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef] but returns an error
// instead of panicking if IOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef is unavailable at run time.
func TryIOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef(inSDPServiceRef IOBluetoothSDPServiceRecordRef, outSessionRef *OBEXSessionRef) (OBEXError, error) {
	if _iOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef == nil {
		return *new(OBEXError), symbolCallError("IOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef", "10.0", _iOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRefErr)
	}
	return _iOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef(inSDPServiceRef, outSessionRef), nil
}

// IOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef create an OBEX session with a service ref, usually obtained from the device browser.
//
// It panics if IOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef is unavailable at run time;
// use [TryIOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef
func IOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef(inSDPServiceRef IOBluetoothSDPServiceRecordRef, outSessionRef *OBEXSessionRef) OBEXError {
	result, callErr := TryIOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef(inSDPServiceRef, outSessionRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel func(inRFCOMMChannelRef IOBluetoothRFCOMMChannelRef, inCallback OBEXSessionEventCallback, inUserRefCon uintptr, outSessionRef *OBEXSessionRef) OBEXError
var _iOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannelErr error

// TryIOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel is like [IOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel] but returns an error
// instead of panicking if IOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel is unavailable at run time.
func TryIOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel(inRFCOMMChannelRef IOBluetoothRFCOMMChannelRef, inCallback OBEXSessionEventCallback, inUserRefCon uintptr, outSessionRef *OBEXSessionRef) (OBEXError, error) {
	if _iOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel == nil {
		return *new(OBEXError), symbolCallError("IOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel", "10.0", _iOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannelErr)
	}
	return _iOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel(inRFCOMMChannelRef, inCallback, inUserRefCon, outSessionRef), nil
}

// IOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel create an OBEX session with an IOBluetoothRFCOMMchannel.
//
// It panics if IOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel is unavailable at run time;
// use [TryIOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel
func IOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel(inRFCOMMChannelRef IOBluetoothRFCOMMChannelRef, inCallback OBEXSessionEventCallback, inUserRefCon uintptr, outSessionRef *OBEXSessionRef) OBEXError {
	result, callErr := TryIOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel(inRFCOMMChannelRef, inCallback, inUserRefCon, outSessionRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothOBEXSessionOpenTransportConnection func(inSessionRef OBEXSessionRef, inCallback IOBluetoothOBEXSessionOpenConnectionCallback, inUserRefCon uintptr) OBEXError
var _iOBluetoothOBEXSessionOpenTransportConnectionErr error

// TryIOBluetoothOBEXSessionOpenTransportConnection is like [IOBluetoothOBEXSessionOpenTransportConnection] but returns an error
// instead of panicking if IOBluetoothOBEXSessionOpenTransportConnection is unavailable at run time.
func TryIOBluetoothOBEXSessionOpenTransportConnection(inSessionRef OBEXSessionRef, inCallback IOBluetoothOBEXSessionOpenConnectionCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _iOBluetoothOBEXSessionOpenTransportConnection == nil {
		return *new(OBEXError), symbolCallError("IOBluetoothOBEXSessionOpenTransportConnection", "10.0", _iOBluetoothOBEXSessionOpenTransportConnectionErr)
	}
	return _iOBluetoothOBEXSessionOpenTransportConnection(inSessionRef, inCallback, inUserRefCon), nil
}

// IOBluetoothOBEXSessionOpenTransportConnection.
//
// It panics if IOBluetoothOBEXSessionOpenTransportConnection is unavailable at run time;
// use [TryIOBluetoothOBEXSessionOpenTransportConnection] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothOBEXSessionOpenTransportConnection
func IOBluetoothOBEXSessionOpenTransportConnection(inSessionRef OBEXSessionRef, inCallback IOBluetoothOBEXSessionOpenConnectionCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryIOBluetoothOBEXSessionOpenTransportConnection(inSessionRef, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothPackDataList func(ioBuffer unsafe.Pointer, inFormat string, inArgs kernel.Va_list) int
var _iOBluetoothPackDataListErr error

// TryIOBluetoothPackDataList is like [IOBluetoothPackDataList] but returns an error
// instead of panicking if IOBluetoothPackDataList is unavailable at run time.
func TryIOBluetoothPackDataList(ioBuffer unsafe.Pointer, inFormat string, inArgs kernel.Va_list) (int, error) {
	if _iOBluetoothPackDataList == nil {
		return 0, symbolCallError("IOBluetoothPackDataList", "", _iOBluetoothPackDataListErr)
	}
	return _iOBluetoothPackDataList(ioBuffer, inFormat, inArgs), nil
}

// IOBluetoothPackDataList.
//
// It panics if IOBluetoothPackDataList is unavailable at run time;
// use [TryIOBluetoothPackDataList] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothPackDataList(_:_:_:)
func IOBluetoothPackDataList(ioBuffer unsafe.Pointer, inFormat string, inArgs kernel.Va_list) int {
	result, callErr := TryIOBluetoothPackDataList(ioBuffer, inFormat, inArgs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothRemoveIgnoredHIDDevice func(device IOBluetoothDeviceRef)
var _iOBluetoothRemoveIgnoredHIDDeviceErr error

// TryIOBluetoothRemoveIgnoredHIDDevice is like [IOBluetoothRemoveIgnoredHIDDevice] but returns an error
// instead of panicking if IOBluetoothRemoveIgnoredHIDDevice is unavailable at run time.
func TryIOBluetoothRemoveIgnoredHIDDevice(device IOBluetoothDeviceRef) error {
	if _iOBluetoothRemoveIgnoredHIDDevice == nil {
		return symbolCallError("IOBluetoothRemoveIgnoredHIDDevice", "", _iOBluetoothRemoveIgnoredHIDDeviceErr)
	}
	_iOBluetoothRemoveIgnoredHIDDevice(device)
	return nil
}

// IOBluetoothRemoveIgnoredHIDDevice the counterpart to the above IOBluetoothIgnoreHIDDevice() API.
//
// It panics if IOBluetoothRemoveIgnoredHIDDevice is unavailable at run time;
// use [TryIOBluetoothRemoveIgnoredHIDDevice] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothRemoveIgnoredHIDDevice(_:)
func IOBluetoothRemoveIgnoredHIDDevice(device IOBluetoothDeviceRef) {
	if callErr := TryIOBluetoothRemoveIgnoredHIDDevice(device); callErr != nil {
		panic(callErr)
	}
}

var _iOBluetoothRemoveSCOAudioDevice func(device IOBluetoothDeviceRef) int32
var _iOBluetoothRemoveSCOAudioDeviceErr error

// TryIOBluetoothRemoveSCOAudioDevice is like [IOBluetoothRemoveSCOAudioDevice] but returns an error
// instead of panicking if IOBluetoothRemoveSCOAudioDevice is unavailable at run time.
func TryIOBluetoothRemoveSCOAudioDevice(device IOBluetoothDeviceRef) (int32, error) {
	if _iOBluetoothRemoveSCOAudioDevice == nil {
		return 0, symbolCallError("IOBluetoothRemoveSCOAudioDevice", "10.0", _iOBluetoothRemoveSCOAudioDeviceErr)
	}
	return _iOBluetoothRemoveSCOAudioDevice(device), nil
}

// IOBluetoothRemoveSCOAudioDevice removes a persistent audio driver for a device that had already been added using IOBluetoothAddAudioDevice().
//
// It panics if IOBluetoothRemoveSCOAudioDevice is unavailable at run time;
// use [TryIOBluetoothRemoveSCOAudioDevice] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothRemoveSCOAudioDevice
func IOBluetoothRemoveSCOAudioDevice(device IOBluetoothDeviceRef) int32 {
	result, callErr := TryIOBluetoothRemoveSCOAudioDevice(device)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothUnpackDataList func(inBufferSize uint, inBuffer unsafe.Pointer, inFormat *byte, inArgs kernel.Va_list) int
var _iOBluetoothUnpackDataListErr error

// TryIOBluetoothUnpackDataList is like [IOBluetoothUnpackDataList] but returns an error
// instead of panicking if IOBluetoothUnpackDataList is unavailable at run time.
func TryIOBluetoothUnpackDataList(inBufferSize uint, inBuffer unsafe.Pointer, inFormat *byte, inArgs kernel.Va_list) (int, error) {
	if _iOBluetoothUnpackDataList == nil {
		return 0, symbolCallError("IOBluetoothUnpackDataList", "", _iOBluetoothUnpackDataListErr)
	}
	return _iOBluetoothUnpackDataList(inBufferSize, inBuffer, inFormat, inArgs), nil
}

// IOBluetoothUnpackDataList.
//
// It panics if IOBluetoothUnpackDataList is unavailable at run time;
// use [TryIOBluetoothUnpackDataList] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothUnpackDataList(_:_:_:_:)
func IOBluetoothUnpackDataList(inBufferSize uint, inBuffer unsafe.Pointer, inFormat *byte, inArgs kernel.Va_list) int {
	result, callErr := TryIOBluetoothUnpackDataList(inBufferSize, inBuffer, inFormat, inArgs)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOBluetoothUserNotificationUnregister func(notificationRef IOBluetoothUserNotificationRef)
var _iOBluetoothUserNotificationUnregisterErr error

// TryIOBluetoothUserNotificationUnregister is like [IOBluetoothUserNotificationUnregister] but returns an error
// instead of panicking if IOBluetoothUserNotificationUnregister is unavailable at run time.
func TryIOBluetoothUserNotificationUnregister(notificationRef IOBluetoothUserNotificationRef) error {
	if _iOBluetoothUserNotificationUnregister == nil {
		return symbolCallError("IOBluetoothUserNotificationUnregister", "", _iOBluetoothUserNotificationUnregisterErr)
	}
	_iOBluetoothUserNotificationUnregister(notificationRef)
	return nil
}

// IOBluetoothUserNotificationUnregister unregisters the target notification.
//
// It panics if IOBluetoothUserNotificationUnregister is unavailable at run time;
// use [TryIOBluetoothUserNotificationUnregister] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/IOBluetoothUserNotificationUnregister(_:)
func IOBluetoothUserNotificationUnregister(notificationRef IOBluetoothUserNotificationRef) {
	if callErr := TryIOBluetoothUserNotificationUnregister(notificationRef); callErr != nil {
		panic(callErr)
	}
}

var _oBEXAddApplicationParameterHeaderSymbol uintptr
var _oBEXAddApplicationParameterHeaderErr error

// TryOBEXAddApplicationParameterHeader is like [OBEXAddApplicationParameterHeader] but returns an error
// instead of panicking if OBEXAddApplicationParameterHeader is unavailable at run time.
func TryOBEXAddApplicationParameterHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddApplicationParameterHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddApplicationParameterHeader", "", _oBEXAddApplicationParameterHeaderErr)
	}
	_r1 := appleffi.Call3(_oBEXAddApplicationParameterHeaderSymbol, uintptr(inHeaderData), uintptr(inHeaderDataLength), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddApplicationParameterHeader add bytes representing an application parameter to a dictionary of OBEX headers.
//
// It panics if OBEXAddApplicationParameterHeader is unavailable at run time;
// use [TryOBEXAddApplicationParameterHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddApplicationParameterHeader(_:_:_:)
func OBEXAddApplicationParameterHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddApplicationParameterHeader(inHeaderData, inHeaderDataLength, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddAuthorizationChallengeHeaderSymbol uintptr
var _oBEXAddAuthorizationChallengeHeaderErr error

// TryOBEXAddAuthorizationChallengeHeader is like [OBEXAddAuthorizationChallengeHeader] but returns an error
// instead of panicking if OBEXAddAuthorizationChallengeHeader is unavailable at run time.
func TryOBEXAddAuthorizationChallengeHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddAuthorizationChallengeHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddAuthorizationChallengeHeader", "", _oBEXAddAuthorizationChallengeHeaderErr)
	}
	_r1 := appleffi.Call3(_oBEXAddAuthorizationChallengeHeaderSymbol, uintptr(inHeaderData), uintptr(inHeaderDataLength), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddAuthorizationChallengeHeader add an authorization challenge header to a dictionary of OBEXheaders.
//
// It panics if OBEXAddAuthorizationChallengeHeader is unavailable at run time;
// use [TryOBEXAddAuthorizationChallengeHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddAuthorizationChallengeHeader(_:_:_:)
func OBEXAddAuthorizationChallengeHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddAuthorizationChallengeHeader(inHeaderData, inHeaderDataLength, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddAuthorizationResponseHeaderSymbol uintptr
var _oBEXAddAuthorizationResponseHeaderErr error

// TryOBEXAddAuthorizationResponseHeader is like [OBEXAddAuthorizationResponseHeader] but returns an error
// instead of panicking if OBEXAddAuthorizationResponseHeader is unavailable at run time.
func TryOBEXAddAuthorizationResponseHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddAuthorizationResponseHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddAuthorizationResponseHeader", "", _oBEXAddAuthorizationResponseHeaderErr)
	}
	_r1 := appleffi.Call3(_oBEXAddAuthorizationResponseHeaderSymbol, uintptr(inHeaderData), uintptr(inHeaderDataLength), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddAuthorizationResponseHeader add an authorization Response header to a dictionary of OBEXheaders.
//
// It panics if OBEXAddAuthorizationResponseHeader is unavailable at run time;
// use [TryOBEXAddAuthorizationResponseHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddAuthorizationResponseHeader(_:_:_:)
func OBEXAddAuthorizationResponseHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddAuthorizationResponseHeader(inHeaderData, inHeaderDataLength, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddBodyHeaderSymbol uintptr
var _oBEXAddBodyHeaderErr error

// TryOBEXAddBodyHeader is like [OBEXAddBodyHeader] but returns an error
// instead of panicking if OBEXAddBodyHeader is unavailable at run time.
func TryOBEXAddBodyHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, isEndOfBody bool, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddBodyHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddBodyHeader", "", _oBEXAddBodyHeaderErr)
	}
	_r1 := appleffi.Call4(_oBEXAddBodyHeaderSymbol, uintptr(inHeaderData), uintptr(inHeaderDataLength), ffiBoolToUintptr(isEndOfBody), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddBodyHeader add bytes of data to a dictionary of OBEXheaders.
//
// It panics if OBEXAddBodyHeader is unavailable at run time;
// use [TryOBEXAddBodyHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddBodyHeader(_:_:_:_:)
func OBEXAddBodyHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, isEndOfBody bool, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddBodyHeader(inHeaderData, inHeaderDataLength, isEndOfBody, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddByteSequenceHeaderSymbol uintptr
var _oBEXAddByteSequenceHeaderErr error

// TryOBEXAddByteSequenceHeader is like [OBEXAddByteSequenceHeader] but returns an error
// instead of panicking if OBEXAddByteSequenceHeader is unavailable at run time.
func TryOBEXAddByteSequenceHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddByteSequenceHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddByteSequenceHeader", "", _oBEXAddByteSequenceHeaderErr)
	}
	_r1 := appleffi.Call3(_oBEXAddByteSequenceHeaderSymbol, uintptr(inHeaderData), uintptr(inHeaderDataLength), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddByteSequenceHeader add a byte sequence header to a dictionary of OBEXheaders.
//
// It panics if OBEXAddByteSequenceHeader is unavailable at run time;
// use [TryOBEXAddByteSequenceHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddByteSequenceHeader(_:_:_:)
func OBEXAddByteSequenceHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddByteSequenceHeader(inHeaderData, inHeaderDataLength, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddConnectionIDHeaderSymbol uintptr
var _oBEXAddConnectionIDHeaderErr error

// TryOBEXAddConnectionIDHeader is like [OBEXAddConnectionIDHeader] but returns an error
// instead of panicking if OBEXAddConnectionIDHeader is unavailable at run time.
func TryOBEXAddConnectionIDHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddConnectionIDHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddConnectionIDHeader", "", _oBEXAddConnectionIDHeaderErr)
	}
	_r1 := appleffi.Call3(_oBEXAddConnectionIDHeaderSymbol, uintptr(inHeaderData), uintptr(inHeaderDataLength), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddConnectionIDHeader add bytes representing a connection ID to a dictionary of OBEX headers.
//
// It panics if OBEXAddConnectionIDHeader is unavailable at run time;
// use [TryOBEXAddConnectionIDHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddConnectionIDHeader(_:_:_:)
func OBEXAddConnectionIDHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddConnectionIDHeader(inHeaderData, inHeaderDataLength, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddCountHeaderSymbol uintptr
var _oBEXAddCountHeaderErr error

// TryOBEXAddCountHeader is like [OBEXAddCountHeader] but returns an error
// instead of panicking if OBEXAddCountHeader is unavailable at run time.
func TryOBEXAddCountHeader(count uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddCountHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddCountHeader", "", _oBEXAddCountHeaderErr)
	}
	_r1 := appleffi.Call2(_oBEXAddCountHeaderSymbol, uintptr(count), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddCountHeader add a CFStringRef to a dictionary of OBEXheaders.
//
// It panics if OBEXAddCountHeader is unavailable at run time;
// use [TryOBEXAddCountHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddCountHeader(_:_:)
func OBEXAddCountHeader(count uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddCountHeader(count, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddDescriptionHeaderSymbol uintptr
var _oBEXAddDescriptionHeaderErr error

// TryOBEXAddDescriptionHeader is like [OBEXAddDescriptionHeader] but returns an error
// instead of panicking if OBEXAddDescriptionHeader is unavailable at run time.
func TryOBEXAddDescriptionHeader(description corefoundation.CFStringRef, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddDescriptionHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddDescriptionHeader", "", _oBEXAddDescriptionHeaderErr)
	}
	_r1 := appleffi.Call2(_oBEXAddDescriptionHeaderSymbol, uintptr(description), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddDescriptionHeader add a CFStringRef to a dictionary of OBEXheaders.
//
// It panics if OBEXAddDescriptionHeader is unavailable at run time;
// use [TryOBEXAddDescriptionHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddDescriptionHeader(_:_:)
func OBEXAddDescriptionHeader(description corefoundation.CFStringRef, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddDescriptionHeader(description, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddHTTPHeaderSymbol uintptr
var _oBEXAddHTTPHeaderErr error

// TryOBEXAddHTTPHeader is like [OBEXAddHTTPHeader] but returns an error
// instead of panicking if OBEXAddHTTPHeader is unavailable at run time.
func TryOBEXAddHTTPHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddHTTPHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddHTTPHeader", "", _oBEXAddHTTPHeaderErr)
	}
	_r1 := appleffi.Call3(_oBEXAddHTTPHeaderSymbol, uintptr(inHeaderData), uintptr(inHeaderDataLength), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddHTTPHeader add bytes of data to a dictionary of OBEXheaders.
//
// It panics if OBEXAddHTTPHeader is unavailable at run time;
// use [TryOBEXAddHTTPHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddHTTPHeader(_:_:_:)
func OBEXAddHTTPHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddHTTPHeader(inHeaderData, inHeaderDataLength, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddLengthHeaderSymbol uintptr
var _oBEXAddLengthHeaderErr error

// TryOBEXAddLengthHeader is like [OBEXAddLengthHeader] but returns an error
// instead of panicking if OBEXAddLengthHeader is unavailable at run time.
func TryOBEXAddLengthHeader(length uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddLengthHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddLengthHeader", "", _oBEXAddLengthHeaderErr)
	}
	_r1 := appleffi.Call2(_oBEXAddLengthHeaderSymbol, uintptr(length), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddLengthHeader add a CFStringRef to a dictionary of OBEXheaders.
//
// It panics if OBEXAddLengthHeader is unavailable at run time;
// use [TryOBEXAddLengthHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddLengthHeader(_:_:)
func OBEXAddLengthHeader(length uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddLengthHeader(length, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddNameHeaderSymbol uintptr
var _oBEXAddNameHeaderErr error

// TryOBEXAddNameHeader is like [OBEXAddNameHeader] but returns an error
// instead of panicking if OBEXAddNameHeader is unavailable at run time.
func TryOBEXAddNameHeader(name corefoundation.CFStringRef, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddNameHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddNameHeader", "", _oBEXAddNameHeaderErr)
	}
	_r1 := appleffi.Call2(_oBEXAddNameHeaderSymbol, uintptr(name), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddNameHeader add a CFStringRef to a dictionary of OBEXheaders.
//
// It panics if OBEXAddNameHeader is unavailable at run time;
// use [TryOBEXAddNameHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddNameHeader(_:_:)
func OBEXAddNameHeader(name corefoundation.CFStringRef, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddNameHeader(name, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddObjectClassHeaderSymbol uintptr
var _oBEXAddObjectClassHeaderErr error

// TryOBEXAddObjectClassHeader is like [OBEXAddObjectClassHeader] but returns an error
// instead of panicking if OBEXAddObjectClassHeader is unavailable at run time.
func TryOBEXAddObjectClassHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddObjectClassHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddObjectClassHeader", "", _oBEXAddObjectClassHeaderErr)
	}
	_r1 := appleffi.Call3(_oBEXAddObjectClassHeaderSymbol, uintptr(inHeaderData), uintptr(inHeaderDataLength), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddObjectClassHeader add an object class header to a dictionary of OBEXheaders.
//
// It panics if OBEXAddObjectClassHeader is unavailable at run time;
// use [TryOBEXAddObjectClassHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddObjectClassHeader(_:_:_:)
func OBEXAddObjectClassHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddObjectClassHeader(inHeaderData, inHeaderDataLength, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddTargetHeaderSymbol uintptr
var _oBEXAddTargetHeaderErr error

// TryOBEXAddTargetHeader is like [OBEXAddTargetHeader] but returns an error
// instead of panicking if OBEXAddTargetHeader is unavailable at run time.
func TryOBEXAddTargetHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddTargetHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddTargetHeader", "", _oBEXAddTargetHeaderErr)
	}
	_r1 := appleffi.Call3(_oBEXAddTargetHeaderSymbol, uintptr(inHeaderData), uintptr(inHeaderDataLength), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddTargetHeader add bytes of data to a dictionary of OBEXheaders.
//
// It panics if OBEXAddTargetHeader is unavailable at run time;
// use [TryOBEXAddTargetHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddTargetHeader(_:_:_:)
func OBEXAddTargetHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddTargetHeader(inHeaderData, inHeaderDataLength, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddTime4ByteHeaderSymbol uintptr
var _oBEXAddTime4ByteHeaderErr error

// TryOBEXAddTime4ByteHeader is like [OBEXAddTime4ByteHeader] but returns an error
// instead of panicking if OBEXAddTime4ByteHeader is unavailable at run time.
func TryOBEXAddTime4ByteHeader(time4Byte uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddTime4ByteHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddTime4ByteHeader", "", _oBEXAddTime4ByteHeaderErr)
	}
	_r1 := appleffi.Call2(_oBEXAddTime4ByteHeaderSymbol, uintptr(time4Byte), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddTime4ByteHeader add a CFStringRef to a dictionary of OBEXheaders.
//
// It panics if OBEXAddTime4ByteHeader is unavailable at run time;
// use [TryOBEXAddTime4ByteHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddTime4ByteHeader(_:_:)
func OBEXAddTime4ByteHeader(time4Byte uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddTime4ByteHeader(time4Byte, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddTimeISOHeaderSymbol uintptr
var _oBEXAddTimeISOHeaderErr error

// TryOBEXAddTimeISOHeader is like [OBEXAddTimeISOHeader] but returns an error
// instead of panicking if OBEXAddTimeISOHeader is unavailable at run time.
func TryOBEXAddTimeISOHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddTimeISOHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddTimeISOHeader", "", _oBEXAddTimeISOHeaderErr)
	}
	_r1 := appleffi.Call3(_oBEXAddTimeISOHeaderSymbol, uintptr(inHeaderData), uintptr(inHeaderDataLength), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddTimeISOHeader add bytes to a dictionary of OBEXheaders.
//
// It panics if OBEXAddTimeISOHeader is unavailable at run time;
// use [TryOBEXAddTimeISOHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddTimeISOHeader(_:_:_:)
func OBEXAddTimeISOHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddTimeISOHeader(inHeaderData, inHeaderDataLength, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddTypeHeaderSymbol uintptr
var _oBEXAddTypeHeaderErr error

// TryOBEXAddTypeHeader is like [OBEXAddTypeHeader] but returns an error
// instead of panicking if OBEXAddTypeHeader is unavailable at run time.
func TryOBEXAddTypeHeader(type_ corefoundation.CFStringRef, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddTypeHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddTypeHeader", "", _oBEXAddTypeHeaderErr)
	}
	_r1 := appleffi.Call2(_oBEXAddTypeHeaderSymbol, uintptr(type_), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddTypeHeader add a CFStringRef to a dictionary of OBEXheaders.
//
// It panics if OBEXAddTypeHeader is unavailable at run time;
// use [TryOBEXAddTypeHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddTypeHeader(_:_:)
func OBEXAddTypeHeader(type_ corefoundation.CFStringRef, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddTypeHeader(type_, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddUserDefinedHeaderSymbol uintptr
var _oBEXAddUserDefinedHeaderErr error

// TryOBEXAddUserDefinedHeader is like [OBEXAddUserDefinedHeader] but returns an error
// instead of panicking if OBEXAddUserDefinedHeader is unavailable at run time.
func TryOBEXAddUserDefinedHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddUserDefinedHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddUserDefinedHeader", "", _oBEXAddUserDefinedHeaderErr)
	}
	_r1 := appleffi.Call3(_oBEXAddUserDefinedHeaderSymbol, uintptr(inHeaderData), uintptr(inHeaderDataLength), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddUserDefinedHeader add a user-defined custom header to a dictionary of OBEXheaders.
//
// It panics if OBEXAddUserDefinedHeader is unavailable at run time;
// use [TryOBEXAddUserDefinedHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddUserDefinedHeader(_:_:_:)
func OBEXAddUserDefinedHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddUserDefinedHeader(inHeaderData, inHeaderDataLength, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXAddWhoHeaderSymbol uintptr
var _oBEXAddWhoHeaderErr error

// TryOBEXAddWhoHeader is like [OBEXAddWhoHeader] but returns an error
// instead of panicking if OBEXAddWhoHeader is unavailable at run time.
func TryOBEXAddWhoHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) (OBEXError, error) {
	if _oBEXAddWhoHeaderSymbol == 0 {
		return *new(OBEXError), symbolCallError("OBEXAddWhoHeader", "", _oBEXAddWhoHeaderErr)
	}
	_r1 := appleffi.Call3(_oBEXAddWhoHeaderSymbol, uintptr(inHeaderData), uintptr(inHeaderDataLength), uintptr(dictRef))
	return OBEXError(_r1), nil
}

// OBEXAddWhoHeader add bytes of data to a dictionary of OBEXheaders.
//
// It panics if OBEXAddWhoHeader is unavailable at run time;
// use [TryOBEXAddWhoHeader] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXAddWhoHeader(_:_:_:)
func OBEXAddWhoHeader(inHeaderData unsafe.Pointer, inHeaderDataLength uint32, dictRef corefoundation.CFMutableDictionaryRef) OBEXError {
	result, callErr := TryOBEXAddWhoHeader(inHeaderData, inHeaderDataLength, dictRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXCreateVCardSymbol uintptr
var _oBEXCreateVCardErr error

// TryOBEXCreateVCard is like [OBEXCreateVCard] but returns an error
// instead of panicking if OBEXCreateVCard is unavailable at run time.
func TryOBEXCreateVCard(inFirstName unsafe.Pointer, inFirstNameLength uint32, inLastName unsafe.Pointer, inLastNameLength uint32, inFriendlyName unsafe.Pointer, inFriendlyNameLength uint32, inNameCharset unsafe.Pointer, inNameCharsetLength uint32, inHomePhone unsafe.Pointer, inHomePhoneLength uint32, inWorkPhone unsafe.Pointer, inWorkPhoneLength uint32, inCellPhone unsafe.Pointer, inCellPhoneLength uint32, inFaxPhone unsafe.Pointer, inFaxPhoneLength uint32, inEMailAddress unsafe.Pointer, inEMailAddressLength uint32, inEMailAddressCharset unsafe.Pointer, inEMailAddressCharsetLength uint32, inOrganization unsafe.Pointer, inOrganizationLength uint32, inOrganizationCharset unsafe.Pointer, inOrganizationCharsetLength uint32, inTitle unsafe.Pointer, inTitleLength uint32, inTitleCharset unsafe.Pointer, inTitleCharsetLength uint32) (corefoundation.CFDataRef, error) {
	if _oBEXCreateVCardSymbol == 0 {
		return *new(corefoundation.CFDataRef), symbolCallError("OBEXCreateVCard", "10.0", _oBEXCreateVCardErr)
	}
	var _args [appleffi.MaxArgs]uintptr
	var _pinner runtime.Pinner
	defer _pinner.Unpin()
	if inFirstName != nil {
		_pinner.Pin(inFirstName)
	}
	if inLastName != nil {
		_pinner.Pin(inLastName)
	}
	if inFriendlyName != nil {
		_pinner.Pin(inFriendlyName)
	}
	if inNameCharset != nil {
		_pinner.Pin(inNameCharset)
	}
	if inHomePhone != nil {
		_pinner.Pin(inHomePhone)
	}
	if inWorkPhone != nil {
		_pinner.Pin(inWorkPhone)
	}
	if inCellPhone != nil {
		_pinner.Pin(inCellPhone)
	}
	if inFaxPhone != nil {
		_pinner.Pin(inFaxPhone)
	}
	if inEMailAddress != nil {
		_pinner.Pin(inEMailAddress)
	}
	if inEMailAddressCharset != nil {
		_pinner.Pin(inEMailAddressCharset)
	}
	if inOrganization != nil {
		_pinner.Pin(inOrganization)
	}
	if inOrganizationCharset != nil {
		_pinner.Pin(inOrganizationCharset)
	}
	if inTitle != nil {
		_pinner.Pin(inTitle)
	}
	if inTitleCharset != nil {
		_pinner.Pin(inTitleCharset)
	}
	_args[0] = uintptr(inFirstName)
	_args[1] = uintptr(inFirstNameLength)
	_args[2] = uintptr(inLastName)
	_args[3] = uintptr(inLastNameLength)
	_args[4] = uintptr(inFriendlyName)
	_args[5] = uintptr(inFriendlyNameLength)
	_args[6] = uintptr(inNameCharset)
	_args[7] = uintptr(inNameCharsetLength)
	_args[8] = uintptr(inHomePhone)
	_args[9] = uintptr(inHomePhoneLength)
	_args[10] = uintptr(inWorkPhone)
	_args[11] = uintptr(inWorkPhoneLength)
	_args[12] = uintptr(inCellPhone)
	_args[13] = uintptr(inCellPhoneLength)
	_args[14] = uintptr(inFaxPhone)
	_args[15] = uintptr(inFaxPhoneLength)
	_args[16] = uintptr(inEMailAddress)
	_args[17] = uintptr(inEMailAddressLength)
	_args[18] = uintptr(inEMailAddressCharset)
	_args[19] = uintptr(inEMailAddressCharsetLength)
	_args[20] = uintptr(inOrganization)
	_args[21] = uintptr(inOrganizationLength)
	_args[22] = uintptr(inOrganizationCharset)
	_args[23] = uintptr(inOrganizationCharsetLength)
	_args[24] = uintptr(inTitle)
	_args[25] = uintptr(inTitleLength)
	_args[26] = uintptr(inTitleCharset)
	_args[27] = uintptr(inTitleCharsetLength)
	_r1, _, _ := appleffi.CallWidths(_oBEXCreateVCardSymbol, 28, &_args, 0, 0xcccccccccccccc)
	return corefoundation.CFDataRef(_r1), nil
}

// OBEXCreateVCard creates a formatted vCard, ready to be sent over OBEX or whatever.
//
// It panics if OBEXCreateVCard is unavailable at run time;
// use [TryOBEXCreateVCard] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXCreateVCard
func OBEXCreateVCard(inFirstName unsafe.Pointer, inFirstNameLength uint32, inLastName unsafe.Pointer, inLastNameLength uint32, inFriendlyName unsafe.Pointer, inFriendlyNameLength uint32, inNameCharset unsafe.Pointer, inNameCharsetLength uint32, inHomePhone unsafe.Pointer, inHomePhoneLength uint32, inWorkPhone unsafe.Pointer, inWorkPhoneLength uint32, inCellPhone unsafe.Pointer, inCellPhoneLength uint32, inFaxPhone unsafe.Pointer, inFaxPhoneLength uint32, inEMailAddress unsafe.Pointer, inEMailAddressLength uint32, inEMailAddressCharset unsafe.Pointer, inEMailAddressCharsetLength uint32, inOrganization unsafe.Pointer, inOrganizationLength uint32, inOrganizationCharset unsafe.Pointer, inOrganizationCharsetLength uint32, inTitle unsafe.Pointer, inTitleLength uint32, inTitleCharset unsafe.Pointer, inTitleCharsetLength uint32) corefoundation.CFDataRef {
	result, callErr := TryOBEXCreateVCard(inFirstName, inFirstNameLength, inLastName, inLastNameLength, inFriendlyName, inFriendlyNameLength, inNameCharset, inNameCharsetLength, inHomePhone, inHomePhoneLength, inWorkPhone, inWorkPhoneLength, inCellPhone, inCellPhoneLength, inFaxPhone, inFaxPhoneLength, inEMailAddress, inEMailAddressLength, inEMailAddressCharset, inEMailAddressCharsetLength, inOrganization, inOrganizationLength, inOrganizationCharset, inOrganizationCharsetLength, inTitle, inTitleLength, inTitleCharset, inTitleCharsetLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXCreateVEvent func(inCharset string, inCharsetLength uint32, inEncoding string, inEncodingLength uint32, inEventStartDate string, inEventStartDateLength uint32, inEventEndDate string, inEventEndDateLength uint32, inAlarmDate string, inAlarmDateLength uint32, inCategory string, inCategoryLength uint32, inSummary string, inSummaryLength uint32, inLocation string, inLocationLength uint32, inXIRMCLUID string, inXIRMCLUIDLength uint32) corefoundation.CFDataRef
var _oBEXCreateVEventErr error

// TryOBEXCreateVEvent is like [OBEXCreateVEvent] but returns an error
// instead of panicking if OBEXCreateVEvent is unavailable at run time.
func TryOBEXCreateVEvent(inCharset string, inCharsetLength uint32, inEncoding string, inEncodingLength uint32, inEventStartDate string, inEventStartDateLength uint32, inEventEndDate string, inEventEndDateLength uint32, inAlarmDate string, inAlarmDateLength uint32, inCategory string, inCategoryLength uint32, inSummary string, inSummaryLength uint32, inLocation string, inLocationLength uint32, inXIRMCLUID string, inXIRMCLUIDLength uint32) (corefoundation.CFDataRef, error) {
	if _oBEXCreateVEvent == nil {
		return *new(corefoundation.CFDataRef), symbolCallError("OBEXCreateVEvent", "10.0", _oBEXCreateVEventErr)
	}
	return _oBEXCreateVEvent(inCharset, inCharsetLength, inEncoding, inEncodingLength, inEventStartDate, inEventStartDateLength, inEventEndDate, inEventEndDateLength, inAlarmDate, inAlarmDateLength, inCategory, inCategoryLength, inSummary, inSummaryLength, inLocation, inLocationLength, inXIRMCLUID, inXIRMCLUIDLength), nil
}

// OBEXCreateVEvent creates a formatted vEvent, ready to be sent over OBEX or whatever.
//
// It panics if OBEXCreateVEvent is unavailable at run time;
// use [TryOBEXCreateVEvent] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXCreateVEvent
func OBEXCreateVEvent(inCharset string, inCharsetLength uint32, inEncoding string, inEncodingLength uint32, inEventStartDate string, inEventStartDateLength uint32, inEventEndDate string, inEventEndDateLength uint32, inAlarmDate string, inAlarmDateLength uint32, inCategory string, inCategoryLength uint32, inSummary string, inSummaryLength uint32, inLocation string, inLocationLength uint32, inXIRMCLUID string, inXIRMCLUIDLength uint32) corefoundation.CFDataRef {
	result, callErr := TryOBEXCreateVEvent(inCharset, inCharsetLength, inEncoding, inEncodingLength, inEventStartDate, inEventStartDateLength, inEventEndDate, inEventEndDateLength, inAlarmDate, inAlarmDateLength, inCategory, inCategoryLength, inSummary, inSummaryLength, inLocation, inLocationLength, inXIRMCLUID, inXIRMCLUIDLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXGetHeadersSymbol uintptr
var _oBEXGetHeadersErr error

// TryOBEXGetHeaders is like [OBEXGetHeaders] but returns an error
// instead of panicking if OBEXGetHeaders is unavailable at run time.
func TryOBEXGetHeaders(inData unsafe.Pointer, inDataSize uintptr) (corefoundation.CFDictionaryRef, error) {
	if _oBEXGetHeadersSymbol == 0 {
		return *new(corefoundation.CFDictionaryRef), symbolCallError("OBEXGetHeaders", "", _oBEXGetHeadersErr)
	}
	_r1 := appleffi.Call2(_oBEXGetHeadersSymbol, uintptr(inData), inDataSize)
	return corefoundation.CFDictionaryRef(_r1), nil
}

// OBEXGetHeaders take a data blob and looks for OBEX headers.
//
// It panics if OBEXGetHeaders is unavailable at run time;
// use [TryOBEXGetHeaders] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXGetHeaders(_:_:)
func OBEXGetHeaders(inData unsafe.Pointer, inDataSize uintptr) corefoundation.CFDictionaryRef {
	result, callErr := TryOBEXGetHeaders(inData, inDataSize)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXHeadersToBytesSymbol uintptr
var _oBEXHeadersToBytesErr error

// TryOBEXHeadersToBytes is like [OBEXHeadersToBytes] but returns an error
// instead of panicking if OBEXHeadersToBytes is unavailable at run time.
func TryOBEXHeadersToBytes(dictionaryOfHeaders corefoundation.CFDictionaryRef) (corefoundation.CFMutableDataRef, error) {
	if _oBEXHeadersToBytesSymbol == 0 {
		return *new(corefoundation.CFMutableDataRef), symbolCallError("OBEXHeadersToBytes", "", _oBEXHeadersToBytesErr)
	}
	_r1 := appleffi.Call1(_oBEXHeadersToBytesSymbol, uintptr(dictionaryOfHeaders))
	return corefoundation.CFMutableDataRef(_r1), nil
}

// OBEXHeadersToBytes converts a dictionary of headers to a data pointer, from which you can extract as bytes and pass to the OBEX command/response functions.
//
// It panics if OBEXHeadersToBytes is unavailable at run time;
// use [TryOBEXHeadersToBytes] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXHeadersToBytes(_:)
func OBEXHeadersToBytes(dictionaryOfHeaders corefoundation.CFDictionaryRef) corefoundation.CFMutableDataRef {
	result, callErr := TryOBEXHeadersToBytes(dictionaryOfHeaders)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionAbort func(inSessionRef OBEXSessionRef, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionAbortErr error

// TryOBEXSessionAbort is like [OBEXSessionAbort] but returns an error
// instead of panicking if OBEXSessionAbort is unavailable at run time.
func TryOBEXSessionAbort(inSessionRef OBEXSessionRef, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionAbort == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionAbort", "10.0", _oBEXSessionAbortErr)
	}
	return _oBEXSessionAbort(inSessionRef, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon), nil
}

// OBEXSessionAbort send an abort command to a remote OBEX server.
//
// It panics if OBEXSessionAbort is unavailable at run time;
// use [TryOBEXSessionAbort] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionAbort
func OBEXSessionAbort(inSessionRef OBEXSessionRef, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionAbort(inSessionRef, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionAbortResponse func(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionAbortResponseErr error

// TryOBEXSessionAbortResponse is like [OBEXSessionAbortResponse] but returns an error
// instead of panicking if OBEXSessionAbortResponse is unavailable at run time.
func TryOBEXSessionAbortResponse(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionAbortResponse == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionAbortResponse", "10.0", _oBEXSessionAbortResponseErr)
	}
	return _oBEXSessionAbortResponse(inSessionRef, inResponseOpCode, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon), nil
}

// OBEXSessionAbortResponse send a response to a abort command to the remote client.
//
// It panics if OBEXSessionAbortResponse is unavailable at run time;
// use [TryOBEXSessionAbortResponse] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionAbortResponse
func OBEXSessionAbortResponse(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionAbortResponse(inSessionRef, inResponseOpCode, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionConnect func(inSessionRef OBEXSessionRef, inFlags OBEXFlags, inMaxPacketLength OBEXMaxPacketLength, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionConnectErr error

// TryOBEXSessionConnect is like [OBEXSessionConnect] but returns an error
// instead of panicking if OBEXSessionConnect is unavailable at run time.
func TryOBEXSessionConnect(inSessionRef OBEXSessionRef, inFlags OBEXFlags, inMaxPacketLength OBEXMaxPacketLength, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionConnect == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionConnect", "10.0", _oBEXSessionConnectErr)
	}
	return _oBEXSessionConnect(inSessionRef, inFlags, inMaxPacketLength, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon), nil
}

// OBEXSessionConnect establishes an OBEX connection to the target device for the session.
//
// It panics if OBEXSessionConnect is unavailable at run time;
// use [TryOBEXSessionConnect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionConnect
func OBEXSessionConnect(inSessionRef OBEXSessionRef, inFlags OBEXFlags, inMaxPacketLength OBEXMaxPacketLength, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionConnect(inSessionRef, inFlags, inMaxPacketLength, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionConnectResponse func(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inFlags OBEXFlags, inMaxPacketLength OBEXMaxPacketLength, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionConnectResponseErr error

// TryOBEXSessionConnectResponse is like [OBEXSessionConnectResponse] but returns an error
// instead of panicking if OBEXSessionConnectResponse is unavailable at run time.
func TryOBEXSessionConnectResponse(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inFlags OBEXFlags, inMaxPacketLength OBEXMaxPacketLength, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionConnectResponse == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionConnectResponse", "10.0", _oBEXSessionConnectResponseErr)
	}
	return _oBEXSessionConnectResponse(inSessionRef, inResponseOpCode, inFlags, inMaxPacketLength, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon), nil
}

// OBEXSessionConnectResponse send a response to a connect command to the remote client.
//
// It panics if OBEXSessionConnectResponse is unavailable at run time;
// use [TryOBEXSessionConnectResponse] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionConnectResponse
func OBEXSessionConnectResponse(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inFlags OBEXFlags, inMaxPacketLength OBEXMaxPacketLength, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionConnectResponse(inSessionRef, inResponseOpCode, inFlags, inMaxPacketLength, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionDelete func(inSessionRef OBEXSessionRef) OBEXError
var _oBEXSessionDeleteErr error

// TryOBEXSessionDelete is like [OBEXSessionDelete] but returns an error
// instead of panicking if OBEXSessionDelete is unavailable at run time.
func TryOBEXSessionDelete(inSessionRef OBEXSessionRef) (OBEXError, error) {
	if _oBEXSessionDelete == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionDelete", "10.0", _oBEXSessionDeleteErr)
	}
	return _oBEXSessionDelete(inSessionRef), nil
}

// OBEXSessionDelete destroy an OBEX session.
//
// It panics if OBEXSessionDelete is unavailable at run time;
// use [TryOBEXSessionDelete] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionDelete
func OBEXSessionDelete(inSessionRef OBEXSessionRef) OBEXError {
	result, callErr := TryOBEXSessionDelete(inSessionRef)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionDisconnect func(inSessionRef OBEXSessionRef, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionDisconnectErr error

// TryOBEXSessionDisconnect is like [OBEXSessionDisconnect] but returns an error
// instead of panicking if OBEXSessionDisconnect is unavailable at run time.
func TryOBEXSessionDisconnect(inSessionRef OBEXSessionRef, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionDisconnect == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionDisconnect", "10.0", _oBEXSessionDisconnectErr)
	}
	return _oBEXSessionDisconnect(inSessionRef, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon), nil
}

// OBEXSessionDisconnect send a disconnect command to a remote OBEX server.
//
// It panics if OBEXSessionDisconnect is unavailable at run time;
// use [TryOBEXSessionDisconnect] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionDisconnect
func OBEXSessionDisconnect(inSessionRef OBEXSessionRef, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionDisconnect(inSessionRef, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionDisconnectResponse func(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionDisconnectResponseErr error

// TryOBEXSessionDisconnectResponse is like [OBEXSessionDisconnectResponse] but returns an error
// instead of panicking if OBEXSessionDisconnectResponse is unavailable at run time.
func TryOBEXSessionDisconnectResponse(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionDisconnectResponse == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionDisconnectResponse", "10.0", _oBEXSessionDisconnectResponseErr)
	}
	return _oBEXSessionDisconnectResponse(inSessionRef, inResponseOpCode, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon), nil
}

// OBEXSessionDisconnectResponse send a response to a disconnect command to the remote client.
//
// It panics if OBEXSessionDisconnectResponse is unavailable at run time;
// use [TryOBEXSessionDisconnectResponse] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionDisconnectResponse
func OBEXSessionDisconnectResponse(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionDisconnectResponse(inSessionRef, inResponseOpCode, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionGet func(inSessionRef OBEXSessionRef, inIsFinalChunk bool, inHeadersData unsafe.Pointer, inHeadersDataLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionGetErr error

// TryOBEXSessionGet is like [OBEXSessionGet] but returns an error
// instead of panicking if OBEXSessionGet is unavailable at run time.
func TryOBEXSessionGet(inSessionRef OBEXSessionRef, inIsFinalChunk bool, inHeadersData unsafe.Pointer, inHeadersDataLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionGet == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionGet", "10.0", _oBEXSessionGetErr)
	}
	return _oBEXSessionGet(inSessionRef, inIsFinalChunk, inHeadersData, inHeadersDataLength, inCallback, inUserRefCon), nil
}

// OBEXSessionGet send a get command to a remote OBEX server.
//
// It panics if OBEXSessionGet is unavailable at run time;
// use [TryOBEXSessionGet] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionGet
func OBEXSessionGet(inSessionRef OBEXSessionRef, inIsFinalChunk bool, inHeadersData unsafe.Pointer, inHeadersDataLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionGet(inSessionRef, inIsFinalChunk, inHeadersData, inHeadersDataLength, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionGetAvailableCommandPayloadLength func(inSessionRef OBEXSessionRef, inOpCode OBEXOpCode, outLength *OBEXMaxPacketLength) OBEXError
var _oBEXSessionGetAvailableCommandPayloadLengthErr error

// TryOBEXSessionGetAvailableCommandPayloadLength is like [OBEXSessionGetAvailableCommandPayloadLength] but returns an error
// instead of panicking if OBEXSessionGetAvailableCommandPayloadLength is unavailable at run time.
func TryOBEXSessionGetAvailableCommandPayloadLength(inSessionRef OBEXSessionRef, inOpCode OBEXOpCode, outLength *OBEXMaxPacketLength) (OBEXError, error) {
	if _oBEXSessionGetAvailableCommandPayloadLength == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionGetAvailableCommandPayloadLength", "10.0", _oBEXSessionGetAvailableCommandPayloadLengthErr)
	}
	return _oBEXSessionGetAvailableCommandPayloadLength(inSessionRef, inOpCode, outLength), nil
}

// OBEXSessionGetAvailableCommandPayloadLength gets space available for your data for a particular command response you are trying to send.
//
// It panics if OBEXSessionGetAvailableCommandPayloadLength is unavailable at run time;
// use [TryOBEXSessionGetAvailableCommandPayloadLength] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionGetAvailableCommandPayloadLength
func OBEXSessionGetAvailableCommandPayloadLength(inSessionRef OBEXSessionRef, inOpCode OBEXOpCode, outLength *OBEXMaxPacketLength) OBEXError {
	result, callErr := TryOBEXSessionGetAvailableCommandPayloadLength(inSessionRef, inOpCode, outLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionGetAvailableCommandResponsePayloadLength func(inSessionRef OBEXSessionRef, inOpCode OBEXOpCode, outLength *OBEXMaxPacketLength) OBEXError
var _oBEXSessionGetAvailableCommandResponsePayloadLengthErr error

// TryOBEXSessionGetAvailableCommandResponsePayloadLength is like [OBEXSessionGetAvailableCommandResponsePayloadLength] but returns an error
// instead of panicking if OBEXSessionGetAvailableCommandResponsePayloadLength is unavailable at run time.
func TryOBEXSessionGetAvailableCommandResponsePayloadLength(inSessionRef OBEXSessionRef, inOpCode OBEXOpCode, outLength *OBEXMaxPacketLength) (OBEXError, error) {
	if _oBEXSessionGetAvailableCommandResponsePayloadLength == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionGetAvailableCommandResponsePayloadLength", "10.0", _oBEXSessionGetAvailableCommandResponsePayloadLengthErr)
	}
	return _oBEXSessionGetAvailableCommandResponsePayloadLength(inSessionRef, inOpCode, outLength), nil
}

// OBEXSessionGetAvailableCommandResponsePayloadLength gets space available for your data for a particular command response you are trying to send.
//
// It panics if OBEXSessionGetAvailableCommandResponsePayloadLength is unavailable at run time;
// use [TryOBEXSessionGetAvailableCommandResponsePayloadLength] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionGetAvailableCommandResponsePayloadLength
func OBEXSessionGetAvailableCommandResponsePayloadLength(inSessionRef OBEXSessionRef, inOpCode OBEXOpCode, outLength *OBEXMaxPacketLength) OBEXError {
	result, callErr := TryOBEXSessionGetAvailableCommandResponsePayloadLength(inSessionRef, inOpCode, outLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionGetMaxPacketLength func(inSessionRef OBEXSessionRef, outLength *OBEXMaxPacketLength) OBEXError
var _oBEXSessionGetMaxPacketLengthErr error

// TryOBEXSessionGetMaxPacketLength is like [OBEXSessionGetMaxPacketLength] but returns an error
// instead of panicking if OBEXSessionGetMaxPacketLength is unavailable at run time.
func TryOBEXSessionGetMaxPacketLength(inSessionRef OBEXSessionRef, outLength *OBEXMaxPacketLength) (OBEXError, error) {
	if _oBEXSessionGetMaxPacketLength == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionGetMaxPacketLength", "10.0", _oBEXSessionGetMaxPacketLengthErr)
	}
	return _oBEXSessionGetMaxPacketLength(inSessionRef, outLength), nil
}

// OBEXSessionGetMaxPacketLength gets current max packet length.
//
// It panics if OBEXSessionGetMaxPacketLength is unavailable at run time;
// use [TryOBEXSessionGetMaxPacketLength] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionGetMaxPacketLength
func OBEXSessionGetMaxPacketLength(inSessionRef OBEXSessionRef, outLength *OBEXMaxPacketLength) OBEXError {
	result, callErr := TryOBEXSessionGetMaxPacketLength(inSessionRef, outLength)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionGetResponse func(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionGetResponseErr error

// TryOBEXSessionGetResponse is like [OBEXSessionGetResponse] but returns an error
// instead of panicking if OBEXSessionGetResponse is unavailable at run time.
func TryOBEXSessionGetResponse(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionGetResponse == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionGetResponse", "10.0", _oBEXSessionGetResponseErr)
	}
	return _oBEXSessionGetResponse(inSessionRef, inResponseOpCode, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon), nil
}

// OBEXSessionGetResponse send a response to a get command to the remote client.
//
// It panics if OBEXSessionGetResponse is unavailable at run time;
// use [TryOBEXSessionGetResponse] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionGetResponse
func OBEXSessionGetResponse(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionGetResponse(inSessionRef, inResponseOpCode, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionHasOpenOBEXConnection func(inSessionRef OBEXSessionRef, outIsConnected *bool) OBEXError
var _oBEXSessionHasOpenOBEXConnectionErr error

// TryOBEXSessionHasOpenOBEXConnection is like [OBEXSessionHasOpenOBEXConnection] but returns an error
// instead of panicking if OBEXSessionHasOpenOBEXConnection is unavailable at run time.
func TryOBEXSessionHasOpenOBEXConnection(inSessionRef OBEXSessionRef, outIsConnected *bool) (OBEXError, error) {
	if _oBEXSessionHasOpenOBEXConnection == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionHasOpenOBEXConnection", "10.0", _oBEXSessionHasOpenOBEXConnectionErr)
	}
	return _oBEXSessionHasOpenOBEXConnection(inSessionRef, outIsConnected), nil
}

// OBEXSessionHasOpenOBEXConnection allows you to test the session for an open OBEX connection for a particular session.
//
// It panics if OBEXSessionHasOpenOBEXConnection is unavailable at run time;
// use [TryOBEXSessionHasOpenOBEXConnection] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionHasOpenOBEXConnection
func OBEXSessionHasOpenOBEXConnection(inSessionRef OBEXSessionRef, outIsConnected *bool) OBEXError {
	result, callErr := TryOBEXSessionHasOpenOBEXConnection(inSessionRef, outIsConnected)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionPut func(inSessionRef OBEXSessionRef, inIsFinalChunk bool, inHeadersData unsafe.Pointer, inHeadersDataLength uintptr, inBodyData unsafe.Pointer, inBodyDataLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionPutErr error

// TryOBEXSessionPut is like [OBEXSessionPut] but returns an error
// instead of panicking if OBEXSessionPut is unavailable at run time.
func TryOBEXSessionPut(inSessionRef OBEXSessionRef, inIsFinalChunk bool, inHeadersData unsafe.Pointer, inHeadersDataLength uintptr, inBodyData unsafe.Pointer, inBodyDataLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionPut == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionPut", "10.0", _oBEXSessionPutErr)
	}
	return _oBEXSessionPut(inSessionRef, inIsFinalChunk, inHeadersData, inHeadersDataLength, inBodyData, inBodyDataLength, inCallback, inUserRefCon), nil
}

// OBEXSessionPut send a put command to a remote OBEX server.
//
// It panics if OBEXSessionPut is unavailable at run time;
// use [TryOBEXSessionPut] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionPut
func OBEXSessionPut(inSessionRef OBEXSessionRef, inIsFinalChunk bool, inHeadersData unsafe.Pointer, inHeadersDataLength uintptr, inBodyData unsafe.Pointer, inBodyDataLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionPut(inSessionRef, inIsFinalChunk, inHeadersData, inHeadersDataLength, inBodyData, inBodyDataLength, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionPutResponse func(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionPutResponseErr error

// TryOBEXSessionPutResponse is like [OBEXSessionPutResponse] but returns an error
// instead of panicking if OBEXSessionPutResponse is unavailable at run time.
func TryOBEXSessionPutResponse(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionPutResponse == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionPutResponse", "10.0", _oBEXSessionPutResponseErr)
	}
	return _oBEXSessionPutResponse(inSessionRef, inResponseOpCode, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon), nil
}

// OBEXSessionPutResponse send a response to a put command to the remote client.
//
// It panics if OBEXSessionPutResponse is unavailable at run time;
// use [TryOBEXSessionPutResponse] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionPutResponse
func OBEXSessionPutResponse(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionPutResponse(inSessionRef, inResponseOpCode, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionSetPath func(inSessionRef OBEXSessionRef, inFlags OBEXFlags, inConstants OBEXConstants, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionSetPathErr error

// TryOBEXSessionSetPath is like [OBEXSessionSetPath] but returns an error
// instead of panicking if OBEXSessionSetPath is unavailable at run time.
func TryOBEXSessionSetPath(inSessionRef OBEXSessionRef, inFlags OBEXFlags, inConstants OBEXConstants, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionSetPath == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionSetPath", "10.0", _oBEXSessionSetPathErr)
	}
	return _oBEXSessionSetPath(inSessionRef, inFlags, inConstants, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon), nil
}

// OBEXSessionSetPath send a set path command to a remote OBEX server.
//
// It panics if OBEXSessionSetPath is unavailable at run time;
// use [TryOBEXSessionSetPath] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionSetPath
func OBEXSessionSetPath(inSessionRef OBEXSessionRef, inFlags OBEXFlags, inConstants OBEXConstants, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionSetPath(inSessionRef, inFlags, inConstants, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionSetPathResponse func(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionSetPathResponseErr error

// TryOBEXSessionSetPathResponse is like [OBEXSessionSetPathResponse] but returns an error
// instead of panicking if OBEXSessionSetPathResponse is unavailable at run time.
func TryOBEXSessionSetPathResponse(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionSetPathResponse == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionSetPathResponse", "10.0", _oBEXSessionSetPathResponseErr)
	}
	return _oBEXSessionSetPathResponse(inSessionRef, inResponseOpCode, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon), nil
}

// OBEXSessionSetPathResponse send a response to a set path command to the remote client.
//
// It panics if OBEXSessionSetPathResponse is unavailable at run time;
// use [TryOBEXSessionSetPathResponse] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionSetPathResponse
func OBEXSessionSetPathResponse(inSessionRef OBEXSessionRef, inResponseOpCode OBEXOpCode, inOptionalHeaders unsafe.Pointer, inOptionalHeadersLength uintptr, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionSetPathResponse(inSessionRef, inResponseOpCode, inOptionalHeaders, inOptionalHeadersLength, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _oBEXSessionSetServerCallback func(inSessionRef OBEXSessionRef, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError
var _oBEXSessionSetServerCallbackErr error

// TryOBEXSessionSetServerCallback is like [OBEXSessionSetServerCallback] but returns an error
// instead of panicking if OBEXSessionSetServerCallback is unavailable at run time.
func TryOBEXSessionSetServerCallback(inSessionRef OBEXSessionRef, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) (OBEXError, error) {
	if _oBEXSessionSetServerCallback == nil {
		return *new(OBEXError), symbolCallError("OBEXSessionSetServerCallback", "10.0", _oBEXSessionSetServerCallbackErr)
	}
	return _oBEXSessionSetServerCallback(inSessionRef, inCallback, inUserRefCon), nil
}

// OBEXSessionSetServerCallback.
//
// It panics if OBEXSessionSetServerCallback is unavailable at run time;
// use [TryOBEXSessionSetServerCallback] to get an error instead.
//
// Introduced in macOS 10.0.
//
// Deprecated: Deprecated since macOS 10.6.
//
// See: https://developer.apple.com/documentation/IOBluetooth/OBEXSessionSetServerCallback
func OBEXSessionSetServerCallback(inSessionRef OBEXSessionRef, inCallback OBEXSessionEventCallback, inUserRefCon uintptr) OBEXError {
	result, callErr := TryOBEXSessionSetServerCallback(inSessionRef, inCallback, inUserRefCon)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_iOBluetoothAddSCOAudioDevice, &_iOBluetoothAddSCOAudioDeviceErr, frameworkHandle, "IOBluetoothAddSCOAudioDevice", "10.0")
	registerFunc(&_iOBluetoothFindNumberOfRegistryEntriesOfClassName, &_iOBluetoothFindNumberOfRegistryEntriesOfClassNameErr, frameworkHandle, "IOBluetoothFindNumberOfRegistryEntriesOfClassName", "")
	registerSymbol(&_iOBluetoothGetUniqueFileNameAndPathSymbol, &_iOBluetoothGetUniqueFileNameAndPathErr, frameworkHandle, "IOBluetoothGetUniqueFileNameAndPath", "")
	registerFunc(&_iOBluetoothIgnoreHIDDevice, &_iOBluetoothIgnoreHIDDeviceErr, frameworkHandle, "IOBluetoothIgnoreHIDDevice", "")
	registerSymbol(&_iOBluetoothIsFileAppleDesignatedPIMDataSymbol, &_iOBluetoothIsFileAppleDesignatedPIMDataErr, frameworkHandle, "IOBluetoothIsFileAppleDesignatedPIMData", "")
	registerFunc(&_iOBluetoothL2CAPChannelRegisterForChannelCloseNotification, &_iOBluetoothL2CAPChannelRegisterForChannelCloseNotificationErr, frameworkHandle, "IOBluetoothL2CAPChannelRegisterForChannelCloseNotification", "")
	registerSymbol(&_iOBluetoothNSStringFromDeviceAddressSymbol, &_iOBluetoothNSStringFromDeviceAddressErr, frameworkHandle, "IOBluetoothNSStringFromDeviceAddress", "")
	registerSymbol(&_iOBluetoothNSStringFromDeviceAddressColonSymbol, &_iOBluetoothNSStringFromDeviceAddressColonErr, frameworkHandle, "IOBluetoothNSStringFromDeviceAddressColon", "")
	registerSymbol(&_iOBluetoothNSStringToDeviceAddressSymbol, &_iOBluetoothNSStringToDeviceAddressErr, frameworkHandle, "IOBluetoothNSStringToDeviceAddress", "")
	registerSymbol(&_iOBluetoothNumberOfAvailableHIDDevicesSymbol, &_iOBluetoothNumberOfAvailableHIDDevicesErr, frameworkHandle, "IOBluetoothNumberOfAvailableHIDDevices", "")
	registerSymbol(&_iOBluetoothNumberOfKeyboardHIDDevicesSymbol, &_iOBluetoothNumberOfKeyboardHIDDevicesErr, frameworkHandle, "IOBluetoothNumberOfKeyboardHIDDevices", "")
	registerSymbol(&_iOBluetoothNumberOfPointingHIDDevicesSymbol, &_iOBluetoothNumberOfPointingHIDDevicesErr, frameworkHandle, "IOBluetoothNumberOfPointingHIDDevices", "")
	registerSymbol(&_iOBluetoothNumberOfTabletHIDDevicesSymbol, &_iOBluetoothNumberOfTabletHIDDevicesErr, frameworkHandle, "IOBluetoothNumberOfTabletHIDDevices", "")
	registerFunc(&_iOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber, &_iOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumberErr, frameworkHandle, "IOBluetoothOBEXSessionCreateWithIOBluetoothDeviceRefAndChannelNumber", "10.0")
	registerFunc(&_iOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef, &_iOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRefErr, frameworkHandle, "IOBluetoothOBEXSessionCreateWithIOBluetoothSDPServiceRecordRef", "10.0")
	registerFunc(&_iOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel, &_iOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannelErr, frameworkHandle, "IOBluetoothOBEXSessionCreateWithIncomingIOBluetoothRFCOMMChannel", "10.0")
	registerFunc(&_iOBluetoothOBEXSessionOpenTransportConnection, &_iOBluetoothOBEXSessionOpenTransportConnectionErr, frameworkHandle, "IOBluetoothOBEXSessionOpenTransportConnection", "10.0")
	registerFunc(&_iOBluetoothPackDataList, &_iOBluetoothPackDataListErr, frameworkHandle, "IOBluetoothPackDataList", "")
	registerFunc(&_iOBluetoothRemoveIgnoredHIDDevice, &_iOBluetoothRemoveIgnoredHIDDeviceErr, frameworkHandle, "IOBluetoothRemoveIgnoredHIDDevice", "")
	registerFunc(&_iOBluetoothRemoveSCOAudioDevice, &_iOBluetoothRemoveSCOAudioDeviceErr, frameworkHandle, "IOBluetoothRemoveSCOAudioDevice", "10.0")
	registerFunc(&_iOBluetoothUnpackDataList, &_iOBluetoothUnpackDataListErr, frameworkHandle, "IOBluetoothUnpackDataList", "")
	registerFunc(&_iOBluetoothUserNotificationUnregister, &_iOBluetoothUserNotificationUnregisterErr, frameworkHandle, "IOBluetoothUserNotificationUnregister", "")
	registerSymbol(&_oBEXAddApplicationParameterHeaderSymbol, &_oBEXAddApplicationParameterHeaderErr, frameworkHandle, "OBEXAddApplicationParameterHeader", "")
	registerSymbol(&_oBEXAddAuthorizationChallengeHeaderSymbol, &_oBEXAddAuthorizationChallengeHeaderErr, frameworkHandle, "OBEXAddAuthorizationChallengeHeader", "")
	registerSymbol(&_oBEXAddAuthorizationResponseHeaderSymbol, &_oBEXAddAuthorizationResponseHeaderErr, frameworkHandle, "OBEXAddAuthorizationResponseHeader", "")
	registerSymbol(&_oBEXAddBodyHeaderSymbol, &_oBEXAddBodyHeaderErr, frameworkHandle, "OBEXAddBodyHeader", "")
	registerSymbol(&_oBEXAddByteSequenceHeaderSymbol, &_oBEXAddByteSequenceHeaderErr, frameworkHandle, "OBEXAddByteSequenceHeader", "")
	registerSymbol(&_oBEXAddConnectionIDHeaderSymbol, &_oBEXAddConnectionIDHeaderErr, frameworkHandle, "OBEXAddConnectionIDHeader", "")
	registerSymbol(&_oBEXAddCountHeaderSymbol, &_oBEXAddCountHeaderErr, frameworkHandle, "OBEXAddCountHeader", "")
	registerSymbol(&_oBEXAddDescriptionHeaderSymbol, &_oBEXAddDescriptionHeaderErr, frameworkHandle, "OBEXAddDescriptionHeader", "")
	registerSymbol(&_oBEXAddHTTPHeaderSymbol, &_oBEXAddHTTPHeaderErr, frameworkHandle, "OBEXAddHTTPHeader", "")
	registerSymbol(&_oBEXAddLengthHeaderSymbol, &_oBEXAddLengthHeaderErr, frameworkHandle, "OBEXAddLengthHeader", "")
	registerSymbol(&_oBEXAddNameHeaderSymbol, &_oBEXAddNameHeaderErr, frameworkHandle, "OBEXAddNameHeader", "")
	registerSymbol(&_oBEXAddObjectClassHeaderSymbol, &_oBEXAddObjectClassHeaderErr, frameworkHandle, "OBEXAddObjectClassHeader", "")
	registerSymbol(&_oBEXAddTargetHeaderSymbol, &_oBEXAddTargetHeaderErr, frameworkHandle, "OBEXAddTargetHeader", "")
	registerSymbol(&_oBEXAddTime4ByteHeaderSymbol, &_oBEXAddTime4ByteHeaderErr, frameworkHandle, "OBEXAddTime4ByteHeader", "")
	registerSymbol(&_oBEXAddTimeISOHeaderSymbol, &_oBEXAddTimeISOHeaderErr, frameworkHandle, "OBEXAddTimeISOHeader", "")
	registerSymbol(&_oBEXAddTypeHeaderSymbol, &_oBEXAddTypeHeaderErr, frameworkHandle, "OBEXAddTypeHeader", "")
	registerSymbol(&_oBEXAddUserDefinedHeaderSymbol, &_oBEXAddUserDefinedHeaderErr, frameworkHandle, "OBEXAddUserDefinedHeader", "")
	registerSymbol(&_oBEXAddWhoHeaderSymbol, &_oBEXAddWhoHeaderErr, frameworkHandle, "OBEXAddWhoHeader", "")
	registerSymbol(&_oBEXCreateVCardSymbol, &_oBEXCreateVCardErr, frameworkHandle, "OBEXCreateVCard", "10.0")
	registerFunc(&_oBEXCreateVEvent, &_oBEXCreateVEventErr, frameworkHandle, "OBEXCreateVEvent", "10.0")
	registerSymbol(&_oBEXGetHeadersSymbol, &_oBEXGetHeadersErr, frameworkHandle, "OBEXGetHeaders", "")
	registerSymbol(&_oBEXHeadersToBytesSymbol, &_oBEXHeadersToBytesErr, frameworkHandle, "OBEXHeadersToBytes", "")
	registerFunc(&_oBEXSessionAbort, &_oBEXSessionAbortErr, frameworkHandle, "OBEXSessionAbort", "10.0")
	registerFunc(&_oBEXSessionAbortResponse, &_oBEXSessionAbortResponseErr, frameworkHandle, "OBEXSessionAbortResponse", "10.0")
	registerFunc(&_oBEXSessionConnect, &_oBEXSessionConnectErr, frameworkHandle, "OBEXSessionConnect", "10.0")
	registerFunc(&_oBEXSessionConnectResponse, &_oBEXSessionConnectResponseErr, frameworkHandle, "OBEXSessionConnectResponse", "10.0")
	registerFunc(&_oBEXSessionDelete, &_oBEXSessionDeleteErr, frameworkHandle, "OBEXSessionDelete", "10.0")
	registerFunc(&_oBEXSessionDisconnect, &_oBEXSessionDisconnectErr, frameworkHandle, "OBEXSessionDisconnect", "10.0")
	registerFunc(&_oBEXSessionDisconnectResponse, &_oBEXSessionDisconnectResponseErr, frameworkHandle, "OBEXSessionDisconnectResponse", "10.0")
	registerFunc(&_oBEXSessionGet, &_oBEXSessionGetErr, frameworkHandle, "OBEXSessionGet", "10.0")
	registerFunc(&_oBEXSessionGetAvailableCommandPayloadLength, &_oBEXSessionGetAvailableCommandPayloadLengthErr, frameworkHandle, "OBEXSessionGetAvailableCommandPayloadLength", "10.0")
	registerFunc(&_oBEXSessionGetAvailableCommandResponsePayloadLength, &_oBEXSessionGetAvailableCommandResponsePayloadLengthErr, frameworkHandle, "OBEXSessionGetAvailableCommandResponsePayloadLength", "10.0")
	registerFunc(&_oBEXSessionGetMaxPacketLength, &_oBEXSessionGetMaxPacketLengthErr, frameworkHandle, "OBEXSessionGetMaxPacketLength", "10.0")
	registerFunc(&_oBEXSessionGetResponse, &_oBEXSessionGetResponseErr, frameworkHandle, "OBEXSessionGetResponse", "10.0")
	registerFunc(&_oBEXSessionHasOpenOBEXConnection, &_oBEXSessionHasOpenOBEXConnectionErr, frameworkHandle, "OBEXSessionHasOpenOBEXConnection", "10.0")
	registerFunc(&_oBEXSessionPut, &_oBEXSessionPutErr, frameworkHandle, "OBEXSessionPut", "10.0")
	registerFunc(&_oBEXSessionPutResponse, &_oBEXSessionPutResponseErr, frameworkHandle, "OBEXSessionPutResponse", "10.0")
	registerFunc(&_oBEXSessionSetPath, &_oBEXSessionSetPathErr, frameworkHandle, "OBEXSessionSetPath", "10.0")
	registerFunc(&_oBEXSessionSetPathResponse, &_oBEXSessionSetPathResponseErr, frameworkHandle, "OBEXSessionSetPathResponse", "10.0")
	registerFunc(&_oBEXSessionSetServerCallback, &_oBEXSessionSetServerCallbackErr, frameworkHandle, "OBEXSessionSetServerCallback", "10.0")
}
