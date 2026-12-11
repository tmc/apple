// Code generated from Apple documentation for kernel. DO NOT EDIT.

package kernel

import (
	"unsafe"

	"github.com/tmc/apple/objc"
)

// C struct types

// AVCCommandHandlerInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/avccommandhandlerinfo
type AVCCommandHandlerInfo struct {
}

// AVCSubunitInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/avcsubunitinfo
type AVCSubunitInfo struct {
	Create unsafe.Pointer
	Free   unsafe.Pointer
	Init   unsafe.Pointer
}

// FndrExtendedDirInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/fndrextendeddirinfo
type FndrExtendedDirInfo struct {
	Document_id       U_int32_t
	Date_added        U_int32_t
	Extended_flags    U_int16_t
	Reserved3         U_int16_t
	Write_gen_counter U_int32_t
}

// FndrExtendedFileInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/fndrextendedfileinfo
type FndrExtendedFileInfo struct {
	Document_id       U_int32_t
	Date_added        U_int32_t
	Extended_flags    U_int16_t
	Reserved2         U_int16_t
	Write_gen_counter U_int32_t
}

// IOACPIAddressSpaceDescriptor
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ioacpiaddressspacedescriptor
type IOACPIAddressSpaceDescriptor struct {
	ResourceType      uint32
	GeneralFlags      uint32
	TypeSpecificFlags uint32
	Reserved1         uint32
	Granularity       uint64
	MinAddressRange   uint64
	MaxAddressRange   uint64
	TranslationOffset uint64
	AddressLength     uint64
	Reserved2         uint64
	Reserved3         uint64
	Reserved4         uint64
}

// IOATACommand
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ioatacommand
type IOATACommand struct {
	Free unsafe.Pointer
	Init unsafe.Pointer
}

// IOATAReg16
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ioatareg16
type IOATAReg16 struct {
}

// IOATAReg32
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ioatareg32
type IOATAReg32 struct {
}

// IOATAReg8
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ioatareg8
type IOATAReg8 struct {
}

// IOAddressSegment
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ioaddresssegment
type IOAddressSegment struct {
	Address uint64
	Length  uint64
}

// IODMACommandSpecification
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iodmacommandspecification
type IODMACommandSpecification struct {
	Options        uint64
	MaxAddressBits uint64
	_resv          [16]uint64
}

// IOExternalMethodArguments
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ioexternalmethodarguments
type IOExternalMethodArguments struct {
	ScalarInput                   *uint64
	Version                       uint32
	ScalarOutput                  *uint64
	StructureInput                unsafe.Pointer
	StructureOutputDescriptorSize uint32
	StructureInputSize            uint32
	AsyncReference                *Io_user_reference_t
	Selector                      uint32
	StructureInputDescriptor      *IOMemoryDescriptor
	StructureOutput               unsafe.Pointer
	StructureOutputDescriptor     *IOMemoryDescriptor
	ScalarInputCount              uint32
	AsyncWakePort                 uint32
	StructureVariableOutputData   **OSObject
	StructureOutputSize           uint32
	AsyncReferenceCount           uint32
	ScalarOutputCount             uint32
}

// IOFWAsyncPHYCommand - Send an async PHY packet
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iofwasyncphycommand
type IOFWAsyncPHYCommand struct {
	Complete unsafe.Pointer
	Execute  unsafe.Pointer
	Free     unsafe.Pointer
	Reinit   unsafe.Pointer
}

// IOFWIsochChannel
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iofwisochchannel
type IOFWIsochChannel struct {
	Free  unsafe.Pointer
	Init  unsafe.Pointer
	Start unsafe.Pointer
	Stop  unsafe.Pointer
}

// IOFireWireAVCAsynchronousCommand
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iofirewireavcasynchronouscommand
type IOFireWireAVCAsynchronousCommand struct {
	Cancel unsafe.Pointer
	Free   unsafe.Pointer
	Init   unsafe.Pointer
	Reinit unsafe.Pointer
	Submit unsafe.Pointer
}

// IOFireWireBus - IOFireWireBus is a public class the provides access to general FireWire functionality...
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iofirewirebus
type IOFireWireBus struct {
}

// IOFireWireMultiIsochReceivePacket
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iofirewiremultiisochreceivepacket
type IOFireWireMultiIsochReceivePacket struct {
	Create unsafe.Pointer
	Free   unsafe.Pointer
	Init   unsafe.Pointer
}

// IOFireWireSBP2ORB - Represents an SBP2 normal command ORB. Supplies the APIs for configuring normal command ORBs. This includes setting the command block and writing the page tables for I/O. The ORBs are executed using the submitORB method in IOFireWireSBP2Login.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iofirewiresbp2orb
type IOFireWireSBP2ORB struct {
	Free    unsafe.Pointer
	Release unsafe.Pointer // Primary implementation of the release mechanism.

}

// IOFramebuffer - The base class for graphics devices to be made available as part of the desktop.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ioframebuffer
type IOFramebuffer struct {
	Reserved   unsafe.Pointer
	Attach     unsafe.Pointer
	Close      unsafe.Pointer
	Free       unsafe.Pointer
	Initialize unsafe.Pointer
	Message    unsafe.Pointer
	Open       unsafe.Pointer
	Start      unsafe.Pointer
	Stop       unsafe.Pointer
	Terminate  unsafe.Pointer
}

// IOHIDEventService - IOService represents an device or OS service in IOKit and DriverKit.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iohideventservice
type IOHIDEventService struct {
	Free    unsafe.Pointer
	Close   unsafe.Pointer
	Init    unsafe.Pointer
	Message unsafe.Pointer
	Open    unsafe.Pointer
	Start   unsafe.Pointer
	Stop    unsafe.Pointer
}

// IOInterruptDispatchSourcePayload
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iointerruptdispatchsourcepayload
type IOInterruptDispatchSourcePayload struct {
	Time  uint64
	Count uint64
}

// IOMemoryDescriptor - An abstract base class that defines common methods for describing physical or virtual memory.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iomemorydescriptor
type IOMemoryDescriptor struct {
	Free       unsafe.Pointer // Performs any final cleanup for the memory descriptor object.
	Reserved   unsafe.Pointer
	Map        unsafe.Pointer // Maps an IOMemoryDescriptor into the kernel map.
	Complete   unsafe.Pointer // Complete processing of the memory after an I/O transfer finishes.
	Initialize unsafe.Pointer
	Prepare    unsafe.Pointer // Prepare the memory for an I/O transfer.
	Redirect   unsafe.Pointer
}

// IONDRVControlParameters
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iondrvcontrolparameters
type IONDRVControlParameters struct {
	__reservedA [26]uint8
	Code        uint16
	Params      unsafe.Pointer
	__reservedB [18]uint8
}

// IONVRAMDescriptor
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ionvramdescriptor
type IONVRAMDescriptor struct {
	bitfield0 uint64
}

// Format returns the Format bitfield.
func (s *IONVRAMDescriptor) Format() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 4) - 1)
}

// SetFormat updates the Format bitfield.
func (s *IONVRAMDescriptor) SetFormat(v uint64) {
	const mask uint64 = (1 << 4) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Marker returns the Marker bitfield.
func (s *IONVRAMDescriptor) Marker() uint64 {
	return (s.bitfield0 >> 4) & ((1 << 1) - 1)
}

// SetMarker updates the Marker bitfield.
func (s *IONVRAMDescriptor) SetMarker(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 4)) | ((v & mask) << 4)
}

// BridgeCount returns the BridgeCount bitfield.
func (s *IONVRAMDescriptor) BridgeCount() uint64 {
	return (s.bitfield0 >> 5) & ((1 << 3) - 1)
}

// SetBridgeCount updates the BridgeCount bitfield.
func (s *IONVRAMDescriptor) SetBridgeCount(v uint64) {
	const mask uint64 = (1 << 3) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 5)) | ((v & mask) << 5)
}

// BusNum returns the BusNum bitfield.
func (s *IONVRAMDescriptor) BusNum() uint64 {
	return (s.bitfield0 >> 8) & ((1 << 2) - 1)
}

// SetBusNum updates the BusNum bitfield.
func (s *IONVRAMDescriptor) SetBusNum(v uint64) {
	const mask uint64 = (1 << 2) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 8)) | ((v & mask) << 8)
}

// BridgeDevices returns the BridgeDevices bitfield.
func (s *IONVRAMDescriptor) BridgeDevices() uint64 {
	return (s.bitfield0 >> 10) & ((1 << 30) - 1)
}

// SetBridgeDevices updates the BridgeDevices bitfield.
func (s *IONVRAMDescriptor) SetBridgeDevices(v uint64) {
	const mask uint64 = (1 << 30) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 10)) | ((v & mask) << 10)
}

// FunctionNum returns the FunctionNum bitfield.
func (s *IONVRAMDescriptor) FunctionNum() uint64 {
	return (s.bitfield0 >> 40) & ((1 << 3) - 1)
}

// SetFunctionNum updates the FunctionNum bitfield.
func (s *IONVRAMDescriptor) SetFunctionNum(v uint64) {
	const mask uint64 = (1 << 3) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 40)) | ((v & mask) << 40)
}

// DeviceNum returns the DeviceNum bitfield.
func (s *IONVRAMDescriptor) DeviceNum() uint64 {
	return (s.bitfield0 >> 43) & ((1 << 5) - 1)
}

// SetDeviceNum updates the DeviceNum bitfield.
func (s *IONVRAMDescriptor) SetDeviceNum(v uint64) {
	const mask uint64 = (1 << 5) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 43)) | ((v & mask) << 43)
}

// IONotifier - An abstract base class defining common methods for controlling a notification request.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ionotifier
type IONotifier struct {
	Disable unsafe.Pointer // Disables the notification request.
	Enable  unsafe.Pointer // Sets the enable state of the notification request.
	Remove  unsafe.Pointer // Removes the notification request and releases it.

}

// IOPCIPhysicalAddress
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iopciphysicaladdress
type IOPCIPhysicalAddress struct {
	PhysHi   [1]uint32
	PhysLo   uint32
	PhysMid  uint32
	LengthLo uint32
	LengthHi uint32
}

// IORPCMessageErrorReturn
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iorpcmessageerrorreturn
type IORPCMessageErrorReturn struct {
	Mach    IORPCMessageMach
	Content IORPCMessageErrorReturnContent
}

// IORegistryEntry - The base class for all objects in the registry.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ioregistryentry
type IORegistryEntry struct {
	Reserved   unsafe.Pointer
	Free       unsafe.Pointer // Standard free method for all IORegistryEntry subclasses.
	Init       unsafe.Pointer
	Initialize unsafe.Pointer
}

// IORegistryIterator - An iterator over the registry.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ioregistryiterator
type IORegistryIterator struct {
	Free  unsafe.Pointer
	Reset unsafe.Pointer // Exits all levels of recursion, restoring the iterator to its state at creation.

}

// IOService - The base class for most I/O Kit families, devices, and drivers.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ioservice
type IOService struct {
	Reserved         unsafe.Pointer
	Start            unsafe.Pointer // During an IOService object's instantiation, starts the IOService object that has been selected to run on the provider.
	Stop             unsafe.Pointer // During an IOService termination, the stop method is called in its clients before they are detached & it is destroyed.
	Free             unsafe.Pointer // Frees data structures that were allocated when power management was initialized on this service.
	Init             unsafe.Pointer
	Attach           unsafe.Pointer // Attaches an IOService client to a provider in the I/O Registry.
	Close            unsafe.Pointer // Releases active access to a provider.
	Command_received unsafe.Pointer
	Detach           unsafe.Pointer // Detaches an IOService client from a provider in the I/O Registry.
	Finalize         unsafe.Pointer // Finalizes the destruction of an IOService object.
	Message          unsafe.Pointer // Receives a generic message delivered from an attached provider.
	Open             unsafe.Pointer // Requests active access to a provider.
	Probe            unsafe.Pointer // During an IOService object's instantiation, probes a matched service to see if it can be used.
	Terminate        unsafe.Pointer // Makes an IOService object inactive and begins its destruction.

}

// IOServiceInterestContent64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ioserviceinterestcontent64
type IOServiceInterestContent64 struct {
	MessageType     Natural_t
	MessageArgument [1]Io_user_reference_t
}

// IOTrackingCallSiteInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iotrackingcallsiteinfo
type IOTrackingCallSiteInfo struct {
	Count      uint32
	AddressPID int32
	Address    Mach_vm_address_t
	Size       [2]Mach_vm_size_t
	BtPID      int32
	Bt         [2][16]Mach_vm_address_t
}

// IOUSB30HubPortStatusExt - A structure that represents an extension to the USB 3.0 hub port status.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iousb30hubportstatusext
type IOUSB30HubPortStatusExt struct {
	WPortStatus     uint16 // The port status field bits.
	WPortChange     uint16 // The port status change bits.
	DwExtPortStatus uint32 // The extended port status bits.

}

// IOUSBStandardEndpointDescriptors - A container for descriptors for a single endpoint.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iousbstandardendpointdescriptors
type IOUSBStandardEndpointDescriptors struct {
	BcdUSB                 uint16                                                    // A binary-coded decimal value that indicates the USB version that the device supports.
	Descriptor             IOUSBEndpointDescriptor                                   // A valid endpoint descriptor.
	SsCompanionDescriptor  IOUSBSuperSpeedEndpointCompanionDescriptor                // The companion descriptor for SuperSpeed devices.
	SspCompanionDescriptor IOUSBSuperSpeedPlusIsochronousEndpointCompanionDescriptor // The companion descriptor for SuperSpeedPlus devices.

}

// IOUserClientMethodArguments
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iouserclientmethodarguments
type IOUserClientMethodArguments struct {
	Version                    uint64
	Selector                   uint64
	Completion                 *OSAction
	ScalarInput                *uint64
	ScalarInputCount           uint32
	StructureInput             *OSData
	StructureInputDescriptor   *IOMemoryDescriptor
	ScalarOutput               *uint64
	ScalarOutputCount          uint32
	StructureOutput            *OSData
	StructureOutputDescriptor  *IOMemoryDescriptor
	StructureOutputMaximumSize uint64
	__reserved                 [30]uint64
}

// IOUserClientMethodDispatch
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iouserclientmethoddispatch
type IOUserClientMethodDispatch struct {
	Function                 unsafe.Pointer
	CheckCompletionExists    uint32
	CheckScalarInputCount    uint32
	CheckStructureInputSize  uint32
	CheckScalarOutputCount   uint32
	CheckStructureOutputSize uint32
}

// Key
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/key
type Key struct {
	_value    uint64
	_modified bool
}

// KeyAttribute
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/keyattribute
type KeyAttribute struct {
	_flags uint32
}

// OSAction
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osaction
type OSAction struct {
	Free unsafe.Pointer // Performs any final cleanup for the action object.

}

// OSArray - OSArray provides an indexed store of objects.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osarray
type OSArray struct {
	Free      unsafe.Pointer // Deallocates or releases any resources used by the OSArray instance.
	Merge     unsafe.Pointer // Appends the contents of an array onto the receiving array.
	Serialize unsafe.Pointer // Archives the receiver into the provided OSSerialize object.

}

// OSBoolean - OSBoolean wraps a boolean value in a C++ object for use in Libkern collections.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osboolean
type OSBoolean struct {
	Free       unsafe.Pointer // Overridden to prevent deallocation of the shared global instances.
	Initialize unsafe.Pointer
	Serialize  unsafe.Pointer // Archives the receiver into the provided OSSerialize object.

}

// OSClassDescription
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osclassdescription
type OSClassDescription struct {
	DescriptionSize         uint32
	Name                    [96]int8
	SuperName               [96]int8
	MethodOptionsSize       uint32
	MethodOptionsOffset     uint32
	MetaMethodOptionsSize   uint32
	MetaMethodOptionsOffset uint32
	QueueNamesSize          uint32
	QueueNamesOffset        uint32
	MethodNamesSize         uint32
	MethodNamesOffset       uint32
	MetaMethodNamesSize     uint32
	MetaMethodNamesOffset   uint32
	Flags                   uint64
	Resv1                   [8]uint64
}

// OSCollection - The abstract superclass for Libkern collections.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/oscollection
type OSCollection struct {
	Init unsafe.Pointer // Initializes the OSCollection object.

}

// OSCollectionIterator
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/oscollectioniterator
type OSCollectionIterator struct {
	Free  unsafe.Pointer // Releases or deallocates any resources used by the OSCollectionIterator object.
	Reset unsafe.Pointer // Resets the iterator to the beginning of the collection, as if it had just been created.

}

// OSData - OSData wraps an array of bytes in a C++ object for use in Libkern collections.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osdata
type OSData struct {
	Free      unsafe.Pointer // Deallocates or releases any resources used by the OSDictionary instance.
	Serialize unsafe.Pointer // Archives the receiver into the provided OSSerialize object.

}

// OSDictionary - OSDictionary provides an associative store using strings for keys.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osdictionary
type OSDictionary struct {
	Free      unsafe.Pointer // Deallocates or releases any resources used by the OSDictionary instance.
	Merge     unsafe.Pointer // Merges the contents of a dictionary into the receiver.
	Serialize unsafe.Pointer // Archives the receiver into the provided OSSerialize object.

}

// OSIterator - The abstract superclass for Libkern iterators.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ositerator
type OSIterator struct {
	Reset unsafe.Pointer // Resets the iterator to the beginning of the collection, as if it had just been created.

}

// OSMetaClassBase - OSMetaClassBase is the abstract bootstrap class for the Libkern and I/O Kit run-time type information system.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osmetaclassbase
type OSMetaClassBase struct {
	Initialize unsafe.Pointer
	Release    unsafe.Pointer
	Retain     unsafe.Pointer // Abstract declaration of retain().
	Serialize  unsafe.Pointer // Abstract declaration of serialize.

}

// OSNotificationHeader64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osnotificationheader64
type OSNotificationHeader64 struct {
	Size      Mach_msg_size_t
	Type      Natural_t
	Reference [8]Io_user_reference_t
}

// OSNumber - OSNumber wraps an integer value in a C++ object for use in Libkern collections.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osnumber
type OSNumber struct {
	Free      unsafe.Pointer // Deallocates or releases any resources used by the OSNumber instance.
	Init      unsafe.Pointer
	Serialize unsafe.Pointer // Archives the receiver into the provided OSSerialize object.

}

// OSObject - OSObject is the concrete root class of the Libkern and I/O Kit C++ class hierarchy.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osobject
type OSObject struct {
	Free      unsafe.Pointer // Deallocates/releases resources held by the object.
	Init      unsafe.Pointer // Initializes a newly-allocated object.
	Release   unsafe.Pointer
	Retain    unsafe.Pointer // Retains a reference to the object.
	Serialize unsafe.Pointer // Overridden by subclasses to archive the receiver into the provided OSSerialize object.

}

// OSOrderedSet - OSOrderedSet provides an ordered set store of objects.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osorderedset
type OSOrderedSet struct {
	Free   unsafe.Pointer // Deallocatesand releases any resources used by the OSOrderedSet instance.
	Init   unsafe.Pointer
	Member unsafe.Pointer // Checks the ordered set for the presence of an object.

}

// OSSerialize - OSSerialize coordinates serialization of Libkern C++ objects into an XML stream.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osserialize
type OSSerialize struct {
	Free unsafe.Pointer
	Text unsafe.Pointer // Returns the XML text serialized so far.

}

// OSSerializer
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osserializer
type OSSerializer struct {
	Free      unsafe.Pointer
	Serialize unsafe.Pointer
}

// OSSet - OSSet provides an unordered set store of objects.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osset
type OSSet struct {
	Free      unsafe.Pointer // Deallocates or releases any resources used by the OSSet instance.
	Init      unsafe.Pointer
	Member    unsafe.Pointer // Checks the set for the presence of an object.
	Merge     unsafe.Pointer
	Serialize unsafe.Pointer // Archives the receiver into the provided OSSerialize object.

}

// OSString - OSString wraps a C string in a C++ object for use in Libkern collections.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/osstring
type OSString struct {
	Free      unsafe.Pointer // Deallocates or releases any resources used by the OSString instance.
	Serialize unsafe.Pointer // Archives the receiver into the provided OSSerialize object.

}

// OSSymbol - OSSymbol wraps a C string in a unique C++ object for use as keys in Libkern collections.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ossymbol
type OSSymbol struct {
	Free       unsafe.Pointer // Overrides OSObject::free to synchronize with the symbol pool.
	Initialize unsafe.Pointer
}

// StdFBShmem_t
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stdfbshmem_t
type StdFBShmem_t struct {
	CursorSema            int32
	Frame                 int32
	CursorShow            int8
	CursorObscured        int8
	ShieldFlag            int8
	Shielded              int8
	SaveRect              IOGBounds
	ShieldRect            IOGBounds
	CursorLoc             IOGPoint
	CursorRect            IOGBounds
	OldCursorRect         IOGBounds
	ScreenBounds          IOGBounds
	Version               int32
	StructSize            int32
	VblTime               uint64
	VblDelta              uint64
	VblCount              unsafe.Pointer
	ReservedC             [27]uint32
	HardwareCursorFlags   [4]uint8
	HardwareCursorCapable uint8
	HardwareCursorActive  uint8
	HardwareCursorShields uint8
	ReservedB             [1]uint8
	CursorSize            [4]IOGSize
	HotSpot               [4]IOGPoint
	Cursor                unsafe.Pointer
}

// Accessx_descriptor
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/accessx_descriptor
type Accessx_descriptor struct {
	Ad_name_offset uint32
	Ad_flags       int32
	Ad_pad         [2]int32
}

// Ah
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ah
type Ah struct {
	Ah_nxt     U_int8_t
	Ah_len     U_int8_t
	Ah_reserve U_int16_t
	Ah_spi     U_int32_t
}

// Applelabel
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/applelabel
type Applelabel struct {
	Al_boot0    [416]uint8
	Al_magic    uint16
	Al_type     uint16
	Al_flags    uint32
	Al_offset   uint64
	Al_size     uint32
	Al_checksum uint32
	Al_boot1    [72]uint8
}

// Arcade_upcall_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/arcade_upcall_subsystem-4t8
type Arcade_upcall_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [1]unsafe.Pointer
}

// Arphdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/arphdr
type Arphdr struct {
	Ar_hrd U_short
	Ar_pro U_short
	Ar_hln U_char
	Ar_pln U_char
	Ar_op  U_short
}

// Arpreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/arpreq
type Arpreq struct {
	Arp_pa    [16]byte
	Arp_ha    [16]byte
	Arp_flags int32
}

// Arpstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/arpstat
type Arpstat struct {
	Txrequests  uint32
	Txreplies   uint32
	Txannounces uint32
	Rxrequests  uint32
	Rxreplies   uint32
	Received    uint32
	Txconflicts uint32
	Invalidreqs uint32
	Reqnobufs   uint32
	Dropped     uint32
	Purged      uint32
	Timeouts    uint32
	Dupips      uint32
	Inuse       uint32
	Txurequests uint32
	Held        uint32
}

// Audit_triggers_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/audit_triggers_subsystem-162
type Audit_triggers_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [2]unsafe.Pointer
}

// Backtrace_control
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/backtrace_control
type Backtrace_control struct {
	Btc_flags             Backtrace_flags_t
	Btc_frame_addr        uintptr
	Btc_user_thread       unsafe.Pointer
	Btc_user_copy         unsafe.Pointer
	Btc_user_copy_context unsafe.Pointer
	Btc_addr_offset       int64
}

// Backtrace_user_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/backtrace_user_info
type Backtrace_user_info struct {
	Btui_info              Backtrace_info_t
	Btui_error             Errno_t
	Btui_async_start_index uint32
	Btui_async_frame_addr  uintptr
	Btui_next_frame_addr   uintptr
}

// Bootp
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/bootp
type Bootp struct {
	Bp_op     U_char
	Bp_htype  U_char
	Bp_hlen   U_char
	Bp_hops   U_char
	Bp_xid    U_int32_t
	Bp_secs   U_short
	Bp_unused U_short
	Bp_ciaddr In_addr
	Bp_yiaddr In_addr
	Bp_siaddr In_addr
	Bp_giaddr In_addr
	Bp_chaddr [16]U_char
	Bp_sname  [64]U_char
	Bp_file   [128]U_char
	Bp_vend   [64]U_char
}

// Bootp_packet
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/bootp_packet
type Bootp_packet struct {
	Bp_ip    Ip
	Bp_udp   Udphdr
	Bp_bootp Bootp
}

// Bpf_dltlist
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/bpf_dltlist
type Bpf_dltlist struct {
	Bfl_len U_int32_t
	Bfl_u   [2]uint32
}

// Bpf_hdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/bpf_hdr
type Bpf_hdr struct {
	Bh_tstamp  Timeval32
	Bh_caplen  Bpf_u_int32
	Bh_datalen Bpf_u_int32
	Bh_hdrlen  U_short
}

// Bpf_insn
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/bpf_insn
type Bpf_insn struct {
	Code U_short
	Jt   U_char
	Jf   U_char
	K    Bpf_u_int32
}

// Bpf_program
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/bpf_program
type Bpf_program struct {
	Bf_len   U_int
	Bf_insns *Bpf_insn
}

// Bpf_stat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/bpf_stat
type Bpf_stat struct {
	Bs_recv U_int
	Bs_drop U_int
}

// Bpf_version
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/bpf_version
type Bpf_version struct {
	Bv_major U_short
	Bv_minor U_short
}

// Bt_params
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/bt_params
type Bt_params struct {
	Rate           float64
	Base_local_ts  uint64
	Base_remote_ts uint64
}

// Btinfo_sc_load_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/btinfo_sc_load_info
type Btinfo_sc_load_info struct {
	SharedCacheSlide       uint32
	SharedCacheUUID        [16]uint8
	SharedCacheBaseAddress uint32
}

// Btinfo_sc_load_info64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/btinfo_sc_load_info64
type Btinfo_sc_load_info64 struct {
	SharedCacheSlide       uint64
	SharedCacheUUID        [16]uint8
	SharedCacheBaseAddress uint64
}

// Btinfo_thread_state_data_t
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/btinfo_thread_state_data_t
type Btinfo_thread_state_data_t struct {
	Flavor uint32
	Count  uint32
}

// Build_tool_version
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/build_tool_version
type Build_tool_version struct {
	Tool    uint32
	Version uint32
}

// Build_version_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/build_version_command
type Build_version_command struct {
	Cmd      uint32
	Cmdsize  uint32
	Platform uint32
	Minos    uint32
	Sdk      uint32
	Ntools   uint32
}

// Catch_exc_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/catch_exc_subsystem-t6n
type Catch_exc_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [3]unsafe.Pointer
}

// Catch_mach_exc_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/catch_mach_exc_subsystem-j9m
type Catch_mach_exc_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [6]unsafe.Pointer
}

// Chain_len_stats
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/chain_len_stats
type Chain_len_stats struct {
	Cls_one          uint64
	Cls_two          uint64
	Cls_three        uint64
	Cls_four         uint64
	Cls_five_or_more uint64
}

// Clock_reply_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/clock_reply_subsystem
type Clock_reply_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [1]unsafe.Pointer
}

// Clockinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/clockinfo
type Clockinfo struct {
	Hz      int32
	Tick    int32
	Tickadj int32
	Stathz  int32
	Profhz  int32
}

// Cmsghdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/cmsghdr
type Cmsghdr struct {
	Cmsg_len   uint32
	Cmsg_level int32
	Cmsg_type  int32
}

// Coalition_notification_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/coalition_notification_subsystem-36b
type Coalition_notification_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [1]unsafe.Pointer
}

// Codesigning_exit_reason_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/codesigning_exit_reason_info
type Codesigning_exit_reason_info struct {
	Ceri_virt_addr              uint64
	Ceri_file_offset            uint64
	Ceri_pathname               [1024]int8
	Ceri_filename               [1024]int8
	Ceri_codesig_modtime_secs   uint64
	Ceri_codesig_modtime_nsecs  uint64
	Ceri_page_modtime_secs      uint64
	Ceri_page_modtime_nsecs     uint64
	Ceri_path_truncated         uint8
	Ceri_object_codesigned      uint8
	Ceri_page_codesig_validated uint8
	Ceri_page_codesig_tainted   uint8
	Ceri_page_codesig_nx        uint8
	Ceri_page_wpmapped          uint8
	Ceri_page_slid              uint8
	Ceri_page_dirty             uint8
	Ceri_page_shadow_depth      uint32
}

// Componentname
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/componentname
type Componentname struct {
	Cn_nameiop   uint32
	Cn_flags     uint32
	Cn_reserved1 unsafe.Pointer
	Cn_reserved2 unsafe.Pointer
	Cn_pnbuf     *byte
	Cn_pnlen     int32
	Cn_nameptr   *byte
	Cn_namelen   int32
	Cn_hash      uint32
	Cn_consume   uint32
}

// Crashinfo_jit_address_range
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/crashinfo_jit_address_range
type Crashinfo_jit_address_range struct {
	Start_address uint64
	End_address   uint64
}

// Crashinfo_mb
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/crashinfo_mb
type Crashinfo_mb struct {
	Start_address uint64
	Data          [64]uint64
}

// Crashinfo_proc_uniqidentifierinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/crashinfo_proc_uniqidentifierinfo
type Crashinfo_proc_uniqidentifierinfo struct {
	P_uuid      [16]uint8
	P_uniqueid  uint64
	P_puniqueid uint64
	P_reserve2  uint64
	P_reserve3  uint64
	P_reserve4  uint64
}

// Ctl_event_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ctl_event_data
type Ctl_event_data struct {
	Ctl_id   U_int32_t // The kernel control id.
	Ctl_unit U_int32_t // The kernel control unit.

}

// Ctl_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ctl_info
type Ctl_info struct {
	Ctl_id   U_int32_t // The kernel control id, filled out upon return.
	Ctl_name [96]int8  // The kernel control name to find.

}

// Ctlname
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ctlname
type Ctlname struct {
	Ctl_name *byte
	Ctl_type int32
}

// Data_in_code_entry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/data_in_code_entry
type Data_in_code_entry struct {
	Offset uint32
	Length uint16
	Kind   uint16
}

// Dirent
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dirent
type Dirent struct {
	D_ino     uint64
	D_seekoff uint64
	D_reclen  uint16
	D_namlen  uint16
	D_type    uint8
	D_name    [1024]int8
}

// Disk_blk0
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/disk_blk0
type Disk_blk0 struct {
	Bootcode  [446]uint8
	Parts     [4]Fdisk_part
	Signature uint16
}

// Do_notify_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/do_notify_subsystem-q2j
type Do_notify_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [9]unsafe.Pointer
}

// Doubleagent_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/doubleagent_subsystem-1pl
type Doubleagent_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [4]unsafe.Pointer
}

// Dyld_aot_cache_uuid_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_aot_cache_uuid_info
type Dyld_aot_cache_uuid_info struct {
	X86SlidBaseAddress uint64
	X86UUID            [16]uint8
	AotSlidBaseAddress uint64
	AotUUID            [16]uint8
}

// Dyld_chained_fixups_header
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_fixups_header
type Dyld_chained_fixups_header struct {
	Fixups_version uint32
	Starts_offset  uint32
	Imports_offset uint32
	Symbols_offset uint32
	Imports_count  uint32
	Imports_format uint32
	Symbols_format uint32
}

// Dyld_chained_import
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_import
type Dyld_chained_import struct {
	bitfield0 uint32
}

// Lib_ordinal returns the Lib_ordinal bitfield.
func (s *Dyld_chained_import) Lib_ordinal() uint32 {
	return (s.bitfield0 >> 0) & ((1 << 8) - 1)
}

// SetLib_ordinal updates the Lib_ordinal bitfield.
func (s *Dyld_chained_import) SetLib_ordinal(v uint32) {
	const mask uint32 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Weak_import returns the Weak_import bitfield.
func (s *Dyld_chained_import) Weak_import() uint32 {
	return (s.bitfield0 >> 8) & ((1 << 1) - 1)
}

// SetWeak_import updates the Weak_import bitfield.
func (s *Dyld_chained_import) SetWeak_import(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 8)) | ((v & mask) << 8)
}

// Name_offset returns the Name_offset bitfield.
func (s *Dyld_chained_import) Name_offset() uint32 {
	return (s.bitfield0 >> 9) & ((1 << 23) - 1)
}

// SetName_offset updates the Name_offset bitfield.
func (s *Dyld_chained_import) SetName_offset(v uint32) {
	const mask uint32 = (1 << 23) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 9)) | ((v & mask) << 9)
}

// Dyld_chained_import_addend
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_import_addend
type Dyld_chained_import_addend struct {
	bitfield0 uint32
	Addend    int32
}

// Lib_ordinal returns the Lib_ordinal bitfield.
func (s *Dyld_chained_import_addend) Lib_ordinal() uint32 {
	return (s.bitfield0 >> 0) & ((1 << 8) - 1)
}

// SetLib_ordinal updates the Lib_ordinal bitfield.
func (s *Dyld_chained_import_addend) SetLib_ordinal(v uint32) {
	const mask uint32 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Weak_import returns the Weak_import bitfield.
func (s *Dyld_chained_import_addend) Weak_import() uint32 {
	return (s.bitfield0 >> 8) & ((1 << 1) - 1)
}

// SetWeak_import updates the Weak_import bitfield.
func (s *Dyld_chained_import_addend) SetWeak_import(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 8)) | ((v & mask) << 8)
}

// Name_offset returns the Name_offset bitfield.
func (s *Dyld_chained_import_addend) Name_offset() uint32 {
	return (s.bitfield0 >> 9) & ((1 << 23) - 1)
}

// SetName_offset updates the Name_offset bitfield.
func (s *Dyld_chained_import_addend) SetName_offset(v uint32) {
	const mask uint32 = (1 << 23) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 9)) | ((v & mask) << 9)
}

// Dyld_chained_import_addend64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_import_addend64
type Dyld_chained_import_addend64 struct {
	bitfield0 uint64
	Addend    uint64
}

// Lib_ordinal returns the Lib_ordinal bitfield.
func (s *Dyld_chained_import_addend64) Lib_ordinal() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 16) - 1)
}

// SetLib_ordinal updates the Lib_ordinal bitfield.
func (s *Dyld_chained_import_addend64) SetLib_ordinal(v uint64) {
	const mask uint64 = (1 << 16) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Weak_import returns the Weak_import bitfield.
func (s *Dyld_chained_import_addend64) Weak_import() uint64 {
	return (s.bitfield0 >> 16) & ((1 << 1) - 1)
}

// SetWeak_import updates the Weak_import bitfield.
func (s *Dyld_chained_import_addend64) SetWeak_import(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 16)) | ((v & mask) << 16)
}

// Reserved returns the Reserved bitfield.
func (s *Dyld_chained_import_addend64) Reserved() uint64 {
	return (s.bitfield0 >> 17) & ((1 << 15) - 1)
}

// SetReserved updates the Reserved bitfield.
func (s *Dyld_chained_import_addend64) SetReserved(v uint64) {
	const mask uint64 = (1 << 15) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 17)) | ((v & mask) << 17)
}

// Name_offset returns the Name_offset bitfield.
func (s *Dyld_chained_import_addend64) Name_offset() uint64 {
	return (s.bitfield0 >> 32) & ((1 << 32) - 1)
}

// SetName_offset updates the Name_offset bitfield.
func (s *Dyld_chained_import_addend64) SetName_offset(v uint64) {
	const mask uint64 = (1 << 32) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 32)) | ((v & mask) << 32)
}

// Dyld_chained_ptr_32_bind
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_32_bind
type Dyld_chained_ptr_32_bind struct {
	bitfield0 uint32
}

// Ordinal returns the Ordinal bitfield.
func (s *Dyld_chained_ptr_32_bind) Ordinal() uint32 {
	return (s.bitfield0 >> 0) & ((1 << 20) - 1)
}

// SetOrdinal updates the Ordinal bitfield.
func (s *Dyld_chained_ptr_32_bind) SetOrdinal(v uint32) {
	const mask uint32 = (1 << 20) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Addend returns the Addend bitfield.
func (s *Dyld_chained_ptr_32_bind) Addend() uint32 {
	return (s.bitfield0 >> 20) & ((1 << 6) - 1)
}

// SetAddend updates the Addend bitfield.
func (s *Dyld_chained_ptr_32_bind) SetAddend(v uint32) {
	const mask uint32 = (1 << 6) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 20)) | ((v & mask) << 20)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_32_bind) Next() uint32 {
	return (s.bitfield0 >> 26) & ((1 << 5) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_32_bind) SetNext(v uint32) {
	const mask uint32 = (1 << 5) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 26)) | ((v & mask) << 26)
}

// Bind returns the Bind bitfield.
func (s *Dyld_chained_ptr_32_bind) Bind() uint32 {
	return (s.bitfield0 >> 31) & ((1 << 1) - 1)
}

// SetBind updates the Bind bitfield.
func (s *Dyld_chained_ptr_32_bind) SetBind(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 31)) | ((v & mask) << 31)
}

// Dyld_chained_ptr_32_cache_rebase
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_32_cache_rebase
type Dyld_chained_ptr_32_cache_rebase struct {
	bitfield0 uint32
}

// Target returns the Target bitfield.
func (s *Dyld_chained_ptr_32_cache_rebase) Target() uint32 {
	return (s.bitfield0 >> 0) & ((1 << 30) - 1)
}

// SetTarget updates the Target bitfield.
func (s *Dyld_chained_ptr_32_cache_rebase) SetTarget(v uint32) {
	const mask uint32 = (1 << 30) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_32_cache_rebase) Next() uint32 {
	return (s.bitfield0 >> 30) & ((1 << 2) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_32_cache_rebase) SetNext(v uint32) {
	const mask uint32 = (1 << 2) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 30)) | ((v & mask) << 30)
}

// Dyld_chained_ptr_32_firmware_rebase
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_32_firmware_rebase
type Dyld_chained_ptr_32_firmware_rebase struct {
	bitfield0 uint32
}

// Target returns the Target bitfield.
func (s *Dyld_chained_ptr_32_firmware_rebase) Target() uint32 {
	return (s.bitfield0 >> 0) & ((1 << 26) - 1)
}

// SetTarget updates the Target bitfield.
func (s *Dyld_chained_ptr_32_firmware_rebase) SetTarget(v uint32) {
	const mask uint32 = (1 << 26) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_32_firmware_rebase) Next() uint32 {
	return (s.bitfield0 >> 26) & ((1 << 6) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_32_firmware_rebase) SetNext(v uint32) {
	const mask uint32 = (1 << 6) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 26)) | ((v & mask) << 26)
}

// Dyld_chained_ptr_32_rebase
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_32_rebase
type Dyld_chained_ptr_32_rebase struct {
	bitfield0 uint32
}

// Target returns the Target bitfield.
func (s *Dyld_chained_ptr_32_rebase) Target() uint32 {
	return (s.bitfield0 >> 0) & ((1 << 26) - 1)
}

// SetTarget updates the Target bitfield.
func (s *Dyld_chained_ptr_32_rebase) SetTarget(v uint32) {
	const mask uint32 = (1 << 26) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_32_rebase) Next() uint32 {
	return (s.bitfield0 >> 26) & ((1 << 5) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_32_rebase) SetNext(v uint32) {
	const mask uint32 = (1 << 5) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 26)) | ((v & mask) << 26)
}

// Bind returns the Bind bitfield.
func (s *Dyld_chained_ptr_32_rebase) Bind() uint32 {
	return (s.bitfield0 >> 31) & ((1 << 1) - 1)
}

// SetBind updates the Bind bitfield.
func (s *Dyld_chained_ptr_32_rebase) SetBind(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 31)) | ((v & mask) << 31)
}

// Dyld_chained_ptr_64_bind
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_64_bind
type Dyld_chained_ptr_64_bind struct {
	bitfield0 uint64
}

// Ordinal returns the Ordinal bitfield.
func (s *Dyld_chained_ptr_64_bind) Ordinal() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 24) - 1)
}

// SetOrdinal updates the Ordinal bitfield.
func (s *Dyld_chained_ptr_64_bind) SetOrdinal(v uint64) {
	const mask uint64 = (1 << 24) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Addend returns the Addend bitfield.
func (s *Dyld_chained_ptr_64_bind) Addend() uint64 {
	return (s.bitfield0 >> 24) & ((1 << 8) - 1)
}

// SetAddend updates the Addend bitfield.
func (s *Dyld_chained_ptr_64_bind) SetAddend(v uint64) {
	const mask uint64 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 24)) | ((v & mask) << 24)
}

// Reserved returns the Reserved bitfield.
func (s *Dyld_chained_ptr_64_bind) Reserved() uint64 {
	return (s.bitfield0 >> 32) & ((1 << 19) - 1)
}

// SetReserved updates the Reserved bitfield.
func (s *Dyld_chained_ptr_64_bind) SetReserved(v uint64) {
	const mask uint64 = (1 << 19) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 32)) | ((v & mask) << 32)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_64_bind) Next() uint64 {
	return (s.bitfield0 >> 51) & ((1 << 12) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_64_bind) SetNext(v uint64) {
	const mask uint64 = (1 << 12) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 51)) | ((v & mask) << 51)
}

// Bind returns the Bind bitfield.
func (s *Dyld_chained_ptr_64_bind) Bind() uint64 {
	return (s.bitfield0 >> 63) & ((1 << 1) - 1)
}

// SetBind updates the Bind bitfield.
func (s *Dyld_chained_ptr_64_bind) SetBind(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 63)) | ((v & mask) << 63)
}

// Dyld_chained_ptr_64_kernel_cache_rebase
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_64_kernel_cache_rebase
type Dyld_chained_ptr_64_kernel_cache_rebase struct {
	bitfield0 uint64
}

// Target returns the Target bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) Target() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 30) - 1)
}

// SetTarget updates the Target bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) SetTarget(v uint64) {
	const mask uint64 = (1 << 30) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// CacheLevel returns the CacheLevel bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) CacheLevel() uint64 {
	return (s.bitfield0 >> 30) & ((1 << 2) - 1)
}

// SetCacheLevel updates the CacheLevel bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) SetCacheLevel(v uint64) {
	const mask uint64 = (1 << 2) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 30)) | ((v & mask) << 30)
}

// Diversity returns the Diversity bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) Diversity() uint64 {
	return (s.bitfield0 >> 32) & ((1 << 16) - 1)
}

// SetDiversity updates the Diversity bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) SetDiversity(v uint64) {
	const mask uint64 = (1 << 16) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 32)) | ((v & mask) << 32)
}

// AddrDiv returns the AddrDiv bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) AddrDiv() uint64 {
	return (s.bitfield0 >> 48) & ((1 << 1) - 1)
}

// SetAddrDiv updates the AddrDiv bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) SetAddrDiv(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 48)) | ((v & mask) << 48)
}

// Key returns the Key bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) Key() uint64 {
	return (s.bitfield0 >> 49) & ((1 << 2) - 1)
}

// SetKey updates the Key bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) SetKey(v uint64) {
	const mask uint64 = (1 << 2) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 49)) | ((v & mask) << 49)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) Next() uint64 {
	return (s.bitfield0 >> 51) & ((1 << 12) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) SetNext(v uint64) {
	const mask uint64 = (1 << 12) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 51)) | ((v & mask) << 51)
}

// IsAuth returns the IsAuth bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) IsAuth() uint64 {
	return (s.bitfield0 >> 63) & ((1 << 1) - 1)
}

// SetIsAuth updates the IsAuth bitfield.
func (s *Dyld_chained_ptr_64_kernel_cache_rebase) SetIsAuth(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 63)) | ((v & mask) << 63)
}

// Dyld_chained_ptr_64_rebase
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_64_rebase
type Dyld_chained_ptr_64_rebase struct {
	bitfield0 uint64
}

// Target returns the Target bitfield.
func (s *Dyld_chained_ptr_64_rebase) Target() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 36) - 1)
}

// SetTarget updates the Target bitfield.
func (s *Dyld_chained_ptr_64_rebase) SetTarget(v uint64) {
	const mask uint64 = (1 << 36) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// High8 returns the High8 bitfield.
func (s *Dyld_chained_ptr_64_rebase) High8() uint64 {
	return (s.bitfield0 >> 36) & ((1 << 8) - 1)
}

// SetHigh8 updates the High8 bitfield.
func (s *Dyld_chained_ptr_64_rebase) SetHigh8(v uint64) {
	const mask uint64 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 36)) | ((v & mask) << 36)
}

// Reserved returns the Reserved bitfield.
func (s *Dyld_chained_ptr_64_rebase) Reserved() uint64 {
	return (s.bitfield0 >> 44) & ((1 << 7) - 1)
}

// SetReserved updates the Reserved bitfield.
func (s *Dyld_chained_ptr_64_rebase) SetReserved(v uint64) {
	const mask uint64 = (1 << 7) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 44)) | ((v & mask) << 44)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_64_rebase) Next() uint64 {
	return (s.bitfield0 >> 51) & ((1 << 12) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_64_rebase) SetNext(v uint64) {
	const mask uint64 = (1 << 12) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 51)) | ((v & mask) << 51)
}

// Bind returns the Bind bitfield.
func (s *Dyld_chained_ptr_64_rebase) Bind() uint64 {
	return (s.bitfield0 >> 63) & ((1 << 1) - 1)
}

// SetBind updates the Bind bitfield.
func (s *Dyld_chained_ptr_64_rebase) SetBind(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 63)) | ((v & mask) << 63)
}

// Dyld_chained_ptr_arm64e_auth_bind
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_arm64e_auth_bind
type Dyld_chained_ptr_arm64e_auth_bind struct {
	bitfield0 uint64
}

// Ordinal returns the Ordinal bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) Ordinal() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 16) - 1)
}

// SetOrdinal updates the Ordinal bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) SetOrdinal(v uint64) {
	const mask uint64 = (1 << 16) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Zero returns the Zero bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) Zero() uint64 {
	return (s.bitfield0 >> 16) & ((1 << 16) - 1)
}

// SetZero updates the Zero bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) SetZero(v uint64) {
	const mask uint64 = (1 << 16) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 16)) | ((v & mask) << 16)
}

// Diversity returns the Diversity bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) Diversity() uint64 {
	return (s.bitfield0 >> 32) & ((1 << 16) - 1)
}

// SetDiversity updates the Diversity bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) SetDiversity(v uint64) {
	const mask uint64 = (1 << 16) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 32)) | ((v & mask) << 32)
}

// AddrDiv returns the AddrDiv bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) AddrDiv() uint64 {
	return (s.bitfield0 >> 48) & ((1 << 1) - 1)
}

// SetAddrDiv updates the AddrDiv bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) SetAddrDiv(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 48)) | ((v & mask) << 48)
}

// Key returns the Key bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) Key() uint64 {
	return (s.bitfield0 >> 49) & ((1 << 2) - 1)
}

// SetKey updates the Key bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) SetKey(v uint64) {
	const mask uint64 = (1 << 2) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 49)) | ((v & mask) << 49)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) Next() uint64 {
	return (s.bitfield0 >> 51) & ((1 << 11) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) SetNext(v uint64) {
	const mask uint64 = (1 << 11) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 51)) | ((v & mask) << 51)
}

// Bind returns the Bind bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) Bind() uint64 {
	return (s.bitfield0 >> 62) & ((1 << 1) - 1)
}

// SetBind updates the Bind bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) SetBind(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 62)) | ((v & mask) << 62)
}

// Auth returns the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) Auth() uint64 {
	return (s.bitfield0 >> 63) & ((1 << 1) - 1)
}

// SetAuth updates the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind) SetAuth(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 63)) | ((v & mask) << 63)
}

// Dyld_chained_ptr_arm64e_auth_bind24
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_arm64e_auth_bind24
type Dyld_chained_ptr_arm64e_auth_bind24 struct {
	bitfield0 uint64
}

// Ordinal returns the Ordinal bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) Ordinal() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 24) - 1)
}

// SetOrdinal updates the Ordinal bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) SetOrdinal(v uint64) {
	const mask uint64 = (1 << 24) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Zero returns the Zero bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) Zero() uint64 {
	return (s.bitfield0 >> 24) & ((1 << 8) - 1)
}

// SetZero updates the Zero bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) SetZero(v uint64) {
	const mask uint64 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 24)) | ((v & mask) << 24)
}

// Diversity returns the Diversity bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) Diversity() uint64 {
	return (s.bitfield0 >> 32) & ((1 << 16) - 1)
}

// SetDiversity updates the Diversity bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) SetDiversity(v uint64) {
	const mask uint64 = (1 << 16) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 32)) | ((v & mask) << 32)
}

// AddrDiv returns the AddrDiv bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) AddrDiv() uint64 {
	return (s.bitfield0 >> 48) & ((1 << 1) - 1)
}

// SetAddrDiv updates the AddrDiv bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) SetAddrDiv(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 48)) | ((v & mask) << 48)
}

// Key returns the Key bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) Key() uint64 {
	return (s.bitfield0 >> 49) & ((1 << 2) - 1)
}

// SetKey updates the Key bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) SetKey(v uint64) {
	const mask uint64 = (1 << 2) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 49)) | ((v & mask) << 49)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) Next() uint64 {
	return (s.bitfield0 >> 51) & ((1 << 11) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) SetNext(v uint64) {
	const mask uint64 = (1 << 11) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 51)) | ((v & mask) << 51)
}

// Bind returns the Bind bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) Bind() uint64 {
	return (s.bitfield0 >> 62) & ((1 << 1) - 1)
}

// SetBind updates the Bind bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) SetBind(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 62)) | ((v & mask) << 62)
}

// Auth returns the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) Auth() uint64 {
	return (s.bitfield0 >> 63) & ((1 << 1) - 1)
}

// SetAuth updates the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_bind24) SetAuth(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 63)) | ((v & mask) << 63)
}

// Dyld_chained_ptr_arm64e_auth_rebase
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_arm64e_auth_rebase
type Dyld_chained_ptr_arm64e_auth_rebase struct {
	bitfield0 uint64
}

// Target returns the Target bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) Target() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 32) - 1)
}

// SetTarget updates the Target bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) SetTarget(v uint64) {
	const mask uint64 = (1 << 32) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Diversity returns the Diversity bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) Diversity() uint64 {
	return (s.bitfield0 >> 32) & ((1 << 16) - 1)
}

// SetDiversity updates the Diversity bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) SetDiversity(v uint64) {
	const mask uint64 = (1 << 16) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 32)) | ((v & mask) << 32)
}

// AddrDiv returns the AddrDiv bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) AddrDiv() uint64 {
	return (s.bitfield0 >> 48) & ((1 << 1) - 1)
}

// SetAddrDiv updates the AddrDiv bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) SetAddrDiv(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 48)) | ((v & mask) << 48)
}

// Key returns the Key bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) Key() uint64 {
	return (s.bitfield0 >> 49) & ((1 << 2) - 1)
}

// SetKey updates the Key bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) SetKey(v uint64) {
	const mask uint64 = (1 << 2) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 49)) | ((v & mask) << 49)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) Next() uint64 {
	return (s.bitfield0 >> 51) & ((1 << 11) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) SetNext(v uint64) {
	const mask uint64 = (1 << 11) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 51)) | ((v & mask) << 51)
}

// Bind returns the Bind bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) Bind() uint64 {
	return (s.bitfield0 >> 62) & ((1 << 1) - 1)
}

// SetBind updates the Bind bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) SetBind(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 62)) | ((v & mask) << 62)
}

// Auth returns the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) Auth() uint64 {
	return (s.bitfield0 >> 63) & ((1 << 1) - 1)
}

// SetAuth updates the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_auth_rebase) SetAuth(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 63)) | ((v & mask) << 63)
}

// Dyld_chained_ptr_arm64e_bind
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_arm64e_bind
type Dyld_chained_ptr_arm64e_bind struct {
	bitfield0 uint64
}

// Ordinal returns the Ordinal bitfield.
func (s *Dyld_chained_ptr_arm64e_bind) Ordinal() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 16) - 1)
}

// SetOrdinal updates the Ordinal bitfield.
func (s *Dyld_chained_ptr_arm64e_bind) SetOrdinal(v uint64) {
	const mask uint64 = (1 << 16) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Zero returns the Zero bitfield.
func (s *Dyld_chained_ptr_arm64e_bind) Zero() uint64 {
	return (s.bitfield0 >> 16) & ((1 << 16) - 1)
}

// SetZero updates the Zero bitfield.
func (s *Dyld_chained_ptr_arm64e_bind) SetZero(v uint64) {
	const mask uint64 = (1 << 16) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 16)) | ((v & mask) << 16)
}

// Addend returns the Addend bitfield.
func (s *Dyld_chained_ptr_arm64e_bind) Addend() uint64 {
	return (s.bitfield0 >> 32) & ((1 << 19) - 1)
}

// SetAddend updates the Addend bitfield.
func (s *Dyld_chained_ptr_arm64e_bind) SetAddend(v uint64) {
	const mask uint64 = (1 << 19) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 32)) | ((v & mask) << 32)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_bind) Next() uint64 {
	return (s.bitfield0 >> 51) & ((1 << 11) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_bind) SetNext(v uint64) {
	const mask uint64 = (1 << 11) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 51)) | ((v & mask) << 51)
}

// Bind returns the Bind bitfield.
func (s *Dyld_chained_ptr_arm64e_bind) Bind() uint64 {
	return (s.bitfield0 >> 62) & ((1 << 1) - 1)
}

// SetBind updates the Bind bitfield.
func (s *Dyld_chained_ptr_arm64e_bind) SetBind(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 62)) | ((v & mask) << 62)
}

// Auth returns the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_bind) Auth() uint64 {
	return (s.bitfield0 >> 63) & ((1 << 1) - 1)
}

// SetAuth updates the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_bind) SetAuth(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 63)) | ((v & mask) << 63)
}

// Dyld_chained_ptr_arm64e_bind24
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_arm64e_bind24
type Dyld_chained_ptr_arm64e_bind24 struct {
	bitfield0 uint64
}

// Ordinal returns the Ordinal bitfield.
func (s *Dyld_chained_ptr_arm64e_bind24) Ordinal() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 24) - 1)
}

// SetOrdinal updates the Ordinal bitfield.
func (s *Dyld_chained_ptr_arm64e_bind24) SetOrdinal(v uint64) {
	const mask uint64 = (1 << 24) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Zero returns the Zero bitfield.
func (s *Dyld_chained_ptr_arm64e_bind24) Zero() uint64 {
	return (s.bitfield0 >> 24) & ((1 << 8) - 1)
}

// SetZero updates the Zero bitfield.
func (s *Dyld_chained_ptr_arm64e_bind24) SetZero(v uint64) {
	const mask uint64 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 24)) | ((v & mask) << 24)
}

// Addend returns the Addend bitfield.
func (s *Dyld_chained_ptr_arm64e_bind24) Addend() uint64 {
	return (s.bitfield0 >> 32) & ((1 << 19) - 1)
}

// SetAddend updates the Addend bitfield.
func (s *Dyld_chained_ptr_arm64e_bind24) SetAddend(v uint64) {
	const mask uint64 = (1 << 19) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 32)) | ((v & mask) << 32)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_bind24) Next() uint64 {
	return (s.bitfield0 >> 51) & ((1 << 11) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_bind24) SetNext(v uint64) {
	const mask uint64 = (1 << 11) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 51)) | ((v & mask) << 51)
}

// Bind returns the Bind bitfield.
func (s *Dyld_chained_ptr_arm64e_bind24) Bind() uint64 {
	return (s.bitfield0 >> 62) & ((1 << 1) - 1)
}

// SetBind updates the Bind bitfield.
func (s *Dyld_chained_ptr_arm64e_bind24) SetBind(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 62)) | ((v & mask) << 62)
}

// Auth returns the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_bind24) Auth() uint64 {
	return (s.bitfield0 >> 63) & ((1 << 1) - 1)
}

// SetAuth updates the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_bind24) SetAuth(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 63)) | ((v & mask) << 63)
}

// Dyld_chained_ptr_arm64e_rebase
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_arm64e_rebase
type Dyld_chained_ptr_arm64e_rebase struct {
	bitfield0 uint64
}

// Target returns the Target bitfield.
func (s *Dyld_chained_ptr_arm64e_rebase) Target() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 43) - 1)
}

// SetTarget updates the Target bitfield.
func (s *Dyld_chained_ptr_arm64e_rebase) SetTarget(v uint64) {
	const mask uint64 = (1 << 43) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// High8 returns the High8 bitfield.
func (s *Dyld_chained_ptr_arm64e_rebase) High8() uint64 {
	return (s.bitfield0 >> 43) & ((1 << 8) - 1)
}

// SetHigh8 updates the High8 bitfield.
func (s *Dyld_chained_ptr_arm64e_rebase) SetHigh8(v uint64) {
	const mask uint64 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 43)) | ((v & mask) << 43)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_rebase) Next() uint64 {
	return (s.bitfield0 >> 51) & ((1 << 11) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_rebase) SetNext(v uint64) {
	const mask uint64 = (1 << 11) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 51)) | ((v & mask) << 51)
}

// Bind returns the Bind bitfield.
func (s *Dyld_chained_ptr_arm64e_rebase) Bind() uint64 {
	return (s.bitfield0 >> 62) & ((1 << 1) - 1)
}

// SetBind updates the Bind bitfield.
func (s *Dyld_chained_ptr_arm64e_rebase) SetBind(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 62)) | ((v & mask) << 62)
}

// Auth returns the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_rebase) Auth() uint64 {
	return (s.bitfield0 >> 63) & ((1 << 1) - 1)
}

// SetAuth updates the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_rebase) SetAuth(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 63)) | ((v & mask) << 63)
}

// Dyld_chained_ptr_arm64e_shared_cache_auth_rebase
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_arm64e_shared_cache_auth_rebase
type Dyld_chained_ptr_arm64e_shared_cache_auth_rebase struct {
	bitfield0 uint64
}

// RuntimeOffset returns the RuntimeOffset bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_auth_rebase) RuntimeOffset() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 34) - 1)
}

// SetRuntimeOffset updates the RuntimeOffset bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_auth_rebase) SetRuntimeOffset(v uint64) {
	const mask uint64 = (1 << 34) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Diversity returns the Diversity bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_auth_rebase) Diversity() uint64 {
	return (s.bitfield0 >> 34) & ((1 << 16) - 1)
}

// SetDiversity updates the Diversity bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_auth_rebase) SetDiversity(v uint64) {
	const mask uint64 = (1 << 16) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 34)) | ((v & mask) << 34)
}

// AddrDiv returns the AddrDiv bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_auth_rebase) AddrDiv() uint64 {
	return (s.bitfield0 >> 50) & ((1 << 1) - 1)
}

// SetAddrDiv updates the AddrDiv bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_auth_rebase) SetAddrDiv(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 50)) | ((v & mask) << 50)
}

// KeyIsData returns the KeyIsData bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_auth_rebase) KeyIsData() uint64 {
	return (s.bitfield0 >> 51) & ((1 << 1) - 1)
}

// SetKeyIsData updates the KeyIsData bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_auth_rebase) SetKeyIsData(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 51)) | ((v & mask) << 51)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_auth_rebase) Next() uint64 {
	return (s.bitfield0 >> 52) & ((1 << 11) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_auth_rebase) SetNext(v uint64) {
	const mask uint64 = (1 << 11) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 52)) | ((v & mask) << 52)
}

// Auth returns the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_auth_rebase) Auth() uint64 {
	return (s.bitfield0 >> 63) & ((1 << 1) - 1)
}

// SetAuth updates the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_auth_rebase) SetAuth(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 63)) | ((v & mask) << 63)
}

// Dyld_chained_ptr_arm64e_shared_cache_rebase
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_ptr_arm64e_shared_cache_rebase
type Dyld_chained_ptr_arm64e_shared_cache_rebase struct {
	bitfield0 uint64
}

// RuntimeOffset returns the RuntimeOffset bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_rebase) RuntimeOffset() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 34) - 1)
}

// SetRuntimeOffset updates the RuntimeOffset bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_rebase) SetRuntimeOffset(v uint64) {
	const mask uint64 = (1 << 34) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// High8 returns the High8 bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_rebase) High8() uint64 {
	return (s.bitfield0 >> 34) & ((1 << 8) - 1)
}

// SetHigh8 updates the High8 bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_rebase) SetHigh8(v uint64) {
	const mask uint64 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 34)) | ((v & mask) << 34)
}

// Unused returns the Unused bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_rebase) Unused() uint64 {
	return (s.bitfield0 >> 42) & ((1 << 10) - 1)
}

// SetUnused updates the Unused bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_rebase) SetUnused(v uint64) {
	const mask uint64 = (1 << 10) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 42)) | ((v & mask) << 42)
}

// Next returns the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_rebase) Next() uint64 {
	return (s.bitfield0 >> 52) & ((1 << 11) - 1)
}

// SetNext updates the Next bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_rebase) SetNext(v uint64) {
	const mask uint64 = (1 << 11) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 52)) | ((v & mask) << 52)
}

// Auth returns the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_rebase) Auth() uint64 {
	return (s.bitfield0 >> 63) & ((1 << 1) - 1)
}

// SetAuth updates the Auth bitfield.
func (s *Dyld_chained_ptr_arm64e_shared_cache_rebase) SetAuth(v uint64) {
	const mask uint64 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 63)) | ((v & mask) << 63)
}

// Dyld_chained_starts_in_image
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_starts_in_image
type Dyld_chained_starts_in_image struct {
	Seg_count       uint32
	Seg_info_offset [1]uint32
}

// Dyld_chained_starts_in_segment
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_starts_in_segment
type Dyld_chained_starts_in_segment struct {
	Size              uint32
	Page_size         uint16
	Pointer_format    uint16
	Segment_offset    uint64
	Max_valid_pointer uint32
	Page_count        uint16
	Page_start        [1]uint16
}

// Dyld_chained_starts_offsets
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_chained_starts_offsets
type Dyld_chained_starts_offsets struct {
	Pointer_format uint32
	Starts_count   uint32
	Chain_starts   [1]uint32
}

// Dyld_info_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_info_command
type Dyld_info_command struct {
	Cmd            uint32
	Cmdsize        uint32
	Rebase_off     uint32
	Rebase_size    uint32
	Bind_off       uint32
	Bind_size      uint32
	Weak_bind_off  uint32
	Weak_bind_size uint32
	Lazy_bind_off  uint32
	Lazy_bind_size uint32
	Export_off     uint32
	Export_size    uint32
}

// Dyld_shared_cache_loadinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_shared_cache_loadinfo
type Dyld_shared_cache_loadinfo struct {
	SharedCacheSlide                     uint64
	SharedCacheUUID                      [16]uint8
	SharedCacheUnreliableSlidBaseAddress uint64
	SharedCacheSlidFirstMapping          uint64
}

// Dyld_shared_cache_loadinfo_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_shared_cache_loadinfo_v2
type Dyld_shared_cache_loadinfo_v2 struct {
	SharedCacheSlide                     uint64
	SharedCacheUUID                      [16]uint8
	SharedCacheUnreliableSlidBaseAddress uint64
	SharedCacheSlidFirstMapping          uint64
	SharedCacheID                        uint32
	SharedCacheFlags                     uint32
}

// Dyld_uuid_info_32
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_uuid_info_32
type Dyld_uuid_info_32 struct {
	ImageLoadAddress uint32
	ImageUUID        [16]uint8
}

// Dyld_uuid_info_64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_uuid_info_64
type Dyld_uuid_info_64 struct {
	ImageLoadAddress uint64
	ImageUUID        [16]uint8
}

// Dyld_uuid_info_64_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dyld_uuid_info_64_v2
type Dyld_uuid_info_64_v2 struct {
	ImageLoadAddress     uint64
	ImageUUID            [16]uint8
	ImageSlidBaseAddress uint64
}

// Dylib
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dylib
type Dylib struct {
	Name                  [1]uint32
	Timestamp             uint32
	Current_version       uint32
	Compatibility_version uint32
}

// Dylib_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dylib_command
type Dylib_command struct {
	Cmd     uint32 // Common to all load command structures. For this structure, set to either `LC_LOAD_DYLIB`, `LC_LOAD_WEAK_DYLIB`, or `LC_ID_DYLIB`.
	Cmdsize uint32
	Dylib   Dylib
}

// Dylib_module
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dylib_module
type Dylib_module struct {
	Module_name           uint32
	Iextdefsym            uint32
	Nextdefsym            uint32
	Irefsym               uint32
	Nrefsym               uint32 // The number of external reference entries provided by this module.
	Ilocalsym             uint32
	Nlocalsym             uint32
	Iextrel               uint32 // The index into the external relocation table of the first entry provided by this module.
	Nextrel               uint32
	Iinit_iterm           uint32
	Ninit_nterm           uint32 // Contains both the number of pointers in the module initialization (the low 16 bits) and the number of pointers in the module termination section (the high 16 bits) for this module.
	Objc_module_info_addr uint32
	Objc_module_info_size uint32
}

// Dylib_module_64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dylib_module_64
type Dylib_module_64 struct {
	Module_name           uint32
	Iextdefsym            uint32
	Nextdefsym            uint32
	Irefsym               uint32
	Nrefsym               uint32
	Ilocalsym             uint32
	Nlocalsym             uint32
	Iextrel               uint32
	Nextrel               uint32
	Iinit_iterm           uint32
	Ninit_nterm           uint32 // Contains both the number of pointers in the module initialization (the low 16 bits) and the number of pointers in the module termination section (the high 16 bits) for this module.
	Objc_module_info_size uint32
	Objc_module_info_addr uint64
}

// Dylib_reference
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dylib_reference
type Dylib_reference struct {
	bitfield0 uint32
}

// Isym returns the Isym bitfield.
func (s *Dylib_reference) Isym() uint32 {
	return (s.bitfield0 >> 0) & ((1 << 24) - 1)
}

// SetIsym updates the Isym bitfield.
func (s *Dylib_reference) SetIsym(v uint32) {
	const mask uint32 = (1 << 24) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Flags returns the Flags bitfield.
func (s *Dylib_reference) Flags() uint32 {
	return (s.bitfield0 >> 24) & ((1 << 8) - 1)
}

// SetFlags updates the Flags bitfield.
func (s *Dylib_reference) SetFlags(v uint32) {
	const mask uint32 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 24)) | ((v & mask) << 24)
}

// Dylib_table_of_contents
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dylib_table_of_contents
type Dylib_table_of_contents struct {
	Symbol_index uint32 // An index into the symbol table indicating the defined external symbol to which this entry refers.
	Module_index uint32
}

// Dylinker_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dylinker_command
type Dylinker_command struct {
	Cmd     uint32
	Cmdsize uint32
	Name    [1]uint32
}

// Dysymtab_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/dysymtab_command
type Dysymtab_command struct {
	Cmd            uint32 // Common to all load command structures. For this structure, set to `LC_DYSYMTAB`.
	Cmdsize        uint32
	Ilocalsym      uint32
	Nlocalsym      uint32
	Iextdefsym     uint32
	Nextdefsym     uint32
	Iundefsym      uint32
	Nundefsym      uint32
	Tocoff         uint32
	Ntoc           uint32
	Modtaboff      uint32
	Nmodtab        uint32
	Extrefsymoff   uint32 // An integer indicating the byte offset from the start of the file to the external reference table data.
	Nextrefsyms    uint32
	Indirectsymoff uint32
	Nindirectsyms  uint32
	Extreloff      uint32 // An integer indicating the byte offset from the start of the file to the external relocation table data.
	Nextrel        uint32
	Locreloff      uint32
	Nlocrel        uint32
}

// Ecc_event
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ecc_event
type Ecc_event struct {
	Id    uint8
	Count uint8
	Data  [8]uint64
}

// Efi_aurr_extended_panic_log
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/efi_aurr_extended_panic_log
type Efi_aurr_extended_panic_log struct {
	Efi_aurr_extended_log_buf [1310456]int8
	Efi_aurr_log_tail         uint32
	Efi_aurr_log_head         uint32
}

// Efi_aurr_panic_header
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/efi_aurr_panic_header
type Efi_aurr_panic_header struct {
	Efi_aurr_magic            uint32
	Efi_aurr_crc              uint32
	Efi_aurr_version          uint32
	Efi_aurr_reset_cause      uint32
	Efi_aurr_reset_log_offset uint32
	Efi_aurr_reset_log_len    uint32
}

// Embedded_panic_header
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/embedded_panic_header
type Embedded_panic_header struct {
	Eph_magic                  uint32
	Eph_crc                    uint32
	Eph_version                uint32
	Eph_panic_flags            Eph_panic_flags_t
	Eph_panic_log_offset       uint32
	Eph_panic_log_len          uint32
	Eph_stackshot_offset       uint32
	Eph_stackshot_len          uint32
	Eph_other_log_offset       uint32
	Eph_other_log_len          uint32
	bitfield0                  uint64
	Eph_os_version             [32]int8
	Eph_macos_version          [32]int8
	Eph_bootsessionuuid_string [37]int8
	Eph_roots_installed        uint64
	Eph_ext_paniclog_offset    uint32
	Eph_ext_paniclog_len       uint32
	Eph_panic_initiator_offset uint32
	Eph_panic_initiator_len    uint32
	Eph_soc_id                 uint32
	Eph_soc_rev                uint32
	Eph_product                [32]int8
	Eph_kernel_version         [512]int8
	Eph_platformECID           uint64
	Eph_time_secs              uint64
	Eph_time_usecs             uint64
	Eph_device_target_type     [16]int8
	Eph_device_model_type      [32]int8
	Eph_panic_info_tracker     [4]uint32
}

// Eph_x86_power_state returns the Eph_x86_power_state bitfield.
func (s *Embedded_panic_header) Eph_x86_power_state() uint64 {
	return (s.bitfield0 >> 0) & ((1 << 8) - 1)
}

// SetEph_x86_power_state updates the Eph_x86_power_state bitfield.
func (s *Embedded_panic_header) SetEph_x86_power_state(v uint64) {
	const mask uint64 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Eph_x86_efi_boot_state returns the Eph_x86_efi_boot_state bitfield.
func (s *Embedded_panic_header) Eph_x86_efi_boot_state() uint64 {
	return (s.bitfield0 >> 8) & ((1 << 8) - 1)
}

// SetEph_x86_efi_boot_state updates the Eph_x86_efi_boot_state bitfield.
func (s *Embedded_panic_header) SetEph_x86_efi_boot_state(v uint64) {
	const mask uint64 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 8)) | ((v & mask) << 8)
}

// Eph_x86_system_state returns the Eph_x86_system_state bitfield.
func (s *Embedded_panic_header) Eph_x86_system_state() uint64 {
	return (s.bitfield0 >> 16) & ((1 << 8) - 1)
}

// SetEph_x86_system_state updates the Eph_x86_system_state bitfield.
func (s *Embedded_panic_header) SetEph_x86_system_state(v uint64) {
	const mask uint64 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 16)) | ((v & mask) << 16)
}

// Eph_x86_unused_bits returns the Eph_x86_unused_bits bitfield.
func (s *Embedded_panic_header) Eph_x86_unused_bits() uint64 {
	return (s.bitfield0 >> 24) & ((1 << 40) - 1)
}

// SetEph_x86_unused_bits updates the Eph_x86_unused_bits bitfield.
func (s *Embedded_panic_header) SetEph_x86_unused_bits(v uint64) {
	const mask uint64 = (1 << 40) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 24)) | ((v & mask) << 24)
}

// Encryption_info_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/encryption_info_command
type Encryption_info_command struct {
	Cmd       uint32
	Cmdsize   uint32
	Cryptoff  uint32
	Cryptsize uint32
	Cryptid   uint32
}

// Encryption_info_command_64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/encryption_info_command_64
type Encryption_info_command_64 struct {
	Cmd       uint32
	Cmdsize   uint32
	Cryptoff  uint32
	Cryptsize uint32
	Cryptid   uint32
	Pad       uint32
}

// Entry_point_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/entry_point_command
type Entry_point_command struct {
	Cmd       uint32
	Cmdsize   uint32
	Entryoff  uint64
	Stacksize uint64
}

// Esp
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/esp
type Esp struct {
	Esp_spi U_int32_t
}

// Esptail
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/esptail
type Esptail struct {
	Esp_padlen U_int8_t
	Esp_nxt    U_int8_t
}

// Ether_arp
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ether_arp
type Ether_arp struct {
	Ea_hdr  Arphdr
	Arp_sha [6]U_char
	Arp_spa [4]U_char
	Arp_tha [6]U_char
	Arp_tpa [4]U_char
}

// Ether_vlan_header
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ether_vlan_header
type Ether_vlan_header struct {
	Evl_dhost       [6]U_char
	Evl_shost       [6]U_char
	Evl_encap_proto U_int16_t
	Evl_tag         U_int16_t
	Evl_proto       U_int16_t
}

// Exclave_addressspace_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/exclave_addressspace_info
type Exclave_addressspace_info struct {
	Eas_id       uint64
	Eas_flags    uint64
	Eas_layoutid uint64
	Eas_slide    uint64
	Eas_asroot   uint64
}

// Exclave_ipcstackentry_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/exclave_ipcstackentry_info
type Exclave_ipcstackentry_info struct {
	Eise_asid         uint64
	Eise_tnid         uint64
	Eise_invocationid uint64
	Eise_flags        uint64
}

// Exclave_scresult_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/exclave_scresult_info
type Exclave_scresult_info struct {
	Esc_id    uint64
	Esc_flags uint64
}

// Exclave_textlayout_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/exclave_textlayout_info
type Exclave_textlayout_info struct {
	Layout_id         uint64
	Etl_flags         uint64
	Sharedcache_index uint32
}

// Exclave_textlayout_info_v1
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/exclave_textlayout_info_v1
type Exclave_textlayout_info_v1 struct {
	Layout_id uint64
	Etl_flags uint64
}

// Exclave_textlayout_segment
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/exclave_textlayout_segment
type Exclave_textlayout_segment struct {
	LayoutSegment_uuid        [16]uint8
	LayoutSegment_loadAddress uint64
}

// Exclave_textlayout_segment_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/exclave_textlayout_segment_v2
type Exclave_textlayout_segment_v2 struct {
	LayoutSegment_uuid           [16]uint8
	LayoutSegment_loadAddress    uint64
	LayoutSegment_rawLoadAddress uint64
}

// Exit_reason_snapshot
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/exit_reason_snapshot
type Exit_reason_snapshot struct {
	Ers_namespace uint32
	Ers_code      uint64
	Ers_flags     uint64
}

// Fairplay_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/fairplay_subsystem-4tk
type Fairplay_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [1]unsafe.Pointer
}

// Fat_arch - Describes the location within the binary of an object file targeted at a single architecture. Declared in `/usr/include/mach-o/fat.h`.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/fat_arch
type Fat_arch struct {
	Cputype    int32
	Cpusubtype int32  // An enumeration value of type `cpu_subtype_t`. Specifies the specific member of the CPU family on which this entry may be used or a constant specifying all members.
	Offset     uint32 // Offset to the beginning of the data for this CPU.
	Size       uint32 // Size of the data for this CPU.
	Align      uint32 // The power of 2 alignment for the offset of the object file for the architecture specified in `cputype` within the binary. This is required to ensure that, if this binary is changed, the contents it retains are correctly aligned for virtual memory paging and other uses.

}

// Fat_header
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/fat_header
type Fat_header struct {
	Magic     uint32 // An integer containing the value `0xCAFEBABE` in big-endian byte order format. On a big-endian host CPU, this can be validated using the constant `FAT_MAGIC`; on a little-endian host CPU, it can be validated using the constant `FAT_CIGAM`.
	Nfat_arch uint32 // An integer specifying the number of [fat_arch](<https://developer.apple.com/documentation/kernel/fat_arch>) data structures that follow. This is the number of architectures contained in this binary.

}

// Fdisk_part
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/fdisk_part
type Fdisk_part struct {
	Bootid  uint8
	Beghead uint8
	Begsect uint8
	Begcyl  uint8
	Systid  uint8
	Endhead uint8
	Endsect uint8
	Endcyl  uint8
	Relsect uint32
	Numsect uint32
}

// Fileset_entry_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/fileset_entry_command
type Fileset_entry_command struct {
	Cmd      uint32
	Cmdsize  uint32
	Vmaddr   uint64
	Fileoff  uint64
	Entry_id [1]uint32
	Reserved uint32
}

// Flock
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/flock
type Flock struct {
	L_start  int64
	L_len    int64
	L_pid    int32
	L_type   int16
	L_whence int16
}

// Flocktimeout
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/flocktimeout
type Flocktimeout struct {
	Fl      Flock
	Timeout Timespec
}

// Frmrinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/frmrinfo
type Frmrinfo struct {
	Frmr_rej_pdu0    U_int8_t
	Frmr_rej_pdu1    U_int8_t
	Frmr_control     U_int8_t
	Frmr_control_ext U_int8_t
	Frmr_cause       U_int8_t
}

// Fssearchblock
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/fssearchblock
type Fssearchblock struct {
	Returnattrs         *Attrlist
	Returnbuffer        unsafe.Pointer
	Returnbuffersize    uintptr
	Maxmatches          U_long
	Timelimit           Timeval
	Searchparams1       unsafe.Pointer
	Sizeofsearchparams1 uintptr
	Searchparams2       unsafe.Pointer
	Sizeofsearchparams2 uintptr
	Searchattrs         Attrlist
}

// Fvmfile_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/fvmfile_command
type Fvmfile_command struct {
	Cmd         uint32
	Cmdsize     uint32
	Name        [1]uint32
	Header_addr uint32
}

// Fvmlib
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/fvmlib
type Fvmlib struct {
	Name          [1]uint32
	Minor_version uint32
	Header_addr   uint32
}

// Fvmlib_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/fvmlib_command
type Fvmlib_command struct {
	Cmd     uint32
	Cmdsize uint32
	Fvmlib  Fvmlib
}

// Gpt_ent
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/gpt_ent
type Gpt_ent struct {
	Ent_type      [16]uint8
	Ent_uuid      [16]uint8
	Ent_lba_start uint64
	Ent_lba_end   uint64
	Ent_attr      uint64
	Ent_name      [36]uint16
}

// Gpt_hdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/gpt_hdr
type Gpt_hdr struct {
	Hdr_sig       [8]uint8
	Hdr_revision  uint32
	Hdr_size      uint32
	Hdr_crc_self  uint32
	__reserved    uint32
	Hdr_lba_self  uint64
	Hdr_lba_alt   uint64
	Hdr_lba_start uint64
	Hdr_lba_end   uint64
	Hdr_uuid      [16]uint8
	Hdr_lba_table uint64
	Hdr_entries   uint32
	Hdr_entsz     uint32
	Hdr_crc_table uint32
	Padding       uint32
}

// Group_req
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/group_req
type Group_req struct {
	Gr_interface uint32
	Gr_group     [16]uint64
}

// Group_source_req
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/group_source_req
type Group_source_req struct {
	Gsr_interface uint32
	Gsr_group     [16]uint64
	Gsr_source    [16]uint64
}

// Hfs_mount_args
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/hfs_mount_args
type Hfs_mount_args struct {
	Hfs_uid              uint32
	Hfs_gid              uint32
	Hfs_mask             uint16
	Hfs_encoding         U_int32_t
	Hfs_timezone         Timezone
	Flags                int32
	Journal_tbuffer_size int32
	Journal_flags        int32
	Journal_disable      int32
}

// Icmp
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/icmp
type Icmp struct {
	Icmp_type  U_char
	Icmp_code  U_char
	Icmp_cksum U_short
	Icmp_hun   [1]uint32
	Icmp_dun   [5]uint32
}

// Icmp6_filter
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/icmp6_filter
type Icmp6_filter struct {
	Icmp6_filt [8]U_int32_t
}

// Icmp6_hdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/icmp6_hdr
type Icmp6_hdr struct {
	Icmp6_type   U_int8_t
	Icmp6_code   U_int8_t
	Icmp6_cksum  U_int16_t
	Icmp6_dataun [4]byte
}

// Icmp6_ifstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/icmp6_ifstat
type Icmp6_ifstat struct {
	Ifs6_in_msg              U_quad_t
	Ifs6_in_error            U_quad_t
	Ifs6_in_dstunreach       U_quad_t
	Ifs6_in_adminprohib      U_quad_t
	Ifs6_in_timeexceed       U_quad_t
	Ifs6_in_paramprob        U_quad_t
	Ifs6_in_pkttoobig        U_quad_t
	Ifs6_in_echo             U_quad_t
	Ifs6_in_echoreply        U_quad_t
	Ifs6_in_routersolicit    U_quad_t
	Ifs6_in_routeradvert     U_quad_t
	Ifs6_in_neighborsolicit  U_quad_t
	Ifs6_in_neighboradvert   U_quad_t
	Ifs6_in_redirect         U_quad_t
	Ifs6_in_mldquery         U_quad_t
	Ifs6_in_mldreport        U_quad_t
	Ifs6_in_mlddone          U_quad_t
	Ifs6_out_msg             U_quad_t
	Ifs6_out_error           U_quad_t
	Ifs6_out_dstunreach      U_quad_t
	Ifs6_out_adminprohib     U_quad_t
	Ifs6_out_timeexceed      U_quad_t
	Ifs6_out_paramprob       U_quad_t
	Ifs6_out_pkttoobig       U_quad_t
	Ifs6_out_echo            U_quad_t
	Ifs6_out_echoreply       U_quad_t
	Ifs6_out_routersolicit   U_quad_t
	Ifs6_out_routeradvert    U_quad_t
	Ifs6_out_neighborsolicit U_quad_t
	Ifs6_out_neighboradvert  U_quad_t
	Ifs6_out_redirect        U_quad_t
	Ifs6_out_mldquery        U_quad_t
	Ifs6_out_mldreport       U_quad_t
	Ifs6_out_mlddone         U_quad_t
}

// Icmp6_namelookup
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/icmp6_namelookup
type Icmp6_namelookup struct {
	Icmp6_nl_hdr   Icmp6_hdr
	Icmp6_nl_nonce [8]U_int8_t
	Icmp6_nl_ttl   int32
}

// Icmp6_nodeinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/icmp6_nodeinfo
type Icmp6_nodeinfo struct {
	Icmp6_ni_hdr   Icmp6_hdr
	Icmp6_ni_nonce [8]U_int8_t
}

// Icmp6_router_renum
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/icmp6_router_renum
type Icmp6_router_renum struct {
	Rr_hdr      Icmp6_hdr
	Rr_segnum   U_int8_t
	Rr_flags    U_int8_t
	Rr_maxdelay U_int16_t
	Rr_reserved U_int32_t
}

// Icmp6errstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/icmp6errstat
type Icmp6errstat struct {
	Icp6errs_dst_unreach_noroute     U_quad_t
	Icp6errs_dst_unreach_admin       U_quad_t
	Icp6errs_dst_unreach_beyondscope U_quad_t
	Icp6errs_dst_unreach_addr        U_quad_t
	Icp6errs_dst_unreach_noport      U_quad_t
	Icp6errs_packet_too_big          U_quad_t
	Icp6errs_time_exceed_transit     U_quad_t
	Icp6errs_time_exceed_reassembly  U_quad_t
	Icp6errs_paramprob_header        U_quad_t
	Icp6errs_paramprob_nextheader    U_quad_t
	Icp6errs_paramprob_option        U_quad_t
	Icp6errs_redirect                U_quad_t
	Icp6errs_unknown                 U_quad_t
}

// Icmp6stat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/icmp6stat
type Icmp6stat struct {
	Icp6s_error         U_quad_t
	Icp6s_canterror     U_quad_t
	Icp6s_toofreq       U_quad_t
	Icp6s_outhist       [256]U_quad_t
	Icp6s_badcode       U_quad_t
	Icp6s_tooshort      U_quad_t
	Icp6s_checksum      U_quad_t
	Icp6s_badlen        U_quad_t
	Icp6s_reflect       U_quad_t
	Icp6s_inhist        [256]U_quad_t
	Icp6s_nd_toomanyopt U_quad_t
	Icp6s_outerrhist    Icmp6errstat
	Icp6s_pmtuchg       U_quad_t
	Icp6s_nd_badopt     U_quad_t
	Icp6s_badns         U_quad_t
	Icp6s_badna         U_quad_t
	Icp6s_badrs         U_quad_t
	Icp6s_badra         U_quad_t
	Icp6s_badredirect   U_quad_t
	Icp6s_rfc6980_drop  U_quad_t
	Icp6s_badpkttoobig  U_quad_t
}

// Icmp_ra_addr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/icmp_ra_addr
type Icmp_ra_addr struct {
	Ira_addr       U_int32_t
	Ira_preference U_int32_t
}

// Icmpstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/icmpstat
type Icmpstat struct {
	Icps_error        U_int32_t
	Icps_oldshort     U_int32_t
	Icps_oldicmp      U_int32_t
	Icps_outhist      [41]U_int32_t
	Icps_badcode      U_int32_t
	Icps_tooshort     U_int32_t
	Icps_checksum     U_int32_t
	Icps_badlen       U_int32_t
	Icps_reflect      U_int32_t
	Icps_inhist       [41]U_int32_t
	Icps_bmcastecho   U_int32_t
	Icps_bmcasttstamp U_int32_t
}

// Ident_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ident_command
type Ident_command struct {
	Cmd     uint32
	Cmdsize uint32
}

// If_agentidreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_agentidreq
type If_agentidreq struct {
	Ifar_name [16]int8
	Ifar_uuid [16]uint8
}

// If_agentidsreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_agentidsreq
type If_agentidsreq struct {
	Ifar_name  [16]int8
	Ifar_count U_int32_t
	Ifar_uuids *[16]byte
}

// If_bandwidths
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_bandwidths
type If_bandwidths struct {
	Eff_bw uint64
	Max_bw uint64
}

// If_cellular_status
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_cellular_status
type If_cellular_status struct {
	If_cell_u [104]byte
}

// If_cellular_status_v1
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_cellular_status_v1
type If_cellular_status_v1 struct {
	Valid_bitmask          U_int32_t
	Link_quality_metric    U_int32_t
	Ul_effective_bandwidth U_int32_t
	Ul_max_bandwidth       U_int32_t
	Ul_min_latency         U_int32_t
	Ul_effective_latency   U_int32_t
	Ul_max_latency         U_int32_t
	Ul_retxt_level         U_int32_t
	Ul_bytes_lost          U_int32_t
	Ul_min_queue_size      U_int32_t
	Ul_avg_queue_size      U_int32_t
	Ul_max_queue_size      U_int32_t
	Dl_effective_bandwidth U_int32_t
	Dl_max_bandwidth       U_int32_t
	Config_inactivity_time U_int32_t
	Config_backoff_time    U_int32_t
	Mss_recommended        U_int16_t
	Reserved_1             U_int16_t
	Reserved_2             U_int32_t
	Reserved_3             U_int64_t
	Reserved_4             U_int64_t
	Reserved_5             U_int64_t
	Reserved_6             U_int64_t
}

// If_clat46req
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_clat46req
type If_clat46req struct {
	Ifclat46_name [16]int8
	Ifclat46_addr If_ipv6_address
}

// If_clonereq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_clonereq
type If_clonereq struct {
	Ifcr_total  int32
	Ifcr_count  int32
	Ifcr_buffer *byte
}

// If_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_data
type If_data struct {
	Ifi_type       U_char
	Ifi_typelen    U_char
	Ifi_physical   U_char
	Ifi_addrlen    U_char
	Ifi_hdrlen     U_char
	Ifi_recvquota  U_char
	Ifi_xmitquota  U_char
	Ifi_unused1    U_char
	Ifi_mtu        U_int32_t
	Ifi_metric     U_int32_t
	Ifi_baudrate   U_int32_t
	Ifi_ipackets   U_int32_t
	Ifi_ierrors    U_int32_t
	Ifi_opackets   U_int32_t
	Ifi_oerrors    U_int32_t
	Ifi_collisions U_int32_t
	Ifi_ibytes     U_int32_t
	Ifi_obytes     U_int32_t
	Ifi_imcasts    U_int32_t
	Ifi_omcasts    U_int32_t
	Ifi_iqdrops    U_int32_t
	Ifi_noproto    U_int32_t
	Ifi_recvtiming U_int32_t
	Ifi_xmittiming U_int32_t
	Ifi_lastchange Timeval32
	Ifi_unused2    U_int32_t
	Ifi_hwassist   U_int32_t
	Ifi_reserved1  U_int32_t
	Ifi_reserved2  U_int32_t
}

// If_data64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_data64
type If_data64 struct {
	Ifi_type       U_char
	Ifi_typelen    U_char
	Ifi_physical   U_char
	Ifi_addrlen    U_char
	Ifi_hdrlen     U_char
	Ifi_recvquota  U_char
	Ifi_xmitquota  U_char
	Ifi_unused1    U_char
	Ifi_mtu        U_int32_t
	Ifi_metric     U_int32_t
	Ifi_baudrate   U_int64_t
	Ifi_ipackets   U_int64_t
	Ifi_ierrors    U_int64_t
	Ifi_opackets   U_int64_t
	Ifi_oerrors    U_int64_t
	Ifi_collisions U_int64_t
	Ifi_ibytes     U_int64_t
	Ifi_obytes     U_int64_t
	Ifi_imcasts    U_int64_t
	Ifi_omcasts    U_int64_t
	Ifi_iqdrops    U_int64_t
	Ifi_noproto    U_int64_t
	Ifi_recvtiming U_int32_t
	Ifi_xmittiming U_int32_t
	Ifi_lastchange Timeval32
}

// If_data_extended
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_data_extended
type If_data_extended struct {
	Ifi_alignerrs U_int64_t
	Ifi_dt_bytes  U_int64_t
	Ifi_fpackets  U_int64_t
	Ifi_fbytes    U_int64_t
	Reserved      [12]U_int64_t
}

// If_descreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_descreq
type If_descreq struct {
	Ifdr_name [16]int8
	Ifdr_len  U_int32_t
	Ifdr_desc [128]U_int8_t
}

// If_description
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_description
type If_description struct {
	Ifd_maxlen U_int32_t
	Ifd_len    U_int32_t
	Ifd_desc   *U_int8_t
}

// If_interface_state
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_interface_state
type If_interface_state struct {
	Valid_bitmask          U_int8_t
	Rrc_state              U_int8_t
	Lqm_state              int8
	Interface_availability U_int8_t
}

// If_ipv6_address
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_ipv6_address
type If_ipv6_address struct {
	V6_address   [4]uint32
	V6_prefixlen uint32
}

// If_latencies
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_latencies
type If_latencies struct {
	Eff_lt U_int64_t
	Max_lt U_int64_t
}

// If_lim_perf_stat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_lim_perf_stat
type If_lim_perf_stat struct {
	Lim_dl_max_bandwidth     U_int64_t
	Lim_ul_max_bandwidth     U_int64_t
	Lim_total_txpkts         U_int64_t
	Lim_total_rxpkts         U_int64_t
	Lim_total_retxpkts       U_int64_t
	Lim_packet_loss_percent  U_int64_t
	Lim_total_oopkts         U_int64_t
	Lim_packet_ooo_percent   U_int64_t
	Lim_rtt_variance         U_int64_t
	Lim_rtt_average          U_int64_t
	Lim_rtt_min              U_int64_t
	Lim_conn_timeouts        U_int64_t
	Lim_conn_attempts        U_int64_t
	Lim_conn_timeout_percent U_int64_t
	Lim_bk_txpkts            U_int64_t
	bitfield15               uint8
}

// Lim_dl_detected returns the Lim_dl_detected bitfield.
func (s *If_lim_perf_stat) Lim_dl_detected() uint8 {
	return (s.bitfield15 >> 0) & ((1 << 1) - 1)
}

// SetLim_dl_detected updates the Lim_dl_detected bitfield.
func (s *If_lim_perf_stat) SetLim_dl_detected(v uint8) {
	const mask uint8 = (1 << 1) - 1
	s.bitfield15 = (s.bitfield15 &^ (mask << 0)) | ((v & mask) << 0)
}

// Lim_ul_detected returns the Lim_ul_detected bitfield.
func (s *If_lim_perf_stat) Lim_ul_detected() uint8 {
	return (s.bitfield15 >> 1) & ((1 << 1) - 1)
}

// SetLim_ul_detected updates the Lim_ul_detected bitfield.
func (s *If_lim_perf_stat) SetLim_ul_detected(v uint8) {
	const mask uint8 = (1 << 1) - 1
	s.bitfield15 = (s.bitfield15 &^ (mask << 1)) | ((v & mask) << 1)
}

// If_link_status
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_link_status
type If_link_status struct {
	Ifsr_version U_int32_t
	Ifsr_len     U_int32_t
	Ifsr_u       [112]byte
}

// If_linkheuristics
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_linkheuristics
type If_linkheuristics struct {
	Iflh_link_heuristics_cnt      U_int64_t
	Iflh_link_heuristics_time     U_int64_t
	Iflh_congested_link_cnt       U_int64_t
	Iflh_congested_link_time      U_int64_t
	Iflh_lqm_good_cnt             U_int64_t
	Iflh_lqm_good_time            U_int64_t
	Iflh_lqm_poor_cnt             U_int64_t
	Iflh_lqm_poor_time            U_int64_t
	Iflh_lqm_min_viable_cnt       U_int64_t
	Iflh_lqm_min_viable_time      U_int64_t
	Iflh_lqm_bad_cnt              U_int64_t
	Iflh_lqm_bad_time             U_int64_t
	Iflh_tcp_linkheur_stealthdrop U_int64_t
	Iflh_tcp_linkheur_noackpri    U_int64_t
	Iflh_tcp_linkheur_comprxmt    U_int64_t
	Iflh_tcp_linkheur_synrxmt     U_int64_t
	Iflh_tcp_linkheur_rxmtfloor   U_int64_t
	Iflh_udp_linkheur_stealthdrop U_int64_t
}

// If_linkparamsreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_linkparamsreq
type If_linkparamsreq struct {
	Iflpr_name               [16]int8
	Iflpr_flags              U_int32_t
	Iflpr_output_sched       U_int32_t
	Iflpr_output_tbr_rate    U_int64_t
	Iflpr_output_tbr_percent U_int32_t
	Iflpr_input_tbr_rate     U_int64_t
	Iflpr_output_bw          If_bandwidths
	Iflpr_input_bw           If_bandwidths
	Iflpr_output_lt          If_latencies
	Iflpr_input_lt           If_latencies
	Iflpr_input_netem        If_netem_params
	Iflpr_output_netem       If_netem_params
}

// If_msghdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_msghdr
type If_msghdr struct {
	Ifm_msglen  uint16
	Ifm_version uint8
	Ifm_type    uint8
	Ifm_addrs   int32
	Ifm_flags   int32
	Ifm_index   uint16
	Ifm_data    If_data
}

// If_msghdr2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_msghdr2
type If_msghdr2 struct {
	Ifm_msglen     U_short
	Ifm_version    U_char
	Ifm_type       U_char
	Ifm_addrs      int32
	Ifm_flags      int32
	Ifm_index      U_short
	Ifm_snd_len    int32
	Ifm_snd_maxlen int32
	Ifm_snd_drops  int32
	Ifm_timer      int32
	Ifm_data       If_data64
}

// If_nat64req
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_nat64req
type If_nat64req struct {
	Ifnat64_name     [16]int8
	Ifnat64_prefixes [4]Ipv6_prefix
}

// If_netem_params
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_netem_params
type If_netem_params struct {
	Ifnetem_model            If_netem_model_t
	Ifnetem_bandwidth_bps    uint64
	Ifnetem_latency_ms       uint32
	Ifnetem_jitter_ms        uint32
	Ifnetem_corruption_p     uint32
	Ifnetem_duplication_p    uint32
	Ifnetem_loss_p_gr_gl     uint32
	Ifnetem_loss_p_gr_bl     uint32
	Ifnetem_loss_p_bl_br     uint32
	Ifnetem_loss_p_bl_gr     uint32
	Ifnetem_loss_p_br_bl     uint32
	Ifnetem_loss_recovery_ms uint32
	Ifnetem_reordering_p     uint32
	Ifnetem_reordering_ms    uint32
	Ifnetem_output_ival_ms   uint32
}

// If_netidreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_netidreq
type If_netidreq struct {
	Ifnetid_name [16]int8
	Ifnetid_len  U_int8_t
	Ifnetid      [32]U_int8_t
}

// If_netif_stats
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_netif_stats
type If_netif_stats struct {
	Ifn_rx_mit_interval          U_int64_t
	Ifn_rx_mit_mode              U_int32_t
	Ifn_rx_mit_packets_avg       U_int32_t
	Ifn_rx_mit_packets_min       U_int32_t
	Ifn_rx_mit_packets_max       U_int32_t
	Ifn_rx_mit_bytes_avg         U_int32_t
	Ifn_rx_mit_bytes_min         U_int32_t
	Ifn_rx_mit_bytes_max         U_int32_t
	Ifn_rx_mit_cfg_idx           U_int32_t
	Ifn_rx_mit_cfg_packets_lowat U_int32_t
	Ifn_rx_mit_cfg_packets_hiwat U_int32_t
	Ifn_rx_mit_cfg_bytes_lowat   U_int32_t
	Ifn_rx_mit_cfg_bytes_hiwat   U_int32_t
	Ifn_rx_mit_cfg_interval      U_int32_t
}

// If_nexusreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_nexusreq
type If_nexusreq struct {
	Ifnr_name       [16]int8
	Ifnr_flags      uint64
	Ifnr_netif      [16]uint8
	Ifnr_flowswitch [16]uint8
	Ifnr_reserved   [5]uint64
}

// If_nsreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_nsreq
type If_nsreq struct {
	Ifnsr_name   [16]int8
	Ifnsr_family U_int8_t
	Ifnsr_len    U_int8_t
	Ifnsr_flags  U_int16_t
	Ifnsr_data   [20]U_int8_t
}

// If_order
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_order
type If_order struct {
	Ifo_count           U_int32_t
	Ifo_reserved        U_int32_t
	Ifo_ordered_indices Mach_vm_address_t
}

// If_packet_stats
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_packet_stats
type If_packet_stats struct {
	Ifi_tcp_badformat      U_int64_t
	Ifi_tcp_unspecv6       U_int64_t
	Ifi_tcp_synfin         U_int64_t
	Ifi_tcp_badformatipsec U_int64_t
	Ifi_tcp_noconnnolist   U_int64_t
	Ifi_tcp_noconnlist     U_int64_t
	Ifi_tcp_listbadsyn     U_int64_t
	Ifi_tcp_icmp6unreach   U_int64_t
	Ifi_tcp_deprecate6     U_int64_t
	Ifi_tcp_rstinsynrcv    U_int64_t
	Ifi_tcp_ooopacket      U_int64_t
	Ifi_tcp_dospacket      U_int64_t
	Ifi_tcp_cleanup        U_int64_t
	Ifi_tcp_synwindow      U_int64_t
	Reserved               [4]U_int64_t
	Ifi_udp_port_unreach   U_int64_t
	Ifi_udp_faithprefix    U_int64_t
	Ifi_udp_port0          U_int64_t
	Ifi_udp_badlength      U_int64_t
	Ifi_udp_badchksum      U_int64_t
	Ifi_udp_badmcast       U_int64_t
	Ifi_udp_cleanup        U_int64_t
	Ifi_udp_badipsec       U_int64_t
}

// If_protolistreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_protolistreq
type If_protolistreq struct {
	Ifpl_name     [16]int8
	Ifpl_count    U_int32_t
	Ifpl_reserved U_int32_t
	Ifpl_list     *U_int32_t
}

// If_qstatsreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_qstatsreq
type If_qstatsreq struct {
	Ifqr_name    [16]int8
	Ifqr_grp_idx U_int32_t
	Ifqr_slot    U_int32_t
	Ifqr_buf     unsafe.Pointer
	Ifqr_len     int32
}

// If_rxpoll_stats
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_rxpoll_stats
type If_rxpoll_stats struct {
	Ifi_poll_off_req       U_int32_t
	Ifi_poll_off_err       U_int32_t
	Ifi_poll_on_req        U_int32_t
	Ifi_poll_on_err        U_int32_t
	Ifi_poll_wakeups_avg   U_int32_t
	Ifi_poll_wakeups_lowat U_int32_t
	Ifi_poll_wakeups_hiwat U_int32_t
	Ifi_poll_packets       U_int64_t
	Ifi_poll_packets_avg   U_int32_t
	Ifi_poll_packets_min   U_int32_t
	Ifi_poll_packets_max   U_int32_t
	Ifi_poll_packets_lowat U_int32_t
	Ifi_poll_packets_hiwat U_int32_t
	Ifi_poll_bytes         U_int64_t
	Ifi_poll_bytes_avg     U_int32_t
	Ifi_poll_bytes_min     U_int32_t
	Ifi_poll_bytes_max     U_int32_t
	Ifi_poll_bytes_lowat   U_int32_t
	Ifi_poll_bytes_hiwat   U_int32_t
	Ifi_poll_packets_limit U_int32_t
	Ifi_poll_interval_time U_int64_t
}

// If_tcp_ecn_perf_stat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_tcp_ecn_perf_stat
type If_tcp_ecn_perf_stat struct {
	Total_txpkts      U_int64_t
	Total_rxmitpkts   U_int64_t
	Total_rxpkts      U_int64_t
	Total_oopkts      U_int64_t
	Total_reorderpkts U_int64_t
	Rtt_avg           U_int64_t
	Rtt_var           U_int64_t
	Sack_episodes     U_int64_t
	Rxmit_drop        U_int64_t
	Rst_drop          U_int64_t
	Oo_percent        U_int64_t
	Reorder_percent   U_int64_t
	Rxmit_percent     U_int64_t
}

// If_tcp_ecn_stat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_tcp_ecn_stat
type If_tcp_ecn_stat struct {
	Timestamp             U_int64_t
	Ecn_client_setup      U_int64_t
	Ecn_server_setup      U_int64_t
	Ecn_client_success    U_int64_t
	Ecn_server_success    U_int64_t
	Ecn_peer_nosupport    U_int64_t
	Ecn_syn_lost          U_int64_t
	Ecn_synack_lost       U_int64_t
	Ecn_recv_ce           U_int64_t
	Ecn_recv_ece          U_int64_t
	Ecn_conn_recv_ce      U_int64_t
	Ecn_conn_recv_ece     U_int64_t
	Ecn_conn_plnoce       U_int64_t
	Ecn_conn_plce         U_int64_t
	Ecn_conn_noplce       U_int64_t
	Ecn_fallback_synloss  U_int64_t
	Ecn_fallback_reorder  U_int64_t
	Ecn_fallback_ce       U_int64_t
	Ecn_off_conn          U_int64_t
	Ecn_total_conn        U_int64_t
	Ecn_fallback_droprst  U_int64_t
	Ecn_fallback_droprxmt U_int64_t
	Ecn_fallback_synrst   U_int64_t
	Ecn_on                If_tcp_ecn_perf_stat
	Ecn_off               If_tcp_ecn_perf_stat
}

// If_tdmreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_tdmreq
type If_tdmreq struct {
	Iftdm_name  [16]int8
	Iftdm_len   U_int32_t
	Iftdm_table unsafe.Pointer
}

// If_throttlereq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_throttlereq
type If_throttlereq struct {
	Ifthr_name  [16]int8
	Ifthr_level U_int32_t
}

// If_traffic_class
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_traffic_class
type If_traffic_class struct {
	Ifi_ibepackets U_int64_t
	Ifi_ibebytes   U_int64_t
	Ifi_obepackets U_int64_t
	Ifi_obebytes   U_int64_t
	Ifi_ibkpackets U_int64_t
	Ifi_ibkbytes   U_int64_t
	Ifi_obkpackets U_int64_t
	Ifi_obkbytes   U_int64_t
	Ifi_ivipackets U_int64_t
	Ifi_ivibytes   U_int64_t
	Ifi_ovipackets U_int64_t
	Ifi_ovibytes   U_int64_t
	Ifi_ivopackets U_int64_t
	Ifi_ivobytes   U_int64_t
	Ifi_ovopackets U_int64_t
	Ifi_ovobytes   U_int64_t
	Ifi_ipvpackets U_int64_t
	Ifi_ipvbytes   U_int64_t
	Ifi_opvpackets U_int64_t
	Ifi_opvbytes   U_int64_t
}

// If_wifi_status
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_wifi_status
type If_wifi_status struct {
	If_wifi_u [112]byte
}

// If_wifi_status_v1
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/if_wifi_status_v1
type If_wifi_status_v1 struct {
	Valid_bitmask          U_int32_t
	Link_quality_metric    U_int32_t
	Ul_effective_bandwidth U_int32_t
	Ul_max_bandwidth       U_int32_t
	Ul_min_latency         U_int32_t
	Ul_effective_latency   U_int32_t
	Ul_max_latency         U_int32_t
	Ul_retxt_level         U_int32_t
	Ul_bytes_lost          U_int32_t
	Ul_error_rate          U_int32_t
	Dl_effective_bandwidth U_int32_t
	Dl_max_bandwidth       U_int32_t
	Dl_min_latency         U_int32_t
	Dl_effective_latency   U_int32_t
	Dl_max_latency         U_int32_t
	Dl_error_rate          U_int32_t
	Config_frequency       U_int32_t
	Config_multicast_rate  U_int32_t
	Scan_count             U_int32_t
	Scan_duration          U_int32_t
	Reserved_1             U_int64_t
	Reserved_2             U_int64_t
	Reserved_3             U_int64_t
	Reserved_4             U_int64_t
}

// Ifa_msghdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifa_msghdr
type Ifa_msghdr struct {
	Ifam_msglen  uint16
	Ifam_version uint8
	Ifam_type    uint8
	Ifam_addrs   int32
	Ifam_flags   int32
	Ifam_index   uint16
	Ifam_metric  int32
}

// Ifaliasreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifaliasreq
type Ifaliasreq struct {
	Ifra_name      [16]int8
	Ifra_addr      [16]byte
	Ifra_broadaddr [16]byte
	Ifra_mask      [16]byte
}

// Ifdevmtu
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifdevmtu
type Ifdevmtu struct {
	Ifdm_current int32
	Ifdm_min     int32
	Ifdm_max     int32
}

// Ifdrv
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifdrv
type Ifdrv struct {
	Ifd_name [16]int8
	Ifd_cmd  uint
	Ifd_len  uintptr
	Ifd_data unsafe.Pointer
}

// Iff_filter
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iff_filter
type Iff_filter struct {
	Iff_cookie   unsafe.Pointer    // A kext defined cookie that will be passed to all filter functions.
	Iff_name     *byte             // A filter name used for debugging purposes.
	Iff_protocol Protocol_family_t // The protocol of the packets this filter is interested in. If you specify zero, packets from all protocols will be passed to the filter.
	Iff_input    unsafe.Pointer    // The filter function to handle inbound packets, may be NULL.
	Iff_output   unsafe.Pointer    // The filter function to handle outbound packets, may be NULL.
	Iff_event    unsafe.Pointer    // The filter function to handle interface events, may be null.
	Iff_ioctl    unsafe.Pointer    // The filter function to handle interface ioctls, may be null.
	Iff_detached unsafe.Pointer    // The filter function used to notify the filter that it has been detached.

}

// Ifkpi
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifkpi
type Ifkpi struct {
	Ifk_module_id uint32
	Ifk_type      uint32
	Ifk_data      [2]uint32
}

// Ifma_msghdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifma_msghdr
type Ifma_msghdr struct {
	Ifmam_msglen  uint16
	Ifmam_version uint8
	Ifmam_type    uint8
	Ifmam_addrs   int32
	Ifmam_flags   int32
	Ifmam_index   uint16
}

// Ifma_msghdr2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifma_msghdr2
type Ifma_msghdr2 struct {
	Ifmam_msglen   U_short
	Ifmam_version  U_char
	Ifmam_type     U_char
	Ifmam_addrs    int32
	Ifmam_flags    int32
	Ifmam_index    U_short
	Ifmam_refcount int32
}

// Ifmedia_description
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifmedia_description
type Ifmedia_description struct {
	Ifmt_word   int32
	Ifmt_string *byte
}

// Ifmibdata
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifmibdata
type Ifmibdata struct {
	Ifmd_name       [16]int8
	Ifmd_pcount     uint32
	Ifmd_flags      uint32
	Ifmd_snd_len    uint32
	Ifmd_snd_maxlen uint32
	Ifmd_snd_drops  uint32
	Ifmd_filler     [4]uint32
	Ifmd_data       If_data64
}

// Ifmibdata_supplemental
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifmibdata_supplemental
type Ifmibdata_supplemental struct {
	Ifmd_traffic_class If_traffic_class
	Ifmd_data_extended If_data_extended
	Ifmd_packet_stats  If_packet_stats
	Ifmd_rxpoll_stats  If_rxpoll_stats
	Ifmd_netif_stats   If_netif_stats
}

// Ifnet_attach_proto_param
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_attach_proto_param
type Ifnet_attach_proto_param struct {
	Demux_array *Ifnet_demux_desc // An array of ifnet_demux_desc structures describing the protocol.
	Demux_count U_int32_t         // The number of entries in the demux_array array.
	Input       unsafe.Pointer    // The function to be called for inbound packets.
	Pre_output  unsafe.Pointer    // The function to be called for outbound packets.
	Event       unsafe.Pointer    // The function to be called for interface events.
	Ioctl       unsafe.Pointer    // The function to be called for ioctls.
	Detached    unsafe.Pointer    // The function to be called for handling the detach.
	Resolve     unsafe.Pointer
	Send_arp    unsafe.Pointer
}

// Ifnet_attach_proto_param_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_attach_proto_param_v2
type Ifnet_attach_proto_param_v2 struct {
	Demux_array *Ifnet_demux_desc
	Demux_count U_int32_t
	Input       unsafe.Pointer
	Pre_output  unsafe.Pointer
	Event       unsafe.Pointer
	Ioctl       unsafe.Pointer
	Detached    unsafe.Pointer
	Resolve     unsafe.Pointer
	Send_arp    unsafe.Pointer
}

// Ifnet_demux_desc
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_demux_desc
type Ifnet_demux_desc struct {
	Type    U_int32_t      // The type of identifier data (i.e. ETHER_DESC_ETYPE2)
	Data    unsafe.Pointer // A pointer to an entry of type (i.e. pointer to 0x0800).
	Datalen U_int32_t      // The number of bytes of data used to describe the packet.

}

// Ifnet_init_params
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_init_params
type Ifnet_init_params struct {
	Uniqueid       unsafe.Pointer // An identifier unique to this instance of the interface.
	Uniqueid_len   U_int32_t      // The length, in bytes, of the uniqueid.
	Name           *byte          // The interface name (i.e. en).
	Unit           U_int32_t      // The interface unit number (en0's unit number is 0).
	Family         Ifnet_family_t // The interface family.
	Type           U_int32_t      // The interface type (see sys/if_types.h). Must be less than 256. For new types, use IFT_OTHER.
	Output         unsafe.Pointer // The output function for the interface. Every packet the stack attempts to send through this interface will go out through this function.
	Demux          unsafe.Pointer // The function used to determine the protocol family of an incoming packet.
	Add_proto      unsafe.Pointer // The function used to attach a protocol to this interface.
	Del_proto      unsafe.Pointer // The function used to remove a protocol from this interface.
	Check_multi    unsafe.Pointer
	Framer         unsafe.Pointer // The function used to frame outbound packets, may be NULL.
	Softc          unsafe.Pointer // Driver specific storage. This value can be retrieved from the ifnet using the ifnet_softc function.
	Ioctl          unsafe.Pointer // The function used to handle ioctls.
	Set_bpf_tap    unsafe.Pointer // The function used to set the bpf_tap function.
	Detach         unsafe.Pointer // The function called to let the driver know the interface has been detached.
	Event          unsafe.Pointer // The function to notify the interface of various interface specific kernel events.
	Broadcast_addr unsafe.Pointer // The link-layer broadcast address for this interface.
	Broadcast_len  U_int32_t      // The length of the link-layer broadcast address.

}

// Ifnet_interface_advisory
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_interface_advisory
type Ifnet_interface_advisory struct {
	Version                       uint8
	Direction                     uint8
	_reserved                     uint16
	Rate_trend_suggestion         int32
	Timestamp                     uint64
	Max_bandwidth                 uint64
	Total_byte_count              uint64
	Average_throughput            uint64
	Flushable_queue_size          uint32
	Non_flushable_queue_size      uint32
	Average_delay                 uint32
	Frequency_band                uint8
	Intermittent_state            uint8
	Estimated_intermittent_period uint16
	Single_outage_period          uint16
	Bt_coex                       uint8
	Quality_score_delay           uint8
	Quality_score_loss            uint8
	Quality_score_channel         uint8
}

// Ifnet_interface_advisory_capacity
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_interface_advisory_capacity
type Ifnet_interface_advisory_capacity struct {
	Rate_trend_suggestion    unsafe.Pointer
	Timestamp                uint64
	Max_bandwidth            uint64
	Total_byte_count         uint64
	Average_throughput       uint64
	Flushable_queue_size     uint32
	Non_flushable_queue_size uint32
	Average_delay            uint32
}

// Ifnet_interface_advisory_cell_context
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_interface_advisory_cell_context
type Ifnet_interface_advisory_cell_context struct {
	Radio_access_technology         uint8
	Reference_signal_level          int16
	Signal_level                    int16
	Signal_quality                  int8
	Uplink_bler                     uint8
	Downlink_bler                   uint8
	Bandwidth_limitation_indication uint8
	Cdrx_state                      uint8
	Cdrx_cycle                      uint16
	Estimated_outage_period         uint16
	Outage_state                    uint8
	__pad                           uint8
}

// Ifnet_interface_advisory_header
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_interface_advisory_header
type Ifnet_interface_advisory_header struct {
	Version           uint8
	Direction         IfInterfaceAdvisoryDirection
	Interface_type    IfInterfaceAdvisoryInterfaceType
	Notification_type [1]byte
}

// Ifnet_interface_advisory_wifi_context
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_interface_advisory_wifi_context
type Ifnet_interface_advisory_wifi_context struct {
	Frequency_band                IfInterfaceAdvisoryFreqBand
	Intermittent_state            uint8
	Estimated_intermittent_period uint16
	Single_outage_period          uint16
	Bt_coex                       uint8
	Quality_score_delay           uint8
	Quality_score_loss            uint8
	Quality_score_channel         uint8
	Radio_coex                    uint8
	Wlan_duty_cycle               uint16
	Wifi_observed_tx_bitrate      [6]uint32
}

// Ifnet_ip_addr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_ip_addr
type Ifnet_ip_addr struct {
	Addr8 [16]uint8
}

// Ifnet_stat_increment_param
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_stat_increment_param
type Ifnet_stat_increment_param struct {
	Packets_in  U_int32_t // The number of packets received.
	Bytes_in    U_int32_t // The number of bytes received.
	Errors_in   U_int32_t // The number of receive errors.
	Packets_out U_int32_t // The number of packets transmitted.
	Bytes_out   U_int32_t // The number of bytes transmitted.
	Errors_out  U_int32_t // The number of transmission errors.
	Collisions  U_int32_t // The number of collisions seen by this interface.
	Dropped     U_int32_t // The number of packets dropped.

}

// Ifnet_stats_param
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_stats_param
type Ifnet_stats_param struct {
	Packets_in     U_int64_t // The number of packets received.
	Bytes_in       U_int64_t // The number of bytes received.
	Multicasts_in  U_int64_t
	Errors_in      U_int64_t // The number of receive errors.
	Packets_out    U_int64_t // The number of packets transmitted.
	Bytes_out      U_int64_t // The number of bytes transmitted.
	Multicasts_out U_int64_t
	Errors_out     U_int64_t // The number of transmission errors.
	Collisions     U_int64_t // The number of collisions seen by this interface.
	Dropped        U_int64_t // The number of packets dropped.
	No_protocol    U_int64_t
}

// Ifnet_stats_per_flow
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_stats_per_flow
type Ifnet_stats_per_flow struct {
	Bk_txpackets           U_int64_t
	Txpackets              U_int64_t
	Rxpackets              U_int64_t
	Txretransmitbytes      U_int32_t
	Rxoutoforderbytes      U_int32_t
	Rxmitpkts              U_int32_t
	Rcvoopack              U_int32_t
	Pawsdrop               U_int32_t
	Sack_recovery_episodes U_int32_t
	Reordered_pkts         U_int32_t
	Dsack_sent             U_int32_t
	Dsack_recvd            U_int32_t
	Srtt                   U_int32_t
	Rttupdated             U_int32_t
	Rttvar                 U_int32_t
	Rttmin                 U_int32_t
	Bw_sndbw_max           U_int32_t
	Bw_rcvbw_max           U_int32_t
	Ecn_recv_ece           U_int32_t
	Ecn_recv_ce            U_int32_t
	Ecn_flags              U_int32_t
	bitfield21             uint16
	_reserved_16           U_int16_t
	_reserved_32           U_int32_t
	Linkheur_noackpri      U_int64_t
	Linkheur_comprxmt      U_int64_t
	Linkheur_synrxmt       U_int64_t
	Linkheur_rxmtfloor     U_int64_t
}

// Ipv4 returns the Ipv4 bitfield.
func (s *Ifnet_stats_per_flow) Ipv4() uint16 {
	return (s.bitfield21 >> 0) & ((1 << 1) - 1)
}

// SetIpv4 updates the Ipv4 bitfield.
func (s *Ifnet_stats_per_flow) SetIpv4(v uint16) {
	const mask uint16 = (1 << 1) - 1
	s.bitfield21 = (s.bitfield21 &^ (mask << 0)) | ((v & mask) << 0)
}

// Local returns the Local bitfield.
func (s *Ifnet_stats_per_flow) Local() uint16 {
	return (s.bitfield21 >> 1) & ((1 << 1) - 1)
}

// SetLocal updates the Local bitfield.
func (s *Ifnet_stats_per_flow) SetLocal(v uint16) {
	const mask uint16 = (1 << 1) - 1
	s.bitfield21 = (s.bitfield21 &^ (mask << 1)) | ((v & mask) << 1)
}

// Connreset returns the Connreset bitfield.
func (s *Ifnet_stats_per_flow) Connreset() uint16 {
	return (s.bitfield21 >> 2) & ((1 << 1) - 1)
}

// SetConnreset updates the Connreset bitfield.
func (s *Ifnet_stats_per_flow) SetConnreset(v uint16) {
	const mask uint16 = (1 << 1) - 1
	s.bitfield21 = (s.bitfield21 &^ (mask << 2)) | ((v & mask) << 2)
}

// Conntimeout returns the Conntimeout bitfield.
func (s *Ifnet_stats_per_flow) Conntimeout() uint16 {
	return (s.bitfield21 >> 3) & ((1 << 1) - 1)
}

// SetConntimeout updates the Conntimeout bitfield.
func (s *Ifnet_stats_per_flow) SetConntimeout(v uint16) {
	const mask uint16 = (1 << 1) - 1
	s.bitfield21 = (s.bitfield21 &^ (mask << 3)) | ((v & mask) << 3)
}

// Rxmit_drop returns the Rxmit_drop bitfield.
func (s *Ifnet_stats_per_flow) Rxmit_drop() uint16 {
	return (s.bitfield21 >> 4) & ((1 << 1) - 1)
}

// SetRxmit_drop updates the Rxmit_drop bitfield.
func (s *Ifnet_stats_per_flow) SetRxmit_drop(v uint16) {
	const mask uint16 = (1 << 1) - 1
	s.bitfield21 = (s.bitfield21 &^ (mask << 4)) | ((v & mask) << 4)
}

// Ecn_fallback_synloss returns the Ecn_fallback_synloss bitfield.
func (s *Ifnet_stats_per_flow) Ecn_fallback_synloss() uint16 {
	return (s.bitfield21 >> 5) & ((1 << 1) - 1)
}

// SetEcn_fallback_synloss updates the Ecn_fallback_synloss bitfield.
func (s *Ifnet_stats_per_flow) SetEcn_fallback_synloss(v uint16) {
	const mask uint16 = (1 << 1) - 1
	s.bitfield21 = (s.bitfield21 &^ (mask << 5)) | ((v & mask) << 5)
}

// Ecn_fallback_droprst returns the Ecn_fallback_droprst bitfield.
func (s *Ifnet_stats_per_flow) Ecn_fallback_droprst() uint16 {
	return (s.bitfield21 >> 6) & ((1 << 1) - 1)
}

// SetEcn_fallback_droprst updates the Ecn_fallback_droprst bitfield.
func (s *Ifnet_stats_per_flow) SetEcn_fallback_droprst(v uint16) {
	const mask uint16 = (1 << 1) - 1
	s.bitfield21 = (s.bitfield21 &^ (mask << 6)) | ((v & mask) << 6)
}

// Ecn_fallback_droprxmt returns the Ecn_fallback_droprxmt bitfield.
func (s *Ifnet_stats_per_flow) Ecn_fallback_droprxmt() uint16 {
	return (s.bitfield21 >> 7) & ((1 << 1) - 1)
}

// SetEcn_fallback_droprxmt updates the Ecn_fallback_droprxmt bitfield.
func (s *Ifnet_stats_per_flow) SetEcn_fallback_droprxmt(v uint16) {
	const mask uint16 = (1 << 1) - 1
	s.bitfield21 = (s.bitfield21 &^ (mask << 7)) | ((v & mask) << 7)
}

// Ecn_fallback_ce returns the Ecn_fallback_ce bitfield.
func (s *Ifnet_stats_per_flow) Ecn_fallback_ce() uint16 {
	return (s.bitfield21 >> 8) & ((1 << 1) - 1)
}

// SetEcn_fallback_ce updates the Ecn_fallback_ce bitfield.
func (s *Ifnet_stats_per_flow) SetEcn_fallback_ce(v uint16) {
	const mask uint16 = (1 << 1) - 1
	s.bitfield21 = (s.bitfield21 &^ (mask << 8)) | ((v & mask) << 8)
}

// Ecn_fallback_reorder returns the Ecn_fallback_reorder bitfield.
func (s *Ifnet_stats_per_flow) Ecn_fallback_reorder() uint16 {
	return (s.bitfield21 >> 9) & ((1 << 1) - 1)
}

// SetEcn_fallback_reorder updates the Ecn_fallback_reorder bitfield.
func (s *Ifnet_stats_per_flow) SetEcn_fallback_reorder(v uint16) {
	const mask uint16 = (1 << 1) - 1
	s.bitfield21 = (s.bitfield21 &^ (mask << 9)) | ((v & mask) << 9)
}

// _reserved_6 returns the _reserved_6 bitfield.
func (s *Ifnet_stats_per_flow) _reserved_6() uint16 {
	return (s.bitfield21 >> 10) & ((1 << 6) - 1)
}

// Set_reserved_6 updates the _reserved_6 bitfield.
func (s *Ifnet_stats_per_flow) Set_reserved_6(v uint16) {
	const mask uint16 = (1 << 6) - 1
	s.bitfield21 = (s.bitfield21 &^ (mask << 10)) | ((v & mask) << 10)
}

// Ifnet_traffic_descriptor_common
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_traffic_descriptor_common
type Ifnet_traffic_descriptor_common struct {
	Itd_type  uint8
	_reserved uint8
	Itd_len   uint16
	Itd_flags uint32
}

// Ifnet_traffic_descriptor_inet
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_traffic_descriptor_inet
type Ifnet_traffic_descriptor_inet struct {
	Inet_common Ifnet_traffic_descriptor_common
	Inet_mask   uint8
	Inet_ipver  uint8
	Inet_proto  uint8
	_reserved   uint8
	Inet_laddr  Ifnet_ip_addr
	Inet_raddr  Ifnet_ip_addr
	Inet_lport  uint16
	Inet_rport  uint16
}

// Ifnet_traffic_rule_action
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_traffic_rule_action
type Ifnet_traffic_rule_action struct {
	Ra_type   uint8
	_reserved uint8
	Ra_len    uint16
}

// Ifnet_traffic_rule_action_steer
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifnet_traffic_rule_action_steer
type Ifnet_traffic_rule_action_steer struct {
	Ras_common  Ifnet_traffic_rule_action
	Ras_qset_id uint64
}

// Ifqueue
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifqueue
type Ifqueue struct {
	Ifq_head   unsafe.Pointer
	Ifq_tail   unsafe.Pointer
	Ifq_len    int32
	Ifq_maxlen int32
	Ifq_drops  int32
}

// Ifreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifreq
type Ifreq struct {
	Ifr_name [16]int8
	Ifr_ifru [2]uint64
}

// Ifs_iso_8802_3
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifs_iso_8802_3
type Ifs_iso_8802_3 struct {
	Dot3StatsAlignmentErrors           U_int32_t
	Dot3StatsFCSErrors                 U_int32_t
	Dot3StatsSingleCollisionFrames     U_int32_t
	Dot3StatsMultipleCollisionFrames   U_int32_t
	Dot3StatsSQETestErrors             U_int32_t
	Dot3StatsDeferredTransmissions     U_int32_t
	Dot3StatsLateCollisions            U_int32_t
	Dot3StatsExcessiveCollisions       U_int32_t
	Dot3StatsInternalMacTransmitErrors U_int32_t
	Dot3StatsCarrierSenseErrors        U_int32_t
	Dot3StatsFrameTooLongs             U_int32_t
	Dot3StatsInternalMacReceiveErrors  U_int32_t
	Dot3StatsEtherChipSet              U_int32_t
	Dot3StatsMissedFrames              U_int32_t
	Dot3StatsCollFrequencies           [16]U_int32_t
	Dot3Compliance                     U_int32_t
}

// Ifstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ifstat
type Ifstat struct {
	Ifs_name [16]int8
	Ascii    [801]int8
}

// Igmp
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/igmp
type Igmp struct {
	Igmp_type  U_char
	Igmp_code  U_char
	Igmp_cksum U_short
	Igmp_group In_addr
}

// Igmp_grouprec
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/igmp_grouprec
type Igmp_grouprec struct {
	Ig_type    U_char
	Ig_datalen U_char
	Ig_numsrc  U_short
	Ig_group   In_addr
}

// Igmp_report
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/igmp_report
type Igmp_report struct {
	Ir_type    U_char
	Ir_rsv1    U_char
	Ir_cksum   U_short
	Ir_rsv2    U_short
	Ir_numgrps U_short
}

// Igmpstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/igmpstat
type Igmpstat struct {
	Igps_rcv_total      U_int
	Igps_rcv_tooshort   U_int
	Igps_rcv_badsum     U_int
	Igps_rcv_queries    U_int
	Igps_rcv_badqueries U_int
	Igps_rcv_reports    U_int
	Igps_rcv_badreports U_int
	Igps_rcv_ourreports U_int
	Igps_snd_reports    U_int
}

// Igmpstat_v3
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/igmpstat_v3
type Igmpstat_v3 struct {
	Igps_version           uint32
	Igps_len               uint32
	Igps_rcv_total         uint64
	Igps_rcv_tooshort      uint64
	Igps_rcv_badttl        uint64
	Igps_rcv_badsum        uint64
	Igps_rcv_v1v2_queries  uint64
	Igps_rcv_v3_queries    uint64
	Igps_rcv_badqueries    uint64
	Igps_rcv_gen_queries   uint64
	Igps_rcv_group_queries uint64
	Igps_rcv_gsr_queries   uint64
	Igps_drop_gsr_queries  uint64
	Igps_rcv_reports       uint64
	Igps_rcv_badreports    uint64
	Igps_rcv_ourreports    uint64
	Igps_rcv_nora          uint64
	Igps_snd_reports       uint64
	__igps_pad             [4]uint64
}

// Igmpv3
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/igmpv3
type Igmpv3 struct {
	Igmp_type   U_char
	Igmp_code   U_char
	Igmp_cksum  U_short
	Igmp_group  In_addr
	Igmp_misc   U_char
	Igmp_qqi    U_char
	Igmp_numsrc U_short
}

// Image_params
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/image_params
type Image_params struct {
	Ip_user_fname                 User_addr_t
	Ip_user_argv                  User_addr_t
	Ip_user_envv                  User_addr_t
	Ip_seg                        int32
	Ip_vp                         unsafe.Pointer
	Ip_vattr                      *Vnode_attr
	Ip_origvattr                  *Vnode_attr
	Ip_origcputype                int32
	Ip_origcpusubtype             int32
	Ip_vdata                      *byte
	Ip_flags                      int32
	Ip_argc                       int32
	Ip_envc                       int32
	Ip_applec                     int32
	Ip_startargv                  *byte
	Ip_endargv                    *byte
	Ip_endenvv                    *byte
	Ip_strings                    *byte
	Ip_strendp                    *byte
	Ip_subsystem_root_path        *byte
	Ip_argspace                   int32
	Ip_strspace                   int32
	Ip_arch_offset                User_size_t
	Ip_arch_size                  User_size_t
	Ip_interp_buffer              [512]int8
	Ip_interp_sugid_fd            int32
	Ip_vfs_context                unsafe.Pointer
	Ip_ndp                        unsafe.Pointer
	Ip_new_thread                 Thread_t
	Ip_execlabelp                 unsafe.Pointer
	Ip_scriptlabelp               unsafe.Pointer
	Ip_scriptvp                   unsafe.Pointer
	Ip_csflags                    uint32
	Ip_mac_return                 int32
	Ip_px_sa                      unsafe.Pointer
	Ip_px_sfa                     unsafe.Pointer
	Ip_px_spa                     unsafe.Pointer
	Ip_free_map                   uint32
	Array                         unsafe.Pointer
	Data                          unsafe.Pointer
	Datalen                       uint64
	Ip_px_persona                 unsafe.Pointer
	Ip_px_pcred_info              unsafe.Pointer
	Ip_cs_error                   unsafe.Pointer
	Ip_inherited_shared_region_id *byte
	Ip_shared_region_namespace    uint64
	Ip_shared_region_loc          uint8
	Ip_shared_region_stubs        uint8
	Ip_dyld_fsid                  uint64
	Ip_dyld_fsobjid               uint64
	Ip_inherited_jop_pid          uint64
	Ip_flags2                     uint32
	Ip_px_smpx                    [3]uint64
	Ip_simulator_binary           uint32
}

// In6_addrlifetime
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in6_addrlifetime
type In6_addrlifetime struct {
	Ia6t_expire    int64
	Ia6t_preferred int64
	Ia6t_vltime    U_int32_t
	Ia6t_pltime    U_int32_t
}

// In6_addrpolicy
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in6_addrpolicy
type In6_addrpolicy struct {
	Addr     [7]uint32
	Addrmask [7]uint32
	Preced   int32
	Label    int32
	Use      U_quad_t
}

// In6_aliasreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in6_aliasreq
type In6_aliasreq struct {
	Ifra_name       [16]int8
	Ifra_addr       [7]uint32
	Ifra_broadaddr  [7]uint32
	Ifra_prefixmask [7]uint32
	Ifra_flags      int32
	Ifra_lifetime   In6_addrlifetime
	Ifra_dstaddr    [7]uint32
}

// In6_ifreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in6_ifreq
type In6_ifreq struct {
	Ifr_name [16]int8
	Ifr_ifru [34]uint64
}

// In6_ifstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in6_ifstat
type In6_ifstat struct {
	Ifs6_in_receive        U_quad_t
	Ifs6_in_hdrerr         U_quad_t
	Ifs6_in_toobig         U_quad_t
	Ifs6_in_noroute        U_quad_t
	Ifs6_in_addrerr        U_quad_t
	Ifs6_in_protounknown   U_quad_t
	Ifs6_in_truncated      U_quad_t
	Ifs6_in_discard        U_quad_t
	Ifs6_in_deliver        U_quad_t
	Ifs6_out_forward       U_quad_t
	Ifs6_out_request       U_quad_t
	Ifs6_out_discard       U_quad_t
	Ifs6_out_fragok        U_quad_t
	Ifs6_out_fragfail      U_quad_t
	Ifs6_out_fragcreat     U_quad_t
	Ifs6_reass_reqd        U_quad_t
	Ifs6_reass_ok          U_quad_t
	Ifs6_atmfrag_rcvd      U_quad_t
	Ifs6_reass_fail        U_quad_t
	Ifs6_in_mcast          U_quad_t
	Ifs6_out_mcast         U_quad_t
	Ifs6_cantfoward_icmp6  U_quad_t
	Ifs6_addr_expiry_cnt   U_quad_t
	Ifs6_pfx_expiry_cnt    U_quad_t
	Ifs6_defrtr_expiry_cnt U_quad_t
}

// In6_pktinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in6_pktinfo
type In6_pktinfo struct {
	Ipi6_addr    [4]uint32
	Ipi6_ifindex uint32
}

// In6_prefixreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in6_prefixreq
type In6_prefixreq struct {
	Ipr_name   [16]int8
	Ipr_origin U_char
	Ipr_plen   U_char
	Ipr_vltime U_int32_t
	Ipr_pltime U_int32_t
	Ipr_flags  In6_prflags
	Ipr_prefix [7]uint32
}

// In6_prflags
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in6_prflags
type In6_prflags struct {
	bitfield0     uint8
	Prf_reserved1 U_char
	Prf_reserved2 U_short
	Prf_reserved3 U_char
	Prf_reserved4 U_short
	Prf_ra        [1]byte
}

// Onlink returns the Onlink bitfield.
func (s *In6_prflags) Onlink() uint8 {
	return (s.bitfield0 >> 0) & ((1 << 1) - 1)
}

// SetOnlink updates the Onlink bitfield.
func (s *In6_prflags) SetOnlink(v uint8) {
	const mask uint8 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Autonomous returns the Autonomous bitfield.
func (s *In6_prflags) Autonomous() uint8 {
	return (s.bitfield0 >> 1) & ((1 << 1) - 1)
}

// SetAutonomous updates the Autonomous bitfield.
func (s *In6_prflags) SetAutonomous(v uint8) {
	const mask uint8 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 1)) | ((v & mask) << 1)
}

// Reserved returns the Reserved bitfield.
func (s *In6_prflags) Reserved() uint8 {
	return (s.bitfield0 >> 2) & ((1 << 6) - 1)
}

// SetReserved updates the Reserved bitfield.
func (s *In6_prflags) SetReserved(v uint8) {
	const mask uint8 = (1 << 6) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 2)) | ((v & mask) << 2)
}

// In6_rrenumreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in6_rrenumreq
type In6_rrenumreq struct {
	Irr_name        [16]int8
	Irr_origin      U_char
	Irr_m_len       U_char
	Irr_m_minlen    U_char
	Irr_m_maxlen    U_char
	Irr_u_uselen    U_char
	Irr_u_keeplen   U_char
	bitfield0       uint8
	Irr_vltime      U_int32_t
	Irr_pltime      U_int32_t
	Irr_flags       In6_prflags
	Irr_matchprefix [7]uint32
	Irr_useprefix   [7]uint32
}

// Onlink returns the Onlink bitfield.
func (s *In6_rrenumreq) Onlink() uint8 {
	return (s.bitfield0 >> 0) & ((1 << 1) - 1)
}

// SetOnlink updates the Onlink bitfield.
func (s *In6_rrenumreq) SetOnlink(v uint8) {
	const mask uint8 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Autonomous returns the Autonomous bitfield.
func (s *In6_rrenumreq) Autonomous() uint8 {
	return (s.bitfield0 >> 1) & ((1 << 1) - 1)
}

// SetAutonomous updates the Autonomous bitfield.
func (s *In6_rrenumreq) SetAutonomous(v uint8) {
	const mask uint8 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 1)) | ((v & mask) << 1)
}

// Reserved returns the Reserved bitfield.
func (s *In6_rrenumreq) Reserved() uint8 {
	return (s.bitfield0 >> 2) & ((1 << 6) - 1)
}

// SetReserved updates the Reserved bitfield.
func (s *In6_rrenumreq) SetReserved(v uint8) {
	const mask uint8 = (1 << 6) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 2)) | ((v & mask) << 2)
}

// In_addr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in_addr
type In_addr struct {
	S_addr uint32
}

// In_addr_4in6
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in_addr_4in6
type In_addr_4in6 struct {
	Ia46_pad32 [3]U_int32_t
	Ia46_addr4 In_addr
}

// In_aliasreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in_aliasreq
type In_aliasreq struct {
	Ifra_name      [16]int8
	Ifra_addr      [4]uint32
	Ifra_broadaddr [4]uint32
	Ifra_mask      [4]uint32
}

// In_pktinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/in_pktinfo
type In_pktinfo struct {
	Ipi_ifindex  uint32
	Ipi_spec_dst In_addr
	Ipi_addr     In_addr
}

// Info_tuple
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/info_tuple
type Info_tuple struct {
	Itpl_proto      U_int8_t
	Itpl_localaddr  [7]uint32
	Itpl_remoteaddr [7]uint32
}

// Inpcb
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/inpcb
type Inpcb struct {
	Inp_hash        [2]uint32
	Reserved1       In_addr
	Reserved2       In_addr
	Inp_fport       U_short
	Inp_lport       U_short
	Inp_list        [2]uint32
	Inp_ppcb        U_int32_t
	Inp_pcbinfo     U_int32_t
	Inp_socket      U_int32_t
	Nat_owner       U_char
	Nat_cookie      U_int32_t
	Inp_portlist    [2]uint32
	Inp_phd         U_int32_t
	Inp_gencnt      Inp_gen_t
	Inp_flags       int32
	Inp_flow        U_int32_t
	Inp_vflag       U_char
	Inp_ip_ttl      U_char
	Inp_ip_p        U_char
	Inp_dependfaddr [4]uint32
	Inp_dependladdr [4]uint32
	Inp_dependroute [32]byte
	Inp4_ip_tos     U_char
	Inp4_options    U_int32_t
	Inp4_moptions   U_int32_t
	Inp6_options    U_int32_t
	Inp6_hlim       U_int8_t
	Unused_uint8_1  U_int8_t
	Unused_uint16_1 Ushort
	Inp6_outputopts U_int32_t
	Inp6_moptions   U_int32_t
	Inp6_icmp6filt  U_int32_t
	Inp6_cksum      int32
	Inp6_ifindex    U_short
	Inp6_hops       int16
	Hash_element    int32
	Inp_saved_ppcb  U_int32_t
	Inp_sp          U_int32_t
	Reserved        [3]U_int32_t
	Inp_depend4     unsafe.Pointer
	Inp_depend6     unsafe.Pointer
}

// Inpcb64_list_entry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/inpcb64_list_entry
type Inpcb64_list_entry struct {
	Le_next U_int64_t
	Le_prev U_int64_t
}

// Instrs_cycles_snapshot
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/instrs_cycles_snapshot
type Instrs_cycles_snapshot struct {
	Ics_instructions uint64
	Ics_cycles       uint64
}

// Instrs_cycles_snapshot_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/instrs_cycles_snapshot_v2
type Instrs_cycles_snapshot_v2 struct {
	Ics_instructions   uint64
	Ics_cycles         uint64
	Ics_p_instructions uint64
	Ics_p_cycles       uint64
}

// Internal_state
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/internal_state
type Internal_state struct {
	Dummy int32
}

// Io_stat_entry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/io_stat_entry
type Io_stat_entry struct {
	Count uint64
	Size  uint64
}

// Io_stats_snapshot
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/io_stats_snapshot
type Io_stats_snapshot struct {
	Ss_disk_reads_count  uint64
	Ss_disk_reads_size   uint64
	Ss_disk_writes_count uint64
	Ss_disk_writes_size  uint64
	Ss_io_priority_count [4]uint64
	Ss_io_priority_size  [4]uint64
	Ss_paging_count      uint64
	Ss_paging_size       uint64
	Ss_non_paging_count  uint64
	Ss_non_paging_size   uint64
	Ss_data_count        uint64
	Ss_data_size         uint64
	Ss_metadata_count    uint64
	Ss_metadata_size     uint64
}

// Iocompressionstats_notification_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iocompressionstats_notification_subsystem-oj5
type Iocompressionstats_notification_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [1]unsafe.Pointer
}

// Iocs_store_buffer_entry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iocs_store_buffer_entry
type Iocs_store_buffer_entry struct {
	Path_name [128]int8
	Iocs      [45]uint64
}

// Iovec
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/iovec
type Iovec struct {
	Iov_base unsafe.Pointer
	Iov_len  uintptr
}

// Ip
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip
type Ip struct {
	bitfield0 uint8
	Ip_tos    U_char
	Ip_len    U_short
	Ip_id     U_short
	Ip_off    U_short
	Ip_ttl    U_char
	Ip_p      U_char
	Ip_sum    U_short
	Ip_src    In_addr
	Ip_dst    In_addr
}

// Ip_hl returns the Ip_hl bitfield.
func (s *Ip) Ip_hl() uint8 {
	return (s.bitfield0 >> 0) & ((1 << 4) - 1)
}

// SetIp_hl updates the Ip_hl bitfield.
func (s *Ip) SetIp_hl(v uint8) {
	const mask uint8 = (1 << 4) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Ip_v returns the Ip_v bitfield.
func (s *Ip) Ip_v() uint8 {
	return (s.bitfield0 >> 4) & ((1 << 4) - 1)
}

// SetIp_v updates the Ip_v bitfield.
func (s *Ip) SetIp_v(v uint8) {
	const mask uint8 = (1 << 4) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 4)) | ((v & mask) << 4)
}

// Ip6_dest
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_dest
type Ip6_dest struct {
	Ip6d_nxt U_int8_t
	Ip6d_len U_int8_t
}

// Ip6_ext
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_ext
type Ip6_ext struct {
	Ip6e_nxt U_int8_t
	Ip6e_len U_int8_t
}

// Ip6_frag
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_frag
type Ip6_frag struct {
	Ip6f_nxt      U_int8_t
	Ip6f_reserved U_int8_t
	Ip6f_offlg    U_int16_t
	Ip6f_ident    U_int32_t
}

// Ip6_hbh
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_hbh
type Ip6_hbh struct {
	Ip6h_nxt U_int8_t
	Ip6h_len U_int8_t
}

// Ip6_hdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_hdr
type Ip6_hdr struct {
	Ip6_ctlun [8]byte
	Ip6_src   [4]uint32
	Ip6_dst   [4]uint32
}

// Ip6_mtuinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_mtuinfo
type Ip6_mtuinfo struct {
	Ip6m_addr [7]uint32
	Ip6m_mtu  uint32
}

// Ip6_opt
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_opt
type Ip6_opt struct {
	Ip6o_type U_int8_t
	Ip6o_len  U_int8_t
}

// Ip6_opt_jumbo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_opt_jumbo
type Ip6_opt_jumbo struct {
	Ip6oj_type      U_int8_t
	Ip6oj_len       U_int8_t
	Ip6oj_jumbo_len [4]U_int8_t
}

// Ip6_opt_nsap
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_opt_nsap
type Ip6_opt_nsap struct {
	Ip6on_type         U_int8_t
	Ip6on_len          U_int8_t
	Ip6on_src_nsap_len U_int8_t
	Ip6on_dst_nsap_len U_int8_t
}

// Ip6_opt_router
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_opt_router
type Ip6_opt_router struct {
	Ip6or_type  U_int8_t
	Ip6or_len   U_int8_t
	Ip6or_value [2]U_int8_t
}

// Ip6_opt_tunnel
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_opt_tunnel
type Ip6_opt_tunnel struct {
	Ip6ot_type        U_int8_t
	Ip6ot_len         U_int8_t
	Ip6ot_encap_limit U_int8_t
}

// Ip6_rthdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_rthdr
type Ip6_rthdr struct {
	Ip6r_nxt     U_int8_t
	Ip6r_len     U_int8_t
	Ip6r_type    U_int8_t
	Ip6r_segleft U_int8_t
}

// Ip6_rthdr0
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip6_rthdr0
type Ip6_rthdr0 struct {
	Ip6r0_nxt      U_int8_t
	Ip6r0_len      U_int8_t
	Ip6r0_type     U_int8_t
	Ip6r0_segleft  U_int8_t
	Ip6r0_reserved U_int32_t
}

// Ip_linklocal_stat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip_linklocal_stat
type Ip_linklocal_stat struct {
	Iplls_in_total   U_int32_t
	Iplls_in_badttl  U_int32_t
	Iplls_out_total  U_int32_t
	Iplls_out_badttl U_int32_t
}

// Ip_mreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip_mreq
type Ip_mreq struct {
	Imr_multiaddr In_addr
	Imr_interface In_addr
}

// Ip_mreq_source
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip_mreq_source
type Ip_mreq_source struct {
	Imr_multiaddr  In_addr
	Imr_sourceaddr In_addr
	Imr_interface  In_addr
}

// Ip_mreqn
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip_mreqn
type Ip_mreqn struct {
	Imr_multiaddr In_addr
	Imr_address   In_addr
	Imr_ifindex   int32
}

// Ip_opts
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip_opts
type Ip_opts struct {
	Ip_dst  In_addr
	Ip_opts [40]int8
}

// Ip_timestamp
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ip_timestamp
type Ip_timestamp struct {
	Ipt_code      U_char
	Ipt_len       U_char
	Ipt_ptr       U_char
	bitfield3     uint8
	Ipt_timestamp [2]uint32
}

// Ipt_flg returns the Ipt_flg bitfield.
func (s *Ip_timestamp) Ipt_flg() uint8 {
	return (s.bitfield3 >> 0) & ((1 << 4) - 1)
}

// SetIpt_flg updates the Ipt_flg bitfield.
func (s *Ip_timestamp) SetIpt_flg(v uint8) {
	const mask uint8 = (1 << 4) - 1
	s.bitfield3 = (s.bitfield3 &^ (mask << 0)) | ((v & mask) << 0)
}

// Ipt_oflw returns the Ipt_oflw bitfield.
func (s *Ip_timestamp) Ipt_oflw() uint8 {
	return (s.bitfield3 >> 4) & ((1 << 4) - 1)
}

// SetIpt_oflw updates the Ipt_oflw bitfield.
func (s *Ip_timestamp) SetIpt_oflw(v uint8) {
	const mask uint8 = (1 << 4) - 1
	s.bitfield3 = (s.bitfield3 &^ (mask << 4)) | ((v & mask) << 4)
}

// Ipc_perm
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ipc_perm
type Ipc_perm struct {
	Uid  uint32
	Gid  uint32
	Cuid uint32
	Cgid uint32
	Mode uint16
	_seq uint16
	_key Key_t
}

// Ipcomp
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ipcomp
type Ipcomp struct {
	Comp_nxt   U_int8_t
	Comp_flags U_int8_t
	Comp_cpi   U_int16_t
}

// Ipovly
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ipovly
type Ipovly struct {
	Ih_x1  [9]U_char
	Ih_pr  U_char
	Ih_len U_short
	Ih_src In_addr
	Ih_dst In_addr
}

// Ipsec_stats_param
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ipsec_stats_param
type Ipsec_stats_param struct {
	Utsp_packets U_int64_t
	Utsp_bytes   U_int64_t
	Utsp_errors  U_int64_t
}

// Ipsec_wake_pkt_event_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ipsec_wake_pkt_event_data
type Ipsec_wake_pkt_event_data struct {
	Wake_uuid [37]int8
}

// Ipsec_wake_pkt_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ipsec_wake_pkt_info
type Ipsec_wake_pkt_info struct {
	Wake_pkt     [100]U_int8_t
	Wake_uuid    [37]int8
	Wake_pkt_spi U_int32_t
	Wake_pkt_seq U_int32_t
	Wake_pkt_len U_int16_t
}

// Ipsecstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ipsecstat
type Ipsecstat struct {
	In_success     U_quad_t
	In_polvio      U_quad_t
	In_nosa        U_quad_t
	In_inval       U_quad_t
	In_nomem       U_quad_t
	In_badspi      U_quad_t
	In_ahreplay    U_quad_t
	In_espreplay   U_quad_t
	In_ahauthsucc  U_quad_t
	In_ahauthfail  U_quad_t
	In_espauthsucc U_quad_t
	In_espauthfail U_quad_t
	In_esphist     [256]U_quad_t
	In_ahhist      [256]U_quad_t
	In_comphist    [256]U_quad_t
	Out_success    U_quad_t
	Out_polvio     U_quad_t
	Out_nosa       U_quad_t
	Out_inval      U_quad_t
	Out_nomem      U_quad_t
	Out_noroute    U_quad_t
	Out_esphist    [256]U_quad_t
	Out_ahhist     [256]U_quad_t
	Out_comphist   [256]U_quad_t
	Out_notmature  U_quad_t
	Out_iofail     U_quad_t
	Out_flowctl    U_quad_t
}

// Ipstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ipstat
type Ipstat struct {
	Ips_total              U_int32_t
	Ips_badsum             U_int32_t
	Ips_tooshort           U_int32_t
	Ips_toosmall           U_int32_t
	Ips_badhlen            U_int32_t
	Ips_badlen             U_int32_t
	Ips_fragments          U_int32_t
	Ips_fragdropped        U_int32_t
	Ips_fragtimeout        U_int32_t
	Ips_forward            U_int32_t
	Ips_fastforward        U_int32_t
	Ips_cantforward        U_int32_t
	Ips_redirectsent       U_int32_t
	Ips_noproto            U_int32_t
	Ips_delivered          U_int32_t
	Ips_localout           U_int32_t
	Ips_odropped           U_int32_t
	Ips_reassembled        U_int32_t
	Ips_fragmented         U_int32_t
	Ips_ofragments         U_int32_t
	Ips_cantfrag           U_int32_t
	Ips_badoptions         U_int32_t
	Ips_noroute            U_int32_t
	Ips_badvers            U_int32_t
	Ips_rawout             U_int32_t
	Ips_toolong            U_int32_t
	Ips_notmember          U_int32_t
	Ips_nogif              U_int32_t
	Ips_badaddr            U_int32_t
	Ips_pktdropcntrl       U_int32_t
	Ips_rcv_swcsum         U_int32_t
	Ips_rcv_swcsum_bytes   U_int32_t
	Ips_snd_swcsum         U_int32_t
	Ips_snd_swcsum_bytes   U_int32_t
	Ips_adj                U_int32_t
	Ips_adj_hwcsum_clr     U_int32_t
	Ips_rxc_collisions     U_int32_t
	Ips_rxc_chained        U_int32_t
	Ips_rxc_notchain       U_int32_t
	Ips_rxc_chainsz_gt2    U_int32_t
	Ips_rxc_chainsz_gt4    U_int32_t
	Ips_rxc_notlist        U_int32_t
	Ips_raw_sappend_fail   U_int32_t
	Ips_necp_policy_drop   U_int32_t
	Ips_rcv_if_weak_match  U_int32_t
	Ips_rcv_if_no_match    U_int32_t
	Ips_input_ipf_drop     U_int32_t
	Ips_input_no_proto     U_int32_t
	Ips_src_addr_not_avail U_int32_t
}

// Ipv6_mreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ipv6_mreq
type Ipv6_mreq struct {
	Ipv6mr_multiaddr [4]uint32
	Ipv6mr_interface uint32
}

// Ipv6_prefix
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ipv6_prefix
type Ipv6_prefix struct {
	Ipv6_prefix [4]uint32
	Prefix_len  uint32
}

// Itimerval
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/itimerval
type Itimerval struct {
	It_interval Timeval
	It_value    Timeval
}

// Jetsam_coalition_snapshot
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/jetsam_coalition_snapshot
type Jetsam_coalition_snapshot struct {
	Jcs_id                   uint64
	Jcs_flags                uint64
	Jcs_thread_group         uint64
	Jcs_leader_task_uniqueid uint64
}

// Kauth_cache_sizes
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kauth_cache_sizes
type Kauth_cache_sizes struct {
	Kcs_group_size U_int32_t
	Kcs_id_size    U_int32_t
}

// Kauth_identity_extlookup
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kauth_identity_extlookup
type Kauth_identity_extlookup struct {
	El_seqno           U_int32_t
	El_result          U_int32_t
	El_flags           U_int32_t
	El_info_pid        int32
	El_extend          U_int64_t
	El_info_reserved_1 U_int32_t
	El_uid             uint32
	El_uguid           [4]uint32
	El_uguid_valid     U_int32_t
	El_usid            Ntsid_t
	El_usid_valid      U_int32_t
	El_gid             uint32
	El_gguid           [4]uint32
	El_gguid_valid     U_int32_t
	El_gsid            Ntsid_t
	El_gsid_valid      U_int32_t
	El_member_valid    U_int32_t
	El_sup_grp_cnt     U_int32_t
	El_sup_groups      [16]uint32
}

// Kcdata_type_definition
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kcdata_type_definition
type Kcdata_type_definition struct {
	Kct_type_identifier uint32
	Kct_num_elements    uint32
	Kct_name            [32]int8
}

// Kern_ctl_reg
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kern_ctl_reg
type Kern_ctl_reg struct {
	Ctl_name       [96]int8       // A Bundle ID string of up to MAX_KCTL_NAME bytes (including the ending zero). This string should not be empty.
	Ctl_id         U_int32_t      // The control ID may be dynamically assigned or it can be a 32-bit creator code assigned by DTS. For a DTS assigned creator code the CTL_FLAG_REG_ID_UNIT flag must be set. For a dynamically assigned control ID, do not set the CTL_FLAG_REG_ID_UNIT flag. The value of the dynamically assigned control ID is set to this field when the registration succeeds.
	Ctl_unit       U_int32_t      // A separate unit number to register multiple units that share the same control ID with DTS assigned creator code when the CTL_FLAG_REG_ID_UNIT flag is set. This field is ignored for a dynamically assigned control ID.
	Ctl_flags      U_int32_t      // CTL_FLAG_PRIVILEGED and/or CTL_FLAG_REG_ID_UNIT.
	Ctl_sendsize   U_int32_t      // Override the default send size. If set to zero, the default send size will be used, and this default value is set to this field to be retrieved by the caller.
	Ctl_recvsize   U_int32_t      // Override the default receive size. If set to zero, the default receive size will be used, and this default value is set to this field to be retrieved by the caller.
	Ctl_connect    unsafe.Pointer // Specify the function to be called whenever a client connects to the kernel control. This field must be specified.
	Ctl_disconnect unsafe.Pointer // Specify a function to be called whenever a client disconnects from the kernel control.
	Ctl_send       unsafe.Pointer // Specify a function to handle data send from the client to the kernel control.
	Ctl_setopt     unsafe.Pointer // Specify a function to handle set socket option operations for the kernel control.
	Ctl_getopt     unsafe.Pointer // Specify a function to handle get socket option operations for the kernel control.

}

// Kern_event_msg
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kern_event_msg
type Kern_event_msg struct {
	Total_size   U_int32_t    // Total size of the kernel event message including the header.
	Vendor_code  U_int32_t    // The vendor code indicates which vendor generated the kernel event. This gives every vendor a unique set of classes and subclasses to use. Use the SIOCGKEVVENDOR ioctl to look up vendor codes for vendors other than Apple. Apple uses KEV_VENDOR_APPLE.
	Kev_class    U_int32_t    // The class of the kernel event.
	Kev_subclass U_int32_t    // The subclass of the kernel event.
	Id           U_int32_t    // Monotonically increasing value.
	Event_code   U_int32_t    // The event code.
	Event_data   [1]U_int32_t // Any additional data about this event. Format will depend on the vendor_code, kev_class, kev_subclass, and event_code. The length of the event_data can be determined using total_size - KEV_MSG_HEADER_SIZE.

}

// Kernel_triage_info_v1
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kernel_triage_info_v1
type Kernel_triage_info_v1 struct {
	Triage_string1 [128]int8
	Triage_string2 [128]int8
	Triage_string3 [128]int8
	Triage_string4 [128]int8
	Triage_string5 [128]int8
}

// Kev_d_vectors
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_d_vectors
type Kev_d_vectors struct {
	Data_length U_int32_t // The length of data.
	Data_ptr    unsafe.Pointer
}

// Kev_dl_issues
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_dl_issues
type Kev_dl_issues struct {
	Link_data Net_event_data
	Modid     [20]U_int8_t
	Timestamp U_int64_t
	Info      [12]U_int8_t
}

// Kev_dl_link_quality_metric_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_dl_link_quality_metric_data
type Kev_dl_link_quality_metric_data struct {
	Link_data           Net_event_data
	Link_quality_metric int32
}

// Kev_dl_low_power_mode
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_dl_low_power_mode
type Kev_dl_low_power_mode struct {
	Link_data       Net_event_data
	Low_power_event int32
}

// Kev_dl_node_absence
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_dl_node_absence
type Kev_dl_node_absence struct {
	Link_data         Net_event_data
	Sin6_node_address [7]uint32
	Sdl_node_address  Sockaddr_dl
}

// Kev_dl_node_presence
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_dl_node_presence
type Kev_dl_node_presence struct {
	Link_data             Net_event_data
	Sin6_node_address     [7]uint32
	Sdl_node_address      Sockaddr_dl
	Rssi                  int32
	Link_quality_metric   int32
	Node_proximity_metric int32
	Node_service_info     [48]U_int8_t
}

// Kev_dl_proto_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_dl_proto_data
type Kev_dl_proto_data struct {
	Link_data             Net_event_data
	Proto_family          U_int32_t
	Proto_remaining_count U_int32_t
}

// Kev_dl_rrc_state
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_dl_rrc_state
type Kev_dl_rrc_state struct {
	Link_data Net_event_data
	Rrc_state U_int32_t
}

// Kev_in6_addrlifetime
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_in6_addrlifetime
type Kev_in6_addrlifetime struct {
	Ia6t_expire    U_int32_t
	Ia6t_preferred U_int32_t
	Ia6t_vltime    U_int32_t
	Ia6t_pltime    U_int32_t
}

// Kev_in6_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_in6_data
type Kev_in6_data struct {
	Link_data     Net_event_data
	Ia_addr       [7]uint32
	Ia_net        [7]uint32
	Ia_dstaddr    [7]uint32
	Ia_prefixmask [7]uint32
	Ia_plen       U_int32_t
	Ia6_flags     U_int32_t
	Ia_lifetime   Kev_in6_addrlifetime
	Ia_mac        [6]uint8
}

// Kev_in_arpalive
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_in_arpalive
type Kev_in_arpalive struct {
	Link_data Net_event_data
}

// Kev_in_arpfailure
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_in_arpfailure
type Kev_in_arpfailure struct {
	Link_data Net_event_data
}

// Kev_in_collision
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_in_collision
type Kev_in_collision struct {
	Link_data Net_event_data
	Ia_ipaddr In_addr
	Hw_len    U_char
}

// Kev_in_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_in_data
type Kev_in_data struct {
	Link_data       Net_event_data
	Ia_addr         In_addr
	Ia_net          U_int32_t
	Ia_netmask      U_int32_t
	Ia_subnet       U_int32_t
	Ia_subnetmask   U_int32_t
	Ia_netbroadcast In_addr
	Ia_dstaddr      In_addr
}

// Kev_in_portinuse
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_in_portinuse
type Kev_in_portinuse struct {
	Port     U_int16_t
	Req_pid  U_int32_t
	Reserved [2]U_int32_t
}

// Kev_msg
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_msg
type Kev_msg struct {
	Vendor_code  U_int32_t        // The vendor code assigned by kev_vendor_code_find.
	Kev_class    U_int32_t        // The event's class.
	Kev_subclass U_int32_t        // The event's subclass.
	Event_code   U_int32_t        // The event's code.
	Dv           [5]Kev_d_vectors // An array of vectors describing additional data to be appended to the kernel event.

}

// Kev_netevent_apnfallbk_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_netevent_apnfallbk_data
type Kev_netevent_apnfallbk_data struct {
	Epid  int32
	Euuid [16]uint8
}

// Kev_netevent_clat46_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_netevent_clat46_data
type Kev_netevent_clat46_data struct {
	Clat46_event_code In6_clat46_evhdlr_code_t
	Epid              int32
	Euuid             [16]uint8
}

// Kev_request
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_request
type Kev_request struct {
	Vendor_code  U_int32_t // All kernel events that don't match this vendor code will be ignored. KEV_ANY_VENDOR can be used to receive kernel events with any vendor code.
	Kev_class    U_int32_t // All kernel events that don't match this class will be ignored. KEV_ANY_CLASS can be used to receive kernel events with any class.
	Kev_subclass U_int32_t // All kernel events that don't match this subclass will be ignored. KEV_ANY_SUBCLASS can be used to receive kernel events with any subclass.

}

// Kev_vendor_code
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kev_vendor_code
type Kev_vendor_code struct {
	Vendor_code   U_int32_t // After making the SIOCGKEVVENDOR ioctl call, this will be filled in with the vendor code if there is one.
	Vendor_string [200]int8 // A bundle style identifier.

}

// Kevent
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kevent
type Kevent struct {
	Ident  uintptr
	Filter int16
	Flags  uint16
	Fflags uint32
	Data   int
	Udata  unsafe.Pointer
}

// Kevent64_s
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/kevent64_s
type Kevent64_s struct {
	Ident  uint64
	Filter int16
	Flags  uint16
	Fflags uint32
	Data   int64
	Udata  uint64
	Ext    [2]uint64
}

// Ledger_entry_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ledger_entry_info
type Ledger_entry_info struct {
	Lei_balance       int64
	Lei_credit        int64
	Lei_debit         int64
	Lei_limit         uint64
	Lei_refill_period uint64
	Lei_last_refill   uint64
}

// Ledger_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ledger_info
type Ledger_info struct {
	Li_name    [32]int8
	Li_id      int64
	Li_entries int64
}

// Ledger_limit_args
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ledger_limit_args
type Ledger_limit_args struct {
	Lla_name          [32]int8
	Lla_limit         uint64
	Lla_refill_period uint64
}

// Ledger_template_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ledger_template_info
type Ledger_template_info struct {
	Lti_name  [32]int8
	Lti_group [32]int8
	Lti_units [32]int8
}

// Linger
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/linger
type Linger struct {
	L_onoff  int32
	L_linger int32
}

// Linkedit_data_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/linkedit_data_command
type Linkedit_data_command struct {
	Cmd      uint32
	Cmdsize  uint32
	Dataoff  uint32
	Datasize uint32
}

// Linker_option_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/linker_option_command
type Linker_option_command struct {
	Cmd     uint32
	Cmdsize uint32
	Count   uint32
}

// Llc
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/llc
type Llc struct {
	Llc_dsap U_int8_t
	Llc_ssap U_int8_t
	Llc_un   [6]byte
}

// Load_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/load_command
type Load_command struct {
	Cmd     uint32
	Cmdsize uint32
}

// Lockd_ans
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/lockd_ans
type Lockd_ans struct {
	La_version int32
	La_errno   int32
	La_xid     U_int64_t
	La_flags   int32
	La_pid     int32
	La_start   int64
	La_len     int64
	La_fh_len  int32
	La_fh      [64]U_int8_t
}

// Lockd_notify
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/lockd_notify
type Lockd_notify struct {
	Ln_version   int32
	Ln_flags     int32
	Ln_pad       int32
	Ln_addrcount int32
	Ln_addr      Pointer
}

// Lockf
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/lockf
type Lockf struct {
	Lf_flags int16
	Lf_type  int16
	Lf_start int64
	Lf_end   int64
	Lf_id    Caddr_t
	Lf_head  *Lockf
	Lf_vnode unsafe.Pointer
	Lf_next  *Lockf
	Lf_blkhd Locklist
	Lf_owner unsafe.Pointer
}

// Locklist
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/locklist
type Locklist struct {
	Tqh_first *Lockf
	Tqh_last  **Lockf
}

// Log2phys
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/log2phys
type Log2phys struct {
	L2p_flags       uint32
	L2p_contigbytes int64
	L2p_devoffset   int64
}

// Ltchars
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ltchars
type Ltchars struct {
	T_suspc  int8
	T_dsuspc int8
	T_rprntc int8
	T_flushc int8
	T_werasc int8
	T_lnextc int8
}

// Mach_assert_3x
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mach_assert_3x
type Mach_assert_3x struct {
	Hdr Mach_assert_hdr
	A   *byte
	Op  *byte
	B   *byte
}

// Mach_assert_default
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mach_assert_default
type Mach_assert_default struct {
	Hdr  Mach_assert_hdr
	Expr *byte
}

// Mach_assert_hdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mach_assert_hdr
type Mach_assert_hdr struct {
	Type      Mach_assert_type_t
	bitfield1 uint32
	Filename  *byte
}

// Lineno returns the Lineno bitfield.
func (s *Mach_assert_hdr) Lineno() uint32 {
	return (s.bitfield1 >> 0) & ((1 << 24) - 1)
}

// SetLineno updates the Lineno bitfield.
func (s *Mach_assert_hdr) SetLineno(v uint32) {
	const mask uint32 = (1 << 24) - 1
	s.bitfield1 = (s.bitfield1 &^ (mask << 0)) | ((v & mask) << 0)
}

// Mach_core_details
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mach_core_details
type Mach_core_details struct {
	Gzip_offset uint64
	Gzip_length uint64
	Core_name   [16]int8
}

// Mach_core_details_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mach_core_details_v2
type Mach_core_details_v2 struct {
	Flags     uint64
	Offset    uint64
	Length    uint64
	Core_name [16]int8
}

// Mach_core_fileheader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mach_core_fileheader
type Mach_core_fileheader struct {
	Signature  uint64
	Log_offset uint64
	Log_length uint64
	Num_files  uint64
	Files      [16]Mach_core_details
}

// Mach_core_fileheader_base
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mach_core_fileheader_base
type Mach_core_fileheader_base struct {
	Signature uint64
	Version   uint32
}

// Mach_core_fileheader_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mach_core_fileheader_v2
type Mach_core_fileheader_v2 struct {
	Signature      uint64
	Version        uint32
	Flags          uint64
	Pub_key_offset uint64
	Pub_key_length uint16
	Log_offset     uint64
	Log_length     uint64
	Num_files      uint64
}

// Mach_header
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mach_header
type Mach_header struct {
	Magic      uint32 // An integer containing a value identifying this file as a 32-bit Mach-O file. Use the constant `MH_MAGIC` if the file is intended for use on a CPU with the same endianness as the computer on which the compiler is running. The constant `MH_CIGAM` can be used when the byte ordering scheme of the target machine is the reverse of the host CPU.
	Cputype    int32
	Cpusubtype int32
	Filetype   uint32
	Ncmds      uint32
	Sizeofcmds uint32
	Flags      uint32
}

// Mach_header_64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mach_header_64
type Mach_header_64 struct {
	Magic      uint32 // An integer containing a value identifying this file as a 64-bit Mach-O file. Use the constant `MH_MAGIC_64` if the file is intended for use on a CPU with the same endianness as the computer on which the compiler is running. The constant `MH_CIGAM_64` can be used when the byte ordering scheme of the target machine is the reverse of the host CPU.
	Cputype    int32
	Cpusubtype int32 // An integer specifying the exact model of the CPU. To run on all PowerPC processors supported by the macOS kernel, this should be set to `CPU_SUBTYPE_POWERPC_ALL`.
	Filetype   uint32
	Ncmds      uint32
	Sizeofcmds uint32
	Flags      uint32 // An integer containing a set of bit flags that indicate the state of certain optional features of the Mach-O file format. These are the masks you can use to manipulate this field:
	Reserved   uint32
}

// Macos_panic_header
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/macos_panic_header
type Macos_panic_header struct {
	Mph_magic            uint32
	Mph_crc              uint32
	Mph_version          uint32
	Mph_padding          uint32
	Mph_panic_flags      Mph_panic_flags_t
	Mph_panic_log_offset uint32
	Mph_panic_log_len    uint32
	Mph_stackshot_offset uint32
	Mph_stackshot_len    uint32
	Mph_other_log_offset uint32
	Mph_other_log_len    uint32
	Mph_roots_installed  uint64
}

// Mbstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mbstat
type Mbstat struct {
	M_mbufs        U_int32_t
	M_clusters     U_int32_t
	M_spare        U_int32_t
	M_clfree       U_int32_t
	M_drops        U_int32_t
	M_wait         U_int32_t
	M_drain        U_int32_t
	M_mtypes       [256]U_short
	M_mcfail       U_int32_t
	M_mpfail       U_int32_t
	M_msize        U_int32_t
	M_mclbytes     U_int32_t
	M_minclsize    U_int32_t
	M_mlen         U_int32_t
	M_mhlen        U_int32_t
	M_bigclusters  U_int32_t
	M_bigclfree    U_int32_t
	M_bigmclbytes  U_int32_t
	M_forcedefunct U_int32_t
}

// Mbuf_stat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mbuf_stat
type Mbuf_stat struct {
	Mbufs       U_int32_t    // Number of mbufs (free or otherwise).
	Clusters    U_int32_t    // Number of clusters (free or otherwise).
	Clfree      U_int32_t    // Number of free clusters.
	Drops       U_int32_t    // Number of times allocation failed.
	Wait        U_int32_t    // Number of times allocation blocked.
	Drain       U_int32_t    // Number of times protocol drain functions were called.
	Mtypes      [256]U_short // An array of counts of each type of mbuf allocated.
	Mcfail      U_int32_t    // Number of times m_copym failed.
	Mpfail      U_int32_t    // Number of times m_pullup failed.
	Msize       U_int32_t    // Length of an mbuf.
	Mclbytes    U_int32_t    // Length of an mbuf cluster.
	Minclsize   U_int32_t    // Minimum length of data to allocate a cluster. Anything smaller than this should be placed in chained mbufs.
	Mlen        U_int32_t    // Length of data in an mbuf.
	Mhlen       U_int32_t    // Length of data in an mbuf with a packet header.
	Bigclusters U_int32_t    // Number of big clusters.
	Bigclfree   U_int32_t    // Number of unused big clusters.
	Bigmclbytes U_int32_t    // Length of a big mbuf cluster.

}

// Mem_and_io_snapshot
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mem_and_io_snapshot
type Mem_and_io_snapshot struct {
	Snapshot_magic               uint32
	Free_pages                   uint32
	Active_pages                 uint32
	Inactive_pages               uint32
	Purgeable_pages              uint32
	Wired_pages                  uint32
	Speculative_pages            uint32
	Throttled_pages              uint32
	Filebacked_pages             uint32
	Compressions                 uint32
	Decompressions               uint32
	Compressor_size              uint32
	Busy_buffer_count            int32
	Pages_wanted                 uint32
	Pages_reclaimed              uint32
	Pages_wanted_reclaimed_valid uint8
}

// Memory_error_notification_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/memory_error_notification_subsystem-b6h
type Memory_error_notification_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [2]unsafe.Pointer
}

// Micro_snapshot
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/micro_snapshot
type Micro_snapshot struct {
	Snapshot_magic    uint32
	Ms_cpu            uint32
	Ms_time           uint64
	Ms_time_microsecs uint64
	Ms_flags          uint8
	Ms_opaque_flags   uint16
}

// Mld_hdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mld_hdr
type Mld_hdr struct {
	Mld_icmp6_hdr Icmp6_hdr
	Mld_addr      [4]uint32
}

// Mptcp_itf_stats
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mptcp_itf_stats
type Mptcp_itf_stats struct {
	Ifindex            U_short
	Switches           uint16
	bitfield2          uint8
	Mpis_txbytes       uint64
	Mpis_rxbytes       uint64
	Mpis_wifi_txbytes  uint64
	Mpis_wifi_rxbytes  uint64
	Mpis_wired_txbytes uint64
	Mpis_wired_rxbytes uint64
	Mpis_cell_txbytes  uint64
	Mpis_cell_rxbytes  uint64
}

// Is_expensive returns the Is_expensive bitfield.
func (s *Mptcp_itf_stats) Is_expensive() uint8 {
	return (s.bitfield2 >> 0) & ((1 << 1) - 1)
}

// SetIs_expensive updates the Is_expensive bitfield.
func (s *Mptcp_itf_stats) SetIs_expensive(v uint8) {
	const mask uint8 = (1 << 1) - 1
	s.bitfield2 = (s.bitfield2 &^ (mask << 0)) | ((v & mask) << 0)
}

// Msghdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/msghdr
type Msghdr struct {
	Msg_name       unsafe.Pointer
	Msg_namelen    uint32
	Msg_iov        *Iovec
	Msg_iovlen     int32
	Msg_control    unsafe.Pointer
	Msg_controllen uint32
	Msg_flags      int32
}

// Msginfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/msginfo-lp5
type Msginfo struct {
	Msgmax int32
	Msgmni int32
	Msgmnb int32
	Msgtql int32
	Msgssz int32
	Msgseg int32
}

// Msgmap
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/msgmap
type Msgmap struct {
	Next int16
}

// Msqid_kernel
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/msqid_kernel
type Msqid_kernel struct {
	U     User_msqid_ds
	Label unsafe.Pointer
}

// Mwl_info_hdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mwl_info_hdr
type Mwl_info_hdr struct {
	Mwli_version        uint32
	Mwli_page_size      uint16
	Mwli_pointer_format uint16
	Mwli_binds_offset   uint32
	Mwli_binds_count    uint32
	Mwli_chains_offset  uint32
	Mwli_chains_size    uint32
	Mwli_slide          uint64
	Mwli_image_address  uint64
}

// Mwl_region
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mwl_region
type Mwl_region struct {
	Mwlr_fd          int32
	Mwlr_protections Vm_prot_t
	Mwlr_file_offset uint64
	Mwlr_address     Mach_vm_address_t
	Mwlr_size        Mach_vm_size_t
}

// Mymsg
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/mymsg
type Mymsg struct {
	Mtype int
	Mtext [1]int8
}

// Nd_neighbor_advert
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_neighbor_advert
type Nd_neighbor_advert struct {
	Nd_na_hdr    Icmp6_hdr
	Nd_na_target [4]uint32
}

// Nd_neighbor_solicit
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_neighbor_solicit
type Nd_neighbor_solicit struct {
	Nd_ns_hdr    Icmp6_hdr
	Nd_ns_target [4]uint32
}

// Nd_opt_dnssl
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_opt_dnssl
type Nd_opt_dnssl struct {
	Nd_opt_dnssl_type     U_int8_t
	Nd_opt_dnssl_len      U_int8_t
	Nd_opt_dnssl_reserved U_int16_t
	Nd_opt_dnssl_lifetime U_int32_t
	Nd_opt_dnssl_domains  [8]U_int8_t
}

// Nd_opt_hdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_opt_hdr
type Nd_opt_hdr struct {
	Nd_opt_type U_int8_t
	Nd_opt_len  U_int8_t
}

// Nd_opt_mtu
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_opt_mtu
type Nd_opt_mtu struct {
	Nd_opt_mtu_type     U_int8_t
	Nd_opt_mtu_len      U_int8_t
	Nd_opt_mtu_reserved U_int16_t
	Nd_opt_mtu_mtu      U_int32_t
}

// Nd_opt_nonce
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_opt_nonce
type Nd_opt_nonce struct {
	Nd_opt_nonce_type U_int8_t
	Nd_opt_nonce_len  U_int8_t
	Nd_opt_nonce      [6]U_int8_t
}

// Nd_opt_pref64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_opt_pref64
type Nd_opt_pref64 struct {
	Nd_opt_pref64_type                U_int8_t
	Nd_opt_pref64_len                 U_int8_t
	Nd_opt_pref64_scaled_lifetime_plc U_int16_t
	Nd_opt_pref64_prefix              [3]U_int32_t
}

// Nd_opt_prefix_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_opt_prefix_info
type Nd_opt_prefix_info struct {
	Nd_opt_pi_type           U_int8_t
	Nd_opt_pi_len            U_int8_t
	Nd_opt_pi_prefix_len     U_int8_t
	Nd_opt_pi_flags_reserved U_int8_t
	Nd_opt_pi_valid_time     U_int32_t
	Nd_opt_pi_preferred_time U_int32_t
	Nd_opt_pi_reserved2      U_int32_t
	Nd_opt_pi_prefix         [4]uint32
}

// Nd_opt_pvd
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_opt_pvd
type Nd_opt_pvd struct {
	Nd_opt_pvd_type    U_int8_t
	Nd_opt_pvd_len     U_int8_t
	Nd_opt_flags_delay [2]U_int8_t
	Nd_opt_pvd_seq     U_int16_t
	Nd_opt_pvd_id      [1]U_int8_t
}

// Nd_opt_rd_hdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_opt_rd_hdr
type Nd_opt_rd_hdr struct {
	Nd_opt_rh_type      U_int8_t
	Nd_opt_rh_len       U_int8_t
	Nd_opt_rh_reserved1 U_int16_t
	Nd_opt_rh_reserved2 U_int32_t
}

// Nd_opt_rdnss
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_opt_rdnss
type Nd_opt_rdnss struct {
	Nd_opt_rdnss_type     U_int8_t
	Nd_opt_rdnss_len      U_int8_t
	Nd_opt_rdnss_reserved U_int16_t
	Nd_opt_rdnss_lifetime U_int32_t
	Nd_opt_rdnss_addr     [1]unsafe.Pointer
}

// Nd_opt_route_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_opt_route_info
type Nd_opt_route_info struct {
	Nd_opt_rti_type      U_int8_t
	Nd_opt_rti_len       U_int8_t
	Nd_opt_rti_prefixlen U_int8_t
	Nd_opt_rti_flags     U_int8_t
	Nd_opt_rti_lifetime  U_int32_t
}

// Nd_redirect
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_redirect
type Nd_redirect struct {
	Nd_rd_hdr    Icmp6_hdr
	Nd_rd_target [4]uint32
	Nd_rd_dst    [4]uint32
}

// Nd_router_advert
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_router_advert
type Nd_router_advert struct {
	Nd_ra_hdr        Icmp6_hdr
	Nd_ra_reachable  U_int32_t
	Nd_ra_retransmit U_int32_t
}

// Nd_router_solicit
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nd_router_solicit
type Nd_router_solicit struct {
	Nd_rs_hdr Icmp6_hdr
}

// Ndrv_demux_desc
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ndrv_demux_desc
type Ndrv_demux_desc struct {
	Type   U_int16_t
	Length U_int16_t
	Data   [14]uint16
}

// Ndrv_protocol_desc
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ndrv_protocol_desc
type Ndrv_protocol_desc struct {
	Version         U_int32_t
	Protocol_family U_int32_t
	Demux_count     U_int32_t
	Demux_list      *Ndrv_demux_desc
}

// Net_event_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/net_event_data
type Net_event_data struct {
	If_family U_int32_t
	If_unit   U_int32_t
	If_name   [16]int8
}

// Netfs_status
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/netfs_status
type Netfs_status struct {
	Ns_status      U_int32_t
	Ns_mountopts   [512]int8
	Ns_waittime    uint32
	Ns_threadcount uint32
}

// Newah
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/newah
type Newah struct {
	Ah_nxt     U_int8_t
	Ah_len     U_int8_t
	Ah_reserve U_int16_t
	Ah_spi     U_int32_t
	Ah_seq     U_int32_t
}

// Newesp
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/newesp
type Newesp struct {
	Esp_spi U_int32_t
	Esp_seq U_int32_t
}

// Nextvend
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nextvend
type Nextvend struct {
	Nv_magic   [4]U_char
	Nv_version U_char
	padding2   [1]byte
	Nv_U       [58]byte
}

// Nfs_args
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_args
type Nfs_args struct {
	Version      int32
	Addr         User32_addr_t
	Addrlen      uint8
	Sotype       int32
	Proto        int32
	Fh           User32_addr_t
	Fhsize       int32
	Flags        int32
	Wsize        int32
	Rsize        int32
	Readdirsize  int32
	Timeo        int32
	Retrans      int32
	Maxgrouplist int32
	Readahead    int32
	Leaseterm    int32
	Deadthresh   int32
	Hostname     User32_addr_t
	Acregmin     int32
	Acregmax     int32
	Acdirmin     int32
	Acdirmax     int32
	Auth         uint32
	Deadtimeout  uint32
}

// Nfs_etype
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_etype
type Nfs_etype struct {
	Count    uint32
	Selected uint32
	Etypes   [3]Nfs_supported_kerberos_etypes
}

// Nfs_exphandle
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_exphandle
type Nfs_exphandle struct {
	Nxh_version  uint32
	Nxh_fsid     uint32
	Nxh_expid    uint32
	Nxh_flags    uint16
	Nxh_reserved uint8
	Nxh_fidlen   uint32
}

// Nfs_export_args
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_export_args
type Nfs_export_args struct {
	Nxa_fsid     uint32
	Nxa_expid    uint32
	Nxa_fspath   User32_addr_t
	Nxa_exppath  User32_addr_t
	Nxa_flags    uint32
	Nxa_netcount uint32
	Nxa_nets     User32_addr_t
}

// Nfs_export_net_args
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_export_net_args
type Nfs_export_net_args struct {
	Nxna_flags uint32
	Nxna_cred  Xucred
	Nxna_addr  [16]uint64
	Nxna_mask  [16]uint64
	Nxna_sec   Nfs_sec
}

// Nfs_export_stat_desc
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_export_stat_desc
type Nfs_export_stat_desc struct {
	Rec_vers  uint32
	Rec_count uint64
}

// Nfs_export_stat_rec
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_export_stat_rec
type Nfs_export_stat_rec struct {
	Path          [1025]int8
	Ops           uint64
	Bytes_read    uint64
	Bytes_written uint64
}

// Nfs_filehandle
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_filehandle
type Nfs_filehandle struct {
	Nfh_len uint32
	Nfh_xh  Nfs_exphandle
	Nfh_fid [108]uint8
	Nfh_fhp *byte
}

// Nfs_sec
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_sec
type Nfs_sec struct {
	Count   int32
	Flavors [5]uint32
}

// Nfs_testmapid
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_testmapid
type Nfs_testmapid struct {
	Ntm_lookup  uint32
	Ntm_grpflag uint32
	Ntm_id      uint32
	Pad         uint32
	Ntm_guid    [4]uint32
	Ntm_name    [1024]int8
}

// Nfs_user_stat_desc
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_user_stat_desc
type Nfs_user_stat_desc struct {
	Rec_vers  uint32
	Rec_count uint32
}

// Nfs_user_stat_path_rec
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_user_stat_path_rec
type Nfs_user_stat_path_rec struct {
	Rec_type U_char
	Path     [1025]int8
}

// Nfs_user_stat_user_rec
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfs_user_stat_user_rec
type Nfs_user_stat_user_rec struct {
	Rec_type      U_char
	Uid           uint32
	Sock          [16]uint64
	Ops           uint64
	Bytes_read    uint64
	Bytes_written uint64
	Tm_start      int64
	Tm_last       int64
}

// Nfsclntstats
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfsclntstats
type Nfsclntstats struct {
	Attrcache_hits     uint64
	Attrcache_misses   uint64
	Lookupcache_hits   uint64
	Lookupcache_misses uint64
	Direofcache_hits   uint64
	Direofcache_misses uint64
	Accesscache_hits   uint64
	Accesscache_misses uint64
	Biocache_reads     uint64
	Read_bios          uint64
	Read_physios       uint64
	Biocache_writes    uint64
	Write_bios         uint64
	Write_physios      uint64
	Biocache_readlinks uint64
	Readlink_bios      uint64
	Biocache_readdirs  uint64
	Readdir_bios       uint64
	Rpccntv3           [23]uint64
	Nlm_lock           uint64
	Nlm_test           uint64
	Nlm_unlock         uint64
	Opcntv4            [59]uint64
	Cbopcntv4          [15]uint64
	Rpcretries         uint64
	Rpcrequests        uint64
	Rpctimeouts        uint64
	Rpcunexpected      uint64
	Rpcinvalid         uint64
	Pageins            uint64
	Pageouts           uint64
	Errs_common        [30]uint64
	Errs_v4            [78]uint64
	Errs_unknown       uint64
	Nfs_errs           unsafe.Pointer
	Nlmcnt             unsafe.Pointer
}

// Nfsd_args
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfsd_args
type Nfsd_args struct {
	Sock    int32
	Name    User32_addr_t
	Namelen int32
}

// Nfsrvstats
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nfsrvstats
type Nfsrvstats struct {
	Srvrpccntv3              [23]uint64
	Srvrpc_errs              uint64
	Srv_errs                 uint64
	Srvcache_inproghits      uint64
	Srvcache_idemdonehits    uint64
	Srvcache_nonidemdonehits uint64
	Srvcache_misses          uint64
	Srvvop_writes            uint64
	Errs_common              [30]uint64
	Errs_unknown             uint64
	Nfs_errs                 unsafe.Pointer
}

// Ni_reply_fqdn
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ni_reply_fqdn
type Ni_reply_fqdn struct {
	Ni_fqdn_ttl     U_int32_t
	Ni_fqdn_namelen U_int8_t
	Ni_fqdn_name    [3]U_int8_t
}

// Nlist - Describes an entry in the symbol table for 32-bit architectures. Declared in `/usr/include/mach-o/nlist.h`. See also [nlist_64](<https://developer.apple.com/documentation/kernel/nlist_64>).
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nlist
type Nlist struct {
	N_name  *byte
	N_type  uint8 // A byte value consisting of data accessed using four bit masks:
	N_other int8
	N_desc  int16          // A 16-bit value providing additional information about the nature of this symbol for non-stab symbols. The reference flags can be accessed using the `REFERENCE_TYPE` mask (0xF) and are defined as follows:
	N_value uint32         // An integer that contains the value of the symbol. The format of this value is different for each type of symbol table entry (as specified by the `n_type` field). For the `N_SECT` symbol type, `n_value` is the address of the symbol. See the description of the `n_type` field for information on other possible values.
	N_un    unsafe.Pointer // A union that holds an index into the string table, `n_strx`. To specify an empty string (`""`), set this value to 0. The `n_name` field is not used in Mach-O files.
	N_sect  uint8          // An integer specifying the number of the section that this symbol can be found in, or `NO_SECT` if the symbol is not to be found in any section of this image. The sections are contiguously numbered across segments, starting from 1, according to the order they appear in the `LC_SEGMENT` load commands.

}

// Nlist_64 - Describes an entry in the symbol table for 64-bit architectures. Declared in `/usr/include/mach-o/nlist.h`.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/nlist_64
type Nlist_64 struct {
	N_un    [1]uint32 // A union that holds an index into the string table, `n_strx`. To specify an empty string (`""`), set this value to 0.
	N_type  uint8     // A byte value consisting of data accessed using four bit masks:
	N_sect  uint8     // An integer specifying the number of the section that this symbol can be found in, or `NO_SECT` if the symbol is not to be found in any section of this image. The sections are contiguously numbered across segments, starting from 1, according to the order they appear in the `LC_SEGMENT` load commands.
	N_desc  uint16    // A 16-bit value providing additional information about the nature of this symbol. The reference flags can be accessed using the `REFERENCE_TYPE` mask (0xF) and are defined as follows:
	N_value uint64
}

// Note_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/note_command
type Note_command struct {
	Cmd        uint32
	Cmdsize    uint32
	Data_owner [16]int8
	Offset     uint64
	Size       uint64
}

// Ntptimeval
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ntptimeval
type Ntptimeval struct {
	Time       Timespec
	Maxerror   int
	Esterror   int
	Tai        int
	Time_state int32
}

// Ombstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ombstat
type Ombstat struct {
	M_mbufs     U_int32_t
	M_clusters  U_int32_t
	M_spare     U_int32_t
	M_clfree    U_int32_t
	M_drops     U_int32_t
	M_wait      U_int32_t
	M_drain     U_int32_t
	M_mtypes    [256]U_short
	M_mcfail    U_int32_t
	M_mpfail    U_int32_t
	M_msize     U_int32_t
	M_mclbytes  U_int32_t
	M_minclsize U_int32_t
	M_mlen      U_int32_t
	M_mhlen     U_int32_t
}

// Ostat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ostat
type Ostat struct {
	St_dev       uint16
	St_ino       uint64
	St_mode      uint16
	St_nlink     uint16
	St_uid       uint16
	St_gid       uint16
	St_rdev      uint16
	St_size      int32
	St_atimespec Timespec
	St_mtimespec Timespec
	St_ctimespec Timespec
	St_blksize   int32
	St_blocks    int32
	St_flags     uint32
	St_gen       uint32
}

// Persona_modify_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/persona_modify_info
type Persona_modify_info struct {
	Persona_id uint32
	Unique_pid uint64
}

// Persona_token
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/persona_token
type Persona_token struct {
	Originator Proc_persona_info
	Proximate  Proc_persona_info
}

// Portlabel_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/portlabel_info
type Portlabel_info struct {
	Portlabel_id     int16
	Portlabel_flags  uint16
	Portlabel_domain uint8
}

// Prebind_cksum_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/prebind_cksum_command
type Prebind_cksum_command struct {
	Cmd     uint32
	Cmdsize uint32
	Cksum   uint32
}

// Prebound_dylib_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/prebound_dylib_command
type Prebound_dylib_command struct {
	Cmd            uint32 // Common to all load command structures. For this structure, set to `LC_PREBOUND_DYLIB`.
	Cmdsize        uint32
	Name           [1]uint32
	Nmodules       uint32
	Linked_modules [1]uint32
}

// Priority_queue_deadline_max
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/priority_queue_deadline_max
type Priority_queue_deadline_max struct {
	Pq_root unsafe.Pointer
}

// Priority_queue_deadline_min
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/priority_queue_deadline_min
type Priority_queue_deadline_min struct {
	Pq_root unsafe.Pointer
}

// Priority_queue_max
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/priority_queue_max
type Priority_queue_max struct {
	Pq_root   unsafe.Pointer
	Pq_cmp_fn Priority_queue_compare_fn_t
}

// Priority_queue_min
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/priority_queue_min
type Priority_queue_min struct {
	Pq_root   unsafe.Pointer
	Pq_cmp_fn Priority_queue_compare_fn_t
}

// Priority_queue_sched_max
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/priority_queue_sched_max
type Priority_queue_sched_max struct {
	Pq_root unsafe.Pointer
}

// Priority_queue_sched_min
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/priority_queue_sched_min
type Priority_queue_sched_min struct {
	Pq_root unsafe.Pointer
}

// Priority_queue_sched_stable_max
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/priority_queue_sched_stable_max
type Priority_queue_sched_stable_max struct {
	Pq_root unsafe.Pointer
}

// Priority_queue_sched_stable_min
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/priority_queue_sched_stable_min
type Priority_queue_sched_stable_min struct {
	Pq_root unsafe.Pointer
}

// Proc_persona_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/proc_persona_info
type Proc_persona_info struct {
	Unique_pid uint64
	Pid        int32
	Flags      uint32
	Pidversion uint32
	Persona_id uint32
	Uid        uint32
	Gid        uint32
	Macho_uuid [16]uint8
}

// Proc_rlimit_control_wakeupmon
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/proc_rlimit_control_wakeupmon
type Proc_rlimit_control_wakeupmon struct {
	Wm_flags uint32
	Wm_rate  int32
}

// Pseminfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/pseminfo
type Pseminfo struct {
	Psem_flags            uint32
	Psem_usecount         uint32
	Psem_mode             uint16
	Psem_uid              uint32
	Psem_gid              uint32
	Psem_name             [32]int8
	Psem_semobject        unsafe.Pointer
	Psem_label            unsafe.Pointer
	Psem_creator_pid      int32
	Psem_creator_uniqueid uint64
}

// Pshminfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/pshminfo
type Pshminfo struct {
	Pshm_flags     uint32
	Pshm_usecount  uint32
	Pshm_length    int64
	Pshm_mode      uint16
	Pshm_uid       uint32
	Pshm_gid       uint32
	Pshm_name      [32]int8
	Pshm_memobject unsafe.Pointer
	Pshm_label     unsafe.Pointer
}

// Radvisory
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/radvisory
type Radvisory struct {
	Ra_offset int64
	Ra_count  int32
}

// Receive_sysdiagnose_notification_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/receive_sysdiagnose_notification_subsystem
type Receive_sysdiagnose_notification_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [2]unsafe.Pointer
}

// Receive_vfs_nspace_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/receive_vfs_nspace_subsystem-rhm
type Receive_vfs_nspace_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [8]unsafe.Pointer
}

// Reg_desc
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/reg_desc
type Reg_desc struct {
	Rd_mask   uint32
	Rd_shift  int32
	Rd_name   *byte
	Rd_format *byte
	Rd_values *Reg_values
}

// Reg_values
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/reg_values
type Reg_values struct {
	Rv_value uint32
	Rv_name  *byte
}

// Relocation_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/relocation_info
type Relocation_info struct {
	R_address int32 // In `MH_OBJECT` files, an offset from the start of the section to the item containing the address requiring relocation.
	bitfield1 uint32
}

// R_symbolnum returns the R_symbolnum bitfield.
func (s *Relocation_info) R_symbolnum() uint32 {
	return (s.bitfield1 >> 0) & ((1 << 24) - 1)
}

// SetR_symbolnum updates the R_symbolnum bitfield.
func (s *Relocation_info) SetR_symbolnum(v uint32) {
	const mask uint32 = (1 << 24) - 1
	s.bitfield1 = (s.bitfield1 &^ (mask << 0)) | ((v & mask) << 0)
}

// R_pcrel returns the R_pcrel bitfield.
func (s *Relocation_info) R_pcrel() uint32 {
	return (s.bitfield1 >> 24) & ((1 << 1) - 1)
}

// SetR_pcrel updates the R_pcrel bitfield.
func (s *Relocation_info) SetR_pcrel(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield1 = (s.bitfield1 &^ (mask << 24)) | ((v & mask) << 24)
}

// R_length returns the R_length bitfield.
func (s *Relocation_info) R_length() uint32 {
	return (s.bitfield1 >> 25) & ((1 << 2) - 1)
}

// SetR_length updates the R_length bitfield.
func (s *Relocation_info) SetR_length(v uint32) {
	const mask uint32 = (1 << 2) - 1
	s.bitfield1 = (s.bitfield1 &^ (mask << 25)) | ((v & mask) << 25)
}

// R_extern returns the R_extern bitfield.
func (s *Relocation_info) R_extern() uint32 {
	return (s.bitfield1 >> 27) & ((1 << 1) - 1)
}

// SetR_extern updates the R_extern bitfield.
func (s *Relocation_info) SetR_extern(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield1 = (s.bitfield1 &^ (mask << 27)) | ((v & mask) << 27)
}

// R_type returns the R_type bitfield.
func (s *Relocation_info) R_type() uint32 {
	return (s.bitfield1 >> 28) & ((1 << 4) - 1)
}

// SetR_type updates the R_type bitfield.
func (s *Relocation_info) SetR_type(v uint32) {
	const mask uint32 = (1 << 4) - 1
	s.bitfield1 = (s.bitfield1 &^ (mask << 28)) | ((v & mask) << 28)
}

// Rip6stat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rip6stat
type Rip6stat struct {
	Rip6s_ipackets    U_quad_t
	Rip6s_isum        U_quad_t
	Rip6s_badsum      U_quad_t
	Rip6s_nosock      U_quad_t
	Rip6s_nosockmcast U_quad_t
	Rip6s_fullsock    U_quad_t
	Rip6s_opackets    U_quad_t
}

// Rlimit
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rlimit
type Rlimit struct {
	Rlim_cur Rlim_t
	Rlim_max Rlim_t
}

// Route_in6_old
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/route_in6_old
type Route_in6_old struct {
	Ro_rt    unsafe.Pointer
	Ro_flags uint32
	Ro_dst   [7]uint32
}

// Route_old
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/route_old
type Route_old struct {
	Ro_rt    unsafe.Pointer
	Ro_flags uint32
	Ro_dst   [16]byte
}

// Routines_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/routines_command
type Routines_command struct {
	Cmd          uint32
	Cmdsize      uint32
	Init_address uint32 // An integer specifying the virtual memory address of the initialization function.
	Init_module  uint32
	Reserved1    uint32
	Reserved2    uint32 // Reserved for future use. Set this field to `0`.
	Reserved3    uint32 // Reserved for future use. Set this field to `0`.
	Reserved4    uint32
	Reserved5    uint32
	Reserved6    uint32
}

// Routines_command_64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/routines_command_64
type Routines_command_64 struct {
	Cmd          uint32 // Common to all load command structures. For this structure, set to `LC_ROUTINES_64`.
	Cmdsize      uint32
	Init_address uint64
	Init_module  uint64
	Reserved1    uint64
	Reserved2    uint64 // Reserved for future use. Set this field to `0`.
	Reserved3    uint64
	Reserved4    uint64
	Reserved5    uint64 // Reserved for future use. Set this field to `0`.
	Reserved6    uint64
}

// Rpath_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rpath_command
type Rpath_command struct {
	Cmd     uint32
	Cmdsize uint32
	Path    [1]uint32
}

// Rpc_signature
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rpc_signature
type Rpc_signature struct {
	Rd  [5]uint64
	Rad [1]unsafe.Pointer
}

// Rr_pco_match
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rr_pco_match
type Rr_pco_match struct {
	Rpm_code     U_int8_t
	Rpm_len      U_int8_t
	Rpm_ordinal  U_int8_t
	Rpm_matchlen U_int8_t
	Rpm_minlen   U_int8_t
	Rpm_maxlen   U_int8_t
	Rpm_reserved U_int16_t
	Rpm_prefix   [4]uint32
}

// Rr_pco_use
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rr_pco_use
type Rr_pco_use struct {
	Rpu_uselen  U_int8_t
	Rpu_keeplen U_int8_t
	Rpu_ramask  U_int8_t
	Rpu_raflags U_int8_t
	Rpu_vltime  U_int32_t
	Rpu_pltime  U_int32_t
	Rpu_flags   U_int32_t
	Rpu_prefix  [4]uint32
}

// Rr_result
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rr_result
type Rr_result struct {
	Rrr_flags      U_int16_t
	Rrr_ordinal    U_int8_t
	Rrr_matchedlen U_int8_t
	Rrr_ifid       U_int32_t
	Rrr_prefix     [4]uint32
}

// Rslvmulti_req
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rslvmulti_req
type Rslvmulti_req struct {
	Sa   Pointer
	Llsa unsafe.Pointer
}

// Rt_addrinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rt_addrinfo
type Rt_addrinfo struct {
	Rti_addrs int32
	Rti_info  [8]unsafe.Pointer
}

// Rt_addrinfo_ext
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rt_addrinfo_ext
type Rt_addrinfo_ext struct {
	Rtix_info      Rt_addrinfo
	Rtix_tiny_addr [8]unsafe.Pointer
	Rtix_next_tiny uint8
}

// Rt_metrics
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rt_metrics
type Rt_metrics struct {
	Rmx_locks    U_int32_t
	Rmx_mtu      U_int32_t
	Rmx_hopcount U_int32_t
	Rmx_expire   int32
	Rmx_recvpipe U_int32_t
	Rmx_sendpipe U_int32_t
	Rmx_ssthresh U_int32_t
	Rmx_rtt      U_int32_t
	Rmx_rttvar   U_int32_t
	Rmx_pksent   U_int32_t
	Rmx_filler   [4]U_int32_t
}

// Rt_msghdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rt_msghdr
type Rt_msghdr struct {
	Rtm_msglen  U_short
	Rtm_version U_char
	Rtm_type    U_char
	Rtm_index   U_short
	Rtm_flags   int32
	Rtm_addrs   int32
	Rtm_pid     int32
	Rtm_seq     int32
	Rtm_errno   int32
	Rtm_use     int32
	Rtm_inits   U_int32_t
	Rtm_rmx     Rt_metrics
}

// Rt_msghdr2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rt_msghdr2
type Rt_msghdr2 struct {
	Rtm_msglen      U_short
	Rtm_version     U_char
	Rtm_type        U_char
	Rtm_index       U_short
	Rtm_flags       int32
	Rtm_addrs       int32
	Rtm_refcnt      int32
	Rtm_parentflags int32
	Rtm_reserved    int32
	Rtm_use         int32
	Rtm_inits       U_int32_t
	Rtm_rmx         Rt_metrics
}

// Rt_msghdr_common
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rt_msghdr_common
type Rt_msghdr_common struct {
	Rtm_msglen  U_short
	Rtm_version U_char
	Rtm_type    U_char
	Rtm_index   U_short
	Rtm_flags   int32
	Rtm_addrs   int32
	Rtm_pid     int32
	Rtm_seq     int32
	Rtm_errno   int32
	Rtm_use     int32
}

// Rt_msghdr_ext
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rt_msghdr_ext
type Rt_msghdr_ext struct {
	Rtm_msglen   U_short
	Rtm_version  U_char
	Rtm_type     U_char
	Rtm_index    U_int32_t
	Rtm_flags    U_int32_t
	Rtm_reserved U_int32_t
	Rtm_addrs    U_int32_t
	Rtm_pid      int32
	Rtm_seq      int32
	Rtm_errno    int32
	Rtm_use      U_int32_t
	Rtm_inits    U_int32_t
	Rtm_rmx      Rt_metrics
	Rtm_ri       Rt_reach_info
}

// Rt_msghdr_prelude
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rt_msghdr_prelude
type Rt_msghdr_prelude struct {
	Rtm_msglen U_short
}

// Rt_reach_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rt_reach_info
type Rt_reach_info struct {
	Ri_refcnt     U_int32_t
	Ri_probes     U_int32_t
	Ri_snd_expire U_int64_t
	Ri_rcv_expire U_int64_t
	Ri_rssi       int32
	Ri_lqm        int32
	Ri_npm        int32
}

// Rtstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rtstat
type Rtstat struct {
	Rts_badredirect  int16
	Rts_dynamic      int16
	Rts_newgateway   int16
	Rts_unreach      int16
	Rts_wildcard     int16
	Rts_badrtgwroute int16
}

// Rtstat_64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rtstat_64
type Rtstat_64 struct {
	Rts_badredirect  uint64
	Rts_dynamic      uint64
	Rts_newgateway   uint64
	Rts_unreach      uint64
	Rts_wildcard     uint64
	Rts_badrtgwroute uint64
}

// Rusage
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rusage
type Rusage struct {
	Ru_utime    Timeval
	Ru_stime    Timeval
	Ru_maxrss   int
	Ru_ixrss    int
	Ru_idrss    int
	Ru_isrss    int
	Ru_minflt   int
	Ru_majflt   int
	Ru_nswap    int
	Ru_inblock  int
	Ru_oublock  int
	Ru_msgsnd   int
	Ru_msgrcv   int
	Ru_nsignals int
	Ru_nvcsw    int
	Ru_nivcsw   int
}

// Rusage_info_v0
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rusage_info_v0
type Rusage_info_v0 struct {
	Ri_uuid               [16]uint8
	Ri_user_time          uint64
	Ri_system_time        uint64
	Ri_pkg_idle_wkups     uint64
	Ri_interrupt_wkups    uint64
	Ri_pageins            uint64
	Ri_wired_size         uint64
	Ri_resident_size      uint64
	Ri_phys_footprint     uint64
	Ri_proc_start_abstime uint64
	Ri_proc_exit_abstime  uint64
}

// Rusage_info_v1
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rusage_info_v1
type Rusage_info_v1 struct {
	Ri_uuid                  [16]uint8
	Ri_user_time             uint64
	Ri_system_time           uint64
	Ri_pkg_idle_wkups        uint64
	Ri_interrupt_wkups       uint64
	Ri_pageins               uint64
	Ri_wired_size            uint64
	Ri_resident_size         uint64
	Ri_phys_footprint        uint64
	Ri_proc_start_abstime    uint64
	Ri_proc_exit_abstime     uint64
	Ri_child_user_time       uint64
	Ri_child_system_time     uint64
	Ri_child_pkg_idle_wkups  uint64
	Ri_child_interrupt_wkups uint64
	Ri_child_pageins         uint64
	Ri_child_elapsed_abstime uint64
}

// Rusage_info_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rusage_info_v2
type Rusage_info_v2 struct {
	Ri_uuid                  [16]uint8
	Ri_user_time             uint64
	Ri_system_time           uint64
	Ri_pkg_idle_wkups        uint64
	Ri_interrupt_wkups       uint64
	Ri_pageins               uint64
	Ri_wired_size            uint64
	Ri_resident_size         uint64
	Ri_phys_footprint        uint64
	Ri_proc_start_abstime    uint64
	Ri_proc_exit_abstime     uint64
	Ri_child_user_time       uint64
	Ri_child_system_time     uint64
	Ri_child_pkg_idle_wkups  uint64
	Ri_child_interrupt_wkups uint64
	Ri_child_pageins         uint64
	Ri_child_elapsed_abstime uint64
	Ri_diskio_bytesread      uint64
	Ri_diskio_byteswritten   uint64
}

// Rusage_info_v3
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rusage_info_v3
type Rusage_info_v3 struct {
	Ri_uuid                          [16]uint8
	Ri_user_time                     uint64
	Ri_system_time                   uint64
	Ri_pkg_idle_wkups                uint64
	Ri_interrupt_wkups               uint64
	Ri_pageins                       uint64
	Ri_wired_size                    uint64
	Ri_resident_size                 uint64
	Ri_phys_footprint                uint64
	Ri_proc_start_abstime            uint64
	Ri_proc_exit_abstime             uint64
	Ri_child_user_time               uint64
	Ri_child_system_time             uint64
	Ri_child_pkg_idle_wkups          uint64
	Ri_child_interrupt_wkups         uint64
	Ri_child_pageins                 uint64
	Ri_child_elapsed_abstime         uint64
	Ri_diskio_bytesread              uint64
	Ri_diskio_byteswritten           uint64
	Ri_cpu_time_qos_default          uint64
	Ri_cpu_time_qos_maintenance      uint64
	Ri_cpu_time_qos_background       uint64
	Ri_cpu_time_qos_utility          uint64
	Ri_cpu_time_qos_legacy           uint64
	Ri_cpu_time_qos_user_initiated   uint64
	Ri_cpu_time_qos_user_interactive uint64
	Ri_billed_system_time            uint64
	Ri_serviced_system_time          uint64
}

// Rusage_info_v4
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rusage_info_v4
type Rusage_info_v4 struct {
	Ri_uuid                          [16]uint8
	Ri_user_time                     uint64
	Ri_system_time                   uint64
	Ri_pkg_idle_wkups                uint64
	Ri_interrupt_wkups               uint64
	Ri_pageins                       uint64
	Ri_wired_size                    uint64
	Ri_resident_size                 uint64
	Ri_phys_footprint                uint64
	Ri_proc_start_abstime            uint64
	Ri_proc_exit_abstime             uint64
	Ri_child_user_time               uint64
	Ri_child_system_time             uint64
	Ri_child_pkg_idle_wkups          uint64
	Ri_child_interrupt_wkups         uint64
	Ri_child_pageins                 uint64
	Ri_child_elapsed_abstime         uint64
	Ri_diskio_bytesread              uint64
	Ri_diskio_byteswritten           uint64
	Ri_cpu_time_qos_default          uint64
	Ri_cpu_time_qos_maintenance      uint64
	Ri_cpu_time_qos_background       uint64
	Ri_cpu_time_qos_utility          uint64
	Ri_cpu_time_qos_legacy           uint64
	Ri_cpu_time_qos_user_initiated   uint64
	Ri_cpu_time_qos_user_interactive uint64
	Ri_billed_system_time            uint64
	Ri_serviced_system_time          uint64
	Ri_logical_writes                uint64
	Ri_lifetime_max_phys_footprint   uint64
	Ri_instructions                  uint64
	Ri_cycles                        uint64
	Ri_billed_energy                 uint64
	Ri_serviced_energy               uint64
	Ri_interval_max_phys_footprint   uint64
	Ri_runnable_time                 uint64
}

// Rusage_info_v5
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/rusage_info_v5
type Rusage_info_v5 struct {
	Ri_uuid                          [16]uint8
	Ri_user_time                     uint64
	Ri_system_time                   uint64
	Ri_pkg_idle_wkups                uint64
	Ri_interrupt_wkups               uint64
	Ri_pageins                       uint64
	Ri_wired_size                    uint64
	Ri_resident_size                 uint64
	Ri_phys_footprint                uint64
	Ri_proc_start_abstime            uint64
	Ri_proc_exit_abstime             uint64
	Ri_child_user_time               uint64
	Ri_child_system_time             uint64
	Ri_child_pkg_idle_wkups          uint64
	Ri_child_interrupt_wkups         uint64
	Ri_child_pageins                 uint64
	Ri_child_elapsed_abstime         uint64
	Ri_diskio_bytesread              uint64
	Ri_diskio_byteswritten           uint64
	Ri_cpu_time_qos_default          uint64
	Ri_cpu_time_qos_maintenance      uint64
	Ri_cpu_time_qos_background       uint64
	Ri_cpu_time_qos_utility          uint64
	Ri_cpu_time_qos_legacy           uint64
	Ri_cpu_time_qos_user_initiated   uint64
	Ri_cpu_time_qos_user_interactive uint64
	Ri_billed_system_time            uint64
	Ri_serviced_system_time          uint64
	Ri_logical_writes                uint64
	Ri_lifetime_max_phys_footprint   uint64
	Ri_instructions                  uint64
	Ri_cycles                        uint64
	Ri_billed_energy                 uint64
	Ri_serviced_energy               uint64
	Ri_interval_max_phys_footprint   uint64
	Ri_runnable_time                 uint64
	Ri_flags                         uint64
}

// Sadb_address
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_address
type Sadb_address struct {
	Sadb_address_len       U_int16_t
	Sadb_address_exttype   U_int16_t
	Sadb_address_proto     U_int8_t
	Sadb_address_prefixlen U_int8_t
	Sadb_address_reserved  U_int16_t
}

// Sadb_alg
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_alg
type Sadb_alg struct {
	Sadb_alg_id       U_int8_t
	Sadb_alg_ivlen    U_int8_t
	Sadb_alg_minbits  U_int16_t
	Sadb_alg_maxbits  U_int16_t
	Sadb_alg_reserved U_int16_t
}

// Sadb_comb
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_comb
type Sadb_comb struct {
	Sadb_comb_auth             U_int8_t
	Sadb_comb_encrypt          U_int8_t
	Sadb_comb_flags            U_int16_t
	Sadb_comb_auth_minbits     U_int16_t
	Sadb_comb_auth_maxbits     U_int16_t
	Sadb_comb_encrypt_minbits  U_int16_t
	Sadb_comb_encrypt_maxbits  U_int16_t
	Sadb_comb_reserved         U_int32_t
	Sadb_comb_soft_allocations U_int32_t
	Sadb_comb_hard_allocations U_int32_t
	Sadb_comb_soft_bytes       U_int64_t
	Sadb_comb_hard_bytes       U_int64_t
	Sadb_comb_soft_addtime     U_int64_t
	Sadb_comb_hard_addtime     U_int64_t
	Sadb_comb_soft_usetime     U_int64_t
	Sadb_comb_hard_usetime     U_int64_t
}

// Sadb_ext
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_ext
type Sadb_ext struct {
	Sadb_ext_len  U_int16_t
	Sadb_ext_type U_int16_t
}

// Sadb_ident
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_ident
type Sadb_ident struct {
	Sadb_ident_len      U_int16_t
	Sadb_ident_exttype  U_int16_t
	Sadb_ident_type     U_int16_t
	Sadb_ident_reserved U_int16_t
	Sadb_ident_id       U_int64_t
}

// Sadb_key
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_key
type Sadb_key struct {
	Sadb_key_len      U_int16_t
	Sadb_key_exttype  U_int16_t
	Sadb_key_bits     U_int16_t
	Sadb_key_reserved U_int16_t
}

// Sadb_lifetime
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_lifetime
type Sadb_lifetime struct {
	Sadb_lifetime_len         U_int16_t
	Sadb_lifetime_exttype     U_int16_t
	Sadb_lifetime_allocations U_int32_t
	Sadb_lifetime_bytes       U_int64_t
	Sadb_lifetime_addtime     U_int64_t
	Sadb_lifetime_usetime     U_int64_t
}

// Sadb_msg
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_msg
type Sadb_msg struct {
	Sadb_msg_version  U_int8_t
	Sadb_msg_type     U_int8_t
	Sadb_msg_errno    U_int8_t
	Sadb_msg_satype   U_int8_t
	Sadb_msg_len      U_int16_t
	Sadb_msg_reserved U_int16_t
	Sadb_msg_seq      U_int32_t
	Sadb_msg_pid      U_int32_t
}

// Sadb_prop
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_prop
type Sadb_prop struct {
	Sadb_prop_len      U_int16_t
	Sadb_prop_exttype  U_int16_t
	Sadb_prop_replay   U_int8_t
	Sadb_prop_reserved [3]U_int8_t
}

// Sadb_sa
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_sa
type Sadb_sa struct {
	Sadb_sa_len     U_int16_t
	Sadb_sa_exttype U_int16_t
	Sadb_sa_spi     U_int32_t
	Sadb_sa_replay  U_int8_t
	Sadb_sa_state   U_int8_t
	Sadb_sa_auth    U_int8_t
	Sadb_sa_encrypt U_int8_t
	Sadb_sa_flags   U_int32_t
}

// Sadb_sastat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_sastat
type Sadb_sastat struct {
	Sadb_sastat_len      U_int16_t
	Sadb_sastat_exttype  U_int16_t
	Sadb_sastat_dir      U_int32_t
	Sadb_sastat_reserved U_int32_t
	Sadb_sastat_list_len U_int32_t
}

// Sadb_sens
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_sens
type Sadb_sens struct {
	Sadb_sens_len         U_int16_t
	Sadb_sens_exttype     U_int16_t
	Sadb_sens_dpd         U_int32_t
	Sadb_sens_sens_level  U_int8_t
	Sadb_sens_sens_len    U_int8_t
	Sadb_sens_integ_level U_int8_t
	Sadb_sens_integ_len   U_int8_t
	Sadb_sens_reserved    U_int32_t
}

// Sadb_session_id
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_session_id
type Sadb_session_id struct {
	Sadb_session_id_len     U_int16_t
	Sadb_session_id_exttype U_int16_t
	Sadb_session_id_v       [2]U_int64_t
}

// Sadb_spirange
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_spirange
type Sadb_spirange struct {
	Sadb_spirange_len      U_int16_t
	Sadb_spirange_exttype  U_int16_t
	Sadb_spirange_min      U_int32_t
	Sadb_spirange_max      U_int32_t
	Sadb_spirange_reserved U_int32_t
}

// Sadb_supported
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_supported
type Sadb_supported struct {
	Sadb_supported_len      U_int16_t
	Sadb_supported_exttype  U_int16_t
	Sadb_supported_reserved U_int32_t
}

// Sadb_x_ipsecrequest
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_x_ipsecrequest
type Sadb_x_ipsecrequest struct {
	Sadb_x_ipsecrequest_len   U_int16_t
	Sadb_x_ipsecrequest_proto U_int16_t
	Sadb_x_ipsecrequest_mode  U_int8_t
	Sadb_x_ipsecrequest_level U_int8_t
	Sadb_x_ipsecrequest_reqid U_int16_t
}

// Sadb_x_kmprivate
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_x_kmprivate
type Sadb_x_kmprivate struct {
	Sadb_x_kmprivate_len      U_int16_t
	Sadb_x_kmprivate_exttype  U_int16_t
	Sadb_x_kmprivate_reserved U_int32_t
}

// Sadb_x_policy
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_x_policy
type Sadb_x_policy struct {
	Sadb_x_policy_len       U_int16_t
	Sadb_x_policy_exttype   U_int16_t
	Sadb_x_policy_type      U_int16_t
	Sadb_x_policy_dir       U_int8_t
	Sadb_x_policy_reserved  U_int8_t
	Sadb_x_policy_id        U_int32_t
	Sadb_x_policy_reserved2 U_int32_t
}

// Sadb_x_sa2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sadb_x_sa2
type Sadb_x_sa2 struct {
	Sadb_x_sa2_len       U_int16_t
	Sadb_x_sa2_exttype   U_int16_t
	Sadb_x_sa2_mode      U_int8_t
	Sadb_x_sa2_reserved1 U_int8_t
	Sadb_x_sa2_reserved2 U_int16_t
	Sadb_x_sa2_sequence  U_int32_t
	Sadb_x_sa2_reqid     U_int32_t
}

// Sastat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sastat
type Sastat struct {
	Spi     U_int32_t
	Created U_int32_t
	Lft_c   Sadb_lifetime
}

// Sbuf
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sbuf
type Sbuf struct {
	S_buf    *byte
	S_unused unsafe.Pointer
	S_size   int32
	S_len    int32
	S_flags  int32
}

// Scattered_relocation_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/scattered_relocation_info
type Scattered_relocation_info struct {
	bitfield0 uint32
	R_value   int32 // The address of the relocatable expression for the item in the file that needs to be updated if the address is changed. For relocatable expressions with the difference of two section addresses, the address from which to subtract (in mathematical terms, the minuend) is contained in the first relocation entry and the address to subtract (the subtrahend) is contained in the second relocation entry.

}

// R_address returns the R_address bitfield.
func (s *Scattered_relocation_info) R_address() uint32 {
	return (s.bitfield0 >> 0) & ((1 << 24) - 1)
}

// SetR_address updates the R_address bitfield.
func (s *Scattered_relocation_info) SetR_address(v uint32) {
	const mask uint32 = (1 << 24) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// R_type returns the R_type bitfield.
func (s *Scattered_relocation_info) R_type() uint32 {
	return (s.bitfield0 >> 24) & ((1 << 4) - 1)
}

// SetR_type updates the R_type bitfield.
func (s *Scattered_relocation_info) SetR_type(v uint32) {
	const mask uint32 = (1 << 4) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 24)) | ((v & mask) << 24)
}

// R_length returns the R_length bitfield.
func (s *Scattered_relocation_info) R_length() uint32 {
	return (s.bitfield0 >> 28) & ((1 << 2) - 1)
}

// SetR_length updates the R_length bitfield.
func (s *Scattered_relocation_info) SetR_length(v uint32) {
	const mask uint32 = (1 << 2) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 28)) | ((v & mask) << 28)
}

// R_pcrel returns the R_pcrel bitfield.
func (s *Scattered_relocation_info) R_pcrel() uint32 {
	return (s.bitfield0 >> 30) & ((1 << 1) - 1)
}

// SetR_pcrel updates the R_pcrel bitfield.
func (s *Scattered_relocation_info) SetR_pcrel(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 30)) | ((v & mask) << 30)
}

// R_scattered returns the R_scattered bitfield.
func (s *Scattered_relocation_info) R_scattered() uint32 {
	return (s.bitfield0 >> 31) & ((1 << 1) - 1)
}

// SetR_scattered updates the R_scattered bitfield.
func (s *Scattered_relocation_info) SetR_scattered(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 31)) | ((v & mask) << 31)
}

// Searchstate
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/searchstate
type Searchstate struct {
	Ss_union_flags uint32
	Ss_union_layer uint32
	Ss_fsstate     [548]U_char
}

// Section
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/section
type Section struct {
	Sectname  [16]int8
	Segname   [16]int8
	Addr      uint32
	Size      uint32
	Offset    uint32
	Align     uint32
	Reloff    uint32
	Nreloc    uint32
	Flags     uint32
	Reserved1 uint32
	Reserved2 uint32
}

// Section_64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/section_64
type Section_64 struct {
	Sectname  [16]int8
	Segname   [16]int8 // A string specifying the name of the segment that should eventually contain this section. For compactness, intermediate object files—files of type `MH_OBJECT`—contain only one segment, in which all sections are placed. The static linker places each section in the named segment when building the final product (any file that is not of type `MH_OBJECT`).
	Addr      uint64
	Size      uint64
	Offset    uint32
	Align     uint32
	Reloff    uint32
	Nreloc    uint32
	Flags     uint32
	Reserved1 uint32
	Reserved2 uint32
	Reserved3 uint32
}

// Segment_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/segment_command
type Segment_command struct {
	Cmd      uint32 // Common to all load command structures. Set to `LC_SEGMENT` for this structure.
	Cmdsize  uint32
	Segname  [16]int8
	Vmaddr   uint32
	Vmsize   uint32 // Indicates the number of bytes of virtual memory occupied by this segment. See also the description of `filesize`, below.
	Fileoff  uint32 // Indicates the offset in this file of the data to be mapped at `vmaddr`.
	Filesize uint32
	Maxprot  Vm_prot_t
	Initprot Vm_prot_t
	Nsects   uint32
	Flags    uint32
}

// Segment_command_64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/segment_command_64
type Segment_command_64 struct {
	Cmd      uint32
	Cmdsize  uint32
	Segname  [16]int8
	Vmaddr   uint64
	Vmsize   uint64 // Indicates the number of bytes of virtual memory occupied by this segment. See also the description of `filesize`, below.
	Fileoff  uint64
	Filesize uint64 // Indicates the number of bytes occupied by this segment on disk. For segments that require more memory at runtime than they do at build time, `vmsize` can be larger than `filesize`. For example, the `__PAGEZERO` segment generated by the linker for `MH_EXECUTABLE` files has a `vmsize` of 0x1000 but a `filesize` of 0. Because `__PAGEZERO` contains no data, there is no need for it to occupy any space until runtime. Also, the static linker often allocates uninitialized data at the end of the `__DATA` segment; in this case, the `vmsize` is larger than the `filesize`. The loader guarantees that any memory of this sort is initialized with zeros.
	Maxprot  Vm_prot_t
	Initprot Vm_prot_t
	Nsects   uint32 // Indicates the number of section data structures following this load command.
	Flags    uint32
}

// Sem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sem
type Sem struct {
	Semval  uint16
	Sempid  int32
	Semncnt uint16
	Semzcnt uint16
}

// Sembuf
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sembuf
type Sembuf struct {
	Sem_num uint16
	Sem_op  int16
	Sem_flg int16
}

// Sf_hdtr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sf_hdtr
type Sf_hdtr struct {
	Headers  *Iovec
	Hdr_cnt  int32
	Trailers *Iovec
	Trl_cnt  int32
}

// Sflt_filter
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sflt_filter
type Sflt_filter struct {
	Sf_handle       Sflt_handle    // A value used to find socket filters by applications. An application can use this value to specify that this filter should be attached when using the SO_NKE socket option.
	Sf_flags        int32          // Indicate whether this filter should be attached to all new sockets or just those that request the filter be attached using the SO_NKE socket option. If this filter utilizes the socket filter extension fields, it must also set SFLT_EXTENDED.
	Sf_name         *byte          // A name used for debug purposes.
	Sf_unregistered unsafe.Pointer // Your function for being notified when your filter has been unregistered.
	Sf_attach       unsafe.Pointer // Your function for handling attaches to sockets.
	Sf_detach       unsafe.Pointer // Your function for handling detaches from sockets.
	Sf_notify       unsafe.Pointer // Your function for handling events. May be null.
	Sf_getpeername  unsafe.Pointer
	Sf_getsockname  unsafe.Pointer
	Sf_data_in      unsafe.Pointer // Your function for handling incoming data. May be null.
	Sf_data_out     unsafe.Pointer // Your function for handling outgoing data. May be null.
	Sf_connect_in   unsafe.Pointer // Your function for handling inbound connections. May be null.
	Sf_connect_out  unsafe.Pointer // Your function for handling outbound connections. May be null.
	Sf_bind         unsafe.Pointer // Your function for handling binds. May be null.
	Sf_setoption    unsafe.Pointer // Your function for handling setsockopt. May be null.
	Sf_getoption    unsafe.Pointer // Your function for handling getsockopt. May be null.
	Sf_listen       unsafe.Pointer // Your function for handling listen. May be null.
	Sf_ioctl        unsafe.Pointer // Your function for handling ioctls. May be null.
	Sf_ext_len      uint32
	Sf_ext_accept   unsafe.Pointer
	Sf_ext_rsvd     unsafe.Pointer
	Sf_ext          [7]uint64
}

// Sgttyb
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sgttyb
type Sgttyb struct {
	Sg_ispeed int8
	Sg_ospeed int8
	Sg_erase  int8
	Sg_kill   int8
	Sg_flags  int16
}

// Shared_file_mapping_np
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/shared_file_mapping_np
type Shared_file_mapping_np struct {
	Sfm_address     Mach_vm_address_t
	Sfm_size        Mach_vm_size_t
	Sfm_file_offset Mach_vm_offset_t
	Sfm_max_prot    Vm_prot_t
	Sfm_init_prot   Vm_prot_t
}

// Shared_file_np
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/shared_file_np
type Shared_file_np struct {
	Sf_fd             int32
	Sf_mappings_count uint32
	Sf_slide          uint32
}

// Shared_region_range_np
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/shared_region_range_np
type Shared_region_range_np struct {
	Srr_address Mach_vm_address_t
	Srr_size    Mach_vm_size_t
}

// Sigaction
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sigaction
type Sigaction struct {
	__sigaction_u unsafe.Pointer
	Sa_mask       Sigset_t
	Sa_flags      int32
}

// Sigstack
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sigstack
type Sigstack struct {
	Ss_sp      *byte
	Ss_onstack int32
}

// Sigvec
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sigvec
type Sigvec struct {
	Sv_handler unsafe.Pointer
	Sv_mask    int32
	Sv_flags   int32
}

// Smrq_link
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/smrq_link
type Smrq_link struct {
	Next unsafe.Pointer
	Prev unsafe.Pointer
}

// Smrq_list_head
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/smrq_list_head
type Smrq_list_head struct {
	First unsafe.Pointer
}

// Smrq_slink
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/smrq_slink
type Smrq_slink struct {
	Next unsafe.Pointer
}

// Smrq_slist_head
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/smrq_slist_head
type Smrq_slist_head struct {
	First unsafe.Pointer
}

// Smrq_stailq_head
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/smrq_stailq_head
type Smrq_stailq_head struct {
	First unsafe.Pointer
	Last  unsafe.Pointer
}

// Smrq_tailq_head
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/smrq_tailq_head
type Smrq_tailq_head struct {
	First unsafe.Pointer
	Last  unsafe.Pointer
}

// So_nke
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/so_nke
type So_nke struct {
	Nke_handle uint32
	Nke_where  uint32
	Nke_flags  int32
	Reserved   [4]U_int32_t
}

// So_np_extensions
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/so_np_extensions
type So_np_extensions struct {
	Npx_flags U_int32_t
	Npx_mask  U_int32_t
}

// Sockaddr_ctl
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sockaddr_ctl
type Sockaddr_ctl struct {
	Sc_len      U_char // The length of the structure.
	Sc_family   U_char // AF_SYSTEM.
	Ss_sysaddr  U_int16_t
	Sc_id       U_int32_t
	Sc_unit     U_int32_t
	Sc_reserved [5]U_int32_t
}

// Sockaddr_dl
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sockaddr_dl
type Sockaddr_dl struct {
	Sdl_len    U_char
	Sdl_family U_char
	Sdl_index  U_short
	Sdl_type   U_char
	Sdl_nlen   U_char
	Sdl_alen   U_char
	Sdl_slen   U_char
	Sdl_data   [12]int8
}

// Sockaddr_in
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sockaddr_in
type Sockaddr_in struct {
	Sin_len    uint8
	Sin_family uint8
	Sin_port   uint16
	Sin_addr   In_addr
	Sin_zero   [8]int8
}

// Sockaddr_in6
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sockaddr_in6
type Sockaddr_in6 struct {
	Sin6_len      uint8
	Sin6_family   uint8
	Sin6_port     uint16
	Sin6_flowinfo uint32
	Sin6_addr     [4]uint32
	Sin6_scope_id uint32
}

// Sockaddr_inarp
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sockaddr_inarp
type Sockaddr_inarp struct {
	Sin_len     U_char
	Sin_family  U_char
	Sin_port    U_short
	Sin_addr    In_addr
	Sin_srcaddr In_addr
	Sin_tos     U_short
	Sin_other   U_short
}

// Sockaddr_inifscope
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sockaddr_inifscope
type Sockaddr_inifscope struct {
	Sin_len    uint8
	Sin_family uint8
	Sin_port   uint16
	Sin_addr   In_addr
	Un         [2]uint32
}

// Sockaddr_ndrv
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sockaddr_ndrv
type Sockaddr_ndrv struct {
	Snd_len    uint8
	Snd_family uint8
	Snd_name   [16]uint8
}

// Sockaddr_sys
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sockaddr_sys
type Sockaddr_sys struct {
	Ss_len      U_char
	Ss_family   U_char
	Ss_sysaddr  U_int16_t
	Ss_reserved [7]U_int32_t
}

// Sockaddr_un
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sockaddr_un
type Sockaddr_un struct {
	Sun_len    uint8
	Sun_family uint8
	Sun_path   [104]int8
}

// Sockaddr_vm
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sockaddr_vm
type Sockaddr_vm struct {
	Svm_len       uint8
	Svm_family    uint8
	Svm_reserved1 uint16
	Svm_port      uint32
	Svm_cid       uint32
}

// Sockproto
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sockproto
type Sockproto struct {
	Sp_family   uint16
	Sp_protocol uint16
}

// Source_version_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/source_version_command
type Source_version_command struct {
	Cmd     uint32
	Cmdsize uint32
	Version uint64
}

// Specinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/specinfo
type Specinfo struct {
	Si_hashchain     unsafe.Pointer
	Si_specnext      unsafe.Pointer
	Si_flags         int
	Si_rdev          int32
	Si_opencount     int32
	Si_size          Daddr_t
	Si_lastr         Daddr64_t
	Si_devsize       U_int64_t
	Si_initted       U_int8_t
	Si_throttleable  U_int8_t
	Si_isssd         U_int16_t
	Si_devbsdunit    U_int32_t
	Si_throttle_mask U_int64_t
	Si_mountingowner Thread_t
}

// Stack_snapshot_frame32
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stack_snapshot_frame32
type Stack_snapshot_frame32 struct {
	Lr uint32
	Sp uint32
}

// Stack_snapshot_frame64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stack_snapshot_frame64
type Stack_snapshot_frame64 struct {
	Lr uint64
	Sp uint64
}

// Stack_snapshot_stacktop
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stack_snapshot_stacktop
type Stack_snapshot_stacktop struct {
	Sp             uint64
	Stack_contents [8]uint8
}

// Stackshot_cpu_architecture
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_cpu_architecture
type Stackshot_cpu_architecture struct {
	Cputype    int32
	Cpusubtype int32
}

// Stackshot_cpu_times
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_cpu_times
type Stackshot_cpu_times struct {
	User_usec   uint64
	System_usec uint64
}

// Stackshot_cpu_times_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_cpu_times_v2
type Stackshot_cpu_times_v2 struct {
	User_usec     uint64
	System_usec   uint64
	Runnable_usec uint64
}

// Stackshot_duration
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_duration
type Stackshot_duration struct {
	Stackshot_duration       uint64
	Stackshot_duration_outer uint64
}

// Stackshot_duration_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_duration_v2
type Stackshot_duration_v2 struct {
	Stackshot_duration       uint64
	Stackshot_duration_outer uint64
	Stackshot_duration_prior uint64
}

// Stackshot_fault_stats
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_fault_stats
type Stackshot_fault_stats struct {
	Sfs_pages_faulted_in      uint32
	Sfs_time_spent_faulting   uint64
	Sfs_system_max_fault_time uint64
	Sfs_stopped_faulting      uint8
}

// Stackshot_latency_collection
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_latency_collection
type Stackshot_latency_collection struct {
	Latency_version                         uint64
	Setup_latency                           uint64
	Total_task_iteration_latency            uint64
	Total_terminated_task_iteration_latency uint64
}

// Stackshot_latency_collection_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_latency_collection_v2
type Stackshot_latency_collection_v2 struct {
	Latency_version                            uint64
	Setup_latency_mt                           uint64
	Total_task_iteration_latency_mt            uint64
	Total_terminated_task_iteration_latency_mt uint64
	Task_queue_building_latency_mt             uint64
	Terminated_task_queue_building_latency_mt  uint64
	Cpu_wait_latency_mt                        uint64
	Main_cpu_number                            int32
	Calling_cpu_number                         int32
	Buffer_size                                uint64
	Buffer_used                                uint64
	Buffer_overhead                            uint64
	Buffer_count                               uint64
}

// Stackshot_latency_cpu
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_latency_cpu
type Stackshot_latency_cpu struct {
	Cpu_number            int32
	Cluster_type          int32
	Init_latency_mt       uint64
	Workqueue_latency_mt  uint64
	Total_latency_mt      uint64
	Total_cycles          uint64
	Total_instrs          uint64
	Tasks_processed       uint64
	Threads_processed     uint64
	Faulting_time_mt      uint64
	Total_buf             uint64
	Intercluster_buf_used uint64
}

// Stackshot_latency_task
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_latency_task
type Stackshot_latency_task struct {
	Task_uniqueid                  uint64
	Setup_latency                  uint64
	Task_thread_count_loop_latency uint64
	Task_thread_data_loop_latency  uint64
	Cur_tsnap_latency              uint64
	Pmap_latency                   uint64
	Bsd_proc_ids_latency           uint64
	Misc_latency                   uint64
	Misc2_latency                  uint64
	End_latency                    uint64
}

// Stackshot_latency_thread
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_latency_thread
type Stackshot_latency_thread struct {
	Thread_id               uint64
	Cur_thsnap1_latency     uint64
	Dispatch_serial_latency uint64
	Dispatch_label_latency  uint64
	Cur_thsnap2_latency     uint64
	Thread_name_latency     uint64
	Sur_times_latency       uint64
	User_stack_latency      uint64
	Kernel_stack_latency    uint64
	Misc_latency            uint64
}

// Stackshot_suspension_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_suspension_info
type Stackshot_suspension_info struct {
	Tss_last_start uint64
	Tss_last_end   uint64
	Tss_count      uint64
	Tss_duration   uint64
}

// Stackshot_suspension_source
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_suspension_source
type Stackshot_suspension_source struct {
	Tss_time     uint64
	Tss_tid      uint64
	Tss_pid      int32
	Tss_procname [65]int8
}

// Stackshot_task_codesigning_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stackshot_task_codesigning_info
type Stackshot_task_codesigning_info struct {
	Csflags        uint64
	Cs_trust_level uint32
}

// Stat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/stat
type Stat struct {
	St_dev           int32
	St_mode          uint16
	St_nlink         uint16
	St_ino           uint64
	St_uid           uint32
	St_gid           uint32
	St_rdev          int32
	St_atimespec     Timespec
	St_mtimespec     Timespec
	St_ctimespec     Timespec
	St_birthtimespec Timespec
	St_size          int64
	St_blocks        int64
	St_blksize       int32
	St_flags         uint32
	St_gen           uint32
	St_lspare        int32
	St_qspare        [2]int64
}

// Sub_client_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sub_client_command
type Sub_client_command struct {
	Cmd     uint32
	Cmdsize uint32
	Client  [1]uint32
}

// Sub_framework_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sub_framework_command
type Sub_framework_command struct {
	Cmd      uint32
	Cmdsize  uint32
	Umbrella [1]uint32
}

// Sub_library_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sub_library_command
type Sub_library_command struct {
	Cmd         uint32
	Cmdsize     uint32
	Sub_library [1]uint32
}

// Sub_umbrella_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sub_umbrella_command
type Sub_umbrella_command struct {
	Cmd          uint32
	Cmdsize      uint32
	Sub_umbrella [1]uint32 // A data structure of type `lc_str`. Specifies the name of the umbrella framework of which this file is a member.

}

// Symseg_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/symseg_command
type Symseg_command struct {
	Cmd     uint32
	Cmdsize uint32
	Offset  uint32
	Size    uint32
}

// Symtab_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/symtab_command
type Symtab_command struct {
	Cmd     uint32
	Cmdsize uint32
	Symoff  uint32
	Nsyms   uint32
	Stroff  uint32
	Strsize uint32
}

// Sysctl_oid
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sysctl_oid
type Sysctl_oid struct {
	Oid_number  int32
	Oid_kind    int32
	Oid_arg1    unsafe.Pointer
	Oid_arg2    int32
	Oid_name    *byte
	Oid_handler unsafe.Pointer
	Oid_fmt     *byte
	Oid_descr   *byte
	Oid_version int32
	Oid_refcnt  int32
	Oid_link    unsafe.Pointer
	Oid_parent  *objc.ID
}

// Sysctl_oid_list
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sysctl_oid_list
type Sysctl_oid_list struct {
	Slh_first *Sysctl_oid
}

// Sysctl_req
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/sysctl_req
type Sysctl_req struct {
	P       unsafe.Pointer
	Lock    int32
	Oldptr  User_addr_t
	Oldlen  uintptr
	Oldidx  uintptr
	Oldfunc unsafe.Pointer
	Newptr  User_addr_t
	Newlen  uintptr
	Newidx  uintptr
	Newfunc unsafe.Pointer
}

// Task_access_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/task_access_subsystem
type Task_access_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [3]unsafe.Pointer
}

// Task_delta_snapshot_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/task_delta_snapshot_v2
type Task_delta_snapshot_v2 struct {
	Tds_unique_pid                        uint64
	Tds_ss_flags                          uint64
	Tds_user_time_in_terminated_threads   uint64
	Tds_system_time_in_terminated_threads uint64
	Tds_task_size                         uint64
	Tds_max_resident_size                 uint64
	Tds_suspend_count                     uint32
	Tds_faults                            uint32
	Tds_pageins                           uint32
	Tds_cow_faults                        uint32
	Tds_was_throttled                     uint32
	Tds_did_throttle                      uint32
	Tds_latency_qos                       uint32
}

// Task_snapshot
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/task_snapshot
type Task_snapshot struct {
	Snapshot_magic                    uint32
	Pid                               int32
	Uniqueid                          uint64
	User_time_in_terminated_threads   uint64
	System_time_in_terminated_threads uint64
	Shared_cache_identifier           [16]uint8
	Shared_cache_slide                uint64
	Nloadinfos                        uint32
	Suspend_count                     int32
	Task_size                         int32
	Faults                            int32
	Pageins                           int32
	Cow_faults                        int32
	Ss_flags                          uint32
	P_start_sec                       uint64
	P_start_usec                      uint64
	P_comm                            [17]int8
	Was_throttled                     uint32
	Did_throttle                      uint32
	Latency_qos                       uint32
	Disk_reads_count                  uint64
	Disk_reads_size                   uint64
	Disk_writes_count                 uint64
	Disk_writes_size                  uint64
	Io_priority_count                 [4]uint64
	Io_priority_size                  [4]uint64
	Paging_count                      uint64
	Paging_size                       uint64
	Non_paging_count                  uint64
	Non_paging_size                   uint64
	Data_count                        uint64
	Data_size                         uint64
	Metadata_count                    uint64
	Metadata_size                     uint64
	Donating_pid_count                uint32
}

// Task_snapshot_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/task_snapshot_v2
type Task_snapshot_v2 struct {
	Ts_unique_pid                        uint64
	Ts_ss_flags                          uint64
	Ts_user_time_in_terminated_threads   uint64
	Ts_system_time_in_terminated_threads uint64
	Ts_p_start_sec                       uint64
	Ts_task_size                         uint64
	Ts_max_resident_size                 uint64
	Ts_suspend_count                     uint32
	Ts_faults                            uint32
	Ts_pageins                           uint32
	Ts_cow_faults                        uint32
	Ts_was_throttled                     uint32
	Ts_did_throttle                      uint32
	Ts_latency_qos                       uint32
	Ts_pid                               int32
	Ts_p_comm                            [32]int8
}

// Tchars
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tchars
type Tchars struct {
	T_intrc  int8
	T_quitc  int8
	T_startc int8
	T_stopc  int8
	T_eofc   int8
	T_brkc   int8
}

// Tcp_conn_status
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tcp_conn_status
type Tcp_conn_status struct {
	bitfield0 uint8
}

// Probe_activated returns the Probe_activated bitfield.
func (s *Tcp_conn_status) Probe_activated() uint8 {
	return (s.bitfield0 >> 0) & ((1 << 1) - 1)
}

// SetProbe_activated updates the Probe_activated bitfield.
func (s *Tcp_conn_status) SetProbe_activated(v uint8) {
	const mask uint8 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Write_probe_failed returns the Write_probe_failed bitfield.
func (s *Tcp_conn_status) Write_probe_failed() uint8 {
	return (s.bitfield0 >> 1) & ((1 << 1) - 1)
}

// SetWrite_probe_failed updates the Write_probe_failed bitfield.
func (s *Tcp_conn_status) SetWrite_probe_failed(v uint8) {
	const mask uint8 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 1)) | ((v & mask) << 1)
}

// Read_probe_failed returns the Read_probe_failed bitfield.
func (s *Tcp_conn_status) Read_probe_failed() uint8 {
	return (s.bitfield0 >> 2) & ((1 << 1) - 1)
}

// SetRead_probe_failed updates the Read_probe_failed bitfield.
func (s *Tcp_conn_status) SetRead_probe_failed(v uint8) {
	const mask uint8 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 2)) | ((v & mask) << 2)
}

// Conn_probe_failed returns the Conn_probe_failed bitfield.
func (s *Tcp_conn_status) Conn_probe_failed() uint8 {
	return (s.bitfield0 >> 3) & ((1 << 1) - 1)
}

// SetConn_probe_failed updates the Conn_probe_failed bitfield.
func (s *Tcp_conn_status) SetConn_probe_failed(v uint8) {
	const mask uint8 = (1 << 1) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 3)) | ((v & mask) << 3)
}

// Tcp_connection_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tcp_connection_info
type Tcp_connection_info struct {
	Tcpi_state               U_int8_t
	Tcpi_snd_wscale          U_int8_t
	Tcpi_rcv_wscale          U_int8_t
	__pad1                   U_int8_t
	Tcpi_options             U_int32_t
	Tcpi_flags               U_int32_t
	Tcpi_rto                 U_int32_t
	Tcpi_maxseg              U_int32_t
	Tcpi_snd_ssthresh        U_int32_t
	Tcpi_snd_cwnd            U_int32_t
	Tcpi_snd_wnd             U_int32_t
	Tcpi_snd_sbbytes         U_int32_t
	Tcpi_rcv_wnd             U_int32_t
	Tcpi_rttcur              U_int32_t
	Tcpi_srtt                U_int32_t
	Tcpi_rttvar              U_int32_t
	bitfield16               uint32
	Tcpi_txpackets           U_int64_t
	Tcpi_txbytes             U_int64_t
	Tcpi_txretransmitbytes   U_int64_t
	Tcpi_rxpackets           U_int64_t
	Tcpi_rxbytes             U_int64_t
	Tcpi_rxoutoforderbytes   U_int64_t
	Tcpi_txretransmitpackets U_int64_t
}

// Tcpi_tfo_cookie_req returns the Tcpi_tfo_cookie_req bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_cookie_req() uint32 {
	return (s.bitfield16 >> 0) & ((1 << 1) - 1)
}

// SetTcpi_tfo_cookie_req updates the Tcpi_tfo_cookie_req bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_cookie_req(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 0)) | ((v & mask) << 0)
}

// Tcpi_tfo_cookie_rcv returns the Tcpi_tfo_cookie_rcv bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_cookie_rcv() uint32 {
	return (s.bitfield16 >> 1) & ((1 << 1) - 1)
}

// SetTcpi_tfo_cookie_rcv updates the Tcpi_tfo_cookie_rcv bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_cookie_rcv(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 1)) | ((v & mask) << 1)
}

// Tcpi_tfo_syn_loss returns the Tcpi_tfo_syn_loss bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_syn_loss() uint32 {
	return (s.bitfield16 >> 2) & ((1 << 1) - 1)
}

// SetTcpi_tfo_syn_loss updates the Tcpi_tfo_syn_loss bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_syn_loss(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 2)) | ((v & mask) << 2)
}

// Tcpi_tfo_syn_data_sent returns the Tcpi_tfo_syn_data_sent bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_syn_data_sent() uint32 {
	return (s.bitfield16 >> 3) & ((1 << 1) - 1)
}

// SetTcpi_tfo_syn_data_sent updates the Tcpi_tfo_syn_data_sent bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_syn_data_sent(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 3)) | ((v & mask) << 3)
}

// Tcpi_tfo_syn_data_acked returns the Tcpi_tfo_syn_data_acked bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_syn_data_acked() uint32 {
	return (s.bitfield16 >> 4) & ((1 << 1) - 1)
}

// SetTcpi_tfo_syn_data_acked updates the Tcpi_tfo_syn_data_acked bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_syn_data_acked(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 4)) | ((v & mask) << 4)
}

// Tcpi_tfo_syn_data_rcv returns the Tcpi_tfo_syn_data_rcv bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_syn_data_rcv() uint32 {
	return (s.bitfield16 >> 5) & ((1 << 1) - 1)
}

// SetTcpi_tfo_syn_data_rcv updates the Tcpi_tfo_syn_data_rcv bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_syn_data_rcv(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 5)) | ((v & mask) << 5)
}

// Tcpi_tfo_cookie_req_rcv returns the Tcpi_tfo_cookie_req_rcv bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_cookie_req_rcv() uint32 {
	return (s.bitfield16 >> 6) & ((1 << 1) - 1)
}

// SetTcpi_tfo_cookie_req_rcv updates the Tcpi_tfo_cookie_req_rcv bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_cookie_req_rcv(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 6)) | ((v & mask) << 6)
}

// Tcpi_tfo_cookie_sent returns the Tcpi_tfo_cookie_sent bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_cookie_sent() uint32 {
	return (s.bitfield16 >> 7) & ((1 << 1) - 1)
}

// SetTcpi_tfo_cookie_sent updates the Tcpi_tfo_cookie_sent bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_cookie_sent(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 7)) | ((v & mask) << 7)
}

// Tcpi_tfo_cookie_invalid returns the Tcpi_tfo_cookie_invalid bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_cookie_invalid() uint32 {
	return (s.bitfield16 >> 8) & ((1 << 1) - 1)
}

// SetTcpi_tfo_cookie_invalid updates the Tcpi_tfo_cookie_invalid bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_cookie_invalid(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 8)) | ((v & mask) << 8)
}

// Tcpi_tfo_cookie_wrong returns the Tcpi_tfo_cookie_wrong bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_cookie_wrong() uint32 {
	return (s.bitfield16 >> 9) & ((1 << 1) - 1)
}

// SetTcpi_tfo_cookie_wrong updates the Tcpi_tfo_cookie_wrong bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_cookie_wrong(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 9)) | ((v & mask) << 9)
}

// Tcpi_tfo_no_cookie_rcv returns the Tcpi_tfo_no_cookie_rcv bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_no_cookie_rcv() uint32 {
	return (s.bitfield16 >> 10) & ((1 << 1) - 1)
}

// SetTcpi_tfo_no_cookie_rcv updates the Tcpi_tfo_no_cookie_rcv bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_no_cookie_rcv(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 10)) | ((v & mask) << 10)
}

// Tcpi_tfo_heuristics_disable returns the Tcpi_tfo_heuristics_disable bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_heuristics_disable() uint32 {
	return (s.bitfield16 >> 11) & ((1 << 1) - 1)
}

// SetTcpi_tfo_heuristics_disable updates the Tcpi_tfo_heuristics_disable bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_heuristics_disable(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 11)) | ((v & mask) << 11)
}

// Tcpi_tfo_send_blackhole returns the Tcpi_tfo_send_blackhole bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_send_blackhole() uint32 {
	return (s.bitfield16 >> 12) & ((1 << 1) - 1)
}

// SetTcpi_tfo_send_blackhole updates the Tcpi_tfo_send_blackhole bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_send_blackhole(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 12)) | ((v & mask) << 12)
}

// Tcpi_tfo_recv_blackhole returns the Tcpi_tfo_recv_blackhole bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_recv_blackhole() uint32 {
	return (s.bitfield16 >> 13) & ((1 << 1) - 1)
}

// SetTcpi_tfo_recv_blackhole updates the Tcpi_tfo_recv_blackhole bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_recv_blackhole(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 13)) | ((v & mask) << 13)
}

// Tcpi_tfo_onebyte_proxy returns the Tcpi_tfo_onebyte_proxy bitfield.
func (s *Tcp_connection_info) Tcpi_tfo_onebyte_proxy() uint32 {
	return (s.bitfield16 >> 14) & ((1 << 1) - 1)
}

// SetTcpi_tfo_onebyte_proxy updates the Tcpi_tfo_onebyte_proxy bitfield.
func (s *Tcp_connection_info) SetTcpi_tfo_onebyte_proxy(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 14)) | ((v & mask) << 14)
}

// __pad2 returns the __pad2 bitfield.
func (s *Tcp_connection_info) __pad2() uint32 {
	return (s.bitfield16 >> 15) & ((1 << 17) - 1)
}

// Set__pad2 updates the __pad2 bitfield.
func (s *Tcp_connection_info) Set__pad2(v uint32) {
	const mask uint32 = (1 << 17) - 1
	s.bitfield16 = (s.bitfield16 &^ (mask << 15)) | ((v & mask) << 15)
}

// Tcp_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tcp_info
type Tcp_info struct {
	Tcpi_state                      U_int8_t
	Tcpi_options                    U_int8_t
	Tcpi_snd_wscale                 U_int8_t
	Tcpi_rcv_wscale                 U_int8_t
	Tcpi_flags                      U_int32_t
	Tcpi_rto                        U_int32_t
	Tcpi_snd_mss                    U_int32_t
	Tcpi_rcv_mss                    U_int32_t
	Tcpi_rttcur                     U_int32_t
	Tcpi_srtt                       U_int32_t
	Tcpi_rttvar                     U_int32_t
	Tcpi_rttbest                    U_int32_t
	Tcpi_snd_ssthresh               U_int32_t
	Tcpi_snd_cwnd                   U_int32_t
	Tcpi_rcv_space                  U_int32_t
	Tcpi_snd_wnd                    U_int32_t
	Tcpi_snd_nxt                    U_int32_t
	Tcpi_rcv_nxt                    U_int32_t
	Tcpi_last_outif                 int32
	Tcpi_snd_sbbytes                U_int32_t
	Tcpi_txpackets                  U_int64_t
	Tcpi_txbytes                    U_int64_t
	Tcpi_txretransmitbytes          U_int64_t
	Tcpi_txunacked                  U_int64_t
	Tcpi_rxpackets                  U_int64_t
	Tcpi_rxbytes                    U_int64_t
	Tcpi_rxduplicatebytes           U_int64_t
	Tcpi_rxoutoforderbytes          U_int64_t
	Tcpi_snd_bw                     U_int64_t
	Tcpi_synrexmits                 U_int8_t
	Tcpi_unused1                    U_int8_t
	Tcpi_unused2                    U_int16_t
	Tcpi_cell_rxpackets             U_int64_t
	Tcpi_cell_rxbytes               U_int64_t
	Tcpi_cell_txpackets             U_int64_t
	Tcpi_cell_txbytes               U_int64_t
	Tcpi_wifi_rxpackets             U_int64_t
	Tcpi_wifi_rxbytes               U_int64_t
	Tcpi_wifi_txpackets             U_int64_t
	Tcpi_wifi_txbytes               U_int64_t
	Tcpi_wired_rxpackets            U_int64_t
	Tcpi_wired_rxbytes              U_int64_t
	Tcpi_wired_txpackets            U_int64_t
	Tcpi_wired_txbytes              U_int64_t
	Tcpi_connstatus                 Tcp_conn_status
	bitfield45                      uint32
	Tcpi_ecn_recv_ce                U_int32_t
	Tcpi_ecn_recv_cwr               U_int32_t
	Tcpi_rcvoopack                  U_int32_t
	Tcpi_pawsdrop                   U_int32_t
	Tcpi_sack_recovery_episode      U_int32_t
	Tcpi_reordered_pkts             U_int32_t
	Tcpi_dsack_sent                 U_int32_t
	Tcpi_dsack_recvd                U_int32_t
	Tcpi_flowhash                   U_int32_t
	Tcpi_txretransmitpackets        U_int64_t
	Tcpi_rcv_srtt                   uint32
	Tcpi_client_accecn_state        uint32
	Tcpi_server_accecn_state        uint32
	Tcpi_ecn_capable_packets_sent   uint64
	Tcpi_ecn_capable_packets_acked  uint64
	Tcpi_ecn_capable_packets_marked uint64
	Tcpi_ecn_capable_packets_lost   uint64
	Tcpi_received_ce_packets        uint64
	Tcpi_received_ect0_bytes        uint64
	Tcpi_received_ect1_bytes        uint64
	Tcpi_received_ce_bytes          uint64
	Tcpi_delivered_ect0_bytes       uint64
	Tcpi_delivered_ect1_bytes       uint64
	Tcpi_delivered_ce_bytes         uint64
	Tcpi_flow_control_total_time    uint64
	Tcpi_rcvwnd_limited_total_time  uint64
	Tcpi_pacing_rate                uint64
	Tcpi_max_pacing_rate            uint64
}

// Tcpi_tfo_cookie_req returns the Tcpi_tfo_cookie_req bitfield.
func (s *Tcp_info) Tcpi_tfo_cookie_req() uint32 {
	return (s.bitfield45 >> 0) & ((1 << 1) - 1)
}

// SetTcpi_tfo_cookie_req updates the Tcpi_tfo_cookie_req bitfield.
func (s *Tcp_info) SetTcpi_tfo_cookie_req(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 0)) | ((v & mask) << 0)
}

// Tcpi_tfo_cookie_rcv returns the Tcpi_tfo_cookie_rcv bitfield.
func (s *Tcp_info) Tcpi_tfo_cookie_rcv() uint32 {
	return (s.bitfield45 >> 1) & ((1 << 1) - 1)
}

// SetTcpi_tfo_cookie_rcv updates the Tcpi_tfo_cookie_rcv bitfield.
func (s *Tcp_info) SetTcpi_tfo_cookie_rcv(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 1)) | ((v & mask) << 1)
}

// Tcpi_tfo_syn_loss returns the Tcpi_tfo_syn_loss bitfield.
func (s *Tcp_info) Tcpi_tfo_syn_loss() uint32 {
	return (s.bitfield45 >> 2) & ((1 << 1) - 1)
}

// SetTcpi_tfo_syn_loss updates the Tcpi_tfo_syn_loss bitfield.
func (s *Tcp_info) SetTcpi_tfo_syn_loss(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 2)) | ((v & mask) << 2)
}

// Tcpi_tfo_syn_data_sent returns the Tcpi_tfo_syn_data_sent bitfield.
func (s *Tcp_info) Tcpi_tfo_syn_data_sent() uint32 {
	return (s.bitfield45 >> 3) & ((1 << 1) - 1)
}

// SetTcpi_tfo_syn_data_sent updates the Tcpi_tfo_syn_data_sent bitfield.
func (s *Tcp_info) SetTcpi_tfo_syn_data_sent(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 3)) | ((v & mask) << 3)
}

// Tcpi_tfo_syn_data_acked returns the Tcpi_tfo_syn_data_acked bitfield.
func (s *Tcp_info) Tcpi_tfo_syn_data_acked() uint32 {
	return (s.bitfield45 >> 4) & ((1 << 1) - 1)
}

// SetTcpi_tfo_syn_data_acked updates the Tcpi_tfo_syn_data_acked bitfield.
func (s *Tcp_info) SetTcpi_tfo_syn_data_acked(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 4)) | ((v & mask) << 4)
}

// Tcpi_tfo_syn_data_rcv returns the Tcpi_tfo_syn_data_rcv bitfield.
func (s *Tcp_info) Tcpi_tfo_syn_data_rcv() uint32 {
	return (s.bitfield45 >> 5) & ((1 << 1) - 1)
}

// SetTcpi_tfo_syn_data_rcv updates the Tcpi_tfo_syn_data_rcv bitfield.
func (s *Tcp_info) SetTcpi_tfo_syn_data_rcv(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 5)) | ((v & mask) << 5)
}

// Tcpi_tfo_cookie_req_rcv returns the Tcpi_tfo_cookie_req_rcv bitfield.
func (s *Tcp_info) Tcpi_tfo_cookie_req_rcv() uint32 {
	return (s.bitfield45 >> 6) & ((1 << 1) - 1)
}

// SetTcpi_tfo_cookie_req_rcv updates the Tcpi_tfo_cookie_req_rcv bitfield.
func (s *Tcp_info) SetTcpi_tfo_cookie_req_rcv(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 6)) | ((v & mask) << 6)
}

// Tcpi_tfo_cookie_sent returns the Tcpi_tfo_cookie_sent bitfield.
func (s *Tcp_info) Tcpi_tfo_cookie_sent() uint32 {
	return (s.bitfield45 >> 7) & ((1 << 1) - 1)
}

// SetTcpi_tfo_cookie_sent updates the Tcpi_tfo_cookie_sent bitfield.
func (s *Tcp_info) SetTcpi_tfo_cookie_sent(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 7)) | ((v & mask) << 7)
}

// Tcpi_tfo_cookie_invalid returns the Tcpi_tfo_cookie_invalid bitfield.
func (s *Tcp_info) Tcpi_tfo_cookie_invalid() uint32 {
	return (s.bitfield45 >> 8) & ((1 << 1) - 1)
}

// SetTcpi_tfo_cookie_invalid updates the Tcpi_tfo_cookie_invalid bitfield.
func (s *Tcp_info) SetTcpi_tfo_cookie_invalid(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 8)) | ((v & mask) << 8)
}

// Tcpi_tfo_cookie_wrong returns the Tcpi_tfo_cookie_wrong bitfield.
func (s *Tcp_info) Tcpi_tfo_cookie_wrong() uint32 {
	return (s.bitfield45 >> 9) & ((1 << 1) - 1)
}

// SetTcpi_tfo_cookie_wrong updates the Tcpi_tfo_cookie_wrong bitfield.
func (s *Tcp_info) SetTcpi_tfo_cookie_wrong(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 9)) | ((v & mask) << 9)
}

// Tcpi_tfo_no_cookie_rcv returns the Tcpi_tfo_no_cookie_rcv bitfield.
func (s *Tcp_info) Tcpi_tfo_no_cookie_rcv() uint32 {
	return (s.bitfield45 >> 10) & ((1 << 1) - 1)
}

// SetTcpi_tfo_no_cookie_rcv updates the Tcpi_tfo_no_cookie_rcv bitfield.
func (s *Tcp_info) SetTcpi_tfo_no_cookie_rcv(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 10)) | ((v & mask) << 10)
}

// Tcpi_tfo_heuristics_disable returns the Tcpi_tfo_heuristics_disable bitfield.
func (s *Tcp_info) Tcpi_tfo_heuristics_disable() uint32 {
	return (s.bitfield45 >> 11) & ((1 << 1) - 1)
}

// SetTcpi_tfo_heuristics_disable updates the Tcpi_tfo_heuristics_disable bitfield.
func (s *Tcp_info) SetTcpi_tfo_heuristics_disable(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 11)) | ((v & mask) << 11)
}

// Tcpi_tfo_send_blackhole returns the Tcpi_tfo_send_blackhole bitfield.
func (s *Tcp_info) Tcpi_tfo_send_blackhole() uint32 {
	return (s.bitfield45 >> 12) & ((1 << 1) - 1)
}

// SetTcpi_tfo_send_blackhole updates the Tcpi_tfo_send_blackhole bitfield.
func (s *Tcp_info) SetTcpi_tfo_send_blackhole(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 12)) | ((v & mask) << 12)
}

// Tcpi_tfo_recv_blackhole returns the Tcpi_tfo_recv_blackhole bitfield.
func (s *Tcp_info) Tcpi_tfo_recv_blackhole() uint32 {
	return (s.bitfield45 >> 13) & ((1 << 1) - 1)
}

// SetTcpi_tfo_recv_blackhole updates the Tcpi_tfo_recv_blackhole bitfield.
func (s *Tcp_info) SetTcpi_tfo_recv_blackhole(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 13)) | ((v & mask) << 13)
}

// Tcpi_tfo_onebyte_proxy returns the Tcpi_tfo_onebyte_proxy bitfield.
func (s *Tcp_info) Tcpi_tfo_onebyte_proxy() uint32 {
	return (s.bitfield45 >> 14) & ((1 << 1) - 1)
}

// SetTcpi_tfo_onebyte_proxy updates the Tcpi_tfo_onebyte_proxy bitfield.
func (s *Tcp_info) SetTcpi_tfo_onebyte_proxy(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 14)) | ((v & mask) << 14)
}

// Tcpi_ecn_client_setup returns the Tcpi_ecn_client_setup bitfield.
func (s *Tcp_info) Tcpi_ecn_client_setup() uint32 {
	return (s.bitfield45 >> 15) & ((1 << 1) - 1)
}

// SetTcpi_ecn_client_setup updates the Tcpi_ecn_client_setup bitfield.
func (s *Tcp_info) SetTcpi_ecn_client_setup(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 15)) | ((v & mask) << 15)
}

// Tcpi_ecn_server_setup returns the Tcpi_ecn_server_setup bitfield.
func (s *Tcp_info) Tcpi_ecn_server_setup() uint32 {
	return (s.bitfield45 >> 16) & ((1 << 1) - 1)
}

// SetTcpi_ecn_server_setup updates the Tcpi_ecn_server_setup bitfield.
func (s *Tcp_info) SetTcpi_ecn_server_setup(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 16)) | ((v & mask) << 16)
}

// Tcpi_ecn_success returns the Tcpi_ecn_success bitfield.
func (s *Tcp_info) Tcpi_ecn_success() uint32 {
	return (s.bitfield45 >> 17) & ((1 << 1) - 1)
}

// SetTcpi_ecn_success updates the Tcpi_ecn_success bitfield.
func (s *Tcp_info) SetTcpi_ecn_success(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 17)) | ((v & mask) << 17)
}

// Tcpi_ecn_lost_syn returns the Tcpi_ecn_lost_syn bitfield.
func (s *Tcp_info) Tcpi_ecn_lost_syn() uint32 {
	return (s.bitfield45 >> 18) & ((1 << 1) - 1)
}

// SetTcpi_ecn_lost_syn updates the Tcpi_ecn_lost_syn bitfield.
func (s *Tcp_info) SetTcpi_ecn_lost_syn(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 18)) | ((v & mask) << 18)
}

// Tcpi_ecn_lost_synack returns the Tcpi_ecn_lost_synack bitfield.
func (s *Tcp_info) Tcpi_ecn_lost_synack() uint32 {
	return (s.bitfield45 >> 19) & ((1 << 1) - 1)
}

// SetTcpi_ecn_lost_synack updates the Tcpi_ecn_lost_synack bitfield.
func (s *Tcp_info) SetTcpi_ecn_lost_synack(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 19)) | ((v & mask) << 19)
}

// Tcpi_local_peer returns the Tcpi_local_peer bitfield.
func (s *Tcp_info) Tcpi_local_peer() uint32 {
	return (s.bitfield45 >> 20) & ((1 << 1) - 1)
}

// SetTcpi_local_peer updates the Tcpi_local_peer bitfield.
func (s *Tcp_info) SetTcpi_local_peer(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 20)) | ((v & mask) << 20)
}

// Tcpi_if_cell returns the Tcpi_if_cell bitfield.
func (s *Tcp_info) Tcpi_if_cell() uint32 {
	return (s.bitfield45 >> 21) & ((1 << 1) - 1)
}

// SetTcpi_if_cell updates the Tcpi_if_cell bitfield.
func (s *Tcp_info) SetTcpi_if_cell(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 21)) | ((v & mask) << 21)
}

// Tcpi_if_wifi returns the Tcpi_if_wifi bitfield.
func (s *Tcp_info) Tcpi_if_wifi() uint32 {
	return (s.bitfield45 >> 22) & ((1 << 1) - 1)
}

// SetTcpi_if_wifi updates the Tcpi_if_wifi bitfield.
func (s *Tcp_info) SetTcpi_if_wifi(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 22)) | ((v & mask) << 22)
}

// Tcpi_if_wired returns the Tcpi_if_wired bitfield.
func (s *Tcp_info) Tcpi_if_wired() uint32 {
	return (s.bitfield45 >> 23) & ((1 << 1) - 1)
}

// SetTcpi_if_wired updates the Tcpi_if_wired bitfield.
func (s *Tcp_info) SetTcpi_if_wired(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 23)) | ((v & mask) << 23)
}

// Tcpi_if_wifi_infra returns the Tcpi_if_wifi_infra bitfield.
func (s *Tcp_info) Tcpi_if_wifi_infra() uint32 {
	return (s.bitfield45 >> 24) & ((1 << 1) - 1)
}

// SetTcpi_if_wifi_infra updates the Tcpi_if_wifi_infra bitfield.
func (s *Tcp_info) SetTcpi_if_wifi_infra(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 24)) | ((v & mask) << 24)
}

// Tcpi_if_wifi_awdl returns the Tcpi_if_wifi_awdl bitfield.
func (s *Tcp_info) Tcpi_if_wifi_awdl() uint32 {
	return (s.bitfield45 >> 25) & ((1 << 1) - 1)
}

// SetTcpi_if_wifi_awdl updates the Tcpi_if_wifi_awdl bitfield.
func (s *Tcp_info) SetTcpi_if_wifi_awdl(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 25)) | ((v & mask) << 25)
}

// Tcpi_snd_background returns the Tcpi_snd_background bitfield.
func (s *Tcp_info) Tcpi_snd_background() uint32 {
	return (s.bitfield45 >> 26) & ((1 << 1) - 1)
}

// SetTcpi_snd_background updates the Tcpi_snd_background bitfield.
func (s *Tcp_info) SetTcpi_snd_background(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 26)) | ((v & mask) << 26)
}

// Tcpi_rcv_background returns the Tcpi_rcv_background bitfield.
func (s *Tcp_info) Tcpi_rcv_background() uint32 {
	return (s.bitfield45 >> 27) & ((1 << 1) - 1)
}

// SetTcpi_rcv_background updates the Tcpi_rcv_background bitfield.
func (s *Tcp_info) SetTcpi_rcv_background(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 27)) | ((v & mask) << 27)
}

// Tcpi_l4s_enabled returns the Tcpi_l4s_enabled bitfield.
func (s *Tcp_info) Tcpi_l4s_enabled() uint32 {
	return (s.bitfield45 >> 28) & ((1 << 1) - 1)
}

// SetTcpi_l4s_enabled updates the Tcpi_l4s_enabled bitfield.
func (s *Tcp_info) SetTcpi_l4s_enabled(v uint32) {
	const mask uint32 = (1 << 1) - 1
	s.bitfield45 = (s.bitfield45 &^ (mask << 28)) | ((v & mask) << 28)
}

// Tcp_measure_bw_burst
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tcp_measure_bw_burst
type Tcp_measure_bw_burst struct {
	Min_burst_size U_int32_t
	Max_burst_size U_int32_t
}

// Tcp_notify_ack_complete
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tcp_notify_ack_complete
type Tcp_notify_ack_complete struct {
	Notify_pending        U_int32_t
	Notify_complete_count U_int32_t
	Notify_complete_id    [10]Tcp_notify_ack_id_t
}

// Tcpcb
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tcpcb
type Tcpcb struct {
	T_segq            Tsegqe_head
	T_dupacks         int32
	Unused            U_int32_t
	T_timer           [4]int32
	T_inpcb           U_int32_t
	T_state           int32
	T_flags           U_int
	T_force           int32
	Snd_una           Tcp_seq
	Snd_max           Tcp_seq
	Snd_nxt           Tcp_seq
	Snd_up            Tcp_seq
	Snd_wl1           Tcp_seq
	Snd_wl2           Tcp_seq
	Iss               Tcp_seq
	Irs               Tcp_seq
	Rcv_nxt           Tcp_seq
	Rcv_adv           Tcp_seq
	Rcv_wnd           U_int32_t
	Rcv_up            Tcp_seq
	Snd_wnd           U_int32_t
	Snd_cwnd          U_int32_t
	Snd_ssthresh      U_int32_t
	T_maxopd          U_int
	T_rcvtime         U_int32_t
	T_starttime       U_int32_t
	T_rtttime         int32
	T_rtseq           Tcp_seq
	T_rxtcur          int32
	T_maxseg          U_int
	T_srtt            int32
	T_rttvar          int32
	T_rxtshift        int32
	T_rttmin          U_int
	T_rttupdated      U_int32_t
	Max_sndwnd        U_int32_t
	T_softerror       int32
	T_oobflags        int8
	T_iobc            int8
	Snd_scale         U_char
	Rcv_scale         U_char
	Request_r_scale   U_char
	Requested_s_scale U_char
	Ts_recent         U_int32_t
	Ts_recent_age     U_int32_t
	Last_ack_sent     Tcp_seq
	Cc_send           Tcp_cc
	Cc_recv           Tcp_cc
	Snd_recover       Tcp_seq
	Snd_cwnd_prev     U_int32_t
	Snd_ssthresh_prev U_int32_t
	T_badrxtwin       U_int32_t
}

// Tcphdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tcphdr
type Tcphdr struct {
	Th_sport  uint16
	Th_dport  uint16
	Th_seq    Tcp_seq
	Th_ack    Tcp_seq
	bitfield4 uint8
	Th_flags  uint8
	Th_win    uint16
	Th_sum    uint16
	Th_urp    uint16
}

// Th_x2 returns the Th_x2 bitfield.
func (s *Tcphdr) Th_x2() uint8 {
	return (s.bitfield4 >> 0) & ((1 << 4) - 1)
}

// SetTh_x2 updates the Th_x2 bitfield.
func (s *Tcphdr) SetTh_x2(v uint8) {
	const mask uint8 = (1 << 4) - 1
	s.bitfield4 = (s.bitfield4 &^ (mask << 0)) | ((v & mask) << 0)
}

// Th_off returns the Th_off bitfield.
func (s *Tcphdr) Th_off() uint8 {
	return (s.bitfield4 >> 4) & ((1 << 4) - 1)
}

// SetTh_off updates the Th_off bitfield.
func (s *Tcphdr) SetTh_off(v uint8) {
	const mask uint8 = (1 << 4) - 1
	s.bitfield4 = (s.bitfield4 &^ (mask << 4)) | ((v & mask) << 4)
}

// Tcpiphdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tcpiphdr
type Tcpiphdr struct {
	Ti_i Ipovly
	Ti_t Tcphdr
}

// Tcpstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tcpstat
type Tcpstat struct {
	Tcps_connattempt                              U_int32_t
	Tcps_accepts                                  U_int32_t
	Tcps_connects                                 U_int32_t
	Tcps_drops                                    U_int32_t
	Tcps_conndrops                                U_int32_t
	Tcps_closed                                   U_int32_t
	Tcps_segstimed                                U_int32_t
	Tcps_rttupdated                               U_int32_t
	Tcps_delack                                   U_int32_t
	Tcps_timeoutdrop                              U_int32_t
	Tcps_rexmttimeo                               U_int32_t
	Tcps_persisttimeo                             U_int32_t
	Tcps_keeptimeo                                U_int32_t
	Tcps_keepprobe                                U_int32_t
	Tcps_keepdrops                                U_int32_t
	Tcps_sndtotal                                 U_int32_t
	Tcps_sndpack                                  U_int32_t
	Tcps_sndbyte                                  U_int32_t
	Tcps_sndrexmitpack                            U_int32_t
	Tcps_sndrexmitbyte                            U_int32_t
	Tcps_sndacks                                  U_int32_t
	Tcps_sndprobe                                 U_int32_t
	Tcps_sndurg                                   U_int32_t
	Tcps_sndwinup                                 U_int32_t
	Tcps_sndctrl                                  U_int32_t
	Tcps_rcvtotal                                 U_int32_t
	Tcps_rcvpack                                  U_int32_t
	Tcps_rcvbyte                                  U_int32_t
	Tcps_rcvbadsum                                U_int32_t
	Tcps_rcvbadoff                                U_int32_t
	Tcps_rcvmemdrop                               U_int32_t
	Tcps_rcvshort                                 U_int32_t
	Tcps_rcvduppack                               U_int32_t
	Tcps_rcvdupbyte                               U_int32_t
	Tcps_rcvpartduppack                           U_int32_t
	Tcps_rcvpartdupbyte                           U_int32_t
	Tcps_rcvoopack                                U_int32_t
	Tcps_rcvoobyte                                U_int32_t
	Tcps_rcvpackafterwin                          U_int32_t
	Tcps_rcvbyteafterwin                          U_int32_t
	Tcps_rcvafterclose                            U_int32_t
	Tcps_rcvwinprobe                              U_int32_t
	Tcps_rcvdupack                                U_int32_t
	Tcps_rcvacktoomuch                            U_int32_t
	Tcps_rcvackpack                               U_int32_t
	Tcps_rcvackbyte                               U_int32_t
	Tcps_rcvwinupd                                U_int32_t
	Tcps_pawsdrop                                 U_int32_t
	Tcps_predack                                  U_int32_t
	Tcps_preddat                                  U_int32_t
	Tcps_cachedrtt                                U_int32_t
	Tcps_cachedrttvar                             U_int32_t
	Tcps_cachedssthresh                           U_int32_t
	Tcps_usedrtt                                  U_int32_t
	Tcps_usedrttvar                               U_int32_t
	Tcps_usedssthresh                             U_int32_t
	Tcps_persistdrop                              U_int32_t
	Tcps_badsyn                                   U_int32_t
	Tcps_mturesent                                U_int32_t
	Tcps_listendrop                               U_int32_t
	Tcps_synchallenge                             U_int32_t
	Tcps_rstchallenge                             U_int32_t
	Tcps_minmssdrops                              U_int32_t
	Tcps_sndrexmitbad                             U_int32_t
	Tcps_badrst                                   U_int32_t
	Tcps_sc_dropped                               U_int32_t
	Tcps_sc_completed                             U_int32_t
	Tcps_sc_aborted                               U_int32_t
	Tcps_sc_sendcookie                            U_int32_t
	Tcps_sc_recvcookie                            U_int32_t
	Tcps_sack_recovery_episode                    U_int32_t
	Tcps_sack_rexmits                             U_int32_t
	Tcps_sack_rexmit_bytes                        U_int32_t
	Tcps_sack_rcv_blocks                          U_int32_t
	Tcps_sack_send_blocks                         U_int32_t
	Tcps_sack_sboverflow                          U_int32_t
	Tcps_rack_recovery_episode                    U_int32_t
	Tcps_rack_reordering_timeout_recovery_episode U_int32_t
	Tcps_rack_rexmits                             U_int32_t
	Tcps_bg_rcvtotal                              U_int32_t
	Tcps_rxtfindrop                               U_int32_t
	Tcps_fcholdpacket                             U_int32_t
	Tcps_limited_txt                              U_int32_t
	Tcps_early_rexmt                              U_int32_t
	Tcps_sack_ackadv                              U_int32_t
	Tcps_rcv_swcsum                               U_int32_t
	Tcps_rcv_swcsum_bytes                         U_int32_t
	Tcps_rcv6_swcsum                              U_int32_t
	Tcps_rcv6_swcsum_bytes                        U_int32_t
	Tcps_snd_swcsum                               U_int32_t
	Tcps_snd_swcsum_bytes                         U_int32_t
	Tcps_snd6_swcsum                              U_int32_t
	Tcps_snd6_swcsum_bytes                        U_int32_t
	Tcps_invalid_mpcap                            U_int32_t
	Tcps_invalid_joins                            U_int32_t
	Tcps_mpcap_fallback                           U_int32_t
	Tcps_join_fallback                            U_int32_t
	Tcps_estab_fallback                           U_int32_t
	Tcps_invalid_opt                              U_int32_t
	Tcps_mp_reducedwin                            U_int32_t
	Tcps_mp_badcsum                               U_int32_t
	Tcps_mp_oodata                                U_int32_t
	Tcps_mp_switches                              U_int32_t
	Tcps_mp_rcvtotal                              U_int32_t
	Tcps_mp_rcvbytes                              U_int32_t
	Tcps_mp_sndpacks                              U_int32_t
	Tcps_mp_sndbytes                              U_int32_t
	Tcps_join_rxmts                               U_int32_t
	Tcps_tailloss_rto                             U_int32_t
	Tcps_reordered_pkts                           U_int32_t
	Tcps_recovered_pkts                           U_int32_t
	Tcps_pto                                      U_int32_t
	Tcps_rto_after_pto                            U_int32_t
	Tcps_tlp_recovery                             U_int32_t
	Tcps_tlp_recoverlastpkt                       U_int32_t
	Tcps_ecn_client_success                       U_int32_t
	Tcps_ecn_recv_ece                             U_int32_t
	Tcps_ecn_sent_ece                             U_int32_t
	Tcps_detect_reordering                        U_int32_t
	Tcps_delay_recovery                           U_int32_t
	Tcps_avoid_rxmt                               U_int32_t
	Tcps_pto_in_recovery                          U_int32_t
	Tcps_pmtudbh_reverted                         U_int32_t
	Tcps_dsack_ackloss                            U_int32_t
	Tcps_dsack_badrexmt                           U_int32_t
	Tcps_dsack_sent                               U_int32_t
	Tcps_dsack_recvd                              U_int32_t
	Tcps_dsack_recvd_old                          U_int32_t
	Tcps_mp_sel_rtt                               U_int32_t
	Tcps_mp_sel_rto                               U_int32_t
	Tcps_mp_num_probes                            U_int32_t
	Tcps_mp_verdowngrade                          U_int32_t
	Tcps_drop_after_sleep                         U_int32_t
	Tcps_probe_if                                 U_int32_t
	Tcps_probe_if_conflict                        U_int32_t
	Tcps_ecn_client_setup                         U_int32_t
	Tcps_ecn_server_setup                         U_int32_t
	Tcps_ecn_server_success                       U_int32_t
	Tcps_ecn_ace_syn_not_ect                      U_int32_t
	Tcps_ecn_ace_syn_ect1                         U_int32_t
	Tcps_ecn_ace_syn_ect0                         U_int32_t
	Tcps_ecn_ace_syn_ce                           U_int32_t
	Tcps_ecn_lost_synack                          U_int32_t
	Tcps_ecn_lost_syn                             U_int32_t
	Tcps_ecn_not_supported                        U_int32_t
	Tcps_ecn_recv_ce                              U_int32_t
	Tcps_ecn_ace_recv_ce                          U_int32_t
	Tcps_ecn_conn_recv_ce                         U_int32_t
	Tcps_ecn_conn_recv_ece                        U_int32_t
	Tcps_ecn_conn_plnoce                          U_int32_t
	Tcps_ecn_conn_pl_ce                           U_int32_t
	Tcps_ecn_conn_nopl_ce                         U_int32_t
	Tcps_ecn_fallback_synloss                     U_int32_t
	Tcps_ecn_fallback_reorder                     U_int32_t
	Tcps_ecn_fallback_ce                          U_int32_t
	Tcps_tfo_syn_data_rcv                         U_int32_t
	Tcps_tfo_cookie_req_rcv                       U_int32_t
	Tcps_tfo_cookie_sent                          U_int32_t
	Tcps_tfo_cookie_invalid                       U_int32_t
	Tcps_tfo_cookie_req                           U_int32_t
	Tcps_tfo_cookie_rcv                           U_int32_t
	Tcps_tfo_syn_data_sent                        U_int32_t
	Tcps_tfo_syn_data_acked                       U_int32_t
	Tcps_tfo_syn_loss                             U_int32_t
	Tcps_tfo_blackhole                            U_int32_t
	Tcps_tfo_cookie_wrong                         U_int32_t
	Tcps_tfo_no_cookie_rcv                        U_int32_t
	Tcps_tfo_heuristics_disable                   U_int32_t
	Tcps_tfo_sndblackhole                         U_int32_t
	Tcps_mss_to_default                           U_int32_t
	Tcps_mss_to_medium                            U_int32_t
	Tcps_mss_to_low                               U_int32_t
	Tcps_ecn_fallback_droprst                     U_int32_t
	Tcps_ecn_fallback_droprxmt                    U_int32_t
	Tcps_ecn_fallback_synrst                      U_int32_t
	Tcps_mptcp_rcvmemdrop                         U_int32_t
	Tcps_mptcp_rcvduppack                         U_int32_t
	Tcps_mptcp_rcvpackafterwin                    U_int32_t
	Tcps_timer_drift_le_1_ms                      U_int32_t
	Tcps_timer_drift_le_10_ms                     U_int32_t
	Tcps_timer_drift_le_20_ms                     U_int32_t
	Tcps_timer_drift_le_50_ms                     U_int32_t
	Tcps_timer_drift_le_100_ms                    U_int32_t
	Tcps_timer_drift_le_200_ms                    U_int32_t
	Tcps_timer_drift_le_500_ms                    U_int32_t
	Tcps_timer_drift_le_1000_ms                   U_int32_t
	Tcps_timer_drift_gt_1000_ms                   U_int32_t
	Tcps_mptcp_handover_attempt                   U_int32_t
	Tcps_mptcp_interactive_attempt                U_int32_t
	Tcps_mptcp_aggregate_attempt                  U_int32_t
	Tcps_mptcp_fp_handover_attempt                U_int32_t
	Tcps_mptcp_fp_interactive_attempt             U_int32_t
	Tcps_mptcp_fp_aggregate_attempt               U_int32_t
	Tcps_mptcp_heuristic_fallback                 U_int32_t
	Tcps_mptcp_fp_heuristic_fallback              U_int32_t
	Tcps_mptcp_handover_success_wifi              U_int32_t
	Tcps_mptcp_handover_success_cell              U_int32_t
	Tcps_mptcp_interactive_success                U_int32_t
	Tcps_mptcp_aggregate_success                  U_int32_t
	Tcps_mptcp_fp_handover_success_wifi           U_int32_t
	Tcps_mptcp_fp_handover_success_cell           U_int32_t
	Tcps_mptcp_fp_interactive_success             U_int32_t
	Tcps_mptcp_fp_aggregate_success               U_int32_t
	Tcps_mptcp_handover_cell_from_wifi            U_int32_t
	Tcps_mptcp_handover_wifi_from_cell            U_int32_t
	Tcps_mptcp_interactive_cell_from_wifi         U_int32_t
	Tcps_mptcp_handover_cell_bytes                U_int64_t
	Tcps_mptcp_interactive_cell_bytes             U_int64_t
	Tcps_mptcp_aggregate_cell_bytes               U_int64_t
	Tcps_mptcp_handover_all_bytes                 U_int64_t
	Tcps_mptcp_interactive_all_bytes              U_int64_t
	Tcps_mptcp_aggregate_all_bytes                U_int64_t
	Tcps_mptcp_back_to_wifi                       U_int32_t
	Tcps_mptcp_wifi_proxy                         U_int32_t
	Tcps_mptcp_cell_proxy                         U_int32_t
	Tcps_ka_offload_drops                         U_int32_t
	Tcps_mptcp_triggered_cell                     U_int32_t
	Tcps_fin_timeout_drops                        U_int32_t
	Tcps_rst_dup_suppressed                       U_int64_t
	Tcps_rst_not_suppressed                       U_int64_t
	Tcps_dsack_disable                            U_int32_t
	Tcps_hc_added                                 U_int32_t
	Tcps_hc_bucketoverflow                        U_int32_t
	Tcps_mp_outofwin                              U_int32_t
	Tcps_mp_sel_peer                              U_int32_t
	Tcps_mp_sel_symtomsd                          U_int32_t
	Tcps_nostretchack                             U_int32_t
	Tcps_pcbcachemiss                             U_int32_t
	Tcps_rescue_rxmt                              U_int32_t
	Tcps_sc_added                                 U_int32_t
	Tcps_sc_badack                                U_int32_t
	Tcps_sc_bucketoverflow                        U_int32_t
	Tcps_sc_cacheoverflow                         U_int32_t
	Tcps_sc_dupsyn                                U_int32_t
	Tcps_sc_reset                                 U_int32_t
	Tcps_sc_retransmitted                         U_int32_t
	Tcps_sc_stale                                 U_int32_t
	Tcps_sc_unreach                               U_int32_t
	Tcps_sc_zonefail                              U_int32_t
	Tcps_unnecessary_rxmt                         U_int32_t
	Tcps_unused_1                                 U_int32_t
	Tcps_unused_2                                 U_int32_t
	Tcps_unused_3                                 U_int32_t
}

// Tcpstat_local
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tcpstat_local
type Tcpstat_local struct {
	Badformat            U_int64_t
	Unspecv6             U_int64_t
	Synfin               U_int64_t
	Badformatipsec       U_int64_t
	Noconnnolist         U_int64_t
	Noconnlist           U_int64_t
	Listbadsyn           U_int64_t
	Icmp6unreach         U_int64_t
	Deprecate6           U_int64_t
	Ooopacket            U_int64_t
	Rstinsynrcv          U_int64_t
	Dospacket            U_int64_t
	Cleanup              U_int64_t
	Synwindow            U_int64_t
	Linkheur_stealthdrop U_int64_t
	Linkheur_noackpri    U_int64_t
	Linkheur_comprxmt    U_int64_t
	Linkheur_synrxmt     U_int64_t
	Linkheur_rxmtfloor   U_int64_t
}

// Telemetry_notification_subsystem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/telemetry_notification_subsystem
type Telemetry_notification_subsystem struct {
	Server   unsafe.Pointer
	Start    Mach_msg_id_t
	End      Mach_msg_id_t
	Maxsize  uint32
	Reserved Vm_address_t
	Routine  [1]unsafe.Pointer
}

// Termios
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/termios
type Termios struct {
	C_iflag  Tcflag_t
	C_oflag  Tcflag_t
	C_cflag  Tcflag_t
	C_lflag  Tcflag_t
	C_cc     [20]Cc_t
	C_ispeed Speed_t
	C_ospeed Speed_t
}

// Termios32
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/termios32
type Termios32 struct {
	C_iflag  uint32
	C_oflag  uint32
	C_cflag  uint32
	C_lflag  uint32
	C_cc     [20]Cc_t
	C_ispeed uint32
	C_ospeed uint32
}

// Thread_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thread_command
type Thread_command struct {
	Cmd     uint32 // Common to all load command structures. For this structure, set to `LC_THREAD` or `LC_UNIXTHREAD`.
	Cmdsize uint32
}

// Thread_crash_exclaves_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thread_crash_exclaves_info
type Thread_crash_exclaves_info struct {
	Tcei_scid      uint64
	Tcei_thread_id uint64
	Tcei_flags     uint32
}

// Thread_delta_snapshot_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thread_delta_snapshot_v2
type Thread_delta_snapshot_v2 struct {
	Tds_thread_id               uint64
	Tds_voucher_identifier      uint64
	Tds_ss_flags                uint64
	Tds_last_made_runnable_time uint64
	Tds_state                   uint32
	Tds_sched_flags             uint32
	Tds_base_priority           int16
	Tds_sched_priority          int16
	Tds_eqos                    uint8
	Tds_rqos                    uint8
	Tds_rqos_override           uint8
	Tds_io_tier                 uint8
}

// Thread_delta_snapshot_v3
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thread_delta_snapshot_v3
type Thread_delta_snapshot_v3 struct {
	Tds_thread_id               uint64
	Tds_voucher_identifier      uint64
	Tds_ss_flags                uint64
	Tds_last_made_runnable_time uint64
	Tds_state                   uint32
	Tds_sched_flags             uint32
	Tds_base_priority           int16
	Tds_sched_priority          int16
	Tds_eqos                    uint8
	Tds_rqos                    uint8
	Tds_rqos_override           uint8
	Tds_io_tier                 uint8
	Tds_requested_policy        uint64
	Tds_effective_policy        uint64
}

// Thread_exclaves_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thread_exclaves_info
type Thread_exclaves_info struct {
	Tei_scid          uint64
	Tei_thread_offset uint32
	Tei_flags         uint32
}

// Thread_group_snapshot
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thread_group_snapshot
type Thread_group_snapshot struct {
	Tgs_id   uint64
	Tgs_name [16]int8
}

// Thread_group_snapshot_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thread_group_snapshot_v2
type Thread_group_snapshot_v2 struct {
	Tgs_id    uint64
	Tgs_name  [16]int8
	Tgs_flags uint64
}

// Thread_group_snapshot_v3
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thread_group_snapshot_v3
type Thread_group_snapshot_v3 struct {
	Tgs_id        uint64
	Tgs_name      [16]int8
	Tgs_flags     uint64
	Tgs_name_cont [16]int8
}

// Thread_snapshot
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thread_snapshot
type Thread_snapshot struct {
	Snapshot_magic     uint32
	Nkern_frames       uint32
	Nuser_frames       uint32
	Wait_event         uint64
	Continuation       uint64
	Thread_id          uint64
	User_time          uint64
	System_time        uint64
	State              int32
	Priority           int32
	Sched_pri          int32
	Sched_flags        int32
	Ss_flags           int8
	Ts_qos             int8
	Ts_rqos            int8
	Ts_rqos_override   int8
	Io_tier            int8
	_reserved          [3]int8
	Disk_reads_count   uint64
	Disk_reads_size    uint64
	Disk_writes_count  uint64
	Disk_writes_size   uint64
	Io_priority_count  [4]uint64
	Io_priority_size   [4]uint64
	Paging_count       uint64
	Paging_size        uint64
	Non_paging_count   uint64
	Non_paging_size    uint64
	Data_count         uint64
	Data_size          uint64
	Metadata_count     uint64
	Metadata_size      uint64
	Voucher_identifier uint64
	Total_syscalls     uint64
	Pth_name           [64]int8
}

// Thread_snapshot_v2
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thread_snapshot_v2
type Thread_snapshot_v2 struct {
	Ths_thread_id               uint64
	Ths_wait_event              uint64
	Ths_continuation            uint64
	Ths_total_syscalls          uint64
	Ths_voucher_identifier      uint64
	Ths_dqserialnum             uint64
	Ths_user_time               uint64
	Ths_sys_time                uint64
	Ths_ss_flags                uint64
	Ths_last_run_time           uint64
	Ths_last_made_runnable_time uint64
	Ths_state                   uint32
	Ths_sched_flags             uint32
	Ths_base_priority           int16
	Ths_sched_priority          int16
	Ths_eqos                    uint8
	Ths_rqos                    uint8
	Ths_rqos_override           uint8
	Ths_io_tier                 uint8
}

// Thread_snapshot_v3
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thread_snapshot_v3
type Thread_snapshot_v3 struct {
	Ths_thread_id               uint64
	Ths_wait_event              uint64
	Ths_continuation            uint64
	Ths_total_syscalls          uint64
	Ths_voucher_identifier      uint64
	Ths_dqserialnum             uint64
	Ths_user_time               uint64
	Ths_sys_time                uint64
	Ths_ss_flags                uint64
	Ths_last_run_time           uint64
	Ths_last_made_runnable_time uint64
	Ths_state                   uint32
	Ths_sched_flags             uint32
	Ths_base_priority           int16
	Ths_sched_priority          int16
	Ths_eqos                    uint8
	Ths_rqos                    uint8
	Ths_rqos_override           uint8
	Ths_io_tier                 uint8
	Ths_thread_t                uint64
}

// Thread_snapshot_v4
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thread_snapshot_v4
type Thread_snapshot_v4 struct {
	Ths_thread_id               uint64
	Ths_wait_event              uint64
	Ths_continuation            uint64
	Ths_total_syscalls          uint64
	Ths_voucher_identifier      uint64
	Ths_dqserialnum             uint64
	Ths_user_time               uint64
	Ths_sys_time                uint64
	Ths_ss_flags                uint64
	Ths_last_run_time           uint64
	Ths_last_made_runnable_time uint64
	Ths_state                   uint32
	Ths_sched_flags             uint32
	Ths_base_priority           int16
	Ths_sched_priority          int16
	Ths_eqos                    uint8
	Ths_rqos                    uint8
	Ths_rqos_override           uint8
	Ths_io_tier                 uint8
	Ths_thread_t                uint64
	Ths_requested_policy        uint64
	Ths_effective_policy        uint64
}

// Thsc_cpi
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thsc_cpi
type Thsc_cpi struct {
	Tcpi_instructions uint64
	Tcpi_cycles       uint64
}

// Thsc_time_cpi
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thsc_time_cpi
type Thsc_time_cpi struct {
	Ttci_instructions     uint64
	Ttci_cycles           uint64
	Ttci_user_time_mach   uint64
	Ttci_system_time_mach uint64
}

// Thsc_time_energy_cpi
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/thsc_time_energy_cpi
type Thsc_time_energy_cpi struct {
	Ttec_instructions     uint64
	Ttec_cycles           uint64
	Ttec_user_time_mach   uint64
	Ttec_system_time_mach uint64
	Ttec_energy_nj        uint64
}

// Timebase_freq_t
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/timebase_freq_t
type Timebase_freq_t struct {
	Timebase_num uint
	Timebase_den uint
}

// Timespec
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/timespec
type Timespec struct {
	Tv_sec  int
	Tv_nsec int
}

// Timeval
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/timeval
type Timeval struct {
	Tv_sec  int
	Tv_usec int32
}

// Timeval32
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/timeval32
type Timeval32 struct {
	Tv_sec  int32
	Tv_usec int32
}

// Timeval64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/timeval64
type Timeval64 struct {
	Tv_sec  int64
	Tv_usec int64
}

// Timex
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/timex
type Timex struct {
	Modes     uint32
	Offset    int
	Freq      int
	Maxerror  int
	Esterror  int
	Status    int32
	Constant  int
	Precision int
	Tolerance int
	Ppsfreq   int
	Jitter    int
	Shift     int32
	Stabil    int
	Jitcnt    int
	Calcnt    int
	Errcnt    int
	Stbcnt    int
}

// Timezone
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/timezone
type Timezone struct {
	Tz_minuteswest int32
	Tz_dsttime     int32
}

// Tlv_descriptor
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tlv_descriptor
type Tlv_descriptor struct {
	Thunk  *objc.ID
	Key    uint
	Offset uint
}

// Transitioning_task_snapshot
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/transitioning_task_snapshot
type Transitioning_task_snapshot struct {
	Tts_unique_pid      uint64
	Tts_ss_flags        uint64
	Tts_transition_type uint64
	Tts_pid             int32
	Tts_p_comm          [32]int8
}

// Trust_cache_entry1
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/trust_cache_entry1
type Trust_cache_entry1 struct {
	Cdhash    [20]uint8
	Hash_type uint8
	Flags     uint8
}

// Trust_cache_module1
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/trust_cache_module1
type Trust_cache_module1 struct {
	Version     uint32
	Uuid        [16]uint8
	Num_entries uint32
}

// Tsegqe_head
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/tsegqe_head
type Tsegqe_head struct {
	Lh_first U_int32_t
}

// Ttysize
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/ttysize
type Ttysize struct {
	Ts_lines uint16
	Ts_cols  uint16
	Ts_xxx   uint16
	Ts_yyy   uint16
}

// Twolevel_hint
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/twolevel_hint
type Twolevel_hint struct {
	bitfield0 uint32
}

// Isub_image returns the Isub_image bitfield.
func (s *Twolevel_hint) Isub_image() uint32 {
	return (s.bitfield0 >> 0) & ((1 << 8) - 1)
}

// SetIsub_image updates the Isub_image bitfield.
func (s *Twolevel_hint) SetIsub_image(v uint32) {
	const mask uint32 = (1 << 8) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 0)) | ((v & mask) << 0)
}

// Itoc returns the Itoc bitfield.
func (s *Twolevel_hint) Itoc() uint32 {
	return (s.bitfield0 >> 8) & ((1 << 24) - 1)
}

// SetItoc updates the Itoc bitfield.
func (s *Twolevel_hint) SetItoc(v uint32) {
	const mask uint32 = (1 << 24) - 1
	s.bitfield0 = (s.bitfield0 &^ (mask << 8)) | ((v & mask) << 8)
}

// Twolevel_hints_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/twolevel_hints_command
type Twolevel_hints_command struct {
	Cmd     uint32 // Common to all load command structures. Set to `LC_TWOLEVEL_HINTS` for this structure.
	Cmdsize uint32
	Offset  uint32
	Nhints  uint32
}

// Udphdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/udphdr
type Udphdr struct {
	Uh_sport U_short
	Uh_dport U_short
	Uh_ulen  U_short
	Uh_sum   U_short
}

// Udpiphdr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/udpiphdr
type Udpiphdr struct {
	Ui_i Ipovly
	Ui_u Udphdr
}

// Udpstat
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/udpstat
type Udpstat struct {
	Udps_ipackets                    U_int32_t
	Udps_hdrops                      U_int32_t
	Udps_badsum                      U_int32_t
	Udps_badlen                      U_int32_t
	Udps_noport                      U_int32_t
	Udps_noportbcast                 U_int32_t
	Udps_fullsock                    U_int32_t
	Udpps_pcbcachemiss               U_int32_t
	Udpps_pcbhashmiss                U_int32_t
	Udps_opackets                    U_int32_t
	Udps_fastout                     U_int32_t
	Udps_nosum                       U_int32_t
	Udps_noportmcast                 U_int32_t
	Udps_filtermcast                 U_int32_t
	Udps_rcv_swcsum                  U_int32_t
	Udps_rcv_swcsum_bytes            U_int32_t
	Udps_rcv6_swcsum                 U_int32_t
	Udps_rcv6_swcsum_bytes           U_int32_t
	Udps_snd_swcsum                  U_int32_t
	Udps_snd_swcsum_bytes            U_int32_t
	Udps_snd6_swcsum                 U_int32_t
	Udps_snd6_swcsum_bytes           U_int32_t
	Udps_port_unreach_dup_suppressed U_int64_t
	Udps_port_unreach_not_suppressed U_int64_t
}

// User32_dyld_uuid_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/user32_dyld_uuid_info
type User32_dyld_uuid_info struct {
	ImageLoadAddress uint32
	ImageUUID        [16]uint8
}

// User32_msqid_ds
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/user32_msqid_ds
type User32_msqid_ds struct {
	Msg_perm   Ipc_perm
	Msg_first  int32
	Msg_last   int32
	Msg_cbytes User32_msglen_t
	Msg_qnum   User32_msgqnum_t
	Msg_qbytes User32_msglen_t
	Msg_lspid  int32
	Msg_lrpid  int32
	Msg_stime  User32_time_t
	Msg_pad1   int32
	Msg_rtime  User32_time_t
	Msg_pad2   int32
	Msg_ctime  User32_time_t
	Msg_pad3   int32
	Msg_pad4   [4]int32
}

// User64_dyld_aot_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/user64_dyld_aot_info
type User64_dyld_aot_info struct {
	X86LoadAddress uint64
	AotLoadAddress uint64
	AotImageSize   uint64
	AotImageKey    [32]uint8
}

// User64_dyld_uuid_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/user64_dyld_uuid_info
type User64_dyld_uuid_info struct {
	ImageLoadAddress uint64
	ImageUUID        [16]uint8
}

// User64_msqid_ds
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/user64_msqid_ds
type User64_msqid_ds struct {
	Msg_perm   Ipc_perm
	Msg_first  int32
	Msg_last   int32
	Msg_cbytes User64_msglen_t
	Msg_qnum   User64_msgqnum_t
	Msg_qbytes User64_msglen_t
	Msg_lspid  int32
	Msg_lrpid  int32
	Msg_stime  User64_time_t
	Msg_pad1   int32
	Msg_rtime  User64_time_t
	Msg_pad2   int32
	Msg_ctime  User64_time_t
	Msg_pad3   int32
	Msg_pad4   [4]int32
}

// User_msqid_ds
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/user_msqid_ds
type User_msqid_ds struct {
	Msg_perm   Ipc_perm
	Msg_first  *Msg
	Msg_last   *Msg
	Msg_cbytes User_msglen_t
	Msg_qnum   User_msgqnum_t
	Msg_qbytes User_msglen_t
	Msg_lspid  int32
	Msg_lrpid  int32
	Msg_stime  User_time_t
	Msg_pad1   int32
	Msg_rtime  User_time_t
	Msg_pad2   int32
	Msg_ctime  User_time_t
	Msg_pad3   int32
	Msg_pad4   [4]int32
}

// User_nfs_args
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/user_nfs_args
type User_nfs_args struct {
	Version      int32
	Addr         User_addr_t
	Addrlen      uint8
	Sotype       int32
	Proto        int32
	Fh           User_addr_t
	Fhsize       int32
	Flags        int32
	Wsize        int32
	Rsize        int32
	Readdirsize  int32
	Timeo        int32
	Retrans      int32
	Maxgrouplist int32
	Readahead    int32
	Leaseterm    int32
	Deadthresh   int32
	Hostname     User_addr_t
	Acregmin     int32
	Acregmax     int32
	Acdirmin     int32
	Acdirmax     int32
	Auth         uint32
	Deadtimeout  uint32
}

// User_nfs_export_args
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/user_nfs_export_args
type User_nfs_export_args struct {
	Nxa_fsid     uint32
	Nxa_expid    uint32
	Nxa_fspath   User_addr_t
	Nxa_exppath  User_addr_t
	Nxa_flags    uint32
	Nxa_netcount uint32
	Nxa_nets     User_addr_t
}

// User_nfsd_args
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/user_nfsd_args
type User_nfsd_args struct {
	Sock    int32
	Name    User_addr_t
	Namelen int32
}

// User_termios
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/user_termios
type User_termios struct {
	C_iflag  User_tcflag_t
	C_oflag  User_tcflag_t
	C_cflag  User_tcflag_t
	C_lflag  User_tcflag_t
	C_cc     [20]Cc_t
	C_ispeed uint64
	C_ospeed uint64
}

// Utun_stats_param
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/utun_stats_param
type Utun_stats_param struct {
	Utsp_packets U_int64_t
	Utsp_bytes   U_int64_t
	Utsp_errors  U_int64_t
}

// Uuid_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/uuid_command
type Uuid_command struct {
	Cmd     uint32
	Cmdsize uint32
	Uuid    [16]uint8
}

// Vend
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vend
type Vend struct {
	V_magic  [4]U_char
	V_flags  U_int32_t
	V_unused [56]U_char
}

// Version_min_command
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/version_min_command
type Version_min_command struct {
	Cmd     uint32
	Cmdsize uint32
	Version uint32
	Sdk     uint32
}

// Vfs_server
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vfs_server
type Vfs_server struct {
	Vs_minutes     int32
	Vs_server_name [768]U_int8_t
}

// Vfsconf
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vfsconf
type Vfsconf struct {
	Vfc_reserved1 uint32
	Vfc_name      [15]int8
	Vfc_typenum   int32
	Vfc_refcount  int32
	Vfc_flags     int32
	Vfc_reserved2 uint32
	Vfc_reserved3 uint32
}

// Vfsidctl
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vfsidctl
type Vfsidctl struct {
	Vc_vers  int32
	Vc_fsid  Fsid_t
	Vc_ptr   unsafe.Pointer
	Vc_len   uintptr
	Vc_spare [12]U_int32_t
}

// Vfsquery
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vfsquery
type Vfsquery struct {
	Vq_flags U_int32_t
	Vq_spare [31]U_int32_t
}

// Vfsstatfs
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vfsstatfs
type Vfsstatfs struct {
	F_bsize       uint32
	F_iosize      uintptr
	F_blocks      uint64
	F_bfree       uint64
	F_bavail      uint64
	F_bused       uint64
	F_files       uint64
	F_ffree       uint64
	F_fsid        Fsid_t
	F_owner       uint32
	F_flags       uint64
	F_fstypename  [16]int8
	F_mntonname   [1024]int8
	F_mntfromname [1024]int8
	F_fssubtype   uint32
	F_reserved    unsafe.Pointer
}

// Vlanreq
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vlanreq
type Vlanreq struct {
	Vlr_parent [16]int8
	Vlr_tag    U_short
}

// Vmspace
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vmspace
type Vmspace struct {
	Dummy  int32
	Dummy2 Caddr_t
	Dummy3 [5]int32
	Dummy4 [3]Caddr_t
}

// Vnode_attr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vnode_attr
type Vnode_attr struct {
	Va_supported          uint64
	Va_active             uint64
	Va_vaflags            int32
	Va_rdev               int32
	Va_nlink              uint64
	Va_total_size         uint64
	Va_total_alloc        uint64
	Va_data_size          uint64
	Va_data_alloc         uint64
	Va_iosize             uint32
	Va_uid                uint32
	Va_gid                uint32
	Va_mode               uint16
	Va_flags              uint32
	Va_acl                unsafe.Pointer
	Va_create_time        Timespec
	Va_access_time        Timespec
	Va_modify_time        Timespec
	Va_change_time        Timespec
	Va_backup_time        Timespec
	Va_fileid             uint64
	Va_linkid             uint64
	Va_parentid           uint64
	Va_fsid               uint32
	Va_filerev            uint64
	Va_gen                uint32
	Va_encoding           uint32
	Va_type               Vtype
	Va_name               *byte
	Va_uuuid              [4]uint32
	Va_guuid              [4]uint32
	Va_nchildren          uint64
	Va_dirlinkcount       uint64
	Va_reserved1          unsafe.Pointer
	Va_addedtime          Timespec
	Va_dataprotect_class  uint32
	Va_dataprotect_flags  uint32
	Va_document_id        uint32
	Va_devid              uint32
	Va_objtype            uint32
	Va_objtag             uint32
	Va_user_access        uint32
	Va_finderinfo         [32]uint8
	Va_rsrc_length        uint64
	Va_rsrc_alloc         uint64
	Va_fsid64             Fsid_t
	Va_write_gencount     uint32
	Va_private_size       uint64
	Va_clone_id           uint64
	Va_extflags           uint64
	Va_recursive_gencount uint64
	Va_attribution_tag    uint64
	Va_clone_refcnt       uint32
}

// Vnode_fsparam
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vnode_fsparam
type Vnode_fsparam struct {
	Vnfs_mp     unsafe.Pointer
	Vnfs_vtype  Vtype
	Vnfs_str    *byte
	Vnfs_dvp    unsafe.Pointer
	Vnfs_fsnode unsafe.Pointer
	// C: int (**)(void *)
	Vnfs_vops       uintptr
	Vnfs_markroot   int32
	Vnfs_marksystem int32
	Vnfs_rdev       int32
	Vnfs_filesize   int64
	Vnfs_cnp        *Componentname
	Vnfs_flags      uint32
}

// Vnodeopv_desc
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vnodeopv_desc
type Vnodeopv_desc struct {
	// C: int (***)(void *)
	Opv_desc_vector_p uintptr
	Opv_desc_ops      *Vnodeopv_entry_desc
}

// Vnodeopv_entry_desc
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vnodeopv_entry_desc
type Vnodeopv_entry_desc struct {
	Opve_op   unsafe.Pointer
	Opve_impl unsafe.Pointer
}

// Vnop_generic_args
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/vnop_generic_args
type Vnop_generic_args struct {
	A_desc unsafe.Pointer
}

// Winsize
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/winsize
type Winsize struct {
	Ws_row    uint16
	Ws_col    uint16
	Ws_xpixel uint16
	Ws_ypixel uint16
}

// XdrbufCStruct
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xdrbuf
type XdrbufCStruct struct {
	Xb_u        [3]uint64
	Xb_ptr      *byte
	Xb_left     uintptr
	Xb_growsize uintptr
	Xb_type     Xdrbuf_type
	Xb_flags    uint32
}

// Xinpcb
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xinpcb
type Xinpcb struct {
	Xi_len            U_int32_t
	Xi_inp            Inpcb
	Xi_socket         Xsocket
	Xi_alignment_hack U_quad_t
}

// Xinpcb64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xinpcb64
type Xinpcb64 struct {
	Xi_len            U_int64_t
	Xi_inpp           U_int64_t
	Inp_fport         U_short
	Inp_lport         U_short
	Inp_list          Inpcb64_list_entry
	Inp_ppcb          U_int64_t
	Inp_pcbinfo       U_int64_t
	Inp_portlist      Inpcb64_list_entry
	Inp_phd           U_int64_t
	Inp_gencnt        Inp_gen_t
	Inp_flags         int32
	Inp_flow          U_int32_t
	Inp_vflag         U_char
	Inp_ip_ttl        U_char
	Inp_ip_p          U_char
	Inp_dependfaddr   [4]uint32
	Inp_dependladdr   [4]uint32
	Inp4_ip_tos       U_char
	Inp6_hlim         U_int8_t
	Inp6_cksum        int32
	Inp6_ifindex      U_short
	Inp6_hops         int16
	Xi_socket         Xsocket64
	Xi_alignment_hack U_quad_t
}

// Xinpgen
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xinpgen
type Xinpgen struct {
	Xig_len   U_int32_t
	Xig_count U_int
	Xig_gen   Inp_gen_t
	Xig_sogen So_gen_t
}

// Xsockbuf
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xsockbuf
type Xsockbuf struct {
	Sb_cc    U_int32_t
	Sb_hiwat U_int32_t
	Sb_mbcnt U_int32_t
	Sb_mbmax U_int32_t
	Sb_lowat int32
	Sb_flags int16
	Sb_timeo int16
}

// Xsocket
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xsocket
type Xsocket struct {
	Xso_len      U_int32_t
	Xso_so       U_int32_t
	So_type      int16
	So_options   int16
	So_linger    int16
	So_state     int16
	So_pcb       U_int32_t
	Xso_protocol int32
	Xso_family   int32
	So_qlen      int16
	So_incqlen   int16
	So_qlimit    int16
	So_timeo     int16
	So_error     U_short
	So_pgid      int32
	So_oobmark   U_int32_t
	So_rcv       Xsockbuf
	So_snd       Xsockbuf
	So_uid       uint32
}

// Xsocket64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xsocket64
type Xsocket64 struct {
	Xso_len      U_int32_t
	Xso_so       U_int64_t
	So_type      int16
	So_options   int16
	So_linger    int16
	So_state     int16
	So_pcb       U_int64_t
	Xso_protocol int32
	Xso_family   int32
	So_qlen      int16
	So_incqlen   int16
	So_qlimit    int16
	So_timeo     int16
	So_error     U_short
	So_pgid      int32
	So_oobmark   U_int32_t
	So_rcv       Xsockbuf
	So_snd       Xsockbuf
	So_uid       uint32
}

// Xtcpcb
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xtcpcb
type Xtcpcb struct {
	Xt_len            U_int32_t
	Xt_inp            Inpcb
	Xt_tp             Tcpcb
	Xt_socket         Xsocket
	Xt_alignment_hack U_quad_t
}

// Xtcpcb64
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xtcpcb64
type Xtcpcb64 struct {
	Xt_len            U_int32_t
	Xt_inpcb          Xinpcb64
	T_segq            U_int64_t
	T_dupacks         int32
	T_timer           [4]int32
	T_state           int32
	T_flags           U_int
	T_force           int32
	Snd_una           Tcp_seq
	Snd_max           Tcp_seq
	Snd_nxt           Tcp_seq
	Snd_up            Tcp_seq
	Snd_wl1           Tcp_seq
	Snd_wl2           Tcp_seq
	Iss               Tcp_seq
	Irs               Tcp_seq
	Rcv_nxt           Tcp_seq
	Rcv_adv           Tcp_seq
	Rcv_wnd           U_int32_t
	Rcv_up            Tcp_seq
	Snd_wnd           U_int32_t
	Snd_cwnd          U_int32_t
	Snd_ssthresh      U_int32_t
	T_maxopd          U_int
	T_rcvtime         U_int32_t
	T_starttime       U_int32_t
	T_rtttime         int32
	T_rtseq           Tcp_seq
	T_rxtcur          int32
	T_maxseg          U_int
	T_srtt            int32
	T_rttvar          int32
	T_rxtshift        int32
	T_rttmin          U_int
	T_rttupdated      U_int32_t
	Max_sndwnd        U_int32_t
	T_softerror       int32
	T_oobflags        int8
	T_iobc            int8
	Snd_scale         U_char
	Rcv_scale         U_char
	Request_r_scale   U_char
	Requested_s_scale U_char
	Ts_recent         U_int32_t
	Ts_recent_age     U_int32_t
	Last_ack_sent     Tcp_seq
	Cc_send           Tcp_cc
	Cc_recv           Tcp_cc
	Snd_recover       Tcp_seq
	Snd_cwnd_prev     U_int32_t
	Snd_ssthresh_prev U_int32_t
	T_badrxtwin       U_int32_t
	Xt_alignment_hack U_quad_t
}

// Xucred
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xucred
type Xucred struct {
	Cr_version U_int
	Cr_uid     uint32
	Cr_ngroups int16
	Cr_groups  [16]uint32
}

// Xunpgen
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xunpgen
type Xunpgen struct {
	Xug_len   U_int32_t
	Xug_count U_int
	Xug_gen   Unp_gen_t
	Xug_sogen So_gen_t
}

// Xvsockpcb
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xvsockpcb
type Xvsockpcb struct {
	Xv_len           U_int32_t
	Xv_vsockpp       U_int64_t
	Xvp_local_cid    U_int32_t
	Xvp_local_port   U_int32_t
	Xvp_remote_cid   U_int32_t
	Xvp_remote_port  U_int32_t
	Xvp_rxcnt        U_int32_t
	Xvp_txcnt        U_int32_t
	Xvp_peer_rxhiwat U_int32_t
	Xvp_peer_rxcnt   U_int32_t
	Xvp_last_pid     int32
	Xvp_gencnt       Vsock_gen_t
	Xv_socket        Xsocket
}

// Xvsockpgen
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/kernel/xvsockpgen
type Xvsockpgen struct {
	Xvg_len   U_int32_t
	Xvg_count U_int64_t
	Xvg_gen   Vsock_gen_t
	Xvg_sogen So_gen_t
}
