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

// The class instance for the [MLUpdateTask] class.
var (
	_MLUpdateTaskClass     MLUpdateTaskClass
	_MLUpdateTaskClassOnce sync.Once
)

func getMLUpdateTaskClass() MLUpdateTaskClass {
	_MLUpdateTaskClassOnce.Do(func() {
		_MLUpdateTaskClass = MLUpdateTaskClass{class: objc.GetClass("MLUpdateTask")}
	})
	return _MLUpdateTaskClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLUpdateTaskClass returns the class object for MLUpdateTask.
func GetMLUpdateTaskClass() MLUpdateTaskClass {
	return getMLUpdateTaskClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLUpdateTaskClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLUpdateTaskClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLUpdateTask extends [publicapi.MLUpdateTask] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLUpdateTask{MLUpdateTask: x}
//
// # Methods
//
//   - [MLUpdateTask._completionHandlerBlock]
//   - [MLUpdateTask.CompletionHandlerBlock]
//   - [MLUpdateTask.CanCompletionHandlerBlock]
//   - [MLUpdateTask._invokeProgressHandlerForContext]
//   - [MLUpdateTask.InvokeProgressHandlerForContext]
//   - [MLUpdateTask.CanInvokeProgressHandlerForContext]
//   - [MLUpdateTask._progressHandlerBlock]
//   - [MLUpdateTask.ProgressHandlerBlock]
//   - [MLUpdateTask.CanProgressHandlerBlock]
//   - [MLUpdateTask.OnCancellation]
//   - [MLUpdateTask.OnCompletionWithTaskContext]
//   - [MLUpdateTask.OnFailureWithTaskContext]
//   - [MLUpdateTask.OnResumptionWithTaskContext]
//   - [MLUpdateTask.OnSuspensionWithTaskContext]
//   - [MLUpdateTask.InitWithModelAtURLTrainingDataConfigurationProgressHandlersError]
//   - [MLUpdateTask.Hash]
//   - [MLUpdateTask.ProgressHandlers]
//   - [MLUpdateTask.Superclass]
//   - [MLUpdateTask.TrainingData]
//   - [MLUpdateTask.UpdatableModel]
//   - [MLUpdateTask.UpdatableModelURL]
//   - [MLUpdateTask.UpdateHasStarted]
//   - [MLUpdateTask.SetUpdateHasStarted]
//   - [MLUpdateTask.UpdateQueue]
type MLUpdateTask struct {
	publicapi.MLUpdateTask
}

var _ publicapi.IMLUpdateTask = MLUpdateTask{}

func (m MLUpdateTask) _completionHandlerBlock() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_completionHandlerBlock"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CompletionHandlerBlock is an exported wrapper for the private method _completionHandlerBlock.
func (m MLUpdateTask) CompletionHandlerBlock() error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_completionHandlerBlock")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_completionHandlerBlock"}
		return err
	}
	m._completionHandlerBlock()
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCompletionHandlerBlock reports whether the receiver responds to the private selector _completionHandlerBlock.
func (m MLUpdateTask) CanCompletionHandlerBlock() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_completionHandlerBlock"))
}
func (m MLUpdateTask) _invokeProgressHandlerForContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_invokeProgressHandlerForContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InvokeProgressHandlerForContext is an exported wrapper for the private method _invokeProgressHandlerForContext.
func (m MLUpdateTask) InvokeProgressHandlerForContext(context objectivec.IObject) error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_invokeProgressHandlerForContext:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_invokeProgressHandlerForContext:"}
		return err
	}
	m._invokeProgressHandlerForContext(context)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInvokeProgressHandlerForContext reports whether the receiver responds to the private selector _invokeProgressHandlerForContext:.
func (m MLUpdateTask) CanInvokeProgressHandlerForContext() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_invokeProgressHandlerForContext:"))
}
func (m MLUpdateTask) _progressHandlerBlock() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_progressHandlerBlock"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ProgressHandlerBlock is an exported wrapper for the private method _progressHandlerBlock.
func (m MLUpdateTask) ProgressHandlerBlock() error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_progressHandlerBlock")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_progressHandlerBlock"}
		return err
	}
	m._progressHandlerBlock()
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanProgressHandlerBlock reports whether the receiver responds to the private selector _progressHandlerBlock.
func (m MLUpdateTask) CanProgressHandlerBlock() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_progressHandlerBlock"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) OnCancellation() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("onCancellation"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) OnCompletionWithTaskContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("onCompletionWithTaskContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) OnFailureWithTaskContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("onFailureWithTaskContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) OnResumptionWithTaskContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("onResumptionWithTaskContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) OnSuspensionWithTaskContext(context objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("onSuspensionWithTaskContext:"), context)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) InitWithModelAtURLTrainingDataConfigurationProgressHandlersError(url foundation.NSURL, data objectivec.IObject, configuration objectivec.IObject, handlers objectivec.IObject) (publicapi.MLUpdateTask, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithModelAtURL:trainingData:configuration:progressHandlers:error:"), url, data, configuration, handlers, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.MLUpdateTask{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.MLUpdateTaskFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLUpdateTaskClass MLUpdateTaskClass) UpdateModelAtURLTrainingDataConfigurationWriteToURLError(url foundation.NSURL, data objectivec.IObject, configuration objectivec.IObject, url2 foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLUpdateTaskClass.class), objc.Sel("updateModelAtURL:trainingData:configuration:writeToURL:error:"), url, data, configuration, url2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("updateModelAtURL:trainingData:configuration:writeToURL:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLUpdateTaskClass MLUpdateTaskClass) UpdateTaskForModelAtURLTrainingDataConfigurationProgressHandlersError(url foundation.NSURL, data objectivec.IObject, configuration objectivec.IObject, handlers objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLUpdateTaskClass.class), objc.Sel("updateTaskForModelAtURL:trainingData:configuration:progressHandlers:error:"), url, data, configuration, handlers, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLUpdateTaskClass MLUpdateTaskClass) UpdateTaskForModelAtURLTrainingDataProgressHandlersError(url foundation.NSURL, data objectivec.IObject, handlers objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLUpdateTaskClass.class), objc.Sel("updateTaskForModelAtURL:trainingData:progressHandlers:error:"), url, data, handlers, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) ProgressHandlers() publicapi.IMLUpdateProgressHandlers {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("progressHandlers"))
	return publicapi.MLUpdateProgressHandlersFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) TrainingData() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("trainingData"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) UpdatableModel() publicapi.IMLModel {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("updatableModel"))
	return publicapi.MLModelFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) UpdatableModelURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("updatableModelURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) UpdateHasStarted() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("updateHasStarted"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) SetUpdateHasStarted(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setUpdateHasStarted:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateTask) UpdateQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("updateQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
