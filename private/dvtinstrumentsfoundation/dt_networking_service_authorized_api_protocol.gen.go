// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTNetworkingServiceAuthorizedAPI protocol.
type DTNetworkingServiceAuthorizedAPI interface {
	objectivec.IObject

	// SetTargetPID protocol.
	SetTargetPID(pid objectivec.IObject)

	// StartMonitoring protocol.
	StartMonitoring()

	// StopMonitoring protocol.
	StopMonitoring()
}

// DTNetworkingServiceAuthorizedAPIObject wraps an existing Objective-C object that conforms to the DTNetworkingServiceAuthorizedAPI protocol.
type DTNetworkingServiceAuthorizedAPIObject struct {
	objectivec.Object
}

func (o DTNetworkingServiceAuthorizedAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTNetworkingServiceAuthorizedAPIObjectFromID constructs a [DTNetworkingServiceAuthorizedAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTNetworkingServiceAuthorizedAPIObjectFromID(id objc.ID) DTNetworkingServiceAuthorizedAPIObject {
	return DTNetworkingServiceAuthorizedAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTNetworkingServiceAuthorizedAPIObject) SetTargetPID(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTargetPID:"), pid)
}
func (o DTNetworkingServiceAuthorizedAPIObject) StartMonitoring() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startMonitoring"))
}
func (o DTNetworkingServiceAuthorizedAPIObject) StopMonitoring() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopMonitoring"))
}
