// Code generated from Apple documentation for IOUSBHost. DO NOT EDIT.

package iousbhost

import (
	"fmt"

	"github.com/ebitengine/purego"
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
		return fmt.Sprintf("IOUSBHost: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("IOUSBHost: symbol %s unavailable on this system", e.symbol)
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
		return fmt.Errorf("IOUSBHost: symbol %s unavailable because the framework could not be loaded", name)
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
			*errDst = fmt.Errorf("IOUSBHost: register symbol %s: %v", name, r)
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

// SymbolAddress returns the address of name in IOUSBHost, whether or not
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
		return 0, fmt.Errorf("IOUSBHost: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// BindFunc binds the IOUSBHost symbol name into fptr, which must be a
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
			err = fmt.Errorf("IOUSBHost: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

var _iOUSBGetBillboardDescriptor func(bosDescriptor *kernel.IOUSBBOSDescriptor) *kernel.IOUSBDeviceCapabilityBillboard
var _iOUSBGetBillboardDescriptorErr error

// TryIOUSBGetBillboardDescriptor is like [IOUSBGetBillboardDescriptor] but returns an error
// instead of panicking if IOUSBGetBillboardDescriptor is unavailable at run time.
func TryIOUSBGetBillboardDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor) (*kernel.IOUSBDeviceCapabilityBillboard, error) {
	if _iOUSBGetBillboardDescriptor == nil {
		return nil, symbolCallError("IOUSBGetBillboardDescriptor", "10.15", _iOUSBGetBillboardDescriptorErr)
	}
	return _iOUSBGetBillboardDescriptor(bosDescriptor), nil
}

// IOUSBGetBillboardDescriptor obtains the first billboard capability descriptor in a BOS descriptor.
//
// It panics if IOUSBGetBillboardDescriptor is unavailable at run time;
// use [TryIOUSBGetBillboardDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetBillboardDescriptor(_:)
func IOUSBGetBillboardDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor) *kernel.IOUSBDeviceCapabilityBillboard {
	result, callErr := TryIOUSBGetBillboardDescriptor(bosDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetConfigurationMaxPowerMilliAmps func(usbDeviceSpeed uint32, descriptor *kernel.IOUSBConfigurationDescriptor) uint32
var _iOUSBGetConfigurationMaxPowerMilliAmpsErr error

// TryIOUSBGetConfigurationMaxPowerMilliAmps is like [IOUSBGetConfigurationMaxPowerMilliAmps] but returns an error
// instead of panicking if IOUSBGetConfigurationMaxPowerMilliAmps is unavailable at run time.
func TryIOUSBGetConfigurationMaxPowerMilliAmps(usbDeviceSpeed uint32, descriptor *kernel.IOUSBConfigurationDescriptor) (uint32, error) {
	if _iOUSBGetConfigurationMaxPowerMilliAmps == nil {
		return 0, symbolCallError("IOUSBGetConfigurationMaxPowerMilliAmps", "10.15", _iOUSBGetConfigurationMaxPowerMilliAmpsErr)
	}
	return _iOUSBGetConfigurationMaxPowerMilliAmps(usbDeviceSpeed, descriptor), nil
}

// IOUSBGetConfigurationMaxPowerMilliAmps obtains the maximum bus current that a configuration descriptor requires.
//
// It panics if IOUSBGetConfigurationMaxPowerMilliAmps is unavailable at run time;
// use [TryIOUSBGetConfigurationMaxPowerMilliAmps] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetConfigurationMaxPowerMilliAmps(_:_:)
func IOUSBGetConfigurationMaxPowerMilliAmps(usbDeviceSpeed uint32, descriptor *kernel.IOUSBConfigurationDescriptor) uint32 {
	result, callErr := TryIOUSBGetConfigurationMaxPowerMilliAmps(usbDeviceSpeed, descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetContainerIDDescriptor func(bosDescriptor *kernel.IOUSBBOSDescriptor) *kernel.IOUSBDeviceCapabilityContainerID
var _iOUSBGetContainerIDDescriptorErr error

// TryIOUSBGetContainerIDDescriptor is like [IOUSBGetContainerIDDescriptor] but returns an error
// instead of panicking if IOUSBGetContainerIDDescriptor is unavailable at run time.
func TryIOUSBGetContainerIDDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor) (*kernel.IOUSBDeviceCapabilityContainerID, error) {
	if _iOUSBGetContainerIDDescriptor == nil {
		return nil, symbolCallError("IOUSBGetContainerIDDescriptor", "10.15", _iOUSBGetContainerIDDescriptorErr)
	}
	return _iOUSBGetContainerIDDescriptor(bosDescriptor), nil
}

// IOUSBGetContainerIDDescriptor obtains the first container ID capability descriptor in a BOS descriptor.
//
// It panics if IOUSBGetContainerIDDescriptor is unavailable at run time;
// use [TryIOUSBGetContainerIDDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetContainerIDDescriptor(_:)
func IOUSBGetContainerIDDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor) *kernel.IOUSBDeviceCapabilityContainerID {
	result, callErr := TryIOUSBGetContainerIDDescriptor(bosDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointAddress func(descriptor *kernel.IOUSBEndpointDescriptor) uint8
var _iOUSBGetEndpointAddressErr error

// TryIOUSBGetEndpointAddress is like [IOUSBGetEndpointAddress] but returns an error
// instead of panicking if IOUSBGetEndpointAddress is unavailable at run time.
func TryIOUSBGetEndpointAddress(descriptor *kernel.IOUSBEndpointDescriptor) (uint8, error) {
	if _iOUSBGetEndpointAddress == nil {
		return 0, symbolCallError("IOUSBGetEndpointAddress", "10.15", _iOUSBGetEndpointAddressErr)
	}
	return _iOUSBGetEndpointAddress(descriptor), nil
}

// IOUSBGetEndpointAddress obtains the direction and number of an endpoint from an endpoint descriptor.
//
// It panics if IOUSBGetEndpointAddress is unavailable at run time;
// use [TryIOUSBGetEndpointAddress] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointAddress(_:)
func IOUSBGetEndpointAddress(descriptor *kernel.IOUSBEndpointDescriptor) uint8 {
	result, callErr := TryIOUSBGetEndpointAddress(descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointBurstSize func(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor, companionDescriptor *kernel.IOUSBSuperSpeedEndpointCompanionDescriptor, sspCompanionDescriptor *kernel.IOUSBSuperSpeedPlusIsochronousEndpointCompanionDescriptor) uint32
var _iOUSBGetEndpointBurstSizeErr error

// TryIOUSBGetEndpointBurstSize is like [IOUSBGetEndpointBurstSize] but returns an error
// instead of panicking if IOUSBGetEndpointBurstSize is unavailable at run time.
func TryIOUSBGetEndpointBurstSize(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor, companionDescriptor *kernel.IOUSBSuperSpeedEndpointCompanionDescriptor, sspCompanionDescriptor *kernel.IOUSBSuperSpeedPlusIsochronousEndpointCompanionDescriptor) (uint32, error) {
	if _iOUSBGetEndpointBurstSize == nil {
		return 0, symbolCallError("IOUSBGetEndpointBurstSize", "10.15", _iOUSBGetEndpointBurstSizeErr)
	}
	return _iOUSBGetEndpointBurstSize(usbDeviceSpeed, descriptor, companionDescriptor, sspCompanionDescriptor), nil
}

// IOUSBGetEndpointBurstSize.
//
// It panics if IOUSBGetEndpointBurstSize is unavailable at run time;
// use [TryIOUSBGetEndpointBurstSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointBurstSize(_:_:_:_:)
func IOUSBGetEndpointBurstSize(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor, companionDescriptor *kernel.IOUSBSuperSpeedEndpointCompanionDescriptor, sspCompanionDescriptor *kernel.IOUSBSuperSpeedPlusIsochronousEndpointCompanionDescriptor) uint32 {
	result, callErr := TryIOUSBGetEndpointBurstSize(usbDeviceSpeed, descriptor, companionDescriptor, sspCompanionDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointDirection func(descriptor *kernel.IOUSBEndpointDescriptor) uint8
var _iOUSBGetEndpointDirectionErr error

// TryIOUSBGetEndpointDirection is like [IOUSBGetEndpointDirection] but returns an error
// instead of panicking if IOUSBGetEndpointDirection is unavailable at run time.
func TryIOUSBGetEndpointDirection(descriptor *kernel.IOUSBEndpointDescriptor) (uint8, error) {
	if _iOUSBGetEndpointDirection == nil {
		return 0, symbolCallError("IOUSBGetEndpointDirection", "10.15", _iOUSBGetEndpointDirectionErr)
	}
	return _iOUSBGetEndpointDirection(descriptor), nil
}

// IOUSBGetEndpointDirection obtains the direction of an endpoint from an endpoint descriptor.
//
// It panics if IOUSBGetEndpointDirection is unavailable at run time;
// use [TryIOUSBGetEndpointDirection] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointDirection(_:)
func IOUSBGetEndpointDirection(descriptor *kernel.IOUSBEndpointDescriptor) uint8 {
	result, callErr := TryIOUSBGetEndpointDirection(descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointIntervalEncodedMicroframes func(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor) uint32
var _iOUSBGetEndpointIntervalEncodedMicroframesErr error

// TryIOUSBGetEndpointIntervalEncodedMicroframes is like [IOUSBGetEndpointIntervalEncodedMicroframes] but returns an error
// instead of panicking if IOUSBGetEndpointIntervalEncodedMicroframes is unavailable at run time.
func TryIOUSBGetEndpointIntervalEncodedMicroframes(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor) (uint32, error) {
	if _iOUSBGetEndpointIntervalEncodedMicroframes == nil {
		return 0, symbolCallError("IOUSBGetEndpointIntervalEncodedMicroframes", "10.15", _iOUSBGetEndpointIntervalEncodedMicroframesErr)
	}
	return _iOUSBGetEndpointIntervalEncodedMicroframes(usbDeviceSpeed, descriptor), nil
}

// IOUSBGetEndpointIntervalEncodedMicroframes obtains the interval of an endpoint descriptor.
//
// It panics if IOUSBGetEndpointIntervalEncodedMicroframes is unavailable at run time;
// use [TryIOUSBGetEndpointIntervalEncodedMicroframes] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointIntervalEncodedMicroframes(_:_:)
func IOUSBGetEndpointIntervalEncodedMicroframes(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor) uint32 {
	result, callErr := TryIOUSBGetEndpointIntervalEncodedMicroframes(usbDeviceSpeed, descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointIntervalFrames func(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor) uint32
var _iOUSBGetEndpointIntervalFramesErr error

// TryIOUSBGetEndpointIntervalFrames is like [IOUSBGetEndpointIntervalFrames] but returns an error
// instead of panicking if IOUSBGetEndpointIntervalFrames is unavailable at run time.
func TryIOUSBGetEndpointIntervalFrames(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor) (uint32, error) {
	if _iOUSBGetEndpointIntervalFrames == nil {
		return 0, symbolCallError("IOUSBGetEndpointIntervalFrames", "10.15", _iOUSBGetEndpointIntervalFramesErr)
	}
	return _iOUSBGetEndpointIntervalFrames(usbDeviceSpeed, descriptor), nil
}

// IOUSBGetEndpointIntervalFrames obtains the interval of an endpoint descriptor.
//
// It panics if IOUSBGetEndpointIntervalFrames is unavailable at run time;
// use [TryIOUSBGetEndpointIntervalFrames] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointIntervalFrames(_:_:)
func IOUSBGetEndpointIntervalFrames(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor) uint32 {
	result, callErr := TryIOUSBGetEndpointIntervalFrames(usbDeviceSpeed, descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointIntervalMicroframes func(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor) uint32
var _iOUSBGetEndpointIntervalMicroframesErr error

// TryIOUSBGetEndpointIntervalMicroframes is like [IOUSBGetEndpointIntervalMicroframes] but returns an error
// instead of panicking if IOUSBGetEndpointIntervalMicroframes is unavailable at run time.
func TryIOUSBGetEndpointIntervalMicroframes(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor) (uint32, error) {
	if _iOUSBGetEndpointIntervalMicroframes == nil {
		return 0, symbolCallError("IOUSBGetEndpointIntervalMicroframes", "10.15", _iOUSBGetEndpointIntervalMicroframesErr)
	}
	return _iOUSBGetEndpointIntervalMicroframes(usbDeviceSpeed, descriptor), nil
}

// IOUSBGetEndpointIntervalMicroframes obtains the interval of an endpoint descriptor.
//
// It panics if IOUSBGetEndpointIntervalMicroframes is unavailable at run time;
// use [TryIOUSBGetEndpointIntervalMicroframes] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointIntervalMicroframes(_:_:)
func IOUSBGetEndpointIntervalMicroframes(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor) uint32 {
	result, callErr := TryIOUSBGetEndpointIntervalMicroframes(usbDeviceSpeed, descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointMaxPacketSize func(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor) uint16
var _iOUSBGetEndpointMaxPacketSizeErr error

// TryIOUSBGetEndpointMaxPacketSize is like [IOUSBGetEndpointMaxPacketSize] but returns an error
// instead of panicking if IOUSBGetEndpointMaxPacketSize is unavailable at run time.
func TryIOUSBGetEndpointMaxPacketSize(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor) (uint16, error) {
	if _iOUSBGetEndpointMaxPacketSize == nil {
		return 0, symbolCallError("IOUSBGetEndpointMaxPacketSize", "10.15", _iOUSBGetEndpointMaxPacketSizeErr)
	}
	return _iOUSBGetEndpointMaxPacketSize(usbDeviceSpeed, descriptor), nil
}

// IOUSBGetEndpointMaxPacketSize obtains the maximum packet size from an endpoint descriptor.
//
// It panics if IOUSBGetEndpointMaxPacketSize is unavailable at run time;
// use [TryIOUSBGetEndpointMaxPacketSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointMaxPacketSize(_:_:)
func IOUSBGetEndpointMaxPacketSize(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor) uint16 {
	result, callErr := TryIOUSBGetEndpointMaxPacketSize(usbDeviceSpeed, descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointMaxStreams func(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor, companionDescriptor *kernel.IOUSBSuperSpeedEndpointCompanionDescriptor) uint32
var _iOUSBGetEndpointMaxStreamsErr error

// TryIOUSBGetEndpointMaxStreams is like [IOUSBGetEndpointMaxStreams] but returns an error
// instead of panicking if IOUSBGetEndpointMaxStreams is unavailable at run time.
func TryIOUSBGetEndpointMaxStreams(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor, companionDescriptor *kernel.IOUSBSuperSpeedEndpointCompanionDescriptor) (uint32, error) {
	if _iOUSBGetEndpointMaxStreams == nil {
		return 0, symbolCallError("IOUSBGetEndpointMaxStreams", "10.15", _iOUSBGetEndpointMaxStreamsErr)
	}
	return _iOUSBGetEndpointMaxStreams(usbDeviceSpeed, descriptor, companionDescriptor), nil
}

// IOUSBGetEndpointMaxStreams obtains the number of supported streams.
//
// It panics if IOUSBGetEndpointMaxStreams is unavailable at run time;
// use [TryIOUSBGetEndpointMaxStreams] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointMaxStreams(_:_:_:)
func IOUSBGetEndpointMaxStreams(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor, companionDescriptor *kernel.IOUSBSuperSpeedEndpointCompanionDescriptor) uint32 {
	result, callErr := TryIOUSBGetEndpointMaxStreams(usbDeviceSpeed, descriptor, companionDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointMaxStreamsEncoded func(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor, companionDescriptor *kernel.IOUSBSuperSpeedEndpointCompanionDescriptor) uint32
var _iOUSBGetEndpointMaxStreamsEncodedErr error

// TryIOUSBGetEndpointMaxStreamsEncoded is like [IOUSBGetEndpointMaxStreamsEncoded] but returns an error
// instead of panicking if IOUSBGetEndpointMaxStreamsEncoded is unavailable at run time.
func TryIOUSBGetEndpointMaxStreamsEncoded(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor, companionDescriptor *kernel.IOUSBSuperSpeedEndpointCompanionDescriptor) (uint32, error) {
	if _iOUSBGetEndpointMaxStreamsEncoded == nil {
		return 0, symbolCallError("IOUSBGetEndpointMaxStreamsEncoded", "10.15", _iOUSBGetEndpointMaxStreamsEncodedErr)
	}
	return _iOUSBGetEndpointMaxStreamsEncoded(usbDeviceSpeed, descriptor, companionDescriptor), nil
}

// IOUSBGetEndpointMaxStreamsEncoded obtains the number of streams that an endpoint supports.
//
// It panics if IOUSBGetEndpointMaxStreamsEncoded is unavailable at run time;
// use [TryIOUSBGetEndpointMaxStreamsEncoded] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointMaxStreamsEncoded(_:_:_:)
func IOUSBGetEndpointMaxStreamsEncoded(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor, companionDescriptor *kernel.IOUSBSuperSpeedEndpointCompanionDescriptor) uint32 {
	result, callErr := TryIOUSBGetEndpointMaxStreamsEncoded(usbDeviceSpeed, descriptor, companionDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointMult func(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor, companionDescriptor *kernel.IOUSBSuperSpeedEndpointCompanionDescriptor, sspCompanionDescriptor *kernel.IOUSBSuperSpeedPlusIsochronousEndpointCompanionDescriptor) uint8
var _iOUSBGetEndpointMultErr error

// TryIOUSBGetEndpointMult is like [IOUSBGetEndpointMult] but returns an error
// instead of panicking if IOUSBGetEndpointMult is unavailable at run time.
func TryIOUSBGetEndpointMult(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor, companionDescriptor *kernel.IOUSBSuperSpeedEndpointCompanionDescriptor, sspCompanionDescriptor *kernel.IOUSBSuperSpeedPlusIsochronousEndpointCompanionDescriptor) (uint8, error) {
	if _iOUSBGetEndpointMult == nil {
		return 0, symbolCallError("IOUSBGetEndpointMult", "10.15", _iOUSBGetEndpointMultErr)
	}
	return _iOUSBGetEndpointMult(usbDeviceSpeed, descriptor, companionDescriptor, sspCompanionDescriptor), nil
}

// IOUSBGetEndpointMult.
//
// It panics if IOUSBGetEndpointMult is unavailable at run time;
// use [TryIOUSBGetEndpointMult] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointMult(_:_:_:_:)
func IOUSBGetEndpointMult(usbDeviceSpeed uint32, descriptor *kernel.IOUSBEndpointDescriptor, companionDescriptor *kernel.IOUSBSuperSpeedEndpointCompanionDescriptor, sspCompanionDescriptor *kernel.IOUSBSuperSpeedPlusIsochronousEndpointCompanionDescriptor) uint8 {
	result, callErr := TryIOUSBGetEndpointMult(usbDeviceSpeed, descriptor, companionDescriptor, sspCompanionDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointNumber func(descriptor *kernel.IOUSBEndpointDescriptor) uint8
var _iOUSBGetEndpointNumberErr error

// TryIOUSBGetEndpointNumber is like [IOUSBGetEndpointNumber] but returns an error
// instead of panicking if IOUSBGetEndpointNumber is unavailable at run time.
func TryIOUSBGetEndpointNumber(descriptor *kernel.IOUSBEndpointDescriptor) (uint8, error) {
	if _iOUSBGetEndpointNumber == nil {
		return 0, symbolCallError("IOUSBGetEndpointNumber", "10.15", _iOUSBGetEndpointNumberErr)
	}
	return _iOUSBGetEndpointNumber(descriptor), nil
}

// IOUSBGetEndpointNumber obtains the number of an endpoint from an endpoint descriptor.
//
// It panics if IOUSBGetEndpointNumber is unavailable at run time;
// use [TryIOUSBGetEndpointNumber] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointNumber(_:)
func IOUSBGetEndpointNumber(descriptor *kernel.IOUSBEndpointDescriptor) uint8 {
	result, callErr := TryIOUSBGetEndpointNumber(descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointSynchronizationType func(descriptor *kernel.IOUSBEndpointDescriptor) uint8
var _iOUSBGetEndpointSynchronizationTypeErr error

// TryIOUSBGetEndpointSynchronizationType is like [IOUSBGetEndpointSynchronizationType] but returns an error
// instead of panicking if IOUSBGetEndpointSynchronizationType is unavailable at run time.
func TryIOUSBGetEndpointSynchronizationType(descriptor *kernel.IOUSBEndpointDescriptor) (uint8, error) {
	if _iOUSBGetEndpointSynchronizationType == nil {
		return 0, symbolCallError("IOUSBGetEndpointSynchronizationType", "10.15", _iOUSBGetEndpointSynchronizationTypeErr)
	}
	return _iOUSBGetEndpointSynchronizationType(descriptor), nil
}

// IOUSBGetEndpointSynchronizationType.
//
// It panics if IOUSBGetEndpointSynchronizationType is unavailable at run time;
// use [TryIOUSBGetEndpointSynchronizationType] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointSynchronizationType(_:)
func IOUSBGetEndpointSynchronizationType(descriptor *kernel.IOUSBEndpointDescriptor) uint8 {
	result, callErr := TryIOUSBGetEndpointSynchronizationType(descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointType func(descriptor *kernel.IOUSBEndpointDescriptor) uint8
var _iOUSBGetEndpointTypeErr error

// TryIOUSBGetEndpointType is like [IOUSBGetEndpointType] but returns an error
// instead of panicking if IOUSBGetEndpointType is unavailable at run time.
func TryIOUSBGetEndpointType(descriptor *kernel.IOUSBEndpointDescriptor) (uint8, error) {
	if _iOUSBGetEndpointType == nil {
		return 0, symbolCallError("IOUSBGetEndpointType", "10.15", _iOUSBGetEndpointTypeErr)
	}
	return _iOUSBGetEndpointType(descriptor), nil
}

// IOUSBGetEndpointType obtains the type of an endpoint from an endpoint descriptor.
//
// It panics if IOUSBGetEndpointType is unavailable at run time;
// use [TryIOUSBGetEndpointType] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointType(_:)
func IOUSBGetEndpointType(descriptor *kernel.IOUSBEndpointDescriptor) uint8 {
	result, callErr := TryIOUSBGetEndpointType(descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetEndpointUsageType func(descriptor *kernel.IOUSBEndpointDescriptor) uint8
var _iOUSBGetEndpointUsageTypeErr error

// TryIOUSBGetEndpointUsageType is like [IOUSBGetEndpointUsageType] but returns an error
// instead of panicking if IOUSBGetEndpointUsageType is unavailable at run time.
func TryIOUSBGetEndpointUsageType(descriptor *kernel.IOUSBEndpointDescriptor) (uint8, error) {
	if _iOUSBGetEndpointUsageType == nil {
		return 0, symbolCallError("IOUSBGetEndpointUsageType", "10.15", _iOUSBGetEndpointUsageTypeErr)
	}
	return _iOUSBGetEndpointUsageType(descriptor), nil
}

// IOUSBGetEndpointUsageType.
//
// It panics if IOUSBGetEndpointUsageType is unavailable at run time;
// use [TryIOUSBGetEndpointUsageType] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetEndpointUsageType(_:)
func IOUSBGetEndpointUsageType(descriptor *kernel.IOUSBEndpointDescriptor) uint8 {
	result, callErr := TryIOUSBGetEndpointUsageType(descriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetNextAssociatedDescriptor func(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, parentDescriptor *kernel.IOUSBDescriptorHeader, currentDescriptor *kernel.IOUSBDescriptorHeader) *kernel.IOUSBDescriptorHeader
var _iOUSBGetNextAssociatedDescriptorErr error

// TryIOUSBGetNextAssociatedDescriptor is like [IOUSBGetNextAssociatedDescriptor] but returns an error
// instead of panicking if IOUSBGetNextAssociatedDescriptor is unavailable at run time.
func TryIOUSBGetNextAssociatedDescriptor(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, parentDescriptor *kernel.IOUSBDescriptorHeader, currentDescriptor *kernel.IOUSBDescriptorHeader) (*kernel.IOUSBDescriptorHeader, error) {
	if _iOUSBGetNextAssociatedDescriptor == nil {
		return nil, symbolCallError("IOUSBGetNextAssociatedDescriptor", "10.15", _iOUSBGetNextAssociatedDescriptorErr)
	}
	return _iOUSBGetNextAssociatedDescriptor(configurationDescriptor, parentDescriptor, currentDescriptor), nil
}

// IOUSBGetNextAssociatedDescriptor obtains the next associated descriptor in a configuration descriptor.
//
// It panics if IOUSBGetNextAssociatedDescriptor is unavailable at run time;
// use [TryIOUSBGetNextAssociatedDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetNextAssociatedDescriptor(_:_:_:)
func IOUSBGetNextAssociatedDescriptor(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, parentDescriptor *kernel.IOUSBDescriptorHeader, currentDescriptor *kernel.IOUSBDescriptorHeader) *kernel.IOUSBDescriptorHeader {
	result, callErr := TryIOUSBGetNextAssociatedDescriptor(configurationDescriptor, parentDescriptor, currentDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetNextAssociatedDescriptorWithType func(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, parentDescriptor *kernel.IOUSBDescriptorHeader, currentDescriptor *kernel.IOUSBDescriptorHeader, type_ uint8) *kernel.IOUSBDescriptorHeader
var _iOUSBGetNextAssociatedDescriptorWithTypeErr error

// TryIOUSBGetNextAssociatedDescriptorWithType is like [IOUSBGetNextAssociatedDescriptorWithType] but returns an error
// instead of panicking if IOUSBGetNextAssociatedDescriptorWithType is unavailable at run time.
func TryIOUSBGetNextAssociatedDescriptorWithType(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, parentDescriptor *kernel.IOUSBDescriptorHeader, currentDescriptor *kernel.IOUSBDescriptorHeader, type_ uint8) (*kernel.IOUSBDescriptorHeader, error) {
	if _iOUSBGetNextAssociatedDescriptorWithType == nil {
		return nil, symbolCallError("IOUSBGetNextAssociatedDescriptorWithType", "10.15", _iOUSBGetNextAssociatedDescriptorWithTypeErr)
	}
	return _iOUSBGetNextAssociatedDescriptorWithType(configurationDescriptor, parentDescriptor, currentDescriptor, type_), nil
}

// IOUSBGetNextAssociatedDescriptorWithType obtains the next associated descriptor in a configuration descriptor and matches the type.
//
// It panics if IOUSBGetNextAssociatedDescriptorWithType is unavailable at run time;
// use [TryIOUSBGetNextAssociatedDescriptorWithType] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetNextAssociatedDescriptorWithType(_:_:_:_:)
func IOUSBGetNextAssociatedDescriptorWithType(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, parentDescriptor *kernel.IOUSBDescriptorHeader, currentDescriptor *kernel.IOUSBDescriptorHeader, type_ uint8) *kernel.IOUSBDescriptorHeader {
	result, callErr := TryIOUSBGetNextAssociatedDescriptorWithType(configurationDescriptor, parentDescriptor, currentDescriptor, type_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetNextCapabilityDescriptor func(bosDescriptor *kernel.IOUSBBOSDescriptor, currentDescriptor *kernel.IOUSBDeviceCapabilityDescriptorHeader) *kernel.IOUSBDeviceCapabilityDescriptorHeader
var _iOUSBGetNextCapabilityDescriptorErr error

// TryIOUSBGetNextCapabilityDescriptor is like [IOUSBGetNextCapabilityDescriptor] but returns an error
// instead of panicking if IOUSBGetNextCapabilityDescriptor is unavailable at run time.
func TryIOUSBGetNextCapabilityDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor, currentDescriptor *kernel.IOUSBDeviceCapabilityDescriptorHeader) (*kernel.IOUSBDeviceCapabilityDescriptorHeader, error) {
	if _iOUSBGetNextCapabilityDescriptor == nil {
		return nil, symbolCallError("IOUSBGetNextCapabilityDescriptor", "10.15", _iOUSBGetNextCapabilityDescriptorErr)
	}
	return _iOUSBGetNextCapabilityDescriptor(bosDescriptor, currentDescriptor), nil
}

// IOUSBGetNextCapabilityDescriptor obtains the next device capability descriptor in a BOS descriptor.
//
// It panics if IOUSBGetNextCapabilityDescriptor is unavailable at run time;
// use [TryIOUSBGetNextCapabilityDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetNextCapabilityDescriptor(_:_:)
func IOUSBGetNextCapabilityDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor, currentDescriptor *kernel.IOUSBDeviceCapabilityDescriptorHeader) *kernel.IOUSBDeviceCapabilityDescriptorHeader {
	result, callErr := TryIOUSBGetNextCapabilityDescriptor(bosDescriptor, currentDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetNextCapabilityDescriptorWithType func(bosDescriptor *kernel.IOUSBBOSDescriptor, currentDescriptor *kernel.IOUSBDeviceCapabilityDescriptorHeader, type_ uint8) *kernel.IOUSBDeviceCapabilityDescriptorHeader
var _iOUSBGetNextCapabilityDescriptorWithTypeErr error

// TryIOUSBGetNextCapabilityDescriptorWithType is like [IOUSBGetNextCapabilityDescriptorWithType] but returns an error
// instead of panicking if IOUSBGetNextCapabilityDescriptorWithType is unavailable at run time.
func TryIOUSBGetNextCapabilityDescriptorWithType(bosDescriptor *kernel.IOUSBBOSDescriptor, currentDescriptor *kernel.IOUSBDeviceCapabilityDescriptorHeader, type_ uint8) (*kernel.IOUSBDeviceCapabilityDescriptorHeader, error) {
	if _iOUSBGetNextCapabilityDescriptorWithType == nil {
		return nil, symbolCallError("IOUSBGetNextCapabilityDescriptorWithType", "10.15", _iOUSBGetNextCapabilityDescriptorWithTypeErr)
	}
	return _iOUSBGetNextCapabilityDescriptorWithType(bosDescriptor, currentDescriptor, type_), nil
}

// IOUSBGetNextCapabilityDescriptorWithType obtains the next descriptor matching a specific type within a BOS descriptor.
//
// It panics if IOUSBGetNextCapabilityDescriptorWithType is unavailable at run time;
// use [TryIOUSBGetNextCapabilityDescriptorWithType] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetNextCapabilityDescriptorWithType(_:_:_:)
func IOUSBGetNextCapabilityDescriptorWithType(bosDescriptor *kernel.IOUSBBOSDescriptor, currentDescriptor *kernel.IOUSBDeviceCapabilityDescriptorHeader, type_ uint8) *kernel.IOUSBDeviceCapabilityDescriptorHeader {
	result, callErr := TryIOUSBGetNextCapabilityDescriptorWithType(bosDescriptor, currentDescriptor, type_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetNextDescriptor func(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader) *kernel.IOUSBDescriptorHeader
var _iOUSBGetNextDescriptorErr error

// TryIOUSBGetNextDescriptor is like [IOUSBGetNextDescriptor] but returns an error
// instead of panicking if IOUSBGetNextDescriptor is unavailable at run time.
func TryIOUSBGetNextDescriptor(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader) (*kernel.IOUSBDescriptorHeader, error) {
	if _iOUSBGetNextDescriptor == nil {
		return nil, symbolCallError("IOUSBGetNextDescriptor", "10.15", _iOUSBGetNextDescriptorErr)
	}
	return _iOUSBGetNextDescriptor(configurationDescriptor, currentDescriptor), nil
}

// IOUSBGetNextDescriptor obtains the next descriptor in a configuration descriptor.
//
// It panics if IOUSBGetNextDescriptor is unavailable at run time;
// use [TryIOUSBGetNextDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetNextDescriptor(_:_:)
func IOUSBGetNextDescriptor(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader) *kernel.IOUSBDescriptorHeader {
	result, callErr := TryIOUSBGetNextDescriptor(configurationDescriptor, currentDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetNextDescriptorWithType func(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader, type_ uint8) *kernel.IOUSBDescriptorHeader
var _iOUSBGetNextDescriptorWithTypeErr error

// TryIOUSBGetNextDescriptorWithType is like [IOUSBGetNextDescriptorWithType] but returns an error
// instead of panicking if IOUSBGetNextDescriptorWithType is unavailable at run time.
func TryIOUSBGetNextDescriptorWithType(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader, type_ uint8) (*kernel.IOUSBDescriptorHeader, error) {
	if _iOUSBGetNextDescriptorWithType == nil {
		return nil, symbolCallError("IOUSBGetNextDescriptorWithType", "10.15", _iOUSBGetNextDescriptorWithTypeErr)
	}
	return _iOUSBGetNextDescriptorWithType(configurationDescriptor, currentDescriptor, type_), nil
}

// IOUSBGetNextDescriptorWithType obtains the next descriptor in a configuration descriptor that matches the type.
//
// It panics if IOUSBGetNextDescriptorWithType is unavailable at run time;
// use [TryIOUSBGetNextDescriptorWithType] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetNextDescriptorWithType(_:_:_:)
func IOUSBGetNextDescriptorWithType(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader, type_ uint8) *kernel.IOUSBDescriptorHeader {
	result, callErr := TryIOUSBGetNextDescriptorWithType(configurationDescriptor, currentDescriptor, type_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetNextEndpointDescriptor func(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, interfaceDescriptor *kernel.IOUSBInterfaceDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader) *kernel.IOUSBEndpointDescriptor
var _iOUSBGetNextEndpointDescriptorErr error

// TryIOUSBGetNextEndpointDescriptor is like [IOUSBGetNextEndpointDescriptor] but returns an error
// instead of panicking if IOUSBGetNextEndpointDescriptor is unavailable at run time.
func TryIOUSBGetNextEndpointDescriptor(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, interfaceDescriptor *kernel.IOUSBInterfaceDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader) (*kernel.IOUSBEndpointDescriptor, error) {
	if _iOUSBGetNextEndpointDescriptor == nil {
		return nil, symbolCallError("IOUSBGetNextEndpointDescriptor", "10.15", _iOUSBGetNextEndpointDescriptorErr)
	}
	return _iOUSBGetNextEndpointDescriptor(configurationDescriptor, interfaceDescriptor, currentDescriptor), nil
}

// IOUSBGetNextEndpointDescriptor obtains the next endpoint descriptor for an interface descriptor.
//
// It panics if IOUSBGetNextEndpointDescriptor is unavailable at run time;
// use [TryIOUSBGetNextEndpointDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetNextEndpointDescriptor(_:_:_:)
func IOUSBGetNextEndpointDescriptor(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, interfaceDescriptor *kernel.IOUSBInterfaceDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader) *kernel.IOUSBEndpointDescriptor {
	result, callErr := TryIOUSBGetNextEndpointDescriptor(configurationDescriptor, interfaceDescriptor, currentDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetNextInterfaceAssociationDescriptor func(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader) *kernel.IOUSBInterfaceAssociationDescriptor
var _iOUSBGetNextInterfaceAssociationDescriptorErr error

// TryIOUSBGetNextInterfaceAssociationDescriptor is like [IOUSBGetNextInterfaceAssociationDescriptor] but returns an error
// instead of panicking if IOUSBGetNextInterfaceAssociationDescriptor is unavailable at run time.
func TryIOUSBGetNextInterfaceAssociationDescriptor(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader) (*kernel.IOUSBInterfaceAssociationDescriptor, error) {
	if _iOUSBGetNextInterfaceAssociationDescriptor == nil {
		return nil, symbolCallError("IOUSBGetNextInterfaceAssociationDescriptor", "10.15", _iOUSBGetNextInterfaceAssociationDescriptorErr)
	}
	return _iOUSBGetNextInterfaceAssociationDescriptor(configurationDescriptor, currentDescriptor), nil
}

// IOUSBGetNextInterfaceAssociationDescriptor obtains the next interface association descriptor in a configuration descriptor.
//
// It panics if IOUSBGetNextInterfaceAssociationDescriptor is unavailable at run time;
// use [TryIOUSBGetNextInterfaceAssociationDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetNextInterfaceAssociationDescriptor(_:_:)
func IOUSBGetNextInterfaceAssociationDescriptor(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader) *kernel.IOUSBInterfaceAssociationDescriptor {
	result, callErr := TryIOUSBGetNextInterfaceAssociationDescriptor(configurationDescriptor, currentDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetNextInterfaceDescriptor func(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader) *kernel.IOUSBInterfaceDescriptor
var _iOUSBGetNextInterfaceDescriptorErr error

// TryIOUSBGetNextInterfaceDescriptor is like [IOUSBGetNextInterfaceDescriptor] but returns an error
// instead of panicking if IOUSBGetNextInterfaceDescriptor is unavailable at run time.
func TryIOUSBGetNextInterfaceDescriptor(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader) (*kernel.IOUSBInterfaceDescriptor, error) {
	if _iOUSBGetNextInterfaceDescriptor == nil {
		return nil, symbolCallError("IOUSBGetNextInterfaceDescriptor", "10.15", _iOUSBGetNextInterfaceDescriptorErr)
	}
	return _iOUSBGetNextInterfaceDescriptor(configurationDescriptor, currentDescriptor), nil
}

// IOUSBGetNextInterfaceDescriptor obtains the next interface descriptor in a configuration descriptor.
//
// It panics if IOUSBGetNextInterfaceDescriptor is unavailable at run time;
// use [TryIOUSBGetNextInterfaceDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetNextInterfaceDescriptor(_:_:)
func IOUSBGetNextInterfaceDescriptor(configurationDescriptor *kernel.IOUSBConfigurationDescriptor, currentDescriptor *kernel.IOUSBDescriptorHeader) *kernel.IOUSBInterfaceDescriptor {
	result, callErr := TryIOUSBGetNextInterfaceDescriptor(configurationDescriptor, currentDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetPlatformCapabilityDescriptor func(bosDescriptor *kernel.IOUSBBOSDescriptor) *kernel.IOUSBPlatformCapabilityDescriptor
var _iOUSBGetPlatformCapabilityDescriptorErr error

// TryIOUSBGetPlatformCapabilityDescriptor is like [IOUSBGetPlatformCapabilityDescriptor] but returns an error
// instead of panicking if IOUSBGetPlatformCapabilityDescriptor is unavailable at run time.
func TryIOUSBGetPlatformCapabilityDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor) (*kernel.IOUSBPlatformCapabilityDescriptor, error) {
	if _iOUSBGetPlatformCapabilityDescriptor == nil {
		return nil, symbolCallError("IOUSBGetPlatformCapabilityDescriptor", "10.15", _iOUSBGetPlatformCapabilityDescriptorErr)
	}
	return _iOUSBGetPlatformCapabilityDescriptor(bosDescriptor), nil
}

// IOUSBGetPlatformCapabilityDescriptor.
//
// It panics if IOUSBGetPlatformCapabilityDescriptor is unavailable at run time;
// use [TryIOUSBGetPlatformCapabilityDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetPlatformCapabilityDescriptor(_:)
func IOUSBGetPlatformCapabilityDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor) *kernel.IOUSBPlatformCapabilityDescriptor {
	result, callErr := TryIOUSBGetPlatformCapabilityDescriptor(bosDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetPlatformCapabilityDescriptorWithUUID func(bosDescriptor *kernel.IOUSBBOSDescriptor, uuid *[16]byte) *kernel.IOUSBPlatformCapabilityDescriptor
var _iOUSBGetPlatformCapabilityDescriptorWithUUIDErr error

// TryIOUSBGetPlatformCapabilityDescriptorWithUUID is like [IOUSBGetPlatformCapabilityDescriptorWithUUID] but returns an error
// instead of panicking if IOUSBGetPlatformCapabilityDescriptorWithUUID is unavailable at run time.
func TryIOUSBGetPlatformCapabilityDescriptorWithUUID(bosDescriptor *kernel.IOUSBBOSDescriptor, uuid [16]byte) (*kernel.IOUSBPlatformCapabilityDescriptor, error) {
	if _iOUSBGetPlatformCapabilityDescriptorWithUUID == nil {
		return nil, symbolCallError("IOUSBGetPlatformCapabilityDescriptorWithUUID", "10.15", _iOUSBGetPlatformCapabilityDescriptorWithUUIDErr)
	}
	return _iOUSBGetPlatformCapabilityDescriptorWithUUID(bosDescriptor, &uuid), nil
}

// IOUSBGetPlatformCapabilityDescriptorWithUUID.
//
// It panics if IOUSBGetPlatformCapabilityDescriptorWithUUID is unavailable at run time;
// use [TryIOUSBGetPlatformCapabilityDescriptorWithUUID] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetPlatformCapabilityDescriptorWithUUID(_:_:)
func IOUSBGetPlatformCapabilityDescriptorWithUUID(bosDescriptor *kernel.IOUSBBOSDescriptor, uuid [16]byte) *kernel.IOUSBPlatformCapabilityDescriptor {
	result, callErr := TryIOUSBGetPlatformCapabilityDescriptorWithUUID(bosDescriptor, uuid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetSuperSpeedDeviceCapabilityDescriptor func(bosDescriptor *kernel.IOUSBBOSDescriptor) *kernel.IOUSBDeviceCapabilitySuperSpeedUSB
var _iOUSBGetSuperSpeedDeviceCapabilityDescriptorErr error

// TryIOUSBGetSuperSpeedDeviceCapabilityDescriptor is like [IOUSBGetSuperSpeedDeviceCapabilityDescriptor] but returns an error
// instead of panicking if IOUSBGetSuperSpeedDeviceCapabilityDescriptor is unavailable at run time.
func TryIOUSBGetSuperSpeedDeviceCapabilityDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor) (*kernel.IOUSBDeviceCapabilitySuperSpeedUSB, error) {
	if _iOUSBGetSuperSpeedDeviceCapabilityDescriptor == nil {
		return nil, symbolCallError("IOUSBGetSuperSpeedDeviceCapabilityDescriptor", "10.15", _iOUSBGetSuperSpeedDeviceCapabilityDescriptorErr)
	}
	return _iOUSBGetSuperSpeedDeviceCapabilityDescriptor(bosDescriptor), nil
}

// IOUSBGetSuperSpeedDeviceCapabilityDescriptor obtains the first SuperSpeed capability descriptor in a BOS descriptor.
//
// It panics if IOUSBGetSuperSpeedDeviceCapabilityDescriptor is unavailable at run time;
// use [TryIOUSBGetSuperSpeedDeviceCapabilityDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetSuperSpeedDeviceCapabilityDescriptor(_:)
func IOUSBGetSuperSpeedDeviceCapabilityDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor) *kernel.IOUSBDeviceCapabilitySuperSpeedUSB {
	result, callErr := TryIOUSBGetSuperSpeedDeviceCapabilityDescriptor(bosDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor func(bosDescriptor *kernel.IOUSBBOSDescriptor) *kernel.IOUSBDeviceCapabilitySuperSpeedPlusUSB
var _iOUSBGetSuperSpeedPlusDeviceCapabilityDescriptorErr error

// TryIOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor is like [IOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor] but returns an error
// instead of panicking if IOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor is unavailable at run time.
func TryIOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor) (*kernel.IOUSBDeviceCapabilitySuperSpeedPlusUSB, error) {
	if _iOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor == nil {
		return nil, symbolCallError("IOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor", "10.15", _iOUSBGetSuperSpeedPlusDeviceCapabilityDescriptorErr)
	}
	return _iOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor(bosDescriptor), nil
}

// IOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor.
//
// It panics if IOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor is unavailable at run time;
// use [TryIOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor(_:)
func IOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor) *kernel.IOUSBDeviceCapabilitySuperSpeedPlusUSB {
	result, callErr := TryIOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor(bosDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBGetUSB20ExtensionDeviceCapabilityDescriptor func(bosDescriptor *kernel.IOUSBBOSDescriptor) *kernel.IOUSBDeviceCapabilityUSB2Extension
var _iOUSBGetUSB20ExtensionDeviceCapabilityDescriptorErr error

// TryIOUSBGetUSB20ExtensionDeviceCapabilityDescriptor is like [IOUSBGetUSB20ExtensionDeviceCapabilityDescriptor] but returns an error
// instead of panicking if IOUSBGetUSB20ExtensionDeviceCapabilityDescriptor is unavailable at run time.
func TryIOUSBGetUSB20ExtensionDeviceCapabilityDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor) (*kernel.IOUSBDeviceCapabilityUSB2Extension, error) {
	if _iOUSBGetUSB20ExtensionDeviceCapabilityDescriptor == nil {
		return nil, symbolCallError("IOUSBGetUSB20ExtensionDeviceCapabilityDescriptor", "10.15", _iOUSBGetUSB20ExtensionDeviceCapabilityDescriptorErr)
	}
	return _iOUSBGetUSB20ExtensionDeviceCapabilityDescriptor(bosDescriptor), nil
}

// IOUSBGetUSB20ExtensionDeviceCapabilityDescriptor obtains the first USB 2.0 extension capability descriptor in a BOS descriptor.
//
// It panics if IOUSBGetUSB20ExtensionDeviceCapabilityDescriptor is unavailable at run time;
// use [TryIOUSBGetUSB20ExtensionDeviceCapabilityDescriptor] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBGetUSB20ExtensionDeviceCapabilityDescriptor(_:)
func IOUSBGetUSB20ExtensionDeviceCapabilityDescriptor(bosDescriptor *kernel.IOUSBBOSDescriptor) *kernel.IOUSBDeviceCapabilityUSB2Extension {
	result, callErr := TryIOUSBGetUSB20ExtensionDeviceCapabilityDescriptor(bosDescriptor)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBHostCIControllerStateToString func(controllerState IOUSBHostCIControllerState) *byte
var _iOUSBHostCIControllerStateToStringErr error

// TryIOUSBHostCIControllerStateToString is like [IOUSBHostCIControllerStateToString] but returns an error
// instead of panicking if IOUSBHostCIControllerStateToString is unavailable at run time.
func TryIOUSBHostCIControllerStateToString(controllerState IOUSBHostCIControllerState) (*byte, error) {
	if _iOUSBHostCIControllerStateToString == nil {
		return nil, symbolCallError("IOUSBHostCIControllerStateToString", "10.15", _iOUSBHostCIControllerStateToStringErr)
	}
	return _iOUSBHostCIControllerStateToString(controllerState), nil
}

// IOUSBHostCIControllerStateToString.
//
// It panics if IOUSBHostCIControllerStateToString is unavailable at run time;
// use [TryIOUSBHostCIControllerStateToString] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBHostCIControllerStateToString(_:)
func IOUSBHostCIControllerStateToString(controllerState IOUSBHostCIControllerState) *byte {
	result, callErr := TryIOUSBHostCIControllerStateToString(controllerState)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBHostCIDeviceSpeedToString func(speed IOUSBHostCIDeviceSpeed) *byte
var _iOUSBHostCIDeviceSpeedToStringErr error

// TryIOUSBHostCIDeviceSpeedToString is like [IOUSBHostCIDeviceSpeedToString] but returns an error
// instead of panicking if IOUSBHostCIDeviceSpeedToString is unavailable at run time.
func TryIOUSBHostCIDeviceSpeedToString(speed IOUSBHostCIDeviceSpeed) (*byte, error) {
	if _iOUSBHostCIDeviceSpeedToString == nil {
		return nil, symbolCallError("IOUSBHostCIDeviceSpeedToString", "10.15", _iOUSBHostCIDeviceSpeedToStringErr)
	}
	return _iOUSBHostCIDeviceSpeedToString(speed), nil
}

// IOUSBHostCIDeviceSpeedToString.
//
// It panics if IOUSBHostCIDeviceSpeedToString is unavailable at run time;
// use [TryIOUSBHostCIDeviceSpeedToString] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBHostCIDeviceSpeedToString(_:)
func IOUSBHostCIDeviceSpeedToString(speed IOUSBHostCIDeviceSpeed) *byte {
	result, callErr := TryIOUSBHostCIDeviceSpeedToString(speed)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBHostCIDeviceStateToString func(deviceState IOUSBHostCIDeviceState) *byte
var _iOUSBHostCIDeviceStateToStringErr error

// TryIOUSBHostCIDeviceStateToString is like [IOUSBHostCIDeviceStateToString] but returns an error
// instead of panicking if IOUSBHostCIDeviceStateToString is unavailable at run time.
func TryIOUSBHostCIDeviceStateToString(deviceState IOUSBHostCIDeviceState) (*byte, error) {
	if _iOUSBHostCIDeviceStateToString == nil {
		return nil, symbolCallError("IOUSBHostCIDeviceStateToString", "10.15", _iOUSBHostCIDeviceStateToStringErr)
	}
	return _iOUSBHostCIDeviceStateToString(deviceState), nil
}

// IOUSBHostCIDeviceStateToString.
//
// It panics if IOUSBHostCIDeviceStateToString is unavailable at run time;
// use [TryIOUSBHostCIDeviceStateToString] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBHostCIDeviceStateToString(_:)
func IOUSBHostCIDeviceStateToString(deviceState IOUSBHostCIDeviceState) *byte {
	result, callErr := TryIOUSBHostCIDeviceStateToString(deviceState)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBHostCIEndpointStateToString func(endpointState IOUSBHostCIEndpointState) *byte
var _iOUSBHostCIEndpointStateToStringErr error

// TryIOUSBHostCIEndpointStateToString is like [IOUSBHostCIEndpointStateToString] but returns an error
// instead of panicking if IOUSBHostCIEndpointStateToString is unavailable at run time.
func TryIOUSBHostCIEndpointStateToString(endpointState IOUSBHostCIEndpointState) (*byte, error) {
	if _iOUSBHostCIEndpointStateToString == nil {
		return nil, symbolCallError("IOUSBHostCIEndpointStateToString", "10.15", _iOUSBHostCIEndpointStateToStringErr)
	}
	return _iOUSBHostCIEndpointStateToString(endpointState), nil
}

// IOUSBHostCIEndpointStateToString.
//
// It panics if IOUSBHostCIEndpointStateToString is unavailable at run time;
// use [TryIOUSBHostCIEndpointStateToString] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBHostCIEndpointStateToString(_:)
func IOUSBHostCIEndpointStateToString(endpointState IOUSBHostCIEndpointState) *byte {
	result, callErr := TryIOUSBHostCIEndpointStateToString(endpointState)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBHostCIExceptionTypeToString func(exceptionType IOUSBHostCIExceptionType) *byte
var _iOUSBHostCIExceptionTypeToStringErr error

// TryIOUSBHostCIExceptionTypeToString is like [IOUSBHostCIExceptionTypeToString] but returns an error
// instead of panicking if IOUSBHostCIExceptionTypeToString is unavailable at run time.
func TryIOUSBHostCIExceptionTypeToString(exceptionType IOUSBHostCIExceptionType) (*byte, error) {
	if _iOUSBHostCIExceptionTypeToString == nil {
		return nil, symbolCallError("IOUSBHostCIExceptionTypeToString", "10.15", _iOUSBHostCIExceptionTypeToStringErr)
	}
	return _iOUSBHostCIExceptionTypeToString(exceptionType), nil
}

// IOUSBHostCIExceptionTypeToString.
//
// It panics if IOUSBHostCIExceptionTypeToString is unavailable at run time;
// use [TryIOUSBHostCIExceptionTypeToString] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBHostCIExceptionTypeToString(_:)
func IOUSBHostCIExceptionTypeToString(exceptionType IOUSBHostCIExceptionType) *byte {
	result, callErr := TryIOUSBHostCIExceptionTypeToString(exceptionType)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBHostCILinkStateEnabled func(linkState IOUSBHostCILinkState) bool
var _iOUSBHostCILinkStateEnabledErr error

// TryIOUSBHostCILinkStateEnabled is like [IOUSBHostCILinkStateEnabled] but returns an error
// instead of panicking if IOUSBHostCILinkStateEnabled is unavailable at run time.
func TryIOUSBHostCILinkStateEnabled(linkState IOUSBHostCILinkState) (bool, error) {
	if _iOUSBHostCILinkStateEnabled == nil {
		return false, symbolCallError("IOUSBHostCILinkStateEnabled", "10.15", _iOUSBHostCILinkStateEnabledErr)
	}
	return _iOUSBHostCILinkStateEnabled(linkState), nil
}

// IOUSBHostCILinkStateEnabled.
//
// It panics if IOUSBHostCILinkStateEnabled is unavailable at run time;
// use [TryIOUSBHostCILinkStateEnabled] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBHostCILinkStateEnabled(_:)
func IOUSBHostCILinkStateEnabled(linkState IOUSBHostCILinkState) bool {
	result, callErr := TryIOUSBHostCILinkStateEnabled(linkState)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBHostCILinkStateToString func(linkState IOUSBHostCILinkState) *byte
var _iOUSBHostCILinkStateToStringErr error

// TryIOUSBHostCILinkStateToString is like [IOUSBHostCILinkStateToString] but returns an error
// instead of panicking if IOUSBHostCILinkStateToString is unavailable at run time.
func TryIOUSBHostCILinkStateToString(linkState IOUSBHostCILinkState) (*byte, error) {
	if _iOUSBHostCILinkStateToString == nil {
		return nil, symbolCallError("IOUSBHostCILinkStateToString", "10.15", _iOUSBHostCILinkStateToStringErr)
	}
	return _iOUSBHostCILinkStateToString(linkState), nil
}

// IOUSBHostCILinkStateToString.
//
// It panics if IOUSBHostCILinkStateToString is unavailable at run time;
// use [TryIOUSBHostCILinkStateToString] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBHostCILinkStateToString(_:)
func IOUSBHostCILinkStateToString(linkState IOUSBHostCILinkState) *byte {
	result, callErr := TryIOUSBHostCILinkStateToString(linkState)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBHostCIMessageStatusFromIOReturn func(status int32) IOUSBHostCIMessageStatus
var _iOUSBHostCIMessageStatusFromIOReturnErr error

// TryIOUSBHostCIMessageStatusFromIOReturn is like [IOUSBHostCIMessageStatusFromIOReturn] but returns an error
// instead of panicking if IOUSBHostCIMessageStatusFromIOReturn is unavailable at run time.
func TryIOUSBHostCIMessageStatusFromIOReturn(status int32) (IOUSBHostCIMessageStatus, error) {
	if _iOUSBHostCIMessageStatusFromIOReturn == nil {
		return *new(IOUSBHostCIMessageStatus), symbolCallError("IOUSBHostCIMessageStatusFromIOReturn", "10.15", _iOUSBHostCIMessageStatusFromIOReturnErr)
	}
	return _iOUSBHostCIMessageStatusFromIOReturn(status), nil
}

// IOUSBHostCIMessageStatusFromIOReturn.
//
// It panics if IOUSBHostCIMessageStatusFromIOReturn is unavailable at run time;
// use [TryIOUSBHostCIMessageStatusFromIOReturn] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBHostCIMessageStatusFromIOReturn(_:)
func IOUSBHostCIMessageStatusFromIOReturn(status int32) IOUSBHostCIMessageStatus {
	result, callErr := TryIOUSBHostCIMessageStatusFromIOReturn(status)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBHostCIMessageStatusToIOReturn func(status IOUSBHostCIMessageStatus) int32
var _iOUSBHostCIMessageStatusToIOReturnErr error

// TryIOUSBHostCIMessageStatusToIOReturn is like [IOUSBHostCIMessageStatusToIOReturn] but returns an error
// instead of panicking if IOUSBHostCIMessageStatusToIOReturn is unavailable at run time.
func TryIOUSBHostCIMessageStatusToIOReturn(status IOUSBHostCIMessageStatus) (int32, error) {
	if _iOUSBHostCIMessageStatusToIOReturn == nil {
		return 0, symbolCallError("IOUSBHostCIMessageStatusToIOReturn", "10.15", _iOUSBHostCIMessageStatusToIOReturnErr)
	}
	return _iOUSBHostCIMessageStatusToIOReturn(status), nil
}

// IOUSBHostCIMessageStatusToIOReturn.
//
// It panics if IOUSBHostCIMessageStatusToIOReturn is unavailable at run time;
// use [TryIOUSBHostCIMessageStatusToIOReturn] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBHostCIMessageStatusToIOReturn(_:)
func IOUSBHostCIMessageStatusToIOReturn(status IOUSBHostCIMessageStatus) int32 {
	result, callErr := TryIOUSBHostCIMessageStatusToIOReturn(status)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBHostCIMessageStatusToString func(status IOUSBHostCIMessageStatus) *byte
var _iOUSBHostCIMessageStatusToStringErr error

// TryIOUSBHostCIMessageStatusToString is like [IOUSBHostCIMessageStatusToString] but returns an error
// instead of panicking if IOUSBHostCIMessageStatusToString is unavailable at run time.
func TryIOUSBHostCIMessageStatusToString(status IOUSBHostCIMessageStatus) (*byte, error) {
	if _iOUSBHostCIMessageStatusToString == nil {
		return nil, symbolCallError("IOUSBHostCIMessageStatusToString", "10.15", _iOUSBHostCIMessageStatusToStringErr)
	}
	return _iOUSBHostCIMessageStatusToString(status), nil
}

// IOUSBHostCIMessageStatusToString.
//
// It panics if IOUSBHostCIMessageStatusToString is unavailable at run time;
// use [TryIOUSBHostCIMessageStatusToString] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBHostCIMessageStatusToString(_:)
func IOUSBHostCIMessageStatusToString(status IOUSBHostCIMessageStatus) *byte {
	result, callErr := TryIOUSBHostCIMessageStatusToString(status)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBHostCIMessageTypeToString func(type_ IOUSBHostCIMessageType) *byte
var _iOUSBHostCIMessageTypeToStringErr error

// TryIOUSBHostCIMessageTypeToString is like [IOUSBHostCIMessageTypeToString] but returns an error
// instead of panicking if IOUSBHostCIMessageTypeToString is unavailable at run time.
func TryIOUSBHostCIMessageTypeToString(type_ IOUSBHostCIMessageType) (*byte, error) {
	if _iOUSBHostCIMessageTypeToString == nil {
		return nil, symbolCallError("IOUSBHostCIMessageTypeToString", "10.15", _iOUSBHostCIMessageTypeToStringErr)
	}
	return _iOUSBHostCIMessageTypeToString(type_), nil
}

// IOUSBHostCIMessageTypeToString.
//
// It panics if IOUSBHostCIMessageTypeToString is unavailable at run time;
// use [TryIOUSBHostCIMessageTypeToString] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBHostCIMessageTypeToString(_:)
func IOUSBHostCIMessageTypeToString(type_ IOUSBHostCIMessageType) *byte {
	result, callErr := TryIOUSBHostCIMessageTypeToString(type_)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _iOUSBHostCIPortStateToString func(portState IOUSBHostCIPortState) *byte
var _iOUSBHostCIPortStateToStringErr error

// TryIOUSBHostCIPortStateToString is like [IOUSBHostCIPortStateToString] but returns an error
// instead of panicking if IOUSBHostCIPortStateToString is unavailable at run time.
func TryIOUSBHostCIPortStateToString(portState IOUSBHostCIPortState) (*byte, error) {
	if _iOUSBHostCIPortStateToString == nil {
		return nil, symbolCallError("IOUSBHostCIPortStateToString", "10.15", _iOUSBHostCIPortStateToStringErr)
	}
	return _iOUSBHostCIPortStateToString(portState), nil
}

// IOUSBHostCIPortStateToString.
//
// It panics if IOUSBHostCIPortStateToString is unavailable at run time;
// use [TryIOUSBHostCIPortStateToString] to get an error instead.
//
// See: https://developer.apple.com/documentation/IOUSBHost/IOUSBHostCIPortStateToString(_:)
func IOUSBHostCIPortStateToString(portState IOUSBHostCIPortState) *byte {
	result, callErr := TryIOUSBHostCIPortStateToString(portState)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerFunc(&_iOUSBGetBillboardDescriptor, &_iOUSBGetBillboardDescriptorErr, frameworkHandle, "IOUSBGetBillboardDescriptor", "10.15")
	registerFunc(&_iOUSBGetConfigurationMaxPowerMilliAmps, &_iOUSBGetConfigurationMaxPowerMilliAmpsErr, frameworkHandle, "IOUSBGetConfigurationMaxPowerMilliAmps", "10.15")
	registerFunc(&_iOUSBGetContainerIDDescriptor, &_iOUSBGetContainerIDDescriptorErr, frameworkHandle, "IOUSBGetContainerIDDescriptor", "10.15")
	registerFunc(&_iOUSBGetEndpointAddress, &_iOUSBGetEndpointAddressErr, frameworkHandle, "IOUSBGetEndpointAddress", "10.15")
	registerFunc(&_iOUSBGetEndpointBurstSize, &_iOUSBGetEndpointBurstSizeErr, frameworkHandle, "IOUSBGetEndpointBurstSize", "10.15")
	registerFunc(&_iOUSBGetEndpointDirection, &_iOUSBGetEndpointDirectionErr, frameworkHandle, "IOUSBGetEndpointDirection", "10.15")
	registerFunc(&_iOUSBGetEndpointIntervalEncodedMicroframes, &_iOUSBGetEndpointIntervalEncodedMicroframesErr, frameworkHandle, "IOUSBGetEndpointIntervalEncodedMicroframes", "10.15")
	registerFunc(&_iOUSBGetEndpointIntervalFrames, &_iOUSBGetEndpointIntervalFramesErr, frameworkHandle, "IOUSBGetEndpointIntervalFrames", "10.15")
	registerFunc(&_iOUSBGetEndpointIntervalMicroframes, &_iOUSBGetEndpointIntervalMicroframesErr, frameworkHandle, "IOUSBGetEndpointIntervalMicroframes", "10.15")
	registerFunc(&_iOUSBGetEndpointMaxPacketSize, &_iOUSBGetEndpointMaxPacketSizeErr, frameworkHandle, "IOUSBGetEndpointMaxPacketSize", "10.15")
	registerFunc(&_iOUSBGetEndpointMaxStreams, &_iOUSBGetEndpointMaxStreamsErr, frameworkHandle, "IOUSBGetEndpointMaxStreams", "10.15")
	registerFunc(&_iOUSBGetEndpointMaxStreamsEncoded, &_iOUSBGetEndpointMaxStreamsEncodedErr, frameworkHandle, "IOUSBGetEndpointMaxStreamsEncoded", "10.15")
	registerFunc(&_iOUSBGetEndpointMult, &_iOUSBGetEndpointMultErr, frameworkHandle, "IOUSBGetEndpointMult", "10.15")
	registerFunc(&_iOUSBGetEndpointNumber, &_iOUSBGetEndpointNumberErr, frameworkHandle, "IOUSBGetEndpointNumber", "10.15")
	registerFunc(&_iOUSBGetEndpointSynchronizationType, &_iOUSBGetEndpointSynchronizationTypeErr, frameworkHandle, "IOUSBGetEndpointSynchronizationType", "10.15")
	registerFunc(&_iOUSBGetEndpointType, &_iOUSBGetEndpointTypeErr, frameworkHandle, "IOUSBGetEndpointType", "10.15")
	registerFunc(&_iOUSBGetEndpointUsageType, &_iOUSBGetEndpointUsageTypeErr, frameworkHandle, "IOUSBGetEndpointUsageType", "10.15")
	registerFunc(&_iOUSBGetNextAssociatedDescriptor, &_iOUSBGetNextAssociatedDescriptorErr, frameworkHandle, "IOUSBGetNextAssociatedDescriptor", "10.15")
	registerFunc(&_iOUSBGetNextAssociatedDescriptorWithType, &_iOUSBGetNextAssociatedDescriptorWithTypeErr, frameworkHandle, "IOUSBGetNextAssociatedDescriptorWithType", "10.15")
	registerFunc(&_iOUSBGetNextCapabilityDescriptor, &_iOUSBGetNextCapabilityDescriptorErr, frameworkHandle, "IOUSBGetNextCapabilityDescriptor", "10.15")
	registerFunc(&_iOUSBGetNextCapabilityDescriptorWithType, &_iOUSBGetNextCapabilityDescriptorWithTypeErr, frameworkHandle, "IOUSBGetNextCapabilityDescriptorWithType", "10.15")
	registerFunc(&_iOUSBGetNextDescriptor, &_iOUSBGetNextDescriptorErr, frameworkHandle, "IOUSBGetNextDescriptor", "10.15")
	registerFunc(&_iOUSBGetNextDescriptorWithType, &_iOUSBGetNextDescriptorWithTypeErr, frameworkHandle, "IOUSBGetNextDescriptorWithType", "10.15")
	registerFunc(&_iOUSBGetNextEndpointDescriptor, &_iOUSBGetNextEndpointDescriptorErr, frameworkHandle, "IOUSBGetNextEndpointDescriptor", "10.15")
	registerFunc(&_iOUSBGetNextInterfaceAssociationDescriptor, &_iOUSBGetNextInterfaceAssociationDescriptorErr, frameworkHandle, "IOUSBGetNextInterfaceAssociationDescriptor", "10.15")
	registerFunc(&_iOUSBGetNextInterfaceDescriptor, &_iOUSBGetNextInterfaceDescriptorErr, frameworkHandle, "IOUSBGetNextInterfaceDescriptor", "10.15")
	registerFunc(&_iOUSBGetPlatformCapabilityDescriptor, &_iOUSBGetPlatformCapabilityDescriptorErr, frameworkHandle, "IOUSBGetPlatformCapabilityDescriptor", "10.15")
	registerFunc(&_iOUSBGetPlatformCapabilityDescriptorWithUUID, &_iOUSBGetPlatformCapabilityDescriptorWithUUIDErr, frameworkHandle, "IOUSBGetPlatformCapabilityDescriptorWithUUID", "10.15")
	registerFunc(&_iOUSBGetSuperSpeedDeviceCapabilityDescriptor, &_iOUSBGetSuperSpeedDeviceCapabilityDescriptorErr, frameworkHandle, "IOUSBGetSuperSpeedDeviceCapabilityDescriptor", "10.15")
	registerFunc(&_iOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor, &_iOUSBGetSuperSpeedPlusDeviceCapabilityDescriptorErr, frameworkHandle, "IOUSBGetSuperSpeedPlusDeviceCapabilityDescriptor", "10.15")
	registerFunc(&_iOUSBGetUSB20ExtensionDeviceCapabilityDescriptor, &_iOUSBGetUSB20ExtensionDeviceCapabilityDescriptorErr, frameworkHandle, "IOUSBGetUSB20ExtensionDeviceCapabilityDescriptor", "10.15")
	registerFunc(&_iOUSBHostCIControllerStateToString, &_iOUSBHostCIControllerStateToStringErr, frameworkHandle, "IOUSBHostCIControllerStateToString", "10.15")
	registerFunc(&_iOUSBHostCIDeviceSpeedToString, &_iOUSBHostCIDeviceSpeedToStringErr, frameworkHandle, "IOUSBHostCIDeviceSpeedToString", "10.15")
	registerFunc(&_iOUSBHostCIDeviceStateToString, &_iOUSBHostCIDeviceStateToStringErr, frameworkHandle, "IOUSBHostCIDeviceStateToString", "10.15")
	registerFunc(&_iOUSBHostCIEndpointStateToString, &_iOUSBHostCIEndpointStateToStringErr, frameworkHandle, "IOUSBHostCIEndpointStateToString", "10.15")
	registerFunc(&_iOUSBHostCIExceptionTypeToString, &_iOUSBHostCIExceptionTypeToStringErr, frameworkHandle, "IOUSBHostCIExceptionTypeToString", "10.15")
	registerFunc(&_iOUSBHostCILinkStateEnabled, &_iOUSBHostCILinkStateEnabledErr, frameworkHandle, "IOUSBHostCILinkStateEnabled", "10.15")
	registerFunc(&_iOUSBHostCILinkStateToString, &_iOUSBHostCILinkStateToStringErr, frameworkHandle, "IOUSBHostCILinkStateToString", "10.15")
	registerFunc(&_iOUSBHostCIMessageStatusFromIOReturn, &_iOUSBHostCIMessageStatusFromIOReturnErr, frameworkHandle, "IOUSBHostCIMessageStatusFromIOReturn", "10.15")
	registerFunc(&_iOUSBHostCIMessageStatusToIOReturn, &_iOUSBHostCIMessageStatusToIOReturnErr, frameworkHandle, "IOUSBHostCIMessageStatusToIOReturn", "10.15")
	registerFunc(&_iOUSBHostCIMessageStatusToString, &_iOUSBHostCIMessageStatusToStringErr, frameworkHandle, "IOUSBHostCIMessageStatusToString", "10.15")
	registerFunc(&_iOUSBHostCIMessageTypeToString, &_iOUSBHostCIMessageTypeToStringErr, frameworkHandle, "IOUSBHostCIMessageTypeToString", "10.15")
	registerFunc(&_iOUSBHostCIPortStateToString, &_iOUSBHostCIPortStateToStringErr, frameworkHandle, "IOUSBHostCIPortStateToString", "10.15")
}
