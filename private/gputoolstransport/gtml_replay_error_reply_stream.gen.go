// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayErrorReplyStream] class.
var (
	_GTMLReplayErrorReplyStreamClass     GTMLReplayErrorReplyStreamClass
	_GTMLReplayErrorReplyStreamClassOnce sync.Once
)

func getGTMLReplayErrorReplyStreamClass() GTMLReplayErrorReplyStreamClass {
	_GTMLReplayErrorReplyStreamClassOnce.Do(func() {
		_GTMLReplayErrorReplyStreamClass = GTMLReplayErrorReplyStreamClass{class: objc.GetClass("GTMLReplayErrorReplyStream")}
	})
	return _GTMLReplayErrorReplyStreamClass
}

// GetGTMLReplayErrorReplyStreamClass returns the class object for GTMLReplayErrorReplyStream.
func GetGTMLReplayErrorReplyStreamClass() GTMLReplayErrorReplyStreamClass {
	return getGTMLReplayErrorReplyStreamClass()
}

type GTMLReplayErrorReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayErrorReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayErrorReplyStreamClass) Alloc() GTMLReplayErrorReplyStream {
	rv := objc.SendIfResponds[GTMLReplayErrorReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayErrorReplyStream.NotifyError_ReplyConnection]
//   - [GTMLReplayErrorReplyStream.InitWithObserver]
type GTMLReplayErrorReplyStream struct {
	objectivec.Object
}

// GTMLReplayErrorReplyStreamFromID constructs a [GTMLReplayErrorReplyStream] from an objc.ID.
func GTMLReplayErrorReplyStreamFromID(id objc.ID) GTMLReplayErrorReplyStream {
	return GTMLReplayErrorReplyStream{objectivec.Object{ID: id}}
}

// NOTE: GTMLReplayErrorReplyStream embeds objectivec.Object because the parent type is
// unavailable, but IGTMLReplayErrorReplyStream embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTMLReplayErrorReplyStream] class.
//
// # Methods
//
//   - [IGTMLReplayErrorReplyStream.NotifyError_ReplyConnection]
//   - [IGTMLReplayErrorReplyStream.InitWithObserver]
type IGTMLReplayErrorReplyStream interface {
	IGTXPCDispatcher

	// Topic: Methods

	NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject)
	InitWithObserver(observer objectivec.IObject) GTMLReplayErrorReplyStream
}

// Init initializes the instance.
func (g GTMLReplayErrorReplyStream) Init() GTMLReplayErrorReplyStream {
	rv := objc.SendIfResponds[GTMLReplayErrorReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayErrorReplyStream) Autorelease() GTMLReplayErrorReplyStream {
	rv := objc.SendIfResponds[GTMLReplayErrorReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayErrorReplyStream creates a new GTMLReplayErrorReplyStream instance.
func NewGTMLReplayErrorReplyStream() GTMLReplayErrorReplyStream {
	class := getGTMLReplayErrorReplyStreamClass()
	rv := objc.SendIfResponds[GTMLReplayErrorReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayErrorReplyStreamWithObserver(observer objectivec.IObject) GTMLReplayErrorReplyStream {
	instance := getGTMLReplayErrorReplyStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayErrorReplyStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObserver:"), observer)
	return GTMLReplayErrorReplyStreamFromID(rv)
}

func (g GTMLReplayErrorReplyStream) NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyError_:replyConnection:"), error_, connection)
}
func (g GTMLReplayErrorReplyStream) InitWithObserver(observer objectivec.IObject) GTMLReplayErrorReplyStream {
	rv := objc.SendIfResponds[GTMLReplayErrorReplyStream](g.ID, objc.Sel("initWithObserver:"), observer)
	return rv
}
