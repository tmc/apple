// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4FXFrameInterpolatorSPI protocol.
type MTL4FXFrameInterpolatorSPI interface {
	objectivec.IObject

	// ColorTextureBarrierStages protocol.
	ColorTextureBarrierStages() uint64

	// CompositedUITexture protocol.
	CompositedUITexture() bool

	// ContentHeight protocol.
	ContentHeight() uint64

	// ContentWidth protocol.
	ContentWidth() uint64

	// DebugTexture protocol.
	DebugTexture() objectivec.IObject

	// OutputTextureBarrierStages protocol.
	OutputTextureBarrierStages() uint64

	// Reset protocol.
	Reset() bool

	// SetColorTextureBarrierStages protocol.
	SetColorTextureBarrierStages(stages uint64)

	// SetCompositedUITexture protocol.
	SetCompositedUITexture(uITexture bool)

	// SetContentHeight protocol.
	SetContentHeight(height uint64)

	// SetContentWidth protocol.
	SetContentWidth(width uint64)

	// SetDebugTexture protocol.
	SetDebugTexture(texture objectivec.IObject)

	// SetReset protocol.
	SetReset(reset bool)
}

// MTL4FXFrameInterpolatorSPIObject wraps an existing Objective-C object that conforms to the MTL4FXFrameInterpolatorSPI protocol.
type MTL4FXFrameInterpolatorSPIObject struct {
	objectivec.Object
}

func (o MTL4FXFrameInterpolatorSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4FXFrameInterpolatorSPIObjectFromID constructs a [MTL4FXFrameInterpolatorSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4FXFrameInterpolatorSPIObjectFromID(id objc.ID) MTL4FXFrameInterpolatorSPIObject {
	return MTL4FXFrameInterpolatorSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4FXFrameInterpolatorSPIObject) ColorTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("colorTextureBarrierStages"))
	return rv
}
func (o MTL4FXFrameInterpolatorSPIObject) CompositedUITexture() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("compositedUITexture"))
	return rv
}
func (o MTL4FXFrameInterpolatorSPIObject) ContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("contentHeight"))
	return rv
}
func (o MTL4FXFrameInterpolatorSPIObject) ContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("contentWidth"))
	return rv
}
func (o MTL4FXFrameInterpolatorSPIObject) DebugTexture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugTexture"))
	return objectivec.Object{ID: rv}
}
func (o MTL4FXFrameInterpolatorSPIObject) OutputTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("outputTextureBarrierStages"))
	return rv
}
func (o MTL4FXFrameInterpolatorSPIObject) Reset() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("reset"))
	return rv
}
func (o MTL4FXFrameInterpolatorSPIObject) SetColorTextureBarrierStages(stages uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setColorTextureBarrierStages:"), stages)
}
func (o MTL4FXFrameInterpolatorSPIObject) SetCompositedUITexture(uITexture bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setCompositedUITexture:"), uITexture)
}
func (o MTL4FXFrameInterpolatorSPIObject) SetContentHeight(height uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setContentHeight:"), height)
}
func (o MTL4FXFrameInterpolatorSPIObject) SetContentWidth(width uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setContentWidth:"), width)
}
func (o MTL4FXFrameInterpolatorSPIObject) SetDebugTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDebugTexture:"), texture)
}
func (o MTL4FXFrameInterpolatorSPIObject) SetReset(reset bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setReset:"), reset)
}
