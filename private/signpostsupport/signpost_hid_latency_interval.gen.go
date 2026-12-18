// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostHIDLatencyInterval] class.
var (
	_SignpostHIDLatencyIntervalClass     SignpostHIDLatencyIntervalClass
	_SignpostHIDLatencyIntervalClassOnce sync.Once
)

func getSignpostHIDLatencyIntervalClass() SignpostHIDLatencyIntervalClass {
	_SignpostHIDLatencyIntervalClassOnce.Do(func() {
		_SignpostHIDLatencyIntervalClass = SignpostHIDLatencyIntervalClass{class: objc.GetClass("SignpostHIDLatencyInterval")}
	})
	return _SignpostHIDLatencyIntervalClass
}

// GetSignpostHIDLatencyIntervalClass returns the class object for SignpostHIDLatencyInterval.
func GetSignpostHIDLatencyIntervalClass() SignpostHIDLatencyIntervalClass {
	return getSignpostHIDLatencyIntervalClass()
}

type SignpostHIDLatencyIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostHIDLatencyIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostHIDLatencyIntervalClass) Alloc() SignpostHIDLatencyInterval {
	rv := objc.SendIfResponds[SignpostHIDLatencyInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostHIDLatencyInterval.FrameSeed]
//   - [SignpostHIDLatencyInterval.SwapId]
type SignpostHIDLatencyInterval struct {
	SignpostAnimationSubInterval
}

// SignpostHIDLatencyIntervalFromID constructs a [SignpostHIDLatencyInterval] from an objc.ID.
func SignpostHIDLatencyIntervalFromID(id objc.ID) SignpostHIDLatencyInterval {
	return SignpostHIDLatencyInterval{SignpostAnimationSubInterval: SignpostAnimationSubIntervalFromID(id)}
}

// Ensure SignpostHIDLatencyInterval implements ISignpostHIDLatencyInterval.
var _ ISignpostHIDLatencyInterval = SignpostHIDLatencyInterval{}

// An interface definition for the [SignpostHIDLatencyInterval] class.
//
// # Methods
//
//   - [ISignpostHIDLatencyInterval.FrameSeed]
//   - [ISignpostHIDLatencyInterval.SwapId]
type ISignpostHIDLatencyInterval interface {
	ISignpostAnimationSubInterval

	// Topic: Methods

	FrameSeed() uint32
	SwapId() uint32
}

// Init initializes the instance.
func (s SignpostHIDLatencyInterval) Init() SignpostHIDLatencyInterval {
	rv := objc.SendIfResponds[SignpostHIDLatencyInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostHIDLatencyInterval) Autorelease() SignpostHIDLatencyInterval {
	rv := objc.SendIfResponds[SignpostHIDLatencyInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostHIDLatencyInterval creates a new SignpostHIDLatencyInterval instance.
func NewSignpostHIDLatencyInterval() SignpostHIDLatencyInterval {
	class := getSignpostHIDLatencyIntervalClass()
	rv := objc.SendIfResponds[SignpostHIDLatencyInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostHIDLatencyIntervalWithInterval(interval objectivec.IObject) SignpostHIDLatencyInterval {
	instance := getSignpostHIDLatencyIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostHIDLatencyInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostHIDLatencyIntervalFromID(rv)
}

func NewSignpostHIDLatencyIntervalWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostHIDLatencyInterval {
	instance := getSignpostHIDLatencyIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostHIDLatencyInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostHIDLatencyIntervalFromID(rv)
}

func (s SignpostHIDLatencyInterval) FrameSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("frameSeed"))
	return rv
}
func (s SignpostHIDLatencyInterval) SwapId() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("swapId"))
	return rv
}
