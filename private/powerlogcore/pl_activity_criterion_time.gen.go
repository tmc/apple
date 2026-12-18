// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLActivityCriterionTime] class.
var (
	_PLActivityCriterionTimeClass     PLActivityCriterionTimeClass
	_PLActivityCriterionTimeClassOnce sync.Once
)

func getPLActivityCriterionTimeClass() PLActivityCriterionTimeClass {
	_PLActivityCriterionTimeClassOnce.Do(func() {
		_PLActivityCriterionTimeClass = PLActivityCriterionTimeClass{class: objc.GetClass("PLActivityCriterionTime")}
	})
	return _PLActivityCriterionTimeClass
}

// GetPLActivityCriterionTimeClass returns the class object for PLActivityCriterionTime.
func GetPLActivityCriterionTimeClass() PLActivityCriterionTimeClass {
	return getPLActivityCriterionTimeClass()
}

type PLActivityCriterionTimeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLActivityCriterionTimeClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLActivityCriterionTimeClass) Alloc() PLActivityCriterionTime {
	rv := objc.SendIfResponds[PLActivityCriterionTime](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLActivityCriterionTime.Interval]
//   - [PLActivityCriterionTime.SetInterval]
//   - [PLActivityCriterionTime.RescheduleDelay]
//   - [PLActivityCriterionTime.SetRescheduleDelay]
//   - [PLActivityCriterionTime.Timer]
//   - [PLActivityCriterionTime.SetTimer]
//   - [PLActivityCriterionTime.InitWithInterval]
type PLActivityCriterionTime struct {
	PLActivityCriterion
}

// PLActivityCriterionTimeFromID constructs a [PLActivityCriterionTime] from an objc.ID.
func PLActivityCriterionTimeFromID(id objc.ID) PLActivityCriterionTime {
	return PLActivityCriterionTime{PLActivityCriterion: PLActivityCriterionFromID(id)}
}

// Ensure PLActivityCriterionTime implements IPLActivityCriterionTime.
var _ IPLActivityCriterionTime = PLActivityCriterionTime{}

// An interface definition for the [PLActivityCriterionTime] class.
//
// # Methods
//
//   - [IPLActivityCriterionTime.Interval]
//   - [IPLActivityCriterionTime.SetInterval]
//   - [IPLActivityCriterionTime.RescheduleDelay]
//   - [IPLActivityCriterionTime.SetRescheduleDelay]
//   - [IPLActivityCriterionTime.Timer]
//   - [IPLActivityCriterionTime.SetTimer]
//   - [IPLActivityCriterionTime.InitWithInterval]
type IPLActivityCriterionTime interface {
	IPLActivityCriterion

	// Topic: Methods

	Interval() float64
	SetInterval(value float64)
	RescheduleDelay() float64
	SetRescheduleDelay(value float64)
	Timer() IPLMonotonicTimer
	SetTimer(value IPLMonotonicTimer)
	InitWithInterval(interval float64) PLActivityCriterionTime
}

// Init initializes the instance.
func (p PLActivityCriterionTime) Init() PLActivityCriterionTime {
	rv := objc.SendIfResponds[PLActivityCriterionTime](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLActivityCriterionTime) Autorelease() PLActivityCriterionTime {
	rv := objc.SendIfResponds[PLActivityCriterionTime](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLActivityCriterionTime creates a new PLActivityCriterionTime instance.
func NewPLActivityCriterionTime() PLActivityCriterionTime {
	class := getPLActivityCriterionTimeClass()
	rv := objc.SendIfResponds[PLActivityCriterionTime](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLActivityCriterionTimeWithInterval(interval float64) PLActivityCriterionTime {
	instance := getPLActivityCriterionTimeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLActivityCriterionTime{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return PLActivityCriterionTimeFromID(rv)
}

func (p PLActivityCriterionTime) InitWithInterval(interval float64) PLActivityCriterionTime {
	rv := objc.SendIfResponds[PLActivityCriterionTime](p.ID, objc.Sel("initWithInterval:"), interval)
	return rv
}

func (_PLActivityCriterionTimeClass PLActivityCriterionTimeClass) MinTimeInterval() float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLActivityCriterionTimeClass.class), objc.Sel("minTimeInterval"))
	return rv
}
func (_PLActivityCriterionTimeClass PLActivityCriterionTimeClass) TimeCriterionWithInterval(interval float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLActivityCriterionTimeClass.class), objc.Sel("timeCriterionWithInterval:"), interval)
	return objectivec.Object{ID: rv}
}

func (p PLActivityCriterionTime) Interval() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("interval"))
	return rv
}
func (p PLActivityCriterionTime) SetInterval(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInterval:"), value)
}
func (p PLActivityCriterionTime) RescheduleDelay() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("rescheduleDelay"))
	return rv
}
func (p PLActivityCriterionTime) SetRescheduleDelay(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRescheduleDelay:"), value)
}
func (p PLActivityCriterionTime) Timer() IPLMonotonicTimer {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("timer"))
	return PLMonotonicTimerFromID(objc.ID(rv))
}
func (p PLActivityCriterionTime) SetTimer(value IPLMonotonicTimer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTimer:"), value)
}
