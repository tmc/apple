// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDataChunkInBandTooltipArea] class.
var (
	_GTTimelineGTTimelineDataChunkInBandTooltipAreaClass     GTTimelineGTTimelineDataChunkInBandTooltipAreaClass
	_GTTimelineGTTimelineDataChunkInBandTooltipAreaClassOnce sync.Once
)

func getGTTimelineGTTimelineDataChunkInBandTooltipAreaClass() GTTimelineGTTimelineDataChunkInBandTooltipAreaClass {
	_GTTimelineGTTimelineDataChunkInBandTooltipAreaClassOnce.Do(func() {
		_GTTimelineGTTimelineDataChunkInBandTooltipAreaClass = GTTimelineGTTimelineDataChunkInBandTooltipAreaClass{class: objc.GetClass("GTTimeline.GTTimelineDataChunkInBandTooltipArea")}
	})
	return _GTTimelineGTTimelineDataChunkInBandTooltipAreaClass
}

// GetGTTimelineGTTimelineDataChunkInBandTooltipAreaClass returns the class object for GTTimeline.GTTimelineDataChunkInBandTooltipArea.
func GetGTTimelineGTTimelineDataChunkInBandTooltipAreaClass() GTTimelineGTTimelineDataChunkInBandTooltipAreaClass {
	return getGTTimelineGTTimelineDataChunkInBandTooltipAreaClass()
}

type GTTimelineGTTimelineDataChunkInBandTooltipAreaClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataChunkInBandTooltipAreaClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataChunkInBandTooltipAreaClass) Alloc() GTTimelineGTTimelineDataChunkInBandTooltipArea {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandTooltipArea](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineDataChunkInBandTooltipArea.InitWithTooltipBeginTimeEndTimePaddingVerticalAlignment]
type GTTimelineGTTimelineDataChunkInBandTooltipArea struct {
	objectivec.Object
}

// GTTimelineGTTimelineDataChunkInBandTooltipAreaFromID constructs a [GTTimelineGTTimelineDataChunkInBandTooltipArea] from an objc.ID.
func GTTimelineGTTimelineDataChunkInBandTooltipAreaFromID(id objc.ID) GTTimelineGTTimelineDataChunkInBandTooltipArea {
	return GTTimelineGTTimelineDataChunkInBandTooltipArea{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDataChunkInBandTooltipArea implements IGTTimelineGTTimelineDataChunkInBandTooltipArea.
var _ IGTTimelineGTTimelineDataChunkInBandTooltipArea = GTTimelineGTTimelineDataChunkInBandTooltipArea{}

// An interface definition for the [GTTimelineGTTimelineDataChunkInBandTooltipArea] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineDataChunkInBandTooltipArea.InitWithTooltipBeginTimeEndTimePaddingVerticalAlignment]
type IGTTimelineGTTimelineDataChunkInBandTooltipArea interface {
	objectivec.IObject

	// Topic: Methods

	InitWithTooltipBeginTimeEndTimePaddingVerticalAlignment(tooltip objectivec.IObject, time uint64, time2 uint64, padding float32, alignment int64) GTTimelineGTTimelineDataChunkInBandTooltipArea
}

// Init initializes the instance.
func (g GTTimelineGTTimelineDataChunkInBandTooltipArea) Init() GTTimelineGTTimelineDataChunkInBandTooltipArea {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandTooltipArea](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataChunkInBandTooltipArea) Autorelease() GTTimelineGTTimelineDataChunkInBandTooltipArea {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandTooltipArea](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineDataChunkInBandTooltipArea creates a new GTTimelineGTTimelineDataChunkInBandTooltipArea instance.
func NewGTTimelineGTTimelineDataChunkInBandTooltipArea() GTTimelineGTTimelineDataChunkInBandTooltipArea {
	class := getGTTimelineGTTimelineDataChunkInBandTooltipAreaClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandTooltipArea](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineDataChunkInBandTooltipAreaWithTooltipBeginTimeEndTimePaddingVerticalAlignment(tooltip objectivec.IObject, time uint64, time2 uint64, padding float32, alignment int64) GTTimelineGTTimelineDataChunkInBandTooltipArea {
	instance := getGTTimelineGTTimelineDataChunkInBandTooltipAreaClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTooltip:beginTime:endTime:padding:verticalAlignment:"), tooltip, time, time2, padding, alignment)
	return GTTimelineGTTimelineDataChunkInBandTooltipAreaFromID(rv)
}

func (g GTTimelineGTTimelineDataChunkInBandTooltipArea) InitWithTooltipBeginTimeEndTimePaddingVerticalAlignment(tooltip objectivec.IObject, time uint64, time2 uint64, padding float32, alignment int64) GTTimelineGTTimelineDataChunkInBandTooltipArea {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandTooltipArea](g.ID, objc.Sel("initWithTooltip:beginTime:endTime:padding:verticalAlignment:"), tooltip, time, time2, padding, alignment)
	return rv
}
