// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

// C struct types

// CLPCPackageStats
type CLPCPackageStats struct {
	Field1  int8
	Field2  uint8
	Field3  int16
	Field4  uint32
	Field5  uint16
	Field6  uint16
	Field7  uint16
	Field8  uint16
	Field9  uint16
	Field10 uint16
	Field11 uint16
	Field12 uint16
}

// ClusterDeltas
type ClusterDeltas struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
}

// ClusterEntry
type ClusterEntry struct {
	Field1 [1]uint8
}

// ClusterEntryBuilder
type ClusterEntryBuilder struct {
	Field1 FlatBufferBuilderRef
	Field2 uint32
}

// FlatBufferBuilder
type FlatBufferBuilder struct {
}

// GpuPerfStateEntry
type GpuPerfStateEntry struct {
	Field1 uint8
	Field2 uint8
}

// GpuPowerControllerStateEntry
type GpuPowerControllerStateEntry struct {
	Field1 uint8
	Field2 uint8
}

// GpuSwPerfStateEntry
type GpuSwPerfStateEntry struct {
	Field1 uint8
	Field2 uint8
}

// HighCadenceBuffer
type HighCadenceBuffer struct {
	Field1 [1]uint8
}

// HighCadenceBufferBuilder
type HighCadenceBufferBuilder struct {
	Field1 FlatBufferBuilderRef
	Field2 uint32
}

// LostPerfEntry
type LostPerfEntry struct {
	Field1 uint8
	Field2 uint8
}

// MediumCadenceBuffer
type MediumCadenceBuffer struct {
	Field1 [1]uint8
}

// MediumCadenceBufferBuilder
type MediumCadenceBufferBuilder struct {
	Field1 FlatBufferBuilderRef
	Field2 uint32
}

// QoSEntry
type QoSEntry struct {
	Field1 uint8
	Field2 int8
	Field3 int16
	Field4 uint32
}

// VMStats
type VMStats struct {
	Field1  uint32
	Field2  uint32
	Field3  uint32
	Field4  uint32
	Field5  uint32
	Field6  uint32
	Field7  uint32
	Field8  uint32
	Field9  uint32
	Field10 uint32
	Field11 uint32
	Field12 uint32
	Field13 uint32
	Field14 uint32
	Field15 uint32
	Field16 uint32
	Field17 uint32
	Field18 uint32
	Field19 uint32
}

// OSUnfairLockS
type OSUnfairLockS struct {
	_os_unfair_lock_opaque uint32
}

// Os_unfair_lock_s is a type alias for OSUnfairLockS for use in objc.Send[T] calls.
type Os_unfair_lock_s = OSUnfairLockS

// Time
type Time struct {
	Field1 int32
	Field2 int32
	Field3 int32
	Field4 int32
	Field5 int32
	Field6 int32
	Field7 int32
	Field8 int32
	Field9 int32
}
