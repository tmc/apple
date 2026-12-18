// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4FXTemporalDenoisedScalerSPI protocol.
type MTL4FXTemporalDenoisedScalerSPI interface {
	objectivec.IObject

	// ColorTextureBarrierStages protocol.
	ColorTextureBarrierStages() uint64

	// DebugTexture protocol.
	DebugTexture() objectivec.IObject

	// DilatedMotionVectors protocol.
	DilatedMotionVectors() objectivec.IObject

	// InputContentHeight protocol.
	InputContentHeight() uint64

	// InputContentWidth protocol.
	InputContentWidth() uint64

	// OutputTextureBarrierStages protocol.
	OutputTextureBarrierStages() uint64

	// Reset protocol.
	Reset() bool

	// SetColorTextureBarrierStages protocol.
	SetColorTextureBarrierStages(stages uint64)

	// SetDebugTexture protocol.
	SetDebugTexture(texture objectivec.IObject)

	// SetInputContentHeight protocol.
	SetInputContentHeight(height uint64)

	// SetInputContentWidth protocol.
	SetInputContentWidth(width uint64)

	// SetReset protocol.
	SetReset(reset bool)
}

// MTL4FXTemporalDenoisedScalerSPIObject wraps an existing Objective-C object that conforms to the MTL4FXTemporalDenoisedScalerSPI protocol.
type MTL4FXTemporalDenoisedScalerSPIObject struct {
	objectivec.Object
}

func (o MTL4FXTemporalDenoisedScalerSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4FXTemporalDenoisedScalerSPIObjectFromID constructs a [MTL4FXTemporalDenoisedScalerSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4FXTemporalDenoisedScalerSPIObjectFromID(id objc.ID) MTL4FXTemporalDenoisedScalerSPIObject {
	return MTL4FXTemporalDenoisedScalerSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4FXTemporalDenoisedScalerSPIObject) ColorTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("colorTextureBarrierStages"))
	return rv
}
func (o MTL4FXTemporalDenoisedScalerSPIObject) DebugTexture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugTexture"))
	return objectivec.Object{ID: rv}
}
func (o MTL4FXTemporalDenoisedScalerSPIObject) DilatedMotionVectors() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("dilatedMotionVectors"))
	return objectivec.Object{ID: rv}
}
func (o MTL4FXTemporalDenoisedScalerSPIObject) InputContentHeight() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("inputContentHeight"))
	return rv
}
func (o MTL4FXTemporalDenoisedScalerSPIObject) InputContentWidth() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("inputContentWidth"))
	return rv
}
func (o MTL4FXTemporalDenoisedScalerSPIObject) OutputTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("outputTextureBarrierStages"))
	return rv
}
func (o MTL4FXTemporalDenoisedScalerSPIObject) Reset() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("reset"))
	return rv
}
func (o MTL4FXTemporalDenoisedScalerSPIObject) SetColorTextureBarrierStages(stages uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setColorTextureBarrierStages:"), stages)
}
func (o MTL4FXTemporalDenoisedScalerSPIObject) SetDebugTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDebugTexture:"), texture)
}
func (o MTL4FXTemporalDenoisedScalerSPIObject) SetInputContentHeight(height uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setInputContentHeight:"), height)
}
func (o MTL4FXTemporalDenoisedScalerSPIObject) SetInputContentWidth(width uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setInputContentWidth:"), width)
}
func (o MTL4FXTemporalDenoisedScalerSPIObject) SetReset(reset bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setReset:"), reset)
}
