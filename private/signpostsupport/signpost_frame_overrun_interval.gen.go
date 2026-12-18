// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostFrameOverrunInterval] class.
var (
	_SignpostFrameOverrunIntervalClass     SignpostFrameOverrunIntervalClass
	_SignpostFrameOverrunIntervalClassOnce sync.Once
)

func getSignpostFrameOverrunIntervalClass() SignpostFrameOverrunIntervalClass {
	_SignpostFrameOverrunIntervalClassOnce.Do(func() {
		_SignpostFrameOverrunIntervalClass = SignpostFrameOverrunIntervalClass{class: objc.GetClass("SignpostFrameOverrunInterval")}
	})
	return _SignpostFrameOverrunIntervalClass
}

// GetSignpostFrameOverrunIntervalClass returns the class object for SignpostFrameOverrunInterval.
func GetSignpostFrameOverrunIntervalClass() SignpostFrameOverrunIntervalClass {
	return getSignpostFrameOverrunIntervalClass()
}

type SignpostFrameOverrunIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostFrameOverrunIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostFrameOverrunIntervalClass) Alloc() SignpostFrameOverrunInterval {
	rv := objc.SendIfResponds[SignpostFrameOverrunInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostFrameOverrunInterval.FrameLifetime]
//   - [SignpostFrameOverrunInterval.OverrunClass]
//   - [SignpostFrameOverrunInterval.SetOverrunClass]
//   - [SignpostFrameOverrunInterval.OverrunType]
//   - [SignpostFrameOverrunInterval.SetOverrunType]
//   - [SignpostFrameOverrunInterval.InitWithFrameLifetimeStartMCTEndMCTTimebaseRatioClass]
type SignpostFrameOverrunInterval struct {
	SignpostAnimationSubInterval
}

// SignpostFrameOverrunIntervalFromID constructs a [SignpostFrameOverrunInterval] from an objc.ID.
func SignpostFrameOverrunIntervalFromID(id objc.ID) SignpostFrameOverrunInterval {
	return SignpostFrameOverrunInterval{SignpostAnimationSubInterval: SignpostAnimationSubIntervalFromID(id)}
}

// Ensure SignpostFrameOverrunInterval implements ISignpostFrameOverrunInterval.
var _ ISignpostFrameOverrunInterval = SignpostFrameOverrunInterval{}

// An interface definition for the [SignpostFrameOverrunInterval] class.
//
// # Methods
//
//   - [ISignpostFrameOverrunInterval.FrameLifetime]
//   - [ISignpostFrameOverrunInterval.OverrunClass]
//   - [ISignpostFrameOverrunInterval.SetOverrunClass]
//   - [ISignpostFrameOverrunInterval.OverrunType]
//   - [ISignpostFrameOverrunInterval.SetOverrunType]
//   - [ISignpostFrameOverrunInterval.InitWithFrameLifetimeStartMCTEndMCTTimebaseRatioClass]
type ISignpostFrameOverrunInterval interface {
	ISignpostAnimationSubInterval

	// Topic: Methods

	FrameLifetime() ISignpostFrameLifetimeInterval
	OverrunClass() uint64
	SetOverrunClass(value uint64)
	OverrunType() uint64
	SetOverrunType(value uint64)
	InitWithFrameLifetimeStartMCTEndMCTTimebaseRatioClass(lifetime objectivec.IObject, mct uint64, mct2 uint64, ratio float64, class uint64) SignpostFrameOverrunInterval
}

// Init initializes the instance.
func (s SignpostFrameOverrunInterval) Init() SignpostFrameOverrunInterval {
	rv := objc.SendIfResponds[SignpostFrameOverrunInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostFrameOverrunInterval) Autorelease() SignpostFrameOverrunInterval {
	rv := objc.SendIfResponds[SignpostFrameOverrunInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostFrameOverrunInterval creates a new SignpostFrameOverrunInterval instance.
func NewSignpostFrameOverrunInterval() SignpostFrameOverrunInterval {
	class := getSignpostFrameOverrunIntervalClass()
	rv := objc.SendIfResponds[SignpostFrameOverrunInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostFrameOverrunIntervalWithFrameLifetimeStartMCTEndMCTTimebaseRatioClass(lifetime objectivec.IObject, mct uint64, mct2 uint64, ratio float64, class uint64) SignpostFrameOverrunInterval {
	instance := getSignpostFrameOverrunIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFrameLifetime:startMCT:endMCT:timebaseRatio:class:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostFrameOverrunInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrameLifetime:startMCT:endMCT:timebaseRatio:class:"), lifetime, mct, mct2, ratio, class)
	return SignpostFrameOverrunIntervalFromID(rv)
}

func NewSignpostFrameOverrunIntervalWithInterval(interval objectivec.IObject) SignpostFrameOverrunInterval {
	instance := getSignpostFrameOverrunIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostFrameOverrunInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostFrameOverrunIntervalFromID(rv)
}

func NewSignpostFrameOverrunIntervalWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostFrameOverrunInterval {
	instance := getSignpostFrameOverrunIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostFrameOverrunInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostFrameOverrunIntervalFromID(rv)
}

func (s SignpostFrameOverrunInterval) InitWithFrameLifetimeStartMCTEndMCTTimebaseRatioClass(lifetime objectivec.IObject, mct uint64, mct2 uint64, ratio float64, class uint64) SignpostFrameOverrunInterval {
	rv := objc.SendIfResponds[SignpostFrameOverrunInterval](s.ID, objc.Sel("initWithFrameLifetime:startMCT:endMCT:timebaseRatio:class:"), lifetime, mct, mct2, ratio, class)
	return rv
}

func (s SignpostFrameOverrunInterval) FrameLifetime() ISignpostFrameLifetimeInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameLifetime"))
	return SignpostFrameLifetimeIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameOverrunInterval) OverrunClass() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("overrunClass"))
	return rv
}
func (s SignpostFrameOverrunInterval) SetOverrunClass(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setOverrunClass:"), value)
}
func (s SignpostFrameOverrunInterval) OverrunType() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("overrunType"))
	return rv
}
func (s SignpostFrameOverrunInterval) SetOverrunType(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setOverrunType:"), value)
}
