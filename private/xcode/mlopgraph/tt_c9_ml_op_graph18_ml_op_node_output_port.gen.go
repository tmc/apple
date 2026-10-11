// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [MLOpNodeOutputPort] class.
var (
	_MLOpNodeOutputPortClass     MLOpNodeOutputPortClass
	_MLOpNodeOutputPortClassOnce sync.Once
)

func getMLOpNodeOutputPortClass() MLOpNodeOutputPortClass {
	_MLOpNodeOutputPortClassOnce.Do(func() {
		_MLOpNodeOutputPortClass = MLOpNodeOutputPortClass{class: objc.GetClass("_TtC9MLOpGraph18MLOpNodeOutputPort")}
	})
	return _MLOpNodeOutputPortClass
}

// GetMLOpNodeOutputPortClass returns the class object for _TtC9MLOpGraph18MLOpNodeOutputPort.
func GetMLOpNodeOutputPortClass() MLOpNodeOutputPortClass {
	return getMLOpNodeOutputPortClass()
}

type MLOpNodeOutputPortClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpNodeOutputPortClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpNodeOutputPortClass) Alloc() MLOpNodeOutputPort {
	rv := objc.SendIfResponds[MLOpNodeOutputPort](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpNodeOutputPort struct {
	MLOpNodePort
}

// MLOpNodeOutputPortFromID constructs a [MLOpNodeOutputPort] from an objc.ID.
func MLOpNodeOutputPortFromID(id objc.ID) MLOpNodeOutputPort {
	return MLOpNodeOutputPort{MLOpNodePort: MLOpNodePortFromID(id)}
}

// Ensure MLOpNodeOutputPort implements IMLOpNodeOutputPort.
var _ IMLOpNodeOutputPort = MLOpNodeOutputPort{}

// An interface definition for the [MLOpNodeOutputPort] class.
type IMLOpNodeOutputPort interface {
	IMLOpNodePort
}

// Init initializes the instance.
func (m MLOpNodeOutputPort) Init() MLOpNodeOutputPort {
	rv := objc.SendIfResponds[MLOpNodeOutputPort](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpNodeOutputPort) Autorelease() MLOpNodeOutputPort {
	rv := objc.SendIfResponds[MLOpNodeOutputPort](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpNodeOutputPort creates a new MLOpNodeOutputPort instance.
func NewMLOpNodeOutputPort() MLOpNodeOutputPort {
	class := getMLOpNodeOutputPortClass()
	rv := objc.SendIfResponds[MLOpNodeOutputPort](objc.ID(class.class), objc.Sel("new"))
	return rv
}
