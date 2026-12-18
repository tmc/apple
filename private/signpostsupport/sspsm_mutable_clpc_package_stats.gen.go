// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [SSPSMMutableCLPCPackageStats] class.
var (
	_SSPSMMutableCLPCPackageStatsClass     SSPSMMutableCLPCPackageStatsClass
	_SSPSMMutableCLPCPackageStatsClassOnce sync.Once
)

func getSSPSMMutableCLPCPackageStatsClass() SSPSMMutableCLPCPackageStatsClass {
	_SSPSMMutableCLPCPackageStatsClassOnce.Do(func() {
		_SSPSMMutableCLPCPackageStatsClass = SSPSMMutableCLPCPackageStatsClass{class: objc.GetClass("SSPSMMutableCLPCPackageStats")}
	})
	return _SSPSMMutableCLPCPackageStatsClass
}

// GetSSPSMMutableCLPCPackageStatsClass returns the class object for SSPSMMutableCLPCPackageStats.
func GetSSPSMMutableCLPCPackageStatsClass() SSPSMMutableCLPCPackageStatsClass {
	return getSSPSMMutableCLPCPackageStatsClass()
}

type SSPSMMutableCLPCPackageStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMMutableCLPCPackageStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMMutableCLPCPackageStatsClass) Alloc() SSPSMMutableCLPCPackageStats {
	rv := objc.SendIfResponds[SSPSMMutableCLPCPackageStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMMutableCLPCPackageStats.SetAverageCpuSplitPercentage]
//   - [SSPSMMutableCLPCPackageStats.SetDeltaEnergyAne]
//   - [SSPSMMutableCLPCPackageStats.SetDeltaEnergyCpu]
//   - [SSPSMMutableCLPCPackageStats.SetDeltaEnergyDcs]
//   - [SSPSMMutableCLPCPackageStats.SetDeltaEnergyDram]
//   - [SSPSMMutableCLPCPackageStats.SetDeltaEnergyGpu]
//   - [SSPSMMutableCLPCPackageStats.SetDeltaEnergyPackage]
//   - [SSPSMMutableCLPCPackageStats.SetSampledPowerPackageTarget100ms]
//   - [SSPSMMutableCLPCPackageStats.SetSampledPowerPackageTarget1s]
//   - [SSPSMMutableCLPCPackageStats.SetUnconstrainedMs]
//   - [SSPSMMutableCLPCPackageStats.SetUnitPrefix]
type SSPSMMutableCLPCPackageStats struct {
	SSPSMCLPCPackageStats
}

// SSPSMMutableCLPCPackageStatsFromID constructs a [SSPSMMutableCLPCPackageStats] from an objc.ID.
func SSPSMMutableCLPCPackageStatsFromID(id objc.ID) SSPSMMutableCLPCPackageStats {
	return SSPSMMutableCLPCPackageStats{SSPSMCLPCPackageStats: SSPSMCLPCPackageStatsFromID(id)}
}

// Ensure SSPSMMutableCLPCPackageStats implements ISSPSMMutableCLPCPackageStats.
var _ ISSPSMMutableCLPCPackageStats = SSPSMMutableCLPCPackageStats{}

// An interface definition for the [SSPSMMutableCLPCPackageStats] class.
//
// # Methods
//
//   - [ISSPSMMutableCLPCPackageStats.SetAverageCpuSplitPercentage]
//   - [ISSPSMMutableCLPCPackageStats.SetDeltaEnergyAne]
//   - [ISSPSMMutableCLPCPackageStats.SetDeltaEnergyCpu]
//   - [ISSPSMMutableCLPCPackageStats.SetDeltaEnergyDcs]
//   - [ISSPSMMutableCLPCPackageStats.SetDeltaEnergyDram]
//   - [ISSPSMMutableCLPCPackageStats.SetDeltaEnergyGpu]
//   - [ISSPSMMutableCLPCPackageStats.SetDeltaEnergyPackage]
//   - [ISSPSMMutableCLPCPackageStats.SetSampledPowerPackageTarget100ms]
//   - [ISSPSMMutableCLPCPackageStats.SetSampledPowerPackageTarget1s]
//   - [ISSPSMMutableCLPCPackageStats.SetUnconstrainedMs]
//   - [ISSPSMMutableCLPCPackageStats.SetUnitPrefix]
type ISSPSMMutableCLPCPackageStats interface {
	ISSPSMCLPCPackageStats

	// Topic: Methods

	SetAverageCpuSplitPercentage(value byte)
	SetDeltaEnergyAne(value uint16)
	SetDeltaEnergyCpu(value uint16)
	SetDeltaEnergyDcs(value uint16)
	SetDeltaEnergyDram(value uint16)
	SetDeltaEnergyGpu(value uint16)
	SetDeltaEnergyPackage(value uint16)
	SetSampledPowerPackageTarget100ms(value uint16)
	SetSampledPowerPackageTarget1s(value uint16)
	SetUnconstrainedMs(value uint32)
	SetUnitPrefix(value int8)
}

// Init initializes the instance.
func (s SSPSMMutableCLPCPackageStats) Init() SSPSMMutableCLPCPackageStats {
	rv := objc.SendIfResponds[SSPSMMutableCLPCPackageStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMMutableCLPCPackageStats) Autorelease() SSPSMMutableCLPCPackageStats {
	rv := objc.SendIfResponds[SSPSMMutableCLPCPackageStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMMutableCLPCPackageStats creates a new SSPSMMutableCLPCPackageStats instance.
func NewSSPSMMutableCLPCPackageStats() SSPSMMutableCLPCPackageStats {
	class := getSSPSMMutableCLPCPackageStatsClass()
	rv := objc.SendIfResponds[SSPSMMutableCLPCPackageStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMMutableCLPCPackageStatsWithUnitPrefixAverageCpuSplitPercentageUnconstrainedMsSampledPowerPackageTarget1sSampledPowerPackageTarget100msDeltaEnergyPackageDeltaEnergyCpuDeltaEnergyGpuDeltaEnergyAneDeltaEnergyDramDeltaEnergyDcs(prefix int8, percentage byte, ms uint32, target1s uint16, target100ms uint16, package_ uint16, cpu uint16, gpu uint16, ane uint16, dram uint16, dcs uint16) SSPSMMutableCLPCPackageStats {
	instance := getSSPSMMutableCLPCPackageStatsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithUnitPrefix:averageCpuSplitPercentage:unconstrainedMs:sampledPowerPackageTarget1s:sampledPowerPackageTarget100ms:deltaEnergyPackage:deltaEnergyCpu:deltaEnergyGpu:deltaEnergyAne:deltaEnergyDram:deltaEnergyDcs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMMutableCLPCPackageStats{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithUnitPrefix:averageCpuSplitPercentage:unconstrainedMs:sampledPowerPackageTarget1s:sampledPowerPackageTarget100ms:deltaEnergyPackage:deltaEnergyCpu:deltaEnergyGpu:deltaEnergyAne:deltaEnergyDram:deltaEnergyDcs:"), prefix, percentage, ms, target1s, target100ms, package_, cpu, gpu, ane, dram, dcs)
	return SSPSMMutableCLPCPackageStatsFromID(rv)
}

// SetAverageCpuSplitPercentage sets the averageCpuSplitPercentage property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableCLPCPackageStats/averageCpuSplitPercentage
func (s SSPSMMutableCLPCPackageStats) SetAverageCpuSplitPercentage(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAverageCpuSplitPercentage:"), value)
}

// SetDeltaEnergyAne sets the deltaEnergyAne property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableCLPCPackageStats/deltaEnergyAne
func (s SSPSMMutableCLPCPackageStats) SetDeltaEnergyAne(value uint16) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDeltaEnergyAne:"), value)
}

// SetDeltaEnergyCpu sets the deltaEnergyCpu property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableCLPCPackageStats/deltaEnergyCpu
func (s SSPSMMutableCLPCPackageStats) SetDeltaEnergyCpu(value uint16) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDeltaEnergyCpu:"), value)
}

// SetDeltaEnergyDcs sets the deltaEnergyDcs property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableCLPCPackageStats/deltaEnergyDcs
func (s SSPSMMutableCLPCPackageStats) SetDeltaEnergyDcs(value uint16) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDeltaEnergyDcs:"), value)
}

// SetDeltaEnergyDram sets the deltaEnergyDram property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableCLPCPackageStats/deltaEnergyDram
func (s SSPSMMutableCLPCPackageStats) SetDeltaEnergyDram(value uint16) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDeltaEnergyDram:"), value)
}

// SetDeltaEnergyGpu sets the deltaEnergyGpu property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableCLPCPackageStats/deltaEnergyGpu
func (s SSPSMMutableCLPCPackageStats) SetDeltaEnergyGpu(value uint16) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDeltaEnergyGpu:"), value)
}

// SetDeltaEnergyPackage sets the deltaEnergyPackage property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableCLPCPackageStats/deltaEnergyPackage
func (s SSPSMMutableCLPCPackageStats) SetDeltaEnergyPackage(value uint16) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDeltaEnergyPackage:"), value)
}

// SetSampledPowerPackageTarget100ms sets the sampledPowerPackageTarget100ms property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableCLPCPackageStats/sampledPowerPackageTarget100ms
func (s SSPSMMutableCLPCPackageStats) SetSampledPowerPackageTarget100ms(value uint16) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSampledPowerPackageTarget100ms:"), value)
}

// SetSampledPowerPackageTarget1s sets the sampledPowerPackageTarget1s property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableCLPCPackageStats/sampledPowerPackageTarget1s
func (s SSPSMMutableCLPCPackageStats) SetSampledPowerPackageTarget1s(value uint16) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSampledPowerPackageTarget1s:"), value)
}

// SetUnconstrainedMs sets the unconstrainedMs property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableCLPCPackageStats/unconstrainedMs
func (s SSPSMMutableCLPCPackageStats) SetUnconstrainedMs(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUnconstrainedMs:"), value)
}

// SetUnitPrefix sets the unitPrefix property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/SignpostSupport/SSPSMMutableCLPCPackageStats/unitPrefix
func (s SSPSMMutableCLPCPackageStats) SetUnitPrefix(value int8) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUnitPrefix:"), value)
}
