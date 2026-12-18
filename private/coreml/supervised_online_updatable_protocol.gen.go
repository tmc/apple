// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSupervisedOnlineUpdatable protocol.
type MLSupervisedOnlineUpdatable interface {
	objectivec.IObject

	// UpdateModelFromFeaturesToTargetOptionsError protocol.
	UpdateModelFromFeaturesToTargetOptionsError(features objectivec.IObject, target objectivec.IObject, options objectivec.IObject) (bool, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSupervisedOnlineUpdatableObject wraps an existing Objective-C object that conforms to the MLSupervisedOnlineUpdatable protocol.
type MLSupervisedOnlineUpdatableObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLSupervisedOnlineUpdatableObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSupervisedOnlineUpdatableObjectFromID constructs a [MLSupervisedOnlineUpdatableObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLSupervisedOnlineUpdatableObjectFromID(id objc.ID) MLSupervisedOnlineUpdatableObject {
	return MLSupervisedOnlineUpdatableObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLSupervisedOnlineUpdatableObject) UpdateModelFromFeaturesToTargetOptionsError(features objectivec.IObject, target objectivec.IObject, options objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("updateModelFromFeatures:toTarget:options:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "updateModelFromFeatures:toTarget:options:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("updateModelFromFeatures:toTarget:options:error:"), features, target, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
