// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLFXSpatialScalerSPI protocol.
type MTLFXSpatialScalerSPI interface {
	objectivec.IObject

	// DebugTexture protocol.
	DebugTexture() objectivec.IObject

	// EncodeToCommandQueue protocol.
	EncodeToCommandQueue(queue objectivec.IObject)

	// SetDebugTexture protocol.
	SetDebugTexture(texture objectivec.IObject)
}

// MTLFXSpatialScalerSPIObject wraps an existing Objective-C object that conforms to the MTLFXSpatialScalerSPI protocol.
type MTLFXSpatialScalerSPIObject struct {
	objectivec.Object
}

func (o MTLFXSpatialScalerSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLFXSpatialScalerSPIObjectFromID constructs a [MTLFXSpatialScalerSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLFXSpatialScalerSPIObjectFromID(id objc.ID) MTLFXSpatialScalerSPIObject {
	return MTLFXSpatialScalerSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLFXSpatialScalerSPIObject) DebugTexture() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugTexture"))
	return objectivec.Object{ID: rv}
}
func (o MTLFXSpatialScalerSPIObject) EncodeToCommandQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeToCommandQueue:"), queue)
}
func (o MTLFXSpatialScalerSPIObject) SetDebugTexture(texture objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDebugTexture:"), texture)
}
