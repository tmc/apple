// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLReplayErrorReplyStream] class.
var (
	_GTMTLReplayErrorReplyStreamClass     GTMTLReplayErrorReplyStreamClass
	_GTMTLReplayErrorReplyStreamClassOnce sync.Once
)

func getGTMTLReplayErrorReplyStreamClass() GTMTLReplayErrorReplyStreamClass {
	_GTMTLReplayErrorReplyStreamClassOnce.Do(func() {
		_GTMTLReplayErrorReplyStreamClass = GTMTLReplayErrorReplyStreamClass{class: objc.GetClass("GTMTLReplayErrorReplyStream")}
	})
	return _GTMTLReplayErrorReplyStreamClass
}

// GetGTMTLReplayErrorReplyStreamClass returns the class object for GTMTLReplayErrorReplyStream.
func GetGTMTLReplayErrorReplyStreamClass() GTMTLReplayErrorReplyStreamClass {
	return getGTMTLReplayErrorReplyStreamClass()
}

type GTMTLReplayErrorReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLReplayErrorReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLReplayErrorReplyStreamClass) Alloc() GTMTLReplayErrorReplyStream {
	rv := objc.SendIfResponds[GTMTLReplayErrorReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLReplayErrorReplyStream.NotifyError_ReplyConnection]
//   - [GTMTLReplayErrorReplyStream.InitWithObserver]
type GTMTLReplayErrorReplyStream struct {
	objectivec.Object
}

// GTMTLReplayErrorReplyStreamFromID constructs a [GTMTLReplayErrorReplyStream] from an objc.ID.
func GTMTLReplayErrorReplyStreamFromID(id objc.ID) GTMTLReplayErrorReplyStream {
	return GTMTLReplayErrorReplyStream{objectivec.Object{ID: id}}
}

// NOTE: GTMTLReplayErrorReplyStream embeds objectivec.Object because the parent type is
// unavailable, but IGTMTLReplayErrorReplyStream embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTMTLReplayErrorReplyStream] class.
//
// # Methods
//
//   - [IGTMTLReplayErrorReplyStream.NotifyError_ReplyConnection]
//   - [IGTMTLReplayErrorReplyStream.InitWithObserver]
type IGTMTLReplayErrorReplyStream interface {
	IGTXPCDispatcher

	// Topic: Methods

	NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject)
	InitWithObserver(observer objectivec.IObject) GTMTLReplayErrorReplyStream
}

// Init initializes the instance.
func (g GTMTLReplayErrorReplyStream) Init() GTMTLReplayErrorReplyStream {
	rv := objc.SendIfResponds[GTMTLReplayErrorReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLReplayErrorReplyStream) Autorelease() GTMTLReplayErrorReplyStream {
	rv := objc.SendIfResponds[GTMTLReplayErrorReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLReplayErrorReplyStream creates a new GTMTLReplayErrorReplyStream instance.
func NewGTMTLReplayErrorReplyStream() GTMTLReplayErrorReplyStream {
	class := getGTMTLReplayErrorReplyStreamClass()
	rv := objc.SendIfResponds[GTMTLReplayErrorReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLReplayErrorReplyStreamWithObserver(observer objectivec.IObject) GTMTLReplayErrorReplyStream {
	instance := getGTMTLReplayErrorReplyStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLReplayErrorReplyStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObserver:"), observer)
	return GTMTLReplayErrorReplyStreamFromID(rv)
}

func (g GTMTLReplayErrorReplyStream) NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyError_:replyConnection:"), error_, connection)
}
func (g GTMTLReplayErrorReplyStream) InitWithObserver(observer objectivec.IObject) GTMTLReplayErrorReplyStream {
	rv := objc.SendIfResponds[GTMTLReplayErrorReplyStream](g.ID, objc.Sel("initWithObserver:"), observer)
	return rv
}
