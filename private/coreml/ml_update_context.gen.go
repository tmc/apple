// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLUpdateContext] class.
var (
	_MLUpdateContextClass     MLUpdateContextClass
	_MLUpdateContextClassOnce sync.Once
)

func getMLUpdateContextClass() MLUpdateContextClass {
	_MLUpdateContextClassOnce.Do(func() {
		_MLUpdateContextClass = MLUpdateContextClass{class: objc.GetClass("MLUpdateContext")}
	})
	return _MLUpdateContextClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLUpdateContextClass returns the class object for MLUpdateContext.
func GetMLUpdateContextClass() MLUpdateContextClass {
	return getMLUpdateContextClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLUpdateContextClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLUpdateContextClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLUpdateContext extends [publicapi.MLUpdateContext] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLUpdateContext{MLUpdateContext: x}
//
// # Methods
//
//   - [MLUpdateContext.Error]
//   - [MLUpdateContext.SetError]
//   - [MLUpdateContext.SetEvent]
//   - [MLUpdateContext.SetMetrics]
//   - [MLUpdateContext.SetModel]
//   - [MLUpdateContext.SetParameters]
//   - [MLUpdateContext.SetTask]
type MLUpdateContext struct {
	publicapi.MLUpdateContext
}

var _ publicapi.IMLUpdateContext = MLUpdateContext{}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLUpdateContextClass MLUpdateContextClass) UpdateContextForEventMetricsParametersError(event int64, metrics objectivec.IObject, parameters objectivec.IObject, error_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLUpdateContextClass.class), objc.Sel("updateContextForEvent:metrics:parameters:error:"), event, metrics, parameters, error_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLUpdateContextClass MLUpdateContextClass) UpdateContextWithTaskModelEventMetricsParameters(task objectivec.IObject, model objectivec.IObject, event int64, metrics objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLUpdateContextClass.class), objc.Sel("updateContextWithTask:model:event:metrics:parameters:"), task, model, event, metrics, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateContext) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateContext) SetError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setError:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateContext) SetEvent(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setEvent:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateContext) SetMetrics(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMetrics:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateContext) SetModel(value publicapi.IMLModel) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModel:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateContext) SetParameters(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setParameters:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateContext) SetTask(value publicapi.IMLUpdateTask) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTask:"), value)
}
