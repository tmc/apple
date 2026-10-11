// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLDeserializerComputeDecoder] class.
var (
	_MTLDeserializerComputeDecoderClass     MTLDeserializerComputeDecoderClass
	_MTLDeserializerComputeDecoderClassOnce sync.Once
)

func getMTLDeserializerComputeDecoderClass() MTLDeserializerComputeDecoderClass {
	_MTLDeserializerComputeDecoderClassOnce.Do(func() {
		_MTLDeserializerComputeDecoderClass = MTLDeserializerComputeDecoderClass{class: objc.GetClass("MTLDeserializerComputeDecoder")}
	})
	return _MTLDeserializerComputeDecoderClass
}

// GetMTLDeserializerComputeDecoderClass returns the class object for MTLDeserializerComputeDecoder.
func GetMTLDeserializerComputeDecoderClass() MTLDeserializerComputeDecoderClass {
	return getMTLDeserializerComputeDecoderClass()
}

type MTLDeserializerComputeDecoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLDeserializerComputeDecoderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLDeserializerComputeDecoderClass) Alloc() MTLDeserializerComputeDecoder {
	rv := objc.SendIfResponds[MTLDeserializerComputeDecoder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLDeserializerComputeDecoder.Dealloc]
//   - [MTLDeserializerComputeDecoder.Fault]
//   - [MTLDeserializerComputeDecoder.DecodeWithHeaderWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeSetSamplersWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeUpdateFenceWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeSetTexturesWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeBarrierResourcesWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeBarrierScopeWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeDispatchThreadgroupsWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeDispatchThreadgroupsIndirectWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeDispatchThreadsWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeSetBufferOffsetWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeSetBuffersWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeSetPipelineStateWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeSetSamplersLODClampWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeSetStageInRegionWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeSetStageInRegionIndirectWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeSetThreadgroupMemoryLengthWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeUseHeapsWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeUseResourcesWithIterator]
//   - [MTLDeserializerComputeDecoder.DecodeWaitForFenceWithIterator]
//   - [MTLDeserializerComputeDecoder.ReadCommandWithIteratorExpectedSizeInto]
//   - [MTLDeserializerComputeDecoder.ReadVariableCommandWithIteratorMaxExpectedSizeInto]
//   - [MTLDeserializerComputeDecoder.InitWithDeserializerCommandBuffer]
//   - [MTLDeserializerComputeDecoder.Type]
//   - [MTLDeserializerComputeDecoder.Hash]
//   - [MTLDeserializerComputeDecoder.Superclass]
//   - [MTLDeserializerComputeDecoder.Description]
//   - [MTLDeserializerComputeDecoder.DebugDescription]
type MTLDeserializerComputeDecoder struct {
	objectivec.Object
}

// MTLDeserializerComputeDecoderFromID constructs a [MTLDeserializerComputeDecoder] from an objc.ID.
func MTLDeserializerComputeDecoderFromID(id objc.ID) MTLDeserializerComputeDecoder {
	return MTLDeserializerComputeDecoder{objectivec.Object{ID: id}}
}

// Ensure MTLDeserializerComputeDecoder implements IMTLDeserializerComputeDecoder.
var _ IMTLDeserializerComputeDecoder = MTLDeserializerComputeDecoder{}

// An interface definition for the [MTLDeserializerComputeDecoder] class.
//
// # Methods
//
//   - [IMTLDeserializerComputeDecoder.Dealloc]
//   - [IMTLDeserializerComputeDecoder.Fault]
//   - [IMTLDeserializerComputeDecoder.DecodeWithHeaderWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeSetSamplersWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeUpdateFenceWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeSetTexturesWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeBarrierResourcesWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeBarrierScopeWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeDispatchThreadgroupsWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeDispatchThreadgroupsIndirectWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeDispatchThreadsWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeSetBufferOffsetWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeSetBuffersWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeSetPipelineStateWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeSetSamplersLODClampWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeSetStageInRegionWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeSetStageInRegionIndirectWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeSetThreadgroupMemoryLengthWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeUseHeapsWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeUseResourcesWithIterator]
//   - [IMTLDeserializerComputeDecoder.DecodeWaitForFenceWithIterator]
//   - [IMTLDeserializerComputeDecoder.ReadCommandWithIteratorExpectedSizeInto]
//   - [IMTLDeserializerComputeDecoder.ReadVariableCommandWithIteratorMaxExpectedSizeInto]
//   - [IMTLDeserializerComputeDecoder.InitWithDeserializerCommandBuffer]
//   - [IMTLDeserializerComputeDecoder.Type]
//   - [IMTLDeserializerComputeDecoder.Hash]
//   - [IMTLDeserializerComputeDecoder.Superclass]
//   - [IMTLDeserializerComputeDecoder.Description]
//   - [IMTLDeserializerComputeDecoder.DebugDescription]
type IMTLDeserializerComputeDecoder interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	Fault()
	DecodeWithHeaderWithIterator(header unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetSamplersWithIterator(samplers unsafe.Pointer, iterator objectivec.IObject)
	DecodeUpdateFenceWithIterator(fence unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetTexturesWithIterator(textures unsafe.Pointer, iterator objectivec.IObject)
	DecodeBarrierResourcesWithIterator(resources unsafe.Pointer, iterator objectivec.IObject)
	DecodeBarrierScopeWithIterator(scope unsafe.Pointer, iterator objectivec.IObject)
	DecodeDispatchThreadgroupsWithIterator(threadgroups unsafe.Pointer, iterator objectivec.IObject)
	DecodeDispatchThreadgroupsIndirectWithIterator(indirect unsafe.Pointer, iterator objectivec.IObject)
	DecodeDispatchThreadsWithIterator(threads unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetBufferOffsetWithIterator(offset unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetBuffersWithIterator(buffers unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetPipelineStateWithIterator(state unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetSamplersLODClampWithIterator(lodclamp unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetStageInRegionWithIterator(region unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetStageInRegionIndirectWithIterator(indirect unsafe.Pointer, iterator objectivec.IObject)
	DecodeSetThreadgroupMemoryLengthWithIterator(length unsafe.Pointer, iterator objectivec.IObject)
	DecodeUseHeapsWithIterator(heaps unsafe.Pointer, iterator objectivec.IObject)
	DecodeUseResourcesWithIterator(resources unsafe.Pointer, iterator objectivec.IObject)
	DecodeWaitForFenceWithIterator(fence unsafe.Pointer, iterator objectivec.IObject)
	ReadCommandWithIteratorExpectedSizeInto(command unsafe.Pointer, iterator objectivec.IObject, size uint64, into unsafe.Pointer)
	ReadVariableCommandWithIteratorMaxExpectedSizeInto(command unsafe.Pointer, iterator objectivec.IObject, size uint64, into unsafe.Pointer)
	InitWithDeserializerCommandBuffer(deserializer objectivec.IObject, buffer objectivec.IObject) MTLDeserializerComputeDecoder
	Type() byte
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (m MTLDeserializerComputeDecoder) Init() MTLDeserializerComputeDecoder {
	rv := objc.SendIfResponds[MTLDeserializerComputeDecoder](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLDeserializerComputeDecoder) Autorelease() MTLDeserializerComputeDecoder {
	rv := objc.SendIfResponds[MTLDeserializerComputeDecoder](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLDeserializerComputeDecoder creates a new MTLDeserializerComputeDecoder instance.
func NewMTLDeserializerComputeDecoder() MTLDeserializerComputeDecoder {
	class := getMTLDeserializerComputeDecoderClass()
	rv := objc.SendIfResponds[MTLDeserializerComputeDecoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDeserializerComputeDecoderWithDeserializerCommandBuffer(deserializer objectivec.IObject, buffer objectivec.IObject) MTLDeserializerComputeDecoder {
	instance := getMTLDeserializerComputeDecoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDeserializer:commandBuffer:"), deserializer, buffer)
	return MTLDeserializerComputeDecoderFromID(rv)
}

func (m MTLDeserializerComputeDecoder) Dealloc() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dealloc"))
}
func (m MTLDeserializerComputeDecoder) Fault() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("fault"))
}
func (m MTLDeserializerComputeDecoder) DecodeWithHeaderWithIterator(header unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeWithHeader:withIterator:"), header, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeSetSamplersWithIterator(samplers unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeSetSamplers:withIterator:"), samplers, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeUpdateFenceWithIterator(fence unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeUpdateFence:withIterator:"), fence, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeSetTexturesWithIterator(textures unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeSetTextures:withIterator:"), textures, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeBarrierResourcesWithIterator(resources unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeBarrierResources:withIterator:"), resources, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeBarrierScopeWithIterator(scope unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeBarrierScope:withIterator:"), scope, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeDispatchThreadgroupsWithIterator(threadgroups unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeDispatchThreadgroups:withIterator:"), threadgroups, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeDispatchThreadgroupsIndirectWithIterator(indirect unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeDispatchThreadgroupsIndirect:withIterator:"), indirect, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeDispatchThreadsWithIterator(threads unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeDispatchThreads:withIterator:"), threads, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeSetBufferOffsetWithIterator(offset unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeSetBufferOffset:withIterator:"), offset, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeSetBuffersWithIterator(buffers unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeSetBuffers:withIterator:"), buffers, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeSetPipelineStateWithIterator(state unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeSetPipelineState:withIterator:"), state, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeSetSamplersLODClampWithIterator(lodclamp unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeSetSamplersLODClamp:withIterator:"), lodclamp, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeSetStageInRegionWithIterator(region unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeSetStageInRegion:withIterator:"), region, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeSetStageInRegionIndirectWithIterator(indirect unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeSetStageInRegionIndirect:withIterator:"), indirect, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeSetThreadgroupMemoryLengthWithIterator(length unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeSetThreadgroupMemoryLength:withIterator:"), length, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeUseHeapsWithIterator(heaps unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeUseHeaps:withIterator:"), heaps, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeUseResourcesWithIterator(resources unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeUseResources:withIterator:"), resources, iterator)
}
func (m MTLDeserializerComputeDecoder) DecodeWaitForFenceWithIterator(fence unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeWaitForFence:withIterator:"), fence, iterator)
}
func (m MTLDeserializerComputeDecoder) ReadCommandWithIteratorExpectedSizeInto(command unsafe.Pointer, iterator objectivec.IObject, size uint64, into unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("readCommand:withIterator:expectedSize:into:"), command, iterator, size, into)
}
func (m MTLDeserializerComputeDecoder) ReadVariableCommandWithIteratorMaxExpectedSizeInto(command unsafe.Pointer, iterator objectivec.IObject, size uint64, into unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("readVariableCommand:withIterator:maxExpectedSize:into:"), command, iterator, size, into)
}
func (m MTLDeserializerComputeDecoder) InitWithDeserializerCommandBuffer(deserializer objectivec.IObject, buffer objectivec.IObject) MTLDeserializerComputeDecoder {
	rv := objc.SendIfResponds[MTLDeserializerComputeDecoder](m.ID, objc.Sel("initWithDeserializer:commandBuffer:"), deserializer, buffer)
	return rv
}

func (m MTLDeserializerComputeDecoder) Type() byte {
	rv := objc.SendIfResponds[byte](m.ID, objc.Sel("type"))
	return rv
}
func (m MTLDeserializerComputeDecoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}
func (m MTLDeserializerComputeDecoder) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](m.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (m MTLDeserializerComputeDecoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLDeserializerComputeDecoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
