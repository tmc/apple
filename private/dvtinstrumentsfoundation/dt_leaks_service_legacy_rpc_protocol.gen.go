// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTLeaksServiceLegacyRPC protocol.
type DTLeaksServiceLegacyRPC interface {
	objectivec.IObject

	// CancelAllRequests protocol.
	CancelAllRequests()
}

// DTLeaksServiceLegacyRPCObject wraps an existing Objective-C object that conforms to the DTLeaksServiceLegacyRPC protocol.
type DTLeaksServiceLegacyRPCObject struct {
	objectivec.Object
}

func (o DTLeaksServiceLegacyRPCObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTLeaksServiceLegacyRPCObjectFromID constructs a [DTLeaksServiceLegacyRPCObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTLeaksServiceLegacyRPCObjectFromID(id objc.ID) DTLeaksServiceLegacyRPCObject {
	return DTLeaksServiceLegacyRPCObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTLeaksServiceLegacyRPCObject) CancelAllRequests() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("cancelAllRequests"))
}
