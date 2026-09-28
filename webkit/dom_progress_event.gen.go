// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMProgressEvent] class.
var (
	_DOMProgressEventClass     DOMProgressEventClass
	_DOMProgressEventClassOnce sync.Once
)

func getDOMProgressEventClass() DOMProgressEventClass {
	_DOMProgressEventClassOnce.Do(func() {
		_DOMProgressEventClass = DOMProgressEventClass{class: objc.GetClass("DOMProgressEvent")}
	})
	return _DOMProgressEventClass
}

// GetDOMProgressEventClass returns the class object for DOMProgressEvent.
func GetDOMProgressEventClass() DOMProgressEventClass {
	return getDOMProgressEventClass()
}

type DOMProgressEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMProgressEventClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMProgressEventClass) Alloc() DOMProgressEvent {
	rv := objc.Send[DOMProgressEvent](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMProgressEvent.LengthComputable]
//   - [DOMProgressEvent.Loaded]
//   - [DOMProgressEvent.Total]
//
// See: https://developer.apple.com/documentation/WebKit/DOMProgressEvent
type DOMProgressEvent struct {
	DOMEvent
}

// DOMProgressEventFromID constructs a [DOMProgressEvent] from an objc.ID.
func DOMProgressEventFromID(id objc.ID) DOMProgressEvent {
	return DOMProgressEvent{DOMEvent: DOMEventFromID(id)}
}

// NOTE: DOMProgressEvent adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMProgressEvent] class.
//
// # Instance Properties
//
//   - [IDOMProgressEvent.LengthComputable]
//   - [IDOMProgressEvent.Loaded]
//   - [IDOMProgressEvent.Total]
//
// See: https://developer.apple.com/documentation/WebKit/DOMProgressEvent
type IDOMProgressEvent interface {
	IDOMEvent

	// Topic: Instance Properties

	LengthComputable() bool
	Loaded() uint64
	Total() uint64
}

// Init initializes the instance.
func (d DOMProgressEvent) Init() DOMProgressEvent {
	rv := objc.Send[DOMProgressEvent](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMProgressEvent) Autorelease() DOMProgressEvent {
	rv := objc.Send[DOMProgressEvent](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMProgressEvent creates a new DOMProgressEvent instance.
func NewDOMProgressEvent() DOMProgressEvent {
	class := getDOMProgressEventClass()
	rv := objc.Send[DOMProgressEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMProgressEvent/lengthComputable
func (d DOMProgressEvent) LengthComputable() bool {
	rv := objc.Send[bool](d.ID, objc.Sel("lengthComputable"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMProgressEvent/loaded
func (d DOMProgressEvent) Loaded() uint64 {
	rv := objc.Send[uint64](d.ID, objc.Sel("loaded"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMProgressEvent/total
func (d DOMProgressEvent) Total() uint64 {
	rv := objc.Send[uint64](d.ID, objc.Sel("total"))
	return rv
}
