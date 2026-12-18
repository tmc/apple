// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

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
//   - [GTReplayFetchBuffer.Range]
//   - [GTReplayFetchBuffer.SetRange]
//   - [GTReplayFetchBuffer.StreamRef]
//   - [GTReplayFetchBuffer.SetStreamRef]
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
//   - [IGTReplayFetchBuffer.Range]
//   - [IGTReplayFetchBuffer.SetRange]
//   - [IGTReplayFetchBuffer.StreamRef]
//   - [IGTReplayFetchBuffer.SetStreamRef]
type IGTReplayFetchBuffer interface {
	IGTReplayRequest

	// Topic: Methods

	Range() GTRange
	SetRange(value GTRange)
	StreamRef() uint64
	SetStreamRef(value uint64)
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchBufferFromID(rv)
}

func NewGTReplayFetchBufferWithCoder(coder objectivec.IObject) GTReplayFetchBuffer {
	instance := getGTReplayFetchBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayFetchBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchBufferFromID(rv)
}

func (g GTReplayFetchBuffer) Range() GTRange {
	rv := objc.SendIfResponds[GTRange](g.ID, objc.Sel("range"))
	return GTRange(rv)
}
func (g GTReplayFetchBuffer) SetRange(value GTRange) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRange:"), value)
}
func (g GTReplayFetchBuffer) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayFetchBuffer) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
