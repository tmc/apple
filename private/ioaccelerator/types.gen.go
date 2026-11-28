// Code generated from Apple documentation for ioaccelerator. DO NOT EDIT.

package ioaccelerator

// C struct types

// IOAccelDirtyResourceCommand
type IOAccelDirtyResourceCommand struct {
}

// IOAccelKernelCommandSignalOrWaitEventArgs
type IOAccelKernelCommandSignalOrWaitEventArgs struct {
	Field1 uint32
	Field2 uint16
	Field3 uint16
	Field4 uint64
}

// IOAcceldirtyRingRO
type IOAcceldirtyRingRO struct {
}

// IOAcceldirtyRingRW
type IOAcceldirtyRingRW struct {
}

// CFRuntimeBase
type CFRuntimeBase struct {
	Field1 uint64
	Field2 uint64
}

// IOAccelDevice
type IOAccelDevice struct {
}

// IOAccelShared
type IOAccelShared struct {
	Field1  CFRuntimeBase
	Field2  IOAccelDeviceRef
	Field3  uint32
	Field4  func()
	Field5  uint64
	Field6  OSUnfairLockS
	Field7  IOAcceldirtyRingRORef
	Field8  IOAcceldirtyRingRWRef
	Field9  IOAccelDirtyResourceCommandRef
	Field10 uint32
	Field11 OSUnfairLockS
	Field12 ShmemlogList
	Field13 *uint64
}

// OSUnfairLockS
type OSUnfairLockS struct {
	Field1 uint32
}

// Os_unfair_lock_s is a type alias for OSUnfairLockS for use in objc.Send[T] calls.
type Os_unfair_lock_s = OSUnfairLockS

// SShmemlog
type SShmemlog struct {
}

// S_shmemlog_ is a type alias for SShmemlog for use in objc.Send[T] calls.
type S_shmemlog_ = SShmemlog

// ShmemlogList
type ShmemlogList struct {
	Field1 SShmemlogRef
}

// Shmemlog_list is a type alias for ShmemlogList for use in objc.Send[T] calls.
type Shmemlog_list = ShmemlogList
