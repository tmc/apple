//go:build darwin

package usbpassthrough

import (
	"testing"

	"github.com/tmc/apple/foundation"
	vz "github.com/tmc/apple/virtualization"
)

func TestMakeDeviceValidation(t *testing.T) {
	if _, err := MakeUSBMassStorageDevice(vz.VZUSBMassStorageDeviceConfiguration{}, vz.VZVirtualMachine{}); err == nil {
		t.Fatal("MakeUSBMassStorageDevice(zero, zero) = nil, want error")
	}
	if _, err := MakeHostPassthroughDeviceFromLocationID(1, vz.VZVirtualMachine{}); err == nil {
		t.Fatal("MakeHostPassthroughDeviceFromLocationID(1, zero) = nil, want error")
	}
	if _, err := MakeHostPassthroughDeviceFromService(1, vz.VZVirtualMachine{}); err == nil {
		t.Fatal("MakeHostPassthroughDeviceFromService(1, zero) = nil, want error")
	}
}

func TestMassStorageDetailsAndInspectDevice(t *testing.T) {
	if _, _, ok := MassStorageDetails(nil); ok {
		t.Fatal("MassStorageDetails(nil) = ok, want false")
	}
	if info := InspectDevice(nil); info != (DeviceInfo{}) {
		t.Fatalf("InspectDevice(nil) = %+v, want zero", info)
	}

	nonUSB := foundation.NewURLFileURLWithPath("/tmp/not-a-usb-device")
	if _, _, ok := MassStorageDetails(nonUSB); ok {
		t.Fatal("MassStorageDetails(NSURL) = ok, want false")
	}
	if name := objcClassName(nonUSB); name == "" {
		t.Fatal("objcClassName(NSURL) = empty, want class name")
	}
	info := InspectDevice(nonUSB)
	if info.Kind == "" {
		t.Fatal("InspectDevice(NSURL).Kind = empty, want class name")
	}
	if info.UUID != "" || info.Path != "" || info.ReadOnly {
		t.Fatalf("InspectDevice(NSURL) = %+v, want empty UUID/Path and ReadOnly=false", info)
	}
}
