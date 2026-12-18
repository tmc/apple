// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayFetchInputsResponse] class.
var (
	_GTMLReplayFetchInputsResponseClass     GTMLReplayFetchInputsResponseClass
	_GTMLReplayFetchInputsResponseClassOnce sync.Once
)

func getGTMLReplayFetchInputsResponseClass() GTMLReplayFetchInputsResponseClass {
	_GTMLReplayFetchInputsResponseClassOnce.Do(func() {
		_GTMLReplayFetchInputsResponseClass = GTMLReplayFetchInputsResponseClass{class: objc.GetClass("GTMLReplayFetchInputsResponse")}
	})
	return _GTMLReplayFetchInputsResponseClass
}

// GetGTMLReplayFetchInputsResponseClass returns the class object for GTMLReplayFetchInputsResponse.
func GetGTMLReplayFetchInputsResponseClass() GTMLReplayFetchInputsResponseClass {
	return getGTMLReplayFetchInputsResponseClass()
}

type GTMLReplayFetchInputsResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayFetchInputsResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayFetchInputsResponseClass) Alloc() GTMLReplayFetchInputsResponse {
	rv := objc.SendIfResponds[GTMLReplayFetchInputsResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayFetchInputsResponse.Inputs]
//   - [GTMLReplayFetchInputsResponse.SetInputs]
type GTMLReplayFetchInputsResponse struct {
	GTMLReplayResponse
}

// GTMLReplayFetchInputsResponseFromID constructs a [GTMLReplayFetchInputsResponse] from an objc.ID.
func GTMLReplayFetchInputsResponseFromID(id objc.ID) GTMLReplayFetchInputsResponse {
	return GTMLReplayFetchInputsResponse{GTMLReplayResponse: GTMLReplayResponseFromID(id)}
}

// Ensure GTMLReplayFetchInputsResponse implements IGTMLReplayFetchInputsResponse.
var _ IGTMLReplayFetchInputsResponse = GTMLReplayFetchInputsResponse{}

// An interface definition for the [GTMLReplayFetchInputsResponse] class.
//
// # Methods
//
//   - [IGTMLReplayFetchInputsResponse.Inputs]
//   - [IGTMLReplayFetchInputsResponse.SetInputs]
type IGTMLReplayFetchInputsResponse interface {
	IGTMLReplayResponse

	// Topic: Methods

	Inputs() foundation.INSArray
	SetInputs(value foundation.INSArray)
}

// Init initializes the instance.
func (g GTMLReplayFetchInputsResponse) Init() GTMLReplayFetchInputsResponse {
	rv := objc.SendIfResponds[GTMLReplayFetchInputsResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayFetchInputsResponse) Autorelease() GTMLReplayFetchInputsResponse {
	rv := objc.SendIfResponds[GTMLReplayFetchInputsResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayFetchInputsResponse creates a new GTMLReplayFetchInputsResponse instance.
func NewGTMLReplayFetchInputsResponse() GTMLReplayFetchInputsResponse {
	class := getGTMLReplayFetchInputsResponseClass()
	rv := objc.SendIfResponds[GTMLReplayFetchInputsResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayFetchInputsResponseWithCoder(coder objectivec.IObject) GTMLReplayFetchInputsResponse {
	instance := getGTMLReplayFetchInputsResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchInputsResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayFetchInputsResponseFromID(rv)
}

func NewGTMLReplayFetchInputsResponseWithRequest(request objectivec.IObject) GTMLReplayFetchInputsResponse {
	instance := getGTMLReplayFetchInputsResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequest:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchInputsResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequest:"), request)
	return GTMLReplayFetchInputsResponseFromID(rv)
}

func (g GTMLReplayFetchInputsResponse) Inputs() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("inputs"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMLReplayFetchInputsResponse) SetInputs(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInputs:"), value)
}
