// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineResizableTimeComposition] class.
var (
	_GTTimelineGTTimelineResizableTimeCompositionClass     GTTimelineGTTimelineResizableTimeCompositionClass
	_GTTimelineGTTimelineResizableTimeCompositionClassOnce sync.Once
)

func getGTTimelineGTTimelineResizableTimeCompositionClass() GTTimelineGTTimelineResizableTimeCompositionClass {
	_GTTimelineGTTimelineResizableTimeCompositionClassOnce.Do(func() {
		_GTTimelineGTTimelineResizableTimeCompositionClass = GTTimelineGTTimelineResizableTimeCompositionClass{class: objc.GetClass("GTTimeline.GTTimelineResizableTimeComposition")}
	})
	return _GTTimelineGTTimelineResizableTimeCompositionClass
}

// GetGTTimelineGTTimelineResizableTimeCompositionClass returns the class object for GTTimeline.GTTimelineResizableTimeComposition.
func GetGTTimelineGTTimelineResizableTimeCompositionClass() GTTimelineGTTimelineResizableTimeCompositionClass {
	return getGTTimelineGTTimelineResizableTimeCompositionClass()
}

type GTTimelineGTTimelineResizableTimeCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineResizableTimeCompositionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineResizableTimeCompositionClass) Alloc() GTTimelineGTTimelineResizableTimeComposition {
	rv := objc.SendIfResponds[GTTimelineGTTimelineResizableTimeComposition](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineResizableTimeComposition struct {
	objectivec.Object
}

// GTTimelineGTTimelineResizableTimeCompositionFromID constructs a [GTTimelineGTTimelineResizableTimeComposition] from an objc.ID.
func GTTimelineGTTimelineResizableTimeCompositionFromID(id objc.ID) GTTimelineGTTimelineResizableTimeComposition {
	return GTTimelineGTTimelineResizableTimeComposition{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineResizableTimeComposition implements IGTTimelineGTTimelineResizableTimeComposition.
var _ IGTTimelineGTTimelineResizableTimeComposition = GTTimelineGTTimelineResizableTimeComposition{}

// An interface definition for the [GTTimelineGTTimelineResizableTimeComposition] class.
type IGTTimelineGTTimelineResizableTimeComposition interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineResizableTimeComposition) Autorelease() GTTimelineGTTimelineResizableTimeComposition {
	rv := objc.SendIfResponds[GTTimelineGTTimelineResizableTimeComposition](g.ID, objc.Sel("autorelease"))
	return rv
}
