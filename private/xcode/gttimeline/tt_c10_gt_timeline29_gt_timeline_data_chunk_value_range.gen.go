// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataChunkValueRange] class.
var (
	_GTTimelineDataChunkValueRangeClass     GTTimelineDataChunkValueRangeClass
	_GTTimelineDataChunkValueRangeClassOnce sync.Once
)

func getGTTimelineDataChunkValueRangeClass() GTTimelineDataChunkValueRangeClass {
	_GTTimelineDataChunkValueRangeClassOnce.Do(func() {
		_GTTimelineDataChunkValueRangeClass = GTTimelineDataChunkValueRangeClass{class: objc.GetClass("_TtC10GTTimeline29GTTimelineDataChunkValueRange")}
	})
	return _GTTimelineDataChunkValueRangeClass
}

// GetGTTimelineDataChunkValueRangeClass returns the class object for _TtC10GTTimeline29GTTimelineDataChunkValueRange.
func GetGTTimelineDataChunkValueRangeClass() GTTimelineDataChunkValueRangeClass {
	return getGTTimelineDataChunkValueRangeClass()
}

type GTTimelineDataChunkValueRangeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkValueRangeClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkValueRangeClass) Alloc() GTTimelineDataChunkValueRange {
	rv := objc.SendIfResponds[GTTimelineDataChunkValueRange](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineDataChunkValueRange.InitWithValueMinValueMaxBeginTimeEndTime]
type GTTimelineDataChunkValueRange struct {
	objectivec.Object
}

// GTTimelineDataChunkValueRangeFromID constructs a [GTTimelineDataChunkValueRange] from an objc.ID.
func GTTimelineDataChunkValueRangeFromID(id objc.ID) GTTimelineDataChunkValueRange {
	return GTTimelineDataChunkValueRange{objectivec.Object{ID: id}}
}

// Ensure GTTimelineDataChunkValueRange implements IGTTimelineDataChunkValueRange.
var _ IGTTimelineDataChunkValueRange = GTTimelineDataChunkValueRange{}

// An interface definition for the [GTTimelineDataChunkValueRange] class.
//
// # Methods
//
//   - [IGTTimelineDataChunkValueRange.InitWithValueMinValueMaxBeginTimeEndTime]
type IGTTimelineDataChunkValueRange interface {
	objectivec.IObject

	// Topic: Methods

	InitWithValueMinValueMaxBeginTimeEndTime(min float32, max float32, time uint64, time2 uint64) GTTimelineDataChunkValueRange
}

// Init initializes the instance.
func (g GTTimelineDataChunkValueRange) Init() GTTimelineDataChunkValueRange {
	rv := objc.SendIfResponds[GTTimelineDataChunkValueRange](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunkValueRange) Autorelease() GTTimelineDataChunkValueRange {
	rv := objc.SendIfResponds[GTTimelineDataChunkValueRange](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataChunkValueRange creates a new GTTimelineDataChunkValueRange instance.
func NewGTTimelineDataChunkValueRange() GTTimelineDataChunkValueRange {
	class := getGTTimelineDataChunkValueRangeClass()
	rv := objc.SendIfResponds[GTTimelineDataChunkValueRange](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline29GTTimelineDataChunkValueRangeWithValueMinValueMaxBeginTimeEndTime(min float32, max float32, time uint64, time2 uint64) GTTimelineDataChunkValueRange {
	instance := getGTTimelineDataChunkValueRangeClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithValueMin:valueMax:beginTime:endTime:"), min, max, time, time2)
	return GTTimelineDataChunkValueRangeFromID(rv)
}

func (g GTTimelineDataChunkValueRange) InitWithValueMinValueMaxBeginTimeEndTime(min float32, max float32, time uint64, time2 uint64) GTTimelineDataChunkValueRange {
	rv := objc.SendIfResponds[GTTimelineDataChunkValueRange](g.ID, objc.Sel("initWithValueMin:valueMax:beginTime:endTime:"), min, max, time, time2)
	return rv
}
