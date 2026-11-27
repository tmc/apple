// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLObjectBoundingBoxOutputDescription] class.
var (
	_MLObjectBoundingBoxOutputDescriptionClass     MLObjectBoundingBoxOutputDescriptionClass
	_MLObjectBoundingBoxOutputDescriptionClassOnce sync.Once
)

func getMLObjectBoundingBoxOutputDescriptionClass() MLObjectBoundingBoxOutputDescriptionClass {
	_MLObjectBoundingBoxOutputDescriptionClassOnce.Do(func() {
		_MLObjectBoundingBoxOutputDescriptionClass = MLObjectBoundingBoxOutputDescriptionClass{class: objc.GetClass("MLObjectBoundingBoxOutputDescription")}
	})
	return _MLObjectBoundingBoxOutputDescriptionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLObjectBoundingBoxOutputDescriptionClass returns the class object for MLObjectBoundingBoxOutputDescription.
func GetMLObjectBoundingBoxOutputDescriptionClass() MLObjectBoundingBoxOutputDescriptionClass {
	return getMLObjectBoundingBoxOutputDescriptionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLObjectBoundingBoxOutputDescriptionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLObjectBoundingBoxOutputDescriptionClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLObjectBoundingBoxOutputDescriptionClass) Alloc() MLObjectBoundingBoxOutputDescription {
	rv := objc.SendIfResponds[MLObjectBoundingBoxOutputDescription](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLObjectBoundingBoxOutputDescription.ConfidenceFeatureName]
//   - [MLObjectBoundingBoxOutputDescription.SetConfidenceFeatureName]
//   - [MLObjectBoundingBoxOutputDescription.CoordinatesFeatureName]
//   - [MLObjectBoundingBoxOutputDescription.SetCoordinatesFeatureName]
//   - [MLObjectBoundingBoxOutputDescription.Format]
//   - [MLObjectBoundingBoxOutputDescription.SetFormat]
//   - [MLObjectBoundingBoxOutputDescription.LabelNames]
//   - [MLObjectBoundingBoxOutputDescription.SetLabelNames]
type MLObjectBoundingBoxOutputDescription struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLObjectBoundingBoxOutputDescriptionFromID constructs a [MLObjectBoundingBoxOutputDescription] from an objc.ID.
func MLObjectBoundingBoxOutputDescriptionFromID(id objc.ID) MLObjectBoundingBoxOutputDescription {
	return MLObjectBoundingBoxOutputDescription{objectivec.Object{ID: id}}
}

// Ensure MLObjectBoundingBoxOutputDescription implements IMLObjectBoundingBoxOutputDescription.
var _ IMLObjectBoundingBoxOutputDescription = MLObjectBoundingBoxOutputDescription{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLObjectBoundingBoxOutputDescription] class.
//
// # Methods
//
//   - [IMLObjectBoundingBoxOutputDescription.ConfidenceFeatureName]
//   - [IMLObjectBoundingBoxOutputDescription.SetConfidenceFeatureName]
//   - [IMLObjectBoundingBoxOutputDescription.CoordinatesFeatureName]
//   - [IMLObjectBoundingBoxOutputDescription.SetCoordinatesFeatureName]
//   - [IMLObjectBoundingBoxOutputDescription.Format]
//   - [IMLObjectBoundingBoxOutputDescription.SetFormat]
//   - [IMLObjectBoundingBoxOutputDescription.LabelNames]
//   - [IMLObjectBoundingBoxOutputDescription.SetLabelNames]
type IMLObjectBoundingBoxOutputDescription interface {
	objectivec.IObject

	// Topic: Methods

	ConfidenceFeatureName() string
	SetConfidenceFeatureName(value string)
	CoordinatesFeatureName() string
	SetCoordinatesFeatureName(value string)
	Format() int32
	SetFormat(value int32)
	LabelNames() foundation.INSArray
	SetLabelNames(value foundation.INSArray)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLObjectBoundingBoxOutputDescription) Init() MLObjectBoundingBoxOutputDescription {
	rv := objc.SendIfResponds[MLObjectBoundingBoxOutputDescription](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLObjectBoundingBoxOutputDescription) Autorelease() MLObjectBoundingBoxOutputDescription {
	rv := objc.SendIfResponds[MLObjectBoundingBoxOutputDescription](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLObjectBoundingBoxOutputDescription creates a new MLObjectBoundingBoxOutputDescription instance.
func NewMLObjectBoundingBoxOutputDescription() MLObjectBoundingBoxOutputDescription {
	class := getMLObjectBoundingBoxOutputDescriptionClass()
	rv := objc.SendIfResponds[MLObjectBoundingBoxOutputDescription](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLObjectBoundingBoxOutputDescription) ConfidenceFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("confidenceFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLObjectBoundingBoxOutputDescription) SetConfidenceFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setConfidenceFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLObjectBoundingBoxOutputDescription) CoordinatesFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("coordinatesFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLObjectBoundingBoxOutputDescription) SetCoordinatesFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCoordinatesFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLObjectBoundingBoxOutputDescription) Format() int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("format"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLObjectBoundingBoxOutputDescription) SetFormat(value int32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFormat:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLObjectBoundingBoxOutputDescription) LabelNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("labelNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLObjectBoundingBoxOutputDescription) SetLabelNames(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLabelNames:"), value)
}
