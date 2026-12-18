// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugResponse] class.
var (
	_GTDebugResponseClass     GTDebugResponseClass
	_GTDebugResponseClassOnce sync.Once
)

func getGTDebugResponseClass() GTDebugResponseClass {
	_GTDebugResponseClassOnce.Do(func() {
		_GTDebugResponseClass = GTDebugResponseClass{class: objc.GetClass("GTDebugResponse")}
	})
	return _GTDebugResponseClass
}

// GetGTDebugResponseClass returns the class object for GTDebugResponse.
func GetGTDebugResponseClass() GTDebugResponseClass {
	return getGTDebugResponseClass()
}

type GTDebugResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugResponseClass) Alloc() GTDebugResponse {
	rv := objc.SendIfResponds[GTDebugResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugResponse.BlockedBy]
//   - [GTDebugResponse.SetBlockedBy]
//   - [GTDebugResponse.BlockedReason]
//   - [GTDebugResponse.SetBlockedReason]
//   - [GTDebugResponse.EncodeWithCoder]
//   - [GTDebugResponse.Error]
//   - [GTDebugResponse.SetError]
//   - [GTDebugResponse.InitWithCoder]
type GTDebugResponse struct {
	objectivec.Object
}

// GTDebugResponseFromID constructs a [GTDebugResponse] from an objc.ID.
func GTDebugResponseFromID(id objc.ID) GTDebugResponse {
	return GTDebugResponse{objectivec.Object{ID: id}}
}

// Ensure GTDebugResponse implements IGTDebugResponse.
var _ IGTDebugResponse = GTDebugResponse{}

// An interface definition for the [GTDebugResponse] class.
//
// # Methods
//
//   - [IGTDebugResponse.BlockedBy]
//   - [IGTDebugResponse.SetBlockedBy]
//   - [IGTDebugResponse.BlockedReason]
//   - [IGTDebugResponse.SetBlockedReason]
//   - [IGTDebugResponse.EncodeWithCoder]
//   - [IGTDebugResponse.Error]
//   - [IGTDebugResponse.SetError]
//   - [IGTDebugResponse.InitWithCoder]
type IGTDebugResponse interface {
	objectivec.IObject

	// Topic: Methods

	BlockedBy() int32
	SetBlockedBy(value int32)
	BlockedReason() string
	SetBlockedReason(value string)
	EncodeWithCoder(coder foundation.INSCoder)
	Error() foundation.NSError
	SetError(value foundation.NSError)
	InitWithCoder(coder foundation.INSCoder) GTDebugResponse
}

// Init initializes the instance.
func (g GTDebugResponse) Init() GTDebugResponse {
	rv := objc.SendIfResponds[GTDebugResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugResponse) Autorelease() GTDebugResponse {
	rv := objc.SendIfResponds[GTDebugResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugResponse creates a new GTDebugResponse instance.
func NewGTDebugResponse() GTDebugResponse {
	class := getGTDebugResponseClass()
	rv := objc.SendIfResponds[GTDebugResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugResponseWithCoder(coder objectivec.IObject) GTDebugResponse {
	instance := getGTDebugResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugResponseFromID(rv)
}

func (g GTDebugResponse) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugResponse) InitWithCoder(coder foundation.INSCoder) GTDebugResponse {
	rv := objc.SendIfResponds[GTDebugResponse](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugResponseClass GTDebugResponseClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugResponseClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugResponse) BlockedBy() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("blockedBy"))
	return rv
}
func (g GTDebugResponse) SetBlockedBy(value int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlockedBy:"), value)
}
func (g GTDebugResponse) BlockedReason() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blockedReason"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugResponse) SetBlockedReason(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlockedReason:"), objc.String(value))
}
func (g GTDebugResponse) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (g GTDebugResponse) SetError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}
