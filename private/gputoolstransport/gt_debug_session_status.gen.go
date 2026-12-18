// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugSessionStatus] class.
var (
	_GTDebugSessionStatusClass     GTDebugSessionStatusClass
	_GTDebugSessionStatusClassOnce sync.Once
)

func getGTDebugSessionStatusClass() GTDebugSessionStatusClass {
	_GTDebugSessionStatusClassOnce.Do(func() {
		_GTDebugSessionStatusClass = GTDebugSessionStatusClass{class: objc.GetClass("GTDebugSessionStatus")}
	})
	return _GTDebugSessionStatusClass
}

// GetGTDebugSessionStatusClass returns the class object for GTDebugSessionStatus.
func GetGTDebugSessionStatusClass() GTDebugSessionStatusClass {
	return getGTDebugSessionStatusClass()
}

type GTDebugSessionStatusClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugSessionStatusClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugSessionStatusClass) Alloc() GTDebugSessionStatus {
	rv := objc.SendIfResponds[GTDebugSessionStatus](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugSessionStatus.AnchorName]
//   - [GTDebugSessionStatus.SetAnchorName]
//   - [GTDebugSessionStatus.AnchorPID]
//   - [GTDebugSessionStatus.SetAnchorPID]
//   - [GTDebugSessionStatus.CurrentURL]
//   - [GTDebugSessionStatus.SetCurrentURL]
//   - [GTDebugSessionStatus.DeviceName]
//   - [GTDebugSessionStatus.SetDeviceName]
//   - [GTDebugSessionStatus.EncodeWithCoder]
//   - [GTDebugSessionStatus.IdleTimeRemaining]
//   - [GTDebugSessionStatus.SetIdleTimeRemaining]
//   - [GTDebugSessionStatus.LoadedProfileSessionIndex]
//   - [GTDebugSessionStatus.SetLoadedProfileSessionIndex]
//   - [GTDebugSessionStatus.ProfileState]
//   - [GTDebugSessionStatus.SetProfileState]
//   - [GTDebugSessionStatus.ReplayerStatus]
//   - [GTDebugSessionStatus.SetReplayerStatus]
//   - [GTDebugSessionStatus.SessionID]
//   - [GTDebugSessionStatus.SetSessionID]
//   - [GTDebugSessionStatus.TraceSummary]
//   - [GTDebugSessionStatus.SetTraceSummary]
//   - [GTDebugSessionStatus.TraceURL]
//   - [GTDebugSessionStatus.SetTraceURL]
//   - [GTDebugSessionStatus.InitWithCoder]
type GTDebugSessionStatus struct {
	objectivec.Object
}

// GTDebugSessionStatusFromID constructs a [GTDebugSessionStatus] from an objc.ID.
func GTDebugSessionStatusFromID(id objc.ID) GTDebugSessionStatus {
	return GTDebugSessionStatus{objectivec.Object{ID: id}}
}

// Ensure GTDebugSessionStatus implements IGTDebugSessionStatus.
var _ IGTDebugSessionStatus = GTDebugSessionStatus{}

// An interface definition for the [GTDebugSessionStatus] class.
//
// # Methods
//
//   - [IGTDebugSessionStatus.AnchorName]
//   - [IGTDebugSessionStatus.SetAnchorName]
//   - [IGTDebugSessionStatus.AnchorPID]
//   - [IGTDebugSessionStatus.SetAnchorPID]
//   - [IGTDebugSessionStatus.CurrentURL]
//   - [IGTDebugSessionStatus.SetCurrentURL]
//   - [IGTDebugSessionStatus.DeviceName]
//   - [IGTDebugSessionStatus.SetDeviceName]
//   - [IGTDebugSessionStatus.EncodeWithCoder]
//   - [IGTDebugSessionStatus.IdleTimeRemaining]
//   - [IGTDebugSessionStatus.SetIdleTimeRemaining]
//   - [IGTDebugSessionStatus.LoadedProfileSessionIndex]
//   - [IGTDebugSessionStatus.SetLoadedProfileSessionIndex]
//   - [IGTDebugSessionStatus.ProfileState]
//   - [IGTDebugSessionStatus.SetProfileState]
//   - [IGTDebugSessionStatus.ReplayerStatus]
//   - [IGTDebugSessionStatus.SetReplayerStatus]
//   - [IGTDebugSessionStatus.SessionID]
//   - [IGTDebugSessionStatus.SetSessionID]
//   - [IGTDebugSessionStatus.TraceSummary]
//   - [IGTDebugSessionStatus.SetTraceSummary]
//   - [IGTDebugSessionStatus.TraceURL]
//   - [IGTDebugSessionStatus.SetTraceURL]
//   - [IGTDebugSessionStatus.InitWithCoder]
type IGTDebugSessionStatus interface {
	objectivec.IObject

	// Topic: Methods

	AnchorName() string
	SetAnchorName(value string)
	AnchorPID() int32
	SetAnchorPID(value int32)
	CurrentURL() string
	SetCurrentURL(value string)
	DeviceName() string
	SetDeviceName(value string)
	EncodeWithCoder(coder foundation.INSCoder)
	IdleTimeRemaining() float64
	SetIdleTimeRemaining(value float64)
	LoadedProfileSessionIndex() int64
	SetLoadedProfileSessionIndex(value int64)
	ProfileState() int64
	SetProfileState(value int64)
	ReplayerStatus() IGTDebugReplayerStatus
	SetReplayerStatus(value IGTDebugReplayerStatus)
	SessionID() string
	SetSessionID(value string)
	TraceSummary() string
	SetTraceSummary(value string)
	TraceURL() foundation.NSURL
	SetTraceURL(value foundation.NSURL)
	InitWithCoder(coder foundation.INSCoder) GTDebugSessionStatus
}

// Init initializes the instance.
func (g GTDebugSessionStatus) Init() GTDebugSessionStatus {
	rv := objc.SendIfResponds[GTDebugSessionStatus](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugSessionStatus) Autorelease() GTDebugSessionStatus {
	rv := objc.SendIfResponds[GTDebugSessionStatus](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugSessionStatus creates a new GTDebugSessionStatus instance.
func NewGTDebugSessionStatus() GTDebugSessionStatus {
	class := getGTDebugSessionStatusClass()
	rv := objc.SendIfResponds[GTDebugSessionStatus](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugSessionStatusWithCoder(coder objectivec.IObject) GTDebugSessionStatus {
	instance := getGTDebugSessionStatusClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugSessionStatus{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugSessionStatusFromID(rv)
}

func (g GTDebugSessionStatus) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugSessionStatus) InitWithCoder(coder foundation.INSCoder) GTDebugSessionStatus {
	rv := objc.SendIfResponds[GTDebugSessionStatus](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugSessionStatusClass GTDebugSessionStatusClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugSessionStatusClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugSessionStatus) AnchorName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("anchorName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugSessionStatus) SetAnchorName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAnchorName:"), objc.String(value))
}
func (g GTDebugSessionStatus) AnchorPID() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("anchorPID"))
	return rv
}
func (g GTDebugSessionStatus) SetAnchorPID(value int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAnchorPID:"), value)
}
func (g GTDebugSessionStatus) CurrentURL() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("currentURL"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugSessionStatus) SetCurrentURL(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCurrentURL:"), objc.String(value))
}
func (g GTDebugSessionStatus) DeviceName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugSessionStatus) SetDeviceName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDeviceName:"), objc.String(value))
}
func (g GTDebugSessionStatus) IdleTimeRemaining() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("idleTimeRemaining"))
	return rv
}
func (g GTDebugSessionStatus) SetIdleTimeRemaining(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIdleTimeRemaining:"), value)
}
func (g GTDebugSessionStatus) LoadedProfileSessionIndex() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("loadedProfileSessionIndex"))
	return rv
}
func (g GTDebugSessionStatus) SetLoadedProfileSessionIndex(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLoadedProfileSessionIndex:"), value)
}
func (g GTDebugSessionStatus) ProfileState() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("profileState"))
	return rv
}
func (g GTDebugSessionStatus) SetProfileState(value int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProfileState:"), value)
}
func (g GTDebugSessionStatus) ReplayerStatus() IGTDebugReplayerStatus {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("replayerStatus"))
	return GTDebugReplayerStatusFromID(objc.ID(rv))
}
func (g GTDebugSessionStatus) SetReplayerStatus(value IGTDebugReplayerStatus) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReplayerStatus:"), value)
}
func (g GTDebugSessionStatus) SessionID() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sessionID"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugSessionStatus) SetSessionID(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSessionID:"), objc.String(value))
}
func (g GTDebugSessionStatus) TraceSummary() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("traceSummary"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugSessionStatus) SetTraceSummary(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTraceSummary:"), objc.String(value))
}
func (g GTDebugSessionStatus) TraceURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("traceURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTDebugSessionStatus) SetTraceURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTraceURL:"), value)
}
