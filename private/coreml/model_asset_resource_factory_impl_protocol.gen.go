// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelAssetResourceFactoryImpl protocol.
type MLModelAssetResourceFactoryImpl interface {
	objectivec.IObject

	// CompiledModelURL protocol.
	CompiledModelURL() objectivec.IObject

	// ModelAssetDescriptionWithError protocol.
	ModelAssetDescriptionWithError() (objectivec.IObject, error)

	// ModelStructureWithError protocol.
	ModelStructureWithError() (objectivec.IObject, error)

	// ModelWithConfigurationError protocol.
	ModelWithConfigurationError(configuration objectivec.IObject) (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelAssetResourceFactoryImplObject wraps an existing Objective-C object that conforms to the MLModelAssetResourceFactoryImpl protocol.
type MLModelAssetResourceFactoryImplObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelAssetResourceFactoryImplObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelAssetResourceFactoryImplObjectFromID constructs a [MLModelAssetResourceFactoryImplObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLModelAssetResourceFactoryImplObjectFromID(id objc.ID) MLModelAssetResourceFactoryImplObject {
	return MLModelAssetResourceFactoryImplObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelAssetResourceFactoryImplObject) CompiledModelURL() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("compiledModelURL"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelAssetResourceFactoryImplObject) ModelAssetDescriptionWithError() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("modelAssetDescriptionWithError:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "modelAssetDescriptionWithError:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("modelAssetDescriptionWithError:"))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelAssetResourceFactoryImplObject) ModelStructureWithError() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("modelStructureWithError:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "modelStructureWithError:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("modelStructureWithError:"))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelAssetResourceFactoryImplObject) ModelWithConfigurationError(configuration objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("modelWithConfiguration:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "modelWithConfiguration:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("modelWithConfiguration:error:"), configuration)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
