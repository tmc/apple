// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUInverseDepthGraphEnumerator] class.
var (
	_DvtVMUInverseDepthGraphEnumeratorClass     DvtVMUInverseDepthGraphEnumeratorClass
	_DvtVMUInverseDepthGraphEnumeratorClassOnce sync.Once
)

func getDvtVMUInverseDepthGraphEnumeratorClass() DvtVMUInverseDepthGraphEnumeratorClass {
	_DvtVMUInverseDepthGraphEnumeratorClassOnce.Do(func() {
		_DvtVMUInverseDepthGraphEnumeratorClass = DvtVMUInverseDepthGraphEnumeratorClass{class: objc.GetClass("DVT_VMUInverseDepthGraphEnumerator")}
	})
	return _DvtVMUInverseDepthGraphEnumeratorClass
}

// GetDvtVMUInverseDepthGraphEnumeratorClass returns the class object for DVT_VMUInverseDepthGraphEnumerator.
func GetDvtVMUInverseDepthGraphEnumeratorClass() DvtVMUInverseDepthGraphEnumeratorClass {
	return getDvtVMUInverseDepthGraphEnumeratorClass()
}

type DvtVMUInverseDepthGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUInverseDepthGraphEnumeratorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUInverseDepthGraphEnumeratorClass) Alloc() DvtVMUInverseDepthGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUInverseDepthGraphEnumerator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUInverseDepthGraphEnumerator.InitWithGraphDepthGraph]
type DvtVMUInverseDepthGraphEnumerator struct {
	DvtVMUGraphEnumerator
}

// DvtVMUInverseDepthGraphEnumeratorFromID constructs a [DvtVMUInverseDepthGraphEnumerator] from an objc.ID.
func DvtVMUInverseDepthGraphEnumeratorFromID(id objc.ID) DvtVMUInverseDepthGraphEnumerator {
	return DvtVMUInverseDepthGraphEnumerator{DvtVMUGraphEnumerator: DvtVMUGraphEnumeratorFromID(id)}
}

// DVT_VMUInverseDepthGraphEnumeratorFromID is an alias for [DvtVMUInverseDepthGraphEnumeratorFromID] for cross-framework compatibility.
func DVT_VMUInverseDepthGraphEnumeratorFromID(id objc.ID) DvtVMUInverseDepthGraphEnumerator {
	return DvtVMUInverseDepthGraphEnumeratorFromID(id)
}

// Ensure DvtVMUInverseDepthGraphEnumerator implements IDvtVMUInverseDepthGraphEnumerator.
var _ IDvtVMUInverseDepthGraphEnumerator = DvtVMUInverseDepthGraphEnumerator{}

// An interface definition for the [DvtVMUInverseDepthGraphEnumerator] class.
//
// # Methods
//
//   - [IDvtVMUInverseDepthGraphEnumerator.InitWithGraphDepthGraph]
type IDvtVMUInverseDepthGraphEnumerator interface {
	IDvtVMUGraphEnumerator

	// Topic: Methods

	InitWithGraphDepthGraph(graph objectivec.IObject, graph2 objectivec.IObject) DvtVMUInverseDepthGraphEnumerator
}

// Init initializes the instance.
func (d DvtVMUInverseDepthGraphEnumerator) Init() DvtVMUInverseDepthGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUInverseDepthGraphEnumerator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUInverseDepthGraphEnumerator) Autorelease() DvtVMUInverseDepthGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUInverseDepthGraphEnumerator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUInverseDepthGraphEnumerator creates a new DvtVMUInverseDepthGraphEnumerator instance.
func NewDvtVMUInverseDepthGraphEnumerator() DvtVMUInverseDepthGraphEnumerator {
	class := getDvtVMUInverseDepthGraphEnumeratorClass()
	rv := objc.SendIfResponds[DvtVMUInverseDepthGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUInverseDepthGraphEnumeratorWithGraph(graph objectivec.IObject) DvtVMUInverseDepthGraphEnumerator {
	instance := getDvtVMUInverseDepthGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUInverseDepthGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUInverseDepthGraphEnumeratorFromID(rv)
}

func NewDvtVMUInverseDepthGraphEnumeratorWithGraphDepthGraph(graph objectivec.IObject, graph2 objectivec.IObject) DvtVMUInverseDepthGraphEnumerator {
	instance := getDvtVMUInverseDepthGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:depthGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUInverseDepthGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:depthGraph:"), graph, graph2)
	return DvtVMUInverseDepthGraphEnumeratorFromID(rv)
}

func (d DvtVMUInverseDepthGraphEnumerator) InitWithGraphDepthGraph(graph objectivec.IObject, graph2 objectivec.IObject) DvtVMUInverseDepthGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUInverseDepthGraphEnumerator](d.ID, objc.Sel("initWithGraph:depthGraph:"), graph, graph2)
	return rv
}
