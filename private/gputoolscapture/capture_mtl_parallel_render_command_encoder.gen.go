// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLParallelRenderCommandEncoder] class.
var (
	_CaptureMTLParallelRenderCommandEncoderClass     CaptureMTLParallelRenderCommandEncoderClass
	_CaptureMTLParallelRenderCommandEncoderClassOnce sync.Once
)

func getCaptureMTLParallelRenderCommandEncoderClass() CaptureMTLParallelRenderCommandEncoderClass {
	_CaptureMTLParallelRenderCommandEncoderClassOnce.Do(func() {
		_CaptureMTLParallelRenderCommandEncoderClass = CaptureMTLParallelRenderCommandEncoderClass{class: objc.GetClass("CaptureMTLParallelRenderCommandEncoder")}
	})
	return _CaptureMTLParallelRenderCommandEncoderClass
}

// GetCaptureMTLParallelRenderCommandEncoderClass returns the class object for CaptureMTLParallelRenderCommandEncoder.
func GetCaptureMTLParallelRenderCommandEncoderClass() CaptureMTLParallelRenderCommandEncoderClass {
	return getCaptureMTLParallelRenderCommandEncoderClass()
}

type CaptureMTLParallelRenderCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLParallelRenderCommandEncoderClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLParallelRenderCommandEncoderClass) Alloc() CaptureMTLParallelRenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLParallelRenderCommandEncoder](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLParallelRenderCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [CaptureMTLParallelRenderCommandEncoder.GetBaseObject]
//   - [CaptureMTLParallelRenderCommandEncoder.CommandBuffer]
//   - [CaptureMTLParallelRenderCommandEncoder.Device]
//   - [CaptureMTLParallelRenderCommandEncoder.EndEncoding]
//   - [CaptureMTLParallelRenderCommandEncoder.InsertDebugSignpost]
//   - [CaptureMTLParallelRenderCommandEncoder.InsertSplit]
//   - [CaptureMTLParallelRenderCommandEncoder.Label]
//   - [CaptureMTLParallelRenderCommandEncoder.SetLabel]
//   - [CaptureMTLParallelRenderCommandEncoder.OriginalObject]
//   - [CaptureMTLParallelRenderCommandEncoder.PopDebugGroup]
//   - [CaptureMTLParallelRenderCommandEncoder.PushDebugGroup]
//   - [CaptureMTLParallelRenderCommandEncoder.RenderCommandEncoder]
//   - [CaptureMTLParallelRenderCommandEncoder.SampledRenderCommandEncoderWithProgramInfoBufferCapacity]
//   - [CaptureMTLParallelRenderCommandEncoder.SeparateCommits]
//   - [CaptureMTLParallelRenderCommandEncoder.SetColorStoreActionAtIndex]
//   - [CaptureMTLParallelRenderCommandEncoder.SetColorStoreActionOptionsAtIndex]
//   - [CaptureMTLParallelRenderCommandEncoder.SetDepthStoreAction]
//   - [CaptureMTLParallelRenderCommandEncoder.SetDepthStoreActionOptions]
//   - [CaptureMTLParallelRenderCommandEncoder.SetSeparateCommits]
//   - [CaptureMTLParallelRenderCommandEncoder.SetStencilStoreAction]
//   - [CaptureMTLParallelRenderCommandEncoder.SetStencilStoreActionOptions]
//   - [CaptureMTLParallelRenderCommandEncoder.StreamReference]
//   - [CaptureMTLParallelRenderCommandEncoder.Touch]
//   - [CaptureMTLParallelRenderCommandEncoder.TraceContext]
//   - [CaptureMTLParallelRenderCommandEncoder.TraceStream]
//   - [CaptureMTLParallelRenderCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [CaptureMTLParallelRenderCommandEncoder.DebugDescription]
//   - [CaptureMTLParallelRenderCommandEncoder.Description]
//   - [CaptureMTLParallelRenderCommandEncoder.Hash]
//   - [CaptureMTLParallelRenderCommandEncoder.Superclass]
type CaptureMTLParallelRenderCommandEncoder struct {
	objectivec.Object
}

// CaptureMTLParallelRenderCommandEncoderFromID constructs a [CaptureMTLParallelRenderCommandEncoder] from an objc.ID.
func CaptureMTLParallelRenderCommandEncoderFromID(id objc.ID) CaptureMTLParallelRenderCommandEncoder {
	return CaptureMTLParallelRenderCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLParallelRenderCommandEncoder implements ICaptureMTLParallelRenderCommandEncoder.
var _ ICaptureMTLParallelRenderCommandEncoder = CaptureMTLParallelRenderCommandEncoder{}

// An interface definition for the [CaptureMTLParallelRenderCommandEncoder] class.
//
// # Methods
//
//   - [ICaptureMTLParallelRenderCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [ICaptureMTLParallelRenderCommandEncoder.GetBaseObject]
//   - [ICaptureMTLParallelRenderCommandEncoder.CommandBuffer]
//   - [ICaptureMTLParallelRenderCommandEncoder.Device]
//   - [ICaptureMTLParallelRenderCommandEncoder.EndEncoding]
//   - [ICaptureMTLParallelRenderCommandEncoder.InsertDebugSignpost]
//   - [ICaptureMTLParallelRenderCommandEncoder.InsertSplit]
//   - [ICaptureMTLParallelRenderCommandEncoder.Label]
//   - [ICaptureMTLParallelRenderCommandEncoder.SetLabel]
//   - [ICaptureMTLParallelRenderCommandEncoder.OriginalObject]
//   - [ICaptureMTLParallelRenderCommandEncoder.PopDebugGroup]
//   - [ICaptureMTLParallelRenderCommandEncoder.PushDebugGroup]
//   - [ICaptureMTLParallelRenderCommandEncoder.RenderCommandEncoder]
//   - [ICaptureMTLParallelRenderCommandEncoder.SampledRenderCommandEncoderWithProgramInfoBufferCapacity]
//   - [ICaptureMTLParallelRenderCommandEncoder.SeparateCommits]
//   - [ICaptureMTLParallelRenderCommandEncoder.SetColorStoreActionAtIndex]
//   - [ICaptureMTLParallelRenderCommandEncoder.SetColorStoreActionOptionsAtIndex]
//   - [ICaptureMTLParallelRenderCommandEncoder.SetDepthStoreAction]
//   - [ICaptureMTLParallelRenderCommandEncoder.SetDepthStoreActionOptions]
//   - [ICaptureMTLParallelRenderCommandEncoder.SetSeparateCommits]
//   - [ICaptureMTLParallelRenderCommandEncoder.SetStencilStoreAction]
//   - [ICaptureMTLParallelRenderCommandEncoder.SetStencilStoreActionOptions]
//   - [ICaptureMTLParallelRenderCommandEncoder.StreamReference]
//   - [ICaptureMTLParallelRenderCommandEncoder.Touch]
//   - [ICaptureMTLParallelRenderCommandEncoder.TraceContext]
//   - [ICaptureMTLParallelRenderCommandEncoder.TraceStream]
//   - [ICaptureMTLParallelRenderCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [ICaptureMTLParallelRenderCommandEncoder.DebugDescription]
//   - [ICaptureMTLParallelRenderCommandEncoder.Description]
//   - [ICaptureMTLParallelRenderCommandEncoder.Hash]
//   - [ICaptureMTLParallelRenderCommandEncoder.Superclass]
type ICaptureMTLParallelRenderCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64)
	GetBaseObject() unsafe.Pointer
	CommandBuffer() ICaptureMTLCommandBuffer
	Device() unsafe.Pointer
	EndEncoding()
	InsertDebugSignpost(signpost objectivec.IObject)
	InsertSplit()
	Label() string
	SetLabel(value string)
	OriginalObject() objectivec.IObject
	PopDebugGroup()
	PushDebugGroup(group objectivec.IObject)
	RenderCommandEncoder() objectivec.IObject
	SampledRenderCommandEncoderWithProgramInfoBufferCapacity(buffer unsafe.Pointer, capacity uint64) objectivec.IObject
	SeparateCommits() bool
	SetColorStoreActionAtIndex(action uint64, index uint64)
	SetColorStoreActionOptionsAtIndex(options uint64, index uint64)
	SetDepthStoreAction(action uint64)
	SetDepthStoreActionOptions(options uint64)
	SetSeparateCommits(commits bool)
	SetStencilStoreAction(action uint64)
	SetStencilStoreActionOptions(options uint64)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLParallelRenderCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLParallelRenderCommandEncoder) Init() CaptureMTLParallelRenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLParallelRenderCommandEncoder](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLParallelRenderCommandEncoder) Autorelease() CaptureMTLParallelRenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLParallelRenderCommandEncoder](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLParallelRenderCommandEncoder creates a new CaptureMTLParallelRenderCommandEncoder instance.
func NewCaptureMTLParallelRenderCommandEncoder() CaptureMTLParallelRenderCommandEncoder {
	class := getCaptureMTLParallelRenderCommandEncoderClass()
	rv := objc.SendIfResponds[CaptureMTLParallelRenderCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLParallelRenderCommandEncoderWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLParallelRenderCommandEncoder {
	instance := getCaptureMTLParallelRenderCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLParallelRenderCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return CaptureMTLParallelRenderCommandEncoderFromID(rv)
}

func (c CaptureMTLParallelRenderCommandEncoder) BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterQueueStages:beforeStages:"), stages, stages2)
}
func (c CaptureMTLParallelRenderCommandEncoder) EndEncoding() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("endEncoding"))
}
func (c CaptureMTLParallelRenderCommandEncoder) InsertDebugSignpost(signpost objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertDebugSignpost:"), signpost)
}
func (c CaptureMTLParallelRenderCommandEncoder) InsertSplit() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertSplit"))
}
func (c CaptureMTLParallelRenderCommandEncoder) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLParallelRenderCommandEncoder) PopDebugGroup() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTLParallelRenderCommandEncoder) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTLParallelRenderCommandEncoder) RenderCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("renderCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLParallelRenderCommandEncoder) SampledRenderCommandEncoderWithProgramInfoBufferCapacity(buffer unsafe.Pointer, capacity uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("sampledRenderCommandEncoderWithProgramInfoBuffer:capacity:"), buffer, capacity)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLParallelRenderCommandEncoder) SeparateCommits() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("separateCommits"))
	return rv
}
func (c CaptureMTLParallelRenderCommandEncoder) SetColorStoreActionAtIndex(action uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorStoreAction:atIndex:"), action, index)
}
func (c CaptureMTLParallelRenderCommandEncoder) SetColorStoreActionOptionsAtIndex(options uint64, index uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setColorStoreActionOptions:atIndex:"), options, index)
}
func (c CaptureMTLParallelRenderCommandEncoder) SetDepthStoreAction(action uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthStoreAction:"), action)
}
func (c CaptureMTLParallelRenderCommandEncoder) SetDepthStoreActionOptions(options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setDepthStoreActionOptions:"), options)
}
func (c CaptureMTLParallelRenderCommandEncoder) SetSeparateCommits(commits bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setSeparateCommits:"), commits)
}
func (c CaptureMTLParallelRenderCommandEncoder) SetStencilStoreAction(action uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStencilStoreAction:"), action)
}
func (c CaptureMTLParallelRenderCommandEncoder) SetStencilStoreActionOptions(options uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setStencilStoreActionOptions:"), options)
}
func (c CaptureMTLParallelRenderCommandEncoder) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLParallelRenderCommandEncoder) InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLParallelRenderCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLParallelRenderCommandEncoder](c.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return rv
}

func (c CaptureMTLParallelRenderCommandEncoder) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLParallelRenderCommandEncoder) CommandBuffer() ICaptureMTLCommandBuffer {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("commandBuffer"))
	return CaptureMTLCommandBufferFromID(objc.ID(rv))
}
func (c CaptureMTLParallelRenderCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLParallelRenderCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLParallelRenderCommandEncoder) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLParallelRenderCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLParallelRenderCommandEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLParallelRenderCommandEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLParallelRenderCommandEncoder) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLParallelRenderCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLParallelRenderCommandEncoder) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLParallelRenderCommandEncoder) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
