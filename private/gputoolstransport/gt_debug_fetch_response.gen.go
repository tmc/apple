// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugFetchResponse] class.
var (
	_GTDebugFetchResponseClass     GTDebugFetchResponseClass
	_GTDebugFetchResponseClassOnce sync.Once
)

func getGTDebugFetchResponseClass() GTDebugFetchResponseClass {
	_GTDebugFetchResponseClassOnce.Do(func() {
		_GTDebugFetchResponseClass = GTDebugFetchResponseClass{class: objc.GetClass("GTDebugFetchResponse")}
	})
	return _GTDebugFetchResponseClass
}

// GetGTDebugFetchResponseClass returns the class object for GTDebugFetchResponse.
func GetGTDebugFetchResponseClass() GTDebugFetchResponseClass {
	return getGTDebugFetchResponseClass()
}

type GTDebugFetchResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugFetchResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugFetchResponseClass) Alloc() GTDebugFetchResponse {
	rv := objc.SendIfResponds[GTDebugFetchResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugFetchResponse.Entries]
//   - [GTDebugFetchResponse.SetEntries]
type GTDebugFetchResponse struct {
	GTDebugResponse
}

// GTDebugFetchResponseFromID constructs a [GTDebugFetchResponse] from an objc.ID.
func GTDebugFetchResponseFromID(id objc.ID) GTDebugFetchResponse {
	return GTDebugFetchResponse{GTDebugResponse: GTDebugResponseFromID(id)}
}

// Ensure GTDebugFetchResponse implements IGTDebugFetchResponse.
var _ IGTDebugFetchResponse = GTDebugFetchResponse{}

// An interface definition for the [GTDebugFetchResponse] class.
//
// # Methods
//
//   - [IGTDebugFetchResponse.Entries]
//   - [IGTDebugFetchResponse.SetEntries]
type IGTDebugFetchResponse interface {
	IGTDebugResponse

	// Topic: Methods

	Entries() foundation.INSArray
	SetEntries(value foundation.INSArray)
}

// Init initializes the instance.
func (g GTDebugFetchResponse) Init() GTDebugFetchResponse {
	rv := objc.SendIfResponds[GTDebugFetchResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugFetchResponse) Autorelease() GTDebugFetchResponse {
	rv := objc.SendIfResponds[GTDebugFetchResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugFetchResponse creates a new GTDebugFetchResponse instance.
func NewGTDebugFetchResponse() GTDebugFetchResponse {
	class := getGTDebugFetchResponseClass()
	rv := objc.SendIfResponds[GTDebugFetchResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugFetchResponseWithCoder(coder objectivec.IObject) GTDebugFetchResponse {
	instance := getGTDebugFetchResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugFetchResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugFetchResponseFromID(rv)
}

func (_GTDebugFetchResponseClass GTDebugFetchResponseClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDebugFetchResponseClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTDebugFetchResponse) Entries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("entries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTDebugFetchResponse) SetEntries(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEntries:"), value)
}
