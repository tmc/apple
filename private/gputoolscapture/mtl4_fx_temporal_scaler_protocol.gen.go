// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4FXTemporalScaler protocol.
type MTL4FXTemporalScaler interface {
	objectivec.IObject

	// EncodeToCommandBuffer protocol.
	EncodeToCommandBuffer(buffer objectivec.IObject)
}

// MTL4FXTemporalScalerObject wraps an existing Objective-C object that conforms to the MTL4FXTemporalScaler protocol.
type MTL4FXTemporalScalerObject struct {
	objectivec.Object
}

func (o MTL4FXTemporalScalerObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4FXTemporalScalerObjectFromID constructs a [MTL4FXTemporalScalerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4FXTemporalScalerObjectFromID(id objc.ID) MTL4FXTemporalScalerObject {
	return MTL4FXTemporalScalerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4FXTemporalScalerObject) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
