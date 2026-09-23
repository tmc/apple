// Copyright 2026 The apple Authors. All rights reserved.

// Deprecated constructor names retained for compatibility with v0.6.18 and
// earlier. Run "go fix ./..." to rewrite callers to the current names.
// These wrappers are removed in v0.7.0.

package iogpu

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/objectivec"
	"unsafe"
)

// NewGPUMTLEventWithDeviceRef is the pre-v0.6.19 name of NewIOGPUMTLEventWithDeviceRef.
//
// Deprecated: use NewIOGPUMTLEventWithDeviceRef.
//
//go:fix inline
func NewGPUMTLEventWithDeviceRef(ref *uintptr) IOGPUMTLEvent {
	return NewIOGPUMTLEventWithDeviceRef(ref)
}

// NewGPUMTLEventWithDeviceRefOptions is the pre-v0.6.19 name of NewIOGPUMTLEventWithDeviceRefOptions.
//
// Deprecated: use NewIOGPUMTLEventWithDeviceRefOptions.
//
//go:fix inline
func NewGPUMTLEventWithDeviceRefOptions(ref *uintptr, options uint64) IOGPUMTLEvent {
	return NewIOGPUMTLEventWithDeviceRefOptions(ref, options)
}

// NewGPUMTLFenceWithDevice is the pre-v0.6.19 name of NewIOGPUMTLFenceWithDevice.
//
// Deprecated: use NewIOGPUMTLFenceWithDevice.
//
//go:fix inline
func NewGPUMTLFenceWithDevice(device *uintptr) IOGPUMTLFence {
	return NewIOGPUMTLFenceWithDevice(device)
}

// NewGPUMTLLateEvalEventWithDevice is the pre-v0.6.19 name of NewIOGPUMTLLateEvalEventWithDevice.
//
// Deprecated: use NewIOGPUMTLLateEvalEventWithDevice.
//
//go:fix inline
func NewGPUMTLLateEvalEventWithDevice(device *uintptr) IOGPUMTLLateEvalEvent {
	return NewIOGPUMTLLateEvalEventWithDevice(device)
}

// NewGPUMetal4CommandAllocatorWithDevice is the pre-v0.6.19 name of NewIOGPUMetal4CommandAllocatorWithDevice.
//
// Deprecated: use NewIOGPUMetal4CommandAllocatorWithDevice.
//
//go:fix inline
func NewGPUMetal4CommandAllocatorWithDevice(device objectivec.IObject) IOGPUMetal4CommandAllocator {
	return NewIOGPUMetal4CommandAllocatorWithDevice(device)
}

// NewGPUMetal4CommandAllocatorWithDeviceAndAliasToDevicePools is the pre-v0.6.19 name of NewIOGPUMetal4CommandAllocatorWithDeviceAndAliasToDevicePools.
//
// Deprecated: use NewIOGPUMetal4CommandAllocatorWithDeviceAndAliasToDevicePools.
//
//go:fix inline
func NewGPUMetal4CommandAllocatorWithDeviceAndAliasToDevicePools(pools objectivec.IObject) IOGPUMetal4CommandAllocator {
	return NewIOGPUMetal4CommandAllocatorWithDeviceAndAliasToDevicePools(pools)
}

// NewGPUMetal4CommandAllocatorWithDeviceDescriptor is the pre-v0.6.19 name of NewIOGPUMetal4CommandAllocatorWithDeviceDescriptor.
//
// Deprecated: use NewIOGPUMetal4CommandAllocatorWithDeviceDescriptor.
//
//go:fix inline
func NewGPUMetal4CommandAllocatorWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) IOGPUMetal4CommandAllocator {
	return NewIOGPUMetal4CommandAllocatorWithDeviceDescriptor(device, descriptor)
}

// NewGPUMetal4CommandBufferWithDevice is the pre-v0.6.19 name of NewIOGPUMetal4CommandBufferWithDevice.
//
// Deprecated: use NewIOGPUMetal4CommandBufferWithDevice.
//
//go:fix inline
func NewGPUMetal4CommandBufferWithDevice(device objectivec.IObject) IOGPUMetal4CommandBuffer {
	return NewIOGPUMetal4CommandBufferWithDevice(device)
}

// NewGPUMetal4CommandQueueIOGPUMTL4CommandQueueDescriptorArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetal4CommandQueueIOGPUMTL4CommandQueueDescriptorArgsArgsSize.
//
// Deprecated: use NewIOGPUMetal4CommandQueueIOGPUMTL4CommandQueueDescriptorArgsArgsSize.
//
//go:fix inline
func NewGPUMetal4CommandQueueIOGPUMTL4CommandQueueDescriptorArgsArgsSize(queue objectivec.IObject, descriptor objectivec.IObject, args *IOGPUDeviceNewCommandQueueArgs, size uint32) IOGPUMetal4CommandQueue {
	return NewIOGPUMetal4CommandQueueIOGPUMTL4CommandQueueDescriptorArgsArgsSize(queue, descriptor, args, size)
}

// NewGPUMetal4CommandQueueWithDevice is the pre-v0.6.19 name of NewIOGPUMetal4CommandQueueWithDevice.
//
// Deprecated: use NewIOGPUMetal4CommandQueueWithDevice.
//
//go:fix inline
func NewGPUMetal4CommandQueueWithDevice(device objectivec.IObject) IOGPUMetal4CommandQueue {
	return NewIOGPUMetal4CommandQueueWithDevice(device)
}

// NewGPUMetal4CommandQueueWithDeviceDescriptor is the pre-v0.6.19 name of NewIOGPUMetal4CommandQueueWithDeviceDescriptor.
//
// Deprecated: use NewIOGPUMetal4CommandQueueWithDeviceDescriptor.
//
//go:fix inline
func NewGPUMetal4CommandQueueWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) IOGPUMetal4CommandQueue {
	return NewIOGPUMetal4CommandQueueWithDeviceDescriptor(device, descriptor)
}

// NewGPUMetal4CommandQueueWithDeviceDescriptorArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetal4CommandQueueWithDeviceDescriptorArgsArgsSize.
//
// Deprecated: use NewIOGPUMetal4CommandQueueWithDeviceDescriptorArgsArgsSize.
//
//go:fix inline
func NewGPUMetal4CommandQueueWithDeviceDescriptorArgsArgsSize(device objectivec.IObject, descriptor objectivec.IObject, args *IOGPUDeviceNewCommandQueueArgs, size uint32) IOGPUMetal4CommandQueue {
	return NewIOGPUMetal4CommandQueueWithDeviceDescriptorArgsArgsSize(device, descriptor, args, size)
}

// NewGPUMetal4ComputeCommandEncoderWithCommandAllocator is the pre-v0.6.19 name of NewIOGPUMetal4ComputeCommandEncoderWithCommandAllocator.
//
// Deprecated: use NewIOGPUMetal4ComputeCommandEncoderWithCommandAllocator.
//
//go:fix inline
func NewGPUMetal4ComputeCommandEncoderWithCommandAllocator(allocator objectivec.IObject) IOGPUMetal4ComputeCommandEncoder {
	return NewIOGPUMetal4ComputeCommandEncoderWithCommandAllocator(allocator)
}

// NewGPUMetal4MachineLearningCommandEncoderWithCommandBufferAllocator is the pre-v0.6.19 name of NewIOGPUMetal4MachineLearningCommandEncoderWithCommandBufferAllocator.
//
// Deprecated: use NewIOGPUMetal4MachineLearningCommandEncoderWithCommandBufferAllocator.
//
//go:fix inline
func NewGPUMetal4MachineLearningCommandEncoderWithCommandBufferAllocator(buffer objectivec.IObject, allocator objectivec.IObject) IOGPUMetal4MachineLearningCommandEncoder {
	return NewIOGPUMetal4MachineLearningCommandEncoderWithCommandBufferAllocator(buffer, allocator)
}

// NewGPUMetal4RenderCommandEncoderWithCommandAllocator is the pre-v0.6.19 name of NewIOGPUMetal4RenderCommandEncoderWithCommandAllocator.
//
// Deprecated: use NewIOGPUMetal4RenderCommandEncoderWithCommandAllocator.
//
//go:fix inline
func NewGPUMetal4RenderCommandEncoderWithCommandAllocator(allocator objectivec.IObject) IOGPUMetal4RenderCommandEncoder {
	return NewIOGPUMetal4RenderCommandEncoderWithCommandAllocator(allocator)
}

// NewGPUMetalAccelerationStructureMemorylessDescriptor is the pre-v0.6.19 name of NewIOGPUMetalAccelerationStructureMemorylessDescriptor.
//
// Deprecated: use NewIOGPUMetalAccelerationStructureMemorylessDescriptor.
//
//go:fix inline
func NewGPUMetalAccelerationStructureMemorylessDescriptor(memoryless objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalAccelerationStructure {
	return NewIOGPUMetalAccelerationStructureMemorylessDescriptor(memoryless, descriptor)
}

// NewGPUMetalAccelerationStructureStandinWithDevice is the pre-v0.6.19 name of NewIOGPUMetalAccelerationStructureStandinWithDevice.
//
// Deprecated: use NewIOGPUMetalAccelerationStructureStandinWithDevice.
//
//go:fix inline
func NewGPUMetalAccelerationStructureStandinWithDevice(device objectivec.IObject) IOGPUMetalAccelerationStructure {
	return NewIOGPUMetalAccelerationStructureStandinWithDevice(device)
}

// NewGPUMetalAccelerationStructureWithBufferOffset is the pre-v0.6.19 name of NewIOGPUMetalAccelerationStructureWithBufferOffset.
//
// Deprecated: use NewIOGPUMetalAccelerationStructureWithBufferOffset.
//
//go:fix inline
func NewGPUMetalAccelerationStructureWithBufferOffset(buffer objectivec.IObject, offset uint64) IOGPUMetalAccelerationStructure {
	return NewIOGPUMetalAccelerationStructureWithBufferOffset(buffer, offset)
}

// NewGPUMetalAccelerationStructureWithBufferOffsetResourceIndex is the pre-v0.6.19 name of NewIOGPUMetalAccelerationStructureWithBufferOffsetResourceIndex.
//
// Deprecated: use NewIOGPUMetalAccelerationStructureWithBufferOffsetResourceIndex.
//
//go:fix inline
func NewGPUMetalAccelerationStructureWithBufferOffsetResourceIndex(buffer objectivec.IObject, offset uint64, index uint64) IOGPUMetalAccelerationStructure {
	return NewIOGPUMetalAccelerationStructureWithBufferOffsetResourceIndex(buffer, offset, index)
}

// NewGPUMetalAccelerationStructureWithDeviceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalAccelerationStructureWithDeviceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalAccelerationStructureWithDeviceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalAccelerationStructureWithDeviceOptionsArgsArgsSize(device objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalAccelerationStructure {
	return NewIOGPUMetalAccelerationStructureWithDeviceOptionsArgsArgsSize(device, options, args, size)
}

// NewGPUMetalAccelerationStructureWithDeviceRemoteStorageResourceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalAccelerationStructureWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalAccelerationStructureWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalAccelerationStructureWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device objectivec.IObject, resource objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalAccelerationStructure {
	return NewIOGPUMetalAccelerationStructureWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device, resource, options, args, size)
}

// NewGPUMetalAccelerationStructureWithResource is the pre-v0.6.19 name of NewIOGPUMetalAccelerationStructureWithResource.
//
// Deprecated: use NewIOGPUMetalAccelerationStructureWithResource.
//
//go:fix inline
func NewGPUMetalAccelerationStructureWithResource(resource objectivec.IObject) IOGPUMetalAccelerationStructure {
	return NewIOGPUMetalAccelerationStructureWithResource(resource)
}

// NewGPUMetalBlitCommandEncoderWithCommandBuffer is the pre-v0.6.19 name of NewIOGPUMetalBlitCommandEncoderWithCommandBuffer.
//
// Deprecated: use NewIOGPUMetalBlitCommandEncoderWithCommandBuffer.
//
//go:fix inline
func NewGPUMetalBlitCommandEncoderWithCommandBuffer(buffer objectivec.IObject) IOGPUMetalBlitCommandEncoder {
	return NewIOGPUMetalBlitCommandEncoderWithCommandBuffer(buffer)
}

// NewGPUMetalBufferMemorylessDescriptor is the pre-v0.6.19 name of NewIOGPUMetalBufferMemorylessDescriptor.
//
// Deprecated: use NewIOGPUMetalBufferMemorylessDescriptor.
//
//go:fix inline
func NewGPUMetalBufferMemorylessDescriptor(memoryless objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferMemorylessDescriptor(memoryless, descriptor)
}

// NewGPUMetalBufferStandinWithDevice is the pre-v0.6.19 name of NewIOGPUMetalBufferStandinWithDevice.
//
// Deprecated: use NewIOGPUMetalBufferStandinWithDevice.
//
//go:fix inline
func NewGPUMetalBufferStandinWithDevice(device objectivec.IObject) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferStandinWithDevice(device)
}

// NewGPUMetalBufferWithDeviceAddressRangesAddressRangeCountLengthOptionsGpuAddressArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalBufferWithDeviceAddressRangesAddressRangeCountLengthOptionsGpuAddressArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalBufferWithDeviceAddressRangesAddressRangeCountLengthOptionsGpuAddressArgsArgsSize.
//
//go:fix inline
func NewGPUMetalBufferWithDeviceAddressRangesAddressRangeCountLengthOptionsGpuAddressArgsArgsSize(device objectivec.IObject, ranges *IOGPUAddressRange, count uint64, length uint64, options uint64, address uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferWithDeviceAddressRangesAddressRangeCountLengthOptionsGpuAddressArgsArgsSize(device, ranges, count, length, options, address, args, size)
}

// NewGPUMetalBufferWithDeviceIosurfaceArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalBufferWithDeviceIosurfaceArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalBufferWithDeviceIosurfaceArgsArgsSize.
//
//go:fix inline
func NewGPUMetalBufferWithDeviceIosurfaceArgsArgsSize(device objectivec.IObject, iosurface iosurface.IOSurfaceRef, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferWithDeviceIosurfaceArgsArgsSize(device, iosurface, args, size)
}

// NewGPUMetalBufferWithDeviceIosurfaceGpuAddressArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalBufferWithDeviceIosurfaceGpuAddressArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalBufferWithDeviceIosurfaceGpuAddressArgsArgsSize.
//
//go:fix inline
func NewGPUMetalBufferWithDeviceIosurfaceGpuAddressArgsArgsSize(device objectivec.IObject, iosurface iosurface.IOSurfaceRef, address uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferWithDeviceIosurfaceGpuAddressArgsArgsSize(device, iosurface, address, args, size)
}

// NewGPUMetalBufferWithDeviceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalBufferWithDeviceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalBufferWithDeviceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalBufferWithDeviceOptionsArgsArgsSize(device objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferWithDeviceOptionsArgsArgsSize(device, options, args, size)
}

// NewGPUMetalBufferWithDeviceRemoteStorageBufferArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalBufferWithDeviceRemoteStorageBufferArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalBufferWithDeviceRemoteStorageBufferArgsArgsSize.
//
//go:fix inline
func NewGPUMetalBufferWithDeviceRemoteStorageBufferArgsArgsSize(device objectivec.IObject, buffer objectivec.IObject, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferWithDeviceRemoteStorageBufferArgsArgsSize(device, buffer, args, size)
}

// NewGPUMetalBufferWithDeviceRemoteStorageResourceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalBufferWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalBufferWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalBufferWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device objectivec.IObject, resource objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device, resource, options, args, size)
}

// NewGPUMetalBufferWithHeapResourceOffsetLength is the pre-v0.6.19 name of NewIOGPUMetalBufferWithHeapResourceOffsetLength.
//
// Deprecated: use NewIOGPUMetalBufferWithHeapResourceOffsetLength.
//
//go:fix inline
func NewGPUMetalBufferWithHeapResourceOffsetLength(heap objectivec.IObject, resource objectivec.IObject, offset uint64, length uint64) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferWithHeapResourceOffsetLength(heap, resource, offset, length)
}

// NewGPUMetalBufferWithHeapResourceOffsetLengthGpuTag is the pre-v0.6.19 name of NewIOGPUMetalBufferWithHeapResourceOffsetLengthGpuTag.
//
// Deprecated: use NewIOGPUMetalBufferWithHeapResourceOffsetLengthGpuTag.
//
//go:fix inline
func NewGPUMetalBufferWithHeapResourceOffsetLengthGpuTag(heap objectivec.IObject, resource objectivec.IObject, offset uint64, length uint64, tag uint64) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferWithHeapResourceOffsetLengthGpuTag(heap, resource, offset, length, tag)
}

// NewGPUMetalBufferWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalBufferWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalBufferWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSize.
//
//go:fix inline
func NewGPUMetalBufferWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSize(buffer objectivec.IObject, index int16, index2 int16, offset uint64, length uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSize(buffer, index, index2, offset, length, args, size)
}

// NewGPUMetalBufferWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSizeGpuTag is the pre-v0.6.19 name of NewIOGPUMetalBufferWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSizeGpuTag.
//
// Deprecated: use NewIOGPUMetalBufferWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSizeGpuTag.
//
//go:fix inline
func NewGPUMetalBufferWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSizeGpuTag(buffer objectivec.IObject, index int16, index2 int16, offset uint64, length uint64, args *IOGPUNewResourceArgs, size uint32, tag uint64) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSizeGpuTag(buffer, index, index2, offset, length, args, size, tag)
}

// NewGPUMetalBufferWithResource is the pre-v0.6.19 name of NewIOGPUMetalBufferWithResource.
//
// Deprecated: use NewIOGPUMetalBufferWithResource.
//
//go:fix inline
func NewGPUMetalBufferWithResource(resource objectivec.IObject) IOGPUMetalBuffer {
	return NewIOGPUMetalBufferWithResource(resource)
}

// NewGPUMetalCommandBufferWithQueueRetainedReferences is the pre-v0.6.19 name of NewIOGPUMetalCommandBufferWithQueueRetainedReferences.
//
// Deprecated: use NewIOGPUMetalCommandBufferWithQueueRetainedReferences.
//
//go:fix inline
func NewGPUMetalCommandBufferWithQueueRetainedReferences(queue objectivec.IObject, references bool) IOGPUMetalCommandBuffer {
	return NewIOGPUMetalCommandBufferWithQueueRetainedReferences(queue, references)
}

// NewGPUMetalCommandBufferWithQueueRetainedReferencesSynchronousDebugMode is the pre-v0.6.19 name of NewIOGPUMetalCommandBufferWithQueueRetainedReferencesSynchronousDebugMode.
//
// Deprecated: use NewIOGPUMetalCommandBufferWithQueueRetainedReferencesSynchronousDebugMode.
//
//go:fix inline
func NewGPUMetalCommandBufferWithQueueRetainedReferencesSynchronousDebugMode(queue objectivec.IObject, references bool, mode bool) IOGPUMetalCommandBuffer {
	return NewIOGPUMetalCommandBufferWithQueueRetainedReferencesSynchronousDebugMode(queue, references, mode)
}

// NewGPUMetalCommandEncoderWithCommandBuffer is the pre-v0.6.19 name of NewIOGPUMetalCommandEncoderWithCommandBuffer.
//
// Deprecated: use NewIOGPUMetalCommandEncoderWithCommandBuffer.
//
//go:fix inline
func NewGPUMetalCommandEncoderWithCommandBuffer(buffer objectivec.IObject) IOGPUMetalCommandEncoder {
	return NewIOGPUMetalCommandEncoderWithCommandBuffer(buffer)
}

// NewGPUMetalCommandQueueWithDeviceDescriptor is the pre-v0.6.19 name of NewIOGPUMetalCommandQueueWithDeviceDescriptor.
//
// Deprecated: use NewIOGPUMetalCommandQueueWithDeviceDescriptor.
//
//go:fix inline
func NewGPUMetalCommandQueueWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalCommandQueue {
	return NewIOGPUMetalCommandQueueWithDeviceDescriptor(device, descriptor)
}

// NewGPUMetalCommandQueueWithDeviceDescriptorArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalCommandQueueWithDeviceDescriptorArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalCommandQueueWithDeviceDescriptorArgsArgsSize.
//
//go:fix inline
func NewGPUMetalCommandQueueWithDeviceDescriptorArgsArgsSize(device objectivec.IObject, descriptor objectivec.IObject, args *IOGPUDeviceNewCommandQueueArgs, size uint32) IOGPUMetalCommandQueue {
	return NewIOGPUMetalCommandQueueWithDeviceDescriptorArgsArgsSize(device, descriptor, args, size)
}

// NewGPUMetalComputeCommandEncoderWithCommandBuffer is the pre-v0.6.19 name of NewIOGPUMetalComputeCommandEncoderWithCommandBuffer.
//
// Deprecated: use NewIOGPUMetalComputeCommandEncoderWithCommandBuffer.
//
//go:fix inline
func NewGPUMetalComputeCommandEncoderWithCommandBuffer(buffer objectivec.IObject) IOGPUMetalComputeCommandEncoder {
	return NewIOGPUMetalComputeCommandEncoderWithCommandBuffer(buffer)
}

// NewGPUMetalDebugCommandEncoderWithCommandBuffer is the pre-v0.6.19 name of NewIOGPUMetalDebugCommandEncoderWithCommandBuffer.
//
// Deprecated: use NewIOGPUMetalDebugCommandEncoderWithCommandBuffer.
//
//go:fix inline
func NewGPUMetalDebugCommandEncoderWithCommandBuffer(buffer objectivec.IObject) IOGPUMetalDebugCommandEncoder {
	return NewIOGPUMetalDebugCommandEncoderWithCommandBuffer(buffer)
}

// NewGPUMetalDeviceAssertionWithDeviceAssertionTypeOptions is the pre-v0.6.19 name of NewIOGPUMetalDeviceAssertionWithDeviceAssertionTypeOptions.
//
// Deprecated: use NewIOGPUMetalDeviceAssertionWithDeviceAssertionTypeOptions.
//
//go:fix inline
func NewGPUMetalDeviceAssertionWithDeviceAssertionTypeOptions(device objectivec.IObject, type_ uint64, options uint64) IOGPUMetalDeviceAssertion {
	return NewIOGPUMetalDeviceAssertionWithDeviceAssertionTypeOptions(device, type_, options)
}

// NewGPUMetalDeviceShmemPoolWithDeviceResourceClassShmemSizeShmemTypeOptions is the pre-v0.6.19 name of NewIOGPUMetalDeviceShmemPoolWithDeviceResourceClassShmemSizeShmemTypeOptions.
//
// Deprecated: use NewIOGPUMetalDeviceShmemPoolWithDeviceResourceClassShmemSizeShmemTypeOptions.
//
//go:fix inline
func NewGPUMetalDeviceShmemPoolWithDeviceResourceClassShmemSizeShmemTypeOptions(device objectivec.IObject, class objectivec.Class, size uint32, type_ int, options objectivec.IObject) IOGPUMetalDeviceShmemPool {
	return NewIOGPUMetalDeviceShmemPoolWithDeviceResourceClassShmemSizeShmemTypeOptions(device, class, size, int32(type_), options)
}

// NewGPUMetalDeviceShmemWithDeviceShmemSizeShmemType is the pre-v0.6.19 name of NewIOGPUMetalDeviceShmemWithDeviceShmemSizeShmemType.
//
// Deprecated: use NewIOGPUMetalDeviceShmemWithDeviceShmemSizeShmemType.
//
//go:fix inline
func NewGPUMetalDeviceShmemWithDeviceShmemSizeShmemType(device objectivec.IObject, size uint32, type_ int) IOGPUMetalDeviceShmem {
	return NewIOGPUMetalDeviceShmemWithDeviceShmemSizeShmemType(device, size, int32(type_))
}

// NewGPUMetalDeviceWithAcceleratorPort is the pre-v0.6.19 name of NewIOGPUMetalDeviceWithAcceleratorPort.
//
// Deprecated: use NewIOGPUMetalDeviceWithAcceleratorPort.
//
//go:fix inline
func NewGPUMetalDeviceWithAcceleratorPort(port uint32) IOGPUMetalDevice {
	return NewIOGPUMetalDeviceWithAcceleratorPort(port)
}

// NewGPUMetalDeviceWithAcceleratorPortOptions is the pre-v0.6.19 name of NewIOGPUMetalDeviceWithAcceleratorPortOptions.
//
// Deprecated: use NewIOGPUMetalDeviceWithAcceleratorPortOptions.
//
//go:fix inline
func NewGPUMetalDeviceWithAcceleratorPortOptions(port uint32, options uint64) IOGPUMetalDevice {
	return NewIOGPUMetalDeviceWithAcceleratorPortOptions(port, options)
}

// NewGPUMetalFenceWithDevice is the pre-v0.6.19 name of NewIOGPUMetalFenceWithDevice.
//
// Deprecated: use NewIOGPUMetalFenceWithDevice.
//
//go:fix inline
func NewGPUMetalFenceWithDevice(device objectivec.IObject) IOGPUMetalFence {
	return NewIOGPUMetalFenceWithDevice(device)
}

// NewGPUMetalGLDrawableWithDevice is the pre-v0.6.19 name of NewIOGPUMetalGLDrawableWithDevice.
//
// Deprecated: use NewIOGPUMetalGLDrawableWithDevice.
//
//go:fix inline
func NewGPUMetalGLDrawableWithDevice(device objectivec.IObject) IOGPUMetalGLDrawable {
	return NewIOGPUMetalGLDrawableWithDevice(device)
}

// NewGPUMetalHeapWithDeviceSizeOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalHeapWithDeviceSizeOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalHeapWithDeviceSizeOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalHeapWithDeviceSizeOptionsArgsArgsSize(device objectivec.IObject, size uint64, options uint64, args *IOGPUNewResourceArgs, size2 uint32) IOGPUMetalHeap {
	return NewIOGPUMetalHeapWithDeviceSizeOptionsArgsArgsSize(device, size, options, args, size2)
}

// NewGPUMetalHeapWithDeviceSizeOptionsArgsArgsSizeDesc is the pre-v0.6.19 name of NewIOGPUMetalHeapWithDeviceSizeOptionsArgsArgsSizeDesc.
//
// Deprecated: use NewIOGPUMetalHeapWithDeviceSizeOptionsArgsArgsSizeDesc.
//
//go:fix inline
func NewGPUMetalHeapWithDeviceSizeOptionsArgsArgsSizeDesc(device objectivec.IObject, size uint64, options uint64, args *IOGPUNewResourceArgs, size2 uint32, desc objectivec.IObject) IOGPUMetalHeap {
	return NewIOGPUMetalHeapWithDeviceSizeOptionsArgsArgsSizeDesc(device, size, options, args, size2, desc)
}

// NewGPUMetalIOCommandBufferWithQueue is the pre-v0.6.19 name of NewIOGPUMetalIOCommandBufferWithQueue.
//
// Deprecated: use NewIOGPUMetalIOCommandBufferWithQueue.
//
//go:fix inline
func NewGPUMetalIOCommandBufferWithQueue(queue objectivec.IObject) IOGPUMetalIOCommandBuffer {
	return NewIOGPUMetalIOCommandBufferWithQueue(queue)
}

// NewGPUMetalIOCommandBufferWithQueueResourceListRetained is the pre-v0.6.19 name of NewIOGPUMetalIOCommandBufferWithQueueResourceListRetained.
//
// Deprecated: use NewIOGPUMetalIOCommandBufferWithQueueResourceListRetained.
//
//go:fix inline
func NewGPUMetalIOCommandBufferWithQueueResourceListRetained(queue objectivec.IObject, list objectivec.IObject, retained bool) IOGPUMetalIOCommandBuffer {
	return NewIOGPUMetalIOCommandBufferWithQueueResourceListRetained(queue, list, retained)
}

// NewGPUMetalIOCommandQueueWithDeviceDescriptor is the pre-v0.6.19 name of NewIOGPUMetalIOCommandQueueWithDeviceDescriptor.
//
// Deprecated: use NewIOGPUMetalIOCommandQueueWithDeviceDescriptor.
//
//go:fix inline
func NewGPUMetalIOCommandQueueWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalIOCommandQueue {
	return NewIOGPUMetalIOCommandQueueWithDeviceDescriptor(device, descriptor)
}

// NewGPUMetalIOHandleCompressedWithDevicePathCompressionTypeErrorUncached is the pre-v0.6.19 name of NewIOGPUMetalIOHandleCompressedWithDevicePathCompressionTypeErrorUncached.
//
// Deprecated: use NewIOGPUMetalIOHandleCompressedWithDevicePathCompressionTypeErrorUncached.
//
//go:fix inline
func NewGPUMetalIOHandleCompressedWithDevicePathCompressionTypeErrorUncached(device objectivec.IObject, path string, type_ int64, error_ []objectivec.IObject, uncached bool) IOGPUMetalIOHandleCompressed {
	return NewIOGPUMetalIOHandleCompressedWithDevicePathCompressionTypeErrorUncached(device, path, type_, error_, uncached)
}

// NewGPUMetalIOHandleRawWithDevicePathErrorUncached is the pre-v0.6.19 name of NewIOGPUMetalIOHandleRawWithDevicePathErrorUncached.
//
// Deprecated: use NewIOGPUMetalIOHandleRawWithDevicePathErrorUncached.
//
//go:fix inline
func NewGPUMetalIOHandleRawWithDevicePathErrorUncached(device objectivec.IObject, path string, error_ []objectivec.IObject, uncached bool) IOGPUMetalIOHandleRaw {
	return NewIOGPUMetalIOHandleRawWithDevicePathErrorUncached(device, path, error_, uncached)
}

// NewGPUMetalIndirectCommandBufferMemorylessDescriptor is the pre-v0.6.19 name of NewIOGPUMetalIndirectCommandBufferMemorylessDescriptor.
//
// Deprecated: use NewIOGPUMetalIndirectCommandBufferMemorylessDescriptor.
//
//go:fix inline
func NewGPUMetalIndirectCommandBufferMemorylessDescriptor(memoryless objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalIndirectCommandBuffer {
	return NewIOGPUMetalIndirectCommandBufferMemorylessDescriptor(memoryless, descriptor)
}

// NewGPUMetalIndirectCommandBufferStandinWithDevice is the pre-v0.6.19 name of NewIOGPUMetalIndirectCommandBufferStandinWithDevice.
//
// Deprecated: use NewIOGPUMetalIndirectCommandBufferStandinWithDevice.
//
//go:fix inline
func NewGPUMetalIndirectCommandBufferStandinWithDevice(device objectivec.IObject) IOGPUMetalIndirectCommandBuffer {
	return NewIOGPUMetalIndirectCommandBufferStandinWithDevice(device)
}

// NewGPUMetalIndirectCommandBufferWithBufferDescriptorMaxCommandCount is the pre-v0.6.19 name of NewIOGPUMetalIndirectCommandBufferWithBufferDescriptorMaxCommandCount.
//
// Deprecated: use NewIOGPUMetalIndirectCommandBufferWithBufferDescriptorMaxCommandCount.
//
//go:fix inline
func NewGPUMetalIndirectCommandBufferWithBufferDescriptorMaxCommandCount(buffer objectivec.IObject, descriptor objectivec.IObject, count uint64) IOGPUMetalIndirectCommandBuffer {
	return NewIOGPUMetalIndirectCommandBufferWithBufferDescriptorMaxCommandCount(buffer, descriptor, count)
}

// NewGPUMetalIndirectCommandBufferWithDeviceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalIndirectCommandBufferWithDeviceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalIndirectCommandBufferWithDeviceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalIndirectCommandBufferWithDeviceOptionsArgsArgsSize(device objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalIndirectCommandBuffer {
	return NewIOGPUMetalIndirectCommandBufferWithDeviceOptionsArgsArgsSize(device, options, args, size)
}

// NewGPUMetalIndirectCommandBufferWithDeviceRemoteStorageResourceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalIndirectCommandBufferWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalIndirectCommandBufferWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalIndirectCommandBufferWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device objectivec.IObject, resource objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalIndirectCommandBuffer {
	return NewIOGPUMetalIndirectCommandBufferWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device, resource, options, args, size)
}

// NewGPUMetalIndirectCommandBufferWithResource is the pre-v0.6.19 name of NewIOGPUMetalIndirectCommandBufferWithResource.
//
// Deprecated: use NewIOGPUMetalIndirectCommandBufferWithResource.
//
//go:fix inline
func NewGPUMetalIndirectCommandBufferWithResource(resource objectivec.IObject) IOGPUMetalIndirectCommandBuffer {
	return NewIOGPUMetalIndirectCommandBufferWithResource(resource)
}

// NewGPUMetalIntersectionFunctionTableMemorylessDescriptor is the pre-v0.6.19 name of NewIOGPUMetalIntersectionFunctionTableMemorylessDescriptor.
//
// Deprecated: use NewIOGPUMetalIntersectionFunctionTableMemorylessDescriptor.
//
//go:fix inline
func NewGPUMetalIntersectionFunctionTableMemorylessDescriptor(memoryless objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalIntersectionFunctionTable {
	return NewIOGPUMetalIntersectionFunctionTableMemorylessDescriptor(memoryless, descriptor)
}

// NewGPUMetalIntersectionFunctionTableStandinWithDevice is the pre-v0.6.19 name of NewIOGPUMetalIntersectionFunctionTableStandinWithDevice.
//
// Deprecated: use NewIOGPUMetalIntersectionFunctionTableStandinWithDevice.
//
//go:fix inline
func NewGPUMetalIntersectionFunctionTableStandinWithDevice(device objectivec.IObject) IOGPUMetalIntersectionFunctionTable {
	return NewIOGPUMetalIntersectionFunctionTableStandinWithDevice(device)
}

// NewGPUMetalIntersectionFunctionTableWithDeviceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalIntersectionFunctionTableWithDeviceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalIntersectionFunctionTableWithDeviceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalIntersectionFunctionTableWithDeviceOptionsArgsArgsSize(device objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalIntersectionFunctionTable {
	return NewIOGPUMetalIntersectionFunctionTableWithDeviceOptionsArgsArgsSize(device, options, args, size)
}

// NewGPUMetalIntersectionFunctionTableWithDeviceRemoteStorageResourceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalIntersectionFunctionTableWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalIntersectionFunctionTableWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalIntersectionFunctionTableWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device objectivec.IObject, resource objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalIntersectionFunctionTable {
	return NewIOGPUMetalIntersectionFunctionTableWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device, resource, options, args, size)
}

// NewGPUMetalIntersectionFunctionTableWithResource is the pre-v0.6.19 name of NewIOGPUMetalIntersectionFunctionTableWithResource.
//
// Deprecated: use NewIOGPUMetalIntersectionFunctionTableWithResource.
//
//go:fix inline
func NewGPUMetalIntersectionFunctionTableWithResource(resource objectivec.IObject) IOGPUMetalIntersectionFunctionTable {
	return NewIOGPUMetalIntersectionFunctionTableWithResource(resource)
}

// NewGPUMetalIntersectionFunctionTableWithVisibleFunctionTable is the pre-v0.6.19 name of NewIOGPUMetalIntersectionFunctionTableWithVisibleFunctionTable.
//
// Deprecated: use NewIOGPUMetalIntersectionFunctionTableWithVisibleFunctionTable.
//
//go:fix inline
func NewGPUMetalIntersectionFunctionTableWithVisibleFunctionTable(table objectivec.IObject) IOGPUMetalIntersectionFunctionTable {
	return NewIOGPUMetalIntersectionFunctionTableWithVisibleFunctionTable(table)
}

// NewGPUMetalParallelRenderCommandEncoderWithCommandBufferRenderPassDescriptor is the pre-v0.6.19 name of NewIOGPUMetalParallelRenderCommandEncoderWithCommandBufferRenderPassDescriptor.
//
// Deprecated: use NewIOGPUMetalParallelRenderCommandEncoderWithCommandBufferRenderPassDescriptor.
//
//go:fix inline
func NewGPUMetalParallelRenderCommandEncoderWithCommandBufferRenderPassDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalParallelRenderCommandEncoder {
	return NewIOGPUMetalParallelRenderCommandEncoderWithCommandBufferRenderPassDescriptor(buffer, descriptor)
}

// NewGPUMetalPooledResourceMemorylessDescriptor is the pre-v0.6.19 name of NewIOGPUMetalPooledResourceMemorylessDescriptor.
//
// Deprecated: use NewIOGPUMetalPooledResourceMemorylessDescriptor.
//
//go:fix inline
func NewGPUMetalPooledResourceMemorylessDescriptor(memoryless objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalPooledResource {
	return NewIOGPUMetalPooledResourceMemorylessDescriptor(memoryless, descriptor)
}

// NewGPUMetalPooledResourceStandinWithDevice is the pre-v0.6.19 name of NewIOGPUMetalPooledResourceStandinWithDevice.
//
// Deprecated: use NewIOGPUMetalPooledResourceStandinWithDevice.
//
//go:fix inline
func NewGPUMetalPooledResourceStandinWithDevice(device objectivec.IObject) IOGPUMetalPooledResource {
	return NewIOGPUMetalPooledResourceStandinWithDevice(device)
}

// NewGPUMetalPooledResourceWithDeviceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalPooledResourceWithDeviceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalPooledResourceWithDeviceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalPooledResourceWithDeviceOptionsArgsArgsSize(device objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalPooledResource {
	return NewIOGPUMetalPooledResourceWithDeviceOptionsArgsArgsSize(device, options, args, size)
}

// NewGPUMetalPooledResourceWithDeviceRemoteStorageResourceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalPooledResourceWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalPooledResourceWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalPooledResourceWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device objectivec.IObject, resource objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalPooledResource {
	return NewIOGPUMetalPooledResourceWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device, resource, options, args, size)
}

// NewGPUMetalPooledResourceWithResource is the pre-v0.6.19 name of NewIOGPUMetalPooledResourceWithResource.
//
// Deprecated: use NewIOGPUMetalPooledResourceWithResource.
//
//go:fix inline
func NewGPUMetalPooledResourceWithResource(resource objectivec.IObject) IOGPUMetalPooledResource {
	return NewIOGPUMetalPooledResourceWithResource(resource)
}

// NewGPUMetalRenderCommandEncoderWithCommandBuffer is the pre-v0.6.19 name of NewIOGPUMetalRenderCommandEncoderWithCommandBuffer.
//
// Deprecated: use NewIOGPUMetalRenderCommandEncoderWithCommandBuffer.
//
//go:fix inline
func NewGPUMetalRenderCommandEncoderWithCommandBuffer(buffer objectivec.IObject) IOGPUMetalRenderCommandEncoder {
	return NewIOGPUMetalRenderCommandEncoderWithCommandBuffer(buffer)
}

// NewGPUMetalRenderCommandEncoderWithCommandBufferDescriptor is the pre-v0.6.19 name of NewIOGPUMetalRenderCommandEncoderWithCommandBufferDescriptor.
//
// Deprecated: use NewIOGPUMetalRenderCommandEncoderWithCommandBufferDescriptor.
//
//go:fix inline
func NewGPUMetalRenderCommandEncoderWithCommandBufferDescriptor(buffer objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalRenderCommandEncoder {
	return NewIOGPUMetalRenderCommandEncoderWithCommandBufferDescriptor(buffer, descriptor)
}

// NewGPUMetalResidencySetWithDeviceDescriptorArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalResidencySetWithDeviceDescriptorArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalResidencySetWithDeviceDescriptorArgsArgsSize.
//
//go:fix inline
func NewGPUMetalResidencySetWithDeviceDescriptorArgsArgsSize(device objectivec.IObject, descriptor objectivec.IObject, args *IOGPUNewResourceArgs, size uint64) IOGPUMetalResidencySet {
	return NewIOGPUMetalResidencySetWithDeviceDescriptorArgsArgsSize(device, descriptor, args, size)
}

// NewGPUMetalResourceMemorylessDescriptor is the pre-v0.6.19 name of NewIOGPUMetalResourceMemorylessDescriptor.
//
// Deprecated: use NewIOGPUMetalResourceMemorylessDescriptor.
//
//go:fix inline
func NewGPUMetalResourceMemorylessDescriptor(memoryless objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalResource {
	return NewIOGPUMetalResourceMemorylessDescriptor(memoryless, descriptor)
}

// NewGPUMetalResourcePoolWithDeviceResourceClassResourceArgsResourceArgsSizeOptions is the pre-v0.6.19 name of NewIOGPUMetalResourcePoolWithDeviceResourceClassResourceArgsResourceArgsSizeOptions.
//
// Deprecated: use NewIOGPUMetalResourcePoolWithDeviceResourceClassResourceArgsResourceArgsSizeOptions.
//
//go:fix inline
func NewGPUMetalResourcePoolWithDeviceResourceClassResourceArgsResourceArgsSizeOptions(device objectivec.IObject, class objectivec.Class, args *IOGPUNewResourceArgs, size uint32, options objectivec.IObject) IOGPUMetalResourcePool {
	return NewIOGPUMetalResourcePoolWithDeviceResourceClassResourceArgsResourceArgsSizeOptions(device, class, args, size, options)
}

// NewGPUMetalResourceStandinWithDevice is the pre-v0.6.19 name of NewIOGPUMetalResourceStandinWithDevice.
//
// Deprecated: use NewIOGPUMetalResourceStandinWithDevice.
//
//go:fix inline
func NewGPUMetalResourceStandinWithDevice(device objectivec.IObject) IOGPUMetalResource {
	return NewIOGPUMetalResourceStandinWithDevice(device)
}

// NewGPUMetalResourceStateCommandEncoderWithCommandBuffer is the pre-v0.6.19 name of NewIOGPUMetalResourceStateCommandEncoderWithCommandBuffer.
//
// Deprecated: use NewIOGPUMetalResourceStateCommandEncoderWithCommandBuffer.
//
//go:fix inline
func NewGPUMetalResourceStateCommandEncoderWithCommandBuffer(buffer objectivec.IObject) IOGPUMetalResourceStateCommandEncoder {
	return NewIOGPUMetalResourceStateCommandEncoderWithCommandBuffer(buffer)
}

// NewGPUMetalResourceWithDeviceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalResourceWithDeviceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalResourceWithDeviceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalResourceWithDeviceOptionsArgsArgsSize(device objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalResource {
	return NewIOGPUMetalResourceWithDeviceOptionsArgsArgsSize(device, options, args, size)
}

// NewGPUMetalResourceWithDeviceRemoteStorageResourceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalResourceWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalResourceWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalResourceWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device objectivec.IObject, resource objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalResource {
	return NewIOGPUMetalResourceWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device, resource, options, args, size)
}

// NewGPUMetalResourceWithResource is the pre-v0.6.19 name of NewIOGPUMetalResourceWithResource.
//
// Deprecated: use NewIOGPUMetalResourceWithResource.
//
//go:fix inline
func NewGPUMetalResourceWithResource(resource objectivec.IObject) IOGPUMetalResource {
	return NewIOGPUMetalResourceWithResource(resource)
}

// NewGPUMetalTensorMemorylessDescriptor is the pre-v0.6.19 name of NewIOGPUMetalTensorMemorylessDescriptor.
//
// Deprecated: use NewIOGPUMetalTensorMemorylessDescriptor.
//
//go:fix inline
func NewGPUMetalTensorMemorylessDescriptor(memoryless objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalTensor {
	return NewIOGPUMetalTensorMemorylessDescriptor(memoryless, descriptor)
}

// NewGPUMetalTensorStandinWithDevice is the pre-v0.6.19 name of NewIOGPUMetalTensorStandinWithDevice.
//
// Deprecated: use NewIOGPUMetalTensorStandinWithDevice.
//
//go:fix inline
func NewGPUMetalTensorStandinWithDevice(device objectivec.IObject) IOGPUMetalTensor {
	return NewIOGPUMetalTensorStandinWithDevice(device)
}

// NewGPUMetalTensorWithBuffer is the pre-v0.6.19 name of NewIOGPUMetalTensorWithBuffer.
//
// Deprecated: use NewIOGPUMetalTensorWithBuffer.
//
//go:fix inline
func NewGPUMetalTensorWithBuffer(buffer objectivec.IObject) IOGPUMetalTensor {
	return NewIOGPUMetalTensorWithBuffer(buffer)
}

// NewGPUMetalTensorWithDeviceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalTensorWithDeviceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalTensorWithDeviceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalTensorWithDeviceOptionsArgsArgsSize(device objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalTensor {
	return NewIOGPUMetalTensorWithDeviceOptionsArgsArgsSize(device, options, args, size)
}

// NewGPUMetalTensorWithDeviceRemoteStorageResourceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalTensorWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalTensorWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalTensorWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device objectivec.IObject, resource objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalTensor {
	return NewIOGPUMetalTensorWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device, resource, options, args, size)
}

// NewGPUMetalTensorWithResource is the pre-v0.6.19 name of NewIOGPUMetalTensorWithResource.
//
// Deprecated: use NewIOGPUMetalTensorWithResource.
//
//go:fix inline
func NewGPUMetalTensorWithResource(resource objectivec.IObject) IOGPUMetalTensor {
	return NewIOGPUMetalTensorWithResource(resource)
}

// NewGPUMetalTextureLayoutWithDeviceDescriptor is the pre-v0.6.19 name of NewIOGPUMetalTextureLayoutWithDeviceDescriptor.
//
// Deprecated: use NewIOGPUMetalTextureLayoutWithDeviceDescriptor.
//
//go:fix inline
func NewGPUMetalTextureLayoutWithDeviceDescriptor(device objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalTextureLayout {
	return NewIOGPUMetalTextureLayoutWithDeviceDescriptor(device, descriptor)
}

// NewGPUMetalTextureMemorylessDescriptor is the pre-v0.6.19 name of NewIOGPUMetalTextureMemorylessDescriptor.
//
// Deprecated: use NewIOGPUMetalTextureMemorylessDescriptor.
//
//go:fix inline
func NewGPUMetalTextureMemorylessDescriptor(memoryless objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalTexture {
	return NewIOGPUMetalTextureMemorylessDescriptor(memoryless, descriptor)
}

// NewGPUMetalTextureStandinWithDevice is the pre-v0.6.19 name of NewIOGPUMetalTextureStandinWithDevice.
//
// Deprecated: use NewIOGPUMetalTextureStandinWithDevice.
//
//go:fix inline
func NewGPUMetalTextureStandinWithDevice(device objectivec.IObject) IOGPUMetalTexture {
	return NewIOGPUMetalTextureStandinWithDevice(device)
}

// NewGPUMetalTextureWithBufferDescriptorOffsetBytesPerRow is the pre-v0.6.19 name of NewIOGPUMetalTextureWithBufferDescriptorOffsetBytesPerRow.
//
// Deprecated: use NewIOGPUMetalTextureWithBufferDescriptorOffsetBytesPerRow.
//
//go:fix inline
func NewGPUMetalTextureWithBufferDescriptorOffsetBytesPerRow(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithBufferDescriptorOffsetBytesPerRow(buffer, descriptor, offset, row)
}

// NewGPUMetalTextureWithBufferDescriptorSysMemOffsetSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalTextureWithBufferDescriptorSysMemOffsetSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalTextureWithBufferDescriptorSysMemOffsetSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize.
//
//go:fix inline
func NewGPUMetalTextureWithBufferDescriptorSysMemOffsetSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, bytes uint64, size uint64, bytes2 uint64, args *IOGPUNewResourceArgs, size2 uint32) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithBufferDescriptorSysMemOffsetSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize(buffer, descriptor, offset, bytes, size, bytes2, args, size2)
}

// NewGPUMetalTextureWithBufferDescriptorSysMemOffsetSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSizeIsStrideTexture is the pre-v0.6.19 name of NewIOGPUMetalTextureWithBufferDescriptorSysMemOffsetSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSizeIsStrideTexture.
//
// Deprecated: use NewIOGPUMetalTextureWithBufferDescriptorSysMemOffsetSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSizeIsStrideTexture.
//
//go:fix inline
func NewGPUMetalTextureWithBufferDescriptorSysMemOffsetSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSizeIsStrideTexture(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, bytes uint64, size uint64, bytes2 uint64, args *IOGPUNewResourceArgs, size2 uint32, texture bool) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithBufferDescriptorSysMemOffsetSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSizeIsStrideTexture(buffer, descriptor, offset, bytes, size, bytes2, args, size2, texture)
}

// NewGPUMetalTextureWithCompressedTexturePixelFormatTextureTypeLevelSlice is the pre-v0.6.19 name of NewIOGPUMetalTextureWithCompressedTexturePixelFormatTextureTypeLevelSlice.
//
// Deprecated: use NewIOGPUMetalTextureWithCompressedTexturePixelFormatTextureTypeLevelSlice.
//
//go:fix inline
func NewGPUMetalTextureWithCompressedTexturePixelFormatTextureTypeLevelSlice(texture objectivec.IObject, format uint64, type_ uint64, level uint64, slice uint64) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithCompressedTexturePixelFormatTextureTypeLevelSlice(texture, format, type_, level, slice)
}

// NewGPUMetalTextureWithDeviceDescriptorIosurfacePlaneFieldArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalTextureWithDeviceDescriptorIosurfacePlaneFieldArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalTextureWithDeviceDescriptorIosurfacePlaneFieldArgsArgsSize.
//
//go:fix inline
func NewGPUMetalTextureWithDeviceDescriptorIosurfacePlaneFieldArgsArgsSize(device objectivec.IObject, descriptor objectivec.IObject, iosurface iosurface.IOSurfaceRef, plane uint32, field uint32, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithDeviceDescriptorIosurfacePlaneFieldArgsArgsSize(device, descriptor, iosurface, plane, field, args, size)
}

// NewGPUMetalTextureWithDeviceDescriptorPlacementSparseBytesPlacementSparsePageSizePlacementSparseMetaDataBytesArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalTextureWithDeviceDescriptorPlacementSparseBytesPlacementSparsePageSizePlacementSparseMetaDataBytesArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalTextureWithDeviceDescriptorPlacementSparseBytesPlacementSparsePageSizePlacementSparseMetaDataBytesArgsArgsSize.
//
//go:fix inline
func NewGPUMetalTextureWithDeviceDescriptorPlacementSparseBytesPlacementSparsePageSizePlacementSparseMetaDataBytesArgsArgsSize(device objectivec.IObject, descriptor objectivec.IObject, bytes uint64, size int64, bytes2 uint64, args *IOGPUNewResourceArgs, size2 uint32) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithDeviceDescriptorPlacementSparseBytesPlacementSparsePageSizePlacementSparseMetaDataBytesArgsArgsSize(device, descriptor, bytes, size, bytes2, args, size2)
}

// NewGPUMetalTextureWithDeviceDescriptorPlacementSparseBytesPlacementSparsePageSizePlacementSparseMetaDataBytesPlacementSparseResidencyBytesArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalTextureWithDeviceDescriptorPlacementSparseBytesPlacementSparsePageSizePlacementSparseMetaDataBytesPlacementSparseResidencyBytesArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalTextureWithDeviceDescriptorPlacementSparseBytesPlacementSparsePageSizePlacementSparseMetaDataBytesPlacementSparseResidencyBytesArgsArgsSize.
//
//go:fix inline
func NewGPUMetalTextureWithDeviceDescriptorPlacementSparseBytesPlacementSparsePageSizePlacementSparseMetaDataBytesPlacementSparseResidencyBytesArgsArgsSize(device objectivec.IObject, descriptor objectivec.IObject, bytes uint64, size int64, bytes2 uint64, bytes3 uint64, args *IOGPUNewResourceArgs, size2 uint32) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithDeviceDescriptorPlacementSparseBytesPlacementSparsePageSizePlacementSparseMetaDataBytesPlacementSparseResidencyBytesArgsArgsSize(device, descriptor, bytes, size, bytes2, bytes3, args, size2)
}

// NewGPUMetalTextureWithDeviceDescriptorSysMemSizeSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalTextureWithDeviceDescriptorSysMemSizeSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalTextureWithDeviceDescriptorSysMemSizeSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize.
//
//go:fix inline
func NewGPUMetalTextureWithDeviceDescriptorSysMemSizeSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize(device objectivec.IObject, descriptor objectivec.IObject, size uint64, bytes uint64, size2 uint64, bytes2 uint64, args *IOGPUNewResourceArgs, size3 uint32) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithDeviceDescriptorSysMemSizeSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize(device, descriptor, size, bytes, size2, bytes2, args, size3)
}

// NewGPUMetalTextureWithDeviceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalTextureWithDeviceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalTextureWithDeviceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalTextureWithDeviceOptionsArgsArgsSize(device objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithDeviceOptionsArgsArgsSize(device, options, args, size)
}

// NewGPUMetalTextureWithDeviceRemoteStorageResourceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalTextureWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalTextureWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalTextureWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device objectivec.IObject, resource objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device, resource, options, args, size)
}

// NewGPUMetalTextureWithDeviceRemoteStorageTextureArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalTextureWithDeviceRemoteStorageTextureArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalTextureWithDeviceRemoteStorageTextureArgsArgsSize.
//
//go:fix inline
func NewGPUMetalTextureWithDeviceRemoteStorageTextureArgsArgsSize(device objectivec.IObject, texture objectivec.IObject, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithDeviceRemoteStorageTextureArgsArgsSize(device, texture, args, size)
}

// NewGPUMetalTextureWithHeapResourceOffsetLengthDeviceDescriptor is the pre-v0.6.19 name of NewIOGPUMetalTextureWithHeapResourceOffsetLengthDeviceDescriptor.
//
// Deprecated: use NewIOGPUMetalTextureWithHeapResourceOffsetLengthDeviceDescriptor.
//
//go:fix inline
func NewGPUMetalTextureWithHeapResourceOffsetLengthDeviceDescriptor(heap objectivec.IObject, resource objectivec.IObject, offset uint64, length uint64, device objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithHeapResourceOffsetLengthDeviceDescriptor(heap, resource, offset, length, device, descriptor)
}

// NewGPUMetalTextureWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthDescriptorSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalTextureWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthDescriptorSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalTextureWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthDescriptorSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize.
//
//go:fix inline
func NewGPUMetalTextureWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthDescriptorSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize(buffer objectivec.IObject, index int16, index2 int16, offset uint64, length uint64, descriptor objectivec.IObject, bytes uint64, size uint64, bytes2 uint64, args *IOGPUNewResourceArgs, size2 uint32) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthDescriptorSysMemRowBytesVidMemSizeVidMemRowBytesArgsArgsSize(buffer, index, index2, offset, length, descriptor, bytes, size, bytes2, args, size2)
}

// NewGPUMetalTextureWithResource is the pre-v0.6.19 name of NewIOGPUMetalTextureWithResource.
//
// Deprecated: use NewIOGPUMetalTextureWithResource.
//
//go:fix inline
func NewGPUMetalTextureWithResource(resource objectivec.IObject) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithResource(resource)
}

// NewGPUMetalTextureWithTextureInternalPixelFormatTextureTypeLevelsSlicesSwizzleCompressedView is the pre-v0.6.19 name of NewIOGPUMetalTextureWithTextureInternalPixelFormatTextureTypeLevelsSlicesSwizzleCompressedView.
//
// Deprecated: use NewIOGPUMetalTextureWithTextureInternalPixelFormatTextureTypeLevelsSlicesSwizzleCompressedView.
//
//go:fix inline
func NewGPUMetalTextureWithTextureInternalPixelFormatTextureTypeLevelsSlicesSwizzleCompressedView(internal objectivec.IObject, format uint64, type_ uint64, levels foundation.NSRange, slices foundation.NSRange, swizzle unsafe.Pointer, view bool) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithTextureInternalPixelFormatTextureTypeLevelsSlicesSwizzleCompressedView(internal, format, type_, levels, slices, swizzle, view)
}

// NewGPUMetalTextureWithTexturePixelFormat is the pre-v0.6.19 name of NewIOGPUMetalTextureWithTexturePixelFormat.
//
// Deprecated: use NewIOGPUMetalTextureWithTexturePixelFormat.
//
//go:fix inline
func NewGPUMetalTextureWithTexturePixelFormat(texture objectivec.IObject, format uint64) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithTexturePixelFormat(texture, format)
}

// NewGPUMetalTextureWithTexturePixelFormatTextureTypeLevelsSlices is the pre-v0.6.19 name of NewIOGPUMetalTextureWithTexturePixelFormatTextureTypeLevelsSlices.
//
// Deprecated: use NewIOGPUMetalTextureWithTexturePixelFormatTextureTypeLevelsSlices.
//
//go:fix inline
func NewGPUMetalTextureWithTexturePixelFormatTextureTypeLevelsSlices(texture objectivec.IObject, format uint64, type_ uint64, levels foundation.NSRange, slices foundation.NSRange) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithTexturePixelFormatTextureTypeLevelsSlices(texture, format, type_, levels, slices)
}

// NewGPUMetalTextureWithTexturePixelFormatTextureTypeLevelsSlicesSwizzle is the pre-v0.6.19 name of NewIOGPUMetalTextureWithTexturePixelFormatTextureTypeLevelsSlicesSwizzle.
//
// Deprecated: use NewIOGPUMetalTextureWithTexturePixelFormatTextureTypeLevelsSlicesSwizzle.
//
//go:fix inline
func NewGPUMetalTextureWithTexturePixelFormatTextureTypeLevelsSlicesSwizzle(texture objectivec.IObject, format uint64, type_ uint64, levels foundation.NSRange, slices foundation.NSRange, swizzle unsafe.Pointer) IOGPUMetalTexture {
	return NewIOGPUMetalTextureWithTexturePixelFormatTextureTypeLevelsSlicesSwizzle(texture, format, type_, levels, slices, swizzle)
}

// NewGPUMetalVisibleFunctionTableMemorylessDescriptor is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableMemorylessDescriptor.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableMemorylessDescriptor.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableMemorylessDescriptor(memoryless objectivec.IObject, descriptor objectivec.IObject) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableMemorylessDescriptor(memoryless, descriptor)
}

// NewGPUMetalVisibleFunctionTableStandinWithDevice is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableStandinWithDevice.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableStandinWithDevice.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableStandinWithDevice(device objectivec.IObject) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableStandinWithDevice(device)
}

// NewGPUMetalVisibleFunctionTableWithDeviceAddressRangesAddressRangeCountLengthOptionsGpuAddressArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableWithDeviceAddressRangesAddressRangeCountLengthOptionsGpuAddressArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableWithDeviceAddressRangesAddressRangeCountLengthOptionsGpuAddressArgsArgsSize.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableWithDeviceAddressRangesAddressRangeCountLengthOptionsGpuAddressArgsArgsSize(device objectivec.IObject, ranges *IOGPUAddressRange, count uint64, length uint64, options uint64, address uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableWithDeviceAddressRangesAddressRangeCountLengthOptionsGpuAddressArgsArgsSize(device, ranges, count, length, options, address, args, size)
}

// NewGPUMetalVisibleFunctionTableWithDeviceIosurfaceArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableWithDeviceIosurfaceArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableWithDeviceIosurfaceArgsArgsSize.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableWithDeviceIosurfaceArgsArgsSize(device objectivec.IObject, iosurface iosurface.IOSurfaceRef, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableWithDeviceIosurfaceArgsArgsSize(device, iosurface, args, size)
}

// NewGPUMetalVisibleFunctionTableWithDeviceIosurfaceGpuAddressArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableWithDeviceIosurfaceGpuAddressArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableWithDeviceIosurfaceGpuAddressArgsArgsSize.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableWithDeviceIosurfaceGpuAddressArgsArgsSize(device objectivec.IObject, iosurface iosurface.IOSurfaceRef, address uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableWithDeviceIosurfaceGpuAddressArgsArgsSize(device, iosurface, address, args, size)
}

// NewGPUMetalVisibleFunctionTableWithDeviceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableWithDeviceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableWithDeviceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableWithDeviceOptionsArgsArgsSize(device objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableWithDeviceOptionsArgsArgsSize(device, options, args, size)
}

// NewGPUMetalVisibleFunctionTableWithDeviceRemoteStorageBufferArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableWithDeviceRemoteStorageBufferArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableWithDeviceRemoteStorageBufferArgsArgsSize.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableWithDeviceRemoteStorageBufferArgsArgsSize(device objectivec.IObject, buffer objectivec.IObject, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableWithDeviceRemoteStorageBufferArgsArgsSize(device, buffer, args, size)
}

// NewGPUMetalVisibleFunctionTableWithDeviceRemoteStorageResourceOptionsArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableWithDeviceRemoteStorageResourceOptionsArgsArgsSize.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device objectivec.IObject, resource objectivec.IObject, options uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableWithDeviceRemoteStorageResourceOptionsArgsArgsSize(device, resource, options, args, size)
}

// NewGPUMetalVisibleFunctionTableWithHeapResourceOffsetLength is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableWithHeapResourceOffsetLength.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableWithHeapResourceOffsetLength.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableWithHeapResourceOffsetLength(heap objectivec.IObject, resource objectivec.IObject, offset uint64, length uint64) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableWithHeapResourceOffsetLength(heap, resource, offset, length)
}

// NewGPUMetalVisibleFunctionTableWithHeapResourceOffsetLengthGpuTag is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableWithHeapResourceOffsetLengthGpuTag.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableWithHeapResourceOffsetLengthGpuTag.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableWithHeapResourceOffsetLengthGpuTag(heap objectivec.IObject, resource objectivec.IObject, offset uint64, length uint64, tag uint64) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableWithHeapResourceOffsetLengthGpuTag(heap, resource, offset, length, tag)
}

// NewGPUMetalVisibleFunctionTableWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSize is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSize.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSize.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSize(buffer objectivec.IObject, index int16, index2 int16, offset uint64, length uint64, args *IOGPUNewResourceArgs, size uint32) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSize(buffer, index, index2, offset, length, args, size)
}

// NewGPUMetalVisibleFunctionTableWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSizeGpuTag is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSizeGpuTag.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSizeGpuTag.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSizeGpuTag(buffer objectivec.IObject, index int16, index2 int16, offset uint64, length uint64, args *IOGPUNewResourceArgs, size uint32, tag uint64) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableWithPrimaryBufferHeapIndexBufferIndexBufferOffsetLengthArgsArgsSizeGpuTag(buffer, index, index2, offset, length, args, size, tag)
}

// NewGPUMetalVisibleFunctionTableWithResource is the pre-v0.6.19 name of NewIOGPUMetalVisibleFunctionTableWithResource.
//
// Deprecated: use NewIOGPUMetalVisibleFunctionTableWithResource.
//
//go:fix inline
func NewGPUMetalVisibleFunctionTableWithResource(resource objectivec.IObject) IOGPUMetalVisibleFunctionTable {
	return NewIOGPUMetalVisibleFunctionTableWithResource(resource)
}
