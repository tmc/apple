// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// _VZVirtualMachineConfigurationEncodable protocol.
type VZVirtualMachineConfigurationEncodable interface {
	objectivec.IObject

	// EncodeWithEncoder protocol.
	EncodeWithEncoder(encoder objectivec.IObject) unsafe.Pointer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachineConfigurationEncodableObject wraps an existing Objective-C object that conforms to the VZVirtualMachineConfigurationEncodable protocol.
type VZVirtualMachineConfigurationEncodableObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZVirtualMachineConfigurationEncodableObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachineConfigurationEncodableObjectFromID constructs a [VZVirtualMachineConfigurationEncodableObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZVirtualMachineConfigurationEncodableObjectFromID(id objc.ID) VZVirtualMachineConfigurationEncodableObject {
	return VZVirtualMachineConfigurationEncodableObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZVirtualMachineConfigurationEncodableObject) EncodeWithEncoder(encoder objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("encodeWithEncoder:"), encoder)
	return rv
}
