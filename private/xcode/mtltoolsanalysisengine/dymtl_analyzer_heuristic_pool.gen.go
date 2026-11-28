// Code generated from Apple documentation for mtltoolsanalysisengine. DO NOT EDIT.

package mtltoolsanalysisengine

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYMTLAnalyzerHeuristicPool] class.
var (
	_DYMTLAnalyzerHeuristicPoolClass     DYMTLAnalyzerHeuristicPoolClass
	_DYMTLAnalyzerHeuristicPoolClassOnce sync.Once
)

func getDYMTLAnalyzerHeuristicPoolClass() DYMTLAnalyzerHeuristicPoolClass {
	_DYMTLAnalyzerHeuristicPoolClassOnce.Do(func() {
		_DYMTLAnalyzerHeuristicPoolClass = DYMTLAnalyzerHeuristicPoolClass{class: objc.GetClass("DYMTLAnalyzerHeuristicPool")}
	})
	return _DYMTLAnalyzerHeuristicPoolClass
}

// GetDYMTLAnalyzerHeuristicPoolClass returns the class object for DYMTLAnalyzerHeuristicPool.
func GetDYMTLAnalyzerHeuristicPoolClass() DYMTLAnalyzerHeuristicPoolClass {
	return getDYMTLAnalyzerHeuristicPoolClass()
}

type DYMTLAnalyzerHeuristicPoolClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYMTLAnalyzerHeuristicPoolClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYMTLAnalyzerHeuristicPoolClass) Alloc() DYMTLAnalyzerHeuristicPool {
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristicPool](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYMTLAnalyzerHeuristicPool.ProcessPreMirrorHeuristicsCaptureBlockModeFunctionIndex]
//   - [DYMTLAnalyzerHeuristicPool.InitWithEngineGraphicsEngineID]
type DYMTLAnalyzerHeuristicPool struct {
	objectivec.Object
}

// DYMTLAnalyzerHeuristicPoolFromID constructs a [DYMTLAnalyzerHeuristicPool] from an objc.ID.
func DYMTLAnalyzerHeuristicPoolFromID(id objc.ID) DYMTLAnalyzerHeuristicPool {
	return DYMTLAnalyzerHeuristicPool{objectivec.Object{ID: id}}
}

// NOTE: DYMTLAnalyzerHeuristicPool embeds objectivec.Object because the parent type is
// unavailable, but IDYMTLAnalyzerHeuristicPool embeds IDYAnalyzerHeuristicPool, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DYMTLAnalyzerHeuristicPool] class.
//
// # Methods
//
//   - [IDYMTLAnalyzerHeuristicPool.ProcessPreMirrorHeuristicsCaptureBlockModeFunctionIndex]
//   - [IDYMTLAnalyzerHeuristicPool.InitWithEngineGraphicsEngineID]
type IDYMTLAnalyzerHeuristicPool interface {
	IDYAnalyzerHeuristicPool

	// Topic: Methods

	ProcessPreMirrorHeuristicsCaptureBlockModeFunctionIndex(heuristics *Function, mode int32, index int32)
	InitWithEngineGraphicsEngineID(engine objectivec.IObject, id uint64) DYMTLAnalyzerHeuristicPool
}

// Init initializes the instance.
func (d DYMTLAnalyzerHeuristicPool) Init() DYMTLAnalyzerHeuristicPool {
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristicPool](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYMTLAnalyzerHeuristicPool) Autorelease() DYMTLAnalyzerHeuristicPool {
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristicPool](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYMTLAnalyzerHeuristicPool creates a new DYMTLAnalyzerHeuristicPool instance.
func NewDYMTLAnalyzerHeuristicPool() DYMTLAnalyzerHeuristicPool {
	class := getDYMTLAnalyzerHeuristicPoolClass()
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristicPool](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYMTLAnalyzerHeuristicPoolWithEngineGraphicsEngineID(engine objectivec.IObject, id uint64) DYMTLAnalyzerHeuristicPool {
	instance := getDYMTLAnalyzerHeuristicPoolClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEngine:graphicsEngineID:"), engine, id)
	return DYMTLAnalyzerHeuristicPoolFromID(rv)
}

func (d DYMTLAnalyzerHeuristicPool) ProcessPreMirrorHeuristicsCaptureBlockModeFunctionIndex(heuristics *Function, mode int32, index int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("processPreMirrorHeuristics:captureBlockMode:functionIndex:"), unsafe.Pointer(heuristics), mode, index)
}
func (d DYMTLAnalyzerHeuristicPool) InitWithEngineGraphicsEngineID(engine objectivec.IObject, id uint64) DYMTLAnalyzerHeuristicPool {
	rv := objc.SendIfResponds[DYMTLAnalyzerHeuristicPool](d.ID, objc.Sel("initWithEngine:graphicsEngineID:"), engine, id)
	return rv
}
