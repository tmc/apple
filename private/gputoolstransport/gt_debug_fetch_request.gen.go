// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugFetchRequest] class.
var (
	_GTDebugFetchRequestClass     GTDebugFetchRequestClass
	_GTDebugFetchRequestClassOnce sync.Once
)

func getGTDebugFetchRequestClass() GTDebugFetchRequestClass {
	_GTDebugFetchRequestClassOnce.Do(func() {
		_GTDebugFetchRequestClass = GTDebugFetchRequestClass{class: objc.GetClass("GTDebugFetchRequest")}
	})
	return _GTDebugFetchRequestClass
}

// GetGTDebugFetchRequestClass returns the class object for GTDebugFetchRequest.
func GetGTDebugFetchRequestClass() GTDebugFetchRequestClass {
	return getGTDebugFetchRequestClass()
}

type GTDebugFetchRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugFetchRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugFetchRequestClass) Alloc() GTDebugFetchRequest {
	rv := objc.SendIfResponds[GTDebugFetchRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugFetchRequest.EncodeWithCoder]
//   - [GTDebugFetchRequest.Target]
//   - [GTDebugFetchRequest.SetTarget]
//   - [GTDebugFetchRequest.InitWithCoder]
type GTDebugFetchRequest struct {
	objectivec.Object
}

// GTDebugFetchRequestFromID constructs a [GTDebugFetchRequest] from an objc.ID.
func GTDebugFetchRequestFromID(id objc.ID) GTDebugFetchRequest {
	return GTDebugFetchRequest{objectivec.Object{ID: id}}
}

// Ensure GTDebugFetchRequest implements IGTDebugFetchRequest.
var _ IGTDebugFetchRequest = GTDebugFetchRequest{}

// An interface definition for the [GTDebugFetchRequest] class.
//
// # Methods
//
//   - [IGTDebugFetchRequest.EncodeWithCoder]
//   - [IGTDebugFetchRequest.Target]
//   - [IGTDebugFetchRequest.SetTarget]
//   - [IGTDebugFetchRequest.InitWithCoder]
type IGTDebugFetchRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Target() string
	SetTarget(value string)
	InitWithCoder(coder foundation.INSCoder) GTDebugFetchRequest
}

// Init initializes the instance.
func (g GTDebugFetchRequest) Init() GTDebugFetchRequest {
	rv := objc.SendIfResponds[GTDebugFetchRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugFetchRequest) Autorelease() GTDebugFetchRequest {
	rv := objc.SendIfResponds[GTDebugFetchRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugFetchRequest creates a new GTDebugFetchRequest instance.
func NewGTDebugFetchRequest() GTDebugFetchRequest {
	class := getGTDebugFetchRequestClass()
	rv := objc.SendIfResponds[GTDebugFetchRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugFetchRequestWithCoder(coder objectivec.IObject) GTDebugFetchRequest {
	instance := getGTDebugFetchRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugFetchRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugFetchRequestFromID(rv)
}

func (g GTDebugFetchRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugFetchRequest) InitWithCoder(coder foundation.INSCoder) GTDebugFetchRequest {
	rv := objc.SendIfResponds[GTDebugFetchRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugFetchRequestClass GTDebugFetchRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugFetchRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTDebugFetchRequestClass GTDebugFetchRequestClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDebugFetchRequestClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTDebugFetchRequest) Target() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("target"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugFetchRequest) SetTarget(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTarget:"), objc.String(value))
}
