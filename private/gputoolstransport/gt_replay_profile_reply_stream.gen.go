// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayProfileReplyStream] class.
var (
	_GTReplayProfileReplyStreamClass     GTReplayProfileReplyStreamClass
	_GTReplayProfileReplyStreamClassOnce sync.Once
)

func getGTReplayProfileReplyStreamClass() GTReplayProfileReplyStreamClass {
	_GTReplayProfileReplyStreamClassOnce.Do(func() {
		_GTReplayProfileReplyStreamClass = GTReplayProfileReplyStreamClass{class: objc.GetClass("GTReplayProfileReplyStream")}
	})
	return _GTReplayProfileReplyStreamClass
}

// GetGTReplayProfileReplyStreamClass returns the class object for GTReplayProfileReplyStream.
func GetGTReplayProfileReplyStreamClass() GTReplayProfileReplyStreamClass {
	return getGTReplayProfileReplyStreamClass()
}

type GTReplayProfileReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayProfileReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayProfileReplyStreamClass) Alloc() GTReplayProfileReplyStream {
	rv := objc.SendIfResponds[GTReplayProfileReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayProfileReplyStream.DispatchMessageReplyConnection]
//   - [GTReplayProfileReplyStream.DispatcherId]
//   - [GTReplayProfileReplyStream.SetDispatcherId]
//   - [GTReplayProfileReplyStream.InitWithCallbackBulkDataProxyAndToken]
type GTReplayProfileReplyStream struct {
	objectivec.Object
}

// GTReplayProfileReplyStreamFromID constructs a [GTReplayProfileReplyStream] from an objc.ID.
func GTReplayProfileReplyStreamFromID(id objc.ID) GTReplayProfileReplyStream {
	return GTReplayProfileReplyStream{objectivec.Object{ID: id}}
}

// Ensure GTReplayProfileReplyStream implements IGTReplayProfileReplyStream.
var _ IGTReplayProfileReplyStream = GTReplayProfileReplyStream{}

// An interface definition for the [GTReplayProfileReplyStream] class.
//
// # Methods
//
//   - [IGTReplayProfileReplyStream.DispatchMessageReplyConnection]
//   - [IGTReplayProfileReplyStream.DispatcherId]
//   - [IGTReplayProfileReplyStream.SetDispatcherId]
//   - [IGTReplayProfileReplyStream.InitWithCallbackBulkDataProxyAndToken]
type IGTReplayProfileReplyStream interface {
	objectivec.IObject

	// Topic: Methods

	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)
	DispatcherId() uint64
	SetDispatcherId(value uint64)
	InitWithCallbackBulkDataProxyAndToken(callback VoidHandler, proxy objectivec.IObject, token objectivec.IObject) GTReplayProfileReplyStream
}

// Init initializes the instance.
func (g GTReplayProfileReplyStream) Init() GTReplayProfileReplyStream {
	rv := objc.SendIfResponds[GTReplayProfileReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayProfileReplyStream) Autorelease() GTReplayProfileReplyStream {
	rv := objc.SendIfResponds[GTReplayProfileReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayProfileReplyStream creates a new GTReplayProfileReplyStream instance.
func NewGTReplayProfileReplyStream() GTReplayProfileReplyStream {
	class := getGTReplayProfileReplyStreamClass()
	rv := objc.SendIfResponds[GTReplayProfileReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTReplayProfileReplyStream) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (g GTReplayProfileReplyStream) InitWithCallbackBulkDataProxyAndToken(callback VoidHandler, proxy objectivec.IObject, token objectivec.IObject) GTReplayProfileReplyStream {
	_block0, _cleanup0 := NewVoidBlock(callback)
	defer _cleanup0()
	rv := objc.SendIfResponds[GTReplayProfileReplyStream](g.ID, objc.Sel("initWithCallback:bulkDataProxy:andToken:"), _block0, proxy, token)
	return rv
}

func (g GTReplayProfileReplyStream) DispatcherId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("dispatcherId"))
	return rv
}
func (g GTReplayProfileReplyStream) SetDispatcherId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatcherId:"), value)
}
