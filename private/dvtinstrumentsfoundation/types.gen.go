// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/corefoundation"
)

// C struct types

// AuthorizationOpaqueRef
type AuthorizationOpaqueRef struct {
}

// CSRange
type CSRange struct {
	Field1 uint64
	Field2 uint64
}

// CSTypeRef
type CSTypeRef struct {
	_opaque_1 uint64
	_opaque_2 uint64
}

// DTNStatSourceMap
type DTNStatSourceMap struct {
	_container        corefoundation.CFDictionaryRef
	_nextSerialNumber int64
}

// DTOSLogTableLoader
type DTOSLogTableLoader struct {
}

// DTStateActionDecoder
type DTStateActionDecoder struct {
}

// DTStateActionEncoder
type DTStateActionEncoder struct {
	_state                  int32
	_tape                   OutputTape
	_pushBufferStart        *byte
	_pushBufferEnd          *byte
	_pushBufferBitOffset    uint64
	_backgroundPatternStart uint64
	_topOfStackRef          StackReference
	_background             uint8
	_stateWhenTapeRanOut    int32
	_pushBufferSizeToXmit   uint32
}

// DTTableRowDecoder
type DTTableRowDecoder struct {
}

// DTXSharedMemory
type DTXSharedMemory struct {
	// Field18 is a flexible tail. Preserve its alignment without adding storage.
	_       [0]int8
	Field1  uint64
	Field2  uint64
	Field3  uint64
	Field4  uint32
	Field5  uint32
	Field6  uint32
	Field7  uint32
	Field8  int32
	Field9  int32
	Field10 uint32
	Field11 int32
	Field12 int32
	Field13 int32
	Field14 int32
	Field15 uint32
	Field16 uint32
	Field17 uint32
}

// NSZone
type NSZone struct {
}

// OutputTape
type OutputTape struct {
	Start *uint16
	Head  *uint16
	End   *uint16
}

// SSLContext
type SSLContext struct {
}

// StackReference
type StackReference struct {
	_generation uint16
	_reference  uint16
}

// CFDictionary
type CFDictionary struct {
}

// CFHTTPMessage
type CFHTTPMessage struct {
}

// CFString
type CFString struct {
}

// NStatManager
type NStatManager struct {
}

// SCNetworkInterface
type SCNetworkInterface struct {
}

// SecTrust
type SecTrust struct {
}

// In6Addr
type In6Addr struct {
	Field1 [4]uint32
}

// In6_addr is a type alias for In6Addr for use in objc.Send[T] calls.
type In6_addr = In6Addr

// InAddr
type InAddr struct {
	Field1 uint32
}

// In_addr is a type alias for InAddr for use in objc.Send[T] calls.
type In_addr = InAddr

// KpepConfig
type KpepConfig struct {
}

// Kpep_config is a type alias for KpepConfig for use in objc.Send[T] calls.
type Kpep_config = KpepConfig

// KpepDb
type KpepDb struct {
}

// Kpep_db is a type alias for KpepDb for use in objc.Send[T] calls.
type Kpep_db = KpepDb

// KpepEvent
type KpepEvent struct {
}

// Kpep_event is a type alias for KpepEvent for use in objc.Send[T] calls.
type Kpep_event = KpepEvent

// KperfBuf
type KperfBuf struct {
}

// Kperf_buf is a type alias for KperfBuf for use in objc.Send[T] calls.
type Kperf_buf = KperfBuf

// KperfKdebugFilter
type KperfKdebugFilter struct {
}

// Kperf_kdebug_filter is a type alias for KperfKdebugFilter for use in objc.Send[T] calls.
type Kperf_kdebug_filter = KperfKdebugFilter

// KtraceFile
type KtraceFile struct {
}

// Ktrace_file is a type alias for KtraceFile for use in objc.Send[T] calls.
type Ktrace_file = KtraceFile

// KtraceSession
type KtraceSession struct {
}

// Ktrace_session is a type alias for KtraceSession for use in objc.Send[T] calls.
type Ktrace_session = KtraceSession

// MachTimebaseInfo
type MachTimebaseInfo struct {
	Field1 uint32
	Field2 uint32
}

// Mach_timebase_info is a type alias for MachTimebaseInfo for use in objc.Send[T] calls.
type Mach_timebase_info = MachTimebaseInfo

// OpaquePthreadCond
type OpaquePthreadCond struct {
	__sig    int64
	__opaque [40]int8
}

// Opaque_pthread_cond_t is a type alias for OpaquePthreadCond for use in objc.Send[T] calls.
type Opaque_pthread_cond_t = OpaquePthreadCond

// OpaquePthreadMutex
type OpaquePthreadMutex struct {
	__sig    int64
	__opaque [56]int8
}

// Opaque_pthread_mutex_t is a type alias for OpaquePthreadMutex for use in objc.Send[T] calls.
type Opaque_pthread_mutex_t = OpaquePthreadMutex

// ProcessorCPULoadInfo
type ProcessorCPULoadInfo struct {
	Field1 [4]uint32
}

// Processor_cpu_load_info is a type alias for ProcessorCPULoadInfo for use in objc.Send[T] calls.
type Processor_cpu_load_info = ProcessorCPULoadInfo

// RecursiveMutex
type RecursiveMutex struct {
	__m_ [8]uint64
}

// Recursive_mutex is a type alias for RecursiveMutex for use in objc.Send[T] calls.
type Recursive_mutex = RecursiveMutex

// SamplingContext
type SamplingContext struct {
}

// Sampling_context_t is a type alias for SamplingContext for use in objc.Send[T] calls.
type Sampling_context_t = SamplingContext

// SockaddrIn
type SockaddrIn struct {
	Field1 uint8
	Field2 uint8
	Field3 uint16
	Field4 InAddr
	Field5 [8]int8
}

// Sockaddr_in is a type alias for SockaddrIn for use in objc.Send[T] calls.
type Sockaddr_in = SockaddrIn

// SockaddrIn6
type SockaddrIn6 struct {
	Field1 uint8
	Field2 uint8
	Field3 uint16
	Field4 uint32
	Field5 In6Addr
	Field6 uint32
}

// Sockaddr_in6 is a type alias for SockaddrIn6 for use in objc.Send[T] calls.
type Sockaddr_in6 = SockaddrIn6

// VmRegionSubmapInfo64
type VmRegionSubmapInfo64 struct {
	Field1  int32
	Field2  int32
	Field3  uint32
	Field4  uint64
	Field5  uint32
	Field6  uint32
	Field7  uint32
	Field8  uint32
	Field9  uint32
	Field10 uint32
	Field11 uint16
	Field12 uint8
	Field13 uint8
	Field14 int32
	Field15 int32
	Field16 uint32
	Field17 uint16
	Field18 uint16
	Field19 uint32
	Field20 uint64
}

// Vm_region_submap_info_64 is a type alias for VmRegionSubmapInfo64 for use in objc.Send[T] calls.
type Vm_region_submap_info_64 = VmRegionSubmapInfo64
