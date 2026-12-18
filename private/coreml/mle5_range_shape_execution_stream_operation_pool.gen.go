// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLE5RangeShapeExecutionStreamOperationPool] class.
var (
	_MLE5RangeShapeExecutionStreamOperationPoolClass     MLE5RangeShapeExecutionStreamOperationPoolClass
	_MLE5RangeShapeExecutionStreamOperationPoolClassOnce sync.Once
)

func getMLE5RangeShapeExecutionStreamOperationPoolClass() MLE5RangeShapeExecutionStreamOperationPoolClass {
	_MLE5RangeShapeExecutionStreamOperationPoolClassOnce.Do(func() {
		_MLE5RangeShapeExecutionStreamOperationPoolClass = MLE5RangeShapeExecutionStreamOperationPoolClass{class: objc.GetClass("MLE5RangeShapeExecutionStreamOperationPool")}
	})
	return _MLE5RangeShapeExecutionStreamOperationPoolClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLE5RangeShapeExecutionStreamOperationPoolClass returns the class object for MLE5RangeShapeExecutionStreamOperationPool.
func GetMLE5RangeShapeExecutionStreamOperationPoolClass() MLE5RangeShapeExecutionStreamOperationPoolClass {
	return getMLE5RangeShapeExecutionStreamOperationPoolClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLE5RangeShapeExecutionStreamOperationPoolClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLE5RangeShapeExecutionStreamOperationPoolClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLE5RangeShapeExecutionStreamOperationPoolClass) Alloc() MLE5RangeShapeExecutionStreamOperationPool {
	rv := objc.SendIfResponds[MLE5RangeShapeExecutionStreamOperationPool](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLE5RangeShapeExecutionStreamOperationPool._makeAndPreloadOperationForFunctionError]
//   - [MLE5RangeShapeExecutionStreamOperationPool._putBack]
//   - [MLE5RangeShapeExecutionStreamOperationPool._takeOutAnyOperation]
//   - [MLE5RangeShapeExecutionStreamOperationPool.CompilerVersionInfo]
//   - [MLE5RangeShapeExecutionStreamOperationPool.Configuration]
//   - [MLE5RangeShapeExecutionStreamOperationPool.DefaultShapePool]
//   - [MLE5RangeShapeExecutionStreamOperationPool.MilDefaultShapeFunctionName]
//   - [MLE5RangeShapeExecutionStreamOperationPool.MilFunctionName]
//   - [MLE5RangeShapeExecutionStreamOperationPool.ModelDescription]
//   - [MLE5RangeShapeExecutionStreamOperationPool.ModelSignpostId]
//   - [MLE5RangeShapeExecutionStreamOperationPool.PrepareWithInitialPoolSizeError]
//   - [MLE5RangeShapeExecutionStreamOperationPool.ProgramLibrary]
//   - [MLE5RangeShapeExecutionStreamOperationPool.PutBack]
//   - [MLE5RangeShapeExecutionStreamOperationPool.SerialQueue]
//   - [MLE5RangeShapeExecutionStreamOperationPool.ShapeHashToPoolMap]
//   - [MLE5RangeShapeExecutionStreamOperationPool.TakeOutOperationForFeaturesError]
//   - [MLE5RangeShapeExecutionStreamOperationPool.InitWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo]
//   - [MLE5RangeShapeExecutionStreamOperationPool.DebugDescription]
//   - [MLE5RangeShapeExecutionStreamOperationPool.Description]
//   - [MLE5RangeShapeExecutionStreamOperationPool.Hash]
//   - [MLE5RangeShapeExecutionStreamOperationPool.Superclass]
type MLE5RangeShapeExecutionStreamOperationPool struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5RangeShapeExecutionStreamOperationPoolFromID constructs a [MLE5RangeShapeExecutionStreamOperationPool] from an objc.ID.
func MLE5RangeShapeExecutionStreamOperationPoolFromID(id objc.ID) MLE5RangeShapeExecutionStreamOperationPool {
	return MLE5RangeShapeExecutionStreamOperationPool{objectivec.Object{ID: id}}
}

// Ensure MLE5RangeShapeExecutionStreamOperationPool implements IMLE5RangeShapeExecutionStreamOperationPool.
var _ IMLE5RangeShapeExecutionStreamOperationPool = MLE5RangeShapeExecutionStreamOperationPool{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLE5RangeShapeExecutionStreamOperationPool] class.
//
// # Methods
//
//   - [IMLE5RangeShapeExecutionStreamOperationPool._makeAndPreloadOperationForFunctionError]
//   - [IMLE5RangeShapeExecutionStreamOperationPool._putBack]
//   - [IMLE5RangeShapeExecutionStreamOperationPool._takeOutAnyOperation]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.CompilerVersionInfo]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.Configuration]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.DefaultShapePool]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.MilDefaultShapeFunctionName]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.MilFunctionName]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.ModelDescription]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.ModelSignpostId]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.PrepareWithInitialPoolSizeError]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.ProgramLibrary]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.PutBack]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.SerialQueue]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.ShapeHashToPoolMap]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.TakeOutOperationForFeaturesError]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.InitWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.DebugDescription]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.Description]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.Hash]
//   - [IMLE5RangeShapeExecutionStreamOperationPool.Superclass]
type IMLE5RangeShapeExecutionStreamOperationPool interface {
	objectivec.IObject

	// Topic: Methods

	_makeAndPreloadOperationForFunctionError(function objectivec.IObject) (objectivec.IObject, error)
	_putBack(back objectivec.IObject)
	_takeOutAnyOperation() objectivec.IObject
	CompilerVersionInfo() IMLVersionInfo
	Configuration() publicapi.IMLModelConfiguration
	DefaultShapePool() foundation.INSSet
	MilDefaultShapeFunctionName() string
	MilFunctionName() string
	ModelDescription() publicapi.IMLModelDescription
	ModelSignpostId() uint64
	PrepareWithInitialPoolSizeError(size int64) (bool, error)
	ProgramLibrary() IMLE5ProgramLibrary
	PutBack(back objectivec.IObject)
	SerialQueue() objectivec.Object
	ShapeHashToPoolMap() foundation.INSDictionary
	TakeOutOperationForFeaturesError(features objectivec.IObject) (objectivec.IObject, error)
	InitWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo(library objectivec.IObject, name objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject, id uint64, info objectivec.IObject) MLE5RangeShapeExecutionStreamOperationPool
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLE5RangeShapeExecutionStreamOperationPool) Init() MLE5RangeShapeExecutionStreamOperationPool {
	rv := objc.SendIfResponds[MLE5RangeShapeExecutionStreamOperationPool](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLE5RangeShapeExecutionStreamOperationPool) Autorelease() MLE5RangeShapeExecutionStreamOperationPool {
	rv := objc.SendIfResponds[MLE5RangeShapeExecutionStreamOperationPool](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLE5RangeShapeExecutionStreamOperationPool creates a new MLE5RangeShapeExecutionStreamOperationPool instance.
func NewMLE5RangeShapeExecutionStreamOperationPool() MLE5RangeShapeExecutionStreamOperationPool {
	class := getMLE5RangeShapeExecutionStreamOperationPoolClass()
	rv := objc.SendIfResponds[MLE5RangeShapeExecutionStreamOperationPool](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLE5RangeShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo(library objectivec.IObject, name objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject, id uint64, info objectivec.IObject) MLE5RangeShapeExecutionStreamOperationPool {
	instance := getMLE5RangeShapeExecutionStreamOperationPoolClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProgramLibrary:functionName:modelDescription:configuration:modelSignpostId:compilerVersionInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLE5RangeShapeExecutionStreamOperationPool{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProgramLibrary:functionName:modelDescription:configuration:modelSignpostId:compilerVersionInfo:"), library, name, description, configuration, id, info)
	return MLE5RangeShapeExecutionStreamOperationPoolFromID(rv)
}

func (m MLE5RangeShapeExecutionStreamOperationPool) _makeAndPreloadOperationForFunctionError(function objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_makeAndPreloadOperationForFunction:error:"), function, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// MakeAndPreloadOperationForFunctionError is an exported wrapper for the private method _makeAndPreloadOperationForFunctionError.
func (m MLE5RangeShapeExecutionStreamOperationPool) MakeAndPreloadOperationForFunctionError(function objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_makeAndPreloadOperationForFunction:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_makeAndPreloadOperationForFunction:error:"}
		return nil, err
	}
	return m._makeAndPreloadOperationForFunctionError(function)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMakeAndPreloadOperationForFunctionError reports whether the receiver responds to the private selector _makeAndPreloadOperationForFunction:error:.
func (m MLE5RangeShapeExecutionStreamOperationPool) CanMakeAndPreloadOperationForFunctionError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_makeAndPreloadOperationForFunction:error:"))
}
func (m MLE5RangeShapeExecutionStreamOperationPool) _putBack(back objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_putBack:"), back)
}
func (m MLE5RangeShapeExecutionStreamOperationPool) _takeOutAnyOperation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_takeOutAnyOperation"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// TakeOutAnyOperation is an exported wrapper for the private method _takeOutAnyOperation.
func (m MLE5RangeShapeExecutionStreamOperationPool) TakeOutAnyOperation() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_takeOutAnyOperation")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_takeOutAnyOperation"}
		return nil, err
	}
	return m._takeOutAnyOperation(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanTakeOutAnyOperation reports whether the receiver responds to the private selector _takeOutAnyOperation.
func (m MLE5RangeShapeExecutionStreamOperationPool) CanTakeOutAnyOperation() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_takeOutAnyOperation"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) PrepareWithInitialPoolSizeError(size int64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("prepareWithInitialPoolSize:error:"), size, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("prepareWithInitialPoolSize:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) PutBack(back objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("putBack:"), back)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) TakeOutOperationForFeaturesError(features objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("takeOutOperationForFeatures:error:"), features, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) InitWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo(library objectivec.IObject, name objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject, id uint64, info objectivec.IObject) MLE5RangeShapeExecutionStreamOperationPool {
	rv := objc.SendIfResponds[MLE5RangeShapeExecutionStreamOperationPool](m.ID, objc.Sel("initWithProgramLibrary:functionName:modelDescription:configuration:modelSignpostId:compilerVersionInfo:"), library, name, description, configuration, id, info)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) CompilerVersionInfo() IMLVersionInfo {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("compilerVersionInfo"))
	return MLVersionInfoFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) Configuration() publicapi.IMLModelConfiguration {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("configuration"))
	return publicapi.MLModelConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) DefaultShapePool() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("defaultShapePool"))
	return foundation.NSSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) MilDefaultShapeFunctionName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("milDefaultShapeFunctionName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) MilFunctionName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("milFunctionName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) ModelSignpostId() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("modelSignpostId"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) ProgramLibrary() IMLE5ProgramLibrary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("programLibrary"))
	return MLE5ProgramLibraryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) SerialQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("serialQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) ShapeHashToPoolMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("shapeHashToPoolMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5RangeShapeExecutionStreamOperationPool) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
