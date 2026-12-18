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
//   - [VMUVMRegionIdentifier._computeStatistics]
//   - [VMUVMRegionIdentifier._recordRegionsAroundAddressRegionDescriptionOptions]
//   - [VMUVMRegionIdentifier.DescriptionForMallocZoneTotals]
//   - [VMUVMRegionIdentifier.DescriptionForMallocZoneTotalsMemorySizeDivisor]
//   - [VMUVMRegionIdentifier.DescriptionForRange]
//   - [VMUVMRegionIdentifier.DescriptionForRangeOptions]
//   - [VMUVMRegionIdentifier.DescriptionForRegionTotals]
//   - [VMUVMRegionIdentifier.DescriptionForRegionTotalsMemorySizeDivisor]
//   - [VMUVMRegionIdentifier.DescriptionForRegionTotalsWithOptions]
//   - [VMUVMRegionIdentifier.DescriptionOfRegionsAroundAddressOptions]
//   - [VMUVMRegionIdentifier.DescriptionOfRegionsAroundAddressOptionsMaximumLengthMemorySizeDivisor]
//   - [VMUVMRegionIdentifier.DidPhysFootprintDirtyAccounting]
//   - [VMUVMRegionIdentifier.HasFractionalPageSizes]
//   - [VMUVMRegionIdentifier.Ledger]
//   - [VMUVMRegionIdentifier.NonSubmapRegionContainingAddress]
//   - [VMUVMRegionIdentifier.RecordedPhysFootprint]
//   - [VMUVMRegionIdentifier.Regions]
//   - [VMUVMRegionIdentifier.TaskThreadStates]
//   - [VMUVMRegionIdentifier.ZoneNames]
//   - [VMUVMRegionIdentifier.InitWithGraphOptions]
//   - [VMUVMRegionIdentifier.InitWithTask]
//   - [VMUVMRegionIdentifier.InitWithTaskOptions]
//   - [VMUVMRegionIdentifier.InitWithTaskPidOptions]
//   - [VMUVMRegionIdentifier.InitWithVMUTaskOptions]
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
//   - [IVMUVMRegionIdentifier._computeStatistics]
//   - [IVMUVMRegionIdentifier._recordRegionsAroundAddressRegionDescriptionOptions]
//   - [IVMUVMRegionIdentifier.DescriptionForMallocZoneTotals]
//   - [IVMUVMRegionIdentifier.DescriptionForMallocZoneTotalsMemorySizeDivisor]
//   - [IVMUVMRegionIdentifier.DescriptionForRange]
//   - [IVMUVMRegionIdentifier.DescriptionForRangeOptions]
//   - [IVMUVMRegionIdentifier.DescriptionForRegionTotals]
//   - [IVMUVMRegionIdentifier.DescriptionForRegionTotalsMemorySizeDivisor]
//   - [IVMUVMRegionIdentifier.DescriptionForRegionTotalsWithOptions]
//   - [IVMUVMRegionIdentifier.DescriptionOfRegionsAroundAddressOptions]
//   - [IVMUVMRegionIdentifier.DescriptionOfRegionsAroundAddressOptionsMaximumLengthMemorySizeDivisor]
//   - [IVMUVMRegionIdentifier.DidPhysFootprintDirtyAccounting]
//   - [IVMUVMRegionIdentifier.HasFractionalPageSizes]
//   - [IVMUVMRegionIdentifier.Ledger]
//   - [IVMUVMRegionIdentifier.NonSubmapRegionContainingAddress]
//   - [IVMUVMRegionIdentifier.RecordedPhysFootprint]
//   - [IVMUVMRegionIdentifier.Regions]
//   - [IVMUVMRegionIdentifier.TaskThreadStates]
//   - [IVMUVMRegionIdentifier.ZoneNames]
//   - [IVMUVMRegionIdentifier.InitWithGraphOptions]
//   - [IVMUVMRegionIdentifier.InitWithTask]
//   - [IVMUVMRegionIdentifier.InitWithTaskOptions]
//   - [IVMUVMRegionIdentifier.InitWithTaskPidOptions]
//   - [IVMUVMRegionIdentifier.InitWithVMUTaskOptions]
type IVMUVMRegionIdentifier interface {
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
	DescriptionForRegionTotalsWithOptions(options uint64) objectivec.IObject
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
	InitWithGraphOptions(graph objectivec.IObject, options uint64) VMUVMRegionIdentifier
	InitWithTask(task uint32) VMUVMRegionIdentifier
	InitWithTaskOptions(task uint32, options uint64) VMUVMRegionIdentifier
	InitWithTaskPidOptions(task uint32, pid int32, options uint64) VMUVMRegionIdentifier
	InitWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) VMUVMRegionIdentifier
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUVMRegionIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:options:"), graph, options)
	return VMUVMRegionIdentifierFromID(rv)
}

func NewVMUVMRegionIdentifierWithTask(task uint32) VMUVMRegionIdentifier {
	instance := getVMUVMRegionIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUVMRegionIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUVMRegionIdentifierFromID(rv)
}

func NewVMUVMRegionIdentifierWithTaskOptions(task uint32, options uint64) VMUVMRegionIdentifier {
	instance := getVMUVMRegionIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUVMRegionIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:options:"), task, options)
	return VMUVMRegionIdentifierFromID(rv)
}

func NewVMUVMRegionIdentifierWithTaskPidOptions(task uint32, pid int32, options uint64) VMUVMRegionIdentifier {
	instance := getVMUVMRegionIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:pid:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUVMRegionIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:pid:options:"), task, pid, options)
	return VMUVMRegionIdentifierFromID(rv)
}

func NewVMUVMRegionIdentifierWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) VMUVMRegionIdentifier {
	instance := getVMUVMRegionIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMUTask:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUVMRegionIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:options:"), vMUTask, options)
	return VMUVMRegionIdentifierFromID(rv)
}

func (v VMUVMRegionIdentifier) _computeStatistics(statistics unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_computeStatistics:"), statistics)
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
func (v VMUVMRegionIdentifier) DescriptionForMallocZoneTotals(totals uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForMallocZoneTotals:"), totals)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionForMallocZoneTotalsMemorySizeDivisor(totals uint64, divisor uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForMallocZoneTotals:memorySizeDivisor:"), totals, divisor)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionForRange(range_ VMURange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionForRangeOptions(range_ VMURange, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForRange:options:"), range_, options)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionForRegionTotals(totals uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForRegionTotals:"), totals)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionForRegionTotalsMemorySizeDivisor(totals uint64, divisor uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForRegionTotals:memorySizeDivisor:"), totals, divisor)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionForRegionTotalsWithOptions(options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionForRegionTotalsWithOptions:"), options)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionOfRegionsAroundAddressOptions(address uint64, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionOfRegionsAroundAddress:options:"), address, options)
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) DescriptionOfRegionsAroundAddressOptionsMaximumLengthMemorySizeDivisor(address uint64, options uint64, length uint64, divisor uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("descriptionOfRegionsAroundAddress:options:maximumLength:memorySizeDivisor:"), address, options, length, divisor)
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
func (v VMUVMRegionIdentifier) Regions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("regions"))
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) TaskThreadStates() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("taskThreadStates"))
	return objectivec.Object{ID: rv}
}
func (v VMUVMRegionIdentifier) InitWithGraphOptions(graph objectivec.IObject, options uint64) VMUVMRegionIdentifier {
	rv := objc.SendIfResponds[VMUVMRegionIdentifier](v.ID, objc.Sel("initWithGraph:options:"), graph, options)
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
func (v VMUVMRegionIdentifier) InitWithTaskPidOptions(task uint32, pid int32, options uint64) VMUVMRegionIdentifier {
	rv := objc.SendIfResponds[VMUVMRegionIdentifier](v.ID, objc.Sel("initWithTask:pid:options:"), task, pid, options)
	return rv
}
func (v VMUVMRegionIdentifier) InitWithVMUTaskOptions(vMUTask objectivec.IObject, options uint64) VMUVMRegionIdentifier {
	rv := objc.SendIfResponds[VMUVMRegionIdentifier](v.ID, objc.Sel("initWithVMUTask:options:"), vMUTask, options)
	return rv
}

func (_VMUVMRegionIdentifierClass VMUVMRegionIdentifierClass) DescriptionForRangeInSortedRegionsOptions(range_ VMURange, regions objectivec.IObject, options uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VMUVMRegionIdentifierClass.class), objc.Sel("descriptionForRange:inSortedRegions:options:"), range_, regions, options)
	return objectivec.Object{ID: rv}
}

func (v VMUVMRegionIdentifier) DidPhysFootprintDirtyAccounting() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("didPhysFootprintDirtyAccounting"))
	return rv
}
func (v VMUVMRegionIdentifier) Ledger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("ledger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUVMRegionIdentifier) RecordedPhysFootprint() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("recordedPhysFootprint"))
	return rv
}
func (v VMUVMRegionIdentifier) ZoneNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("zoneNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
