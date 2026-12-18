// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayResponse] class.
var (
	_GTMLReplayResponseClass     GTMLReplayResponseClass
	_GTMLReplayResponseClassOnce sync.Once
)

func getGTMLReplayResponseClass() GTMLReplayResponseClass {
	_GTMLReplayResponseClassOnce.Do(func() {
		_GTMLReplayResponseClass = GTMLReplayResponseClass{class: objc.GetClass("GTMLReplayResponse")}
	})
	return _GTMLReplayResponseClass
}

// GetGTMLReplayResponseClass returns the class object for GTMLReplayResponse.
func GetGTMLReplayResponseClass() GTMLReplayResponseClass {
	return getGTMLReplayResponseClass()
}

type GTMLReplayResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayResponseClass) Alloc() GTMLReplayResponse {
	rv := objc.SendIfResponds[GTMLReplayResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayResponse.EncodeWithCoder]
//   - [GTMLReplayResponse.Error]
//   - [GTMLReplayResponse.SetError]
//   - [GTMLReplayResponse.RequestId]
//   - [GTMLReplayResponse.SetRequestId]
//   - [GTMLReplayResponse.InitWithCoder]
//   - [GTMLReplayResponse.InitWithRequest]
//   - [GTMLReplayResponse.Version]
//   - [GTMLReplayResponse.SetVersion]
type GTMLReplayResponse struct {
	objectivec.Object
}

// GTMLReplayResponseFromID constructs a [GTMLReplayResponse] from an objc.ID.
func GTMLReplayResponseFromID(id objc.ID) GTMLReplayResponse {
	return GTMLReplayResponse{objectivec.Object{ID: id}}
}

// Ensure GTMLReplayResponse implements IGTMLReplayResponse.
var _ IGTMLReplayResponse = GTMLReplayResponse{}

// An interface definition for the [GTMLReplayResponse] class.
//
// # Methods
//
//   - [IGTMLReplayResponse.EncodeWithCoder]
//   - [IGTMLReplayResponse.Error]
//   - [IGTMLReplayResponse.SetError]
//   - [IGTMLReplayResponse.RequestId]
//   - [IGTMLReplayResponse.SetRequestId]
//   - [IGTMLReplayResponse.InitWithCoder]
//   - [IGTMLReplayResponse.InitWithRequest]
//   - [IGTMLReplayResponse.Version]
//   - [IGTMLReplayResponse.SetVersion]
type IGTMLReplayResponse interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Error() foundation.NSError
	SetError(value foundation.NSError)
	RequestId() uint64
	SetRequestId(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTMLReplayResponse
	InitWithRequest(request objectivec.IObject) GTMLReplayResponse
	Version() uint64
	SetVersion(value uint64)
}

// Init initializes the instance.
func (g GTMLReplayResponse) Init() GTMLReplayResponse {
	rv := objc.SendIfResponds[GTMLReplayResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayResponse) Autorelease() GTMLReplayResponse {
	rv := objc.SendIfResponds[GTMLReplayResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayResponse creates a new GTMLReplayResponse instance.
func NewGTMLReplayResponse() GTMLReplayResponse {
	class := getGTMLReplayResponseClass()
	rv := objc.SendIfResponds[GTMLReplayResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayResponseWithCoder(coder objectivec.IObject) GTMLReplayResponse {
	instance := getGTMLReplayResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayResponseFromID(rv)
}

func NewGTMLReplayResponseWithRequest(request objectivec.IObject) GTMLReplayResponse {
	instance := getGTMLReplayResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequest:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequest:"), request)
	return GTMLReplayResponseFromID(rv)
}

func (g GTMLReplayResponse) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTMLReplayResponse) InitWithCoder(coder foundation.INSCoder) GTMLReplayResponse {
	rv := objc.SendIfResponds[GTMLReplayResponse](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTMLReplayResponse) InitWithRequest(request objectivec.IObject) GTMLReplayResponse {
	rv := objc.SendIfResponds[GTMLReplayResponse](g.ID, objc.Sel("initWithRequest:"), request)
	return rv
}

func (_GTMLReplayResponseClass GTMLReplayResponseClass) ResponseToRequest(request objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMLReplayResponseClass.class), objc.Sel("responseToRequest:"), request)
	return objectivec.Object{ID: rv}
}
func (_GTMLReplayResponseClass GTMLReplayResponseClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTMLReplayResponseClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTMLReplayResponseClass GTMLReplayResponseClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMLReplayResponseClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTMLReplayResponse) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (g GTMLReplayResponse) SetError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}
func (g GTMLReplayResponse) RequestId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestId"))
	return rv
}
func (g GTMLReplayResponse) SetRequestId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestId:"), value)
}
func (g GTMLReplayResponse) Version() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("version"))
	return rv
}
func (g GTMLReplayResponse) SetVersion(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setVersion:"), value)
}
