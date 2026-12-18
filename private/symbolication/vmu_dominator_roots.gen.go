// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUDominatorRoots] class.
var (
	_VMUDominatorRootsClass     VMUDominatorRootsClass
	_VMUDominatorRootsClassOnce sync.Once
)

func getVMUDominatorRootsClass() VMUDominatorRootsClass {
	_VMUDominatorRootsClassOnce.Do(func() {
		_VMUDominatorRootsClass = VMUDominatorRootsClass{class: objc.GetClass("VMUDominatorRoots")}
	})
	return _VMUDominatorRootsClass
}

// GetVMUDominatorRootsClass returns the class object for VMUDominatorRoots.
func GetVMUDominatorRootsClass() VMUDominatorRootsClass {
	return getVMUDominatorRootsClass()
}

type VMUDominatorRootsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUDominatorRootsClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUDominatorRootsClass) Alloc() VMUDominatorRoots {
	rv := objc.SendIfResponds[VMUDominatorRoots](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUDominatorRoots.InitWithDominatorGraph]
type VMUDominatorRoots struct {
	foundation.NSEnumerator
}

// VMUDominatorRootsFromID constructs a [VMUDominatorRoots] from an objc.ID.
func VMUDominatorRootsFromID(id objc.ID) VMUDominatorRoots {
	return VMUDominatorRoots{NSEnumerator: foundation.NSEnumeratorFromID(id)}
}

// Ensure VMUDominatorRoots implements IVMUDominatorRoots.
var _ IVMUDominatorRoots = VMUDominatorRoots{}

// An interface definition for the [VMUDominatorRoots] class.
//
// # Methods
//
//   - [IVMUDominatorRoots.InitWithDominatorGraph]
type IVMUDominatorRoots interface {
	foundation.INSEnumerator

	// Topic: Methods

	InitWithDominatorGraph(graph objectivec.IObject) VMUDominatorRoots
}

// Init initializes the instance.
func (v VMUDominatorRoots) Init() VMUDominatorRoots {
	rv := objc.SendIfResponds[VMUDominatorRoots](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUDominatorRoots) Autorelease() VMUDominatorRoots {
	rv := objc.SendIfResponds[VMUDominatorRoots](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUDominatorRoots creates a new VMUDominatorRoots instance.
func NewVMUDominatorRoots() VMUDominatorRoots {
	class := getVMUDominatorRootsClass()
	rv := objc.SendIfResponds[VMUDominatorRoots](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUDominatorRootsWithDominatorGraph(graph objectivec.IObject) VMUDominatorRoots {
	instance := getVMUDominatorRootsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDominatorGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDominatorRoots{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDominatorGraph:"), graph)
	return VMUDominatorRootsFromID(rv)
}

func (v VMUDominatorRoots) InitWithDominatorGraph(graph objectivec.IObject) VMUDominatorRoots {
	rv := objc.SendIfResponds[VMUDominatorRoots](v.ID, objc.Sel("initWithDominatorGraph:"), graph)
	return rv
}
