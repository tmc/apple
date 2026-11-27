// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZForwardingDebugStubConfiguration] class.
var (
	_VZForwardingDebugStubConfigurationClass     VZForwardingDebugStubConfigurationClass
	_VZForwardingDebugStubConfigurationClassOnce sync.Once
)

func getVZForwardingDebugStubConfigurationClass() VZForwardingDebugStubConfigurationClass {
	_VZForwardingDebugStubConfigurationClassOnce.Do(func() {
		_VZForwardingDebugStubConfigurationClass = VZForwardingDebugStubConfigurationClass{class: objc.GetClass("_VZForwardingDebugStubConfiguration")}
	})
	return _VZForwardingDebugStubConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZForwardingDebugStubConfigurationClass returns the class object for _VZForwardingDebugStubConfiguration.
func GetVZForwardingDebugStubConfigurationClass() VZForwardingDebugStubConfigurationClass {
	return getVZForwardingDebugStubConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZForwardingDebugStubConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZForwardingDebugStubConfigurationClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZForwardingDebugStubConfigurationClass) Alloc() VZForwardingDebugStubConfiguration {
	rv := objc.SendIfResponds[VZForwardingDebugStubConfiguration](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZForwardingDebugStubConfiguration._initWithDebugStub]
type VZForwardingDebugStubConfiguration struct {
	VZDebugStubConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZForwardingDebugStubConfigurationFromID constructs a [VZForwardingDebugStubConfiguration] from an objc.ID.
func VZForwardingDebugStubConfigurationFromID(id objc.ID) VZForwardingDebugStubConfiguration {
	return VZForwardingDebugStubConfiguration{VZDebugStubConfiguration: VZDebugStubConfigurationFromID(id)}
}

// Ensure VZForwardingDebugStubConfiguration implements IVZForwardingDebugStubConfiguration.
var _ IVZForwardingDebugStubConfiguration = VZForwardingDebugStubConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZForwardingDebugStubConfiguration] class.
//
// # Methods
//
//   - [IVZForwardingDebugStubConfiguration._initWithDebugStub]
type IVZForwardingDebugStubConfiguration interface {
	IVZDebugStubConfiguration

	// Topic: Methods

	_initWithDebugStub(stub *DebugStub) objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZForwardingDebugStubConfiguration) Init() VZForwardingDebugStubConfiguration {
	rv := objc.SendIfResponds[VZForwardingDebugStubConfiguration](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZForwardingDebugStubConfiguration) Autorelease() VZForwardingDebugStubConfiguration {
	rv := objc.SendIfResponds[VZForwardingDebugStubConfiguration](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZForwardingDebugStubConfiguration creates a new VZForwardingDebugStubConfiguration instance.
func NewVZForwardingDebugStubConfiguration() VZForwardingDebugStubConfiguration {
	class := getVZForwardingDebugStubConfigurationClass()
	rv := objc.SendIfResponds[VZForwardingDebugStubConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZForwardingDebugStubConfiguration) _initWithDebugStub(stub *DebugStub) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithDebugStub:"), unsafe.Pointer(stub))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithDebugStub is an exported wrapper for the private method _initWithDebugStub.
func (v VZForwardingDebugStubConfiguration) InitWithDebugStub(stub *DebugStub) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithDebugStub:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithDebugStub:"}
		return nil, err
	}
	return v._initWithDebugStub(stub), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithDebugStub reports whether the receiver responds to the private selector _initWithDebugStub:.
func (v VZForwardingDebugStubConfiguration) CanInitWithDebugStub() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithDebugStub:"))
}
