// Code generated from Apple documentation for appleneuralengine. DO NOT EDIT.

package appleneuralengine

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ANESharedSignalEvent] class.
var (
	_ANESharedSignalEventClass     ANESharedSignalEventClass
	_ANESharedSignalEventClassOnce sync.Once
)

func getANESharedSignalEventClass() ANESharedSignalEventClass {
	_ANESharedSignalEventClassOnce.Do(func() {
		_ANESharedSignalEventClass = ANESharedSignalEventClass{class: objc.GetClass("_ANESharedSignalEvent")}
	})
	return _ANESharedSignalEventClass
}

// GetANESharedSignalEventClass returns the class object for _ANESharedSignalEvent.
func GetANESharedSignalEventClass() ANESharedSignalEventClass {
	return getANESharedSignalEventClass()
}

type ANESharedSignalEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac ANESharedSignalEventClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac ANESharedSignalEventClass) Alloc() ANESharedSignalEvent {
	rv := objc.SendIfResponds[ANESharedSignalEvent](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ANESharedSignalEvent.AgentMask]
//   - [ANESharedSignalEvent.SetAgentMask]
//   - [ANESharedSignalEvent.EncodeWithCoder]
//   - [ANESharedSignalEvent.EventType]
//   - [ANESharedSignalEvent.SharedEvent]
//   - [ANESharedSignalEvent.SymbolIndex]
//   - [ANESharedSignalEvent.Value]
//   - [ANESharedSignalEvent.SetValue]
//   - [ANESharedSignalEvent.WaitEvent]
//   - [ANESharedSignalEvent.InitWithCoder]
//   - [ANESharedSignalEvent.InitWithValueSymbolIndexEventTypeSharedEventAgentMask]
type ANESharedSignalEvent struct {
	objectivec.Object
}

// ANESharedSignalEventFromID constructs a [ANESharedSignalEvent] from an objc.ID.
func ANESharedSignalEventFromID(id objc.ID) ANESharedSignalEvent {
	return ANESharedSignalEvent{objectivec.Object{ID: id}}
}

// Ensure ANESharedSignalEvent implements IANESharedSignalEvent.
var _ IANESharedSignalEvent = ANESharedSignalEvent{}

// An interface definition for the [ANESharedSignalEvent] class.
//
// # Methods
//
//   - [IANESharedSignalEvent.AgentMask]
//   - [IANESharedSignalEvent.SetAgentMask]
//   - [IANESharedSignalEvent.EncodeWithCoder]
//   - [IANESharedSignalEvent.EventType]
//   - [IANESharedSignalEvent.SharedEvent]
//   - [IANESharedSignalEvent.SymbolIndex]
//   - [IANESharedSignalEvent.Value]
//   - [IANESharedSignalEvent.SetValue]
//   - [IANESharedSignalEvent.WaitEvent]
//   - [IANESharedSignalEvent.InitWithCoder]
//   - [IANESharedSignalEvent.InitWithValueSymbolIndexEventTypeSharedEventAgentMask]
type IANESharedSignalEvent interface {
	objectivec.IObject

	// Topic: Methods

	AgentMask() uint64
	SetAgentMask(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	EventType() int64
	SharedEvent() objectivec.IObject
	SymbolIndex() uint32
	Value() uint64
	SetValue(value uint64)
	WaitEvent() objectivec.IObject
	InitWithCoder(coder foundation.INSCoder) ANESharedSignalEvent
	InitWithValueSymbolIndexEventTypeSharedEventAgentMask(value uint64, index uint32, type_ int64, event objectivec.IObject, mask uint64) ANESharedSignalEvent
}

// Init initializes the instance.
func (a ANESharedSignalEvent) Init() ANESharedSignalEvent {
	rv := objc.SendIfResponds[ANESharedSignalEvent](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a ANESharedSignalEvent) Autorelease() ANESharedSignalEvent {
	rv := objc.SendIfResponds[ANESharedSignalEvent](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewANESharedSignalEvent creates a new ANESharedSignalEvent instance.
func NewANESharedSignalEvent() ANESharedSignalEvent {
	class := getANESharedSignalEventClass()
	rv := objc.SendIfResponds[ANESharedSignalEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewANESharedSignalEventWithCoder(coder objectivec.IObject) ANESharedSignalEvent {
	instance := getANESharedSignalEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ANESharedSignalEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return ANESharedSignalEventFromID(rv)
}

func NewANESharedSignalEventWithValueSymbolIndexEventTypeSharedEventAgentMask(value uint64, index uint32, type_ int64, event objectivec.IObject, mask uint64) ANESharedSignalEvent {
	instance := getANESharedSignalEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithValue:symbolIndex:eventType:sharedEvent:agentMask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ANESharedSignalEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithValue:symbolIndex:eventType:sharedEvent:agentMask:"), value, index, type_, event, mask)
	return ANESharedSignalEventFromID(rv)
}

func (a ANESharedSignalEvent) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (a ANESharedSignalEvent) WaitEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("waitEvent"))
	return objectivec.Object{ID: rv}
}
func (a ANESharedSignalEvent) InitWithCoder(coder foundation.INSCoder) ANESharedSignalEvent {
	rv := objc.SendIfResponds[ANESharedSignalEvent](a.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (a ANESharedSignalEvent) InitWithValueSymbolIndexEventTypeSharedEventAgentMask(value uint64, index uint32, type_ int64, event objectivec.IObject, mask uint64) ANESharedSignalEvent {
	rv := objc.SendIfResponds[ANESharedSignalEvent](a.ID, objc.Sel("initWithValue:symbolIndex:eventType:sharedEvent:agentMask:"), value, index, type_, event, mask)
	return rv
}

func (_ANESharedSignalEventClass ANESharedSignalEventClass) SignalEventWithValueSymbolIndexEventTypeSharedEvent(value uint64, index uint32, type_ int64, event objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANESharedSignalEventClass.class), objc.Sel("signalEventWithValue:symbolIndex:eventType:sharedEvent:"), value, index, type_, event)
	return objectivec.Object{ID: rv}
}
func (_ANESharedSignalEventClass ANESharedSignalEventClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_ANESharedSignalEventClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (a ANESharedSignalEvent) AgentMask() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("agentMask"))
	return rv
}
func (a ANESharedSignalEvent) SetAgentMask(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setAgentMask:"), value)
}
func (a ANESharedSignalEvent) EventType() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("eventType"))
	return rv
}
func (a ANESharedSignalEvent) SharedEvent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("sharedEvent"))
	return objectivec.Object{ID: rv}
}
func (a ANESharedSignalEvent) SymbolIndex() uint32 {
	rv := objc.SendIfResponds[uint32](a.ID, objc.Sel("symbolIndex"))
	return rv
}
func (a ANESharedSignalEvent) Value() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("value"))
	return rv
}
func (a ANESharedSignalEvent) SetValue(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setValue:"), value)
}
