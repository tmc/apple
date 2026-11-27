// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZVirtualMachineAccessor] class.
var (
	_VZVirtualMachineAccessorClass     VZVirtualMachineAccessorClass
	_VZVirtualMachineAccessorClassOnce sync.Once
)

func getVZVirtualMachineAccessorClass() VZVirtualMachineAccessorClass {
	_VZVirtualMachineAccessorClassOnce.Do(func() {
		_VZVirtualMachineAccessorClass = VZVirtualMachineAccessorClass{class: objc.GetClass("_VZVirtualMachineAccessor")}
	})
	return _VZVirtualMachineAccessorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtualMachineAccessorClass returns the class object for _VZVirtualMachineAccessor.
func GetVZVirtualMachineAccessorClass() VZVirtualMachineAccessorClass {
	return getVZVirtualMachineAccessorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtualMachineAccessorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtualMachineAccessorClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVirtualMachineAccessorClass) Alloc() VZVirtualMachineAccessor {
	rv := objc.SendIfResponds[VZVirtualMachineAccessor](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZVirtualMachineAccessor._hidEventMonitor]
//   - [VZVirtualMachineAccessor._processHIDReportsForDeviceDeviceType]
//   - [VZVirtualMachineAccessor._shouldSendHIDReports]
//   - [VZVirtualMachineAccessor.SendDigitizerEventsPointingDeviceIndex]
//   - [VZVirtualMachineAccessor.SendIOHIDEventsHidDeviceIndex]
//   - [VZVirtualMachineAccessor.SendKeyboardEventsKeyboardID]
//   - [VZVirtualMachineAccessor.SendMagnifyEventsPointingDeviceIndex]
//   - [VZVirtualMachineAccessor.SendMouseEventsPointingDeviceIndex]
//   - [VZVirtualMachineAccessor.SendMultiTouchEventsMultiTouchDeviceIndex]
//   - [VZVirtualMachineAccessor.SendPointerNSEventPointingDeviceIndex]
//   - [VZVirtualMachineAccessor.SendQuickLookEventsPointingDeviceIndex]
//   - [VZVirtualMachineAccessor.SendRotationEventsPointingDeviceIndex]
//   - [VZVirtualMachineAccessor.SendScrollWheelEventsPointingDeviceIndex]
//   - [VZVirtualMachineAccessor.SendSmartMagnifyEventsPointingDeviceIndex]
type VZVirtualMachineAccessor struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachineAccessorFromID constructs a [VZVirtualMachineAccessor] from an objc.ID.
func VZVirtualMachineAccessorFromID(id objc.ID) VZVirtualMachineAccessor {
	return VZVirtualMachineAccessor{objectivec.Object{ID: id}}
}

// Ensure VZVirtualMachineAccessor implements IVZVirtualMachineAccessor.
var _ IVZVirtualMachineAccessor = VZVirtualMachineAccessor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVirtualMachineAccessor] class.
//
// # Methods
//
//   - [IVZVirtualMachineAccessor._hidEventMonitor]
//   - [IVZVirtualMachineAccessor._processHIDReportsForDeviceDeviceType]
//   - [IVZVirtualMachineAccessor._shouldSendHIDReports]
//   - [IVZVirtualMachineAccessor.SendDigitizerEventsPointingDeviceIndex]
//   - [IVZVirtualMachineAccessor.SendIOHIDEventsHidDeviceIndex]
//   - [IVZVirtualMachineAccessor.SendKeyboardEventsKeyboardID]
//   - [IVZVirtualMachineAccessor.SendMagnifyEventsPointingDeviceIndex]
//   - [IVZVirtualMachineAccessor.SendMouseEventsPointingDeviceIndex]
//   - [IVZVirtualMachineAccessor.SendMultiTouchEventsMultiTouchDeviceIndex]
//   - [IVZVirtualMachineAccessor.SendPointerNSEventPointingDeviceIndex]
//   - [IVZVirtualMachineAccessor.SendQuickLookEventsPointingDeviceIndex]
//   - [IVZVirtualMachineAccessor.SendRotationEventsPointingDeviceIndex]
//   - [IVZVirtualMachineAccessor.SendScrollWheelEventsPointingDeviceIndex]
//   - [IVZVirtualMachineAccessor.SendSmartMagnifyEventsPointingDeviceIndex]
type IVZVirtualMachineAccessor interface {
	objectivec.IObject

	// Topic: Methods

	_hidEventMonitor() IVZHIDEventMonitor
	_processHIDReportsForDeviceDeviceType(hIDReports VZOpaqueHIDReports, device uint32, type_ int32)
	_shouldSendHIDReports() bool
	SendDigitizerEventsPointingDeviceIndex(events unsafe.Pointer, index uint32)
	SendIOHIDEventsHidDeviceIndex(iOHIDEvents VZOpaqueIOHIDEvents, index uint32)
	SendKeyboardEventsKeyboardID(events VZOpaqueKeyboardEvents, id uint32)
	SendMagnifyEventsPointingDeviceIndex(events unsafe.Pointer, index uint32)
	SendMouseEventsPointingDeviceIndex(events VZOpaqueMouseEvents, index uint32)
	SendMultiTouchEventsMultiTouchDeviceIndex(events unsafe.Pointer, index uint32)
	SendPointerNSEventPointingDeviceIndex(nSEvent objectivec.IObject, index uint32)
	SendQuickLookEventsPointingDeviceIndex(events unsafe.Pointer, index uint32)
	SendRotationEventsPointingDeviceIndex(events unsafe.Pointer, index uint32)
	SendScrollWheelEventsPointingDeviceIndex(events unsafe.Pointer, index uint32)
	SendSmartMagnifyEventsPointingDeviceIndex(events unsafe.Pointer, index uint32)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVirtualMachineAccessor) Init() VZVirtualMachineAccessor {
	rv := objc.SendIfResponds[VZVirtualMachineAccessor](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVirtualMachineAccessor) Autorelease() VZVirtualMachineAccessor {
	rv := objc.SendIfResponds[VZVirtualMachineAccessor](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtualMachineAccessor creates a new VZVirtualMachineAccessor instance.
func NewVZVirtualMachineAccessor() VZVirtualMachineAccessor {
	class := getVZVirtualMachineAccessorClass()
	rv := objc.SendIfResponds[VZVirtualMachineAccessor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZVirtualMachineAccessor) _processHIDReportsForDeviceDeviceType(hIDReports VZOpaqueHIDReports, device uint32, type_ int32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_processHIDReports:forDevice:deviceType:"), hIDReports.UnsafePointer(), device, type_)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ProcessHIDReportsForDeviceDeviceType is an exported wrapper for the private method _processHIDReportsForDeviceDeviceType.
func (v VZVirtualMachineAccessor) ProcessHIDReportsForDeviceDeviceType(hIDReports VZOpaqueHIDReports, device uint32, type_ int32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_processHIDReports:forDevice:deviceType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processHIDReports:forDevice:deviceType:"}
		return err
	}
	v._processHIDReportsForDeviceDeviceType(hIDReports, device, type_)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanProcessHIDReportsForDeviceDeviceType reports whether the receiver responds to the private selector _processHIDReports:forDevice:deviceType:.
func (v VZVirtualMachineAccessor) CanProcessHIDReportsForDeviceDeviceType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_processHIDReports:forDevice:deviceType:"))
}
func (v VZVirtualMachineAccessor) _shouldSendHIDReports() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_shouldSendHIDReports"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ShouldSendHIDReports is an exported wrapper for the private method _shouldSendHIDReports.
func (v VZVirtualMachineAccessor) ShouldSendHIDReports() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_shouldSendHIDReports")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_shouldSendHIDReports"}
		return false, err
	}
	return v._shouldSendHIDReports(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanShouldSendHIDReports reports whether the receiver responds to the private selector _shouldSendHIDReports.
func (v VZVirtualMachineAccessor) CanShouldSendHIDReports() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_shouldSendHIDReports"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineAccessor) SendDigitizerEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendDigitizerEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineAccessor) SendIOHIDEventsHidDeviceIndex(iOHIDEvents VZOpaqueIOHIDEvents, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendIOHIDEvents:hidDeviceIndex:"), iOHIDEvents.UnsafePointer(), index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineAccessor) SendKeyboardEventsKeyboardID(events VZOpaqueKeyboardEvents, id uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendKeyboardEvents:keyboardID:"), events.UnsafePointer(), id)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineAccessor) SendMagnifyEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendMagnifyEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineAccessor) SendMouseEventsPointingDeviceIndex(events VZOpaqueMouseEvents, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendMouseEvents:pointingDeviceIndex:"), events.UnsafePointer(), index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineAccessor) SendMultiTouchEventsMultiTouchDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendMultiTouchEvents:multiTouchDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineAccessor) SendPointerNSEventPointingDeviceIndex(nSEvent objectivec.IObject, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendPointerNSEvent:pointingDeviceIndex:"), nSEvent, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineAccessor) SendQuickLookEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendQuickLookEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineAccessor) SendRotationEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendRotationEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineAccessor) SendScrollWheelEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendScrollWheelEvents:pointingDeviceIndex:"), events, index)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineAccessor) SendSmartMagnifyEventsPointingDeviceIndex(events unsafe.Pointer, index uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("sendSmartMagnifyEvents:pointingDeviceIndex:"), events, index)
}

func (v VZVirtualMachineAccessor) _hidEventMonitor() IVZHIDEventMonitor {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_hidEventMonitor"))
	return VZHIDEventMonitorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanHidEventMonitor reports whether the receiver responds to the private selector _hidEventMonitor.
func (v VZVirtualMachineAccessor) CanHidEventMonitor() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_hidEventMonitor"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// HidEventMonitor is an exported wrapper for the private property _hidEventMonitor.
func (v VZVirtualMachineAccessor) HidEventMonitor() (IVZHIDEventMonitor, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_hidEventMonitor")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_hidEventMonitor"}
	}
	return v._hidEventMonitor(), nil
}
