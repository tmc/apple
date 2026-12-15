//go:build darwin

package virtualization_test

import (
	"testing"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	vz "github.com/tmc/apple/private/virtualization"
)

func TestUSBHubListener(t *testing.T) {
	objc.AutoreleasePool(func() {
		var id objc.ID
		var connected, disconnected uint32
		listener := vz.NewVZUSBHubPortListenerDelegate(vz.VZUSBHubPortListenerDelegateConfig{
			UsbDeviceDidConnectOnPort:    func(o objectivec.IObject, port uint32) { id, connected = o.GetID(), port },
			UsbDeviceDidDisconnectOnPort: func(port uint32) { disconnected = port },
		})
		defer listener.Release()
		device := objectivec.ObjectFromID(objc.String("device"))
		listener.UsbDeviceDidConnectOnPort(device, 0xf1010203)
		listener.UsbDeviceDidDisconnectOnPort(0xfe070809)
		if id != device.ID || connected != 0xf1010203 || disconnected != 0xfe070809 {
			t.Errorf("device matches = %t, connected = %#x, disconnected = %#x", id == device.ID, connected, disconnected)
		}
		partial := vz.NewVZUSBHubPortListenerDelegate(vz.VZUSBHubPortListenerDelegateConfig{UsbDeviceDidDisconnectOnPort: func(uint32) {}})
		defer partial.Release()
		if objc.RespondsToSelector(partial.ID, objc.Sel("usbDevice:didConnectOnPort:")) {
			t.Error("registered a nil listener callback")
		}
	})
}

// Use a test object so toggling preserveDevice never claims a host USB device.
var preserveClass = objc.NewDelegateClass("VZTestPreserve",
	objc.DelegateMethod{Selector: "preserveDevice", Fn: func(self objc.ID, _ objc.SEL) bool { return *objc.DelegateConfig(self).(*bool) }},
	objc.DelegateMethod{Selector: "setPreserveDevice:", Fn: func(self objc.ID, _ objc.SEL, b bool) { *objc.DelegateConfig(self).(*bool) = b }},
)

func TestPreserveDevice(t *testing.T) {
	objc.AutoreleasePool(func() {
		id, err := preserveClass.New(new(bool), []bool{true, true})
		if err != nil {
			t.Fatal(err)
		}
		c := vz.VZIOUSBHostPassthroughDeviceConfigurationFromID(id)
		defer c.Release()
		if !c.CanPreserveDevice() || !c.CanSetPreserveDevice() {
			t.Fatal("missing preserveDevice accessors")
		}
		testSwitch(t, c.PreserveDevice, c.SetPreserveDevice)
	})
}

// Exercise other delegates with one or two untyped Objective-C objects.
func TestObjectCallbacks(t *testing.T) {
	objc.AutoreleasePool(func() {
		a := objectivec.ObjectFromID(objc.String("a"))
		b := objectivec.ObjectFromID(objc.String("b"))
		var first, second objc.ID
		console := vz.NewVZVirtioConsoleDeviceDelegate(vz.VZVirtioConsoleDeviceDelegateConfig{
			ConsoleDeviceDidOpenPort: func(device, port objectivec.IObject) { first, second = device.GetID(), port.GetID() },
		})
		defer console.Release()
		console.ConsoleDeviceDidOpenPort(a, b)
		if first != a.ID || second != b.ID {
			t.Error("console callback lost its arguments")
		}
		plugin := vz.NewVZPluginConnectionDelegate(vz.VZPluginConnectionDelegateConfig{
			HandleConnectionError: func(e objectivec.IObject) { first = e.GetID() },
		})
		defer plugin.Release()
		plugin.HandleConnectionError(b)
		if first != b.ID {
			t.Error("plugin callback lost its argument")
		}
		layer := vz.NewCALayerDelegate(vz.CALayerDelegateConfig{DisplayLayer: func(v objectivec.IObject) { second = v.GetID() }})
		defer layer.Release()
		layer.DisplayLayer(a)
		if second != a.ID {
			t.Error("layer callback lost its argument")
		}
	})
}

// Since macOS 27 the two public USB classes require designated initializers.
// A fallback class lookup must not enable the legacy default constructors.
func TestUSBPassthroughDefaultInit(t *testing.T) {
	if objc.GetClass("_VZUSBPassthroughDeviceConfiguration") == 0 {
		if v := vz.NewVZUSBPassthroughDeviceConfiguration(); v.ID != 0 {
			v.Release()
			t.Error("new on public configuration")
		}
		if v := (vz.VZUSBPassthroughDeviceConfiguration{}).Init(); v.ID != 0 {
			t.Error("init on absent configuration")
		}
	}
	if objc.GetClass("_VZUSBPassthroughDevice") == 0 {
		if v := vz.NewVZUSBPassthroughDevice(); v.ID != 0 {
			v.Release()
			t.Error("new on public device")
		}
		if v := (vz.VZUSBPassthroughDevice{}).Init(); v.ID != 0 {
			t.Error("init on absent device")
		}
	}
}
