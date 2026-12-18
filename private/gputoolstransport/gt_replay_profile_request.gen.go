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

// The class instance for the [GTReplayProfileRequest] class.
var (
	_GTReplayProfileRequestClass     GTReplayProfileRequestClass
	_GTReplayProfileRequestClassOnce sync.Once
)

func getGTReplayProfileRequestClass() GTReplayProfileRequestClass {
	_GTReplayProfileRequestClassOnce.Do(func() {
		_GTReplayProfileRequestClass = GTReplayProfileRequestClass{class: objc.GetClass("GTReplayProfileRequest")}
	})
	return _GTReplayProfileRequestClass
}

// GetGTReplayProfileRequestClass returns the class object for GTReplayProfileRequest.
func GetGTReplayProfileRequestClass() GTReplayProfileRequestClass {
	return getGTReplayProfileRequestClass()
}

type GTReplayProfileRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayProfileRequestClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayProfileRequestClass) Alloc() GTReplayProfileRequest {
	rv := objc.SendIfResponds[GTReplayProfileRequest](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayProfileRequest.Priority]
//   - [GTReplayProfileRequest.SetPriority]
//   - [GTReplayProfileRequest.ProfileData]
//   - [GTReplayProfileRequest.SetProfileData]
//   - [GTReplayProfileRequest.ProfileDataVersion]
//   - [GTReplayProfileRequest.SetProfileDataVersion]
//   - [GTReplayProfileRequest.SetStreamHandler]
type GTReplayProfileRequest struct {
	GTReplayRequest
}

// GTReplayProfileRequestFromID constructs a [GTReplayProfileRequest] from an objc.ID.
func GTReplayProfileRequestFromID(id objc.ID) GTReplayProfileRequest {
	return GTReplayProfileRequest{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayProfileRequest implements IGTReplayProfileRequest.
var _ IGTReplayProfileRequest = GTReplayProfileRequest{}

// An interface definition for the [GTReplayProfileRequest] class.
//
// # Methods
//
//   - [IGTReplayProfileRequest.Priority]
//   - [IGTReplayProfileRequest.SetPriority]
//   - [IGTReplayProfileRequest.ProfileData]
//   - [IGTReplayProfileRequest.SetProfileData]
//   - [IGTReplayProfileRequest.ProfileDataVersion]
//   - [IGTReplayProfileRequest.SetProfileDataVersion]
//   - [IGTReplayProfileRequest.SetStreamHandler]
type IGTReplayProfileRequest interface {
	IGTReplayRequest

	// Topic: Methods

	Priority() uint32
	SetPriority(value uint32)
	ProfileData() foundation.NSData
	SetProfileData(value foundation.NSData)
	ProfileDataVersion() int32
	SetProfileDataVersion(value int32)
	SetStreamHandler(handler VoidHandler)
}

// Init initializes the instance.
func (g GTReplayProfileRequest) Init() GTReplayProfileRequest {
	rv := objc.SendIfResponds[GTReplayProfileRequest](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayProfileRequest) Autorelease() GTReplayProfileRequest {
	rv := objc.SendIfResponds[GTReplayProfileRequest](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayProfileRequest creates a new GTReplayProfileRequest instance.
func NewGTReplayProfileRequest() GTReplayProfileRequest {
	class := getGTReplayProfileRequestClass()
	rv := objc.SendIfResponds[GTReplayProfileRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayProfileRequestNoRequestID() GTReplayProfileRequest {
	instance := getGTReplayProfileRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initNoRequestID")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayProfileRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayProfileRequestFromID(rv)
}

func NewGTReplayProfileRequestWithCoder(coder objectivec.IObject) GTReplayProfileRequest {
	instance := getGTReplayProfileRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayProfileRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayProfileRequestFromID(rv)
}

func (g GTReplayProfileRequest) SetStreamHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamHandler:"), _block0)
}

func (g GTReplayProfileRequest) Priority() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("priority"))
	return rv
}
func (g GTReplayProfileRequest) SetPriority(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPriority:"), value)
}
func (g GTReplayProfileRequest) ProfileData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("profileData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTReplayProfileRequest) SetProfileData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProfileData:"), value)
}
func (g GTReplayProfileRequest) ProfileDataVersion() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("profileDataVersion"))
	return rv
}
func (g GTReplayProfileRequest) SetProfileDataVersion(value int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProfileDataVersion:"), value)
}

// SetStreamHandlerSync is a synchronous wrapper around [GTReplayProfileRequest.SetStreamHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTReplayProfileRequest) SetStreamHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetStreamHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
