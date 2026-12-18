// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplaySharedBufferHeap] class.
var (
	_GTMTLReplaySharedBufferHeapClass     GTMTLReplaySharedBufferHeapClass
	_GTMTLReplaySharedBufferHeapClassOnce sync.Once
)

func getGTMTLReplaySharedBufferHeapClass() GTMTLReplaySharedBufferHeapClass {
	_GTMTLReplaySharedBufferHeapClassOnce.Do(func() {
		_GTMTLReplaySharedBufferHeapClass = GTMTLReplaySharedBufferHeapClass{class: objc.GetClass("GTMTLReplaySharedBufferHeap")}
	})
	return _GTMTLReplaySharedBufferHeapClass
}

// GetGTMTLReplaySharedBufferHeapClass returns the class object for GTMTLReplaySharedBufferHeap.
func GetGTMTLReplaySharedBufferHeapClass() GTMTLReplaySharedBufferHeapClass {
	return getGTMTLReplaySharedBufferHeapClass()
}

type GTMTLReplaySharedBufferHeapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplaySharedBufferHeapClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplaySharedBufferHeapClass) Alloc() GTMTLReplaySharedBufferHeap {
	rv := objc.SendIfResponds[GTMTLReplaySharedBufferHeap](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplaySharedBufferHeap.Buffer]
//   - [GTMTLReplaySharedBufferHeap.InitWithBufferResourcePool]
type GTMTLReplaySharedBufferHeap struct {
	objectivec.Object
}

// GTMTLReplaySharedBufferHeapFromID constructs a [GTMTLReplaySharedBufferHeap] from an objc.ID.
func GTMTLReplaySharedBufferHeapFromID(id objc.ID) GTMTLReplaySharedBufferHeap {
	return GTMTLReplaySharedBufferHeap{objectivec.Object{ID: id}}
}

// Ensure GTMTLReplaySharedBufferHeap implements IGTMTLReplaySharedBufferHeap.
var _ IGTMTLReplaySharedBufferHeap = GTMTLReplaySharedBufferHeap{}

// An interface definition for the [GTMTLReplaySharedBufferHeap] class.
//
// # Methods
//
//   - [IGTMTLReplaySharedBufferHeap.Buffer]
//   - [IGTMTLReplaySharedBufferHeap.InitWithBufferResourcePool]
type IGTMTLReplaySharedBufferHeap interface {
	objectivec.IObject

	// Topic: Methods

	Buffer() objectivec.IObject
	InitWithBufferResourcePool(buffer objectivec.IObject, pool objectivec.IObject) GTMTLReplaySharedBufferHeap
}

// Init initializes the instance.
func (g GTMTLReplaySharedBufferHeap) Init() GTMTLReplaySharedBufferHeap {
	rv := objc.SendIfResponds[GTMTLReplaySharedBufferHeap](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplaySharedBufferHeap) Autorelease() GTMTLReplaySharedBufferHeap {
	rv := objc.SendIfResponds[GTMTLReplaySharedBufferHeap](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplaySharedBufferHeap creates a new GTMTLReplaySharedBufferHeap instance.
func NewGTMTLReplaySharedBufferHeap() GTMTLReplaySharedBufferHeap {
	class := getGTMTLReplaySharedBufferHeapClass()
	rv := objc.SendIfResponds[GTMTLReplaySharedBufferHeap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplaySharedBufferHeapWithBufferResourcePool(buffer objectivec.IObject, pool objectivec.IObject) GTMTLReplaySharedBufferHeap {
	instance := getGTMTLReplaySharedBufferHeapClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBuffer:resourcePool:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplaySharedBufferHeap{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBuffer:resourcePool:"), buffer, pool)
	return GTMTLReplaySharedBufferHeapFromID(rv)
}

func (g GTMTLReplaySharedBufferHeap) Buffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("buffer"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLReplaySharedBufferHeap) InitWithBufferResourcePool(buffer objectivec.IObject, pool objectivec.IObject) GTMTLReplaySharedBufferHeap {
	rv := objc.SendIfResponds[GTMTLReplaySharedBufferHeap](g.ID, objc.Sel("initWithBuffer:resourcePool:"), buffer, pool)
	return rv
}
