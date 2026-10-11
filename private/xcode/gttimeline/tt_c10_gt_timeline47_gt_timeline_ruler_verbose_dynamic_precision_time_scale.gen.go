// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineRulerVerboseDynamicPrecisionTimeScale] class.
var (
	_GTTimelineRulerVerboseDynamicPrecisionTimeScaleClass     GTTimelineRulerVerboseDynamicPrecisionTimeScaleClass
	_GTTimelineRulerVerboseDynamicPrecisionTimeScaleClassOnce sync.Once
)

func getGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass() GTTimelineRulerVerboseDynamicPrecisionTimeScaleClass {
	_GTTimelineRulerVerboseDynamicPrecisionTimeScaleClassOnce.Do(func() {
		_GTTimelineRulerVerboseDynamicPrecisionTimeScaleClass = GTTimelineRulerVerboseDynamicPrecisionTimeScaleClass{class: objc.GetClass("_TtC10GTTimeline47GTTimelineRulerVerboseDynamicPrecisionTimeScale")}
	})
	return _GTTimelineRulerVerboseDynamicPrecisionTimeScaleClass
}

// GetGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass returns the class object for _TtC10GTTimeline47GTTimelineRulerVerboseDynamicPrecisionTimeScale.
func GetGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass() GTTimelineRulerVerboseDynamicPrecisionTimeScaleClass {
	return getGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass()
}

type GTTimelineRulerVerboseDynamicPrecisionTimeScaleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineRulerVerboseDynamicPrecisionTimeScaleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineRulerVerboseDynamicPrecisionTimeScaleClass) Alloc() GTTimelineRulerVerboseDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerVerboseDynamicPrecisionTimeScale](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineRulerVerboseDynamicPrecisionTimeScale.InitWithMinGranularity]
type GTTimelineRulerVerboseDynamicPrecisionTimeScale struct {
	objectivec.Object
}

// GTTimelineRulerVerboseDynamicPrecisionTimeScaleFromID constructs a [GTTimelineRulerVerboseDynamicPrecisionTimeScale] from an objc.ID.
func GTTimelineRulerVerboseDynamicPrecisionTimeScaleFromID(id objc.ID) GTTimelineRulerVerboseDynamicPrecisionTimeScale {
	return GTTimelineRulerVerboseDynamicPrecisionTimeScale{objectivec.Object{ID: id}}
}

// Ensure GTTimelineRulerVerboseDynamicPrecisionTimeScale implements IGTTimelineRulerVerboseDynamicPrecisionTimeScale.
var _ IGTTimelineRulerVerboseDynamicPrecisionTimeScale = GTTimelineRulerVerboseDynamicPrecisionTimeScale{}

// An interface definition for the [GTTimelineRulerVerboseDynamicPrecisionTimeScale] class.
//
// # Methods
//
//   - [IGTTimelineRulerVerboseDynamicPrecisionTimeScale.InitWithMinGranularity]
type IGTTimelineRulerVerboseDynamicPrecisionTimeScale interface {
	objectivec.IObject

	// Topic: Methods

	InitWithMinGranularity(granularity uint32) GTTimelineRulerVerboseDynamicPrecisionTimeScale
}

// Init initializes the instance.
func (g GTTimelineRulerVerboseDynamicPrecisionTimeScale) Init() GTTimelineRulerVerboseDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerVerboseDynamicPrecisionTimeScale](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineRulerVerboseDynamicPrecisionTimeScale) Autorelease() GTTimelineRulerVerboseDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerVerboseDynamicPrecisionTimeScale](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineRulerVerboseDynamicPrecisionTimeScale creates a new GTTimelineRulerVerboseDynamicPrecisionTimeScale instance.
func NewGTTimelineRulerVerboseDynamicPrecisionTimeScale() GTTimelineRulerVerboseDynamicPrecisionTimeScale {
	class := getGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass()
	rv := objc.SendIfResponds[GTTimelineRulerVerboseDynamicPrecisionTimeScale](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline47GTTimelineRulerVerboseDynamicPrecisionTimeScaleWithMinGranularity(granularity uint32) GTTimelineRulerVerboseDynamicPrecisionTimeScale {
	instance := getGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMinGranularity:"), granularity)
	return GTTimelineRulerVerboseDynamicPrecisionTimeScaleFromID(rv)
}

func (g GTTimelineRulerVerboseDynamicPrecisionTimeScale) InitWithMinGranularity(granularity uint32) GTTimelineRulerVerboseDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerVerboseDynamicPrecisionTimeScale](g.ID, objc.Sel("initWithMinGranularity:"), granularity)
	return rv
}
