// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayActivityRestoreCommandBuffer] class.
var (
	_GTMTLReplayActivityRestoreCommandBufferClass     GTMTLReplayActivityRestoreCommandBufferClass
	_GTMTLReplayActivityRestoreCommandBufferClassOnce sync.Once
)

func getGTMTLReplayActivityRestoreCommandBufferClass() GTMTLReplayActivityRestoreCommandBufferClass {
	_GTMTLReplayActivityRestoreCommandBufferClassOnce.Do(func() {
		_GTMTLReplayActivityRestoreCommandBufferClass = GTMTLReplayActivityRestoreCommandBufferClass{class: objc.GetClass("GTMTLReplayActivityRestoreCommandBuffer")}
	})
	return _GTMTLReplayActivityRestoreCommandBufferClass
}

// GetGTMTLReplayActivityRestoreCommandBufferClass returns the class object for GTMTLReplayActivityRestoreCommandBuffer.
func GetGTMTLReplayActivityRestoreCommandBufferClass() GTMTLReplayActivityRestoreCommandBufferClass {
	return getGTMTLReplayActivityRestoreCommandBufferClass()
}

type GTMTLReplayActivityRestoreCommandBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayActivityRestoreCommandBufferClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayActivityRestoreCommandBufferClass) Alloc() GTMTLReplayActivityRestoreCommandBuffer {
	rv := objc.SendIfResponds[GTMTLReplayActivityRestoreCommandBuffer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayActivityRestoreCommandBuffer.InitWithIndex]
type GTMTLReplayActivityRestoreCommandBuffer struct {
	GTMTLReplayActivity
}

// GTMTLReplayActivityRestoreCommandBufferFromID constructs a [GTMTLReplayActivityRestoreCommandBuffer] from an objc.ID.
func GTMTLReplayActivityRestoreCommandBufferFromID(id objc.ID) GTMTLReplayActivityRestoreCommandBuffer {
	return GTMTLReplayActivityRestoreCommandBuffer{GTMTLReplayActivity: GTMTLReplayActivityFromID(id)}
}

// Ensure GTMTLReplayActivityRestoreCommandBuffer implements IGTMTLReplayActivityRestoreCommandBuffer.
var _ IGTMTLReplayActivityRestoreCommandBuffer = GTMTLReplayActivityRestoreCommandBuffer{}

// An interface definition for the [GTMTLReplayActivityRestoreCommandBuffer] class.
//
// # Methods
//
//   - [IGTMTLReplayActivityRestoreCommandBuffer.InitWithIndex]
type IGTMTLReplayActivityRestoreCommandBuffer interface {
	IGTMTLReplayActivity

	// Topic: Methods

	InitWithIndex(index uint32) GTMTLReplayActivityRestoreCommandBuffer
}

// Init initializes the instance.
func (g GTMTLReplayActivityRestoreCommandBuffer) Init() GTMTLReplayActivityRestoreCommandBuffer {
	rv := objc.SendIfResponds[GTMTLReplayActivityRestoreCommandBuffer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayActivityRestoreCommandBuffer) Autorelease() GTMTLReplayActivityRestoreCommandBuffer {
	rv := objc.SendIfResponds[GTMTLReplayActivityRestoreCommandBuffer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayActivityRestoreCommandBuffer creates a new GTMTLReplayActivityRestoreCommandBuffer instance.
func NewGTMTLReplayActivityRestoreCommandBuffer() GTMTLReplayActivityRestoreCommandBuffer {
	class := getGTMTLReplayActivityRestoreCommandBufferClass()
	rv := objc.SendIfResponds[GTMTLReplayActivityRestoreCommandBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayActivityRestoreCommandBufferWithIndex(index uint32) GTMTLReplayActivityRestoreCommandBuffer {
	instance := getGTMTLReplayActivityRestoreCommandBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIndex:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityRestoreCommandBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIndex:"), index)
	return GTMTLReplayActivityRestoreCommandBufferFromID(rv)
}

func NewGTMTLReplayActivityRestoreCommandBufferWithType(type_ objectivec.IObject) GTMTLReplayActivityRestoreCommandBuffer {
	instance := getGTMTLReplayActivityRestoreCommandBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayActivityRestoreCommandBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:"), type_)
	return GTMTLReplayActivityRestoreCommandBufferFromID(rv)
}

func (g GTMTLReplayActivityRestoreCommandBuffer) InitWithIndex(index uint32) GTMTLReplayActivityRestoreCommandBuffer {
	rv := objc.SendIfResponds[GTMTLReplayActivityRestoreCommandBuffer](g.ID, objc.Sel("initWithIndex:"), index)
	return rv
}
