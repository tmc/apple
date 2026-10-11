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
//   - [SSInFlightCAMetalDrawableInterval.EndMachContinuousTime]
//   - [SSInFlightCAMetalDrawableInterval.DurationSeconds]
//   - [SSInFlightCAMetalDrawableInterval.StartMachContinuousTime]
//   - [SSInFlightCAMetalDrawableInterval.DurationMachContinuousTime]
//   - [SSInFlightCAMetalDrawableInterval.DictionaryRepresentation]
//   - [SSInFlightCAMetalDrawableInterval.DurationMs]
//   - [SSInFlightCAMetalDrawableInterval.JsonDescription]
//   - [SSInFlightCAMetalDrawableInterval.StartMs]
//   - [SSInFlightCAMetalDrawableInterval.DurationNanoseconds]
//   - [SSInFlightCAMetalDrawableInterval.EndMs]
//   - [SSInFlightCAMetalDrawableInterval.EndNanoseconds]
//   - [SSInFlightCAMetalDrawableInterval.EndSeconds]
//   - [SSInFlightCAMetalDrawableInterval.StartNanoseconds]
//   - [SSInFlightCAMetalDrawableInterval.StartSeconds]
//   - [SSInFlightCAMetalDrawableInterval.TimebaseRatio]
//   - [SSInFlightCAMetalDrawableInterval.InitWithOnGlassSignpostIntervalNamedArgDict]
//   - [SSInFlightCAMetalDrawableInterval.BackingInterval]
//   - [SSInFlightCAMetalDrawableInterval.CommandBufferCount]
//   - [SSInFlightCAMetalDrawableInterval.TotalEndToEndWalltime]
//   - [SSInFlightCAMetalDrawableInterval.CpuEndToEndWalltime]
//   - [SSInFlightCAMetalDrawableInterval.GpuEndToEndWalltime]
//   - [SSInFlightCAMetalDrawableInterval.WaitForGlassWalltime]
//   - [SSInFlightCAMetalDrawableInterval.OnGPUTime]
//   - [SSInFlightCAMetalDrawableInterval.GpuResidencyRatio]
//   - [SSInFlightCAMetalDrawableInterval.CpuWalltimeInterval]
//   - [SSInFlightCAMetalDrawableInterval.GpuWalltimeInterval]
//   - [SSInFlightCAMetalDrawableInterval.WaitForGlassWalltimeInterval]
//   - [SSInFlightCAMetalDrawableInterval.Hash]
//   - [SSInFlightCAMetalDrawableInterval.Superclass]
//   - [SSInFlightCAMetalDrawableInterval.Description]
//   - [SSInFlightCAMetalDrawableInterval.DebugDescription]
//   - [SSInFlightCAMetalDrawableInterval.StartDate]
//   - [SSInFlightCAMetalDrawableInterval.EndDate]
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
//   - [ISSInFlightCAMetalDrawableInterval.EndMachContinuousTime]
//   - [ISSInFlightCAMetalDrawableInterval.DurationSeconds]
//   - [ISSInFlightCAMetalDrawableInterval.StartMachContinuousTime]
//   - [ISSInFlightCAMetalDrawableInterval.DurationMachContinuousTime]
//   - [ISSInFlightCAMetalDrawableInterval.DictionaryRepresentation]
//   - [ISSInFlightCAMetalDrawableInterval.DurationMs]
//   - [ISSInFlightCAMetalDrawableInterval.JsonDescription]
//   - [ISSInFlightCAMetalDrawableInterval.StartMs]
//   - [ISSInFlightCAMetalDrawableInterval.DurationNanoseconds]
//   - [ISSInFlightCAMetalDrawableInterval.EndMs]
//   - [ISSInFlightCAMetalDrawableInterval.EndNanoseconds]
//   - [ISSInFlightCAMetalDrawableInterval.EndSeconds]
//   - [ISSInFlightCAMetalDrawableInterval.StartNanoseconds]
//   - [ISSInFlightCAMetalDrawableInterval.StartSeconds]
//   - [ISSInFlightCAMetalDrawableInterval.TimebaseRatio]
//   - [ISSInFlightCAMetalDrawableInterval.InitWithOnGlassSignpostIntervalNamedArgDict]
//   - [ISSInFlightCAMetalDrawableInterval.BackingInterval]
//   - [ISSInFlightCAMetalDrawableInterval.CommandBufferCount]
//   - [ISSInFlightCAMetalDrawableInterval.TotalEndToEndWalltime]
//   - [ISSInFlightCAMetalDrawableInterval.CpuEndToEndWalltime]
//   - [ISSInFlightCAMetalDrawableInterval.GpuEndToEndWalltime]
//   - [ISSInFlightCAMetalDrawableInterval.WaitForGlassWalltime]
//   - [ISSInFlightCAMetalDrawableInterval.OnGPUTime]
//   - [ISSInFlightCAMetalDrawableInterval.GpuResidencyRatio]
//   - [ISSInFlightCAMetalDrawableInterval.CpuWalltimeInterval]
//   - [ISSInFlightCAMetalDrawableInterval.GpuWalltimeInterval]
//   - [ISSInFlightCAMetalDrawableInterval.WaitForGlassWalltimeInterval]
//   - [ISSInFlightCAMetalDrawableInterval.Hash]
//   - [ISSInFlightCAMetalDrawableInterval.Superclass]
//   - [ISSInFlightCAMetalDrawableInterval.Description]
//   - [ISSInFlightCAMetalDrawableInterval.DebugDescription]
//   - [ISSInFlightCAMetalDrawableInterval.StartDate]
//   - [ISSInFlightCAMetalDrawableInterval.EndDate]
type ISSInFlightCAMetalDrawableInterval interface {
	objectivec.IObject

	// Topic: Methods

	EndMachContinuousTime() uint64
	DurationSeconds() float32
	StartMachContinuousTime() uint64
	DurationMachContinuousTime() uint64
	DictionaryRepresentation() objectivec.IObject
	DurationMs() float64
	JsonDescription(description uint64) objectivec.IObject
	StartMs() float64
	DurationNanoseconds() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	TimebaseRatio() float64
	InitWithOnGlassSignpostIntervalNamedArgDict(interval objectivec.IObject, dict objectivec.IObject) SSInFlightCAMetalDrawableInterval
	BackingInterval() ISSCAMLTimeInterval
	CommandBufferCount() uint32
	TotalEndToEndWalltime() float64
	CpuEndToEndWalltime() float64
	GpuEndToEndWalltime() float64
	WaitForGlassWalltime() float64
	OnGPUTime() float64
	GpuResidencyRatio() float64
	CpuWalltimeInterval() unsafe.Pointer
	GpuWalltimeInterval() unsafe.Pointer
	WaitForGlassWalltimeInterval() unsafe.Pointer
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
	StartDate() foundation.NSDate
	EndDate() foundation.NSDate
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOnGlassSignpostInterval:namedArgDict:"), interval, dict)
	return SSInFlightCAMetalDrawableIntervalFromID(rv)
}

func (s SSInFlightCAMetalDrawableInterval) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSInFlightCAMetalDrawableInterval) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSInFlightCAMetalDrawableInterval) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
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
func (s SSInFlightCAMetalDrawableInterval) TotalEndToEndWalltime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalEndToEndWalltime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) CpuEndToEndWalltime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("cpuEndToEndWalltime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GpuEndToEndWalltime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("gpuEndToEndWalltime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) WaitForGlassWalltime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("waitForGlassWalltime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) OnGPUTime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("onGPUTime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GpuResidencyRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("gpuResidencyRatio"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) CpuWalltimeInterval() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("cpuWalltimeInterval"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GpuWalltimeInterval() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("gpuWalltimeInterval"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) WaitForGlassWalltimeInterval() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("waitForGlassWalltimeInterval"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SSInFlightCAMetalDrawableInterval) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSInFlightCAMetalDrawableInterval) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSInFlightCAMetalDrawableInterval) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSInFlightCAMetalDrawableInterval) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
