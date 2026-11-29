// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFeatureProvider protocol.
type MLFeatureProvider interface {
	objectivec.IObject

	// FeatureNames protocol.
	FeatureNames() objectivec.IObject

	// FeatureValueForName protocol.
	FeatureValueForName(name objectivec.IObject) objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFeatureProviderObject wraps an existing Objective-C object that conforms to the MLFeatureProvider protocol.
type MLFeatureProviderObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLFeatureProviderObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFeatureProviderObjectFromID constructs a [MLFeatureProviderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLFeatureProviderObjectFromID(id objc.ID) MLFeatureProviderObject {
	return MLFeatureProviderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLFeatureProviderObject) FeatureNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("featureNames"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLFeatureProviderObject) FeatureValueForName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("featureValueForName:"), name)
	return objectivec.Object{ID: rv}
}
