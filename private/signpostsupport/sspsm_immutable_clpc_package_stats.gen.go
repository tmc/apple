// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMImmutableCLPCPackageStats] class.
var (
	_SSPSMImmutableCLPCPackageStatsClass     SSPSMImmutableCLPCPackageStatsClass
	_SSPSMImmutableCLPCPackageStatsClassOnce sync.Once
)

func getSSPSMImmutableCLPCPackageStatsClass() SSPSMImmutableCLPCPackageStatsClass {
	_SSPSMImmutableCLPCPackageStatsClassOnce.Do(func() {
		_SSPSMImmutableCLPCPackageStatsClass = SSPSMImmutableCLPCPackageStatsClass{class: objc.GetClass("SSPSMImmutableCLPCPackageStats")}
	})
	return _SSPSMImmutableCLPCPackageStatsClass
}

// GetSSPSMImmutableCLPCPackageStatsClass returns the class object for SSPSMImmutableCLPCPackageStats.
func GetSSPSMImmutableCLPCPackageStatsClass() SSPSMImmutableCLPCPackageStatsClass {
	return getSSPSMImmutableCLPCPackageStatsClass()
}

type SSPSMImmutableCLPCPackageStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMImmutableCLPCPackageStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMImmutableCLPCPackageStatsClass) Alloc() SSPSMImmutableCLPCPackageStats {
	rv := objc.SendIfResponds[SSPSMImmutableCLPCPackageStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMImmutableCLPCPackageStats.InitWithBufRefRawPointer]
type SSPSMImmutableCLPCPackageStats struct {
	SSPSMCLPCPackageStats
}

// SSPSMImmutableCLPCPackageStatsFromID constructs a [SSPSMImmutableCLPCPackageStats] from an objc.ID.
func SSPSMImmutableCLPCPackageStatsFromID(id objc.ID) SSPSMImmutableCLPCPackageStats {
	return SSPSMImmutableCLPCPackageStats{SSPSMCLPCPackageStats: SSPSMCLPCPackageStatsFromID(id)}
}

// Ensure SSPSMImmutableCLPCPackageStats implements ISSPSMImmutableCLPCPackageStats.
var _ ISSPSMImmutableCLPCPackageStats = SSPSMImmutableCLPCPackageStats{}

// An interface definition for the [SSPSMImmutableCLPCPackageStats] class.
//
// # Methods
//
//   - [ISSPSMImmutableCLPCPackageStats.InitWithBufRefRawPointer]
type ISSPSMImmutableCLPCPackageStats interface {
	ISSPSMCLPCPackageStats

	// Topic: Methods

	InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableCLPCPackageStats
}

// Init initializes the instance.
func (s SSPSMImmutableCLPCPackageStats) Init() SSPSMImmutableCLPCPackageStats {
	rv := objc.SendIfResponds[SSPSMImmutableCLPCPackageStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMImmutableCLPCPackageStats) Autorelease() SSPSMImmutableCLPCPackageStats {
	rv := objc.SendIfResponds[SSPSMImmutableCLPCPackageStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMImmutableCLPCPackageStats creates a new SSPSMImmutableCLPCPackageStats instance.
func NewSSPSMImmutableCLPCPackageStats() SSPSMImmutableCLPCPackageStats {
	class := getSSPSMImmutableCLPCPackageStatsClass()
	rv := objc.SendIfResponds[SSPSMImmutableCLPCPackageStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMImmutableCLPCPackageStatsWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableCLPCPackageStats {
	instance := getSSPSMImmutableCLPCPackageStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:rawPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableCLPCPackageStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return SSPSMImmutableCLPCPackageStatsFromID(rv)
}

func NewSSPSMImmutableCLPCPackageStatsWithUnitPrefixAverageCpuSplitPercentageUnconstrainedMsSampledPowerPackageTarget1sSampledPowerPackageTarget100msDeltaEnergyPackageDeltaEnergyCpuDeltaEnergyGpuDeltaEnergyAneDeltaEnergyDramDeltaEnergyDcs(prefix int8, percentage byte, ms uint32, target1s uint16, target100ms uint16, package_ uint16, cpu uint16, gpu uint16, ane uint16, dram uint16, dcs uint16) SSPSMImmutableCLPCPackageStats {
	instance := getSSPSMImmutableCLPCPackageStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithUnitPrefix:averageCpuSplitPercentage:unconstrainedMs:sampledPowerPackageTarget1s:sampledPowerPackageTarget100ms:deltaEnergyPackage:deltaEnergyCpu:deltaEnergyGpu:deltaEnergyAne:deltaEnergyDram:deltaEnergyDcs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMImmutableCLPCPackageStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithUnitPrefix:averageCpuSplitPercentage:unconstrainedMs:sampledPowerPackageTarget1s:sampledPowerPackageTarget100ms:deltaEnergyPackage:deltaEnergyCpu:deltaEnergyGpu:deltaEnergyAne:deltaEnergyDram:deltaEnergyDcs:"), prefix, percentage, ms, target1s, target100ms, package_, cpu, gpu, ane, dram, dcs)
	return SSPSMImmutableCLPCPackageStatsFromID(rv)
}

func (s SSPSMImmutableCLPCPackageStats) InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMImmutableCLPCPackageStats {
	rv := objc.SendIfResponds[SSPSMImmutableCLPCPackageStats](s.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return rv
}
