// Code generated from Apple documentation for appleneuralengine. DO NOT EDIT.

package appleneuralengine

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ANESharedWaitEvent] class.
var (
	_ANESharedWaitEventClass     ANESharedWaitEventClass
	_ANESharedWaitEventClassOnce sync.Once
)

func getANESharedWaitEventClass() ANESharedWaitEventClass {
	_ANESharedWaitEventClassOnce.Do(func() {
		_ANESharedWaitEventClass = ANESharedWaitEventClass{class: objc.GetClass("_ANESharedWaitEvent")}
	})
	return _ANESharedWaitEventClass
}

// GetANESharedWaitEventClass returns the class object for _ANESharedWaitEvent.
func GetANESharedWaitEventClass() ANESharedWaitEventClass {
	return getANESharedWaitEventClass()
}

type ANESharedWaitEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac ANESharedWaitEventClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac ANESharedWaitEventClass) Alloc() ANESharedWaitEvent {
	rv := objc.SendIfResponds[ANESharedWaitEvent](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ANESharedWaitEvent.EventType]
//   - [ANESharedWaitEvent.SharedEvent]
//   - [ANESharedWaitEvent.Value]
//   - [ANESharedWaitEvent.SetValue]
//   - [ANESharedWaitEvent.InitWithValueSharedEventEventType]
type ANESharedWaitEvent struct {
	objectivec.Object
}

// ANESharedWaitEventFromID constructs a [ANESharedWaitEvent] from an objc.ID.
func ANESharedWaitEventFromID(id objc.ID) ANESharedWaitEvent {
	return ANESharedWaitEvent{objectivec.Object{ID: id}}
}

// Ensure ANESharedWaitEvent implements IANESharedWaitEvent.
var _ IANESharedWaitEvent = ANESharedWaitEvent{}

// An interface definition for the [ANESharedWaitEvent] class.
//
// # Methods
//
//   - [IANESharedWaitEvent.EventType]
//   - [IANESharedWaitEvent.SharedEvent]
//   - [IANESharedWaitEvent.Value]
//   - [IANESharedWaitEvent.SetValue]
//   - [IANESharedWaitEvent.InitWithValueSharedEventEventType]
type IANESharedWaitEvent interface {
	objectivec.IObject

	// Topic: Methods

	EventType() uint64
	SharedEvent() objectivec.IObject
	Value() uint64
	SetValue(value uint64)
	InitWithValueSharedEventEventType(value uint64, event objectivec.IObject, type_ uint64) ANESharedWaitEvent
}

// Init initializes the instance.
func (a ANESharedWaitEvent) Init() ANESharedWaitEvent {
	rv := objc.SendIfResponds[ANESharedWaitEvent](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a ANESharedWaitEvent) Autorelease() ANESharedWaitEvent {
	rv := objc.SendIfResponds[ANESharedWaitEvent](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewANESharedWaitEvent creates a new ANESharedWaitEvent instance.
func NewANESharedWaitEvent() ANESharedWaitEvent {
	class := getANESharedWaitEventClass()
	rv := objc.SendIfResponds[ANESharedWaitEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewANESharedWaitEventWithValueSharedEventEventType(value uint64, event objectivec.IObject, type_ uint64) ANESharedWaitEvent {
	instance := getANESharedWaitEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithValue:sharedEvent:eventType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ANESharedWaitEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithValue:sharedEvent:eventType:"), value, event, type_)
	return ANESharedWaitEventFromID(rv)
}

func (a ANESharedWaitEvent) InitWithValueSharedEventEventType(value uint64, event objectivec.IObject, type_ uint64) ANESharedWaitEvent {
	rv := objc.SendIfResponds[ANESharedWaitEvent](a.ID, objc.Sel("initWithValue:sharedEvent:eventType:"), value, event, type_)
	return rv
}

func (_ANESharedWaitEventClass ANESharedWaitEventClass) WaitEventWithValueSharedEvent(value uint64, event objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANESharedWaitEventClass.class), objc.Sel("waitEventWithValue:sharedEvent:"), value, event)
	return objectivec.Object{ID: rv}
}
func (_ANESharedWaitEventClass ANESharedWaitEventClass) WaitEventWithValueSharedEventEventType(value uint64, event objectivec.IObject, type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANESharedWaitEventClass.class), objc.Sel("waitEventWithValue:sharedEvent:eventType:"), value, event, type_)
	return objectivec.Object{ID: rv}
}

func (a ANESharedWaitEvent) EventType() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("eventType"))
	return rv
}
func (a ANESharedWaitEvent) SharedEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("sharedEvent"))
	return objectivec.Object{ID: rv}
}
func (a ANESharedWaitEvent) Value() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("value"))
	return rv
}
func (a ANESharedWaitEvent) SetValue(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setValue:"), value)
}
