// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpNavigatorNodeSortDescriptor] class.
var (
	_MLOpNavigatorNodeSortDescriptorClass     MLOpNavigatorNodeSortDescriptorClass
	_MLOpNavigatorNodeSortDescriptorClassOnce sync.Once
)

func getMLOpNavigatorNodeSortDescriptorClass() MLOpNavigatorNodeSortDescriptorClass {
	_MLOpNavigatorNodeSortDescriptorClassOnce.Do(func() {
		_MLOpNavigatorNodeSortDescriptorClass = MLOpNavigatorNodeSortDescriptorClass{class: objc.GetClass("_TtC9MLOpGraph31MLOpNavigatorNodeSortDescriptor")}
	})
	return _MLOpNavigatorNodeSortDescriptorClass
}

// GetMLOpNavigatorNodeSortDescriptorClass returns the class object for _TtC9MLOpGraph31MLOpNavigatorNodeSortDescriptor.
func GetMLOpNavigatorNodeSortDescriptorClass() MLOpNavigatorNodeSortDescriptorClass {
	return getMLOpNavigatorNodeSortDescriptorClass()
}

type MLOpNavigatorNodeSortDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpNavigatorNodeSortDescriptorClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpNavigatorNodeSortDescriptorClass) Alloc() MLOpNavigatorNodeSortDescriptor {
	rv := objc.SendIfResponds[MLOpNavigatorNodeSortDescriptor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpNavigatorNodeSortDescriptor struct {
	objectivec.Object
}

// MLOpNavigatorNodeSortDescriptorFromID constructs a [MLOpNavigatorNodeSortDescriptor] from an objc.ID.
func MLOpNavigatorNodeSortDescriptorFromID(id objc.ID) MLOpNavigatorNodeSortDescriptor {
	return MLOpNavigatorNodeSortDescriptor{objectivec.Object{ID: id}}
}

// NOTE: MLOpNavigatorNodeSortDescriptor struct embeds objectivec.Object (parent type unavailable) but
// IMLOpNavigatorNodeSortDescriptor embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpNavigatorNodeSortDescriptor] class.
type IMLOpNavigatorNodeSortDescriptor interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpNavigatorNodeSortDescriptor) Init() MLOpNavigatorNodeSortDescriptor {
	rv := objc.SendIfResponds[MLOpNavigatorNodeSortDescriptor](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpNavigatorNodeSortDescriptor) Autorelease() MLOpNavigatorNodeSortDescriptor {
	rv := objc.SendIfResponds[MLOpNavigatorNodeSortDescriptor](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpNavigatorNodeSortDescriptor creates a new MLOpNavigatorNodeSortDescriptor instance.
func NewMLOpNavigatorNodeSortDescriptor() MLOpNavigatorNodeSortDescriptor {
	class := getMLOpNavigatorNodeSortDescriptorClass()
	rv := objc.SendIfResponds[MLOpNavigatorNodeSortDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}
