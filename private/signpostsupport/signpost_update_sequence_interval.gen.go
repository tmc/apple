// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostUpdateSequenceInterval] class.
var (
	_SignpostUpdateSequenceIntervalClass     SignpostUpdateSequenceIntervalClass
	_SignpostUpdateSequenceIntervalClassOnce sync.Once
)

func getSignpostUpdateSequenceIntervalClass() SignpostUpdateSequenceIntervalClass {
	_SignpostUpdateSequenceIntervalClassOnce.Do(func() {
		_SignpostUpdateSequenceIntervalClass = SignpostUpdateSequenceIntervalClass{class: objc.GetClass("SignpostUpdateSequenceInterval")}
	})
	return _SignpostUpdateSequenceIntervalClass
}

// GetSignpostUpdateSequenceIntervalClass returns the class object for SignpostUpdateSequenceInterval.
func GetSignpostUpdateSequenceIntervalClass() SignpostUpdateSequenceIntervalClass {
	return getSignpostUpdateSequenceIntervalClass()
}

type SignpostUpdateSequenceIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostUpdateSequenceIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostUpdateSequenceIntervalClass) Alloc() SignpostUpdateSequenceInterval {
	rv := objc.SendIfResponds[SignpostUpdateSequenceInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostUpdateSequenceInterval._durationRelativeToLifetimeAndPreviousUpdate]
//   - [SignpostUpdateSequenceInterval.Commits]
//   - [SignpostUpdateSequenceInterval.SetCommits]
//   - [SignpostUpdateSequenceInterval.FrameLifetime]
//   - [SignpostUpdateSequenceInterval.SetFrameLifetime]
//   - [SignpostUpdateSequenceInterval.InstructionsRetired]
//   - [SignpostUpdateSequenceInterval.Pid]
//   - [SignpostUpdateSequenceInterval.SetPid]
//   - [SignpostUpdateSequenceInterval.ThreadID]
//   - [SignpostUpdateSequenceInterval.SetThreadID]
//   - [SignpostUpdateSequenceInterval.InitWithIntervalIsLong]
//   - [SignpostUpdateSequenceInterval.IsImplicit]
//   - [SignpostUpdateSequenceInterval.IsPotentiallyLong]
type SignpostUpdateSequenceInterval struct {
	SignpostAnimationSubInterval
}

// SignpostUpdateSequenceIntervalFromID constructs a [SignpostUpdateSequenceInterval] from an objc.ID.
func SignpostUpdateSequenceIntervalFromID(id objc.ID) SignpostUpdateSequenceInterval {
	return SignpostUpdateSequenceInterval{SignpostAnimationSubInterval: SignpostAnimationSubIntervalFromID(id)}
}

// Ensure SignpostUpdateSequenceInterval implements ISignpostUpdateSequenceInterval.
var _ ISignpostUpdateSequenceInterval = SignpostUpdateSequenceInterval{}

// An interface definition for the [SignpostUpdateSequenceInterval] class.
//
// # Methods
//
//   - [ISignpostUpdateSequenceInterval._durationRelativeToLifetimeAndPreviousUpdate]
//   - [ISignpostUpdateSequenceInterval.Commits]
//   - [ISignpostUpdateSequenceInterval.SetCommits]
//   - [ISignpostUpdateSequenceInterval.FrameLifetime]
//   - [ISignpostUpdateSequenceInterval.SetFrameLifetime]
//   - [ISignpostUpdateSequenceInterval.InstructionsRetired]
//   - [ISignpostUpdateSequenceInterval.Pid]
//   - [ISignpostUpdateSequenceInterval.SetPid]
//   - [ISignpostUpdateSequenceInterval.ThreadID]
//   - [ISignpostUpdateSequenceInterval.SetThreadID]
//   - [ISignpostUpdateSequenceInterval.InitWithIntervalIsLong]
//   - [ISignpostUpdateSequenceInterval.IsImplicit]
//   - [ISignpostUpdateSequenceInterval.IsPotentiallyLong]
type ISignpostUpdateSequenceInterval interface {
	ISignpostAnimationSubInterval

	// Topic: Methods

	_durationRelativeToLifetimeAndPreviousUpdate() uint64
	Commits() foundation.INSArray
	SetCommits(value foundation.INSArray)
	FrameLifetime() ISignpostFrameLifetimeInterval
	SetFrameLifetime(value ISignpostFrameLifetimeInterval)
	InstructionsRetired() uint64
	Pid() int32
	SetPid(value int32)
	ThreadID() uint64
	SetThreadID(value uint64)
	InitWithIntervalIsLong(interval objectivec.IObject, long bool) SignpostUpdateSequenceInterval
	IsImplicit() bool
	IsPotentiallyLong() bool
}

// Init initializes the instance.
func (s SignpostUpdateSequenceInterval) Init() SignpostUpdateSequenceInterval {
	rv := objc.SendIfResponds[SignpostUpdateSequenceInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostUpdateSequenceInterval) Autorelease() SignpostUpdateSequenceInterval {
	rv := objc.SendIfResponds[SignpostUpdateSequenceInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostUpdateSequenceInterval creates a new SignpostUpdateSequenceInterval instance.
func NewSignpostUpdateSequenceInterval() SignpostUpdateSequenceInterval {
	class := getSignpostUpdateSequenceIntervalClass()
	rv := objc.SendIfResponds[SignpostUpdateSequenceInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostUpdateSequenceIntervalWithInterval(interval objectivec.IObject) SignpostUpdateSequenceInterval {
	instance := getSignpostUpdateSequenceIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostUpdateSequenceInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostUpdateSequenceIntervalFromID(rv)
}

func NewSignpostUpdateSequenceIntervalWithIntervalIsLong(interval objectivec.IObject, long bool) SignpostUpdateSequenceInterval {
	instance := getSignpostUpdateSequenceIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:isLong:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostUpdateSequenceInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:isLong:"), interval, long)
	return SignpostUpdateSequenceIntervalFromID(rv)
}

func NewSignpostUpdateSequenceIntervalWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostUpdateSequenceInterval {
	instance := getSignpostUpdateSequenceIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostUpdateSequenceInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostUpdateSequenceIntervalFromID(rv)
}

func (s SignpostUpdateSequenceInterval) _durationRelativeToLifetimeAndPreviousUpdate() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_durationRelativeToLifetimeAndPreviousUpdate"))
	return rv
}

// DurationRelativeToLifetimeAndPreviousUpdate is an exported wrapper for the private method _durationRelativeToLifetimeAndPreviousUpdate.
func (s SignpostUpdateSequenceInterval) DurationRelativeToLifetimeAndPreviousUpdate() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_durationRelativeToLifetimeAndPreviousUpdate")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_durationRelativeToLifetimeAndPreviousUpdate"}
		return 0, err
	}
	return s._durationRelativeToLifetimeAndPreviousUpdate(), nil
}

// CanDurationRelativeToLifetimeAndPreviousUpdate reports whether the receiver responds to the private selector _durationRelativeToLifetimeAndPreviousUpdate.
func (s SignpostUpdateSequenceInterval) CanDurationRelativeToLifetimeAndPreviousUpdate() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_durationRelativeToLifetimeAndPreviousUpdate"))
}
func (s SignpostUpdateSequenceInterval) InitWithIntervalIsLong(interval objectivec.IObject, long bool) SignpostUpdateSequenceInterval {
	rv := objc.SendIfResponds[SignpostUpdateSequenceInterval](s.ID, objc.Sel("initWithInterval:isLong:"), interval, long)
	return rv
}

func (s SignpostUpdateSequenceInterval) Commits() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("commits"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostUpdateSequenceInterval) SetCommits(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCommits:"), value)
}
func (s SignpostUpdateSequenceInterval) FrameLifetime() ISignpostFrameLifetimeInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameLifetime"))
	return SignpostFrameLifetimeIntervalFromID(objc.ID(rv))
}
func (s SignpostUpdateSequenceInterval) SetFrameLifetime(value ISignpostFrameLifetimeInterval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFrameLifetime:"), value)
}
func (s SignpostUpdateSequenceInterval) IsImplicit() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isImplicit"))
	return rv
}
func (s SignpostUpdateSequenceInterval) InstructionsRetired() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("instructionsRetired"))
	return rv
}
func (s SignpostUpdateSequenceInterval) Pid() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("pid"))
	return rv
}
func (s SignpostUpdateSequenceInterval) SetPid(value int32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPid:"), value)
}
func (s SignpostUpdateSequenceInterval) IsPotentiallyLong() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isPotentiallyLong"))
	return rv
}
func (s SignpostUpdateSequenceInterval) ThreadID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("threadID"))
	return rv
}
func (s SignpostUpdateSequenceInterval) SetThreadID(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setThreadID:"), value)
}
