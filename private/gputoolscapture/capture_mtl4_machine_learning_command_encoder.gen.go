// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTL4MachineLearningCommandEncoder] class.
var (
	_CaptureMTL4MachineLearningCommandEncoderClass     CaptureMTL4MachineLearningCommandEncoderClass
	_CaptureMTL4MachineLearningCommandEncoderClassOnce sync.Once
)

func getCaptureMTL4MachineLearningCommandEncoderClass() CaptureMTL4MachineLearningCommandEncoderClass {
	_CaptureMTL4MachineLearningCommandEncoderClassOnce.Do(func() {
		_CaptureMTL4MachineLearningCommandEncoderClass = CaptureMTL4MachineLearningCommandEncoderClass{class: objc.GetClass("CaptureMTL4MachineLearningCommandEncoder")}
	})
	return _CaptureMTL4MachineLearningCommandEncoderClass
}

// GetCaptureMTL4MachineLearningCommandEncoderClass returns the class object for CaptureMTL4MachineLearningCommandEncoder.
func GetCaptureMTL4MachineLearningCommandEncoderClass() CaptureMTL4MachineLearningCommandEncoderClass {
	return getCaptureMTL4MachineLearningCommandEncoderClass()
}

type CaptureMTL4MachineLearningCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTL4MachineLearningCommandEncoderClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTL4MachineLearningCommandEncoderClass) Alloc() CaptureMTL4MachineLearningCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTL4MachineLearningCommandEncoder](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTL4MachineLearningCommandEncoder.BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions]
//   - [CaptureMTL4MachineLearningCommandEncoder.BarrierAfterQueueStagesBeforeStagesVisibilityOptions]
//   - [CaptureMTL4MachineLearningCommandEncoder.BarrierAfterStagesBeforeQueueStagesVisibilityOptions]
//   - [CaptureMTL4MachineLearningCommandEncoder.GetBaseObject]
//   - [CaptureMTL4MachineLearningCommandEncoder.CommandBatchIdOffset]
//   - [CaptureMTL4MachineLearningCommandEncoder.CommandBatchIdRangeMinMax]
//   - [CaptureMTL4MachineLearningCommandEncoder.CommandBuffer]
//   - [CaptureMTL4MachineLearningCommandEncoder.DispatchNetworkWithIntermediatesHeap]
//   - [CaptureMTL4MachineLearningCommandEncoder.EndEncoding]
//   - [CaptureMTL4MachineLearningCommandEncoder.EndEncodingAndRetrieveProgramAddressTable]
//   - [CaptureMTL4MachineLearningCommandEncoder.FilterCounterRangeWithFirstBatchLastBatchFilterIndex]
//   - [CaptureMTL4MachineLearningCommandEncoder.InsertDebugSignpost]
//   - [CaptureMTL4MachineLearningCommandEncoder.Label]
//   - [CaptureMTL4MachineLearningCommandEncoder.SetLabel]
//   - [CaptureMTL4MachineLearningCommandEncoder.OriginalObject]
//   - [CaptureMTL4MachineLearningCommandEncoder.PopDebugGroup]
//   - [CaptureMTL4MachineLearningCommandEncoder.PushDebugGroup]
//   - [CaptureMTL4MachineLearningCommandEncoder.SetArgumentTable]
//   - [CaptureMTL4MachineLearningCommandEncoder.SetPipelineState]
//   - [CaptureMTL4MachineLearningCommandEncoder.StreamReference]
//   - [CaptureMTL4MachineLearningCommandEncoder.Touch]
//   - [CaptureMTL4MachineLearningCommandEncoder.TraceContext]
//   - [CaptureMTL4MachineLearningCommandEncoder.TraceStream]
//   - [CaptureMTL4MachineLearningCommandEncoder.UpdateFenceAfterEncoderStages]
//   - [CaptureMTL4MachineLearningCommandEncoder.WaitForFenceBeforeEncoderStages]
//   - [CaptureMTL4MachineLearningCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [CaptureMTL4MachineLearningCommandEncoder.DebugDescription]
//   - [CaptureMTL4MachineLearningCommandEncoder.Description]
//   - [CaptureMTL4MachineLearningCommandEncoder.Hash]
//   - [CaptureMTL4MachineLearningCommandEncoder.Superclass]
type CaptureMTL4MachineLearningCommandEncoder struct {
	objectivec.Object
}

// CaptureMTL4MachineLearningCommandEncoderFromID constructs a [CaptureMTL4MachineLearningCommandEncoder] from an objc.ID.
func CaptureMTL4MachineLearningCommandEncoderFromID(id objc.ID) CaptureMTL4MachineLearningCommandEncoder {
	return CaptureMTL4MachineLearningCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure CaptureMTL4MachineLearningCommandEncoder implements ICaptureMTL4MachineLearningCommandEncoder.
var _ ICaptureMTL4MachineLearningCommandEncoder = CaptureMTL4MachineLearningCommandEncoder{}

// An interface definition for the [CaptureMTL4MachineLearningCommandEncoder] class.
//
// # Methods
//
//   - [ICaptureMTL4MachineLearningCommandEncoder.BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions]
//   - [ICaptureMTL4MachineLearningCommandEncoder.BarrierAfterQueueStagesBeforeStagesVisibilityOptions]
//   - [ICaptureMTL4MachineLearningCommandEncoder.BarrierAfterStagesBeforeQueueStagesVisibilityOptions]
//   - [ICaptureMTL4MachineLearningCommandEncoder.GetBaseObject]
//   - [ICaptureMTL4MachineLearningCommandEncoder.CommandBatchIdOffset]
//   - [ICaptureMTL4MachineLearningCommandEncoder.CommandBatchIdRangeMinMax]
//   - [ICaptureMTL4MachineLearningCommandEncoder.CommandBuffer]
//   - [ICaptureMTL4MachineLearningCommandEncoder.DispatchNetworkWithIntermediatesHeap]
//   - [ICaptureMTL4MachineLearningCommandEncoder.EndEncoding]
//   - [ICaptureMTL4MachineLearningCommandEncoder.EndEncodingAndRetrieveProgramAddressTable]
//   - [ICaptureMTL4MachineLearningCommandEncoder.FilterCounterRangeWithFirstBatchLastBatchFilterIndex]
//   - [ICaptureMTL4MachineLearningCommandEncoder.InsertDebugSignpost]
//   - [ICaptureMTL4MachineLearningCommandEncoder.Label]
//   - [ICaptureMTL4MachineLearningCommandEncoder.SetLabel]
//   - [ICaptureMTL4MachineLearningCommandEncoder.OriginalObject]
//   - [ICaptureMTL4MachineLearningCommandEncoder.PopDebugGroup]
//   - [ICaptureMTL4MachineLearningCommandEncoder.PushDebugGroup]
//   - [ICaptureMTL4MachineLearningCommandEncoder.SetArgumentTable]
//   - [ICaptureMTL4MachineLearningCommandEncoder.SetPipelineState]
//   - [ICaptureMTL4MachineLearningCommandEncoder.StreamReference]
//   - [ICaptureMTL4MachineLearningCommandEncoder.Touch]
//   - [ICaptureMTL4MachineLearningCommandEncoder.TraceContext]
//   - [ICaptureMTL4MachineLearningCommandEncoder.TraceStream]
//   - [ICaptureMTL4MachineLearningCommandEncoder.UpdateFenceAfterEncoderStages]
//   - [ICaptureMTL4MachineLearningCommandEncoder.WaitForFenceBeforeEncoderStages]
//   - [ICaptureMTL4MachineLearningCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [ICaptureMTL4MachineLearningCommandEncoder.DebugDescription]
//   - [ICaptureMTL4MachineLearningCommandEncoder.Description]
//   - [ICaptureMTL4MachineLearningCommandEncoder.Hash]
//   - [ICaptureMTL4MachineLearningCommandEncoder.Superclass]
type ICaptureMTL4MachineLearningCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64)
	BarrierAfterQueueStagesBeforeStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64)
	BarrierAfterStagesBeforeQueueStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64)
	GetBaseObject() unsafe.Pointer
	CommandBatchIdOffset() uint32
	CommandBatchIdRangeMinMax(min *uint32, max *uint32) bool
	CommandBuffer() unsafe.Pointer
	DispatchNetworkWithIntermediatesHeap(heap objectivec.IObject)
	EndEncoding()
	EndEncodingAndRetrieveProgramAddressTable() objectivec.IObject
	FilterCounterRangeWithFirstBatchLastBatchFilterIndex(batch uint32, batch2 uint32, index uint32)
	InsertDebugSignpost(signpost objectivec.IObject)
	Label() string
	SetLabel(value string)
	OriginalObject() objectivec.IObject
	PopDebugGroup()
	PushDebugGroup(group objectivec.IObject)
	SetArgumentTable(table objectivec.IObject)
	SetPipelineState(state objectivec.IObject)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UpdateFenceAfterEncoderStages(fence objectivec.IObject, stages uint64)
	WaitForFenceBeforeEncoderStages(fence objectivec.IObject, stages uint64)
	InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTL4MachineLearningCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTL4MachineLearningCommandEncoder) Init() CaptureMTL4MachineLearningCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTL4MachineLearningCommandEncoder](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTL4MachineLearningCommandEncoder) Autorelease() CaptureMTL4MachineLearningCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTL4MachineLearningCommandEncoder](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTL4MachineLearningCommandEncoder creates a new CaptureMTL4MachineLearningCommandEncoder instance.
func NewCaptureMTL4MachineLearningCommandEncoder() CaptureMTL4MachineLearningCommandEncoder {
	class := getCaptureMTL4MachineLearningCommandEncoderClass()
	rv := objc.SendIfResponds[CaptureMTL4MachineLearningCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTL4MachineLearningCommandEncoderWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTL4MachineLearningCommandEncoder {
	instance := getCaptureMTL4MachineLearningCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTL4MachineLearningCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return CaptureMTL4MachineLearningCommandEncoderFromID(rv)
}

func (c CaptureMTL4MachineLearningCommandEncoder) BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterEncoderStages:beforeEncoderStages:visibilityOptions:"), stages, stages2, options)
}
func (c CaptureMTL4MachineLearningCommandEncoder) BarrierAfterQueueStagesBeforeStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterQueueStages:beforeStages:visibilityOptions:"), stages, stages2, options)
}
func (c CaptureMTL4MachineLearningCommandEncoder) BarrierAfterStagesBeforeQueueStagesVisibilityOptions(stages uint64, stages2 uint64, options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterStages:beforeQueueStages:visibilityOptions:"), stages, stages2, options)
}
func (c CaptureMTL4MachineLearningCommandEncoder) CommandBatchIdOffset() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("commandBatchIdOffset"))
	return rv
}
func (c CaptureMTL4MachineLearningCommandEncoder) CommandBatchIdRangeMinMax(min *uint32, max *uint32) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("commandBatchIdRangeMin:max:"), unsafe.Pointer(min), unsafe.Pointer(max))
	return rv
}
func (c CaptureMTL4MachineLearningCommandEncoder) DispatchNetworkWithIntermediatesHeap(heap objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("dispatchNetworkWithIntermediatesHeap:"), heap)
}
func (c CaptureMTL4MachineLearningCommandEncoder) EndEncoding() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("endEncoding"))
}
func (c CaptureMTL4MachineLearningCommandEncoder) EndEncodingAndRetrieveProgramAddressTable() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("endEncodingAndRetrieveProgramAddressTable"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4MachineLearningCommandEncoder) FilterCounterRangeWithFirstBatchLastBatchFilterIndex(batch uint32, batch2 uint32, index uint32) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("filterCounterRangeWithFirstBatch:lastBatch:filterIndex:"), batch, batch2, index)
}
func (c CaptureMTL4MachineLearningCommandEncoder) InsertDebugSignpost(signpost objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertDebugSignpost:"), signpost)
}
func (c CaptureMTL4MachineLearningCommandEncoder) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTL4MachineLearningCommandEncoder) PopDebugGroup() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTL4MachineLearningCommandEncoder) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTL4MachineLearningCommandEncoder) SetArgumentTable(table objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setArgumentTable:"), table)
}
func (c CaptureMTL4MachineLearningCommandEncoder) SetPipelineState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setPipelineState:"), state)
}
func (c CaptureMTL4MachineLearningCommandEncoder) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTL4MachineLearningCommandEncoder) UpdateFenceAfterEncoderStages(fence objectivec.IObject, stages uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updateFence:afterEncoderStages:"), fence, stages)
}
func (c CaptureMTL4MachineLearningCommandEncoder) WaitForFenceBeforeEncoderStages(fence objectivec.IObject, stages uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForFence:beforeEncoderStages:"), fence, stages)
}
func (c CaptureMTL4MachineLearningCommandEncoder) InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTL4MachineLearningCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTL4MachineLearningCommandEncoder](c.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return rv
}

func (c CaptureMTL4MachineLearningCommandEncoder) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTL4MachineLearningCommandEncoder) CommandBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("commandBuffer"))
	return rv
}
func (c CaptureMTL4MachineLearningCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4MachineLearningCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4MachineLearningCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTL4MachineLearningCommandEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTL4MachineLearningCommandEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTL4MachineLearningCommandEncoder) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTL4MachineLearningCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTL4MachineLearningCommandEncoder) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTL4MachineLearningCommandEncoder) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
