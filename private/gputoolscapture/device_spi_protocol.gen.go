// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLDeviceSPI protocol.
type MTLDeviceSPI interface {
	objectivec.IObject

	// GPUBVHBuilder protocol.
	GPUBVHBuilder() objectivec.IObject

	// _deviceWrapper protocol.
	_deviceWrapper() objectivec.IObject

	// _registerInterestNotification protocol.
	_registerInterestNotification() bool

	// _removeRequested protocol.
	_removeRequested()

	// _setDeviceWrapper protocol.
	_setDeviceWrapper(wrapper objectivec.IObject)

	// _wasRemoved protocol.
	_wasRemoved()

	// AcceleratorPort protocol.
	AcceleratorPort() uint32

	// AllowLibrariesFromOtherPlatforms protocol.
	AllowLibrariesFromOtherPlatforms()

	// AreGPUAssertionsEnabled protocol.
	AreGPUAssertionsEnabled() bool

	// AreWritableHeapsEnabled protocol.
	AreWritableHeapsEnabled() bool

	// BufferRobustnessSupport protocol.
	BufferRobustnessSupport() uint64

	// CommandBufferErrorOptions protocol.
	CommandBufferErrorOptions() uint64

	// CommandQueueLimit protocol.
	CommandQueueLimit() uint64

	// CompileVisibleFunctionWithDescriptorCompletionHandler protocol.
	CompileVisibleFunctionWithDescriptorCompletionHandler(function objectivec.IObject, descriptor objectivec.IObject, handler ErrorHandler)

	// CompileVisibleFunctionWithDescriptorDestinationBinaryArchiveError protocol.
	CompileVisibleFunctionWithDescriptorDestinationBinaryArchiveError(function objectivec.IObject, descriptor objectivec.IObject, archive objectivec.IObject) error

	// CompileVisibleFunctionWithDescriptorError protocol.
	CompileVisibleFunctionWithDescriptorError(function objectivec.IObject, descriptor objectivec.IObject) error

	// CompilerPropagatesThreadPriority protocol.
	CompilerPropagatesThreadPriority(priority bool)

	// CopyIOSurfaceSharedTextureProperties protocol.
	CopyIOSurfaceSharedTextureProperties(properties objectivec.IObject) objectivec.IObject

	// CurrentCommandQueueCount protocol.
	CurrentCommandQueueCount() uint64

	// CurrentPerformanceState protocol.
	CurrentPerformanceState() int64

	// DedicatedMemorySize protocol.
	DedicatedMemorySize() uint64

	// DefaultCompilerProcessesCount protocol.
	DefaultCompilerProcessesCount() int32

	// DefaultTextureWriteRoundingMode protocol.
	DefaultTextureWriteRoundingMode() int64

	// DeserializeCompileTimeStatsAddToDictionary protocol.
	DeserializeCompileTimeStatsAddToDictionary(stats objectivec.IObject, dictionary objectivec.IObject)

	// DeserializeInstanceAccelerationStructureFromBytesPrimitiveAccelerationStructuresWithDescriptor protocol.
	DeserializeInstanceAccelerationStructureWithFromBytesPrimitiveAccelerationStructuresWithDescriptor(structure objectivec.IObject, bytes unsafe.Pointer, structures objectivec.IObject, descriptor objectivec.IObject)

	// DeserializeInstanceAccelerationStructureFromBytesPrimitiveAccelerationStructuresWithDescriptor protocol.
	DeserializeInstanceAccelerationStructureFromBytesPrimitiveAccelerationStructuresWithDescriptor(bytes unsafe.Pointer, structures objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject

	// DeserializePrimitiveAccelerationStructureFromBytesWithDescriptor protocol.
	DeserializePrimitiveAccelerationStructureWithFromBytesWithDescriptor(structure objectivec.IObject, bytes unsafe.Pointer, descriptor objectivec.IObject)

	// DeserializePrimitiveAccelerationStructureFromBytesWithDescriptor protocol.
	DeserializePrimitiveAccelerationStructureFromBytesWithDescriptor(bytes unsafe.Pointer, descriptor objectivec.IObject) objectivec.IObject

	// DeviceCreationFlags protocol.
	DeviceCreationFlags() uint64

	// DeviceLinearReadOnlyTextureAlignmentBytes protocol.
	DeviceLinearReadOnlyTextureAlignmentBytes() uint64

	// DeviceLinearTextureAlignmentBytes protocol.
	DeviceLinearTextureAlignmentBytes() uint64

	// DeviceOrFeatureProfileSupportsFeatureSet protocol.
	DeviceOrFeatureProfileSupportsFeatureSet(set uint64) bool

	// DeviceSupportsFeatureSet protocol.
	DeviceSupportsFeatureSet(set uint64) bool

	// DoubleFPConfig protocol.
	DoubleFPConfig() uint64

	// EndCollectingPipelineDescriptors protocol.
	EndCollectingPipelineDescriptors() objectivec.IObject

	// FamilyName protocol.
	FamilyName() objectivec.IObject

	// FeatureProfile protocol.
	FeatureProfile() uint64

	// FeatureQueries protocol.
	FeatureQueries() objectivec.IObject

	// FunctionHandleWithBinaryFunction protocol.
	FunctionHandleWithBinaryFunction(function objectivec.IObject) objectivec.IObject

	// FunctionHandleWithFunctionResourceIndex protocol.
	FunctionHandleWithFunctionResourceIndex(function objectivec.IObject, index uint64) objectivec.IObject

	// GenericAddressSpaceDispatchInfo protocol.
	GenericAddressSpaceDispatchInfo() objectivec.IObject

	// GetBVHBuilderLock protocol.
	GetBVHBuilderLock() *OSUnfairLockS

	// GetCompilerConnectionManager protocol.
	GetCompilerConnectionManager(manager int32) uintptr

	// GetMostCompatibleArchitecture protocol.
	GetMostCompatibleArchitecture(architecture objectivec.IObject) objectivec.IObject

	// GetRawBVHBuilderPtr protocol.
	GetRawBVHBuilderPtr() objectivec.IObject

	// GetShaderCacheKeys protocol.
	GetShaderCacheKeys() unsafe.Pointer

	// GetSurfaceModeWidthHeightForId protocol.
	GetSurfaceModeWidthHeightForId(mode *uint64, width *uint32, height *uint32, id uint32) int32

	// HalfFPConfig protocol.
	HalfFPConfig() uint64

	// IndirectArgumentBufferCapabilities protocol.
	IndirectArgumentBufferCapabilities() IndirectArgumentBufferCapabilities

	// IndirectArgumentBufferDecodingData protocol.
	IndirectArgumentBufferDecodingData() objectivec.IObject

	// IosurfaceReadOnlyTextureAlignmentBytes protocol.
	IosurfaceReadOnlyTextureAlignmentBytes() uint64

	// IosurfaceTextureAlignmentBytes protocol.
	IosurfaceTextureAlignmentBytes() uint64

	// IsASTCPixelFormatsSupported protocol.
	IsASTCPixelFormatsSupported() bool

	// IsAnisoSampleFixSupported protocol.
	IsAnisoSampleFixSupported() bool

	// IsBCTextureCompressionSupported protocol.
	IsBCTextureCompressionSupported() bool

	// IsClampToHalfBorderSupported protocol.
	IsClampToHalfBorderSupported() bool

	// IsCustomBorderColorSupported protocol.
	IsCustomBorderColorSupported() bool

	// IsFixedLinePointFillDepthGradientSupported protocol.
	IsFixedLinePointFillDepthGradientSupported() bool

	// IsFloat32FilteringSupported protocol.
	IsFloat32FilteringSupported() bool

	// IsFramebufferReadSupported protocol.
	IsFramebufferReadSupported() bool

	// IsLargeMRTSupported protocol.
	IsLargeMRTSupported() bool

	// IsMagicMipmapSupported protocol.
	IsMagicMipmapSupported() bool

	// IsMsaa32bSupported protocol.
	IsMsaa32bSupported() bool

	// IsPlacementHeapSupported protocol.
	IsPlacementHeapSupported() bool

	// IsQuadDataSharingSupported protocol.
	IsQuadDataSharingSupported() bool

	// IsRGB10A2GammaSupported protocol.
	IsRGB10A2GammaSupported() bool

	// IsRTZRoundingSupported protocol.
	IsRTZRoundingSupported() bool

	// IsSystemDefaultDevice protocol.
	IsSystemDefaultDevice() bool

	// IsVendorSliceCompatibleWithDeploymentTargetPlatformSdkVersionCompilerPluginVersion protocol.
	IsVendorSliceCompatibleWithDeploymentTargetPlatformSdkVersionCompilerPluginVersion(target uint32, platform uint32, version uint32, version2 uint32) bool

	// LatestSupportedGenericBVHVersion protocol.
	LatestSupportedGenericBVHVersion() uint64

	// Limits protocol.
	Limits() unsafe.Pointer

	// LinearTextureAlignmentBytes protocol.
	LinearTextureAlignmentBytes() uint64

	// LinearTextureArrayAlignmentBytes protocol.
	LinearTextureArrayAlignmentBytes() uint64

	// LinearTextureArrayAlignmentSlice protocol.
	LinearTextureArrayAlignmentSlice() uint64

	// LlvmVersion protocol.
	LlvmVersion() int32

	// LoadDynamicLibrariesForComputeDescriptorError protocol.
	LoadDynamicLibrariesForComputeDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// LoadDynamicLibrariesForComputeDescriptorOptionsError protocol.
	LoadDynamicLibrariesForComputeDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (objectivec.IObject, error)

	// LoadDynamicLibrariesForFunctionInsertLibrariesError protocol.
	LoadDynamicLibrariesForFunctionInsertLibrariesError(function objectivec.IObject, libraries objectivec.IObject) (objectivec.IObject, error)

	// LoadDynamicLibrariesForFunctionInsertLibrariesOptionsError protocol.
	LoadDynamicLibrariesForFunctionInsertLibrariesOptionsError(function objectivec.IObject, libraries objectivec.IObject, options uint64) (objectivec.IObject, error)

	// MapShaderSampleBufferWithBufferCapacitySize protocol.
	MapShaderSampleBufferWithBufferCapacitySize(buffer unsafe.Pointer, capacity uint64, size uint64) bool

	// MaxAccelerationStructureLevels protocol.
	MaxAccelerationStructureLevels() uint64

	// MaxAccelerationStructureTraversalDepth protocol.
	MaxAccelerationStructureTraversalDepth() uint64

	// MaxColorAttachments protocol.
	MaxColorAttachments() uint64

	// MaxComputeAttributes protocol.
	MaxComputeAttributes() uint64

	// MaxComputeBuffers protocol.
	MaxComputeBuffers() uint64

	// MaxComputeInlineDataSize protocol.
	MaxComputeInlineDataSize() uint64

	// MaxComputeLocalMemorySizes protocol.
	MaxComputeLocalMemorySizes() uint64

	// MaxComputeSamplers protocol.
	MaxComputeSamplers() uint64

	// MaxComputeTextures protocol.
	MaxComputeTextures() uint64

	// MaxComputeThreadgroupMemory protocol.
	MaxComputeThreadgroupMemory() uint64

	// MaxComputeThreadgroupMemoryAlignmentBytes protocol.
	MaxComputeThreadgroupMemoryAlignmentBytes() uint64

	// MaxConcurrentExecutingCompilationTasks protocol.
	MaxConcurrentExecutingCompilationTasks() uint64

	// MaxConstantBufferArguments protocol.
	MaxConstantBufferArguments() uint64

	// MaxCustomSamplePositions protocol.
	MaxCustomSamplePositions() uint64

	// MaxFenceInstances protocol.
	MaxFenceInstances() uint64

	// MaxFragmentBuffers protocol.
	MaxFragmentBuffers() uint64

	// MaxFragmentInlineDataSize protocol.
	MaxFragmentInlineDataSize() uint64

	// MaxFragmentSamplers protocol.
	MaxFragmentSamplers() uint64

	// MaxFragmentTextures protocol.
	MaxFragmentTextures() uint64

	// MaxFramebufferStorageBits protocol.
	MaxFramebufferStorageBits() uint64

	// MaxFunctionConstantIndices protocol.
	MaxFunctionConstantIndices() uint64

	// MaxIOCommandsInFlight protocol.
	MaxIOCommandsInFlight() uint64

	// MaxIndirectBuffers protocol.
	MaxIndirectBuffers() uint64

	// MaxIndirectSamplers protocol.
	MaxIndirectSamplers() uint64

	// MaxIndirectSamplersPerDevice protocol.
	MaxIndirectSamplersPerDevice() uint64

	// MaxIndirectTextures protocol.
	MaxIndirectTextures() uint64

	// MaxInterpolants protocol.
	MaxInterpolants() uint64

	// MaxInterpolatedComponents protocol.
	MaxInterpolatedComponents() uint64

	// MaxLineWidth protocol.
	MaxLineWidth() float32

	// MaxPointSize protocol.
	MaxPointSize() float32

	// MaxPredicatedNestingDepth protocol.
	MaxPredicatedNestingDepth() uint64

	// MaxRasterizationRateLayerCount protocol.
	MaxRasterizationRateLayerCount() uint64

	// MaxTessellationFactor protocol.
	MaxTessellationFactor() uint64

	// MaxTextureBufferWidth protocol.
	MaxTextureBufferWidth() uint64

	// MaxTextureDepth3D protocol.
	MaxTextureDepth3D() uint64

	// MaxTextureDimensionCube protocol.
	MaxTextureDimensionCube() uint64

	// MaxTextureHeight2D protocol.
	MaxTextureHeight2D() uint64

	// MaxTextureHeight3D protocol.
	MaxTextureHeight3D() uint64

	// MaxTextureLayers protocol.
	MaxTextureLayers() uint64

	// MaxTextureWidth1D protocol.
	MaxTextureWidth1D() uint64

	// MaxTextureWidth2D protocol.
	MaxTextureWidth2D() uint64

	// MaxTextureWidth3D protocol.
	MaxTextureWidth3D() uint64

	// MaxTileBuffers protocol.
	MaxTileBuffers() uint64

	// MaxTileInlineDataSize protocol.
	MaxTileInlineDataSize() uint64

	// MaxTileSamplers protocol.
	MaxTileSamplers() uint64

	// MaxTileTextures protocol.
	MaxTileTextures() uint64

	// MaxTotalComputeThreadsPerThreadgroup protocol.
	MaxTotalComputeThreadsPerThreadgroup() uint64

	// MaxVertexAmplificationCount protocol.
	MaxVertexAmplificationCount() uint64

	// MaxVertexAmplificationFactor protocol.
	MaxVertexAmplificationFactor() uint64

	// MaxVertexAttributes protocol.
	MaxVertexAttributes() uint64

	// MaxVertexBuffers protocol.
	MaxVertexBuffers() uint64

	// MaxVertexInlineDataSize protocol.
	MaxVertexInlineDataSize() uint64

	// MaxVertexSamplers protocol.
	MaxVertexSamplers() uint64

	// MaxVertexTextures protocol.
	MaxVertexTextures() uint64

	// MaxViewportCount protocol.
	MaxViewportCount() uint64

	// MaxVisibilityQueryOffset protocol.
	MaxVisibilityQueryOffset() uint64

	// MaximumCompilerProcessesCount protocol.
	MaximumCompilerProcessesCount() int32

	// MaximumComputeSubstreams protocol.
	MaximumComputeSubstreams() uint32

	// MetalAssertionsEnabled protocol.
	MetalAssertionsEnabled() bool

	// MinBufferNoCopyAlignmentBytes protocol.
	MinBufferNoCopyAlignmentBytes() uint64

	// MinConstantBufferAlignmentBytes protocol.
	MinConstantBufferAlignmentBytes() uint64

	// MinLinearTextureAlignmentForPixelFormat protocol.
	MinLinearTextureAlignmentForPixelFormat(format uint64) uint64

	// MinLinearTextureBaseAddressAlignmentForDescriptor protocol.
	MinLinearTextureBaseAddressAlignmentForDescriptor(descriptor objectivec.IObject) uint64

	// MinLinearTexturePitchAlignmentForDescriptorMustMatchExactly protocol.
	MinLinearTexturePitchAlignmentForDescriptorMustMatchExactly(descriptor objectivec.IObject, exactly *uint64) uint64

	// MinTilePixels protocol.
	MinTilePixels() uint64

	// MotionEstimatorCapabilities protocol.
	MotionEstimatorCapabilities() objectivec.IObject

	// MtlTensorFromGpuResourceID protocol.
	MtlTensorFromGpuResourceID(id metal.MTLResourceID) objectivec.IObject

	// NewAccelerationStructureWithBufferOffset protocol.
	NewAccelerationStructureWithBufferOffset(buffer objectivec.IObject, offset uint64) objectivec.IObject

	// NewAccelerationStructureWithBufferOffsetResourceIndex protocol.
	NewAccelerationStructureWithBufferOffsetResourceIndex(buffer objectivec.IObject, offset uint64, index uint64) objectivec.IObject

	// NewAccelerationStructureWithSizeResourceIndex protocol.
	NewAccelerationStructureWithSizeResourceIndex(size uint64, index uint64) objectivec.IObject

	// NewAccelerationStructureWithSizeWithDescriptor protocol.
	NewAccelerationStructureWithSizeWithDescriptor(size uint64, descriptor objectivec.IObject) objectivec.IObject

	// NewArgumentEncoderWithLayout protocol.
	NewArgumentEncoderWithLayout(layout objectivec.IObject) objectivec.IObject

	// NewBinaryArchiveWithDescriptorError protocol.
	NewBinaryArchiveWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewBinaryLibraryWithOptionsUrlError protocol.
	NewBinaryLibraryWithOptionsUrlError(options uint64, url foundation.NSURL) (objectivec.IObject, error)

	// NewBufferWithBytesLengthOptionsGpuAddress protocol.
	NewBufferWithBytesLengthOptionsGpuAddress(bytes []byte, options uint64, address uint64) objectivec.IObject

	// NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator protocol.
	NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator(copy_ unsafe.Pointer, length uint64, options uint64, address uint64, deallocator UnsafePointerUint64Handler) objectivec.IObject

	// NewBufferWithDescriptor protocol.
	NewBufferWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewBufferWithIOSurface protocol.
	NewBufferWithIOSurface(iOSurface iosurface.IOSurfaceRef) objectivec.IObject

	// NewBufferWithLengthOptionsGpuAddress protocol.
	NewBufferWithLengthOptionsGpuAddress(length uint64, options uint64, address uint64) objectivec.IObject

	// NewCommandQueueWithDescriptor protocol.
	NewCommandQueueWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewComputePipelineDescriptorWithSerializedDataDeserializationContext protocol.
	NewComputePipelineDescriptorWithSerializedDataDeserializationContext(data objectivec.IObject, context objectivec.IObject) objectivec.IObject

	// NewComputePipelineStateWithDescriptorError protocol.
	NewComputePipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewComputePipelineStateWithImageFilterFunctionsSPIImageFilterFunctionInfoError protocol.
	NewComputePipelineStateWithImageFilterFunctionsSPIImageFilterFunctionInfoError(spi objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error)

	// NewDagStringWithGraphs protocol.
	NewDagStringWithGraphs(graphs objectivec.IObject) objectivec.IObject

	// NewDynamicLibraryComputeDescriptorError protocol.
	NewDynamicLibraryComputeDescriptorError(library objectivec.IObject, descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewDynamicLibraryError protocol.
	NewDynamicLibraryError(library objectivec.IObject) (objectivec.IObject, error)

	// NewDynamicLibraryFromURLError protocol.
	NewDynamicLibraryFromURLError(url foundation.NSURL) (objectivec.IObject, error)

	// NewDynamicLibraryWithDescriptorError protocol.
	NewDynamicLibraryWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewDynamicLibraryWithURLError protocol.
	NewDynamicLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error)

	// NewDynamicLibraryWithURLOptionsError protocol.
	NewDynamicLibraryWithURLOptionsError(url foundation.NSURL, options uint64) (objectivec.IObject, error)

	// NewEventWithOptions protocol.
	NewEventWithOptions(options int64) objectivec.IObject

	// NewFunctionWithGLCoreIRFunctionType protocol.
	NewFunctionWithGLCoreIRFunctionType(ir unsafe.Pointer, type_ uint64) objectivec.IObject

	// NewFunctionWithGLCoreIRInputsDescriptionFunctionType protocol.
	NewFunctionWithGLCoreIRInputsDescriptionFunctionType(ir unsafe.Pointer, description objectivec.IObject, type_ uint64) objectivec.IObject

	// NewFunctionWithGLESIRFunctionType protocol.
	NewFunctionWithGLESIRFunctionType(glesir unsafe.Pointer, type_ uint64) objectivec.IObject

	// NewFunctionWithGLESIRInputsDescriptionFunctionType protocol.
	NewFunctionWithGLESIRInputsDescriptionFunctionType(glesir unsafe.Pointer, description objectivec.IObject, type_ uint64) objectivec.IObject

	// NewFunctionWithGLIRFunctionType protocol.
	NewFunctionWithGLIRFunctionType(glir unsafe.Pointer, type_ uint64) objectivec.IObject

	// NewFunctionWithGLIRInputsDescriptionFunctionType protocol.
	NewFunctionWithGLIRInputsDescriptionFunctionType(glir unsafe.Pointer, description objectivec.IObject, type_ uint64) objectivec.IObject

	// NewGLDrawable protocol.
	NewGLDrawable() objectivec.IObject

	// NewIndirectArgumentBufferLayoutWithStructType protocol.
	NewIndirectArgumentBufferLayoutWithStructType(type_ objectivec.IObject) objectivec.IObject

	// NewIndirectArgumentEncoderWithArguments protocol.
	NewIndirectArgumentEncoderWithArguments(arguments objectivec.IObject) objectivec.IObject

	// NewIndirectArgumentEncoderWithLayout protocol.
	NewIndirectArgumentEncoderWithLayout(layout objectivec.IObject) objectivec.IObject

	// NewIndirectCommandBufferWithDescriptorMaxCountOptions protocol.
	NewIndirectCommandBufferWithDescriptorMaxCountOptions(descriptor objectivec.IObject, count uint64, options uint64) objectivec.IObject

	// NewIndirectComputeCommandEncoderWithBuffer protocol.
	NewIndirectComputeCommandEncoderWithBuffer(buffer objectivec.IObject) objectivec.IObject

	// NewIndirectRenderCommandEncoderWithBuffer protocol.
	NewIndirectRenderCommandEncoderWithBuffer(buffer objectivec.IObject) objectivec.IObject

	// NewIntersectionFunctionTableWithDescriptor protocol.
	NewIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewLateEvalEvent protocol.
	NewLateEvalEvent() objectivec.IObject

	// NewLibraryWithCIFiltersImageFilterFunctionInfoError protocol.
	NewLibraryWithCIFiltersImageFilterFunctionInfoError(cIFilters objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error)

	// NewLibraryWithCIFiltersForComputePipelineImageFilterFunctionInfoError protocol.
	NewLibraryWithCIFiltersForComputePipelineImageFilterFunctionInfoError(pipeline objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error)

	// NewLibraryWithDAGFunctionsError protocol.
	NewLibraryWithDAGFunctionsError(dag objectivec.IObject, functions objectivec.IObject) (objectivec.IObject, error)

	// NewLibraryWithDescriptorError protocol.
	NewLibraryWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewLibraryWithDescriptorSPIError protocol.
	NewLibraryWithDescriptorSPIError(spi objectivec.IObject) (objectivec.IObject, error)

	// NewLibraryWithGraphsFunctionsError protocol.
	NewLibraryWithGraphsFunctionsError(graphs objectivec.IObject, functions objectivec.IObject) (objectivec.IObject, error)

	// NewLibraryWithGraphsSPIFunctionsError protocol.
	NewLibraryWithGraphsSPIFunctionsError(spi objectivec.IObject, functions objectivec.IObject) (objectivec.IObject, error)

	// NewLibraryWithImageFilterFunctionsSPIImageFilterFunctionInfoError protocol.
	NewLibraryWithImageFilterFunctionsSPIImageFilterFunctionInfoError(spi objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error)

	// NewLibraryWithMPSGraphPackageURLNameError protocol.
	NewLibraryWithMPSGraphPackageURLNameError(url foundation.NSURL, name objectivec.IObject) (objectivec.IObject, error)

	// NewLibraryWithStitchedDescriptorSPIError protocol.
	NewLibraryWithStitchedDescriptorSPIError(spi objectivec.IObject) (objectivec.IObject, error)

	// NewMotionEstimationPipelineWithDescriptor protocol.
	NewMotionEstimationPipelineWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewPerformanceStateAssertionError protocol.
	NewPerformanceStateAssertionError(assertion int64) (objectivec.IObject, error)

	// NewPipelineLibraryWithFilePathError protocol.
	NewPipelineLibraryWithFilePathError(path objectivec.IObject) (objectivec.IObject, error)

	// NewProfileWithExecutionSize protocol.
	NewProfileWithExecutionSize(size uint64) objectivec.IObject

	// NewRasterizationRateMapWithDescriptor protocol.
	NewRasterizationRateMapWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewRenderPipelineDescriptorWithSerializedDataDeserializationContext protocol.
	NewRenderPipelineDescriptorWithSerializedDataDeserializationContext(data objectivec.IObject, context objectivec.IObject) objectivec.IObject

	// NewRenderPipelineStateWithMeshDescriptorError protocol.
	NewRenderPipelineStateWithMeshDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewRenderPipelineStateWithMeshDescriptorOptionsReflectionError protocol.
	NewRenderPipelineStateWithMeshDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error)

	// NewRenderPipelineStateWithTileDescriptorError protocol.
	NewRenderPipelineStateWithTileDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewResourceGroupFromResourcesCount protocol.
	NewResourceGroupFromResourcesCount(resources []objectivec.IObject, count uint64) objectivec.IObject

	// NewSharedEventWithMachPort protocol.
	NewSharedEventWithMachPort(port uint32) objectivec.IObject

	// NewSharedEventWithOptions protocol.
	NewSharedEventWithOptions(options int64) objectivec.IObject

	// NewSharedTextureWithHandleWithResourceIndex protocol.
	NewSharedTextureWithHandleWithResourceIndex(handle objectivec.IObject, index uint64) objectivec.IObject

	// NewStructTypeWithSerializedData protocol.
	NewStructTypeWithSerializedData(data objectivec.IObject) objectivec.IObject

	// NewTextureLayoutWithDescriptorIsHeapOrBufferBacked protocol.
	NewTextureLayoutWithDescriptorIsHeapOrBufferBacked(descriptor objectivec.IObject, backed bool) objectivec.IObject

	// NewTextureWithBytesNoCopyLengthDescriptorDeallocator protocol.
	NewTextureWithBytesNoCopyLengthDescriptorDeallocator(copy_ unsafe.Pointer, length uint64, descriptor objectivec.IObject, deallocator UnsafePointerUint64Handler) objectivec.IObject

	// NewTextureWithDescriptorIosurfacePlane protocol.
	NewTextureWithDescriptorIosurfacePlane(descriptor objectivec.IObject, iosurface iosurface.IOSurfaceRef, plane uint64) objectivec.IObject

	// NewTextureWithDescriptorIosurfacePlaneSlice protocol.
	NewTextureWithDescriptorIosurfacePlaneSlice(descriptor objectivec.IObject, iosurface iosurface.IOSurfaceRef, plane uint64, slice uint64) objectivec.IObject

	// NewTextureWithSurfaceBuffer protocol.
	NewTextureWithSurfaceBuffer(surface uint64, buffer uint64) objectivec.IObject

	// NewTileRenderPipelineDescriptorWithSerializedDataDeserializationContext protocol.
	NewTileRenderPipelineDescriptorWithSerializedDataDeserializationContext(data objectivec.IObject, context objectivec.IObject) objectivec.IObject

	// NewTiledTextureWithBytesNoCopyLengthDeallocatorDescriptorOffsetBytesPerRow protocol.
	NewTiledTextureWithBytesNoCopyLengthDeallocatorDescriptorOffsetBytesPerRow(copy_ unsafe.Pointer, length uint64, deallocator UnsafePointerUint64Handler, descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject

	// NewTiledTextureWithBytesNoCopyLengthDescriptorOffsetBytesPerRow protocol.
	NewTiledTextureWithBytesNoCopyLengthDescriptorOffsetBytesPerRow(copy_ unsafe.Pointer, length uint64, descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject

	// NewVisibleFunctionTableWithDescriptor protocol.
	NewVisibleFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// OriginalDefaultCompilerProcessesCount protocol.
	OriginalDefaultCompilerProcessesCount() int32

	// OriginalThreadsPerCompilerProcess protocol.
	OriginalThreadsPerCompilerProcess() int32

	// PluginData protocol.
	PluginData() objectivec.IObject

	// ProductName protocol.
	ProductName() objectivec.IObject

	// RequiredLinearTextureBytesPerRowForDescriptor protocol.
	RequiredLinearTextureBytesPerRowForDescriptor(descriptor objectivec.IObject) uint64

	// RequiresBFloat16Emulation protocol.
	RequiresBFloat16Emulation() bool

	// RequiresLegacyCompilerProcessesCount protocol.
	RequiresLegacyCompilerProcessesCount() bool

	// RequiresMeshShaderEmulation protocol.
	RequiresMeshShaderEmulation() bool

	// RequiresRaytracingEmulation protocol.
	RequiresRaytracingEmulation() bool

	// ReserveGPUAddressRange protocol.
	ReserveGPUAddressRange(range_ foundation.NSRange) bool

	// ReserveResourceIndicesForResourceTypeIndicesIndexCount protocol.
	ReserveResourceIndicesForResourceTypeIndicesIndexCount(type_ uint64, indices *uint64, count uint64)

	// ResourcePatchingTypeForResourceType protocol.
	ResourcePatchingTypeForResourceType(type_ uint64) uint64

	// SamplerReductionModeSupport protocol.
	SamplerReductionModeSupport() uint64

	// SerializeComputePipelineDescriptor protocol.
	SerializeComputePipelineDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// SerializeRenderPipelineDescriptor protocol.
	SerializeRenderPipelineDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// SerializeStructType protocol.
	SerializeStructType(type_ objectivec.IObject) objectivec.IObject

	// SerializeStructTypeVersion protocol.
	SerializeStructTypeVersion(type_ objectivec.IObject, version uint32) objectivec.IObject

	// SerializeTileRenderPipelineDescriptor protocol.
	SerializeTileRenderPipelineDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// SetCommandBufferErrorOptions protocol.
	SetCommandBufferErrorOptions(options uint64)

	// SetCompilerProcessesCount protocol.
	SetCompilerProcessesCount(count int32) bool

	// SetGPUAssertionsEnabled protocol.
	SetGPUAssertionsEnabled(enabled bool)

	// SetIndirectArgumentBufferDecodingData protocol.
	SetIndirectArgumentBufferDecodingData(data objectivec.IObject)

	// SetMetalAssertionsEnabled protocol.
	SetMetalAssertionsEnabled(enabled bool)

	// SetPluginData protocol.
	SetPluginData(data objectivec.IObject)

	// SetRawBVHBuilderPtr protocol.
	SetRawBVHBuilderPtr(ptr objectivec.IObject)

	// SetRequiresLegacyCompilerProcessesCount protocol.
	SetRequiresLegacyCompilerProcessesCount(count bool)

	// SetShaderDebugInfoCaching protocol.
	SetShaderDebugInfoCaching(caching bool)

	// SetWritableHeapsEnabled protocol.
	SetWritableHeapsEnabled(enabled bool)

	// SetupMPSFunctionTable protocol.
	SetupMPSFunctionTable(table MPSFunctionTableRef)

	// ShaderDebugInfoCaching protocol.
	ShaderDebugInfoCaching() bool

	// SharedMemorySize protocol.
	SharedMemorySize() uint64

	// SingleFPConfig protocol.
	SingleFPConfig() uint64

	// SparseTexturesSupport protocol.
	SparseTexturesSupport() uint64

	// StartCollectingPipelineDescriptors protocol.
	StartCollectingPipelineDescriptors()

	// StartCollectingPipelineDescriptorsUsingPrefixForNames protocol.
	StartCollectingPipelineDescriptorsUsingPrefixForNames(names objectivec.IObject)

	// SupportPriorityBand protocol.
	SupportPriorityBand() bool

	// Supports2DLinearTexArraySPI protocol.
	Supports2DLinearTexArraySPI() bool

	// Supports32BitFloatFiltering protocol.
	Supports32BitFloatFiltering() bool

	// Supports32BitMSAA protocol.
	Supports32BitMSAA() bool

	// Supports32bpcMSAATextures protocol.
	Supports32bpcMSAATextures() bool

	// Supports3DASTCTextures protocol.
	Supports3DASTCTextures() bool

	// Supports3DBCTextures protocol.
	Supports3DBCTextures() bool

	// SupportsAIRNTBinaryArchiveFunctionPointers protocol.
	SupportsAIRNTBinaryArchiveFunctionPointers() bool

	// SupportsAIRNTBinaryArchiveSpecializedFunctions protocol.
	SupportsAIRNTBinaryArchiveSpecializedFunctions() bool

	// SupportsAIRNTBinaryArchiveStitchedFunctions protocol.
	SupportsAIRNTBinaryArchiveStitchedFunctions() bool

	// SupportsASTCHDRTextureCompression protocol.
	SupportsASTCHDRTextureCompression() bool

	// SupportsASTCTextureCompression protocol.
	SupportsASTCTextureCompression() bool

	// SupportsAlphaYUVFormats protocol.
	SupportsAlphaYUVFormats() bool

	// SupportsAnisoSampleFix protocol.
	SupportsAnisoSampleFix() bool

	// SupportsArgumentBuffers protocol.
	SupportsArgumentBuffers() bool

	// SupportsArgumentBuffersTier2 protocol.
	SupportsArgumentBuffersTier2() bool

	// SupportsArrayOfSamplers protocol.
	SupportsArrayOfSamplers() bool

	// SupportsArrayOfTextures protocol.
	SupportsArrayOfTextures() bool

	// SupportsAtomicFloat protocol.
	SupportsAtomicFloat() bool

	// SupportsAtomicUlongVoidMinMax protocol.
	SupportsAtomicUlongVoidMinMax() bool

	// SupportsAtomicWaitNotify protocol.
	SupportsAtomicWaitNotify() bool

	// SupportsBCTextureCompression protocol.
	SupportsBCTextureCompression() bool

	// SupportsBGR10A2 protocol.
	SupportsBGR10A2() bool

	// SupportsBaseVertexInstanceDrawing protocol.
	SupportsBaseVertexInstanceDrawing() bool

	// SupportsBfloat16Buffers protocol.
	SupportsBfloat16Buffers() bool

	// SupportsBfloat16Format protocol.
	SupportsBfloat16Format() bool

	// SupportsBinaryArchives protocol.
	SupportsBinaryArchives() bool

	// SupportsBinaryLibraries protocol.
	SupportsBinaryLibraries() bool

	// SupportsBlackOrWhiteSamplerBorderColors protocol.
	SupportsBlackOrWhiteSamplerBorderColors() bool

	// SupportsBufferBoundsChecking protocol.
	SupportsBufferBoundsChecking() bool

	// SupportsBufferPrefetchStatistics protocol.
	SupportsBufferPrefetchStatistics() bool

	// SupportsBufferWithAddressRanges protocol.
	SupportsBufferWithAddressRanges() bool

	// SupportsBufferWithIOSurface protocol.
	SupportsBufferWithIOSurface() bool

	// SupportsBufferlessClientStorageTexture protocol.
	SupportsBufferlessClientStorageTexture() bool

	// SupportsCMPIndirectCommandBuffers protocol.
	SupportsCMPIndirectCommandBuffers() bool

	// SupportsColorSpaceConversionMatrixSelection protocol.
	SupportsColorSpaceConversionMatrixSelection() bool

	// SupportsCombinedMSAAStoreAndResolveAction protocol.
	SupportsCombinedMSAAStoreAndResolveAction() bool

	// SupportsCommandBufferJump protocol.
	SupportsCommandBufferJump() bool

	// SupportsCommandQueueBarriers protocol.
	SupportsCommandQueueBarriers() bool

	// SupportsCompressedTextureViewSPI protocol.
	SupportsCompressedTextureViewSPI() bool

	// SupportsComputeCompressedTextureWrite protocol.
	SupportsComputeCompressedTextureWrite() bool

	// SupportsComputeMemoryBarrier protocol.
	SupportsComputeMemoryBarrier() bool

	// SupportsConcurrentComputeDispatch protocol.
	SupportsConcurrentComputeDispatch() bool

	// SupportsConditionalLoadStore protocol.
	SupportsConditionalLoadStore() bool

	// SupportsConditionalTileDispatch protocol.
	SupportsConditionalTileDispatch() bool

	// SupportsCountingOcclusionQuery protocol.
	SupportsCountingOcclusionQuery() bool

	// SupportsCustomBorderColor protocol.
	SupportsCustomBorderColor() bool

	// SupportsDeadlineProfile protocol.
	SupportsDeadlineProfile() bool

	// SupportsDepthBoundsTesting protocol.
	SupportsDepthBoundsTesting() bool

	// SupportsDepthClipMode protocol.
	SupportsDepthClipMode() bool

	// SupportsDepthClipModeClampExtended protocol.
	SupportsDepthClipModeClampExtended() bool

	// SupportsDeviceCoherency protocol.
	SupportsDeviceCoherency() bool

	// SupportsDevicePartitioning protocol.
	SupportsDevicePartitioning() bool

	// SupportsDynamicAttributeStride protocol.
	SupportsDynamicAttributeStride() bool

	// SupportsDynamicControlPointCount protocol.
	SupportsDynamicControlPointCount() bool

	// SupportsDynamicLibraries protocol.
	SupportsDynamicLibraries() bool

	// SupportsExplicitVisibilityGroups protocol.
	SupportsExplicitVisibilityGroups() bool

	// SupportsExtendedIndirectRenderCommand protocol.
	SupportsExtendedIndirectRenderCommand() bool

	// SupportsExtendedSamplerLODBiasRange protocol.
	SupportsExtendedSamplerLODBiasRange() bool

	// SupportsExtendedVertexFormats protocol.
	SupportsExtendedVertexFormats() bool

	// SupportsExtendedXR10Formats protocol.
	SupportsExtendedXR10Formats() bool

	// SupportsExtendedYUVFormats protocol.
	SupportsExtendedYUVFormats() bool

	// SupportsFP32TessFactors protocol.
	SupportsFP32TessFactors() bool

	// SupportsFP8 protocol.
	SupportsFP8() bool

	// SupportsFastMathInfNaNPropagation protocol.
	SupportsFastMathInfNaNPropagation() bool

	// SupportsFillTexture protocol.
	SupportsFillTexture() bool

	// SupportsFixedLinePointFillDepthGradient protocol.
	SupportsFixedLinePointFillDepthGradient() bool

	// SupportsFloat16BCubicFiltering protocol.
	SupportsFloat16BCubicFiltering() bool

	// SupportsFloat16InfNanFiltering protocol.
	SupportsFloat16InfNanFiltering() bool

	// SupportsForceSeamsOnCubemaps protocol.
	SupportsForceSeamsOnCubemaps() bool

	// SupportsForkJoin protocol.
	SupportsForkJoin() bool

	// SupportsFragmentBufferWrites protocol.
	SupportsFragmentBufferWrites() bool

	// SupportsFragmentOnlyEncoders protocol.
	SupportsFragmentOnlyEncoders() bool

	// SupportsFunctionPointers protocol.
	SupportsFunctionPointers() bool

	// SupportsFunctionPointersFromMesh protocol.
	SupportsFunctionPointersFromMesh() bool

	// SupportsFunctionPointersFromRender protocol.
	SupportsFunctionPointersFromRender() bool

	// SupportsGFXIndirectCommandBuffers protocol.
	SupportsGFXIndirectCommandBuffers() bool

	// SupportsGPUStatistics protocol.
	SupportsGPUStatistics() bool

	// SupportsGlobalVariableBindingInDylibs protocol.
	SupportsGlobalVariableBindingInDylibs() bool

	// SupportsGlobalVariableBindings protocol.
	SupportsGlobalVariableBindings() bool

	// SupportsGlobalVariableRelocation protocol.
	SupportsGlobalVariableRelocation() bool

	// SupportsGlobalVariableRelocationCompute protocol.
	SupportsGlobalVariableRelocationCompute() bool

	// SupportsGlobalVariableRelocationRender protocol.
	SupportsGlobalVariableRelocationRender() bool

	// SupportsHeapAccelerationStructureAllocation protocol.
	SupportsHeapAccelerationStructureAllocation() bool

	// SupportsHeapWithAddressRanges protocol.
	SupportsHeapWithAddressRanges() bool

	// SupportsIABHashForTools protocol.
	SupportsIABHashForTools() bool

	// SupportsImageBlockSampleCoverageControl protocol.
	SupportsImageBlockSampleCoverageControl() bool

	// SupportsImageBlocks protocol.
	SupportsImageBlocks() bool

	// SupportsIndirectDrawAndDispatch protocol.
	SupportsIndirectDrawAndDispatch() bool

	// SupportsIndirectStageInRegion protocol.
	SupportsIndirectStageInRegion() bool

	// SupportsIndirectTessellation protocol.
	SupportsIndirectTessellation() bool

	// SupportsIndirectTextures protocol.
	SupportsIndirectTextures() bool

	// SupportsIndirectWritableTextures protocol.
	SupportsIndirectWritableTextures() bool

	// SupportsInt64 protocol.
	SupportsInt64() bool

	// SupportsInterchangeTiled protocol.
	SupportsInterchangeTiled() bool

	// SupportsIntersectionFunctionBuffers protocol.
	SupportsIntersectionFunctionBuffers() bool

	// SupportsInvariantVertexPosition protocol.
	SupportsInvariantVertexPosition() bool

	// SupportsLargeFramebufferConfigs protocol.
	SupportsLargeFramebufferConfigs() bool

	// SupportsLateEvalEvent protocol.
	SupportsLateEvalEvent() bool

	// SupportsLayeredRendering protocol.
	SupportsLayeredRendering() bool

	// SupportsLimitedYUVFormats protocol.
	SupportsLimitedYUVFormats() bool

	// SupportsLinearTexture2DArray protocol.
	SupportsLinearTexture2DArray() bool

	// SupportsLinearTextureFromSharedBuffer protocol.
	SupportsLinearTextureFromSharedBuffer() bool

	// SupportsLossyCompression protocol.
	SupportsLossyCompression() bool

	// SupportsMSAADepthResolve protocol.
	SupportsMSAADepthResolve() bool

	// SupportsMSAADepthResolveFilter protocol.
	SupportsMSAADepthResolveFilter() bool

	// SupportsMSAAStencilResolve protocol.
	SupportsMSAAStencilResolve() bool

	// SupportsMSAAStencilResolveFilter protocol.
	SupportsMSAAStencilResolveFilter() bool

	// SupportsMTL4CommandAllocator protocol.
	SupportsMTL4CommandAllocator() bool

	// SupportsMTL4CommandQueue protocol.
	SupportsMTL4CommandQueue() bool

	// SupportsMTL4Compiler protocol.
	SupportsMTL4Compiler() bool

	// SupportsMTL4ComputeCommandEncoder protocol.
	SupportsMTL4ComputeCommandEncoder() bool

	// SupportsMTL4Counters protocol.
	SupportsMTL4Counters() bool

	// SupportsMTL4LateBoundRenderTargets protocol.
	SupportsMTL4LateBoundRenderTargets() bool

	// SupportsMTL4PSOSpecialization protocol.
	SupportsMTL4PSOSpecialization() bool

	// SupportsMTL4PlacementSparse protocol.
	SupportsMTL4PlacementSparse() bool

	// SupportsMTL4RenderCommandEncoder protocol.
	SupportsMTL4RenderCommandEncoder() bool

	// SupportsMTLTextureViewPools protocol.
	SupportsMTLTextureViewPools() bool

	// SupportsMXU protocol.
	SupportsMXU() bool

	// SupportsMXUNarrowTileSizes protocol.
	SupportsMXUNarrowTileSizes() bool

	// SupportsMachineLearningCommandEncoders protocol.
	SupportsMachineLearningCommandEncoders() bool

	// SupportsMemoryOrderAtomics protocol.
	SupportsMemoryOrderAtomics() bool

	// SupportsMemorylessRenderTargets protocol.
	SupportsMemorylessRenderTargets() bool

	// SupportsMeshRenderDynamicLibraries protocol.
	SupportsMeshRenderDynamicLibraries() bool

	// SupportsMeshShaders protocol.
	SupportsMeshShaders() bool

	// SupportsMeshShadersInICB protocol.
	SupportsMeshShadersInICB() bool

	// SupportsMipLevelsSmallerThanBlockSize protocol.
	SupportsMipLevelsSmallerThanBlockSize() bool

	// SupportsMirrorClampToEdgeSamplerMode protocol.
	SupportsMirrorClampToEdgeSamplerMode() bool

	// SupportsMultiPlaneTensors protocol.
	SupportsMultiPlaneTensors() bool

	// SupportsMutableTier1ArgumentBuffers protocol.
	SupportsMutableTier1ArgumentBuffers() bool

	// SupportsNativeHardwareFP16 protocol.
	SupportsNativeHardwareFP16() bool

	// SupportsNonPrivateDepthStencilTextures protocol.
	SupportsNonPrivateDepthStencilTextures() bool

	// SupportsNonPrivateMSAATextures protocol.
	SupportsNonPrivateMSAATextures() bool

	// SupportsNonSquareTileShaders protocol.
	SupportsNonSquareTileShaders() bool

	// SupportsNonUniformThreadgroupSize protocol.
	SupportsNonUniformThreadgroupSize() bool

	// SupportsNonZeroTextureWriteLOD protocol.
	SupportsNonZeroTextureWriteLOD() bool

	// SupportsNorm16BCubicFiltering protocol.
	SupportsNorm16BCubicFiltering() bool

	// SupportsOpenCLTextureWriteSwizzles protocol.
	SupportsOpenCLTextureWriteSwizzles() bool

	// SupportsPVRTC protocol.
	SupportsPVRTC() bool

	// SupportsPackUnpackSmallInteger protocol.
	SupportsPackUnpackSmallInteger() bool

	// SupportsPacked32TextureBufferWrites protocol.
	SupportsPacked32TextureBufferWrites() bool

	// SupportsPartialRenderMemoryBarrier protocol.
	SupportsPartialRenderMemoryBarrier() bool

	// SupportsPerPlaneCompression protocol.
	SupportsPerPlaneCompression() bool

	// SupportsPerformanceStateAssertion protocol.
	SupportsPerformanceStateAssertion() bool

	// SupportsPipelineLibraries protocol.
	SupportsPipelineLibraries() bool

	// SupportsPlacementHeaps protocol.
	SupportsPlacementHeaps() bool

	// SupportsPostDepthCoverage protocol.
	SupportsPostDepthCoverage() bool

	// SupportsPrimitiveMotionBlur protocol.
	SupportsPrimitiveMotionBlur() bool

	// SupportsPrimitiveRestartOverride protocol.
	SupportsPrimitiveRestartOverride() bool

	// SupportsPrimitiveType protocol.
	SupportsPrimitiveType(type_ uint64) bool

	// SupportsProgrammableBlending protocol.
	SupportsProgrammableBlending() bool

	// SupportsProgrammableSamplePositions protocol.
	SupportsProgrammableSamplePositions() bool

	// SupportsPublicXR10Formats protocol.
	SupportsPublicXR10Formats() bool

	// SupportsPullModelInterpolation protocol.
	SupportsPullModelInterpolation() bool

	// SupportsQuadGroup protocol.
	SupportsQuadGroup() bool

	// SupportsQuadReduction protocol.
	SupportsQuadReduction() bool

	// SupportsQuadShufflesAndBroadcast protocol.
	SupportsQuadShufflesAndBroadcast() bool

	// SupportsQueryTextureLOD protocol.
	SupportsQueryTextureLOD() bool

	// SupportsRGBA10A2Gamma protocol.
	SupportsRGBA10A2Gamma() bool

	// SupportsRGBTextureBuffers protocol.
	SupportsRGBTextureBuffers() bool

	// SupportsRTZRounding protocol.
	SupportsRTZRounding() bool

	// SupportsRasterOrderGroups protocol.
	SupportsRasterOrderGroups() bool

	// SupportsRasterOrderGroupsColorAttachment protocol.
	SupportsRasterOrderGroupsColorAttachment() bool

	// SupportsRasterizationRateMapWithLayerCount protocol.
	SupportsRasterizationRateMapWithLayerCount(count uint64) bool

	// SupportsRayTracingAccelerationStructureCPUDeserialization protocol.
	SupportsRayTracingAccelerationStructureCPUDeserialization() bool

	// SupportsRayTracingBuffersFromTables protocol.
	SupportsRayTracingBuffersFromTables() bool

	// SupportsRayTracingCurves protocol.
	SupportsRayTracingCurves() bool

	// SupportsRayTracingDirectIntersectionResultAccess protocol.
	SupportsRayTracingDirectIntersectionResultAccess() bool

	// SupportsRayTracingExtendedVertexFormats protocol.
	SupportsRayTracingExtendedVertexFormats() bool

	// SupportsRayTracingGPUTableUpdateBuffers protocol.
	SupportsRayTracingGPUTableUpdateBuffers() bool

	// SupportsRayTracingICBs protocol.
	SupportsRayTracingICBs() bool

	// SupportsRayTracingIndirectInstanceAccelerationStructureBuild protocol.
	SupportsRayTracingIndirectInstanceAccelerationStructureBuild() bool

	// SupportsRayTracingMatrixLayout protocol.
	SupportsRayTracingMatrixLayout() bool

	// SupportsRayTracingMultiLevelInstancing protocol.
	SupportsRayTracingMultiLevelInstancing() bool

	// SupportsRayTracingPerComponentMotionInterpolation protocol.
	SupportsRayTracingPerComponentMotionInterpolation() bool

	// SupportsRayTracingPerPrimitiveData protocol.
	SupportsRayTracingPerPrimitiveData() bool

	// SupportsRayTracingTraversalMetrics protocol.
	SupportsRayTracingTraversalMetrics() bool

	// SupportsRaytracingFromRender protocol.
	SupportsRaytracingFromRender() bool

	// SupportsReadWriteBufferArguments protocol.
	SupportsReadWriteBufferArguments() bool

	// SupportsReadWriteTextureArguments protocol.
	SupportsReadWriteTextureArguments() bool

	// SupportsReadWriteTextureArgumentsTier2 protocol.
	SupportsReadWriteTextureArgumentsTier2() bool

	// SupportsReadWriteTextureCubeArguments protocol.
	SupportsReadWriteTextureCubeArguments() bool

	// SupportsRelaxedTextureViewRequirements protocol.
	SupportsRelaxedTextureViewRequirements() bool

	// SupportsRenderDynamicLibraries protocol.
	SupportsRenderDynamicLibraries() bool

	// SupportsRenderMemoryBarrier protocol.
	SupportsRenderMemoryBarrier() bool

	// SupportsRenderPassWithoutRenderTarget protocol.
	SupportsRenderPassWithoutRenderTarget() bool

	// SupportsRenderTargetTextureRotation protocol.
	SupportsRenderTargetTextureRotation() bool

	// SupportsRenderTextureWrites protocol.
	SupportsRenderTextureWrites() bool

	// SupportsRenderToLinearTextures protocol.
	SupportsRenderToLinearTextures() bool

	// SupportsResourceDetachBacking protocol.
	SupportsResourceDetachBacking() bool

	// SupportsResourceHeaps protocol.
	SupportsResourceHeaps() bool

	// SupportsSIMDGroup protocol.
	SupportsSIMDGroup() bool

	// SupportsSIMDGroupMatrix protocol.
	SupportsSIMDGroupMatrix() bool

	// SupportsSIMDGroupParallelForwardProgress protocol.
	SupportsSIMDGroupParallelForwardProgress() bool

	// SupportsSIMDReduction protocol.
	SupportsSIMDReduction() bool

	// SupportsSIMDShuffleAndFill protocol.
	SupportsSIMDShuffleAndFill() bool

	// SupportsSIMDShufflesAndBroadcast protocol.
	SupportsSIMDShufflesAndBroadcast() bool

	// SupportsSRGBwrites protocol.
	SupportsSRGBwrites() bool

	// SupportsSampleCount protocol.
	SupportsSampleCount(count uint64) bool

	// SupportsSamplerAddressModeClampToHalfBorder protocol.
	SupportsSamplerAddressModeClampToHalfBorder() bool

	// SupportsSamplerCompareFunction protocol.
	SupportsSamplerCompareFunction() bool

	// SupportsSamplerReductionMode protocol.
	SupportsSamplerReductionMode() bool

	// SupportsSeparateDepthStencil protocol.
	SupportsSeparateDepthStencil() bool

	// SupportsSeparateVisibilityAndShadingRate protocol.
	SupportsSeparateVisibilityAndShadingRate() bool

	// SupportsSetThreadgroupPackingDisabled protocol.
	SupportsSetThreadgroupPackingDisabled() bool

	// SupportsShaderBarycentricCoordinates protocol.
	SupportsShaderBarycentricCoordinates() bool

	// SupportsShaderLODAverage protocol.
	SupportsShaderLODAverage() bool

	// SupportsShaderMinLODClamp protocol.
	SupportsShaderMinLODClamp() bool

	// SupportsSharedFunctionTables protocol.
	SupportsSharedFunctionTables() bool

	// SupportsSharedStorageHeapResources protocol.
	SupportsSharedStorageHeapResources() bool

	// SupportsSharedStorageTextures protocol.
	SupportsSharedStorageTextures() bool

	// SupportsSharedTextureHandles protocol.
	SupportsSharedTextureHandles() bool

	// SupportsSparseDepthAttachments protocol.
	SupportsSparseDepthAttachments() bool

	// SupportsSparseHeaps protocol.
	SupportsSparseHeaps() bool

	// SupportsSparseTextures protocol.
	SupportsSparseTextures() bool

	// SupportsStackOverflowErrorCode protocol.
	SupportsStackOverflowErrorCode() bool

	// SupportsStatefulDynamicLibraries protocol.
	SupportsStatefulDynamicLibraries() bool

	// SupportsStencilFeedback protocol.
	SupportsStencilFeedback() bool

	// SupportsStreamingCodecSignaling protocol.
	SupportsStreamingCodecSignaling() bool

	// SupportsTLS protocol.
	SupportsTLS() bool

	// SupportsTensors protocol.
	SupportsTensors() bool

	// SupportsTessellation protocol.
	SupportsTessellation() bool

	// SupportsTexture2DMultisampleArray protocol.
	SupportsTexture2DMultisampleArray() bool

	// SupportsTextureAccessPatterns protocol.
	SupportsTextureAccessPatterns() bool

	// SupportsTextureCubeArray protocol.
	SupportsTextureCubeArray() bool

	// SupportsTextureMultifetch protocol.
	SupportsTextureMultifetch() bool

	// SupportsTextureOutOfBoundsReads protocol.
	SupportsTextureOutOfBoundsReads() bool

	// SupportsTextureSwizzle protocol.
	SupportsTextureSwizzle() bool

	// SupportsTextureViewMinLOD protocol.
	SupportsTextureViewMinLOD() bool

	// SupportsTextureWriteRoundingMode protocol.
	SupportsTextureWriteRoundingMode(mode int64) bool

	// SupportsTileShaders protocol.
	SupportsTileShaders() bool

	// SupportsUnalignedVertexFetch protocol.
	SupportsUnalignedVertexFetch() bool

	// SupportsVariableRateRasterization protocol.
	SupportsVariableRateRasterization() bool

	// SupportsVertexAmplification protocol.
	SupportsVertexAmplification() bool

	// SupportsViewportAndScissorArray protocol.
	SupportsViewportAndScissorArray() bool

	// SupportsVirtualSubstreams protocol.
	SupportsVirtualSubstreams() bool

	// SupportsWritableArrayOfTextures protocol.
	SupportsWritableArrayOfTextures() bool

	// SupportsYCBCRFormats protocol.
	SupportsYCBCRFormats() bool

	// SupportsYCBCRFormats12 protocol.
	SupportsYCBCRFormats12() bool

	// SupportsYCBCRFormatsPQ protocol.
	SupportsYCBCRFormatsPQ() bool

	// SupportsYCBCRFormatsXR protocol.
	SupportsYCBCRFormatsXR() bool

	// SupportsYCBCRPackedFormats12 protocol.
	SupportsYCBCRPackedFormats12() bool

	// SupportsYCBCRPackedFormatsPQ protocol.
	SupportsYCBCRPackedFormatsPQ() bool

	// SupportsYCBCRPackedFormatsXR protocol.
	SupportsYCBCRPackedFormatsXR() bool

	// TargetDeviceArchitecture protocol.
	TargetDeviceArchitecture() objectivec.IObject

	// TargetDeviceInfo protocol.
	TargetDeviceInfo() *MTLTargetDeviceArch

	// ThreadsPerCompilerProcess protocol.
	ThreadsPerCompilerProcess() int32

	// UnloadShaderCaches protocol.
	UnloadShaderCaches()

	// UnmapShaderSampleBuffer protocol.
	UnmapShaderSampleBuffer()

	// ValidateDynamicLibraryStateError protocol.
	ValidateDynamicLibraryStateError(library objectivec.IObject, state bool) (bool, error)

	// ValidateDynamicLibraryDescriptorError protocol.
	ValidateDynamicLibraryDescriptorError(descriptor objectivec.IObject) (bool, error)

	// ValidateDynamicLibraryURLError protocol.
	ValidateDynamicLibraryURLError(url foundation.NSURL) (bool, error)

	// VendorName protocol.
	VendorName() objectivec.IObject

	// WriteMeshShaderEmulatorDataStructureHeaderMeshShaderPSOScalingFactor protocol.
	WriteMeshShaderEmulatorDataStructureHeaderMeshShaderPSOScalingFactor(header unsafe.Pointer, pso objectivec.IObject, factor uint64)
}

// MTLDeviceSPIObject wraps an existing Objective-C object that conforms to the MTLDeviceSPI protocol.
type MTLDeviceSPIObject struct {
	objectivec.Object
}

func (o MTLDeviceSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLDeviceSPIObjectFromID constructs a [MTLDeviceSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLDeviceSPIObjectFromID(id objc.ID) MTLDeviceSPIObject {
	return MTLDeviceSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLDeviceSPIObject) GPUBVHBuilder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("GPUBVHBuilder"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) _deviceWrapper() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("_deviceWrapper"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) _registerInterestNotification() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("_registerInterestNotification"))
	return rv
}
func (o MTLDeviceSPIObject) _removeRequested() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("_removeRequested"))
}
func (o MTLDeviceSPIObject) _setDeviceWrapper(wrapper objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("_setDeviceWrapper:"), wrapper)
}
func (o MTLDeviceSPIObject) _wasRemoved() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("_wasRemoved"))
}
func (o MTLDeviceSPIObject) AcceleratorPort() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("acceleratorPort"))
	return rv
}
func (o MTLDeviceSPIObject) AllowLibrariesFromOtherPlatforms() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("allowLibrariesFromOtherPlatforms"))
}
func (o MTLDeviceSPIObject) AreGPUAssertionsEnabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("areGPUAssertionsEnabled"))
	return rv
}
func (o MTLDeviceSPIObject) AreWritableHeapsEnabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("areWritableHeapsEnabled"))
	return rv
}
func (o MTLDeviceSPIObject) BufferRobustnessSupport() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("bufferRobustnessSupport"))
	return rv
}
func (o MTLDeviceSPIObject) CommandBufferErrorOptions() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("commandBufferErrorOptions"))
	return rv
}
func (o MTLDeviceSPIObject) CommandQueueLimit() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("commandQueueLimit"))
	return rv
}
func (o MTLDeviceSPIObject) CompileVisibleFunctionWithDescriptorCompletionHandler(function objectivec.IObject, descriptor objectivec.IObject, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("compileVisibleFunction:withDescriptor:completionHandler:"), function, descriptor, _block2)
}
func (o MTLDeviceSPIObject) CompileVisibleFunctionWithDescriptorDestinationBinaryArchiveError(function objectivec.IObject, descriptor objectivec.IObject, archive objectivec.IObject) error {
	if !objc.RespondsToSelector(o.ID, objc.Sel("compileVisibleFunction:withDescriptor:destinationBinaryArchive:error:")) {
		return &objc.UnrecognizedSelectorError{Selector: "compileVisibleFunction:withDescriptor:destinationBinaryArchive:error:"}
	}
	return objc.CallWithError(o.ID, objc.Sel("compileVisibleFunction:withDescriptor:destinationBinaryArchive:error:"), function, descriptor, archive)
}
func (o MTLDeviceSPIObject) CompileVisibleFunctionWithDescriptorError(function objectivec.IObject, descriptor objectivec.IObject) error {
	if !objc.RespondsToSelector(o.ID, objc.Sel("compileVisibleFunction:withDescriptor:error:")) {
		return &objc.UnrecognizedSelectorError{Selector: "compileVisibleFunction:withDescriptor:error:"}
	}
	return objc.CallWithError(o.ID, objc.Sel("compileVisibleFunction:withDescriptor:error:"), function, descriptor)
}
func (o MTLDeviceSPIObject) CompilerPropagatesThreadPriority(priority bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("compilerPropagatesThreadPriority:"), priority)
}
func (o MTLDeviceSPIObject) CopyIOSurfaceSharedTextureProperties(properties objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("copyIOSurfaceSharedTextureProperties:"), properties)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) CurrentCommandQueueCount() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("currentCommandQueueCount"))
	return rv
}
func (o MTLDeviceSPIObject) CurrentPerformanceState() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("currentPerformanceState"))
	return rv
}
func (o MTLDeviceSPIObject) DedicatedMemorySize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("dedicatedMemorySize"))
	return rv
}
func (o MTLDeviceSPIObject) DefaultCompilerProcessesCount() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("defaultCompilerProcessesCount"))
	return rv
}
func (o MTLDeviceSPIObject) DefaultTextureWriteRoundingMode() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("defaultTextureWriteRoundingMode"))
	return rv
}
func (o MTLDeviceSPIObject) DeserializeCompileTimeStatsAddToDictionary(stats objectivec.IObject, dictionary objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deserializeCompileTimeStats:addToDictionary:"), stats, dictionary)
}
func (o MTLDeviceSPIObject) DeserializeInstanceAccelerationStructureWithFromBytesPrimitiveAccelerationStructuresWithDescriptor(structure objectivec.IObject, bytes unsafe.Pointer, structures objectivec.IObject, descriptor objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deserializeInstanceAccelerationStructure:fromBytes:primitiveAccelerationStructures:withDescriptor:"), structure, bytes, structures, descriptor)
}
func (o MTLDeviceSPIObject) DeserializeInstanceAccelerationStructureFromBytesPrimitiveAccelerationStructuresWithDescriptor(bytes unsafe.Pointer, structures objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("deserializeInstanceAccelerationStructureFromBytes:primitiveAccelerationStructures:withDescriptor:"), bytes, structures, descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) DeserializePrimitiveAccelerationStructureWithFromBytesWithDescriptor(structure objectivec.IObject, bytes unsafe.Pointer, descriptor objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("deserializePrimitiveAccelerationStructure:fromBytes:withDescriptor:"), structure, bytes, descriptor)
}
func (o MTLDeviceSPIObject) DeserializePrimitiveAccelerationStructureFromBytesWithDescriptor(bytes unsafe.Pointer, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("deserializePrimitiveAccelerationStructureFromBytes:withDescriptor:"), bytes, descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) DeviceCreationFlags() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("deviceCreationFlags"))
	return rv
}
func (o MTLDeviceSPIObject) DeviceLinearReadOnlyTextureAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("deviceLinearReadOnlyTextureAlignmentBytes"))
	return rv
}
func (o MTLDeviceSPIObject) DeviceLinearTextureAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("deviceLinearTextureAlignmentBytes"))
	return rv
}
func (o MTLDeviceSPIObject) DeviceOrFeatureProfileSupportsFeatureSet(set uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("deviceOrFeatureProfileSupportsFeatureSet:"), set)
	return rv
}
func (o MTLDeviceSPIObject) DeviceSupportsFeatureSet(set uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("deviceSupportsFeatureSet:"), set)
	return rv
}
func (o MTLDeviceSPIObject) DoubleFPConfig() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("doubleFPConfig"))
	return rv
}
func (o MTLDeviceSPIObject) EndCollectingPipelineDescriptors() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("endCollectingPipelineDescriptors"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) FamilyName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("familyName"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) FeatureProfile() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("featureProfile"))
	return rv
}
func (o MTLDeviceSPIObject) FeatureQueries() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("featureQueries"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) FunctionHandleWithBinaryFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandleWithBinaryFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) FunctionHandleWithFunctionResourceIndex(function objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandleWithFunction:resourceIndex:"), function, index)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) GenericAddressSpaceDispatchInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("genericAddressSpaceDispatchInfo"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) GetBVHBuilderLock() *OSUnfairLockS {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("getBVHBuilderLock"))
	return (*OSUnfairLockS)(rv)
}
func (o MTLDeviceSPIObject) GetCompilerConnectionManager(manager int32) uintptr {
	rv := objc.SendIfResponds[uintptr](o.ID, objc.Sel("getCompilerConnectionManager:"), manager)
	return rv
}
func (o MTLDeviceSPIObject) GetMostCompatibleArchitecture(architecture objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getMostCompatibleArchitecture:"), architecture)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) GetRawBVHBuilderPtr() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getRawBVHBuilderPtr"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) GetShaderCacheKeys() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("getShaderCacheKeys"))
	return rv
}
func (o MTLDeviceSPIObject) GetSurfaceModeWidthHeightForId(mode *uint64, width *uint32, height *uint32, id uint32) int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("getSurfaceMode:width:height:forId:"), unsafe.Pointer(mode), unsafe.Pointer(width), unsafe.Pointer(height), id)
	return rv
}
func (o MTLDeviceSPIObject) HalfFPConfig() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("halfFPConfig"))
	return rv
}
func (o MTLDeviceSPIObject) IndirectArgumentBufferCapabilities() IndirectArgumentBufferCapabilities {
	rv := objc.SendIfResponds[IndirectArgumentBufferCapabilities](o.ID, objc.Sel("indirectArgumentBufferCapabilities"))
	return rv
}
func (o MTLDeviceSPIObject) IndirectArgumentBufferDecodingData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("indirectArgumentBufferDecodingData"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) IosurfaceReadOnlyTextureAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("iosurfaceReadOnlyTextureAlignmentBytes"))
	return rv
}
func (o MTLDeviceSPIObject) IosurfaceTextureAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("iosurfaceTextureAlignmentBytes"))
	return rv
}
func (o MTLDeviceSPIObject) IsASTCPixelFormatsSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isASTCPixelFormatsSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsAnisoSampleFixSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAnisoSampleFixSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsBCTextureCompressionSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isBCTextureCompressionSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsClampToHalfBorderSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isClampToHalfBorderSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsCustomBorderColorSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isCustomBorderColorSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsFixedLinePointFillDepthGradientSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isFixedLinePointFillDepthGradientSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsFloat32FilteringSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isFloat32FilteringSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsFramebufferReadSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isFramebufferReadSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsLargeMRTSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isLargeMRTSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsMagicMipmapSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isMagicMipmapSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsMsaa32bSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isMsaa32bSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsPlacementHeapSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isPlacementHeapSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsQuadDataSharingSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isQuadDataSharingSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsRGB10A2GammaSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isRGB10A2GammaSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsRTZRoundingSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isRTZRoundingSupported"))
	return rv
}
func (o MTLDeviceSPIObject) IsSystemDefaultDevice() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isSystemDefaultDevice"))
	return rv
}
func (o MTLDeviceSPIObject) IsVendorSliceCompatibleWithDeploymentTargetPlatformSdkVersionCompilerPluginVersion(target uint32, platform uint32, version uint32, version2 uint32) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isVendorSliceCompatibleWithDeploymentTarget:platform:sdkVersion:compilerPluginVersion:"), target, platform, version, version2)
	return rv
}
func (o MTLDeviceSPIObject) LatestSupportedGenericBVHVersion() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("latestSupportedGenericBVHVersion"))
	return rv
}
func (o MTLDeviceSPIObject) Limits() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("limits"))
	return rv
}
func (o MTLDeviceSPIObject) LinearTextureAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("linearTextureAlignmentBytes"))
	return rv
}
func (o MTLDeviceSPIObject) LinearTextureArrayAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("linearTextureArrayAlignmentBytes"))
	return rv
}
func (o MTLDeviceSPIObject) LinearTextureArrayAlignmentSlice() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("linearTextureArrayAlignmentSlice"))
	return rv
}
func (o MTLDeviceSPIObject) LlvmVersion() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("llvmVersion"))
	return rv
}
func (o MTLDeviceSPIObject) LoadDynamicLibrariesForComputeDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("loadDynamicLibrariesForComputeDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "loadDynamicLibrariesForComputeDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("loadDynamicLibrariesForComputeDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) LoadDynamicLibrariesForComputeDescriptorOptionsError(descriptor objectivec.IObject, options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("loadDynamicLibrariesForComputeDescriptor:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "loadDynamicLibrariesForComputeDescriptor:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("loadDynamicLibrariesForComputeDescriptor:options:error:"), descriptor, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) LoadDynamicLibrariesForFunctionInsertLibrariesError(function objectivec.IObject, libraries objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("loadDynamicLibrariesForFunction:insertLibraries:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "loadDynamicLibrariesForFunction:insertLibraries:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("loadDynamicLibrariesForFunction:insertLibraries:error:"), function, libraries)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) LoadDynamicLibrariesForFunctionInsertLibrariesOptionsError(function objectivec.IObject, libraries objectivec.IObject, options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("loadDynamicLibrariesForFunction:insertLibraries:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "loadDynamicLibrariesForFunction:insertLibraries:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("loadDynamicLibrariesForFunction:insertLibraries:options:error:"), function, libraries, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) MapShaderSampleBufferWithBufferCapacitySize(buffer unsafe.Pointer, capacity uint64, size uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("mapShaderSampleBufferWithBuffer:capacity:size:"), buffer, capacity, size)
	return rv
}
func (o MTLDeviceSPIObject) MaxAccelerationStructureLevels() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxAccelerationStructureLevels"))
	return rv
}
func (o MTLDeviceSPIObject) MaxAccelerationStructureTraversalDepth() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxAccelerationStructureTraversalDepth"))
	return rv
}
func (o MTLDeviceSPIObject) MaxColorAttachments() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxColorAttachments"))
	return rv
}
func (o MTLDeviceSPIObject) MaxComputeAttributes() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxComputeAttributes"))
	return rv
}
func (o MTLDeviceSPIObject) MaxComputeBuffers() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxComputeBuffers"))
	return rv
}
func (o MTLDeviceSPIObject) MaxComputeInlineDataSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxComputeInlineDataSize"))
	return rv
}
func (o MTLDeviceSPIObject) MaxComputeLocalMemorySizes() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxComputeLocalMemorySizes"))
	return rv
}
func (o MTLDeviceSPIObject) MaxComputeSamplers() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxComputeSamplers"))
	return rv
}
func (o MTLDeviceSPIObject) MaxComputeTextures() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxComputeTextures"))
	return rv
}
func (o MTLDeviceSPIObject) MaxComputeThreadgroupMemory() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxComputeThreadgroupMemory"))
	return rv
}
func (o MTLDeviceSPIObject) MaxComputeThreadgroupMemoryAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxComputeThreadgroupMemoryAlignmentBytes"))
	return rv
}
func (o MTLDeviceSPIObject) MaxConcurrentExecutingCompilationTasks() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxConcurrentExecutingCompilationTasks"))
	return rv
}
func (o MTLDeviceSPIObject) MaxConstantBufferArguments() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxConstantBufferArguments"))
	return rv
}
func (o MTLDeviceSPIObject) MaxCustomSamplePositions() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxCustomSamplePositions"))
	return rv
}
func (o MTLDeviceSPIObject) MaxFenceInstances() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxFenceInstances"))
	return rv
}
func (o MTLDeviceSPIObject) MaxFragmentBuffers() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxFragmentBuffers"))
	return rv
}
func (o MTLDeviceSPIObject) MaxFragmentInlineDataSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxFragmentInlineDataSize"))
	return rv
}
func (o MTLDeviceSPIObject) MaxFragmentSamplers() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxFragmentSamplers"))
	return rv
}
func (o MTLDeviceSPIObject) MaxFragmentTextures() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxFragmentTextures"))
	return rv
}
func (o MTLDeviceSPIObject) MaxFramebufferStorageBits() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxFramebufferStorageBits"))
	return rv
}
func (o MTLDeviceSPIObject) MaxFunctionConstantIndices() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxFunctionConstantIndices"))
	return rv
}
func (o MTLDeviceSPIObject) MaxIOCommandsInFlight() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxIOCommandsInFlight"))
	return rv
}
func (o MTLDeviceSPIObject) MaxIndirectBuffers() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxIndirectBuffers"))
	return rv
}
func (o MTLDeviceSPIObject) MaxIndirectSamplers() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxIndirectSamplers"))
	return rv
}
func (o MTLDeviceSPIObject) MaxIndirectSamplersPerDevice() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxIndirectSamplersPerDevice"))
	return rv
}
func (o MTLDeviceSPIObject) MaxIndirectTextures() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxIndirectTextures"))
	return rv
}
func (o MTLDeviceSPIObject) MaxInterpolants() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxInterpolants"))
	return rv
}
func (o MTLDeviceSPIObject) MaxInterpolatedComponents() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxInterpolatedComponents"))
	return rv
}
func (o MTLDeviceSPIObject) MaxLineWidth() float32 {
	rv := objc.SendIfResponds[float32](o.ID, objc.Sel("maxLineWidth"))
	return rv
}
func (o MTLDeviceSPIObject) MaxPointSize() float32 {
	rv := objc.SendIfResponds[float32](o.ID, objc.Sel("maxPointSize"))
	return rv
}
func (o MTLDeviceSPIObject) MaxPredicatedNestingDepth() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxPredicatedNestingDepth"))
	return rv
}
func (o MTLDeviceSPIObject) MaxRasterizationRateLayerCount() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxRasterizationRateLayerCount"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTessellationFactor() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTessellationFactor"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTextureBufferWidth() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTextureBufferWidth"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTextureDepth3D() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTextureDepth3D"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTextureDimensionCube() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTextureDimensionCube"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTextureHeight2D() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTextureHeight2D"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTextureHeight3D() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTextureHeight3D"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTextureLayers() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTextureLayers"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTextureWidth1D() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTextureWidth1D"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTextureWidth2D() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTextureWidth2D"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTextureWidth3D() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTextureWidth3D"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTileBuffers() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTileBuffers"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTileInlineDataSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTileInlineDataSize"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTileSamplers() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTileSamplers"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTileTextures() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTileTextures"))
	return rv
}
func (o MTLDeviceSPIObject) MaxTotalComputeThreadsPerThreadgroup() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxTotalComputeThreadsPerThreadgroup"))
	return rv
}
func (o MTLDeviceSPIObject) MaxVertexAmplificationCount() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxVertexAmplificationCount"))
	return rv
}
func (o MTLDeviceSPIObject) MaxVertexAmplificationFactor() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxVertexAmplificationFactor"))
	return rv
}
func (o MTLDeviceSPIObject) MaxVertexAttributes() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxVertexAttributes"))
	return rv
}
func (o MTLDeviceSPIObject) MaxVertexBuffers() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxVertexBuffers"))
	return rv
}
func (o MTLDeviceSPIObject) MaxVertexInlineDataSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxVertexInlineDataSize"))
	return rv
}
func (o MTLDeviceSPIObject) MaxVertexSamplers() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxVertexSamplers"))
	return rv
}
func (o MTLDeviceSPIObject) MaxVertexTextures() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxVertexTextures"))
	return rv
}
func (o MTLDeviceSPIObject) MaxViewportCount() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxViewportCount"))
	return rv
}
func (o MTLDeviceSPIObject) MaxVisibilityQueryOffset() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxVisibilityQueryOffset"))
	return rv
}
func (o MTLDeviceSPIObject) MaximumCompilerProcessesCount() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("maximumCompilerProcessesCount"))
	return rv
}
func (o MTLDeviceSPIObject) MaximumComputeSubstreams() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("maximumComputeSubstreams"))
	return rv
}
func (o MTLDeviceSPIObject) MetalAssertionsEnabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("metalAssertionsEnabled"))
	return rv
}
func (o MTLDeviceSPIObject) MinBufferNoCopyAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("minBufferNoCopyAlignmentBytes"))
	return rv
}
func (o MTLDeviceSPIObject) MinConstantBufferAlignmentBytes() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("minConstantBufferAlignmentBytes"))
	return rv
}
func (o MTLDeviceSPIObject) MinLinearTextureAlignmentForPixelFormat(format uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("minLinearTextureAlignmentForPixelFormat:"), format)
	return rv
}
func (o MTLDeviceSPIObject) MinLinearTextureBaseAddressAlignmentForDescriptor(descriptor objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("minLinearTextureBaseAddressAlignmentForDescriptor:"), descriptor)
	return rv
}
func (o MTLDeviceSPIObject) MinLinearTexturePitchAlignmentForDescriptorMustMatchExactly(descriptor objectivec.IObject, exactly *uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("minLinearTexturePitchAlignmentForDescriptor:mustMatchExactly:"), descriptor, unsafe.Pointer(exactly))
	return rv
}
func (o MTLDeviceSPIObject) MinTilePixels() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("minTilePixels"))
	return rv
}
func (o MTLDeviceSPIObject) MotionEstimatorCapabilities() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("motionEstimatorCapabilities"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) MtlTensorFromGpuResourceID(id metal.MTLResourceID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("mtlTensorFromGpuResourceID:"), id)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewAccelerationStructureWithBufferOffset(buffer objectivec.IObject, offset uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newAccelerationStructureWithBuffer:offset:"), buffer, offset)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewAccelerationStructureWithBufferOffsetResourceIndex(buffer objectivec.IObject, offset uint64, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newAccelerationStructureWithBuffer:offset:resourceIndex:"), buffer, offset, index)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewAccelerationStructureWithSizeResourceIndex(size uint64, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newAccelerationStructureWithSize:resourceIndex:"), size, index)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewAccelerationStructureWithSizeWithDescriptor(size uint64, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newAccelerationStructureWithSize:withDescriptor:"), size, descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewArgumentEncoderWithLayout(layout objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newArgumentEncoderWithLayout:"), layout)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewBinaryArchiveWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newBinaryArchiveWithDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newBinaryArchiveWithDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newBinaryArchiveWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewBinaryLibraryWithOptionsUrlError(options uint64, url foundation.NSURL) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newBinaryLibraryWithOptions:url:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newBinaryLibraryWithOptions:url:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newBinaryLibraryWithOptions:url:error:"), options, url)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewBufferWithBytesLengthOptionsGpuAddress(bytes []byte, options uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newBufferWithBytes:length:options:gpuAddress:"), objc.BytesPointer(bytes), uint(len(bytes)), options, address)
	return objectivec.Object{ID: rv}
}

var _mtldevicespiobject_newbufferwithbytesnocopy_length_options_gpuaddress_deallocator_p4_key byte

func (o MTLDeviceSPIObject) NewBufferWithBytesNoCopyLengthOptionsGpuAddressDeallocator(copy_ unsafe.Pointer, length uint64, options uint64, address uint64, deallocator UnsafePointerUint64Handler) objectivec.IObject {
	_block4, _cleanup4 := NewUnsafePointerUint64Block(deallocator)
	defer _cleanup4()
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newBufferWithBytesNoCopy:length:options:gpuAddress:deallocator:"), copy_, length, options, address, objc.ID(_block4))
	objc.AssociateBlockWithReceiver(o.ID, &_mtldevicespiobject_newbufferwithbytesnocopy_length_options_gpuaddress_deallocator_p4_key, objc.Block(_block4))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewBufferWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newBufferWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewBufferWithIOSurface(iOSurface iosurface.IOSurfaceRef) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newBufferWithIOSurface:"), iOSurface)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewBufferWithLengthOptionsGpuAddress(length uint64, options uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newBufferWithLength:options:gpuAddress:"), length, options, address)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewCommandQueueWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newCommandQueueWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewComputePipelineDescriptorWithSerializedDataDeserializationContext(data objectivec.IObject, context objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newComputePipelineDescriptorWithSerializedData:deserializationContext:"), data, context)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewComputePipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newComputePipelineStateWithDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newComputePipelineStateWithDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewComputePipelineStateWithImageFilterFunctionsSPIImageFilterFunctionInfoError(spi objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newComputePipelineStateWithImageFilterFunctionsSPI:imageFilterFunctionInfo:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newComputePipelineStateWithImageFilterFunctionsSPI:imageFilterFunctionInfo:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithImageFilterFunctionsSPI:imageFilterFunctionInfo:error:"), spi, info)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewDagStringWithGraphs(graphs objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newDagStringWithGraphs:"), graphs)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewDynamicLibraryComputeDescriptorError(library objectivec.IObject, descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newDynamicLibrary:computeDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newDynamicLibrary:computeDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newDynamicLibrary:computeDescriptor:error:"), library, descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewDynamicLibraryError(library objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newDynamicLibrary:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newDynamicLibrary:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newDynamicLibrary:error:"), library)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewDynamicLibraryFromURLError(url foundation.NSURL) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newDynamicLibraryFromURL:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newDynamicLibraryFromURL:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newDynamicLibraryFromURL:error:"), url)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewDynamicLibraryWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newDynamicLibraryWithDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newDynamicLibraryWithDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newDynamicLibraryWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewDynamicLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newDynamicLibraryWithURL:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newDynamicLibraryWithURL:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newDynamicLibraryWithURL:error:"), url)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewDynamicLibraryWithURLOptionsError(url foundation.NSURL, options uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newDynamicLibraryWithURL:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newDynamicLibraryWithURL:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newDynamicLibraryWithURL:options:error:"), url, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewEventWithOptions(options int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newEventWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewFunctionWithGLCoreIRFunctionType(ir unsafe.Pointer, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newFunctionWithGLCoreIR:functionType:"), ir, type_)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewFunctionWithGLCoreIRInputsDescriptionFunctionType(ir unsafe.Pointer, description objectivec.IObject, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newFunctionWithGLCoreIR:inputsDescription:functionType:"), ir, description, type_)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewFunctionWithGLESIRFunctionType(glesir unsafe.Pointer, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newFunctionWithGLESIR:functionType:"), glesir, type_)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewFunctionWithGLESIRInputsDescriptionFunctionType(glesir unsafe.Pointer, description objectivec.IObject, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newFunctionWithGLESIR:inputsDescription:functionType:"), glesir, description, type_)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewFunctionWithGLIRFunctionType(glir unsafe.Pointer, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newFunctionWithGLIR:functionType:"), glir, type_)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewFunctionWithGLIRInputsDescriptionFunctionType(glir unsafe.Pointer, description objectivec.IObject, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newFunctionWithGLIR:inputsDescription:functionType:"), glir, description, type_)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewGLDrawable() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newGLDrawable"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewIndirectArgumentBufferLayoutWithStructType(type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newIndirectArgumentBufferLayoutWithStructType:"), type_)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewIndirectArgumentEncoderWithArguments(arguments objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newIndirectArgumentEncoderWithArguments:"), arguments)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewIndirectArgumentEncoderWithLayout(layout objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newIndirectArgumentEncoderWithLayout:"), layout)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewIndirectCommandBufferWithDescriptorMaxCountOptions(descriptor objectivec.IObject, count uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newIndirectCommandBufferWithDescriptor:maxCount:options:"), descriptor, count, options)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewIndirectComputeCommandEncoderWithBuffer(buffer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newIndirectComputeCommandEncoderWithBuffer:"), buffer)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewIndirectRenderCommandEncoderWithBuffer(buffer objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newIndirectRenderCommandEncoderWithBuffer:"), buffer)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewLateEvalEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newLateEvalEvent"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewLibraryWithCIFiltersImageFilterFunctionInfoError(cIFilters objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newLibraryWithCIFilters:imageFilterFunctionInfo:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newLibraryWithCIFilters:imageFilterFunctionInfo:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithCIFilters:imageFilterFunctionInfo:error:"), cIFilters, info)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewLibraryWithCIFiltersForComputePipelineImageFilterFunctionInfoError(pipeline objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newLibraryWithCIFiltersForComputePipeline:imageFilterFunctionInfo:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newLibraryWithCIFiltersForComputePipeline:imageFilterFunctionInfo:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithCIFiltersForComputePipeline:imageFilterFunctionInfo:error:"), pipeline, info)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewLibraryWithDAGFunctionsError(dag objectivec.IObject, functions objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newLibraryWithDAG:functions:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newLibraryWithDAG:functions:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithDAG:functions:error:"), dag, functions)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewLibraryWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newLibraryWithDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newLibraryWithDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewLibraryWithDescriptorSPIError(spi objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newLibraryWithDescriptorSPI:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newLibraryWithDescriptorSPI:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithDescriptorSPI:error:"), spi)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewLibraryWithGraphsFunctionsError(graphs objectivec.IObject, functions objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newLibraryWithGraphs:functions:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newLibraryWithGraphs:functions:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithGraphs:functions:error:"), graphs, functions)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewLibraryWithGraphsSPIFunctionsError(spi objectivec.IObject, functions objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newLibraryWithGraphsSPI:functions:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newLibraryWithGraphsSPI:functions:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithGraphsSPI:functions:error:"), spi, functions)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewLibraryWithImageFilterFunctionsSPIImageFilterFunctionInfoError(spi objectivec.IObject, info unsafe.Pointer) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newLibraryWithImageFilterFunctionsSPI:imageFilterFunctionInfo:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newLibraryWithImageFilterFunctionsSPI:imageFilterFunctionInfo:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithImageFilterFunctionsSPI:imageFilterFunctionInfo:error:"), spi, info)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewLibraryWithMPSGraphPackageURLNameError(url foundation.NSURL, name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newLibraryWithMPSGraphPackageURL:name:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newLibraryWithMPSGraphPackageURL:name:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithMPSGraphPackageURL:name:error:"), url, name)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewLibraryWithStitchedDescriptorSPIError(spi objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newLibraryWithStitchedDescriptorSPI:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newLibraryWithStitchedDescriptorSPI:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithStitchedDescriptorSPI:error:"), spi)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewMotionEstimationPipelineWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newMotionEstimationPipelineWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewPerformanceStateAssertionError(assertion int64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newPerformanceStateAssertion:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newPerformanceStateAssertion:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newPerformanceStateAssertion:error:"), assertion)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewPipelineLibraryWithFilePathError(path objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newPipelineLibraryWithFilePath:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newPipelineLibraryWithFilePath:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newPipelineLibraryWithFilePath:error:"), path)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewProfileWithExecutionSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newProfileWithExecutionSize:"), size)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewRasterizationRateMapWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newRasterizationRateMapWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewRenderPipelineDescriptorWithSerializedDataDeserializationContext(data objectivec.IObject, context objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newRenderPipelineDescriptorWithSerializedData:deserializationContext:"), data, context)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewRenderPipelineStateWithMeshDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newRenderPipelineStateWithMeshDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newRenderPipelineStateWithMeshDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithMeshDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewRenderPipelineStateWithMeshDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newRenderPipelineStateWithMeshDescriptor:options:reflection:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newRenderPipelineStateWithMeshDescriptor:options:reflection:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithMeshDescriptor:options:reflection:error:"), descriptor, options, unsafe.Pointer(reflection))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewRenderPipelineStateWithTileDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newRenderPipelineStateWithTileDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newRenderPipelineStateWithTileDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithTileDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceSPIObject) NewResourceGroupFromResourcesCount(resources []objectivec.IObject, count uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newResourceGroupFromResources:count:"), objc.CArray(resources), count)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewSharedEventWithMachPort(port uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newSharedEventWithMachPort:"), port)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewSharedEventWithOptions(options int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newSharedEventWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewSharedTextureWithHandleWithResourceIndex(handle objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newSharedTextureWithHandle:withResourceIndex:"), handle, index)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewStructTypeWithSerializedData(data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newStructTypeWithSerializedData:"), data)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewTextureLayoutWithDescriptorIsHeapOrBufferBacked(descriptor objectivec.IObject, backed bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureLayoutWithDescriptor:isHeapOrBufferBacked:"), descriptor, backed)
	return objectivec.Object{ID: rv}
}

var _mtldevicespiobject_newtexturewithbytesnocopy_length_descriptor_deallocator_p3_key byte

func (o MTLDeviceSPIObject) NewTextureWithBytesNoCopyLengthDescriptorDeallocator(copy_ unsafe.Pointer, length uint64, descriptor objectivec.IObject, deallocator UnsafePointerUint64Handler) objectivec.IObject {
	_block3, _cleanup3 := NewUnsafePointerUint64Block(deallocator)
	defer _cleanup3()
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureWithBytesNoCopy:length:descriptor:deallocator:"), copy_, length, descriptor, objc.ID(_block3))
	objc.AssociateBlockWithReceiver(o.ID, &_mtldevicespiobject_newtexturewithbytesnocopy_length_descriptor_deallocator_p3_key, objc.Block(_block3))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewTextureWithDescriptorIosurfacePlane(descriptor objectivec.IObject, iosurface iosurface.IOSurfaceRef, plane uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureWithDescriptor:iosurface:plane:"), descriptor, iosurface, plane)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewTextureWithDescriptorIosurfacePlaneSlice(descriptor objectivec.IObject, iosurface iosurface.IOSurfaceRef, plane uint64, slice uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureWithDescriptor:iosurface:plane:slice:"), descriptor, iosurface, plane, slice)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewTextureWithSurfaceBuffer(surface uint64, buffer uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureWithSurface:buffer:"), surface, buffer)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewTileRenderPipelineDescriptorWithSerializedDataDeserializationContext(data objectivec.IObject, context objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTileRenderPipelineDescriptorWithSerializedData:deserializationContext:"), data, context)
	return objectivec.Object{ID: rv}
}

var _mtldevicespiobject_newtiledtexturewithbytesnocopy_length_deallocator_descriptor_offset_bytesperrow_p2_key byte

func (o MTLDeviceSPIObject) NewTiledTextureWithBytesNoCopyLengthDeallocatorDescriptorOffsetBytesPerRow(copy_ unsafe.Pointer, length uint64, deallocator UnsafePointerUint64Handler, descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject {
	_block2, _cleanup2 := NewUnsafePointerUint64Block(deallocator)
	defer _cleanup2()
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTiledTextureWithBytesNoCopy:length:deallocator:descriptor:offset:bytesPerRow:"), copy_, length, objc.ID(_block2), descriptor, offset, row)
	objc.AssociateBlockWithReceiver(o.ID, &_mtldevicespiobject_newtiledtexturewithbytesnocopy_length_deallocator_descriptor_offset_bytesperrow_p2_key, objc.Block(_block2))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewTiledTextureWithBytesNoCopyLengthDescriptorOffsetBytesPerRow(copy_ unsafe.Pointer, length uint64, descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTiledTextureWithBytesNoCopy:length:descriptor:offset:bytesPerRow:"), copy_, length, descriptor, offset, row)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) NewVisibleFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newVisibleFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) OriginalDefaultCompilerProcessesCount() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("originalDefaultCompilerProcessesCount"))
	return rv
}
func (o MTLDeviceSPIObject) OriginalThreadsPerCompilerProcess() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("originalThreadsPerCompilerProcess"))
	return rv
}
func (o MTLDeviceSPIObject) PluginData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("pluginData"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) ProductName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("productName"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) RequiredLinearTextureBytesPerRowForDescriptor(descriptor objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("requiredLinearTextureBytesPerRowForDescriptor:"), descriptor)
	return rv
}
func (o MTLDeviceSPIObject) RequiresBFloat16Emulation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("requiresBFloat16Emulation"))
	return rv
}
func (o MTLDeviceSPIObject) RequiresLegacyCompilerProcessesCount() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("requiresLegacyCompilerProcessesCount"))
	return rv
}
func (o MTLDeviceSPIObject) RequiresMeshShaderEmulation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("requiresMeshShaderEmulation"))
	return rv
}
func (o MTLDeviceSPIObject) RequiresRaytracingEmulation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("requiresRaytracingEmulation"))
	return rv
}
func (o MTLDeviceSPIObject) ReserveGPUAddressRange(range_ foundation.NSRange) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("reserveGPUAddressRange:"), range_)
	return rv
}
func (o MTLDeviceSPIObject) ReserveResourceIndicesForResourceTypeIndicesIndexCount(type_ uint64, indices *uint64, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("reserveResourceIndicesForResourceType:indices:indexCount:"), type_, unsafe.Pointer(indices), count)
}
func (o MTLDeviceSPIObject) ResourcePatchingTypeForResourceType(type_ uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("resourcePatchingTypeForResourceType:"), type_)
	return rv
}
func (o MTLDeviceSPIObject) SamplerReductionModeSupport() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("samplerReductionModeSupport"))
	return rv
}
func (o MTLDeviceSPIObject) SerializeComputePipelineDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("serializeComputePipelineDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) SerializeRenderPipelineDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("serializeRenderPipelineDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) SerializeStructType(type_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("serializeStructType:"), type_)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) SerializeStructTypeVersion(type_ objectivec.IObject, version uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("serializeStructType:version:"), type_, version)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) SerializeTileRenderPipelineDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("serializeTileRenderPipelineDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) SetCommandBufferErrorOptions(options uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setCommandBufferErrorOptions:"), options)
}
func (o MTLDeviceSPIObject) SetCompilerProcessesCount(count int32) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("setCompilerProcessesCount:"), count)
	return rv
}
func (o MTLDeviceSPIObject) SetGPUAssertionsEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setGPUAssertionsEnabled:"), enabled)
}
func (o MTLDeviceSPIObject) SetIndirectArgumentBufferDecodingData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setIndirectArgumentBufferDecodingData:"), data)
}
func (o MTLDeviceSPIObject) SetMetalAssertionsEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMetalAssertionsEnabled:"), enabled)
}
func (o MTLDeviceSPIObject) SetPluginData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setPluginData:"), data)
}
func (o MTLDeviceSPIObject) SetRawBVHBuilderPtr(ptr objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setRawBVHBuilderPtr:"), ptr)
}
func (o MTLDeviceSPIObject) SetRequiresLegacyCompilerProcessesCount(count bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setRequiresLegacyCompilerProcessesCount:"), count)
}
func (o MTLDeviceSPIObject) SetShaderDebugInfoCaching(caching bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setShaderDebugInfoCaching:"), caching)
}
func (o MTLDeviceSPIObject) SetWritableHeapsEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setWritableHeapsEnabled:"), enabled)
}
func (o MTLDeviceSPIObject) SetupMPSFunctionTable(table MPSFunctionTableRef) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setupMPSFunctionTable:"), table)
}
func (o MTLDeviceSPIObject) ShaderDebugInfoCaching() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("shaderDebugInfoCaching"))
	return rv
}
func (o MTLDeviceSPIObject) SharedMemorySize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("sharedMemorySize"))
	return rv
}
func (o MTLDeviceSPIObject) SingleFPConfig() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("singleFPConfig"))
	return rv
}
func (o MTLDeviceSPIObject) SparseTexturesSupport() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("sparseTexturesSupport"))
	return rv
}
func (o MTLDeviceSPIObject) StartCollectingPipelineDescriptors() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startCollectingPipelineDescriptors"))
}
func (o MTLDeviceSPIObject) StartCollectingPipelineDescriptorsUsingPrefixForNames(names objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startCollectingPipelineDescriptorsUsingPrefixForNames:"), names)
}
func (o MTLDeviceSPIObject) SupportPriorityBand() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportPriorityBand"))
	return rv
}
func (o MTLDeviceSPIObject) Supports2DLinearTexArraySPI() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supports2DLinearTexArraySPI"))
	return rv
}
func (o MTLDeviceSPIObject) Supports32BitFloatFiltering() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supports32BitFloatFiltering"))
	return rv
}
func (o MTLDeviceSPIObject) Supports32BitMSAA() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supports32BitMSAA"))
	return rv
}
func (o MTLDeviceSPIObject) Supports32bpcMSAATextures() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supports32bpcMSAATextures"))
	return rv
}
func (o MTLDeviceSPIObject) Supports3DASTCTextures() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supports3DASTCTextures"))
	return rv
}
func (o MTLDeviceSPIObject) Supports3DBCTextures() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supports3DBCTextures"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsAIRNTBinaryArchiveFunctionPointers() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsAIRNTBinaryArchiveFunctionPointers"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsAIRNTBinaryArchiveSpecializedFunctions() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsAIRNTBinaryArchiveSpecializedFunctions"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsAIRNTBinaryArchiveStitchedFunctions() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsAIRNTBinaryArchiveStitchedFunctions"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsASTCHDRTextureCompression() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsASTCHDRTextureCompression"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsASTCTextureCompression() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsASTCTextureCompression"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsAlphaYUVFormats() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsAlphaYUVFormats"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsAnisoSampleFix() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsAnisoSampleFix"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsArgumentBuffers() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsArgumentBuffers"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsArgumentBuffersTier2() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsArgumentBuffersTier2"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsArrayOfSamplers() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsArrayOfSamplers"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsArrayOfTextures() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsArrayOfTextures"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsAtomicFloat() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsAtomicFloat"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsAtomicUlongVoidMinMax() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsAtomicUlongVoidMinMax"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsAtomicWaitNotify() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsAtomicWaitNotify"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBCTextureCompression() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBCTextureCompression"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBGR10A2() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBGR10A2"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBaseVertexInstanceDrawing() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBaseVertexInstanceDrawing"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBfloat16Buffers() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBfloat16Buffers"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBfloat16Format() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBfloat16Format"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBinaryArchives() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBinaryArchives"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBinaryLibraries() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBinaryLibraries"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBlackOrWhiteSamplerBorderColors() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBlackOrWhiteSamplerBorderColors"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBufferBoundsChecking() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBufferBoundsChecking"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBufferPrefetchStatistics() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBufferPrefetchStatistics"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBufferWithAddressRanges() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBufferWithAddressRanges"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBufferWithIOSurface() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBufferWithIOSurface"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsBufferlessClientStorageTexture() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsBufferlessClientStorageTexture"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsCMPIndirectCommandBuffers() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsCMPIndirectCommandBuffers"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsColorSpaceConversionMatrixSelection() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsColorSpaceConversionMatrixSelection"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsCombinedMSAAStoreAndResolveAction() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsCombinedMSAAStoreAndResolveAction"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsCommandBufferJump() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsCommandBufferJump"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsCommandQueueBarriers() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsCommandQueueBarriers"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsCompressedTextureViewSPI() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsCompressedTextureViewSPI"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsComputeCompressedTextureWrite() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsComputeCompressedTextureWrite"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsComputeMemoryBarrier() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsComputeMemoryBarrier"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsConcurrentComputeDispatch() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsConcurrentComputeDispatch"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsConditionalLoadStore() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsConditionalLoadStore"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsConditionalTileDispatch() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsConditionalTileDispatch"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsCountingOcclusionQuery() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsCountingOcclusionQuery"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsCustomBorderColor() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsCustomBorderColor"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsDeadlineProfile() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsDeadlineProfile"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsDepthBoundsTesting() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsDepthBoundsTesting"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsDepthClipMode() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsDepthClipMode"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsDepthClipModeClampExtended() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsDepthClipModeClampExtended"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsDeviceCoherency() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsDeviceCoherency"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsDevicePartitioning() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsDevicePartitioning"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsDynamicAttributeStride() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsDynamicAttributeStride"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsDynamicControlPointCount() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsDynamicControlPointCount"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsDynamicLibraries() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsDynamicLibraries"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsExplicitVisibilityGroups() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsExplicitVisibilityGroups"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsExtendedIndirectRenderCommand() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsExtendedIndirectRenderCommand"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsExtendedSamplerLODBiasRange() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsExtendedSamplerLODBiasRange"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsExtendedVertexFormats() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsExtendedVertexFormats"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsExtendedXR10Formats() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsExtendedXR10Formats"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsExtendedYUVFormats() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsExtendedYUVFormats"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsFP32TessFactors() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFP32TessFactors"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsFP8() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFP8"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsFastMathInfNaNPropagation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFastMathInfNaNPropagation"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsFillTexture() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFillTexture"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsFixedLinePointFillDepthGradient() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFixedLinePointFillDepthGradient"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsFloat16BCubicFiltering() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFloat16BCubicFiltering"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsFloat16InfNanFiltering() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFloat16InfNanFiltering"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsForceSeamsOnCubemaps() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsForceSeamsOnCubemaps"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsForkJoin() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsForkJoin"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsFragmentBufferWrites() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFragmentBufferWrites"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsFragmentOnlyEncoders() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFragmentOnlyEncoders"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsFunctionPointers() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFunctionPointers"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsFunctionPointersFromMesh() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFunctionPointersFromMesh"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsFunctionPointersFromRender() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFunctionPointersFromRender"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsGFXIndirectCommandBuffers() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsGFXIndirectCommandBuffers"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsGPUStatistics() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsGPUStatistics"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsGlobalVariableBindingInDylibs() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsGlobalVariableBindingInDylibs"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsGlobalVariableBindings() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsGlobalVariableBindings"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsGlobalVariableRelocation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsGlobalVariableRelocation"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsGlobalVariableRelocationCompute() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsGlobalVariableRelocationCompute"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsGlobalVariableRelocationRender() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsGlobalVariableRelocationRender"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsHeapAccelerationStructureAllocation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsHeapAccelerationStructureAllocation"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsHeapWithAddressRanges() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsHeapWithAddressRanges"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsIABHashForTools() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsIABHashForTools"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsImageBlockSampleCoverageControl() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsImageBlockSampleCoverageControl"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsImageBlocks() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsImageBlocks"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsIndirectDrawAndDispatch() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsIndirectDrawAndDispatch"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsIndirectStageInRegion() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsIndirectStageInRegion"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsIndirectTessellation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsIndirectTessellation"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsIndirectTextures() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsIndirectTextures"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsIndirectWritableTextures() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsIndirectWritableTextures"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsInt64() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsInt64"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsInterchangeTiled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsInterchangeTiled"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsIntersectionFunctionBuffers() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsIntersectionFunctionBuffers"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsInvariantVertexPosition() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsInvariantVertexPosition"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsLargeFramebufferConfigs() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsLargeFramebufferConfigs"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsLateEvalEvent() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsLateEvalEvent"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsLayeredRendering() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsLayeredRendering"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsLimitedYUVFormats() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsLimitedYUVFormats"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsLinearTexture2DArray() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsLinearTexture2DArray"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsLinearTextureFromSharedBuffer() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsLinearTextureFromSharedBuffer"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsLossyCompression() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsLossyCompression"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMSAADepthResolve() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMSAADepthResolve"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMSAADepthResolveFilter() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMSAADepthResolveFilter"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMSAAStencilResolve() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMSAAStencilResolve"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMSAAStencilResolveFilter() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMSAAStencilResolveFilter"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMTL4CommandAllocator() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMTL4CommandAllocator"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMTL4CommandQueue() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMTL4CommandQueue"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMTL4Compiler() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMTL4Compiler"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMTL4ComputeCommandEncoder() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMTL4ComputeCommandEncoder"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMTL4Counters() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMTL4Counters"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMTL4LateBoundRenderTargets() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMTL4LateBoundRenderTargets"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMTL4PSOSpecialization() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMTL4PSOSpecialization"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMTL4PlacementSparse() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMTL4PlacementSparse"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMTL4RenderCommandEncoder() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMTL4RenderCommandEncoder"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMTLTextureViewPools() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMTLTextureViewPools"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMXU() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMXU"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMXUNarrowTileSizes() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMXUNarrowTileSizes"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMachineLearningCommandEncoders() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMachineLearningCommandEncoders"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMemoryOrderAtomics() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMemoryOrderAtomics"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMemorylessRenderTargets() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMemorylessRenderTargets"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMeshRenderDynamicLibraries() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMeshRenderDynamicLibraries"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMeshShaders() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMeshShaders"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMeshShadersInICB() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMeshShadersInICB"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMipLevelsSmallerThanBlockSize() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMipLevelsSmallerThanBlockSize"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMirrorClampToEdgeSamplerMode() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMirrorClampToEdgeSamplerMode"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMultiPlaneTensors() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMultiPlaneTensors"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsMutableTier1ArgumentBuffers() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsMutableTier1ArgumentBuffers"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsNativeHardwareFP16() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsNativeHardwareFP16"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsNonPrivateDepthStencilTextures() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsNonPrivateDepthStencilTextures"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsNonPrivateMSAATextures() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsNonPrivateMSAATextures"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsNonSquareTileShaders() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsNonSquareTileShaders"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsNonUniformThreadgroupSize() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsNonUniformThreadgroupSize"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsNonZeroTextureWriteLOD() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsNonZeroTextureWriteLOD"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsNorm16BCubicFiltering() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsNorm16BCubicFiltering"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsOpenCLTextureWriteSwizzles() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsOpenCLTextureWriteSwizzles"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPVRTC() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPVRTC"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPackUnpackSmallInteger() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPackUnpackSmallInteger"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPacked32TextureBufferWrites() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPacked32TextureBufferWrites"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPartialRenderMemoryBarrier() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPartialRenderMemoryBarrier"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPerPlaneCompression() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPerPlaneCompression"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPerformanceStateAssertion() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPerformanceStateAssertion"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPipelineLibraries() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPipelineLibraries"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPlacementHeaps() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPlacementHeaps"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPostDepthCoverage() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPostDepthCoverage"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPrimitiveMotionBlur() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPrimitiveMotionBlur"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPrimitiveRestartOverride() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPrimitiveRestartOverride"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPrimitiveType(type_ uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPrimitiveType:"), type_)
	return rv
}
func (o MTLDeviceSPIObject) SupportsProgrammableBlending() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsProgrammableBlending"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsProgrammableSamplePositions() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsProgrammableSamplePositions"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPublicXR10Formats() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPublicXR10Formats"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsPullModelInterpolation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsPullModelInterpolation"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsQuadGroup() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsQuadGroup"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsQuadReduction() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsQuadReduction"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsQuadShufflesAndBroadcast() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsQuadShufflesAndBroadcast"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsQueryTextureLOD() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsQueryTextureLOD"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRGBA10A2Gamma() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRGBA10A2Gamma"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRGBTextureBuffers() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRGBTextureBuffers"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRTZRounding() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRTZRounding"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRasterOrderGroups() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRasterOrderGroups"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRasterOrderGroupsColorAttachment() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRasterOrderGroupsColorAttachment"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRasterizationRateMapWithLayerCount(count uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRasterizationRateMapWithLayerCount:"), count)
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingAccelerationStructureCPUDeserialization() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingAccelerationStructureCPUDeserialization"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingBuffersFromTables() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingBuffersFromTables"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingCurves() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingCurves"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingDirectIntersectionResultAccess() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingDirectIntersectionResultAccess"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingExtendedVertexFormats() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingExtendedVertexFormats"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingGPUTableUpdateBuffers() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingGPUTableUpdateBuffers"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingICBs() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingICBs"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingIndirectInstanceAccelerationStructureBuild() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingIndirectInstanceAccelerationStructureBuild"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingMatrixLayout() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingMatrixLayout"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingMultiLevelInstancing() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingMultiLevelInstancing"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingPerComponentMotionInterpolation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingPerComponentMotionInterpolation"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingPerPrimitiveData() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingPerPrimitiveData"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRayTracingTraversalMetrics() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRayTracingTraversalMetrics"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRaytracingFromRender() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRaytracingFromRender"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsReadWriteBufferArguments() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsReadWriteBufferArguments"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsReadWriteTextureArguments() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsReadWriteTextureArguments"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsReadWriteTextureArgumentsTier2() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsReadWriteTextureArgumentsTier2"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsReadWriteTextureCubeArguments() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsReadWriteTextureCubeArguments"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRelaxedTextureViewRequirements() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRelaxedTextureViewRequirements"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRenderDynamicLibraries() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRenderDynamicLibraries"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRenderMemoryBarrier() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRenderMemoryBarrier"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRenderPassWithoutRenderTarget() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRenderPassWithoutRenderTarget"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRenderTargetTextureRotation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRenderTargetTextureRotation"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRenderTextureWrites() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRenderTextureWrites"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsRenderToLinearTextures() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRenderToLinearTextures"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsResourceDetachBacking() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsResourceDetachBacking"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsResourceHeaps() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsResourceHeaps"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSIMDGroup() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSIMDGroup"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSIMDGroupMatrix() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSIMDGroupMatrix"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSIMDGroupParallelForwardProgress() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSIMDGroupParallelForwardProgress"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSIMDReduction() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSIMDReduction"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSIMDShuffleAndFill() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSIMDShuffleAndFill"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSIMDShufflesAndBroadcast() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSIMDShufflesAndBroadcast"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSRGBwrites() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSRGBwrites"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSampleCount(count uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSampleCount:"), count)
	return rv
}
func (o MTLDeviceSPIObject) SupportsSamplerAddressModeClampToHalfBorder() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSamplerAddressModeClampToHalfBorder"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSamplerCompareFunction() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSamplerCompareFunction"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSamplerReductionMode() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSamplerReductionMode"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSeparateDepthStencil() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSeparateDepthStencil"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSeparateVisibilityAndShadingRate() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSeparateVisibilityAndShadingRate"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSetThreadgroupPackingDisabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSetThreadgroupPackingDisabled"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsShaderBarycentricCoordinates() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsShaderBarycentricCoordinates"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsShaderLODAverage() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsShaderLODAverage"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsShaderMinLODClamp() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsShaderMinLODClamp"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSharedFunctionTables() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSharedFunctionTables"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSharedStorageHeapResources() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSharedStorageHeapResources"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSharedStorageTextures() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSharedStorageTextures"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSharedTextureHandles() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSharedTextureHandles"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSparseDepthAttachments() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSparseDepthAttachments"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSparseHeaps() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSparseHeaps"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsSparseTextures() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSparseTextures"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsStackOverflowErrorCode() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsStackOverflowErrorCode"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsStatefulDynamicLibraries() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsStatefulDynamicLibraries"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsStencilFeedback() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsStencilFeedback"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsStreamingCodecSignaling() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsStreamingCodecSignaling"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsTLS() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTLS"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsTensors() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTensors"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsTessellation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTessellation"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsTexture2DMultisampleArray() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTexture2DMultisampleArray"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsTextureAccessPatterns() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTextureAccessPatterns"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsTextureCubeArray() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTextureCubeArray"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsTextureMultifetch() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTextureMultifetch"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsTextureOutOfBoundsReads() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTextureOutOfBoundsReads"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsTextureSwizzle() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTextureSwizzle"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsTextureViewMinLOD() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTextureViewMinLOD"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsTextureWriteRoundingMode(mode int64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTextureWriteRoundingMode:"), mode)
	return rv
}
func (o MTLDeviceSPIObject) SupportsTileShaders() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTileShaders"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsUnalignedVertexFetch() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsUnalignedVertexFetch"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsVariableRateRasterization() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsVariableRateRasterization"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsVertexAmplification() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsVertexAmplification"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsViewportAndScissorArray() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsViewportAndScissorArray"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsVirtualSubstreams() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsVirtualSubstreams"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsWritableArrayOfTextures() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsWritableArrayOfTextures"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsYCBCRFormats() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsYCBCRFormats"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsYCBCRFormats12() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsYCBCRFormats12"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsYCBCRFormatsPQ() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsYCBCRFormatsPQ"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsYCBCRFormatsXR() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsYCBCRFormatsXR"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsYCBCRPackedFormats12() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsYCBCRPackedFormats12"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsYCBCRPackedFormatsPQ() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsYCBCRPackedFormatsPQ"))
	return rv
}
func (o MTLDeviceSPIObject) SupportsYCBCRPackedFormatsXR() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsYCBCRPackedFormatsXR"))
	return rv
}
func (o MTLDeviceSPIObject) TargetDeviceArchitecture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("targetDeviceArchitecture"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) TargetDeviceInfo() *MTLTargetDeviceArch {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("targetDeviceInfo"))
	return (*MTLTargetDeviceArch)(rv)
}
func (o MTLDeviceSPIObject) ThreadsPerCompilerProcess() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("threadsPerCompilerProcess"))
	return rv
}
func (o MTLDeviceSPIObject) UnloadShaderCaches() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("unloadShaderCaches"))
}
func (o MTLDeviceSPIObject) UnmapShaderSampleBuffer() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("unmapShaderSampleBuffer"))
}
func (o MTLDeviceSPIObject) ValidateDynamicLibraryStateError(library objectivec.IObject, state bool) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("validateDynamicLibrary:state:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "validateDynamicLibrary:state:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("validateDynamicLibrary:state:error:"), library, state)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o MTLDeviceSPIObject) ValidateDynamicLibraryDescriptorError(descriptor objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("validateDynamicLibraryDescriptor:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "validateDynamicLibraryDescriptor:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("validateDynamicLibraryDescriptor:error:"), descriptor)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o MTLDeviceSPIObject) ValidateDynamicLibraryURLError(url foundation.NSURL) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("validateDynamicLibraryURL:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "validateDynamicLibraryURL:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("validateDynamicLibraryURL:error:"), url)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o MTLDeviceSPIObject) VendorName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("vendorName"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceSPIObject) WriteMeshShaderEmulatorDataStructureHeaderMeshShaderPSOScalingFactor(header unsafe.Pointer, pso objectivec.IObject, factor uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeMeshShaderEmulatorDataStructureHeader:meshShaderPSO:scalingFactor:"), header, pso, factor)
}
