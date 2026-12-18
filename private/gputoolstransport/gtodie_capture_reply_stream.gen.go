// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTODIECaptureReplyStream] class.
var (
	_GTODIECaptureReplyStreamClass     GTODIECaptureReplyStreamClass
	_GTODIECaptureReplyStreamClassOnce sync.Once
)

func getGTODIECaptureReplyStreamClass() GTODIECaptureReplyStreamClass {
	_GTODIECaptureReplyStreamClassOnce.Do(func() {
		_GTODIECaptureReplyStreamClass = GTODIECaptureReplyStreamClass{class: objc.GetClass("GTODIECaptureReplyStream")}
	})
	return _GTODIECaptureReplyStreamClass
}

// GetGTODIECaptureReplyStreamClass returns the class object for GTODIECaptureReplyStream.
func GetGTODIECaptureReplyStreamClass() GTODIECaptureReplyStreamClass {
	return getGTODIECaptureReplyStreamClass()
}

type GTODIECaptureReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTODIECaptureReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTODIECaptureReplyStreamClass) Alloc() GTODIECaptureReplyStream {
	rv := objc.SendIfResponds[GTODIECaptureReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTODIECaptureReplyStream.NotifyError_ReplyConnection]
//   - [GTODIECaptureReplyStream.NotifyInference_ReplyConnection]
//   - [GTODIECaptureReplyStream.InitWithObserver]
type GTODIECaptureReplyStream struct {
	objectivec.Object
}

// GTODIECaptureReplyStreamFromID constructs a [GTODIECaptureReplyStream] from an objc.ID.
func GTODIECaptureReplyStreamFromID(id objc.ID) GTODIECaptureReplyStream {
	return GTODIECaptureReplyStream{objectivec.Object{ID: id}}
}

// NOTE: GTODIECaptureReplyStream embeds objectivec.Object because the parent type is
// unavailable, but IGTODIECaptureReplyStream embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTODIECaptureReplyStream] class.
//
// # Methods
//
//   - [IGTODIECaptureReplyStream.NotifyError_ReplyConnection]
//   - [IGTODIECaptureReplyStream.NotifyInference_ReplyConnection]
//   - [IGTODIECaptureReplyStream.InitWithObserver]
type IGTODIECaptureReplyStream interface {
	IGTXPCDispatcher

	// Topic: Methods

	NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject)
	NotifyInference_ReplyConnection(inference_ objectivec.IObject, connection objectivec.IObject)
	InitWithObserver(observer objectivec.IObject) GTODIECaptureReplyStream
}

// Init initializes the instance.
func (g GTODIECaptureReplyStream) Init() GTODIECaptureReplyStream {
	rv := objc.SendIfResponds[GTODIECaptureReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTODIECaptureReplyStream) Autorelease() GTODIECaptureReplyStream {
	rv := objc.SendIfResponds[GTODIECaptureReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTODIECaptureReplyStream creates a new GTODIECaptureReplyStream instance.
func NewGTODIECaptureReplyStream() GTODIECaptureReplyStream {
	class := getGTODIECaptureReplyStreamClass()
	rv := objc.SendIfResponds[GTODIECaptureReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTODIECaptureReplyStreamWithObserver(observer objectivec.IObject) GTODIECaptureReplyStream {
	instance := getGTODIECaptureReplyStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTODIECaptureReplyStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObserver:"), observer)
	return GTODIECaptureReplyStreamFromID(rv)
}

func (g GTODIECaptureReplyStream) NotifyError_ReplyConnection(error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyError_:replyConnection:"), error_, connection)
}
func (g GTODIECaptureReplyStream) NotifyInference_ReplyConnection(inference_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyInference_:replyConnection:"), inference_, connection)
}
func (g GTODIECaptureReplyStream) InitWithObserver(observer objectivec.IObject) GTODIECaptureReplyStream {
	rv := objc.SendIfResponds[GTODIECaptureReplyStream](g.ID, objc.Sel("initWithObserver:"), observer)
	return rv
}
