// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataChunkInBandUserElement] class.
var (
	_GTTimelineDataChunkInBandUserElementClass     GTTimelineDataChunkInBandUserElementClass
	_GTTimelineDataChunkInBandUserElementClassOnce sync.Once
)

func getGTTimelineDataChunkInBandUserElementClass() GTTimelineDataChunkInBandUserElementClass {
	_GTTimelineDataChunkInBandUserElementClassOnce.Do(func() {
		_GTTimelineDataChunkInBandUserElementClass = GTTimelineDataChunkInBandUserElementClass{class: objc.GetClass("_TtC10GTTimeline36GTTimelineDataChunkInBandUserElement")}
	})
	return _GTTimelineDataChunkInBandUserElementClass
}

// GetGTTimelineDataChunkInBandUserElementClass returns the class object for _TtC10GTTimeline36GTTimelineDataChunkInBandUserElement.
func GetGTTimelineDataChunkInBandUserElementClass() GTTimelineDataChunkInBandUserElementClass {
	return getGTTimelineDataChunkInBandUserElementClass()
}

type GTTimelineDataChunkInBandUserElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkInBandUserElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkInBandUserElementClass) Alloc() GTTimelineDataChunkInBandUserElement {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandUserElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineDataChunkInBandUserElement.InitWithElementBeginTimeEndTime]
type GTTimelineDataChunkInBandUserElement struct {
	objectivec.Object
}

// GTTimelineDataChunkInBandUserElementFromID constructs a [GTTimelineDataChunkInBandUserElement] from an objc.ID.
func GTTimelineDataChunkInBandUserElementFromID(id objc.ID) GTTimelineDataChunkInBandUserElement {
	return GTTimelineDataChunkInBandUserElement{objectivec.Object{ID: id}}
}

// Ensure GTTimelineDataChunkInBandUserElement implements IGTTimelineDataChunkInBandUserElement.
var _ IGTTimelineDataChunkInBandUserElement = GTTimelineDataChunkInBandUserElement{}

// An interface definition for the [GTTimelineDataChunkInBandUserElement] class.
//
// # Methods
//
//   - [IGTTimelineDataChunkInBandUserElement.InitWithElementBeginTimeEndTime]
type IGTTimelineDataChunkInBandUserElement interface {
	objectivec.IObject

	// Topic: Methods

	InitWithElementBeginTimeEndTime(element objectivec.IObject, time uint64, time2 uint64) GTTimelineDataChunkInBandUserElement
}

// Init initializes the instance.
func (g GTTimelineDataChunkInBandUserElement) Init() GTTimelineDataChunkInBandUserElement {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandUserElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunkInBandUserElement) Autorelease() GTTimelineDataChunkInBandUserElement {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandUserElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataChunkInBandUserElement creates a new GTTimelineDataChunkInBandUserElement instance.
func NewGTTimelineDataChunkInBandUserElement() GTTimelineDataChunkInBandUserElement {
	class := getGTTimelineDataChunkInBandUserElementClass()
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandUserElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline36GTTimelineDataChunkInBandUserElementWithElementBeginTimeEndTime(element objectivec.IObject, time uint64, time2 uint64) GTTimelineDataChunkInBandUserElement {
	instance := getGTTimelineDataChunkInBandUserElementClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithElement:beginTime:endTime:"), element, time, time2)
	return GTTimelineDataChunkInBandUserElementFromID(rv)
}

func (g GTTimelineDataChunkInBandUserElement) InitWithElementBeginTimeEndTime(element objectivec.IObject, time uint64, time2 uint64) GTTimelineDataChunkInBandUserElement {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandUserElement](g.ID, objc.Sel("initWithElement:beginTime:endTime:"), element, time, time2)
	return rv
}
