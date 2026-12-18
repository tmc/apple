// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLDevice] class.
var (
	_CaptureMTLDeviceClass     CaptureMTLDeviceClass
	_CaptureMTLDeviceClassOnce sync.Once
)

func getCaptureMTLDeviceClass() CaptureMTLDeviceClass {
	_CaptureMTLDeviceClassOnce.Do(func() {
		_CaptureMTLDeviceClass = CaptureMTLDeviceClass{class: objc.GetClass("CaptureMTLDevice")}
	})
	return _CaptureMTLDeviceClass
}

// GetCaptureMTLDeviceClass returns the class object for CaptureMTLDevice.
func GetCaptureMTLDeviceClass() CaptureMTLDeviceClass {
	return getCaptureMTLDeviceClass()
}

type CaptureMTLDeviceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLDeviceClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLDeviceClass) Alloc() CaptureMTLDevice {
	rv := objc.SendIfResponds[CaptureMTLDevice](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLDevice.GPUBVHBuilder]
//   - [CaptureMTLDevice._deviceWrapper]
//   - [CaptureMTLDevice._initArgumentBufferPatchingTypes]
//   - [CaptureMTLDevice._initDummyEncoder]
//   - [CaptureMTLDevice._registerInterestNotification]
//   - [CaptureMTLDevice._removeRequested]
//   - [CaptureMTLDevice._setDeviceWrapper]
//   - [CaptureMTLDevice._wasRemoved]
//   - [CaptureMTLDevice.AcceleratorPort]
//   - [CaptureMTLDevice.Architecture]
//   - [CaptureMTLDevice.ArgumentBuffersSupport]
//   - [CaptureMTLDevice.GetBaseObject]
//   - [CaptureMTLDevice.BufferPinningEnabled]
//   - [CaptureMTLDevice.BufferRobustnessSupport]
//   - [CaptureMTLDevice.CaptureAllocatedObjects]
//   - [CaptureMTLDevice.CaptureEventListener]
//   - [CaptureMTLDevice.CaptureRaytracingEnabled]
//   - [CaptureMTLDevice.CommandBufferErrorOptions]
//   - [CaptureMTLDevice.SetCommandBufferErrorOptions]
//   - [CaptureMTLDevice.CommandQueueLimit]
//   - [CaptureMTLDevice.CompileVisibleFunctionWithDescriptorCompletionHandler]
//   - [CaptureMTLDevice.CompileVisibleFunctionWithDescriptorDestinationBinaryArchiveError]
//   - [CaptureMTLDevice.CompileVisibleFunctionWithDescriptorError]
//   - [CaptureMTLDevice.CompilerPropagatesThreadPriority]
//   - [CaptureMTLDevice.ComputeFunctionCopyIndirectCommandBuffer]
//   - [CaptureMTLDevice.ComputePipelineCopyBuffer]
//   - [CaptureMTLDevice.ComputePipelineCopyIndirectCommandBuffer]
//   - [CaptureMTLDevice.CopyIOSurfaceSharedTextureProperties]
//   - [CaptureMTLDevice.CounterSets]
//   - [CaptureMTLDevice.CurrentAllocatedSize]
//   - [CaptureMTLDevice.CurrentCommandQueueCount]
//   - [CaptureMTLDevice.CurrentPerformanceState]
//   - [CaptureMTLDevice.DeallocateResource]
//   - [CaptureMTLDevice.DedicatedMemorySize]
//   - [CaptureMTLDevice.DefaultCompilerProcessesCount]
//   - [CaptureMTLDevice.DefaultTextureWriteRoundingMode]
//   - [CaptureMTLDevice.DeserializeCompileTimeStatsAddToDictionary]
//   - [CaptureMTLDevice.DeserializeInstanceAccelerationStructureWithFromBytesPrimitiveAccelerationStructuresWithDescriptor]
//   - [CaptureMTLDevice.DeserializeInstanceAccelerationStructureFromBytesPrimitiveAccelerationStructuresWithDescriptor]
//   - [CaptureMTLDevice.DeserializePrimitiveAccelerationStructureWithFromBytesWithDescriptor]
//   - [CaptureMTLDevice.DeserializePrimitiveAccelerationStructureFromBytesWithDescriptor]
//   - [CaptureMTLDevice.DeviceCreationFlags]
//   - [CaptureMTLDevice.DeviceLinearReadOnlyTextureAlignmentBytes]
//   - [CaptureMTLDevice.DeviceLinearTextureAlignmentBytes]
//   - [CaptureMTLDevice.DeviceOrFeatureProfileSupportsFeatureSet]
//   - [CaptureMTLDevice.DeviceSupportsFeatureSet]
//   - [CaptureMTLDevice.DispatchGroup]
//   - [CaptureMTLDevice.DoubleFPConfig]
//   - [CaptureMTLDevice.Downloader]
//   - [CaptureMTLDevice.DummyArgumentEncoder]
//   - [CaptureMTLDevice.DummyEncodeComputePSOIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [CaptureMTLDevice.DummyEncodeICBIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [CaptureMTLDevice.DummyEncodeIntersectionFunctionTableIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [CaptureMTLDevice.DummyEncodeMTL4ComputePSOIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [CaptureMTLDevice.DummyEncodeMTL4RenderPSOIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [CaptureMTLDevice.DummyEncodeRenderPSOIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [CaptureMTLDevice.DummyEncodeRenderPSOIntoArgumentBufferForResourceIndexWithMeshDescriptor]
//   - [CaptureMTLDevice.DummyEncodeSamplerIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [CaptureMTLDevice.DummyEncodeTextureIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [CaptureMTLDevice.DummyEncodeVisibleFunctionTableIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [CaptureMTLDevice.EndCollectingPipelineDescriptors]
//   - [CaptureMTLDevice.FamilyName]
//   - [CaptureMTLDevice.FeatureProfile]
//   - [CaptureMTLDevice.FeatureQueries]
//   - [CaptureMTLDevice.FunctionHandleWithBinaryFunction]
//   - [CaptureMTLDevice.FunctionHandleWithFunction]
//   - [CaptureMTLDevice.FunctionHandleWithFunctionResourceIndex]
//   - [CaptureMTLDevice.GenericAddressSpaceDispatchInfo]
//   - [CaptureMTLDevice.GetBVHBuilderLock]
//   - [CaptureMTLDevice.GetDefaultSamplePositionsCount]
//   - [CaptureMTLDevice.GetRawBVHBuilderPtr]
//   - [CaptureMTLDevice.GetShaderCacheKeys]
//   - [CaptureMTLDevice.GetSurfaceModeWidthHeightForId]
//   - [CaptureMTLDevice.HalfFPConfig]
//   - [CaptureMTLDevice.Harvester]
//   - [CaptureMTLDevice.IndirectArgumentBufferCapabilities]
//   - [CaptureMTLDevice.IndirectArgumentBufferDecodingData]
//   - [CaptureMTLDevice.InvalidateHarvester]
//   - [CaptureMTLDevice.IosurfaceReadOnlyTextureAlignmentBytes]
//   - [CaptureMTLDevice.IosurfaceTextureAlignmentBytes]
//   - [CaptureMTLDevice.IsVendorSliceCompatibleWithDeploymentTargetPlatformSdkVersionCompilerPluginVersion]
//   - [CaptureMTLDevice.LatestSupportedGenericBVHVersion]
//   - [CaptureMTLDevice.Limits]
//   - [CaptureMTLDevice.LinearTextureAlignmentBytes]
//   - [CaptureMTLDevice.LinearTextureArrayAlignmentBytes]
//   - [CaptureMTLDevice.LinearTextureArrayAlignmentSlice]
//   - [CaptureMTLDevice.LlvmVersion]
//   - [CaptureMTLDevice.LoadDynamicLibrariesForComputeDescriptorError]
//   - [CaptureMTLDevice.LoadDynamicLibrariesForComputeDescriptorOptionsError]
//   - [CaptureMTLDevice.LoadDynamicLibrariesForFunctionInsertLibrariesError]
//   - [CaptureMTLDevice.LoadDynamicLibrariesForFunctionInsertLibrariesOptionsError]
//   - [CaptureMTLDevice.Location]
//   - [CaptureMTLDevice.LocationNumber]
//   - [CaptureMTLDevice.MapShaderSampleBufferWithBufferCapacitySize]
//   - [CaptureMTLDevice.MaxAccelerationStructureLevels]
//   - [CaptureMTLDevice.MaxAccelerationStructureTraversalDepth]
//   - [CaptureMTLDevice.MaxArgumentBufferSamplerCount]
//   - [CaptureMTLDevice.MaxBufferLength]
//   - [CaptureMTLDevice.MaxColorAttachments]
//   - [CaptureMTLDevice.MaxComputeAttributes]
//   - [CaptureMTLDevice.MaxComputeBuffers]
//   - [CaptureMTLDevice.MaxComputeInlineDataSize]
//   - [CaptureMTLDevice.MaxComputeLocalMemorySizes]
//   - [CaptureMTLDevice.MaxComputeSamplers]
//   - [CaptureMTLDevice.MaxComputeTextures]
//   - [CaptureMTLDevice.MaxComputeThreadgroupMemory]
//   - [CaptureMTLDevice.MaxComputeThreadgroupMemoryAlignmentBytes]
//   - [CaptureMTLDevice.MaxCustomSamplePositions]
//   - [CaptureMTLDevice.MaxFenceInstances]
//   - [CaptureMTLDevice.MaxFragmentBuffers]
//   - [CaptureMTLDevice.MaxFragmentInlineDataSize]
//   - [CaptureMTLDevice.MaxFragmentSamplers]
//   - [CaptureMTLDevice.MaxFragmentTextures]
//   - [CaptureMTLDevice.MaxFramebufferStorageBits]
//   - [CaptureMTLDevice.MaxFunctionConstantIndices]
//   - [CaptureMTLDevice.MaxIOCommandsInFlight]
//   - [CaptureMTLDevice.MaxIndirectBuffers]
//   - [CaptureMTLDevice.MaxIndirectSamplers]
//   - [CaptureMTLDevice.MaxIndirectSamplersPerDevice]
//   - [CaptureMTLDevice.MaxIndirectTextures]
//   - [CaptureMTLDevice.MaxInterpolants]
//   - [CaptureMTLDevice.MaxInterpolatedComponents]
//   - [CaptureMTLDevice.MaxLineWidth]
//   - [CaptureMTLDevice.MaxPointSize]
//   - [CaptureMTLDevice.MaxPredicatedNestingDepth]
//   - [CaptureMTLDevice.MaxRasterizationRateLayerCount]
//   - [CaptureMTLDevice.MaxTessellationFactor]
//   - [CaptureMTLDevice.MaxTextureBufferWidth]
//   - [CaptureMTLDevice.MaxTextureDepth3D]
//   - [CaptureMTLDevice.MaxTextureDimensionCube]
//   - [CaptureMTLDevice.MaxTextureHeight2D]
//   - [CaptureMTLDevice.MaxTextureHeight3D]
//   - [CaptureMTLDevice.MaxTextureLayers]
//   - [CaptureMTLDevice.MaxTextureWidth1D]
//   - [CaptureMTLDevice.MaxTextureWidth2D]
//   - [CaptureMTLDevice.MaxTextureWidth3D]
//   - [CaptureMTLDevice.MaxThreadgroupMemoryLength]
//   - [CaptureMTLDevice.MaxTileBuffers]
//   - [CaptureMTLDevice.MaxTileInlineDataSize]
//   - [CaptureMTLDevice.MaxTileSamplers]
//   - [CaptureMTLDevice.MaxTileTextures]
//   - [CaptureMTLDevice.MaxTotalComputeThreadsPerThreadgroup]
//   - [CaptureMTLDevice.MaxTransferRate]
//   - [CaptureMTLDevice.MaxVertexAmplificationCount]
//   - [CaptureMTLDevice.MaxVertexAmplificationFactor]
//   - [CaptureMTLDevice.MaxVertexAttributes]
//   - [CaptureMTLDevice.MaxVertexBuffers]
//   - [CaptureMTLDevice.MaxVertexInlineDataSize]
//   - [CaptureMTLDevice.MaxVertexSamplers]
//   - [CaptureMTLDevice.MaxVertexTextures]
//   - [CaptureMTLDevice.MaxViewportCount]
//   - [CaptureMTLDevice.MaxVisibilityQueryOffset]
//   - [CaptureMTLDevice.MaximumCompilerProcessesCount]
//   - [CaptureMTLDevice.MaximumComputeSubstreams]
//   - [CaptureMTLDevice.MetalAssertionsEnabled]
//   - [CaptureMTLDevice.SetMetalAssertionsEnabled]
//   - [CaptureMTLDevice.MinBufferNoCopyAlignmentBytes]
//   - [CaptureMTLDevice.MinConstantBufferAlignmentBytes]
//   - [CaptureMTLDevice.MinLinearTextureAlignmentForPixelFormat]
//   - [CaptureMTLDevice.MinLinearTextureBaseAddressAlignmentForDescriptor]
//   - [CaptureMTLDevice.MinLinearTexturePitchAlignmentForDescriptorMustMatchExactly]
//   - [CaptureMTLDevice.MinTilePixels]
//   - [CaptureMTLDevice.MinimumLinearTextureAlignmentForPixelFormat]
//   - [CaptureMTLDevice.MinimumTextureBufferAlignmentForPixelFormat]
//   - [CaptureMTLDevice.MotionEstimatorCapabilities]
//   - [CaptureMTLDevice.MtlTensorFromGpuResourceID]
//   - [CaptureMTLDevice.Name]
//   - [CaptureMTLDevice.NewAccelerationStructureWithBufferOffset]
//   - [CaptureMTLDevice.NewAccelerationStructureWithBufferOffsetResourceIndex]
//   - [CaptureMTLDevice.NewAccelerationStructureWithDescriptor]
//   - [CaptureMTLDevice.NewAccelerationStructureWithSize]
//   - [CaptureMTLDevice.NewAccelerationStructureWithSizeResourceIndex]
//   - [CaptureMTLDevice.NewAccelerationStructureWithSizeWithDescriptor]
//   - [CaptureMTLDevice.NewArchiveWithURLError]
//   - [CaptureMTLDevice.NewArgumentEncoderWithArguments]
//   - [CaptureMTLDevice.NewArgumentEncoderWithBufferBinding]
//   - [CaptureMTLDevice.NewArgumentEncoderWithLayout]
//   - [CaptureMTLDevice.NewArgumentTableWithDescriptorError]
//   - [CaptureMTLDevice.NewBinaryArchiveWithDescriptorError]
//   - [CaptureMTLDevice.NewBinaryLibraryWithOptionsUrlError]
//   - [CaptureMTLDevice.NewBufferWithBytesLengthOptions]
//   - [CaptureMTLDevice.NewBufferWithBytesLengthOptionsGpuAddress]
//   - [CaptureMTLDevice.NewBufferWithBytesNoCopyLengthOptionsDeallocator]
//   - [CaptureMTLDevice.NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator]
//   - [CaptureMTLDevice.NewBufferWithDescriptor]
//   - [CaptureMTLDevice.NewBufferWithIOSurface]
//   - [CaptureMTLDevice.NewBufferWithLengthOptions]
//   - [CaptureMTLDevice.NewBufferWithLengthOptionsGpuAddress]
//   - [CaptureMTLDevice.NewBufferWithLengthOptionsPlacementSparsePageSize]
//   - [CaptureMTLDevice.NewCNNConvolutionGradientWithDescriptorConvolutionData]
//   - [CaptureMTLDevice.NewCNNConvolutionWithDescriptorConvolutionData]
//   - [CaptureMTLDevice.NewCNNConvolutionWithDescriptorDataSourceFullyConnected]
//   - [CaptureMTLDevice.NewCNNDilatedPoolingMaxWithKernelWidthKernelHeightStrideInPixelsXStrideInPixelsYDilationRateXDilationRateY]
//   - [CaptureMTLDevice.NewCNNNeuronWithNeuronTypeNeuronParameterANeuronParameterBNeuronParameterC]
//   - [CaptureMTLDevice.NewCNNNeuronWithNeuronTypeNeuronParameterAArrayCount]
//   - [CaptureMTLDevice.NewCNNPoolingAverageWithKernelWidthKernelHeightStrideInPixelsXStrideInPixelsY]
//   - [CaptureMTLDevice.NewCNNPoolingMaxWithKernelWidthKernelHeightStrideInPixelsXStrideInPixelsY]
//   - [CaptureMTLDevice.NewCNNSoftMax]
//   - [CaptureMTLDevice.NewCaptureDepthStencilStateAssociatedWithBaseDepthStencilState]
//   - [CaptureMTLDevice.NewCaptureFunctionAssociatedWithBaseFunctionCaptureLibrary]
//   - [CaptureMTLDevice.NewCaptureSamplerStateAssociatedWithBaseSamplerState]
//   - [CaptureMTLDevice.NewCommandAllocator]
//   - [CaptureMTLDevice.NewCommandAllocatorWithDescriptorError]
//   - [CaptureMTLDevice.NewCommandBuffer]
//   - [CaptureMTLDevice.NewCommandQueue]
//   - [CaptureMTLDevice.NewCommandQueueWithDescriptor]
//   - [CaptureMTLDevice.NewCommandQueueWithMaxCommandBufferCount]
//   - [CaptureMTLDevice.NewCompilerWithDescriptorError]
//   - [CaptureMTLDevice.NewComputePipelineStateWithDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewComputePipelineStateWithDescriptorError]
//   - [CaptureMTLDevice.NewComputePipelineStateWithDescriptorOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewComputePipelineStateWithDescriptorOptionsReflectionError]
//   - [CaptureMTLDevice.NewComputePipelineStateWithFunctionCompletionHandler]
//   - [CaptureMTLDevice.NewComputePipelineStateWithFunctionError]
//   - [CaptureMTLDevice.NewComputePipelineStateWithFunctionOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewComputePipelineStateWithFunctionOptionsReflectionError]
//   - [CaptureMTLDevice.NewComputePipelineStateWithImageFilterFunctionsSPIImageFilterFunctionInfoError]
//   - [CaptureMTLDevice.NewCounterSampleBufferWithDescriptorError]
//   - [CaptureMTLDevice.NewDagStringWithGraphs]
//   - [CaptureMTLDevice.NewDefaultLibrary]
//   - [CaptureMTLDevice.NewDefaultLibraryWithBundleError]
//   - [CaptureMTLDevice.NewDepthStencilStateWithDescriptor]
//   - [CaptureMTLDevice.NewDynamicLibraryComputeDescriptorError]
//   - [CaptureMTLDevice.NewDynamicLibraryError]
//   - [CaptureMTLDevice.NewDynamicLibraryFromURLError]
//   - [CaptureMTLDevice.NewDynamicLibraryWithDescriptorError]
//   - [CaptureMTLDevice.NewDynamicLibraryWithURLError]
//   - [CaptureMTLDevice.NewDynamicLibraryWithURLOptionsError]
//   - [CaptureMTLDevice.NewEvent]
//   - [CaptureMTLDevice.NewEventWithOptions]
//   - [CaptureMTLDevice.NewFence]
//   - [CaptureMTLDevice.NewFunctionHandleAssociatedWithBaseFunctionHandleCaptureFunction]
//   - [CaptureMTLDevice.NewFunctionWithGLCoreIRFunctionType]
//   - [CaptureMTLDevice.NewFunctionWithGLCoreIRInputsDescriptionFunctionType]
//   - [CaptureMTLDevice.NewFunctionWithGLESIRFunctionType]
//   - [CaptureMTLDevice.NewFunctionWithGLESIRInputsDescriptionFunctionType]
//   - [CaptureMTLDevice.NewFunctionWithGLIRFunctionType]
//   - [CaptureMTLDevice.NewFunctionWithGLIRInputsDescriptionFunctionType]
//   - [CaptureMTLDevice.NewGLDrawable]
//   - [CaptureMTLDevice.NewHeapWithDescriptor]
//   - [CaptureMTLDevice.NewIOCommandQueueWithDescriptorError]
//   - [CaptureMTLDevice.NewIOFileHandleWithURLCompressionMethodError]
//   - [CaptureMTLDevice.NewIOFileHandleWithURLError]
//   - [CaptureMTLDevice.NewIOHandleWithURLCompressionMethodError]
//   - [CaptureMTLDevice.NewIOHandleWithURLError]
//   - [CaptureMTLDevice.NewIndirectArgumentBufferLayoutWithStructType]
//   - [CaptureMTLDevice.NewIndirectArgumentEncoderWithArguments]
//   - [CaptureMTLDevice.NewIndirectArgumentEncoderWithLayout]
//   - [CaptureMTLDevice.NewIndirectCommandBufferWithDescriptorMaxCommandCountOptions]
//   - [CaptureMTLDevice.NewIndirectCommandBufferWithDescriptorMaxCountOptions]
//   - [CaptureMTLDevice.NewIndirectComputeCommandEncoderWithBuffer]
//   - [CaptureMTLDevice.NewIndirectRenderCommandEncoderWithBuffer]
//   - [CaptureMTLDevice.NewIntersectionFunctionTableWithDescriptor]
//   - [CaptureMTLDevice.NewLateEvalEvent]
//   - [CaptureMTLDevice.NewLibraryWithCIFiltersImageFilterFunctionInfoError]
//   - [CaptureMTLDevice.NewLibraryWithCIFiltersForComputePipelineImageFilterFunctionInfoError]
//   - [CaptureMTLDevice.NewLibraryWithDAGFunctionsError]
//   - [CaptureMTLDevice.NewLibraryWithDataError]
//   - [CaptureMTLDevice.NewLibraryWithDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewLibraryWithDescriptorError]
//   - [CaptureMTLDevice.NewLibraryWithDescriptorSPIError]
//   - [CaptureMTLDevice.NewLibraryWithFileError]
//   - [CaptureMTLDevice.NewLibraryWithImageFilterFunctionsSPIImageFilterFunctionInfoError]
//   - [CaptureMTLDevice.NewLibraryWithMPSGraphPackageURLNameError]
//   - [CaptureMTLDevice.NewLibraryWithSourceOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewLibraryWithSourceOptionsError]
//   - [CaptureMTLDevice.NewLibraryWithStitchedDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewLibraryWithStitchedDescriptorError]
//   - [CaptureMTLDevice.NewLibraryWithStitchedDescriptorSPIError]
//   - [CaptureMTLDevice.NewLibraryWithURLError]
//   - [CaptureMTLDevice.NewLogStateWithDescriptorError]
//   - [CaptureMTLDevice.NewMTL4CommandQueue]
//   - [CaptureMTLDevice.NewMTL4CommandQueueWithDescriptorError]
//   - [CaptureMTLDevice.NewMatrixFullyConnected]
//   - [CaptureMTLDevice.NewMatrixMultiplicationWithTransposeLeftTransposeRightResultRowsResultColumnsInteriorColumnsAlphaBeta]
//   - [CaptureMTLDevice.NewMatrixVectorMultiplicationWithTransposeRowsColumnsAlphaBeta]
//   - [CaptureMTLDevice.NewMotionEstimationPipelineWithDescriptor]
//   - [CaptureMTLDevice.NewNDArrayConvolution2DGradientWithDescriptor]
//   - [CaptureMTLDevice.NewNDArrayConvolution2DWithDescriptor]
//   - [CaptureMTLDevice.NewPerformanceStateAssertionError]
//   - [CaptureMTLDevice.NewPipelineDataSetSerializerWithDescriptor]
//   - [CaptureMTLDevice.NewPipelineLibraryWithFilePathError]
//   - [CaptureMTLDevice.NewPrecompiledComputePipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler]
//   - [CaptureMTLDevice.NewPrecompiledRenderPipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler]
//   - [CaptureMTLDevice.NewProfileWithExecutionSize]
//   - [CaptureMTLDevice.NewRasterizationRateMapWithDescriptor]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithDescriptorError]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithDescriptorOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithDescriptorOptionsReflectionError]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorError]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorOptionsReflectionError]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorError]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorOptionsCompletionHandler]
//   - [CaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorOptionsReflectionError]
//   - [CaptureMTLDevice.NewResidencySetWithDescriptorError]
//   - [CaptureMTLDevice.NewResourceGroupFromResourcesCount]
//   - [CaptureMTLDevice.NewSamplerStateWithDescriptor]
//   - [CaptureMTLDevice.NewSharedEvent]
//   - [CaptureMTLDevice.NewSharedEventWithHandle]
//   - [CaptureMTLDevice.NewSharedEventWithMachPort]
//   - [CaptureMTLDevice.NewSharedEventWithOptions]
//   - [CaptureMTLDevice.NewSharedTextureWithDescriptor]
//   - [CaptureMTLDevice.NewSharedTextureWithHandle]
//   - [CaptureMTLDevice.NewTensorWithDescriptorAttachmentsError]
//   - [CaptureMTLDevice.NewTensorWithDescriptorError]
//   - [CaptureMTLDevice.NewTextureLayoutWithDescriptorIsHeapOrBufferBacked]
//   - [CaptureMTLDevice.NewTextureViewPoolWithDescriptorError]
//   - [CaptureMTLDevice.NewTextureWithBytesNoCopyLengthDescriptorDeallocator]
//   - [CaptureMTLDevice.NewTextureWithDescriptor]
//   - [CaptureMTLDevice.NewTextureWithDescriptorIosurfacePlane]
//   - [CaptureMTLDevice.NewTextureWithDescriptorIosurfacePlaneSlice]
//   - [CaptureMTLDevice.NewTextureWithSurfaceBuffer]
//   - [CaptureMTLDevice.NewTileRenderPipelineDescriptorWithSerializedDataDeserializationContext]
//   - [CaptureMTLDevice.NewTiledTextureWithBytesNoCopyLengthDeallocatorDescriptorOffsetBytesPerRow]
//   - [CaptureMTLDevice.NewTiledTextureWithBytesNoCopyLengthDescriptorOffsetBytesPerRow]
//   - [CaptureMTLDevice.NewVisibleFunctionTableWithDescriptor]
//   - [CaptureMTLDevice.OriginalDefaultCompilerProcessesCount]
//   - [CaptureMTLDevice.OriginalObject]
//   - [CaptureMTLDevice.OriginalThreadsPerCompilerProcess]
//   - [CaptureMTLDevice.PeerCount]
//   - [CaptureMTLDevice.PeerGroupID]
//   - [CaptureMTLDevice.PeerIndex]
//   - [CaptureMTLDevice.ProductName]
//   - [CaptureMTLDevice.PurgeDeallocatedObjects]
//   - [CaptureMTLDevice.QueryTimestampFrequency]
//   - [CaptureMTLDevice.ReadWriteTextureSupport]
//   - [CaptureMTLDevice.RecommendedMaxWorkingSetSize]
//   - [CaptureMTLDevice.RegistryID]
//   - [CaptureMTLDevice.RenderFunctionCopyIndirectCommandBuffer]
//   - [CaptureMTLDevice.RenderPipelineCopyBuffer]
//   - [CaptureMTLDevice.RenderPipelineCopyIndirectCommandBuffer]
//   - [CaptureMTLDevice.RequiredLinearTextureBytesPerRowForDescriptor]
//   - [CaptureMTLDevice.RequiresBFloat16Emulation]
//   - [CaptureMTLDevice.RequiresLegacyCompilerProcessesCount]
//   - [CaptureMTLDevice.SetRequiresLegacyCompilerProcessesCount]
//   - [CaptureMTLDevice.RequiresRaytracingEmulation]
//   - [CaptureMTLDevice.ReserveGPUAddressRange]
//   - [CaptureMTLDevice.ReserveResourceIndicesForResourceTypeIndicesIndexCount]
//   - [CaptureMTLDevice.ResourcePatchingTypeForResourceType]
//   - [CaptureMTLDevice.SampleTimestampsGpuTimestamp]
//   - [CaptureMTLDevice.SamplerReductionModeSupport]
//   - [CaptureMTLDevice.SerializeTileRenderPipelineDescriptor]
//   - [CaptureMTLDevice.SetIndirectArgumentBufferDecodingData]
//   - [CaptureMTLDevice.SetRawBVHBuilderPtr]
//   - [CaptureMTLDevice.SetupMPSFunctionTable]
//   - [CaptureMTLDevice.ShaderDebugInfoCaching]
//   - [CaptureMTLDevice.SetShaderDebugInfoCaching]
//   - [CaptureMTLDevice.SharedMemorySize]
//   - [CaptureMTLDevice.SingleFPConfig]
//   - [CaptureMTLDevice.SizeOfCounterHeapEntry]
//   - [CaptureMTLDevice.SparsePageTables]
//   - [CaptureMTLDevice.SparseTexturesSupport]
//   - [CaptureMTLDevice.SparseTileSizeInBytes]
//   - [CaptureMTLDevice.SparseTileSizeInBytesForSparsePageSize]
//   - [CaptureMTLDevice.StartCollectingPipelineDescriptors]
//   - [CaptureMTLDevice.StartCollectingPipelineDescriptorsUsingPrefixForNames]
//   - [CaptureMTLDevice.StreamReference]
//   - [CaptureMTLDevice.SupportPriorityBand]
//   - [CaptureMTLDevice.SupportsCounterSampling]
//   - [CaptureMTLDevice.SupportsDynamicLibraries]
//   - [CaptureMTLDevice.SupportsFamily]
//   - [CaptureMTLDevice.SupportsFeatureSet]
//   - [CaptureMTLDevice.SupportsNonUniformThreadgroupSize]
//   - [CaptureMTLDevice.SupportsPrimitiveType]
//   - [CaptureMTLDevice.SupportsRasterizationRateMapWithLayerCount]
//   - [CaptureMTLDevice.SupportsSampleCount]
//   - [CaptureMTLDevice.SupportsTextureSampleCount]
//   - [CaptureMTLDevice.SupportsTextureWriteRoundingMode]
//   - [CaptureMTLDevice.SupportsVertexAmplificationCount]
//   - [CaptureMTLDevice.TargetDeviceArchitecture]
//   - [CaptureMTLDevice.TargetDeviceInfo]
//   - [CaptureMTLDevice.ThreadsPerCompilerProcess]
//   - [CaptureMTLDevice.Touch]
//   - [CaptureMTLDevice.TraceContext]
//   - [CaptureMTLDevice.TraceStream]
//   - [CaptureMTLDevice.UnloadShaderCaches]
//   - [CaptureMTLDevice.UnmapShaderSampleBuffer]
//   - [CaptureMTLDevice.ValidateDynamicLibraryStateError]
//   - [CaptureMTLDevice.ValidateDynamicLibraryDescriptorError]
//   - [CaptureMTLDevice.ValidateDynamicLibraryURLError]
//   - [CaptureMTLDevice.VendorName]
//   - [CaptureMTLDevice.WriteMeshShaderEmulatorDataStructureHeaderMeshShaderPSOScalingFactor]
//   - [CaptureMTLDevice.InitWithBaseObjectCaptureContext]
//   - [CaptureMTLDevice.IsASTCPixelFormatsSupported]
//   - [CaptureMTLDevice.IsBCTextureCompressionSupported]
//   - [CaptureMTLDevice.IsClampToHalfBorderSupported]
//   - [CaptureMTLDevice.IsCustomBorderColorSupported]
//   - [CaptureMTLDevice.IsFixedLinePointFillDepthGradientSupported]
//   - [CaptureMTLDevice.IsRGB10A2GammaSupported]
//   - [CaptureMTLDevice.IsRTZRoundingSupported]
//   - [CaptureMTLDevice.BarycentricCoordsSupported]
//   - [CaptureMTLDevice.DebugDescription]
//   - [CaptureMTLDevice.IsDepth24Stencil8PixelFormatSupported]
//   - [CaptureMTLDevice.Description]
//   - [CaptureMTLDevice.IsFloat32FilteringSupported]
//   - [CaptureMTLDevice.IsFramebufferReadSupported]
//   - [CaptureMTLDevice.GpuAssertionsEnabled]
//   - [CaptureMTLDevice.SetGPUAssertionsEnabled]
//   - [CaptureMTLDevice.Hash]
//   - [CaptureMTLDevice.IsHeadless]
//   - [CaptureMTLDevice.IsLargeMRTSupported]
//   - [CaptureMTLDevice.IsLowPower]
//   - [CaptureMTLDevice.IsMagicMipmapSupported]
//   - [CaptureMTLDevice.IsMsaa32bSupported]
//   - [CaptureMTLDevice.IsPlacementHeapSupported]
//   - [CaptureMTLDevice.ProgrammableSamplePositionsSupported]
//   - [CaptureMTLDevice.IsQuadDataSharingSupported]
//   - [CaptureMTLDevice.RasterOrderGroupsSupported]
//   - [CaptureMTLDevice.IsRemovable]
//   - [CaptureMTLDevice.Superclass]
//   - [CaptureMTLDevice.IsSystemDefaultDevice]
//   - [CaptureMTLDevice.WritableHeapsEnabled]
//   - [CaptureMTLDevice.SetWritableHeapsEnabled]
type CaptureMTLDevice struct {
	objectivec.Object
}

// CaptureMTLDeviceFromID constructs a [CaptureMTLDevice] from an objc.ID.
func CaptureMTLDeviceFromID(id objc.ID) CaptureMTLDevice {
	return CaptureMTLDevice{objectivec.Object{ID: id}}
}

// Ensure CaptureMTLDevice implements ICaptureMTLDevice.
var _ ICaptureMTLDevice = CaptureMTLDevice{}

// An interface definition for the [CaptureMTLDevice] class.
//
// # Methods
//
//   - [ICaptureMTLDevice.GPUBVHBuilder]
//   - [ICaptureMTLDevice._deviceWrapper]
//   - [ICaptureMTLDevice._initArgumentBufferPatchingTypes]
//   - [ICaptureMTLDevice._initDummyEncoder]
//   - [ICaptureMTLDevice._registerInterestNotification]
//   - [ICaptureMTLDevice._removeRequested]
//   - [ICaptureMTLDevice._setDeviceWrapper]
//   - [ICaptureMTLDevice._wasRemoved]
//   - [ICaptureMTLDevice.AcceleratorPort]
//   - [ICaptureMTLDevice.Architecture]
//   - [ICaptureMTLDevice.ArgumentBuffersSupport]
//   - [ICaptureMTLDevice.GetBaseObject]
//   - [ICaptureMTLDevice.BufferPinningEnabled]
//   - [ICaptureMTLDevice.BufferRobustnessSupport]
//   - [ICaptureMTLDevice.CaptureAllocatedObjects]
//   - [ICaptureMTLDevice.CaptureEventListener]
//   - [ICaptureMTLDevice.CaptureRaytracingEnabled]
//   - [ICaptureMTLDevice.CommandBufferErrorOptions]
//   - [ICaptureMTLDevice.SetCommandBufferErrorOptions]
//   - [ICaptureMTLDevice.CommandQueueLimit]
//   - [ICaptureMTLDevice.CompileVisibleFunctionWithDescriptorCompletionHandler]
//   - [ICaptureMTLDevice.CompileVisibleFunctionWithDescriptorDestinationBinaryArchiveError]
//   - [ICaptureMTLDevice.CompileVisibleFunctionWithDescriptorError]
//   - [ICaptureMTLDevice.CompilerPropagatesThreadPriority]
//   - [ICaptureMTLDevice.ComputeFunctionCopyIndirectCommandBuffer]
//   - [ICaptureMTLDevice.ComputePipelineCopyBuffer]
//   - [ICaptureMTLDevice.ComputePipelineCopyIndirectCommandBuffer]
//   - [ICaptureMTLDevice.CopyIOSurfaceSharedTextureProperties]
//   - [ICaptureMTLDevice.CounterSets]
//   - [ICaptureMTLDevice.CurrentAllocatedSize]
//   - [ICaptureMTLDevice.CurrentCommandQueueCount]
//   - [ICaptureMTLDevice.CurrentPerformanceState]
//   - [ICaptureMTLDevice.DeallocateResource]
//   - [ICaptureMTLDevice.DedicatedMemorySize]
//   - [ICaptureMTLDevice.DefaultCompilerProcessesCount]
//   - [ICaptureMTLDevice.DefaultTextureWriteRoundingMode]
//   - [ICaptureMTLDevice.DeserializeCompileTimeStatsAddToDictionary]
//   - [ICaptureMTLDevice.DeserializeInstanceAccelerationStructureWithFromBytesPrimitiveAccelerationStructuresWithDescriptor]
//   - [ICaptureMTLDevice.DeserializeInstanceAccelerationStructureFromBytesPrimitiveAccelerationStructuresWithDescriptor]
//   - [ICaptureMTLDevice.DeserializePrimitiveAccelerationStructureWithFromBytesWithDescriptor]
//   - [ICaptureMTLDevice.DeserializePrimitiveAccelerationStructureFromBytesWithDescriptor]
//   - [ICaptureMTLDevice.DeviceCreationFlags]
//   - [ICaptureMTLDevice.DeviceLinearReadOnlyTextureAlignmentBytes]
//   - [ICaptureMTLDevice.DeviceLinearTextureAlignmentBytes]
//   - [ICaptureMTLDevice.DeviceOrFeatureProfileSupportsFeatureSet]
//   - [ICaptureMTLDevice.DeviceSupportsFeatureSet]
//   - [ICaptureMTLDevice.DispatchGroup]
//   - [ICaptureMTLDevice.DoubleFPConfig]
//   - [ICaptureMTLDevice.Downloader]
//   - [ICaptureMTLDevice.DummyArgumentEncoder]
//   - [ICaptureMTLDevice.DummyEncodeComputePSOIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [ICaptureMTLDevice.DummyEncodeICBIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [ICaptureMTLDevice.DummyEncodeIntersectionFunctionTableIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [ICaptureMTLDevice.DummyEncodeMTL4ComputePSOIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [ICaptureMTLDevice.DummyEncodeMTL4RenderPSOIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [ICaptureMTLDevice.DummyEncodeRenderPSOIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [ICaptureMTLDevice.DummyEncodeRenderPSOIntoArgumentBufferForResourceIndexWithMeshDescriptor]
//   - [ICaptureMTLDevice.DummyEncodeSamplerIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [ICaptureMTLDevice.DummyEncodeTextureIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [ICaptureMTLDevice.DummyEncodeVisibleFunctionTableIntoArgumentBufferForResourceIndexWithDescriptor]
//   - [ICaptureMTLDevice.EndCollectingPipelineDescriptors]
//   - [ICaptureMTLDevice.FamilyName]
//   - [ICaptureMTLDevice.FeatureProfile]
//   - [ICaptureMTLDevice.FeatureQueries]
//   - [ICaptureMTLDevice.FunctionHandleWithBinaryFunction]
//   - [ICaptureMTLDevice.FunctionHandleWithFunction]
//   - [ICaptureMTLDevice.FunctionHandleWithFunctionResourceIndex]
//   - [ICaptureMTLDevice.GenericAddressSpaceDispatchInfo]
//   - [ICaptureMTLDevice.GetBVHBuilderLock]
//   - [ICaptureMTLDevice.GetDefaultSamplePositionsCount]
//   - [ICaptureMTLDevice.GetRawBVHBuilderPtr]
//   - [ICaptureMTLDevice.GetShaderCacheKeys]
//   - [ICaptureMTLDevice.GetSurfaceModeWidthHeightForId]
//   - [ICaptureMTLDevice.HalfFPConfig]
//   - [ICaptureMTLDevice.Harvester]
//   - [ICaptureMTLDevice.IndirectArgumentBufferCapabilities]
//   - [ICaptureMTLDevice.IndirectArgumentBufferDecodingData]
//   - [ICaptureMTLDevice.InvalidateHarvester]
//   - [ICaptureMTLDevice.IosurfaceReadOnlyTextureAlignmentBytes]
//   - [ICaptureMTLDevice.IosurfaceTextureAlignmentBytes]
//   - [ICaptureMTLDevice.IsVendorSliceCompatibleWithDeploymentTargetPlatformSdkVersionCompilerPluginVersion]
//   - [ICaptureMTLDevice.LatestSupportedGenericBVHVersion]
//   - [ICaptureMTLDevice.Limits]
//   - [ICaptureMTLDevice.LinearTextureAlignmentBytes]
//   - [ICaptureMTLDevice.LinearTextureArrayAlignmentBytes]
//   - [ICaptureMTLDevice.LinearTextureArrayAlignmentSlice]
//   - [ICaptureMTLDevice.LlvmVersion]
//   - [ICaptureMTLDevice.LoadDynamicLibrariesForComputeDescriptorError]
//   - [ICaptureMTLDevice.LoadDynamicLibrariesForComputeDescriptorOptionsError]
//   - [ICaptureMTLDevice.LoadDynamicLibrariesForFunctionInsertLibrariesError]
//   - [ICaptureMTLDevice.LoadDynamicLibrariesForFunctionInsertLibrariesOptionsError]
//   - [ICaptureMTLDevice.Location]
//   - [ICaptureMTLDevice.LocationNumber]
//   - [ICaptureMTLDevice.MapShaderSampleBufferWithBufferCapacitySize]
//   - [ICaptureMTLDevice.MaxAccelerationStructureLevels]
//   - [ICaptureMTLDevice.MaxAccelerationStructureTraversalDepth]
//   - [ICaptureMTLDevice.MaxArgumentBufferSamplerCount]
//   - [ICaptureMTLDevice.MaxBufferLength]
//   - [ICaptureMTLDevice.MaxColorAttachments]
//   - [ICaptureMTLDevice.MaxComputeAttributes]
//   - [ICaptureMTLDevice.MaxComputeBuffers]
//   - [ICaptureMTLDevice.MaxComputeInlineDataSize]
//   - [ICaptureMTLDevice.MaxComputeLocalMemorySizes]
//   - [ICaptureMTLDevice.MaxComputeSamplers]
//   - [ICaptureMTLDevice.MaxComputeTextures]
//   - [ICaptureMTLDevice.MaxComputeThreadgroupMemory]
//   - [ICaptureMTLDevice.MaxComputeThreadgroupMemoryAlignmentBytes]
//   - [ICaptureMTLDevice.MaxCustomSamplePositions]
//   - [ICaptureMTLDevice.MaxFenceInstances]
//   - [ICaptureMTLDevice.MaxFragmentBuffers]
//   - [ICaptureMTLDevice.MaxFragmentInlineDataSize]
//   - [ICaptureMTLDevice.MaxFragmentSamplers]
//   - [ICaptureMTLDevice.MaxFragmentTextures]
//   - [ICaptureMTLDevice.MaxFramebufferStorageBits]
//   - [ICaptureMTLDevice.MaxFunctionConstantIndices]
//   - [ICaptureMTLDevice.MaxIOCommandsInFlight]
//   - [ICaptureMTLDevice.MaxIndirectBuffers]
//   - [ICaptureMTLDevice.MaxIndirectSamplers]
//   - [ICaptureMTLDevice.MaxIndirectSamplersPerDevice]
//   - [ICaptureMTLDevice.MaxIndirectTextures]
//   - [ICaptureMTLDevice.MaxInterpolants]
//   - [ICaptureMTLDevice.MaxInterpolatedComponents]
//   - [ICaptureMTLDevice.MaxLineWidth]
//   - [ICaptureMTLDevice.MaxPointSize]
//   - [ICaptureMTLDevice.MaxPredicatedNestingDepth]
//   - [ICaptureMTLDevice.MaxRasterizationRateLayerCount]
//   - [ICaptureMTLDevice.MaxTessellationFactor]
//   - [ICaptureMTLDevice.MaxTextureBufferWidth]
//   - [ICaptureMTLDevice.MaxTextureDepth3D]
//   - [ICaptureMTLDevice.MaxTextureDimensionCube]
//   - [ICaptureMTLDevice.MaxTextureHeight2D]
//   - [ICaptureMTLDevice.MaxTextureHeight3D]
//   - [ICaptureMTLDevice.MaxTextureLayers]
//   - [ICaptureMTLDevice.MaxTextureWidth1D]
//   - [ICaptureMTLDevice.MaxTextureWidth2D]
//   - [ICaptureMTLDevice.MaxTextureWidth3D]
//   - [ICaptureMTLDevice.MaxThreadgroupMemoryLength]
//   - [ICaptureMTLDevice.MaxTileBuffers]
//   - [ICaptureMTLDevice.MaxTileInlineDataSize]
//   - [ICaptureMTLDevice.MaxTileSamplers]
//   - [ICaptureMTLDevice.MaxTileTextures]
//   - [ICaptureMTLDevice.MaxTotalComputeThreadsPerThreadgroup]
//   - [ICaptureMTLDevice.MaxTransferRate]
//   - [ICaptureMTLDevice.MaxVertexAmplificationCount]
//   - [ICaptureMTLDevice.MaxVertexAmplificationFactor]
//   - [ICaptureMTLDevice.MaxVertexAttributes]
//   - [ICaptureMTLDevice.MaxVertexBuffers]
//   - [ICaptureMTLDevice.MaxVertexInlineDataSize]
//   - [ICaptureMTLDevice.MaxVertexSamplers]
//   - [ICaptureMTLDevice.MaxVertexTextures]
//   - [ICaptureMTLDevice.MaxViewportCount]
//   - [ICaptureMTLDevice.MaxVisibilityQueryOffset]
//   - [ICaptureMTLDevice.MaximumCompilerProcessesCount]
//   - [ICaptureMTLDevice.MaximumComputeSubstreams]
//   - [ICaptureMTLDevice.MetalAssertionsEnabled]
//   - [ICaptureMTLDevice.SetMetalAssertionsEnabled]
//   - [ICaptureMTLDevice.MinBufferNoCopyAlignmentBytes]
//   - [ICaptureMTLDevice.MinConstantBufferAlignmentBytes]
//   - [ICaptureMTLDevice.MinLinearTextureAlignmentForPixelFormat]
//   - [ICaptureMTLDevice.MinLinearTextureBaseAddressAlignmentForDescriptor]
//   - [ICaptureMTLDevice.MinLinearTexturePitchAlignmentForDescriptorMustMatchExactly]
//   - [ICaptureMTLDevice.MinTilePixels]
//   - [ICaptureMTLDevice.MinimumLinearTextureAlignmentForPixelFormat]
//   - [ICaptureMTLDevice.MinimumTextureBufferAlignmentForPixelFormat]
//   - [ICaptureMTLDevice.MotionEstimatorCapabilities]
//   - [ICaptureMTLDevice.MtlTensorFromGpuResourceID]
//   - [ICaptureMTLDevice.Name]
//   - [ICaptureMTLDevice.NewAccelerationStructureWithBufferOffset]
//   - [ICaptureMTLDevice.NewAccelerationStructureWithBufferOffsetResourceIndex]
//   - [ICaptureMTLDevice.NewAccelerationStructureWithDescriptor]
//   - [ICaptureMTLDevice.NewAccelerationStructureWithSize]
//   - [ICaptureMTLDevice.NewAccelerationStructureWithSizeResourceIndex]
//   - [ICaptureMTLDevice.NewAccelerationStructureWithSizeWithDescriptor]
//   - [ICaptureMTLDevice.NewArchiveWithURLError]
//   - [ICaptureMTLDevice.NewArgumentEncoderWithArguments]
//   - [ICaptureMTLDevice.NewArgumentEncoderWithBufferBinding]
//   - [ICaptureMTLDevice.NewArgumentEncoderWithLayout]
//   - [ICaptureMTLDevice.NewArgumentTableWithDescriptorError]
//   - [ICaptureMTLDevice.NewBinaryArchiveWithDescriptorError]
//   - [ICaptureMTLDevice.NewBinaryLibraryWithOptionsUrlError]
//   - [ICaptureMTLDevice.NewBufferWithBytesLengthOptions]
//   - [ICaptureMTLDevice.NewBufferWithBytesLengthOptionsGpuAddress]
//   - [ICaptureMTLDevice.NewBufferWithBytesNoCopyLengthOptionsDeallocator]
//   - [ICaptureMTLDevice.NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator]
//   - [ICaptureMTLDevice.NewBufferWithDescriptor]
//   - [ICaptureMTLDevice.NewBufferWithIOSurface]
//   - [ICaptureMTLDevice.NewBufferWithLengthOptions]
//   - [ICaptureMTLDevice.NewBufferWithLengthOptionsGpuAddress]
//   - [ICaptureMTLDevice.NewBufferWithLengthOptionsPlacementSparsePageSize]
//   - [ICaptureMTLDevice.NewCNNConvolutionGradientWithDescriptorConvolutionData]
//   - [ICaptureMTLDevice.NewCNNConvolutionWithDescriptorConvolutionData]
//   - [ICaptureMTLDevice.NewCNNConvolutionWithDescriptorDataSourceFullyConnected]
//   - [ICaptureMTLDevice.NewCNNDilatedPoolingMaxWithKernelWidthKernelHeightStrideInPixelsXStrideInPixelsYDilationRateXDilationRateY]
//   - [ICaptureMTLDevice.NewCNNNeuronWithNeuronTypeNeuronParameterANeuronParameterBNeuronParameterC]
//   - [ICaptureMTLDevice.NewCNNNeuronWithNeuronTypeNeuronParameterAArrayCount]
//   - [ICaptureMTLDevice.NewCNNPoolingAverageWithKernelWidthKernelHeightStrideInPixelsXStrideInPixelsY]
//   - [ICaptureMTLDevice.NewCNNPoolingMaxWithKernelWidthKernelHeightStrideInPixelsXStrideInPixelsY]
//   - [ICaptureMTLDevice.NewCNNSoftMax]
//   - [ICaptureMTLDevice.NewCaptureDepthStencilStateAssociatedWithBaseDepthStencilState]
//   - [ICaptureMTLDevice.NewCaptureFunctionAssociatedWithBaseFunctionCaptureLibrary]
//   - [ICaptureMTLDevice.NewCaptureSamplerStateAssociatedWithBaseSamplerState]
//   - [ICaptureMTLDevice.NewCommandAllocator]
//   - [ICaptureMTLDevice.NewCommandAllocatorWithDescriptorError]
//   - [ICaptureMTLDevice.NewCommandBuffer]
//   - [ICaptureMTLDevice.NewCommandQueue]
//   - [ICaptureMTLDevice.NewCommandQueueWithDescriptor]
//   - [ICaptureMTLDevice.NewCommandQueueWithMaxCommandBufferCount]
//   - [ICaptureMTLDevice.NewCompilerWithDescriptorError]
//   - [ICaptureMTLDevice.NewComputePipelineStateWithDescriptorCompletionHandler]
//   - [ICaptureMTLDevice.NewComputePipelineStateWithDescriptorError]
//   - [ICaptureMTLDevice.NewComputePipelineStateWithDescriptorOptionsCompletionHandler]
//   - [ICaptureMTLDevice.NewComputePipelineStateWithDescriptorOptionsReflectionError]
//   - [ICaptureMTLDevice.NewComputePipelineStateWithFunctionCompletionHandler]
//   - [ICaptureMTLDevice.NewComputePipelineStateWithFunctionError]
//   - [ICaptureMTLDevice.NewComputePipelineStateWithFunctionOptionsCompletionHandler]
//   - [ICaptureMTLDevice.NewComputePipelineStateWithFunctionOptionsReflectionError]
//   - [ICaptureMTLDevice.NewComputePipelineStateWithImageFilterFunctionsSPIImageFilterFunctionInfoError]
//   - [ICaptureMTLDevice.NewCounterSampleBufferWithDescriptorError]
//   - [ICaptureMTLDevice.NewDagStringWithGraphs]
//   - [ICaptureMTLDevice.NewDefaultLibrary]
//   - [ICaptureMTLDevice.NewDefaultLibraryWithBundleError]
//   - [ICaptureMTLDevice.NewDepthStencilStateWithDescriptor]
//   - [ICaptureMTLDevice.NewDynamicLibraryComputeDescriptorError]
//   - [ICaptureMTLDevice.NewDynamicLibraryError]
//   - [ICaptureMTLDevice.NewDynamicLibraryFromURLError]
//   - [ICaptureMTLDevice.NewDynamicLibraryWithDescriptorError]
//   - [ICaptureMTLDevice.NewDynamicLibraryWithURLError]
//   - [ICaptureMTLDevice.NewDynamicLibraryWithURLOptionsError]
//   - [ICaptureMTLDevice.NewEvent]
//   - [ICaptureMTLDevice.NewEventWithOptions]
//   - [ICaptureMTLDevice.NewFence]
//   - [ICaptureMTLDevice.NewFunctionHandleAssociatedWithBaseFunctionHandleCaptureFunction]
//   - [ICaptureMTLDevice.NewFunctionWithGLCoreIRFunctionType]
//   - [ICaptureMTLDevice.NewFunctionWithGLCoreIRInputsDescriptionFunctionType]
//   - [ICaptureMTLDevice.NewFunctionWithGLESIRFunctionType]
//   - [ICaptureMTLDevice.NewFunctionWithGLESIRInputsDescriptionFunctionType]
//   - [ICaptureMTLDevice.NewFunctionWithGLIRFunctionType]
//   - [ICaptureMTLDevice.NewFunctionWithGLIRInputsDescriptionFunctionType]
//   - [ICaptureMTLDevice.NewGLDrawable]
//   - [ICaptureMTLDevice.NewHeapWithDescriptor]
//   - [ICaptureMTLDevice.NewIOCommandQueueWithDescriptorError]
//   - [ICaptureMTLDevice.NewIOFileHandleWithURLCompressionMethodError]
//   - [ICaptureMTLDevice.NewIOFileHandleWithURLError]
//   - [ICaptureMTLDevice.NewIOHandleWithURLCompressionMethodError]
//   - [ICaptureMTLDevice.NewIOHandleWithURLError]
//   - [ICaptureMTLDevice.NewIndirectArgumentBufferLayoutWithStructType]
//   - [ICaptureMTLDevice.NewIndirectArgumentEncoderWithArguments]
//   - [ICaptureMTLDevice.NewIndirectArgumentEncoderWithLayout]
//   - [ICaptureMTLDevice.NewIndirectCommandBufferWithDescriptorMaxCommandCountOptions]
//   - [ICaptureMTLDevice.NewIndirectCommandBufferWithDescriptorMaxCountOptions]
//   - [ICaptureMTLDevice.NewIndirectComputeCommandEncoderWithBuffer]
//   - [ICaptureMTLDevice.NewIndirectRenderCommandEncoderWithBuffer]
//   - [ICaptureMTLDevice.NewIntersectionFunctionTableWithDescriptor]
//   - [ICaptureMTLDevice.NewLateEvalEvent]
//   - [ICaptureMTLDevice.NewLibraryWithCIFiltersImageFilterFunctionInfoError]
//   - [ICaptureMTLDevice.NewLibraryWithCIFiltersForComputePipelineImageFilterFunctionInfoError]
//   - [ICaptureMTLDevice.NewLibraryWithDAGFunctionsError]
//   - [ICaptureMTLDevice.NewLibraryWithDataError]
//   - [ICaptureMTLDevice.NewLibraryWithDescriptorCompletionHandler]
//   - [ICaptureMTLDevice.NewLibraryWithDescriptorError]
//   - [ICaptureMTLDevice.NewLibraryWithDescriptorSPIError]
//   - [ICaptureMTLDevice.NewLibraryWithFileError]
//   - [ICaptureMTLDevice.NewLibraryWithImageFilterFunctionsSPIImageFilterFunctionInfoError]
//   - [ICaptureMTLDevice.NewLibraryWithMPSGraphPackageURLNameError]
//   - [ICaptureMTLDevice.NewLibraryWithSourceOptionsCompletionHandler]
//   - [ICaptureMTLDevice.NewLibraryWithSourceOptionsError]
//   - [ICaptureMTLDevice.NewLibraryWithStitchedDescriptorCompletionHandler]
//   - [ICaptureMTLDevice.NewLibraryWithStitchedDescriptorError]
//   - [ICaptureMTLDevice.NewLibraryWithStitchedDescriptorSPIError]
//   - [ICaptureMTLDevice.NewLibraryWithURLError]
//   - [ICaptureMTLDevice.NewLogStateWithDescriptorError]
//   - [ICaptureMTLDevice.NewMTL4CommandQueue]
//   - [ICaptureMTLDevice.NewMTL4CommandQueueWithDescriptorError]
//   - [ICaptureMTLDevice.NewMatrixFullyConnected]
//   - [ICaptureMTLDevice.NewMatrixMultiplicationWithTransposeLeftTransposeRightResultRowsResultColumnsInteriorColumnsAlphaBeta]
//   - [ICaptureMTLDevice.NewMatrixVectorMultiplicationWithTransposeRowsColumnsAlphaBeta]
//   - [ICaptureMTLDevice.NewMotionEstimationPipelineWithDescriptor]
//   - [ICaptureMTLDevice.NewNDArrayConvolution2DGradientWithDescriptor]
//   - [ICaptureMTLDevice.NewNDArrayConvolution2DWithDescriptor]
//   - [ICaptureMTLDevice.NewPerformanceStateAssertionError]
//   - [ICaptureMTLDevice.NewPipelineDataSetSerializerWithDescriptor]
//   - [ICaptureMTLDevice.NewPipelineLibraryWithFilePathError]
//   - [ICaptureMTLDevice.NewPrecompiledComputePipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler]
//   - [ICaptureMTLDevice.NewPrecompiledRenderPipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler]
//   - [ICaptureMTLDevice.NewProfileWithExecutionSize]
//   - [ICaptureMTLDevice.NewRasterizationRateMapWithDescriptor]
//   - [ICaptureMTLDevice.NewRenderPipelineStateWithDescriptorCompletionHandler]
//   - [ICaptureMTLDevice.NewRenderPipelineStateWithDescriptorError]
//   - [ICaptureMTLDevice.NewRenderPipelineStateWithDescriptorOptionsCompletionHandler]
//   - [ICaptureMTLDevice.NewRenderPipelineStateWithDescriptorOptionsReflectionError]
//   - [ICaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorCompletionHandler]
//   - [ICaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorError]
//   - [ICaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorOptionsCompletionHandler]
//   - [ICaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorOptionsReflectionError]
//   - [ICaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorCompletionHandler]
//   - [ICaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorError]
//   - [ICaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorOptionsCompletionHandler]
//   - [ICaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorOptionsReflectionError]
//   - [ICaptureMTLDevice.NewResidencySetWithDescriptorError]
//   - [ICaptureMTLDevice.NewResourceGroupFromResourcesCount]
//   - [ICaptureMTLDevice.NewSamplerStateWithDescriptor]
//   - [ICaptureMTLDevice.NewSharedEvent]
//   - [ICaptureMTLDevice.NewSharedEventWithHandle]
//   - [ICaptureMTLDevice.NewSharedEventWithMachPort]
//   - [ICaptureMTLDevice.NewSharedEventWithOptions]
//   - [ICaptureMTLDevice.NewSharedTextureWithDescriptor]
//   - [ICaptureMTLDevice.NewSharedTextureWithHandle]
//   - [ICaptureMTLDevice.NewTensorWithDescriptorAttachmentsError]
//   - [ICaptureMTLDevice.NewTensorWithDescriptorError]
//   - [ICaptureMTLDevice.NewTextureLayoutWithDescriptorIsHeapOrBufferBacked]
//   - [ICaptureMTLDevice.NewTextureViewPoolWithDescriptorError]
//   - [ICaptureMTLDevice.NewTextureWithBytesNoCopyLengthDescriptorDeallocator]
//   - [ICaptureMTLDevice.NewTextureWithDescriptor]
//   - [ICaptureMTLDevice.NewTextureWithDescriptorIosurfacePlane]
//   - [ICaptureMTLDevice.NewTextureWithDescriptorIosurfacePlaneSlice]
//   - [ICaptureMTLDevice.NewTextureWithSurfaceBuffer]
//   - [ICaptureMTLDevice.NewTileRenderPipelineDescriptorWithSerializedDataDeserializationContext]
//   - [ICaptureMTLDevice.NewTiledTextureWithBytesNoCopyLengthDeallocatorDescriptorOffsetBytesPerRow]
//   - [ICaptureMTLDevice.NewTiledTextureWithBytesNoCopyLengthDescriptorOffsetBytesPerRow]
//   - [ICaptureMTLDevice.NewVisibleFunctionTableWithDescriptor]
//   - [ICaptureMTLDevice.OriginalDefaultCompilerProcessesCount]
//   - [ICaptureMTLDevice.OriginalObject]
//   - [ICaptureMTLDevice.OriginalThreadsPerCompilerProcess]
//   - [ICaptureMTLDevice.PeerCount]
//   - [ICaptureMTLDevice.PeerGroupID]
//   - [ICaptureMTLDevice.PeerIndex]
//   - [ICaptureMTLDevice.ProductName]
//   - [ICaptureMTLDevice.PurgeDeallocatedObjects]
//   - [ICaptureMTLDevice.QueryTimestampFrequency]
//   - [ICaptureMTLDevice.ReadWriteTextureSupport]
//   - [ICaptureMTLDevice.RecommendedMaxWorkingSetSize]
//   - [ICaptureMTLDevice.RegistryID]
//   - [ICaptureMTLDevice.RenderFunctionCopyIndirectCommandBuffer]
//   - [ICaptureMTLDevice.RenderPipelineCopyBuffer]
//   - [ICaptureMTLDevice.RenderPipelineCopyIndirectCommandBuffer]
//   - [ICaptureMTLDevice.RequiredLinearTextureBytesPerRowForDescriptor]
//   - [ICaptureMTLDevice.RequiresBFloat16Emulation]
//   - [ICaptureMTLDevice.RequiresLegacyCompilerProcessesCount]
//   - [ICaptureMTLDevice.SetRequiresLegacyCompilerProcessesCount]
//   - [ICaptureMTLDevice.RequiresRaytracingEmulation]
//   - [ICaptureMTLDevice.ReserveGPUAddressRange]
//   - [ICaptureMTLDevice.ReserveResourceIndicesForResourceTypeIndicesIndexCount]
//   - [ICaptureMTLDevice.ResourcePatchingTypeForResourceType]
//   - [ICaptureMTLDevice.SampleTimestampsGpuTimestamp]
//   - [ICaptureMTLDevice.SamplerReductionModeSupport]
//   - [ICaptureMTLDevice.SerializeTileRenderPipelineDescriptor]
//   - [ICaptureMTLDevice.SetIndirectArgumentBufferDecodingData]
//   - [ICaptureMTLDevice.SetRawBVHBuilderPtr]
//   - [ICaptureMTLDevice.SetupMPSFunctionTable]
//   - [ICaptureMTLDevice.ShaderDebugInfoCaching]
//   - [ICaptureMTLDevice.SetShaderDebugInfoCaching]
//   - [ICaptureMTLDevice.SharedMemorySize]
//   - [ICaptureMTLDevice.SingleFPConfig]
//   - [ICaptureMTLDevice.SizeOfCounterHeapEntry]
//   - [ICaptureMTLDevice.SparsePageTables]
//   - [ICaptureMTLDevice.SparseTexturesSupport]
//   - [ICaptureMTLDevice.SparseTileSizeInBytes]
//   - [ICaptureMTLDevice.SparseTileSizeInBytesForSparsePageSize]
//   - [ICaptureMTLDevice.StartCollectingPipelineDescriptors]
//   - [ICaptureMTLDevice.StartCollectingPipelineDescriptorsUsingPrefixForNames]
//   - [ICaptureMTLDevice.StreamReference]
//   - [ICaptureMTLDevice.SupportPriorityBand]
//   - [ICaptureMTLDevice.SupportsCounterSampling]
//   - [ICaptureMTLDevice.SupportsDynamicLibraries]
//   - [ICaptureMTLDevice.SupportsFamily]
//   - [ICaptureMTLDevice.SupportsFeatureSet]
//   - [ICaptureMTLDevice.SupportsNonUniformThreadgroupSize]
//   - [ICaptureMTLDevice.SupportsPrimitiveType]
//   - [ICaptureMTLDevice.SupportsRasterizationRateMapWithLayerCount]
//   - [ICaptureMTLDevice.SupportsSampleCount]
//   - [ICaptureMTLDevice.SupportsTextureSampleCount]
//   - [ICaptureMTLDevice.SupportsTextureWriteRoundingMode]
//   - [ICaptureMTLDevice.SupportsVertexAmplificationCount]
//   - [ICaptureMTLDevice.TargetDeviceArchitecture]
//   - [ICaptureMTLDevice.TargetDeviceInfo]
//   - [ICaptureMTLDevice.ThreadsPerCompilerProcess]
//   - [ICaptureMTLDevice.Touch]
//   - [ICaptureMTLDevice.TraceContext]
//   - [ICaptureMTLDevice.TraceStream]
//   - [ICaptureMTLDevice.UnloadShaderCaches]
//   - [ICaptureMTLDevice.UnmapShaderSampleBuffer]
//   - [ICaptureMTLDevice.ValidateDynamicLibraryStateError]
//   - [ICaptureMTLDevice.ValidateDynamicLibraryDescriptorError]
//   - [ICaptureMTLDevice.ValidateDynamicLibraryURLError]
//   - [ICaptureMTLDevice.VendorName]
//   - [ICaptureMTLDevice.WriteMeshShaderEmulatorDataStructureHeaderMeshShaderPSOScalingFactor]
//   - [ICaptureMTLDevice.InitWithBaseObjectCaptureContext]
//   - [ICaptureMTLDevice.IsASTCPixelFormatsSupported]
//   - [ICaptureMTLDevice.IsBCTextureCompressionSupported]
//   - [ICaptureMTLDevice.IsClampToHalfBorderSupported]
//   - [ICaptureMTLDevice.IsCustomBorderColorSupported]
//   - [ICaptureMTLDevice.IsFixedLinePointFillDepthGradientSupported]
//   - [ICaptureMTLDevice.IsRGB10A2GammaSupported]
//   - [ICaptureMTLDevice.IsRTZRoundingSupported]
//   - [ICaptureMTLDevice.BarycentricCoordsSupported]
//   - [ICaptureMTLDevice.DebugDescription]
//   - [ICaptureMTLDevice.IsDepth24Stencil8PixelFormatSupported]
//   - [ICaptureMTLDevice.Description]
//   - [ICaptureMTLDevice.IsFloat32FilteringSupported]
//   - [ICaptureMTLDevice.IsFramebufferReadSupported]
//   - [ICaptureMTLDevice.GpuAssertionsEnabled]
//   - [ICaptureMTLDevice.SetGPUAssertionsEnabled]
//   - [ICaptureMTLDevice.Hash]
//   - [ICaptureMTLDevice.IsHeadless]
//   - [ICaptureMTLDevice.IsLargeMRTSupported]
//   - [ICaptureMTLDevice.IsLowPower]
//   - [ICaptureMTLDevice.IsMagicMipmapSupported]
//   - [ICaptureMTLDevice.IsMsaa32bSupported]
//   - [ICaptureMTLDevice.IsPlacementHeapSupported]
//   - [ICaptureMTLDevice.ProgrammableSamplePositionsSupported]
//   - [ICaptureMTLDevice.IsQuadDataSharingSupported]
//   - [ICaptureMTLDevice.RasterOrderGroupsSupported]
//   - [ICaptureMTLDevice.IsRemovable]
//   - [ICaptureMTLDevice.Superclass]
//   - [ICaptureMTLDevice.IsSystemDefaultDevice]
//   - [ICaptureMTLDevice.WritableHeapsEnabled]
//   - [ICaptureMTLDevice.SetWritableHeapsEnabled]
type ICaptureMTLDevice interface {
	objectivec.IObject

	// Topic: Methods

	GPUBVHBuilder() unsafe.Pointer
	_deviceWrapper() objectivec.IObject
	_initArgumentBufferPatchingTypes()
	_initDummyEncoder()
	_registerInterestNotification() bool
	_removeRequested()
	_setDeviceWrapper(wrapper objectivec.IObject)
	_wasRemoved()
	AcceleratorPort() uint32
	Architecture() metal.MTLArchitecture
	ArgumentBuffersSupport() uint64
	GetBaseObject() unsafe.Pointer
	BufferPinningEnabled() bool
	BufferRobustnessSupport() uint64
	CaptureAllocatedObjects() foundation.INSArray
	CaptureEventListener() metal.MTLSharedEventListener
	CaptureRaytracingEnabled() bool
	CommandBufferErrorOptions() uint64
	SetCommandBufferErrorOptions(value uint64)
	CommandQueueLimit() uint64
	CompileVisibleFunctionWithDescriptorCompletionHandler(function objectivec.IObject, descriptor objectivec.IObject, handler ErrorHandler)
	CompileVisibleFunctionWithDescriptorDestinationBinaryArchiveError(function objectivec.IObject, descriptor objectivec.IObject, archive objectivec.IObject) error
	CompileVisibleFunctionWithDescriptorError(function objectivec.IObject, descriptor objectivec.IObject) error
	CompilerPropagatesThreadPriority(priority bool)
	ComputeFunctionCopyIndirectCommandBuffer() unsafe.Pointer
	ComputePipelineCopyBuffer() unsafe.Pointer
	ComputePipelineCopyIndirectCommandBuffer() unsafe.Pointer
	CopyIOSurfaceSharedTextureProperties(properties objectivec.IObject) objectivec.IObject
	CounterSets() foundation.INSArray
	CurrentAllocatedSize() uint64
	CurrentCommandQueueCount() uint64
	CurrentPerformanceState() int64
	DeallocateResource(resource objectivec.IObject)
	DedicatedMemorySize() uint64
	DefaultCompilerProcessesCount() int32
	DefaultTextureWriteRoundingMode() int64
	DeserializeCompileTimeStatsAddToDictionary(stats objectivec.IObject, dictionary objectivec.IObject)
	DeserializeInstanceAccelerationStructureWithFromBytesPrimitiveAccelerationStructuresWithDescriptor(structure objectivec.IObject, bytes unsafe.Pointer, structures objectivec.IObject, descriptor objectivec.IObject)
	DeserializeInstanceAccelerationStructureFromBytesPrimitiveAccelerationStructuresWithDescriptor(bytes unsafe.Pointer, structures objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	DeserializePrimitiveAccelerationStructureWithFromBytesWithDescriptor(structure objectivec.IObject, bytes unsafe.Pointer, descriptor objectivec.IObject)
	DeserializePrimitiveAccelerationStructureFromBytesWithDescriptor(bytes unsafe.Pointer, descriptor objectivec.IObject) objectivec.IObject
	DeviceCreationFlags() uint64
	DeviceLinearReadOnlyTextureAlignmentBytes() uint64
	DeviceLinearTextureAlignmentBytes() uint64
	DeviceOrFeatureProfileSupportsFeatureSet(set uint64) bool
	DeviceSupportsFeatureSet(set uint64) bool
	DispatchGroup() objectivec.Object
	DoubleFPConfig() uint64
	Downloader() IGTResourceDownloader
	DummyArgumentEncoder() objectivec.IObject
	DummyEncodeComputePSOIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	DummyEncodeICBIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	DummyEncodeIntersectionFunctionTableIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	DummyEncodeMTL4ComputePSOIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	DummyEncodeMTL4RenderPSOIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	DummyEncodeRenderPSOIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	DummyEncodeRenderPSOIntoArgumentBufferForResourceIndexWithMeshDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	DummyEncodeSamplerIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	DummyEncodeTextureIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	DummyEncodeVisibleFunctionTableIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject
	EndCollectingPipelineDescriptors() objectivec.IObject
	FamilyName() objectivec.IObject
	FeatureProfile() uint64
	FeatureQueries() unsafe.Pointer
	FunctionHandleWithBinaryFunction(function objectivec.IObject) objectivec.IObject
	FunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject
	FunctionHandleWithFunctionResourceIndex(function objectivec.IObject, index uint64) objectivec.IObject
	GenericAddressSpaceDispatchInfo() unsafe.Pointer
	GetBVHBuilderLock() *OSUnfairLockS
	GetDefaultSamplePositionsCount(positions unsafe.Pointer, count uint64)
	GetRawBVHBuilderPtr() objectivec.IObject
	GetShaderCacheKeys() unsafe.Pointer
	GetSurfaceModeWidthHeightForId(mode *uint64, width *uint32, height *uint32, id uint32) int32
	HalfFPConfig() uint64
	Harvester() GTResourceHarvesterRef
	IndirectArgumentBufferCapabilities() IndirectArgumentBufferCapabilities
	IndirectArgumentBufferDecodingData() objectivec.IObject
	InvalidateHarvester()
	IosurfaceReadOnlyTextureAlignmentBytes() uint64
	IosurfaceTextureAlignmentBytes() uint64
	IsVendorSliceCompatibleWithDeploymentTargetPlatformSdkVersionCompilerPluginVersion(target uint32, platform uint32, version uint32, version2 uint32) bool
	LatestSupportedGenericBVHVersion() uint64
	Limits() objectivec.IObject
	LinearTextureAlignmentBytes() uint64
	LinearTextureArrayAlignmentBytes() uint64
	LinearTextureArrayAlignmentSlice() uint64
	LlvmVersion() int32
	LoadDynamicLibrariesForComputeDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	LoadDynamicLibrariesForComputeDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (objectivec.IObject, error)
	LoadDynamicLibrariesForFunctionInsertLibrariesError(function objectivec.IObject, libraries objectivec.IObject) (objectivec.IObject, error)
	LoadDynamicLibrariesForFunctionInsertLibrariesOptionsError(function objectivec.IObject, libraries objectivec.IObject, options uint64) (objectivec.IObject, error)
	Location() uint64
	LocationNumber() uint64
	MapShaderSampleBufferWithBufferCapacitySize(buffer unsafe.Pointer, capacity uint64, size uint64) bool
	MaxAccelerationStructureLevels() uint64
	MaxAccelerationStructureTraversalDepth() uint64
	MaxArgumentBufferSamplerCount() uint64
	MaxBufferLength() uint64
	MaxColorAttachments() uint64
	MaxComputeAttributes() uint64
	MaxComputeBuffers() uint64
	MaxComputeInlineDataSize() uint64
	MaxComputeLocalMemorySizes() uint64
	MaxComputeSamplers() uint64
	MaxComputeTextures() uint64
	MaxComputeThreadgroupMemory() uint64
	MaxComputeThreadgroupMemoryAlignmentBytes() uint64
	MaxCustomSamplePositions() uint64
	MaxFenceInstances() uint64
	MaxFragmentBuffers() uint64
	MaxFragmentInlineDataSize() uint64
	MaxFragmentSamplers() uint64
	MaxFragmentTextures() uint64
	MaxFramebufferStorageBits() uint64
	MaxFunctionConstantIndices() uint64
	MaxIOCommandsInFlight() uint64
	MaxIndirectBuffers() uint64
	MaxIndirectSamplers() uint64
	MaxIndirectSamplersPerDevice() uint64
	MaxIndirectTextures() uint64
	MaxInterpolants() uint64
	MaxInterpolatedComponents() uint64
	MaxLineWidth() float32
	MaxPointSize() float32
	MaxPredicatedNestingDepth() uint64
	MaxRasterizationRateLayerCount() uint64
	MaxTessellationFactor() uint64
	MaxTextureBufferWidth() uint64
	MaxTextureDepth3D() uint64
	MaxTextureDimensionCube() uint64
	MaxTextureHeight2D() uint64
	MaxTextureHeight3D() uint64
	MaxTextureLayers() uint64
	MaxTextureWidth1D() uint64
	MaxTextureWidth2D() uint64
	MaxTextureWidth3D() uint64
	MaxThreadgroupMemoryLength() uint64
	MaxTileBuffers() uint64
	MaxTileInlineDataSize() uint64
	MaxTileSamplers() uint64
	MaxTileTextures() uint64
	MaxTotalComputeThreadsPerThreadgroup() uint64
	MaxTransferRate() uint64
	MaxVertexAmplificationCount() uint64
	MaxVertexAmplificationFactor() uint64
	MaxVertexAttributes() uint64
	MaxVertexBuffers() uint64
	MaxVertexInlineDataSize() uint64
	MaxVertexSamplers() uint64
	MaxVertexTextures() uint64
	MaxViewportCount() uint64
	MaxVisibilityQueryOffset() uint64
	MaximumCompilerProcessesCount() int32
	MaximumComputeSubstreams() uint32
	MetalAssertionsEnabled() bool
	SetMetalAssertionsEnabled(value bool)
	MinBufferNoCopyAlignmentBytes() uint64
	MinConstantBufferAlignmentBytes() uint64
	MinLinearTextureAlignmentForPixelFormat(format uint64) uint64
	MinLinearTextureBaseAddressAlignmentForDescriptor(descriptor objectivec.IObject) uint64
	MinLinearTexturePitchAlignmentForDescriptorMustMatchExactly(descriptor objectivec.IObject, exactly *uint64) uint64
	MinTilePixels() uint64
	MinimumLinearTextureAlignmentForPixelFormat(format uint64) uint64
	MinimumTextureBufferAlignmentForPixelFormat(format uint64) uint64
	MotionEstimatorCapabilities() objectivec.IObject
	MtlTensorFromGpuResourceID(id metal.MTLResourceID) objectivec.IObject
	Name() string
	NewAccelerationStructureWithBufferOffset(buffer objectivec.IObject, offset uint64) objectivec.IObject
	NewAccelerationStructureWithBufferOffsetResourceIndex(buffer objectivec.IObject, offset uint64, index uint64) objectivec.IObject
	NewAccelerationStructureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewAccelerationStructureWithSize(size uint64) objectivec.IObject
	NewAccelerationStructureWithSizeResourceIndex(size uint64, index uint64) objectivec.IObject
	NewAccelerationStructureWithSizeWithDescriptor(size uint64, descriptor objectivec.IObject) objectivec.IObject
	NewArchiveWithURLError(url foundation.NSURL) (objectivec.IObject, error)
	NewArgumentEncoderWithArguments(arguments objectivec.IObject) objectivec.IObject
	NewArgumentEncoderWithBufferBinding(binding objectivec.IObject) objectivec.IObject
	NewArgumentEncoderWithLayout(layout objectivec.IObject) objectivec.IObject
	NewArgumentTableWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewBinaryArchiveWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewBinaryLibraryWithOptionsUrlError(options uint64, url foundation.NSURL) (objectivec.IObject, error)
	NewBufferWithBytesLengthOptions(bytes []byte, options uint64) objectivec.IObject
	NewBufferWithBytesLengthOptionsGpuAddress(bytes []byte, options uint64, address uint64) objectivec.IObject
	NewBufferWithBytesNoCopyLengthOptionsDeallocator(copy_ unsafe.Pointer, length uint64, options uint64, deallocator VoidHandler) objectivec.IObject
	NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator(copy_ unsafe.Pointer, length uint64, options uint64, address uint64, deallocator VoidHandler) objectivec.IObject
	NewBufferWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewBufferWithIOSurface(iOSurface iosurface.IOSurfaceRef) objectivec.IObject
	NewBufferWithLengthOptions(length uint64, options uint64) objectivec.IObject
	NewBufferWithLengthOptionsGpuAddress(length uint64, options uint64, address uint64) objectivec.IObject
	NewBufferWithLengthOptionsPlacementSparsePageSize(length uint64, options uint64, size int64) objectivec.IObject
	NewCNNConvolutionGradientWithDescriptorConvolutionData(descriptor objectivec.IObject, data *MPSPluginCNNConvolutionData) objectivec.IObject
	NewCNNConvolutionWithDescriptorConvolutionData(descriptor objectivec.IObject, data *MPSPluginCNNConvolutionData) objectivec.IObject
	NewCNNConvolutionWithDescriptorDataSourceFullyConnected(descriptor objectivec.IObject, source *MPSPluginCNNConvolutionData, connected bool) objectivec.IObject
	NewCNNDilatedPoolingMaxWithKernelWidthKernelHeightStrideInPixelsXStrideInPixelsYDilationRateXDilationRateY(width uint64, height uint64, x uint64, y uint64, x2 uint64, y2 uint64) objectivec.IObject
	NewCNNNeuronWithNeuronTypeNeuronParameterANeuronParameterBNeuronParameterC(type_ int32, a float32, b float32, c float32) objectivec.IObject
	NewCNNNeuronWithNeuronTypeNeuronParameterAArrayCount(type_ int32, aArray []float32, count uint64) objectivec.IObject
	NewCNNPoolingAverageWithKernelWidthKernelHeightStrideInPixelsXStrideInPixelsY(width uint64, height uint64, x uint64, y uint64) objectivec.IObject
	NewCNNPoolingMaxWithKernelWidthKernelHeightStrideInPixelsXStrideInPixelsY(width uint64, height uint64, x uint64, y uint64) objectivec.IObject
	NewCNNSoftMax() objectivec.IObject
	NewCaptureDepthStencilStateAssociatedWithBaseDepthStencilState(state *objc.ID, state2 objectivec.IObject) bool
	NewCaptureFunctionAssociatedWithBaseFunctionCaptureLibrary(function *objc.ID, function2 objectivec.IObject, library objectivec.IObject) bool
	NewCaptureSamplerStateAssociatedWithBaseSamplerState(state *objc.ID, state2 objectivec.IObject) bool
	NewCommandAllocator() objectivec.IObject
	NewCommandAllocatorWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewCommandBuffer() objectivec.IObject
	NewCommandQueue() objectivec.IObject
	NewCommandQueueWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewCommandQueueWithMaxCommandBufferCount(count uint64) objectivec.IObject
	NewCompilerWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewComputePipelineStateWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler)
	NewComputePipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewComputePipelineStateWithDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler ErrorHandler)
	NewComputePipelineStateWithDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error)
	NewComputePipelineStateWithFunctionCompletionHandler(function objectivec.IObject, handler ErrorHandler)
	NewComputePipelineStateWithFunctionError(function objectivec.IObject) (objectivec.IObject, error)
	NewComputePipelineStateWithFunctionOptionsCompletionHandler(function objectivec.IObject, options uint64, handler ErrorHandler)
	NewComputePipelineStateWithFunctionOptionsReflectionError(function objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error)
	NewComputePipelineStateWithImageFilterFunctionsSPIImageFilterFunctionInfoError(spi objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error)
	NewCounterSampleBufferWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewDagStringWithGraphs(graphs objectivec.IObject) objectivec.IObject
	NewDefaultLibrary() objectivec.IObject
	NewDefaultLibraryWithBundleError(bundle objectivec.IObject) (objectivec.IObject, error)
	NewDepthStencilStateWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewDynamicLibraryComputeDescriptorError(library objectivec.IObject, descriptor objectivec.IObject) (objectivec.IObject, error)
	NewDynamicLibraryError(library objectivec.IObject) (objectivec.IObject, error)
	NewDynamicLibraryFromURLError(url foundation.NSURL) (objectivec.IObject, error)
	NewDynamicLibraryWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewDynamicLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error)
	NewDynamicLibraryWithURLOptionsError(url foundation.NSURL, options uint64) (objectivec.IObject, error)
	NewEvent() objectivec.IObject
	NewEventWithOptions(options int64) objectivec.IObject
	NewFence() objectivec.IObject
	NewFunctionHandleAssociatedWithBaseFunctionHandleCaptureFunction(handle *objc.ID, handle2 objectivec.IObject, function objectivec.IObject) bool
	NewFunctionWithGLCoreIRFunctionType(ir unsafe.Pointer, type_ uint64) objectivec.IObject
	NewFunctionWithGLCoreIRInputsDescriptionFunctionType(ir unsafe.Pointer, description objectivec.IObject, type_ uint64) objectivec.IObject
	NewFunctionWithGLESIRFunctionType(glesir unsafe.Pointer, type_ uint64) objectivec.IObject
	NewFunctionWithGLESIRInputsDescriptionFunctionType(glesir unsafe.Pointer, description objectivec.IObject, type_ uint64) objectivec.IObject
	NewFunctionWithGLIRFunctionType(glir unsafe.Pointer, type_ uint64) objectivec.IObject
	NewFunctionWithGLIRInputsDescriptionFunctionType(glir unsafe.Pointer, description objectivec.IObject, type_ uint64) objectivec.IObject
	NewGLDrawable() objectivec.IObject
	NewHeapWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewIOCommandQueueWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewIOFileHandleWithURLCompressionMethodError(url foundation.NSURL, method int64) (objectivec.IObject, error)
	NewIOFileHandleWithURLError(url foundation.NSURL) (objectivec.IObject, error)
	NewIOHandleWithURLCompressionMethodError(url foundation.NSURL, method int64) (objectivec.IObject, error)
	NewIOHandleWithURLError(url foundation.NSURL) (objectivec.IObject, error)
	NewIndirectArgumentBufferLayoutWithStructType(type_ objectivec.IObject) objectivec.IObject
	NewIndirectArgumentEncoderWithArguments(arguments objectivec.IObject) objectivec.IObject
	NewIndirectArgumentEncoderWithLayout(layout objectivec.IObject) objectivec.IObject
	NewIndirectCommandBufferWithDescriptorMaxCommandCountOptions(descriptor objectivec.IObject, count uint64, options uint64) objectivec.IObject
	NewIndirectCommandBufferWithDescriptorMaxCountOptions(descriptor objectivec.IObject, count uint64, options uint64) objectivec.IObject
	NewIndirectComputeCommandEncoderWithBuffer(buffer objectivec.IObject) objectivec.IObject
	NewIndirectRenderCommandEncoderWithBuffer(buffer objectivec.IObject) objectivec.IObject
	NewIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewLateEvalEvent() objectivec.IObject
	NewLibraryWithCIFiltersImageFilterFunctionInfoError(cIFilters objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error)
	NewLibraryWithCIFiltersForComputePipelineImageFilterFunctionInfoError(pipeline objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error)
	NewLibraryWithDAGFunctionsError(dag objectivec.IObject, functions objectivec.IObject) (objectivec.IObject, error)
	NewLibraryWithDataError(data objectivec.IObject) (objectivec.IObject, error)
	NewLibraryWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler)
	NewLibraryWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewLibraryWithDescriptorSPIError(spi objectivec.IObject) (objectivec.IObject, error)
	NewLibraryWithFileError(file objectivec.IObject) (objectivec.IObject, error)
	NewLibraryWithImageFilterFunctionsSPIImageFilterFunctionInfoError(spi objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error)
	NewLibraryWithMPSGraphPackageURLNameError(url foundation.NSURL, name objectivec.IObject) (objectivec.IObject, error)
	NewLibraryWithSourceOptionsCompletionHandler(source objectivec.IObject, options objectivec.IObject, handler ErrorHandler)
	NewLibraryWithSourceOptionsError(source objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	NewLibraryWithStitchedDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler)
	NewLibraryWithStitchedDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewLibraryWithStitchedDescriptorSPIError(spi objectivec.IObject) (objectivec.IObject, error)
	NewLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error)
	NewLogStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewMTL4CommandQueue() objectivec.IObject
	NewMTL4CommandQueueWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewMatrixFullyConnected() objectivec.IObject
	NewMatrixMultiplicationWithTransposeLeftTransposeRightResultRowsResultColumnsInteriorColumnsAlphaBeta(left bool, right bool, rows uint64, columns uint64, columns2 uint64, alpha float64, beta float64) objectivec.IObject
	NewMatrixVectorMultiplicationWithTransposeRowsColumnsAlphaBeta(transpose bool, rows uint64, columns uint64, alpha float64, beta float64) objectivec.IObject
	NewMotionEstimationPipelineWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewNDArrayConvolution2DGradientWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewNDArrayConvolution2DWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewPerformanceStateAssertionError(assertion int64) (objectivec.IObject, error)
	NewPipelineDataSetSerializerWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewPipelineLibraryWithFilePathError(path objectivec.IObject) (objectivec.IObject, error)
	NewPrecompiledComputePipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler(descriptor objectivec.IObject, options uint64, cache objectivec.IObject, handler ErrorHandler)
	NewPrecompiledRenderPipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler(descriptor objectivec.IObject, options uint64, cache objectivec.IObject, handler ErrorHandler)
	NewProfileWithExecutionSize(size uint64) objectivec.IObject
	NewRasterizationRateMapWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewRenderPipelineStateWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler)
	NewRenderPipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewRenderPipelineStateWithDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler ErrorHandler)
	NewRenderPipelineStateWithDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error)
	NewRenderPipelineStateWithMeshDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler)
	NewRenderPipelineStateWithMeshDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewRenderPipelineStateWithMeshDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler ErrorHandler)
	NewRenderPipelineStateWithMeshDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error)
	NewRenderPipelineStateWithTileDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler)
	NewRenderPipelineStateWithTileDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewRenderPipelineStateWithTileDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler ErrorHandler)
	NewRenderPipelineStateWithTileDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error)
	NewResidencySetWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewResourceGroupFromResourcesCount(resources []objectivec.IObject, count uint64) objectivec.IObject
	NewSamplerStateWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewSharedEvent() objectivec.IObject
	NewSharedEventWithHandle(handle objectivec.IObject) objectivec.IObject
	NewSharedEventWithMachPort(port uint32) objectivec.IObject
	NewSharedEventWithOptions(options int64) objectivec.IObject
	NewSharedTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewSharedTextureWithHandle(handle objectivec.IObject) objectivec.IObject
	NewTensorWithDescriptorAttachmentsError(descriptor objectivec.IObject, attachments objectivec.IObject) (objectivec.IObject, error)
	NewTensorWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewTextureLayoutWithDescriptorIsHeapOrBufferBacked(descriptor objectivec.IObject, backed bool) objectivec.IObject
	NewTextureViewPoolWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	NewTextureWithBytesNoCopyLengthDescriptorDeallocator(copy_ unsafe.Pointer, length uint64, descriptor objectivec.IObject, deallocator VoidHandler) objectivec.IObject
	NewTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	NewTextureWithDescriptorIosurfacePlane(descriptor objectivec.IObject, iosurface iosurface.IOSurfaceRef, plane uint64) objectivec.IObject
	NewTextureWithDescriptorIosurfacePlaneSlice(descriptor objectivec.IObject, iosurface iosurface.IOSurfaceRef, plane uint64, slice uint64) objectivec.IObject
	NewTextureWithSurfaceBuffer(surface uint64, buffer uint64) objectivec.IObject
	NewTileRenderPipelineDescriptorWithSerializedDataDeserializationContext(data objectivec.IObject, context objectivec.IObject) objectivec.IObject
	NewTiledTextureWithBytesNoCopyLengthDeallocatorDescriptorOffsetBytesPerRow(copy_ unsafe.Pointer, length uint64, deallocator VoidHandler, descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject
	NewTiledTextureWithBytesNoCopyLengthDescriptorOffsetBytesPerRow(copy_ unsafe.Pointer, length uint64, descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject
	NewVisibleFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
	OriginalDefaultCompilerProcessesCount() int32
	OriginalObject() objectivec.IObject
	OriginalThreadsPerCompilerProcess() int32
	PeerCount() uint32
	PeerGroupID() uint64
	PeerIndex() uint32
	ProductName() objectivec.IObject
	PurgeDeallocatedObjects()
	QueryTimestampFrequency() uint64
	ReadWriteTextureSupport() uint64
	RecommendedMaxWorkingSetSize() uint64
	RegistryID() uint64
	RenderFunctionCopyIndirectCommandBuffer() unsafe.Pointer
	RenderPipelineCopyBuffer() unsafe.Pointer
	RenderPipelineCopyIndirectCommandBuffer() unsafe.Pointer
	RequiredLinearTextureBytesPerRowForDescriptor(descriptor objectivec.IObject) uint64
	RequiresBFloat16Emulation() bool
	RequiresLegacyCompilerProcessesCount() bool
	SetRequiresLegacyCompilerProcessesCount(value bool)
	RequiresRaytracingEmulation() bool
	ReserveGPUAddressRange(range_ foundation.NSRange) bool
	ReserveResourceIndicesForResourceTypeIndicesIndexCount(type_ uint64, indices *uint64, count uint64)
	ResourcePatchingTypeForResourceType(type_ uint64) uint64
	SampleTimestampsGpuTimestamp(timestamps *uint64, timestamp *uint64)
	SamplerReductionModeSupport() uint64
	SerializeTileRenderPipelineDescriptor(descriptor objectivec.IObject) objectivec.IObject
	SetIndirectArgumentBufferDecodingData(data objectivec.IObject)
	SetRawBVHBuilderPtr(ptr objectivec.IObject)
	SetupMPSFunctionTable(table MPSFunctionTableRef)
	ShaderDebugInfoCaching() bool
	SetShaderDebugInfoCaching(value bool)
	SharedMemorySize() uint64
	SingleFPConfig() uint64
	SizeOfCounterHeapEntry(entry int64) uint64
	SparsePageTables() IGTMTLCaptureSparsePageTables
	SparseTexturesSupport() uint64
	SparseTileSizeInBytes() uint64
	SparseTileSizeInBytesForSparsePageSize(size int64) uint64
	StartCollectingPipelineDescriptors()
	StartCollectingPipelineDescriptorsUsingPrefixForNames(names objectivec.IObject)
	StreamReference() uint64
	SupportPriorityBand() bool
	SupportsCounterSampling(sampling uint64) bool
	SupportsDynamicLibraries() bool
	SupportsFamily(family int64) bool
	SupportsFeatureSet(set uint64) bool
	SupportsNonUniformThreadgroupSize() bool
	SupportsPrimitiveType(type_ uint64) bool
	SupportsRasterizationRateMapWithLayerCount(count uint64) bool
	SupportsSampleCount(count uint64) bool
	SupportsTextureSampleCount(count uint64) bool
	SupportsTextureWriteRoundingMode(mode int64) bool
	SupportsVertexAmplificationCount(count uint64) bool
	TargetDeviceArchitecture() unsafe.Pointer
	TargetDeviceInfo() objectivec.IObject
	ThreadsPerCompilerProcess() int32
	Touch()
	TraceContext() *GTTraceContext
	TraceStream() *GTTraceStream
	UnloadShaderCaches()
	UnmapShaderSampleBuffer()
	ValidateDynamicLibraryStateError(library objectivec.IObject, state bool) (bool, error)
	ValidateDynamicLibraryDescriptorError(descriptor objectivec.IObject) (bool, error)
	ValidateDynamicLibraryURLError(url foundation.NSURL) (bool, error)
	VendorName() objectivec.IObject
	WriteMeshShaderEmulatorDataStructureHeaderMeshShaderPSOScalingFactor(header unsafe.Pointer, pso objectivec.IObject, factor uint64)
	InitWithBaseObjectCaptureContext(object objectivec.IObject, context *GTTraceContext) CaptureMTLDevice
	IsASTCPixelFormatsSupported() bool
	IsBCTextureCompressionSupported() bool
	IsClampToHalfBorderSupported() bool
	IsCustomBorderColorSupported() bool
	IsFixedLinePointFillDepthGradientSupported() bool
	IsRGB10A2GammaSupported() bool
	IsRTZRoundingSupported() bool
	BarycentricCoordsSupported() bool
	DebugDescription() string
	IsDepth24Stencil8PixelFormatSupported() bool
	Description() string
	IsFloat32FilteringSupported() bool
	IsFramebufferReadSupported() bool
	GpuAssertionsEnabled() bool
	SetGPUAssertionsEnabled(value bool)
	Hash() uint64
	IsHeadless() bool
	IsLargeMRTSupported() bool
	IsLowPower() bool
	IsMagicMipmapSupported() bool
	IsMsaa32bSupported() bool
	IsPlacementHeapSupported() bool
	ProgrammableSamplePositionsSupported() bool
	IsQuadDataSharingSupported() bool
	RasterOrderGroupsSupported() bool
	IsRemovable() bool
	Superclass() objc.Class
	IsSystemDefaultDevice() bool
	WritableHeapsEnabled() bool
	SetWritableHeapsEnabled(value bool)
}

// Init initializes the instance.
func (c CaptureMTLDevice) Init() CaptureMTLDevice {
	rv := objc.SendIfResponds[CaptureMTLDevice](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLDevice) Autorelease() CaptureMTLDevice {
	rv := objc.SendIfResponds[CaptureMTLDevice](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLDevice creates a new CaptureMTLDevice instance.
func NewCaptureMTLDevice() CaptureMTLDevice {
	class := getCaptureMTLDeviceClass()
	rv := objc.SendIfResponds[CaptureMTLDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLDeviceWithBaseObjectCaptureContext(object objectivec.IObject, context *GTTraceContext) CaptureMTLDevice {
	instance := getCaptureMTLDeviceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureContext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMTLDevice{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureContext:"), object, unsafe.Pointer(context))
	return CaptureMTLDeviceFromID(rv)
}

func (c CaptureMTLDevice) _deviceWrapper() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("_deviceWrapper"))
	return objectivec.Object{ID: rv}
}

// DeviceWrapper is an exported wrapper for the private method _deviceWrapper.
func (c CaptureMTLDevice) DeviceWrapper() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_deviceWrapper")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_deviceWrapper"}
		return nil, err
	}
	return c._deviceWrapper(), nil
}

// CanDeviceWrapper reports whether the receiver responds to the private selector _deviceWrapper.
func (c CaptureMTLDevice) CanDeviceWrapper() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_deviceWrapper"))
}
func (c CaptureMTLDevice) _initArgumentBufferPatchingTypes() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_initArgumentBufferPatchingTypes"))
}

// InitArgumentBufferPatchingTypes is an exported wrapper for the private method _initArgumentBufferPatchingTypes.
func (c CaptureMTLDevice) InitArgumentBufferPatchingTypes() error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_initArgumentBufferPatchingTypes")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initArgumentBufferPatchingTypes"}
		return err
	}
	c._initArgumentBufferPatchingTypes()
	return nil
}

// CanInitArgumentBufferPatchingTypes reports whether the receiver responds to the private selector _initArgumentBufferPatchingTypes.
func (c CaptureMTLDevice) CanInitArgumentBufferPatchingTypes() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_initArgumentBufferPatchingTypes"))
}
func (c CaptureMTLDevice) _initDummyEncoder() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_initDummyEncoder"))
}

// InitDummyEncoder is an exported wrapper for the private method _initDummyEncoder.
func (c CaptureMTLDevice) InitDummyEncoder() error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_initDummyEncoder")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initDummyEncoder"}
		return err
	}
	c._initDummyEncoder()
	return nil
}

// CanInitDummyEncoder reports whether the receiver responds to the private selector _initDummyEncoder.
func (c CaptureMTLDevice) CanInitDummyEncoder() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_initDummyEncoder"))
}
func (c CaptureMTLDevice) _registerInterestNotification() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("_registerInterestNotification"))
	return rv
}

// RegisterInterestNotification is an exported wrapper for the private method _registerInterestNotification.
func (c CaptureMTLDevice) RegisterInterestNotification() (bool, error) {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_registerInterestNotification")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_registerInterestNotification"}
		return false, err
	}
	return c._registerInterestNotification(), nil
}

// CanRegisterInterestNotification reports whether the receiver responds to the private selector _registerInterestNotification.
func (c CaptureMTLDevice) CanRegisterInterestNotification() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_registerInterestNotification"))
}
func (c CaptureMTLDevice) _removeRequested() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_removeRequested"))
}

// RemoveRequested is an exported wrapper for the private method _removeRequested.
func (c CaptureMTLDevice) RemoveRequested() error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_removeRequested")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_removeRequested"}
		return err
	}
	c._removeRequested()
	return nil
}

// CanRemoveRequested reports whether the receiver responds to the private selector _removeRequested.
func (c CaptureMTLDevice) CanRemoveRequested() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_removeRequested"))
}
func (c CaptureMTLDevice) _setDeviceWrapper(wrapper objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_setDeviceWrapper:"), wrapper)
}

// SetDeviceWrapper is an exported wrapper for the private method _setDeviceWrapper.
func (c CaptureMTLDevice) SetDeviceWrapper(wrapper objectivec.IObject) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_setDeviceWrapper:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setDeviceWrapper:"}
		return err
	}
	c._setDeviceWrapper(wrapper)
	return nil
}

// CanSetDeviceWrapper reports whether the receiver responds to the private selector _setDeviceWrapper:.
func (c CaptureMTLDevice) CanSetDeviceWrapper() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_setDeviceWrapper:"))
}
func (c CaptureMTLDevice) _wasRemoved() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_wasRemoved"))
}

// WasRemoved is an exported wrapper for the private method _wasRemoved.
func (c CaptureMTLDevice) WasRemoved() error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_wasRemoved")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_wasRemoved"}
		return err
	}
	c._wasRemoved()
	return nil
}

// CanWasRemoved reports whether the receiver responds to the private selector _wasRemoved.
func (c CaptureMTLDevice) CanWasRemoved() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_wasRemoved"))
}
func (c CaptureMTLDevice) BufferPinningEnabled() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("bufferPinningEnabled"))
	return rv
}
func (c CaptureMTLDevice) CaptureRaytracingEnabled() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("captureRaytracingEnabled"))
	return rv
}
func (c CaptureMTLDevice) CompileVisibleFunctionWithDescriptorCompletionHandler(function objectivec.IObject, descriptor objectivec.IObject, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("compileVisibleFunction:withDescriptor:completionHandler:"), function, descriptor, _block2)
}
func (c CaptureMTLDevice) CompileVisibleFunctionWithDescriptorDestinationBinaryArchiveError(function objectivec.IObject, descriptor objectivec.IObject, archive objectivec.IObject) error {
	var errorPtr objc.ID
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("compileVisibleFunction:withDescriptor:destinationBinaryArchive:error:"), function, descriptor, archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return foundation.NSErrorFrom(errorPtr)
	}
	return nil

}
func (c CaptureMTLDevice) CompileVisibleFunctionWithDescriptorError(function objectivec.IObject, descriptor objectivec.IObject) error {
	var errorPtr objc.ID
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("compileVisibleFunction:withDescriptor:error:"), function, descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return foundation.NSErrorFrom(errorPtr)
	}
	return nil

}
func (c CaptureMTLDevice) CompilerPropagatesThreadPriority(priority bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("compilerPropagatesThreadPriority:"), priority)
}
func (c CaptureMTLDevice) CopyIOSurfaceSharedTextureProperties(properties objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("copyIOSurfaceSharedTextureProperties:"), properties)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DeallocateResource(resource objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("deallocateResource:"), resource)
}
func (c CaptureMTLDevice) DefaultCompilerProcessesCount() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("defaultCompilerProcessesCount"))
	return rv
}
func (c CaptureMTLDevice) DeserializeCompileTimeStatsAddToDictionary(stats objectivec.IObject, dictionary objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("deserializeCompileTimeStats:addToDictionary:"), stats, dictionary)
}
func (c CaptureMTLDevice) DeserializeInstanceAccelerationStructureWithFromBytesPrimitiveAccelerationStructuresWithDescriptor(structure objectivec.IObject, bytes unsafe.Pointer, structures objectivec.IObject, descriptor objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("deserializeInstanceAccelerationStructure:fromBytes:primitiveAccelerationStructures:withDescriptor:"), structure, bytes, structures, descriptor)
}
func (c CaptureMTLDevice) DeserializeInstanceAccelerationStructureFromBytesPrimitiveAccelerationStructuresWithDescriptor(bytes unsafe.Pointer, structures objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("deserializeInstanceAccelerationStructureFromBytes:primitiveAccelerationStructures:withDescriptor:"), bytes, structures, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DeserializePrimitiveAccelerationStructureWithFromBytesWithDescriptor(structure objectivec.IObject, bytes unsafe.Pointer, descriptor objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("deserializePrimitiveAccelerationStructure:fromBytes:withDescriptor:"), structure, bytes, descriptor)
}
func (c CaptureMTLDevice) DeserializePrimitiveAccelerationStructureFromBytesWithDescriptor(bytes unsafe.Pointer, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("deserializePrimitiveAccelerationStructureFromBytes:withDescriptor:"), bytes, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DeviceOrFeatureProfileSupportsFeatureSet(set uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("deviceOrFeatureProfileSupportsFeatureSet:"), set)
	return rv
}
func (c CaptureMTLDevice) DeviceSupportsFeatureSet(set uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("deviceSupportsFeatureSet:"), set)
	return rv
}
func (c CaptureMTLDevice) DummyArgumentEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dummyArgumentEncoder"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DummyEncodeComputePSOIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dummyEncodeComputePSOIntoArgumentBufferForResourceIndex:withDescriptor:"), index, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DummyEncodeICBIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dummyEncodeICBIntoArgumentBufferForResourceIndex:withDescriptor:"), index, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DummyEncodeIntersectionFunctionTableIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dummyEncodeIntersectionFunctionTableIntoArgumentBufferForResourceIndex:withDescriptor:"), index, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DummyEncodeMTL4ComputePSOIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dummyEncodeMTL4ComputePSOIntoArgumentBufferForResourceIndex:withDescriptor:"), index, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DummyEncodeMTL4RenderPSOIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dummyEncodeMTL4RenderPSOIntoArgumentBufferForResourceIndex:withDescriptor:"), index, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DummyEncodeRenderPSOIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dummyEncodeRenderPSOIntoArgumentBufferForResourceIndex:withDescriptor:"), index, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DummyEncodeRenderPSOIntoArgumentBufferForResourceIndexWithMeshDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dummyEncodeRenderPSOIntoArgumentBufferForResourceIndex:withMeshDescriptor:"), index, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DummyEncodeSamplerIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dummyEncodeSamplerIntoArgumentBufferForResourceIndex:withDescriptor:"), index, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DummyEncodeTextureIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dummyEncodeTextureIntoArgumentBufferForResourceIndex:withDescriptor:"), index, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) DummyEncodeVisibleFunctionTableIntoArgumentBufferForResourceIndexWithDescriptor(index objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dummyEncodeVisibleFunctionTableIntoArgumentBufferForResourceIndex:withDescriptor:"), index, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) EndCollectingPipelineDescriptors() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("endCollectingPipelineDescriptors"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) FamilyName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("familyName"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) FunctionHandleWithBinaryFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionHandleWithBinaryFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) FunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) FunctionHandleWithFunctionResourceIndex(function objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("functionHandleWithFunction:resourceIndex:"), function, index)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) GetBVHBuilderLock() *OSUnfairLockS {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("getBVHBuilderLock"))
	return (*OSUnfairLockS)(rv)
}
func (c CaptureMTLDevice) GetDefaultSamplePositionsCount(positions unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("getDefaultSamplePositions:count:"), objc.CArray(positions), count)
}
func (c CaptureMTLDevice) GetRawBVHBuilderPtr() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("getRawBVHBuilderPtr"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) GetShaderCacheKeys() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("getShaderCacheKeys"))
	return rv
}
func (c CaptureMTLDevice) GetSurfaceModeWidthHeightForId(mode *uint64, width *uint32, height *uint32, id uint32) int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("getSurfaceMode:width:height:forId:"), unsafe.Pointer(mode), unsafe.Pointer(width), unsafe.Pointer(height), id)
	return rv
}
func (c CaptureMTLDevice) IndirectArgumentBufferDecodingData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("indirectArgumentBufferDecodingData"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) InvalidateHarvester() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("invalidateHarvester"))
}
func (c CaptureMTLDevice) IsVendorSliceCompatibleWithDeploymentTargetPlatformSdkVersionCompilerPluginVersion(target uint32, platform uint32, version uint32, version2 uint32) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isVendorSliceCompatibleWithDeploymentTarget:platform:sdkVersion:compilerPluginVersion:"), target, platform, version, version2)
	return rv
}
func (c CaptureMTLDevice) LoadDynamicLibrariesForComputeDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("loadDynamicLibrariesForComputeDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) LoadDynamicLibrariesForComputeDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("loadDynamicLibrariesForComputeDescriptor:options:error:"), descriptor, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) LoadDynamicLibrariesForFunctionInsertLibrariesError(function objectivec.IObject, libraries objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("loadDynamicLibrariesForFunction:insertLibraries:error:"), function, libraries, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) LoadDynamicLibrariesForFunctionInsertLibrariesOptionsError(function objectivec.IObject, libraries objectivec.IObject, options uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("loadDynamicLibrariesForFunction:insertLibraries:options:error:"), function, libraries, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) MapShaderSampleBufferWithBufferCapacitySize(buffer unsafe.Pointer, capacity uint64, size uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("mapShaderSampleBufferWithBuffer:capacity:size:"), buffer, capacity, size)
	return rv
}
func (c CaptureMTLDevice) MaximumCompilerProcessesCount() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("maximumCompilerProcessesCount"))
	return rv
}
func (c CaptureMTLDevice) MaximumComputeSubstreams() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("maximumComputeSubstreams"))
	return rv
}
func (c CaptureMTLDevice) MinLinearTextureAlignmentForPixelFormat(format uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("minLinearTextureAlignmentForPixelFormat:"), format)
	return rv
}
func (c CaptureMTLDevice) MinLinearTextureBaseAddressAlignmentForDescriptor(descriptor objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("minLinearTextureBaseAddressAlignmentForDescriptor:"), descriptor)
	return rv
}
func (c CaptureMTLDevice) MinLinearTexturePitchAlignmentForDescriptorMustMatchExactly(descriptor objectivec.IObject, exactly *uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("minLinearTexturePitchAlignmentForDescriptor:mustMatchExactly:"), descriptor, unsafe.Pointer(exactly))
	return rv
}
func (c CaptureMTLDevice) MinimumLinearTextureAlignmentForPixelFormat(format uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("minimumLinearTextureAlignmentForPixelFormat:"), format)
	return rv
}
func (c CaptureMTLDevice) MinimumTextureBufferAlignmentForPixelFormat(format uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("minimumTextureBufferAlignmentForPixelFormat:"), format)
	return rv
}
func (c CaptureMTLDevice) MotionEstimatorCapabilities() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("motionEstimatorCapabilities"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) MtlTensorFromGpuResourceID(id metal.MTLResourceID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("mtlTensorFromGpuResourceID:"), id)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewAccelerationStructureWithBufferOffset(buffer objectivec.IObject, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newAccelerationStructureWithBuffer:offset:"), buffer, offset)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewAccelerationStructureWithBufferOffsetResourceIndex(buffer objectivec.IObject, offset uint64, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newAccelerationStructureWithBuffer:offset:resourceIndex:"), buffer, offset, index)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewAccelerationStructureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newAccelerationStructureWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewAccelerationStructureWithSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newAccelerationStructureWithSize:"), size)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewAccelerationStructureWithSizeResourceIndex(size uint64, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newAccelerationStructureWithSize:resourceIndex:"), size, index)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewAccelerationStructureWithSizeWithDescriptor(size uint64, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newAccelerationStructureWithSize:withDescriptor:"), size, descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewArchiveWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newArchiveWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewArgumentEncoderWithArguments(arguments objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newArgumentEncoderWithArguments:"), arguments)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewArgumentEncoderWithBufferBinding(binding objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newArgumentEncoderWithBufferBinding:"), binding)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewArgumentEncoderWithLayout(layout objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newArgumentEncoderWithLayout:"), layout)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewArgumentTableWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newArgumentTableWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewBinaryArchiveWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBinaryArchiveWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewBinaryLibraryWithOptionsUrlError(options uint64, url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBinaryLibraryWithOptions:url:error:"), options, url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewBufferWithBytesLengthOptions(bytes []byte, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBufferWithBytes:length:options:"), objc.BytesPointer(bytes), uint(len(bytes)), options)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewBufferWithBytesLengthOptionsGpuAddress(bytes []byte, options uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBufferWithBytes:length:options:gpuAddress:"), objc.BytesPointer(bytes), uint(len(bytes)), options, address)
	return objectivec.Object{ID: rv}
}

var _capturemtldevice_newbufferwithbytesnocopy_length_options_deallocator_p3_key byte

func (c CaptureMTLDevice) NewBufferWithBytesNoCopyLengthOptionsDeallocator(copy_ unsafe.Pointer, length uint64, options uint64, deallocator VoidHandler) objectivec.IObject {
	_block3, _cleanup3 := NewVoidBlock(deallocator)
	defer _cleanup3()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBufferWithBytesNoCopy:length:options:deallocator:"), copy_, length, options, _block3)
	return objectivec.Object{ID: rv}
}

var _capturemtldevice_newbufferwithbytesnocopy_length_options_gpuaddress_deallocator_p4_key byte

func (c CaptureMTLDevice) NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator(copy_ unsafe.Pointer, length uint64, options uint64, address uint64, deallocator VoidHandler) objectivec.IObject {
	_block4, _cleanup4 := NewVoidBlock(deallocator)
	defer _cleanup4()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBufferWithBytesNoCopy:length:options:gpuAddress:deallocator:"), copy_, length, options, address, _block4)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewBufferWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBufferWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewBufferWithIOSurface(iOSurface iosurface.IOSurfaceRef) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBufferWithIOSurface:"), iOSurface)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewBufferWithLengthOptions(length uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBufferWithLength:options:"), length, options)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewBufferWithLengthOptionsGpuAddress(length uint64, options uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBufferWithLength:options:gpuAddress:"), length, options, address)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewBufferWithLengthOptionsPlacementSparsePageSize(length uint64, options uint64, size int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newBufferWithLength:options:placementSparsePageSize:"), length, options, size)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCNNConvolutionGradientWithDescriptorConvolutionData(descriptor objectivec.IObject, data *MPSPluginCNNConvolutionData) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCNNConvolutionGradientWithDescriptor:convolutionData:"), descriptor, unsafe.Pointer(data))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCNNConvolutionWithDescriptorConvolutionData(descriptor objectivec.IObject, data *MPSPluginCNNConvolutionData) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCNNConvolutionWithDescriptor:convolutionData:"), descriptor, unsafe.Pointer(data))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCNNConvolutionWithDescriptorDataSourceFullyConnected(descriptor objectivec.IObject, source *MPSPluginCNNConvolutionData, connected bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCNNConvolutionWithDescriptor:dataSource:fullyConnected:"), descriptor, unsafe.Pointer(source), connected)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCNNDilatedPoolingMaxWithKernelWidthKernelHeightStrideInPixelsXStrideInPixelsYDilationRateXDilationRateY(width uint64, height uint64, x uint64, y uint64, x2 uint64, y2 uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCNNDilatedPoolingMaxWithKernelWidth:kernelHeight:strideInPixelsX:strideInPixelsY:dilationRateX:dilationRateY:"), width, height, x, y, x2, y2)
	return objectivec.Object{ID: rv}
}
func (c_ CaptureMTLDevice) NewCNNNeuronWithNeuronTypeNeuronParameterANeuronParameterBNeuronParameterC(type_ int32, a float32, b float32, c float32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c_.ID, objc.Sel("newCNNNeuronWithNeuronType:neuronParameterA:neuronParameterB:neuronParameterC:"), type_, a, b, c)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCNNNeuronWithNeuronTypeNeuronParameterAArrayCount(type_ int32, aArray []float32, count uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCNNNeuronWithNeuronType:neuronParameterAArray:count:"), type_, objc.CArray(aArray), count)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCNNPoolingAverageWithKernelWidthKernelHeightStrideInPixelsXStrideInPixelsY(width uint64, height uint64, x uint64, y uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCNNPoolingAverageWithKernelWidth:kernelHeight:strideInPixelsX:strideInPixelsY:"), width, height, x, y)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCNNPoolingMaxWithKernelWidthKernelHeightStrideInPixelsXStrideInPixelsY(width uint64, height uint64, x uint64, y uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCNNPoolingMaxWithKernelWidth:kernelHeight:strideInPixelsX:strideInPixelsY:"), width, height, x, y)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCNNSoftMax() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCNNSoftMax"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCaptureDepthStencilStateAssociatedWithBaseDepthStencilState(state *objc.ID, state2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("newCaptureDepthStencilState:associatedWithBaseDepthStencilState:"), unsafe.Pointer(state), state2)
	return rv
}
func (c CaptureMTLDevice) NewCaptureFunctionAssociatedWithBaseFunctionCaptureLibrary(function *objc.ID, function2 objectivec.IObject, library objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("newCaptureFunction:associatedWithBaseFunction:captureLibrary:"), unsafe.Pointer(function), function2, library)
	return rv
}
func (c CaptureMTLDevice) NewCaptureSamplerStateAssociatedWithBaseSamplerState(state *objc.ID, state2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("newCaptureSamplerState:associatedWithBaseSamplerState:"), unsafe.Pointer(state), state2)
	return rv
}
func (c CaptureMTLDevice) NewCommandAllocator() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCommandAllocator"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCommandAllocatorWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCommandAllocatorWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewCommandBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCommandBuffer"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCommandQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCommandQueue"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCommandQueueWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCommandQueueWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCommandQueueWithMaxCommandBufferCount(count uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCommandQueueWithMaxCommandBufferCount:"), count)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewCompilerWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCompilerWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewComputePipelineStateWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newComputePipelineStateWithDescriptor:completionHandler:"), descriptor, _block1)
}
func (c CaptureMTLDevice) NewComputePipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewComputePipelineStateWithDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newComputePipelineStateWithDescriptor:options:completionHandler:"), descriptor, options, _block2)
}
func (c CaptureMTLDevice) NewComputePipelineStateWithDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithDescriptor:options:reflection:error:"), descriptor, options, unsafe.Pointer(reflection), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewComputePipelineStateWithFunctionCompletionHandler(function objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newComputePipelineStateWithFunction:completionHandler:"), function, _block1)
}
func (c CaptureMTLDevice) NewComputePipelineStateWithFunctionError(function objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithFunction:error:"), function, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewComputePipelineStateWithFunctionOptionsCompletionHandler(function objectivec.IObject, options uint64, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newComputePipelineStateWithFunction:options:completionHandler:"), function, options, _block2)
}
func (c CaptureMTLDevice) NewComputePipelineStateWithFunctionOptionsReflectionError(function objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithFunction:options:reflection:error:"), function, options, unsafe.Pointer(reflection), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewComputePipelineStateWithImageFilterFunctionsSPIImageFilterFunctionInfoError(spi objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newComputePipelineStateWithImageFilterFunctionsSPI:imageFilterFunctionInfo:error:"), spi, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewCounterSampleBufferWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newCounterSampleBufferWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewDagStringWithGraphs(graphs objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDagStringWithGraphs:"), graphs)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewDefaultLibrary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDefaultLibrary"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewDefaultLibraryWithBundleError(bundle objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDefaultLibraryWithBundle:error:"), bundle, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewDepthStencilStateWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDepthStencilStateWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewDynamicLibraryComputeDescriptorError(library objectivec.IObject, descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDynamicLibrary:computeDescriptor:error:"), library, descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewDynamicLibraryError(library objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDynamicLibrary:error:"), library, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewDynamicLibraryFromURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDynamicLibraryFromURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewDynamicLibraryWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDynamicLibraryWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewDynamicLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDynamicLibraryWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewDynamicLibraryWithURLOptionsError(url foundation.NSURL, options uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newDynamicLibraryWithURL:options:error:"), url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newEvent"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewEventWithOptions(options int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newEventWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewFence() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFence"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewFunctionHandleAssociatedWithBaseFunctionHandleCaptureFunction(handle *objc.ID, handle2 objectivec.IObject, function objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("newFunctionHandle:associatedWithBaseFunctionHandle:captureFunction:"), unsafe.Pointer(handle), handle2, function)
	return rv
}
func (c CaptureMTLDevice) NewFunctionWithGLCoreIRFunctionType(ir unsafe.Pointer, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithGLCoreIR:functionType:"), ir, type_)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewFunctionWithGLCoreIRInputsDescriptionFunctionType(ir unsafe.Pointer, description objectivec.IObject, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithGLCoreIR:inputsDescription:functionType:"), ir, description, type_)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewFunctionWithGLESIRFunctionType(glesir unsafe.Pointer, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithGLESIR:functionType:"), glesir, type_)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewFunctionWithGLESIRInputsDescriptionFunctionType(glesir unsafe.Pointer, description objectivec.IObject, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithGLESIR:inputsDescription:functionType:"), glesir, description, type_)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewFunctionWithGLIRFunctionType(glir unsafe.Pointer, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithGLIR:functionType:"), glir, type_)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewFunctionWithGLIRInputsDescriptionFunctionType(glir unsafe.Pointer, description objectivec.IObject, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newFunctionWithGLIR:inputsDescription:functionType:"), glir, description, type_)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewGLDrawable() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newGLDrawable"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewHeapWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newHeapWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewIOCommandQueueWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIOCommandQueueWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewIOFileHandleWithURLCompressionMethodError(url foundation.NSURL, method int64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIOFileHandleWithURL:compressionMethod:error:"), url, method, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewIOFileHandleWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIOFileHandleWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewIOHandleWithURLCompressionMethodError(url foundation.NSURL, method int64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIOHandleWithURL:compressionMethod:error:"), url, method, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewIOHandleWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIOHandleWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewIndirectArgumentBufferLayoutWithStructType(type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIndirectArgumentBufferLayoutWithStructType:"), type_)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewIndirectArgumentEncoderWithArguments(arguments objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIndirectArgumentEncoderWithArguments:"), arguments)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewIndirectArgumentEncoderWithLayout(layout objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIndirectArgumentEncoderWithLayout:"), layout)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewIndirectCommandBufferWithDescriptorMaxCommandCountOptions(descriptor objectivec.IObject, count uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIndirectCommandBufferWithDescriptor:maxCommandCount:options:"), descriptor, count, options)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewIndirectCommandBufferWithDescriptorMaxCountOptions(descriptor objectivec.IObject, count uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIndirectCommandBufferWithDescriptor:maxCount:options:"), descriptor, count, options)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewIndirectComputeCommandEncoderWithBuffer(buffer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIndirectComputeCommandEncoderWithBuffer:"), buffer)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewIndirectRenderCommandEncoderWithBuffer(buffer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIndirectRenderCommandEncoderWithBuffer:"), buffer)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewLateEvalEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLateEvalEvent"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewLibraryWithCIFiltersImageFilterFunctionInfoError(cIFilters objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithCIFilters:imageFilterFunctionInfo:error:"), cIFilters, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLibraryWithCIFiltersForComputePipelineImageFilterFunctionInfoError(pipeline objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithCIFiltersForComputePipeline:imageFilterFunctionInfo:error:"), pipeline, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLibraryWithDAGFunctionsError(dag objectivec.IObject, functions objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithDAG:functions:error:"), dag, functions, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLibraryWithDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLibraryWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newLibraryWithDescriptor:completionHandler:"), descriptor, _block1)
}
func (c CaptureMTLDevice) NewLibraryWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLibraryWithDescriptorSPIError(spi objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithDescriptorSPI:error:"), spi, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLibraryWithFileError(file objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithFile:error:"), file, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLibraryWithImageFilterFunctionsSPIImageFilterFunctionInfoError(spi objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithImageFilterFunctionsSPI:imageFilterFunctionInfo:error:"), spi, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLibraryWithMPSGraphPackageURLNameError(url foundation.NSURL, name objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithMPSGraphPackageURL:name:error:"), url, name, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLibraryWithSourceOptionsCompletionHandler(source objectivec.IObject, options objectivec.IObject, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newLibraryWithSource:options:completionHandler:"), source, options, _block2)
}
func (c CaptureMTLDevice) NewLibraryWithSourceOptionsError(source objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithSource:options:error:"), source, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLibraryWithStitchedDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newLibraryWithStitchedDescriptor:completionHandler:"), descriptor, _block1)
}
func (c CaptureMTLDevice) NewLibraryWithStitchedDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithStitchedDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLibraryWithStitchedDescriptorSPIError(spi objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithStitchedDescriptorSPI:error:"), spi, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLibraryWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewLogStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newLogStateWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewMTL4CommandQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newMTL4CommandQueue"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewMTL4CommandQueueWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newMTL4CommandQueueWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewMatrixFullyConnected() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newMatrixFullyConnected"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewMatrixMultiplicationWithTransposeLeftTransposeRightResultRowsResultColumnsInteriorColumnsAlphaBeta(left bool, right bool, rows uint64, columns uint64, columns2 uint64, alpha float64, beta float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newMatrixMultiplicationWithTransposeLeft:transposeRight:resultRows:resultColumns:interiorColumns:alpha:beta:"), left, right, rows, columns, columns2, alpha, beta)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewMatrixVectorMultiplicationWithTransposeRowsColumnsAlphaBeta(transpose bool, rows uint64, columns uint64, alpha float64, beta float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newMatrixVectorMultiplicationWithTranspose:rows:columns:alpha:beta:"), transpose, rows, columns, alpha, beta)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewMotionEstimationPipelineWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newMotionEstimationPipelineWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewNDArrayConvolution2DGradientWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newNDArrayConvolution2DGradientWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewNDArrayConvolution2DWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newNDArrayConvolution2DWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewPerformanceStateAssertionError(assertion int64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newPerformanceStateAssertion:error:"), assertion, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewPipelineDataSetSerializerWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newPipelineDataSetSerializerWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewPipelineLibraryWithFilePathError(path objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newPipelineLibraryWithFilePath:error:"), path, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewPrecompiledComputePipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler(descriptor objectivec.IObject, options uint64, cache objectivec.IObject, handler ErrorHandler) {
	_block3, _cleanup3 := NewErrorBlock(handler)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newPrecompiledComputePipelineStateWithDescriptor:options:pipelineCache:completionHandler:"), descriptor, options, cache, _block3)
}
func (c CaptureMTLDevice) NewPrecompiledRenderPipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler(descriptor objectivec.IObject, options uint64, cache objectivec.IObject, handler ErrorHandler) {
	_block3, _cleanup3 := NewErrorBlock(handler)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newPrecompiledRenderPipelineStateWithDescriptor:options:pipelineCache:completionHandler:"), descriptor, options, cache, _block3)
}
func (c CaptureMTLDevice) NewProfileWithExecutionSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newProfileWithExecutionSize:"), size)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewRasterizationRateMapWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRasterizationRateMapWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewRenderPipelineStateWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newRenderPipelineStateWithDescriptor:completionHandler:"), descriptor, _block1)
}
func (c CaptureMTLDevice) NewRenderPipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewRenderPipelineStateWithDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newRenderPipelineStateWithDescriptor:options:completionHandler:"), descriptor, options, _block2)
}
func (c CaptureMTLDevice) NewRenderPipelineStateWithDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithDescriptor:options:reflection:error:"), descriptor, options, unsafe.Pointer(reflection), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewRenderPipelineStateWithMeshDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newRenderPipelineStateWithMeshDescriptor:completionHandler:"), descriptor, _block1)
}
func (c CaptureMTLDevice) NewRenderPipelineStateWithMeshDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithMeshDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewRenderPipelineStateWithMeshDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newRenderPipelineStateWithMeshDescriptor:options:completionHandler:"), descriptor, options, _block2)
}
func (c CaptureMTLDevice) NewRenderPipelineStateWithMeshDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithMeshDescriptor:options:reflection:error:"), descriptor, options, unsafe.Pointer(reflection), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewRenderPipelineStateWithTileDescriptorCompletionHandler(descriptor objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newRenderPipelineStateWithTileDescriptor:completionHandler:"), descriptor, _block1)
}
func (c CaptureMTLDevice) NewRenderPipelineStateWithTileDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithTileDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewRenderPipelineStateWithTileDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("newRenderPipelineStateWithTileDescriptor:options:completionHandler:"), descriptor, options, _block2)
}
func (c CaptureMTLDevice) NewRenderPipelineStateWithTileDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRenderPipelineStateWithTileDescriptor:options:reflection:error:"), descriptor, options, unsafe.Pointer(reflection), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewResidencySetWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newResidencySetWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewResourceGroupFromResourcesCount(resources []objectivec.IObject, count uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newResourceGroupFromResources:count:"), objc.CArray(resources), count)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewSamplerStateWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newSamplerStateWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewSharedEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newSharedEvent"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewSharedEventWithHandle(handle objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newSharedEventWithHandle:"), handle)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewSharedEventWithMachPort(port uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newSharedEventWithMachPort:"), port)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewSharedEventWithOptions(options int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newSharedEventWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewSharedTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newSharedTextureWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewSharedTextureWithHandle(handle objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newSharedTextureWithHandle:"), handle)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewTensorWithDescriptorAttachmentsError(descriptor objectivec.IObject, attachments objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTensorWithDescriptor:attachments:error:"), descriptor, attachments, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewTensorWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTensorWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (c CaptureMTLDevice) NewTextureLayoutWithDescriptorIsHeapOrBufferBacked(descriptor objectivec.IObject, backed bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureLayoutWithDescriptor:isHeapOrBufferBacked:"), descriptor, backed)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewTextureViewPoolWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureViewPoolWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

var _capturemtldevice_newtexturewithbytesnocopy_length_descriptor_deallocator_p3_key byte

func (c CaptureMTLDevice) NewTextureWithBytesNoCopyLengthDescriptorDeallocator(copy_ unsafe.Pointer, length uint64, descriptor objectivec.IObject, deallocator VoidHandler) objectivec.IObject {
	_block3, _cleanup3 := NewVoidBlock(deallocator)
	defer _cleanup3()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureWithBytesNoCopy:length:descriptor:deallocator:"), copy_, length, descriptor, _block3)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewTextureWithDescriptorIosurfacePlane(descriptor objectivec.IObject, iosurface iosurface.IOSurfaceRef, plane uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureWithDescriptor:iosurface:plane:"), descriptor, iosurface, plane)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewTextureWithDescriptorIosurfacePlaneSlice(descriptor objectivec.IObject, iosurface iosurface.IOSurfaceRef, plane uint64, slice uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureWithDescriptor:iosurface:plane:slice:"), descriptor, iosurface, plane, slice)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewTextureWithSurfaceBuffer(surface uint64, buffer uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTextureWithSurface:buffer:"), surface, buffer)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewTileRenderPipelineDescriptorWithSerializedDataDeserializationContext(data objectivec.IObject, context objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTileRenderPipelineDescriptorWithSerializedData:deserializationContext:"), data, context)
	return objectivec.Object{ID: rv}
}

var _capturemtldevice_newtiledtexturewithbytesnocopy_length_deallocator_descriptor_offset_bytesperrow_p2_key byte

func (c CaptureMTLDevice) NewTiledTextureWithBytesNoCopyLengthDeallocatorDescriptorOffsetBytesPerRow(copy_ unsafe.Pointer, length uint64, deallocator VoidHandler, descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject {
	_block2, _cleanup2 := NewVoidBlock(deallocator)
	defer _cleanup2()
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTiledTextureWithBytesNoCopy:length:deallocator:descriptor:offset:bytesPerRow:"), copy_, length, _block2, descriptor, offset, row)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewTiledTextureWithBytesNoCopyLengthDescriptorOffsetBytesPerRow(copy_ unsafe.Pointer, length uint64, descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newTiledTextureWithBytesNoCopy:length:descriptor:offset:bytesPerRow:"), copy_, length, descriptor, offset, row)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) NewVisibleFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newVisibleFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) OriginalDefaultCompilerProcessesCount() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("originalDefaultCompilerProcessesCount"))
	return rv
}
func (c CaptureMTLDevice) OriginalObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("originalObject"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) OriginalThreadsPerCompilerProcess() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("originalThreadsPerCompilerProcess"))
	return rv
}
func (c CaptureMTLDevice) ProductName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("productName"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) PurgeDeallocatedObjects() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("purgeDeallocatedObjects"))
}
func (c CaptureMTLDevice) QueryTimestampFrequency() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("queryTimestampFrequency"))
	return rv
}
func (c CaptureMTLDevice) RequiredLinearTextureBytesPerRowForDescriptor(descriptor objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("requiredLinearTextureBytesPerRowForDescriptor:"), descriptor)
	return rv
}
func (c CaptureMTLDevice) ReserveGPUAddressRange(range_ foundation.NSRange) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("reserveGPUAddressRange:"), range_)
	return rv
}
func (c CaptureMTLDevice) ReserveResourceIndicesForResourceTypeIndicesIndexCount(type_ uint64, indices *uint64, count uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("reserveResourceIndicesForResourceType:indices:indexCount:"), type_, unsafe.Pointer(indices), count)
}
func (c CaptureMTLDevice) ResourcePatchingTypeForResourceType(type_ uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("resourcePatchingTypeForResourceType:"), type_)
	return rv
}
func (c CaptureMTLDevice) SampleTimestampsGpuTimestamp(timestamps *uint64, timestamp *uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("sampleTimestamps:gpuTimestamp:"), unsafe.Pointer(timestamps), unsafe.Pointer(timestamp))
}
func (c CaptureMTLDevice) SerializeTileRenderPipelineDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("serializeTileRenderPipelineDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) SetIndirectArgumentBufferDecodingData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setIndirectArgumentBufferDecodingData:"), data)
}
func (c CaptureMTLDevice) SetRawBVHBuilderPtr(ptr objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setRawBVHBuilderPtr:"), ptr)
}
func (c CaptureMTLDevice) SetupMPSFunctionTable(table MPSFunctionTableRef) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setupMPSFunctionTable:"), table)
}
func (c CaptureMTLDevice) SizeOfCounterHeapEntry(entry int64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("sizeOfCounterHeapEntry:"), entry)
	return rv
}
func (c CaptureMTLDevice) SparseTileSizeInBytesForSparsePageSize(size int64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("sparseTileSizeInBytesForSparsePageSize:"), size)
	return rv
}
func (c CaptureMTLDevice) StartCollectingPipelineDescriptors() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("startCollectingPipelineDescriptors"))
}
func (c CaptureMTLDevice) StartCollectingPipelineDescriptorsUsingPrefixForNames(names objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("startCollectingPipelineDescriptorsUsingPrefixForNames:"), names)
}
func (c CaptureMTLDevice) SupportsCounterSampling(sampling uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportsCounterSampling:"), sampling)
	return rv
}
func (c CaptureMTLDevice) SupportsFamily(family int64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportsFamily:"), family)
	return rv
}
func (c CaptureMTLDevice) SupportsFeatureSet(set uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportsFeatureSet:"), set)
	return rv
}
func (c CaptureMTLDevice) SupportsPrimitiveType(type_ uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportsPrimitiveType:"), type_)
	return rv
}
func (c CaptureMTLDevice) SupportsRasterizationRateMapWithLayerCount(count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportsRasterizationRateMapWithLayerCount:"), count)
	return rv
}
func (c CaptureMTLDevice) SupportsSampleCount(count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportsSampleCount:"), count)
	return rv
}
func (c CaptureMTLDevice) SupportsTextureSampleCount(count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportsTextureSampleCount:"), count)
	return rv
}
func (c CaptureMTLDevice) SupportsTextureWriteRoundingMode(mode int64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportsTextureWriteRoundingMode:"), mode)
	return rv
}
func (c CaptureMTLDevice) SupportsVertexAmplificationCount(count uint64) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportsVertexAmplificationCount:"), count)
	return rv
}
func (c CaptureMTLDevice) ThreadsPerCompilerProcess() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("threadsPerCompilerProcess"))
	return rv
}
func (c CaptureMTLDevice) Touch() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("touch"))
}
func (c CaptureMTLDevice) UnloadShaderCaches() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("unloadShaderCaches"))
}
func (c CaptureMTLDevice) UnmapShaderSampleBuffer() {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("unmapShaderSampleBuffer"))
}
func (c CaptureMTLDevice) ValidateDynamicLibraryStateError(library objectivec.IObject, state bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("validateDynamicLibrary:state:error:"), library, state, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("validateDynamicLibrary:state:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLDevice) ValidateDynamicLibraryDescriptorError(descriptor objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("validateDynamicLibraryDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("validateDynamicLibraryDescriptor:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLDevice) ValidateDynamicLibraryURLError(url foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("validateDynamicLibraryURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("validateDynamicLibraryURL:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (c CaptureMTLDevice) VendorName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("vendorName"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) WriteMeshShaderEmulatorDataStructureHeaderMeshShaderPSOScalingFactor(header unsafe.Pointer, pso objectivec.IObject, factor uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("writeMeshShaderEmulatorDataStructureHeader:meshShaderPSO:scalingFactor:"), header, pso, factor)
}
func (c CaptureMTLDevice) InitWithBaseObjectCaptureContext(object objectivec.IObject, context *GTTraceContext) CaptureMTLDevice {
	rv := objc.SendIfResponds[CaptureMTLDevice](c.ID, objc.Sel("initWithBaseObject:captureContext:"), object, unsafe.Pointer(context))
	return rv
}

func (c CaptureMTLDevice) IsASTCPixelFormatsSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isASTCPixelFormatsSupported"))
	return rv
}
func (c CaptureMTLDevice) IsBCTextureCompressionSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isBCTextureCompressionSupported"))
	return rv
}
func (c CaptureMTLDevice) IsClampToHalfBorderSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isClampToHalfBorderSupported"))
	return rv
}
func (c CaptureMTLDevice) IsCustomBorderColorSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isCustomBorderColorSupported"))
	return rv
}
func (c CaptureMTLDevice) IsFixedLinePointFillDepthGradientSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isFixedLinePointFillDepthGradientSupported"))
	return rv
}
func (c CaptureMTLDevice) GPUBVHBuilder() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("GPUBVHBuilder"))
	return rv
}
func (c CaptureMTLDevice) IsRGB10A2GammaSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isRGB10A2GammaSupported"))
	return rv
}
func (c CaptureMTLDevice) IsRTZRoundingSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isRTZRoundingSupported"))
	return rv
}
func (c CaptureMTLDevice) AcceleratorPort() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("acceleratorPort"))
	return rv
}
func (c CaptureMTLDevice) Architecture() metal.MTLArchitecture {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("architecture"))
	return metal.MTLArchitectureFromID(objc.ID(rv))
}
func (c CaptureMTLDevice) ArgumentBuffersSupport() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("argumentBuffersSupport"))
	return rv
}
func (c CaptureMTLDevice) BarycentricCoordsSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("areBarycentricCoordsSupported"))
	return rv
}
func (c CaptureMTLDevice) GetBaseObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("baseObject"))
	return rv
}
func (c CaptureMTLDevice) BufferRobustnessSupport() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("bufferRobustnessSupport"))
	return rv
}
func (c CaptureMTLDevice) CaptureAllocatedObjects() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureAllocatedObjects"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLDevice) CaptureEventListener() metal.MTLSharedEventListener {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("captureEventListener"))
	return metal.MTLSharedEventListenerFromID(objc.ID(rv))
}
func (c CaptureMTLDevice) CommandBufferErrorOptions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("commandBufferErrorOptions"))
	return rv
}
func (c CaptureMTLDevice) SetCommandBufferErrorOptions(value uint64) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setCommandBufferErrorOptions:"), value)
}
func (c CaptureMTLDevice) CommandQueueLimit() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("commandQueueLimit"))
	return rv
}
func (c CaptureMTLDevice) ComputeFunctionCopyIndirectCommandBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("computeFunctionCopyIndirectCommandBuffer"))
	return rv
}
func (c CaptureMTLDevice) ComputePipelineCopyBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("computePipelineCopyBuffer"))
	return rv
}
func (c CaptureMTLDevice) ComputePipelineCopyIndirectCommandBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("computePipelineCopyIndirectCommandBuffer"))
	return rv
}
func (c CaptureMTLDevice) CounterSets() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("counterSets"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (c CaptureMTLDevice) CurrentAllocatedSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("currentAllocatedSize"))
	return rv
}
func (c CaptureMTLDevice) CurrentCommandQueueCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("currentCommandQueueCount"))
	return rv
}
func (c CaptureMTLDevice) CurrentPerformanceState() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("currentPerformanceState"))
	return rv
}
func (c CaptureMTLDevice) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDevice) DedicatedMemorySize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("dedicatedMemorySize"))
	return rv
}
func (c CaptureMTLDevice) DefaultTextureWriteRoundingMode() int64 {
	rv := objc.SendIfResponds[int64](c.ID, objc.Sel("defaultTextureWriteRoundingMode"))
	return rv
}
func (c CaptureMTLDevice) IsDepth24Stencil8PixelFormatSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isDepth24Stencil8PixelFormatSupported"))
	return rv
}
func (c CaptureMTLDevice) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDevice) DeviceCreationFlags() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("deviceCreationFlags"))
	return rv
}
func (c CaptureMTLDevice) DeviceLinearReadOnlyTextureAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("deviceLinearReadOnlyTextureAlignmentBytes"))
	return rv
}
func (c CaptureMTLDevice) DeviceLinearTextureAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("deviceLinearTextureAlignmentBytes"))
	return rv
}
func (c CaptureMTLDevice) DispatchGroup() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("dispatchGroup"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (c CaptureMTLDevice) DoubleFPConfig() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("doubleFPConfig"))
	return rv
}
func (c CaptureMTLDevice) Downloader() IGTResourceDownloader {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("downloader"))
	return GTResourceDownloaderFromID(objc.ID(rv))
}
func (c CaptureMTLDevice) FeatureProfile() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("featureProfile"))
	return rv
}
func (c CaptureMTLDevice) FeatureQueries() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("featureQueries"))
	return rv
}
func (c CaptureMTLDevice) IsFloat32FilteringSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isFloat32FilteringSupported"))
	return rv
}
func (c CaptureMTLDevice) IsFramebufferReadSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isFramebufferReadSupported"))
	return rv
}
func (c CaptureMTLDevice) GenericAddressSpaceDispatchInfo() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("genericAddressSpaceDispatchInfo"))
	return rv
}
func (c CaptureMTLDevice) GpuAssertionsEnabled() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("areGPUAssertionsEnabled"))
	return rv
}
func (c CaptureMTLDevice) SetGPUAssertionsEnabled(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setGPUAssertionsEnabled:"), value)
}
func (c CaptureMTLDevice) HalfFPConfig() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("halfFPConfig"))
	return rv
}
func (c CaptureMTLDevice) Harvester() GTResourceHarvesterRef {
	rv := objc.SendIfResponds[GTResourceHarvesterRef](c.ID, objc.Sel("harvester"))
	return GTResourceHarvesterRef(rv)
}
func (c CaptureMTLDevice) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CaptureMTLDevice) IsHeadless() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isHeadless"))
	return rv
}
func (c CaptureMTLDevice) IndirectArgumentBufferCapabilities() IndirectArgumentBufferCapabilities {
	rv := objc.SendIfResponds[IndirectArgumentBufferCapabilities](c.ID, objc.Sel("indirectArgumentBufferCapabilities"))
	return IndirectArgumentBufferCapabilities(rv)
}
func (c CaptureMTLDevice) IosurfaceReadOnlyTextureAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("iosurfaceReadOnlyTextureAlignmentBytes"))
	return rv
}
func (c CaptureMTLDevice) IosurfaceTextureAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("iosurfaceTextureAlignmentBytes"))
	return rv
}
func (c CaptureMTLDevice) IsLargeMRTSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isLargeMRTSupported"))
	return rv
}
func (c CaptureMTLDevice) LatestSupportedGenericBVHVersion() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("latestSupportedGenericBVHVersion"))
	return rv
}
func (c CaptureMTLDevice) Limits() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("limits"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) LinearTextureAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("linearTextureAlignmentBytes"))
	return rv
}
func (c CaptureMTLDevice) LinearTextureArrayAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("linearTextureArrayAlignmentBytes"))
	return rv
}
func (c CaptureMTLDevice) LinearTextureArrayAlignmentSlice() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("linearTextureArrayAlignmentSlice"))
	return rv
}
func (c CaptureMTLDevice) LlvmVersion() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("llvmVersion"))
	return rv
}
func (c CaptureMTLDevice) Location() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("location"))
	return rv
}
func (c CaptureMTLDevice) LocationNumber() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("locationNumber"))
	return rv
}
func (c CaptureMTLDevice) IsLowPower() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isLowPower"))
	return rv
}
func (c CaptureMTLDevice) IsMagicMipmapSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isMagicMipmapSupported"))
	return rv
}
func (c CaptureMTLDevice) MaxAccelerationStructureLevels() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxAccelerationStructureLevels"))
	return rv
}
func (c CaptureMTLDevice) MaxAccelerationStructureTraversalDepth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxAccelerationStructureTraversalDepth"))
	return rv
}
func (c CaptureMTLDevice) MaxArgumentBufferSamplerCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxArgumentBufferSamplerCount"))
	return rv
}
func (c CaptureMTLDevice) MaxBufferLength() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxBufferLength"))
	return rv
}
func (c CaptureMTLDevice) MaxColorAttachments() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxColorAttachments"))
	return rv
}
func (c CaptureMTLDevice) MaxComputeAttributes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxComputeAttributes"))
	return rv
}
func (c CaptureMTLDevice) MaxComputeBuffers() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxComputeBuffers"))
	return rv
}
func (c CaptureMTLDevice) MaxComputeInlineDataSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxComputeInlineDataSize"))
	return rv
}
func (c CaptureMTLDevice) MaxComputeLocalMemorySizes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxComputeLocalMemorySizes"))
	return rv
}
func (c CaptureMTLDevice) MaxComputeSamplers() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxComputeSamplers"))
	return rv
}
func (c CaptureMTLDevice) MaxComputeTextures() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxComputeTextures"))
	return rv
}
func (c CaptureMTLDevice) MaxComputeThreadgroupMemory() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxComputeThreadgroupMemory"))
	return rv
}
func (c CaptureMTLDevice) MaxComputeThreadgroupMemoryAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxComputeThreadgroupMemoryAlignmentBytes"))
	return rv
}
func (c CaptureMTLDevice) MaxCustomSamplePositions() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxCustomSamplePositions"))
	return rv
}
func (c CaptureMTLDevice) MaxFenceInstances() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxFenceInstances"))
	return rv
}
func (c CaptureMTLDevice) MaxFragmentBuffers() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxFragmentBuffers"))
	return rv
}
func (c CaptureMTLDevice) MaxFragmentInlineDataSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxFragmentInlineDataSize"))
	return rv
}
func (c CaptureMTLDevice) MaxFragmentSamplers() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxFragmentSamplers"))
	return rv
}
func (c CaptureMTLDevice) MaxFragmentTextures() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxFragmentTextures"))
	return rv
}
func (c CaptureMTLDevice) MaxFramebufferStorageBits() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxFramebufferStorageBits"))
	return rv
}
func (c CaptureMTLDevice) MaxFunctionConstantIndices() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxFunctionConstantIndices"))
	return rv
}
func (c CaptureMTLDevice) MaxIOCommandsInFlight() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxIOCommandsInFlight"))
	return rv
}
func (c CaptureMTLDevice) MaxIndirectBuffers() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxIndirectBuffers"))
	return rv
}
func (c CaptureMTLDevice) MaxIndirectSamplers() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxIndirectSamplers"))
	return rv
}
func (c CaptureMTLDevice) MaxIndirectSamplersPerDevice() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxIndirectSamplersPerDevice"))
	return rv
}
func (c CaptureMTLDevice) MaxIndirectTextures() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxIndirectTextures"))
	return rv
}
func (c CaptureMTLDevice) MaxInterpolants() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxInterpolants"))
	return rv
}
func (c CaptureMTLDevice) MaxInterpolatedComponents() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxInterpolatedComponents"))
	return rv
}
func (c CaptureMTLDevice) MaxLineWidth() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("maxLineWidth"))
	return rv
}
func (c CaptureMTLDevice) MaxPointSize() float32 {
	rv := objc.SendIfResponds[float32](c.ID, objc.Sel("maxPointSize"))
	return rv
}
func (c CaptureMTLDevice) MaxPredicatedNestingDepth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxPredicatedNestingDepth"))
	return rv
}
func (c CaptureMTLDevice) MaxRasterizationRateLayerCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxRasterizationRateLayerCount"))
	return rv
}
func (c CaptureMTLDevice) MaxTessellationFactor() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTessellationFactor"))
	return rv
}
func (c CaptureMTLDevice) MaxTextureBufferWidth() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTextureBufferWidth"))
	return rv
}
func (c CaptureMTLDevice) MaxTextureDepth3D() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTextureDepth3D"))
	return rv
}
func (c CaptureMTLDevice) MaxTextureDimensionCube() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTextureDimensionCube"))
	return rv
}
func (c CaptureMTLDevice) MaxTextureHeight2D() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTextureHeight2D"))
	return rv
}
func (c CaptureMTLDevice) MaxTextureHeight3D() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTextureHeight3D"))
	return rv
}
func (c CaptureMTLDevice) MaxTextureLayers() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTextureLayers"))
	return rv
}
func (c CaptureMTLDevice) MaxTextureWidth1D() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTextureWidth1D"))
	return rv
}
func (c CaptureMTLDevice) MaxTextureWidth2D() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTextureWidth2D"))
	return rv
}
func (c CaptureMTLDevice) MaxTextureWidth3D() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTextureWidth3D"))
	return rv
}
func (c CaptureMTLDevice) MaxThreadgroupMemoryLength() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxThreadgroupMemoryLength"))
	return rv
}
func (c CaptureMTLDevice) MaxTileBuffers() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTileBuffers"))
	return rv
}
func (c CaptureMTLDevice) MaxTileInlineDataSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTileInlineDataSize"))
	return rv
}
func (c CaptureMTLDevice) MaxTileSamplers() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTileSamplers"))
	return rv
}
func (c CaptureMTLDevice) MaxTileTextures() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTileTextures"))
	return rv
}
func (c CaptureMTLDevice) MaxTotalComputeThreadsPerThreadgroup() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTotalComputeThreadsPerThreadgroup"))
	return rv
}
func (c CaptureMTLDevice) MaxTransferRate() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxTransferRate"))
	return rv
}
func (c CaptureMTLDevice) MaxVertexAmplificationCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxVertexAmplificationCount"))
	return rv
}
func (c CaptureMTLDevice) MaxVertexAmplificationFactor() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxVertexAmplificationFactor"))
	return rv
}
func (c CaptureMTLDevice) MaxVertexAttributes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxVertexAttributes"))
	return rv
}
func (c CaptureMTLDevice) MaxVertexBuffers() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxVertexBuffers"))
	return rv
}
func (c CaptureMTLDevice) MaxVertexInlineDataSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxVertexInlineDataSize"))
	return rv
}
func (c CaptureMTLDevice) MaxVertexSamplers() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxVertexSamplers"))
	return rv
}
func (c CaptureMTLDevice) MaxVertexTextures() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxVertexTextures"))
	return rv
}
func (c CaptureMTLDevice) MaxViewportCount() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxViewportCount"))
	return rv
}
func (c CaptureMTLDevice) MaxVisibilityQueryOffset() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxVisibilityQueryOffset"))
	return rv
}
func (c CaptureMTLDevice) MetalAssertionsEnabled() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("metalAssertionsEnabled"))
	return rv
}
func (c CaptureMTLDevice) SetMetalAssertionsEnabled(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setMetalAssertionsEnabled:"), value)
}
func (c CaptureMTLDevice) MinBufferNoCopyAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("minBufferNoCopyAlignmentBytes"))
	return rv
}
func (c CaptureMTLDevice) MinConstantBufferAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("minConstantBufferAlignmentBytes"))
	return rv
}
func (c CaptureMTLDevice) MinTilePixels() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("minTilePixels"))
	return rv
}
func (c CaptureMTLDevice) IsMsaa32bSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isMsaa32bSupported"))
	return rv
}
func (c CaptureMTLDevice) Name() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (c CaptureMTLDevice) PeerCount() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("peerCount"))
	return rv
}
func (c CaptureMTLDevice) PeerGroupID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("peerGroupID"))
	return rv
}
func (c CaptureMTLDevice) PeerIndex() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("peerIndex"))
	return rv
}
func (c CaptureMTLDevice) IsPlacementHeapSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isPlacementHeapSupported"))
	return rv
}
func (c CaptureMTLDevice) ProgrammableSamplePositionsSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("areProgrammableSamplePositionsSupported"))
	return rv
}
func (c CaptureMTLDevice) IsQuadDataSharingSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isQuadDataSharingSupported"))
	return rv
}
func (c CaptureMTLDevice) RasterOrderGroupsSupported() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("areRasterOrderGroupsSupported"))
	return rv
}
func (c CaptureMTLDevice) ReadWriteTextureSupport() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("readWriteTextureSupport"))
	return rv
}
func (c CaptureMTLDevice) RecommendedMaxWorkingSetSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("recommendedMaxWorkingSetSize"))
	return rv
}
func (c CaptureMTLDevice) RegistryID() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("registryID"))
	return rv
}
func (c CaptureMTLDevice) IsRemovable() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isRemovable"))
	return rv
}
func (c CaptureMTLDevice) RenderFunctionCopyIndirectCommandBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("renderFunctionCopyIndirectCommandBuffer"))
	return rv
}
func (c CaptureMTLDevice) RenderPipelineCopyBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("renderPipelineCopyBuffer"))
	return rv
}
func (c CaptureMTLDevice) RenderPipelineCopyIndirectCommandBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("renderPipelineCopyIndirectCommandBuffer"))
	return rv
}
func (c CaptureMTLDevice) RequiresBFloat16Emulation() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("requiresBFloat16Emulation"))
	return rv
}
func (c CaptureMTLDevice) RequiresLegacyCompilerProcessesCount() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("requiresLegacyCompilerProcessesCount"))
	return rv
}
func (c CaptureMTLDevice) SetRequiresLegacyCompilerProcessesCount(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setRequiresLegacyCompilerProcessesCount:"), value)
}
func (c CaptureMTLDevice) RequiresRaytracingEmulation() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("requiresRaytracingEmulation"))
	return rv
}
func (c CaptureMTLDevice) SamplerReductionModeSupport() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("samplerReductionModeSupport"))
	return rv
}
func (c CaptureMTLDevice) ShaderDebugInfoCaching() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("shaderDebugInfoCaching"))
	return rv
}
func (c CaptureMTLDevice) SetShaderDebugInfoCaching(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setShaderDebugInfoCaching:"), value)
}
func (c CaptureMTLDevice) SharedMemorySize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("sharedMemorySize"))
	return rv
}
func (c CaptureMTLDevice) SingleFPConfig() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("singleFPConfig"))
	return rv
}
func (c CaptureMTLDevice) SparsePageTables() IGTMTLCaptureSparsePageTables {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("sparsePageTables"))
	return GTMTLCaptureSparsePageTablesFromID(objc.ID(rv))
}
func (c CaptureMTLDevice) SparseTexturesSupport() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("sparseTexturesSupport"))
	return rv
}
func (c CaptureMTLDevice) SparseTileSizeInBytes() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("sparseTileSizeInBytes"))
	return rv
}
func (c CaptureMTLDevice) StreamReference() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("streamReference"))
	return rv
}
func (c CaptureMTLDevice) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CaptureMTLDevice) SupportPriorityBand() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportPriorityBand"))
	return rv
}
func (c CaptureMTLDevice) SupportsDynamicLibraries() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportsDynamicLibraries"))
	return rv
}
func (c CaptureMTLDevice) SupportsNonUniformThreadgroupSize() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("supportsNonUniformThreadgroupSize"))
	return rv
}
func (c CaptureMTLDevice) IsSystemDefaultDevice() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("isSystemDefaultDevice"))
	return rv
}
func (c CaptureMTLDevice) TargetDeviceArchitecture() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("targetDeviceArchitecture"))
	return rv
}
func (c CaptureMTLDevice) TargetDeviceInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("targetDeviceInfo"))
	return objectivec.Object{ID: rv}
}
func (c CaptureMTLDevice) TraceContext() *GTTraceContext {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceContext"))
	return (*GTTraceContext)(rv)
}
func (c CaptureMTLDevice) TraceStream() *GTTraceStream {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("traceStream"))
	return (*GTTraceStream)(rv)
}
func (c CaptureMTLDevice) WritableHeapsEnabled() bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("areWritableHeapsEnabled"))
	return rv
}
func (c CaptureMTLDevice) SetWritableHeapsEnabled(value bool) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setWritableHeapsEnabled:"), value)
}

// CompileVisibleFunctionWithDescriptor is a synchronous wrapper around [CaptureMTLDevice.CompileVisibleFunctionWithDescriptorCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) CompileVisibleFunctionWithDescriptor(ctx context.Context, function objectivec.IObject, descriptor objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.CompileVisibleFunctionWithDescriptorCompletionHandler(function, descriptor, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewBufferWithBytesNoCopyLengthOptionsDeallocatorSync is a synchronous wrapper around [CaptureMTLDevice.NewBufferWithBytesNoCopyLengthOptionsDeallocator].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewBufferWithBytesNoCopyLengthOptionsDeallocatorSync(ctx context.Context, copy_ unsafe.Pointer, length uint64, options uint64) error {
	done := objcresult.New(func(*struct{}) {})
	c.NewBufferWithBytesNoCopyLengthOptionsDeallocator(copy_, length, options, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocatorSync is a synchronous wrapper around [CaptureMTLDevice.NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocatorSync(ctx context.Context, copy_ unsafe.Pointer, length uint64, options uint64, address uint64) error {
	done := objcresult.New(func(*struct{}) {})
	c.NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator(copy_, length, options, address, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// NewComputePipelineStateWithDescriptor is a synchronous wrapper around [CaptureMTLDevice.NewComputePipelineStateWithDescriptorCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewComputePipelineStateWithDescriptor(ctx context.Context, descriptor objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewComputePipelineStateWithDescriptorCompletionHandler(descriptor, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewComputePipelineStateWithDescriptorOptions is a synchronous wrapper around [CaptureMTLDevice.NewComputePipelineStateWithDescriptorOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewComputePipelineStateWithDescriptorOptions(ctx context.Context, descriptor objectivec.IObject, options uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewComputePipelineStateWithDescriptorOptionsCompletionHandler(descriptor, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewComputePipelineStateWithFunction is a synchronous wrapper around [CaptureMTLDevice.NewComputePipelineStateWithFunctionCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewComputePipelineStateWithFunction(ctx context.Context, function objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewComputePipelineStateWithFunctionCompletionHandler(function, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewComputePipelineStateWithFunctionOptions is a synchronous wrapper around [CaptureMTLDevice.NewComputePipelineStateWithFunctionOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewComputePipelineStateWithFunctionOptions(ctx context.Context, function objectivec.IObject, options uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewComputePipelineStateWithFunctionOptionsCompletionHandler(function, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewLibraryWithDescriptor is a synchronous wrapper around [CaptureMTLDevice.NewLibraryWithDescriptorCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewLibraryWithDescriptor(ctx context.Context, descriptor objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewLibraryWithDescriptorCompletionHandler(descriptor, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewLibraryWithSourceOptions is a synchronous wrapper around [CaptureMTLDevice.NewLibraryWithSourceOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewLibraryWithSourceOptions(ctx context.Context, source objectivec.IObject, options objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewLibraryWithSourceOptionsCompletionHandler(source, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewLibraryWithStitchedDescriptor is a synchronous wrapper around [CaptureMTLDevice.NewLibraryWithStitchedDescriptorCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewLibraryWithStitchedDescriptor(ctx context.Context, descriptor objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewLibraryWithStitchedDescriptorCompletionHandler(descriptor, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewPrecompiledComputePipelineStateWithDescriptorOptionsPipelineCache is a synchronous wrapper around [CaptureMTLDevice.NewPrecompiledComputePipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewPrecompiledComputePipelineStateWithDescriptorOptionsPipelineCache(ctx context.Context, descriptor objectivec.IObject, options uint64, cache objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewPrecompiledComputePipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler(descriptor, options, cache, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewPrecompiledRenderPipelineStateWithDescriptorOptionsPipelineCache is a synchronous wrapper around [CaptureMTLDevice.NewPrecompiledRenderPipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewPrecompiledRenderPipelineStateWithDescriptorOptionsPipelineCache(ctx context.Context, descriptor objectivec.IObject, options uint64, cache objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewPrecompiledRenderPipelineStateWithDescriptorOptionsPipelineCacheCompletionHandler(descriptor, options, cache, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewRenderPipelineStateWithDescriptor is a synchronous wrapper around [CaptureMTLDevice.NewRenderPipelineStateWithDescriptorCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewRenderPipelineStateWithDescriptor(ctx context.Context, descriptor objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewRenderPipelineStateWithDescriptorCompletionHandler(descriptor, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewRenderPipelineStateWithDescriptorOptions is a synchronous wrapper around [CaptureMTLDevice.NewRenderPipelineStateWithDescriptorOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewRenderPipelineStateWithDescriptorOptions(ctx context.Context, descriptor objectivec.IObject, options uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewRenderPipelineStateWithDescriptorOptionsCompletionHandler(descriptor, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewRenderPipelineStateWithMeshDescriptor is a synchronous wrapper around [CaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewRenderPipelineStateWithMeshDescriptor(ctx context.Context, descriptor objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewRenderPipelineStateWithMeshDescriptorCompletionHandler(descriptor, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewRenderPipelineStateWithMeshDescriptorOptions is a synchronous wrapper around [CaptureMTLDevice.NewRenderPipelineStateWithMeshDescriptorOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewRenderPipelineStateWithMeshDescriptorOptions(ctx context.Context, descriptor objectivec.IObject, options uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewRenderPipelineStateWithMeshDescriptorOptionsCompletionHandler(descriptor, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewRenderPipelineStateWithTileDescriptor is a synchronous wrapper around [CaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewRenderPipelineStateWithTileDescriptor(ctx context.Context, descriptor objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewRenderPipelineStateWithTileDescriptorCompletionHandler(descriptor, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewRenderPipelineStateWithTileDescriptorOptions is a synchronous wrapper around [CaptureMTLDevice.NewRenderPipelineStateWithTileDescriptorOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewRenderPipelineStateWithTileDescriptorOptions(ctx context.Context, descriptor objectivec.IObject, options uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	c.NewRenderPipelineStateWithTileDescriptorOptionsCompletionHandler(descriptor, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// NewTextureWithBytesNoCopyLengthDescriptorDeallocatorSync is a synchronous wrapper around [CaptureMTLDevice.NewTextureWithBytesNoCopyLengthDescriptorDeallocator].
// It blocks until the completion handler fires or the context is cancelled.
func (c CaptureMTLDevice) NewTextureWithBytesNoCopyLengthDescriptorDeallocatorSync(ctx context.Context, copy_ unsafe.Pointer, length uint64, descriptor objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	c.NewTextureWithBytesNoCopyLengthDescriptorDeallocator(copy_, length, descriptor, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
