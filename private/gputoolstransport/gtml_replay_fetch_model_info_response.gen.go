// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayFetchModelInfoResponse] class.
var (
	_GTMLReplayFetchModelInfoResponseClass     GTMLReplayFetchModelInfoResponseClass
	_GTMLReplayFetchModelInfoResponseClassOnce sync.Once
)

func getGTMLReplayFetchModelInfoResponseClass() GTMLReplayFetchModelInfoResponseClass {
	_GTMLReplayFetchModelInfoResponseClassOnce.Do(func() {
		_GTMLReplayFetchModelInfoResponseClass = GTMLReplayFetchModelInfoResponseClass{class: objc.GetClass("GTMLReplayFetchModelInfoResponse")}
	})
	return _GTMLReplayFetchModelInfoResponseClass
}

// GetGTMLReplayFetchModelInfoResponseClass returns the class object for GTMLReplayFetchModelInfoResponse.
func GetGTMLReplayFetchModelInfoResponseClass() GTMLReplayFetchModelInfoResponseClass {
	return getGTMLReplayFetchModelInfoResponseClass()
}

type GTMLReplayFetchModelInfoResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayFetchModelInfoResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayFetchModelInfoResponseClass) Alloc() GTMLReplayFetchModelInfoResponse {
	rv := objc.SendIfResponds[GTMLReplayFetchModelInfoResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayFetchModelInfoResponse.ModelInfo]
//   - [GTMLReplayFetchModelInfoResponse.SetModelInfo]
type GTMLReplayFetchModelInfoResponse struct {
	GTMLReplayResponse
}

// GTMLReplayFetchModelInfoResponseFromID constructs a [GTMLReplayFetchModelInfoResponse] from an objc.ID.
func GTMLReplayFetchModelInfoResponseFromID(id objc.ID) GTMLReplayFetchModelInfoResponse {
	return GTMLReplayFetchModelInfoResponse{GTMLReplayResponse: GTMLReplayResponseFromID(id)}
}

// Ensure GTMLReplayFetchModelInfoResponse implements IGTMLReplayFetchModelInfoResponse.
var _ IGTMLReplayFetchModelInfoResponse = GTMLReplayFetchModelInfoResponse{}

// An interface definition for the [GTMLReplayFetchModelInfoResponse] class.
//
// # Methods
//
//   - [IGTMLReplayFetchModelInfoResponse.ModelInfo]
//   - [IGTMLReplayFetchModelInfoResponse.SetModelInfo]
type IGTMLReplayFetchModelInfoResponse interface {
	IGTMLReplayResponse

	// Topic: Methods

	ModelInfo() IGTMLReplayModelInfo
	SetModelInfo(value IGTMLReplayModelInfo)
}

// Init initializes the instance.
func (g GTMLReplayFetchModelInfoResponse) Init() GTMLReplayFetchModelInfoResponse {
	rv := objc.SendIfResponds[GTMLReplayFetchModelInfoResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayFetchModelInfoResponse) Autorelease() GTMLReplayFetchModelInfoResponse {
	rv := objc.SendIfResponds[GTMLReplayFetchModelInfoResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayFetchModelInfoResponse creates a new GTMLReplayFetchModelInfoResponse instance.
func NewGTMLReplayFetchModelInfoResponse() GTMLReplayFetchModelInfoResponse {
	class := getGTMLReplayFetchModelInfoResponseClass()
	rv := objc.SendIfResponds[GTMLReplayFetchModelInfoResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayFetchModelInfoResponseWithCoder(coder objectivec.IObject) GTMLReplayFetchModelInfoResponse {
	instance := getGTMLReplayFetchModelInfoResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchModelInfoResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayFetchModelInfoResponseFromID(rv)
}

func NewGTMLReplayFetchModelInfoResponseWithRequest(request objectivec.IObject) GTMLReplayFetchModelInfoResponse {
	instance := getGTMLReplayFetchModelInfoResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequest:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchModelInfoResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequest:"), request)
	return GTMLReplayFetchModelInfoResponseFromID(rv)
}

func (g GTMLReplayFetchModelInfoResponse) ModelInfo() IGTMLReplayModelInfo {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("modelInfo"))
	return GTMLReplayModelInfoFromID(objc.ID(rv))
}
func (g GTMLReplayFetchModelInfoResponse) SetModelInfo(value IGTMLReplayModelInfo) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setModelInfo:"), value)
}
