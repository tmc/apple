// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUDirectDominees] class.
var (
	_DvtVMUDirectDomineesClass     DvtVMUDirectDomineesClass
	_DvtVMUDirectDomineesClassOnce sync.Once
)

func getDvtVMUDirectDomineesClass() DvtVMUDirectDomineesClass {
	_DvtVMUDirectDomineesClassOnce.Do(func() {
		_DvtVMUDirectDomineesClass = DvtVMUDirectDomineesClass{class: objc.GetClass("DVT_VMUDirectDominees")}
	})
	return _DvtVMUDirectDomineesClass
}

// GetDvtVMUDirectDomineesClass returns the class object for DVT_VMUDirectDominees.
func GetDvtVMUDirectDomineesClass() DvtVMUDirectDomineesClass {
	return getDvtVMUDirectDomineesClass()
}

type DvtVMUDirectDomineesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUDirectDomineesClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUDirectDomineesClass) Alloc() DvtVMUDirectDominees {
	rv := objc.SendIfResponds[DvtVMUDirectDominees](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUDirectDominees.InitWithDominatorGraphRootNode]
type DvtVMUDirectDominees struct {
	foundation.NSEnumerator
}

// DvtVMUDirectDomineesFromID constructs a [DvtVMUDirectDominees] from an objc.ID.
func DvtVMUDirectDomineesFromID(id objc.ID) DvtVMUDirectDominees {
	return DvtVMUDirectDominees{NSEnumerator: foundation.NSEnumeratorFromID(id)}
}

// DVT_VMUDirectDomineesFromID is an alias for [DvtVMUDirectDomineesFromID] for cross-framework compatibility.
func DVT_VMUDirectDomineesFromID(id objc.ID) DvtVMUDirectDominees {
	return DvtVMUDirectDomineesFromID(id)
}

// Ensure DvtVMUDirectDominees implements IDvtVMUDirectDominees.
var _ IDvtVMUDirectDominees = DvtVMUDirectDominees{}

// An interface definition for the [DvtVMUDirectDominees] class.
//
// # Methods
//
//   - [IDvtVMUDirectDominees.InitWithDominatorGraphRootNode]
type IDvtVMUDirectDominees interface {
	foundation.INSEnumerator

	// Topic: Methods

	InitWithDominatorGraphRootNode(graph objectivec.IObject, node uint32) DvtVMUDirectDominees
}

// Init initializes the instance.
func (d DvtVMUDirectDominees) Init() DvtVMUDirectDominees {
	rv := objc.SendIfResponds[DvtVMUDirectDominees](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUDirectDominees) Autorelease() DvtVMUDirectDominees {
	rv := objc.SendIfResponds[DvtVMUDirectDominees](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUDirectDominees creates a new DvtVMUDirectDominees instance.
func NewDvtVMUDirectDominees() DvtVMUDirectDominees {
	class := getDvtVMUDirectDomineesClass()
	rv := objc.SendIfResponds[DvtVMUDirectDominees](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUDirectDomineesWithDominatorGraphRootNode(graph objectivec.IObject, node uint32) DvtVMUDirectDominees {
	instance := getDvtVMUDirectDomineesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDominatorGraph:rootNode:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDirectDominees{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDominatorGraph:rootNode:"), graph, node)
	return DvtVMUDirectDomineesFromID(rv)
}

func (d DvtVMUDirectDominees) InitWithDominatorGraphRootNode(graph objectivec.IObject, node uint32) DvtVMUDirectDominees {
	rv := objc.SendIfResponds[DvtVMUDirectDominees](d.ID, objc.Sel("initWithDominatorGraph:rootNode:"), graph, node)
	return rv
}
