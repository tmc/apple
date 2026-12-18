// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUInverseDepthGraphEnumerator] class.
var (
	_VMUInverseDepthGraphEnumeratorClass     VMUInverseDepthGraphEnumeratorClass
	_VMUInverseDepthGraphEnumeratorClassOnce sync.Once
)

func getVMUInverseDepthGraphEnumeratorClass() VMUInverseDepthGraphEnumeratorClass {
	_VMUInverseDepthGraphEnumeratorClassOnce.Do(func() {
		_VMUInverseDepthGraphEnumeratorClass = VMUInverseDepthGraphEnumeratorClass{class: objc.GetClass("VMUInverseDepthGraphEnumerator")}
	})
	return _VMUInverseDepthGraphEnumeratorClass
}

// GetVMUInverseDepthGraphEnumeratorClass returns the class object for VMUInverseDepthGraphEnumerator.
func GetVMUInverseDepthGraphEnumeratorClass() VMUInverseDepthGraphEnumeratorClass {
	return getVMUInverseDepthGraphEnumeratorClass()
}

type VMUInverseDepthGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUInverseDepthGraphEnumeratorClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUInverseDepthGraphEnumeratorClass) Alloc() VMUInverseDepthGraphEnumerator {
	rv := objc.SendIfResponds[VMUInverseDepthGraphEnumerator](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUInverseDepthGraphEnumerator.InitWithGraphDepthGraph]
type VMUInverseDepthGraphEnumerator struct {
	VMUGraphEnumerator
}

// VMUInverseDepthGraphEnumeratorFromID constructs a [VMUInverseDepthGraphEnumerator] from an objc.ID.
func VMUInverseDepthGraphEnumeratorFromID(id objc.ID) VMUInverseDepthGraphEnumerator {
	return VMUInverseDepthGraphEnumerator{VMUGraphEnumerator: VMUGraphEnumeratorFromID(id)}
}

// Ensure VMUInverseDepthGraphEnumerator implements IVMUInverseDepthGraphEnumerator.
var _ IVMUInverseDepthGraphEnumerator = VMUInverseDepthGraphEnumerator{}

// An interface definition for the [VMUInverseDepthGraphEnumerator] class.
//
// # Methods
//
//   - [IVMUInverseDepthGraphEnumerator.InitWithGraphDepthGraph]
type IVMUInverseDepthGraphEnumerator interface {
	IVMUGraphEnumerator

	// Topic: Methods

	InitWithGraphDepthGraph(graph objectivec.IObject, graph2 objectivec.IObject) VMUInverseDepthGraphEnumerator
}

// Init initializes the instance.
func (v VMUInverseDepthGraphEnumerator) Init() VMUInverseDepthGraphEnumerator {
	rv := objc.SendIfResponds[VMUInverseDepthGraphEnumerator](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUInverseDepthGraphEnumerator) Autorelease() VMUInverseDepthGraphEnumerator {
	rv := objc.SendIfResponds[VMUInverseDepthGraphEnumerator](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUInverseDepthGraphEnumerator creates a new VMUInverseDepthGraphEnumerator instance.
func NewVMUInverseDepthGraphEnumerator() VMUInverseDepthGraphEnumerator {
	class := getVMUInverseDepthGraphEnumeratorClass()
	rv := objc.SendIfResponds[VMUInverseDepthGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUInverseDepthGraphEnumeratorWithGraph(graph objectivec.IObject) VMUInverseDepthGraphEnumerator {
	instance := getVMUInverseDepthGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUInverseDepthGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUInverseDepthGraphEnumeratorFromID(rv)
}

func NewVMUInverseDepthGraphEnumeratorWithGraphDepthGraph(graph objectivec.IObject, graph2 objectivec.IObject) VMUInverseDepthGraphEnumerator {
	instance := getVMUInverseDepthGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:depthGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUInverseDepthGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:depthGraph:"), graph, graph2)
	return VMUInverseDepthGraphEnumeratorFromID(rv)
}

func (v VMUInverseDepthGraphEnumerator) InitWithGraphDepthGraph(graph objectivec.IObject, graph2 objectivec.IObject) VMUInverseDepthGraphEnumerator {
	rv := objc.SendIfResponds[VMUInverseDepthGraphEnumerator](v.ID, objc.Sel("initWithGraph:depthGraph:"), graph, graph2)
	return rv
}
