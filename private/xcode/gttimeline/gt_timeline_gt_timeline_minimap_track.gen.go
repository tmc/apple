// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineMinimapTrack] class.
var (
	_GTTimelineGTTimelineMinimapTrackClass     GTTimelineGTTimelineMinimapTrackClass
	_GTTimelineGTTimelineMinimapTrackClassOnce sync.Once
)

func getGTTimelineGTTimelineMinimapTrackClass() GTTimelineGTTimelineMinimapTrackClass {
	_GTTimelineGTTimelineMinimapTrackClassOnce.Do(func() {
		_GTTimelineGTTimelineMinimapTrackClass = GTTimelineGTTimelineMinimapTrackClass{class: objc.GetClass("GTTimeline.GTTimelineMinimapTrack")}
	})
	return _GTTimelineGTTimelineMinimapTrackClass
}

// GetGTTimelineGTTimelineMinimapTrackClass returns the class object for GTTimeline.GTTimelineMinimapTrack.
func GetGTTimelineGTTimelineMinimapTrackClass() GTTimelineGTTimelineMinimapTrackClass {
	return getGTTimelineGTTimelineMinimapTrackClass()
}

type GTTimelineGTTimelineMinimapTrackClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineMinimapTrackClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineMinimapTrackClass) Alloc() GTTimelineGTTimelineMinimapTrack {
	rv := objc.SendIfResponds[GTTimelineGTTimelineMinimapTrack](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineMinimapTrack.InitWithRunnerNameShortDescriptionTooltipHeightTag]
type GTTimelineGTTimelineMinimapTrack struct {
	GTTimelineGTTimelineTrack
}

// GTTimelineGTTimelineMinimapTrackFromID constructs a [GTTimelineGTTimelineMinimapTrack] from an objc.ID.
func GTTimelineGTTimelineMinimapTrackFromID(id objc.ID) GTTimelineGTTimelineMinimapTrack {
	return GTTimelineGTTimelineMinimapTrack{GTTimelineGTTimelineTrack: GTTimelineGTTimelineTrackFromID(id)}
}

// Ensure GTTimelineGTTimelineMinimapTrack implements IGTTimelineGTTimelineMinimapTrack.
var _ IGTTimelineGTTimelineMinimapTrack = GTTimelineGTTimelineMinimapTrack{}

// An interface definition for the [GTTimelineGTTimelineMinimapTrack] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineMinimapTrack.InitWithRunnerNameShortDescriptionTooltipHeightTag]
type IGTTimelineGTTimelineMinimapTrack interface {
	IGTTimelineGTTimelineTrack

	// Topic: Methods

	InitWithRunnerNameShortDescriptionTooltipHeightTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, height int64, tag objectivec.IObject) GTTimelineGTTimelineMinimapTrack
}

// Init initializes the instance.
func (g GTTimelineGTTimelineMinimapTrack) Init() GTTimelineGTTimelineMinimapTrack {
	rv := objc.SendIfResponds[GTTimelineGTTimelineMinimapTrack](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineMinimapTrack) Autorelease() GTTimelineGTTimelineMinimapTrack {
	rv := objc.SendIfResponds[GTTimelineGTTimelineMinimapTrack](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineMinimapTrack creates a new GTTimelineGTTimelineMinimapTrack instance.
func NewGTTimelineGTTimelineMinimapTrack() GTTimelineGTTimelineMinimapTrack {
	class := getGTTimelineGTTimelineMinimapTrackClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineMinimapTrack](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineMinimapTrackWithRunnerNameShortDescriptionTooltipHeightTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, height int64, tag objectivec.IObject) GTTimelineGTTimelineMinimapTrack {
	instance := getGTTimelineGTTimelineMinimapTrackClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRunner:name:shortDescription:tooltip:height:tag:"), runner, name, description, tooltip, height, tag)
	return GTTimelineGTTimelineMinimapTrackFromID(rv)
}

func NewGTTimelineGTTimelineMinimapTrackWithRunnerNameShortDescriptionTooltipSubtracksHeightIsDisclosedTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, subtracks objectivec.IObject, height int64, disclosed bool, tag objectivec.IObject) GTTimelineGTTimelineMinimapTrack {
	instance := getGTTimelineGTTimelineMinimapTrackClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRunner:name:shortDescription:tooltip:subtracks:height:isDisclosed:tag:"), runner, name, description, tooltip, subtracks, height, disclosed, tag)
	return GTTimelineGTTimelineMinimapTrackFromID(rv)
}

func (g GTTimelineGTTimelineMinimapTrack) InitWithRunnerNameShortDescriptionTooltipHeightTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, height int64, tag objectivec.IObject) GTTimelineGTTimelineMinimapTrack {
	rv := objc.SendIfResponds[GTTimelineGTTimelineMinimapTrack](g.ID, objc.Sel("initWithRunner:name:shortDescription:tooltip:height:tag:"), runner, name, description, tooltip, height, tag)
	return rv
}
