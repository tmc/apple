// Code generated from Apple documentation for iogpu. DO NOT EDIT.

package iogpu

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [IOGPUMetalResourceStateCommandEncoder] class.
var (
	_IOGPUMetalResourceStateCommandEncoderClass     IOGPUMetalResourceStateCommandEncoderClass
	_IOGPUMetalResourceStateCommandEncoderClassOnce sync.Once
)

func getIOGPUMetalResourceStateCommandEncoderClass() IOGPUMetalResourceStateCommandEncoderClass {
	_IOGPUMetalResourceStateCommandEncoderClassOnce.Do(func() {
		_IOGPUMetalResourceStateCommandEncoderClass = IOGPUMetalResourceStateCommandEncoderClass{class: objc.GetClass("IOGPUMetalResourceStateCommandEncoder")}
	})
	return _IOGPUMetalResourceStateCommandEncoderClass
}

// GetIOGPUMetalResourceStateCommandEncoderClass returns the class object for IOGPUMetalResourceStateCommandEncoder.
func GetIOGPUMetalResourceStateCommandEncoderClass() IOGPUMetalResourceStateCommandEncoderClass {
	return getIOGPUMetalResourceStateCommandEncoderClass()
}

type IOGPUMetalResourceStateCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ic IOGPUMetalResourceStateCommandEncoderClass) Class() objc.Class {
	return ic.class
}

// Alloc allocates memory for a new instance of the class.
func (ic IOGPUMetalResourceStateCommandEncoderClass) Alloc() IOGPUMetalResourceStateCommandEncoder {
	rv := objc.SendIfResponds[IOGPUMetalResourceStateCommandEncoder](objc.ID(ic.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [IOGPUMetalResourceStateCommandEncoder.GetType]
//   - [IOGPUMetalResourceStateCommandEncoder.UpdateTextureMappingModeIndirectBufferIndirectBufferOffset]
//   - [IOGPUMetalResourceStateCommandEncoder.UpdateTextureMappingsModeRegionsMipLevelsSlicesNumRegions]
type IOGPUMetalResourceStateCommandEncoder struct {
	IOGPUMetalCommandEncoder
}

// IOGPUMetalResourceStateCommandEncoderFromID constructs a [IOGPUMetalResourceStateCommandEncoder] from an objc.ID.
func IOGPUMetalResourceStateCommandEncoderFromID(id objc.ID) IOGPUMetalResourceStateCommandEncoder {
	return IOGPUMetalResourceStateCommandEncoder{IOGPUMetalCommandEncoder: IOGPUMetalCommandEncoderFromID(id)}
}

// Ensure IOGPUMetalResourceStateCommandEncoder implements IIOGPUMetalResourceStateCommandEncoder.
var _ IIOGPUMetalResourceStateCommandEncoder = IOGPUMetalResourceStateCommandEncoder{}

// An interface definition for the [IOGPUMetalResourceStateCommandEncoder] class.
//
// # Methods
//
//   - [IIOGPUMetalResourceStateCommandEncoder.GetType]
//   - [IIOGPUMetalResourceStateCommandEncoder.UpdateTextureMappingModeIndirectBufferIndirectBufferOffset]
//   - [IIOGPUMetalResourceStateCommandEncoder.UpdateTextureMappingsModeRegionsMipLevelsSlicesNumRegions]
type IIOGPUMetalResourceStateCommandEncoder interface {
	IIOGPUMetalCommandEncoder

	// Topic: Methods

	GetType() uint64
	UpdateTextureMappingModeIndirectBufferIndirectBufferOffset(mapping objectivec.IObject, mode uint64, buffer objectivec.IObject, offset uint64)
	UpdateTextureMappingsModeRegionsMipLevelsSlicesNumRegions(mappings objectivec.IObject, mode uint64, regions unsafe.Pointer, levels *uint64, slices *uint64, regions2 uint64)
}

// Init initializes the instance.
func (i IOGPUMetalResourceStateCommandEncoder) Init() IOGPUMetalResourceStateCommandEncoder {
	rv := objc.SendIfResponds[IOGPUMetalResourceStateCommandEncoder](i.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (i IOGPUMetalResourceStateCommandEncoder) Autorelease() IOGPUMetalResourceStateCommandEncoder {
	rv := objc.SendIfResponds[IOGPUMetalResourceStateCommandEncoder](i.ID, objc.Sel("autorelease"))
	return rv
}

// NewIOGPUMetalResourceStateCommandEncoder creates a new IOGPUMetalResourceStateCommandEncoder instance.
func NewIOGPUMetalResourceStateCommandEncoder() IOGPUMetalResourceStateCommandEncoder {
	class := getIOGPUMetalResourceStateCommandEncoderClass()
	rv := objc.SendIfResponds[IOGPUMetalResourceStateCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewIOGPUMetalResourceStateCommandEncoderWithCommandBuffer(buffer objectivec.IObject) IOGPUMetalResourceStateCommandEncoder {
	instance := getIOGPUMetalResourceStateCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return IOGPUMetalResourceStateCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:"), buffer)
	return IOGPUMetalResourceStateCommandEncoderFromID(rv)
}

func (i IOGPUMetalResourceStateCommandEncoder) GetType() uint64 {
	rv := objc.SendIfResponds[uint64](i.ID, objc.Sel("getType"))
	return rv
}
func (i IOGPUMetalResourceStateCommandEncoder) UpdateTextureMappingModeIndirectBufferIndirectBufferOffset(mapping objectivec.IObject, mode uint64, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](i.ID, objc.Sel("updateTextureMapping:mode:indirectBuffer:indirectBufferOffset:"), mapping, mode, buffer, offset)
}
func (i IOGPUMetalResourceStateCommandEncoder) UpdateTextureMappingsModeRegionsMipLevelsSlicesNumRegions(mappings objectivec.IObject, mode uint64, regions unsafe.Pointer, levels *uint64, slices *uint64, regions2 uint64) {
	objc.SendIfResponds[struct{}](i.ID, objc.Sel("updateTextureMappings:mode:regions:mipLevels:slices:numRegions:"), mappings, mode, regions, unsafe.Pointer(levels), unsafe.Pointer(slices), regions2)
}
