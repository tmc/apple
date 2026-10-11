// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpNodePropertyDataProviderWrapper] class.
var (
	_MLOpNodePropertyDataProviderWrapperClass     MLOpNodePropertyDataProviderWrapperClass
	_MLOpNodePropertyDataProviderWrapperClassOnce sync.Once
)

func getMLOpNodePropertyDataProviderWrapperClass() MLOpNodePropertyDataProviderWrapperClass {
	_MLOpNodePropertyDataProviderWrapperClassOnce.Do(func() {
		_MLOpNodePropertyDataProviderWrapperClass = MLOpNodePropertyDataProviderWrapperClass{class: objc.GetClass("_TtC9MLOpGraph35MLOpNodePropertyDataProviderWrapper")}
	})
	return _MLOpNodePropertyDataProviderWrapperClass
}

// GetMLOpNodePropertyDataProviderWrapperClass returns the class object for _TtC9MLOpGraph35MLOpNodePropertyDataProviderWrapper.
func GetMLOpNodePropertyDataProviderWrapperClass() MLOpNodePropertyDataProviderWrapperClass {
	return getMLOpNodePropertyDataProviderWrapperClass()
}

type MLOpNodePropertyDataProviderWrapperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpNodePropertyDataProviderWrapperClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpNodePropertyDataProviderWrapperClass) Alloc() MLOpNodePropertyDataProviderWrapper {
	rv := objc.SendIfResponds[MLOpNodePropertyDataProviderWrapper](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpNodePropertyDataProviderWrapper struct {
	objectivec.Object
}

// MLOpNodePropertyDataProviderWrapperFromID constructs a [MLOpNodePropertyDataProviderWrapper] from an objc.ID.
func MLOpNodePropertyDataProviderWrapperFromID(id objc.ID) MLOpNodePropertyDataProviderWrapper {
	return MLOpNodePropertyDataProviderWrapper{objectivec.Object{ID: id}}
}

// NOTE: MLOpNodePropertyDataProviderWrapper struct embeds objectivec.Object (parent type unavailable) but
// IMLOpNodePropertyDataProviderWrapper embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpNodePropertyDataProviderWrapper] class.
type IMLOpNodePropertyDataProviderWrapper interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpNodePropertyDataProviderWrapper) Init() MLOpNodePropertyDataProviderWrapper {
	rv := objc.SendIfResponds[MLOpNodePropertyDataProviderWrapper](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpNodePropertyDataProviderWrapper) Autorelease() MLOpNodePropertyDataProviderWrapper {
	rv := objc.SendIfResponds[MLOpNodePropertyDataProviderWrapper](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpNodePropertyDataProviderWrapper creates a new MLOpNodePropertyDataProviderWrapper instance.
func NewMLOpNodePropertyDataProviderWrapper() MLOpNodePropertyDataProviderWrapper {
	class := getMLOpNodePropertyDataProviderWrapperClass()
	rv := objc.SendIfResponds[MLOpNodePropertyDataProviderWrapper](objc.ID(class.class), objc.Sel("new"))
	return rv
}
