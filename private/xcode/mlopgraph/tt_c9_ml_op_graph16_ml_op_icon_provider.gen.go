// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpIconProvider] class.
var (
	_MLOpIconProviderClass     MLOpIconProviderClass
	_MLOpIconProviderClassOnce sync.Once
)

func getMLOpIconProviderClass() MLOpIconProviderClass {
	_MLOpIconProviderClassOnce.Do(func() {
		_MLOpIconProviderClass = MLOpIconProviderClass{class: objc.GetClass("_TtC9MLOpGraph16MLOpIconProvider")}
	})
	return _MLOpIconProviderClass
}

// GetMLOpIconProviderClass returns the class object for _TtC9MLOpGraph16MLOpIconProvider.
func GetMLOpIconProviderClass() MLOpIconProviderClass {
	return getMLOpIconProviderClass()
}

type MLOpIconProviderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpIconProviderClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpIconProviderClass) Alloc() MLOpIconProvider {
	rv := objc.SendIfResponds[MLOpIconProvider](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpIconProvider struct {
	objectivec.Object
}

// MLOpIconProviderFromID constructs a [MLOpIconProvider] from an objc.ID.
func MLOpIconProviderFromID(id objc.ID) MLOpIconProvider {
	return MLOpIconProvider{objectivec.Object{ID: id}}
}

// NOTE: MLOpIconProvider struct embeds objectivec.Object (parent type unavailable) but
// IMLOpIconProvider embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpIconProvider] class.
type IMLOpIconProvider interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpIconProvider) Init() MLOpIconProvider {
	rv := objc.SendIfResponds[MLOpIconProvider](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpIconProvider) Autorelease() MLOpIconProvider {
	rv := objc.SendIfResponds[MLOpIconProvider](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpIconProvider creates a new MLOpIconProvider instance.
func NewMLOpIconProvider() MLOpIconProvider {
	class := getMLOpIconProviderClass()
	rv := objc.SendIfResponds[MLOpIconProvider](objc.ID(class.class), objc.Sel("new"))
	return rv
}
