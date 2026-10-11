// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineMarker] class.
var (
	_GTTimelineMarkerClass     GTTimelineMarkerClass
	_GTTimelineMarkerClassOnce sync.Once
)

func getGTTimelineMarkerClass() GTTimelineMarkerClass {
	_GTTimelineMarkerClassOnce.Do(func() {
		_GTTimelineMarkerClass = GTTimelineMarkerClass{class: objc.GetClass("_TtC10GTTimeline16GTTimelineMarker")}
	})
	return _GTTimelineMarkerClass
}

// GetGTTimelineMarkerClass returns the class object for _TtC10GTTimeline16GTTimelineMarker.
func GetGTTimelineMarkerClass() GTTimelineMarkerClass {
	return getGTTimelineMarkerClass()
}

type GTTimelineMarkerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineMarkerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineMarkerClass) Alloc() GTTimelineMarker {
	rv := objc.SendIfResponds[GTTimelineMarker](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineMarker.InitWithIdTimeInteractiveSnappableColorTextColorIconTooltipTag]
type GTTimelineMarker struct {
	objectivec.Object
}

// GTTimelineMarkerFromID constructs a [GTTimelineMarker] from an objc.ID.
func GTTimelineMarkerFromID(id objc.ID) GTTimelineMarker {
	return GTTimelineMarker{objectivec.Object{ID: id}}
}

// Ensure GTTimelineMarker implements IGTTimelineMarker.
var _ IGTTimelineMarker = GTTimelineMarker{}

// An interface definition for the [GTTimelineMarker] class.
//
// # Methods
//
//   - [IGTTimelineMarker.InitWithIdTimeInteractiveSnappableColorTextColorIconTooltipTag]
type IGTTimelineMarker interface {
	objectivec.IObject

	// Topic: Methods

	InitWithIdTimeInteractiveSnappableColorTextColorIconTooltipTag(id objectivec.IObject, time uint64, interactive bool, snappable bool, color objectivec.IObject, color2 objectivec.IObject, icon objectivec.IObject, tooltip objectivec.IObject, tag objectivec.IObject) GTTimelineMarker
}

// Init initializes the instance.
func (g GTTimelineMarker) Init() GTTimelineMarker {
	rv := objc.SendIfResponds[GTTimelineMarker](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineMarker) Autorelease() GTTimelineMarker {
	rv := objc.SendIfResponds[GTTimelineMarker](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineMarker creates a new GTTimelineMarker instance.
func NewGTTimelineMarker() GTTimelineMarker {
	class := getGTTimelineMarkerClass()
	rv := objc.SendIfResponds[GTTimelineMarker](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline16GTTimelineMarkerWithIdTimeInteractiveSnappableColorTextColorIconTooltipTag(id objectivec.IObject, time uint64, interactive bool, snappable bool, color objectivec.IObject, color2 objectivec.IObject, icon objectivec.IObject, tooltip objectivec.IObject, tag objectivec.IObject) GTTimelineMarker {
	instance := getGTTimelineMarkerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithId:time:interactive:snappable:color:textColor:icon:tooltip:tag:"), id, time, interactive, snappable, color, color2, icon, tooltip, tag)
	return GTTimelineMarkerFromID(rv)
}

func (g GTTimelineMarker) InitWithIdTimeInteractiveSnappableColorTextColorIconTooltipTag(id objectivec.IObject, time uint64, interactive bool, snappable bool, color objectivec.IObject, color2 objectivec.IObject, icon objectivec.IObject, tooltip objectivec.IObject, tag objectivec.IObject) GTTimelineMarker {
	rv := objc.SendIfResponds[GTTimelineMarker](g.ID, objc.Sel("initWithId:time:interactive:snappable:color:textColor:icon:tooltip:tag:"), id, time, interactive, snappable, color, color2, icon, tooltip, tag)
	return rv
}
