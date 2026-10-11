// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLTimeReferenceDynamic] class.
var (
	_PLTimeReferenceDynamicClass     PLTimeReferenceDynamicClass
	_PLTimeReferenceDynamicClassOnce sync.Once
)

func getPLTimeReferenceDynamicClass() PLTimeReferenceDynamicClass {
	_PLTimeReferenceDynamicClassOnce.Do(func() {
		_PLTimeReferenceDynamicClass = PLTimeReferenceDynamicClass{class: objc.GetClass("PLTimeReferenceDynamic")}
	})
	return _PLTimeReferenceDynamicClass
}

// GetPLTimeReferenceDynamicClass returns the class object for PLTimeReferenceDynamic.
func GetPLTimeReferenceDynamicClass() PLTimeReferenceDynamicClass {
	return getPLTimeReferenceDynamicClass()
}

type PLTimeReferenceDynamicClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLTimeReferenceDynamicClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLTimeReferenceDynamicClass) Alloc() PLTimeReferenceDynamic {
	rv := objc.SendIfResponds[PLTimeReferenceDynamic](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLTimeReferenceDynamic.NewOffsetEntryWithCurrentTime]
//   - [PLTimeReferenceDynamic.UnregisterForTimeChangedCallbackWithIdentifier]
//   - [PLTimeReferenceDynamic.RegisterForTimeChangedCallbackWithIdentifierUsingBlock]
//   - [PLTimeReferenceDynamic.RegisterForTimeChangedNotification]
//   - [PLTimeReferenceDynamic.ShouldQueryCurrentTime]
//   - [PLTimeReferenceDynamic.InitializeOffsetHistoryWithEntries]
//   - [PLTimeReferenceDynamic.NotifyTimeChange]
//   - [PLTimeReferenceDynamic.RegisterForClockSetNotification]
//   - [PLTimeReferenceDynamic.CheckForTimeChangeWithCurrentTime]
//   - [PLTimeReferenceDynamic.OffsetHistory]
//   - [PLTimeReferenceDynamic.SetOffsetHistory]
//   - [PLTimeReferenceDynamic.OffsetHistoryHead]
//   - [PLTimeReferenceDynamic.SetOffsetHistoryHead]
//   - [PLTimeReferenceDynamic.PeriodicCurrentTime]
//   - [PLTimeReferenceDynamic.SetPeriodicCurrentTime]
//   - [PLTimeReferenceDynamic.TimeChangeBlocks]
//   - [PLTimeReferenceDynamic.SetTimeChangeBlocks]
//   - [PLTimeReferenceDynamic.TooFarInFutureDistance]
//   - [PLTimeReferenceDynamic.SetTooFarInFutureDistance]
//   - [PLTimeReferenceDynamic.TooFarInPastDistance]
//   - [PLTimeReferenceDynamic.SetTooFarInPastDistance]
//   - [PLTimeReferenceDynamic.LastQueryTime]
//   - [PLTimeReferenceDynamic.SetLastQueryTime]
type PLTimeReferenceDynamic struct {
	PLTimeReference
}

// PLTimeReferenceDynamicFromID constructs a [PLTimeReferenceDynamic] from an objc.ID.
func PLTimeReferenceDynamicFromID(id objc.ID) PLTimeReferenceDynamic {
	return PLTimeReferenceDynamic{PLTimeReference: PLTimeReferenceFromID(id)}
}

// Ensure PLTimeReferenceDynamic implements IPLTimeReferenceDynamic.
var _ IPLTimeReferenceDynamic = PLTimeReferenceDynamic{}

// An interface definition for the [PLTimeReferenceDynamic] class.
//
// # Methods
//
//   - [IPLTimeReferenceDynamic.NewOffsetEntryWithCurrentTime]
//   - [IPLTimeReferenceDynamic.UnregisterForTimeChangedCallbackWithIdentifier]
//   - [IPLTimeReferenceDynamic.RegisterForTimeChangedCallbackWithIdentifierUsingBlock]
//   - [IPLTimeReferenceDynamic.RegisterForTimeChangedNotification]
//   - [IPLTimeReferenceDynamic.ShouldQueryCurrentTime]
//   - [IPLTimeReferenceDynamic.InitializeOffsetHistoryWithEntries]
//   - [IPLTimeReferenceDynamic.NotifyTimeChange]
//   - [IPLTimeReferenceDynamic.RegisterForClockSetNotification]
//   - [IPLTimeReferenceDynamic.CheckForTimeChangeWithCurrentTime]
//   - [IPLTimeReferenceDynamic.OffsetHistory]
//   - [IPLTimeReferenceDynamic.SetOffsetHistory]
//   - [IPLTimeReferenceDynamic.OffsetHistoryHead]
//   - [IPLTimeReferenceDynamic.SetOffsetHistoryHead]
//   - [IPLTimeReferenceDynamic.PeriodicCurrentTime]
//   - [IPLTimeReferenceDynamic.SetPeriodicCurrentTime]
//   - [IPLTimeReferenceDynamic.TimeChangeBlocks]
//   - [IPLTimeReferenceDynamic.SetTimeChangeBlocks]
//   - [IPLTimeReferenceDynamic.TooFarInFutureDistance]
//   - [IPLTimeReferenceDynamic.SetTooFarInFutureDistance]
//   - [IPLTimeReferenceDynamic.TooFarInPastDistance]
//   - [IPLTimeReferenceDynamic.SetTooFarInPastDistance]
//   - [IPLTimeReferenceDynamic.LastQueryTime]
//   - [IPLTimeReferenceDynamic.SetLastQueryTime]
type IPLTimeReferenceDynamic interface {
	IPLTimeReference

	// Topic: Methods

	NewOffsetEntryWithCurrentTime() objectivec.IObject
	UnregisterForTimeChangedCallbackWithIdentifier(identifier objectivec.IObject)
	RegisterForTimeChangedCallbackWithIdentifierUsingBlock(identifier objectivec.IObject, block unsafe.Pointer)
	RegisterForTimeChangedNotification()
	ShouldQueryCurrentTime() bool
	InitializeOffsetHistoryWithEntries(entries objectivec.IObject) PLTimeReferenceDynamic
	NotifyTimeChange(change float64)
	RegisterForClockSetNotification()
	CheckForTimeChangeWithCurrentTime(time objectivec.IObject)
	OffsetHistory() foundation.INSArray
	SetOffsetHistory(value foundation.INSArray)
	OffsetHistoryHead() int
	SetOffsetHistoryHead(value int)
	PeriodicCurrentTime() IPLTimer
	SetPeriodicCurrentTime(value IPLTimer)
	TimeChangeBlocks() foundation.INSDictionary
	SetTimeChangeBlocks(value foundation.INSDictionary)
	TooFarInFutureDistance() float64
	SetTooFarInFutureDistance(value float64)
	TooFarInPastDistance() float64
	SetTooFarInPastDistance(value float64)
	LastQueryTime() foundation.NSDate
	SetLastQueryTime(value foundation.NSDate)
}

// Init initializes the instance.
func (p PLTimeReferenceDynamic) Init() PLTimeReferenceDynamic {
	rv := objc.SendIfResponds[PLTimeReferenceDynamic](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLTimeReferenceDynamic) Autorelease() PLTimeReferenceDynamic {
	rv := objc.SendIfResponds[PLTimeReferenceDynamic](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLTimeReferenceDynamic creates a new PLTimeReferenceDynamic instance.
func NewPLTimeReferenceDynamic() PLTimeReferenceDynamic {
	class := getPLTimeReferenceDynamicClass()
	rv := objc.SendIfResponds[PLTimeReferenceDynamic](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLTimeReferenceDynamicWithTimeManagerEntryDefinitionKeyTimeReferenceType(manager objectivec.IObject, key objectivec.IObject, type_ int64) PLTimeReferenceDynamic {
	instance := getPLTimeReferenceDynamicClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTimeManager:entryDefinitionKey:timeReferenceType:"), manager, key, type_)
	return PLTimeReferenceDynamicFromID(rv)
}

func (p PLTimeReferenceDynamic) NewOffsetEntryWithCurrentTime() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("newOffsetEntryWithCurrentTime"))
	return objectivec.Object{ID: rv}
}
func (p PLTimeReferenceDynamic) UnregisterForTimeChangedCallbackWithIdentifier(identifier objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("unregisterForTimeChangedCallbackWithIdentifier:"), identifier)
}
func (p PLTimeReferenceDynamic) RegisterForTimeChangedCallbackWithIdentifierUsingBlock(identifier objectivec.IObject, block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("registerForTimeChangedCallbackWithIdentifier:usingBlock:"), identifier, block)
}
func (p PLTimeReferenceDynamic) RegisterForTimeChangedNotification() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("registerForTimeChangedNotification"))
}
func (p PLTimeReferenceDynamic) ShouldQueryCurrentTime() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("shouldQueryCurrentTime"))
	return rv
}
func (p PLTimeReferenceDynamic) InitializeOffsetHistoryWithEntries(entries objectivec.IObject) PLTimeReferenceDynamic {
	rv := objc.SendIfResponds[PLTimeReferenceDynamic](p.ID, objc.Sel("initializeOffsetHistoryWithEntries:"), entries)
	return rv
}
func (p PLTimeReferenceDynamic) NotifyTimeChange(change float64) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("notifyTimeChange:"), change)
}
func (p PLTimeReferenceDynamic) RegisterForClockSetNotification() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("registerForClockSetNotification"))
}
func (p PLTimeReferenceDynamic) CheckForTimeChangeWithCurrentTime(time objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("checkForTimeChangeWithCurrentTime:"), time)
}

func (_PLTimeReferenceDynamicClass PLTimeReferenceDynamicClass) NearestDistanceFromDateToRegionWithStartDateAndEndDate(date objectivec.IObject, date2 objectivec.IObject, date3 objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLTimeReferenceDynamicClass.class), objc.Sel("nearestDistanceFromDate:toRegionWithStartDate:andEndDate:"), date, date2, date3)
	return rv
}

func (p PLTimeReferenceDynamic) OffsetHistory() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("offsetHistory"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLTimeReferenceDynamic) SetOffsetHistory(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOffsetHistory:"), value)
}
func (p PLTimeReferenceDynamic) OffsetHistoryHead() int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("offsetHistoryHead"))
	return rv
}
func (p PLTimeReferenceDynamic) SetOffsetHistoryHead(value int) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOffsetHistoryHead:"), value)
}
func (p PLTimeReferenceDynamic) PeriodicCurrentTime() IPLTimer {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("periodicCurrentTime"))
	return PLTimerFromID(objc.ID(rv))
}
func (p PLTimeReferenceDynamic) SetPeriodicCurrentTime(value IPLTimer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPeriodicCurrentTime:"), value)
}
func (p PLTimeReferenceDynamic) TimeChangeBlocks() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("timeChangeBlocks"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLTimeReferenceDynamic) SetTimeChangeBlocks(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTimeChangeBlocks:"), value)
}
func (p PLTimeReferenceDynamic) TooFarInFutureDistance() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("tooFarInFutureDistance"))
	return rv
}
func (p PLTimeReferenceDynamic) SetTooFarInFutureDistance(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTooFarInFutureDistance:"), value)
}
func (p PLTimeReferenceDynamic) TooFarInPastDistance() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("tooFarInPastDistance"))
	return rv
}
func (p PLTimeReferenceDynamic) SetTooFarInPastDistance(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTooFarInPastDistance:"), value)
}
func (p PLTimeReferenceDynamic) LastQueryTime() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("lastQueryTime"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLTimeReferenceDynamic) SetLastQueryTime(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLastQueryTime:"), value)
}
