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

// The class instance for the [MLE5StaticShapeExecutionStreamOperationPool] class.
var (
	_MLE5StaticShapeExecutionStreamOperationPoolClass     MLE5StaticShapeExecutionStreamOperationPoolClass
	_MLE5StaticShapeExecutionStreamOperationPoolClassOnce sync.Once
)

func getMLE5StaticShapeExecutionStreamOperationPoolClass() MLE5StaticShapeExecutionStreamOperationPoolClass {
	_MLE5StaticShapeExecutionStreamOperationPoolClassOnce.Do(func() {
		_MLE5StaticShapeExecutionStreamOperationPoolClass = MLE5StaticShapeExecutionStreamOperationPoolClass{class: objc.GetClass("MLE5StaticShapeExecutionStreamOperationPool")}
	})
	return _MLE5StaticShapeExecutionStreamOperationPoolClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLE5StaticShapeExecutionStreamOperationPoolClass returns the class object for MLE5StaticShapeExecutionStreamOperationPool.
func GetMLE5StaticShapeExecutionStreamOperationPoolClass() MLE5StaticShapeExecutionStreamOperationPoolClass {
	return getMLE5StaticShapeExecutionStreamOperationPoolClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLE5StaticShapeExecutionStreamOperationPoolClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLE5StaticShapeExecutionStreamOperationPoolClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLE5StaticShapeExecutionStreamOperationPoolClass) Alloc() MLE5StaticShapeExecutionStreamOperationPool {
	rv := objc.SendIfResponds[MLE5StaticShapeExecutionStreamOperationPool](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLE5StaticShapeExecutionStreamOperationPool._putBack]
//   - [MLE5StaticShapeExecutionStreamOperationPool._takeOut]
//   - [MLE5StaticShapeExecutionStreamOperationPool.FunctionName]
//   - [MLE5StaticShapeExecutionStreamOperationPool.ModelConfiguration]
//   - [MLE5StaticShapeExecutionStreamOperationPool.ModelDescription]
//   - [MLE5StaticShapeExecutionStreamOperationPool.ModelSignpostId]
//   - [MLE5StaticShapeExecutionStreamOperationPool.NumberOfOperationsInUse]
//   - [MLE5StaticShapeExecutionStreamOperationPool.SetNumberOfOperationsInUse]
//   - [MLE5StaticShapeExecutionStreamOperationPool.PixelBufferPool]
//   - [MLE5StaticShapeExecutionStreamOperationPool.Pool]
//   - [MLE5StaticShapeExecutionStreamOperationPool.PrepareWithInitialPoolSizeError]
//   - [MLE5StaticShapeExecutionStreamOperationPool.ProgramLibrary]
//   - [MLE5StaticShapeExecutionStreamOperationPool.PutBack]
//   - [MLE5StaticShapeExecutionStreamOperationPool.SerialQueue]
//   - [MLE5StaticShapeExecutionStreamOperationPool.TakeOutOperationForFeaturesError]
//   - [MLE5StaticShapeExecutionStreamOperationPool.InitWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo]
//   - [MLE5StaticShapeExecutionStreamOperationPool.DebugDescription]
//   - [MLE5StaticShapeExecutionStreamOperationPool.Description]
//   - [MLE5StaticShapeExecutionStreamOperationPool.Hash]
//   - [MLE5StaticShapeExecutionStreamOperationPool.Superclass]
type MLE5StaticShapeExecutionStreamOperationPool struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5StaticShapeExecutionStreamOperationPoolFromID constructs a [MLE5StaticShapeExecutionStreamOperationPool] from an objc.ID.
func MLE5StaticShapeExecutionStreamOperationPoolFromID(id objc.ID) MLE5StaticShapeExecutionStreamOperationPool {
	return MLE5StaticShapeExecutionStreamOperationPool{objectivec.Object{ID: id}}
}

// Ensure MLE5StaticShapeExecutionStreamOperationPool implements IMLE5StaticShapeExecutionStreamOperationPool.
var _ IMLE5StaticShapeExecutionStreamOperationPool = MLE5StaticShapeExecutionStreamOperationPool{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLE5StaticShapeExecutionStreamOperationPool] class.
//
// # Methods
//
//   - [IMLE5StaticShapeExecutionStreamOperationPool._putBack]
//   - [IMLE5StaticShapeExecutionStreamOperationPool._takeOut]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.FunctionName]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.ModelConfiguration]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.ModelDescription]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.ModelSignpostId]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.NumberOfOperationsInUse]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.SetNumberOfOperationsInUse]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.PixelBufferPool]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.Pool]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.PrepareWithInitialPoolSizeError]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.ProgramLibrary]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.PutBack]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.SerialQueue]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.TakeOutOperationForFeaturesError]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.InitWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.DebugDescription]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.Description]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.Hash]
//   - [IMLE5StaticShapeExecutionStreamOperationPool.Superclass]
type IMLE5StaticShapeExecutionStreamOperationPool interface {
	objectivec.IObject

	// Topic: Methods

	_putBack(back objectivec.IObject)
	_takeOut() objectivec.IObject
	FunctionName() string
	ModelConfiguration() publicapi.IMLModelConfiguration
	ModelDescription() publicapi.IMLModelDescription
	ModelSignpostId() uint64
	NumberOfOperationsInUse() int64
	SetNumberOfOperationsInUse(value int64)
	PixelBufferPool() IMLPixelBufferPool
	Pool() foundation.INSSet
	PrepareWithInitialPoolSizeError(size int64) (bool, error)
	ProgramLibrary() IMLE5ProgramLibrary
	PutBack(back objectivec.IObject)
	SerialQueue() objectivec.Object
	TakeOutOperationForFeaturesError(features objectivec.IObject) (objectivec.IObject, error)
	InitWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo(library objectivec.IObject, name objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject, id uint64, info objectivec.IObject) MLE5StaticShapeExecutionStreamOperationPool
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLE5StaticShapeExecutionStreamOperationPool) Init() MLE5StaticShapeExecutionStreamOperationPool {
	rv := objc.SendIfResponds[MLE5StaticShapeExecutionStreamOperationPool](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLE5StaticShapeExecutionStreamOperationPool) Autorelease() MLE5StaticShapeExecutionStreamOperationPool {
	rv := objc.SendIfResponds[MLE5StaticShapeExecutionStreamOperationPool](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLE5StaticShapeExecutionStreamOperationPool creates a new MLE5StaticShapeExecutionStreamOperationPool instance.
func NewMLE5StaticShapeExecutionStreamOperationPool() MLE5StaticShapeExecutionStreamOperationPool {
	class := getMLE5StaticShapeExecutionStreamOperationPoolClass()
	rv := objc.SendIfResponds[MLE5StaticShapeExecutionStreamOperationPool](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLE5StaticShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo(library objectivec.IObject, name objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject, id uint64, info objectivec.IObject) MLE5StaticShapeExecutionStreamOperationPool {
	instance := getMLE5StaticShapeExecutionStreamOperationPoolClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProgramLibrary:functionName:modelDescription:configuration:modelSignpostId:compilerVersionInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLE5StaticShapeExecutionStreamOperationPool{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProgramLibrary:functionName:modelDescription:configuration:modelSignpostId:compilerVersionInfo:"), library, name, description, configuration, id, info)
	return MLE5StaticShapeExecutionStreamOperationPoolFromID(rv)
}

func (m MLE5StaticShapeExecutionStreamOperationPool) _putBack(back objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_putBack:"), back)
}
func (m MLE5StaticShapeExecutionStreamOperationPool) _takeOut() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_takeOut"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// TakeOut is an exported wrapper for the private method _takeOut.
func (m MLE5StaticShapeExecutionStreamOperationPool) TakeOut() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_takeOut")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_takeOut"}
		return nil, err
	}
	return m._takeOut(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanTakeOut reports whether the receiver responds to the private selector _takeOut.
func (m MLE5StaticShapeExecutionStreamOperationPool) CanTakeOut() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_takeOut"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) PrepareWithInitialPoolSizeError(size int64) (bool, error) {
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
func (m MLE5StaticShapeExecutionStreamOperationPool) PutBack(back objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("putBack:"), back)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) TakeOutOperationForFeaturesError(features objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("takeOutOperationForFeatures:error:"), features, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) InitWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo(library objectivec.IObject, name objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject, id uint64, info objectivec.IObject) MLE5StaticShapeExecutionStreamOperationPool {
	rv := objc.SendIfResponds[MLE5StaticShapeExecutionStreamOperationPool](m.ID, objc.Sel("initWithProgramLibrary:functionName:modelDescription:configuration:modelSignpostId:compilerVersionInfo:"), library, name, description, configuration, id, info)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) FunctionName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("functionName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) ModelConfiguration() publicapi.IMLModelConfiguration {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelConfiguration"))
	return publicapi.MLModelConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) ModelSignpostId() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("modelSignpostId"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) NumberOfOperationsInUse() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("numberOfOperationsInUse"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) SetNumberOfOperationsInUse(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNumberOfOperationsInUse:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) PixelBufferPool() IMLPixelBufferPool {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("pixelBufferPool"))
	return MLPixelBufferPoolFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) Pool() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("pool"))
	return foundation.NSSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) ProgramLibrary() IMLE5ProgramLibrary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("programLibrary"))
	return MLE5ProgramLibraryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) SerialQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("serialQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5StaticShapeExecutionStreamOperationPool) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
