// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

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
