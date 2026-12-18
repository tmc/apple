// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugFindRequest] class.
var (
	_GTDebugFindRequestClass     GTDebugFindRequestClass
	_GTDebugFindRequestClassOnce sync.Once
)

func getGTDebugFindRequestClass() GTDebugFindRequestClass {
	_GTDebugFindRequestClassOnce.Do(func() {
		_GTDebugFindRequestClass = GTDebugFindRequestClass{class: objc.GetClass("GTDebugFindRequest")}
	})
	return _GTDebugFindRequestClass
}

// GetGTDebugFindRequestClass returns the class object for GTDebugFindRequest.
func GetGTDebugFindRequestClass() GTDebugFindRequestClass {
	return getGTDebugFindRequestClass()
}

type GTDebugFindRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugFindRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugFindRequestClass) Alloc() GTDebugFindRequest {
	rv := objc.SendIfResponds[GTDebugFindRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugFindRequest.EncodeWithCoder]
//   - [GTDebugFindRequest.Limit]
//   - [GTDebugFindRequest.SetLimit]
//   - [GTDebugFindRequest.Query]
//   - [GTDebugFindRequest.SetQuery]
//   - [GTDebugFindRequest.InitWithCoder]
type GTDebugFindRequest struct {
	objectivec.Object
}

// GTDebugFindRequestFromID constructs a [GTDebugFindRequest] from an objc.ID.
func GTDebugFindRequestFromID(id objc.ID) GTDebugFindRequest {
	return GTDebugFindRequest{objectivec.Object{ID: id}}
}

// Ensure GTDebugFindRequest implements IGTDebugFindRequest.
var _ IGTDebugFindRequest = GTDebugFindRequest{}

// An interface definition for the [GTDebugFindRequest] class.
//
// # Methods
//
//   - [IGTDebugFindRequest.EncodeWithCoder]
//   - [IGTDebugFindRequest.Limit]
//   - [IGTDebugFindRequest.SetLimit]
//   - [IGTDebugFindRequest.Query]
//   - [IGTDebugFindRequest.SetQuery]
//   - [IGTDebugFindRequest.InitWithCoder]
type IGTDebugFindRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Limit() uint64
	SetLimit(value uint64)
	Query() string
	SetQuery(value string)
	InitWithCoder(coder foundation.INSCoder) GTDebugFindRequest
}

// Init initializes the instance.
func (g GTDebugFindRequest) Init() GTDebugFindRequest {
	rv := objc.SendIfResponds[GTDebugFindRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugFindRequest) Autorelease() GTDebugFindRequest {
	rv := objc.SendIfResponds[GTDebugFindRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugFindRequest creates a new GTDebugFindRequest instance.
func NewGTDebugFindRequest() GTDebugFindRequest {
	class := getGTDebugFindRequestClass()
	rv := objc.SendIfResponds[GTDebugFindRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugFindRequestWithCoder(coder objectivec.IObject) GTDebugFindRequest {
	instance := getGTDebugFindRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugFindRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugFindRequestFromID(rv)
}

func (g GTDebugFindRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugFindRequest) InitWithCoder(coder foundation.INSCoder) GTDebugFindRequest {
	rv := objc.SendIfResponds[GTDebugFindRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugFindRequestClass GTDebugFindRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugFindRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugFindRequest) Limit() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("limit"))
	return rv
}
func (g GTDebugFindRequest) SetLimit(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLimit:"), value)
}
func (g GTDebugFindRequest) Query() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("query"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugFindRequest) SetQuery(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setQuery:"), objc.String(value))
}
