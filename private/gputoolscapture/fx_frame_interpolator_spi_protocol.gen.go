// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLFXFrameInterpolatorSPI protocol.
type MTLFXFrameInterpolatorSPI interface {
	objectivec.IObject

	// CompositedUITexture protocol.
	CompositedUITexture() bool

	// ContentHeight protocol.
	ContentHeight() uint64

	// ContentWidth protocol.
	ContentWidth() uint64

	// DebugTexture protocol.
	DebugTexture() objectivec.IObject

	// EncodeToCommandQueue protocol.
	EncodeToCommandQueue(queue objectivec.IObject)

	// Height protocol.
	Height() uint64

	// Reset protocol.
	Reset() bool

	// SetCompositedUITexture protocol.
	SetCompositedUITexture(uITexture bool)

	// SetContentHeight protocol.
	SetContentHeight(height uint64)

	// SetContentWidth protocol.
	SetContentWidth(width uint64)

	// SetDebugTexture protocol.
	SetDebugTexture(texture objectivec.IObject)

	// SetHeight protocol.
	SetHeight(height uint64)

	// SetReset protocol.
	SetReset(reset bool)

	// SetWidth protocol.
	SetWidth(width uint64)

	// Width protocol.
	Width() uint64
}

// MTLFXFrameInterpolatorSPIObject wraps an existing Objective-C object that conforms to the MTLFXFrameInterpolatorSPI protocol.
type MTLFXFrameInterpolatorSPIObject struct {
	objectivec.Object
}

func (o MTLFXFrameInterpolatorSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLFXFrameInterpolatorSPIObjectFromID constructs a [MTLFXFrameInterpolatorSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLFXFrameInterpolatorSPIObjectFromID(id objc.ID) MTLFXFrameInterpolatorSPIObject {
	return MTLFXFrameInterpolatorSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLFXFrameInterpolatorSPIObject) CompositedUITexture() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("compositedUITexture"))
	return rv
}
func (o MTLFXFrameInterpolatorSPIObject) ContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("contentHeight"))
	return rv
}
func (o MTLFXFrameInterpolatorSPIObject) ContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("contentWidth"))
	return rv
}
func (o MTLFXFrameInterpolatorSPIObject) DebugTexture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugTexture"))
	return objectivec.Object{ID: rv}
}
func (o MTLFXFrameInterpolatorSPIObject) EncodeToCommandQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeToCommandQueue:"), queue)
}
func (o MTLFXFrameInterpolatorSPIObject) Height() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("height"))
	return rv
}
func (o MTLFXFrameInterpolatorSPIObject) Reset() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("reset"))
	return rv
}
func (o MTLFXFrameInterpolatorSPIObject) SetCompositedUITexture(uITexture bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setCompositedUITexture:"), uITexture)
}
func (o MTLFXFrameInterpolatorSPIObject) SetContentHeight(height uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setContentHeight:"), height)
}
func (o MTLFXFrameInterpolatorSPIObject) SetContentWidth(width uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setContentWidth:"), width)
}
func (o MTLFXFrameInterpolatorSPIObject) SetDebugTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDebugTexture:"), texture)
}
func (o MTLFXFrameInterpolatorSPIObject) SetHeight(height uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setHeight:"), height)
}
func (o MTLFXFrameInterpolatorSPIObject) SetReset(reset bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setReset:"), reset)
}
func (o MTLFXFrameInterpolatorSPIObject) SetWidth(width uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setWidth:"), width)
}
func (o MTLFXFrameInterpolatorSPIObject) Width() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("width"))
	return rv
}
