// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugFetchBufferResponse] class.
var (
	_GTDebugFetchBufferResponseClass     GTDebugFetchBufferResponseClass
	_GTDebugFetchBufferResponseClassOnce sync.Once
)

func getGTDebugFetchBufferResponseClass() GTDebugFetchBufferResponseClass {
	_GTDebugFetchBufferResponseClassOnce.Do(func() {
		_GTDebugFetchBufferResponseClass = GTDebugFetchBufferResponseClass{class: objc.GetClass("GTDebugFetchBufferResponse")}
	})
	return _GTDebugFetchBufferResponseClass
}

// GetGTDebugFetchBufferResponseClass returns the class object for GTDebugFetchBufferResponse.
func GetGTDebugFetchBufferResponseClass() GTDebugFetchBufferResponseClass {
	return getGTDebugFetchBufferResponseClass()
}

type GTDebugFetchBufferResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugFetchBufferResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugFetchBufferResponseClass) Alloc() GTDebugFetchBufferResponse {
	rv := objc.SendIfResponds[GTDebugFetchBufferResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTDebugFetchBufferResponse struct {
	GTDebugFetchResponse
}

// GTDebugFetchBufferResponseFromID constructs a [GTDebugFetchBufferResponse] from an objc.ID.
func GTDebugFetchBufferResponseFromID(id objc.ID) GTDebugFetchBufferResponse {
	return GTDebugFetchBufferResponse{GTDebugFetchResponse: GTDebugFetchResponseFromID(id)}
}

// Ensure GTDebugFetchBufferResponse implements IGTDebugFetchBufferResponse.
var _ IGTDebugFetchBufferResponse = GTDebugFetchBufferResponse{}

// An interface definition for the [GTDebugFetchBufferResponse] class.
type IGTDebugFetchBufferResponse interface {
	IGTDebugFetchResponse
}

// Init initializes the instance.
func (g GTDebugFetchBufferResponse) Init() GTDebugFetchBufferResponse {
	rv := objc.SendIfResponds[GTDebugFetchBufferResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugFetchBufferResponse) Autorelease() GTDebugFetchBufferResponse {
	rv := objc.SendIfResponds[GTDebugFetchBufferResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugFetchBufferResponse creates a new GTDebugFetchBufferResponse instance.
func NewGTDebugFetchBufferResponse() GTDebugFetchBufferResponse {
	class := getGTDebugFetchBufferResponseClass()
	rv := objc.SendIfResponds[GTDebugFetchBufferResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugFetchBufferResponseWithCoder(coder objectivec.IObject) GTDebugFetchBufferResponse {
	instance := getGTDebugFetchBufferResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugFetchBufferResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugFetchBufferResponseFromID(rv)
}
