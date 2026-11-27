// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelVisionFeaturePrintInfo] class.
var (
	_MLModelVisionFeaturePrintInfoClass     MLModelVisionFeaturePrintInfoClass
	_MLModelVisionFeaturePrintInfoClassOnce sync.Once
)

func getMLModelVisionFeaturePrintInfoClass() MLModelVisionFeaturePrintInfoClass {
	_MLModelVisionFeaturePrintInfoClassOnce.Do(func() {
		_MLModelVisionFeaturePrintInfoClass = MLModelVisionFeaturePrintInfoClass{class: objc.GetClass("MLModelVisionFeaturePrintInfo")}
	})
	return _MLModelVisionFeaturePrintInfoClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelVisionFeaturePrintInfoClass returns the class object for MLModelVisionFeaturePrintInfo.
func GetMLModelVisionFeaturePrintInfoClass() MLModelVisionFeaturePrintInfoClass {
	return getMLModelVisionFeaturePrintInfoClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelVisionFeaturePrintInfoClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelVisionFeaturePrintInfoClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelVisionFeaturePrintInfoClass) Alloc() MLModelVisionFeaturePrintInfo {
	rv := objc.SendIfResponds[MLModelVisionFeaturePrintInfo](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelVisionFeaturePrintInfo.FeatureExtractorParameters]
//   - [MLModelVisionFeaturePrintInfo.SetFeatureExtractorParameters]
//   - [MLModelVisionFeaturePrintInfo.PostVisionFeaturePrintModel]
//   - [MLModelVisionFeaturePrintInfo.SetPostVisionFeaturePrintModel]
//   - [MLModelVisionFeaturePrintInfo.Version]
//   - [MLModelVisionFeaturePrintInfo.SetVersion]
type MLModelVisionFeaturePrintInfo struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelVisionFeaturePrintInfoFromID constructs a [MLModelVisionFeaturePrintInfo] from an objc.ID.
func MLModelVisionFeaturePrintInfoFromID(id objc.ID) MLModelVisionFeaturePrintInfo {
	return MLModelVisionFeaturePrintInfo{objectivec.Object{ID: id}}
}

// Ensure MLModelVisionFeaturePrintInfo implements IMLModelVisionFeaturePrintInfo.
var _ IMLModelVisionFeaturePrintInfo = MLModelVisionFeaturePrintInfo{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelVisionFeaturePrintInfo] class.
//
// # Methods
//
//   - [IMLModelVisionFeaturePrintInfo.FeatureExtractorParameters]
//   - [IMLModelVisionFeaturePrintInfo.SetFeatureExtractorParameters]
//   - [IMLModelVisionFeaturePrintInfo.PostVisionFeaturePrintModel]
//   - [IMLModelVisionFeaturePrintInfo.SetPostVisionFeaturePrintModel]
//   - [IMLModelVisionFeaturePrintInfo.Version]
//   - [IMLModelVisionFeaturePrintInfo.SetVersion]
type IMLModelVisionFeaturePrintInfo interface {
	objectivec.IObject

	// Topic: Methods

	FeatureExtractorParameters() objectivec.IObject
	SetFeatureExtractorParameters(value objectivec.IObject)
	PostVisionFeaturePrintModel() publicapi.IMLModel
	SetPostVisionFeaturePrintModel(value publicapi.IMLModel)
	Version() uint64
	SetVersion(value uint64)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelVisionFeaturePrintInfo) Init() MLModelVisionFeaturePrintInfo {
	rv := objc.SendIfResponds[MLModelVisionFeaturePrintInfo](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelVisionFeaturePrintInfo) Autorelease() MLModelVisionFeaturePrintInfo {
	rv := objc.SendIfResponds[MLModelVisionFeaturePrintInfo](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelVisionFeaturePrintInfo creates a new MLModelVisionFeaturePrintInfo instance.
func NewMLModelVisionFeaturePrintInfo() MLModelVisionFeaturePrintInfo {
	class := getMLModelVisionFeaturePrintInfoClass()
	rv := objc.SendIfResponds[MLModelVisionFeaturePrintInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelVisionFeaturePrintInfo) FeatureExtractorParameters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureExtractorParameters"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelVisionFeaturePrintInfo) SetFeatureExtractorParameters(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFeatureExtractorParameters:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelVisionFeaturePrintInfo) PostVisionFeaturePrintModel() publicapi.IMLModel {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("postVisionFeaturePrintModel"))
	return publicapi.MLModelFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelVisionFeaturePrintInfo) SetPostVisionFeaturePrintModel(value publicapi.IMLModel) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPostVisionFeaturePrintModel:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelVisionFeaturePrintInfo) Version() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("version"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelVisionFeaturePrintInfo) SetVersion(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setVersion:"), value)
}
