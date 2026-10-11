// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpNodePort] class.
var (
	_MLOpNodePortClass     MLOpNodePortClass
	_MLOpNodePortClassOnce sync.Once
)

func getMLOpNodePortClass() MLOpNodePortClass {
	_MLOpNodePortClassOnce.Do(func() {
		_MLOpNodePortClass = MLOpNodePortClass{class: objc.GetClass("_TtC9MLOpGraph12MLOpNodePort")}
	})
	return _MLOpNodePortClass
}

// GetMLOpNodePortClass returns the class object for _TtC9MLOpGraph12MLOpNodePort.
func GetMLOpNodePortClass() MLOpNodePortClass {
	return getMLOpNodePortClass()
}

type MLOpNodePortClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpNodePortClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpNodePortClass) Alloc() MLOpNodePort {
	rv := objc.SendIfResponds[MLOpNodePort](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpNodePort struct {
	objectivec.Object
}

// MLOpNodePortFromID constructs a [MLOpNodePort] from an objc.ID.
func MLOpNodePortFromID(id objc.ID) MLOpNodePort {
	return MLOpNodePort{objectivec.Object{ID: id}}
}

// NOTE: MLOpNodePort struct embeds objectivec.Object (parent type unavailable) but
// IMLOpNodePort embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpNodePort] class.
type IMLOpNodePort interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpNodePort) Init() MLOpNodePort {
	rv := objc.SendIfResponds[MLOpNodePort](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpNodePort) Autorelease() MLOpNodePort {
	rv := objc.SendIfResponds[MLOpNodePort](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpNodePort creates a new MLOpNodePort instance.
func NewMLOpNodePort() MLOpNodePort {
	class := getMLOpNodePortClass()
	rv := objc.SendIfResponds[MLOpNodePort](objc.ID(class.class), objc.Sel("new"))
	return rv
}
