// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SSPSMMutableVMStats] class.
var (
	_SSPSMMutableVMStatsClass     SSPSMMutableVMStatsClass
	_SSPSMMutableVMStatsClassOnce sync.Once
)

func getSSPSMMutableVMStatsClass() SSPSMMutableVMStatsClass {
	_SSPSMMutableVMStatsClassOnce.Do(func() {
		_SSPSMMutableVMStatsClass = SSPSMMutableVMStatsClass{class: objc.GetClass("SSPSMMutableVMStats")}
	})
	return _SSPSMMutableVMStatsClass
}

// GetSSPSMMutableVMStatsClass returns the class object for SSPSMMutableVMStats.
func GetSSPSMMutableVMStatsClass() SSPSMMutableVMStatsClass {
	return getSSPSMMutableVMStatsClass()
}

type SSPSMMutableVMStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMMutableVMStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMMutableVMStatsClass) Alloc() SSPSMMutableVMStats {
	rv := objc.SendIfResponds[SSPSMMutableVMStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMMutableVMStats.SetActiveCount]
//   - [SSPSMMutableVMStats.SetActiveInternalCount]
//   - [SSPSMMutableVMStats.SetCompressorPageCount]
//   - [SSPSMMutableVMStats.SetExecutableCount]
//   - [SSPSMMutableVMStats.SetExternalPageCount]
//   - [SSPSMMutableVMStats.SetFreeCount]
//   - [SSPSMMutableVMStats.SetInactiveCount]
//   - [SSPSMMutableVMStats.SetInactiveInternalCount]
//   - [SSPSMMutableVMStats.SetInternalPageCount]
//   - [SSPSMMutableVMStats.SetPageSharedRegionCount]
//   - [SSPSMMutableVMStats.SetPageinsDelta]
//   - [SSPSMMutableVMStats.SetPurgeablePageableCount]
//   - [SSPSMMutableVMStats.SetPurgeableWiredCount]
//   - [SSPSMMutableVMStats.SetRealtimeCount]
//   - [SSPSMMutableVMStats.SetSpeculativeCount]
//   - [SSPSMMutableVMStats.SetSwapCount]
//   - [SSPSMMutableVMStats.SetSwappedCount]
//   - [SSPSMMutableVMStats.SetTotalUncompressedPagesInCompressor]
//   - [SSPSMMutableVMStats.SetWireCount]
type SSPSMMutableVMStats struct {
	SSPSMVMStats
}

// SSPSMMutableVMStatsFromID constructs a [SSPSMMutableVMStats] from an objc.ID.
func SSPSMMutableVMStatsFromID(id objc.ID) SSPSMMutableVMStats {
	return SSPSMMutableVMStats{SSPSMVMStats: SSPSMVMStatsFromID(id)}
}

// Ensure SSPSMMutableVMStats implements ISSPSMMutableVMStats.
var _ ISSPSMMutableVMStats = SSPSMMutableVMStats{}

// An interface definition for the [SSPSMMutableVMStats] class.
//
// # Methods
//
//   - [ISSPSMMutableVMStats.SetActiveCount]
//   - [ISSPSMMutableVMStats.SetActiveInternalCount]
//   - [ISSPSMMutableVMStats.SetCompressorPageCount]
//   - [ISSPSMMutableVMStats.SetExecutableCount]
//   - [ISSPSMMutableVMStats.SetExternalPageCount]
//   - [ISSPSMMutableVMStats.SetFreeCount]
//   - [ISSPSMMutableVMStats.SetInactiveCount]
//   - [ISSPSMMutableVMStats.SetInactiveInternalCount]
//   - [ISSPSMMutableVMStats.SetInternalPageCount]
//   - [ISSPSMMutableVMStats.SetPageSharedRegionCount]
//   - [ISSPSMMutableVMStats.SetPageinsDelta]
//   - [ISSPSMMutableVMStats.SetPurgeablePageableCount]
//   - [ISSPSMMutableVMStats.SetPurgeableWiredCount]
//   - [ISSPSMMutableVMStats.SetRealtimeCount]
//   - [ISSPSMMutableVMStats.SetSpeculativeCount]
//   - [ISSPSMMutableVMStats.SetSwapCount]
//   - [ISSPSMMutableVMStats.SetSwappedCount]
//   - [ISSPSMMutableVMStats.SetTotalUncompressedPagesInCompressor]
//   - [ISSPSMMutableVMStats.SetWireCount]
type ISSPSMMutableVMStats interface {
	ISSPSMVMStats

	// Topic: Methods

	SetActiveCount(value uint32)
	SetActiveInternalCount(value uint32)
	SetCompressorPageCount(value uint32)
	SetExecutableCount(value uint32)
	SetExternalPageCount(value uint32)
	SetFreeCount(value uint32)
	SetInactiveCount(value uint32)
	SetInactiveInternalCount(value uint32)
	SetInternalPageCount(value uint32)
	SetPageSharedRegionCount(value uint32)
	SetPageinsDelta(value uint32)
	SetPurgeablePageableCount(value uint32)
	SetPurgeableWiredCount(value uint32)
	SetRealtimeCount(value uint32)
	SetSpeculativeCount(value uint32)
	SetSwapCount(value uint32)
	SetSwappedCount(value uint32)
	SetTotalUncompressedPagesInCompressor(value uint32)
	SetWireCount(value uint32)
}

// Init initializes the instance.
func (s SSPSMMutableVMStats) Init() SSPSMMutableVMStats {
	rv := objc.SendIfResponds[SSPSMMutableVMStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMMutableVMStats) Autorelease() SSPSMMutableVMStats {
	rv := objc.SendIfResponds[SSPSMMutableVMStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMMutableVMStats creates a new SSPSMMutableVMStats instance.
func NewSSPSMMutableVMStats() SSPSMMutableVMStats {
	class := getSSPSMMutableVMStatsClass()
	rv := objc.SendIfResponds[SSPSMMutableVMStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMMutableVMStatsWithActiveCountSpeculativeCountInactiveCountFreeCountWireCountCompressorPageCountInternalPageCountExternalPageCountTotalUncompressedPagesInCompressorSwappedCountSwapCountPageSharedRegionCountPageinsDeltaExecutableCountPurgeablePageableCountPurgeableWiredCountActiveInternalCountInactiveInternalCountRealtimeCount(count uint32, count2 uint32, count3 uint32, count4 uint32, count5 uint32, count6 uint32, count7 uint32, count8 uint32, compressor uint32, count9 uint32, count10 uint32, count11 uint32, delta uint32, count12 uint32, count13 uint32, count14 uint32, count15 uint32, count16 uint32, count17 uint32) SSPSMMutableVMStats {
	instance := getSSPSMMutableVMStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithActiveCount:speculativeCount:inactiveCount:freeCount:wireCount:compressorPageCount:internalPageCount:externalPageCount:totalUncompressedPagesInCompressor:swappedCount:swapCount:pageSharedRegionCount:pageinsDelta:executableCount:purgeablePageableCount:purgeableWiredCount:activeInternalCount:inactiveInternalCount:realtimeCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMMutableVMStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithActiveCount:speculativeCount:inactiveCount:freeCount:wireCount:compressorPageCount:internalPageCount:externalPageCount:totalUncompressedPagesInCompressor:swappedCount:swapCount:pageSharedRegionCount:pageinsDelta:executableCount:purgeablePageableCount:purgeableWiredCount:activeInternalCount:inactiveInternalCount:realtimeCount:"), count, count2, count3, count4, count5, count6, count7, count8, compressor, count9, count10, count11, delta, count12, count13, count14, count15, count16, count17)
	return SSPSMMutableVMStatsFromID(rv)
}

// SetActiveCount sets the activeCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/activeCount
func (s SSPSMMutableVMStats) SetActiveCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setActiveCount:"), value)
}

// SetActiveInternalCount sets the activeInternalCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/activeInternalCount
func (s SSPSMMutableVMStats) SetActiveInternalCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setActiveInternalCount:"), value)
}

// SetCompressorPageCount sets the compressorPageCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/compressorPageCount
func (s SSPSMMutableVMStats) SetCompressorPageCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCompressorPageCount:"), value)
}

// SetExecutableCount sets the executableCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/executableCount
func (s SSPSMMutableVMStats) SetExecutableCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setExecutableCount:"), value)
}

// SetExternalPageCount sets the externalPageCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/externalPageCount
func (s SSPSMMutableVMStats) SetExternalPageCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setExternalPageCount:"), value)
}

// SetFreeCount sets the freeCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/freeCount
func (s SSPSMMutableVMStats) SetFreeCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFreeCount:"), value)
}

// SetInactiveCount sets the inactiveCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/inactiveCount
func (s SSPSMMutableVMStats) SetInactiveCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInactiveCount:"), value)
}

// SetInactiveInternalCount sets the inactiveInternalCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/inactiveInternalCount
func (s SSPSMMutableVMStats) SetInactiveInternalCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInactiveInternalCount:"), value)
}

// SetInternalPageCount sets the internalPageCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/internalPageCount
func (s SSPSMMutableVMStats) SetInternalPageCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setInternalPageCount:"), value)
}

// SetPageSharedRegionCount sets the pageSharedRegionCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/pageSharedRegionCount
func (s SSPSMMutableVMStats) SetPageSharedRegionCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPageSharedRegionCount:"), value)
}

// SetPageinsDelta sets the pageinsDelta property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/pageinsDelta
func (s SSPSMMutableVMStats) SetPageinsDelta(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPageinsDelta:"), value)
}

// SetPurgeablePageableCount sets the purgeablePageableCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/purgeablePageableCount
func (s SSPSMMutableVMStats) SetPurgeablePageableCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPurgeablePageableCount:"), value)
}

// SetPurgeableWiredCount sets the purgeableWiredCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/purgeableWiredCount
func (s SSPSMMutableVMStats) SetPurgeableWiredCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPurgeableWiredCount:"), value)
}

// SetRealtimeCount sets the realtimeCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/realtimeCount
func (s SSPSMMutableVMStats) SetRealtimeCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setRealtimeCount:"), value)
}

// SetSpeculativeCount sets the speculativeCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/speculativeCount
func (s SSPSMMutableVMStats) SetSpeculativeCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSpeculativeCount:"), value)
}

// SetSwapCount sets the swapCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/swapCount
func (s SSPSMMutableVMStats) SetSwapCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSwapCount:"), value)
}

// SetSwappedCount sets the swappedCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/swappedCount
func (s SSPSMMutableVMStats) SetSwappedCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSwappedCount:"), value)
}

// SetTotalUncompressedPagesInCompressor sets the totalUncompressedPagesInCompressor property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/totalUncompressedPagesInCompressor
func (s SSPSMMutableVMStats) SetTotalUncompressedPagesInCompressor(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTotalUncompressedPagesInCompressor:"), value)
}

// SetWireCount sets the wireCount property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableVMStats/wireCount
func (s SSPSMMutableVMStats) SetWireCount(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setWireCount:"), value)
}
