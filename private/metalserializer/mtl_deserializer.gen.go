// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLDeserializer] class.
var (
	_MTLDeserializerClass     MTLDeserializerClass
	_MTLDeserializerClassOnce sync.Once
)

func getMTLDeserializerClass() MTLDeserializerClass {
	_MTLDeserializerClassOnce.Do(func() {
		_MTLDeserializerClass = MTLDeserializerClass{class: objc.GetClass("_MTLDeserializer")}
	})
	return _MTLDeserializerClass
}

// GetMTLDeserializerClass returns the class object for _MTLDeserializer.
func GetMTLDeserializerClass() MTLDeserializerClass {
	return getMTLDeserializerClass()
}

type MTLDeserializerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLDeserializerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLDeserializerClass) Alloc() MTLDeserializer {
	rv := objc.SendIfResponds[MTLDeserializer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLDeserializer.ArgumentBufferLayoutConstantAtIndexSerializedDataSizeAllocator]
//   - [MTLDeserializer.ArgumentEncoderConstantAtIndexSerializedDataSizeAllocator]
//   - [MTLDeserializer.ArgumentEncoderSetValuesSerializedDataSizeAllocator]
//   - [MTLDeserializer.BufferGPUAddressSerializedDataSizeAllocator]
//   - [MTLDeserializer.ComputeInfoSerializedDataSizeAllocator]
//   - [MTLDeserializer.DecodeSegmentWithHeaderWithIteratorWithDecoderInto]
//   - [MTLDeserializer.DecodeSegmentsLengthsCountInto]
//   - [MTLDeserializer.DeleteArgumentBufferLayoutForReference]
//   - [MTLDeserializer.DeleteArgumentEncoderForReference]
//   - [MTLDeserializer.DeleteBufferForReference]
//   - [MTLDeserializer.DeleteCommandQueueForReference]
//   - [MTLDeserializer.DeleteComputePipelineStateForReference]
//   - [MTLDeserializer.DeleteDepthStencilStateForReference]
//   - [MTLDeserializer.DeleteEventForReference]
//   - [MTLDeserializer.DeleteFenceForReference]
//   - [MTLDeserializer.DeleteFunctionForReference]
//   - [MTLDeserializer.DeleteHeapForReference]
//   - [MTLDeserializer.DeleteObjectWithSerializedDataSerializedDataSize]
//   - [MTLDeserializer.DeleteRenderPipelineStateForReference]
//   - [MTLDeserializer.DeleteResource]
//   - [MTLDeserializer.DeleteSamplerStateForReference]
//   - [MTLDeserializer.DeleteTextureForReference]
//   - [MTLDeserializer.Device]
//   - [MTLDeserializer.DidModifyRangeSerializedDataSize]
//   - [MTLDeserializer.DoResourcesAliasSerializedDataSizeAllocator]
//   - [MTLDeserializer.FunctionWithFunctionRef]
//   - [MTLDeserializer.GenerateResourceRefs]
//   - [MTLDeserializer.GetArgumentBufferLayoutForReference]
//   - [MTLDeserializer.GetArgumentEncoderForReference]
//   - [MTLDeserializer.GetBufferForReference]
//   - [MTLDeserializer.GetBytesDataSizeCommand]
//   - [MTLDeserializer.GetCommandQueueForReference]
//   - [MTLDeserializer.GetComputePipelineStateForReference]
//   - [MTLDeserializer.GetDepthStencilStateForReference]
//   - [MTLDeserializer.GetEventForReference]
//   - [MTLDeserializer.GetFenceForReference]
//   - [MTLDeserializer.GetFunctionForReference]
//   - [MTLDeserializer.GetHeapForReference]
//   - [MTLDeserializer.GetRenderPipelineStateForReference]
//   - [MTLDeserializer.GetResourceForReference]
//   - [MTLDeserializer.GetSamplerStateForReference]
//   - [MTLDeserializer.GetTextureForReference]
//   - [MTLDeserializer.HeapBufferSizeAndAlignSerializedDataSizeAllocator]
//   - [MTLDeserializer.HeapMaxAvailableSizeWithAlignmentSerializedDataSizeAllocator]
//   - [MTLDeserializer.HeapTextureSizeAndAlignSerializedDataSizeAllocator]
//   - [MTLDeserializer.MakeAliasiableResourceSerializedDataSizeAllocator]
//   - [MTLDeserializer.MinimumLinearTextureAlignmentSerializedDataSizeAllocator]
//   - [MTLDeserializer.MinimumTextureBufferAlignmentSerializedDataSizeAllocator]
//   - [MTLDeserializer.NewArgumentBufferLayoutWithStructTypeSerializedDataSizeAllocator]
//   - [MTLDeserializer.NewArgumentEncoderWithBufferLayoutSerializedDataSizeAllocator]
//   - [MTLDeserializer.NewBufferWithHeapAllocator]
//   - [MTLDeserializer.NewComputePipelineStateWithDescriptorSerializedDataSizeAllocator]
//   - [MTLDeserializer.NewDepthStencilStateWithDescriptor]
//   - [MTLDeserializer.NewDepthStencilStateWithDescriptorAllocator]
//   - [MTLDeserializer.NewFenceAllocator]
//   - [MTLDeserializer.NewFunctionWithSerializedMetallibCommandDataCommandDataSizeOverrideTargetTripleAllocator]
//   - [MTLDeserializer.NewHeapWithDescriptor]
//   - [MTLDeserializer.NewHeapWithDescriptorAllocator]
//   - [MTLDeserializer.NewObjectCommandWithSerializedDataSerializedDataSize]
//   - [MTLDeserializer.NewRenderPipelineStateWithDescriptorSerializedDataSizeAllocator]
//   - [MTLDeserializer.NewSamplerStateWithDescriptor]
//   - [MTLDeserializer.NewSamplerStateWithDescriptorAllocator]
//   - [MTLDeserializer.NewSharedEventAllocator]
//   - [MTLDeserializer.NewSharedEventWithEventPortLabelSerializedDataSerializedDataSizeAllocator]
//   - [MTLDeserializer.NewSharedEventWithOptionsAllocator]
//   - [MTLDeserializer.NewSharedTextureWithDescriptorSerializedDataSerializedDataSizeAllocator]
//   - [MTLDeserializer.NewSharedTextureWithHandleSerializedDataSerializedDataSizeAllocator]
//   - [MTLDeserializer.NewTextureViewWithBufferAllocator]
//   - [MTLDeserializer.NewTextureViewWithPixelFormatAllocator]
//   - [MTLDeserializer.NewTextureViewWithSwizzleAllocator]
//   - [MTLDeserializer.NewTextureViewWithTextureTypeAllocator]
//   - [MTLDeserializer.NewTextureWithDescriptor]
//   - [MTLDeserializer.NewTextureWithDescriptorAllocator]
//   - [MTLDeserializer.NewTextureWithHeapAllocator]
//   - [MTLDeserializer.NewTextureWithIOSurfaceSerializedDataSerializedDataSizeAllocator]
//   - [MTLDeserializer.NewTiledTextureViewWithBufferAllocator]
//   - [MTLDeserializer.NotifyListenerForEventWithSerializedDataSerializedDataSizeBlockAllocator]
//   - [MTLDeserializer.OperationWithSerializedDataSerializedDataSize]
//   - [MTLDeserializer.OperationWithSerializedDataSerializedDataSizeAllocator]
//   - [MTLDeserializer.RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout]
//   - [MTLDeserializer.RegisterArgumentEncoderForReferenceArgumentEncoder]
//   - [MTLDeserializer.RegisterBuffer]
//   - [MTLDeserializer.RegisterBufferForReferenceBuffer]
//   - [MTLDeserializer.RegisterCommandQueue]
//   - [MTLDeserializer.RegisterCommandQueueForReferenceCommandQueue]
//   - [MTLDeserializer.RegisterComputePipelineStateForReferenceComputePipeline]
//   - [MTLDeserializer.RegisterDepthStencilStateForReferenceDepthStencil]
//   - [MTLDeserializer.RegisterEventForReferenceEvent]
//   - [MTLDeserializer.RegisterFenceForReferenceFence]
//   - [MTLDeserializer.RegisterFunctionForReferenceFunction]
//   - [MTLDeserializer.RegisterHeapForReferenceHeap]
//   - [MTLDeserializer.RegisterRenderPipelineStateForReferenceRenderPipeline]
//   - [MTLDeserializer.RegisterSamplerStateForReferenceSampler]
//   - [MTLDeserializer.RegisterTextureForReferenceTexture]
//   - [MTLDeserializer.ReplaceRegion]
//   - [MTLDeserializer.SharedEventSetSignaledValueSerializedDataSizeAllocator]
//   - [MTLDeserializer.SharedEventSignaledValueSerializedDataSizeAllocator]
//   - [MTLDeserializer.SharedEventWaitSignaledValueSerializedDataSizeAllocator]
//   - [MTLDeserializer.SizeInfoForHeapSerializedDataSizeAllocator]
//   - [MTLDeserializer.SubmitCommandSegmentsLengthsCountSubmissionCompletedCommandBufferCompletedCommandQueueRef]
//   - [MTLDeserializer.UniqueIdentifierSerializedDataSizeAllocator]
//   - [MTLDeserializer.InitWithDevice]
//   - [MTLDeserializer.InitWithDeviceGenerateResourceRefs]
//   - [MTLDeserializer.InitWithDeviceGenerateResourceRefsObjectDelegateCreateQueues]
//   - [MTLDeserializer.DebugDescription]
//   - [MTLDeserializer.Description]
//   - [MTLDeserializer.Hash]
//   - [MTLDeserializer.Superclass]
type MTLDeserializer struct {
	objectivec.Object
}

// MTLDeserializerFromID constructs a [MTLDeserializer] from an objc.ID.
func MTLDeserializerFromID(id objc.ID) MTLDeserializer {
	return MTLDeserializer{objectivec.Object{ID: id}}
}

// Ensure MTLDeserializer implements IMTLDeserializer.
var _ IMTLDeserializer = MTLDeserializer{}

// An interface definition for the [MTLDeserializer] class.
//
// # Methods
//
//   - [IMTLDeserializer.ArgumentBufferLayoutConstantAtIndexSerializedDataSizeAllocator]
//   - [IMTLDeserializer.ArgumentEncoderConstantAtIndexSerializedDataSizeAllocator]
//   - [IMTLDeserializer.ArgumentEncoderSetValuesSerializedDataSizeAllocator]
//   - [IMTLDeserializer.BufferGPUAddressSerializedDataSizeAllocator]
//   - [IMTLDeserializer.ComputeInfoSerializedDataSizeAllocator]
//   - [IMTLDeserializer.DecodeSegmentWithHeaderWithIteratorWithDecoderInto]
//   - [IMTLDeserializer.DecodeSegmentsLengthsCountInto]
//   - [IMTLDeserializer.DeleteArgumentBufferLayoutForReference]
//   - [IMTLDeserializer.DeleteArgumentEncoderForReference]
//   - [IMTLDeserializer.DeleteBufferForReference]
//   - [IMTLDeserializer.DeleteCommandQueueForReference]
//   - [IMTLDeserializer.DeleteComputePipelineStateForReference]
//   - [IMTLDeserializer.DeleteDepthStencilStateForReference]
//   - [IMTLDeserializer.DeleteEventForReference]
//   - [IMTLDeserializer.DeleteFenceForReference]
//   - [IMTLDeserializer.DeleteFunctionForReference]
//   - [IMTLDeserializer.DeleteHeapForReference]
//   - [IMTLDeserializer.DeleteObjectWithSerializedDataSerializedDataSize]
//   - [IMTLDeserializer.DeleteRenderPipelineStateForReference]
//   - [IMTLDeserializer.DeleteResource]
//   - [IMTLDeserializer.DeleteSamplerStateForReference]
//   - [IMTLDeserializer.DeleteTextureForReference]
//   - [IMTLDeserializer.Device]
//   - [IMTLDeserializer.DidModifyRangeSerializedDataSize]
//   - [IMTLDeserializer.DoResourcesAliasSerializedDataSizeAllocator]
//   - [IMTLDeserializer.FunctionWithFunctionRef]
//   - [IMTLDeserializer.GenerateResourceRefs]
//   - [IMTLDeserializer.GetArgumentBufferLayoutForReference]
//   - [IMTLDeserializer.GetArgumentEncoderForReference]
//   - [IMTLDeserializer.GetBufferForReference]
//   - [IMTLDeserializer.GetBytesDataSizeCommand]
//   - [IMTLDeserializer.GetCommandQueueForReference]
//   - [IMTLDeserializer.GetComputePipelineStateForReference]
//   - [IMTLDeserializer.GetDepthStencilStateForReference]
//   - [IMTLDeserializer.GetEventForReference]
//   - [IMTLDeserializer.GetFenceForReference]
//   - [IMTLDeserializer.GetFunctionForReference]
//   - [IMTLDeserializer.GetHeapForReference]
//   - [IMTLDeserializer.GetRenderPipelineStateForReference]
//   - [IMTLDeserializer.GetResourceForReference]
//   - [IMTLDeserializer.GetSamplerStateForReference]
//   - [IMTLDeserializer.GetTextureForReference]
//   - [IMTLDeserializer.HeapBufferSizeAndAlignSerializedDataSizeAllocator]
//   - [IMTLDeserializer.HeapMaxAvailableSizeWithAlignmentSerializedDataSizeAllocator]
//   - [IMTLDeserializer.HeapTextureSizeAndAlignSerializedDataSizeAllocator]
//   - [IMTLDeserializer.MakeAliasiableResourceSerializedDataSizeAllocator]
//   - [IMTLDeserializer.MinimumLinearTextureAlignmentSerializedDataSizeAllocator]
//   - [IMTLDeserializer.MinimumTextureBufferAlignmentSerializedDataSizeAllocator]
//   - [IMTLDeserializer.NewArgumentBufferLayoutWithStructTypeSerializedDataSizeAllocator]
//   - [IMTLDeserializer.NewArgumentEncoderWithBufferLayoutSerializedDataSizeAllocator]
//   - [IMTLDeserializer.NewBufferWithHeapAllocator]
//   - [IMTLDeserializer.NewComputePipelineStateWithDescriptorSerializedDataSizeAllocator]
//   - [IMTLDeserializer.NewDepthStencilStateWithDescriptor]
//   - [IMTLDeserializer.NewDepthStencilStateWithDescriptorAllocator]
//   - [IMTLDeserializer.NewFenceAllocator]
//   - [IMTLDeserializer.NewFunctionWithSerializedMetallibCommandDataCommandDataSizeOverrideTargetTripleAllocator]
//   - [IMTLDeserializer.NewHeapWithDescriptor]
//   - [IMTLDeserializer.NewHeapWithDescriptorAllocator]
//   - [IMTLDeserializer.NewObjectCommandWithSerializedDataSerializedDataSize]
//   - [IMTLDeserializer.NewRenderPipelineStateWithDescriptorSerializedDataSizeAllocator]
//   - [IMTLDeserializer.NewSamplerStateWithDescriptor]
//   - [IMTLDeserializer.NewSamplerStateWithDescriptorAllocator]
//   - [IMTLDeserializer.NewSharedEventAllocator]
//   - [IMTLDeserializer.NewSharedEventWithEventPortLabelSerializedDataSerializedDataSizeAllocator]
//   - [IMTLDeserializer.NewSharedEventWithOptionsAllocator]
//   - [IMTLDeserializer.NewSharedTextureWithDescriptorSerializedDataSerializedDataSizeAllocator]
//   - [IMTLDeserializer.NewSharedTextureWithHandleSerializedDataSerializedDataSizeAllocator]
//   - [IMTLDeserializer.NewTextureViewWithBufferAllocator]
//   - [IMTLDeserializer.NewTextureViewWithPixelFormatAllocator]
//   - [IMTLDeserializer.NewTextureViewWithSwizzleAllocator]
//   - [IMTLDeserializer.NewTextureViewWithTextureTypeAllocator]
//   - [IMTLDeserializer.NewTextureWithDescriptor]
//   - [IMTLDeserializer.NewTextureWithDescriptorAllocator]
//   - [IMTLDeserializer.NewTextureWithHeapAllocator]
//   - [IMTLDeserializer.NewTextureWithIOSurfaceSerializedDataSerializedDataSizeAllocator]
//   - [IMTLDeserializer.NewTiledTextureViewWithBufferAllocator]
//   - [IMTLDeserializer.NotifyListenerForEventWithSerializedDataSerializedDataSizeBlockAllocator]
//   - [IMTLDeserializer.OperationWithSerializedDataSerializedDataSize]
//   - [IMTLDeserializer.OperationWithSerializedDataSerializedDataSizeAllocator]
//   - [IMTLDeserializer.RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout]
//   - [IMTLDeserializer.RegisterArgumentEncoderForReferenceArgumentEncoder]
//   - [IMTLDeserializer.RegisterBuffer]
//   - [IMTLDeserializer.RegisterBufferForReferenceBuffer]
//   - [IMTLDeserializer.RegisterCommandQueue]
//   - [IMTLDeserializer.RegisterCommandQueueForReferenceCommandQueue]
//   - [IMTLDeserializer.RegisterComputePipelineStateForReferenceComputePipeline]
//   - [IMTLDeserializer.RegisterDepthStencilStateForReferenceDepthStencil]
//   - [IMTLDeserializer.RegisterEventForReferenceEvent]
//   - [IMTLDeserializer.RegisterFenceForReferenceFence]
//   - [IMTLDeserializer.RegisterFunctionForReferenceFunction]
//   - [IMTLDeserializer.RegisterHeapForReferenceHeap]
//   - [IMTLDeserializer.RegisterRenderPipelineStateForReferenceRenderPipeline]
//   - [IMTLDeserializer.RegisterSamplerStateForReferenceSampler]
//   - [IMTLDeserializer.RegisterTextureForReferenceTexture]
//   - [IMTLDeserializer.ReplaceRegion]
//   - [IMTLDeserializer.SharedEventSetSignaledValueSerializedDataSizeAllocator]
//   - [IMTLDeserializer.SharedEventSignaledValueSerializedDataSizeAllocator]
//   - [IMTLDeserializer.SharedEventWaitSignaledValueSerializedDataSizeAllocator]
//   - [IMTLDeserializer.SizeInfoForHeapSerializedDataSizeAllocator]
//   - [IMTLDeserializer.SubmitCommandSegmentsLengthsCountSubmissionCompletedCommandBufferCompletedCommandQueueRef]
//   - [IMTLDeserializer.UniqueIdentifierSerializedDataSizeAllocator]
//   - [IMTLDeserializer.InitWithDevice]
//   - [IMTLDeserializer.InitWithDeviceGenerateResourceRefs]
//   - [IMTLDeserializer.InitWithDeviceGenerateResourceRefsObjectDelegateCreateQueues]
//   - [IMTLDeserializer.DebugDescription]
//   - [IMTLDeserializer.Description]
//   - [IMTLDeserializer.Hash]
//   - [IMTLDeserializer.Superclass]
type IMTLDeserializer interface {
	objectivec.IObject

	// Topic: Methods

	ArgumentBufferLayoutConstantAtIndexSerializedDataSizeAllocator(index unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	ArgumentEncoderConstantAtIndexSerializedDataSizeAllocator(index unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	ArgumentEncoderSetValuesSerializedDataSizeAllocator(values unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	BufferGPUAddressSerializedDataSizeAllocator(gPUAddress unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	ComputeInfoSerializedDataSizeAllocator(info unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	DecodeSegmentWithHeaderWithIteratorWithDecoderInto(header unsafe.Pointer, iterator objectivec.IObject, decoder objectivec.IObject, into objectivec.IObject) objectivec.IObject
	DecodeSegmentsLengthsCountInto(segments unsafe.Pointer, lengths []uint64, count uint64, into objectivec.IObject)
	DeleteArgumentBufferLayoutForReference(reference uint32)
	DeleteArgumentEncoderForReference(reference uint32)
	DeleteBufferForReference(reference uint32)
	DeleteCommandQueueForReference(reference uint32)
	DeleteComputePipelineStateForReference(reference uint32)
	DeleteDepthStencilStateForReference(reference uint32)
	DeleteEventForReference(reference uint32)
	DeleteFenceForReference(reference uint32)
	DeleteFunctionForReference(reference uint32)
	DeleteHeapForReference(reference uint32)
	DeleteObjectWithSerializedDataSerializedDataSize(data string, size uint64)
	DeleteRenderPipelineStateForReference(reference uint32)
	DeleteResource(resource uint32)
	DeleteSamplerStateForReference(reference uint32)
	DeleteTextureForReference(reference uint32)
	Device() unsafe.Pointer
	DidModifyRangeSerializedDataSize(range_ unsafe.Pointer, size uint64) bool
	DoResourcesAliasSerializedDataSizeAllocator(alias unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	FunctionWithFunctionRef(ref uint64) objectivec.IObject
	GenerateResourceRefs() bool
	GetArgumentBufferLayoutForReference(reference uint32) objectivec.IObject
	GetArgumentEncoderForReference(reference uint32) objectivec.IObject
	GetBufferForReference(reference uint32) objectivec.IObject
	GetBytesDataSizeCommand(bytes unsafe.Pointer, size uint64, command unsafe.Pointer)
	GetCommandQueueForReference(reference uint32) objectivec.IObject
	GetComputePipelineStateForReference(reference uint32) objectivec.IObject
	GetDepthStencilStateForReference(reference uint32) objectivec.IObject
	GetEventForReference(reference uint32) objectivec.IObject
	GetFenceForReference(reference uint32) objectivec.IObject
	GetFunctionForReference(reference uint32) objectivec.IObject
	GetHeapForReference(reference uint32) objectivec.IObject
	GetRenderPipelineStateForReference(reference uint32) objectivec.IObject
	GetResourceForReference(reference uint32) objectivec.IObject
	GetSamplerStateForReference(reference uint32) objectivec.IObject
	GetTextureForReference(reference uint32) objectivec.IObject
	HeapBufferSizeAndAlignSerializedDataSizeAllocator(align unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	HeapMaxAvailableSizeWithAlignmentSerializedDataSizeAllocator(alignment unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	HeapTextureSizeAndAlignSerializedDataSizeAllocator(align unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	MakeAliasiableResourceSerializedDataSizeAllocator(resource unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	MinimumLinearTextureAlignmentSerializedDataSizeAllocator(alignment unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	MinimumTextureBufferAlignmentSerializedDataSizeAllocator(alignment unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	NewArgumentBufferLayoutWithStructTypeSerializedDataSizeAllocator(type_ unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	NewArgumentEncoderWithBufferLayoutSerializedDataSizeAllocator(layout unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	NewBufferWithHeapAllocator(heap unsafe.Pointer, allocator objectivec.IObject) bool
	NewComputePipelineStateWithDescriptorSerializedDataSizeAllocator(descriptor unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	NewDepthStencilStateWithDescriptor(descriptor unsafe.Pointer) objectivec.IObject
	NewDepthStencilStateWithDescriptorAllocator(descriptor unsafe.Pointer, allocator objectivec.IObject) bool
	NewFenceAllocator(fence unsafe.Pointer, allocator objectivec.IObject) bool
	NewFunctionWithSerializedMetallibCommandDataCommandDataSizeOverrideTargetTripleAllocator(metallib objectivec.IObject, data string, size uint64, triple objectivec.IObject, allocator objectivec.IObject) bool
	NewHeapWithDescriptor(descriptor unsafe.Pointer) objectivec.IObject
	NewHeapWithDescriptorAllocator(descriptor unsafe.Pointer, allocator objectivec.IObject) bool
	NewObjectCommandWithSerializedDataSerializedDataSize(data string, size uint64) objectivec.IObject
	NewRenderPipelineStateWithDescriptorSerializedDataSizeAllocator(descriptor unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	NewSamplerStateWithDescriptor(descriptor unsafe.Pointer) objectivec.IObject
	NewSamplerStateWithDescriptorAllocator(descriptor unsafe.Pointer, allocator objectivec.IObject) bool
	NewSharedEventAllocator(event unsafe.Pointer, allocator objectivec.IObject) bool
	NewSharedEventWithEventPortLabelSerializedDataSerializedDataSizeAllocator(port uint32, label objectivec.IObject, data string, size uint64, allocator objectivec.IObject)
	NewSharedEventWithOptionsAllocator(options unsafe.Pointer, allocator objectivec.IObject) bool
	NewSharedTextureWithDescriptorSerializedDataSerializedDataSizeAllocator(data string, size uint64, allocator objectivec.IObject) objectivec.IObject
	NewSharedTextureWithHandleSerializedDataSerializedDataSizeAllocator(handle objectivec.IObject, data string, size uint64, allocator objectivec.IObject)
	NewTextureViewWithBufferAllocator(buffer unsafe.Pointer, allocator objectivec.IObject) bool
	NewTextureViewWithPixelFormatAllocator(format unsafe.Pointer, allocator objectivec.IObject) bool
	NewTextureViewWithSwizzleAllocator(swizzle unsafe.Pointer, allocator objectivec.IObject) bool
	NewTextureViewWithTextureTypeAllocator(type_ unsafe.Pointer, allocator objectivec.IObject) bool
	NewTextureWithDescriptor(descriptor unsafe.Pointer) objectivec.IObject
	NewTextureWithDescriptorAllocator(descriptor unsafe.Pointer, allocator objectivec.IObject) bool
	NewTextureWithHeapAllocator(heap unsafe.Pointer, allocator objectivec.IObject) bool
	NewTextureWithIOSurfaceSerializedDataSerializedDataSizeAllocator(iOSurface iosurface.IOSurfaceRef, data string, size uint64, allocator objectivec.IObject)
	NewTiledTextureViewWithBufferAllocator(buffer unsafe.Pointer, allocator objectivec.IObject) bool
	NotifyListenerForEventWithSerializedDataSerializedDataSizeBlockAllocator(data string, size uint64, block VoidHandler, allocator objectivec.IObject)
	OperationWithSerializedDataSerializedDataSize(data string, size uint64) bool
	OperationWithSerializedDataSerializedDataSizeAllocator(data string, size uint64, allocator objectivec.IObject) bool
	RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout(reference uint32, layout objectivec.IObject) uint32
	RegisterArgumentEncoderForReferenceArgumentEncoder(reference uint32, encoder objectivec.IObject) uint32
	RegisterBuffer(buffer objectivec.IObject) uint32
	RegisterBufferForReferenceBuffer(reference uint32, buffer objectivec.IObject) uint32
	RegisterCommandQueue(queue objectivec.IObject) uint32
	RegisterCommandQueueForReferenceCommandQueue(reference uint32, queue objectivec.IObject) uint32
	RegisterComputePipelineStateForReferenceComputePipeline(reference uint32, pipeline objectivec.IObject) uint32
	RegisterDepthStencilStateForReferenceDepthStencil(reference uint32, stencil objectivec.IObject) uint32
	RegisterEventForReferenceEvent(reference uint32, event objectivec.IObject) uint32
	RegisterFenceForReferenceFence(reference uint32, fence objectivec.IObject) uint32
	RegisterFunctionForReferenceFunction(reference uint32, function objectivec.IObject) uint32
	RegisterHeapForReferenceHeap(reference uint32, heap objectivec.IObject) uint32
	RegisterRenderPipelineStateForReferenceRenderPipeline(reference uint32, pipeline objectivec.IObject) uint32
	RegisterSamplerStateForReferenceSampler(reference uint32, sampler objectivec.IObject) uint32
	RegisterTextureForReferenceTexture(reference uint32, texture objectivec.IObject) uint32
	ReplaceRegion(region unsafe.Pointer) objectivec.IObject
	SharedEventSetSignaledValueSerializedDataSizeAllocator(value unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	SharedEventSignaledValueSerializedDataSizeAllocator(value unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	SharedEventWaitSignaledValueSerializedDataSizeAllocator(value unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	SizeInfoForHeapSerializedDataSizeAllocator(heap unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	SubmitCommandSegmentsLengthsCountSubmissionCompletedCommandBufferCompletedCommandQueueRef(segments unsafe.Pointer, lengths *uint64, count uint64, completed VoidHandler, completed2 VoidHandler, ref uint32)
	UniqueIdentifierSerializedDataSizeAllocator(identifier unsafe.Pointer, size uint64, allocator objectivec.IObject) bool
	InitWithDevice(device objectivec.IObject) MTLDeserializer
	InitWithDeviceGenerateResourceRefs(device objectivec.IObject, refs bool) MTLDeserializer
	InitWithDeviceGenerateResourceRefsObjectDelegateCreateQueues(device objectivec.IObject, refs bool, delegate objectivec.IObject, queues bool) MTLDeserializer
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (m MTLDeserializer) Init() MTLDeserializer {
	rv := objc.SendIfResponds[MTLDeserializer](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLDeserializer) Autorelease() MTLDeserializer {
	rv := objc.SendIfResponds[MTLDeserializer](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLDeserializer creates a new MTLDeserializer instance.
func NewMTLDeserializer() MTLDeserializer {
	class := getMTLDeserializerClass()
	rv := objc.SendIfResponds[MTLDeserializer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMTLDeserializerWithDevice(device objectivec.IObject) MTLDeserializer {
	instance := getMTLDeserializerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLDeserializer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return MTLDeserializerFromID(rv)
}

func NewMTLDeserializerWithDeviceGenerateResourceRefs(device objectivec.IObject, refs bool) MTLDeserializer {
	instance := getMTLDeserializerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:generateResourceRefs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLDeserializer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:generateResourceRefs:"), device, refs)
	return MTLDeserializerFromID(rv)
}

func NewMTLDeserializerWithDeviceGenerateResourceRefsObjectDelegateCreateQueues(device objectivec.IObject, refs bool, delegate objectivec.IObject, queues bool) MTLDeserializer {
	instance := getMTLDeserializerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDevice:generateResourceRefs:objectDelegate:createQueues:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLDeserializer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:generateResourceRefs:objectDelegate:createQueues:"), device, refs, delegate, queues)
	return MTLDeserializerFromID(rv)
}

func (m MTLDeserializer) ArgumentBufferLayoutConstantAtIndexSerializedDataSizeAllocator(index unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("argumentBufferLayoutConstantAtIndex:serializedDataSize:allocator:"), index, size, allocator)
	return rv
}
func (m MTLDeserializer) ArgumentEncoderConstantAtIndexSerializedDataSizeAllocator(index unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("argumentEncoderConstantAtIndex:serializedDataSize:allocator:"), index, size, allocator)
	return rv
}
func (m MTLDeserializer) ArgumentEncoderSetValuesSerializedDataSizeAllocator(values unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("argumentEncoderSetValues:serializedDataSize:allocator:"), values, size, allocator)
	return rv
}
func (m MTLDeserializer) BufferGPUAddressSerializedDataSizeAllocator(gPUAddress unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("bufferGPUAddress:serializedDataSize:allocator:"), gPUAddress, size, allocator)
	return rv
}
func (m MTLDeserializer) ComputeInfoSerializedDataSizeAllocator(info unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("computeInfo:serializedDataSize:allocator:"), info, size, allocator)
	return rv
}
func (m MTLDeserializer) DecodeSegmentWithHeaderWithIteratorWithDecoderInto(header unsafe.Pointer, iterator objectivec.IObject, decoder objectivec.IObject, into objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decodeSegmentWithHeader:withIterator:withDecoder:into:"), header, iterator, decoder, into)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) DecodeSegmentsLengthsCountInto(segments unsafe.Pointer, lengths []uint64, count uint64, into objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("decodeSegments:lengths:count:into:"), objc.CArray(segments), objc.CArray(lengths), count, into)
}
func (m MTLDeserializer) DeleteArgumentBufferLayoutForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteArgumentBufferLayoutForReference:"), reference)
}
func (m MTLDeserializer) DeleteArgumentEncoderForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteArgumentEncoderForReference:"), reference)
}
func (m MTLDeserializer) DeleteBufferForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteBufferForReference:"), reference)
}
func (m MTLDeserializer) DeleteCommandQueueForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteCommandQueueForReference:"), reference)
}
func (m MTLDeserializer) DeleteComputePipelineStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteComputePipelineStateForReference:"), reference)
}
func (m MTLDeserializer) DeleteDepthStencilStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteDepthStencilStateForReference:"), reference)
}
func (m MTLDeserializer) DeleteEventForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteEventForReference:"), reference)
}
func (m MTLDeserializer) DeleteFenceForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteFenceForReference:"), reference)
}
func (m MTLDeserializer) DeleteFunctionForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteFunctionForReference:"), reference)
}
func (m MTLDeserializer) DeleteHeapForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteHeapForReference:"), reference)
}
func (m MTLDeserializer) DeleteObjectWithSerializedDataSerializedDataSize(data string, size uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteObjectWithSerializedData:serializedDataSize:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size)
}
func (m MTLDeserializer) DeleteRenderPipelineStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteRenderPipelineStateForReference:"), reference)
}
func (m MTLDeserializer) DeleteResource(resource uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteResource:"), resource)
}
func (m MTLDeserializer) DeleteSamplerStateForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteSamplerStateForReference:"), reference)
}
func (m MTLDeserializer) DeleteTextureForReference(reference uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deleteTextureForReference:"), reference)
}
func (m MTLDeserializer) DidModifyRangeSerializedDataSize(range_ unsafe.Pointer, size uint64) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("didModifyRange:serializedDataSize:"), range_, size)
	return rv
}
func (m MTLDeserializer) DoResourcesAliasSerializedDataSizeAllocator(alias unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("doResourcesAlias:serializedDataSize:allocator:"), alias, size, allocator)
	return rv
}
func (m MTLDeserializer) FunctionWithFunctionRef(ref uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("functionWithFunctionRef:"), ref)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetArgumentBufferLayoutForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getArgumentBufferLayoutForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetArgumentEncoderForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getArgumentEncoderForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetBufferForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getBufferForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetBytesDataSizeCommand(bytes unsafe.Pointer, size uint64, command unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("getBytes:dataSize:command:"), bytes, size, command)
}
func (m MTLDeserializer) GetCommandQueueForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getCommandQueueForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetComputePipelineStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getComputePipelineStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetDepthStencilStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getDepthStencilStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetEventForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getEventForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetFenceForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getFenceForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetFunctionForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getFunctionForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetHeapForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getHeapForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetRenderPipelineStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getRenderPipelineStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetResourceForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getResourceForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetSamplerStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getSamplerStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) GetTextureForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getTextureForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) HeapBufferSizeAndAlignSerializedDataSizeAllocator(align unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("heapBufferSizeAndAlign:serializedDataSize:allocator:"), align, size, allocator)
	return rv
}
func (m MTLDeserializer) HeapMaxAvailableSizeWithAlignmentSerializedDataSizeAllocator(alignment unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("heapMaxAvailableSizeWithAlignment:serializedDataSize:allocator:"), alignment, size, allocator)
	return rv
}
func (m MTLDeserializer) HeapTextureSizeAndAlignSerializedDataSizeAllocator(align unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("heapTextureSizeAndAlign:serializedDataSize:allocator:"), align, size, allocator)
	return rv
}
func (m MTLDeserializer) MakeAliasiableResourceSerializedDataSizeAllocator(resource unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("makeAliasiableResource:serializedDataSize:allocator:"), resource, size, allocator)
	return rv
}
func (m MTLDeserializer) MinimumLinearTextureAlignmentSerializedDataSizeAllocator(alignment unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("minimumLinearTextureAlignment:serializedDataSize:allocator:"), alignment, size, allocator)
	return rv
}
func (m MTLDeserializer) MinimumTextureBufferAlignmentSerializedDataSizeAllocator(alignment unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("minimumTextureBufferAlignment:serializedDataSize:allocator:"), alignment, size, allocator)
	return rv
}
func (m MTLDeserializer) NewArgumentBufferLayoutWithStructTypeSerializedDataSizeAllocator(type_ unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newArgumentBufferLayoutWithStructType:serializedDataSize:allocator:"), type_, size, allocator)
	return rv
}
func (m MTLDeserializer) NewArgumentEncoderWithBufferLayoutSerializedDataSizeAllocator(layout unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newArgumentEncoderWithBufferLayout:serializedDataSize:allocator:"), layout, size, allocator)
	return rv
}
func (m MTLDeserializer) NewBufferWithHeapAllocator(heap unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newBufferWithHeap:allocator:"), heap, allocator)
	return rv
}
func (m MTLDeserializer) NewComputePipelineStateWithDescriptorSerializedDataSizeAllocator(descriptor unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newComputePipelineStateWithDescriptor:serializedDataSize:allocator:"), descriptor, size, allocator)
	return rv
}
func (m MTLDeserializer) NewDepthStencilStateWithDescriptor(descriptor unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newDepthStencilStateWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) NewDepthStencilStateWithDescriptorAllocator(descriptor unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newDepthStencilStateWithDescriptor:allocator:"), descriptor, allocator)
	return rv
}
func (m MTLDeserializer) NewFenceAllocator(fence unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newFence:allocator:"), fence, allocator)
	return rv
}
func (m MTLDeserializer) NewFunctionWithSerializedMetallibCommandDataCommandDataSizeOverrideTargetTripleAllocator(metallib objectivec.IObject, data string, size uint64, triple objectivec.IObject, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newFunctionWithSerializedMetallib:commandData:commandDataSize:overrideTargetTriple:allocator:"), metallib, unsafe.Pointer(unsafe.StringData(data+"\x00")), size, triple, allocator)
	return rv
}
func (m MTLDeserializer) NewHeapWithDescriptor(descriptor unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newHeapWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) NewHeapWithDescriptorAllocator(descriptor unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newHeapWithDescriptor:allocator:"), descriptor, allocator)
	return rv
}
func (m MTLDeserializer) NewObjectCommandWithSerializedDataSerializedDataSize(data string, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newObjectCommandWithSerializedData:serializedDataSize:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) NewRenderPipelineStateWithDescriptorSerializedDataSizeAllocator(descriptor unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newRenderPipelineStateWithDescriptor:serializedDataSize:allocator:"), descriptor, size, allocator)
	return rv
}
func (m MTLDeserializer) NewSamplerStateWithDescriptor(descriptor unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newSamplerStateWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) NewSamplerStateWithDescriptorAllocator(descriptor unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newSamplerStateWithDescriptor:allocator:"), descriptor, allocator)
	return rv
}
func (m MTLDeserializer) NewSharedEventAllocator(event unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newSharedEvent:allocator:"), event, allocator)
	return rv
}
func (m MTLDeserializer) NewSharedEventWithEventPortLabelSerializedDataSerializedDataSizeAllocator(port uint32, label objectivec.IObject, data string, size uint64, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("newSharedEventWithEventPort:label:serializedData:serializedDataSize:allocator:"), port, label, unsafe.Pointer(unsafe.StringData(data+"\x00")), size, allocator)
}
func (m MTLDeserializer) NewSharedEventWithOptionsAllocator(options unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newSharedEventWithOptions:allocator:"), options, allocator)
	return rv
}
func (m MTLDeserializer) NewSharedTextureWithDescriptorSerializedDataSerializedDataSizeAllocator(data string, size uint64, allocator objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newSharedTextureWithDescriptorSerializedData:serializedDataSize:allocator:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size, allocator)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) NewSharedTextureWithHandleSerializedDataSerializedDataSizeAllocator(handle objectivec.IObject, data string, size uint64, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("newSharedTextureWithHandle:serializedData:serializedDataSize:allocator:"), handle, unsafe.Pointer(unsafe.StringData(data+"\x00")), size, allocator)
}
func (m MTLDeserializer) NewTextureViewWithBufferAllocator(buffer unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newTextureViewWithBuffer:allocator:"), buffer, allocator)
	return rv
}
func (m MTLDeserializer) NewTextureViewWithPixelFormatAllocator(format unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newTextureViewWithPixelFormat:allocator:"), format, allocator)
	return rv
}
func (m MTLDeserializer) NewTextureViewWithSwizzleAllocator(swizzle unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newTextureViewWithSwizzle:allocator:"), swizzle, allocator)
	return rv
}
func (m MTLDeserializer) NewTextureViewWithTextureTypeAllocator(type_ unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newTextureViewWithTextureType:allocator:"), type_, allocator)
	return rv
}
func (m MTLDeserializer) NewTextureWithDescriptor(descriptor unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newTextureWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) NewTextureWithDescriptorAllocator(descriptor unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newTextureWithDescriptor:allocator:"), descriptor, allocator)
	return rv
}
func (m MTLDeserializer) NewTextureWithHeapAllocator(heap unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newTextureWithHeap:allocator:"), heap, allocator)
	return rv
}
func (m MTLDeserializer) NewTextureWithIOSurfaceSerializedDataSerializedDataSizeAllocator(iOSurface iosurface.IOSurfaceRef, data string, size uint64, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("newTextureWithIOSurface:serializedData:serializedDataSize:allocator:"), iOSurface, unsafe.Pointer(unsafe.StringData(data+"\x00")), size, allocator)
}
func (m MTLDeserializer) NewTiledTextureViewWithBufferAllocator(buffer unsafe.Pointer, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("newTiledTextureViewWithBuffer:allocator:"), buffer, allocator)
	return rv
}
func (m MTLDeserializer) NotifyListenerForEventWithSerializedDataSerializedDataSizeBlockAllocator(data string, size uint64, block VoidHandler, allocator objectivec.IObject) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("notifyListenerForEventWithSerializedData:serializedDataSize:block:allocator:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size, _block2, allocator)
}
func (m MTLDeserializer) OperationWithSerializedDataSerializedDataSize(data string, size uint64) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("operationWithSerializedData:serializedDataSize:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size)
	return rv
}
func (m MTLDeserializer) OperationWithSerializedDataSerializedDataSizeAllocator(data string, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("operationWithSerializedData:serializedDataSize:allocator:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size, allocator)
	return rv
}
func (m MTLDeserializer) RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout(reference uint32, layout objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerArgumentBufferLayoutForReference:argumentBufferLayout:"), reference, layout)
	return rv
}
func (m MTLDeserializer) RegisterArgumentEncoderForReferenceArgumentEncoder(reference uint32, encoder objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerArgumentEncoderForReference:argumentEncoder:"), reference, encoder)
	return rv
}
func (m MTLDeserializer) RegisterBuffer(buffer objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerBuffer:"), buffer)
	return rv
}
func (m MTLDeserializer) RegisterBufferForReferenceBuffer(reference uint32, buffer objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerBufferForReference:buffer:"), reference, buffer)
	return rv
}
func (m MTLDeserializer) RegisterCommandQueue(queue objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerCommandQueue:"), queue)
	return rv
}
func (m MTLDeserializer) RegisterCommandQueueForReferenceCommandQueue(reference uint32, queue objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerCommandQueueForReference:commandQueue:"), reference, queue)
	return rv
}
func (m MTLDeserializer) RegisterComputePipelineStateForReferenceComputePipeline(reference uint32, pipeline objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerComputePipelineStateForReference:computePipeline:"), reference, pipeline)
	return rv
}
func (m MTLDeserializer) RegisterDepthStencilStateForReferenceDepthStencil(reference uint32, stencil objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerDepthStencilStateForReference:depthStencil:"), reference, stencil)
	return rv
}
func (m MTLDeserializer) RegisterEventForReferenceEvent(reference uint32, event objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerEventForReference:event:"), reference, event)
	return rv
}
func (m MTLDeserializer) RegisterFenceForReferenceFence(reference uint32, fence objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerFenceForReference:fence:"), reference, fence)
	return rv
}
func (m MTLDeserializer) RegisterFunctionForReferenceFunction(reference uint32, function objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerFunctionForReference:function:"), reference, function)
	return rv
}
func (m MTLDeserializer) RegisterHeapForReferenceHeap(reference uint32, heap objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerHeapForReference:heap:"), reference, heap)
	return rv
}
func (m MTLDeserializer) RegisterRenderPipelineStateForReferenceRenderPipeline(reference uint32, pipeline objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerRenderPipelineStateForReference:renderPipeline:"), reference, pipeline)
	return rv
}
func (m MTLDeserializer) RegisterSamplerStateForReferenceSampler(reference uint32, sampler objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerSamplerStateForReference:sampler:"), reference, sampler)
	return rv
}
func (m MTLDeserializer) RegisterTextureForReferenceTexture(reference uint32, texture objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("registerTextureForReference:texture:"), reference, texture)
	return rv
}
func (m MTLDeserializer) ReplaceRegion(region unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("replaceRegion:"), region)
	return objectivec.Object{ID: rv}
}
func (m MTLDeserializer) SharedEventSetSignaledValueSerializedDataSizeAllocator(value unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("sharedEventSetSignaledValue:serializedDataSize:allocator:"), value, size, allocator)
	return rv
}
func (m MTLDeserializer) SharedEventSignaledValueSerializedDataSizeAllocator(value unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("sharedEventSignaledValue:serializedDataSize:allocator:"), value, size, allocator)
	return rv
}
func (m MTLDeserializer) SharedEventWaitSignaledValueSerializedDataSizeAllocator(value unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("sharedEventWaitSignaledValue:serializedDataSize:allocator:"), value, size, allocator)
	return rv
}
func (m MTLDeserializer) SizeInfoForHeapSerializedDataSizeAllocator(heap unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("sizeInfoForHeap:serializedDataSize:allocator:"), heap, size, allocator)
	return rv
}
func (m MTLDeserializer) SubmitCommandSegmentsLengthsCountSubmissionCompletedCommandBufferCompletedCommandQueueRef(segments unsafe.Pointer, lengths *uint64, count uint64, completed VoidHandler, completed2 VoidHandler, ref uint32) {
	_block3, _cleanup3 := NewVoidBlock(completed)
	defer _cleanup3()
	_block4, _cleanup4 := NewVoidBlock(completed2)
	defer _cleanup4()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("submitCommandSegments:lengths:count:submissionCompleted:commandBufferCompleted:commandQueueRef:"), segments, lengths, count, _block3, _block4, ref)
}
func (m MTLDeserializer) UniqueIdentifierSerializedDataSizeAllocator(identifier unsafe.Pointer, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("uniqueIdentifier:serializedDataSize:allocator:"), identifier, size, allocator)
	return rv
}
func (m MTLDeserializer) InitWithDevice(device objectivec.IObject) MTLDeserializer {
	rv := objc.SendIfResponds[MTLDeserializer](m.ID, objc.Sel("initWithDevice:"), device)
	return rv
}
func (m MTLDeserializer) InitWithDeviceGenerateResourceRefs(device objectivec.IObject, refs bool) MTLDeserializer {
	rv := objc.SendIfResponds[MTLDeserializer](m.ID, objc.Sel("initWithDevice:generateResourceRefs:"), device, refs)
	return rv
}
func (m MTLDeserializer) InitWithDeviceGenerateResourceRefsObjectDelegateCreateQueues(device objectivec.IObject, refs bool, delegate objectivec.IObject, queues bool) MTLDeserializer {
	rv := objc.SendIfResponds[MTLDeserializer](m.ID, objc.Sel("initWithDevice:generateResourceRefs:objectDelegate:createQueues:"), device, refs, delegate, queues)
	return rv
}

func (m MTLDeserializer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLDeserializer) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (m MTLDeserializer) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("device"))
	return rv
}
func (m MTLDeserializer) GenerateResourceRefs() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("generateResourceRefs"))
	return rv
}
func (m MTLDeserializer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}
func (m MTLDeserializer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
