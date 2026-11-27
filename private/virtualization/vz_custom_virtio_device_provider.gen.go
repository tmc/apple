// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCustomVirtioDeviceProvider] class.
var (
	_VZCustomVirtioDeviceProviderClass     VZCustomVirtioDeviceProviderClass
	_VZCustomVirtioDeviceProviderClassOnce sync.Once
)

func getVZCustomVirtioDeviceProviderClass() VZCustomVirtioDeviceProviderClass {
	_VZCustomVirtioDeviceProviderClassOnce.Do(func() {
		_VZCustomVirtioDeviceProviderClass = VZCustomVirtioDeviceProviderClass{class: objc.GetClass("_VZCustomVirtioDeviceProvider")}
	})
	return _VZCustomVirtioDeviceProviderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCustomVirtioDeviceProviderClass returns the class object for _VZCustomVirtioDeviceProvider.
func GetVZCustomVirtioDeviceProviderClass() VZCustomVirtioDeviceProviderClass {
	return getVZCustomVirtioDeviceProviderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCustomVirtioDeviceProviderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCustomVirtioDeviceProviderClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCustomVirtioDeviceProviderClass) Alloc() VZCustomVirtioDeviceProvider {
	rv := objc.SendIfResponds[VZCustomVirtioDeviceProvider](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCustomVirtioDeviceProvider._init]
type VZCustomVirtioDeviceProvider struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCustomVirtioDeviceProviderFromID constructs a [VZCustomVirtioDeviceProvider] from an objc.ID.
func VZCustomVirtioDeviceProviderFromID(id objc.ID) VZCustomVirtioDeviceProvider {
	return VZCustomVirtioDeviceProvider{objectivec.Object{ID: id}}
}

// Ensure VZCustomVirtioDeviceProvider implements IVZCustomVirtioDeviceProvider.
var _ IVZCustomVirtioDeviceProvider = VZCustomVirtioDeviceProvider{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCustomVirtioDeviceProvider] class.
//
// # Methods
//
//   - [IVZCustomVirtioDeviceProvider._init]
type IVZCustomVirtioDeviceProvider interface {
	objectivec.IObject

	// Topic: Methods

	_init() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCustomVirtioDeviceProvider) Init() VZCustomVirtioDeviceProvider {
	rv := objc.SendIfResponds[VZCustomVirtioDeviceProvider](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCustomVirtioDeviceProvider) Autorelease() VZCustomVirtioDeviceProvider {
	rv := objc.SendIfResponds[VZCustomVirtioDeviceProvider](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCustomVirtioDeviceProvider creates a new VZCustomVirtioDeviceProvider instance.
func NewVZCustomVirtioDeviceProvider() VZCustomVirtioDeviceProvider {
	class := getVZCustomVirtioDeviceProviderClass()
	rv := objc.SendIfResponds[VZCustomVirtioDeviceProvider](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZCustomVirtioDeviceProvider) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
