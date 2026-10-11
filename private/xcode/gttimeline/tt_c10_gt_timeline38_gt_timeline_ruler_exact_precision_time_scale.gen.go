// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineRulerExactPrecisionTimeScale] class.
var (
	_GTTimelineRulerExactPrecisionTimeScaleClass     GTTimelineRulerExactPrecisionTimeScaleClass
	_GTTimelineRulerExactPrecisionTimeScaleClassOnce sync.Once
)

func getGTTimelineRulerExactPrecisionTimeScaleClass() GTTimelineRulerExactPrecisionTimeScaleClass {
	_GTTimelineRulerExactPrecisionTimeScaleClassOnce.Do(func() {
		_GTTimelineRulerExactPrecisionTimeScaleClass = GTTimelineRulerExactPrecisionTimeScaleClass{class: objc.GetClass("_TtC10GTTimeline38GTTimelineRulerExactPrecisionTimeScale")}
	})
	return _GTTimelineRulerExactPrecisionTimeScaleClass
}

// GetGTTimelineRulerExactPrecisionTimeScaleClass returns the class object for _TtC10GTTimeline38GTTimelineRulerExactPrecisionTimeScale.
func GetGTTimelineRulerExactPrecisionTimeScaleClass() GTTimelineRulerExactPrecisionTimeScaleClass {
	return getGTTimelineRulerExactPrecisionTimeScaleClass()
}

type GTTimelineRulerExactPrecisionTimeScaleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineRulerExactPrecisionTimeScaleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineRulerExactPrecisionTimeScaleClass) Alloc() GTTimelineRulerExactPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerExactPrecisionTimeScale](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineRulerExactPrecisionTimeScale struct {
	objectivec.Object
}

// GTTimelineRulerExactPrecisionTimeScaleFromID constructs a [GTTimelineRulerExactPrecisionTimeScale] from an objc.ID.
func GTTimelineRulerExactPrecisionTimeScaleFromID(id objc.ID) GTTimelineRulerExactPrecisionTimeScale {
	return GTTimelineRulerExactPrecisionTimeScale{objectivec.Object{ID: id}}
}

// Ensure GTTimelineRulerExactPrecisionTimeScale implements IGTTimelineRulerExactPrecisionTimeScale.
var _ IGTTimelineRulerExactPrecisionTimeScale = GTTimelineRulerExactPrecisionTimeScale{}

// An interface definition for the [GTTimelineRulerExactPrecisionTimeScale] class.
type IGTTimelineRulerExactPrecisionTimeScale interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineRulerExactPrecisionTimeScale) Init() GTTimelineRulerExactPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerExactPrecisionTimeScale](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineRulerExactPrecisionTimeScale) Autorelease() GTTimelineRulerExactPrecisionTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerExactPrecisionTimeScale](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineRulerExactPrecisionTimeScale creates a new GTTimelineRulerExactPrecisionTimeScale instance.
func NewGTTimelineRulerExactPrecisionTimeScale() GTTimelineRulerExactPrecisionTimeScale {
	class := getGTTimelineRulerExactPrecisionTimeScaleClass()
	rv := objc.SendIfResponds[GTTimelineRulerExactPrecisionTimeScale](objc.ID(class.class), objc.Sel("new"))
	return rv
}
