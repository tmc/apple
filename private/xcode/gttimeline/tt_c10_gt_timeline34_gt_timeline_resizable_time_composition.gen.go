// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineResizableTimeComposition] class.
var (
	_GTTimelineResizableTimeCompositionClass     GTTimelineResizableTimeCompositionClass
	_GTTimelineResizableTimeCompositionClassOnce sync.Once
)

func getGTTimelineResizableTimeCompositionClass() GTTimelineResizableTimeCompositionClass {
	_GTTimelineResizableTimeCompositionClassOnce.Do(func() {
		_GTTimelineResizableTimeCompositionClass = GTTimelineResizableTimeCompositionClass{class: objc.GetClass("_TtC10GTTimeline34GTTimelineResizableTimeComposition")}
	})
	return _GTTimelineResizableTimeCompositionClass
}

// GetGTTimelineResizableTimeCompositionClass returns the class object for _TtC10GTTimeline34GTTimelineResizableTimeComposition.
func GetGTTimelineResizableTimeCompositionClass() GTTimelineResizableTimeCompositionClass {
	return getGTTimelineResizableTimeCompositionClass()
}

type GTTimelineResizableTimeCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineResizableTimeCompositionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineResizableTimeCompositionClass) Alloc() GTTimelineResizableTimeComposition {
	rv := objc.SendIfResponds[GTTimelineResizableTimeComposition](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineResizableTimeComposition struct {
	objectivec.Object
}

// GTTimelineResizableTimeCompositionFromID constructs a [GTTimelineResizableTimeComposition] from an objc.ID.
func GTTimelineResizableTimeCompositionFromID(id objc.ID) GTTimelineResizableTimeComposition {
	return GTTimelineResizableTimeComposition{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineResizableTimeComposition struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineResizableTimeComposition embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineResizableTimeComposition] class.
type IGTTimelineResizableTimeComposition interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineResizableTimeComposition) Init() GTTimelineResizableTimeComposition {
	rv := objc.SendIfResponds[GTTimelineResizableTimeComposition](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineResizableTimeComposition) Autorelease() GTTimelineResizableTimeComposition {
	rv := objc.SendIfResponds[GTTimelineResizableTimeComposition](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineResizableTimeComposition creates a new GTTimelineResizableTimeComposition instance.
func NewGTTimelineResizableTimeComposition() GTTimelineResizableTimeComposition {
	class := getGTTimelineResizableTimeCompositionClass()
	rv := objc.SendIfResponds[GTTimelineResizableTimeComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}
