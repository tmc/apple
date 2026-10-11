// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTObjectAllocServiceAuthorizedAPI protocol.
type DTObjectAllocServiceAuthorizedAPI interface {
	objectivec.IObject

	// AttachToPidEventsMask protocol.
	AttachToPidEventsMask(pid objectivec.IObject, mask objectivec.IObject) objectivec.IObject

	// PreparedEnvironmentForLaunchEventsMask protocol.
	PreparedEnvironmentForLaunchEventsMask(launch objectivec.IObject, mask objectivec.IObject) objectivec.IObject

	// StopCollection protocol.
	StopCollection()
}

// DTObjectAllocServiceAuthorizedAPIObject wraps an existing Objective-C object that conforms to the DTObjectAllocServiceAuthorizedAPI protocol.
type DTObjectAllocServiceAuthorizedAPIObject struct {
	objectivec.Object
}

func (o DTObjectAllocServiceAuthorizedAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTObjectAllocServiceAuthorizedAPIObjectFromID constructs a [DTObjectAllocServiceAuthorizedAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTObjectAllocServiceAuthorizedAPIObjectFromID(id objc.ID) DTObjectAllocServiceAuthorizedAPIObject {
	return DTObjectAllocServiceAuthorizedAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTObjectAllocServiceAuthorizedAPIObject) AttachToPidEventsMask(pid objectivec.IObject, mask objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("attachToPid:eventsMask:"), pid, mask)
	return objectivec.Object{ID: rv}
}
func (o DTObjectAllocServiceAuthorizedAPIObject) PreparedEnvironmentForLaunchEventsMask(launch objectivec.IObject, mask objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("preparedEnvironmentForLaunch:eventsMask:"), launch, mask)
	return objectivec.Object{ID: rv}
}
func (o DTObjectAllocServiceAuthorizedAPIObject) StopCollection() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopCollection"))
}
