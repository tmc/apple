// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// _SignpostSupportMetadataSegmentProvider protocol.
type SignpostSupportMetadataSegmentProvider interface {
	objectivec.IObject

	// MetadataSegments protocol.
	MetadataSegments() objectivec.IObject
}

// SignpostSupportMetadataSegmentProviderObject wraps an existing Objective-C object that conforms to the SignpostSupportMetadataSegmentProvider protocol.
type SignpostSupportMetadataSegmentProviderObject struct {
	objectivec.Object
}

func (o SignpostSupportMetadataSegmentProviderObject) BaseObject() objectivec.Object {
	return o.Object
}

// SignpostSupportMetadataSegmentProviderObjectFromID constructs a [SignpostSupportMetadataSegmentProviderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SignpostSupportMetadataSegmentProviderObjectFromID(id objc.ID) SignpostSupportMetadataSegmentProviderObject {
	return SignpostSupportMetadataSegmentProviderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SignpostSupportMetadataSegmentProviderObject) MetadataSegments() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("metadataSegments"))
	return objectivec.Object{ID: rv}
}
