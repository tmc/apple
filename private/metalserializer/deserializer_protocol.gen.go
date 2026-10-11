// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLDeserializer protocol.
type MTLDeserializerProtocol interface {
	objectivec.IObject

	// DeleteResource protocol.
	DeleteResource(resource uint32)

	// DeleteObjectWithSerializedDataSerializedDataSize protocol.
	DeleteObjectWithSerializedDataSerializedDataSize(data string, size uint64)

	// GetBufferForReference protocol.
	GetBufferForReference(reference uint32) objectivec.IObject

	// GetComputePipelineStateForReference protocol.
	GetComputePipelineStateForReference(reference uint32) objectivec.IObject

	// GetDepthStencilStateForReference protocol.
	GetDepthStencilStateForReference(reference uint32) objectivec.IObject

	// GetFenceForReference protocol.
	GetFenceForReference(reference uint32) objectivec.IObject

	// GetFunctionForReference protocol.
	GetFunctionForReference(reference uint32) objectivec.IObject

	// GetHeapForReference protocol.
	GetHeapForReference(reference uint32) objectivec.IObject

	// GetRenderPipelineStateForReference protocol.
	GetRenderPipelineStateForReference(reference uint32) objectivec.IObject

	// GetResourceForReference protocol.
	GetResourceForReference(reference uint32) objectivec.IObject

	// GetSamplerStateForReference protocol.
	GetSamplerStateForReference(reference uint32) objectivec.IObject

	// GetTextureForReference protocol.
	GetTextureForReference(reference uint32) objectivec.IObject

	// RegisterBuffer protocol.
	RegisterBuffer(buffer objectivec.IObject) uint32

	// GetBytesDataSizeCommand protocol.
	GetBytesDataSizeCommand(bytes unsafe.Pointer, size uint64, command unsafe.Pointer)

	// GetEventForReference protocol.
	GetEventForReference(reference uint32) objectivec.IObject

	// NewFunctionWithSerializedMetallibCommandDataCommandDataSizeOverrideTargetTripleAllocator protocol.
	NewFunctionWithSerializedMetallibCommandDataCommandDataSizeOverrideTargetTripleAllocator(metallib objectivec.IObject, data string, size uint64, triple objectivec.IObject, allocator objectivec.IObject) bool

	// NewObjectCommandWithSerializedDataSerializedDataSize protocol.
	NewObjectCommandWithSerializedDataSerializedDataSize(data string, size uint64) objectivec.IObject

	// NewSharedEventWithEventPortLabelSerializedDataSerializedDataSizeAllocator protocol.
	NewSharedEventWithEventPortLabelSerializedDataSerializedDataSizeAllocator(port uint32, label objectivec.IObject, data string, size uint64, allocator objectivec.IObject)

	// NewSharedTextureWithDescriptorSerializedDataSerializedDataSizeAllocator protocol.
	NewSharedTextureWithDescriptorSerializedDataSerializedDataSizeAllocator(data string, size uint64, allocator objectivec.IObject) objectivec.IObject

	// NewSharedTextureWithHandleSerializedDataSerializedDataSizeAllocator protocol.
	NewSharedTextureWithHandleSerializedDataSerializedDataSizeAllocator(handle objectivec.IObject, data string, size uint64, allocator objectivec.IObject)

	// NewTextureWithIOSurfaceSerializedDataSerializedDataSizeAllocator protocol.
	NewTextureWithIOSurfaceSerializedDataSerializedDataSizeAllocator(iosurface uintptr, data string, size uint64, allocator objectivec.IObject)

	// NotifyListenerForEventWithSerializedDataSerializedDataSizeBlockAllocator protocol.
	NotifyListenerForEventWithSerializedDataSerializedDataSizeBlockAllocator(data string, size uint64, block unsafe.Pointer, allocator objectivec.IObject)

	// OperationWithSerializedDataSerializedDataSize protocol.
	OperationWithSerializedDataSerializedDataSize(data string, size uint64) bool

	// OperationWithSerializedDataSerializedDataSizeAllocator protocol.
	OperationWithSerializedDataSerializedDataSizeAllocator(data string, size uint64, allocator objectivec.IObject) bool

	// RegisterBufferForReferenceBuffer protocol.
	RegisterBufferForReferenceBuffer(reference uint32, buffer objectivec.IObject) uint32

	// RegisterCommandQueue protocol.
	RegisterCommandQueue(queue objectivec.IObject) uint32

	// RegisterCommandQueueForReferenceCommandQueue protocol.
	RegisterCommandQueueForReferenceCommandQueue(reference uint32, queue objectivec.IObject) uint32

	// SubmitCommandSegmentsLengthsCountSubmissionCompletedCommandBufferCompletedCommandQueueRef protocol.
	SubmitCommandSegmentsLengthsCountSubmissionCompletedCommandBufferCompletedCommandQueueRef(segments unsafe.Pointer, lengths *uint64, count uint64, completed unsafe.Pointer, completed2 unsafe.Pointer, ref uint32)

	// GetArgumentEncoderForReference protocol.
	GetArgumentEncoderForReference(reference uint32) objectivec.IObject

	// DecodeSegmentsLengthsCountInto protocol.
	DecodeSegmentsLengthsCountInto(segments unsafe.Pointer, lengths *uint64, count uint64, into objectivec.IObject)

	// GetArgumentBufferLayoutForReference protocol.
	GetArgumentBufferLayoutForReference(reference uint32) objectivec.IObject

	// GetCommandQueueForReference protocol.
	GetCommandQueueForReference(reference uint32) objectivec.IObject

	// RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout protocol.
	RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout(reference uint32, layout objectivec.IObject) uint32

	// RegisterArgumentEncoderForReferenceArgumentEncoder protocol.
	RegisterArgumentEncoderForReferenceArgumentEncoder(reference uint32, encoder objectivec.IObject) uint32

	// RegisterComputePipelineStateForReferenceComputePipeline protocol.
	RegisterComputePipelineStateForReferenceComputePipeline(reference uint32, pipeline objectivec.IObject) uint32

	// RegisterDepthStencilStateForReferenceDepthStencil protocol.
	RegisterDepthStencilStateForReferenceDepthStencil(reference uint32, stencil objectivec.IObject) uint32

	// RegisterEventForReferenceEvent protocol.
	RegisterEventForReferenceEvent(reference uint32, event objectivec.IObject) uint32

	// RegisterFenceForReferenceFence protocol.
	RegisterFenceForReferenceFence(reference uint32, fence objectivec.IObject) uint32

	// RegisterFunctionForReferenceFunction protocol.
	RegisterFunctionForReferenceFunction(reference uint32, function objectivec.IObject) uint32

	// RegisterHeapForReferenceHeap protocol.
	RegisterHeapForReferenceHeap(reference uint32, heap objectivec.IObject) uint32

	// RegisterRenderPipelineStateForReferenceRenderPipeline protocol.
	RegisterRenderPipelineStateForReferenceRenderPipeline(reference uint32, pipeline objectivec.IObject) uint32

	// RegisterSamplerStateForReferenceSampler protocol.
	RegisterSamplerStateForReferenceSampler(reference uint32, sampler objectivec.IObject) uint32

	// RegisterTextureForReferenceTexture protocol.
	RegisterTextureForReferenceTexture(reference uint32, texture objectivec.IObject) uint32
}

// MTLDeserializerProtocolObject wraps an existing Objective-C object that conforms to the MTLDeserializerProtocol protocol.
type MTLDeserializerProtocolObject struct {
	objectivec.Object
}

func (o MTLDeserializerProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLDeserializerProtocolObjectFromID constructs a [MTLDeserializerProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLDeserializerProtocolObjectFromID(id objc.ID) MTLDeserializerProtocolObject {
	return MTLDeserializerProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLDeserializerProtocolObject) DeleteResource(resource uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteResource:"), resource)
}
func (o MTLDeserializerProtocolObject) DeleteObjectWithSerializedDataSerializedDataSize(data string, size uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deleteObjectWithSerializedData:serializedDataSize:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size)
}
func (o MTLDeserializerProtocolObject) GetBufferForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getBufferForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) GetComputePipelineStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getComputePipelineStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) GetDepthStencilStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getDepthStencilStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) GetFenceForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getFenceForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) GetFunctionForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getFunctionForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) GetHeapForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getHeapForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) GetRenderPipelineStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getRenderPipelineStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) GetResourceForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getResourceForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) GetSamplerStateForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getSamplerStateForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) GetTextureForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getTextureForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) RegisterBuffer(buffer objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerBuffer:"), buffer)
	return rv
}
func (o MTLDeserializerProtocolObject) GetBytesDataSizeCommand(bytes unsafe.Pointer, size uint64, command unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("getBytes:dataSize:command:"), bytes, size, command)
}
func (o MTLDeserializerProtocolObject) GetEventForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getEventForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) NewFunctionWithSerializedMetallibCommandDataCommandDataSizeOverrideTargetTripleAllocator(metallib objectivec.IObject, data string, size uint64, triple objectivec.IObject, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("newFunctionWithSerializedMetallib:commandData:commandDataSize:overrideTargetTriple:allocator:"), metallib, unsafe.Pointer(unsafe.StringData(data+"\x00")), size, triple, allocator)
	return rv
}
func (o MTLDeserializerProtocolObject) NewObjectCommandWithSerializedDataSerializedDataSize(data string, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newObjectCommandWithSerializedData:serializedDataSize:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) NewSharedEventWithEventPortLabelSerializedDataSerializedDataSizeAllocator(port uint32, label objectivec.IObject, data string, size uint64, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newSharedEventWithEventPort:label:serializedData:serializedDataSize:allocator:"), port, label, unsafe.Pointer(unsafe.StringData(data+"\x00")), size, allocator)
}
func (o MTLDeserializerProtocolObject) NewSharedTextureWithDescriptorSerializedDataSerializedDataSizeAllocator(data string, size uint64, allocator objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newSharedTextureWithDescriptorSerializedData:serializedDataSize:allocator:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size, allocator)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) NewSharedTextureWithHandleSerializedDataSerializedDataSizeAllocator(handle objectivec.IObject, data string, size uint64, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newSharedTextureWithHandle:serializedData:serializedDataSize:allocator:"), handle, unsafe.Pointer(unsafe.StringData(data+"\x00")), size, allocator)
}
func (o MTLDeserializerProtocolObject) NewTextureWithIOSurfaceSerializedDataSerializedDataSizeAllocator(iosurface uintptr, data string, size uint64, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newTextureWithIOSurface:serializedData:serializedDataSize:allocator:"), iosurface, unsafe.Pointer(unsafe.StringData(data+"\x00")), size, allocator)
}
func (o MTLDeserializerProtocolObject) NotifyListenerForEventWithSerializedDataSerializedDataSizeBlockAllocator(data string, size uint64, block unsafe.Pointer, allocator objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyListenerForEventWithSerializedData:serializedDataSize:block:allocator:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size, block, allocator)
}
func (o MTLDeserializerProtocolObject) OperationWithSerializedDataSerializedDataSize(data string, size uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("operationWithSerializedData:serializedDataSize:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size)
	return rv
}
func (o MTLDeserializerProtocolObject) OperationWithSerializedDataSerializedDataSizeAllocator(data string, size uint64, allocator objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("operationWithSerializedData:serializedDataSize:allocator:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), size, allocator)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterBufferForReferenceBuffer(reference uint32, buffer objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerBufferForReference:buffer:"), reference, buffer)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterCommandQueue(queue objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerCommandQueue:"), queue)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterCommandQueueForReferenceCommandQueue(reference uint32, queue objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerCommandQueueForReference:commandQueue:"), reference, queue)
	return rv
}
func (o MTLDeserializerProtocolObject) SubmitCommandSegmentsLengthsCountSubmissionCompletedCommandBufferCompletedCommandQueueRef(segments unsafe.Pointer, lengths *uint64, count uint64, completed unsafe.Pointer, completed2 unsafe.Pointer, ref uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("submitCommandSegments:lengths:count:submissionCompleted:commandBufferCompleted:commandQueueRef:"), objc.CArray(segments), objc.CArray(lengths), count, completed, completed2, ref)
}
func (o MTLDeserializerProtocolObject) GetArgumentEncoderForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getArgumentEncoderForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) DecodeSegmentsLengthsCountInto(segments unsafe.Pointer, lengths *uint64, count uint64, into objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("decodeSegments:lengths:count:into:"), objc.CArray(segments), objc.CArray(lengths), count, into)
}
func (o MTLDeserializerProtocolObject) GetArgumentBufferLayoutForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getArgumentBufferLayoutForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) GetCommandQueueForReference(reference uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getCommandQueueForReference:"), reference)
	return objectivec.Object{ID: rv}
}
func (o MTLDeserializerProtocolObject) RegisterArgumentBufferLayoutForReferenceArgumentBufferLayout(reference uint32, layout objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerArgumentBufferLayoutForReference:argumentBufferLayout:"), reference, layout)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterArgumentEncoderForReferenceArgumentEncoder(reference uint32, encoder objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerArgumentEncoderForReference:argumentEncoder:"), reference, encoder)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterComputePipelineStateForReferenceComputePipeline(reference uint32, pipeline objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerComputePipelineStateForReference:computePipeline:"), reference, pipeline)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterDepthStencilStateForReferenceDepthStencil(reference uint32, stencil objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerDepthStencilStateForReference:depthStencil:"), reference, stencil)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterEventForReferenceEvent(reference uint32, event objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerEventForReference:event:"), reference, event)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterFenceForReferenceFence(reference uint32, fence objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerFenceForReference:fence:"), reference, fence)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterFunctionForReferenceFunction(reference uint32, function objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerFunctionForReference:function:"), reference, function)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterHeapForReferenceHeap(reference uint32, heap objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerHeapForReference:heap:"), reference, heap)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterRenderPipelineStateForReferenceRenderPipeline(reference uint32, pipeline objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerRenderPipelineStateForReference:renderPipeline:"), reference, pipeline)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterSamplerStateForReferenceSampler(reference uint32, sampler objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerSamplerStateForReference:sampler:"), reference, sampler)
	return rv
}
func (o MTLDeserializerProtocolObject) RegisterTextureForReferenceTexture(reference uint32, texture objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("registerTextureForReference:texture:"), reference, texture)
	return rv
}
