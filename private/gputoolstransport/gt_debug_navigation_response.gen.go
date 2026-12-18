// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugNavigationResponse] class.
var (
	_GTDebugNavigationResponseClass     GTDebugNavigationResponseClass
	_GTDebugNavigationResponseClassOnce sync.Once
)

func getGTDebugNavigationResponseClass() GTDebugNavigationResponseClass {
	_GTDebugNavigationResponseClassOnce.Do(func() {
		_GTDebugNavigationResponseClass = GTDebugNavigationResponseClass{class: objc.GetClass("GTDebugNavigationResponse")}
	})
	return _GTDebugNavigationResponseClass
}

// GetGTDebugNavigationResponseClass returns the class object for GTDebugNavigationResponse.
func GetGTDebugNavigationResponseClass() GTDebugNavigationResponseClass {
	return getGTDebugNavigationResponseClass()
}

type GTDebugNavigationResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugNavigationResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugNavigationResponseClass) Alloc() GTDebugNavigationResponse {
	rv := objc.SendIfResponds[GTDebugNavigationResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugNavigationResponse.Current]
//   - [GTDebugNavigationResponse.SetCurrent]
type GTDebugNavigationResponse struct {
	GTDebugResponse
}

// GTDebugNavigationResponseFromID constructs a [GTDebugNavigationResponse] from an objc.ID.
func GTDebugNavigationResponseFromID(id objc.ID) GTDebugNavigationResponse {
	return GTDebugNavigationResponse{GTDebugResponse: GTDebugResponseFromID(id)}
}

// Ensure GTDebugNavigationResponse implements IGTDebugNavigationResponse.
var _ IGTDebugNavigationResponse = GTDebugNavigationResponse{}

// An interface definition for the [GTDebugNavigationResponse] class.
//
// # Methods
//
//   - [IGTDebugNavigationResponse.Current]
//   - [IGTDebugNavigationResponse.SetCurrent]
type IGTDebugNavigationResponse interface {
	IGTDebugResponse

	// Topic: Methods

	Current() IGTDebugNode
	SetCurrent(value IGTDebugNode)
}

// Init initializes the instance.
func (g GTDebugNavigationResponse) Init() GTDebugNavigationResponse {
	rv := objc.SendIfResponds[GTDebugNavigationResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugNavigationResponse) Autorelease() GTDebugNavigationResponse {
	rv := objc.SendIfResponds[GTDebugNavigationResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugNavigationResponse creates a new GTDebugNavigationResponse instance.
func NewGTDebugNavigationResponse() GTDebugNavigationResponse {
	class := getGTDebugNavigationResponseClass()
	rv := objc.SendIfResponds[GTDebugNavigationResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugNavigationResponseWithCoder(coder objectivec.IObject) GTDebugNavigationResponse {
	instance := getGTDebugNavigationResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugNavigationResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugNavigationResponseFromID(rv)
}

func (g GTDebugNavigationResponse) Current() IGTDebugNode {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("current"))
	return GTDebugNodeFromID(objc.ID(rv))
}
func (g GTDebugNavigationResponse) SetCurrent(value IGTDebugNode) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCurrent:"), value)
}
