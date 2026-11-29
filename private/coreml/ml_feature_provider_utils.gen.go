// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLFeatureProviderUtils] class.
var (
	_MLFeatureProviderUtilsClass     MLFeatureProviderUtilsClass
	_MLFeatureProviderUtilsClassOnce sync.Once
)

func getMLFeatureProviderUtilsClass() MLFeatureProviderUtilsClass {
	_MLFeatureProviderUtilsClassOnce.Do(func() {
		_MLFeatureProviderUtilsClass = MLFeatureProviderUtilsClass{class: objc.GetClass("MLFeatureProviderUtils")}
	})
	return _MLFeatureProviderUtilsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLFeatureProviderUtilsClass returns the class object for MLFeatureProviderUtils.
func GetMLFeatureProviderUtilsClass() MLFeatureProviderUtilsClass {
	return getMLFeatureProviderUtilsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLFeatureProviderUtilsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLFeatureProviderUtilsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLFeatureProviderUtilsClass) Alloc() MLFeatureProviderUtils {
	rv := objc.SendIfResponds[MLFeatureProviderUtils](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLFeatureProviderUtils struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFeatureProviderUtilsFromID constructs a [MLFeatureProviderUtils] from an objc.ID.
func MLFeatureProviderUtilsFromID(id objc.ID) MLFeatureProviderUtils {
	return MLFeatureProviderUtils{objectivec.Object{ID: id}}
}

// Ensure MLFeatureProviderUtils implements IMLFeatureProviderUtils.
var _ IMLFeatureProviderUtils = MLFeatureProviderUtils{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLFeatureProviderUtils] class.
type IMLFeatureProviderUtils interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLFeatureProviderUtils) Init() MLFeatureProviderUtils {
	rv := objc.SendIfResponds[MLFeatureProviderUtils](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLFeatureProviderUtils) Autorelease() MLFeatureProviderUtils {
	rv := objc.SendIfResponds[MLFeatureProviderUtils](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLFeatureProviderUtils creates a new MLFeatureProviderUtils instance.
func NewMLFeatureProviderUtils() MLFeatureProviderUtils {
	class := getMLFeatureProviderUtilsClass()
	rv := objc.SendIfResponds[MLFeatureProviderUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) _featureValuesForNamesProvidedByError(names objectivec.IObject, by objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("_featureValuesForNames:providedBy:error:"), names, by, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// FeatureValuesForNamesProvidedByError is an exported wrapper for the private method _featureValuesForNamesProvidedByError.
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) FeatureValuesForNamesProvidedByError(names objectivec.IObject, by objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("_featureValuesForNames:providedBy:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_featureValuesForNames:providedBy:error:"}
		return nil, err
	}
	return _MLFeatureProviderUtilsClass._featureValuesForNamesProvidedByError(names, by)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanFeatureValuesForNamesProvidedByError reports whether the receiver responds to the private selector _featureValuesForNames:providedBy:error:.
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) CanFeatureValuesForNamesProvidedByError() bool {
	return objc.RespondsToSelector(objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("_featureValuesForNames:providedBy:error:"))
}
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) _vectorizeWithoutSizeCheckFeatureValuesIntoDoubleVectorStrideError(values objectivec.IObject, stride uint64) (float64, error) {
	var vector float64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("_vectorizeWithoutSizeCheckFeatureValues:intoDoubleVector:stride:error:"), values, unsafe.Pointer(&vector), stride, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0.0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0.0, errors.New("_vectorizeWithoutSizeCheckFeatureValues:intoDoubleVector:stride:error: returned NO with nil NSError")
	}
	return vector, nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VectorizeWithoutSizeCheckFeatureValuesIntoDoubleVectorStrideError is an exported wrapper for the private method _vectorizeWithoutSizeCheckFeatureValuesIntoDoubleVectorStrideError.
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) VectorizeWithoutSizeCheckFeatureValuesIntoDoubleVectorStrideError(values objectivec.IObject, stride uint64) (float64, error) {
	if !objc.RespondsToSelector(objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("_vectorizeWithoutSizeCheckFeatureValues:intoDoubleVector:stride:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_vectorizeWithoutSizeCheckFeatureValues:intoDoubleVector:stride:error:"}
		return 0.0, err
	}
	return _MLFeatureProviderUtilsClass._vectorizeWithoutSizeCheckFeatureValuesIntoDoubleVectorStrideError(values, stride)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanVectorizeWithoutSizeCheckFeatureValuesIntoDoubleVectorStrideError reports whether the receiver responds to the private selector _vectorizeWithoutSizeCheckFeatureValues:intoDoubleVector:stride:error:.
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) CanVectorizeWithoutSizeCheckFeatureValuesIntoDoubleVectorStrideError() bool {
	return objc.RespondsToSelector(objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("_vectorizeWithoutSizeCheckFeatureValues:intoDoubleVector:stride:error:"))
}
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) _vectorizedSizeOfFeatureValuesError(values objectivec.IObject) (int64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int64](objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("_vectorizedSizeOfFeatureValues:error:"), values, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// VectorizedSizeOfFeatureValuesError is an exported wrapper for the private method _vectorizedSizeOfFeatureValuesError.
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) VectorizedSizeOfFeatureValuesError(values objectivec.IObject) (int64, error) {
	if !objc.RespondsToSelector(objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("_vectorizedSizeOfFeatureValues:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_vectorizedSizeOfFeatureValues:error:"}
		return 0, err
	}
	return _MLFeatureProviderUtilsClass._vectorizedSizeOfFeatureValuesError(values)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanVectorizedSizeOfFeatureValuesError reports whether the receiver responds to the private selector _vectorizedSizeOfFeatureValues:error:.
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) CanVectorizedSizeOfFeatureValuesError() bool {
	return objc.RespondsToSelector(objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("_vectorizedSizeOfFeatureValues:error:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) CanVectorizeAllFeaturesWithDescriptions(descriptions objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("canVectorizeAllFeaturesWithDescriptions:"), descriptions)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) CanVectorizeFeatureWithDescription(description objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("canVectorizeFeatureWithDescription:"), description)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) LazyProviderWithFeaturesProvidedByAddedToFeaturesProvidedBy(by objectivec.IObject, by2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("lazyProviderWithFeaturesProvidedBy:addedToFeaturesProvidedBy:"), by, by2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) ProviderWithSubsetOfFeaturesNamedProvidedBy(named objectivec.IObject, by objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("providerWithSubsetOfFeaturesNamed:providedBy:"), named, by)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) VectorizeFeaturesProvidedByFeatureNamesError(by objectivec.IObject, names objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("vectorizeFeaturesProvidedBy:featureNames:error:"), by, names, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLFeatureProviderUtilsClass MLFeatureProviderUtilsClass) VectorizeFeaturesProvidedByFeatureNamesIntoDoubleVectorLengthStrideError(by objectivec.IObject, names objectivec.IObject, length uint64, stride uint64) (float64, error) {
	var vector float64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLFeatureProviderUtilsClass.class), objc.Sel("vectorizeFeaturesProvidedBy:featureNames:intoDoubleVector:length:stride:error:"), by, names, unsafe.Pointer(&vector), length, stride, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0.0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0.0, errors.New("vectorizeFeaturesProvidedBy:featureNames:intoDoubleVector:length:stride:error: returned NO with nil NSError")
	}
	return vector, nil
}
