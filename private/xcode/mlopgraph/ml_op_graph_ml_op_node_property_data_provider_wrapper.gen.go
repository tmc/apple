// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpNodePropertyDataProviderWrapper] class.
var (
	_MLOpGraphMLOpNodePropertyDataProviderWrapperClass     MLOpGraphMLOpNodePropertyDataProviderWrapperClass
	_MLOpGraphMLOpNodePropertyDataProviderWrapperClassOnce sync.Once
)

func getMLOpGraphMLOpNodePropertyDataProviderWrapperClass() MLOpGraphMLOpNodePropertyDataProviderWrapperClass {
	_MLOpGraphMLOpNodePropertyDataProviderWrapperClassOnce.Do(func() {
		_MLOpGraphMLOpNodePropertyDataProviderWrapperClass = MLOpGraphMLOpNodePropertyDataProviderWrapperClass{class: objc.GetClass("MLOpGraph.MLOpNodePropertyDataProviderWrapper")}
	})
	return _MLOpGraphMLOpNodePropertyDataProviderWrapperClass
}

// GetMLOpGraphMLOpNodePropertyDataProviderWrapperClass returns the class object for MLOpGraph.MLOpNodePropertyDataProviderWrapper.
func GetMLOpGraphMLOpNodePropertyDataProviderWrapperClass() MLOpGraphMLOpNodePropertyDataProviderWrapperClass {
	return getMLOpGraphMLOpNodePropertyDataProviderWrapperClass()
}

type MLOpGraphMLOpNodePropertyDataProviderWrapperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpNodePropertyDataProviderWrapperClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpNodePropertyDataProviderWrapperClass) Alloc() MLOpGraphMLOpNodePropertyDataProviderWrapper {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodePropertyDataProviderWrapper](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpNodePropertyDataProviderWrapper struct {
	objectivec.Object
}

// MLOpGraphMLOpNodePropertyDataProviderWrapperFromID constructs a [MLOpGraphMLOpNodePropertyDataProviderWrapper] from an objc.ID.
func MLOpGraphMLOpNodePropertyDataProviderWrapperFromID(id objc.ID) MLOpGraphMLOpNodePropertyDataProviderWrapper {
	return MLOpGraphMLOpNodePropertyDataProviderWrapper{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpNodePropertyDataProviderWrapper implements IMLOpGraphMLOpNodePropertyDataProviderWrapper.
var _ IMLOpGraphMLOpNodePropertyDataProviderWrapper = MLOpGraphMLOpNodePropertyDataProviderWrapper{}

// An interface definition for the [MLOpGraphMLOpNodePropertyDataProviderWrapper] class.
type IMLOpGraphMLOpNodePropertyDataProviderWrapper interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpNodePropertyDataProviderWrapper) Autorelease() MLOpGraphMLOpNodePropertyDataProviderWrapper {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodePropertyDataProviderWrapper](m.ID, objc.Sel("autorelease"))
	return rv
}
