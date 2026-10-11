// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTelemetryResponse] class.
var (
	_GTTelemetryResponseClass     GTTelemetryResponseClass
	_GTTelemetryResponseClassOnce sync.Once
)

func getGTTelemetryResponseClass() GTTelemetryResponseClass {
	_GTTelemetryResponseClassOnce.Do(func() {
		_GTTelemetryResponseClass = GTTelemetryResponseClass{class: objc.GetClass("GTTelemetryResponse")}
	})
	return _GTTelemetryResponseClass
}

// GetGTTelemetryResponseClass returns the class object for GTTelemetryResponse.
func GetGTTelemetryResponseClass() GTTelemetryResponseClass {
	return getGTTelemetryResponseClass()
}

type GTTelemetryResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTelemetryResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTelemetryResponseClass) Alloc() GTTelemetryResponse {
	rv := objc.SendIfResponds[GTTelemetryResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTelemetryResponse.EncodeWithCoder]
//   - [GTTelemetryResponse.InitWithCoder]
//   - [GTTelemetryResponse.Version]
//   - [GTTelemetryResponse.SetVersion]
//   - [GTTelemetryResponse.RequestID]
//   - [GTTelemetryResponse.SetRequestID]
//   - [GTTelemetryResponse.Data]
//   - [GTTelemetryResponse.SetData]
//   - [GTTelemetryResponse.Error]
//   - [GTTelemetryResponse.SetError]
type GTTelemetryResponse struct {
	objectivec.Object
}

// GTTelemetryResponseFromID constructs a [GTTelemetryResponse] from an objc.ID.
func GTTelemetryResponseFromID(id objc.ID) GTTelemetryResponse {
	return GTTelemetryResponse{objectivec.Object{ID: id}}
}

// Ensure GTTelemetryResponse implements IGTTelemetryResponse.
var _ IGTTelemetryResponse = GTTelemetryResponse{}

// An interface definition for the [GTTelemetryResponse] class.
//
// # Methods
//
//   - [IGTTelemetryResponse.EncodeWithCoder]
//   - [IGTTelemetryResponse.InitWithCoder]
//   - [IGTTelemetryResponse.Version]
//   - [IGTTelemetryResponse.SetVersion]
//   - [IGTTelemetryResponse.RequestID]
//   - [IGTTelemetryResponse.SetRequestID]
//   - [IGTTelemetryResponse.Data]
//   - [IGTTelemetryResponse.SetData]
//   - [IGTTelemetryResponse.Error]
//   - [IGTTelemetryResponse.SetError]
type IGTTelemetryResponse interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) GTTelemetryResponse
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
func (g GTTelemetryResponse) Init() GTTelemetryResponse {
	rv := objc.SendIfResponds[GTTelemetryResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTelemetryResponse) Autorelease() GTTelemetryResponse {
	rv := objc.SendIfResponds[GTTelemetryResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTelemetryResponse creates a new GTTelemetryResponse instance.
func NewGTTelemetryResponse() GTTelemetryResponse {
	class := getGTTelemetryResponseClass()
	rv := objc.SendIfResponds[GTTelemetryResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTelemetryResponseWithCoder(coder objectivec.IObject) GTTelemetryResponse {
	instance := getGTTelemetryResponseClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTelemetryResponseFromID(rv)
}

func (g GTTelemetryResponse) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTTelemetryResponse) InitWithCoder(coder foundation.INSCoder) GTTelemetryResponse {
	rv := objc.SendIfResponds[GTTelemetryResponse](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTTelemetryResponseClass GTTelemetryResponseClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTTelemetryResponseClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTTelemetryResponse) Version() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("version"))
	return rv
}
func (g GTTelemetryResponse) SetVersion(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setVersion:"), value)
}
func (g GTTelemetryResponse) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTTelemetryResponse) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
func (g GTTelemetryResponse) Data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTTelemetryResponse) SetData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setData:"), value)
}
func (g GTTelemetryResponse) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (g GTTelemetryResponse) SetError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}
