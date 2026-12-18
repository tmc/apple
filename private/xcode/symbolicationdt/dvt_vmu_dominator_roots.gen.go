// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUDominatorRoots] class.
var (
	_DvtVMUDominatorRootsClass     DvtVMUDominatorRootsClass
	_DvtVMUDominatorRootsClassOnce sync.Once
)

func getDvtVMUDominatorRootsClass() DvtVMUDominatorRootsClass {
	_DvtVMUDominatorRootsClassOnce.Do(func() {
		_DvtVMUDominatorRootsClass = DvtVMUDominatorRootsClass{class: objc.GetClass("DVT_VMUDominatorRoots")}
	})
	return _DvtVMUDominatorRootsClass
}

// GetDvtVMUDominatorRootsClass returns the class object for DVT_VMUDominatorRoots.
func GetDvtVMUDominatorRootsClass() DvtVMUDominatorRootsClass {
	return getDvtVMUDominatorRootsClass()
}

type DvtVMUDominatorRootsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUDominatorRootsClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUDominatorRootsClass) Alloc() DvtVMUDominatorRoots {
	rv := objc.SendIfResponds[DvtVMUDominatorRoots](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUDominatorRoots.InitWithDominatorGraph]
type DvtVMUDominatorRoots struct {
	foundation.NSEnumerator
}

// DvtVMUDominatorRootsFromID constructs a [DvtVMUDominatorRoots] from an objc.ID.
func DvtVMUDominatorRootsFromID(id objc.ID) DvtVMUDominatorRoots {
	return DvtVMUDominatorRoots{NSEnumerator: foundation.NSEnumeratorFromID(id)}
}

// DVT_VMUDominatorRootsFromID is an alias for [DvtVMUDominatorRootsFromID] for cross-framework compatibility.
func DVT_VMUDominatorRootsFromID(id objc.ID) DvtVMUDominatorRoots {
	return DvtVMUDominatorRootsFromID(id)
}

// Ensure DvtVMUDominatorRoots implements IDvtVMUDominatorRoots.
var _ IDvtVMUDominatorRoots = DvtVMUDominatorRoots{}

// An interface definition for the [DvtVMUDominatorRoots] class.
//
// # Methods
//
//   - [IDvtVMUDominatorRoots.InitWithDominatorGraph]
type IDvtVMUDominatorRoots interface {
	foundation.INSEnumerator

	// Topic: Methods

	InitWithDominatorGraph(graph objectivec.IObject) DvtVMUDominatorRoots
}

// Init initializes the instance.
func (d DvtVMUDominatorRoots) Init() DvtVMUDominatorRoots {
	rv := objc.SendIfResponds[DvtVMUDominatorRoots](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUDominatorRoots) Autorelease() DvtVMUDominatorRoots {
	rv := objc.SendIfResponds[DvtVMUDominatorRoots](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUDominatorRoots creates a new DvtVMUDominatorRoots instance.
func NewDvtVMUDominatorRoots() DvtVMUDominatorRoots {
	class := getDvtVMUDominatorRootsClass()
	rv := objc.SendIfResponds[DvtVMUDominatorRoots](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUDominatorRootsWithDominatorGraph(graph objectivec.IObject) DvtVMUDominatorRoots {
	instance := getDvtVMUDominatorRootsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDominatorGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDominatorRoots{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDominatorGraph:"), graph)
	return DvtVMUDominatorRootsFromID(rv)
}

func (d DvtVMUDominatorRoots) InitWithDominatorGraph(graph objectivec.IObject) DvtVMUDominatorRoots {
	rv := objc.SendIfResponds[DvtVMUDominatorRoots](d.ID, objc.Sel("initWithDominatorGraph:"), graph)
	return rv
}
