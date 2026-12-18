// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugFetchBufferRequest] class.
var (
	_GTDebugFetchBufferRequestClass     GTDebugFetchBufferRequestClass
	_GTDebugFetchBufferRequestClassOnce sync.Once
)

func getGTDebugFetchBufferRequestClass() GTDebugFetchBufferRequestClass {
	_GTDebugFetchBufferRequestClassOnce.Do(func() {
		_GTDebugFetchBufferRequestClass = GTDebugFetchBufferRequestClass{class: objc.GetClass("GTDebugFetchBufferRequest")}
	})
	return _GTDebugFetchBufferRequestClass
}

// GetGTDebugFetchBufferRequestClass returns the class object for GTDebugFetchBufferRequest.
func GetGTDebugFetchBufferRequestClass() GTDebugFetchBufferRequestClass {
	return getGTDebugFetchBufferRequestClass()
}

type GTDebugFetchBufferRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugFetchBufferRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugFetchBufferRequestClass) Alloc() GTDebugFetchBufferRequest {
	rv := objc.SendIfResponds[GTDebugFetchBufferRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTDebugFetchBufferRequest struct {
	GTDebugFetchRequest
}

// GTDebugFetchBufferRequestFromID constructs a [GTDebugFetchBufferRequest] from an objc.ID.
func GTDebugFetchBufferRequestFromID(id objc.ID) GTDebugFetchBufferRequest {
	return GTDebugFetchBufferRequest{GTDebugFetchRequest: GTDebugFetchRequestFromID(id)}
}

// Ensure GTDebugFetchBufferRequest implements IGTDebugFetchBufferRequest.
var _ IGTDebugFetchBufferRequest = GTDebugFetchBufferRequest{}

// An interface definition for the [GTDebugFetchBufferRequest] class.
type IGTDebugFetchBufferRequest interface {
	IGTDebugFetchRequest
}

// Init initializes the instance.
func (g GTDebugFetchBufferRequest) Init() GTDebugFetchBufferRequest {
	rv := objc.SendIfResponds[GTDebugFetchBufferRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugFetchBufferRequest) Autorelease() GTDebugFetchBufferRequest {
	rv := objc.SendIfResponds[GTDebugFetchBufferRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugFetchBufferRequest creates a new GTDebugFetchBufferRequest instance.
func NewGTDebugFetchBufferRequest() GTDebugFetchBufferRequest {
	class := getGTDebugFetchBufferRequestClass()
	rv := objc.SendIfResponds[GTDebugFetchBufferRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugFetchBufferRequestWithCoder(coder objectivec.IObject) GTDebugFetchBufferRequest {
	instance := getGTDebugFetchBufferRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugFetchBufferRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugFetchBufferRequestFromID(rv)
}
