// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayerDisplayRequest] class.
var (
	_GTReplayerDisplayRequestClass     GTReplayerDisplayRequestClass
	_GTReplayerDisplayRequestClassOnce sync.Once
)

func getGTReplayerDisplayRequestClass() GTReplayerDisplayRequestClass {
	_GTReplayerDisplayRequestClassOnce.Do(func() {
		_GTReplayerDisplayRequestClass = GTReplayerDisplayRequestClass{class: objc.GetClass("GTReplayerDisplayRequest")}
	})
	return _GTReplayerDisplayRequestClass
}

// GetGTReplayerDisplayRequestClass returns the class object for GTReplayerDisplayRequest.
func GetGTReplayerDisplayRequestClass() GTReplayerDisplayRequestClass {
	return getGTReplayerDisplayRequestClass()
}

type GTReplayerDisplayRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayerDisplayRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayerDisplayRequestClass) Alloc() GTReplayerDisplayRequest {
	rv := objc.SendIfResponds[GTReplayerDisplayRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayerDisplayRequest.DispatchUID]
//   - [GTReplayerDisplayRequest.SetDispatchUID]
//   - [GTReplayerDisplayRequest.StreamRef]
//   - [GTReplayerDisplayRequest.SetStreamRef]
//   - [GTReplayerDisplayRequest.Index]
//   - [GTReplayerDisplayRequest.SetIndex]
//   - [GTReplayerDisplayRequest.Filters]
//   - [GTReplayerDisplayRequest.SetFilters]
type GTReplayerDisplayRequest struct {
	GTReplayRequest
}

// GTReplayerDisplayRequestFromID constructs a [GTReplayerDisplayRequest] from an objc.ID.
func GTReplayerDisplayRequestFromID(id objc.ID) GTReplayerDisplayRequest {
	return GTReplayerDisplayRequest{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayerDisplayRequest implements IGTReplayerDisplayRequest.
var _ IGTReplayerDisplayRequest = GTReplayerDisplayRequest{}

// An interface definition for the [GTReplayerDisplayRequest] class.
//
// # Methods
//
//   - [IGTReplayerDisplayRequest.DispatchUID]
//   - [IGTReplayerDisplayRequest.SetDispatchUID]
//   - [IGTReplayerDisplayRequest.StreamRef]
//   - [IGTReplayerDisplayRequest.SetStreamRef]
//   - [IGTReplayerDisplayRequest.Index]
//   - [IGTReplayerDisplayRequest.SetIndex]
//   - [IGTReplayerDisplayRequest.Filters]
//   - [IGTReplayerDisplayRequest.SetFilters]
type IGTReplayerDisplayRequest interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	StreamRef() uint64
	SetStreamRef(value uint64)
	Index() uint32
	SetIndex(value uint32)
	Filters() int
	SetFilters(value int)
}

// Init initializes the instance.
func (g GTReplayerDisplayRequest) Init() GTReplayerDisplayRequest {
	rv := objc.SendIfResponds[GTReplayerDisplayRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayerDisplayRequest) Autorelease() GTReplayerDisplayRequest {
	rv := objc.SendIfResponds[GTReplayerDisplayRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayerDisplayRequest creates a new GTReplayerDisplayRequest instance.
func NewGTReplayerDisplayRequest() GTReplayerDisplayRequest {
	class := getGTReplayerDisplayRequestClass()
	rv := objc.SendIfResponds[GTReplayerDisplayRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayerDisplayRequestNoRequestID() GTReplayerDisplayRequest {
	instance := getGTReplayerDisplayRequestClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayerDisplayRequestFromID(rv)
}

func NewGTReplayerDisplayRequestWithCoder(coder objectivec.IObject) GTReplayerDisplayRequest {
	instance := getGTReplayerDisplayRequestClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayerDisplayRequestFromID(rv)
}

func (g GTReplayerDisplayRequest) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayerDisplayRequest) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayerDisplayRequest) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayerDisplayRequest) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
func (g GTReplayerDisplayRequest) Index() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("index"))
	return rv
}
func (g GTReplayerDisplayRequest) SetIndex(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndex:"), value)
}
func (g GTReplayerDisplayRequest) Filters() int {
	rv := objc.SendIfResponds[int](g.ID, objc.Sel("filters"))
	return rv
}
func (g GTReplayerDisplayRequest) SetFilters(value int) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFilters:"), value)
}
