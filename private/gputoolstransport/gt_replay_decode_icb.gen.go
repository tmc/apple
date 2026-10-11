// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayDecodeICB] class.
var (
	_GTReplayDecodeICBClass     GTReplayDecodeICBClass
	_GTReplayDecodeICBClassOnce sync.Once
)

func getGTReplayDecodeICBClass() GTReplayDecodeICBClass {
	_GTReplayDecodeICBClassOnce.Do(func() {
		_GTReplayDecodeICBClass = GTReplayDecodeICBClass{class: objc.GetClass("GTReplayDecodeICB")}
	})
	return _GTReplayDecodeICBClass
}

// GetGTReplayDecodeICBClass returns the class object for GTReplayDecodeICB.
func GetGTReplayDecodeICBClass() GTReplayDecodeICBClass {
	return getGTReplayDecodeICBClass()
}

type GTReplayDecodeICBClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayDecodeICBClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayDecodeICBClass) Alloc() GTReplayDecodeICB {
	rv := objc.SendIfResponds[GTReplayDecodeICB](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayDecodeICB.DispatchUID]
//   - [GTReplayDecodeICB.SetDispatchUID]
//   - [GTReplayDecodeICB.StreamRef]
//   - [GTReplayDecodeICB.SetStreamRef]
type GTReplayDecodeICB struct {
	GTReplayRequest
}

// GTReplayDecodeICBFromID constructs a [GTReplayDecodeICB] from an objc.ID.
func GTReplayDecodeICBFromID(id objc.ID) GTReplayDecodeICB {
	return GTReplayDecodeICB{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayDecodeICB implements IGTReplayDecodeICB.
var _ IGTReplayDecodeICB = GTReplayDecodeICB{}

// An interface definition for the [GTReplayDecodeICB] class.
//
// # Methods
//
//   - [IGTReplayDecodeICB.DispatchUID]
//   - [IGTReplayDecodeICB.SetDispatchUID]
//   - [IGTReplayDecodeICB.StreamRef]
//   - [IGTReplayDecodeICB.SetStreamRef]
type IGTReplayDecodeICB interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	StreamRef() uint64
	SetStreamRef(value uint64)
}

// Init initializes the instance.
func (g GTReplayDecodeICB) Init() GTReplayDecodeICB {
	rv := objc.SendIfResponds[GTReplayDecodeICB](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayDecodeICB) Autorelease() GTReplayDecodeICB {
	rv := objc.SendIfResponds[GTReplayDecodeICB](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayDecodeICB creates a new GTReplayDecodeICB instance.
func NewGTReplayDecodeICB() GTReplayDecodeICB {
	class := getGTReplayDecodeICBClass()
	rv := objc.SendIfResponds[GTReplayDecodeICB](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayDecodeICBNoRequestID() GTReplayDecodeICB {
	instance := getGTReplayDecodeICBClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayDecodeICBFromID(rv)
}

func NewGTReplayDecodeICBWithCoder(coder objectivec.IObject) GTReplayDecodeICB {
	instance := getGTReplayDecodeICBClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayDecodeICBFromID(rv)
}

func (g GTReplayDecodeICB) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayDecodeICB) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayDecodeICB) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayDecodeICB) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
