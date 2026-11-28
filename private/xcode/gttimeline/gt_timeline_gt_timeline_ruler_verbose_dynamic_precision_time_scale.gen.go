// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale] class.
var (
	_GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass     GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass
	_GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClassOnce sync.Once
)

func getGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass() GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass {
	_GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClassOnce.Do(func() {
		_GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass = GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass{class: objc.GetClass("GTTimeline.GTTimelineRulerVerboseDynamicPrecisionTimeScale")}
	})
	return _GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass
}

// GetGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass returns the class object for GTTimeline.GTTimelineRulerVerboseDynamicPrecisionTimeScale.
func GetGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass() GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass {
	return getGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass()
}

type GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass) Alloc() GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale.InitWithMinGranularity]
type GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale struct {
	objectivec.Object
}

// GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleFromID constructs a [GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale] from an objc.ID.
func GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleFromID(id objc.ID) GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale {
	return GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale implements IGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale.
var _ IGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale = GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale{}

// An interface definition for the [GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale.InitWithMinGranularity]
type IGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale interface {
	objectivec.IObject

	// Topic: Methods

	InitWithMinGranularity(granularity uint32) GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale
}

// Init initializes the instance.
func (g GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale) Init() GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale) Autorelease() GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale creates a new GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale instance.
func NewGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale() GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale {
	class := getGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleWithMinGranularity(granularity uint32) GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale {
	instance := getGTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMinGranularity:"), granularity)
	return GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScaleFromID(rv)
}

func (g GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale) InitWithMinGranularity(granularity uint32) GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerVerboseDynamicPrecisionTimeScale](g.ID, objc.Sel("initWithMinGranularity:"), granularity)
	return rv
}
