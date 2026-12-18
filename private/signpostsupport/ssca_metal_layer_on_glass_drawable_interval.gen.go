// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMetalLayerOnGlassDrawableInterval] class.
var (
	_SSCAMetalLayerOnGlassDrawableIntervalClass     SSCAMetalLayerOnGlassDrawableIntervalClass
	_SSCAMetalLayerOnGlassDrawableIntervalClassOnce sync.Once
)

func getSSCAMetalLayerOnGlassDrawableIntervalClass() SSCAMetalLayerOnGlassDrawableIntervalClass {
	_SSCAMetalLayerOnGlassDrawableIntervalClassOnce.Do(func() {
		_SSCAMetalLayerOnGlassDrawableIntervalClass = SSCAMetalLayerOnGlassDrawableIntervalClass{class: objc.GetClass("SSCAMetalLayerOnGlassDrawableInterval")}
	})
	return _SSCAMetalLayerOnGlassDrawableIntervalClass
}

// GetSSCAMetalLayerOnGlassDrawableIntervalClass returns the class object for SSCAMetalLayerOnGlassDrawableInterval.
func GetSSCAMetalLayerOnGlassDrawableIntervalClass() SSCAMetalLayerOnGlassDrawableIntervalClass {
	return getSSCAMetalLayerOnGlassDrawableIntervalClass()
}

type SSCAMetalLayerOnGlassDrawableIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMetalLayerOnGlassDrawableIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMetalLayerOnGlassDrawableIntervalClass) Alloc() SSCAMetalLayerOnGlassDrawableInterval {
	rv := objc.SendIfResponds[SSCAMetalLayerOnGlassDrawableInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMetalLayerOnGlassDrawableInterval.BackingInterval]
//   - [SSCAMetalLayerOnGlassDrawableInterval.DictionaryRepresentation]
//   - [SSCAMetalLayerOnGlassDrawableInterval.DrawableID]
//   - [SSCAMetalLayerOnGlassDrawableInterval.DurationMachContinuousTime]
//   - [SSCAMetalLayerOnGlassDrawableInterval.DurationMs]
//   - [SSCAMetalLayerOnGlassDrawableInterval.DurationNanoseconds]
//   - [SSCAMetalLayerOnGlassDrawableInterval.DurationSeconds]
//   - [SSCAMetalLayerOnGlassDrawableInterval.EndDate]
//   - [SSCAMetalLayerOnGlassDrawableInterval.EndMachContinuousTime]
//   - [SSCAMetalLayerOnGlassDrawableInterval.EndMs]
//   - [SSCAMetalLayerOnGlassDrawableInterval.EndNanoseconds]
//   - [SSCAMetalLayerOnGlassDrawableInterval.EndSeconds]
//   - [SSCAMetalLayerOnGlassDrawableInterval.InFlightDrawableInterval]
//   - [SSCAMetalLayerOnGlassDrawableInterval.IncludeTimelines]
//   - [SSCAMetalLayerOnGlassDrawableInterval.InstantaneousFramesPerSecond]
//   - [SSCAMetalLayerOnGlassDrawableInterval.JsonDescription]
//   - [SSCAMetalLayerOnGlassDrawableInterval.StartDate]
//   - [SSCAMetalLayerOnGlassDrawableInterval.StartMachContinuousTime]
//   - [SSCAMetalLayerOnGlassDrawableInterval.StartMs]
//   - [SSCAMetalLayerOnGlassDrawableInterval.StartNanoseconds]
//   - [SSCAMetalLayerOnGlassDrawableInterval.StartSeconds]
//   - [SSCAMetalLayerOnGlassDrawableInterval.TimebaseRatio]
//   - [SSCAMetalLayerOnGlassDrawableInterval.InitWithSignpostInterval]
//   - [SSCAMetalLayerOnGlassDrawableInterval.DebugDescription]
//   - [SSCAMetalLayerOnGlassDrawableInterval.Description]
//   - [SSCAMetalLayerOnGlassDrawableInterval.Hash]
//   - [SSCAMetalLayerOnGlassDrawableInterval.Superclass]
type SSCAMetalLayerOnGlassDrawableInterval struct {
	objectivec.Object
}

// SSCAMetalLayerOnGlassDrawableIntervalFromID constructs a [SSCAMetalLayerOnGlassDrawableInterval] from an objc.ID.
func SSCAMetalLayerOnGlassDrawableIntervalFromID(id objc.ID) SSCAMetalLayerOnGlassDrawableInterval {
	return SSCAMetalLayerOnGlassDrawableInterval{objectivec.Object{ID: id}}
}

// Ensure SSCAMetalLayerOnGlassDrawableInterval implements ISSCAMetalLayerOnGlassDrawableInterval.
var _ ISSCAMetalLayerOnGlassDrawableInterval = SSCAMetalLayerOnGlassDrawableInterval{}

// An interface definition for the [SSCAMetalLayerOnGlassDrawableInterval] class.
//
// # Methods
//
//   - [ISSCAMetalLayerOnGlassDrawableInterval.BackingInterval]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.DictionaryRepresentation]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.DrawableID]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.DurationMachContinuousTime]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.DurationMs]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.DurationNanoseconds]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.DurationSeconds]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.EndDate]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.EndMachContinuousTime]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.EndMs]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.EndNanoseconds]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.EndSeconds]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.InFlightDrawableInterval]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.IncludeTimelines]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.InstantaneousFramesPerSecond]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.JsonDescription]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.StartDate]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.StartMachContinuousTime]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.StartMs]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.StartNanoseconds]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.StartSeconds]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.TimebaseRatio]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.InitWithSignpostInterval]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.DebugDescription]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.Description]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.Hash]
//   - [ISSCAMetalLayerOnGlassDrawableInterval.Superclass]
type ISSCAMetalLayerOnGlassDrawableInterval interface {
	objectivec.IObject

	// Topic: Methods

	BackingInterval() ISSCAMLTimeInterval
	DictionaryRepresentation() objectivec.IObject
	DrawableID() foundation.NSNumber
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EndDate() foundation.NSDate
	EndMachContinuousTime() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	InFlightDrawableInterval() ISSInFlightCAMetalDrawableInterval
	IncludeTimelines() bool
	InstantaneousFramesPerSecond() float64
	JsonDescription(description uint64) objectivec.IObject
	StartDate() foundation.NSDate
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	TimebaseRatio() float64
	InitWithSignpostInterval(interval objectivec.IObject) SSCAMetalLayerOnGlassDrawableInterval
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSCAMetalLayerOnGlassDrawableInterval) Init() SSCAMetalLayerOnGlassDrawableInterval {
	rv := objc.SendIfResponds[SSCAMetalLayerOnGlassDrawableInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMetalLayerOnGlassDrawableInterval) Autorelease() SSCAMetalLayerOnGlassDrawableInterval {
	rv := objc.SendIfResponds[SSCAMetalLayerOnGlassDrawableInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMetalLayerOnGlassDrawableInterval creates a new SSCAMetalLayerOnGlassDrawableInterval instance.
func NewSSCAMetalLayerOnGlassDrawableInterval() SSCAMetalLayerOnGlassDrawableInterval {
	class := getSSCAMetalLayerOnGlassDrawableIntervalClass()
	rv := objc.SendIfResponds[SSCAMetalLayerOnGlassDrawableInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMetalLayerOnGlassDrawableIntervalWithSignpostInterval(interval objectivec.IObject) SSCAMetalLayerOnGlassDrawableInterval {
	instance := getSSCAMetalLayerOnGlassDrawableIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSignpostInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerOnGlassDrawableInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSignpostInterval:"), interval)
	return SSCAMetalLayerOnGlassDrawableIntervalFromID(rv)
}

func (s SSCAMetalLayerOnGlassDrawableInterval) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerOnGlassDrawableInterval) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) IncludeTimelines() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("includeTimelines"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerOnGlassDrawableInterval) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) InitWithSignpostInterval(interval objectivec.IObject) SSCAMetalLayerOnGlassDrawableInterval {
	rv := objc.SendIfResponds[SSCAMetalLayerOnGlassDrawableInterval](s.ID, objc.Sel("initWithSignpostInterval:"), interval)
	return rv
}

func (s SSCAMetalLayerOnGlassDrawableInterval) BackingInterval() ISSCAMLTimeInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("backingInterval"))
	return SSCAMLTimeIntervalFromID(objc.ID(rv))
}
func (s SSCAMetalLayerOnGlassDrawableInterval) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerOnGlassDrawableInterval) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerOnGlassDrawableInterval) DrawableID() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("drawableID"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerOnGlassDrawableInterval) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerOnGlassDrawableInterval) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) InFlightDrawableInterval() ISSInFlightCAMetalDrawableInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightDrawableInterval"))
	return SSInFlightCAMetalDrawableIntervalFromID(objc.ID(rv))
}
func (s SSCAMetalLayerOnGlassDrawableInterval) InstantaneousFramesPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("instantaneousFramesPerSecond"))
	return rv
}
func (s SSCAMetalLayerOnGlassDrawableInterval) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCAMetalLayerOnGlassDrawableInterval) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
