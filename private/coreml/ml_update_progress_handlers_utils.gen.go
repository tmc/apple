// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLUpdateProgressHandlersUtils] class.
var (
	_MLUpdateProgressHandlersUtilsClass     MLUpdateProgressHandlersUtilsClass
	_MLUpdateProgressHandlersUtilsClassOnce sync.Once
)

func getMLUpdateProgressHandlersUtilsClass() MLUpdateProgressHandlersUtilsClass {
	_MLUpdateProgressHandlersUtilsClassOnce.Do(func() {
		_MLUpdateProgressHandlersUtilsClass = MLUpdateProgressHandlersUtilsClass{class: objc.GetClass("MLUpdateProgressHandlersUtils")}
	})
	return _MLUpdateProgressHandlersUtilsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLUpdateProgressHandlersUtilsClass returns the class object for MLUpdateProgressHandlersUtils.
func GetMLUpdateProgressHandlersUtilsClass() MLUpdateProgressHandlersUtilsClass {
	return getMLUpdateProgressHandlersUtilsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLUpdateProgressHandlersUtilsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLUpdateProgressHandlersUtilsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLUpdateProgressHandlersUtilsClass) Alloc() MLUpdateProgressHandlersUtils {
	rv := objc.SendIfResponds[MLUpdateProgressHandlersUtils](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLUpdateProgressHandlersUtils struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLUpdateProgressHandlersUtilsFromID constructs a [MLUpdateProgressHandlersUtils] from an objc.ID.
func MLUpdateProgressHandlersUtilsFromID(id objc.ID) MLUpdateProgressHandlersUtils {
	return MLUpdateProgressHandlersUtils{objectivec.Object{ID: id}}
}

// Ensure MLUpdateProgressHandlersUtils implements IMLUpdateProgressHandlersUtils.
var _ IMLUpdateProgressHandlersUtils = MLUpdateProgressHandlersUtils{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLUpdateProgressHandlersUtils] class.
type IMLUpdateProgressHandlersUtils interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLUpdateProgressHandlersUtils) Init() MLUpdateProgressHandlersUtils {
	rv := objc.SendIfResponds[MLUpdateProgressHandlersUtils](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLUpdateProgressHandlersUtils) Autorelease() MLUpdateProgressHandlersUtils {
	rv := objc.SendIfResponds[MLUpdateProgressHandlersUtils](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLUpdateProgressHandlersUtils creates a new MLUpdateProgressHandlersUtils instance.
func NewMLUpdateProgressHandlersUtils() MLUpdateProgressHandlersUtils {
	class := getMLUpdateProgressHandlersUtilsClass()
	rv := objc.SendIfResponds[MLUpdateProgressHandlersUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLUpdateProgressHandlersUtilsClass MLUpdateProgressHandlersUtilsClass) ProgressEventsToString(string_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLUpdateProgressHandlersUtilsClass.class), objc.Sel("progressEventsToString:"), string_)
	return objectivec.Object{ID: rv}
}
