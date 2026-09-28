// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSInputServerMouseTracker protocol.
//
// See: https://developer.apple.com/documentation/AppKit/NSInputServerMouseTracker
type NSInputServerMouseTracker interface {
	objectivec.IObject

	// MouseDownOnCharacterIndexAtCoordinateWithModifierClient protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServerMouseTracker/mouseDownOnCharacterIndex:atCoordinate:withModifier:client:
	MouseDownOnCharacterIndexAtCoordinateWithModifierClient(index uint, point corefoundation.CGPoint, flags uint, sender objectivec.IObject) bool

	// MouseDraggedOnCharacterIndexAtCoordinateWithModifierClient protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServerMouseTracker/mouseDraggedOnCharacterIndex:atCoordinate:withModifier:client:
	MouseDraggedOnCharacterIndexAtCoordinateWithModifierClient(index uint, point corefoundation.CGPoint, flags uint, sender objectivec.IObject) bool

	// MouseUpOnCharacterIndexAtCoordinateWithModifierClient protocol.
	//
	// See: https://developer.apple.com/documentation/AppKit/NSInputServerMouseTracker/mouseUpOnCharacterIndex:atCoordinate:withModifier:client:
	MouseUpOnCharacterIndexAtCoordinateWithModifierClient(index uint, point corefoundation.CGPoint, flags uint, sender objectivec.IObject)
}

// NSInputServerMouseTrackerObject wraps an existing Objective-C object that conforms to the NSInputServerMouseTracker protocol.
type NSInputServerMouseTrackerObject struct {
	objectivec.Object
}

func (o NSInputServerMouseTrackerObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSInputServerMouseTrackerObjectFromID constructs a [NSInputServerMouseTrackerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSInputServerMouseTrackerObjectFromID(id objc.ID) NSInputServerMouseTrackerObject {
	return NSInputServerMouseTrackerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServerMouseTracker/mouseDownOnCharacterIndex:atCoordinate:withModifier:client:
func (o NSInputServerMouseTrackerObject) MouseDownOnCharacterIndexAtCoordinateWithModifierClient(index uint, point corefoundation.CGPoint, flags uint, sender objectivec.IObject) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("mouseDownOnCharacterIndex:atCoordinate:withModifier:client:"), index, point, flags, sender)
	return rv
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServerMouseTracker/mouseDraggedOnCharacterIndex:atCoordinate:withModifier:client:
func (o NSInputServerMouseTrackerObject) MouseDraggedOnCharacterIndexAtCoordinateWithModifierClient(index uint, point corefoundation.CGPoint, flags uint, sender objectivec.IObject) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("mouseDraggedOnCharacterIndex:atCoordinate:withModifier:client:"), index, point, flags, sender)
	return rv
}

// See: https://developer.apple.com/documentation/AppKit/NSInputServerMouseTracker/mouseUpOnCharacterIndex:atCoordinate:withModifier:client:
func (o NSInputServerMouseTrackerObject) MouseUpOnCharacterIndexAtCoordinateWithModifierClient(index uint, point corefoundation.CGPoint, flags uint, sender objectivec.IObject) {
	objc.Send[struct{}](o.ID, objc.Sel("mouseUpOnCharacterIndex:atCoordinate:withModifier:client:"), index, point, flags, sender)
}
