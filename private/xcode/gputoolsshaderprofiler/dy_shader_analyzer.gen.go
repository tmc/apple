// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderAnalyzer] class.
var (
	_DYShaderAnalyzerClass     DYShaderAnalyzerClass
	_DYShaderAnalyzerClassOnce sync.Once
)

func getDYShaderAnalyzerClass() DYShaderAnalyzerClass {
	_DYShaderAnalyzerClassOnce.Do(func() {
		_DYShaderAnalyzerClass = DYShaderAnalyzerClass{class: objc.GetClass("DYShaderAnalyzer")}
	})
	return _DYShaderAnalyzerClass
}

// GetDYShaderAnalyzerClass returns the class object for DYShaderAnalyzer.
func GetDYShaderAnalyzerClass() DYShaderAnalyzerClass {
	return getDYShaderAnalyzerClass()
}

type DYShaderAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderAnalyzerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderAnalyzerClass) Alloc() DYShaderAnalyzer {
	rv := objc.SendIfResponds[DYShaderAnalyzer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYShaderAnalyzer.AnalyzeBinaryUscSamplesTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData]
//   - [DYShaderAnalyzer.AnalyzeFragmentBinaryUscSamplesTargetIndex]
//   - [DYShaderAnalyzer.AnalyzeVertexBinaryUscSamplesTargetIndex]
//   - [DYShaderAnalyzer.AnalyzedBinaryProcessedUscSamplesTargetIndexWithKeyWithShaderSourcePath]
//   - [DYShaderAnalyzer.DisassembleBinary]
//   - [DYShaderAnalyzer.PlatformShaderAnalyzer]
//   - [DYShaderAnalyzer.SetupForAnalysis]
//   - [DYShaderAnalyzer.InitWithDelegate]
type DYShaderAnalyzer struct {
	objectivec.Object
}

// DYShaderAnalyzerFromID constructs a [DYShaderAnalyzer] from an objc.ID.
func DYShaderAnalyzerFromID(id objc.ID) DYShaderAnalyzer {
	return DYShaderAnalyzer{objectivec.Object{ID: id}}
}

// Ensure DYShaderAnalyzer implements IDYShaderAnalyzer.
var _ IDYShaderAnalyzer = DYShaderAnalyzer{}

// An interface definition for the [DYShaderAnalyzer] class.
//
// # Methods
//
//   - [IDYShaderAnalyzer.AnalyzeBinaryUscSamplesTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData]
//   - [IDYShaderAnalyzer.AnalyzeFragmentBinaryUscSamplesTargetIndex]
//   - [IDYShaderAnalyzer.AnalyzeVertexBinaryUscSamplesTargetIndex]
//   - [IDYShaderAnalyzer.AnalyzedBinaryProcessedUscSamplesTargetIndexWithKeyWithShaderSourcePath]
//   - [IDYShaderAnalyzer.DisassembleBinary]
//   - [IDYShaderAnalyzer.PlatformShaderAnalyzer]
//   - [IDYShaderAnalyzer.SetupForAnalysis]
//   - [IDYShaderAnalyzer.InitWithDelegate]
type IDYShaderAnalyzer interface {
	objectivec.IObject

	// Topic: Methods

	AnalyzeBinaryUscSamplesTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData(binary objectivec.IObject, samples objectivec.IObject, index int32, segment objectivec.IObject, key objectivec.IObject, path objectivec.IObject, master uint32, data objectivec.IObject) objectivec.IObject
	AnalyzeFragmentBinaryUscSamplesTargetIndex(binary objectivec.IObject, samples objectivec.IObject, index int32) objectivec.IObject
	AnalyzeVertexBinaryUscSamplesTargetIndex(binary objectivec.IObject, samples objectivec.IObject, index int32) objectivec.IObject
	AnalyzedBinaryProcessedUscSamplesTargetIndexWithKeyWithShaderSourcePath(binary objectivec.IObject, samples objectivec.IObject, index int32, key objectivec.IObject, path objectivec.IObject) objectivec.IObject
	DisassembleBinary(binary objectivec.IObject) objectivec.IObject
	PlatformShaderAnalyzer() objectivec.IObject
	SetupForAnalysis()
	InitWithDelegate(delegate objectivec.IObject) DYShaderAnalyzer
}

// Init initializes the instance.
func (d DYShaderAnalyzer) Init() DYShaderAnalyzer {
	rv := objc.SendIfResponds[DYShaderAnalyzer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderAnalyzer) Autorelease() DYShaderAnalyzer {
	rv := objc.SendIfResponds[DYShaderAnalyzer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderAnalyzer creates a new DYShaderAnalyzer instance.
func NewDYShaderAnalyzer() DYShaderAnalyzer {
	class := getDYShaderAnalyzerClass()
	rv := objc.SendIfResponds[DYShaderAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYShaderAnalyzerWithDelegate(delegate objectivec.IObject) DYShaderAnalyzer {
	instance := getDYShaderAnalyzerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDelegate:"), delegate)
	return DYShaderAnalyzerFromID(rv)
}

func (d DYShaderAnalyzer) AnalyzeBinaryUscSamplesTargetIndexWithTextSegmentWithKeyWithShaderSourcePathForDataMasterWithPerDrawLimiterData(binary objectivec.IObject, samples objectivec.IObject, index int32, segment objectivec.IObject, key objectivec.IObject, path objectivec.IObject, master uint32, data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("analyzeBinary:uscSamples:targetIndex:withTextSegment:withKey:withShaderSourcePath:forDataMaster:withPerDrawLimiterData:"), binary, samples, index, segment, key, path, master, data)
	return objectivec.Object{ID: rv}
}
func (d DYShaderAnalyzer) AnalyzeFragmentBinaryUscSamplesTargetIndex(binary objectivec.IObject, samples objectivec.IObject, index int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("analyzeFragmentBinary:uscSamples:targetIndex:"), binary, samples, index)
	return objectivec.Object{ID: rv}
}
func (d DYShaderAnalyzer) AnalyzeVertexBinaryUscSamplesTargetIndex(binary objectivec.IObject, samples objectivec.IObject, index int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("analyzeVertexBinary:uscSamples:targetIndex:"), binary, samples, index)
	return objectivec.Object{ID: rv}
}
func (d DYShaderAnalyzer) AnalyzedBinaryProcessedUscSamplesTargetIndexWithKeyWithShaderSourcePath(binary objectivec.IObject, samples objectivec.IObject, index int32, key objectivec.IObject, path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("analyzedBinary:processedUscSamples:targetIndex:withKey:withShaderSourcePath:"), binary, samples, index, key, path)
	return objectivec.Object{ID: rv}
}
func (d DYShaderAnalyzer) DisassembleBinary(binary objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("disassembleBinary:"), binary)
	return objectivec.Object{ID: rv}
}
func (d DYShaderAnalyzer) PlatformShaderAnalyzer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("platformShaderAnalyzer"))
	return objectivec.Object{ID: rv}
}
func (d DYShaderAnalyzer) SetupForAnalysis() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setupForAnalysis"))
}
func (d DYShaderAnalyzer) InitWithDelegate(delegate objectivec.IObject) DYShaderAnalyzer {
	rv := objc.SendIfResponds[DYShaderAnalyzer](d.ID, objc.Sel("initWithDelegate:"), delegate)
	return rv
}

func (_DYShaderAnalyzerClass DYShaderAnalyzerClass) IsDisassemblerAvailable() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderAnalyzerClass.class), objc.Sel("isDisassemblerAvailable"))
	return rv
}
func (_DYShaderAnalyzerClass DYShaderAnalyzerClass) SupportRendererType(type_ int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderAnalyzerClass.class), objc.Sel("supportRendererType:"), type_)
	return rv
}
