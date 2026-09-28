// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMEvent] class.
var (
	_DOMEventClass     DOMEventClass
	_DOMEventClassOnce sync.Once
)

func getDOMEventClass() DOMEventClass {
	_DOMEventClassOnce.Do(func() {
		_DOMEventClass = DOMEventClass{class: objc.GetClass("DOMEvent")}
	})
	return _DOMEventClass
}

// GetDOMEventClass returns the class object for DOMEvent.
func GetDOMEventClass() DOMEventClass {
	return getDOMEventClass()
}

type DOMEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMEventClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMEventClass) Alloc() DOMEvent {
	rv := objc.Send[DOMEvent](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMEvent.Bubbles]
//   - [DOMEvent.CancelBubble]
//   - [DOMEvent.SetCancelBubble]
//   - [DOMEvent.Cancelable]
//   - [DOMEvent.CurrentTarget]
//   - [DOMEvent.EventPhase]
//   - [DOMEvent.ReturnValue]
//   - [DOMEvent.SetReturnValue]
//   - [DOMEvent.SrcElement]
//   - [DOMEvent.Target]
//   - [DOMEvent.TimeStamp]
//   - [DOMEvent.Type]
//
// See: https://developer.apple.com/documentation/WebKit/DOMEvent
type DOMEvent struct {
	DOMObject
}

// DOMEventFromID constructs a [DOMEvent] from an objc.ID.
func DOMEventFromID(id objc.ID) DOMEvent {
	return DOMEvent{DOMObject: DOMObjectFromID(id)}
}

// NOTE: DOMEvent adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMEvent] class.
//
// # Instance Properties
//
//   - [IDOMEvent.Bubbles]
//   - [IDOMEvent.CancelBubble]
//   - [IDOMEvent.SetCancelBubble]
//   - [IDOMEvent.Cancelable]
//   - [IDOMEvent.CurrentTarget]
//   - [IDOMEvent.EventPhase]
//   - [IDOMEvent.ReturnValue]
//   - [IDOMEvent.SetReturnValue]
//   - [IDOMEvent.SrcElement]
//   - [IDOMEvent.Target]
//   - [IDOMEvent.TimeStamp]
//   - [IDOMEvent.Type]
//
// See: https://developer.apple.com/documentation/WebKit/DOMEvent
type IDOMEvent interface {
	IDOMObject

	// Topic: Instance Properties

	Bubbles() bool
	CancelBubble() bool
	SetCancelBubble(value bool)
	Cancelable() bool
	CurrentTarget() DOMEventTarget
	EventPhase() uint16
	ReturnValue() bool
	SetReturnValue(value bool)
	SrcElement() DOMEventTarget
	Target() DOMEventTarget
	TimeStamp() DOMTimeStamp
	Type() string
}

// Init initializes the instance.
func (d DOMEvent) Init() DOMEvent {
	rv := objc.Send[DOMEvent](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMEvent) Autorelease() DOMEvent {
	rv := objc.Send[DOMEvent](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMEvent creates a new DOMEvent instance.
func NewDOMEvent() DOMEvent {
	class := getDOMEventClass()
	rv := objc.Send[DOMEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMEvent/bubbles
func (d DOMEvent) Bubbles() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("bubbles"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMEvent/cancelBubble
func (d DOMEvent) CancelBubble() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("cancelBubble"))
	return rv
}
func (d DOMEvent) SetCancelBubble(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setCancelBubble:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMEvent/cancelable
func (d DOMEvent) Cancelable() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("cancelable"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMEvent/currentTarget
func (d DOMEvent) CurrentTarget() DOMEventTarget {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("currentTarget"))
	return DOMEventTargetObjectFromID(rv)
}

// See: https://developer.apple.com/documentation/WebKit/DOMEvent/eventPhase
func (d DOMEvent) EventPhase() uint16 {
	rv := objc.Send[uint16](d.ID, objc.Sel("eventPhase"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMEvent/returnValue
func (d DOMEvent) ReturnValue() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("returnValue"))
	return rv
}
func (d DOMEvent) SetReturnValue(value bool) {
	objc.Send[struct{}](d.ID, objc.Sel("setReturnValue:"), value)
}

// See: https://developer.apple.com/documentation/WebKit/DOMEvent/srcElement
func (d DOMEvent) SrcElement() DOMEventTarget {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("srcElement"))
	return DOMEventTargetObjectFromID(rv)
}

// See: https://developer.apple.com/documentation/WebKit/DOMEvent/target
func (d DOMEvent) Target() DOMEventTarget {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("target"))
	return DOMEventTargetObjectFromID(rv)
}

// See: https://developer.apple.com/documentation/WebKit/DOMEvent/timeStamp
func (d DOMEvent) TimeStamp() DOMTimeStamp {
	rv := objc.Send[DOMTimeStamp](d.ID, objc.Sel("timeStamp"))
	return DOMTimeStamp(rv)
}

// See: https://developer.apple.com/documentation/WebKit/DOMEvent/type
func (d DOMEvent) Type() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
