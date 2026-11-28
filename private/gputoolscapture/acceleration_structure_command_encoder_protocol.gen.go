// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLAccelerationStructureCommandEncoder protocol.
type MTLAccelerationStructureCommandEncoder interface {
	objectivec.IObject

	// BuildAccelerationStructureDescriptorScratchBufferScratchBufferOffset protocol.
	BuildAccelerationStructureDescriptorScratchBufferScratchBufferOffset(structure objectivec.IObject, descriptor objectivec.IObject, buffer objectivec.IObject, offset uint64)

	// CopyAccelerationStructureToAccelerationStructure protocol.
	CopyAccelerationStructureToAccelerationStructure(structure objectivec.IObject, structure2 objectivec.IObject)

	// CopyAndCompactAccelerationStructureToAccelerationStructure protocol.
	CopyAndCompactAccelerationStructureToAccelerationStructure(structure objectivec.IObject, structure2 objectivec.IObject)

	// RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffset protocol.
	RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffset(structure objectivec.IObject, descriptor objectivec.IObject, destination objectivec.IObject, buffer objectivec.IObject, offset uint64)

	// RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffsetOptions protocol.
	RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffsetOptions(structure objectivec.IObject, descriptor objectivec.IObject, destination objectivec.IObject, buffer objectivec.IObject, offset uint64, options uint64)

	// SampleCountersInBufferAtSampleIndexWithBarrier protocol.
	SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool)

	// UpdateFence protocol.
	UpdateFence(fence objectivec.IObject)

	// UseHeap protocol.
	UseHeap(heap objectivec.IObject)

	// UseHeapsCount protocol.
	UseHeapsCount(heaps []objectivec.IObject, count uint64)

	// UseResourceUsage protocol.
	UseResourceUsage(resource objectivec.IObject, usage uint64)

	// UseResourcesCountUsage protocol.
	UseResourcesCountUsage(resources []objectivec.IObject, count uint64, usage uint64)

	// WaitForFence protocol.
	WaitForFence(fence objectivec.IObject)

	// WriteCompactedAccelerationStructureSizeToBufferOffset protocol.
	WriteCompactedAccelerationStructureSizeToBufferOffset(size objectivec.IObject, buffer objectivec.IObject, offset uint64)

	// WriteCompactedAccelerationStructureSizeToBufferOffsetSizeDataType protocol.
	WriteCompactedAccelerationStructureSizeToBufferOffsetSizeDataType(size objectivec.IObject, buffer objectivec.IObject, offset uint64, type_ uint64)
}

// MTLAccelerationStructureCommandEncoderObject wraps an existing Objective-C object that conforms to the MTLAccelerationStructureCommandEncoder protocol.
type MTLAccelerationStructureCommandEncoderObject struct {
	objectivec.Object
}

func (o MTLAccelerationStructureCommandEncoderObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLAccelerationStructureCommandEncoderObjectFromID constructs a [MTLAccelerationStructureCommandEncoderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLAccelerationStructureCommandEncoderObjectFromID(id objc.ID) MTLAccelerationStructureCommandEncoderObject {
	return MTLAccelerationStructureCommandEncoderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLAccelerationStructureCommandEncoderObject) BuildAccelerationStructureDescriptorScratchBufferScratchBufferOffset(structure objectivec.IObject, descriptor objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("buildAccelerationStructure:descriptor:scratchBuffer:scratchBufferOffset:"), structure, descriptor, buffer, offset)
}
func (o MTLAccelerationStructureCommandEncoderObject) CopyAccelerationStructureToAccelerationStructure(structure objectivec.IObject, structure2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyAccelerationStructure:toAccelerationStructure:"), structure, structure2)
}
func (o MTLAccelerationStructureCommandEncoderObject) CopyAndCompactAccelerationStructureToAccelerationStructure(structure objectivec.IObject, structure2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("copyAndCompactAccelerationStructure:toAccelerationStructure:"), structure, structure2)
}
func (o MTLAccelerationStructureCommandEncoderObject) RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffset(structure objectivec.IObject, descriptor objectivec.IObject, destination objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("refitAccelerationStructure:descriptor:destination:scratchBuffer:scratchBufferOffset:"), structure, descriptor, destination, buffer, offset)
}
func (o MTLAccelerationStructureCommandEncoderObject) RefitAccelerationStructureDescriptorDestinationScratchBufferScratchBufferOffsetOptions(structure objectivec.IObject, descriptor objectivec.IObject, destination objectivec.IObject, buffer objectivec.IObject, offset uint64, options uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("refitAccelerationStructure:descriptor:destination:scratchBuffer:scratchBufferOffset:options:"), structure, descriptor, destination, buffer, offset, options)
}
func (o MTLAccelerationStructureCommandEncoderObject) SampleCountersInBufferAtSampleIndexWithBarrier(buffer objectivec.IObject, index uint64, barrier bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sampleCountersInBuffer:atSampleIndex:withBarrier:"), buffer, index, barrier)
}
func (o MTLAccelerationStructureCommandEncoderObject) UpdateFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("updateFence:"), fence)
}
func (o MTLAccelerationStructureCommandEncoderObject) UseHeap(heap objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useHeap:"), heap)
}
func (o MTLAccelerationStructureCommandEncoderObject) UseHeapsCount(heaps []objectivec.IObject, count uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useHeaps:count:"), objc.CArray(heaps), count)
}
func (o MTLAccelerationStructureCommandEncoderObject) UseResourceUsage(resource objectivec.IObject, usage uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useResource:usage:"), resource, usage)
}
func (o MTLAccelerationStructureCommandEncoderObject) UseResourcesCountUsage(resources []objectivec.IObject, count uint64, usage uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("useResources:count:usage:"), objc.CArray(resources), count, usage)
}
func (o MTLAccelerationStructureCommandEncoderObject) WaitForFence(fence objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("waitForFence:"), fence)
}
func (o MTLAccelerationStructureCommandEncoderObject) WriteCompactedAccelerationStructureSizeToBufferOffset(size objectivec.IObject, buffer objectivec.IObject, offset uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeCompactedAccelerationStructureSize:toBuffer:offset:"), size, buffer, offset)
}
func (o MTLAccelerationStructureCommandEncoderObject) WriteCompactedAccelerationStructureSizeToBufferOffsetSizeDataType(size objectivec.IObject, buffer objectivec.IObject, offset uint64, type_ uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("writeCompactedAccelerationStructureSize:toBuffer:offset:sizeDataType:"), size, buffer, offset, type_)
}
