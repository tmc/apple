// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostFrameLatencyInterval] class.
var (
	_SignpostFrameLatencyIntervalClass     SignpostFrameLatencyIntervalClass
	_SignpostFrameLatencyIntervalClassOnce sync.Once
)

func getSignpostFrameLatencyIntervalClass() SignpostFrameLatencyIntervalClass {
	_SignpostFrameLatencyIntervalClassOnce.Do(func() {
		_SignpostFrameLatencyIntervalClass = SignpostFrameLatencyIntervalClass{class: objc.GetClass("SignpostFrameLatencyInterval")}
	})
	return _SignpostFrameLatencyIntervalClass
}

// GetSignpostFrameLatencyIntervalClass returns the class object for SignpostFrameLatencyInterval.
func GetSignpostFrameLatencyIntervalClass() SignpostFrameLatencyIntervalClass {
	return getSignpostFrameLatencyIntervalClass()
}

type SignpostFrameLatencyIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostFrameLatencyIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostFrameLatencyIntervalClass) Alloc() SignpostFrameLatencyInterval {
	rv := objc.SendIfResponds[SignpostFrameLatencyInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostFrameLatencyInterval.ContributingPids]
//   - [SignpostFrameLatencyInterval.SetContributingPids]
//   - [SignpostFrameLatencyInterval.FrameLifetime]
//   - [SignpostFrameLatencyInterval.SetFrameLifetime]
//   - [SignpostFrameLatencyInterval.FrameSeed]
//   - [SignpostFrameLatencyInterval.LateFrameCount]
//   - [SignpostFrameLatencyInterval.SwapId]
//   - [SignpostFrameLatencyInterval.TotalFrameCount]
//   - [SignpostFrameLatencyInterval.InitWithFrameLatencyIntervalIsLong]
//   - [SignpostFrameLatencyInterval.InitWithStartMCTEndMCTTimebaseRatioSwapIDFrameSeedTotalFrameCountLateFrameCount]
//   - [SignpostFrameLatencyInterval.IsPotentiallyLong]
type SignpostFrameLatencyInterval struct {
	SignpostAnimationSubInterval
}

// SignpostFrameLatencyIntervalFromID constructs a [SignpostFrameLatencyInterval] from an objc.ID.
func SignpostFrameLatencyIntervalFromID(id objc.ID) SignpostFrameLatencyInterval {
	return SignpostFrameLatencyInterval{SignpostAnimationSubInterval: SignpostAnimationSubIntervalFromID(id)}
}

// Ensure SignpostFrameLatencyInterval implements ISignpostFrameLatencyInterval.
var _ ISignpostFrameLatencyInterval = SignpostFrameLatencyInterval{}

// An interface definition for the [SignpostFrameLatencyInterval] class.
//
// # Methods
//
//   - [ISignpostFrameLatencyInterval.ContributingPids]
//   - [ISignpostFrameLatencyInterval.SetContributingPids]
//   - [ISignpostFrameLatencyInterval.FrameLifetime]
//   - [ISignpostFrameLatencyInterval.SetFrameLifetime]
//   - [ISignpostFrameLatencyInterval.FrameSeed]
//   - [ISignpostFrameLatencyInterval.LateFrameCount]
//   - [ISignpostFrameLatencyInterval.SwapId]
//   - [ISignpostFrameLatencyInterval.TotalFrameCount]
//   - [ISignpostFrameLatencyInterval.InitWithFrameLatencyIntervalIsLong]
//   - [ISignpostFrameLatencyInterval.InitWithStartMCTEndMCTTimebaseRatioSwapIDFrameSeedTotalFrameCountLateFrameCount]
//   - [ISignpostFrameLatencyInterval.IsPotentiallyLong]
type ISignpostFrameLatencyInterval interface {
	ISignpostAnimationSubInterval

	// Topic: Methods

	ContributingPids() foundation.INSSet
	SetContributingPids(value foundation.INSSet)
	FrameLifetime() ISignpostFrameLifetimeInterval
	SetFrameLifetime(value ISignpostFrameLifetimeInterval)
	FrameSeed() uint32
	LateFrameCount() uint64
	SwapId() uint32
	TotalFrameCount() uint64
	InitWithFrameLatencyIntervalIsLong(interval objectivec.IObject, long bool) SignpostFrameLatencyInterval
	InitWithStartMCTEndMCTTimebaseRatioSwapIDFrameSeedTotalFrameCountLateFrameCount(mct uint64, mct2 uint64, ratio float64, id uint32, seed uint32, count uint64, count2 uint64) SignpostFrameLatencyInterval
	IsPotentiallyLong() bool
}

// Init initializes the instance.
func (s SignpostFrameLatencyInterval) Init() SignpostFrameLatencyInterval {
	rv := objc.SendIfResponds[SignpostFrameLatencyInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostFrameLatencyInterval) Autorelease() SignpostFrameLatencyInterval {
	rv := objc.SendIfResponds[SignpostFrameLatencyInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostFrameLatencyInterval creates a new SignpostFrameLatencyInterval instance.
func NewSignpostFrameLatencyInterval() SignpostFrameLatencyInterval {
	class := getSignpostFrameLatencyIntervalClass()
	rv := objc.SendIfResponds[SignpostFrameLatencyInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostFrameLatencyIntervalWithFrameLatencyIntervalIsLong(interval objectivec.IObject, long bool) SignpostFrameLatencyInterval {
	instance := getSignpostFrameLatencyIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFrameLatencyInterval:isLong:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostFrameLatencyInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrameLatencyInterval:isLong:"), interval, long)
	return SignpostFrameLatencyIntervalFromID(rv)
}

func NewSignpostFrameLatencyIntervalWithInterval(interval objectivec.IObject) SignpostFrameLatencyInterval {
	instance := getSignpostFrameLatencyIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostFrameLatencyInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostFrameLatencyIntervalFromID(rv)
}

func NewSignpostFrameLatencyIntervalWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostFrameLatencyInterval {
	instance := getSignpostFrameLatencyIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostFrameLatencyInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostFrameLatencyIntervalFromID(rv)
}

func NewSignpostFrameLatencyIntervalWithStartMCTEndMCTTimebaseRatioSwapIDFrameSeedTotalFrameCountLateFrameCount(mct uint64, mct2 uint64, ratio float64, id uint32, seed uint32, count uint64, count2 uint64) SignpostFrameLatencyInterval {
	instance := getSignpostFrameLatencyIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:swapID:frameSeed:totalFrameCount:lateFrameCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostFrameLatencyInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:swapID:frameSeed:totalFrameCount:lateFrameCount:"), mct, mct2, ratio, id, seed, count, count2)
	return SignpostFrameLatencyIntervalFromID(rv)
}

func (s SignpostFrameLatencyInterval) InitWithFrameLatencyIntervalIsLong(interval objectivec.IObject, long bool) SignpostFrameLatencyInterval {
	rv := objc.SendIfResponds[SignpostFrameLatencyInterval](s.ID, objc.Sel("initWithFrameLatencyInterval:isLong:"), interval, long)
	return rv
}
func (s SignpostFrameLatencyInterval) InitWithStartMCTEndMCTTimebaseRatioSwapIDFrameSeedTotalFrameCountLateFrameCount(mct uint64, mct2 uint64, ratio float64, id uint32, seed uint32, count uint64, count2 uint64) SignpostFrameLatencyInterval {
	rv := objc.SendIfResponds[SignpostFrameLatencyInterval](s.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:swapID:frameSeed:totalFrameCount:lateFrameCount:"), mct, mct2, ratio, id, seed, count, count2)
	return rv
}

func (s SignpostFrameLatencyInterval) ContributingPids() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributingPids"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (s SignpostFrameLatencyInterval) SetContributingPids(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setContributingPids:"), value)
}
func (s SignpostFrameLatencyInterval) FrameLifetime() ISignpostFrameLifetimeInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameLifetime"))
	return SignpostFrameLifetimeIntervalFromID(objc.ID(rv))
}
func (s SignpostFrameLatencyInterval) SetFrameLifetime(value ISignpostFrameLifetimeInterval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFrameLifetime:"), value)
}
func (s SignpostFrameLatencyInterval) FrameSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("frameSeed"))
	return rv
}
func (s SignpostFrameLatencyInterval) LateFrameCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("lateFrameCount"))
	return rv
}
func (s SignpostFrameLatencyInterval) IsPotentiallyLong() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isPotentiallyLong"))
	return rv
}
func (s SignpostFrameLatencyInterval) SwapId() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("swapId"))
	return rv
}
func (s SignpostFrameLatencyInterval) TotalFrameCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("totalFrameCount"))
	return rv
}
