// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SignpostJSONRepresentable protocol.
type SignpostJSONRepresentable interface {
	objectivec.IObject

	// DictionaryRepresentation protocol.
	DictionaryRepresentation() objectivec.IObject

	// JsonDescription protocol.
	JsonDescription(description uint64) objectivec.IObject
}

// SignpostJSONRepresentableObject wraps an existing Objective-C object that conforms to the SignpostJSONRepresentable protocol.
type SignpostJSONRepresentableObject struct {
	objectivec.Object
}

func (o SignpostJSONRepresentableObject) BaseObject() objectivec.Object {
	return o.Object
}

// SignpostJSONRepresentableObjectFromID constructs a [SignpostJSONRepresentableObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SignpostJSONRepresentableObjectFromID(id objc.ID) SignpostJSONRepresentableObject {
	return SignpostJSONRepresentableObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SignpostJSONRepresentableObject) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (o SignpostJSONRepresentableObject) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
