// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostInterval] class.
var (
	_SignpostIntervalClass     SignpostIntervalClass
	_SignpostIntervalClassOnce sync.Once
)

func getSignpostIntervalClass() SignpostIntervalClass {
	_SignpostIntervalClassOnce.Do(func() {
		_SignpostIntervalClass = SignpostIntervalClass{class: objc.GetClass("SignpostInterval")}
	})
	return _SignpostIntervalClass
}

// GetSignpostIntervalClass returns the class object for SignpostInterval.
func GetSignpostIntervalClass() SignpostIntervalClass {
	return getSignpostIntervalClass()
}

type SignpostIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostIntervalClass) Alloc() SignpostInterval {
	rv := objc.SendIfResponds[SignpostInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostInterval._eventDescriptions]
//   - [SignpostInterval._intervalTypeString]
//   - [SignpostInterval.BeginEvent]
//   - [SignpostInterval.SetBeginEvent]
//   - [SignpostInterval.EndEvent]
//   - [SignpostInterval.SetEndEvent]
//   - [SignpostInterval.IntersectsInterval]
//   - [SignpostInterval.IsSyntheticInterval]
//   - [SignpostInterval.InitWithBeginEventEndEvent]
type SignpostInterval struct {
	SignpostObject
}

// SignpostIntervalFromID constructs a [SignpostInterval] from an objc.ID.
func SignpostIntervalFromID(id objc.ID) SignpostInterval {
	return SignpostInterval{SignpostObject: SignpostObjectFromID(id)}
}

// Ensure SignpostInterval implements ISignpostInterval.
var _ ISignpostInterval = SignpostInterval{}

// An interface definition for the [SignpostInterval] class.
//
// # Methods
//
//   - [ISignpostInterval._eventDescriptions]
//   - [ISignpostInterval._intervalTypeString]
//   - [ISignpostInterval.BeginEvent]
//   - [ISignpostInterval.SetBeginEvent]
//   - [ISignpostInterval.EndEvent]
//   - [ISignpostInterval.SetEndEvent]
//   - [ISignpostInterval.IntersectsInterval]
//   - [ISignpostInterval.IsSyntheticInterval]
//   - [ISignpostInterval.InitWithBeginEventEndEvent]
type ISignpostInterval interface {
	ISignpostObject

	// Topic: Methods

	_eventDescriptions() objectivec.IObject
	_intervalTypeString() string
	BeginEvent() ISignpostEvent
	SetBeginEvent(value ISignpostEvent)
	EndEvent() ISignpostEvent
	SetEndEvent(value ISignpostEvent)
	IntersectsInterval(interval objectivec.IObject) bool
	IsSyntheticInterval() bool
	InitWithBeginEventEndEvent(event objectivec.IObject, event2 objectivec.IObject) SignpostInterval
}

// Init initializes the instance.
func (s SignpostInterval) Init() SignpostInterval {
	rv := objc.SendIfResponds[SignpostInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostInterval) Autorelease() SignpostInterval {
	rv := objc.SendIfResponds[SignpostInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostInterval creates a new SignpostInterval instance.
func NewSignpostInterval() SignpostInterval {
	class := getSignpostIntervalClass()
	rv := objc.SendIfResponds[SignpostInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostIntervalWithBeginEventEndEvent(event objectivec.IObject, event2 objectivec.IObject) SignpostInterval {
	instance := getSignpostIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBeginEvent:endEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBeginEvent:endEvent:"), event, event2)
	return SignpostIntervalFromID(rv)
}

func NewSignpostIntervalWithDictionary(dictionary objectivec.IObject) SignpostInterval {
	instance := getSignpostIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDictionary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return SignpostIntervalFromID(rv)
}

func NewSignpostIntervalWithSubsystemCategoryNameSignpostIdScopeTimebaseRatioAttributes(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, id uint64, scope uint64, ratio float64, attributes objectivec.IObject) SignpostInterval {
	instance := getSignpostIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:name:signpostId:scope:timebaseRatio:attributes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:name:signpostId:scope:timebaseRatio:attributes:"), subsystem, category, name, id, scope, ratio, attributes)
	return SignpostIntervalFromID(rv)
}

func NewSignpostIntervalWithSubsystemCategoryTimebaseRatio(subsystem objectivec.IObject, category objectivec.IObject, ratio float64) SignpostInterval {
	instance := getSignpostIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:"), subsystem, category, ratio)
	return SignpostIntervalFromID(rv)
}

func (s SignpostInterval) _eventDescriptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_eventDescriptions"))
	return objectivec.Object{ID: rv}
}

// EventDescriptions is an exported wrapper for the private method _eventDescriptions.
func (s SignpostInterval) EventDescriptions() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_eventDescriptions")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_eventDescriptions"}
		return nil, err
	}
	return s._eventDescriptions(), nil
}

// CanEventDescriptions reports whether the receiver responds to the private selector _eventDescriptions.
func (s SignpostInterval) CanEventDescriptions() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_eventDescriptions"))
}
func (s SignpostInterval) IntersectsInterval(interval objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("intersectsInterval:"), interval)
	return rv
}
func (s SignpostInterval) InitWithBeginEventEndEvent(event objectivec.IObject, event2 objectivec.IObject) SignpostInterval {
	rv := objc.SendIfResponds[SignpostInterval](s.ID, objc.Sel("initWithBeginEvent:endEvent:"), event, event2)
	return rv
}

func (s SignpostInterval) _intervalTypeString() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_intervalTypeString"))
	return foundation.NSStringFromID(rv).String()
}

// CanIntervalTypeString reports whether the receiver responds to the private selector _intervalTypeString.
func (s SignpostInterval) CanIntervalTypeString() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_intervalTypeString"))
}

// IntervalTypeString is an exported wrapper for the private property _intervalTypeString.
func (s SignpostInterval) IntervalTypeString() (string, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_intervalTypeString")) {
		return "", &objc.UnrecognizedSelectorError{Selector: "_intervalTypeString"}
	}
	return s._intervalTypeString(), nil
}
func (s SignpostInterval) BeginEvent() ISignpostEvent {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("beginEvent"))
	return SignpostEventFromID(objc.ID(rv))
}
func (s SignpostInterval) SetBeginEvent(value ISignpostEvent) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBeginEvent:"), value)
}
func (s SignpostInterval) EndEvent() ISignpostEvent {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endEvent"))
	return SignpostEventFromID(objc.ID(rv))
}
func (s SignpostInterval) SetEndEvent(value ISignpostEvent) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEndEvent:"), value)
}
func (s SignpostInterval) IsSyntheticInterval() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isSyntheticInterval"))
	return rv
}
