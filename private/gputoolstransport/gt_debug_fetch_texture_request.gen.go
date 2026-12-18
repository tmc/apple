// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugFetchTextureRequest] class.
var (
	_GTDebugFetchTextureRequestClass     GTDebugFetchTextureRequestClass
	_GTDebugFetchTextureRequestClassOnce sync.Once
)

func getGTDebugFetchTextureRequestClass() GTDebugFetchTextureRequestClass {
	_GTDebugFetchTextureRequestClassOnce.Do(func() {
		_GTDebugFetchTextureRequestClass = GTDebugFetchTextureRequestClass{class: objc.GetClass("GTDebugFetchTextureRequest")}
	})
	return _GTDebugFetchTextureRequestClass
}

// GetGTDebugFetchTextureRequestClass returns the class object for GTDebugFetchTextureRequest.
func GetGTDebugFetchTextureRequestClass() GTDebugFetchTextureRequestClass {
	return getGTDebugFetchTextureRequestClass()
}

type GTDebugFetchTextureRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugFetchTextureRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugFetchTextureRequestClass) Alloc() GTDebugFetchTextureRequest {
	rv := objc.SendIfResponds[GTDebugFetchTextureRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugFetchTextureRequest.Level]
//   - [GTDebugFetchTextureRequest.SetLevel]
//   - [GTDebugFetchTextureRequest.Slice]
//   - [GTDebugFetchTextureRequest.SetSlice]
//   - [GTDebugFetchTextureRequest.TextureFormat]
//   - [GTDebugFetchTextureRequest.SetTextureFormat]
type GTDebugFetchTextureRequest struct {
	GTDebugFetchRequest
}

// GTDebugFetchTextureRequestFromID constructs a [GTDebugFetchTextureRequest] from an objc.ID.
func GTDebugFetchTextureRequestFromID(id objc.ID) GTDebugFetchTextureRequest {
	return GTDebugFetchTextureRequest{GTDebugFetchRequest: GTDebugFetchRequestFromID(id)}
}

// Ensure GTDebugFetchTextureRequest implements IGTDebugFetchTextureRequest.
var _ IGTDebugFetchTextureRequest = GTDebugFetchTextureRequest{}

// An interface definition for the [GTDebugFetchTextureRequest] class.
//
// # Methods
//
//   - [IGTDebugFetchTextureRequest.Level]
//   - [IGTDebugFetchTextureRequest.SetLevel]
//   - [IGTDebugFetchTextureRequest.Slice]
//   - [IGTDebugFetchTextureRequest.SetSlice]
//   - [IGTDebugFetchTextureRequest.TextureFormat]
//   - [IGTDebugFetchTextureRequest.SetTextureFormat]
type IGTDebugFetchTextureRequest interface {
	IGTDebugFetchRequest

	// Topic: Methods

	Level() uint32
	SetLevel(value uint32)
	Slice() uint32
	SetSlice(value uint32)
	TextureFormat() int64
	SetTextureFormat(value int64)
}

// Init initializes the instance.
func (g GTDebugFetchTextureRequest) Init() GTDebugFetchTextureRequest {
	rv := objc.SendIfResponds[GTDebugFetchTextureRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugFetchTextureRequest) Autorelease() GTDebugFetchTextureRequest {
	rv := objc.SendIfResponds[GTDebugFetchTextureRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugFetchTextureRequest creates a new GTDebugFetchTextureRequest instance.
func NewGTDebugFetchTextureRequest() GTDebugFetchTextureRequest {
	class := getGTDebugFetchTextureRequestClass()
	rv := objc.SendIfResponds[GTDebugFetchTextureRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugFetchTextureRequestWithCoder(coder objectivec.IObject) GTDebugFetchTextureRequest {
	instance := getGTDebugFetchTextureRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugFetchTextureRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugFetchTextureRequestFromID(rv)
}

func (g GTDebugFetchTextureRequest) Level() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("level"))
	return rv
}
func (g GTDebugFetchTextureRequest) SetLevel(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLevel:"), value)
}
func (g GTDebugFetchTextureRequest) Slice() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("slice"))
	return rv
}
func (g GTDebugFetchTextureRequest) SetSlice(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSlice:"), value)
}
func (g GTDebugFetchTextureRequest) TextureFormat() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("textureFormat"))
	return rv
}
func (g GTDebugFetchTextureRequest) SetTextureFormat(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTextureFormat:"), value)
}
