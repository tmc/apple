// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMKeyboardEvent] class.
var (
	_DOMKeyboardEventClass     DOMKeyboardEventClass
	_DOMKeyboardEventClassOnce sync.Once
)

func getDOMKeyboardEventClass() DOMKeyboardEventClass {
	_DOMKeyboardEventClassOnce.Do(func() {
		_DOMKeyboardEventClass = DOMKeyboardEventClass{class: objc.GetClass("DOMKeyboardEvent")}
	})
	return _DOMKeyboardEventClass
}

// GetDOMKeyboardEventClass returns the class object for DOMKeyboardEvent.
func GetDOMKeyboardEventClass() DOMKeyboardEventClass {
	return getDOMKeyboardEventClass()
}

type DOMKeyboardEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMKeyboardEventClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMKeyboardEventClass) Alloc() DOMKeyboardEvent {
	rv := objc.Send[DOMKeyboardEvent](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMKeyboardEvent.AltGraphKey]
//   - [DOMKeyboardEvent.AltKey]
//   - [DOMKeyboardEvent.CtrlKey]
//   - [DOMKeyboardEvent.KeyIdentifier]
//   - [DOMKeyboardEvent.Location]
//   - [DOMKeyboardEvent.MetaKey]
//   - [DOMKeyboardEvent.ShiftKey]
//
// See: https://developer.apple.com/documentation/WebKit/DOMKeyboardEvent
type DOMKeyboardEvent struct {
	DOMUIEvent
}

// DOMKeyboardEventFromID constructs a [DOMKeyboardEvent] from an objc.ID.
func DOMKeyboardEventFromID(id objc.ID) DOMKeyboardEvent {
	return DOMKeyboardEvent{DOMUIEvent: DOMUIEventFromID(id)}
}

// NOTE: DOMKeyboardEvent adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMKeyboardEvent] class.
//
// # Instance Properties
//
//   - [IDOMKeyboardEvent.AltGraphKey]
//   - [IDOMKeyboardEvent.AltKey]
//   - [IDOMKeyboardEvent.CtrlKey]
//   - [IDOMKeyboardEvent.KeyIdentifier]
//   - [IDOMKeyboardEvent.Location]
//   - [IDOMKeyboardEvent.MetaKey]
//   - [IDOMKeyboardEvent.ShiftKey]
//
// See: https://developer.apple.com/documentation/WebKit/DOMKeyboardEvent
type IDOMKeyboardEvent interface {
	IDOMUIEvent

	// Topic: Instance Properties

	AltGraphKey() bool
	AltKey() bool
	CtrlKey() bool
	KeyIdentifier() string
	Location() uint32
	MetaKey() bool
	ShiftKey() bool

	KeyLocation() uint32
}

// Init initializes the instance.
func (d DOMKeyboardEvent) Init() DOMKeyboardEvent {
	rv := objc.Send[DOMKeyboardEvent](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMKeyboardEvent) Autorelease() DOMKeyboardEvent {
	rv := objc.Send[DOMKeyboardEvent](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMKeyboardEvent creates a new DOMKeyboardEvent instance.
func NewDOMKeyboardEvent() DOMKeyboardEvent {
	class := getDOMKeyboardEventClass()
	rv := objc.Send[DOMKeyboardEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMKeyboardEvent/altGraphKey
func (d DOMKeyboardEvent) AltGraphKey() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("altGraphKey"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMKeyboardEvent/altKey
func (d DOMKeyboardEvent) AltKey() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("altKey"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMKeyboardEvent/ctrlKey
func (d DOMKeyboardEvent) CtrlKey() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("ctrlKey"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMKeyboardEvent/keyIdentifier
func (d DOMKeyboardEvent) KeyIdentifier() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("keyIdentifier"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMKeyboardEvent/location
func (d DOMKeyboardEvent) Location() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("location"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMKeyboardEvent/metaKey
func (d DOMKeyboardEvent) MetaKey() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("metaKey"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMKeyboardEvent/shiftKey
func (d DOMKeyboardEvent) ShiftKey() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("shiftKey"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMKeyboardEvent/keyLocation
func (d DOMKeyboardEvent) KeyLocation() uint32 {
	rv := objc.Send[uint32](d.ID, objc.Sel("keyLocation"))
	return rv
}
