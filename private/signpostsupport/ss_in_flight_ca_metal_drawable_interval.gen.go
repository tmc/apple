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
//   - [SSInFlightCAMetalDrawableInterval.Detached]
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
//   - [SSInFlightCAMetalDrawableInterval.GptkAccelerationEncoderCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkBlitEncoderCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkBuildBVHCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkClearCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkCommandBufferCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkComputeEncoderCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkCopyCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkDispatchCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkDispatchMeshCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkDispatchRaysCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkExecuteIndirectCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkFragmentDrawCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkGeometryDrawCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkGeometryTessDrawCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkRayQueryCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkRefitBVHCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkRenderEncoderCount]
//   - [SSInFlightCAMetalDrawableInterval.GptkTessellationDrawCount]
//   - [SSInFlightCAMetalDrawableInterval.GpuEndToEndWalltime]
//   - [SSInFlightCAMetalDrawableInterval.GpuResidencyRatio]
//   - [SSInFlightCAMetalDrawableInterval.GpuWalltimeInterval]
//   - [SSInFlightCAMetalDrawableInterval.HasDetachedAndNextDrawableWaitWalltime]
//   - [SSInFlightCAMetalDrawableInterval.HasGPTk]
//   - [SSInFlightCAMetalDrawableInterval.HasMetalFX]
//   - [SSInFlightCAMetalDrawableInterval.JsonDescription]
//   - [SSInFlightCAMetalDrawableInterval.MetalFXAutoExposureEnabled]
//   - [SSInFlightCAMetalDrawableInterval.MetalFXEnabled]
//   - [SSInFlightCAMetalDrawableInterval.MetalFXExposure]
//   - [SSInFlightCAMetalDrawableInterval.MetalFXFrameInterpolatorDeltaTime]
//   - [SSInFlightCAMetalDrawableInterval.MetalFXFrameInterpolatorEnabled]
//   - [SSInFlightCAMetalDrawableInterval.MetalFXInputHeight]
//   - [SSInFlightCAMetalDrawableInterval.MetalFXInputWidth]
//   - [SSInFlightCAMetalDrawableInterval.MetalFXScalingRatio]
//   - [SSInFlightCAMetalDrawableInterval.MetalFXTargetHeight]
//   - [SSInFlightCAMetalDrawableInterval.MetalFXTargetWidth]
//   - [SSInFlightCAMetalDrawableInterval.NextDrawableWaitWalltime]
//   - [SSInFlightCAMetalDrawableInterval.OnGPUTime]
//   - [SSInFlightCAMetalDrawableInterval.ScalingMethod]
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
//   - [ISSInFlightCAMetalDrawableInterval.Detached]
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
//   - [ISSInFlightCAMetalDrawableInterval.GptkAccelerationEncoderCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkBlitEncoderCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkBuildBVHCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkClearCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkCommandBufferCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkComputeEncoderCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkCopyCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkDispatchCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkDispatchMeshCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkDispatchRaysCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkExecuteIndirectCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkFragmentDrawCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkGeometryDrawCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkGeometryTessDrawCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkRayQueryCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkRefitBVHCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkRenderEncoderCount]
//   - [ISSInFlightCAMetalDrawableInterval.GptkTessellationDrawCount]
//   - [ISSInFlightCAMetalDrawableInterval.GpuEndToEndWalltime]
//   - [ISSInFlightCAMetalDrawableInterval.GpuResidencyRatio]
//   - [ISSInFlightCAMetalDrawableInterval.GpuWalltimeInterval]
//   - [ISSInFlightCAMetalDrawableInterval.HasDetachedAndNextDrawableWaitWalltime]
//   - [ISSInFlightCAMetalDrawableInterval.HasGPTk]
//   - [ISSInFlightCAMetalDrawableInterval.HasMetalFX]
//   - [ISSInFlightCAMetalDrawableInterval.JsonDescription]
//   - [ISSInFlightCAMetalDrawableInterval.MetalFXAutoExposureEnabled]
//   - [ISSInFlightCAMetalDrawableInterval.MetalFXEnabled]
//   - [ISSInFlightCAMetalDrawableInterval.MetalFXExposure]
//   - [ISSInFlightCAMetalDrawableInterval.MetalFXFrameInterpolatorDeltaTime]
//   - [ISSInFlightCAMetalDrawableInterval.MetalFXFrameInterpolatorEnabled]
//   - [ISSInFlightCAMetalDrawableInterval.MetalFXInputHeight]
//   - [ISSInFlightCAMetalDrawableInterval.MetalFXInputWidth]
//   - [ISSInFlightCAMetalDrawableInterval.MetalFXScalingRatio]
//   - [ISSInFlightCAMetalDrawableInterval.MetalFXTargetHeight]
//   - [ISSInFlightCAMetalDrawableInterval.MetalFXTargetWidth]
//   - [ISSInFlightCAMetalDrawableInterval.NextDrawableWaitWalltime]
//   - [ISSInFlightCAMetalDrawableInterval.OnGPUTime]
//   - [ISSInFlightCAMetalDrawableInterval.ScalingMethod]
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
	Detached() bool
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
	GptkAccelerationEncoderCount() uint32
	GptkBlitEncoderCount() uint32
	GptkBuildBVHCount() uint32
	GptkClearCount() uint32
	GptkCommandBufferCount() uint32
	GptkComputeEncoderCount() uint32
	GptkCopyCount() uint32
	GptkDispatchCount() uint32
	GptkDispatchMeshCount() uint32
	GptkDispatchRaysCount() uint32
	GptkExecuteIndirectCount() uint32
	GptkFragmentDrawCount() uint32
	GptkGeometryDrawCount() uint32
	GptkGeometryTessDrawCount() uint32
	GptkRayQueryCount() uint32
	GptkRefitBVHCount() uint32
	GptkRenderEncoderCount() uint32
	GptkTessellationDrawCount() uint32
	GpuEndToEndWalltime() float64
	GpuResidencyRatio() float64
	GpuWalltimeInterval() unsafe.Pointer
	HasDetachedAndNextDrawableWaitWalltime() bool
	HasGPTk() bool
	HasMetalFX() bool
	JsonDescription(description uint64) objectivec.IObject
	MetalFXAutoExposureEnabled() bool
	MetalFXEnabled() bool
	MetalFXExposure() float64
	MetalFXFrameInterpolatorDeltaTime() float64
	MetalFXFrameInterpolatorEnabled() bool
	MetalFXInputHeight() uint32
	MetalFXInputWidth() uint32
	MetalFXScalingRatio() float64
	MetalFXTargetHeight() uint32
	MetalFXTargetWidth() uint32
	NextDrawableWaitWalltime() float64
	OnGPUTime() float64
	ScalingMethod() uint32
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
func (s SSInFlightCAMetalDrawableInterval) Detached() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("detached"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSInFlightCAMetalDrawableInterval) GptkAccelerationEncoderCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkAccelerationEncoderCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkBlitEncoderCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkBlitEncoderCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkBuildBVHCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkBuildBVHCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkClearCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkClearCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkCommandBufferCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkCommandBufferCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkComputeEncoderCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkComputeEncoderCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkCopyCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkCopyCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkDispatchCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkDispatchCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkDispatchMeshCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkDispatchMeshCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkDispatchRaysCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkDispatchRaysCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkExecuteIndirectCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkExecuteIndirectCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkFragmentDrawCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkFragmentDrawCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkGeometryDrawCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkGeometryDrawCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkGeometryTessDrawCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkGeometryTessDrawCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkRayQueryCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkRayQueryCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkRefitBVHCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkRefitBVHCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkRenderEncoderCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkRenderEncoderCount"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) GptkTessellationDrawCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("gptkTessellationDrawCount"))
	return rv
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
func (s SSInFlightCAMetalDrawableInterval) HasDetachedAndNextDrawableWaitWalltime() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("hasDetachedAndNextDrawableWaitWalltime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) HasGPTk() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("hasGPTk"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) HasMetalFX() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("hasMetalFX"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) MetalFXAutoExposureEnabled() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("metalFXAutoExposureEnabled"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) MetalFXEnabled() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("metalFXEnabled"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) MetalFXExposure() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("metalFXExposure"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) MetalFXFrameInterpolatorDeltaTime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("metalFXFrameInterpolatorDeltaTime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) MetalFXFrameInterpolatorEnabled() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("metalFXFrameInterpolatorEnabled"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) MetalFXInputHeight() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("metalFXInputHeight"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) MetalFXInputWidth() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("metalFXInputWidth"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) MetalFXScalingRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("metalFXScalingRatio"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) MetalFXTargetHeight() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("metalFXTargetHeight"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) MetalFXTargetWidth() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("metalFXTargetWidth"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) NextDrawableWaitWalltime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("nextDrawableWaitWalltime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) OnGPUTime() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("onGPUTime"))
	return rv
}
func (s SSInFlightCAMetalDrawableInterval) ScalingMethod() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("scalingMethod"))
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
