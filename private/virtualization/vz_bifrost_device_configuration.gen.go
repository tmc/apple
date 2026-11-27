// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZBifrostDeviceConfiguration] class.
var (
	_VZBifrostDeviceConfigurationClass     VZBifrostDeviceConfigurationClass
	_VZBifrostDeviceConfigurationClassOnce sync.Once
)

func getVZBifrostDeviceConfigurationClass() VZBifrostDeviceConfigurationClass {
	_VZBifrostDeviceConfigurationClassOnce.Do(func() {
		_VZBifrostDeviceConfigurationClass = VZBifrostDeviceConfigurationClass{class: objc.GetClass("_VZBifrostDeviceConfiguration")}
	})
	return _VZBifrostDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZBifrostDeviceConfigurationClass returns the class object for _VZBifrostDeviceConfiguration.
func GetVZBifrostDeviceConfigurationClass() VZBifrostDeviceConfigurationClass {
	return getVZBifrostDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZBifrostDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZBifrostDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZBifrostDeviceConfigurationClass) Alloc() VZBifrostDeviceConfiguration {
	rv := objc.SendIfResponds[VZBifrostDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZBifrostDeviceConfiguration.MMIOSize]
//   - [VZBifrostDeviceConfiguration.SetMMIOSize]
//   - [VZBifrostDeviceConfiguration._initWithAttachmentMMIOSize]
//   - [VZBifrostDeviceConfiguration.Attachment]
//   - [VZBifrostDeviceConfiguration.SetAttachment]
//   - [VZBifrostDeviceConfiguration.DebugDescription]
//   - [VZBifrostDeviceConfiguration.Description]
//   - [VZBifrostDeviceConfiguration.Hash]
//   - [VZBifrostDeviceConfiguration.Superclass]
type VZBifrostDeviceConfiguration struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZBifrostDeviceConfigurationFromID constructs a [VZBifrostDeviceConfiguration] from an objc.ID.
func VZBifrostDeviceConfigurationFromID(id objc.ID) VZBifrostDeviceConfiguration {
	return VZBifrostDeviceConfiguration{objectivec.Object{ID: id}}
}

// Ensure VZBifrostDeviceConfiguration implements IVZBifrostDeviceConfiguration.
var _ IVZBifrostDeviceConfiguration = VZBifrostDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZBifrostDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZBifrostDeviceConfiguration.MMIOSize]
//   - [IVZBifrostDeviceConfiguration.SetMMIOSize]
//   - [IVZBifrostDeviceConfiguration._initWithAttachmentMMIOSize]
//   - [IVZBifrostDeviceConfiguration.Attachment]
//   - [IVZBifrostDeviceConfiguration.SetAttachment]
//   - [IVZBifrostDeviceConfiguration.DebugDescription]
//   - [IVZBifrostDeviceConfiguration.Description]
//   - [IVZBifrostDeviceConfiguration.Hash]
//   - [IVZBifrostDeviceConfiguration.Superclass]
type IVZBifrostDeviceConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	MMIOSize() uint64
	SetMMIOSize(value uint64)
	_initWithAttachmentMMIOSize(attachment objectivec.IObject, mIOSize uint64) objectivec.IObject
	Attachment() IVZBifrostAttachment
	SetAttachment(value IVZBifrostAttachment)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZBifrostDeviceConfiguration) Init() VZBifrostDeviceConfiguration {
	rv := objc.SendIfResponds[VZBifrostDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZBifrostDeviceConfiguration) Autorelease() VZBifrostDeviceConfiguration {
	rv := objc.SendIfResponds[VZBifrostDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZBifrostDeviceConfiguration creates a new VZBifrostDeviceConfiguration instance.
func NewVZBifrostDeviceConfiguration() VZBifrostDeviceConfiguration {
	class := getVZBifrostDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZBifrostDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZBifrostDeviceConfiguration) _initWithAttachmentMMIOSize(attachment objectivec.IObject, mIOSize uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithAttachment:MMIOSize:"), attachment, mIOSize)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithAttachmentMMIOSize is an exported wrapper for the private method _initWithAttachmentMMIOSize.
func (v VZBifrostDeviceConfiguration) InitWithAttachmentMMIOSize(attachment objectivec.IObject, mIOSize uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithAttachment:MMIOSize:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithAttachment:MMIOSize:"}
		return nil, err
	}
	return v._initWithAttachmentMMIOSize(attachment, mIOSize), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithAttachmentMMIOSize reports whether the receiver responds to the private selector _initWithAttachment:MMIOSize:.
func (v VZBifrostDeviceConfiguration) CanInitWithAttachmentMMIOSize() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithAttachment:MMIOSize:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBifrostDeviceConfiguration) MMIOSize() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("MMIOSize"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBifrostDeviceConfiguration) SetMMIOSize(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setMMIOSize:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBifrostDeviceConfiguration) Attachment() IVZBifrostAttachment {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("attachment"))
	return VZBifrostAttachmentFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBifrostDeviceConfiguration) SetAttachment(value IVZBifrostAttachment) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setAttachment:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBifrostDeviceConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBifrostDeviceConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBifrostDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBifrostDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
