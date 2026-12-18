// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostCommitInterval] class.
var (
	_SignpostCommitIntervalClass     SignpostCommitIntervalClass
	_SignpostCommitIntervalClassOnce sync.Once
)

func getSignpostCommitIntervalClass() SignpostCommitIntervalClass {
	_SignpostCommitIntervalClassOnce.Do(func() {
		_SignpostCommitIntervalClass = SignpostCommitIntervalClass{class: objc.GetClass("SignpostCommitInterval")}
	})
	return _SignpostCommitIntervalClass
}

// GetSignpostCommitIntervalClass returns the class object for SignpostCommitInterval.
func GetSignpostCommitIntervalClass() SignpostCommitIntervalClass {
	return getSignpostCommitIntervalClass()
}

type SignpostCommitIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostCommitIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostCommitIntervalClass) Alloc() SignpostCommitInterval {
	rv := objc.SendIfResponds[SignpostCommitInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostCommitInterval.ExecutablePath]
//   - [SignpostCommitInterval.Pid]
//   - [SignpostCommitInterval.ProcessName]
//   - [SignpostCommitInterval.ThreadID]
//   - [SignpostCommitInterval.TransactionSeed]
//   - [SignpostCommitInterval.InitWithCommitInterval]
type SignpostCommitInterval struct {
	SignpostAnimationSubInterval
}

// SignpostCommitIntervalFromID constructs a [SignpostCommitInterval] from an objc.ID.
func SignpostCommitIntervalFromID(id objc.ID) SignpostCommitInterval {
	return SignpostCommitInterval{SignpostAnimationSubInterval: SignpostAnimationSubIntervalFromID(id)}
}

// Ensure SignpostCommitInterval implements ISignpostCommitInterval.
var _ ISignpostCommitInterval = SignpostCommitInterval{}

// An interface definition for the [SignpostCommitInterval] class.
//
// # Methods
//
//   - [ISignpostCommitInterval.ExecutablePath]
//   - [ISignpostCommitInterval.Pid]
//   - [ISignpostCommitInterval.ProcessName]
//   - [ISignpostCommitInterval.ThreadID]
//   - [ISignpostCommitInterval.TransactionSeed]
//   - [ISignpostCommitInterval.InitWithCommitInterval]
type ISignpostCommitInterval interface {
	ISignpostAnimationSubInterval

	// Topic: Methods

	ExecutablePath() string
	Pid() int32
	ProcessName() string
	ThreadID() uint64
	TransactionSeed() uint32
	InitWithCommitInterval(interval objectivec.IObject) SignpostCommitInterval
}

// Init initializes the instance.
func (s SignpostCommitInterval) Init() SignpostCommitInterval {
	rv := objc.SendIfResponds[SignpostCommitInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostCommitInterval) Autorelease() SignpostCommitInterval {
	rv := objc.SendIfResponds[SignpostCommitInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostCommitInterval creates a new SignpostCommitInterval instance.
func NewSignpostCommitInterval() SignpostCommitInterval {
	class := getSignpostCommitIntervalClass()
	rv := objc.SendIfResponds[SignpostCommitInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostCommitIntervalWithCommitInterval(interval objectivec.IObject) SignpostCommitInterval {
	instance := getSignpostCommitIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCommitInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostCommitInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCommitInterval:"), interval)
	return SignpostCommitIntervalFromID(rv)
}

func NewSignpostCommitIntervalWithInterval(interval objectivec.IObject) SignpostCommitInterval {
	instance := getSignpostCommitIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostCommitInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostCommitIntervalFromID(rv)
}

func NewSignpostCommitIntervalWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostCommitInterval {
	instance := getSignpostCommitIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostCommitInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostCommitIntervalFromID(rv)
}

func (s SignpostCommitInterval) InitWithCommitInterval(interval objectivec.IObject) SignpostCommitInterval {
	rv := objc.SendIfResponds[SignpostCommitInterval](s.ID, objc.Sel("initWithCommitInterval:"), interval)
	return rv
}

func (s SignpostCommitInterval) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostCommitInterval) Pid() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("pid"))
	return rv
}
func (s SignpostCommitInterval) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostCommitInterval) ThreadID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("threadID"))
	return rv
}
func (s SignpostCommitInterval) TransactionSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("transactionSeed"))
	return rv
}
