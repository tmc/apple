// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTGraphicsServiceAuthorizedAPI protocol.
type DTGraphicsServiceAuthorizedAPI interface {
	objectivec.IObject

	// AvailableStatistics protocol.
	AvailableStatistics() objectivec.IObject

	// Cleanup protocol.
	Cleanup()

	// DriverNames protocol.
	DriverNames() objectivec.IObject

	// SetSamplingRate protocol.
	SetSamplingRate(rate objectivec.IObject)

	// SetValueForSwitchName protocol.
	SetValueForSwitchName(value objectivec.IObject, name objectivec.IObject)

	// StartSamplingAtTimeInterval protocol.
	StartSamplingAtTimeInterval(interval objectivec.IObject)

	// StartSamplingAtTimeIntervalProcessIdentifier protocol.
	StartSamplingAtTimeIntervalProcessIdentifier(interval objectivec.IObject, identifier objectivec.IObject)

	// StopSampling protocol.
	StopSampling()

	// ValueForSwitch protocol.
	ValueForSwitch(switch_ objectivec.IObject) objectivec.IObject
}

// DTGraphicsServiceAuthorizedAPIObject wraps an existing Objective-C object that conforms to the DTGraphicsServiceAuthorizedAPI protocol.
type DTGraphicsServiceAuthorizedAPIObject struct {
	objectivec.Object
}

func (o DTGraphicsServiceAuthorizedAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTGraphicsServiceAuthorizedAPIObjectFromID constructs a [DTGraphicsServiceAuthorizedAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTGraphicsServiceAuthorizedAPIObjectFromID(id objc.ID) DTGraphicsServiceAuthorizedAPIObject {
	return DTGraphicsServiceAuthorizedAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTGraphicsServiceAuthorizedAPIObject) AvailableStatistics() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("availableStatistics"))
	return objectivec.Object{ID: rv}
}
func (o DTGraphicsServiceAuthorizedAPIObject) Cleanup() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("cleanup"))
}
func (o DTGraphicsServiceAuthorizedAPIObject) DriverNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("driverNames"))
	return objectivec.Object{ID: rv}
}
func (o DTGraphicsServiceAuthorizedAPIObject) SetSamplingRate(rate objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSamplingRate:"), rate)
}
func (o DTGraphicsServiceAuthorizedAPIObject) SetValueForSwitchName(value objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setValue:forSwitchName:"), value, name)
}
func (o DTGraphicsServiceAuthorizedAPIObject) StartSamplingAtTimeInterval(interval objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startSamplingAtTimeInterval:"), interval)
}
func (o DTGraphicsServiceAuthorizedAPIObject) StartSamplingAtTimeIntervalProcessIdentifier(interval objectivec.IObject, identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startSamplingAtTimeInterval:processIdentifier:"), interval, identifier)
}
func (o DTGraphicsServiceAuthorizedAPIObject) StopSampling() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopSampling"))
}
func (o DTGraphicsServiceAuthorizedAPIObject) ValueForSwitch(switch_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("valueForSwitch:"), switch_)
	return objectivec.Object{ID: rv}
}
