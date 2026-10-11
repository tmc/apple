// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTErrorReplayer] class.
var (
	_GTErrorReplayerClass     GTErrorReplayerClass
	_GTErrorReplayerClassOnce sync.Once
)

func getGTErrorReplayerClass() GTErrorReplayerClass {
	_GTErrorReplayerClassOnce.Do(func() {
		_GTErrorReplayerClass = GTErrorReplayerClass{class: objc.GetClass("GTError_replayer")}
	})
	return _GTErrorReplayerClass
}

// GetGTErrorReplayerClass returns the class object for GTError_replayer.
func GetGTErrorReplayerClass() GTErrorReplayerClass {
	return getGTErrorReplayerClass()
}

type GTErrorReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTErrorReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTErrorReplayerClass) Alloc() GTErrorReplayer {
	rv := objc.SendIfResponds[GTErrorReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTErrorReplayer.Dy_errorSignature]
type GTErrorReplayer struct {
	foundation.NSError
}

// GTErrorReplayerFromID constructs a [GTErrorReplayer] from an objc.ID.
func GTErrorReplayerFromID(id objc.ID) GTErrorReplayer {
	return GTErrorReplayer{NSError: foundation.NSErrorFromID(id)}
}

// GTError_replayerFromID is an alias for [GTErrorReplayerFromID] for cross-framework compatibility.
func GTError_replayerFromID(id objc.ID) GTErrorReplayer { return GTErrorReplayerFromID(id) }

// Ensure GTErrorReplayer implements IGTErrorReplayer.
var _ IGTErrorReplayer = GTErrorReplayer{}

// An interface definition for the [GTErrorReplayer] class.
//
// # Methods
//
//   - [IGTErrorReplayer.Dy_errorSignature]
type IGTErrorReplayer interface {
	foundation.INSError

	// Topic: Methods

	Dy_errorSignature() objectivec.IObject
}

// Init initializes the instance.
func (g GTErrorReplayer) Init() GTErrorReplayer {
	rv := objc.SendIfResponds[GTErrorReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTErrorReplayer) Autorelease() GTErrorReplayer {
	rv := objc.SendIfResponds[GTErrorReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTErrorReplayer creates a new GTErrorReplayer instance.
func NewGTErrorReplayer() GTErrorReplayer {
	class := getGTErrorReplayerClass()
	rv := objc.SendIfResponds[GTErrorReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTErrorReplayer) Dy_errorSignature() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dy_errorSignature"))
	return objectivec.Object{ID: rv}
}
