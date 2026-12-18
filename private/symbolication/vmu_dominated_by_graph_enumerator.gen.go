// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUDominatedByGraphEnumerator] class.
var (
	_VMUDominatedByGraphEnumeratorClass     VMUDominatedByGraphEnumeratorClass
	_VMUDominatedByGraphEnumeratorClassOnce sync.Once
)

func getVMUDominatedByGraphEnumeratorClass() VMUDominatedByGraphEnumeratorClass {
	_VMUDominatedByGraphEnumeratorClassOnce.Do(func() {
		_VMUDominatedByGraphEnumeratorClass = VMUDominatedByGraphEnumeratorClass{class: objc.GetClass("VMUDominatedByGraphEnumerator")}
	})
	return _VMUDominatedByGraphEnumeratorClass
}

// GetVMUDominatedByGraphEnumeratorClass returns the class object for VMUDominatedByGraphEnumerator.
func GetVMUDominatedByGraphEnumeratorClass() VMUDominatedByGraphEnumeratorClass {
	return getVMUDominatedByGraphEnumeratorClass()
}

type VMUDominatedByGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUDominatedByGraphEnumeratorClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUDominatedByGraphEnumeratorClass) Alloc() VMUDominatedByGraphEnumerator {
	rv := objc.SendIfResponds[VMUDominatedByGraphEnumerator](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUDominatedByGraphEnumerator.InitWithGraphDominatorGraph]
type VMUDominatedByGraphEnumerator struct {
	VMUGraphEnumerator
}

// VMUDominatedByGraphEnumeratorFromID constructs a [VMUDominatedByGraphEnumerator] from an objc.ID.
func VMUDominatedByGraphEnumeratorFromID(id objc.ID) VMUDominatedByGraphEnumerator {
	return VMUDominatedByGraphEnumerator{VMUGraphEnumerator: VMUGraphEnumeratorFromID(id)}
}

// Ensure VMUDominatedByGraphEnumerator implements IVMUDominatedByGraphEnumerator.
var _ IVMUDominatedByGraphEnumerator = VMUDominatedByGraphEnumerator{}

// An interface definition for the [VMUDominatedByGraphEnumerator] class.
//
// # Methods
//
//   - [IVMUDominatedByGraphEnumerator.InitWithGraphDominatorGraph]
type IVMUDominatedByGraphEnumerator interface {
	IVMUGraphEnumerator

	// Topic: Methods

	InitWithGraphDominatorGraph(graph objectivec.IObject, graph2 objectivec.IObject) VMUDominatedByGraphEnumerator
}

// Init initializes the instance.
func (v VMUDominatedByGraphEnumerator) Init() VMUDominatedByGraphEnumerator {
	rv := objc.SendIfResponds[VMUDominatedByGraphEnumerator](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUDominatedByGraphEnumerator) Autorelease() VMUDominatedByGraphEnumerator {
	rv := objc.SendIfResponds[VMUDominatedByGraphEnumerator](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUDominatedByGraphEnumerator creates a new VMUDominatedByGraphEnumerator instance.
func NewVMUDominatedByGraphEnumerator() VMUDominatedByGraphEnumerator {
	class := getVMUDominatedByGraphEnumeratorClass()
	rv := objc.SendIfResponds[VMUDominatedByGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUDominatedByGraphEnumeratorWithGraph(graph objectivec.IObject) VMUDominatedByGraphEnumerator {
	instance := getVMUDominatedByGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDominatedByGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUDominatedByGraphEnumeratorFromID(rv)
}

func NewVMUDominatedByGraphEnumeratorWithGraphDominatorGraph(graph objectivec.IObject, graph2 objectivec.IObject) VMUDominatedByGraphEnumerator {
	instance := getVMUDominatedByGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:dominatorGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDominatedByGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:dominatorGraph:"), graph, graph2)
	return VMUDominatedByGraphEnumeratorFromID(rv)
}

func (v VMUDominatedByGraphEnumerator) InitWithGraphDominatorGraph(graph objectivec.IObject, graph2 objectivec.IObject) VMUDominatedByGraphEnumerator {
	rv := objc.SendIfResponds[VMUDominatedByGraphEnumerator](v.ID, objc.Sel("initWithGraph:dominatorGraph:"), graph, graph2)
	return rv
}
