// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLUpdateProgressHandlers extends [publicapi.MLUpdateProgressHandlers] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLUpdateProgressHandlers{MLUpdateProgressHandlers: x}
//
// # Methods
//
//   - [MLUpdateProgressHandlers._dispatchUpdateProgressHandlerForEventMetricsParametersErrorOnQueue]
//   - [MLUpdateProgressHandlers.DispatchUpdateProgressHandlerForEventMetricsParametersErrorOnQueue]
//   - [MLUpdateProgressHandlers.CanDispatchUpdateProgressHandlerForEventMetricsParametersErrorOnQueue]
//   - [MLUpdateProgressHandlers.DispatchEpochEndProgressHandlerWithMetricsParametersOnQueue]
//   - [MLUpdateProgressHandlers.DispatchMiniBatchEndProgressHandlerWithMetricsParametersOnQueue]
//   - [MLUpdateProgressHandlers.DispatchTrainingBeginProgressHandlerWithMetricsParametersOnQueue]
//   - [MLUpdateProgressHandlers.DispatchTrainingCompletionHandlerWithErrorOnQueue]
//   - [MLUpdateProgressHandlers.DispatchTrainingCompletionHandlerWithMetricsParametersOnQueue]
//   - [MLUpdateProgressHandlers.SetCompletionHandler]
//   - [MLUpdateProgressHandlers.SetProgressHandler]
//   - [MLUpdateProgressHandlers.InterestedEvents]
//   - [MLUpdateProgressHandlers.SetInterestedEvents]
//   - [MLUpdateProgressHandlers.Set]
//   - [MLUpdateProgressHandlers.SetProgressHandlerSync]
type MLUpdateProgressHandlers struct {
	publicapi.MLUpdateProgressHandlers
}

var _ publicapi.IMLUpdateProgressHandlers = MLUpdateProgressHandlers{}

func (m MLUpdateProgressHandlers) _dispatchUpdateProgressHandlerForEventMetricsParametersErrorOnQueue(event int64, metrics objectivec.IObject, parameters objectivec.IObject, error_ objectivec.IObject, queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_dispatchUpdateProgressHandlerForEvent:metrics:parameters:error:onQueue:"), event, metrics, parameters, error_, queue)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DispatchUpdateProgressHandlerForEventMetricsParametersErrorOnQueue is an exported wrapper for the private method _dispatchUpdateProgressHandlerForEventMetricsParametersErrorOnQueue.
func (m MLUpdateProgressHandlers) DispatchUpdateProgressHandlerForEventMetricsParametersErrorOnQueue(event int64, metrics objectivec.IObject, parameters objectivec.IObject, error_ objectivec.IObject, queue objectivec.IObject) error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_dispatchUpdateProgressHandlerForEvent:metrics:parameters:error:onQueue:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dispatchUpdateProgressHandlerForEvent:metrics:parameters:error:onQueue:"}
		return err
	}
	m._dispatchUpdateProgressHandlerForEventMetricsParametersErrorOnQueue(event, metrics, parameters, error_, queue)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDispatchUpdateProgressHandlerForEventMetricsParametersErrorOnQueue reports whether the receiver responds to the private selector _dispatchUpdateProgressHandlerForEvent:metrics:parameters:error:onQueue:.
func (m MLUpdateProgressHandlers) CanDispatchUpdateProgressHandlerForEventMetricsParametersErrorOnQueue() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_dispatchUpdateProgressHandlerForEvent:metrics:parameters:error:onQueue:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateProgressHandlers) DispatchEpochEndProgressHandlerWithMetricsParametersOnQueue(metrics objectivec.IObject, parameters objectivec.IObject, queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("dispatchEpochEndProgressHandlerWithMetrics:parameters:onQueue:"), metrics, parameters, queue)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateProgressHandlers) DispatchMiniBatchEndProgressHandlerWithMetricsParametersOnQueue(metrics objectivec.IObject, parameters objectivec.IObject, queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("dispatchMiniBatchEndProgressHandlerWithMetrics:parameters:onQueue:"), metrics, parameters, queue)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateProgressHandlers) DispatchTrainingBeginProgressHandlerWithMetricsParametersOnQueue(metrics objectivec.IObject, parameters objectivec.IObject, queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("dispatchTrainingBeginProgressHandlerWithMetrics:parameters:onQueue:"), metrics, parameters, queue)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateProgressHandlers) DispatchTrainingCompletionHandlerWithErrorOnQueue(error_ objectivec.IObject, queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("dispatchTrainingCompletionHandlerWithError:onQueue:"), error_, queue)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateProgressHandlers) DispatchTrainingCompletionHandlerWithMetricsParametersOnQueue(metrics objectivec.IObject, parameters objectivec.IObject, queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("dispatchTrainingCompletionHandlerWithMetrics:parameters:onQueue:"), metrics, parameters, queue)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateProgressHandlers) SetCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateProgressHandlers) SetProgressHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setProgressHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateProgressHandlers) InterestedEvents() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("interestedEvents"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLUpdateProgressHandlers) SetInterestedEvents(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setInterestedEvents:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Set is a synchronous wrapper around [MLUpdateProgressHandlers.SetCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLUpdateProgressHandlers) Set(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.SetCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetProgressHandlerSync is a synchronous wrapper around [MLUpdateProgressHandlers.SetProgressHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLUpdateProgressHandlers) SetProgressHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m.SetProgressHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
