// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"unsafe"
)

// C struct types

// IONotificationPort
type IONotificationPort struct {
}

// NSZone
type NSZone struct {
}

// PLTimeIntervalRange
type PLTimeIntervalRange struct {
	Field1 float64
	Field2 float64
}

// CFData
type CFData struct {
}

// CFFileDescriptor
type CFFileDescriptor struct {
}

// CFRunLoopSource
type CFRunLoopSource struct {
}

// IOHIDEvent
type IOHIDEvent struct {
}

// IOHIDEventSystemClient
type IOHIDEventSystemClient struct {
}

// IOReportSubscriptionCF
type IOReportSubscriptionCF struct {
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

// ApfsLabelPurgeableRequest
type ApfsLabelPurgeableRequest struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
	Field4 uint64
	Field5 uint64
	Field6 uint64
}

// Apfs_label_purgeable_request is a type alias for ApfsLabelPurgeableRequest for use in objc.Send[T] calls.
type Apfs_label_purgeable_request = ApfsLabelPurgeableRequest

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

// InAddr46
type InAddr46 struct {
	Field1 InAddr
	Field2 In6Addr
}

// In_addr_4_6 is a type alias for InAddr46 for use in objc.Send[T] calls.
type In_addr_4_6 = InAddr46

// JetsamPriorityInfo
type JetsamPriorityInfo struct {
	Field1 int32
	Field2 bool
	Field3 int64
}

// Jetsam_priority_info is a type alias for JetsamPriorityInfo for use in objc.Send[T] calls.
type Jetsam_priority_info = JetsamPriorityInfo

// KernEventMsg
type KernEventMsg struct {
	Field1 uint32
	Field2 uint32
	Field3 uint32
	Field4 uint32
	Field5 uint32
	Field6 uint32
	Field7 [1]uint32
}

// Kern_event_msg is a type alias for KernEventMsg for use in objc.Send[T] calls.
type Kern_event_msg = KernEventMsg

// MachTimebaseInfo
type MachTimebaseInfo struct {
	Field1 uint32
	Field2 uint32
}

// Mach_timebase_info is a type alias for MachTimebaseInfo for use in objc.Send[T] calls.
type Mach_timebase_info = MachTimebaseInfo

// NpiIfInfo
type NpiIfInfo struct {
	Field1 uint32
	Field2 uint32
	Field3 uint32
}

// Npi_if_info is a type alias for NpiIfInfo for use in objc.Send[T] calls.
type Npi_if_info = NpiIfInfo

// OSUnfairLockS
type OSUnfairLockS struct {
	_os_unfair_lock_opaque uint32
}

// Os_unfair_lock_s is a type alias for OSUnfairLockS for use in objc.Send[T] calls.
type Os_unfair_lock_s = OSUnfairLockS

// ProcessMemoryLimitInfo
type ProcessMemoryLimitInfo struct {
	Field1 int32
	Field2 bool
	Field3 bool
	Field4 bool
}

// Process_memory_limit_info is a type alias for ProcessMemoryLimitInfo for use in objc.Send[T] calls.
type Process_memory_limit_info = ProcessMemoryLimitInfo

// Sqlite3
type Sqlite3 struct {
}

// Sqlite3Stmt
type Sqlite3Stmt struct {
}

// Sqlite3_stmt is a type alias for Sqlite3Stmt for use in objc.Send[T] calls.
type Sqlite3_stmt = Sqlite3Stmt

// Timeval
type Timeval struct {
	Field1 int64
	Field2 int32
}
