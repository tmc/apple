// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineRulerPercentageTimeScale] class.
var (
	_GTTimelineGTTimelineRulerPercentageTimeScaleClass     GTTimelineGTTimelineRulerPercentageTimeScaleClass
	_GTTimelineGTTimelineRulerPercentageTimeScaleClassOnce sync.Once
)

func getGTTimelineGTTimelineRulerPercentageTimeScaleClass() GTTimelineGTTimelineRulerPercentageTimeScaleClass {
	_GTTimelineGTTimelineRulerPercentageTimeScaleClassOnce.Do(func() {
		_GTTimelineGTTimelineRulerPercentageTimeScaleClass = GTTimelineGTTimelineRulerPercentageTimeScaleClass{class: objc.GetClass("GTTimeline.GTTimelineRulerPercentageTimeScale")}
	})
	return _GTTimelineGTTimelineRulerPercentageTimeScaleClass
}

// GetGTTimelineGTTimelineRulerPercentageTimeScaleClass returns the class object for GTTimeline.GTTimelineRulerPercentageTimeScale.
func GetGTTimelineGTTimelineRulerPercentageTimeScaleClass() GTTimelineGTTimelineRulerPercentageTimeScaleClass {
	return getGTTimelineGTTimelineRulerPercentageTimeScaleClass()
}

type GTTimelineGTTimelineRulerPercentageTimeScaleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineRulerPercentageTimeScaleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineRulerPercentageTimeScaleClass) Alloc() GTTimelineGTTimelineRulerPercentageTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerPercentageTimeScale](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineRulerPercentageTimeScale struct {
	objectivec.Object
}

// GTTimelineGTTimelineRulerPercentageTimeScaleFromID constructs a [GTTimelineGTTimelineRulerPercentageTimeScale] from an objc.ID.
func GTTimelineGTTimelineRulerPercentageTimeScaleFromID(id objc.ID) GTTimelineGTTimelineRulerPercentageTimeScale {
	return GTTimelineGTTimelineRulerPercentageTimeScale{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineRulerPercentageTimeScale implements IGTTimelineGTTimelineRulerPercentageTimeScale.
var _ IGTTimelineGTTimelineRulerPercentageTimeScale = GTTimelineGTTimelineRulerPercentageTimeScale{}

// An interface definition for the [GTTimelineGTTimelineRulerPercentageTimeScale] class.
type IGTTimelineGTTimelineRulerPercentageTimeScale interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineGTTimelineRulerPercentageTimeScale) Init() GTTimelineGTTimelineRulerPercentageTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerPercentageTimeScale](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineRulerPercentageTimeScale) Autorelease() GTTimelineGTTimelineRulerPercentageTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerPercentageTimeScale](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineRulerPercentageTimeScale creates a new GTTimelineGTTimelineRulerPercentageTimeScale instance.
func NewGTTimelineGTTimelineRulerPercentageTimeScale() GTTimelineGTTimelineRulerPercentageTimeScale {
	class := getGTTimelineGTTimelineRulerPercentageTimeScaleClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerPercentageTimeScale](objc.ID(class.class), objc.Sel("new"))
	return rv
}
