// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSGestureRecognizerDelegate protocol.
type NSGestureRecognizerDelegate interface {
	objectivec.IObject

	// GestureRecognizerShouldAttemptToRecognizeWithEvent protocol.
	GestureRecognizerShouldAttemptToRecognizeWithEvent(recognizer objectivec.IObject, event objectivec.IObject) bool

	// GestureRecognizerShouldBeRequiredToFailByGestureRecognizer protocol.
	GestureRecognizerShouldBeRequiredToFailByGestureRecognizer(recognizer objectivec.IObject, recognizer2 objectivec.IObject) bool

	// GestureRecognizerShouldReceiveTouch protocol.
	GestureRecognizerShouldReceiveTouch(recognizer objectivec.IObject, touch objectivec.IObject) bool

	// GestureRecognizerShouldRecognizeSimultaneouslyWithGestureRecognizer protocol.
	GestureRecognizerShouldRecognizeSimultaneouslyWithGestureRecognizer(recognizer objectivec.IObject, recognizer2 objectivec.IObject) bool

	// GestureRecognizerShouldRequireFailureOfGestureRecognizer protocol.
	GestureRecognizerShouldRequireFailureOfGestureRecognizer(recognizer objectivec.IObject, recognizer2 objectivec.IObject) bool

	// GestureRecognizerShouldBegin protocol.
	GestureRecognizerShouldBegin(begin objectivec.IObject) bool
}

// NSGestureRecognizerDelegateObject wraps an existing Objective-C object that conforms to the NSGestureRecognizerDelegate protocol.
type NSGestureRecognizerDelegateObject struct {
	objectivec.Object
}

func (o NSGestureRecognizerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSGestureRecognizerDelegateObjectFromID constructs a [NSGestureRecognizerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSGestureRecognizerDelegateObjectFromID(id objc.ID) NSGestureRecognizerDelegateObject {
	return NSGestureRecognizerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSGestureRecognizerDelegateObject) GestureRecognizerShouldAttemptToRecognizeWithEvent(recognizer objectivec.IObject, event objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("gestureRecognizer:shouldAttemptToRecognizeWithEvent:"), recognizer, event)
	return rv
}
func (o NSGestureRecognizerDelegateObject) GestureRecognizerShouldBeRequiredToFailByGestureRecognizer(recognizer objectivec.IObject, recognizer2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("gestureRecognizer:shouldBeRequiredToFailByGestureRecognizer:"), recognizer, recognizer2)
	return rv
}
func (o NSGestureRecognizerDelegateObject) GestureRecognizerShouldReceiveTouch(recognizer objectivec.IObject, touch objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("gestureRecognizer:shouldReceiveTouch:"), recognizer, touch)
	return rv
}
func (o NSGestureRecognizerDelegateObject) GestureRecognizerShouldRecognizeSimultaneouslyWithGestureRecognizer(recognizer objectivec.IObject, recognizer2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("gestureRecognizer:shouldRecognizeSimultaneouslyWithGestureRecognizer:"), recognizer, recognizer2)
	return rv
}
func (o NSGestureRecognizerDelegateObject) GestureRecognizerShouldRequireFailureOfGestureRecognizer(recognizer objectivec.IObject, recognizer2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("gestureRecognizer:shouldRequireFailureOfGestureRecognizer:"), recognizer, recognizer2)
	return rv
}
func (o NSGestureRecognizerDelegateObject) GestureRecognizerShouldBegin(begin objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("gestureRecognizerShouldBegin:"), begin)
	return rv
}
