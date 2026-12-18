// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLResourceStateCommandEncoder] class.
var (
	_CaptureMTLResourceStateCommandEncoderClass     CaptureMTLResourceStateCommandEncoderClass
	_CaptureMTLResourceStateCommandEncoderClassOnce sync.Once
)

func getCaptureMTLResourceStateCommandEncoderClass() CaptureMTLResourceStateCommandEncoderClass {
	_CaptureMTLResourceStateCommandEncoderClassOnce.Do(func() {
		_CaptureMTLResourceStateCommandEncoderClass = CaptureMTLResourceStateCommandEncoderClass{class: objc.GetClass("CaptureMTLResourceStateCommandEncoder")}
	})
	return _CaptureMTLResourceStateCommandEncoderClass
}

// GetCaptureMTLResourceStateCommandEncoderClass returns the class object for CaptureMTLResourceStateCommandEncoder.
func GetCaptureMTLResourceStateCommandEncoderClass() CaptureMTLResourceStateCommandEncoderClass {
	return getCaptureMTLResourceStateCommandEncoderClass()
}

type CaptureMTLResourceStateCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLResourceStateCommandEncoderClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLResourceStateCommandEncoderClass) Alloc() CaptureMTLResourceStateCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLResourceStateCommandEncoder](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLResourceStateCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [CaptureMTLResourceStateCommandEncoder.GetBaseObject]
//   - [CaptureMTLResourceStateCommandEncoder.CopyMappingStateFromTextureMipLevelSliceToBufferOffsetNumTiles]
//   - [CaptureMTLResourceStateCommandEncoder.Device]
//   - [CaptureMTLResourceStateCommandEncoder.EndEncoding]
//   - [CaptureMTLResourceStateCommandEncoder.InsertDebugSignpost]
//   - [CaptureMTLResourceStateCommandEncoder.InsertSplit]
//   - [CaptureMTLResourceStateCommandEncoder.Label]
//   - [CaptureMTLResourceStateCommandEncoder.SetLabel]
//   - [CaptureMTLResourceStateCommandEncoder.OriginalObject]
//   - [CaptureMTLResourceStateCommandEncoder.PopDebugGroup]
//   - [CaptureMTLResourceStateCommandEncoder.PushDebugGroup]
//   - [CaptureMTLResourceStateCommandEncoder.StreamReference]
//   - [CaptureMTLResourceStateCommandEncoder.Touch]
//   - [CaptureMTLResourceStateCommandEncoder.TraceContext]
//   - [CaptureMTLResourceStateCommandEncoder.TraceStream]
//   - [CaptureMTLResourceStateCommandEncoder.UpdateFence]
//   - [CaptureMTLResourceStateCommandEncoder.UpdateTextureMappingModeIndirectBufferIndirectBufferOffset]
//   - [CaptureMTLResourceStateCommandEncoder.UpdateTextureMappingsModeRegionsMipLevelsSlicesNumRegions]
//   - [CaptureMTLResourceStateCommandEncoder.WaitForFence]
//   - [CaptureMTLResourceStateCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [CaptureMTLResourceStateCommandEncoder.DebugDescription]
//   - [CaptureMTLResourceStateCommandEncoder.Description]
//   - [CaptureMTLResourceStateCommandEncoder.Hash]
//   - [CaptureMTLResourceStateCommandEncoder.Superclass]
type CaptureMTLResourceStateCommandEncoder struct {
	objectivec.Object
}

// CaptureMTLResourceStateCommandEncoderFromID constructs a [CaptureMTLResourceStateCommandEncoder] from an objc.ID.
func CaptureMTLResourceStateCommandEncoderFromID(id objc.ID) CaptureMTLResourceStateCommandEncoder {
	return CaptureMTLResourceStateCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLResourceStateCommandEncoder implements ICaptureMTLResourceStateCommandEncoder.
var _ ICaptureMTLResourceStateCommandEncoder = CaptureMTLResourceStateCommandEncoder{}

// An interface definition for the [CaptureMTLResourceStateCommandEncoder] class.
//
// # Methods
//
//   - [ICaptureMTLResourceStateCommandEncoder.BarrierAfterQueueStagesBeforeStages]
//   - [ICaptureMTLResourceStateCommandEncoder.GetBaseObject]
//   - [ICaptureMTLResourceStateCommandEncoder.CopyMappingStateFromTextureMipLevelSliceToBufferOffsetNumTiles]
//   - [ICaptureMTLResourceStateCommandEncoder.Device]
//   - [ICaptureMTLResourceStateCommandEncoder.EndEncoding]
//   - [ICaptureMTLResourceStateCommandEncoder.InsertDebugSignpost]
//   - [ICaptureMTLResourceStateCommandEncoder.InsertSplit]
//   - [ICaptureMTLResourceStateCommandEncoder.Label]
//   - [ICaptureMTLResourceStateCommandEncoder.SetLabel]
//   - [ICaptureMTLResourceStateCommandEncoder.OriginalObject]
//   - [ICaptureMTLResourceStateCommandEncoder.PopDebugGroup]
//   - [ICaptureMTLResourceStateCommandEncoder.PushDebugGroup]
//   - [ICaptureMTLResourceStateCommandEncoder.StreamReference]
//   - [ICaptureMTLResourceStateCommandEncoder.Touch]
//   - [ICaptureMTLResourceStateCommandEncoder.TraceContext]
//   - [ICaptureMTLResourceStateCommandEncoder.TraceStream]
//   - [ICaptureMTLResourceStateCommandEncoder.UpdateFence]
//   - [ICaptureMTLResourceStateCommandEncoder.UpdateTextureMappingModeIndirectBufferIndirectBufferOffset]
//   - [ICaptureMTLResourceStateCommandEncoder.UpdateTextureMappingsModeRegionsMipLevelsSlicesNumRegions]
//   - [ICaptureMTLResourceStateCommandEncoder.WaitForFence]
//   - [ICaptureMTLResourceStateCommandEncoder.InitWithBaseObjectCaptureCommandBuffer]
//   - [ICaptureMTLResourceStateCommandEncoder.DebugDescription]
//   - [ICaptureMTLResourceStateCommandEncoder.Description]
//   - [ICaptureMTLResourceStateCommandEncoder.Hash]
//   - [ICaptureMTLResourceStateCommandEncoder.Superclass]
type ICaptureMTLResourceStateCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64)
	GetBaseObject() unsafe.Pointer
	CopyMappingStateFromTextureMipLevelSliceToBufferOffsetNumTiles(texture objectivec.IObject, level uint64, slice uint64, buffer objectivec.IObject, offset uint64, tiles uint64)
	Device() unsafe.Pointer
	EndEncoding()
	InsertDebugSignpost(signpost objectivec.IObject)
	InsertSplit()
	Label() string
	SetLabel(value string)
	OriginalObject() objectivec.IObject
	PopDebugGroup()
	PushDebugGroup(group objectivec.IObject)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	UpdateFence(fence objectivec.IObject)
	UpdateTextureMappingModeIndirectBufferIndirectBufferOffset(mapping objectivec.IObject, mode uint64, buffer objectivec.IObject, offset uint64)
	UpdateTextureMappingsModeRegionsMipLevelsSlicesNumRegions(mappings objectivec.IObject, mode uint64, regions unsafe.Pointer, levels *uint64, slices *uint64, regions2 uint64)
	WaitForFence(fence objectivec.IObject)
	InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLResourceStateCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLResourceStateCommandEncoder) Init() CaptureMTLResourceStateCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLResourceStateCommandEncoder](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLResourceStateCommandEncoder) Autorelease() CaptureMTLResourceStateCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLResourceStateCommandEncoder](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLResourceStateCommandEncoder creates a new CaptureMTLResourceStateCommandEncoder instance.
func NewCaptureMTLResourceStateCommandEncoder() CaptureMTLResourceStateCommandEncoder {
	class := getCaptureMTLResourceStateCommandEncoderClass()
	rv := objc.SendIfResponds[CaptureMTLResourceStateCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLResourceStateCommandEncoderWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLResourceStateCommandEncoder {
	instance := getCaptureMTLResourceStateCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLResourceStateCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return CaptureMTLResourceStateCommandEncoderFromID(rv)
}

func (c CaptureMTLResourceStateCommandEncoder) BarrierAfterQueueStagesBeforeStages(stages uint64, stages2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("barrierAfterQueueStages:beforeStages:"), stages, stages2)
}
func (c CaptureMTLResourceStateCommandEncoder) CopyMappingStateFromTextureMipLevelSliceToBufferOffsetNumTiles(texture objectivec.IObject, level uint64, slice uint64, buffer objectivec.IObject, offset uint64, tiles uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("copyMappingStateFromTexture:mipLevel:slice:toBuffer:offset:numTiles:"), texture, level, slice, buffer, offset, tiles)
}
func (c CaptureMTLResourceStateCommandEncoder) EndEncoding() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("endEncoding"))
}
func (c CaptureMTLResourceStateCommandEncoder) InsertDebugSignpost(signpost objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertDebugSignpost:"), signpost)
}
func (c CaptureMTLResourceStateCommandEncoder) InsertSplit() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("insertSplit"))
}
func (c CaptureMTLResourceStateCommandEncoder) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLResourceStateCommandEncoder) PopDebugGroup() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("popDebugGroup"))
}
func (c CaptureMTLResourceStateCommandEncoder) PushDebugGroup(group objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("pushDebugGroup:"), group)
}
func (c CaptureMTLResourceStateCommandEncoder) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLResourceStateCommandEncoder) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updateFence:"), fence)
}
func (c CaptureMTLResourceStateCommandEncoder) UpdateTextureMappingModeIndirectBufferIndirectBufferOffset(mapping objectivec.IObject, mode uint64, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updateTextureMapping:mode:indirectBuffer:indirectBufferOffset:"), mapping, mode, buffer, offset)
}
func (c CaptureMTLResourceStateCommandEncoder) UpdateTextureMappingsModeRegionsMipLevelsSlicesNumRegions(mappings objectivec.IObject, mode uint64, regions unsafe.Pointer, levels *uint64, slices *uint64, regions2 uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updateTextureMappings:mode:regions:mipLevels:slices:numRegions:"), mappings, mode, regions, unsafe.Pointer(levels), unsafe.Pointer(slices), regions2)
}
func (c CaptureMTLResourceStateCommandEncoder) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("waitForFence:"), fence)
}
func (c CaptureMTLResourceStateCommandEncoder) InitWithBaseObjectCaptureCommandBuffer(object objectivec.IObject, buffer objectivec.IObject) CaptureMTLResourceStateCommandEncoder {
	rv := objc.SendIfResponds[CaptureMTLResourceStateCommandEncoder](c.ID, objc.Sel("initWithBaseObject:captureCommandBuffer:"), object, buffer)
	return rv
}

func (c CaptureMTLResourceStateCommandEncoder) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLResourceStateCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLResourceStateCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLResourceStateCommandEncoder) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLResourceStateCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLResourceStateCommandEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLResourceStateCommandEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLResourceStateCommandEncoder) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLResourceStateCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLResourceStateCommandEncoder) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLResourceStateCommandEncoder) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
