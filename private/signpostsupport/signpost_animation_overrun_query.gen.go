// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAnimationOverrunQuery] class.
var (
	_SignpostAnimationOverrunQueryClass     SignpostAnimationOverrunQueryClass
	_SignpostAnimationOverrunQueryClassOnce sync.Once
)

func getSignpostAnimationOverrunQueryClass() SignpostAnimationOverrunQueryClass {
	_SignpostAnimationOverrunQueryClassOnce.Do(func() {
		_SignpostAnimationOverrunQueryClass = SignpostAnimationOverrunQueryClass{class: objc.GetClass("SignpostAnimationOverrunQuery")}
	})
	return _SignpostAnimationOverrunQueryClass
}

// GetSignpostAnimationOverrunQueryClass returns the class object for SignpostAnimationOverrunQuery.
func GetSignpostAnimationOverrunQueryClass() SignpostAnimationOverrunQueryClass {
	return getSignpostAnimationOverrunQueryClass()
}

type SignpostAnimationOverrunQueryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAnimationOverrunQueryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAnimationOverrunQueryClass) Alloc() SignpostAnimationOverrunQuery {
	rv := objc.SendIfResponds[SignpostAnimationOverrunQuery](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAnimationOverrunQuery.ContributingPID]
//   - [SignpostAnimationOverrunQuery.SetContributingPID]
//   - [SignpostAnimationOverrunQuery.DisplayID]
//   - [SignpostAnimationOverrunQuery.SetDisplayID]
//   - [SignpostAnimationOverrunQuery.OverrunClass]
//   - [SignpostAnimationOverrunQuery.SetOverrunClass]
//   - [SignpostAnimationOverrunQuery.OverrunType]
//   - [SignpostAnimationOverrunQuery.SetOverrunType]
type SignpostAnimationOverrunQuery struct {
	objectivec.Object
}

// SignpostAnimationOverrunQueryFromID constructs a [SignpostAnimationOverrunQuery] from an objc.ID.
func SignpostAnimationOverrunQueryFromID(id objc.ID) SignpostAnimationOverrunQuery {
	return SignpostAnimationOverrunQuery{objectivec.Object{ID: id}}
}

// Ensure SignpostAnimationOverrunQuery implements ISignpostAnimationOverrunQuery.
var _ ISignpostAnimationOverrunQuery = SignpostAnimationOverrunQuery{}

// An interface definition for the [SignpostAnimationOverrunQuery] class.
//
// # Methods
//
//   - [ISignpostAnimationOverrunQuery.ContributingPID]
//   - [ISignpostAnimationOverrunQuery.SetContributingPID]
//   - [ISignpostAnimationOverrunQuery.DisplayID]
//   - [ISignpostAnimationOverrunQuery.SetDisplayID]
//   - [ISignpostAnimationOverrunQuery.OverrunClass]
//   - [ISignpostAnimationOverrunQuery.SetOverrunClass]
//   - [ISignpostAnimationOverrunQuery.OverrunType]
//   - [ISignpostAnimationOverrunQuery.SetOverrunType]
type ISignpostAnimationOverrunQuery interface {
	objectivec.IObject

	// Topic: Methods

	ContributingPID() foundation.NSNumber
	SetContributingPID(value foundation.NSNumber)
	DisplayID() foundation.NSNumber
	SetDisplayID(value foundation.NSNumber)
	OverrunClass() uint64
	SetOverrunClass(value uint64)
	OverrunType() uint64
	SetOverrunType(value uint64)
}

// Init initializes the instance.
func (s SignpostAnimationOverrunQuery) Init() SignpostAnimationOverrunQuery {
	rv := objc.SendIfResponds[SignpostAnimationOverrunQuery](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAnimationOverrunQuery) Autorelease() SignpostAnimationOverrunQuery {
	rv := objc.SendIfResponds[SignpostAnimationOverrunQuery](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAnimationOverrunQuery creates a new SignpostAnimationOverrunQuery instance.
func NewSignpostAnimationOverrunQuery() SignpostAnimationOverrunQuery {
	class := getSignpostAnimationOverrunQueryClass()
	rv := objc.SendIfResponds[SignpostAnimationOverrunQuery](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_SignpostAnimationOverrunQueryClass SignpostAnimationOverrunQueryClass) NonFirstFrameContributedGlitches(glitches int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAnimationOverrunQueryClass.class), objc.Sel("nonFirstFrameContributedGlitches:"), glitches)
	return objectivec.Object{ID: rv}
}
func (_SignpostAnimationOverrunQueryClass SignpostAnimationOverrunQueryClass) NonFirstFrameGlitches() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostAnimationOverrunQueryClass.class), objc.Sel("nonFirstFrameGlitches"))
	return objectivec.Object{ID: rv}
}

func (s SignpostAnimationOverrunQuery) ContributingPID() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("contributingPID"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAnimationOverrunQuery) SetContributingPID(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setContributingPID:"), value)
}
func (s SignpostAnimationOverrunQuery) DisplayID() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("displayID"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostAnimationOverrunQuery) SetDisplayID(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDisplayID:"), value)
}
func (s SignpostAnimationOverrunQuery) OverrunClass() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("overrunClass"))
	return rv
}
func (s SignpostAnimationOverrunQuery) SetOverrunClass(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setOverrunClass:"), value)
}
func (s SignpostAnimationOverrunQuery) OverrunType() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("overrunType"))
	return rv
}
func (s SignpostAnimationOverrunQuery) SetOverrunType(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setOverrunType:"), value)
}
