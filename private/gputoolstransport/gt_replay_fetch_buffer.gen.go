// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchBuffer] class.
var (
	_GTReplayFetchBufferClass     GTReplayFetchBufferClass
	_GTReplayFetchBufferClassOnce sync.Once
)

func getGTReplayFetchBufferClass() GTReplayFetchBufferClass {
	_GTReplayFetchBufferClassOnce.Do(func() {
		_GTReplayFetchBufferClass = GTReplayFetchBufferClass{class: objc.GetClass("GTReplayFetchBuffer")}
	})
	return _GTReplayFetchBufferClass
}

// GetGTReplayFetchBufferClass returns the class object for GTReplayFetchBuffer.
func GetGTReplayFetchBufferClass() GTReplayFetchBufferClass {
	return getGTReplayFetchBufferClass()
}

type GTReplayFetchBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchBufferClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchBufferClass) Alloc() GTReplayFetchBuffer {
	rv := objc.SendIfResponds[GTReplayFetchBuffer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchBuffer.DispatchUID]
//   - [GTReplayFetchBuffer.SetDispatchUID]
//   - [GTReplayFetchBuffer.StreamRef]
//   - [GTReplayFetchBuffer.SetStreamRef]
//   - [GTReplayFetchBuffer.Range]
//   - [GTReplayFetchBuffer.SetRange]
type GTReplayFetchBuffer struct {
	GTReplayRequest
}

// GTReplayFetchBufferFromID constructs a [GTReplayFetchBuffer] from an objc.ID.
func GTReplayFetchBufferFromID(id objc.ID) GTReplayFetchBuffer {
	return GTReplayFetchBuffer{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchBuffer implements IGTReplayFetchBuffer.
var _ IGTReplayFetchBuffer = GTReplayFetchBuffer{}

// An interface definition for the [GTReplayFetchBuffer] class.
//
// # Methods
//
//   - [IGTReplayFetchBuffer.DispatchUID]
//   - [IGTReplayFetchBuffer.SetDispatchUID]
//   - [IGTReplayFetchBuffer.StreamRef]
//   - [IGTReplayFetchBuffer.SetStreamRef]
//   - [IGTReplayFetchBuffer.Range]
//   - [IGTReplayFetchBuffer.SetRange]
type IGTReplayFetchBuffer interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	StreamRef() uint64
	SetStreamRef(value uint64)
	Range() unsafe.Pointer
	SetRange(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GTReplayFetchBuffer) Init() GTReplayFetchBuffer {
	rv := objc.SendIfResponds[GTReplayFetchBuffer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchBuffer) Autorelease() GTReplayFetchBuffer {
	rv := objc.SendIfResponds[GTReplayFetchBuffer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchBuffer creates a new GTReplayFetchBuffer instance.
func NewGTReplayFetchBuffer() GTReplayFetchBuffer {
	class := getGTReplayFetchBufferClass()
	rv := objc.SendIfResponds[GTReplayFetchBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchBufferNoRequestID() GTReplayFetchBuffer {
	instance := getGTReplayFetchBufferClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchBufferFromID(rv)
}

func NewGTReplayFetchBufferWithCoder(coder objectivec.IObject) GTReplayFetchBuffer {
	instance := getGTReplayFetchBufferClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchBufferFromID(rv)
}

func (g GTReplayFetchBuffer) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayFetchBuffer) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayFetchBuffer) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayFetchBuffer) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
func (g GTReplayFetchBuffer) Range() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("range"))
	return rv
}
func (g GTReplayFetchBuffer) SetRange(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRange:"), value)
}
