// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMUIEvent] class.
var (
	_DOMUIEventClass     DOMUIEventClass
	_DOMUIEventClassOnce sync.Once
)

func getDOMUIEventClass() DOMUIEventClass {
	_DOMUIEventClassOnce.Do(func() {
		_DOMUIEventClass = DOMUIEventClass{class: objc.GetClass("DOMUIEvent")}
	})
	return _DOMUIEventClass
}

// GetDOMUIEventClass returns the class object for DOMUIEvent.
func GetDOMUIEventClass() DOMUIEventClass {
	return getDOMUIEventClass()
}

type DOMUIEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMUIEventClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMUIEventClass) Alloc() DOMUIEvent {
	rv := objc.Send[DOMUIEvent](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMUIEvent.CharCode]
//   - [DOMUIEvent.Detail]
//   - [DOMUIEvent.KeyCode]
//   - [DOMUIEvent.PageX]
//   - [DOMUIEvent.PageY]
//   - [DOMUIEvent.View]
//   - [DOMUIEvent.Which]
//
// See: https://developer.apple.com/documentation/WebKit/DOMUIEvent
type DOMUIEvent struct {
	DOMEvent
}

// DOMUIEventFromID constructs a [DOMUIEvent] from an objc.ID.
func DOMUIEventFromID(id objc.ID) DOMUIEvent {
	return DOMUIEvent{DOMEvent: DOMEventFromID(id)}
}

// NOTE: DOMUIEvent adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMUIEvent] class.
//
// # Instance Properties
//
//   - [IDOMUIEvent.CharCode]
//   - [IDOMUIEvent.Detail]
//   - [IDOMUIEvent.KeyCode]
//   - [IDOMUIEvent.PageX]
//   - [IDOMUIEvent.PageY]
//   - [IDOMUIEvent.View]
//   - [IDOMUIEvent.Which]
//
// See: https://developer.apple.com/documentation/WebKit/DOMUIEvent
type IDOMUIEvent interface {
	IDOMEvent

	// Topic: Instance Properties

	CharCode() int32
	Detail() int32
	KeyCode() int32
	PageX() int32
	PageY() int32
	View() IDOMAbstractView
	Which() int32

	LayerX() int32
	LayerY() int32
}

// Init initializes the instance.
func (d DOMUIEvent) Init() DOMUIEvent {
	rv := objc.Send[DOMUIEvent](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMUIEvent) Autorelease() DOMUIEvent {
	rv := objc.Send[DOMUIEvent](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMUIEvent creates a new DOMUIEvent instance.
func NewDOMUIEvent() DOMUIEvent {
	class := getDOMUIEventClass()
	rv := objc.Send[DOMUIEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMUIEvent/charCode
func (d DOMUIEvent) CharCode() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("charCode"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMUIEvent/detail
func (d DOMUIEvent) Detail() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("detail"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMUIEvent/keyCode
func (d DOMUIEvent) KeyCode() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("keyCode"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMUIEvent/pageX
func (d DOMUIEvent) PageX() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("pageX"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMUIEvent/pageY
func (d DOMUIEvent) PageY() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("pageY"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMUIEvent/view
func (d DOMUIEvent) View() IDOMAbstractView {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("view"))
	return DOMAbstractViewFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/WebKit/DOMUIEvent/which
func (d DOMUIEvent) Which() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("which"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMUIEvent/layerX
func (d DOMUIEvent) LayerX() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("layerX"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMUIEvent/layerY
func (d DOMUIEvent) LayerY() int32 {
	rv := objc.Send[int32](d.ID, objc.Sel("layerY"))
	return rv
}
