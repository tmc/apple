// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPipeline protocol.
type MLPipelineProtocol interface {
	objectivec.IObject

	// ModelNames protocol.
	ModelNames() objectivec.IObject

	// Models protocol.
	Models() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPipelineProtocolObject wraps an existing Objective-C object that conforms to the MLPipelineProtocol protocol.
type MLPipelineProtocolObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLPipelineProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPipelineProtocolObjectFromID constructs a [MLPipelineProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLPipelineProtocolObjectFromID(id objc.ID) MLPipelineProtocolObject {
	return MLPipelineProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLPipelineProtocolObject) ModelNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("modelNames"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLPipelineProtocolObject) Models() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("models"))
	return objectivec.Object{ID: rv}
}
