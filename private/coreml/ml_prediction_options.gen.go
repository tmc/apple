// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLPredictionOptions] class.
var (
	_MLPredictionOptionsClass     MLPredictionOptionsClass
	_MLPredictionOptionsClassOnce sync.Once
)

func getMLPredictionOptionsClass() MLPredictionOptionsClass {
	_MLPredictionOptionsClassOnce.Do(func() {
		_MLPredictionOptionsClass = MLPredictionOptionsClass{class: objc.GetClass("MLPredictionOptions")}
	})
	return _MLPredictionOptionsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPredictionOptionsClass returns the class object for MLPredictionOptions.
func GetMLPredictionOptionsClass() MLPredictionOptionsClass {
	return getMLPredictionOptionsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPredictionOptionsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPredictionOptionsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPredictionOptions extends [publicapi.MLPredictionOptions] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLPredictionOptions{MLPredictionOptions: x}
//
// # Methods
//
//   - [MLPredictionOptions._validateDirectBindingExpectationsDirectlyBoundFeatureNamesUnexpectedDirectBindingsUnexpectedCopyBindings]
//   - [MLPredictionOptions.ValidateDirectBindingExpectationsDirectlyBoundFeatureNamesUnexpectedDirectBindingsUnexpectedCopyBindings]
//   - [MLPredictionOptions.CanValidateDirectBindingExpectationsDirectlyBoundFeatureNamesUnexpectedDirectBindingsUnexpectedCopyBindings]
//   - [MLPredictionOptions.EncodeWithCoder]
//   - [MLPredictionOptions.ValidateExpectationsWithDirectlyBoundInputsOutputsError]
//   - [MLPredictionOptions.InitWithCoder]
//   - [MLPredictionOptions.InitWithUsesCPUOnly]
//   - [MLPredictionOptions.AneExecutionPriority]
//   - [MLPredictionOptions.SetAneExecutionPriority]
//   - [MLPredictionOptions.AneQoS]
//   - [MLPredictionOptions.SetAneQoS]
//   - [MLPredictionOptions.AutomaticOutputBackingMode]
//   - [MLPredictionOptions.SetAutomaticOutputBackingMode]
//   - [MLPredictionOptions.ClassifyTopK]
//   - [MLPredictionOptions.SetClassifyTopK]
//   - [MLPredictionOptions.CompletionSyncPoint]
//   - [MLPredictionOptions.SetCompletionSyncPoint]
//   - [MLPredictionOptions.E5rtStreamReuseExpectation]
//   - [MLPredictionOptions.SetE5rtStreamReuseExpectation]
//   - [MLPredictionOptions.EnablePixelBufferDirectBinding]
//   - [MLPredictionOptions.SetEnablePixelBufferDirectBinding]
//   - [MLPredictionOptions.HasDirectBindingExpectations]
//   - [MLPredictionOptions.InferenceFrameDataSerialization]
//   - [MLPredictionOptions.SetInferenceFrameDataSerialization]
//   - [MLPredictionOptions.InputDirectBindingExpectations]
//   - [MLPredictionOptions.SetInputDirectBindingExpectations]
//   - [MLPredictionOptions.MaxComputationBatchSize]
//   - [MLPredictionOptions.SetMaxComputationBatchSize]
//   - [MLPredictionOptions.OutputDirectBindingExpectations]
//   - [MLPredictionOptions.SetOutputDirectBindingExpectations]
//   - [MLPredictionOptions.ParentSignpostID]
//   - [MLPredictionOptions.SetParentSignpostID]
//   - [MLPredictionOptions.PredictionUsesCPU]
//   - [MLPredictionOptions.UsesCPUOnly]
//   - [MLPredictionOptions.SetUsesCPUOnly]
//   - [MLPredictionOptions.WaitSyncPoints]
//   - [MLPredictionOptions.SetWaitSyncPoints]
type MLPredictionOptions struct {
	publicapi.MLPredictionOptions
}

var _ publicapi.IMLPredictionOptions = MLPredictionOptions{}

func (m MLPredictionOptions) _validateDirectBindingExpectationsDirectlyBoundFeatureNamesUnexpectedDirectBindingsUnexpectedCopyBindings(expectations objectivec.IObject, names objectivec.IObject, bindings *objc.ID, bindings2 *objc.ID) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_validateDirectBindingExpectations:directlyBoundFeatureNames:unexpectedDirectBindings:unexpectedCopyBindings:"), expectations, names, unsafe.Pointer(bindings), unsafe.Pointer(bindings2))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ValidateDirectBindingExpectationsDirectlyBoundFeatureNamesUnexpectedDirectBindingsUnexpectedCopyBindings is an exported wrapper for the private method _validateDirectBindingExpectationsDirectlyBoundFeatureNamesUnexpectedDirectBindingsUnexpectedCopyBindings.
func (m MLPredictionOptions) ValidateDirectBindingExpectationsDirectlyBoundFeatureNamesUnexpectedDirectBindingsUnexpectedCopyBindings(expectations objectivec.IObject, names objectivec.IObject, bindings *objc.ID, bindings2 *objc.ID) (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_validateDirectBindingExpectations:directlyBoundFeatureNames:unexpectedDirectBindings:unexpectedCopyBindings:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_validateDirectBindingExpectations:directlyBoundFeatureNames:unexpectedDirectBindings:unexpectedCopyBindings:"}
		return false, err
	}
	return m._validateDirectBindingExpectationsDirectlyBoundFeatureNamesUnexpectedDirectBindingsUnexpectedCopyBindings(expectations, names, bindings, bindings2), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanValidateDirectBindingExpectationsDirectlyBoundFeatureNamesUnexpectedDirectBindingsUnexpectedCopyBindings reports whether the receiver responds to the private selector _validateDirectBindingExpectations:directlyBoundFeatureNames:unexpectedDirectBindings:unexpectedCopyBindings:.
func (m MLPredictionOptions) CanValidateDirectBindingExpectationsDirectlyBoundFeatureNamesUnexpectedDirectBindingsUnexpectedCopyBindings() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_validateDirectBindingExpectations:directlyBoundFeatureNames:unexpectedDirectBindings:unexpectedCopyBindings:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("encodeWithCoder:"), coder)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) ValidateExpectationsWithDirectlyBoundInputsOutputsError(inputs objectivec.IObject, outputs objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](m.ID, objc.Sel("validateExpectationsWithDirectlyBoundInputs:outputs:error:"), inputs, outputs, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("validateExpectationsWithDirectlyBoundInputs:outputs:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) InitWithCoder(coder foundation.INSCoder) publicapi.MLPredictionOptions {
	rv := objc.SendIfResponds[publicapi.MLPredictionOptions](m.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) InitWithUsesCPUOnly(cPUOnly bool) publicapi.MLPredictionOptions {
	rv := objc.SendIfResponds[publicapi.MLPredictionOptions](m.ID, objc.Sel("initWithUsesCPUOnly:"), cPUOnly)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPredictionOptionsClass MLPredictionOptionsClass) DefaultOptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLPredictionOptionsClass.class), objc.Sel("defaultOptions"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPredictionOptionsClass MLPredictionOptionsClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLPredictionOptionsClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) AneExecutionPriority() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("aneExecutionPriority"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetAneExecutionPriority(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setAneExecutionPriority:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) AneQoS() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("aneQoS"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetAneQoS(value uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setAneQoS:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) AutomaticOutputBackingMode() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("automaticOutputBackingMode"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetAutomaticOutputBackingMode(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setAutomaticOutputBackingMode:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) ClassifyTopK() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("classifyTopK"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetClassifyTopK(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setClassifyTopK:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) CompletionSyncPoint() IMLPredictionSyncPoint {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("completionSyncPoint"))
	return MLPredictionSyncPointFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetCompletionSyncPoint(value IMLPredictionSyncPoint) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCompletionSyncPoint:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) E5rtStreamReuseExpectation() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("e5rtStreamReuseExpectation"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetE5rtStreamReuseExpectation(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setE5rtStreamReuseExpectation:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) EnablePixelBufferDirectBinding() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("enablePixelBufferDirectBinding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetEnablePixelBufferDirectBinding(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setEnablePixelBufferDirectBinding:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) HasDirectBindingExpectations() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasDirectBindingExpectations"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) InferenceFrameDataSerialization() IMLInferenceFrameDataSerialization {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inferenceFrameDataSerialization"))
	return MLInferenceFrameDataSerializationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetInferenceFrameDataSerialization(value IMLInferenceFrameDataSerialization) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setInferenceFrameDataSerialization:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) InputDirectBindingExpectations() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputDirectBindingExpectations"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetInputDirectBindingExpectations(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setInputDirectBindingExpectations:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) MaxComputationBatchSize() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("maxComputationBatchSize"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetMaxComputationBatchSize(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMaxComputationBatchSize:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) OutputDirectBindingExpectations() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputDirectBindingExpectations"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetOutputDirectBindingExpectations(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setOutputDirectBindingExpectations:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) ParentSignpostID() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("parentSignpostID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetParentSignpostID(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setParentSignpostID:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) PredictionUsesCPU() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("predictionUsesCPU"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) UsesCPUOnly() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("usesCPUOnly"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetUsesCPUOnly(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setUsesCPUOnly:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) WaitSyncPoints() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("waitSyncPoints"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPredictionOptions) SetWaitSyncPoints(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setWaitSyncPoints:"), value)
}
