// Code generated from Apple documentation for ganachebufferviewer. DO NOT EDIT.

package ganachebufferviewer

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GanacheBufferViewerResource protocol.
type GanacheBufferViewerResource interface {
	objectivec.IObject

	// PlaceholderImageWithCompletion protocol.
	PlaceholderImageWithCompletion(completion unsafe.Pointer)

	// ThumbnailImageWithCompletion protocol.
	ThumbnailImageWithCompletion(completion unsafe.Pointer)
}

// GanacheBufferViewerResourceObject wraps an existing Objective-C object that conforms to the GanacheBufferViewerResource protocol.
type GanacheBufferViewerResourceObject struct {
	objectivec.Object
}

func (o GanacheBufferViewerResourceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GanacheBufferViewerResourceObjectFromID constructs a [GanacheBufferViewerResourceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GanacheBufferViewerResourceObjectFromID(id objc.ID) GanacheBufferViewerResourceObject {
	return GanacheBufferViewerResourceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GanacheBufferViewerResourceObject) PlaceholderImageWithCompletion(completion unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("placeholderImageWithCompletion:"), completion)
}
func (o GanacheBufferViewerResourceObject) ThumbnailImageWithCompletion(completion unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("thumbnailImageWithCompletion:"), completion)
}
