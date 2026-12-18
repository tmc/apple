// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTLabelCache] class.
var (
	_GTLabelCacheClass     GTLabelCacheClass
	_GTLabelCacheClassOnce sync.Once
)

func getGTLabelCacheClass() GTLabelCacheClass {
	_GTLabelCacheClassOnce.Do(func() {
		_GTLabelCacheClass = GTLabelCacheClass{class: objc.GetClass("GTLabelCache")}
	})
	return _GTLabelCacheClass
}

// GetGTLabelCacheClass returns the class object for GTLabelCache.
func GetGTLabelCacheClass() GTLabelCacheClass {
	return getGTLabelCacheClass()
}

type GTLabelCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTLabelCacheClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTLabelCacheClass) Alloc() GTLabelCache {
	rv := objc.SendIfResponds[GTLabelCache](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTLabelCache.ObjectLabelForStreamRefFunctionIndex]
//   - [GTLabelCache.InitWithDataSource]
type GTLabelCache struct {
	objectivec.Object
}

// GTLabelCacheFromID constructs a [GTLabelCache] from an objc.ID.
func GTLabelCacheFromID(id objc.ID) GTLabelCache {
	return GTLabelCache{objectivec.Object{ID: id}}
}

// Ensure GTLabelCache implements IGTLabelCache.
var _ IGTLabelCache = GTLabelCache{}

// An interface definition for the [GTLabelCache] class.
//
// # Methods
//
//   - [IGTLabelCache.ObjectLabelForStreamRefFunctionIndex]
//   - [IGTLabelCache.InitWithDataSource]
type IGTLabelCache interface {
	objectivec.IObject

	// Topic: Methods

	ObjectLabelForStreamRefFunctionIndex(ref uint64, index uint64) objectivec.IObject
	InitWithDataSource(source *GTMTLReplayDataSource) GTLabelCache
}

// Init initializes the instance.
func (g GTLabelCache) Init() GTLabelCache {
	rv := objc.SendIfResponds[GTLabelCache](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTLabelCache) Autorelease() GTLabelCache {
	rv := objc.SendIfResponds[GTLabelCache](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTLabelCache creates a new GTLabelCache instance.
func NewGTLabelCache() GTLabelCache {
	class := getGTLabelCacheClass()
	rv := objc.SendIfResponds[GTLabelCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTLabelCacheWithDataSource(source *GTMTLReplayDataSource) GTLabelCache {
	instance := getGTLabelCacheClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDataSource:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTLabelCache{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDataSource:"), unsafe.Pointer(source))
	return GTLabelCacheFromID(rv)
}

func (g GTLabelCache) ObjectLabelForStreamRefFunctionIndex(ref uint64, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("objectLabelForStreamRef:functionIndex:"), ref, index)
	return objectivec.Object{ID: rv}
}
func (g GTLabelCache) InitWithDataSource(source *GTMTLReplayDataSource) GTLabelCache {
	rv := objc.SendIfResponds[GTLabelCache](g.ID, objc.Sel("initWithDataSource:"), unsafe.Pointer(source))
	return rv
}
