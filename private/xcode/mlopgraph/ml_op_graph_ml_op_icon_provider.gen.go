// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpIconProvider] class.
var (
	_MLOpGraphMLOpIconProviderClass     MLOpGraphMLOpIconProviderClass
	_MLOpGraphMLOpIconProviderClassOnce sync.Once
)

func getMLOpGraphMLOpIconProviderClass() MLOpGraphMLOpIconProviderClass {
	_MLOpGraphMLOpIconProviderClassOnce.Do(func() {
		_MLOpGraphMLOpIconProviderClass = MLOpGraphMLOpIconProviderClass{class: objc.GetClass("MLOpGraph.MLOpIconProvider")}
	})
	return _MLOpGraphMLOpIconProviderClass
}

// GetMLOpGraphMLOpIconProviderClass returns the class object for MLOpGraph.MLOpIconProvider.
func GetMLOpGraphMLOpIconProviderClass() MLOpGraphMLOpIconProviderClass {
	return getMLOpGraphMLOpIconProviderClass()
}

type MLOpGraphMLOpIconProviderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpIconProviderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpIconProviderClass) Alloc() MLOpGraphMLOpIconProvider {
	rv := objc.SendIfResponds[MLOpGraphMLOpIconProvider](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpIconProvider struct {
	objectivec.Object
}

// MLOpGraphMLOpIconProviderFromID constructs a [MLOpGraphMLOpIconProvider] from an objc.ID.
func MLOpGraphMLOpIconProviderFromID(id objc.ID) MLOpGraphMLOpIconProvider {
	return MLOpGraphMLOpIconProvider{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpIconProvider implements IMLOpGraphMLOpIconProvider.
var _ IMLOpGraphMLOpIconProvider = MLOpGraphMLOpIconProvider{}

// An interface definition for the [MLOpGraphMLOpIconProvider] class.
type IMLOpGraphMLOpIconProvider interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpIconProvider) Autorelease() MLOpGraphMLOpIconProvider {
	rv := objc.SendIfResponds[MLOpGraphMLOpIconProvider](m.ID, objc.Sel("autorelease"))
	return rv
}
