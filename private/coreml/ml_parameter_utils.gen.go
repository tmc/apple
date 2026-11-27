// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLParameterUtils] class.
var (
	_MLParameterUtilsClass     MLParameterUtilsClass
	_MLParameterUtilsClassOnce sync.Once
)

func getMLParameterUtilsClass() MLParameterUtilsClass {
	_MLParameterUtilsClassOnce.Do(func() {
		_MLParameterUtilsClass = MLParameterUtilsClass{class: objc.GetClass("MLParameterUtils")}
	})
	return _MLParameterUtilsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLParameterUtilsClass returns the class object for MLParameterUtils.
func GetMLParameterUtilsClass() MLParameterUtilsClass {
	return getMLParameterUtilsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLParameterUtilsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLParameterUtilsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLParameterUtilsClass) Alloc() MLParameterUtils {
	rv := objc.SendIfResponds[MLParameterUtils](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLParameterUtils struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLParameterUtilsFromID constructs a [MLParameterUtils] from an objc.ID.
func MLParameterUtilsFromID(id objc.ID) MLParameterUtils {
	return MLParameterUtils{objectivec.Object{ID: id}}
}

// Ensure MLParameterUtils implements IMLParameterUtils.
var _ IMLParameterUtils = MLParameterUtils{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLParameterUtils] class.
type IMLParameterUtils interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLParameterUtils) Init() MLParameterUtils {
	rv := objc.SendIfResponds[MLParameterUtils](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLParameterUtils) Autorelease() MLParameterUtils {
	rv := objc.SendIfResponds[MLParameterUtils](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLParameterUtils creates a new MLParameterUtils instance.
func NewMLParameterUtils() MLParameterUtils {
	class := getMLParameterUtilsClass()
	rv := objc.SendIfResponds[MLParameterUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterUtilsClass MLParameterUtilsClass) AppendParameterDescriptionsToModelDescription(descriptions objectivec.IObject, description objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_MLParameterUtilsClass.class), objc.Sel("appendParameterDescriptions:toModelDescription:"), descriptions, description)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterUtilsClass MLParameterUtilsClass) DeScopeParametersByDeletingPrefixingScope(parameters objectivec.IObject, scope objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterUtilsClass.class), objc.Sel("deScopeParameters:byDeletingPrefixingScope:"), parameters, scope)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterUtilsClass MLParameterUtilsClass) NumberForKeyInDictionary(key objectivec.IObject, dictionary objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterUtilsClass.class), objc.Sel("numberForKey:inDictionary:"), key, dictionary)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterUtilsClass MLParameterUtilsClass) ObjectForKeyClassDictionary(key objectivec.IObject, class objc.Class, dictionary objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterUtilsClass.class), objc.Sel("objectForKey:class:dictionary:"), key, class, dictionary)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterUtilsClass MLParameterUtilsClass) StringForKeyInDictionary(key objectivec.IObject, dictionary objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterUtilsClass.class), objc.Sel("stringForKey:inDictionary:"), key, dictionary)
	return objectivec.Object{ID: rv}
}
