// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTContinuationReplayer] class.
var (
	_GTContinuationReplayerClass     GTContinuationReplayerClass
	_GTContinuationReplayerClassOnce sync.Once
)

func getGTContinuationReplayerClass() GTContinuationReplayerClass {
	_GTContinuationReplayerClassOnce.Do(func() {
		_GTContinuationReplayerClass = GTContinuationReplayerClass{class: objc.GetClass("GTContinuation_replayer")}
	})
	return _GTContinuationReplayerClass
}

// GetGTContinuationReplayerClass returns the class object for GTContinuation_replayer.
func GetGTContinuationReplayerClass() GTContinuationReplayerClass {
	return getGTContinuationReplayerClass()
}

type GTContinuationReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTContinuationReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTContinuationReplayerClass) Alloc() GTContinuationReplayer {
	rv := objc.SendIfResponds[GTContinuationReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTContinuationReplayer.Dealloc]
//   - [GTContinuationReplayer.Dispatch]
//   - [GTContinuationReplayer.InitWithQueueBlock]
type GTContinuationReplayer struct {
	objectivec.Object
}

// GTContinuationReplayerFromID constructs a [GTContinuationReplayer] from an objc.ID.
func GTContinuationReplayerFromID(id objc.ID) GTContinuationReplayer {
	return GTContinuationReplayer{objectivec.Object{ID: id}}
}

// GTContinuation_replayerFromID is an alias for [GTContinuationReplayerFromID] for cross-framework compatibility.
func GTContinuation_replayerFromID(id objc.ID) GTContinuationReplayer {
	return GTContinuationReplayerFromID(id)
}

// Ensure GTContinuationReplayer implements IGTContinuationReplayer.
var _ IGTContinuationReplayer = GTContinuationReplayer{}

// An interface definition for the [GTContinuationReplayer] class.
//
// # Methods
//
//   - [IGTContinuationReplayer.Dealloc]
//   - [IGTContinuationReplayer.Dispatch]
//   - [IGTContinuationReplayer.InitWithQueueBlock]
type IGTContinuationReplayer interface {
	objectivec.IObject

	// Topic: Methods

	Dealloc()
	Dispatch()
	InitWithQueueBlock(queue objectivec.IObject, block unsafe.Pointer) GTContinuationReplayer
}

// Init initializes the instance.
func (g GTContinuationReplayer) Init() GTContinuationReplayer {
	rv := objc.SendIfResponds[GTContinuationReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTContinuationReplayer) Autorelease() GTContinuationReplayer {
	rv := objc.SendIfResponds[GTContinuationReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTContinuationReplayer creates a new GTContinuationReplayer instance.
func NewGTContinuationReplayer() GTContinuationReplayer {
	class := getGTContinuationReplayerClass()
	rv := objc.SendIfResponds[GTContinuationReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTContinuation_replayerWithQueueBlock(queue objectivec.IObject, block unsafe.Pointer) GTContinuationReplayer {
	instance := getGTContinuationReplayerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithQueue:block:"), queue, block)
	return GTContinuationReplayerFromID(rv)
}

func (g GTContinuationReplayer) Dealloc() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dealloc"))
}
func (g GTContinuationReplayer) Dispatch() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dispatch"))
}
func (g GTContinuationReplayer) InitWithQueueBlock(queue objectivec.IObject, block unsafe.Pointer) GTContinuationReplayer {
	rv := objc.SendIfResponds[GTContinuationReplayer](g.ID, objc.Sel("initWithQueue:block:"), queue, block)
	return rv
}
