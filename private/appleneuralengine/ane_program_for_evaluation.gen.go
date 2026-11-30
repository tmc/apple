// Code generated from Apple documentation for appleneuralengine. DO NOT EDIT.

package appleneuralengine

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ANEProgramForEvaluation] class.
var (
	_ANEProgramForEvaluationClass     ANEProgramForEvaluationClass
	_ANEProgramForEvaluationClassOnce sync.Once
)

func getANEProgramForEvaluationClass() ANEProgramForEvaluationClass {
	_ANEProgramForEvaluationClassOnce.Do(func() {
		_ANEProgramForEvaluationClass = ANEProgramForEvaluationClass{class: objc.GetClass("_ANEProgramForEvaluation")}
	})
	return _ANEProgramForEvaluationClass
}

// GetANEProgramForEvaluationClass returns the class object for _ANEProgramForEvaluation.
func GetANEProgramForEvaluationClass() ANEProgramForEvaluationClass {
	return getANEProgramForEvaluationClass()
}

type ANEProgramForEvaluationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac ANEProgramForEvaluationClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac ANEProgramForEvaluationClass) Alloc() ANEProgramForEvaluation {
	rv := objc.SendIfResponds[ANEProgramForEvaluation](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ANEProgramForEvaluation.Controller]
//   - [ANEProgramForEvaluation.CurrentAsyncRequestsInFlight]
//   - [ANEProgramForEvaluation.SetCurrentAsyncRequestsInFlight]
//   - [ANEProgramForEvaluation.IntermediateBufferHandle]
//   - [ANEProgramForEvaluation.SetIntermediateBufferHandle]
//   - [ANEProgramForEvaluation.ProcessInputBuffersModelOptionsError]
//   - [ANEProgramForEvaluation.ProcessOutputSetModelOptionsError]
//   - [ANEProgramForEvaluation.ProcessRequestModelQosQIndexModelStringIDOptionsReturnValueError]
//   - [ANEProgramForEvaluation.ProcessSessionHintOptionsReportError]
//   - [ANEProgramForEvaluation.ProgramHandle]
//   - [ANEProgramForEvaluation.SetProgramHandle]
//   - [ANEProgramForEvaluation.ProgramInferenceOtherErrorForMessageModelMethodName]
//   - [ANEProgramForEvaluation.QueueDepth]
//   - [ANEProgramForEvaluation.RequestsInFlight]
//   - [ANEProgramForEvaluation.DeviceController]
//   - [ANEProgramForEvaluation.MapMutableWeightsBufferDirectForProcedureBufferIDBufferSizeError]
//   - [ANEProgramForEvaluation.UnmapMutableWeightsBufferDirectForProcedureBufferID]
//   - [ANEProgramForEvaluation.InitWithControllerIntermediateBufferHandleQueueDepth]
type ANEProgramForEvaluation struct {
	objectivec.Object
}

// ANEProgramForEvaluationFromID constructs a [ANEProgramForEvaluation] from an objc.ID.
func ANEProgramForEvaluationFromID(id objc.ID) ANEProgramForEvaluation {
	return ANEProgramForEvaluation{objectivec.Object{ID: id}}
}

// Ensure ANEProgramForEvaluation implements IANEProgramForEvaluation.
var _ IANEProgramForEvaluation = ANEProgramForEvaluation{}

// An interface definition for the [ANEProgramForEvaluation] class.
//
// # Methods
//
//   - [IANEProgramForEvaluation.Controller]
//   - [IANEProgramForEvaluation.CurrentAsyncRequestsInFlight]
//   - [IANEProgramForEvaluation.SetCurrentAsyncRequestsInFlight]
//   - [IANEProgramForEvaluation.IntermediateBufferHandle]
//   - [IANEProgramForEvaluation.SetIntermediateBufferHandle]
//   - [IANEProgramForEvaluation.ProcessInputBuffersModelOptionsError]
//   - [IANEProgramForEvaluation.ProcessOutputSetModelOptionsError]
//   - [IANEProgramForEvaluation.ProcessRequestModelQosQIndexModelStringIDOptionsReturnValueError]
//   - [IANEProgramForEvaluation.ProcessSessionHintOptionsReportError]
//   - [IANEProgramForEvaluation.ProgramHandle]
//   - [IANEProgramForEvaluation.SetProgramHandle]
//   - [IANEProgramForEvaluation.ProgramInferenceOtherErrorForMessageModelMethodName]
//   - [IANEProgramForEvaluation.QueueDepth]
//   - [IANEProgramForEvaluation.RequestsInFlight]
//   - [IANEProgramForEvaluation.DeviceController]
//   - [IANEProgramForEvaluation.MapMutableWeightsBufferDirectForProcedureBufferIDBufferSizeError]
//   - [IANEProgramForEvaluation.UnmapMutableWeightsBufferDirectForProcedureBufferID]
//   - [IANEProgramForEvaluation.InitWithControllerIntermediateBufferHandleQueueDepth]
type IANEProgramForEvaluation interface {
	objectivec.IObject

	// Topic: Methods

	Controller() IANEDeviceController
	CurrentAsyncRequestsInFlight() int64
	SetCurrentAsyncRequestsInFlight(value int64)
	IntermediateBufferHandle() uint64
	SetIntermediateBufferHandle(value uint64)
	ProcessInputBuffersModelOptionsError(buffers objectivec.IObject, model objectivec.IObject, options objectivec.IObject) (bool, error)
	ProcessOutputSetModelOptionsError(set objectivec.IObject, model objectivec.IObject, options objectivec.IObject) (bool, error)
	ProcessRequestModelQosQIndexModelStringIDOptionsReturnValueError(request objectivec.IObject, model objectivec.IObject, qos uint32, index uint64, id uint64, options objectivec.IObject, value *uint32) (bool, error)
	ProcessSessionHintOptionsReportError(hint objectivec.IObject, options objectivec.IObject, report objectivec.IObject) (bool, error)
	ProgramHandle() uint64
	SetProgramHandle(value uint64)
	ProgramInferenceOtherErrorForMessageModelMethodName(message *ANENotificationMessageStruct, model objectivec.IObject, name objectivec.IObject) objectivec.IObject
	QueueDepth() int8
	RequestsInFlight() objectivec.Object
	DeviceController() objectivec.IObject
	MapMutableWeightsBufferDirectForProcedureBufferIDBufferSizeError(procedure objectivec.IObject, id uint64, buffer unsafe.Pointer) (uint64, error)
	UnmapMutableWeightsBufferDirectForProcedureBufferID(procedure objectivec.IObject, id uint64) bool
	InitWithControllerIntermediateBufferHandleQueueDepth(controller objectivec.IObject, handle uint64, depth int8) ANEProgramForEvaluation
}

// Init initializes the instance.
func (a ANEProgramForEvaluation) Init() ANEProgramForEvaluation {
	rv := objc.SendIfResponds[ANEProgramForEvaluation](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a ANEProgramForEvaluation) Autorelease() ANEProgramForEvaluation {
	rv := objc.SendIfResponds[ANEProgramForEvaluation](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewANEProgramForEvaluation creates a new ANEProgramForEvaluation instance.
func NewANEProgramForEvaluation() ANEProgramForEvaluation {
	class := getANEProgramForEvaluationClass()
	rv := objc.SendIfResponds[ANEProgramForEvaluation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewANEProgramForEvaluationWithControllerIntermediateBufferHandleQueueDepth(controller objectivec.IObject, handle uint64, depth int8) ANEProgramForEvaluation {
	instance := getANEProgramForEvaluationClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithController:intermediateBufferHandle:queueDepth:"), controller, handle, depth)
	return ANEProgramForEvaluationFromID(rv)
}

func (a ANEProgramForEvaluation) ProcessInputBuffersModelOptionsError(buffers objectivec.IObject, model objectivec.IObject, options objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("processInputBuffers:model:options:error:"), buffers, model, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("processInputBuffers:model:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (a ANEProgramForEvaluation) ProcessOutputSetModelOptionsError(set objectivec.IObject, model objectivec.IObject, options objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("processOutputSet:model:options:error:"), set, model, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("processOutputSet:model:options:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (a ANEProgramForEvaluation) ProcessRequestModelQosQIndexModelStringIDOptionsReturnValueError(request objectivec.IObject, model objectivec.IObject, qos uint32, index uint64, id uint64, options objectivec.IObject, value *uint32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("processRequest:model:qos:qIndex:modelStringID:options:returnValue:error:"), request, model, qos, index, id, options, unsafe.Pointer(value), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("processRequest:model:qos:qIndex:modelStringID:options:returnValue:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (a ANEProgramForEvaluation) ProcessSessionHintOptionsReportError(hint objectivec.IObject, options objectivec.IObject, report objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("processSessionHint:options:report:error:"), hint, options, report, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("processSessionHint:options:report:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (a ANEProgramForEvaluation) ProgramInferenceOtherErrorForMessageModelMethodName(message *ANENotificationMessageStruct, model objectivec.IObject, name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("programInferenceOtherErrorForMessage:model:methodName:"), unsafe.Pointer(message), model, name)
	return objectivec.Object{ID: rv}
}
func (a ANEProgramForEvaluation) DeviceController() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("deviceController"))
	return objectivec.Object{ID: rv}
}
func (a ANEProgramForEvaluation) MapMutableWeightsBufferDirectForProcedureBufferIDBufferSizeError(procedure objectivec.IObject, id uint64, buffer unsafe.Pointer) (uint64, error) {
	var size uint64
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("mapMutableWeightsBufferDirectForProcedure:bufferID:buffer:size:error:"), procedure, id, buffer, unsafe.Pointer(&size), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return 0, errors.New("mapMutableWeightsBufferDirectForProcedure:bufferID:buffer:size:error: returned NO with nil NSError")
	}
	return size, nil
}
func (a ANEProgramForEvaluation) UnmapMutableWeightsBufferDirectForProcedureBufferID(procedure objectivec.IObject, id uint64) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("unmapMutableWeightsBufferDirectForProcedure:bufferID:"), procedure, id)
	return rv
}
func (a ANEProgramForEvaluation) InitWithControllerIntermediateBufferHandleQueueDepth(controller objectivec.IObject, handle uint64, depth int8) ANEProgramForEvaluation {
	rv := objc.SendIfResponds[ANEProgramForEvaluation](a.ID, objc.Sel("initWithController:intermediateBufferHandle:queueDepth:"), controller, handle, depth)
	return rv
}

func (_ANEProgramForEvaluationClass ANEProgramForEvaluationClass) ProgramWithControllerIntermediateBufferHandleQueueDepth(controller objectivec.IObject, handle uint64, depth int8) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEProgramForEvaluationClass.class), objc.Sel("programWithController:intermediateBufferHandle:queueDepth:"), controller, handle, depth)
	return objectivec.Object{ID: rv}
}
func (_ANEProgramForEvaluationClass ANEProgramForEvaluationClass) ProgramWithHandleIntermediateBufferHandleQueueDepth(handle uint64, handle2 uint64, depth int8) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEProgramForEvaluationClass.class), objc.Sel("programWithHandle:intermediateBufferHandle:queueDepth:"), handle, handle2, depth)
	return objectivec.Object{ID: rv}
}

func (a ANEProgramForEvaluation) Controller() IANEDeviceController {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("controller"))
	return ANEDeviceControllerFromID(objc.ID(rv))
}
func (a ANEProgramForEvaluation) CurrentAsyncRequestsInFlight() int64 {
	rv := objc.SendIfResponds[int64](a.ID, objc.Sel("currentAsyncRequestsInFlight"))
	return rv
}
func (a ANEProgramForEvaluation) SetCurrentAsyncRequestsInFlight(value int64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setCurrentAsyncRequestsInFlight:"), value)
}
func (a ANEProgramForEvaluation) IntermediateBufferHandle() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("intermediateBufferHandle"))
	return rv
}
func (a ANEProgramForEvaluation) SetIntermediateBufferHandle(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setIntermediateBufferHandle:"), value)
}
func (a ANEProgramForEvaluation) ProgramHandle() uint64 {
	rv := objc.SendIfResponds[uint64](a.ID, objc.Sel("programHandle"))
	return rv
}
func (a ANEProgramForEvaluation) SetProgramHandle(value uint64) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("setProgramHandle:"), value)
}
func (a ANEProgramForEvaluation) QueueDepth() int8 {
	rv := objc.SendIfResponds[int8](a.ID, objc.Sel("queueDepth"))
	return rv
}
func (a ANEProgramForEvaluation) RequestsInFlight() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("requestsInFlight"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
