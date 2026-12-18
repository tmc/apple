// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugProfileRunRequest] class.
var (
	_GTDebugProfileRunRequestClass     GTDebugProfileRunRequestClass
	_GTDebugProfileRunRequestClassOnce sync.Once
)

func getGTDebugProfileRunRequestClass() GTDebugProfileRunRequestClass {
	_GTDebugProfileRunRequestClassOnce.Do(func() {
		_GTDebugProfileRunRequestClass = GTDebugProfileRunRequestClass{class: objc.GetClass("GTDebugProfileRunRequest")}
	})
	return _GTDebugProfileRunRequestClass
}

// GetGTDebugProfileRunRequestClass returns the class object for GTDebugProfileRunRequest.
func GetGTDebugProfileRunRequestClass() GTDebugProfileRunRequestClass {
	return getGTDebugProfileRunRequestClass()
}

type GTDebugProfileRunRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugProfileRunRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugProfileRunRequestClass) Alloc() GTDebugProfileRunRequest {
	rv := objc.SendIfResponds[GTDebugProfileRunRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugProfileRunRequest.Embed]
//   - [GTDebugProfileRunRequest.SetEmbed]
//   - [GTDebugProfileRunRequest.EncodeWithCoder]
//   - [GTDebugProfileRunRequest.ExecMode]
//   - [GTDebugProfileRunRequest.SetExecMode]
//   - [GTDebugProfileRunRequest.GpuState]
//   - [GTDebugProfileRunRequest.SetGpuState]
//   - [GTDebugProfileRunRequest.InitWithCoder]
type GTDebugProfileRunRequest struct {
	objectivec.Object
}

// GTDebugProfileRunRequestFromID constructs a [GTDebugProfileRunRequest] from an objc.ID.
func GTDebugProfileRunRequestFromID(id objc.ID) GTDebugProfileRunRequest {
	return GTDebugProfileRunRequest{objectivec.Object{ID: id}}
}

// Ensure GTDebugProfileRunRequest implements IGTDebugProfileRunRequest.
var _ IGTDebugProfileRunRequest = GTDebugProfileRunRequest{}

// An interface definition for the [GTDebugProfileRunRequest] class.
//
// # Methods
//
//   - [IGTDebugProfileRunRequest.Embed]
//   - [IGTDebugProfileRunRequest.SetEmbed]
//   - [IGTDebugProfileRunRequest.EncodeWithCoder]
//   - [IGTDebugProfileRunRequest.ExecMode]
//   - [IGTDebugProfileRunRequest.SetExecMode]
//   - [IGTDebugProfileRunRequest.GpuState]
//   - [IGTDebugProfileRunRequest.SetGpuState]
//   - [IGTDebugProfileRunRequest.InitWithCoder]
type IGTDebugProfileRunRequest interface {
	objectivec.IObject

	// Topic: Methods

	Embed() bool
	SetEmbed(value bool)
	EncodeWithCoder(coder foundation.INSCoder)
	ExecMode() int64
	SetExecMode(value int64)
	GpuState() int64
	SetGpuState(value int64)
	InitWithCoder(coder foundation.INSCoder) GTDebugProfileRunRequest
}

// Init initializes the instance.
func (g GTDebugProfileRunRequest) Init() GTDebugProfileRunRequest {
	rv := objc.SendIfResponds[GTDebugProfileRunRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugProfileRunRequest) Autorelease() GTDebugProfileRunRequest {
	rv := objc.SendIfResponds[GTDebugProfileRunRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugProfileRunRequest creates a new GTDebugProfileRunRequest instance.
func NewGTDebugProfileRunRequest() GTDebugProfileRunRequest {
	class := getGTDebugProfileRunRequestClass()
	rv := objc.SendIfResponds[GTDebugProfileRunRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugProfileRunRequestWithCoder(coder objectivec.IObject) GTDebugProfileRunRequest {
	instance := getGTDebugProfileRunRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugProfileRunRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugProfileRunRequestFromID(rv)
}

func (g GTDebugProfileRunRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugProfileRunRequest) InitWithCoder(coder foundation.INSCoder) GTDebugProfileRunRequest {
	rv := objc.SendIfResponds[GTDebugProfileRunRequest](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugProfileRunRequestClass GTDebugProfileRunRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugProfileRunRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugProfileRunRequest) Embed() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("embed"))
	return rv
}
func (g GTDebugProfileRunRequest) SetEmbed(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEmbed:"), value)
}
func (g GTDebugProfileRunRequest) ExecMode() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("execMode"))
	return rv
}
func (g GTDebugProfileRunRequest) SetExecMode(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setExecMode:"), value)
}
func (g GTDebugProfileRunRequest) GpuState() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("gpuState"))
	return rv
}
func (g GTDebugProfileRunRequest) SetGpuState(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGpuState:"), value)
}
