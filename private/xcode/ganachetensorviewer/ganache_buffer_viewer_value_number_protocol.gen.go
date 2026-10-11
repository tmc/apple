// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GanacheBufferViewerValueNumber protocol.
type GanacheBufferViewerValueNumber interface {
	objectivec.IObject

	// AsyncValueWithCompletion protocol.
	AsyncValueWithCompletion(completion unsafe.Pointer)
}

// GanacheBufferViewerValueNumberObject wraps an existing Objective-C object that conforms to the GanacheBufferViewerValueNumber protocol.
type GanacheBufferViewerValueNumberObject struct {
	objectivec.Object
}

func (o GanacheBufferViewerValueNumberObject) BaseObject() objectivec.Object {
	return o.Object
}

// GanacheBufferViewerValueNumberObjectFromID constructs a [GanacheBufferViewerValueNumberObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GanacheBufferViewerValueNumberObjectFromID(id objc.ID) GanacheBufferViewerValueNumberObject {
	return GanacheBufferViewerValueNumberObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GanacheBufferViewerValueNumberObject) AsyncValueWithCompletion(completion unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("asyncValueWithCompletion:"), completion)
}
