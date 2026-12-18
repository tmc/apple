// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayFetchDeviceCapabilitiesResponse] class.
var (
	_GTMLReplayFetchDeviceCapabilitiesResponseClass     GTMLReplayFetchDeviceCapabilitiesResponseClass
	_GTMLReplayFetchDeviceCapabilitiesResponseClassOnce sync.Once
)

func getGTMLReplayFetchDeviceCapabilitiesResponseClass() GTMLReplayFetchDeviceCapabilitiesResponseClass {
	_GTMLReplayFetchDeviceCapabilitiesResponseClassOnce.Do(func() {
		_GTMLReplayFetchDeviceCapabilitiesResponseClass = GTMLReplayFetchDeviceCapabilitiesResponseClass{class: objc.GetClass("GTMLReplayFetchDeviceCapabilitiesResponse")}
	})
	return _GTMLReplayFetchDeviceCapabilitiesResponseClass
}

// GetGTMLReplayFetchDeviceCapabilitiesResponseClass returns the class object for GTMLReplayFetchDeviceCapabilitiesResponse.
func GetGTMLReplayFetchDeviceCapabilitiesResponseClass() GTMLReplayFetchDeviceCapabilitiesResponseClass {
	return getGTMLReplayFetchDeviceCapabilitiesResponseClass()
}

type GTMLReplayFetchDeviceCapabilitiesResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayFetchDeviceCapabilitiesResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayFetchDeviceCapabilitiesResponseClass) Alloc() GTMLReplayFetchDeviceCapabilitiesResponse {
	rv := objc.SendIfResponds[GTMLReplayFetchDeviceCapabilitiesResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayFetchDeviceCapabilitiesResponse.SocName]
//   - [GTMLReplayFetchDeviceCapabilitiesResponse.SetSocName]
type GTMLReplayFetchDeviceCapabilitiesResponse struct {
	GTMLReplayResponse
}

// GTMLReplayFetchDeviceCapabilitiesResponseFromID constructs a [GTMLReplayFetchDeviceCapabilitiesResponse] from an objc.ID.
func GTMLReplayFetchDeviceCapabilitiesResponseFromID(id objc.ID) GTMLReplayFetchDeviceCapabilitiesResponse {
	return GTMLReplayFetchDeviceCapabilitiesResponse{GTMLReplayResponse: GTMLReplayResponseFromID(id)}
}

// Ensure GTMLReplayFetchDeviceCapabilitiesResponse implements IGTMLReplayFetchDeviceCapabilitiesResponse.
var _ IGTMLReplayFetchDeviceCapabilitiesResponse = GTMLReplayFetchDeviceCapabilitiesResponse{}

// An interface definition for the [GTMLReplayFetchDeviceCapabilitiesResponse] class.
//
// # Methods
//
//   - [IGTMLReplayFetchDeviceCapabilitiesResponse.SocName]
//   - [IGTMLReplayFetchDeviceCapabilitiesResponse.SetSocName]
type IGTMLReplayFetchDeviceCapabilitiesResponse interface {
	IGTMLReplayResponse

	// Topic: Methods

	SocName() string
	SetSocName(value string)
}

// Init initializes the instance.
func (g GTMLReplayFetchDeviceCapabilitiesResponse) Init() GTMLReplayFetchDeviceCapabilitiesResponse {
	rv := objc.SendIfResponds[GTMLReplayFetchDeviceCapabilitiesResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayFetchDeviceCapabilitiesResponse) Autorelease() GTMLReplayFetchDeviceCapabilitiesResponse {
	rv := objc.SendIfResponds[GTMLReplayFetchDeviceCapabilitiesResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayFetchDeviceCapabilitiesResponse creates a new GTMLReplayFetchDeviceCapabilitiesResponse instance.
func NewGTMLReplayFetchDeviceCapabilitiesResponse() GTMLReplayFetchDeviceCapabilitiesResponse {
	class := getGTMLReplayFetchDeviceCapabilitiesResponseClass()
	rv := objc.SendIfResponds[GTMLReplayFetchDeviceCapabilitiesResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayFetchDeviceCapabilitiesResponseWithCoder(coder objectivec.IObject) GTMLReplayFetchDeviceCapabilitiesResponse {
	instance := getGTMLReplayFetchDeviceCapabilitiesResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchDeviceCapabilitiesResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayFetchDeviceCapabilitiesResponseFromID(rv)
}

func NewGTMLReplayFetchDeviceCapabilitiesResponseWithRequest(request objectivec.IObject) GTMLReplayFetchDeviceCapabilitiesResponse {
	instance := getGTMLReplayFetchDeviceCapabilitiesResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequest:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayFetchDeviceCapabilitiesResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequest:"), request)
	return GTMLReplayFetchDeviceCapabilitiesResponseFromID(rv)
}

func (g GTMLReplayFetchDeviceCapabilitiesResponse) SocName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("socName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMLReplayFetchDeviceCapabilitiesResponse) SetSocName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSocName:"), objc.String(value))
}
