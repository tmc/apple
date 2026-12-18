// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTStashReplyStream] class.
var (
	_GTStashReplyStreamClass     GTStashReplyStreamClass
	_GTStashReplyStreamClassOnce sync.Once
)

func getGTStashReplyStreamClass() GTStashReplyStreamClass {
	_GTStashReplyStreamClassOnce.Do(func() {
		_GTStashReplyStreamClass = GTStashReplyStreamClass{class: objc.GetClass("GTStashReplyStream")}
	})
	return _GTStashReplyStreamClass
}

// GetGTStashReplyStreamClass returns the class object for GTStashReplyStream.
func GetGTStashReplyStreamClass() GTStashReplyStreamClass {
	return getGTStashReplyStreamClass()
}

type GTStashReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTStashReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTStashReplyStreamClass) Alloc() GTStashReplyStream {
	rv := objc.SendIfResponds[GTStashReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTStashReplyStream.NotifyItem_ReplyConnection]
//   - [GTStashReplyStream.InitWithObserver]
type GTStashReplyStream struct {
	objectivec.Object
}

// GTStashReplyStreamFromID constructs a [GTStashReplyStream] from an objc.ID.
func GTStashReplyStreamFromID(id objc.ID) GTStashReplyStream {
	return GTStashReplyStream{objectivec.Object{ID: id}}
}

// NOTE: GTStashReplyStream embeds objectivec.Object because the parent type is
// unavailable, but IGTStashReplyStream embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTStashReplyStream] class.
//
// # Methods
//
//   - [IGTStashReplyStream.NotifyItem_ReplyConnection]
//   - [IGTStashReplyStream.InitWithObserver]
type IGTStashReplyStream interface {
	IGTXPCDispatcher

	// Topic: Methods

	NotifyItem_ReplyConnection(item_ objectivec.IObject, connection objectivec.IObject)
	InitWithObserver(observer objectivec.IObject) GTStashReplyStream
}

// Init initializes the instance.
func (g GTStashReplyStream) Init() GTStashReplyStream {
	rv := objc.SendIfResponds[GTStashReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTStashReplyStream) Autorelease() GTStashReplyStream {
	rv := objc.SendIfResponds[GTStashReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTStashReplyStream creates a new GTStashReplyStream instance.
func NewGTStashReplyStream() GTStashReplyStream {
	class := getGTStashReplyStreamClass()
	rv := objc.SendIfResponds[GTStashReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTStashReplyStreamWithObserver(observer objectivec.IObject) GTStashReplyStream {
	instance := getGTStashReplyStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTStashReplyStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObserver:"), observer)
	return GTStashReplyStreamFromID(rv)
}

func (g GTStashReplyStream) NotifyItem_ReplyConnection(item_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyItem_:replyConnection:"), item_, connection)
}
func (g GTStashReplyStream) InitWithObserver(observer objectivec.IObject) GTStashReplyStream {
	rv := objc.SendIfResponds[GTStashReplyStream](g.ID, objc.Sel("initWithObserver:"), observer)
	return rv
}
