// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZHostOnlyNetworkDeviceAttachment] class.
var (
	_VZHostOnlyNetworkDeviceAttachmentClass     VZHostOnlyNetworkDeviceAttachmentClass
	_VZHostOnlyNetworkDeviceAttachmentClassOnce sync.Once
)

func getVZHostOnlyNetworkDeviceAttachmentClass() VZHostOnlyNetworkDeviceAttachmentClass {
	_VZHostOnlyNetworkDeviceAttachmentClassOnce.Do(func() {
		_VZHostOnlyNetworkDeviceAttachmentClass = VZHostOnlyNetworkDeviceAttachmentClass{class: objc.GetClass("_VZHostOnlyNetworkDeviceAttachment")}
	})
	return _VZHostOnlyNetworkDeviceAttachmentClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZHostOnlyNetworkDeviceAttachmentClass returns the class object for _VZHostOnlyNetworkDeviceAttachment.
func GetVZHostOnlyNetworkDeviceAttachmentClass() VZHostOnlyNetworkDeviceAttachmentClass {
	return getVZHostOnlyNetworkDeviceAttachmentClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZHostOnlyNetworkDeviceAttachmentClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZHostOnlyNetworkDeviceAttachmentClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZHostOnlyNetworkDeviceAttachmentClass) Alloc() VZHostOnlyNetworkDeviceAttachment {
	rv := objc.SendIfResponds[VZHostOnlyNetworkDeviceAttachment](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZHostOnlyNetworkDeviceAttachment struct {
	publicapi.VZNetworkDeviceAttachment
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZHostOnlyNetworkDeviceAttachmentFromID constructs a [VZHostOnlyNetworkDeviceAttachment] from an objc.ID.
func VZHostOnlyNetworkDeviceAttachmentFromID(id objc.ID) VZHostOnlyNetworkDeviceAttachment {
	return VZHostOnlyNetworkDeviceAttachment{VZNetworkDeviceAttachment: publicapi.VZNetworkDeviceAttachmentFromID(id)}
}

// Ensure VZHostOnlyNetworkDeviceAttachment implements IVZHostOnlyNetworkDeviceAttachment.
var _ IVZHostOnlyNetworkDeviceAttachment = VZHostOnlyNetworkDeviceAttachment{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZHostOnlyNetworkDeviceAttachment] class.
type IVZHostOnlyNetworkDeviceAttachment interface {
	publicapi.IVZNetworkDeviceAttachment
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZHostOnlyNetworkDeviceAttachment) Init() VZHostOnlyNetworkDeviceAttachment {
	rv := objc.SendIfResponds[VZHostOnlyNetworkDeviceAttachment](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZHostOnlyNetworkDeviceAttachment) Autorelease() VZHostOnlyNetworkDeviceAttachment {
	rv := objc.SendIfResponds[VZHostOnlyNetworkDeviceAttachment](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZHostOnlyNetworkDeviceAttachment creates a new VZHostOnlyNetworkDeviceAttachment instance.
func NewVZHostOnlyNetworkDeviceAttachment() VZHostOnlyNetworkDeviceAttachment {
	class := getVZHostOnlyNetworkDeviceAttachmentClass()
	rv := objc.SendIfResponds[VZHostOnlyNetworkDeviceAttachment](objc.ID(class.class), objc.Sel("new"))
	return rv
}
