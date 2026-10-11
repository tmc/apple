// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineTooltipsAtVisualTop] class.
var (
	_GTTimelineTooltipsAtVisualTopClass     GTTimelineTooltipsAtVisualTopClass
	_GTTimelineTooltipsAtVisualTopClassOnce sync.Once
)

func getGTTimelineTooltipsAtVisualTopClass() GTTimelineTooltipsAtVisualTopClass {
	_GTTimelineTooltipsAtVisualTopClassOnce.Do(func() {
		_GTTimelineTooltipsAtVisualTopClass = GTTimelineTooltipsAtVisualTopClass{class: objc.GetClass("_TtC10GTTimeline29GTTimelineTooltipsAtVisualTop")}
	})
	return _GTTimelineTooltipsAtVisualTopClass
}

// GetGTTimelineTooltipsAtVisualTopClass returns the class object for _TtC10GTTimeline29GTTimelineTooltipsAtVisualTop.
func GetGTTimelineTooltipsAtVisualTopClass() GTTimelineTooltipsAtVisualTopClass {
	return getGTTimelineTooltipsAtVisualTopClass()
}

type GTTimelineTooltipsAtVisualTopClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineTooltipsAtVisualTopClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineTooltipsAtVisualTopClass) Alloc() GTTimelineTooltipsAtVisualTop {
	rv := objc.SendIfResponds[GTTimelineTooltipsAtVisualTop](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineTooltipsAtVisualTop struct {
	objectivec.Object
}

// GTTimelineTooltipsAtVisualTopFromID constructs a [GTTimelineTooltipsAtVisualTop] from an objc.ID.
func GTTimelineTooltipsAtVisualTopFromID(id objc.ID) GTTimelineTooltipsAtVisualTop {
	return GTTimelineTooltipsAtVisualTop{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineTooltipsAtVisualTop struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineTooltipsAtVisualTop embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineTooltipsAtVisualTop] class.
type IGTTimelineTooltipsAtVisualTop interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineTooltipsAtVisualTop) Init() GTTimelineTooltipsAtVisualTop {
	rv := objc.SendIfResponds[GTTimelineTooltipsAtVisualTop](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineTooltipsAtVisualTop) Autorelease() GTTimelineTooltipsAtVisualTop {
	rv := objc.SendIfResponds[GTTimelineTooltipsAtVisualTop](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineTooltipsAtVisualTop creates a new GTTimelineTooltipsAtVisualTop instance.
func NewGTTimelineTooltipsAtVisualTop() GTTimelineTooltipsAtVisualTop {
	class := getGTTimelineTooltipsAtVisualTopClass()
	rv := objc.SendIfResponds[GTTimelineTooltipsAtVisualTop](objc.ID(class.class), objc.Sel("new"))
	return rv
}
