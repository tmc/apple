// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryRequest] class.
var (
	_GTTelemetryRequestClass     GTTelemetryRequestClass
	_GTTelemetryRequestClassOnce sync.Once
)

func getGTTelemetryRequestClass() GTTelemetryRequestClass {
	_GTTelemetryRequestClassOnce.Do(func() {
		_GTTelemetryRequestClass = GTTelemetryRequestClass{class: objc.GetClass("GTTelemetryRequest")}
	})
	return _GTTelemetryRequestClass
}

// GetGTTelemetryRequestClass returns the class object for GTTelemetryRequest.
func GetGTTelemetryRequestClass() GTTelemetryRequestClass {
	return getGTTelemetryRequestClass()
}

type GTTelemetryRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryRequestClass) Alloc() GTTelemetryRequest {
	rv := objc.SendIfResponds[GTTelemetryRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTelemetryRequest.EncodeWithCoder]
//   - [GTTelemetryRequest.RequestID]
//   - [GTTelemetryRequest.SetRequestID]
//   - [GTTelemetryRequest.InitNoRequestID]
//   - [GTTelemetryRequest.InitWithCoder]
type GTTelemetryRequest struct {
	objectivec.Object
}

// GTTelemetryRequestFromID constructs a [GTTelemetryRequest] from an objc.ID.
func GTTelemetryRequestFromID(id objc.ID) GTTelemetryRequest {
	return GTTelemetryRequest{objectivec.Object{ID: id}}
}

// Ensure GTTelemetryRequest implements IGTTelemetryRequest.
var _ IGTTelemetryRequest = GTTelemetryRequest{}

// An interface definition for the [GTTelemetryRequest] class.
//
// # Methods
//
//   - [IGTTelemetryRequest.EncodeWithCoder]
//   - [IGTTelemetryRequest.RequestID]
//   - [IGTTelemetryRequest.SetRequestID]
//   - [IGTTelemetryRequest.InitNoRequestID]
//   - [IGTTelemetryRequest.InitWithCoder]
type IGTTelemetryRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	RequestID() uint64
	SetRequestID(value uint64)
	InitNoRequestID() GTTelemetryRequest
	InitWithCoder(coder foundation.INSCoder) GTTelemetryRequest
}

// Init initializes the instance.
func (g GTTelemetryRequest) Init() GTTelemetryRequest {
	rv := objc.SendIfResponds[GTTelemetryRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryRequest) Autorelease() GTTelemetryRequest {
	rv := objc.SendIfResponds[GTTelemetryRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryRequest creates a new GTTelemetryRequest instance.
func NewGTTelemetryRequest() GTTelemetryRequest {
	class := getGTTelemetryRequestClass()
	rv := objc.SendIfResponds[GTTelemetryRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryRequestNoRequestID() GTTelemetryRequest {
	instance := getGTTelemetryRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTTelemetryRequestFromID(rv)
}

func NewGTTelemetryRequestWithCoder(coder objectivec.IObject) GTTelemetryRequest {
	instance := getGTTelemetryRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTelemetryRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTelemetryRequestFromID(rv)
}

func (g GTTelemetryRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTTelemetryRequest) InitNoRequestID() GTTelemetryRequest {
	rv := objc.SendIfResponds[GTTelemetryRequest](g.ID, objc.Sel("initNoRequestID"))
	return rv
}
func (g GTTelemetryRequest) InitWithCoder(coder foundation.INSCoder) GTTelemetryRequest {
	rv := objc.SendIfResponds[GTTelemetryRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTTelemetryRequestClass GTTelemetryRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTTelemetryRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTTelemetryRequest) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTTelemetryRequest) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
