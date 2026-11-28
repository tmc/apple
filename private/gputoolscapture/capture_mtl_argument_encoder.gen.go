// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLArgumentEncoder] class.
var (
	_CaptureMTLArgumentEncoderClass     CaptureMTLArgumentEncoderClass
	_CaptureMTLArgumentEncoderClassOnce sync.Once
)

func getCaptureMTLArgumentEncoderClass() CaptureMTLArgumentEncoderClass {
	_CaptureMTLArgumentEncoderClassOnce.Do(func() {
		_CaptureMTLArgumentEncoderClass = CaptureMTLArgumentEncoderClass{class: objc.GetClass("CaptureMTLArgumentEncoder")}
	})
	return _CaptureMTLArgumentEncoderClass
}

// GetCaptureMTLArgumentEncoderClass returns the class object for CaptureMTLArgumentEncoder.
func GetCaptureMTLArgumentEncoderClass() CaptureMTLArgumentEncoderClass {
	return getCaptureMTLArgumentEncoderClass()
}

type CaptureMTLArgumentEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLArgumentEncoderClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLArgumentEncoderClass) Alloc() CaptureMTLArgumentEncoder {
	rv := objc.SendIfResponds[CaptureMTLArgumentEncoder](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLArgumentEncoder.Alignment]
//   - [CaptureMTLArgumentEncoder.GetBaseObject]
//   - [CaptureMTLArgumentEncoder.ConstantDataAtIndex]
//   - [CaptureMTLArgumentEncoder.Device]
//   - [CaptureMTLArgumentEncoder.EncodedLength]
//   - [CaptureMTLArgumentEncoder.Label]
//   - [CaptureMTLArgumentEncoder.SetLabel]
//   - [CaptureMTLArgumentEncoder.NewArgumentEncoderForBufferAtIndex]
//   - [CaptureMTLArgumentEncoder.OriginalObject]
//   - [CaptureMTLArgumentEncoder.SetAccelerationStructureAtIndex]
//   - [CaptureMTLArgumentEncoder.SetArgumentBufferOffset]
//   - [CaptureMTLArgumentEncoder.SetArgumentBufferStartOffsetArrayElement]
//   - [CaptureMTLArgumentEncoder.SetBufferOffsetAtIndex]
//   - [CaptureMTLArgumentEncoder.SetBuffersOffsetsWithRange]
//   - [CaptureMTLArgumentEncoder.SetComputePipelineStateAtIndex]
//   - [CaptureMTLArgumentEncoder.SetComputePipelineStatesWithRange]
//   - [CaptureMTLArgumentEncoder.SetDepthStencilStateAtIndex]
//   - [CaptureMTLArgumentEncoder.SetDepthStencilStatesWithRange]
//   - [CaptureMTLArgumentEncoder.SetIndirectCommandBufferAtIndex]
//   - [CaptureMTLArgumentEncoder.SetIndirectCommandBuffersWithRange]
//   - [CaptureMTLArgumentEncoder.SetIntersectionFunctionTableAtIndex]
//   - [CaptureMTLArgumentEncoder.SetIntersectionFunctionTablesWithRange]
//   - [CaptureMTLArgumentEncoder.SetRenderPipelineStateAtIndex]
//   - [CaptureMTLArgumentEncoder.SetRenderPipelineStatesWithRange]
//   - [CaptureMTLArgumentEncoder.SetSamplerStateAtIndex]
//   - [CaptureMTLArgumentEncoder.SetSamplerStatesWithRange]
//   - [CaptureMTLArgumentEncoder.SetTextureAtIndex]
//   - [CaptureMTLArgumentEncoder.SetTexturesWithRange]
//   - [CaptureMTLArgumentEncoder.SetVisibleFunctionTableAtIndex]
//   - [CaptureMTLArgumentEncoder.SetVisibleFunctionTablesWithRange]
//   - [CaptureMTLArgumentEncoder.StreamReference]
//   - [CaptureMTLArgumentEncoder.Touch]
//   - [CaptureMTLArgumentEncoder.TraceContext]
//   - [CaptureMTLArgumentEncoder.TraceStream]
//   - [CaptureMTLArgumentEncoder.InitWithBaseObjectCaptureDevice]
//   - [CaptureMTLArgumentEncoder.DebugDescription]
//   - [CaptureMTLArgumentEncoder.Description]
//   - [CaptureMTLArgumentEncoder.Hash]
//   - [CaptureMTLArgumentEncoder.Superclass]
type CaptureMTLArgumentEncoder struct {
	objectivec.Object
}

// CaptureMTLArgumentEncoderFromID constructs a [CaptureMTLArgumentEncoder] from an objc.ID.
func CaptureMTLArgumentEncoderFromID(id objc.ID) CaptureMTLArgumentEncoder {
	return CaptureMTLArgumentEncoder{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLArgumentEncoder implements ICaptureMTLArgumentEncoder.
var _ ICaptureMTLArgumentEncoder = CaptureMTLArgumentEncoder{}

// An interface definition for the [CaptureMTLArgumentEncoder] class.
//
// # Methods
//
//   - [ICaptureMTLArgumentEncoder.Alignment]
//   - [ICaptureMTLArgumentEncoder.GetBaseObject]
//   - [ICaptureMTLArgumentEncoder.ConstantDataAtIndex]
//   - [ICaptureMTLArgumentEncoder.Device]
//   - [ICaptureMTLArgumentEncoder.EncodedLength]
//   - [ICaptureMTLArgumentEncoder.Label]
//   - [ICaptureMTLArgumentEncoder.SetLabel]
//   - [ICaptureMTLArgumentEncoder.NewArgumentEncoderForBufferAtIndex]
//   - [ICaptureMTLArgumentEncoder.OriginalObject]
//   - [ICaptureMTLArgumentEncoder.SetAccelerationStructureAtIndex]
//   - [ICaptureMTLArgumentEncoder.SetArgumentBufferOffset]
//   - [ICaptureMTLArgumentEncoder.SetArgumentBufferStartOffsetArrayElement]
//   - [ICaptureMTLArgumentEncoder.SetBufferOffsetAtIndex]
//   - [ICaptureMTLArgumentEncoder.SetBuffersOffsetsWithRange]
//   - [ICaptureMTLArgumentEncoder.SetComputePipelineStateAtIndex]
//   - [ICaptureMTLArgumentEncoder.SetComputePipelineStatesWithRange]
//   - [ICaptureMTLArgumentEncoder.SetDepthStencilStateAtIndex]
//   - [ICaptureMTLArgumentEncoder.SetDepthStencilStatesWithRange]
//   - [ICaptureMTLArgumentEncoder.SetIndirectCommandBufferAtIndex]
//   - [ICaptureMTLArgumentEncoder.SetIndirectCommandBuffersWithRange]
//   - [ICaptureMTLArgumentEncoder.SetIntersectionFunctionTableAtIndex]
//   - [ICaptureMTLArgumentEncoder.SetIntersectionFunctionTablesWithRange]
//   - [ICaptureMTLArgumentEncoder.SetRenderPipelineStateAtIndex]
//   - [ICaptureMTLArgumentEncoder.SetRenderPipelineStatesWithRange]
//   - [ICaptureMTLArgumentEncoder.SetSamplerStateAtIndex]
//   - [ICaptureMTLArgumentEncoder.SetSamplerStatesWithRange]
//   - [ICaptureMTLArgumentEncoder.SetTextureAtIndex]
//   - [ICaptureMTLArgumentEncoder.SetTexturesWithRange]
//   - [ICaptureMTLArgumentEncoder.SetVisibleFunctionTableAtIndex]
//   - [ICaptureMTLArgumentEncoder.SetVisibleFunctionTablesWithRange]
//   - [ICaptureMTLArgumentEncoder.StreamReference]
//   - [ICaptureMTLArgumentEncoder.Touch]
//   - [ICaptureMTLArgumentEncoder.TraceContext]
//   - [ICaptureMTLArgumentEncoder.TraceStream]
//   - [ICaptureMTLArgumentEncoder.InitWithBaseObjectCaptureDevice]
//   - [ICaptureMTLArgumentEncoder.DebugDescription]
//   - [ICaptureMTLArgumentEncoder.Description]
//   - [ICaptureMTLArgumentEncoder.Hash]
//   - [ICaptureMTLArgumentEncoder.Superclass]
type ICaptureMTLArgumentEncoder interface {
	objectivec.IObject

	// Topic: Methods

	Alignment() uint64
	GetBaseObject() unsafe.Pointer
	ConstantDataAtIndex(index uint64) unsafe.Pointer
	Device() unsafe.Pointer
	EncodedLength() uint64
	Label() string
	SetLabel(value string)
	NewArgumentEncoderForBufferAtIndex(index uint64) objectivec.IObject
	OriginalObject() objectivec.IObject
	SetAccelerationStructureAtIndex(structure objectivec.IObject, index uint64)
	SetArgumentBufferOffset(buffer objectivec.IObject, offset uint64)
	SetArgumentBufferStartOffsetArrayElement(buffer objectivec.IObject, offset uint64, element uint64)
	SetBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)
	SetBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange)
	SetComputePipelineStateAtIndex(state objectivec.IObject, index uint64)
	SetComputePipelineStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)
	SetDepthStencilStateAtIndex(state objectivec.IObject, index uint64)
	SetDepthStencilStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)
	SetIndirectCommandBufferAtIndex(buffer objectivec.IObject, index uint64)
	SetIndirectCommandBuffersWithRange(buffers []objectivec.IObject, range_ foundation.NSRange)
	SetIntersectionFunctionTableAtIndex(table objectivec.IObject, index uint64)
	SetIntersectionFunctionTablesWithRange(tables []objectivec.IObject, range_ foundation.NSRange)
	SetRenderPipelineStateAtIndex(state objectivec.IObject, index uint64)
	SetRenderPipelineStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)
	SetSamplerStateAtIndex(state objectivec.IObject, index uint64)
	SetSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange)
	SetTextureAtIndex(texture objectivec.IObject, index uint64)
	SetTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange)
	SetVisibleFunctionTableAtIndex(table objectivec.IObject, index uint64)
	SetVisibleFunctionTablesWithRange(tables []objectivec.IObject, range_ foundation.NSRange)
	StreamReference() uint64
	Touch()
	TraceContext() GTTraceContextRef
	TraceStream() GTTraceStreamRef
	InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLArgumentEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CaptureMTLArgumentEncoder) Init() CaptureMTLArgumentEncoder {
	rv := objc.SendIfResponds[CaptureMTLArgumentEncoder](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLArgumentEncoder) Autorelease() CaptureMTLArgumentEncoder {
	rv := objc.SendIfResponds[CaptureMTLArgumentEncoder](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLArgumentEncoder creates a new CaptureMTLArgumentEncoder instance.
func NewCaptureMTLArgumentEncoder() CaptureMTLArgumentEncoder {
	class := getCaptureMTLArgumentEncoderClass()
	rv := objc.SendIfResponds[CaptureMTLArgumentEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLArgumentEncoderWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLArgumentEncoder {
	instance := getCaptureMTLArgumentEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMTLArgumentEncoderFromID(rv)
}

func (c CaptureMTLArgumentEncoder) ConstantDataAtIndex(index uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("constantDataAtIndex:"), index)
	return rv
}
func (c CaptureMTLArgumentEncoder) NewArgumentEncoderForBufferAtIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newArgumentEncoderForBufferAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLArgumentEncoder) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLArgumentEncoder) SetAccelerationStructureAtIndex(structure objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setAccelerationStructure:atIndex:"), structure, index)
}
func (c CaptureMTLArgumentEncoder) SetArgumentBufferOffset(buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setArgumentBuffer:offset:"), buffer, offset)
}
func (c CaptureMTLArgumentEncoder) SetArgumentBufferStartOffsetArrayElement(buffer objectivec.IObject, offset uint64, element uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setArgumentBuffer:startOffset:arrayElement:"), buffer, offset, element)
}
func (c CaptureMTLArgumentEncoder) SetBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setBuffer:offset:atIndex:"), buffer, offset, index)
}
func (c CaptureMTLArgumentEncoder) SetBuffersOffsetsWithRange(buffers []objectivec.IObject, offsets *uint64, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setBuffers:offsets:withRange:"), objectivec.IObjectSliceToNSArray(buffers), offsets, range_)
}
func (c CaptureMTLArgumentEncoder) SetComputePipelineStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setComputePipelineState:atIndex:"), state, index)
}
func (c CaptureMTLArgumentEncoder) SetComputePipelineStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setComputePipelineStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (c CaptureMTLArgumentEncoder) SetDepthStencilStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setDepthStencilState:atIndex:"), state, index)
}
func (c CaptureMTLArgumentEncoder) SetDepthStencilStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setDepthStencilStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (c CaptureMTLArgumentEncoder) SetIndirectCommandBufferAtIndex(buffer objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setIndirectCommandBuffer:atIndex:"), buffer, index)
}
func (c CaptureMTLArgumentEncoder) SetIndirectCommandBuffersWithRange(buffers []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setIndirectCommandBuffers:withRange:"), objectivec.IObjectSliceToNSArray(buffers), range_)
}
func (c CaptureMTLArgumentEncoder) SetIntersectionFunctionTableAtIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setIntersectionFunctionTable:atIndex:"), table, index)
}
func (c CaptureMTLArgumentEncoder) SetIntersectionFunctionTablesWithRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setIntersectionFunctionTables:withRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (c CaptureMTLArgumentEncoder) SetRenderPipelineStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setRenderPipelineState:atIndex:"), state, index)
}
func (c CaptureMTLArgumentEncoder) SetRenderPipelineStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setRenderPipelineStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (c CaptureMTLArgumentEncoder) SetSamplerStateAtIndex(state objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setSamplerState:atIndex:"), state, index)
}
func (c CaptureMTLArgumentEncoder) SetSamplerStatesWithRange(states []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setSamplerStates:withRange:"), objectivec.IObjectSliceToNSArray(states), range_)
}
func (c CaptureMTLArgumentEncoder) SetTextureAtIndex(texture objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTexture:atIndex:"), texture, index)
}
func (c CaptureMTLArgumentEncoder) SetTexturesWithRange(textures []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setTextures:withRange:"), objectivec.IObjectSliceToNSArray(textures), range_)
}
func (c CaptureMTLArgumentEncoder) SetVisibleFunctionTableAtIndex(table objectivec.IObject, index uint64) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVisibleFunctionTable:atIndex:"), table, index)
}
func (c CaptureMTLArgumentEncoder) SetVisibleFunctionTablesWithRange(tables []objectivec.IObject, range_ foundation.NSRange) {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("setVisibleFunctionTables:withRange:"), objectivec.IObjectSliceToNSArray(tables), range_)
}
func (c CaptureMTLArgumentEncoder) Touch() {
	objc.SendIfResponds[objc.ID](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLArgumentEncoder) InitWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMTLArgumentEncoder {
	rv := objc.SendIfResponds[CaptureMTLArgumentEncoder](c.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return rv
}

func (c CaptureMTLArgumentEncoder) Alignment() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("alignment"))
	return rv
}
func (c CaptureMTLArgumentEncoder) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLArgumentEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLArgumentEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLArgumentEncoder) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("device"))
	return rv
}
func (c CaptureMTLArgumentEncoder) EncodedLength() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("encodedLength"))
	return rv
}
func (c CaptureMTLArgumentEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLArgumentEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLArgumentEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (c CaptureMTLArgumentEncoder) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLArgumentEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLArgumentEncoder) TraceContext() GTTraceContextRef {
	rv := objc.SendIfResponds[GTTraceContextRef](c.ID, objc.Sel("traceContext"))
	return GTTraceContextRef(rv)
}
func (c CaptureMTLArgumentEncoder) TraceStream() GTTraceStreamRef {
	rv := objc.SendIfResponds[GTTraceStreamRef](c.ID, objc.Sel("traceStream"))
	return GTTraceStreamRef(rv)
}
