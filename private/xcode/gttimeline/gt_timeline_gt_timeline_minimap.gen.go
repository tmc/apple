// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineMinimap] class.
var (
	_GTTimelineGTTimelineMinimapClass     GTTimelineGTTimelineMinimapClass
	_GTTimelineGTTimelineMinimapClassOnce sync.Once
)

func getGTTimelineGTTimelineMinimapClass() GTTimelineGTTimelineMinimapClass {
	_GTTimelineGTTimelineMinimapClassOnce.Do(func() {
		_GTTimelineGTTimelineMinimapClass = GTTimelineGTTimelineMinimapClass{class: objc.GetClass("GTTimeline.GTTimelineMinimap")}
	})
	return _GTTimelineGTTimelineMinimapClass
}

// GetGTTimelineGTTimelineMinimapClass returns the class object for GTTimeline.GTTimelineMinimap.
func GetGTTimelineGTTimelineMinimapClass() GTTimelineGTTimelineMinimapClass {
	return getGTTimelineGTTimelineMinimapClass()
}

type GTTimelineGTTimelineMinimapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineMinimapClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineMinimapClass) Alloc() GTTimelineGTTimelineMinimap {
	rv := objc.SendIfResponds[GTTimelineGTTimelineMinimap](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineMinimap.InitWithTracksVerticalFocusTrack]
type GTTimelineGTTimelineMinimap struct {
	objectivec.Object
}

// GTTimelineGTTimelineMinimapFromID constructs a [GTTimelineGTTimelineMinimap] from an objc.ID.
func GTTimelineGTTimelineMinimapFromID(id objc.ID) GTTimelineGTTimelineMinimap {
	return GTTimelineGTTimelineMinimap{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineMinimap implements IGTTimelineGTTimelineMinimap.
var _ IGTTimelineGTTimelineMinimap = GTTimelineGTTimelineMinimap{}

// An interface definition for the [GTTimelineGTTimelineMinimap] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineMinimap.InitWithTracksVerticalFocusTrack]
type IGTTimelineGTTimelineMinimap interface {
	objectivec.IObject

	// Topic: Methods

	InitWithTracksVerticalFocusTrack(tracks objectivec.IObject, track objectivec.IObject) GTTimelineGTTimelineMinimap
}

// Init initializes the instance.
func (g GTTimelineGTTimelineMinimap) Init() GTTimelineGTTimelineMinimap {
	rv := objc.SendIfResponds[GTTimelineGTTimelineMinimap](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineMinimap) Autorelease() GTTimelineGTTimelineMinimap {
	rv := objc.SendIfResponds[GTTimelineGTTimelineMinimap](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineMinimap creates a new GTTimelineGTTimelineMinimap instance.
func NewGTTimelineGTTimelineMinimap() GTTimelineGTTimelineMinimap {
	class := getGTTimelineGTTimelineMinimapClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineMinimap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineMinimapWithTracksVerticalFocusTrack(tracks objectivec.IObject, track objectivec.IObject) GTTimelineGTTimelineMinimap {
	instance := getGTTimelineGTTimelineMinimapClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTracks:verticalFocusTrack:"), tracks, track)
	return GTTimelineGTTimelineMinimapFromID(rv)
}

func (g GTTimelineGTTimelineMinimap) InitWithTracksVerticalFocusTrack(tracks objectivec.IObject, track objectivec.IObject) GTTimelineGTTimelineMinimap {
	rv := objc.SendIfResponds[GTTimelineGTTimelineMinimap](g.ID, objc.Sel("initWithTracks:verticalFocusTrack:"), tracks, track)
	return rv
}
