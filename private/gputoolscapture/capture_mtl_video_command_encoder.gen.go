// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLVideoCommandEncoder] class.
var (
	_CaptureMTLVideoCommandEncoderClass     CaptureMTLVideoCommandEncoderClass
	_CaptureMTLVideoCommandEncoderClassOnce sync.Once
)

func getCaptureMTLVideoCommandEncoderClass() CaptureMTLVideoCommandEncoderClass {
	_CaptureMTLVideoCommandEncoderClassOnce.Do(func() {
		_CaptureMTLVideoCommandEncoderClass = CaptureMTLVideoCommandEncoderClass{class: objc.GetClass("CaptureMTLVideoCommandEncoder")}
	})
	return _CaptureMTLVideoCommandEncoderClass
}

// GetCaptureMTLVideoCommandEncoderClass returns the class object for CaptureMTLVideoCommandEncoder.
func GetCaptureMTLVideoCommandEncoderClass() CaptureMTLVideoCommandEncoderClass {
	return getCaptureMTLVideoCommandEncoderClass()
}

type CaptureMTLVideoCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLVideoCommandEncoderClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLVideoCommandEncoderClass) Alloc() CaptureMTLVideoCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLVideoCommandEncoder](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLVideoCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [CaptureMTLVideoCommandEncoder.GetBaseObject]
//   - [CaptureMTLVideoCommandEncoder.Device]
//   - [CaptureMTLVideoCommandEncoder.EndEncoding]
//   - [CaptureMTLVideoCommandEncoder.GenerateMotionVectorsForTexturePreviousTextureResultBufferBufferOffset]
//   - [CaptureMTLVideoCommandEncoder.InsertDebugSignpost]
//   - [CaptureMTLVideoCommandEncoder.InsertSplit]
//   - [CaptureMTLVideoCommandEncoder.Label]
//   - [CaptureMTLVideoCommandEncoder.SetLabel]
//   - [CaptureMTLVideoCommandEncoder.OriginalObject]
//   - [CaptureMTLVideoCommandEncoder.PopDebugGroup]
//   - [CaptureMTLVideoCommandEncoder.PushDebugGroup]
//   - [CaptureMTLVideoCommandEncoder.SetMotionEstimationPipeline]
//   - [CaptureMTLVideoCommandEncoder.StreamReference]
//   - [CaptureMTLVideoCommandEncoder.Touch]
//   - [CaptureMTLVideoCommandEncoder.TraceContext]
//   - [CaptureMTLVideoCommandEncoder.TraceStream]
//   - [CaptureMTLVideoCommandEncoder.UpdateFence]
//   - [CaptureMTLVideoCommandEncoder.WaitForFence]
//   - [CaptureMTLVideoCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [CaptureMTLVideoCommandEncoder.DebugDescription]
//   - [CaptureMTLVideoCommandEncoder.Description]
//   - [CaptureMTLVideoCommandEncoder.Hash]
//   - [CaptureMTLVideoCommandEncoder.Superclass]
type CaptureMTLVideoCommandEncoder struct {
	objectivec.Object
}

// CaptureMTLVideoCommandEncoderFromID constructs a [CaptureMTLVideoCommandEncoder] from an objc.ID.
func CaptureMTLVideoCommandEncoderFromID(id objc.ID) CaptureMTLVideoCommandEncoder {
	return CaptureMTLVideoCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLVideoCommandEncoder implements ICaptureMTLVideoCommandEncoder.
var _ ICaptureMTLVideoCommandEncoder = CaptureMTLVideoCommandEncoder{}

// An interface definition for the [CaptureMTLVideoCommandEncoder] class.
//
// # Methods
//
//   - [ICaptureMTLVideoCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [ICaptureMTLVideoCommandEncoder.GetBaseObject]
//   - [ICaptureMTLVideoCommandEncoder.Device]
//   - [ICaptureMTLVideoCommandEncoder.EndEncoding]
//   - [ICaptureMTLVideoCommandEncoder.GenerateMotionVectorsForTexturePreviousTextureResultBufferBufferOffset]
//   - [ICaptureMTLVideoCommandEncoder.InsertDebugSignpost]
//   - [ICaptureMTLVideoCommandEncoder.InsertSplit]
//   - [ICaptureMTLVideoCommandEncoder.Label]
//   - [ICaptureMTLVideoCommandEncoder.SetLabel]
//   - [ICaptureMTLVideoCommandEncoder.OriginalObject]
//   - [ICaptureMTLVideoCommandEncoder.PopDebugGroup]
//   - [ICaptureMTLVideoCommandEncoder.PushDebugGroup]
//   - [ICaptureMTLVideoCommandEncoder.SetMotionEstimationPipeline]
//   - [ICaptureMTLVideoCommandEncoder.StreamReference]
//   - [ICaptureMTLVideoCommandEncoder.Touch]
//   - [ICaptureMTLVideoCommandEncoder.TraceContext]
//   - [ICaptureMTLVideoCommandEncoder.TraceStream]
//   - [ICaptureMTLVideoCommandEncoder.UpdateFence]
//   - [ICaptureMTLVideoCommandEncoder.WaitForFence]
//   - [ICaptureMTLVideoCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [ICaptureMTLVideoCommandEncoder.DebugDescription]
//   - [ICaptureMTLVideoCommandEncoder.Description]
//   - [ICaptureMTLVideoCommandEncoder.Hash]
//   - [ICaptureMTLVideoCommandEncoder.Superclass]
type ICaptureMTLVideoCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64)
	GetBaseObject() unsafe.Pointer
	Device() unsafe.Pointer
	EndEncoding()
	GenerateMotionVectorsForTexturePreviousTextureResultBufferBufferOffset(texture objectivec.IObject, texture2 objectivec.IObject, buffer objectivec.IObject, offset uint64)
	InsertDebugSignpost(signpost objectivec.IObject)
	InsertSplit()
	Label() string
	SetLabel(value string)
	OriginalObject() objectivec.IObject
	PopDebugGroup()
	PushDebugGroup(group objectivec.IObject)
	SetMotionEstimationPipeline(pipeline objectivec.IObject)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UpdateFence(fence objectivec.IObject)
	WaitForFence(fence objectivec.IObject)
	InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLVideoCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLVideoCommandEncoder) Init() CaptureMTLVideoCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLVideoCommandEncoder](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLVideoCommandEncoder) Autorelease() CaptureMTLVideoCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLVideoCommandEncoder](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLVideoCommandEncoder creates a new CaptureMTLVideoCommandEncoder instance.
func NewCaptureMTLVideoCommandEncoder() CaptureMTLVideoCommandEncoder {
	class := getCaptureMTLVideoCommandEncoderClass()
	rv := objc.SendIfResponds[CaptureMTLVideoCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLVideoCommandEncoderWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLVideoCommandEncoder {
	instance := getCaptureMTLVideoCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLVideoCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return CaptureMTLVideoCommandEncoderFromID(rv)
}

func (c CaptureMTLVideoCommandEncoder) BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterQueueStages:beforeStages:"), stages, stages2)
}
func (c CaptureMTLVideoCommandEncoder) EndEncoding() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("endEncoding"))
}
func (c CaptureMTLVideoCommandEncoder) GenerateMotionVectorsForTexturePreviousTextureResultBufferBufferOffset(texture objectivec.IObject, texture2 objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("generateMotionVectorsForTexture:previousTexture:resultBuffer:bufferOffset:"), texture, texture2, buffer, offset)
}
func (c CaptureMTLVideoCommandEncoder) InsertDebugSignpost(signpost objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertDebugSignpost:"), signpost)
}
func (c CaptureMTLVideoCommandEncoder) InsertSplit() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertSplit"))
}
func (c CaptureMTLVideoCommandEncoder) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLVideoCommandEncoder) PopDebugGroup() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTLVideoCommandEncoder) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTLVideoCommandEncoder) SetMotionEstimationPipeline(pipeline objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMotionEstimationPipeline:"), pipeline)
}
func (c CaptureMTLVideoCommandEncoder) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLVideoCommandEncoder) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updateFence:"), fence)
}
func (c CaptureMTLVideoCommandEncoder) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForFence:"), fence)
}
func (c CaptureMTLVideoCommandEncoder) InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLVideoCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLVideoCommandEncoder](c.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return rv
}

func (c CaptureMTLVideoCommandEncoder) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLVideoCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLVideoCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLVideoCommandEncoder) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLVideoCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLVideoCommandEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLVideoCommandEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLVideoCommandEncoder) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLVideoCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLVideoCommandEncoder) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLVideoCommandEncoder) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
