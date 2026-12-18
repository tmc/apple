// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelSpecificationLoader protocol.
type MLModelSpecificationLoader interface {
	objectivec.IObject

	// LoadModelFromSpecificationConfigurationError protocol.
	LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelSpecificationLoaderObject wraps an existing Objective-C object that conforms to the MLModelSpecificationLoader protocol.
type MLModelSpecificationLoaderObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelSpecificationLoaderObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelSpecificationLoaderObjectFromID constructs a [MLModelSpecificationLoaderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLModelSpecificationLoaderObjectFromID(id objc.ID) MLModelSpecificationLoaderObject {
	return MLModelSpecificationLoaderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelSpecificationLoaderObject) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("loadModelFromSpecification:configuration:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "loadModelFromSpecification:configuration:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
