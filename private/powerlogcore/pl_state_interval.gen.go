// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLStateInterval] class.
var (
	_PLStateIntervalClass     PLStateIntervalClass
	_PLStateIntervalClassOnce sync.Once
)

func getPLStateIntervalClass() PLStateIntervalClass {
	_PLStateIntervalClassOnce.Do(func() {
		_PLStateIntervalClass = PLStateIntervalClass{class: objc.GetClass("PLStateInterval")}
	})
	return _PLStateIntervalClass
}

// GetPLStateIntervalClass returns the class object for PLStateInterval.
func GetPLStateIntervalClass() PLStateIntervalClass {
	return getPLStateIntervalClass()
}

type PLStateIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLStateIntervalClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLStateIntervalClass) Alloc() PLStateInterval {
	rv := objc.SendIfResponds[PLStateInterval](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLStateInterval.AggregationKey]
//   - [PLStateInterval.BundleID]
//   - [PLStateInterval.BundleIDResolved]
//   - [PLStateInterval.Domain]
//   - [PLStateInterval.DurationMs]
//   - [PLStateInterval.DurationSeconds]
//   - [PLStateInterval.EndDate]
//   - [PLStateInterval.IntervalWithResolvedBundleID]
//   - [PLStateInterval.Label]
//   - [PLStateInterval.Pid]
//   - [PLStateInterval.ProcessImagePath]
//   - [PLStateInterval.ProcessImageUUID]
//   - [PLStateInterval.ProcessName]
//   - [PLStateInterval.StableState]
//   - [PLStateInterval.StartDate]
//   - [PLStateInterval.ToDictionary]
//   - [PLStateInterval.InitWithDomainLabelBundleIDBundleIDResolvedProcessNameDurationMsStartDateEndDateStableStatePidProcessImageUUIDProcessImagePath]
type PLStateInterval struct {
	objectivec.Object
}

// PLStateIntervalFromID constructs a [PLStateInterval] from an objc.ID.
func PLStateIntervalFromID(id objc.ID) PLStateInterval {
	return PLStateInterval{objectivec.Object{ID: id}}
}

// Ensure PLStateInterval implements IPLStateInterval.
var _ IPLStateInterval = PLStateInterval{}

// An interface definition for the [PLStateInterval] class.
//
// # Methods
//
//   - [IPLStateInterval.AggregationKey]
//   - [IPLStateInterval.BundleID]
//   - [IPLStateInterval.BundleIDResolved]
//   - [IPLStateInterval.Domain]
//   - [IPLStateInterval.DurationMs]
//   - [IPLStateInterval.DurationSeconds]
//   - [IPLStateInterval.EndDate]
//   - [IPLStateInterval.IntervalWithResolvedBundleID]
//   - [IPLStateInterval.Label]
//   - [IPLStateInterval.Pid]
//   - [IPLStateInterval.ProcessImagePath]
//   - [IPLStateInterval.ProcessImageUUID]
//   - [IPLStateInterval.ProcessName]
//   - [IPLStateInterval.StableState]
//   - [IPLStateInterval.StartDate]
//   - [IPLStateInterval.ToDictionary]
//   - [IPLStateInterval.InitWithDomainLabelBundleIDBundleIDResolvedProcessNameDurationMsStartDateEndDateStableStatePidProcessImageUUIDProcessImagePath]
type IPLStateInterval interface {
	objectivec.IObject

	// Topic: Methods

	AggregationKey() string
	BundleID() string
	BundleIDResolved() bool
	Domain() string
	DurationMs() float64
	DurationSeconds() float64
	EndDate() foundation.NSDate
	IntervalWithResolvedBundleID(id objectivec.IObject) objectivec.IObject
	Label() string
	Pid() int32
	ProcessImagePath() string
	ProcessImageUUID() string
	ProcessName() string
	StableState() foundation.INSDictionary
	StartDate() foundation.NSDate
	ToDictionary() objectivec.IObject
	InitWithDomainLabelBundleIDBundleIDResolvedProcessNameDurationMsStartDateEndDateStableStatePidProcessImageUUIDProcessImagePath(domain objectivec.IObject, label objectivec.IObject, id objectivec.IObject, iDResolved bool, name objectivec.IObject, ms float64, date objectivec.IObject, date2 objectivec.IObject, state objectivec.IObject, pid int32, uuid objectivec.IObject, path objectivec.IObject) PLStateInterval
}

// Init initializes the instance.
func (p PLStateInterval) Init() PLStateInterval {
	rv := objc.SendIfResponds[PLStateInterval](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLStateInterval) Autorelease() PLStateInterval {
	rv := objc.SendIfResponds[PLStateInterval](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLStateInterval creates a new PLStateInterval instance.
func NewPLStateInterval() PLStateInterval {
	class := getPLStateIntervalClass()
	rv := objc.SendIfResponds[PLStateInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLStateIntervalWithDomainLabelBundleIDBundleIDResolvedProcessNameDurationMsStartDateEndDateStableStatePidProcessImageUUIDProcessImagePath(domain objectivec.IObject, label objectivec.IObject, id objectivec.IObject, iDResolved bool, name objectivec.IObject, ms float64, date objectivec.IObject, date2 objectivec.IObject, state objectivec.IObject, pid int32, uuid objectivec.IObject, path objectivec.IObject) PLStateInterval {
	instance := getPLStateIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDomain:label:bundleID:bundleIDResolved:processName:durationMs:startDate:endDate:stableState:pid:processImageUUID:processImagePath:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLStateInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDomain:label:bundleID:bundleIDResolved:processName:durationMs:startDate:endDate:stableState:pid:processImageUUID:processImagePath:"), domain, label, id, iDResolved, name, ms, date, date2, state, pid, uuid, path)
	return PLStateIntervalFromID(rv)
}

func (p PLStateInterval) IntervalWithResolvedBundleID(id objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("intervalWithResolvedBundleID:"), id)
	return objectivec.Object{ID: rv}
}
func (p PLStateInterval) ToDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("toDictionary"))
	return objectivec.Object{ID: rv}
}
func (p PLStateInterval) InitWithDomainLabelBundleIDBundleIDResolvedProcessNameDurationMsStartDateEndDateStableStatePidProcessImageUUIDProcessImagePath(domain objectivec.IObject, label objectivec.IObject, id objectivec.IObject, iDResolved bool, name objectivec.IObject, ms float64, date objectivec.IObject, date2 objectivec.IObject, state objectivec.IObject, pid int32, uuid objectivec.IObject, path objectivec.IObject) PLStateInterval {
	rv := objc.SendIfResponds[PLStateInterval](p.ID, objc.Sel("initWithDomain:label:bundleID:bundleIDResolved:processName:durationMs:startDate:endDate:stableState:pid:processImageUUID:processImagePath:"), domain, label, id, iDResolved, name, ms, date, date2, state, pid, uuid, path)
	return rv
}

func (_PLStateIntervalClass PLStateIntervalClass) IntervalFromDictionary(dictionary objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLStateIntervalClass.class), objc.Sel("intervalFromDictionary:"), dictionary)
	return objectivec.Object{ID: rv}
}

func (p PLStateInterval) AggregationKey() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("aggregationKey"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLStateInterval) BundleID() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("bundleID"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLStateInterval) BundleIDResolved() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("bundleIDResolved"))
	return rv
}
func (p PLStateInterval) Domain() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("domain"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLStateInterval) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("durationMs"))
	return rv
}
func (p PLStateInterval) DurationSeconds() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("durationSeconds"))
	return rv
}
func (p PLStateInterval) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLStateInterval) Label() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLStateInterval) Pid() int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("pid"))
	return rv
}
func (p PLStateInterval) ProcessImagePath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("processImagePath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLStateInterval) ProcessImageUUID() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("processImageUUID"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLStateInterval) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLStateInterval) StableState() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stableState"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLStateInterval) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
