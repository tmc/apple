// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineMinimap] class.
var (
	_GTTimelineMinimapClass     GTTimelineMinimapClass
	_GTTimelineMinimapClassOnce sync.Once
)

func getGTTimelineMinimapClass() GTTimelineMinimapClass {
	_GTTimelineMinimapClassOnce.Do(func() {
		_GTTimelineMinimapClass = GTTimelineMinimapClass{class: objc.GetClass("_TtC10GTTimeline17GTTimelineMinimap")}
	})
	return _GTTimelineMinimapClass
}

// GetGTTimelineMinimapClass returns the class object for _TtC10GTTimeline17GTTimelineMinimap.
func GetGTTimelineMinimapClass() GTTimelineMinimapClass {
	return getGTTimelineMinimapClass()
}

type GTTimelineMinimapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineMinimapClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineMinimapClass) Alloc() GTTimelineMinimap {
	rv := objc.SendIfResponds[GTTimelineMinimap](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineMinimap.InitWithTracksVerticalFocusTrack]
type GTTimelineMinimap struct {
	objectivec.Object
}

// GTTimelineMinimapFromID constructs a [GTTimelineMinimap] from an objc.ID.
func GTTimelineMinimapFromID(id objc.ID) GTTimelineMinimap {
	return GTTimelineMinimap{objectivec.Object{ID: id}}
}

// Ensure GTTimelineMinimap implements IGTTimelineMinimap.
var _ IGTTimelineMinimap = GTTimelineMinimap{}

// An interface definition for the [GTTimelineMinimap] class.
//
// # Methods
//
//   - [IGTTimelineMinimap.InitWithTracksVerticalFocusTrack]
type IGTTimelineMinimap interface {
	objectivec.IObject

	// Topic: Methods

	InitWithTracksVerticalFocusTrack(tracks objectivec.IObject, track objectivec.IObject) GTTimelineMinimap
}

// Init initializes the instance.
func (g GTTimelineMinimap) Init() GTTimelineMinimap {
	rv := objc.SendIfResponds[GTTimelineMinimap](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineMinimap) Autorelease() GTTimelineMinimap {
	rv := objc.SendIfResponds[GTTimelineMinimap](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineMinimap creates a new GTTimelineMinimap instance.
func NewGTTimelineMinimap() GTTimelineMinimap {
	class := getGTTimelineMinimapClass()
	rv := objc.SendIfResponds[GTTimelineMinimap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline17GTTimelineMinimapWithTracksVerticalFocusTrack(tracks objectivec.IObject, track objectivec.IObject) GTTimelineMinimap {
	instance := getGTTimelineMinimapClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTracks:verticalFocusTrack:"), tracks, track)
	return GTTimelineMinimapFromID(rv)
}

func (g GTTimelineMinimap) InitWithTracksVerticalFocusTrack(tracks objectivec.IObject, track objectivec.IObject) GTTimelineMinimap {
	rv := objc.SendIfResponds[GTTimelineMinimap](g.ID, objc.Sel("initWithTracks:verticalFocusTrack:"), tracks, track)
	return rv
}
