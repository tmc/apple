// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageProcessorComputePipelineStateCache] class.
var (
	_GanacheImageProcessorComputePipelineStateCacheClass     GanacheImageProcessorComputePipelineStateCacheClass
	_GanacheImageProcessorComputePipelineStateCacheClassOnce sync.Once
)

func getGanacheImageProcessorComputePipelineStateCacheClass() GanacheImageProcessorComputePipelineStateCacheClass {
	_GanacheImageProcessorComputePipelineStateCacheClassOnce.Do(func() {
		_GanacheImageProcessorComputePipelineStateCacheClass = GanacheImageProcessorComputePipelineStateCacheClass{class: objc.GetClass("GanacheImageProcessor.ComputePipelineStateCache")}
	})
	return _GanacheImageProcessorComputePipelineStateCacheClass
}

// GetGanacheImageProcessorComputePipelineStateCacheClass returns the class object for GanacheImageProcessor.ComputePipelineStateCache.
func GetGanacheImageProcessorComputePipelineStateCacheClass() GanacheImageProcessorComputePipelineStateCacheClass {
	return getGanacheImageProcessorComputePipelineStateCacheClass()
}

type GanacheImageProcessorComputePipelineStateCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageProcessorComputePipelineStateCacheClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageProcessorComputePipelineStateCacheClass) Alloc() GanacheImageProcessorComputePipelineStateCache {
	rv := objc.SendIfResponds[GanacheImageProcessorComputePipelineStateCache](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageProcessorComputePipelineStateCache struct {
	objectivec.Object
}

// GanacheImageProcessorComputePipelineStateCacheFromID constructs a [GanacheImageProcessorComputePipelineStateCache] from an objc.ID.
func GanacheImageProcessorComputePipelineStateCacheFromID(id objc.ID) GanacheImageProcessorComputePipelineStateCache {
	return GanacheImageProcessorComputePipelineStateCache{objectivec.Object{ID: id}}
}

// Ensure GanacheImageProcessorComputePipelineStateCache implements IGanacheImageProcessorComputePipelineStateCache.
var _ IGanacheImageProcessorComputePipelineStateCache = GanacheImageProcessorComputePipelineStateCache{}

// An interface definition for the [GanacheImageProcessorComputePipelineStateCache] class.
type IGanacheImageProcessorComputePipelineStateCache interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageProcessorComputePipelineStateCache) Autorelease() GanacheImageProcessorComputePipelineStateCache {
	rv := objc.SendIfResponds[GanacheImageProcessorComputePipelineStateCache](g.ID, objc.Sel("autorelease"))
	return rv
}
