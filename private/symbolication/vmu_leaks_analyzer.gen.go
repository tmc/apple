// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMULeaksAnalyzer] class.
var (
	_VMULeaksAnalyzerClass     VMULeaksAnalyzerClass
	_VMULeaksAnalyzerClassOnce sync.Once
)

func getVMULeaksAnalyzerClass() VMULeaksAnalyzerClass {
	_VMULeaksAnalyzerClassOnce.Do(func() {
		_VMULeaksAnalyzerClass = VMULeaksAnalyzerClass{class: objc.GetClass("VMULeaksAnalyzer")}
	})
	return _VMULeaksAnalyzerClass
}

// GetVMULeaksAnalyzerClass returns the class object for VMULeaksAnalyzer.
func GetVMULeaksAnalyzerClass() VMULeaksAnalyzerClass {
	return getVMULeaksAnalyzerClass()
}

type VMULeaksAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMULeaksAnalyzerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMULeaksAnalyzerClass) Alloc() VMULeaksAnalyzer {
	rv := objc.SendIfResponds[VMULeaksAnalyzer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMULeaksAnalyzer struct {
	VMUAnalyzerBase
}

// VMULeaksAnalyzerFromID constructs a [VMULeaksAnalyzer] from an objc.ID.
func VMULeaksAnalyzerFromID(id objc.ID) VMULeaksAnalyzer {
	return VMULeaksAnalyzer{VMUAnalyzerBase: VMUAnalyzerBaseFromID(id)}
}

// Ensure VMULeaksAnalyzer implements IVMULeaksAnalyzer.
var _ IVMULeaksAnalyzer = VMULeaksAnalyzer{}

// An interface definition for the [VMULeaksAnalyzer] class.
type IVMULeaksAnalyzer interface {
	IVMUAnalyzerBase
}

// Init initializes the instance.
func (v VMULeaksAnalyzer) Init() VMULeaksAnalyzer {
	rv := objc.SendIfResponds[VMULeaksAnalyzer](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMULeaksAnalyzer) Autorelease() VMULeaksAnalyzer {
	rv := objc.SendIfResponds[VMULeaksAnalyzer](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMULeaksAnalyzer creates a new VMULeaksAnalyzer instance.
func NewVMULeaksAnalyzer() VMULeaksAnalyzer {
	class := getVMULeaksAnalyzerClass()
	rv := objc.SendIfResponds[VMULeaksAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMULeaksAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) VMULeaksAnalyzer {
	instance := getVMULeaksAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMULeaksAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return VMULeaksAnalyzerFromID(rv)
}
