// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUVMRegionIdentifier] class.
var (
	_DvtVMUVMRegionIdentifierClass     DvtVMUVMRegionIdentifierClass
	_DvtVMUVMRegionIdentifierClassOnce sync.Once
)

func getDvtVMUVMRegionIdentifierClass() DvtVMUVMRegionIdentifierClass {
	_DvtVMUVMRegionIdentifierClassOnce.Do(func() {
		_DvtVMUVMRegionIdentifierClass = DvtVMUVMRegionIdentifierClass{class: objc.GetClass("DVT_VMUVMRegionIdentifier")}
	})
	return _DvtVMUVMRegionIdentifierClass
}

// GetDvtVMUVMRegionIdentifierClass returns the class object for DVT_VMUVMRegionIdentifier.
func GetDvtVMUVMRegionIdentifierClass() DvtVMUVMRegionIdentifierClass {
	return getDvtVMUVMRegionIdentifierClass()
}

type DvtVMUVMRegionIdentifierClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUVMRegionIdentifierClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUVMRegionIdentifierClass) Alloc() DvtVMUVMRegionIdentifier {
	rv := objc.SendIfResponds[DvtVMUVMRegionIdentifier](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUVMRegionIdentifier._computeStatistics]
//   - [DvtVMUVMRegionIdentifier._recordRegionsAroundAddressRegionDescriptionOptions]
//   - [DvtVMUVMRegionIdentifier.DescriptionForMallocZoneTotals]
//   - [DvtVMUVMRegionIdentifier.DescriptionForMallocZoneTotalsMemorySizeDivisor]
//   - [DvtVMUVMRegionIdentifier.DescriptionForRange]
//   - [DvtVMUVMRegionIdentifier.DescriptionForRangeOptions]
//   - [DvtVMUVMRegionIdentifier.DescriptionForRegionTotals]
//   - [DvtVMUVMRegionIdentifier.DescriptionForRegionTotalsMemorySizeDivisor]
//   - [DvtVMUVMRegionIdentifier.DescriptionOfRegionsAroundAddressOptions]
//   - [DvtVMUVMRegionIdentifier.DescriptionOfRegionsAroundAddressOptionsMaximumLengthMemorySizeDivisor]
//   - [DvtVMUVMRegionIdentifier.DidPhysFootprintDirtyAccounting]
//   - [DvtVMUVMRegionIdentifier.HasFractionalPageSizes]
//   - [DvtVMUVMRegionIdentifier.Ledger]
//   - [DvtVMUVMRegionIdentifier.NonSubmapRegionContainingAddress]
//   - [DvtVMUVMRegionIdentifier.RecordedPhysFootprint]
//   - [DvtVMUVMRegionIdentifier.Regions]
//   - [DvtVMUVMRegionIdentifier.TaskThreadStates]
//   - [DvtVMUVMRegionIdentifier.ZoneNames]
//   - [DvtVMUVMRegionIdentifier.InitWithGraphOptions]
//   - [DvtVMUVMRegionIdentifier.InitWithTask]
//   - [DvtVMUVMRegionIdentifier.InitWithTaskOptions]
//   - [DvtVMUVMRegionIdentifier.InitWithTaskPidOptions]
//   - [DvtVMUVMRegionIdentifier.InitWithVMUTaskOptions]
type DvtVMUVMRegionIdentifier struct {
	objectivec.Object
}

// DvtVMUVMRegionIdentifierFromID constructs a [DvtVMUVMRegionIdentifier] from an objc.ID.
func DvtVMUVMRegionIdentifierFromID(id objc.ID) DvtVMUVMRegionIdentifier {
	return DvtVMUVMRegionIdentifier{objectivec.Object{ID: id}}
}

// DVT_VMUVMRegionIdentifierFromID is an alias for [DvtVMUVMRegionIdentifierFromID] for cross-framework compatibility.
func DVT_VMUVMRegionIdentifierFromID(id objc.ID) DvtVMUVMRegionIdentifier {
	return DvtVMUVMRegionIdentifierFromID(id)
}

// Ensure DvtVMUVMRegionIdentifier implements IDvtVMUVMRegionIdentifier.
var _ IDvtVMUVMRegionIdentifier = DvtVMUVMRegionIdentifier{}

// An interface definition for the [DvtVMUVMRegionIdentifier] class.
//
// # Methods
//
//   - [IDvtVMUVMRegionIdentifier._computeStatistics]
//   - [IDvtVMUVMRegionIdentifier._recordRegionsAroundAddressRegionDescriptionOptions]
//   - [IDvtVMUVMRegionIdentifier.DescriptionForMallocZoneTotals]
//   - [IDvtVMUVMRegionIdentifier.DescriptionForMallocZoneTotalsMemorySizeDivisor]
//   - [IDvtVMUVMRegionIdentifier.DescriptionForRange]
//   - [IDvtVMUVMRegionIdentifier.DescriptionForRangeOptions]
//   - [IDvtVMUVMRegionIdentifier.DescriptionForRegionTotals]
//   - [IDvtVMUVMRegionIdentifier.DescriptionForRegionTotalsMemorySizeDivisor]
//   - [IDvtVMUVMRegionIdentifier.DescriptionOfRegionsAroundAddressOptions]
//   - [IDvtVMUVMRegionIdentifier.DescriptionOfRegionsAroundAddressOptionsMaximumLengthMemorySizeDivisor]
//   - [IDvtVMUVMRegionIdentifier.DidPhysFootprintDirtyAccounting]
//   - [IDvtVMUVMRegionIdentifier.HasFractionalPageSizes]
//   - [IDvtVMUVMRegionIdentifier.Ledger]
//   - [IDvtVMUVMRegionIdentifier.NonSubmapRegionContainingAddress]
//   - [IDvtVMUVMRegionIdentifier.RecordedPhysFootprint]
//   - [IDvtVMUVMRegionIdentifier.Regions]
//   - [IDvtVMUVMRegionIdentifier.TaskThreadStates]
//   - [IDvtVMUVMRegionIdentifier.ZoneNames]
//   - [IDvtVMUVMRegionIdentifier.InitWithGraphOptions]
//   - [IDvtVMUVMRegionIdentifier.InitWithTask]
//   - [IDvtVMUVMRegionIdentifier.InitWithTaskOptions]
//   - [IDvtVMUVMRegionIdentifier.InitWithTaskPidOptions]
//   - [IDvtVMUVMRegionIdentifier.InitWithVMUTaskOptions]
type IDvtVMUVMRegionIdentifier interface {
	objectivec.IObject

	// Topic: Methods

	_computeStatistics(statistics unsafe.Pointer)
	_recordRegionsAroundAddressRegionDescriptionOptions(address uint64, options uint64) bool
	DescriptionForMallocZoneTotals(totals uint64) objectivec.IObject
	DescriptionForMallocZoneTotalsMemorySizeDivisor(totals uint64, divisor uint32) objectivec.IObject
	DescriptionForRange(range_ VMURange) objectivec.IObject
	DescriptionForRangeOptions(range_ VMURange, options uint64) objectivec.IObject
	DescriptionForRegionTotals(totals uint64) objectivec.IObject
	DescriptionForRegionTotalsMemorySizeDivisor(totals uint64, divisor uint32) objectivec.IObject
	DescriptionOfRegionsAroundAddressOptions(address uint64, options uint64) objectivec.IObject
	DescriptionOfRegionsAroundAddressOptionsMaximumLengthMemorySizeDivisor(address uint64, options uint64, length uint64, divisor uint32) objectivec.IObject
	DidPhysFootprintDirtyAccounting() bool
	HasFractionalPageSizes() bool
	Ledger() foundation.INSDictionary
	NonSubmapRegionContainingAddress(address uint64) objectivec.IObject
	RecordedPhysFootprint() bool
	Regions() objectivec.IObject
	TaskThreadStates() objectivec.IObject
	ZoneNames() foundation.INSArray
	InitWithGraphOptions(graph objectivec.IObject, options uint64) DvtVMUVMRegionIdentifier
	InitWithTask(task uint32) DvtVMUVMRegionIdentifier
	InitWithTaskOptions(task uint32, options uint64) DvtVMUVMRegionIdentifier
	InitWithTaskPidOptions(task uint32, pid int32, options uint64) DvtVMUVMRegionIdentifier
	InitWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) DvtVMUVMRegionIdentifier
}

// Init initializes the instance.
func (d DvtVMUVMRegionIdentifier) Init() DvtVMUVMRegionIdentifier {
	rv := objc.SendIfResponds[DvtVMUVMRegionIdentifier](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUVMRegionIdentifier) Autorelease() DvtVMUVMRegionIdentifier {
	rv := objc.SendIfResponds[DvtVMUVMRegionIdentifier](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUVMRegionIdentifier creates a new DvtVMUVMRegionIdentifier instance.
func NewDvtVMUVMRegionIdentifier() DvtVMUVMRegionIdentifier {
	class := getDvtVMUVMRegionIdentifierClass()
	rv := objc.SendIfResponds[DvtVMUVMRegionIdentifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUVMRegionIdentifierWithGraphOptions(graph objectivec.IObject, options uint64) DvtVMUVMRegionIdentifier {
	instance := getDvtVMUVMRegionIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUVMRegionIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:options:"), graph, options)
	return DvtVMUVMRegionIdentifierFromID(rv)
}

func NewDvtVMUVMRegionIdentifierWithTask(task uint32) DvtVMUVMRegionIdentifier {
	instance := getDvtVMUVMRegionIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUVMRegionIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return DvtVMUVMRegionIdentifierFromID(rv)
}

func NewDvtVMUVMRegionIdentifierWithTaskOptions(task uint32, options uint64) DvtVMUVMRegionIdentifier {
	instance := getDvtVMUVMRegionIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUVMRegionIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:options:"), task, options)
	return DvtVMUVMRegionIdentifierFromID(rv)
}

func NewDvtVMUVMRegionIdentifierWithTaskPidOptions(task uint32, pid int32, options uint64) DvtVMUVMRegionIdentifier {
	instance := getDvtVMUVMRegionIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:pid:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUVMRegionIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:pid:options:"), task, pid, options)
	return DvtVMUVMRegionIdentifierFromID(rv)
}

func NewDvtVMUVMRegionIdentifierWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) DvtVMUVMRegionIdentifier {
	instance := getDvtVMUVMRegionIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUVMRegionIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:options:"), vMUTask, options)
	return DvtVMUVMRegionIdentifierFromID(rv)
}

func (d DvtVMUVMRegionIdentifier) _computeStatistics(statistics unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_computeStatistics:"), statistics)
}

// ComputeStatistics is an exported wrapper for the private method _computeStatistics.
func (d DvtVMUVMRegionIdentifier) ComputeStatistics(statistics unsafe.Pointer) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_computeStatistics:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_computeStatistics:"}
		return err
	}
	d._computeStatistics(statistics)
	return nil
}

// CanComputeStatistics reports whether the receiver responds to the private selector _computeStatistics:.
func (d DvtVMUVMRegionIdentifier) CanComputeStatistics() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_computeStatistics:"))
}
func (d DvtVMUVMRegionIdentifier) _recordRegionsAroundAddressRegionDescriptionOptions(address uint64, options uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_recordRegionsAroundAddress:regionDescriptionOptions:"), address, options)
	return rv
}

// RecordRegionsAroundAddressRegionDescriptionOptions is an exported wrapper for the private method _recordRegionsAroundAddressRegionDescriptionOptions.
func (d DvtVMUVMRegionIdentifier) RecordRegionsAroundAddressRegionDescriptionOptions(address uint64, options uint64) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_recordRegionsAroundAddress:regionDescriptionOptions:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_recordRegionsAroundAddress:regionDescriptionOptions:"}
		return false, err
	}
	return d._recordRegionsAroundAddressRegionDescriptionOptions(address, options), nil
}

// CanRecordRegionsAroundAddressRegionDescriptionOptions reports whether the receiver responds to the private selector _recordRegionsAroundAddress:regionDescriptionOptions:.
func (d DvtVMUVMRegionIdentifier) CanRecordRegionsAroundAddressRegionDescriptionOptions() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_recordRegionsAroundAddress:regionDescriptionOptions:"))
}
func (d DvtVMUVMRegionIdentifier) DescriptionForMallocZoneTotals(totals uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionForMallocZoneTotals:"), totals)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegionIdentifier) DescriptionForMallocZoneTotalsMemorySizeDivisor(totals uint64, divisor uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionForMallocZoneTotals:memorySizeDivisor:"), totals, divisor)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegionIdentifier) DescriptionForRange(range_ VMURange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionForRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegionIdentifier) DescriptionForRangeOptions(range_ VMURange, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionForRange:options:"), range_, options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegionIdentifier) DescriptionForRegionTotals(totals uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionForRegionTotals:"), totals)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegionIdentifier) DescriptionForRegionTotalsMemorySizeDivisor(totals uint64, divisor uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionForRegionTotals:memorySizeDivisor:"), totals, divisor)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegionIdentifier) DescriptionOfRegionsAroundAddressOptions(address uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionOfRegionsAroundAddress:options:"), address, options)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegionIdentifier) DescriptionOfRegionsAroundAddressOptionsMaximumLengthMemorySizeDivisor(address uint64, options uint64, length uint64, divisor uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("descriptionOfRegionsAroundAddress:options:maximumLength:memorySizeDivisor:"), address, options, length, divisor)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegionIdentifier) HasFractionalPageSizes() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasFractionalPageSizes"))
	return rv
}
func (d DvtVMUVMRegionIdentifier) NonSubmapRegionContainingAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("nonSubmapRegionContainingAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegionIdentifier) Regions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("regions"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegionIdentifier) TaskThreadStates() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("taskThreadStates"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUVMRegionIdentifier) InitWithGraphOptions(graph objectivec.IObject, options uint64) DvtVMUVMRegionIdentifier {
	rv := objc.SendIfResponds[DvtVMUVMRegionIdentifier](d.ID, objc.Sel("initWithGraph:options:"), graph, options)
	return rv
}
func (d DvtVMUVMRegionIdentifier) InitWithTask(task uint32) DvtVMUVMRegionIdentifier {
	rv := objc.SendIfResponds[DvtVMUVMRegionIdentifier](d.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (d DvtVMUVMRegionIdentifier) InitWithTaskOptions(task uint32, options uint64) DvtVMUVMRegionIdentifier {
	rv := objc.SendIfResponds[DvtVMUVMRegionIdentifier](d.ID, objc.Sel("initWithTask:options:"), task, options)
	return rv
}
func (d DvtVMUVMRegionIdentifier) InitWithTaskPidOptions(task uint32, pid int32, options uint64) DvtVMUVMRegionIdentifier {
	rv := objc.SendIfResponds[DvtVMUVMRegionIdentifier](d.ID, objc.Sel("initWithTask:pid:options:"), task, pid, options)
	return rv
}
func (d DvtVMUVMRegionIdentifier) InitWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) DvtVMUVMRegionIdentifier {
	rv := objc.SendIfResponds[DvtVMUVMRegionIdentifier](d.ID, objc.Sel("initWithVMUTask:options:"), vMUTask, options)
	return rv
}

func (_DvtVMUVMRegionIdentifierClass DvtVMUVMRegionIdentifierClass) DescriptionForRangeInSortedRegionsOptions(range_ VMURange, regions objectivec.IObject, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUVMRegionIdentifierClass.class), objc.Sel("descriptionForRange:inSortedRegions:options:"), range_, regions, options)
	return objectivec.Object{ID: rv}
}

func (d DvtVMUVMRegionIdentifier) DidPhysFootprintDirtyAccounting() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("didPhysFootprintDirtyAccounting"))
	return rv
}
func (d DvtVMUVMRegionIdentifier) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DvtVMUVMRegionIdentifier) RecordedPhysFootprint() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("recordedPhysFootprint"))
	return rv
}
func (d DvtVMUVMRegionIdentifier) ZoneNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("zoneNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
