// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpNodeGraphValueDefaultProvider] class.
var (
	_MLOpNodeGraphValueDefaultProviderClass     MLOpNodeGraphValueDefaultProviderClass
	_MLOpNodeGraphValueDefaultProviderClassOnce sync.Once
)

func getMLOpNodeGraphValueDefaultProviderClass() MLOpNodeGraphValueDefaultProviderClass {
	_MLOpNodeGraphValueDefaultProviderClassOnce.Do(func() {
		_MLOpNodeGraphValueDefaultProviderClass = MLOpNodeGraphValueDefaultProviderClass{class: objc.GetClass("_TtC9MLOpGraph33MLOpNodeGraphValueDefaultProvider")}
	})
	return _MLOpNodeGraphValueDefaultProviderClass
}

// GetMLOpNodeGraphValueDefaultProviderClass returns the class object for _TtC9MLOpGraph33MLOpNodeGraphValueDefaultProvider.
func GetMLOpNodeGraphValueDefaultProviderClass() MLOpNodeGraphValueDefaultProviderClass {
	return getMLOpNodeGraphValueDefaultProviderClass()
}

type MLOpNodeGraphValueDefaultProviderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpNodeGraphValueDefaultProviderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpNodeGraphValueDefaultProviderClass) Alloc() MLOpNodeGraphValueDefaultProvider {
	rv := objc.SendIfResponds[MLOpNodeGraphValueDefaultProvider](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpNodeGraphValueDefaultProvider struct {
	objectivec.Object
}

// MLOpNodeGraphValueDefaultProviderFromID constructs a [MLOpNodeGraphValueDefaultProvider] from an objc.ID.
func MLOpNodeGraphValueDefaultProviderFromID(id objc.ID) MLOpNodeGraphValueDefaultProvider {
	return MLOpNodeGraphValueDefaultProvider{objectivec.Object{ID: id}}
}

// NOTE: MLOpNodeGraphValueDefaultProvider struct embeds objectivec.Object (parent type unavailable) but
// IMLOpNodeGraphValueDefaultProvider embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpNodeGraphValueDefaultProvider] class.
type IMLOpNodeGraphValueDefaultProvider interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpNodeGraphValueDefaultProvider) Init() MLOpNodeGraphValueDefaultProvider {
	rv := objc.SendIfResponds[MLOpNodeGraphValueDefaultProvider](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpNodeGraphValueDefaultProvider) Autorelease() MLOpNodeGraphValueDefaultProvider {
	rv := objc.SendIfResponds[MLOpNodeGraphValueDefaultProvider](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpNodeGraphValueDefaultProvider creates a new MLOpNodeGraphValueDefaultProvider instance.
func NewMLOpNodeGraphValueDefaultProvider() MLOpNodeGraphValueDefaultProvider {
	class := getMLOpNodeGraphValueDefaultProviderClass()
	rv := objc.SendIfResponds[MLOpNodeGraphValueDefaultProvider](objc.ID(class.class), objc.Sel("new"))
	return rv
}
