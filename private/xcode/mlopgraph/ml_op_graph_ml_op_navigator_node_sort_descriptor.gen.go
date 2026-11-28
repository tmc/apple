// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpNavigatorNodeSortDescriptor] class.
var (
	_MLOpGraphMLOpNavigatorNodeSortDescriptorClass     MLOpGraphMLOpNavigatorNodeSortDescriptorClass
	_MLOpGraphMLOpNavigatorNodeSortDescriptorClassOnce sync.Once
)

func getMLOpGraphMLOpNavigatorNodeSortDescriptorClass() MLOpGraphMLOpNavigatorNodeSortDescriptorClass {
	_MLOpGraphMLOpNavigatorNodeSortDescriptorClassOnce.Do(func() {
		_MLOpGraphMLOpNavigatorNodeSortDescriptorClass = MLOpGraphMLOpNavigatorNodeSortDescriptorClass{class: objc.GetClass("MLOpGraph.MLOpNavigatorNodeSortDescriptor")}
	})
	return _MLOpGraphMLOpNavigatorNodeSortDescriptorClass
}

// GetMLOpGraphMLOpNavigatorNodeSortDescriptorClass returns the class object for MLOpGraph.MLOpNavigatorNodeSortDescriptor.
func GetMLOpGraphMLOpNavigatorNodeSortDescriptorClass() MLOpGraphMLOpNavigatorNodeSortDescriptorClass {
	return getMLOpGraphMLOpNavigatorNodeSortDescriptorClass()
}

type MLOpGraphMLOpNavigatorNodeSortDescriptorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpNavigatorNodeSortDescriptorClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpNavigatorNodeSortDescriptorClass) Alloc() MLOpGraphMLOpNavigatorNodeSortDescriptor {
	rv := objc.SendIfResponds[MLOpGraphMLOpNavigatorNodeSortDescriptor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpNavigatorNodeSortDescriptor struct {
	objectivec.Object
}

// MLOpGraphMLOpNavigatorNodeSortDescriptorFromID constructs a [MLOpGraphMLOpNavigatorNodeSortDescriptor] from an objc.ID.
func MLOpGraphMLOpNavigatorNodeSortDescriptorFromID(id objc.ID) MLOpGraphMLOpNavigatorNodeSortDescriptor {
	return MLOpGraphMLOpNavigatorNodeSortDescriptor{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpNavigatorNodeSortDescriptor implements IMLOpGraphMLOpNavigatorNodeSortDescriptor.
var _ IMLOpGraphMLOpNavigatorNodeSortDescriptor = MLOpGraphMLOpNavigatorNodeSortDescriptor{}

// An interface definition for the [MLOpGraphMLOpNavigatorNodeSortDescriptor] class.
type IMLOpGraphMLOpNavigatorNodeSortDescriptor interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpNavigatorNodeSortDescriptor) Autorelease() MLOpGraphMLOpNavigatorNodeSortDescriptor {
	rv := objc.SendIfResponds[MLOpGraphMLOpNavigatorNodeSortDescriptor](m.ID, objc.Sel("autorelease"))
	return rv
}
