// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSDraggingInfo protocol.
type NSDraggingInfo interface {
	objectivec.IObject

	// SlideDraggedImageTo protocol.
	SlideDraggedImageTo(to unsafe.Pointer)

	// NamesOfPromisedFilesDroppedAtDestination protocol.
	NamesOfPromisedFilesDroppedAtDestination(destination objectivec.IObject) objectivec.IObject

	// EnumerateDraggingItemsWithOptionsForViewClassesSearchOptionsUsingBlock protocol.
	EnumerateDraggingItemsWithOptionsForViewClassesSearchOptionsUsingBlock(options uint64, view objectivec.IObject, classes objectivec.IObject, options2 objectivec.IObject, block unsafe.Pointer)

	// ResetSpringLoading protocol.
	ResetSpringLoading()
}

// NSDraggingInfoObject wraps an existing Objective-C object that conforms to the NSDraggingInfo protocol.
type NSDraggingInfoObject struct {
	objectivec.Object
}

func (o NSDraggingInfoObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSDraggingInfoObjectFromID constructs a [NSDraggingInfoObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSDraggingInfoObjectFromID(id objc.ID) NSDraggingInfoObject {
	return NSDraggingInfoObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSDraggingInfoObject) SlideDraggedImageTo(to unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("slideDraggedImageTo:"), to)
}
func (o NSDraggingInfoObject) NamesOfPromisedFilesDroppedAtDestination(destination objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("namesOfPromisedFilesDroppedAtDestination:"), destination)
	return objectivec.Object{ID: rv}
}
func (o NSDraggingInfoObject) EnumerateDraggingItemsWithOptionsForViewClassesSearchOptionsUsingBlock(options uint64, view objectivec.IObject, classes objectivec.IObject, options2 objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("enumerateDraggingItemsWithOptions:forView:classes:searchOptions:usingBlock:"), options, view, classes, options2, block)
}
func (o NSDraggingInfoObject) ResetSpringLoading() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resetSpringLoading"))
}
