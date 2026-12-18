// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNearestNeighborsIndex protocol.
type MLNearestNeighborsIndex interface {
	objectivec.IObject

	// DataPointCount protocol.
	DataPointCount() uint64

	// UpdateWithDataError protocol.
	UpdateWithDataError(data unsafe.Pointer) (bool, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNearestNeighborsIndexObject wraps an existing Objective-C object that conforms to the MLNearestNeighborsIndex protocol.
type MLNearestNeighborsIndexObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLNearestNeighborsIndexObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNearestNeighborsIndexObjectFromID constructs a [MLNearestNeighborsIndexObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLNearestNeighborsIndexObjectFromID(id objc.ID) MLNearestNeighborsIndexObject {
	return MLNearestNeighborsIndexObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLNearestNeighborsIndexObject) DataPointCount() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("dataPointCount"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLNearestNeighborsIndexObject) UpdateWithDataError(data unsafe.Pointer) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("updateWithData:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "updateWithData:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("updateWithData:error:"), data)
	if err != nil {
		return false, err
	}
	return rv, nil
}
