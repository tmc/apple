// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugGoRequest] class.
var (
	_GTDebugGoRequestClass     GTDebugGoRequestClass
	_GTDebugGoRequestClassOnce sync.Once
)

func getGTDebugGoRequestClass() GTDebugGoRequestClass {
	_GTDebugGoRequestClassOnce.Do(func() {
		_GTDebugGoRequestClass = GTDebugGoRequestClass{class: objc.GetClass("GTDebugGoRequest")}
	})
	return _GTDebugGoRequestClass
}

// GetGTDebugGoRequestClass returns the class object for GTDebugGoRequest.
func GetGTDebugGoRequestClass() GTDebugGoRequestClass {
	return getGTDebugGoRequestClass()
}

type GTDebugGoRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugGoRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugGoRequestClass) Alloc() GTDebugGoRequest {
	rv := objc.SendIfResponds[GTDebugGoRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugGoRequest.EncodeWithCoder]
//   - [GTDebugGoRequest.Kind]
//   - [GTDebugGoRequest.SetKind]
//   - [GTDebugGoRequest.LinkType]
//   - [GTDebugGoRequest.SetLinkType]
//   - [GTDebugGoRequest.Url]
//   - [GTDebugGoRequest.SetUrl]
//   - [GTDebugGoRequest.InitWithCoder]
type GTDebugGoRequest struct {
	objectivec.Object
}

// GTDebugGoRequestFromID constructs a [GTDebugGoRequest] from an objc.ID.
func GTDebugGoRequestFromID(id objc.ID) GTDebugGoRequest {
	return GTDebugGoRequest{objectivec.Object{ID: id}}
}

// Ensure GTDebugGoRequest implements IGTDebugGoRequest.
var _ IGTDebugGoRequest = GTDebugGoRequest{}

// An interface definition for the [GTDebugGoRequest] class.
//
// # Methods
//
//   - [IGTDebugGoRequest.EncodeWithCoder]
//   - [IGTDebugGoRequest.Kind]
//   - [IGTDebugGoRequest.SetKind]
//   - [IGTDebugGoRequest.LinkType]
//   - [IGTDebugGoRequest.SetLinkType]
//   - [IGTDebugGoRequest.Url]
//   - [IGTDebugGoRequest.SetUrl]
//   - [IGTDebugGoRequest.InitWithCoder]
type IGTDebugGoRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Kind() int64
	SetKind(value int64)
	LinkType() int32
	SetLinkType(value int32)
	Url() string
	SetUrl(value string)
	InitWithCoder(coder foundation.INSCoder) GTDebugGoRequest
}

// Init initializes the instance.
func (g GTDebugGoRequest) Init() GTDebugGoRequest {
	rv := objc.SendIfResponds[GTDebugGoRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugGoRequest) Autorelease() GTDebugGoRequest {
	rv := objc.SendIfResponds[GTDebugGoRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugGoRequest creates a new GTDebugGoRequest instance.
func NewGTDebugGoRequest() GTDebugGoRequest {
	class := getGTDebugGoRequestClass()
	rv := objc.SendIfResponds[GTDebugGoRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugGoRequestWithCoder(coder objectivec.IObject) GTDebugGoRequest {
	instance := getGTDebugGoRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugGoRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugGoRequestFromID(rv)
}

func (g GTDebugGoRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugGoRequest) InitWithCoder(coder foundation.INSCoder) GTDebugGoRequest {
	rv := objc.SendIfResponds[GTDebugGoRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugGoRequestClass GTDebugGoRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugGoRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugGoRequest) Kind() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("kind"))
	return rv
}
func (g GTDebugGoRequest) SetKind(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setKind:"), value)
}
func (g GTDebugGoRequest) LinkType() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("linkType"))
	return rv
}
func (g GTDebugGoRequest) SetLinkType(value int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLinkType:"), value)
}
func (g GTDebugGoRequest) Url() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("url"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugGoRequest) SetUrl(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUrl:"), objc.String(value))
}
