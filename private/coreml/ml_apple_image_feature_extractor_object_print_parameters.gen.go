// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLAppleImageFeatureExtractorObjectPrintParameters] class.
var (
	_MLAppleImageFeatureExtractorObjectPrintParametersClass     MLAppleImageFeatureExtractorObjectPrintParametersClass
	_MLAppleImageFeatureExtractorObjectPrintParametersClassOnce sync.Once
)

func getMLAppleImageFeatureExtractorObjectPrintParametersClass() MLAppleImageFeatureExtractorObjectPrintParametersClass {
	_MLAppleImageFeatureExtractorObjectPrintParametersClassOnce.Do(func() {
		_MLAppleImageFeatureExtractorObjectPrintParametersClass = MLAppleImageFeatureExtractorObjectPrintParametersClass{class: objc.GetClass("MLAppleImageFeatureExtractorObjectPrintParameters")}
	})
	return _MLAppleImageFeatureExtractorObjectPrintParametersClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAppleImageFeatureExtractorObjectPrintParametersClass returns the class object for MLAppleImageFeatureExtractorObjectPrintParameters.
func GetMLAppleImageFeatureExtractorObjectPrintParametersClass() MLAppleImageFeatureExtractorObjectPrintParametersClass {
	return getMLAppleImageFeatureExtractorObjectPrintParametersClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAppleImageFeatureExtractorObjectPrintParametersClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAppleImageFeatureExtractorObjectPrintParametersClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAppleImageFeatureExtractorObjectPrintParametersClass) Alloc() MLAppleImageFeatureExtractorObjectPrintParameters {
	rv := objc.SendIfResponds[MLAppleImageFeatureExtractorObjectPrintParameters](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAppleImageFeatureExtractorObjectPrintParameters.ExpectedKeys]
//   - [MLAppleImageFeatureExtractorObjectPrintParameters.ExpectedShapes]
//   - [MLAppleImageFeatureExtractorObjectPrintParameters.ObjectPrintVersion]
//   - [MLAppleImageFeatureExtractorObjectPrintParameters.InitObjectPrintParametersExpectedShapesExpectedKeysError]
type MLAppleImageFeatureExtractorObjectPrintParameters struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAppleImageFeatureExtractorObjectPrintParametersFromID constructs a [MLAppleImageFeatureExtractorObjectPrintParameters] from an objc.ID.
func MLAppleImageFeatureExtractorObjectPrintParametersFromID(id objc.ID) MLAppleImageFeatureExtractorObjectPrintParameters {
	return MLAppleImageFeatureExtractorObjectPrintParameters{objectivec.Object{ID: id}}
}

// Ensure MLAppleImageFeatureExtractorObjectPrintParameters implements IMLAppleImageFeatureExtractorObjectPrintParameters.
var _ IMLAppleImageFeatureExtractorObjectPrintParameters = MLAppleImageFeatureExtractorObjectPrintParameters{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAppleImageFeatureExtractorObjectPrintParameters] class.
//
// # Methods
//
//   - [IMLAppleImageFeatureExtractorObjectPrintParameters.ExpectedKeys]
//   - [IMLAppleImageFeatureExtractorObjectPrintParameters.ExpectedShapes]
//   - [IMLAppleImageFeatureExtractorObjectPrintParameters.ObjectPrintVersion]
//   - [IMLAppleImageFeatureExtractorObjectPrintParameters.InitObjectPrintParametersExpectedShapesExpectedKeysError]
type IMLAppleImageFeatureExtractorObjectPrintParameters interface {
	objectivec.IObject

	// Topic: Methods

	ExpectedKeys() foundation.INSArray
	ExpectedShapes() foundation.INSArray
	ObjectPrintVersion() uint64
	InitObjectPrintParametersExpectedShapesExpectedKeysError(parameters uint64, shapes objectivec.IObject, keys objectivec.IObject) (MLAppleImageFeatureExtractorObjectPrintParameters, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAppleImageFeatureExtractorObjectPrintParameters) Init() MLAppleImageFeatureExtractorObjectPrintParameters {
	rv := objc.SendIfResponds[MLAppleImageFeatureExtractorObjectPrintParameters](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleImageFeatureExtractorObjectPrintParameters) Autorelease() MLAppleImageFeatureExtractorObjectPrintParameters {
	rv := objc.SendIfResponds[MLAppleImageFeatureExtractorObjectPrintParameters](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAppleImageFeatureExtractorObjectPrintParameters creates a new MLAppleImageFeatureExtractorObjectPrintParameters instance.
func NewMLAppleImageFeatureExtractorObjectPrintParameters() MLAppleImageFeatureExtractorObjectPrintParameters {
	class := getMLAppleImageFeatureExtractorObjectPrintParametersClass()
	rv := objc.SendIfResponds[MLAppleImageFeatureExtractorObjectPrintParameters](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleImageFeatureExtractorObjectPrintParametersObjectPrintParametersExpectedShapesExpectedKeysError(parameters uint64, shapes objectivec.IObject, keys objectivec.IObject) (MLAppleImageFeatureExtractorObjectPrintParameters, error) {
	var errorPtr objc.ID
	instance := getMLAppleImageFeatureExtractorObjectPrintParametersClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initObjectPrintParameters:expectedShapes:expectedKeys:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleImageFeatureExtractorObjectPrintParameters{}, &objc.UnrecognizedSelectorError{Selector: "initObjectPrintParameters:expectedShapes:expectedKeys:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initObjectPrintParameters:expectedShapes:expectedKeys:error:"), parameters, shapes, keys, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleImageFeatureExtractorObjectPrintParameters{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleImageFeatureExtractorObjectPrintParameters{}, objc.ErrInitFailed
	}
	return MLAppleImageFeatureExtractorObjectPrintParametersFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleImageFeatureExtractorObjectPrintParameters) InitObjectPrintParametersExpectedShapesExpectedKeysError(parameters uint64, shapes objectivec.IObject, keys objectivec.IObject) (MLAppleImageFeatureExtractorObjectPrintParameters, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initObjectPrintParameters:expectedShapes:expectedKeys:error:"), parameters, shapes, keys, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleImageFeatureExtractorObjectPrintParameters{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLAppleImageFeatureExtractorObjectPrintParametersFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleImageFeatureExtractorObjectPrintParameters) ExpectedKeys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("expectedKeys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleImageFeatureExtractorObjectPrintParameters) ExpectedShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("expectedShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleImageFeatureExtractorObjectPrintParameters) ObjectPrintVersion() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("objectPrintVersion"))
	return rv
}
