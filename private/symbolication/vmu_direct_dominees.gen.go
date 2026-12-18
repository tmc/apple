// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUDirectDominees] class.
var (
	_VMUDirectDomineesClass     VMUDirectDomineesClass
	_VMUDirectDomineesClassOnce sync.Once
)

func getVMUDirectDomineesClass() VMUDirectDomineesClass {
	_VMUDirectDomineesClassOnce.Do(func() {
		_VMUDirectDomineesClass = VMUDirectDomineesClass{class: objc.GetClass("VMUDirectDominees")}
	})
	return _VMUDirectDomineesClass
}

// GetVMUDirectDomineesClass returns the class object for VMUDirectDominees.
func GetVMUDirectDomineesClass() VMUDirectDomineesClass {
	return getVMUDirectDomineesClass()
}

type VMUDirectDomineesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUDirectDomineesClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUDirectDomineesClass) Alloc() VMUDirectDominees {
	rv := objc.SendIfResponds[VMUDirectDominees](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUDirectDominees.InitWithDominatorGraphRootNode]
type VMUDirectDominees struct {
	foundation.NSEnumerator
}

// VMUDirectDomineesFromID constructs a [VMUDirectDominees] from an objc.ID.
func VMUDirectDomineesFromID(id objc.ID) VMUDirectDominees {
	return VMUDirectDominees{NSEnumerator: foundation.NSEnumeratorFromID(id)}
}

// Ensure VMUDirectDominees implements IVMUDirectDominees.
var _ IVMUDirectDominees = VMUDirectDominees{}

// An interface definition for the [VMUDirectDominees] class.
//
// # Methods
//
//   - [IVMUDirectDominees.InitWithDominatorGraphRootNode]
type IVMUDirectDominees interface {
	foundation.INSEnumerator

	// Topic: Methods

	InitWithDominatorGraphRootNode(graph objectivec.IObject, node uint32) VMUDirectDominees
}

// Init initializes the instance.
func (v VMUDirectDominees) Init() VMUDirectDominees {
	rv := objc.SendIfResponds[VMUDirectDominees](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUDirectDominees) Autorelease() VMUDirectDominees {
	rv := objc.SendIfResponds[VMUDirectDominees](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUDirectDominees creates a new VMUDirectDominees instance.
func NewVMUDirectDominees() VMUDirectDominees {
	class := getVMUDirectDomineesClass()
	rv := objc.SendIfResponds[VMUDirectDominees](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUDirectDomineesWithDominatorGraphRootNode(graph objectivec.IObject, node uint32) VMUDirectDominees {
	instance := getVMUDirectDomineesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDominatorGraph:rootNode:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDirectDominees{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDominatorGraph:rootNode:"), graph, node)
	return VMUDirectDomineesFromID(rv)
}

func (v VMUDirectDominees) InitWithDominatorGraphRootNode(graph objectivec.IObject, node uint32) VMUDirectDominees {
	rv := objc.SendIfResponds[VMUDirectDominees](v.ID, objc.Sel("initWithDominatorGraph:rootNode:"), graph, node)
	return rv
}
