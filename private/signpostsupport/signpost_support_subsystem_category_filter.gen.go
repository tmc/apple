// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportSubsystemCategoryFilter] class.
var (
	_SignpostSupportSubsystemCategoryFilterClass     SignpostSupportSubsystemCategoryFilterClass
	_SignpostSupportSubsystemCategoryFilterClassOnce sync.Once
)

func getSignpostSupportSubsystemCategoryFilterClass() SignpostSupportSubsystemCategoryFilterClass {
	_SignpostSupportSubsystemCategoryFilterClassOnce.Do(func() {
		_SignpostSupportSubsystemCategoryFilterClass = SignpostSupportSubsystemCategoryFilterClass{class: objc.GetClass("SignpostSupportSubsystemCategoryFilter")}
	})
	return _SignpostSupportSubsystemCategoryFilterClass
}

// GetSignpostSupportSubsystemCategoryFilterClass returns the class object for SignpostSupportSubsystemCategoryFilter.
func GetSignpostSupportSubsystemCategoryFilterClass() SignpostSupportSubsystemCategoryFilterClass {
	return getSignpostSupportSubsystemCategoryFilterClass()
}

type SignpostSupportSubsystemCategoryFilterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportSubsystemCategoryFilterClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportSubsystemCategoryFilterClass) Alloc() SignpostSupportSubsystemCategoryFilter {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryFilter](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportSubsystemCategoryFilter._compoundPredicateType]
//   - [SignpostSupportSubsystemCategoryFilter._fixupToSupportFramerateCalculation]
//   - [SignpostSupportSubsystemCategoryFilter._forceInclusionOfSubsystemCategory]
//   - [SignpostSupportSubsystemCategoryFilter._initWithEntries]
//   - [SignpostSupportSubsystemCategoryFilter._predicateEquivalent]
//   - [SignpostSupportSubsystemCategoryFilter._subpredicatesForSubsystems]
//   - [SignpostSupportSubsystemCategoryFilter._wantsNotSubsystem]
//   - [SignpostSupportSubsystemCategoryFilter.AddEntry]
//   - [SignpostSupportSubsystemCategoryFilter.AddFilter]
//   - [SignpostSupportSubsystemCategoryFilter.AddSubsystemCategory]
//   - [SignpostSupportSubsystemCategoryFilter.LiveStreamingPredicate]
//   - [SignpostSupportSubsystemCategoryFilter.MatchesSubsystemCategory]
//   - [SignpostSupportSubsystemCategoryFilter.PassesSubsystemCategory]
//   - [SignpostSupportSubsystemCategoryFilter.PredicateEquivalent]
//   - [SignpostSupportSubsystemCategoryFilter.SubsystemsDict]
type SignpostSupportSubsystemCategoryFilter struct {
	objectivec.Object
}

// SignpostSupportSubsystemCategoryFilterFromID constructs a [SignpostSupportSubsystemCategoryFilter] from an objc.ID.
func SignpostSupportSubsystemCategoryFilterFromID(id objc.ID) SignpostSupportSubsystemCategoryFilter {
	return SignpostSupportSubsystemCategoryFilter{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportSubsystemCategoryFilter implements ISignpostSupportSubsystemCategoryFilter.
var _ ISignpostSupportSubsystemCategoryFilter = SignpostSupportSubsystemCategoryFilter{}

// An interface definition for the [SignpostSupportSubsystemCategoryFilter] class.
//
// # Methods
//
//   - [ISignpostSupportSubsystemCategoryFilter._compoundPredicateType]
//   - [ISignpostSupportSubsystemCategoryFilter._fixupToSupportFramerateCalculation]
//   - [ISignpostSupportSubsystemCategoryFilter._forceInclusionOfSubsystemCategory]
//   - [ISignpostSupportSubsystemCategoryFilter._initWithEntries]
//   - [ISignpostSupportSubsystemCategoryFilter._predicateEquivalent]
//   - [ISignpostSupportSubsystemCategoryFilter._subpredicatesForSubsystems]
//   - [ISignpostSupportSubsystemCategoryFilter._wantsNotSubsystem]
//   - [ISignpostSupportSubsystemCategoryFilter.AddEntry]
//   - [ISignpostSupportSubsystemCategoryFilter.AddFilter]
//   - [ISignpostSupportSubsystemCategoryFilter.AddSubsystemCategory]
//   - [ISignpostSupportSubsystemCategoryFilter.LiveStreamingPredicate]
//   - [ISignpostSupportSubsystemCategoryFilter.MatchesSubsystemCategory]
//   - [ISignpostSupportSubsystemCategoryFilter.PassesSubsystemCategory]
//   - [ISignpostSupportSubsystemCategoryFilter.PredicateEquivalent]
//   - [ISignpostSupportSubsystemCategoryFilter.SubsystemsDict]
type ISignpostSupportSubsystemCategoryFilter interface {
	objectivec.IObject

	// Topic: Methods

	_compoundPredicateType() uint64
	_fixupToSupportFramerateCalculation()
	_forceInclusionOfSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject)
	_initWithEntries(entries objectivec.IObject) objectivec.IObject
	_predicateEquivalent() objectivec.IObject
	_subpredicatesForSubsystems() objectivec.IObject
	_wantsNotSubsystem() bool
	AddEntry(entry objectivec.IObject)
	AddFilter(filter objectivec.IObject)
	AddSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject)
	LiveStreamingPredicate() objectivec.IObject
	MatchesSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) bool
	PassesSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) bool
	PredicateEquivalent() foundation.NSPredicate
	SubsystemsDict() foundation.INSDictionary
}

// Init initializes the instance.
func (s SignpostSupportSubsystemCategoryFilter) Init() SignpostSupportSubsystemCategoryFilter {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryFilter](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportSubsystemCategoryFilter) Autorelease() SignpostSupportSubsystemCategoryFilter {
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryFilter](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportSubsystemCategoryFilter creates a new SignpostSupportSubsystemCategoryFilter instance.
func NewSignpostSupportSubsystemCategoryFilter() SignpostSupportSubsystemCategoryFilter {
	class := getSignpostSupportSubsystemCategoryFilterClass()
	rv := objc.SendIfResponds[SignpostSupportSubsystemCategoryFilter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostSupportSubsystemCategoryFilter) _fixupToSupportFramerateCalculation() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_fixupToSupportFramerateCalculation"))
}

// FixupToSupportFramerateCalculation is an exported wrapper for the private method _fixupToSupportFramerateCalculation.
func (s SignpostSupportSubsystemCategoryFilter) FixupToSupportFramerateCalculation() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_fixupToSupportFramerateCalculation")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fixupToSupportFramerateCalculation"}
		return err
	}
	s._fixupToSupportFramerateCalculation()
	return nil
}

// CanFixupToSupportFramerateCalculation reports whether the receiver responds to the private selector _fixupToSupportFramerateCalculation.
func (s SignpostSupportSubsystemCategoryFilter) CanFixupToSupportFramerateCalculation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_fixupToSupportFramerateCalculation"))
}
func (s SignpostSupportSubsystemCategoryFilter) _forceInclusionOfSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_forceInclusionOfSubsystem:category:"), subsystem, category)
}

// ForceInclusionOfSubsystemCategory is an exported wrapper for the private method _forceInclusionOfSubsystemCategory.
func (s SignpostSupportSubsystemCategoryFilter) ForceInclusionOfSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_forceInclusionOfSubsystem:category:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_forceInclusionOfSubsystem:category:"}
		return err
	}
	s._forceInclusionOfSubsystemCategory(subsystem, category)
	return nil
}

// CanForceInclusionOfSubsystemCategory reports whether the receiver responds to the private selector _forceInclusionOfSubsystem:category:.
func (s SignpostSupportSubsystemCategoryFilter) CanForceInclusionOfSubsystemCategory() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_forceInclusionOfSubsystem:category:"))
}
func (s SignpostSupportSubsystemCategoryFilter) _initWithEntries(entries objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithEntries:"), entries)
	return objectivec.Object{ID: rv}
}

// InitWithEntries is an exported wrapper for the private method _initWithEntries.
func (s SignpostSupportSubsystemCategoryFilter) InitWithEntries(entries objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithEntries:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithEntries:"}
		return nil, err
	}
	return s._initWithEntries(entries), nil
}

// CanInitWithEntries reports whether the receiver responds to the private selector _initWithEntries:.
func (s SignpostSupportSubsystemCategoryFilter) CanInitWithEntries() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithEntries:"))
}
func (s SignpostSupportSubsystemCategoryFilter) _predicateEquivalent() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_predicateEquivalent"))
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportSubsystemCategoryFilter) _subpredicatesForSubsystems() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_subpredicatesForSubsystems"))
	return objectivec.Object{ID: rv}
}

// SubpredicatesForSubsystems is an exported wrapper for the private method _subpredicatesForSubsystems.
func (s SignpostSupportSubsystemCategoryFilter) SubpredicatesForSubsystems() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_subpredicatesForSubsystems")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_subpredicatesForSubsystems"}
		return nil, err
	}
	return s._subpredicatesForSubsystems(), nil
}

// CanSubpredicatesForSubsystems reports whether the receiver responds to the private selector _subpredicatesForSubsystems.
func (s SignpostSupportSubsystemCategoryFilter) CanSubpredicatesForSubsystems() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_subpredicatesForSubsystems"))
}
func (s SignpostSupportSubsystemCategoryFilter) AddEntry(entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addEntry:"), entry)
}
func (s SignpostSupportSubsystemCategoryFilter) AddFilter(filter objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addFilter:"), filter)
}
func (s SignpostSupportSubsystemCategoryFilter) AddSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addSubsystem:category:"), subsystem, category)
}
func (s SignpostSupportSubsystemCategoryFilter) LiveStreamingPredicate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("liveStreamingPredicate"))
	return objectivec.Object{ID: rv}
}
func (s SignpostSupportSubsystemCategoryFilter) MatchesSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("matchesSubsystem:category:"), subsystem, category)
	return rv
}
func (s SignpostSupportSubsystemCategoryFilter) PassesSubsystemCategory(subsystem objectivec.IObject, category objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("passesSubsystem:category:"), subsystem, category)
	return rv
}

func (s SignpostSupportSubsystemCategoryFilter) _compoundPredicateType() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_compoundPredicateType"))
	return rv
}

// CanCompoundPredicateType reports whether the receiver responds to the private selector _compoundPredicateType.
func (s SignpostSupportSubsystemCategoryFilter) CanCompoundPredicateType() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_compoundPredicateType"))
}

// CompoundPredicateType is an exported wrapper for the private property _compoundPredicateType.
func (s SignpostSupportSubsystemCategoryFilter) CompoundPredicateType() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_compoundPredicateType")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_compoundPredicateType"}
	}
	return s._compoundPredicateType(), nil
}
func (s SignpostSupportSubsystemCategoryFilter) _wantsNotSubsystem() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_wantsNotSubsystem"))
	return rv
}

// CanWantsNotSubsystem reports whether the receiver responds to the private selector _wantsNotSubsystem.
func (s SignpostSupportSubsystemCategoryFilter) CanWantsNotSubsystem() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_wantsNotSubsystem"))
}

// WantsNotSubsystem is an exported wrapper for the private property _wantsNotSubsystem.
func (s SignpostSupportSubsystemCategoryFilter) WantsNotSubsystem() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_wantsNotSubsystem")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_wantsNotSubsystem"}
	}
	return s._wantsNotSubsystem(), nil
}
func (s SignpostSupportSubsystemCategoryFilter) PredicateEquivalent() foundation.NSPredicate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("predicateEquivalent"))
	return foundation.NSPredicateFromID(objc.ID(rv))
}
func (s SignpostSupportSubsystemCategoryFilter) SubsystemsDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("subsystemsDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
