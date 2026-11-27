// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBController extends [publicapi.VZUSBController] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZUSBController{VZUSBController: x}
//
// # Methods
//
//   - [VZUSBController._capturePassthroughDevicesWithCompletionHandler]
//   - [VZUSBController.CapturePassthroughDevicesWithCompletionHandler]
//   - [VZUSBController.CanCapturePassthroughDevicesWithCompletionHandler]
//   - [VZUSBController._initWithVirtualMachineUsbControllerIndexUsbDevices]
//   - [VZUSBController.InitWithVirtualMachineUsbControllerIndexUsbDevices]
//   - [VZUSBController.CanInitWithVirtualMachineUsbControllerIndexUsbDevices]
//   - [VZUSBController._releasePassthroughDevices]
//   - [VZUSBController.ReleasePassthroughDevices]
//   - [VZUSBController.CanReleasePassthroughDevices]
//   - [VZUSBController.Delegate]
//   - [VZUSBController.SetDelegate]
type VZUSBController struct {
	publicapi.VZUSBController
}

var _ publicapi.IVZUSBController = VZUSBController{}

func (v VZUSBController) _capturePassthroughDevicesWithCompletionHandler(handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_capturePassthroughDevicesWithCompletionHandler:"), handler)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CapturePassthroughDevicesWithCompletionHandler is an exported wrapper for the private method _capturePassthroughDevicesWithCompletionHandler.
func (v VZUSBController) CapturePassthroughDevicesWithCompletionHandler(handler unsafe.Pointer) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_capturePassthroughDevicesWithCompletionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_capturePassthroughDevicesWithCompletionHandler:"}
		return err
	}
	v._capturePassthroughDevicesWithCompletionHandler(handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCapturePassthroughDevicesWithCompletionHandler reports whether the receiver responds to the private selector _capturePassthroughDevicesWithCompletionHandler:.
func (v VZUSBController) CanCapturePassthroughDevicesWithCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_capturePassthroughDevicesWithCompletionHandler:"))
}
func (v VZUSBController) _initWithVirtualMachineUsbControllerIndexUsbDevices(machine objectivec.IObject, index uint64, devices objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithVirtualMachine:usbControllerIndex:usbDevices:"), machine, index, devices)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithVirtualMachineUsbControllerIndexUsbDevices is an exported wrapper for the private method _initWithVirtualMachineUsbControllerIndexUsbDevices.
func (v VZUSBController) InitWithVirtualMachineUsbControllerIndexUsbDevices(machine objectivec.IObject, index uint64, devices objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithVirtualMachine:usbControllerIndex:usbDevices:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithVirtualMachine:usbControllerIndex:usbDevices:"}
		return nil, err
	}
	return v._initWithVirtualMachineUsbControllerIndexUsbDevices(machine, index, devices), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithVirtualMachineUsbControllerIndexUsbDevices reports whether the receiver responds to the private selector _initWithVirtualMachine:usbControllerIndex:usbDevices:.
func (v VZUSBController) CanInitWithVirtualMachineUsbControllerIndexUsbDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithVirtualMachine:usbControllerIndex:usbDevices:"))
}
func (v VZUSBController) _releasePassthroughDevices() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_releasePassthroughDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ReleasePassthroughDevices is an exported wrapper for the private method _releasePassthroughDevices.
func (v VZUSBController) ReleasePassthroughDevices() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_releasePassthroughDevices")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_releasePassthroughDevices"}
		return err
	}
	v._releasePassthroughDevices()
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanReleasePassthroughDevices reports whether the receiver responds to the private selector _releasePassthroughDevices.
func (v VZUSBController) CanReleasePassthroughDevices() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_releasePassthroughDevices"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBController) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("delegate"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUSBController) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDelegate:"), value)
}
