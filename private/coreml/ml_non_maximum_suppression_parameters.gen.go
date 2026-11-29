// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNonMaximumSuppressionParameters] class.
var (
	_MLNonMaximumSuppressionParametersClass     MLNonMaximumSuppressionParametersClass
	_MLNonMaximumSuppressionParametersClassOnce sync.Once
)

func getMLNonMaximumSuppressionParametersClass() MLNonMaximumSuppressionParametersClass {
	_MLNonMaximumSuppressionParametersClassOnce.Do(func() {
		_MLNonMaximumSuppressionParametersClass = MLNonMaximumSuppressionParametersClass{class: objc.GetClass("MLNonMaximumSuppressionParameters")}
	})
	return _MLNonMaximumSuppressionParametersClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNonMaximumSuppressionParametersClass returns the class object for MLNonMaximumSuppressionParameters.
func GetMLNonMaximumSuppressionParametersClass() MLNonMaximumSuppressionParametersClass {
	return getMLNonMaximumSuppressionParametersClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNonMaximumSuppressionParametersClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNonMaximumSuppressionParametersClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNonMaximumSuppressionParametersClass) Alloc() MLNonMaximumSuppressionParameters {
	rv := objc.SendIfResponds[MLNonMaximumSuppressionParameters](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLNonMaximumSuppressionParameters.ConfidenceInputFeatureName]
//   - [MLNonMaximumSuppressionParameters.SetConfidenceInputFeatureName]
//   - [MLNonMaximumSuppressionParameters.ConfidenceOutputFeatureName]
//   - [MLNonMaximumSuppressionParameters.SetConfidenceOutputFeatureName]
//   - [MLNonMaximumSuppressionParameters.ConfidenceThreshold]
//   - [MLNonMaximumSuppressionParameters.SetConfidenceThreshold]
//   - [MLNonMaximumSuppressionParameters.ConfidenceThresholdInputFeatureName]
//   - [MLNonMaximumSuppressionParameters.SetConfidenceThresholdInputFeatureName]
//   - [MLNonMaximumSuppressionParameters.CoordinatesInputFeatureName]
//   - [MLNonMaximumSuppressionParameters.SetCoordinatesInputFeatureName]
//   - [MLNonMaximumSuppressionParameters.CoordinatesOutputFeatureName]
//   - [MLNonMaximumSuppressionParameters.SetCoordinatesOutputFeatureName]
//   - [MLNonMaximumSuppressionParameters.IouThreshold]
//   - [MLNonMaximumSuppressionParameters.SetIouThreshold]
//   - [MLNonMaximumSuppressionParameters.IouThresholdInputFeatureName]
//   - [MLNonMaximumSuppressionParameters.SetIouThresholdInputFeatureName]
//   - [MLNonMaximumSuppressionParameters.LabelNames]
//   - [MLNonMaximumSuppressionParameters.SetLabelNames]
//   - [MLNonMaximumSuppressionParameters.MaxBoxes]
//   - [MLNonMaximumSuppressionParameters.SetMaxBoxes]
//   - [MLNonMaximumSuppressionParameters.MinBoxes]
//   - [MLNonMaximumSuppressionParameters.SetMinBoxes]
//   - [MLNonMaximumSuppressionParameters.NumClasses]
//   - [MLNonMaximumSuppressionParameters.SetNumClasses]
//   - [MLNonMaximumSuppressionParameters.ObjectBoundingBoxOutputDescription]
//   - [MLNonMaximumSuppressionParameters.PerClass]
//   - [MLNonMaximumSuppressionParameters.SetPerClass]
//   - [MLNonMaximumSuppressionParameters.SuppressionMethod]
//   - [MLNonMaximumSuppressionParameters.SetSuppressionMethod]
type MLNonMaximumSuppressionParameters struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNonMaximumSuppressionParametersFromID constructs a [MLNonMaximumSuppressionParameters] from an objc.ID.
func MLNonMaximumSuppressionParametersFromID(id objc.ID) MLNonMaximumSuppressionParameters {
	return MLNonMaximumSuppressionParameters{objectivec.Object{ID: id}}
}

// Ensure MLNonMaximumSuppressionParameters implements IMLNonMaximumSuppressionParameters.
var _ IMLNonMaximumSuppressionParameters = MLNonMaximumSuppressionParameters{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNonMaximumSuppressionParameters] class.
//
// # Methods
//
//   - [IMLNonMaximumSuppressionParameters.ConfidenceInputFeatureName]
//   - [IMLNonMaximumSuppressionParameters.SetConfidenceInputFeatureName]
//   - [IMLNonMaximumSuppressionParameters.ConfidenceOutputFeatureName]
//   - [IMLNonMaximumSuppressionParameters.SetConfidenceOutputFeatureName]
//   - [IMLNonMaximumSuppressionParameters.ConfidenceThreshold]
//   - [IMLNonMaximumSuppressionParameters.SetConfidenceThreshold]
//   - [IMLNonMaximumSuppressionParameters.ConfidenceThresholdInputFeatureName]
//   - [IMLNonMaximumSuppressionParameters.SetConfidenceThresholdInputFeatureName]
//   - [IMLNonMaximumSuppressionParameters.CoordinatesInputFeatureName]
//   - [IMLNonMaximumSuppressionParameters.SetCoordinatesInputFeatureName]
//   - [IMLNonMaximumSuppressionParameters.CoordinatesOutputFeatureName]
//   - [IMLNonMaximumSuppressionParameters.SetCoordinatesOutputFeatureName]
//   - [IMLNonMaximumSuppressionParameters.IouThreshold]
//   - [IMLNonMaximumSuppressionParameters.SetIouThreshold]
//   - [IMLNonMaximumSuppressionParameters.IouThresholdInputFeatureName]
//   - [IMLNonMaximumSuppressionParameters.SetIouThresholdInputFeatureName]
//   - [IMLNonMaximumSuppressionParameters.LabelNames]
//   - [IMLNonMaximumSuppressionParameters.SetLabelNames]
//   - [IMLNonMaximumSuppressionParameters.MaxBoxes]
//   - [IMLNonMaximumSuppressionParameters.SetMaxBoxes]
//   - [IMLNonMaximumSuppressionParameters.MinBoxes]
//   - [IMLNonMaximumSuppressionParameters.SetMinBoxes]
//   - [IMLNonMaximumSuppressionParameters.NumClasses]
//   - [IMLNonMaximumSuppressionParameters.SetNumClasses]
//   - [IMLNonMaximumSuppressionParameters.ObjectBoundingBoxOutputDescription]
//   - [IMLNonMaximumSuppressionParameters.PerClass]
//   - [IMLNonMaximumSuppressionParameters.SetPerClass]
//   - [IMLNonMaximumSuppressionParameters.SuppressionMethod]
//   - [IMLNonMaximumSuppressionParameters.SetSuppressionMethod]
type IMLNonMaximumSuppressionParameters interface {
	objectivec.IObject

	// Topic: Methods

	ConfidenceInputFeatureName() string
	SetConfidenceInputFeatureName(value string)
	ConfidenceOutputFeatureName() string
	SetConfidenceOutputFeatureName(value string)
	ConfidenceThreshold() float64
	SetConfidenceThreshold(value float64)
	ConfidenceThresholdInputFeatureName() string
	SetConfidenceThresholdInputFeatureName(value string)
	CoordinatesInputFeatureName() string
	SetCoordinatesInputFeatureName(value string)
	CoordinatesOutputFeatureName() string
	SetCoordinatesOutputFeatureName(value string)
	IouThreshold() float64
	SetIouThreshold(value float64)
	IouThresholdInputFeatureName() string
	SetIouThresholdInputFeatureName(value string)
	LabelNames() foundation.INSArray
	SetLabelNames(value foundation.INSArray)
	MaxBoxes() int64
	SetMaxBoxes(value int64)
	MinBoxes() uint64
	SetMinBoxes(value uint64)
	NumClasses() uint64
	SetNumClasses(value uint64)
	ObjectBoundingBoxOutputDescription() objectivec.IObject
	PerClass() bool
	SetPerClass(value bool)
	SuppressionMethod() int32
	SetSuppressionMethod(value int32)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNonMaximumSuppressionParameters) Init() MLNonMaximumSuppressionParameters {
	rv := objc.SendIfResponds[MLNonMaximumSuppressionParameters](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNonMaximumSuppressionParameters) Autorelease() MLNonMaximumSuppressionParameters {
	rv := objc.SendIfResponds[MLNonMaximumSuppressionParameters](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNonMaximumSuppressionParameters creates a new MLNonMaximumSuppressionParameters instance.
func NewMLNonMaximumSuppressionParameters() MLNonMaximumSuppressionParameters {
	class := getMLNonMaximumSuppressionParametersClass()
	rv := objc.SendIfResponds[MLNonMaximumSuppressionParameters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) ObjectBoundingBoxOutputDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("objectBoundingBoxOutputDescription"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) ConfidenceInputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("confidenceInputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetConfidenceInputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setConfidenceInputFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) ConfidenceOutputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("confidenceOutputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetConfidenceOutputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setConfidenceOutputFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) ConfidenceThreshold() float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("confidenceThreshold"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetConfidenceThreshold(value float64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setConfidenceThreshold:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) ConfidenceThresholdInputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("confidenceThresholdInputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetConfidenceThresholdInputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setConfidenceThresholdInputFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) CoordinatesInputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("coordinatesInputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetCoordinatesInputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCoordinatesInputFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) CoordinatesOutputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("coordinatesOutputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetCoordinatesOutputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCoordinatesOutputFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) IouThreshold() float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("iouThreshold"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetIouThreshold(value float64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setIouThreshold:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) IouThresholdInputFeatureName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("iouThresholdInputFeatureName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetIouThresholdInputFeatureName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setIouThresholdInputFeatureName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) LabelNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("labelNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetLabelNames(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLabelNames:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) MaxBoxes() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("maxBoxes"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetMaxBoxes(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMaxBoxes:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) MinBoxes() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("minBoxes"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetMinBoxes(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMinBoxes:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) NumClasses() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("numClasses"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetNumClasses(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNumClasses:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) PerClass() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("perClass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetPerClass(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPerClass:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SuppressionMethod() int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("suppressionMethod"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppressionParameters) SetSuppressionMethod(value int32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSuppressionMethod:"), value)
}
