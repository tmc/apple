// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSRateLimitWindow] class.
var (
	_SSRateLimitWindowClass     SSRateLimitWindowClass
	_SSRateLimitWindowClassOnce sync.Once
)

func getSSRateLimitWindowClass() SSRateLimitWindowClass {
	_SSRateLimitWindowClassOnce.Do(func() {
		_SSRateLimitWindowClass = SSRateLimitWindowClass{class: objc.GetClass("SSRateLimitWindow")}
	})
	return _SSRateLimitWindowClass
}

// GetSSRateLimitWindowClass returns the class object for SSRateLimitWindow.
func GetSSRateLimitWindowClass() SSRateLimitWindowClass {
	return getSSRateLimitWindowClass()
}

type SSRateLimitWindowClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSRateLimitWindowClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSRateLimitWindowClass) Alloc() SSRateLimitWindow {
	rv := objc.SendIfResponds[SSRateLimitWindow](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSRateLimitWindow.BlockedHeartbeatBytes]
//   - [SSRateLimitWindow.BlockedHeartbeatCount]
//   - [SSRateLimitWindow.BlockedTransitionBytes]
//   - [SSRateLimitWindow.BlockedTransitionCount]
//   - [SSRateLimitWindow.BlockedVolatileBytes]
//   - [SSRateLimitWindow.BlockedVolatileCount]
//   - [SSRateLimitWindow.Domain]
//   - [SSRateLimitWindow.DurationMachContinuousTime]
//   - [SSRateLimitWindow.DurationMs]
//   - [SSRateLimitWindow.DurationNanoseconds]
//   - [SSRateLimitWindow.DurationSeconds]
//   - [SSRateLimitWindow.EndEvent]
//   - [SSRateLimitWindow.EndMachContinuousTime]
//   - [SSRateLimitWindow.EndMs]
//   - [SSRateLimitWindow.EndNanoseconds]
//   - [SSRateLimitWindow.EndSeconds]
//   - [SSRateLimitWindow.StartEvent]
//   - [SSRateLimitWindow.StartMachContinuousTime]
//   - [SSRateLimitWindow.StartMs]
//   - [SSRateLimitWindow.StartNanoseconds]
//   - [SSRateLimitWindow.StartSeconds]
//   - [SSRateLimitWindow.TimebaseRatio]
//   - [SSRateLimitWindow.InitWithDomainStartEventEndEventBlockedTransitionCountBlockedTransitionBytesBlockedHeartbeatCountBlockedHeartbeatBytesBlockedVolatileCountBlockedVolatileBytes]
//   - [SSRateLimitWindow.InitWithDomainStartEventEndEventNameToPlaceholderDict]
//   - [SSRateLimitWindow.DebugDescription]
//   - [SSRateLimitWindow.Description]
//   - [SSRateLimitWindow.Hash]
//   - [SSRateLimitWindow.Superclass]
type SSRateLimitWindow struct {
	objectivec.Object
}

// SSRateLimitWindowFromID constructs a [SSRateLimitWindow] from an objc.ID.
func SSRateLimitWindowFromID(id objc.ID) SSRateLimitWindow {
	return SSRateLimitWindow{objectivec.Object{ID: id}}
}

// Ensure SSRateLimitWindow implements ISSRateLimitWindow.
var _ ISSRateLimitWindow = SSRateLimitWindow{}

// An interface definition for the [SSRateLimitWindow] class.
//
// # Methods
//
//   - [ISSRateLimitWindow.BlockedHeartbeatBytes]
//   - [ISSRateLimitWindow.BlockedHeartbeatCount]
//   - [ISSRateLimitWindow.BlockedTransitionBytes]
//   - [ISSRateLimitWindow.BlockedTransitionCount]
//   - [ISSRateLimitWindow.BlockedVolatileBytes]
//   - [ISSRateLimitWindow.BlockedVolatileCount]
//   - [ISSRateLimitWindow.Domain]
//   - [ISSRateLimitWindow.DurationMachContinuousTime]
//   - [ISSRateLimitWindow.DurationMs]
//   - [ISSRateLimitWindow.DurationNanoseconds]
//   - [ISSRateLimitWindow.DurationSeconds]
//   - [ISSRateLimitWindow.EndEvent]
//   - [ISSRateLimitWindow.EndMachContinuousTime]
//   - [ISSRateLimitWindow.EndMs]
//   - [ISSRateLimitWindow.EndNanoseconds]
//   - [ISSRateLimitWindow.EndSeconds]
//   - [ISSRateLimitWindow.StartEvent]
//   - [ISSRateLimitWindow.StartMachContinuousTime]
//   - [ISSRateLimitWindow.StartMs]
//   - [ISSRateLimitWindow.StartNanoseconds]
//   - [ISSRateLimitWindow.StartSeconds]
//   - [ISSRateLimitWindow.TimebaseRatio]
//   - [ISSRateLimitWindow.InitWithDomainStartEventEndEventBlockedTransitionCountBlockedTransitionBytesBlockedHeartbeatCountBlockedHeartbeatBytesBlockedVolatileCountBlockedVolatileBytes]
//   - [ISSRateLimitWindow.InitWithDomainStartEventEndEventNameToPlaceholderDict]
//   - [ISSRateLimitWindow.DebugDescription]
//   - [ISSRateLimitWindow.Description]
//   - [ISSRateLimitWindow.Hash]
//   - [ISSRateLimitWindow.Superclass]
type ISSRateLimitWindow interface {
	objectivec.IObject

	// Topic: Methods

	BlockedHeartbeatBytes() uint64
	BlockedHeartbeatCount() uint64
	BlockedTransitionBytes() uint64
	BlockedTransitionCount() uint64
	BlockedVolatileBytes() uint64
	BlockedVolatileCount() uint64
	Domain() string
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EndEvent() ISSReportedStateEvent
	EndMachContinuousTime() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	StartEvent() ISSReportedStateEvent
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	TimebaseRatio() float64
	InitWithDomainStartEventEndEventBlockedTransitionCountBlockedTransitionBytesBlockedHeartbeatCountBlockedHeartbeatBytesBlockedVolatileCountBlockedVolatileBytes(domain objectivec.IObject, event objectivec.IObject, event2 objectivec.IObject, count uint64, bytes uint64, count2 uint64, bytes2 uint64, count3 uint64, bytes3 uint64) SSRateLimitWindow
	InitWithDomainStartEventEndEventNameToPlaceholderDict(domain objectivec.IObject, event objectivec.IObject, event2 objectivec.IObject, dict objectivec.IObject) SSRateLimitWindow
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSRateLimitWindow) Init() SSRateLimitWindow {
	rv := objc.SendIfResponds[SSRateLimitWindow](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSRateLimitWindow) Autorelease() SSRateLimitWindow {
	rv := objc.SendIfResponds[SSRateLimitWindow](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSRateLimitWindow creates a new SSRateLimitWindow instance.
func NewSSRateLimitWindow() SSRateLimitWindow {
	class := getSSRateLimitWindowClass()
	rv := objc.SendIfResponds[SSRateLimitWindow](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSRateLimitWindowWithDomainStartEventEndEventBlockedTransitionCountBlockedTransitionBytesBlockedHeartbeatCountBlockedHeartbeatBytesBlockedVolatileCountBlockedVolatileBytes(domain objectivec.IObject, event objectivec.IObject, event2 objectivec.IObject, count uint64, bytes uint64, count2 uint64, bytes2 uint64, count3 uint64, bytes3 uint64) SSRateLimitWindow {
	instance := getSSRateLimitWindowClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDomain:startEvent:endEvent:blockedTransitionCount:blockedTransitionBytes:blockedHeartbeatCount:blockedHeartbeatBytes:blockedVolatileCount:blockedVolatileBytes:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSRateLimitWindow{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDomain:startEvent:endEvent:blockedTransitionCount:blockedTransitionBytes:blockedHeartbeatCount:blockedHeartbeatBytes:blockedVolatileCount:blockedVolatileBytes:"), domain, event, event2, count, bytes, count2, bytes2, count3, bytes3)
	return SSRateLimitWindowFromID(rv)
}

func NewSSRateLimitWindowWithDomainStartEventEndEventNameToPlaceholderDict(domain objectivec.IObject, event objectivec.IObject, event2 objectivec.IObject, dict objectivec.IObject) SSRateLimitWindow {
	instance := getSSRateLimitWindowClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDomain:startEvent:endEvent:nameToPlaceholderDict:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSRateLimitWindow{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDomain:startEvent:endEvent:nameToPlaceholderDict:"), domain, event, event2, dict)
	return SSRateLimitWindowFromID(rv)
}

func (s SSRateLimitWindow) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSRateLimitWindow) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSRateLimitWindow) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSRateLimitWindow) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSRateLimitWindow) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSRateLimitWindow) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSRateLimitWindow) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSRateLimitWindow) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSRateLimitWindow) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSRateLimitWindow) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSRateLimitWindow) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSRateLimitWindow) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSRateLimitWindow) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSRateLimitWindow) InitWithDomainStartEventEndEventBlockedTransitionCountBlockedTransitionBytesBlockedHeartbeatCountBlockedHeartbeatBytesBlockedVolatileCountBlockedVolatileBytes(domain objectivec.IObject, event objectivec.IObject, event2 objectivec.IObject, count uint64, bytes uint64, count2 uint64, bytes2 uint64, count3 uint64, bytes3 uint64) SSRateLimitWindow {
	rv := objc.SendIfResponds[SSRateLimitWindow](s.ID, objc.Sel("initWithDomain:startEvent:endEvent:blockedTransitionCount:blockedTransitionBytes:blockedHeartbeatCount:blockedHeartbeatBytes:blockedVolatileCount:blockedVolatileBytes:"), domain, event, event2, count, bytes, count2, bytes2, count3, bytes3)
	return rv
}
func (s SSRateLimitWindow) InitWithDomainStartEventEndEventNameToPlaceholderDict(domain objectivec.IObject, event objectivec.IObject, event2 objectivec.IObject, dict objectivec.IObject) SSRateLimitWindow {
	rv := objc.SendIfResponds[SSRateLimitWindow](s.ID, objc.Sel("initWithDomain:startEvent:endEvent:nameToPlaceholderDict:"), domain, event, event2, dict)
	return rv
}

func (s SSRateLimitWindow) BlockedHeartbeatBytes() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("blockedHeartbeatBytes"))
	return rv
}
func (s SSRateLimitWindow) BlockedHeartbeatCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("blockedHeartbeatCount"))
	return rv
}
func (s SSRateLimitWindow) BlockedTransitionBytes() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("blockedTransitionBytes"))
	return rv
}
func (s SSRateLimitWindow) BlockedTransitionCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("blockedTransitionCount"))
	return rv
}
func (s SSRateLimitWindow) BlockedVolatileBytes() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("blockedVolatileBytes"))
	return rv
}
func (s SSRateLimitWindow) BlockedVolatileCount() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("blockedVolatileCount"))
	return rv
}
func (s SSRateLimitWindow) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSRateLimitWindow) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSRateLimitWindow) Domain() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("domain"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSRateLimitWindow) EndEvent() ISSReportedStateEvent {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endEvent"))
	return SSReportedStateEventFromID(objc.ID(rv))
}
func (s SSRateLimitWindow) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSRateLimitWindow) StartEvent() ISSReportedStateEvent {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startEvent"))
	return SSReportedStateEventFromID(objc.ID(rv))
}
func (s SSRateLimitWindow) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
