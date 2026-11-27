// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZPluginBridgeInterface protocol.
type VZPluginBridgeInterface interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPluginBridgeInterfaceObject wraps an existing Objective-C object that conforms to the VZPluginBridgeInterface protocol.
type VZPluginBridgeInterfaceObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZPluginBridgeInterfaceObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPluginBridgeInterfaceObjectFromID constructs a [VZPluginBridgeInterfaceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZPluginBridgeInterfaceObjectFromID(id objc.ID) VZPluginBridgeInterfaceObject {
	return VZPluginBridgeInterfaceObject{
		Object: objectivec.ObjectFromID(id),
	}
}
