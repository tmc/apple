// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYMTLShaderProfiler] class.
var (
	_DYMTLShaderProfilerClass     DYMTLShaderProfilerClass
	_DYMTLShaderProfilerClassOnce sync.Once
)

func getDYMTLShaderProfilerClass() DYMTLShaderProfilerClass {
	_DYMTLShaderProfilerClassOnce.Do(func() {
		_DYMTLShaderProfilerClass = DYMTLShaderProfilerClass{class: objc.GetClass("DYMTLShaderProfiler")}
	})
	return _DYMTLShaderProfilerClass
}

// GetDYMTLShaderProfilerClass returns the class object for DYMTLShaderProfiler.
func GetDYMTLShaderProfilerClass() DYMTLShaderProfilerClass {
	return getDYMTLShaderProfilerClass()
}

type DYMTLShaderProfilerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYMTLShaderProfilerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYMTLShaderProfilerClass) Alloc() DYMTLShaderProfiler {
	rv := objc.SendIfResponds[DYMTLShaderProfiler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYMTLShaderProfiler._addBlitTimesToEffectiveKickTimes]
//   - [DYMTLShaderProfiler._addDerivedCounterDataToTimelineInfoUsingShaderProfilerResultForWorkloadInfo]
//   - [DYMTLShaderProfiler._analyzeShaderBinarySamplesForResultForShaderKeyToSourcePath]
//   - [DYMTLShaderProfiler._calculatePerDrawCosts]
//   - [DYMTLShaderProfiler._calculatePerSampleActiveShadersWithShaderProfilerResultForWorkloadInfo]
//   - [DYMTLShaderProfiler._calculatePerSampleAggregatedActiveShadersWithShaderProfilerResultForWorkloadInfo]
//   - [DYMTLShaderProfiler._collectBatchFilteredDataForShaderProfilerResultOverrideGT]
//   - [DYMTLShaderProfiler._constructPayload]
//   - [DYMTLShaderProfiler._createPerCounterCommandDataWithPerCommandData]
//   - [DYMTLShaderProfiler._dumpTraceProfileDataForResult]
//   - [DYMTLShaderProfiler._effectiveBatchDrawKickTimesForShaderProfilerResult]
//   - [DYMTLShaderProfiler._gatherStaticInformation]
//   - [DYMTLShaderProfiler._generateSamplesForResultWithProgramAddressLUTWithBatchIndexMinAndBatchIndexMaxAndMinIndexWithProgramAddressListWithUSCSampleListWithUSCSampleNumWithBatchIDToEncoderIndexAndEncoderIndexToBatchIdMap]
//   - [DYMTLShaderProfiler._getLegacyProgramType]
//   - [DYMTLShaderProfiler._preProcessStreamingUSCSampleDataResult]
//   - [DYMTLShaderProfiler._preProcessStreamingUSCSampleDataResultWithAddressDataSampleDataFrameIndexRingBufferIdxTargetIndex]
//   - [DYMTLShaderProfiler._preProcessStreamingUSCSampleDataResultWithAddressMappingsSampleDataFrameIndexRingBufferIdxTargetIndex]
//   - [DYMTLShaderProfiler._preProcessUSCSampleDataResultTargetIndex]
//   - [DYMTLShaderProfiler._preparePrioritizedPerEncoderDrawListFromShaderProfilerResultAndGetMaxDrawsPerEncoderAndGetEncoderBatchIndexToDrawIndexMapAndGetDrawCallIndexToEncoderBatchIndexMap]
//   - [DYMTLShaderProfiler._processDerivedEncoderCounterDataForDerivedEncoderData]
//   - [DYMTLShaderProfiler._processEncoderTimeDataWithKickTimeDataForPayloadWithGPUTime]
//   - [DYMTLShaderProfiler._processFrameTimeDataForProcessedFrameTimeData]
//   - [DYMTLShaderProfiler._processHarvestedBinaryDataForStreamedData]
//   - [DYMTLShaderProfiler._queryDerivedCounterDataWithDelegateWithShaderInfoResultForPayloadWithShaderProfilerResult]
//   - [DYMTLShaderProfiler._queryStreamingAPSDataForDelegateForFutureForGPUTimelineFuture]
//   - [DYMTLShaderProfiler._queryStreamingOverridenAPSDataForDelegateForFutureForGPUTimelineFuture]
//   - [DYMTLShaderProfiler._queryStreamingProfilerDataForDelegateForFutureForGPUTimelineFuture]
//   - [DYMTLShaderProfiler._queryStreamingProfilerDataGTForDelegateForFutureForGPUTimelineFuture]
//   - [DYMTLShaderProfiler._queryStreamingProfilerDataOverrideForDelegateForFutureForGPUTimelineFuture]
//   - [DYMTLShaderProfiler._queryStreamingProfilerDataOverrideGTForDelegateForFutureForGPUTimelineFuture]
//   - [DYMTLShaderProfiler._saveAddressListSizeFilename]
//   - [DYMTLShaderProfiler._saveAddressMappingsFilename]
//   - [DYMTLShaderProfiler._saveSampleDataFromGPURawCountersSizeFilenameWithTimeStamps]
//   - [DYMTLShaderProfiler._setupFragmentEncoderCountersPerDrawCall]
//   - [DYMTLShaderProfiler._setupLimiterInfoPerDrawCallForPayload]
//   - [DYMTLShaderProfiler._shouldUseProgramAddressMappings]
//   - [DYMTLShaderProfiler._showDrawCallDataforResult]
//   - [DYMTLShaderProfiler._updateDrawCallTimingCountersForShaderProfilerResultWithDrawCallDataWithBottleNeckAnalysisDrawCallsDataWithCounterIndices]
//   - [DYMTLShaderProfiler._updateShaderTimelineInfoWithShaderTimelineDataExForGPUTimelineInfoWithEncoderGlobalTraceIdToStateMirrorIdMappingForRingBuffer]
//   - [DYMTLShaderProfiler._visitAllShaderInfosInResultUsingBlock]
//   - [DYMTLShaderProfiler.CollectBatchFilteredDataForShaderProfilerResult]
//   - [DYMTLShaderProfiler.CollectBatchFilteredDataForShaderProfilerResultGT]
//   - [DYMTLShaderProfiler.ComputeFromFrameInfoResultForFuture]
//   - [DYMTLShaderProfiler.ComputeFromShaderInfoResultForPayloadForFuture]
//   - [DYMTLShaderProfiler.EnumerateFragmentShadersForResultAndShaderInfoDictionaryUsingBlock]
//   - [DYMTLShaderProfiler.HandleCaptureSessionTearDown]
//   - [DYMTLShaderProfiler.InitializeShaderAnalyzer]
//   - [DYMTLShaderProfiler.MergeLegacyAndNewShadersInShaderInfoDictionary]
//   - [DYMTLShaderProfiler.ProfileFrameAtConsistentState]
//   - [DYMTLShaderProfiler.ProfileShaderAfterGPUTimelineGatherAtConsistentStateWithOverlappingEnabled]
//   - [DYMTLShaderProfiler.InitWithDelegate]
type DYMTLShaderProfiler struct {
	objectivec.Object
}

// DYMTLShaderProfilerFromID constructs a [DYMTLShaderProfiler] from an objc.ID.
func DYMTLShaderProfilerFromID(id objc.ID) DYMTLShaderProfiler {
	return DYMTLShaderProfiler{objectivec.Object{ID: id}}
}

// NOTE: DYMTLShaderProfiler embeds objectivec.Object because the parent type is
// unavailable, but IDYMTLShaderProfiler embeds IDYShaderProfiler, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DYMTLShaderProfiler] class.
//
// # Methods
//
//   - [IDYMTLShaderProfiler._addBlitTimesToEffectiveKickTimes]
//   - [IDYMTLShaderProfiler._addDerivedCounterDataToTimelineInfoUsingShaderProfilerResultForWorkloadInfo]
//   - [IDYMTLShaderProfiler._analyzeShaderBinarySamplesForResultForShaderKeyToSourcePath]
//   - [IDYMTLShaderProfiler._calculatePerDrawCosts]
//   - [IDYMTLShaderProfiler._calculatePerSampleActiveShadersWithShaderProfilerResultForWorkloadInfo]
//   - [IDYMTLShaderProfiler._calculatePerSampleAggregatedActiveShadersWithShaderProfilerResultForWorkloadInfo]
//   - [IDYMTLShaderProfiler._collectBatchFilteredDataForShaderProfilerResultOverrideGT]
//   - [IDYMTLShaderProfiler._constructPayload]
//   - [IDYMTLShaderProfiler._createPerCounterCommandDataWithPerCommandData]
//   - [IDYMTLShaderProfiler._dumpTraceProfileDataForResult]
//   - [IDYMTLShaderProfiler._effectiveBatchDrawKickTimesForShaderProfilerResult]
//   - [IDYMTLShaderProfiler._gatherStaticInformation]
//   - [IDYMTLShaderProfiler._generateSamplesForResultWithProgramAddressLUTWithBatchIndexMinAndBatchIndexMaxAndMinIndexWithProgramAddressListWithUSCSampleListWithUSCSampleNumWithBatchIDToEncoderIndexAndEncoderIndexToBatchIdMap]
//   - [IDYMTLShaderProfiler._getLegacyProgramType]
//   - [IDYMTLShaderProfiler._preProcessStreamingUSCSampleDataResult]
//   - [IDYMTLShaderProfiler._preProcessStreamingUSCSampleDataResultWithAddressDataSampleDataFrameIndexRingBufferIdxTargetIndex]
//   - [IDYMTLShaderProfiler._preProcessStreamingUSCSampleDataResultWithAddressMappingsSampleDataFrameIndexRingBufferIdxTargetIndex]
//   - [IDYMTLShaderProfiler._preProcessUSCSampleDataResultTargetIndex]
//   - [IDYMTLShaderProfiler._preparePrioritizedPerEncoderDrawListFromShaderProfilerResultAndGetMaxDrawsPerEncoderAndGetEncoderBatchIndexToDrawIndexMapAndGetDrawCallIndexToEncoderBatchIndexMap]
//   - [IDYMTLShaderProfiler._processDerivedEncoderCounterDataForDerivedEncoderData]
//   - [IDYMTLShaderProfiler._processEncoderTimeDataWithKickTimeDataForPayloadWithGPUTime]
//   - [IDYMTLShaderProfiler._processFrameTimeDataForProcessedFrameTimeData]
//   - [IDYMTLShaderProfiler._processHarvestedBinaryDataForStreamedData]
//   - [IDYMTLShaderProfiler._queryDerivedCounterDataWithDelegateWithShaderInfoResultForPayloadWithShaderProfilerResult]
//   - [IDYMTLShaderProfiler._queryStreamingAPSDataForDelegateForFutureForGPUTimelineFuture]
//   - [IDYMTLShaderProfiler._queryStreamingOverridenAPSDataForDelegateForFutureForGPUTimelineFuture]
//   - [IDYMTLShaderProfiler._queryStreamingProfilerDataForDelegateForFutureForGPUTimelineFuture]
//   - [IDYMTLShaderProfiler._queryStreamingProfilerDataGTForDelegateForFutureForGPUTimelineFuture]
//   - [IDYMTLShaderProfiler._queryStreamingProfilerDataOverrideForDelegateForFutureForGPUTimelineFuture]
//   - [IDYMTLShaderProfiler._queryStreamingProfilerDataOverrideGTForDelegateForFutureForGPUTimelineFuture]
//   - [IDYMTLShaderProfiler._saveAddressListSizeFilename]
//   - [IDYMTLShaderProfiler._saveAddressMappingsFilename]
//   - [IDYMTLShaderProfiler._saveSampleDataFromGPURawCountersSizeFilenameWithTimeStamps]
//   - [IDYMTLShaderProfiler._setupFragmentEncoderCountersPerDrawCall]
//   - [IDYMTLShaderProfiler._setupLimiterInfoPerDrawCallForPayload]
//   - [IDYMTLShaderProfiler._shouldUseProgramAddressMappings]
//   - [IDYMTLShaderProfiler._showDrawCallDataforResult]
//   - [IDYMTLShaderProfiler._updateDrawCallTimingCountersForShaderProfilerResultWithDrawCallDataWithBottleNeckAnalysisDrawCallsDataWithCounterIndices]
//   - [IDYMTLShaderProfiler._updateShaderTimelineInfoWithShaderTimelineDataExForGPUTimelineInfoWithEncoderGlobalTraceIdToStateMirrorIdMappingForRingBuffer]
//   - [IDYMTLShaderProfiler._visitAllShaderInfosInResultUsingBlock]
//   - [IDYMTLShaderProfiler.CollectBatchFilteredDataForShaderProfilerResult]
//   - [IDYMTLShaderProfiler.CollectBatchFilteredDataForShaderProfilerResultGT]
//   - [IDYMTLShaderProfiler.ComputeFromFrameInfoResultForFuture]
//   - [IDYMTLShaderProfiler.ComputeFromShaderInfoResultForPayloadForFuture]
//   - [IDYMTLShaderProfiler.EnumerateFragmentShadersForResultAndShaderInfoDictionaryUsingBlock]
//   - [IDYMTLShaderProfiler.HandleCaptureSessionTearDown]
//   - [IDYMTLShaderProfiler.InitializeShaderAnalyzer]
//   - [IDYMTLShaderProfiler.MergeLegacyAndNewShadersInShaderInfoDictionary]
//   - [IDYMTLShaderProfiler.ProfileFrameAtConsistentState]
//   - [IDYMTLShaderProfiler.ProfileShaderAfterGPUTimelineGatherAtConsistentStateWithOverlappingEnabled]
//   - [IDYMTLShaderProfiler.InitWithDelegate]
type IDYMTLShaderProfiler interface {
	IDYShaderProfiler

	// Topic: Methods

	_addBlitTimesToEffectiveKickTimes(times objectivec.IObject)
	_addDerivedCounterDataToTimelineInfoUsingShaderProfilerResultForWorkloadInfo(info objectivec.IObject, result objectivec.IObject, info2 objectivec.IObject)
	_analyzeShaderBinarySamplesForResultForShaderKeyToSourcePath(result objectivec.IObject, path objectivec.IObject)
	_calculatePerDrawCosts(costs objectivec.IObject)
	_calculatePerSampleActiveShadersWithShaderProfilerResultForWorkloadInfo(shaders objectivec.IObject, result objectivec.IObject, info objectivec.IObject)
	_calculatePerSampleAggregatedActiveShadersWithShaderProfilerResultForWorkloadInfo(shaders objectivec.IObject, result objectivec.IObject, info objectivec.IObject)
	_collectBatchFilteredDataForShaderProfilerResultOverrideGT(gt objectivec.IObject)
	_constructPayload() objectivec.IObject
	_createPerCounterCommandDataWithPerCommandData(data objectivec.IObject, data2 objectivec.IObject) objectivec.IObject
	_dumpTraceProfileDataForResult(result objectivec.IObject)
	_effectiveBatchDrawKickTimesForShaderProfilerResult(times objectivec.IObject, result objectivec.IObject) objectivec.IObject
	_gatherStaticInformation() objectivec.IObject
	_generateSamplesForResultWithProgramAddressLUTWithBatchIndexMinAndBatchIndexMaxAndMinIndexWithProgramAddressListWithUSCSampleListWithUSCSampleNumWithBatchIDToEncoderIndexAndEncoderIndexToBatchIdMap(result objectivec.IObject, lut unsafe.Pointer, min uint32, max uint32, index uint32, list *DYMTLShaderProfilerProgramAddress, list2 *DYMTLShaderProfilerUSCSample, num uint32, index2 unsafe.Pointer, map_ unsafe.Pointer)
	_getLegacyProgramType(type_ objectivec.IObject) uint32
	_preProcessStreamingUSCSampleDataResult(data objectivec.IObject, result objectivec.IObject)
	_preProcessStreamingUSCSampleDataResultWithAddressDataSampleDataFrameIndexRingBufferIdxTargetIndex(data objectivec.IObject, result objectivec.IObject, data2 objectivec.IObject, data3 objectivec.IObject, index uint32, idx uint32, index2 int32)
	_preProcessStreamingUSCSampleDataResultWithAddressMappingsSampleDataFrameIndexRingBufferIdxTargetIndex(data objectivec.IObject, result objectivec.IObject, mappings objectivec.IObject, data2 objectivec.IObject, index uint32, idx uint32, index2 int32)
	_preProcessUSCSampleDataResultTargetIndex(data objectivec.IObject, result objectivec.IObject, index int32)
	_preparePrioritizedPerEncoderDrawListFromShaderProfilerResultAndGetMaxDrawsPerEncoderAndGetEncoderBatchIndexToDrawIndexMapAndGetDrawCallIndexToEncoderBatchIndexMap(result objectivec.IObject, encoder *uint64, map_ unsafe.Pointer, map_2 unsafe.Pointer) objectivec.IObject
	_processDerivedEncoderCounterDataForDerivedEncoderData(data objectivec.IObject, data2 objectivec.IObject)
	_processEncoderTimeDataWithKickTimeDataForPayloadWithGPUTime(data objectivec.IObject, data2 objectivec.IObject, payload objectivec.IObject, gPUTime uint64) objectivec.IObject
	_processFrameTimeDataForProcessedFrameTimeData(data objectivec.IObject, data2 objectivec.IObject)
	_processHarvestedBinaryDataForStreamedData(data objectivec.IObject, data2 objectivec.IObject) objectivec.IObject
	_queryDerivedCounterDataWithDelegateWithShaderInfoResultForPayloadWithShaderProfilerResult(delegate objectivec.IObject, result objectivec.IObject, payload objectivec.IObject, result2 objectivec.IObject) objectivec.IObject
	_queryStreamingAPSDataForDelegateForFutureForGPUTimelineFuture(aPSData objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) bool
	_queryStreamingOverridenAPSDataForDelegateForFutureForGPUTimelineFuture(aPSData objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) bool
	_queryStreamingProfilerDataForDelegateForFutureForGPUTimelineFuture(data objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) bool
	_queryStreamingProfilerDataGTForDelegateForFutureForGPUTimelineFuture(gt objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) bool
	_queryStreamingProfilerDataOverrideForDelegateForFutureForGPUTimelineFuture(override objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) bool
	_queryStreamingProfilerDataOverrideGTForDelegateForFutureForGPUTimelineFuture(gt objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) bool
	_saveAddressListSizeFilename(list *DYMTLShaderProfilerProgramAddress, size uint32, filename string)
	_saveAddressMappingsFilename(mappings objectivec.IObject, filename string)
	_saveSampleDataFromGPURawCountersSizeFilenameWithTimeStamps(counters *uint64, size uint32, filename string, stamps *uint64)
	_setupFragmentEncoderCountersPerDrawCall(call objectivec.IObject)
	_setupLimiterInfoPerDrawCallForPayload(call objectivec.IObject, payload objectivec.IObject) objectivec.IObject
	_shouldUseProgramAddressMappings(mappings objectivec.IObject) bool
	_showDrawCallDataforResult(result objectivec.IObject)
	_updateDrawCallTimingCountersForShaderProfilerResultWithDrawCallDataWithBottleNeckAnalysisDrawCallsDataWithCounterIndices(counters uint32, result objectivec.IObject, data objectivec.IObject, data2 objectivec.IObject, indices *CounterIndexInfo) objectivec.IObject
	_updateShaderTimelineInfoWithShaderTimelineDataExForGPUTimelineInfoWithEncoderGlobalTraceIdToStateMirrorIdMappingForRingBuffer(info objectivec.IObject, ex objectivec.IObject, info2 objectivec.IObject, mapping unsafe.Pointer, buffer uint32)
	_visitAllShaderInfosInResultUsingBlock(result objectivec.IObject, block VoidHandler)
	CollectBatchFilteredDataForShaderProfilerResult(result objectivec.IObject)
	CollectBatchFilteredDataForShaderProfilerResultGT(gt objectivec.IObject)
	ComputeFromFrameInfoResultForFuture(result objectivec.IObject, future objectivec.IObject) objectivec.IObject
	ComputeFromShaderInfoResultForPayloadForFuture(result objectivec.IObject, payload objectivec.IObject, future objectivec.IObject) objectivec.IObject
	EnumerateFragmentShadersForResultAndShaderInfoDictionaryUsingBlock(result objectivec.IObject, dictionary objectivec.IObject, block VoidHandler)
	HandleCaptureSessionTearDown()
	InitializeShaderAnalyzer()
	MergeLegacyAndNewShadersInShaderInfoDictionary(dictionary objectivec.IObject) objectivec.IObject
	ProfileFrameAtConsistentState(state uint32) objectivec.IObject
	ProfileShaderAfterGPUTimelineGatherAtConsistentStateWithOverlappingEnabled(shader objectivec.IObject, gather objectivec.IObject, state uint32, enabled bool) objectivec.IObject
	InitWithDelegate(delegate objectivec.IObject) DYMTLShaderProfiler
}

// Init initializes the instance.
func (d DYMTLShaderProfiler) Init() DYMTLShaderProfiler {
	rv := objc.SendIfResponds[DYMTLShaderProfiler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYMTLShaderProfiler) Autorelease() DYMTLShaderProfiler {
	rv := objc.SendIfResponds[DYMTLShaderProfiler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYMTLShaderProfiler creates a new DYMTLShaderProfiler instance.
func NewDYMTLShaderProfiler() DYMTLShaderProfiler {
	class := getDYMTLShaderProfilerClass()
	rv := objc.SendIfResponds[DYMTLShaderProfiler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYMTLShaderProfilerWithDelegate(delegate objectivec.IObject) DYMTLShaderProfiler {
	instance := getDYMTLShaderProfilerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDelegate:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DYMTLShaderProfiler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDelegate:"), delegate)
	return DYMTLShaderProfilerFromID(rv)
}

func (d DYMTLShaderProfiler) _addBlitTimesToEffectiveKickTimes(times objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addBlitTimesToEffectiveKickTimes:"), times)
}

// AddBlitTimesToEffectiveKickTimes is an exported wrapper for the private method _addBlitTimesToEffectiveKickTimes.
func (d DYMTLShaderProfiler) AddBlitTimesToEffectiveKickTimes(times objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addBlitTimesToEffectiveKickTimes:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addBlitTimesToEffectiveKickTimes:"}
		return err
	}
	d._addBlitTimesToEffectiveKickTimes(times)
	return nil
}

// CanAddBlitTimesToEffectiveKickTimes reports whether the receiver responds to the private selector _addBlitTimesToEffectiveKickTimes:.
func (d DYMTLShaderProfiler) CanAddBlitTimesToEffectiveKickTimes() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addBlitTimesToEffectiveKickTimes:"))
}
func (d DYMTLShaderProfiler) _addDerivedCounterDataToTimelineInfoUsingShaderProfilerResultForWorkloadInfo(info objectivec.IObject, result objectivec.IObject, info2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addDerivedCounterDataToTimelineInfo:usingShaderProfilerResult:forWorkloadInfo:"), info, result, info2)
}

// AddDerivedCounterDataToTimelineInfoUsingShaderProfilerResultForWorkloadInfo is an exported wrapper for the private method _addDerivedCounterDataToTimelineInfoUsingShaderProfilerResultForWorkloadInfo.
func (d DYMTLShaderProfiler) AddDerivedCounterDataToTimelineInfoUsingShaderProfilerResultForWorkloadInfo(info objectivec.IObject, result objectivec.IObject, info2 objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addDerivedCounterDataToTimelineInfo:usingShaderProfilerResult:forWorkloadInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addDerivedCounterDataToTimelineInfo:usingShaderProfilerResult:forWorkloadInfo:"}
		return err
	}
	d._addDerivedCounterDataToTimelineInfoUsingShaderProfilerResultForWorkloadInfo(info, result, info2)
	return nil
}

// CanAddDerivedCounterDataToTimelineInfoUsingShaderProfilerResultForWorkloadInfo reports whether the receiver responds to the private selector _addDerivedCounterDataToTimelineInfo:usingShaderProfilerResult:forWorkloadInfo:.
func (d DYMTLShaderProfiler) CanAddDerivedCounterDataToTimelineInfoUsingShaderProfilerResultForWorkloadInfo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addDerivedCounterDataToTimelineInfo:usingShaderProfilerResult:forWorkloadInfo:"))
}
func (d DYMTLShaderProfiler) _analyzeShaderBinarySamplesForResultForShaderKeyToSourcePath(result objectivec.IObject, path objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_analyzeShaderBinarySamplesForResult:forShaderKeyToSourcePath:"), result, path)
}

// AnalyzeShaderBinarySamplesForResultForShaderKeyToSourcePath is an exported wrapper for the private method _analyzeShaderBinarySamplesForResultForShaderKeyToSourcePath.
func (d DYMTLShaderProfiler) AnalyzeShaderBinarySamplesForResultForShaderKeyToSourcePath(result objectivec.IObject, path objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_analyzeShaderBinarySamplesForResult:forShaderKeyToSourcePath:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_analyzeShaderBinarySamplesForResult:forShaderKeyToSourcePath:"}
		return err
	}
	d._analyzeShaderBinarySamplesForResultForShaderKeyToSourcePath(result, path)
	return nil
}

// CanAnalyzeShaderBinarySamplesForResultForShaderKeyToSourcePath reports whether the receiver responds to the private selector _analyzeShaderBinarySamplesForResult:forShaderKeyToSourcePath:.
func (d DYMTLShaderProfiler) CanAnalyzeShaderBinarySamplesForResultForShaderKeyToSourcePath() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_analyzeShaderBinarySamplesForResult:forShaderKeyToSourcePath:"))
}
func (d DYMTLShaderProfiler) _calculatePerDrawCosts(costs objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_calculatePerDrawCosts:"), costs)
}

// CalculatePerDrawCosts is an exported wrapper for the private method _calculatePerDrawCosts.
func (d DYMTLShaderProfiler) CalculatePerDrawCosts(costs objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_calculatePerDrawCosts:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculatePerDrawCosts:"}
		return err
	}
	d._calculatePerDrawCosts(costs)
	return nil
}

// CanCalculatePerDrawCosts reports whether the receiver responds to the private selector _calculatePerDrawCosts:.
func (d DYMTLShaderProfiler) CanCalculatePerDrawCosts() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_calculatePerDrawCosts:"))
}
func (d DYMTLShaderProfiler) _calculatePerSampleActiveShadersWithShaderProfilerResultForWorkloadInfo(shaders objectivec.IObject, result objectivec.IObject, info objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_calculatePerSampleActiveShaders:withShaderProfilerResult:forWorkloadInfo:"), shaders, result, info)
}

// CalculatePerSampleActiveShadersWithShaderProfilerResultForWorkloadInfo is an exported wrapper for the private method _calculatePerSampleActiveShadersWithShaderProfilerResultForWorkloadInfo.
func (d DYMTLShaderProfiler) CalculatePerSampleActiveShadersWithShaderProfilerResultForWorkloadInfo(shaders objectivec.IObject, result objectivec.IObject, info objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_calculatePerSampleActiveShaders:withShaderProfilerResult:forWorkloadInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculatePerSampleActiveShaders:withShaderProfilerResult:forWorkloadInfo:"}
		return err
	}
	d._calculatePerSampleActiveShadersWithShaderProfilerResultForWorkloadInfo(shaders, result, info)
	return nil
}

// CanCalculatePerSampleActiveShadersWithShaderProfilerResultForWorkloadInfo reports whether the receiver responds to the private selector _calculatePerSampleActiveShaders:withShaderProfilerResult:forWorkloadInfo:.
func (d DYMTLShaderProfiler) CanCalculatePerSampleActiveShadersWithShaderProfilerResultForWorkloadInfo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_calculatePerSampleActiveShaders:withShaderProfilerResult:forWorkloadInfo:"))
}
func (d DYMTLShaderProfiler) _calculatePerSampleAggregatedActiveShadersWithShaderProfilerResultForWorkloadInfo(shaders objectivec.IObject, result objectivec.IObject, info objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_calculatePerSampleAggregatedActiveShaders:withShaderProfilerResult:forWorkloadInfo:"), shaders, result, info)
}

// CalculatePerSampleAggregatedActiveShadersWithShaderProfilerResultForWorkloadInfo is an exported wrapper for the private method _calculatePerSampleAggregatedActiveShadersWithShaderProfilerResultForWorkloadInfo.
func (d DYMTLShaderProfiler) CalculatePerSampleAggregatedActiveShadersWithShaderProfilerResultForWorkloadInfo(shaders objectivec.IObject, result objectivec.IObject, info objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_calculatePerSampleAggregatedActiveShaders:withShaderProfilerResult:forWorkloadInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculatePerSampleAggregatedActiveShaders:withShaderProfilerResult:forWorkloadInfo:"}
		return err
	}
	d._calculatePerSampleAggregatedActiveShadersWithShaderProfilerResultForWorkloadInfo(shaders, result, info)
	return nil
}

// CanCalculatePerSampleAggregatedActiveShadersWithShaderProfilerResultForWorkloadInfo reports whether the receiver responds to the private selector _calculatePerSampleAggregatedActiveShaders:withShaderProfilerResult:forWorkloadInfo:.
func (d DYMTLShaderProfiler) CanCalculatePerSampleAggregatedActiveShadersWithShaderProfilerResultForWorkloadInfo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_calculatePerSampleAggregatedActiveShaders:withShaderProfilerResult:forWorkloadInfo:"))
}
func (d DYMTLShaderProfiler) _collectBatchFilteredDataForShaderProfilerResultOverrideGT(gt objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_collectBatchFilteredDataForShaderProfilerResultOverrideGT:"), gt)
}

// CollectBatchFilteredDataForShaderProfilerResultOverrideGT is an exported wrapper for the private method _collectBatchFilteredDataForShaderProfilerResultOverrideGT.
func (d DYMTLShaderProfiler) CollectBatchFilteredDataForShaderProfilerResultOverrideGT(gt objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_collectBatchFilteredDataForShaderProfilerResultOverrideGT:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_collectBatchFilteredDataForShaderProfilerResultOverrideGT:"}
		return err
	}
	d._collectBatchFilteredDataForShaderProfilerResultOverrideGT(gt)
	return nil
}

// CanCollectBatchFilteredDataForShaderProfilerResultOverrideGT reports whether the receiver responds to the private selector _collectBatchFilteredDataForShaderProfilerResultOverrideGT:.
func (d DYMTLShaderProfiler) CanCollectBatchFilteredDataForShaderProfilerResultOverrideGT() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_collectBatchFilteredDataForShaderProfilerResultOverrideGT:"))
}
func (d DYMTLShaderProfiler) _constructPayload() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_constructPayload"))
	return objectivec.Object{ID: rv}
}

// ConstructPayload is an exported wrapper for the private method _constructPayload.
func (d DYMTLShaderProfiler) ConstructPayload() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_constructPayload")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_constructPayload"}
		return nil, err
	}
	return d._constructPayload(), nil
}

// CanConstructPayload reports whether the receiver responds to the private selector _constructPayload.
func (d DYMTLShaderProfiler) CanConstructPayload() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_constructPayload"))
}
func (d DYMTLShaderProfiler) _createPerCounterCommandDataWithPerCommandData(data objectivec.IObject, data2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_createPerCounterCommandData:withPerCommandData:"), data, data2)
	return objectivec.Object{ID: rv}
}

// CreatePerCounterCommandDataWithPerCommandData is an exported wrapper for the private method _createPerCounterCommandDataWithPerCommandData.
func (d DYMTLShaderProfiler) CreatePerCounterCommandDataWithPerCommandData(data objectivec.IObject, data2 objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_createPerCounterCommandData:withPerCommandData:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createPerCounterCommandData:withPerCommandData:"}
		return nil, err
	}
	return d._createPerCounterCommandDataWithPerCommandData(data, data2), nil
}

// CanCreatePerCounterCommandDataWithPerCommandData reports whether the receiver responds to the private selector _createPerCounterCommandData:withPerCommandData:.
func (d DYMTLShaderProfiler) CanCreatePerCounterCommandDataWithPerCommandData() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_createPerCounterCommandData:withPerCommandData:"))
}
func (d DYMTLShaderProfiler) _dumpTraceProfileDataForResult(result objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_dumpTraceProfileDataForResult:"), result)
}

// DumpTraceProfileDataForResult is an exported wrapper for the private method _dumpTraceProfileDataForResult.
func (d DYMTLShaderProfiler) DumpTraceProfileDataForResult(result objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_dumpTraceProfileDataForResult:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dumpTraceProfileDataForResult:"}
		return err
	}
	d._dumpTraceProfileDataForResult(result)
	return nil
}

// CanDumpTraceProfileDataForResult reports whether the receiver responds to the private selector _dumpTraceProfileDataForResult:.
func (d DYMTLShaderProfiler) CanDumpTraceProfileDataForResult() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_dumpTraceProfileDataForResult:"))
}
func (d DYMTLShaderProfiler) _effectiveBatchDrawKickTimesForShaderProfilerResult(times objectivec.IObject, result objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_effectiveBatchDrawKickTimes:forShaderProfilerResult:"), times, result)
	return objectivec.Object{ID: rv}
}

// EffectiveBatchDrawKickTimesForShaderProfilerResult is an exported wrapper for the private method _effectiveBatchDrawKickTimesForShaderProfilerResult.
func (d DYMTLShaderProfiler) EffectiveBatchDrawKickTimesForShaderProfilerResult(times objectivec.IObject, result objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_effectiveBatchDrawKickTimes:forShaderProfilerResult:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_effectiveBatchDrawKickTimes:forShaderProfilerResult:"}
		return nil, err
	}
	return d._effectiveBatchDrawKickTimesForShaderProfilerResult(times, result), nil
}

// CanEffectiveBatchDrawKickTimesForShaderProfilerResult reports whether the receiver responds to the private selector _effectiveBatchDrawKickTimes:forShaderProfilerResult:.
func (d DYMTLShaderProfiler) CanEffectiveBatchDrawKickTimesForShaderProfilerResult() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_effectiveBatchDrawKickTimes:forShaderProfilerResult:"))
}
func (d DYMTLShaderProfiler) _gatherStaticInformation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_gatherStaticInformation"))
	return objectivec.Object{ID: rv}
}

// GatherStaticInformation is an exported wrapper for the private method _gatherStaticInformation.
func (d DYMTLShaderProfiler) GatherStaticInformation() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_gatherStaticInformation")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_gatherStaticInformation"}
		return nil, err
	}
	return d._gatherStaticInformation(), nil
}

// CanGatherStaticInformation reports whether the receiver responds to the private selector _gatherStaticInformation.
func (d DYMTLShaderProfiler) CanGatherStaticInformation() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_gatherStaticInformation"))
}
func (d DYMTLShaderProfiler) _generateSamplesForResultWithProgramAddressLUTWithBatchIndexMinAndBatchIndexMaxAndMinIndexWithProgramAddressListWithUSCSampleListWithUSCSampleNumWithBatchIDToEncoderIndexAndEncoderIndexToBatchIdMap(result objectivec.IObject, lut unsafe.Pointer, min uint32, max uint32, index uint32, list *DYMTLShaderProfilerProgramAddress, list2 *DYMTLShaderProfilerUSCSample, num uint32, index2 unsafe.Pointer, map_ unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_generateSamplesForResult:withProgramAddressLUT:withBatchIndexMin:andBatchIndexMax:andMinIndex:withProgramAddressList:withUSCSampleList:withUSCSampleNum:withBatchIDToEncoderIndex:andEncoderIndexToBatchIdMap:"), result, lut, min, max, index, unsafe.Pointer(list), unsafe.Pointer(list2), num, index2, map_)
}

// GenerateSamplesForResultWithProgramAddressLUTWithBatchIndexMinAndBatchIndexMaxAndMinIndexWithProgramAddressListWithUSCSampleListWithUSCSampleNumWithBatchIDToEncoderIndexAndEncoderIndexToBatchIdMap is an exported wrapper for the private method _generateSamplesForResultWithProgramAddressLUTWithBatchIndexMinAndBatchIndexMaxAndMinIndexWithProgramAddressListWithUSCSampleListWithUSCSampleNumWithBatchIDToEncoderIndexAndEncoderIndexToBatchIdMap.
func (d DYMTLShaderProfiler) GenerateSamplesForResultWithProgramAddressLUTWithBatchIndexMinAndBatchIndexMaxAndMinIndexWithProgramAddressListWithUSCSampleListWithUSCSampleNumWithBatchIDToEncoderIndexAndEncoderIndexToBatchIdMap(result objectivec.IObject, lut unsafe.Pointer, min uint32, max uint32, index uint32, list *DYMTLShaderProfilerProgramAddress, list2 *DYMTLShaderProfilerUSCSample, num uint32, index2 unsafe.Pointer, map_ unsafe.Pointer) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_generateSamplesForResult:withProgramAddressLUT:withBatchIndexMin:andBatchIndexMax:andMinIndex:withProgramAddressList:withUSCSampleList:withUSCSampleNum:withBatchIDToEncoderIndex:andEncoderIndexToBatchIdMap:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_generateSamplesForResult:withProgramAddressLUT:withBatchIndexMin:andBatchIndexMax:andMinIndex:withProgramAddressList:withUSCSampleList:withUSCSampleNum:withBatchIDToEncoderIndex:andEncoderIndexToBatchIdMap:"}
		return err
	}
	d._generateSamplesForResultWithProgramAddressLUTWithBatchIndexMinAndBatchIndexMaxAndMinIndexWithProgramAddressListWithUSCSampleListWithUSCSampleNumWithBatchIDToEncoderIndexAndEncoderIndexToBatchIdMap(result, lut, min, max, index, list, list2, num, index2, map_)
	return nil
}

// CanGenerateSamplesForResultWithProgramAddressLUTWithBatchIndexMinAndBatchIndexMaxAndMinIndexWithProgramAddressListWithUSCSampleListWithUSCSampleNumWithBatchIDToEncoderIndexAndEncoderIndexToBatchIdMap reports whether the receiver responds to the private selector _generateSamplesForResult:withProgramAddressLUT:withBatchIndexMin:andBatchIndexMax:andMinIndex:withProgramAddressList:withUSCSampleList:withUSCSampleNum:withBatchIDToEncoderIndex:andEncoderIndexToBatchIdMap:.
func (d DYMTLShaderProfiler) CanGenerateSamplesForResultWithProgramAddressLUTWithBatchIndexMinAndBatchIndexMaxAndMinIndexWithProgramAddressListWithUSCSampleListWithUSCSampleNumWithBatchIDToEncoderIndexAndEncoderIndexToBatchIdMap() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_generateSamplesForResult:withProgramAddressLUT:withBatchIndexMin:andBatchIndexMax:andMinIndex:withProgramAddressList:withUSCSampleList:withUSCSampleNum:withBatchIDToEncoderIndex:andEncoderIndexToBatchIdMap:"))
}
func (d DYMTLShaderProfiler) _getLegacyProgramType(type_ objectivec.IObject) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("_getLegacyProgramType:"), type_)
	return rv
}

// GetLegacyProgramType is an exported wrapper for the private method _getLegacyProgramType.
func (d DYMTLShaderProfiler) GetLegacyProgramType(type_ objectivec.IObject) (uint32, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_getLegacyProgramType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getLegacyProgramType:"}
		return 0, err
	}
	return d._getLegacyProgramType(type_), nil
}

// CanGetLegacyProgramType reports whether the receiver responds to the private selector _getLegacyProgramType:.
func (d DYMTLShaderProfiler) CanGetLegacyProgramType() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_getLegacyProgramType:"))
}
func (d DYMTLShaderProfiler) _preProcessStreamingUSCSampleDataResult(data objectivec.IObject, result objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_preProcessStreamingUSCSampleData:result:"), data, result)
}

// PreProcessStreamingUSCSampleDataResult is an exported wrapper for the private method _preProcessStreamingUSCSampleDataResult.
func (d DYMTLShaderProfiler) PreProcessStreamingUSCSampleDataResult(data objectivec.IObject, result objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_preProcessStreamingUSCSampleData:result:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_preProcessStreamingUSCSampleData:result:"}
		return err
	}
	d._preProcessStreamingUSCSampleDataResult(data, result)
	return nil
}

// CanPreProcessStreamingUSCSampleDataResult reports whether the receiver responds to the private selector _preProcessStreamingUSCSampleData:result:.
func (d DYMTLShaderProfiler) CanPreProcessStreamingUSCSampleDataResult() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_preProcessStreamingUSCSampleData:result:"))
}
func (d DYMTLShaderProfiler) _preProcessStreamingUSCSampleDataResultWithAddressDataSampleDataFrameIndexRingBufferIdxTargetIndex(data objectivec.IObject, result objectivec.IObject, data2 objectivec.IObject, data3 objectivec.IObject, index uint32, idx uint32, index2 int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_preProcessStreamingUSCSampleData:result:withAddressData:sampleData:frameIndex:ringBufferIdx:targetIndex:"), data, result, data2, data3, index, idx, index2)
}

// PreProcessStreamingUSCSampleDataResultWithAddressDataSampleDataFrameIndexRingBufferIdxTargetIndex is an exported wrapper for the private method _preProcessStreamingUSCSampleDataResultWithAddressDataSampleDataFrameIndexRingBufferIdxTargetIndex.
func (d DYMTLShaderProfiler) PreProcessStreamingUSCSampleDataResultWithAddressDataSampleDataFrameIndexRingBufferIdxTargetIndex(data objectivec.IObject, result objectivec.IObject, data2 objectivec.IObject, data3 objectivec.IObject, index uint32, idx uint32, index2 int32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_preProcessStreamingUSCSampleData:result:withAddressData:sampleData:frameIndex:ringBufferIdx:targetIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_preProcessStreamingUSCSampleData:result:withAddressData:sampleData:frameIndex:ringBufferIdx:targetIndex:"}
		return err
	}
	d._preProcessStreamingUSCSampleDataResultWithAddressDataSampleDataFrameIndexRingBufferIdxTargetIndex(data, result, data2, data3, index, idx, index2)
	return nil
}

// CanPreProcessStreamingUSCSampleDataResultWithAddressDataSampleDataFrameIndexRingBufferIdxTargetIndex reports whether the receiver responds to the private selector _preProcessStreamingUSCSampleData:result:withAddressData:sampleData:frameIndex:ringBufferIdx:targetIndex:.
func (d DYMTLShaderProfiler) CanPreProcessStreamingUSCSampleDataResultWithAddressDataSampleDataFrameIndexRingBufferIdxTargetIndex() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_preProcessStreamingUSCSampleData:result:withAddressData:sampleData:frameIndex:ringBufferIdx:targetIndex:"))
}
func (d DYMTLShaderProfiler) _preProcessStreamingUSCSampleDataResultWithAddressMappingsSampleDataFrameIndexRingBufferIdxTargetIndex(data objectivec.IObject, result objectivec.IObject, mappings objectivec.IObject, data2 objectivec.IObject, index uint32, idx uint32, index2 int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_preProcessStreamingUSCSampleData:result:withAddressMappings:sampleData:frameIndex:ringBufferIdx:targetIndex:"), data, result, mappings, data2, index, idx, index2)
}

// PreProcessStreamingUSCSampleDataResultWithAddressMappingsSampleDataFrameIndexRingBufferIdxTargetIndex is an exported wrapper for the private method _preProcessStreamingUSCSampleDataResultWithAddressMappingsSampleDataFrameIndexRingBufferIdxTargetIndex.
func (d DYMTLShaderProfiler) PreProcessStreamingUSCSampleDataResultWithAddressMappingsSampleDataFrameIndexRingBufferIdxTargetIndex(data objectivec.IObject, result objectivec.IObject, mappings objectivec.IObject, data2 objectivec.IObject, index uint32, idx uint32, index2 int32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_preProcessStreamingUSCSampleData:result:withAddressMappings:sampleData:frameIndex:ringBufferIdx:targetIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_preProcessStreamingUSCSampleData:result:withAddressMappings:sampleData:frameIndex:ringBufferIdx:targetIndex:"}
		return err
	}
	d._preProcessStreamingUSCSampleDataResultWithAddressMappingsSampleDataFrameIndexRingBufferIdxTargetIndex(data, result, mappings, data2, index, idx, index2)
	return nil
}

// CanPreProcessStreamingUSCSampleDataResultWithAddressMappingsSampleDataFrameIndexRingBufferIdxTargetIndex reports whether the receiver responds to the private selector _preProcessStreamingUSCSampleData:result:withAddressMappings:sampleData:frameIndex:ringBufferIdx:targetIndex:.
func (d DYMTLShaderProfiler) CanPreProcessStreamingUSCSampleDataResultWithAddressMappingsSampleDataFrameIndexRingBufferIdxTargetIndex() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_preProcessStreamingUSCSampleData:result:withAddressMappings:sampleData:frameIndex:ringBufferIdx:targetIndex:"))
}
func (d DYMTLShaderProfiler) _preProcessUSCSampleDataResultTargetIndex(data objectivec.IObject, result objectivec.IObject, index int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_preProcessUSCSampleData:result:targetIndex:"), data, result, index)
}

// PreProcessUSCSampleDataResultTargetIndex is an exported wrapper for the private method _preProcessUSCSampleDataResultTargetIndex.
func (d DYMTLShaderProfiler) PreProcessUSCSampleDataResultTargetIndex(data objectivec.IObject, result objectivec.IObject, index int32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_preProcessUSCSampleData:result:targetIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_preProcessUSCSampleData:result:targetIndex:"}
		return err
	}
	d._preProcessUSCSampleDataResultTargetIndex(data, result, index)
	return nil
}

// CanPreProcessUSCSampleDataResultTargetIndex reports whether the receiver responds to the private selector _preProcessUSCSampleData:result:targetIndex:.
func (d DYMTLShaderProfiler) CanPreProcessUSCSampleDataResultTargetIndex() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_preProcessUSCSampleData:result:targetIndex:"))
}
func (d DYMTLShaderProfiler) _preparePrioritizedPerEncoderDrawListFromShaderProfilerResultAndGetMaxDrawsPerEncoderAndGetEncoderBatchIndexToDrawIndexMapAndGetDrawCallIndexToEncoderBatchIndexMap(result objectivec.IObject, encoder *uint64, map_ unsafe.Pointer, map_2 unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_preparePrioritizedPerEncoderDrawListFromShaderProfilerResult:andGetMaxDrawsPerEncoder:andGetEncoderBatchIndexToDrawIndexMap:andGetDrawCallIndexToEncoderBatchIndexMap:"), result, unsafe.Pointer(encoder), map_, map_2)
	return objectivec.Object{ID: rv}
}

// PreparePrioritizedPerEncoderDrawListFromShaderProfilerResultAndGetMaxDrawsPerEncoderAndGetEncoderBatchIndexToDrawIndexMapAndGetDrawCallIndexToEncoderBatchIndexMap is an exported wrapper for the private method _preparePrioritizedPerEncoderDrawListFromShaderProfilerResultAndGetMaxDrawsPerEncoderAndGetEncoderBatchIndexToDrawIndexMapAndGetDrawCallIndexToEncoderBatchIndexMap.
func (d DYMTLShaderProfiler) PreparePrioritizedPerEncoderDrawListFromShaderProfilerResultAndGetMaxDrawsPerEncoderAndGetEncoderBatchIndexToDrawIndexMapAndGetDrawCallIndexToEncoderBatchIndexMap(result objectivec.IObject, encoder *uint64, map_ unsafe.Pointer, map_2 unsafe.Pointer) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_preparePrioritizedPerEncoderDrawListFromShaderProfilerResult:andGetMaxDrawsPerEncoder:andGetEncoderBatchIndexToDrawIndexMap:andGetDrawCallIndexToEncoderBatchIndexMap:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_preparePrioritizedPerEncoderDrawListFromShaderProfilerResult:andGetMaxDrawsPerEncoder:andGetEncoderBatchIndexToDrawIndexMap:andGetDrawCallIndexToEncoderBatchIndexMap:"}
		return nil, err
	}
	return d._preparePrioritizedPerEncoderDrawListFromShaderProfilerResultAndGetMaxDrawsPerEncoderAndGetEncoderBatchIndexToDrawIndexMapAndGetDrawCallIndexToEncoderBatchIndexMap(result, encoder, map_, map_2), nil
}

// CanPreparePrioritizedPerEncoderDrawListFromShaderProfilerResultAndGetMaxDrawsPerEncoderAndGetEncoderBatchIndexToDrawIndexMapAndGetDrawCallIndexToEncoderBatchIndexMap reports whether the receiver responds to the private selector _preparePrioritizedPerEncoderDrawListFromShaderProfilerResult:andGetMaxDrawsPerEncoder:andGetEncoderBatchIndexToDrawIndexMap:andGetDrawCallIndexToEncoderBatchIndexMap:.
func (d DYMTLShaderProfiler) CanPreparePrioritizedPerEncoderDrawListFromShaderProfilerResultAndGetMaxDrawsPerEncoderAndGetEncoderBatchIndexToDrawIndexMapAndGetDrawCallIndexToEncoderBatchIndexMap() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_preparePrioritizedPerEncoderDrawListFromShaderProfilerResult:andGetMaxDrawsPerEncoder:andGetEncoderBatchIndexToDrawIndexMap:andGetDrawCallIndexToEncoderBatchIndexMap:"))
}
func (d DYMTLShaderProfiler) _processDerivedEncoderCounterDataForDerivedEncoderData(data objectivec.IObject, data2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_processDerivedEncoderCounterData:forDerivedEncoderData:"), data, data2)
}

// ProcessDerivedEncoderCounterDataForDerivedEncoderData is an exported wrapper for the private method _processDerivedEncoderCounterDataForDerivedEncoderData.
func (d DYMTLShaderProfiler) ProcessDerivedEncoderCounterDataForDerivedEncoderData(data objectivec.IObject, data2 objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_processDerivedEncoderCounterData:forDerivedEncoderData:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processDerivedEncoderCounterData:forDerivedEncoderData:"}
		return err
	}
	d._processDerivedEncoderCounterDataForDerivedEncoderData(data, data2)
	return nil
}

// CanProcessDerivedEncoderCounterDataForDerivedEncoderData reports whether the receiver responds to the private selector _processDerivedEncoderCounterData:forDerivedEncoderData:.
func (d DYMTLShaderProfiler) CanProcessDerivedEncoderCounterDataForDerivedEncoderData() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_processDerivedEncoderCounterData:forDerivedEncoderData:"))
}
func (d DYMTLShaderProfiler) _processEncoderTimeDataWithKickTimeDataForPayloadWithGPUTime(data objectivec.IObject, data2 objectivec.IObject, payload objectivec.IObject, gPUTime uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_processEncoderTimeData:withKickTimeData:forPayload:withGPUTime:"), data, data2, payload, gPUTime)
	return objectivec.Object{ID: rv}
}

// ProcessEncoderTimeDataWithKickTimeDataForPayloadWithGPUTime is an exported wrapper for the private method _processEncoderTimeDataWithKickTimeDataForPayloadWithGPUTime.
func (d DYMTLShaderProfiler) ProcessEncoderTimeDataWithKickTimeDataForPayloadWithGPUTime(data objectivec.IObject, data2 objectivec.IObject, payload objectivec.IObject, gPUTime uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_processEncoderTimeData:withKickTimeData:forPayload:withGPUTime:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processEncoderTimeData:withKickTimeData:forPayload:withGPUTime:"}
		return nil, err
	}
	return d._processEncoderTimeDataWithKickTimeDataForPayloadWithGPUTime(data, data2, payload, gPUTime), nil
}

// CanProcessEncoderTimeDataWithKickTimeDataForPayloadWithGPUTime reports whether the receiver responds to the private selector _processEncoderTimeData:withKickTimeData:forPayload:withGPUTime:.
func (d DYMTLShaderProfiler) CanProcessEncoderTimeDataWithKickTimeDataForPayloadWithGPUTime() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_processEncoderTimeData:withKickTimeData:forPayload:withGPUTime:"))
}
func (d DYMTLShaderProfiler) _processFrameTimeDataForProcessedFrameTimeData(data objectivec.IObject, data2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_processFrameTimeData:forProcessedFrameTimeData:"), data, data2)
}

// ProcessFrameTimeDataForProcessedFrameTimeData is an exported wrapper for the private method _processFrameTimeDataForProcessedFrameTimeData.
func (d DYMTLShaderProfiler) ProcessFrameTimeDataForProcessedFrameTimeData(data objectivec.IObject, data2 objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_processFrameTimeData:forProcessedFrameTimeData:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processFrameTimeData:forProcessedFrameTimeData:"}
		return err
	}
	d._processFrameTimeDataForProcessedFrameTimeData(data, data2)
	return nil
}

// CanProcessFrameTimeDataForProcessedFrameTimeData reports whether the receiver responds to the private selector _processFrameTimeData:forProcessedFrameTimeData:.
func (d DYMTLShaderProfiler) CanProcessFrameTimeDataForProcessedFrameTimeData() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_processFrameTimeData:forProcessedFrameTimeData:"))
}
func (d DYMTLShaderProfiler) _processHarvestedBinaryDataForStreamedData(data objectivec.IObject, data2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_processHarvestedBinaryData:forStreamedData:"), data, data2)
	return objectivec.Object{ID: rv}
}

// ProcessHarvestedBinaryDataForStreamedData is an exported wrapper for the private method _processHarvestedBinaryDataForStreamedData.
func (d DYMTLShaderProfiler) ProcessHarvestedBinaryDataForStreamedData(data objectivec.IObject, data2 objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_processHarvestedBinaryData:forStreamedData:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processHarvestedBinaryData:forStreamedData:"}
		return nil, err
	}
	return d._processHarvestedBinaryDataForStreamedData(data, data2), nil
}

// CanProcessHarvestedBinaryDataForStreamedData reports whether the receiver responds to the private selector _processHarvestedBinaryData:forStreamedData:.
func (d DYMTLShaderProfiler) CanProcessHarvestedBinaryDataForStreamedData() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_processHarvestedBinaryData:forStreamedData:"))
}
func (d DYMTLShaderProfiler) _queryDerivedCounterDataWithDelegateWithShaderInfoResultForPayloadWithShaderProfilerResult(delegate objectivec.IObject, result objectivec.IObject, payload objectivec.IObject, result2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_queryDerivedCounterDataWithDelegate:withShaderInfoResult:forPayload:withShaderProfilerResult:"), delegate, result, payload, result2)
	return objectivec.Object{ID: rv}
}

// QueryDerivedCounterDataWithDelegateWithShaderInfoResultForPayloadWithShaderProfilerResult is an exported wrapper for the private method _queryDerivedCounterDataWithDelegateWithShaderInfoResultForPayloadWithShaderProfilerResult.
func (d DYMTLShaderProfiler) QueryDerivedCounterDataWithDelegateWithShaderInfoResultForPayloadWithShaderProfilerResult(delegate objectivec.IObject, result objectivec.IObject, payload objectivec.IObject, result2 objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_queryDerivedCounterDataWithDelegate:withShaderInfoResult:forPayload:withShaderProfilerResult:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_queryDerivedCounterDataWithDelegate:withShaderInfoResult:forPayload:withShaderProfilerResult:"}
		return nil, err
	}
	return d._queryDerivedCounterDataWithDelegateWithShaderInfoResultForPayloadWithShaderProfilerResult(delegate, result, payload, result2), nil
}

// CanQueryDerivedCounterDataWithDelegateWithShaderInfoResultForPayloadWithShaderProfilerResult reports whether the receiver responds to the private selector _queryDerivedCounterDataWithDelegate:withShaderInfoResult:forPayload:withShaderProfilerResult:.
func (d DYMTLShaderProfiler) CanQueryDerivedCounterDataWithDelegateWithShaderInfoResultForPayloadWithShaderProfilerResult() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_queryDerivedCounterDataWithDelegate:withShaderInfoResult:forPayload:withShaderProfilerResult:"))
}
func (d DYMTLShaderProfiler) _queryStreamingAPSDataForDelegateForFutureForGPUTimelineFuture(aPSData objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_queryStreamingAPSData:forDelegate:forFuture:forGPUTimelineFuture:"), aPSData, delegate, future, future2)
	return rv
}

// QueryStreamingAPSDataForDelegateForFutureForGPUTimelineFuture is an exported wrapper for the private method _queryStreamingAPSDataForDelegateForFutureForGPUTimelineFuture.
func (d DYMTLShaderProfiler) QueryStreamingAPSDataForDelegateForFutureForGPUTimelineFuture(aPSData objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_queryStreamingAPSData:forDelegate:forFuture:forGPUTimelineFuture:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_queryStreamingAPSData:forDelegate:forFuture:forGPUTimelineFuture:"}
		return false, err
	}
	return d._queryStreamingAPSDataForDelegateForFutureForGPUTimelineFuture(aPSData, delegate, future, future2), nil
}

// CanQueryStreamingAPSDataForDelegateForFutureForGPUTimelineFuture reports whether the receiver responds to the private selector _queryStreamingAPSData:forDelegate:forFuture:forGPUTimelineFuture:.
func (d DYMTLShaderProfiler) CanQueryStreamingAPSDataForDelegateForFutureForGPUTimelineFuture() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_queryStreamingAPSData:forDelegate:forFuture:forGPUTimelineFuture:"))
}
func (d DYMTLShaderProfiler) _queryStreamingOverridenAPSDataForDelegateForFutureForGPUTimelineFuture(aPSData objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_queryStreamingOverridenAPSData:forDelegate:forFuture:forGPUTimelineFuture:"), aPSData, delegate, future, future2)
	return rv
}

// QueryStreamingOverridenAPSDataForDelegateForFutureForGPUTimelineFuture is an exported wrapper for the private method _queryStreamingOverridenAPSDataForDelegateForFutureForGPUTimelineFuture.
func (d DYMTLShaderProfiler) QueryStreamingOverridenAPSDataForDelegateForFutureForGPUTimelineFuture(aPSData objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_queryStreamingOverridenAPSData:forDelegate:forFuture:forGPUTimelineFuture:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_queryStreamingOverridenAPSData:forDelegate:forFuture:forGPUTimelineFuture:"}
		return false, err
	}
	return d._queryStreamingOverridenAPSDataForDelegateForFutureForGPUTimelineFuture(aPSData, delegate, future, future2), nil
}

// CanQueryStreamingOverridenAPSDataForDelegateForFutureForGPUTimelineFuture reports whether the receiver responds to the private selector _queryStreamingOverridenAPSData:forDelegate:forFuture:forGPUTimelineFuture:.
func (d DYMTLShaderProfiler) CanQueryStreamingOverridenAPSDataForDelegateForFutureForGPUTimelineFuture() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_queryStreamingOverridenAPSData:forDelegate:forFuture:forGPUTimelineFuture:"))
}
func (d DYMTLShaderProfiler) _queryStreamingProfilerDataForDelegateForFutureForGPUTimelineFuture(data objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_queryStreamingProfilerData:forDelegate:forFuture:forGPUTimelineFuture:"), data, delegate, future, future2)
	return rv
}

// QueryStreamingProfilerDataForDelegateForFutureForGPUTimelineFuture is an exported wrapper for the private method _queryStreamingProfilerDataForDelegateForFutureForGPUTimelineFuture.
func (d DYMTLShaderProfiler) QueryStreamingProfilerDataForDelegateForFutureForGPUTimelineFuture(data objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_queryStreamingProfilerData:forDelegate:forFuture:forGPUTimelineFuture:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_queryStreamingProfilerData:forDelegate:forFuture:forGPUTimelineFuture:"}
		return false, err
	}
	return d._queryStreamingProfilerDataForDelegateForFutureForGPUTimelineFuture(data, delegate, future, future2), nil
}

// CanQueryStreamingProfilerDataForDelegateForFutureForGPUTimelineFuture reports whether the receiver responds to the private selector _queryStreamingProfilerData:forDelegate:forFuture:forGPUTimelineFuture:.
func (d DYMTLShaderProfiler) CanQueryStreamingProfilerDataForDelegateForFutureForGPUTimelineFuture() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_queryStreamingProfilerData:forDelegate:forFuture:forGPUTimelineFuture:"))
}
func (d DYMTLShaderProfiler) _queryStreamingProfilerDataGTForDelegateForFutureForGPUTimelineFuture(gt objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_queryStreamingProfilerDataGT:forDelegate:forFuture:forGPUTimelineFuture:"), gt, delegate, future, future2)
	return rv
}

// QueryStreamingProfilerDataGTForDelegateForFutureForGPUTimelineFuture is an exported wrapper for the private method _queryStreamingProfilerDataGTForDelegateForFutureForGPUTimelineFuture.
func (d DYMTLShaderProfiler) QueryStreamingProfilerDataGTForDelegateForFutureForGPUTimelineFuture(gt objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_queryStreamingProfilerDataGT:forDelegate:forFuture:forGPUTimelineFuture:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_queryStreamingProfilerDataGT:forDelegate:forFuture:forGPUTimelineFuture:"}
		return false, err
	}
	return d._queryStreamingProfilerDataGTForDelegateForFutureForGPUTimelineFuture(gt, delegate, future, future2), nil
}

// CanQueryStreamingProfilerDataGTForDelegateForFutureForGPUTimelineFuture reports whether the receiver responds to the private selector _queryStreamingProfilerDataGT:forDelegate:forFuture:forGPUTimelineFuture:.
func (d DYMTLShaderProfiler) CanQueryStreamingProfilerDataGTForDelegateForFutureForGPUTimelineFuture() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_queryStreamingProfilerDataGT:forDelegate:forFuture:forGPUTimelineFuture:"))
}
func (d DYMTLShaderProfiler) _queryStreamingProfilerDataOverrideForDelegateForFutureForGPUTimelineFuture(override objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_queryStreamingProfilerDataOverride:forDelegate:forFuture:forGPUTimelineFuture:"), override, delegate, future, future2)
	return rv
}

// QueryStreamingProfilerDataOverrideForDelegateForFutureForGPUTimelineFuture is an exported wrapper for the private method _queryStreamingProfilerDataOverrideForDelegateForFutureForGPUTimelineFuture.
func (d DYMTLShaderProfiler) QueryStreamingProfilerDataOverrideForDelegateForFutureForGPUTimelineFuture(override objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_queryStreamingProfilerDataOverride:forDelegate:forFuture:forGPUTimelineFuture:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_queryStreamingProfilerDataOverride:forDelegate:forFuture:forGPUTimelineFuture:"}
		return false, err
	}
	return d._queryStreamingProfilerDataOverrideForDelegateForFutureForGPUTimelineFuture(override, delegate, future, future2), nil
}

// CanQueryStreamingProfilerDataOverrideForDelegateForFutureForGPUTimelineFuture reports whether the receiver responds to the private selector _queryStreamingProfilerDataOverride:forDelegate:forFuture:forGPUTimelineFuture:.
func (d DYMTLShaderProfiler) CanQueryStreamingProfilerDataOverrideForDelegateForFutureForGPUTimelineFuture() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_queryStreamingProfilerDataOverride:forDelegate:forFuture:forGPUTimelineFuture:"))
}
func (d DYMTLShaderProfiler) _queryStreamingProfilerDataOverrideGTForDelegateForFutureForGPUTimelineFuture(gt objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_queryStreamingProfilerDataOverrideGT:forDelegate:forFuture:forGPUTimelineFuture:"), gt, delegate, future, future2)
	return rv
}

// QueryStreamingProfilerDataOverrideGTForDelegateForFutureForGPUTimelineFuture is an exported wrapper for the private method _queryStreamingProfilerDataOverrideGTForDelegateForFutureForGPUTimelineFuture.
func (d DYMTLShaderProfiler) QueryStreamingProfilerDataOverrideGTForDelegateForFutureForGPUTimelineFuture(gt objectivec.IObject, delegate objectivec.IObject, future objectivec.IObject, future2 objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_queryStreamingProfilerDataOverrideGT:forDelegate:forFuture:forGPUTimelineFuture:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_queryStreamingProfilerDataOverrideGT:forDelegate:forFuture:forGPUTimelineFuture:"}
		return false, err
	}
	return d._queryStreamingProfilerDataOverrideGTForDelegateForFutureForGPUTimelineFuture(gt, delegate, future, future2), nil
}

// CanQueryStreamingProfilerDataOverrideGTForDelegateForFutureForGPUTimelineFuture reports whether the receiver responds to the private selector _queryStreamingProfilerDataOverrideGT:forDelegate:forFuture:forGPUTimelineFuture:.
func (d DYMTLShaderProfiler) CanQueryStreamingProfilerDataOverrideGTForDelegateForFutureForGPUTimelineFuture() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_queryStreamingProfilerDataOverrideGT:forDelegate:forFuture:forGPUTimelineFuture:"))
}
func (d DYMTLShaderProfiler) _saveAddressListSizeFilename(list *DYMTLShaderProfilerProgramAddress, size uint32, filename string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_saveAddressList:size:filename:"), unsafe.Pointer(list), size, unsafe.Pointer(unsafe.StringData(filename+"\x00")))
}

// SaveAddressListSizeFilename is an exported wrapper for the private method _saveAddressListSizeFilename.
func (d DYMTLShaderProfiler) SaveAddressListSizeFilename(list *DYMTLShaderProfilerProgramAddress, size uint32, filename string) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_saveAddressList:size:filename:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_saveAddressList:size:filename:"}
		return err
	}
	d._saveAddressListSizeFilename(list, size, filename)
	return nil
}

// CanSaveAddressListSizeFilename reports whether the receiver responds to the private selector _saveAddressList:size:filename:.
func (d DYMTLShaderProfiler) CanSaveAddressListSizeFilename() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_saveAddressList:size:filename:"))
}
func (d DYMTLShaderProfiler) _saveAddressMappingsFilename(mappings objectivec.IObject, filename string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_saveAddressMappings:filename:"), mappings, unsafe.Pointer(unsafe.StringData(filename+"\x00")))
}

// SaveAddressMappingsFilename is an exported wrapper for the private method _saveAddressMappingsFilename.
func (d DYMTLShaderProfiler) SaveAddressMappingsFilename(mappings objectivec.IObject, filename string) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_saveAddressMappings:filename:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_saveAddressMappings:filename:"}
		return err
	}
	d._saveAddressMappingsFilename(mappings, filename)
	return nil
}

// CanSaveAddressMappingsFilename reports whether the receiver responds to the private selector _saveAddressMappings:filename:.
func (d DYMTLShaderProfiler) CanSaveAddressMappingsFilename() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_saveAddressMappings:filename:"))
}
func (d DYMTLShaderProfiler) _saveSampleDataFromGPURawCountersSizeFilenameWithTimeStamps(counters *uint64, size uint32, filename string, stamps *uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_saveSampleDataFromGPURawCounters:size:filename:withTimeStamps:"), unsafe.Pointer(counters), size, unsafe.Pointer(unsafe.StringData(filename+"\x00")), unsafe.Pointer(stamps))
}

// SaveSampleDataFromGPURawCountersSizeFilenameWithTimeStamps is an exported wrapper for the private method _saveSampleDataFromGPURawCountersSizeFilenameWithTimeStamps.
func (d DYMTLShaderProfiler) SaveSampleDataFromGPURawCountersSizeFilenameWithTimeStamps(counters *uint64, size uint32, filename string, stamps *uint64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_saveSampleDataFromGPURawCounters:size:filename:withTimeStamps:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_saveSampleDataFromGPURawCounters:size:filename:withTimeStamps:"}
		return err
	}
	d._saveSampleDataFromGPURawCountersSizeFilenameWithTimeStamps(counters, size, filename, stamps)
	return nil
}

// CanSaveSampleDataFromGPURawCountersSizeFilenameWithTimeStamps reports whether the receiver responds to the private selector _saveSampleDataFromGPURawCounters:size:filename:withTimeStamps:.
func (d DYMTLShaderProfiler) CanSaveSampleDataFromGPURawCountersSizeFilenameWithTimeStamps() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_saveSampleDataFromGPURawCounters:size:filename:withTimeStamps:"))
}
func (d DYMTLShaderProfiler) _setupFragmentEncoderCountersPerDrawCall(call objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setupFragmentEncoderCountersPerDrawCall:"), call)
}

// SetupFragmentEncoderCountersPerDrawCall is an exported wrapper for the private method _setupFragmentEncoderCountersPerDrawCall.
func (d DYMTLShaderProfiler) SetupFragmentEncoderCountersPerDrawCall(call objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setupFragmentEncoderCountersPerDrawCall:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupFragmentEncoderCountersPerDrawCall:"}
		return err
	}
	d._setupFragmentEncoderCountersPerDrawCall(call)
	return nil
}

// CanSetupFragmentEncoderCountersPerDrawCall reports whether the receiver responds to the private selector _setupFragmentEncoderCountersPerDrawCall:.
func (d DYMTLShaderProfiler) CanSetupFragmentEncoderCountersPerDrawCall() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setupFragmentEncoderCountersPerDrawCall:"))
}
func (d DYMTLShaderProfiler) _setupLimiterInfoPerDrawCallForPayload(call objectivec.IObject, payload objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setupLimiterInfoPerDrawCall:forPayload:"), call, payload)
	return objectivec.Object{ID: rv}
}

// SetupLimiterInfoPerDrawCallForPayload is an exported wrapper for the private method _setupLimiterInfoPerDrawCallForPayload.
func (d DYMTLShaderProfiler) SetupLimiterInfoPerDrawCallForPayload(call objectivec.IObject, payload objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setupLimiterInfoPerDrawCall:forPayload:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupLimiterInfoPerDrawCall:forPayload:"}
		return nil, err
	}
	return d._setupLimiterInfoPerDrawCallForPayload(call, payload), nil
}

// CanSetupLimiterInfoPerDrawCallForPayload reports whether the receiver responds to the private selector _setupLimiterInfoPerDrawCall:forPayload:.
func (d DYMTLShaderProfiler) CanSetupLimiterInfoPerDrawCallForPayload() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setupLimiterInfoPerDrawCall:forPayload:"))
}
func (d DYMTLShaderProfiler) _shouldUseProgramAddressMappings(mappings objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_shouldUseProgramAddressMappings:"), mappings)
	return rv
}

// ShouldUseProgramAddressMappings is an exported wrapper for the private method _shouldUseProgramAddressMappings.
func (d DYMTLShaderProfiler) ShouldUseProgramAddressMappings(mappings objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_shouldUseProgramAddressMappings:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_shouldUseProgramAddressMappings:"}
		return false, err
	}
	return d._shouldUseProgramAddressMappings(mappings), nil
}

// CanShouldUseProgramAddressMappings reports whether the receiver responds to the private selector _shouldUseProgramAddressMappings:.
func (d DYMTLShaderProfiler) CanShouldUseProgramAddressMappings() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_shouldUseProgramAddressMappings:"))
}
func (d DYMTLShaderProfiler) _showDrawCallDataforResult(result objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_showDrawCallDataforResult:"), result)
}

// ShowDrawCallDataforResult is an exported wrapper for the private method _showDrawCallDataforResult.
func (d DYMTLShaderProfiler) ShowDrawCallDataforResult(result objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_showDrawCallDataforResult:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_showDrawCallDataforResult:"}
		return err
	}
	d._showDrawCallDataforResult(result)
	return nil
}

// CanShowDrawCallDataforResult reports whether the receiver responds to the private selector _showDrawCallDataforResult:.
func (d DYMTLShaderProfiler) CanShowDrawCallDataforResult() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_showDrawCallDataforResult:"))
}
func (d DYMTLShaderProfiler) _updateDrawCallTimingCountersForShaderProfilerResultWithDrawCallDataWithBottleNeckAnalysisDrawCallsDataWithCounterIndices(counters uint32, result objectivec.IObject, data objectivec.IObject, data2 objectivec.IObject, indices *CounterIndexInfo) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_updateDrawCallTimingCounters:forShaderProfilerResult:withDrawCallData:withBottleNeckAnalysisDrawCallsData:withCounterIndices:"), counters, result, data, data2, unsafe.Pointer(indices))
	return objectivec.Object{ID: rv}
}

// UpdateDrawCallTimingCountersForShaderProfilerResultWithDrawCallDataWithBottleNeckAnalysisDrawCallsDataWithCounterIndices is an exported wrapper for the private method _updateDrawCallTimingCountersForShaderProfilerResultWithDrawCallDataWithBottleNeckAnalysisDrawCallsDataWithCounterIndices.
func (d DYMTLShaderProfiler) UpdateDrawCallTimingCountersForShaderProfilerResultWithDrawCallDataWithBottleNeckAnalysisDrawCallsDataWithCounterIndices(counters uint32, result objectivec.IObject, data objectivec.IObject, data2 objectivec.IObject, indices *CounterIndexInfo) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_updateDrawCallTimingCounters:forShaderProfilerResult:withDrawCallData:withBottleNeckAnalysisDrawCallsData:withCounterIndices:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateDrawCallTimingCounters:forShaderProfilerResult:withDrawCallData:withBottleNeckAnalysisDrawCallsData:withCounterIndices:"}
		return nil, err
	}
	return d._updateDrawCallTimingCountersForShaderProfilerResultWithDrawCallDataWithBottleNeckAnalysisDrawCallsDataWithCounterIndices(counters, result, data, data2, indices), nil
}

// CanUpdateDrawCallTimingCountersForShaderProfilerResultWithDrawCallDataWithBottleNeckAnalysisDrawCallsDataWithCounterIndices reports whether the receiver responds to the private selector _updateDrawCallTimingCounters:forShaderProfilerResult:withDrawCallData:withBottleNeckAnalysisDrawCallsData:withCounterIndices:.
func (d DYMTLShaderProfiler) CanUpdateDrawCallTimingCountersForShaderProfilerResultWithDrawCallDataWithBottleNeckAnalysisDrawCallsDataWithCounterIndices() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_updateDrawCallTimingCounters:forShaderProfilerResult:withDrawCallData:withBottleNeckAnalysisDrawCallsData:withCounterIndices:"))
}
func (d DYMTLShaderProfiler) _updateShaderTimelineInfoWithShaderTimelineDataExForGPUTimelineInfoWithEncoderGlobalTraceIdToStateMirrorIdMappingForRingBuffer(info objectivec.IObject, ex objectivec.IObject, info2 objectivec.IObject, mapping unsafe.Pointer, buffer uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_updateShaderTimelineInfo:withShaderTimelineDataEx:forGPUTimelineInfo:withEncoderGlobalTraceIdToStateMirrorIdMapping:forRingBuffer:"), info, ex, info2, mapping, buffer)
}

// UpdateShaderTimelineInfoWithShaderTimelineDataExForGPUTimelineInfoWithEncoderGlobalTraceIdToStateMirrorIdMappingForRingBuffer is an exported wrapper for the private method _updateShaderTimelineInfoWithShaderTimelineDataExForGPUTimelineInfoWithEncoderGlobalTraceIdToStateMirrorIdMappingForRingBuffer.
func (d DYMTLShaderProfiler) UpdateShaderTimelineInfoWithShaderTimelineDataExForGPUTimelineInfoWithEncoderGlobalTraceIdToStateMirrorIdMappingForRingBuffer(info objectivec.IObject, ex objectivec.IObject, info2 objectivec.IObject, mapping unsafe.Pointer, buffer uint32) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_updateShaderTimelineInfo:withShaderTimelineDataEx:forGPUTimelineInfo:withEncoderGlobalTraceIdToStateMirrorIdMapping:forRingBuffer:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateShaderTimelineInfo:withShaderTimelineDataEx:forGPUTimelineInfo:withEncoderGlobalTraceIdToStateMirrorIdMapping:forRingBuffer:"}
		return err
	}
	d._updateShaderTimelineInfoWithShaderTimelineDataExForGPUTimelineInfoWithEncoderGlobalTraceIdToStateMirrorIdMappingForRingBuffer(info, ex, info2, mapping, buffer)
	return nil
}

// CanUpdateShaderTimelineInfoWithShaderTimelineDataExForGPUTimelineInfoWithEncoderGlobalTraceIdToStateMirrorIdMappingForRingBuffer reports whether the receiver responds to the private selector _updateShaderTimelineInfo:withShaderTimelineDataEx:forGPUTimelineInfo:withEncoderGlobalTraceIdToStateMirrorIdMapping:forRingBuffer:.
func (d DYMTLShaderProfiler) CanUpdateShaderTimelineInfoWithShaderTimelineDataExForGPUTimelineInfoWithEncoderGlobalTraceIdToStateMirrorIdMappingForRingBuffer() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_updateShaderTimelineInfo:withShaderTimelineDataEx:forGPUTimelineInfo:withEncoderGlobalTraceIdToStateMirrorIdMapping:forRingBuffer:"))
}
func (d DYMTLShaderProfiler) _visitAllShaderInfosInResultUsingBlock(result objectivec.IObject, block VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_visitAllShaderInfosInResult:usingBlock:"), result, _block1)
}

// VisitAllShaderInfosInResultUsingBlock is an exported wrapper for the private method _visitAllShaderInfosInResultUsingBlock.
func (d DYMTLShaderProfiler) VisitAllShaderInfosInResultUsingBlock(result objectivec.IObject, block VoidHandler) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_visitAllShaderInfosInResult:usingBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_visitAllShaderInfosInResult:usingBlock:"}
		return err
	}
	d._visitAllShaderInfosInResultUsingBlock(result, block)
	return nil
}

// CanVisitAllShaderInfosInResultUsingBlock reports whether the receiver responds to the private selector _visitAllShaderInfosInResult:usingBlock:.
func (d DYMTLShaderProfiler) CanVisitAllShaderInfosInResultUsingBlock() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_visitAllShaderInfosInResult:usingBlock:"))
}
func (d DYMTLShaderProfiler) CollectBatchFilteredDataForShaderProfilerResult(result objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("collectBatchFilteredDataForShaderProfilerResult:"), result)
}
func (d DYMTLShaderProfiler) CollectBatchFilteredDataForShaderProfilerResultGT(gt objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("collectBatchFilteredDataForShaderProfilerResultGT:"), gt)
}
func (d DYMTLShaderProfiler) ComputeFromFrameInfoResultForFuture(result objectivec.IObject, future objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("computeFromFrameInfoResult:forFuture:"), result, future)
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfiler) ComputeFromShaderInfoResultForPayloadForFuture(result objectivec.IObject, payload objectivec.IObject, future objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("computeFromShaderInfoResult:forPayload:forFuture:"), result, payload, future)
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfiler) EnumerateFragmentShadersForResultAndShaderInfoDictionaryUsingBlock(result objectivec.IObject, dictionary objectivec.IObject, block VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enumerateFragmentShadersForResult:andShaderInfoDictionary:usingBlock:"), result, dictionary, _block2)
}
func (d DYMTLShaderProfiler) HandleCaptureSessionTearDown() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("handleCaptureSessionTearDown"))
}
func (d DYMTLShaderProfiler) InitializeShaderAnalyzer() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("initializeShaderAnalyzer"))
}
func (d DYMTLShaderProfiler) MergeLegacyAndNewShadersInShaderInfoDictionary(dictionary objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mergeLegacyAndNewShadersInShaderInfoDictionary:"), dictionary)
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfiler) ProfileFrameAtConsistentState(state uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("profileFrameAtConsistentState:"), state)
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfiler) ProfileShaderAfterGPUTimelineGatherAtConsistentStateWithOverlappingEnabled(shader objectivec.IObject, gather objectivec.IObject, state uint32, enabled bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("profileShader:afterGPUTimelineGather:atConsistentState:withOverlappingEnabled:"), shader, gather, state, enabled)
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfiler) InitWithDelegate(delegate objectivec.IObject) DYMTLShaderProfiler {
	rv := objc.SendIfResponds[DYMTLShaderProfiler](d.ID, objc.Sel("initWithDelegate:"), delegate)
	return rv
}

func (_DYMTLShaderProfilerClass DYMTLShaderProfilerClass) IsDisassemblerAvailable() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYMTLShaderProfilerClass.class), objc.Sel("isDisassemblerAvailable"))
	return rv
}
func (_DYMTLShaderProfilerClass DYMTLShaderProfilerClass) NewShaderProfilerWithDelegate(delegate objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DYMTLShaderProfilerClass.class), objc.Sel("newShaderProfilerWithDelegate:"), delegate)
	return objectivec.Object{ID: rv}
}

// _visitAllShaderInfosInResultUsingBlockSync is a synchronous wrapper around [DYMTLShaderProfiler._visitAllShaderInfosInResultUsingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DYMTLShaderProfiler) _visitAllShaderInfosInResultUsingBlockSync(ctx context.Context, result objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d._visitAllShaderInfosInResultUsingBlock(result, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// EnumerateFragmentShadersForResultAndShaderInfoDictionaryUsingBlockSync is a synchronous wrapper around [DYMTLShaderProfiler.EnumerateFragmentShadersForResultAndShaderInfoDictionaryUsingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (d DYMTLShaderProfiler) EnumerateFragmentShadersForResultAndShaderInfoDictionaryUsingBlockSync(ctx context.Context, result objectivec.IObject, dictionary objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	d.EnumerateFragmentShadersForResultAndShaderInfoDictionaryUsingBlock(result, dictionary, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
