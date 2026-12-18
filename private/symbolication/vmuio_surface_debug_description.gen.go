// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUIOSurfaceDebugDescription] class.
var (
	_VMUIOSurfaceDebugDescriptionClass     VMUIOSurfaceDebugDescriptionClass
	_VMUIOSurfaceDebugDescriptionClassOnce sync.Once
)

func getVMUIOSurfaceDebugDescriptionClass() VMUIOSurfaceDebugDescriptionClass {
	_VMUIOSurfaceDebugDescriptionClassOnce.Do(func() {
		_VMUIOSurfaceDebugDescriptionClass = VMUIOSurfaceDebugDescriptionClass{class: objc.GetClass("VMUIOSurfaceDebugDescription")}
	})
	return _VMUIOSurfaceDebugDescriptionClass
}

// GetVMUIOSurfaceDebugDescriptionClass returns the class object for VMUIOSurfaceDebugDescription.
func GetVMUIOSurfaceDebugDescriptionClass() VMUIOSurfaceDebugDescriptionClass {
	return getVMUIOSurfaceDebugDescriptionClass()
}

type VMUIOSurfaceDebugDescriptionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUIOSurfaceDebugDescriptionClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUIOSurfaceDebugDescriptionClass) Alloc() VMUIOSurfaceDebugDescription {
	rv := objc.SendIfResponds[VMUIOSurfaceDebugDescription](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUIOSurfaceDebugDescription.AllocationSize]
//   - [VMUIOSurfaceDebugDescription.DirtySize]
//   - [VMUIOSurfaceDebugDescription.Height]
//   - [VMUIOSurfaceDebugDescription.Name]
//   - [VMUIOSurfaceDebugDescription.PixelFormat]
//   - [VMUIOSurfaceDebugDescription.PixelFormatString]
//   - [VMUIOSurfaceDebugDescription.ResidentSize]
//   - [VMUIOSurfaceDebugDescription.SurfaceID]
//   - [VMUIOSurfaceDebugDescription.VirtualAddress]
//   - [VMUIOSurfaceDebugDescription.Width]
//   - [VMUIOSurfaceDebugDescription.InitWithVirtualAddressAllocationSizeSurfaceIDPixelFormatPixelFormatStringWidthHeightDirtySizeResidentSizeName]
type VMUIOSurfaceDebugDescription struct {
	objectivec.Object
}

// VMUIOSurfaceDebugDescriptionFromID constructs a [VMUIOSurfaceDebugDescription] from an objc.ID.
func VMUIOSurfaceDebugDescriptionFromID(id objc.ID) VMUIOSurfaceDebugDescription {
	return VMUIOSurfaceDebugDescription{objectivec.Object{ID: id}}
}

// Ensure VMUIOSurfaceDebugDescription implements IVMUIOSurfaceDebugDescription.
var _ IVMUIOSurfaceDebugDescription = VMUIOSurfaceDebugDescription{}

// An interface definition for the [VMUIOSurfaceDebugDescription] class.
//
// # Methods
//
//   - [IVMUIOSurfaceDebugDescription.AllocationSize]
//   - [IVMUIOSurfaceDebugDescription.DirtySize]
//   - [IVMUIOSurfaceDebugDescription.Height]
//   - [IVMUIOSurfaceDebugDescription.Name]
//   - [IVMUIOSurfaceDebugDescription.PixelFormat]
//   - [IVMUIOSurfaceDebugDescription.PixelFormatString]
//   - [IVMUIOSurfaceDebugDescription.ResidentSize]
//   - [IVMUIOSurfaceDebugDescription.SurfaceID]
//   - [IVMUIOSurfaceDebugDescription.VirtualAddress]
//   - [IVMUIOSurfaceDebugDescription.Width]
//   - [IVMUIOSurfaceDebugDescription.InitWithVirtualAddressAllocationSizeSurfaceIDPixelFormatPixelFormatStringWidthHeightDirtySizeResidentSizeName]
type IVMUIOSurfaceDebugDescription interface {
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
	InitWithVirtualAddressAllocationSizeSurfaceIDPixelFormatPixelFormatStringWidthHeightDirtySizeResidentSizeName(address uint64, size uint64, id uint32, format uint32, string_ objectivec.IObject, width uint64, height uint64, size2 uint64, size3 uint64, name objectivec.IObject) VMUIOSurfaceDebugDescription
}

// Init initializes the instance.
func (v VMUIOSurfaceDebugDescription) Init() VMUIOSurfaceDebugDescription {
	rv := objc.SendIfResponds[VMUIOSurfaceDebugDescription](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUIOSurfaceDebugDescription) Autorelease() VMUIOSurfaceDebugDescription {
	rv := objc.SendIfResponds[VMUIOSurfaceDebugDescription](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUIOSurfaceDebugDescription creates a new VMUIOSurfaceDebugDescription instance.
func NewVMUIOSurfaceDebugDescription() VMUIOSurfaceDebugDescription {
	class := getVMUIOSurfaceDebugDescriptionClass()
	rv := objc.SendIfResponds[VMUIOSurfaceDebugDescription](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUIOSurfaceDebugDescriptionWithVirtualAddressAllocationSizeSurfaceIDPixelFormatPixelFormatStringWidthHeightDirtySizeResidentSizeName(address uint64, size uint64, id uint32, format uint32, string_ objectivec.IObject, width uint64, height uint64, size2 uint64, size3 uint64, name objectivec.IObject) VMUIOSurfaceDebugDescription {
	instance := getVMUIOSurfaceDebugDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVirtualAddress:allocationSize:surfaceID:pixelFormat:pixelFormatString:width:height:dirtySize:residentSize:name:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUIOSurfaceDebugDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVirtualAddress:allocationSize:surfaceID:pixelFormat:pixelFormatString:width:height:dirtySize:residentSize:name:"), address, size, id, format, string_, width, height, size2, size3, name)
	return VMUIOSurfaceDebugDescriptionFromID(rv)
}

func (v VMUIOSurfaceDebugDescription) InitWithVirtualAddressAllocationSizeSurfaceIDPixelFormatPixelFormatStringWidthHeightDirtySizeResidentSizeName(address uint64, size uint64, id uint32, format uint32, string_ objectivec.IObject, width uint64, height uint64, size2 uint64, size3 uint64, name objectivec.IObject) VMUIOSurfaceDebugDescription {
	rv := objc.SendIfResponds[VMUIOSurfaceDebugDescription](v.ID, objc.Sel("initWithVirtualAddress:allocationSize:surfaceID:pixelFormat:pixelFormatString:width:height:dirtySize:residentSize:name:"), address, size, id, format, string_, width, height, size2, size3, name)
	return rv
}

func (v VMUIOSurfaceDebugDescription) AllocationSize() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("allocationSize"))
	return rv
}
func (v VMUIOSurfaceDebugDescription) DirtySize() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("dirtySize"))
	return rv
}
func (v VMUIOSurfaceDebugDescription) Height() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("height"))
	return rv
}
func (v VMUIOSurfaceDebugDescription) Name() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUIOSurfaceDebugDescription) PixelFormat() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("pixelFormat"))
	return rv
}
func (v VMUIOSurfaceDebugDescription) PixelFormatString() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("pixelFormatString"))
	return foundation.NSStringFromID(rv).String()
}
func (v VMUIOSurfaceDebugDescription) ResidentSize() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("residentSize"))
	return rv
}
func (v VMUIOSurfaceDebugDescription) SurfaceID() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("surfaceID"))
	return rv
}
func (v VMUIOSurfaceDebugDescription) VirtualAddress() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("virtualAddress"))
	return rv
}
func (v VMUIOSurfaceDebugDescription) Width() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("width"))
	return rv
}
