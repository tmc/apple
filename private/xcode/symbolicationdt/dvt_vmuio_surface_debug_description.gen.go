// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUIOSurfaceDebugDescription] class.
var (
	_DvtVMUIOSurfaceDebugDescriptionClass     DvtVMUIOSurfaceDebugDescriptionClass
	_DvtVMUIOSurfaceDebugDescriptionClassOnce sync.Once
)

func getDvtVMUIOSurfaceDebugDescriptionClass() DvtVMUIOSurfaceDebugDescriptionClass {
	_DvtVMUIOSurfaceDebugDescriptionClassOnce.Do(func() {
		_DvtVMUIOSurfaceDebugDescriptionClass = DvtVMUIOSurfaceDebugDescriptionClass{class: objc.GetClass("DVT_VMUIOSurfaceDebugDescription")}
	})
	return _DvtVMUIOSurfaceDebugDescriptionClass
}

// GetDvtVMUIOSurfaceDebugDescriptionClass returns the class object for DVT_VMUIOSurfaceDebugDescription.
func GetDvtVMUIOSurfaceDebugDescriptionClass() DvtVMUIOSurfaceDebugDescriptionClass {
	return getDvtVMUIOSurfaceDebugDescriptionClass()
}

type DvtVMUIOSurfaceDebugDescriptionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUIOSurfaceDebugDescriptionClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUIOSurfaceDebugDescriptionClass) Alloc() DvtVMUIOSurfaceDebugDescription {
	rv := objc.SendIfResponds[DvtVMUIOSurfaceDebugDescription](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUIOSurfaceDebugDescription.AllocationSize]
//   - [DvtVMUIOSurfaceDebugDescription.DirtySize]
//   - [DvtVMUIOSurfaceDebugDescription.Height]
//   - [DvtVMUIOSurfaceDebugDescription.Name]
//   - [DvtVMUIOSurfaceDebugDescription.PixelFormat]
//   - [DvtVMUIOSurfaceDebugDescription.PixelFormatString]
//   - [DvtVMUIOSurfaceDebugDescription.ResidentSize]
//   - [DvtVMUIOSurfaceDebugDescription.SurfaceID]
//   - [DvtVMUIOSurfaceDebugDescription.VirtualAddress]
//   - [DvtVMUIOSurfaceDebugDescription.Width]
//   - [DvtVMUIOSurfaceDebugDescription.InitWithVirtualAddressAllocationSizeSurfaceIDPixelFormatPixelFormatStringWidthHeightDirtySizeResidentSizeName]
type DvtVMUIOSurfaceDebugDescription struct {
	objectivec.Object
}

// DvtVMUIOSurfaceDebugDescriptionFromID constructs a [DvtVMUIOSurfaceDebugDescription] from an objc.ID.
func DvtVMUIOSurfaceDebugDescriptionFromID(id objc.ID) DvtVMUIOSurfaceDebugDescription {
	return DvtVMUIOSurfaceDebugDescription{objectivec.Object{ID: id}}
}

// DVT_VMUIOSurfaceDebugDescriptionFromID is an alias for [DvtVMUIOSurfaceDebugDescriptionFromID] for cross-framework compatibility.
func DVT_VMUIOSurfaceDebugDescriptionFromID(id objc.ID) DvtVMUIOSurfaceDebugDescription {
	return DvtVMUIOSurfaceDebugDescriptionFromID(id)
}

// Ensure DvtVMUIOSurfaceDebugDescription implements IDvtVMUIOSurfaceDebugDescription.
var _ IDvtVMUIOSurfaceDebugDescription = DvtVMUIOSurfaceDebugDescription{}

// An interface definition for the [DvtVMUIOSurfaceDebugDescription] class.
//
// # Methods
//
//   - [IDvtVMUIOSurfaceDebugDescription.AllocationSize]
//   - [IDvtVMUIOSurfaceDebugDescription.DirtySize]
//   - [IDvtVMUIOSurfaceDebugDescription.Height]
//   - [IDvtVMUIOSurfaceDebugDescription.Name]
//   - [IDvtVMUIOSurfaceDebugDescription.PixelFormat]
//   - [IDvtVMUIOSurfaceDebugDescription.PixelFormatString]
//   - [IDvtVMUIOSurfaceDebugDescription.ResidentSize]
//   - [IDvtVMUIOSurfaceDebugDescription.SurfaceID]
//   - [IDvtVMUIOSurfaceDebugDescription.VirtualAddress]
//   - [IDvtVMUIOSurfaceDebugDescription.Width]
//   - [IDvtVMUIOSurfaceDebugDescription.InitWithVirtualAddressAllocationSizeSurfaceIDPixelFormatPixelFormatStringWidthHeightDirtySizeResidentSizeName]
type IDvtVMUIOSurfaceDebugDescription interface {
	objectivec.IObject

	// Topic: Methods

	AllocationSize() uint64
	DirtySize() uint64
	Height() uint64
	Name() string
	PixelFormat() uint32
	PixelFormatString() string
	ResidentSize() uint64
	SurfaceID() uint32
	VirtualAddress() uint64
	Width() uint64
	InitWithVirtualAddressAllocationSizeSurfaceIDPixelFormatPixelFormatStringWidthHeightDirtySizeResidentSizeName(address uint64, size uint64, id uint32, format uint32, string_ objectivec.IObject, width uint64, height uint64, size2 uint64, size3 uint64, name objectivec.IObject) DvtVMUIOSurfaceDebugDescription
}

// Init initializes the instance.
func (d DvtVMUIOSurfaceDebugDescription) Init() DvtVMUIOSurfaceDebugDescription {
	rv := objc.SendIfResponds[DvtVMUIOSurfaceDebugDescription](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUIOSurfaceDebugDescription) Autorelease() DvtVMUIOSurfaceDebugDescription {
	rv := objc.SendIfResponds[DvtVMUIOSurfaceDebugDescription](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUIOSurfaceDebugDescription creates a new DvtVMUIOSurfaceDebugDescription instance.
func NewDvtVMUIOSurfaceDebugDescription() DvtVMUIOSurfaceDebugDescription {
	class := getDvtVMUIOSurfaceDebugDescriptionClass()
	rv := objc.SendIfResponds[DvtVMUIOSurfaceDebugDescription](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUIOSurfaceDebugDescriptionWithVirtualAddressAllocationSizeSurfaceIDPixelFormatPixelFormatStringWidthHeightDirtySizeResidentSizeName(address uint64, size uint64, id uint32, format uint32, string_ objectivec.IObject, width uint64, height uint64, size2 uint64, size3 uint64, name objectivec.IObject) DvtVMUIOSurfaceDebugDescription {
	instance := getDvtVMUIOSurfaceDebugDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVirtualAddress:allocationSize:surfaceID:pixelFormat:pixelFormatString:width:height:dirtySize:residentSize:name:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUIOSurfaceDebugDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVirtualAddress:allocationSize:surfaceID:pixelFormat:pixelFormatString:width:height:dirtySize:residentSize:name:"), address, size, id, format, string_, width, height, size2, size3, name)
	return DvtVMUIOSurfaceDebugDescriptionFromID(rv)
}

func (d DvtVMUIOSurfaceDebugDescription) InitWithVirtualAddressAllocationSizeSurfaceIDPixelFormatPixelFormatStringWidthHeightDirtySizeResidentSizeName(address uint64, size uint64, id uint32, format uint32, string_ objectivec.IObject, width uint64, height uint64, size2 uint64, size3 uint64, name objectivec.IObject) DvtVMUIOSurfaceDebugDescription {
	rv := objc.SendIfResponds[DvtVMUIOSurfaceDebugDescription](d.ID, objc.Sel("initWithVirtualAddress:allocationSize:surfaceID:pixelFormat:pixelFormatString:width:height:dirtySize:residentSize:name:"), address, size, id, format, string_, width, height, size2, size3, name)
	return rv
}

func (d DvtVMUIOSurfaceDebugDescription) AllocationSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("allocationSize"))
	return rv
}
func (d DvtVMUIOSurfaceDebugDescription) DirtySize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("dirtySize"))
	return rv
}
func (d DvtVMUIOSurfaceDebugDescription) Height() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("height"))
	return rv
}
func (d DvtVMUIOSurfaceDebugDescription) Name() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUIOSurfaceDebugDescription) PixelFormat() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("pixelFormat"))
	return rv
}
func (d DvtVMUIOSurfaceDebugDescription) PixelFormatString() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pixelFormatString"))
	return foundation.NSStringFromID(rv).String()
}
func (d DvtVMUIOSurfaceDebugDescription) ResidentSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("residentSize"))
	return rv
}
func (d DvtVMUIOSurfaceDebugDescription) SurfaceID() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("surfaceID"))
	return rv
}
func (d DvtVMUIOSurfaceDebugDescription) VirtualAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("virtualAddress"))
	return rv
}
func (d DvtVMUIOSurfaceDebugDescription) Width() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("width"))
	return rv
}
