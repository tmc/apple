// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZLinearFramebufferGraphicsDeviceConfiguration] class.
var (
	_VZLinearFramebufferGraphicsDeviceConfigurationClass     VZLinearFramebufferGraphicsDeviceConfigurationClass
	_VZLinearFramebufferGraphicsDeviceConfigurationClassOnce sync.Once
)

func getVZLinearFramebufferGraphicsDeviceConfigurationClass() VZLinearFramebufferGraphicsDeviceConfigurationClass {
	_VZLinearFramebufferGraphicsDeviceConfigurationClassOnce.Do(func() {
		_VZLinearFramebufferGraphicsDeviceConfigurationClass = VZLinearFramebufferGraphicsDeviceConfigurationClass{class: objc.GetClass("_VZLinearFramebufferGraphicsDeviceConfiguration")}
	})
	return _VZLinearFramebufferGraphicsDeviceConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZLinearFramebufferGraphicsDeviceConfigurationClass returns the class object for _VZLinearFramebufferGraphicsDeviceConfiguration.
func GetVZLinearFramebufferGraphicsDeviceConfigurationClass() VZLinearFramebufferGraphicsDeviceConfigurationClass {
	return getVZLinearFramebufferGraphicsDeviceConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZLinearFramebufferGraphicsDeviceConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZLinearFramebufferGraphicsDeviceConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZLinearFramebufferGraphicsDeviceConfigurationClass) Alloc() VZLinearFramebufferGraphicsDeviceConfiguration {
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDeviceConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZLinearFramebufferGraphicsDeviceConfiguration.BackingStoreSize]
//   - [VZLinearFramebufferGraphicsDeviceConfiguration.SetBackingStoreSize]
//   - [VZLinearFramebufferGraphicsDeviceConfiguration.InitWithBackingStoreSize]
type VZLinearFramebufferGraphicsDeviceConfiguration struct {
	publicapi.VZGraphicsDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZLinearFramebufferGraphicsDeviceConfigurationFromID constructs a [VZLinearFramebufferGraphicsDeviceConfiguration] from an objc.ID.
func VZLinearFramebufferGraphicsDeviceConfigurationFromID(id objc.ID) VZLinearFramebufferGraphicsDeviceConfiguration {
	return VZLinearFramebufferGraphicsDeviceConfiguration{VZGraphicsDeviceConfiguration: publicapi.VZGraphicsDeviceConfigurationFromID(id)}
}

// Ensure VZLinearFramebufferGraphicsDeviceConfiguration implements IVZLinearFramebufferGraphicsDeviceConfiguration.
var _ IVZLinearFramebufferGraphicsDeviceConfiguration = VZLinearFramebufferGraphicsDeviceConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZLinearFramebufferGraphicsDeviceConfiguration] class.
//
// # Methods
//
//   - [IVZLinearFramebufferGraphicsDeviceConfiguration.BackingStoreSize]
//   - [IVZLinearFramebufferGraphicsDeviceConfiguration.SetBackingStoreSize]
//   - [IVZLinearFramebufferGraphicsDeviceConfiguration.InitWithBackingStoreSize]
type IVZLinearFramebufferGraphicsDeviceConfiguration interface {
	publicapi.IVZGraphicsDeviceConfiguration

	// Topic: Methods

	BackingStoreSize() corefoundation.CGSize
	SetBackingStoreSize(value corefoundation.CGSize)
	InitWithBackingStoreSize(size corefoundation.CGSize) VZLinearFramebufferGraphicsDeviceConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZLinearFramebufferGraphicsDeviceConfiguration) Init() VZLinearFramebufferGraphicsDeviceConfiguration {
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDeviceConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZLinearFramebufferGraphicsDeviceConfiguration) Autorelease() VZLinearFramebufferGraphicsDeviceConfiguration {
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDeviceConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZLinearFramebufferGraphicsDeviceConfiguration creates a new VZLinearFramebufferGraphicsDeviceConfiguration instance.
func NewVZLinearFramebufferGraphicsDeviceConfiguration() VZLinearFramebufferGraphicsDeviceConfiguration {
	class := getVZLinearFramebufferGraphicsDeviceConfigurationClass()
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDeviceConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZLinearFramebufferGraphicsDeviceConfigurationWithBackingStoreSize(size corefoundation.CGSize) VZLinearFramebufferGraphicsDeviceConfiguration {
	instance := getVZLinearFramebufferGraphicsDeviceConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBackingStoreSize:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZLinearFramebufferGraphicsDeviceConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBackingStoreSize:"), size)
	return VZLinearFramebufferGraphicsDeviceConfigurationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZLinearFramebufferGraphicsDeviceConfiguration) InitWithBackingStoreSize(size corefoundation.CGSize) VZLinearFramebufferGraphicsDeviceConfiguration {
	rv := objc.SendIfResponds[VZLinearFramebufferGraphicsDeviceConfiguration](v.ID, objc.Sel("initWithBackingStoreSize:"), size)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZLinearFramebufferGraphicsDeviceConfiguration) BackingStoreSize() corefoundation.CGSize {
	rv := objc.SendIfResponds[corefoundation.CGSize](v.ID, objc.Sel("backingStoreSize"))
	return corefoundation.CGSize(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZLinearFramebufferGraphicsDeviceConfiguration) SetBackingStoreSize(value corefoundation.CGSize) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setBackingStoreSize:"), value)
}
