// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLAppleGazetteerParameters] class.
var (
	_MLAppleGazetteerParametersClass     MLAppleGazetteerParametersClass
	_MLAppleGazetteerParametersClassOnce sync.Once
)

func getMLAppleGazetteerParametersClass() MLAppleGazetteerParametersClass {
	_MLAppleGazetteerParametersClassOnce.Do(func() {
		_MLAppleGazetteerParametersClass = MLAppleGazetteerParametersClass{class: objc.GetClass("MLAppleGazetteerParameters")}
	})
	return _MLAppleGazetteerParametersClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAppleGazetteerParametersClass returns the class object for MLAppleGazetteerParameters.
func GetMLAppleGazetteerParametersClass() MLAppleGazetteerParametersClass {
	return getMLAppleGazetteerParametersClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAppleGazetteerParametersClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAppleGazetteerParametersClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAppleGazetteerParametersClass) Alloc() MLAppleGazetteerParameters {
	rv := objc.SendIfResponds[MLAppleGazetteerParameters](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAppleGazetteerParameters.InputFeatureName]
//   - [MLAppleGazetteerParameters.SetInputFeatureName]
//   - [MLAppleGazetteerParameters.LabelNames]
//   - [MLAppleGazetteerParameters.SetLabelNames]
//   - [MLAppleGazetteerParameters.Language]
//   - [MLAppleGazetteerParameters.SetLanguage]
//   - [MLAppleGazetteerParameters.Metadata]
//   - [MLAppleGazetteerParameters.SetMetadata]
//   - [MLAppleGazetteerParameters.ModelParameterData]
//   - [MLAppleGazetteerParameters.SetModelParameterData]
//   - [MLAppleGazetteerParameters.OutputFeatureName]
//   - [MLAppleGazetteerParameters.SetOutputFeatureName]
//   - [MLAppleGazetteerParameters.Revision]
//   - [MLAppleGazetteerParameters.SetRevision]
//   - [MLAppleGazetteerParameters.InitWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError]
type MLAppleGazetteerParameters struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAppleGazetteerParametersFromID constructs a [MLAppleGazetteerParameters] from an objc.ID.
func MLAppleGazetteerParametersFromID(id objc.ID) MLAppleGazetteerParameters {
	return MLAppleGazetteerParameters{objectivec.Object{ID: id}}
}

// Ensure MLAppleGazetteerParameters implements IMLAppleGazetteerParameters.
var _ IMLAppleGazetteerParameters = MLAppleGazetteerParameters{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAppleGazetteerParameters] class.
//
// # Methods
//
//   - [IMLAppleGazetteerParameters.InputFeatureName]
//   - [IMLAppleGazetteerParameters.SetInputFeatureName]
//   - [IMLAppleGazetteerParameters.LabelNames]
//   - [IMLAppleGazetteerParameters.SetLabelNames]
//   - [IMLAppleGazetteerParameters.Language]
//   - [IMLAppleGazetteerParameters.SetLanguage]
//   - [IMLAppleGazetteerParameters.Metadata]
//   - [IMLAppleGazetteerParameters.SetMetadata]
//   - [IMLAppleGazetteerParameters.ModelParameterData]
//   - [IMLAppleGazetteerParameters.SetModelParameterData]
//   - [IMLAppleGazetteerParameters.OutputFeatureName]
//   - [IMLAppleGazetteerParameters.SetOutputFeatureName]
//   - [IMLAppleGazetteerParameters.Revision]
//   - [IMLAppleGazetteerParameters.SetRevision]
//   - [IMLAppleGazetteerParameters.InitWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError]
type IMLAppleGazetteerParameters interface {
	objectivec.IObject

	// Topic: Methods

	InputFeatureName() string
	SetInputFeatureName(value string)
	LabelNames() foundation.INSArray
	SetLabelNames(value foundation.INSArray)
	Language() string
	SetLanguage(value string)
	Metadata() foundation.INSDictionary
	SetMetadata(value foundation.INSDictionary)
	ModelParameterData() foundation.NSData
	SetModelParameterData(value foundation.NSData)
	OutputFeatureName() string
	SetOutputFeatureName(value string)
	Revision() uint64
	SetRevision(value uint64)
	InitWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject, metadata objectivec.IObject) (MLAppleGazetteerParameters, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAppleGazetteerParameters) Init() MLAppleGazetteerParameters {
	rv := objc.SendIfResponds[MLAppleGazetteerParameters](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleGazetteerParameters) Autorelease() MLAppleGazetteerParameters {
	rv := objc.SendIfResponds[MLAppleGazetteerParameters](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAppleGazetteerParameters creates a new MLAppleGazetteerParameters instance.
func NewMLAppleGazetteerParameters() MLAppleGazetteerParameters {
	class := getMLAppleGazetteerParametersClass()
	rv := objc.SendIfResponds[MLAppleGazetteerParameters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleGazetteerParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject, metadata objectivec.IObject) (MLAppleGazetteerParameters, error) {
	var errorPtr objc.ID
	instance := getMLAppleGazetteerParametersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithData:language:inputFeatureName:outputFeatureName:modelData:labelNames:metadata:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleGazetteerParameters{}, &objc.UnrecognizedSelectorError{Selector: "initWithData:language:inputFeatureName:outputFeatureName:modelData:labelNames:metadata:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithData:language:inputFeatureName:outputFeatureName:modelData:labelNames:metadata:error:"), data, language, name, name2, data2, names, metadata, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleGazetteerParameters{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleGazetteerParameters{}, objc.ErrInitFailed
	}
	return MLAppleGazetteerParametersFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) InitWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject, metadata objectivec.IObject) (MLAppleGazetteerParameters, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithData:language:inputFeatureName:outputFeatureName:modelData:labelNames:metadata:error:"), data, language, name, name2, data2, names, metadata, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleGazetteerParameters{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLAppleGazetteerParametersFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) InputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) SetInputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setInputFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) LabelNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("labelNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) SetLabelNames(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLabelNames:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) Language() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("language"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) SetLanguage(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLanguage:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) Metadata() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("metadata"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) SetMetadata(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMetadata:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) ModelParameterData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelParameterData"))
	return foundation.NSDataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) SetModelParameterData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelParameterData:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) OutputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) SetOutputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setOutputFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) Revision() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("revision"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleGazetteerParameters) SetRevision(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setRevision:"), value)
}
