// Code generated from Apple documentation for MetalPerformanceShaders. DO NOT EDIT.

package metalperformanceshaders

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [MPSNNScaleNode] class.
var (
	_MPSNNScaleNodeClass     MPSNNScaleNodeClass
	_MPSNNScaleNodeClassOnce sync.Once
)

func getMPSNNScaleNodeClass() MPSNNScaleNodeClass {
	_MPSNNScaleNodeClassOnce.Do(func() {
		_MPSNNScaleNodeClass = MPSNNScaleNodeClass{class: objc.GetClass("MPSNNScaleNode")}
	})
	return _MPSNNScaleNodeClass
}

// GetMPSNNScaleNodeClass returns the class object for MPSNNScaleNode.
func GetMPSNNScaleNodeClass() MPSNNScaleNodeClass {
	return getMPSNNScaleNodeClass()
}

type MPSNNScaleNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MPSNNScaleNodeClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MPSNNScaleNodeClass) Alloc() MPSNNScaleNode {
	rv := objc.Send[MPSNNScaleNode](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// Abstract node representing an image resampling filter.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNNScaleNode
type MPSNNScaleNode struct {
	MPSNNFilterNode
}

// MPSNNScaleNodeFromID constructs a [MPSNNScaleNode] from an objc.ID.
//
// Abstract node representing an image resampling filter.
func MPSNNScaleNodeFromID(id objc.ID) MPSNNScaleNode {
	return MPSNNScaleNode{MPSNNFilterNode: MPSNNFilterNodeFromID(id)}
}

// NOTE: MPSNNScaleNode adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [MPSNNScaleNode] class.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNNScaleNode
type IMPSNNScaleNode interface {
	IMPSNNFilterNode
}

// Init initializes the instance.
func (s MPSNNScaleNode) Init() MPSNNScaleNode {
	rv := objc.Send[MPSNNScaleNode](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s MPSNNScaleNode) Autorelease() MPSNNScaleNode {
	rv := objc.Send[MPSNNScaleNode](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewMPSNNScaleNode creates a new MPSNNScaleNode instance.
func NewMPSNNScaleNode() MPSNNScaleNode {
	class := getMPSNNScaleNodeClass()
	rv := objc.Send[MPSNNScaleNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewMPSNNScaleNode instead.
var NewScaleNode = NewMPSNNScaleNode
