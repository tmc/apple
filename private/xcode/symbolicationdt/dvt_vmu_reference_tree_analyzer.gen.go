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
//   - [DvtVMUReferenceTreeAnalyzer._pruneTreeNodeMatchingNodes]
//   - [DvtVMUReferenceTreeAnalyzer.BuildReferenceTree]
//   - [DvtVMUReferenceTreeAnalyzer.FilterAddress]
//   - [DvtVMUReferenceTreeAnalyzer.SetFilterAddress]
//   - [DvtVMUReferenceTreeAnalyzer.FilterClassesPattern]
//   - [DvtVMUReferenceTreeAnalyzer.SetFilterClassesPattern]
//   - [DvtVMUReferenceTreeAnalyzer.GroupByType]
//   - [DvtVMUReferenceTreeAnalyzer.SetGroupByType]
//   - [DvtVMUReferenceTreeAnalyzer.ShowRawClassNames]
//   - [DvtVMUReferenceTreeAnalyzer.SetShowRawClassNames]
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
//   - [IDvtVMUReferenceTreeAnalyzer._pruneTreeNodeMatchingNodes]
//   - [IDvtVMUReferenceTreeAnalyzer.BuildReferenceTree]
//   - [IDvtVMUReferenceTreeAnalyzer.FilterAddress]
//   - [IDvtVMUReferenceTreeAnalyzer.SetFilterAddress]
//   - [IDvtVMUReferenceTreeAnalyzer.FilterClassesPattern]
//   - [IDvtVMUReferenceTreeAnalyzer.SetFilterClassesPattern]
//   - [IDvtVMUReferenceTreeAnalyzer.GroupByType]
//   - [IDvtVMUReferenceTreeAnalyzer.SetGroupByType]
//   - [IDvtVMUReferenceTreeAnalyzer.ShowRawClassNames]
//   - [IDvtVMUReferenceTreeAnalyzer.SetShowRawClassNames]
//   - [IDvtVMUReferenceTreeAnalyzer.ShowRegionVirtualSize]
//   - [IDvtVMUReferenceTreeAnalyzer.SetShowRegionVirtualSize]
type IDvtVMUReferenceTreeAnalyzer interface {
	IDvtVMUAnalyzerBase

	// Topic: Methods

	_pruneTreeNodeMatchingNodes(node objectivec.IObject, nodes objectivec.IObject)
	BuildReferenceTree() objectivec.IObject
	FilterAddress() uint64
	SetFilterAddress(value uint64)
	FilterClassesPattern() IDvtVMUClassPatternMatcher
	SetFilterClassesPattern(value IDvtVMUClassPatternMatcher)
	GroupByType() bool
	SetGroupByType(value bool)
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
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

func NewDvtVMUReferenceTreeAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) DvtVMUReferenceTreeAnalyzer {
	instance := getDvtVMUReferenceTreeAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUReferenceTreeAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return DvtVMUReferenceTreeAnalyzerFromID(rv)
}

func (d DvtVMUReferenceTreeAnalyzer) _pruneTreeNodeMatchingNodes(node objectivec.IObject, nodes objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_pruneTreeNode:matchingNodes:"), node, nodes)
}

// PruneTreeNodeMatchingNodes is an exported wrapper for the private method _pruneTreeNodeMatchingNodes.
func (d DvtVMUReferenceTreeAnalyzer) PruneTreeNodeMatchingNodes(node objectivec.IObject, nodes objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_pruneTreeNode:matchingNodes:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_pruneTreeNode:matchingNodes:"}
		return err
	}
	d._pruneTreeNodeMatchingNodes(node, nodes)
	return nil
}

// CanPruneTreeNodeMatchingNodes reports whether the receiver responds to the private selector _pruneTreeNode:matchingNodes:.
func (d DvtVMUReferenceTreeAnalyzer) CanPruneTreeNodeMatchingNodes() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_pruneTreeNode:matchingNodes:"))
}
func (d DvtVMUReferenceTreeAnalyzer) BuildReferenceTree() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("buildReferenceTree"))
	return objectivec.Object{ID: rv}
}

func (d DvtVMUReferenceTreeAnalyzer) FilterAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("filterAddress"))
	return rv
}
func (d DvtVMUReferenceTreeAnalyzer) SetFilterAddress(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFilterAddress:"), value)
}
func (d DvtVMUReferenceTreeAnalyzer) FilterClassesPattern() IDvtVMUClassPatternMatcher {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("filterClassesPattern"))
	return DvtVMUClassPatternMatcherFromID(objc.ID(rv))
}
func (d DvtVMUReferenceTreeAnalyzer) SetFilterClassesPattern(value IDvtVMUClassPatternMatcher) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFilterClassesPattern:"), value)
}
func (d DvtVMUReferenceTreeAnalyzer) GroupByType() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("groupByType"))
	return rv
}
func (d DvtVMUReferenceTreeAnalyzer) SetGroupByType(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGroupByType:"), value)
}
func (d DvtVMUReferenceTreeAnalyzer) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (d DvtVMUReferenceTreeAnalyzer) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (d DvtVMUReferenceTreeAnalyzer) ShowRegionVirtualSize() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("showRegionVirtualSize"))
	return rv
}
func (d DvtVMUReferenceTreeAnalyzer) SetShowRegionVirtualSize(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShowRegionVirtualSize:"), value)
}
