// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLValueComparison] class.
var (
	_PLValueComparisonClass     PLValueComparisonClass
	_PLValueComparisonClassOnce sync.Once
)

func getPLValueComparisonClass() PLValueComparisonClass {
	_PLValueComparisonClassOnce.Do(func() {
		_PLValueComparisonClass = PLValueComparisonClass{class: objc.GetClass("PLValueComparison")}
	})
	return _PLValueComparisonClass
}

// GetPLValueComparisonClass returns the class object for PLValueComparison.
func GetPLValueComparisonClass() PLValueComparisonClass {
	return getPLValueComparisonClass()
}

type PLValueComparisonClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLValueComparisonClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLValueComparisonClass) Alloc() PLValueComparison {
	rv := objc.SendIfResponds[PLValueComparison](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLValueComparison.ComparisonOperation]
//   - [PLValueComparison.ComparisonOperationString]
//   - [PLValueComparison.HasEqualComparisonComponent]
//   - [PLValueComparison.HasGreaterThanComparisonComponent]
//   - [PLValueComparison.HasLessThanComparisonComponent]
//   - [PLValueComparison.HasNilComparisonComponent]
//   - [PLValueComparison.Key]
//   - [PLValueComparison.SqlWhereClause]
//   - [PLValueComparison.Value]
//   - [PLValueComparison.InitWithKeyWithValueWithComparisonOperation]
type PLValueComparison struct {
	objectivec.Object
}

// PLValueComparisonFromID constructs a [PLValueComparison] from an objc.ID.
func PLValueComparisonFromID(id objc.ID) PLValueComparison {
	return PLValueComparison{objectivec.Object{ID: id}}
}

// Ensure PLValueComparison implements IPLValueComparison.
var _ IPLValueComparison = PLValueComparison{}

// An interface definition for the [PLValueComparison] class.
//
// # Methods
//
//   - [IPLValueComparison.ComparisonOperation]
//   - [IPLValueComparison.ComparisonOperationString]
//   - [IPLValueComparison.HasEqualComparisonComponent]
//   - [IPLValueComparison.HasGreaterThanComparisonComponent]
//   - [IPLValueComparison.HasLessThanComparisonComponent]
//   - [IPLValueComparison.HasNilComparisonComponent]
//   - [IPLValueComparison.Key]
//   - [IPLValueComparison.SqlWhereClause]
//   - [IPLValueComparison.Value]
//   - [IPLValueComparison.InitWithKeyWithValueWithComparisonOperation]
type IPLValueComparison interface {
	objectivec.IObject

	// Topic: Methods

	ComparisonOperation() int16
	ComparisonOperationString() string
	HasEqualComparisonComponent() bool
	HasGreaterThanComparisonComponent() bool
	HasLessThanComparisonComponent() bool
	HasNilComparisonComponent() bool
	Key() string
	SqlWhereClause() string
	Value() objectivec.IObject
	InitWithKeyWithValueWithComparisonOperation(key objectivec.IObject, value objectivec.IObject, operation int16) PLValueComparison
}

// Init initializes the instance.
func (p PLValueComparison) Init() PLValueComparison {
	rv := objc.SendIfResponds[PLValueComparison](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLValueComparison) Autorelease() PLValueComparison {
	rv := objc.SendIfResponds[PLValueComparison](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLValueComparison creates a new PLValueComparison instance.
func NewPLValueComparison() PLValueComparison {
	class := getPLValueComparisonClass()
	rv := objc.SendIfResponds[PLValueComparison](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLValueComparisonWithKeyWithValueWithComparisonOperation(key objectivec.IObject, value objectivec.IObject, operation int16) PLValueComparison {
	instance := getPLValueComparisonClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKey:withValue:withComparisonOperation:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLValueComparison{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKey:withValue:withComparisonOperation:"), key, value, operation)
	return PLValueComparisonFromID(rv)
}

func (p PLValueComparison) InitWithKeyWithValueWithComparisonOperation(key objectivec.IObject, value objectivec.IObject, operation int16) PLValueComparison {
	rv := objc.SendIfResponds[PLValueComparison](p.ID, objc.Sel("initWithKey:withValue:withComparisonOperation:"), key, value, operation)
	return rv
}

func (p PLValueComparison) ComparisonOperation() int16 {
	rv := objc.SendIfResponds[int16](p.ID, objc.Sel("comparisonOperation"))
	return rv
}
func (p PLValueComparison) ComparisonOperationString() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("comparisonOperationString"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLValueComparison) HasEqualComparisonComponent() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasEqualComparisonComponent"))
	return rv
}
func (p PLValueComparison) HasGreaterThanComparisonComponent() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasGreaterThanComparisonComponent"))
	return rv
}
func (p PLValueComparison) HasLessThanComparisonComponent() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasLessThanComparisonComponent"))
	return rv
}
func (p PLValueComparison) HasNilComparisonComponent() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasNilComparisonComponent"))
	return rv
}
func (p PLValueComparison) Key() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("key"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLValueComparison) SqlWhereClause() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sqlWhereClause"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLValueComparison) Value() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("value"))
	return objectivec.Object{ID: rv}
}
