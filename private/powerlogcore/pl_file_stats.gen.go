// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLFileStats] class.
var (
	_PLFileStatsClass     PLFileStatsClass
	_PLFileStatsClassOnce sync.Once
)

func getPLFileStatsClass() PLFileStatsClass {
	_PLFileStatsClassOnce.Do(func() {
		_PLFileStatsClass = PLFileStatsClass{class: objc.GetClass("PLFileStats")}
	})
	return _PLFileStatsClass
}

// GetPLFileStatsClass returns the class object for PLFileStats.
func GetPLFileStatsClass() PLFileStatsClass {
	return getPLFileStatsClass()
}

type PLFileStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLFileStatsClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLFileStatsClass) Alloc() PLFileStats {
	rv := objc.SendIfResponds[PLFileStats](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLFileStats struct {
	objectivec.Object
}

// PLFileStatsFromID constructs a [PLFileStats] from an objc.ID.
func PLFileStatsFromID(id objc.ID) PLFileStats {
	return PLFileStats{objectivec.Object{ID: id}}
}

// Ensure PLFileStats implements IPLFileStats.
var _ IPLFileStats = PLFileStats{}

// An interface definition for the [PLFileStats] class.
type IPLFileStats interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PLFileStats) Init() PLFileStats {
	rv := objc.SendIfResponds[PLFileStats](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLFileStats) Autorelease() PLFileStats {
	rv := objc.SendIfResponds[PLFileStats](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLFileStats creates a new PLFileStats instance.
func NewPLFileStats() PLFileStats {
	class := getPLFileStatsClass()
	rv := objc.SendIfResponds[PLFileStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_PLFileStatsClass PLFileStatsClass) FileSizeAtPath(path objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_PLFileStatsClass.class), objc.Sel("fileSizeAtPath:"), path)
	return rv
}
func (_PLFileStatsClass PLFileStatsClass) CpuTimeForProcess(process objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLFileStatsClass.class), objc.Sel("cpuTimeForProcess:"), process)
	return objectivec.Object{ID: rv}
}
func (_PLFileStatsClass PLFileStatsClass) LogEndDate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLFileStatsClass.class), objc.Sel("logEndDate"))
	return objectivec.Object{ID: rv}
}
func (_PLFileStatsClass PLFileStatsClass) LogEndDateFromTable(table objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLFileStatsClass.class), objc.Sel("logEndDateFromTable:"), table)
	return objectivec.Object{ID: rv}
}
func (_PLFileStatsClass PLFileStatsClass) LogStartDate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLFileStatsClass.class), objc.Sel("logStartDate"))
	return objectivec.Object{ID: rv}
}
func (_PLFileStatsClass PLFileStatsClass) LogStartDateFromTable(table objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLFileStatsClass.class), objc.Sel("logStartDateFromTable:"), table)
	return objectivec.Object{ID: rv}
}
func (_PLFileStatsClass PLFileStatsClass) SelectFromWhere(select_ objectivec.IObject, from objectivec.IObject, where objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLFileStatsClass.class), objc.Sel("select:from:where:"), select_, from, where)
	return objectivec.Object{ID: rv}
}
func (_PLFileStatsClass PLFileStatsClass) StatsForFile(file objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLFileStatsClass.class), objc.Sel("statsForFile:"), file)
	return objectivec.Object{ID: rv}
}
func (_PLFileStatsClass PLFileStatsClass) TableCounts() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLFileStatsClass.class), objc.Sel("tableCounts"))
	return objectivec.Object{ID: rv}
}
func (_PLFileStatsClass PLFileStatsClass) TotalLogDuration() float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLFileStatsClass.class), objc.Sel("totalLogDuration"))
	return rv
}
func (_PLFileStatsClass PLFileStatsClass) TotalLogDurationFromTableWhere(table objectivec.IObject, where objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLFileStatsClass.class), objc.Sel("totalLogDurationFromTable:where:"), table, where)
	return rv
}
