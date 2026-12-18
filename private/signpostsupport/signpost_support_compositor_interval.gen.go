// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportCompositorInterval] class.
var (
	_SignpostSupportCompositorIntervalClass     SignpostSupportCompositorIntervalClass
	_SignpostSupportCompositorIntervalClassOnce sync.Once
)

func getSignpostSupportCompositorIntervalClass() SignpostSupportCompositorIntervalClass {
	_SignpostSupportCompositorIntervalClassOnce.Do(func() {
		_SignpostSupportCompositorIntervalClass = SignpostSupportCompositorIntervalClass{class: objc.GetClass("SignpostSupportCompositorInterval")}
	})
	return _SignpostSupportCompositorIntervalClass
}

// GetSignpostSupportCompositorIntervalClass returns the class object for SignpostSupportCompositorInterval.
func GetSignpostSupportCompositorIntervalClass() SignpostSupportCompositorIntervalClass {
	return getSignpostSupportCompositorIntervalClass()
}

type SignpostSupportCompositorIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportCompositorIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportCompositorIntervalClass) Alloc() SignpostSupportCompositorInterval {
	rv := objc.SendIfResponds[SignpostSupportCompositorInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportCompositorInterval.ContributingPids]
//   - [SignpostSupportCompositorInterval.SetContributingPids]
//   - [SignpostSupportCompositorInterval.HumanReadableDictionaryRepresentation]
//   - [SignpostSupportCompositorInterval.HumanReadableType]
//   - [SignpostSupportCompositorInterval.IsEqualToSignpostSupportCompositorInterval]
//   - [SignpostSupportCompositorInterval.SerializeableDictionaryWithShouldRedact]
//   - [SignpostSupportCompositorInterval.InitWithDictionary]
//   - [SignpostSupportCompositorInterval.InitWithStartContinuousTimeEndContinuousTimeTimebaseRatioContributingPids]
type SignpostSupportCompositorInterval struct {
	SignpostAnimationSubInterval
}

// SignpostSupportCompositorIntervalFromID constructs a [SignpostSupportCompositorInterval] from an objc.ID.
func SignpostSupportCompositorIntervalFromID(id objc.ID) SignpostSupportCompositorInterval {
	return SignpostSupportCompositorInterval{SignpostAnimationSubInterval: SignpostAnimationSubIntervalFromID(id)}
}

// Ensure SignpostSupportCompositorInterval implements ISignpostSupportCompositorInterval.
var _ ISignpostSupportCompositorInterval = SignpostSupportCompositorInterval{}

// An interface definition for the [SignpostSupportCompositorInterval] class.
//
// # Methods
//
//   - [ISignpostSupportCompositorInterval.ContributingPids]
//   - [ISignpostSupportCompositorInterval.SetContributingPids]
//   - [ISignpostSupportCompositorInterval.HumanReadableDictionaryRepresentation]
//   - [ISignpostSupportCompositorInterval.HumanReadableType]
//   - [ISignpostSupportCompositorInterval.IsEqualToSignpostSupportCompositorInterval]
//   - [ISignpostSupportCompositorInterval.SerializeableDictionaryWithShouldRedact]
//   - [ISignpostSupportCompositorInterval.InitWithDictionary]
//   - [ISignpostSupportCompositorInterval.InitWithStartContinuousTimeEndContinuousTimeTimebaseRatioContributingPids]
type ISignpostSupportCompositorInterval interface {
	ISignpostAnimationSubInterval

	// Topic: Methods

	ContributingPids() foundation.INSArray
	SetContributingPids(value foundation.INSArray)
	HumanReadableDictionaryRepresentation() objectivec.IObject
	HumanReadableType() objectivec.IObject
	IsEqualToSignpostSupportCompositorInterval(interval objectivec.IObject) bool
	SerializeableDictionaryWithShouldRedact(redact bool) objectivec.IObject
	InitWithDictionary(dictionary objectivec.IObject) SignpostSupportCompositorInterval
	InitWithStartContinuousTimeEndContinuousTimeTimebaseRatioContributingPids(time uint64, time2 uint64, ratio float64, pids objectivec.IObject) SignpostSupportCompositorInterval
}

// Init initializes the instance.
func (s SignpostSupportCompositorInterval) Init() SignpostSupportCompositorInterval {
	rv := objc.SendIfResponds[SignpostSupportCompositorInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportCompositorInterval) Autorelease() SignpostSupportCompositorInterval {
	rv := objc.SendIfResponds[SignpostSupportCompositorInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportCompositorInterval creates a new SignpostSupportCompositorInterval instance.
func NewSignpostSupportCompositorInterval() SignpostSupportCompositorInterval {
	class := getSignpostSupportCompositorIntervalClass()
	rv := objc.SendIfResponds[SignpostSupportCompositorInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportCompositorIntervalWithDictionary(dictionary objectivec.IObject) SignpostSupportCompositorInterval {
	instance := getSignpostSupportCompositorIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDictionary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportCompositorInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionary:"), dictionary)
	return SignpostSupportCompositorIntervalFromID(rv)
}

func NewSignpostSupportCompositorIntervalWithInterval(interval objectivec.IObject) SignpostSupportCompositorInterval {
	instance := getSignpostSupportCompositorIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportCompositorInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostSupportCompositorIntervalFromID(rv)
}

func NewSignpostSupportCompositorIntervalWithStartContinuousTimeEndContinuousTimeTimebaseRatioContributingPids(time uint64, time2 uint64, ratio float64, pids objectivec.IObject) SignpostSupportCompositorInterval {
	instance := getSignpostSupportCompositorIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartContinuousTime:endContinuousTime:timebaseRatio:contributingPids:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportCompositorInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartContinuousTime:endContinuousTime:timebaseRatio:contributingPids:"), time, time2, ratio, pids)
	return SignpostSupportCompositorIntervalFromID(rv)
}

func NewSignpostSupportCompositorIntervalWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostSupportCompositorInterval {
	instance := getSignpostSupportCompositorIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostSupportCompositorInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostSupportCompositorIntervalFromID(rv)
}

func (s SignpostSupportCompositorInterval) HumanReadableDictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("humanReadableDictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportCompositorInterval) HumanReadableType() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("humanReadableType"))
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportCompositorInterval) IsEqualToSignpostSupportCompositorInterval(interval objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isEqualToSignpostSupportCompositorInterval:"), interval)
	return rv
}
func (s SignpostSupportCompositorInterval) SerializeableDictionaryWithShouldRedact(redact bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("serializeableDictionaryWithShouldRedact:"), redact)
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportCompositorInterval) InitWithDictionary(dictionary objectivec.IObject) SignpostSupportCompositorInterval {
	rv := objc.SendIfResponds[SignpostSupportCompositorInterval](s.ID, objc.Sel("initWithDictionary:"), dictionary)
	return rv
}
func (s SignpostSupportCompositorInterval) InitWithStartContinuousTimeEndContinuousTimeTimebaseRatioContributingPids(time uint64, time2 uint64, ratio float64, pids objectivec.IObject) SignpostSupportCompositorInterval {
	rv := objc.SendIfResponds[SignpostSupportCompositorInterval](s.ID, objc.Sel("initWithStartContinuousTime:endContinuousTime:timebaseRatio:contributingPids:"), time, time2, ratio, pids)
	return rv
}

func (_SignpostSupportCompositorIntervalClass SignpostSupportCompositorIntervalClass) SerializationTypeNumber() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostSupportCompositorIntervalClass.class), objc.Sel("serializationTypeNumber"))
	return objectivec.Object{ID: rv}
}

func (s SignpostSupportCompositorInterval) ContributingPids() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributingPids"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostSupportCompositorInterval) SetContributingPids(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setContributingPids:"), value)
}
