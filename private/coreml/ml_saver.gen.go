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

// The class instance for the [MLSaver] class.
var (
	_MLSaverClass     MLSaverClass
	_MLSaverClassOnce sync.Once
)

func getMLSaverClass() MLSaverClass {
	_MLSaverClassOnce.Do(func() {
		_MLSaverClass = MLSaverClass{class: objc.GetClass("MLSaver")}
	})
	return _MLSaverClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSaverClass returns the class object for MLSaver.
func GetMLSaverClass() MLSaverClass {
	return getMLSaverClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSaverClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSaverClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSaverClass) Alloc() MLSaver {
	rv := objc.SendIfResponds[MLSaver](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSaver struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSaverFromID constructs a [MLSaver] from an objc.ID.
func MLSaverFromID(id objc.ID) MLSaver {
	return MLSaver{objectivec.Object{ID: id}}
}

// Ensure MLSaver implements IMLSaver.
var _ IMLSaver = MLSaver{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSaver] class.
type IMLSaver interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSaver) Init() MLSaver {
	rv := objc.SendIfResponds[MLSaver](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSaver) Autorelease() MLSaver {
	rv := objc.SendIfResponds[MLSaver](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSaver creates a new MLSaver instance.
func NewMLSaver() MLSaver {
	class := getMLSaverClass()
	rv := objc.SendIfResponds[MLSaver](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSaverClass MLSaverClass) CopyModelAtURLToURLError(url foundation.NSURL, url2 foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLSaverClass.class), objc.Sel("copyModelAtURL:toURL:error:"), url, url2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("copyModelAtURL:toURL:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSaverClass MLSaverClass) SaveModelToArchiveModelCompilerOptionsError(archive unsafe.Pointer, model objectivec.IObject, options objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLSaverClass.class), objc.Sel("saveModelToArchive:model:compilerOptions:error:"), archive, model, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("saveModelToArchive:model:compilerOptions:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSaverClass MLSaverClass) SaveModelToArchiveModelError(archive unsafe.Pointer, model objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLSaverClass.class), objc.Sel("saveModelToArchive:model:error:"), archive, model, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("saveModelToArchive:model:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLSaverClass MLSaverClass) SaveModelToAssetAtURLModelError(url foundation.NSURL, model objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLSaverClass.class), objc.Sel("saveModelToAssetAtURL:model:error:"), url, model, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("saveModelToAssetAtURL:model:error: returned NO with nil NSError")
	}
	return rv, nil

}
