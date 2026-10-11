// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDisplayShowTextureRequest] class.
var (
	_GTDisplayShowTextureRequestClass     GTDisplayShowTextureRequestClass
	_GTDisplayShowTextureRequestClassOnce sync.Once
)

func getGTDisplayShowTextureRequestClass() GTDisplayShowTextureRequestClass {
	_GTDisplayShowTextureRequestClassOnce.Do(func() {
		_GTDisplayShowTextureRequestClass = GTDisplayShowTextureRequestClass{class: objc.GetClass("GTDisplayShowTextureRequest")}
	})
	return _GTDisplayShowTextureRequestClass
}

// GetGTDisplayShowTextureRequestClass returns the class object for GTDisplayShowTextureRequest.
func GetGTDisplayShowTextureRequestClass() GTDisplayShowTextureRequestClass {
	return getGTDisplayShowTextureRequestClass()
}

type GTDisplayShowTextureRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDisplayShowTextureRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDisplayShowTextureRequestClass) Alloc() GTDisplayShowTextureRequest {
	rv := objc.SendIfResponds[GTDisplayShowTextureRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDisplayShowTextureRequest.ReplayServicePort]
//   - [GTDisplayShowTextureRequest.SetReplayServicePort]
//   - [GTDisplayShowTextureRequest.DispatchUID]
//   - [GTDisplayShowTextureRequest.SetDispatchUID]
//   - [GTDisplayShowTextureRequest.StreamRef]
//   - [GTDisplayShowTextureRequest.SetStreamRef]
//   - [GTDisplayShowTextureRequest.Slice]
//   - [GTDisplayShowTextureRequest.SetSlice]
//   - [GTDisplayShowTextureRequest.Level]
//   - [GTDisplayShowTextureRequest.SetLevel]
//   - [GTDisplayShowTextureRequest.Depth]
//   - [GTDisplayShowTextureRequest.SetDepth]
//   - [GTDisplayShowTextureRequest.Plane]
//   - [GTDisplayShowTextureRequest.SetPlane]
//   - [GTDisplayShowTextureRequest.PixelFormat]
//   - [GTDisplayShowTextureRequest.SetPixelFormat]
//   - [GTDisplayShowTextureRequest.Width]
//   - [GTDisplayShowTextureRequest.SetWidth]
//   - [GTDisplayShowTextureRequest.Height]
//   - [GTDisplayShowTextureRequest.SetHeight]
type GTDisplayShowTextureRequest struct {
	GTDisplayShowRequest
}

// GTDisplayShowTextureRequestFromID constructs a [GTDisplayShowTextureRequest] from an objc.ID.
func GTDisplayShowTextureRequestFromID(id objc.ID) GTDisplayShowTextureRequest {
	return GTDisplayShowTextureRequest{GTDisplayShowRequest: GTDisplayShowRequestFromID(id)}
}

// Ensure GTDisplayShowTextureRequest implements IGTDisplayShowTextureRequest.
var _ IGTDisplayShowTextureRequest = GTDisplayShowTextureRequest{}

// An interface definition for the [GTDisplayShowTextureRequest] class.
//
// # Methods
//
//   - [IGTDisplayShowTextureRequest.ReplayServicePort]
//   - [IGTDisplayShowTextureRequest.SetReplayServicePort]
//   - [IGTDisplayShowTextureRequest.DispatchUID]
//   - [IGTDisplayShowTextureRequest.SetDispatchUID]
//   - [IGTDisplayShowTextureRequest.StreamRef]
//   - [IGTDisplayShowTextureRequest.SetStreamRef]
//   - [IGTDisplayShowTextureRequest.Slice]
//   - [IGTDisplayShowTextureRequest.SetSlice]
//   - [IGTDisplayShowTextureRequest.Level]
//   - [IGTDisplayShowTextureRequest.SetLevel]
//   - [IGTDisplayShowTextureRequest.Depth]
//   - [IGTDisplayShowTextureRequest.SetDepth]
//   - [IGTDisplayShowTextureRequest.Plane]
//   - [IGTDisplayShowTextureRequest.SetPlane]
//   - [IGTDisplayShowTextureRequest.PixelFormat]
//   - [IGTDisplayShowTextureRequest.SetPixelFormat]
//   - [IGTDisplayShowTextureRequest.Width]
//   - [IGTDisplayShowTextureRequest.SetWidth]
//   - [IGTDisplayShowTextureRequest.Height]
//   - [IGTDisplayShowTextureRequest.SetHeight]
type IGTDisplayShowTextureRequest interface {
	IGTDisplayShowRequest

	// Topic: Methods

	ReplayServicePort() uint64
	SetReplayServicePort(value uint64)
	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	StreamRef() uint64
	SetStreamRef(value uint64)
	Slice() uint32
	SetSlice(value uint32)
	Level() uint32
	SetLevel(value uint32)
	Depth() uint32
	SetDepth(value uint32)
	Plane() uint32
	SetPlane(value uint32)
	PixelFormat() uint64
	SetPixelFormat(value uint64)
	Width() uint64
	SetWidth(value uint64)
	Height() uint64
	SetHeight(value uint64)
}

// Init initializes the instance.
func (g GTDisplayShowTextureRequest) Init() GTDisplayShowTextureRequest {
	rv := objc.SendIfResponds[GTDisplayShowTextureRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDisplayShowTextureRequest) Autorelease() GTDisplayShowTextureRequest {
	rv := objc.SendIfResponds[GTDisplayShowTextureRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDisplayShowTextureRequest creates a new GTDisplayShowTextureRequest instance.
func NewGTDisplayShowTextureRequest() GTDisplayShowTextureRequest {
	class := getGTDisplayShowTextureRequestClass()
	rv := objc.SendIfResponds[GTDisplayShowTextureRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDisplayShowTextureRequestWithCoder(coder objectivec.IObject) GTDisplayShowTextureRequest {
	instance := getGTDisplayShowTextureRequestClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDisplayShowTextureRequestFromID(rv)
}

func (g GTDisplayShowTextureRequest) ReplayServicePort() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("replayServicePort"))
	return rv
}
func (g GTDisplayShowTextureRequest) SetReplayServicePort(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReplayServicePort:"), value)
}
func (g GTDisplayShowTextureRequest) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTDisplayShowTextureRequest) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTDisplayShowTextureRequest) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTDisplayShowTextureRequest) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
func (g GTDisplayShowTextureRequest) Slice() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("slice"))
	return rv
}
func (g GTDisplayShowTextureRequest) SetSlice(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSlice:"), value)
}
func (g GTDisplayShowTextureRequest) Level() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("level"))
	return rv
}
func (g GTDisplayShowTextureRequest) SetLevel(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLevel:"), value)
}
func (g GTDisplayShowTextureRequest) Depth() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("depth"))
	return rv
}
func (g GTDisplayShowTextureRequest) SetDepth(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepth:"), value)
}
func (g GTDisplayShowTextureRequest) Plane() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("plane"))
	return rv
}
func (g GTDisplayShowTextureRequest) SetPlane(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPlane:"), value)
}
func (g GTDisplayShowTextureRequest) PixelFormat() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pixelFormat"))
	return rv
}
func (g GTDisplayShowTextureRequest) SetPixelFormat(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPixelFormat:"), value)
}
func (g GTDisplayShowTextureRequest) Width() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("width"))
	return rv
}
func (g GTDisplayShowTextureRequest) SetWidth(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWidth:"), value)
}
func (g GTDisplayShowTextureRequest) Height() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("height"))
	return rv
}
func (g GTDisplayShowTextureRequest) SetHeight(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHeight:"), value)
}
