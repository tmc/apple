// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUProcessObjectGraphRefiner] class.
var (
	_VMUProcessObjectGraphRefinerClass     VMUProcessObjectGraphRefinerClass
	_VMUProcessObjectGraphRefinerClassOnce sync.Once
)

func getVMUProcessObjectGraphRefinerClass() VMUProcessObjectGraphRefinerClass {
	_VMUProcessObjectGraphRefinerClassOnce.Do(func() {
		_VMUProcessObjectGraphRefinerClass = VMUProcessObjectGraphRefinerClass{class: objc.GetClass("VMUProcessObjectGraphRefiner")}
	})
	return _VMUProcessObjectGraphRefinerClass
}

// GetVMUProcessObjectGraphRefinerClass returns the class object for VMUProcessObjectGraphRefiner.
func GetVMUProcessObjectGraphRefinerClass() VMUProcessObjectGraphRefinerClass {
	return getVMUProcessObjectGraphRefinerClass()
}

type VMUProcessObjectGraphRefinerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUProcessObjectGraphRefinerClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUProcessObjectGraphRefinerClass) Alloc() VMUProcessObjectGraphRefiner {
	rv := objc.SendIfResponds[VMUProcessObjectGraphRefiner](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUProcessObjectGraphRefiner.DescriptionForReferencePriority]
//   - [VMUProcessObjectGraphRefiner.PrintReferencePriorityCounts]
//   - [VMUProcessObjectGraphRefiner.ReferencePriorityForSourceNodeSourceOffset]
//   - [VMUProcessObjectGraphRefiner.RefineWithOptions]
//   - [VMUProcessObjectGraphRefiner.InitWithGraph]
type VMUProcessObjectGraphRefiner struct {
	objectivec.Object
}

// VMUProcessObjectGraphRefinerFromID constructs a [VMUProcessObjectGraphRefiner] from an objc.ID.
func VMUProcessObjectGraphRefinerFromID(id objc.ID) VMUProcessObjectGraphRefiner {
	return VMUProcessObjectGraphRefiner{objectivec.Object{ID: id}}
}

// Ensure VMUProcessObjectGraphRefiner implements IVMUProcessObjectGraphRefiner.
var _ IVMUProcessObjectGraphRefiner = VMUProcessObjectGraphRefiner{}

// An interface definition for the [VMUProcessObjectGraphRefiner] class.
//
// # Methods
//
//   - [IVMUProcessObjectGraphRefiner.DescriptionForReferencePriority]
//   - [IVMUProcessObjectGraphRefiner.PrintReferencePriorityCounts]
//   - [IVMUProcessObjectGraphRefiner.ReferencePriorityForSourceNodeSourceOffset]
//   - [IVMUProcessObjectGraphRefiner.RefineWithOptions]
//   - [IVMUProcessObjectGraphRefiner.InitWithGraph]
type IVMUProcessObjectGraphRefiner interface {
	objectivec.IObject

	// Topic: Methods

	DescriptionForReferencePriority(priority uint32) string
	PrintReferencePriorityCounts()
	ReferencePriorityForSourceNodeSourceOffset(node uint32, offset uint64) uint32
	RefineWithOptions(options uint32)
	InitWithGraph(graph objectivec.IObject) VMUProcessObjectGraphRefiner
}

// Init initializes the instance.
func (v VMUProcessObjectGraphRefiner) Init() VMUProcessObjectGraphRefiner {
	rv := objc.SendIfResponds[VMUProcessObjectGraphRefiner](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUProcessObjectGraphRefiner) Autorelease() VMUProcessObjectGraphRefiner {
	rv := objc.SendIfResponds[VMUProcessObjectGraphRefiner](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUProcessObjectGraphRefiner creates a new VMUProcessObjectGraphRefiner instance.
func NewVMUProcessObjectGraphRefiner() VMUProcessObjectGraphRefiner {
	class := getVMUProcessObjectGraphRefinerClass()
	rv := objc.SendIfResponds[VMUProcessObjectGraphRefiner](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUProcessObjectGraphRefinerWithGraph(graph objectivec.IObject) VMUProcessObjectGraphRefiner {
	instance := getVMUProcessObjectGraphRefinerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUProcessObjectGraphRefiner{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUProcessObjectGraphRefinerFromID(rv)
}

func (v VMUProcessObjectGraphRefiner) DescriptionForReferencePriority(priority uint32) string {
	rv := objc.SendIfResponds[*byte](v.ID, objc.Sel("descriptionForReferencePriority:"), priority)
	return objc.GoString(rv)
}
func (v VMUProcessObjectGraphRefiner) PrintReferencePriorityCounts() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("printReferencePriorityCounts"))
}
func (v VMUProcessObjectGraphRefiner) ReferencePriorityForSourceNodeSourceOffset(node uint32, offset uint64) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("referencePriorityForSourceNode:sourceOffset:"), node, offset)
	return rv
}
func (v VMUProcessObjectGraphRefiner) RefineWithOptions(options uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("refineWithOptions:"), options)
}
func (v VMUProcessObjectGraphRefiner) InitWithGraph(graph objectivec.IObject) VMUProcessObjectGraphRefiner {
	rv := objc.SendIfResponds[VMUProcessObjectGraphRefiner](v.ID, objc.Sel("initWithGraph:"), graph)
	return rv
}
