// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCustomMMIODeviceProvider] class.
var (
	_VZCustomMMIODeviceProviderClass     VZCustomMMIODeviceProviderClass
	_VZCustomMMIODeviceProviderClassOnce sync.Once
)

func getVZCustomMMIODeviceProviderClass() VZCustomMMIODeviceProviderClass {
	_VZCustomMMIODeviceProviderClassOnce.Do(func() {
		_VZCustomMMIODeviceProviderClass = VZCustomMMIODeviceProviderClass{class: objc.GetClass("_VZCustomMMIODeviceProvider")}
	})
	return _VZCustomMMIODeviceProviderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCustomMMIODeviceProviderClass returns the class object for _VZCustomMMIODeviceProvider.
func GetVZCustomMMIODeviceProviderClass() VZCustomMMIODeviceProviderClass {
	return getVZCustomMMIODeviceProviderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCustomMMIODeviceProviderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCustomMMIODeviceProviderClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCustomMMIODeviceProviderClass) Alloc() VZCustomMMIODeviceProvider {
	rv := objc.SendIfResponds[VZCustomMMIODeviceProvider](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCustomMMIODeviceProvider._init]
//   - [VZCustomMMIODeviceProvider.DebugDescription]
//   - [VZCustomMMIODeviceProvider.Description]
//   - [VZCustomMMIODeviceProvider.Hash]
//   - [VZCustomMMIODeviceProvider.Superclass]
type VZCustomMMIODeviceProvider struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCustomMMIODeviceProviderFromID constructs a [VZCustomMMIODeviceProvider] from an objc.ID.
func VZCustomMMIODeviceProviderFromID(id objc.ID) VZCustomMMIODeviceProvider {
	return VZCustomMMIODeviceProvider{objectivec.Object{ID: id}}
}

// Ensure VZCustomMMIODeviceProvider implements IVZCustomMMIODeviceProvider.
var _ IVZCustomMMIODeviceProvider = VZCustomMMIODeviceProvider{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCustomMMIODeviceProvider] class.
//
// # Methods
//
//   - [IVZCustomMMIODeviceProvider._init]
//   - [IVZCustomMMIODeviceProvider.DebugDescription]
//   - [IVZCustomMMIODeviceProvider.Description]
//   - [IVZCustomMMIODeviceProvider.Hash]
//   - [IVZCustomMMIODeviceProvider.Superclass]
type IVZCustomMMIODeviceProvider interface {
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
func (v VZCustomMMIODeviceProvider) Init() VZCustomMMIODeviceProvider {
	rv := objc.SendIfResponds[VZCustomMMIODeviceProvider](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCustomMMIODeviceProvider) Autorelease() VZCustomMMIODeviceProvider {
	rv := objc.SendIfResponds[VZCustomMMIODeviceProvider](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCustomMMIODeviceProvider creates a new VZCustomMMIODeviceProvider instance.
func NewVZCustomMMIODeviceProvider() VZCustomMMIODeviceProvider {
	class := getVZCustomMMIODeviceProviderClass()
	rv := objc.SendIfResponds[VZCustomMMIODeviceProvider](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZCustomMMIODeviceProvider) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceProvider) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceProvider) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceProvider) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomMMIODeviceProvider) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
