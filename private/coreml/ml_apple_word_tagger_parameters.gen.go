// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLAppleWordTaggerParameters] class.
var (
	_MLAppleWordTaggerParametersClass     MLAppleWordTaggerParametersClass
	_MLAppleWordTaggerParametersClassOnce sync.Once
)

func getMLAppleWordTaggerParametersClass() MLAppleWordTaggerParametersClass {
	_MLAppleWordTaggerParametersClassOnce.Do(func() {
		_MLAppleWordTaggerParametersClass = MLAppleWordTaggerParametersClass{class: objc.GetClass("MLAppleWordTaggerParameters")}
	})
	return _MLAppleWordTaggerParametersClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAppleWordTaggerParametersClass returns the class object for MLAppleWordTaggerParameters.
func GetMLAppleWordTaggerParametersClass() MLAppleWordTaggerParametersClass {
	return getMLAppleWordTaggerParametersClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAppleWordTaggerParametersClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAppleWordTaggerParametersClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAppleWordTaggerParametersClass) Alloc() MLAppleWordTaggerParameters {
	rv := objc.SendIfResponds[MLAppleWordTaggerParameters](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAppleWordTaggerParameters.InputFeatureName]
//   - [MLAppleWordTaggerParameters.SetInputFeatureName]
//   - [MLAppleWordTaggerParameters.Language]
//   - [MLAppleWordTaggerParameters.SetLanguage]
//   - [MLAppleWordTaggerParameters.Metadata]
//   - [MLAppleWordTaggerParameters.SetMetadata]
//   - [MLAppleWordTaggerParameters.ModelParameterData]
//   - [MLAppleWordTaggerParameters.SetModelParameterData]
//   - [MLAppleWordTaggerParameters.Revision]
//   - [MLAppleWordTaggerParameters.SetRevision]
//   - [MLAppleWordTaggerParameters.TagNames]
//   - [MLAppleWordTaggerParameters.SetTagNames]
//   - [MLAppleWordTaggerParameters.TokenLengthsOutputFeatureName]
//   - [MLAppleWordTaggerParameters.SetTokenLengthsOutputFeatureName]
//   - [MLAppleWordTaggerParameters.TokenLocationsOutputFeatureName]
//   - [MLAppleWordTaggerParameters.SetTokenLocationsOutputFeatureName]
//   - [MLAppleWordTaggerParameters.TokenTagsOutputFeatureName]
//   - [MLAppleWordTaggerParameters.SetTokenTagsOutputFeatureName]
//   - [MLAppleWordTaggerParameters.TokensOutputFeatureName]
//   - [MLAppleWordTaggerParameters.SetTokensOutputFeatureName]
//   - [MLAppleWordTaggerParameters.InitWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesError]
//   - [MLAppleWordTaggerParameters.InitWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesMetadataError]
type MLAppleWordTaggerParameters struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAppleWordTaggerParametersFromID constructs a [MLAppleWordTaggerParameters] from an objc.ID.
func MLAppleWordTaggerParametersFromID(id objc.ID) MLAppleWordTaggerParameters {
	return MLAppleWordTaggerParameters{objectivec.Object{ID: id}}
}

// Ensure MLAppleWordTaggerParameters implements IMLAppleWordTaggerParameters.
var _ IMLAppleWordTaggerParameters = MLAppleWordTaggerParameters{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAppleWordTaggerParameters] class.
//
// # Methods
//
//   - [IMLAppleWordTaggerParameters.InputFeatureName]
//   - [IMLAppleWordTaggerParameters.SetInputFeatureName]
//   - [IMLAppleWordTaggerParameters.Language]
//   - [IMLAppleWordTaggerParameters.SetLanguage]
//   - [IMLAppleWordTaggerParameters.Metadata]
//   - [IMLAppleWordTaggerParameters.SetMetadata]
//   - [IMLAppleWordTaggerParameters.ModelParameterData]
//   - [IMLAppleWordTaggerParameters.SetModelParameterData]
//   - [IMLAppleWordTaggerParameters.Revision]
//   - [IMLAppleWordTaggerParameters.SetRevision]
//   - [IMLAppleWordTaggerParameters.TagNames]
//   - [IMLAppleWordTaggerParameters.SetTagNames]
//   - [IMLAppleWordTaggerParameters.TokenLengthsOutputFeatureName]
//   - [IMLAppleWordTaggerParameters.SetTokenLengthsOutputFeatureName]
//   - [IMLAppleWordTaggerParameters.TokenLocationsOutputFeatureName]
//   - [IMLAppleWordTaggerParameters.SetTokenLocationsOutputFeatureName]
//   - [IMLAppleWordTaggerParameters.TokenTagsOutputFeatureName]
//   - [IMLAppleWordTaggerParameters.SetTokenTagsOutputFeatureName]
//   - [IMLAppleWordTaggerParameters.TokensOutputFeatureName]
//   - [IMLAppleWordTaggerParameters.SetTokensOutputFeatureName]
//   - [IMLAppleWordTaggerParameters.InitWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesError]
//   - [IMLAppleWordTaggerParameters.InitWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesMetadataError]
type IMLAppleWordTaggerParameters interface {
	objectivec.IObject

	// Topic: Methods

	InputFeatureName() string
	SetInputFeatureName(value string)
	Language() string
	SetLanguage(value string)
	Metadata() foundation.INSDictionary
	SetMetadata(value foundation.INSDictionary)
	ModelParameterData() foundation.NSData
	SetModelParameterData(value foundation.NSData)
	Revision() uint64
	SetRevision(value uint64)
	TagNames() foundation.INSArray
	SetTagNames(value foundation.INSArray)
	TokenLengthsOutputFeatureName() string
	SetTokenLengthsOutputFeatureName(value string)
	TokenLocationsOutputFeatureName() string
	SetTokenLocationsOutputFeatureName(value string)
	TokenTagsOutputFeatureName() string
	SetTokenTagsOutputFeatureName(value string)
	TokensOutputFeatureName() string
	SetTokensOutputFeatureName(value string)
	InitWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, name5 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject) (MLAppleWordTaggerParameters, error)
	InitWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesMetadataError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, name5 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject, metadata objectivec.IObject) (MLAppleWordTaggerParameters, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAppleWordTaggerParameters) Init() MLAppleWordTaggerParameters {
	rv := objc.SendIfResponds[MLAppleWordTaggerParameters](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleWordTaggerParameters) Autorelease() MLAppleWordTaggerParameters {
	rv := objc.SendIfResponds[MLAppleWordTaggerParameters](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAppleWordTaggerParameters creates a new MLAppleWordTaggerParameters instance.
func NewMLAppleWordTaggerParameters() MLAppleWordTaggerParameters {
	class := getMLAppleWordTaggerParametersClass()
	rv := objc.SendIfResponds[MLAppleWordTaggerParameters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordTaggerParametersWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, name5 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject) (MLAppleWordTaggerParameters, error) {
	var errorPtr objc.ID
	instance := getMLAppleWordTaggerParametersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithData:language:inputFeatureName:tokensFeatureName:tokenTagsFeatureName:tokenLocationsFeatureName:tokenLengthsFeatureName:modelData:tagNames:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordTaggerParameters{}, &objc.UnrecognizedSelectorError{Selector: "initWithData:language:inputFeatureName:tokensFeatureName:tokenTagsFeatureName:tokenLocationsFeatureName:tokenLengthsFeatureName:modelData:tagNames:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithData:language:inputFeatureName:tokensFeatureName:tokenTagsFeatureName:tokenLocationsFeatureName:tokenLengthsFeatureName:modelData:tagNames:error:"), data, language, name, name2, name3, name4, name5, data2, names, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleWordTaggerParameters{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleWordTaggerParameters{}, objc.ErrInitFailed
	}
	return MLAppleWordTaggerParametersFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleWordTaggerParametersWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesMetadataError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, name5 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject, metadata objectivec.IObject) (MLAppleWordTaggerParameters, error) {
	var errorPtr objc.ID
	instance := getMLAppleWordTaggerParametersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithData:language:inputFeatureName:tokensFeatureName:tokenTagsFeatureName:tokenLocationsFeatureName:tokenLengthsFeatureName:modelData:tagNames:metadata:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleWordTaggerParameters{}, &objc.UnrecognizedSelectorError{Selector: "initWithData:language:inputFeatureName:tokensFeatureName:tokenTagsFeatureName:tokenLocationsFeatureName:tokenLengthsFeatureName:modelData:tagNames:metadata:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithData:language:inputFeatureName:tokensFeatureName:tokenTagsFeatureName:tokenLocationsFeatureName:tokenLengthsFeatureName:modelData:tagNames:metadata:error:"), data, language, name, name2, name3, name4, name5, data2, names, metadata, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleWordTaggerParameters{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleWordTaggerParameters{}, objc.ErrInitFailed
	}
	return MLAppleWordTaggerParametersFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) InitWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, name5 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject) (MLAppleWordTaggerParameters, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithData:language:inputFeatureName:tokensFeatureName:tokenTagsFeatureName:tokenLocationsFeatureName:tokenLengthsFeatureName:modelData:tagNames:error:"), data, language, name, name2, name3, name4, name5, data2, names, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleWordTaggerParameters{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLAppleWordTaggerParametersFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) InitWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesMetadataError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, name5 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject, metadata objectivec.IObject) (MLAppleWordTaggerParameters, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithData:language:inputFeatureName:tokensFeatureName:tokenTagsFeatureName:tokenLocationsFeatureName:tokenLengthsFeatureName:modelData:tagNames:metadata:error:"), data, language, name, name2, name3, name4, name5, data2, names, metadata, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleWordTaggerParameters{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLAppleWordTaggerParametersFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) InputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) SetInputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setInputFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) Language() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("language"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) SetLanguage(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLanguage:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) Metadata() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("metadata"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) SetMetadata(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMetadata:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) ModelParameterData() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelParameterData"))
	return foundation.NSDataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) SetModelParameterData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelParameterData:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) Revision() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("revision"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) SetRevision(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setRevision:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) TagNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tagNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) SetTagNames(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTagNames:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) TokenLengthsOutputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenLengthsOutputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) SetTokenLengthsOutputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTokenLengthsOutputFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) TokenLocationsOutputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenLocationsOutputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) SetTokenLocationsOutputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTokenLocationsOutputFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) TokenTagsOutputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokenTagsOutputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) SetTokenTagsOutputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTokenTagsOutputFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) TokensOutputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("tokensOutputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleWordTaggerParameters) SetTokensOutputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTokensOutputFeatureName:"), objc.String(value))
}
