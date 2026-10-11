// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTVMTrackingServiceAuthorizedAPI protocol.
type DTVMTrackingServiceAuthorizedAPI interface {
	objectivec.IObject

	// ConfigureLaunchEnvironment protocol.
	ConfigureLaunchEnvironment(environment objectivec.IObject) objectivec.IObject

	// RequestVMSnapshot protocol.
	RequestVMSnapshot() objectivec.IObject

	// SetTargetPidReferenceDate protocol.
	SetTargetPidReferenceDate(pid objectivec.IObject, date objectivec.IObject)

	// StartTracking protocol.
	StartTracking()

	// StopTracking protocol.
	StopTracking()
}

// DTVMTrackingServiceAuthorizedAPIObject wraps an existing Objective-C object that conforms to the DTVMTrackingServiceAuthorizedAPI protocol.
type DTVMTrackingServiceAuthorizedAPIObject struct {
	objectivec.Object
}

func (o DTVMTrackingServiceAuthorizedAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTVMTrackingServiceAuthorizedAPIObjectFromID constructs a [DTVMTrackingServiceAuthorizedAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTVMTrackingServiceAuthorizedAPIObjectFromID(id objc.ID) DTVMTrackingServiceAuthorizedAPIObject {
	return DTVMTrackingServiceAuthorizedAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTVMTrackingServiceAuthorizedAPIObject) ConfigureLaunchEnvironment(environment objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("configureLaunchEnvironment:"), environment)
	return objectivec.Object{ID: rv}
}
func (o DTVMTrackingServiceAuthorizedAPIObject) RequestVMSnapshot() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("requestVMSnapshot"))
	return objectivec.Object{ID: rv}
}
func (o DTVMTrackingServiceAuthorizedAPIObject) SetTargetPidReferenceDate(pid objectivec.IObject, date objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setTargetPid:referenceDate:"), pid, date)
}
func (o DTVMTrackingServiceAuthorizedAPIObject) StartTracking() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startTracking"))
}
func (o DTVMTrackingServiceAuthorizedAPIObject) StopTracking() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopTracking"))
}
