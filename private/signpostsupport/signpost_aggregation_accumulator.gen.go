// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostAggregationAccumulator] class.
var (
	_SignpostAggregationAccumulatorClass     SignpostAggregationAccumulatorClass
	_SignpostAggregationAccumulatorClassOnce sync.Once
)

func getSignpostAggregationAccumulatorClass() SignpostAggregationAccumulatorClass {
	_SignpostAggregationAccumulatorClassOnce.Do(func() {
		_SignpostAggregationAccumulatorClass = SignpostAggregationAccumulatorClass{class: objc.GetClass("SignpostAggregationAccumulator")}
	})
	return _SignpostAggregationAccumulatorClass
}

// GetSignpostAggregationAccumulatorClass returns the class object for SignpostAggregationAccumulator.
func GetSignpostAggregationAccumulatorClass() SignpostAggregationAccumulatorClass {
	return getSignpostAggregationAccumulatorClass()
}

type SignpostAggregationAccumulatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostAggregationAccumulatorClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostAggregationAccumulatorClass) Alloc() SignpostAggregationAccumulator {
	rv := objc.SendIfResponds[SignpostAggregationAccumulator](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostAggregationAccumulator.HandleInterval]
//   - [SignpostAggregationAccumulator.IncludeRawIntervals]
//   - [SignpostAggregationAccumulator.MutableSignatureToAccumulatorEntry]
//   - [SignpostAggregationAccumulator.SignatureToAccumulatorEntry]
//   - [SignpostAggregationAccumulator.InitWithIncludeRawIntervals]
type SignpostAggregationAccumulator struct {
	objectivec.Object
}

// SignpostAggregationAccumulatorFromID constructs a [SignpostAggregationAccumulator] from an objc.ID.
func SignpostAggregationAccumulatorFromID(id objc.ID) SignpostAggregationAccumulator {
	return SignpostAggregationAccumulator{objectivec.Object{ID: id}}
}

// Ensure SignpostAggregationAccumulator implements ISignpostAggregationAccumulator.
var _ ISignpostAggregationAccumulator = SignpostAggregationAccumulator{}

// An interface definition for the [SignpostAggregationAccumulator] class.
//
// # Methods
//
//   - [ISignpostAggregationAccumulator.HandleInterval]
//   - [ISignpostAggregationAccumulator.IncludeRawIntervals]
//   - [ISignpostAggregationAccumulator.MutableSignatureToAccumulatorEntry]
//   - [ISignpostAggregationAccumulator.SignatureToAccumulatorEntry]
//   - [ISignpostAggregationAccumulator.InitWithIncludeRawIntervals]
type ISignpostAggregationAccumulator interface {
	objectivec.IObject

	// Topic: Methods

	HandleInterval(interval objectivec.IObject)
	IncludeRawIntervals() bool
	MutableSignatureToAccumulatorEntry() foundation.INSDictionary
	SignatureToAccumulatorEntry() foundation.INSDictionary
	InitWithIncludeRawIntervals(intervals bool) SignpostAggregationAccumulator
}

// Init initializes the instance.
func (s SignpostAggregationAccumulator) Init() SignpostAggregationAccumulator {
	rv := objc.SendIfResponds[SignpostAggregationAccumulator](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostAggregationAccumulator) Autorelease() SignpostAggregationAccumulator {
	rv := objc.SendIfResponds[SignpostAggregationAccumulator](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostAggregationAccumulator creates a new SignpostAggregationAccumulator instance.
func NewSignpostAggregationAccumulator() SignpostAggregationAccumulator {
	class := getSignpostAggregationAccumulatorClass()
	rv := objc.SendIfResponds[SignpostAggregationAccumulator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostAggregationAccumulatorWithIncludeRawIntervals(intervals bool) SignpostAggregationAccumulator {
	instance := getSignpostAggregationAccumulatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIncludeRawIntervals:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostAggregationAccumulator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIncludeRawIntervals:"), intervals)
	return SignpostAggregationAccumulatorFromID(rv)
}

func (s SignpostAggregationAccumulator) HandleInterval(interval objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("handleInterval:"), interval)
}
func (s SignpostAggregationAccumulator) InitWithIncludeRawIntervals(intervals bool) SignpostAggregationAccumulator {
	rv := objc.SendIfResponds[SignpostAggregationAccumulator](s.ID, objc.Sel("initWithIncludeRawIntervals:"), intervals)
	return rv
}

func (s SignpostAggregationAccumulator) IncludeRawIntervals() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeRawIntervals"))
	return rv
}
func (s SignpostAggregationAccumulator) MutableSignatureToAccumulatorEntry() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mutableSignatureToAccumulatorEntry"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostAggregationAccumulator) SignatureToAccumulatorEntry() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("signatureToAccumulatorEntry"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
