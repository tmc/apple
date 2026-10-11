// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineMinimapTrack] class.
var (
	_GTTimelineMinimapTrackClass     GTTimelineMinimapTrackClass
	_GTTimelineMinimapTrackClassOnce sync.Once
)

func getGTTimelineMinimapTrackClass() GTTimelineMinimapTrackClass {
	_GTTimelineMinimapTrackClassOnce.Do(func() {
		_GTTimelineMinimapTrackClass = GTTimelineMinimapTrackClass{class: objc.GetClass("_TtC10GTTimeline22GTTimelineMinimapTrack")}
	})
	return _GTTimelineMinimapTrackClass
}

// GetGTTimelineMinimapTrackClass returns the class object for _TtC10GTTimeline22GTTimelineMinimapTrack.
func GetGTTimelineMinimapTrackClass() GTTimelineMinimapTrackClass {
	return getGTTimelineMinimapTrackClass()
}

type GTTimelineMinimapTrackClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineMinimapTrackClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineMinimapTrackClass) Alloc() GTTimelineMinimapTrack {
	rv := objc.SendIfResponds[GTTimelineMinimapTrack](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineMinimapTrack.InitWithRunnerNameShortDescriptionTooltipHeightTag]
type GTTimelineMinimapTrack struct {
	GTTimelineTrack
}

// GTTimelineMinimapTrackFromID constructs a [GTTimelineMinimapTrack] from an objc.ID.
func GTTimelineMinimapTrackFromID(id objc.ID) GTTimelineMinimapTrack {
	return GTTimelineMinimapTrack{GTTimelineTrack: GTTimelineTrackFromID(id)}
}

// Ensure GTTimelineMinimapTrack implements IGTTimelineMinimapTrack.
var _ IGTTimelineMinimapTrack = GTTimelineMinimapTrack{}

// An interface definition for the [GTTimelineMinimapTrack] class.
//
// # Methods
//
//   - [IGTTimelineMinimapTrack.InitWithRunnerNameShortDescriptionTooltipHeightTag]
type IGTTimelineMinimapTrack interface {
	IGTTimelineTrack

	// Topic: Methods

	InitWithRunnerNameShortDescriptionTooltipHeightTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, height int64, tag objectivec.IObject) GTTimelineMinimapTrack
}

// Init initializes the instance.
func (g GTTimelineMinimapTrack) Init() GTTimelineMinimapTrack {
	rv := objc.SendIfResponds[GTTimelineMinimapTrack](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineMinimapTrack) Autorelease() GTTimelineMinimapTrack {
	rv := objc.SendIfResponds[GTTimelineMinimapTrack](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineMinimapTrack creates a new GTTimelineMinimapTrack instance.
func NewGTTimelineMinimapTrack() GTTimelineMinimapTrack {
	class := getGTTimelineMinimapTrackClass()
	rv := objc.SendIfResponds[GTTimelineMinimapTrack](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline22GTTimelineMinimapTrackWithRunnerNameShortDescriptionTooltipHeightTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, height int64, tag objectivec.IObject) GTTimelineMinimapTrack {
	instance := getGTTimelineMinimapTrackClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRunner:name:shortDescription:tooltip:height:tag:"), runner, name, description, tooltip, height, tag)
	return GTTimelineMinimapTrackFromID(rv)
}

func NewTtC10GTTimeline22GTTimelineMinimapTrackWithRunnerNameShortDescriptionTooltipSubtracksHeightIsDisclosedTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, subtracks objectivec.IObject, height int64, disclosed bool, tag objectivec.IObject) GTTimelineMinimapTrack {
	instance := getGTTimelineMinimapTrackClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRunner:name:shortDescription:tooltip:subtracks:height:isDisclosed:tag:"), runner, name, description, tooltip, subtracks, height, disclosed, tag)
	return GTTimelineMinimapTrackFromID(rv)
}

func (g GTTimelineMinimapTrack) InitWithRunnerNameShortDescriptionTooltipHeightTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, height int64, tag objectivec.IObject) GTTimelineMinimapTrack {
	rv := objc.SendIfResponds[GTTimelineMinimapTrack](g.ID, objc.Sel("initWithRunner:name:shortDescription:tooltip:height:tag:"), runner, name, description, tooltip, height, tag)
	return rv
}
