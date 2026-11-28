// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDataChunkValueRange] class.
var (
	_GTTimelineGTTimelineDataChunkValueRangeClass     GTTimelineGTTimelineDataChunkValueRangeClass
	_GTTimelineGTTimelineDataChunkValueRangeClassOnce sync.Once
)

func getGTTimelineGTTimelineDataChunkValueRangeClass() GTTimelineGTTimelineDataChunkValueRangeClass {
	_GTTimelineGTTimelineDataChunkValueRangeClassOnce.Do(func() {
		_GTTimelineGTTimelineDataChunkValueRangeClass = GTTimelineGTTimelineDataChunkValueRangeClass{class: objc.GetClass("GTTimeline.GTTimelineDataChunkValueRange")}
	})
	return _GTTimelineGTTimelineDataChunkValueRangeClass
}

// GetGTTimelineGTTimelineDataChunkValueRangeClass returns the class object for GTTimeline.GTTimelineDataChunkValueRange.
func GetGTTimelineGTTimelineDataChunkValueRangeClass() GTTimelineGTTimelineDataChunkValueRangeClass {
	return getGTTimelineGTTimelineDataChunkValueRangeClass()
}

type GTTimelineGTTimelineDataChunkValueRangeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataChunkValueRangeClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataChunkValueRangeClass) Alloc() GTTimelineGTTimelineDataChunkValueRange {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkValueRange](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineDataChunkValueRange.InitWithValueMinValueMaxBeginTimeEndTime]
type GTTimelineGTTimelineDataChunkValueRange struct {
	objectivec.Object
}

// GTTimelineGTTimelineDataChunkValueRangeFromID constructs a [GTTimelineGTTimelineDataChunkValueRange] from an objc.ID.
func GTTimelineGTTimelineDataChunkValueRangeFromID(id objc.ID) GTTimelineGTTimelineDataChunkValueRange {
	return GTTimelineGTTimelineDataChunkValueRange{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDataChunkValueRange implements IGTTimelineGTTimelineDataChunkValueRange.
var _ IGTTimelineGTTimelineDataChunkValueRange = GTTimelineGTTimelineDataChunkValueRange{}

// An interface definition for the [GTTimelineGTTimelineDataChunkValueRange] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineDataChunkValueRange.InitWithValueMinValueMaxBeginTimeEndTime]
type IGTTimelineGTTimelineDataChunkValueRange interface {
	objectivec.IObject

	// Topic: Methods

	InitWithValueMinValueMaxBeginTimeEndTime(min float32, max float32, time uint64, time2 uint64) GTTimelineGTTimelineDataChunkValueRange
}

// Init initializes the instance.
func (g GTTimelineGTTimelineDataChunkValueRange) Init() GTTimelineGTTimelineDataChunkValueRange {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkValueRange](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataChunkValueRange) Autorelease() GTTimelineGTTimelineDataChunkValueRange {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkValueRange](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineDataChunkValueRange creates a new GTTimelineGTTimelineDataChunkValueRange instance.
func NewGTTimelineGTTimelineDataChunkValueRange() GTTimelineGTTimelineDataChunkValueRange {
	class := getGTTimelineGTTimelineDataChunkValueRangeClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkValueRange](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineDataChunkValueRangeWithValueMinValueMaxBeginTimeEndTime(min float32, max float32, time uint64, time2 uint64) GTTimelineGTTimelineDataChunkValueRange {
	instance := getGTTimelineGTTimelineDataChunkValueRangeClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithValueMin:valueMax:beginTime:endTime:"), min, max, time, time2)
	return GTTimelineGTTimelineDataChunkValueRangeFromID(rv)
}

func (g GTTimelineGTTimelineDataChunkValueRange) InitWithValueMinValueMaxBeginTimeEndTime(min float32, max float32, time uint64, time2 uint64) GTTimelineGTTimelineDataChunkValueRange {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkValueRange](g.ID, objc.Sel("initWithValueMin:valueMax:beginTime:endTime:"), min, max, time, time2)
	return rv
}
