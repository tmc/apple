// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAsyncClassifier protocol.
type MLAsyncClassifier interface {
	objectivec.IObject

	// ClassifyOptionsCompletionHandler protocol.
	ClassifyOptionsCompletionHandler(classify objectivec.IObject, options objectivec.IObject, handler MLClassifierResultErrorHandler)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAsyncClassifierObject wraps an existing Objective-C object that conforms to the MLAsyncClassifier protocol.
type MLAsyncClassifierObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLAsyncClassifierObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAsyncClassifierObjectFromID constructs a [MLAsyncClassifierObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLAsyncClassifierObjectFromID(id objc.ID) MLAsyncClassifierObject {
	return MLAsyncClassifierObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLAsyncClassifierObject) ClassifyOptionsCompletionHandler(classify objectivec.IObject, options objectivec.IObject, handler MLClassifierResultErrorHandler) {
	_block2, _cleanup2 := NewMLClassifierResultErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("classify:options:completionHandler:"), classify, options, _block2)
}
