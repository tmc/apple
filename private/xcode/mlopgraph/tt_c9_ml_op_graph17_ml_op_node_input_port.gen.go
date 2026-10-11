// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [MLOpNodeInputPort] class.
var (
	_MLOpNodeInputPortClass     MLOpNodeInputPortClass
	_MLOpNodeInputPortClassOnce sync.Once
)

func getMLOpNodeInputPortClass() MLOpNodeInputPortClass {
	_MLOpNodeInputPortClassOnce.Do(func() {
		_MLOpNodeInputPortClass = MLOpNodeInputPortClass{class: objc.GetClass("_TtC9MLOpGraph17MLOpNodeInputPort")}
	})
	return _MLOpNodeInputPortClass
}

// GetMLOpNodeInputPortClass returns the class object for _TtC9MLOpGraph17MLOpNodeInputPort.
func GetMLOpNodeInputPortClass() MLOpNodeInputPortClass {
	return getMLOpNodeInputPortClass()
}

type MLOpNodeInputPortClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpNodeInputPortClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpNodeInputPortClass) Alloc() MLOpNodeInputPort {
	rv := objc.SendIfResponds[MLOpNodeInputPort](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpNodeInputPort struct {
	MLOpNodePort
}

// MLOpNodeInputPortFromID constructs a [MLOpNodeInputPort] from an objc.ID.
func MLOpNodeInputPortFromID(id objc.ID) MLOpNodeInputPort {
	return MLOpNodeInputPort{MLOpNodePort: MLOpNodePortFromID(id)}
}

// Ensure MLOpNodeInputPort implements IMLOpNodeInputPort.
var _ IMLOpNodeInputPort = MLOpNodeInputPort{}

// An interface definition for the [MLOpNodeInputPort] class.
type IMLOpNodeInputPort interface {
	IMLOpNodePort
}

// Init initializes the instance.
func (m MLOpNodeInputPort) Init() MLOpNodeInputPort {
	rv := objc.SendIfResponds[MLOpNodeInputPort](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpNodeInputPort) Autorelease() MLOpNodeInputPort {
	rv := objc.SendIfResponds[MLOpNodeInputPort](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpNodeInputPort creates a new MLOpNodeInputPort instance.
func NewMLOpNodeInputPort() MLOpNodeInputPort {
	class := getMLOpNodeInputPortClass()
	rv := objc.SendIfResponds[MLOpNodeInputPort](objc.ID(class.class), objc.Sel("new"))
	return rv
}
