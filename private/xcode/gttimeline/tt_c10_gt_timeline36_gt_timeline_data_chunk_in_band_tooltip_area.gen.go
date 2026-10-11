// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataChunkInBandTooltipArea] class.
var (
	_GTTimelineDataChunkInBandTooltipAreaClass     GTTimelineDataChunkInBandTooltipAreaClass
	_GTTimelineDataChunkInBandTooltipAreaClassOnce sync.Once
)

func getGTTimelineDataChunkInBandTooltipAreaClass() GTTimelineDataChunkInBandTooltipAreaClass {
	_GTTimelineDataChunkInBandTooltipAreaClassOnce.Do(func() {
		_GTTimelineDataChunkInBandTooltipAreaClass = GTTimelineDataChunkInBandTooltipAreaClass{class: objc.GetClass("_TtC10GTTimeline36GTTimelineDataChunkInBandTooltipArea")}
	})
	return _GTTimelineDataChunkInBandTooltipAreaClass
}

// GetGTTimelineDataChunkInBandTooltipAreaClass returns the class object for _TtC10GTTimeline36GTTimelineDataChunkInBandTooltipArea.
func GetGTTimelineDataChunkInBandTooltipAreaClass() GTTimelineDataChunkInBandTooltipAreaClass {
	return getGTTimelineDataChunkInBandTooltipAreaClass()
}

type GTTimelineDataChunkInBandTooltipAreaClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkInBandTooltipAreaClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkInBandTooltipAreaClass) Alloc() GTTimelineDataChunkInBandTooltipArea {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandTooltipArea](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineDataChunkInBandTooltipArea.InitWithTooltipBeginTimeEndTimePaddingVerticalAlignment]
type GTTimelineDataChunkInBandTooltipArea struct {
	objectivec.Object
}

// GTTimelineDataChunkInBandTooltipAreaFromID constructs a [GTTimelineDataChunkInBandTooltipArea] from an objc.ID.
func GTTimelineDataChunkInBandTooltipAreaFromID(id objc.ID) GTTimelineDataChunkInBandTooltipArea {
	return GTTimelineDataChunkInBandTooltipArea{objectivec.Object{ID: id}}
}

// Ensure GTTimelineDataChunkInBandTooltipArea implements IGTTimelineDataChunkInBandTooltipArea.
var _ IGTTimelineDataChunkInBandTooltipArea = GTTimelineDataChunkInBandTooltipArea{}

// An interface definition for the [GTTimelineDataChunkInBandTooltipArea] class.
//
// # Methods
//
//   - [IGTTimelineDataChunkInBandTooltipArea.InitWithTooltipBeginTimeEndTimePaddingVerticalAlignment]
type IGTTimelineDataChunkInBandTooltipArea interface {
	objectivec.IObject

	// Topic: Methods

	InitWithTooltipBeginTimeEndTimePaddingVerticalAlignment(tooltip objectivec.IObject, time uint64, time2 uint64, padding float32, alignment int64) GTTimelineDataChunkInBandTooltipArea
}

// Init initializes the instance.
func (g GTTimelineDataChunkInBandTooltipArea) Init() GTTimelineDataChunkInBandTooltipArea {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandTooltipArea](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunkInBandTooltipArea) Autorelease() GTTimelineDataChunkInBandTooltipArea {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandTooltipArea](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataChunkInBandTooltipArea creates a new GTTimelineDataChunkInBandTooltipArea instance.
func NewGTTimelineDataChunkInBandTooltipArea() GTTimelineDataChunkInBandTooltipArea {
	class := getGTTimelineDataChunkInBandTooltipAreaClass()
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandTooltipArea](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline36GTTimelineDataChunkInBandTooltipAreaWithTooltipBeginTimeEndTimePaddingVerticalAlignment(tooltip objectivec.IObject, time uint64, time2 uint64, padding float32, alignment int64) GTTimelineDataChunkInBandTooltipArea {
	instance := getGTTimelineDataChunkInBandTooltipAreaClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTooltip:beginTime:endTime:padding:verticalAlignment:"), tooltip, time, time2, padding, alignment)
	return GTTimelineDataChunkInBandTooltipAreaFromID(rv)
}

func (g GTTimelineDataChunkInBandTooltipArea) InitWithTooltipBeginTimeEndTimePaddingVerticalAlignment(tooltip objectivec.IObject, time uint64, time2 uint64, padding float32, alignment int64) GTTimelineDataChunkInBandTooltipArea {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandTooltipArea](g.ID, objc.Sel("initWithTooltip:beginTime:endTime:padding:verticalAlignment:"), tooltip, time, time2, padding, alignment)
	return rv
}
