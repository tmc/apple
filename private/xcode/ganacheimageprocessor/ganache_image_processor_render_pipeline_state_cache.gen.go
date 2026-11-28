// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageProcessorRenderPipelineStateCache] class.
var (
	_GanacheImageProcessorRenderPipelineStateCacheClass     GanacheImageProcessorRenderPipelineStateCacheClass
	_GanacheImageProcessorRenderPipelineStateCacheClassOnce sync.Once
)

func getGanacheImageProcessorRenderPipelineStateCacheClass() GanacheImageProcessorRenderPipelineStateCacheClass {
	_GanacheImageProcessorRenderPipelineStateCacheClassOnce.Do(func() {
		_GanacheImageProcessorRenderPipelineStateCacheClass = GanacheImageProcessorRenderPipelineStateCacheClass{class: objc.GetClass("GanacheImageProcessor.RenderPipelineStateCache")}
	})
	return _GanacheImageProcessorRenderPipelineStateCacheClass
}

// GetGanacheImageProcessorRenderPipelineStateCacheClass returns the class object for GanacheImageProcessor.RenderPipelineStateCache.
func GetGanacheImageProcessorRenderPipelineStateCacheClass() GanacheImageProcessorRenderPipelineStateCacheClass {
	return getGanacheImageProcessorRenderPipelineStateCacheClass()
}

type GanacheImageProcessorRenderPipelineStateCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorRenderPipelineStateCacheClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorRenderPipelineStateCacheClass) Alloc() GanacheImageProcessorRenderPipelineStateCache {
	rv := objc.SendIfResponds[GanacheImageProcessorRenderPipelineStateCache](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorRenderPipelineStateCache struct {
	objectivec.Object
}

// GanacheImageProcessorRenderPipelineStateCacheFromID constructs a [GanacheImageProcessorRenderPipelineStateCache] from an objc.ID.
func GanacheImageProcessorRenderPipelineStateCacheFromID(id objc.ID) GanacheImageProcessorRenderPipelineStateCache {
	return GanacheImageProcessorRenderPipelineStateCache{objectivec.Object{ID: id}}
}

// Ensure GanacheImageProcessorRenderPipelineStateCache implements IGanacheImageProcessorRenderPipelineStateCache.
var _ IGanacheImageProcessorRenderPipelineStateCache = GanacheImageProcessorRenderPipelineStateCache{}

// An interface definition for the [GanacheImageProcessorRenderPipelineStateCache] class.
type IGanacheImageProcessorRenderPipelineStateCache interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorRenderPipelineStateCache) Autorelease() GanacheImageProcessorRenderPipelineStateCache {
	rv := objc.SendIfResponds[GanacheImageProcessorRenderPipelineStateCache](g.ID, objc.Sel("autorelease"))
	return rv
}
