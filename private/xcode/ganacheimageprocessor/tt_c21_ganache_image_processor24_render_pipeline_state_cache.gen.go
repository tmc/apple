// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [RenderPipelineStateCache] class.
var (
	_RenderPipelineStateCacheClass     RenderPipelineStateCacheClass
	_RenderPipelineStateCacheClassOnce sync.Once
)

func getRenderPipelineStateCacheClass() RenderPipelineStateCacheClass {
	_RenderPipelineStateCacheClassOnce.Do(func() {
		_RenderPipelineStateCacheClass = RenderPipelineStateCacheClass{class: objc.GetClass("_TtC21GanacheImageProcessor24RenderPipelineStateCache")}
	})
	return _RenderPipelineStateCacheClass
}

// GetRenderPipelineStateCacheClass returns the class object for _TtC21GanacheImageProcessor24RenderPipelineStateCache.
func GetRenderPipelineStateCacheClass() RenderPipelineStateCacheClass {
	return getRenderPipelineStateCacheClass()
}

type RenderPipelineStateCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc RenderPipelineStateCacheClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc RenderPipelineStateCacheClass) Alloc() RenderPipelineStateCache {
	rv := objc.SendIfResponds[RenderPipelineStateCache](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

type RenderPipelineStateCache struct {
	objectivec.Object
}

// RenderPipelineStateCacheFromID constructs a [RenderPipelineStateCache] from an objc.ID.
func RenderPipelineStateCacheFromID(id objc.ID) RenderPipelineStateCache {
	return RenderPipelineStateCache{objectivec.Object{ID: id}}
}

// NOTE: RenderPipelineStateCache struct embeds objectivec.Object (parent type unavailable) but
// IRenderPipelineStateCache embeds the parent interface; skip compile-time assertion.

// An interface definition for the [RenderPipelineStateCache] class.
type IRenderPipelineStateCache interface {
	objectivec.IObject
}

// Init initializes the instance.
func (r RenderPipelineStateCache) Init() RenderPipelineStateCache {
	rv := objc.SendIfResponds[RenderPipelineStateCache](r.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (r RenderPipelineStateCache) Autorelease() RenderPipelineStateCache {
	rv := objc.SendIfResponds[RenderPipelineStateCache](r.ID, objc.Sel("autorelease"))
	return rv
}

// NewRenderPipelineStateCache creates a new RenderPipelineStateCache instance.
func NewRenderPipelineStateCache() RenderPipelineStateCache {
	class := getRenderPipelineStateCacheClass()
	rv := objc.SendIfResponds[RenderPipelineStateCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}
