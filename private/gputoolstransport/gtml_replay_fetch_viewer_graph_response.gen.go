// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayFetchViewerGraphResponse] class.
var (
	_GTMLReplayFetchViewerGraphResponseClass     GTMLReplayFetchViewerGraphResponseClass
	_GTMLReplayFetchViewerGraphResponseClassOnce sync.Once
)

func getGTMLReplayFetchViewerGraphResponseClass() GTMLReplayFetchViewerGraphResponseClass {
	_GTMLReplayFetchViewerGraphResponseClassOnce.Do(func() {
		_GTMLReplayFetchViewerGraphResponseClass = GTMLReplayFetchViewerGraphResponseClass{class: objc.GetClass("GTMLReplayFetchViewerGraphResponse")}
	})
	return _GTMLReplayFetchViewerGraphResponseClass
}

// GetGTMLReplayFetchViewerGraphResponseClass returns the class object for GTMLReplayFetchViewerGraphResponse.
func GetGTMLReplayFetchViewerGraphResponseClass() GTMLReplayFetchViewerGraphResponseClass {
	return getGTMLReplayFetchViewerGraphResponseClass()
}

type GTMLReplayFetchViewerGraphResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayFetchViewerGraphResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayFetchViewerGraphResponseClass) Alloc() GTMLReplayFetchViewerGraphResponse {
	rv := objc.SendIfResponds[GTMLReplayFetchViewerGraphResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayFetchViewerGraphResponse.GraphData]
//   - [GTMLReplayFetchViewerGraphResponse.SetGraphData]
type GTMLReplayFetchViewerGraphResponse struct {
	GTMLReplayResponse
}

// GTMLReplayFetchViewerGraphResponseFromID constructs a [GTMLReplayFetchViewerGraphResponse] from an objc.ID.
func GTMLReplayFetchViewerGraphResponseFromID(id objc.ID) GTMLReplayFetchViewerGraphResponse {
	return GTMLReplayFetchViewerGraphResponse{GTMLReplayResponse: GTMLReplayResponseFromID(id)}
}

// Ensure GTMLReplayFetchViewerGraphResponse implements IGTMLReplayFetchViewerGraphResponse.
var _ IGTMLReplayFetchViewerGraphResponse = GTMLReplayFetchViewerGraphResponse{}

// An interface definition for the [GTMLReplayFetchViewerGraphResponse] class.
//
// # Methods
//
//   - [IGTMLReplayFetchViewerGraphResponse.GraphData]
//   - [IGTMLReplayFetchViewerGraphResponse.SetGraphData]
type IGTMLReplayFetchViewerGraphResponse interface {
	IGTMLReplayResponse

	// Topic: Methods

	GraphData() foundation.NSData
	SetGraphData(value foundation.NSData)
}

// Init initializes the instance.
func (g GTMLReplayFetchViewerGraphResponse) Init() GTMLReplayFetchViewerGraphResponse {
	rv := objc.SendIfResponds[GTMLReplayFetchViewerGraphResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayFetchViewerGraphResponse) Autorelease() GTMLReplayFetchViewerGraphResponse {
	rv := objc.SendIfResponds[GTMLReplayFetchViewerGraphResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayFetchViewerGraphResponse creates a new GTMLReplayFetchViewerGraphResponse instance.
func NewGTMLReplayFetchViewerGraphResponse() GTMLReplayFetchViewerGraphResponse {
	class := getGTMLReplayFetchViewerGraphResponseClass()
	rv := objc.SendIfResponds[GTMLReplayFetchViewerGraphResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayFetchViewerGraphResponseWithCoder(coder objectivec.IObject) GTMLReplayFetchViewerGraphResponse {
	instance := getGTMLReplayFetchViewerGraphResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchViewerGraphResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayFetchViewerGraphResponseFromID(rv)
}

func NewGTMLReplayFetchViewerGraphResponseWithRequest(request objectivec.IObject) GTMLReplayFetchViewerGraphResponse {
	instance := getGTMLReplayFetchViewerGraphResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequest:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchViewerGraphResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequest:"), request)
	return GTMLReplayFetchViewerGraphResponseFromID(rv)
}

func (g GTMLReplayFetchViewerGraphResponse) GraphData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("graphData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTMLReplayFetchViewerGraphResponse) SetGraphData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGraphData:"), value)
}
