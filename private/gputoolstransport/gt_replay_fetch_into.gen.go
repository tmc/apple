// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchInto] class.
var (
	_GTReplayFetchIntoClass     GTReplayFetchIntoClass
	_GTReplayFetchIntoClassOnce sync.Once
)

func getGTReplayFetchIntoClass() GTReplayFetchIntoClass {
	_GTReplayFetchIntoClassOnce.Do(func() {
		_GTReplayFetchIntoClass = GTReplayFetchIntoClass{class: objc.GetClass("GTReplayFetchInto")}
	})
	return _GTReplayFetchIntoClass
}

// GetGTReplayFetchIntoClass returns the class object for GTReplayFetchInto.
func GetGTReplayFetchIntoClass() GTReplayFetchIntoClass {
	return getGTReplayFetchIntoClass()
}

type GTReplayFetchIntoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchIntoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchIntoClass) Alloc() GTReplayFetchInto {
	rv := objc.SendIfResponds[GTReplayFetchInto](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchInto.DispatchUID]
//   - [GTReplayFetchInto.SetDispatchUID]
//   - [GTReplayFetchInto.Dest]
//   - [GTReplayFetchInto.SetDest]
//   - [GTReplayFetchInto.Event]
//   - [GTReplayFetchInto.SetEvent]
type GTReplayFetchInto struct {
	GTReplayRequest
}

// GTReplayFetchIntoFromID constructs a [GTReplayFetchInto] from an objc.ID.
func GTReplayFetchIntoFromID(id objc.ID) GTReplayFetchInto {
	return GTReplayFetchInto{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchInto implements IGTReplayFetchInto.
var _ IGTReplayFetchInto = GTReplayFetchInto{}

// An interface definition for the [GTReplayFetchInto] class.
//
// # Methods
//
//   - [IGTReplayFetchInto.DispatchUID]
//   - [IGTReplayFetchInto.SetDispatchUID]
//   - [IGTReplayFetchInto.Dest]
//   - [IGTReplayFetchInto.SetDest]
//   - [IGTReplayFetchInto.Event]
//   - [IGTReplayFetchInto.SetEvent]
type IGTReplayFetchInto interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	Dest() unsafe.Pointer
	SetDest(value unsafe.Pointer)
	Event() unsafe.Pointer
	SetEvent(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GTReplayFetchInto) Init() GTReplayFetchInto {
	rv := objc.SendIfResponds[GTReplayFetchInto](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchInto) Autorelease() GTReplayFetchInto {
	rv := objc.SendIfResponds[GTReplayFetchInto](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchInto creates a new GTReplayFetchInto instance.
func NewGTReplayFetchInto() GTReplayFetchInto {
	class := getGTReplayFetchIntoClass()
	rv := objc.SendIfResponds[GTReplayFetchInto](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchIntoNoRequestID() GTReplayFetchInto {
	instance := getGTReplayFetchIntoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchIntoFromID(rv)
}

func NewGTReplayFetchIntoWithCoder(coder objectivec.IObject) GTReplayFetchInto {
	instance := getGTReplayFetchIntoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchIntoFromID(rv)
}

func (g GTReplayFetchInto) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayFetchInto) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayFetchInto) Dest() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dest"))
	return rv
}
func (g GTReplayFetchInto) SetDest(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDest:"), value)
}
func (g GTReplayFetchInto) Event() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("event"))
	return rv
}
func (g GTReplayFetchInto) SetEvent(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEvent:"), value)
}
