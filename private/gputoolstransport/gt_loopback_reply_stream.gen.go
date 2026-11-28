// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTLoopbackReplyStream] class.
var (
	_GTLoopbackReplyStreamClass     GTLoopbackReplyStreamClass
	_GTLoopbackReplyStreamClassOnce sync.Once
)

func getGTLoopbackReplyStreamClass() GTLoopbackReplyStreamClass {
	_GTLoopbackReplyStreamClassOnce.Do(func() {
		_GTLoopbackReplyStreamClass = GTLoopbackReplyStreamClass{class: objc.GetClass("GTLoopbackReplyStream")}
	})
	return _GTLoopbackReplyStreamClass
}

// GetGTLoopbackReplyStreamClass returns the class object for GTLoopbackReplyStream.
func GetGTLoopbackReplyStreamClass() GTLoopbackReplyStreamClass {
	return getGTLoopbackReplyStreamClass()
}

type GTLoopbackReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTLoopbackReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTLoopbackReplyStreamClass) Alloc() GTLoopbackReplyStream {
	rv := objc.SendIfResponds[GTLoopbackReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTLoopbackReplyStream.DispatchMessageReplyConnection]
//   - [GTLoopbackReplyStream.DispatcherId]
//   - [GTLoopbackReplyStream.SetDispatcherId]
//   - [GTLoopbackReplyStream.InitWithCallback]
type GTLoopbackReplyStream struct {
	objectivec.Object
}

// GTLoopbackReplyStreamFromID constructs a [GTLoopbackReplyStream] from an objc.ID.
func GTLoopbackReplyStreamFromID(id objc.ID) GTLoopbackReplyStream {
	return GTLoopbackReplyStream{objectivec.Object{ID: id}}
}

// Ensure GTLoopbackReplyStream implements IGTLoopbackReplyStream.
var _ IGTLoopbackReplyStream = GTLoopbackReplyStream{}

// An interface definition for the [GTLoopbackReplyStream] class.
//
// # Methods
//
//   - [IGTLoopbackReplyStream.DispatchMessageReplyConnection]
//   - [IGTLoopbackReplyStream.DispatcherId]
//   - [IGTLoopbackReplyStream.SetDispatcherId]
//   - [IGTLoopbackReplyStream.InitWithCallback]
type IGTLoopbackReplyStream interface {
	objectivec.IObject

	// Topic: Methods

	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)
	DispatcherId() uint64
	SetDispatcherId(value uint64)
	InitWithCallback(callback VoidHandler) GTLoopbackReplyStream
}

// Init initializes the instance.
func (g GTLoopbackReplyStream) Init() GTLoopbackReplyStream {
	rv := objc.SendIfResponds[GTLoopbackReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTLoopbackReplyStream) Autorelease() GTLoopbackReplyStream {
	rv := objc.SendIfResponds[GTLoopbackReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTLoopbackReplyStream creates a new GTLoopbackReplyStream instance.
func NewGTLoopbackReplyStream() GTLoopbackReplyStream {
	class := getGTLoopbackReplyStreamClass()
	rv := objc.SendIfResponds[GTLoopbackReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTLoopbackReplyStream) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (g GTLoopbackReplyStream) InitWithCallback(callback VoidHandler) GTLoopbackReplyStream {
	_block0, _ := NewVoidBlock(callback)
	rv := objc.SendIfResponds[GTLoopbackReplyStream](g.ID, objc.Sel("initWithCallback:"), _block0)
	return rv
}

func (g GTLoopbackReplyStream) DispatcherId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("dispatcherId"))
	return rv
}
func (g GTLoopbackReplyStream) SetDispatcherId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatcherId:"), value)
}

// InitWithCallbackSync is a synchronous wrapper around [GTLoopbackReplyStream.InitWithCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTLoopbackReplyStream) InitWithCallbackSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	g.InitWithCallback(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
