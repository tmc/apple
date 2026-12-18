// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureDescriptor] class.
var (
	_GTCaptureDescriptorClass     GTCaptureDescriptorClass
	_GTCaptureDescriptorClassOnce sync.Once
)

func getGTCaptureDescriptorClass() GTCaptureDescriptorClass {
	_GTCaptureDescriptorClassOnce.Do(func() {
		_GTCaptureDescriptorClass = GTCaptureDescriptorClass{class: objc.GetClass("GTCaptureDescriptor")}
	})
	return _GTCaptureDescriptorClass
}

// GetGTCaptureDescriptorClass returns the class object for GTCaptureDescriptor.
func GetGTCaptureDescriptorClass() GTCaptureDescriptorClass {
	return getGTCaptureDescriptorClass()
}

type GTCaptureDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureDescriptorClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureDescriptorClass) Alloc() GTCaptureDescriptor {
	rv := objc.SendIfResponds[GTCaptureDescriptor](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureDescriptor.CountMetalFXHistory]
//   - [GTCaptureDescriptor.SetCountMetalFXHistory]
//   - [GTCaptureDescriptor.IgnoreUnusedResources]
//   - [GTCaptureDescriptor.SetIgnoreUnusedResources]
//   - [GTCaptureDescriptor.IncludeBacktrace]
//   - [GTCaptureDescriptor.SetIncludeBacktrace]
//   - [GTCaptureDescriptor.IsToolsCapture]
//   - [GTCaptureDescriptor.SetIsToolsCapture]
//   - [GTCaptureDescriptor.OutputURL]
//   - [GTCaptureDescriptor.SetOutputURL]
//   - [GTCaptureDescriptor.SessionID]
//   - [GTCaptureDescriptor.SetSessionID]
//   - [GTCaptureDescriptor.StreamRef]
//   - [GTCaptureDescriptor.SetStreamRef]
//   - [GTCaptureDescriptor.SuspendAfterCapture]
//   - [GTCaptureDescriptor.SetSuspendAfterCapture]
//   - [GTCaptureDescriptor.TriggerHitsToEnd]
//   - [GTCaptureDescriptor.SetTriggerHitsToEnd]
//   - [GTCaptureDescriptor.TriggerHitsToStart]
//   - [GTCaptureDescriptor.SetTriggerHitsToStart]
type GTCaptureDescriptor struct {
	GTCaptureRequest
}

// GTCaptureDescriptorFromID constructs a [GTCaptureDescriptor] from an objc.ID.
func GTCaptureDescriptorFromID(id objc.ID) GTCaptureDescriptor {
	return GTCaptureDescriptor{GTCaptureRequest: GTCaptureRequestFromID(id)}
}

// Ensure GTCaptureDescriptor implements IGTCaptureDescriptor.
var _ IGTCaptureDescriptor = GTCaptureDescriptor{}

// An interface definition for the [GTCaptureDescriptor] class.
//
// # Methods
//
//   - [IGTCaptureDescriptor.CountMetalFXHistory]
//   - [IGTCaptureDescriptor.SetCountMetalFXHistory]
//   - [IGTCaptureDescriptor.IgnoreUnusedResources]
//   - [IGTCaptureDescriptor.SetIgnoreUnusedResources]
//   - [IGTCaptureDescriptor.IncludeBacktrace]
//   - [IGTCaptureDescriptor.SetIncludeBacktrace]
//   - [IGTCaptureDescriptor.IsToolsCapture]
//   - [IGTCaptureDescriptor.SetIsToolsCapture]
//   - [IGTCaptureDescriptor.OutputURL]
//   - [IGTCaptureDescriptor.SetOutputURL]
//   - [IGTCaptureDescriptor.SessionID]
//   - [IGTCaptureDescriptor.SetSessionID]
//   - [IGTCaptureDescriptor.StreamRef]
//   - [IGTCaptureDescriptor.SetStreamRef]
//   - [IGTCaptureDescriptor.SuspendAfterCapture]
//   - [IGTCaptureDescriptor.SetSuspendAfterCapture]
//   - [IGTCaptureDescriptor.TriggerHitsToEnd]
//   - [IGTCaptureDescriptor.SetTriggerHitsToEnd]
//   - [IGTCaptureDescriptor.TriggerHitsToStart]
//   - [IGTCaptureDescriptor.SetTriggerHitsToStart]
type IGTCaptureDescriptor interface {
	IGTCaptureRequest

	// Topic: Methods

	CountMetalFXHistory() uint64
	SetCountMetalFXHistory(value uint64)
	IgnoreUnusedResources() bool
	SetIgnoreUnusedResources(value bool)
	IncludeBacktrace() bool
	SetIncludeBacktrace(value bool)
	IsToolsCapture() bool
	SetIsToolsCapture(value bool)
	OutputURL() foundation.NSURL
	SetOutputURL(value foundation.NSURL)
	SessionID() uint64
	SetSessionID(value uint64)
	StreamRef() uint64
	SetStreamRef(value uint64)
	SuspendAfterCapture() bool
	SetSuspendAfterCapture(value bool)
	TriggerHitsToEnd() uint64
	SetTriggerHitsToEnd(value uint64)
	TriggerHitsToStart() uint64
	SetTriggerHitsToStart(value uint64)
}

// Init initializes the instance.
func (g GTCaptureDescriptor) Init() GTCaptureDescriptor {
	rv := objc.SendIfResponds[GTCaptureDescriptor](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureDescriptor) Autorelease() GTCaptureDescriptor {
	rv := objc.SendIfResponds[GTCaptureDescriptor](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureDescriptor creates a new GTCaptureDescriptor instance.
func NewGTCaptureDescriptor() GTCaptureDescriptor {
	class := getGTCaptureDescriptorClass()
	rv := objc.SendIfResponds[GTCaptureDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureDescriptorWithCoder(coder objectivec.IObject) GTCaptureDescriptor {
	instance := getGTCaptureDescriptorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureDescriptor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureDescriptorFromID(rv)
}

func NewGTCaptureDescriptorWithRequestID(id uint64) GTCaptureDescriptor {
	instance := getGTCaptureDescriptorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequestID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureDescriptor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequestID:"), id)
	return GTCaptureDescriptorFromID(rv)
}

func (g GTCaptureDescriptor) CountMetalFXHistory() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("countMetalFXHistory"))
	return rv
}
func (g GTCaptureDescriptor) SetCountMetalFXHistory(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCountMetalFXHistory:"), value)
}
func (g GTCaptureDescriptor) IgnoreUnusedResources() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("ignoreUnusedResources"))
	return rv
}
func (g GTCaptureDescriptor) SetIgnoreUnusedResources(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIgnoreUnusedResources:"), value)
}
func (g GTCaptureDescriptor) IncludeBacktrace() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("includeBacktrace"))
	return rv
}
func (g GTCaptureDescriptor) SetIncludeBacktrace(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIncludeBacktrace:"), value)
}
func (g GTCaptureDescriptor) IsToolsCapture() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isToolsCapture"))
	return rv
}
func (g GTCaptureDescriptor) SetIsToolsCapture(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIsToolsCapture:"), value)
}
func (g GTCaptureDescriptor) OutputURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("outputURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTCaptureDescriptor) SetOutputURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOutputURL:"), value)
}
func (g GTCaptureDescriptor) SessionID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("sessionID"))
	return rv
}
func (g GTCaptureDescriptor) SetSessionID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSessionID:"), value)
}
func (g GTCaptureDescriptor) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTCaptureDescriptor) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
func (g GTCaptureDescriptor) SuspendAfterCapture() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("suspendAfterCapture"))
	return rv
}
func (g GTCaptureDescriptor) SetSuspendAfterCapture(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSuspendAfterCapture:"), value)
}
func (g GTCaptureDescriptor) TriggerHitsToEnd() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("triggerHitsToEnd"))
	return rv
}
func (g GTCaptureDescriptor) SetTriggerHitsToEnd(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTriggerHitsToEnd:"), value)
}
func (g GTCaptureDescriptor) TriggerHitsToStart() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("triggerHitsToStart"))
	return rv
}
func (g GTCaptureDescriptor) SetTriggerHitsToStart(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTriggerHitsToStart:"), value)
}
