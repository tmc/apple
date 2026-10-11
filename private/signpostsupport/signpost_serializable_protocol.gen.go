// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SignpostSerializable protocol.
type SignpostSerializable interface {
	objectivec.IObject

	// SerializationTypeNumber protocol.
	SerializationTypeNumber() objectivec.IObject

	// HumanReadableType protocol.
	HumanReadableType() objectivec.IObject

	// HumanReadableDictionaryRepresentation protocol.
	HumanReadableDictionaryRepresentation() objectivec.IObject

	// SerializeableDictionaryWithShouldRedact protocol.
	SerializeableDictionaryWithShouldRedact(redact bool) objectivec.IObject
}

// SignpostSerializableObject wraps an existing Objective-C object that conforms to the SignpostSerializable protocol.
type SignpostSerializableObject struct {
	objectivec.Object
}

func (o SignpostSerializableObject) BaseObject() objectivec.Object {
	return o.Object
}

// SignpostSerializableObjectFromID constructs a [SignpostSerializableObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SignpostSerializableObjectFromID(id objc.ID) SignpostSerializableObject {
	return SignpostSerializableObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SignpostSerializableObject) SerializationTypeNumber() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("serializationTypeNumber"))
	return objectivec.Object{ID: rv}
}
func (o SignpostSerializableObject) HumanReadableType() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("humanReadableType"))
	return objectivec.Object{ID: rv}
}
func (o SignpostSerializableObject) HumanReadableDictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("humanReadableDictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (o SignpostSerializableObject) SerializeableDictionaryWithShouldRedact(redact bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("serializeableDictionaryWithShouldRedact:"), redact)
	return objectivec.Object{ID: rv}
}
