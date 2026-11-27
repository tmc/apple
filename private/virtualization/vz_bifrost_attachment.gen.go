// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZBifrostAttachment] class.
var (
	_VZBifrostAttachmentClass     VZBifrostAttachmentClass
	_VZBifrostAttachmentClassOnce sync.Once
)

func getVZBifrostAttachmentClass() VZBifrostAttachmentClass {
	_VZBifrostAttachmentClassOnce.Do(func() {
		_VZBifrostAttachmentClass = VZBifrostAttachmentClass{class: objc.GetClass("_VZBifrostAttachment")}
	})
	return _VZBifrostAttachmentClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZBifrostAttachmentClass returns the class object for _VZBifrostAttachment.
func GetVZBifrostAttachmentClass() VZBifrostAttachmentClass {
	return getVZBifrostAttachmentClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZBifrostAttachmentClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZBifrostAttachmentClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZBifrostAttachmentClass) Alloc() VZBifrostAttachment {
	rv := objc.SendIfResponds[VZBifrostAttachment](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZBifrostAttachment._init]
//   - [VZBifrostAttachment.DebugDescription]
//   - [VZBifrostAttachment.Description]
//   - [VZBifrostAttachment.Hash]
//   - [VZBifrostAttachment.Superclass]
type VZBifrostAttachment struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZBifrostAttachmentFromID constructs a [VZBifrostAttachment] from an objc.ID.
func VZBifrostAttachmentFromID(id objc.ID) VZBifrostAttachment {
	return VZBifrostAttachment{objectivec.Object{ID: id}}
}

// Ensure VZBifrostAttachment implements IVZBifrostAttachment.
var _ IVZBifrostAttachment = VZBifrostAttachment{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZBifrostAttachment] class.
//
// # Methods
//
//   - [IVZBifrostAttachment._init]
//   - [IVZBifrostAttachment.DebugDescription]
//   - [IVZBifrostAttachment.Description]
//   - [IVZBifrostAttachment.Hash]
//   - [IVZBifrostAttachment.Superclass]
type IVZBifrostAttachment interface {
	objectivec.IObject

	// Topic: Methods

	_init() objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZBifrostAttachment) Init() VZBifrostAttachment {
	rv := objc.SendIfResponds[VZBifrostAttachment](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZBifrostAttachment) Autorelease() VZBifrostAttachment {
	rv := objc.SendIfResponds[VZBifrostAttachment](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZBifrostAttachment creates a new VZBifrostAttachment instance.
func NewVZBifrostAttachment() VZBifrostAttachment {
	class := getVZBifrostAttachmentClass()
	rv := objc.SendIfResponds[VZBifrostAttachment](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZBifrostAttachment) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBifrostAttachment) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBifrostAttachment) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBifrostAttachment) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBifrostAttachment) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
