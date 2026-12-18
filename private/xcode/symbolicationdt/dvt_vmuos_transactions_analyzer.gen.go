// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUOSTransactionsAnalyzer] class.
var (
	_DvtVMUOSTransactionsAnalyzerClass     DvtVMUOSTransactionsAnalyzerClass
	_DvtVMUOSTransactionsAnalyzerClassOnce sync.Once
)

func getDvtVMUOSTransactionsAnalyzerClass() DvtVMUOSTransactionsAnalyzerClass {
	_DvtVMUOSTransactionsAnalyzerClassOnce.Do(func() {
		_DvtVMUOSTransactionsAnalyzerClass = DvtVMUOSTransactionsAnalyzerClass{class: objc.GetClass("DVT_VMUOSTransactionsAnalyzer")}
	})
	return _DvtVMUOSTransactionsAnalyzerClass
}

// GetDvtVMUOSTransactionsAnalyzerClass returns the class object for DVT_VMUOSTransactionsAnalyzer.
func GetDvtVMUOSTransactionsAnalyzerClass() DvtVMUOSTransactionsAnalyzerClass {
	return getDvtVMUOSTransactionsAnalyzerClass()
}

type DvtVMUOSTransactionsAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUOSTransactionsAnalyzerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUOSTransactionsAnalyzerClass) Alloc() DvtVMUOSTransactionsAnalyzer {
	rv := objc.SendIfResponds[DvtVMUOSTransactionsAnalyzer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMUOSTransactionsAnalyzer struct {
	DvtVMUAnalyzerBase
}

// DvtVMUOSTransactionsAnalyzerFromID constructs a [DvtVMUOSTransactionsAnalyzer] from an objc.ID.
func DvtVMUOSTransactionsAnalyzerFromID(id objc.ID) DvtVMUOSTransactionsAnalyzer {
	return DvtVMUOSTransactionsAnalyzer{DvtVMUAnalyzerBase: DvtVMUAnalyzerBaseFromID(id)}
}

// DVT_VMUOSTransactionsAnalyzerFromID is an alias for [DvtVMUOSTransactionsAnalyzerFromID] for cross-framework compatibility.
func DVT_VMUOSTransactionsAnalyzerFromID(id objc.ID) DvtVMUOSTransactionsAnalyzer {
	return DvtVMUOSTransactionsAnalyzerFromID(id)
}

// Ensure DvtVMUOSTransactionsAnalyzer implements IDvtVMUOSTransactionsAnalyzer.
var _ IDvtVMUOSTransactionsAnalyzer = DvtVMUOSTransactionsAnalyzer{}

// An interface definition for the [DvtVMUOSTransactionsAnalyzer] class.
type IDvtVMUOSTransactionsAnalyzer interface {
	IDvtVMUAnalyzerBase
}

// Init initializes the instance.
func (d DvtVMUOSTransactionsAnalyzer) Init() DvtVMUOSTransactionsAnalyzer {
	rv := objc.SendIfResponds[DvtVMUOSTransactionsAnalyzer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUOSTransactionsAnalyzer) Autorelease() DvtVMUOSTransactionsAnalyzer {
	rv := objc.SendIfResponds[DvtVMUOSTransactionsAnalyzer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUOSTransactionsAnalyzer creates a new DvtVMUOSTransactionsAnalyzer instance.
func NewDvtVMUOSTransactionsAnalyzer() DvtVMUOSTransactionsAnalyzer {
	class := getDvtVMUOSTransactionsAnalyzerClass()
	rv := objc.SendIfResponds[DvtVMUOSTransactionsAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUOSTransactionsAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMUOSTransactionsAnalyzer {
	instance := getDvtVMUOSTransactionsAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUOSTransactionsAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return DvtVMUOSTransactionsAnalyzerFromID(rv)
}
