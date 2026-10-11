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
//   - [SSCAMetalLayerClientResourceUsageSummary.DictionaryRepresentation]
//   - [SSCAMetalLayerClientResourceUsageSummary.JsonDescription]
//   - [SSCAMetalLayerClientResourceUsageSummary.InitWithIntervals]
//   - [SSCAMetalLayerClientResourceUsageSummary.PeakPhysicalFootprintMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.AveragePhysicalFootprintMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.AverageMemoryLimitHeadroomMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.DiskReadsMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.DiskReadsMiBPerSec]
//   - [SSCAMetalLayerClientResourceUsageSummary.DiskWritesMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.DiskWritesMiBPerSec]
//   - [SSCAMetalLayerClientResourceUsageSummary.DiskLogicalWritesMiB]
//   - [SSCAMetalLayerClientResourceUsageSummary.DiskLogicalWritesMiBPerSec]
//   - [SSCAMetalLayerClientResourceUsageSummary.InstructionCount]
//   - [SSCAMetalLayerClientResourceUsageSummary.InstructionCountPerSec]
//   - [SSCAMetalLayerClientResourceUsageSummary.PCoreInstructionCount]
//   - [SSCAMetalLayerClientResourceUsageSummary.PCoreInstructionCountPerSec]
//   - [SSCAMetalLayerClientResourceUsageSummary.TotalDurationSeconds]
//   - [SSCAMetalLayerClientResourceUsageSummary.Hash]
//   - [SSCAMetalLayerClientResourceUsageSummary.Superclass]
//   - [SSCAMetalLayerClientResourceUsageSummary.Description]
//   - [SSCAMetalLayerClientResourceUsageSummary.DebugDescription]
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
//   - [ISSCAMetalLayerClientResourceUsageSummary.DictionaryRepresentation]
//   - [ISSCAMetalLayerClientResourceUsageSummary.JsonDescription]
//   - [ISSCAMetalLayerClientResourceUsageSummary.InitWithIntervals]
//   - [ISSCAMetalLayerClientResourceUsageSummary.PeakPhysicalFootprintMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.AveragePhysicalFootprintMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.AverageMemoryLimitHeadroomMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DiskReadsMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DiskReadsMiBPerSec]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DiskWritesMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DiskWritesMiBPerSec]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DiskLogicalWritesMiB]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DiskLogicalWritesMiBPerSec]
//   - [ISSCAMetalLayerClientResourceUsageSummary.InstructionCount]
//   - [ISSCAMetalLayerClientResourceUsageSummary.InstructionCountPerSec]
//   - [ISSCAMetalLayerClientResourceUsageSummary.PCoreInstructionCount]
//   - [ISSCAMetalLayerClientResourceUsageSummary.PCoreInstructionCountPerSec]
//   - [ISSCAMetalLayerClientResourceUsageSummary.TotalDurationSeconds]
//   - [ISSCAMetalLayerClientResourceUsageSummary.Hash]
//   - [ISSCAMetalLayerClientResourceUsageSummary.Superclass]
//   - [ISSCAMetalLayerClientResourceUsageSummary.Description]
//   - [ISSCAMetalLayerClientResourceUsageSummary.DebugDescription]
type ISSCAMetalLayerClientResourceUsageSummary interface {
	objectivec.IObject

	// Topic: Methods

	DictionaryRepresentation() objectivec.IObject
	JsonDescription(description uint64) objectivec.IObject
	InitWithIntervals(intervals objectivec.IObject) SSCAMetalLayerClientResourceUsageSummary
	PeakPhysicalFootprintMiB() float64
	AveragePhysicalFootprintMiB() float64
	AverageMemoryLimitHeadroomMiB() foundation.NSNumber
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
	TotalDurationSeconds() float64
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIntervals:"), intervals)
	return SSCAMetalLayerClientResourceUsageSummaryFromID(rv)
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

func (s SSCAMetalLayerClientResourceUsageSummary) PeakPhysicalFootprintMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("peakPhysicalFootprintMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) AveragePhysicalFootprintMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averagePhysicalFootprintMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) AverageMemoryLimitHeadroomMiB() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("averageMemoryLimitHeadroomMiB"))
	return foundation.NSNumberFromID(objc.ID(rv))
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
func (s SSCAMetalLayerClientResourceUsageSummary) DiskLogicalWritesMiB() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskLogicalWritesMiB"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) DiskLogicalWritesMiBPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("diskLogicalWritesMiBPerSec"))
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
func (s SSCAMetalLayerClientResourceUsageSummary) PCoreInstructionCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("pCoreInstructionCount"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) PCoreInstructionCountPerSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("pCoreInstructionCountPerSec"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) TotalDurationSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalDurationSeconds"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerClientResourceUsageSummary) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SSCAMetalLayerClientResourceUsageSummary) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerClientResourceUsageSummary) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
