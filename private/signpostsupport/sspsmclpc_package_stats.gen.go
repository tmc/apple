// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMCLPCPackageStats] class.
var (
	_SSPSMCLPCPackageStatsClass     SSPSMCLPCPackageStatsClass
	_SSPSMCLPCPackageStatsClassOnce sync.Once
)

func getSSPSMCLPCPackageStatsClass() SSPSMCLPCPackageStatsClass {
	_SSPSMCLPCPackageStatsClassOnce.Do(func() {
		_SSPSMCLPCPackageStatsClass = SSPSMCLPCPackageStatsClass{class: objc.GetClass("SSPSMCLPCPackageStats")}
	})
	return _SSPSMCLPCPackageStatsClass
}

// GetSSPSMCLPCPackageStatsClass returns the class object for SSPSMCLPCPackageStats.
func GetSSPSMCLPCPackageStatsClass() SSPSMCLPCPackageStatsClass {
	return getSSPSMCLPCPackageStatsClass()
}

type SSPSMCLPCPackageStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMCLPCPackageStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMCLPCPackageStatsClass) Alloc() SSPSMCLPCPackageStats {
	rv := objc.SendIfResponds[SSPSMCLPCPackageStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMCLPCPackageStats.AverageCpuSplitPercentage]
//   - [SSPSMCLPCPackageStats.CppPointer]
//   - [SSPSMCLPCPackageStats.DeltaEnergyAne]
//   - [SSPSMCLPCPackageStats.DeltaEnergyCpu]
//   - [SSPSMCLPCPackageStats.DeltaEnergyDcs]
//   - [SSPSMCLPCPackageStats.DeltaEnergyDram]
//   - [SSPSMCLPCPackageStats.DeltaEnergyGpu]
//   - [SSPSMCLPCPackageStats.DeltaEnergyPackage]
//   - [SSPSMCLPCPackageStats.Init_]
//   - [SSPSMCLPCPackageStats.SampledPowerPackageTarget100ms]
//   - [SSPSMCLPCPackageStats.SampledPowerPackageTarget1s]
//   - [SSPSMCLPCPackageStats.UnconstrainedMs]
//   - [SSPSMCLPCPackageStats.UnitPrefix]
//   - [SSPSMCLPCPackageStats.InitWithUnitPrefixAverageCpuSplitPercentageUnconstrainedMsSampledPowerPackageTarget1sSampledPowerPackageTarget100msDeltaEnergyPackageDeltaEnergyCpuDeltaEnergyGpuDeltaEnergyAneDeltaEnergyDramDeltaEnergyDcs]
type SSPSMCLPCPackageStats struct {
	objectivec.Object
}

// SSPSMCLPCPackageStatsFromID constructs a [SSPSMCLPCPackageStats] from an objc.ID.
func SSPSMCLPCPackageStatsFromID(id objc.ID) SSPSMCLPCPackageStats {
	return SSPSMCLPCPackageStats{objectivec.Object{ID: id}}
}

// Ensure SSPSMCLPCPackageStats implements ISSPSMCLPCPackageStats.
var _ ISSPSMCLPCPackageStats = SSPSMCLPCPackageStats{}

// An interface definition for the [SSPSMCLPCPackageStats] class.
//
// # Methods
//
//   - [ISSPSMCLPCPackageStats.AverageCpuSplitPercentage]
//   - [ISSPSMCLPCPackageStats.CppPointer]
//   - [ISSPSMCLPCPackageStats.DeltaEnergyAne]
//   - [ISSPSMCLPCPackageStats.DeltaEnergyCpu]
//   - [ISSPSMCLPCPackageStats.DeltaEnergyDcs]
//   - [ISSPSMCLPCPackageStats.DeltaEnergyDram]
//   - [ISSPSMCLPCPackageStats.DeltaEnergyGpu]
//   - [ISSPSMCLPCPackageStats.DeltaEnergyPackage]
//   - [ISSPSMCLPCPackageStats.Init_]
//   - [ISSPSMCLPCPackageStats.SampledPowerPackageTarget100ms]
//   - [ISSPSMCLPCPackageStats.SampledPowerPackageTarget1s]
//   - [ISSPSMCLPCPackageStats.UnconstrainedMs]
//   - [ISSPSMCLPCPackageStats.UnitPrefix]
//   - [ISSPSMCLPCPackageStats.InitWithUnitPrefixAverageCpuSplitPercentageUnconstrainedMsSampledPowerPackageTarget1sSampledPowerPackageTarget100msDeltaEnergyPackageDeltaEnergyCpuDeltaEnergyGpuDeltaEnergyAneDeltaEnergyDramDeltaEnergyDcs]
type ISSPSMCLPCPackageStats interface {
	objectivec.IObject

	// Topic: Methods

	AverageCpuSplitPercentage() byte
	CppPointer() objectivec.IObject
	DeltaEnergyAne() uint16
	DeltaEnergyCpu() uint16
	DeltaEnergyDcs() uint16
	DeltaEnergyDram() uint16
	DeltaEnergyGpu() uint16
	DeltaEnergyPackage() uint16
	Init_() objectivec.IObject
	SampledPowerPackageTarget100ms() uint16
	SampledPowerPackageTarget1s() uint16
	UnconstrainedMs() uint32
	UnitPrefix() int8
	InitWithUnitPrefixAverageCpuSplitPercentageUnconstrainedMsSampledPowerPackageTarget1sSampledPowerPackageTarget100msDeltaEnergyPackageDeltaEnergyCpuDeltaEnergyGpuDeltaEnergyAneDeltaEnergyDramDeltaEnergyDcs(prefix int8, percentage byte, ms uint32, target1s uint16, target100ms uint16, package_ uint16, cpu uint16, gpu uint16, ane uint16, dram uint16, dcs uint16) SSPSMCLPCPackageStats
}

// Init initializes the instance.
func (s SSPSMCLPCPackageStats) Init() SSPSMCLPCPackageStats {
	rv := objc.SendIfResponds[SSPSMCLPCPackageStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMCLPCPackageStats) Autorelease() SSPSMCLPCPackageStats {
	rv := objc.SendIfResponds[SSPSMCLPCPackageStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMCLPCPackageStats creates a new SSPSMCLPCPackageStats instance.
func NewSSPSMCLPCPackageStats() SSPSMCLPCPackageStats {
	class := getSSPSMCLPCPackageStatsClass()
	rv := objc.SendIfResponds[SSPSMCLPCPackageStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMCLPCPackageStatsWithUnitPrefixAverageCpuSplitPercentageUnconstrainedMsSampledPowerPackageTarget1sSampledPowerPackageTarget100msDeltaEnergyPackageDeltaEnergyCpuDeltaEnergyGpuDeltaEnergyAneDeltaEnergyDramDeltaEnergyDcs(prefix int8, percentage byte, ms uint32, target1s uint16, target100ms uint16, package_ uint16, cpu uint16, gpu uint16, ane uint16, dram uint16, dcs uint16) SSPSMCLPCPackageStats {
	instance := getSSPSMCLPCPackageStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithUnitPrefix:averageCpuSplitPercentage:unconstrainedMs:sampledPowerPackageTarget1s:sampledPowerPackageTarget100ms:deltaEnergyPackage:deltaEnergyCpu:deltaEnergyGpu:deltaEnergyAne:deltaEnergyDram:deltaEnergyDcs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMCLPCPackageStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithUnitPrefix:averageCpuSplitPercentage:unconstrainedMs:sampledPowerPackageTarget1s:sampledPowerPackageTarget100ms:deltaEnergyPackage:deltaEnergyCpu:deltaEnergyGpu:deltaEnergyAne:deltaEnergyDram:deltaEnergyDcs:"), prefix, percentage, ms, target1s, target100ms, package_, cpu, gpu, ane, dram, dcs)
	return SSPSMCLPCPackageStatsFromID(rv)
}

func NewSSPSMCLPCPackageStats_() SSPSMCLPCPackageStats {
	instance := getSSPSMCLPCPackageStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init_")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMCLPCPackageStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init_"))
	return SSPSMCLPCPackageStatsFromID(rv)
}

func (s SSPSMCLPCPackageStats) Init_() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("init_"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMCLPCPackageStats) InitWithUnitPrefixAverageCpuSplitPercentageUnconstrainedMsSampledPowerPackageTarget1sSampledPowerPackageTarget100msDeltaEnergyPackageDeltaEnergyCpuDeltaEnergyGpuDeltaEnergyAneDeltaEnergyDramDeltaEnergyDcs(prefix int8, percentage byte, ms uint32, target1s uint16, target100ms uint16, package_ uint16, cpu uint16, gpu uint16, ane uint16, dram uint16, dcs uint16) SSPSMCLPCPackageStats {
	rv := objc.SendIfResponds[SSPSMCLPCPackageStats](s.ID, objc.Sel("initWithUnitPrefix:averageCpuSplitPercentage:unconstrainedMs:sampledPowerPackageTarget1s:sampledPowerPackageTarget100ms:deltaEnergyPackage:deltaEnergyCpu:deltaEnergyGpu:deltaEnergyAne:deltaEnergyDram:deltaEnergyDcs:"), prefix, percentage, ms, target1s, target100ms, package_, cpu, gpu, ane, dram, dcs)
	return rv
}

func (s SSPSMCLPCPackageStats) AverageCpuSplitPercentage() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("averageCpuSplitPercentage"))
	return rv
}
func (s SSPSMCLPCPackageStats) CppPointer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cppPointer"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMCLPCPackageStats) DeltaEnergyAne() uint16 {
	rv := objc.SendIfResponds[uint16](s.ID, objc.Sel("deltaEnergyAne"))
	return rv
}
func (s SSPSMCLPCPackageStats) DeltaEnergyCpu() uint16 {
	rv := objc.SendIfResponds[uint16](s.ID, objc.Sel("deltaEnergyCpu"))
	return rv
}
func (s SSPSMCLPCPackageStats) DeltaEnergyDcs() uint16 {
	rv := objc.SendIfResponds[uint16](s.ID, objc.Sel("deltaEnergyDcs"))
	return rv
}
func (s SSPSMCLPCPackageStats) DeltaEnergyDram() uint16 {
	rv := objc.SendIfResponds[uint16](s.ID, objc.Sel("deltaEnergyDram"))
	return rv
}
func (s SSPSMCLPCPackageStats) DeltaEnergyGpu() uint16 {
	rv := objc.SendIfResponds[uint16](s.ID, objc.Sel("deltaEnergyGpu"))
	return rv
}
func (s SSPSMCLPCPackageStats) DeltaEnergyPackage() uint16 {
	rv := objc.SendIfResponds[uint16](s.ID, objc.Sel("deltaEnergyPackage"))
	return rv
}
func (s SSPSMCLPCPackageStats) SampledPowerPackageTarget100ms() uint16 {
	rv := objc.SendIfResponds[uint16](s.ID, objc.Sel("sampledPowerPackageTarget100ms"))
	return rv
}
func (s SSPSMCLPCPackageStats) SampledPowerPackageTarget1s() uint16 {
	rv := objc.SendIfResponds[uint16](s.ID, objc.Sel("sampledPowerPackageTarget1s"))
	return rv
}
func (s SSPSMCLPCPackageStats) UnconstrainedMs() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("unconstrainedMs"))
	return rv
}
func (s SSPSMCLPCPackageStats) UnitPrefix() int8 {
	rv := objc.SendIfResponds[int8](s.ID, objc.Sel("unitPrefix"))
	return rv
}
