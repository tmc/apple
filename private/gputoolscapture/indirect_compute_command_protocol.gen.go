// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLIndirectComputeCommand protocol.
type MTLIndirectComputeCommand interface {
	objectivec.IObject

	// ClearBarrier protocol.
	ClearBarrier()

	// Reset protocol.
	Reset()

	// SetBarrier protocol.
	SetBarrier()

	// SetComputePipelineState protocol.
	SetComputePipelineState(state objectivec.IObject)

	// SetImageblockWidthHeight protocol.
	SetImageblockWidthHeight(width uint64, height uint64)

	// SetKernelBufferOffsetAtIndex protocol.
	SetKernelBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64)

	// SetKernelBufferOffsetAttributeStrideAtIndex protocol.
	SetKernelBufferOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64)

	// SetThreadgroupMemoryLengthAtIndex protocol.
	SetThreadgroupMemoryLengthAtIndex(length uint64, index uint64)
}

// MTLIndirectComputeCommandObject wraps an existing Objective-C object that conforms to the MTLIndirectComputeCommand protocol.
type MTLIndirectComputeCommandObject struct {
	objectivec.Object
}

func (o MTLIndirectComputeCommandObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLIndirectComputeCommandObjectFromID constructs a [MTLIndirectComputeCommandObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLIndirectComputeCommandObjectFromID(id objc.ID) MTLIndirectComputeCommandObject {
	return MTLIndirectComputeCommandObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLIndirectComputeCommandObject) ClearBarrier() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("clearBarrier"))
}
func (o MTLIndirectComputeCommandObject) Reset() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("reset"))
}
func (o MTLIndirectComputeCommandObject) SetBarrier() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setBarrier"))
}
func (o MTLIndirectComputeCommandObject) SetComputePipelineState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setComputePipelineState:"), state)
}
func (o MTLIndirectComputeCommandObject) SetImageblockWidthHeight(width uint64, height uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setImageblockWidth:height:"), width, height)
}
func (o MTLIndirectComputeCommandObject) SetKernelBufferOffsetAtIndex(buffer objectivec.IObject, offset uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setKernelBuffer:offset:atIndex:"), buffer, offset, index)
}
func (o MTLIndirectComputeCommandObject) SetKernelBufferOffsetAttributeStrideAtIndex(buffer objectivec.IObject, offset uint64, stride uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setKernelBuffer:offset:attributeStride:atIndex:"), buffer, offset, stride, index)
}
func (o MTLIndirectComputeCommandObject) SetThreadgroupMemoryLengthAtIndex(length uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setThreadgroupMemoryLength:atIndex:"), length, index)
}
