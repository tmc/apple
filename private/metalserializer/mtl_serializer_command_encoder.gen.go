// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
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
//   - [MTLSerializerCommandEncoder.GetCommandBytesForCommand]
//   - [MTLSerializerCommandEncoder.GetCommandBytesRetryForCommand]
//   - [MTLSerializerCommandEncoder.Serializer]
//   - [MTLSerializerCommandEncoder.SetBuffersOffsetsWithRangeWithCommandArrayRangeMax]
//   - [MTLSerializerCommandEncoder.SetBytesLengthAtIndexWithCommandArrayRangeMax]
//   - [MTLSerializerCommandEncoder.SetSamplerStatesLodMinClampsLodMaxClampsWithRangeWithCommandArrayRangeMax]
//   - [MTLSerializerCommandEncoder.SetSamplerStatesWithRangeWithCommandArrayRangeMax]
//   - [MTLSerializerCommandEncoder.SetTexturesWithRangeWithCommandArrayRangeMax]
//   - [MTLSerializerCommandEncoder.UseHeap]
//   - [MTLSerializerCommandEncoder.UseHeapsCount]
//   - [MTLSerializerCommandEncoder.UseResourceUsage]
//   - [MTLSerializerCommandEncoder.UseResourcesCountUsage]
//   - [MTLSerializerCommandEncoder.WriteSegmentHeaderContinuation]
//   - [MTLSerializerCommandEncoder.InitWithCommandBuffer]
//   - [MTLSerializerCommandEncoder.InitWithCommandBufferSerializer]
//   - [MTLSerializerCommandEncoder.DebugDescription]
//   - [MTLSerializerCommandEncoder.Description]
//   - [MTLSerializerCommandEncoder.Hash]
//   - [MTLSerializerCommandEncoder.Superclass]
type MTLSerializerCommandEncoder struct {
	metal.MTLCommandEncoderObject
}

// MTLSerializerCommandEncoderFromID constructs a [MTLSerializerCommandEncoder] from an objc.ID.
func MTLSerializerCommandEncoderFromID(id objc.ID) MTLSerializerCommandEncoder {
	return MTLSerializerCommandEncoder{MTLCommandEncoderObject: metal.MTLCommandEncoderObjectFromID(id)}
}

// Ensure MTLSerializerCommandEncoder implements IMTLSerializerCommandEncoder.
var _ IMTLSerializerCommandEncoder = MTLSerializerCommandEncoder{}

// An interface definition for the [MTLSerializerCommandEncoder] class.
//
// # Methods
//
//   - [IMTLSerializerCommandEncoder.BeginSegment]
//   - [IMTLSerializerCommandEncoder.GetCommandBytesForCommand]
//   - [IMTLSerializerCommandEncoder.GetCommandBytesRetryForCommand]
//   - [IMTLSerializerCommandEncoder.Serializer]
//   - [IMTLSerializerCommandEncoder.SetBuffersOffsetsWithRangeWithCommandArrayRangeMax]
//   - [IMTLSerializerCommandEncoder.SetBytesLengthAtIndexWithCommandArrayRangeMax]
//   - [IMTLSerializerCommandEncoder.SetSamplerStatesLodMinClampsLodMaxClampsWithRangeWithCommandArrayRangeMax]
//   - [IMTLSerializerCommandEncoder.SetSamplerStatesWithRangeWithCommandArrayRangeMax]
//   - [IMTLSerializerCommandEncoder.SetTexturesWithRangeWithCommandArrayRangeMax]
//   - [IMTLSerializerCommandEncoder.UseHeap]
//   - [IMTLSerializerCommandEncoder.UseHeapsCount]
//   - [IMTLSerializerCommandEncoder.UseResourceUsage]
//   - [IMTLSerializerCommandEncoder.UseResourcesCountUsage]
//   - [IMTLSerializerCommandEncoder.WriteSegmentHeaderContinuation]
//   - [IMTLSerializerCommandEncoder.InitWithCommandBuffer]
//   - [IMTLSerializerCommandEncoder.InitWithCommandBufferSerializer]
//   - [IMTLSerializerCommandEncoder.DebugDescription]
//   - [IMTLSerializerCommandEncoder.Description]
//   - [IMTLSerializerCommandEncoder.Hash]
//   - [IMTLSerializerCommandEncoder.Superclass]
type IMTLSerializerCommandEncoder interface {
	metal.MTLCommandEncoder

	// Topic: Methods

	BeginSegment(segment bool)
	GetCommandBytesForCommand(bytes uint64, command uint32) unsafe.Pointer
	GetCommandBytesRetryForCommand(retry uint64, command uint32) unsafe.Pointer
	Serializer() IMTLSerializer
	SetBuffersOffsetsWithRangeWithCommandArrayRangeMax(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange, command uint32, array *objc.ID, max uint32)
	SetBytesLengthAtIndexWithCommandArrayRangeMax(bytes []byte, index uint64, command uint32, array *objc.ID, max uint32)
	SetSamplerStatesLodMinClampsLodMaxClampsWithRangeWithCommandArrayRangeMax(states *objc.ID, clamps *float32, clamps2 *float32, range_ foundation.NSRange, command uint32, array *objc.ID, max uint32)
	SetSamplerStatesWithRangeWithCommandArrayRangeMax(states *objc.ID, range_ foundation.NSRange, command uint32, array *objc.ID, max uint32)
	SetTexturesWithRangeWithCommandArrayRangeMax(textures *objc.ID, range_ foundation.NSRange, command uint32, array *objc.ID, max uint32)
	UseHeap(heap objectivec.IObject)
	UseHeapsCount(heaps []objectivec.IObject, count uint64)
	UseResourceUsage(resource objectivec.IObject, usage uint64)
	UseResourcesCountUsage(resources []objectivec.IObject, count uint64, usage uint64)
	WriteSegmentHeaderContinuation(header byte, continuation bool)
	InitWithCommandBuffer(buffer objectivec.IObject) MTLSerializerCommandEncoder
	InitWithCommandBufferSerializer(buffer objectivec.IObject, serializer objectivec.IObject) MTLSerializerCommandEncoder
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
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

func NewMTLSerializerCommandEncoderWithCommandBuffer(buffer objectivec.IObject) MTLSerializerCommandEncoder {
	instance := getMTLSerializerCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:"), buffer)
	return MTLSerializerCommandEncoderFromID(rv)
}

func NewMTLSerializerCommandEncoderWithCommandBufferSerializer(buffer objectivec.IObject, serializer objectivec.IObject) MTLSerializerCommandEncoder {
	instance := getMTLSerializerCommandEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommandBuffer:serializer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializerCommandEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommandBuffer:serializer:"), buffer, serializer)
	return MTLSerializerCommandEncoderFromID(rv)
}

func (m MTLSerializerCommandEncoder) BeginSegment(segment bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("beginSegment:"), segment)
}
func (m MTLSerializerCommandEncoder) GetCommandBytesForCommand(bytes uint64, command uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("getCommandBytes:forCommand:"), bytes, command)
	return rv
}
func (m MTLSerializerCommandEncoder) GetCommandBytesRetryForCommand(retry uint64, command uint32) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("getCommandBytesRetry:forCommand:"), retry, command)
	return rv
}
func (m MTLSerializerCommandEncoder) SetBuffersOffsetsWithRangeWithCommandArrayRangeMax(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange, command uint32, array *objc.ID, max uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBuffers:offsets:withRange:withCommand:array:rangeMax:"), unsafe.Pointer(buffers), unsafe.Pointer(offsets), range_, command, unsafe.Pointer(array), max)
}
func (m MTLSerializerCommandEncoder) SetBytesLengthAtIndexWithCommandArrayRangeMax(bytes []byte, index uint64, command uint32, array *objc.ID, max uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBytes:length:atIndex:withCommand:array:rangeMax:"), objc.BytesPointer(bytes), uint(len(bytes)), index, command, unsafe.Pointer(array), max)
}
func (m MTLSerializerCommandEncoder) SetSamplerStatesLodMinClampsLodMaxClampsWithRangeWithCommandArrayRangeMax(states *objc.ID, clamps *float32, clamps2 *float32, range_ foundation.NSRange, command uint32, array *objc.ID, max uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSamplerStates:lodMinClamps:lodMaxClamps:withRange:withCommand:array:rangeMax:"), unsafe.Pointer(states), clamps, clamps2, range_, command, unsafe.Pointer(array), max)
}
func (m MTLSerializerCommandEncoder) SetSamplerStatesWithRangeWithCommandArrayRangeMax(states *objc.ID, range_ foundation.NSRange, command uint32, array *objc.ID, max uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSamplerStates:withRange:withCommand:array:rangeMax:"), unsafe.Pointer(states), range_, command, unsafe.Pointer(array), max)
}
func (m MTLSerializerCommandEncoder) SetTexturesWithRangeWithCommandArrayRangeMax(textures *objc.ID, range_ foundation.NSRange, command uint32, array *objc.ID, max uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTextures:withRange:withCommand:array:rangeMax:"), unsafe.Pointer(textures), range_, command, unsafe.Pointer(array), max)
}
func (m MTLSerializerCommandEncoder) UseHeap(heap objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("useHeap:"), heap)
}
func (m MTLSerializerCommandEncoder) UseHeapsCount(heaps []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("useHeaps:count:"), objc.CArray(heaps), count)
}
func (m MTLSerializerCommandEncoder) UseResourceUsage(resource objectivec.IObject, usage uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("useResource:usage:"), resource, usage)
}
func (m MTLSerializerCommandEncoder) UseResourcesCountUsage(resources []objectivec.IObject, count uint64, usage uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("useResources:count:usage:"), objc.CArray(resources), count, usage)
}
func (m MTLSerializerCommandEncoder) WriteSegmentHeaderContinuation(header byte, continuation bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("writeSegmentHeader:continuation:"), header, continuation)
}
func (m MTLSerializerCommandEncoder) InitWithCommandBuffer(buffer objectivec.IObject) MTLSerializerCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:"), buffer)
	return rv
}
func (m MTLSerializerCommandEncoder) InitWithCommandBufferSerializer(buffer objectivec.IObject, serializer objectivec.IObject) MTLSerializerCommandEncoder {
	rv := objc.SendIfResponds[MTLSerializerCommandEncoder](m.ID, objc.Sel("initWithCommandBuffer:serializer:"), buffer, serializer)
	return rv
}

func (m MTLSerializerCommandEncoder) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLSerializerCommandEncoder) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLSerializerCommandEncoder) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}
func (m MTLSerializerCommandEncoder) Serializer() IMTLSerializer {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("serializer"))
	return MTLSerializerFromID(objc.ID(rv))
}
func (m MTLSerializerCommandEncoder) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
