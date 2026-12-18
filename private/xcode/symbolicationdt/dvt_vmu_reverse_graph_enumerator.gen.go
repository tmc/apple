// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUReverseGraphEnumerator] class.
var (
	_DvtVMUReverseGraphEnumeratorClass     DvtVMUReverseGraphEnumeratorClass
	_DvtVMUReverseGraphEnumeratorClassOnce sync.Once
)

func getDvtVMUReverseGraphEnumeratorClass() DvtVMUReverseGraphEnumeratorClass {
	_DvtVMUReverseGraphEnumeratorClassOnce.Do(func() {
		_DvtVMUReverseGraphEnumeratorClass = DvtVMUReverseGraphEnumeratorClass{class: objc.GetClass("DVT_VMUReverseGraphEnumerator")}
	})
	return _DvtVMUReverseGraphEnumeratorClass
}

// GetDvtVMUReverseGraphEnumeratorClass returns the class object for DVT_VMUReverseGraphEnumerator.
func GetDvtVMUReverseGraphEnumeratorClass() DvtVMUReverseGraphEnumeratorClass {
	return getDvtVMUReverseGraphEnumeratorClass()
}

type DvtVMUReverseGraphEnumeratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUReverseGraphEnumeratorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUReverseGraphEnumeratorClass) Alloc() DvtVMUReverseGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUReverseGraphEnumerator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMUReverseGraphEnumerator struct {
	DvtVMUGraphEnumerator
}

// DvtVMUReverseGraphEnumeratorFromID constructs a [DvtVMUReverseGraphEnumerator] from an objc.ID.
func DvtVMUReverseGraphEnumeratorFromID(id objc.ID) DvtVMUReverseGraphEnumerator {
	return DvtVMUReverseGraphEnumerator{DvtVMUGraphEnumerator: DvtVMUGraphEnumeratorFromID(id)}
}

// DVT_VMUReverseGraphEnumeratorFromID is an alias for [DvtVMUReverseGraphEnumeratorFromID] for cross-framework compatibility.
func DVT_VMUReverseGraphEnumeratorFromID(id objc.ID) DvtVMUReverseGraphEnumerator {
	return DvtVMUReverseGraphEnumeratorFromID(id)
}

// Ensure DvtVMUReverseGraphEnumerator implements IDvtVMUReverseGraphEnumerator.
var _ IDvtVMUReverseGraphEnumerator = DvtVMUReverseGraphEnumerator{}

// An interface definition for the [DvtVMUReverseGraphEnumerator] class.
type IDvtVMUReverseGraphEnumerator interface {
	IDvtVMUGraphEnumerator
}

// Init initializes the instance.
func (d DvtVMUReverseGraphEnumerator) Init() DvtVMUReverseGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUReverseGraphEnumerator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUReverseGraphEnumerator) Autorelease() DvtVMUReverseGraphEnumerator {
	rv := objc.SendIfResponds[DvtVMUReverseGraphEnumerator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUReverseGraphEnumerator creates a new DvtVMUReverseGraphEnumerator instance.
func NewDvtVMUReverseGraphEnumerator() DvtVMUReverseGraphEnumerator {
	class := getDvtVMUReverseGraphEnumeratorClass()
	rv := objc.SendIfResponds[DvtVMUReverseGraphEnumerator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUReverseGraphEnumeratorWithGraph(graph objectivec.IObject) DvtVMUReverseGraphEnumerator {
	instance := getDvtVMUReverseGraphEnumeratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUReverseGraphEnumerator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUReverseGraphEnumeratorFromID(rv)
}
