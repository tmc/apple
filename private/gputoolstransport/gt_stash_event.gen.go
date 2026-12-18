// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTStashEvent] class.
var (
	_GTStashEventClass     GTStashEventClass
	_GTStashEventClassOnce sync.Once
)

func getGTStashEventClass() GTStashEventClass {
	_GTStashEventClassOnce.Do(func() {
		_GTStashEventClass = GTStashEventClass{class: objc.GetClass("GTStashEvent")}
	})
	return _GTStashEventClass
}

// GetGTStashEventClass returns the class object for GTStashEvent.
func GetGTStashEventClass() GTStashEventClass {
	return getGTStashEventClass()
}

type GTStashEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTStashEventClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTStashEventClass) Alloc() GTStashEvent {
	rv := objc.SendIfResponds[GTStashEvent](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTStashEvent.EncodeWithCoder]
//   - [GTStashEvent.EventType]
//   - [GTStashEvent.SetEventType]
//   - [GTStashEvent.Item]
//   - [GTStashEvent.SetItem]
//   - [GTStashEvent.InitWithCoder]
type GTStashEvent struct {
	objectivec.Object
}

// GTStashEventFromID constructs a [GTStashEvent] from an objc.ID.
func GTStashEventFromID(id objc.ID) GTStashEvent {
	return GTStashEvent{objectivec.Object{ID: id}}
}

// Ensure GTStashEvent implements IGTStashEvent.
var _ IGTStashEvent = GTStashEvent{}

// An interface definition for the [GTStashEvent] class.
//
// # Methods
//
//   - [IGTStashEvent.EncodeWithCoder]
//   - [IGTStashEvent.EventType]
//   - [IGTStashEvent.SetEventType]
//   - [IGTStashEvent.Item]
//   - [IGTStashEvent.SetItem]
//   - [IGTStashEvent.InitWithCoder]
type IGTStashEvent interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	EventType() int64
	SetEventType(value int64)
	Item() IGTStashItem
	SetItem(value IGTStashItem)
	InitWithCoder(coder foundation.INSCoder) GTStashEvent
}

// Init initializes the instance.
func (g GTStashEvent) Init() GTStashEvent {
	rv := objc.SendIfResponds[GTStashEvent](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTStashEvent) Autorelease() GTStashEvent {
	rv := objc.SendIfResponds[GTStashEvent](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTStashEvent creates a new GTStashEvent instance.
func NewGTStashEvent() GTStashEvent {
	class := getGTStashEventClass()
	rv := objc.SendIfResponds[GTStashEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTStashEventWithCoder(coder objectivec.IObject) GTStashEvent {
	instance := getGTStashEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTStashEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTStashEventFromID(rv)
}

func (g GTStashEvent) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTStashEvent) InitWithCoder(coder foundation.INSCoder) GTStashEvent {
	rv := objc.SendIfResponds[GTStashEvent](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTStashEventClass GTStashEventClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTStashEventClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTStashEventClass GTStashEventClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTStashEventClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTStashEvent) EventType() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("eventType"))
	return rv
}
func (g GTStashEvent) SetEventType(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEventType:"), value)
}
func (g GTStashEvent) Item() IGTStashItem {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("item"))
	return GTStashItemFromID(objc.ID(rv))
}
func (g GTStashEvent) SetItem(value IGTStashItem) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setItem:"), value)
}
