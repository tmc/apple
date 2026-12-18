// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSInFlightCAMetalDrawableInterval] class.
var (
	_SSInFlightCAMetalDrawableIntervalClass     SSInFlightCAMetalDrawableIntervalClass
	_SSInFlightCAMetalDrawableIntervalClassOnce sync.Once
)

func getSSInFlightCAMetalDrawableIntervalClass() SSInFlightCAMetalDrawableIntervalClass {
	_SSInFlightCAMetalDrawableIntervalClassOnce.Do(func() {
		_SSInFlightCAMetalDrawableIntervalClass = SSInFlightCAMetalDrawableIntervalClass{class: objc.GetClass("SSInFlightCAMetalDrawableInterval")}
	})
	return _SSInFlightCAMetalDrawableIntervalClass
}

// GetSSInFlightCAMetalDrawableIntervalClass returns the class object for SSInFlightCAMetalDrawableInterval.
func GetSSInFlightCAMetalDrawableIntervalClass() SSInFlightCAMetalDrawableIntervalClass {
	return getSSInFlightCAMetalDrawableIntervalClass()
}

type SSInFlightCAMetalDrawableIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSInFlightCAMetalDrawableIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSInFlightCAMetalDrawableIntervalClass) Alloc() SSInFlightCAMetalDrawableInterval {
	rv := objc.SendIfResponds[SSInFlightCAMetalDrawableInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSInFlightCAMetalDrawableInterval.BackingInterval]
//   - [SSInFlightCAMetalDrawableInterval.CommandBufferCount]
//   - [SSInFlightCAMetalDrawableInterval.CpuEndToEndWalltime]
//   - [SSInFlightCAMetalDrawableInterval.CpuWalltimeInterval]
//   - [SSInFlightCAMetalDrawableInterval.DictionaryRepresentation]
//   - [SSInFlightCAMetalDrawableInterval.DurationMachContinuousTime]
//   - [SSInFlightCAMetalDrawableInterval.DurationMs]
//   - [SSInFlightCAMetalDrawableInterval.DurationNanoseconds]
//   - [SSInFlightCAMetalDrawableInterval.DurationSeconds]
//   - [SSInFlightCAMetalDrawableInterval.EndDate]
//   - [SSInFlightCAMetalDrawableInterval.EndMachContinuousTime]
//   - [SSInFlightCAMetalDrawableInterval.EndMs]
//   - [SSInFlightCAMetalDrawableInterval.EndNanoseconds]
//   - [SSInFlightCAMetalDrawableInterval.EndSeconds]
//   - [SSInFlightCAMetalDrawableInterval.GpuEndToEndWalltime]
//   - [SSInFlightCAMetalDrawableInterval.GpuResidencyRatio]
//   - [SSInFlightCAMetalDrawableInterval.GpuWalltimeInterval]
//   - [SSInFlightCAMetalDrawableInterval.JsonDescription]
//   - [SSInFlightCAMetalDrawableInterval.OnGPUTime]
//   - [SSInFlightCAMetalDrawableInterval.StartDate]
//   - [SSInFlightCAMetalDrawableInterval.StartMachContinuousTime]
//   - [SSInFlightCAMetalDrawableInterval.StartMs]
//   - [SSInFlightCAMetalDrawableInterval.StartNanoseconds]
//   - [SSInFlightCAMetalDrawableInterval.StartSeconds]
//   - [SSInFlightCAMetalDrawableInterval.TimebaseRatio]
//   - [SSInFlightCAMetalDrawableInterval.TotalEndToEndWalltime]
//   - [SSInFlightCAMetalDrawableInterval.WaitForGlassWalltime]
//   - [SSInFlightCAMetalDrawableInterval.WaitForGlassWalltimeInterval]
//   - [SSInFlightCAMetalDrawableInterval.InitWithOnGlassSignpostIntervalNamedArgDict]
//   - [SSInFlightCAMetalDrawableInterval.DebugDescription]
//   - [SSInFlightCAMetalDrawableInterval.Description]
//   - [SSInFlightCAMetalDrawableInterval.Hash]
//   - [SSInFlightCAMetalDrawableInterval.Superclass]
type SSInFlightCAMetalDrawableInterval struct {
	objectivec.Object
}

// SSInFlightCAMetalDrawableIntervalFromID constructs a [SSInFlightCAMetalDrawableInterval] from an objc.ID.
func SSInFlightCAMetalDrawableIntervalFromID(id objc.ID) SSInFlightCAMetalDrawableInterval {
	return SSInFlightCAMetalDrawableInterval{objectivec.Object{ID: id}}
}

// Ensure SSInFlightCAMetalDrawableInterval implements ISSInFlightCAMetalDrawableInterval.
var _ ISSInFlightCAMetalDrawableInterval = SSInFlightCAMetalDrawableInterval{}

// An interface definition for the [SSInFlightCAMetalDrawableInterval] class.
//
// # Methods
//
//   - [ISSInFlightCAMetalDrawableInterval.BackingInterval]
//   - [ISSInFlightCAMetalDrawableInterval.CommandBufferCount]
//   - [ISSInFlightCAMetalDrawableInterval.CpuEndToEndWalltime]
//   - [ISSInFlightCAMetalDrawableInterval.CpuWalltimeInterval]
//   - [ISSInFlightCAMetalDrawableInterval.DictionaryRepresentation]
//   - [ISSInFlightCAMetalDrawableInterval.DurationMachContinuousTime]
//   - [ISSInFlightCAMetalDrawableInterval.DurationMs]
//   - [ISSInFlightCAMetalDrawableInterval.DurationNanoseconds]
//   - [ISSInFlightCAMetalDrawableInterval.DurationSeconds]
//   - [ISSInFlightCAMetalDrawableInterval.EndDate]
//   - [ISSInFlightCAMetalDrawableInterval.EndMachContinuousTime]
//   - [ISSInFlightCAMetalDrawableInterval.EndMs]
//   - [ISSInFlightCAMetalDrawableInterval.EndNanoseconds]
//   - [ISSInFlightCAMetalDrawableInterval.EndSeconds]
//   - [ISSInFlightCAMetalDrawableInterval.GpuEndToEndWalltime]
//   - [ISSInFlightCAMetalDrawableInterval.GpuResidencyRatio]
//   - [ISSInFlightCAMetalDrawableInterval.GpuWalltimeInterval]
//   - [ISSInFlightCAMetalDrawableInterval.JsonDescription]
//   - [ISSInFlightCAMetalDrawableInterval.OnGPUTime]
//   - [ISSInFlightCAMetalDrawableInterval.StartDate]
//   - [ISSInFlightCAMetalDrawableInterval.StartMachContinuousTime]
//   - [ISSInFlightCAMetalDrawableInterval.StartMs]
//   - [ISSInFlightCAMetalDrawableInterval.StartNanoseconds]
//   - [ISSInFlightCAMetalDrawableInterval.StartSeconds]
//   - [ISSInFlightCAMetalDrawableInterval.TimebaseRatio]
//   - [ISSInFlightCAMetalDrawableInterval.TotalEndToEndWalltime]
//   - [ISSInFlightCAMetalDrawableInterval.WaitForGlassWalltime]
//   - [ISSInFlightCAMetalDrawableInterval.WaitForGlassWalltimeInterval]
//   - [ISSInFlightCAMetalDrawableInterval.InitWithOnGlassSignpostIntervalNamedArgDict]
//   - [ISSInFlightCAMetalDrawableInterval.DebugDescription]
//   - [ISSInFlightCAMetalDrawableInterval.Description]
//   - [ISSInFlightCAMetalDrawableInterval.Hash]
//   - [ISSInFlightCAMetalDrawableInterval.Superclass]
type ISSInFlightCAMetalDrawableInterval interface {
	objectivec.IObject

	// Topic: Methods

	BackingInterval() ISSCAMLTimeInterval
	CommandBufferCount() uint32
	CpuEndToEndWalltime() float64
	CpuWalltimeInterval() unsafe.Pointer
	DictionaryRepresentation() objectivec.IObject
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EndDate() foundation.NSDate
	EndMachContinuousTime() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	GpuEndToEndWalltime() float64
	GpuResidencyRatio() float64
	GpuWalltimeInterval() unsafe.Pointer
	JsonDescription(description uint64) objectivec.IObject
	OnGPUTime() float64
	StartDate() foundation.NSDate
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	TimebaseRatio() float64
	TotalEndToEndWalltime() float64
	WaitForGlassWalltime() float64
	WaitForGlassWalltimeInterval() unsafe.Pointer
	InitWithOnGlassSignpostIntervalNamedArgDict(interval objectivec.IObject, dict objectivec.IObject) SSInFlightCAMetalDrawableInterval
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSInFlightCAMetalDrawableInterval) Init() SSInFlightCAMetalDrawableInterval {
	rv := objc.SendIfResponds[SSInFlightCAMetalDrawableInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSInFlightCAMetalDrawableInterval) Autorelease() SSInFlightCAMetalDrawableInterval {
	rv := objc.SendIfResponds[SSInFlightCAMetalDrawableInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSInFlightCAMetalDrawableInterval creates a new SSInFlightCAMetalDrawableInterval instance.
func NewSSInFlightCAMetalDrawableInterval() SSInFlightCAMetalDrawableInterval {
	class := getSSInFlightCAMetalDrawableIntervalClass()
	rv := objc.SendIfResponds[SSInFlightCAMetalDrawableInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSInFlightCAMetalDrawableIntervalWithOnGlassSignpostIntervalNamedArgDict(interval objectivec.IObject, dict objectivec.IObject) SSInFlightCAMetalDrawableInterval {
	instance := getSSInFlightCAMetalDrawableIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithOnGlassSignpostInterval:namedArgDict:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSInFlightCAMetalDrawableInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOnGlassSignpostInterval:namedArgDict:"), interval, dict)
	return SSInFlightCAMetalDrawableIntervalFromID(rv)
}

func (s SSInFlightCAMetalDrawableInterval) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSInFlightCAMetalDrawableInterval) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSInFlightCAMetalDrawableInterval) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) InitWithOnGlassSignpostIntervalNamedArgDict(interval objectivec.IObject, dict objectivec.IObject) SSInFlightCAMetalDrawableInterval {
	rv := objc.SendIfResponds[SSInFlightCAMetalDrawableInterval](s.ID, objc.Sel("initWithOnGlassSignpostInterval:namedArgDict:"), interval, dict)
	return rv
}

func (s SSInFlightCAMetalDrawableInterval) BackingInterval() ISSCAMLTimeInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("backingInterval"))
	return SSCAMLTimeIntervalFromID(objc.ID(rv))
}
func (s SSInFlightCAMetalDrawableInterval) CommandBufferCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("commandBufferCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) CpuEndToEndWalltime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("cpuEndToEndWalltime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) CpuWalltimeInterval() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("cpuWalltimeInterval"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSInFlightCAMetalDrawableInterval) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSInFlightCAMetalDrawableInterval) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSInFlightCAMetalDrawableInterval) GpuEndToEndWalltime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("gpuEndToEndWalltime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GpuResidencyRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("gpuResidencyRatio"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GpuWalltimeInterval() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("gpuWalltimeInterval"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) OnGPUTime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("onGPUTime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSInFlightCAMetalDrawableInterval) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) TotalEndToEndWalltime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalEndToEndWalltime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) WaitForGlassWalltime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("waitForGlassWalltime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) WaitForGlassWalltimeInterval() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("waitForGlassWalltimeInterval"))
	return rv
}
