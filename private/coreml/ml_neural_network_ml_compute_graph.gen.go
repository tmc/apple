// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNeuralNetworkMLComputeGraph] class.
var (
	_MLNeuralNetworkMLComputeGraphClass     MLNeuralNetworkMLComputeGraphClass
	_MLNeuralNetworkMLComputeGraphClassOnce sync.Once
)

func getMLNeuralNetworkMLComputeGraphClass() MLNeuralNetworkMLComputeGraphClass {
	_MLNeuralNetworkMLComputeGraphClassOnce.Do(func() {
		_MLNeuralNetworkMLComputeGraphClass = MLNeuralNetworkMLComputeGraphClass{class: objc.GetClass("MLNeuralNetworkMLComputeGraph")}
	})
	return _MLNeuralNetworkMLComputeGraphClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNeuralNetworkMLComputeGraphClass returns the class object for MLNeuralNetworkMLComputeGraph.
func GetMLNeuralNetworkMLComputeGraphClass() MLNeuralNetworkMLComputeGraphClass {
	return getMLNeuralNetworkMLComputeGraphClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNeuralNetworkMLComputeGraphClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNeuralNetworkMLComputeGraphClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNeuralNetworkMLComputeGraphClass) Alloc() MLNeuralNetworkMLComputeGraph {
	rv := objc.SendIfResponds[MLNeuralNetworkMLComputeGraph](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLNeuralNetworkMLComputeGraph.BuildGraphsForBatchSizeNumberOfClassesError]
//   - [MLNeuralNetworkMLComputeGraph.BuildInferenceGraphUpdateParamsLayersMlcTensorByNameOutputNameToLayerMapError]
//   - [MLNeuralNetworkMLComputeGraph.BuildMLComputeTensorDescriptorWithFeatureNameBatchSizeNumberOfClassesError]
//   - [MLNeuralNetworkMLComputeGraph.BuildTrainingGraphFromUpdateParamsNumberOfClassesMlcTensorByNameError]
//   - [MLNeuralNetworkMLComputeGraph.ClassifierOutputIsSigmoidOutput]
//   - [MLNeuralNetworkMLComputeGraph.SetClassifierOutputIsSigmoidOutput]
//   - [MLNeuralNetworkMLComputeGraph.CopyWeightsFromToError]
//   - [MLNeuralNetworkMLComputeGraph.CreateMultiArrayFromTensorError]
//   - [MLNeuralNetworkMLComputeGraph.Device]
//   - [MLNeuralNetworkMLComputeGraph.SetDevice]
//   - [MLNeuralNetworkMLComputeGraph.ExecutionOptions]
//   - [MLNeuralNetworkMLComputeGraph.SetExecutionOptions]
//   - [MLNeuralNetworkMLComputeGraph.FusedLayerInputName]
//   - [MLNeuralNetworkMLComputeGraph.SetFusedLayerInputName]
//   - [MLNeuralNetworkMLComputeGraph.GetBiasesForLayerNamedError]
//   - [MLNeuralNetworkMLComputeGraph.GetWeightsForLayerNamedError]
//   - [MLNeuralNetworkMLComputeGraph.Graph]
//   - [MLNeuralNetworkMLComputeGraph.SetGraph]
//   - [MLNeuralNetworkMLComputeGraph.InferenceGraph]
//   - [MLNeuralNetworkMLComputeGraph.SetInferenceGraph]
//   - [MLNeuralNetworkMLComputeGraph.InputTensorMapWithBatchSizeNumberOfClassesError]
//   - [MLNeuralNetworkMLComputeGraph.LabelTensorMapWithBatchSizeNumberOfClassesError]
//   - [MLNeuralNetworkMLComputeGraph.LayerFusedToLoss]
//   - [MLNeuralNetworkMLComputeGraph.SetLayerFusedToLoss]
//   - [MLNeuralNetworkMLComputeGraph.LayersMap]
//   - [MLNeuralNetworkMLComputeGraph.SetLayersMap]
//   - [MLNeuralNetworkMLComputeGraph.LossInputsFromUpdateParams]
//   - [MLNeuralNetworkMLComputeGraph.MlcDeviceTypeForComputeUnit]
//   - [MLNeuralNetworkMLComputeGraph.MlcInputs]
//   - [MLNeuralNetworkMLComputeGraph.SetMlcInputs]
//   - [MLNeuralNetworkMLComputeGraph.MlcLabels]
//   - [MLNeuralNetworkMLComputeGraph.SetMlcLabels]
//   - [MLNeuralNetworkMLComputeGraph.ModelDescription]
//   - [MLNeuralNetworkMLComputeGraph.SetModelDescription]
//   - [MLNeuralNetworkMLComputeGraph.OutputNameToLayerMap]
//   - [MLNeuralNetworkMLComputeGraph.SaveUpdatedWeightsToError]
//   - [MLNeuralNetworkMLComputeGraph.TrainingGraph]
//   - [MLNeuralNetworkMLComputeGraph.SetTrainingGraph]
//   - [MLNeuralNetworkMLComputeGraph.InitWithCompiledArchiveModelDescriptionBatchSizeNumberOfClassesComputeUnitsError]
type MLNeuralNetworkMLComputeGraph struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNeuralNetworkMLComputeGraphFromID constructs a [MLNeuralNetworkMLComputeGraph] from an objc.ID.
func MLNeuralNetworkMLComputeGraphFromID(id objc.ID) MLNeuralNetworkMLComputeGraph {
	return MLNeuralNetworkMLComputeGraph{objectivec.Object{ID: id}}
}

// Ensure MLNeuralNetworkMLComputeGraph implements IMLNeuralNetworkMLComputeGraph.
var _ IMLNeuralNetworkMLComputeGraph = MLNeuralNetworkMLComputeGraph{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNeuralNetworkMLComputeGraph] class.
//
// # Methods
//
//   - [IMLNeuralNetworkMLComputeGraph.BuildGraphsForBatchSizeNumberOfClassesError]
//   - [IMLNeuralNetworkMLComputeGraph.BuildInferenceGraphUpdateParamsLayersMlcTensorByNameOutputNameToLayerMapError]
//   - [IMLNeuralNetworkMLComputeGraph.BuildMLComputeTensorDescriptorWithFeatureNameBatchSizeNumberOfClassesError]
//   - [IMLNeuralNetworkMLComputeGraph.BuildTrainingGraphFromUpdateParamsNumberOfClassesMlcTensorByNameError]
//   - [IMLNeuralNetworkMLComputeGraph.ClassifierOutputIsSigmoidOutput]
//   - [IMLNeuralNetworkMLComputeGraph.SetClassifierOutputIsSigmoidOutput]
//   - [IMLNeuralNetworkMLComputeGraph.CopyWeightsFromToError]
//   - [IMLNeuralNetworkMLComputeGraph.CreateMultiArrayFromTensorError]
//   - [IMLNeuralNetworkMLComputeGraph.Device]
//   - [IMLNeuralNetworkMLComputeGraph.SetDevice]
//   - [IMLNeuralNetworkMLComputeGraph.ExecutionOptions]
//   - [IMLNeuralNetworkMLComputeGraph.SetExecutionOptions]
//   - [IMLNeuralNetworkMLComputeGraph.FusedLayerInputName]
//   - [IMLNeuralNetworkMLComputeGraph.SetFusedLayerInputName]
//   - [IMLNeuralNetworkMLComputeGraph.GetBiasesForLayerNamedError]
//   - [IMLNeuralNetworkMLComputeGraph.GetWeightsForLayerNamedError]
//   - [IMLNeuralNetworkMLComputeGraph.Graph]
//   - [IMLNeuralNetworkMLComputeGraph.SetGraph]
//   - [IMLNeuralNetworkMLComputeGraph.InferenceGraph]
//   - [IMLNeuralNetworkMLComputeGraph.SetInferenceGraph]
//   - [IMLNeuralNetworkMLComputeGraph.InputTensorMapWithBatchSizeNumberOfClassesError]
//   - [IMLNeuralNetworkMLComputeGraph.LabelTensorMapWithBatchSizeNumberOfClassesError]
//   - [IMLNeuralNetworkMLComputeGraph.LayerFusedToLoss]
//   - [IMLNeuralNetworkMLComputeGraph.SetLayerFusedToLoss]
//   - [IMLNeuralNetworkMLComputeGraph.LayersMap]
//   - [IMLNeuralNetworkMLComputeGraph.SetLayersMap]
//   - [IMLNeuralNetworkMLComputeGraph.LossInputsFromUpdateParams]
//   - [IMLNeuralNetworkMLComputeGraph.MlcDeviceTypeForComputeUnit]
//   - [IMLNeuralNetworkMLComputeGraph.MlcInputs]
//   - [IMLNeuralNetworkMLComputeGraph.SetMlcInputs]
//   - [IMLNeuralNetworkMLComputeGraph.MlcLabels]
//   - [IMLNeuralNetworkMLComputeGraph.SetMlcLabels]
//   - [IMLNeuralNetworkMLComputeGraph.ModelDescription]
//   - [IMLNeuralNetworkMLComputeGraph.SetModelDescription]
//   - [IMLNeuralNetworkMLComputeGraph.OutputNameToLayerMap]
//   - [IMLNeuralNetworkMLComputeGraph.SaveUpdatedWeightsToError]
//   - [IMLNeuralNetworkMLComputeGraph.TrainingGraph]
//   - [IMLNeuralNetworkMLComputeGraph.SetTrainingGraph]
//   - [IMLNeuralNetworkMLComputeGraph.InitWithCompiledArchiveModelDescriptionBatchSizeNumberOfClassesComputeUnitsError]
type IMLNeuralNetworkMLComputeGraph interface {
	objectivec.IObject

	// Topic: Methods

	BuildGraphsForBatchSizeNumberOfClassesError(for_ unsafe.Pointer, size uint64, classes uint64) (bool, error)
	BuildInferenceGraphUpdateParamsLayersMlcTensorByNameOutputNameToLayerMapError(graph objectivec.IObject, params unsafe.Pointer, layers unsafe.Pointer, name objectivec.IObject, map_ objectivec.IObject) (objectivec.IObject, error)
	BuildMLComputeTensorDescriptorWithFeatureNameBatchSizeNumberOfClassesError(with objectivec.IObject, name objectivec.IObject, size uint64, classes uint64) (objectivec.IObject, error)
	BuildTrainingGraphFromUpdateParamsNumberOfClassesMlcTensorByNameError(from objectivec.IObject, params unsafe.Pointer, classes uint64, name objectivec.IObject) (objectivec.IObject, error)
	ClassifierOutputIsSigmoidOutput() bool
	SetClassifierOutputIsSigmoidOutput(value bool)
	CopyWeightsFromToError(from objectivec.IObject, to unsafe.Pointer) (bool, error)
	CreateMultiArrayFromTensorError(tensor objectivec.IObject) (objectivec.IObject, error)
	Device() unsafe.Pointer
	SetDevice(value unsafe.Pointer)
	ExecutionOptions() uint64
	SetExecutionOptions(value uint64)
	FusedLayerInputName() string
	SetFusedLayerInputName(value string)
	GetBiasesForLayerNamedError(named objectivec.IObject) (objectivec.IObject, error)
	GetWeightsForLayerNamedError(named objectivec.IObject) (objectivec.IObject, error)
	Graph() unsafe.Pointer
	SetGraph(value unsafe.Pointer)
	InferenceGraph() unsafe.Pointer
	SetInferenceGraph(value unsafe.Pointer)
	InputTensorMapWithBatchSizeNumberOfClassesError(size uint64, classes uint64) (objectivec.IObject, error)
	LabelTensorMapWithBatchSizeNumberOfClassesError(size uint64, classes uint64) (objectivec.IObject, error)
	LayerFusedToLoss() bool
	SetLayerFusedToLoss(value bool)
	LayersMap() foundation.INSDictionary
	SetLayersMap(value foundation.INSDictionary)
	LossInputsFromUpdateParams(params unsafe.Pointer) objectivec.IObject
	MlcDeviceTypeForComputeUnit(unit int64) int32
	MlcInputs() foundation.INSDictionary
	SetMlcInputs(value foundation.INSDictionary)
	MlcLabels() foundation.INSDictionary
	SetMlcLabels(value foundation.INSDictionary)
	ModelDescription() publicapi.IMLModelDescription
	SetModelDescription(value publicapi.IMLModelDescription)
	OutputNameToLayerMap() foundation.INSDictionary
	SaveUpdatedWeightsToError(to unsafe.Pointer) (bool, error)
	TrainingGraph() unsafe.Pointer
	SetTrainingGraph(value unsafe.Pointer)
	InitWithCompiledArchiveModelDescriptionBatchSizeNumberOfClassesComputeUnitsError(archive unsafe.Pointer, description objectivec.IObject, size uint64, classes uint64, units int64) (MLNeuralNetworkMLComputeGraph, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNeuralNetworkMLComputeGraph) Init() MLNeuralNetworkMLComputeGraph {
	rv := objc.SendIfResponds[MLNeuralNetworkMLComputeGraph](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNeuralNetworkMLComputeGraph) Autorelease() MLNeuralNetworkMLComputeGraph {
	rv := objc.SendIfResponds[MLNeuralNetworkMLComputeGraph](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNeuralNetworkMLComputeGraph creates a new MLNeuralNetworkMLComputeGraph instance.
func NewMLNeuralNetworkMLComputeGraph() MLNeuralNetworkMLComputeGraph {
	class := getMLNeuralNetworkMLComputeGraphClass()
	rv := objc.SendIfResponds[MLNeuralNetworkMLComputeGraph](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkMLComputeGraphWithCompiledArchiveModelDescriptionBatchSizeNumberOfClassesComputeUnitsError(archive unsafe.Pointer, description objectivec.IObject, size uint64, classes uint64, units int64) (MLNeuralNetworkMLComputeGraph, error) {
	var errorPtr objc.ID
	instance := getMLNeuralNetworkMLComputeGraphClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCompiledArchive:modelDescription:batchSize:numberOfClasses:computeUnits:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkMLComputeGraph{}, &objc.UnrecognizedSelectorError{Selector: "initWithCompiledArchive:modelDescription:batchSize:numberOfClasses:computeUnits:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCompiledArchive:modelDescription:batchSize:numberOfClasses:computeUnits:error:"), archive, description, size, classes, units, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLNeuralNetworkMLComputeGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLNeuralNetworkMLComputeGraph{}, objc.ErrInitFailed
	}
	return MLNeuralNetworkMLComputeGraphFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) BuildGraphsForBatchSizeNumberOfClassesError(for_ unsafe.Pointer, size uint64, classes uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("buildGraphsFor:batchSize:numberOfClasses:error:"), for_, size, classes, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("buildGraphsFor:batchSize:numberOfClasses:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) BuildInferenceGraphUpdateParamsLayersMlcTensorByNameOutputNameToLayerMapError(graph objectivec.IObject, params unsafe.Pointer, layers unsafe.Pointer, name objectivec.IObject, map_ objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("buildInferenceGraph:updateParams:layers:mlcTensorByName:outputNameToLayerMap:error:"), graph, params, layers, name, map_, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) BuildMLComputeTensorDescriptorWithFeatureNameBatchSizeNumberOfClassesError(with objectivec.IObject, name objectivec.IObject, size uint64, classes uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("buildMLComputeTensorDescriptorWith:featureName:batchSize:numberOfClasses:error:"), with, name, size, classes, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) BuildTrainingGraphFromUpdateParamsNumberOfClassesMlcTensorByNameError(from objectivec.IObject, params unsafe.Pointer, classes uint64, name objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("buildTrainingGraphFrom:updateParams:numberOfClasses:mlcTensorByName:error:"), from, params, classes, name, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) CopyWeightsFromToError(from objectivec.IObject, to unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("copyWeightsFrom:to:error:"), from, to, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("copyWeightsFrom:to:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) CreateMultiArrayFromTensorError(tensor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("createMultiArrayFromTensor:error:"), tensor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) GetBiasesForLayerNamedError(named objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getBiasesForLayerNamed:error:"), named, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) GetWeightsForLayerNamedError(named objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("getWeightsForLayerNamed:error:"), named, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) InputTensorMapWithBatchSizeNumberOfClassesError(size uint64, classes uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputTensorMapWithBatchSize:numberOfClasses:error:"), size, classes, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) LabelTensorMapWithBatchSizeNumberOfClassesError(size uint64, classes uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("labelTensorMapWithBatchSize:numberOfClasses:error:"), size, classes, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) LossInputsFromUpdateParams(params unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("lossInputsFromUpdateParams:"), params)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) MlcDeviceTypeForComputeUnit(unit int64) int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("mlcDeviceTypeForComputeUnit:"), unit)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SaveUpdatedWeightsToError(to unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("saveUpdatedWeightsTo:error:"), to, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("saveUpdatedWeightsTo:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) InitWithCompiledArchiveModelDescriptionBatchSizeNumberOfClassesComputeUnitsError(archive unsafe.Pointer, description objectivec.IObject, size uint64, classes uint64, units int64) (MLNeuralNetworkMLComputeGraph, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithCompiledArchive:modelDescription:batchSize:numberOfClasses:computeUnits:error:"), archive, description, size, classes, units, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLNeuralNetworkMLComputeGraph{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLNeuralNetworkMLComputeGraphFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNeuralNetworkMLComputeGraphClass MLNeuralNetworkMLComputeGraphClass) GraphFromCompiledArchiveModelDescriptionBatchSizeNumberOfClassesComputeUnitsError(archive unsafe.Pointer, description objectivec.IObject, size uint64, classes uint64, units int64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNeuralNetworkMLComputeGraphClass.class), objc.Sel("graphFromCompiledArchive:modelDescription:batchSize:numberOfClasses:computeUnits:error:"), archive, description, size, classes, units, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) ClassifierOutputIsSigmoidOutput() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("classifierOutputIsSigmoidOutput"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SetClassifierOutputIsSigmoidOutput(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setClassifierOutputIsSigmoidOutput:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) Device() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("device"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SetDevice(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDevice:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) ExecutionOptions() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("executionOptions"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SetExecutionOptions(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setExecutionOptions:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) FusedLayerInputName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("fusedLayerInputName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SetFusedLayerInputName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFusedLayerInputName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) Graph() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("graph"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SetGraph(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setGraph:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) InferenceGraph() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("inferenceGraph"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SetInferenceGraph(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setInferenceGraph:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) LayerFusedToLoss() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("layerFusedToLoss"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SetLayerFusedToLoss(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLayerFusedToLoss:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) LayersMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("layersMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SetLayersMap(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLayersMap:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) MlcInputs() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("mlcInputs"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SetMlcInputs(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMlcInputs:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) MlcLabels() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("mlcLabels"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SetMlcLabels(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMlcLabels:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SetModelDescription(value publicapi.IMLModelDescription) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelDescription:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) OutputNameToLayerMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputNameToLayerMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) TrainingGraph() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("trainingGraph"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkMLComputeGraph) SetTrainingGraph(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTrainingGraph:"), value)
}
