// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [XRGPUAPSDataProcessor] class.
var (
	_XRGPUAPSDataProcessorClass     XRGPUAPSDataProcessorClass
	_XRGPUAPSDataProcessorClassOnce sync.Once
)

func getXRGPUAPSDataProcessorClass() XRGPUAPSDataProcessorClass {
	_XRGPUAPSDataProcessorClassOnce.Do(func() {
		_XRGPUAPSDataProcessorClass = XRGPUAPSDataProcessorClass{class: objc.GetClass("XRGPUAPSDataProcessor")}
	})
	return _XRGPUAPSDataProcessorClass
}

// GetXRGPUAPSDataProcessorClass returns the class object for XRGPUAPSDataProcessor.
func GetXRGPUAPSDataProcessorClass() XRGPUAPSDataProcessorClass {
	return getXRGPUAPSDataProcessorClass()
}

type XRGPUAPSDataProcessorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (xc XRGPUAPSDataProcessorClass) Class() objc.Class {
	return xc.class
}

// Alloc allocates memory for a new instance of the class.
func (xc XRGPUAPSDataProcessorClass) Alloc() XRGPUAPSDataProcessor {
	rv := objc.SendIfResponds[XRGPUAPSDataProcessor](objc.ID(xc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [XRGPUAPSDataProcessor.DeriveAPSCountersNumCoresCounterSet]
//   - [XRGPUAPSDataProcessor.CounterConfigForGRCCounterSet]
//   - [XRGPUAPSDataProcessor.LoadCounterGraphConfig]
//   - [XRGPUAPSDataProcessor.SetConfig]
//   - [XRGPUAPSDataProcessor._loadCSVShaderMap]
//   - [XRGPUAPSDataProcessor._loadJSONShaderMap]
//   - [XRGPUAPSDataProcessor._loadOSLogShaderMap]
//   - [XRGPUAPSDataProcessor._supportsDPBRMANCounter]
//   - [XRGPUAPSDataProcessor.AcceleratorID]
//   - [XRGPUAPSDataProcessor.AddBufferAtRDESourceIndexRdeBufferIndexBufferLength]
//   - [XRGPUAPSDataProcessor.AddBufferAtUSCIndexBuffer]
//   - [XRGPUAPSDataProcessor.AddBufferAtUSCIndexBufferLength]
//   - [XRGPUAPSDataProcessor.AddShaderMapDataVariant]
//   - [XRGPUAPSDataProcessor.AggregateAPSCounters]
//   - [XRGPUAPSDataProcessor.AggregateRDESourceBuffer]
//   - [XRGPUAPSDataProcessor.AggregateShaders]
//   - [XRGPUAPSDataProcessor.AgxpsGPU]
//   - [XRGPUAPSDataProcessor.AllShaders]
//   - [XRGPUAPSDataProcessor.ApsDerivedCounters]
//   - [XRGPUAPSDataProcessor.ApsRawCounterNames]
//   - [XRGPUAPSDataProcessor.Config]
//   - [XRGPUAPSDataProcessor.ConvertTimestampToTraceBeginMachAbsoluteBegin]
//   - [XRGPUAPSDataProcessor.CountPeriod]
//   - [XRGPUAPSDataProcessor.CounterTypeFromGroupNameCounterName]
//   - [XRGPUAPSDataProcessor.Delegate]
//   - [XRGPUAPSDataProcessor.SetDelegate]
//   - [XRGPUAPSDataProcessor.DeriveRDECountersCounterIndexesRawCounterIdsDerivedCounterIdsDeltaSecondsIndex]
//   - [XRGPUAPSDataProcessor.DeriveRDESourceBuffer]
//   - [XRGPUAPSDataProcessor.EnableUSCEnable]
//   - [XRGPUAPSDataProcessor.EncodeRawData]
//   - [XRGPUAPSDataProcessor.EnumerateShaders]
//   - [XRGPUAPSDataProcessor.FirstAPSTimestamp]
//   - [XRGPUAPSDataProcessor.FirstRDETimestamp]
//   - [XRGPUAPSDataProcessor.GetAPSDerivedCounterDataTimestampsSampleCountCounterIndexCount]
//   - [XRGPUAPSDataProcessor.GetAPSDerivedCounterDataAtUSCIndexBufferTimestampsSampleCountCounterIndexCount]
//   - [XRGPUAPSDataProcessor.GetAPSRawCounterDataTimestampsSampleCountCounterIndexCount]
//   - [XRGPUAPSDataProcessor.GetAPSRawCounterDataAtUSCIndexBufferTimestampsSampleCountCounterIndexCount]
//   - [XRGPUAPSDataProcessor.GetBufferAtRDESourceIndexRdeBufferIndexBufferLength]
//   - [XRGPUAPSDataProcessor.GetBufferAtUSCIndexBufferLength]
//   - [XRGPUAPSDataProcessor.GetKickTraceIdsGlobalTraceIdsCount]
//   - [XRGPUAPSDataProcessor.GetKickTraceIdsAtUSCIndexKickTraceIdsGlobalTraceIdsCount]
//   - [XRGPUAPSDataProcessor.GetProfileDataAtUSCIndex]
//   - [XRGPUAPSDataProcessor.GetRDEDerivedCounterAtSourceIndexBufferTimestampsSampleCountCounterIndexCount]
//   - [XRGPUAPSDataProcessor.GetRDEDerivedCounterAtSourceIndexRdeBufferIndexBufferTimestampsSampleCountCounterIndexCount]
//   - [XRGPUAPSDataProcessor.GetRDERawCounterAtSourceIndexBufferTimestampsSampleCountCounterIndexCount]
//   - [XRGPUAPSDataProcessor.GetRDERawCounterAtSourceIndexRdeBufferIndexBufferTimestampsSampleCountCounterIndexCount]
//   - [XRGPUAPSDataProcessor.GetShaderIdsKickTraceIdShaderIdsShaderPCsDataMastersCount]
//   - [XRGPUAPSDataProcessor.GetShaderIdsShaderIdsShaderPCsDataMastersCount]
//   - [XRGPUAPSDataProcessor.GetShaderIdsAtUSCIndexKickTraceIdShaderIdsShaderPCsDataMastersCount]
//   - [XRGPUAPSDataProcessor.GetShaderIntervalsKickTraceIdShaderIdIntervalsCount]
//   - [XRGPUAPSDataProcessor.GetShaderIntervalsShaderIdIntervalsCount]
//   - [XRGPUAPSDataProcessor.GetShaderIntervalsAtUSCIndexKickTraceIdShaderIdIntervalsCount]
//   - [XRGPUAPSDataProcessor.IsUSCEnabled]
//   - [XRGPUAPSDataProcessor.IsValidUSC]
//   - [XRGPUAPSDataProcessor.LastAPSTimestamp]
//   - [XRGPUAPSDataProcessor.LastRDETimestamp]
//   - [XRGPUAPSDataProcessor.LoadAPSCountersCounterSet]
//   - [XRGPUAPSDataProcessor.LoadCounters]
//   - [XRGPUAPSDataProcessor.LoadRDECounters]
//   - [XRGPUAPSDataProcessor.LoadShaders]
//   - [XRGPUAPSDataProcessor.LoadShadersUscIndex]
//   - [XRGPUAPSDataProcessor.NumAPSDerivedCounters]
//   - [XRGPUAPSDataProcessor.NumAPSRawCounters]
//   - [XRGPUAPSDataProcessor.NumRDEBuffersAtSourceIndex]
//   - [XRGPUAPSDataProcessor.NumRDESources]
//   - [XRGPUAPSDataProcessor.NumUSCs]
//   - [XRGPUAPSDataProcessor.NumValidUSCs]
//   - [XRGPUAPSDataProcessor.ParseData]
//   - [XRGPUAPSDataProcessor.ParseDataLengthUscIndex]
//   - [XRGPUAPSDataProcessor.PidFromKickTraceId]
//   - [XRGPUAPSDataProcessor.PulsePeriod]
//   - [XRGPUAPSDataProcessor.RdeDerivedCountersAtSourceIndex]
//   - [XRGPUAPSDataProcessor.RdeRawCounterNamesAtSourceIndex]
//   - [XRGPUAPSDataProcessor.SampleInterval]
//   - [XRGPUAPSDataProcessor.ShaderFromId]
//   - [XRGPUAPSDataProcessor.ShaderFromPCPidTimeUscIndex]
//   - [XRGPUAPSDataProcessor.TimestampRefToNsUscTimeIndexUscIndex]
//   - [XRGPUAPSDataProcessor.TimestampRefsToNsCountResultUscIndex]
//   - [XRGPUAPSDataProcessor.InitWithGPUGenerationVariantRevConfigOptions]
type XRGPUAPSDataProcessor struct {
	objectivec.Object
}

// XRGPUAPSDataProcessorFromID constructs a [XRGPUAPSDataProcessor] from an objc.ID.
func XRGPUAPSDataProcessorFromID(id objc.ID) XRGPUAPSDataProcessor {
	return XRGPUAPSDataProcessor{objectivec.Object{ID: id}}
}

// Ensure XRGPUAPSDataProcessor implements IXRGPUAPSDataProcessor.
var _ IXRGPUAPSDataProcessor = XRGPUAPSDataProcessor{}

// An interface definition for the [XRGPUAPSDataProcessor] class.
//
// # Methods
//
//   - [IXRGPUAPSDataProcessor.DeriveAPSCountersNumCoresCounterSet]
//   - [IXRGPUAPSDataProcessor.CounterConfigForGRCCounterSet]
//   - [IXRGPUAPSDataProcessor.LoadCounterGraphConfig]
//   - [IXRGPUAPSDataProcessor.SetConfig]
//   - [IXRGPUAPSDataProcessor._loadCSVShaderMap]
//   - [IXRGPUAPSDataProcessor._loadJSONShaderMap]
//   - [IXRGPUAPSDataProcessor._loadOSLogShaderMap]
//   - [IXRGPUAPSDataProcessor._supportsDPBRMANCounter]
//   - [IXRGPUAPSDataProcessor.AcceleratorID]
//   - [IXRGPUAPSDataProcessor.AddBufferAtRDESourceIndexRdeBufferIndexBufferLength]
//   - [IXRGPUAPSDataProcessor.AddBufferAtUSCIndexBuffer]
//   - [IXRGPUAPSDataProcessor.AddBufferAtUSCIndexBufferLength]
//   - [IXRGPUAPSDataProcessor.AddShaderMapDataVariant]
//   - [IXRGPUAPSDataProcessor.AggregateAPSCounters]
//   - [IXRGPUAPSDataProcessor.AggregateRDESourceBuffer]
//   - [IXRGPUAPSDataProcessor.AggregateShaders]
//   - [IXRGPUAPSDataProcessor.AgxpsGPU]
//   - [IXRGPUAPSDataProcessor.AllShaders]
//   - [IXRGPUAPSDataProcessor.ApsDerivedCounters]
//   - [IXRGPUAPSDataProcessor.ApsRawCounterNames]
//   - [IXRGPUAPSDataProcessor.Config]
//   - [IXRGPUAPSDataProcessor.ConvertTimestampToTraceBeginMachAbsoluteBegin]
//   - [IXRGPUAPSDataProcessor.CountPeriod]
//   - [IXRGPUAPSDataProcessor.CounterTypeFromGroupNameCounterName]
//   - [IXRGPUAPSDataProcessor.Delegate]
//   - [IXRGPUAPSDataProcessor.SetDelegate]
//   - [IXRGPUAPSDataProcessor.DeriveRDECountersCounterIndexesRawCounterIdsDerivedCounterIdsDeltaSecondsIndex]
//   - [IXRGPUAPSDataProcessor.DeriveRDESourceBuffer]
//   - [IXRGPUAPSDataProcessor.EnableUSCEnable]
//   - [IXRGPUAPSDataProcessor.EncodeRawData]
//   - [IXRGPUAPSDataProcessor.EnumerateShaders]
//   - [IXRGPUAPSDataProcessor.FirstAPSTimestamp]
//   - [IXRGPUAPSDataProcessor.FirstRDETimestamp]
//   - [IXRGPUAPSDataProcessor.GetAPSDerivedCounterDataTimestampsSampleCountCounterIndexCount]
//   - [IXRGPUAPSDataProcessor.GetAPSDerivedCounterDataAtUSCIndexBufferTimestampsSampleCountCounterIndexCount]
//   - [IXRGPUAPSDataProcessor.GetAPSRawCounterDataTimestampsSampleCountCounterIndexCount]
//   - [IXRGPUAPSDataProcessor.GetAPSRawCounterDataAtUSCIndexBufferTimestampsSampleCountCounterIndexCount]
//   - [IXRGPUAPSDataProcessor.GetBufferAtRDESourceIndexRdeBufferIndexBufferLength]
//   - [IXRGPUAPSDataProcessor.GetBufferAtUSCIndexBufferLength]
//   - [IXRGPUAPSDataProcessor.GetKickTraceIdsGlobalTraceIdsCount]
//   - [IXRGPUAPSDataProcessor.GetKickTraceIdsAtUSCIndexKickTraceIdsGlobalTraceIdsCount]
//   - [IXRGPUAPSDataProcessor.GetProfileDataAtUSCIndex]
//   - [IXRGPUAPSDataProcessor.GetRDEDerivedCounterAtSourceIndexBufferTimestampsSampleCountCounterIndexCount]
//   - [IXRGPUAPSDataProcessor.GetRDEDerivedCounterAtSourceIndexRdeBufferIndexBufferTimestampsSampleCountCounterIndexCount]
//   - [IXRGPUAPSDataProcessor.GetRDERawCounterAtSourceIndexBufferTimestampsSampleCountCounterIndexCount]
//   - [IXRGPUAPSDataProcessor.GetRDERawCounterAtSourceIndexRdeBufferIndexBufferTimestampsSampleCountCounterIndexCount]
//   - [IXRGPUAPSDataProcessor.GetShaderIdsKickTraceIdShaderIdsShaderPCsDataMastersCount]
//   - [IXRGPUAPSDataProcessor.GetShaderIdsShaderIdsShaderPCsDataMastersCount]
//   - [IXRGPUAPSDataProcessor.GetShaderIdsAtUSCIndexKickTraceIdShaderIdsShaderPCsDataMastersCount]
//   - [IXRGPUAPSDataProcessor.GetShaderIntervalsKickTraceIdShaderIdIntervalsCount]
//   - [IXRGPUAPSDataProcessor.GetShaderIntervalsShaderIdIntervalsCount]
//   - [IXRGPUAPSDataProcessor.GetShaderIntervalsAtUSCIndexKickTraceIdShaderIdIntervalsCount]
//   - [IXRGPUAPSDataProcessor.IsUSCEnabled]
//   - [IXRGPUAPSDataProcessor.IsValidUSC]
//   - [IXRGPUAPSDataProcessor.LastAPSTimestamp]
//   - [IXRGPUAPSDataProcessor.LastRDETimestamp]
//   - [IXRGPUAPSDataProcessor.LoadAPSCountersCounterSet]
//   - [IXRGPUAPSDataProcessor.LoadCounters]
//   - [IXRGPUAPSDataProcessor.LoadRDECounters]
//   - [IXRGPUAPSDataProcessor.LoadShaders]
//   - [IXRGPUAPSDataProcessor.LoadShadersUscIndex]
//   - [IXRGPUAPSDataProcessor.NumAPSDerivedCounters]
//   - [IXRGPUAPSDataProcessor.NumAPSRawCounters]
//   - [IXRGPUAPSDataProcessor.NumRDEBuffersAtSourceIndex]
//   - [IXRGPUAPSDataProcessor.NumRDESources]
//   - [IXRGPUAPSDataProcessor.NumUSCs]
//   - [IXRGPUAPSDataProcessor.NumValidUSCs]
//   - [IXRGPUAPSDataProcessor.ParseData]
//   - [IXRGPUAPSDataProcessor.ParseDataLengthUscIndex]
//   - [IXRGPUAPSDataProcessor.PidFromKickTraceId]
//   - [IXRGPUAPSDataProcessor.PulsePeriod]
//   - [IXRGPUAPSDataProcessor.RdeDerivedCountersAtSourceIndex]
//   - [IXRGPUAPSDataProcessor.RdeRawCounterNamesAtSourceIndex]
//   - [IXRGPUAPSDataProcessor.SampleInterval]
//   - [IXRGPUAPSDataProcessor.ShaderFromId]
//   - [IXRGPUAPSDataProcessor.ShaderFromPCPidTimeUscIndex]
//   - [IXRGPUAPSDataProcessor.TimestampRefToNsUscTimeIndexUscIndex]
//   - [IXRGPUAPSDataProcessor.TimestampRefsToNsCountResultUscIndex]
//   - [IXRGPUAPSDataProcessor.InitWithGPUGenerationVariantRevConfigOptions]
type IXRGPUAPSDataProcessor interface {
	objectivec.IObject

	// Topic: Methods

	DeriveAPSCountersNumCoresCounterSet(apsCounters unsafe.Pointer, numCores uint32, counterSet uint64) bool
	CounterConfigForGRCCounterSet(grc bool, counterSet uint64) objectivec.IObject
	LoadCounterGraphConfig() objectivec.IObject
	SetConfig(config foundation.INSDictionary)
	_loadCSVShaderMap(map_ objectivec.IObject)
	_loadJSONShaderMap(map_ objectivec.IObject)
	_loadOSLogShaderMap(map_ objectivec.IObject)
	_supportsDPBRMANCounter() bool
	AcceleratorID() uint64
	AddBufferAtRDESourceIndexRdeBufferIndexBufferLength(index uint32, index2 uint32, buffer string, length uint64)
	AddBufferAtUSCIndexBuffer(uSCIndex uint32, buffer objectivec.IObject)
	AddBufferAtUSCIndexBufferLength(uSCIndex uint32, buffer string, length uint64)
	AddShaderMapDataVariant(data objectivec.IObject, variant int32)
	AggregateAPSCounters(aPSCounters uint64) bool
	AggregateRDESourceBuffer(buffer unsafe.Pointer) bool
	AggregateShaders()
	AgxpsGPU() uint64
	AllShaders() foundation.INSArray
	ApsDerivedCounters() foundation.INSArray
	ApsRawCounterNames() foundation.INSArray
	Config() foundation.INSDictionary
	ConvertTimestampToTraceBeginMachAbsoluteBegin(begin uint64, begin2 uint64)
	CountPeriod() uint64
	CounterTypeFromGroupNameCounterName(name string, name2 string) uint32
	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	DeriveRDECountersCounterIndexesRawCounterIdsDerivedCounterIdsDeltaSecondsIndex(rDECounters unsafe.Pointer, indexes unsafe.Pointer, ids unsafe.Pointer, ids2 unsafe.Pointer, index uint64) bool
	DeriveRDESourceBuffer(buffer unsafe.Pointer) bool
	EnableUSCEnable(usc uint32, enable bool)
	EncodeRawData() objectivec.IObject
	EnumerateShaders(shaders VoidHandler)
	FirstAPSTimestamp() uint64
	FirstRDETimestamp() uint64
	GetAPSDerivedCounterDataTimestampsSampleCountCounterIndexCount(data **float64, timestamps **uint64, index uint32, count2 uint32) (uint64, bool)
	GetAPSDerivedCounterDataAtUSCIndexBufferTimestampsSampleCountCounterIndexCount(uSCIndex uint32, buffer **float64, timestamps **uint64, index uint32, count2 uint32) (uint64, bool)
	GetAPSRawCounterDataTimestampsSampleCountCounterIndexCount(data **uint64, timestamps **uint64, index uint32, count2 uint32) (uint64, bool)
	GetAPSRawCounterDataAtUSCIndexBufferTimestampsSampleCountCounterIndexCount(uSCIndex uint32, buffer **uint64, timestamps **uint64, index uint32, count2 uint32) (uint64, bool)
	GetBufferAtRDESourceIndexRdeBufferIndexBufferLength(index uint32, index2 uint32, buffer *int8) (uint64, bool)
	GetBufferAtUSCIndexBufferLength(uSCIndex uint32, buffer *int8) (uint64, bool)
	GetKickTraceIdsGlobalTraceIdsCount(ids **uint32, ids2 **uint32) (uint64, bool)
	GetKickTraceIdsAtUSCIndexKickTraceIdsGlobalTraceIdsCount(uSCIndex uint32, ids **uint32, ids2 **uint32) (uint64, bool)
	GetProfileDataAtUSCIndex(uSCIndex uint64) uint64
	GetRDEDerivedCounterAtSourceIndexBufferTimestampsSampleCountCounterIndexCount(index uint32, buffer **float64, timestamps **uint64, index2 uint32, count2 uint32) (uint64, bool)
	GetRDEDerivedCounterAtSourceIndexRdeBufferIndexBufferTimestampsSampleCountCounterIndexCount(index uint32, index2 uint32, buffer **float64, timestamps **uint64, index3 uint32, count2 uint32) (uint64, bool)
	GetRDERawCounterAtSourceIndexBufferTimestampsSampleCountCounterIndexCount(index uint32, buffer **uint64, timestamps **uint64, index2 uint32, count2 uint32) (uint64, bool)
	GetRDERawCounterAtSourceIndexRdeBufferIndexBufferTimestampsSampleCountCounterIndexCount(index uint32, index2 uint32, buffer **uint64, timestamps **uint64, index3 uint32, count2 uint32) (uint64, bool)
	GetShaderIdsKickTraceIdShaderIdsShaderPCsDataMastersCount(ids unsafe.Pointer, id uint32, ids2 **uint32, pCs **uint64, masters **uint32) (uint64, bool)
	GetShaderIdsShaderIdsShaderPCsDataMastersCount(ids uint32, ids2 **uint32, pCs **uint64, masters **uint32) (uint64, bool)
	GetShaderIdsAtUSCIndexKickTraceIdShaderIdsShaderPCsDataMastersCount(uSCIndex uint32, id uint32, ids **uint32, pCs **uint64, masters **uint32) (uint64, bool)
	GetShaderIntervalsKickTraceIdShaderIdIntervalsCount(intervals unsafe.Pointer, id uint32, id2 uint32, intervals2 *XRGPUIntervalRef) (uint64, bool)
	GetShaderIntervalsShaderIdIntervalsCount(intervals uint32, id uint32, intervals2 *XRGPUIntervalRef) (uint64, bool)
	GetShaderIntervalsAtUSCIndexKickTraceIdShaderIdIntervalsCount(uSCIndex uint32, id uint32, id2 uint32, intervals *XRGPUIntervalRef) (uint64, bool)
	IsUSCEnabled(uSCEnabled uint32) bool
	IsValidUSC(usc uint32) bool
	LastAPSTimestamp() uint64
	LastRDETimestamp() uint64
	LoadAPSCountersCounterSet(aPSCounters unsafe.Pointer, set uint64) bool
	LoadCounters(counters uint64) bool
	LoadRDECounters(rDECounters unsafe.Pointer) bool
	LoadShaders() bool
	LoadShadersUscIndex(shaders unsafe.Pointer, index uint32) bool
	NumAPSDerivedCounters() uint32
	NumAPSRawCounters() uint32
	NumRDEBuffersAtSourceIndex(index uint32) uint32
	NumRDESources() uint32
	NumUSCs() uint32
	NumValidUSCs() uint32
	ParseData() bool
	ParseDataLengthUscIndex(data string, length uint64, index uint32) bool
	PidFromKickTraceId(id uint32) int32
	PulsePeriod() uint64
	RdeDerivedCountersAtSourceIndex(index uint32) objectivec.IObject
	RdeRawCounterNamesAtSourceIndex(index uint32) objectivec.IObject
	SampleInterval() uint64
	ShaderFromId(id uint32) objectivec.IObject
	ShaderFromPCPidTimeUscIndex(pc uint64, pid int32, time uint64, index uint32) objectivec.IObject
	TimestampRefToNsUscTimeIndexUscIndex(ns uint64, index uint64, index2 uint32) uint64
	TimestampRefsToNsCountResultUscIndex(ns unsafe.Pointer, count uint64, result *uint64, index uint32)
	InitWithGPUGenerationVariantRevConfigOptions(gPUGeneration uint32, variant uint32, rev uint32, config foundation.INSDictionary, options uint32) XRGPUAPSDataProcessor
}

// Init initializes the instance.
func (x XRGPUAPSDataProcessor) Init() XRGPUAPSDataProcessor {
	rv := objc.SendIfResponds[XRGPUAPSDataProcessor](x.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (x XRGPUAPSDataProcessor) Autorelease() XRGPUAPSDataProcessor {
	rv := objc.SendIfResponds[XRGPUAPSDataProcessor](x.ID, objc.Sel("autorelease"))
	return rv
}

// NewXRGPUAPSDataProcessor creates a new XRGPUAPSDataProcessor instance.
func NewXRGPUAPSDataProcessor() XRGPUAPSDataProcessor {
	class := getXRGPUAPSDataProcessorClass()
	rv := objc.SendIfResponds[XRGPUAPSDataProcessor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewXRGPUAPSDataProcessorWithGPUGenerationVariantRevConfigOptions(gPUGeneration uint32, variant uint32, rev uint32, config foundation.INSDictionary, options uint32) XRGPUAPSDataProcessor {
	instance := getXRGPUAPSDataProcessorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGPUGeneration:variant:rev:config:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return XRGPUAPSDataProcessor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGPUGeneration:variant:rev:config:options:"), gPUGeneration, variant, rev, config, options)
	return XRGPUAPSDataProcessorFromID(rv)
}

func (x XRGPUAPSDataProcessor) DeriveAPSCountersNumCoresCounterSet(apsCounters unsafe.Pointer, numCores uint32, counterSet uint64) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("deriveAPSCounters:numCores:counterSet:"), apsCounters, numCores, counterSet)
	return rv
}
func (x XRGPUAPSDataProcessor) CounterConfigForGRCCounterSet(grc bool, counterSet uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("counterConfigForGRC:counterSet:"), grc, counterSet)
	return objectivec.Object{ID: rv}
}
func (x XRGPUAPSDataProcessor) LoadCounterGraphConfig() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("loadCounterGraphConfig"))
	return objectivec.Object{ID: rv}
}
func (x XRGPUAPSDataProcessor) SetConfig(config foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("setConfig:"), config)
}
func (x XRGPUAPSDataProcessor) _loadCSVShaderMap(map_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("_loadCSVShaderMap:"), map_)
}

// LoadCSVShaderMap is an exported wrapper for the private method _loadCSVShaderMap.
func (x XRGPUAPSDataProcessor) LoadCSVShaderMap(map_ objectivec.IObject) error {
	if !objc.RespondsToSelector(x.ID, objc.Sel("_loadCSVShaderMap:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loadCSVShaderMap:"}
		return err
	}
	x._loadCSVShaderMap(map_)
	return nil
}

// CanLoadCSVShaderMap reports whether the receiver responds to the private selector _loadCSVShaderMap:.
func (x XRGPUAPSDataProcessor) CanLoadCSVShaderMap() bool {
	return objc.RespondsToSelector(x.ID, objc.Sel("_loadCSVShaderMap:"))
}
func (x XRGPUAPSDataProcessor) _loadJSONShaderMap(map_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("_loadJSONShaderMap:"), map_)
}

// LoadJSONShaderMap is an exported wrapper for the private method _loadJSONShaderMap.
func (x XRGPUAPSDataProcessor) LoadJSONShaderMap(map_ objectivec.IObject) error {
	if !objc.RespondsToSelector(x.ID, objc.Sel("_loadJSONShaderMap:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loadJSONShaderMap:"}
		return err
	}
	x._loadJSONShaderMap(map_)
	return nil
}

// CanLoadJSONShaderMap reports whether the receiver responds to the private selector _loadJSONShaderMap:.
func (x XRGPUAPSDataProcessor) CanLoadJSONShaderMap() bool {
	return objc.RespondsToSelector(x.ID, objc.Sel("_loadJSONShaderMap:"))
}
func (x XRGPUAPSDataProcessor) _loadOSLogShaderMap(map_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("_loadOSLogShaderMap:"), map_)
}

// LoadOSLogShaderMap is an exported wrapper for the private method _loadOSLogShaderMap.
func (x XRGPUAPSDataProcessor) LoadOSLogShaderMap(map_ objectivec.IObject) error {
	if !objc.RespondsToSelector(x.ID, objc.Sel("_loadOSLogShaderMap:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loadOSLogShaderMap:"}
		return err
	}
	x._loadOSLogShaderMap(map_)
	return nil
}

// CanLoadOSLogShaderMap reports whether the receiver responds to the private selector _loadOSLogShaderMap:.
func (x XRGPUAPSDataProcessor) CanLoadOSLogShaderMap() bool {
	return objc.RespondsToSelector(x.ID, objc.Sel("_loadOSLogShaderMap:"))
}
func (x XRGPUAPSDataProcessor) _supportsDPBRMANCounter() bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("_supportsDPBRMANCounter"))
	return rv
}

// SupportsDPBRMANCounter is an exported wrapper for the private method _supportsDPBRMANCounter.
func (x XRGPUAPSDataProcessor) SupportsDPBRMANCounter() (bool, error) {
	if !objc.RespondsToSelector(x.ID, objc.Sel("_supportsDPBRMANCounter")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_supportsDPBRMANCounter"}
		return false, err
	}
	return x._supportsDPBRMANCounter(), nil
}

// CanSupportsDPBRMANCounter reports whether the receiver responds to the private selector _supportsDPBRMANCounter.
func (x XRGPUAPSDataProcessor) CanSupportsDPBRMANCounter() bool {
	return objc.RespondsToSelector(x.ID, objc.Sel("_supportsDPBRMANCounter"))
}
func (x XRGPUAPSDataProcessor) AddBufferAtRDESourceIndexRdeBufferIndexBufferLength(index uint32, index2 uint32, buffer string, length uint64) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("addBufferAtRDESourceIndex:rdeBufferIndex:buffer:length:"), index, index2, unsafe.Pointer(unsafe.StringData(buffer+"\x00")), length)
}
func (x XRGPUAPSDataProcessor) AddBufferAtUSCIndexBuffer(uSCIndex uint32, buffer objectivec.IObject) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("addBufferAtUSCIndex:buffer:"), uSCIndex, buffer)
}
func (x XRGPUAPSDataProcessor) AddBufferAtUSCIndexBufferLength(uSCIndex uint32, buffer string, length uint64) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("addBufferAtUSCIndex:buffer:length:"), uSCIndex, unsafe.Pointer(unsafe.StringData(buffer+"\x00")), length)
}
func (x XRGPUAPSDataProcessor) AddShaderMapDataVariant(data objectivec.IObject, variant int32) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("addShaderMapData:variant:"), data, variant)
}
func (x XRGPUAPSDataProcessor) AggregateAPSCounters(aPSCounters uint64) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("aggregateAPSCounters:"), aPSCounters)
	return rv
}
func (x XRGPUAPSDataProcessor) AggregateRDESourceBuffer(buffer unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("aggregateRDESourceBuffer:"), buffer)
	return rv
}
func (x XRGPUAPSDataProcessor) AggregateShaders() {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("aggregateShaders"))
}
func (x XRGPUAPSDataProcessor) ConvertTimestampToTraceBeginMachAbsoluteBegin(begin uint64, begin2 uint64) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("convertTimestampToTraceBegin:machAbsoluteBegin:"), begin, begin2)
}
func (x XRGPUAPSDataProcessor) CounterTypeFromGroupNameCounterName(name string, name2 string) uint32 {
	rv := objc.SendIfResponds[uint32](x.ID, objc.Sel("counterTypeFromGroupName:counterName:"), unsafe.Pointer(unsafe.StringData(name+"\x00")), unsafe.Pointer(unsafe.StringData(name2+"\x00")))
	return rv
}
func (x XRGPUAPSDataProcessor) DeriveRDECountersCounterIndexesRawCounterIdsDerivedCounterIdsDeltaSecondsIndex(rDECounters unsafe.Pointer, indexes unsafe.Pointer, ids unsafe.Pointer, ids2 unsafe.Pointer, index uint64) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("deriveRDECounters:counterIndexes:rawCounterIds:derivedCounterIds:deltaSecondsIndex:"), rDECounters, indexes, ids, ids2, index)
	return rv
}
func (x XRGPUAPSDataProcessor) DeriveRDESourceBuffer(buffer unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("deriveRDESourceBuffer:"), buffer)
	return rv
}
func (x XRGPUAPSDataProcessor) EnableUSCEnable(usc uint32, enable bool) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("enableUSC:enable:"), usc, enable)
}
func (x XRGPUAPSDataProcessor) EncodeRawData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("encodeRawData"))
	return objectivec.Object{ID: rv}
}
func (x XRGPUAPSDataProcessor) EnumerateShaders(shaders VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(shaders)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("enumerateShaders:"), _block0)
}
func (x XRGPUAPSDataProcessor) GetAPSDerivedCounterDataTimestampsSampleCountCounterIndexCount(data **float64, timestamps **uint64, index uint32, count2 uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getAPSDerivedCounterData:timestamps:sampleCount:counterIndex:count:"), data, timestamps, unsafe.Pointer(&count), index, count2)
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetAPSDerivedCounterDataAtUSCIndexBufferTimestampsSampleCountCounterIndexCount(uSCIndex uint32, buffer **float64, timestamps **uint64, index uint32, count2 uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getAPSDerivedCounterDataAtUSCIndex:buffer:timestamps:sampleCount:counterIndex:count:"), uSCIndex, buffer, timestamps, unsafe.Pointer(&count), index, count2)
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetAPSRawCounterDataTimestampsSampleCountCounterIndexCount(data **uint64, timestamps **uint64, index uint32, count2 uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getAPSRawCounterData:timestamps:sampleCount:counterIndex:count:"), data, timestamps, unsafe.Pointer(&count), index, count2)
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetAPSRawCounterDataAtUSCIndexBufferTimestampsSampleCountCounterIndexCount(uSCIndex uint32, buffer **uint64, timestamps **uint64, index uint32, count2 uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getAPSRawCounterDataAtUSCIndex:buffer:timestamps:sampleCount:counterIndex:count:"), uSCIndex, buffer, timestamps, unsafe.Pointer(&count), index, count2)
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetBufferAtRDESourceIndexRdeBufferIndexBufferLength(index uint32, index2 uint32, buffer *int8) (uint64, bool) {
	var length uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getBufferAtRDESourceIndex:rdeBufferIndex:buffer:length:"), index, index2, buffer, unsafe.Pointer(&length))
	return length, rv
}
func (x XRGPUAPSDataProcessor) GetBufferAtUSCIndexBufferLength(uSCIndex uint32, buffer *int8) (uint64, bool) {
	var length uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getBufferAtUSCIndex:buffer:length:"), uSCIndex, buffer, unsafe.Pointer(&length))
	return length, rv
}
func (x XRGPUAPSDataProcessor) GetKickTraceIdsGlobalTraceIdsCount(ids **uint32, ids2 **uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getKickTraceIds:globalTraceIds:count:"), ids, ids2, unsafe.Pointer(&count))
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetKickTraceIdsAtUSCIndexKickTraceIdsGlobalTraceIdsCount(uSCIndex uint32, ids **uint32, ids2 **uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getKickTraceIdsAtUSCIndex:kickTraceIds:globalTraceIds:count:"), uSCIndex, ids, ids2, unsafe.Pointer(&count))
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetProfileDataAtUSCIndex(uSCIndex uint64) uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("getProfileDataAtUSCIndex:"), uSCIndex)
	return rv
}
func (x XRGPUAPSDataProcessor) GetRDEDerivedCounterAtSourceIndexBufferTimestampsSampleCountCounterIndexCount(index uint32, buffer **float64, timestamps **uint64, index2 uint32, count2 uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getRDEDerivedCounterAtSourceIndex:buffer:timestamps:sampleCount:counterIndex:count:"), index, buffer, timestamps, unsafe.Pointer(&count), index2, count2)
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetRDEDerivedCounterAtSourceIndexRdeBufferIndexBufferTimestampsSampleCountCounterIndexCount(index uint32, index2 uint32, buffer **float64, timestamps **uint64, index3 uint32, count2 uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getRDEDerivedCounterAtSourceIndex:rdeBufferIndex:buffer:timestamps:sampleCount:counterIndex:count:"), index, index2, buffer, timestamps, unsafe.Pointer(&count), index3, count2)
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetRDERawCounterAtSourceIndexBufferTimestampsSampleCountCounterIndexCount(index uint32, buffer **uint64, timestamps **uint64, index2 uint32, count2 uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getRDERawCounterAtSourceIndex:buffer:timestamps:sampleCount:counterIndex:count:"), index, buffer, timestamps, unsafe.Pointer(&count), index2, count2)
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetRDERawCounterAtSourceIndexRdeBufferIndexBufferTimestampsSampleCountCounterIndexCount(index uint32, index2 uint32, buffer **uint64, timestamps **uint64, index3 uint32, count2 uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getRDERawCounterAtSourceIndex:rdeBufferIndex:buffer:timestamps:sampleCount:counterIndex:count:"), index, index2, buffer, timestamps, unsafe.Pointer(&count), index3, count2)
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetShaderIdsKickTraceIdShaderIdsShaderPCsDataMastersCount(ids unsafe.Pointer, id uint32, ids2 **uint32, pCs **uint64, masters **uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getShaderIds:kickTraceId:shaderIds:shaderPCs:dataMasters:count:"), ids, id, ids2, pCs, masters, unsafe.Pointer(&count))
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetShaderIdsShaderIdsShaderPCsDataMastersCount(ids uint32, ids2 **uint32, pCs **uint64, masters **uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getShaderIds:shaderIds:shaderPCs:dataMasters:count:"), ids, ids2, pCs, masters, unsafe.Pointer(&count))
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetShaderIdsAtUSCIndexKickTraceIdShaderIdsShaderPCsDataMastersCount(uSCIndex uint32, id uint32, ids **uint32, pCs **uint64, masters **uint32) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getShaderIdsAtUSCIndex:kickTraceId:shaderIds:shaderPCs:dataMasters:count:"), uSCIndex, id, ids, pCs, masters, unsafe.Pointer(&count))
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetShaderIntervalsKickTraceIdShaderIdIntervalsCount(intervals unsafe.Pointer, id uint32, id2 uint32, intervals2 *XRGPUIntervalRef) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getShaderIntervals:kickTraceId:shaderId:intervals:count:"), intervals, id, id2, intervals2, unsafe.Pointer(&count))
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetShaderIntervalsShaderIdIntervalsCount(intervals uint32, id uint32, intervals2 *XRGPUIntervalRef) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getShaderIntervals:shaderId:intervals:count:"), intervals, id, intervals2, unsafe.Pointer(&count))
	return count, rv
}
func (x XRGPUAPSDataProcessor) GetShaderIntervalsAtUSCIndexKickTraceIdShaderIdIntervalsCount(uSCIndex uint32, id uint32, id2 uint32, intervals *XRGPUIntervalRef) (uint64, bool) {
	var count uint64
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("getShaderIntervalsAtUSCIndex:kickTraceId:shaderId:intervals:count:"), uSCIndex, id, id2, intervals, unsafe.Pointer(&count))
	return count, rv
}
func (x XRGPUAPSDataProcessor) IsUSCEnabled(uSCEnabled uint32) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("isUSCEnabled:"), uSCEnabled)
	return rv
}
func (x XRGPUAPSDataProcessor) IsValidUSC(usc uint32) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("isValidUSC:"), usc)
	return rv
}
func (x XRGPUAPSDataProcessor) LoadAPSCountersCounterSet(aPSCounters unsafe.Pointer, set uint64) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("loadAPSCounters:counterSet:"), aPSCounters, set)
	return rv
}
func (x XRGPUAPSDataProcessor) LoadCounters(counters uint64) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("loadCounters:"), counters)
	return rv
}
func (x XRGPUAPSDataProcessor) LoadRDECounters(rDECounters unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("loadRDECounters:"), rDECounters)
	return rv
}
func (x XRGPUAPSDataProcessor) LoadShaders() bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("loadShaders"))
	return rv
}
func (x XRGPUAPSDataProcessor) LoadShadersUscIndex(shaders unsafe.Pointer, index uint32) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("loadShaders:uscIndex:"), shaders, index)
	return rv
}
func (x XRGPUAPSDataProcessor) NumRDEBuffersAtSourceIndex(index uint32) uint32 {
	rv := objc.SendIfResponds[uint32](x.ID, objc.Sel("numRDEBuffersAtSourceIndex:"), index)
	return rv
}
func (x XRGPUAPSDataProcessor) ParseData() bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("parseData"))
	return rv
}
func (x XRGPUAPSDataProcessor) ParseDataLengthUscIndex(data string, length uint64, index uint32) bool {
	rv := objc.SendIfResponds[bool](x.ID, objc.Sel("parseData:length:uscIndex:"), unsafe.Pointer(unsafe.StringData(data+"\x00")), length, index)
	return rv
}
func (x XRGPUAPSDataProcessor) PidFromKickTraceId(id uint32) int32 {
	rv := objc.SendIfResponds[int32](x.ID, objc.Sel("pidFromKickTraceId:"), id)
	return rv
}
func (x XRGPUAPSDataProcessor) RdeDerivedCountersAtSourceIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("rdeDerivedCountersAtSourceIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (x XRGPUAPSDataProcessor) RdeRawCounterNamesAtSourceIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("rdeRawCounterNamesAtSourceIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (x XRGPUAPSDataProcessor) ShaderFromId(id uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("shaderFromId:"), id)
	return objectivec.Object{ID: rv}
}
func (x XRGPUAPSDataProcessor) ShaderFromPCPidTimeUscIndex(pc uint64, pid int32, time uint64, index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("shaderFromPC:pid:time:uscIndex:"), pc, pid, time, index)
	return objectivec.Object{ID: rv}
}
func (x XRGPUAPSDataProcessor) TimestampRefToNsUscTimeIndexUscIndex(ns uint64, index uint64, index2 uint32) uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("timestampRefToNs:uscTimeIndex:uscIndex:"), ns, index, index2)
	return rv
}
func (x XRGPUAPSDataProcessor) TimestampRefsToNsCountResultUscIndex(ns unsafe.Pointer, count uint64, result *uint64, index uint32) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("timestampRefsToNs:count:result:uscIndex:"), objc.CArray(ns), count, unsafe.Pointer(result), index)
}
func (x XRGPUAPSDataProcessor) InitWithGPUGenerationVariantRevConfigOptions(gPUGeneration uint32, variant uint32, rev uint32, config foundation.INSDictionary, options uint32) XRGPUAPSDataProcessor {
	rv := objc.SendIfResponds[XRGPUAPSDataProcessor](x.ID, objc.Sel("initWithGPUGeneration:variant:rev:config:options:"), gPUGeneration, variant, rev, config, options)
	return rv
}

func (_XRGPUAPSDataProcessorClass XRGPUAPSDataProcessorClass) ProcessorFromConfigOptions(config foundation.INSDictionary, options uint32) XRGPUAPSDataProcessor {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_XRGPUAPSDataProcessorClass.class), objc.Sel("processorFromConfig:options:"), config, options)
	return XRGPUAPSDataProcessorFromID(rv)
}
func (_XRGPUAPSDataProcessorClass XRGPUAPSDataProcessorClass) ProcessorFromDataContainerOptions(container objectivec.IObject, options uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_XRGPUAPSDataProcessorClass.class), objc.Sel("processorFromDataContainer:options:"), container, options)
	return objectivec.Object{ID: rv}
}

func (x XRGPUAPSDataProcessor) AcceleratorID() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("acceleratorID"))
	return rv
}
func (x XRGPUAPSDataProcessor) Config() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("config"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (x XRGPUAPSDataProcessor) AgxpsGPU() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("agxpsGPU"))
	return rv
}
func (x XRGPUAPSDataProcessor) AllShaders() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("allShaders"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (x XRGPUAPSDataProcessor) ApsDerivedCounters() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("apsDerivedCounters"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (x XRGPUAPSDataProcessor) ApsRawCounterNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](x.ID, objc.Sel("apsRawCounterNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (x XRGPUAPSDataProcessor) CountPeriod() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("countPeriod"))
	return rv
}
func (x XRGPUAPSDataProcessor) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](x.ID, objc.Sel("delegate"))
	return rv
}
func (x XRGPUAPSDataProcessor) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](x.ID, objc.Sel("setDelegate:"), value)
}
func (x XRGPUAPSDataProcessor) FirstAPSTimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("firstAPSTimestamp"))
	return rv
}
func (x XRGPUAPSDataProcessor) FirstRDETimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("firstRDETimestamp"))
	return rv
}
func (x XRGPUAPSDataProcessor) LastAPSTimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("lastAPSTimestamp"))
	return rv
}
func (x XRGPUAPSDataProcessor) LastRDETimestamp() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("lastRDETimestamp"))
	return rv
}
func (x XRGPUAPSDataProcessor) NumAPSDerivedCounters() uint32 {
	rv := objc.SendIfResponds[uint32](x.ID, objc.Sel("numAPSDerivedCounters"))
	return rv
}
func (x XRGPUAPSDataProcessor) NumAPSRawCounters() uint32 {
	rv := objc.SendIfResponds[uint32](x.ID, objc.Sel("numAPSRawCounters"))
	return rv
}
func (x XRGPUAPSDataProcessor) NumRDESources() uint32 {
	rv := objc.SendIfResponds[uint32](x.ID, objc.Sel("numRDESources"))
	return rv
}
func (x XRGPUAPSDataProcessor) NumUSCs() uint32 {
	rv := objc.SendIfResponds[uint32](x.ID, objc.Sel("numUSCs"))
	return rv
}
func (x XRGPUAPSDataProcessor) NumValidUSCs() uint32 {
	rv := objc.SendIfResponds[uint32](x.ID, objc.Sel("numValidUSCs"))
	return rv
}
func (x XRGPUAPSDataProcessor) PulsePeriod() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("pulsePeriod"))
	return rv
}
func (x XRGPUAPSDataProcessor) SampleInterval() uint64 {
	rv := objc.SendIfResponds[uint64](x.ID, objc.Sel("sampleInterval"))
	return rv
}

// EnumerateShadersSync is a synchronous wrapper around [XRGPUAPSDataProcessor.EnumerateShaders].
// It blocks until the completion handler fires or the context is cancelled.
func (x XRGPUAPSDataProcessor) EnumerateShadersSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	x.EnumerateShaders(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
