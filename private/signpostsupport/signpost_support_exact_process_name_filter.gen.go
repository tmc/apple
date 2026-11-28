// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportExactProcessNameFilter] class.
var (
	_SignpostSupportExactProcessNameFilterClass     SignpostSupportExactProcessNameFilterClass
	_SignpostSupportExactProcessNameFilterClassOnce sync.Once
)

func getSignpostSupportExactProcessNameFilterClass() SignpostSupportExactProcessNameFilterClass {
	_SignpostSupportExactProcessNameFilterClassOnce.Do(func() {
		_SignpostSupportExactProcessNameFilterClass = SignpostSupportExactProcessNameFilterClass{class: objc.GetClass("SignpostSupportExactProcessNameFilter")}
	})
	return _SignpostSupportExactProcessNameFilterClass
}

// GetSignpostSupportExactProcessNameFilterClass returns the class object for SignpostSupportExactProcessNameFilter.
func GetSignpostSupportExactProcessNameFilterClass() SignpostSupportExactProcessNameFilterClass {
	return getSignpostSupportExactProcessNameFilterClass()
}

type SignpostSupportExactProcessNameFilterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportExactProcessNameFilterClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportExactProcessNameFilterClass) Alloc() SignpostSupportExactProcessNameFilter {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameFilter](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportExactProcessNameFilter._compoundPredicateType]
//   - [SignpostSupportExactProcessNameFilter._wantsNotEqual]
//   - [SignpostSupportExactProcessNameFilter.AddProcessName]
//   - [SignpostSupportExactProcessNameFilter.AddProcessNameSet]
//   - [SignpostSupportExactProcessNameFilter.PassesProcessName]
//   - [SignpostSupportExactProcessNameFilter.PredicateEquivalent]
//   - [SignpostSupportExactProcessNameFilter.ProcessNameSet]
type SignpostSupportExactProcessNameFilter struct {
	objectivec.Object
}

// SignpostSupportExactProcessNameFilterFromID constructs a [SignpostSupportExactProcessNameFilter] from an objc.ID.
func SignpostSupportExactProcessNameFilterFromID(id objc.ID) SignpostSupportExactProcessNameFilter {
	return SignpostSupportExactProcessNameFilter{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportExactProcessNameFilter implements ISignpostSupportExactProcessNameFilter.
var _ ISignpostSupportExactProcessNameFilter = SignpostSupportExactProcessNameFilter{}

// An interface definition for the [SignpostSupportExactProcessNameFilter] class.
//
// # Methods
//
//   - [ISignpostSupportExactProcessNameFilter._compoundPredicateType]
//   - [ISignpostSupportExactProcessNameFilter._wantsNotEqual]
//   - [ISignpostSupportExactProcessNameFilter.AddProcessName]
//   - [ISignpostSupportExactProcessNameFilter.AddProcessNameSet]
//   - [ISignpostSupportExactProcessNameFilter.PassesProcessName]
//   - [ISignpostSupportExactProcessNameFilter.PredicateEquivalent]
//   - [ISignpostSupportExactProcessNameFilter.ProcessNameSet]
type ISignpostSupportExactProcessNameFilter interface {
	objectivec.IObject

	// Topic: Methods

	_compoundPredicateType() uint64
	_wantsNotEqual() bool
	AddProcessName(name objectivec.IObject)
	AddProcessNameSet(set objectivec.IObject)
	PassesProcessName(name objectivec.IObject) bool
	PredicateEquivalent() foundation.NSPredicate
	ProcessNameSet() foundation.INSSet
}

// Init initializes the instance.
func (s SignpostSupportExactProcessNameFilter) Init() SignpostSupportExactProcessNameFilter {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameFilter](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportExactProcessNameFilter) Autorelease() SignpostSupportExactProcessNameFilter {
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameFilter](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportExactProcessNameFilter creates a new SignpostSupportExactProcessNameFilter instance.
func NewSignpostSupportExactProcessNameFilter() SignpostSupportExactProcessNameFilter {
	class := getSignpostSupportExactProcessNameFilterClass()
	rv := objc.SendIfResponds[SignpostSupportExactProcessNameFilter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostSupportExactProcessNameFilter) AddProcessName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addProcessName:"), name)
}
func (s SignpostSupportExactProcessNameFilter) AddProcessNameSet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addProcessNameSet:"), set)
}
func (s SignpostSupportExactProcessNameFilter) PassesProcessName(name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("passesProcessName:"), name)
	return rv
}

func (s SignpostSupportExactProcessNameFilter) _compoundPredicateType() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_compoundPredicateType"))
	return rv
}

// CanCompoundPredicateType reports whether the receiver responds to the private selector _compoundPredicateType.
func (s SignpostSupportExactProcessNameFilter) CanCompoundPredicateType() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_compoundPredicateType"))
}

// CompoundPredicateType is an exported wrapper for the private property _compoundPredicateType.
func (s SignpostSupportExactProcessNameFilter) CompoundPredicateType() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_compoundPredicateType")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_compoundPredicateType"}
	}
	return s._compoundPredicateType(), nil
}
func (s SignpostSupportExactProcessNameFilter) _wantsNotEqual() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_wantsNotEqual"))
	return rv
}

// CanWantsNotEqual reports whether the receiver responds to the private selector _wantsNotEqual.
func (s SignpostSupportExactProcessNameFilter) CanWantsNotEqual() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_wantsNotEqual"))
}

// WantsNotEqual is an exported wrapper for the private property _wantsNotEqual.
func (s SignpostSupportExactProcessNameFilter) WantsNotEqual() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_wantsNotEqual")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_wantsNotEqual"}
	}
	return s._wantsNotEqual(), nil
}
func (s SignpostSupportExactProcessNameFilter) PredicateEquivalent() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("predicateEquivalent"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (s SignpostSupportExactProcessNameFilter) ProcessNameSet() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processNameSet"))
	return foundation.NSSetFromID(objc.ID(rv))
}
