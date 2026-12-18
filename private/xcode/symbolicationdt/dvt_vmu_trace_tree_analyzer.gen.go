// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUTraceTreeAnalyzer] class.
var (
	_DvtVMUTraceTreeAnalyzerClass     DvtVMUTraceTreeAnalyzerClass
	_DvtVMUTraceTreeAnalyzerClassOnce sync.Once
)

func getDvtVMUTraceTreeAnalyzerClass() DvtVMUTraceTreeAnalyzerClass {
	_DvtVMUTraceTreeAnalyzerClassOnce.Do(func() {
		_DvtVMUTraceTreeAnalyzerClass = DvtVMUTraceTreeAnalyzerClass{class: objc.GetClass("DVT_VMUTraceTreeAnalyzer")}
	})
	return _DvtVMUTraceTreeAnalyzerClass
}

// GetDvtVMUTraceTreeAnalyzerClass returns the class object for DVT_VMUTraceTreeAnalyzer.
func GetDvtVMUTraceTreeAnalyzerClass() DvtVMUTraceTreeAnalyzerClass {
	return getDvtVMUTraceTreeAnalyzerClass()
}

type DvtVMUTraceTreeAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUTraceTreeAnalyzerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUTraceTreeAnalyzerClass) Alloc() DvtVMUTraceTreeAnalyzer {
	rv := objc.SendIfResponds[DvtVMUTraceTreeAnalyzer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUTraceTreeAnalyzer.TraceTreeForAddressOutputStyle]
type DvtVMUTraceTreeAnalyzer struct {
	DvtVMUAnalyzerBase
}

// DvtVMUTraceTreeAnalyzerFromID constructs a [DvtVMUTraceTreeAnalyzer] from an objc.ID.
func DvtVMUTraceTreeAnalyzerFromID(id objc.ID) DvtVMUTraceTreeAnalyzer {
	return DvtVMUTraceTreeAnalyzer{DvtVMUAnalyzerBase: DvtVMUAnalyzerBaseFromID(id)}
}

// DVT_VMUTraceTreeAnalyzerFromID is an alias for [DvtVMUTraceTreeAnalyzerFromID] for cross-framework compatibility.
func DVT_VMUTraceTreeAnalyzerFromID(id objc.ID) DvtVMUTraceTreeAnalyzer {
	return DvtVMUTraceTreeAnalyzerFromID(id)
}

// Ensure DvtVMUTraceTreeAnalyzer implements IDvtVMUTraceTreeAnalyzer.
var _ IDvtVMUTraceTreeAnalyzer = DvtVMUTraceTreeAnalyzer{}

// An interface definition for the [DvtVMUTraceTreeAnalyzer] class.
//
// # Methods
//
//   - [IDvtVMUTraceTreeAnalyzer.TraceTreeForAddressOutputStyle]
type IDvtVMUTraceTreeAnalyzer interface {
	IDvtVMUAnalyzerBase

	// Topic: Methods

	TraceTreeForAddressOutputStyle(address uint64, style uint32) objectivec.IObject
}

// Init initializes the instance.
func (d DvtVMUTraceTreeAnalyzer) Init() DvtVMUTraceTreeAnalyzer {
	rv := objc.SendIfResponds[DvtVMUTraceTreeAnalyzer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUTraceTreeAnalyzer) Autorelease() DvtVMUTraceTreeAnalyzer {
	rv := objc.SendIfResponds[DvtVMUTraceTreeAnalyzer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUTraceTreeAnalyzer creates a new DvtVMUTraceTreeAnalyzer instance.
func NewDvtVMUTraceTreeAnalyzer() DvtVMUTraceTreeAnalyzer {
	class := getDvtVMUTraceTreeAnalyzerClass()
	rv := objc.SendIfResponds[DvtVMUTraceTreeAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUTraceTreeAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMUTraceTreeAnalyzer {
	instance := getDvtVMUTraceTreeAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUTraceTreeAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return DvtVMUTraceTreeAnalyzerFromID(rv)
}

func (d DvtVMUTraceTreeAnalyzer) TraceTreeForAddressOutputStyle(address uint64, style uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("traceTreeForAddress:outputStyle:"), address, style)
	return objectivec.Object{ID: rv}
}
