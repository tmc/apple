// Code generated from Apple documentation for MetalPerformanceShaders. DO NOT EDIT.

package metalperformanceshaders

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MPSNNMultiplicationNode] class.
var (
	_MPSNNMultiplicationNodeClass     MPSNNMultiplicationNodeClass
	_MPSNNMultiplicationNodeClassOnce sync.Once
)

func getMPSNNMultiplicationNodeClass() MPSNNMultiplicationNodeClass {
	_MPSNNMultiplicationNodeClassOnce.Do(func() {
		_MPSNNMultiplicationNodeClass = MPSNNMultiplicationNodeClass{class: objc.GetClass("MPSNNMultiplicationNode")}
	})
	return _MPSNNMultiplicationNodeClass
}

// GetMPSNNMultiplicationNodeClass returns the class object for MPSNNMultiplicationNode.
func GetMPSNNMultiplicationNodeClass() MPSNNMultiplicationNodeClass {
	return getMPSNNMultiplicationNodeClass()
}

type MPSNNMultiplicationNodeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MPSNNMultiplicationNodeClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MPSNNMultiplicationNodeClass) Alloc() MPSNNMultiplicationNode {
	rv := objc.Send[MPSNNMultiplicationNode](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// A representation of a multiplication operator.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNNMultiplicationNode
type MPSNNMultiplicationNode struct {
	MPSNNBinaryArithmeticNode
}

// MPSNNMultiplicationNodeFromID constructs a [MPSNNMultiplicationNode] from an objc.ID.
//
// A representation of a multiplication operator.
func MPSNNMultiplicationNodeFromID(id objc.ID) MPSNNMultiplicationNode {
	return MPSNNMultiplicationNode{MPSNNBinaryArithmeticNode: MPSNNBinaryArithmeticNodeFromID(id)}
}

// NOTE: MPSNNMultiplicationNode adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [MPSNNMultiplicationNode] class.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNNMultiplicationNode
type IMPSNNMultiplicationNode interface {
	IMPSNNBinaryArithmeticNode
}

// Init initializes the instance.
func (m MPSNNMultiplicationNode) Init() MPSNNMultiplicationNode {
	rv := objc.Send[MPSNNMultiplicationNode](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MPSNNMultiplicationNode) Autorelease() MPSNNMultiplicationNode {
	rv := objc.Send[MPSNNMultiplicationNode](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMPSNNMultiplicationNode creates a new MPSNNMultiplicationNode instance.
func NewMPSNNMultiplicationNode() MPSNNMultiplicationNode {
	class := getMPSNNMultiplicationNodeClass()
	rv := objc.Send[MPSNNMultiplicationNode](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewMPSNNMultiplicationNode] instead.
//
//go:fix inline
func NewMultiplicationNode() MPSNNMultiplicationNode {
	return NewMPSNNMultiplicationNode()
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNNBinaryArithmeticNode/init(leftSource:rightSource:)
func NewMPSNNMultiplicationNodeWithLeftSourceRightSource(left IMPSNNImageNode, right IMPSNNImageNode) MPSNNMultiplicationNode {
	instance := getMPSNNMultiplicationNodeClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithLeftSource:rightSource:"), left, right)
	return MPSNNMultiplicationNodeFromID(rv)
}

// Deprecated: Use [NewMPSNNMultiplicationNodeWithLeftSourceRightSource] instead.
//
//go:fix inline
func NewMultiplicationNodeWithLeftSourceRightSource(left IMPSNNImageNode, right IMPSNNImageNode) MPSNNMultiplicationNode {
	return NewMPSNNMultiplicationNodeWithLeftSourceRightSource(left, right)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNNBinaryArithmeticNode/init(sources:)
func NewMPSNNMultiplicationNodeWithSources(sourceNodes []MPSNNImageNode) MPSNNMultiplicationNode {
	instance := getMPSNNMultiplicationNodeClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithSources:"), objectivec.IObjectSliceToNSArray(sourceNodes))
	return MPSNNMultiplicationNodeFromID(rv)
}

// Deprecated: Use [NewMPSNNMultiplicationNodeWithSources] instead.
//
//go:fix inline
func NewMultiplicationNodeWithSources(sourceNodes []MPSNNImageNode) MPSNNMultiplicationNode {
	return NewMPSNNMultiplicationNodeWithSources(sourceNodes)
}
