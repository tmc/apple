// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLCommandBuffer protocol.
type MTLCommandBuffer interface {
	objectivec.IObject

	// Enqueue protocol.
	Enqueue()

	// Commit protocol.
	Commit()

	// AddScheduledHandler protocol.
	AddScheduledHandler(handler unsafe.Pointer)

	// PresentDrawable protocol.
	PresentDrawable(drawable objectivec.IObject)

	// PresentDrawableAtTime protocol.
	PresentDrawableAtTime(drawable objectivec.IObject, time float64)

	// PresentDrawableAfterMinimumDuration protocol.
	PresentDrawableAfterMinimumDuration(drawable objectivec.IObject, duration float64)

	// WaitUntilScheduled protocol.
	WaitUntilScheduled()

	// AddCompletedHandler protocol.
	AddCompletedHandler(handler unsafe.Pointer)

	// WaitUntilCompleted protocol.
	WaitUntilCompleted()

	// BlitCommandEncoder protocol.
	BlitCommandEncoder() objectivec.IObject

	// RenderCommandEncoderWithDescriptor protocol.
	RenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// ComputeCommandEncoderWithDescriptor protocol.
	ComputeCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// BlitCommandEncoderWithDescriptor protocol.
	BlitCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// ComputeCommandEncoder protocol.
	ComputeCommandEncoder() objectivec.IObject

	// ComputeCommandEncoderWithDispatchType protocol.
	ComputeCommandEncoderWithDispatchType(type_ uint64) objectivec.IObject

	// EncodeWaitForEventValue protocol.
	EncodeWaitForEventValue(event objectivec.IObject, value uint64)

	// EncodeSignalEventValue protocol.
	EncodeSignalEventValue(event objectivec.IObject, value uint64)

	// ParallelRenderCommandEncoderWithDescriptor protocol.
	ParallelRenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// ResourceStateCommandEncoder protocol.
	ResourceStateCommandEncoder() objectivec.IObject

	// ResourceStateCommandEncoderWithDescriptor protocol.
	ResourceStateCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// AccelerationStructureCommandEncoder protocol.
	AccelerationStructureCommandEncoder() objectivec.IObject

	// AccelerationStructureCommandEncoderWithDescriptor protocol.
	AccelerationStructureCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// PushDebugGroup protocol.
	PushDebugGroup(group objectivec.IObject)

	// PopDebugGroup protocol.
	PopDebugGroup()

	// UseResidencySet protocol.
	UseResidencySet(set objectivec.IObject)

	// UseResidencySetsCount protocol.
	UseResidencySetsCount(sets []objectivec.IObject, count uint64)
}

// MTLCommandBufferObject wraps an existing Objective-C object that conforms to the MTLCommandBuffer protocol.
type MTLCommandBufferObject struct {
	objectivec.Object
}

func (o MTLCommandBufferObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLCommandBufferObjectFromID constructs a [MTLCommandBufferObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLCommandBufferObjectFromID(id objc.ID) MTLCommandBufferObject {
	return MTLCommandBufferObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLCommandBufferObject) Enqueue() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("enqueue"))
}
func (o MTLCommandBufferObject) Commit() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("commit"))
}
func (o MTLCommandBufferObject) AddScheduledHandler(handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addScheduledHandler:"), handler)
}
func (o MTLCommandBufferObject) PresentDrawable(drawable objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("presentDrawable:"), drawable)
}
func (o MTLCommandBufferObject) PresentDrawableAtTime(drawable objectivec.IObject, time float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("presentDrawable:atTime:"), drawable, time)
}
func (o MTLCommandBufferObject) PresentDrawableAfterMinimumDuration(drawable objectivec.IObject, duration float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("presentDrawable:afterMinimumDuration:"), drawable, duration)
}
func (o MTLCommandBufferObject) WaitUntilScheduled() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitUntilScheduled"))
}
func (o MTLCommandBufferObject) AddCompletedHandler(handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addCompletedHandler:"), handler)
}
func (o MTLCommandBufferObject) WaitUntilCompleted() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitUntilCompleted"))
}
func (o MTLCommandBufferObject) BlitCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("blitCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferObject) RenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("renderCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferObject) ComputeCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("computeCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferObject) BlitCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("blitCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferObject) ComputeCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("computeCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferObject) ComputeCommandEncoderWithDispatchType(type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("computeCommandEncoderWithDispatchType:"), type_)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferObject) EncodeWaitForEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeWaitForEvent:value:"), event, value)
}
func (o MTLCommandBufferObject) EncodeSignalEventValue(event objectivec.IObject, value uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeSignalEvent:value:"), event, value)
}
func (o MTLCommandBufferObject) ParallelRenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("parallelRenderCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferObject) ResourceStateCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("resourceStateCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferObject) ResourceStateCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("resourceStateCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferObject) AccelerationStructureCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("accelerationStructureCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferObject) AccelerationStructureCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("accelerationStructureCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLCommandBufferObject) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pushDebugGroup:"), group)
}
func (o MTLCommandBufferObject) PopDebugGroup() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("popDebugGroup"))
}
func (o MTLCommandBufferObject) UseResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useResidencySet:"), set)
}
func (o MTLCommandBufferObject) UseResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useResidencySets:count:"), objc.CArray(sets), count)
}
