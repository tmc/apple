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
//   - [SSCAMetalLayerClientResourceUsageInterval.EndMachContinuousTime]
//   - [SSCAMetalLayerClientResourceUsageInterval.DurationSeconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.StartMachContinuousTime]
//   - [SSCAMetalLayerClientResourceUsageInterval.DurationMachContinuousTime]
//   - [SSCAMetalLayerClientResourceUsageInterval.DictionaryRepresentation]
//   - [SSCAMetalLayerClientResourceUsageInterval.DurationMs]
//   - [SSCAMetalLayerClientResourceUsageInterval.JsonDescription]
//   - [SSCAMetalLayerClientResourceUsageInterval.StartMs]
//   - [SSCAMetalLayerClientResourceUsageInterval._hasMemoryLimitHeadroom]
//   - [SSCAMetalLayerClientResourceUsageInterval.DurationNanoseconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.EndMs]
//   - [SSCAMetalLayerClientResourceUsageInterval.EndNanoseconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.EndSeconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.StartNanoseconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.StartSeconds]
//   - [SSCAMetalLayerClientResourceUsageInterval.TimebaseRatio]
//   - [SSCAMetalLayerClientResourceUsageInterval.InitWithStartSnapshotEndSnapshot]
//   - [SSCAMetalLayerClientResourceUsageInterval.StartSnapshot]
//   - [SSCAMetalLayerClientResourceUsageInterval.EndSnapshot]
//   - [SSCAMetalLayerClientResourceUsageInterval.DeltaPhysicalFootprintMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.PeakPhysicalFootprintMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.DeltaPeakPhysicalFootprintMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.DiskReadsMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.DiskReadsMiBPerSec]
//   - [SSCAMetalLayerClientResourceUsageInterval.DiskWritesMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.DiskWritesMiBPerSec]
//   - [SSCAMetalLayerClientResourceUsageInterval.DiskLogicalWritesMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.DiskLogicalWritesMiBPerSec]
//   - [SSCAMetalLayerClientResourceUsageInterval.InstructionCount]
//   - [SSCAMetalLayerClientResourceUsageInterval.InstructionCountPerSec]
//   - [SSCAMetalLayerClientResourceUsageInterval.PCoreInstructionCount]
//   - [SSCAMetalLayerClientResourceUsageInterval.PCoreInstructionCountPerSec]
//   - [SSCAMetalLayerClientResourceUsageInterval.DeltaMemoryLimitHeadroomMiB]
//   - [SSCAMetalLayerClientResourceUsageInterval.Hash]
//   - [SSCAMetalLayerClientResourceUsageInterval.Superclass]
//   - [SSCAMetalLayerClientResourceUsageInterval.Description]
//   - [SSCAMetalLayerClientResourceUsageInterval.DebugDescription]
//   - [SSCAMetalLayerClientResourceUsageInterval.StartDate]
//   - [SSCAMetalLayerClientResourceUsageInterval.EndDate]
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
//   - [ISSCAMetalLayerClientResourceUsageInterval.EndMachContinuousTime]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DurationSeconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.StartMachContinuousTime]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DurationMachContinuousTime]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DictionaryRepresentation]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DurationMs]
//   - [ISSCAMetalLayerClientResourceUsageInterval.JsonDescription]
//   - [ISSCAMetalLayerClientResourceUsageInterval.StartMs]
//   - [ISSCAMetalLayerClientResourceUsageInterval._hasMemoryLimitHeadroom]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DurationNanoseconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.EndMs]
//   - [ISSCAMetalLayerClientResourceUsageInterval.EndNanoseconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.EndSeconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.StartNanoseconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.StartSeconds]
//   - [ISSCAMetalLayerClientResourceUsageInterval.TimebaseRatio]
//   - [ISSCAMetalLayerClientResourceUsageInterval.InitWithStartSnapshotEndSnapshot]
//   - [ISSCAMetalLayerClientResourceUsageInterval.StartSnapshot]
//   - [ISSCAMetalLayerClientResourceUsageInterval.EndSnapshot]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DeltaPhysicalFootprintMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.PeakPhysicalFootprintMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DeltaPeakPhysicalFootprintMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DiskReadsMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DiskReadsMiBPerSec]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DiskWritesMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DiskWritesMiBPerSec]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DiskLogicalWritesMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DiskLogicalWritesMiBPerSec]
//   - [ISSCAMetalLayerClientResourceUsageInterval.InstructionCount]
//   - [ISSCAMetalLayerClientResourceUsageInterval.InstructionCountPerSec]
//   - [ISSCAMetalLayerClientResourceUsageInterval.PCoreInstructionCount]
//   - [ISSCAMetalLayerClientResourceUsageInterval.PCoreInstructionCountPerSec]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DeltaMemoryLimitHeadroomMiB]
//   - [ISSCAMetalLayerClientResourceUsageInterval.Hash]
//   - [ISSCAMetalLayerClientResourceUsageInterval.Superclass]
//   - [ISSCAMetalLayerClientResourceUsageInterval.Description]
//   - [ISSCAMetalLayerClientResourceUsageInterval.DebugDescription]
//   - [ISSCAMetalLayerClientResourceUsageInterval.StartDate]
//   - [ISSCAMetalLayerClientResourceUsageInterval.EndDate]
type ISSCAMetalLayerClientResourceUsageInterval interface {
	objectivec.IObject

	// Topic: Methods

	EndMachContinuousTime() uint64
	DurationSeconds() float32
	StartMachContinuousTime() uint64
	DurationMachContinuousTime() uint64
	DictionaryRepresentation() objectivec.IObject
	DurationMs() float64
	JsonDescription(description uint64) objectivec.IObject
	StartMs() float64
	_hasMemoryLimitHeadroom() bool
	DurationNanoseconds() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	TimebaseRatio() float64
	InitWithStartSnapshotEndSnapshot(snapshot objectivec.IObject, snapshot2 objectivec.IObject) SSCAMetalLayerClientResourceUsageInterval
	StartSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot
	EndSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot
	DeltaPhysicalFootprintMiB() float64
	PeakPhysicalFootprintMiB() float64
	DeltaPeakPhysicalFootprintMiB() float64
	DiskReadsMiB() float64
	DiskReadsMiBPerSec() float64
	DiskWritesMiB() float64
	DiskWritesMiBPerSec() float64
	DiskLogicalWritesMiB() float64
	DiskLogicalWritesMiBPerSec() float64
	InstructionCount() uint64
	InstructionCountPerSec() float64
	PCoreInstructionCount() uint64
	PCoreInstructionCountPerSec() float64
	DeltaMemoryLimitHeadroomMiB() foundation.NSNumber
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
	StartDate() foundation.NSDate
	EndDate() foundation.NSDate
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartSnapshot:endSnapshot:"), snapshot, snapshot2)
	return SSCAMetalLayerClientResourceUsageIntervalFromID(rv)
}

func (s SSCAMetalLayerClientResourceUsageInterval) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientResourceUsageInterval) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientResourceUsageInterval) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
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
func (s SSCAMetalLayerClientResourceUsageInterval) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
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

func (s SSCAMetalLayerClientResourceUsageInterval) StartSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startSnapshot"))
	return SSCAMetalLayerClientResourceUsageSnapshotFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) EndSnapshot() ISSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endSnapshot"))
	return SSCAMetalLayerClientResourceUsageSnapshotFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) DeltaPhysicalFootprintMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("deltaPhysicalFootprintMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) PeakPhysicalFootprintMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("peakPhysicalFootprintMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DeltaPeakPhysicalFootprintMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("deltaPeakPhysicalFootprintMiB"))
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
func (s SSCAMetalLayerClientResourceUsageInterval) DiskLogicalWritesMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskLogicalWritesMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DiskLogicalWritesMiBPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskLogicalWritesMiBPerSec"))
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
func (s SSCAMetalLayerClientResourceUsageInterval) PCoreInstructionCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("pCoreInstructionCount"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) PCoreInstructionCountPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("pCoreInstructionCountPerSec"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) DeltaMemoryLimitHeadroomMiB() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("deltaMemoryLimitHeadroomMiB"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageInterval) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SSCAMetalLayerClientResourceUsageInterval) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientResourceUsageInterval) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientResourceUsageInterval) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageInterval) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
