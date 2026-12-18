// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// ETDataProvider protocol.
type ETDataProvider interface {
	objectivec.IObject

	// DataPointAtIndexError protocol.
	DataPointAtIndexError(index uint64) (objectivec.IObject, error)

	// NumberOfDataPoints protocol.
	NumberOfDataPoints() uint64

	// PrepareForEpoch protocol.
	PrepareForEpoch()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ETDataProviderObject wraps an existing Objective-C object that conforms to the ETDataProvider protocol.
type ETDataProviderObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o ETDataProviderObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ETDataProviderObjectFromID constructs a [ETDataProviderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func ETDataProviderObjectFromID(id objc.ID) ETDataProviderObject {
	return ETDataProviderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o ETDataProviderObject) DataPointAtIndexError(index uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("dataPointAtIndex:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "dataPointAtIndex:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("dataPointAtIndex:error:"), index)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (o ETDataProviderObject) NumberOfDataPoints() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("numberOfDataPoints"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o ETDataProviderObject) PrepareForEpoch() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("prepareForEpoch"))
}
