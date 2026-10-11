// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTLocationSimulationServiceRequests protocol.
type DTLocationSimulationServiceRequests interface {
	objectivec.IObject

	// SimulateLocationWithLatitudeLongitude protocol.
	SimulateLocationWithLatitudeLongitude(latitude objectivec.IObject, longitude objectivec.IObject)

	// StopLocationSimulation protocol.
	StopLocationSimulation()
}

// DTLocationSimulationServiceRequestsObject wraps an existing Objective-C object that conforms to the DTLocationSimulationServiceRequests protocol.
type DTLocationSimulationServiceRequestsObject struct {
	objectivec.Object
}

func (o DTLocationSimulationServiceRequestsObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTLocationSimulationServiceRequestsObjectFromID constructs a [DTLocationSimulationServiceRequestsObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTLocationSimulationServiceRequestsObjectFromID(id objc.ID) DTLocationSimulationServiceRequestsObject {
	return DTLocationSimulationServiceRequestsObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTLocationSimulationServiceRequestsObject) SimulateLocationWithLatitudeLongitude(latitude objectivec.IObject, longitude objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("simulateLocationWithLatitude:longitude:"), latitude, longitude)
}
func (o DTLocationSimulationServiceRequestsObject) StopLocationSimulation() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopLocationSimulation"))
}
