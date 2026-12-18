// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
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
//   - [GTReplayRaytraceRequest.SetStreamHandler]
//   - [GTReplayRaytraceRequest.StreamRef]
//   - [GTReplayRaytraceRequest.SetStreamRef]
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
//   - [IGTReplayRaytraceRequest.SetStreamHandler]
//   - [IGTReplayRaytraceRequest.StreamRef]
//   - [IGTReplayRaytraceRequest.SetStreamRef]
type IGTReplayRaytraceRequest interface {
	IGTReplayRequest

	// Topic: Methods

	SetStreamHandler(handler VoidHandler)
	StreamRef() uint64
	SetStreamRef(value uint64)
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayRaytraceRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayRaytraceRequestFromID(rv)
}

func NewGTReplayRaytraceRequestWithCoder(coder objectivec.IObject) GTReplayRaytraceRequest {
	instance := getGTReplayRaytraceRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayRaytraceRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayRaytraceRequestFromID(rv)
}

func (g GTReplayRaytraceRequest) SetStreamHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamHandler:"), _block0)
}

func (g GTReplayRaytraceRequest) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayRaytraceRequest) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}

// SetStreamHandlerSync is a synchronous wrapper around [GTReplayRaytraceRequest.SetStreamHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTReplayRaytraceRequest) SetStreamHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetStreamHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
