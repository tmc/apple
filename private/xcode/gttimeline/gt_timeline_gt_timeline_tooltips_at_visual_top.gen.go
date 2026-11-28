// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineTooltipsAtVisualTop] class.
var (
	_GTTimelineGTTimelineTooltipsAtVisualTopClass     GTTimelineGTTimelineTooltipsAtVisualTopClass
	_GTTimelineGTTimelineTooltipsAtVisualTopClassOnce sync.Once
)

func getGTTimelineGTTimelineTooltipsAtVisualTopClass() GTTimelineGTTimelineTooltipsAtVisualTopClass {
	_GTTimelineGTTimelineTooltipsAtVisualTopClassOnce.Do(func() {
		_GTTimelineGTTimelineTooltipsAtVisualTopClass = GTTimelineGTTimelineTooltipsAtVisualTopClass{class: objc.GetClass("GTTimeline.GTTimelineTooltipsAtVisualTop")}
	})
	return _GTTimelineGTTimelineTooltipsAtVisualTopClass
}

// GetGTTimelineGTTimelineTooltipsAtVisualTopClass returns the class object for GTTimeline.GTTimelineTooltipsAtVisualTop.
func GetGTTimelineGTTimelineTooltipsAtVisualTopClass() GTTimelineGTTimelineTooltipsAtVisualTopClass {
	return getGTTimelineGTTimelineTooltipsAtVisualTopClass()
}

type GTTimelineGTTimelineTooltipsAtVisualTopClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineTooltipsAtVisualTopClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineTooltipsAtVisualTopClass) Alloc() GTTimelineGTTimelineTooltipsAtVisualTop {
	rv := objc.SendIfResponds[GTTimelineGTTimelineTooltipsAtVisualTop](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineTooltipsAtVisualTop struct {
	objectivec.Object
}

// GTTimelineGTTimelineTooltipsAtVisualTopFromID constructs a [GTTimelineGTTimelineTooltipsAtVisualTop] from an objc.ID.
func GTTimelineGTTimelineTooltipsAtVisualTopFromID(id objc.ID) GTTimelineGTTimelineTooltipsAtVisualTop {
	return GTTimelineGTTimelineTooltipsAtVisualTop{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineTooltipsAtVisualTop implements IGTTimelineGTTimelineTooltipsAtVisualTop.
var _ IGTTimelineGTTimelineTooltipsAtVisualTop = GTTimelineGTTimelineTooltipsAtVisualTop{}

// An interface definition for the [GTTimelineGTTimelineTooltipsAtVisualTop] class.
type IGTTimelineGTTimelineTooltipsAtVisualTop interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineTooltipsAtVisualTop) Autorelease() GTTimelineGTTimelineTooltipsAtVisualTop {
	rv := objc.SendIfResponds[GTTimelineGTTimelineTooltipsAtVisualTop](g.ID, objc.Sel("autorelease"))
	return rv
}
