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

// The class instance for the [MLArchivingUtils] class.
var (
	_MLArchivingUtilsClass     MLArchivingUtilsClass
	_MLArchivingUtilsClassOnce sync.Once
)

func getMLArchivingUtilsClass() MLArchivingUtilsClass {
	_MLArchivingUtilsClassOnce.Do(func() {
		_MLArchivingUtilsClass = MLArchivingUtilsClass{class: objc.GetClass("MLArchivingUtils")}
	})
	return _MLArchivingUtilsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLArchivingUtilsClass returns the class object for MLArchivingUtils.
func GetMLArchivingUtilsClass() MLArchivingUtilsClass {
	return getMLArchivingUtilsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLArchivingUtilsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLArchivingUtilsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLArchivingUtilsClass) Alloc() MLArchivingUtils {
	rv := objc.SendIfResponds[MLArchivingUtils](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLArchivingUtils struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLArchivingUtilsFromID constructs a [MLArchivingUtils] from an objc.ID.
func MLArchivingUtilsFromID(id objc.ID) MLArchivingUtils {
	return MLArchivingUtils{objectivec.Object{ID: id}}
}

// Ensure MLArchivingUtils implements IMLArchivingUtils.
var _ IMLArchivingUtils = MLArchivingUtils{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLArchivingUtils] class.
type IMLArchivingUtils interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLArchivingUtils) Init() MLArchivingUtils {
	rv := objc.SendIfResponds[MLArchivingUtils](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLArchivingUtils) Autorelease() MLArchivingUtils {
	rv := objc.SendIfResponds[MLArchivingUtils](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLArchivingUtils creates a new MLArchivingUtils instance.
func NewMLArchivingUtils() MLArchivingUtils {
	class := getMLArchivingUtilsClass()
	rv := objc.SendIfResponds[MLArchivingUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLArchivingUtilsClass MLArchivingUtilsClass) URLOfInputArchive(archive unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLArchivingUtilsClass.class), objc.Sel("URLOfInputArchive:"), archive)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLArchivingUtilsClass MLArchivingUtilsClass) CodedObjectURLFromInputArchiver(archiver unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLArchivingUtilsClass.class), objc.Sel("codedObjectURLFromInputArchiver:"), archiver)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLArchivingUtilsClass MLArchivingUtilsClass) CodedObjectURLFromOutputArchiver(archiver unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLArchivingUtilsClass.class), objc.Sel("codedObjectURLFromOutputArchiver:"), archiver)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLArchivingUtilsClass MLArchivingUtilsClass) ParseModelArchiveModelTypeCompilerVersionModelVersionError(archive unsafe.Pointer, version *objc.ID, version2 *objc.ID) (int, error) {
	var type_ int
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLArchivingUtilsClass.class), objc.Sel("parseModelArchive:modelType:compilerVersion:modelVersion:error:"), archive, unsafe.Pointer(&type_), unsafe.Pointer(version), unsafe.Pointer(version2), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("parseModelArchive:modelType:compilerVersion:modelVersion:error: returned NO with nil NSError")
	}
	return type_, nil
}
