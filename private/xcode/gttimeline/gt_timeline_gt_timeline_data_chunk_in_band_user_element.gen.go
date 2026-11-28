// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDataChunkInBandUserElement] class.
var (
	_GTTimelineGTTimelineDataChunkInBandUserElementClass     GTTimelineGTTimelineDataChunkInBandUserElementClass
	_GTTimelineGTTimelineDataChunkInBandUserElementClassOnce sync.Once
)

func getGTTimelineGTTimelineDataChunkInBandUserElementClass() GTTimelineGTTimelineDataChunkInBandUserElementClass {
	_GTTimelineGTTimelineDataChunkInBandUserElementClassOnce.Do(func() {
		_GTTimelineGTTimelineDataChunkInBandUserElementClass = GTTimelineGTTimelineDataChunkInBandUserElementClass{class: objc.GetClass("GTTimeline.GTTimelineDataChunkInBandUserElement")}
	})
	return _GTTimelineGTTimelineDataChunkInBandUserElementClass
}

// GetGTTimelineGTTimelineDataChunkInBandUserElementClass returns the class object for GTTimeline.GTTimelineDataChunkInBandUserElement.
func GetGTTimelineGTTimelineDataChunkInBandUserElementClass() GTTimelineGTTimelineDataChunkInBandUserElementClass {
	return getGTTimelineGTTimelineDataChunkInBandUserElementClass()
}

type GTTimelineGTTimelineDataChunkInBandUserElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataChunkInBandUserElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataChunkInBandUserElementClass) Alloc() GTTimelineGTTimelineDataChunkInBandUserElement {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandUserElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineDataChunkInBandUserElement.InitWithElementBeginTimeEndTime]
type GTTimelineGTTimelineDataChunkInBandUserElement struct {
	objectivec.Object
}

// GTTimelineGTTimelineDataChunkInBandUserElementFromID constructs a [GTTimelineGTTimelineDataChunkInBandUserElement] from an objc.ID.
func GTTimelineGTTimelineDataChunkInBandUserElementFromID(id objc.ID) GTTimelineGTTimelineDataChunkInBandUserElement {
	return GTTimelineGTTimelineDataChunkInBandUserElement{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDataChunkInBandUserElement implements IGTTimelineGTTimelineDataChunkInBandUserElement.
var _ IGTTimelineGTTimelineDataChunkInBandUserElement = GTTimelineGTTimelineDataChunkInBandUserElement{}

// An interface definition for the [GTTimelineGTTimelineDataChunkInBandUserElement] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineDataChunkInBandUserElement.InitWithElementBeginTimeEndTime]
type IGTTimelineGTTimelineDataChunkInBandUserElement interface {
	objectivec.IObject

	// Topic: Methods

	InitWithElementBeginTimeEndTime(element objectivec.IObject, time uint64, time2 uint64) GTTimelineGTTimelineDataChunkInBandUserElement
}

// Init initializes the instance.
func (g GTTimelineGTTimelineDataChunkInBandUserElement) Init() GTTimelineGTTimelineDataChunkInBandUserElement {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandUserElement](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataChunkInBandUserElement) Autorelease() GTTimelineGTTimelineDataChunkInBandUserElement {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandUserElement](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineDataChunkInBandUserElement creates a new GTTimelineGTTimelineDataChunkInBandUserElement instance.
func NewGTTimelineGTTimelineDataChunkInBandUserElement() GTTimelineGTTimelineDataChunkInBandUserElement {
	class := getGTTimelineGTTimelineDataChunkInBandUserElementClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandUserElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineDataChunkInBandUserElementWithElementBeginTimeEndTime(element objectivec.IObject, time uint64, time2 uint64) GTTimelineGTTimelineDataChunkInBandUserElement {
	instance := getGTTimelineGTTimelineDataChunkInBandUserElementClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithElement:beginTime:endTime:"), element, time, time2)
	return GTTimelineGTTimelineDataChunkInBandUserElementFromID(rv)
}

func (g GTTimelineGTTimelineDataChunkInBandUserElement) InitWithElementBeginTimeEndTime(element objectivec.IObject, time uint64, time2 uint64) GTTimelineGTTimelineDataChunkInBandUserElement {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandUserElement](g.ID, objc.Sel("initWithElement:beginTime:endTime:"), element, time, time2)
	return rv
}
