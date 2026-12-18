// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUReverseGraphEnumerator] class.
var (
	_VMUReverseGraphEnumeratorClass     VMUReverseGraphEnumeratorClass
	_VMUReverseGraphEnumeratorClassOnce sync.Once
)

func getVMUReverseGraphEnumeratorClass() VMUReverseGraphEnumeratorClass {
	_VMUReverseGraphEnumeratorClassOnce.Do(func() {
		_VMUReverseGraphEnumeratorClass = VMUReverseGraphEnumeratorClass{class: objc.GetClass("VMUReverseGraphEnumerator")}
	})
	return _VMUReverseGraphEnumeratorClass
}

// GetVMUReverseGraphEnumeratorClass returns the class object for VMUReverseGraphEnumerator.
func GetVMUReverseGraphEnumeratorClass() VMUReverseGraphEnumeratorClass {
	return getVMUReverseGraphEnumeratorClass()
}

type VMUReverseGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUReverseGraphEnumeratorClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUReverseGraphEnumeratorClass) Alloc() VMUReverseGraphEnumerator {
	rv := objc.SendIfResponds[VMUReverseGraphEnumerator](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUReverseGraphEnumerator struct {
	VMUGraphEnumerator
}

// VMUReverseGraphEnumeratorFromID constructs a [VMUReverseGraphEnumerator] from an objc.ID.
func VMUReverseGraphEnumeratorFromID(id objc.ID) VMUReverseGraphEnumerator {
	return VMUReverseGraphEnumerator{VMUGraphEnumerator: VMUGraphEnumeratorFromID(id)}
}

// Ensure VMUReverseGraphEnumerator implements IVMUReverseGraphEnumerator.
var _ IVMUReverseGraphEnumerator = VMUReverseGraphEnumerator{}

// An interface definition for the [VMUReverseGraphEnumerator] class.
type IVMUReverseGraphEnumerator interface {
	IVMUGraphEnumerator
}

// Init initializes the instance.
func (v VMUReverseGraphEnumerator) Init() VMUReverseGraphEnumerator {
	rv := objc.SendIfResponds[VMUReverseGraphEnumerator](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUReverseGraphEnumerator) Autorelease() VMUReverseGraphEnumerator {
	rv := objc.SendIfResponds[VMUReverseGraphEnumerator](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUReverseGraphEnumerator creates a new VMUReverseGraphEnumerator instance.
func NewVMUReverseGraphEnumerator() VMUReverseGraphEnumerator {
	class := getVMUReverseGraphEnumeratorClass()
	rv := objc.SendIfResponds[VMUReverseGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUReverseGraphEnumeratorWithGraph(graph objectivec.IObject) VMUReverseGraphEnumerator {
	instance := getVMUReverseGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUReverseGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUReverseGraphEnumeratorFromID(rv)
}
