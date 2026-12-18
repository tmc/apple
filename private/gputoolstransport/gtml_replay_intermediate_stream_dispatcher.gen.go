// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayIntermediateStreamDispatcher] class.
var (
	_GTMLReplayIntermediateStreamDispatcherClass     GTMLReplayIntermediateStreamDispatcherClass
	_GTMLReplayIntermediateStreamDispatcherClassOnce sync.Once
)

func getGTMLReplayIntermediateStreamDispatcherClass() GTMLReplayIntermediateStreamDispatcherClass {
	_GTMLReplayIntermediateStreamDispatcherClassOnce.Do(func() {
		_GTMLReplayIntermediateStreamDispatcherClass = GTMLReplayIntermediateStreamDispatcherClass{class: objc.GetClass("GTMLReplayIntermediateStreamDispatcher")}
	})
	return _GTMLReplayIntermediateStreamDispatcherClass
}

// GetGTMLReplayIntermediateStreamDispatcherClass returns the class object for GTMLReplayIntermediateStreamDispatcher.
func GetGTMLReplayIntermediateStreamDispatcherClass() GTMLReplayIntermediateStreamDispatcherClass {
	return getGTMLReplayIntermediateStreamDispatcherClass()
}

type GTMLReplayIntermediateStreamDispatcherClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayIntermediateStreamDispatcherClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayIntermediateStreamDispatcherClass) Alloc() GTMLReplayIntermediateStreamDispatcher {
	rv := objc.SendIfResponds[GTMLReplayIntermediateStreamDispatcher](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayIntermediateStreamDispatcher.DispatchMessageReplyConnection]
//   - [GTMLReplayIntermediateStreamDispatcher.DispatcherId]
//   - [GTMLReplayIntermediateStreamDispatcher.SetDispatcherId]
//   - [GTMLReplayIntermediateStreamDispatcher.WaitForRepliesError]
//   - [GTMLReplayIntermediateStreamDispatcher.InitWithHandler]
type GTMLReplayIntermediateStreamDispatcher struct {
	objectivec.Object
}

// GTMLReplayIntermediateStreamDispatcherFromID constructs a [GTMLReplayIntermediateStreamDispatcher] from an objc.ID.
func GTMLReplayIntermediateStreamDispatcherFromID(id objc.ID) GTMLReplayIntermediateStreamDispatcher {
	return GTMLReplayIntermediateStreamDispatcher{objectivec.Object{ID: id}}
}

// Ensure GTMLReplayIntermediateStreamDispatcher implements IGTMLReplayIntermediateStreamDispatcher.
var _ IGTMLReplayIntermediateStreamDispatcher = GTMLReplayIntermediateStreamDispatcher{}

// An interface definition for the [GTMLReplayIntermediateStreamDispatcher] class.
//
// # Methods
//
//   - [IGTMLReplayIntermediateStreamDispatcher.DispatchMessageReplyConnection]
//   - [IGTMLReplayIntermediateStreamDispatcher.DispatcherId]
//   - [IGTMLReplayIntermediateStreamDispatcher.SetDispatcherId]
//   - [IGTMLReplayIntermediateStreamDispatcher.WaitForRepliesError]
//   - [IGTMLReplayIntermediateStreamDispatcher.InitWithHandler]
type IGTMLReplayIntermediateStreamDispatcher interface {
	objectivec.IObject

	// Topic: Methods

	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)
	DispatcherId() uint64
	SetDispatcherId(value uint64)
	WaitForRepliesError(replies int64) (bool, error)
	InitWithHandler(handler VoidHandler) GTMLReplayIntermediateStreamDispatcher
}

// Init initializes the instance.
func (g GTMLReplayIntermediateStreamDispatcher) Init() GTMLReplayIntermediateStreamDispatcher {
	rv := objc.SendIfResponds[GTMLReplayIntermediateStreamDispatcher](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayIntermediateStreamDispatcher) Autorelease() GTMLReplayIntermediateStreamDispatcher {
	rv := objc.SendIfResponds[GTMLReplayIntermediateStreamDispatcher](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayIntermediateStreamDispatcher creates a new GTMLReplayIntermediateStreamDispatcher instance.
func NewGTMLReplayIntermediateStreamDispatcher() GTMLReplayIntermediateStreamDispatcher {
	class := getGTMLReplayIntermediateStreamDispatcherClass()
	rv := objc.SendIfResponds[GTMLReplayIntermediateStreamDispatcher](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTMLReplayIntermediateStreamDispatcher) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (g GTMLReplayIntermediateStreamDispatcher) WaitForRepliesError(replies int64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("waitForReplies:error:"), replies, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("waitForReplies:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTMLReplayIntermediateStreamDispatcher) InitWithHandler(handler VoidHandler) GTMLReplayIntermediateStreamDispatcher {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	rv := objc.SendIfResponds[GTMLReplayIntermediateStreamDispatcher](g.ID, objc.Sel("initWithHandler:"), _block0)
	return rv
}

func (g GTMLReplayIntermediateStreamDispatcher) DispatcherId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("dispatcherId"))
	return rv
}
func (g GTMLReplayIntermediateStreamDispatcher) SetDispatcherId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatcherId:"), value)
}
