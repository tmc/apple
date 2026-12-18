// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayRequest] class.
var (
	_GTMLReplayRequestClass     GTMLReplayRequestClass
	_GTMLReplayRequestClassOnce sync.Once
)

func getGTMLReplayRequestClass() GTMLReplayRequestClass {
	_GTMLReplayRequestClassOnce.Do(func() {
		_GTMLReplayRequestClass = GTMLReplayRequestClass{class: objc.GetClass("GTMLReplayRequest")}
	})
	return _GTMLReplayRequestClass
}

// GetGTMLReplayRequestClass returns the class object for GTMLReplayRequest.
func GetGTMLReplayRequestClass() GTMLReplayRequestClass {
	return getGTMLReplayRequestClass()
}

type GTMLReplayRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayRequestClass) Alloc() GTMLReplayRequest {
	rv := objc.SendIfResponds[GTMLReplayRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayRequest.EncodeWithCoder]
//   - [GTMLReplayRequest.RequestId]
//   - [GTMLReplayRequest.SetRequestId]
//   - [GTMLReplayRequest.InitWithCoder]
//   - [GTMLReplayRequest.Version]
//   - [GTMLReplayRequest.SetVersion]
type GTMLReplayRequest struct {
	objectivec.Object
}

// GTMLReplayRequestFromID constructs a [GTMLReplayRequest] from an objc.ID.
func GTMLReplayRequestFromID(id objc.ID) GTMLReplayRequest {
	return GTMLReplayRequest{objectivec.Object{ID: id}}
}

// Ensure GTMLReplayRequest implements IGTMLReplayRequest.
var _ IGTMLReplayRequest = GTMLReplayRequest{}

// An interface definition for the [GTMLReplayRequest] class.
//
// # Methods
//
//   - [IGTMLReplayRequest.EncodeWithCoder]
//   - [IGTMLReplayRequest.RequestId]
//   - [IGTMLReplayRequest.SetRequestId]
//   - [IGTMLReplayRequest.InitWithCoder]
//   - [IGTMLReplayRequest.Version]
//   - [IGTMLReplayRequest.SetVersion]
type IGTMLReplayRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	RequestId() uint64
	SetRequestId(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTMLReplayRequest
	Version() uint64
	SetVersion(value uint64)
}

// Init initializes the instance.
func (g GTMLReplayRequest) Init() GTMLReplayRequest {
	rv := objc.SendIfResponds[GTMLReplayRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayRequest) Autorelease() GTMLReplayRequest {
	rv := objc.SendIfResponds[GTMLReplayRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayRequest creates a new GTMLReplayRequest instance.
func NewGTMLReplayRequest() GTMLReplayRequest {
	class := getGTMLReplayRequestClass()
	rv := objc.SendIfResponds[GTMLReplayRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayRequestWithCoder(coder objectivec.IObject) GTMLReplayRequest {
	instance := getGTMLReplayRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayRequestFromID(rv)
}

func (g GTMLReplayRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTMLReplayRequest) InitWithCoder(coder foundation.INSCoder) GTMLReplayRequest {
	rv := objc.SendIfResponds[GTMLReplayRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTMLReplayRequestClass GTMLReplayRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTMLReplayRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTMLReplayRequestClass GTMLReplayRequestClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMLReplayRequestClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTMLReplayRequest) RequestId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestId"))
	return rv
}
func (g GTMLReplayRequest) SetRequestId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestId:"), value)
}
func (g GTMLReplayRequest) Version() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("version"))
	return rv
}
func (g GTMLReplayRequest) SetVersion(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setVersion:"), value)
}
