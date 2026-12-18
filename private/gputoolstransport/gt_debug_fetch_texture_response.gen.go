// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugFetchTextureResponse] class.
var (
	_GTDebugFetchTextureResponseClass     GTDebugFetchTextureResponseClass
	_GTDebugFetchTextureResponseClassOnce sync.Once
)

func getGTDebugFetchTextureResponseClass() GTDebugFetchTextureResponseClass {
	_GTDebugFetchTextureResponseClassOnce.Do(func() {
		_GTDebugFetchTextureResponseClass = GTDebugFetchTextureResponseClass{class: objc.GetClass("GTDebugFetchTextureResponse")}
	})
	return _GTDebugFetchTextureResponseClass
}

// GetGTDebugFetchTextureResponseClass returns the class object for GTDebugFetchTextureResponse.
func GetGTDebugFetchTextureResponseClass() GTDebugFetchTextureResponseClass {
	return getGTDebugFetchTextureResponseClass()
}

type GTDebugFetchTextureResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugFetchTextureResponseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugFetchTextureResponseClass) Alloc() GTDebugFetchTextureResponse {
	rv := objc.SendIfResponds[GTDebugFetchTextureResponse](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugFetchTextureResponse.BytesPerRow]
//   - [GTDebugFetchTextureResponse.SetBytesPerRow]
//   - [GTDebugFetchTextureResponse.Height]
//   - [GTDebugFetchTextureResponse.SetHeight]
//   - [GTDebugFetchTextureResponse.PixelFormat]
//   - [GTDebugFetchTextureResponse.SetPixelFormat]
//   - [GTDebugFetchTextureResponse.Width]
//   - [GTDebugFetchTextureResponse.SetWidth]
type GTDebugFetchTextureResponse struct {
	GTDebugFetchResponse
}

// GTDebugFetchTextureResponseFromID constructs a [GTDebugFetchTextureResponse] from an objc.ID.
func GTDebugFetchTextureResponseFromID(id objc.ID) GTDebugFetchTextureResponse {
	return GTDebugFetchTextureResponse{GTDebugFetchResponse: GTDebugFetchResponseFromID(id)}
}

// Ensure GTDebugFetchTextureResponse implements IGTDebugFetchTextureResponse.
var _ IGTDebugFetchTextureResponse = GTDebugFetchTextureResponse{}

// An interface definition for the [GTDebugFetchTextureResponse] class.
//
// # Methods
//
//   - [IGTDebugFetchTextureResponse.BytesPerRow]
//   - [IGTDebugFetchTextureResponse.SetBytesPerRow]
//   - [IGTDebugFetchTextureResponse.Height]
//   - [IGTDebugFetchTextureResponse.SetHeight]
//   - [IGTDebugFetchTextureResponse.PixelFormat]
//   - [IGTDebugFetchTextureResponse.SetPixelFormat]
//   - [IGTDebugFetchTextureResponse.Width]
//   - [IGTDebugFetchTextureResponse.SetWidth]
type IGTDebugFetchTextureResponse interface {
	IGTDebugFetchResponse

	// Topic: Methods

	BytesPerRow() uint64
	SetBytesPerRow(value uint64)
	Height() uint64
	SetHeight(value uint64)
	PixelFormat() uint64
	SetPixelFormat(value uint64)
	Width() uint64
	SetWidth(value uint64)
}

// Init initializes the instance.
func (g GTDebugFetchTextureResponse) Init() GTDebugFetchTextureResponse {
	rv := objc.SendIfResponds[GTDebugFetchTextureResponse](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugFetchTextureResponse) Autorelease() GTDebugFetchTextureResponse {
	rv := objc.SendIfResponds[GTDebugFetchTextureResponse](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugFetchTextureResponse creates a new GTDebugFetchTextureResponse instance.
func NewGTDebugFetchTextureResponse() GTDebugFetchTextureResponse {
	class := getGTDebugFetchTextureResponseClass()
	rv := objc.SendIfResponds[GTDebugFetchTextureResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugFetchTextureResponseWithCoder(coder objectivec.IObject) GTDebugFetchTextureResponse {
	instance := getGTDebugFetchTextureResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugFetchTextureResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugFetchTextureResponseFromID(rv)
}

func (g GTDebugFetchTextureResponse) BytesPerRow() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("bytesPerRow"))
	return rv
}
func (g GTDebugFetchTextureResponse) SetBytesPerRow(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBytesPerRow:"), value)
}
func (g GTDebugFetchTextureResponse) Height() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("height"))
	return rv
}
func (g GTDebugFetchTextureResponse) SetHeight(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHeight:"), value)
}
func (g GTDebugFetchTextureResponse) PixelFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pixelFormat"))
	return rv
}
func (g GTDebugFetchTextureResponse) SetPixelFormat(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPixelFormat:"), value)
}
func (g GTDebugFetchTextureResponse) Width() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("width"))
	return rv
}
func (g GTDebugFetchTextureResponse) SetWidth(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWidth:"), value)
}
