// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNeuralNetworkFunctionInfo] class.
var (
	_MLNeuralNetworkFunctionInfoClass     MLNeuralNetworkFunctionInfoClass
	_MLNeuralNetworkFunctionInfoClassOnce sync.Once
)

func getMLNeuralNetworkFunctionInfoClass() MLNeuralNetworkFunctionInfoClass {
	_MLNeuralNetworkFunctionInfoClassOnce.Do(func() {
		_MLNeuralNetworkFunctionInfoClass = MLNeuralNetworkFunctionInfoClass{class: objc.GetClass("MLNeuralNetworkFunctionInfo")}
	})
	return _MLNeuralNetworkFunctionInfoClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNeuralNetworkFunctionInfoClass returns the class object for MLNeuralNetworkFunctionInfo.
func GetMLNeuralNetworkFunctionInfoClass() MLNeuralNetworkFunctionInfoClass {
	return getMLNeuralNetworkFunctionInfoClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNeuralNetworkFunctionInfoClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNeuralNetworkFunctionInfoClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNeuralNetworkFunctionInfoClass) Alloc() MLNeuralNetworkFunctionInfo {
	rv := objc.SendIfResponds[MLNeuralNetworkFunctionInfo](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLNeuralNetworkFunctionInfo.ClassLabels]
//   - [MLNeuralNetworkFunctionInfo.ClassScoreVectorName]
//   - [MLNeuralNetworkFunctionInfo.IsClassifier]
//   - [MLNeuralNetworkFunctionInfo.OutputNames]
//   - [MLNeuralNetworkFunctionInfo.InitWithCompiledModelArchiveCompilerVersionInfoError]
type MLNeuralNetworkFunctionInfo struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNeuralNetworkFunctionInfoFromID constructs a [MLNeuralNetworkFunctionInfo] from an objc.ID.
func MLNeuralNetworkFunctionInfoFromID(id objc.ID) MLNeuralNetworkFunctionInfo {
	return MLNeuralNetworkFunctionInfo{objectivec.Object{ID: id}}
}

// Ensure MLNeuralNetworkFunctionInfo implements IMLNeuralNetworkFunctionInfo.
var _ IMLNeuralNetworkFunctionInfo = MLNeuralNetworkFunctionInfo{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNeuralNetworkFunctionInfo] class.
//
// # Methods
//
//   - [IMLNeuralNetworkFunctionInfo.ClassLabels]
//   - [IMLNeuralNetworkFunctionInfo.ClassScoreVectorName]
//   - [IMLNeuralNetworkFunctionInfo.IsClassifier]
//   - [IMLNeuralNetworkFunctionInfo.OutputNames]
//   - [IMLNeuralNetworkFunctionInfo.InitWithCompiledModelArchiveCompilerVersionInfoError]
type IMLNeuralNetworkFunctionInfo interface {
	objectivec.IObject

	// Topic: Methods

	ClassLabels() foundation.INSArray
	ClassScoreVectorName() string
	IsClassifier() bool
	OutputNames() foundation.INSArray
	InitWithCompiledModelArchiveCompilerVersionInfoError(archive unsafe.Pointer, info objectivec.IObject) (MLNeuralNetworkFunctionInfo, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNeuralNetworkFunctionInfo) Init() MLNeuralNetworkFunctionInfo {
	rv := objc.SendIfResponds[MLNeuralNetworkFunctionInfo](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNeuralNetworkFunctionInfo) Autorelease() MLNeuralNetworkFunctionInfo {
	rv := objc.SendIfResponds[MLNeuralNetworkFunctionInfo](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNeuralNetworkFunctionInfo creates a new MLNeuralNetworkFunctionInfo instance.
func NewMLNeuralNetworkFunctionInfo() MLNeuralNetworkFunctionInfo {
	class := getMLNeuralNetworkFunctionInfoClass()
	rv := objc.SendIfResponds[MLNeuralNetworkFunctionInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkFunctionInfoWithCompiledModelArchiveCompilerVersionInfoError(archive unsafe.Pointer, info objectivec.IObject) (MLNeuralNetworkFunctionInfo, error) {
	var errorPtr objc.ID
	instance := getMLNeuralNetworkFunctionInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCompiledModelArchive:compilerVersionInfo:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkFunctionInfo{}, &objc.UnrecognizedSelectorError{Selector: "initWithCompiledModelArchive:compilerVersionInfo:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCompiledModelArchive:compilerVersionInfo:error:"), archive, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLNeuralNetworkFunctionInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLNeuralNetworkFunctionInfo{}, objc.ErrInitFailed
	}
	return MLNeuralNetworkFunctionInfoFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkFunctionInfo) InitWithCompiledModelArchiveCompilerVersionInfoError(archive unsafe.Pointer, info objectivec.IObject) (MLNeuralNetworkFunctionInfo, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithCompiledModelArchive:compilerVersionInfo:error:"), archive, info, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLNeuralNetworkFunctionInfo{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLNeuralNetworkFunctionInfoFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkFunctionInfo) ClassLabels() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classLabels"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkFunctionInfo) ClassScoreVectorName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classScoreVectorName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkFunctionInfo) IsClassifier() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isClassifier"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkFunctionInfo) OutputNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
