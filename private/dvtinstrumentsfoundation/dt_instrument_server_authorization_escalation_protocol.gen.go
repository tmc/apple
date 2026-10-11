// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTInstrumentServerAuthorizationEscalation protocol.
type DTInstrumentServerAuthorizationEscalation interface {
	objectivec.IObject

	// _promoteAuthorization protocol.
	_promoteAuthorization(authorization objectivec.IObject)
}

// DTInstrumentServerAuthorizationEscalationObject wraps an existing Objective-C object that conforms to the DTInstrumentServerAuthorizationEscalation protocol.
type DTInstrumentServerAuthorizationEscalationObject struct {
	objectivec.Object
}

func (o DTInstrumentServerAuthorizationEscalationObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTInstrumentServerAuthorizationEscalationObjectFromID constructs a [DTInstrumentServerAuthorizationEscalationObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTInstrumentServerAuthorizationEscalationObjectFromID(id objc.ID) DTInstrumentServerAuthorizationEscalationObject {
	return DTInstrumentServerAuthorizationEscalationObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTInstrumentServerAuthorizationEscalationObject) _promoteAuthorization(authorization objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("_promoteAuthorization:"), authorization)
}
