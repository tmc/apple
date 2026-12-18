// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCAMetalLayerFrameStatsShaderCompiler] class.
var (
	_SSCAMetalLayerFrameStatsShaderCompilerClass     SSCAMetalLayerFrameStatsShaderCompilerClass
	_SSCAMetalLayerFrameStatsShaderCompilerClassOnce sync.Once
)

func getSSCAMetalLayerFrameStatsShaderCompilerClass() SSCAMetalLayerFrameStatsShaderCompilerClass {
	_SSCAMetalLayerFrameStatsShaderCompilerClassOnce.Do(func() {
		_SSCAMetalLayerFrameStatsShaderCompilerClass = SSCAMetalLayerFrameStatsShaderCompilerClass{class: objc.GetClass("SSCAMetalLayerFrameStatsShaderCompiler")}
	})
	return _SSCAMetalLayerFrameStatsShaderCompilerClass
}

// GetSSCAMetalLayerFrameStatsShaderCompilerClass returns the class object for SSCAMetalLayerFrameStatsShaderCompiler.
func GetSSCAMetalLayerFrameStatsShaderCompilerClass() SSCAMetalLayerFrameStatsShaderCompilerClass {
	return getSSCAMetalLayerFrameStatsShaderCompilerClass()
}

type SSCAMetalLayerFrameStatsShaderCompilerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCAMetalLayerFrameStatsShaderCompilerClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCAMetalLayerFrameStatsShaderCompilerClass) Alloc() SSCAMetalLayerFrameStatsShaderCompiler {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStatsShaderCompiler](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCAMetalLayerFrameStatsShaderCompiler.AddStats]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.CachedShaderCompilations]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.DictionaryRepresentation]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.JsonDescription]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.PipelineStates]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.ShaderCompilationTimeSeconds]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.ShaderCompilations]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.TotalCachedShaderCompilations]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.TotalPipelineStates]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.TotalShaderCompilationTimeSeconds]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.TotalShaderCompilations]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.InitWithPipelineStatesShaderCompilationsCachedShaderCompilationsShaderCompilationTimeTotalPipelineStatesTotalShaderCompilationsTotalCachedShaderCompilationsTotalShaderCompilationTime]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.InitWithSignpostInterval]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.DebugDescription]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.Description]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.Hash]
//   - [SSCAMetalLayerFrameStatsShaderCompiler.Superclass]
type SSCAMetalLayerFrameStatsShaderCompiler struct {
	objectivec.Object
}

// SSCAMetalLayerFrameStatsShaderCompilerFromID constructs a [SSCAMetalLayerFrameStatsShaderCompiler] from an objc.ID.
func SSCAMetalLayerFrameStatsShaderCompilerFromID(id objc.ID) SSCAMetalLayerFrameStatsShaderCompiler {
	return SSCAMetalLayerFrameStatsShaderCompiler{objectivec.Object{ID: id}}
}

// Ensure SSCAMetalLayerFrameStatsShaderCompiler implements ISSCAMetalLayerFrameStatsShaderCompiler.
var _ ISSCAMetalLayerFrameStatsShaderCompiler = SSCAMetalLayerFrameStatsShaderCompiler{}

// An interface definition for the [SSCAMetalLayerFrameStatsShaderCompiler] class.
//
// # Methods
//
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.AddStats]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.CachedShaderCompilations]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.DictionaryRepresentation]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.JsonDescription]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.PipelineStates]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.ShaderCompilationTimeSeconds]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.ShaderCompilations]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.TotalCachedShaderCompilations]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.TotalPipelineStates]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.TotalShaderCompilationTimeSeconds]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.TotalShaderCompilations]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.InitWithPipelineStatesShaderCompilationsCachedShaderCompilationsShaderCompilationTimeTotalPipelineStatesTotalShaderCompilationsTotalCachedShaderCompilationsTotalShaderCompilationTime]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.InitWithSignpostInterval]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.DebugDescription]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.Description]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.Hash]
//   - [ISSCAMetalLayerFrameStatsShaderCompiler.Superclass]
type ISSCAMetalLayerFrameStatsShaderCompiler interface {
	objectivec.IObject

	// Topic: Methods

	AddStats(stats objectivec.IObject)
	CachedShaderCompilations() uint64
	DictionaryRepresentation() objectivec.IObject
	JsonDescription(description uint64) objectivec.IObject
	PipelineStates() uint64
	ShaderCompilationTimeSeconds() float64
	ShaderCompilations() uint64
	TotalCachedShaderCompilations() foundation.NSNumber
	TotalPipelineStates() foundation.NSNumber
	TotalShaderCompilationTimeSeconds() foundation.NSNumber
	TotalShaderCompilations() foundation.NSNumber
	InitWithPipelineStatesShaderCompilationsCachedShaderCompilationsShaderCompilationTimeTotalPipelineStatesTotalShaderCompilationsTotalCachedShaderCompilationsTotalShaderCompilationTime(states uint64, compilations uint64, compilations2 uint64, time float64, states2 objectivec.IObject, compilations3 objectivec.IObject, compilations4 objectivec.IObject, time2 objectivec.IObject) SSCAMetalLayerFrameStatsShaderCompiler
	InitWithSignpostInterval(interval objectivec.IObject) SSCAMetalLayerFrameStatsShaderCompiler
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSCAMetalLayerFrameStatsShaderCompiler) Init() SSCAMetalLayerFrameStatsShaderCompiler {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStatsShaderCompiler](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCAMetalLayerFrameStatsShaderCompiler) Autorelease() SSCAMetalLayerFrameStatsShaderCompiler {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStatsShaderCompiler](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCAMetalLayerFrameStatsShaderCompiler creates a new SSCAMetalLayerFrameStatsShaderCompiler instance.
func NewSSCAMetalLayerFrameStatsShaderCompiler() SSCAMetalLayerFrameStatsShaderCompiler {
	class := getSSCAMetalLayerFrameStatsShaderCompilerClass()
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStatsShaderCompiler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSCAMetalLayerFrameStatsShaderCompilerWithPipelineStatesShaderCompilationsCachedShaderCompilationsShaderCompilationTimeTotalPipelineStatesTotalShaderCompilationsTotalCachedShaderCompilationsTotalShaderCompilationTime(states uint64, compilations uint64, compilations2 uint64, time float64, states2 objectivec.IObject, compilations3 objectivec.IObject, compilations4 objectivec.IObject, time2 objectivec.IObject) SSCAMetalLayerFrameStatsShaderCompiler {
	instance := getSSCAMetalLayerFrameStatsShaderCompilerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPipelineStates:shaderCompilations:cachedShaderCompilations:shaderCompilationTime:totalPipelineStates:totalShaderCompilations:totalCachedShaderCompilations:totalShaderCompilationTime:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerFrameStatsShaderCompiler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPipelineStates:shaderCompilations:cachedShaderCompilations:shaderCompilationTime:totalPipelineStates:totalShaderCompilations:totalCachedShaderCompilations:totalShaderCompilationTime:"), states, compilations, compilations2, time, states2, compilations3, compilations4, time2)
	return SSCAMetalLayerFrameStatsShaderCompilerFromID(rv)
}

func NewSSCAMetalLayerFrameStatsShaderCompilerWithSignpostInterval(interval objectivec.IObject) SSCAMetalLayerFrameStatsShaderCompiler {
	instance := getSSCAMetalLayerFrameStatsShaderCompilerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSignpostInterval:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSCAMetalLayerFrameStatsShaderCompiler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSignpostInterval:"), interval)
	return SSCAMetalLayerFrameStatsShaderCompilerFromID(rv)
}

func (s SSCAMetalLayerFrameStatsShaderCompiler) AddStats(stats objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addStats:"), stats)
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) InitWithPipelineStatesShaderCompilationsCachedShaderCompilationsShaderCompilationTimeTotalPipelineStatesTotalShaderCompilationsTotalCachedShaderCompilationsTotalShaderCompilationTime(states uint64, compilations uint64, compilations2 uint64, time float64, states2 objectivec.IObject, compilations3 objectivec.IObject, compilations4 objectivec.IObject, time2 objectivec.IObject) SSCAMetalLayerFrameStatsShaderCompiler {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStatsShaderCompiler](s.ID, objc.Sel("initWithPipelineStates:shaderCompilations:cachedShaderCompilations:shaderCompilationTime:totalPipelineStates:totalShaderCompilations:totalCachedShaderCompilations:totalShaderCompilationTime:"), states, compilations, compilations2, time, states2, compilations3, compilations4, time2)
	return rv
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) InitWithSignpostInterval(interval objectivec.IObject) SSCAMetalLayerFrameStatsShaderCompiler {
	rv := objc.SendIfResponds[SSCAMetalLayerFrameStatsShaderCompiler](s.ID, objc.Sel("initWithSignpostInterval:"), interval)
	return rv
}

func (s SSCAMetalLayerFrameStatsShaderCompiler) CachedShaderCompilations() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("cachedShaderCompilations"))
	return rv
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) PipelineStates() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("pipelineStates"))
	return rv
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) ShaderCompilationTimeSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("shaderCompilationTimeSeconds"))
	return rv
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) ShaderCompilations() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("shaderCompilations"))
	return rv
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) TotalCachedShaderCompilations() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalCachedShaderCompilations"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) TotalPipelineStates() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalPipelineStates"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) TotalShaderCompilationTimeSeconds() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalShaderCompilationTimeSeconds"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCAMetalLayerFrameStatsShaderCompiler) TotalShaderCompilations() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("totalShaderCompilations"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
