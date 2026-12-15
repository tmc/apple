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
// VZVirtioConsoleDeviceDelegate protocol.
type VZVirtioConsoleDeviceDelegate interface {
	objectivec.IObject

	// ConsoleDeviceDidClosePort protocol.
	ConsoleDeviceDidClosePort(device objectivec.IObject, port objectivec.IObject)

	// ConsoleDeviceDidOpenPort protocol.
	ConsoleDeviceDidOpenPort(device objectivec.IObject, port objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioConsoleDeviceDelegateObject wraps an existing Objective-C object that conforms to the VZVirtioConsoleDeviceDelegate protocol.
type VZVirtioConsoleDeviceDelegateObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZVirtioConsoleDeviceDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioConsoleDeviceDelegateObjectFromID constructs a [VZVirtioConsoleDeviceDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZVirtioConsoleDeviceDelegateObjectFromID(id objc.ID) VZVirtioConsoleDeviceDelegateObject {
	return VZVirtioConsoleDeviceDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZVirtioConsoleDeviceDelegateObject) ConsoleDeviceDidClosePort(device objectivec.IObject, port objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("consoleDevice:didClosePort:"), device, port)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZVirtioConsoleDeviceDelegateObject) ConsoleDeviceDidOpenPort(device objectivec.IObject, port objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("consoleDevice:didOpenPort:"), device, port)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioConsoleDeviceDelegateConfig holds optional typed callbacks for [VZVirtioConsoleDeviceDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type VZVirtioConsoleDeviceDelegateConfig struct {

	// Other Methods
	ConsoleDeviceDidClosePort func(device objectivec.IObject, port objectivec.IObject)
	ConsoleDeviceDidOpenPort  func(device objectivec.IObject, port objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtioConsoleDeviceDelegate creates an Objective-C object implementing the [VZVirtioConsoleDeviceDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [VZVirtioConsoleDeviceDelegateObject] satisfies the [VZVirtioConsoleDeviceDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewVZVirtioConsoleDeviceDelegate(config VZVirtioConsoleDeviceDelegateConfig) VZVirtioConsoleDeviceDelegateObject {
	instance, err := delegateClassVZVirtioConsoleDeviceDelegate.New(&config, []bool{
		config.ConsoleDeviceDidClosePort != nil,
		config.ConsoleDeviceDidOpenPort != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewVZVirtioConsoleDeviceDelegate: %v", err))
	}
	return VZVirtioConsoleDeviceDelegateObjectFromID(instance)
}

// delegateClassVZVirtioConsoleDeviceDelegate holds the Objective-C classes behind
// [NewVZVirtioConsoleDeviceDelegate]. Its methods are shared by every object and find the
// object's [VZVirtioConsoleDeviceDelegateConfig] with [objc.DelegateConfig].
var delegateClassVZVirtioConsoleDeviceDelegate = objc.NewDelegateClass("VZVirtioConsoleDeviceDelegate",
	objc.DelegateMethod{
		Selector: "consoleDevice:didClosePort:",
		Fn: func(self objc.ID, _cmd objc.SEL, deviceID objc.ID, portID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*VZVirtioConsoleDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConsoleDeviceDidClosePort == nil {
				return
			}
			fn := _delegateConfig.ConsoleDeviceDidClosePort
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("VZVirtioConsoleDeviceDelegate", "consoleDevice:didClosePort:")
				}
			}()
			device := objectivec.ObjectFromID(deviceID)
			port := objectivec.ObjectFromID(portID)
			fn(device, port)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "consoleDevice:didOpenPort:",
		Fn: func(self objc.ID, _cmd objc.SEL, deviceID objc.ID, portID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*VZVirtioConsoleDeviceDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ConsoleDeviceDidOpenPort == nil {
				return
			}
			fn := _delegateConfig.ConsoleDeviceDidOpenPort
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("VZVirtioConsoleDeviceDelegate", "consoleDevice:didOpenPort:")
				}
			}()
			device := objectivec.ObjectFromID(deviceID)
			port := objectivec.ObjectFromID(portID)
			fn(device, port)
			_delegateDone = true
		},
	},
)
