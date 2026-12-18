// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDisplayUpdateOverlaysRequest] class.
var (
	_GTDisplayUpdateOverlaysRequestClass     GTDisplayUpdateOverlaysRequestClass
	_GTDisplayUpdateOverlaysRequestClassOnce sync.Once
)

func getGTDisplayUpdateOverlaysRequestClass() GTDisplayUpdateOverlaysRequestClass {
	_GTDisplayUpdateOverlaysRequestClassOnce.Do(func() {
		_GTDisplayUpdateOverlaysRequestClass = GTDisplayUpdateOverlaysRequestClass{class: objc.GetClass("GTDisplayUpdateOverlaysRequest")}
	})
	return _GTDisplayUpdateOverlaysRequestClass
}

// GetGTDisplayUpdateOverlaysRequestClass returns the class object for GTDisplayUpdateOverlaysRequest.
func GetGTDisplayUpdateOverlaysRequestClass() GTDisplayUpdateOverlaysRequestClass {
	return getGTDisplayUpdateOverlaysRequestClass()
}

type GTDisplayUpdateOverlaysRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDisplayUpdateOverlaysRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDisplayUpdateOverlaysRequestClass) Alloc() GTDisplayUpdateOverlaysRequest {
	rv := objc.SendIfResponds[GTDisplayUpdateOverlaysRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDisplayUpdateOverlaysRequest.Overlays]
//   - [GTDisplayUpdateOverlaysRequest.SetOverlays]
type GTDisplayUpdateOverlaysRequest struct {
	GTDisplayUpdateRequest
}

// GTDisplayUpdateOverlaysRequestFromID constructs a [GTDisplayUpdateOverlaysRequest] from an objc.ID.
func GTDisplayUpdateOverlaysRequestFromID(id objc.ID) GTDisplayUpdateOverlaysRequest {
	return GTDisplayUpdateOverlaysRequest{GTDisplayUpdateRequest: GTDisplayUpdateRequestFromID(id)}
}

// Ensure GTDisplayUpdateOverlaysRequest implements IGTDisplayUpdateOverlaysRequest.
var _ IGTDisplayUpdateOverlaysRequest = GTDisplayUpdateOverlaysRequest{}

// An interface definition for the [GTDisplayUpdateOverlaysRequest] class.
//
// # Methods
//
//   - [IGTDisplayUpdateOverlaysRequest.Overlays]
//   - [IGTDisplayUpdateOverlaysRequest.SetOverlays]
type IGTDisplayUpdateOverlaysRequest interface {
	IGTDisplayUpdateRequest

	// Topic: Methods

	Overlays() uint64
	SetOverlays(value uint64)
}

// Init initializes the instance.
func (g GTDisplayUpdateOverlaysRequest) Init() GTDisplayUpdateOverlaysRequest {
	rv := objc.SendIfResponds[GTDisplayUpdateOverlaysRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDisplayUpdateOverlaysRequest) Autorelease() GTDisplayUpdateOverlaysRequest {
	rv := objc.SendIfResponds[GTDisplayUpdateOverlaysRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDisplayUpdateOverlaysRequest creates a new GTDisplayUpdateOverlaysRequest instance.
func NewGTDisplayUpdateOverlaysRequest() GTDisplayUpdateOverlaysRequest {
	class := getGTDisplayUpdateOverlaysRequestClass()
	rv := objc.SendIfResponds[GTDisplayUpdateOverlaysRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDisplayUpdateOverlaysRequestWithCoder(coder objectivec.IObject) GTDisplayUpdateOverlaysRequest {
	instance := getGTDisplayUpdateOverlaysRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDisplayUpdateOverlaysRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDisplayUpdateOverlaysRequestFromID(rv)
}

func (g GTDisplayUpdateOverlaysRequest) Overlays() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("overlays"))
	return rv
}
func (g GTDisplayUpdateOverlaysRequest) SetOverlays(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOverlays:"), value)
}
