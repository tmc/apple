// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUPeakFootprintAnalyzer] class.
var (
	_DvtVMUPeakFootprintAnalyzerClass     DvtVMUPeakFootprintAnalyzerClass
	_DvtVMUPeakFootprintAnalyzerClassOnce sync.Once
)

func getDvtVMUPeakFootprintAnalyzerClass() DvtVMUPeakFootprintAnalyzerClass {
	_DvtVMUPeakFootprintAnalyzerClassOnce.Do(func() {
		_DvtVMUPeakFootprintAnalyzerClass = DvtVMUPeakFootprintAnalyzerClass{class: objc.GetClass("DVT_VMUPeakFootprintAnalyzer")}
	})
	return _DvtVMUPeakFootprintAnalyzerClass
}

// GetDvtVMUPeakFootprintAnalyzerClass returns the class object for DVT_VMUPeakFootprintAnalyzer.
func GetDvtVMUPeakFootprintAnalyzerClass() DvtVMUPeakFootprintAnalyzerClass {
	return getDvtVMUPeakFootprintAnalyzerClass()
}

type DvtVMUPeakFootprintAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUPeakFootprintAnalyzerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUPeakFootprintAnalyzerClass) Alloc() DvtVMUPeakFootprintAnalyzer {
	rv := objc.SendIfResponds[DvtVMUPeakFootprintAnalyzer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMUPeakFootprintAnalyzer struct {
	DvtVMUAnalyzerBase
}

// DvtVMUPeakFootprintAnalyzerFromID constructs a [DvtVMUPeakFootprintAnalyzer] from an objc.ID.
func DvtVMUPeakFootprintAnalyzerFromID(id objc.ID) DvtVMUPeakFootprintAnalyzer {
	return DvtVMUPeakFootprintAnalyzer{DvtVMUAnalyzerBase: DvtVMUAnalyzerBaseFromID(id)}
}

// DVT_VMUPeakFootprintAnalyzerFromID is an alias for [DvtVMUPeakFootprintAnalyzerFromID] for cross-framework compatibility.
func DVT_VMUPeakFootprintAnalyzerFromID(id objc.ID) DvtVMUPeakFootprintAnalyzer {
	return DvtVMUPeakFootprintAnalyzerFromID(id)
}

// Ensure DvtVMUPeakFootprintAnalyzer implements IDvtVMUPeakFootprintAnalyzer.
var _ IDvtVMUPeakFootprintAnalyzer = DvtVMUPeakFootprintAnalyzer{}

// An interface definition for the [DvtVMUPeakFootprintAnalyzer] class.
type IDvtVMUPeakFootprintAnalyzer interface {
	IDvtVMUAnalyzerBase
}

// Init initializes the instance.
func (d DvtVMUPeakFootprintAnalyzer) Init() DvtVMUPeakFootprintAnalyzer {
	rv := objc.SendIfResponds[DvtVMUPeakFootprintAnalyzer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUPeakFootprintAnalyzer) Autorelease() DvtVMUPeakFootprintAnalyzer {
	rv := objc.SendIfResponds[DvtVMUPeakFootprintAnalyzer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUPeakFootprintAnalyzer creates a new DvtVMUPeakFootprintAnalyzer instance.
func NewDvtVMUPeakFootprintAnalyzer() DvtVMUPeakFootprintAnalyzer {
	class := getDvtVMUPeakFootprintAnalyzerClass()
	rv := objc.SendIfResponds[DvtVMUPeakFootprintAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUPeakFootprintAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMUPeakFootprintAnalyzer {
	instance := getDvtVMUPeakFootprintAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUPeakFootprintAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return DvtVMUPeakFootprintAnalyzerFromID(rv)
}
