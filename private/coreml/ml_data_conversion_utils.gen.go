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

// The class instance for the [MLDataConversionUtils] class.
var (
	_MLDataConversionUtilsClass     MLDataConversionUtilsClass
	_MLDataConversionUtilsClassOnce sync.Once
)

func getMLDataConversionUtilsClass() MLDataConversionUtilsClass {
	_MLDataConversionUtilsClassOnce.Do(func() {
		_MLDataConversionUtilsClass = MLDataConversionUtilsClass{class: objc.GetClass("MLDataConversionUtils")}
	})
	return _MLDataConversionUtilsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLDataConversionUtilsClass returns the class object for MLDataConversionUtils.
func GetMLDataConversionUtilsClass() MLDataConversionUtilsClass {
	return getMLDataConversionUtilsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLDataConversionUtilsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLDataConversionUtilsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLDataConversionUtilsClass) Alloc() MLDataConversionUtils {
	rv := objc.SendIfResponds[MLDataConversionUtils](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLDataConversionUtils struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLDataConversionUtilsFromID constructs a [MLDataConversionUtils] from an objc.ID.
func MLDataConversionUtilsFromID(id objc.ID) MLDataConversionUtils {
	return MLDataConversionUtils{objectivec.Object{ID: id}}
}

// Ensure MLDataConversionUtils implements IMLDataConversionUtils.
var _ IMLDataConversionUtils = MLDataConversionUtils{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLDataConversionUtils] class.
type IMLDataConversionUtils interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLDataConversionUtils) Init() MLDataConversionUtils {
	rv := objc.SendIfResponds[MLDataConversionUtils](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLDataConversionUtils) Autorelease() MLDataConversionUtils {
	rv := objc.SendIfResponds[MLDataConversionUtils](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLDataConversionUtils creates a new MLDataConversionUtils instance.
func NewMLDataConversionUtils() MLDataConversionUtils {
	class := getMLDataConversionUtilsClass()
	rv := objc.SendIfResponds[MLDataConversionUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDataConversionUtilsClass MLDataConversionUtilsClass) BatchProviderFromEspressoDataProviderNeuralNetworkEngineOptionsError(provider objectivec.IObject, engine objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDataConversionUtilsClass.class), objc.Sel("batchProviderFromEspressoDataProvider:neuralNetworkEngine:options:error:"), provider, engine, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDataConversionUtilsClass MLDataConversionUtilsClass) BatchProviderFromMLComputeDataProviderNeuralNetworkEngineOptionsError(provider objectivec.IObject, engine objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDataConversionUtilsClass.class), objc.Sel("batchProviderFromMLComputeDataProvider:neuralNetworkEngine:options:error:"), provider, engine, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDataConversionUtilsClass MLDataConversionUtilsClass) EspressoDataProviderFromBatchProviderForPredictionNeuralNetworkEngineError(provider objectivec.IObject, prediction bool, engine objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDataConversionUtilsClass.class), objc.Sel("espressoDataProviderFromBatchProvider:forPrediction:neuralNetworkEngine:error:"), provider, prediction, engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDataConversionUtilsClass MLDataConversionUtilsClass) EspressoDataProviderFromFeatureProviderForPredictionNeuralNetworkEngineError(provider objectivec.IObject, prediction bool, engine objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDataConversionUtilsClass.class), objc.Sel("espressoDataProviderFromFeatureProvider:forPrediction:neuralNetworkEngine:error:"), provider, prediction, engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDataConversionUtilsClass MLDataConversionUtilsClass) FeatureProviderFomMLComputeDataProviderNeuralNetworkEngineOptionsError(provider objectivec.IObject, engine objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDataConversionUtilsClass.class), objc.Sel("featureProviderFomMLComputeDataProvider:neuralNetworkEngine:options:error:"), provider, engine, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDataConversionUtilsClass MLDataConversionUtilsClass) FeatureProviderFromEspressoDataProviderNeuralNetworkEngineOptionsError(provider objectivec.IObject, engine objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDataConversionUtilsClass.class), objc.Sel("featureProviderFromEspressoDataProvider:neuralNetworkEngine:options:error:"), provider, engine, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDataConversionUtilsClass MLDataConversionUtilsClass) MlComputeDataProviderFromBatchProviderBatchSizeForPredictionNeuralNetworkEngineError(provider objectivec.IObject, size uint64, prediction bool, engine objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDataConversionUtilsClass.class), objc.Sel("mlComputeDataProviderFromBatchProvider:batchSize:forPrediction:neuralNetworkEngine:error:"), provider, size, prediction, engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDataConversionUtilsClass MLDataConversionUtilsClass) MlComputeDataTypeSize(size int64) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_MLDataConversionUtilsClass.class), objc.Sel("mlComputeDataTypeSize:"), size)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDataConversionUtilsClass MLDataConversionUtilsClass) PopulateEspressoShapeAndStridesFromInputShapeNdRepresentationEspressoShapeEspressoStridesError(shape objectivec.IObject, representation bool, shape2 *objc.ID, strides *objc.ID) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLDataConversionUtilsClass.class), objc.Sel("populateEspressoShapeAndStridesFromInputShape:ndRepresentation:espressoShape:espressoStrides:error:"), shape, representation, unsafe.Pointer(shape2), unsafe.Pointer(strides), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("populateEspressoShapeAndStridesFromInputShape:ndRepresentation:espressoShape:espressoStrides:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDataConversionUtilsClass MLDataConversionUtilsClass) PopulateShapeAndStrideForInputShapeOutputShapeOutputStridesError(for_ objectivec.IObject, shape objectivec.IObject, shape2 *objc.ID, strides *objc.ID) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLDataConversionUtilsClass.class), objc.Sel("populateShapeAndStrideFor:inputShape:outputShape:outputStrides:error:"), for_, shape, unsafe.Pointer(shape2), unsafe.Pointer(strides), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("populateShapeAndStrideFor:inputShape:outputShape:outputStrides:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDataConversionUtilsClass MLDataConversionUtilsClass) SizeFromShape(shape objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_MLDataConversionUtilsClass.class), objc.Sel("sizeFromShape:"), shape)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDataConversionUtilsClass MLDataConversionUtilsClass) StridesForShape(shape objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDataConversionUtilsClass.class), objc.Sel("stridesForShape:"), shape)
	return objectivec.Object{ID: rv}
}
