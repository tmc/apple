// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUDepthGraphEnumerator] class.
var (
	_DvtVMUDepthGraphEnumeratorClass     DvtVMUDepthGraphEnumeratorClass
	_DvtVMUDepthGraphEnumeratorClassOnce sync.Once
)

func getDvtVMUDepthGraphEnumeratorClass() DvtVMUDepthGraphEnumeratorClass {
	_DvtVMUDepthGraphEnumeratorClassOnce.Do(func() {
		_DvtVMUDepthGraphEnumeratorClass = DvtVMUDepthGraphEnumeratorClass{class: objc.GetClass("DVT_VMUDepthGraphEnumerator")}
	})
	return _DvtVMUDepthGraphEnumeratorClass
}

// GetDvtVMUDepthGraphEnumeratorClass returns the class object for DVT_VMUDepthGraphEnumerator.
func GetDvtVMUDepthGraphEnumeratorClass() DvtVMUDepthGraphEnumeratorClass {
	return getDvtVMUDepthGraphEnumeratorClass()
}

type DvtVMUDepthGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUDepthGraphEnumeratorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUDepthGraphEnumeratorClass) Alloc() DvtVMUDepthGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUDepthGraphEnumerator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUDepthGraphEnumerator.InitWithGraphDepthGraph]
type DvtVMUDepthGraphEnumerator struct {
	DvtVMUGraphEnumerator
}

// DvtVMUDepthGraphEnumeratorFromID constructs a [DvtVMUDepthGraphEnumerator] from an objc.ID.
func DvtVMUDepthGraphEnumeratorFromID(id objc.ID) DvtVMUDepthGraphEnumerator {
	return DvtVMUDepthGraphEnumerator{DvtVMUGraphEnumerator: DvtVMUGraphEnumeratorFromID(id)}
}

// DVT_VMUDepthGraphEnumeratorFromID is an alias for [DvtVMUDepthGraphEnumeratorFromID] for cross-framework compatibility.
func DVT_VMUDepthGraphEnumeratorFromID(id objc.ID) DvtVMUDepthGraphEnumerator {
	return DvtVMUDepthGraphEnumeratorFromID(id)
}

// Ensure DvtVMUDepthGraphEnumerator implements IDvtVMUDepthGraphEnumerator.
var _ IDvtVMUDepthGraphEnumerator = DvtVMUDepthGraphEnumerator{}

// An interface definition for the [DvtVMUDepthGraphEnumerator] class.
//
// # Methods
//
//   - [IDvtVMUDepthGraphEnumerator.InitWithGraphDepthGraph]
type IDvtVMUDepthGraphEnumerator interface {
	IDvtVMUGraphEnumerator

	// Topic: Methods

	InitWithGraphDepthGraph(graph objectivec.IObject, graph2 objectivec.IObject) DvtVMUDepthGraphEnumerator
}

// Init initializes the instance.
func (d DvtVMUDepthGraphEnumerator) Init() DvtVMUDepthGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUDepthGraphEnumerator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUDepthGraphEnumerator) Autorelease() DvtVMUDepthGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUDepthGraphEnumerator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUDepthGraphEnumerator creates a new DvtVMUDepthGraphEnumerator instance.
func NewDvtVMUDepthGraphEnumerator() DvtVMUDepthGraphEnumerator {
	class := getDvtVMUDepthGraphEnumeratorClass()
	rv := objc.SendIfResponds[DvtVMUDepthGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUDepthGraphEnumeratorWithGraph(graph objectivec.IObject) DvtVMUDepthGraphEnumerator {
	instance := getDvtVMUDepthGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDepthGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUDepthGraphEnumeratorFromID(rv)
}

func NewDvtVMUDepthGraphEnumeratorWithGraphDepthGraph(graph objectivec.IObject, graph2 objectivec.IObject) DvtVMUDepthGraphEnumerator {
	instance := getDvtVMUDepthGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:depthGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDepthGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:depthGraph:"), graph, graph2)
	return DvtVMUDepthGraphEnumeratorFromID(rv)
}

func (d DvtVMUDepthGraphEnumerator) InitWithGraphDepthGraph(graph objectivec.IObject, graph2 objectivec.IObject) DvtVMUDepthGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUDepthGraphEnumerator](d.ID, objc.Sel("initWithGraph:depthGraph:"), graph, graph2)
	return rv
}
