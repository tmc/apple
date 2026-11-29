// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZMemory] class.
var (
	_VZMemoryClass     VZMemoryClass
	_VZMemoryClassOnce sync.Once
)

func getVZMemoryClass() VZMemoryClass {
	_VZMemoryClassOnce.Do(func() {
		_VZMemoryClass = VZMemoryClass{class: objc.GetClass("_VZMemory")}
	})
	return _VZMemoryClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMemoryClass returns the class object for _VZMemory.
func GetVZMemoryClass() VZMemoryClass {
	return getVZMemoryClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMemoryClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMemoryClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZMemoryClass) Alloc() VZMemory {
	rv := objc.SendIfResponds[VZMemory](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZMemory.Length]
//   - [VZMemory.MutableBytes]
//   - [VZMemory.PhysicalAddress]
type VZMemory struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMemoryFromID constructs a [VZMemory] from an objc.ID.
func VZMemoryFromID(id objc.ID) VZMemory {
	return VZMemory{objectivec.Object{ID: id}}
}

// Ensure VZMemory implements IVZMemory.
var _ IVZMemory = VZMemory{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZMemory] class.
//
// # Methods
//
//   - [IVZMemory.Length]
//   - [IVZMemory.MutableBytes]
//   - [IVZMemory.PhysicalAddress]
type IVZMemory interface {
	objectivec.IObject

	// Topic: Methods

	Length() uint64
	MutableBytes() unsafe.Pointer
	PhysicalAddress() uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZMemory) Init() VZMemory {
	rv := objc.SendIfResponds[VZMemory](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZMemory) Autorelease() VZMemory {
	rv := objc.SendIfResponds[VZMemory](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZMemory creates a new VZMemory instance.
func NewVZMemory() VZMemory {
	class := getVZMemoryClass()
	rv := objc.SendIfResponds[VZMemory](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMemory) Length() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("length"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMemory) MutableBytes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("mutableBytes"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMemory) PhysicalAddress() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("physicalAddress"))
	return rv
}
