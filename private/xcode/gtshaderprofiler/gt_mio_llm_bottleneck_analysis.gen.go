// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMioLLMBottleneckAnalysis] class.
var (
	_GTMioLLMBottleneckAnalysisClass     GTMioLLMBottleneckAnalysisClass
	_GTMioLLMBottleneckAnalysisClassOnce sync.Once
)

func getGTMioLLMBottleneckAnalysisClass() GTMioLLMBottleneckAnalysisClass {
	_GTMioLLMBottleneckAnalysisClassOnce.Do(func() {
		_GTMioLLMBottleneckAnalysisClass = GTMioLLMBottleneckAnalysisClass{class: objc.GetClass("GTMioLLMBottleneckAnalysis")}
	})
	return _GTMioLLMBottleneckAnalysisClass
}

// GetGTMioLLMBottleneckAnalysisClass returns the class object for GTMioLLMBottleneckAnalysis.
func GetGTMioLLMBottleneckAnalysisClass() GTMioLLMBottleneckAnalysisClass {
	return getGTMioLLMBottleneckAnalysisClass()
}

type GTMioLLMBottleneckAnalysisClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMioLLMBottleneckAnalysisClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMioLLMBottleneckAnalysisClass) Alloc() GTMioLLMBottleneckAnalysis {
	rv := objc.SendIfResponds[GTMioLLMBottleneckAnalysis](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMioLLMBottleneckAnalysis.GenerateBottlenecksForTimeRangesMaxNumBottlenecks]
//   - [GTMioLLMBottleneckAnalysis.GenerateBottlenecksForTimelineEncoders]
//   - [GTMioLLMBottleneckAnalysis.GenerateBottlenecksForUSCTimeRangesUscIndexMaxNumBottlenecks]
//   - [GTMioLLMBottleneckAnalysis.GetHelper]
//   - [GTMioLLMBottleneckAnalysis.SystemPrompt]
//   - [GTMioLLMBottleneckAnalysis.TraceData]
//   - [GTMioLLMBottleneckAnalysis.InitWithTraceData]
type GTMioLLMBottleneckAnalysis struct {
	objectivec.Object
}

// GTMioLLMBottleneckAnalysisFromID constructs a [GTMioLLMBottleneckAnalysis] from an objc.ID.
func GTMioLLMBottleneckAnalysisFromID(id objc.ID) GTMioLLMBottleneckAnalysis {
	return GTMioLLMBottleneckAnalysis{objectivec.Object{ID: id}}
}

// Ensure GTMioLLMBottleneckAnalysis implements IGTMioLLMBottleneckAnalysis.
var _ IGTMioLLMBottleneckAnalysis = GTMioLLMBottleneckAnalysis{}

// An interface definition for the [GTMioLLMBottleneckAnalysis] class.
//
// # Methods
//
//   - [IGTMioLLMBottleneckAnalysis.GenerateBottlenecksForTimeRangesMaxNumBottlenecks]
//   - [IGTMioLLMBottleneckAnalysis.GenerateBottlenecksForTimelineEncoders]
//   - [IGTMioLLMBottleneckAnalysis.GenerateBottlenecksForUSCTimeRangesUscIndexMaxNumBottlenecks]
//   - [IGTMioLLMBottleneckAnalysis.GetHelper]
//   - [IGTMioLLMBottleneckAnalysis.SystemPrompt]
//   - [IGTMioLLMBottleneckAnalysis.TraceData]
//   - [IGTMioLLMBottleneckAnalysis.InitWithTraceData]
type IGTMioLLMBottleneckAnalysis interface {
	objectivec.IObject

	// Topic: Methods

	GenerateBottlenecksForTimeRangesMaxNumBottlenecks(ranges objectivec.IObject, bottlenecks uint64) objectivec.IObject
	GenerateBottlenecksForTimelineEncoders(encoders float64) objectivec.IObject
	GenerateBottlenecksForUSCTimeRangesUscIndexMaxNumBottlenecks(ranges objectivec.IObject, index uint32, bottlenecks uint64) objectivec.IObject
	GetHelper() unsafe.Pointer
	SystemPrompt() objectivec.IObject
	TraceData() unsafe.Pointer
	InitWithTraceData(data objectivec.IObject) GTMioLLMBottleneckAnalysis
}

// Init initializes the instance.
func (g GTMioLLMBottleneckAnalysis) Init() GTMioLLMBottleneckAnalysis {
	rv := objc.SendIfResponds[GTMioLLMBottleneckAnalysis](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMioLLMBottleneckAnalysis) Autorelease() GTMioLLMBottleneckAnalysis {
	rv := objc.SendIfResponds[GTMioLLMBottleneckAnalysis](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMioLLMBottleneckAnalysis creates a new GTMioLLMBottleneckAnalysis instance.
func NewGTMioLLMBottleneckAnalysis() GTMioLLMBottleneckAnalysis {
	class := getGTMioLLMBottleneckAnalysisClass()
	rv := objc.SendIfResponds[GTMioLLMBottleneckAnalysis](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMioLLMBottleneckAnalysisWithTraceData(data objectivec.IObject) GTMioLLMBottleneckAnalysis {
	instance := getGTMioLLMBottleneckAnalysisClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTraceData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMioLLMBottleneckAnalysis{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTraceData:"), data)
	return GTMioLLMBottleneckAnalysisFromID(rv)
}

func (g GTMioLLMBottleneckAnalysis) GenerateBottlenecksForTimeRangesMaxNumBottlenecks(ranges objectivec.IObject, bottlenecks uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("generateBottlenecksForTimeRanges:maxNumBottlenecks:"), ranges, bottlenecks)
	return objectivec.Object{ID: rv}
}
func (g GTMioLLMBottleneckAnalysis) GenerateBottlenecksForTimelineEncoders(encoders float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("generateBottlenecksForTimelineEncoders:"), encoders)
	return objectivec.Object{ID: rv}
}
func (g GTMioLLMBottleneckAnalysis) GenerateBottlenecksForUSCTimeRangesUscIndexMaxNumBottlenecks(ranges objectivec.IObject, index uint32, bottlenecks uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("generateBottlenecksForUSCTimeRanges:uscIndex:maxNumBottlenecks:"), ranges, index, bottlenecks)
	return objectivec.Object{ID: rv}
}
func (g GTMioLLMBottleneckAnalysis) GetHelper() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("getHelper"))
	return rv
}
func (g GTMioLLMBottleneckAnalysis) SystemPrompt() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("systemPrompt"))
	return objectivec.Object{ID: rv}
}
func (g GTMioLLMBottleneckAnalysis) InitWithTraceData(data objectivec.IObject) GTMioLLMBottleneckAnalysis {
	rv := objc.SendIfResponds[GTMioLLMBottleneckAnalysis](g.ID, objc.Sel("initWithTraceData:"), data)
	return rv
}

func (g GTMioLLMBottleneckAnalysis) TraceData() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("traceData"))
	return rv
}
