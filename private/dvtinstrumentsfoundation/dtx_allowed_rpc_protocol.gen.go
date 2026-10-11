// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTXAllowedRPC protocol.
type DTXAllowedRPC interface {
	objectivec.IObject
}

// DTXAllowedRPCObject wraps an existing Objective-C object that conforms to the DTXAllowedRPC protocol.
type DTXAllowedRPCObject struct {
	objectivec.Object
}

func (o DTXAllowedRPCObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTXAllowedRPCObjectFromID constructs a [DTXAllowedRPCObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTXAllowedRPCObjectFromID(id objc.ID) DTXAllowedRPCObject {
	return DTXAllowedRPCObject{
		Object: objectivec.ObjectFromID(id),
	}
}
