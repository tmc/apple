// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUDominatesGraphEnumerator] class.
var (
	_DvtVMUDominatesGraphEnumeratorClass     DvtVMUDominatesGraphEnumeratorClass
	_DvtVMUDominatesGraphEnumeratorClassOnce sync.Once
)

func getDvtVMUDominatesGraphEnumeratorClass() DvtVMUDominatesGraphEnumeratorClass {
	_DvtVMUDominatesGraphEnumeratorClassOnce.Do(func() {
		_DvtVMUDominatesGraphEnumeratorClass = DvtVMUDominatesGraphEnumeratorClass{class: objc.GetClass("DVT_VMUDominatesGraphEnumerator")}
	})
	return _DvtVMUDominatesGraphEnumeratorClass
}

// GetDvtVMUDominatesGraphEnumeratorClass returns the class object for DVT_VMUDominatesGraphEnumerator.
func GetDvtVMUDominatesGraphEnumeratorClass() DvtVMUDominatesGraphEnumeratorClass {
	return getDvtVMUDominatesGraphEnumeratorClass()
}

type DvtVMUDominatesGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUDominatesGraphEnumeratorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUDominatesGraphEnumeratorClass) Alloc() DvtVMUDominatesGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUDominatesGraphEnumerator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUDominatesGraphEnumerator.InitWithGraphDominatorGraph]
type DvtVMUDominatesGraphEnumerator struct {
	DvtVMUGraphEnumerator
}

// DvtVMUDominatesGraphEnumeratorFromID constructs a [DvtVMUDominatesGraphEnumerator] from an objc.ID.
func DvtVMUDominatesGraphEnumeratorFromID(id objc.ID) DvtVMUDominatesGraphEnumerator {
	return DvtVMUDominatesGraphEnumerator{DvtVMUGraphEnumerator: DvtVMUGraphEnumeratorFromID(id)}
}

// DVT_VMUDominatesGraphEnumeratorFromID is an alias for [DvtVMUDominatesGraphEnumeratorFromID] for cross-framework compatibility.
func DVT_VMUDominatesGraphEnumeratorFromID(id objc.ID) DvtVMUDominatesGraphEnumerator {
	return DvtVMUDominatesGraphEnumeratorFromID(id)
}

// Ensure DvtVMUDominatesGraphEnumerator implements IDvtVMUDominatesGraphEnumerator.
var _ IDvtVMUDominatesGraphEnumerator = DvtVMUDominatesGraphEnumerator{}

// An interface definition for the [DvtVMUDominatesGraphEnumerator] class.
//
// # Methods
//
//   - [IDvtVMUDominatesGraphEnumerator.InitWithGraphDominatorGraph]
type IDvtVMUDominatesGraphEnumerator interface {
	IDvtVMUGraphEnumerator

	// Topic: Methods

	InitWithGraphDominatorGraph(graph objectivec.IObject, graph2 objectivec.IObject) DvtVMUDominatesGraphEnumerator
}

// Init initializes the instance.
func (d DvtVMUDominatesGraphEnumerator) Init() DvtVMUDominatesGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUDominatesGraphEnumerator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUDominatesGraphEnumerator) Autorelease() DvtVMUDominatesGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUDominatesGraphEnumerator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUDominatesGraphEnumerator creates a new DvtVMUDominatesGraphEnumerator instance.
func NewDvtVMUDominatesGraphEnumerator() DvtVMUDominatesGraphEnumerator {
	class := getDvtVMUDominatesGraphEnumeratorClass()
	rv := objc.SendIfResponds[DvtVMUDominatesGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUDominatesGraphEnumeratorWithGraph(graph objectivec.IObject) DvtVMUDominatesGraphEnumerator {
	instance := getDvtVMUDominatesGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDominatesGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUDominatesGraphEnumeratorFromID(rv)
}

func NewDvtVMUDominatesGraphEnumeratorWithGraphDominatorGraph(graph objectivec.IObject, graph2 objectivec.IObject) DvtVMUDominatesGraphEnumerator {
	instance := getDvtVMUDominatesGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:dominatorGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDominatesGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:dominatorGraph:"), graph, graph2)
	return DvtVMUDominatesGraphEnumeratorFromID(rv)
}

func (d DvtVMUDominatesGraphEnumerator) InitWithGraphDominatorGraph(graph objectivec.IObject, graph2 objectivec.IObject) DvtVMUDominatesGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUDominatesGraphEnumerator](d.ID, objc.Sel("initWithGraph:dominatorGraph:"), graph, graph2)
	return rv
}
