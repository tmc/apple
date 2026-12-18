// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDisplayRequest] class.
var (
	_GTDisplayRequestClass     GTDisplayRequestClass
	_GTDisplayRequestClassOnce sync.Once
)

func getGTDisplayRequestClass() GTDisplayRequestClass {
	_GTDisplayRequestClassOnce.Do(func() {
		_GTDisplayRequestClass = GTDisplayRequestClass{class: objc.GetClass("GTDisplayRequest")}
	})
	return _GTDisplayRequestClass
}

// GetGTDisplayRequestClass returns the class object for GTDisplayRequest.
func GetGTDisplayRequestClass() GTDisplayRequestClass {
	return getGTDisplayRequestClass()
}

type GTDisplayRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDisplayRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDisplayRequestClass) Alloc() GTDisplayRequest {
	rv := objc.SendIfResponds[GTDisplayRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDisplayRequest.EncodeWithCoder]
//   - [GTDisplayRequest.RequestID]
//   - [GTDisplayRequest.SetRequestID]
//   - [GTDisplayRequest.InitWithCoder]
type GTDisplayRequest struct {
	objectivec.Object
}

// GTDisplayRequestFromID constructs a [GTDisplayRequest] from an objc.ID.
func GTDisplayRequestFromID(id objc.ID) GTDisplayRequest {
	return GTDisplayRequest{objectivec.Object{ID: id}}
}

// Ensure GTDisplayRequest implements IGTDisplayRequest.
var _ IGTDisplayRequest = GTDisplayRequest{}

// An interface definition for the [GTDisplayRequest] class.
//
// # Methods
//
//   - [IGTDisplayRequest.EncodeWithCoder]
//   - [IGTDisplayRequest.RequestID]
//   - [IGTDisplayRequest.SetRequestID]
//   - [IGTDisplayRequest.InitWithCoder]
type IGTDisplayRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	RequestID() uint64
	SetRequestID(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTDisplayRequest
}

// Init initializes the instance.
func (g GTDisplayRequest) Init() GTDisplayRequest {
	rv := objc.SendIfResponds[GTDisplayRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDisplayRequest) Autorelease() GTDisplayRequest {
	rv := objc.SendIfResponds[GTDisplayRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDisplayRequest creates a new GTDisplayRequest instance.
func NewGTDisplayRequest() GTDisplayRequest {
	class := getGTDisplayRequestClass()
	rv := objc.SendIfResponds[GTDisplayRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDisplayRequestWithCoder(coder objectivec.IObject) GTDisplayRequest {
	instance := getGTDisplayRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDisplayRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDisplayRequestFromID(rv)
}

func (g GTDisplayRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDisplayRequest) InitWithCoder(coder foundation.INSCoder) GTDisplayRequest {
	rv := objc.SendIfResponds[GTDisplayRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDisplayRequestClass GTDisplayRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDisplayRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDisplayRequest) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTDisplayRequest) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
