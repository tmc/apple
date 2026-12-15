//go:build darwin

package virtualization_test

import (
	"errors"
	"testing"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	vz "github.com/tmc/apple/private/virtualization"
	public "github.com/tmc/apple/virtualization"
)

// A newer runtime can move methods to a superclass or remove them entirely.
// Keep the Go receiver and result types used by existing clients.
var (
	_ func(vz.VZCustomVirtioDeviceConfiguration, bool) error           = vz.VZCustomVirtioDeviceConfiguration.SetSupportsSaveRestore
	_ func(vz.VZCustomVirtioDeviceConfiguration) (bool, error)         = vz.VZCustomVirtioDeviceConfiguration.SupportsSaveRestore
	_ func(vz.VZCustomVirtioDeviceConfiguration) bool                  = vz.VZCustomVirtioDeviceConfiguration.CanSupportsSaveRestore
	_ func(vz.VZSEPStorage, foundation.NSURL) vz.VZSEPStorage          = vz.VZSEPStorage.InitWithURL
	_ func(vz.VZSEPStorage, foundation.NSURL) (vz.VZSEPStorage, error) = vz.VZSEPStorage.InitCreatingStorageAtURLError
	_ func(vz.VZVirtualMachine, uint64) (objectivec.IObject, error)    = vz.VZVirtualMachine.CreateViewEndpointWithOptions
	_ func(vz.VZIOUSBHostPassthroughDevice) error                      = vz.VZIOUSBHostPassthroughDevice.ReleaseDevice
	_ func(vz.VZIOUSBHostPassthroughDevice) objectivec.IObject         = vz.VZIOUSBHostPassthroughDevice.Signature
	_ func(vz.VZFramebufferView) vz.IVZFramebuffer                     = vz.VZFramebufferView.Framebuffer
	_ func(vz.VZFramebufferView, vz.IVZFramebuffer)                    = vz.VZFramebufferView.SetFramebuffer
	_ func(vz.VZUSBHub) vz.VZUSBDeviceConfigurationInternal            = vz.VZUSBHub.Configuration
	_ func(vz.VZVirtualMachine) (foundation.NSUUID, error)             = vz.VZVirtualMachine.BootIdentifier
	_                                                                  = vz.Location{}
)

func TestCompanionClassIdentity(t *testing.T) {
	for _, tt := range []struct {
		name           string
		class          objc.Class
		publicFallback bool
	}{
		{"VZCustomVirtioDevice", vz.GetVZCustomVirtioDeviceClass().Class(), false},
		{"VZCustomVirtioDeviceConfiguration", vz.GetVZCustomVirtioDeviceConfigurationClass().Class(), false},
		{"VZCustomVirtioDeviceProvider", vz.GetVZCustomVirtioDeviceProviderClass().Class(), false},
		{"VZCustomVirtioDeviceDelegateProvider", vz.GetVZCustomVirtioDeviceDelegateProviderClass().Class(), false},
		{"VZVirtioDeviceSpecificConfiguration", vz.GetVZVirtioDeviceSpecificConfigurationClass().Class(), false},
		{"VZVirtioQueue", vz.GetVZVirtioQueueClass().Class(), false},
		{"VZVirtioQueueElement", vz.GetVZVirtioQueueElementClass().Class(), false},
		{"VZUSBPassthroughDevice", vz.GetVZUSBPassthroughDeviceClass().Class(), true},
		{"VZUSBPassthroughDeviceConfiguration", vz.GetVZUSBPassthroughDeviceConfigurationClass().Class(), true},
		{"VZCoprocessorStorage", vz.GetVZCoprocessorStorageClass().Class(), false},
		{"VZUSBHub", vz.GetVZUSBHubClass().Class(), false},
		{"VZUSBHubConfiguration", vz.GetVZUSBHubConfigurationClass().Class(), false},
	} {
		name := "_" + tt.name
		want := objc.GetClass(name)
		if want == 0 && tt.publicFallback {
			name = tt.name
			want = objc.GetClass(name)
		}
		if got := tt.class; got != want {
			t.Errorf("%s class = %v, want %s (%v)", tt.name, got, name, want)
		}
	}
}

func TestUnavailableSelectors(t *testing.T) {
	var vm vz.VZVirtualMachine
	var view vz.VZVirtualMachineView
	var config vz.VZMacGraphicsDisplayConfiguration
	var display vz.VZGraphicsDisplay
	var mac vz.VZMacGraphicsDisplay
	var platform vz.VZGenericPlatformConfiguration
	var usb vz.VZIOUSBHostPassthroughDeviceConfiguration
	var hub vz.VZUSBHubConfigurationClass
	var storage vz.VZSEPStorage
	_, boot := vm.BootIdentifier()
	_, rotation := view.AutomaticallyRotatesContent()
	_, hdr := config.EnableHDR()
	_, single := display.SupportsSinglePassHDR()
	_, enabled := mac.IsHDREnabled()
	_, vhe := platform.VirtualizationHostExtensionEnabled()
	_, preserve := usb.PreserveDevice()
	_, size := storage.StorageSize()
	_, location := hub.FromLocationIDError(0)
	_, service := hub.PassthroughConfigurationWithServiceError(0)
	for _, tt := range []struct {
		name string
		can  bool
		err  error
	}{
		{"boot identifier", vm.CanBootIdentifier(), boot},
		{"rotation", view.CanAutomaticallyRotatesContent(), rotation},
		{"set rotation", view.CanSetAutomaticallyRotatesContent(), view.SetAutomaticallyRotatesContent(true)},
		{"HDR", config.CanEnableHDR(), hdr},
		{"set HDR", config.CanSetEnableHDR(), config.SetEnableHDR(true)},
		{"single pass", display.CanSupportsSinglePassHDR(), single},
		{"HDR state", mac.CanIsHDREnabled(), enabled},
		{"host extension", platform.CanVirtualizationHostExtensionEnabled(), vhe},
		{"set host extension", platform.CanSetVirtualizationHostExtensionEnabled(), platform.SetVirtualizationHostExtensionEnabled(true)},
		{"preserve", usb.CanPreserveDevice(), preserve},
		{"set preserve", usb.CanSetPreserveDevice(), usb.SetPreserveDevice(true)},
		{"storage size", storage.CanStorageSize(), size},
		{"location", false, location},
		{"service", false, service},
	} {
		if tt.can || !errors.Is(tt.err, objc.ErrUnrecognizedSelector) {
			t.Errorf("%s available = %t, error = %v, want false and unrecognized selector", tt.name, tt.can, tt.err)
		}
	}
}

func TestGuestTypes(t *testing.T) {
	objc.AutoreleasePool(func() {
		for _, tt := range []struct {
			name string
			get  func() (string, error)
		}{
			{"_VZVirtualMachineGuestTypeLinux", vz.VZVirtualMachineGuestTypeLinux},
			{"_VZVirtualMachineGuestTypeCoprocessor", vz.VZVirtualMachineGuestTypeCoprocessor},
		} {
			got, err := tt.get()
			if !vz.SymbolAvailable(tt.name) {
				if err == nil || got != "" {
					t.Errorf("missing %s returned %q, %v", tt.name, got, err)
				}
				continue
			}
			if err != nil || got != tt.name {
				t.Errorf("%s = %q, %v", tt.name, got, err)
			}
		}
	})
}

func TestHostExtension(t *testing.T) {
	objc.AutoreleasePool(func() {
		p := vz.VZGenericPlatformConfiguration{VZGenericPlatformConfiguration: public.NewVZGenericPlatformConfiguration()}
		defer p.Release()
		if !p.CanVirtualizationHostExtensionEnabled() || !p.CanSetVirtualizationHostExtensionEnabled() {
			t.Skip("host extension unavailable")
		}
		testSwitch(t, p.VirtualizationHostExtensionEnabled, p.SetVirtualizationHostExtensionEnabled)
	})
}

func TestDisplayHDR(t *testing.T) {
	if objc.GetClass("VZMacGraphicsDisplayConfiguration") == 0 {
		t.Skip("Mac display configuration unavailable")
	}
	objc.AutoreleasePool(func() {
		c := vz.VZMacGraphicsDisplayConfiguration{VZMacGraphicsDisplayConfiguration: public.NewVZMacGraphicsDisplayConfigurationWithWidthInPixelsHeightInPixelsPixelsPerInch(1920, 1080, 110)}
		defer c.Release()
		if !c.CanEnableHDR() || !c.CanSetEnableHDR() {
			t.Skip("HDR unavailable")
		}
		testSwitch(t, c.EnableHDR, c.SetEnableHDR)
	})
}

func testSwitch(t *testing.T, get func() (bool, error), set func(bool) error) {
	t.Helper()
	for _, want := range []bool{true, false} {
		if err := set(want); err != nil {
			t.Fatal(err)
		}
		if got, err := get(); err != nil || got != want {
			t.Errorf("read after setting %t = %t, %v", want, got, err)
		}
	}
}

// These selectors normally need a running VM and a display. Send them to a
// local Objective-C object to check the argument and result conversions.
func TestViewSelectors(t *testing.T) {
	type properties struct {
		boot    objc.ID
		rotates bool
	}
	get := func(id objc.ID) *properties { return objc.DelegateConfig(id).(*properties) }
	class := objc.NewDelegateClass("VZTestView",
		objc.DelegateMethod{Selector: "_bootIdentifier", Fn: func(id objc.ID, _ objc.SEL) objc.ID { return get(id).boot }},
		objc.DelegateMethod{Selector: "_automaticallyRotatesContent", Fn: func(id objc.ID, _ objc.SEL) bool { return get(id).rotates }},
		objc.DelegateMethod{Selector: "_setAutomaticallyRotatesContent:", Fn: func(id objc.ID, _ objc.SEL, v bool) { get(id).rotates = v }},
		objc.DelegateMethod{Selector: "_supportsSinglePassHDR", Fn: func(objc.ID, objc.SEL) bool { return true }},
		objc.DelegateMethod{Selector: "_isHDREnabled", Fn: func(objc.ID, objc.SEL) bool { return false }},
	)
	objc.AutoreleasePool(func() {
		boot := foundation.NewNSUUID()
		defer boot.Release()
		id, err := class.New(&properties{boot: boot.ID}, []bool{true, true, true, true, true})
		if err != nil {
			t.Fatal(err)
		}
		vm := vz.VZVirtualMachine{VZVirtualMachine: public.VZVirtualMachineFromID(id)}
		defer vm.Release()
		if got, err := vm.BootIdentifier(); err != nil || got.ID == 0 || got.ID != boot.ID {
			t.Errorf("BootIdentifier = %v, %v, want %v", got.ID, err, boot.ID)
		}
		view := vz.VZVirtualMachineView{VZVirtualMachineView: public.VZVirtualMachineViewFromID(id)}
		testSwitch(t, view.AutomaticallyRotatesContent, view.SetAutomaticallyRotatesContent)
		display := vz.VZGraphicsDisplay{VZGraphicsDisplay: public.VZGraphicsDisplayFromID(id)}
		if got, err := display.SupportsSinglePassHDR(); err != nil || !got {
			t.Errorf("SupportsSinglePassHDR = %t, %v", got, err)
		}
		mac := vz.VZMacGraphicsDisplay{VZMacGraphicsDisplay: public.VZMacGraphicsDisplayFromID(id)}
		if got, err := mac.IsHDREnabled(); err != nil || got {
			t.Errorf("IsHDREnabled = %t, %v", got, err)
		}
	})
}
