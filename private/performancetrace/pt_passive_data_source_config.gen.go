// Code generated from Apple documentation for performancetrace. DO NOT EDIT.

package performancetrace

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PTPassiveDataSourceConfig] class.
var (
	_PTPassiveDataSourceConfigClass     PTPassiveDataSourceConfigClass
	_PTPassiveDataSourceConfigClassOnce sync.Once
)

func getPTPassiveDataSourceConfigClass() PTPassiveDataSourceConfigClass {
	_PTPassiveDataSourceConfigClassOnce.Do(func() {
		_PTPassiveDataSourceConfigClass = PTPassiveDataSourceConfigClass{class: objc.GetClass("PTPassiveDataSourceConfig")}
	})
	return _PTPassiveDataSourceConfigClass
}

// GetPTPassiveDataSourceConfigClass returns the class object for PTPassiveDataSourceConfig.
func GetPTPassiveDataSourceConfigClass() PTPassiveDataSourceConfigClass {
	return getPTPassiveDataSourceConfigClass()
}

type PTPassiveDataSourceConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PTPassiveDataSourceConfigClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PTPassiveDataSourceConfigClass) Alloc() PTPassiveDataSourceConfig {
	rv := objc.SendIfResponds[PTPassiveDataSourceConfig](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PTPassiveDataSourceConfig._dictionaryRepresentation]
//   - [PTPassiveDataSourceConfig.DataCategories]
//   - [PTPassiveDataSourceConfig.Options]
//   - [PTPassiveDataSourceConfig.InitWithDataCategoriesOptionsErrorOut]
type PTPassiveDataSourceConfig struct {
	objectivec.Object
}

// PTPassiveDataSourceConfigFromID constructs a [PTPassiveDataSourceConfig] from an objc.ID.
func PTPassiveDataSourceConfigFromID(id objc.ID) PTPassiveDataSourceConfig {
	return PTPassiveDataSourceConfig{objectivec.Object{ID: id}}
}

// Ensure PTPassiveDataSourceConfig implements IPTPassiveDataSourceConfig.
var _ IPTPassiveDataSourceConfig = PTPassiveDataSourceConfig{}

// An interface definition for the [PTPassiveDataSourceConfig] class.
//
// # Methods
//
//   - [IPTPassiveDataSourceConfig._dictionaryRepresentation]
//   - [IPTPassiveDataSourceConfig.DataCategories]
//   - [IPTPassiveDataSourceConfig.Options]
//   - [IPTPassiveDataSourceConfig.InitWithDataCategoriesOptionsErrorOut]
type IPTPassiveDataSourceConfig interface {
	objectivec.IObject

	// Topic: Methods

	_dictionaryRepresentation() objectivec.IObject
	DataCategories() foundation.INSArray
	Options() foundation.INSDictionary
	InitWithDataCategoriesOptionsErrorOut(categories objectivec.IObject, options objectivec.IObject, out *objc.ID) PTPassiveDataSourceConfig
}

// Init initializes the instance.
func (p PTPassiveDataSourceConfig) Init() PTPassiveDataSourceConfig {
	rv := objc.SendIfResponds[PTPassiveDataSourceConfig](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PTPassiveDataSourceConfig) Autorelease() PTPassiveDataSourceConfig {
	rv := objc.SendIfResponds[PTPassiveDataSourceConfig](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPTPassiveDataSourceConfig creates a new PTPassiveDataSourceConfig instance.
func NewPTPassiveDataSourceConfig() PTPassiveDataSourceConfig {
	class := getPTPassiveDataSourceConfigClass()
	rv := objc.SendIfResponds[PTPassiveDataSourceConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPTPassiveDataSourceConfigWithDataCategoriesOptionsErrorOut(categories objectivec.IObject, options objectivec.IObject, out *objc.ID) PTPassiveDataSourceConfig {
	instance := getPTPassiveDataSourceConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDataCategories:options:errorOut:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PTPassiveDataSourceConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDataCategories:options:errorOut:"), categories, options, unsafe.Pointer(out))
	return PTPassiveDataSourceConfigFromID(rv)
}

func (p PTPassiveDataSourceConfig) _dictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("_dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}

// DictionaryRepresentation is an exported wrapper for the private method _dictionaryRepresentation.
func (p PTPassiveDataSourceConfig) DictionaryRepresentation() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(p.ID, objc.Sel("_dictionaryRepresentation")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dictionaryRepresentation"}
		return nil, err
	}
	return p._dictionaryRepresentation(), nil
}

// CanDictionaryRepresentation reports whether the receiver responds to the private selector _dictionaryRepresentation.
func (p PTPassiveDataSourceConfig) CanDictionaryRepresentation() bool {
	return objc.RespondsToSelector(p.ID, objc.Sel("_dictionaryRepresentation"))
}
func (p PTPassiveDataSourceConfig) InitWithDataCategoriesOptionsErrorOut(categories objectivec.IObject, options objectivec.IObject, out *objc.ID) PTPassiveDataSourceConfig {
	rv := objc.SendIfResponds[PTPassiveDataSourceConfig](p.ID, objc.Sel("initWithDataCategories:options:errorOut:"), categories, options, unsafe.Pointer(out))
	return rv
}

func (_PTPassiveDataSourceConfigClass PTPassiveDataSourceConfigClass) _configFromDictionaryErrorOut(dictionary objectivec.IObject, out *objc.ID) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PTPassiveDataSourceConfigClass.class), objc.Sel("_configFromDictionary:errorOut:"), dictionary, unsafe.Pointer(out))
	return objectivec.Object{ID: rv}
}

// ConfigFromDictionaryErrorOut is an exported wrapper for the private method _configFromDictionaryErrorOut.
func (_PTPassiveDataSourceConfigClass PTPassiveDataSourceConfigClass) ConfigFromDictionaryErrorOut(dictionary objectivec.IObject, out *objc.ID) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_PTPassiveDataSourceConfigClass.class), objc.Sel("_configFromDictionary:errorOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_configFromDictionary:errorOut:"}
		return nil, err
	}
	return _PTPassiveDataSourceConfigClass._configFromDictionaryErrorOut(dictionary, out), nil
}

// CanConfigFromDictionaryErrorOut reports whether the receiver responds to the private selector _configFromDictionary:errorOut:.
func (_PTPassiveDataSourceConfigClass PTPassiveDataSourceConfigClass) CanConfigFromDictionaryErrorOut() bool {
	return objc.RespondsToSelector(objc.ID(_PTPassiveDataSourceConfigClass.class), objc.Sel("_configFromDictionary:errorOut:"))
}

func (p PTPassiveDataSourceConfig) DataCategories() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dataCategories"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PTPassiveDataSourceConfig) Options() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("options"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
