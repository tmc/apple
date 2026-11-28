// Code generated from Apple documentation for mtltoolsanalysisengine. DO NOT EDIT.

package mtltoolsanalysisengine

import (
	"unsafe"
)

// C struct types

// Argument
type Argument struct {
	Field1 unsafe.Pointer
	Field2 uint32
	Field3 uint32
	Field4 uint32
	Field5 uint16
	Field6 uint16
}

// CoreFunction
type CoreFunction struct {
	Field1  uint32
	Field2  uint32
	Field3  uint16
	Field4  uint16
	Field5  [1]uint64
	Field6  Argument
	Field7  [16]Argument
	Field8  uint32
	Field9  uint32
	Field10 unsafe.Pointer
	Field11 unsafe.Pointer
}

// Function
type Function struct {
	Field1  CoreFunction
	Field2  uint64
	Field3  uint64
	Field4  *uint64
	Field5  uint16
	Field6  uint16
	Field7  int32
	Field8  unsafe.Pointer
	Field9  uint32
	Field10 uint32
	Field11 uint64
	Field12 uint64
	Field13 FunctionRef
	Field14 unsafe.Pointer
}
