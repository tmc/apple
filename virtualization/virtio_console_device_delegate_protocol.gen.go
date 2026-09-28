// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// Optional methods that you use to respond when a console port opens or closes in the virtual machine.
//
// See: https://developer.apple.com/documentation/Virtualization/VZVirtioConsoleDeviceDelegate
type VZVirtioConsoleDeviceDelegate interface {
	objectivec.IObject
}

// VZVirtioConsoleDeviceDelegateObject wraps an existing Objective-C object that conforms to the VZVirtioConsoleDeviceDelegate protocol.
type VZVirtioConsoleDeviceDelegateObject struct {
	objectivec.Object
}

func (o VZVirtioConsoleDeviceDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// VZVirtioConsoleDeviceDelegateObjectFromID constructs a [VZVirtioConsoleDeviceDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZVirtioConsoleDeviceDelegateObjectFromID(id objc.ID) VZVirtioConsoleDeviceDelegateObject {
	return VZVirtioConsoleDeviceDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Tells the delegate that the framework opened a console port.
//
// consoleDevice: The console port’s console device.
//
// consolePort: The [VZVirtioConsolePort] port that the framework opened.
//
// # Discussion
//
// Be sure to process or flush any pending data from the [VZVirtioConsolePort]
// attachment before communicating with a new virtual machine process, or
// additional data might remain on the serial port from the previous session.
//
// See: https://developer.apple.com/documentation/Virtualization/VZVirtioConsoleDeviceDelegate/consoleDevice(_:didOpen:)
func (o VZVirtioConsoleDeviceDelegateObject) ConsoleDeviceDidOpenPort(consoleDevice IVZVirtioConsoleDevice, consolePort IVZVirtioConsolePort) {
	objc.Send[struct{}](o.ID, objc.Sel("consoleDevice:didOpenPort:"), consoleDevice, consolePort)
}

// Tells the delegate that the framework closed a console port.
//
// consoleDevice: The console port’s console device.
//
// consolePort: The [VZVirtioConsolePort] port that the framework closed.
//
// # Discussion
//
// Be sure to finish processing or flushing any remaining data from the
// [VZVirtioConsolePort] attachment after closing a port, or the additional
// data might remain on the serial port.
//
// See: https://developer.apple.com/documentation/Virtualization/VZVirtioConsoleDeviceDelegate/consoleDevice(_:didClose:)
func (o VZVirtioConsoleDeviceDelegateObject) ConsoleDeviceDidClosePort(consoleDevice IVZVirtioConsoleDevice, consolePort IVZVirtioConsolePort) {
	objc.Send[struct{}](o.ID, objc.Sel("consoleDevice:didClosePort:"), consoleDevice, consolePort)
}

// VZVirtioConsoleDeviceDelegateConfig holds optional typed callbacks for [VZVirtioConsoleDeviceDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/virtualization/vzvirtioconsoledevicedelegate
type VZVirtioConsoleDeviceDelegateConfig struct {

	// Other Methods
	// ConsoleDeviceDidOpenPort — Tells the delegate that the framework opened a console port.
	ConsoleDeviceDidOpenPort func(consoleDevice VZVirtioConsoleDevice, consolePort VZVirtioConsolePort)
	// ConsoleDeviceDidClosePort — Tells the delegate that the framework closed a console port.
	ConsoleDeviceDidClosePort func(consoleDevice VZVirtioConsoleDevice, consolePort VZVirtioConsolePort)
}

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
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/virtualization/vzvirtioconsoledevicedelegate
func NewVZVirtioConsoleDeviceDelegate(config VZVirtioConsoleDeviceDelegateConfig) VZVirtioConsoleDeviceDelegateObject {
	instance, err := delegateClassVZVirtioConsoleDeviceDelegate.New(&config, []bool{
		config.ConsoleDeviceDidOpenPort != nil,
		config.ConsoleDeviceDidClosePort != nil,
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
		Selector: "consoleDevice:didOpenPort:",
		Fn: func(self objc.ID, _cmd objc.SEL, consoleDeviceID objc.ID, consolePortID objc.ID) {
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
			consoleDevice := VZVirtioConsoleDeviceFromID(consoleDeviceID)
			consolePort := VZVirtioConsolePortFromID(consolePortID)
			fn(consoleDevice, consolePort)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "consoleDevice:didClosePort:",
		Fn: func(self objc.ID, _cmd objc.SEL, consoleDeviceID objc.ID, consolePortID objc.ID) {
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
			consoleDevice := VZVirtioConsoleDeviceFromID(consoleDeviceID)
			consolePort := VZVirtioConsolePortFromID(consolePortID)
			fn(consoleDevice, consolePort)
			_delegateDone = true
		},
	},
)
