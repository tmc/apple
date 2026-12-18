// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZSEPCoprocessorConfiguration] class.
var (
	_VZSEPCoprocessorConfigurationClass     VZSEPCoprocessorConfigurationClass
	_VZSEPCoprocessorConfigurationClassOnce sync.Once
)

func getVZSEPCoprocessorConfigurationClass() VZSEPCoprocessorConfigurationClass {
	_VZSEPCoprocessorConfigurationClassOnce.Do(func() {
		_VZSEPCoprocessorConfigurationClass = VZSEPCoprocessorConfigurationClass{class: objc.GetClass("_VZSEPCoprocessorConfiguration")}
	})
	return _VZSEPCoprocessorConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZSEPCoprocessorConfigurationClass returns the class object for _VZSEPCoprocessorConfiguration.
func GetVZSEPCoprocessorConfigurationClass() VZSEPCoprocessorConfigurationClass {
	return getVZSEPCoprocessorConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSEPCoprocessorConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZSEPCoprocessorConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZSEPCoprocessorConfigurationClass) Alloc() VZSEPCoprocessorConfiguration {
	rv := objc.SendIfResponds[VZSEPCoprocessorConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZSEPCoprocessorConfiguration.RomBinaryURL]
//   - [VZSEPCoprocessorConfiguration.SetRomBinaryURL]
//   - [VZSEPCoprocessorConfiguration.Storage]
//   - [VZSEPCoprocessorConfiguration.InitWithStorage]
//   - [VZSEPCoprocessorConfiguration.InitWithStorageURL]
//   - [VZSEPCoprocessorConfiguration.DebugStub]
//   - [VZSEPCoprocessorConfiguration.SetDebugStub]
type VZSEPCoprocessorConfiguration struct {
	VZCoprocessorConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSEPCoprocessorConfigurationFromID constructs a [VZSEPCoprocessorConfiguration] from an objc.ID.
func VZSEPCoprocessorConfigurationFromID(id objc.ID) VZSEPCoprocessorConfiguration {
	return VZSEPCoprocessorConfiguration{VZCoprocessorConfiguration: VZCoprocessorConfigurationFromID(id)}
}

// Ensure VZSEPCoprocessorConfiguration implements IVZSEPCoprocessorConfiguration.
var _ IVZSEPCoprocessorConfiguration = VZSEPCoprocessorConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZSEPCoprocessorConfiguration] class.
//
// # Methods
//
//   - [IVZSEPCoprocessorConfiguration.RomBinaryURL]
//   - [IVZSEPCoprocessorConfiguration.SetRomBinaryURL]
//   - [IVZSEPCoprocessorConfiguration.Storage]
//   - [IVZSEPCoprocessorConfiguration.InitWithStorage]
//   - [IVZSEPCoprocessorConfiguration.InitWithStorageURL]
//   - [IVZSEPCoprocessorConfiguration.DebugStub]
//   - [IVZSEPCoprocessorConfiguration.SetDebugStub]
type IVZSEPCoprocessorConfiguration interface {
	IVZCoprocessorConfiguration

	// Topic: Methods

	RomBinaryURL() foundation.NSURL
	SetRomBinaryURL(value foundation.NSURL)
	Storage() IVZSEPStorage
	InitWithStorage(storage objectivec.IObject) VZSEPCoprocessorConfiguration
	InitWithStorageURL(url foundation.NSURL) VZSEPCoprocessorConfiguration
	DebugStub() IVZDebugStubConfiguration
	SetDebugStub(value IVZDebugStubConfiguration)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZSEPCoprocessorConfiguration) Init() VZSEPCoprocessorConfiguration {
	rv := objc.SendIfResponds[VZSEPCoprocessorConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZSEPCoprocessorConfiguration) Autorelease() VZSEPCoprocessorConfiguration {
	rv := objc.SendIfResponds[VZSEPCoprocessorConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZSEPCoprocessorConfiguration creates a new VZSEPCoprocessorConfiguration instance.
func NewVZSEPCoprocessorConfiguration() VZSEPCoprocessorConfiguration {
	class := getVZSEPCoprocessorConfigurationClass()
	rv := objc.SendIfResponds[VZSEPCoprocessorConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZSEPCoprocessorConfigurationWithStorage(storage objectivec.IObject) VZSEPCoprocessorConfiguration {
	instance := getVZSEPCoprocessorConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStorage:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZSEPCoprocessorConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStorage:"), storage)
	return VZSEPCoprocessorConfigurationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZSEPCoprocessorConfigurationWithStorageURL(url foundation.NSURL) VZSEPCoprocessorConfiguration {
	instance := getVZSEPCoprocessorConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStorageURL:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZSEPCoprocessorConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStorageURL:"), url)
	return VZSEPCoprocessorConfigurationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSEPCoprocessorConfiguration) InitWithStorage(storage objectivec.IObject) VZSEPCoprocessorConfiguration {
	rv := objc.SendIfResponds[VZSEPCoprocessorConfiguration](v.ID, objc.Sel("initWithStorage:"), storage)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSEPCoprocessorConfiguration) InitWithStorageURL(url foundation.NSURL) VZSEPCoprocessorConfiguration {
	rv := objc.SendIfResponds[VZSEPCoprocessorConfiguration](v.ID, objc.Sel("initWithStorageURL:"), url)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSEPCoprocessorConfiguration) DebugStub() IVZDebugStubConfiguration {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugStub"))
	return VZDebugStubConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSEPCoprocessorConfiguration) SetDebugStub(value IVZDebugStubConfiguration) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setDebugStub:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSEPCoprocessorConfiguration) RomBinaryURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("romBinaryURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSEPCoprocessorConfiguration) SetRomBinaryURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setRomBinaryURL:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSEPCoprocessorConfiguration) Storage() IVZSEPStorage {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("storage"))
	return VZSEPStorageFromID(objc.ID(rv))
}
