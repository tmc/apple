// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GanacheBufferViewerField protocol.
type GanacheBufferViewerField interface {
	objectivec.IObject
}

// GanacheBufferViewerFieldObject wraps an existing Objective-C object that conforms to the GanacheBufferViewerField protocol.
type GanacheBufferViewerFieldObject struct {
	objectivec.Object
}

func (o GanacheBufferViewerFieldObject) BaseObject() objectivec.Object {
	return o.Object
}

// GanacheBufferViewerFieldObjectFromID constructs a [GanacheBufferViewerFieldObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GanacheBufferViewerFieldObjectFromID(id objc.ID) GanacheBufferViewerFieldObject {
	return GanacheBufferViewerFieldObject{
		Object: objectivec.ObjectFromID(id),
	}
}
