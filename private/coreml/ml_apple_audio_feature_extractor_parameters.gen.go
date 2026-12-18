// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLAppleAudioFeatureExtractorParameters] class.
var (
	_MLAppleAudioFeatureExtractorParametersClass     MLAppleAudioFeatureExtractorParametersClass
	_MLAppleAudioFeatureExtractorParametersClassOnce sync.Once
)

func getMLAppleAudioFeatureExtractorParametersClass() MLAppleAudioFeatureExtractorParametersClass {
	_MLAppleAudioFeatureExtractorParametersClassOnce.Do(func() {
		_MLAppleAudioFeatureExtractorParametersClass = MLAppleAudioFeatureExtractorParametersClass{class: objc.GetClass("MLAppleAudioFeatureExtractorParameters")}
	})
	return _MLAppleAudioFeatureExtractorParametersClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAppleAudioFeatureExtractorParametersClass returns the class object for MLAppleAudioFeatureExtractorParameters.
func GetMLAppleAudioFeatureExtractorParametersClass() MLAppleAudioFeatureExtractorParametersClass {
	return getMLAppleAudioFeatureExtractorParametersClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAppleAudioFeatureExtractorParametersClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAppleAudioFeatureExtractorParametersClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAppleAudioFeatureExtractorParametersClass) Alloc() MLAppleAudioFeatureExtractorParameters {
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractorParameters](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAppleAudioFeatureExtractorParameters.FeatureExtractorParameters]
//   - [MLAppleAudioFeatureExtractorParameters.InitWithSoundPrintParameters]
type MLAppleAudioFeatureExtractorParameters struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAppleAudioFeatureExtractorParametersFromID constructs a [MLAppleAudioFeatureExtractorParameters] from an objc.ID.
func MLAppleAudioFeatureExtractorParametersFromID(id objc.ID) MLAppleAudioFeatureExtractorParameters {
	return MLAppleAudioFeatureExtractorParameters{objectivec.Object{ID: id}}
}

// Ensure MLAppleAudioFeatureExtractorParameters implements IMLAppleAudioFeatureExtractorParameters.
var _ IMLAppleAudioFeatureExtractorParameters = MLAppleAudioFeatureExtractorParameters{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAppleAudioFeatureExtractorParameters] class.
//
// # Methods
//
//   - [IMLAppleAudioFeatureExtractorParameters.FeatureExtractorParameters]
//   - [IMLAppleAudioFeatureExtractorParameters.InitWithSoundPrintParameters]
type IMLAppleAudioFeatureExtractorParameters interface {
	objectivec.IObject

	// Topic: Methods

	FeatureExtractorParameters() objectivec.IObject
	InitWithSoundPrintParameters(parameters objectivec.IObject) MLAppleAudioFeatureExtractorParameters
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAppleAudioFeatureExtractorParameters) Init() MLAppleAudioFeatureExtractorParameters {
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractorParameters](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleAudioFeatureExtractorParameters) Autorelease() MLAppleAudioFeatureExtractorParameters {
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractorParameters](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAppleAudioFeatureExtractorParameters creates a new MLAppleAudioFeatureExtractorParameters instance.
func NewMLAppleAudioFeatureExtractorParameters() MLAppleAudioFeatureExtractorParameters {
	class := getMLAppleAudioFeatureExtractorParametersClass()
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractorParameters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleAudioFeatureExtractorParametersWithSoundPrintParameters(parameters objectivec.IObject) MLAppleAudioFeatureExtractorParameters {
	instance := getMLAppleAudioFeatureExtractorParametersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSoundPrintParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleAudioFeatureExtractorParameters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSoundPrintParameters:"), parameters)
	return MLAppleAudioFeatureExtractorParametersFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleAudioFeatureExtractorParameters) InitWithSoundPrintParameters(parameters objectivec.IObject) MLAppleAudioFeatureExtractorParameters {
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractorParameters](m.ID, objc.Sel("initWithSoundPrintParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleAudioFeatureExtractorParameters) FeatureExtractorParameters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureExtractorParameters"))
	return objectivec.Object{ID: rv}
}
