// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLInferenceFrameDataSerialization] class.
var (
	_MLInferenceFrameDataSerializationClass     MLInferenceFrameDataSerializationClass
	_MLInferenceFrameDataSerializationClassOnce sync.Once
)

func getMLInferenceFrameDataSerializationClass() MLInferenceFrameDataSerializationClass {
	_MLInferenceFrameDataSerializationClassOnce.Do(func() {
		_MLInferenceFrameDataSerializationClass = MLInferenceFrameDataSerializationClass{class: objc.GetClass("MLInferenceFrameDataSerialization")}
	})
	return _MLInferenceFrameDataSerializationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLInferenceFrameDataSerializationClass returns the class object for MLInferenceFrameDataSerialization.
func GetMLInferenceFrameDataSerializationClass() MLInferenceFrameDataSerializationClass {
	return getMLInferenceFrameDataSerializationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLInferenceFrameDataSerializationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLInferenceFrameDataSerializationClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLInferenceFrameDataSerializationClass) Alloc() MLInferenceFrameDataSerialization {
	rv := objc.SendIfResponds[MLInferenceFrameDataSerialization](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLInferenceFrameDataSerialization.ModelIOFrameData]
//   - [MLInferenceFrameDataSerialization.SetModelIOFrameData]
//   - [MLInferenceFrameDataSerialization.OutputDirectoryURL]
//   - [MLInferenceFrameDataSerialization.SetOutputDirectoryURL]
//   - [MLInferenceFrameDataSerialization.Prefix]
//   - [MLInferenceFrameDataSerialization.SetPrefix]
//   - [MLInferenceFrameDataSerialization.SegmentIOFrameData]
//   - [MLInferenceFrameDataSerialization.SetSegmentIOFrameData]
//   - [MLInferenceFrameDataSerialization.ShouldOverwrite]
//   - [MLInferenceFrameDataSerialization.SetShouldOverwrite]
//   - [MLInferenceFrameDataSerialization.InitWithOutputDirectoryPrefix]
//   - [MLInferenceFrameDataSerialization.InitWithOutputDirectoryPrefixShouldOverwriteModelIOFrameDataSegmentIOFrameData]
type MLInferenceFrameDataSerialization struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLInferenceFrameDataSerializationFromID constructs a [MLInferenceFrameDataSerialization] from an objc.ID.
func MLInferenceFrameDataSerializationFromID(id objc.ID) MLInferenceFrameDataSerialization {
	return MLInferenceFrameDataSerialization{objectivec.Object{ID: id}}
}

// Ensure MLInferenceFrameDataSerialization implements IMLInferenceFrameDataSerialization.
var _ IMLInferenceFrameDataSerialization = MLInferenceFrameDataSerialization{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLInferenceFrameDataSerialization] class.
//
// # Methods
//
//   - [IMLInferenceFrameDataSerialization.ModelIOFrameData]
//   - [IMLInferenceFrameDataSerialization.SetModelIOFrameData]
//   - [IMLInferenceFrameDataSerialization.OutputDirectoryURL]
//   - [IMLInferenceFrameDataSerialization.SetOutputDirectoryURL]
//   - [IMLInferenceFrameDataSerialization.Prefix]
//   - [IMLInferenceFrameDataSerialization.SetPrefix]
//   - [IMLInferenceFrameDataSerialization.SegmentIOFrameData]
//   - [IMLInferenceFrameDataSerialization.SetSegmentIOFrameData]
//   - [IMLInferenceFrameDataSerialization.ShouldOverwrite]
//   - [IMLInferenceFrameDataSerialization.SetShouldOverwrite]
//   - [IMLInferenceFrameDataSerialization.InitWithOutputDirectoryPrefix]
//   - [IMLInferenceFrameDataSerialization.InitWithOutputDirectoryPrefixShouldOverwriteModelIOFrameDataSegmentIOFrameData]
type IMLInferenceFrameDataSerialization interface {
	objectivec.IObject

	// Topic: Methods

	ModelIOFrameData() bool
	SetModelIOFrameData(value bool)
	OutputDirectoryURL() foundation.NSURL
	SetOutputDirectoryURL(value foundation.NSURL)
	Prefix() string
	SetPrefix(value string)
	SegmentIOFrameData() bool
	SetSegmentIOFrameData(value bool)
	ShouldOverwrite() bool
	SetShouldOverwrite(value bool)
	InitWithOutputDirectoryPrefix(directory objectivec.IObject, prefix objectivec.IObject) MLInferenceFrameDataSerialization
	InitWithOutputDirectoryPrefixShouldOverwriteModelIOFrameDataSegmentIOFrameData(directory objectivec.IObject, prefix objectivec.IObject, overwrite bool, data bool, data2 bool) MLInferenceFrameDataSerialization
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLInferenceFrameDataSerialization) Init() MLInferenceFrameDataSerialization {
	rv := objc.SendIfResponds[MLInferenceFrameDataSerialization](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLInferenceFrameDataSerialization) Autorelease() MLInferenceFrameDataSerialization {
	rv := objc.SendIfResponds[MLInferenceFrameDataSerialization](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLInferenceFrameDataSerialization creates a new MLInferenceFrameDataSerialization instance.
func NewMLInferenceFrameDataSerialization() MLInferenceFrameDataSerialization {
	class := getMLInferenceFrameDataSerializationClass()
	rv := objc.SendIfResponds[MLInferenceFrameDataSerialization](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLInferenceFrameDataSerializationWithOutputDirectoryPrefix(directory objectivec.IObject, prefix objectivec.IObject) MLInferenceFrameDataSerialization {
	instance := getMLInferenceFrameDataSerializationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithOutputDirectory:prefix:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLInferenceFrameDataSerialization{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOutputDirectory:prefix:"), directory, prefix)
	return MLInferenceFrameDataSerializationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLInferenceFrameDataSerializationWithOutputDirectoryPrefixShouldOverwriteModelIOFrameDataSegmentIOFrameData(directory objectivec.IObject, prefix objectivec.IObject, overwrite bool, data bool, data2 bool) MLInferenceFrameDataSerialization {
	instance := getMLInferenceFrameDataSerializationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithOutputDirectory:prefix:shouldOverwrite:modelIOFrameData:segmentIOFrameData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLInferenceFrameDataSerialization{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOutputDirectory:prefix:shouldOverwrite:modelIOFrameData:segmentIOFrameData:"), directory, prefix, overwrite, data, data2)
	return MLInferenceFrameDataSerializationFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInferenceFrameDataSerialization) InitWithOutputDirectoryPrefix(directory objectivec.IObject, prefix objectivec.IObject) MLInferenceFrameDataSerialization {
	rv := objc.SendIfResponds[MLInferenceFrameDataSerialization](m.ID, objc.Sel("initWithOutputDirectory:prefix:"), directory, prefix)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInferenceFrameDataSerialization) InitWithOutputDirectoryPrefixShouldOverwriteModelIOFrameDataSegmentIOFrameData(directory objectivec.IObject, prefix objectivec.IObject, overwrite bool, data bool, data2 bool) MLInferenceFrameDataSerialization {
	rv := objc.SendIfResponds[MLInferenceFrameDataSerialization](m.ID, objc.Sel("initWithOutputDirectory:prefix:shouldOverwrite:modelIOFrameData:segmentIOFrameData:"), directory, prefix, overwrite, data, data2)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInferenceFrameDataSerialization) ModelIOFrameData() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("modelIOFrameData"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInferenceFrameDataSerialization) SetModelIOFrameData(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelIOFrameData:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInferenceFrameDataSerialization) OutputDirectoryURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputDirectoryURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInferenceFrameDataSerialization) SetOutputDirectoryURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setOutputDirectoryURL:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInferenceFrameDataSerialization) Prefix() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("prefix"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInferenceFrameDataSerialization) SetPrefix(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPrefix:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInferenceFrameDataSerialization) SegmentIOFrameData() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("segmentIOFrameData"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInferenceFrameDataSerialization) SetSegmentIOFrameData(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSegmentIOFrameData:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInferenceFrameDataSerialization) ShouldOverwrite() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("shouldOverwrite"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLInferenceFrameDataSerialization) SetShouldOverwrite(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setShouldOverwrite:"), value)
}
