// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugServiceReplyStream] class.
var (
	_GTDebugServiceReplyStreamClass     GTDebugServiceReplyStreamClass
	_GTDebugServiceReplyStreamClassOnce sync.Once
)

func getGTDebugServiceReplyStreamClass() GTDebugServiceReplyStreamClass {
	_GTDebugServiceReplyStreamClassOnce.Do(func() {
		_GTDebugServiceReplyStreamClass = GTDebugServiceReplyStreamClass{class: objc.GetClass("GTDebugServiceReplyStream")}
	})
	return _GTDebugServiceReplyStreamClass
}

// GetGTDebugServiceReplyStreamClass returns the class object for GTDebugServiceReplyStream.
func GetGTDebugServiceReplyStreamClass() GTDebugServiceReplyStreamClass {
	return getGTDebugServiceReplyStreamClass()
}

type GTDebugServiceReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugServiceReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugServiceReplyStreamClass) Alloc() GTDebugServiceReplyStream {
	rv := objc.SendIfResponds[GTDebugServiceReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugServiceReplyStream.DidEmitWarning_ReplyConnection]
//   - [GTDebugServiceReplyStream.OperationDidComplete_ReplyConnection]
//   - [GTDebugServiceReplyStream.ProfileStateDidChange_message_ReplyConnection]
//   - [GTDebugServiceReplyStream.ReplayerStateDidChange_ReplyConnection]
//   - [GTDebugServiceReplyStream.SessionWillTerminate_ReplyConnection]
//   - [GTDebugServiceReplyStream.InitWithObserver]
type GTDebugServiceReplyStream struct {
	objectivec.Object
}

// GTDebugServiceReplyStreamFromID constructs a [GTDebugServiceReplyStream] from an objc.ID.
func GTDebugServiceReplyStreamFromID(id objc.ID) GTDebugServiceReplyStream {
	return GTDebugServiceReplyStream{objectivec.Object{ID: id}}
}

// NOTE: GTDebugServiceReplyStream embeds objectivec.Object because the parent type is
// unavailable, but IGTDebugServiceReplyStream embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTDebugServiceReplyStream] class.
//
// # Methods
//
//   - [IGTDebugServiceReplyStream.DidEmitWarning_ReplyConnection]
//   - [IGTDebugServiceReplyStream.OperationDidComplete_ReplyConnection]
//   - [IGTDebugServiceReplyStream.ProfileStateDidChange_message_ReplyConnection]
//   - [IGTDebugServiceReplyStream.ReplayerStateDidChange_ReplyConnection]
//   - [IGTDebugServiceReplyStream.SessionWillTerminate_ReplyConnection]
//   - [IGTDebugServiceReplyStream.InitWithObserver]
type IGTDebugServiceReplyStream interface {
	IGTXPCDispatcher

	// Topic: Methods

	DidEmitWarning_ReplyConnection(warning_ objectivec.IObject, connection objectivec.IObject)
	OperationDidComplete_ReplyConnection(complete_ objectivec.IObject, connection objectivec.IObject)
	ProfileStateDidChange_message_ReplyConnection(change_message_ objectivec.IObject, connection objectivec.IObject)
	ReplayerStateDidChange_ReplyConnection(change_ objectivec.IObject, connection objectivec.IObject)
	SessionWillTerminate_ReplyConnection(terminate_ objectivec.IObject, connection objectivec.IObject)
	InitWithObserver(observer objectivec.IObject) GTDebugServiceReplyStream
}

// Init initializes the instance.
func (g GTDebugServiceReplyStream) Init() GTDebugServiceReplyStream {
	rv := objc.SendIfResponds[GTDebugServiceReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugServiceReplyStream) Autorelease() GTDebugServiceReplyStream {
	rv := objc.SendIfResponds[GTDebugServiceReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugServiceReplyStream creates a new GTDebugServiceReplyStream instance.
func NewGTDebugServiceReplyStream() GTDebugServiceReplyStream {
	class := getGTDebugServiceReplyStreamClass()
	rv := objc.SendIfResponds[GTDebugServiceReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugServiceReplyStreamWithObserver(observer objectivec.IObject) GTDebugServiceReplyStream {
	instance := getGTDebugServiceReplyStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugServiceReplyStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObserver:"), observer)
	return GTDebugServiceReplyStreamFromID(rv)
}

func (g GTDebugServiceReplyStream) DidEmitWarning_ReplyConnection(warning_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("didEmitWarning_:replyConnection:"), warning_, connection)
}
func (g GTDebugServiceReplyStream) OperationDidComplete_ReplyConnection(complete_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("operationDidComplete_:replyConnection:"), complete_, connection)
}
func (g GTDebugServiceReplyStream) ProfileStateDidChange_message_ReplyConnection(change_message_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("profileStateDidChange_message_:replyConnection:"), change_message_, connection)
}
func (g GTDebugServiceReplyStream) ReplayerStateDidChange_ReplyConnection(change_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("replayerStateDidChange_:replyConnection:"), change_, connection)
}
func (g GTDebugServiceReplyStream) SessionWillTerminate_ReplyConnection(terminate_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sessionWillTerminate_:replyConnection:"), terminate_, connection)
}
func (g GTDebugServiceReplyStream) InitWithObserver(observer objectivec.IObject) GTDebugServiceReplyStream {
	rv := objc.SendIfResponds[GTDebugServiceReplyStream](g.ID, objc.Sel("initWithObserver:"), observer)
	return rv
}
