// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpNodePort] class.
var (
	_MLOpGraphMLOpNodePortClass     MLOpGraphMLOpNodePortClass
	_MLOpGraphMLOpNodePortClassOnce sync.Once
)

func getMLOpGraphMLOpNodePortClass() MLOpGraphMLOpNodePortClass {
	_MLOpGraphMLOpNodePortClassOnce.Do(func() {
		_MLOpGraphMLOpNodePortClass = MLOpGraphMLOpNodePortClass{class: objc.GetClass("MLOpGraph.MLOpNodePort")}
	})
	return _MLOpGraphMLOpNodePortClass
}

// GetMLOpGraphMLOpNodePortClass returns the class object for MLOpGraph.MLOpNodePort.
func GetMLOpGraphMLOpNodePortClass() MLOpGraphMLOpNodePortClass {
	return getMLOpGraphMLOpNodePortClass()
}

type MLOpGraphMLOpNodePortClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpNodePortClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpNodePortClass) Alloc() MLOpGraphMLOpNodePort {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodePort](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpNodePort struct {
	objectivec.Object
}

// MLOpGraphMLOpNodePortFromID constructs a [MLOpGraphMLOpNodePort] from an objc.ID.
func MLOpGraphMLOpNodePortFromID(id objc.ID) MLOpGraphMLOpNodePort {
	return MLOpGraphMLOpNodePort{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpNodePort implements IMLOpGraphMLOpNodePort.
var _ IMLOpGraphMLOpNodePort = MLOpGraphMLOpNodePort{}

// An interface definition for the [MLOpGraphMLOpNodePort] class.
type IMLOpGraphMLOpNodePort interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpNodePort) Autorelease() MLOpGraphMLOpNodePort {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodePort](m.ID, objc.Sel("autorelease"))
	return rv
}
