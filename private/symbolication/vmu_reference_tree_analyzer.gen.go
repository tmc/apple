// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUReferenceTreeAnalyzer] class.
var (
	_VMUReferenceTreeAnalyzerClass     VMUReferenceTreeAnalyzerClass
	_VMUReferenceTreeAnalyzerClassOnce sync.Once
)

func getVMUReferenceTreeAnalyzerClass() VMUReferenceTreeAnalyzerClass {
	_VMUReferenceTreeAnalyzerClassOnce.Do(func() {
		_VMUReferenceTreeAnalyzerClass = VMUReferenceTreeAnalyzerClass{class: objc.GetClass("VMUReferenceTreeAnalyzer")}
	})
	return _VMUReferenceTreeAnalyzerClass
}

// GetVMUReferenceTreeAnalyzerClass returns the class object for VMUReferenceTreeAnalyzer.
func GetVMUReferenceTreeAnalyzerClass() VMUReferenceTreeAnalyzerClass {
	return getVMUReferenceTreeAnalyzerClass()
}

type VMUReferenceTreeAnalyzerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUReferenceTreeAnalyzerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUReferenceTreeAnalyzerClass) Alloc() VMUReferenceTreeAnalyzer {
	rv := objc.SendIfResponds[VMUReferenceTreeAnalyzer](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUReferenceTreeAnalyzer._pruneTreeNodeMatchingNodes]
//   - [VMUReferenceTreeAnalyzer.BuildReferenceTree]
//   - [VMUReferenceTreeAnalyzer.FilterAddress]
//   - [VMUReferenceTreeAnalyzer.SetFilterAddress]
//   - [VMUReferenceTreeAnalyzer.FilterClassesPattern]
//   - [VMUReferenceTreeAnalyzer.SetFilterClassesPattern]
//   - [VMUReferenceTreeAnalyzer.GroupByType]
//   - [VMUReferenceTreeAnalyzer.SetGroupByType]
//   - [VMUReferenceTreeAnalyzer.ShowRawClassNames]
//   - [VMUReferenceTreeAnalyzer.SetShowRawClassNames]
//   - [VMUReferenceTreeAnalyzer.ShowRegionVirtualSize]
//   - [VMUReferenceTreeAnalyzer.SetShowRegionVirtualSize]
type VMUReferenceTreeAnalyzer struct {
	VMUAnalyzerBase
}

// VMUReferenceTreeAnalyzerFromID constructs a [VMUReferenceTreeAnalyzer] from an objc.ID.
func VMUReferenceTreeAnalyzerFromID(id objc.ID) VMUReferenceTreeAnalyzer {
	return VMUReferenceTreeAnalyzer{VMUAnalyzerBase: VMUAnalyzerBaseFromID(id)}
}

// Ensure VMUReferenceTreeAnalyzer implements IVMUReferenceTreeAnalyzer.
var _ IVMUReferenceTreeAnalyzer = VMUReferenceTreeAnalyzer{}

// An interface definition for the [VMUReferenceTreeAnalyzer] class.
//
// # Methods
//
//   - [IVMUReferenceTreeAnalyzer._pruneTreeNodeMatchingNodes]
//   - [IVMUReferenceTreeAnalyzer.BuildReferenceTree]
//   - [IVMUReferenceTreeAnalyzer.FilterAddress]
//   - [IVMUReferenceTreeAnalyzer.SetFilterAddress]
//   - [IVMUReferenceTreeAnalyzer.FilterClassesPattern]
//   - [IVMUReferenceTreeAnalyzer.SetFilterClassesPattern]
//   - [IVMUReferenceTreeAnalyzer.GroupByType]
//   - [IVMUReferenceTreeAnalyzer.SetGroupByType]
//   - [IVMUReferenceTreeAnalyzer.ShowRawClassNames]
//   - [IVMUReferenceTreeAnalyzer.SetShowRawClassNames]
//   - [IVMUReferenceTreeAnalyzer.ShowRegionVirtualSize]
//   - [IVMUReferenceTreeAnalyzer.SetShowRegionVirtualSize]
type IVMUReferenceTreeAnalyzer interface {
	IVMUAnalyzerBase

	// Topic: Methods

	_pruneTreeNodeMatchingNodes(node objectivec.IObject, nodes objectivec.IObject)
	BuildReferenceTree() objectivec.IObject
	FilterAddress() uint64
	SetFilterAddress(value uint64)
	FilterClassesPattern() IVMUClassPatternMatcher
	SetFilterClassesPattern(value IVMUClassPatternMatcher)
	GroupByType() bool
	SetGroupByType(value bool)
	ShowRawClassNames() bool
	SetShowRawClassNames(value bool)
	ShowRegionVirtualSize() bool
	SetShowRegionVirtualSize(value bool)
}

// Init initializes the instance.
func (v VMUReferenceTreeAnalyzer) Init() VMUReferenceTreeAnalyzer {
	rv := objc.SendIfResponds[VMUReferenceTreeAnalyzer](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUReferenceTreeAnalyzer) Autorelease() VMUReferenceTreeAnalyzer {
	rv := objc.SendIfResponds[VMUReferenceTreeAnalyzer](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUReferenceTreeAnalyzer creates a new VMUReferenceTreeAnalyzer instance.
func NewVMUReferenceTreeAnalyzer() VMUReferenceTreeAnalyzer {
	class := getVMUReferenceTreeAnalyzerClass()
	rv := objc.SendIfResponds[VMUReferenceTreeAnalyzer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUReferenceTreeAnalyzerWithGraphRegionIdentifierDebugTimer(graph objectivec.IObject, identifier objectivec.IObject, timer objectivec.IObject) VMUReferenceTreeAnalyzer {
	instance := getVMUReferenceTreeAnalyzerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUReferenceTreeAnalyzer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:regionIdentifier:debugTimer:"), graph, identifier, timer)
	return VMUReferenceTreeAnalyzerFromID(rv)
}

func (v VMUReferenceTreeAnalyzer) _pruneTreeNodeMatchingNodes(node objectivec.IObject, nodes objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_pruneTreeNode:matchingNodes:"), node, nodes)
}

// PruneTreeNodeMatchingNodes is an exported wrapper for the private method _pruneTreeNodeMatchingNodes.
func (v VMUReferenceTreeAnalyzer) PruneTreeNodeMatchingNodes(node objectivec.IObject, nodes objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_pruneTreeNode:matchingNodes:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_pruneTreeNode:matchingNodes:"}
		return err
	}
	v._pruneTreeNodeMatchingNodes(node, nodes)
	return nil
}

// CanPruneTreeNodeMatchingNodes reports whether the receiver responds to the private selector _pruneTreeNode:matchingNodes:.
func (v VMUReferenceTreeAnalyzer) CanPruneTreeNodeMatchingNodes() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_pruneTreeNode:matchingNodes:"))
}
func (v VMUReferenceTreeAnalyzer) BuildReferenceTree() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("buildReferenceTree"))
	return objectivec.Object{ID: rv}
}

func (v VMUReferenceTreeAnalyzer) FilterAddress() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("filterAddress"))
	return rv
}
func (v VMUReferenceTreeAnalyzer) SetFilterAddress(value uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFilterAddress:"), value)
}
func (v VMUReferenceTreeAnalyzer) FilterClassesPattern() IVMUClassPatternMatcher {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("filterClassesPattern"))
	return VMUClassPatternMatcherFromID(objc.ID(rv))
}
func (v VMUReferenceTreeAnalyzer) SetFilterClassesPattern(value IVMUClassPatternMatcher) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setFilterClassesPattern:"), value)
}
func (v VMUReferenceTreeAnalyzer) GroupByType() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("groupByType"))
	return rv
}
func (v VMUReferenceTreeAnalyzer) SetGroupByType(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setGroupByType:"), value)
}
func (v VMUReferenceTreeAnalyzer) ShowRawClassNames() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showRawClassNames"))
	return rv
}
func (v VMUReferenceTreeAnalyzer) SetShowRawClassNames(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowRawClassNames:"), value)
}
func (v VMUReferenceTreeAnalyzer) ShowRegionVirtualSize() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("showRegionVirtualSize"))
	return rv
}
func (v VMUReferenceTreeAnalyzer) SetShowRegionVirtualSize(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setShowRegionVirtualSize:"), value)
}
