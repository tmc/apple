// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTSamplingServiceAuthorizedAPI protocol.
type DTSamplingServiceAuthorizedAPI interface {
	objectivec.IObject

	// SetOutputRate protocol.
	SetOutputRate(rate objectivec.IObject)

	// SetSamplingRate protocol.
	SetSamplingRate(rate objectivec.IObject)

	// SetTargetPid protocol.
	SetTargetPid(pid objectivec.IObject)

	// StartSampling protocol.
	StartSampling()

	// StopSampling protocol.
	StopSampling()
}

// DTSamplingServiceAuthorizedAPIObject wraps an existing Objective-C object that conforms to the DTSamplingServiceAuthorizedAPI protocol.
type DTSamplingServiceAuthorizedAPIObject struct {
	objectivec.Object
}

func (o DTSamplingServiceAuthorizedAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTSamplingServiceAuthorizedAPIObjectFromID constructs a [DTSamplingServiceAuthorizedAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTSamplingServiceAuthorizedAPIObjectFromID(id objc.ID) DTSamplingServiceAuthorizedAPIObject {
	return DTSamplingServiceAuthorizedAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTSamplingServiceAuthorizedAPIObject) SetOutputRate(rate objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setOutputRate:"), rate)
}
func (o DTSamplingServiceAuthorizedAPIObject) SetSamplingRate(rate objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSamplingRate:"), rate)
}
func (o DTSamplingServiceAuthorizedAPIObject) SetTargetPid(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTargetPid:"), pid)
}
func (o DTSamplingServiceAuthorizedAPIObject) StartSampling() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startSampling"))
}
func (o DTSamplingServiceAuthorizedAPIObject) StopSampling() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopSampling"))
}
