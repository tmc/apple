// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayResponseStream] class.
var (
	_GTReplayResponseStreamClass     GTReplayResponseStreamClass
	_GTReplayResponseStreamClassOnce sync.Once
)

func getGTReplayResponseStreamClass() GTReplayResponseStreamClass {
	_GTReplayResponseStreamClassOnce.Do(func() {
		_GTReplayResponseStreamClass = GTReplayResponseStreamClass{class: objc.GetClass("GTReplayResponseStream")}
	})
	return _GTReplayResponseStreamClass
}

// GetGTReplayResponseStreamClass returns the class object for GTReplayResponseStream.
func GetGTReplayResponseStreamClass() GTReplayResponseStreamClass {
	return getGTReplayResponseStreamClass()
}

type GTReplayResponseStreamClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayResponseStreamClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayResponseStreamClass) Alloc() GTReplayResponseStream {
	rv := objc.SendIfResponds[GTReplayResponseStream](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayResponseStream.State]
//   - [GTReplayResponseStream.SetState]
//   - [GTReplayResponseStream.InitWithState]
type GTReplayResponseStream struct {
	GTReplayResponse
}

// GTReplayResponseStreamFromID constructs a [GTReplayResponseStream] from an objc.ID.
func GTReplayResponseStreamFromID(id objc.ID) GTReplayResponseStream {
	return GTReplayResponseStream{GTReplayResponse: GTReplayResponseFromID(id)}
}

// Ensure GTReplayResponseStream implements IGTReplayResponseStream.
var _ IGTReplayResponseStream = GTReplayResponseStream{}

// An interface definition for the [GTReplayResponseStream] class.
//
// # Methods
//
//   - [IGTReplayResponseStream.State]
//   - [IGTReplayResponseStream.SetState]
//   - [IGTReplayResponseStream.InitWithState]
type IGTReplayResponseStream interface {
	IGTReplayResponse

	// Topic: Methods

	State() uint32
	SetState(value uint32)
	InitWithState(state uint32) GTReplayResponseStream
}

// Init initializes the instance.
func (g GTReplayResponseStream) Init() GTReplayResponseStream {
	rv := objc.SendIfResponds[GTReplayResponseStream](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayResponseStream) Autorelease() GTReplayResponseStream {
	rv := objc.SendIfResponds[GTReplayResponseStream](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayResponseStream creates a new GTReplayResponseStream instance.
func NewGTReplayResponseStream() GTReplayResponseStream {
	class := getGTReplayResponseStreamClass()
	rv := objc.SendIfResponds[GTReplayResponseStream](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayResponseStreamWithCoder(coder objectivec.IObject) GTReplayResponseStream {
	instance := getGTReplayResponseStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayResponseStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayResponseStreamFromID(rv)
}

func NewGTReplayResponseStreamWithState(state uint32) GTReplayResponseStream {
	instance := getGTReplayResponseStreamClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithState:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayResponseStream{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithState:"), state)
	return GTReplayResponseStreamFromID(rv)
}

func (g GTReplayResponseStream) InitWithState(state uint32) GTReplayResponseStream {
	rv := objc.SendIfResponds[GTReplayResponseStream](g.ID, objc.Sel("initWithState:"), state)
	return rv
}

func (g GTReplayResponseStream) State() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("state"))
	return rv
}
func (g GTReplayResponseStream) SetState(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setState:"), value)
}
