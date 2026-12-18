// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDisplayUpdateTerminationRequest] class.
var (
	_GTDisplayUpdateTerminationRequestClass     GTDisplayUpdateTerminationRequestClass
	_GTDisplayUpdateTerminationRequestClassOnce sync.Once
)

func getGTDisplayUpdateTerminationRequestClass() GTDisplayUpdateTerminationRequestClass {
	_GTDisplayUpdateTerminationRequestClassOnce.Do(func() {
		_GTDisplayUpdateTerminationRequestClass = GTDisplayUpdateTerminationRequestClass{class: objc.GetClass("GTDisplayUpdateTerminationRequest")}
	})
	return _GTDisplayUpdateTerminationRequestClass
}

// GetGTDisplayUpdateTerminationRequestClass returns the class object for GTDisplayUpdateTerminationRequest.
func GetGTDisplayUpdateTerminationRequestClass() GTDisplayUpdateTerminationRequestClass {
	return getGTDisplayUpdateTerminationRequestClass()
}

type GTDisplayUpdateTerminationRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDisplayUpdateTerminationRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDisplayUpdateTerminationRequestClass) Alloc() GTDisplayUpdateTerminationRequest {
	rv := objc.SendIfResponds[GTDisplayUpdateTerminationRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDisplayUpdateTerminationRequest.Connection]
//   - [GTDisplayUpdateTerminationRequest.SetConnection]
//   - [GTDisplayUpdateTerminationRequest.Path]
//   - [GTDisplayUpdateTerminationRequest.SetPath]
type GTDisplayUpdateTerminationRequest struct {
	GTDisplayUpdateRequest
}

// GTDisplayUpdateTerminationRequestFromID constructs a [GTDisplayUpdateTerminationRequest] from an objc.ID.
func GTDisplayUpdateTerminationRequestFromID(id objc.ID) GTDisplayUpdateTerminationRequest {
	return GTDisplayUpdateTerminationRequest{GTDisplayUpdateRequest: GTDisplayUpdateRequestFromID(id)}
}

// Ensure GTDisplayUpdateTerminationRequest implements IGTDisplayUpdateTerminationRequest.
var _ IGTDisplayUpdateTerminationRequest = GTDisplayUpdateTerminationRequest{}

// An interface definition for the [GTDisplayUpdateTerminationRequest] class.
//
// # Methods
//
//   - [IGTDisplayUpdateTerminationRequest.Connection]
//   - [IGTDisplayUpdateTerminationRequest.SetConnection]
//   - [IGTDisplayUpdateTerminationRequest.Path]
//   - [IGTDisplayUpdateTerminationRequest.SetPath]
type IGTDisplayUpdateTerminationRequest interface {
	IGTDisplayUpdateRequest

	// Topic: Methods

	Connection() objectivec.Object
	SetConnection(value objectivec.Object)
	Path() objectivec.Object
	SetPath(value objectivec.Object)
}

// Init initializes the instance.
func (g GTDisplayUpdateTerminationRequest) Init() GTDisplayUpdateTerminationRequest {
	rv := objc.SendIfResponds[GTDisplayUpdateTerminationRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDisplayUpdateTerminationRequest) Autorelease() GTDisplayUpdateTerminationRequest {
	rv := objc.SendIfResponds[GTDisplayUpdateTerminationRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDisplayUpdateTerminationRequest creates a new GTDisplayUpdateTerminationRequest instance.
func NewGTDisplayUpdateTerminationRequest() GTDisplayUpdateTerminationRequest {
	class := getGTDisplayUpdateTerminationRequestClass()
	rv := objc.SendIfResponds[GTDisplayUpdateTerminationRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDisplayUpdateTerminationRequestWithCoder(coder objectivec.IObject) GTDisplayUpdateTerminationRequest {
	instance := getGTDisplayUpdateTerminationRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDisplayUpdateTerminationRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDisplayUpdateTerminationRequestFromID(rv)
}

func (g GTDisplayUpdateTerminationRequest) Connection() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("connection"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTDisplayUpdateTerminationRequest) SetConnection(value objectivec.Object) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setConnection:"), value)
}
func (g GTDisplayUpdateTerminationRequest) Path() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("path"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTDisplayUpdateTerminationRequest) SetPath(value objectivec.Object) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPath:"), value)
}
