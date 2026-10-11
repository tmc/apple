// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayRaytraceRequest] class.
var (
	_GTReplayRaytraceRequestClass     GTReplayRaytraceRequestClass
	_GTReplayRaytraceRequestClassOnce sync.Once
)

func getGTReplayRaytraceRequestClass() GTReplayRaytraceRequestClass {
	_GTReplayRaytraceRequestClassOnce.Do(func() {
		_GTReplayRaytraceRequestClass = GTReplayRaytraceRequestClass{class: objc.GetClass("GTReplayRaytraceRequest")}
	})
	return _GTReplayRaytraceRequestClass
}

// GetGTReplayRaytraceRequestClass returns the class object for GTReplayRaytraceRequest.
func GetGTReplayRaytraceRequestClass() GTReplayRaytraceRequestClass {
	return getGTReplayRaytraceRequestClass()
}

type GTReplayRaytraceRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayRaytraceRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayRaytraceRequestClass) Alloc() GTReplayRaytraceRequest {
	rv := objc.SendIfResponds[GTReplayRaytraceRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayRaytraceRequest.DispatchUID]
//   - [GTReplayRaytraceRequest.SetDispatchUID]
//   - [GTReplayRaytraceRequest.StreamRef]
//   - [GTReplayRaytraceRequest.SetStreamRef]
//   - [GTReplayRaytraceRequest.StreamHandler]
//   - [GTReplayRaytraceRequest.SetStreamHandler]
type GTReplayRaytraceRequest struct {
	GTReplayRequest
}

// GTReplayRaytraceRequestFromID constructs a [GTReplayRaytraceRequest] from an objc.ID.
func GTReplayRaytraceRequestFromID(id objc.ID) GTReplayRaytraceRequest {
	return GTReplayRaytraceRequest{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayRaytraceRequest implements IGTReplayRaytraceRequest.
var _ IGTReplayRaytraceRequest = GTReplayRaytraceRequest{}

// An interface definition for the [GTReplayRaytraceRequest] class.
//
// # Methods
//
//   - [IGTReplayRaytraceRequest.DispatchUID]
//   - [IGTReplayRaytraceRequest.SetDispatchUID]
//   - [IGTReplayRaytraceRequest.StreamRef]
//   - [IGTReplayRaytraceRequest.SetStreamRef]
//   - [IGTReplayRaytraceRequest.StreamHandler]
//   - [IGTReplayRaytraceRequest.SetStreamHandler]
type IGTReplayRaytraceRequest interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	StreamRef() uint64
	SetStreamRef(value uint64)
	StreamHandler() unsafe.Pointer
	SetStreamHandler(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GTReplayRaytraceRequest) Init() GTReplayRaytraceRequest {
	rv := objc.SendIfResponds[GTReplayRaytraceRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayRaytraceRequest) Autorelease() GTReplayRaytraceRequest {
	rv := objc.SendIfResponds[GTReplayRaytraceRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayRaytraceRequest creates a new GTReplayRaytraceRequest instance.
func NewGTReplayRaytraceRequest() GTReplayRaytraceRequest {
	class := getGTReplayRaytraceRequestClass()
	rv := objc.SendIfResponds[GTReplayRaytraceRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayRaytraceRequestNoRequestID() GTReplayRaytraceRequest {
	instance := getGTReplayRaytraceRequestClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayRaytraceRequestFromID(rv)
}

func NewGTReplayRaytraceRequestWithCoder(coder objectivec.IObject) GTReplayRaytraceRequest {
	instance := getGTReplayRaytraceRequestClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayRaytraceRequestFromID(rv)
}

func (g GTReplayRaytraceRequest) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayRaytraceRequest) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayRaytraceRequest) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayRaytraceRequest) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
func (g GTReplayRaytraceRequest) StreamHandler() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("streamHandler"))
	return rv
}
func (g GTReplayRaytraceRequest) SetStreamHandler(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamHandler:"), value)
}
