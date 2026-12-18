// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// MTLFXEffectTracingDelegate protocol.
type MTLFXEffectTracingDelegate interface {
	objectivec.IObject

	// ScalerDidCreateBlitCommandEncoderForEncode protocol.
	ScalerDidCreateBlitCommandEncoderForEncode(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64)

	// ScalerDidCreateComputeCommandEncoderForEncode protocol.
	ScalerDidCreateComputeCommandEncoderForEncode(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64)

	// ScalerDidCreateRenderCommandEncoderForEncode protocol.
	ScalerDidCreateRenderCommandEncoderForEncode(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64)
}

// MTLFXEffectTracingDelegateObject wraps an existing Objective-C object that conforms to the MTLFXEffectTracingDelegate protocol.
type MTLFXEffectTracingDelegateObject struct {
	objectivec.Object
}

func (o MTLFXEffectTracingDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLFXEffectTracingDelegateObjectFromID constructs a [MTLFXEffectTracingDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLFXEffectTracingDelegateObjectFromID(id objc.ID) MTLFXEffectTracingDelegateObject {
	return MTLFXEffectTracingDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLFXEffectTracingDelegateObject) ScalerDidCreateBlitCommandEncoderForEncode(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("scaler:didCreateBlitCommandEncoder:forEncode:"), scaler, encoder, encode)
}
func (o MTLFXEffectTracingDelegateObject) ScalerDidCreateComputeCommandEncoderForEncode(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("scaler:didCreateComputeCommandEncoder:forEncode:"), scaler, encoder, encode)
}
func (o MTLFXEffectTracingDelegateObject) ScalerDidCreateRenderCommandEncoderForEncode(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("scaler:didCreateRenderCommandEncoder:forEncode:"), scaler, encoder, encode)
}

// MTLFXEffectTracingDelegateConfig holds optional typed callbacks for [MTLFXEffectTracingDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
type MTLFXEffectTracingDelegateConfig struct {

	// Other Methods
	ScalerDidCreateBlitCommandEncoderForEncode    func(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64)
	ScalerDidCreateComputeCommandEncoderForEncode func(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64)
	ScalerDidCreateRenderCommandEncoderForEncode  func(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64)
}

// NewMTLFXEffectTracingDelegate creates an Objective-C object implementing the [MTLFXEffectTracingDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [MTLFXEffectTracingDelegateObject] satisfies the [MTLFXEffectTracingDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
func NewMTLFXEffectTracingDelegate(config MTLFXEffectTracingDelegateConfig) MTLFXEffectTracingDelegateObject {
	instance, err := delegateClassMTLFXEffectTracingDelegate.New(&config, []bool{
		config.ScalerDidCreateBlitCommandEncoderForEncode != nil,
		config.ScalerDidCreateComputeCommandEncoderForEncode != nil,
		config.ScalerDidCreateRenderCommandEncoderForEncode != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewMTLFXEffectTracingDelegate: %v", err))
	}
	return MTLFXEffectTracingDelegateObjectFromID(instance)
}

// delegateClassMTLFXEffectTracingDelegate holds the Objective-C classes behind
// [NewMTLFXEffectTracingDelegate]. Its methods are shared by every object and find the
// object's [MTLFXEffectTracingDelegateConfig] with [objc.DelegateConfig].
var delegateClassMTLFXEffectTracingDelegate = objc.NewDelegateClass("MTLFXEffectTracingDelegate",
	objc.DelegateMethod{
		Selector: "scaler:didCreateBlitCommandEncoder:forEncode:",
		Fn: func(self objc.ID, _cmd objc.SEL, scalerID objc.ID, encoderID objc.ID, encode uint64) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLFXEffectTracingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ScalerDidCreateBlitCommandEncoderForEncode == nil {
				return
			}
			fn := _delegateConfig.ScalerDidCreateBlitCommandEncoderForEncode
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLFXEffectTracingDelegate", "scaler:didCreateBlitCommandEncoder:forEncode:")
				}
			}()
			scaler := objectivec.ObjectFromID(scalerID)
			encoder := objectivec.ObjectFromID(encoderID)
			fn(scaler, encoder, encode)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "scaler:didCreateComputeCommandEncoder:forEncode:",
		Fn: func(self objc.ID, _cmd objc.SEL, scalerID objc.ID, encoderID objc.ID, encode uint64) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLFXEffectTracingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ScalerDidCreateComputeCommandEncoderForEncode == nil {
				return
			}
			fn := _delegateConfig.ScalerDidCreateComputeCommandEncoderForEncode
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLFXEffectTracingDelegate", "scaler:didCreateComputeCommandEncoder:forEncode:")
				}
			}()
			scaler := objectivec.ObjectFromID(scalerID)
			encoder := objectivec.ObjectFromID(encoderID)
			fn(scaler, encoder, encode)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "scaler:didCreateRenderCommandEncoder:forEncode:",
		Fn: func(self objc.ID, _cmd objc.SEL, scalerID objc.ID, encoderID objc.ID, encode uint64) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*MTLFXEffectTracingDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ScalerDidCreateRenderCommandEncoderForEncode == nil {
				return
			}
			fn := _delegateConfig.ScalerDidCreateRenderCommandEncoderForEncode
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("MTLFXEffectTracingDelegate", "scaler:didCreateRenderCommandEncoder:forEncode:")
				}
			}()
			scaler := objectivec.ObjectFromID(scalerID)
			encoder := objectivec.ObjectFromID(encoderID)
			fn(scaler, encoder, encode)
			_delegateDone = true
		},
	},
)
