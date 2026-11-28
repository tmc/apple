// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineTrack] class.
var (
	_GTTimelineGTTimelineTrackClass     GTTimelineGTTimelineTrackClass
	_GTTimelineGTTimelineTrackClassOnce sync.Once
)

func getGTTimelineGTTimelineTrackClass() GTTimelineGTTimelineTrackClass {
	_GTTimelineGTTimelineTrackClassOnce.Do(func() {
		_GTTimelineGTTimelineTrackClass = GTTimelineGTTimelineTrackClass{class: objc.GetClass("GTTimeline.GTTimelineTrack")}
	})
	return _GTTimelineGTTimelineTrackClass
}

// GetGTTimelineGTTimelineTrackClass returns the class object for GTTimeline.GTTimelineTrack.
func GetGTTimelineGTTimelineTrackClass() GTTimelineGTTimelineTrackClass {
	return getGTTimelineGTTimelineTrackClass()
}

type GTTimelineGTTimelineTrackClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineTrackClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineTrackClass) Alloc() GTTimelineGTTimelineTrack {
	rv := objc.SendIfResponds[GTTimelineGTTimelineTrack](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineTrack.Name]
//   - [GTTimelineGTTimelineTrack.SetName]
//   - [GTTimelineGTTimelineTrack.Padding]
//   - [GTTimelineGTTimelineTrack.SetPadding]
//   - [GTTimelineGTTimelineTrack.Runner]
//   - [GTTimelineGTTimelineTrack.SetRunner]
//   - [GTTimelineGTTimelineTrack.ShortDescription]
//   - [GTTimelineGTTimelineTrack.SetShortDescription]
//   - [GTTimelineGTTimelineTrack.Tag]
//   - [GTTimelineGTTimelineTrack.Tooltip]
//   - [GTTimelineGTTimelineTrack.SetTooltip]
//   - [GTTimelineGTTimelineTrack.InitWithRunnerNameShortDescriptionTooltipSubtracksHeightIsDisclosedTag]
type GTTimelineGTTimelineTrack struct {
	objectivec.Object
}

// GTTimelineGTTimelineTrackFromID constructs a [GTTimelineGTTimelineTrack] from an objc.ID.
func GTTimelineGTTimelineTrackFromID(id objc.ID) GTTimelineGTTimelineTrack {
	return GTTimelineGTTimelineTrack{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineTrack implements IGTTimelineGTTimelineTrack.
var _ IGTTimelineGTTimelineTrack = GTTimelineGTTimelineTrack{}

// An interface definition for the [GTTimelineGTTimelineTrack] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineTrack.Name]
//   - [IGTTimelineGTTimelineTrack.SetName]
//   - [IGTTimelineGTTimelineTrack.Padding]
//   - [IGTTimelineGTTimelineTrack.SetPadding]
//   - [IGTTimelineGTTimelineTrack.Runner]
//   - [IGTTimelineGTTimelineTrack.SetRunner]
//   - [IGTTimelineGTTimelineTrack.ShortDescription]
//   - [IGTTimelineGTTimelineTrack.SetShortDescription]
//   - [IGTTimelineGTTimelineTrack.Tag]
//   - [IGTTimelineGTTimelineTrack.Tooltip]
//   - [IGTTimelineGTTimelineTrack.SetTooltip]
//   - [IGTTimelineGTTimelineTrack.InitWithRunnerNameShortDescriptionTooltipSubtracksHeightIsDisclosedTag]
type IGTTimelineGTTimelineTrack interface {
	objectivec.IObject

	// Topic: Methods

	Name() string
	SetName(value string)
	Padding() int64
	SetPadding(value int64)
	Runner() unsafe.Pointer
	SetRunner(value unsafe.Pointer)
	ShortDescription() string
	SetShortDescription(value string)
	Tag() objectivec.IObject
	Tooltip() string
	SetTooltip(value string)
	InitWithRunnerNameShortDescriptionTooltipSubtracksHeightIsDisclosedTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, subtracks objectivec.IObject, height int64, disclosed bool, tag objectivec.IObject) GTTimelineGTTimelineTrack
}

// Init initializes the instance.
func (g GTTimelineGTTimelineTrack) Init() GTTimelineGTTimelineTrack {
	rv := objc.SendIfResponds[GTTimelineGTTimelineTrack](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineTrack) Autorelease() GTTimelineGTTimelineTrack {
	rv := objc.SendIfResponds[GTTimelineGTTimelineTrack](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineTrack creates a new GTTimelineGTTimelineTrack instance.
func NewGTTimelineGTTimelineTrack() GTTimelineGTTimelineTrack {
	class := getGTTimelineGTTimelineTrackClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineTrack](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineTrackWithRunnerNameShortDescriptionTooltipSubtracksHeightIsDisclosedTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, subtracks objectivec.IObject, height int64, disclosed bool, tag objectivec.IObject) GTTimelineGTTimelineTrack {
	instance := getGTTimelineGTTimelineTrackClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRunner:name:shortDescription:tooltip:subtracks:height:isDisclosed:tag:"), runner, name, description, tooltip, subtracks, height, disclosed, tag)
	return GTTimelineGTTimelineTrackFromID(rv)
}

func (g GTTimelineGTTimelineTrack) InitWithRunnerNameShortDescriptionTooltipSubtracksHeightIsDisclosedTag(runner objectivec.IObject, name objectivec.IObject, description objectivec.IObject, tooltip objectivec.IObject, subtracks objectivec.IObject, height int64, disclosed bool, tag objectivec.IObject) GTTimelineGTTimelineTrack {
	rv := objc.SendIfResponds[GTTimelineGTTimelineTrack](g.ID, objc.Sel("initWithRunner:name:shortDescription:tooltip:subtracks:height:isDisclosed:tag:"), runner, name, description, tooltip, subtracks, height, disclosed, tag)
	return rv
}

func (g GTTimelineGTTimelineTrack) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTTimelineGTTimelineTrack) SetName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setName:"), objc.String(value))
}
func (g GTTimelineGTTimelineTrack) Padding() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("padding"))
	return rv
}
func (g GTTimelineGTTimelineTrack) SetPadding(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPadding:"), value)
}
func (g GTTimelineGTTimelineTrack) Runner() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("runner"))
	return rv
}
func (g GTTimelineGTTimelineTrack) SetRunner(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRunner:"), value)
}
func (g GTTimelineGTTimelineTrack) ShortDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("shortDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTTimelineGTTimelineTrack) SetShortDescription(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShortDescription:"), objc.String(value))
}
func (g GTTimelineGTTimelineTrack) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineGTTimelineTrack) Tooltip() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tooltip"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTTimelineGTTimelineTrack) SetTooltip(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTooltip:"), objc.String(value))
}
