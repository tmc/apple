// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineRulerDynamicPrecisionTimeScale] class.
var (
	_GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass     GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass
	_GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClassOnce sync.Once
)

func getGTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass() GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass {
	_GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClassOnce.Do(func() {
		_GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass = GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass{class: objc.GetClass("GTTimeline.GTTimelineRulerDynamicPrecisionTimeScale")}
	})
	return _GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass
}

// GetGTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass returns the class object for GTTimeline.GTTimelineRulerDynamicPrecisionTimeScale.
func GetGTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass() GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass {
	return getGTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass()
}

type GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass) Alloc() GTTimelineGTTimelineRulerDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerDynamicPrecisionTimeScale](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineRulerDynamicPrecisionTimeScale.InitWithMinGranularity]
type GTTimelineGTTimelineRulerDynamicPrecisionTimeScale struct {
	objectivec.Object
}

// GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleFromID constructs a [GTTimelineGTTimelineRulerDynamicPrecisionTimeScale] from an objc.ID.
func GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleFromID(id objc.ID) GTTimelineGTTimelineRulerDynamicPrecisionTimeScale {
	return GTTimelineGTTimelineRulerDynamicPrecisionTimeScale{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineRulerDynamicPrecisionTimeScale implements IGTTimelineGTTimelineRulerDynamicPrecisionTimeScale.
var _ IGTTimelineGTTimelineRulerDynamicPrecisionTimeScale = GTTimelineGTTimelineRulerDynamicPrecisionTimeScale{}

// An interface definition for the [GTTimelineGTTimelineRulerDynamicPrecisionTimeScale] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineRulerDynamicPrecisionTimeScale.InitWithMinGranularity]
type IGTTimelineGTTimelineRulerDynamicPrecisionTimeScale interface {
	objectivec.IObject

	// Topic: Methods

	InitWithMinGranularity(granularity uint32) GTTimelineGTTimelineRulerDynamicPrecisionTimeScale
}

// Init initializes the instance.
func (g GTTimelineGTTimelineRulerDynamicPrecisionTimeScale) Init() GTTimelineGTTimelineRulerDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerDynamicPrecisionTimeScale](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineRulerDynamicPrecisionTimeScale) Autorelease() GTTimelineGTTimelineRulerDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerDynamicPrecisionTimeScale](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineRulerDynamicPrecisionTimeScale creates a new GTTimelineGTTimelineRulerDynamicPrecisionTimeScale instance.
func NewGTTimelineGTTimelineRulerDynamicPrecisionTimeScale() GTTimelineGTTimelineRulerDynamicPrecisionTimeScale {
	class := getGTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerDynamicPrecisionTimeScale](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineRulerDynamicPrecisionTimeScaleWithMinGranularity(granularity uint32) GTTimelineGTTimelineRulerDynamicPrecisionTimeScale {
	instance := getGTTimelineGTTimelineRulerDynamicPrecisionTimeScaleClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMinGranularity:"), granularity)
	return GTTimelineGTTimelineRulerDynamicPrecisionTimeScaleFromID(rv)
}

func (g GTTimelineGTTimelineRulerDynamicPrecisionTimeScale) InitWithMinGranularity(granularity uint32) GTTimelineGTTimelineRulerDynamicPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerDynamicPrecisionTimeScale](g.ID, objc.Sel("initWithMinGranularity:"), granularity)
	return rv
}
