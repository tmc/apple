// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayADSReplyStream] class.
var (
	_GTReplayADSReplyStreamClass     GTReplayADSReplyStreamClass
	_GTReplayADSReplyStreamClassOnce sync.Once
)

func getGTReplayADSReplyStreamClass() GTReplayADSReplyStreamClass {
	_GTReplayADSReplyStreamClassOnce.Do(func() {
		_GTReplayADSReplyStreamClass = GTReplayADSReplyStreamClass{class: objc.GetClass("GTReplayADSReplyStream")}
	})
	return _GTReplayADSReplyStreamClass
}

// GetGTReplayADSReplyStreamClass returns the class object for GTReplayADSReplyStream.
func GetGTReplayADSReplyStreamClass() GTReplayADSReplyStreamClass {
	return getGTReplayADSReplyStreamClass()
}

type GTReplayADSReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayADSReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayADSReplyStreamClass) Alloc() GTReplayADSReplyStream {
	rv := objc.SendIfResponds[GTReplayADSReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayADSReplyStream.DispatchMessageReplyConnection]
//   - [GTReplayADSReplyStream.DispatcherId]
//   - [GTReplayADSReplyStream.SetDispatcherId]
//   - [GTReplayADSReplyStream.InitWithCallbackBulkDataProxyAndToken]
type GTReplayADSReplyStream struct {
	objectivec.Object
}

// GTReplayADSReplyStreamFromID constructs a [GTReplayADSReplyStream] from an objc.ID.
func GTReplayADSReplyStreamFromID(id objc.ID) GTReplayADSReplyStream {
	return GTReplayADSReplyStream{objectivec.Object{ID: id}}
}

// Ensure GTReplayADSReplyStream implements IGTReplayADSReplyStream.
var _ IGTReplayADSReplyStream = GTReplayADSReplyStream{}

// An interface definition for the [GTReplayADSReplyStream] class.
//
// # Methods
//
//   - [IGTReplayADSReplyStream.DispatchMessageReplyConnection]
//   - [IGTReplayADSReplyStream.DispatcherId]
//   - [IGTReplayADSReplyStream.SetDispatcherId]
//   - [IGTReplayADSReplyStream.InitWithCallbackBulkDataProxyAndToken]
type IGTReplayADSReplyStream interface {
	objectivec.IObject

	// Topic: Methods

	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)
	DispatcherId() uint64
	SetDispatcherId(value uint64)
	InitWithCallbackBulkDataProxyAndToken(callback VoidHandler, proxy objectivec.IObject, token objectivec.IObject) GTReplayADSReplyStream
}

// Init initializes the instance.
func (g GTReplayADSReplyStream) Init() GTReplayADSReplyStream {
	rv := objc.SendIfResponds[GTReplayADSReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayADSReplyStream) Autorelease() GTReplayADSReplyStream {
	rv := objc.SendIfResponds[GTReplayADSReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayADSReplyStream creates a new GTReplayADSReplyStream instance.
func NewGTReplayADSReplyStream() GTReplayADSReplyStream {
	class := getGTReplayADSReplyStreamClass()
	rv := objc.SendIfResponds[GTReplayADSReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTReplayADSReplyStream) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (g GTReplayADSReplyStream) InitWithCallbackBulkDataProxyAndToken(callback VoidHandler, proxy objectivec.IObject, token objectivec.IObject) GTReplayADSReplyStream {
	_block0, _cleanup0 := NewVoidBlock(callback)
	defer _cleanup0()
	rv := objc.SendIfResponds[GTReplayADSReplyStream](g.ID, objc.Sel("initWithCallback:bulkDataProxy:andToken:"), _block0, proxy, token)
	return rv
}

func (g GTReplayADSReplyStream) DispatcherId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("dispatcherId"))
	return rv
}
func (g GTReplayADSReplyStream) SetDispatcherId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatcherId:"), value)
}
