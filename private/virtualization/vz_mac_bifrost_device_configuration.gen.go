// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMacBifrostDeviceConfiguration] class.
var (
	_VZMacBifrostDeviceConfigurationClass     VZMacBifrostDeviceConfigurationClass
	_VZMacBifrostDeviceConfigurationClassOnce sync.Once
)

func getVZMacBifrostDeviceConfigurationClass() VZMacBifrostDeviceConfigurationClass {
	_VZMacBifrostDeviceConfigurationClassOnce.Do(func() {
		_VZMacBifrostDeviceConfigurationClass = VZMacBifrostDeviceConfigurationClass{class: objc.GetClass("_VZMacBifrostDeviceConfiguration")}
	})
	return _VZMacBifrostDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacBifrostDeviceConfigurationClass returns the class object for _VZMacBifrostDeviceConfiguration.
func GetVZMacBifrostDeviceConfigurationClass() VZMacBifrostDeviceConfigurationClass {
	return getVZMacBifrostDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacBifrostDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacBifrostDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacBifrostDeviceConfigurationClass) Alloc() VZMacBifrostDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacBifrostDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMacBifrostDeviceConfiguration.InitWithAttachmentMMIOSize]
type VZMacBifrostDeviceConfiguration struct {
	VZBifrostDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacBifrostDeviceConfigurationFromID constructs a [VZMacBifrostDeviceConfiguration] from an objc.ID.
func VZMacBifrostDeviceConfigurationFromID(id objc.ID) VZMacBifrostDeviceConfiguration {
	return VZMacBifrostDeviceConfiguration{VZBifrostDeviceConfiguration: VZBifrostDeviceConfigurationFromID(id)}
}

// Ensure VZMacBifrostDeviceConfiguration implements IVZMacBifrostDeviceConfiguration.
var _ IVZMacBifrostDeviceConfiguration = VZMacBifrostDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacBifrostDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZMacBifrostDeviceConfiguration.InitWithAttachmentMMIOSize]
type IVZMacBifrostDeviceConfiguration interface {
	IVZBifrostDeviceConfiguration

	// Topic: Methods

	InitWithAttachmentMMIOSize(attachment objectivec.IObject, mIOSize uint64) VZMacBifrostDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacBifrostDeviceConfiguration) Init() VZMacBifrostDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacBifrostDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacBifrostDeviceConfiguration) Autorelease() VZMacBifrostDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacBifrostDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacBifrostDeviceConfiguration creates a new VZMacBifrostDeviceConfiguration instance.
func NewVZMacBifrostDeviceConfiguration() VZMacBifrostDeviceConfiguration {
	class := getVZMacBifrostDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZMacBifrostDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZMacBifrostDeviceConfigurationWithAttachmentMMIOSize(attachment objectivec.IObject, mIOSize uint64) VZMacBifrostDeviceConfiguration {
	instance := getVZMacBifrostDeviceConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAttachment:MMIOSize:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZMacBifrostDeviceConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAttachment:MMIOSize:"), attachment, mIOSize)
	return VZMacBifrostDeviceConfigurationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBifrostDeviceConfiguration) InitWithAttachmentMMIOSize(attachment objectivec.IObject, mIOSize uint64) VZMacBifrostDeviceConfiguration {
	rv := objc.SendIfResponds[VZMacBifrostDeviceConfiguration](v.ID, objc.Sel("initWithAttachment:MMIOSize:"), attachment, mIOSize)
	return rv
}
