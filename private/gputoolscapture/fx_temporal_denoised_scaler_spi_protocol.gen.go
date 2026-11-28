// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLFXTemporalDenoisedScalerSPI protocol.
type MTLFXTemporalDenoisedScalerSPI interface {
	objectivec.IObject

	// DebugTexture protocol.
	DebugTexture() objectivec.IObject

	// DilatedMotionVectors protocol.
	DilatedMotionVectors() objectivec.IObject

	// EncodeToCommandQueue protocol.
	EncodeToCommandQueue(queue objectivec.IObject)

	// InputContentHeight protocol.
	InputContentHeight() uint64

	// InputContentWidth protocol.
	InputContentWidth() uint64

	// Reset protocol.
	Reset() bool

	// SetDebugTexture protocol.
	SetDebugTexture(texture objectivec.IObject)

	// SetInputContentHeight protocol.
	SetInputContentHeight(height uint64)

	// SetInputContentWidth protocol.
	SetInputContentWidth(width uint64)

	// SetReset protocol.
	SetReset(reset bool)
}

// MTLFXTemporalDenoisedScalerSPIObject wraps an existing Objective-C object that conforms to the MTLFXTemporalDenoisedScalerSPI protocol.
type MTLFXTemporalDenoisedScalerSPIObject struct {
	objectivec.Object
}

func (o MTLFXTemporalDenoisedScalerSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLFXTemporalDenoisedScalerSPIObjectFromID constructs a [MTLFXTemporalDenoisedScalerSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLFXTemporalDenoisedScalerSPIObjectFromID(id objc.ID) MTLFXTemporalDenoisedScalerSPIObject {
	return MTLFXTemporalDenoisedScalerSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLFXTemporalDenoisedScalerSPIObject) DebugTexture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugTexture"))
	return objectivec.Object{ID: rv}
}
func (o MTLFXTemporalDenoisedScalerSPIObject) DilatedMotionVectors() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("dilatedMotionVectors"))
	return objectivec.Object{ID: rv}
}
func (o MTLFXTemporalDenoisedScalerSPIObject) EncodeToCommandQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeToCommandQueue:"), queue)
}
func (o MTLFXTemporalDenoisedScalerSPIObject) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (o MTLFXTemporalDenoisedScalerSPIObject) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (o MTLFXTemporalDenoisedScalerSPIObject) Reset() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("reset"))
	return rv
}
func (o MTLFXTemporalDenoisedScalerSPIObject) SetDebugTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDebugTexture:"), texture)
}
func (o MTLFXTemporalDenoisedScalerSPIObject) SetInputContentHeight(height uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setInputContentHeight:"), height)
}
func (o MTLFXTemporalDenoisedScalerSPIObject) SetInputContentWidth(width uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setInputContentWidth:"), width)
}
func (o MTLFXTemporalDenoisedScalerSPIObject) SetReset(reset bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setReset:"), reset)
}
