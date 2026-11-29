// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// CUTCoreAnalyticsMetric protocol.
type CUTCoreAnalyticsMetric interface {
	objectivec.IObject

	// DictionaryRepresentation protocol.
	DictionaryRepresentation() objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CUTCoreAnalyticsMetricObject wraps an existing Objective-C object that conforms to the CUTCoreAnalyticsMetric protocol.
type CUTCoreAnalyticsMetricObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CUTCoreAnalyticsMetricObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CUTCoreAnalyticsMetricObjectFromID constructs a [CUTCoreAnalyticsMetricObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func CUTCoreAnalyticsMetricObjectFromID(id objc.ID) CUTCoreAnalyticsMetricObject {
	return CUTCoreAnalyticsMetricObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CUTCoreAnalyticsMetricObject) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
