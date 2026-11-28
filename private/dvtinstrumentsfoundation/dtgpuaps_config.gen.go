// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGPUAPSConfig] class.
var (
	_DTGPUAPSConfigClass     DTGPUAPSConfigClass
	_DTGPUAPSConfigClassOnce sync.Once
)

func getDTGPUAPSConfigClass() DTGPUAPSConfigClass {
	_DTGPUAPSConfigClassOnce.Do(func() {
		_DTGPUAPSConfigClass = DTGPUAPSConfigClass{class: objc.GetClass("DTGPUAPSConfig")}
	})
	return _DTGPUAPSConfigClass
}

// GetDTGPUAPSConfigClass returns the class object for DTGPUAPSConfig.
func GetDTGPUAPSConfigClass() DTGPUAPSConfigClass {
	return getDTGPUAPSConfigClass()
}

type DTGPUAPSConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGPUAPSConfigClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGPUAPSConfigClass) Alloc() DTGPUAPSConfig {
	rv := objc.SendIfResponds[DTGPUAPSConfig](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGPUAPSConfig.CliqueTraceLevel]
//   - [DTGPUAPSConfig.SetCliqueTraceLevel]
//   - [DTGPUAPSConfig.CountPeriod]
//   - [DTGPUAPSConfig.SetCountPeriod]
//   - [DTGPUAPSConfig.Duration]
//   - [DTGPUAPSConfig.SetDuration]
//   - [DTGPUAPSConfig.EmitPos]
//   - [DTGPUAPSConfig.SetEmitPos]
//   - [DTGPUAPSConfig.EmitThreadControlFlow]
//   - [DTGPUAPSConfig.SetEmitThreadControlFlow]
//   - [DTGPUAPSConfig.EslInstTracing]
//   - [DTGPUAPSConfig.SetEslInstTracing]
//   - [DTGPUAPSConfig.GrcOptions]
//   - [DTGPUAPSConfig.GrcTrigger]
//   - [DTGPUAPSConfig.NRingBuffers]
//   - [DTGPUAPSConfig.SetNRingBuffers]
//   - [DTGPUAPSConfig.PulsePeriod]
//   - [DTGPUAPSConfig.SetPulsePeriod]
//   - [DTGPUAPSConfig.ReadConfig]
//   - [DTGPUAPSConfig.RingBufferSizeInKB]
//   - [DTGPUAPSConfig.SetRingBufferSizeInKB]
//   - [DTGPUAPSConfig.SubSamplingMinTraced]
//   - [DTGPUAPSConfig.SetSubSamplingMinTraced]
//   - [DTGPUAPSConfig.SubSamplingTargetThreshold]
//   - [DTGPUAPSConfig.SetSubSamplingTargetThreshold]
//   - [DTGPUAPSConfig.SystemTimePeriod]
//   - [DTGPUAPSConfig.SetSystemTimePeriod]
//   - [DTGPUAPSConfig.TileTracing]
//   - [DTGPUAPSConfig.SetTileTracing]
//   - [DTGPUAPSConfig.ToDictionary]
type DTGPUAPSConfig struct {
	objectivec.Object
}

// DTGPUAPSConfigFromID constructs a [DTGPUAPSConfig] from an objc.ID.
func DTGPUAPSConfigFromID(id objc.ID) DTGPUAPSConfig {
	return DTGPUAPSConfig{objectivec.Object{ID: id}}
}

// Ensure DTGPUAPSConfig implements IDTGPUAPSConfig.
var _ IDTGPUAPSConfig = DTGPUAPSConfig{}

// An interface definition for the [DTGPUAPSConfig] class.
//
// # Methods
//
//   - [IDTGPUAPSConfig.CliqueTraceLevel]
//   - [IDTGPUAPSConfig.SetCliqueTraceLevel]
//   - [IDTGPUAPSConfig.CountPeriod]
//   - [IDTGPUAPSConfig.SetCountPeriod]
//   - [IDTGPUAPSConfig.Duration]
//   - [IDTGPUAPSConfig.SetDuration]
//   - [IDTGPUAPSConfig.EmitPos]
//   - [IDTGPUAPSConfig.SetEmitPos]
//   - [IDTGPUAPSConfig.EmitThreadControlFlow]
//   - [IDTGPUAPSConfig.SetEmitThreadControlFlow]
//   - [IDTGPUAPSConfig.EslInstTracing]
//   - [IDTGPUAPSConfig.SetEslInstTracing]
//   - [IDTGPUAPSConfig.GrcOptions]
//   - [IDTGPUAPSConfig.GrcTrigger]
//   - [IDTGPUAPSConfig.NRingBuffers]
//   - [IDTGPUAPSConfig.SetNRingBuffers]
//   - [IDTGPUAPSConfig.PulsePeriod]
//   - [IDTGPUAPSConfig.SetPulsePeriod]
//   - [IDTGPUAPSConfig.ReadConfig]
//   - [IDTGPUAPSConfig.RingBufferSizeInKB]
//   - [IDTGPUAPSConfig.SetRingBufferSizeInKB]
//   - [IDTGPUAPSConfig.SubSamplingMinTraced]
//   - [IDTGPUAPSConfig.SetSubSamplingMinTraced]
//   - [IDTGPUAPSConfig.SubSamplingTargetThreshold]
//   - [IDTGPUAPSConfig.SetSubSamplingTargetThreshold]
//   - [IDTGPUAPSConfig.SystemTimePeriod]
//   - [IDTGPUAPSConfig.SetSystemTimePeriod]
//   - [IDTGPUAPSConfig.TileTracing]
//   - [IDTGPUAPSConfig.SetTileTracing]
//   - [IDTGPUAPSConfig.ToDictionary]
type IDTGPUAPSConfig interface {
	objectivec.IObject

	// Topic: Methods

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
	NRingBuffers() uint64
	SetNRingBuffers(value uint64)
	PulsePeriod() uint64
	SetPulsePeriod(value uint64)
	ReadConfig(config objectivec.IObject)
	RingBufferSizeInKB() uint64
	SetRingBufferSizeInKB(value uint64)
	SubSamplingMinTraced() uint64
	SetSubSamplingMinTraced(value uint64)
	SubSamplingTargetThreshold() uint64
	SetSubSamplingTargetThreshold(value uint64)
	SystemTimePeriod() uint64
	SetSystemTimePeriod(value uint64)
	TileTracing() uint64
	SetTileTracing(value uint64)
	ToDictionary() objectivec.IObject
}

// Init initializes the instance.
func (d DTGPUAPSConfig) Init() DTGPUAPSConfig {
	rv := objc.SendIfResponds[DTGPUAPSConfig](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGPUAPSConfig) Autorelease() DTGPUAPSConfig {
	rv := objc.SendIfResponds[DTGPUAPSConfig](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGPUAPSConfig creates a new DTGPUAPSConfig instance.
func NewDTGPUAPSConfig() DTGPUAPSConfig {
	class := getDTGPUAPSConfigClass()
	rv := objc.SendIfResponds[DTGPUAPSConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTGPUAPSConfig) ReadConfig(config objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("readConfig:"), config)
}
func (d DTGPUAPSConfig) ToDictionary() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("toDictionary"))
	return objectivec.Object{ID: rv}
}

func (d DTGPUAPSConfig) CliqueTraceLevel() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("cliqueTraceLevel"))
	return rv
}
func (d DTGPUAPSConfig) SetCliqueTraceLevel(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCliqueTraceLevel:"), value)
}
func (d DTGPUAPSConfig) CountPeriod() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("countPeriod"))
	return rv
}
func (d DTGPUAPSConfig) SetCountPeriod(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCountPeriod:"), value)
}
func (d DTGPUAPSConfig) Duration() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("duration"))
	return rv
}
func (d DTGPUAPSConfig) SetDuration(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDuration:"), value)
}
func (d DTGPUAPSConfig) EmitPos() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("emitPos"))
	return rv
}
func (d DTGPUAPSConfig) SetEmitPos(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEmitPos:"), value)
}
func (d DTGPUAPSConfig) EmitThreadControlFlow() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("emitThreadControlFlow"))
	return rv
}
func (d DTGPUAPSConfig) SetEmitThreadControlFlow(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEmitThreadControlFlow:"), value)
}
func (d DTGPUAPSConfig) EslInstTracing() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("eslInstTracing"))
	return rv
}
func (d DTGPUAPSConfig) SetEslInstTracing(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEslInstTracing:"), value)
}
func (d DTGPUAPSConfig) GrcOptions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("grcOptions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTGPUAPSConfig) GrcTrigger() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("grcTrigger"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTGPUAPSConfig) NRingBuffers() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("nRingBuffers"))
	return rv
}
func (d DTGPUAPSConfig) SetNRingBuffers(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNRingBuffers:"), value)
}
func (d DTGPUAPSConfig) PulsePeriod() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("pulsePeriod"))
	return rv
}
func (d DTGPUAPSConfig) SetPulsePeriod(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPulsePeriod:"), value)
}
func (d DTGPUAPSConfig) RingBufferSizeInKB() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("ringBufferSizeInKB"))
	return rv
}
func (d DTGPUAPSConfig) SetRingBufferSizeInKB(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRingBufferSizeInKB:"), value)
}
func (d DTGPUAPSConfig) SubSamplingMinTraced() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("subSamplingMinTraced"))
	return rv
}
func (d DTGPUAPSConfig) SetSubSamplingMinTraced(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSubSamplingMinTraced:"), value)
}
func (d DTGPUAPSConfig) SubSamplingTargetThreshold() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("subSamplingTargetThreshold"))
	return rv
}
func (d DTGPUAPSConfig) SetSubSamplingTargetThreshold(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSubSamplingTargetThreshold:"), value)
}
func (d DTGPUAPSConfig) SystemTimePeriod() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("systemTimePeriod"))
	return rv
}
func (d DTGPUAPSConfig) SetSystemTimePeriod(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSystemTimePeriod:"), value)
}
func (d DTGPUAPSConfig) TileTracing() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("tileTracing"))
	return rv
}
func (d DTGPUAPSConfig) SetTileTracing(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTileTracing:"), value)
}
