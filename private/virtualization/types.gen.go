// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"unsafe"

	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/xpc"
)

// C struct types

// SPI: undocumented; may change or disappear between OS releases.
//
// AccessorProperties
type AccessorProperties struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ApConfiguration
type ApConfiguration struct {
	Field1 uint64
	Field2 uint32
	Field3 bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Avp
type Avp struct {
	Field1 uint32
	Field2 bool
	Field3 bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AvpBreadcrumb
type AvpBreadcrumb struct {
	Status uint32
	Data   [3]uint32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AvpHidGenericDevice
type AvpHidGenericDevice struct {
	Field1 uint16
	Field2 uint16
	Field3 uint32
	Field4 uint32
	Field5 [1]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AvpSerialNumber
type AvpSerialNumber struct {
	_serial_number [10]uint8
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AvpTouchScreen
type AvpTouchScreen struct {
	Field1 [1]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Battery
type Battery struct {
	Field1 [4]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// BifrostDevice
type BifrostDevice struct {
	Field1 [4]uint64
	Field2 uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Binary
type Binary struct {
	Field1 [3]uint64
	Field2 uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Breadcrumb
type Breadcrumb struct {
	Field1 uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Bridged
type Bridged struct {
	Field1 [3]uint64
	Field2 bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CGColorSpace
type CGColorSpace struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CGContext
type CGContext struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Coprocessor
type Coprocessor struct {
	Field1  int32
	Field2  [2]uint32
	Field3  [2]uint32
	Field4  [2]uint32
	Field5  [2]uint32
	Field6  FileDescriptor
	Field7  [3]uint32
	Field8  [3]uint64
	Field9  [3]uint64
	Field10 ApConfiguration
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoprocessorMailbox
type CoprocessorMailbox struct {
	Field1 [3]uint64
	Field2 [2]uint32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CpuEmulator
type CpuEmulator struct {
	Field1 int32
	Field2 [2]uint32
	Field3 [3]uint64
	Field4 [2]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CpuExitContextMessenger
type CpuExitContextMessenger struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CpuExitInfo
type CpuExitInfo struct {
	Cpu_index uint32
	Cpu_exit  [4]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CursorUpdate
type CursorUpdate struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CustomMmioDeviceMessenger
type CustomMmioDeviceMessenger struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CustomVirtioDeviceManager
type CustomVirtioDeviceManager struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Darwin
type Darwin struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DebugStub
type DebugStub struct {
	Field1 int32
	Field2 FileDescriptor
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Descriptor
type Descriptor struct {
	Format           DiskImageFormatRef
	Cache_mode       int32
	Parameters       [3]uint64
	Per_io_encrypted bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DeviceSpecificConfiguration
type DeviceSpecificConfiguration struct {
	Field1 [2]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DiskImageFormat
type DiskImageFormat struct {
	Field1 unsafe.Pointer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DispatchGroupSession
type DispatchGroupSession struct {
	Field1 objectivec.Object
	Field2 PendingOperation
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DispatchQueue
type DispatchQueue struct {
	_object OpaqueIdRef
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DispatchSource
type DispatchSource struct {
	_object OpaqueIdRef
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Display
type Display struct {
	Field1 [2]uint64
	Field2 uint64
	Field3 int32
	Field4 int32
	Field5 [4]uint64
	Field6 Uuid
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Element
type Element struct {
	Field1              [2]uint16
	Bytes_written       uint32
	Guest_read_buffers  GuestDescriptors
	Guest_write_buffers GuestDescriptors
	Read_buffers        IoVector
	Write_buffers       IoVector
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Event
type Event struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// FileDescriptor
type FileDescriptor struct {
	Field1 [1]uint32
	Field2 uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// FileDescriptors
type FileDescriptors struct {
	Field1 [2]uint32
	Field2 [2]uint32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// FrameUpdate
type FrameUpdate struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// FramebufferObserver
type FramebufferObserver struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GuestDescriptors
type GuestDescriptors struct {
	_elements [3]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Handle
type Handle struct {
	Field1 *byte
	Field2 uint64
	Field3 [3]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// HostOnly
type HostOnly struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// IoService
type IoService struct {
	_object uint32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// IoVector
type IoVector struct {
	_size    uint64
	_buffers [3]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// KeyboardEventTapMessenger
type KeyboardEventTapMessenger struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// KeyboardProperties
type KeyboardProperties struct {
	Device_id uint32
	Type      int64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// LinearFramebuffer
type LinearFramebuffer struct {
	Field1 [2]uint32
	Field2 uint32
	Field3 Handle
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Linux
type Linux struct {
	Field1 FileDescriptor
	Field2 [3]uint64
	Field3 FileDescriptor
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Location
type Location struct {
	X float64
	Y float64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MacM2ScalerAcceleratorDevice
type MacM2ScalerAcceleratorDevice struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MacNeuralEngineAcceleratorDevice
type MacNeuralEngineAcceleratorDevice struct {
	Field1 Path
	Field2 bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MacOs
type MacOs struct {
	Field1 [2]uint32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MacTouchIDBiometricDevice
type MacTouchIDBiometricDevice struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MacVideoToolboxAcceleratorDevice
type MacVideoToolboxAcceleratorDevice struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MachO
type MachO struct {
	Field1 FileDescriptor
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MailboxHandle
type MailboxHandle struct {
	Field1 xpc.Endpoint
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MmapedMemory
type MmapedMemory struct {
	Field1 *byte
	Field2 uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Mutex
type Mutex struct {
	_unfair_lock OSUnfairLockS
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Nat
type Nat struct {
	Field1 bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NoSecurity
type NoSecurity struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// OpaqueId
type OpaqueId struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// OutOfLineBuffer
type OutOfLineBuffer struct {
	Field1 *byte
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PanicDevice
type PanicDevice struct {
	Field1 int32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ParavirtualizedGraphics
type ParavirtualizedGraphics struct {
	Field1 bool
	Field2 bool
	Field3 bool
	Field4 uint32
	Field5 [3]uint64
	Field6 int32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PassthroughDevice
type PassthroughDevice struct {
	Field1 uint32
	Field2 PciDeviceLocation
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PciDeviceLocation
type PciDeviceLocation struct {
	Field1 uint32
	Field2 uint32
	Field3 uint32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PendingOperation
type PendingOperation struct {
	Field1 Breadcrumb
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PipePair
type PipePair struct {
	For_reading FileDescriptor
	For_writing FileDescriptor
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PluginIdentifier
type PluginIdentifier struct {
	Field1 [3]uint64
	Field2 [3]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PluginInstance
type PluginInstance struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PointingDeviceProperties
type PointingDeviceProperties struct {
	Device_id uint32
	Type      int64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PowerSourceDevice
type PowerSourceDevice struct {
	Field1 [5]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PropertyBag
type PropertyBag struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Scanout
type Scanout struct {
	Field1 [4]uint32
	Field2 Uuid
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Segment
type Segment struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SerialPort
type SerialPort struct {
	Field1 int32
	Field2 [2]uint32
	Field3 [6]uint32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Server
type Server struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ServerDelegate
type ServerDelegate struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SharedMemoryMap
type SharedMemoryMap struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SharedRamEntry
type SharedRamEntry struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SharedRamManager
type SharedRamManager struct {
	_shared_memory_map [2]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Socket
type Socket struct {
	Field1 int32
	Field2 FileDescriptor
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SocketDeviceObserverMessenger
type SocketDeviceObserverMessenger struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Synthetic
type Synthetic struct {
	Field1 float64
	Field2 int32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Touch
type Touch struct {
	Transducer_index objectivec.Object
	Phase            int32
	Location         Location
	Swipe_aim        [1]uint32
	Timestamp        float64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// UnixSocket
type UnixSocket struct {
	Field1 Path
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Usb
type Usb struct {
	Field1 uint32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// UsbTouchScreen
type UsbTouchScreen struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Uuid
type Uuid struct {
	Field1 [16]uint8
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZDisplayPresenterMessenger
type VZDisplayPresenterMessenger struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachineAccessorManagerMessenger
type VZVirtualMachineAccessorManagerMessenger struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachineAccessorMessenger
type VZVirtualMachineAccessorMessenger struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachineProperties
type VZVirtualMachineProperties struct {
	Keyboard_properties                   [3]uint64
	Multi_touch_device_id                 [2]uint32
	Pointing_device_properties            [3]uint64
	State                                 int64
	Usb_passthrough_pointing_device_count uint32
	Graphics_devices                      [3]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VariableStore
type VariableStore struct {
	Field1 [2]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VhostUser
type VhostUser struct {
	Field1 [3]uint64
	Field2 int32
	Field3 uint64
	Field4 [2]uint8
	Field5 [2]uint8
	Field6 [2]uint8
	Field7 [2]uint8
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Virtio
type Virtio struct {
	Field1 [3]uint64
	Field2 int32
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VirtioQueue
type VirtioQueue struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Vmnet
type Vmnet struct {
	Field1 [1]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VncAuthentication
type VncAuthentication struct {
	Password [3]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Wall
type Wall struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// WrappingKey
type WrappingKey struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// XPC
type XPC struct {
}

// Xpc is a type alias for XPC for use in objc.Send[T] calls.
type Xpc = XPC

// SPI: undocumented; may change or disappear between OS releases.
//
// XPCClient
type XPCClient struct {
	Field1 xpc.Endpoint
}

// XpcClient is a type alias for XPCClient for use in objc.Send[T] calls.
type XpcClient = XPCClient

// SPI: undocumented; may change or disappear between OS releases.
//
// XPCServer
type XPCServer struct {
	Field1 xpc.Connection
}

// XpcServer is a type alias for XPCServer for use in objc.Send[T] calls.
type XpcServer = XPCServer

// SPI: undocumented; may change or disappear between OS releases.
//
// CFDictionary
type CFDictionary struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// IOHIDEvent
type IOHIDEvent struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// IOHIDEventSystemClient
type IOHIDEventSystemClient struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SecKey
type SecKey struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Empty
type Empty struct {
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Long
type Long struct {
	Field1 *byte
	Field2 uint64
	Field3 objectivec.Object
	Field4 objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Rep
type Rep struct {
	Field1 int16
	Field2 int
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Repr
type Repr struct {
	Field1 [5]uint64
	Field2 bool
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
	Field1 [23]int8
	Field2 objectivec.Object
	Field3 objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Union
type Union struct {
	Field1 SerialPort
	Field2 objectivec.Object
}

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
// Path
type Path struct {
	Field1 [3]uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Sockaddr
type Sockaddr struct {
	Field1 uint8
	Field2 uint8
	Field3 [14]int8
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SockaddrStorage
type SockaddrStorage struct {
	Ss_len     uint8
	Ss_family  uint8
	__ss_pad1  [6]int8
	__ss_align int64
	__ss_pad2  [112]int8
}

// Sockaddr_storage is a type alias for SockaddrStorage for use in objc.Send[T] calls.
type Sockaddr_storage = SockaddrStorage

// SPI: undocumented; may change or disappear between OS releases.
//
// SockaddrUn
type SockaddrUn struct {
	Field1 uint8
	Field2 uint8
	Field3 [104]int8
}

// Sockaddr_un is a type alias for SockaddrUn for use in objc.Send[T] calls.
type Sockaddr_un = SockaddrUn

// SPI: undocumented; may change or disappear between OS releases.
//
// VmnetNetwork
type VmnetNetwork struct {
}

// Vmnet_network is a type alias for VmnetNetwork for use in objc.Send[T] calls.
type Vmnet_network = VmnetNetwork
