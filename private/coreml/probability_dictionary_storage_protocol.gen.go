// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProbabilityDictionaryStorage protocol.
type MLProbabilityDictionaryStorage interface {
	objectivec.IObject

	// Count protocol.
	Count() uint64

	// MaxElementIndex protocol.
	MaxElementIndex() uint64

	// ProbabilityAtIndex protocol.
	ProbabilityAtIndex(index uint64) objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProbabilityDictionaryStorageObject wraps an existing Objective-C object that conforms to the MLProbabilityDictionaryStorage protocol.
type MLProbabilityDictionaryStorageObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLProbabilityDictionaryStorageObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProbabilityDictionaryStorageObjectFromID constructs a [MLProbabilityDictionaryStorageObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLProbabilityDictionaryStorageObjectFromID(id objc.ID) MLProbabilityDictionaryStorageObject {
	return MLProbabilityDictionaryStorageObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLProbabilityDictionaryStorageObject) Count() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("count"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLProbabilityDictionaryStorageObject) MaxElementIndex() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxElementIndex"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLProbabilityDictionaryStorageObject) ProbabilityAtIndex(index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("probabilityAtIndex:"), index)
	return objectivec.Object{ID: rv}
}
