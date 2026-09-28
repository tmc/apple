// Code generated from Apple documentation for WebKit. DO NOT EDIT.

package webkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [DOMMutationEvent] class.
var (
	_DOMMutationEventClass     DOMMutationEventClass
	_DOMMutationEventClassOnce sync.Once
)

func getDOMMutationEventClass() DOMMutationEventClass {
	_DOMMutationEventClassOnce.Do(func() {
		_DOMMutationEventClass = DOMMutationEventClass{class: objc.GetClass("DOMMutationEvent")}
	})
	return _DOMMutationEventClass
}

// GetDOMMutationEventClass returns the class object for DOMMutationEvent.
func GetDOMMutationEventClass() DOMMutationEventClass {
	return getDOMMutationEventClass()
}

type DOMMutationEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DOMMutationEventClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DOMMutationEventClass) Alloc() DOMMutationEvent {
	rv := objc.Send[DOMMutationEvent](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [DOMMutationEvent.AttrChange]
//   - [DOMMutationEvent.AttrName]
//   - [DOMMutationEvent.NewValue]
//   - [DOMMutationEvent.PrevValue]
//   - [DOMMutationEvent.RelatedNode]
//
// See: https://developer.apple.com/documentation/WebKit/DOMMutationEvent
type DOMMutationEvent struct {
	DOMEvent
}

// DOMMutationEventFromID constructs a [DOMMutationEvent] from an objc.ID.
func DOMMutationEventFromID(id objc.ID) DOMMutationEvent {
	return DOMMutationEvent{DOMEvent: DOMEventFromID(id)}
}

// NOTE: DOMMutationEvent adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [DOMMutationEvent] class.
//
// # Instance Properties
//
//   - [IDOMMutationEvent.AttrChange]
//   - [IDOMMutationEvent.AttrName]
//   - [IDOMMutationEvent.NewValue]
//   - [IDOMMutationEvent.PrevValue]
//   - [IDOMMutationEvent.RelatedNode]
//
// See: https://developer.apple.com/documentation/WebKit/DOMMutationEvent
type IDOMMutationEvent interface {
	IDOMEvent

	// Topic: Instance Properties

	AttrChange() uint16
	AttrName() string
	NewValue() string
	PrevValue() string
	RelatedNode() IDOMNode
}

// Init initializes the instance.
func (d DOMMutationEvent) Init() DOMMutationEvent {
	rv := objc.Send[DOMMutationEvent](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DOMMutationEvent) Autorelease() DOMMutationEvent {
	rv := objc.Send[DOMMutationEvent](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDOMMutationEvent creates a new DOMMutationEvent instance.
func NewDOMMutationEvent() DOMMutationEvent {
	class := getDOMMutationEventClass()
	rv := objc.Send[DOMMutationEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMutationEvent/attrChange
func (d DOMMutationEvent) AttrChange() uint16 {
	rv := objc.Send[uint16](d.ID, objc.Sel("attrChange"))
	return rv
}

// See: https://developer.apple.com/documentation/WebKit/DOMMutationEvent/attrName
func (d DOMMutationEvent) AttrName() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("attrName"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMMutationEvent/newValue
func (d DOMMutationEvent) NewValue() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("newValue"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMMutationEvent/prevValue
func (d DOMMutationEvent) PrevValue() string {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("prevValue"))
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/WebKit/DOMMutationEvent/relatedNode
func (d DOMMutationEvent) RelatedNode() IDOMNode {
	rv := objc.Send[objc.ID](d.ID, objc.Sel("relatedNode"))
	return DOMNodeFromID(objc.ID(rv))
}
