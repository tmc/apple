// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugFindResponse] class.
var (
	_GTDebugFindResponseClass     GTDebugFindResponseClass
	_GTDebugFindResponseClassOnce sync.Once
)

func getGTDebugFindResponseClass() GTDebugFindResponseClass {
	_GTDebugFindResponseClassOnce.Do(func() {
		_GTDebugFindResponseClass = GTDebugFindResponseClass{class: objc.GetClass("GTDebugFindResponse")}
	})
	return _GTDebugFindResponseClass
}

// GetGTDebugFindResponseClass returns the class object for GTDebugFindResponse.
func GetGTDebugFindResponseClass() GTDebugFindResponseClass {
	return getGTDebugFindResponseClass()
}

type GTDebugFindResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugFindResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugFindResponseClass) Alloc() GTDebugFindResponse {
	rv := objc.SendIfResponds[GTDebugFindResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugFindResponse.Matches]
//   - [GTDebugFindResponse.SetMatches]
//   - [GTDebugFindResponse.TotalMatches]
//   - [GTDebugFindResponse.SetTotalMatches]
type GTDebugFindResponse struct {
	GTDebugResponse
}

// GTDebugFindResponseFromID constructs a [GTDebugFindResponse] from an objc.ID.
func GTDebugFindResponseFromID(id objc.ID) GTDebugFindResponse {
	return GTDebugFindResponse{GTDebugResponse: GTDebugResponseFromID(id)}
}

// Ensure GTDebugFindResponse implements IGTDebugFindResponse.
var _ IGTDebugFindResponse = GTDebugFindResponse{}

// An interface definition for the [GTDebugFindResponse] class.
//
// # Methods
//
//   - [IGTDebugFindResponse.Matches]
//   - [IGTDebugFindResponse.SetMatches]
//   - [IGTDebugFindResponse.TotalMatches]
//   - [IGTDebugFindResponse.SetTotalMatches]
type IGTDebugFindResponse interface {
	IGTDebugResponse

	// Topic: Methods

	Matches() foundation.INSArray
	SetMatches(value foundation.INSArray)
	TotalMatches() uint64
	SetTotalMatches(value uint64)
}

// Init initializes the instance.
func (g GTDebugFindResponse) Init() GTDebugFindResponse {
	rv := objc.SendIfResponds[GTDebugFindResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugFindResponse) Autorelease() GTDebugFindResponse {
	rv := objc.SendIfResponds[GTDebugFindResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugFindResponse creates a new GTDebugFindResponse instance.
func NewGTDebugFindResponse() GTDebugFindResponse {
	class := getGTDebugFindResponseClass()
	rv := objc.SendIfResponds[GTDebugFindResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugFindResponseWithCoder(coder objectivec.IObject) GTDebugFindResponse {
	instance := getGTDebugFindResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugFindResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugFindResponseFromID(rv)
}

func (g GTDebugFindResponse) Matches() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("matches"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTDebugFindResponse) SetMatches(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMatches:"), value)
}
func (g GTDebugFindResponse) TotalMatches() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("totalMatches"))
	return rv
}
func (g GTDebugFindResponse) SetTotalMatches(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTotalMatches:"), value)
}
