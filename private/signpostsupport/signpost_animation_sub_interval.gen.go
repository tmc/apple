// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAnimationSubInterval] class.
var (
	_SignpostAnimationSubIntervalClass     SignpostAnimationSubIntervalClass
	_SignpostAnimationSubIntervalClassOnce sync.Once
)

func getSignpostAnimationSubIntervalClass() SignpostAnimationSubIntervalClass {
	_SignpostAnimationSubIntervalClassOnce.Do(func() {
		_SignpostAnimationSubIntervalClass = SignpostAnimationSubIntervalClass{class: objc.GetClass("SignpostAnimationSubInterval")}
	})
	return _SignpostAnimationSubIntervalClass
}

// GetSignpostAnimationSubIntervalClass returns the class object for SignpostAnimationSubInterval.
func GetSignpostAnimationSubIntervalClass() SignpostAnimationSubIntervalClass {
	return getSignpostAnimationSubIntervalClass()
}

type SignpostAnimationSubIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAnimationSubIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAnimationSubIntervalClass) Alloc() SignpostAnimationSubInterval {
	rv := objc.SendIfResponds[SignpostAnimationSubInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAnimationSubInterval.DurationMachContinuousTime]
//   - [SignpostAnimationSubInterval.DurationMs]
//   - [SignpostAnimationSubInterval.DurationNanoseconds]
//   - [SignpostAnimationSubInterval.DurationSeconds]
//   - [SignpostAnimationSubInterval.EndMachContinuousTime]
//   - [SignpostAnimationSubInterval.EndMs]
//   - [SignpostAnimationSubInterval.EndNanoseconds]
//   - [SignpostAnimationSubInterval.EndSeconds]
//   - [SignpostAnimationSubInterval.IsGeneratedInterval]
//   - [SignpostAnimationSubInterval.StartMachContinuousTime]
//   - [SignpostAnimationSubInterval.SetStartMachContinuousTime]
//   - [SignpostAnimationSubInterval.StartMs]
//   - [SignpostAnimationSubInterval.StartNanoseconds]
//   - [SignpostAnimationSubInterval.StartSeconds]
//   - [SignpostAnimationSubInterval.TimebaseRatio]
//   - [SignpostAnimationSubInterval.InitWithInterval]
//   - [SignpostAnimationSubInterval.InitWithStartMCTEndMCTTimebaseRatio]
//   - [SignpostAnimationSubInterval.DebugDescription]
//   - [SignpostAnimationSubInterval.Description]
//   - [SignpostAnimationSubInterval.Hash]
//   - [SignpostAnimationSubInterval.Superclass]
type SignpostAnimationSubInterval struct {
	objectivec.Object
}

// SignpostAnimationSubIntervalFromID constructs a [SignpostAnimationSubInterval] from an objc.ID.
func SignpostAnimationSubIntervalFromID(id objc.ID) SignpostAnimationSubInterval {
	return SignpostAnimationSubInterval{objectivec.Object{ID: id}}
}

// Ensure SignpostAnimationSubInterval implements ISignpostAnimationSubInterval.
var _ ISignpostAnimationSubInterval = SignpostAnimationSubInterval{}

// An interface definition for the [SignpostAnimationSubInterval] class.
//
// # Methods
//
//   - [ISignpostAnimationSubInterval.DurationMachContinuousTime]
//   - [ISignpostAnimationSubInterval.DurationMs]
//   - [ISignpostAnimationSubInterval.DurationNanoseconds]
//   - [ISignpostAnimationSubInterval.DurationSeconds]
//   - [ISignpostAnimationSubInterval.EndMachContinuousTime]
//   - [ISignpostAnimationSubInterval.EndMs]
//   - [ISignpostAnimationSubInterval.EndNanoseconds]
//   - [ISignpostAnimationSubInterval.EndSeconds]
//   - [ISignpostAnimationSubInterval.IsGeneratedInterval]
//   - [ISignpostAnimationSubInterval.StartMachContinuousTime]
//   - [ISignpostAnimationSubInterval.SetStartMachContinuousTime]
//   - [ISignpostAnimationSubInterval.StartMs]
//   - [ISignpostAnimationSubInterval.StartNanoseconds]
//   - [ISignpostAnimationSubInterval.StartSeconds]
//   - [ISignpostAnimationSubInterval.TimebaseRatio]
//   - [ISignpostAnimationSubInterval.InitWithInterval]
//   - [ISignpostAnimationSubInterval.InitWithStartMCTEndMCTTimebaseRatio]
//   - [ISignpostAnimationSubInterval.DebugDescription]
//   - [ISignpostAnimationSubInterval.Description]
//   - [ISignpostAnimationSubInterval.Hash]
//   - [ISignpostAnimationSubInterval.Superclass]
type ISignpostAnimationSubInterval interface {
	objectivec.IObject

	// Topic: Methods

	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EndMachContinuousTime() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	IsGeneratedInterval() bool
	StartMachContinuousTime() uint64
	SetStartMachContinuousTime(value uint64)
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	TimebaseRatio() float64
	InitWithInterval(interval objectivec.IObject) SignpostAnimationSubInterval
	InitWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostAnimationSubInterval
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SignpostAnimationSubInterval) Init() SignpostAnimationSubInterval {
	rv := objc.SendIfResponds[SignpostAnimationSubInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAnimationSubInterval) Autorelease() SignpostAnimationSubInterval {
	rv := objc.SendIfResponds[SignpostAnimationSubInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAnimationSubInterval creates a new SignpostAnimationSubInterval instance.
func NewSignpostAnimationSubInterval() SignpostAnimationSubInterval {
	class := getSignpostAnimationSubIntervalClass()
	rv := objc.SendIfResponds[SignpostAnimationSubInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostAnimationSubIntervalWithInterval(interval objectivec.IObject) SignpostAnimationSubInterval {
	instance := getSignpostAnimationSubIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationSubInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostAnimationSubIntervalFromID(rv)
}

func NewSignpostAnimationSubIntervalWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostAnimationSubInterval {
	instance := getSignpostAnimationSubIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationSubInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostAnimationSubIntervalFromID(rv)
}

func (s SignpostAnimationSubInterval) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SignpostAnimationSubInterval) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SignpostAnimationSubInterval) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SignpostAnimationSubInterval) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SignpostAnimationSubInterval) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SignpostAnimationSubInterval) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SignpostAnimationSubInterval) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SignpostAnimationSubInterval) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SignpostAnimationSubInterval) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SignpostAnimationSubInterval) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SignpostAnimationSubInterval) InitWithInterval(interval objectivec.IObject) SignpostAnimationSubInterval {
	rv := objc.SendIfResponds[SignpostAnimationSubInterval](s.ID, objc.Sel("initWithInterval:"), interval)
	return rv
}
func (s SignpostAnimationSubInterval) InitWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostAnimationSubInterval {
	rv := objc.SendIfResponds[SignpostAnimationSubInterval](s.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return rv
}

func (s SignpostAnimationSubInterval) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAnimationSubInterval) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAnimationSubInterval) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SignpostAnimationSubInterval) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SignpostAnimationSubInterval) IsGeneratedInterval() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isGeneratedInterval"))
	return rv
}
func (s SignpostAnimationSubInterval) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SignpostAnimationSubInterval) SetStartMachContinuousTime(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setStartMachContinuousTime:"), value)
}
func (s SignpostAnimationSubInterval) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SignpostAnimationSubInterval) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
