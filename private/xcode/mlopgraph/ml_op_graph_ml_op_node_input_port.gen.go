// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [MLOpGraphMLOpNodeInputPort] class.
var (
	_MLOpGraphMLOpNodeInputPortClass     MLOpGraphMLOpNodeInputPortClass
	_MLOpGraphMLOpNodeInputPortClassOnce sync.Once
)

func getMLOpGraphMLOpNodeInputPortClass() MLOpGraphMLOpNodeInputPortClass {
	_MLOpGraphMLOpNodeInputPortClassOnce.Do(func() {
		_MLOpGraphMLOpNodeInputPortClass = MLOpGraphMLOpNodeInputPortClass{class: objc.GetClass("MLOpGraph.MLOpNodeInputPort")}
	})
	return _MLOpGraphMLOpNodeInputPortClass
}

// GetMLOpGraphMLOpNodeInputPortClass returns the class object for MLOpGraph.MLOpNodeInputPort.
func GetMLOpGraphMLOpNodeInputPortClass() MLOpGraphMLOpNodeInputPortClass {
	return getMLOpGraphMLOpNodeInputPortClass()
}

type MLOpGraphMLOpNodeInputPortClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpNodeInputPortClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpNodeInputPortClass) Alloc() MLOpGraphMLOpNodeInputPort {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodeInputPort](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpNodeInputPort struct {
	MLOpGraphMLOpNodePort
}

// MLOpGraphMLOpNodeInputPortFromID constructs a [MLOpGraphMLOpNodeInputPort] from an objc.ID.
func MLOpGraphMLOpNodeInputPortFromID(id objc.ID) MLOpGraphMLOpNodeInputPort {
	return MLOpGraphMLOpNodeInputPort{MLOpGraphMLOpNodePort: MLOpGraphMLOpNodePortFromID(id)}
}

// Ensure MLOpGraphMLOpNodeInputPort implements IMLOpGraphMLOpNodeInputPort.
var _ IMLOpGraphMLOpNodeInputPort = MLOpGraphMLOpNodeInputPort{}

// An interface definition for the [MLOpGraphMLOpNodeInputPort] class.
type IMLOpGraphMLOpNodeInputPort interface {
	IMLOpGraphMLOpNodePort
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpNodeInputPort) Autorelease() MLOpGraphMLOpNodeInputPort {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodeInputPort](m.ID, objc.Sel("autorelease"))
	return rv
}
