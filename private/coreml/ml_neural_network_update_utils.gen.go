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

// The class instance for the [MLNeuralNetworkUpdateUtils] class.
var (
	_MLNeuralNetworkUpdateUtilsClass     MLNeuralNetworkUpdateUtilsClass
	_MLNeuralNetworkUpdateUtilsClassOnce sync.Once
)

func getMLNeuralNetworkUpdateUtilsClass() MLNeuralNetworkUpdateUtilsClass {
	_MLNeuralNetworkUpdateUtilsClassOnce.Do(func() {
		_MLNeuralNetworkUpdateUtilsClass = MLNeuralNetworkUpdateUtilsClass{class: objc.GetClass("MLNeuralNetworkUpdateUtils")}
	})
	return _MLNeuralNetworkUpdateUtilsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNeuralNetworkUpdateUtilsClass returns the class object for MLNeuralNetworkUpdateUtils.
func GetMLNeuralNetworkUpdateUtilsClass() MLNeuralNetworkUpdateUtilsClass {
	return getMLNeuralNetworkUpdateUtilsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNeuralNetworkUpdateUtilsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNeuralNetworkUpdateUtilsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNeuralNetworkUpdateUtilsClass) Alloc() MLNeuralNetworkUpdateUtils {
	rv := objc.SendIfResponds[MLNeuralNetworkUpdateUtils](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNeuralNetworkUpdateUtils struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNeuralNetworkUpdateUtilsFromID constructs a [MLNeuralNetworkUpdateUtils] from an objc.ID.
func MLNeuralNetworkUpdateUtilsFromID(id objc.ID) MLNeuralNetworkUpdateUtils {
	return MLNeuralNetworkUpdateUtils{objectivec.Object{ID: id}}
}

// Ensure MLNeuralNetworkUpdateUtils implements IMLNeuralNetworkUpdateUtils.
var _ IMLNeuralNetworkUpdateUtils = MLNeuralNetworkUpdateUtils{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNeuralNetworkUpdateUtils] class.
type IMLNeuralNetworkUpdateUtils interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNeuralNetworkUpdateUtils) Init() MLNeuralNetworkUpdateUtils {
	rv := objc.SendIfResponds[MLNeuralNetworkUpdateUtils](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNeuralNetworkUpdateUtils) Autorelease() MLNeuralNetworkUpdateUtils {
	rv := objc.SendIfResponds[MLNeuralNetworkUpdateUtils](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNeuralNetworkUpdateUtils creates a new MLNeuralNetworkUpdateUtils instance.
func NewMLNeuralNetworkUpdateUtils() MLNeuralNetworkUpdateUtils {
	class := getMLNeuralNetworkUpdateUtilsClass()
	rv := objc.SendIfResponds[MLNeuralNetworkUpdateUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNeuralNetworkUpdateUtilsClass MLNeuralNetworkUpdateUtilsClass) CreateClassLabelToIndexMapWith(with objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNeuralNetworkUpdateUtilsClass.class), objc.Sel("createClassLabelToIndexMapWith:"), with)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNeuralNetworkUpdateUtilsClass MLNeuralNetworkUpdateUtilsClass) LoadParameterDescriptionsAndContainerFromUpdateParametersModelDescription(parameters unsafe.Pointer, description objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNeuralNetworkUpdateUtilsClass.class), objc.Sel("loadParameterDescriptionsAndContainerFromUpdateParameters:modelDescription:"), parameters, description)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNeuralNetworkUpdateUtilsClass MLNeuralNetworkUpdateUtilsClass) LoadUpdateParametersFromCompiledArchiveError(parameters unsafe.Pointer, archive unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLNeuralNetworkUpdateUtilsClass.class), objc.Sel("loadUpdateParameters:fromCompiledArchive:error:"), parameters, archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("loadUpdateParameters:fromCompiledArchive:error: returned NO with nil NSError")
	}
	return rv, nil

}
