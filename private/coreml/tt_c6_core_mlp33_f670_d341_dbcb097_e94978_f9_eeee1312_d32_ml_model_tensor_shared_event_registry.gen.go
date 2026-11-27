// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelTensorSharedEventRegistry] class.
var (
	_MLModelTensorSharedEventRegistryClass     MLModelTensorSharedEventRegistryClass
	_MLModelTensorSharedEventRegistryClassOnce sync.Once
)

func getMLModelTensorSharedEventRegistryClass() MLModelTensorSharedEventRegistryClass {
	_MLModelTensorSharedEventRegistryClassOnce.Do(func() {
		_MLModelTensorSharedEventRegistryClass = MLModelTensorSharedEventRegistryClass{class: objc.GetClass("_TtC6CoreMLP33_F670D341DBCB097E94978F9EEEE1312D32MLModelTensorSharedEventRegistry")}
	})
	return _MLModelTensorSharedEventRegistryClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelTensorSharedEventRegistryClass returns the class object for _TtC6CoreMLP33_F670D341DBCB097E94978F9EEEE1312D32MLModelTensorSharedEventRegistry.
func GetMLModelTensorSharedEventRegistryClass() MLModelTensorSharedEventRegistryClass {
	return getMLModelTensorSharedEventRegistryClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelTensorSharedEventRegistryClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelTensorSharedEventRegistryClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelTensorSharedEventRegistryClass) Alloc() MLModelTensorSharedEventRegistry {
	rv := objc.SendIfResponds[MLModelTensorSharedEventRegistry](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelTensorSharedEventRegistry struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelTensorSharedEventRegistryFromID constructs a [MLModelTensorSharedEventRegistry] from an objc.ID.
func MLModelTensorSharedEventRegistryFromID(id objc.ID) MLModelTensorSharedEventRegistry {
	return MLModelTensorSharedEventRegistry{objectivec.Object{ID: id}}
}

// Ensure MLModelTensorSharedEventRegistry implements IMLModelTensorSharedEventRegistry.
var _ IMLModelTensorSharedEventRegistry = MLModelTensorSharedEventRegistry{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelTensorSharedEventRegistry] class.
type IMLModelTensorSharedEventRegistry interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelTensorSharedEventRegistry) Init() MLModelTensorSharedEventRegistry {
	rv := objc.SendIfResponds[MLModelTensorSharedEventRegistry](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelTensorSharedEventRegistry) Autorelease() MLModelTensorSharedEventRegistry {
	rv := objc.SendIfResponds[MLModelTensorSharedEventRegistry](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelTensorSharedEventRegistry creates a new MLModelTensorSharedEventRegistry instance.
func NewMLModelTensorSharedEventRegistry() MLModelTensorSharedEventRegistry {
	class := getMLModelTensorSharedEventRegistryClass()
	rv := objc.SendIfResponds[MLModelTensorSharedEventRegistry](objc.ID(class.class), objc.Sel("new"))
	return rv
}
