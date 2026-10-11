// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureResponse] class.
var (
	_GTCaptureResponseClass     GTCaptureResponseClass
	_GTCaptureResponseClassOnce sync.Once
)

func getGTCaptureResponseClass() GTCaptureResponseClass {
	_GTCaptureResponseClassOnce.Do(func() {
		_GTCaptureResponseClass = GTCaptureResponseClass{class: objc.GetClass("GTCaptureResponse")}
	})
	return _GTCaptureResponseClass
}

// GetGTCaptureResponseClass returns the class object for GTCaptureResponse.
func GetGTCaptureResponseClass() GTCaptureResponseClass {
	return getGTCaptureResponseClass()
}

type GTCaptureResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureResponseClass) Alloc() GTCaptureResponse {
	rv := objc.SendIfResponds[GTCaptureResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureResponse.EncodeWithCoder]
//   - [GTCaptureResponse.InitWithCoder]
//   - [GTCaptureResponse.Version]
//   - [GTCaptureResponse.SetVersion]
//   - [GTCaptureResponse.RequestID]
//   - [GTCaptureResponse.SetRequestID]
//   - [GTCaptureResponse.Data]
//   - [GTCaptureResponse.SetData]
//   - [GTCaptureResponse.Error]
//   - [GTCaptureResponse.SetError]
type GTCaptureResponse struct {
	objectivec.Object
}

// GTCaptureResponseFromID constructs a [GTCaptureResponse] from an objc.ID.
func GTCaptureResponseFromID(id objc.ID) GTCaptureResponse {
	return GTCaptureResponse{objectivec.Object{ID: id}}
}

// Ensure GTCaptureResponse implements IGTCaptureResponse.
var _ IGTCaptureResponse = GTCaptureResponse{}

// An interface definition for the [GTCaptureResponse] class.
//
// # Methods
//
//   - [IGTCaptureResponse.EncodeWithCoder]
//   - [IGTCaptureResponse.InitWithCoder]
//   - [IGTCaptureResponse.Version]
//   - [IGTCaptureResponse.SetVersion]
//   - [IGTCaptureResponse.RequestID]
//   - [IGTCaptureResponse.SetRequestID]
//   - [IGTCaptureResponse.Data]
//   - [IGTCaptureResponse.SetData]
//   - [IGTCaptureResponse.Error]
//   - [IGTCaptureResponse.SetError]
type IGTCaptureResponse interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) GTCaptureResponse
	Version() unsafe.Pointer
	SetVersion(value unsafe.Pointer)
	RequestID() uint64
	SetRequestID(value uint64)
	Data() foundation.NSData
	SetData(value foundation.NSData)
	Error() foundation.NSError
	SetError(value foundation.NSError)
}

// Init initializes the instance.
func (g GTCaptureResponse) Init() GTCaptureResponse {
	rv := objc.SendIfResponds[GTCaptureResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureResponse) Autorelease() GTCaptureResponse {
	rv := objc.SendIfResponds[GTCaptureResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureResponse creates a new GTCaptureResponse instance.
func NewGTCaptureResponse() GTCaptureResponse {
	class := getGTCaptureResponseClass()
	rv := objc.SendIfResponds[GTCaptureResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureResponseWithCoder(coder objectivec.IObject) GTCaptureResponse {
	instance := getGTCaptureResponseClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureResponseFromID(rv)
}

func (g GTCaptureResponse) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCaptureResponse) InitWithCoder(coder foundation.INSCoder) GTCaptureResponse {
	rv := objc.SendIfResponds[GTCaptureResponse](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCaptureResponseClass GTCaptureResponseClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCaptureResponseClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCaptureResponse) Version() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("version"))
	return rv
}
func (g GTCaptureResponse) SetVersion(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setVersion:"), value)
}
func (g GTCaptureResponse) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTCaptureResponse) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
func (g GTCaptureResponse) Data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTCaptureResponse) SetData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setData:"), value)
}
func (g GTCaptureResponse) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (g GTCaptureResponse) SetError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}
