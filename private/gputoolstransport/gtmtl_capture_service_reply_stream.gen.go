// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLCaptureServiceReplyStream] class.
var (
	_GTMTLCaptureServiceReplyStreamClass     GTMTLCaptureServiceReplyStreamClass
	_GTMTLCaptureServiceReplyStreamClassOnce sync.Once
)

func getGTMTLCaptureServiceReplyStreamClass() GTMTLCaptureServiceReplyStreamClass {
	_GTMTLCaptureServiceReplyStreamClassOnce.Do(func() {
		_GTMTLCaptureServiceReplyStreamClass = GTMTLCaptureServiceReplyStreamClass{class: objc.GetClass("GTMTLCaptureServiceReplyStream")}
	})
	return _GTMTLCaptureServiceReplyStreamClass
}

// GetGTMTLCaptureServiceReplyStreamClass returns the class object for GTMTLCaptureServiceReplyStream.
func GetGTMTLCaptureServiceReplyStreamClass() GTMTLCaptureServiceReplyStreamClass {
	return getGTMTLCaptureServiceReplyStreamClass()
}

type GTMTLCaptureServiceReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLCaptureServiceReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLCaptureServiceReplyStreamClass) Alloc() GTMTLCaptureServiceReplyStream {
	rv := objc.SendIfResponds[GTMTLCaptureServiceReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLCaptureServiceReplyStream.NotifyCaptureObjectsChanged_ReplyConnection]
//   - [GTMTLCaptureServiceReplyStream.NotifyCaptureProgress_ReplyConnection]
//   - [GTMTLCaptureServiceReplyStream.NotifyCaptureRequest_ReplyConnection]
//   - [GTMTLCaptureServiceReplyStream.NotifyUnsupportedFenum_ReplyConnection]
//   - [GTMTLCaptureServiceReplyStream.InitWithObserver]
type GTMTLCaptureServiceReplyStream struct {
	objectivec.Object
}

// GTMTLCaptureServiceReplyStreamFromID constructs a [GTMTLCaptureServiceReplyStream] from an objc.ID.
func GTMTLCaptureServiceReplyStreamFromID(id objc.ID) GTMTLCaptureServiceReplyStream {
	return GTMTLCaptureServiceReplyStream{objectivec.Object{ID: id}}
}

// NOTE: GTMTLCaptureServiceReplyStream embeds objectivec.Object because the parent type is
// unavailable, but IGTMTLCaptureServiceReplyStream embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTMTLCaptureServiceReplyStream] class.
//
// # Methods
//
//   - [IGTMTLCaptureServiceReplyStream.NotifyCaptureObjectsChanged_ReplyConnection]
//   - [IGTMTLCaptureServiceReplyStream.NotifyCaptureProgress_ReplyConnection]
//   - [IGTMTLCaptureServiceReplyStream.NotifyCaptureRequest_ReplyConnection]
//   - [IGTMTLCaptureServiceReplyStream.NotifyUnsupportedFenum_ReplyConnection]
//   - [IGTMTLCaptureServiceReplyStream.InitWithObserver]
type IGTMTLCaptureServiceReplyStream interface {
	IGTXPCDispatcher

	// Topic: Methods

	NotifyCaptureObjectsChanged_ReplyConnection(changed_ objectivec.IObject, connection objectivec.IObject)
	NotifyCaptureProgress_ReplyConnection(progress_ objectivec.IObject, connection objectivec.IObject)
	NotifyCaptureRequest_ReplyConnection(request_ objectivec.IObject, connection objectivec.IObject)
	NotifyUnsupportedFenum_ReplyConnection(fenum_ objectivec.IObject, connection objectivec.IObject)
	InitWithObserver(observer objectivec.IObject) GTMTLCaptureServiceReplyStream
}

// Init initializes the instance.
func (g GTMTLCaptureServiceReplyStream) Init() GTMTLCaptureServiceReplyStream {
	rv := objc.SendIfResponds[GTMTLCaptureServiceReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLCaptureServiceReplyStream) Autorelease() GTMTLCaptureServiceReplyStream {
	rv := objc.SendIfResponds[GTMTLCaptureServiceReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLCaptureServiceReplyStream creates a new GTMTLCaptureServiceReplyStream instance.
func NewGTMTLCaptureServiceReplyStream() GTMTLCaptureServiceReplyStream {
	class := getGTMTLCaptureServiceReplyStreamClass()
	rv := objc.SendIfResponds[GTMTLCaptureServiceReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLCaptureServiceReplyStreamWithObserver(observer objectivec.IObject) GTMTLCaptureServiceReplyStream {
	instance := getGTMTLCaptureServiceReplyStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLCaptureServiceReplyStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObserver:"), observer)
	return GTMTLCaptureServiceReplyStreamFromID(rv)
}

func (g GTMTLCaptureServiceReplyStream) NotifyCaptureObjectsChanged_ReplyConnection(changed_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyCaptureObjectsChanged_:replyConnection:"), changed_, connection)
}
func (g GTMTLCaptureServiceReplyStream) NotifyCaptureProgress_ReplyConnection(progress_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyCaptureProgress_:replyConnection:"), progress_, connection)
}
func (g GTMTLCaptureServiceReplyStream) NotifyCaptureRequest_ReplyConnection(request_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyCaptureRequest_:replyConnection:"), request_, connection)
}
func (g GTMTLCaptureServiceReplyStream) NotifyUnsupportedFenum_ReplyConnection(fenum_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyUnsupportedFenum_:replyConnection:"), fenum_, connection)
}
func (g GTMTLCaptureServiceReplyStream) InitWithObserver(observer objectivec.IObject) GTMTLCaptureServiceReplyStream {
	rv := objc.SendIfResponds[GTMTLCaptureServiceReplyStream](g.ID, objc.Sel("initWithObserver:"), observer)
	return rv
}
