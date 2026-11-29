// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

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
