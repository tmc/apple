// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GanacheBufferViewerValue protocol.
type GanacheBufferViewerValue interface {
	objectivec.IObject
}

// GanacheBufferViewerValueObject wraps an existing Objective-C object that conforms to the GanacheBufferViewerValue protocol.
type GanacheBufferViewerValueObject struct {
	objectivec.Object
}

func (o GanacheBufferViewerValueObject) BaseObject() objectivec.Object {
	return o.Object
}

// GanacheBufferViewerValueObjectFromID constructs a [GanacheBufferViewerValueObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GanacheBufferViewerValueObjectFromID(id objc.ID) GanacheBufferViewerValueObject {
	return GanacheBufferViewerValueObject{
		Object: objectivec.ObjectFromID(id),
	}
}
