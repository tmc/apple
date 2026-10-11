// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUVMRegionIdentifier] class.
var (
	_VMUVMRegionIdentifierClass     VMUVMRegionIdentifierClass
	_VMUVMRegionIdentifierClassOnce sync.Once
)

func getVMUVMRegionIdentifierClass() VMUVMRegionIdentifierClass {
	_VMUVMRegionIdentifierClassOnce.Do(func() {
		_VMUVMRegionIdentifierClass = VMUVMRegionIdentifierClass{class: objc.GetClass("VMUVMRegionIdentifier")}
	})
	return _VMUVMRegionIdentifierClass
}

// GetVMUVMRegionIdentifierClass returns the class object for VMUVMRegionIdentifier.
func GetVMUVMRegionIdentifierClass() VMUVMRegionIdentifierClass {
	return getVMUVMRegionIdentifierClass()
}

type VMUVMRegionIdentifierClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUVMRegionIdentifierClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUVMRegionIdentifierClass) Alloc() VMUVMRegionIdentifier {
	rv := objc.SendIfResponds[VMUVMRegionIdentifier](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUVMRegionIdentifier.DescriptionForMallocZoneTotalsMemorySizeDivisor]
//   - [VMUVMRegionIdentifier.DescriptionForRangeOptions]
//   - [VMUVMRegionIdentifier._computeStatistics]
//   - [VMUVMRegionIdentifier.TaskThreadStates]
//   - [VMUVMRegionIdentifier.DescriptionOfRegionsAroundAddressOptions]
//   - [VMUVMRegionIdentifier.Regions]
//   - [VMUVMRegionIdentifier.DescriptionForRange]
//   - [VMUVMRegionIdentifier.ComputedStatisticsForZoneWithName]
//   - [VMUVMRegionIdentifier.DescriptionForRegionTotalsWithOptions]
//   - [VMUVMRegionIdentifier._recordRegionsAroundAddressRegionDescriptionOptions]
//   - [VMUVMRegionIdentifier.DescriptionForRegionTotals]
//   - [VMUVMRegionIdentifier.HasFractionalPageSizes]
//   - [VMUVMRegionIdentifier.NonSubmapRegionContainingAddress]
//   - [VMUVMRegionIdentifier.DescriptionForRegionTotalsMemorySizeDivisor]
//   - [VMUVMRegionIdentifier.DescriptionForMallocZoneTotals]
//   - [VMUVMRegionIdentifier.DescriptionOfRegionsAroundAddressOptionsMaximumLengthMemorySizeDivisor]
//   - [VMUVMRegionIdentifier.InitWithVMUTaskOptions]
//   - [VMUVMRegionIdentifier.InitWithGraphOptions]
//   - [VMUVMRegionIdentifier.InitWithTaskPidOptions]
//   - [VMUVMRegionIdentifier.InitWithTask]
//   - [VMUVMRegionIdentifier.InitWithTaskOptions]
//   - [VMUVMRegionIdentifier.RecordedPhysFootprint]
//   - [VMUVMRegionIdentifier.DidPhysFootprintDirtyAccounting]
//   - [VMUVMRegionIdentifier.Ledger]
//   - [VMUVMRegionIdentifier.ZoneNames]
//   - [VMUVMRegionIdentifier.SummaryStatisticsOfAllZones]
type VMUVMRegionIdentifier struct {
	objectivec.Object
}

// VMUVMRegionIdentifierFromID constructs a [VMUVMRegionIdentifier] from an objc.ID.
func VMUVMRegionIdentifierFromID(id objc.ID) VMUVMRegionIdentifier {
	return VMUVMRegionIdentifier{objectivec.Object{ID: id}}
}

// Ensure VMUVMRegionIdentifier implements IVMUVMRegionIdentifier.
var _ IVMUVMRegionIdentifier = VMUVMRegionIdentifier{}

// An interface definition for the [VMUVMRegionIdentifier] class.
//
// # Methods
//
//   - [IVMUVMRegionIdentifier.DescriptionForMallocZoneTotalsMemorySizeDivisor]
//   - [IVMUVMRegionIdentifier.DescriptionForRangeOptions]
//   - [IVMUVMRegionIdentifier._computeStatistics]
//   - [IVMUVMRegionIdentifier.TaskThreadStates]
//   - [IVMUVMRegionIdentifier.DescriptionOfRegionsAroundAddressOptions]
//   - [IVMUVMRegionIdentifier.Regions]
//   - [IVMUVMRegionIdentifier.DescriptionForRange]
//   - [IVMUVMRegionIdentifier.ComputedStatisticsForZoneWithName]
//   - [IVMUVMRegionIdentifier.DescriptionForRegionTotalsWithOptions]
//   - [IVMUVMRegionIdentifier._recordRegionsAroundAddressRegionDescriptionOptions]
//   - [IVMUVMRegionIdentifier.DescriptionForRegionTotals]
//   - [IVMUVMRegionIdentifier.HasFractionalPageSizes]
//   - [IVMUVMRegionIdentifier.NonSubmapRegionContainingAddress]
//   - [IVMUVMRegionIdentifier.DescriptionForRegionTotalsMemorySizeDivisor]
//   - [IVMUVMRegionIdentifier.DescriptionForMallocZoneTotals]
//   - [IVMUVMRegionIdentifier.DescriptionOfRegionsAroundAddressOptionsMaximumLengthMemorySizeDivisor]
//   - [IVMUVMRegionIdentifier.InitWithVMUTaskOptions]
//   - [IVMUVMRegionIdentifier.InitWithGraphOptions]
//   - [IVMUVMRegionIdentifier.InitWithTaskPidOptions]
//   - [IVMUVMRegionIdentifier.InitWithTask]
//   - [IVMUVMRegionIdentifier.InitWithTaskOptions]
//   - [IVMUVMRegionIdentifier.RecordedPhysFootprint]
//   - [IVMUVMRegionIdentifier.DidPhysFootprintDirtyAccounting]
//   - [IVMUVMRegionIdentifier.Ledger]
//   - [IVMUVMRegionIdentifier.ZoneNames]
//   - [IVMUVMRegionIdentifier.SummaryStatisticsOfAllZones]
type IVMUVMRegionIdentifier interface {
	objectivec.IObject

	// Topic: Methods

	DescriptionForMallocZoneTotalsMemorySizeDivisor(totals uint64, divisor uint32) objectivec.IObject
	DescriptionForRangeOptions(range_ unsafe.Pointer, options uint64) objectivec.IObject
	_computeStatistics(statistics unsafe.Pointer)
	TaskThreadStates() objectivec.IObject
	DescriptionOfRegionsAroundAddressOptions(address uint64, options uint64) objectivec.IObject
	Regions() objectivec.IObject
	DescriptionForRange(range_ unsafe.Pointer) objectivec.IObject
	ComputedStatisticsForZoneWithName(name objectivec.IObject) unsafe.Pointer
	DescriptionForRegionTotalsWithOptions(options uint64) objectivec.IObject
	_recordRegionsAroundAddressRegionDescriptionOptions(address uint64, options uint64) bool
	DescriptionForRegionTotals(totals uint64) objectivec.IObject
	HasFractionalPageSizes() bool
	NonSubmapRegionContainingAddress(address uint64) objectivec.IObject
	DescriptionForRegionTotalsMemorySizeDivisor(totals uint64, divisor uint32) objectivec.IObject
	DescriptionForMallocZoneTotals(totals uint64) objectivec.IObject
	DescriptionOfRegionsAroundAddressOptionsMaximumLengthMemorySizeDivisor(address uint64, options uint64, length uint64, divisor uint32) objectivec.IObject
	InitWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) VMUVMRegionIdentifier
	InitWithGraphOptions(graph objectivec.IObject, options uint64) VMUVMRegionIdentifier
	InitWithTaskPidOptions(task uint32, pid int, options uint64) VMUVMRegionIdentifier
	InitWithTask(task uint32) VMUVMRegionIdentifier
	InitWithTaskOptions(task uint32, options uint64) VMUVMRegionIdentifier
	RecordedPhysFootprint() bool
	DidPhysFootprintDirtyAccounting() bool
	Ledger() foundation.INSDictionary
	ZoneNames() foundation.INSArray
	SummaryStatisticsOfAllZones() unsafe.Pointer
}

// Init initializes the instance.
func (v VMUVMRegionIdentifier) Init() VMUVMRegionIdentifier {
	rv := objc.SendIfResponds[VMUVMRegionIdentifier](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUVMRegionIdentifier) Autorelease() VMUVMRegionIdentifier {
	rv := objc.SendIfResponds[VMUVMRegionIdentifier](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUVMRegionIdentifier creates a new VMUVMRegionIdentifier instance.
func NewVMUVMRegionIdentifier() VMUVMRegionIdentifier {
	class := getVMUVMRegionIdentifierClass()
	rv := objc.SendIfResponds[VMUVMRegionIdentifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUVMRegionIdentifierWithGraphOptions(graph objectivec.IObject, options uint64) VMUVMRegionIdentifier {
	instance := getVMUVMRegionIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:options:"), graph, options)
	return VMUVMRegionIdentifierFromID(rv)
}

func NewVMUVMRegionIdentifierWithTask(task uint32) VMUVMRegionIdentifier {
	instance := getVMUVMRegionIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUVMRegionIdentifierFromID(rv)
}

func NewVMUVMRegionIdentifierWithTaskOptions(task uint32, options uint64) VMUVMRegionIdentifier {
	instance := getVMUVMRegionIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:options:"), task, options)
	return VMUVMRegionIdentifierFromID(rv)
}

func NewVMUVMRegionIdentifierWithTaskPidOptions(task uint32, pid int, options uint64) VMUVMRegionIdentifier {
	instance := getVMUVMRegionIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:pid:options:"), task, pid, options)
	return VMUVMRegionIdentifierFromID(rv)
}

func NewVMUVMRegionIdentifierWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) VMUVMRegionIdentifier {
	instance := getVMUVMRegionIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:options:"), vmutask, options)
	return VMUVMRegionIdentifierFromID(rv)
}

func (v VMUVMRegionIdentifier) DescriptionForMallocZoneTotalsMemorySizeDivisor(totals uint64, divisor uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForMallocZoneTotals:memorySizeDivisor:"), totals, divisor)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionForRangeOptions(range_ unsafe.Pointer, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForRange:options:"), range_, options)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) _computeStatistics(statistics unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_computeStatistics:"), statistics)
}

// ComputeStatistics is an exported wrapper for the private method _computeStatistics.
func (v VMUVMRegionIdentifier) ComputeStatistics(statistics unsafe.Pointer) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_computeStatistics:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_computeStatistics:"}
		return err
	}
	v._computeStatistics(statistics)
	return nil
}

// CanComputeStatistics reports whether the receiver responds to the private selector _computeStatistics:.
func (v VMUVMRegionIdentifier) CanComputeStatistics() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_computeStatistics:"))
}
func (v VMUVMRegionIdentifier) TaskThreadStates() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("taskThreadStates"))
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionOfRegionsAroundAddressOptions(address uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionOfRegionsAroundAddress:options:"), address, options)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) Regions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("regions"))
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionForRange(range_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) ComputedStatisticsForZoneWithName(name objectivec.IObject) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("computedStatisticsForZoneWithName:"), name)
	return rv
}
func (v VMUVMRegionIdentifier) DescriptionForRegionTotalsWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForRegionTotalsWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) _recordRegionsAroundAddressRegionDescriptionOptions(address uint64, options uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_recordRegionsAroundAddress:regionDescriptionOptions:"), address, options)
	return rv
}

// RecordRegionsAroundAddressRegionDescriptionOptions is an exported wrapper for the private method _recordRegionsAroundAddressRegionDescriptionOptions.
func (v VMUVMRegionIdentifier) RecordRegionsAroundAddressRegionDescriptionOptions(address uint64, options uint64) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_recordRegionsAroundAddress:regionDescriptionOptions:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_recordRegionsAroundAddress:regionDescriptionOptions:"}
		return false, err
	}
	return v._recordRegionsAroundAddressRegionDescriptionOptions(address, options), nil
}

// CanRecordRegionsAroundAddressRegionDescriptionOptions reports whether the receiver responds to the private selector _recordRegionsAroundAddress:regionDescriptionOptions:.
func (v VMUVMRegionIdentifier) CanRecordRegionsAroundAddressRegionDescriptionOptions() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_recordRegionsAroundAddress:regionDescriptionOptions:"))
}
func (v VMUVMRegionIdentifier) DescriptionForRegionTotals(totals uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForRegionTotals:"), totals)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) HasFractionalPageSizes() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("hasFractionalPageSizes"))
	return rv
}
func (v VMUVMRegionIdentifier) NonSubmapRegionContainingAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("nonSubmapRegionContainingAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionForRegionTotalsMemorySizeDivisor(totals uint64, divisor uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForRegionTotals:memorySizeDivisor:"), totals, divisor)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionForMallocZoneTotals(totals uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForMallocZoneTotals:"), totals)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionOfRegionsAroundAddressOptionsMaximumLengthMemorySizeDivisor(address uint64, options uint64, length uint64, divisor uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionOfRegionsAroundAddress:options:maximumLength:memorySizeDivisor:"), address, options, length, divisor)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) InitWithVMUTaskOptions(vmutask objectivec.IObject, options uint64) VMUVMRegionIdentifier {
	rv := objc.SendIfResponds[VMUVMRegionIdentifier](v.ID, objc.Sel("initWithVMUTask:options:"), vmutask, options)
	return rv
}
func (v VMUVMRegionIdentifier) InitWithGraphOptions(graph objectivec.IObject, options uint64) VMUVMRegionIdentifier {
	rv := objc.SendIfResponds[VMUVMRegionIdentifier](v.ID, objc.Sel("initWithGraph:options:"), graph, options)
	return rv
}
func (v VMUVMRegionIdentifier) InitWithTaskPidOptions(task uint32, pid int, options uint64) VMUVMRegionIdentifier {
	rv := objc.SendIfResponds[VMUVMRegionIdentifier](v.ID, objc.Sel("initWithTask:pid:options:"), task, pid, options)
	return rv
}
func (v VMUVMRegionIdentifier) InitWithTask(task uint32) VMUVMRegionIdentifier {
	rv := objc.SendIfResponds[VMUVMRegionIdentifier](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (v VMUVMRegionIdentifier) InitWithTaskOptions(task uint32, options uint64) VMUVMRegionIdentifier {
	rv := objc.SendIfResponds[VMUVMRegionIdentifier](v.ID, objc.Sel("initWithTask:options:"), task, options)
	return rv
}

func (_VMUVMRegionIdentifierClass VMUVMRegionIdentifierClass) DescriptionForRangeInSortedRegionsOptions(range_ unsafe.Pointer, regions objectivec.IObject, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUVMRegionIdentifierClass.class), objc.Sel("descriptionForRange:inSortedRegions:options:"), range_, regions, options)
	return objectivec.Object{ID: rv}
}

func (v VMUVMRegionIdentifier) RecordedPhysFootprint() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("recordedPhysFootprint"))
	return rv
}
func (v VMUVMRegionIdentifier) DidPhysFootprintDirtyAccounting() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("didPhysFootprintDirtyAccounting"))
	return rv
}
func (v VMUVMRegionIdentifier) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUVMRegionIdentifier) ZoneNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (v VMUVMRegionIdentifier) SummaryStatisticsOfAllZones() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("summaryStatisticsOfAllZones"))
	return rv
}
