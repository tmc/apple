// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostGPURenderInterval] class.
var (
	_SignpostGPURenderIntervalClass     SignpostGPURenderIntervalClass
	_SignpostGPURenderIntervalClassOnce sync.Once
)

func getSignpostGPURenderIntervalClass() SignpostGPURenderIntervalClass {
	_SignpostGPURenderIntervalClassOnce.Do(func() {
		_SignpostGPURenderIntervalClass = SignpostGPURenderIntervalClass{class: objc.GetClass("SignpostGPURenderInterval")}
	})
	return _SignpostGPURenderIntervalClass
}

// GetSignpostGPURenderIntervalClass returns the class object for SignpostGPURenderInterval.
func GetSignpostGPURenderIntervalClass() SignpostGPURenderIntervalClass {
	return getSignpostGPURenderIntervalClass()
}

type SignpostGPURenderIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostGPURenderIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostGPURenderIntervalClass) Alloc() SignpostGPURenderInterval {
	rv := objc.SendIfResponds[SignpostGPURenderInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostGPURenderInterval.FrameLifetime]
//   - [SignpostGPURenderInterval.SetFrameLifetime]
//   - [SignpostGPURenderInterval.FrameSeed]
//   - [SignpostGPURenderInterval.RenderCostEstimate]
//   - [SignpostGPURenderInterval.InitWithIntervalFrameSeed]
//   - [SignpostGPURenderInterval.InitWithIntervalFrameSeedRenderCostEstimate]
//   - [SignpostGPURenderInterval.IsPotentiallyLong]
type SignpostGPURenderInterval struct {
	SignpostAnimationSubInterval
}

// SignpostGPURenderIntervalFromID constructs a [SignpostGPURenderInterval] from an objc.ID.
func SignpostGPURenderIntervalFromID(id objc.ID) SignpostGPURenderInterval {
	return SignpostGPURenderInterval{SignpostAnimationSubInterval: SignpostAnimationSubIntervalFromID(id)}
}

// Ensure SignpostGPURenderInterval implements ISignpostGPURenderInterval.
var _ ISignpostGPURenderInterval = SignpostGPURenderInterval{}

// An interface definition for the [SignpostGPURenderInterval] class.
//
// # Methods
//
//   - [ISignpostGPURenderInterval.FrameLifetime]
//   - [ISignpostGPURenderInterval.SetFrameLifetime]
//   - [ISignpostGPURenderInterval.FrameSeed]
//   - [ISignpostGPURenderInterval.RenderCostEstimate]
//   - [ISignpostGPURenderInterval.InitWithIntervalFrameSeed]
//   - [ISignpostGPURenderInterval.InitWithIntervalFrameSeedRenderCostEstimate]
//   - [ISignpostGPURenderInterval.IsPotentiallyLong]
type ISignpostGPURenderInterval interface {
	ISignpostAnimationSubInterval

	// Topic: Methods

	FrameLifetime() ISignpostFrameLifetimeInterval
	SetFrameLifetime(value ISignpostFrameLifetimeInterval)
	FrameSeed() uint32
	RenderCostEstimate() uint32
	InitWithIntervalFrameSeed(interval objectivec.IObject, seed uint32) SignpostGPURenderInterval
	InitWithIntervalFrameSeedRenderCostEstimate(interval objectivec.IObject, seed uint32, estimate uint32) SignpostGPURenderInterval
	IsPotentiallyLong() bool
}

// Init initializes the instance.
func (s SignpostGPURenderInterval) Init() SignpostGPURenderInterval {
	rv := objc.SendIfResponds[SignpostGPURenderInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostGPURenderInterval) Autorelease() SignpostGPURenderInterval {
	rv := objc.SendIfResponds[SignpostGPURenderInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostGPURenderInterval creates a new SignpostGPURenderInterval instance.
func NewSignpostGPURenderInterval() SignpostGPURenderInterval {
	class := getSignpostGPURenderIntervalClass()
	rv := objc.SendIfResponds[SignpostGPURenderInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostGPURenderIntervalWithInterval(interval objectivec.IObject) SignpostGPURenderInterval {
	instance := getSignpostGPURenderIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostGPURenderInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostGPURenderIntervalFromID(rv)
}

func NewSignpostGPURenderIntervalWithIntervalFrameSeed(interval objectivec.IObject, seed uint32) SignpostGPURenderInterval {
	instance := getSignpostGPURenderIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:frameSeed:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostGPURenderInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:frameSeed:"), interval, seed)
	return SignpostGPURenderIntervalFromID(rv)
}

func NewSignpostGPURenderIntervalWithIntervalFrameSeedRenderCostEstimate(interval objectivec.IObject, seed uint32, estimate uint32) SignpostGPURenderInterval {
	instance := getSignpostGPURenderIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:frameSeed:renderCostEstimate:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostGPURenderInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:frameSeed:renderCostEstimate:"), interval, seed, estimate)
	return SignpostGPURenderIntervalFromID(rv)
}

func NewSignpostGPURenderIntervalWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostGPURenderInterval {
	instance := getSignpostGPURenderIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostGPURenderInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostGPURenderIntervalFromID(rv)
}

func (s SignpostGPURenderInterval) InitWithIntervalFrameSeed(interval objectivec.IObject, seed uint32) SignpostGPURenderInterval {
	rv := objc.SendIfResponds[SignpostGPURenderInterval](s.ID, objc.Sel("initWithInterval:frameSeed:"), interval, seed)
	return rv
}
func (s SignpostGPURenderInterval) InitWithIntervalFrameSeedRenderCostEstimate(interval objectivec.IObject, seed uint32, estimate uint32) SignpostGPURenderInterval {
	rv := objc.SendIfResponds[SignpostGPURenderInterval](s.ID, objc.Sel("initWithInterval:frameSeed:renderCostEstimate:"), interval, seed, estimate)
	return rv
}

func (s SignpostGPURenderInterval) FrameLifetime() ISignpostFrameLifetimeInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameLifetime"))
	return SignpostFrameLifetimeIntervalFromID(objc.ID(rv))
}
func (s SignpostGPURenderInterval) SetFrameLifetime(value ISignpostFrameLifetimeInterval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFrameLifetime:"), value)
}
func (s SignpostGPURenderInterval) FrameSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("frameSeed"))
	return rv
}
func (s SignpostGPURenderInterval) IsPotentiallyLong() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isPotentiallyLong"))
	return rv
}
func (s SignpostGPURenderInterval) RenderCostEstimate() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("renderCostEstimate"))
	return rv
}
