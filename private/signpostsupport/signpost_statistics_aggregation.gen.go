// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostStatisticsAggregation] class.
var (
	_SignpostStatisticsAggregationClass     SignpostStatisticsAggregationClass
	_SignpostStatisticsAggregationClassOnce sync.Once
)

func getSignpostStatisticsAggregationClass() SignpostStatisticsAggregationClass {
	_SignpostStatisticsAggregationClassOnce.Do(func() {
		_SignpostStatisticsAggregationClass = SignpostStatisticsAggregationClass{class: objc.GetClass("SignpostStatisticsAggregation")}
	})
	return _SignpostStatisticsAggregationClass
}

// GetSignpostStatisticsAggregationClass returns the class object for SignpostStatisticsAggregation.
func GetSignpostStatisticsAggregationClass() SignpostStatisticsAggregationClass {
	return getSignpostStatisticsAggregationClass()
}

type SignpostStatisticsAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostStatisticsAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostStatisticsAggregationClass) Alloc() SignpostStatisticsAggregation {
	rv := objc.SendIfResponds[SignpostStatisticsAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostStatisticsAggregation.JsonDescription]
//   - [SignpostStatisticsAggregation._calculateStats]
//   - [SignpostStatisticsAggregation._dictRepresentation]
//   - [SignpostStatisticsAggregation._initWithSignpostObjectsTier]
//   - [SignpostStatisticsAggregation.AggregationForTimeIntervalContainedOnly]
//   - [SignpostStatisticsAggregation.TimeBaseRatio]
//   - [SignpostStatisticsAggregation.Subsystem]
//   - [SignpostStatisticsAggregation.Category]
//   - [SignpostStatisticsAggregation.Name]
//   - [SignpostStatisticsAggregation.AggregatedSignpostObjects]
//   - [SignpostStatisticsAggregation.AggregationIdentifier]
//   - [SignpostStatisticsAggregation.AggregationIdentifierToChildAggregationDict]
//   - [SignpostStatisticsAggregation.Tier]
//   - [SignpostStatisticsAggregation.TierString]
//   - [SignpostStatisticsAggregation.Count]
//   - [SignpostStatisticsAggregation.TotalDuration]
//   - [SignpostStatisticsAggregation.AverageDuration]
//   - [SignpostStatisticsAggregation.StddevDuration]
type SignpostStatisticsAggregation struct {
	objectivec.Object
}

// SignpostStatisticsAggregationFromID constructs a [SignpostStatisticsAggregation] from an objc.ID.
func SignpostStatisticsAggregationFromID(id objc.ID) SignpostStatisticsAggregation {
	return SignpostStatisticsAggregation{objectivec.Object{ID: id}}
}

// Ensure SignpostStatisticsAggregation implements ISignpostStatisticsAggregation.
var _ ISignpostStatisticsAggregation = SignpostStatisticsAggregation{}

// An interface definition for the [SignpostStatisticsAggregation] class.
//
// # Methods
//
//   - [ISignpostStatisticsAggregation.JsonDescription]
//   - [ISignpostStatisticsAggregation._calculateStats]
//   - [ISignpostStatisticsAggregation._dictRepresentation]
//   - [ISignpostStatisticsAggregation._initWithSignpostObjectsTier]
//   - [ISignpostStatisticsAggregation.AggregationForTimeIntervalContainedOnly]
//   - [ISignpostStatisticsAggregation.TimeBaseRatio]
//   - [ISignpostStatisticsAggregation.Subsystem]
//   - [ISignpostStatisticsAggregation.Category]
//   - [ISignpostStatisticsAggregation.Name]
//   - [ISignpostStatisticsAggregation.AggregatedSignpostObjects]
//   - [ISignpostStatisticsAggregation.AggregationIdentifier]
//   - [ISignpostStatisticsAggregation.AggregationIdentifierToChildAggregationDict]
//   - [ISignpostStatisticsAggregation.Tier]
//   - [ISignpostStatisticsAggregation.TierString]
//   - [ISignpostStatisticsAggregation.Count]
//   - [ISignpostStatisticsAggregation.TotalDuration]
//   - [ISignpostStatisticsAggregation.AverageDuration]
//   - [ISignpostStatisticsAggregation.StddevDuration]
type ISignpostStatisticsAggregation interface {
	objectivec.IObject

	// Topic: Methods

	JsonDescription(description uint64) objectivec.IObject
	_calculateStats()
	_dictRepresentation() objectivec.IObject
	_initWithSignpostObjectsTier(objects objectivec.IObject, tier byte) objectivec.IObject
	AggregationForTimeIntervalContainedOnly(interval objectivec.IObject, only bool) objectivec.IObject
	TimeBaseRatio() float32
	Subsystem() string
	Category() string
	Name() string
	AggregatedSignpostObjects() foundation.INSArray
	AggregationIdentifier() string
	AggregationIdentifierToChildAggregationDict() foundation.INSDictionary
	Tier() byte
	TierString() string
	Count() uint64
	TotalDuration() unsafe.Pointer
	AverageDuration() unsafe.Pointer
	StddevDuration() unsafe.Pointer
}

// Init initializes the instance.
func (s SignpostStatisticsAggregation) Init() SignpostStatisticsAggregation {
	rv := objc.SendIfResponds[SignpostStatisticsAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostStatisticsAggregation) Autorelease() SignpostStatisticsAggregation {
	rv := objc.SendIfResponds[SignpostStatisticsAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostStatisticsAggregation creates a new SignpostStatisticsAggregation instance.
func NewSignpostStatisticsAggregation() SignpostStatisticsAggregation {
	class := getSignpostStatisticsAggregationClass()
	rv := objc.SendIfResponds[SignpostStatisticsAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostStatisticsAggregation) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SignpostStatisticsAggregation) _calculateStats() {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_calculateStats"))
}

// CalculateStats is an exported wrapper for the private method _calculateStats.
func (s SignpostStatisticsAggregation) CalculateStats() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_calculateStats")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculateStats"}
		return err
	}
	s._calculateStats()
	return nil
}

// CanCalculateStats reports whether the receiver responds to the private selector _calculateStats.
func (s SignpostStatisticsAggregation) CanCalculateStats() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_calculateStats"))
}
func (s SignpostStatisticsAggregation) _dictRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_dictRepresentation"))
	return objectivec.Object{ID: rv}
}

// DictRepresentation is an exported wrapper for the private method _dictRepresentation.
func (s SignpostStatisticsAggregation) DictRepresentation() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_dictRepresentation")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dictRepresentation"}
		return nil, err
	}
	return s._dictRepresentation(), nil
}

// CanDictRepresentation reports whether the receiver responds to the private selector _dictRepresentation.
func (s SignpostStatisticsAggregation) CanDictRepresentation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_dictRepresentation"))
}
func (s SignpostStatisticsAggregation) _initWithSignpostObjectsTier(objects objectivec.IObject, tier byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithSignpostObjects:tier:"), objects, tier)
	return objectivec.Object{ID: rv}
}

// InitWithSignpostObjectsTier is an exported wrapper for the private method _initWithSignpostObjectsTier.
func (s SignpostStatisticsAggregation) InitWithSignpostObjectsTier(objects objectivec.IObject, tier byte) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithSignpostObjects:tier:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithSignpostObjects:tier:"}
		return nil, err
	}
	return s._initWithSignpostObjectsTier(objects, tier), nil
}

// CanInitWithSignpostObjectsTier reports whether the receiver responds to the private selector _initWithSignpostObjects:tier:.
func (s SignpostStatisticsAggregation) CanInitWithSignpostObjectsTier() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithSignpostObjects:tier:"))
}
func (s SignpostStatisticsAggregation) AggregationForTimeIntervalContainedOnly(interval objectivec.IObject, only bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("aggregationForTimeInterval:containedOnly:"), interval, only)
	return objectivec.Object{ID: rv}
}

func (_SignpostStatisticsAggregationClass SignpostStatisticsAggregationClass) StatisticsAggregationForObjects(objects objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SignpostStatisticsAggregationClass.class), objc.Sel("statisticsAggregationForObjects:"), objects)
	return objectivec.Object{ID: rv}
}

func (s SignpostStatisticsAggregation) TimeBaseRatio() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("timeBaseRatio"))
	return rv
}
func (s SignpostStatisticsAggregation) Subsystem() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("subsystem"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostStatisticsAggregation) Category() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("category"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostStatisticsAggregation) Name() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostStatisticsAggregation) AggregatedSignpostObjects() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("aggregatedSignpostObjects"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostStatisticsAggregation) AggregationIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("aggregationIdentifier"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostStatisticsAggregation) AggregationIdentifierToChildAggregationDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("aggregationIdentifierToChildAggregationDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostStatisticsAggregation) Tier() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("tier"))
	return rv
}
func (s SignpostStatisticsAggregation) TierString() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("tierString"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostStatisticsAggregation) Count() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("count"))
	return rv
}
func (s SignpostStatisticsAggregation) TotalDuration() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("totalDuration"))
	return rv
}
func (s SignpostStatisticsAggregation) AverageDuration() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("averageDuration"))
	return rv
}
func (s SignpostStatisticsAggregation) StddevDuration() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("stddevDuration"))
	return rv
}
