// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDisplayUpdateRequest] class.
var (
	_GTDisplayUpdateRequestClass     GTDisplayUpdateRequestClass
	_GTDisplayUpdateRequestClassOnce sync.Once
)

func getGTDisplayUpdateRequestClass() GTDisplayUpdateRequestClass {
	_GTDisplayUpdateRequestClassOnce.Do(func() {
		_GTDisplayUpdateRequestClass = GTDisplayUpdateRequestClass{class: objc.GetClass("GTDisplayUpdateRequest")}
	})
	return _GTDisplayUpdateRequestClass
}

// GetGTDisplayUpdateRequestClass returns the class object for GTDisplayUpdateRequest.
func GetGTDisplayUpdateRequestClass() GTDisplayUpdateRequestClass {
	return getGTDisplayUpdateRequestClass()
}

type GTDisplayUpdateRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDisplayUpdateRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDisplayUpdateRequestClass) Alloc() GTDisplayUpdateRequest {
	rv := objc.SendIfResponds[GTDisplayUpdateRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTDisplayUpdateRequest struct {
	GTDisplayRequest
}

// GTDisplayUpdateRequestFromID constructs a [GTDisplayUpdateRequest] from an objc.ID.
func GTDisplayUpdateRequestFromID(id objc.ID) GTDisplayUpdateRequest {
	return GTDisplayUpdateRequest{GTDisplayRequest: GTDisplayRequestFromID(id)}
}

// Ensure GTDisplayUpdateRequest implements IGTDisplayUpdateRequest.
var _ IGTDisplayUpdateRequest = GTDisplayUpdateRequest{}

// An interface definition for the [GTDisplayUpdateRequest] class.
type IGTDisplayUpdateRequest interface {
	IGTDisplayRequest
}

// Init initializes the instance.
func (g GTDisplayUpdateRequest) Init() GTDisplayUpdateRequest {
	rv := objc.SendIfResponds[GTDisplayUpdateRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDisplayUpdateRequest) Autorelease() GTDisplayUpdateRequest {
	rv := objc.SendIfResponds[GTDisplayUpdateRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDisplayUpdateRequest creates a new GTDisplayUpdateRequest instance.
func NewGTDisplayUpdateRequest() GTDisplayUpdateRequest {
	class := getGTDisplayUpdateRequestClass()
	rv := objc.SendIfResponds[GTDisplayUpdateRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDisplayUpdateRequestWithCoder(coder objectivec.IObject) GTDisplayUpdateRequest {
	instance := getGTDisplayUpdateRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDisplayUpdateRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDisplayUpdateRequestFromID(rv)
}
