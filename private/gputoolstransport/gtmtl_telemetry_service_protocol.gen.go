// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLTelemetryService protocol.
type GTMTLTelemetryService interface {
	objectivec.IObject

	// Update protocol.
	Update(update objectivec.IObject) objectivec.IObject

	// Query protocol.
	Query(query objectivec.IObject) objectivec.IObject
}

// GTMTLTelemetryServiceObject wraps an existing Objective-C object that conforms to the GTMTLTelemetryService protocol.
type GTMTLTelemetryServiceObject struct {
	objectivec.Object
}

func (o GTMTLTelemetryServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLTelemetryServiceObjectFromID constructs a [GTMTLTelemetryServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLTelemetryServiceObjectFromID(id objc.ID) GTMTLTelemetryServiceObject {
	return GTMTLTelemetryServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLTelemetryServiceObject) Update(update objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("update:"), update)
	return objectivec.Object{ID: rv}
}
func (o GTMTLTelemetryServiceObject) Query(query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("query:"), query)
	return objectivec.Object{ID: rv}
}
