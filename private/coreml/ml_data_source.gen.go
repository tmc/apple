// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLDataSource] class.
var (
	_MLDataSourceClass     MLDataSourceClass
	_MLDataSourceClassOnce sync.Once
)

func getMLDataSourceClass() MLDataSourceClass {
	_MLDataSourceClassOnce.Do(func() {
		_MLDataSourceClass = MLDataSourceClass{class: objc.GetClass("_MLDataSource")}
	})
	return _MLDataSourceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLDataSourceClass returns the class object for _MLDataSource.
func GetMLDataSourceClass() MLDataSourceClass {
	return getMLDataSourceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLDataSourceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLDataSourceClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLDataSourceClass) Alloc() MLDataSource {
	rv := objc.SendIfResponds[MLDataSource](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLDataSource.DataPointAtIndexError]
//   - [MLDataSource.DataTensorDictionary]
//   - [MLDataSource.SetDataTensorDictionary]
//   - [MLDataSource.NumberOfDataPoints]
//   - [MLDataSource.InitWithMLFeatureProviderForPredictionNeuralNetworkEngineError]
//   - [MLDataSource.DebugDescription]
//   - [MLDataSource.Description]
//   - [MLDataSource.Hash]
//   - [MLDataSource.Superclass]
type MLDataSource struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLDataSourceFromID constructs a [MLDataSource] from an objc.ID.
func MLDataSourceFromID(id objc.ID) MLDataSource {
	return MLDataSource{objectivec.Object{ID: id}}
}

// Ensure MLDataSource implements IMLDataSource.
var _ IMLDataSource = MLDataSource{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLDataSource] class.
//
// # Methods
//
//   - [IMLDataSource.DataPointAtIndexError]
//   - [IMLDataSource.DataTensorDictionary]
//   - [IMLDataSource.SetDataTensorDictionary]
//   - [IMLDataSource.NumberOfDataPoints]
//   - [IMLDataSource.InitWithMLFeatureProviderForPredictionNeuralNetworkEngineError]
//   - [IMLDataSource.DebugDescription]
//   - [IMLDataSource.Description]
//   - [IMLDataSource.Hash]
//   - [IMLDataSource.Superclass]
type IMLDataSource interface {
	objectivec.IObject

	// Topic: Methods

	DataPointAtIndexError(index uint64) (objectivec.IObject, error)
	DataTensorDictionary() foundation.INSDictionary
	SetDataTensorDictionary(value foundation.INSDictionary)
	NumberOfDataPoints() uint64
	InitWithMLFeatureProviderForPredictionNeuralNetworkEngineError(provider objectivec.IObject, prediction bool, engine objectivec.IObject) (MLDataSource, error)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLDataSource) Init() MLDataSource {
	rv := objc.SendIfResponds[MLDataSource](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLDataSource) Autorelease() MLDataSource {
	rv := objc.SendIfResponds[MLDataSource](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLDataSource creates a new MLDataSource instance.
func NewMLDataSource() MLDataSource {
	class := getMLDataSourceClass()
	rv := objc.SendIfResponds[MLDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDataSourceWithMLFeatureProviderForPredictionNeuralNetworkEngineError(provider objectivec.IObject, prediction bool, engine objectivec.IObject) (MLDataSource, error) {
	var errorPtr objc.ID
	instance := getMLDataSourceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMLFeatureProvider:forPrediction:neuralNetworkEngine:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDataSource{}, &objc.UnrecognizedSelectorError{Selector: "initWithMLFeatureProvider:forPrediction:neuralNetworkEngine:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMLFeatureProvider:forPrediction:neuralNetworkEngine:error:"), provider, prediction, engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLDataSource{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLDataSource{}, objc.ErrInitFailed
	}
	return MLDataSourceFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDataSource) DataPointAtIndexError(index uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dataPointAtIndex:error:"), index, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDataSource) NumberOfDataPoints() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("numberOfDataPoints"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDataSource) InitWithMLFeatureProviderForPredictionNeuralNetworkEngineError(provider objectivec.IObject, prediction bool, engine objectivec.IObject) (MLDataSource, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithMLFeatureProvider:forPrediction:neuralNetworkEngine:error:"), provider, prediction, engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(MLDataSource), foundation.NSErrorFrom(errorPtr)
	}
	return MLDataSourceFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDataSource) DataTensorDictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dataTensorDictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDataSource) SetDataTensorDictionary(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDataTensorDictionary:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDataSource) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDataSource) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDataSource) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDataSource) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
