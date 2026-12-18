// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [GTReplayShaderDebugRequest.ProgramData]
//   - [GTReplayShaderDebugRequest.SetProgramData]
//   - [GTReplayShaderDebugRequest.ProgramDataVersion]
//   - [GTReplayShaderDebugRequest.SetProgramDataVersion]
//   - [GTReplayShaderDebugRequest.SetCompletionHandler]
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
//   - [IGTReplayShaderDebugRequest.ProgramData]
//   - [IGTReplayShaderDebugRequest.SetProgramData]
//   - [IGTReplayShaderDebugRequest.ProgramDataVersion]
//   - [IGTReplayShaderDebugRequest.SetProgramDataVersion]
//   - [IGTReplayShaderDebugRequest.SetCompletionHandler]
type IGTReplayShaderDebugRequest interface {
	IGTReplayRequest

	// Topic: Methods

	ProgramData() foundation.NSData
	SetProgramData(value foundation.NSData)
	ProgramDataVersion() int32
	SetProgramDataVersion(value int32)
	SetCompletionHandler(handler ErrorHandler)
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayShaderDebugRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayShaderDebugRequestFromID(rv)
}

func NewGTReplayShaderDebugRequestWithCoder(coder objectivec.IObject) GTReplayShaderDebugRequest {
	instance := getGTReplayShaderDebugRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayShaderDebugRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayShaderDebugRequestFromID(rv)
}

func (g GTReplayShaderDebugRequest) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompletionHandler:"), _block0)
}

func (g GTReplayShaderDebugRequest) ProgramData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("programData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTReplayShaderDebugRequest) SetProgramData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProgramData:"), value)
}
func (g GTReplayShaderDebugRequest) ProgramDataVersion() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("programDataVersion"))
	return rv
}
func (g GTReplayShaderDebugRequest) SetProgramDataVersion(value int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProgramDataVersion:"), value)
}

// Set is a synchronous wrapper around [GTReplayShaderDebugRequest.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTReplayShaderDebugRequest) Set(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.SetCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
