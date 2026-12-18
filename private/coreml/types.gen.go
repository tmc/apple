// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"github.com/tmc/apple/objectivec"
)

// C struct types

// SPI: undocumented; may change or disappear between OS releases.
//
// BayesianProbitRegressionCStruct
type BayesianProbitRegressionCStruct struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CGImage
type CGImage struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// FeatureValues
type FeatureValues struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// IRProgram
type IRProgram struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// KDBoundingBox
type KDBoundingBox struct {
	Field1 [3]uint64
	Field2 uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// KDInterval
type KDInterval struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelDescriptionSpecification
type MLModelDescriptionSpecification struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelInputArchiver
type MLModelInputArchiver struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelSpecification
type MLModelSpecification struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MMappedFile
type MMappedFile struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ModelCStruct
type ModelCStruct struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MultiArrayBufferLayoutCStruct
type MultiArrayBufferLayoutCStruct struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// OpaqueVTPixelTransferSession
type OpaqueVTPixelTransferSession struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Path
type Path struct {
	Field1 [3]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Prediction
type Prediction struct {
	Field1 float64
	Field2 float64
	Field3 float64
	Field4 float64
	Field5 float64
	Field6 bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CVBuffer
type CVBuffer struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CVPixelBufferPool
type CVPixelBufferPool struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Long
type Long struct {
	__data_    *byte
	__size_    uint64
	__cap_     objectivec.Object
	__is_long_ objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Rep
type Rep struct {
	__s int16
	__l int
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SharedWeakCount
type SharedWeakCount struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Short
type Short struct {
	__data_    [23]int8
	__size_    objectivec.Object
	__is_long_ objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// E5rtAsyncEvent
type E5rtAsyncEvent struct {
}

// E5rt_async_event is a type alias for E5rtAsyncEvent for use in objc.Send[T] calls.
type E5rt_async_event = E5rtAsyncEvent

// SPI: undocumented; may change or disappear between OS releases.
//
// E5rtExecutionStream
type E5rtExecutionStream struct {
}

// E5rt_execution_stream is a type alias for E5rtExecutionStream for use in objc.Send[T] calls.
type E5rt_execution_stream = E5rtExecutionStream

// SPI: undocumented; may change or disappear between OS releases.
//
// E5rtExecutionStreamOperation
type E5rtExecutionStreamOperation struct {
}

// E5rt_execution_stream_operation is a type alias for E5rtExecutionStreamOperation for use in objc.Send[T] calls.
type E5rt_execution_stream_operation = E5rtExecutionStreamOperation

// SPI: undocumented; may change or disappear between OS releases.
//
// E5rtIOPort
type E5rtIOPort struct {
}

// E5rt_io_port is a type alias for E5rtIOPort for use in objc.Send[T] calls.
type E5rt_io_port = E5rtIOPort

// SPI: undocumented; may change or disappear between OS releases.
//
// E5rtProgramLibrary
type E5rtProgramLibrary struct {
}

// E5rt_program_library is a type alias for E5rtProgramLibrary for use in objc.Send[T] calls.
type E5rt_program_library = E5rtProgramLibrary

// SPI: undocumented; may change or disappear between OS releases.
//
// MachTimebaseInfo
type MachTimebaseInfo struct {
	Numer uint32
	Denom uint32
}

// Mach_timebase_info is a type alias for MachTimebaseInfo for use in objc.Send[T] calls.
type Mach_timebase_info = MachTimebaseInfo

// SPI: undocumented; may change or disappear between OS releases.
//
// Net
type Net struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// OpaquePthreadMutex
type OpaquePthreadMutex struct {
	__sig    int64
	__opaque [56]int8
}

// Opaque_pthread_mutex_t is a type alias for OpaquePthreadMutex for use in objc.Send[T] calls.
type Opaque_pthread_mutex_t = OpaquePthreadMutex

// SPI: undocumented; may change or disappear between OS releases.
//
// OSUnfairLockS
type OSUnfairLockS struct {
	_os_unfair_lock_opaque uint32
}

// Os_unfair_lock_s is a type alias for OSUnfairLockS for use in objc.Send[T] calls.
type Os_unfair_lock_s = OSUnfairLockS

// SPI: undocumented; may change or disappear between OS releases.
//
// SvmModel
type SvmModel struct {
	Field1  SvmParameter
	Field2  int32
	Field3  int32
	Field4  *SvmNodeRef
	Field5  **float64
	Field6  *float64
	Field7  *float64
	Field8  *float64
	Field9  *int32
	Field10 *int32
	Field11 *int32
	Field12 int32
}

// Svm_model is a type alias for SvmModel for use in objc.Send[T] calls.
type Svm_model = SvmModel

// SPI: undocumented; may change or disappear between OS releases.
//
// SvmNode
type SvmNode struct {
	Field1 int32
	Field2 float64
}

// Svm_node is a type alias for SvmNode for use in objc.Send[T] calls.
type Svm_node = SvmNode

// SPI: undocumented; may change or disappear between OS releases.
//
// SvmParameter
type SvmParameter struct {
	Field1  int32
	Field2  int32
	Field3  int32
	Field4  float64
	Field5  float64
	Field6  float64
	Field7  float64
	Field8  float64
	Field9  int32
	Field10 *int32
	Field11 *float64
	Field12 float64
	Field13 float64
	Field14 int32
	Field15 int32
}

// Svm_parameter is a type alias for SvmParameter for use in objc.Send[T] calls.
type Svm_parameter = SvmParameter

// SPI: undocumented; may change or disappear between OS releases.
//
// Vimage2espressoParam
type Vimage2espressoParam struct {
	Field1  float32
	Field2  int32
	Field3  int32
	Field4  int32
	Field5  float32
	Field6  float32
	Field7  float32
	Field8  float32
	Field9  int32
	Field10 uint32
	Field11 uint32
	Field12 uint32
	Field13 int32
	Field14 int32
	Field15 int32
}

// Vimage2espresso_param is a type alias for Vimage2espressoParam for use in objc.Send[T] calls.
type Vimage2espresso_param = Vimage2espressoParam
