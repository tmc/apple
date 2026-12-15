// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZUSBHubPortListenerDelegate protocol.
type VZUSBHubPortListenerDelegate interface {
	objectivec.IObject

	// UsbDeviceDidConnectOnPort protocol.
	UsbDeviceDidConnectOnPort(device objectivec.IObject, port uint32)

	// UsbDeviceDidDisconnectOnPort protocol.
	UsbDeviceDidDisconnectOnPort(port uint32)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBHubPortListenerDelegateObject wraps an existing Objective-C object that conforms to the VZUSBHubPortListenerDelegate protocol.
type VZUSBHubPortListenerDelegateObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBHubPortListenerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBHubPortListenerDelegateObjectFromID constructs a [VZUSBHubPortListenerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZUSBHubPortListenerDelegateObjectFromID(id objc.ID) VZUSBHubPortListenerDelegateObject {
	return VZUSBHubPortListenerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBHubPortListenerDelegateObject) UsbDeviceDidConnectOnPort(device objectivec.IObject, port uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("usbDevice:didConnectOnPort:"), device, port)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBHubPortListenerDelegateObject) UsbDeviceDidDisconnectOnPort(port uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("usbDeviceDidDisconnectOnPort:"), port)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBHubPortListenerDelegateConfig holds optional typed callbacks for [_VZUSBHubPortListenerDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type VZUSBHubPortListenerDelegateConfig struct {

	// Other Methods
	UsbDeviceDidConnectOnPort    func(device objectivec.IObject, port uint32)
	UsbDeviceDidDisconnectOnPort func(port uint32)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZUSBHubPortListenerDelegate creates an Objective-C object implementing the [_VZUSBHubPortListenerDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [VZUSBHubPortListenerDelegateObject] satisfies the [VZUSBHubPortListenerDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewVZUSBHubPortListenerDelegate(config VZUSBHubPortListenerDelegateConfig) VZUSBHubPortListenerDelegateObject {
	instance, err := delegateClassVZUSBHubPortListenerDelegate.New(&config, []bool{
		config.UsbDeviceDidConnectOnPort != nil,
		config.UsbDeviceDidDisconnectOnPort != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewVZUSBHubPortListenerDelegate: %v", err))
	}
	return VZUSBHubPortListenerDelegateObjectFromID(instance)
}

// delegateClassVZUSBHubPortListenerDelegate holds the Objective-C classes behind
// [NewVZUSBHubPortListenerDelegate]. Its methods are shared by every object and find the
// object's [VZUSBHubPortListenerDelegateConfig] with [objc.DelegateConfig].
var delegateClassVZUSBHubPortListenerDelegate = objc.NewDelegateClass("_VZUSBHubPortListenerDelegate",
	objc.DelegateMethod{
		Selector: "usbDevice:didConnectOnPort:",
		Fn: func(self objc.ID, _cmd objc.SEL, deviceID objc.ID, port uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*VZUSBHubPortListenerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.UsbDeviceDidConnectOnPort == nil {
				return
			}
			fn := _delegateConfig.UsbDeviceDidConnectOnPort
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("_VZUSBHubPortListenerDelegate", "usbDevice:didConnectOnPort:")
				}
			}()
			device := objectivec.ObjectFromID(deviceID)
			fn(device, port)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "usbDeviceDidDisconnectOnPort:",
		Fn: func(self objc.ID, _cmd objc.SEL, port uint32) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*VZUSBHubPortListenerDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.UsbDeviceDidDisconnectOnPort == nil {
				return
			}
			fn := _delegateConfig.UsbDeviceDidDisconnectOnPort
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("_VZUSBHubPortListenerDelegate", "usbDeviceDidDisconnectOnPort:")
				}
			}()
			fn(port)
			_delegateDone = true
		},
	},
)
