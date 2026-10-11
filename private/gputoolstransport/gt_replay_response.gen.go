// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayResponse] class.
var (
	_GTReplayResponseClass     GTReplayResponseClass
	_GTReplayResponseClassOnce sync.Once
)

func getGTReplayResponseClass() GTReplayResponseClass {
	_GTReplayResponseClassOnce.Do(func() {
		_GTReplayResponseClass = GTReplayResponseClass{class: objc.GetClass("GTReplayResponse")}
	})
	return _GTReplayResponseClass
}

// GetGTReplayResponseClass returns the class object for GTReplayResponse.
func GetGTReplayResponseClass() GTReplayResponseClass {
	return getGTReplayResponseClass()
}

type GTReplayResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayResponseClass) Alloc() GTReplayResponse {
	rv := objc.SendIfResponds[GTReplayResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayResponse.EncodeWithCoder]
//   - [GTReplayResponse.InitWithCoder]
//   - [GTReplayResponse.Version]
//   - [GTReplayResponse.SetVersion]
//   - [GTReplayResponse.RequestID]
//   - [GTReplayResponse.SetRequestID]
//   - [GTReplayResponse.Data]
//   - [GTReplayResponse.SetData]
//   - [GTReplayResponse.Error]
//   - [GTReplayResponse.SetError]
type GTReplayResponse struct {
	objectivec.Object
}

// GTReplayResponseFromID constructs a [GTReplayResponse] from an objc.ID.
func GTReplayResponseFromID(id objc.ID) GTReplayResponse {
	return GTReplayResponse{objectivec.Object{ID: id}}
}

// Ensure GTReplayResponse implements IGTReplayResponse.
var _ IGTReplayResponse = GTReplayResponse{}

// An interface definition for the [GTReplayResponse] class.
//
// # Methods
//
//   - [IGTReplayResponse.EncodeWithCoder]
//   - [IGTReplayResponse.InitWithCoder]
//   - [IGTReplayResponse.Version]
//   - [IGTReplayResponse.SetVersion]
//   - [IGTReplayResponse.RequestID]
//   - [IGTReplayResponse.SetRequestID]
//   - [IGTReplayResponse.Data]
//   - [IGTReplayResponse.SetData]
//   - [IGTReplayResponse.Error]
//   - [IGTReplayResponse.SetError]
type IGTReplayResponse interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) GTReplayResponse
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
func (g GTReplayResponse) Init() GTReplayResponse {
	rv := objc.SendIfResponds[GTReplayResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayResponse) Autorelease() GTReplayResponse {
	rv := objc.SendIfResponds[GTReplayResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayResponse creates a new GTReplayResponse instance.
func NewGTReplayResponse() GTReplayResponse {
	class := getGTReplayResponseClass()
	rv := objc.SendIfResponds[GTReplayResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayResponseWithCoder(coder objectivec.IObject) GTReplayResponse {
	instance := getGTReplayResponseClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayResponseFromID(rv)
}

func (g GTReplayResponse) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTReplayResponse) InitWithCoder(coder foundation.INSCoder) GTReplayResponse {
	rv := objc.SendIfResponds[GTReplayResponse](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTReplayResponseClass GTReplayResponseClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTReplayResponseClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTReplayResponse) Version() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("version"))
	return rv
}
func (g GTReplayResponse) SetVersion(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setVersion:"), value)
}
func (g GTReplayResponse) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTReplayResponse) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
func (g GTReplayResponse) Data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTReplayResponse) SetData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setData:"), value)
}
func (g GTReplayResponse) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (g GTReplayResponse) SetError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}
