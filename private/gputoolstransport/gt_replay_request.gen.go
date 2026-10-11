// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayRequest] class.
var (
	_GTReplayRequestClass     GTReplayRequestClass
	_GTReplayRequestClassOnce sync.Once
)

func getGTReplayRequestClass() GTReplayRequestClass {
	_GTReplayRequestClassOnce.Do(func() {
		_GTReplayRequestClass = GTReplayRequestClass{class: objc.GetClass("GTReplayRequest")}
	})
	return _GTReplayRequestClass
}

// GetGTReplayRequestClass returns the class object for GTReplayRequest.
func GetGTReplayRequestClass() GTReplayRequestClass {
	return getGTReplayRequestClass()
}

type GTReplayRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayRequestClass) Alloc() GTReplayRequest {
	rv := objc.SendIfResponds[GTReplayRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayRequest.EncodeWithCoder]
//   - [GTReplayRequest.DecodeXPCOnlyObjects]
//   - [GTReplayRequest.EncodeXPCOnlyObjects]
//   - [GTReplayRequest.InitWithCoder]
//   - [GTReplayRequest.InitNoRequestID]
//   - [GTReplayRequest.RequestID]
//   - [GTReplayRequest.SetRequestID]
type GTReplayRequest struct {
	objectivec.Object
}

// GTReplayRequestFromID constructs a [GTReplayRequest] from an objc.ID.
func GTReplayRequestFromID(id objc.ID) GTReplayRequest {
	return GTReplayRequest{objectivec.Object{ID: id}}
}

// Ensure GTReplayRequest implements IGTReplayRequest.
var _ IGTReplayRequest = GTReplayRequest{}

// An interface definition for the [GTReplayRequest] class.
//
// # Methods
//
//   - [IGTReplayRequest.EncodeWithCoder]
//   - [IGTReplayRequest.DecodeXPCOnlyObjects]
//   - [IGTReplayRequest.EncodeXPCOnlyObjects]
//   - [IGTReplayRequest.InitWithCoder]
//   - [IGTReplayRequest.InitNoRequestID]
//   - [IGTReplayRequest.RequestID]
//   - [IGTReplayRequest.SetRequestID]
type IGTReplayRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	DecodeXPCOnlyObjects(objects objectivec.IObject)
	EncodeXPCOnlyObjects(objects objectivec.IObject)
	InitWithCoder(coder foundation.INSCoder) GTReplayRequest
	InitNoRequestID() GTReplayRequest
	RequestID() uint64
	SetRequestID(value uint64)
}

// Init initializes the instance.
func (g GTReplayRequest) Init() GTReplayRequest {
	rv := objc.SendIfResponds[GTReplayRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayRequest) Autorelease() GTReplayRequest {
	rv := objc.SendIfResponds[GTReplayRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayRequest creates a new GTReplayRequest instance.
func NewGTReplayRequest() GTReplayRequest {
	class := getGTReplayRequestClass()
	rv := objc.SendIfResponds[GTReplayRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayRequestNoRequestID() GTReplayRequest {
	instance := getGTReplayRequestClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayRequestFromID(rv)
}

func NewGTReplayRequestWithCoder(coder objectivec.IObject) GTReplayRequest {
	instance := getGTReplayRequestClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayRequestFromID(rv)
}

func (g GTReplayRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTReplayRequest) DecodeXPCOnlyObjects(objects objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("decodeXPCOnlyObjects:"), objects)
}
func (g GTReplayRequest) EncodeXPCOnlyObjects(objects objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeXPCOnlyObjects:"), objects)
}
func (g GTReplayRequest) InitWithCoder(coder foundation.INSCoder) GTReplayRequest {
	rv := objc.SendIfResponds[GTReplayRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTReplayRequest) InitNoRequestID() GTReplayRequest {
	rv := objc.SendIfResponds[GTReplayRequest](g.ID, objc.Sel("initNoRequestID"))
	return rv
}

func (_GTReplayRequestClass GTReplayRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTReplayRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTReplayRequest) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTReplayRequest) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
