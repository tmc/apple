// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLContextualizedMetricData] class.
var (
	_PLContextualizedMetricDataClass     PLContextualizedMetricDataClass
	_PLContextualizedMetricDataClassOnce sync.Once
)

func getPLContextualizedMetricDataClass() PLContextualizedMetricDataClass {
	_PLContextualizedMetricDataClassOnce.Do(func() {
		_PLContextualizedMetricDataClass = PLContextualizedMetricDataClass{class: objc.GetClass("PLContextualizedMetricData")}
	})
	return _PLContextualizedMetricDataClass
}

// GetPLContextualizedMetricDataClass returns the class object for PLContextualizedMetricData.
func GetPLContextualizedMetricDataClass() PLContextualizedMetricDataClass {
	return getPLContextualizedMetricDataClass()
}

type PLContextualizedMetricDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLContextualizedMetricDataClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLContextualizedMetricDataClass) Alloc() PLContextualizedMetricData {
	rv := objc.SendIfResponds[PLContextualizedMetricData](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLContextualizedMetricData.Activations]
//   - [PLContextualizedMetricData.SetActivations]
//   - [PLContextualizedMetricData.ActivationsOutput]
//   - [PLContextualizedMetricData.AddActivationDurationForegroundActivationFlag]
//   - [PLContextualizedMetricData.AddExitWithForegroundDomainCode]
//   - [PLContextualizedMetricData.AddExtendedLaunchDurationForeground]
//   - [PLContextualizedMetricData.AddGlitchWithDurationScrollDurationGlitchCountIsScrollStart]
//   - [PLContextualizedMetricData.AddHangDuration]
//   - [PLContextualizedMetricData.AddLaunchDurationForeground]
//   - [PLContextualizedMetricData.AddMetalFrameRateWithLayerNameFrameCountActiveSeconds]
//   - [PLContextualizedMetricData.AddResumeDuration]
//   - [PLContextualizedMetricData.AddSignpostIntervalEntry]
//   - [PLContextualizedMetricData.AddSlowHIDResponseDuration]
//   - [PLContextualizedMetricData.CellularBytesIn]
//   - [PLContextualizedMetricData.SetCellularBytesIn]
//   - [PLContextualizedMetricData.CellularBytesOut]
//   - [PLContextualizedMetricData.SetCellularBytesOut]
//   - [PLContextualizedMetricData.CpuInstructionsRetired]
//   - [PLContextualizedMetricData.SetCpuInstructionsRetired]
//   - [PLContextualizedMetricData.CpuTimeSeconds]
//   - [PLContextualizedMetricData.SetCpuTimeSeconds]
//   - [PLContextualizedMetricData.DiskBytesWritten]
//   - [PLContextualizedMetricData.SetDiskBytesWritten]
//   - [PLContextualizedMetricData.EncodeWithCoder]
//   - [PLContextualizedMetricData.Exits]
//   - [PLContextualizedMetricData.SetExits]
//   - [PLContextualizedMetricData.ExitsOutput]
//   - [PLContextualizedMetricData.ExtendedLaunches]
//   - [PLContextualizedMetricData.SetExtendedLaunches]
//   - [PLContextualizedMetricData.ExtendedLaunchesOutput]
//   - [PLContextualizedMetricData.GlitchCount]
//   - [PLContextualizedMetricData.SetGlitchCount]
//   - [PLContextualizedMetricData.GlitchDurationMs]
//   - [PLContextualizedMetricData.SetGlitchDurationMs]
//   - [PLContextualizedMetricData.GlitchesOutput]
//   - [PLContextualizedMetricData.GpuTimeSeconds]
//   - [PLContextualizedMetricData.SetGpuTimeSeconds]
//   - [PLContextualizedMetricData.Hangs]
//   - [PLContextualizedMetricData.SetHangs]
//   - [PLContextualizedMetricData.HangsOutput]
//   - [PLContextualizedMetricData.HasActivations]
//   - [PLContextualizedMetricData.SetHasActivations]
//   - [PLContextualizedMetricData.HasAnyMetrics]
//   - [PLContextualizedMetricData.HasCPUMetrics]
//   - [PLContextualizedMetricData.SetHasCPUMetrics]
//   - [PLContextualizedMetricData.HasDiskIOMetrics]
//   - [PLContextualizedMetricData.SetHasDiskIOMetrics]
//   - [PLContextualizedMetricData.HasExits]
//   - [PLContextualizedMetricData.SetHasExits]
//   - [PLContextualizedMetricData.HasExtendedLaunches]
//   - [PLContextualizedMetricData.SetHasExtendedLaunches]
//   - [PLContextualizedMetricData.HasGPUMetrics]
//   - [PLContextualizedMetricData.SetHasGPUMetrics]
//   - [PLContextualizedMetricData.HasGlitches]
//   - [PLContextualizedMetricData.SetHasGlitches]
//   - [PLContextualizedMetricData.HasHangs]
//   - [PLContextualizedMetricData.SetHasHangs]
//   - [PLContextualizedMetricData.HasLaunches]
//   - [PLContextualizedMetricData.SetHasLaunches]
//   - [PLContextualizedMetricData.HasMetalFrameRates]
//   - [PLContextualizedMetricData.SetHasMetalFrameRates]
//   - [PLContextualizedMetricData.HasNetworkMetrics]
//   - [PLContextualizedMetricData.SetHasNetworkMetrics]
//   - [PLContextualizedMetricData.HasResumes]
//   - [PLContextualizedMetricData.SetHasResumes]
//   - [PLContextualizedMetricData.HasSignpostIntervals]
//   - [PLContextualizedMetricData.SetHasSignpostIntervals]
//   - [PLContextualizedMetricData.HasSlowHIDResponses]
//   - [PLContextualizedMetricData.SetHasSlowHIDResponses]
//   - [PLContextualizedMetricData.Launches]
//   - [PLContextualizedMetricData.SetLaunches]
//   - [PLContextualizedMetricData.LaunchesOutput]
//   - [PLContextualizedMetricData.MetalFrameRates]
//   - [PLContextualizedMetricData.SetMetalFrameRates]
//   - [PLContextualizedMetricData.MetalFrameRatesOutput]
//   - [PLContextualizedMetricData.Resumes]
//   - [PLContextualizedMetricData.SetResumes]
//   - [PLContextualizedMetricData.ResumesOutput]
//   - [PLContextualizedMetricData.ScrollCount]
//   - [PLContextualizedMetricData.SetScrollCount]
//   - [PLContextualizedMetricData.ScrollDurationMs]
//   - [PLContextualizedMetricData.SetScrollDurationMs]
//   - [PLContextualizedMetricData.SetAnimationHitchTotalAnimationDurationWeightedGlitchRatioSum]
//   - [PLContextualizedMetricData.SetDBMetricsForType]
//   - [PLContextualizedMetricData.SignpostIntervals]
//   - [PLContextualizedMetricData.SetSignpostIntervals]
//   - [PLContextualizedMetricData.SignpostIntervalsOutput]
//   - [PLContextualizedMetricData.SlowHIDResponses]
//   - [PLContextualizedMetricData.SetSlowHIDResponses]
//   - [PLContextualizedMetricData.SlowHIDResponsesOutput]
//   - [PLContextualizedMetricData.ToDictionary]
//   - [PLContextualizedMetricData.TotalAnimationDuration]
//   - [PLContextualizedMetricData.SetTotalAnimationDuration]
//   - [PLContextualizedMetricData.WeightedGlitchRatioSum]
//   - [PLContextualizedMetricData.SetWeightedGlitchRatioSum]
//   - [PLContextualizedMetricData.WifiBytesIn]
//   - [PLContextualizedMetricData.SetWifiBytesIn]
//   - [PLContextualizedMetricData.WifiBytesOut]
//   - [PLContextualizedMetricData.SetWifiBytesOut]
//   - [PLContextualizedMetricData.InitWithCoder]
type PLContextualizedMetricData struct {
	objectivec.Object
}

// PLContextualizedMetricDataFromID constructs a [PLContextualizedMetricData] from an objc.ID.
func PLContextualizedMetricDataFromID(id objc.ID) PLContextualizedMetricData {
	return PLContextualizedMetricData{objectivec.Object{ID: id}}
}

// Ensure PLContextualizedMetricData implements IPLContextualizedMetricData.
var _ IPLContextualizedMetricData = PLContextualizedMetricData{}

// An interface definition for the [PLContextualizedMetricData] class.
//
// # Methods
//
//   - [IPLContextualizedMetricData.Activations]
//   - [IPLContextualizedMetricData.SetActivations]
//   - [IPLContextualizedMetricData.ActivationsOutput]
//   - [IPLContextualizedMetricData.AddActivationDurationForegroundActivationFlag]
//   - [IPLContextualizedMetricData.AddExitWithForegroundDomainCode]
//   - [IPLContextualizedMetricData.AddExtendedLaunchDurationForeground]
//   - [IPLContextualizedMetricData.AddGlitchWithDurationScrollDurationGlitchCountIsScrollStart]
//   - [IPLContextualizedMetricData.AddHangDuration]
//   - [IPLContextualizedMetricData.AddLaunchDurationForeground]
//   - [IPLContextualizedMetricData.AddMetalFrameRateWithLayerNameFrameCountActiveSeconds]
//   - [IPLContextualizedMetricData.AddResumeDuration]
//   - [IPLContextualizedMetricData.AddSignpostIntervalEntry]
//   - [IPLContextualizedMetricData.AddSlowHIDResponseDuration]
//   - [IPLContextualizedMetricData.CellularBytesIn]
//   - [IPLContextualizedMetricData.SetCellularBytesIn]
//   - [IPLContextualizedMetricData.CellularBytesOut]
//   - [IPLContextualizedMetricData.SetCellularBytesOut]
//   - [IPLContextualizedMetricData.CpuInstructionsRetired]
//   - [IPLContextualizedMetricData.SetCpuInstructionsRetired]
//   - [IPLContextualizedMetricData.CpuTimeSeconds]
//   - [IPLContextualizedMetricData.SetCpuTimeSeconds]
//   - [IPLContextualizedMetricData.DiskBytesWritten]
//   - [IPLContextualizedMetricData.SetDiskBytesWritten]
//   - [IPLContextualizedMetricData.EncodeWithCoder]
//   - [IPLContextualizedMetricData.Exits]
//   - [IPLContextualizedMetricData.SetExits]
//   - [IPLContextualizedMetricData.ExitsOutput]
//   - [IPLContextualizedMetricData.ExtendedLaunches]
//   - [IPLContextualizedMetricData.SetExtendedLaunches]
//   - [IPLContextualizedMetricData.ExtendedLaunchesOutput]
//   - [IPLContextualizedMetricData.GlitchCount]
//   - [IPLContextualizedMetricData.SetGlitchCount]
//   - [IPLContextualizedMetricData.GlitchDurationMs]
//   - [IPLContextualizedMetricData.SetGlitchDurationMs]
//   - [IPLContextualizedMetricData.GlitchesOutput]
//   - [IPLContextualizedMetricData.GpuTimeSeconds]
//   - [IPLContextualizedMetricData.SetGpuTimeSeconds]
//   - [IPLContextualizedMetricData.Hangs]
//   - [IPLContextualizedMetricData.SetHangs]
//   - [IPLContextualizedMetricData.HangsOutput]
//   - [IPLContextualizedMetricData.HasActivations]
//   - [IPLContextualizedMetricData.SetHasActivations]
//   - [IPLContextualizedMetricData.HasAnyMetrics]
//   - [IPLContextualizedMetricData.HasCPUMetrics]
//   - [IPLContextualizedMetricData.SetHasCPUMetrics]
//   - [IPLContextualizedMetricData.HasDiskIOMetrics]
//   - [IPLContextualizedMetricData.SetHasDiskIOMetrics]
//   - [IPLContextualizedMetricData.HasExits]
//   - [IPLContextualizedMetricData.SetHasExits]
//   - [IPLContextualizedMetricData.HasExtendedLaunches]
//   - [IPLContextualizedMetricData.SetHasExtendedLaunches]
//   - [IPLContextualizedMetricData.HasGPUMetrics]
//   - [IPLContextualizedMetricData.SetHasGPUMetrics]
//   - [IPLContextualizedMetricData.HasGlitches]
//   - [IPLContextualizedMetricData.SetHasGlitches]
//   - [IPLContextualizedMetricData.HasHangs]
//   - [IPLContextualizedMetricData.SetHasHangs]
//   - [IPLContextualizedMetricData.HasLaunches]
//   - [IPLContextualizedMetricData.SetHasLaunches]
//   - [IPLContextualizedMetricData.HasMetalFrameRates]
//   - [IPLContextualizedMetricData.SetHasMetalFrameRates]
//   - [IPLContextualizedMetricData.HasNetworkMetrics]
//   - [IPLContextualizedMetricData.SetHasNetworkMetrics]
//   - [IPLContextualizedMetricData.HasResumes]
//   - [IPLContextualizedMetricData.SetHasResumes]
//   - [IPLContextualizedMetricData.HasSignpostIntervals]
//   - [IPLContextualizedMetricData.SetHasSignpostIntervals]
//   - [IPLContextualizedMetricData.HasSlowHIDResponses]
//   - [IPLContextualizedMetricData.SetHasSlowHIDResponses]
//   - [IPLContextualizedMetricData.Launches]
//   - [IPLContextualizedMetricData.SetLaunches]
//   - [IPLContextualizedMetricData.LaunchesOutput]
//   - [IPLContextualizedMetricData.MetalFrameRates]
//   - [IPLContextualizedMetricData.SetMetalFrameRates]
//   - [IPLContextualizedMetricData.MetalFrameRatesOutput]
//   - [IPLContextualizedMetricData.Resumes]
//   - [IPLContextualizedMetricData.SetResumes]
//   - [IPLContextualizedMetricData.ResumesOutput]
//   - [IPLContextualizedMetricData.ScrollCount]
//   - [IPLContextualizedMetricData.SetScrollCount]
//   - [IPLContextualizedMetricData.ScrollDurationMs]
//   - [IPLContextualizedMetricData.SetScrollDurationMs]
//   - [IPLContextualizedMetricData.SetAnimationHitchTotalAnimationDurationWeightedGlitchRatioSum]
//   - [IPLContextualizedMetricData.SetDBMetricsForType]
//   - [IPLContextualizedMetricData.SignpostIntervals]
//   - [IPLContextualizedMetricData.SetSignpostIntervals]
//   - [IPLContextualizedMetricData.SignpostIntervalsOutput]
//   - [IPLContextualizedMetricData.SlowHIDResponses]
//   - [IPLContextualizedMetricData.SetSlowHIDResponses]
//   - [IPLContextualizedMetricData.SlowHIDResponsesOutput]
//   - [IPLContextualizedMetricData.ToDictionary]
//   - [IPLContextualizedMetricData.TotalAnimationDuration]
//   - [IPLContextualizedMetricData.SetTotalAnimationDuration]
//   - [IPLContextualizedMetricData.WeightedGlitchRatioSum]
//   - [IPLContextualizedMetricData.SetWeightedGlitchRatioSum]
//   - [IPLContextualizedMetricData.WifiBytesIn]
//   - [IPLContextualizedMetricData.SetWifiBytesIn]
//   - [IPLContextualizedMetricData.WifiBytesOut]
//   - [IPLContextualizedMetricData.SetWifiBytesOut]
//   - [IPLContextualizedMetricData.InitWithCoder]
type IPLContextualizedMetricData interface {
	objectivec.IObject

	// Topic: Methods

	Activations() foundation.INSDictionary
	SetActivations(value foundation.INSDictionary)
	ActivationsOutput() objectivec.IObject
	AddActivationDurationForegroundActivationFlag(duration float64, foreground bool, flag objectivec.IObject)
	AddExitWithForegroundDomainCode(foreground bool, domain int64, code int64)
	AddExtendedLaunchDurationForeground(duration float64, foreground bool)
	AddGlitchWithDurationScrollDurationGlitchCountIsScrollStart(duration float64, duration2 float64, count uint64, start bool)
	AddHangDuration(duration float64)
	AddLaunchDurationForeground(duration float64, foreground bool)
	AddMetalFrameRateWithLayerNameFrameCountActiveSeconds(name objectivec.IObject, count uint64, seconds float64)
	AddResumeDuration(duration float64)
	AddSignpostIntervalEntry(entry objectivec.IObject)
	AddSlowHIDResponseDuration(duration float64)
	CellularBytesIn() uint64
	SetCellularBytesIn(value uint64)
	CellularBytesOut() uint64
	SetCellularBytesOut(value uint64)
	CpuInstructionsRetired() uint64
	SetCpuInstructionsRetired(value uint64)
	CpuTimeSeconds() float64
	SetCpuTimeSeconds(value float64)
	DiskBytesWritten() uint64
	SetDiskBytesWritten(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	Exits() foundation.INSDictionary
	SetExits(value foundation.INSDictionary)
	ExitsOutput() objectivec.IObject
	ExtendedLaunches() foundation.INSDictionary
	SetExtendedLaunches(value foundation.INSDictionary)
	ExtendedLaunchesOutput() objectivec.IObject
	GlitchCount() uint64
	SetGlitchCount(value uint64)
	GlitchDurationMs() float64
	SetGlitchDurationMs(value float64)
	GlitchesOutput() objectivec.IObject
	GpuTimeSeconds() float64
	SetGpuTimeSeconds(value float64)
	Hangs() foundation.INSArray
	SetHangs(value foundation.INSArray)
	HangsOutput() objectivec.IObject
	HasActivations() bool
	SetHasActivations(value bool)
	HasAnyMetrics() bool
	HasCPUMetrics() bool
	SetHasCPUMetrics(value bool)
	HasDiskIOMetrics() bool
	SetHasDiskIOMetrics(value bool)
	HasExits() bool
	SetHasExits(value bool)
	HasExtendedLaunches() bool
	SetHasExtendedLaunches(value bool)
	HasGPUMetrics() bool
	SetHasGPUMetrics(value bool)
	HasGlitches() bool
	SetHasGlitches(value bool)
	HasHangs() bool
	SetHasHangs(value bool)
	HasLaunches() bool
	SetHasLaunches(value bool)
	HasMetalFrameRates() bool
	SetHasMetalFrameRates(value bool)
	HasNetworkMetrics() bool
	SetHasNetworkMetrics(value bool)
	HasResumes() bool
	SetHasResumes(value bool)
	HasSignpostIntervals() bool
	SetHasSignpostIntervals(value bool)
	HasSlowHIDResponses() bool
	SetHasSlowHIDResponses(value bool)
	Launches() foundation.INSDictionary
	SetLaunches(value foundation.INSDictionary)
	LaunchesOutput() objectivec.IObject
	MetalFrameRates() foundation.INSDictionary
	SetMetalFrameRates(value foundation.INSDictionary)
	MetalFrameRatesOutput() objectivec.IObject
	Resumes() foundation.INSArray
	SetResumes(value foundation.INSArray)
	ResumesOutput() objectivec.IObject
	ScrollCount() uint64
	SetScrollCount(value uint64)
	ScrollDurationMs() float64
	SetScrollDurationMs(value float64)
	SetAnimationHitchTotalAnimationDurationWeightedGlitchRatioSum(duration float64, sum float64)
	SetDBMetricsForType(dBMetrics objectivec.IObject, type_ objectivec.IObject)
	SignpostIntervals() foundation.INSDictionary
	SetSignpostIntervals(value foundation.INSDictionary)
	SignpostIntervalsOutput() objectivec.IObject
	SlowHIDResponses() foundation.INSArray
	SetSlowHIDResponses(value foundation.INSArray)
	SlowHIDResponsesOutput() objectivec.IObject
	ToDictionary() objectivec.IObject
	TotalAnimationDuration() float64
	SetTotalAnimationDuration(value float64)
	WeightedGlitchRatioSum() float64
	SetWeightedGlitchRatioSum(value float64)
	WifiBytesIn() uint64
	SetWifiBytesIn(value uint64)
	WifiBytesOut() uint64
	SetWifiBytesOut(value uint64)
	InitWithCoder(coder foundation.INSCoder) PLContextualizedMetricData
}

// Init initializes the instance.
func (p PLContextualizedMetricData) Init() PLContextualizedMetricData {
	rv := objc.SendIfResponds[PLContextualizedMetricData](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLContextualizedMetricData) Autorelease() PLContextualizedMetricData {
	rv := objc.SendIfResponds[PLContextualizedMetricData](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLContextualizedMetricData creates a new PLContextualizedMetricData instance.
func NewPLContextualizedMetricData() PLContextualizedMetricData {
	class := getPLContextualizedMetricDataClass()
	rv := objc.SendIfResponds[PLContextualizedMetricData](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLContextualizedMetricDataWithCoder(coder objectivec.IObject) PLContextualizedMetricData {
	instance := getPLContextualizedMetricDataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLContextualizedMetricData{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PLContextualizedMetricDataFromID(rv)
}

func (p PLContextualizedMetricData) ActivationsOutput() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("activationsOutput"))
	return objectivec.Object{ID: rv}
}
func (p PLContextualizedMetricData) AddActivationDurationForegroundActivationFlag(duration float64, foreground bool, flag objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addActivationDuration:foreground:activationFlag:"), duration, foreground, flag)
}
func (p PLContextualizedMetricData) AddExitWithForegroundDomainCode(foreground bool, domain int64, code int64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addExitWithForeground:domain:code:"), foreground, domain, code)
}
func (p PLContextualizedMetricData) AddExtendedLaunchDurationForeground(duration float64, foreground bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addExtendedLaunchDuration:foreground:"), duration, foreground)
}
func (p PLContextualizedMetricData) AddGlitchWithDurationScrollDurationGlitchCountIsScrollStart(duration float64, duration2 float64, count uint64, start bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addGlitchWithDuration:scrollDuration:glitchCount:isScrollStart:"), duration, duration2, count, start)
}
func (p PLContextualizedMetricData) AddHangDuration(duration float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addHangDuration:"), duration)
}
func (p PLContextualizedMetricData) AddLaunchDurationForeground(duration float64, foreground bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addLaunchDuration:foreground:"), duration, foreground)
}
func (p PLContextualizedMetricData) AddMetalFrameRateWithLayerNameFrameCountActiveSeconds(name objectivec.IObject, count uint64, seconds float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addMetalFrameRateWithLayerName:frameCount:activeSeconds:"), name, count, seconds)
}
func (p PLContextualizedMetricData) AddResumeDuration(duration float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addResumeDuration:"), duration)
}
func (p PLContextualizedMetricData) AddSignpostIntervalEntry(entry objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addSignpostIntervalEntry:"), entry)
}
func (p PLContextualizedMetricData) AddSlowHIDResponseDuration(duration float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("addSlowHIDResponseDuration:"), duration)
}
func (p PLContextualizedMetricData) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (p PLContextualizedMetricData) ExitsOutput() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("exitsOutput"))
	return objectivec.Object{ID: rv}
}
func (p PLContextualizedMetricData) ExtendedLaunchesOutput() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("extendedLaunchesOutput"))
	return objectivec.Object{ID: rv}
}
func (p PLContextualizedMetricData) GlitchesOutput() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("glitchesOutput"))
	return objectivec.Object{ID: rv}
}
func (p PLContextualizedMetricData) HangsOutput() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("hangsOutput"))
	return objectivec.Object{ID: rv}
}
func (p PLContextualizedMetricData) LaunchesOutput() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("launchesOutput"))
	return objectivec.Object{ID: rv}
}
func (p PLContextualizedMetricData) MetalFrameRatesOutput() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("metalFrameRatesOutput"))
	return objectivec.Object{ID: rv}
}
func (p PLContextualizedMetricData) ResumesOutput() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("resumesOutput"))
	return objectivec.Object{ID: rv}
}
func (p PLContextualizedMetricData) SetAnimationHitchTotalAnimationDurationWeightedGlitchRatioSum(duration float64, sum float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setAnimationHitchTotalAnimationDuration:weightedGlitchRatioSum:"), duration, sum)
}
func (p PLContextualizedMetricData) SetDBMetricsForType(dBMetrics objectivec.IObject, type_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDBMetrics:forType:"), dBMetrics, type_)
}
func (p PLContextualizedMetricData) SignpostIntervalsOutput() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("signpostIntervalsOutput"))
	return objectivec.Object{ID: rv}
}
func (p PLContextualizedMetricData) SlowHIDResponsesOutput() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("slowHIDResponsesOutput"))
	return objectivec.Object{ID: rv}
}
func (p PLContextualizedMetricData) ToDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("toDictionary"))
	return objectivec.Object{ID: rv}
}
func (p PLContextualizedMetricData) InitWithCoder(coder foundation.INSCoder) PLContextualizedMetricData {
	rv := objc.SendIfResponds[PLContextualizedMetricData](p.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_PLContextualizedMetricDataClass PLContextualizedMetricDataClass) FromDictionary(dictionary objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLContextualizedMetricDataClass.class), objc.Sel("fromDictionary:"), dictionary)
	return objectivec.Object{ID: rv}
}
func (_PLContextualizedMetricDataClass PLContextualizedMetricDataClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLContextualizedMetricDataClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (p PLContextualizedMetricData) Activations() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("activations"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLContextualizedMetricData) SetActivations(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setActivations:"), value)
}
func (p PLContextualizedMetricData) CellularBytesIn() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("cellularBytesIn"))
	return rv
}
func (p PLContextualizedMetricData) SetCellularBytesIn(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCellularBytesIn:"), value)
}
func (p PLContextualizedMetricData) CellularBytesOut() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("cellularBytesOut"))
	return rv
}
func (p PLContextualizedMetricData) SetCellularBytesOut(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCellularBytesOut:"), value)
}
func (p PLContextualizedMetricData) CpuInstructionsRetired() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("cpuInstructionsRetired"))
	return rv
}
func (p PLContextualizedMetricData) SetCpuInstructionsRetired(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCpuInstructionsRetired:"), value)
}
func (p PLContextualizedMetricData) CpuTimeSeconds() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("cpuTimeSeconds"))
	return rv
}
func (p PLContextualizedMetricData) SetCpuTimeSeconds(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCpuTimeSeconds:"), value)
}
func (p PLContextualizedMetricData) DiskBytesWritten() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("diskBytesWritten"))
	return rv
}
func (p PLContextualizedMetricData) SetDiskBytesWritten(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDiskBytesWritten:"), value)
}
func (p PLContextualizedMetricData) Exits() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("exits"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLContextualizedMetricData) SetExits(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setExits:"), value)
}
func (p PLContextualizedMetricData) ExtendedLaunches() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("extendedLaunches"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLContextualizedMetricData) SetExtendedLaunches(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setExtendedLaunches:"), value)
}
func (p PLContextualizedMetricData) GlitchCount() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("glitchCount"))
	return rv
}
func (p PLContextualizedMetricData) SetGlitchCount(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setGlitchCount:"), value)
}
func (p PLContextualizedMetricData) GlitchDurationMs() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("glitchDurationMs"))
	return rv
}
func (p PLContextualizedMetricData) SetGlitchDurationMs(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setGlitchDurationMs:"), value)
}
func (p PLContextualizedMetricData) GpuTimeSeconds() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("gpuTimeSeconds"))
	return rv
}
func (p PLContextualizedMetricData) SetGpuTimeSeconds(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setGpuTimeSeconds:"), value)
}
func (p PLContextualizedMetricData) Hangs() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("hangs"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLContextualizedMetricData) SetHangs(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHangs:"), value)
}
func (p PLContextualizedMetricData) HasActivations() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasActivations"))
	return rv
}
func (p PLContextualizedMetricData) SetHasActivations(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasActivations:"), value)
}
func (p PLContextualizedMetricData) HasAnyMetrics() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasAnyMetrics"))
	return rv
}
func (p PLContextualizedMetricData) HasCPUMetrics() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasCPUMetrics"))
	return rv
}
func (p PLContextualizedMetricData) SetHasCPUMetrics(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasCPUMetrics:"), value)
}
func (p PLContextualizedMetricData) HasDiskIOMetrics() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasDiskIOMetrics"))
	return rv
}
func (p PLContextualizedMetricData) SetHasDiskIOMetrics(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasDiskIOMetrics:"), value)
}
func (p PLContextualizedMetricData) HasExits() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasExits"))
	return rv
}
func (p PLContextualizedMetricData) SetHasExits(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasExits:"), value)
}
func (p PLContextualizedMetricData) HasExtendedLaunches() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasExtendedLaunches"))
	return rv
}
func (p PLContextualizedMetricData) SetHasExtendedLaunches(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasExtendedLaunches:"), value)
}
func (p PLContextualizedMetricData) HasGPUMetrics() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasGPUMetrics"))
	return rv
}
func (p PLContextualizedMetricData) SetHasGPUMetrics(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasGPUMetrics:"), value)
}
func (p PLContextualizedMetricData) HasGlitches() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasGlitches"))
	return rv
}
func (p PLContextualizedMetricData) SetHasGlitches(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasGlitches:"), value)
}
func (p PLContextualizedMetricData) HasHangs() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasHangs"))
	return rv
}
func (p PLContextualizedMetricData) SetHasHangs(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasHangs:"), value)
}
func (p PLContextualizedMetricData) HasLaunches() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasLaunches"))
	return rv
}
func (p PLContextualizedMetricData) SetHasLaunches(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasLaunches:"), value)
}
func (p PLContextualizedMetricData) HasMetalFrameRates() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasMetalFrameRates"))
	return rv
}
func (p PLContextualizedMetricData) SetHasMetalFrameRates(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasMetalFrameRates:"), value)
}
func (p PLContextualizedMetricData) HasNetworkMetrics() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasNetworkMetrics"))
	return rv
}
func (p PLContextualizedMetricData) SetHasNetworkMetrics(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasNetworkMetrics:"), value)
}
func (p PLContextualizedMetricData) HasResumes() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasResumes"))
	return rv
}
func (p PLContextualizedMetricData) SetHasResumes(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasResumes:"), value)
}
func (p PLContextualizedMetricData) HasSignpostIntervals() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasSignpostIntervals"))
	return rv
}
func (p PLContextualizedMetricData) SetHasSignpostIntervals(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasSignpostIntervals:"), value)
}
func (p PLContextualizedMetricData) HasSlowHIDResponses() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasSlowHIDResponses"))
	return rv
}
func (p PLContextualizedMetricData) SetHasSlowHIDResponses(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setHasSlowHIDResponses:"), value)
}
func (p PLContextualizedMetricData) Launches() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("launches"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLContextualizedMetricData) SetLaunches(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setLaunches:"), value)
}
func (p PLContextualizedMetricData) MetalFrameRates() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("metalFrameRates"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLContextualizedMetricData) SetMetalFrameRates(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMetalFrameRates:"), value)
}
func (p PLContextualizedMetricData) Resumes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("resumes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLContextualizedMetricData) SetResumes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setResumes:"), value)
}
func (p PLContextualizedMetricData) ScrollCount() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("scrollCount"))
	return rv
}
func (p PLContextualizedMetricData) SetScrollCount(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setScrollCount:"), value)
}
func (p PLContextualizedMetricData) ScrollDurationMs() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("scrollDurationMs"))
	return rv
}
func (p PLContextualizedMetricData) SetScrollDurationMs(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setScrollDurationMs:"), value)
}
func (p PLContextualizedMetricData) SignpostIntervals() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("signpostIntervals"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLContextualizedMetricData) SetSignpostIntervals(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSignpostIntervals:"), value)
}
func (p PLContextualizedMetricData) SlowHIDResponses() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("slowHIDResponses"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLContextualizedMetricData) SetSlowHIDResponses(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSlowHIDResponses:"), value)
}
func (p PLContextualizedMetricData) TotalAnimationDuration() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("totalAnimationDuration"))
	return rv
}
func (p PLContextualizedMetricData) SetTotalAnimationDuration(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTotalAnimationDuration:"), value)
}
func (p PLContextualizedMetricData) WeightedGlitchRatioSum() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("weightedGlitchRatioSum"))
	return rv
}
func (p PLContextualizedMetricData) SetWeightedGlitchRatioSum(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWeightedGlitchRatioSum:"), value)
}
func (p PLContextualizedMetricData) WifiBytesIn() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("wifiBytesIn"))
	return rv
}
func (p PLContextualizedMetricData) SetWifiBytesIn(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWifiBytesIn:"), value)
}
func (p PLContextualizedMetricData) WifiBytesOut() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("wifiBytesOut"))
	return rv
}
func (p PLContextualizedMetricData) SetWifiBytesOut(value uint64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setWifiBytesOut:"), value)
}
