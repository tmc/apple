// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDisplayResponse] class.
var (
	_GTDisplayResponseClass     GTDisplayResponseClass
	_GTDisplayResponseClassOnce sync.Once
)

func getGTDisplayResponseClass() GTDisplayResponseClass {
	_GTDisplayResponseClassOnce.Do(func() {
		_GTDisplayResponseClass = GTDisplayResponseClass{class: objc.GetClass("GTDisplayResponse")}
	})
	return _GTDisplayResponseClass
}

// GetGTDisplayResponseClass returns the class object for GTDisplayResponse.
func GetGTDisplayResponseClass() GTDisplayResponseClass {
	return getGTDisplayResponseClass()
}

type GTDisplayResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDisplayResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDisplayResponseClass) Alloc() GTDisplayResponse {
	rv := objc.SendIfResponds[GTDisplayResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDisplayResponse.EncodeWithCoder]
//   - [GTDisplayResponse.Error]
//   - [GTDisplayResponse.SetError]
//   - [GTDisplayResponse.RequestID]
//   - [GTDisplayResponse.SetRequestID]
//   - [GTDisplayResponse.InitWithCoder]
//   - [GTDisplayResponse.InitWithID]
type GTDisplayResponse struct {
	objectivec.Object
}

// GTDisplayResponseFromID constructs a [GTDisplayResponse] from an objc.ID.
func GTDisplayResponseFromID(id objc.ID) GTDisplayResponse {
	return GTDisplayResponse{objectivec.Object{ID: id}}
}

// Ensure GTDisplayResponse implements IGTDisplayResponse.
var _ IGTDisplayResponse = GTDisplayResponse{}

// An interface definition for the [GTDisplayResponse] class.
//
// # Methods
//
//   - [IGTDisplayResponse.EncodeWithCoder]
//   - [IGTDisplayResponse.Error]
//   - [IGTDisplayResponse.SetError]
//   - [IGTDisplayResponse.RequestID]
//   - [IGTDisplayResponse.SetRequestID]
//   - [IGTDisplayResponse.InitWithCoder]
//   - [IGTDisplayResponse.InitWithID]
type IGTDisplayResponse interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Error() foundation.NSError
	SetError(value foundation.NSError)
	RequestID() uint64
	SetRequestID(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTDisplayResponse
	InitWithID(id uint64) GTDisplayResponse
}

// Init initializes the instance.
func (g GTDisplayResponse) Init() GTDisplayResponse {
	rv := objc.SendIfResponds[GTDisplayResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDisplayResponse) Autorelease() GTDisplayResponse {
	rv := objc.SendIfResponds[GTDisplayResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDisplayResponse creates a new GTDisplayResponse instance.
func NewGTDisplayResponse() GTDisplayResponse {
	class := getGTDisplayResponseClass()
	rv := objc.SendIfResponds[GTDisplayResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDisplayResponseWithCoder(coder objectivec.IObject) GTDisplayResponse {
	instance := getGTDisplayResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDisplayResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDisplayResponseFromID(rv)
}

func NewGTDisplayResponseWithID(id uint64) GTDisplayResponse {
	instance := getGTDisplayResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDisplayResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithID:"), id)
	return GTDisplayResponseFromID(rv)
}

func (g GTDisplayResponse) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDisplayResponse) InitWithCoder(coder foundation.INSCoder) GTDisplayResponse {
	rv := objc.SendIfResponds[GTDisplayResponse](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTDisplayResponse) InitWithID(id uint64) GTDisplayResponse {
	rv := objc.SendIfResponds[GTDisplayResponse](g.ID, objc.Sel("initWithID:"), id)
	return rv
}

func (_GTDisplayResponseClass GTDisplayResponseClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDisplayResponseClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDisplayResponse) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (g GTDisplayResponse) SetError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}
func (g GTDisplayResponse) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTDisplayResponse) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
