// Code generated from Apple documentation for espresso. DO NOT EDIT.

package espresso

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ETTask] class.
var (
	_ETTaskClass     ETTaskClass
	_ETTaskClassOnce sync.Once
)

func getETTaskClass() ETTaskClass {
	_ETTaskClassOnce.Do(func() {
		_ETTaskClass = ETTaskClass{class: objc.GetClass("ETTask")}
	})
	return _ETTaskClass
}

// GetETTaskClass returns the class object for ETTask.
func GetETTaskClass() ETTaskClass {
	return getETTaskClass()
}

type ETTaskClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ec ETTaskClass) Class() objc.Class {
	return ec.class
}

// Alloc allocates memory for a new instance of the class.
func (ec ETTaskClass) Alloc() ETTask {
	rv := objc.SendIfResponds[ETTask](objc.ID(ec.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ETTask.DumpData]
//   - [ETTask.SetDumpData]
//   - [ETTask.Evaluate]
//   - [ETTask.Extractor]
//   - [ETTask.SetExtractor]
//   - [ETTask.FitNumberOfBatchesOutputNamesBatchCallback]
//   - [ETTask.FitNumberOfBatchesWithProgress]
//   - [ETTask.FitNumberOfEpochsOutputNamesBatchCallback]
//   - [ETTask.FitNumberOfEpochsWithProgress]
//   - [ETTask.Model]
//   - [ETTask.SetModel]
//   - [ETTask.MoveToGPUError]
//   - [ETTask.Optimizer]
//   - [ETTask.SetOptimizer]
//   - [ETTask.RunBatchesNumberOfBatchesOutputNamesBatchCallback]
//   - [ETTask.RunInferenceOutputNamesBatchCallback]
//   - [ETTask.SaveNetwork]
//   - [ETTask.SaveNetworkRevertToInferenceMode]
//   - [ETTask.InitWithModelDefOptimizerDefExtractor]
//   - [ETTask.InitWithModelDefOptimizerDefExtractorNeedWeightsInitialization]
//   - [ETTask.InitWithModelDefOptimizerDefLossConfig]
//   - [ETTask.InitWithModelDefOptimizerDefLossConfigExtractor]
type ETTask struct {
	objectivec.Object
}

// ETTaskFromID constructs a [ETTask] from an objc.ID.
func ETTaskFromID(id objc.ID) ETTask {
	return ETTask{objectivec.Object{ID: id}}
}

// Ensure ETTask implements IETTask.
var _ IETTask = ETTask{}

// An interface definition for the [ETTask] class.
//
// # Methods
//
//   - [IETTask.DumpData]
//   - [IETTask.SetDumpData]
//   - [IETTask.Evaluate]
//   - [IETTask.Extractor]
//   - [IETTask.SetExtractor]
//   - [IETTask.FitNumberOfBatchesOutputNamesBatchCallback]
//   - [IETTask.FitNumberOfBatchesWithProgress]
//   - [IETTask.FitNumberOfEpochsOutputNamesBatchCallback]
//   - [IETTask.FitNumberOfEpochsWithProgress]
//   - [IETTask.Model]
//   - [IETTask.SetModel]
//   - [IETTask.MoveToGPUError]
//   - [IETTask.Optimizer]
//   - [IETTask.SetOptimizer]
//   - [IETTask.RunBatchesNumberOfBatchesOutputNamesBatchCallback]
//   - [IETTask.RunInferenceOutputNamesBatchCallback]
//   - [IETTask.SaveNetwork]
//   - [IETTask.SaveNetworkRevertToInferenceMode]
//   - [IETTask.InitWithModelDefOptimizerDefExtractor]
//   - [IETTask.InitWithModelDefOptimizerDefExtractorNeedWeightsInitialization]
//   - [IETTask.InitWithModelDefOptimizerDefLossConfig]
//   - [IETTask.InitWithModelDefOptimizerDefLossConfigExtractor]
type IETTask interface {
	objectivec.IObject

	// Topic: Methods

	DumpData() bool
	SetDumpData(value bool)
	Evaluate(evaluate objectivec.IObject) objectivec.IObject
	Extractor() IETImageDescriptorExtractor
	SetExtractor(value IETImageDescriptorExtractor)
	FitNumberOfBatchesOutputNamesBatchCallback(fit objectivec.IObject, batches uint32, names objectivec.IObject, callback VoidHandler) bool
	FitNumberOfBatchesWithProgress(fit objectivec.IObject, batches uint32, progress VoidHandler) float32
	FitNumberOfEpochsOutputNamesBatchCallback(fit objectivec.IObject, epochs int32, names objectivec.IObject, callback VoidHandler) bool
	FitNumberOfEpochsWithProgress(fit objectivec.IObject, epochs int32, progress VoidHandler) float32
	Model() IETModelDef
	SetModel(value IETModelDef)
	MoveToGPUError(gpu int32) (bool, error)
	Optimizer() IETOptimizerDef
	SetOptimizer(value IETOptimizerDef)
	RunBatchesNumberOfBatchesOutputNamesBatchCallback(batches objectivec.IObject, batches2 uint32, names objectivec.IObject, callback VoidHandler) bool
	RunInferenceOutputNamesBatchCallback(inference objectivec.IObject, names objectivec.IObject, callback VoidHandler) bool
	SaveNetwork(network objectivec.IObject)
	SaveNetworkRevertToInferenceMode(network objectivec.IObject, mode bool)
	InitWithModelDefOptimizerDefExtractor(def objectivec.IObject, def2 objectivec.IObject, extractor objectivec.IObject) ETTask
	InitWithModelDefOptimizerDefExtractorNeedWeightsInitialization(def objectivec.IObject, def2 objectivec.IObject, extractor objectivec.IObject, initialization bool) ETTask
	InitWithModelDefOptimizerDefLossConfig(def objectivec.IObject, def2 objectivec.IObject, config objectivec.IObject) ETTask
	InitWithModelDefOptimizerDefLossConfigExtractor(def objectivec.IObject, def2 objectivec.IObject, config objectivec.IObject, extractor objectivec.IObject) ETTask
}

// Init initializes the instance.
func (e ETTask) Init() ETTask {
	rv := objc.SendIfResponds[ETTask](e.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (e ETTask) Autorelease() ETTask {
	rv := objc.SendIfResponds[ETTask](e.ID, objc.Sel("autorelease"))
	return rv
}

// NewETTask creates a new ETTask instance.
func NewETTask() ETTask {
	class := getETTaskClass()
	rv := objc.SendIfResponds[ETTask](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewETTaskWithModelDefOptimizerDefExtractor(def objectivec.IObject, def2 objectivec.IObject, extractor objectivec.IObject) ETTask {
	instance := getETTaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDef:optimizerDef:extractor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ETTask{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDef:optimizerDef:extractor:"), def, def2, extractor)
	return ETTaskFromID(rv)
}

func NewETTaskWithModelDefOptimizerDefExtractorNeedWeightsInitialization(def objectivec.IObject, def2 objectivec.IObject, extractor objectivec.IObject, initialization bool) ETTask {
	instance := getETTaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDef:optimizerDef:extractor:needWeightsInitialization:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ETTask{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDef:optimizerDef:extractor:needWeightsInitialization:"), def, def2, extractor, initialization)
	return ETTaskFromID(rv)
}

func NewETTaskWithModelDefOptimizerDefLossConfig(def objectivec.IObject, def2 objectivec.IObject, config objectivec.IObject) ETTask {
	instance := getETTaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDef:optimizerDef:lossConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ETTask{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDef:optimizerDef:lossConfig:"), def, def2, config)
	return ETTaskFromID(rv)
}

func NewETTaskWithModelDefOptimizerDefLossConfigExtractor(def objectivec.IObject, def2 objectivec.IObject, config objectivec.IObject, extractor objectivec.IObject) ETTask {
	instance := getETTaskClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithModelDef:optimizerDef:lossConfig:extractor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ETTask{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithModelDef:optimizerDef:lossConfig:extractor:"), def, def2, config, extractor)
	return ETTaskFromID(rv)
}

func (e ETTask) Evaluate(evaluate objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("evaluate:"), evaluate)
	return objectivec.Object{ID: rv}
}
func (e ETTask) FitNumberOfBatchesOutputNamesBatchCallback(fit objectivec.IObject, batches uint32, names objectivec.IObject, callback VoidHandler) bool {
	_block3, _cleanup3 := NewVoidBlock(callback)
	defer _cleanup3()
	rv := objc.SendIfResponds[bool](e.ID, objc.Sel("fit:numberOfBatches:outputNames:batchCallback:"), fit, batches, names, _block3)
	return rv
}
func (e ETTask) FitNumberOfBatchesWithProgress(fit objectivec.IObject, batches uint32, progress VoidHandler) float32 {
	_block2, _cleanup2 := NewVoidBlock(progress)
	defer _cleanup2()
	rv := objc.SendIfResponds[float32](e.ID, objc.Sel("fit:numberOfBatches:withProgress:"), fit, batches, _block2)
	return rv
}
func (e ETTask) FitNumberOfEpochsOutputNamesBatchCallback(fit objectivec.IObject, epochs int32, names objectivec.IObject, callback VoidHandler) bool {
	_block3, _cleanup3 := NewVoidBlock(callback)
	defer _cleanup3()
	rv := objc.SendIfResponds[bool](e.ID, objc.Sel("fit:numberOfEpochs:outputNames:batchCallback:"), fit, epochs, names, _block3)
	return rv
}
func (e ETTask) FitNumberOfEpochsWithProgress(fit objectivec.IObject, epochs int32, progress VoidHandler) float32 {
	_block2, _cleanup2 := NewVoidBlock(progress)
	defer _cleanup2()
	rv := objc.SendIfResponds[float32](e.ID, objc.Sel("fit:numberOfEpochs:withProgress:"), fit, epochs, _block2)
	return rv
}
func (e ETTask) MoveToGPUError(gpu int32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](e.ID, objc.Sel("moveToGPU:error:"), gpu, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("moveToGPU:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (e ETTask) RunBatchesNumberOfBatchesOutputNamesBatchCallback(batches objectivec.IObject, batches2 uint32, names objectivec.IObject, callback VoidHandler) bool {
	_block3, _cleanup3 := NewVoidBlock(callback)
	defer _cleanup3()
	rv := objc.SendIfResponds[bool](e.ID, objc.Sel("runBatches:numberOfBatches:outputNames:batchCallback:"), batches, batches2, names, _block3)
	return rv
}
func (e ETTask) RunInferenceOutputNamesBatchCallback(inference objectivec.IObject, names objectivec.IObject, callback VoidHandler) bool {
	_block2, _cleanup2 := NewVoidBlock(callback)
	defer _cleanup2()
	rv := objc.SendIfResponds[bool](e.ID, objc.Sel("runInference:outputNames:batchCallback:"), inference, names, _block2)
	return rv
}
func (e ETTask) SaveNetwork(network objectivec.IObject) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("saveNetwork:"), network)
}
func (e ETTask) SaveNetworkRevertToInferenceMode(network objectivec.IObject, mode bool) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("saveNetwork:revertToInferenceMode:"), network, mode)
}
func (e ETTask) InitWithModelDefOptimizerDefExtractor(def objectivec.IObject, def2 objectivec.IObject, extractor objectivec.IObject) ETTask {
	rv := objc.SendIfResponds[ETTask](e.ID, objc.Sel("initWithModelDef:optimizerDef:extractor:"), def, def2, extractor)
	return rv
}
func (e ETTask) InitWithModelDefOptimizerDefExtractorNeedWeightsInitialization(def objectivec.IObject, def2 objectivec.IObject, extractor objectivec.IObject, initialization bool) ETTask {
	rv := objc.SendIfResponds[ETTask](e.ID, objc.Sel("initWithModelDef:optimizerDef:extractor:needWeightsInitialization:"), def, def2, extractor, initialization)
	return rv
}
func (e ETTask) InitWithModelDefOptimizerDefLossConfig(def objectivec.IObject, def2 objectivec.IObject, config objectivec.IObject) ETTask {
	rv := objc.SendIfResponds[ETTask](e.ID, objc.Sel("initWithModelDef:optimizerDef:lossConfig:"), def, def2, config)
	return rv
}
func (e ETTask) InitWithModelDefOptimizerDefLossConfigExtractor(def objectivec.IObject, def2 objectivec.IObject, config objectivec.IObject, extractor objectivec.IObject) ETTask {
	rv := objc.SendIfResponds[ETTask](e.ID, objc.Sel("initWithModelDef:optimizerDef:lossConfig:extractor:"), def, def2, config, extractor)
	return rv
}

func (e ETTask) DumpData() bool {
	rv := objc.SendIfResponds[bool](e.ID, objc.Sel("dumpData"))
	return rv
}
func (e ETTask) SetDumpData(value bool) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setDumpData:"), value)
}
func (e ETTask) Extractor() IETImageDescriptorExtractor {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("extractor"))
	return ETImageDescriptorExtractorFromID(objc.ID(rv))
}
func (e ETTask) SetExtractor(value IETImageDescriptorExtractor) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setExtractor:"), value)
}
func (e ETTask) Model() IETModelDef {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("model"))
	return ETModelDefFromID(objc.ID(rv))
}
func (e ETTask) SetModel(value IETModelDef) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setModel:"), value)
}
func (e ETTask) Optimizer() IETOptimizerDef {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("optimizer"))
	return ETOptimizerDefFromID(objc.ID(rv))
}
func (e ETTask) SetOptimizer(value IETOptimizerDef) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setOptimizer:"), value)
}

// FitNumberOfBatchesOutputNamesBatchCallbackSync is a synchronous wrapper around [ETTask.FitNumberOfBatchesOutputNamesBatchCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (e ETTask) FitNumberOfBatchesOutputNamesBatchCallbackSync(ctx context.Context, fit objectivec.IObject, batches uint32, names objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	e.FitNumberOfBatchesOutputNamesBatchCallback(fit, batches, names, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// FitNumberOfBatchesWithProgressSync is a synchronous wrapper around [ETTask.FitNumberOfBatchesWithProgress].
// It blocks until the completion handler fires or the context is cancelled.
func (e ETTask) FitNumberOfBatchesWithProgressSync(ctx context.Context, fit objectivec.IObject, batches uint32) error {
	done := objcresult.New(func(*struct{}) {})
	e.FitNumberOfBatchesWithProgress(fit, batches, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// FitNumberOfEpochsOutputNamesBatchCallbackSync is a synchronous wrapper around [ETTask.FitNumberOfEpochsOutputNamesBatchCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (e ETTask) FitNumberOfEpochsOutputNamesBatchCallbackSync(ctx context.Context, fit objectivec.IObject, epochs int32, names objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	e.FitNumberOfEpochsOutputNamesBatchCallback(fit, epochs, names, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// FitNumberOfEpochsWithProgressSync is a synchronous wrapper around [ETTask.FitNumberOfEpochsWithProgress].
// It blocks until the completion handler fires or the context is cancelled.
func (e ETTask) FitNumberOfEpochsWithProgressSync(ctx context.Context, fit objectivec.IObject, epochs int32) error {
	done := objcresult.New(func(*struct{}) {})
	e.FitNumberOfEpochsWithProgress(fit, epochs, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RunBatchesNumberOfBatchesOutputNamesBatchCallbackSync is a synchronous wrapper around [ETTask.RunBatchesNumberOfBatchesOutputNamesBatchCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (e ETTask) RunBatchesNumberOfBatchesOutputNamesBatchCallbackSync(ctx context.Context, batches objectivec.IObject, batches2 uint32, names objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	e.RunBatchesNumberOfBatchesOutputNamesBatchCallback(batches, batches2, names, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// RunInferenceOutputNamesBatchCallbackSync is a synchronous wrapper around [ETTask.RunInferenceOutputNamesBatchCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (e ETTask) RunInferenceOutputNamesBatchCallbackSync(ctx context.Context, inference objectivec.IObject, names objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	e.RunInferenceOutputNamesBatchCallback(inference, names, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
