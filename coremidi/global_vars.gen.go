// Code generated from Apple documentation. DO NOT EDIT.

package coremidi

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// MIDIChannelNumber values.
const (

	// MIDIChannelsWholePort is a constant value that indicates to use all channels of the port.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDIChannelsWholePort
	MIDIChannelsWholePort MIDIChannelNumber = 0x7
)

// uint8 values.
const (

	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDI1UPMaxSysexSize
	KMIDI1UPMaxSysexSize uint8 = 6
)

// MIDICIDeviceID values.
const (

	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIDeviceIDFunctionBlock
	KMIDIDeviceIDFunctionBlock MIDICIDeviceID = 0x7

	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIDeviceIDUMPGroup
	KMIDIDeviceIDUMPGroup MIDICIDeviceID = 0x7e
)

// MIDIUInteger14 values.
const (

	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIUInteger14Max
	KMIDIUInteger14Max MIDIUInteger14 = 0x3FFF
)

// MIDIUInteger28 values.
const (

	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIUInteger28Max
	KMIDIUInteger28Max MIDIUInteger28 = 0xFFFFFFF
)

// MIDIUInteger2 values.
const (

	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIUInteger2Max
	KMIDIUInteger2Max MIDIUInteger2 = 0x3
)

// MIDIUInteger4 values.
const (

	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIUInteger4Max
	KMIDIUInteger4Max MIDIUInteger4 = 0xF
)

// MIDIUInteger7 values.
const (

	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIUInteger7Max
	KMIDIUInteger7Max MIDIUInteger7 = 0x7F
)

var (
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDICIDeviceManager/DictionaryKey/deviceObject
	MIDICIDeviceObjectKey MIDICIDeviceManagerDictionaryKey
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDICIDeviceManager/DictionaryKey/profileObject
	MIDICIProfileObjectKey MIDICIDeviceManagerDictionaryKey
)

var (
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDICIDeviceManager/deviceWasAddedNotification
	MIDICIDeviceWasAddedNotification foundation.NSNotificationName
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDICIDeviceManager/deviceWasRemovedNotification
	MIDICIDeviceWasRemovedNotification foundation.NSNotificationName
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDICIDeviceManager/profileWasRemovedNotification
	MIDICIProfileWasRemovedNotification foundation.NSNotificationName
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDICIDeviceManager/profileWasUpdatedNotification
	MIDICIProfileWasUpdatedNotification foundation.NSNotificationName
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDIUMPEndpointManager/endpointWasAddedNotification
	MIDIUMPEndpointWasAddedNotification foundation.NSNotificationName
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDIUMPEndpointManager/endpointWasRemovedNotification
	MIDIUMPEndpointWasRemovedNotification foundation.NSNotificationName
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDIUMPEndpointManager/endpointWasUpdatedNotification
	MIDIUMPEndpointWasUpdatedNotification foundation.NSNotificationName
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDIUMPEndpointManager/functionBlockWasUpdatedNotification
	MIDIUMPFunctionBlockWasUpdatedNotification foundation.NSNotificationName
)

var (
	// MIDINetworkBonjourServiceType is the Bonjour service type.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDINetworkBonjourServiceType
	MIDINetworkBonjourServiceType string
	// MIDINetworkNotificationContactsDidChange is indicates that the list of contacts changed.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDINetworkNotificationContactsDidChange
	MIDINetworkNotificationContactsDidChange string
	// MIDINetworkNotificationSessionDidChange is indicates that other aspects of the session changed, such as the connection list, connection policy, and so on.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/MIDINetworkNotificationSessionDidChange
	MIDINetworkNotificationSessionDidChange string
)

var (
	// KMIDIDriverPropertyUsesSerial is a value that indicates whether the driver uses serial ports and is eligible to have serial ports assigned to it.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIDriverPropertyUsesSerial
	KMIDIDriverPropertyUsesSerial string
	// KMIDIDriverPropertyUsesSerialRef is the borrowed native CFStringRef for [KMIDIDriverPropertyUsesSerial].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIDriverPropertyUsesSerialRef corefoundation.CFStringRef
	// KMIDIPropertyAdvanceScheduleTimeMuSec is the recommended number of microseconds in advance that clients should schedule output.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyAdvanceScheduleTimeMuSec
	KMIDIPropertyAdvanceScheduleTimeMuSec string
	// KMIDIPropertyAdvanceScheduleTimeMuSecRef is the borrowed native CFStringRef for [KMIDIPropertyAdvanceScheduleTimeMuSec].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyAdvanceScheduleTimeMuSecRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyAssociatedEndpoint
	KMIDIPropertyAssociatedEndpoint string
	// KMIDIPropertyAssociatedEndpointRef is the borrowed native CFStringRef for [KMIDIPropertyAssociatedEndpoint].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyAssociatedEndpointRef corefoundation.CFStringRef
	// KMIDIPropertyCanRoute is a Boolean value that indicates whether the device or entity can route messages to or from external MIDI devices.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyCanRoute
	KMIDIPropertyCanRoute string
	// KMIDIPropertyCanRouteRef is the borrowed native CFStringRef for [KMIDIPropertyCanRoute].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyCanRouteRef corefoundation.CFStringRef
	// KMIDIPropertyConnectionUniqueID is the unique identifier of an external device attached to this connection.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyConnectionUniqueID
	KMIDIPropertyConnectionUniqueID string
	// KMIDIPropertyConnectionUniqueIDRef is the borrowed native CFStringRef for [KMIDIPropertyConnectionUniqueID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyConnectionUniqueIDRef corefoundation.CFStringRef
	// KMIDIPropertyDeviceID is the user-visible System Exclusive (SysEx) identifier of a device or entity.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyDeviceID
	KMIDIPropertyDeviceID string
	// KMIDIPropertyDeviceIDRef is the borrowed native CFStringRef for [KMIDIPropertyDeviceID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyDeviceIDRef corefoundation.CFStringRef
	// KMIDIPropertyDisplayName is the user-visible name for an endpoint that combines the device and endpoint names.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyDisplayName
	KMIDIPropertyDisplayName string
	// KMIDIPropertyDisplayNameRef is the borrowed native CFStringRef for [KMIDIPropertyDisplayName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyDisplayNameRef corefoundation.CFStringRef
	// KMIDIPropertyDriverDeviceEditorApp is the full path to an app on the system that configures driver-owned devices.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyDriverDeviceEditorApp
	KMIDIPropertyDriverDeviceEditorApp string
	// KMIDIPropertyDriverDeviceEditorAppRef is the borrowed native CFStringRef for [KMIDIPropertyDriverDeviceEditorApp].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyDriverDeviceEditorAppRef corefoundation.CFStringRef
	// KMIDIPropertyDriverOwner is the name of the driver that owns a device, entity, or endpoint.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyDriverOwner
	KMIDIPropertyDriverOwner string
	// KMIDIPropertyDriverOwnerRef is the borrowed native CFStringRef for [KMIDIPropertyDriverOwner].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyDriverOwnerRef corefoundation.CFStringRef
	// KMIDIPropertyDriverVersion is the version of the driver that owns a device, entity, or endpoint.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyDriverVersion
	KMIDIPropertyDriverVersion string
	// KMIDIPropertyDriverVersionRef is the borrowed native CFStringRef for [KMIDIPropertyDriverVersion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyDriverVersionRef corefoundation.CFStringRef
	// KMIDIPropertyFactoryPatchNameFile is an alias to the device’s current factory patch name file.
	//
	// Deprecated: Deprecated since macOS 10.2. Use [kMIDIPropertyNameConfiguration](<https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyNameConfiguration>) instead.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyFactoryPatchNameFile
	KMIDIPropertyFactoryPatchNameFile string
	// KMIDIPropertyFactoryPatchNameFileRef is the borrowed native CFStringRef for [KMIDIPropertyFactoryPatchNameFile].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyFactoryPatchNameFileRef corefoundation.CFStringRef
	// KMIDIPropertyImage is the full path to a device icon on the system.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyImage
	KMIDIPropertyImage string
	// KMIDIPropertyImageRef is the borrowed native CFStringRef for [KMIDIPropertyImage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyImageRef corefoundation.CFStringRef
	// KMIDIPropertyIsBroadcast is a Boolean value that indicates whether the endpoint broadcasts messages to all of the other endpoints in the device.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyIsBroadcast
	KMIDIPropertyIsBroadcast string
	// KMIDIPropertyIsBroadcastRef is the borrowed native CFStringRef for [KMIDIPropertyIsBroadcast].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyIsBroadcastRef corefoundation.CFStringRef
	// KMIDIPropertyIsDrumMachine is a Boolean value that indicates whether the device or entity’s samples aren’t transposable, as with a drum kit.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyIsDrumMachine
	KMIDIPropertyIsDrumMachine string
	// KMIDIPropertyIsDrumMachineRef is the borrowed native CFStringRef for [KMIDIPropertyIsDrumMachine].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyIsDrumMachineRef corefoundation.CFStringRef
	// KMIDIPropertyIsEffectUnit is a Boolean value that indicates whether the device or entity primarily acts as a MIDI-controlled audio effect.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyIsEffectUnit
	KMIDIPropertyIsEffectUnit string
	// KMIDIPropertyIsEffectUnitRef is the borrowed native CFStringRef for [KMIDIPropertyIsEffectUnit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyIsEffectUnitRef corefoundation.CFStringRef
	// KMIDIPropertyIsEmbeddedEntity is a Boolean value that indicates whether this entity or endpoint has external MIDI connections.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyIsEmbeddedEntity
	KMIDIPropertyIsEmbeddedEntity string
	// KMIDIPropertyIsEmbeddedEntityRef is the borrowed native CFStringRef for [KMIDIPropertyIsEmbeddedEntity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyIsEmbeddedEntityRef corefoundation.CFStringRef
	// KMIDIPropertyIsMixer is a Boolean value that indicates whether the device or entity mixes external audio signals.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyIsMixer
	KMIDIPropertyIsMixer string
	// KMIDIPropertyIsMixerRef is the borrowed native CFStringRef for [KMIDIPropertyIsMixer].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyIsMixerRef corefoundation.CFStringRef
	// KMIDIPropertyIsSampler is a Boolean value that indicates whether the device or entity plays audio samples in response to MIDI note messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyIsSampler
	KMIDIPropertyIsSampler string
	// KMIDIPropertyIsSamplerRef is the borrowed native CFStringRef for [KMIDIPropertyIsSampler].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyIsSamplerRef corefoundation.CFStringRef
	// KMIDIPropertyManufacturer is the manufacturer name of a device or endpoint.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyManufacturer
	KMIDIPropertyManufacturer string
	// KMIDIPropertyManufacturerRef is the borrowed native CFStringRef for [KMIDIPropertyManufacturer].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyManufacturerRef corefoundation.CFStringRef
	// KMIDIPropertyMaxReceiveChannels is the maximum number of MIDI channels on which a device may simultaneously receive channel messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyMaxReceiveChannels
	KMIDIPropertyMaxReceiveChannels string
	// KMIDIPropertyMaxReceiveChannelsRef is the borrowed native CFStringRef for [KMIDIPropertyMaxReceiveChannels].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyMaxReceiveChannelsRef corefoundation.CFStringRef
	// KMIDIPropertyMaxSysExSpeed is the maximum rate, in bytes per second, at which the system may reliably send System Exclusive (SysEx) messages to this object.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyMaxSysExSpeed
	KMIDIPropertyMaxSysExSpeed string
	// KMIDIPropertyMaxSysExSpeedRef is the borrowed native CFStringRef for [KMIDIPropertyMaxSysExSpeed].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyMaxSysExSpeedRef corefoundation.CFStringRef
	// KMIDIPropertyMaxTransmitChannels is the maximum number of MIDI channels on which a device may simultaneously transmit channel messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyMaxTransmitChannels
	KMIDIPropertyMaxTransmitChannels string
	// KMIDIPropertyMaxTransmitChannelsRef is the borrowed native CFStringRef for [KMIDIPropertyMaxTransmitChannels].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyMaxTransmitChannelsRef corefoundation.CFStringRef
	// KMIDIPropertyModel is the model name of a device or endpoint.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyModel
	KMIDIPropertyModel string
	// KMIDIPropertyModelRef is the borrowed native CFStringRef for [KMIDIPropertyModel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyModelRef corefoundation.CFStringRef
	// KMIDIPropertyName is a name for a device, entity, or endpoint.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyName
	KMIDIPropertyName string
	// KMIDIPropertyNameRef is the borrowed native CFStringRef for [KMIDIPropertyName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyNameRef corefoundation.CFStringRef
	// KMIDIPropertyNameConfiguration is an XML representation of the device’s current patch, note, and control name values.
	//
	// Deprecated: Deprecated since macOS 10.15. Use [kMIDIPropertyNameConfigurationDictionary](<https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyNameConfigurationDictionary>) instead.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyNameConfiguration
	KMIDIPropertyNameConfiguration string
	// KMIDIPropertyNameConfigurationRef is the borrowed native CFStringRef for [KMIDIPropertyNameConfiguration].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyNameConfigurationRef corefoundation.CFStringRef
	// KMIDIPropertyNameConfigurationDictionary is the device’s current patch, note, and control name values in MIDINameDocument XML format.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyNameConfigurationDictionary
	KMIDIPropertyNameConfigurationDictionary string
	// KMIDIPropertyNameConfigurationDictionaryRef is the borrowed native CFStringRef for [KMIDIPropertyNameConfigurationDictionary].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyNameConfigurationDictionaryRef corefoundation.CFStringRef
	// KMIDIPropertyOffline is a Boolean value that indicates whether the object is offline.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyOffline
	KMIDIPropertyOffline string
	// KMIDIPropertyOfflineRef is the borrowed native CFStringRef for [KMIDIPropertyOffline].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyOfflineRef corefoundation.CFStringRef
	// KMIDIPropertyPanDisruptsStereo is a Boolean value that indicates whether the MIDI pan messages sent to the device or entity cause undesirable effects when playing stereo sounds.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyPanDisruptsStereo
	KMIDIPropertyPanDisruptsStereo string
	// KMIDIPropertyPanDisruptsStereoRef is the borrowed native CFStringRef for [KMIDIPropertyPanDisruptsStereo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyPanDisruptsStereoRef corefoundation.CFStringRef
	// KMIDIPropertyPrivate is a Boolean value that indicates whether the system hides an endpoint from other clients.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyPrivate
	KMIDIPropertyPrivate string
	// KMIDIPropertyPrivateRef is the borrowed native CFStringRef for [KMIDIPropertyPrivate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyPrivateRef corefoundation.CFStringRef
	// KMIDIPropertyProtocolID is the native protocol in which the endpoint communicates.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyProtocolID
	KMIDIPropertyProtocolID string
	// KMIDIPropertyProtocolIDRef is the borrowed native CFStringRef for [KMIDIPropertyProtocolID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyProtocolIDRef corefoundation.CFStringRef
	// KMIDIPropertyReceiveChannels is the bitmap of channels on which the object receives messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyReceiveChannels
	KMIDIPropertyReceiveChannels string
	// KMIDIPropertyReceiveChannelsRef is the borrowed native CFStringRef for [KMIDIPropertyReceiveChannels].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyReceiveChannelsRef corefoundation.CFStringRef
	// KMIDIPropertyReceivesBankSelectLSB is a Boolean value that indicates whether the device or entity responds to MIDI bank select LSB messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyReceivesBankSelectLSB
	KMIDIPropertyReceivesBankSelectLSB string
	// KMIDIPropertyReceivesBankSelectLSBRef is the borrowed native CFStringRef for [KMIDIPropertyReceivesBankSelectLSB].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyReceivesBankSelectLSBRef corefoundation.CFStringRef
	// KMIDIPropertyReceivesBankSelectMSB is a Boolean value that indicates whether the device or entity responds to MIDI bank select MSB messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyReceivesBankSelectMSB
	KMIDIPropertyReceivesBankSelectMSB string
	// KMIDIPropertyReceivesBankSelectMSBRef is the borrowed native CFStringRef for [KMIDIPropertyReceivesBankSelectMSB].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyReceivesBankSelectMSBRef corefoundation.CFStringRef
	// KMIDIPropertyReceivesClock is a Boolean value that indicates whether the device or entity responds to MIDI beat clock messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyReceivesClock
	KMIDIPropertyReceivesClock string
	// KMIDIPropertyReceivesClockRef is the borrowed native CFStringRef for [KMIDIPropertyReceivesClock].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyReceivesClockRef corefoundation.CFStringRef
	// KMIDIPropertyReceivesMTC is a Boolean value that indicates whether the device or entity responds to MIDI Time Code messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyReceivesMTC
	KMIDIPropertyReceivesMTC string
	// KMIDIPropertyReceivesMTCRef is the borrowed native CFStringRef for [KMIDIPropertyReceivesMTC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyReceivesMTCRef corefoundation.CFStringRef
	// KMIDIPropertyReceivesNotes is a Boolean value that indicates whether the device or entity responds to MIDI Note On messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyReceivesNotes
	KMIDIPropertyReceivesNotes string
	// KMIDIPropertyReceivesNotesRef is the borrowed native CFStringRef for [KMIDIPropertyReceivesNotes].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyReceivesNotesRef corefoundation.CFStringRef
	// KMIDIPropertyReceivesProgramChanges is a Boolean value that indicates whether the device or entity responds to MIDI Program Change messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyReceivesProgramChanges
	KMIDIPropertyReceivesProgramChanges string
	// KMIDIPropertyReceivesProgramChangesRef is the borrowed native CFStringRef for [KMIDIPropertyReceivesProgramChanges].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyReceivesProgramChangesRef corefoundation.CFStringRef
	// KMIDIPropertySingleRealtimeEntity is the 0-based index of the entity on which incoming real-time messages from the device appear to have originated.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertySingleRealtimeEntity
	KMIDIPropertySingleRealtimeEntity string
	// KMIDIPropertySingleRealtimeEntityRef is the borrowed native CFStringRef for [KMIDIPropertySingleRealtimeEntity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertySingleRealtimeEntityRef corefoundation.CFStringRef
	// KMIDIPropertySupportsGeneralMIDI is a Boolean value that indicates whether the device or entity implements the General MIDI specification.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertySupportsGeneralMIDI
	KMIDIPropertySupportsGeneralMIDI string
	// KMIDIPropertySupportsGeneralMIDIRef is the borrowed native CFStringRef for [KMIDIPropertySupportsGeneralMIDI].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertySupportsGeneralMIDIRef corefoundation.CFStringRef
	// KMIDIPropertySupportsMMC is a Boolean value that indicates whether the device or entity implements the MIDI Machine Control portion of the MIDI specification.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertySupportsMMC
	KMIDIPropertySupportsMMC string
	// KMIDIPropertySupportsMMCRef is the borrowed native CFStringRef for [KMIDIPropertySupportsMMC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertySupportsMMCRef corefoundation.CFStringRef
	// KMIDIPropertySupportsShowControl is a Boolean value that indicates whether the device implements the MIDI Show Control specification.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertySupportsShowControl
	KMIDIPropertySupportsShowControl string
	// KMIDIPropertySupportsShowControlRef is the borrowed native CFStringRef for [KMIDIPropertySupportsShowControl].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertySupportsShowControlRef corefoundation.CFStringRef
	// KMIDIPropertyTransmitChannels is the bitmap of channels on which the object transmits messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyTransmitChannels
	KMIDIPropertyTransmitChannels string
	// KMIDIPropertyTransmitChannelsRef is the borrowed native CFStringRef for [KMIDIPropertyTransmitChannels].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyTransmitChannelsRef corefoundation.CFStringRef
	// KMIDIPropertyTransmitsBankSelectLSB is a Boolean value that indicates whether the device or entity transmits MIDI bank select LSB messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyTransmitsBankSelectLSB
	KMIDIPropertyTransmitsBankSelectLSB string
	// KMIDIPropertyTransmitsBankSelectLSBRef is the borrowed native CFStringRef for [KMIDIPropertyTransmitsBankSelectLSB].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyTransmitsBankSelectLSBRef corefoundation.CFStringRef
	// KMIDIPropertyTransmitsBankSelectMSB is a Boolean value that indicates whether the device or entity transmits MIDI bank select MSB messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyTransmitsBankSelectMSB
	KMIDIPropertyTransmitsBankSelectMSB string
	// KMIDIPropertyTransmitsBankSelectMSBRef is the borrowed native CFStringRef for [KMIDIPropertyTransmitsBankSelectMSB].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyTransmitsBankSelectMSBRef corefoundation.CFStringRef
	// KMIDIPropertyTransmitsClock is a Boolean value that indicates whether the device or entity transmits MIDI beat clock messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyTransmitsClock
	KMIDIPropertyTransmitsClock string
	// KMIDIPropertyTransmitsClockRef is the borrowed native CFStringRef for [KMIDIPropertyTransmitsClock].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyTransmitsClockRef corefoundation.CFStringRef
	// KMIDIPropertyTransmitsMTC is a Boolean value that indicates whether the device or entity transmits MIDI Time Code messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyTransmitsMTC
	KMIDIPropertyTransmitsMTC string
	// KMIDIPropertyTransmitsMTCRef is the borrowed native CFStringRef for [KMIDIPropertyTransmitsMTC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyTransmitsMTCRef corefoundation.CFStringRef
	// KMIDIPropertyTransmitsNotes is a Boolean value that indicates whether the device or entity transmits MIDI note messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyTransmitsNotes
	KMIDIPropertyTransmitsNotes string
	// KMIDIPropertyTransmitsNotesRef is the borrowed native CFStringRef for [KMIDIPropertyTransmitsNotes].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyTransmitsNotesRef corefoundation.CFStringRef
	// KMIDIPropertyTransmitsProgramChanges is a Boolean value that indicates whether the device or entity transmits MIDI Program Change messages.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyTransmitsProgramChanges
	KMIDIPropertyTransmitsProgramChanges string
	// KMIDIPropertyTransmitsProgramChangesRef is the borrowed native CFStringRef for [KMIDIPropertyTransmitsProgramChanges].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyTransmitsProgramChangesRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyUMPActiveGroupBitmap
	KMIDIPropertyUMPActiveGroupBitmap string
	// KMIDIPropertyUMPActiveGroupBitmapRef is the borrowed native CFStringRef for [KMIDIPropertyUMPActiveGroupBitmap].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyUMPActiveGroupBitmapRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyUMPCanTransmitGroupless
	KMIDIPropertyUMPCanTransmitGroupless string
	// KMIDIPropertyUMPCanTransmitGrouplessRef is the borrowed native CFStringRef for [KMIDIPropertyUMPCanTransmitGroupless].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyUMPCanTransmitGrouplessRef corefoundation.CFStringRef
	// KMIDIPropertyUMPEnabled is kMIDIPropertyUMPEnabled.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyUMPEnabled
	KMIDIPropertyUMPEnabled string
	// KMIDIPropertyUMPEnabledRef is the borrowed native CFStringRef for [KMIDIPropertyUMPEnabled].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyUMPEnabledRef corefoundation.CFStringRef
	// KMIDIPropertyUniqueID is the unique identifier of a device, entity, or, endpoint.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyUniqueID
	KMIDIPropertyUniqueID string
	// KMIDIPropertyUniqueIDRef is the borrowed native CFStringRef for [KMIDIPropertyUniqueID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyUniqueIDRef corefoundation.CFStringRef
	// KMIDIPropertyUserPatchNameFile is an alias to the device’s current user patch name file.
	//
	// Deprecated: Deprecated since macOS 10.2. Use [kMIDIPropertyNameConfiguration](<https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyNameConfiguration>) instead.
	//
	// See: https://developer.apple.com/documentation/CoreMIDI/kMIDIPropertyUserPatchNameFile
	KMIDIPropertyUserPatchNameFile string
	// KMIDIPropertyUserPatchNameFileRef is the borrowed native CFStringRef for [KMIDIPropertyUserPatchNameFile].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KMIDIPropertyUserPatchNameFileRef corefoundation.CFStringRef
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDICIDeviceObjectKey"); err == nil && ptr != 0 {
		MIDICIDeviceObjectKey = objc.ValueAt[MIDICIDeviceManagerDictionaryKey](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDICIDeviceWasAddedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				MIDICIDeviceWasAddedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDICIDeviceWasRemovedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				MIDICIDeviceWasRemovedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDICIProfileObjectKey"); err == nil && ptr != 0 {
		MIDICIProfileObjectKey = objc.ValueAt[MIDICIDeviceManagerDictionaryKey](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDICIProfileWasRemovedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				MIDICIProfileWasRemovedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDICIProfileWasUpdatedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				MIDICIProfileWasUpdatedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDINetworkBonjourServiceType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				MIDINetworkBonjourServiceType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDINetworkNotificationContactsDidChange"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				MIDINetworkNotificationContactsDidChange = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDINetworkNotificationSessionDidChange"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				MIDINetworkNotificationSessionDidChange = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDIUMPEndpointWasAddedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				MIDIUMPEndpointWasAddedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDIUMPEndpointWasRemovedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				MIDIUMPEndpointWasRemovedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDIUMPEndpointWasUpdatedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				MIDIUMPEndpointWasUpdatedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "MIDIUMPFunctionBlockWasUpdatedNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				MIDIUMPFunctionBlockWasUpdatedNotification = foundation.NSNotificationName(objc.GoString(cstr))
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIDriverPropertyUsesSerial"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIDriverPropertyUsesSerialRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIDriverPropertyUsesSerial = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyAdvanceScheduleTimeMuSec"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyAdvanceScheduleTimeMuSecRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyAdvanceScheduleTimeMuSec = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyAssociatedEndpoint"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyAssociatedEndpointRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyAssociatedEndpoint = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyCanRoute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyCanRouteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyCanRoute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyConnectionUniqueID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyConnectionUniqueIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyConnectionUniqueID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyDeviceID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyDeviceIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyDeviceID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyDisplayName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyDisplayNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyDisplayName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyDriverDeviceEditorApp"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyDriverDeviceEditorAppRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyDriverDeviceEditorApp = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyDriverOwner"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyDriverOwnerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyDriverOwner = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyDriverVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyDriverVersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyDriverVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyFactoryPatchNameFile"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyFactoryPatchNameFileRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyFactoryPatchNameFile = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyImage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyImageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyImage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyIsBroadcast"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyIsBroadcastRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyIsBroadcast = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyIsDrumMachine"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyIsDrumMachineRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyIsDrumMachine = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyIsEffectUnit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyIsEffectUnitRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyIsEffectUnit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyIsEmbeddedEntity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyIsEmbeddedEntityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyIsEmbeddedEntity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyIsMixer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyIsMixerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyIsMixer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyIsSampler"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyIsSamplerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyIsSampler = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyManufacturer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyManufacturerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyManufacturer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyMaxReceiveChannels"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyMaxReceiveChannelsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyMaxReceiveChannels = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyMaxSysExSpeed"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyMaxSysExSpeedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyMaxSysExSpeed = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyMaxTransmitChannels"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyMaxTransmitChannelsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyMaxTransmitChannels = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyModel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyModelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyModel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyNameConfiguration"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyNameConfigurationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyNameConfiguration = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyNameConfigurationDictionary"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyNameConfigurationDictionaryRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyNameConfigurationDictionary = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyOffline"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyOfflineRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyOffline = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyPanDisruptsStereo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyPanDisruptsStereoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyPanDisruptsStereo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyPrivate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyPrivateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyPrivate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyProtocolID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyProtocolIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyProtocolID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyReceiveChannels"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyReceiveChannelsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyReceiveChannels = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyReceivesBankSelectLSB"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyReceivesBankSelectLSBRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyReceivesBankSelectLSB = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyReceivesBankSelectMSB"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyReceivesBankSelectMSBRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyReceivesBankSelectMSB = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyReceivesClock"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyReceivesClockRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyReceivesClock = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyReceivesMTC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyReceivesMTCRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyReceivesMTC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyReceivesNotes"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyReceivesNotesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyReceivesNotes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyReceivesProgramChanges"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyReceivesProgramChangesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyReceivesProgramChanges = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertySingleRealtimeEntity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertySingleRealtimeEntityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertySingleRealtimeEntity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertySupportsGeneralMIDI"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertySupportsGeneralMIDIRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertySupportsGeneralMIDI = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertySupportsMMC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertySupportsMMCRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertySupportsMMC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertySupportsShowControl"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertySupportsShowControlRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertySupportsShowControl = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyTransmitChannels"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyTransmitChannelsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyTransmitChannels = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyTransmitsBankSelectLSB"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyTransmitsBankSelectLSBRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyTransmitsBankSelectLSB = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyTransmitsBankSelectMSB"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyTransmitsBankSelectMSBRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyTransmitsBankSelectMSB = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyTransmitsClock"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyTransmitsClockRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyTransmitsClock = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyTransmitsMTC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyTransmitsMTCRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyTransmitsMTC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyTransmitsNotes"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyTransmitsNotesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyTransmitsNotes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyTransmitsProgramChanges"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyTransmitsProgramChangesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyTransmitsProgramChanges = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyUMPActiveGroupBitmap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyUMPActiveGroupBitmapRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyUMPActiveGroupBitmap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyUMPCanTransmitGroupless"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyUMPCanTransmitGrouplessRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyUMPCanTransmitGroupless = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyUMPEnabled"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyUMPEnabledRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyUMPEnabled = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyUniqueID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyUniqueIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyUniqueID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kMIDIPropertyUserPatchNameFile"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KMIDIPropertyUserPatchNameFileRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KMIDIPropertyUserPatchNameFile = objc.GoString(cstr)
			}
		}
	}

}
