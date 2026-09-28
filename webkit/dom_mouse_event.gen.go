// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMMouseEvent] class.
var (
	_DOMMouseEventClass     DOMMouseEventClass
	_DOMMouseEventClassOnce sync.Once
)

func getDOMMouseEventClass() DOMMouseEventClass {
	_DOMMouseEventClassOnce.Do(func() {
		_DOMMouseEventClass = DOMMouseEventClass{class: objc.GetClass("DOMMouseEvent")}
	})
	return _DOMMouseEventClass
}

// GetDOMMouseEventClass returns the class object for DOMMouseEvent.
func GetDOMMouseEventClass() DOMMouseEventClass {
	return getDOMMouseEventClass()
}

type DOMMouseEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMMouseEventClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMMouseEventClass) Alloc() DOMMouseEvent {
	rv := objc.Send[DOMMouseEvent](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMMouseEvent.AltKey]
//   - [DOMMouseEvent.Button]
//   - [DOMMouseEvent.ClientX]
//   - [DOMMouseEvent.ClientY]
//   - [DOMMouseEvent.CtrlKey]
//   - [DOMMouseEvent.FromElement]
//   - [DOMMouseEvent.MetaKey]
//   - [DOMMouseEvent.OffsetX]
//   - [DOMMouseEvent.OffsetY]
//   - [DOMMouseEvent.RelatedTarget]
//   - [DOMMouseEvent.ScreenX]
//   - [DOMMouseEvent.ScreenY]
//   - [DOMMouseEvent.ShiftKey]
//   - [DOMMouseEvent.ToElement]
//   - [DOMMouseEvent.X]
//   - [DOMMouseEvent.Y]
//
// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent
type DOMMouseEvent struct {
	DOMUIEvent
}

// DOMMouseEventFromID constructs a [DOMMouseEvent] from an objc.ID.
func DOMMouseEventFromID(id objc.ID) DOMMouseEvent {
	return DOMMouseEvent{DOMUIEvent: DOMUIEventFromID(id)}
}

// NOTE: DOMMouseEvent adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMMouseEvent] class.
//
// # Instance Properties
//
//   - [IDOMMouseEvent.AltKey]
//   - [IDOMMouseEvent.Button]
//   - [IDOMMouseEvent.ClientX]
//   - [IDOMMouseEvent.ClientY]
//   - [IDOMMouseEvent.CtrlKey]
//   - [IDOMMouseEvent.FromElement]
//   - [IDOMMouseEvent.MetaKey]
//   - [IDOMMouseEvent.OffsetX]
//   - [IDOMMouseEvent.OffsetY]
//   - [IDOMMouseEvent.RelatedTarget]
//   - [IDOMMouseEvent.ScreenX]
//   - [IDOMMouseEvent.ScreenY]
//   - [IDOMMouseEvent.ShiftKey]
//   - [IDOMMouseEvent.ToElement]
//   - [IDOMMouseEvent.X]
//   - [IDOMMouseEvent.Y]
//
// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent
type IDOMMouseEvent interface {
	IDOMUIEvent

	// Topic: Instance Properties

	AltKey() bool
	Button() int16
	ClientX() int32
	ClientY() int32
	CtrlKey() bool
	FromElement() IDOMNode
	MetaKey() bool
	OffsetX() int32
	OffsetY() int32
	RelatedTarget() DOMEventTarget
	ScreenX() int32
	ScreenY() int32
	ShiftKey() bool
	ToElement() IDOMNode
	X() int32
	Y() int32
}

// Init initializes the instance.
func (d DOMMouseEvent) Init() DOMMouseEvent {
	rv := objc.Send[DOMMouseEvent](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMMouseEvent) Autorelease() DOMMouseEvent {
	rv := objc.Send[DOMMouseEvent](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMMouseEvent creates a new DOMMouseEvent instance.
func NewDOMMouseEvent() DOMMouseEvent {
	class := getDOMMouseEventClass()
	rv := objc.Send[DOMMouseEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/altKey
func (d DOMMouseEvent) AltKey() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("altKey"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/button
func (d DOMMouseEvent) Button() int16 {
	rv := objc.Send[int16](d.ID, objc.Sel("button"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/clientX
func (d DOMMouseEvent) ClientX() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("clientX"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/clientY
func (d DOMMouseEvent) ClientY() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("clientY"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/ctrlKey
func (d DOMMouseEvent) CtrlKey() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("ctrlKey"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/fromElement
func (d DOMMouseEvent) FromElement() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("fromElement"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/metaKey
func (d DOMMouseEvent) MetaKey() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("metaKey"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/offsetX
func (d DOMMouseEvent) OffsetX() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("offsetX"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/offsetY
func (d DOMMouseEvent) OffsetY() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("offsetY"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/relatedTarget
func (d DOMMouseEvent) RelatedTarget() DOMEventTarget {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("relatedTarget"))
	return DOMEventTargetObjectFromID(rv)
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/screenX
func (d DOMMouseEvent) ScreenX() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("screenX"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/screenY
func (d DOMMouseEvent) ScreenY() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("screenY"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/shiftKey
func (d DOMMouseEvent) ShiftKey() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("shiftKey"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/toElement
func (d DOMMouseEvent) ToElement() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("toElement"))
	return DOMNodeFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/x
func (d DOMMouseEvent) X() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("x"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMouseEvent/y
func (d DOMMouseEvent) Y() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("y"))
	return rv
}
