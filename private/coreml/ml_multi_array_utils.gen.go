// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLMultiArrayUtils] class.
var (
	_MLMultiArrayUtilsClass     MLMultiArrayUtilsClass
	_MLMultiArrayUtilsClassOnce sync.Once
)

func getMLMultiArrayUtilsClass() MLMultiArrayUtilsClass {
	_MLMultiArrayUtilsClassOnce.Do(func() {
		_MLMultiArrayUtilsClass = MLMultiArrayUtilsClass{class: objc.GetClass("MLMultiArrayUtils")}
	})
	return _MLMultiArrayUtilsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLMultiArrayUtilsClass returns the class object for MLMultiArrayUtils.
func GetMLMultiArrayUtilsClass() MLMultiArrayUtilsClass {
	return getMLMultiArrayUtilsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLMultiArrayUtilsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLMultiArrayUtilsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLMultiArrayUtilsClass) Alloc() MLMultiArrayUtils {
	rv := objc.SendIfResponds[MLMultiArrayUtils](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLMultiArrayUtils struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLMultiArrayUtilsFromID constructs a [MLMultiArrayUtils] from an objc.ID.
func MLMultiArrayUtilsFromID(id objc.ID) MLMultiArrayUtils {
	return MLMultiArrayUtils{objectivec.Object{ID: id}}
}

// Ensure MLMultiArrayUtils implements IMLMultiArrayUtils.
var _ IMLMultiArrayUtils = MLMultiArrayUtils{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLMultiArrayUtils] class.
type IMLMultiArrayUtils interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLMultiArrayUtils) Init() MLMultiArrayUtils {
	rv := objc.SendIfResponds[MLMultiArrayUtils](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLMultiArrayUtils) Autorelease() MLMultiArrayUtils {
	rv := objc.SendIfResponds[MLMultiArrayUtils](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLMultiArrayUtils creates a new MLMultiArrayUtils instance.
func NewMLMultiArrayUtils() MLMultiArrayUtils {
	class := getMLMultiArrayUtilsClass()
	rv := objc.SendIfResponds[MLMultiArrayUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiArrayUtilsClass MLMultiArrayUtilsClass) StringForDataType(type_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiArrayUtilsClass.class), objc.Sel("stringForDataType:"), type_)
	return objectivec.Object{ID: rv}
}
