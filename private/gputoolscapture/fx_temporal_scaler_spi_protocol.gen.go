// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLFXTemporalScalerSPI protocol.
type MTLFXTemporalScalerSPI interface {
	objectivec.IObject

	// DebugTexture protocol.
	DebugTexture() objectivec.IObject

	// DilatedMotionVectors protocol.
	DilatedMotionVectors() objectivec.IObject

	// EncodeToCommandQueue protocol.
	EncodeToCommandQueue(queue objectivec.IObject)

	// ExecutionMode protocol.
	ExecutionMode() uint64

	// PreviousJitterOffset protocol.
	PreviousJitterOffset() corefoundation.CGPoint

	// SetDebugTexture protocol.
	SetDebugTexture(texture objectivec.IObject)

	// SetPreviousJitterOffset protocol.
	SetPreviousJitterOffset(offset corefoundation.CGPoint)
}

// MTLFXTemporalScalerSPIObject wraps an existing Objective-C object that conforms to the MTLFXTemporalScalerSPI protocol.
type MTLFXTemporalScalerSPIObject struct {
	objectivec.Object
}

func (o MTLFXTemporalScalerSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLFXTemporalScalerSPIObjectFromID constructs a [MTLFXTemporalScalerSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLFXTemporalScalerSPIObjectFromID(id objc.ID) MTLFXTemporalScalerSPIObject {
	return MTLFXTemporalScalerSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLFXTemporalScalerSPIObject) DebugTexture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugTexture"))
	return objectivec.Object{ID: rv}
}
func (o MTLFXTemporalScalerSPIObject) DilatedMotionVectors() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("dilatedMotionVectors"))
	return objectivec.Object{ID: rv}
}
func (o MTLFXTemporalScalerSPIObject) EncodeToCommandQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeToCommandQueue:"), queue)
}
func (o MTLFXTemporalScalerSPIObject) ExecutionMode() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("executionMode"))
	return rv
}
func (o MTLFXTemporalScalerSPIObject) PreviousJitterOffset() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](o.ID, objc.Sel("previousJitterOffset"))
	return rv
}
func (o MTLFXTemporalScalerSPIObject) SetDebugTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDebugTexture:"), texture)
}
func (o MTLFXTemporalScalerSPIObject) SetPreviousJitterOffset(offset corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setPreviousJitterOffset:"), offset)
}
