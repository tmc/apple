// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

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
//   - [GTBulkDataReplyStream.InitWithCallback]
//   - [GTBulkDataReplyStream.DispatcherId]
//   - [GTBulkDataReplyStream.SetDispatcherId]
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
//   - [IGTBulkDataReplyStream.InitWithCallback]
//   - [IGTBulkDataReplyStream.DispatcherId]
//   - [IGTBulkDataReplyStream.SetDispatcherId]
type IGTBulkDataReplyStream interface {
	objectivec.IObject

	// Topic: Methods

	DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject)
	InitWithCallback(callback unsafe.Pointer) GTBulkDataReplyStream
	DispatcherId() uint64
	SetDispatcherId(value uint64)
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

func NewGTBulkDataReplyStreamWithCallback(callback unsafe.Pointer) GTBulkDataReplyStream {
	instance := getGTBulkDataReplyStreamClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCallback:"), callback)
	return GTBulkDataReplyStreamFromID(rv)
}

func (g GTBulkDataReplyStream) DispatchMessageReplyConnection(message objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dispatchMessage:replyConnection:"), message, connection)
}
func (g GTBulkDataReplyStream) InitWithCallback(callback unsafe.Pointer) GTBulkDataReplyStream {
	rv := objc.SendIfResponds[GTBulkDataReplyStream](g.ID, objc.Sel("initWithCallback:"), callback)
	return rv
}

func (g GTBulkDataReplyStream) DispatcherId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("dispatcherId"))
	return rv
}
func (g GTBulkDataReplyStream) SetDispatcherId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatcherId:"), value)
}
