// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

// C struct types

// CATransform3D
type CATransform3D struct {
	Field1  float64
	Field2  float64
	Field3  float64
	Field4  float64
	Field5  float64
	Field6  float64
	Field7  float64
	Field8  float64
	Field9  float64
	Field10 float64
	Field11 float64
	Field12 float64
	Field13 float64
	Field14 float64
	Field15 float64
	Field16 float64
}

// CGColorSpace
type CGColorSpace struct {
}

// DataSource
type DataSource struct {
}

// GRCPerFrameData
type GRCPerFrameData struct {
}

// GTCaptureArchive
type GTCaptureArchive struct {
}

// GTCaptureArchiveDecompressor
type GTCaptureArchiveDecompressor struct {
}

// GTData
type GTData struct {
	Field1 unsafe.Pointer
	Field2 uint64
}

// GTError
type GTError struct {
	Field1 uint32
	Field2 int32
	Field3 [4]uint64
	Field4 GTErrorRef
}

// GTMTL4RenderPassDescriptor
type GTMTL4RenderPassDescriptor struct {
}

// GTMTLAccelerationStructureDescriptor
type GTMTLAccelerationStructureDescriptor struct {
}

// GTMTLAccelerationStructurePassDescriptor
type GTMTLAccelerationStructurePassDescriptor struct {
}

// GTMTLBlitPassDescriptor
type GTMTLBlitPassDescriptor struct {
}

// GTMTLCaptureDescriptorInternal
type GTMTLCaptureDescriptorInternal struct {
}

// GTMTLCaptureEnvironment
type GTMTLCaptureEnvironment struct {
}

// GTMTLComputePassDescriptor
type GTMTLComputePassDescriptor struct {
}

// GTMTLCoreSync
type GTMTLCoreSync struct {
}

// GTMTLIndirectCommandBufferDescriptor
type GTMTLIndirectCommandBufferDescriptor struct {
}

// GTMTLIndirectCommandEncoder
type GTMTLIndirectCommandEncoder struct {
	Field1  GTMTLIndirectCommandBufferDescriptorRef
	Field2  uint64
	Field3  uint64
	Field4  uint64
	Field5  uint64
	Field6  uint64
	Field7  uint64
	Field8  uint64
	Field9  uint64
	Field10 uint64
	Field11 uint64
	Field12 uint64
	Field13 uint64
	Field14 uint64
	Field15 uint64
	Field16 uint64
	Field17 uint64
	Field18 uint64
	Field19 uint64
	Field20 uint64
	Field21 uint64
	Field22 uint64
	Field23 uint64
	Field24 uint64
	Field25 uint64
	Field26 uint64
	Field27 uint64
}

// GTMTLIndirectResources
type GTMTLIndirectResources struct {
	Field1  AprArrayHeaderTRef
	Field2  AprHashTRef
	Field3  AprHashTRef
	Field4  AprHashTRef
	Field5  AprHashTRef
	Field6  AprHashTRef
	Field7  AprHashTRef
	Field8  AprHashTRef
	Field9  AprHashTRef
	Field10 AprHashTRef
	Field11 AprHashTRef
	Field12 AprHashTRef
	Field13 AprHashTRef
	Field14 uint8
	Field15 [7]int8
}

// GTMTLLogicalToPhysicalColorAttachmentMap
type GTMTLLogicalToPhysicalColorAttachmentMap struct {
	Field1 [8]uint8
}

// GTMTLRenderPassAttachmentDescriptor
type GTMTLRenderPassAttachmentDescriptor struct {
	Field1  uint64
	Field2  uint64
	Field3  uint16
	Field4  uint16
	Field5  uint16
	Field6  uint16
	Field7  uint8
	Field8  uint8
	Field9  uint8
	Field10 uint8
	Field11 uint8
	Field12 uint8
	Field13 [2]uint8
}

// GTMTLRenderPassColorAttachmentDescriptor
type GTMTLRenderPassColorAttachmentDescriptor struct {
	Field1 GTMTLRenderPassAttachmentDescriptor
	Field2 [4]uint64
}

// GTMTLRenderPassDepthAttachmentDescriptor
type GTMTLRenderPassDepthAttachmentDescriptor struct {
	Field1 GTMTLRenderPassAttachmentDescriptor
	Field2 float64
	Field3 uint8
	Field4 [7]uint8
}

// GTMTLRenderPassDescriptor
type GTMTLRenderPassDescriptor struct {
	Field1  [8]GTMTLRenderPassColorAttachmentDescriptor
	Field2  [4]GTMTLRenderPassSampleBufferAttachmentDescriptor
	Field3  GTMTLRenderPassDepthAttachmentDescriptor
	Field4  GTMTLRenderPassStencilAttachmentDescriptor
	Field5  *float32
	Field6  uint64
	Field7  uint64
	Field8  uint64
	Field9  uint64
	Field10 uint32
	Field11 uint16
	Field12 uint16
	Field13 uint16
	Field14 uint16
	Field15 uint16
	Field16 uint16
	Field17 uint8
	Field18 uint8
	Field19 uint8
	Field20 uint8
	Field21 uint8
	Field22 uint8
	Field23 uint8
	Field24 uint8
}

// GTMTLRenderPassSampleBufferAttachmentDescriptor
type GTMTLRenderPassSampleBufferAttachmentDescriptor struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
	Field4 uint64
	Field5 uint64
}

// GTMTLRenderPassStencilAttachmentDescriptor
type GTMTLRenderPassStencilAttachmentDescriptor struct {
	Field1 GTMTLRenderPassAttachmentDescriptor
	Field2 uint32
	Field3 uint8
	Field4 [3]uint8
}

// GTMTLReplayClient
type GTMTLReplayClient struct {
	Field1  AprPoolTRef
	Field2  GTMTLReplayControllerRef
	Field3  uint64
	Field4  [5]uint64
	Field5  [6]uint32
	Field6  objectivec.Object
	Field7  GTMTLReplayWireframeRenderer
	Field8  GTMTLReplayOperationQueues
	Field9  objectivec.Object
	Field10 objectivec.Object
}

// GTMTLReplayController
type GTMTLReplayController struct {
	// Field40 is a flexible tail. Preserve its alignment without adding storage.
	_       [0]GTMTLReplayThreadData
	Field1  GTMTLReplayDataSourceRef
	Field2  objectivec.Object
	Field3  objectivec.Object
	Field4  objectivec.Object
	Field5  GTMTLReplayDeviceInfoRef
	Field6  GTMTLCoreSyncRef
	Field7  GTMTLReplayHazardTracker
	Field8  objectivec.Object
	Field9  objectivec.Object
	Field10 objectivec.Object
	Field11 objectivec.Object
	Field12 objectivec.Object
	Field13 objectivec.Object
	Field14 objectivec.Object
	Field15 objectivec.Object
	Field16 objectivec.Object
	Field17 objectivec.Object
	Field18 objectivec.Object
	Field19 objectivec.Object
	Field20 objectivec.Object
	Field21 objectivec.Object
	Field22 objectivec.Object
	Field23 objectivec.Object
	Field24 objectivec.Object
	Field25 [1]uint64
	Field26 GTCaptureArchiveDecompressorRef
	Field27 GTSMMTLCommandEncoder
	Field28 GTSMMTLCommandEncoder
	Field29 uint64
	Field30 uint64
	Field31 [2]uint32
	Field32 [1]uint64
	Field33 [1]uint64
	Field34 [4]uint64
	Field35 [3]uint64
	Field36 objectivec.Object
	Field37 objectivec.Object
	Field38 int32
	Field39 [4]int8
}

// GTMTLReplayDataSource
type GTMTLReplayDataSource struct {
	Field1  GTCaptureArchiveRef
	Field2  AprHashTRef
	Field3  AprHashTRef
	Field4  AprHashTRef
	Field5  AprHashTRef
	Field6  AprHashTRef
	Field7  GTSMMTLContextRef
	Field8  objectivec.Object
	Field9  GTMTLCaptureDescriptorInternalRef
	Field10 GTTraceContextRef
	Field11 GTRange
	Field12 [17]uint64
	Field13 [12]uint64
	Field14 GTError
	Field15 GTMTLCaptureEnvironmentRef
	Field16 unsafe.Pointer
	Field17 objectivec.Object
	Field18 objectivec.Object
	Field19 objectivec.Object
	Field20 objectivec.Object
	Field21 objectivec.Object
	Field22 objectivec.Object
}

// GTMTLReplayDeviceInfo
type GTMTLReplayDeviceInfo struct {
}

// GTMTLReplayHazardTracker
type GTMTLReplayHazardTracker struct {
	Field1 AprHashTRef
}

// GTMTLReplayOperationQueues
type GTMTLReplayOperationQueues struct {
	Field1 objectivec.Object
	Field2 objectivec.Object
	Field3 objectivec.Object
}

// GTMTLReplayThreadData
type GTMTLReplayThreadData struct {
	Field1 OpaquePthreadTRef
	Field2 GTMTLReplayControllerRef
	Field3 AprHashTRef
}

// GTMTLReplayWireframeRenderPassDescriptor
type GTMTLReplayWireframeRenderPassDescriptor struct {
	Field1 objectivec.Object
	Field2 objectivec.Object
	Field3 uint16
	Field4 bool
	Field5 [5]uint8
}

// GTMTLReplayWireframeRenderer
type GTMTLReplayWireframeRenderer struct {
	Field1  objectivec.Object
	Field2  GTMTLReplayWireframeRenderPassDescriptor
	Field3  uint64
	Field4  objectivec.Object
	Field5  objectivec.Object
	Field6  objectivec.Object
	Field7  objectivec.Object
	Field8  objectivec.Object
	Field9  objectivec.Object
	Field10 objectivec.Object
	Field11 objectivec.Object
	Field12 objectivec.Object
	Field13 objectivec.Object
	Field14 objectivec.Object
	Field15 objectivec.Object
	Field16 objectivec.Object
	Field17 objectivec.Object
	Field18 objectivec.Object
	Field19 objectivec.Object
	Field20 objectivec.Object
}

// GTMTLResourceStatePassDescriptor
type GTMTLResourceStatePassDescriptor struct {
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

// GTNextDrawableConfig
type GTNextDrawableConfig struct {
	Field1 objectivec.Object
	Field2 uint64
	Field3 uint64
	Field4 bool
	Field5 [7]int8
}

// GTPerfStateGroup
type GTPerfStateGroup struct {
}

// GTRange
type GTRange struct {
	Field1 uint64
	Field2 uint64
}

// GTRegisterPressureInfo
type GTRegisterPressureInfo struct {
	AllocGPRCount                    uint32
	InstructionRegisterPressureInfos [3]uint64
}

// GTRegisterPressureInstructionInfo
type GTRegisterPressureInstructionInfo struct {
}

// GTResourceRestoreRequest
type GTResourceRestoreRequest struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
	Field4 *byte
	Field5 [52]uint64
}

// GTSMMTL4ComputeCommandEncoder
type GTSMMTL4ComputeCommandEncoder struct {
	Field1 uint64
	Field2 uint64
	Field3 [62]uint64
	Field4 [31]uint32
	Field5 uint32
	Field6 uint32
	Field7 [4]int8
}

// GTSMMTL4MachineLearningCommandEncoder
type GTSMMTL4MachineLearningCommandEncoder struct {
	Field1 uint64
	Field2 uint64
}

// GTSMMTL4RenderCommandEncoder
type GTSMMTL4RenderCommandEncoder struct {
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

// GTSMMTLCommandEncoder
type GTSMMTLCommandEncoder struct {
	Field1 GTSMMTLObject
	Field2 uint64
	Field3 *byte
	Field4 [1389]uint64
}

// GTSMMTLContext
type GTSMMTLContext struct {
}

// GTSMMTLObject
type GTSMMTLObject struct {
	Field1 uint32
	Field2 uint32
	Field3 uint64
	Field4 uint64
	Field5 uint64
	Field6 GTSMMTLObjectRef
}

// GTSMMTLParallelCommandEncoder
type GTSMMTLParallelCommandEncoder struct {
	Field1 GTMTLRenderPassDescriptorRef
	Field2 [8]uint64
	Field3 [8]uint64
	Field4 uint8
	Field5 uint8
	Field6 uint8
	Field7 uint8
	Field8 [4]int8
}

// GTSMMTLRenderCommandEncoder
type GTSMMTLRenderCommandEncoder struct {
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

// GTShaderProfilerBinaryInfo
type GTShaderProfilerBinaryInfo struct {
	WaitInfos                  [3]uint64
	BinaryRegisterPressureInfo GTRegisterPressureInfo
	StringTable                [3]uint64
	Instructions               [3]uint64
	TargetClauses              [3]uint64
	BranchTargets              [3]uint64
	BinaryLocations            [3]uint64
	BinaryRanges               [3]uint64
	Registers                  [3]uint64
}

// GTSize
type GTSize struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
}

// GTTraceContext
type GTTraceContext struct {
}

// GTTraceFunc
type GTTraceFunc struct {
	Field1 uint64
	Field2 uint32
	Field3 uint8
	Field4 uint8
	Field5 uint8
	Field6 uint8
	Field7 [48]int8
}

// GTWaitInstructionInfo
type GTWaitInstructionInfo struct {
}

// GroupRange
type GroupRange struct {
	Field1 int32
	Field2 int32
	Field3 uint32
	Field4 uint32
	Field5 uint32
	Field6 uint32
}

// IndirectCommand
type IndirectCommand struct {
	Field1 [5]uint64
	Field2 GTMTLIndirectCommandEncoder
	Field3 GTMTLIndirectResources
	Field4 *byte
}

// OpaqueJSString
type OpaqueJSString struct {
}

// OpaqueJSValue
type OpaqueJSValue struct {
}

// Sampler
type Sampler struct {
	Field1 unsafe.Pointer
	Field2 DataSourceRef
	Field3 uint64
}

// Server
type Server struct {
	Field1  unsafe.Pointer
	Field2  unsafe.Pointer
	Field3  uint64
	Field4  TransportRef
	Field5  SamplerRef
	Field6  uint64
	Field7  objectivec.Object
	Field8  objectivec.Object
	Field9  objectivec.Object
	Field10 objectivec.Object
	Field11 objectivec.Object
	Field12 objectivec.Object
	Field13 uint64
	Field14 objectivec.Object
	Field15 int32
	Field16 objectivec.Object
	Field17 [4]objectivec.Object
	Field18 [4]objectivec.Object
	Field19 [4]*byte
	Field20 [4]*byte
	Field21 [4]uint64
}

// SharedBufferArray
type SharedBufferArray struct {
	ResourcePool GTMTLReplaySharedResourcePool
	RetainArray  *foundation.NSMutableArray
	BufferOffset uint64
}

// SharedCommandBuffer
type SharedCommandBuffer struct {
	CommandQueue   metal.MTLCommandQueueObject
	CommandBuffer  metal.MTLCommandBufferObject
	CommandEncoder metal.MTLCommandEncoderObject
}

// Transport
type Transport struct {
	Field1 unsafe.Pointer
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

// Long
type Long struct {
	Field1 *byte
	Field2 uint64
	Field3 objectivec.Object
	Field4 objectivec.Object
}

// Rep
type Rep struct {
	Field1 int16
	Field2 int
}

// Short
type Short struct {
	Field1 [23]int8
	Field2 objectivec.Object
	Field3 objectivec.Object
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

// MachTimebaseInfo
type MachTimebaseInfo struct {
	Numer uint32
	Denom uint32
}

// Mach_timebase_info is a type alias for MachTimebaseInfo for use in objc.Send[T] calls.
type Mach_timebase_info = MachTimebaseInfo

// OpaquePthreadCond
type OpaquePthreadCond struct {
	__sig    int64
	__opaque [40]int8
}

// Opaque_pthread_cond_t is a type alias for OpaquePthreadCond for use in objc.Send[T] calls.
type Opaque_pthread_cond_t = OpaquePthreadCond

// OpaquePthreadMutex
type OpaquePthreadMutex struct {
	__sig    int64
	__opaque [56]int8
}

// Opaque_pthread_mutex_t is a type alias for OpaquePthreadMutex for use in objc.Send[T] calls.
type Opaque_pthread_mutex_t = OpaquePthreadMutex

// OpaquePthread
type OpaquePthread struct {
}

// Opaque_pthread_t is a type alias for OpaquePthread for use in objc.Send[T] calls.
type Opaque_pthread_t = OpaquePthread

// OSUnfairLockS
type OSUnfairLockS struct {
	_os_unfair_lock_opaque uint32
}

// Os_unfair_lock_s is a type alias for OSUnfairLockS for use in objc.Send[T] calls.
type Os_unfair_lock_s = OSUnfairLockS

// SmRegionHeader
type SmRegionHeader struct {
}

// Sm_region_header is a type alias for SmRegionHeader for use in objc.Send[T] calls.
type Sm_region_header = SmRegionHeader
