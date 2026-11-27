// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5PortBinder protocol.
type MLE5PortBinder interface {
	objectivec.IObject

	// PixelBufferPool protocol.
	PixelBufferPool() objectivec.IObject

	// Reset protocol.
	Reset()

	// SetPixelBufferPool protocol.
	SetPixelBufferPool(pool objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5PortBinderObject wraps an existing Objective-C object that conforms to the MLE5PortBinder protocol.
type MLE5PortBinderObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLE5PortBinderObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5PortBinderObjectFromID constructs a [MLE5PortBinderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLE5PortBinderObjectFromID(id objc.ID) MLE5PortBinderObject {
	return MLE5PortBinderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLE5PortBinderObject) PixelBufferPool() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("pixelBufferPool"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLE5PortBinderObject) Reset() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("reset"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLE5PortBinderObject) SetPixelBufferPool(pool objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setPixelBufferPool:"), pool)
}
