// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZHIDAdditions protocol.
type VZHIDAdditions interface {
	objectivec.IObject

	// _hidEventMonitor protocol.
	_hidEventMonitor() objectivec.IObject

	// _processHIDReportsForDeviceDeviceType protocol.
	_processHIDReportsForDeviceDeviceType(hIDReports VZOpaqueHIDReports, device uint32, type_ int32)

	// _shouldSendHIDReports protocol.
	_shouldSendHIDReports() bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZHIDAdditionsObject wraps an existing Objective-C object that conforms to the VZHIDAdditions protocol.
type VZHIDAdditionsObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZHIDAdditionsObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZHIDAdditionsObjectFromID constructs a [VZHIDAdditionsObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZHIDAdditionsObjectFromID(id objc.ID) VZHIDAdditionsObject {
	return VZHIDAdditionsObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o VZHIDAdditionsObject) _hidEventMonitor() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("_hidEventMonitor"))
	return objectivec.Object{ID: rv}
}
func (o VZHIDAdditionsObject) _processHIDReportsForDeviceDeviceType(hIDReports VZOpaqueHIDReports, device uint32, type_ int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("_processHIDReports:forDevice:deviceType:"), hIDReports.UnsafePointer(), device, type_)
}
func (o VZHIDAdditionsObject) _shouldSendHIDReports() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("_shouldSendHIDReports"))
	return rv
}
