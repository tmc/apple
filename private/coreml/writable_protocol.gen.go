// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLWritable protocol.
type MLWritable interface {
	objectivec.IObject

	// WriteToURLError protocol.
	WriteToURLError(url foundation.NSURL) (bool, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLWritableObject wraps an existing Objective-C object that conforms to the MLWritable protocol.
type MLWritableObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLWritableObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLWritableObjectFromID constructs a [MLWritableObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLWritableObjectFromID(id objc.ID) MLWritableObject {
	return MLWritableObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLWritableObject) WriteToURLError(url foundation.NSURL) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("writeToURL:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "writeToURL:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("writeToURL:error:"), url)
	if err != nil {
		return false, err
	}
	return rv, nil
}
