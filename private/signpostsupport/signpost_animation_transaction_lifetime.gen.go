// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAnimationTransactionLifetime] class.
var (
	_SignpostAnimationTransactionLifetimeClass     SignpostAnimationTransactionLifetimeClass
	_SignpostAnimationTransactionLifetimeClassOnce sync.Once
)

func getSignpostAnimationTransactionLifetimeClass() SignpostAnimationTransactionLifetimeClass {
	_SignpostAnimationTransactionLifetimeClassOnce.Do(func() {
		_SignpostAnimationTransactionLifetimeClass = SignpostAnimationTransactionLifetimeClass{class: objc.GetClass("SignpostAnimationTransactionLifetime")}
	})
	return _SignpostAnimationTransactionLifetimeClass
}

// GetSignpostAnimationTransactionLifetimeClass returns the class object for SignpostAnimationTransactionLifetime.
func GetSignpostAnimationTransactionLifetimeClass() SignpostAnimationTransactionLifetimeClass {
	return getSignpostAnimationTransactionLifetimeClass()
}

type SignpostAnimationTransactionLifetimeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAnimationTransactionLifetimeClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAnimationTransactionLifetimeClass) Alloc() SignpostAnimationTransactionLifetime {
	rv := objc.SendIfResponds[SignpostAnimationTransactionLifetime](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAnimationTransactionLifetime.ExecutablePath]
//   - [SignpostAnimationTransactionLifetime.Pid]
//   - [SignpostAnimationTransactionLifetime.ProcessName]
//   - [SignpostAnimationTransactionLifetime.SwapId]
//   - [SignpostAnimationTransactionLifetime.TransactionSeed]
type SignpostAnimationTransactionLifetime struct {
	SignpostAnimationSubInterval
}

// SignpostAnimationTransactionLifetimeFromID constructs a [SignpostAnimationTransactionLifetime] from an objc.ID.
func SignpostAnimationTransactionLifetimeFromID(id objc.ID) SignpostAnimationTransactionLifetime {
	return SignpostAnimationTransactionLifetime{SignpostAnimationSubInterval: SignpostAnimationSubIntervalFromID(id)}
}

// Ensure SignpostAnimationTransactionLifetime implements ISignpostAnimationTransactionLifetime.
var _ ISignpostAnimationTransactionLifetime = SignpostAnimationTransactionLifetime{}

// An interface definition for the [SignpostAnimationTransactionLifetime] class.
//
// # Methods
//
//   - [ISignpostAnimationTransactionLifetime.ExecutablePath]
//   - [ISignpostAnimationTransactionLifetime.Pid]
//   - [ISignpostAnimationTransactionLifetime.ProcessName]
//   - [ISignpostAnimationTransactionLifetime.SwapId]
//   - [ISignpostAnimationTransactionLifetime.TransactionSeed]
type ISignpostAnimationTransactionLifetime interface {
	ISignpostAnimationSubInterval

	// Topic: Methods

	ExecutablePath() string
	Pid() int32
	ProcessName() string
	SwapId() uint32
	TransactionSeed() uint32
}

// Init initializes the instance.
func (s SignpostAnimationTransactionLifetime) Init() SignpostAnimationTransactionLifetime {
	rv := objc.SendIfResponds[SignpostAnimationTransactionLifetime](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAnimationTransactionLifetime) Autorelease() SignpostAnimationTransactionLifetime {
	rv := objc.SendIfResponds[SignpostAnimationTransactionLifetime](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAnimationTransactionLifetime creates a new SignpostAnimationTransactionLifetime instance.
func NewSignpostAnimationTransactionLifetime() SignpostAnimationTransactionLifetime {
	class := getSignpostAnimationTransactionLifetimeClass()
	rv := objc.SendIfResponds[SignpostAnimationTransactionLifetime](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostAnimationTransactionLifetimeWithInterval(interval objectivec.IObject) SignpostAnimationTransactionLifetime {
	instance := getSignpostAnimationTransactionLifetimeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationTransactionLifetime{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostAnimationTransactionLifetimeFromID(rv)
}

func NewSignpostAnimationTransactionLifetimeWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostAnimationTransactionLifetime {
	instance := getSignpostAnimationTransactionLifetimeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationTransactionLifetime{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostAnimationTransactionLifetimeFromID(rv)
}

func (s SignpostAnimationTransactionLifetime) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAnimationTransactionLifetime) Pid() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("pid"))
	return rv
}
func (s SignpostAnimationTransactionLifetime) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAnimationTransactionLifetime) SwapId() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("swapId"))
	return rv
}
func (s SignpostAnimationTransactionLifetime) TransactionSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("transactionSeed"))
	return rv
}
