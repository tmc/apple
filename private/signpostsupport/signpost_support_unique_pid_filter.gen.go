// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportUniquePIDFilter] class.
var (
	_SignpostSupportUniquePIDFilterClass     SignpostSupportUniquePIDFilterClass
	_SignpostSupportUniquePIDFilterClassOnce sync.Once
)

func getSignpostSupportUniquePIDFilterClass() SignpostSupportUniquePIDFilterClass {
	_SignpostSupportUniquePIDFilterClassOnce.Do(func() {
		_SignpostSupportUniquePIDFilterClass = SignpostSupportUniquePIDFilterClass{class: objc.GetClass("SignpostSupportUniquePIDFilter")}
	})
	return _SignpostSupportUniquePIDFilterClass
}

// GetSignpostSupportUniquePIDFilterClass returns the class object for SignpostSupportUniquePIDFilter.
func GetSignpostSupportUniquePIDFilterClass() SignpostSupportUniquePIDFilterClass {
	return getSignpostSupportUniquePIDFilterClass()
}

type SignpostSupportUniquePIDFilterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportUniquePIDFilterClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportUniquePIDFilterClass) Alloc() SignpostSupportUniquePIDFilter {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDFilter](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportUniquePIDFilter._compoundPredicateType]
//   - [SignpostSupportUniquePIDFilter._wantsNotEqual]
//   - [SignpostSupportUniquePIDFilter.AddUniquePIDNumber]
//   - [SignpostSupportUniquePIDFilter.AddUniquePIDNumberSet]
//   - [SignpostSupportUniquePIDFilter.PassesUniquePIDNumber]
//   - [SignpostSupportUniquePIDFilter.PredicateEquivalent]
//   - [SignpostSupportUniquePIDFilter.UniquePidSet]
type SignpostSupportUniquePIDFilter struct {
	objectivec.Object
}

// SignpostSupportUniquePIDFilterFromID constructs a [SignpostSupportUniquePIDFilter] from an objc.ID.
func SignpostSupportUniquePIDFilterFromID(id objc.ID) SignpostSupportUniquePIDFilter {
	return SignpostSupportUniquePIDFilter{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportUniquePIDFilter implements ISignpostSupportUniquePIDFilter.
var _ ISignpostSupportUniquePIDFilter = SignpostSupportUniquePIDFilter{}

// An interface definition for the [SignpostSupportUniquePIDFilter] class.
//
// # Methods
//
//   - [ISignpostSupportUniquePIDFilter._compoundPredicateType]
//   - [ISignpostSupportUniquePIDFilter._wantsNotEqual]
//   - [ISignpostSupportUniquePIDFilter.AddUniquePIDNumber]
//   - [ISignpostSupportUniquePIDFilter.AddUniquePIDNumberSet]
//   - [ISignpostSupportUniquePIDFilter.PassesUniquePIDNumber]
//   - [ISignpostSupportUniquePIDFilter.PredicateEquivalent]
//   - [ISignpostSupportUniquePIDFilter.UniquePidSet]
type ISignpostSupportUniquePIDFilter interface {
	objectivec.IObject

	// Topic: Methods

	_compoundPredicateType() uint64
	_wantsNotEqual() bool
	AddUniquePIDNumber(pIDNumber objectivec.IObject)
	AddUniquePIDNumberSet(set objectivec.IObject)
	PassesUniquePIDNumber(pIDNumber objectivec.IObject) bool
	PredicateEquivalent() foundation.NSPredicate
	UniquePidSet() foundation.INSSet
}

// Init initializes the instance.
func (s SignpostSupportUniquePIDFilter) Init() SignpostSupportUniquePIDFilter {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDFilter](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportUniquePIDFilter) Autorelease() SignpostSupportUniquePIDFilter {
	rv := objc.SendIfResponds[SignpostSupportUniquePIDFilter](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportUniquePIDFilter creates a new SignpostSupportUniquePIDFilter instance.
func NewSignpostSupportUniquePIDFilter() SignpostSupportUniquePIDFilter {
	class := getSignpostSupportUniquePIDFilterClass()
	rv := objc.SendIfResponds[SignpostSupportUniquePIDFilter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostSupportUniquePIDFilter) AddUniquePIDNumber(pIDNumber objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addUniquePIDNumber:"), pIDNumber)
}
func (s SignpostSupportUniquePIDFilter) AddUniquePIDNumberSet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addUniquePIDNumberSet:"), set)
}
func (s SignpostSupportUniquePIDFilter) PassesUniquePIDNumber(pIDNumber objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("passesUniquePIDNumber:"), pIDNumber)
	return rv
}

func (s SignpostSupportUniquePIDFilter) _compoundPredicateType() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_compoundPredicateType"))
	return rv
}

// CanCompoundPredicateType reports whether the receiver responds to the private selector _compoundPredicateType.
func (s SignpostSupportUniquePIDFilter) CanCompoundPredicateType() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_compoundPredicateType"))
}

// CompoundPredicateType is an exported wrapper for the private property _compoundPredicateType.
func (s SignpostSupportUniquePIDFilter) CompoundPredicateType() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_compoundPredicateType")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_compoundPredicateType"}
	}
	return s._compoundPredicateType(), nil
}
func (s SignpostSupportUniquePIDFilter) _wantsNotEqual() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_wantsNotEqual"))
	return rv
}

// CanWantsNotEqual reports whether the receiver responds to the private selector _wantsNotEqual.
func (s SignpostSupportUniquePIDFilter) CanWantsNotEqual() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_wantsNotEqual"))
}

// WantsNotEqual is an exported wrapper for the private property _wantsNotEqual.
func (s SignpostSupportUniquePIDFilter) WantsNotEqual() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_wantsNotEqual")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_wantsNotEqual"}
	}
	return s._wantsNotEqual(), nil
}
func (s SignpostSupportUniquePIDFilter) PredicateEquivalent() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("predicateEquivalent"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (s SignpostSupportUniquePIDFilter) UniquePidSet() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("uniquePidSet"))
	return foundation.NSSetFromID(objc.ID(rv))
}
