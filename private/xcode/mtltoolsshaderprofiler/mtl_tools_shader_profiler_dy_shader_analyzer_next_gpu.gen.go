// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU] class.
var (
	_MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass     MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass
	_MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClassOnce sync.Once
)

func getMTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass() MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass {
	_MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClassOnce.Do(func() {
		_MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass = MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass{class: objc.GetClass("MTLToolsShaderProfilerDYShaderAnalyzerNextGPU")}
	})
	return _MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass
}

// GetMTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass returns the class object for MTLToolsShaderProfilerDYShaderAnalyzerNextGPU.
func GetMTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass() MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass {
	return getMTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass()
}

type MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass) Alloc() MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	rv := objc.SendIfResponds[MTLToolsShaderProfilerDYShaderAnalyzerNextGPU](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU._ProcessLineListForFileCostMapForDebugInfoAndCostForAddrAndDrawIndexAndTargetIndexWithDefaultDisassemblyInfoWithALUInstructionType]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU._calculatePerDrawCallCostWithSampleDataTargetIndex]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU._calculatePerDrawCallWithGRCSampleDataTargetIndex]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU._calculatePerLineCostWithSampleDataBinaryTargetIndexWithKeyWithShaderSourcePathWithALUBlocks]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU._calculatePerLineCostWithSampleDataBinaryTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU._createPerFileCostDictionaryWithLineOffset]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU._createPerLineCostDictionaryWithLineOffset]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU._latencyAdjustmentFactorWithLimiterDataForDrawForDataMaster]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU._latencyAdjustmentFactorWithLimiterDataForDrawForDataMasterForLimiterType]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU._processPerLineCostDataForLineTableWithFileCostWithDebugInfoAndAllDrawCostWithKeyWithShaderSourcePathWithDrawCost]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU._waitLatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU.AnalyzeBinaryUscSamplesTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU.AnalyzedBinaryProcessedUscSamplesTargetIndexWithKeyWithShaderSourcePath]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU.AnalyzedBinaryProcessedUscSamplesTargetIndexWithKeyWithShaderSourcePathWithALUBlocks]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU.PlatformShaderAnalyzer]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU.SetupForAnalysis]
//   - [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU.InitWithDelegate]
type MTLToolsShaderProfilerDYShaderAnalyzerNextGPU struct {
	objectivec.Object
}

// MTLToolsShaderProfilerDYShaderAnalyzerNextGPUFromID constructs a [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU] from an objc.ID.
func MTLToolsShaderProfilerDYShaderAnalyzerNextGPUFromID(id objc.ID) MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	return MTLToolsShaderProfilerDYShaderAnalyzerNextGPU{objectivec.Object{ID: id}}
}

// NOTE: MTLToolsShaderProfilerDYShaderAnalyzerNextGPU embeds objectivec.Object because the parent type is
// unavailable, but IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU embeds IDYShaderAnalyzer, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU] class.
//
// # Methods
//
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU._ProcessLineListForFileCostMapForDebugInfoAndCostForAddrAndDrawIndexAndTargetIndexWithDefaultDisassemblyInfoWithALUInstructionType]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU._calculatePerDrawCallCostWithSampleDataTargetIndex]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU._calculatePerDrawCallWithGRCSampleDataTargetIndex]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU._calculatePerLineCostWithSampleDataBinaryTargetIndexWithKeyWithShaderSourcePathWithALUBlocks]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU._calculatePerLineCostWithSampleDataBinaryTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU._createPerFileCostDictionaryWithLineOffset]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU._createPerLineCostDictionaryWithLineOffset]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU._latencyAdjustmentFactorWithLimiterDataForDrawForDataMaster]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU._latencyAdjustmentFactorWithLimiterDataForDrawForDataMasterForLimiterType]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU._processPerLineCostDataForLineTableWithFileCostWithDebugInfoAndAllDrawCostWithKeyWithShaderSourcePathWithDrawCost]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU._waitLatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU.AnalyzeBinaryUscSamplesTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU.AnalyzedBinaryProcessedUscSamplesTargetIndexWithKeyWithShaderSourcePath]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU.AnalyzedBinaryProcessedUscSamplesTargetIndexWithKeyWithShaderSourcePathWithALUBlocks]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU.PlatformShaderAnalyzer]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU.SetupForAnalysis]
//   - [IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU.InitWithDelegate]
type IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU interface {
	IDYShaderAnalyzer

	// Topic: Methods

	_ProcessLineListForFileCostMapForDebugInfoAndCostForAddrAndDrawIndexAndTargetIndexWithDefaultDisassemblyInfoWithALUInstructionType(list unsafe.Pointer, map_ unsafe.Pointer, info unsafe.Pointer, cost float64, addr uint32, index uint32, index2 int32, info2 *LineDisassemblyInfo, type_ bool)
	_calculatePerDrawCallCostWithSampleDataTargetIndex(data objectivec.IObject, index int32) objectivec.IObject
	_calculatePerDrawCallWithGRCSampleDataTargetIndex(data objectivec.IObject, index int32) objectivec.IObject
	_calculatePerLineCostWithSampleDataBinaryTargetIndexWithKeyWithShaderSourcePathWithALUBlocks(data objectivec.IObject, binary objectivec.IObject, index int32, key objectivec.IObject, path objectivec.IObject, aLUBlocks unsafe.Pointer) objectivec.IObject
	_calculatePerLineCostWithSampleDataBinaryTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData(data objectivec.IObject, binary objectivec.IObject, index int32, segment objectivec.IObject, key objectivec.IObject, path objectivec.IObject, master uint32, data2 objectivec.IObject) objectivec.IObject
	_createPerFileCostDictionaryWithLineOffset(with unsafe.Pointer, offset uint32) objectivec.IObject
	_createPerLineCostDictionaryWithLineOffset(with unsafe.Pointer, offset uint32) objectivec.IObject
	_latencyAdjustmentFactorWithLimiterDataForDrawForDataMaster(draw objectivec.IObject, master uint32) float64
	_latencyAdjustmentFactorWithLimiterDataForDrawForDataMasterForLimiterType(draw objectivec.IObject, master uint32, type_ objectivec.IObject) float64
	_processPerLineCostDataForLineTableWithFileCostWithDebugInfoAndAllDrawCostWithKeyWithShaderSourcePathWithDrawCost(table unsafe.Pointer, cost unsafe.Pointer, info unsafe.Pointer, cost2 float64, key objectivec.IObject, path objectivec.IObject, cost3 unsafe.Pointer) objectivec.IObject
	_waitLatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster(draw objectivec.IObject, master uint32) float64
	AnalyzeBinaryUscSamplesTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData(binary objectivec.IObject, samples objectivec.IObject, index int32, segment objectivec.IObject, key objectivec.IObject, path objectivec.IObject, master uint32, data objectivec.IObject) objectivec.IObject
	AnalyzedBinaryProcessedUscSamplesTargetIndexWithKeyWithShaderSourcePath(binary objectivec.IObject, samples objectivec.IObject, index int32, key objectivec.IObject, path objectivec.IObject) objectivec.IObject
	AnalyzedBinaryProcessedUscSamplesTargetIndexWithKeyWithShaderSourcePathWithALUBlocks(binary objectivec.IObject, samples objectivec.IObject, index int32, key objectivec.IObject, path objectivec.IObject, aLUBlocks unsafe.Pointer) objectivec.IObject
	PlatformShaderAnalyzer() objectivec.IObject
	SetupForAnalysis()
	InitWithDelegate(delegate objectivec.IObject) MTLToolsShaderProfilerDYShaderAnalyzerNextGPU
}

// Init initializes the instance.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) Init() MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	rv := objc.SendIfResponds[MTLToolsShaderProfilerDYShaderAnalyzerNextGPU](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) Autorelease() MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	rv := objc.SendIfResponds[MTLToolsShaderProfilerDYShaderAnalyzerNextGPU](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLToolsShaderProfilerDYShaderAnalyzerNextGPU creates a new MTLToolsShaderProfilerDYShaderAnalyzerNextGPU instance.
func NewMTLToolsShaderProfilerDYShaderAnalyzerNextGPU() MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	class := getMTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass()
	rv := objc.SendIfResponds[MTLToolsShaderProfilerDYShaderAnalyzerNextGPU](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMTLToolsShaderProfilerDYShaderAnalyzerNextGPUWithDelegate(delegate objectivec.IObject) MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	instance := getMTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDelegate:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MTLToolsShaderProfilerDYShaderAnalyzerNextGPU{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDelegate:"), delegate)
	return MTLToolsShaderProfilerDYShaderAnalyzerNextGPUFromID(rv)
}

func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) _ProcessLineListForFileCostMapForDebugInfoAndCostForAddrAndDrawIndexAndTargetIndexWithDefaultDisassemblyInfoWithALUInstructionType(list unsafe.Pointer, map_ unsafe.Pointer, info unsafe.Pointer, cost float64, addr uint32, index uint32, index2 int32, info2 *LineDisassemblyInfo, type_ bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_ProcessLineList:forFileCostMap:forDebugInfo:andCost:forAddr:andDrawIndex:andTargetIndex:withDefaultDisassemblyInfo:withALUInstructionType:"), list, map_, info, cost, addr, index, index2, unsafe.Pointer(info2), type_)
}

// ProcessLineListForFileCostMapForDebugInfoAndCostForAddrAndDrawIndexAndTargetIndexWithDefaultDisassemblyInfoWithALUInstructionType is an exported wrapper for the private method _ProcessLineListForFileCostMapForDebugInfoAndCostForAddrAndDrawIndexAndTargetIndexWithDefaultDisassemblyInfoWithALUInstructionType.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) ProcessLineListForFileCostMapForDebugInfoAndCostForAddrAndDrawIndexAndTargetIndexWithDefaultDisassemblyInfoWithALUInstructionType(list unsafe.Pointer, map_ unsafe.Pointer, info unsafe.Pointer, cost float64, addr uint32, index uint32, index2 int32, info2 *LineDisassemblyInfo, type_ bool) error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_ProcessLineList:forFileCostMap:forDebugInfo:andCost:forAddr:andDrawIndex:andTargetIndex:withDefaultDisassemblyInfo:withALUInstructionType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ProcessLineList:forFileCostMap:forDebugInfo:andCost:forAddr:andDrawIndex:andTargetIndex:withDefaultDisassemblyInfo:withALUInstructionType:"}
		return err
	}
	m._ProcessLineListForFileCostMapForDebugInfoAndCostForAddrAndDrawIndexAndTargetIndexWithDefaultDisassemblyInfoWithALUInstructionType(list, map_, info, cost, addr, index, index2, info2, type_)
	return nil
}

// CanProcessLineListForFileCostMapForDebugInfoAndCostForAddrAndDrawIndexAndTargetIndexWithDefaultDisassemblyInfoWithALUInstructionType reports whether the receiver responds to the private selector _ProcessLineList:forFileCostMap:forDebugInfo:andCost:forAddr:andDrawIndex:andTargetIndex:withDefaultDisassemblyInfo:withALUInstructionType:.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CanProcessLineListForFileCostMapForDebugInfoAndCostForAddrAndDrawIndexAndTargetIndexWithDefaultDisassemblyInfoWithALUInstructionType() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_ProcessLineList:forFileCostMap:forDebugInfo:andCost:forAddr:andDrawIndex:andTargetIndex:withDefaultDisassemblyInfo:withALUInstructionType:"))
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) _calculatePerDrawCallCostWithSampleDataTargetIndex(data objectivec.IObject, index int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_calculatePerDrawCallCostWithSampleData:targetIndex:"), data, index)
	return objectivec.Object{ID: rv}
}

// CalculatePerDrawCallCostWithSampleDataTargetIndex is an exported wrapper for the private method _calculatePerDrawCallCostWithSampleDataTargetIndex.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CalculatePerDrawCallCostWithSampleDataTargetIndex(data objectivec.IObject, index int32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_calculatePerDrawCallCostWithSampleData:targetIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculatePerDrawCallCostWithSampleData:targetIndex:"}
		return nil, err
	}
	return m._calculatePerDrawCallCostWithSampleDataTargetIndex(data, index), nil
}

// CanCalculatePerDrawCallCostWithSampleDataTargetIndex reports whether the receiver responds to the private selector _calculatePerDrawCallCostWithSampleData:targetIndex:.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CanCalculatePerDrawCallCostWithSampleDataTargetIndex() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_calculatePerDrawCallCostWithSampleData:targetIndex:"))
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) _calculatePerDrawCallWithGRCSampleDataTargetIndex(data objectivec.IObject, index int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_calculatePerDrawCallWithGRCSampleData:targetIndex:"), data, index)
	return objectivec.Object{ID: rv}
}

// CalculatePerDrawCallWithGRCSampleDataTargetIndex is an exported wrapper for the private method _calculatePerDrawCallWithGRCSampleDataTargetIndex.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CalculatePerDrawCallWithGRCSampleDataTargetIndex(data objectivec.IObject, index int32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_calculatePerDrawCallWithGRCSampleData:targetIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculatePerDrawCallWithGRCSampleData:targetIndex:"}
		return nil, err
	}
	return m._calculatePerDrawCallWithGRCSampleDataTargetIndex(data, index), nil
}

// CanCalculatePerDrawCallWithGRCSampleDataTargetIndex reports whether the receiver responds to the private selector _calculatePerDrawCallWithGRCSampleData:targetIndex:.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CanCalculatePerDrawCallWithGRCSampleDataTargetIndex() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_calculatePerDrawCallWithGRCSampleData:targetIndex:"))
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) _calculatePerLineCostWithSampleDataBinaryTargetIndexWithKeyWithShaderSourcePathWithALUBlocks(data objectivec.IObject, binary objectivec.IObject, index int32, key objectivec.IObject, path objectivec.IObject, aLUBlocks unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_calculatePerLineCostWithSampleData:binary:targetIndex:withKey:withShaderSourcePath:withALUBlocks:"), data, binary, index, key, path, aLUBlocks)
	return objectivec.Object{ID: rv}
}

// CalculatePerLineCostWithSampleDataBinaryTargetIndexWithKeyWithShaderSourcePathWithALUBlocks is an exported wrapper for the private method _calculatePerLineCostWithSampleDataBinaryTargetIndexWithKeyWithShaderSourcePathWithALUBlocks.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CalculatePerLineCostWithSampleDataBinaryTargetIndexWithKeyWithShaderSourcePathWithALUBlocks(data objectivec.IObject, binary objectivec.IObject, index int32, key objectivec.IObject, path objectivec.IObject, aLUBlocks unsafe.Pointer) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_calculatePerLineCostWithSampleData:binary:targetIndex:withKey:withShaderSourcePath:withALUBlocks:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculatePerLineCostWithSampleData:binary:targetIndex:withKey:withShaderSourcePath:withALUBlocks:"}
		return nil, err
	}
	return m._calculatePerLineCostWithSampleDataBinaryTargetIndexWithKeyWithShaderSourcePathWithALUBlocks(data, binary, index, key, path, aLUBlocks), nil
}

// CanCalculatePerLineCostWithSampleDataBinaryTargetIndexWithKeyWithShaderSourcePathWithALUBlocks reports whether the receiver responds to the private selector _calculatePerLineCostWithSampleData:binary:targetIndex:withKey:withShaderSourcePath:withALUBlocks:.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CanCalculatePerLineCostWithSampleDataBinaryTargetIndexWithKeyWithShaderSourcePathWithALUBlocks() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_calculatePerLineCostWithSampleData:binary:targetIndex:withKey:withShaderSourcePath:withALUBlocks:"))
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) _calculatePerLineCostWithSampleDataBinaryTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData(data objectivec.IObject, binary objectivec.IObject, index int32, segment objectivec.IObject, key objectivec.IObject, path objectivec.IObject, master uint32, data2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_calculatePerLineCostWithSampleData:binary:targetIndex:withTextSegment:withKey:withShaderSourcePath:forDataMaster:withPerDrawLimiterData:"), data, binary, index, segment, key, path, master, data2)
	return objectivec.Object{ID: rv}
}

// CalculatePerLineCostWithSampleDataBinaryTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData is an exported wrapper for the private method _calculatePerLineCostWithSampleDataBinaryTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CalculatePerLineCostWithSampleDataBinaryTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData(data objectivec.IObject, binary objectivec.IObject, index int32, segment objectivec.IObject, key objectivec.IObject, path objectivec.IObject, master uint32, data2 objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_calculatePerLineCostWithSampleData:binary:targetIndex:withTextSegment:withKey:withShaderSourcePath:forDataMaster:withPerDrawLimiterData:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_calculatePerLineCostWithSampleData:binary:targetIndex:withTextSegment:withKey:withShaderSourcePath:forDataMaster:withPerDrawLimiterData:"}
		return nil, err
	}
	return m._calculatePerLineCostWithSampleDataBinaryTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData(data, binary, index, segment, key, path, master, data2), nil
}

// CanCalculatePerLineCostWithSampleDataBinaryTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData reports whether the receiver responds to the private selector _calculatePerLineCostWithSampleData:binary:targetIndex:withTextSegment:withKey:withShaderSourcePath:forDataMaster:withPerDrawLimiterData:.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CanCalculatePerLineCostWithSampleDataBinaryTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_calculatePerLineCostWithSampleData:binary:targetIndex:withTextSegment:withKey:withShaderSourcePath:forDataMaster:withPerDrawLimiterData:"))
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) _createPerFileCostDictionaryWithLineOffset(with unsafe.Pointer, offset uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_createPerFileCostDictionaryWith:lineOffset:"), with, offset)
	return objectivec.Object{ID: rv}
}

// CreatePerFileCostDictionaryWithLineOffset is an exported wrapper for the private method _createPerFileCostDictionaryWithLineOffset.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CreatePerFileCostDictionaryWithLineOffset(with unsafe.Pointer, offset uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_createPerFileCostDictionaryWith:lineOffset:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createPerFileCostDictionaryWith:lineOffset:"}
		return nil, err
	}
	return m._createPerFileCostDictionaryWithLineOffset(with, offset), nil
}

// CanCreatePerFileCostDictionaryWithLineOffset reports whether the receiver responds to the private selector _createPerFileCostDictionaryWith:lineOffset:.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CanCreatePerFileCostDictionaryWithLineOffset() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_createPerFileCostDictionaryWith:lineOffset:"))
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) _createPerLineCostDictionaryWithLineOffset(with unsafe.Pointer, offset uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_createPerLineCostDictionaryWith:lineOffset:"), with, offset)
	return objectivec.Object{ID: rv}
}

// CreatePerLineCostDictionaryWithLineOffset is an exported wrapper for the private method _createPerLineCostDictionaryWithLineOffset.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CreatePerLineCostDictionaryWithLineOffset(with unsafe.Pointer, offset uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_createPerLineCostDictionaryWith:lineOffset:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_createPerLineCostDictionaryWith:lineOffset:"}
		return nil, err
	}
	return m._createPerLineCostDictionaryWithLineOffset(with, offset), nil
}

// CanCreatePerLineCostDictionaryWithLineOffset reports whether the receiver responds to the private selector _createPerLineCostDictionaryWith:lineOffset:.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CanCreatePerLineCostDictionaryWithLineOffset() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_createPerLineCostDictionaryWith:lineOffset:"))
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) _latencyAdjustmentFactorWithLimiterDataForDrawForDataMaster(draw objectivec.IObject, master uint32) float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("_latencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:"), draw, master)
	return rv
}

// LatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster is an exported wrapper for the private method _latencyAdjustmentFactorWithLimiterDataForDrawForDataMaster.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) LatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster(draw objectivec.IObject, master uint32) (float64, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_latencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_latencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:"}
		return 0.0, err
	}
	return m._latencyAdjustmentFactorWithLimiterDataForDrawForDataMaster(draw, master), nil
}

// CanLatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster reports whether the receiver responds to the private selector _latencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CanLatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_latencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:"))
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) _latencyAdjustmentFactorWithLimiterDataForDrawForDataMasterForLimiterType(draw objectivec.IObject, master uint32, type_ objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("_latencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:forLimiterType:"), draw, master, type_)
	return rv
}

// LatencyAdjustmentFactorWithLimiterDataForDrawForDataMasterForLimiterType is an exported wrapper for the private method _latencyAdjustmentFactorWithLimiterDataForDrawForDataMasterForLimiterType.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) LatencyAdjustmentFactorWithLimiterDataForDrawForDataMasterForLimiterType(draw objectivec.IObject, master uint32, type_ objectivec.IObject) (float64, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_latencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:forLimiterType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_latencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:forLimiterType:"}
		return 0.0, err
	}
	return m._latencyAdjustmentFactorWithLimiterDataForDrawForDataMasterForLimiterType(draw, master, type_), nil
}

// CanLatencyAdjustmentFactorWithLimiterDataForDrawForDataMasterForLimiterType reports whether the receiver responds to the private selector _latencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:forLimiterType:.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CanLatencyAdjustmentFactorWithLimiterDataForDrawForDataMasterForLimiterType() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_latencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:forLimiterType:"))
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) _processPerLineCostDataForLineTableWithFileCostWithDebugInfoAndAllDrawCostWithKeyWithShaderSourcePathWithDrawCost(table unsafe.Pointer, cost unsafe.Pointer, info unsafe.Pointer, cost2 float64, key objectivec.IObject, path objectivec.IObject, cost3 unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_processPerLineCostDataForLineTable:withFileCost:withDebugInfo:andAllDrawCost:withKey:withShaderSourcePath:withDrawCost:"), table, cost, info, cost2, key, path, cost3)
	return objectivec.Object{ID: rv}
}

// ProcessPerLineCostDataForLineTableWithFileCostWithDebugInfoAndAllDrawCostWithKeyWithShaderSourcePathWithDrawCost is an exported wrapper for the private method _processPerLineCostDataForLineTableWithFileCostWithDebugInfoAndAllDrawCostWithKeyWithShaderSourcePathWithDrawCost.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) ProcessPerLineCostDataForLineTableWithFileCostWithDebugInfoAndAllDrawCostWithKeyWithShaderSourcePathWithDrawCost(table unsafe.Pointer, cost unsafe.Pointer, info unsafe.Pointer, cost2 float64, key objectivec.IObject, path objectivec.IObject, cost3 unsafe.Pointer) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_processPerLineCostDataForLineTable:withFileCost:withDebugInfo:andAllDrawCost:withKey:withShaderSourcePath:withDrawCost:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_processPerLineCostDataForLineTable:withFileCost:withDebugInfo:andAllDrawCost:withKey:withShaderSourcePath:withDrawCost:"}
		return nil, err
	}
	return m._processPerLineCostDataForLineTableWithFileCostWithDebugInfoAndAllDrawCostWithKeyWithShaderSourcePathWithDrawCost(table, cost, info, cost2, key, path, cost3), nil
}

// CanProcessPerLineCostDataForLineTableWithFileCostWithDebugInfoAndAllDrawCostWithKeyWithShaderSourcePathWithDrawCost reports whether the receiver responds to the private selector _processPerLineCostDataForLineTable:withFileCost:withDebugInfo:andAllDrawCost:withKey:withShaderSourcePath:withDrawCost:.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CanProcessPerLineCostDataForLineTableWithFileCostWithDebugInfoAndAllDrawCostWithKeyWithShaderSourcePathWithDrawCost() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_processPerLineCostDataForLineTable:withFileCost:withDebugInfo:andAllDrawCost:withKey:withShaderSourcePath:withDrawCost:"))
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) _waitLatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster(draw objectivec.IObject, master uint32) float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("_waitLatencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:"), draw, master)
	return rv
}

// WaitLatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster is an exported wrapper for the private method _waitLatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) WaitLatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster(draw objectivec.IObject, master uint32) (float64, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_waitLatencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_waitLatencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:"}
		return 0.0, err
	}
	return m._waitLatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster(draw, master), nil
}

// CanWaitLatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster reports whether the receiver responds to the private selector _waitLatencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) CanWaitLatencyAdjustmentFactorWithLimiterDataForDrawForDataMaster() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_waitLatencyAdjustmentFactorWithLimiterDataForDraw:forDataMaster:"))
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) AnalyzeBinaryUscSamplesTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData(binary objectivec.IObject, samples objectivec.IObject, index int32, segment objectivec.IObject, key objectivec.IObject, path objectivec.IObject, master uint32, data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("analyzeBinary:uscSamples:targetIndex:withTextSegment:withKey:withShaderSourcePath:forDataMaster:withPerDrawLimiterData:"), binary, samples, index, segment, key, path, master, data)
	return objectivec.Object{ID: rv}
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) AnalyzedBinaryProcessedUscSamplesTargetIndexWithKeyWithShaderSourcePath(binary objectivec.IObject, samples objectivec.IObject, index int32, key objectivec.IObject, path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("analyzedBinary:processedUscSamples:targetIndex:withKey:withShaderSourcePath:"), binary, samples, index, key, path)
	return objectivec.Object{ID: rv}
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) AnalyzedBinaryProcessedUscSamplesTargetIndexWithKeyWithShaderSourcePathWithALUBlocks(binary objectivec.IObject, samples objectivec.IObject, index int32, key objectivec.IObject, path objectivec.IObject, aLUBlocks unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("analyzedBinary:processedUscSamples:targetIndex:withKey:withShaderSourcePath:withALUBlocks:"), binary, samples, index, key, path, aLUBlocks)
	return objectivec.Object{ID: rv}
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) PlatformShaderAnalyzer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("platformShaderAnalyzer"))
	return objectivec.Object{ID: rv}
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) SetupForAnalysis() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setupForAnalysis"))
}
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) InitWithDelegate(delegate objectivec.IObject) MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	rv := objc.SendIfResponds[MTLToolsShaderProfilerDYShaderAnalyzerNextGPU](m.ID, objc.Sel("initWithDelegate:"), delegate)
	return rv
}

func (_MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass) IsDisassemblerAvailable() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass.class), objc.Sel("isDisassemblerAvailable"))
	return rv
}
func (_MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass) SupportRendererType(type_ int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass.class), objc.Sel("supportRendererType:"), type_)
	return rv
}
