// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZUnixSocketBifrostAttachment] class.
var (
	_VZUnixSocketBifrostAttachmentClass     VZUnixSocketBifrostAttachmentClass
	_VZUnixSocketBifrostAttachmentClassOnce sync.Once
)

func getVZUnixSocketBifrostAttachmentClass() VZUnixSocketBifrostAttachmentClass {
	_VZUnixSocketBifrostAttachmentClassOnce.Do(func() {
		_VZUnixSocketBifrostAttachmentClass = VZUnixSocketBifrostAttachmentClass{class: objc.GetClass("_VZUnixSocketBifrostAttachment")}
	})
	return _VZUnixSocketBifrostAttachmentClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZUnixSocketBifrostAttachmentClass returns the class object for _VZUnixSocketBifrostAttachment.
func GetVZUnixSocketBifrostAttachmentClass() VZUnixSocketBifrostAttachmentClass {
	return getVZUnixSocketBifrostAttachmentClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZUnixSocketBifrostAttachmentClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZUnixSocketBifrostAttachmentClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZUnixSocketBifrostAttachmentClass) Alloc() VZUnixSocketBifrostAttachment {
	rv := objc.SendIfResponds[VZUnixSocketBifrostAttachment](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZUnixSocketBifrostAttachment.Path]
//   - [VZUnixSocketBifrostAttachment.InitWithPathError]
type VZUnixSocketBifrostAttachment struct {
	VZBifrostAttachment
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZUnixSocketBifrostAttachmentFromID constructs a [VZUnixSocketBifrostAttachment] from an objc.ID.
func VZUnixSocketBifrostAttachmentFromID(id objc.ID) VZUnixSocketBifrostAttachment {
	return VZUnixSocketBifrostAttachment{VZBifrostAttachment: VZBifrostAttachmentFromID(id)}
}

// Ensure VZUnixSocketBifrostAttachment implements IVZUnixSocketBifrostAttachment.
var _ IVZUnixSocketBifrostAttachment = VZUnixSocketBifrostAttachment{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZUnixSocketBifrostAttachment] class.
//
// # Methods
//
//   - [IVZUnixSocketBifrostAttachment.Path]
//   - [IVZUnixSocketBifrostAttachment.InitWithPathError]
type IVZUnixSocketBifrostAttachment interface {
	IVZBifrostAttachment

	// Topic: Methods

	Path() string
	InitWithPathError(path objectivec.IObject) (VZUnixSocketBifrostAttachment, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZUnixSocketBifrostAttachment) Init() VZUnixSocketBifrostAttachment {
	rv := objc.SendIfResponds[VZUnixSocketBifrostAttachment](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZUnixSocketBifrostAttachment) Autorelease() VZUnixSocketBifrostAttachment {
	rv := objc.SendIfResponds[VZUnixSocketBifrostAttachment](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZUnixSocketBifrostAttachment creates a new VZUnixSocketBifrostAttachment instance.
func NewVZUnixSocketBifrostAttachment() VZUnixSocketBifrostAttachment {
	class := getVZUnixSocketBifrostAttachmentClass()
	rv := objc.SendIfResponds[VZUnixSocketBifrostAttachment](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZUnixSocketBifrostAttachmentWithPathError(path objectivec.IObject) (VZUnixSocketBifrostAttachment, error) {
	var errorPtr objc.ID
	instance := getVZUnixSocketBifrostAttachmentClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPath:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZUnixSocketBifrostAttachment{}, &objc.UnrecognizedSelectorError{Selector: "initWithPath:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPath:error:"), path, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VZUnixSocketBifrostAttachment{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZUnixSocketBifrostAttachment{}, objc.ErrInitFailed
	}
	return VZUnixSocketBifrostAttachmentFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUnixSocketBifrostAttachment) InitWithPathError(path objectivec.IObject) (VZUnixSocketBifrostAttachment, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initWithPath:error:"), path, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(VZUnixSocketBifrostAttachment), foundation.NSErrorFrom(errorPtr)
	}
	return VZUnixSocketBifrostAttachmentFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_VZUnixSocketBifrostAttachmentClass VZUnixSocketBifrostAttachmentClass) MaximumPathLength() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_VZUnixSocketBifrostAttachmentClass.class), objc.Sel("maximumPathLength"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZUnixSocketBifrostAttachment) Path() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("path"))
	return foundation.NSStringFromID(rv).String()
}
