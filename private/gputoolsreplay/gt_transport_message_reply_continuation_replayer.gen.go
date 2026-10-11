// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTransportMessageReplyContinuationReplayer] class.
var (
	_GTTransportMessageReplyContinuationReplayerClass     GTTransportMessageReplyContinuationReplayerClass
	_GTTransportMessageReplyContinuationReplayerClassOnce sync.Once
)

func getGTTransportMessageReplyContinuationReplayerClass() GTTransportMessageReplyContinuationReplayerClass {
	_GTTransportMessageReplyContinuationReplayerClassOnce.Do(func() {
		_GTTransportMessageReplyContinuationReplayerClass = GTTransportMessageReplyContinuationReplayerClass{class: objc.GetClass("GTTransportMessageReplyContinuation_replayer")}
	})
	return _GTTransportMessageReplyContinuationReplayerClass
}

// GetGTTransportMessageReplyContinuationReplayerClass returns the class object for GTTransportMessageReplyContinuation_replayer.
func GetGTTransportMessageReplyContinuationReplayerClass() GTTransportMessageReplyContinuationReplayerClass {
	return getGTTransportMessageReplyContinuationReplayerClass()
}

type GTTransportMessageReplyContinuationReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTransportMessageReplyContinuationReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTransportMessageReplyContinuationReplayerClass) Alloc() GTTransportMessageReplyContinuationReplayer {
	rv := objc.SendIfResponds[GTTransportMessageReplyContinuationReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTransportMessageReplyContinuationReplayer.DispatchError]
type GTTransportMessageReplyContinuationReplayer struct {
	GTContinuationReplayer
}

// GTTransportMessageReplyContinuationReplayerFromID constructs a [GTTransportMessageReplyContinuationReplayer] from an objc.ID.
func GTTransportMessageReplyContinuationReplayerFromID(id objc.ID) GTTransportMessageReplyContinuationReplayer {
	return GTTransportMessageReplyContinuationReplayer{GTContinuationReplayer: GTContinuationReplayerFromID(id)}
}

// GTTransportMessageReplyContinuation_replayerFromID is an alias for [GTTransportMessageReplyContinuationReplayerFromID] for cross-framework compatibility.
func GTTransportMessageReplyContinuation_replayerFromID(id objc.ID) GTTransportMessageReplyContinuationReplayer {
	return GTTransportMessageReplyContinuationReplayerFromID(id)
}

// Ensure GTTransportMessageReplyContinuationReplayer implements IGTTransportMessageReplyContinuationReplayer.
var _ IGTTransportMessageReplyContinuationReplayer = GTTransportMessageReplyContinuationReplayer{}

// An interface definition for the [GTTransportMessageReplyContinuationReplayer] class.
//
// # Methods
//
//   - [IGTTransportMessageReplyContinuationReplayer.DispatchError]
type IGTTransportMessageReplyContinuationReplayer interface {
	IGTContinuationReplayer

	// Topic: Methods

	DispatchError(error_ objectivec.IObject)
}

// Init initializes the instance.
func (g GTTransportMessageReplyContinuationReplayer) Init() GTTransportMessageReplyContinuationReplayer {
	rv := objc.SendIfResponds[GTTransportMessageReplyContinuationReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTransportMessageReplyContinuationReplayer) Autorelease() GTTransportMessageReplyContinuationReplayer {
	rv := objc.SendIfResponds[GTTransportMessageReplyContinuationReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTransportMessageReplyContinuationReplayer creates a new GTTransportMessageReplyContinuationReplayer instance.
func NewGTTransportMessageReplyContinuationReplayer() GTTransportMessageReplyContinuationReplayer {
	class := getGTTransportMessageReplyContinuationReplayerClass()
	rv := objc.SendIfResponds[GTTransportMessageReplyContinuationReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTransportMessageReplyContinuation_replayerWithQueueBlock(queue objectivec.IObject, block unsafe.Pointer) GTTransportMessageReplyContinuationReplayer {
	instance := getGTTransportMessageReplyContinuationReplayerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithQueue:block:"), queue, block)
	return GTTransportMessageReplyContinuationReplayerFromID(rv)
}

func (g GTTransportMessageReplyContinuationReplayer) DispatchError(error_ objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dispatchError:"), error_)
}
