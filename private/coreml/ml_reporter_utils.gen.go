// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLReporterUtils] class.
var (
	_MLReporterUtilsClass     MLReporterUtilsClass
	_MLReporterUtilsClassOnce sync.Once
)

func getMLReporterUtilsClass() MLReporterUtilsClass {
	_MLReporterUtilsClassOnce.Do(func() {
		_MLReporterUtilsClass = MLReporterUtilsClass{class: objc.GetClass("MLReporterUtils")}
	})
	return _MLReporterUtilsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLReporterUtilsClass returns the class object for MLReporterUtils.
func GetMLReporterUtilsClass() MLReporterUtilsClass {
	return getMLReporterUtilsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLReporterUtilsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLReporterUtilsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLReporterUtilsClass) Alloc() MLReporterUtils {
	rv := objc.SendIfResponds[MLReporterUtils](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLReporterUtils struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLReporterUtilsFromID constructs a [MLReporterUtils] from an objc.ID.
func MLReporterUtilsFromID(id objc.ID) MLReporterUtils {
	return MLReporterUtils{objectivec.Object{ID: id}}
}

// Ensure MLReporterUtils implements IMLReporterUtils.
var _ IMLReporterUtils = MLReporterUtils{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLReporterUtils] class.
type IMLReporterUtils interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLReporterUtils) Init() MLReporterUtils {
	rv := objc.SendIfResponds[MLReporterUtils](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLReporterUtils) Autorelease() MLReporterUtils {
	rv := objc.SendIfResponds[MLReporterUtils](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLReporterUtils creates a new MLReporterUtils instance.
func NewMLReporterUtils() MLReporterUtils {
	class := getMLReporterUtilsClass()
	rv := objc.SendIfResponds[MLReporterUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLReporterUtilsClass MLReporterUtilsClass) ArchiveModelDetailsWithNameToArchiveError(details unsafe.Pointer, name unsafe.Pointer, archive unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLReporterUtilsClass.class), objc.Sel("archiveModelDetails:withName:toArchive:error:"), details, name, archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("archiveModelDetails:withName:toArchive:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLReporterUtilsClass MLReporterUtilsClass) HashFileAtError(at objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLReporterUtilsClass.class), objc.Sel("hashFileAt:error:"), at, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
