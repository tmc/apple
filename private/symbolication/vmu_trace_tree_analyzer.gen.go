// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUTraceTreeAnalyzer] class.
var (
	_VMUTraceTreeAnalyzerClass     VMUTraceTreeAnalyzerClass
	_VMUTraceTreeAnalyzerClassOnce sync.Once
)

func getVMUTraceTreeAnalyzerClass() VMUTraceTreeAnalyzerClass {
	_VMUTraceTreeAnalyzerClassOnce.Do(func() {
		_VMUTraceTreeAnalyzerClass = VMUTraceTreeAnalyzerClass{class: objc.GetClass("VMUTraceTreeAnalyzer")}
	})
	return _VMUTraceTreeAnalyzerClass
}

// GetVMUTraceTreeAnalyzerClass returns the class object for VMUTraceTreeAnalyzer.
func GetVMUTraceTreeAnalyzerClass() VMUTraceTreeAnalyzerClass {
	return getVMUTraceTreeAnalyzerClass()
}

type VMUTraceTreeAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUTraceTreeAnalyzerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUTraceTreeAnalyzerClass) Alloc() VMUTraceTreeAnalyzer {
	rv := objc.SendIfResponds[VMUTraceTreeAnalyzer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUTraceTreeAnalyzer.TraceTreeForAddressOutputStyle]
type VMUTraceTreeAnalyzer struct {
	VMUAnalyzerBase
}

// VMUTraceTreeAnalyzerFromID constructs a [VMUTraceTreeAnalyzer] from an objc.ID.
func VMUTraceTreeAnalyzerFromID(id objc.ID) VMUTraceTreeAnalyzer {
	return VMUTraceTreeAnalyzer{VMUAnalyzerBase: VMUAnalyzerBaseFromID(id)}
}

// Ensure VMUTraceTreeAnalyzer implements IVMUTraceTreeAnalyzer.
var _ IVMUTraceTreeAnalyzer = VMUTraceTreeAnalyzer{}

// An interface definition for the [VMUTraceTreeAnalyzer] class.
//
// # Methods
//
//   - [IVMUTraceTreeAnalyzer.TraceTreeForAddressOutputStyle]
type IVMUTraceTreeAnalyzer interface {
	IVMUAnalyzerBase

	// Topic: Methods

	TraceTreeForAddressOutputStyle(address uint64, style uint32) objectivec.IObject
}

// Init initializes the instance.
func (v VMUTraceTreeAnalyzer) Init() VMUTraceTreeAnalyzer {
	rv := objc.SendIfResponds[VMUTraceTreeAnalyzer](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUTraceTreeAnalyzer) Autorelease() VMUTraceTreeAnalyzer {
	rv := objc.SendIfResponds[VMUTraceTreeAnalyzer](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUTraceTreeAnalyzer creates a new VMUTraceTreeAnalyzer instance.
func NewVMUTraceTreeAnalyzer() VMUTraceTreeAnalyzer {
	class := getVMUTraceTreeAnalyzerClass()
	rv := objc.SendIfResponds[VMUTraceTreeAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUTraceTreeAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) VMUTraceTreeAnalyzer {
	instance := getVMUTraceTreeAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUTraceTreeAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return VMUTraceTreeAnalyzerFromID(rv)
}

func (v VMUTraceTreeAnalyzer) TraceTreeForAddressOutputStyle(address uint64, style uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("traceTreeForAddress:outputStyle:"), address, style)
	return objectivec.Object{ID: rv}
}
