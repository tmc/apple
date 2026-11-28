// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4FXSpatialScalerSPI protocol.
type MTL4FXSpatialScalerSPI interface {
	objectivec.IObject

	// ColorTextureBarrierStages protocol.
	ColorTextureBarrierStages() uint64

	// DebugTexture protocol.
	DebugTexture() objectivec.IObject

	// OutputTextureBarrierStages protocol.
	OutputTextureBarrierStages() uint64

	// SetColorTextureBarrierStages protocol.
	SetColorTextureBarrierStages(stages uint64)

	// SetDebugTexture protocol.
	SetDebugTexture(texture objectivec.IObject)
}

// MTL4FXSpatialScalerSPIObject wraps an existing Objective-C object that conforms to the MTL4FXSpatialScalerSPI protocol.
type MTL4FXSpatialScalerSPIObject struct {
	objectivec.Object
}

func (o MTL4FXSpatialScalerSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4FXSpatialScalerSPIObjectFromID constructs a [MTL4FXSpatialScalerSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4FXSpatialScalerSPIObjectFromID(id objc.ID) MTL4FXSpatialScalerSPIObject {
	return MTL4FXSpatialScalerSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4FXSpatialScalerSPIObject) ColorTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("colorTextureBarrierStages"))
	return rv
}
func (o MTL4FXSpatialScalerSPIObject) DebugTexture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugTexture"))
	return objectivec.Object{ID: rv}
}
func (o MTL4FXSpatialScalerSPIObject) OutputTextureBarrierStages() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("outputTextureBarrierStages"))
	return rv
}
func (o MTL4FXSpatialScalerSPIObject) SetColorTextureBarrierStages(stages uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setColorTextureBarrierStages:"), stages)
}
func (o MTL4FXSpatialScalerSPIObject) SetDebugTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDebugTexture:"), texture)
}
