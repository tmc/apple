// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTInstrumentServerAllowedRPC protocol.
type DTInstrumentServerAllowedRPC interface {
	objectivec.IObject

	// SetMaxConnectionEnqueue protocol.
	SetMaxConnectionEnqueue(enqueue uint64)
}

// DTInstrumentServerAllowedRPCObject wraps an existing Objective-C object that conforms to the DTInstrumentServerAllowedRPC protocol.
type DTInstrumentServerAllowedRPCObject struct {
	objectivec.Object
}

func (o DTInstrumentServerAllowedRPCObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTInstrumentServerAllowedRPCObjectFromID constructs a [DTInstrumentServerAllowedRPCObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTInstrumentServerAllowedRPCObjectFromID(id objc.ID) DTInstrumentServerAllowedRPCObject {
	return DTInstrumentServerAllowedRPCObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTInstrumentServerAllowedRPCObject) SetMaxConnectionEnqueue(enqueue uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMaxConnectionEnqueue:"), enqueue)
}
