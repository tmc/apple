// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLDrawable protocol.
type MTLDrawable interface {
	objectivec.IObject

	// DrawableID protocol.
	DrawableID() uint64

	// Present protocol.
	Present()

	// PresentAfterMinimumDuration protocol.
	PresentAfterMinimumDuration(duration float64)

	// PresentAtTime protocol.
	PresentAtTime(time float64)

	// PresentedTime protocol.
	PresentedTime() float64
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

func (o MTLDrawableObject) DrawableID() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("drawableID"))
	return rv
}
func (o MTLDrawableObject) Present() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("present"))
}
func (o MTLDrawableObject) PresentAfterMinimumDuration(duration float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("presentAfterMinimumDuration:"), duration)
}
func (o MTLDrawableObject) PresentAtTime(time float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("presentAtTime:"), time)
}
func (o MTLDrawableObject) PresentedTime() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("presentedTime"))
	return rv
}
