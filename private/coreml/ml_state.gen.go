// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLState] class.
var (
	_MLStateClass     MLStateClass
	_MLStateClassOnce sync.Once
)

func getMLStateClass() MLStateClass {
	_MLStateClassOnce.Do(func() {
		_MLStateClass = MLStateClass{class: objc.GetClass("MLState")}
	})
	return _MLStateClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLStateClass returns the class object for MLState.
func GetMLStateClass() MLStateClass {
	return getMLStateClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLStateClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLStateClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLState extends [publicapi.MLState] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLState{MLState: x}
//
// # Methods
//
//   - [MLState.GetMultiArrayWithHandler]
//   - [MLState.InternalGetMultiArrayWithHandler]
//   - [MLState.InitWithBackings]
//   - [MLState.Backings]
//   - [MLState.FeatureProviderRepresentation]
//   - [MLState.GetMultiArrayWithHandlerSync]
//   - [MLState.InternalGetMultiArrayWithHandlerSync]
type MLState struct {
	publicapi.MLState
}

var _ publicapi.IMLState = MLState{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLState) GetMultiArrayWithHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("getMultiArrayWithHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLState) InternalGetMultiArrayWithHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("internalGetMultiArrayWithHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLState) InitWithBackings(backings objectivec.IObject) publicapi.MLState {
	rv := objc.SendIfResponds[publicapi.MLState](m.ID, objc.Sel("initWithBackings:"), backings)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLStateClass MLStateClass) EmptyState() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLStateClass.class), objc.Sel("emptyState"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLState) Backings() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("backings"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLState) FeatureProviderRepresentation() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("featureProviderRepresentation"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMultiArrayWithHandlerSync is a synchronous wrapper around [MLState.GetMultiArrayWithHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLState) GetMultiArrayWithHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m.GetMultiArrayWithHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InternalGetMultiArrayWithHandlerSync is a synchronous wrapper around [MLState.InternalGetMultiArrayWithHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLState) InternalGetMultiArrayWithHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m.InternalGetMultiArrayWithHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
