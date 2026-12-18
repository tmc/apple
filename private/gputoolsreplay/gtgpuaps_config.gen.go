// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTGPUAPSConfig] class.
var (
	_GTGPUAPSConfigClass     GTGPUAPSConfigClass
	_GTGPUAPSConfigClassOnce sync.Once
)

func getGTGPUAPSConfigClass() GTGPUAPSConfigClass {
	_GTGPUAPSConfigClassOnce.Do(func() {
		_GTGPUAPSConfigClass = GTGPUAPSConfigClass{class: objc.GetClass("GTGPUAPSConfig")}
	})
	return _GTGPUAPSConfigClass
}

// GetGTGPUAPSConfigClass returns the class object for GTGPUAPSConfig.
func GetGTGPUAPSConfigClass() GTGPUAPSConfigClass {
	return getGTGPUAPSConfigClass()
}

type GTGPUAPSConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTGPUAPSConfigClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTGPUAPSConfigClass) Alloc() GTGPUAPSConfig {
	rv := objc.SendIfResponds[GTGPUAPSConfig](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTGPUAPSConfig.BufferSizeInKb]
//   - [GTGPUAPSConfig.SetBufferSizeInKb]
//   - [GTGPUAPSConfig.CliqueAdvanceReason]
//   - [GTGPUAPSConfig.SetCliqueAdvanceReason]
//   - [GTGPUAPSConfig.CliqueTraceLevel]
//   - [GTGPUAPSConfig.SetCliqueTraceLevel]
//   - [GTGPUAPSConfig.CountPeriod]
//   - [GTGPUAPSConfig.SetCountPeriod]
//   - [GTGPUAPSConfig.Duration]
//   - [GTGPUAPSConfig.SetDuration]
//   - [GTGPUAPSConfig.EmitPos]
//   - [GTGPUAPSConfig.SetEmitPos]
//   - [GTGPUAPSConfig.EmitThreadControlFlow]
//   - [GTGPUAPSConfig.SetEmitThreadControlFlow]
//   - [GTGPUAPSConfig.EslInstTracing]
//   - [GTGPUAPSConfig.SetEslInstTracing]
//   - [GTGPUAPSConfig.GrcOptions]
//   - [GTGPUAPSConfig.GrcTrigger]
//   - [GTGPUAPSConfig.MGPUMask]
//   - [GTGPUAPSConfig.SetMGPUMask]
//   - [GTGPUAPSConfig.OverrideCliqueAdvanceReason]
//   - [GTGPUAPSConfig.SetOverrideCliqueAdvanceReason]
//   - [GTGPUAPSConfig.OverrideCliqueTraceLevel]
//   - [GTGPUAPSConfig.SetOverrideCliqueTraceLevel]
//   - [GTGPUAPSConfig.OverrideCountPeriod]
//   - [GTGPUAPSConfig.SetOverrideCountPeriod]
//   - [GTGPUAPSConfig.OverrideEmitPos]
//   - [GTGPUAPSConfig.SetOverrideEmitPos]
//   - [GTGPUAPSConfig.OverrideEmitThreadControlFlow]
//   - [GTGPUAPSConfig.SetOverrideEmitThreadControlFlow]
//   - [GTGPUAPSConfig.OverrideEslInstTracing]
//   - [GTGPUAPSConfig.SetOverrideEslInstTracing]
//   - [GTGPUAPSConfig.OverridePulsePeriod]
//   - [GTGPUAPSConfig.SetOverridePulsePeriod]
//   - [GTGPUAPSConfig.OverrideTileTracing]
//   - [GTGPUAPSConfig.SetOverrideTileTracing]
//   - [GTGPUAPSConfig.PulsePeriod]
//   - [GTGPUAPSConfig.SetPulsePeriod]
//   - [GTGPUAPSConfig.ReadConfig]
//   - [GTGPUAPSConfig.SubSamplingMinTraced]
//   - [GTGPUAPSConfig.SetSubSamplingMinTraced]
//   - [GTGPUAPSConfig.SubSamplingTargetThreshold]
//   - [GTGPUAPSConfig.SetSubSamplingTargetThreshold]
//   - [GTGPUAPSConfig.SyncDrainMode]
//   - [GTGPUAPSConfig.SetSyncDrainMode]
//   - [GTGPUAPSConfig.SystemTimePeriod]
//   - [GTGPUAPSConfig.SetSystemTimePeriod]
//   - [GTGPUAPSConfig.TileTracing]
//   - [GTGPUAPSConfig.SetTileTracing]
//   - [GTGPUAPSConfig.ToDictionary]
//   - [GTGPUAPSConfig.UscMaskPerMGPU]
//   - [GTGPUAPSConfig.SetUscMaskPerMGPU]
//   - [GTGPUAPSConfig.UscNumPerMGPU]
//   - [GTGPUAPSConfig.SetUscNumPerMGPU]
//   - [GTGPUAPSConfig.InitForCounters]
//   - [GTGPUAPSConfig.InitForMinModeTimeline]
//   - [GTGPUAPSConfig.InitForProfiling]
//   - [GTGPUAPSConfig.InitForProfilingConfigurationDetermination]
//   - [GTGPUAPSConfig.InitForTimeline]
//   - [GTGPUAPSConfig.InitForTimelineConfigurationDetermination]
type GTGPUAPSConfig struct {
	objectivec.Object
}

// GTGPUAPSConfigFromID constructs a [GTGPUAPSConfig] from an objc.ID.
func GTGPUAPSConfigFromID(id objc.ID) GTGPUAPSConfig {
	return GTGPUAPSConfig{objectivec.Object{ID: id}}
}

// Ensure GTGPUAPSConfig implements IGTGPUAPSConfig.
var _ IGTGPUAPSConfig = GTGPUAPSConfig{}

// An interface definition for the [GTGPUAPSConfig] class.
//
// # Methods
//
//   - [IGTGPUAPSConfig.BufferSizeInKb]
//   - [IGTGPUAPSConfig.SetBufferSizeInKb]
//   - [IGTGPUAPSConfig.CliqueAdvanceReason]
//   - [IGTGPUAPSConfig.SetCliqueAdvanceReason]
//   - [IGTGPUAPSConfig.CliqueTraceLevel]
//   - [IGTGPUAPSConfig.SetCliqueTraceLevel]
//   - [IGTGPUAPSConfig.CountPeriod]
//   - [IGTGPUAPSConfig.SetCountPeriod]
//   - [IGTGPUAPSConfig.Duration]
//   - [IGTGPUAPSConfig.SetDuration]
//   - [IGTGPUAPSConfig.EmitPos]
//   - [IGTGPUAPSConfig.SetEmitPos]
//   - [IGTGPUAPSConfig.EmitThreadControlFlow]
//   - [IGTGPUAPSConfig.SetEmitThreadControlFlow]
//   - [IGTGPUAPSConfig.EslInstTracing]
//   - [IGTGPUAPSConfig.SetEslInstTracing]
//   - [IGTGPUAPSConfig.GrcOptions]
//   - [IGTGPUAPSConfig.GrcTrigger]
//   - [IGTGPUAPSConfig.MGPUMask]
//   - [IGTGPUAPSConfig.SetMGPUMask]
//   - [IGTGPUAPSConfig.OverrideCliqueAdvanceReason]
//   - [IGTGPUAPSConfig.SetOverrideCliqueAdvanceReason]
//   - [IGTGPUAPSConfig.OverrideCliqueTraceLevel]
//   - [IGTGPUAPSConfig.SetOverrideCliqueTraceLevel]
//   - [IGTGPUAPSConfig.OverrideCountPeriod]
//   - [IGTGPUAPSConfig.SetOverrideCountPeriod]
//   - [IGTGPUAPSConfig.OverrideEmitPos]
//   - [IGTGPUAPSConfig.SetOverrideEmitPos]
//   - [IGTGPUAPSConfig.OverrideEmitThreadControlFlow]
//   - [IGTGPUAPSConfig.SetOverrideEmitThreadControlFlow]
//   - [IGTGPUAPSConfig.OverrideEslInstTracing]
//   - [IGTGPUAPSConfig.SetOverrideEslInstTracing]
//   - [IGTGPUAPSConfig.OverridePulsePeriod]
//   - [IGTGPUAPSConfig.SetOverridePulsePeriod]
//   - [IGTGPUAPSConfig.OverrideTileTracing]
//   - [IGTGPUAPSConfig.SetOverrideTileTracing]
//   - [IGTGPUAPSConfig.PulsePeriod]
//   - [IGTGPUAPSConfig.SetPulsePeriod]
//   - [IGTGPUAPSConfig.ReadConfig]
//   - [IGTGPUAPSConfig.SubSamplingMinTraced]
//   - [IGTGPUAPSConfig.SetSubSamplingMinTraced]
//   - [IGTGPUAPSConfig.SubSamplingTargetThreshold]
//   - [IGTGPUAPSConfig.SetSubSamplingTargetThreshold]
//   - [IGTGPUAPSConfig.SyncDrainMode]
//   - [IGTGPUAPSConfig.SetSyncDrainMode]
//   - [IGTGPUAPSConfig.SystemTimePeriod]
//   - [IGTGPUAPSConfig.SetSystemTimePeriod]
//   - [IGTGPUAPSConfig.TileTracing]
//   - [IGTGPUAPSConfig.SetTileTracing]
//   - [IGTGPUAPSConfig.ToDictionary]
//   - [IGTGPUAPSConfig.UscMaskPerMGPU]
//   - [IGTGPUAPSConfig.SetUscMaskPerMGPU]
//   - [IGTGPUAPSConfig.UscNumPerMGPU]
//   - [IGTGPUAPSConfig.SetUscNumPerMGPU]
//   - [IGTGPUAPSConfig.InitForCounters]
//   - [IGTGPUAPSConfig.InitForMinModeTimeline]
//   - [IGTGPUAPSConfig.InitForProfiling]
//   - [IGTGPUAPSConfig.InitForProfilingConfigurationDetermination]
//   - [IGTGPUAPSConfig.InitForTimeline]
//   - [IGTGPUAPSConfig.InitForTimelineConfigurationDetermination]
type IGTGPUAPSConfig interface {
	objectivec.IObject

	// Topic: Methods

	BufferSizeInKb() uint64
	SetBufferSizeInKb(value uint64)
	CliqueAdvanceReason() bool
	SetCliqueAdvanceReason(value bool)
	CliqueTraceLevel() uint64
	SetCliqueTraceLevel(value uint64)
	CountPeriod() uint64
	SetCountPeriod(value uint64)
	Duration() uint64
	SetDuration(value uint64)
	EmitPos() uint64
	SetEmitPos(value uint64)
	EmitThreadControlFlow() uint64
	SetEmitThreadControlFlow(value uint64)
	EslInstTracing() uint64
	SetEslInstTracing(value uint64)
	GrcOptions() foundation.INSDictionary
	GrcTrigger() foundation.INSDictionary
	MGPUMask() uint64
	SetMGPUMask(value uint64)
	OverrideCliqueAdvanceReason() bool
	SetOverrideCliqueAdvanceReason(value bool)
	OverrideCliqueTraceLevel() uint64
	SetOverrideCliqueTraceLevel(value uint64)
	OverrideCountPeriod() uint64
	SetOverrideCountPeriod(value uint64)
	OverrideEmitPos() uint64
	SetOverrideEmitPos(value uint64)
	OverrideEmitThreadControlFlow() uint64
	SetOverrideEmitThreadControlFlow(value uint64)
	OverrideEslInstTracing() uint64
	SetOverrideEslInstTracing(value uint64)
	OverridePulsePeriod() uint64
	SetOverridePulsePeriod(value uint64)
	OverrideTileTracing() uint64
	SetOverrideTileTracing(value uint64)
	PulsePeriod() uint64
	SetPulsePeriod(value uint64)
	ReadConfig(config objectivec.IObject)
	SubSamplingMinTraced() uint64
	SetSubSamplingMinTraced(value uint64)
	SubSamplingTargetThreshold() uint64
	SetSubSamplingTargetThreshold(value uint64)
	SyncDrainMode() uint64
	SetSyncDrainMode(value uint64)
	SystemTimePeriod() uint64
	SetSystemTimePeriod(value uint64)
	TileTracing() uint64
	SetTileTracing(value uint64)
	ToDictionary() objectivec.IObject
	UscMaskPerMGPU() foundation.INSDictionary
	SetUscMaskPerMGPU(value foundation.INSDictionary)
	UscNumPerMGPU() uint64
	SetUscNumPerMGPU(value uint64)
	InitForCounters() GTGPUAPSConfig
	InitForMinModeTimeline() GTGPUAPSConfig
	InitForProfiling() GTGPUAPSConfig
	InitForProfilingConfigurationDetermination() GTGPUAPSConfig
	InitForTimeline() GTGPUAPSConfig
	InitForTimelineConfigurationDetermination() GTGPUAPSConfig
}

// Init initializes the instance.
func (g GTGPUAPSConfig) Init() GTGPUAPSConfig {
	rv := objc.SendIfResponds[GTGPUAPSConfig](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTGPUAPSConfig) Autorelease() GTGPUAPSConfig {
	rv := objc.SendIfResponds[GTGPUAPSConfig](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTGPUAPSConfig creates a new GTGPUAPSConfig instance.
func NewGTGPUAPSConfig() GTGPUAPSConfig {
	class := getGTGPUAPSConfigClass()
	rv := objc.SendIfResponds[GTGPUAPSConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTGPUAPSConfigForCounters() GTGPUAPSConfig {
	instance := getGTGPUAPSConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForCounters")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTGPUAPSConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForCounters"))
	return GTGPUAPSConfigFromID(rv)
}

func NewGTGPUAPSConfigForMinModeTimeline() GTGPUAPSConfig {
	instance := getGTGPUAPSConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForMinModeTimeline")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTGPUAPSConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForMinModeTimeline"))
	return GTGPUAPSConfigFromID(rv)
}

func NewGTGPUAPSConfigForProfiling() GTGPUAPSConfig {
	instance := getGTGPUAPSConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForProfiling")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTGPUAPSConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForProfiling"))
	return GTGPUAPSConfigFromID(rv)
}

func NewGTGPUAPSConfigForProfilingConfigurationDetermination() GTGPUAPSConfig {
	instance := getGTGPUAPSConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForProfilingConfigurationDetermination")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTGPUAPSConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForProfilingConfigurationDetermination"))
	return GTGPUAPSConfigFromID(rv)
}

func NewGTGPUAPSConfigForTimeline() GTGPUAPSConfig {
	instance := getGTGPUAPSConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForTimeline")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTGPUAPSConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForTimeline"))
	return GTGPUAPSConfigFromID(rv)
}

func NewGTGPUAPSConfigForTimelineConfigurationDetermination() GTGPUAPSConfig {
	instance := getGTGPUAPSConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForTimelineConfigurationDetermination")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTGPUAPSConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForTimelineConfigurationDetermination"))
	return GTGPUAPSConfigFromID(rv)
}

func (g GTGPUAPSConfig) ReadConfig(config objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("readConfig:"), config)
}
func (g GTGPUAPSConfig) ToDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("toDictionary"))
	return objectivec.Object{ID: rv}
}
func (g GTGPUAPSConfig) InitForCounters() GTGPUAPSConfig {
	rv := objc.SendIfResponds[GTGPUAPSConfig](g.ID, objc.Sel("initForCounters"))
	return rv
}
func (g GTGPUAPSConfig) InitForMinModeTimeline() GTGPUAPSConfig {
	rv := objc.SendIfResponds[GTGPUAPSConfig](g.ID, objc.Sel("initForMinModeTimeline"))
	return rv
}
func (g GTGPUAPSConfig) InitForProfiling() GTGPUAPSConfig {
	rv := objc.SendIfResponds[GTGPUAPSConfig](g.ID, objc.Sel("initForProfiling"))
	return rv
}
func (g GTGPUAPSConfig) InitForProfilingConfigurationDetermination() GTGPUAPSConfig {
	rv := objc.SendIfResponds[GTGPUAPSConfig](g.ID, objc.Sel("initForProfilingConfigurationDetermination"))
	return rv
}
func (g GTGPUAPSConfig) InitForTimeline() GTGPUAPSConfig {
	rv := objc.SendIfResponds[GTGPUAPSConfig](g.ID, objc.Sel("initForTimeline"))
	return rv
}
func (g GTGPUAPSConfig) InitForTimelineConfigurationDetermination() GTGPUAPSConfig {
	rv := objc.SendIfResponds[GTGPUAPSConfig](g.ID, objc.Sel("initForTimelineConfigurationDetermination"))
	return rv
}

func (g GTGPUAPSConfig) BufferSizeInKb() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("bufferSizeInKb"))
	return rv
}
func (g GTGPUAPSConfig) SetBufferSizeInKb(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBufferSizeInKb:"), value)
}
func (g GTGPUAPSConfig) CliqueAdvanceReason() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("cliqueAdvanceReason"))
	return rv
}
func (g GTGPUAPSConfig) SetCliqueAdvanceReason(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCliqueAdvanceReason:"), value)
}
func (g GTGPUAPSConfig) CliqueTraceLevel() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("cliqueTraceLevel"))
	return rv
}
func (g GTGPUAPSConfig) SetCliqueTraceLevel(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCliqueTraceLevel:"), value)
}
func (g GTGPUAPSConfig) CountPeriod() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("countPeriod"))
	return rv
}
func (g GTGPUAPSConfig) SetCountPeriod(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCountPeriod:"), value)
}
func (g GTGPUAPSConfig) Duration() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("duration"))
	return rv
}
func (g GTGPUAPSConfig) SetDuration(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDuration:"), value)
}
func (g GTGPUAPSConfig) EmitPos() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("emitPos"))
	return rv
}
func (g GTGPUAPSConfig) SetEmitPos(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEmitPos:"), value)
}
func (g GTGPUAPSConfig) EmitThreadControlFlow() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("emitThreadControlFlow"))
	return rv
}
func (g GTGPUAPSConfig) SetEmitThreadControlFlow(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEmitThreadControlFlow:"), value)
}
func (g GTGPUAPSConfig) EslInstTracing() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("eslInstTracing"))
	return rv
}
func (g GTGPUAPSConfig) SetEslInstTracing(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEslInstTracing:"), value)
}
func (g GTGPUAPSConfig) GrcOptions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("grcOptions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTGPUAPSConfig) GrcTrigger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("grcTrigger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTGPUAPSConfig) MGPUMask() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("mGPUMask"))
	return rv
}
func (g GTGPUAPSConfig) SetMGPUMask(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMGPUMask:"), value)
}
func (g GTGPUAPSConfig) OverrideCliqueAdvanceReason() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("overrideCliqueAdvanceReason"))
	return rv
}
func (g GTGPUAPSConfig) SetOverrideCliqueAdvanceReason(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOverrideCliqueAdvanceReason:"), value)
}
func (g GTGPUAPSConfig) OverrideCliqueTraceLevel() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("overrideCliqueTraceLevel"))
	return rv
}
func (g GTGPUAPSConfig) SetOverrideCliqueTraceLevel(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOverrideCliqueTraceLevel:"), value)
}
func (g GTGPUAPSConfig) OverrideCountPeriod() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("overrideCountPeriod"))
	return rv
}
func (g GTGPUAPSConfig) SetOverrideCountPeriod(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOverrideCountPeriod:"), value)
}
func (g GTGPUAPSConfig) OverrideEmitPos() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("overrideEmitPos"))
	return rv
}
func (g GTGPUAPSConfig) SetOverrideEmitPos(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOverrideEmitPos:"), value)
}
func (g GTGPUAPSConfig) OverrideEmitThreadControlFlow() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("overrideEmitThreadControlFlow"))
	return rv
}
func (g GTGPUAPSConfig) SetOverrideEmitThreadControlFlow(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOverrideEmitThreadControlFlow:"), value)
}
func (g GTGPUAPSConfig) OverrideEslInstTracing() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("overrideEslInstTracing"))
	return rv
}
func (g GTGPUAPSConfig) SetOverrideEslInstTracing(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOverrideEslInstTracing:"), value)
}
func (g GTGPUAPSConfig) OverridePulsePeriod() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("overridePulsePeriod"))
	return rv
}
func (g GTGPUAPSConfig) SetOverridePulsePeriod(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOverridePulsePeriod:"), value)
}
func (g GTGPUAPSConfig) OverrideTileTracing() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("overrideTileTracing"))
	return rv
}
func (g GTGPUAPSConfig) SetOverrideTileTracing(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOverrideTileTracing:"), value)
}
func (g GTGPUAPSConfig) PulsePeriod() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pulsePeriod"))
	return rv
}
func (g GTGPUAPSConfig) SetPulsePeriod(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPulsePeriod:"), value)
}
func (g GTGPUAPSConfig) SubSamplingMinTraced() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("subSamplingMinTraced"))
	return rv
}
func (g GTGPUAPSConfig) SetSubSamplingMinTraced(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSubSamplingMinTraced:"), value)
}
func (g GTGPUAPSConfig) SubSamplingTargetThreshold() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("subSamplingTargetThreshold"))
	return rv
}
func (g GTGPUAPSConfig) SetSubSamplingTargetThreshold(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSubSamplingTargetThreshold:"), value)
}
func (g GTGPUAPSConfig) SyncDrainMode() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("syncDrainMode"))
	return rv
}
func (g GTGPUAPSConfig) SetSyncDrainMode(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSyncDrainMode:"), value)
}
func (g GTGPUAPSConfig) SystemTimePeriod() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("systemTimePeriod"))
	return rv
}
func (g GTGPUAPSConfig) SetSystemTimePeriod(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSystemTimePeriod:"), value)
}
func (g GTGPUAPSConfig) TileTracing() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("tileTracing"))
	return rv
}
func (g GTGPUAPSConfig) SetTileTracing(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTileTracing:"), value)
}
func (g GTGPUAPSConfig) UscMaskPerMGPU() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("uscMaskPerMGPU"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTGPUAPSConfig) SetUscMaskPerMGPU(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUscMaskPerMGPU:"), value)
}
func (g GTGPUAPSConfig) UscNumPerMGPU() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("uscNumPerMGPU"))
	return rv
}
func (g GTGPUAPSConfig) SetUscNumPerMGPU(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUscNumPerMGPU:"), value)
}
