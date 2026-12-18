// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUOSTransactionsAnalyzer] class.
var (
	_VMUOSTransactionsAnalyzerClass     VMUOSTransactionsAnalyzerClass
	_VMUOSTransactionsAnalyzerClassOnce sync.Once
)

func getVMUOSTransactionsAnalyzerClass() VMUOSTransactionsAnalyzerClass {
	_VMUOSTransactionsAnalyzerClassOnce.Do(func() {
		_VMUOSTransactionsAnalyzerClass = VMUOSTransactionsAnalyzerClass{class: objc.GetClass("VMUOSTransactionsAnalyzer")}
	})
	return _VMUOSTransactionsAnalyzerClass
}

// GetVMUOSTransactionsAnalyzerClass returns the class object for VMUOSTransactionsAnalyzer.
func GetVMUOSTransactionsAnalyzerClass() VMUOSTransactionsAnalyzerClass {
	return getVMUOSTransactionsAnalyzerClass()
}

type VMUOSTransactionsAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUOSTransactionsAnalyzerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUOSTransactionsAnalyzerClass) Alloc() VMUOSTransactionsAnalyzer {
	rv := objc.SendIfResponds[VMUOSTransactionsAnalyzer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUOSTransactionsAnalyzer struct {
	VMUAnalyzerBase
}

// VMUOSTransactionsAnalyzerFromID constructs a [VMUOSTransactionsAnalyzer] from an objc.ID.
func VMUOSTransactionsAnalyzerFromID(id objc.ID) VMUOSTransactionsAnalyzer {
	return VMUOSTransactionsAnalyzer{VMUAnalyzerBase: VMUAnalyzerBaseFromID(id)}
}

// Ensure VMUOSTransactionsAnalyzer implements IVMUOSTransactionsAnalyzer.
var _ IVMUOSTransactionsAnalyzer = VMUOSTransactionsAnalyzer{}

// An interface definition for the [VMUOSTransactionsAnalyzer] class.
type IVMUOSTransactionsAnalyzer interface {
	IVMUAnalyzerBase
}

// Init initializes the instance.
func (v VMUOSTransactionsAnalyzer) Init() VMUOSTransactionsAnalyzer {
	rv := objc.SendIfResponds[VMUOSTransactionsAnalyzer](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUOSTransactionsAnalyzer) Autorelease() VMUOSTransactionsAnalyzer {
	rv := objc.SendIfResponds[VMUOSTransactionsAnalyzer](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUOSTransactionsAnalyzer creates a new VMUOSTransactionsAnalyzer instance.
func NewVMUOSTransactionsAnalyzer() VMUOSTransactionsAnalyzer {
	class := getVMUOSTransactionsAnalyzerClass()
	rv := objc.SendIfResponds[VMUOSTransactionsAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUOSTransactionsAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) VMUOSTransactionsAnalyzer {
	instance := getVMUOSTransactionsAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUOSTransactionsAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return VMUOSTransactionsAnalyzerFromID(rv)
}
