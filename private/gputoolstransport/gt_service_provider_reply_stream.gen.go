// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTServiceProviderReplyStream] class.
var (
	_GTServiceProviderReplyStreamClass     GTServiceProviderReplyStreamClass
	_GTServiceProviderReplyStreamClassOnce sync.Once
)

func getGTServiceProviderReplyStreamClass() GTServiceProviderReplyStreamClass {
	_GTServiceProviderReplyStreamClassOnce.Do(func() {
		_GTServiceProviderReplyStreamClass = GTServiceProviderReplyStreamClass{class: objc.GetClass("GTServiceProviderReplyStream")}
	})
	return _GTServiceProviderReplyStreamClass
}

// GetGTServiceProviderReplyStreamClass returns the class object for GTServiceProviderReplyStream.
func GetGTServiceProviderReplyStreamClass() GTServiceProviderReplyStreamClass {
	return getGTServiceProviderReplyStreamClass()
}

type GTServiceProviderReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTServiceProviderReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTServiceProviderReplyStreamClass) Alloc() GTServiceProviderReplyStream {
	rv := objc.SendIfResponds[GTServiceProviderReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTServiceProviderReplyStream.NotifyServiceListChanged_ReplyConnection]
//   - [GTServiceProviderReplyStream.InitWithObserver]
type GTServiceProviderReplyStream struct {
	objectivec.Object
}

// GTServiceProviderReplyStreamFromID constructs a [GTServiceProviderReplyStream] from an objc.ID.
func GTServiceProviderReplyStreamFromID(id objc.ID) GTServiceProviderReplyStream {
	return GTServiceProviderReplyStream{objectivec.Object{ID: id}}
}

// NOTE: GTServiceProviderReplyStream embeds objectivec.Object because the parent type is
// unavailable, but IGTServiceProviderReplyStream embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTServiceProviderReplyStream] class.
//
// # Methods
//
//   - [IGTServiceProviderReplyStream.NotifyServiceListChanged_ReplyConnection]
//   - [IGTServiceProviderReplyStream.InitWithObserver]
type IGTServiceProviderReplyStream interface {
	IGTXPCDispatcher

	// Topic: Methods

	NotifyServiceListChanged_ReplyConnection(changed_ objectivec.IObject, connection objectivec.IObject)
	InitWithObserver(observer objectivec.IObject) GTServiceProviderReplyStream
}

// Init initializes the instance.
func (g GTServiceProviderReplyStream) Init() GTServiceProviderReplyStream {
	rv := objc.SendIfResponds[GTServiceProviderReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTServiceProviderReplyStream) Autorelease() GTServiceProviderReplyStream {
	rv := objc.SendIfResponds[GTServiceProviderReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTServiceProviderReplyStream creates a new GTServiceProviderReplyStream instance.
func NewGTServiceProviderReplyStream() GTServiceProviderReplyStream {
	class := getGTServiceProviderReplyStreamClass()
	rv := objc.SendIfResponds[GTServiceProviderReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTServiceProviderReplyStreamWithObserver(observer objectivec.IObject) GTServiceProviderReplyStream {
	instance := getGTServiceProviderReplyStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTServiceProviderReplyStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObserver:"), observer)
	return GTServiceProviderReplyStreamFromID(rv)
}

func (g GTServiceProviderReplyStream) NotifyServiceListChanged_ReplyConnection(changed_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyServiceListChanged_:replyConnection:"), changed_, connection)
}
func (g GTServiceProviderReplyStream) InitWithObserver(observer objectivec.IObject) GTServiceProviderReplyStream {
	rv := objc.SendIfResponds[GTServiceProviderReplyStream](g.ID, objc.Sel("initWithObserver:"), observer)
	return rv
}
