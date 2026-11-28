// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

// C struct types

// CaptureFuncSnapshot
type CaptureFuncSnapshot struct {
	Field1 uint64
	Field2 GTTraceMemHeaderRef
	Field3 uint64
}

// GTAccelerationStructureDescriptorDownloaderMtl4
type GTAccelerationStructureDescriptorDownloaderMtl4 struct {
}

// GTAccelerationStructureDescriptorDownloader_MTL4 is a type alias for GTAccelerationStructureDescriptorDownloaderMtl4 for use in objc.Send[T] calls.
type GTAccelerationStructureDescriptorDownloader_MTL4 = GTAccelerationStructureDescriptorDownloaderMtl4

// GTMTL4RenderPassDescriptor
type GTMTL4RenderPassDescriptor struct {
}

// GTMTL4SMComputeCommandEncoder
type GTMTL4SMComputeCommandEncoder struct {
	Field1 uint64
	Field2 uint64
	Field3 [62]uint64
	Field4 [31]uint32
	Field5 uint32
	Field6 uint32
	Field7 [4]int8
}

// GTMTL4SMMachineLearningCommandEncoder
type GTMTL4SMMachineLearningCommandEncoder struct {
	Field1 uint64
	Field2 uint64
}

// GTMTL4SMRenderCommandEncoder
type GTMTL4SMRenderCommandEncoder struct {
	Field1  GTMTL4RenderPassDescriptorRef
	Field2  [5]uint64
	Field3  [310]uint64
	Field4  uint64
	Field5  uint64
	Field6  uint64
	Field7  [16]GTMTLViewport
	Field8  uint64
	Field9  [16]GTMTLScissorRect
	Field10 uint64
	Field11 GTMTLVertexAmplificationViewMappingRef
	Field12 [8]uint64
	Field13 GTMTLLogicalToPhysicalColorAttachmentMap
	Field14 float32
	Field15 float32
	Field16 float32
	Field17 [4]float32
	Field18 uint32
	Field19 uint32
	Field20 float32
	Field21 [31]uint32
	Field22 [31]uint32
	Field23 [31]uint32
	Field24 uint32
	Field25 uint32
	Field26 uint8
	Field27 uint8
	Field28 uint8
	Field29 uint8
	Field30 uint8
	Field31 uint8
	Field32 uint8
	Field33 [5]uint8
}

// GTMTLAccelerationStructurePassDescriptor
type GTMTLAccelerationStructurePassDescriptor struct {
}

// GTMTLBlitPassDescriptor
type GTMTLBlitPassDescriptor struct {
}

// GTMTLComputePassDescriptor
type GTMTLComputePassDescriptor struct {
}

// GTMTLCoreSync
type GTMTLCoreSync struct {
}

// GTMTLGuestAppClient
type GTMTLGuestAppClient struct {
	Field1  objectivec.Object
	Field2  objectivec.Object
	Field3  objectivec.Object
	Field4  OSUnfairLockS
	Field5  uint32
	Field6  uint64
	Field7  uint64
	Field8  uint64
	Field9  int64
	Field10 objectivec.Object
	Field11 objectivec.Object
	Field12 objectivec.Object
	Field13 objectivec.Object
	Field14 int32
	Field15 int32
	Field16 uint64
	Field17 float64
	Field18 bool
	Field19 [7]int8
}

// GTMTLIndirectCommandBufferDescriptor
type GTMTLIndirectCommandBufferDescriptor struct {
	Field1  uint64
	Field2  uint64
	Field3  uint16
	Field4  uint8
	Field5  uint8
	Field6  uint8
	Field7  uint8
	Field8  uint8
	Field9  uint8
	Field10 uint8
	Field11 uint8
	Field12 uint8
	Field13 uint8
	Field14 uint8
	Field15 uint8
	Field16 uint8
	Field17 uint8
	Field18 uint8
	Field19 uint8
	Field20 uint8
	Field21 uint8
	Field22 uint8
	Field23 uint8
	Field24 uint8
	Field25 uint8
	Field26 uint8
	Field27 uint8
	Field28 uint8
	Field29 [5]uint8
}

// GTMTLLogicalToPhysicalColorAttachmentMap
type GTMTLLogicalToPhysicalColorAttachmentMap struct {
	Field1 [8]uint8
}

// GTMTLRenderPassDescriptor
type GTMTLRenderPassDescriptor struct {
}

// GTMTLResourceStatePassDescriptor
type GTMTLResourceStatePassDescriptor struct {
}

// GTMTLSMCommandEncoder
type GTMTLSMCommandEncoder struct {
	Field1 GTMTLSMObject
	Field2 uint64
	Field3 *byte
	Field4 [1389]uint64
}

// GTMTLSMObject
type GTMTLSMObject struct {
	Field1 uint32
	Field2 uint32
	Field3 uint64
	Field4 uint64
	Field5 uint64
	Field6 GTMTLSMObjectRef
}

// GTMTLSMParallelCommandEncoder
type GTMTLSMParallelCommandEncoder struct {
	Field1 GTMTLRenderPassDescriptorRef
	Field2 [8]uint64
	Field3 [8]uint64
	Field4 uint8
	Field5 uint8
	Field6 uint8
	Field7 uint8
	Field8 [4]int8
}

// GTMTLSMRenderCommandEncoder
type GTMTLSMRenderCommandEncoder struct {
	Field1  GTMTLRenderPassDescriptorRef
	Field2  [1]uint64
	Field3  [1]uint64
	Field4  [62]uint64
	Field5  [31]uint64
	Field6  [128]uint64
	Field7  [16]uint64
	Field8  [1]uint64
	Field9  [62]uint64
	Field10 [128]uint64
	Field11 [16]uint64
	Field12 [1]uint64
	Field13 [62]uint64
	Field14 [128]uint64
	Field15 [16]uint64
	Field16 [1]uint64
	Field17 [62]uint64
	Field18 [128]uint64
	Field19 [16]uint64
	Field20 [1]uint64
	Field21 [62]uint64
	Field22 [128]uint64
	Field23 [16]uint64
	Field24 uint64
	Field25 uint64
	Field26 [16]GTMTLViewport
	Field27 uint64
	Field28 [16]GTMTLScissorRect
	Field29 uint64
	Field30 GTMTLVertexAmplificationViewMappingRef
	Field31 uint64
	Field32 [8]uint64
	Field33 [8]uint64
	Field34 GTMTLLogicalToPhysicalColorAttachmentMap
	Field35 float32
	Field36 float32
	Field37 float32
	Field38 float32
	Field39 float32
	Field40 [4]float32
	Field41 uint32
	Field42 uint32
	Field43 [16]float32
	Field44 [16]float32
	Field45 [16]float32
	Field46 [16]float32
	Field47 [16]float32
	Field48 [16]float32
	Field49 [16]float32
	Field50 [16]float32
	Field51 [16]float32
	Field52 [16]float32
	Field53 float32
	Field54 float32
	Field55 uint32
	Field56 uint32
	Field57 uint32
	Field58 [31]uint32
	Field59 [31]uint32
	Field60 [31]uint32
	Field61 uint32
	Field62 uint32
	Field63 uint32
	Field64 uint8
	Field65 uint8
	Field66 uint8
	Field67 uint8
	Field68 uint8
	Field69 uint8
	Field70 uint8
	Field71 uint8
	Field72 uint8
	Field73 uint8
	Field74 uint8
	Field75 [5]int8
}

// GTMTLScissorRect
type GTMTLScissorRect struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
	Field4 uint64
}

// GTMTLTensorExtents
type GTMTLTensorExtents struct {
	Field1 uint64
	Field2 [16]uint64
}

// GTMTLTensorSlice
type GTMTLTensorSlice struct {
	Field1 GTMTLTensorExtents
	Field2 GTMTLTensorExtents
}

// GTMTLTextureDescriptor
type GTMTLTextureDescriptor struct {
	Field1  uint64
	Field2  uint64
	Field3  uint32
	Field4  uint32
	Field5  uint32
	Field6  uint16
	Field7  uint16
	Field8  uint16
	Field9  uint16
	Field10 uint16
	Field11 uint8
	Field12 uint8
	Field13 uint8
	Field14 uint8
	Field15 uint8
	Field16 uint8
	Field17 uint8
	Field18 uint8
	Field19 uint8
	Field20 uint8
	Field21 uint8
	Field22 uint8
	Field23 uint8
	Field24 uint8
	Field25 [4]uint8
}

// GTMTLTextureViewDescriptor
type GTMTLTextureViewDescriptor struct {
	Field1 GTRange
	Field2 GTRange
	Field3 uint32
	Field4 uint16
	Field5 uint8
	Field6 [1]uint8
}

// GTMTLVertexAmplificationViewMapping
type GTMTLVertexAmplificationViewMapping struct {
}

// GTMTLViewport
type GTMTLViewport struct {
	Field1 float64
	Field2 float64
	Field3 float64
	Field4 float64
	Field5 float64
	Field6 float64
}

// GTRange
type GTRange struct {
	Field1 uint64
	Field2 uint64
}

// GTResourceDownloaderRequest
type GTResourceDownloaderRequest struct {
	Field1  uint64
	Field2  uint64
	Field3  uint64
	Field4  uint64
	Field5  uint64
	Field6  uint32
	Field7  uint16
	Field8  uint8
	Field9  objectivec.Object
	Field10 objectivec.Object
	Field11 objectivec.Object
	Field12 objectivec.Object
	Field13 [51]uint64
}

// GTResourceHarvester
type GTResourceHarvester struct {
}

// GTTraceContext
type GTTraceContext struct {
	Field1  [8]uint8
	Field2  [8]uint64
	Field3  GTTraceStoreRef
	Field4  uint64
	Field5  uint64
	Field6  AprHashTRef
	Field7  unsafe.Pointer
	Field8  int32
	Field9  [4]int8
	Field10 GTTraceStreamRef
	Field11 bool
	Field12 [7]int8
	Field13 [16]GTTraceStoreList
}

// GTTraceEncoder
type GTTraceEncoder struct {
	Field1 GTTraceContextRef
	Field2 GTTraceStreamRef
	Field3 GTTraceFuncRef
	Field4 uint64
	Field5 uint64
	Field6 uint8
	Field7 uint8
	Field8 uint8
	Field9 [5]int8
}

// GTTraceFunc
type GTTraceFunc struct {
}

// GTTraceFuncRef
type GTTraceFuncRef struct {
	Field1 uint64
	Field2 uint64
}

// GTTraceMemHeader
type GTTraceMemHeader struct {
	Field1 uint64
	Field2 uint8
	Field3 uint8
	Field4 uint16
	Field5 uint32
}

// GTTraceMemPool
type GTTraceMemPool struct {
}

// GTTraceStore
type GTTraceStore struct {
}

// GTTraceStoreList
type GTTraceStoreList struct {
	Field1 unsafe.Pointer
	Field2 unsafe.Pointer
	Field3 int32
	Field4 int32
}

// GTTraceStream
type GTTraceStream struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
	Field4 GTTraceMemPoolRef
	Field5 GTTraceStoreList
	Field6 uint64
}

// IndirectArgumentBufferCapabilities
type IndirectArgumentBufferCapabilities struct {
	Field1 objectivec.Object
	Field2 objectivec.Object
	Field3 objectivec.Object
	Field4 objectivec.Object
}

// MPSCNNBatchNormParamsForInference
type MPSCNNBatchNormParamsForInference struct {
}

// MPSFunctionTable
type MPSFunctionTable struct {
}

// MPSPluginCNNConvolutionData
type MPSPluginCNNConvolutionData struct {
	Field1 uint32
	Field2 int32
	Field3 uint32
	Field4 unsafe.Pointer
	Field5 *float32
	Field6 *float32
	Field7 *MPSCNNBatchNormParamsForInferenceRef
}

// MTLCompilerConnectionManager
type MTLCompilerConnectionManager struct {
}

// MTLPipelineCollection
type MTLPipelineCollection struct {
}

// MTLTargetDeviceArch
type MTLTargetDeviceArch struct {
	Field1 uint64
	Field2 uint32
	Field3 *byte
}

// MTLTensorSlice
type MTLTensorSlice struct {
	Field1 objectivec.Object
	Field2 objectivec.Object
}

// MTLVRTextureBounds
type MTLVRTextureBounds struct {
	Field1 float32
	Field2 float32
	Field3 float32
	Field4 float32
}

// NSZone
type NSZone struct {
}

// SparsePageTableCopyOpGPU
type SparsePageTableCopyOpGPU struct {
	Field1 uint64
	Field2 uint64
}

// SparsePageTableUpdateOpGPU
type SparsePageTableUpdateOpGPU struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
}

// TextureViewSlot
type TextureViewSlot struct {
	Field1 metal.MTLResourceID
	Field2 objectivec.Object
	Field3 objectivec.Object
	Field4 [9]uint64
}

// VMBuffer
type VMBuffer struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
	Field4 uint64
	Field5 uint64
	Field6 uint64
}

// IOSurface
type IOSurface struct {
}

// AprArrayHeader
type AprArrayHeader struct {
	Field1 AprPoolTRef
	Field2 int32
	Field3 int32
	Field4 int32
	Field5 *byte
}

// Apr_array_header_t is a type alias for AprArrayHeader for use in objc.Send[T] calls.
type Apr_array_header_t = AprArrayHeader

// AprHash
type AprHash struct {
}

// Apr_hash_t is a type alias for AprHash for use in objc.Send[T] calls.
type Apr_hash_t = AprHash

// AprPool
type AprPool struct {
}

// Apr_pool_t is a type alias for AprPool for use in objc.Send[T] calls.
type Apr_pool_t = AprPool

// DyTransportMessageHeader
type DyTransportMessageHeader struct {
	Field1 uint32
	Field2 uint32
	Field3 uint32
	Field4 uint32
	Field5 uint32
	Field6 uint32
}

// Dy_transport_message_header is a type alias for DyTransportMessageHeader for use in objc.Send[T] calls.
type Dy_transport_message_header = DyTransportMessageHeader

// DyTransportMessageUnpackS
type DyTransportMessageUnpackS struct {
	Field1 DyTransportMessageHeader
	Field2 uint32
	Field3 uint32
	Field4 uint64
	Field5 uint64
	Field6 bool
}

// Dy_transport_message_unpack_s is a type alias for DyTransportMessageUnpackS for use in objc.Send[T] calls.
type Dy_transport_message_unpack_s = DyTransportMessageUnpackS

// Iovec
type Iovec struct {
	Iov_base unsafe.Pointer
	Iov_len  uint64
}

// OpaquePthreadMutex
type OpaquePthreadMutex struct {
	Field1 int64
	Field2 [56]int8
}

// Opaque_pthread_mutex_t is a type alias for OpaquePthreadMutex for use in objc.Send[T] calls.
type Opaque_pthread_mutex_t = OpaquePthreadMutex

// OSUnfairLockS
type OSUnfairLockS struct {
	Field1 uint32
}

// Os_unfair_lock_s is a type alias for OSUnfairLockS for use in objc.Send[T] calls.
type Os_unfair_lock_s = OSUnfairLockS

// SmRegionHeader
type SmRegionHeader struct {
}

// Sm_region_header is a type alias for SmRegionHeader for use in objc.Send[T] calls.
type Sm_region_header = SmRegionHeader
