// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelAssetDescription] class.
var (
	_MLModelAssetDescriptionClass     MLModelAssetDescriptionClass
	_MLModelAssetDescriptionClassOnce sync.Once
)

func getMLModelAssetDescriptionClass() MLModelAssetDescriptionClass {
	_MLModelAssetDescriptionClassOnce.Do(func() {
		_MLModelAssetDescriptionClass = MLModelAssetDescriptionClass{class: objc.GetClass("MLModelAssetDescription")}
	})
	return _MLModelAssetDescriptionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelAssetDescriptionClass returns the class object for MLModelAssetDescription.
func GetMLModelAssetDescriptionClass() MLModelAssetDescriptionClass {
	return getMLModelAssetDescriptionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelAssetDescriptionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelAssetDescriptionClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelAssetDescriptionClass) Alloc() MLModelAssetDescription {
	rv := objc.SendIfResponds[MLModelAssetDescription](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelAssetDescription.AssetDescriptionBySettingClassLabels]
//   - [MLModelAssetDescription.AssetDescriptionBySettingClassLabelsFunctionName]
//   - [MLModelAssetDescription.DefaultFunctionName]
//   - [MLModelAssetDescription.DefaultFunctionNameOrEmptyString]
//   - [MLModelAssetDescription.DefaultModelDescription]
//   - [MLModelAssetDescription.FunctionNames]
//   - [MLModelAssetDescription.ModelDescriptionOfFunctionNamed]
//   - [MLModelAssetDescription.ModelDescriptionsByFunctionName]
//   - [MLModelAssetDescription.UsesMultiFunctionSyntax]
//   - [MLModelAssetDescription.InitFromModelDescriptionSpecification]
//   - [MLModelAssetDescription.InitFromModelSpecification]
//   - [MLModelAssetDescription.InitWithCompiledModelArchiveError]
//   - [MLModelAssetDescription.InitWithModelDescription]
//   - [MLModelAssetDescription.InitWithModelDescriptionsByFunctionNameFunctionNamesDefaultFunctionName]
//   - [MLModelAssetDescription.InitWithRawModelDescription]
type MLModelAssetDescription struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelAssetDescriptionFromID constructs a [MLModelAssetDescription] from an objc.ID.
func MLModelAssetDescriptionFromID(id objc.ID) MLModelAssetDescription {
	return MLModelAssetDescription{objectivec.Object{ID: id}}
}

// Ensure MLModelAssetDescription implements IMLModelAssetDescription.
var _ IMLModelAssetDescription = MLModelAssetDescription{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelAssetDescription] class.
//
// # Methods
//
//   - [IMLModelAssetDescription.AssetDescriptionBySettingClassLabels]
//   - [IMLModelAssetDescription.AssetDescriptionBySettingClassLabelsFunctionName]
//   - [IMLModelAssetDescription.DefaultFunctionName]
//   - [IMLModelAssetDescription.DefaultFunctionNameOrEmptyString]
//   - [IMLModelAssetDescription.DefaultModelDescription]
//   - [IMLModelAssetDescription.FunctionNames]
//   - [IMLModelAssetDescription.ModelDescriptionOfFunctionNamed]
//   - [IMLModelAssetDescription.ModelDescriptionsByFunctionName]
//   - [IMLModelAssetDescription.UsesMultiFunctionSyntax]
//   - [IMLModelAssetDescription.InitFromModelDescriptionSpecification]
//   - [IMLModelAssetDescription.InitFromModelSpecification]
//   - [IMLModelAssetDescription.InitWithCompiledModelArchiveError]
//   - [IMLModelAssetDescription.InitWithModelDescription]
//   - [IMLModelAssetDescription.InitWithModelDescriptionsByFunctionNameFunctionNamesDefaultFunctionName]
//   - [IMLModelAssetDescription.InitWithRawModelDescription]
type IMLModelAssetDescription interface {
	objectivec.IObject

	// Topic: Methods

	AssetDescriptionBySettingClassLabels(labels objectivec.IObject) objectivec.IObject
	AssetDescriptionBySettingClassLabelsFunctionName(labels objectivec.IObject, name objectivec.IObject) objectivec.IObject
	DefaultFunctionName() string
	DefaultFunctionNameOrEmptyString() string
	DefaultModelDescription() publicapi.IMLModelDescription
	FunctionNames() foundation.INSArray
	ModelDescriptionOfFunctionNamed(named objectivec.IObject) objectivec.IObject
	ModelDescriptionsByFunctionName() foundation.INSDictionary
	UsesMultiFunctionSyntax() bool
	InitFromModelDescriptionSpecification(specification MLModelDescriptionSpecificationRef) MLModelAssetDescription
	InitFromModelSpecification(specification MLModelSpecificationRef) MLModelAssetDescription
	InitWithCompiledModelArchiveError(archive MLModelInputArchiverRef) (MLModelAssetDescription, error)
	InitWithModelDescription(description objectivec.IObject) MLModelAssetDescription
	InitWithModelDescriptionsByFunctionNameFunctionNamesDefaultFunctionName(name objectivec.IObject, names objectivec.IObject, name2 objectivec.IObject) MLModelAssetDescription
	InitWithRawModelDescription(description objectivec.IObject) MLModelAssetDescription
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelAssetDescription) Init() MLModelAssetDescription {
	rv := objc.SendIfResponds[MLModelAssetDescription](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelAssetDescription) Autorelease() MLModelAssetDescription {
	rv := objc.SendIfResponds[MLModelAssetDescription](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelAssetDescription creates a new MLModelAssetDescription instance.
func NewMLModelAssetDescription() MLModelAssetDescription {
	class := getMLModelAssetDescriptionClass()
	rv := objc.SendIfResponds[MLModelAssetDescription](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelAssetDescriptionFromModelDescriptionSpecification(specification MLModelDescriptionSpecificationRef) MLModelAssetDescription {
	instance := getMLModelAssetDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initFromModelDescriptionSpecification:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelAssetDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initFromModelDescriptionSpecification:"), specification)
	return MLModelAssetDescriptionFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelAssetDescriptionFromModelSpecification(specification MLModelSpecificationRef) MLModelAssetDescription {
	instance := getMLModelAssetDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initFromModelSpecification:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelAssetDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initFromModelSpecification:"), specification)
	return MLModelAssetDescriptionFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelAssetDescriptionWithCompiledModelArchiveError(archive MLModelInputArchiverRef) (MLModelAssetDescription, error) {
	var errorPtr objc.ID
	instance := getMLModelAssetDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCompiledModelArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelAssetDescription{}, &objc.UnrecognizedSelectorError{Selector: "initWithCompiledModelArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCompiledModelArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLModelAssetDescription{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLModelAssetDescription{}, objc.ErrInitFailed
	}
	return MLModelAssetDescriptionFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelAssetDescriptionWithModelDescription(description objectivec.IObject) MLModelAssetDescription {
	instance := getMLModelAssetDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelAssetDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDescription:"), description)
	return MLModelAssetDescriptionFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelAssetDescriptionWithModelDescriptionsByFunctionNameFunctionNamesDefaultFunctionName(name objectivec.IObject, names objectivec.IObject, name2 objectivec.IObject) MLModelAssetDescription {
	instance := getMLModelAssetDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDescriptionsByFunctionName:functionNames:defaultFunctionName:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelAssetDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDescriptionsByFunctionName:functionNames:defaultFunctionName:"), name, names, name2)
	return MLModelAssetDescriptionFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelAssetDescriptionWithRawModelDescription(description objectivec.IObject) MLModelAssetDescription {
	instance := getMLModelAssetDescriptionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRawModelDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelAssetDescription{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRawModelDescription:"), description)
	return MLModelAssetDescriptionFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) AssetDescriptionBySettingClassLabels(labels objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("assetDescriptionBySettingClassLabels:"), labels)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) AssetDescriptionBySettingClassLabelsFunctionName(labels objectivec.IObject, name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("assetDescriptionBySettingClassLabels:functionName:"), labels, name)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) ModelDescriptionOfFunctionNamed(named objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescriptionOfFunctionNamed:"), named)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) InitFromModelDescriptionSpecification(specification MLModelDescriptionSpecificationRef) MLModelAssetDescription {
	rv := objc.SendIfResponds[MLModelAssetDescription](m.ID, objc.Sel("initFromModelDescriptionSpecification:"), specification)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) InitFromModelSpecification(specification MLModelSpecificationRef) MLModelAssetDescription {
	rv := objc.SendIfResponds[MLModelAssetDescription](m.ID, objc.Sel("initFromModelSpecification:"), specification)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) InitWithCompiledModelArchiveError(archive MLModelInputArchiverRef) (MLModelAssetDescription, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithCompiledModelArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLModelAssetDescription{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLModelAssetDescriptionFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) InitWithModelDescription(description objectivec.IObject) MLModelAssetDescription {
	rv := objc.SendIfResponds[MLModelAssetDescription](m.ID, objc.Sel("initWithModelDescription:"), description)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) InitWithModelDescriptionsByFunctionNameFunctionNamesDefaultFunctionName(name objectivec.IObject, names objectivec.IObject, name2 objectivec.IObject) MLModelAssetDescription {
	rv := objc.SendIfResponds[MLModelAssetDescription](m.ID, objc.Sel("initWithModelDescriptionsByFunctionName:functionNames:defaultFunctionName:"), name, names, name2)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) InitWithRawModelDescription(description objectivec.IObject) MLModelAssetDescription {
	rv := objc.SendIfResponds[MLModelAssetDescription](m.ID, objc.Sel("initWithRawModelDescription:"), description)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) DefaultFunctionName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("defaultFunctionName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) DefaultFunctionNameOrEmptyString() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("defaultFunctionNameOrEmptyString"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) DefaultModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("defaultModelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) FunctionNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("functionNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) ModelDescriptionsByFunctionName() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescriptionsByFunctionName"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescription) UsesMultiFunctionSyntax() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("usesMultiFunctionSyntax"))
	return rv
}
