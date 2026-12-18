// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
)

// The class instance for the [MTLCaptureDescriptorInternal] class.
var (
	_MTLCaptureDescriptorInternalClass     MTLCaptureDescriptorInternalClass
	_MTLCaptureDescriptorInternalClassOnce sync.Once
)

func getMTLCaptureDescriptorInternalClass() MTLCaptureDescriptorInternalClass {
	_MTLCaptureDescriptorInternalClassOnce.Do(func() {
		_MTLCaptureDescriptorInternalClass = MTLCaptureDescriptorInternalClass{class: objc.GetClass("MTLCaptureDescriptorInternal")}
	})
	return _MTLCaptureDescriptorInternalClass
}

// GetMTLCaptureDescriptorInternalClass returns the class object for MTLCaptureDescriptorInternal.
func GetMTLCaptureDescriptorInternalClass() MTLCaptureDescriptorInternalClass {
	return getMTLCaptureDescriptorInternalClass()
}

type MTLCaptureDescriptorInternalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLCaptureDescriptorInternalClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLCaptureDescriptorInternalClass) Alloc() MTLCaptureDescriptorInternal {
	rv := objc.SendIfResponds[MTLCaptureDescriptorInternal](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLCaptureDescriptorInternal.ApiTriggeredCapture]
//   - [MTLCaptureDescriptorInternal.SetApiTriggeredCapture]
//   - [MTLCaptureDescriptorInternal.CaptureMode]
//   - [MTLCaptureDescriptorInternal.SetCaptureMode]
//   - [MTLCaptureDescriptorInternal.CountMetalFXHistory]
//   - [MTLCaptureDescriptorInternal.SetCountMetalFXHistory]
//   - [MTLCaptureDescriptorInternal.IgnoreUnusedResources]
//   - [MTLCaptureDescriptorInternal.SetIgnoreUnusedResources]
//   - [MTLCaptureDescriptorInternal.IncludeBacktrace]
//   - [MTLCaptureDescriptorInternal.SetIncludeBacktrace]
//   - [MTLCaptureDescriptorInternal.SessionID]
//   - [MTLCaptureDescriptorInternal.SetSessionID]
//   - [MTLCaptureDescriptorInternal.SetCompletionHandler]
//   - [MTLCaptureDescriptorInternal.SuspendAfterCapture]
//   - [MTLCaptureDescriptorInternal.SetSuspendAfterCapture]
//   - [MTLCaptureDescriptorInternal.ToolTriggeredCapture]
//   - [MTLCaptureDescriptorInternal.SetToolTriggeredCapture]
//   - [MTLCaptureDescriptorInternal.TriggerHitsToEnd]
//   - [MTLCaptureDescriptorInternal.SetTriggerHitsToEnd]
//   - [MTLCaptureDescriptorInternal.TriggerHitsToStart]
//   - [MTLCaptureDescriptorInternal.SetTriggerHitsToStart]
type MTLCaptureDescriptorInternal struct {
	metal.MTLCaptureDescriptor
}

// MTLCaptureDescriptorInternalFromID constructs a [MTLCaptureDescriptorInternal] from an objc.ID.
func MTLCaptureDescriptorInternalFromID(id objc.ID) MTLCaptureDescriptorInternal {
	return MTLCaptureDescriptorInternal{MTLCaptureDescriptor: metal.MTLCaptureDescriptorFromID(id)}
}

// Ensure MTLCaptureDescriptorInternal implements IMTLCaptureDescriptorInternal.
var _ IMTLCaptureDescriptorInternal = MTLCaptureDescriptorInternal{}

// An interface definition for the [MTLCaptureDescriptorInternal] class.
//
// # Methods
//
//   - [IMTLCaptureDescriptorInternal.ApiTriggeredCapture]
//   - [IMTLCaptureDescriptorInternal.SetApiTriggeredCapture]
//   - [IMTLCaptureDescriptorInternal.CaptureMode]
//   - [IMTLCaptureDescriptorInternal.SetCaptureMode]
//   - [IMTLCaptureDescriptorInternal.CountMetalFXHistory]
//   - [IMTLCaptureDescriptorInternal.SetCountMetalFXHistory]
//   - [IMTLCaptureDescriptorInternal.IgnoreUnusedResources]
//   - [IMTLCaptureDescriptorInternal.SetIgnoreUnusedResources]
//   - [IMTLCaptureDescriptorInternal.IncludeBacktrace]
//   - [IMTLCaptureDescriptorInternal.SetIncludeBacktrace]
//   - [IMTLCaptureDescriptorInternal.SessionID]
//   - [IMTLCaptureDescriptorInternal.SetSessionID]
//   - [IMTLCaptureDescriptorInternal.SetCompletionHandler]
//   - [IMTLCaptureDescriptorInternal.SuspendAfterCapture]
//   - [IMTLCaptureDescriptorInternal.SetSuspendAfterCapture]
//   - [IMTLCaptureDescriptorInternal.ToolTriggeredCapture]
//   - [IMTLCaptureDescriptorInternal.SetToolTriggeredCapture]
//   - [IMTLCaptureDescriptorInternal.TriggerHitsToEnd]
//   - [IMTLCaptureDescriptorInternal.SetTriggerHitsToEnd]
//   - [IMTLCaptureDescriptorInternal.TriggerHitsToStart]
//   - [IMTLCaptureDescriptorInternal.SetTriggerHitsToStart]
type IMTLCaptureDescriptorInternal interface {
	metal.IMTLCaptureDescriptor

	// Topic: Methods

	ApiTriggeredCapture() bool
	SetApiTriggeredCapture(value bool)
	CaptureMode() uint64
	SetCaptureMode(value uint64)
	CountMetalFXHistory() uint64
	SetCountMetalFXHistory(value uint64)
	IgnoreUnusedResources() bool
	SetIgnoreUnusedResources(value bool)
	IncludeBacktrace() bool
	SetIncludeBacktrace(value bool)
	SessionID() uint64
	SetSessionID(value uint64)
	SetCompletionHandler(handler ErrorHandler)
	SuspendAfterCapture() bool
	SetSuspendAfterCapture(value bool)
	ToolTriggeredCapture() bool
	SetToolTriggeredCapture(value bool)
	TriggerHitsToEnd() uint64
	SetTriggerHitsToEnd(value uint64)
	TriggerHitsToStart() uint64
	SetTriggerHitsToStart(value uint64)
}

// Init initializes the instance.
func (m MTLCaptureDescriptorInternal) Init() MTLCaptureDescriptorInternal {
	rv := objc.SendIfResponds[MTLCaptureDescriptorInternal](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLCaptureDescriptorInternal) Autorelease() MTLCaptureDescriptorInternal {
	rv := objc.SendIfResponds[MTLCaptureDescriptorInternal](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLCaptureDescriptorInternal creates a new MTLCaptureDescriptorInternal instance.
func NewMTLCaptureDescriptorInternal() MTLCaptureDescriptorInternal {
	class := getMTLCaptureDescriptorInternalClass()
	rv := objc.SendIfResponds[MTLCaptureDescriptorInternal](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (m MTLCaptureDescriptorInternal) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCompletionHandler:"), _block0)
}

func (m MTLCaptureDescriptorInternal) ApiTriggeredCapture() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("apiTriggeredCapture"))
	return rv
}
func (m MTLCaptureDescriptorInternal) SetApiTriggeredCapture(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setApiTriggeredCapture:"), value)
}
func (m MTLCaptureDescriptorInternal) CaptureMode() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("captureMode"))
	return rv
}
func (m MTLCaptureDescriptorInternal) SetCaptureMode(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCaptureMode:"), value)
}
func (m MTLCaptureDescriptorInternal) CountMetalFXHistory() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("countMetalFXHistory"))
	return rv
}
func (m MTLCaptureDescriptorInternal) SetCountMetalFXHistory(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCountMetalFXHistory:"), value)
}
func (m MTLCaptureDescriptorInternal) IgnoreUnusedResources() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("ignoreUnusedResources"))
	return rv
}
func (m MTLCaptureDescriptorInternal) SetIgnoreUnusedResources(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setIgnoreUnusedResources:"), value)
}
func (m MTLCaptureDescriptorInternal) IncludeBacktrace() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("includeBacktrace"))
	return rv
}
func (m MTLCaptureDescriptorInternal) SetIncludeBacktrace(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setIncludeBacktrace:"), value)
}
func (m MTLCaptureDescriptorInternal) SessionID() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("sessionID"))
	return rv
}
func (m MTLCaptureDescriptorInternal) SetSessionID(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSessionID:"), value)
}
func (m MTLCaptureDescriptorInternal) SuspendAfterCapture() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("suspendAfterCapture"))
	return rv
}
func (m MTLCaptureDescriptorInternal) SetSuspendAfterCapture(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSuspendAfterCapture:"), value)
}
func (m MTLCaptureDescriptorInternal) ToolTriggeredCapture() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("toolTriggeredCapture"))
	return rv
}
func (m MTLCaptureDescriptorInternal) SetToolTriggeredCapture(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setToolTriggeredCapture:"), value)
}
func (m MTLCaptureDescriptorInternal) TriggerHitsToEnd() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("triggerHitsToEnd"))
	return rv
}
func (m MTLCaptureDescriptorInternal) SetTriggerHitsToEnd(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTriggerHitsToEnd:"), value)
}
func (m MTLCaptureDescriptorInternal) TriggerHitsToStart() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("triggerHitsToStart"))
	return rv
}
func (m MTLCaptureDescriptorInternal) SetTriggerHitsToStart(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTriggerHitsToStart:"), value)
}

// Set is a synchronous wrapper around [MTLCaptureDescriptorInternal.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MTLCaptureDescriptorInternal) Set(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.SetCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
