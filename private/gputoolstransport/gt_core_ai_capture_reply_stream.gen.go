// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCoreAICaptureReplyStream] class.
var (
	_GTCoreAICaptureReplyStreamClass     GTCoreAICaptureReplyStreamClass
	_GTCoreAICaptureReplyStreamClassOnce sync.Once
)

func getGTCoreAICaptureReplyStreamClass() GTCoreAICaptureReplyStreamClass {
	_GTCoreAICaptureReplyStreamClassOnce.Do(func() {
		_GTCoreAICaptureReplyStreamClass = GTCoreAICaptureReplyStreamClass{class: objc.GetClass("GTCoreAICaptureReplyStream")}
	})
	return _GTCoreAICaptureReplyStreamClass
}

// GetGTCoreAICaptureReplyStreamClass returns the class object for GTCoreAICaptureReplyStream.
func GetGTCoreAICaptureReplyStreamClass() GTCoreAICaptureReplyStreamClass {
	return getGTCoreAICaptureReplyStreamClass()
}

type GTCoreAICaptureReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCoreAICaptureReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCoreAICaptureReplyStreamClass) Alloc() GTCoreAICaptureReplyStream {
	rv := objc.SendIfResponds[GTCoreAICaptureReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCoreAICaptureReplyStream.NotifyError_ReplyConnection]
//   - [GTCoreAICaptureReplyStream.NotifyInference_ReplyConnection]
//   - [GTCoreAICaptureReplyStream.InitWithObserver]
type GTCoreAICaptureReplyStream struct {
	objectivec.Object
}

// GTCoreAICaptureReplyStreamFromID constructs a [GTCoreAICaptureReplyStream] from an objc.ID.
func GTCoreAICaptureReplyStreamFromID(id objc.ID) GTCoreAICaptureReplyStream {
	return GTCoreAICaptureReplyStream{objectivec.Object{ID: id}}
}

// NOTE: GTCoreAICaptureReplyStream embeds objectivec.Object because the parent type is
// unavailable, but IGTCoreAICaptureReplyStream embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTCoreAICaptureReplyStream] class.
//
// # Methods
//
//   - [IGTCoreAICaptureReplyStream.NotifyError_ReplyConnection]
//   - [IGTCoreAICaptureReplyStream.NotifyInference_ReplyConnection]
//   - [IGTCoreAICaptureReplyStream.InitWithObserver]
type IGTCoreAICaptureReplyStream interface {
	IGTXPCDispatcher

	// Topic: Methods

	NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject)
	NotifyInference_ReplyConnection(inference_ objectivec.IObject, connection objectivec.IObject)
	InitWithObserver(observer objectivec.IObject) GTCoreAICaptureReplyStream
}

// Init initializes the instance.
func (g GTCoreAICaptureReplyStream) Init() GTCoreAICaptureReplyStream {
	rv := objc.SendIfResponds[GTCoreAICaptureReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCoreAICaptureReplyStream) Autorelease() GTCoreAICaptureReplyStream {
	rv := objc.SendIfResponds[GTCoreAICaptureReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCoreAICaptureReplyStream creates a new GTCoreAICaptureReplyStream instance.
func NewGTCoreAICaptureReplyStream() GTCoreAICaptureReplyStream {
	class := getGTCoreAICaptureReplyStreamClass()
	rv := objc.SendIfResponds[GTCoreAICaptureReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCoreAICaptureReplyStreamWithObserver(observer objectivec.IObject) GTCoreAICaptureReplyStream {
	instance := getGTCoreAICaptureReplyStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCoreAICaptureReplyStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObserver:"), observer)
	return GTCoreAICaptureReplyStreamFromID(rv)
}

func (g GTCoreAICaptureReplyStream) NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyError_:replyConnection:"), error_, connection)
}
func (g GTCoreAICaptureReplyStream) NotifyInference_ReplyConnection(inference_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyInference_:replyConnection:"), inference_, connection)
}
func (g GTCoreAICaptureReplyStream) InitWithObserver(observer objectivec.IObject) GTCoreAICaptureReplyStream {
	rv := objc.SendIfResponds[GTCoreAICaptureReplyStream](g.ID, objc.Sel("initWithObserver:"), observer)
	return rv
}
