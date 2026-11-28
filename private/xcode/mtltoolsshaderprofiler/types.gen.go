// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

import (
	"github.com/tmc/apple/objectivec"
)

// C struct types

// CounterIndexInfo
type CounterIndexInfo struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
	Field4 uint64
	Field5 uint64
}

// DYMTLShaderProfilerProgramAddress
type DYMTLShaderProfilerProgramAddress struct {
	Field1 [2]uint32
	Field2 [2]uint64
}

// DYMTLShaderProfilerUSCSample
type DYMTLShaderProfilerUSCSample struct {
	Field1 uint32
	Field2 [2]uint32
}

// DebugInfo
type DebugInfo struct {
	Field1 [3]uint64
	Field2 [3]uint64
	Field3 [5]uint64
	Field4 [3]uint64
	Field5 uint32
	Field6 uint32
	Field7 uint32
	Field8 uint32
	Field9 uint32
}

// GRCPerFrameData
type GRCPerFrameData struct {
}

// LineDisassemblyInfo
type LineDisassemblyInfo struct {
	Field1 objectivec.Object
	Field2 objectivec.Object
	Field3 float64
	Field4 uint32
	Field5 uint32
	Field6 uint32
	Field7 uint32
}

// LineEntry
type LineEntry struct {
}

// OpaquePthreadMutex
type OpaquePthreadMutex struct {
	__sig    int64
	__opaque [56]int8
}

// Opaque_pthread_mutex_t is a type alias for OpaquePthreadMutex for use in objc.Send[T] calls.
type Opaque_pthread_mutex_t = OpaquePthreadMutex
