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

// The class instance for the [MLDelegateUpdatableModel] class.
var (
	_MLDelegateUpdatableModelClass     MLDelegateUpdatableModelClass
	_MLDelegateUpdatableModelClassOnce sync.Once
)

func getMLDelegateUpdatableModelClass() MLDelegateUpdatableModelClass {
	_MLDelegateUpdatableModelClassOnce.Do(func() {
		_MLDelegateUpdatableModelClass = MLDelegateUpdatableModelClass{class: objc.GetClass("MLDelegateUpdatableModel")}
	})
	return _MLDelegateUpdatableModelClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLDelegateUpdatableModelClass returns the class object for MLDelegateUpdatableModel.
func GetMLDelegateUpdatableModelClass() MLDelegateUpdatableModelClass {
	return getMLDelegateUpdatableModelClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLDelegateUpdatableModelClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLDelegateUpdatableModelClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLDelegateUpdatableModelClass) Alloc() MLDelegateUpdatableModel {
	rv := objc.SendIfResponds[MLDelegateUpdatableModel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLDelegateUpdatableModel.CancelUpdate]
//   - [MLDelegateUpdatableModel.ResumeUpdate]
//   - [MLDelegateUpdatableModel.ResumeUpdateWithParameters]
//   - [MLDelegateUpdatableModel.SetUpdateProgressHandlersDispatchQueue]
//   - [MLDelegateUpdatableModel.UpdatableEngine]
//   - [MLDelegateUpdatableModel.UpdateModelWithData]
//   - [MLDelegateUpdatableModel.WriteToURLError]
type MLDelegateUpdatableModel struct {
	MLDelegateModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLDelegateUpdatableModelFromID constructs a [MLDelegateUpdatableModel] from an objc.ID.
func MLDelegateUpdatableModelFromID(id objc.ID) MLDelegateUpdatableModel {
	return MLDelegateUpdatableModel{MLDelegateModel: MLDelegateModelFromID(id)}
}

// Ensure MLDelegateUpdatableModel implements IMLDelegateUpdatableModel.
var _ IMLDelegateUpdatableModel = MLDelegateUpdatableModel{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLDelegateUpdatableModel] class.
//
// # Methods
//
//   - [IMLDelegateUpdatableModel.CancelUpdate]
//   - [IMLDelegateUpdatableModel.ResumeUpdate]
//   - [IMLDelegateUpdatableModel.ResumeUpdateWithParameters]
//   - [IMLDelegateUpdatableModel.SetUpdateProgressHandlersDispatchQueue]
//   - [IMLDelegateUpdatableModel.UpdatableEngine]
//   - [IMLDelegateUpdatableModel.UpdateModelWithData]
//   - [IMLDelegateUpdatableModel.WriteToURLError]
type IMLDelegateUpdatableModel interface {
	IMLDelegateModel

	// Topic: Methods

	CancelUpdate()
	ResumeUpdate()
	ResumeUpdateWithParameters(parameters objectivec.IObject)
	SetUpdateProgressHandlersDispatchQueue(handlers objectivec.IObject, queue objectivec.IObject)
	UpdatableEngine() unsafe.Pointer
	UpdateModelWithData(data objectivec.IObject)
	WriteToURLError(url foundation.NSURL) (bool, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLDelegateUpdatableModel) Init() MLDelegateUpdatableModel {
	rv := objc.SendIfResponds[MLDelegateUpdatableModel](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLDelegateUpdatableModel) Autorelease() MLDelegateUpdatableModel {
	rv := objc.SendIfResponds[MLDelegateUpdatableModel](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLDelegateUpdatableModel creates a new MLDelegateUpdatableModel instance.
func NewMLDelegateUpdatableModel() MLDelegateUpdatableModel {
	class := getMLDelegateUpdatableModelClass()
	rv := objc.SendIfResponds[MLDelegateUpdatableModel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateUpdatableModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLDelegateUpdatableModel, error) {
	var errorPtr objc.ID
	instance := getMLDelegateUpdatableModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateUpdatableModel{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLDelegateUpdatableModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLDelegateUpdatableModel{}, objc.ErrInitFailed
	}
	return MLDelegateUpdatableModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateUpdatableModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLDelegateUpdatableModel, error) {
	var errorPtr objc.ID
	instance := getMLDelegateUpdatableModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateUpdatableModel{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLDelegateUpdatableModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLDelegateUpdatableModel{}, objc.ErrInitFailed
	}
	return MLDelegateUpdatableModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateUpdatableModelWithConfiguration(configuration objectivec.IObject) MLDelegateUpdatableModel {
	instance := getMLDelegateUpdatableModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateUpdatableModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLDelegateUpdatableModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateUpdatableModelWithDescription(description objectivec.IObject) MLDelegateUpdatableModel {
	instance := getMLDelegateUpdatableModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateUpdatableModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLDelegateUpdatableModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateUpdatableModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLDelegateUpdatableModel {
	instance := getMLDelegateUpdatableModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateUpdatableModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLDelegateUpdatableModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateUpdatableModelWithEngineError(engine objectivec.IObject) (MLDelegateUpdatableModel, error) {
	var errorPtr objc.ID
	instance := getMLDelegateUpdatableModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEngine:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateUpdatableModel{}, &objc.UnrecognizedSelectorError{Selector: "initWithEngine:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEngine:error:"), engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLDelegateUpdatableModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLDelegateUpdatableModel{}, objc.ErrInitFailed
	}
	return MLDelegateUpdatableModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateUpdatableModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLDelegateUpdatableModel {
	instance := getMLDelegateUpdatableModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateUpdatableModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLDelegateUpdatableModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDelegateUpdatableModel) CancelUpdate() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("cancelUpdate"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDelegateUpdatableModel) ResumeUpdate() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("resumeUpdate"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDelegateUpdatableModel) ResumeUpdateWithParameters(parameters objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("resumeUpdateWithParameters:"), parameters)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDelegateUpdatableModel) SetUpdateProgressHandlersDispatchQueue(handlers objectivec.IObject, queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setUpdateProgressHandlers:dispatchQueue:"), handlers, queue)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDelegateUpdatableModel) UpdateModelWithData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("updateModelWithData:"), data)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDelegateUpdatableModel) WriteToURLError(url foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("writeToURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("writeToURL:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDelegateUpdatableModelClass MLDelegateUpdatableModelClass) LoadModelFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive MLModelInputArchiverRef, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDelegateUpdatableModelClass.class), objc.Sel("loadModelFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"), archive, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDelegateUpdatableModel) UpdatableEngine() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("updatableEngine"))
	return rv
}
