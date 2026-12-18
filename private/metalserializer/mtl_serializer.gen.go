// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLSerializer] class.
var (
	_MTLSerializerClass     MTLSerializerClass
	_MTLSerializerClassOnce sync.Once
)

func getMTLSerializerClass() MTLSerializerClass {
	_MTLSerializerClassOnce.Do(func() {
		_MTLSerializerClass = MTLSerializerClass{class: objc.GetClass("MTLSerializer")}
	})
	return _MTLSerializerClass
}

// GetMTLSerializerClass returns the class object for MTLSerializer.
func GetMTLSerializerClass() MTLSerializerClass {
	return getMTLSerializerClass()
}

type MTLSerializerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLSerializerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLSerializerClass) Alloc() MTLSerializer {
	rv := objc.SendIfResponds[MTLSerializer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLSerializer.ArgumentBufferLayoutConstantAtIndexLayoutRefAllocator]
//   - [MTLSerializer.ArgumentEncoderConstantAtIndexEncoderRefBufferRefAllocator]
//   - [MTLSerializer.ArgumentEncoderSetArgumentBufferOffsetEncoderRefAllocator]
//   - [MTLSerializer.ArgumentEncoderSetBuffersOffsetsWithRangeEncoderRefAllocator]
//   - [MTLSerializer.ArgumentEncoderSetSamplerStatesWithRangeEncoderRefAllocator]
//   - [MTLSerializer.ArgumentEncoderSetTexturesWithRangeEncoderRefAllocator]
//   - [MTLSerializer.BufferGPUAddressAllocator]
//   - [MTLSerializer.ComputePipelineWithReplyDataReplyDataSizePipelineInfoErrorMessage]
//   - [MTLSerializer.DeleteArgumentBufferLayoutRefAllocator]
//   - [MTLSerializer.DeleteArgumentEncoderRefAllocator]
//   - [MTLSerializer.DeleteBufferRefAllocator]
//   - [MTLSerializer.DeleteCommandQueueRefAllocator]
//   - [MTLSerializer.DeleteComputePipelineStateRefAllocator]
//   - [MTLSerializer.DeleteDepthStencilStateRefAllocator]
//   - [MTLSerializer.DeleteEventRefAllocator]
//   - [MTLSerializer.DeleteFenceRefAllocator]
//   - [MTLSerializer.DeleteFunctionRefAllocator]
//   - [MTLSerializer.DeleteHeapRefAllocator]
//   - [MTLSerializer.DeleteRenderPipelineStateRefAllocator]
//   - [MTLSerializer.DeleteSamplerStateRefAllocator]
//   - [MTLSerializer.DeleteTextureRefAllocator]
//   - [MTLSerializer.DeserializerGeneratesResourceRefs]
//   - [MTLSerializer.DidModifyRangeBuffer]
//   - [MTLSerializer.DoesAliasResourcesCountAllResourceAllocator]
//   - [MTLSerializer.GetComputeInfoWithAllocator]
//   - [MTLSerializer.HandleNewObjectReplyDataReplyDataSize]
//   - [MTLSerializer.HandleNewObjectReplyDataReplyDataSizeErrorMessage]
//   - [MTLSerializer.HeapBufferSizeAndAlignWithLengthOptionsAllocator]
//   - [MTLSerializer.HeapTextureSizeAndAlignWithDescriptorAllocator]
//   - [MTLSerializer.MakeAliasableResourceAllocator]
//   - [MTLSerializer.MaxAvailableSizeWithAlignmentHeapAllocator]
//   - [MTLSerializer.MinimumLinearTextureAlignmentForPixelFormatAllocator]
//   - [MTLSerializer.MinimumTextureBufferAlignmentForPixelFormatAllocator]
//   - [MTLSerializer.NewArgumentBufferLayoutRef]
//   - [MTLSerializer.NewArgumentBufferLayoutWithStructTypeAllocator]
//   - [MTLSerializer.NewArgumentEncoderRef]
//   - [MTLSerializer.NewArgumentEncoderWithLayoutAllocator]
//   - [MTLSerializer.NewBufferRef]
//   - [MTLSerializer.NewBufferWithLengthOptionsHeapOffsetUseOffsetAllocator]
//   - [MTLSerializer.NewCommandBufferRef]
//   - [MTLSerializer.NewCommandQueueRef]
//   - [MTLSerializer.NewComputePipelineStateRef]
//   - [MTLSerializer.NewComputePipelineStateWithSerializedDescriptorAllocator]
//   - [MTLSerializer.NewDepthStencilStateRef]
//   - [MTLSerializer.NewDepthStencilStateWithDescriptor]
//   - [MTLSerializer.NewDepthStencilStateWithDescriptorAllocator]
//   - [MTLSerializer.NewEventRef]
//   - [MTLSerializer.NewFenceRef]
//   - [MTLSerializer.NewFenceWithAllocator]
//   - [MTLSerializer.NewFunctionRef]
//   - [MTLSerializer.NewFunctionWithIR]
//   - [MTLSerializer.NewHeapRef]
//   - [MTLSerializer.NewHeapWithDescriptorAllocator]
//   - [MTLSerializer.NewIOSurfaceTextureWithDescriptorPlaneAllocator]
//   - [MTLSerializer.NewNotificationRef]
//   - [MTLSerializer.NewRenderPipelineStateRef]
//   - [MTLSerializer.NewRenderPipelineStateWithSerializedDescriptorAllocator]
//   - [MTLSerializer.NewSamplerStateRef]
//   - [MTLSerializer.NewSamplerStateWithDescriptor]
//   - [MTLSerializer.NewSamplerStateWithDescriptorAllocator]
//   - [MTLSerializer.NewSharedEventWithAllocator]
//   - [MTLSerializer.NewSharedEventWithHandleAllocator]
//   - [MTLSerializer.NewSharedEventWithMachPortAllocator]
//   - [MTLSerializer.NewSharedEventWithOptionsAllocator]
//   - [MTLSerializer.NewSharedTextureWithDescriptorAllocator]
//   - [MTLSerializer.NewSharedTextureWithHandle]
//   - [MTLSerializer.NewTextureRef]
//   - [MTLSerializer.NewTextureViewWithPixelFormatBaseTextureAllocator]
//   - [MTLSerializer.NewTextureViewWithPixelFormatTextureTypeLevelsSlicesBaseTextureAllocator]
//   - [MTLSerializer.NewTextureWithBufferDescriptorOffsetBytesPerRowAllocator]
//   - [MTLSerializer.NewTextureWithDescriptor]
//   - [MTLSerializer.NewTextureWithDescriptorAllocator]
//   - [MTLSerializer.NewTextureWithDescriptorHeapOffsetUseOffsetAllocator]
//   - [MTLSerializer.NewTiledTextureWithBufferDescriptorOffsetBytesPerRowAllocator]
//   - [MTLSerializer.NotifyListenerForEventRefAtValueAllocator]
//   - [MTLSerializer.PayloadFromReplyDataReplyDataSize]
//   - [MTLSerializer.ReflectionSerializationVersion]
//   - [MTLSerializer.SetReflectionSerializationVersion]
//   - [MTLSerializer.ReleaseArgumentBufferLayoutRef]
//   - [MTLSerializer.ReleaseArgumentEncoderRef]
//   - [MTLSerializer.ReleaseBufferRef]
//   - [MTLSerializer.ReleaseCommandBufferRef]
//   - [MTLSerializer.ReleaseCommandQueueRef]
//   - [MTLSerializer.ReleaseComputePipelineStateRef]
//   - [MTLSerializer.ReleaseDepthStencilStateRef]
//   - [MTLSerializer.ReleaseEventRef]
//   - [MTLSerializer.ReleaseFenceRef]
//   - [MTLSerializer.ReleaseFunctionRef]
//   - [MTLSerializer.ReleaseHeapRef]
//   - [MTLSerializer.ReleaseNotificationRef]
//   - [MTLSerializer.ReleaseRenderPipelineStateRef]
//   - [MTLSerializer.ReleaseSamplerStateRef]
//   - [MTLSerializer.ReleaseTextureRef]
//   - [MTLSerializer.SharedEventSetSignaledValueEventRefAllocator]
//   - [MTLSerializer.SharedEventSignaledValueForEventRefAllocator]
//   - [MTLSerializer.SharedEventWaitSignaledValueTimeoutMSEventRefAllocator]
//   - [MTLSerializer.SizeInfoForHeapAllocator]
//   - [MTLSerializer.SupportsAsyncWithReply]
//   - [MTLSerializer.SupportsCorrectBaseVertex]
//   - [MTLSerializer.SupportsOpenGL]
//   - [MTLSerializer.UniqueIdentifierForComputePipelineStateAllocator]
//   - [MTLSerializer.UniqueIdentifierForRenderPipelineStateAllocator]
//   - [MTLSerializer.UniqueIdentifierForSamplerStateAllocator]
//   - [MTLSerializer.UniqueIdentifierForTextureAllocator]
//   - [MTLSerializer.InitWithDevice]
//   - [MTLSerializer.InitWithDeviceDeserializerGeneratesResourceRefs]
//   - [MTLSerializer.InitWithDeviceDeserializerGeneratesResourceRefsDeserializerVersion]
//   - [MTLSerializer.InitWithDeviceObjectRefAllocatorDeserializerGeneratesResourceRefs]
//   - [MTLSerializer.InitWithDeviceObjectRefAllocatorDeserializerGeneratesResourceRefsDeserializerVersion]
type MTLSerializer struct {
	objectivec.Object
}

// MTLSerializerFromID constructs a [MTLSerializer] from an objc.ID.
func MTLSerializerFromID(id objc.ID) MTLSerializer {
	return MTLSerializer{objectivec.Object{ID: id}}
}

// Ensure MTLSerializer implements IMTLSerializer.
var _ IMTLSerializer = MTLSerializer{}

// An interface definition for the [MTLSerializer] class.
//
// # Methods
//
//   - [IMTLSerializer.ArgumentBufferLayoutConstantAtIndexLayoutRefAllocator]
//   - [IMTLSerializer.ArgumentEncoderConstantAtIndexEncoderRefBufferRefAllocator]
//   - [IMTLSerializer.ArgumentEncoderSetArgumentBufferOffsetEncoderRefAllocator]
//   - [IMTLSerializer.ArgumentEncoderSetBuffersOffsetsWithRangeEncoderRefAllocator]
//   - [IMTLSerializer.ArgumentEncoderSetSamplerStatesWithRangeEncoderRefAllocator]
//   - [IMTLSerializer.ArgumentEncoderSetTexturesWithRangeEncoderRefAllocator]
//   - [IMTLSerializer.BufferGPUAddressAllocator]
//   - [IMTLSerializer.ComputePipelineWithReplyDataReplyDataSizePipelineInfoErrorMessage]
//   - [IMTLSerializer.DeleteArgumentBufferLayoutRefAllocator]
//   - [IMTLSerializer.DeleteArgumentEncoderRefAllocator]
//   - [IMTLSerializer.DeleteBufferRefAllocator]
//   - [IMTLSerializer.DeleteCommandQueueRefAllocator]
//   - [IMTLSerializer.DeleteComputePipelineStateRefAllocator]
//   - [IMTLSerializer.DeleteDepthStencilStateRefAllocator]
//   - [IMTLSerializer.DeleteEventRefAllocator]
//   - [IMTLSerializer.DeleteFenceRefAllocator]
//   - [IMTLSerializer.DeleteFunctionRefAllocator]
//   - [IMTLSerializer.DeleteHeapRefAllocator]
//   - [IMTLSerializer.DeleteRenderPipelineStateRefAllocator]
//   - [IMTLSerializer.DeleteSamplerStateRefAllocator]
//   - [IMTLSerializer.DeleteTextureRefAllocator]
//   - [IMTLSerializer.DeserializerGeneratesResourceRefs]
//   - [IMTLSerializer.DidModifyRangeBuffer]
//   - [IMTLSerializer.DoesAliasResourcesCountAllResourceAllocator]
//   - [IMTLSerializer.GetComputeInfoWithAllocator]
//   - [IMTLSerializer.HandleNewObjectReplyDataReplyDataSize]
//   - [IMTLSerializer.HandleNewObjectReplyDataReplyDataSizeErrorMessage]
//   - [IMTLSerializer.HeapBufferSizeAndAlignWithLengthOptionsAllocator]
//   - [IMTLSerializer.HeapTextureSizeAndAlignWithDescriptorAllocator]
//   - [IMTLSerializer.MakeAliasableResourceAllocator]
//   - [IMTLSerializer.MaxAvailableSizeWithAlignmentHeapAllocator]
//   - [IMTLSerializer.MinimumLinearTextureAlignmentForPixelFormatAllocator]
//   - [IMTLSerializer.MinimumTextureBufferAlignmentForPixelFormatAllocator]
//   - [IMTLSerializer.NewArgumentBufferLayoutRef]
//   - [IMTLSerializer.NewArgumentBufferLayoutWithStructTypeAllocator]
//   - [IMTLSerializer.NewArgumentEncoderRef]
//   - [IMTLSerializer.NewArgumentEncoderWithLayoutAllocator]
//   - [IMTLSerializer.NewBufferRef]
//   - [IMTLSerializer.NewBufferWithLengthOptionsHeapOffsetUseOffsetAllocator]
//   - [IMTLSerializer.NewCommandBufferRef]
//   - [IMTLSerializer.NewCommandQueueRef]
//   - [IMTLSerializer.NewComputePipelineStateRef]
//   - [IMTLSerializer.NewComputePipelineStateWithSerializedDescriptorAllocator]
//   - [IMTLSerializer.NewDepthStencilStateRef]
//   - [IMTLSerializer.NewDepthStencilStateWithDescriptor]
//   - [IMTLSerializer.NewDepthStencilStateWithDescriptorAllocator]
//   - [IMTLSerializer.NewEventRef]
//   - [IMTLSerializer.NewFenceRef]
//   - [IMTLSerializer.NewFenceWithAllocator]
//   - [IMTLSerializer.NewFunctionRef]
//   - [IMTLSerializer.NewFunctionWithIR]
//   - [IMTLSerializer.NewHeapRef]
//   - [IMTLSerializer.NewHeapWithDescriptorAllocator]
//   - [IMTLSerializer.NewIOSurfaceTextureWithDescriptorPlaneAllocator]
//   - [IMTLSerializer.NewNotificationRef]
//   - [IMTLSerializer.NewRenderPipelineStateRef]
//   - [IMTLSerializer.NewRenderPipelineStateWithSerializedDescriptorAllocator]
//   - [IMTLSerializer.NewSamplerStateRef]
//   - [IMTLSerializer.NewSamplerStateWithDescriptor]
//   - [IMTLSerializer.NewSamplerStateWithDescriptorAllocator]
//   - [IMTLSerializer.NewSharedEventWithAllocator]
//   - [IMTLSerializer.NewSharedEventWithHandleAllocator]
//   - [IMTLSerializer.NewSharedEventWithMachPortAllocator]
//   - [IMTLSerializer.NewSharedEventWithOptionsAllocator]
//   - [IMTLSerializer.NewSharedTextureWithDescriptorAllocator]
//   - [IMTLSerializer.NewSharedTextureWithHandle]
//   - [IMTLSerializer.NewTextureRef]
//   - [IMTLSerializer.NewTextureViewWithPixelFormatBaseTextureAllocator]
//   - [IMTLSerializer.NewTextureViewWithPixelFormatTextureTypeLevelsSlicesBaseTextureAllocator]
//   - [IMTLSerializer.NewTextureWithBufferDescriptorOffsetBytesPerRowAllocator]
//   - [IMTLSerializer.NewTextureWithDescriptor]
//   - [IMTLSerializer.NewTextureWithDescriptorAllocator]
//   - [IMTLSerializer.NewTextureWithDescriptorHeapOffsetUseOffsetAllocator]
//   - [IMTLSerializer.NewTiledTextureWithBufferDescriptorOffsetBytesPerRowAllocator]
//   - [IMTLSerializer.NotifyListenerForEventRefAtValueAllocator]
//   - [IMTLSerializer.PayloadFromReplyDataReplyDataSize]
//   - [IMTLSerializer.ReflectionSerializationVersion]
//   - [IMTLSerializer.SetReflectionSerializationVersion]
//   - [IMTLSerializer.ReleaseArgumentBufferLayoutRef]
//   - [IMTLSerializer.ReleaseArgumentEncoderRef]
//   - [IMTLSerializer.ReleaseBufferRef]
//   - [IMTLSerializer.ReleaseCommandBufferRef]
//   - [IMTLSerializer.ReleaseCommandQueueRef]
//   - [IMTLSerializer.ReleaseComputePipelineStateRef]
//   - [IMTLSerializer.ReleaseDepthStencilStateRef]
//   - [IMTLSerializer.ReleaseEventRef]
//   - [IMTLSerializer.ReleaseFenceRef]
//   - [IMTLSerializer.ReleaseFunctionRef]
//   - [IMTLSerializer.ReleaseHeapRef]
//   - [IMTLSerializer.ReleaseNotificationRef]
//   - [IMTLSerializer.ReleaseRenderPipelineStateRef]
//   - [IMTLSerializer.ReleaseSamplerStateRef]
//   - [IMTLSerializer.ReleaseTextureRef]
//   - [IMTLSerializer.SharedEventSetSignaledValueEventRefAllocator]
//   - [IMTLSerializer.SharedEventSignaledValueForEventRefAllocator]
//   - [IMTLSerializer.SharedEventWaitSignaledValueTimeoutMSEventRefAllocator]
//   - [IMTLSerializer.SizeInfoForHeapAllocator]
//   - [IMTLSerializer.SupportsAsyncWithReply]
//   - [IMTLSerializer.SupportsCorrectBaseVertex]
//   - [IMTLSerializer.SupportsOpenGL]
//   - [IMTLSerializer.UniqueIdentifierForComputePipelineStateAllocator]
//   - [IMTLSerializer.UniqueIdentifierForRenderPipelineStateAllocator]
//   - [IMTLSerializer.UniqueIdentifierForSamplerStateAllocator]
//   - [IMTLSerializer.UniqueIdentifierForTextureAllocator]
//   - [IMTLSerializer.InitWithDevice]
//   - [IMTLSerializer.InitWithDeviceDeserializerGeneratesResourceRefs]
//   - [IMTLSerializer.InitWithDeviceDeserializerGeneratesResourceRefsDeserializerVersion]
//   - [IMTLSerializer.InitWithDeviceObjectRefAllocatorDeserializerGeneratesResourceRefs]
//   - [IMTLSerializer.InitWithDeviceObjectRefAllocatorDeserializerGeneratesResourceRefsDeserializerVersion]
type IMTLSerializer interface {
	objectivec.IObject

	// Topic: Methods

	ArgumentBufferLayoutConstantAtIndexLayoutRefAllocator(index uint64, ref uint32, allocator objectivec.IObject)
	ArgumentEncoderConstantAtIndexEncoderRefBufferRefAllocator(index uint64, ref uint32, ref2 uint32, allocator objectivec.IObject)
	ArgumentEncoderSetArgumentBufferOffsetEncoderRefAllocator(buffer objectivec.IObject, offset uint64, ref uint32, allocator objectivec.IObject)
	ArgumentEncoderSetBuffersOffsetsWithRangeEncoderRefAllocator(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange, ref uint32, allocator objectivec.IObject)
	ArgumentEncoderSetSamplerStatesWithRangeEncoderRefAllocator(states *objc.ID, range_ foundation.NSRange, ref uint32, allocator objectivec.IObject)
	ArgumentEncoderSetTexturesWithRangeEncoderRefAllocator(textures *objc.ID, range_ foundation.NSRange, ref uint32, allocator objectivec.IObject)
	BufferGPUAddressAllocator(gPUAddress objectivec.IObject, allocator objectivec.IObject)
	ComputePipelineWithReplyDataReplyDataSizePipelineInfoErrorMessage(data unsafe.Pointer, size uint64, info unsafe.Pointer, message *objc.ID) uint32
	DeleteArgumentBufferLayoutRefAllocator(ref uint32, allocator objectivec.IObject)
	DeleteArgumentEncoderRefAllocator(ref uint32, allocator objectivec.IObject)
	DeleteBufferRefAllocator(ref uint32, allocator objectivec.IObject)
	DeleteCommandQueueRefAllocator(ref uint32, allocator objectivec.IObject)
	DeleteComputePipelineStateRefAllocator(ref uint32, allocator objectivec.IObject)
	DeleteDepthStencilStateRefAllocator(ref uint32, allocator objectivec.IObject)
	DeleteEventRefAllocator(ref uint32, allocator objectivec.IObject)
	DeleteFenceRefAllocator(ref uint32, allocator objectivec.IObject)
	DeleteFunctionRefAllocator(ref uint32, allocator objectivec.IObject)
	DeleteHeapRefAllocator(ref uint32, allocator objectivec.IObject)
	DeleteRenderPipelineStateRefAllocator(ref uint32, allocator objectivec.IObject)
	DeleteSamplerStateRefAllocator(ref uint32, allocator objectivec.IObject)
	DeleteTextureRefAllocator(ref uint32, allocator objectivec.IObject)
	DeserializerGeneratesResourceRefs() bool
	DidModifyRangeBuffer(range_ foundation.NSRange, buffer objectivec.IObject) objectivec.IObject
	DoesAliasResourcesCountAllResourceAllocator(resources []objectivec.IObject, count uint64, all bool, resource objectivec.IObject, allocator objectivec.IObject)
	GetComputeInfoWithAllocator(allocator objectivec.IObject)
	HandleNewObjectReplyDataReplyDataSize(data unsafe.Pointer, size uint64) uint32
	HandleNewObjectReplyDataReplyDataSizeErrorMessage(data unsafe.Pointer, size uint64, message *objc.ID) uint32
	HeapBufferSizeAndAlignWithLengthOptionsAllocator(length uint64, options uint64, allocator objectivec.IObject)
	HeapTextureSizeAndAlignWithDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject)
	MakeAliasableResourceAllocator(resource objectivec.IObject, allocator objectivec.IObject)
	MaxAvailableSizeWithAlignmentHeapAllocator(alignment uint64, heap objectivec.IObject, allocator objectivec.IObject)
	MinimumLinearTextureAlignmentForPixelFormatAllocator(format uint64, allocator objectivec.IObject)
	MinimumTextureBufferAlignmentForPixelFormatAllocator(format uint64, allocator objectivec.IObject)
	NewArgumentBufferLayoutRef() uint32
	NewArgumentBufferLayoutWithStructTypeAllocator(type_ objectivec.IObject, allocator objectivec.IObject) uint32
	NewArgumentEncoderRef() uint32
	NewArgumentEncoderWithLayoutAllocator(layout uint32, allocator objectivec.IObject) uint32
	NewBufferRef() uint32
	NewBufferWithLengthOptionsHeapOffsetUseOffsetAllocator(length uint64, options uint64, heap objectivec.IObject, offset uint64, offset2 bool, allocator objectivec.IObject) uint32
	NewCommandBufferRef() uint32
	NewCommandQueueRef() uint32
	NewComputePipelineStateRef() uint32
	NewComputePipelineStateWithSerializedDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32
	NewDepthStencilStateRef() uint32
	NewDepthStencilStateWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewDepthStencilStateWithDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32
	NewEventRef() uint32
	NewFenceRef() uint32
	NewFenceWithAllocator(allocator objectivec.IObject) uint32
	NewFunctionRef() uint32
	NewFunctionWithIR(ir objectivec.IObject) uint32
	NewHeapRef() uint32
	NewHeapWithDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32
	NewIOSurfaceTextureWithDescriptorPlaneAllocator(descriptor objectivec.IObject, plane uint64, allocator objectivec.IObject) uint32
	NewNotificationRef() uint32
	NewRenderPipelineStateRef() uint32
	NewRenderPipelineStateWithSerializedDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32
	NewSamplerStateRef() uint32
	NewSamplerStateWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewSamplerStateWithDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32
	NewSharedEventWithAllocator(allocator objectivec.IObject) uint32
	NewSharedEventWithHandleAllocator(handle objectivec.IObject, allocator objectivec.IObject) uint32
	NewSharedEventWithMachPortAllocator(port uint32, allocator objectivec.IObject) uint32
	NewSharedEventWithOptionsAllocator(options int64, allocator objectivec.IObject) uint32
	NewSharedTextureWithDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32
	NewSharedTextureWithHandle(handle objectivec.IObject) uint32
	NewTextureRef() uint32
	NewTextureViewWithPixelFormatBaseTextureAllocator(format uint64, texture objectivec.IObject, allocator objectivec.IObject) uint32
	NewTextureViewWithPixelFormatTextureTypeLevelsSlicesBaseTextureAllocator(format uint64, type_ uint64, levels foundation.NSRange, slices foundation.NSRange, texture objectivec.IObject, allocator objectivec.IObject) uint32
	NewTextureWithBufferDescriptorOffsetBytesPerRowAllocator(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64, allocator objectivec.IObject) uint32
	NewTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewTextureWithDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32
	NewTextureWithDescriptorHeapOffsetUseOffsetAllocator(descriptor objectivec.IObject, heap objectivec.IObject, offset uint64, offset2 bool, allocator objectivec.IObject) uint32
	NewTiledTextureWithBufferDescriptorOffsetBytesPerRowAllocator(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64, allocator objectivec.IObject) uint32
	NotifyListenerForEventRefAtValueAllocator(ref uint32, value uint64, allocator objectivec.IObject) uint32
	PayloadFromReplyDataReplyDataSize(data string, size uint64) string
	ReflectionSerializationVersion() uint64
	SetReflectionSerializationVersion(value uint64)
	ReleaseArgumentBufferLayoutRef(ref uint32)
	ReleaseArgumentEncoderRef(ref uint32)
	ReleaseBufferRef(ref uint32)
	ReleaseCommandBufferRef(ref uint32)
	ReleaseCommandQueueRef(ref uint32)
	ReleaseComputePipelineStateRef(ref uint32)
	ReleaseDepthStencilStateRef(ref uint32)
	ReleaseEventRef(ref uint32)
	ReleaseFenceRef(ref uint32)
	ReleaseFunctionRef(ref uint32)
	ReleaseHeapRef(ref uint32)
	ReleaseNotificationRef(ref uint32)
	ReleaseRenderPipelineStateRef(ref uint32)
	ReleaseSamplerStateRef(ref uint32)
	ReleaseTextureRef(ref uint32)
	SharedEventSetSignaledValueEventRefAllocator(value uint64, ref uint32, allocator objectivec.IObject)
	SharedEventSignaledValueForEventRefAllocator(ref uint32, allocator objectivec.IObject)
	SharedEventWaitSignaledValueTimeoutMSEventRefAllocator(value uint64, ms uint64, ref uint32, allocator objectivec.IObject)
	SizeInfoForHeapAllocator(heap objectivec.IObject, allocator objectivec.IObject)
	SupportsAsyncWithReply() bool
	SupportsCorrectBaseVertex() bool
	SupportsOpenGL() bool
	UniqueIdentifierForComputePipelineStateAllocator(state objectivec.IObject, allocator objectivec.IObject)
	UniqueIdentifierForRenderPipelineStateAllocator(state objectivec.IObject, allocator objectivec.IObject)
	UniqueIdentifierForSamplerStateAllocator(state objectivec.IObject, allocator objectivec.IObject)
	UniqueIdentifierForTextureAllocator(texture objectivec.IObject, allocator objectivec.IObject)
	InitWithDevice(device objectivec.IObject) MTLSerializer
	InitWithDeviceDeserializerGeneratesResourceRefs(device objectivec.IObject, refs bool) MTLSerializer
	InitWithDeviceDeserializerGeneratesResourceRefsDeserializerVersion(device objectivec.IObject, refs bool, version uint32) MTLSerializer
	InitWithDeviceObjectRefAllocatorDeserializerGeneratesResourceRefs(device objectivec.IObject, allocator objectivec.IObject, refs bool) MTLSerializer
	InitWithDeviceObjectRefAllocatorDeserializerGeneratesResourceRefsDeserializerVersion(device objectivec.IObject, allocator objectivec.IObject, refs bool, version uint32) MTLSerializer
}

// Init initializes the instance.
func (m MTLSerializer) Init() MTLSerializer {
	rv := objc.SendIfResponds[MTLSerializer](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLSerializer) Autorelease() MTLSerializer {
	rv := objc.SendIfResponds[MTLSerializer](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLSerializer creates a new MTLSerializer instance.
func NewMTLSerializer() MTLSerializer {
	class := getMTLSerializerClass()
	rv := objc.SendIfResponds[MTLSerializer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMTLSerializerWithDevice(device objectivec.IObject) MTLSerializer {
	instance := getMTLSerializerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return MTLSerializerFromID(rv)
}

func NewMTLSerializerWithDeviceDeserializerGeneratesResourceRefs(device objectivec.IObject, refs bool) MTLSerializer {
	instance := getMTLSerializerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:deserializerGeneratesResourceRefs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:deserializerGeneratesResourceRefs:"), device, refs)
	return MTLSerializerFromID(rv)
}

func NewMTLSerializerWithDeviceDeserializerGeneratesResourceRefsDeserializerVersion(device objectivec.IObject, refs bool, version uint32) MTLSerializer {
	instance := getMTLSerializerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:deserializerGeneratesResourceRefs:deserializerVersion:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:deserializerGeneratesResourceRefs:deserializerVersion:"), device, refs, version)
	return MTLSerializerFromID(rv)
}

func NewMTLSerializerWithDeviceObjectRefAllocatorDeserializerGeneratesResourceRefs(device objectivec.IObject, allocator objectivec.IObject, refs bool) MTLSerializer {
	instance := getMTLSerializerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:objectRefAllocator:deserializerGeneratesResourceRefs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:objectRefAllocator:deserializerGeneratesResourceRefs:"), device, allocator, refs)
	return MTLSerializerFromID(rv)
}

func NewMTLSerializerWithDeviceObjectRefAllocatorDeserializerGeneratesResourceRefsDeserializerVersion(device objectivec.IObject, allocator objectivec.IObject, refs bool, version uint32) MTLSerializer {
	instance := getMTLSerializerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:objectRefAllocator:deserializerGeneratesResourceRefs:deserializerVersion:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLSerializer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:objectRefAllocator:deserializerGeneratesResourceRefs:deserializerVersion:"), device, allocator, refs, version)
	return MTLSerializerFromID(rv)
}

func (m MTLSerializer) ArgumentBufferLayoutConstantAtIndexLayoutRefAllocator(index uint64, ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("argumentBufferLayoutConstantAtIndex:layoutRef:allocator:"), index, ref, allocator)
}
func (m MTLSerializer) ArgumentEncoderConstantAtIndexEncoderRefBufferRefAllocator(index uint64, ref uint32, ref2 uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("argumentEncoderConstantAtIndex:encoderRef:bufferRef:allocator:"), index, ref, ref2, allocator)
}
func (m MTLSerializer) ArgumentEncoderSetArgumentBufferOffsetEncoderRefAllocator(buffer objectivec.IObject, offset uint64, ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("argumentEncoderSetArgumentBuffer:offset:encoderRef:allocator:"), buffer, offset, ref, allocator)
}
func (m MTLSerializer) ArgumentEncoderSetBuffersOffsetsWithRangeEncoderRefAllocator(buffers *objc.ID, offsets *uint64, range_ foundation.NSRange, ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("argumentEncoderSetBuffers:offsets:withRange:encoderRef:allocator:"), unsafe.Pointer(buffers), unsafe.Pointer(offsets), range_, ref, allocator)
}
func (m MTLSerializer) ArgumentEncoderSetSamplerStatesWithRangeEncoderRefAllocator(states *objc.ID, range_ foundation.NSRange, ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("argumentEncoderSetSamplerStates:withRange:encoderRef:allocator:"), unsafe.Pointer(states), range_, ref, allocator)
}
func (m MTLSerializer) ArgumentEncoderSetTexturesWithRangeEncoderRefAllocator(textures *objc.ID, range_ foundation.NSRange, ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("argumentEncoderSetTextures:withRange:encoderRef:allocator:"), unsafe.Pointer(textures), range_, ref, allocator)
}
func (m MTLSerializer) BufferGPUAddressAllocator(gPUAddress objectivec.IObject, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("bufferGPUAddress:allocator:"), gPUAddress, allocator)
}
func (m MTLSerializer) ComputePipelineWithReplyDataReplyDataSizePipelineInfoErrorMessage(data unsafe.Pointer, size uint64, info unsafe.Pointer, message *objc.ID) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("computePipelineWithReplyData:replyDataSize:pipelineInfo:errorMessage:"), data, size, info, unsafe.Pointer(message))
	return rv
}
func (m MTLSerializer) DeleteArgumentBufferLayoutRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteArgumentBufferLayoutRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DeleteArgumentEncoderRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteArgumentEncoderRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DeleteBufferRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteBufferRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DeleteCommandQueueRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteCommandQueueRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DeleteComputePipelineStateRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteComputePipelineStateRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DeleteDepthStencilStateRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteDepthStencilStateRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DeleteEventRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteEventRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DeleteFenceRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteFenceRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DeleteFunctionRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteFunctionRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DeleteHeapRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteHeapRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DeleteRenderPipelineStateRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteRenderPipelineStateRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DeleteSamplerStateRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteSamplerStateRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DeleteTextureRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteTextureRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) DidModifyRangeBuffer(range_ foundation.NSRange, buffer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("didModifyRange:buffer:"), range_, buffer)
	return objectivec.Object{ID: rv}
}
func (m MTLSerializer) DoesAliasResourcesCountAllResourceAllocator(resources []objectivec.IObject, count uint64, all bool, resource objectivec.IObject, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("doesAliasResources:count:all:resource:allocator:"), objc.CArray(resources), count, all, resource, allocator)
}
func (m MTLSerializer) GetComputeInfoWithAllocator(allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("getComputeInfoWithAllocator:"), allocator)
}
func (m MTLSerializer) HandleNewObjectReplyDataReplyDataSize(data unsafe.Pointer, size uint64) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("handleNewObjectReplyData:replyDataSize:"), data, size)
	return rv
}
func (m MTLSerializer) HandleNewObjectReplyDataReplyDataSizeErrorMessage(data unsafe.Pointer, size uint64, message *objc.ID) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("handleNewObjectReplyData:replyDataSize:errorMessage:"), data, size, unsafe.Pointer(message))
	return rv
}
func (m MTLSerializer) HeapBufferSizeAndAlignWithLengthOptionsAllocator(length uint64, options uint64, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("heapBufferSizeAndAlignWithLength:options:allocator:"), length, options, allocator)
}
func (m MTLSerializer) HeapTextureSizeAndAlignWithDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("heapTextureSizeAndAlignWithDescriptor:allocator:"), descriptor, allocator)
}
func (m MTLSerializer) MakeAliasableResourceAllocator(resource objectivec.IObject, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("makeAliasableResource:allocator:"), resource, allocator)
}
func (m MTLSerializer) MaxAvailableSizeWithAlignmentHeapAllocator(alignment uint64, heap objectivec.IObject, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("maxAvailableSizeWithAlignment:heap:allocator:"), alignment, heap, allocator)
}
func (m MTLSerializer) MinimumLinearTextureAlignmentForPixelFormatAllocator(format uint64, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("minimumLinearTextureAlignmentForPixelFormat:allocator:"), format, allocator)
}
func (m MTLSerializer) MinimumTextureBufferAlignmentForPixelFormatAllocator(format uint64, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("minimumTextureBufferAlignmentForPixelFormat:allocator:"), format, allocator)
}
func (m MTLSerializer) NewArgumentBufferLayoutRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newArgumentBufferLayoutRef"))
	return rv
}
func (m MTLSerializer) NewArgumentBufferLayoutWithStructTypeAllocator(type_ objectivec.IObject, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newArgumentBufferLayoutWithStructType:allocator:"), type_, allocator)
	return rv
}
func (m MTLSerializer) NewArgumentEncoderRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newArgumentEncoderRef"))
	return rv
}
func (m MTLSerializer) NewArgumentEncoderWithLayoutAllocator(layout uint32, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newArgumentEncoderWithLayout:allocator:"), layout, allocator)
	return rv
}
func (m MTLSerializer) NewBufferRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newBufferRef"))
	return rv
}
func (m MTLSerializer) NewBufferWithLengthOptionsHeapOffsetUseOffsetAllocator(length uint64, options uint64, heap objectivec.IObject, offset uint64, offset2 bool, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newBufferWithLength:options:heap:offset:useOffset:allocator:"), length, options, heap, offset, offset2, allocator)
	return rv
}
func (m MTLSerializer) NewCommandBufferRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newCommandBufferRef"))
	return rv
}
func (m MTLSerializer) NewCommandQueueRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newCommandQueueRef"))
	return rv
}
func (m MTLSerializer) NewComputePipelineStateRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newComputePipelineStateRef"))
	return rv
}
func (m MTLSerializer) NewComputePipelineStateWithSerializedDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newComputePipelineStateWithSerializedDescriptor:allocator:"), descriptor, allocator)
	return rv
}
func (m MTLSerializer) NewDepthStencilStateRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newDepthStencilStateRef"))
	return rv
}
func (m MTLSerializer) NewDepthStencilStateWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newDepthStencilStateWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (m MTLSerializer) NewDepthStencilStateWithDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newDepthStencilStateWithDescriptor:allocator:"), descriptor, allocator)
	return rv
}
func (m MTLSerializer) NewEventRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newEventRef"))
	return rv
}
func (m MTLSerializer) NewFenceRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newFenceRef"))
	return rv
}
func (m MTLSerializer) NewFenceWithAllocator(allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newFenceWithAllocator:"), allocator)
	return rv
}
func (m MTLSerializer) NewFunctionRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newFunctionRef"))
	return rv
}
func (m MTLSerializer) NewFunctionWithIR(ir objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newFunctionWithIR:"), ir)
	return rv
}
func (m MTLSerializer) NewHeapRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newHeapRef"))
	return rv
}
func (m MTLSerializer) NewHeapWithDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newHeapWithDescriptor:allocator:"), descriptor, allocator)
	return rv
}
func (m MTLSerializer) NewIOSurfaceTextureWithDescriptorPlaneAllocator(descriptor objectivec.IObject, plane uint64, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newIOSurfaceTextureWithDescriptor:plane:allocator:"), descriptor, plane, allocator)
	return rv
}
func (m MTLSerializer) NewNotificationRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newNotificationRef"))
	return rv
}
func (m MTLSerializer) NewRenderPipelineStateRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newRenderPipelineStateRef"))
	return rv
}
func (m MTLSerializer) NewRenderPipelineStateWithSerializedDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newRenderPipelineStateWithSerializedDescriptor:allocator:"), descriptor, allocator)
	return rv
}
func (m MTLSerializer) NewSamplerStateRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newSamplerStateRef"))
	return rv
}
func (m MTLSerializer) NewSamplerStateWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newSamplerStateWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (m MTLSerializer) NewSamplerStateWithDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newSamplerStateWithDescriptor:allocator:"), descriptor, allocator)
	return rv
}
func (m MTLSerializer) NewSharedEventWithAllocator(allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newSharedEventWithAllocator:"), allocator)
	return rv
}
func (m MTLSerializer) NewSharedEventWithHandleAllocator(handle objectivec.IObject, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newSharedEventWithHandle:allocator:"), handle, allocator)
	return rv
}
func (m MTLSerializer) NewSharedEventWithMachPortAllocator(port uint32, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newSharedEventWithMachPort:allocator:"), port, allocator)
	return rv
}
func (m MTLSerializer) NewSharedEventWithOptionsAllocator(options int64, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newSharedEventWithOptions:allocator:"), options, allocator)
	return rv
}
func (m MTLSerializer) NewSharedTextureWithDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newSharedTextureWithDescriptor:allocator:"), descriptor, allocator)
	return rv
}
func (m MTLSerializer) NewSharedTextureWithHandle(handle objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newSharedTextureWithHandle:"), handle)
	return rv
}
func (m MTLSerializer) NewTextureRef() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newTextureRef"))
	return rv
}
func (m MTLSerializer) NewTextureViewWithPixelFormatBaseTextureAllocator(format uint64, texture objectivec.IObject, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newTextureViewWithPixelFormat:baseTexture:allocator:"), format, texture, allocator)
	return rv
}
func (m MTLSerializer) NewTextureViewWithPixelFormatTextureTypeLevelsSlicesBaseTextureAllocator(format uint64, type_ uint64, levels foundation.NSRange, slices foundation.NSRange, texture objectivec.IObject, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newTextureViewWithPixelFormat:textureType:levels:slices:baseTexture:allocator:"), format, type_, levels, slices, texture, allocator)
	return rv
}
func (m MTLSerializer) NewTextureWithBufferDescriptorOffsetBytesPerRowAllocator(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newTextureWithBuffer:descriptor:offset:bytesPerRow:allocator:"), buffer, descriptor, offset, row, allocator)
	return rv
}
func (m MTLSerializer) NewTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newTextureWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (m MTLSerializer) NewTextureWithDescriptorAllocator(descriptor objectivec.IObject, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newTextureWithDescriptor:allocator:"), descriptor, allocator)
	return rv
}
func (m MTLSerializer) NewTextureWithDescriptorHeapOffsetUseOffsetAllocator(descriptor objectivec.IObject, heap objectivec.IObject, offset uint64, offset2 bool, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newTextureWithDescriptor:heap:offset:useOffset:allocator:"), descriptor, heap, offset, offset2, allocator)
	return rv
}
func (m MTLSerializer) NewTiledTextureWithBufferDescriptorOffsetBytesPerRowAllocator(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("newTiledTextureWithBuffer:descriptor:offset:bytesPerRow:allocator:"), buffer, descriptor, offset, row, allocator)
	return rv
}
func (m MTLSerializer) NotifyListenerForEventRefAtValueAllocator(ref uint32, value uint64, allocator objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("notifyListenerForEventRef:atValue:allocator:"), ref, value, allocator)
	return rv
}
func (m MTLSerializer) PayloadFromReplyDataReplyDataSize(data string, size uint64) string {
	rv := objc.SendIfResponds[*byte](m.ID, objc.Sel("payloadFromReplyData:replyDataSize:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size)
	return objc.GoString(rv)
}
func (m MTLSerializer) ReleaseArgumentBufferLayoutRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseArgumentBufferLayoutRef:"), ref)
}
func (m MTLSerializer) ReleaseArgumentEncoderRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseArgumentEncoderRef:"), ref)
}
func (m MTLSerializer) ReleaseBufferRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseBufferRef:"), ref)
}
func (m MTLSerializer) ReleaseCommandBufferRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseCommandBufferRef:"), ref)
}
func (m MTLSerializer) ReleaseCommandQueueRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseCommandQueueRef:"), ref)
}
func (m MTLSerializer) ReleaseComputePipelineStateRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseComputePipelineStateRef:"), ref)
}
func (m MTLSerializer) ReleaseDepthStencilStateRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseDepthStencilStateRef:"), ref)
}
func (m MTLSerializer) ReleaseEventRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseEventRef:"), ref)
}
func (m MTLSerializer) ReleaseFenceRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseFenceRef:"), ref)
}
func (m MTLSerializer) ReleaseFunctionRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseFunctionRef:"), ref)
}
func (m MTLSerializer) ReleaseHeapRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseHeapRef:"), ref)
}
func (m MTLSerializer) ReleaseNotificationRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseNotificationRef:"), ref)
}
func (m MTLSerializer) ReleaseRenderPipelineStateRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseRenderPipelineStateRef:"), ref)
}
func (m MTLSerializer) ReleaseSamplerStateRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseSamplerStateRef:"), ref)
}
func (m MTLSerializer) ReleaseTextureRef(ref uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("releaseTextureRef:"), ref)
}
func (m MTLSerializer) SharedEventSetSignaledValueEventRefAllocator(value uint64, ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("sharedEventSetSignaledValue:eventRef:allocator:"), value, ref, allocator)
}
func (m MTLSerializer) SharedEventSignaledValueForEventRefAllocator(ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("sharedEventSignaledValueForEventRef:allocator:"), ref, allocator)
}
func (m MTLSerializer) SharedEventWaitSignaledValueTimeoutMSEventRefAllocator(value uint64, ms uint64, ref uint32, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("sharedEventWaitSignaledValue:timeoutMS:eventRef:allocator:"), value, ms, ref, allocator)
}
func (m MTLSerializer) SizeInfoForHeapAllocator(heap objectivec.IObject, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("sizeInfoForHeap:allocator:"), heap, allocator)
}
func (m MTLSerializer) UniqueIdentifierForComputePipelineStateAllocator(state objectivec.IObject, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("uniqueIdentifierForComputePipelineState:allocator:"), state, allocator)
}
func (m MTLSerializer) UniqueIdentifierForRenderPipelineStateAllocator(state objectivec.IObject, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("uniqueIdentifierForRenderPipelineState:allocator:"), state, allocator)
}
func (m MTLSerializer) UniqueIdentifierForSamplerStateAllocator(state objectivec.IObject, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("uniqueIdentifierForSamplerState:allocator:"), state, allocator)
}
func (m MTLSerializer) UniqueIdentifierForTextureAllocator(texture objectivec.IObject, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("uniqueIdentifierForTexture:allocator:"), texture, allocator)
}
func (m MTLSerializer) InitWithDevice(device objectivec.IObject) MTLSerializer {
	rv := objc.SendIfResponds[MTLSerializer](m.ID, objc.Sel("initWithDevice:"), device)
	return rv
}
func (m MTLSerializer) InitWithDeviceDeserializerGeneratesResourceRefs(device objectivec.IObject, refs bool) MTLSerializer {
	rv := objc.SendIfResponds[MTLSerializer](m.ID, objc.Sel("initWithDevice:deserializerGeneratesResourceRefs:"), device, refs)
	return rv
}
func (m MTLSerializer) InitWithDeviceDeserializerGeneratesResourceRefsDeserializerVersion(device objectivec.IObject, refs bool, version uint32) MTLSerializer {
	rv := objc.SendIfResponds[MTLSerializer](m.ID, objc.Sel("initWithDevice:deserializerGeneratesResourceRefs:deserializerVersion:"), device, refs, version)
	return rv
}
func (m MTLSerializer) InitWithDeviceObjectRefAllocatorDeserializerGeneratesResourceRefs(device objectivec.IObject, allocator objectivec.IObject, refs bool) MTLSerializer {
	rv := objc.SendIfResponds[MTLSerializer](m.ID, objc.Sel("initWithDevice:objectRefAllocator:deserializerGeneratesResourceRefs:"), device, allocator, refs)
	return rv
}
func (m MTLSerializer) InitWithDeviceObjectRefAllocatorDeserializerGeneratesResourceRefsDeserializerVersion(device objectivec.IObject, allocator objectivec.IObject, refs bool, version uint32) MTLSerializer {
	rv := objc.SendIfResponds[MTLSerializer](m.ID, objc.Sel("initWithDevice:objectRefAllocator:deserializerGeneratesResourceRefs:deserializerVersion:"), device, allocator, refs, version)
	return rv
}

func (m MTLSerializer) DeserializerGeneratesResourceRefs() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("deserializerGeneratesResourceRefs"))
	return rv
}
func (m MTLSerializer) ReflectionSerializationVersion() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("reflectionSerializationVersion"))
	return rv
}
func (m MTLSerializer) SetReflectionSerializationVersion(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setReflectionSerializationVersion:"), value)
}
func (m MTLSerializer) SupportsAsyncWithReply() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("supportsAsyncWithReply"))
	return rv
}
func (m MTLSerializer) SupportsCorrectBaseVertex() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("supportsCorrectBaseVertex"))
	return rv
}
func (m MTLSerializer) SupportsOpenGL() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("supportsOpenGL"))
	return rv
}
