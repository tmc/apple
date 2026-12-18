// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMULeaksAnalyzer] class.
var (
	_DvtVMULeaksAnalyzerClass     DvtVMULeaksAnalyzerClass
	_DvtVMULeaksAnalyzerClassOnce sync.Once
)

func getDvtVMULeaksAnalyzerClass() DvtVMULeaksAnalyzerClass {
	_DvtVMULeaksAnalyzerClassOnce.Do(func() {
		_DvtVMULeaksAnalyzerClass = DvtVMULeaksAnalyzerClass{class: objc.GetClass("DVT_VMULeaksAnalyzer")}
	})
	return _DvtVMULeaksAnalyzerClass
}

// GetDvtVMULeaksAnalyzerClass returns the class object for DVT_VMULeaksAnalyzer.
func GetDvtVMULeaksAnalyzerClass() DvtVMULeaksAnalyzerClass {
	return getDvtVMULeaksAnalyzerClass()
}

type DvtVMULeaksAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMULeaksAnalyzerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMULeaksAnalyzerClass) Alloc() DvtVMULeaksAnalyzer {
	rv := objc.SendIfResponds[DvtVMULeaksAnalyzer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMULeaksAnalyzer struct {
	DvtVMUAnalyzerBase
}

// DvtVMULeaksAnalyzerFromID constructs a [DvtVMULeaksAnalyzer] from an objc.ID.
func DvtVMULeaksAnalyzerFromID(id objc.ID) DvtVMULeaksAnalyzer {
	return DvtVMULeaksAnalyzer{DvtVMUAnalyzerBase: DvtVMUAnalyzerBaseFromID(id)}
}

// DVT_VMULeaksAnalyzerFromID is an alias for [DvtVMULeaksAnalyzerFromID] for cross-framework compatibility.
func DVT_VMULeaksAnalyzerFromID(id objc.ID) DvtVMULeaksAnalyzer { return DvtVMULeaksAnalyzerFromID(id) }

// Ensure DvtVMULeaksAnalyzer implements IDvtVMULeaksAnalyzer.
var _ IDvtVMULeaksAnalyzer = DvtVMULeaksAnalyzer{}

// An interface definition for the [DvtVMULeaksAnalyzer] class.
type IDvtVMULeaksAnalyzer interface {
	IDvtVMUAnalyzerBase
}

// Init initializes the instance.
func (d DvtVMULeaksAnalyzer) Init() DvtVMULeaksAnalyzer {
	rv := objc.SendIfResponds[DvtVMULeaksAnalyzer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMULeaksAnalyzer) Autorelease() DvtVMULeaksAnalyzer {
	rv := objc.SendIfResponds[DvtVMULeaksAnalyzer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMULeaksAnalyzer creates a new DvtVMULeaksAnalyzer instance.
func NewDvtVMULeaksAnalyzer() DvtVMULeaksAnalyzer {
	class := getDvtVMULeaksAnalyzerClass()
	rv := objc.SendIfResponds[DvtVMULeaksAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMULeaksAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMULeaksAnalyzer {
	instance := getDvtVMULeaksAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMULeaksAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return DvtVMULeaksAnalyzerFromID(rv)
}
