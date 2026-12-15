//go:build darwin

package usbpassthrough

import (
	"context"
	"fmt"
	"strings"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	pvz "github.com/tmc/apple/private/virtualization"
	vz "github.com/tmc/apple/virtualization"
	"github.com/tmc/apple/x/vzkit"
)

// DeviceInfo describes a live USB device attached to a virtual machine controller.
type DeviceInfo struct {
	Kind        string
	Description string
	UUID        string
	Path        string
	ReadOnly    bool
}

// HostDevice wraps a live host USB passthrough device.
type HostDevice struct {
	raw pvz.VZIOUSBHostPassthroughDevice
}

// Controller wraps a live XHCI controller.
type Controller struct {
	raw pvz.VZXHCIController
}

// NewHostPassthroughConfigurationFromService creates a host passthrough configuration from a service ID.
func NewHostPassthroughConfigurationFromService(service uint32) (pvz.VZIOUSBHostPassthroughDeviceConfiguration, error) {
	return pvz.NewVZIOUSBHostPassthroughDeviceConfigurationWithServiceError(service)
}

// NewHostPassthroughConfigurationFromLocationID creates a host passthrough configuration from a location ID.
func NewHostPassthroughConfigurationFromLocationID(locationID uint32) (pvz.VZIOUSBHostPassthroughDeviceConfiguration, error) {
	cfg, err := pvz.GetVZIOUSBHostPassthroughDeviceConfigurationClass().FromLocationIDError(locationID)
	if err != nil {
		return pvz.VZIOUSBHostPassthroughDeviceConfiguration{}, fmt.Errorf("create host passthrough configuration: %w", err)
	}
	if cfg == nil || cfg.GetID() == 0 {
		return pvz.VZIOUSBHostPassthroughDeviceConfiguration{}, fmt.Errorf("create host passthrough configuration")
	}
	return pvz.VZIOUSBHostPassthroughDeviceConfigurationFromID(cfg.GetID()), nil
}

// NewHostDevice creates a passthrough device from configuration.
func NewHostDevice(cfg pvz.VZIOUSBHostPassthroughDeviceConfiguration) (HostDevice, error) {
	if cfg.ID == 0 {
		return HostDevice{}, fmt.Errorf("configuration is nil")
	}
	raw, err := pvz.NewVZIOUSBHostPassthroughDeviceWithConfigurationError(cfg)
	if err != nil {
		return HostDevice{}, fmt.Errorf("create host passthrough device: %w", err)
	}
	return HostDevice{raw: raw}, nil
}

// NewHostDeviceWithLocationID is a convenience wrapper for location-based lookup.
func NewHostDeviceWithLocationID(locationID uint32) (HostDevice, error) {
	cfg, err := NewHostPassthroughConfigurationFromLocationID(locationID)
	if err != nil {
		return HostDevice{}, err
	}
	return NewHostDevice(cfg)
}

// NewHostDeviceWithService is a convenience wrapper for service-based lookup.
func NewHostDeviceWithService(service uint32) (HostDevice, error) {
	cfg, err := NewHostPassthroughConfigurationFromService(service)
	if err != nil {
		return HostDevice{}, err
	}
	return NewHostDevice(cfg)
}

// Raw returns the underlying host passthrough device.
func (d HostDevice) Raw() pvz.VZIOUSBHostPassthroughDevice {
	return d.raw
}

// Configuration returns the attached configuration, if any.
func (d HostDevice) Configuration() pvz.IVZIOUSBHostPassthroughDeviceConfiguration {
	return d.raw.Configuration()
}

// Release asks the device to release the host USB device if supported.
// Use [HostDevice.ReleaseDevice] to check for an unavailable operation.
func (d HostDevice) Release() {
	_ = d.ReleaseDevice()
}

// ReleaseDevice asks the device to release its host USB device. It reports
// [objc.ErrUnrecognizedSelector] when this operation is unavailable.
func (d HostDevice) ReleaseDevice() error {
	return d.raw.ReleaseDevice()
}

// DeviceSignature returns the opaque signature bytes for a host passthrough configuration.
func DeviceSignature(cfg pvz.VZIOUSBHostPassthroughDeviceConfiguration) []byte {
	if cfg.ID == 0 {
		return nil
	}
	sig := cfg.Signature()
	if sig.ID == 0 {
		return nil
	}
	return vzkit.NSDataToBytes(sig)
}

// NewUSBPassthroughConfigurationFromDevice creates a passthrough configuration for an accessory device.
func NewUSBPassthroughConfigurationFromDevice(device objectivec.IObject) (pvz.VZUSBPassthroughDeviceConfiguration, error) {
	if device == nil || device.GetID() == 0 {
		return pvz.VZUSBPassthroughDeviceConfiguration{}, fmt.Errorf("device is nil")
	}
	class := pvz.GetVZUSBPassthroughDeviceConfigurationClass().Class()
	if !objc.SendIfResponds[bool](objc.ID(class), objc.Sel("instancesRespondToSelector:"), objc.Sel("initWithDevice:")) {
		return pvz.VZUSBPassthroughDeviceConfiguration{}, &objc.UnrecognizedSelectorError{Selector: "initWithDevice:"}
	}
	// The public macOS 27 initializer requires an AAUSBAccessory. Keep
	// the older private initializer's device contract on earlier hosts.
	if class == objc.GetClass("VZUSBPassthroughDeviceConfiguration") {
		accessory := objc.GetClass("AAUSBAccessory")
		if accessory == 0 || !objc.Send[bool](device.GetID(), objc.Sel("isKindOfClass:"), accessory) {
			return pvz.VZUSBPassthroughDeviceConfiguration{}, fmt.Errorf("expected an AAUSBAccessory")
		}
	}
	cfg := pvz.NewVZUSBPassthroughDeviceConfigurationWithDevice(device)
	if cfg.ID == 0 {
		return pvz.VZUSBPassthroughDeviceConfiguration{}, fmt.Errorf("create passthrough configuration")
	}
	return cfg, nil
}

// NewControllerConfiguration creates an XHCI controller configuration.
func NewControllerConfiguration() vz.VZXHCIControllerConfiguration {
	return vz.NewVZXHCIControllerConfiguration()
}

// NewController creates a live XHCI controller for a VM.
func NewController(config vz.VZXHCIControllerConfiguration, vm objectivec.IObject, index uint64, devices objectivec.IObject) (Controller, error) {
	if config.ID == 0 {
		return Controller{}, fmt.Errorf("controller configuration is nil")
	}
	usb := pvz.VZUSBControllerConfiguration{VZUSBControllerConfiguration: config.VZUSBControllerConfiguration}
	raw := usb.MakeUSBControllerForVirtualMachineUsbControllerIndexUsbDevices(vm, index, devices)
	if raw == nil || raw.GetID() == 0 {
		return Controller{}, fmt.Errorf("create xhci controller")
	}
	return Controller{raw: vz.VZXHCIControllerFromID(raw.GetID())}, nil
}

// Raw returns the underlying controller.
func (c Controller) Raw() pvz.VZXHCIController {
	return c.raw
}

// usb widens the controller to the USB controller companion that carries
// the passthrough SPI.
func (c Controller) usb() pvz.VZUSBController {
	return pvz.VZUSBController{VZUSBController: c.raw.VZUSBController}
}

// Capture asks the controller to capture host passthrough devices.
func (c Controller) Capture(ctx context.Context) error {
	if c.raw.ID == 0 {
		return fmt.Errorf("controller is nil")
	}
	done := make(chan error, 1)
	block := objc.NewBlock(func(_ objc.Block, errID objc.ID) {
		if errID == 0 {
			done <- nil
			return
		}
		done <- foundation.NSErrorFrom(errID)
	})
	defer block.Release()
	blockPtr := *(*unsafe.Pointer)(unsafe.Pointer(&block))
	if err := c.usb().CapturePassthroughDevicesWithCompletionHandler(blockPtr); err != nil {
		return err
	}
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("capture passthrough devices: %w", err)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Release releases captured passthrough devices.
func (c Controller) Release() {
	if c.raw.ID == 0 {
		return
	}
	c.usb().ReleasePassthroughDevices()
}

// Attach attaches a device to the controller.
func (c Controller) Attach(ctx context.Context, device objectivec.IObject) error {
	if c.raw.ID == 0 {
		return fmt.Errorf("controller is nil")
	}
	if device == nil || device.GetID() == 0 {
		return fmt.Errorf("device is nil")
	}
	done := make(chan error, 1)
	c.raw.AttachDeviceCompletionHandler(vz.VZUSBDeviceObjectFromID(device.GetID()), func(err error) {
		done <- err
	})
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("attach device: %w", err)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Detach detaches a device from the controller.
func (c Controller) Detach(ctx context.Context, device objectivec.IObject) error {
	if c.raw.ID == 0 {
		return fmt.Errorf("controller is nil")
	}
	if device == nil || device.GetID() == 0 {
		return fmt.Errorf("device is nil")
	}
	done := make(chan error, 1)
	c.raw.DetachDeviceCompletionHandler(vz.VZUSBDeviceObjectFromID(device.GetID()), func(err error) {
		done <- err
	})
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("detach device: %w", err)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// MakeUSBMassStorageDevice creates a live USB mass-storage device for machine
// from a public VZUSBMassStorageDeviceConfiguration.
func MakeUSBMassStorageDevice(cfg vz.VZUSBMassStorageDeviceConfiguration, machine vz.VZVirtualMachine) (vz.VZUSBDeviceObject, error) {
	if cfg.ID == 0 {
		return vz.VZUSBDeviceObject{}, fmt.Errorf("usb mass storage configuration is nil")
	}
	if machine.ID == 0 {
		return vz.VZUSBDeviceObject{}, fmt.Errorf("virtual machine is nil")
	}
	pcfg := pvz.VZUSBMassStorageDeviceConfiguration{
		VZUSBMassStorageDeviceConfiguration: cfg,
	}
	dev := pcfg.MakeUSBDeviceWithVirtualMachine(machine)
	if dev == nil || dev.GetID() == 0 {
		return vz.VZUSBDeviceObject{}, fmt.Errorf("create usb mass storage device")
	}
	return vz.VZUSBDeviceObjectFromID(dev.GetID()), nil
}

// MakeHostPassthroughDeviceFromLocationID creates a live host USB passthrough
// device for machine from an IOKit USB location ID.
func MakeHostPassthroughDeviceFromLocationID(locationID uint32, machine vz.VZVirtualMachine) (vz.VZUSBDeviceObject, error) {
	if machine.ID == 0 {
		return vz.VZUSBDeviceObject{}, fmt.Errorf("virtual machine is nil")
	}
	cfg, err := NewHostPassthroughConfigurationFromLocationID(locationID)
	if err != nil {
		return vz.VZUSBDeviceObject{}, err
	}
	cfg.Retain()
	dev := cfg.MakeUSBDeviceWithVirtualMachine(machine)
	if dev == nil || dev.GetID() == 0 {
		return vz.VZUSBDeviceObject{}, fmt.Errorf("create usb passthrough device")
	}
	return vz.VZUSBDeviceObjectFromID(dev.GetID()), nil
}

// MakeHostPassthroughDeviceFromService creates a live host USB passthrough
// device for machine from an IOKit service ID.
func MakeHostPassthroughDeviceFromService(service uint32, machine vz.VZVirtualMachine) (vz.VZUSBDeviceObject, error) {
	if machine.ID == 0 {
		return vz.VZUSBDeviceObject{}, fmt.Errorf("virtual machine is nil")
	}
	cfg, err := NewHostPassthroughConfigurationFromService(service)
	if err != nil {
		return vz.VZUSBDeviceObject{}, err
	}
	cfg.Retain()
	dev := cfg.MakeUSBDeviceWithVirtualMachine(machine)
	if dev == nil || dev.GetID() == 0 {
		return vz.VZUSBDeviceObject{}, fmt.Errorf("create usb passthrough device")
	}
	return vz.VZUSBDeviceObjectFromID(dev.GetID()), nil
}

// MassStorageDetails inspects a live USB mass-storage device and returns its
// backing disk-image path and read-only flag when backed by a disk image.
func MassStorageDetails(device objectivec.IObject) (path string, readOnly bool, ok bool) {
	if device == nil || device.GetID() == 0 {
		return "", false, false
	}
	switch objcClassName(device) {
	case "VZUSBMassStorageDevice", "_VZUSBMassStorageDevice":
	default:
		return "", false, false
	}
	dev := pvz.VZUSBMassStorageDevice{
		VZUSBMassStorageDevice: vz.VZUSBMassStorageDeviceFromID(device.GetID()),
	}
	conf := dev.Configuration()
	if conf == nil || conf.GetID() == 0 {
		return "", false, false
	}
	cfg := vz.VZStorageDeviceConfigurationFromID(conf.GetID())
	attachment := cfg.Attachment()
	if attachment == nil || attachment.GetID() == 0 {
		return "", false, false
	}
	switch objcClassName(attachment) {
	case "VZDiskImageStorageDeviceAttachment", "_VZDiskImageStorageDeviceAttachment":
	default:
		return "", false, false
	}
	disk := vz.VZDiskImageStorageDeviceAttachmentFromID(attachment.GetID())
	if url := disk.URL(); url.GetID() != 0 {
		path = url.Path()
	}
	return path, disk.IsReadOnly(), true
}

// InspectDevice returns runtime metadata describing a live USB device.
func InspectDevice(device objectivec.IObject) DeviceInfo {
	if device == nil || device.GetID() == 0 {
		return DeviceInfo{}
	}
	info := DeviceInfo{
		Kind:        objcClassName(device),
		Description: objectivec.ObjectFromID(device.GetID()).Description(),
	}
	if objc.RespondsToSelector(device.GetID(), objc.Sel("uuid")) {
		if uuid := vz.VZUSBDeviceObjectFromID(device.GetID()).Uuid(); uuid.GetID() != 0 {
			info.UUID = uuid.UUIDString()
		}
	}
	if path, readOnly, ok := MassStorageDetails(device); ok {
		info.Path = path
		info.ReadOnly = readOnly
	}
	return info
}

func objcClassName(obj objectivec.IObject) string {
	if obj == nil || obj.GetID() == 0 {
		return ""
	}
	classID := objc.Send[objc.ID](obj.GetID(), objc.Sel("class"))
	if classID == 0 {
		return ""
	}
	nameID := objc.Send[objc.ID](classID, objc.Sel("className"))
	if nameID == 0 {
		return ""
	}
	return strings.TrimSpace(foundation.NSStringFromID(nameID).String())
}
