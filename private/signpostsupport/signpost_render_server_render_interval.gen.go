// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostRenderServerRenderInterval] class.
var (
	_SignpostRenderServerRenderIntervalClass     SignpostRenderServerRenderIntervalClass
	_SignpostRenderServerRenderIntervalClassOnce sync.Once
)

func getSignpostRenderServerRenderIntervalClass() SignpostRenderServerRenderIntervalClass {
	_SignpostRenderServerRenderIntervalClassOnce.Do(func() {
		_SignpostRenderServerRenderIntervalClass = SignpostRenderServerRenderIntervalClass{class: objc.GetClass("SignpostRenderServerRenderInterval")}
	})
	return _SignpostRenderServerRenderIntervalClass
}

// GetSignpostRenderServerRenderIntervalClass returns the class object for SignpostRenderServerRenderInterval.
func GetSignpostRenderServerRenderIntervalClass() SignpostRenderServerRenderIntervalClass {
	return getSignpostRenderServerRenderIntervalClass()
}

type SignpostRenderServerRenderIntervalClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostRenderServerRenderIntervalClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostRenderServerRenderIntervalClass) Alloc() SignpostRenderServerRenderInterval {
	rv := objc.SendIfResponds[SignpostRenderServerRenderInterval](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostRenderServerRenderInterval.CachingLayersRerenderCount]
//   - [SignpostRenderServerRenderInterval.ClientDrawableIntervals]
//   - [SignpostRenderServerRenderInterval.SetClientDrawableIntervals]
//   - [SignpostRenderServerRenderInterval.DidSkipRender]
//   - [SignpostRenderServerRenderInterval.DisplayID]
//   - [SignpostRenderServerRenderInterval.DisplayRefreshIntervalMachContinuousTime]
//   - [SignpostRenderServerRenderInterval.FallbackShaderDrawCount]
//   - [SignpostRenderServerRenderInterval.FrameLifetime]
//   - [SignpostRenderServerRenderInterval.SetFrameLifetime]
//   - [SignpostRenderServerRenderInterval.FrameSeed]
//   - [SignpostRenderServerRenderInterval.HasOffScreenPassCount]
//   - [SignpostRenderServerRenderInterval.ImageQueueSampleEvents]
//   - [SignpostRenderServerRenderInterval.SetImageQueueSampleEvents]
//   - [SignpostRenderServerRenderInterval.OffScreenPassCount]
//   - [SignpostRenderServerRenderInterval.RenderServerPID]
//   - [SignpostRenderServerRenderInterval.RenderServerTID]
//   - [SignpostRenderServerRenderInterval.RenderSkipReason]
//   - [SignpostRenderServerRenderInterval.SynchronousMetalShaderCompileCount]
//   - [SignpostRenderServerRenderInterval.InitWithIntervalFrameSeedRenderSkipReasonRefreshIntervalDisplayIDPassCountCompileCountCacheMissCountFallbackDrawCount]
//   - [SignpostRenderServerRenderInterval.InitWithRenderServerRenderInterval]
//   - [SignpostRenderServerRenderInterval.IsPotentiallyLong]
type SignpostRenderServerRenderInterval struct {
	SignpostAnimationSubInterval
}

// SignpostRenderServerRenderIntervalFromID constructs a [SignpostRenderServerRenderInterval] from an objc.ID.
func SignpostRenderServerRenderIntervalFromID(id objc.ID) SignpostRenderServerRenderInterval {
	return SignpostRenderServerRenderInterval{SignpostAnimationSubInterval: SignpostAnimationSubIntervalFromID(id)}
}

// Ensure SignpostRenderServerRenderInterval implements ISignpostRenderServerRenderInterval.
var _ ISignpostRenderServerRenderInterval = SignpostRenderServerRenderInterval{}

// An interface definition for the [SignpostRenderServerRenderInterval] class.
//
// # Methods
//
//   - [ISignpostRenderServerRenderInterval.CachingLayersRerenderCount]
//   - [ISignpostRenderServerRenderInterval.ClientDrawableIntervals]
//   - [ISignpostRenderServerRenderInterval.SetClientDrawableIntervals]
//   - [ISignpostRenderServerRenderInterval.DidSkipRender]
//   - [ISignpostRenderServerRenderInterval.DisplayID]
//   - [ISignpostRenderServerRenderInterval.DisplayRefreshIntervalMachContinuousTime]
//   - [ISignpostRenderServerRenderInterval.FallbackShaderDrawCount]
//   - [ISignpostRenderServerRenderInterval.FrameLifetime]
//   - [ISignpostRenderServerRenderInterval.SetFrameLifetime]
//   - [ISignpostRenderServerRenderInterval.FrameSeed]
//   - [ISignpostRenderServerRenderInterval.HasOffScreenPassCount]
//   - [ISignpostRenderServerRenderInterval.ImageQueueSampleEvents]
//   - [ISignpostRenderServerRenderInterval.SetImageQueueSampleEvents]
//   - [ISignpostRenderServerRenderInterval.OffScreenPassCount]
//   - [ISignpostRenderServerRenderInterval.RenderServerPID]
//   - [ISignpostRenderServerRenderInterval.RenderServerTID]
//   - [ISignpostRenderServerRenderInterval.RenderSkipReason]
//   - [ISignpostRenderServerRenderInterval.SynchronousMetalShaderCompileCount]
//   - [ISignpostRenderServerRenderInterval.InitWithIntervalFrameSeedRenderSkipReasonRefreshIntervalDisplayIDPassCountCompileCountCacheMissCountFallbackDrawCount]
//   - [ISignpostRenderServerRenderInterval.InitWithRenderServerRenderInterval]
//   - [ISignpostRenderServerRenderInterval.IsPotentiallyLong]
type ISignpostRenderServerRenderInterval interface {
	ISignpostAnimationSubInterval

	// Topic: Methods

	CachingLayersRerenderCount() foundation.NSNumber
	ClientDrawableIntervals() foundation.INSArray
	SetClientDrawableIntervals(value foundation.INSArray)
	DidSkipRender() bool
	DisplayID() uint32
	DisplayRefreshIntervalMachContinuousTime() uint64
	FallbackShaderDrawCount() foundation.NSNumber
	FrameLifetime() ISignpostFrameLifetimeInterval
	SetFrameLifetime(value ISignpostFrameLifetimeInterval)
	FrameSeed() uint32
	HasOffScreenPassCount() bool
	ImageQueueSampleEvents() foundation.INSArray
	SetImageQueueSampleEvents(value foundation.INSArray)
	OffScreenPassCount() uint32
	RenderServerPID() int32
	RenderServerTID() uint64
	RenderSkipReason() string
	SynchronousMetalShaderCompileCount() foundation.NSNumber
	InitWithIntervalFrameSeedRenderSkipReasonRefreshIntervalDisplayIDPassCountCompileCountCacheMissCountFallbackDrawCount(interval objectivec.IObject, seed uint32, reason objectivec.IObject, interval2 uint64, id uint32, count uint16, count2 byte, count3 byte, count4 byte) SignpostRenderServerRenderInterval
	InitWithRenderServerRenderInterval(interval objectivec.IObject) SignpostRenderServerRenderInterval
	IsPotentiallyLong() bool
}

// Init initializes the instance.
func (s SignpostRenderServerRenderInterval) Init() SignpostRenderServerRenderInterval {
	rv := objc.SendIfResponds[SignpostRenderServerRenderInterval](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostRenderServerRenderInterval) Autorelease() SignpostRenderServerRenderInterval {
	rv := objc.SendIfResponds[SignpostRenderServerRenderInterval](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostRenderServerRenderInterval creates a new SignpostRenderServerRenderInterval instance.
func NewSignpostRenderServerRenderInterval() SignpostRenderServerRenderInterval {
	class := getSignpostRenderServerRenderIntervalClass()
	rv := objc.SendIfResponds[SignpostRenderServerRenderInterval](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostRenderServerRenderIntervalWithInterval(interval objectivec.IObject) SignpostRenderServerRenderInterval {
	instance := getSignpostRenderServerRenderIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostRenderServerRenderInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:"), interval)
	return SignpostRenderServerRenderIntervalFromID(rv)
}

func NewSignpostRenderServerRenderIntervalWithIntervalFrameSeedRenderSkipReasonRefreshIntervalDisplayIDPassCountCompileCountCacheMissCountFallbackDrawCount(interval objectivec.IObject, seed uint32, reason objectivec.IObject, interval2 uint64, id uint32, count uint16, count2 byte, count3 byte, count4 byte) SignpostRenderServerRenderInterval {
	instance := getSignpostRenderServerRenderIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInterval:frameSeed:renderSkipReason:refreshInterval:displayID:passCount:compileCount:cacheMissCount:fallbackDrawCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostRenderServerRenderInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInterval:frameSeed:renderSkipReason:refreshInterval:displayID:passCount:compileCount:cacheMissCount:fallbackDrawCount:"), interval, seed, reason, interval2, id, count, count2, count3, count4)
	return SignpostRenderServerRenderIntervalFromID(rv)
}

func NewSignpostRenderServerRenderIntervalWithRenderServerRenderInterval(interval objectivec.IObject) SignpostRenderServerRenderInterval {
	instance := getSignpostRenderServerRenderIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRenderServerRenderInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostRenderServerRenderInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRenderServerRenderInterval:"), interval)
	return SignpostRenderServerRenderIntervalFromID(rv)
}

func NewSignpostRenderServerRenderIntervalWithStartMCTEndMCTTimebaseRatio(mct uint64, mct2 uint64, ratio float64) SignpostRenderServerRenderInterval {
	instance := getSignpostRenderServerRenderIntervalClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostRenderServerRenderInterval{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStartMCT:endMCT:timebaseRatio:"), mct, mct2, ratio)
	return SignpostRenderServerRenderIntervalFromID(rv)
}

func (s SignpostRenderServerRenderInterval) InitWithIntervalFrameSeedRenderSkipReasonRefreshIntervalDisplayIDPassCountCompileCountCacheMissCountFallbackDrawCount(interval objectivec.IObject, seed uint32, reason objectivec.IObject, interval2 uint64, id uint32, count uint16, count2 byte, count3 byte, count4 byte) SignpostRenderServerRenderInterval {
	rv := objc.SendIfResponds[SignpostRenderServerRenderInterval](s.ID, objc.Sel("initWithInterval:frameSeed:renderSkipReason:refreshInterval:displayID:passCount:compileCount:cacheMissCount:fallbackDrawCount:"), interval, seed, reason, interval2, id, count, count2, count3, count4)
	return rv
}
func (s SignpostRenderServerRenderInterval) InitWithRenderServerRenderInterval(interval objectivec.IObject) SignpostRenderServerRenderInterval {
	rv := objc.SendIfResponds[SignpostRenderServerRenderInterval](s.ID, objc.Sel("initWithRenderServerRenderInterval:"), interval)
	return rv
}

func (s SignpostRenderServerRenderInterval) CachingLayersRerenderCount() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cachingLayersRerenderCount"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostRenderServerRenderInterval) ClientDrawableIntervals() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("clientDrawableIntervals"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostRenderServerRenderInterval) SetClientDrawableIntervals(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setClientDrawableIntervals:"), value)
}
func (s SignpostRenderServerRenderInterval) DidSkipRender() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("didSkipRender"))
	return rv
}
func (s SignpostRenderServerRenderInterval) DisplayID() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("displayID"))
	return rv
}
func (s SignpostRenderServerRenderInterval) DisplayRefreshIntervalMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("displayRefreshIntervalMachContinuousTime"))
	return rv
}
func (s SignpostRenderServerRenderInterval) FallbackShaderDrawCount() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("fallbackShaderDrawCount"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SignpostRenderServerRenderInterval) FrameLifetime() ISignpostFrameLifetimeInterval {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("frameLifetime"))
	return SignpostFrameLifetimeIntervalFromID(objc.ID(rv))
}
func (s SignpostRenderServerRenderInterval) SetFrameLifetime(value ISignpostFrameLifetimeInterval) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFrameLifetime:"), value)
}
func (s SignpostRenderServerRenderInterval) FrameSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("frameSeed"))
	return rv
}
func (s SignpostRenderServerRenderInterval) HasOffScreenPassCount() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("hasOffScreenPassCount"))
	return rv
}
func (s SignpostRenderServerRenderInterval) ImageQueueSampleEvents() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("imageQueueSampleEvents"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SignpostRenderServerRenderInterval) SetImageQueueSampleEvents(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setImageQueueSampleEvents:"), value)
}
func (s SignpostRenderServerRenderInterval) OffScreenPassCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("offScreenPassCount"))
	return rv
}
func (s SignpostRenderServerRenderInterval) IsPotentiallyLong() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isPotentiallyLong"))
	return rv
}
func (s SignpostRenderServerRenderInterval) RenderServerPID() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("renderServerPID"))
	return rv
}
func (s SignpostRenderServerRenderInterval) RenderServerTID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("renderServerTID"))
	return rv
}
func (s SignpostRenderServerRenderInterval) RenderSkipReason() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("renderSkipReason"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostRenderServerRenderInterval) SynchronousMetalShaderCompileCount() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("synchronousMetalShaderCompileCount"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
