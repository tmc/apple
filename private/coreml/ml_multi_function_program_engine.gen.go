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

// The class instance for the [MLMultiFunctionProgramEngine] class.
var (
	_MLMultiFunctionProgramEngineClass     MLMultiFunctionProgramEngineClass
	_MLMultiFunctionProgramEngineClassOnce sync.Once
)

func getMLMultiFunctionProgramEngineClass() MLMultiFunctionProgramEngineClass {
	_MLMultiFunctionProgramEngineClassOnce.Do(func() {
		_MLMultiFunctionProgramEngineClass = MLMultiFunctionProgramEngineClass{class: objc.GetClass("MLMultiFunctionProgramEngine")}
	})
	return _MLMultiFunctionProgramEngineClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLMultiFunctionProgramEngineClass returns the class object for MLMultiFunctionProgramEngine.
func GetMLMultiFunctionProgramEngineClass() MLMultiFunctionProgramEngineClass {
	return getMLMultiFunctionProgramEngineClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLMultiFunctionProgramEngineClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLMultiFunctionProgramEngineClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLMultiFunctionProgramEngineClass) Alloc() MLMultiFunctionProgramEngine {
	rv := objc.SendIfResponds[MLMultiFunctionProgramEngine](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLMultiFunctionProgramEngine.ClassLabels]
//   - [MLMultiFunctionProgramEngine.ClassifyOptionsError]
//   - [MLMultiFunctionProgramEngine.Container]
//   - [MLMultiFunctionProgramEngine.EvaluateError]
//   - [MLMultiFunctionProgramEngine.EvaluateFunctionArgumentsError]
//   - [MLMultiFunctionProgramEngine.ModelFileBasePath]
//   - [MLMultiFunctionProgramEngine.NewContextAndReturnError]
//   - [MLMultiFunctionProgramEngine.Program]
//   - [MLMultiFunctionProgramEngine.ProgramEngineForFunctionError]
//   - [MLMultiFunctionProgramEngine.RegressOptionsError]
//   - [MLMultiFunctionProgramEngine.RemoveEngineForFunctionName]
//   - [MLMultiFunctionProgramEngine.SerializedMILText]
//   - [MLMultiFunctionProgramEngine.UpdateModelFilePath]
//   - [MLMultiFunctionProgramEngine.VerifyArgumentNamesFunctionNameError]
//   - [MLMultiFunctionProgramEngine.InitWithProgramContainerConfigurationError]
type MLMultiFunctionProgramEngine struct {
	MLModelEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLMultiFunctionProgramEngineFromID constructs a [MLMultiFunctionProgramEngine] from an objc.ID.
func MLMultiFunctionProgramEngineFromID(id objc.ID) MLMultiFunctionProgramEngine {
	return MLMultiFunctionProgramEngine{MLModelEngine: MLModelEngineFromID(id)}
}

// Ensure MLMultiFunctionProgramEngine implements IMLMultiFunctionProgramEngine.
var _ IMLMultiFunctionProgramEngine = MLMultiFunctionProgramEngine{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLMultiFunctionProgramEngine] class.
//
// # Methods
//
//   - [IMLMultiFunctionProgramEngine.ClassLabels]
//   - [IMLMultiFunctionProgramEngine.ClassifyOptionsError]
//   - [IMLMultiFunctionProgramEngine.Container]
//   - [IMLMultiFunctionProgramEngine.EvaluateError]
//   - [IMLMultiFunctionProgramEngine.EvaluateFunctionArgumentsError]
//   - [IMLMultiFunctionProgramEngine.ModelFileBasePath]
//   - [IMLMultiFunctionProgramEngine.NewContextAndReturnError]
//   - [IMLMultiFunctionProgramEngine.Program]
//   - [IMLMultiFunctionProgramEngine.ProgramEngineForFunctionError]
//   - [IMLMultiFunctionProgramEngine.RegressOptionsError]
//   - [IMLMultiFunctionProgramEngine.RemoveEngineForFunctionName]
//   - [IMLMultiFunctionProgramEngine.SerializedMILText]
//   - [IMLMultiFunctionProgramEngine.UpdateModelFilePath]
//   - [IMLMultiFunctionProgramEngine.VerifyArgumentNamesFunctionNameError]
//   - [IMLMultiFunctionProgramEngine.InitWithProgramContainerConfigurationError]
type IMLMultiFunctionProgramEngine interface {
	IMLModelEngine

	// Topic: Methods

	ClassLabels() objectivec.IObject
	ClassifyOptionsError(classify objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	Container() IMLMultiFunctionProgramContainer
	EvaluateError(evaluate objectivec.IObject) (objectivec.IObject, error)
	EvaluateFunctionArgumentsError(function objectivec.IObject, arguments objectivec.IObject) (objectivec.IObject, error)
	ModelFileBasePath() string
	NewContextAndReturnError() (objectivec.IObject, error)
	Program() objectivec.IObject
	ProgramEngineForFunctionError(function objectivec.IObject) (objectivec.IObject, error)
	RegressOptionsError(regress objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	RemoveEngineForFunctionName(name objectivec.IObject)
	SerializedMILText() string
	UpdateModelFilePath(path objectivec.IObject)
	VerifyArgumentNamesFunctionNameError(names objectivec.IObject, name objectivec.IObject) (bool, error)
	InitWithProgramContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLMultiFunctionProgramEngine, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLMultiFunctionProgramEngine) Init() MLMultiFunctionProgramEngine {
	rv := objc.SendIfResponds[MLMultiFunctionProgramEngine](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLMultiFunctionProgramEngine) Autorelease() MLMultiFunctionProgramEngine {
	rv := objc.SendIfResponds[MLMultiFunctionProgramEngine](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLMultiFunctionProgramEngine creates a new MLMultiFunctionProgramEngine instance.
func NewMLMultiFunctionProgramEngine() MLMultiFunctionProgramEngine {
	class := getMLMultiFunctionProgramEngineClass()
	rv := objc.SendIfResponds[MLMultiFunctionProgramEngine](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLMultiFunctionProgramEngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLMultiFunctionProgramEngine {
	instance := getMLMultiFunctionProgramEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLMultiFunctionProgramEngine{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLMultiFunctionProgramEngineFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLMultiFunctionProgramEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLMultiFunctionProgramEngine {
	instance := getMLMultiFunctionProgramEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLMultiFunctionProgramEngine{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLMultiFunctionProgramEngineFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLMultiFunctionProgramEngineWithProgramContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLMultiFunctionProgramEngine, error) {
	var errorPtr objc.ID
	instance := getMLMultiFunctionProgramEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProgramContainer:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLMultiFunctionProgramEngine{}, &objc.UnrecognizedSelectorError{Selector: "initWithProgramContainer:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProgramContainer:configuration:error:"), container, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLMultiFunctionProgramEngine{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLMultiFunctionProgramEngine{}, objc.ErrInitFailed
	}
	return MLMultiFunctionProgramEngineFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) ClassLabels() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classLabels"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) ClassifyOptionsError(classify objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classify:options:error:"), classify, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) EvaluateError(evaluate objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("evaluate:error:"), evaluate, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) EvaluateFunctionArgumentsError(function objectivec.IObject, arguments objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("evaluateFunction:arguments:error:"), function, arguments, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) NewContextAndReturnError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newContextAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) Program() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("program"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) ProgramEngineForFunctionError(function objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("programEngineForFunction:error:"), function, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) RegressOptionsError(regress objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("regress:options:error:"), regress, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) RemoveEngineForFunctionName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("removeEngineForFunctionName:"), name)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) UpdateModelFilePath(path objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("updateModelFilePath:"), path)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) VerifyArgumentNamesFunctionNameError(names objectivec.IObject, name objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("verifyArgumentNames:functionName:error:"), names, name, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("verifyArgumentNames:functionName:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) InitWithProgramContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLMultiFunctionProgramEngine, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithProgramContainer:configuration:error:"), container, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLMultiFunctionProgramEngine{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLMultiFunctionProgramEngineFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLMultiFunctionProgramEngineClass MLMultiFunctionProgramEngineClass) LoadModelFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive MLModelInputArchiverRef, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLMultiFunctionProgramEngineClass.class), objc.Sel("loadModelFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"), archive, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) Container() IMLMultiFunctionProgramContainer {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("container"))
	return MLMultiFunctionProgramContainerFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) ModelFileBasePath() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelFileBasePath"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramEngine) SerializedMILText() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("serializedMILText"))
	return foundation.NSStringFromID(rv).String()
}
