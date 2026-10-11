// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineTrack] class.
var (
	_GTTimelineTrackClass     GTTimelineTrackClass
	_GTTimelineTrackClassOnce sync.Once
)

func getGTTimelineTrackClass() GTTimelineTrackClass {
	_GTTimelineTrackClassOnce.Do(func() {
		_GTTimelineTrackClass = GTTimelineTrackClass{class: objc.GetClass("_TtC10GTTimeline15GTTimelineTrack")}
	})
	return _GTTimelineTrackClass
}

// GetGTTimelineTrackClass returns the class object for _TtC10GTTimeline15GTTimelineTrack.
func GetGTTimelineTrackClass() GTTimelineTrackClass {
	return getGTTimelineTrackClass()
}

type GTTimelineTrackClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineTrackClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineTrackClass) Alloc() GTTimelineTrack {
	rv := objc.SendIfResponds[GTTimelineTrack](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineTrack.InitWithRunnerNameShortDescriptionTooltipSubtracksHeightIsDisclosedTag]
//   - [GTTimelineTrack.Runner]
//   - [GTTimelineTrack.SetRunner]
//   - [GTTimelineTrack.Name]
//   - [GTTimelineTrack.SetName]
//   - [GTTimelineTrack.ShortDescription]
//   - [GTTimelineTrack.SetShortDescription]
//   - [GTTimelineTrack.Tooltip]
//   - [GTTimelineTrack.SetTooltip]
//   - [GTTimelineTrack.Padding]
//   - [GTTimelineTrack.SetPadding]
//   - [GTTimelineTrack.Tag]
type GTTimelineTrack struct {
	objectivec.Object
}

// GTTimelineTrackFromID constructs a [GTTimelineTrack] from an objc.ID.
func GTTimelineTrackFromID(id objc.ID) GTTimelineTrack {
	return GTTimelineTrack{objectivec.Object{ID: id}}
}

// Ensure GTTimelineTrack implements IGTTimelineTrack.
var _ IGTTimelineTrack = GTTimelineTrack{}

// An interface definition for the [GTTimelineTrack] class.
//
// # Methods
//
//   - [IGTTimelineTrack.InitWithRunnerNameShortDescriptionTooltipSubtracksHeightIsDisclosedTag]
//   - [IGTTimelineTrack.Runner]
//   - [IGTTimelineTrack.SetRunner]
//   - [IGTTimelineTrack.Name]
//   - [IGTTimelineTrack.SetName]
//   - [IGTTimelineTrack.ShortDescription]
//   - [IGTTimelineTrack.SetShortDescription]
//   - [IGTTimelineTrack.Tooltip]
//   - [IGTTimelineTrack.SetTooltip]
//   - [IGTTimelineTrack.Padding]
//   - [IGTTimelineTrack.SetPadding]
//   - [IGTTimelineTrack.Tag]
type IGTTimelineTrack interface {
	objectivec.IObject

	// Topic: Methods

	InitWithRunnerNameShortDescriptionTooltipSubtracksHeightIsDisclosedTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, subtracks objectivec.IObject, height int64, disclosed bool, tag objectivec.IObject) GTTimelineTrack
	Runner() unsafe.Pointer
	SetRunner(value unsafe.Pointer)
	Name() string
	SetName(value string)
	ShortDescription() string
	SetShortDescription(value string)
	Tooltip() string
	SetTooltip(value string)
	Padding() int64
	SetPadding(value int64)
	Tag() objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineTrack) Init() GTTimelineTrack {
	rv := objc.SendIfResponds[GTTimelineTrack](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineTrack) Autorelease() GTTimelineTrack {
	rv := objc.SendIfResponds[GTTimelineTrack](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineTrack creates a new GTTimelineTrack instance.
func NewGTTimelineTrack() GTTimelineTrack {
	class := getGTTimelineTrackClass()
	rv := objc.SendIfResponds[GTTimelineTrack](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline15GTTimelineTrackWithRunnerNameShortDescriptionTooltipSubtracksHeightIsDisclosedTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, subtracks objectivec.IObject, height int64, disclosed bool, tag objectivec.IObject) GTTimelineTrack {
	instance := getGTTimelineTrackClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRunner:name:shortDescription:tooltip:subtracks:height:isDisclosed:tag:"), runner, name, description, tooltip, subtracks, height, disclosed, tag)
	return GTTimelineTrackFromID(rv)
}

func (g GTTimelineTrack) InitWithRunnerNameShortDescriptionTooltipSubtracksHeightIsDisclosedTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, subtracks objectivec.IObject, height int64, disclosed bool, tag objectivec.IObject) GTTimelineTrack {
	rv := objc.SendIfResponds[GTTimelineTrack](g.ID, objc.Sel("initWithRunner:name:shortDescription:tooltip:subtracks:height:isDisclosed:tag:"), runner, name, description, tooltip, subtracks, height, disclosed, tag)
	return rv
}

func (g GTTimelineTrack) Runner() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("runner"))
	return rv
}
func (g GTTimelineTrack) SetRunner(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRunner:"), value)
}
func (g GTTimelineTrack) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTTimelineTrack) SetName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setName:"), objc.String(value))
}
func (g GTTimelineTrack) ShortDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("shortDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTTimelineTrack) SetShortDescription(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShortDescription:"), objc.String(value))
}
func (g GTTimelineTrack) Tooltip() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tooltip"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTTimelineTrack) SetTooltip(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTooltip:"), objc.String(value))
}
func (g GTTimelineTrack) Padding() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("padding"))
	return rv
}
func (g GTTimelineTrack) SetPadding(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPadding:"), value)
}
func (g GTTimelineTrack) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
