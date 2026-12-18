// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCustomLayerFactory protocol.
type MLCustomLayerFactory interface {
	objectivec.IObject

	// CreateCustomLayerWithParametersError protocol.
	CreateCustomLayerWithParametersError(layer objectivec.IObject, parameters objectivec.IObject) (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCustomLayerFactoryObject wraps an existing Objective-C object that conforms to the MLCustomLayerFactory protocol.
type MLCustomLayerFactoryObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLCustomLayerFactoryObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCustomLayerFactoryObjectFromID constructs a [MLCustomLayerFactoryObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLCustomLayerFactoryObjectFromID(id objc.ID) MLCustomLayerFactoryObject {
	return MLCustomLayerFactoryObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLCustomLayerFactoryObject) CreateCustomLayerWithParametersError(layer objectivec.IObject, parameters objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("createCustomLayer:withParameters:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "createCustomLayer:withParameters:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("createCustomLayer:withParameters:error:"), layer, parameters)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
