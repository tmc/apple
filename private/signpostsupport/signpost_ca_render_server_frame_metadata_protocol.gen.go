// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SignpostCARenderServerFrameMetadata protocol.
type SignpostCARenderServerFrameMetadata interface {
	objectivec.IObject

	// FrameSeed protocol.
	FrameSeed() uint32
}

// SignpostCARenderServerFrameMetadataObject wraps an existing Objective-C object that conforms to the SignpostCARenderServerFrameMetadata protocol.
type SignpostCARenderServerFrameMetadataObject struct {
	objectivec.Object
}

func (o SignpostCARenderServerFrameMetadataObject) BaseObject() objectivec.Object {
	return o.Object
}

// SignpostCARenderServerFrameMetadataObjectFromID constructs a [SignpostCARenderServerFrameMetadataObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SignpostCARenderServerFrameMetadataObjectFromID(id objc.ID) SignpostCARenderServerFrameMetadataObject {
	return SignpostCARenderServerFrameMetadataObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SignpostCARenderServerFrameMetadataObject) FrameSeed() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("frameSeed"))
	return rv
}
