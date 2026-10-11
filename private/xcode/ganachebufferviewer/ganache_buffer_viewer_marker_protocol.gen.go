// Code generated from Apple documentation for ganachebufferviewer. DO NOT EDIT.

package ganachebufferviewer

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GanacheBufferViewerMarker protocol.
type GanacheBufferViewerMarker interface {
	objectivec.IObject
}

// GanacheBufferViewerMarkerObject wraps an existing Objective-C object that conforms to the GanacheBufferViewerMarker protocol.
type GanacheBufferViewerMarkerObject struct {
	objectivec.Object
}

func (o GanacheBufferViewerMarkerObject) BaseObject() objectivec.Object {
	return o.Object
}

// GanacheBufferViewerMarkerObjectFromID constructs a [GanacheBufferViewerMarkerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GanacheBufferViewerMarkerObjectFromID(id objc.ID) GanacheBufferViewerMarkerObject {
	return GanacheBufferViewerMarkerObject{
		Object: objectivec.ObjectFromID(id),
	}
}
