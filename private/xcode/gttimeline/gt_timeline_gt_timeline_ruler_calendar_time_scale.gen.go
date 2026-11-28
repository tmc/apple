// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineRulerCalendarTimeScale] class.
var (
	_GTTimelineGTTimelineRulerCalendarTimeScaleClass     GTTimelineGTTimelineRulerCalendarTimeScaleClass
	_GTTimelineGTTimelineRulerCalendarTimeScaleClassOnce sync.Once
)

func getGTTimelineGTTimelineRulerCalendarTimeScaleClass() GTTimelineGTTimelineRulerCalendarTimeScaleClass {
	_GTTimelineGTTimelineRulerCalendarTimeScaleClassOnce.Do(func() {
		_GTTimelineGTTimelineRulerCalendarTimeScaleClass = GTTimelineGTTimelineRulerCalendarTimeScaleClass{class: objc.GetClass("GTTimeline.GTTimelineRulerCalendarTimeScale")}
	})
	return _GTTimelineGTTimelineRulerCalendarTimeScaleClass
}

// GetGTTimelineGTTimelineRulerCalendarTimeScaleClass returns the class object for GTTimeline.GTTimelineRulerCalendarTimeScale.
func GetGTTimelineGTTimelineRulerCalendarTimeScaleClass() GTTimelineGTTimelineRulerCalendarTimeScaleClass {
	return getGTTimelineGTTimelineRulerCalendarTimeScaleClass()
}

type GTTimelineGTTimelineRulerCalendarTimeScaleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineRulerCalendarTimeScaleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineRulerCalendarTimeScaleClass) Alloc() GTTimelineGTTimelineRulerCalendarTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerCalendarTimeScale](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineRulerCalendarTimeScale.InitWithCalendarReferenceDateCompact]
type GTTimelineGTTimelineRulerCalendarTimeScale struct {
	objectivec.Object
}

// GTTimelineGTTimelineRulerCalendarTimeScaleFromID constructs a [GTTimelineGTTimelineRulerCalendarTimeScale] from an objc.ID.
func GTTimelineGTTimelineRulerCalendarTimeScaleFromID(id objc.ID) GTTimelineGTTimelineRulerCalendarTimeScale {
	return GTTimelineGTTimelineRulerCalendarTimeScale{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineRulerCalendarTimeScale implements IGTTimelineGTTimelineRulerCalendarTimeScale.
var _ IGTTimelineGTTimelineRulerCalendarTimeScale = GTTimelineGTTimelineRulerCalendarTimeScale{}

// An interface definition for the [GTTimelineGTTimelineRulerCalendarTimeScale] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineRulerCalendarTimeScale.InitWithCalendarReferenceDateCompact]
type IGTTimelineGTTimelineRulerCalendarTimeScale interface {
	objectivec.IObject

	// Topic: Methods

	InitWithCalendarReferenceDateCompact(calendar objectivec.IObject, date objectivec.IObject, compact bool) GTTimelineGTTimelineRulerCalendarTimeScale
}

// Init initializes the instance.
func (g GTTimelineGTTimelineRulerCalendarTimeScale) Init() GTTimelineGTTimelineRulerCalendarTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerCalendarTimeScale](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineRulerCalendarTimeScale) Autorelease() GTTimelineGTTimelineRulerCalendarTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerCalendarTimeScale](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineRulerCalendarTimeScale creates a new GTTimelineGTTimelineRulerCalendarTimeScale instance.
func NewGTTimelineGTTimelineRulerCalendarTimeScale() GTTimelineGTTimelineRulerCalendarTimeScale {
	class := getGTTimelineGTTimelineRulerCalendarTimeScaleClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerCalendarTimeScale](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineRulerCalendarTimeScaleWithCalendarReferenceDateCompact(calendar objectivec.IObject, date objectivec.IObject, compact bool) GTTimelineGTTimelineRulerCalendarTimeScale {
	instance := getGTTimelineGTTimelineRulerCalendarTimeScaleClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCalendar:referenceDate:compact:"), calendar, date, compact)
	return GTTimelineGTTimelineRulerCalendarTimeScaleFromID(rv)
}

func (g GTTimelineGTTimelineRulerCalendarTimeScale) InitWithCalendarReferenceDateCompact(calendar objectivec.IObject, date objectivec.IObject, compact bool) GTTimelineGTTimelineRulerCalendarTimeScale {
	rv := objc.SendIfResponds[GTTimelineGTTimelineRulerCalendarTimeScale](g.ID, objc.Sel("initWithCalendar:referenceDate:compact:"), calendar, date, compact)
	return rv
}
