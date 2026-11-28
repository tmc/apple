// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineMarker] class.
var (
	_GTTimelineGTTimelineMarkerClass     GTTimelineGTTimelineMarkerClass
	_GTTimelineGTTimelineMarkerClassOnce sync.Once
)

func getGTTimelineGTTimelineMarkerClass() GTTimelineGTTimelineMarkerClass {
	_GTTimelineGTTimelineMarkerClassOnce.Do(func() {
		_GTTimelineGTTimelineMarkerClass = GTTimelineGTTimelineMarkerClass{class: objc.GetClass("GTTimeline.GTTimelineMarker")}
	})
	return _GTTimelineGTTimelineMarkerClass
}

// GetGTTimelineGTTimelineMarkerClass returns the class object for GTTimeline.GTTimelineMarker.
func GetGTTimelineGTTimelineMarkerClass() GTTimelineGTTimelineMarkerClass {
	return getGTTimelineGTTimelineMarkerClass()
}

type GTTimelineGTTimelineMarkerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineMarkerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineMarkerClass) Alloc() GTTimelineGTTimelineMarker {
	rv := objc.SendIfResponds[GTTimelineGTTimelineMarker](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineMarker.InitWithIdTimeInteractiveSnappableColorTextColorIconTooltipTag]
type GTTimelineGTTimelineMarker struct {
	objectivec.Object
}

// GTTimelineGTTimelineMarkerFromID constructs a [GTTimelineGTTimelineMarker] from an objc.ID.
func GTTimelineGTTimelineMarkerFromID(id objc.ID) GTTimelineGTTimelineMarker {
	return GTTimelineGTTimelineMarker{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineMarker implements IGTTimelineGTTimelineMarker.
var _ IGTTimelineGTTimelineMarker = GTTimelineGTTimelineMarker{}

// An interface definition for the [GTTimelineGTTimelineMarker] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineMarker.InitWithIdTimeInteractiveSnappableColorTextColorIconTooltipTag]
type IGTTimelineGTTimelineMarker interface {
	objectivec.IObject

	// Topic: Methods

	InitWithIdTimeInteractiveSnappableColorTextColorIconTooltipTag(id objectivec.IObject, time uint64, interactive bool, snappable bool, color objectivec.IObject, color2 objectivec.IObject, icon objectivec.IObject, tooltip objectivec.IObject, tag objectivec.IObject) GTTimelineGTTimelineMarker
}

// Init initializes the instance.
func (g GTTimelineGTTimelineMarker) Init() GTTimelineGTTimelineMarker {
	rv := objc.SendIfResponds[GTTimelineGTTimelineMarker](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineMarker) Autorelease() GTTimelineGTTimelineMarker {
	rv := objc.SendIfResponds[GTTimelineGTTimelineMarker](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineMarker creates a new GTTimelineGTTimelineMarker instance.
func NewGTTimelineGTTimelineMarker() GTTimelineGTTimelineMarker {
	class := getGTTimelineGTTimelineMarkerClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineMarker](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineMarkerWithIdTimeInteractiveSnappableColorTextColorIconTooltipTag(id objectivec.IObject, time uint64, interactive bool, snappable bool, color objectivec.IObject, color2 objectivec.IObject, icon objectivec.IObject, tooltip objectivec.IObject, tag objectivec.IObject) GTTimelineGTTimelineMarker {
	instance := getGTTimelineGTTimelineMarkerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithId:time:interactive:snappable:color:textColor:icon:tooltip:tag:"), id, time, interactive, snappable, color, color2, icon, tooltip, tag)
	return GTTimelineGTTimelineMarkerFromID(rv)
}

func (g GTTimelineGTTimelineMarker) InitWithIdTimeInteractiveSnappableColorTextColorIconTooltipTag(id objectivec.IObject, time uint64, interactive bool, snappable bool, color objectivec.IObject, color2 objectivec.IObject, icon objectivec.IObject, tooltip objectivec.IObject, tag objectivec.IObject) GTTimelineGTTimelineMarker {
	rv := objc.SendIfResponds[GTTimelineGTTimelineMarker](g.ID, objc.Sel("initWithId:time:interactive:snappable:color:textColor:icon:tooltip:tag:"), id, time, interactive, snappable, color, color2, icon, tooltip, tag)
	return rv
}
