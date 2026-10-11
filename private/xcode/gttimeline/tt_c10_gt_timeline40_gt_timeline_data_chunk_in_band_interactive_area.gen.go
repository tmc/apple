// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataChunkInBandInteractiveArea] class.
var (
	_GTTimelineDataChunkInBandInteractiveAreaClass     GTTimelineDataChunkInBandInteractiveAreaClass
	_GTTimelineDataChunkInBandInteractiveAreaClassOnce sync.Once
)

func getGTTimelineDataChunkInBandInteractiveAreaClass() GTTimelineDataChunkInBandInteractiveAreaClass {
	_GTTimelineDataChunkInBandInteractiveAreaClassOnce.Do(func() {
		_GTTimelineDataChunkInBandInteractiveAreaClass = GTTimelineDataChunkInBandInteractiveAreaClass{class: objc.GetClass("_TtC10GTTimeline40GTTimelineDataChunkInBandInteractiveArea")}
	})
	return _GTTimelineDataChunkInBandInteractiveAreaClass
}

// GetGTTimelineDataChunkInBandInteractiveAreaClass returns the class object for _TtC10GTTimeline40GTTimelineDataChunkInBandInteractiveArea.
func GetGTTimelineDataChunkInBandInteractiveAreaClass() GTTimelineDataChunkInBandInteractiveAreaClass {
	return getGTTimelineDataChunkInBandInteractiveAreaClass()
}

type GTTimelineDataChunkInBandInteractiveAreaClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkInBandInteractiveAreaClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkInBandInteractiveAreaClass) Alloc() GTTimelineDataChunkInBandInteractiveArea {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandInteractiveArea](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineDataChunkInBandInteractiveArea.InitWithUserDataBeginTimeEndTime]
type GTTimelineDataChunkInBandInteractiveArea struct {
	objectivec.Object
}

// GTTimelineDataChunkInBandInteractiveAreaFromID constructs a [GTTimelineDataChunkInBandInteractiveArea] from an objc.ID.
func GTTimelineDataChunkInBandInteractiveAreaFromID(id objc.ID) GTTimelineDataChunkInBandInteractiveArea {
	return GTTimelineDataChunkInBandInteractiveArea{objectivec.Object{ID: id}}
}

// Ensure GTTimelineDataChunkInBandInteractiveArea implements IGTTimelineDataChunkInBandInteractiveArea.
var _ IGTTimelineDataChunkInBandInteractiveArea = GTTimelineDataChunkInBandInteractiveArea{}

// An interface definition for the [GTTimelineDataChunkInBandInteractiveArea] class.
//
// # Methods
//
//   - [IGTTimelineDataChunkInBandInteractiveArea.InitWithUserDataBeginTimeEndTime]
type IGTTimelineDataChunkInBandInteractiveArea interface {
	objectivec.IObject

	// Topic: Methods

	InitWithUserDataBeginTimeEndTime(data objectivec.IObject, time uint64, time2 uint64) GTTimelineDataChunkInBandInteractiveArea
}

// Init initializes the instance.
func (g GTTimelineDataChunkInBandInteractiveArea) Init() GTTimelineDataChunkInBandInteractiveArea {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandInteractiveArea](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunkInBandInteractiveArea) Autorelease() GTTimelineDataChunkInBandInteractiveArea {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandInteractiveArea](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataChunkInBandInteractiveArea creates a new GTTimelineDataChunkInBandInteractiveArea instance.
func NewGTTimelineDataChunkInBandInteractiveArea() GTTimelineDataChunkInBandInteractiveArea {
	class := getGTTimelineDataChunkInBandInteractiveAreaClass()
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandInteractiveArea](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline40GTTimelineDataChunkInBandInteractiveAreaWithUserDataBeginTimeEndTime(data objectivec.IObject, time uint64, time2 uint64) GTTimelineDataChunkInBandInteractiveArea {
	instance := getGTTimelineDataChunkInBandInteractiveAreaClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithUserData:beginTime:endTime:"), data, time, time2)
	return GTTimelineDataChunkInBandInteractiveAreaFromID(rv)
}

func (g GTTimelineDataChunkInBandInteractiveArea) InitWithUserDataBeginTimeEndTime(data objectivec.IObject, time uint64, time2 uint64) GTTimelineDataChunkInBandInteractiveArea {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandInteractiveArea](g.ID, objc.Sel("initWithUserData:beginTime:endTime:"), data, time, time2)
	return rv
}
