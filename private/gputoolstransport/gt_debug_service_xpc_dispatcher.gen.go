// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugServiceXPCDispatcher] class.
var (
	_GTDebugServiceXPCDispatcherClass     GTDebugServiceXPCDispatcherClass
	_GTDebugServiceXPCDispatcherClassOnce sync.Once
)

func getGTDebugServiceXPCDispatcherClass() GTDebugServiceXPCDispatcherClass {
	_GTDebugServiceXPCDispatcherClassOnce.Do(func() {
		_GTDebugServiceXPCDispatcherClass = GTDebugServiceXPCDispatcherClass{class: objc.GetClass("GTDebugServiceXPCDispatcher")}
	})
	return _GTDebugServiceXPCDispatcherClass
}

// GetGTDebugServiceXPCDispatcherClass returns the class object for GTDebugServiceXPCDispatcher.
func GetGTDebugServiceXPCDispatcherClass() GTDebugServiceXPCDispatcherClass {
	return getGTDebugServiceXPCDispatcherClass()
}

type GTDebugServiceXPCDispatcherClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugServiceXPCDispatcherClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugServiceXPCDispatcherClass) Alloc() GTDebugServiceXPCDispatcher {
	rv := objc.SendIfResponds[GTDebugServiceXPCDispatcher](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugServiceXPCDispatcher.BroadcastDisconnectReplyConnection]
//   - [GTDebugServiceXPCDispatcher.CompleteURL_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.DeregisterObserver_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.Fetch_completionHandler_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.Find_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.Go_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.Info_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.List_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.LoadTrace_progressHandler_completionHandler_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.ProfileEmbedReplyConnection]
//   - [GTDebugServiceXPCDispatcher.ProfileListSessionsReplyConnection]
//   - [GTDebugServiceXPCDispatcher.ProfileLoad_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.ProfileRun_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.RegisterObserver_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.SessionStatusReplyConnection]
//   - [GTDebugServiceXPCDispatcher.SetAnchorPID_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.SetIdleTimeout_ReplyConnection]
//   - [GTDebugServiceXPCDispatcher.TerminateReplyConnection]
//   - [GTDebugServiceXPCDispatcher.InitWithServiceProperties]
type GTDebugServiceXPCDispatcher struct {
	objectivec.Object
}

// GTDebugServiceXPCDispatcherFromID constructs a [GTDebugServiceXPCDispatcher] from an objc.ID.
func GTDebugServiceXPCDispatcherFromID(id objc.ID) GTDebugServiceXPCDispatcher {
	return GTDebugServiceXPCDispatcher{objectivec.Object{ID: id}}
}

// NOTE: GTDebugServiceXPCDispatcher embeds objectivec.Object because the parent type is
// unavailable, but IGTDebugServiceXPCDispatcher embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTDebugServiceXPCDispatcher] class.
//
// # Methods
//
//   - [IGTDebugServiceXPCDispatcher.BroadcastDisconnectReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.CompleteURL_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.DeregisterObserver_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.Fetch_completionHandler_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.Find_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.Go_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.Info_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.List_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.LoadTrace_progressHandler_completionHandler_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.ProfileEmbedReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.ProfileListSessionsReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.ProfileLoad_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.ProfileRun_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.RegisterObserver_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.SessionStatusReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.SetAnchorPID_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.SetIdleTimeout_ReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.TerminateReplyConnection]
//   - [IGTDebugServiceXPCDispatcher.InitWithServiceProperties]
type IGTDebugServiceXPCDispatcher interface {
	IGTXPCDispatcher

	// Topic: Methods

	BroadcastDisconnectReplyConnection(disconnect objectivec.IObject, connection objectivec.IObject)
	CompleteURL_ReplyConnection(url_ objectivec.IObject, connection objectivec.IObject)
	DeregisterObserver_ReplyConnection(observer_ objectivec.IObject, connection objectivec.IObject)
	Fetch_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)
	Find_ReplyConnection(find_ objectivec.IObject, connection objectivec.IObject)
	Go_ReplyConnection(go_ objectivec.IObject, connection objectivec.IObject)
	Info_ReplyConnection(info_ objectivec.IObject, connection objectivec.IObject)
	List_ReplyConnection(list_ objectivec.IObject, connection objectivec.IObject)
	LoadTrace_progressHandler_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject)
	ProfileEmbedReplyConnection(embed objectivec.IObject, connection objectivec.IObject)
	ProfileListSessionsReplyConnection(sessions objectivec.IObject, connection objectivec.IObject)
	ProfileLoad_ReplyConnection(load_ objectivec.IObject, connection objectivec.IObject)
	ProfileRun_ReplyConnection(run_ objectivec.IObject, connection objectivec.IObject)
	RegisterObserver_ReplyConnection(observer_ objectivec.IObject, connection objectivec.IObject)
	SessionStatusReplyConnection(status objectivec.IObject, connection objectivec.IObject)
	SetAnchorPID_ReplyConnection(pid_ objectivec.IObject, connection objectivec.IObject)
	SetIdleTimeout_ReplyConnection(timeout_ objectivec.IObject, connection objectivec.IObject)
	TerminateReplyConnection(terminate objectivec.IObject, connection objectivec.IObject)
	InitWithServiceProperties(service objectivec.IObject, properties objectivec.IObject) GTDebugServiceXPCDispatcher
}

// Init initializes the instance.
func (g GTDebugServiceXPCDispatcher) Init() GTDebugServiceXPCDispatcher {
	rv := objc.SendIfResponds[GTDebugServiceXPCDispatcher](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugServiceXPCDispatcher) Autorelease() GTDebugServiceXPCDispatcher {
	rv := objc.SendIfResponds[GTDebugServiceXPCDispatcher](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugServiceXPCDispatcher creates a new GTDebugServiceXPCDispatcher instance.
func NewGTDebugServiceXPCDispatcher() GTDebugServiceXPCDispatcher {
	class := getGTDebugServiceXPCDispatcherClass()
	rv := objc.SendIfResponds[GTDebugServiceXPCDispatcher](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugServiceXPCDispatcherWithServiceProperties(service objectivec.IObject, properties objectivec.IObject) GTDebugServiceXPCDispatcher {
	instance := getGTDebugServiceXPCDispatcherClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithService:properties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugServiceXPCDispatcher{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithService:properties:"), service, properties)
	return GTDebugServiceXPCDispatcherFromID(rv)
}

func (g GTDebugServiceXPCDispatcher) BroadcastDisconnectReplyConnection(disconnect objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("broadcastDisconnect:replyConnection:"), disconnect, connection)
}
func (g GTDebugServiceXPCDispatcher) CompleteURL_ReplyConnection(url_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("completeURL_:replyConnection:"), url_, connection)
}
func (g GTDebugServiceXPCDispatcher) DeregisterObserver_ReplyConnection(observer_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver_:replyConnection:"), observer_, connection)
}
func (g GTDebugServiceXPCDispatcher) Fetch_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("fetch_completionHandler_:replyConnection:"), handler_, connection)
}
func (g GTDebugServiceXPCDispatcher) Find_ReplyConnection(find_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("find_:replyConnection:"), find_, connection)
}
func (g GTDebugServiceXPCDispatcher) Go_ReplyConnection(go_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("go_:replyConnection:"), go_, connection)
}
func (g GTDebugServiceXPCDispatcher) Info_ReplyConnection(info_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("info_:replyConnection:"), info_, connection)
}
func (g GTDebugServiceXPCDispatcher) List_ReplyConnection(list_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("list_:replyConnection:"), list_, connection)
}
func (g GTDebugServiceXPCDispatcher) LoadTrace_progressHandler_completionHandler_ReplyConnection(handler_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("loadTrace_progressHandler_completionHandler_:replyConnection:"), handler_, connection)
}
func (g GTDebugServiceXPCDispatcher) ProfileEmbedReplyConnection(embed objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("profileEmbed:replyConnection:"), embed, connection)
}
func (g GTDebugServiceXPCDispatcher) ProfileListSessionsReplyConnection(sessions objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("profileListSessions:replyConnection:"), sessions, connection)
}
func (g GTDebugServiceXPCDispatcher) ProfileLoad_ReplyConnection(load_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("profileLoad_:replyConnection:"), load_, connection)
}
func (g GTDebugServiceXPCDispatcher) ProfileRun_ReplyConnection(run_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("profileRun_:replyConnection:"), run_, connection)
}
func (g GTDebugServiceXPCDispatcher) RegisterObserver_ReplyConnection(observer_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("registerObserver_:replyConnection:"), observer_, connection)
}
func (g GTDebugServiceXPCDispatcher) SessionStatusReplyConnection(status objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sessionStatus:replyConnection:"), status, connection)
}
func (g GTDebugServiceXPCDispatcher) SetAnchorPID_ReplyConnection(pid_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAnchorPID_:replyConnection:"), pid_, connection)
}
func (g GTDebugServiceXPCDispatcher) SetIdleTimeout_ReplyConnection(timeout_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIdleTimeout_:replyConnection:"), timeout_, connection)
}
func (g GTDebugServiceXPCDispatcher) TerminateReplyConnection(terminate objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("terminate:replyConnection:"), terminate, connection)
}
func (g GTDebugServiceXPCDispatcher) InitWithServiceProperties(service objectivec.IObject, properties objectivec.IObject) GTDebugServiceXPCDispatcher {
	rv := objc.SendIfResponds[GTDebugServiceXPCDispatcher](g.ID, objc.Sel("initWithService:properties:"), service, properties)
	return rv
}
