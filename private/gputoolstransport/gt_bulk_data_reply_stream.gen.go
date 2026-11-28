// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTBulkDataReplyStream] class.
var (
	_GTBulkDataReplyStreamClass     GTBulkDataReplyStreamClass
	_GTBulkDataReplyStreamClassOnce sync.Once
)

func getGTBulkDataReplyStreamClass() GTBulkDataReplyStreamClass {
	_GTBulkDataReplyStreamClassOnce.Do(func() {
		_GTBulkDataReplyStreamClass = GTBulkDataReplyStreamClass{class: objc.GetClass("GTBulkDataReplyStream")}
	})
	return _GTBulkDataReplyStreamClass
}

// GetGTBulkDataReplyStreamClass returns the class object for GTBulkDataReplyStream.
func GetGTBulkDataReplyStreamClass() GTBulkDataReplyStreamClass {
	return getGTBulkDataReplyStreamClass()
}

type GTBulkDataReplyStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTBulkDataReplyStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTBulkDataReplyStreamClass) Alloc() GTBulkDataReplyStream {
	rv := objc.SendIfResponds[GTBulkDataReplyStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTBulkDataReplyStream.DispatchMessageReplyConnection]
//   - [GTBulkDataReplyStream.DispatcherId]
//   - [GTBulkDataReplyStream.SetDispatcherId]
//   - [GTBulkDataReplyStream.InitWithCallback]
type GTBulkDataReplyStream struct {
	objectivec.Object
}

// GTBulkDataReplyStreamFromID constructs a [GTBulkDataReplyStream] from an objc.ID.
func GTBulkDataReplyStreamFromID(id objc.ID) GTBulkDataReplyStream {
	return GTBulkDataReplyStream{objectivec.Object{ID: id}}
}

// Ensure GTBulkDataReplyStream implements IGTBulkDataReplyStream.
var _ IGTBulkDataReplyStream = GTBulkDataReplyStream{}

// An interface definition for the [GTBulkDataReplyStream] class.
//
// # Methods
//
//   - [IGTBulkDataReplyStream.DispatchMessageReplyConnection]
//   - [IGTBulkDataReplyStream.DispatcherId]
//   - [IGTBulkDataReplyStream.SetDispatcherId]
//   - [IGTBulkDataReplyStream.InitWithCallback]
type IGTBulkDataReplyStream interface {
	objectivec.IObject

	// Topic: Methods

	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)
	DispatcherId() uint64
	SetDispatcherId(value uint64)
	InitWithCallback(callback VoidHandler) GTBulkDataReplyStream
}

// Init initializes the instance.
func (g GTBulkDataReplyStream) Init() GTBulkDataReplyStream {
	rv := objc.SendIfResponds[GTBulkDataReplyStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTBulkDataReplyStream) Autorelease() GTBulkDataReplyStream {
	rv := objc.SendIfResponds[GTBulkDataReplyStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTBulkDataReplyStream creates a new GTBulkDataReplyStream instance.
func NewGTBulkDataReplyStream() GTBulkDataReplyStream {
	class := getGTBulkDataReplyStreamClass()
	rv := objc.SendIfResponds[GTBulkDataReplyStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTBulkDataReplyStream) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (g GTBulkDataReplyStream) InitWithCallback(callback VoidHandler) GTBulkDataReplyStream {
	_block0, _ := NewVoidBlock(callback)
	rv := objc.SendIfResponds[GTBulkDataReplyStream](g.ID, objc.Sel("initWithCallback:"), _block0)
	return rv
}

func (g GTBulkDataReplyStream) DispatcherId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("dispatcherId"))
	return rv
}
func (g GTBulkDataReplyStream) SetDispatcherId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatcherId:"), value)
}

// InitWithCallbackSync is a synchronous wrapper around [GTBulkDataReplyStream.InitWithCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTBulkDataReplyStream) InitWithCallbackSync(ctx context.Context) error {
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
