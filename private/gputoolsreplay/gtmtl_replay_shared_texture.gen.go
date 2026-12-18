// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplaySharedTexture] class.
var (
	_GTMTLReplaySharedTextureClass     GTMTLReplaySharedTextureClass
	_GTMTLReplaySharedTextureClassOnce sync.Once
)

func getGTMTLReplaySharedTextureClass() GTMTLReplaySharedTextureClass {
	_GTMTLReplaySharedTextureClassOnce.Do(func() {
		_GTMTLReplaySharedTextureClass = GTMTLReplaySharedTextureClass{class: objc.GetClass("GTMTLReplaySharedTexture")}
	})
	return _GTMTLReplaySharedTextureClass
}

// GetGTMTLReplaySharedTextureClass returns the class object for GTMTLReplaySharedTexture.
func GetGTMTLReplaySharedTextureClass() GTMTLReplaySharedTextureClass {
	return getGTMTLReplaySharedTextureClass()
}

type GTMTLReplaySharedTextureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplaySharedTextureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplaySharedTextureClass) Alloc() GTMTLReplaySharedTexture {
	rv := objc.SendIfResponds[GTMTLReplaySharedTexture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplaySharedTexture.InitWithAllocatedSizeResourcePool]
type GTMTLReplaySharedTexture struct {
	objectivec.Object
}

// GTMTLReplaySharedTextureFromID constructs a [GTMTLReplaySharedTexture] from an objc.ID.
func GTMTLReplaySharedTextureFromID(id objc.ID) GTMTLReplaySharedTexture {
	return GTMTLReplaySharedTexture{objectivec.Object{ID: id}}
}

// Ensure GTMTLReplaySharedTexture implements IGTMTLReplaySharedTexture.
var _ IGTMTLReplaySharedTexture = GTMTLReplaySharedTexture{}

// An interface definition for the [GTMTLReplaySharedTexture] class.
//
// # Methods
//
//   - [IGTMTLReplaySharedTexture.InitWithAllocatedSizeResourcePool]
type IGTMTLReplaySharedTexture interface {
	objectivec.IObject

	// Topic: Methods

	InitWithAllocatedSizeResourcePool(size uint64, pool objectivec.IObject) GTMTLReplaySharedTexture
}

// Init initializes the instance.
func (g GTMTLReplaySharedTexture) Init() GTMTLReplaySharedTexture {
	rv := objc.SendIfResponds[GTMTLReplaySharedTexture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplaySharedTexture) Autorelease() GTMTLReplaySharedTexture {
	rv := objc.SendIfResponds[GTMTLReplaySharedTexture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplaySharedTexture creates a new GTMTLReplaySharedTexture instance.
func NewGTMTLReplaySharedTexture() GTMTLReplaySharedTexture {
	class := getGTMTLReplaySharedTextureClass()
	rv := objc.SendIfResponds[GTMTLReplaySharedTexture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplaySharedTextureWithAllocatedSizeResourcePool(size uint64, pool objectivec.IObject) GTMTLReplaySharedTexture {
	instance := getGTMTLReplaySharedTextureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAllocatedSize:resourcePool:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplaySharedTexture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAllocatedSize:resourcePool:"), size, pool)
	return GTMTLReplaySharedTextureFromID(rv)
}

func (g GTMTLReplaySharedTexture) InitWithAllocatedSizeResourcePool(size uint64, pool objectivec.IObject) GTMTLReplaySharedTexture {
	rv := objc.SendIfResponds[GTMTLReplaySharedTexture](g.ID, objc.Sel("initWithAllocatedSize:resourcePool:"), size, pool)
	return rv
}
