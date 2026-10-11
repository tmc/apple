// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLDevice protocol.
type MTLDevice interface {
	objectivec.IObject

	// NewLogStateWithDescriptorError protocol.
	NewLogStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewCommandQueue protocol.
	NewCommandQueue() objectivec.IObject

	// NewCommandQueueWithMaxCommandBufferCount protocol.
	NewCommandQueueWithMaxCommandBufferCount(count uint64) objectivec.IObject

	// NewCommandQueueWithDescriptor protocol.
	NewCommandQueueWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// HeapTextureSizeAndAlignWithDescriptor protocol.
	HeapTextureSizeAndAlignWithDescriptor(descriptor objectivec.IObject) unsafe.Pointer

	// HeapBufferSizeAndAlignWithLengthOptions protocol.
	HeapBufferSizeAndAlignWithLengthOptions(length uint64, options uint64) unsafe.Pointer

	// NewHeapWithDescriptor protocol.
	NewHeapWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewBufferWithLengthOptions protocol.
	NewBufferWithLengthOptions(length uint64, options uint64) objectivec.IObject

	// NewBufferWithBytesLengthOptions protocol.
	NewBufferWithBytesLengthOptions(bytes []byte, options uint64) objectivec.IObject

	// NewBufferWithBytesNoCopyLengthOptionsDeallocator protocol.
	NewBufferWithBytesNoCopyLengthOptionsDeallocator(copy_ unsafe.Pointer, length uint64, options uint64, deallocator unsafe.Pointer) objectivec.IObject

	// NewDepthStencilStateWithDescriptor protocol.
	NewDepthStencilStateWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewTextureWithDescriptor protocol.
	NewTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewTextureWithDescriptorIosurfacePlane protocol.
	NewTextureWithDescriptorIosurfacePlane(descriptor objectivec.IObject, iosurface uintptr, plane uint64) objectivec.IObject

	// NewSharedTextureWithDescriptor protocol.
	NewSharedTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewSharedTextureWithHandle protocol.
	NewSharedTextureWithHandle(handle objectivec.IObject) objectivec.IObject

	// NewSamplerStateWithDescriptor protocol.
	NewSamplerStateWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewDefaultLibrary protocol.
	NewDefaultLibrary() objectivec.IObject

	// NewDefaultLibraryWithBundleError protocol.
	NewDefaultLibraryWithBundleError(bundle objectivec.IObject) (objectivec.IObject, error)

	// NewLibraryWithFileError protocol.
	NewLibraryWithFileError(file objectivec.IObject) (objectivec.IObject, error)

	// NewLibraryWithURLError protocol.
	NewLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error)

	// NewLibraryWithDataError protocol.
	NewLibraryWithDataError(data objectivec.IObject) (objectivec.IObject, error)

	// NewLibraryWithSourceOptionsError protocol.
	NewLibraryWithSourceOptionsError(source objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)

	// NewLibraryWithSourceOptionsCompletionHandler protocol.
	NewLibraryWithSourceOptionsCompletionHandler(source objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer)

	// NewLibraryWithStitchedDescriptorError protocol.
	NewLibraryWithStitchedDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewLibraryWithStitchedDescriptorCompletionHandler protocol.
	NewLibraryWithStitchedDescriptorCompletionHandler(descriptor objectivec.IObject, handler unsafe.Pointer)

	// NewRenderPipelineStateWithDescriptorError protocol.
	NewRenderPipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewRenderPipelineStateWithDescriptorOptionsReflectionError protocol.
	NewRenderPipelineStateWithDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection []objectivec.IObject) (objectivec.IObject, error)

	// NewRenderPipelineStateWithDescriptorCompletionHandler protocol.
	NewRenderPipelineStateWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler unsafe.Pointer)

	// NewRenderPipelineStateWithDescriptorOptionsCompletionHandler protocol.
	NewRenderPipelineStateWithDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler unsafe.Pointer)

	// NewComputePipelineStateWithFunctionError protocol.
	NewComputePipelineStateWithFunctionError(function objectivec.IObject) (objectivec.IObject, error)

	// NewComputePipelineStateWithFunctionOptionsReflectionError protocol.
	NewComputePipelineStateWithFunctionOptionsReflectionError(function objectivec.IObject, options uint64, reflection []objectivec.IObject) (objectivec.IObject, error)

	// NewComputePipelineStateWithFunctionCompletionHandler protocol.
	NewComputePipelineStateWithFunctionCompletionHandler(function objectivec.IObject, handler unsafe.Pointer)

	// NewComputePipelineStateWithFunctionOptionsCompletionHandler protocol.
	NewComputePipelineStateWithFunctionOptionsCompletionHandler(function objectivec.IObject, options uint64, handler unsafe.Pointer)

	// NewComputePipelineStateWithDescriptorOptionsReflectionError protocol.
	NewComputePipelineStateWithDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection []objectivec.IObject) (objectivec.IObject, error)

	// NewComputePipelineStateWithDescriptorOptionsCompletionHandler protocol.
	NewComputePipelineStateWithDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler unsafe.Pointer)

	// NewFence protocol.
	NewFence() objectivec.IObject

	// SupportsFeatureSet protocol.
	SupportsFeatureSet(set uint64) bool

	// SupportsFamily protocol.
	SupportsFamily(family int64) bool

	// SupportsTextureSampleCount protocol.
	SupportsTextureSampleCount(count uint64) bool

	// MinimumLinearTextureAlignmentForPixelFormat protocol.
	MinimumLinearTextureAlignmentForPixelFormat(format uint64) uint64

	// MinimumTextureBufferAlignmentForPixelFormat protocol.
	MinimumTextureBufferAlignmentForPixelFormat(format uint64) uint64

	// NewRenderPipelineStateWithTileDescriptorOptionsReflectionError protocol.
	NewRenderPipelineStateWithTileDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection []objectivec.IObject) (objectivec.IObject, error)

	// NewRenderPipelineStateWithTileDescriptorOptionsCompletionHandler protocol.
	NewRenderPipelineStateWithTileDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler unsafe.Pointer)

	// NewRenderPipelineStateWithMeshDescriptorOptionsReflectionError protocol.
	NewRenderPipelineStateWithMeshDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection []objectivec.IObject) (objectivec.IObject, error)

	// NewRenderPipelineStateWithMeshDescriptorOptionsCompletionHandler protocol.
	NewRenderPipelineStateWithMeshDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler unsafe.Pointer)

	// GetDefaultSamplePositionsCount protocol.
	GetDefaultSamplePositionsCount(positions unsafe.Pointer, count uint64)

	// NewArgumentEncoderWithArguments protocol.
	NewArgumentEncoderWithArguments(arguments objectivec.IObject) objectivec.IObject

	// SupportsRasterizationRateMapWithLayerCount protocol.
	SupportsRasterizationRateMapWithLayerCount(count uint64) bool

	// NewRasterizationRateMapWithDescriptor protocol.
	NewRasterizationRateMapWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewIndirectCommandBufferWithDescriptorMaxCommandCountOptions protocol.
	NewIndirectCommandBufferWithDescriptorMaxCommandCountOptions(descriptor objectivec.IObject, count uint64, options uint64) objectivec.IObject

	// NewEvent protocol.
	NewEvent() objectivec.IObject

	// NewSharedEvent protocol.
	NewSharedEvent() objectivec.IObject

	// NewSharedEventWithHandle protocol.
	NewSharedEventWithHandle(handle objectivec.IObject) objectivec.IObject

	// NewIOHandleWithURLError protocol.
	NewIOHandleWithURLError(url foundation.NSURL) (objectivec.IObject, error)

	// NewIOCommandQueueWithDescriptorError protocol.
	NewIOCommandQueueWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewIOHandleWithURLCompressionMethodError protocol.
	NewIOHandleWithURLCompressionMethodError(url foundation.NSURL, method int64) (objectivec.IObject, error)

	// NewIOFileHandleWithURLError protocol.
	NewIOFileHandleWithURLError(url foundation.NSURL) (objectivec.IObject, error)

	// NewIOFileHandleWithURLCompressionMethodError protocol.
	NewIOFileHandleWithURLCompressionMethodError(url foundation.NSURL, method int64) (objectivec.IObject, error)

	// SparseTileSizeWithTextureTypePixelFormatSampleCount protocol.
	SparseTileSizeWithTextureTypePixelFormatSampleCount(type_ uint64, format uint64, count uint64) unsafe.Pointer

	// SparseTileSizeInBytesForSparsePageSize protocol.
	SparseTileSizeInBytesForSparsePageSize(size int64) uint64

	// SparseTileSizeWithTextureTypePixelFormatSampleCountSparsePageSize protocol.
	SparseTileSizeWithTextureTypePixelFormatSampleCountSparsePageSize(type_ uint64, format uint64, count uint64, size int64) unsafe.Pointer

	// NewCounterSampleBufferWithDescriptorError protocol.
	NewCounterSampleBufferWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// SampleTimestampsGpuTimestamp protocol.
	SampleTimestampsGpuTimestamp(timestamps *uint64, timestamp *uint64)

	// NewArgumentEncoderWithBufferBinding protocol.
	NewArgumentEncoderWithBufferBinding(binding objectivec.IObject) objectivec.IObject

	// SupportsCounterSampling protocol.
	SupportsCounterSampling(sampling uint64) bool

	// SupportsVertexAmplificationCount protocol.
	SupportsVertexAmplificationCount(count uint64) bool

	// NewDynamicLibraryError protocol.
	NewDynamicLibraryError(library objectivec.IObject) (objectivec.IObject, error)

	// NewDynamicLibraryWithURLError protocol.
	NewDynamicLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error)

	// NewBinaryArchiveWithDescriptorError protocol.
	NewBinaryArchiveWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// AccelerationStructureSizesWithDescriptor protocol.
	AccelerationStructureSizesWithDescriptor(descriptor objectivec.IObject) unsafe.Pointer

	// NewAccelerationStructureWithSize protocol.
	NewAccelerationStructureWithSize(size uint64) objectivec.IObject

	// NewAccelerationStructureWithDescriptor protocol.
	NewAccelerationStructureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// HeapAccelerationStructureSizeAndAlignWithSize protocol.
	HeapAccelerationStructureSizeAndAlignWithSize(size uint64) unsafe.Pointer

	// HeapAccelerationStructureSizeAndAlignWithDescriptor protocol.
	HeapAccelerationStructureSizeAndAlignWithDescriptor(descriptor objectivec.IObject) unsafe.Pointer

	// NewResidencySetWithDescriptorError protocol.
	NewResidencySetWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// TensorSizeAndAlignWithDescriptor protocol.
	TensorSizeAndAlignWithDescriptor(descriptor objectivec.IObject) unsafe.Pointer

	// NewTensorWithDescriptorError protocol.
	NewTensorWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// FunctionHandleWithFunction protocol.
	FunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject

	// NewCommandAllocator protocol.
	NewCommandAllocator() objectivec.IObject

	// NewCommandAllocatorWithDescriptorError protocol.
	NewCommandAllocatorWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewMTL4CommandQueue protocol.
	NewMTL4CommandQueue() objectivec.IObject

	// NewMTL4CommandQueueWithDescriptorError protocol.
	NewMTL4CommandQueueWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewCommandBuffer protocol.
	NewCommandBuffer() objectivec.IObject

	// NewArgumentTableWithDescriptorError protocol.
	NewArgumentTableWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewTextureViewPoolWithDescriptorError protocol.
	NewTextureViewPoolWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewCompilerWithDescriptorError protocol.
	NewCompilerWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewArchiveWithURLError protocol.
	NewArchiveWithURLError(url foundation.NSURL) (objectivec.IObject, error)

	// NewPipelineDataSetSerializerWithDescriptor protocol.
	NewPipelineDataSetSerializerWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewBufferWithLengthOptionsPlacementSparsePageSize protocol.
	NewBufferWithLengthOptionsPlacementSparsePageSize(length uint64, options uint64, size int64) objectivec.IObject

	// NewCounterHeapWithDescriptorError protocol.
	NewCounterHeapWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// SizeOfCounterHeapEntry protocol.
	SizeOfCounterHeapEntry(entry int64) uint64

	// QueryTimestampFrequency protocol.
	QueryTimestampFrequency() uint64

	// FunctionHandleWithBinaryFunction protocol.
	FunctionHandleWithBinaryFunction(function objectivec.IObject) objectivec.IObject

	// IsLowPower protocol.
	IsLowPower() bool

	// IsHeadless protocol.
	IsHeadless() bool

	// IsRemovable protocol.
	IsRemovable() bool

	// IsDepth24Stencil8PixelFormatSupported protocol.
	IsDepth24Stencil8PixelFormatSupported() bool

	// AreRasterOrderGroupsSupported protocol.
	AreRasterOrderGroupsSupported() bool

	// AreBarycentricCoordsSupported protocol.
	AreBarycentricCoordsSupported() bool

	// AreProgrammableSamplePositionsSupported protocol.
	AreProgrammableSamplePositionsSupported() bool

	// ConvertSparsePixelRegionsToTileRegionsWithTileSizeAlignmentModeNumRegions protocol.
	ConvertSparsePixelRegionsToTileRegionsWithTileSizeAlignmentModeNumRegions(regions unsafe.Pointer, regions2 unsafe.Pointer, size unsafe.Pointer, mode uint64, regions3 uint64)

	// ConvertSparseTileRegionsToPixelRegionsWithTileSizeNumRegions protocol.
	ConvertSparseTileRegionsToPixelRegionsWithTileSizeNumRegions(regions unsafe.Pointer, regions2 unsafe.Pointer, size unsafe.Pointer, regions3 uint64)
}

// MTLDeviceObject wraps an existing Objective-C object that conforms to the MTLDevice protocol.
type MTLDeviceObject struct {
	objectivec.Object
}

func (o MTLDeviceObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLDeviceObjectFromID constructs a [MTLDeviceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLDeviceObjectFromID(id objc.ID) MTLDeviceObject {
	return MTLDeviceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLDeviceObject) NewLogStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLogStateWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewCommandQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newCommandQueue"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewCommandQueueWithMaxCommandBufferCount(count uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newCommandQueueWithMaxCommandBufferCount:"), count)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewCommandQueueWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newCommandQueueWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) HeapTextureSizeAndAlignWithDescriptor(descriptor objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("heapTextureSizeAndAlignWithDescriptor:"), descriptor)
	return rv
}
func (o MTLDeviceObject) HeapBufferSizeAndAlignWithLengthOptions(length uint64, options uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("heapBufferSizeAndAlignWithLength:options:"), length, options)
	return rv
}
func (o MTLDeviceObject) NewHeapWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newHeapWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewBufferWithLengthOptions(length uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newBufferWithLength:options:"), length, options)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewBufferWithBytesLengthOptions(bytes []byte, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newBufferWithBytes:length:options:"), objc.BytesPointer(bytes), uint(len(bytes)), options)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewBufferWithBytesNoCopyLengthOptionsDeallocator(copy_ unsafe.Pointer, length uint64, options uint64, deallocator unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newBufferWithBytesNoCopy:length:options:deallocator:"), copy_, length, options, deallocator)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewDepthStencilStateWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newDepthStencilStateWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewTextureWithDescriptorIosurfacePlane(descriptor objectivec.IObject, iosurface uintptr, plane uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newTextureWithDescriptor:iosurface:plane:"), descriptor, iosurface, plane)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewSharedTextureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newSharedTextureWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewSharedTextureWithHandle(handle objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newSharedTextureWithHandle:"), handle)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewSamplerStateWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newSamplerStateWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewDefaultLibrary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newDefaultLibrary"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewDefaultLibraryWithBundleError(bundle objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newDefaultLibraryWithBundle:error:"), bundle)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewLibraryWithFileError(file objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithFile:error:"), file)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithURL:error:"), url)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewLibraryWithDataError(data objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithData:error:"), data)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewLibraryWithSourceOptionsError(source objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithSource:options:error:"), source, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewLibraryWithSourceOptionsCompletionHandler(source objectivec.IObject, options objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newLibraryWithSource:options:completionHandler:"), source, options, handler)
}
func (o MTLDeviceObject) NewLibraryWithStitchedDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithStitchedDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewLibraryWithStitchedDescriptorCompletionHandler(descriptor objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newLibraryWithStitchedDescriptor:completionHandler:"), descriptor, handler)
}
func (o MTLDeviceObject) NewRenderPipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewRenderPipelineStateWithDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection []objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithDescriptor:options:reflection:error:"), descriptor, options, objectivec.IObjectSliceToNSArray(reflection))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewRenderPipelineStateWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newRenderPipelineStateWithDescriptor:completionHandler:"), descriptor, handler)
}
func (o MTLDeviceObject) NewRenderPipelineStateWithDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newRenderPipelineStateWithDescriptor:options:completionHandler:"), descriptor, options, handler)
}
func (o MTLDeviceObject) NewComputePipelineStateWithFunctionError(function objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithFunction:error:"), function)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewComputePipelineStateWithFunctionOptionsReflectionError(function objectivec.IObject, options uint64, reflection []objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithFunction:options:reflection:error:"), function, options, objectivec.IObjectSliceToNSArray(reflection))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewComputePipelineStateWithFunctionCompletionHandler(function objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newComputePipelineStateWithFunction:completionHandler:"), function, handler)
}
func (o MTLDeviceObject) NewComputePipelineStateWithFunctionOptionsCompletionHandler(function objectivec.IObject, options uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newComputePipelineStateWithFunction:options:completionHandler:"), function, options, handler)
}
func (o MTLDeviceObject) NewComputePipelineStateWithDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection []objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithDescriptor:options:reflection:error:"), descriptor, options, objectivec.IObjectSliceToNSArray(reflection))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewComputePipelineStateWithDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newComputePipelineStateWithDescriptor:options:completionHandler:"), descriptor, options, handler)
}
func (o MTLDeviceObject) NewFence() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newFence"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) SupportsFeatureSet(set uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFeatureSet:"), set)
	return rv
}
func (o MTLDeviceObject) SupportsFamily(family int64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsFamily:"), family)
	return rv
}
func (o MTLDeviceObject) SupportsTextureSampleCount(count uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsTextureSampleCount:"), count)
	return rv
}
func (o MTLDeviceObject) MinimumLinearTextureAlignmentForPixelFormat(format uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("minimumLinearTextureAlignmentForPixelFormat:"), format)
	return rv
}
func (o MTLDeviceObject) MinimumTextureBufferAlignmentForPixelFormat(format uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("minimumTextureBufferAlignmentForPixelFormat:"), format)
	return rv
}
func (o MTLDeviceObject) NewRenderPipelineStateWithTileDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection []objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithTileDescriptor:options:reflection:error:"), descriptor, options, objectivec.IObjectSliceToNSArray(reflection))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewRenderPipelineStateWithTileDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newRenderPipelineStateWithTileDescriptor:options:completionHandler:"), descriptor, options, handler)
}
func (o MTLDeviceObject) NewRenderPipelineStateWithMeshDescriptorOptionsReflectionError(descriptor objectivec.IObject, options uint64, reflection []objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithMeshDescriptor:options:reflection:error:"), descriptor, options, objectivec.IObjectSliceToNSArray(reflection))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewRenderPipelineStateWithMeshDescriptorOptionsCompletionHandler(descriptor objectivec.IObject, options uint64, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newRenderPipelineStateWithMeshDescriptor:options:completionHandler:"), descriptor, options, handler)
}
func (o MTLDeviceObject) GetDefaultSamplePositionsCount(positions unsafe.Pointer, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("getDefaultSamplePositions:count:"), objc.CArray(positions), count)
}
func (o MTLDeviceObject) NewArgumentEncoderWithArguments(arguments objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newArgumentEncoderWithArguments:"), arguments)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) SupportsRasterizationRateMapWithLayerCount(count uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsRasterizationRateMapWithLayerCount:"), count)
	return rv
}
func (o MTLDeviceObject) NewRasterizationRateMapWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newRasterizationRateMapWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewIndirectCommandBufferWithDescriptorMaxCommandCountOptions(descriptor objectivec.IObject, count uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newIndirectCommandBufferWithDescriptor:maxCommandCount:options:"), descriptor, count, options)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newEvent"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewSharedEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newSharedEvent"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewSharedEventWithHandle(handle objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newSharedEventWithHandle:"), handle)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewIOHandleWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newIOHandleWithURL:error:"), url)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewIOCommandQueueWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newIOCommandQueueWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewIOHandleWithURLCompressionMethodError(url foundation.NSURL, method int64) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newIOHandleWithURL:compressionMethod:error:"), url, method)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewIOFileHandleWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newIOFileHandleWithURL:error:"), url)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewIOFileHandleWithURLCompressionMethodError(url foundation.NSURL, method int64) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newIOFileHandleWithURL:compressionMethod:error:"), url, method)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) SparseTileSizeWithTextureTypePixelFormatSampleCount(type_ uint64, format uint64, count uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("sparseTileSizeWithTextureType:pixelFormat:sampleCount:"), type_, format, count)
	return rv
}
func (o MTLDeviceObject) SparseTileSizeInBytesForSparsePageSize(size int64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("sparseTileSizeInBytesForSparsePageSize:"), size)
	return rv
}
func (o MTLDeviceObject) SparseTileSizeWithTextureTypePixelFormatSampleCountSparsePageSize(type_ uint64, format uint64, count uint64, size int64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("sparseTileSizeWithTextureType:pixelFormat:sampleCount:sparsePageSize:"), type_, format, count, size)
	return rv
}
func (o MTLDeviceObject) NewCounterSampleBufferWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newCounterSampleBufferWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) SampleTimestampsGpuTimestamp(timestamps *uint64, timestamp *uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sampleTimestamps:gpuTimestamp:"), unsafe.Pointer(timestamps), unsafe.Pointer(timestamp))
}
func (o MTLDeviceObject) NewArgumentEncoderWithBufferBinding(binding objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newArgumentEncoderWithBufferBinding:"), binding)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) SupportsCounterSampling(sampling uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsCounterSampling:"), sampling)
	return rv
}
func (o MTLDeviceObject) SupportsVertexAmplificationCount(count uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsVertexAmplificationCount:"), count)
	return rv
}
func (o MTLDeviceObject) NewDynamicLibraryError(library objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newDynamicLibrary:error:"), library)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewDynamicLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newDynamicLibraryWithURL:error:"), url)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewBinaryArchiveWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newBinaryArchiveWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) AccelerationStructureSizesWithDescriptor(descriptor objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("accelerationStructureSizesWithDescriptor:"), descriptor)
	return rv
}
func (o MTLDeviceObject) NewAccelerationStructureWithSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newAccelerationStructureWithSize:"), size)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewAccelerationStructureWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newAccelerationStructureWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) HeapAccelerationStructureSizeAndAlignWithSize(size uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("heapAccelerationStructureSizeAndAlignWithSize:"), size)
	return rv
}
func (o MTLDeviceObject) HeapAccelerationStructureSizeAndAlignWithDescriptor(descriptor objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("heapAccelerationStructureSizeAndAlignWithDescriptor:"), descriptor)
	return rv
}
func (o MTLDeviceObject) NewResidencySetWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newResidencySetWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) TensorSizeAndAlignWithDescriptor(descriptor objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("tensorSizeAndAlignWithDescriptor:"), descriptor)
	return rv
}
func (o MTLDeviceObject) NewTensorWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newTensorWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) FunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewCommandAllocator() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newCommandAllocator"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewCommandAllocatorWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newCommandAllocatorWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewMTL4CommandQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newMTL4CommandQueue"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewMTL4CommandQueueWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newMTL4CommandQueueWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewCommandBuffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newCommandBuffer"))
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewArgumentTableWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newArgumentTableWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewTextureViewPoolWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newTextureViewPoolWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewCompilerWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newCompilerWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewArchiveWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newArchiveWithURL:error:"), url)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) NewPipelineDataSetSerializerWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newPipelineDataSetSerializerWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewBufferWithLengthOptionsPlacementSparsePageSize(length uint64, options uint64, size int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newBufferWithLength:options:placementSparsePageSize:"), length, options, size)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) NewCounterHeapWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newCounterHeapWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLDeviceObject) SizeOfCounterHeapEntry(entry int64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("sizeOfCounterHeapEntry:"), entry)
	return rv
}
func (o MTLDeviceObject) QueryTimestampFrequency() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("queryTimestampFrequency"))
	return rv
}
func (o MTLDeviceObject) FunctionHandleWithBinaryFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandleWithBinaryFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (o MTLDeviceObject) IsLowPower() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isLowPower"))
	return rv
}
func (o MTLDeviceObject) IsHeadless() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isHeadless"))
	return rv
}
func (o MTLDeviceObject) IsRemovable() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isRemovable"))
	return rv
}
func (o MTLDeviceObject) IsDepth24Stencil8PixelFormatSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isDepth24Stencil8PixelFormatSupported"))
	return rv
}
func (o MTLDeviceObject) AreRasterOrderGroupsSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("areRasterOrderGroupsSupported"))
	return rv
}
func (o MTLDeviceObject) AreBarycentricCoordsSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("areBarycentricCoordsSupported"))
	return rv
}
func (o MTLDeviceObject) AreProgrammableSamplePositionsSupported() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("areProgrammableSamplePositionsSupported"))
	return rv
}
func (o MTLDeviceObject) ConvertSparsePixelRegionsToTileRegionsWithTileSizeAlignmentModeNumRegions(regions unsafe.Pointer, regions2 unsafe.Pointer, size unsafe.Pointer, mode uint64, regions3 uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("convertSparsePixelRegions:toTileRegions:withTileSize:alignmentMode:numRegions:"), regions, regions2, size, mode, regions3)
}
func (o MTLDeviceObject) ConvertSparseTileRegionsToPixelRegionsWithTileSizeNumRegions(regions unsafe.Pointer, regions2 unsafe.Pointer, size unsafe.Pointer, regions3 uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("convertSparseTileRegions:toPixelRegions:withTileSize:numRegions:"), regions, regions2, size, regions3)
}
