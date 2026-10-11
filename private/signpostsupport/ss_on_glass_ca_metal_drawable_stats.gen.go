// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSOnGlassCAMetalDrawableStats] class.
var (
	_SSOnGlassCAMetalDrawableStatsClass     SSOnGlassCAMetalDrawableStatsClass
	_SSOnGlassCAMetalDrawableStatsClassOnce sync.Once
)

func getSSOnGlassCAMetalDrawableStatsClass() SSOnGlassCAMetalDrawableStatsClass {
	_SSOnGlassCAMetalDrawableStatsClassOnce.Do(func() {
		_SSOnGlassCAMetalDrawableStatsClass = SSOnGlassCAMetalDrawableStatsClass{class: objc.GetClass("SSOnGlassCAMetalDrawableStats")}
	})
	return _SSOnGlassCAMetalDrawableStatsClass
}

// GetSSOnGlassCAMetalDrawableStatsClass returns the class object for SSOnGlassCAMetalDrawableStats.
func GetSSOnGlassCAMetalDrawableStatsClass() SSOnGlassCAMetalDrawableStatsClass {
	return getSSOnGlassCAMetalDrawableStatsClass()
}

type SSOnGlassCAMetalDrawableStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSOnGlassCAMetalDrawableStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSOnGlassCAMetalDrawableStatsClass) Alloc() SSOnGlassCAMetalDrawableStats {
	rv := objc.SendIfResponds[SSOnGlassCAMetalDrawableStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSOnGlassCAMetalDrawableStats.DictionaryRepresentation]
//   - [SSOnGlassCAMetalDrawableStats.JsonDescription]
//   - [SSOnGlassCAMetalDrawableStats.InitWithOnGlassDrawableIntervals]
//   - [SSOnGlassCAMetalDrawableStats.OnGlassIntervalStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightTotalEndToEndIntervalStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightCPUEndToEndIntervalStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightGPUEndToEndIntervalStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightWaitForGlassStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightOnGPUTimeStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightCommandBufferCountStats]
//   - [SSOnGlassCAMetalDrawableStats.InFlightGPUResidencyStats]
//   - [SSOnGlassCAMetalDrawableStats.Hash]
//   - [SSOnGlassCAMetalDrawableStats.Superclass]
//   - [SSOnGlassCAMetalDrawableStats.Description]
//   - [SSOnGlassCAMetalDrawableStats.DebugDescription]
type SSOnGlassCAMetalDrawableStats struct {
	objectivec.Object
}

// SSOnGlassCAMetalDrawableStatsFromID constructs a [SSOnGlassCAMetalDrawableStats] from an objc.ID.
func SSOnGlassCAMetalDrawableStatsFromID(id objc.ID) SSOnGlassCAMetalDrawableStats {
	return SSOnGlassCAMetalDrawableStats{objectivec.Object{ID: id}}
}

// Ensure SSOnGlassCAMetalDrawableStats implements ISSOnGlassCAMetalDrawableStats.
var _ ISSOnGlassCAMetalDrawableStats = SSOnGlassCAMetalDrawableStats{}

// An interface definition for the [SSOnGlassCAMetalDrawableStats] class.
//
// # Methods
//
//   - [ISSOnGlassCAMetalDrawableStats.DictionaryRepresentation]
//   - [ISSOnGlassCAMetalDrawableStats.JsonDescription]
//   - [ISSOnGlassCAMetalDrawableStats.InitWithOnGlassDrawableIntervals]
//   - [ISSOnGlassCAMetalDrawableStats.OnGlassIntervalStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightTotalEndToEndIntervalStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightCPUEndToEndIntervalStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightGPUEndToEndIntervalStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightWaitForGlassStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightOnGPUTimeStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightCommandBufferCountStats]
//   - [ISSOnGlassCAMetalDrawableStats.InFlightGPUResidencyStats]
//   - [ISSOnGlassCAMetalDrawableStats.Hash]
//   - [ISSOnGlassCAMetalDrawableStats.Superclass]
//   - [ISSOnGlassCAMetalDrawableStats.Description]
//   - [ISSOnGlassCAMetalDrawableStats.DebugDescription]
type ISSOnGlassCAMetalDrawableStats interface {
	objectivec.IObject

	// Topic: Methods

	DictionaryRepresentation() objectivec.IObject
	JsonDescription(description uint64) objectivec.IObject
	InitWithOnGlassDrawableIntervals(intervals objectivec.IObject) SSOnGlassCAMetalDrawableStats
	OnGlassIntervalStats() ISignpostSupportValueStats
	InFlightTotalEndToEndIntervalStats() ISignpostSupportValueStats
	InFlightCPUEndToEndIntervalStats() ISignpostSupportValueStats
	InFlightGPUEndToEndIntervalStats() ISignpostSupportValueStats
	InFlightWaitForGlassStats() ISignpostSupportValueStats
	InFlightOnGPUTimeStats() ISignpostSupportValueStats
	InFlightCommandBufferCountStats() ISignpostSupportValueStats
	InFlightGPUResidencyStats() ISignpostSupportValueStats
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
}

// Init initializes the instance.
func (s SSOnGlassCAMetalDrawableStats) Init() SSOnGlassCAMetalDrawableStats {
	rv := objc.SendIfResponds[SSOnGlassCAMetalDrawableStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSOnGlassCAMetalDrawableStats) Autorelease() SSOnGlassCAMetalDrawableStats {
	rv := objc.SendIfResponds[SSOnGlassCAMetalDrawableStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSOnGlassCAMetalDrawableStats creates a new SSOnGlassCAMetalDrawableStats instance.
func NewSSOnGlassCAMetalDrawableStats() SSOnGlassCAMetalDrawableStats {
	class := getSSOnGlassCAMetalDrawableStatsClass()
	rv := objc.SendIfResponds[SSOnGlassCAMetalDrawableStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSOnGlassCAMetalDrawableStatsWithOnGlassDrawableIntervals(intervals objectivec.IObject) SSOnGlassCAMetalDrawableStats {
	instance := getSSOnGlassCAMetalDrawableStatsClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOnGlassDrawableIntervals:"), intervals)
	return SSOnGlassCAMetalDrawableStatsFromID(rv)
}

func (s SSOnGlassCAMetalDrawableStats) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSOnGlassCAMetalDrawableStats) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSOnGlassCAMetalDrawableStats) InitWithOnGlassDrawableIntervals(intervals objectivec.IObject) SSOnGlassCAMetalDrawableStats {
	rv := objc.SendIfResponds[SSOnGlassCAMetalDrawableStats](s.ID, objc.Sel("initWithOnGlassDrawableIntervals:"), intervals)
	return rv
}

func (s SSOnGlassCAMetalDrawableStats) OnGlassIntervalStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("onGlassIntervalStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightTotalEndToEndIntervalStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightTotalEndToEndIntervalStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightCPUEndToEndIntervalStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightCPUEndToEndIntervalStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightGPUEndToEndIntervalStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightGPUEndToEndIntervalStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightWaitForGlassStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightWaitForGlassStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightOnGPUTimeStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightOnGPUTimeStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightCommandBufferCountStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightCommandBufferCountStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) InFlightGPUResidencyStats() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("inFlightGPUResidencyStats"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSOnGlassCAMetalDrawableStats) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSOnGlassCAMetalDrawableStats) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](s.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (s SSOnGlassCAMetalDrawableStats) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSOnGlassCAMetalDrawableStats) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
