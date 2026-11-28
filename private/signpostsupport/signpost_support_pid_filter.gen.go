// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportPIDFilter] class.
var (
	_SignpostSupportPIDFilterClass     SignpostSupportPIDFilterClass
	_SignpostSupportPIDFilterClassOnce sync.Once
)

func getSignpostSupportPIDFilterClass() SignpostSupportPIDFilterClass {
	_SignpostSupportPIDFilterClassOnce.Do(func() {
		_SignpostSupportPIDFilterClass = SignpostSupportPIDFilterClass{class: objc.GetClass("SignpostSupportPIDFilter")}
	})
	return _SignpostSupportPIDFilterClass
}

// GetSignpostSupportPIDFilterClass returns the class object for SignpostSupportPIDFilter.
func GetSignpostSupportPIDFilterClass() SignpostSupportPIDFilterClass {
	return getSignpostSupportPIDFilterClass()
}

type SignpostSupportPIDFilterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportPIDFilterClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportPIDFilterClass) Alloc() SignpostSupportPIDFilter {
	rv := objc.SendIfResponds[SignpostSupportPIDFilter](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportPIDFilter._compoundPredicateType]
//   - [SignpostSupportPIDFilter._wantsNotEqual]
//   - [SignpostSupportPIDFilter._wantsNotSubsystem]
//   - [SignpostSupportPIDFilter.AddPIDNumber]
//   - [SignpostSupportPIDFilter.AddPIDNumberSet]
//   - [SignpostSupportPIDFilter.PassesPIDNumber]
//   - [SignpostSupportPIDFilter.PidSet]
//   - [SignpostSupportPIDFilter.PredicateEquivalent]
type SignpostSupportPIDFilter struct {
	objectivec.Object
}

// SignpostSupportPIDFilterFromID constructs a [SignpostSupportPIDFilter] from an objc.ID.
func SignpostSupportPIDFilterFromID(id objc.ID) SignpostSupportPIDFilter {
	return SignpostSupportPIDFilter{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportPIDFilter implements ISignpostSupportPIDFilter.
var _ ISignpostSupportPIDFilter = SignpostSupportPIDFilter{}

// An interface definition for the [SignpostSupportPIDFilter] class.
//
// # Methods
//
//   - [ISignpostSupportPIDFilter._compoundPredicateType]
//   - [ISignpostSupportPIDFilter._wantsNotEqual]
//   - [ISignpostSupportPIDFilter._wantsNotSubsystem]
//   - [ISignpostSupportPIDFilter.AddPIDNumber]
//   - [ISignpostSupportPIDFilter.AddPIDNumberSet]
//   - [ISignpostSupportPIDFilter.PassesPIDNumber]
//   - [ISignpostSupportPIDFilter.PidSet]
//   - [ISignpostSupportPIDFilter.PredicateEquivalent]
type ISignpostSupportPIDFilter interface {
	objectivec.IObject

	// Topic: Methods

	_compoundPredicateType() uint64
	_wantsNotEqual() bool
	_wantsNotSubsystem() bool
	AddPIDNumber(pIDNumber objectivec.IObject)
	AddPIDNumberSet(set objectivec.IObject)
	PassesPIDNumber(pIDNumber objectivec.IObject) bool
	PidSet() foundation.INSSet
	PredicateEquivalent() foundation.NSPredicate
}

// Init initializes the instance.
func (s SignpostSupportPIDFilter) Init() SignpostSupportPIDFilter {
	rv := objc.SendIfResponds[SignpostSupportPIDFilter](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportPIDFilter) Autorelease() SignpostSupportPIDFilter {
	rv := objc.SendIfResponds[SignpostSupportPIDFilter](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportPIDFilter creates a new SignpostSupportPIDFilter instance.
func NewSignpostSupportPIDFilter() SignpostSupportPIDFilter {
	class := getSignpostSupportPIDFilterClass()
	rv := objc.SendIfResponds[SignpostSupportPIDFilter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostSupportPIDFilter) _wantsNotSubsystem() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_wantsNotSubsystem"))
	return rv
}

// WantsNotSubsystem is an exported wrapper for the private method _wantsNotSubsystem.
func (s SignpostSupportPIDFilter) WantsNotSubsystem() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_wantsNotSubsystem")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_wantsNotSubsystem"}
		return false, err
	}
	return s._wantsNotSubsystem(), nil
}

// CanWantsNotSubsystem reports whether the receiver responds to the private selector _wantsNotSubsystem.
func (s SignpostSupportPIDFilter) CanWantsNotSubsystem() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_wantsNotSubsystem"))
}
func (s SignpostSupportPIDFilter) AddPIDNumber(pIDNumber objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addPIDNumber:"), pIDNumber)
}
func (s SignpostSupportPIDFilter) AddPIDNumberSet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addPIDNumberSet:"), set)
}
func (s SignpostSupportPIDFilter) PassesPIDNumber(pIDNumber objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("passesPIDNumber:"), pIDNumber)
	return rv
}

func (s SignpostSupportPIDFilter) _compoundPredicateType() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_compoundPredicateType"))
	return rv
}

// CanCompoundPredicateType reports whether the receiver responds to the private selector _compoundPredicateType.
func (s SignpostSupportPIDFilter) CanCompoundPredicateType() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_compoundPredicateType"))
}

// CompoundPredicateType is an exported wrapper for the private property _compoundPredicateType.
func (s SignpostSupportPIDFilter) CompoundPredicateType() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_compoundPredicateType")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_compoundPredicateType"}
	}
	return s._compoundPredicateType(), nil
}
func (s SignpostSupportPIDFilter) _wantsNotEqual() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_wantsNotEqual"))
	return rv
}

// CanWantsNotEqual reports whether the receiver responds to the private selector _wantsNotEqual.
func (s SignpostSupportPIDFilter) CanWantsNotEqual() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_wantsNotEqual"))
}

// WantsNotEqual is an exported wrapper for the private property _wantsNotEqual.
func (s SignpostSupportPIDFilter) WantsNotEqual() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_wantsNotEqual")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_wantsNotEqual"}
	}
	return s._wantsNotEqual(), nil
}
func (s SignpostSupportPIDFilter) PidSet() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pidSet"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (s SignpostSupportPIDFilter) PredicateEquivalent() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("predicateEquivalent"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
