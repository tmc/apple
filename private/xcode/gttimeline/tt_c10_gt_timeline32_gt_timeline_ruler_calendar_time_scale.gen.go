// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineRulerCalendarTimeScale] class.
var (
	_GTTimelineRulerCalendarTimeScaleClass     GTTimelineRulerCalendarTimeScaleClass
	_GTTimelineRulerCalendarTimeScaleClassOnce sync.Once
)

func getGTTimelineRulerCalendarTimeScaleClass() GTTimelineRulerCalendarTimeScaleClass {
	_GTTimelineRulerCalendarTimeScaleClassOnce.Do(func() {
		_GTTimelineRulerCalendarTimeScaleClass = GTTimelineRulerCalendarTimeScaleClass{class: objc.GetClass("_TtC10GTTimeline32GTTimelineRulerCalendarTimeScale")}
	})
	return _GTTimelineRulerCalendarTimeScaleClass
}

// GetGTTimelineRulerCalendarTimeScaleClass returns the class object for _TtC10GTTimeline32GTTimelineRulerCalendarTimeScale.
func GetGTTimelineRulerCalendarTimeScaleClass() GTTimelineRulerCalendarTimeScaleClass {
	return getGTTimelineRulerCalendarTimeScaleClass()
}

type GTTimelineRulerCalendarTimeScaleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineRulerCalendarTimeScaleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineRulerCalendarTimeScaleClass) Alloc() GTTimelineRulerCalendarTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerCalendarTimeScale](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineRulerCalendarTimeScale.InitWithCalendarReferenceDateCompact]
type GTTimelineRulerCalendarTimeScale struct {
	objectivec.Object
}

// GTTimelineRulerCalendarTimeScaleFromID constructs a [GTTimelineRulerCalendarTimeScale] from an objc.ID.
func GTTimelineRulerCalendarTimeScaleFromID(id objc.ID) GTTimelineRulerCalendarTimeScale {
	return GTTimelineRulerCalendarTimeScale{objectivec.Object{ID: id}}
}

// Ensure GTTimelineRulerCalendarTimeScale implements IGTTimelineRulerCalendarTimeScale.
var _ IGTTimelineRulerCalendarTimeScale = GTTimelineRulerCalendarTimeScale{}

// An interface definition for the [GTTimelineRulerCalendarTimeScale] class.
//
// # Methods
//
//   - [IGTTimelineRulerCalendarTimeScale.InitWithCalendarReferenceDateCompact]
type IGTTimelineRulerCalendarTimeScale interface {
	objectivec.IObject

	// Topic: Methods

	InitWithCalendarReferenceDateCompact(calendar objectivec.IObject, date objectivec.IObject, compact bool) GTTimelineRulerCalendarTimeScale
}

// Init initializes the instance.
func (g GTTimelineRulerCalendarTimeScale) Init() GTTimelineRulerCalendarTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerCalendarTimeScale](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineRulerCalendarTimeScale) Autorelease() GTTimelineRulerCalendarTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerCalendarTimeScale](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineRulerCalendarTimeScale creates a new GTTimelineRulerCalendarTimeScale instance.
func NewGTTimelineRulerCalendarTimeScale() GTTimelineRulerCalendarTimeScale {
	class := getGTTimelineRulerCalendarTimeScaleClass()
	rv := objc.SendIfResponds[GTTimelineRulerCalendarTimeScale](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline32GTTimelineRulerCalendarTimeScaleWithCalendarReferenceDateCompact(calendar objectivec.IObject, date objectivec.IObject, compact bool) GTTimelineRulerCalendarTimeScale {
	instance := getGTTimelineRulerCalendarTimeScaleClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCalendar:referenceDate:compact:"), calendar, date, compact)
	return GTTimelineRulerCalendarTimeScaleFromID(rv)
}

func (g GTTimelineRulerCalendarTimeScale) InitWithCalendarReferenceDateCompact(calendar objectivec.IObject, date objectivec.IObject, compact bool) GTTimelineRulerCalendarTimeScale {
	rv := objc.SendIfResponds[GTTimelineRulerCalendarTimeScale](g.ID, objc.Sel("initWithCalendar:referenceDate:compact:"), calendar, date, compact)
	return rv
}
