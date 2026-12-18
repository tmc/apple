// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMetalLayerClientResourceUsageSnapshot] class.
var (
	_SSCAMetalLayerClientResourceUsageSnapshotClass     SSCAMetalLayerClientResourceUsageSnapshotClass
	_SSCAMetalLayerClientResourceUsageSnapshotClassOnce sync.Once
)

func getSSCAMetalLayerClientResourceUsageSnapshotClass() SSCAMetalLayerClientResourceUsageSnapshotClass {
	_SSCAMetalLayerClientResourceUsageSnapshotClassOnce.Do(func() {
		_SSCAMetalLayerClientResourceUsageSnapshotClass = SSCAMetalLayerClientResourceUsageSnapshotClass{class: objc.GetClass("SSCAMetalLayerClientResourceUsageSnapshot")}
	})
	return _SSCAMetalLayerClientResourceUsageSnapshotClass
}

// GetSSCAMetalLayerClientResourceUsageSnapshotClass returns the class object for SSCAMetalLayerClientResourceUsageSnapshot.
func GetSSCAMetalLayerClientResourceUsageSnapshotClass() SSCAMetalLayerClientResourceUsageSnapshotClass {
	return getSSCAMetalLayerClientResourceUsageSnapshotClass()
}

type SSCAMetalLayerClientResourceUsageSnapshotClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMetalLayerClientResourceUsageSnapshotClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMetalLayerClientResourceUsageSnapshotClass) Alloc() SSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageSnapshot](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMetalLayerClientResourceUsageSnapshot.DictionaryRepresentation]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.JsonDescription]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.MemoryLimitHeadroomMiB]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.MetalDeviceAllocatedSizeMiB]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.PeakPhysicalFootprintMiB]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.PhysicalFootprintMiB]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.SnapshotDate]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.SnapshotMCT]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.TimebaseRatio]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.TotalCycles]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.TotalDiskLogicalWritesMiB]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.TotalDiskReadsMiB]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.TotalDiskWritesMiB]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.TotalInstructionCount]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.TotalPCoreSysTimeSeconds]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.TotalPCoreUserTimeSeconds]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.TotalPcoreCycles]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.TotalPcoreInstructionCount]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.TotalSysTimeSeconds]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.TotalUserTimeSeconds]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.InitWithPhysicalFootprintMiBPeakPhysicalFootprintTotalDiskReadsTotalDiskWritesTotalDiskLogicalWritesTotalInstructionCountTotalPcoreInstructionCountDateMctOptionalMemoryLimitHeadroomOptionalMetalDeviceAllocatedSizeTimebaseRatio]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.InitWithSnapshotEvent]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.DebugDescription]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.Description]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.Hash]
//   - [SSCAMetalLayerClientResourceUsageSnapshot.Superclass]
type SSCAMetalLayerClientResourceUsageSnapshot struct {
	objectivec.Object
}

// SSCAMetalLayerClientResourceUsageSnapshotFromID constructs a [SSCAMetalLayerClientResourceUsageSnapshot] from an objc.ID.
func SSCAMetalLayerClientResourceUsageSnapshotFromID(id objc.ID) SSCAMetalLayerClientResourceUsageSnapshot {
	return SSCAMetalLayerClientResourceUsageSnapshot{objectivec.Object{ID: id}}
}

// Ensure SSCAMetalLayerClientResourceUsageSnapshot implements ISSCAMetalLayerClientResourceUsageSnapshot.
var _ ISSCAMetalLayerClientResourceUsageSnapshot = SSCAMetalLayerClientResourceUsageSnapshot{}

// An interface definition for the [SSCAMetalLayerClientResourceUsageSnapshot] class.
//
// # Methods
//
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.DictionaryRepresentation]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.JsonDescription]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.MemoryLimitHeadroomMiB]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.MetalDeviceAllocatedSizeMiB]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.PeakPhysicalFootprintMiB]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.PhysicalFootprintMiB]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.SnapshotDate]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.SnapshotMCT]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.TimebaseRatio]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.TotalCycles]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.TotalDiskLogicalWritesMiB]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.TotalDiskReadsMiB]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.TotalDiskWritesMiB]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.TotalInstructionCount]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.TotalPCoreSysTimeSeconds]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.TotalPCoreUserTimeSeconds]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.TotalPcoreCycles]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.TotalPcoreInstructionCount]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.TotalSysTimeSeconds]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.TotalUserTimeSeconds]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.InitWithPhysicalFootprintMiBPeakPhysicalFootprintTotalDiskReadsTotalDiskWritesTotalDiskLogicalWritesTotalInstructionCountTotalPcoreInstructionCountDateMctOptionalMemoryLimitHeadroomOptionalMetalDeviceAllocatedSizeTimebaseRatio]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.InitWithSnapshotEvent]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.DebugDescription]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.Description]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.Hash]
//   - [ISSCAMetalLayerClientResourceUsageSnapshot.Superclass]
type ISSCAMetalLayerClientResourceUsageSnapshot interface {
	objectivec.IObject

	// Topic: Methods

	DictionaryRepresentation() objectivec.IObject
	JsonDescription(description uint64) objectivec.IObject
	MemoryLimitHeadroomMiB() foundation.NSNumber
	MetalDeviceAllocatedSizeMiB() foundation.NSNumber
	PeakPhysicalFootprintMiB() float64
	PhysicalFootprintMiB() float64
	SnapshotDate() foundation.NSDate
	SnapshotMCT() uint64
	TimebaseRatio() float64
	TotalCycles() foundation.NSNumber
	TotalDiskLogicalWritesMiB() float64
	TotalDiskReadsMiB() float64
	TotalDiskWritesMiB() float64
	TotalInstructionCount() uint64
	TotalPCoreSysTimeSeconds() foundation.NSNumber
	TotalPCoreUserTimeSeconds() foundation.NSNumber
	TotalPcoreCycles() foundation.NSNumber
	TotalPcoreInstructionCount() uint64
	TotalSysTimeSeconds() foundation.NSNumber
	TotalUserTimeSeconds() foundation.NSNumber
	InitWithPhysicalFootprintMiBPeakPhysicalFootprintTotalDiskReadsTotalDiskWritesTotalDiskLogicalWritesTotalInstructionCountTotalPcoreInstructionCountDateMctOptionalMemoryLimitHeadroomOptionalMetalDeviceAllocatedSizeTimebaseRatio(b objectivec.IObject, footprint objectivec.IObject, reads objectivec.IObject, writes objectivec.IObject, writes2 objectivec.IObject, count objectivec.IObject, count2 objectivec.IObject, date objectivec.IObject, mct uint64, headroom objectivec.IObject, size objectivec.IObject, ratio float64) SSCAMetalLayerClientResourceUsageSnapshot
	InitWithSnapshotEvent(event objectivec.IObject) SSCAMetalLayerClientResourceUsageSnapshot
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSCAMetalLayerClientResourceUsageSnapshot) Init() SSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageSnapshot](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMetalLayerClientResourceUsageSnapshot) Autorelease() SSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageSnapshot](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMetalLayerClientResourceUsageSnapshot creates a new SSCAMetalLayerClientResourceUsageSnapshot instance.
func NewSSCAMetalLayerClientResourceUsageSnapshot() SSCAMetalLayerClientResourceUsageSnapshot {
	class := getSSCAMetalLayerClientResourceUsageSnapshotClass()
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageSnapshot](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMetalLayerClientResourceUsageSnapshotWithPhysicalFootprintMiBPeakPhysicalFootprintTotalDiskReadsTotalDiskWritesTotalDiskLogicalWritesTotalInstructionCountTotalPcoreInstructionCountDateMctOptionalMemoryLimitHeadroomOptionalMetalDeviceAllocatedSizeTimebaseRatio(b objectivec.IObject, footprint objectivec.IObject, reads objectivec.IObject, writes objectivec.IObject, writes2 objectivec.IObject, count objectivec.IObject, count2 objectivec.IObject, date objectivec.IObject, mct uint64, headroom objectivec.IObject, size objectivec.IObject, ratio float64) SSCAMetalLayerClientResourceUsageSnapshot {
	instance := getSSCAMetalLayerClientResourceUsageSnapshotClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPhysicalFootprintMiB:peakPhysicalFootprint:totalDiskReads:totalDiskWrites:totalDiskLogicalWrites:totalInstructionCount:totalPcoreInstructionCount:date:mct:optionalMemoryLimitHeadroom:optionalMetalDeviceAllocatedSize:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerClientResourceUsageSnapshot{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPhysicalFootprintMiB:peakPhysicalFootprint:totalDiskReads:totalDiskWrites:totalDiskLogicalWrites:totalInstructionCount:totalPcoreInstructionCount:date:mct:optionalMemoryLimitHeadroom:optionalMetalDeviceAllocatedSize:timebaseRatio:"), b, footprint, reads, writes, writes2, count, count2, date, mct, headroom, size, ratio)
	return SSCAMetalLayerClientResourceUsageSnapshotFromID(rv)
}

func NewSSCAMetalLayerClientResourceUsageSnapshotWithSnapshotEvent(event objectivec.IObject) SSCAMetalLayerClientResourceUsageSnapshot {
	instance := getSSCAMetalLayerClientResourceUsageSnapshotClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSnapshotEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerClientResourceUsageSnapshot{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSnapshotEvent:"), event)
	return SSCAMetalLayerClientResourceUsageSnapshotFromID(rv)
}

func (s SSCAMetalLayerClientResourceUsageSnapshot) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) InitWithPhysicalFootprintMiBPeakPhysicalFootprintTotalDiskReadsTotalDiskWritesTotalDiskLogicalWritesTotalInstructionCountTotalPcoreInstructionCountDateMctOptionalMemoryLimitHeadroomOptionalMetalDeviceAllocatedSizeTimebaseRatio(b objectivec.IObject, footprint objectivec.IObject, reads objectivec.IObject, writes objectivec.IObject, writes2 objectivec.IObject, count objectivec.IObject, count2 objectivec.IObject, date objectivec.IObject, mct uint64, headroom objectivec.IObject, size objectivec.IObject, ratio float64) SSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageSnapshot](s.ID, objc.Sel("initWithPhysicalFootprintMiB:peakPhysicalFootprint:totalDiskReads:totalDiskWrites:totalDiskLogicalWrites:totalInstructionCount:totalPcoreInstructionCount:date:mct:optionalMemoryLimitHeadroom:optionalMetalDeviceAllocatedSize:timebaseRatio:"), b, footprint, reads, writes, writes2, count, count2, date, mct, headroom, size, ratio)
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) InitWithSnapshotEvent(event objectivec.IObject) SSCAMetalLayerClientResourceUsageSnapshot {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageSnapshot](s.ID, objc.Sel("initWithSnapshotEvent:"), event)
	return rv
}

func (_SSCAMetalLayerClientResourceUsageSnapshotClass SSCAMetalLayerClientResourceUsageSnapshotClass) SnapshotFromSignpostEvent(event objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SSCAMetalLayerClientResourceUsageSnapshotClass.class), objc.Sel("snapshotFromSignpostEvent:"), event)
	return objectivec.Object{ID: rv}
}

func (s SSCAMetalLayerClientResourceUsageSnapshot) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) MemoryLimitHeadroomMiB() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("memoryLimitHeadroomMiB"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) MetalDeviceAllocatedSizeMiB() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalDeviceAllocatedSizeMiB"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) PeakPhysicalFootprintMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("peakPhysicalFootprintMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) PhysicalFootprintMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("physicalFootprintMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) SnapshotDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("snapshotDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) SnapshotMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("snapshotMCT"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) TotalCycles() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalCycles"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) TotalDiskLogicalWritesMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalDiskLogicalWritesMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) TotalDiskReadsMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalDiskReadsMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) TotalDiskWritesMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalDiskWritesMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) TotalInstructionCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("totalInstructionCount"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) TotalPCoreSysTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalPCoreSysTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) TotalPCoreUserTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalPCoreUserTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) TotalPcoreCycles() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalPcoreCycles"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) TotalPcoreInstructionCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("totalPcoreInstructionCount"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) TotalSysTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalSysTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSnapshot) TotalUserTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalUserTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
