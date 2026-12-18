// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLStreamingInputDataSource] class.
var (
	_MLStreamingInputDataSourceClass     MLStreamingInputDataSourceClass
	_MLStreamingInputDataSourceClassOnce sync.Once
)

func getMLStreamingInputDataSourceClass() MLStreamingInputDataSourceClass {
	_MLStreamingInputDataSourceClassOnce.Do(func() {
		_MLStreamingInputDataSourceClass = MLStreamingInputDataSourceClass{class: objc.GetClass("MLStreamingInputDataSource")}
	})
	return _MLStreamingInputDataSourceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLStreamingInputDataSourceClass returns the class object for MLStreamingInputDataSource.
func GetMLStreamingInputDataSourceClass() MLStreamingInputDataSourceClass {
	return getMLStreamingInputDataSourceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLStreamingInputDataSourceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLStreamingInputDataSourceClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLStreamingInputDataSourceClass) Alloc() MLStreamingInputDataSource {
	rv := objc.SendIfResponds[MLStreamingInputDataSource](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLStreamingInputDataSource.AppendBatchedTensorsNumberOfTensors]
//   - [MLStreamingInputDataSource.BatchAtIndexError]
//   - [MLStreamingInputDataSource.BatchSize]
//   - [MLStreamingInputDataSource.SetBatchSize]
//   - [MLStreamingInputDataSource.DataSources]
//   - [MLStreamingInputDataSource.SetDataSources]
//   - [MLStreamingInputDataSource.NumberOfBatches]
//   - [MLStreamingInputDataSource.SizeOfBatchAtIndex]
//   - [MLStreamingInputDataSource.InitWithBatchSize]
type MLStreamingInputDataSource struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLStreamingInputDataSourceFromID constructs a [MLStreamingInputDataSource] from an objc.ID.
func MLStreamingInputDataSourceFromID(id objc.ID) MLStreamingInputDataSource {
	return MLStreamingInputDataSource{objectivec.Object{ID: id}}
}

// Ensure MLStreamingInputDataSource implements IMLStreamingInputDataSource.
var _ IMLStreamingInputDataSource = MLStreamingInputDataSource{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLStreamingInputDataSource] class.
//
// # Methods
//
//   - [IMLStreamingInputDataSource.AppendBatchedTensorsNumberOfTensors]
//   - [IMLStreamingInputDataSource.BatchAtIndexError]
//   - [IMLStreamingInputDataSource.BatchSize]
//   - [IMLStreamingInputDataSource.SetBatchSize]
//   - [IMLStreamingInputDataSource.DataSources]
//   - [IMLStreamingInputDataSource.SetDataSources]
//   - [IMLStreamingInputDataSource.NumberOfBatches]
//   - [IMLStreamingInputDataSource.SizeOfBatchAtIndex]
//   - [IMLStreamingInputDataSource.InitWithBatchSize]
type IMLStreamingInputDataSource interface {
	objectivec.IObject

	// Topic: Methods

	AppendBatchedTensorsNumberOfTensors(tensors objectivec.IObject, tensors2 uint64)
	BatchAtIndexError(index uint64) (objectivec.IObject, error)
	BatchSize() uint64
	SetBatchSize(value uint64)
	DataSources() foundation.INSArray
	SetDataSources(value foundation.INSArray)
	NumberOfBatches() uint64
	SizeOfBatchAtIndex(index uint64) uint64
	InitWithBatchSize(size uint64) MLStreamingInputDataSource
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLStreamingInputDataSource) Init() MLStreamingInputDataSource {
	rv := objc.SendIfResponds[MLStreamingInputDataSource](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLStreamingInputDataSource) Autorelease() MLStreamingInputDataSource {
	rv := objc.SendIfResponds[MLStreamingInputDataSource](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLStreamingInputDataSource creates a new MLStreamingInputDataSource instance.
func NewMLStreamingInputDataSource() MLStreamingInputDataSource {
	class := getMLStreamingInputDataSourceClass()
	rv := objc.SendIfResponds[MLStreamingInputDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLStreamingInputDataSourceWithBatchSize(size uint64) MLStreamingInputDataSource {
	instance := getMLStreamingInputDataSourceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBatchSize:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLStreamingInputDataSource{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBatchSize:"), size)
	return MLStreamingInputDataSourceFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStreamingInputDataSource) AppendBatchedTensorsNumberOfTensors(tensors objectivec.IObject, tensors2 uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("appendBatchedTensors:numberOfTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStreamingInputDataSource) BatchAtIndexError(index uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("batchAtIndex:error:"), index, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStreamingInputDataSource) NumberOfBatches() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("numberOfBatches"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStreamingInputDataSource) SizeOfBatchAtIndex(index uint64) uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("sizeOfBatchAtIndex:"), index)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStreamingInputDataSource) InitWithBatchSize(size uint64) MLStreamingInputDataSource {
	rv := objc.SendIfResponds[MLStreamingInputDataSource](m.ID, objc.Sel("initWithBatchSize:"), size)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStreamingInputDataSource) BatchSize() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("batchSize"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStreamingInputDataSource) SetBatchSize(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBatchSize:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStreamingInputDataSource) DataSources() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dataSources"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLStreamingInputDataSource) SetDataSources(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDataSources:"), value)
}
