// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLTelemetryServiceReplyStream] class.
var (
	_GTMTLTelemetryServiceReplyStreamClass     GTMTLTelemetryServiceReplyStreamClass
	_GTMTLTelemetryServiceReplyStreamClassOnce sync.Once
)

func getGTMTLTelemetryServiceReplyStreamClass() GTMTLTelemetryServiceReplyStreamClass {
	_GTMTLTelemetryServiceReplyStreamClassOnce.Do(func() {
		_GTMTLTelemetryServiceReplyStreamClass = GTMTLTelemetryServiceReplyStreamClass{class: objc.GetClass("GTMTLTelemetryServiceReplyStream")}
	})
	return _GTMTLTelemetryServiceReplyStreamClass
}

// GetGTMTLTelemetryServiceReplyStreamClass returns the class object for GTMTLTelemetryServiceReplyStream.
func GetGTMTLTelemetryServiceReplyStreamClass() GTMTLTelemetryServiceReplyStreamClass {
	return getGTMTLTelemetryServiceReplyStreamClass()
}

type GTMTLTelemetryServiceReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLTelemetryServiceReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLTelemetryServiceReplyStreamClass) Alloc() GTMTLTelemetryServiceReplyStream {
	rv := objc.SendIfResponds[GTMTLTelemetryServiceReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLTelemetryServiceReplyStream.NotifyStatistics_ReplyConnection]
//   - [GTMTLTelemetryServiceReplyStream.InitWithObserver]
type GTMTLTelemetryServiceReplyStream struct {
	objectivec.Object
}

// GTMTLTelemetryServiceReplyStreamFromID constructs a [GTMTLTelemetryServiceReplyStream] from an objc.ID.
func GTMTLTelemetryServiceReplyStreamFromID(id objc.ID) GTMTLTelemetryServiceReplyStream {
	return GTMTLTelemetryServiceReplyStream{objectivec.Object{ID: id}}
}

// NOTE: GTMTLTelemetryServiceReplyStream embeds objectivec.Object because the parent type is
// unavailable, but IGTMTLTelemetryServiceReplyStream embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTMTLTelemetryServiceReplyStream] class.
//
// # Methods
//
//   - [IGTMTLTelemetryServiceReplyStream.NotifyStatistics_ReplyConnection]
//   - [IGTMTLTelemetryServiceReplyStream.InitWithObserver]
type IGTMTLTelemetryServiceReplyStream interface {
	IGTXPCDispatcher

	// Topic: Methods

	NotifyStatistics_ReplyConnection(statistics_ objectivec.IObject, connection objectivec.IObject)
	InitWithObserver(observer objectivec.IObject) GTMTLTelemetryServiceReplyStream
}

// Init initializes the instance.
func (g GTMTLTelemetryServiceReplyStream) Init() GTMTLTelemetryServiceReplyStream {
	rv := objc.SendIfResponds[GTMTLTelemetryServiceReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLTelemetryServiceReplyStream) Autorelease() GTMTLTelemetryServiceReplyStream {
	rv := objc.SendIfResponds[GTMTLTelemetryServiceReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLTelemetryServiceReplyStream creates a new GTMTLTelemetryServiceReplyStream instance.
func NewGTMTLTelemetryServiceReplyStream() GTMTLTelemetryServiceReplyStream {
	class := getGTMTLTelemetryServiceReplyStreamClass()
	rv := objc.SendIfResponds[GTMTLTelemetryServiceReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLTelemetryServiceReplyStreamWithObserver(observer objectivec.IObject) GTMTLTelemetryServiceReplyStream {
	instance := getGTMTLTelemetryServiceReplyStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLTelemetryServiceReplyStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObserver:"), observer)
	return GTMTLTelemetryServiceReplyStreamFromID(rv)
}

func (g GTMTLTelemetryServiceReplyStream) NotifyStatistics_ReplyConnection(statistics_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyStatistics_:replyConnection:"), statistics_, connection)
}
func (g GTMTLTelemetryServiceReplyStream) InitWithObserver(observer objectivec.IObject) GTMTLTelemetryServiceReplyStream {
	rv := objc.SendIfResponds[GTMTLTelemetryServiceReplyStream](g.ID, objc.Sel("initWithObserver:"), observer)
	return rv
}
