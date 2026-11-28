// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpNodeProperty] class.
var (
	_MLOpGraphMLOpNodePropertyClass     MLOpGraphMLOpNodePropertyClass
	_MLOpGraphMLOpNodePropertyClassOnce sync.Once
)

func getMLOpGraphMLOpNodePropertyClass() MLOpGraphMLOpNodePropertyClass {
	_MLOpGraphMLOpNodePropertyClassOnce.Do(func() {
		_MLOpGraphMLOpNodePropertyClass = MLOpGraphMLOpNodePropertyClass{class: objc.GetClass("MLOpGraph.MLOpNodeProperty")}
	})
	return _MLOpGraphMLOpNodePropertyClass
}

// GetMLOpGraphMLOpNodePropertyClass returns the class object for MLOpGraph.MLOpNodeProperty.
func GetMLOpGraphMLOpNodePropertyClass() MLOpGraphMLOpNodePropertyClass {
	return getMLOpGraphMLOpNodePropertyClass()
}

type MLOpGraphMLOpNodePropertyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpNodePropertyClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpNodePropertyClass) Alloc() MLOpGraphMLOpNodeProperty {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodeProperty](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpNodeProperty struct {
	objectivec.Object
}

// MLOpGraphMLOpNodePropertyFromID constructs a [MLOpGraphMLOpNodeProperty] from an objc.ID.
func MLOpGraphMLOpNodePropertyFromID(id objc.ID) MLOpGraphMLOpNodeProperty {
	return MLOpGraphMLOpNodeProperty{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpNodeProperty implements IMLOpGraphMLOpNodeProperty.
var _ IMLOpGraphMLOpNodeProperty = MLOpGraphMLOpNodeProperty{}

// An interface definition for the [MLOpGraphMLOpNodeProperty] class.
type IMLOpGraphMLOpNodeProperty interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpNodeProperty) Autorelease() MLOpGraphMLOpNodeProperty {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodeProperty](m.ID, objc.Sel("autorelease"))
	return rv
}
