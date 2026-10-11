// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineRulerPercentageTimeScale] class.
var (
	_GTTimelineRulerPercentageTimeScaleClass     GTTimelineRulerPercentageTimeScaleClass
	_GTTimelineRulerPercentageTimeScaleClassOnce sync.Once
)

func getGTTimelineRulerPercentageTimeScaleClass() GTTimelineRulerPercentageTimeScaleClass {
	_GTTimelineRulerPercentageTimeScaleClassOnce.Do(func() {
		_GTTimelineRulerPercentageTimeScaleClass = GTTimelineRulerPercentageTimeScaleClass{class: objc.GetClass("_TtC10GTTimeline34GTTimelineRulerPercentageTimeScale")}
	})
	return _GTTimelineRulerPercentageTimeScaleClass
}

// GetGTTimelineRulerPercentageTimeScaleClass returns the class object for _TtC10GTTimeline34GTTimelineRulerPercentageTimeScale.
func GetGTTimelineRulerPercentageTimeScaleClass() GTTimelineRulerPercentageTimeScaleClass {
	return getGTTimelineRulerPercentageTimeScaleClass()
}

type GTTimelineRulerPercentageTimeScaleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineRulerPercentageTimeScaleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineRulerPercentageTimeScaleClass) Alloc() GTTimelineRulerPercentageTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerPercentageTimeScale](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineRulerPercentageTimeScale struct {
	objectivec.Object
}

// GTTimelineRulerPercentageTimeScaleFromID constructs a [GTTimelineRulerPercentageTimeScale] from an objc.ID.
func GTTimelineRulerPercentageTimeScaleFromID(id objc.ID) GTTimelineRulerPercentageTimeScale {
	return GTTimelineRulerPercentageTimeScale{objectivec.Object{ID: id}}
}

// Ensure GTTimelineRulerPercentageTimeScale implements IGTTimelineRulerPercentageTimeScale.
var _ IGTTimelineRulerPercentageTimeScale = GTTimelineRulerPercentageTimeScale{}

// An interface definition for the [GTTimelineRulerPercentageTimeScale] class.
type IGTTimelineRulerPercentageTimeScale interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineRulerPercentageTimeScale) Init() GTTimelineRulerPercentageTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerPercentageTimeScale](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineRulerPercentageTimeScale) Autorelease() GTTimelineRulerPercentageTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerPercentageTimeScale](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineRulerPercentageTimeScale creates a new GTTimelineRulerPercentageTimeScale instance.
func NewGTTimelineRulerPercentageTimeScale() GTTimelineRulerPercentageTimeScale {
	class := getGTTimelineRulerPercentageTimeScaleClass()
	rv := objc.SendIfResponds[GTTimelineRulerPercentageTimeScale](objc.ID(class.class), objc.Sel("new"))
	return rv
}
