// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUReferenceTreeAnalyzer] class.
var (
	_DvtVMUReferenceTreeAnalyzerClass     DvtVMUReferenceTreeAnalyzerClass
	_DvtVMUReferenceTreeAnalyzerClassOnce sync.Once
)

func getDvtVMUReferenceTreeAnalyzerClass() DvtVMUReferenceTreeAnalyzerClass {
	_DvtVMUReferenceTreeAnalyzerClassOnce.Do(func() {
		_DvtVMUReferenceTreeAnalyzerClass = DvtVMUReferenceTreeAnalyzerClass{class: objc.GetClass("DVT_VMUReferenceTreeAnalyzer")}
	})
	return _DvtVMUReferenceTreeAnalyzerClass
}

// GetDvtVMUReferenceTreeAnalyzerClass returns the class object for DVT_VMUReferenceTreeAnalyzer.
func GetDvtVMUReferenceTreeAnalyzerClass() DvtVMUReferenceTreeAnalyzerClass {
	return getDvtVMUReferenceTreeAnalyzerClass()
}

type DvtVMUReferenceTreeAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUReferenceTreeAnalyzerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUReferenceTreeAnalyzerClass) Alloc() DvtVMUReferenceTreeAnalyzer {
	rv := objc.SendIfResponds[DvtVMUReferenceTreeAnalyzer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUReferenceTreeAnalyzer.BuildReferenceTree]
//   - [DvtVMUReferenceTreeAnalyzer.ShowRawClassNames]
//   - [DvtVMUReferenceTreeAnalyzer.SetShowRawClassNames]
//   - [DvtVMUReferenceTreeAnalyzer.GroupByType]
//   - [DvtVMUReferenceTreeAnalyzer.SetGroupByType]
//   - [DvtVMUReferenceTreeAnalyzer.ShowRegionVirtualSize]
//   - [DvtVMUReferenceTreeAnalyzer.SetShowRegionVirtualSize]
type DvtVMUReferenceTreeAnalyzer struct {
	DvtVMUAnalyzerBase
}

// DvtVMUReferenceTreeAnalyzerFromID constructs a [DvtVMUReferenceTreeAnalyzer] from an objc.ID.
func DvtVMUReferenceTreeAnalyzerFromID(id objc.ID) DvtVMUReferenceTreeAnalyzer {
	return DvtVMUReferenceTreeAnalyzer{DvtVMUAnalyzerBase: DvtVMUAnalyzerBaseFromID(id)}
}

// DVT_VMUReferenceTreeAnalyzerFromID is an alias for [DvtVMUReferenceTreeAnalyzerFromID] for cross-framework compatibility.
func DVT_VMUReferenceTreeAnalyzerFromID(id objc.ID) DvtVMUReferenceTreeAnalyzer {
	return DvtVMUReferenceTreeAnalyzerFromID(id)
}

// Ensure DvtVMUReferenceTreeAnalyzer implements IDvtVMUReferenceTreeAnalyzer.
var _ IDvtVMUReferenceTreeAnalyzer = DvtVMUReferenceTreeAnalyzer{}

// An interface definition for the [DvtVMUReferenceTreeAnalyzer] class.
//
// # Methods
//
//   - [IDvtVMUReferenceTreeAnalyzer.BuildReferenceTree]
//   - [IDvtVMUReferenceTreeAnalyzer.ShowRawClassNames]
//   - [IDvtVMUReferenceTreeAnalyzer.SetShowRawClassNames]
//   - [IDvtVMUReferenceTreeAnalyzer.GroupByType]
//   - [IDvtVMUReferenceTreeAnalyzer.SetGroupByType]
//   - [IDvtVMUReferenceTreeAnalyzer.ShowRegionVirtualSize]
//   - [IDvtVMUReferenceTreeAnalyzer.SetShowRegionVirtualSize]
type IDvtVMUReferenceTreeAnalyzer interface {
	IDvtVMUAnalyzerBase

	// Topic: Methods

	BuildReferenceTree() objectivec.IObject
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	GroupByType() bool
	SetGroupByType(value bool)
	ShowRegionVirtualSize() bool
	SetShowRegionVirtualSize(value bool)
}

// Init initializes the instance.
func (d DvtVMUReferenceTreeAnalyzer) Init() DvtVMUReferenceTreeAnalyzer {
	rv := objc.SendIfResponds[DvtVMUReferenceTreeAnalyzer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUReferenceTreeAnalyzer) Autorelease() DvtVMUReferenceTreeAnalyzer {
	rv := objc.SendIfResponds[DvtVMUReferenceTreeAnalyzer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUReferenceTreeAnalyzer creates a new DvtVMUReferenceTreeAnalyzer instance.
func NewDvtVMUReferenceTreeAnalyzer() DvtVMUReferenceTreeAnalyzer {
	class := getDvtVMUReferenceTreeAnalyzerClass()
	rv := objc.SendIfResponds[DvtVMUReferenceTreeAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUReferenceTreeAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMUReferenceTreeAnalyzer {
	instance := getDvtVMUReferenceTreeAnalyzerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return DvtVMUReferenceTreeAnalyzerFromID(rv)
}

func (d DvtVMUReferenceTreeAnalyzer) BuildReferenceTree() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("buildReferenceTree"))
	return objectivec.Object{ID: rv}
}

func (d DvtVMUReferenceTreeAnalyzer) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMUReferenceTreeAnalyzer) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMUReferenceTreeAnalyzer) GroupByType() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("groupByType"))
	return rv
}
func (d DvtVMUReferenceTreeAnalyzer) SetGroupByType(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGroupByType:"), value)
}
func (d DvtVMUReferenceTreeAnalyzer) ShowRegionVirtualSize() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRegionVirtualSize"))
	return rv
}
func (d DvtVMUReferenceTreeAnalyzer) SetShowRegionVirtualSize(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRegionVirtualSize:"), value)
}
