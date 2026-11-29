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

// The class instance for the [MLNNLayerComputeUnitSelectionUtils] class.
var (
	_MLNNLayerComputeUnitSelectionUtilsClass     MLNNLayerComputeUnitSelectionUtilsClass
	_MLNNLayerComputeUnitSelectionUtilsClassOnce sync.Once
)

func getMLNNLayerComputeUnitSelectionUtilsClass() MLNNLayerComputeUnitSelectionUtilsClass {
	_MLNNLayerComputeUnitSelectionUtilsClassOnce.Do(func() {
		_MLNNLayerComputeUnitSelectionUtilsClass = MLNNLayerComputeUnitSelectionUtilsClass{class: objc.GetClass("MLNNLayerComputeUnitSelectionUtils")}
	})
	return _MLNNLayerComputeUnitSelectionUtilsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNNLayerComputeUnitSelectionUtilsClass returns the class object for MLNNLayerComputeUnitSelectionUtils.
func GetMLNNLayerComputeUnitSelectionUtilsClass() MLNNLayerComputeUnitSelectionUtilsClass {
	return getMLNNLayerComputeUnitSelectionUtilsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNNLayerComputeUnitSelectionUtilsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNNLayerComputeUnitSelectionUtilsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNNLayerComputeUnitSelectionUtilsClass) Alloc() MLNNLayerComputeUnitSelectionUtils {
	rv := objc.SendIfResponds[MLNNLayerComputeUnitSelectionUtils](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNNLayerComputeUnitSelectionUtils struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNNLayerComputeUnitSelectionUtilsFromID constructs a [MLNNLayerComputeUnitSelectionUtils] from an objc.ID.
func MLNNLayerComputeUnitSelectionUtilsFromID(id objc.ID) MLNNLayerComputeUnitSelectionUtils {
	return MLNNLayerComputeUnitSelectionUtils{objectivec.Object{ID: id}}
}

// Ensure MLNNLayerComputeUnitSelectionUtils implements IMLNNLayerComputeUnitSelectionUtils.
var _ IMLNNLayerComputeUnitSelectionUtils = MLNNLayerComputeUnitSelectionUtils{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNNLayerComputeUnitSelectionUtils] class.
type IMLNNLayerComputeUnitSelectionUtils interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNNLayerComputeUnitSelectionUtils) Init() MLNNLayerComputeUnitSelectionUtils {
	rv := objc.SendIfResponds[MLNNLayerComputeUnitSelectionUtils](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNNLayerComputeUnitSelectionUtils) Autorelease() MLNNLayerComputeUnitSelectionUtils {
	rv := objc.SendIfResponds[MLNNLayerComputeUnitSelectionUtils](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNNLayerComputeUnitSelectionUtils creates a new MLNNLayerComputeUnitSelectionUtils instance.
func NewMLNNLayerComputeUnitSelectionUtils() MLNNLayerComputeUnitSelectionUtils {
	class := getMLNNLayerComputeUnitSelectionUtilsClass()
	rv := objc.SendIfResponds[MLNNLayerComputeUnitSelectionUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNNLayerComputeUnitSelectionUtilsClass MLNNLayerComputeUnitSelectionUtilsClass) GetLayerHintsError(hints objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNNLayerComputeUnitSelectionUtilsClass.class), objc.Sel("getLayerHints:error:"), hints, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNNLayerComputeUnitSelectionUtilsClass MLNNLayerComputeUnitSelectionUtilsClass) GetLayerTypesError(types objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNNLayerComputeUnitSelectionUtilsClass.class), objc.Sel("getLayerTypes:error:"), types, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNNLayerComputeUnitSelectionUtilsClass MLNNLayerComputeUnitSelectionUtilsClass) GetNetJsonError(json objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNNLayerComputeUnitSelectionUtilsClass.class), objc.Sel("getNetJson:error:"), json, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNNLayerComputeUnitSelectionUtilsClass MLNNLayerComputeUnitSelectionUtilsClass) UndoLastHintUpdateError(update objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLNNLayerComputeUnitSelectionUtilsClass.class), objc.Sel("undoLastHintUpdate:error:"), update, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("undoLastHintUpdate:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNNLayerComputeUnitSelectionUtilsClass MLNNLayerComputeUnitSelectionUtilsClass) UpdateHintsHintsError(hints objectivec.IObject, hints2 objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLNNLayerComputeUnitSelectionUtilsClass.class), objc.Sel("updateHints:hints:error:"), hints, hints2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("updateHints:hints:error: returned NO with nil NSError")
	}
	return rv, nil

}
