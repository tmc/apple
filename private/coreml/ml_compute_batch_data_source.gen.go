// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLComputeBatchDataSource] class.
var (
	_MLComputeBatchDataSourceClass     MLComputeBatchDataSourceClass
	_MLComputeBatchDataSourceClassOnce sync.Once
)

func getMLComputeBatchDataSourceClass() MLComputeBatchDataSourceClass {
	_MLComputeBatchDataSourceClassOnce.Do(func() {
		_MLComputeBatchDataSourceClass = MLComputeBatchDataSourceClass{class: objc.GetClass("MLComputeBatchDataSource")}
	})
	return _MLComputeBatchDataSourceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLComputeBatchDataSourceClass returns the class object for MLComputeBatchDataSource.
func GetMLComputeBatchDataSourceClass() MLComputeBatchDataSourceClass {
	return getMLComputeBatchDataSourceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLComputeBatchDataSourceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLComputeBatchDataSourceClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLComputeBatchDataSourceClass) Alloc() MLComputeBatchDataSource {
	rv := objc.SendIfResponds[MLComputeBatchDataSource](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLComputeBatchDataSource.BatchAtIndexError]
//   - [MLComputeBatchDataSource.BatchProvider]
//   - [MLComputeBatchDataSource.BatchSize]
//   - [MLComputeBatchDataSource.SetBatchSize]
//   - [MLComputeBatchDataSource.MlcDataSourceAtIndexError]
//   - [MLComputeBatchDataSource.NnEngine]
//   - [MLComputeBatchDataSource.NumberOfBatches]
//   - [MLComputeBatchDataSource.SizeOfBatchAtIndex]
//   - [MLComputeBatchDataSource.UseForPrediction]
//   - [MLComputeBatchDataSource.InitWithBatchProviderBatchSizeForPredictionNeuralNetworkEngineError]
type MLComputeBatchDataSource struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLComputeBatchDataSourceFromID constructs a [MLComputeBatchDataSource] from an objc.ID.
func MLComputeBatchDataSourceFromID(id objc.ID) MLComputeBatchDataSource {
	return MLComputeBatchDataSource{objectivec.Object{ID: id}}
}

// Ensure MLComputeBatchDataSource implements IMLComputeBatchDataSource.
var _ IMLComputeBatchDataSource = MLComputeBatchDataSource{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLComputeBatchDataSource] class.
//
// # Methods
//
//   - [IMLComputeBatchDataSource.BatchAtIndexError]
//   - [IMLComputeBatchDataSource.BatchProvider]
//   - [IMLComputeBatchDataSource.BatchSize]
//   - [IMLComputeBatchDataSource.SetBatchSize]
//   - [IMLComputeBatchDataSource.MlcDataSourceAtIndexError]
//   - [IMLComputeBatchDataSource.NnEngine]
//   - [IMLComputeBatchDataSource.NumberOfBatches]
//   - [IMLComputeBatchDataSource.SizeOfBatchAtIndex]
//   - [IMLComputeBatchDataSource.UseForPrediction]
//   - [IMLComputeBatchDataSource.InitWithBatchProviderBatchSizeForPredictionNeuralNetworkEngineError]
type IMLComputeBatchDataSource interface {
	objectivec.IObject

	// Topic: Methods

	BatchAtIndexError(index uint64) (objectivec.IObject, error)
	BatchProvider() unsafe.Pointer
	BatchSize() uint64
	SetBatchSize(value uint64)
	MlcDataSourceAtIndexError(index int64) (objectivec.IObject, error)
	NnEngine() IMLNeuralNetworkEngine
	NumberOfBatches() uint64
	SizeOfBatchAtIndex(index uint64) uint64
	UseForPrediction() bool
	InitWithBatchProviderBatchSizeForPredictionNeuralNetworkEngineError(provider objectivec.IObject, size uint64, prediction bool, engine objectivec.IObject) (MLComputeBatchDataSource, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLComputeBatchDataSource) Init() MLComputeBatchDataSource {
	rv := objc.SendIfResponds[MLComputeBatchDataSource](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLComputeBatchDataSource) Autorelease() MLComputeBatchDataSource {
	rv := objc.SendIfResponds[MLComputeBatchDataSource](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLComputeBatchDataSource creates a new MLComputeBatchDataSource instance.
func NewMLComputeBatchDataSource() MLComputeBatchDataSource {
	class := getMLComputeBatchDataSourceClass()
	rv := objc.SendIfResponds[MLComputeBatchDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLComputeBatchDataSourceWithBatchProviderBatchSizeForPredictionNeuralNetworkEngineError(provider objectivec.IObject, size uint64, prediction bool, engine objectivec.IObject) (MLComputeBatchDataSource, error) {
	var errorPtr objc.ID
	instance := getMLComputeBatchDataSourceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBatchProvider:batchSize:forPrediction:neuralNetworkEngine:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLComputeBatchDataSource{}, &objc.UnrecognizedSelectorError{Selector: "initWithBatchProvider:batchSize:forPrediction:neuralNetworkEngine:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBatchProvider:batchSize:forPrediction:neuralNetworkEngine:error:"), provider, size, prediction, engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLComputeBatchDataSource{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLComputeBatchDataSource{}, objc.ErrInitFailed
	}
	return MLComputeBatchDataSourceFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeBatchDataSource) BatchAtIndexError(index uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("batchAtIndex:error:"), index, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeBatchDataSource) MlcDataSourceAtIndexError(index int64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("mlcDataSourceAtIndex:error:"), index, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeBatchDataSource) NumberOfBatches() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("numberOfBatches"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeBatchDataSource) SizeOfBatchAtIndex(index uint64) uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("sizeOfBatchAtIndex:"), index)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeBatchDataSource) InitWithBatchProviderBatchSizeForPredictionNeuralNetworkEngineError(provider objectivec.IObject, size uint64, prediction bool, engine objectivec.IObject) (MLComputeBatchDataSource, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithBatchProvider:batchSize:forPrediction:neuralNetworkEngine:error:"), provider, size, prediction, engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLComputeBatchDataSource{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLComputeBatchDataSourceFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeBatchDataSource) BatchProvider() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("batchProvider"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeBatchDataSource) BatchSize() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("batchSize"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeBatchDataSource) SetBatchSize(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBatchSize:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeBatchDataSource) NnEngine() IMLNeuralNetworkEngine {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("nnEngine"))
	return MLNeuralNetworkEngineFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeBatchDataSource) UseForPrediction() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("useForPrediction"))
	return rv
}
