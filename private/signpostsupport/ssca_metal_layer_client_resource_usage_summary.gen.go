// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMetalLayerClientResourceUsageSummary] class.
var (
	_SSCAMetalLayerClientResourceUsageSummaryClass     SSCAMetalLayerClientResourceUsageSummaryClass
	_SSCAMetalLayerClientResourceUsageSummaryClassOnce sync.Once
)

func getSSCAMetalLayerClientResourceUsageSummaryClass() SSCAMetalLayerClientResourceUsageSummaryClass {
	_SSCAMetalLayerClientResourceUsageSummaryClassOnce.Do(func() {
		_SSCAMetalLayerClientResourceUsageSummaryClass = SSCAMetalLayerClientResourceUsageSummaryClass{class: objc.GetClass("SSCAMetalLayerClientResourceUsageSummary")}
	})
	return _SSCAMetalLayerClientResourceUsageSummaryClass
}

// GetSSCAMetalLayerClientResourceUsageSummaryClass returns the class object for SSCAMetalLayerClientResourceUsageSummary.
func GetSSCAMetalLayerClientResourceUsageSummaryClass() SSCAMetalLayerClientResourceUsageSummaryClass {
	return getSSCAMetalLayerClientResourceUsageSummaryClass()
}

type SSCAMetalLayerClientResourceUsageSummaryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMetalLayerClientResourceUsageSummaryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMetalLayerClientResourceUsageSummaryClass) Alloc() SSCAMetalLayerClientResourceUsageSummary {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageSummary](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMetalLayerClientResourceUsageSummary._optionalTimePercent]
//   - [SSCAMetalLayerClientResourceUsageSummary.AverageMemoryLimitHeadroomMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.AverageMetalDeviceAllocatedSizeMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.AveragePhysicalFootprintMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.Cycles]
//   - [SSCAMetalLayerClientResourceUsageSummary.CyclesPerSec]
//   - [SSCAMetalLayerClientResourceUsageSummary.DictionaryRepresentation]
//   - [SSCAMetalLayerClientResourceUsageSummary.DiskLogicalWritesMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.DiskLogicalWritesMiBPerSec]
//   - [SSCAMetalLayerClientResourceUsageSummary.DiskReadsMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.DiskReadsMiBPerSec]
//   - [SSCAMetalLayerClientResourceUsageSummary.DiskWritesMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.DiskWritesMiBPerSec]
//   - [SSCAMetalLayerClientResourceUsageSummary.InstructionCount]
//   - [SSCAMetalLayerClientResourceUsageSummary.InstructionCountPerSec]
//   - [SSCAMetalLayerClientResourceUsageSummary.JsonDescription]
//   - [SSCAMetalLayerClientResourceUsageSummary.PCoreCycles]
//   - [SSCAMetalLayerClientResourceUsageSummary.PCoreCyclesPerSec]
//   - [SSCAMetalLayerClientResourceUsageSummary.PCoreInstructionCount]
//   - [SSCAMetalLayerClientResourceUsageSummary.PCoreInstructionCountPerSec]
//   - [SSCAMetalLayerClientResourceUsageSummary.PCoreSysTimePercent]
//   - [SSCAMetalLayerClientResourceUsageSummary.PCoreSysTimeSeconds]
//   - [SSCAMetalLayerClientResourceUsageSummary.PCoreUserTimePercent]
//   - [SSCAMetalLayerClientResourceUsageSummary.PCoreUserTimeSeconds]
//   - [SSCAMetalLayerClientResourceUsageSummary.PeakPhysicalFootprintMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.SysTimePercent]
//   - [SSCAMetalLayerClientResourceUsageSummary.SysTimeSeconds]
//   - [SSCAMetalLayerClientResourceUsageSummary.TotalDurationSeconds]
//   - [SSCAMetalLayerClientResourceUsageSummary.UserTimePercent]
//   - [SSCAMetalLayerClientResourceUsageSummary.UserTimeSeconds]
//   - [SSCAMetalLayerClientResourceUsageSummary.InitWithIntervals]
//   - [SSCAMetalLayerClientResourceUsageSummary.DebugDescription]
//   - [SSCAMetalLayerClientResourceUsageSummary.Description]
//   - [SSCAMetalLayerClientResourceUsageSummary.Hash]
//   - [SSCAMetalLayerClientResourceUsageSummary.Superclass]
type SSCAMetalLayerClientResourceUsageSummary struct {
	objectivec.Object
}

// SSCAMetalLayerClientResourceUsageSummaryFromID constructs a [SSCAMetalLayerClientResourceUsageSummary] from an objc.ID.
func SSCAMetalLayerClientResourceUsageSummaryFromID(id objc.ID) SSCAMetalLayerClientResourceUsageSummary {
	return SSCAMetalLayerClientResourceUsageSummary{objectivec.Object{ID: id}}
}

// Ensure SSCAMetalLayerClientResourceUsageSummary implements ISSCAMetalLayerClientResourceUsageSummary.
var _ ISSCAMetalLayerClientResourceUsageSummary = SSCAMetalLayerClientResourceUsageSummary{}

// An interface definition for the [SSCAMetalLayerClientResourceUsageSummary] class.
//
// # Methods
//
//   - [ISSCAMetalLayerClientResourceUsageSummary._optionalTimePercent]
//   - [ISSCAMetalLayerClientResourceUsageSummary.AverageMemoryLimitHeadroomMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.AverageMetalDeviceAllocatedSizeMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.AveragePhysicalFootprintMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.Cycles]
//   - [ISSCAMetalLayerClientResourceUsageSummary.CyclesPerSec]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DictionaryRepresentation]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DiskLogicalWritesMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DiskLogicalWritesMiBPerSec]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DiskReadsMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DiskReadsMiBPerSec]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DiskWritesMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DiskWritesMiBPerSec]
//   - [ISSCAMetalLayerClientResourceUsageSummary.InstructionCount]
//   - [ISSCAMetalLayerClientResourceUsageSummary.InstructionCountPerSec]
//   - [ISSCAMetalLayerClientResourceUsageSummary.JsonDescription]
//   - [ISSCAMetalLayerClientResourceUsageSummary.PCoreCycles]
//   - [ISSCAMetalLayerClientResourceUsageSummary.PCoreCyclesPerSec]
//   - [ISSCAMetalLayerClientResourceUsageSummary.PCoreInstructionCount]
//   - [ISSCAMetalLayerClientResourceUsageSummary.PCoreInstructionCountPerSec]
//   - [ISSCAMetalLayerClientResourceUsageSummary.PCoreSysTimePercent]
//   - [ISSCAMetalLayerClientResourceUsageSummary.PCoreSysTimeSeconds]
//   - [ISSCAMetalLayerClientResourceUsageSummary.PCoreUserTimePercent]
//   - [ISSCAMetalLayerClientResourceUsageSummary.PCoreUserTimeSeconds]
//   - [ISSCAMetalLayerClientResourceUsageSummary.PeakPhysicalFootprintMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.SysTimePercent]
//   - [ISSCAMetalLayerClientResourceUsageSummary.SysTimeSeconds]
//   - [ISSCAMetalLayerClientResourceUsageSummary.TotalDurationSeconds]
//   - [ISSCAMetalLayerClientResourceUsageSummary.UserTimePercent]
//   - [ISSCAMetalLayerClientResourceUsageSummary.UserTimeSeconds]
//   - [ISSCAMetalLayerClientResourceUsageSummary.InitWithIntervals]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DebugDescription]
//   - [ISSCAMetalLayerClientResourceUsageSummary.Description]
//   - [ISSCAMetalLayerClientResourceUsageSummary.Hash]
//   - [ISSCAMetalLayerClientResourceUsageSummary.Superclass]
type ISSCAMetalLayerClientResourceUsageSummary interface {
	objectivec.IObject

	// Topic: Methods

	_optionalTimePercent(percent objectivec.IObject) objectivec.IObject
	AverageMemoryLimitHeadroomMiB() foundation.NSNumber
	AverageMetalDeviceAllocatedSizeMiB() foundation.NSNumber
	AveragePhysicalFootprintMiB() float64
	Cycles() foundation.NSNumber
	CyclesPerSec() foundation.NSNumber
	DictionaryRepresentation() objectivec.IObject
	DiskLogicalWritesMiB() float64
	DiskLogicalWritesMiBPerSec() float64
	DiskReadsMiB() float64
	DiskReadsMiBPerSec() float64
	DiskWritesMiB() float64
	DiskWritesMiBPerSec() float64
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
	SysTimePercent() foundation.NSNumber
	SysTimeSeconds() foundation.NSNumber
	TotalDurationSeconds() float64
	UserTimePercent() foundation.NSNumber
	UserTimeSeconds() foundation.NSNumber
	InitWithIntervals(intervals objectivec.IObject) SSCAMetalLayerClientResourceUsageSummary
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSCAMetalLayerClientResourceUsageSummary) Init() SSCAMetalLayerClientResourceUsageSummary {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageSummary](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMetalLayerClientResourceUsageSummary) Autorelease() SSCAMetalLayerClientResourceUsageSummary {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageSummary](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMetalLayerClientResourceUsageSummary creates a new SSCAMetalLayerClientResourceUsageSummary instance.
func NewSSCAMetalLayerClientResourceUsageSummary() SSCAMetalLayerClientResourceUsageSummary {
	class := getSSCAMetalLayerClientResourceUsageSummaryClass()
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageSummary](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMetalLayerClientResourceUsageSummaryWithIntervals(intervals objectivec.IObject) SSCAMetalLayerClientResourceUsageSummary {
	instance := getSSCAMetalLayerClientResourceUsageSummaryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIntervals:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerClientResourceUsageSummary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIntervals:"), intervals)
	return SSCAMetalLayerClientResourceUsageSummaryFromID(rv)
}

func (s SSCAMetalLayerClientResourceUsageSummary) _optionalTimePercent(percent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_optionalTimePercent:"), percent)
	return objectivec.Object{ID: rv}
}

// OptionalTimePercent is an exported wrapper for the private method _optionalTimePercent.
func (s SSCAMetalLayerClientResourceUsageSummary) OptionalTimePercent(percent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_optionalTimePercent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_optionalTimePercent:"}
		return nil, err
	}
	return s._optionalTimePercent(percent), nil
}

// CanOptionalTimePercent reports whether the receiver responds to the private selector _optionalTimePercent:.
func (s SSCAMetalLayerClientResourceUsageSummary) CanOptionalTimePercent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_optionalTimePercent:"))
}
func (s SSCAMetalLayerClientResourceUsageSummary) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientResourceUsageSummary) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerClientResourceUsageSummary) InitWithIntervals(intervals objectivec.IObject) SSCAMetalLayerClientResourceUsageSummary {
	rv := objc.SendIfResponds[SSCAMetalLayerClientResourceUsageSummary](s.ID, objc.Sel("initWithIntervals:"), intervals)
	return rv
}

func (s SSCAMetalLayerClientResourceUsageSummary) AverageMemoryLimitHeadroomMiB() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("averageMemoryLimitHeadroomMiB"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) AverageMetalDeviceAllocatedSizeMiB() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("averageMetalDeviceAllocatedSizeMiB"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) AveragePhysicalFootprintMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averagePhysicalFootprintMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) Cycles() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cycles"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) CyclesPerSec() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cyclesPerSec"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientResourceUsageSummary) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientResourceUsageSummary) DiskLogicalWritesMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskLogicalWritesMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) DiskLogicalWritesMiBPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskLogicalWritesMiBPerSec"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) DiskReadsMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskReadsMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) DiskReadsMiBPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskReadsMiBPerSec"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) DiskWritesMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskWritesMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) DiskWritesMiBPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskWritesMiBPerSec"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) InstructionCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("instructionCount"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) InstructionCountPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("instructionCountPerSec"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) PCoreCycles() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pCoreCycles"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) PCoreCyclesPerSec() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pCoreCyclesPerSec"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) PCoreInstructionCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("pCoreInstructionCount"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) PCoreInstructionCountPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("pCoreInstructionCountPerSec"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) PCoreSysTimePercent() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pCoreSysTimePercent"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) PCoreSysTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pCoreSysTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) PCoreUserTimePercent() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pCoreUserTimePercent"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) PCoreUserTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pCoreUserTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) PeakPhysicalFootprintMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("peakPhysicalFootprintMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) SysTimePercent() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("sysTimePercent"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) SysTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("sysTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) TotalDurationSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalDurationSeconds"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) UserTimePercent() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("userTimePercent"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerClientResourceUsageSummary) UserTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("userTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
