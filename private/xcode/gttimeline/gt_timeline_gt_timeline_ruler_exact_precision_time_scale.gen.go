// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineRulerExactPrecisionTimeScale] class.
var (
	_GTTimelineGTTimelineRulerExactPrecisionTimeScaleClass     GTTimelineGTTimelineRulerExactPrecisionTimeScaleClass
	_GTTimelineGTTimelineRulerExactPrecisionTimeScaleClassOnce sync.Once
)

func getGTTimelineGTTimelineRulerExactPrecisionTimeScaleClass() GTTimelineGTTimelineRulerExactPrecisionTimeScaleClass {
	_GTTimelineGTTimelineRulerExactPrecisionTimeScaleClassOnce.Do(func() {
		_GTTimelineGTTimelineRulerExactPrecisionTimeScaleClass = GTTimelineGTTimelineRulerExactPrecisionTimeScaleClass{class: objc.GetClass("GTTimeline.GTTimelineRulerExactPrecisionTimeScale")}
	})
	return _GTTimelineGTTimelineRulerExactPrecisionTimeScaleClass
}

// GetGTTimelineGTTimelineRulerExactPrecisionTimeScaleClass returns the class object for GTTimeline.GTTimelineRulerExactPrecisionTimeScale.
func GetGTTimelineGTTimelineRulerExactPrecisionTimeScaleClass() GTTimelineGTTimelineRulerExactPrecisionTimeScaleClass {
	return getGTTimelineGTTimelineRulerExactPrecisionTimeScaleClass()
}

type GTTimelineGTTimelineRulerExactPrecisionTimeScaleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineRulerExactPrecisionTimeScaleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineRulerExactPrecisionTimeScaleClass) Alloc() GTTimelineGTTimelineRulerExactPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerExactPrecisionTimeScale](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineRulerExactPrecisionTimeScale struct {
	objectivec.Object
}

// GTTimelineGTTimelineRulerExactPrecisionTimeScaleFromID constructs a [GTTimelineGTTimelineRulerExactPrecisionTimeScale] from an objc.ID.
func GTTimelineGTTimelineRulerExactPrecisionTimeScaleFromID(id objc.ID) GTTimelineGTTimelineRulerExactPrecisionTimeScale {
	return GTTimelineGTTimelineRulerExactPrecisionTimeScale{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineRulerExactPrecisionTimeScale implements IGTTimelineGTTimelineRulerExactPrecisionTimeScale.
var _ IGTTimelineGTTimelineRulerExactPrecisionTimeScale = GTTimelineGTTimelineRulerExactPrecisionTimeScale{}

// An interface definition for the [GTTimelineGTTimelineRulerExactPrecisionTimeScale] class.
type IGTTimelineGTTimelineRulerExactPrecisionTimeScale interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineGTTimelineRulerExactPrecisionTimeScale) Init() GTTimelineGTTimelineRulerExactPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerExactPrecisionTimeScale](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineRulerExactPrecisionTimeScale) Autorelease() GTTimelineGTTimelineRulerExactPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerExactPrecisionTimeScale](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineRulerExactPrecisionTimeScale creates a new GTTimelineGTTimelineRulerExactPrecisionTimeScale instance.
func NewGTTimelineGTTimelineRulerExactPrecisionTimeScale() GTTimelineGTTimelineRulerExactPrecisionTimeScale {
	class := getGTTimelineGTTimelineRulerExactPrecisionTimeScaleClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerExactPrecisionTimeScale](objc.ID(class.class), objc.Sel("new"))
	return rv
}
