// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLThreadStats] class.
var (
	_PLThreadStatsClass     PLThreadStatsClass
	_PLThreadStatsClassOnce sync.Once
)

func getPLThreadStatsClass() PLThreadStatsClass {
	_PLThreadStatsClassOnce.Do(func() {
		_PLThreadStatsClass = PLThreadStatsClass{class: objc.GetClass("PLThreadStats")}
	})
	return _PLThreadStatsClass
}

// GetPLThreadStatsClass returns the class object for PLThreadStats.
func GetPLThreadStatsClass() PLThreadStatsClass {
	return getPLThreadStatsClass()
}

type PLThreadStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLThreadStatsClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLThreadStatsClass) Alloc() PLThreadStats {
	rv := objc.SendIfResponds[PLThreadStats](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLThreadStats.AbsoluteTimeFilter]
//   - [PLThreadStats.SetAbsoluteTimeFilter]
//   - [PLThreadStats.CurrentSnapshot]
//   - [PLThreadStats.SetCurrentSnapshot]
//   - [PLThreadStats.DiffSinceLastSnapshot]
//   - [PLThreadStats.DiffSnapshotWithNewAndOld]
//   - [PLThreadStats.FilterDiff]
//   - [PLThreadStats.PercentTimeFilter]
//   - [PLThreadStats.SetPercentTimeFilter]
//   - [PLThreadStats.ProcessThreadMap]
//   - [PLThreadStats.SetProcessThreadMap]
//   - [PLThreadStats.ShouldGatherStatsForProcessName]
//   - [PLThreadStats.ShouldIncludeThreadWithTotalSystemTimeWithTotalUserTime]
//   - [PLThreadStats.InitWithTimeFilterWithPercentFilterWithProcessThreadMappingWithError]
type PLThreadStats struct {
	objectivec.Object
}

// PLThreadStatsFromID constructs a [PLThreadStats] from an objc.ID.
func PLThreadStatsFromID(id objc.ID) PLThreadStats {
	return PLThreadStats{objectivec.Object{ID: id}}
}

// Ensure PLThreadStats implements IPLThreadStats.
var _ IPLThreadStats = PLThreadStats{}

// An interface definition for the [PLThreadStats] class.
//
// # Methods
//
//   - [IPLThreadStats.AbsoluteTimeFilter]
//   - [IPLThreadStats.SetAbsoluteTimeFilter]
//   - [IPLThreadStats.CurrentSnapshot]
//   - [IPLThreadStats.SetCurrentSnapshot]
//   - [IPLThreadStats.DiffSinceLastSnapshot]
//   - [IPLThreadStats.DiffSnapshotWithNewAndOld]
//   - [IPLThreadStats.FilterDiff]
//   - [IPLThreadStats.PercentTimeFilter]
//   - [IPLThreadStats.SetPercentTimeFilter]
//   - [IPLThreadStats.ProcessThreadMap]
//   - [IPLThreadStats.SetProcessThreadMap]
//   - [IPLThreadStats.ShouldGatherStatsForProcessName]
//   - [IPLThreadStats.ShouldIncludeThreadWithTotalSystemTimeWithTotalUserTime]
//   - [IPLThreadStats.InitWithTimeFilterWithPercentFilterWithProcessThreadMappingWithError]
type IPLThreadStats interface {
	objectivec.IObject

	// Topic: Methods

	AbsoluteTimeFilter() float64
	SetAbsoluteTimeFilter(value float64)
	CurrentSnapshot() foundation.INSDictionary
	SetCurrentSnapshot(value foundation.INSDictionary)
	DiffSinceLastSnapshot() objectivec.IObject
	DiffSnapshotWithNewAndOld(new_ objectivec.IObject, old objectivec.IObject) objectivec.IObject
	FilterDiff(diff objectivec.IObject) objectivec.IObject
	PercentTimeFilter() uint64
	SetPercentTimeFilter(value uint64)
	ProcessThreadMap() foundation.INSDictionary
	SetProcessThreadMap(value foundation.INSDictionary)
	ShouldGatherStatsForProcessName(name objectivec.IObject) bool
	ShouldIncludeThreadWithTotalSystemTimeWithTotalUserTime(thread objectivec.IObject, time float64, time2 float64) bool
	InitWithTimeFilterWithPercentFilterWithProcessThreadMappingWithError(filter float64, filter2 uint64, mapping objectivec.IObject) (PLThreadStats, error)
}

// Init initializes the instance.
func (p PLThreadStats) Init() PLThreadStats {
	rv := objc.SendIfResponds[PLThreadStats](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLThreadStats) Autorelease() PLThreadStats {
	rv := objc.SendIfResponds[PLThreadStats](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLThreadStats creates a new PLThreadStats instance.
func NewPLThreadStats() PLThreadStats {
	class := getPLThreadStatsClass()
	rv := objc.SendIfResponds[PLThreadStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLThreadStatsWithTimeFilterWithPercentFilterWithProcessThreadMappingWithError(filter float64, filter2 uint64, mapping objectivec.IObject) (PLThreadStats, error) {
	var errorPtr objc.ID
	instance := getPLThreadStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTimeFilter:withPercentFilter:withProcessThreadMapping:withError:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLThreadStats{}, &objc.UnrecognizedSelectorError{Selector: "initWithTimeFilter:withPercentFilter:withProcessThreadMapping:withError:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTimeFilter:withPercentFilter:withProcessThreadMapping:withError:"), filter, filter2, mapping, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return PLThreadStats{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return PLThreadStats{}, objc.ErrInitFailed
	}
	return PLThreadStatsFromID(rv), nil
}

func (p PLThreadStats) DiffSinceLastSnapshot() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("diffSinceLastSnapshot"))
	return objectivec.Object{ID: rv}
}
func (p PLThreadStats) DiffSnapshotWithNewAndOld(new_ objectivec.IObject, old objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("diffSnapshotWithNew:andOld:"), new_, old)
	return objectivec.Object{ID: rv}
}
func (p PLThreadStats) FilterDiff(diff objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filterDiff:"), diff)
	return objectivec.Object{ID: rv}
}
func (p PLThreadStats) ShouldGatherStatsForProcessName(name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("shouldGatherStatsForProcessName:"), name)
	return rv
}
func (p PLThreadStats) ShouldIncludeThreadWithTotalSystemTimeWithTotalUserTime(thread objectivec.IObject, time float64, time2 float64) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("shouldIncludeThread:withTotalSystemTime:withTotalUserTime:"), thread, time, time2)
	return rv
}
func (p PLThreadStats) InitWithTimeFilterWithPercentFilterWithProcessThreadMappingWithError(filter float64, filter2 uint64, mapping objectivec.IObject) (PLThreadStats, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("initWithTimeFilter:withPercentFilter:withProcessThreadMapping:withError:"), filter, filter2, mapping, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return PLThreadStats{}, foundation.NSErrorFrom(errorPtr)
	}
	return PLThreadStatsFromID(rv), nil

}

func (_PLThreadStatsClass PLThreadStatsClass) GetThreadNameInProcessIsNamed(name uint64, process int32, named *bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLThreadStatsClass.class), objc.Sel("getThreadName:inProcess:isNamed:"), name, process, named)
	return objectivec.Object{ID: rv}
}

func (p PLThreadStats) AbsoluteTimeFilter() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("absoluteTimeFilter"))
	return rv
}
func (p PLThreadStats) SetAbsoluteTimeFilter(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setAbsoluteTimeFilter:"), value)
}
func (p PLThreadStats) CurrentSnapshot() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("currentSnapshot"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLThreadStats) SetCurrentSnapshot(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCurrentSnapshot:"), value)
}
func (p PLThreadStats) PercentTimeFilter() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("percentTimeFilter"))
	return rv
}
func (p PLThreadStats) SetPercentTimeFilter(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPercentTimeFilter:"), value)
}
func (p PLThreadStats) ProcessThreadMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("processThreadMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLThreadStats) SetProcessThreadMap(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setProcessThreadMap:"), value)
}
