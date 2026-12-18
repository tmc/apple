// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMLDurationStats] class.
var (
	_SSCAMLDurationStatsClass     SSCAMLDurationStatsClass
	_SSCAMLDurationStatsClassOnce sync.Once
)

func getSSCAMLDurationStatsClass() SSCAMLDurationStatsClass {
	_SSCAMLDurationStatsClassOnce.Do(func() {
		_SSCAMLDurationStatsClass = SSCAMLDurationStatsClass{class: objc.GetClass("SSCAMLDurationStats")}
	})
	return _SSCAMLDurationStatsClass
}

// GetSSCAMLDurationStatsClass returns the class object for SSCAMLDurationStats.
func GetSSCAMLDurationStatsClass() SSCAMLDurationStatsClass {
	return getSSCAMLDurationStatsClass()
}

type SSCAMLDurationStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMLDurationStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMLDurationStatsClass) Alloc() SSCAMLDurationStats {
	rv := objc.SendIfResponds[SSCAMLDurationStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMLDurationStats.AverageMs]
//   - [SSCAMLDurationStats.AverageNs]
//   - [SSCAMLDurationStats.AverageSec]
//   - [SSCAMLDurationStats.DictionaryRepresentation]
//   - [SSCAMLDurationStats.DurationCount]
//   - [SSCAMLDurationStats.JsonDescription]
//   - [SSCAMLDurationStats.MaxMs]
//   - [SSCAMLDurationStats.MaxNs]
//   - [SSCAMLDurationStats.MaxSec]
//   - [SSCAMLDurationStats.MinMs]
//   - [SSCAMLDurationStats.MinNs]
//   - [SSCAMLDurationStats.MinSec]
//   - [SSCAMLDurationStats.StddevMs]
//   - [SSCAMLDurationStats.StddevNs]
//   - [SSCAMLDurationStats.StddevSec]
//   - [SSCAMLDurationStats.TotalMs]
//   - [SSCAMLDurationStats.TotalNs]
//   - [SSCAMLDurationStats.TotalSec]
//   - [SSCAMLDurationStats.InitWithCountTotalMsMinMsMaxMsStddevMs]
//   - [SSCAMLDurationStats.InitWithMeasuredValue]
//   - [SSCAMLDurationStats.DebugDescription]
//   - [SSCAMLDurationStats.Description]
//   - [SSCAMLDurationStats.Hash]
//   - [SSCAMLDurationStats.Superclass]
type SSCAMLDurationStats struct {
	objectivec.Object
}

// SSCAMLDurationStatsFromID constructs a [SSCAMLDurationStats] from an objc.ID.
func SSCAMLDurationStatsFromID(id objc.ID) SSCAMLDurationStats {
	return SSCAMLDurationStats{objectivec.Object{ID: id}}
}

// Ensure SSCAMLDurationStats implements ISSCAMLDurationStats.
var _ ISSCAMLDurationStats = SSCAMLDurationStats{}

// An interface definition for the [SSCAMLDurationStats] class.
//
// # Methods
//
//   - [ISSCAMLDurationStats.AverageMs]
//   - [ISSCAMLDurationStats.AverageNs]
//   - [ISSCAMLDurationStats.AverageSec]
//   - [ISSCAMLDurationStats.DictionaryRepresentation]
//   - [ISSCAMLDurationStats.DurationCount]
//   - [ISSCAMLDurationStats.JsonDescription]
//   - [ISSCAMLDurationStats.MaxMs]
//   - [ISSCAMLDurationStats.MaxNs]
//   - [ISSCAMLDurationStats.MaxSec]
//   - [ISSCAMLDurationStats.MinMs]
//   - [ISSCAMLDurationStats.MinNs]
//   - [ISSCAMLDurationStats.MinSec]
//   - [ISSCAMLDurationStats.StddevMs]
//   - [ISSCAMLDurationStats.StddevNs]
//   - [ISSCAMLDurationStats.StddevSec]
//   - [ISSCAMLDurationStats.TotalMs]
//   - [ISSCAMLDurationStats.TotalNs]
//   - [ISSCAMLDurationStats.TotalSec]
//   - [ISSCAMLDurationStats.InitWithCountTotalMsMinMsMaxMsStddevMs]
//   - [ISSCAMLDurationStats.InitWithMeasuredValue]
//   - [ISSCAMLDurationStats.DebugDescription]
//   - [ISSCAMLDurationStats.Description]
//   - [ISSCAMLDurationStats.Hash]
//   - [ISSCAMLDurationStats.Superclass]
type ISSCAMLDurationStats interface {
	objectivec.IObject

	// Topic: Methods

	AverageMs() float64
	AverageNs() float64
	AverageSec() float64
	DictionaryRepresentation() objectivec.IObject
	DurationCount() uint64
	JsonDescription(description uint64) objectivec.IObject
	MaxMs() float64
	MaxNs() float64
	MaxSec() float64
	MinMs() float64
	MinNs() float64
	MinSec() float64
	StddevMs() float64
	StddevNs() float64
	StddevSec() float64
	TotalMs() float64
	TotalNs() float64
	TotalSec() float64
	InitWithCountTotalMsMinMsMaxMsStddevMs(count uint64, ms float64, ms2 float64, ms3 float64, ms4 float64) SSCAMLDurationStats
	InitWithMeasuredValue(value objectivec.IObject) SSCAMLDurationStats
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSCAMLDurationStats) Init() SSCAMLDurationStats {
	rv := objc.SendIfResponds[SSCAMLDurationStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMLDurationStats) Autorelease() SSCAMLDurationStats {
	rv := objc.SendIfResponds[SSCAMLDurationStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMLDurationStats creates a new SSCAMLDurationStats instance.
func NewSSCAMLDurationStats() SSCAMLDurationStats {
	class := getSSCAMLDurationStatsClass()
	rv := objc.SendIfResponds[SSCAMLDurationStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMLDurationStatsWithCountTotalMsMinMsMaxMsStddevMs(count uint64, ms float64, ms2 float64, ms3 float64, ms4 float64) SSCAMLDurationStats {
	instance := getSSCAMLDurationStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCount:totalMs:minMs:maxMs:stddevMs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMLDurationStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCount:totalMs:minMs:maxMs:stddevMs:"), count, ms, ms2, ms3, ms4)
	return SSCAMLDurationStatsFromID(rv)
}

func NewSSCAMLDurationStatsWithMeasuredValue(value objectivec.IObject) SSCAMLDurationStats {
	instance := getSSCAMLDurationStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMeasuredValue:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMLDurationStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMeasuredValue:"), value)
	return SSCAMLDurationStatsFromID(rv)
}

func (s SSCAMLDurationStats) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMLDurationStats) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMLDurationStats) InitWithCountTotalMsMinMsMaxMsStddevMs(count uint64, ms float64, ms2 float64, ms3 float64, ms4 float64) SSCAMLDurationStats {
	rv := objc.SendIfResponds[SSCAMLDurationStats](s.ID, objc.Sel("initWithCount:totalMs:minMs:maxMs:stddevMs:"), count, ms, ms2, ms3, ms4)
	return rv
}
func (s SSCAMLDurationStats) InitWithMeasuredValue(value objectivec.IObject) SSCAMLDurationStats {
	rv := objc.SendIfResponds[SSCAMLDurationStats](s.ID, objc.Sel("initWithMeasuredValue:"), value)
	return rv
}

func (s SSCAMLDurationStats) AverageMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageMs"))
	return rv
}
func (s SSCAMLDurationStats) AverageNs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageNs"))
	return rv
}
func (s SSCAMLDurationStats) AverageSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageSec"))
	return rv
}
func (s SSCAMLDurationStats) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMLDurationStats) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMLDurationStats) DurationCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationCount"))
	return rv
}
func (s SSCAMLDurationStats) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMLDurationStats) MaxMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("maxMs"))
	return rv
}
func (s SSCAMLDurationStats) MaxNs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("maxNs"))
	return rv
}
func (s SSCAMLDurationStats) MaxSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("maxSec"))
	return rv
}
func (s SSCAMLDurationStats) MinMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("minMs"))
	return rv
}
func (s SSCAMLDurationStats) MinNs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("minNs"))
	return rv
}
func (s SSCAMLDurationStats) MinSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("minSec"))
	return rv
}
func (s SSCAMLDurationStats) StddevMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("stddevMs"))
	return rv
}
func (s SSCAMLDurationStats) StddevNs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("stddevNs"))
	return rv
}
func (s SSCAMLDurationStats) StddevSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("stddevSec"))
	return rv
}
func (s SSCAMLDurationStats) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSCAMLDurationStats) TotalMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalMs"))
	return rv
}
func (s SSCAMLDurationStats) TotalNs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalNs"))
	return rv
}
func (s SSCAMLDurationStats) TotalSec() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalSec"))
	return rv
}
