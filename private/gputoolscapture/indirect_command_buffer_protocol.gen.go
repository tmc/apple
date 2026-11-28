// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLIndirectCommandBuffer protocol.
type MTLIndirectCommandBuffer interface {
	objectivec.IObject

	// GpuResourceID protocol.
	GpuResourceID() metal.MTLResourceID

	// IndirectComputeCommandAtIndex protocol.
	IndirectComputeCommandAtIndex(index uint64) objectivec.IObject

	// IndirectRenderCommandAtIndex protocol.
	IndirectRenderCommandAtIndex(index uint64) objectivec.IObject

	// ResetWithRange protocol.
	ResetWithRange(range_ foundation.NSRange)

	// Size protocol.
	Size() uint64
}

// MTLIndirectCommandBufferObject wraps an existing Objective-C object that conforms to the MTLIndirectCommandBuffer protocol.
type MTLIndirectCommandBufferObject struct {
	objectivec.Object
}

func (o MTLIndirectCommandBufferObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLIndirectCommandBufferObjectFromID constructs a [MTLIndirectCommandBufferObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLIndirectCommandBufferObjectFromID(id objc.ID) MTLIndirectCommandBufferObject {
	return MTLIndirectCommandBufferObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLIndirectCommandBufferObject) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](o.ID, objc.Sel("gpuResourceID"))
	return rv
}
func (o MTLIndirectCommandBufferObject) IndirectComputeCommandAtIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("indirectComputeCommandAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (o MTLIndirectCommandBufferObject) IndirectRenderCommandAtIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("indirectRenderCommandAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (o MTLIndirectCommandBufferObject) ResetWithRange(range_ foundation.NSRange) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resetWithRange:"), range_)
}
func (o MTLIndirectCommandBufferObject) Size() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("size"))
	return rv
}
