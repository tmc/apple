// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLSerializerCommandEncoder] class.
var (
	_MTLSerializerCommandEncoderClass     MTLSerializerCommandEncoderClass
	_MTLSerializerCommandEncoderClassOnce sync.Once
)

func getMTLSerializerCommandEncoderClass() MTLSerializerCommandEncoderClass {
	_MTLSerializerCommandEncoderClassOnce.Do(func() {
		_MTLSerializerCommandEncoderClass = MTLSerializerCommandEncoderClass{class: objc.GetClass("MTLSerializerCommandEncoder")}
	})
	return _MTLSerializerCommandEncoderClass
}

// GetMTLSerializerCommandEncoderClass returns the class object for MTLSerializerCommandEncoder.
func GetMTLSerializerCommandEncoderClass() MTLSerializerCommandEncoderClass {
	return getMTLSerializerCommandEncoderClass()
}

type MTLSerializerCommandEncoderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLSerializerCommandEncoderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLSerializerCommandEncoderClass) Alloc() MTLSerializerCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerCommandEncoder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLSerializerCommandEncoder.BeginSegment]
//   - [MTLSerializerCommandEncoder.UseResourceUsage]
//   - [MTLSerializerCommandEncoder.UseHeap]
//   - [MTLSerializerCommandEncoder.UseResourcesCountUsage]
//   - [MTLSerializerCommandEncoder.UseHeapsCount]
//   - [MTLSerializerCommandEncoder.Dealloc]
//   - [MTLSerializerCommandEncoder.EndEncoding]
//   - [MTLSerializerCommandEncoder.GetCommandBytesForCommand]
//   - [MTLSerializerCommandEncoder.GetCommandBytesRetryForCommand]
//   - [MTLSerializerCommandEncoder.SetBuffersOffsetsWithRangeWithCommandArrayRangeMax]
//   - [MTLSerializerCommandEncoder.SetBytesLengthAtIndexWithCommandArrayRangeMax]
//   - [MTLSerializerCommandEncoder.SetSamplerStatesLodMinClampsLodMaxClampsWithRangeWithCommandArrayRangeMax]
//   - [MTLSerializerCommandEncoder.SetSamplerStatesWithRangeWithCommandArrayRangeMax]
//   - [MTLSerializerCommandEncoder.SetTexturesWithRangeWithCommandArrayRangeMax]
//   - [MTLSerializerCommandEncoder.WriteSegmentHeaderContinuation]
//   - [MTLSerializerCommandEncoder.InitWithCommandBuffer]
//   - [MTLSerializerCommandEncoder.InitWithCommandBufferSerializer]
//   - [MTLSerializerCommandEncoder.Serializer]
//   - [MTLSerializerCommandEncoder.Device]
//   - [MTLSerializerCommandEncoder.Label]
//   - [MTLSerializerCommandEncoder.SetLabel]
//   - [MTLSerializerCommandEncoder.Hash]
//   - [MTLSerializerCommandEncoder.Superclass]
//   - [MTLSerializerCommandEncoder.Description]
//   - [MTLSerializerCommandEncoder.DebugDescription]
type MTLSerializerCommandEncoder struct {
	objectivec.Object
}

// MTLSerializerCommandEncoderFromID constructs a [MTLSerializerCommandEncoder] from an objc.ID.
func MTLSerializerCommandEncoderFromID(id objc.ID) MTLSerializerCommandEncoder {
	return MTLSerializerCommandEncoder{objectivec.Object{ID: id}}
}

// Ensure MTLSerializerCommandEncoder implements IMTLSerializerCommandEncoder.
var _ IMTLSerializerCommandEncoder = MTLSerializerCommandEncoder{}

// An interface definition for the [MTLSerializerCommandEncoder] class.
//
// # Methods
//
//   - [IMTLSerializerCommandEncoder.BeginSegment]
//   - [IMTLSerializerCommandEncoder.UseResourceUsage]
//   - [IMTLSerializerCommandEncoder.UseHeap]
//   - [IMTLSerializerCommandEncoder.UseResourcesCountUsage]
//   - [IMTLSerializerCommandEncoder.UseHeapsCount]
//   - [IMTLSerializerCommandEncoder.Dealloc]
//   - [IMTLSerializerCommandEncoder.EndEncoding]
//   - [IMTLSerializerCommandEncoder.GetCommandBytesForCommand]
//   - [IMTLSerializerCommandEncoder.GetCommandBytesRetryForCommand]
//   - [IMTLSerializerCommandEncoder.SetBuffersOffsetsWithRangeWithCommandArrayRangeMax]
//   - [IMTLSerializerCommandEncoder.SetBytesLengthAtIndexWithCommandArrayRangeMax]
//   - [IMTLSerializerCommandEncoder.SetSamplerStatesLodMinClampsLodMaxClampsWithRangeWithCommandArrayRangeMax]
//   - [IMTLSerializerCommandEncoder.SetSamplerStatesWithRangeWithCommandArrayRangeMax]
//   - [IMTLSerializerCommandEncoder.SetTexturesWithRangeWithCommandArrayRangeMax]
//   - [IMTLSerializerCommandEncoder.WriteSegmentHeaderContinuation]
//   - [IMTLSerializerCommandEncoder.InitWithCommandBuffer]
//   - [IMTLSerializerCommandEncoder.InitWithCommandBufferSerializer]
//   - [IMTLSerializerCommandEncoder.Serializer]
//   - [IMTLSerializerCommandEncoder.Device]
//   - [IMTLSerializerCommandEncoder.Label]
//   - [IMTLSerializerCommandEncoder.SetLabel]
//   - [IMTLSerializerCommandEncoder.Hash]
//   - [IMTLSerializerCommandEncoder.Superclass]
//   - [IMTLSerializerCommandEncoder.Description]
//   - [IMTLSerializerCommandEncoder.DebugDescription]
type IMTLSerializerCommandEncoder interface {
	objectivec.IObject

	// Topic: Methods

	BeginSegment(segment bool)
	UseResourceUsage(resource objectivec.IObject, usage uint64)
	UseHeap(heap objectivec.IObject)
	UseResourcesCountUsage(resources []objectivec.IObject, count uint64, usage uint64)
	UseHeapsCount(heaps []objectivec.IObject, count uint64)
	Dealloc()
	EndEncoding()
	GetCommandBytesForCommand(bytes uint64, command uint32) unsafe.Pointer
	GetCommandBytesRetryForCommand(retry uint64, command uint32) unsafe.Pointer
	SetBuffersOffsetsWithRangeWithCommandArrayRangeMax(buffers []objectivec.IObject, offsets *uint64, range_ unsafe.Pointer, command uint32, array []objectivec.IObject, max uint32)
	SetBytesLengthAtIndexWithCommandArrayRangeMax(bytes []byte, index uint64, command uint32, array []objectivec.IObject, max uint32)
	SetSamplerStatesLodMinClampsLodMaxClampsWithRangeWithCommandArrayRangeMax(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ unsafe.Pointer, command uint32, array []objectivec.IObject, max uint32)
	SetSamplerStatesWithRangeWithCommandArrayRangeMax(states []objectivec.IObject, range_ unsafe.Pointer, command uint32, array []objectivec.IObject, max uint32)
	SetTexturesWithRangeWithCommandArrayRangeMax(textures []objectivec.IObject, range_ unsafe.Pointer, command uint32, array []objectivec.IObject, max uint32)
	WriteSegmentHeaderContinuation(header byte, continuation bool)
	InitWithCommandBuffer(buffer objectivec.IObject) MTLSerializerCommandEncoder
	InitWithCommandBufferSerializer(buffer objectivec.IObject, serializer objectivec.IObject) MTLSerializerCommandEncoder
	Serializer() IMTLSerializer
	Device() unsafe.Pointer
	Label() string
	SetLabel(value string)
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (m MTLSerializerCommandEncoder) Init() MTLSerializerCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerCommandEncoder](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLSerializerCommandEncoder) Autorelease() MTLSerializerCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerCommandEncoder](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLSerializerCommandEncoder creates a new MTLSerializerCommandEncoder instance.
func NewMTLSerializerCommandEncoder() MTLSerializerCommandEncoder {
	class := getMTLSerializerCommandEncoderClass()
	rv := objc.SendIfResponds[MTLSerializerCommandEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSerializerCommandEncoderWithCommandBuffer(buffer objectivec.IObject) MTLSerializerCommandEncoder {
	instance := getMTLSerializerCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:"), buffer)
	return MTLSerializerCommandEncoderFromID(rv)
}

func NewSerializerCommandEncoderWithCommandBufferSerializer(buffer objectivec.IObject, serializer objectivec.IObject) MTLSerializerCommandEncoder {
	instance := getMTLSerializerCommandEncoderClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:serializer:"), buffer, serializer)
	return MTLSerializerCommandEncoderFromID(rv)
}

func (m MTLSerializerCommandEncoder) BeginSegment(segment bool) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("beginSegment:"), segment)
}
func (m MTLSerializerCommandEncoder) UseResourceUsage(resource objectivec.IObject, usage uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("useResource:usage:"), resource, usage)
}
func (m MTLSerializerCommandEncoder) UseHeap(heap objectivec.IObject) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("useHeap:"), heap)
}
func (m MTLSerializerCommandEncoder) UseResourcesCountUsage(resources []objectivec.IObject, count uint64, usage uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("useResources:count:usage:"), objc.CArray(resources), count, usage)
}
func (m MTLSerializerCommandEncoder) UseHeapsCount(heaps []objectivec.IObject, count uint64) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("useHeaps:count:"), objc.CArray(heaps), count)
}
func (m MTLSerializerCommandEncoder) Dealloc() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dealloc"))
}
func (m MTLSerializerCommandEncoder) EndEncoding() {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("endEncoding"))
}
func (m MTLSerializerCommandEncoder) GetCommandBytesForCommand(bytes uint64, command uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("getCommandBytes:forCommand:"), bytes, command)
	return rv
}
func (m MTLSerializerCommandEncoder) GetCommandBytesRetryForCommand(retry uint64, command uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("getCommandBytesRetry:forCommand:"), retry, command)
	return rv
}
func (m MTLSerializerCommandEncoder) SetBuffersOffsetsWithRangeWithCommandArrayRangeMax(buffers []objectivec.IObject, offsets *uint64, range_ unsafe.Pointer, command uint32, array []objectivec.IObject, max uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setBuffers:offsets:withRange:withCommand:array:rangeMax:"), objectivec.IObjectSliceToNSArray(buffers), unsafe.Pointer(offsets), range_, command, objectivec.IObjectSliceToNSArray(array), max)
}
func (m MTLSerializerCommandEncoder) SetBytesLengthAtIndexWithCommandArrayRangeMax(bytes []byte, index uint64, command uint32, array []objectivec.IObject, max uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setBytes:length:atIndex:withCommand:array:rangeMax:"), objc.BytesPointer(bytes), uint(len(bytes)), index, command, objectivec.IObjectSliceToNSArray(array), max)
}
func (m MTLSerializerCommandEncoder) SetSamplerStatesLodMinClampsLodMaxClampsWithRangeWithCommandArrayRangeMax(states []objectivec.IObject, clamps *float32, clamps2 *float32, range_ unsafe.Pointer, command uint32, array []objectivec.IObject, max uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setSamplerStates:lodMinClamps:lodMaxClamps:withRange:withCommand:array:rangeMax:"), objectivec.IObjectSliceToNSArray(states), clamps, clamps2, range_, command, objectivec.IObjectSliceToNSArray(array), max)
}
func (m MTLSerializerCommandEncoder) SetSamplerStatesWithRangeWithCommandArrayRangeMax(states []objectivec.IObject, range_ unsafe.Pointer, command uint32, array []objectivec.IObject, max uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setSamplerStates:withRange:withCommand:array:rangeMax:"), objectivec.IObjectSliceToNSArray(states), range_, command, objectivec.IObjectSliceToNSArray(array), max)
}
func (m MTLSerializerCommandEncoder) SetTexturesWithRangeWithCommandArrayRangeMax(textures []objectivec.IObject, range_ unsafe.Pointer, command uint32, array []objectivec.IObject, max uint32) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setTextures:withRange:withCommand:array:rangeMax:"), objectivec.IObjectSliceToNSArray(textures), range_, command, objectivec.IObjectSliceToNSArray(array), max)
}
func (m MTLSerializerCommandEncoder) WriteSegmentHeaderContinuation(header byte, continuation bool) {
	objc.SendIfResponds[objc.ID](m.ID, objc.Sel("writeSegmentHeader:continuation:"), header, continuation)
}
func (m MTLSerializerCommandEncoder) InitWithCommandBuffer(buffer objectivec.IObject) MTLSerializerCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:"), buffer)
	return rv
}
func (m MTLSerializerCommandEncoder) InitWithCommandBufferSerializer(buffer objectivec.IObject, serializer objectivec.IObject) MTLSerializerCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:serializer:"), buffer, serializer)
	return rv
}

func (m MTLSerializerCommandEncoder) Serializer() IMTLSerializer {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("serializer"))
	return MTLSerializerFromID(objc.ID(rv))
}
func (m MTLSerializerCommandEncoder) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("device"))
	return rv
}
func (m MTLSerializerCommandEncoder) Label() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLSerializerCommandEncoder) SetLabel(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (m MTLSerializerCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}
func (m MTLSerializerCommandEncoder) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](m.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (m MTLSerializerCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLSerializerCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
