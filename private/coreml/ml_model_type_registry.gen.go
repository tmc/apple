// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelTypeRegistry] class.
var (
	_MLModelTypeRegistryClass     MLModelTypeRegistryClass
	_MLModelTypeRegistryClassOnce sync.Once
)

func getMLModelTypeRegistryClass() MLModelTypeRegistryClass {
	_MLModelTypeRegistryClassOnce.Do(func() {
		_MLModelTypeRegistryClass = MLModelTypeRegistryClass{class: objc.GetClass("MLModelTypeRegistry")}
	})
	return _MLModelTypeRegistryClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelTypeRegistryClass returns the class object for MLModelTypeRegistry.
func GetMLModelTypeRegistryClass() MLModelTypeRegistryClass {
	return getMLModelTypeRegistryClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelTypeRegistryClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelTypeRegistryClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelTypeRegistryClass) Alloc() MLModelTypeRegistry {
	rv := objc.SendIfResponds[MLModelTypeRegistry](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelTypeRegistry.ClassForCompilingModelType]
//   - [MLModelTypeRegistry.ClassesForLoadingModelType]
//   - [MLModelTypeRegistry.ClassesForLoadingModelTypeConfigurationIsUpdatableIsEncrypted]
//   - [MLModelTypeRegistry.LoadNeuralNetworkClassesTrainWithMLCompute]
type MLModelTypeRegistry struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelTypeRegistryFromID constructs a [MLModelTypeRegistry] from an objc.ID.
func MLModelTypeRegistryFromID(id objc.ID) MLModelTypeRegistry {
	return MLModelTypeRegistry{objectivec.Object{ID: id}}
}

// Ensure MLModelTypeRegistry implements IMLModelTypeRegistry.
var _ IMLModelTypeRegistry = MLModelTypeRegistry{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelTypeRegistry] class.
//
// # Methods
//
//   - [IMLModelTypeRegistry.ClassForCompilingModelType]
//   - [IMLModelTypeRegistry.ClassesForLoadingModelType]
//   - [IMLModelTypeRegistry.ClassesForLoadingModelTypeConfigurationIsUpdatableIsEncrypted]
//   - [IMLModelTypeRegistry.LoadNeuralNetworkClassesTrainWithMLCompute]
type IMLModelTypeRegistry interface {
	objectivec.IObject

	// Topic: Methods

	ClassForCompilingModelType(type_ int32) objc.Class
	ClassesForLoadingModelType(type_ int32) objectivec.IObject
	ClassesForLoadingModelTypeConfigurationIsUpdatableIsEncrypted(type_ int32, configuration objectivec.IObject, updatable bool, encrypted bool) objectivec.IObject
	LoadNeuralNetworkClassesTrainWithMLCompute(classes bool, mLCompute bool) objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelTypeRegistry) Init() MLModelTypeRegistry {
	rv := objc.SendIfResponds[MLModelTypeRegistry](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelTypeRegistry) Autorelease() MLModelTypeRegistry {
	rv := objc.SendIfResponds[MLModelTypeRegistry](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelTypeRegistry creates a new MLModelTypeRegistry instance.
func NewMLModelTypeRegistry() MLModelTypeRegistry {
	class := getMLModelTypeRegistryClass()
	rv := objc.SendIfResponds[MLModelTypeRegistry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelTypeRegistry) ClassForCompilingModelType(type_ int32) objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("classForCompilingModelType:"), type_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelTypeRegistry) ClassesForLoadingModelType(type_ int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classesForLoadingModelType:"), type_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelTypeRegistry) ClassesForLoadingModelTypeConfigurationIsUpdatableIsEncrypted(type_ int32, configuration objectivec.IObject, updatable bool, encrypted bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classesForLoadingModelType:configuration:isUpdatable:isEncrypted:"), type_, configuration, updatable, encrypted)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelTypeRegistry) LoadNeuralNetworkClassesTrainWithMLCompute(classes bool, mLCompute bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("loadNeuralNetworkClasses:trainWithMLCompute:"), classes, mLCompute)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelTypeRegistryClass MLModelTypeRegistryClass) SharedInstance() MLModelTypeRegistry {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelTypeRegistryClass.class), objc.Sel("sharedInstance"))
	return MLModelTypeRegistryFromID(rv)
}
