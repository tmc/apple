// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZXPCBifrostAttachment] class.
var (
	_VZXPCBifrostAttachmentClass     VZXPCBifrostAttachmentClass
	_VZXPCBifrostAttachmentClassOnce sync.Once
)

func getVZXPCBifrostAttachmentClass() VZXPCBifrostAttachmentClass {
	_VZXPCBifrostAttachmentClassOnce.Do(func() {
		_VZXPCBifrostAttachmentClass = VZXPCBifrostAttachmentClass{class: objc.GetClass("_VZXPCBifrostAttachment")}
	})
	return _VZXPCBifrostAttachmentClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZXPCBifrostAttachmentClass returns the class object for _VZXPCBifrostAttachment.
func GetVZXPCBifrostAttachmentClass() VZXPCBifrostAttachmentClass {
	return getVZXPCBifrostAttachmentClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZXPCBifrostAttachmentClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZXPCBifrostAttachmentClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZXPCBifrostAttachmentClass) Alloc() VZXPCBifrostAttachment {
	rv := objc.SendIfResponds[VZXPCBifrostAttachment](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZXPCBifrostAttachment struct {
	VZBifrostAttachment
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZXPCBifrostAttachmentFromID constructs a [VZXPCBifrostAttachment] from an objc.ID.
func VZXPCBifrostAttachmentFromID(id objc.ID) VZXPCBifrostAttachment {
	return VZXPCBifrostAttachment{VZBifrostAttachment: VZBifrostAttachmentFromID(id)}
}

// Ensure VZXPCBifrostAttachment implements IVZXPCBifrostAttachment.
var _ IVZXPCBifrostAttachment = VZXPCBifrostAttachment{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZXPCBifrostAttachment] class.
type IVZXPCBifrostAttachment interface {
	IVZBifrostAttachment
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZXPCBifrostAttachment) Init() VZXPCBifrostAttachment {
	rv := objc.SendIfResponds[VZXPCBifrostAttachment](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZXPCBifrostAttachment) Autorelease() VZXPCBifrostAttachment {
	rv := objc.SendIfResponds[VZXPCBifrostAttachment](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZXPCBifrostAttachment creates a new VZXPCBifrostAttachment instance.
func NewVZXPCBifrostAttachment() VZXPCBifrostAttachment {
	class := getVZXPCBifrostAttachmentClass()
	rv := objc.SendIfResponds[VZXPCBifrostAttachment](objc.ID(class.class), objc.Sel("new"))
	return rv
}
