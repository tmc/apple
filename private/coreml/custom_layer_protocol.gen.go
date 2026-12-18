// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCustomLayer protocol.
type MLCustomLayer interface {
	objectivec.IObject

	// EncodeToCommandBufferInputsOutputsError protocol.
	EncodeToCommandBufferInputsOutputsError(buffer objectivec.IObject, inputs objectivec.IObject, outputs objectivec.IObject) (bool, error)

	// EvaluateOnCPUWithInputsOutputsError protocol.
	EvaluateOnCPUWithInputsOutputsError(inputs objectivec.IObject, outputs objectivec.IObject) (bool, error)

	// OutputShapesForInputShapesError protocol.
	OutputShapesForInputShapesError(shapes objectivec.IObject) (objectivec.IObject, error)

	// SetWeightDataError protocol.
	SetWeightDataError(data objectivec.IObject) (bool, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCustomLayerObject wraps an existing Objective-C object that conforms to the MLCustomLayer protocol.
type MLCustomLayerObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLCustomLayerObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCustomLayerObjectFromID constructs a [MLCustomLayerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLCustomLayerObjectFromID(id objc.ID) MLCustomLayerObject {
	return MLCustomLayerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLCustomLayerObject) EncodeToCommandBufferInputsOutputsError(buffer objectivec.IObject, inputs objectivec.IObject, outputs objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("encodeToCommandBuffer:inputs:outputs:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "encodeToCommandBuffer:inputs:outputs:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("encodeToCommandBuffer:inputs:outputs:error:"), buffer, inputs, outputs)
	if err != nil {
		return false, err
	}
	return rv, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLCustomLayerObject) EvaluateOnCPUWithInputsOutputsError(inputs objectivec.IObject, outputs objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("evaluateOnCPUWithInputs:outputs:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "evaluateOnCPUWithInputs:outputs:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("evaluateOnCPUWithInputs:outputs:error:"), inputs, outputs)
	if err != nil {
		return false, err
	}
	return rv, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLCustomLayerObject) OutputShapesForInputShapesError(shapes objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("outputShapesForInputShapes:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "outputShapesForInputShapes:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("outputShapesForInputShapes:error:"), shapes)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLCustomLayerObject) SetWeightDataError(data objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("setWeightData:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "setWeightData:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("setWeightData:error:"), data)
	if err != nil {
		return false, err
	}
	return rv, nil
}
