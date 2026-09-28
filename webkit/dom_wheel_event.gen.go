// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMWheelEvent] class.
var (
	_DOMWheelEventClass     DOMWheelEventClass
	_DOMWheelEventClassOnce sync.Once
)

func getDOMWheelEventClass() DOMWheelEventClass {
	_DOMWheelEventClassOnce.Do(func() {
		_DOMWheelEventClass = DOMWheelEventClass{class: objc.GetClass("DOMWheelEvent")}
	})
	return _DOMWheelEventClass
}

// GetDOMWheelEventClass returns the class object for DOMWheelEvent.
func GetDOMWheelEventClass() DOMWheelEventClass {
	return getDOMWheelEventClass()
}

type DOMWheelEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMWheelEventClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMWheelEventClass) Alloc() DOMWheelEvent {
	rv := objc.Send[DOMWheelEvent](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMWheelEvent.IsHorizontal]
//   - [DOMWheelEvent.WheelDelta]
//   - [DOMWheelEvent.WheelDeltaX]
//   - [DOMWheelEvent.WheelDeltaY]
//
// See: https://developer.apple.com/documentation/WebKit/DOMWheelEvent
type DOMWheelEvent struct {
	DOMMouseEvent
}

// DOMWheelEventFromID constructs a [DOMWheelEvent] from an objc.ID.
func DOMWheelEventFromID(id objc.ID) DOMWheelEvent {
	return DOMWheelEvent{DOMMouseEvent: DOMMouseEventFromID(id)}
}

// NOTE: DOMWheelEvent adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMWheelEvent] class.
//
// # Instance Properties
//
//   - [IDOMWheelEvent.IsHorizontal]
//   - [IDOMWheelEvent.WheelDelta]
//   - [IDOMWheelEvent.WheelDeltaX]
//   - [IDOMWheelEvent.WheelDeltaY]
//
// See: https://developer.apple.com/documentation/WebKit/DOMWheelEvent
type IDOMWheelEvent interface {
	IDOMMouseEvent

	// Topic: Instance Properties

	IsHorizontal() bool
	WheelDelta() int32
	WheelDeltaX() int32
	WheelDeltaY() int32
}

// Init initializes the instance.
func (d DOMWheelEvent) Init() DOMWheelEvent {
	rv := objc.Send[DOMWheelEvent](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMWheelEvent) Autorelease() DOMWheelEvent {
	rv := objc.Send[DOMWheelEvent](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMWheelEvent creates a new DOMWheelEvent instance.
func NewDOMWheelEvent() DOMWheelEvent {
	class := getDOMWheelEventClass()
	rv := objc.Send[DOMWheelEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMWheelEvent/isHorizontal
func (d DOMWheelEvent) IsHorizontal() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("isHorizontal"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMWheelEvent/wheelDelta
func (d DOMWheelEvent) WheelDelta() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("wheelDelta"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMWheelEvent/wheelDeltaX
func (d DOMWheelEvent) WheelDeltaX() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("wheelDeltaX"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMWheelEvent/wheelDeltaY
func (d DOMWheelEvent) WheelDeltaY() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("wheelDeltaY"))
	return rv
}
