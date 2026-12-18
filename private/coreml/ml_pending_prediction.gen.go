// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLPendingPrediction] class.
var (
	_MLPendingPredictionClass     MLPendingPredictionClass
	_MLPendingPredictionClassOnce sync.Once
)

func getMLPendingPredictionClass() MLPendingPredictionClass {
	_MLPendingPredictionClassOnce.Do(func() {
		_MLPendingPredictionClass = MLPendingPredictionClass{class: objc.GetClass("MLPendingPrediction")}
	})
	return _MLPendingPredictionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPendingPredictionClass returns the class object for MLPendingPrediction.
func GetMLPendingPredictionClass() MLPendingPredictionClass {
	return getMLPendingPredictionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPendingPredictionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPendingPredictionClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLPendingPredictionClass) Alloc() MLPendingPrediction {
	rv := objc.SendIfResponds[MLPendingPrediction](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLPendingPrediction.PredictionRequest]
//   - [MLPendingPrediction.InitWithPredictionRequestCompletionHandler]
type MLPendingPrediction struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPendingPredictionFromID constructs a [MLPendingPrediction] from an objc.ID.
func MLPendingPredictionFromID(id objc.ID) MLPendingPrediction {
	return MLPendingPrediction{objectivec.Object{ID: id}}
}

// Ensure MLPendingPrediction implements IMLPendingPrediction.
var _ IMLPendingPrediction = MLPendingPrediction{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLPendingPrediction] class.
//
// # Methods
//
//   - [IMLPendingPrediction.PredictionRequest]
//   - [IMLPendingPrediction.InitWithPredictionRequestCompletionHandler]
type IMLPendingPrediction interface {
	objectivec.IObject

	// Topic: Methods

	PredictionRequest() unsafe.Pointer
	InitWithPredictionRequestCompletionHandler(request objectivec.IObject, handler ErrorHandler) MLPendingPrediction
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLPendingPrediction) Init() MLPendingPrediction {
	rv := objc.SendIfResponds[MLPendingPrediction](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLPendingPrediction) Autorelease() MLPendingPrediction {
	rv := objc.SendIfResponds[MLPendingPrediction](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLPendingPrediction creates a new MLPendingPrediction instance.
func NewMLPendingPrediction() MLPendingPrediction {
	class := getMLPendingPredictionClass()
	rv := objc.SendIfResponds[MLPendingPrediction](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPendingPrediction) InitWithPredictionRequestCompletionHandler(request objectivec.IObject, handler ErrorHandler) MLPendingPrediction {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[MLPendingPrediction](m.ID, objc.Sel("initWithPredictionRequest:completionHandler:"), request, _block1)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPendingPrediction) PredictionRequest() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("predictionRequest"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithPredictionRequest is a synchronous wrapper around [MLPendingPrediction.InitWithPredictionRequestCompletionHandler].
//
// Deprecated: Use [MLPendingPrediction.InitWithPredictionRequestCompletionHandler] to keep the initialized object.
// This wrapper discards it and may wait until the context is canceled.
func (m MLPendingPrediction) InitWithPredictionRequest(ctx context.Context, request objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.InitWithPredictionRequestCompletionHandler(request, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
