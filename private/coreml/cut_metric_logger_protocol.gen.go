// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// CUTMetricLogger protocol.
type CUTMetricLogger interface {
	objectivec.IObject

	// LogMetric protocol.
	LogMetric(metric objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CUTMetricLoggerObject wraps an existing Objective-C object that conforms to the CUTMetricLogger protocol.
type CUTMetricLoggerObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CUTMetricLoggerObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CUTMetricLoggerObjectFromID constructs a [CUTMetricLoggerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func CUTMetricLoggerObjectFromID(id objc.ID) CUTMetricLoggerObject {
	return CUTMetricLoggerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o CUTMetricLoggerObject) LogMetric(metric objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("logMetric:"), metric)
}
