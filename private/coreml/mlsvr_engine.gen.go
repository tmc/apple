// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSVREngine] class.
var (
	_MLSVREngineClass     MLSVREngineClass
	_MLSVREngineClassOnce sync.Once
)

func getMLSVREngineClass() MLSVREngineClass {
	_MLSVREngineClassOnce.Do(func() {
		_MLSVREngineClass = MLSVREngineClass{class: objc.GetClass("MLSVREngine")}
	})
	return _MLSVREngineClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSVREngineClass returns the class object for MLSVREngine.
func GetMLSVREngineClass() MLSVREngineClass {
	return getMLSVREngineClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSVREngineClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSVREngineClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSVREngineClass) Alloc() MLSVREngine {
	rv := objc.SendIfResponds[MLSVREngine](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLSVREngine.AllocSVMNodeVector]
//   - [MLSVREngine.DeallocSVMNodeVector]
//   - [MLSVREngine.FillSVMNodeVectorValuesCount]
//   - [MLSVREngine.FreeModelOnDealloc]
//   - [MLSVREngine.SetFreeModelOnDealloc]
//   - [MLSVREngine.InputSize]
//   - [MLSVREngine.IsInputSizeLowerBoundOnly]
//   - [MLSVREngine.Model]
//   - [MLSVREngine.SetModel]
//   - [MLSVREngine.Predict]
//   - [MLSVREngine.InitWithLibSVMFile]
//   - [MLSVREngine.InitWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSize]
//   - [MLSVREngine.InitWithSpecificationError]
type MLSVREngine struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSVREngineFromID constructs a [MLSVREngine] from an objc.ID.
func MLSVREngineFromID(id objc.ID) MLSVREngine {
	return MLSVREngine{objectivec.Object{ID: id}}
}

// Ensure MLSVREngine implements IMLSVREngine.
var _ IMLSVREngine = MLSVREngine{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSVREngine] class.
//
// # Methods
//
//   - [IMLSVREngine.AllocSVMNodeVector]
//   - [IMLSVREngine.DeallocSVMNodeVector]
//   - [IMLSVREngine.FillSVMNodeVectorValuesCount]
//   - [IMLSVREngine.FreeModelOnDealloc]
//   - [IMLSVREngine.SetFreeModelOnDealloc]
//   - [IMLSVREngine.InputSize]
//   - [IMLSVREngine.IsInputSizeLowerBoundOnly]
//   - [IMLSVREngine.Model]
//   - [IMLSVREngine.SetModel]
//   - [IMLSVREngine.Predict]
//   - [IMLSVREngine.InitWithLibSVMFile]
//   - [IMLSVREngine.InitWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSize]
//   - [IMLSVREngine.InitWithSpecificationError]
type IMLSVREngine interface {
	objectivec.IObject

	// Topic: Methods

	AllocSVMNodeVector(vector uint64) unsafe.Pointer
	DeallocSVMNodeVector(vector *SvmNode)
	FillSVMNodeVectorValuesCount(vector *SvmNode, values []float64, count uint64)
	FreeModelOnDealloc() bool
	SetFreeModelOnDealloc(value bool)
	InputSize() uint64
	IsInputSizeLowerBoundOnly() bool
	Model() unsafe.Pointer
	SetModel(value unsafe.Pointer)
	Predict(predict objectivec.IObject) objectivec.IObject
	InitWithLibSVMFile(sVMFile objectivec.IObject) MLSVREngine
	InitWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSize(sVMModel *SvmModel, dealloc bool, only bool, size uint64) MLSVREngine
	InitWithSpecificationError(specification unsafe.Pointer) (MLSVREngine, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSVREngine) Init() MLSVREngine {
	rv := objc.SendIfResponds[MLSVREngine](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSVREngine) Autorelease() MLSVREngine {
	rv := objc.SendIfResponds[MLSVREngine](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSVREngine creates a new MLSVREngine instance.
func NewMLSVREngine() MLSVREngine {
	class := getMLSVREngineClass()
	rv := objc.SendIfResponds[MLSVREngine](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSVREngineWithLibSVMFile(sVMFile objectivec.IObject) MLSVREngine {
	instance := getMLSVREngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLibSVMFile:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSVREngine{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLibSVMFile:"), sVMFile)
	return MLSVREngineFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSVREngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSize(sVMModel *SvmModel, dealloc bool, only bool, size uint64) MLSVREngine {
	instance := getMLSVREngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSVMModel:freeOnDealloc:isInputSizeLowerBoundOnly:inputSize:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSVREngine{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSVMModel:freeOnDealloc:isInputSizeLowerBoundOnly:inputSize:"), unsafe.Pointer(sVMModel), dealloc, only, size)
	return MLSVREngineFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSVREngineWithSpecificationError(specification unsafe.Pointer) (MLSVREngine, error) {
	var errorPtr objc.ID
	instance := getMLSVREngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSpecification:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSVREngine{}, &objc.UnrecognizedSelectorError{Selector: "initWithSpecification:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSpecification:error:"), specification, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLSVREngine{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLSVREngine{}, objc.ErrInitFailed
	}
	return MLSVREngineFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) AllocSVMNodeVector(vector uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("allocSVMNodeVector:"), vector)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) DeallocSVMNodeVector(vector *SvmNode) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("deallocSVMNodeVector:"), unsafe.Pointer(vector))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) FillSVMNodeVectorValuesCount(vector *SvmNode, values []float64, count uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("fillSVMNodeVector:values:count:"), objc.CArray(vector), objc.CArray(values), count)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) Predict(predict objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predict:"), predict)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) InitWithLibSVMFile(sVMFile objectivec.IObject) MLSVREngine {
	rv := objc.SendIfResponds[MLSVREngine](m.ID, objc.Sel("initWithLibSVMFile:"), sVMFile)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) InitWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSize(sVMModel *SvmModel, dealloc bool, only bool, size uint64) MLSVREngine {
	rv := objc.SendIfResponds[MLSVREngine](m.ID, objc.Sel("initWithSVMModel:freeOnDealloc:isInputSizeLowerBoundOnly:inputSize:"), unsafe.Pointer(sVMModel), dealloc, only, size)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) InitWithSpecificationError(specification unsafe.Pointer) (MLSVREngine, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithSpecification:error:"), specification, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLSVREngine{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLSVREngineFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) FreeModelOnDealloc() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("freeModelOnDealloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) SetFreeModelOnDealloc(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFreeModelOnDealloc:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) InputSize() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("inputSize"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) IsInputSizeLowerBoundOnly() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isInputSizeLowerBoundOnly"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) Model() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("model"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSVREngine) SetModel(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModel:"), value)
}
