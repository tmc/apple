// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUDominatesGraphEnumerator] class.
var (
	_VMUDominatesGraphEnumeratorClass     VMUDominatesGraphEnumeratorClass
	_VMUDominatesGraphEnumeratorClassOnce sync.Once
)

func getVMUDominatesGraphEnumeratorClass() VMUDominatesGraphEnumeratorClass {
	_VMUDominatesGraphEnumeratorClassOnce.Do(func() {
		_VMUDominatesGraphEnumeratorClass = VMUDominatesGraphEnumeratorClass{class: objc.GetClass("VMUDominatesGraphEnumerator")}
	})
	return _VMUDominatesGraphEnumeratorClass
}

// GetVMUDominatesGraphEnumeratorClass returns the class object for VMUDominatesGraphEnumerator.
func GetVMUDominatesGraphEnumeratorClass() VMUDominatesGraphEnumeratorClass {
	return getVMUDominatesGraphEnumeratorClass()
}

type VMUDominatesGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUDominatesGraphEnumeratorClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUDominatesGraphEnumeratorClass) Alloc() VMUDominatesGraphEnumerator {
	rv := objc.SendIfResponds[VMUDominatesGraphEnumerator](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUDominatesGraphEnumerator.InitWithGraphDominatorGraph]
type VMUDominatesGraphEnumerator struct {
	VMUGraphEnumerator
}

// VMUDominatesGraphEnumeratorFromID constructs a [VMUDominatesGraphEnumerator] from an objc.ID.
func VMUDominatesGraphEnumeratorFromID(id objc.ID) VMUDominatesGraphEnumerator {
	return VMUDominatesGraphEnumerator{VMUGraphEnumerator: VMUGraphEnumeratorFromID(id)}
}

// Ensure VMUDominatesGraphEnumerator implements IVMUDominatesGraphEnumerator.
var _ IVMUDominatesGraphEnumerator = VMUDominatesGraphEnumerator{}

// An interface definition for the [VMUDominatesGraphEnumerator] class.
//
// # Methods
//
//   - [IVMUDominatesGraphEnumerator.InitWithGraphDominatorGraph]
type IVMUDominatesGraphEnumerator interface {
	IVMUGraphEnumerator

	// Topic: Methods

	InitWithGraphDominatorGraph(graph objectivec.IObject, graph2 objectivec.IObject) VMUDominatesGraphEnumerator
}

// Init initializes the instance.
func (v VMUDominatesGraphEnumerator) Init() VMUDominatesGraphEnumerator {
	rv := objc.SendIfResponds[VMUDominatesGraphEnumerator](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUDominatesGraphEnumerator) Autorelease() VMUDominatesGraphEnumerator {
	rv := objc.SendIfResponds[VMUDominatesGraphEnumerator](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUDominatesGraphEnumerator creates a new VMUDominatesGraphEnumerator instance.
func NewVMUDominatesGraphEnumerator() VMUDominatesGraphEnumerator {
	class := getVMUDominatesGraphEnumeratorClass()
	rv := objc.SendIfResponds[VMUDominatesGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUDominatesGraphEnumeratorWithGraph(graph objectivec.IObject) VMUDominatesGraphEnumerator {
	instance := getVMUDominatesGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDominatesGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUDominatesGraphEnumeratorFromID(rv)
}

func NewVMUDominatesGraphEnumeratorWithGraphDominatorGraph(graph objectivec.IObject, graph2 objectivec.IObject) VMUDominatesGraphEnumerator {
	instance := getVMUDominatesGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:dominatorGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDominatesGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:dominatorGraph:"), graph, graph2)
	return VMUDominatesGraphEnumeratorFromID(rv)
}

func (v VMUDominatesGraphEnumerator) InitWithGraphDominatorGraph(graph objectivec.IObject, graph2 objectivec.IObject) VMUDominatesGraphEnumerator {
	rv := objc.SendIfResponds[VMUDominatesGraphEnumerator](v.ID, objc.Sel("initWithGraph:dominatorGraph:"), graph, graph2)
	return rv
}
