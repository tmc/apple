// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugInfoResponse] class.
var (
	_GTDebugInfoResponseClass     GTDebugInfoResponseClass
	_GTDebugInfoResponseClassOnce sync.Once
)

func getGTDebugInfoResponseClass() GTDebugInfoResponseClass {
	_GTDebugInfoResponseClassOnce.Do(func() {
		_GTDebugInfoResponseClass = GTDebugInfoResponseClass{class: objc.GetClass("GTDebugInfoResponse")}
	})
	return _GTDebugInfoResponseClass
}

// GetGTDebugInfoResponseClass returns the class object for GTDebugInfoResponse.
func GetGTDebugInfoResponseClass() GTDebugInfoResponseClass {
	return getGTDebugInfoResponseClass()
}

type GTDebugInfoResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugInfoResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugInfoResponseClass) Alloc() GTDebugInfoResponse {
	rv := objc.SendIfResponds[GTDebugInfoResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugInfoResponse.Entries]
//   - [GTDebugInfoResponse.SetEntries]
//   - [GTDebugInfoResponse.HasMore]
//   - [GTDebugInfoResponse.SetHasMore]
type GTDebugInfoResponse struct {
	GTDebugResponse
}

// GTDebugInfoResponseFromID constructs a [GTDebugInfoResponse] from an objc.ID.
func GTDebugInfoResponseFromID(id objc.ID) GTDebugInfoResponse {
	return GTDebugInfoResponse{GTDebugResponse: GTDebugResponseFromID(id)}
}

// Ensure GTDebugInfoResponse implements IGTDebugInfoResponse.
var _ IGTDebugInfoResponse = GTDebugInfoResponse{}

// An interface definition for the [GTDebugInfoResponse] class.
//
// # Methods
//
//   - [IGTDebugInfoResponse.Entries]
//   - [IGTDebugInfoResponse.SetEntries]
//   - [IGTDebugInfoResponse.HasMore]
//   - [IGTDebugInfoResponse.SetHasMore]
type IGTDebugInfoResponse interface {
	IGTDebugResponse

	// Topic: Methods

	Entries() foundation.INSArray
	SetEntries(value foundation.INSArray)
	HasMore() bool
	SetHasMore(value bool)
}

// Init initializes the instance.
func (g GTDebugInfoResponse) Init() GTDebugInfoResponse {
	rv := objc.SendIfResponds[GTDebugInfoResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugInfoResponse) Autorelease() GTDebugInfoResponse {
	rv := objc.SendIfResponds[GTDebugInfoResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugInfoResponse creates a new GTDebugInfoResponse instance.
func NewGTDebugInfoResponse() GTDebugInfoResponse {
	class := getGTDebugInfoResponseClass()
	rv := objc.SendIfResponds[GTDebugInfoResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugInfoResponseWithCoder(coder objectivec.IObject) GTDebugInfoResponse {
	instance := getGTDebugInfoResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugInfoResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugInfoResponseFromID(rv)
}

func (g GTDebugInfoResponse) Entries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("entries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTDebugInfoResponse) SetEntries(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEntries:"), value)
}
func (g GTDebugInfoResponse) HasMore() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("hasMore"))
	return rv
}
func (g GTDebugInfoResponse) SetHasMore(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHasMore:"), value)
}
