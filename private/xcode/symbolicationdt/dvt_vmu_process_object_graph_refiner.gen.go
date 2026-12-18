// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUProcessObjectGraphRefiner] class.
var (
	_DvtVMUProcessObjectGraphRefinerClass     DvtVMUProcessObjectGraphRefinerClass
	_DvtVMUProcessObjectGraphRefinerClassOnce sync.Once
)

func getDvtVMUProcessObjectGraphRefinerClass() DvtVMUProcessObjectGraphRefinerClass {
	_DvtVMUProcessObjectGraphRefinerClassOnce.Do(func() {
		_DvtVMUProcessObjectGraphRefinerClass = DvtVMUProcessObjectGraphRefinerClass{class: objc.GetClass("DVT_VMUProcessObjectGraphRefiner")}
	})
	return _DvtVMUProcessObjectGraphRefinerClass
}

// GetDvtVMUProcessObjectGraphRefinerClass returns the class object for DVT_VMUProcessObjectGraphRefiner.
func GetDvtVMUProcessObjectGraphRefinerClass() DvtVMUProcessObjectGraphRefinerClass {
	return getDvtVMUProcessObjectGraphRefinerClass()
}

type DvtVMUProcessObjectGraphRefinerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUProcessObjectGraphRefinerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUProcessObjectGraphRefinerClass) Alloc() DvtVMUProcessObjectGraphRefiner {
	rv := objc.SendIfResponds[DvtVMUProcessObjectGraphRefiner](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUProcessObjectGraphRefiner.DescriptionForReferencePriority]
//   - [DvtVMUProcessObjectGraphRefiner.PrintReferencePriorityCounts]
//   - [DvtVMUProcessObjectGraphRefiner.ReferencePriorityForSourceNodeSourceOffset]
//   - [DvtVMUProcessObjectGraphRefiner.RefineWithOptions]
//   - [DvtVMUProcessObjectGraphRefiner.InitWithGraph]
type DvtVMUProcessObjectGraphRefiner struct {
	objectivec.Object
}

// DvtVMUProcessObjectGraphRefinerFromID constructs a [DvtVMUProcessObjectGraphRefiner] from an objc.ID.
func DvtVMUProcessObjectGraphRefinerFromID(id objc.ID) DvtVMUProcessObjectGraphRefiner {
	return DvtVMUProcessObjectGraphRefiner{objectivec.Object{ID: id}}
}

// DVT_VMUProcessObjectGraphRefinerFromID is an alias for [DvtVMUProcessObjectGraphRefinerFromID] for cross-framework compatibility.
func DVT_VMUProcessObjectGraphRefinerFromID(id objc.ID) DvtVMUProcessObjectGraphRefiner {
	return DvtVMUProcessObjectGraphRefinerFromID(id)
}

// Ensure DvtVMUProcessObjectGraphRefiner implements IDvtVMUProcessObjectGraphRefiner.
var _ IDvtVMUProcessObjectGraphRefiner = DvtVMUProcessObjectGraphRefiner{}

// An interface definition for the [DvtVMUProcessObjectGraphRefiner] class.
//
// # Methods
//
//   - [IDvtVMUProcessObjectGraphRefiner.DescriptionForReferencePriority]
//   - [IDvtVMUProcessObjectGraphRefiner.PrintReferencePriorityCounts]
//   - [IDvtVMUProcessObjectGraphRefiner.ReferencePriorityForSourceNodeSourceOffset]
//   - [IDvtVMUProcessObjectGraphRefiner.RefineWithOptions]
//   - [IDvtVMUProcessObjectGraphRefiner.InitWithGraph]
type IDvtVMUProcessObjectGraphRefiner interface {
	objectivec.IObject

	// Topic: Methods

	DescriptionForReferencePriority(priority uint32) string
	PrintReferencePriorityCounts()
	ReferencePriorityForSourceNodeSourceOffset(node uint32, offset uint64) uint32
	RefineWithOptions(options uint32)
	InitWithGraph(graph objectivec.IObject) DvtVMUProcessObjectGraphRefiner
}

// Init initializes the instance.
func (d DvtVMUProcessObjectGraphRefiner) Init() DvtVMUProcessObjectGraphRefiner {
	rv := objc.SendIfResponds[DvtVMUProcessObjectGraphRefiner](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUProcessObjectGraphRefiner) Autorelease() DvtVMUProcessObjectGraphRefiner {
	rv := objc.SendIfResponds[DvtVMUProcessObjectGraphRefiner](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUProcessObjectGraphRefiner creates a new DvtVMUProcessObjectGraphRefiner instance.
func NewDvtVMUProcessObjectGraphRefiner() DvtVMUProcessObjectGraphRefiner {
	class := getDvtVMUProcessObjectGraphRefinerClass()
	rv := objc.SendIfResponds[DvtVMUProcessObjectGraphRefiner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUProcessObjectGraphRefinerWithGraph(graph objectivec.IObject) DvtVMUProcessObjectGraphRefiner {
	instance := getDvtVMUProcessObjectGraphRefinerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUProcessObjectGraphRefiner{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUProcessObjectGraphRefinerFromID(rv)
}

func (d DvtVMUProcessObjectGraphRefiner) DescriptionForReferencePriority(priority uint32) string {
	rv := objc.SendIfResponds[*byte](d.ID, objc.Sel("descriptionForReferencePriority:"), priority)
	return objc.GoString(rv)
}
func (d DvtVMUProcessObjectGraphRefiner) PrintReferencePriorityCounts() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("printReferencePriorityCounts"))
}
func (d DvtVMUProcessObjectGraphRefiner) ReferencePriorityForSourceNodeSourceOffset(node uint32, offset uint64) uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("referencePriorityForSourceNode:sourceOffset:"), node, offset)
	return rv
}
func (d DvtVMUProcessObjectGraphRefiner) RefineWithOptions(options uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("refineWithOptions:"), options)
}
func (d DvtVMUProcessObjectGraphRefiner) InitWithGraph(graph objectivec.IObject) DvtVMUProcessObjectGraphRefiner {
	rv := objc.SendIfResponds[DvtVMUProcessObjectGraphRefiner](d.ID, objc.Sel("initWithGraph:"), graph)
	return rv
}
