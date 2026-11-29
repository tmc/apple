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

// The class instance for the [MLModelEncryptionUtils] class.
var (
	_MLModelEncryptionUtilsClass     MLModelEncryptionUtilsClass
	_MLModelEncryptionUtilsClassOnce sync.Once
)

func getMLModelEncryptionUtilsClass() MLModelEncryptionUtilsClass {
	_MLModelEncryptionUtilsClassOnce.Do(func() {
		_MLModelEncryptionUtilsClass = MLModelEncryptionUtilsClass{class: objc.GetClass("MLModelEncryptionUtils")}
	})
	return _MLModelEncryptionUtilsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelEncryptionUtilsClass returns the class object for MLModelEncryptionUtils.
func GetMLModelEncryptionUtilsClass() MLModelEncryptionUtilsClass {
	return getMLModelEncryptionUtilsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelEncryptionUtilsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelEncryptionUtilsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelEncryptionUtilsClass) Alloc() MLModelEncryptionUtils {
	rv := objc.SendIfResponds[MLModelEncryptionUtils](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelEncryptionUtils struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelEncryptionUtilsFromID constructs a [MLModelEncryptionUtils] from an objc.ID.
func MLModelEncryptionUtilsFromID(id objc.ID) MLModelEncryptionUtils {
	return MLModelEncryptionUtils{objectivec.Object{ID: id}}
}

// Ensure MLModelEncryptionUtils implements IMLModelEncryptionUtils.
var _ IMLModelEncryptionUtils = MLModelEncryptionUtils{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelEncryptionUtils] class.
type IMLModelEncryptionUtils interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelEncryptionUtils) Init() MLModelEncryptionUtils {
	rv := objc.SendIfResponds[MLModelEncryptionUtils](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelEncryptionUtils) Autorelease() MLModelEncryptionUtils {
	rv := objc.SendIfResponds[MLModelEncryptionUtils](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelEncryptionUtils creates a new MLModelEncryptionUtils instance.
func NewMLModelEncryptionUtils() MLModelEncryptionUtils {
	class := getMLModelEncryptionUtilsClass()
	rv := objc.SendIfResponds[MLModelEncryptionUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelEncryptionUtilsClass MLModelEncryptionUtilsClass) AddEncryptionHeaderToUnencryptedFileSaveToFileError(file objectivec.IObject, file2 objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelEncryptionUtilsClass.class), objc.Sel("addEncryptionHeaderToUnencryptedFile:saveToFile:error:"), file, file2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addEncryptionHeaderToUnencryptedFile:saveToFile:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelEncryptionUtilsClass MLModelEncryptionUtilsClass) EncryptFileWithKeyIvSaveToFileError(file objectivec.IObject, key objectivec.IObject, iv objectivec.IObject, file2 objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelEncryptionUtilsClass.class), objc.Sel("encryptFile:withKey:iv:saveToFile:error:"), file, key, iv, file2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("encryptFile:withKey:iv:saveToFile:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelEncryptionUtilsClass MLModelEncryptionUtilsClass) SinfData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelEncryptionUtilsClass.class), objc.Sel("sinfData"))
	return objectivec.Object{ID: rv}
}
