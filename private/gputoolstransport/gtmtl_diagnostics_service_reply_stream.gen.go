// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLDiagnosticsServiceReplyStream] class.
var (
	_GTMTLDiagnosticsServiceReplyStreamClass     GTMTLDiagnosticsServiceReplyStreamClass
	_GTMTLDiagnosticsServiceReplyStreamClassOnce sync.Once
)

func getGTMTLDiagnosticsServiceReplyStreamClass() GTMTLDiagnosticsServiceReplyStreamClass {
	_GTMTLDiagnosticsServiceReplyStreamClassOnce.Do(func() {
		_GTMTLDiagnosticsServiceReplyStreamClass = GTMTLDiagnosticsServiceReplyStreamClass{class: objc.GetClass("GTMTLDiagnosticsServiceReplyStream")}
	})
	return _GTMTLDiagnosticsServiceReplyStreamClass
}

// GetGTMTLDiagnosticsServiceReplyStreamClass returns the class object for GTMTLDiagnosticsServiceReplyStream.
func GetGTMTLDiagnosticsServiceReplyStreamClass() GTMTLDiagnosticsServiceReplyStreamClass {
	return getGTMTLDiagnosticsServiceReplyStreamClass()
}

type GTMTLDiagnosticsServiceReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLDiagnosticsServiceReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLDiagnosticsServiceReplyStreamClass) Alloc() GTMTLDiagnosticsServiceReplyStream {
	rv := objc.SendIfResponds[GTMTLDiagnosticsServiceReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLDiagnosticsServiceReplyStream.NotifyCommandBufferIssue_ReplyConnection]
//   - [GTMTLDiagnosticsServiceReplyStream.NotifyDiagnosticsIssue_ReplyConnection]
//   - [GTMTLDiagnosticsServiceReplyStream.InitWithObserver]
type GTMTLDiagnosticsServiceReplyStream struct {
	objectivec.Object
}

// GTMTLDiagnosticsServiceReplyStreamFromID constructs a [GTMTLDiagnosticsServiceReplyStream] from an objc.ID.
func GTMTLDiagnosticsServiceReplyStreamFromID(id objc.ID) GTMTLDiagnosticsServiceReplyStream {
	return GTMTLDiagnosticsServiceReplyStream{objectivec.Object{ID: id}}
}

// NOTE: GTMTLDiagnosticsServiceReplyStream embeds objectivec.Object because the parent type is
// unavailable, but IGTMTLDiagnosticsServiceReplyStream embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTMTLDiagnosticsServiceReplyStream] class.
//
// # Methods
//
//   - [IGTMTLDiagnosticsServiceReplyStream.NotifyCommandBufferIssue_ReplyConnection]
//   - [IGTMTLDiagnosticsServiceReplyStream.NotifyDiagnosticsIssue_ReplyConnection]
//   - [IGTMTLDiagnosticsServiceReplyStream.InitWithObserver]
type IGTMTLDiagnosticsServiceReplyStream interface {
	IGTXPCDispatcher

	// Topic: Methods

	NotifyCommandBufferIssue_ReplyConnection(issue_ objectivec.IObject, connection objectivec.IObject)
	NotifyDiagnosticsIssue_ReplyConnection(issue_ objectivec.IObject, connection objectivec.IObject)
	InitWithObserver(observer objectivec.IObject) GTMTLDiagnosticsServiceReplyStream
}

// Init initializes the instance.
func (g GTMTLDiagnosticsServiceReplyStream) Init() GTMTLDiagnosticsServiceReplyStream {
	rv := objc.SendIfResponds[GTMTLDiagnosticsServiceReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLDiagnosticsServiceReplyStream) Autorelease() GTMTLDiagnosticsServiceReplyStream {
	rv := objc.SendIfResponds[GTMTLDiagnosticsServiceReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLDiagnosticsServiceReplyStream creates a new GTMTLDiagnosticsServiceReplyStream instance.
func NewGTMTLDiagnosticsServiceReplyStream() GTMTLDiagnosticsServiceReplyStream {
	class := getGTMTLDiagnosticsServiceReplyStreamClass()
	rv := objc.SendIfResponds[GTMTLDiagnosticsServiceReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLDiagnosticsServiceReplyStreamWithObserver(observer objectivec.IObject) GTMTLDiagnosticsServiceReplyStream {
	instance := getGTMTLDiagnosticsServiceReplyStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLDiagnosticsServiceReplyStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObserver:"), observer)
	return GTMTLDiagnosticsServiceReplyStreamFromID(rv)
}

func (g GTMTLDiagnosticsServiceReplyStream) NotifyCommandBufferIssue_ReplyConnection(issue_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyCommandBufferIssue_:replyConnection:"), issue_, connection)
}
func (g GTMTLDiagnosticsServiceReplyStream) NotifyDiagnosticsIssue_ReplyConnection(issue_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyDiagnosticsIssue_:replyConnection:"), issue_, connection)
}
func (g GTMTLDiagnosticsServiceReplyStream) InitWithObserver(observer objectivec.IObject) GTMTLDiagnosticsServiceReplyStream {
	rv := objc.SendIfResponds[GTMTLDiagnosticsServiceReplyStream](g.ID, objc.Sel("initWithObserver:"), observer)
	return rv
}
