// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTApplicationListingServiceRequests protocol.
type DTApplicationListingServiceRequests interface {
	objectivec.IObject

	// InstalledApplicationsMatchingRegisterUpdateToken protocol.
	InstalledApplicationsMatchingRegisterUpdateToken(matching objectivec.IObject, token objectivec.IObject) objectivec.IObject

	// UnregisterUpdateToken protocol.
	UnregisterUpdateToken(token objectivec.IObject)
}

// DTApplicationListingServiceRequestsObject wraps an existing Objective-C object that conforms to the DTApplicationListingServiceRequests protocol.
type DTApplicationListingServiceRequestsObject struct {
	objectivec.Object
}

func (o DTApplicationListingServiceRequestsObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTApplicationListingServiceRequestsObjectFromID constructs a [DTApplicationListingServiceRequestsObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTApplicationListingServiceRequestsObjectFromID(id objc.ID) DTApplicationListingServiceRequestsObject {
	return DTApplicationListingServiceRequestsObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTApplicationListingServiceRequestsObject) InstalledApplicationsMatchingRegisterUpdateToken(matching objectivec.IObject, token objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("installedApplicationsMatching:registerUpdateToken:"), matching, token)
	return objectivec.Object{ID: rv}
}
func (o DTApplicationListingServiceRequestsObject) UnregisterUpdateToken(token objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("unregisterUpdateToken:"), token)
}
