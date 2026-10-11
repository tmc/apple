// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLDeserializationContext protocol.
type MTLDeserializationContext interface {
	objectivec.IObject

	// FunctionWithFunctionRef protocol.
	FunctionWithFunctionRef(ref uint64) objectivec.IObject
}

// MTLDeserializationContextObject wraps an existing Objective-C object that conforms to the MTLDeserializationContext protocol.
type MTLDeserializationContextObject struct {
	objectivec.Object
}

func (o MTLDeserializationContextObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLDeserializationContextObjectFromID constructs a [MTLDeserializationContextObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLDeserializationContextObjectFromID(id objc.ID) MTLDeserializationContextObject {
	return MTLDeserializationContextObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLDeserializationContextObject) FunctionWithFunctionRef(ref uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionWithFunctionRef:"), ref)
	return objectivec.Object{ID: rv}
}
