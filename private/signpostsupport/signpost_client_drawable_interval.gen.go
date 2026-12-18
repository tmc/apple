// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostClientDrawableInterval] class.
var (
	_SignpostClientDrawableIntervalClass     SignpostClientDrawableIntervalClass
	_SignpostClientDrawableIntervalClassOnce sync.Once
)

func getSignpostClientDrawableIntervalClass() SignpostClientDrawableIntervalClass {
	_SignpostClientDrawableIntervalClassOnce.Do(func() {
		_SignpostClientDrawableIntervalClass = SignpostClientDrawableIntervalClass{class: objc.GetClass("SignpostClientDrawableInterval")}
	})
	return _SignpostClientDrawableIntervalClass
}

// GetSignpostClientDrawableIntervalClass returns the class object for SignpostClientDrawableInterval.
func GetSignpostClientDrawableIntervalClass() SignpostClientDrawableIntervalClass {
	return getSignpostClientDrawableIntervalClass()
}

type SignpostClientDrawableIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostClientDrawableIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostClientDrawableIntervalClass) Alloc() SignpostClientDrawableInterval {
	rv := objc.SendIfResponds[SignpostClientDrawableInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostClientDrawableInterval.ExecutablePath]
//   - [SignpostClientDrawableInterval.Pid]
//   - [SignpostClientDrawableInterval.ProcessName]
//   - [SignpostClientDrawableInterval.QueueID]
//   - [SignpostClientDrawableInterval.SurfaceID]
//   - [SignpostClientDrawableInterval.ThreadID]
//   - [SignpostClientDrawableInterval.InitWithClientDrawableInterval]
type SignpostClientDrawableInterval struct {
	SignpostAnimationSubInterval
}

// SignpostClientDrawableIntervalFromID constructs a [SignpostClientDrawableInterval] from an objc.ID.
func SignpostClientDrawableIntervalFromID(id objc.ID) SignpostClientDrawableInterval {
	return SignpostClientDrawableInterval{SignpostAnimationSubInterval: SignpostAnimationSubIntervalFromID(id)}
}

// Ensure SignpostClientDrawableInterval implements ISignpostClientDrawableInterval.
var _ ISignpostClientDrawableInterval = SignpostClientDrawableInterval{}

// An interface definition for the [SignpostClientDrawableInterval] class.
//
// # Methods
//
//   - [ISignpostClientDrawableInterval.ExecutablePath]
//   - [ISignpostClientDrawableInterval.Pid]
//   - [ISignpostClientDrawableInterval.ProcessName]
//   - [ISignpostClientDrawableInterval.QueueID]
//   - [ISignpostClientDrawableInterval.SurfaceID]
//   - [ISignpostClientDrawableInterval.ThreadID]
//   - [ISignpostClientDrawableInterval.InitWithClientDrawableInterval]
type ISignpostClientDrawableInterval interface {
	ISignpostAnimationSubInterval

	// Topic: Methods

	ExecutablePath() string
	Pid() int32
	ProcessName() string
	QueueID() uint32
	SurfaceID() uint32
	ThreadID() uint64
	InitWithClientDrawableInterval(interval objectivec.IObject) SignpostClientDrawableInterval
}

// Init initializes the instance.
func (s SignpostClientDrawableInterval) Init() SignpostClientDrawableInterval {
	rv := objc.SendIfResponds[SignpostClientDrawableInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostClientDrawableInterval) Autorelease() SignpostClientDrawableInterval {
	rv := objc.SendIfResponds[SignpostClientDrawableInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostClientDrawableInterval creates a new SignpostClientDrawableInterval instance.
func NewSignpostClientDrawableInterval() SignpostClientDrawableInterval {
	class := getSignpostClientDrawableIntervalClass()
	rv := objc.SendIfResponds[SignpostClientDrawableInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostClientDrawableIntervalWithClientDrawableInterval(interval objectivec.IObject) SignpostClientDrawableInterval {
	instance := getSignpostClientDrawableIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClientDrawableInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostClientDrawableInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClientDrawableInterval:"), interval)
	return SignpostClientDrawableIntervalFromID(rv)
}

func NewSignpostClientDrawableIntervalWithInterval(interval objectivec.IObject) SignpostClientDrawableInterval {
	instance := getSignpostClientDrawableIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostClientDrawableInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostClientDrawableIntervalFromID(rv)
}

func NewSignpostClientDrawableIntervalWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostClientDrawableInterval {
	instance := getSignpostClientDrawableIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostClientDrawableInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostClientDrawableIntervalFromID(rv)
}

func (s SignpostClientDrawableInterval) InitWithClientDrawableInterval(interval objectivec.IObject) SignpostClientDrawableInterval {
	rv := objc.SendIfResponds[SignpostClientDrawableInterval](s.ID, objc.Sel("initWithClientDrawableInterval:"), interval)
	return rv
}

func (s SignpostClientDrawableInterval) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostClientDrawableInterval) Pid() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("pid"))
	return rv
}
func (s SignpostClientDrawableInterval) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostClientDrawableInterval) QueueID() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("queueID"))
	return rv
}
func (s SignpostClientDrawableInterval) SurfaceID() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("surfaceID"))
	return rv
}
func (s SignpostClientDrawableInterval) ThreadID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("threadID"))
	return rv
}
