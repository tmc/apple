// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugInfoRequest] class.
var (
	_GTDebugInfoRequestClass     GTDebugInfoRequestClass
	_GTDebugInfoRequestClassOnce sync.Once
)

func getGTDebugInfoRequestClass() GTDebugInfoRequestClass {
	_GTDebugInfoRequestClassOnce.Do(func() {
		_GTDebugInfoRequestClass = GTDebugInfoRequestClass{class: objc.GetClass("GTDebugInfoRequest")}
	})
	return _GTDebugInfoRequestClass
}

// GetGTDebugInfoRequestClass returns the class object for GTDebugInfoRequest.
func GetGTDebugInfoRequestClass() GTDebugInfoRequestClass {
	return getGTDebugInfoRequestClass()
}

type GTDebugInfoRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugInfoRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugInfoRequestClass) Alloc() GTDebugInfoRequest {
	rv := objc.SendIfResponds[GTDebugInfoRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugInfoRequest.EncodeWithCoder]
//   - [GTDebugInfoRequest.ShowAll]
//   - [GTDebugInfoRequest.SetShowAll]
//   - [GTDebugInfoRequest.Target]
//   - [GTDebugInfoRequest.SetTarget]
//   - [GTDebugInfoRequest.InitWithCoder]
type GTDebugInfoRequest struct {
	objectivec.Object
}

// GTDebugInfoRequestFromID constructs a [GTDebugInfoRequest] from an objc.ID.
func GTDebugInfoRequestFromID(id objc.ID) GTDebugInfoRequest {
	return GTDebugInfoRequest{objectivec.Object{ID: id}}
}

// Ensure GTDebugInfoRequest implements IGTDebugInfoRequest.
var _ IGTDebugInfoRequest = GTDebugInfoRequest{}

// An interface definition for the [GTDebugInfoRequest] class.
//
// # Methods
//
//   - [IGTDebugInfoRequest.EncodeWithCoder]
//   - [IGTDebugInfoRequest.ShowAll]
//   - [IGTDebugInfoRequest.SetShowAll]
//   - [IGTDebugInfoRequest.Target]
//   - [IGTDebugInfoRequest.SetTarget]
//   - [IGTDebugInfoRequest.InitWithCoder]
type IGTDebugInfoRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	ShowAll() bool
	SetShowAll(value bool)
	Target() string
	SetTarget(value string)
	InitWithCoder(coder foundation.INSCoder) GTDebugInfoRequest
}

// Init initializes the instance.
func (g GTDebugInfoRequest) Init() GTDebugInfoRequest {
	rv := objc.SendIfResponds[GTDebugInfoRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugInfoRequest) Autorelease() GTDebugInfoRequest {
	rv := objc.SendIfResponds[GTDebugInfoRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugInfoRequest creates a new GTDebugInfoRequest instance.
func NewGTDebugInfoRequest() GTDebugInfoRequest {
	class := getGTDebugInfoRequestClass()
	rv := objc.SendIfResponds[GTDebugInfoRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugInfoRequestWithCoder(coder objectivec.IObject) GTDebugInfoRequest {
	instance := getGTDebugInfoRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugInfoRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugInfoRequestFromID(rv)
}

func (g GTDebugInfoRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugInfoRequest) InitWithCoder(coder foundation.INSCoder) GTDebugInfoRequest {
	rv := objc.SendIfResponds[GTDebugInfoRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugInfoRequestClass GTDebugInfoRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugInfoRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugInfoRequest) ShowAll() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("showAll"))
	return rv
}
func (g GTDebugInfoRequest) SetShowAll(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShowAll:"), value)
}
func (g GTDebugInfoRequest) Target() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("target"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugInfoRequest) SetTarget(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTarget:"), objc.String(value))
}
