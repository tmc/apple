// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZUSBDeviceConfigurationSignature protocol.
type VZUSBDeviceConfigurationSignature interface {
	objectivec.IObject

	// Signature protocol.
	Signature() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBDeviceConfigurationSignatureObject wraps an existing Objective-C object that conforms to the VZUSBDeviceConfigurationSignature protocol.
type VZUSBDeviceConfigurationSignatureObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceConfigurationSignatureObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUSBDeviceConfigurationSignatureObjectFromID constructs a [VZUSBDeviceConfigurationSignatureObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZUSBDeviceConfigurationSignatureObjectFromID(id objc.ID) VZUSBDeviceConfigurationSignatureObject {
	return VZUSBDeviceConfigurationSignatureObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZUSBDeviceConfigurationSignatureObject) Signature() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("signature"))
	return objectivec.Object{ID: rv}
}
