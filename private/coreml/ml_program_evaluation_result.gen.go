// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLProgramEvaluationResult] class.
var (
	_MLProgramEvaluationResultClass     MLProgramEvaluationResultClass
	_MLProgramEvaluationResultClassOnce sync.Once
)

func getMLProgramEvaluationResultClass() MLProgramEvaluationResultClass {
	_MLProgramEvaluationResultClassOnce.Do(func() {
		_MLProgramEvaluationResultClass = MLProgramEvaluationResultClass{class: objc.GetClass("MLProgramEvaluationResult")}
	})
	return _MLProgramEvaluationResultClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLProgramEvaluationResultClass returns the class object for MLProgramEvaluationResult.
func GetMLProgramEvaluationResultClass() MLProgramEvaluationResultClass {
	return getMLProgramEvaluationResultClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLProgramEvaluationResultClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLProgramEvaluationResultClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLProgramEvaluationResultClass) Alloc() MLProgramEvaluationResult {
	rv := objc.SendIfResponds[MLProgramEvaluationResult](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLProgramEvaluationResult.EvaluationMetrics]
//   - [MLProgramEvaluationResult.SetEvaluationMetrics]
//   - [MLProgramEvaluationResult.Loss]
//   - [MLProgramEvaluationResult.SetLoss]
type MLProgramEvaluationResult struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProgramEvaluationResultFromID constructs a [MLProgramEvaluationResult] from an objc.ID.
func MLProgramEvaluationResultFromID(id objc.ID) MLProgramEvaluationResult {
	return MLProgramEvaluationResult{objectivec.Object{ID: id}}
}

// Ensure MLProgramEvaluationResult implements IMLProgramEvaluationResult.
var _ IMLProgramEvaluationResult = MLProgramEvaluationResult{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLProgramEvaluationResult] class.
//
// # Methods
//
//   - [IMLProgramEvaluationResult.EvaluationMetrics]
//   - [IMLProgramEvaluationResult.SetEvaluationMetrics]
//   - [IMLProgramEvaluationResult.Loss]
//   - [IMLProgramEvaluationResult.SetLoss]
type IMLProgramEvaluationResult interface {
	objectivec.IObject

	// Topic: Methods

	EvaluationMetrics() unsafe.Pointer
	SetEvaluationMetrics(value unsafe.Pointer)
	Loss() float64
	SetLoss(value float64)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLProgramEvaluationResult) Init() MLProgramEvaluationResult {
	rv := objc.SendIfResponds[MLProgramEvaluationResult](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLProgramEvaluationResult) Autorelease() MLProgramEvaluationResult {
	rv := objc.SendIfResponds[MLProgramEvaluationResult](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLProgramEvaluationResult creates a new MLProgramEvaluationResult instance.
func NewMLProgramEvaluationResult() MLProgramEvaluationResult {
	class := getMLProgramEvaluationResultClass()
	rv := objc.SendIfResponds[MLProgramEvaluationResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramEvaluationResult) EvaluationMetrics() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("evaluationMetrics"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramEvaluationResult) SetEvaluationMetrics(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setEvaluationMetrics:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramEvaluationResult) Loss() float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("loss"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramEvaluationResult) SetLoss(value float64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLoss:"), value)
}
