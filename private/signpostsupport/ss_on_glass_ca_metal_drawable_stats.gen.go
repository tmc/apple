// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSOnGlassCAMetalDrawableStats] class.
var (
	_SSOnGlassCAMetalDrawableStatsClass     SSOnGlassCAMetalDrawableStatsClass
	_SSOnGlassCAMetalDrawableStatsClassOnce sync.Once
)

func getSSOnGlassCAMetalDrawableStatsClass() SSOnGlassCAMetalDrawableStatsClass {
	_SSOnGlassCAMetalDrawableStatsClassOnce.Do(func() {
		_SSOnGlassCAMetalDrawableStatsClass = SSOnGlassCAMetalDrawableStatsClass{class: objc.GetClass("SSOnGlassCAMetalDrawableStats")}
	})
	return _SSOnGlassCAMetalDrawableStatsClass
}

// GetSSOnGlassCAMetalDrawableStatsClass returns the class object for SSOnGlassCAMetalDrawableStats.
func GetSSOnGlassCAMetalDrawableStatsClass() SSOnGlassCAMetalDrawableStatsClass {
	return getSSOnGlassCAMetalDrawableStatsClass()
}

type SSOnGlassCAMetalDrawableStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSOnGlassCAMetalDrawableStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSOnGlassCAMetalDrawableStatsClass) Alloc() SSOnGlassCAMetalDrawableStats {
	rv := objc.SendIfResponds[SSOnGlassCAMetalDrawableStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSOnGlassCAMetalDrawableStats.DetachedStats]
//   - [SSOnGlassCAMetalDrawableStats.DictionaryRepresentation]
//   - [SSOnGlassCAMetalDrawableStats.InFlightCPUEndToEndIntervalStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightCommandBufferCountStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightGPUEndToEndIntervalStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightGPUResidencyStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightOnGPUTimeStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightTotalEndToEndIntervalStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightWaitForGlassStats]
//   - [SSOnGlassCAMetalDrawableStats.JsonDescription]
//   - [SSOnGlassCAMetalDrawableStats.MetalFXAutoExposureEnabledStats]
//   - [SSOnGlassCAMetalDrawableStats.MetalFXEnabledStats]
//   - [SSOnGlassCAMetalDrawableStats.MetalFXExposureStats]
//   - [SSOnGlassCAMetalDrawableStats.MetalFXFrameInterpolatorDeltaTimeStats]
//   - [SSOnGlassCAMetalDrawableStats.MetalFXFrameInterpolatorEnabledStats]
//   - [SSOnGlassCAMetalDrawableStats.MetalFXInputHeightStats]
//   - [SSOnGlassCAMetalDrawableStats.MetalFXInputWidthStats]
//   - [SSOnGlassCAMetalDrawableStats.MetalFXScalingRatioStats]
//   - [SSOnGlassCAMetalDrawableStats.MetalFXTargetHeightStats]
//   - [SSOnGlassCAMetalDrawableStats.MetalFXTargetWidthStats]
//   - [SSOnGlassCAMetalDrawableStats.OnGlassIntervalStats]
//   - [SSOnGlassCAMetalDrawableStats.InitWithOnGlassDrawableIntervals]
//   - [SSOnGlassCAMetalDrawableStats.DebugDescription]
//   - [SSOnGlassCAMetalDrawableStats.Description]
//   - [SSOnGlassCAMetalDrawableStats.Hash]
//   - [SSOnGlassCAMetalDrawableStats.Superclass]
type SSOnGlassCAMetalDrawableStats struct {
	objectivec.Object
}

// SSOnGlassCAMetalDrawableStatsFromID constructs a [SSOnGlassCAMetalDrawableStats] from an objc.ID.
func SSOnGlassCAMetalDrawableStatsFromID(id objc.ID) SSOnGlassCAMetalDrawableStats {
	return SSOnGlassCAMetalDrawableStats{objectivec.Object{ID: id}}
}

// Ensure SSOnGlassCAMetalDrawableStats implements ISSOnGlassCAMetalDrawableStats.
var _ ISSOnGlassCAMetalDrawableStats = SSOnGlassCAMetalDrawableStats{}

// An interface definition for the [SSOnGlassCAMetalDrawableStats] class.
//
// # Methods
//
//   - [ISSOnGlassCAMetalDrawableStats.DetachedStats]
//   - [ISSOnGlassCAMetalDrawableStats.DictionaryRepresentation]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightCPUEndToEndIntervalStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightCommandBufferCountStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightGPUEndToEndIntervalStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightGPUResidencyStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightOnGPUTimeStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightTotalEndToEndIntervalStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightWaitForGlassStats]
//   - [ISSOnGlassCAMetalDrawableStats.JsonDescription]
//   - [ISSOnGlassCAMetalDrawableStats.MetalFXAutoExposureEnabledStats]
//   - [ISSOnGlassCAMetalDrawableStats.MetalFXEnabledStats]
//   - [ISSOnGlassCAMetalDrawableStats.MetalFXExposureStats]
//   - [ISSOnGlassCAMetalDrawableStats.MetalFXFrameInterpolatorDeltaTimeStats]
//   - [ISSOnGlassCAMetalDrawableStats.MetalFXFrameInterpolatorEnabledStats]
//   - [ISSOnGlassCAMetalDrawableStats.MetalFXInputHeightStats]
//   - [ISSOnGlassCAMetalDrawableStats.MetalFXInputWidthStats]
//   - [ISSOnGlassCAMetalDrawableStats.MetalFXScalingRatioStats]
//   - [ISSOnGlassCAMetalDrawableStats.MetalFXTargetHeightStats]
//   - [ISSOnGlassCAMetalDrawableStats.MetalFXTargetWidthStats]
//   - [ISSOnGlassCAMetalDrawableStats.OnGlassIntervalStats]
//   - [ISSOnGlassCAMetalDrawableStats.InitWithOnGlassDrawableIntervals]
//   - [ISSOnGlassCAMetalDrawableStats.DebugDescription]
//   - [ISSOnGlassCAMetalDrawableStats.Description]
//   - [ISSOnGlassCAMetalDrawableStats.Hash]
//   - [ISSOnGlassCAMetalDrawableStats.Superclass]
type ISSOnGlassCAMetalDrawableStats interface {
	objectivec.IObject

	// Topic: Methods

	DetachedStats() ISignpostSupportValueStats
	DictionaryRepresentation() objectivec.IObject
	InFlightCPUEndToEndIntervalStats() ISignpostSupportValueStats
	InFlightCommandBufferCountStats() ISignpostSupportValueStats
	InFlightGPUEndToEndIntervalStats() ISignpostSupportValueStats
	InFlightGPUResidencyStats() ISignpostSupportValueStats
	InFlightOnGPUTimeStats() ISignpostSupportValueStats
	InFlightTotalEndToEndIntervalStats() ISignpostSupportValueStats
	InFlightWaitForGlassStats() ISignpostSupportValueStats
	JsonDescription(description uint64) objectivec.IObject
	MetalFXAutoExposureEnabledStats() ISignpostSupportValueStats
	MetalFXEnabledStats() ISignpostSupportValueStats
	MetalFXExposureStats() ISignpostSupportValueStats
	MetalFXFrameInterpolatorDeltaTimeStats() ISignpostSupportValueStats
	MetalFXFrameInterpolatorEnabledStats() ISignpostSupportValueStats
	MetalFXInputHeightStats() ISignpostSupportValueStats
	MetalFXInputWidthStats() ISignpostSupportValueStats
	MetalFXScalingRatioStats() ISignpostSupportValueStats
	MetalFXTargetHeightStats() ISignpostSupportValueStats
	MetalFXTargetWidthStats() ISignpostSupportValueStats
	OnGlassIntervalStats() ISignpostSupportValueStats
	InitWithOnGlassDrawableIntervals(intervals objectivec.IObject) SSOnGlassCAMetalDrawableStats
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSOnGlassCAMetalDrawableStats) Init() SSOnGlassCAMetalDrawableStats {
	rv := objc.SendIfResponds[SSOnGlassCAMetalDrawableStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSOnGlassCAMetalDrawableStats) Autorelease() SSOnGlassCAMetalDrawableStats {
	rv := objc.SendIfResponds[SSOnGlassCAMetalDrawableStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSOnGlassCAMetalDrawableStats creates a new SSOnGlassCAMetalDrawableStats instance.
func NewSSOnGlassCAMetalDrawableStats() SSOnGlassCAMetalDrawableStats {
	class := getSSOnGlassCAMetalDrawableStatsClass()
	rv := objc.SendIfResponds[SSOnGlassCAMetalDrawableStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSOnGlassCAMetalDrawableStatsWithOnGlassDrawableIntervals(intervals objectivec.IObject) SSOnGlassCAMetalDrawableStats {
	instance := getSSOnGlassCAMetalDrawableStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithOnGlassDrawableIntervals:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSOnGlassCAMetalDrawableStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOnGlassDrawableIntervals:"), intervals)
	return SSOnGlassCAMetalDrawableStatsFromID(rv)
}

func (s SSOnGlassCAMetalDrawableStats) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSOnGlassCAMetalDrawableStats) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSOnGlassCAMetalDrawableStats) InitWithOnGlassDrawableIntervals(intervals objectivec.IObject) SSOnGlassCAMetalDrawableStats {
	rv := objc.SendIfResponds[SSOnGlassCAMetalDrawableStats](s.ID, objc.Sel("initWithOnGlassDrawableIntervals:"), intervals)
	return rv
}

func (s SSOnGlassCAMetalDrawableStats) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSOnGlassCAMetalDrawableStats) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSOnGlassCAMetalDrawableStats) DetachedStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("detachedStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSOnGlassCAMetalDrawableStats) InFlightCPUEndToEndIntervalStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightCPUEndToEndIntervalStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightCommandBufferCountStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightCommandBufferCountStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightGPUEndToEndIntervalStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightGPUEndToEndIntervalStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightGPUResidencyStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightGPUResidencyStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightOnGPUTimeStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightOnGPUTimeStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightTotalEndToEndIntervalStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightTotalEndToEndIntervalStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightWaitForGlassStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightWaitForGlassStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) MetalFXAutoExposureEnabledStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXAutoExposureEnabledStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) MetalFXEnabledStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXEnabledStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) MetalFXExposureStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXExposureStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) MetalFXFrameInterpolatorDeltaTimeStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXFrameInterpolatorDeltaTimeStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) MetalFXFrameInterpolatorEnabledStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXFrameInterpolatorEnabledStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) MetalFXInputHeightStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXInputHeightStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) MetalFXInputWidthStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXInputWidthStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) MetalFXScalingRatioStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXScalingRatioStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) MetalFXTargetHeightStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXTargetHeightStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) MetalFXTargetWidthStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXTargetWidthStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) OnGlassIntervalStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("onGlassIntervalStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
