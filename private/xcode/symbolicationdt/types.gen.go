// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"unsafe"

	"github.com/tmc/apple/objectivec"
)

// C struct types

// CSArchitecture
type CSArchitecture struct {
	Field1 int32
	Field2 int32
}

// CSTypeRef
type CSTypeRef struct {
	Field1 uint64
	Field2 uint64
}

// DummyVMUSwiftReflectionContext
type DummyVMUSwiftReflectionContext struct {
}

// IntrospectedObjectField
type IntrospectedObjectField struct {
	Field1 *byte
	Field2 *byte
	Field3 uint64
	Field4 uint64
	Field5 uint64
}

// NSZone
type NSZone struct {
}

// VMUAutoreleasePoolPageLayout
type VMUAutoreleasePoolPageLayout struct {
	Field1 uint32
	Field2 uint32
	Field3 uint32
	Field4 uint64
	Field5 uint32
}

// VMUBlockNode
type VMUBlockNode struct {
	Field1 uint64
	Field2 objectivec.Object
	Field3 objectivec.Object
	Field4 objectivec.Object
	Field5 objectivec.Object
}

// VMUDirectedGraphEdge
type VMUDirectedGraphEdge struct {
	Field1 uint32
	Field2 uint32
	Field3 uint32
}

// VMUObjectGraphEdgeLarge
type VMUObjectGraphEdgeLarge struct {
	Field1 objectivec.Object
	Field2 objectivec.Object
	Field3 objectivec.Object
	Field4 objectivec.Object
}

// VMURange
type VMURange struct {
	Field1 uint64
	Field2 uint64
}

// VMURegionMap
type VMURegionMap struct {
	// Field9 is a flexible tail. Preserve its alignment without adding storage.
	_      [0]uint32
	Field1 VMUBlockNodeRef
	Field2 uint32
	Field3 uint64
	Field4 unsafe.Pointer
	Field5 VMURegionNodeRef
	Field6 uint32
	Field7 uint64
	Field8 uint64
}

// VMURegionNode
type VMURegionNode struct {
	Field1 objectivec.Object
	Field2 *uint32
	Field3 uint32
	Field4 uint32
	Field5 uint64
	Field6 uint64
	Field7 bool
	Field8 objectivec.Object
	Field9 VMURegionNodeRef
}

// VMUScanLocationCache
type VMUScanLocationCache struct {
	Field1 objectivec.Object
	Field2 objectivec.Object
	Field3 objectivec.Object
	Field4 objectivec.Object
}

// VMUSwiftRemoteMirrorReaderContext
type VMUSwiftRemoteMirrorReaderContext struct {
	Symbolicator               CSTypeRef
	RemoteMirrorCallbackCache  DvtVMUSwiftRemoteMirrorCallbackCache
	NeedToValidateAddressRange bool
	IsExclaveCore              bool
	ObjectIdentifier           DvtVMUObjectIdentifier
	VmuTask                    DvtVMUTask
}

// VMUVMRegionAttributeStatusData
type VMUVMRegionAttributeStatusData struct {
	Field1 objectivec.Object
	Field2 objectivec.Object
	Field3 objectivec.Object
	Field4 objectivec.Object
}

// VMUVMRegionData
type VMUVMRegionData struct {
	Field1  uint64
	Field2  uint64
	Field3  uint32
	Field4  int32
	Field5  int32
	Field6  uint32
	Field7  uint32
	Field8  uint32
	Field9  uint32
	Field10 uint32
	Field11 int32
	Field12 uint32
	Field13 uint8
	Field14 uint8
	Field15 uint8
	Field16 uint32
	Field17 uint32
	Field18 objectivec.Object
	Field19 objectivec.Object
	Field20 objectivec.Object
	Field21 objectivec.Object
	Field22 objectivec.Object
	Field23 objectivec.Object
	Field24 objectivec.Object
	Field25 objectivec.Object
	Field26 objectivec.Object
	Field27 uint64
	Field28 uint64
	Field29 uint64
	Field30 uint64
	Field31 uint64
	Field32 uint64
	Field33 uint64
}

// VMUVMRegionDataExtra
type VMUVMRegionDataExtra struct {
	Field1 uint64
	Field2 uint64
}

// VMUVMRegionExclaveFlagsData
type VMUVMRegionExclaveFlagsData struct {
	Field1 uint32
}

// VMUZoneNode
type VMUZoneNode struct {
	Field1 uint64
	Field2 objectivec.Object
	Field3 MallocIntrospectionTRef
}

// CFArray
type CFArray struct {
}

// CFDictionary
type CFDictionary struct {
}

// SFILE
type SFILE struct {
	Field1  *byte
	Field2  int32
	Field3  int32
	Field4  int16
	Field5  int16
	Field6  Sbuf
	Field7  int32
	Field8  unsafe.Pointer
	Field9  unsafe.Pointer
	Field10 unsafe.Pointer
	Field11 unsafe.Pointer
	Field12 unsafe.Pointer
	Field13 Sbuf
	Field14 SFILEXRef
	Field15 int32
	Field16 [3]uint8
	Field17 [1]uint8
	Field18 Sbuf
	Field19 int32
	Field20 int64
}

// SFILEX
type SFILEX struct {
}

// Sbuf
type Sbuf struct {
	Field1 *byte
	Field2 int32
}

// BacktraceUniquingTable
type BacktraceUniquingTable struct {
}

// Backtrace_uniquing_table is a type alias for BacktraceUniquingTable for use in objc.Send[T] calls.
type Backtrace_uniquing_table = BacktraceUniquingTable

// LibSwiftRemoteMirrorWrapper
type LibSwiftRemoteMirrorWrapper struct {
	Field1 DummyVMUSwiftReflectionContextRef
	Field2 uint64
	Field3 uint64
}

// MachMemoryInfo
type MachMemoryInfo struct {
	Field1  uint64
	Field2  uint64
	Field3  uint64
	Field4  uint64
	Field5  uint64
	Field6  uint64
	Field7  uint64
	Field8  uint64
	Field9  uint16
	Field10 uint16
	Field11 [2]uint16
	Field12 [3]uint64
	Field13 [80]int8
}

// Mach_memory_info is a type alias for MachMemoryInfo for use in objc.Send[T] calls.
type Mach_memory_info = MachMemoryInfo

// MachZoneInfoData
type MachZoneInfoData struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
	Field4 uint64
	Field5 uint64
	Field6 uint64
	Field7 uint64
	Field8 uint64
}

// Mach_zone_info_data is a type alias for MachZoneInfoData for use in objc.Send[T] calls.
type Mach_zone_info_data = MachZoneInfoData

// MachZoneName
type MachZoneName struct {
	Field1 [80]int8
}

// Mach_zone_name is a type alias for MachZoneName for use in objc.Send[T] calls.
type Mach_zone_name = MachZoneName

// MallocIntrospection
type MallocIntrospection struct {
}

// Malloc_introspection_t is a type alias for MallocIntrospection for use in objc.Send[T] calls.
type Malloc_introspection_t = MallocIntrospection

// ObjcIvar
type ObjcIvar struct {
}

// Objc_ivar is a type alias for ObjcIvar for use in objc.Send[T] calls.
type Objc_ivar = ObjcIvar

// OpaquePthreadRwlock
type OpaquePthreadRwlock struct {
	Field1 int64
	Field2 [192]int8
}

// Opaque_pthread_rwlock_t is a type alias for OpaquePthreadRwlock for use in objc.Send[T] calls.
type Opaque_pthread_rwlock_t = OpaquePthreadRwlock

// ReGuts
type ReGuts struct {
}

// Re_guts is a type alias for ReGuts for use in objc.Send[T] calls.
type Re_guts = ReGuts

// SamplingContext
type SamplingContext struct {
}

// Sampling_context_t is a type alias for SamplingContext for use in objc.Send[T] calls.
type Sampling_context_t = SamplingContext

// SwiftTypeinfo
type SwiftTypeinfo struct {
	Field1 int32
	Field2 uint32
	Field3 uint32
	Field4 uint32
	Field5 uint32
}

// Swift_typeinfo is a type alias for SwiftTypeinfo for use in objc.Send[T] calls.
type Swift_typeinfo = SwiftTypeinfo

// Timeval
type Timeval struct {
	Field1 int64
	Field2 int32
}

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

// VmRegionSubmapShortInfo64
type VmRegionSubmapShortInfo64 struct {
	Field1  int32
	Field2  int32
	Field3  uint32
	Field4  uint64
	Field5  uint32
	Field6  uint32
	Field7  uint16
	Field8  uint8
	Field9  uint8
	Field10 int32
	Field11 int32
	Field12 uint32
	Field13 uint16
	Field14 uint16
}

// Vm_region_submap_short_info_64 is a type alias for VmRegionSubmapShortInfo64 for use in objc.Send[T] calls.
type Vm_region_submap_short_info_64 = VmRegionSubmapShortInfo64

// VmuBacktraceUniquingTable
type VmuBacktraceUniquingTable struct {
	Field1  unsafe.Pointer
	Field2  uint64
	Field3  uint64
	Field4  uint64
	Field5  uint64
	Field6  uint32
	Field7  int32
	Field8  uint32
	Field9  uint32
	Field10 uint32
	Field11 OpaquePthreadRwlock
}

// Vmu_backtrace_uniquing_table_t is a type alias for VmuBacktraceUniquingTable for use in objc.Send[T] calls.
type Vmu_backtrace_uniquing_table_t = VmuBacktraceUniquingTable
