// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMVMStats] class.
var (
	_SSPSMVMStatsClass     SSPSMVMStatsClass
	_SSPSMVMStatsClassOnce sync.Once
)

func getSSPSMVMStatsClass() SSPSMVMStatsClass {
	_SSPSMVMStatsClassOnce.Do(func() {
		_SSPSMVMStatsClass = SSPSMVMStatsClass{class: objc.GetClass("SSPSMVMStats")}
	})
	return _SSPSMVMStatsClass
}

// GetSSPSMVMStatsClass returns the class object for SSPSMVMStats.
func GetSSPSMVMStatsClass() SSPSMVMStatsClass {
	return getSSPSMVMStatsClass()
}

type SSPSMVMStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMVMStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMVMStatsClass) Alloc() SSPSMVMStats {
	rv := objc.SendIfResponds[SSPSMVMStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMVMStats.ActiveCount]
//   - [SSPSMVMStats.ActiveInternalCount]
//   - [SSPSMVMStats.CompressorPageCount]
//   - [SSPSMVMStats.CppPointer]
//   - [SSPSMVMStats.ExecutableCount]
//   - [SSPSMVMStats.ExternalPageCount]
//   - [SSPSMVMStats.FreeCount]
//   - [SSPSMVMStats.InactiveCount]
//   - [SSPSMVMStats.InactiveInternalCount]
//   - [SSPSMVMStats.Init_]
//   - [SSPSMVMStats.InternalPageCount]
//   - [SSPSMVMStats.PageSharedRegionCount]
//   - [SSPSMVMStats.PageinsDelta]
//   - [SSPSMVMStats.PurgeablePageableCount]
//   - [SSPSMVMStats.PurgeableWiredCount]
//   - [SSPSMVMStats.RealtimeCount]
//   - [SSPSMVMStats.SpeculativeCount]
//   - [SSPSMVMStats.SwapCount]
//   - [SSPSMVMStats.SwappedCount]
//   - [SSPSMVMStats.TotalUncompressedPagesInCompressor]
//   - [SSPSMVMStats.WireCount]
//   - [SSPSMVMStats.InitWithActiveCountSpeculativeCountInactiveCountFreeCountWireCountCompressorPageCountInternalPageCountExternalPageCountTotalUncompressedPagesInCompressorSwappedCountSwapCountPageSharedRegionCountPageinsDeltaExecutableCountPurgeablePageableCountPurgeableWiredCountActiveInternalCountInactiveInternalCountRealtimeCount]
type SSPSMVMStats struct {
	objectivec.Object
}

// SSPSMVMStatsFromID constructs a [SSPSMVMStats] from an objc.ID.
func SSPSMVMStatsFromID(id objc.ID) SSPSMVMStats {
	return SSPSMVMStats{objectivec.Object{ID: id}}
}

// Ensure SSPSMVMStats implements ISSPSMVMStats.
var _ ISSPSMVMStats = SSPSMVMStats{}

// An interface definition for the [SSPSMVMStats] class.
//
// # Methods
//
//   - [ISSPSMVMStats.ActiveCount]
//   - [ISSPSMVMStats.ActiveInternalCount]
//   - [ISSPSMVMStats.CompressorPageCount]
//   - [ISSPSMVMStats.CppPointer]
//   - [ISSPSMVMStats.ExecutableCount]
//   - [ISSPSMVMStats.ExternalPageCount]
//   - [ISSPSMVMStats.FreeCount]
//   - [ISSPSMVMStats.InactiveCount]
//   - [ISSPSMVMStats.InactiveInternalCount]
//   - [ISSPSMVMStats.Init_]
//   - [ISSPSMVMStats.InternalPageCount]
//   - [ISSPSMVMStats.PageSharedRegionCount]
//   - [ISSPSMVMStats.PageinsDelta]
//   - [ISSPSMVMStats.PurgeablePageableCount]
//   - [ISSPSMVMStats.PurgeableWiredCount]
//   - [ISSPSMVMStats.RealtimeCount]
//   - [ISSPSMVMStats.SpeculativeCount]
//   - [ISSPSMVMStats.SwapCount]
//   - [ISSPSMVMStats.SwappedCount]
//   - [ISSPSMVMStats.TotalUncompressedPagesInCompressor]
//   - [ISSPSMVMStats.WireCount]
//   - [ISSPSMVMStats.InitWithActiveCountSpeculativeCountInactiveCountFreeCountWireCountCompressorPageCountInternalPageCountExternalPageCountTotalUncompressedPagesInCompressorSwappedCountSwapCountPageSharedRegionCountPageinsDeltaExecutableCountPurgeablePageableCountPurgeableWiredCountActiveInternalCountInactiveInternalCountRealtimeCount]
type ISSPSMVMStats interface {
	objectivec.IObject

	// Topic: Methods

	ActiveCount() uint32
	ActiveInternalCount() uint32
	CompressorPageCount() uint32
	CppPointer() objectivec.IObject
	ExecutableCount() uint32
	ExternalPageCount() uint32
	FreeCount() uint32
	InactiveCount() uint32
	InactiveInternalCount() uint32
	Init_() objectivec.IObject
	InternalPageCount() uint32
	PageSharedRegionCount() uint32
	PageinsDelta() uint32
	PurgeablePageableCount() uint32
	PurgeableWiredCount() uint32
	RealtimeCount() uint32
	SpeculativeCount() uint32
	SwapCount() uint32
	SwappedCount() uint32
	TotalUncompressedPagesInCompressor() uint32
	WireCount() uint32
	InitWithActiveCountSpeculativeCountInactiveCountFreeCountWireCountCompressorPageCountInternalPageCountExternalPageCountTotalUncompressedPagesInCompressorSwappedCountSwapCountPageSharedRegionCountPageinsDeltaExecutableCountPurgeablePageableCountPurgeableWiredCountActiveInternalCountInactiveInternalCountRealtimeCount(count uint32, count2 uint32, count3 uint32, count4 uint32, count5 uint32, count6 uint32, count7 uint32, count8 uint32, compressor uint32, count9 uint32, count10 uint32, count11 uint32, delta uint32, count12 uint32, count13 uint32, count14 uint32, count15 uint32, count16 uint32, count17 uint32) SSPSMVMStats
}

// Init initializes the instance.
func (s SSPSMVMStats) Init() SSPSMVMStats {
	rv := objc.SendIfResponds[SSPSMVMStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMVMStats) Autorelease() SSPSMVMStats {
	rv := objc.SendIfResponds[SSPSMVMStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMVMStats creates a new SSPSMVMStats instance.
func NewSSPSMVMStats() SSPSMVMStats {
	class := getSSPSMVMStatsClass()
	rv := objc.SendIfResponds[SSPSMVMStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMVMStatsWithActiveCountSpeculativeCountInactiveCountFreeCountWireCountCompressorPageCountInternalPageCountExternalPageCountTotalUncompressedPagesInCompressorSwappedCountSwapCountPageSharedRegionCountPageinsDeltaExecutableCountPurgeablePageableCountPurgeableWiredCountActiveInternalCountInactiveInternalCountRealtimeCount(count uint32, count2 uint32, count3 uint32, count4 uint32, count5 uint32, count6 uint32, count7 uint32, count8 uint32, compressor uint32, count9 uint32, count10 uint32, count11 uint32, delta uint32, count12 uint32, count13 uint32, count14 uint32, count15 uint32, count16 uint32, count17 uint32) SSPSMVMStats {
	instance := getSSPSMVMStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithActiveCount:speculativeCount:inactiveCount:freeCount:wireCount:compressorPageCount:internalPageCount:externalPageCount:totalUncompressedPagesInCompressor:swappedCount:swapCount:pageSharedRegionCount:pageinsDelta:executableCount:purgeablePageableCount:purgeableWiredCount:activeInternalCount:inactiveInternalCount:realtimeCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMVMStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithActiveCount:speculativeCount:inactiveCount:freeCount:wireCount:compressorPageCount:internalPageCount:externalPageCount:totalUncompressedPagesInCompressor:swappedCount:swapCount:pageSharedRegionCount:pageinsDelta:executableCount:purgeablePageableCount:purgeableWiredCount:activeInternalCount:inactiveInternalCount:realtimeCount:"), count, count2, count3, count4, count5, count6, count7, count8, compressor, count9, count10, count11, delta, count12, count13, count14, count15, count16, count17)
	return SSPSMVMStatsFromID(rv)
}

func NewSSPSMVMStats_() SSPSMVMStats {
	instance := getSSPSMVMStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init_")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMVMStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init_"))
	return SSPSMVMStatsFromID(rv)
}

func (s SSPSMVMStats) Init_() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("init_"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMVMStats) InitWithActiveCountSpeculativeCountInactiveCountFreeCountWireCountCompressorPageCountInternalPageCountExternalPageCountTotalUncompressedPagesInCompressorSwappedCountSwapCountPageSharedRegionCountPageinsDeltaExecutableCountPurgeablePageableCountPurgeableWiredCountActiveInternalCountInactiveInternalCountRealtimeCount(count uint32, count2 uint32, count3 uint32, count4 uint32, count5 uint32, count6 uint32, count7 uint32, count8 uint32, compressor uint32, count9 uint32, count10 uint32, count11 uint32, delta uint32, count12 uint32, count13 uint32, count14 uint32, count15 uint32, count16 uint32, count17 uint32) SSPSMVMStats {
	rv := objc.SendIfResponds[SSPSMVMStats](s.ID, objc.Sel("initWithActiveCount:speculativeCount:inactiveCount:freeCount:wireCount:compressorPageCount:internalPageCount:externalPageCount:totalUncompressedPagesInCompressor:swappedCount:swapCount:pageSharedRegionCount:pageinsDelta:executableCount:purgeablePageableCount:purgeableWiredCount:activeInternalCount:inactiveInternalCount:realtimeCount:"), count, count2, count3, count4, count5, count6, count7, count8, compressor, count9, count10, count11, delta, count12, count13, count14, count15, count16, count17)
	return rv
}

func (s SSPSMVMStats) ActiveCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("activeCount"))
	return rv
}
func (s SSPSMVMStats) ActiveInternalCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("activeInternalCount"))
	return rv
}
func (s SSPSMVMStats) CompressorPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("compressorPageCount"))
	return rv
}
func (s SSPSMVMStats) CppPointer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cppPointer"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMVMStats) ExecutableCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("executableCount"))
	return rv
}
func (s SSPSMVMStats) ExternalPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("externalPageCount"))
	return rv
}
func (s SSPSMVMStats) FreeCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("freeCount"))
	return rv
}
func (s SSPSMVMStats) InactiveCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("inactiveCount"))
	return rv
}
func (s SSPSMVMStats) InactiveInternalCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("inactiveInternalCount"))
	return rv
}
func (s SSPSMVMStats) InternalPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("internalPageCount"))
	return rv
}
func (s SSPSMVMStats) PageSharedRegionCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("pageSharedRegionCount"))
	return rv
}
func (s SSPSMVMStats) PageinsDelta() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("pageinsDelta"))
	return rv
}
func (s SSPSMVMStats) PurgeablePageableCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("purgeablePageableCount"))
	return rv
}
func (s SSPSMVMStats) PurgeableWiredCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("purgeableWiredCount"))
	return rv
}
func (s SSPSMVMStats) RealtimeCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("realtimeCount"))
	return rv
}
func (s SSPSMVMStats) SpeculativeCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("speculativeCount"))
	return rv
}
func (s SSPSMVMStats) SwapCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("swapCount"))
	return rv
}
func (s SSPSMVMStats) SwappedCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("swappedCount"))
	return rv
}
func (s SSPSMVMStats) TotalUncompressedPagesInCompressor() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("totalUncompressedPagesInCompressor"))
	return rv
}
func (s SSPSMVMStats) WireCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("wireCount"))
	return rv
}
