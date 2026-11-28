// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDataChunkInBandInteractiveArea] class.
var (
	_GTTimelineGTTimelineDataChunkInBandInteractiveAreaClass     GTTimelineGTTimelineDataChunkInBandInteractiveAreaClass
	_GTTimelineGTTimelineDataChunkInBandInteractiveAreaClassOnce sync.Once
)

func getGTTimelineGTTimelineDataChunkInBandInteractiveAreaClass() GTTimelineGTTimelineDataChunkInBandInteractiveAreaClass {
	_GTTimelineGTTimelineDataChunkInBandInteractiveAreaClassOnce.Do(func() {
		_GTTimelineGTTimelineDataChunkInBandInteractiveAreaClass = GTTimelineGTTimelineDataChunkInBandInteractiveAreaClass{class: objc.GetClass("GTTimeline.GTTimelineDataChunkInBandInteractiveArea")}
	})
	return _GTTimelineGTTimelineDataChunkInBandInteractiveAreaClass
}

// GetGTTimelineGTTimelineDataChunkInBandInteractiveAreaClass returns the class object for GTTimeline.GTTimelineDataChunkInBandInteractiveArea.
func GetGTTimelineGTTimelineDataChunkInBandInteractiveAreaClass() GTTimelineGTTimelineDataChunkInBandInteractiveAreaClass {
	return getGTTimelineGTTimelineDataChunkInBandInteractiveAreaClass()
}

type GTTimelineGTTimelineDataChunkInBandInteractiveAreaClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataChunkInBandInteractiveAreaClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataChunkInBandInteractiveAreaClass) Alloc() GTTimelineGTTimelineDataChunkInBandInteractiveArea {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandInteractiveArea](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineDataChunkInBandInteractiveArea.InitWithUserDataBeginTimeEndTime]
type GTTimelineGTTimelineDataChunkInBandInteractiveArea struct {
	objectivec.Object
}

// GTTimelineGTTimelineDataChunkInBandInteractiveAreaFromID constructs a [GTTimelineGTTimelineDataChunkInBandInteractiveArea] from an objc.ID.
func GTTimelineGTTimelineDataChunkInBandInteractiveAreaFromID(id objc.ID) GTTimelineGTTimelineDataChunkInBandInteractiveArea {
	return GTTimelineGTTimelineDataChunkInBandInteractiveArea{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDataChunkInBandInteractiveArea implements IGTTimelineGTTimelineDataChunkInBandInteractiveArea.
var _ IGTTimelineGTTimelineDataChunkInBandInteractiveArea = GTTimelineGTTimelineDataChunkInBandInteractiveArea{}

// An interface definition for the [GTTimelineGTTimelineDataChunkInBandInteractiveArea] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineDataChunkInBandInteractiveArea.InitWithUserDataBeginTimeEndTime]
type IGTTimelineGTTimelineDataChunkInBandInteractiveArea interface {
	objectivec.IObject

	// Topic: Methods

	InitWithUserDataBeginTimeEndTime(data objectivec.IObject, time uint64, time2 uint64) GTTimelineGTTimelineDataChunkInBandInteractiveArea
}

// Init initializes the instance.
func (g GTTimelineGTTimelineDataChunkInBandInteractiveArea) Init() GTTimelineGTTimelineDataChunkInBandInteractiveArea {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandInteractiveArea](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataChunkInBandInteractiveArea) Autorelease() GTTimelineGTTimelineDataChunkInBandInteractiveArea {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandInteractiveArea](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineDataChunkInBandInteractiveArea creates a new GTTimelineGTTimelineDataChunkInBandInteractiveArea instance.
func NewGTTimelineGTTimelineDataChunkInBandInteractiveArea() GTTimelineGTTimelineDataChunkInBandInteractiveArea {
	class := getGTTimelineGTTimelineDataChunkInBandInteractiveAreaClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandInteractiveArea](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineDataChunkInBandInteractiveAreaWithUserDataBeginTimeEndTime(data objectivec.IObject, time uint64, time2 uint64) GTTimelineGTTimelineDataChunkInBandInteractiveArea {
	instance := getGTTimelineGTTimelineDataChunkInBandInteractiveAreaClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithUserData:beginTime:endTime:"), data, time, time2)
	return GTTimelineGTTimelineDataChunkInBandInteractiveAreaFromID(rv)
}

func (g GTTimelineGTTimelineDataChunkInBandInteractiveArea) InitWithUserDataBeginTimeEndTime(data objectivec.IObject, time uint64, time2 uint64) GTTimelineGTTimelineDataChunkInBandInteractiveArea {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandInteractiveArea](g.ID, objc.Sel("initWithUserData:beginTime:endTime:"), data, time, time2)
	return rv
}
