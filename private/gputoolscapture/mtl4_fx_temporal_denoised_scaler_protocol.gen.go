// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4FXTemporalDenoisedScaler protocol.
type MTL4FXTemporalDenoisedScaler interface {
	objectivec.IObject

	// EncodeToCommandBuffer protocol.
	EncodeToCommandBuffer(buffer objectivec.IObject)
}

// MTL4FXTemporalDenoisedScalerObject wraps an existing Objective-C object that conforms to the MTL4FXTemporalDenoisedScaler protocol.
type MTL4FXTemporalDenoisedScalerObject struct {
	objectivec.Object
}

func (o MTL4FXTemporalDenoisedScalerObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4FXTemporalDenoisedScalerObjectFromID constructs a [MTL4FXTemporalDenoisedScalerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4FXTemporalDenoisedScalerObjectFromID(id objc.ID) MTL4FXTemporalDenoisedScalerObject {
	return MTL4FXTemporalDenoisedScalerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4FXTemporalDenoisedScalerObject) EncodeToCommandBuffer(buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeToCommandBuffer:"), buffer)
}
