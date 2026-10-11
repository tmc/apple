// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ComputePipelineStateCache] class.
var (
	_ComputePipelineStateCacheClass     ComputePipelineStateCacheClass
	_ComputePipelineStateCacheClassOnce sync.Once
)

func getComputePipelineStateCacheClass() ComputePipelineStateCacheClass {
	_ComputePipelineStateCacheClassOnce.Do(func() {
		_ComputePipelineStateCacheClass = ComputePipelineStateCacheClass{class: objc.GetClass("_TtC21GanacheImageProcessor25ComputePipelineStateCache")}
	})
	return _ComputePipelineStateCacheClass
}

// GetComputePipelineStateCacheClass returns the class object for _TtC21GanacheImageProcessor25ComputePipelineStateCache.
func GetComputePipelineStateCacheClass() ComputePipelineStateCacheClass {
	return getComputePipelineStateCacheClass()
}

type ComputePipelineStateCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc ComputePipelineStateCacheClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc ComputePipelineStateCacheClass) Alloc() ComputePipelineStateCache {
	rv := objc.SendIfResponds[ComputePipelineStateCache](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type ComputePipelineStateCache struct {
	objectivec.Object
}

// ComputePipelineStateCacheFromID constructs a [ComputePipelineStateCache] from an objc.ID.
func ComputePipelineStateCacheFromID(id objc.ID) ComputePipelineStateCache {
	return ComputePipelineStateCache{objectivec.Object{ID: id}}
}

// NOTE: ComputePipelineStateCache struct embeds objectivec.Object (parent type unavailable) but
// IComputePipelineStateCache embeds the parent interface; skip compile-time assertion.

// An interface definition for the [ComputePipelineStateCache] class.
type IComputePipelineStateCache interface {
	objectivec.IObject
}

// Init initializes the instance.
func (c ComputePipelineStateCache) Init() ComputePipelineStateCache {
	rv := objc.SendIfResponds[ComputePipelineStateCache](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c ComputePipelineStateCache) Autorelease() ComputePipelineStateCache {
	rv := objc.SendIfResponds[ComputePipelineStateCache](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewComputePipelineStateCache creates a new ComputePipelineStateCache instance.
func NewComputePipelineStateCache() ComputePipelineStateCache {
	class := getComputePipelineStateCacheClass()
	rv := objc.SendIfResponds[ComputePipelineStateCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}
