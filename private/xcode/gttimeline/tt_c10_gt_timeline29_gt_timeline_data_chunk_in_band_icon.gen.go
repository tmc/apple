// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataChunkInBandIcon] class.
var (
	_GTTimelineDataChunkInBandIconClass     GTTimelineDataChunkInBandIconClass
	_GTTimelineDataChunkInBandIconClassOnce sync.Once
)

func getGTTimelineDataChunkInBandIconClass() GTTimelineDataChunkInBandIconClass {
	_GTTimelineDataChunkInBandIconClassOnce.Do(func() {
		_GTTimelineDataChunkInBandIconClass = GTTimelineDataChunkInBandIconClass{class: objc.GetClass("_TtC10GTTimeline29GTTimelineDataChunkInBandIcon")}
	})
	return _GTTimelineDataChunkInBandIconClass
}

// GetGTTimelineDataChunkInBandIconClass returns the class object for _TtC10GTTimeline29GTTimelineDataChunkInBandIcon.
func GetGTTimelineDataChunkInBandIconClass() GTTimelineDataChunkInBandIconClass {
	return getGTTimelineDataChunkInBandIconClass()
}

type GTTimelineDataChunkInBandIconClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkInBandIconClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkInBandIconClass) Alloc() GTTimelineDataChunkInBandIcon {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandIcon](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineDataChunkInBandIcon.InitWithIconTimeWidthHeightHorizontalGravity]
type GTTimelineDataChunkInBandIcon struct {
	objectivec.Object
}

// GTTimelineDataChunkInBandIconFromID constructs a [GTTimelineDataChunkInBandIcon] from an objc.ID.
func GTTimelineDataChunkInBandIconFromID(id objc.ID) GTTimelineDataChunkInBandIcon {
	return GTTimelineDataChunkInBandIcon{objectivec.Object{ID: id}}
}

// Ensure GTTimelineDataChunkInBandIcon implements IGTTimelineDataChunkInBandIcon.
var _ IGTTimelineDataChunkInBandIcon = GTTimelineDataChunkInBandIcon{}

// An interface definition for the [GTTimelineDataChunkInBandIcon] class.
//
// # Methods
//
//   - [IGTTimelineDataChunkInBandIcon.InitWithIconTimeWidthHeightHorizontalGravity]
type IGTTimelineDataChunkInBandIcon interface {
	objectivec.IObject

	// Topic: Methods

	InitWithIconTimeWidthHeightHorizontalGravity(icon objectivec.IObject, time uint64, width int64, height int64, gravity int64) GTTimelineDataChunkInBandIcon
}

// Init initializes the instance.
func (g GTTimelineDataChunkInBandIcon) Init() GTTimelineDataChunkInBandIcon {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandIcon](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunkInBandIcon) Autorelease() GTTimelineDataChunkInBandIcon {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandIcon](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataChunkInBandIcon creates a new GTTimelineDataChunkInBandIcon instance.
func NewGTTimelineDataChunkInBandIcon() GTTimelineDataChunkInBandIcon {
	class := getGTTimelineDataChunkInBandIconClass()
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandIcon](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline29GTTimelineDataChunkInBandIconWithIconTimeWidthHeightHorizontalGravity(icon objectivec.IObject, time uint64, width int64, height int64, gravity int64) GTTimelineDataChunkInBandIcon {
	instance := getGTTimelineDataChunkInBandIconClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIcon:time:width:height:horizontalGravity:"), icon, time, width, height, gravity)
	return GTTimelineDataChunkInBandIconFromID(rv)
}

func (g GTTimelineDataChunkInBandIcon) InitWithIconTimeWidthHeightHorizontalGravity(icon objectivec.IObject, time uint64, width int64, height int64, gravity int64) GTTimelineDataChunkInBandIcon {
	rv := objc.SendIfResponds[GTTimelineDataChunkInBandIcon](g.ID, objc.Sel("initWithIcon:time:width:height:horizontalGravity:"), icon, time, width, height, gravity)
	return rv
}
