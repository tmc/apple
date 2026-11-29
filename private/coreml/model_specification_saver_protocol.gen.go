// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelSpecificationSaver protocol.
type MLModelSpecificationSaver interface {
	objectivec.IObject

	// SaveModelToSpecification protocol.
	SaveModelToSpecification(specification *objc.ID) unsafe.Pointer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelSpecificationSaverObject wraps an existing Objective-C object that conforms to the MLModelSpecificationSaver protocol.
type MLModelSpecificationSaverObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelSpecificationSaverObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelSpecificationSaverObjectFromID constructs a [MLModelSpecificationSaverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLModelSpecificationSaverObjectFromID(id objc.ID) MLModelSpecificationSaverObject {
	return MLModelSpecificationSaverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLModelSpecificationSaverObject) SaveModelToSpecification(specification *objc.ID) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("saveModelToSpecification:"), unsafe.Pointer(specification))
	return rv
}
