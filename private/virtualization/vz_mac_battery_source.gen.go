// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMacBatterySource] class.
var (
	_VZMacBatterySourceClass     VZMacBatterySourceClass
	_VZMacBatterySourceClassOnce sync.Once
)

func getVZMacBatterySourceClass() VZMacBatterySourceClass {
	_VZMacBatterySourceClassOnce.Do(func() {
		_VZMacBatterySourceClass = VZMacBatterySourceClass{class: objc.GetClass("_VZMacBatterySource")}
	})
	return _VZMacBatterySourceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacBatterySourceClass returns the class object for _VZMacBatterySource.
func GetVZMacBatterySourceClass() VZMacBatterySourceClass {
	return getVZMacBatterySourceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacBatterySourceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacBatterySourceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMacBatterySourceClass) Alloc() VZMacBatterySource {
	rv := objc.SendIfResponds[VZMacBatterySource](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMacBatterySource._init]
//   - [VZMacBatterySource.RegisterObserver]
//   - [VZMacBatterySource.UnregisterObserver]
//   - [VZMacBatterySource.DebugDescription]
//   - [VZMacBatterySource.Description]
//   - [VZMacBatterySource.Hash]
//   - [VZMacBatterySource.Superclass]
type VZMacBatterySource struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacBatterySourceFromID constructs a [VZMacBatterySource] from an objc.ID.
func VZMacBatterySourceFromID(id objc.ID) VZMacBatterySource {
	return VZMacBatterySource{objectivec.Object{ID: id}}
}

// Ensure VZMacBatterySource implements IVZMacBatterySource.
var _ IVZMacBatterySource = VZMacBatterySource{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMacBatterySource] class.
//
// # Methods
//
//   - [IVZMacBatterySource._init]
//   - [IVZMacBatterySource.RegisterObserver]
//   - [IVZMacBatterySource.UnregisterObserver]
//   - [IVZMacBatterySource.DebugDescription]
//   - [IVZMacBatterySource.Description]
//   - [IVZMacBatterySource.Hash]
//   - [IVZMacBatterySource.Superclass]
type IVZMacBatterySource interface {
	objectivec.IObject

	// Topic: Methods

	_init() objectivec.IObject
	RegisterObserver(observer objectivec.IObject)
	UnregisterObserver(observer objectivec.IObject)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMacBatterySource) Init() VZMacBatterySource {
	rv := objc.SendIfResponds[VZMacBatterySource](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMacBatterySource) Autorelease() VZMacBatterySource {
	rv := objc.SendIfResponds[VZMacBatterySource](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMacBatterySource creates a new VZMacBatterySource instance.
func NewVZMacBatterySource() VZMacBatterySource {
	class := getVZMacBatterySourceClass()
	rv := objc.SendIfResponds[VZMacBatterySource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VZMacBatterySource) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatterySource) RegisterObserver(observer objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("registerObserver:"), observer)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatterySource) UnregisterObserver(observer objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("unregisterObserver:"), observer)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatterySource) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatterySource) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatterySource) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacBatterySource) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
