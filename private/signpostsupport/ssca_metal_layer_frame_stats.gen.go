// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMetalLayerFrameStats] class.
var (
	_SSCAMetalLayerFrameStatsClass     SSCAMetalLayerFrameStatsClass
	_SSCAMetalLayerFrameStatsClassOnce sync.Once
)

func getSSCAMetalLayerFrameStatsClass() SSCAMetalLayerFrameStatsClass {
	_SSCAMetalLayerFrameStatsClassOnce.Do(func() {
		_SSCAMetalLayerFrameStatsClass = SSCAMetalLayerFrameStatsClass{class: objc.GetClass("SSCAMetalLayerFrameStats")}
	})
	return _SSCAMetalLayerFrameStatsClass
}

// GetSSCAMetalLayerFrameStatsClass returns the class object for SSCAMetalLayerFrameStats.
func GetSSCAMetalLayerFrameStatsClass() SSCAMetalLayerFrameStatsClass {
	return getSSCAMetalLayerFrameStatsClass()
}

type SSCAMetalLayerFrameStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMetalLayerFrameStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMetalLayerFrameStatsClass) Alloc() SSCAMetalLayerFrameStats {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMetalLayerFrameStats.CommandBufferCount]
//   - [SSCAMetalLayerFrameStats.CommandBuffersPerSecond]
//   - [SSCAMetalLayerFrameStats.CpuEndToEndWalltimeStats]
//   - [SSCAMetalLayerFrameStats.DetachCount]
//   - [SSCAMetalLayerFrameStats.DictionaryRepresentation]
//   - [SSCAMetalLayerFrameStats.FrameCount]
//   - [SSCAMetalLayerFrameStats.FramesPerSecond]
//   - [SSCAMetalLayerFrameStats.GptkStats]
//   - [SSCAMetalLayerFrameStats.GpuDoneToCompletedWalltimeStats]
//   - [SSCAMetalLayerFrameStats.GpuEndToEndWalltimeStats]
//   - [SSCAMetalLayerFrameStats.JsonDescription]
//   - [SSCAMetalLayerFrameStats.MetalFXAutoExposureEnabledCount]
//   - [SSCAMetalLayerFrameStats.MetalFXDenoisingScalingCount]
//   - [SSCAMetalLayerFrameStats.MetalFXEnabledCount]
//   - [SSCAMetalLayerFrameStats.MetalFXExposureStats]
//   - [SSCAMetalLayerFrameStats.MetalFXFrameInterpolatorDeltaTimeStats]
//   - [SSCAMetalLayerFrameStats.MetalFXFrameInterpolatorEnabledCount]
//   - [SSCAMetalLayerFrameStats.MetalFXScalingRatioStats]
//   - [SSCAMetalLayerFrameStats.MetalFXSpatialScalingCount]
//   - [SSCAMetalLayerFrameStats.MetalFXTemporalScalingCount]
//   - [SSCAMetalLayerFrameStats.NextDrawableWaitTimeStats]
//   - [SSCAMetalLayerFrameStats.OnGPUWalltimeStats]
//   - [SSCAMetalLayerFrameStats.ParentIntervalStats]
//   - [SSCAMetalLayerFrameStats.ShaderCompilerStats]
//   - [SSCAMetalLayerFrameStats.TotalEndToEndWalltimeStats]
//   - [SSCAMetalLayerFrameStats.InitWithSignpostAggregationPresentedGPTkStatsAggregationShaderCompilerStatsParentIntervalStats]
//   - [SSCAMetalLayerFrameStats.DebugDescription]
//   - [SSCAMetalLayerFrameStats.Description]
//   - [SSCAMetalLayerFrameStats.Hash]
//   - [SSCAMetalLayerFrameStats.Superclass]
type SSCAMetalLayerFrameStats struct {
	objectivec.Object
}

// SSCAMetalLayerFrameStatsFromID constructs a [SSCAMetalLayerFrameStats] from an objc.ID.
func SSCAMetalLayerFrameStatsFromID(id objc.ID) SSCAMetalLayerFrameStats {
	return SSCAMetalLayerFrameStats{objectivec.Object{ID: id}}
}

// Ensure SSCAMetalLayerFrameStats implements ISSCAMetalLayerFrameStats.
var _ ISSCAMetalLayerFrameStats = SSCAMetalLayerFrameStats{}

// An interface definition for the [SSCAMetalLayerFrameStats] class.
//
// # Methods
//
//   - [ISSCAMetalLayerFrameStats.CommandBufferCount]
//   - [ISSCAMetalLayerFrameStats.CommandBuffersPerSecond]
//   - [ISSCAMetalLayerFrameStats.CpuEndToEndWalltimeStats]
//   - [ISSCAMetalLayerFrameStats.DetachCount]
//   - [ISSCAMetalLayerFrameStats.DictionaryRepresentation]
//   - [ISSCAMetalLayerFrameStats.FrameCount]
//   - [ISSCAMetalLayerFrameStats.FramesPerSecond]
//   - [ISSCAMetalLayerFrameStats.GptkStats]
//   - [ISSCAMetalLayerFrameStats.GpuDoneToCompletedWalltimeStats]
//   - [ISSCAMetalLayerFrameStats.GpuEndToEndWalltimeStats]
//   - [ISSCAMetalLayerFrameStats.JsonDescription]
//   - [ISSCAMetalLayerFrameStats.MetalFXAutoExposureEnabledCount]
//   - [ISSCAMetalLayerFrameStats.MetalFXDenoisingScalingCount]
//   - [ISSCAMetalLayerFrameStats.MetalFXEnabledCount]
//   - [ISSCAMetalLayerFrameStats.MetalFXExposureStats]
//   - [ISSCAMetalLayerFrameStats.MetalFXFrameInterpolatorDeltaTimeStats]
//   - [ISSCAMetalLayerFrameStats.MetalFXFrameInterpolatorEnabledCount]
//   - [ISSCAMetalLayerFrameStats.MetalFXScalingRatioStats]
//   - [ISSCAMetalLayerFrameStats.MetalFXSpatialScalingCount]
//   - [ISSCAMetalLayerFrameStats.MetalFXTemporalScalingCount]
//   - [ISSCAMetalLayerFrameStats.NextDrawableWaitTimeStats]
//   - [ISSCAMetalLayerFrameStats.OnGPUWalltimeStats]
//   - [ISSCAMetalLayerFrameStats.ParentIntervalStats]
//   - [ISSCAMetalLayerFrameStats.ShaderCompilerStats]
//   - [ISSCAMetalLayerFrameStats.TotalEndToEndWalltimeStats]
//   - [ISSCAMetalLayerFrameStats.InitWithSignpostAggregationPresentedGPTkStatsAggregationShaderCompilerStatsParentIntervalStats]
//   - [ISSCAMetalLayerFrameStats.DebugDescription]
//   - [ISSCAMetalLayerFrameStats.Description]
//   - [ISSCAMetalLayerFrameStats.Hash]
//   - [ISSCAMetalLayerFrameStats.Superclass]
type ISSCAMetalLayerFrameStats interface {
	objectivec.IObject

	// Topic: Methods

	CommandBufferCount() uint64
	CommandBuffersPerSecond() float64
	CpuEndToEndWalltimeStats() ISSCAMLDurationStats
	DetachCount() foundation.NSNumber
	DictionaryRepresentation() objectivec.IObject
	FrameCount() uint64
	FramesPerSecond() float64
	GptkStats() ISSCAMetalLayerFrameStatsGPTk
	GpuDoneToCompletedWalltimeStats() ISSCAMLDurationStats
	GpuEndToEndWalltimeStats() ISSCAMLDurationStats
	JsonDescription(description uint64) objectivec.IObject
	MetalFXAutoExposureEnabledCount() uint64
	MetalFXDenoisingScalingCount() uint64
	MetalFXEnabledCount() uint64
	MetalFXExposureStats() ISSCAMLRawStats
	MetalFXFrameInterpolatorDeltaTimeStats() ISSCAMLDurationStats
	MetalFXFrameInterpolatorEnabledCount() uint64
	MetalFXScalingRatioStats() ISSCAMLRawStats
	MetalFXSpatialScalingCount() uint64
	MetalFXTemporalScalingCount() uint64
	NextDrawableWaitTimeStats() ISSCAMLDurationStats
	OnGPUWalltimeStats() ISSCAMLDurationStats
	ParentIntervalStats() ISSCAMetalLayerStats
	ShaderCompilerStats() ISSCAMetalLayerFrameStatsShaderCompiler
	TotalEndToEndWalltimeStats() ISSCAMLDurationStats
	InitWithSignpostAggregationPresentedGPTkStatsAggregationShaderCompilerStatsParentIntervalStats(aggregation objectivec.IObject, aggregation2 objectivec.IObject, stats objectivec.IObject, stats2 objectivec.IObject) SSCAMetalLayerFrameStats
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSCAMetalLayerFrameStats) Init() SSCAMetalLayerFrameStats {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMetalLayerFrameStats) Autorelease() SSCAMetalLayerFrameStats {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMetalLayerFrameStats creates a new SSCAMetalLayerFrameStats instance.
func NewSSCAMetalLayerFrameStats() SSCAMetalLayerFrameStats {
	class := getSSCAMetalLayerFrameStatsClass()
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMetalLayerFrameStatsWithSignpostAggregationPresentedGPTkStatsAggregationShaderCompilerStatsParentIntervalStats(aggregation objectivec.IObject, aggregation2 objectivec.IObject, stats objectivec.IObject, stats2 objectivec.IObject) SSCAMetalLayerFrameStats {
	instance := getSSCAMetalLayerFrameStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSignpostAggregation:presentedGPTkStatsAggregation:shaderCompilerStats:parentIntervalStats:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerFrameStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSignpostAggregation:presentedGPTkStatsAggregation:shaderCompilerStats:parentIntervalStats:"), aggregation, aggregation2, stats, stats2)
	return SSCAMetalLayerFrameStatsFromID(rv)
}

func (s SSCAMetalLayerFrameStats) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerFrameStats) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerFrameStats) InitWithSignpostAggregationPresentedGPTkStatsAggregationShaderCompilerStatsParentIntervalStats(aggregation objectivec.IObject, aggregation2 objectivec.IObject, stats objectivec.IObject, stats2 objectivec.IObject) SSCAMetalLayerFrameStats {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStats](s.ID, objc.Sel("initWithSignpostAggregation:presentedGPTkStatsAggregation:shaderCompilerStats:parentIntervalStats:"), aggregation, aggregation2, stats, stats2)
	return rv
}

func (s SSCAMetalLayerFrameStats) CommandBufferCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("commandBufferCount"))
	return rv
}
func (s SSCAMetalLayerFrameStats) CommandBuffersPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("commandBuffersPerSecond"))
	return rv
}
func (s SSCAMetalLayerFrameStats) CpuEndToEndWalltimeStats() ISSCAMLDurationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cpuEndToEndWalltimeStats"))
	return SSCAMLDurationStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStats) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerFrameStats) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerFrameStats) DetachCount() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("detachCount"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStats) FrameCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("frameCount"))
	return rv
}
func (s SSCAMetalLayerFrameStats) FramesPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("framesPerSecond"))
	return rv
}
func (s SSCAMetalLayerFrameStats) GptkStats() ISSCAMetalLayerFrameStatsGPTk {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkStats"))
	return SSCAMetalLayerFrameStatsGPTkFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStats) GpuDoneToCompletedWalltimeStats() ISSCAMLDurationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gpuDoneToCompletedWalltimeStats"))
	return SSCAMLDurationStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStats) GpuEndToEndWalltimeStats() ISSCAMLDurationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gpuEndToEndWalltimeStats"))
	return SSCAMLDurationStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStats) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerFrameStats) MetalFXAutoExposureEnabledCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("metalFXAutoExposureEnabledCount"))
	return rv
}
func (s SSCAMetalLayerFrameStats) MetalFXDenoisingScalingCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("metalFXDenoisingScalingCount"))
	return rv
}
func (s SSCAMetalLayerFrameStats) MetalFXEnabledCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("metalFXEnabledCount"))
	return rv
}
func (s SSCAMetalLayerFrameStats) MetalFXExposureStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXExposureStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStats) MetalFXFrameInterpolatorDeltaTimeStats() ISSCAMLDurationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXFrameInterpolatorDeltaTimeStats"))
	return SSCAMLDurationStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStats) MetalFXFrameInterpolatorEnabledCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("metalFXFrameInterpolatorEnabledCount"))
	return rv
}
func (s SSCAMetalLayerFrameStats) MetalFXScalingRatioStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("metalFXScalingRatioStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStats) MetalFXSpatialScalingCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("metalFXSpatialScalingCount"))
	return rv
}
func (s SSCAMetalLayerFrameStats) MetalFXTemporalScalingCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("metalFXTemporalScalingCount"))
	return rv
}
func (s SSCAMetalLayerFrameStats) NextDrawableWaitTimeStats() ISSCAMLDurationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("nextDrawableWaitTimeStats"))
	return SSCAMLDurationStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStats) OnGPUWalltimeStats() ISSCAMLDurationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("onGPUWalltimeStats"))
	return SSCAMLDurationStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStats) ParentIntervalStats() ISSCAMetalLayerStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("parentIntervalStats"))
	return SSCAMetalLayerStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStats) ShaderCompilerStats() ISSCAMetalLayerFrameStatsShaderCompiler {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("shaderCompilerStats"))
	return SSCAMetalLayerFrameStatsShaderCompilerFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStats) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSCAMetalLayerFrameStats) TotalEndToEndWalltimeStats() ISSCAMLDurationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalEndToEndWalltimeStats"))
	return SSCAMLDurationStatsFromID(objc.ID(rv))
}
