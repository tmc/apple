// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4CommandBuffer] class.
var (
	_CaptureMTL4CommandBufferClass     CaptureMTL4CommandBufferClass
	_CaptureMTL4CommandBufferClassOnce sync.Once
)

func getCaptureMTL4CommandBufferClass() CaptureMTL4CommandBufferClass {
	_CaptureMTL4CommandBufferClassOnce.Do(func() {
		_CaptureMTL4CommandBufferClass = CaptureMTL4CommandBufferClass{class: objc.GetClass("CaptureMTL4CommandBuffer")}
	})
	return _CaptureMTL4CommandBufferClass
}

// GetCaptureMTL4CommandBufferClass returns the class object for CaptureMTL4CommandBuffer.
func GetCaptureMTL4CommandBufferClass() CaptureMTL4CommandBufferClass {
	return getCaptureMTL4CommandBufferClass()
}

type CaptureMTL4CommandBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4CommandBufferClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4CommandBufferClass) Alloc() CaptureMTL4CommandBuffer {
	rv := objc.SendIfResponds[CaptureMTL4CommandBuffer](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4CommandBuffer._beginCommandBufferWithAllocatorPostamble]
//   - [CaptureMTL4CommandBuffer._beginCommandBufferWithAllocatorPreamble]
//   - [CaptureMTL4CommandBuffer.AccelerationStructureCommandEncodingPreamble]
//   - [CaptureMTL4CommandBuffer.AccelerationStructureDescriptorProcessEvent]
//   - [CaptureMTL4CommandBuffer.SetAccelerationStructureDescriptorProcessEvent]
//   - [CaptureMTL4CommandBuffer.AccelerationStructureDescriptorProcessEventValue]
//   - [CaptureMTL4CommandBuffer.AddCompletionHandler]
//   - [CaptureMTL4CommandBuffer.GetBaseObject]
//   - [CaptureMTL4CommandBuffer.BeginCommandBufferWithAllocator]
//   - [CaptureMTL4CommandBuffer.BeginCommandBufferWithAllocatorOptions]
//   - [CaptureMTL4CommandBuffer.ComputeCommandEncoder]
//   - [CaptureMTL4CommandBuffer.CurrentGeneration]
//   - [CaptureMTL4CommandBuffer.Device]
//   - [CaptureMTL4CommandBuffer.EndCommandBuffer]
//   - [CaptureMTL4CommandBuffer.IsRecordingData]
//   - [CaptureMTL4CommandBuffer.Label]
//   - [CaptureMTL4CommandBuffer.SetLabel]
//   - [CaptureMTL4CommandBuffer.MachineLearningCommandEncoder]
//   - [CaptureMTL4CommandBuffer.OriginalObject]
//   - [CaptureMTL4CommandBuffer.ParentStream]
//   - [CaptureMTL4CommandBuffer.PopCompletionHandlers]
//   - [CaptureMTL4CommandBuffer.PopDebugGroup]
//   - [CaptureMTL4CommandBuffer.PushDebugGroup]
//   - [CaptureMTL4CommandBuffer.RenderCommandEncoderWithDescriptor]
//   - [CaptureMTL4CommandBuffer.RenderCommandEncoderWithDescriptorOptions]
//   - [CaptureMTL4CommandBuffer.ResolveCounterHeapWithRangeIntoBufferWaitFenceUpdateFence]
//   - [CaptureMTL4CommandBuffer.RetainedObjects]
//   - [CaptureMTL4CommandBuffer.SampledComputeCommandEncoderCapacity]
//   - [CaptureMTL4CommandBuffer.SampledRenderCommandEncoderWithDescriptorProgramInfoBufferCapacity]
//   - [CaptureMTL4CommandBuffer.StreamReference]
//   - [CaptureMTL4CommandBuffer.Touch]
//   - [CaptureMTL4CommandBuffer.TraceContext]
//   - [CaptureMTL4CommandBuffer.TraceStream]
//   - [CaptureMTL4CommandBuffer.UseResidencySet]
//   - [CaptureMTL4CommandBuffer.UseResidencySetsCount]
//   - [CaptureMTL4CommandBuffer.InitWithBaseObjectCaptureDeviceFuncRef]
//   - [CaptureMTL4CommandBuffer.DebugDescription]
//   - [CaptureMTL4CommandBuffer.Description]
//   - [CaptureMTL4CommandBuffer.Hash]
//   - [CaptureMTL4CommandBuffer.Superclass]
type CaptureMTL4CommandBuffer struct {
	objectivec.Object
}

// CaptureMTL4CommandBufferFromID constructs a [CaptureMTL4CommandBuffer] from an objc.ID.
func CaptureMTL4CommandBufferFromID(id objc.ID) CaptureMTL4CommandBuffer {
	return CaptureMTL4CommandBuffer{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4CommandBuffer implements ICaptureMTL4CommandBuffer.
var _ ICaptureMTL4CommandBuffer = CaptureMTL4CommandBuffer{}

// An interface definition for the [CaptureMTL4CommandBuffer] class.
//
// # Methods
//
//   - [ICaptureMTL4CommandBuffer._beginCommandBufferWithAllocatorPostamble]
//   - [ICaptureMTL4CommandBuffer._beginCommandBufferWithAllocatorPreamble]
//   - [ICaptureMTL4CommandBuffer.AccelerationStructureCommandEncodingPreamble]
//   - [ICaptureMTL4CommandBuffer.AccelerationStructureDescriptorProcessEvent]
//   - [ICaptureMTL4CommandBuffer.SetAccelerationStructureDescriptorProcessEvent]
//   - [ICaptureMTL4CommandBuffer.AccelerationStructureDescriptorProcessEventValue]
//   - [ICaptureMTL4CommandBuffer.AddCompletionHandler]
//   - [ICaptureMTL4CommandBuffer.GetBaseObject]
//   - [ICaptureMTL4CommandBuffer.BeginCommandBufferWithAllocator]
//   - [ICaptureMTL4CommandBuffer.BeginCommandBufferWithAllocatorOptions]
//   - [ICaptureMTL4CommandBuffer.ComputeCommandEncoder]
//   - [ICaptureMTL4CommandBuffer.CurrentGeneration]
//   - [ICaptureMTL4CommandBuffer.Device]
//   - [ICaptureMTL4CommandBuffer.EndCommandBuffer]
//   - [ICaptureMTL4CommandBuffer.IsRecordingData]
//   - [ICaptureMTL4CommandBuffer.Label]
//   - [ICaptureMTL4CommandBuffer.SetLabel]
//   - [ICaptureMTL4CommandBuffer.MachineLearningCommandEncoder]
//   - [ICaptureMTL4CommandBuffer.OriginalObject]
//   - [ICaptureMTL4CommandBuffer.ParentStream]
//   - [ICaptureMTL4CommandBuffer.PopCompletionHandlers]
//   - [ICaptureMTL4CommandBuffer.PopDebugGroup]
//   - [ICaptureMTL4CommandBuffer.PushDebugGroup]
//   - [ICaptureMTL4CommandBuffer.RenderCommandEncoderWithDescriptor]
//   - [ICaptureMTL4CommandBuffer.RenderCommandEncoderWithDescriptorOptions]
//   - [ICaptureMTL4CommandBuffer.ResolveCounterHeapWithRangeIntoBufferWaitFenceUpdateFence]
//   - [ICaptureMTL4CommandBuffer.RetainedObjects]
//   - [ICaptureMTL4CommandBuffer.SampledComputeCommandEncoderCapacity]
//   - [ICaptureMTL4CommandBuffer.SampledRenderCommandEncoderWithDescriptorProgramInfoBufferCapacity]
//   - [ICaptureMTL4CommandBuffer.StreamReference]
//   - [ICaptureMTL4CommandBuffer.Touch]
//   - [ICaptureMTL4CommandBuffer.TraceContext]
//   - [ICaptureMTL4CommandBuffer.TraceStream]
//   - [ICaptureMTL4CommandBuffer.UseResidencySet]
//   - [ICaptureMTL4CommandBuffer.UseResidencySetsCount]
//   - [ICaptureMTL4CommandBuffer.InitWithBaseObjectCaptureDeviceFuncRef]
//   - [ICaptureMTL4CommandBuffer.DebugDescription]
//   - [ICaptureMTL4CommandBuffer.Description]
//   - [ICaptureMTL4CommandBuffer.Hash]
//   - [ICaptureMTL4CommandBuffer.Superclass]
type ICaptureMTL4CommandBuffer interface {
	objectivec.IObject

	// Topic: Methods

	_beginCommandBufferWithAllocatorPostamble(postamble *GTTraceEncoder)
	_beginCommandBufferWithAllocatorPreamble(preamble objectivec.IObject) GTTraceEncoder
	AccelerationStructureCommandEncodingPreamble() uint64
	AccelerationStructureDescriptorProcessEvent() unsafe.Pointer
	SetAccelerationStructureDescriptorProcessEvent(value unsafe.Pointer)
	AccelerationStructureDescriptorProcessEventValue() uint64
	AddCompletionHandler(handler ErrorHandler)
	GetBaseObject() unsafe.Pointer
	BeginCommandBufferWithAllocator(allocator objectivec.IObject)
	BeginCommandBufferWithAllocatorOptions(allocator objectivec.IObject, options objectivec.IObject)
	ComputeCommandEncoder() objectivec.IObject
	CurrentGeneration() uint64
	Device() unsafe.Pointer
	EndCommandBuffer()
	IsRecordingData() bool
	Label() string
	SetLabel(value string)
	MachineLearningCommandEncoder() objectivec.IObject
	OriginalObject() objectivec.IObject
	ParentStream() GTTraceStreamRef
	PopCompletionHandlers() objectivec.IObject
	PopDebugGroup()
	PushDebugGroup(group objectivec.IObject)
	RenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	RenderCommandEncoderWithDescriptorOptions(descriptor objectivec.IObject, options uint64) objectivec.IObject
	ResolveCounterHeapWithRangeIntoBufferWaitFenceUpdateFence(heap objectivec.IObject, range_ foundation.NSRange, buffer metal.MTL4BufferRange, fence objectivec.IObject, fence2 objectivec.IObject)
	RetainedObjects() foundation.INSSet
	SampledComputeCommandEncoderCapacity(encoder unsafe.Pointer, capacity uint64) objectivec.IObject
	SampledRenderCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UseResidencySet(set objectivec.IObject)
	UseResidencySetsCount(sets []objectivec.IObject, count uint64)
	InitWithBaseObjectCaptureDeviceFuncRef(object objectivec.IObject, device objectivec.IObject, ref GTTraceFuncRef) CaptureMTL4CommandBuffer
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4CommandBuffer) Init() CaptureMTL4CommandBuffer {
	rv := objc.SendIfResponds[CaptureMTL4CommandBuffer](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4CommandBuffer) Autorelease() CaptureMTL4CommandBuffer {
	rv := objc.SendIfResponds[CaptureMTL4CommandBuffer](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4CommandBuffer creates a new CaptureMTL4CommandBuffer instance.
func NewCaptureMTL4CommandBuffer() CaptureMTL4CommandBuffer {
	class := getCaptureMTL4CommandBufferClass()
	rv := objc.SendIfResponds[CaptureMTL4CommandBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4CommandBufferWithBaseObjectCaptureDeviceFuncRef(object objectivec.IObject, device objectivec.IObject, ref GTTraceFuncRef) CaptureMTL4CommandBuffer {
	instance := getCaptureMTL4CommandBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:funcRef:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4CommandBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:funcRef:"), object, device, ref)
	return CaptureMTL4CommandBufferFromID(rv)
}

func (c CaptureMTL4CommandBuffer) _beginCommandBufferWithAllocatorPostamble(postamble *GTTraceEncoder) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_beginCommandBufferWithAllocatorPostamble:"), unsafe.Pointer(postamble))
}

// BeginCommandBufferWithAllocatorPostamble is an exported wrapper for the private method _beginCommandBufferWithAllocatorPostamble.
func (c CaptureMTL4CommandBuffer) BeginCommandBufferWithAllocatorPostamble(postamble *GTTraceEncoder) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_beginCommandBufferWithAllocatorPostamble:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_beginCommandBufferWithAllocatorPostamble:"}
		return err
	}
	c._beginCommandBufferWithAllocatorPostamble(postamble)
	return nil
}

// CanBeginCommandBufferWithAllocatorPostamble reports whether the receiver responds to the private selector _beginCommandBufferWithAllocatorPostamble:.
func (c CaptureMTL4CommandBuffer) CanBeginCommandBufferWithAllocatorPostamble() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_beginCommandBufferWithAllocatorPostamble:"))
}
func (c CaptureMTL4CommandBuffer) _beginCommandBufferWithAllocatorPreamble(preamble objectivec.IObject) GTTraceEncoder {
	rv := objc.SendIfResponds[GTTraceEncoder](c.ID, objc.Sel("_beginCommandBufferWithAllocatorPreamble:"), preamble)
	return GTTraceEncoder(rv)
}

// BeginCommandBufferWithAllocatorPreamble is an exported wrapper for the private method _beginCommandBufferWithAllocatorPreamble.
func (c CaptureMTL4CommandBuffer) BeginCommandBufferWithAllocatorPreamble(preamble objectivec.IObject) (GTTraceEncoder, error) {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_beginCommandBufferWithAllocatorPreamble:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_beginCommandBufferWithAllocatorPreamble:"}
		return GTTraceEncoder{}, err
	}
	return c._beginCommandBufferWithAllocatorPreamble(preamble), nil
}

// CanBeginCommandBufferWithAllocatorPreamble reports whether the receiver responds to the private selector _beginCommandBufferWithAllocatorPreamble:.
func (c CaptureMTL4CommandBuffer) CanBeginCommandBufferWithAllocatorPreamble() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_beginCommandBufferWithAllocatorPreamble:"))
}
func (c CaptureMTL4CommandBuffer) AccelerationStructureCommandEncodingPreamble() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("accelerationStructureCommandEncodingPreamble"))
	return rv
}
func (c CaptureMTL4CommandBuffer) AddCompletionHandler(handler ErrorHandler) {
	_block0, _ := NewErrorBlock(handler)
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("addCompletionHandler:"), _block0)
}
func (c CaptureMTL4CommandBuffer) BeginCommandBufferWithAllocator(allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("beginCommandBufferWithAllocator:"), allocator)
}
func (c CaptureMTL4CommandBuffer) BeginCommandBufferWithAllocatorOptions(allocator objectivec.IObject, options objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("beginCommandBufferWithAllocator:options:"), allocator, options)
}
func (c CaptureMTL4CommandBuffer) ComputeCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("computeCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4CommandBuffer) CurrentGeneration() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("currentGeneration"))
	return rv
}
func (c CaptureMTL4CommandBuffer) EndCommandBuffer() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("endCommandBuffer"))
}
func (c CaptureMTL4CommandBuffer) MachineLearningCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("machineLearningCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4CommandBuffer) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4CommandBuffer) PopCompletionHandlers() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("popCompletionHandlers"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4CommandBuffer) PopDebugGroup() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTL4CommandBuffer) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTL4CommandBuffer) RenderCommandEncoderWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("renderCommandEncoderWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4CommandBuffer) RenderCommandEncoderWithDescriptorOptions(descriptor objectivec.IObject, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("renderCommandEncoderWithDescriptor:options:"), descriptor, options)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4CommandBuffer) ResolveCounterHeapWithRangeIntoBufferWaitFenceUpdateFence(heap objectivec.IObject, range_ foundation.NSRange, buffer metal.MTL4BufferRange, fence objectivec.IObject, fence2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("resolveCounterHeap:withRange:intoBuffer:waitFence:updateFence:"), heap, range_, buffer, fence, fence2)
}
func (c CaptureMTL4CommandBuffer) SampledComputeCommandEncoderCapacity(encoder unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("sampledComputeCommandEncoder:capacity:"), encoder, capacity)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4CommandBuffer) SampledRenderCommandEncoderWithDescriptorProgramInfoBufferCapacity(descriptor objectivec.IObject, buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("sampledRenderCommandEncoderWithDescriptor:programInfoBuffer:capacity:"), descriptor, buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4CommandBuffer) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4CommandBuffer) UseResidencySet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useResidencySet:"), set)
}
func (c CaptureMTL4CommandBuffer) UseResidencySetsCount(sets []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("useResidencySets:count:"), objc.CArray(sets), count)
}
func (c CaptureMTL4CommandBuffer) InitWithBaseObjectCaptureDeviceFuncRef(object objectivec.IObject, device objectivec.IObject, ref GTTraceFuncRef) CaptureMTL4CommandBuffer {
	rv := objc.SendIfResponds[CaptureMTL4CommandBuffer](c.ID, objc.Sel("initWithBaseObject:captureDevice:funcRef:"), object, device, ref)
	return rv
}

func (c CaptureMTL4CommandBuffer) AccelerationStructureDescriptorProcessEvent() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("accelerationStructureDescriptorProcessEvent"))
	return rv
}
func (c CaptureMTL4CommandBuffer) SetAccelerationStructureDescriptorProcessEvent(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setAccelerationStructureDescriptorProcessEvent:"), value)
}
func (c CaptureMTL4CommandBuffer) AccelerationStructureDescriptorProcessEventValue() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("accelerationStructureDescriptorProcessEventValue"))
	return rv
}
func (c CaptureMTL4CommandBuffer) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4CommandBuffer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4CommandBuffer) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4CommandBuffer) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTL4CommandBuffer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4CommandBuffer) IsRecordingData() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isRecordingData"))
	return rv
}
func (c CaptureMTL4CommandBuffer) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4CommandBuffer) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTL4CommandBuffer) ParentStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("parentStream"))
	return GTTraceStreamRef(rv)
}
func (c CaptureMTL4CommandBuffer) RetainedObjects() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("retainedObjects"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (c CaptureMTL4CommandBuffer) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4CommandBuffer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4CommandBuffer) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4CommandBuffer) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}

// Add is a synchronous wrapper around [CaptureMTL4CommandBuffer.AddCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTL4CommandBuffer) Add(ctx context.Context) error {
	done := make(chan error, 1)
	c.AddCompletionHandler(func(err error) {
		done <- err
	})
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
