// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureRequest] class.
var (
	_GTCaptureRequestClass     GTCaptureRequestClass
	_GTCaptureRequestClassOnce sync.Once
)

func getGTCaptureRequestClass() GTCaptureRequestClass {
	_GTCaptureRequestClassOnce.Do(func() {
		_GTCaptureRequestClass = GTCaptureRequestClass{class: objc.GetClass("GTCaptureRequest")}
	})
	return _GTCaptureRequestClass
}

// GetGTCaptureRequestClass returns the class object for GTCaptureRequest.
func GetGTCaptureRequestClass() GTCaptureRequestClass {
	return getGTCaptureRequestClass()
}

type GTCaptureRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureRequestClass) Alloc() GTCaptureRequest {
	rv := objc.SendIfResponds[GTCaptureRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureRequest.EncodeWithCoder]
//   - [GTCaptureRequest.RequestID]
//   - [GTCaptureRequest.InitWithCoder]
//   - [GTCaptureRequest.InitWithRequestID]
type GTCaptureRequest struct {
	objectivec.Object
}

// GTCaptureRequestFromID constructs a [GTCaptureRequest] from an objc.ID.
func GTCaptureRequestFromID(id objc.ID) GTCaptureRequest {
	return GTCaptureRequest{objectivec.Object{ID: id}}
}

// Ensure GTCaptureRequest implements IGTCaptureRequest.
var _ IGTCaptureRequest = GTCaptureRequest{}

// An interface definition for the [GTCaptureRequest] class.
//
// # Methods
//
//   - [IGTCaptureRequest.EncodeWithCoder]
//   - [IGTCaptureRequest.RequestID]
//   - [IGTCaptureRequest.InitWithCoder]
//   - [IGTCaptureRequest.InitWithRequestID]
type IGTCaptureRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	RequestID() uint64
	InitWithCoder(coder foundation.INSCoder) GTCaptureRequest
	InitWithRequestID(id uint64) GTCaptureRequest
}

// Init initializes the instance.
func (g GTCaptureRequest) Init() GTCaptureRequest {
	rv := objc.SendIfResponds[GTCaptureRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureRequest) Autorelease() GTCaptureRequest {
	rv := objc.SendIfResponds[GTCaptureRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureRequest creates a new GTCaptureRequest instance.
func NewGTCaptureRequest() GTCaptureRequest {
	class := getGTCaptureRequestClass()
	rv := objc.SendIfResponds[GTCaptureRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureRequestWithCoder(coder objectivec.IObject) GTCaptureRequest {
	instance := getGTCaptureRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureRequestFromID(rv)
}

func NewGTCaptureRequestWithRequestID(id uint64) GTCaptureRequest {
	instance := getGTCaptureRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequestID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequestID:"), id)
	return GTCaptureRequestFromID(rv)
}

func (g GTCaptureRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCaptureRequest) InitWithCoder(coder foundation.INSCoder) GTCaptureRequest {
	rv := objc.SendIfResponds[GTCaptureRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTCaptureRequest) InitWithRequestID(id uint64) GTCaptureRequest {
	rv := objc.SendIfResponds[GTCaptureRequest](g.ID, objc.Sel("initWithRequestID:"), id)
	return rv
}

func (_GTCaptureRequestClass GTCaptureRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCaptureRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCaptureRequest) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
