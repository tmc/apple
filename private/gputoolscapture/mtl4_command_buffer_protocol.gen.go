// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4CommandBuffer protocol.
type MTL4CommandBuffer interface {
	objectivec.IObject

	// BeginCommandBufferWithAllocator protocol.
	BeginCommandBufferWithAllocator(allocator objectivec.IObject)

	// BeginCommandBufferWithAllocatorOptions protocol.
	BeginCommandBufferWithAllocatorOptions(allocator objectivec.IObject, options objectivec.IObject)

	// ComputeCommandEncoder protocol.
	ComputeCommandEncoder() objectivec.IObject

	// Device protocol.
	Device() objectivec.IObject

	// EndCommandBuffer protocol.
	EndCommandBuffer()

	// Label protocol.
	Label() objectivec.IObject

	// MachineLearningCommandEncoder protocol.
	MachineLearningCommandEncoder() objectivec.IObject

	// PopDebugGroup protocol.
	PopDebugGroup()

	// PushDebugGroup protocol.
	PushDebugGroup(group objectivec.IObject)

	// RenderCommandEncoderWithDescriptor protocol.
	RenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// RenderCommandEncoderWithDescriptorOptions protocol.
	RenderCommandEncoderWithDescriptorOptions(descriptor objectivec.IObject, options uint64) objectivec.IObject

	// ResolveCounterHeapWithRangeIntoBufferWaitFenceUpdateFence protocol.
	ResolveCounterHeapWithRangeIntoBufferWaitFenceUpdateFence(heap objectivec.IObject, range_ foundation.NSRange, buffer metal.MTL4BufferRange, fence objectivec.IObject, fence2 objectivec.IObject)

	// SetLabel protocol.
	SetLabel(label objectivec.IObject)

	// UseResidencySet protocol.
	UseResidencySet(set objectivec.IObject)

	// UseResidencySetsCount protocol.
	UseResidencySetsCount(sets []objectivec.IObject, count uint64)

	// WriteTimestampIntoHeapAtIndex protocol.
	WriteTimestampIntoHeapAtIndex(heap objectivec.IObject, index uint64)
}

// MTL4CommandBufferObject wraps an existing Objective-C object that conforms to the MTL4CommandBuffer protocol.
type MTL4CommandBufferObject struct {
	objectivec.Object
}

func (o MTL4CommandBufferObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4CommandBufferObjectFromID constructs a [MTL4CommandBufferObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4CommandBufferObjectFromID(id objc.ID) MTL4CommandBufferObject {
	return MTL4CommandBufferObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4CommandBufferObject) BeginCommandBufferWithAllocator(allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("beginCommandBufferWithAllocator:"), allocator)
}
func (o MTL4CommandBufferObject) BeginCommandBufferWithAllocatorOptions(allocator objectivec.IObject, options objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("beginCommandBufferWithAllocator:options:"), allocator, options)
}
func (o MTL4CommandBufferObject) ComputeCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("computeCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (o MTL4CommandBufferObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTL4CommandBufferObject) EndCommandBuffer() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("endCommandBuffer"))
}
func (o MTL4CommandBufferObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTL4CommandBufferObject) MachineLearningCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("machineLearningCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (o MTL4CommandBufferObject) PopDebugGroup() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("popDebugGroup"))
}
func (o MTL4CommandBufferObject) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pushDebugGroup:"), group)
}
func (o MTL4CommandBufferObject) RenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("renderCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTL4CommandBufferObject) RenderCommandEncoderWithDescriptorOptions(descriptor objectivec.IObject, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("renderCommandEncoderWithDescriptor:options:"), descriptor, options)
	return objectivec.Object{ID: rv}
}
func (o MTL4CommandBufferObject) ResolveCounterHeapWithRangeIntoBufferWaitFenceUpdateFence(heap objectivec.IObject, range_ foundation.NSRange, buffer metal.MTL4BufferRange, fence objectivec.IObject, fence2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resolveCounterHeap:withRange:intoBuffer:waitFence:updateFence:"), heap, range_, buffer, fence, fence2)
}
func (o MTL4CommandBufferObject) SetLabel(label objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setLabel:"), label)
}
func (o MTL4CommandBufferObject) UseResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useResidencySet:"), set)
}
func (o MTL4CommandBufferObject) UseResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useResidencySets:count:"), objc.CArray(sets), count)
}
func (o MTL4CommandBufferObject) WriteTimestampIntoHeapAtIndex(heap objectivec.IObject, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeTimestampIntoHeap:atIndex:"), heap, index)
}
