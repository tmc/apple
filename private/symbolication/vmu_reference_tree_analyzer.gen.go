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
//   - [VMUReferenceTreeAnalyzer.BuildReferenceTree]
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
//   - [IVMUReferenceTreeAnalyzer.BuildReferenceTree]
//   - [IVMUReferenceTreeAnalyzer.GroupByType]
//   - [IVMUReferenceTreeAnalyzer.SetGroupByType]
//   - [IVMUReferenceTreeAnalyzer.ShowRawClassNames]
//   - [IVMUReferenceTreeAnalyzer.SetShowRawClassNames]
//   - [IVMUReferenceTreeAnalyzer.ShowRegionVirtualSize]
//   - [IVMUReferenceTreeAnalyzer.SetShowRegionVirtualSize]
type IVMUReferenceTreeAnalyzer interface {
	IVMUAnalyzerBase

	// Topic: Methods

	BuildReferenceTree() objectivec.IObject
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

func (v VMUReferenceTreeAnalyzer) BuildReferenceTree() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("buildReferenceTree"))
	return objectivec.Object{ID: rv}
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
