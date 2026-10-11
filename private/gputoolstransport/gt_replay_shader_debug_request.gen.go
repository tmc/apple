// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayShaderDebugRequest] class.
var (
	_GTReplayShaderDebugRequestClass     GTReplayShaderDebugRequestClass
	_GTReplayShaderDebugRequestClassOnce sync.Once
)

func getGTReplayShaderDebugRequestClass() GTReplayShaderDebugRequestClass {
	_GTReplayShaderDebugRequestClassOnce.Do(func() {
		_GTReplayShaderDebugRequestClass = GTReplayShaderDebugRequestClass{class: objc.GetClass("GTReplayShaderDebugRequest")}
	})
	return _GTReplayShaderDebugRequestClass
}

// GetGTReplayShaderDebugRequestClass returns the class object for GTReplayShaderDebugRequest.
func GetGTReplayShaderDebugRequestClass() GTReplayShaderDebugRequestClass {
	return getGTReplayShaderDebugRequestClass()
}

type GTReplayShaderDebugRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayShaderDebugRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayShaderDebugRequestClass) Alloc() GTReplayShaderDebugRequest {
	rv := objc.SendIfResponds[GTReplayShaderDebugRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayShaderDebugRequest.CompletionHandler]
//   - [GTReplayShaderDebugRequest.SetCompletionHandler]
//   - [GTReplayShaderDebugRequest.DispatchUID]
//   - [GTReplayShaderDebugRequest.SetDispatchUID]
//   - [GTReplayShaderDebugRequest.ProgramDataVersion]
//   - [GTReplayShaderDebugRequest.SetProgramDataVersion]
//   - [GTReplayShaderDebugRequest.ProgramData]
//   - [GTReplayShaderDebugRequest.SetProgramData]
type GTReplayShaderDebugRequest struct {
	GTReplayRequest
}

// GTReplayShaderDebugRequestFromID constructs a [GTReplayShaderDebugRequest] from an objc.ID.
func GTReplayShaderDebugRequestFromID(id objc.ID) GTReplayShaderDebugRequest {
	return GTReplayShaderDebugRequest{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayShaderDebugRequest implements IGTReplayShaderDebugRequest.
var _ IGTReplayShaderDebugRequest = GTReplayShaderDebugRequest{}

// An interface definition for the [GTReplayShaderDebugRequest] class.
//
// # Methods
//
//   - [IGTReplayShaderDebugRequest.CompletionHandler]
//   - [IGTReplayShaderDebugRequest.SetCompletionHandler]
//   - [IGTReplayShaderDebugRequest.DispatchUID]
//   - [IGTReplayShaderDebugRequest.SetDispatchUID]
//   - [IGTReplayShaderDebugRequest.ProgramDataVersion]
//   - [IGTReplayShaderDebugRequest.SetProgramDataVersion]
//   - [IGTReplayShaderDebugRequest.ProgramData]
//   - [IGTReplayShaderDebugRequest.SetProgramData]
type IGTReplayShaderDebugRequest interface {
	IGTReplayRequest

	// Topic: Methods

	CompletionHandler() unsafe.Pointer
	SetCompletionHandler(value unsafe.Pointer)
	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	ProgramDataVersion() int
	SetProgramDataVersion(value int)
	ProgramData() foundation.NSData
	SetProgramData(value foundation.NSData)
}

// Init initializes the instance.
func (g GTReplayShaderDebugRequest) Init() GTReplayShaderDebugRequest {
	rv := objc.SendIfResponds[GTReplayShaderDebugRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayShaderDebugRequest) Autorelease() GTReplayShaderDebugRequest {
	rv := objc.SendIfResponds[GTReplayShaderDebugRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayShaderDebugRequest creates a new GTReplayShaderDebugRequest instance.
func NewGTReplayShaderDebugRequest() GTReplayShaderDebugRequest {
	class := getGTReplayShaderDebugRequestClass()
	rv := objc.SendIfResponds[GTReplayShaderDebugRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayShaderDebugRequestNoRequestID() GTReplayShaderDebugRequest {
	instance := getGTReplayShaderDebugRequestClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayShaderDebugRequestFromID(rv)
}

func NewGTReplayShaderDebugRequestWithCoder(coder objectivec.IObject) GTReplayShaderDebugRequest {
	instance := getGTReplayShaderDebugRequestClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayShaderDebugRequestFromID(rv)
}

func (g GTReplayShaderDebugRequest) CompletionHandler() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("completionHandler"))
	return rv
}
func (g GTReplayShaderDebugRequest) SetCompletionHandler(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), value)
}
func (g GTReplayShaderDebugRequest) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayShaderDebugRequest) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayShaderDebugRequest) ProgramDataVersion() int {
	rv := objc.SendIfResponds[int](g.ID, objc.Sel("programDataVersion"))
	return rv
}
func (g GTReplayShaderDebugRequest) SetProgramDataVersion(value int) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProgramDataVersion:"), value)
}
func (g GTReplayShaderDebugRequest) ProgramData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("programData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTReplayShaderDebugRequest) SetProgramData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProgramData:"), value)
}
