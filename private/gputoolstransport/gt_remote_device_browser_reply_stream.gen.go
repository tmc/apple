// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTRemoteDeviceBrowserReplyStream] class.
var (
	_GTRemoteDeviceBrowserReplyStreamClass     GTRemoteDeviceBrowserReplyStreamClass
	_GTRemoteDeviceBrowserReplyStreamClassOnce sync.Once
)

func getGTRemoteDeviceBrowserReplyStreamClass() GTRemoteDeviceBrowserReplyStreamClass {
	_GTRemoteDeviceBrowserReplyStreamClassOnce.Do(func() {
		_GTRemoteDeviceBrowserReplyStreamClass = GTRemoteDeviceBrowserReplyStreamClass{class: objc.GetClass("GTRemoteDeviceBrowserReplyStream")}
	})
	return _GTRemoteDeviceBrowserReplyStreamClass
}

// GetGTRemoteDeviceBrowserReplyStreamClass returns the class object for GTRemoteDeviceBrowserReplyStream.
func GetGTRemoteDeviceBrowserReplyStreamClass() GTRemoteDeviceBrowserReplyStreamClass {
	return getGTRemoteDeviceBrowserReplyStreamClass()
}

type GTRemoteDeviceBrowserReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTRemoteDeviceBrowserReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTRemoteDeviceBrowserReplyStreamClass) Alloc() GTRemoteDeviceBrowserReplyStream {
	rv := objc.SendIfResponds[GTRemoteDeviceBrowserReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTRemoteDeviceBrowserReplyStream.NotifyDeviceListChanged_ReplyConnection]
//   - [GTRemoteDeviceBrowserReplyStream.InitWithObserver]
type GTRemoteDeviceBrowserReplyStream struct {
	objectivec.Object
}

// GTRemoteDeviceBrowserReplyStreamFromID constructs a [GTRemoteDeviceBrowserReplyStream] from an objc.ID.
func GTRemoteDeviceBrowserReplyStreamFromID(id objc.ID) GTRemoteDeviceBrowserReplyStream {
	return GTRemoteDeviceBrowserReplyStream{objectivec.Object{ID: id}}
}

// NOTE: GTRemoteDeviceBrowserReplyStream embeds objectivec.Object because the parent type is
// unavailable, but IGTRemoteDeviceBrowserReplyStream embeds IGTXPCDispatcher, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [GTRemoteDeviceBrowserReplyStream] class.
//
// # Methods
//
//   - [IGTRemoteDeviceBrowserReplyStream.NotifyDeviceListChanged_ReplyConnection]
//   - [IGTRemoteDeviceBrowserReplyStream.InitWithObserver]
type IGTRemoteDeviceBrowserReplyStream interface {
	IGTXPCDispatcher

	// Topic: Methods

	NotifyDeviceListChanged_ReplyConnection(changed_ objectivec.IObject, connection objectivec.IObject)
	InitWithObserver(observer objectivec.IObject) GTRemoteDeviceBrowserReplyStream
}

// Init initializes the instance.
func (g GTRemoteDeviceBrowserReplyStream) Init() GTRemoteDeviceBrowserReplyStream {
	rv := objc.SendIfResponds[GTRemoteDeviceBrowserReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTRemoteDeviceBrowserReplyStream) Autorelease() GTRemoteDeviceBrowserReplyStream {
	rv := objc.SendIfResponds[GTRemoteDeviceBrowserReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTRemoteDeviceBrowserReplyStream creates a new GTRemoteDeviceBrowserReplyStream instance.
func NewGTRemoteDeviceBrowserReplyStream() GTRemoteDeviceBrowserReplyStream {
	class := getGTRemoteDeviceBrowserReplyStreamClass()
	rv := objc.SendIfResponds[GTRemoteDeviceBrowserReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTRemoteDeviceBrowserReplyStreamWithObserver(observer objectivec.IObject) GTRemoteDeviceBrowserReplyStream {
	instance := getGTRemoteDeviceBrowserReplyStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObserver:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTRemoteDeviceBrowserReplyStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObserver:"), observer)
	return GTRemoteDeviceBrowserReplyStreamFromID(rv)
}

func (g GTRemoteDeviceBrowserReplyStream) NotifyDeviceListChanged_ReplyConnection(changed_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("notifyDeviceListChanged_:replyConnection:"), changed_, connection)
}
func (g GTRemoteDeviceBrowserReplyStream) InitWithObserver(observer objectivec.IObject) GTRemoteDeviceBrowserReplyStream {
	rv := objc.SendIfResponds[GTRemoteDeviceBrowserReplyStream](g.ID, objc.Sel("initWithObserver:"), observer)
	return rv
}
