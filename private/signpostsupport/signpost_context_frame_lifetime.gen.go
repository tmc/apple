// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostContextFrameLifetime] class.
var (
	_SignpostContextFrameLifetimeClass     SignpostContextFrameLifetimeClass
	_SignpostContextFrameLifetimeClassOnce sync.Once
)

func getSignpostContextFrameLifetimeClass() SignpostContextFrameLifetimeClass {
	_SignpostContextFrameLifetimeClassOnce.Do(func() {
		_SignpostContextFrameLifetimeClass = SignpostContextFrameLifetimeClass{class: objc.GetClass("SignpostContextFrameLifetime")}
	})
	return _SignpostContextFrameLifetimeClass
}

// GetSignpostContextFrameLifetimeClass returns the class object for SignpostContextFrameLifetime.
func GetSignpostContextFrameLifetimeClass() SignpostContextFrameLifetimeClass {
	return getSignpostContextFrameLifetimeClass()
}

type SignpostContextFrameLifetimeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostContextFrameLifetimeClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostContextFrameLifetimeClass) Alloc() SignpostContextFrameLifetime {
	rv := objc.SendIfResponds[SignpostContextFrameLifetime](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostContextFrameLifetime.ContextInfo]
//   - [SignpostContextFrameLifetime.FrameSeed]
//   - [SignpostContextFrameLifetime.ParentFrameLifetime]
//   - [SignpostContextFrameLifetime.InitWithFrameLifetimeContextInfo]
type SignpostContextFrameLifetime struct {
	SignpostAnimationSubInterval
}

// SignpostContextFrameLifetimeFromID constructs a [SignpostContextFrameLifetime] from an objc.ID.
func SignpostContextFrameLifetimeFromID(id objc.ID) SignpostContextFrameLifetime {
	return SignpostContextFrameLifetime{SignpostAnimationSubInterval: SignpostAnimationSubIntervalFromID(id)}
}

// Ensure SignpostContextFrameLifetime implements ISignpostContextFrameLifetime.
var _ ISignpostContextFrameLifetime = SignpostContextFrameLifetime{}

// An interface definition for the [SignpostContextFrameLifetime] class.
//
// # Methods
//
//   - [ISignpostContextFrameLifetime.ContextInfo]
//   - [ISignpostContextFrameLifetime.FrameSeed]
//   - [ISignpostContextFrameLifetime.ParentFrameLifetime]
//   - [ISignpostContextFrameLifetime.InitWithFrameLifetimeContextInfo]
type ISignpostContextFrameLifetime interface {
	ISignpostAnimationSubInterval

	// Topic: Methods

	ContextInfo() ISignpostContextInfo
	FrameSeed() uint32
	ParentFrameLifetime() ISignpostFrameLifetimeInterval
	InitWithFrameLifetimeContextInfo(lifetime objectivec.IObject, info objectivec.IObject) SignpostContextFrameLifetime
}

// Init initializes the instance.
func (s SignpostContextFrameLifetime) Init() SignpostContextFrameLifetime {
	rv := objc.SendIfResponds[SignpostContextFrameLifetime](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostContextFrameLifetime) Autorelease() SignpostContextFrameLifetime {
	rv := objc.SendIfResponds[SignpostContextFrameLifetime](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostContextFrameLifetime creates a new SignpostContextFrameLifetime instance.
func NewSignpostContextFrameLifetime() SignpostContextFrameLifetime {
	class := getSignpostContextFrameLifetimeClass()
	rv := objc.SendIfResponds[SignpostContextFrameLifetime](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostContextFrameLifetimeWithFrameLifetimeContextInfo(lifetime objectivec.IObject, info objectivec.IObject) SignpostContextFrameLifetime {
	instance := getSignpostContextFrameLifetimeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFrameLifetime:contextInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostContextFrameLifetime{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrameLifetime:contextInfo:"), lifetime, info)
	return SignpostContextFrameLifetimeFromID(rv)
}

func NewSignpostContextFrameLifetimeWithInterval(interval objectivec.IObject) SignpostContextFrameLifetime {
	instance := getSignpostContextFrameLifetimeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostContextFrameLifetime{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostContextFrameLifetimeFromID(rv)
}

func NewSignpostContextFrameLifetimeWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostContextFrameLifetime {
	instance := getSignpostContextFrameLifetimeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostContextFrameLifetime{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostContextFrameLifetimeFromID(rv)
}

func (s SignpostContextFrameLifetime) InitWithFrameLifetimeContextInfo(lifetime objectivec.IObject, info objectivec.IObject) SignpostContextFrameLifetime {
	rv := objc.SendIfResponds[SignpostContextFrameLifetime](s.ID, objc.Sel("initWithFrameLifetime:contextInfo:"), lifetime, info)
	return rv
}

func (s SignpostContextFrameLifetime) ContextInfo() ISignpostContextInfo {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contextInfo"))
	return SignpostContextInfoFromID(objc.ID(rv))
}
func (s SignpostContextFrameLifetime) FrameSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("frameSeed"))
	return rv
}
func (s SignpostContextFrameLifetime) ParentFrameLifetime() ISignpostFrameLifetimeInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("parentFrameLifetime"))
	return SignpostFrameLifetimeIntervalFromID(objc.ID(rv))
}
