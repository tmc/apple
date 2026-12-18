// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMImmutableVMStats] class.
var (
	_SSPSMImmutableVMStatsClass     SSPSMImmutableVMStatsClass
	_SSPSMImmutableVMStatsClassOnce sync.Once
)

func getSSPSMImmutableVMStatsClass() SSPSMImmutableVMStatsClass {
	_SSPSMImmutableVMStatsClassOnce.Do(func() {
		_SSPSMImmutableVMStatsClass = SSPSMImmutableVMStatsClass{class: objc.GetClass("SSPSMImmutableVMStats")}
	})
	return _SSPSMImmutableVMStatsClass
}

// GetSSPSMImmutableVMStatsClass returns the class object for SSPSMImmutableVMStats.
func GetSSPSMImmutableVMStatsClass() SSPSMImmutableVMStatsClass {
	return getSSPSMImmutableVMStatsClass()
}

type SSPSMImmutableVMStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMImmutableVMStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMImmutableVMStatsClass) Alloc() SSPSMImmutableVMStats {
	rv := objc.SendIfResponds[SSPSMImmutableVMStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMImmutableVMStats.InitWithBufRefRawPointer]
type SSPSMImmutableVMStats struct {
	SSPSMVMStats
}

// SSPSMImmutableVMStatsFromID constructs a [SSPSMImmutableVMStats] from an objc.ID.
func SSPSMImmutableVMStatsFromID(id objc.ID) SSPSMImmutableVMStats {
	return SSPSMImmutableVMStats{SSPSMVMStats: SSPSMVMStatsFromID(id)}
}

// Ensure SSPSMImmutableVMStats implements ISSPSMImmutableVMStats.
var _ ISSPSMImmutableVMStats = SSPSMImmutableVMStats{}

// An interface definition for the [SSPSMImmutableVMStats] class.
//
// # Methods
//
//   - [ISSPSMImmutableVMStats.InitWithBufRefRawPointer]
type ISSPSMImmutableVMStats interface {
	ISSPSMVMStats

	// Topic: Methods

	InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableVMStats
}

// Init initializes the instance.
func (s SSPSMImmutableVMStats) Init() SSPSMImmutableVMStats {
	rv := objc.SendIfResponds[SSPSMImmutableVMStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMImmutableVMStats) Autorelease() SSPSMImmutableVMStats {
	rv := objc.SendIfResponds[SSPSMImmutableVMStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMImmutableVMStats creates a new SSPSMImmutableVMStats instance.
func NewSSPSMImmutableVMStats() SSPSMImmutableVMStats {
	class := getSSPSMImmutableVMStatsClass()
	rv := objc.SendIfResponds[SSPSMImmutableVMStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMImmutableVMStatsWithActiveCountSpeculativeCountInactiveCountFreeCountWireCountCompressorPageCountInternalPageCountExternalPageCountTotalUncompressedPagesInCompressorSwappedCountSwapCountPageSharedRegionCountPageinsDeltaExecutableCountPurgeablePageableCountPurgeableWiredCountActiveInternalCountInactiveInternalCountRealtimeCount(count uint32, count2 uint32, count3 uint32, count4 uint32, count5 uint32, count6 uint32, count7 uint32, count8 uint32, compressor uint32, count9 uint32, count10 uint32, count11 uint32, delta uint32, count12 uint32, count13 uint32, count14 uint32, count15 uint32, count16 uint32, count17 uint32) SSPSMImmutableVMStats {
	instance := getSSPSMImmutableVMStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithActiveCount:speculativeCount:inactiveCount:freeCount:wireCount:compressorPageCount:internalPageCount:externalPageCount:totalUncompressedPagesInCompressor:swappedCount:swapCount:pageSharedRegionCount:pageinsDelta:executableCount:purgeablePageableCount:purgeableWiredCount:activeInternalCount:inactiveInternalCount:realtimeCount:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableVMStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithActiveCount:speculativeCount:inactiveCount:freeCount:wireCount:compressorPageCount:internalPageCount:externalPageCount:totalUncompressedPagesInCompressor:swappedCount:swapCount:pageSharedRegionCount:pageinsDelta:executableCount:purgeablePageableCount:purgeableWiredCount:activeInternalCount:inactiveInternalCount:realtimeCount:"), count, count2, count3, count4, count5, count6, count7, count8, compressor, count9, count10, count11, delta, count12, count13, count14, count15, count16, count17)
	return SSPSMImmutableVMStatsFromID(rv)
}

func NewSSPSMImmutableVMStatsWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableVMStats {
	instance := getSSPSMImmutableVMStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:rawPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableVMStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return SSPSMImmutableVMStatsFromID(rv)
}

func (s SSPSMImmutableVMStats) InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableVMStats {
	rv := objc.SendIfResponds[SSPSMImmutableVMStats](s.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return rv
}
