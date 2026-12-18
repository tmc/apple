// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAnimationsUnionInterval] class.
var (
	_SignpostAnimationsUnionIntervalClass     SignpostAnimationsUnionIntervalClass
	_SignpostAnimationsUnionIntervalClassOnce sync.Once
)

func getSignpostAnimationsUnionIntervalClass() SignpostAnimationsUnionIntervalClass {
	_SignpostAnimationsUnionIntervalClassOnce.Do(func() {
		_SignpostAnimationsUnionIntervalClass = SignpostAnimationsUnionIntervalClass{class: objc.GetClass("SignpostAnimationsUnionInterval")}
	})
	return _SignpostAnimationsUnionIntervalClass
}

// GetSignpostAnimationsUnionIntervalClass returns the class object for SignpostAnimationsUnionInterval.
func GetSignpostAnimationsUnionIntervalClass() SignpostAnimationsUnionIntervalClass {
	return getSignpostAnimationsUnionIntervalClass()
}

type SignpostAnimationsUnionIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAnimationsUnionIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAnimationsUnionIntervalClass) Alloc() SignpostAnimationsUnionInterval {
	rv := objc.SendIfResponds[SignpostAnimationsUnionInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAnimationsUnionInterval.AnimationIntervals]
//   - [SignpostAnimationsUnionInterval.SetAnimationIntervals]
//   - [SignpostAnimationsUnionInterval.AnimationTimeRange]
//   - [SignpostAnimationsUnionInterval.SetAnimationTimeRange]
//   - [SignpostAnimationsUnionInterval.InitWithAnimation]
type SignpostAnimationsUnionInterval struct {
	objectivec.Object
}

// SignpostAnimationsUnionIntervalFromID constructs a [SignpostAnimationsUnionInterval] from an objc.ID.
func SignpostAnimationsUnionIntervalFromID(id objc.ID) SignpostAnimationsUnionInterval {
	return SignpostAnimationsUnionInterval{objectivec.Object{ID: id}}
}

// Ensure SignpostAnimationsUnionInterval implements ISignpostAnimationsUnionInterval.
var _ ISignpostAnimationsUnionInterval = SignpostAnimationsUnionInterval{}

// An interface definition for the [SignpostAnimationsUnionInterval] class.
//
// # Methods
//
//   - [ISignpostAnimationsUnionInterval.AnimationIntervals]
//   - [ISignpostAnimationsUnionInterval.SetAnimationIntervals]
//   - [ISignpostAnimationsUnionInterval.AnimationTimeRange]
//   - [ISignpostAnimationsUnionInterval.SetAnimationTimeRange]
//   - [ISignpostAnimationsUnionInterval.InitWithAnimation]
type ISignpostAnimationsUnionInterval interface {
	objectivec.IObject

	// Topic: Methods

	AnimationIntervals() foundation.INSArray
	SetAnimationIntervals(value foundation.INSArray)
	AnimationTimeRange() foundation.Range
	SetAnimationTimeRange(value foundation.Range)
	InitWithAnimation(animation objectivec.IObject) SignpostAnimationsUnionInterval
}

// Init initializes the instance.
func (s SignpostAnimationsUnionInterval) Init() SignpostAnimationsUnionInterval {
	rv := objc.SendIfResponds[SignpostAnimationsUnionInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAnimationsUnionInterval) Autorelease() SignpostAnimationsUnionInterval {
	rv := objc.SendIfResponds[SignpostAnimationsUnionInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAnimationsUnionInterval creates a new SignpostAnimationsUnionInterval instance.
func NewSignpostAnimationsUnionInterval() SignpostAnimationsUnionInterval {
	class := getSignpostAnimationsUnionIntervalClass()
	rv := objc.SendIfResponds[SignpostAnimationsUnionInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostAnimationsUnionIntervalWithAnimation(animation objectivec.IObject) SignpostAnimationsUnionInterval {
	instance := getSignpostAnimationsUnionIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAnimation:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAnimationsUnionInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAnimation:"), animation)
	return SignpostAnimationsUnionIntervalFromID(rv)
}

func (s SignpostAnimationsUnionInterval) InitWithAnimation(animation objectivec.IObject) SignpostAnimationsUnionInterval {
	rv := objc.SendIfResponds[SignpostAnimationsUnionInterval](s.ID, objc.Sel("initWithAnimation:"), animation)
	return rv
}

func (s SignpostAnimationsUnionInterval) AnimationIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("animationIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostAnimationsUnionInterval) SetAnimationIntervals(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAnimationIntervals:"), value)
}
func (s SignpostAnimationsUnionInterval) AnimationTimeRange() foundation.Range {
	rv := objc.SendIfResponds[foundation.NSRange](s.ID, objc.Sel("animationTimeRange"))
	return foundation.Range(rv)
}
func (s SignpostAnimationsUnionInterval) SetAnimationTimeRange(value foundation.Range) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAnimationTimeRange:"), value)
}
