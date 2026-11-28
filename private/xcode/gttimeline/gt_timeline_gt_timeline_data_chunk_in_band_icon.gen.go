// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDataChunkInBandIcon] class.
var (
	_GTTimelineGTTimelineDataChunkInBandIconClass     GTTimelineGTTimelineDataChunkInBandIconClass
	_GTTimelineGTTimelineDataChunkInBandIconClassOnce sync.Once
)

func getGTTimelineGTTimelineDataChunkInBandIconClass() GTTimelineGTTimelineDataChunkInBandIconClass {
	_GTTimelineGTTimelineDataChunkInBandIconClassOnce.Do(func() {
		_GTTimelineGTTimelineDataChunkInBandIconClass = GTTimelineGTTimelineDataChunkInBandIconClass{class: objc.GetClass("GTTimeline.GTTimelineDataChunkInBandIcon")}
	})
	return _GTTimelineGTTimelineDataChunkInBandIconClass
}

// GetGTTimelineGTTimelineDataChunkInBandIconClass returns the class object for GTTimeline.GTTimelineDataChunkInBandIcon.
func GetGTTimelineGTTimelineDataChunkInBandIconClass() GTTimelineGTTimelineDataChunkInBandIconClass {
	return getGTTimelineGTTimelineDataChunkInBandIconClass()
}

type GTTimelineGTTimelineDataChunkInBandIconClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataChunkInBandIconClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataChunkInBandIconClass) Alloc() GTTimelineGTTimelineDataChunkInBandIcon {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandIcon](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineDataChunkInBandIcon.InitWithIconTimeWidthHeightHorizontalGravity]
type GTTimelineGTTimelineDataChunkInBandIcon struct {
	objectivec.Object
}

// GTTimelineGTTimelineDataChunkInBandIconFromID constructs a [GTTimelineGTTimelineDataChunkInBandIcon] from an objc.ID.
func GTTimelineGTTimelineDataChunkInBandIconFromID(id objc.ID) GTTimelineGTTimelineDataChunkInBandIcon {
	return GTTimelineGTTimelineDataChunkInBandIcon{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDataChunkInBandIcon implements IGTTimelineGTTimelineDataChunkInBandIcon.
var _ IGTTimelineGTTimelineDataChunkInBandIcon = GTTimelineGTTimelineDataChunkInBandIcon{}

// An interface definition for the [GTTimelineGTTimelineDataChunkInBandIcon] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineDataChunkInBandIcon.InitWithIconTimeWidthHeightHorizontalGravity]
type IGTTimelineGTTimelineDataChunkInBandIcon interface {
	objectivec.IObject

	// Topic: Methods

	InitWithIconTimeWidthHeightHorizontalGravity(icon objectivec.IObject, time uint64, width int64, height int64, gravity int64) GTTimelineGTTimelineDataChunkInBandIcon
}

// Init initializes the instance.
func (g GTTimelineGTTimelineDataChunkInBandIcon) Init() GTTimelineGTTimelineDataChunkInBandIcon {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandIcon](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataChunkInBandIcon) Autorelease() GTTimelineGTTimelineDataChunkInBandIcon {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandIcon](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineDataChunkInBandIcon creates a new GTTimelineGTTimelineDataChunkInBandIcon instance.
func NewGTTimelineGTTimelineDataChunkInBandIcon() GTTimelineGTTimelineDataChunkInBandIcon {
	class := getGTTimelineGTTimelineDataChunkInBandIconClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandIcon](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineDataChunkInBandIconWithIconTimeWidthHeightHorizontalGravity(icon objectivec.IObject, time uint64, width int64, height int64, gravity int64) GTTimelineGTTimelineDataChunkInBandIcon {
	instance := getGTTimelineGTTimelineDataChunkInBandIconClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIcon:time:width:height:horizontalGravity:"), icon, time, width, height, gravity)
	return GTTimelineGTTimelineDataChunkInBandIconFromID(rv)
}

func (g GTTimelineGTTimelineDataChunkInBandIcon) InitWithIconTimeWidthHeightHorizontalGravity(icon objectivec.IObject, time uint64, width int64, height int64, gravity int64) GTTimelineGTTimelineDataChunkInBandIcon {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkInBandIcon](g.ID, objc.Sel("initWithIcon:time:width:height:horizontalGravity:"), icon, time, width, height, gravity)
	return rv
}
