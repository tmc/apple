// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLAppleAudioFeatureExtractorSoundPrintParameters] class.
var (
	_MLAppleAudioFeatureExtractorSoundPrintParametersClass     MLAppleAudioFeatureExtractorSoundPrintParametersClass
	_MLAppleAudioFeatureExtractorSoundPrintParametersClassOnce sync.Once
)

func getMLAppleAudioFeatureExtractorSoundPrintParametersClass() MLAppleAudioFeatureExtractorSoundPrintParametersClass {
	_MLAppleAudioFeatureExtractorSoundPrintParametersClassOnce.Do(func() {
		_MLAppleAudioFeatureExtractorSoundPrintParametersClass = MLAppleAudioFeatureExtractorSoundPrintParametersClass{class: objc.GetClass("MLAppleAudioFeatureExtractorSoundPrintParameters")}
	})
	return _MLAppleAudioFeatureExtractorSoundPrintParametersClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAppleAudioFeatureExtractorSoundPrintParametersClass returns the class object for MLAppleAudioFeatureExtractorSoundPrintParameters.
func GetMLAppleAudioFeatureExtractorSoundPrintParametersClass() MLAppleAudioFeatureExtractorSoundPrintParametersClass {
	return getMLAppleAudioFeatureExtractorSoundPrintParametersClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAppleAudioFeatureExtractorSoundPrintParametersClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAppleAudioFeatureExtractorSoundPrintParametersClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAppleAudioFeatureExtractorSoundPrintParametersClass) Alloc() MLAppleAudioFeatureExtractorSoundPrintParameters {
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractorSoundPrintParameters](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAppleAudioFeatureExtractorSoundPrintParameters.SoundPrintVersion]
//   - [MLAppleAudioFeatureExtractorSoundPrintParameters.InitSoundPrintParameters]
type MLAppleAudioFeatureExtractorSoundPrintParameters struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAppleAudioFeatureExtractorSoundPrintParametersFromID constructs a [MLAppleAudioFeatureExtractorSoundPrintParameters] from an objc.ID.
func MLAppleAudioFeatureExtractorSoundPrintParametersFromID(id objc.ID) MLAppleAudioFeatureExtractorSoundPrintParameters {
	return MLAppleAudioFeatureExtractorSoundPrintParameters{objectivec.Object{ID: id}}
}

// Ensure MLAppleAudioFeatureExtractorSoundPrintParameters implements IMLAppleAudioFeatureExtractorSoundPrintParameters.
var _ IMLAppleAudioFeatureExtractorSoundPrintParameters = MLAppleAudioFeatureExtractorSoundPrintParameters{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAppleAudioFeatureExtractorSoundPrintParameters] class.
//
// # Methods
//
//   - [IMLAppleAudioFeatureExtractorSoundPrintParameters.SoundPrintVersion]
//   - [IMLAppleAudioFeatureExtractorSoundPrintParameters.InitSoundPrintParameters]
type IMLAppleAudioFeatureExtractorSoundPrintParameters interface {
	objectivec.IObject

	// Topic: Methods

	SoundPrintVersion() int64
	InitSoundPrintParameters(parameters int64) MLAppleAudioFeatureExtractorSoundPrintParameters
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAppleAudioFeatureExtractorSoundPrintParameters) Init() MLAppleAudioFeatureExtractorSoundPrintParameters {
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractorSoundPrintParameters](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleAudioFeatureExtractorSoundPrintParameters) Autorelease() MLAppleAudioFeatureExtractorSoundPrintParameters {
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractorSoundPrintParameters](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAppleAudioFeatureExtractorSoundPrintParameters creates a new MLAppleAudioFeatureExtractorSoundPrintParameters instance.
func NewMLAppleAudioFeatureExtractorSoundPrintParameters() MLAppleAudioFeatureExtractorSoundPrintParameters {
	class := getMLAppleAudioFeatureExtractorSoundPrintParametersClass()
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractorSoundPrintParameters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleAudioFeatureExtractorSoundPrintParametersSoundPrintParameters(parameters int64) MLAppleAudioFeatureExtractorSoundPrintParameters {
	instance := getMLAppleAudioFeatureExtractorSoundPrintParametersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initSoundPrintParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleAudioFeatureExtractorSoundPrintParameters{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initSoundPrintParameters:"), parameters)
	return MLAppleAudioFeatureExtractorSoundPrintParametersFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleAudioFeatureExtractorSoundPrintParameters) InitSoundPrintParameters(parameters int64) MLAppleAudioFeatureExtractorSoundPrintParameters {
	rv := objc.SendIfResponds[MLAppleAudioFeatureExtractorSoundPrintParameters](m.ID, objc.Sel("initSoundPrintParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleAudioFeatureExtractorSoundPrintParameters) SoundPrintVersion() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("soundPrintVersion"))
	return rv
}
