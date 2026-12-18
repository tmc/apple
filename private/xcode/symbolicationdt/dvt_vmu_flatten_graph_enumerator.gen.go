// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUFlattenGraphEnumerator] class.
var (
	_DvtVMUFlattenGraphEnumeratorClass     DvtVMUFlattenGraphEnumeratorClass
	_DvtVMUFlattenGraphEnumeratorClassOnce sync.Once
)

func getDvtVMUFlattenGraphEnumeratorClass() DvtVMUFlattenGraphEnumeratorClass {
	_DvtVMUFlattenGraphEnumeratorClassOnce.Do(func() {
		_DvtVMUFlattenGraphEnumeratorClass = DvtVMUFlattenGraphEnumeratorClass{class: objc.GetClass("DVT_VMUFlattenGraphEnumerator")}
	})
	return _DvtVMUFlattenGraphEnumeratorClass
}

// GetDvtVMUFlattenGraphEnumeratorClass returns the class object for DVT_VMUFlattenGraphEnumerator.
func GetDvtVMUFlattenGraphEnumeratorClass() DvtVMUFlattenGraphEnumeratorClass {
	return getDvtVMUFlattenGraphEnumeratorClass()
}

type DvtVMUFlattenGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUFlattenGraphEnumeratorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUFlattenGraphEnumeratorClass) Alloc() DvtVMUFlattenGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUFlattenGraphEnumerator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUFlattenGraphEnumerator.InitWithGraphGraphEnumerator]
type DvtVMUFlattenGraphEnumerator struct {
	DvtVMUGraphEnumerator
}

// DvtVMUFlattenGraphEnumeratorFromID constructs a [DvtVMUFlattenGraphEnumerator] from an objc.ID.
func DvtVMUFlattenGraphEnumeratorFromID(id objc.ID) DvtVMUFlattenGraphEnumerator {
	return DvtVMUFlattenGraphEnumerator{DvtVMUGraphEnumerator: DvtVMUGraphEnumeratorFromID(id)}
}

// DVT_VMUFlattenGraphEnumeratorFromID is an alias for [DvtVMUFlattenGraphEnumeratorFromID] for cross-framework compatibility.
func DVT_VMUFlattenGraphEnumeratorFromID(id objc.ID) DvtVMUFlattenGraphEnumerator {
	return DvtVMUFlattenGraphEnumeratorFromID(id)
}

// Ensure DvtVMUFlattenGraphEnumerator implements IDvtVMUFlattenGraphEnumerator.
var _ IDvtVMUFlattenGraphEnumerator = DvtVMUFlattenGraphEnumerator{}

// An interface definition for the [DvtVMUFlattenGraphEnumerator] class.
//
// # Methods
//
//   - [IDvtVMUFlattenGraphEnumerator.InitWithGraphGraphEnumerator]
type IDvtVMUFlattenGraphEnumerator interface {
	IDvtVMUGraphEnumerator

	// Topic: Methods

	InitWithGraphGraphEnumerator(graph objectivec.IObject, enumerator objectivec.IObject) DvtVMUFlattenGraphEnumerator
}

// Init initializes the instance.
func (d DvtVMUFlattenGraphEnumerator) Init() DvtVMUFlattenGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUFlattenGraphEnumerator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUFlattenGraphEnumerator) Autorelease() DvtVMUFlattenGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUFlattenGraphEnumerator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUFlattenGraphEnumerator creates a new DvtVMUFlattenGraphEnumerator instance.
func NewDvtVMUFlattenGraphEnumerator() DvtVMUFlattenGraphEnumerator {
	class := getDvtVMUFlattenGraphEnumeratorClass()
	rv := objc.SendIfResponds[DvtVMUFlattenGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUFlattenGraphEnumeratorWithGraph(graph objectivec.IObject) DvtVMUFlattenGraphEnumerator {
	instance := getDvtVMUFlattenGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFlattenGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUFlattenGraphEnumeratorFromID(rv)
}

func NewDvtVMUFlattenGraphEnumeratorWithGraphGraphEnumerator(graph objectivec.IObject, enumerator objectivec.IObject) DvtVMUFlattenGraphEnumerator {
	instance := getDvtVMUFlattenGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:graphEnumerator:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUFlattenGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:graphEnumerator:"), graph, enumerator)
	return DvtVMUFlattenGraphEnumeratorFromID(rv)
}

func (d DvtVMUFlattenGraphEnumerator) InitWithGraphGraphEnumerator(graph objectivec.IObject, enumerator objectivec.IObject) DvtVMUFlattenGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUFlattenGraphEnumerator](d.ID, objc.Sel("initWithGraph:graphEnumerator:"), graph, enumerator)
	return rv
}
