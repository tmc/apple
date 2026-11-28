// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLParallelRenderCommandEncoder protocol.
type MTLParallelRenderCommandEncoder interface {
	objectivec.IObject

	// RenderCommandEncoder protocol.
	RenderCommandEncoder() objectivec.IObject

	// SetColorStoreActionAtIndex protocol.
	SetColorStoreActionAtIndex(action uint64, index uint64)

	// SetColorStoreActionOptionsAtIndex protocol.
	SetColorStoreActionOptionsAtIndex(options uint64, index uint64)

	// SetDepthStoreAction protocol.
	SetDepthStoreAction(action uint64)

	// SetDepthStoreActionOptions protocol.
	SetDepthStoreActionOptions(options uint64)

	// SetStencilStoreAction protocol.
	SetStencilStoreAction(action uint64)

	// SetStencilStoreActionOptions protocol.
	SetStencilStoreActionOptions(options uint64)
}

// MTLParallelRenderCommandEncoderObject wraps an existing Objective-C object that conforms to the MTLParallelRenderCommandEncoder protocol.
type MTLParallelRenderCommandEncoderObject struct {
	objectivec.Object
}

func (o MTLParallelRenderCommandEncoderObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLParallelRenderCommandEncoderObjectFromID constructs a [MTLParallelRenderCommandEncoderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLParallelRenderCommandEncoderObjectFromID(id objc.ID) MTLParallelRenderCommandEncoderObject {
	return MTLParallelRenderCommandEncoderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLParallelRenderCommandEncoderObject) RenderCommandEncoder() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("renderCommandEncoder"))
	return objectivec.Object{ID: rv}
}
func (o MTLParallelRenderCommandEncoderObject) SetColorStoreActionAtIndex(action uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setColorStoreAction:atIndex:"), action, index)
}
func (o MTLParallelRenderCommandEncoderObject) SetColorStoreActionOptionsAtIndex(options uint64, index uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setColorStoreActionOptions:atIndex:"), options, index)
}
func (o MTLParallelRenderCommandEncoderObject) SetDepthStoreAction(action uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDepthStoreAction:"), action)
}
func (o MTLParallelRenderCommandEncoderObject) SetDepthStoreActionOptions(options uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDepthStoreActionOptions:"), options)
}
func (o MTLParallelRenderCommandEncoderObject) SetStencilStoreAction(action uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setStencilStoreAction:"), action)
}
func (o MTLParallelRenderCommandEncoderObject) SetStencilStoreActionOptions(options uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setStencilStoreActionOptions:"), options)
}
