// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMMIORegion] class.
var (
	_VZMMIORegionClass     VZMMIORegionClass
	_VZMMIORegionClassOnce sync.Once
)

func getVZMMIORegionClass() VZMMIORegionClass {
	_VZMMIORegionClassOnce.Do(func() {
		_VZMMIORegionClass = VZMMIORegionClass{class: objc.GetClass("_VZMMIORegion")}
	})
	return _VZMMIORegionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMMIORegionClass returns the class object for _VZMMIORegion.
func GetVZMMIORegionClass() VZMMIORegionClass {
	return getVZMMIORegionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMMIORegionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMMIORegionClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMMIORegionClass) Alloc() VZMMIORegion {
	rv := objc.SendIfResponds[VZMMIORegion](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMMIORegion.BaseAddress]
//   - [VZMMIORegion.Length]
//   - [VZMMIORegion.WriteSynchronously]
//   - [VZMMIORegion.InitWithBaseAddressLength]
//   - [VZMMIORegion.InitWithBaseAddressLengthWriteSynchronously]
//   - [VZMMIORegion.DebugDescription]
//   - [VZMMIORegion.Description]
//   - [VZMMIORegion.Hash]
//   - [VZMMIORegion.Superclass]
type VZMMIORegion struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMMIORegionFromID constructs a [VZMMIORegion] from an objc.ID.
func VZMMIORegionFromID(id objc.ID) VZMMIORegion {
	return VZMMIORegion{objectivec.Object{ID: id}}
}

// Ensure VZMMIORegion implements IVZMMIORegion.
var _ IVZMMIORegion = VZMMIORegion{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMMIORegion] class.
//
// # Methods
//
//   - [IVZMMIORegion.BaseAddress]
//   - [IVZMMIORegion.Length]
//   - [IVZMMIORegion.WriteSynchronously]
//   - [IVZMMIORegion.InitWithBaseAddressLength]
//   - [IVZMMIORegion.InitWithBaseAddressLengthWriteSynchronously]
//   - [IVZMMIORegion.DebugDescription]
//   - [IVZMMIORegion.Description]
//   - [IVZMMIORegion.Hash]
//   - [IVZMMIORegion.Superclass]
type IVZMMIORegion interface {
	objectivec.IObject

	// Topic: Methods

	BaseAddress() uint64
	Length() uint64
	WriteSynchronously() bool
	InitWithBaseAddressLength(address uint64, length uint64) VZMMIORegion
	InitWithBaseAddressLengthWriteSynchronously(address uint64, length uint64, synchronously bool) VZMMIORegion
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMMIORegion) Init() VZMMIORegion {
	rv := objc.SendIfResponds[VZMMIORegion](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMMIORegion) Autorelease() VZMMIORegion {
	rv := objc.SendIfResponds[VZMMIORegion](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMMIORegion creates a new VZMMIORegion instance.
func NewVZMMIORegion() VZMMIORegion {
	class := getVZMMIORegionClass()
	rv := objc.SendIfResponds[VZMMIORegion](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZMMIORegionWithBaseAddressLength(address uint64, length uint64) VZMMIORegion {
	instance := getVZMMIORegionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseAddress:length:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZMMIORegion{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseAddress:length:"), address, length)
	return VZMMIORegionFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZMMIORegionWithBaseAddressLengthWriteSynchronously(address uint64, length uint64, synchronously bool) VZMMIORegion {
	instance := getVZMMIORegionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseAddress:length:writeSynchronously:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZMMIORegion{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseAddress:length:writeSynchronously:"), address, length, synchronously)
	return VZMMIORegionFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMMIORegion) InitWithBaseAddressLength(address uint64, length uint64) VZMMIORegion {
	rv := objc.SendIfResponds[VZMMIORegion](v.ID, objc.Sel("initWithBaseAddress:length:"), address, length)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMMIORegion) InitWithBaseAddressLengthWriteSynchronously(address uint64, length uint64, synchronously bool) VZMMIORegion {
	rv := objc.SendIfResponds[VZMMIORegion](v.ID, objc.Sel("initWithBaseAddress:length:writeSynchronously:"), address, length, synchronously)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMMIORegion) BaseAddress() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("baseAddress"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMMIORegion) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMMIORegion) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMMIORegion) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMMIORegion) Length() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("length"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMMIORegion) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMMIORegion) WriteSynchronously() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("writeSynchronously"))
	return rv
}
