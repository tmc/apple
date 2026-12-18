// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUDominatedByGraphEnumerator] class.
var (
	_DvtVMUDominatedByGraphEnumeratorClass     DvtVMUDominatedByGraphEnumeratorClass
	_DvtVMUDominatedByGraphEnumeratorClassOnce sync.Once
)

func getDvtVMUDominatedByGraphEnumeratorClass() DvtVMUDominatedByGraphEnumeratorClass {
	_DvtVMUDominatedByGraphEnumeratorClassOnce.Do(func() {
		_DvtVMUDominatedByGraphEnumeratorClass = DvtVMUDominatedByGraphEnumeratorClass{class: objc.GetClass("DVT_VMUDominatedByGraphEnumerator")}
	})
	return _DvtVMUDominatedByGraphEnumeratorClass
}

// GetDvtVMUDominatedByGraphEnumeratorClass returns the class object for DVT_VMUDominatedByGraphEnumerator.
func GetDvtVMUDominatedByGraphEnumeratorClass() DvtVMUDominatedByGraphEnumeratorClass {
	return getDvtVMUDominatedByGraphEnumeratorClass()
}

type DvtVMUDominatedByGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUDominatedByGraphEnumeratorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUDominatedByGraphEnumeratorClass) Alloc() DvtVMUDominatedByGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUDominatedByGraphEnumerator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUDominatedByGraphEnumerator.InitWithGraphDominatorGraph]
type DvtVMUDominatedByGraphEnumerator struct {
	DvtVMUGraphEnumerator
}

// DvtVMUDominatedByGraphEnumeratorFromID constructs a [DvtVMUDominatedByGraphEnumerator] from an objc.ID.
func DvtVMUDominatedByGraphEnumeratorFromID(id objc.ID) DvtVMUDominatedByGraphEnumerator {
	return DvtVMUDominatedByGraphEnumerator{DvtVMUGraphEnumerator: DvtVMUGraphEnumeratorFromID(id)}
}

// DVT_VMUDominatedByGraphEnumeratorFromID is an alias for [DvtVMUDominatedByGraphEnumeratorFromID] for cross-framework compatibility.
func DVT_VMUDominatedByGraphEnumeratorFromID(id objc.ID) DvtVMUDominatedByGraphEnumerator {
	return DvtVMUDominatedByGraphEnumeratorFromID(id)
}

// Ensure DvtVMUDominatedByGraphEnumerator implements IDvtVMUDominatedByGraphEnumerator.
var _ IDvtVMUDominatedByGraphEnumerator = DvtVMUDominatedByGraphEnumerator{}

// An interface definition for the [DvtVMUDominatedByGraphEnumerator] class.
//
// # Methods
//
//   - [IDvtVMUDominatedByGraphEnumerator.InitWithGraphDominatorGraph]
type IDvtVMUDominatedByGraphEnumerator interface {
	IDvtVMUGraphEnumerator

	// Topic: Methods

	InitWithGraphDominatorGraph(graph objectivec.IObject, graph2 objectivec.IObject) DvtVMUDominatedByGraphEnumerator
}

// Init initializes the instance.
func (d DvtVMUDominatedByGraphEnumerator) Init() DvtVMUDominatedByGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUDominatedByGraphEnumerator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUDominatedByGraphEnumerator) Autorelease() DvtVMUDominatedByGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUDominatedByGraphEnumerator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUDominatedByGraphEnumerator creates a new DvtVMUDominatedByGraphEnumerator instance.
func NewDvtVMUDominatedByGraphEnumerator() DvtVMUDominatedByGraphEnumerator {
	class := getDvtVMUDominatedByGraphEnumeratorClass()
	rv := objc.SendIfResponds[DvtVMUDominatedByGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUDominatedByGraphEnumeratorWithGraph(graph objectivec.IObject) DvtVMUDominatedByGraphEnumerator {
	instance := getDvtVMUDominatedByGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDominatedByGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUDominatedByGraphEnumeratorFromID(rv)
}

func NewDvtVMUDominatedByGraphEnumeratorWithGraphDominatorGraph(graph objectivec.IObject, graph2 objectivec.IObject) DvtVMUDominatedByGraphEnumerator {
	instance := getDvtVMUDominatedByGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:dominatorGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDominatedByGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:dominatorGraph:"), graph, graph2)
	return DvtVMUDominatedByGraphEnumeratorFromID(rv)
}

func (d DvtVMUDominatedByGraphEnumerator) InitWithGraphDominatorGraph(graph objectivec.IObject, graph2 objectivec.IObject) DvtVMUDominatedByGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUDominatedByGraphEnumerator](d.ID, objc.Sel("initWithGraph:dominatorGraph:"), graph, graph2)
	return rv
}
