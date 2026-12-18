// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4FXTemporalScalerSPI protocol.
type MTL4FXTemporalScalerSPI interface {
	objectivec.IObject

	// ColorTextureBarrierStages protocol.
	ColorTextureBarrierStages() uint64

	// DebugTexture protocol.
	DebugTexture() objectivec.IObject

	// DilatedMotionVectors protocol.
	DilatedMotionVectors() objectivec.IObject

	// ExecutionMode protocol.
	ExecutionMode() uint64

	// OutputTextureBarrierStages protocol.
	OutputTextureBarrierStages() uint64

	// PreviousJitterOffset protocol.
	PreviousJitterOffset() corefoundation.CGPoint

	// SetColorTextureBarrierStages protocol.
	SetColorTextureBarrierStages(stages uint64)

	// SetDebugTexture protocol.
	SetDebugTexture(texture objectivec.IObject)

	// SetPreviousJitterOffset protocol.
	SetPreviousJitterOffset(offset corefoundation.CGPoint)
}

// MTL4FXTemporalScalerSPIObject wraps an existing Objective-C object that conforms to the MTL4FXTemporalScalerSPI protocol.
type MTL4FXTemporalScalerSPIObject struct {
	objectivec.Object
}

func (o MTL4FXTemporalScalerSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4FXTemporalScalerSPIObjectFromID constructs a [MTL4FXTemporalScalerSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4FXTemporalScalerSPIObjectFromID(id objc.ID) MTL4FXTemporalScalerSPIObject {
	return MTL4FXTemporalScalerSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4FXTemporalScalerSPIObject) ColorTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("colorTextureBarrierStages"))
	return rv
}
func (o MTL4FXTemporalScalerSPIObject) DebugTexture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugTexture"))
	return objectivec.Object{ID: rv}
}
func (o MTL4FXTemporalScalerSPIObject) DilatedMotionVectors() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("dilatedMotionVectors"))
	return objectivec.Object{ID: rv}
}
func (o MTL4FXTemporalScalerSPIObject) ExecutionMode() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("executionMode"))
	return rv
}
func (o MTL4FXTemporalScalerSPIObject) OutputTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("outputTextureBarrierStages"))
	return rv
}
func (o MTL4FXTemporalScalerSPIObject) PreviousJitterOffset() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](o.ID, objc.Sel("previousJitterOffset"))
	return rv
}
func (o MTL4FXTemporalScalerSPIObject) SetColorTextureBarrierStages(stages uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setColorTextureBarrierStages:"), stages)
}
func (o MTL4FXTemporalScalerSPIObject) SetDebugTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDebugTexture:"), texture)
}
func (o MTL4FXTemporalScalerSPIObject) SetPreviousJitterOffset(offset corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setPreviousJitterOffset:"), offset)
}
