// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTErrorReportServiceReplyStream] class.
var (
	_GTErrorReportServiceReplyStreamClass     GTErrorReportServiceReplyStreamClass
	_GTErrorReportServiceReplyStreamClassOnce sync.Once
)

func getGTErrorReportServiceReplyStreamClass() GTErrorReportServiceReplyStreamClass {
	_GTErrorReportServiceReplyStreamClassOnce.Do(func() {
		_GTErrorReportServiceReplyStreamClass = GTErrorReportServiceReplyStreamClass{class: objc.GetClass("GTErrorReportServiceReplyStream")}
	})
	return _GTErrorReportServiceReplyStreamClass
}

// GetGTErrorReportServiceReplyStreamClass returns the class object for GTErrorReportServiceReplyStream.
func GetGTErrorReportServiceReplyStreamClass() GTErrorReportServiceReplyStreamClass {
	return getGTErrorReportServiceReplyStreamClass()
}

type GTErrorReportServiceReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTErrorReportServiceReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTErrorReportServiceReplyStreamClass) Alloc() GTErrorReportServiceReplyStream {
	rv := objc.SendIfResponds[GTErrorReportServiceReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTErrorReportServiceReplyStream.NotifyRejectedConnections_ReplyConnection]
//   - [GTErrorReportServiceReplyStream.InitWithObserver]
type GTErrorReportServiceReplyStream struct {
	objectivec.Object
}

// GTErrorReportServiceReplyStreamFromID constructs a [GTErrorReportServiceReplyStream] from an objc.ID.
func GTErrorReportServiceReplyStreamFromID(id objc.ID) GTErrorReportServiceReplyStream {
	return GTErrorReportServiceReplyStream{objectivec.Object{ID: id}}
}

// NOTE: GTErrorReportServiceReplyStream embeds objectivec.Object because the parent type is
// unavailable, but IGTErrorReportServiceReplyStream embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTErrorReportServiceReplyStream] class.
//
// # Methods
//
//   - [IGTErrorReportServiceReplyStream.NotifyRejectedConnections_ReplyConnection]
//   - [IGTErrorReportServiceReplyStream.InitWithObserver]
type IGTErrorReportServiceReplyStream interface {
	IGTXPCDispatcher

	// Topic: Methods

	NotifyRejectedConnections_ReplyConnection(connections_ objectivec.IObject, connection objectivec.IObject)
	InitWithObserver(observer objectivec.IObject) GTErrorReportServiceReplyStream
}

// Init initializes the instance.
func (g GTErrorReportServiceReplyStream) Init() GTErrorReportServiceReplyStream {
	rv := objc.SendIfResponds[GTErrorReportServiceReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTErrorReportServiceReplyStream) Autorelease() GTErrorReportServiceReplyStream {
	rv := objc.SendIfResponds[GTErrorReportServiceReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTErrorReportServiceReplyStream creates a new GTErrorReportServiceReplyStream instance.
func NewGTErrorReportServiceReplyStream() GTErrorReportServiceReplyStream {
	class := getGTErrorReportServiceReplyStreamClass()
	rv := objc.SendIfResponds[GTErrorReportServiceReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTErrorReportServiceReplyStreamWithObserver(observer objectivec.IObject) GTErrorReportServiceReplyStream {
	instance := getGTErrorReportServiceReplyStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTErrorReportServiceReplyStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObserver:"), observer)
	return GTErrorReportServiceReplyStreamFromID(rv)
}

func (g GTErrorReportServiceReplyStream) NotifyRejectedConnections_ReplyConnection(connections_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyRejectedConnections_:replyConnection:"), connections_, connection)
}
func (g GTErrorReportServiceReplyStream) InitWithObserver(observer objectivec.IObject) GTErrorReportServiceReplyStream {
	rv := objc.SendIfResponds[GTErrorReportServiceReplyStream](g.ID, objc.Sel("initWithObserver:"), observer)
	return rv
}
