// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// OSLogEventDeserializerDataSourceDelegate protocol.
type OSLogEventDeserializerDataSourceDelegate interface {
	objectivec.IObject

	// MetadataChunk protocol.
	MetadataChunk() objectivec.IObject

	// NextEventDataChunk protocol.
	NextEventDataChunk() objectivec.IObject
}

// OSLogEventDeserializerDataSourceDelegateObject wraps an existing Objective-C object that conforms to the OSLogEventDeserializerDataSourceDelegate protocol.
type OSLogEventDeserializerDataSourceDelegateObject struct {
	objectivec.Object
}

func (o OSLogEventDeserializerDataSourceDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// OSLogEventDeserializerDataSourceDelegateObjectFromID constructs a [OSLogEventDeserializerDataSourceDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func OSLogEventDeserializerDataSourceDelegateObjectFromID(id objc.ID) OSLogEventDeserializerDataSourceDelegateObject {
	return OSLogEventDeserializerDataSourceDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o OSLogEventDeserializerDataSourceDelegateObject) MetadataChunk() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("metadataChunk"))
	return objectivec.Object{ID: rv}
}
func (o OSLogEventDeserializerDataSourceDelegateObject) NextEventDataChunk() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("nextEventDataChunk"))
	return objectivec.Object{ID: rv}
}
