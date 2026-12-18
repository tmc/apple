// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUFlattenGraphEnumerator] class.
var (
	_VMUFlattenGraphEnumeratorClass     VMUFlattenGraphEnumeratorClass
	_VMUFlattenGraphEnumeratorClassOnce sync.Once
)

func getVMUFlattenGraphEnumeratorClass() VMUFlattenGraphEnumeratorClass {
	_VMUFlattenGraphEnumeratorClassOnce.Do(func() {
		_VMUFlattenGraphEnumeratorClass = VMUFlattenGraphEnumeratorClass{class: objc.GetClass("VMUFlattenGraphEnumerator")}
	})
	return _VMUFlattenGraphEnumeratorClass
}

// GetVMUFlattenGraphEnumeratorClass returns the class object for VMUFlattenGraphEnumerator.
func GetVMUFlattenGraphEnumeratorClass() VMUFlattenGraphEnumeratorClass {
	return getVMUFlattenGraphEnumeratorClass()
}

type VMUFlattenGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUFlattenGraphEnumeratorClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUFlattenGraphEnumeratorClass) Alloc() VMUFlattenGraphEnumerator {
	rv := objc.SendIfResponds[VMUFlattenGraphEnumerator](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUFlattenGraphEnumerator.InitWithGraphGraphEnumerator]
type VMUFlattenGraphEnumerator struct {
	VMUGraphEnumerator
}

// VMUFlattenGraphEnumeratorFromID constructs a [VMUFlattenGraphEnumerator] from an objc.ID.
func VMUFlattenGraphEnumeratorFromID(id objc.ID) VMUFlattenGraphEnumerator {
	return VMUFlattenGraphEnumerator{VMUGraphEnumerator: VMUGraphEnumeratorFromID(id)}
}

// Ensure VMUFlattenGraphEnumerator implements IVMUFlattenGraphEnumerator.
var _ IVMUFlattenGraphEnumerator = VMUFlattenGraphEnumerator{}

// An interface definition for the [VMUFlattenGraphEnumerator] class.
//
// # Methods
//
//   - [IVMUFlattenGraphEnumerator.InitWithGraphGraphEnumerator]
type IVMUFlattenGraphEnumerator interface {
	IVMUGraphEnumerator

	// Topic: Methods

	InitWithGraphGraphEnumerator(graph objectivec.IObject, enumerator objectivec.IObject) VMUFlattenGraphEnumerator
}

// Init initializes the instance.
func (v VMUFlattenGraphEnumerator) Init() VMUFlattenGraphEnumerator {
	rv := objc.SendIfResponds[VMUFlattenGraphEnumerator](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUFlattenGraphEnumerator) Autorelease() VMUFlattenGraphEnumerator {
	rv := objc.SendIfResponds[VMUFlattenGraphEnumerator](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUFlattenGraphEnumerator creates a new VMUFlattenGraphEnumerator instance.
func NewVMUFlattenGraphEnumerator() VMUFlattenGraphEnumerator {
	class := getVMUFlattenGraphEnumeratorClass()
	rv := objc.SendIfResponds[VMUFlattenGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUFlattenGraphEnumeratorWithGraph(graph objectivec.IObject) VMUFlattenGraphEnumerator {
	instance := getVMUFlattenGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFlattenGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUFlattenGraphEnumeratorFromID(rv)
}

func NewVMUFlattenGraphEnumeratorWithGraphGraphEnumerator(graph objectivec.IObject, enumerator objectivec.IObject) VMUFlattenGraphEnumerator {
	instance := getVMUFlattenGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:graphEnumerator:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUFlattenGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:graphEnumerator:"), graph, enumerator)
	return VMUFlattenGraphEnumeratorFromID(rv)
}

func (v VMUFlattenGraphEnumerator) InitWithGraphGraphEnumerator(graph objectivec.IObject, enumerator objectivec.IObject) VMUFlattenGraphEnumerator {
	rv := objc.SendIfResponds[VMUFlattenGraphEnumerator](v.ID, objc.Sel("initWithGraph:graphEnumerator:"), graph, enumerator)
	return rv
}
