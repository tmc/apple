// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMetalLayerFrameStatsGPTk] class.
var (
	_SSCAMetalLayerFrameStatsGPTkClass     SSCAMetalLayerFrameStatsGPTkClass
	_SSCAMetalLayerFrameStatsGPTkClassOnce sync.Once
)

func getSSCAMetalLayerFrameStatsGPTkClass() SSCAMetalLayerFrameStatsGPTkClass {
	_SSCAMetalLayerFrameStatsGPTkClassOnce.Do(func() {
		_SSCAMetalLayerFrameStatsGPTkClass = SSCAMetalLayerFrameStatsGPTkClass{class: objc.GetClass("SSCAMetalLayerFrameStatsGPTk")}
	})
	return _SSCAMetalLayerFrameStatsGPTkClass
}

// GetSSCAMetalLayerFrameStatsGPTkClass returns the class object for SSCAMetalLayerFrameStatsGPTk.
func GetSSCAMetalLayerFrameStatsGPTkClass() SSCAMetalLayerFrameStatsGPTkClass {
	return getSSCAMetalLayerFrameStatsGPTkClass()
}

type SSCAMetalLayerFrameStatsGPTkClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMetalLayerFrameStatsGPTkClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMetalLayerFrameStatsGPTkClass) Alloc() SSCAMetalLayerFrameStatsGPTk {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStatsGPTk](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMetalLayerFrameStatsGPTk.DictionaryRepresentation]
//   - [SSCAMetalLayerFrameStatsGPTk.FrameCount]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkAccelerationEncoderCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkBlitEncoderCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkBuildBVHCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkClearCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkCommandBufferCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkComputeEncoderCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkCopyCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkDispatchCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkDispatchMeshCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkDispatchRaysCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkExecuteIndirectCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkFragmentDrawCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkGeometryDrawCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkGeometryTessDrawCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkRayQueryCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkRefitBVHCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkRenderEncoderCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.GptkTessellationDrawCountStats]
//   - [SSCAMetalLayerFrameStatsGPTk.JsonDescription]
//   - [SSCAMetalLayerFrameStatsGPTk.InitWithSignpostAggregation]
//   - [SSCAMetalLayerFrameStatsGPTk.DebugDescription]
//   - [SSCAMetalLayerFrameStatsGPTk.Description]
//   - [SSCAMetalLayerFrameStatsGPTk.Hash]
//   - [SSCAMetalLayerFrameStatsGPTk.Superclass]
type SSCAMetalLayerFrameStatsGPTk struct {
	objectivec.Object
}

// SSCAMetalLayerFrameStatsGPTkFromID constructs a [SSCAMetalLayerFrameStatsGPTk] from an objc.ID.
func SSCAMetalLayerFrameStatsGPTkFromID(id objc.ID) SSCAMetalLayerFrameStatsGPTk {
	return SSCAMetalLayerFrameStatsGPTk{objectivec.Object{ID: id}}
}

// Ensure SSCAMetalLayerFrameStatsGPTk implements ISSCAMetalLayerFrameStatsGPTk.
var _ ISSCAMetalLayerFrameStatsGPTk = SSCAMetalLayerFrameStatsGPTk{}

// An interface definition for the [SSCAMetalLayerFrameStatsGPTk] class.
//
// # Methods
//
//   - [ISSCAMetalLayerFrameStatsGPTk.DictionaryRepresentation]
//   - [ISSCAMetalLayerFrameStatsGPTk.FrameCount]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkAccelerationEncoderCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkBlitEncoderCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkBuildBVHCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkClearCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkCommandBufferCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkComputeEncoderCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkCopyCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkDispatchCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkDispatchMeshCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkDispatchRaysCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkExecuteIndirectCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkFragmentDrawCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkGeometryDrawCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkGeometryTessDrawCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkRayQueryCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkRefitBVHCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkRenderEncoderCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.GptkTessellationDrawCountStats]
//   - [ISSCAMetalLayerFrameStatsGPTk.JsonDescription]
//   - [ISSCAMetalLayerFrameStatsGPTk.InitWithSignpostAggregation]
//   - [ISSCAMetalLayerFrameStatsGPTk.DebugDescription]
//   - [ISSCAMetalLayerFrameStatsGPTk.Description]
//   - [ISSCAMetalLayerFrameStatsGPTk.Hash]
//   - [ISSCAMetalLayerFrameStatsGPTk.Superclass]
type ISSCAMetalLayerFrameStatsGPTk interface {
	objectivec.IObject

	// Topic: Methods

	DictionaryRepresentation() objectivec.IObject
	FrameCount() uint64
	GptkAccelerationEncoderCountStats() ISSCAMLRawStats
	GptkBlitEncoderCountStats() ISSCAMLRawStats
	GptkBuildBVHCountStats() ISSCAMLRawStats
	GptkClearCountStats() ISSCAMLRawStats
	GptkCommandBufferCountStats() ISSCAMLRawStats
	GptkComputeEncoderCountStats() ISSCAMLRawStats
	GptkCopyCountStats() ISSCAMLRawStats
	GptkDispatchCountStats() ISSCAMLRawStats
	GptkDispatchMeshCountStats() ISSCAMLRawStats
	GptkDispatchRaysCountStats() ISSCAMLRawStats
	GptkExecuteIndirectCountStats() ISSCAMLRawStats
	GptkFragmentDrawCountStats() ISSCAMLRawStats
	GptkGeometryDrawCountStats() ISSCAMLRawStats
	GptkGeometryTessDrawCountStats() ISSCAMLRawStats
	GptkRayQueryCountStats() ISSCAMLRawStats
	GptkRefitBVHCountStats() ISSCAMLRawStats
	GptkRenderEncoderCountStats() ISSCAMLRawStats
	GptkTessellationDrawCountStats() ISSCAMLRawStats
	JsonDescription(description uint64) objectivec.IObject
	InitWithSignpostAggregation(aggregation objectivec.IObject) SSCAMetalLayerFrameStatsGPTk
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSCAMetalLayerFrameStatsGPTk) Init() SSCAMetalLayerFrameStatsGPTk {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStatsGPTk](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMetalLayerFrameStatsGPTk) Autorelease() SSCAMetalLayerFrameStatsGPTk {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStatsGPTk](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMetalLayerFrameStatsGPTk creates a new SSCAMetalLayerFrameStatsGPTk instance.
func NewSSCAMetalLayerFrameStatsGPTk() SSCAMetalLayerFrameStatsGPTk {
	class := getSSCAMetalLayerFrameStatsGPTkClass()
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStatsGPTk](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMetalLayerFrameStatsGPTkWithSignpostAggregation(aggregation objectivec.IObject) SSCAMetalLayerFrameStatsGPTk {
	instance := getSSCAMetalLayerFrameStatsGPTkClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSignpostAggregation:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerFrameStatsGPTk{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSignpostAggregation:"), aggregation)
	return SSCAMetalLayerFrameStatsGPTkFromID(rv)
}

func (s SSCAMetalLayerFrameStatsGPTk) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerFrameStatsGPTk) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerFrameStatsGPTk) InitWithSignpostAggregation(aggregation objectivec.IObject) SSCAMetalLayerFrameStatsGPTk {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStatsGPTk](s.ID, objc.Sel("initWithSignpostAggregation:"), aggregation)
	return rv
}

func (s SSCAMetalLayerFrameStatsGPTk) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerFrameStatsGPTk) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerFrameStatsGPTk) FrameCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("frameCount"))
	return rv
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkAccelerationEncoderCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkAccelerationEncoderCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkBlitEncoderCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkBlitEncoderCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkBuildBVHCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkBuildBVHCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkClearCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkClearCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkCommandBufferCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkCommandBufferCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkComputeEncoderCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkComputeEncoderCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkCopyCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkCopyCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkDispatchCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkDispatchCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkDispatchMeshCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkDispatchMeshCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkDispatchRaysCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkDispatchRaysCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkExecuteIndirectCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkExecuteIndirectCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkFragmentDrawCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkFragmentDrawCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkGeometryDrawCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkGeometryDrawCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkGeometryTessDrawCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkGeometryTessDrawCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkRayQueryCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkRayQueryCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkRefitBVHCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkRefitBVHCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkRenderEncoderCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkRenderEncoderCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) GptkTessellationDrawCountStats() ISSCAMLRawStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gptkTessellationDrawCountStats"))
	return SSCAMLRawStatsFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsGPTk) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerFrameStatsGPTk) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
