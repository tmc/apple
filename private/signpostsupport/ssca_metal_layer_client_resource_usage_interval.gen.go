// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMetalLayerClientResourceUsageInterval] class.
var (
	_SSCAMetalLayerClientResourceUsageIntervalClass     SSCAMetalLayerClientResourceUsageIntervalClass
	_SSCAMetalLayerClientResourceUsageIntervalClassOnce sync.Once
)

func getSSCAMetalLayerClientResourceUsageIntervalClass() SSCAMetalLayerClientResourceUsageIntervalClass {
	_SSCAMetalLayerClientResourceUsageIntervalClassOnce.Do(func() {
		_SSCAMetalLayerClientResourceUsageIntervalClass = SSCAMetalLayerClientResourceUsageIntervalClass{class: objc.GetClass("SSCAMetalLayerClientResourceUsageInterval")}
	})
	return _SSCAMetalLayerClientResourceUsageIntervalClass
}

// GetSSCAMetalLayerClientResourceUsageIntervalClass returns the class object for SSCAMetalLayerClientResourceUsageInterval.
func GetSSCAMetalLayerClientResourceUsageIntervalClass() SSCAMetalLayerClientResourceUsageIntervalClass {
	return getSSCAMetalLayerClientResourceUsageIntervalClass()
}

type SSCAMetalLayerClientResourceUsageIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMetalLayerClientResourceUsageIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMetalLayerClientResourceUsageIntervalClass) Alloc() SSCAMetalLayerClientResourceUsageInterval {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMetalLayerClientResourceUsageInterval._hasMemoryLimitHeadroom]
//   - [SSCAMetalLayerClientResourceUsageInterval._hasMetalDeviceAllocatedSize]
//   - [SSCAMetalLayerClientResourceUsageInterval._optionalTimePercent]
//   - [SSCAMetalLayerClientResourceUsageInterval.Cycles]
//   - [SSCAMetalLayerClientResourceUsageInterval.CyclesPerSec]
//   - [SSCAMetalLayerClientResourceUsageInterval.DeltaMemoryLimitHeadroomMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.DeltaMetalDeviceAllocatedSizeMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.DeltaPeakPhysicalFootprintMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.DeltaPhysicalFootprintMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.DictionaryRepresentation]
//   - [SSCAMetalLayerClientResourceUsageInterval.DiskLogicalWritesMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.DiskLogicalWritesMiBPerSec]
//   - [SSCAMetalLayerClientResourceUsageInterval.DiskReadsMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.DiskReadsMiBPerSec]
//   - [SSCAMetalLayerClientResourceUsageInterval.DiskWritesMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.DiskWritesMiBPerSec]
//   - [SSCAMetalLayerClientResourceUsageInterval.DurationMachContinuousTime]
//   - [SSCAMetalLayerClientResourceUsageInterval.DurationMs]
//   - [SSCAMetalLayerClientResourceUsageInterval.DurationNanoseconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.DurationSeconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.EndDate]
//   - [SSCAMetalLayerClientResourceUsageInterval.EndMachContinuousTime]
//   - [SSCAMetalLayerClientResourceUsageInterval.EndMs]
//   - [SSCAMetalLayerClientResourceUsageInterval.EndNanoseconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.EndSeconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.EndSnapshot]
//   - [SSCAMetalLayerClientResourceUsageInterval.InstructionCount]
//   - [SSCAMetalLayerClientResourceUsageInterval.InstructionCountPerSec]
//   - [SSCAMetalLayerClientResourceUsageInterval.JsonDescription]
//   - [SSCAMetalLayerClientResourceUsageInterval.PCoreCycles]
//   - [SSCAMetalLayerClientResourceUsageInterval.PCoreCyclesPerSec]
//   - [SSCAMetalLayerClientResourceUsageInterval.PCoreInstructionCount]
//   - [SSCAMetalLayerClientResourceUsageInterval.PCoreInstructionCountPerSec]
//   - [SSCAMetalLayerClientResourceUsageInterval.PCoreSysTimePercent]
//   - [SSCAMetalLayerClientResourceUsageInterval.PCoreSysTimeSeconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.PCoreUserTimePercent]
//   - [SSCAMetalLayerClientResourceUsageInterval.PCoreUserTimeSeconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.PeakPhysicalFootprintMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.StartDate]
//   - [SSCAMetalLayerClientResourceUsageInterval.StartMachContinuousTime]
//   - [SSCAMetalLayerClientResourceUsageInterval.StartMs]
//   - [SSCAMetalLayerClientResourceUsageInterval.StartNanoseconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.StartSeconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.StartSnapshot]
//   - [SSCAMetalLayerClientResourceUsageInterval.SysTimePercent]
//   - [SSCAMetalLayerClientResourceUsageInterval.SysTimeSeconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.TimebaseRatio]
//   - [SSCAMetalLayerClientResourceUsageInterval.UserTimePercent]
//   - [SSCAMetalLayerClientResourceUsageInterval.UserTimeSeconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.InitWithStartSnapshotEndSnapshot]
//   - [SSCAMetalLayerClientResourceUsageInterval.DebugDescription]
//   - [SSCAMetalLayerClientResourceUsageInterval.Description]
//   - [SSCAMetalLayerClientResourceUsageInterval.Hash]
//   - [SSCAMetalLayerClientResourceUsageInterval.Superclass]
type SSCAMetalLayerClientResourceUsageInterval struct {
	objectivec.Object
}

// SSCAMetalLayerClientResourceUsageIntervalFromID constructs a [SSCAMetalLayerClientResourceUsageInterval] from an objc.ID.
func SSCAMetalLayerClientResourceUsageIntervalFromID(id objc.ID) SSCAMetalLayerClientResourceUsageInterval {
	return SSCAMetalLayerClientResourceUsageInterval{objectivec.Object{ID: id}}
}

// Ensure SSCAMetalLayerClientResourceUsageInterval implements ISSCAMetalLayerClientResourceUsageInterval.
var _ ISSCAMetalLayerClientResourceUsageInterval = SSCAMetalLayerClientResourceUsageInterval{}

// An interface definition for the [SSCAMetalLayerClientResourceUsageInterval] class.
//
// # Methods
//
//   - [ISSCAMetalLayerClientResourceUsageInterval._hasMemoryLimitHeadroom]
//   - [ISSCAMetalLayerClientResourceUsageInterval._hasMetalDeviceAllocatedSize]
//   - [ISSCAMetalLayerClientResourceUsageInterval._optionalTimePercent]
//   - [ISSCAMetalLayerClientResourceUsageInterval.Cycles]
//   - [ISSCAMetalLayerClientResourceUsageInterval.CyclesPerSec]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DeltaMemoryLimitHeadroomMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DeltaMetalDeviceAllocatedSizeMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DeltaPeakPhysicalFootprintMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DeltaPhysicalFootprintMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DictionaryRepresentation]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DiskLogicalWritesMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DiskLogicalWritesMiBPerSec]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DiskReadsMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DiskReadsMiBPerSec]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DiskWritesMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DiskWritesMiBPerSec]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DurationMachContinuousTime]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DurationMs]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DurationNanoseconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DurationSeconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.EndDate]
//   - [ISSCAMetalLayerClientResourceUsageInterval.EndMachContinuousTime]
//   - [ISSCAMetalLayerClientResourceUsageInterval.EndMs]
//   - [ISSCAMetalLayerClientResourceUsageInterval.EndNanoseconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.EndSeconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.EndSnapshot]
//   - [ISSCAMetalLayerClientResourceUsageInterval.InstructionCount]
//   - [ISSCAMetalLayerClientResourceUsageInterval.InstructionCountPerSec]
//   - [ISSCAMetalLayerClientResourceUsageInterval.JsonDescription]
//   - [ISSCAMetalLayerClientResourceUsageInterval.PCoreCycles]
//   - [ISSCAMetalLayerClientResourceUsageInterval.PCoreCyclesPerSec]
//   - [ISSCAMetalLayerClientResourceUsageInterval.PCoreInstructionCount]
//   - [ISSCAMetalLayerClientResourceUsageInterval.PCoreInstructionCountPerSec]
//   - [ISSCAMetalLayerClientResourceUsageInterval.PCoreSysTimePercent]
//   - [ISSCAMetalLayerClientResourceUsageInterval.PCoreSysTimeSeconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.PCoreUserTimePercent]
//   - [ISSCAMetalLayerClientResourceUsageInterval.PCoreUserTimeSeconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.PeakPhysicalFootprintMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.StartDate]
//   - [ISSCAMetalLayerClientResourceUsageInterval.StartMachContinuousTime]
//   - [ISSCAMetalLayerClientResourceUsageInterval.StartMs]
//   - [ISSCAMetalLayerClientResourceUsageInterval.StartNanoseconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.StartSeconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.StartSnapshot]
//   - [ISSCAMetalLayerClientResourceUsageInterval.SysTimePercent]
//   - [ISSCAMetalLayerClientResourceUsageInterval.SysTimeSeconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.TimebaseRatio]
//   - [ISSCAMetalLayerClientResourceUsageInterval.UserTimePercent]
//   - [ISSCAMetalLayerClientResourceUsageInterval.UserTimeSeconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.InitWithStartSnapshotEndSnapshot]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DebugDescription]
//   - [ISSCAMetalLayerClientResourceUsageInterval.Description]
//   - [ISSCAMetalLayerClientResourceUsageInterval.Hash]
//   - [ISSCAMetalLayerClientResourceUsageInterval.Superclass]
type ISSCAMetalLayerClientResourceUsageInterval interface {
	objectivec.IObject

	// Topic: Methods

	_hasMemoryLimitHeadroom() bool
	_hasMetalDeviceAllocatedSize() bool
	_optionalTimePercent(percent objectivec.IObject) objectivec.IObject
	Cycles() foundation.NSNumber
	CyclesPerSec() foundation.NSNumber
	DeltaMemoryLimitHeadroomMiB() foundation.NSNumber
	DeltaMetalDeviceAllocatedSizeMiB() foundation.NSNumber
	DeltaPeakPhysicalFootprintMiB() float64
	DeltaPhysicalFootprintMiB() float64
	DictionaryRepresentation() objectivec.IObject
	DiskLogicalWritesMiB() float64
	DiskLogicalWritesMiBPerSec() float64
	DiskReadsMiB() float64
	DiskReadsMiBPerSec() float64
	DiskWritesMiB() float64
	DiskWritesMiBPerSec() float64
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EndDate() foundation.NSDate
	EndMachContinuousTime() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	EndSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot
	InstructionCount() uint64
	InstructionCountPerSec() float64
	JsonDescription(description uint64) objectivec.IObject
	PCoreCycles() foundation.NSNumber
	PCoreCyclesPerSec() foundation.NSNumber
	PCoreInstructionCount() uint64
	PCoreInstructionCountPerSec() float64
	PCoreSysTimePercent() foundation.NSNumber
	PCoreSysTimeSeconds() foundation.NSNumber
	PCoreUserTimePercent() foundation.NSNumber
	PCoreUserTimeSeconds() foundation.NSNumber
	PeakPhysicalFootprintMiB() float64
	StartDate() foundation.NSDate
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	StartSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot
	SysTimePercent() foundation.NSNumber
	SysTimeSeconds() foundation.NSNumber
	TimebaseRatio() float64
	UserTimePercent() foundation.NSNumber
	UserTimeSeconds() foundation.NSNumber
	InitWithStartSnapshotEndSnapshot(snapshot objectivec.IObject, snapshot2 objectivec.IObject) SSCAMetalLayerClientResourceUsageInterval
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSCAMetalLayerClientResourceUsageInterval) Init() SSCAMetalLayerClientResourceUsageInterval {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMetalLayerClientResourceUsageInterval) Autorelease() SSCAMetalLayerClientResourceUsageInterval {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMetalLayerClientResourceUsageInterval creates a new SSCAMetalLayerClientResourceUsageInterval instance.
func NewSSCAMetalLayerClientResourceUsageInterval() SSCAMetalLayerClientResourceUsageInterval {
	class := getSSCAMetalLayerClientResourceUsageIntervalClass()
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMetalLayerClientResourceUsageIntervalWithStartSnapshotEndSnapshot(snapshot objectivec.IObject, snapshot2 objectivec.IObject) SSCAMetalLayerClientResourceUsageInterval {
	instance := getSSCAMetalLayerClientResourceUsageIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartSnapshot:endSnapshot:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerClientResourceUsageInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartSnapshot:endSnapshot:"), snapshot, snapshot2)
	return SSCAMetalLayerClientResourceUsageIntervalFromID(rv)
}

func (s SSCAMetalLayerClientResourceUsageInterval) _hasMemoryLimitHeadroom() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasMemoryLimitHeadroom"))
	return rv
}

// HasMemoryLimitHeadroom is an exported wrapper for the private method _hasMemoryLimitHeadroom.
func (s SSCAMetalLayerClientResourceUsageInterval) HasMemoryLimitHeadroom() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasMemoryLimitHeadroom")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasMemoryLimitHeadroom"}
		return false, err
	}
	return s._hasMemoryLimitHeadroom(), nil
}

// CanHasMemoryLimitHeadroom reports whether the receiver responds to the private selector _hasMemoryLimitHeadroom.
func (s SSCAMetalLayerClientResourceUsageInterval) CanHasMemoryLimitHeadroom() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasMemoryLimitHeadroom"))
}
func (s SSCAMetalLayerClientResourceUsageInterval) _hasMetalDeviceAllocatedSize() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasMetalDeviceAllocatedSize"))
	return rv
}

// HasMetalDeviceAllocatedSize is an exported wrapper for the private method _hasMetalDeviceAllocatedSize.
func (s SSCAMetalLayerClientResourceUsageInterval) HasMetalDeviceAllocatedSize() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasMetalDeviceAllocatedSize")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hasMetalDeviceAllocatedSize"}
		return false, err
	}
	return s._hasMetalDeviceAllocatedSize(), nil
}

// CanHasMetalDeviceAllocatedSize reports whether the receiver responds to the private selector _hasMetalDeviceAllocatedSize.
func (s SSCAMetalLayerClientResourceUsageInterval) CanHasMetalDeviceAllocatedSize() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasMetalDeviceAllocatedSize"))
}
func (s SSCAMetalLayerClientResourceUsageInterval) _optionalTimePercent(percent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_optionalTimePercent:"), percent)
	return objectivec.Object{ID: rv}
}

// OptionalTimePercent is an exported wrapper for the private method _optionalTimePercent.
func (s SSCAMetalLayerClientResourceUsageInterval) OptionalTimePercent(percent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_optionalTimePercent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_optionalTimePercent:"}
		return nil, err
	}
	return s._optionalTimePercent(percent), nil
}

// CanOptionalTimePercent reports whether the receiver responds to the private selector _optionalTimePercent:.
func (s SSCAMetalLayerClientResourceUsageInterval) CanOptionalTimePercent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_optionalTimePercent:"))
}
func (s SSCAMetalLayerClientResourceUsageInterval) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientResourceUsageInterval) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientResourceUsageInterval) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) InitWithStartSnapshotEndSnapshot(snapshot objectivec.IObject, snapshot2 objectivec.IObject) SSCAMetalLayerClientResourceUsageInterval {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageInterval](s.ID, objc.Sel("initWithStartSnapshot:endSnapshot:"), snapshot, snapshot2)
	return rv
}

func (s SSCAMetalLayerClientResourceUsageInterval) Cycles() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cycles"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) CyclesPerSec() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cyclesPerSec"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientResourceUsageInterval) DeltaMemoryLimitHeadroomMiB() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("deltaMemoryLimitHeadroomMiB"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) DeltaMetalDeviceAllocatedSizeMiB() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("deltaMetalDeviceAllocatedSizeMiB"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) DeltaPeakPhysicalFootprintMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("deltaPeakPhysicalFootprintMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DeltaPhysicalFootprintMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("deltaPhysicalFootprintMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientResourceUsageInterval) DiskLogicalWritesMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskLogicalWritesMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DiskLogicalWritesMiBPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskLogicalWritesMiBPerSec"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DiskReadsMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskReadsMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DiskReadsMiBPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskReadsMiBPerSec"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DiskWritesMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskWritesMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DiskWritesMiBPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskWritesMiBPerSec"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) EndSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endSnapshot"))
	return SSCAMetalLayerClientResourceUsageSnapshotFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) InstructionCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("instructionCount"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) InstructionCountPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("instructionCountPerSec"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) PCoreCycles() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pCoreCycles"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) PCoreCyclesPerSec() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pCoreCyclesPerSec"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) PCoreInstructionCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("pCoreInstructionCount"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) PCoreInstructionCountPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("pCoreInstructionCountPerSec"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) PCoreSysTimePercent() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pCoreSysTimePercent"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) PCoreSysTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pCoreSysTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) PCoreUserTimePercent() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pCoreUserTimePercent"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) PCoreUserTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pCoreUserTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) PeakPhysicalFootprintMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("peakPhysicalFootprintMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) StartSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startSnapshot"))
	return SSCAMetalLayerClientResourceUsageSnapshotFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) SysTimePercent() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("sysTimePercent"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) SysTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("sysTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) UserTimePercent() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("userTimePercent"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) UserTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("userTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
