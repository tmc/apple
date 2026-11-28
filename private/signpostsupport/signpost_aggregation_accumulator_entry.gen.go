// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAggregationAccumulatorEntry] class.
var (
	_SignpostAggregationAccumulatorEntryClass     SignpostAggregationAccumulatorEntryClass
	_SignpostAggregationAccumulatorEntryClassOnce sync.Once
)

func getSignpostAggregationAccumulatorEntryClass() SignpostAggregationAccumulatorEntryClass {
	_SignpostAggregationAccumulatorEntryClassOnce.Do(func() {
		_SignpostAggregationAccumulatorEntryClass = SignpostAggregationAccumulatorEntryClass{class: objc.GetClass("SignpostAggregationAccumulatorEntry")}
	})
	return _SignpostAggregationAccumulatorEntryClass
}

// GetSignpostAggregationAccumulatorEntryClass returns the class object for SignpostAggregationAccumulatorEntry.
func GetSignpostAggregationAccumulatorEntryClass() SignpostAggregationAccumulatorEntryClass {
	return getSignpostAggregationAccumulatorEntryClass()
}

type SignpostAggregationAccumulatorEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAggregationAccumulatorEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAggregationAccumulatorEntryClass) Alloc() SignpostAggregationAccumulatorEntry {
	rv := objc.SendIfResponds[SignpostAggregationAccumulatorEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAggregationAccumulatorEntry._handleInterval]
//   - [SignpostAggregationAccumulatorEntry._initWithSubsystemCategoryNameAggregationDescriptionIncludeRawIntervals]
//   - [SignpostAggregationAccumulatorEntry.AccumulatedAggregation]
//   - [SignpostAggregationAccumulatorEntry.AggregationAdditionErrorCounts]
//   - [SignpostAggregationAccumulatorEntry.AggregationCreationErrorCounts]
//   - [SignpostAggregationAccumulatorEntry.AggregationDescription]
//   - [SignpostAggregationAccumulatorEntry.AggregationSignature]
//   - [SignpostAggregationAccumulatorEntry.Category]
//   - [SignpostAggregationAccumulatorEntry.IncludeRawIntervals]
//   - [SignpostAggregationAccumulatorEntry.MutableAggregationAdditionErrorCounts]
//   - [SignpostAggregationAccumulatorEntry.MutableAggregationCreationErrorCounts]
//   - [SignpostAggregationAccumulatorEntry.Name]
//   - [SignpostAggregationAccumulatorEntry.Subsystem]
type SignpostAggregationAccumulatorEntry struct {
	objectivec.Object
}

// SignpostAggregationAccumulatorEntryFromID constructs a [SignpostAggregationAccumulatorEntry] from an objc.ID.
func SignpostAggregationAccumulatorEntryFromID(id objc.ID) SignpostAggregationAccumulatorEntry {
	return SignpostAggregationAccumulatorEntry{objectivec.Object{ID: id}}
}

// Ensure SignpostAggregationAccumulatorEntry implements ISignpostAggregationAccumulatorEntry.
var _ ISignpostAggregationAccumulatorEntry = SignpostAggregationAccumulatorEntry{}

// An interface definition for the [SignpostAggregationAccumulatorEntry] class.
//
// # Methods
//
//   - [ISignpostAggregationAccumulatorEntry._handleInterval]
//   - [ISignpostAggregationAccumulatorEntry._initWithSubsystemCategoryNameAggregationDescriptionIncludeRawIntervals]
//   - [ISignpostAggregationAccumulatorEntry.AccumulatedAggregation]
//   - [ISignpostAggregationAccumulatorEntry.AggregationAdditionErrorCounts]
//   - [ISignpostAggregationAccumulatorEntry.AggregationCreationErrorCounts]
//   - [ISignpostAggregationAccumulatorEntry.AggregationDescription]
//   - [ISignpostAggregationAccumulatorEntry.AggregationSignature]
//   - [ISignpostAggregationAccumulatorEntry.Category]
//   - [ISignpostAggregationAccumulatorEntry.IncludeRawIntervals]
//   - [ISignpostAggregationAccumulatorEntry.MutableAggregationAdditionErrorCounts]
//   - [ISignpostAggregationAccumulatorEntry.MutableAggregationCreationErrorCounts]
//   - [ISignpostAggregationAccumulatorEntry.Name]
//   - [ISignpostAggregationAccumulatorEntry.Subsystem]
type ISignpostAggregationAccumulatorEntry interface {
	objectivec.IObject

	// Topic: Methods

	_handleInterval(interval objectivec.IObject)
	_initWithSubsystemCategoryNameAggregationDescriptionIncludeRawIntervals(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, description objectivec.IObject, intervals bool) objectivec.IObject
	AccumulatedAggregation() ISignpostAggregation
	AggregationAdditionErrorCounts() foundation.INSDictionary
	AggregationCreationErrorCounts() foundation.INSDictionary
	AggregationDescription() string
	AggregationSignature() string
	Category() string
	IncludeRawIntervals() bool
	MutableAggregationAdditionErrorCounts() foundation.INSDictionary
	MutableAggregationCreationErrorCounts() foundation.INSDictionary
	Name() string
	Subsystem() string
}

// Init initializes the instance.
func (s SignpostAggregationAccumulatorEntry) Init() SignpostAggregationAccumulatorEntry {
	rv := objc.SendIfResponds[SignpostAggregationAccumulatorEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAggregationAccumulatorEntry) Autorelease() SignpostAggregationAccumulatorEntry {
	rv := objc.SendIfResponds[SignpostAggregationAccumulatorEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAggregationAccumulatorEntry creates a new SignpostAggregationAccumulatorEntry instance.
func NewSignpostAggregationAccumulatorEntry() SignpostAggregationAccumulatorEntry {
	class := getSignpostAggregationAccumulatorEntryClass()
	rv := objc.SendIfResponds[SignpostAggregationAccumulatorEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostAggregationAccumulatorEntry) _handleInterval(interval objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_handleInterval:"), interval)
}

// HandleInterval is an exported wrapper for the private method _handleInterval.
func (s SignpostAggregationAccumulatorEntry) HandleInterval(interval objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_handleInterval:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleInterval:"}
		return err
	}
	s._handleInterval(interval)
	return nil
}

// CanHandleInterval reports whether the receiver responds to the private selector _handleInterval:.
func (s SignpostAggregationAccumulatorEntry) CanHandleInterval() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_handleInterval:"))
}
func (s SignpostAggregationAccumulatorEntry) _initWithSubsystemCategoryNameAggregationDescriptionIncludeRawIntervals(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, description objectivec.IObject, intervals bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithSubsystem:category:name:aggregationDescription:includeRawIntervals:"), subsystem, category, name, description, intervals)
	return objectivec.Object{ID: rv}
}

// InitWithSubsystemCategoryNameAggregationDescriptionIncludeRawIntervals is an exported wrapper for the private method _initWithSubsystemCategoryNameAggregationDescriptionIncludeRawIntervals.
func (s SignpostAggregationAccumulatorEntry) InitWithSubsystemCategoryNameAggregationDescriptionIncludeRawIntervals(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject, description objectivec.IObject, intervals bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithSubsystem:category:name:aggregationDescription:includeRawIntervals:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithSubsystem:category:name:aggregationDescription:includeRawIntervals:"}
		return nil, err
	}
	return s._initWithSubsystemCategoryNameAggregationDescriptionIncludeRawIntervals(subsystem, category, name, description, intervals), nil
}

// CanInitWithSubsystemCategoryNameAggregationDescriptionIncludeRawIntervals reports whether the receiver responds to the private selector _initWithSubsystem:category:name:aggregationDescription:includeRawIntervals:.
func (s SignpostAggregationAccumulatorEntry) CanInitWithSubsystemCategoryNameAggregationDescriptionIncludeRawIntervals() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithSubsystem:category:name:aggregationDescription:includeRawIntervals:"))
}

func (_SignpostAggregationAccumulatorEntryClass SignpostAggregationAccumulatorEntryClass) _bumpErrorCountCountDict(count objectivec.IObject, dict objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_SignpostAggregationAccumulatorEntryClass.class), objc.Sel("_bumpErrorCount:countDict:"), count, dict)
}

// BumpErrorCountCountDict is an exported wrapper for the private method _bumpErrorCountCountDict.
func (_SignpostAggregationAccumulatorEntryClass SignpostAggregationAccumulatorEntryClass) BumpErrorCountCountDict(count objectivec.IObject, dict objectivec.IObject) error {
	if !objc.RespondsToSelector(objc.ID(_SignpostAggregationAccumulatorEntryClass.class), objc.Sel("_bumpErrorCount:countDict:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_bumpErrorCount:countDict:"}
		return err
	}
	_SignpostAggregationAccumulatorEntryClass._bumpErrorCountCountDict(count, dict)
	return nil
}

// CanBumpErrorCountCountDict reports whether the receiver responds to the private selector _bumpErrorCount:countDict:.
func (_SignpostAggregationAccumulatorEntryClass SignpostAggregationAccumulatorEntryClass) CanBumpErrorCountCountDict() bool {
	return objc.RespondsToSelector(objc.ID(_SignpostAggregationAccumulatorEntryClass.class), objc.Sel("_bumpErrorCount:countDict:"))
}

func (s SignpostAggregationAccumulatorEntry) AccumulatedAggregation() ISignpostAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("accumulatedAggregation"))
	return SignpostAggregationFromID(objc.ID(rv))
}
func (s SignpostAggregationAccumulatorEntry) AggregationAdditionErrorCounts() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("aggregationAdditionErrorCounts"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostAggregationAccumulatorEntry) AggregationCreationErrorCounts() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("aggregationCreationErrorCounts"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostAggregationAccumulatorEntry) AggregationDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("aggregationDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationAccumulatorEntry) AggregationSignature() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("aggregationSignature"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationAccumulatorEntry) Category() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("category"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationAccumulatorEntry) IncludeRawIntervals() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeRawIntervals"))
	return rv
}
func (s SignpostAggregationAccumulatorEntry) MutableAggregationAdditionErrorCounts() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableAggregationAdditionErrorCounts"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostAggregationAccumulatorEntry) MutableAggregationCreationErrorCounts() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableAggregationCreationErrorCounts"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostAggregationAccumulatorEntry) Name() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostAggregationAccumulatorEntry) Subsystem() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("subsystem"))
	return foundation.NSStringFromID(rv).String()
}
