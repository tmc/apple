// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTObjectAllocServiceLegacyAPI protocol.
type DTObjectAllocServiceLegacyAPI interface {
	objectivec.IObject

	// StartCollectionWithPid protocol.
	StartCollectionWithPid(pid int32)
}

// DTObjectAllocServiceLegacyAPIObject wraps an existing Objective-C object that conforms to the DTObjectAllocServiceLegacyAPI protocol.
type DTObjectAllocServiceLegacyAPIObject struct {
	objectivec.Object
}

func (o DTObjectAllocServiceLegacyAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTObjectAllocServiceLegacyAPIObjectFromID constructs a [DTObjectAllocServiceLegacyAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTObjectAllocServiceLegacyAPIObjectFromID(id objc.ID) DTObjectAllocServiceLegacyAPIObject {
	return DTObjectAllocServiceLegacyAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTObjectAllocServiceLegacyAPIObject) StartCollectionWithPid(pid int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startCollectionWithPid:"), pid)
}
