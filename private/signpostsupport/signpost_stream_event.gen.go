// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/kernel"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostStreamEvent] class.
var (
	_SignpostStreamEventClass     SignpostStreamEventClass
	_SignpostStreamEventClassOnce sync.Once
)

func getSignpostStreamEventClass() SignpostStreamEventClass {
	_SignpostStreamEventClassOnce.Do(func() {
		_SignpostStreamEventClass = SignpostStreamEventClass{class: objc.GetClass("SignpostStreamEvent")}
	})
	return _SignpostStreamEventClass
}

// GetSignpostStreamEventClass returns the class object for SignpostStreamEvent.
func GetSignpostStreamEventClass() SignpostStreamEventClass {
	return getSignpostStreamEventClass()
}

type SignpostStreamEventClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostStreamEventClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostStreamEventClass) Alloc() SignpostStreamEvent {
	rv := objc.SendIfResponds[SignpostStreamEvent](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostStreamEvent._totalFrameCount]
//   - [SignpostStreamEvent.Set_totalFrameCount]
//   - [SignpostStreamEvent.SerialNumber]
//   - [SignpostStreamEvent.SetSerialNumber]
//   - [SignpostStreamEvent.TimeoutSource]
//   - [SignpostStreamEvent.SetTimeoutSource]
type SignpostStreamEvent struct {
	SignpostEvent
}

// SignpostStreamEventFromID constructs a [SignpostStreamEvent] from an objc.ID.
func SignpostStreamEventFromID(id objc.ID) SignpostStreamEvent {
	return SignpostStreamEvent{SignpostEvent: SignpostEventFromID(id)}
}

// Ensure SignpostStreamEvent implements ISignpostStreamEvent.
var _ ISignpostStreamEvent = SignpostStreamEvent{}

// An interface definition for the [SignpostStreamEvent] class.
//
// # Methods
//
//   - [ISignpostStreamEvent._totalFrameCount]
//   - [ISignpostStreamEvent.Set_totalFrameCount]
//   - [ISignpostStreamEvent.SerialNumber]
//   - [ISignpostStreamEvent.SetSerialNumber]
//   - [ISignpostStreamEvent.TimeoutSource]
//   - [ISignpostStreamEvent.SetTimeoutSource]
type ISignpostStreamEvent interface {
	ISignpostEvent

	// Topic: Methods

	_totalFrameCount() uint64
	Set_totalFrameCount(value uint64)
	SerialNumber() uint64
	SetSerialNumber(value uint64)
	TimeoutSource() objectivec.Object
	SetTimeoutSource(value objectivec.Object)
}

// Init initializes the instance.
func (s SignpostStreamEvent) Init() SignpostStreamEvent {
	rv := objc.SendIfResponds[SignpostStreamEvent](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostStreamEvent) Autorelease() SignpostStreamEvent {
	rv := objc.SendIfResponds[SignpostStreamEvent](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostStreamEvent creates a new SignpostStreamEvent instance.
func NewSignpostStreamEvent() SignpostStreamEvent {
	class := getSignpostStreamEventClass()
	rv := objc.SendIfResponds[SignpostStreamEvent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostStreamEventWithDictionary(dictionary objectivec.IObject) SignpostStreamEvent {
	instance := getSignpostStreamEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDictionary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostStreamEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return SignpostStreamEventFromID(rv)
}

func NewSignpostStreamEventWithNameBeginMctEndMctEmitMctSignpostIdGeneratorEvent(name objectivec.IObject, mct uint64, mct2 uint64, mct3 uint64, id uint64, event objectivec.IObject) SignpostStreamEvent {
	instance := getSignpostStreamEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:beginMct:endMct:emitMct:signpostId:generatorEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostStreamEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:beginMct:endMct:emitMct:signpostId:generatorEvent:"), name, mct, mct2, mct3, id, event)
	return SignpostStreamEventFromID(rv)
}

func NewSignpostStreamEventWithSubsystemCategoryNameSignpostIdScopeTimebaseRatioAttributes(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, id uint64, scope uint64, ratio float64, attributes objectivec.IObject) SignpostStreamEvent {
	instance := getSignpostStreamEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:name:signpostId:scope:timebaseRatio:attributes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostStreamEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:name:signpostId:scope:timebaseRatio:attributes:"), subsystem, category, name, id, scope, ratio, attributes)
	return SignpostStreamEventFromID(rv)
}

func NewSignpostStreamEventWithSubsystemCategoryTimebaseRatio(subsystem objectivec.IObject, category objectivec.IObject, ratio float64) SignpostStreamEvent {
	instance := getSignpostStreamEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostStreamEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:"), subsystem, category, ratio)
	return SignpostStreamEventFromID(rv)
}

func NewSignpostStreamEventWithSubsystemCategoryTimebaseRatioUnixDateUnixTimeZoneStackFrames(subsystem objectivec.IObject, category objectivec.IObject, ratio float64, date *kernel.Timeval, zone *kernel.Timezone, frames objectivec.IObject) SignpostStreamEvent {
	instance := getSignpostStreamEventClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:unixDate:unixTimeZone:stackFrames:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostStreamEvent{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSubsystem:category:timebaseRatio:unixDate:unixTimeZone:stackFrames:"), subsystem, category, ratio, unsafe.Pointer(date), unsafe.Pointer(zone), frames)
	return SignpostStreamEventFromID(rv)
}

func (s SignpostStreamEvent) _totalFrameCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_totalFrameCount"))
	return rv
}

// CanTotalFrameCount reports whether the receiver responds to the private selector _totalFrameCount.
func (s SignpostStreamEvent) CanTotalFrameCount() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_totalFrameCount"))
}

// TotalFrameCount is an exported wrapper for the private property _totalFrameCount.
func (s SignpostStreamEvent) TotalFrameCount() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_totalFrameCount")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_totalFrameCount"}
	}
	return s._totalFrameCount(), nil
}
func (s SignpostStreamEvent) Set_totalFrameCount(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_totalFrameCount:"), value)
}
func (s SignpostStreamEvent) SerialNumber() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("serialNumber"))
	return rv
}
func (s SignpostStreamEvent) SetSerialNumber(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSerialNumber:"), value)
}
func (s SignpostStreamEvent) TimeoutSource() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("timeoutSource"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SignpostStreamEvent) SetTimeoutSource(value objectivec.Object) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTimeoutSource:"), value)
}
