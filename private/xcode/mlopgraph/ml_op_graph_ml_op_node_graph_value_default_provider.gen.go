// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpNodeGraphValueDefaultProvider] class.
var (
	_MLOpGraphMLOpNodeGraphValueDefaultProviderClass     MLOpGraphMLOpNodeGraphValueDefaultProviderClass
	_MLOpGraphMLOpNodeGraphValueDefaultProviderClassOnce sync.Once
)

func getMLOpGraphMLOpNodeGraphValueDefaultProviderClass() MLOpGraphMLOpNodeGraphValueDefaultProviderClass {
	_MLOpGraphMLOpNodeGraphValueDefaultProviderClassOnce.Do(func() {
		_MLOpGraphMLOpNodeGraphValueDefaultProviderClass = MLOpGraphMLOpNodeGraphValueDefaultProviderClass{class: objc.GetClass("MLOpGraph.MLOpNodeGraphValueDefaultProvider")}
	})
	return _MLOpGraphMLOpNodeGraphValueDefaultProviderClass
}

// GetMLOpGraphMLOpNodeGraphValueDefaultProviderClass returns the class object for MLOpGraph.MLOpNodeGraphValueDefaultProvider.
func GetMLOpGraphMLOpNodeGraphValueDefaultProviderClass() MLOpGraphMLOpNodeGraphValueDefaultProviderClass {
	return getMLOpGraphMLOpNodeGraphValueDefaultProviderClass()
}

type MLOpGraphMLOpNodeGraphValueDefaultProviderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpNodeGraphValueDefaultProviderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpNodeGraphValueDefaultProviderClass) Alloc() MLOpGraphMLOpNodeGraphValueDefaultProvider {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodeGraphValueDefaultProvider](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpNodeGraphValueDefaultProvider struct {
	objectivec.Object
}

// MLOpGraphMLOpNodeGraphValueDefaultProviderFromID constructs a [MLOpGraphMLOpNodeGraphValueDefaultProvider] from an objc.ID.
func MLOpGraphMLOpNodeGraphValueDefaultProviderFromID(id objc.ID) MLOpGraphMLOpNodeGraphValueDefaultProvider {
	return MLOpGraphMLOpNodeGraphValueDefaultProvider{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpNodeGraphValueDefaultProvider implements IMLOpGraphMLOpNodeGraphValueDefaultProvider.
var _ IMLOpGraphMLOpNodeGraphValueDefaultProvider = MLOpGraphMLOpNodeGraphValueDefaultProvider{}

// An interface definition for the [MLOpGraphMLOpNodeGraphValueDefaultProvider] class.
type IMLOpGraphMLOpNodeGraphValueDefaultProvider interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpNodeGraphValueDefaultProvider) Autorelease() MLOpGraphMLOpNodeGraphValueDefaultProvider {
	rv := objc.SendIfResponds[MLOpGraphMLOpNodeGraphValueDefaultProvider](m.ID, objc.Sel("autorelease"))
	return rv
}
