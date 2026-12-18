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

// The class instance for the [MLProgramE5Container] class.
var (
	_MLProgramE5ContainerClass     MLProgramE5ContainerClass
	_MLProgramE5ContainerClassOnce sync.Once
)

func getMLProgramE5ContainerClass() MLProgramE5ContainerClass {
	_MLProgramE5ContainerClassOnce.Do(func() {
		_MLProgramE5ContainerClass = MLProgramE5ContainerClass{class: objc.GetClass("MLProgramE5Container")}
	})
	return _MLProgramE5ContainerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLProgramE5ContainerClass returns the class object for MLProgramE5Container.
func GetMLProgramE5ContainerClass() MLProgramE5ContainerClass {
	return getMLProgramE5ContainerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLProgramE5ContainerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLProgramE5ContainerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLProgramE5ContainerClass) Alloc() MLProgramE5Container {
	rv := objc.SendIfResponds[MLProgramE5Container](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLProgramE5Container.URLOfMILText]
//   - [MLProgramE5Container.ClassScoreVectorNameOfFunctionNamed]
//   - [MLProgramE5Container.CompilerOutput]
//   - [MLProgramE5Container.CompilerVersionInfo]
//   - [MLProgramE5Container.FindPrecompiledE5BundleAndReturnError]
//   - [MLProgramE5Container.FunctionInfoArray]
//   - [MLProgramE5Container.ModelAssetDescription]
//   - [MLProgramE5Container.ModelVersionInfo]
//   - [MLProgramE5Container.OptionalInputDefaultValuesForFunctionNamed]
//   - [MLProgramE5Container.InitWithCompiledArchiveModelVersionInfoCompilerVersionInfoError]
type MLProgramE5Container struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProgramE5ContainerFromID constructs a [MLProgramE5Container] from an objc.ID.
func MLProgramE5ContainerFromID(id objc.ID) MLProgramE5Container {
	return MLProgramE5Container{objectivec.Object{ID: id}}
}

// Ensure MLProgramE5Container implements IMLProgramE5Container.
var _ IMLProgramE5Container = MLProgramE5Container{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLProgramE5Container] class.
//
// # Methods
//
//   - [IMLProgramE5Container.URLOfMILText]
//   - [IMLProgramE5Container.ClassScoreVectorNameOfFunctionNamed]
//   - [IMLProgramE5Container.CompilerOutput]
//   - [IMLProgramE5Container.CompilerVersionInfo]
//   - [IMLProgramE5Container.FindPrecompiledE5BundleAndReturnError]
//   - [IMLProgramE5Container.FunctionInfoArray]
//   - [IMLProgramE5Container.ModelAssetDescription]
//   - [IMLProgramE5Container.ModelVersionInfo]
//   - [IMLProgramE5Container.OptionalInputDefaultValuesForFunctionNamed]
//   - [IMLProgramE5Container.InitWithCompiledArchiveModelVersionInfoCompilerVersionInfoError]
type IMLProgramE5Container interface {
	objectivec.IObject

	// Topic: Methods

	URLOfMILText() foundation.NSURL
	ClassScoreVectorNameOfFunctionNamed(named objectivec.IObject) objectivec.IObject
	CompilerOutput() IMLCompilerNeuralNetworkOutput
	CompilerVersionInfo() IMLVersionInfo
	FindPrecompiledE5BundleAndReturnError() (objectivec.IObject, error)
	FunctionInfoArray() foundation.INSArray
	ModelAssetDescription() IMLModelAssetDescription
	ModelVersionInfo() IMLVersionInfo
	OptionalInputDefaultValuesForFunctionNamed(named objectivec.IObject) objectivec.IObject
	InitWithCompiledArchiveModelVersionInfoCompilerVersionInfoError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject) (MLProgramE5Container, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLProgramE5Container) Init() MLProgramE5Container {
	rv := objc.SendIfResponds[MLProgramE5Container](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLProgramE5Container) Autorelease() MLProgramE5Container {
	rv := objc.SendIfResponds[MLProgramE5Container](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLProgramE5Container creates a new MLProgramE5Container instance.
func NewMLProgramE5Container() MLProgramE5Container {
	class := getMLProgramE5ContainerClass()
	rv := objc.SendIfResponds[MLProgramE5Container](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProgramE5ContainerWithCompiledArchiveModelVersionInfoCompilerVersionInfoError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject) (MLProgramE5Container, error) {
	var errorPtr objc.ID
	instance := getMLProgramE5ContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCompiledArchive:modelVersionInfo:compilerVersionInfo:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProgramE5Container{}, &objc.UnrecognizedSelectorError{Selector: "initWithCompiledArchive:modelVersionInfo:compilerVersionInfo:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCompiledArchive:modelVersionInfo:compilerVersionInfo:error:"), archive, info, info2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLProgramE5Container{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLProgramE5Container{}, objc.ErrInitFailed
	}
	return MLProgramE5ContainerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramE5Container) ClassScoreVectorNameOfFunctionNamed(named objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classScoreVectorNameOfFunctionNamed:"), named)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramE5Container) FindPrecompiledE5BundleAndReturnError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("findPrecompiledE5BundleAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramE5Container) OptionalInputDefaultValuesForFunctionNamed(named objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("optionalInputDefaultValuesForFunctionNamed:"), named)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramE5Container) InitWithCompiledArchiveModelVersionInfoCompilerVersionInfoError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject) (MLProgramE5Container, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithCompiledArchive:modelVersionInfo:compilerVersionInfo:error:"), archive, info, info2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLProgramE5Container{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLProgramE5ContainerFromID(rv), nil

}

func (_MLProgramE5ContainerClass MLProgramE5ContainerClass) _getDefaultFunctionNameModelDescriptionFromModelAssetDescription(name *objc.ID, description *objc.ID, description2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_MLProgramE5ContainerClass.class), objc.Sel("_getDefaultFunctionName:modelDescription:fromModelAssetDescription:"), unsafe.Pointer(name), unsafe.Pointer(description), description2)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetDefaultFunctionNameModelDescriptionFromModelAssetDescription is an exported wrapper for the private method _getDefaultFunctionNameModelDescriptionFromModelAssetDescription.
func (_MLProgramE5ContainerClass MLProgramE5ContainerClass) GetDefaultFunctionNameModelDescriptionFromModelAssetDescription(name *objc.ID, description *objc.ID, description2 objectivec.IObject) error {
	if !objc.RespondsToSelector(objc.ID(_MLProgramE5ContainerClass.class), objc.Sel("_getDefaultFunctionName:modelDescription:fromModelAssetDescription:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getDefaultFunctionName:modelDescription:fromModelAssetDescription:"}
		return err
	}
	_MLProgramE5ContainerClass._getDefaultFunctionNameModelDescriptionFromModelAssetDescription(name, description, description2)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanGetDefaultFunctionNameModelDescriptionFromModelAssetDescription reports whether the receiver responds to the private selector _getDefaultFunctionName:modelDescription:fromModelAssetDescription:.
func (_MLProgramE5ContainerClass MLProgramE5ContainerClass) CanGetDefaultFunctionNameModelDescriptionFromModelAssetDescription() bool {
	return objc.RespondsToSelector(objc.ID(_MLProgramE5ContainerClass.class), objc.Sel("_getDefaultFunctionName:modelDescription:fromModelAssetDescription:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLProgramE5ContainerClass MLProgramE5ContainerClass) DeduceFunctionNameToComputeModelDescriptionFromConfigurationModelAssetDescriptionError(compute *objc.ID, description *objc.ID, configuration objectivec.IObject, description2 objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLProgramE5ContainerClass.class), objc.Sel("deduceFunctionNameToCompute:modelDescription:fromConfiguration:modelAssetDescription:error:"), unsafe.Pointer(compute), unsafe.Pointer(description), configuration, description2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("deduceFunctionNameToCompute:modelDescription:fromConfiguration:modelAssetDescription:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramE5Container) URLOfMILText() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("URLOfMILText"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramE5Container) CompilerOutput() IMLCompilerNeuralNetworkOutput {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("compilerOutput"))
	return MLCompilerNeuralNetworkOutputFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramE5Container) CompilerVersionInfo() IMLVersionInfo {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("compilerVersionInfo"))
	return MLVersionInfoFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramE5Container) FunctionInfoArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("functionInfoArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramE5Container) ModelAssetDescription() IMLModelAssetDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelAssetDescription"))
	return MLModelAssetDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramE5Container) ModelVersionInfo() IMLVersionInfo {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelVersionInfo"))
	return MLVersionInfoFromID(objc.ID(rv))
}
