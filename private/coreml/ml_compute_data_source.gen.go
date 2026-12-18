// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLComputeDataSource] class.
var (
	_MLComputeDataSourceClass     MLComputeDataSourceClass
	_MLComputeDataSourceClassOnce sync.Once
)

func getMLComputeDataSourceClass() MLComputeDataSourceClass {
	_MLComputeDataSourceClassOnce.Do(func() {
		_MLComputeDataSourceClass = MLComputeDataSourceClass{class: objc.GetClass("MLComputeDataSource")}
	})
	return _MLComputeDataSourceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLComputeDataSourceClass returns the class object for MLComputeDataSource.
func GetMLComputeDataSourceClass() MLComputeDataSourceClass {
	return getMLComputeDataSourceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLComputeDataSourceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLComputeDataSourceClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLComputeDataSourceClass) Alloc() MLComputeDataSource {
	rv := objc.SendIfResponds[MLComputeDataSource](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLComputeDataSource.DataCHWFromChanneledPixelTypeChannelOrderIsBGRError]
//   - [MLComputeDataSource.DataCHWFromPixelBufferChannelOrderIsBGRError]
//   - [MLComputeDataSource.DataCHWFromPixelTypeGray8Error]
//   - [MLComputeDataSource.DataDictionary]
//   - [MLComputeDataSource.OneHotEncodedDataFromFeatureValueWithNNEngineError]
//   - [MLComputeDataSource.InitWithFeatureProviderForPredictionNeuralNetworkEngineError]
type MLComputeDataSource struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLComputeDataSourceFromID constructs a [MLComputeDataSource] from an objc.ID.
func MLComputeDataSourceFromID(id objc.ID) MLComputeDataSource {
	return MLComputeDataSource{objectivec.Object{ID: id}}
}

// Ensure MLComputeDataSource implements IMLComputeDataSource.
var _ IMLComputeDataSource = MLComputeDataSource{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLComputeDataSource] class.
//
// # Methods
//
//   - [IMLComputeDataSource.DataCHWFromChanneledPixelTypeChannelOrderIsBGRError]
//   - [IMLComputeDataSource.DataCHWFromPixelBufferChannelOrderIsBGRError]
//   - [IMLComputeDataSource.DataCHWFromPixelTypeGray8Error]
//   - [IMLComputeDataSource.DataDictionary]
//   - [IMLComputeDataSource.OneHotEncodedDataFromFeatureValueWithNNEngineError]
//   - [IMLComputeDataSource.InitWithFeatureProviderForPredictionNeuralNetworkEngineError]
type IMLComputeDataSource interface {
	objectivec.IObject

	// Topic: Methods

	DataCHWFromChanneledPixelTypeChannelOrderIsBGRError(type_ corevideo.CVImageBufferRef, bgr bool) (objectivec.IObject, error)
	DataCHWFromPixelBufferChannelOrderIsBGRError(buffer corevideo.CVImageBufferRef, bgr bool) (objectivec.IObject, error)
	DataCHWFromPixelTypeGray8Error(gray8 corevideo.CVImageBufferRef) (objectivec.IObject, error)
	DataDictionary() foundation.INSDictionary
	OneHotEncodedDataFromFeatureValueWithNNEngineError(value objectivec.IObject, nNEngine objectivec.IObject) (objectivec.IObject, error)
	InitWithFeatureProviderForPredictionNeuralNetworkEngineError(provider objectivec.IObject, prediction bool, engine objectivec.IObject) (MLComputeDataSource, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLComputeDataSource) Init() MLComputeDataSource {
	rv := objc.SendIfResponds[MLComputeDataSource](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLComputeDataSource) Autorelease() MLComputeDataSource {
	rv := objc.SendIfResponds[MLComputeDataSource](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLComputeDataSource creates a new MLComputeDataSource instance.
func NewMLComputeDataSource() MLComputeDataSource {
	class := getMLComputeDataSourceClass()
	rv := objc.SendIfResponds[MLComputeDataSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLComputeDataSourceWithFeatureProviderForPredictionNeuralNetworkEngineError(provider objectivec.IObject, prediction bool, engine objectivec.IObject) (MLComputeDataSource, error) {
	var errorPtr objc.ID
	instance := getMLComputeDataSourceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFeatureProvider:forPrediction:neuralNetworkEngine:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLComputeDataSource{}, &objc.UnrecognizedSelectorError{Selector: "initWithFeatureProvider:forPrediction:neuralNetworkEngine:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFeatureProvider:forPrediction:neuralNetworkEngine:error:"), provider, prediction, engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLComputeDataSource{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLComputeDataSource{}, objc.ErrInitFailed
	}
	return MLComputeDataSourceFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeDataSource) DataCHWFromChanneledPixelTypeChannelOrderIsBGRError(type_ corevideo.CVImageBufferRef, bgr bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dataCHWFromChanneledPixelType:channelOrderIsBGR:error:"), type_, bgr, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeDataSource) DataCHWFromPixelBufferChannelOrderIsBGRError(buffer corevideo.CVImageBufferRef, bgr bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dataCHWFromPixelBuffer:channelOrderIsBGR:error:"), buffer, bgr, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeDataSource) DataCHWFromPixelTypeGray8Error(gray8 corevideo.CVImageBufferRef) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dataCHWFromPixelTypeGray8:error:"), gray8, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeDataSource) OneHotEncodedDataFromFeatureValueWithNNEngineError(value objectivec.IObject, nNEngine objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("oneHotEncodedDataFromFeatureValue:withNNEngine:error:"), value, nNEngine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeDataSource) InitWithFeatureProviderForPredictionNeuralNetworkEngineError(provider objectivec.IObject, prediction bool, engine objectivec.IObject) (MLComputeDataSource, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithFeatureProvider:forPrediction:neuralNetworkEngine:error:"), provider, prediction, engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLComputeDataSource{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLComputeDataSourceFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputeDataSource) DataDictionary() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dataDictionary"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
