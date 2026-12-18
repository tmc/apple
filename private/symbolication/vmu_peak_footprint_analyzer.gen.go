// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUPeakFootprintAnalyzer] class.
var (
	_VMUPeakFootprintAnalyzerClass     VMUPeakFootprintAnalyzerClass
	_VMUPeakFootprintAnalyzerClassOnce sync.Once
)

func getVMUPeakFootprintAnalyzerClass() VMUPeakFootprintAnalyzerClass {
	_VMUPeakFootprintAnalyzerClassOnce.Do(func() {
		_VMUPeakFootprintAnalyzerClass = VMUPeakFootprintAnalyzerClass{class: objc.GetClass("VMUPeakFootprintAnalyzer")}
	})
	return _VMUPeakFootprintAnalyzerClass
}

// GetVMUPeakFootprintAnalyzerClass returns the class object for VMUPeakFootprintAnalyzer.
func GetVMUPeakFootprintAnalyzerClass() VMUPeakFootprintAnalyzerClass {
	return getVMUPeakFootprintAnalyzerClass()
}

type VMUPeakFootprintAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUPeakFootprintAnalyzerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUPeakFootprintAnalyzerClass) Alloc() VMUPeakFootprintAnalyzer {
	rv := objc.SendIfResponds[VMUPeakFootprintAnalyzer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUPeakFootprintAnalyzer struct {
	VMUAnalyzerBase
}

// VMUPeakFootprintAnalyzerFromID constructs a [VMUPeakFootprintAnalyzer] from an objc.ID.
func VMUPeakFootprintAnalyzerFromID(id objc.ID) VMUPeakFootprintAnalyzer {
	return VMUPeakFootprintAnalyzer{VMUAnalyzerBase: VMUAnalyzerBaseFromID(id)}
}

// Ensure VMUPeakFootprintAnalyzer implements IVMUPeakFootprintAnalyzer.
var _ IVMUPeakFootprintAnalyzer = VMUPeakFootprintAnalyzer{}

// An interface definition for the [VMUPeakFootprintAnalyzer] class.
type IVMUPeakFootprintAnalyzer interface {
	IVMUAnalyzerBase
}

// Init initializes the instance.
func (v VMUPeakFootprintAnalyzer) Init() VMUPeakFootprintAnalyzer {
	rv := objc.SendIfResponds[VMUPeakFootprintAnalyzer](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUPeakFootprintAnalyzer) Autorelease() VMUPeakFootprintAnalyzer {
	rv := objc.SendIfResponds[VMUPeakFootprintAnalyzer](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUPeakFootprintAnalyzer creates a new VMUPeakFootprintAnalyzer instance.
func NewVMUPeakFootprintAnalyzer() VMUPeakFootprintAnalyzer {
	class := getVMUPeakFootprintAnalyzerClass()
	rv := objc.SendIfResponds[VMUPeakFootprintAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUPeakFootprintAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) VMUPeakFootprintAnalyzer {
	instance := getVMUPeakFootprintAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUPeakFootprintAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return VMUPeakFootprintAnalyzerFromID(rv)
}
