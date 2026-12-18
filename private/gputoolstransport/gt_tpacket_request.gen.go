// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTpacketRequest] class.
var (
	_GTTpacketRequestClass     GTTpacketRequestClass
	_GTTpacketRequestClassOnce sync.Once
)

func getGTTpacketRequestClass() GTTpacketRequestClass {
	_GTTpacketRequestClassOnce.Do(func() {
		_GTTpacketRequestClass = GTTpacketRequestClass{class: objc.GetClass("GTTpacketRequest")}
	})
	return _GTTpacketRequestClass
}

// GetGTTpacketRequestClass returns the class object for GTTpacketRequest.
func GetGTTpacketRequestClass() GTTpacketRequestClass {
	return getGTTpacketRequestClass()
}

type GTTpacketRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTpacketRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTpacketRequestClass) Alloc() GTTpacketRequest {
	rv := objc.SendIfResponds[GTTpacketRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTpacketRequest.EncodeWithCoder]
//   - [GTTpacketRequest.Label]
//   - [GTTpacketRequest.SetLabel]
//   - [GTTpacketRequest.RequestID]
//   - [GTTpacketRequest.SetRequestID]
//   - [GTTpacketRequest.Requests]
//   - [GTTpacketRequest.SetRequests]
//   - [GTTpacketRequest.Selector]
//   - [GTTpacketRequest.SetSelector]
//   - [GTTpacketRequest.InitWithCoder]
type GTTpacketRequest struct {
	objectivec.Object
}

// GTTpacketRequestFromID constructs a [GTTpacketRequest] from an objc.ID.
func GTTpacketRequestFromID(id objc.ID) GTTpacketRequest {
	return GTTpacketRequest{objectivec.Object{ID: id}}
}

// Ensure GTTpacketRequest implements IGTTpacketRequest.
var _ IGTTpacketRequest = GTTpacketRequest{}

// An interface definition for the [GTTpacketRequest] class.
//
// # Methods
//
//   - [IGTTpacketRequest.EncodeWithCoder]
//   - [IGTTpacketRequest.Label]
//   - [IGTTpacketRequest.SetLabel]
//   - [IGTTpacketRequest.RequestID]
//   - [IGTTpacketRequest.SetRequestID]
//   - [IGTTpacketRequest.Requests]
//   - [IGTTpacketRequest.SetRequests]
//   - [IGTTpacketRequest.Selector]
//   - [IGTTpacketRequest.SetSelector]
//   - [IGTTpacketRequest.InitWithCoder]
type IGTTpacketRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Label() string
	SetLabel(value string)
	RequestID() uint64
	SetRequestID(value uint64)
	Requests() foundation.INSArray
	SetRequests(value foundation.INSArray)
	Selector() string
	SetSelector(value string)
	InitWithCoder(coder foundation.INSCoder) GTTpacketRequest
}

// Init initializes the instance.
func (g GTTpacketRequest) Init() GTTpacketRequest {
	rv := objc.SendIfResponds[GTTpacketRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTpacketRequest) Autorelease() GTTpacketRequest {
	rv := objc.SendIfResponds[GTTpacketRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTpacketRequest creates a new GTTpacketRequest instance.
func NewGTTpacketRequest() GTTpacketRequest {
	class := getGTTpacketRequestClass()
	rv := objc.SendIfResponds[GTTpacketRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTpacketRequestWithCoder(coder objectivec.IObject) GTTpacketRequest {
	instance := getGTTpacketRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTTpacketRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTpacketRequestFromID(rv)
}

func (g GTTpacketRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTTpacketRequest) InitWithCoder(coder foundation.INSCoder) GTTpacketRequest {
	rv := objc.SendIfResponds[GTTpacketRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTTpacketRequestClass GTTpacketRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTTpacketRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTTpacketRequest) Label() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTTpacketRequest) SetLabel(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLabel:"), objc.String(value))
}
func (g GTTpacketRequest) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTTpacketRequest) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
func (g GTTpacketRequest) Requests() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("requests"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTTpacketRequest) SetRequests(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequests:"), value)
}
func (g GTTpacketRequest) Selector() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("selector"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTTpacketRequest) SetSelector(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSelector:"), objc.String(value))
}
