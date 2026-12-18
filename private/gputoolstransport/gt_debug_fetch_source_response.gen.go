// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugFetchSourceResponse] class.
var (
	_GTDebugFetchSourceResponseClass     GTDebugFetchSourceResponseClass
	_GTDebugFetchSourceResponseClassOnce sync.Once
)

func getGTDebugFetchSourceResponseClass() GTDebugFetchSourceResponseClass {
	_GTDebugFetchSourceResponseClassOnce.Do(func() {
		_GTDebugFetchSourceResponseClass = GTDebugFetchSourceResponseClass{class: objc.GetClass("GTDebugFetchSourceResponse")}
	})
	return _GTDebugFetchSourceResponseClass
}

// GetGTDebugFetchSourceResponseClass returns the class object for GTDebugFetchSourceResponse.
func GetGTDebugFetchSourceResponseClass() GTDebugFetchSourceResponseClass {
	return getGTDebugFetchSourceResponseClass()
}

type GTDebugFetchSourceResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugFetchSourceResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugFetchSourceResponseClass) Alloc() GTDebugFetchSourceResponse {
	rv := objc.SendIfResponds[GTDebugFetchSourceResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugFetchSourceResponse.FunctionName]
//   - [GTDebugFetchSourceResponse.SetFunctionName]
type GTDebugFetchSourceResponse struct {
	GTDebugFetchResponse
}

// GTDebugFetchSourceResponseFromID constructs a [GTDebugFetchSourceResponse] from an objc.ID.
func GTDebugFetchSourceResponseFromID(id objc.ID) GTDebugFetchSourceResponse {
	return GTDebugFetchSourceResponse{GTDebugFetchResponse: GTDebugFetchResponseFromID(id)}
}

// Ensure GTDebugFetchSourceResponse implements IGTDebugFetchSourceResponse.
var _ IGTDebugFetchSourceResponse = GTDebugFetchSourceResponse{}

// An interface definition for the [GTDebugFetchSourceResponse] class.
//
// # Methods
//
//   - [IGTDebugFetchSourceResponse.FunctionName]
//   - [IGTDebugFetchSourceResponse.SetFunctionName]
type IGTDebugFetchSourceResponse interface {
	IGTDebugFetchResponse

	// Topic: Methods

	FunctionName() string
	SetFunctionName(value string)
}

// Init initializes the instance.
func (g GTDebugFetchSourceResponse) Init() GTDebugFetchSourceResponse {
	rv := objc.SendIfResponds[GTDebugFetchSourceResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugFetchSourceResponse) Autorelease() GTDebugFetchSourceResponse {
	rv := objc.SendIfResponds[GTDebugFetchSourceResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugFetchSourceResponse creates a new GTDebugFetchSourceResponse instance.
func NewGTDebugFetchSourceResponse() GTDebugFetchSourceResponse {
	class := getGTDebugFetchSourceResponseClass()
	rv := objc.SendIfResponds[GTDebugFetchSourceResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugFetchSourceResponseWithCoder(coder objectivec.IObject) GTDebugFetchSourceResponse {
	instance := getGTDebugFetchSourceResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugFetchSourceResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugFetchSourceResponseFromID(rv)
}

func (g GTDebugFetchSourceResponse) FunctionName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("functionName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugFetchSourceResponse) SetFunctionName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFunctionName:"), objc.String(value))
}
