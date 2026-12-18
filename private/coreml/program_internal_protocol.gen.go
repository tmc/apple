// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProgramInternal protocol.
type MLProgramInternal interface {
	objectivec.IObject

	// EvaluateFunctionArgumentsError protocol.
	EvaluateFunctionArgumentsError(function objectivec.IObject, arguments objectivec.IObject) (objectivec.IObject, error)

	// NewContextAndReturnError protocol.
	NewContextAndReturnError() (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProgramInternalObject wraps an existing Objective-C object that conforms to the MLProgramInternal protocol.
type MLProgramInternalObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLProgramInternalObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProgramInternalObjectFromID constructs a [MLProgramInternalObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLProgramInternalObjectFromID(id objc.ID) MLProgramInternalObject {
	return MLProgramInternalObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLProgramInternalObject) EvaluateFunctionArgumentsError(function objectivec.IObject, arguments objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("evaluateFunction:arguments:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "evaluateFunction:arguments:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("evaluateFunction:arguments:error:"), function, arguments)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLProgramInternalObject) NewContextAndReturnError() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newContextAndReturnError:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newContextAndReturnError:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newContextAndReturnError:"))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
