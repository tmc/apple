// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugListRequest] class.
var (
	_GTDebugListRequestClass     GTDebugListRequestClass
	_GTDebugListRequestClassOnce sync.Once
)

func getGTDebugListRequestClass() GTDebugListRequestClass {
	_GTDebugListRequestClassOnce.Do(func() {
		_GTDebugListRequestClass = GTDebugListRequestClass{class: objc.GetClass("GTDebugListRequest")}
	})
	return _GTDebugListRequestClass
}

// GetGTDebugListRequestClass returns the class object for GTDebugListRequest.
func GetGTDebugListRequestClass() GTDebugListRequestClass {
	return getGTDebugListRequestClass()
}

type GTDebugListRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugListRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugListRequestClass) Alloc() GTDebugListRequest {
	rv := objc.SendIfResponds[GTDebugListRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugListRequest.EncodeWithCoder]
//   - [GTDebugListRequest.Limit]
//   - [GTDebugListRequest.SetLimit]
//   - [GTDebugListRequest.Offset]
//   - [GTDebugListRequest.SetOffset]
//   - [GTDebugListRequest.InitWithCoder]
type GTDebugListRequest struct {
	objectivec.Object
}

// GTDebugListRequestFromID constructs a [GTDebugListRequest] from an objc.ID.
func GTDebugListRequestFromID(id objc.ID) GTDebugListRequest {
	return GTDebugListRequest{objectivec.Object{ID: id}}
}

// Ensure GTDebugListRequest implements IGTDebugListRequest.
var _ IGTDebugListRequest = GTDebugListRequest{}

// An interface definition for the [GTDebugListRequest] class.
//
// # Methods
//
//   - [IGTDebugListRequest.EncodeWithCoder]
//   - [IGTDebugListRequest.Limit]
//   - [IGTDebugListRequest.SetLimit]
//   - [IGTDebugListRequest.Offset]
//   - [IGTDebugListRequest.SetOffset]
//   - [IGTDebugListRequest.InitWithCoder]
type IGTDebugListRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Limit() uint64
	SetLimit(value uint64)
	Offset() uint64
	SetOffset(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTDebugListRequest
}

// Init initializes the instance.
func (g GTDebugListRequest) Init() GTDebugListRequest {
	rv := objc.SendIfResponds[GTDebugListRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugListRequest) Autorelease() GTDebugListRequest {
	rv := objc.SendIfResponds[GTDebugListRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugListRequest creates a new GTDebugListRequest instance.
func NewGTDebugListRequest() GTDebugListRequest {
	class := getGTDebugListRequestClass()
	rv := objc.SendIfResponds[GTDebugListRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugListRequestWithCoder(coder objectivec.IObject) GTDebugListRequest {
	instance := getGTDebugListRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugListRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugListRequestFromID(rv)
}

func (g GTDebugListRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugListRequest) InitWithCoder(coder foundation.INSCoder) GTDebugListRequest {
	rv := objc.SendIfResponds[GTDebugListRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugListRequestClass GTDebugListRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugListRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugListRequest) Limit() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("limit"))
	return rv
}
func (g GTDebugListRequest) SetLimit(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLimit:"), value)
}
func (g GTDebugListRequest) Offset() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("offset"))
	return rv
}
func (g GTDebugListRequest) SetOffset(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOffset:"), value)
}
