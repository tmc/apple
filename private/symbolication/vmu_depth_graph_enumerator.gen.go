// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUDepthGraphEnumerator] class.
var (
	_VMUDepthGraphEnumeratorClass     VMUDepthGraphEnumeratorClass
	_VMUDepthGraphEnumeratorClassOnce sync.Once
)

func getVMUDepthGraphEnumeratorClass() VMUDepthGraphEnumeratorClass {
	_VMUDepthGraphEnumeratorClassOnce.Do(func() {
		_VMUDepthGraphEnumeratorClass = VMUDepthGraphEnumeratorClass{class: objc.GetClass("VMUDepthGraphEnumerator")}
	})
	return _VMUDepthGraphEnumeratorClass
}

// GetVMUDepthGraphEnumeratorClass returns the class object for VMUDepthGraphEnumerator.
func GetVMUDepthGraphEnumeratorClass() VMUDepthGraphEnumeratorClass {
	return getVMUDepthGraphEnumeratorClass()
}

type VMUDepthGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUDepthGraphEnumeratorClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUDepthGraphEnumeratorClass) Alloc() VMUDepthGraphEnumerator {
	rv := objc.SendIfResponds[VMUDepthGraphEnumerator](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUDepthGraphEnumerator.InitWithGraphDepthGraph]
type VMUDepthGraphEnumerator struct {
	VMUGraphEnumerator
}

// VMUDepthGraphEnumeratorFromID constructs a [VMUDepthGraphEnumerator] from an objc.ID.
func VMUDepthGraphEnumeratorFromID(id objc.ID) VMUDepthGraphEnumerator {
	return VMUDepthGraphEnumerator{VMUGraphEnumerator: VMUGraphEnumeratorFromID(id)}
}

// Ensure VMUDepthGraphEnumerator implements IVMUDepthGraphEnumerator.
var _ IVMUDepthGraphEnumerator = VMUDepthGraphEnumerator{}

// An interface definition for the [VMUDepthGraphEnumerator] class.
//
// # Methods
//
//   - [IVMUDepthGraphEnumerator.InitWithGraphDepthGraph]
type IVMUDepthGraphEnumerator interface {
	IVMUGraphEnumerator

	// Topic: Methods

	InitWithGraphDepthGraph(graph objectivec.IObject, graph2 objectivec.IObject) VMUDepthGraphEnumerator
}

// Init initializes the instance.
func (v VMUDepthGraphEnumerator) Init() VMUDepthGraphEnumerator {
	rv := objc.SendIfResponds[VMUDepthGraphEnumerator](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUDepthGraphEnumerator) Autorelease() VMUDepthGraphEnumerator {
	rv := objc.SendIfResponds[VMUDepthGraphEnumerator](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUDepthGraphEnumerator creates a new VMUDepthGraphEnumerator instance.
func NewVMUDepthGraphEnumerator() VMUDepthGraphEnumerator {
	class := getVMUDepthGraphEnumeratorClass()
	rv := objc.SendIfResponds[VMUDepthGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUDepthGraphEnumeratorWithGraph(graph objectivec.IObject) VMUDepthGraphEnumerator {
	instance := getVMUDepthGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDepthGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUDepthGraphEnumeratorFromID(rv)
}

func NewVMUDepthGraphEnumeratorWithGraphDepthGraph(graph objectivec.IObject, graph2 objectivec.IObject) VMUDepthGraphEnumerator {
	instance := getVMUDepthGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:depthGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDepthGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:depthGraph:"), graph, graph2)
	return VMUDepthGraphEnumeratorFromID(rv)
}

func (v VMUDepthGraphEnumerator) InitWithGraphDepthGraph(graph objectivec.IObject, graph2 objectivec.IObject) VMUDepthGraphEnumerator {
	rv := objc.SendIfResponds[VMUDepthGraphEnumerator](v.ID, objc.Sel("initWithGraph:depthGraph:"), graph, graph2)
	return rv
}
