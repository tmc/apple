// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugListResponse] class.
var (
	_GTDebugListResponseClass     GTDebugListResponseClass
	_GTDebugListResponseClassOnce sync.Once
)

func getGTDebugListResponseClass() GTDebugListResponseClass {
	_GTDebugListResponseClassOnce.Do(func() {
		_GTDebugListResponseClass = GTDebugListResponseClass{class: objc.GetClass("GTDebugListResponse")}
	})
	return _GTDebugListResponseClass
}

// GetGTDebugListResponseClass returns the class object for GTDebugListResponse.
func GetGTDebugListResponseClass() GTDebugListResponseClass {
	return getGTDebugListResponseClass()
}

type GTDebugListResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugListResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugListResponseClass) Alloc() GTDebugListResponse {
	rv := objc.SendIfResponds[GTDebugListResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugListResponse.Children]
//   - [GTDebugListResponse.SetChildren]
//   - [GTDebugListResponse.Columns]
//   - [GTDebugListResponse.SetColumns]
//   - [GTDebugListResponse.Links]
//   - [GTDebugListResponse.SetLinks]
//   - [GTDebugListResponse.ParentActions]
//   - [GTDebugListResponse.SetParentActions]
//   - [GTDebugListResponse.TotalCount]
//   - [GTDebugListResponse.SetTotalCount]
type GTDebugListResponse struct {
	GTDebugResponse
}

// GTDebugListResponseFromID constructs a [GTDebugListResponse] from an objc.ID.
func GTDebugListResponseFromID(id objc.ID) GTDebugListResponse {
	return GTDebugListResponse{GTDebugResponse: GTDebugResponseFromID(id)}
}

// Ensure GTDebugListResponse implements IGTDebugListResponse.
var _ IGTDebugListResponse = GTDebugListResponse{}

// An interface definition for the [GTDebugListResponse] class.
//
// # Methods
//
//   - [IGTDebugListResponse.Children]
//   - [IGTDebugListResponse.SetChildren]
//   - [IGTDebugListResponse.Columns]
//   - [IGTDebugListResponse.SetColumns]
//   - [IGTDebugListResponse.Links]
//   - [IGTDebugListResponse.SetLinks]
//   - [IGTDebugListResponse.ParentActions]
//   - [IGTDebugListResponse.SetParentActions]
//   - [IGTDebugListResponse.TotalCount]
//   - [IGTDebugListResponse.SetTotalCount]
type IGTDebugListResponse interface {
	IGTDebugResponse

	// Topic: Methods

	Children() foundation.INSArray
	SetChildren(value foundation.INSArray)
	Columns() foundation.INSArray
	SetColumns(value foundation.INSArray)
	Links() foundation.INSDictionary
	SetLinks(value foundation.INSDictionary)
	ParentActions() uint32
	SetParentActions(value uint32)
	TotalCount() uint64
	SetTotalCount(value uint64)
}

// Init initializes the instance.
func (g GTDebugListResponse) Init() GTDebugListResponse {
	rv := objc.SendIfResponds[GTDebugListResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugListResponse) Autorelease() GTDebugListResponse {
	rv := objc.SendIfResponds[GTDebugListResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugListResponse creates a new GTDebugListResponse instance.
func NewGTDebugListResponse() GTDebugListResponse {
	class := getGTDebugListResponseClass()
	rv := objc.SendIfResponds[GTDebugListResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugListResponseWithCoder(coder objectivec.IObject) GTDebugListResponse {
	instance := getGTDebugListResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugListResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugListResponseFromID(rv)
}

func (g GTDebugListResponse) Children() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("children"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTDebugListResponse) SetChildren(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setChildren:"), value)
}
func (g GTDebugListResponse) Columns() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("columns"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTDebugListResponse) SetColumns(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColumns:"), value)
}
func (g GTDebugListResponse) Links() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("links"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTDebugListResponse) SetLinks(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLinks:"), value)
}
func (g GTDebugListResponse) ParentActions() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("parentActions"))
	return rv
}
func (g GTDebugListResponse) SetParentActions(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setParentActions:"), value)
}
func (g GTDebugListResponse) TotalCount() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("totalCount"))
	return rv
}
func (g GTDebugListResponse) SetTotalCount(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTotalCount:"), value)
}
