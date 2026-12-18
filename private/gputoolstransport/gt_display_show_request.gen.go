// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDisplayShowRequest] class.
var (
	_GTDisplayShowRequestClass     GTDisplayShowRequestClass
	_GTDisplayShowRequestClassOnce sync.Once
)

func getGTDisplayShowRequestClass() GTDisplayShowRequestClass {
	_GTDisplayShowRequestClassOnce.Do(func() {
		_GTDisplayShowRequestClass = GTDisplayShowRequestClass{class: objc.GetClass("GTDisplayShowRequest")}
	})
	return _GTDisplayShowRequestClass
}

// GetGTDisplayShowRequestClass returns the class object for GTDisplayShowRequest.
func GetGTDisplayShowRequestClass() GTDisplayShowRequestClass {
	return getGTDisplayShowRequestClass()
}

type GTDisplayShowRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDisplayShowRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDisplayShowRequestClass) Alloc() GTDisplayShowRequest {
	rv := objc.SendIfResponds[GTDisplayShowRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTDisplayShowRequest struct {
	GTDisplayRequest
}

// GTDisplayShowRequestFromID constructs a [GTDisplayShowRequest] from an objc.ID.
func GTDisplayShowRequestFromID(id objc.ID) GTDisplayShowRequest {
	return GTDisplayShowRequest{GTDisplayRequest: GTDisplayRequestFromID(id)}
}

// Ensure GTDisplayShowRequest implements IGTDisplayShowRequest.
var _ IGTDisplayShowRequest = GTDisplayShowRequest{}

// An interface definition for the [GTDisplayShowRequest] class.
type IGTDisplayShowRequest interface {
	IGTDisplayRequest
}

// Init initializes the instance.
func (g GTDisplayShowRequest) Init() GTDisplayShowRequest {
	rv := objc.SendIfResponds[GTDisplayShowRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDisplayShowRequest) Autorelease() GTDisplayShowRequest {
	rv := objc.SendIfResponds[GTDisplayShowRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDisplayShowRequest creates a new GTDisplayShowRequest instance.
func NewGTDisplayShowRequest() GTDisplayShowRequest {
	class := getGTDisplayShowRequestClass()
	rv := objc.SendIfResponds[GTDisplayShowRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDisplayShowRequestWithCoder(coder objectivec.IObject) GTDisplayShowRequest {
	instance := getGTDisplayShowRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDisplayShowRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDisplayShowRequestFromID(rv)
}
