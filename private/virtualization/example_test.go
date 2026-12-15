//go:build darwin

package virtualization_test

import (
	"errors"
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/private/virtualization"
	public "github.com/tmc/apple/virtualization"
)

func ExampleGetVZVirtualMachineConfigurationClass() {
	cls := virtualization.GetVZVirtualMachineConfigurationClass()
	fmt.Printf("class: %T\n", cls)
	// Output:
	// class: virtualization.VZVirtualMachineConfigurationClass
}

func ExampleVZGenericPlatformConfiguration_SetVirtualizationHostExtensionEnabled() {
	objc.AutoreleasePool(func() {
		platform := virtualization.VZGenericPlatformConfiguration{
			VZGenericPlatformConfiguration: public.NewVZGenericPlatformConfiguration(),
		}
		defer platform.Release()
		if !platform.CanSetVirtualizationHostExtensionEnabled() {
			return
		}
		if err := platform.SetVirtualizationHostExtensionEnabled(true); err != nil {
			fmt.Println(err)
		}
	})
	// Output:
}

func ExampleNewVZUSBHubPortListenerDelegate() {
	listener := virtualization.NewVZUSBHubPortListenerDelegate(virtualization.VZUSBHubPortListenerDelegateConfig{
		UsbDeviceDidDisconnectOnPort: func(port uint32) { fmt.Println("disconnected from port", port) },
	})
	defer listener.Release()
	listener.UsbDeviceDidDisconnectOnPort(3)
	// Output: disconnected from port 3
}

func ExampleVZIOUSBHostPassthroughDeviceConfiguration_PreserveDevice() {
	var config virtualization.VZIOUSBHostPassthroughDeviceConfiguration
	preserve, err := config.PreserveDevice()
	if errors.Is(err, objc.ErrUnrecognizedSelector) {
		fmt.Println("preserveDevice unavailable")
		return
	}
	fmt.Println(preserve, err)
	// Output: preserveDevice unavailable
}

func ExampleVZVirtualMachineGuestTypeLinux() {
	objc.AutoreleasePool(func() {
		if linux, err := virtualization.VZVirtualMachineGuestTypeLinux(); err == nil {
			fmt.Println(linux)
		}
	})
	// Output: _VZVirtualMachineGuestTypeLinux
}

func ExampleVZVirtualMachineGuestTypeCoprocessor() {
	objc.AutoreleasePool(func() {
		if coprocessor, err := virtualization.VZVirtualMachineGuestTypeCoprocessor(); err == nil {
			fmt.Println(coprocessor)
		}
	})
	// Output: _VZVirtualMachineGuestTypeCoprocessor
}

func ExampleVZSEPStorage_StorageSize() {
	var storage virtualization.VZSEPStorage
	if !storage.CanStorageSize() {
		fmt.Println("storage size unavailable")
		return
	}
	size, err := storage.StorageSize()
	fmt.Println(size, err)
	// Output: storage size unavailable
}
