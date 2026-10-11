// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLDrawable protocol.
type MTLDrawable interface {
	objectivec.IObject

	// Present protocol.
	Present()

	// PresentAtTime protocol.
	PresentAtTime(time float64)

	// PresentAfterMinimumDuration protocol.
	PresentAfterMinimumDuration(duration float64)

	// AddPresentedHandler protocol.
	AddPresentedHandler(handler unsafe.Pointer)
}

// MTLDrawableObject wraps an existing Objective-C object that conforms to the MTLDrawable protocol.
type MTLDrawableObject struct {
	objectivec.Object
}

func (o MTLDrawableObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLDrawableObjectFromID constructs a [MTLDrawableObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLDrawableObjectFromID(id objc.ID) MTLDrawableObject {
	return MTLDrawableObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLDrawableObject) Present() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("present"))
}
func (o MTLDrawableObject) PresentAtTime(time float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("presentAtTime:"), time)
}
func (o MTLDrawableObject) PresentAfterMinimumDuration(duration float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("presentAfterMinimumDuration:"), duration)
}
func (o MTLDrawableObject) AddPresentedHandler(handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addPresentedHandler:"), handler)
}
