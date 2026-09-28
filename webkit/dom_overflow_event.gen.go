// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMOverflowEvent] class.
var (
	_DOMOverflowEventClass     DOMOverflowEventClass
	_DOMOverflowEventClassOnce sync.Once
)

func getDOMOverflowEventClass() DOMOverflowEventClass {
	_DOMOverflowEventClassOnce.Do(func() {
		_DOMOverflowEventClass = DOMOverflowEventClass{class: objc.GetClass("DOMOverflowEvent")}
	})
	return _DOMOverflowEventClass
}

// GetDOMOverflowEventClass returns the class object for DOMOverflowEvent.
func GetDOMOverflowEventClass() DOMOverflowEventClass {
	return getDOMOverflowEventClass()
}

type DOMOverflowEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMOverflowEventClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMOverflowEventClass) Alloc() DOMOverflowEvent {
	rv := objc.Send[DOMOverflowEvent](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMOverflowEvent.HorizontalOverflow]
//   - [DOMOverflowEvent.Orient]
//   - [DOMOverflowEvent.VerticalOverflow]
//
// See: https://developer.apple.com/documentation/WebKit/DOMOverflowEvent
type DOMOverflowEvent struct {
	DOMEvent
}

// DOMOverflowEventFromID constructs a [DOMOverflowEvent] from an objc.ID.
func DOMOverflowEventFromID(id objc.ID) DOMOverflowEvent {
	return DOMOverflowEvent{DOMEvent: DOMEventFromID(id)}
}

// NOTE: DOMOverflowEvent adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMOverflowEvent] class.
//
// # Instance Properties
//
//   - [IDOMOverflowEvent.HorizontalOverflow]
//   - [IDOMOverflowEvent.Orient]
//   - [IDOMOverflowEvent.VerticalOverflow]
//
// See: https://developer.apple.com/documentation/WebKit/DOMOverflowEvent
type IDOMOverflowEvent interface {
	IDOMEvent

	// Topic: Instance Properties

	HorizontalOverflow() bool
	Orient() uint16
	VerticalOverflow() bool
}

// Init initializes the instance.
func (d DOMOverflowEvent) Init() DOMOverflowEvent {
	rv := objc.Send[DOMOverflowEvent](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMOverflowEvent) Autorelease() DOMOverflowEvent {
	rv := objc.Send[DOMOverflowEvent](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMOverflowEvent creates a new DOMOverflowEvent instance.
func NewDOMOverflowEvent() DOMOverflowEvent {
	class := getDOMOverflowEventClass()
	rv := objc.Send[DOMOverflowEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMOverflowEvent/horizontalOverflow
func (d DOMOverflowEvent) HorizontalOverflow() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("horizontalOverflow"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMOverflowEvent/orient
func (d DOMOverflowEvent) Orient() uint16 {
	rv := objc.Send[uint16](d.ID, objc.Sel("orient"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMOverflowEvent/verticalOverflow
func (d DOMOverflowEvent) VerticalOverflow() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("verticalOverflow"))
	return rv
}
