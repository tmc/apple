// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineRulerDynamicPrecisionTimeScale] class.
var (
	_GTTimelineRulerDynamicPrecisionTimeScaleClass     GTTimelineRulerDynamicPrecisionTimeScaleClass
	_GTTimelineRulerDynamicPrecisionTimeScaleClassOnce sync.Once
)

func getGTTimelineRulerDynamicPrecisionTimeScaleClass() GTTimelineRulerDynamicPrecisionTimeScaleClass {
	_GTTimelineRulerDynamicPrecisionTimeScaleClassOnce.Do(func() {
		_GTTimelineRulerDynamicPrecisionTimeScaleClass = GTTimelineRulerDynamicPrecisionTimeScaleClass{class: objc.GetClass("_TtC10GTTimeline40GTTimelineRulerDynamicPrecisionTimeScale")}
	})
	return _GTTimelineRulerDynamicPrecisionTimeScaleClass
}

// GetGTTimelineRulerDynamicPrecisionTimeScaleClass returns the class object for _TtC10GTTimeline40GTTimelineRulerDynamicPrecisionTimeScale.
func GetGTTimelineRulerDynamicPrecisionTimeScaleClass() GTTimelineRulerDynamicPrecisionTimeScaleClass {
	return getGTTimelineRulerDynamicPrecisionTimeScaleClass()
}

type GTTimelineRulerDynamicPrecisionTimeScaleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineRulerDynamicPrecisionTimeScaleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineRulerDynamicPrecisionTimeScaleClass) Alloc() GTTimelineRulerDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerDynamicPrecisionTimeScale](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineRulerDynamicPrecisionTimeScale.InitWithMinGranularity]
type GTTimelineRulerDynamicPrecisionTimeScale struct {
	objectivec.Object
}

// GTTimelineRulerDynamicPrecisionTimeScaleFromID constructs a [GTTimelineRulerDynamicPrecisionTimeScale] from an objc.ID.
func GTTimelineRulerDynamicPrecisionTimeScaleFromID(id objc.ID) GTTimelineRulerDynamicPrecisionTimeScale {
	return GTTimelineRulerDynamicPrecisionTimeScale{objectivec.Object{ID: id}}
}

// Ensure GTTimelineRulerDynamicPrecisionTimeScale implements IGTTimelineRulerDynamicPrecisionTimeScale.
var _ IGTTimelineRulerDynamicPrecisionTimeScale = GTTimelineRulerDynamicPrecisionTimeScale{}

// An interface definition for the [GTTimelineRulerDynamicPrecisionTimeScale] class.
//
// # Methods
//
//   - [IGTTimelineRulerDynamicPrecisionTimeScale.InitWithMinGranularity]
type IGTTimelineRulerDynamicPrecisionTimeScale interface {
	objectivec.IObject

	// Topic: Methods

	InitWithMinGranularity(granularity uint32) GTTimelineRulerDynamicPrecisionTimeScale
}

// Init initializes the instance.
func (g GTTimelineRulerDynamicPrecisionTimeScale) Init() GTTimelineRulerDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerDynamicPrecisionTimeScale](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineRulerDynamicPrecisionTimeScale) Autorelease() GTTimelineRulerDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerDynamicPrecisionTimeScale](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineRulerDynamicPrecisionTimeScale creates a new GTTimelineRulerDynamicPrecisionTimeScale instance.
func NewGTTimelineRulerDynamicPrecisionTimeScale() GTTimelineRulerDynamicPrecisionTimeScale {
	class := getGTTimelineRulerDynamicPrecisionTimeScaleClass()
	rv := objc.SendIfResponds[GTTimelineRulerDynamicPrecisionTimeScale](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline40GTTimelineRulerDynamicPrecisionTimeScaleWithMinGranularity(granularity uint32) GTTimelineRulerDynamicPrecisionTimeScale {
	instance := getGTTimelineRulerDynamicPrecisionTimeScaleClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMinGranularity:"), granularity)
	return GTTimelineRulerDynamicPrecisionTimeScaleFromID(rv)
}

func (g GTTimelineRulerDynamicPrecisionTimeScale) InitWithMinGranularity(granularity uint32) GTTimelineRulerDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerDynamicPrecisionTimeScale](g.ID, objc.Sel("initWithMinGranularity:"), granularity)
	return rv
}
