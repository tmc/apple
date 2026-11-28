// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [MLOpGraphMLOpNodeOutputPort] class.
var (
	_MLOpGraphMLOpNodeOutputPortClass     MLOpGraphMLOpNodeOutputPortClass
	_MLOpGraphMLOpNodeOutputPortClassOnce sync.Once
)

func getMLOpGraphMLOpNodeOutputPortClass() MLOpGraphMLOpNodeOutputPortClass {
	_MLOpGraphMLOpNodeOutputPortClassOnce.Do(func() {
		_MLOpGraphMLOpNodeOutputPortClass = MLOpGraphMLOpNodeOutputPortClass{class: objc.GetClass("MLOpGraph.MLOpNodeOutputPort")}
	})
	return _MLOpGraphMLOpNodeOutputPortClass
}

// GetMLOpGraphMLOpNodeOutputPortClass returns the class object for MLOpGraph.MLOpNodeOutputPort.
func GetMLOpGraphMLOpNodeOutputPortClass() MLOpGraphMLOpNodeOutputPortClass {
	return getMLOpGraphMLOpNodeOutputPortClass()
}

type MLOpGraphMLOpNodeOutputPortClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpNodeOutputPortClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpNodeOutputPortClass) Alloc() MLOpGraphMLOpNodeOutputPort {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodeOutputPort](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpNodeOutputPort struct {
	MLOpGraphMLOpNodePort
}

// MLOpGraphMLOpNodeOutputPortFromID constructs a [MLOpGraphMLOpNodeOutputPort] from an objc.ID.
func MLOpGraphMLOpNodeOutputPortFromID(id objc.ID) MLOpGraphMLOpNodeOutputPort {
	return MLOpGraphMLOpNodeOutputPort{MLOpGraphMLOpNodePort: MLOpGraphMLOpNodePortFromID(id)}
}

// Ensure MLOpGraphMLOpNodeOutputPort implements IMLOpGraphMLOpNodeOutputPort.
var _ IMLOpGraphMLOpNodeOutputPort = MLOpGraphMLOpNodeOutputPort{}

// An interface definition for the [MLOpGraphMLOpNodeOutputPort] class.
type IMLOpGraphMLOpNodeOutputPort interface {
	IMLOpGraphMLOpNodePort
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpNodeOutputPort) Autorelease() MLOpGraphMLOpNodeOutputPort {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodeOutputPort](m.ID, objc.Sel("autorelease"))
	return rv
}
