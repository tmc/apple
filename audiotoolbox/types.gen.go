// Code generated from Apple documentation for AudioToolbox. DO NOT EDIT.

package audiotoolbox

import (
	"unsafe"

	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coremidi"
	"github.com/tmc/apple/os"
)

// C struct types

// AUChannelInfo - The audio input and output channel capabilities for an audio unit.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUChannelInfo
type AUChannelInfo struct {
	InChannels  int16 // The number of input channels.
	OutChannels int16 // The number of output channels.

}

// AUDependentParameter - An audio unit parameter whose value can change in response to a change in its parent metaparameter.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUDependentParameter
type AUDependentParameter struct {
	MScope       AudioUnitScope
	MParameterID AudioUnitParameterID
}

// AUDistanceAttenuationData
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUDistanceAttenuationData
type AUDistanceAttenuationData struct {
	InNumberOfPairs uint32
	InDistance      float32
	OutGain         float32
	Pairs           [1]unsafe.Pointer
}

// AUHostIdentifier
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUHostIdentifier
type AUHostIdentifier struct {
	HostName    corefoundation.CFStringRef
	HostVersion AUNumVersion
}

// AUHostVersionIdentifier - The name and version of an audio unit’s host application.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUHostVersionIdentifier
type AUHostVersionIdentifier struct {
	HostName    corefoundation.CFStringRef
	HostVersion uint32
}

// AUInputSamplesInOutputCallbackStruct - The callback function and custom data for providing input-to-output sample mapping for an audio unit.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUInputSamplesInOutputCallbackStruct
type AUInputSamplesInOutputCallbackStruct struct {
	// C: AUInputSamplesInOutputCallback (void (*)(void *, const struct AudioTimeStamp *, double, double))
	InputToOutputCallback uintptr        // The callback function that provides input-to-output sample mapping for an audio unit.
	UserData              unsafe.Pointer // Custom data for input-to-output sample mapping for an audio unit.

}

// AUMIDIEvent - A structure that describes a scheduled MIDI event.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUMIDIEvent
type AUMIDIEvent struct {
	Next            *AURenderEvent    // The next event in a linked list of events.
	EventSampleTime AUEventSampleTime // The sample time at which the event is scheduled to occur.
	EventType       AURenderEventType // The type of render event. Must be [AURenderEventType.MIDI](<https://developer.apple.com/documentation/AudioToolbox/AURenderEventType/MIDI>) or [AURenderEventType.midiSysEx](<https://developer.apple.com/documentation/AudioToolbox/AURenderEventType/midiSysEx>).
	Reserved        uint8             // Reserved field. Must be `0`.
	Length          uint16            // The number of valid MIDI bytes in the data field. For most MIDI events this value is usually `1`, `2`, or `3`, but it can be longer for system-exclusive events.
	Cable           uint8             // The virtual cable number.
	Data            [3]uint8          // The bytes of the MIDI event. Running status is not used.

}

// AUMIDIEventList
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUMIDIEventList
type AUMIDIEventList struct {
	Next            *AURenderEvent
	EventSampleTime AUEventSampleTime
	EventType       AURenderEventType
	Reserved        uint8
	Cable           uint8
	EventList       coremidi.MIDIEventList
}

// AUMIDIOutputCallbackStruct - The callback function and custom data for an audio unit that provides MIDI output.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUMIDIOutputCallbackStruct
type AUMIDIOutputCallbackStruct struct {
	// C: AUMIDIOutputCallback (int (*)(void *, const struct AudioTimeStamp *, unsigned int, const struct MIDIPacketList *))
	MidiOutputCallback uintptr        // The callback function for an audio unit that provides MIDI output.
	UserData           unsafe.Pointer // Custom data for an audio unit that provides MIDI output.

}

// AUNodeInteraction - Describes the interaction between two node objects.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUNodeInteraction
type AUNodeInteraction struct {
	NodeInteractionType uint32    // The interaction type.
	NodeInteraction     [3]uint64 // A union providing information about a node interaction.

}

// AUNodeRenderCallback - A callback used to provide input to an audio unit.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUNodeRenderCallback
type AUNodeRenderCallback struct {
	DestNode        AUNode
	DestInputNumber AudioUnitElement
	Cback           AURenderCallbackStruct
}

// AUNumVersion
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUNumVersion
type AUNumVersion struct {
	NonRelRev      uint8
	Stage          uint8
	MinorAndBugRev uint8
	MajorRev       uint8
}

// AUParameterAutomationEvent
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUParameterAutomationEvent
type AUParameterAutomationEvent struct {
	HostTime  uint64
	Address   AUParameterAddress
	Value     AUValue
	EventType AUParameterAutomationEventType
	Reserved  uint64
}

// AUParameterEvent - A structure that describes a scheduled parameter event.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUParameterEvent
type AUParameterEvent struct {
	Next                     *AURenderEvent     // The next event in a linked list of events.
	EventSampleTime          AUEventSampleTime  // The sample time at which the event is scheduled to occur.
	EventType                AURenderEventType  // The type of render event. Must be [AURenderEventType.parameter](<https://developer.apple.com/documentation/AudioToolbox/AURenderEventType/parameter>) or [AURenderEventType.parameterRamp](<https://developer.apple.com/documentation/AudioToolbox/AURenderEventType/parameterRamp>).
	Reserved                 [3]uint8           // Reserved field. Must be `0`.
	RampDurationSampleFrames AUAudioFrameCount  // The ramp duration, in sample frames. Must be `0` for a non-ramped event; otherwise, must be greater than `0` for a ramped event.
	ParameterAddress         AUParameterAddress // The parameter to change.
	Value                    AUValue            // For a non-ramped event, this is the new parameter value. For a ramped event, this is the parameter value at the end of the ramp.

}

// AUParameterMIDIMapping
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUParameterMIDIMapping
type AUParameterMIDIMapping struct {
	MScope       AudioUnitScope
	MElement     AudioUnitElement
	MParameterID AudioUnitParameterID
	MFlags       AUParameterMIDIMappingFlags
	MSubRangeMin AudioUnitParameterValue
	MSubRangeMax AudioUnitParameterValue
	MStatus      uint8
	MData1       uint8
	Reserved1    uint8
	Reserved2    uint8
	Reserved3    uint32
}

// AUPreset - Used to set factory presets for an audio unit.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUPreset
type AUPreset struct {
	PresetNumber int32                      // If less than `0`, then the preset is a user preset. If greater than or equal to `0`, then this field is used to select a factory preset.
	PresetName   corefoundation.CFStringRef // If a factory preset, the name of the specified factory preset.

}

// AUPresetEvent - Describes an audio unit preset.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUPresetEvent
type AUPresetEvent struct {
	Scope   AudioUnitScope
	Element AudioUnitElement
	Preset  corefoundation.CFPropertyListRef
}

// AURecordedParameterEvent - An event recording the changing of a parameter at a particular host time.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AURecordedParameterEvent
type AURecordedParameterEvent struct {
	HostTime uint64             // The host time at which the event occurred.
	Address  AUParameterAddress // The address of the parameter whose value changed.
	Value    AUValue            // The value of the parameter at the given time.

}

// AURenderCallbackStruct - Used for registering an input callback function with an audio unit.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AURenderCallbackStruct
type AURenderCallbackStruct struct {
	// C: AURenderCallback (int (*)(void *, enum AudioUnitRenderActionFlags *, const struct AudioTimeStamp *, unsigned int, unsigned int, struct AudioBufferList *))
	InputProc       uintptr
	InputProcRefCon unsafe.Pointer
}

// AURenderEvent is a C union type.
type AURenderEvent [74]uint32

// Head returns the union interpreted as *AURenderEventHeader.
// The returned pointer aliases the receiver's memory.
func (u *AURenderEvent) Head() *AURenderEventHeader {
	return (*AURenderEventHeader)(unsafe.Pointer(u))
}

// Parameter returns the union interpreted as *AUParameterEvent.
// The returned pointer aliases the receiver's memory.
func (u *AURenderEvent) Parameter() *AUParameterEvent {
	return (*AUParameterEvent)(unsafe.Pointer(u))
}

// MIDI returns the union interpreted as *AUMIDIEvent.
// The returned pointer aliases the receiver's memory.
func (u *AURenderEvent) MIDI() *AUMIDIEvent {
	return (*AUMIDIEvent)(unsafe.Pointer(u))
}

// MIDIEventsList returns the union interpreted as *AUMIDIEventList.
// The returned pointer aliases the receiver's memory.
func (u *AURenderEvent) MIDIEventsList() *AUMIDIEventList {
	return (*AUMIDIEventList)(unsafe.Pointer(u))
}

// AURenderEventHeader - The common header for a render event.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AURenderEventHeader
type AURenderEventHeader struct {
	Next            *AURenderEvent    // The next event in a linked list of events.
	EventSampleTime AUEventSampleTime // The sample time at which the event is scheduled to occur.
	EventType       AURenderEventType // The type of the event.
	Reserved        uint8             // Reserved field. Must be `0`.

}

// AUSamplerBankPresetData
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUSamplerBankPresetData
type AUSamplerBankPresetData struct {
	BankURL  corefoundation.CFURLRef
	BankMSB  uint8
	BankLSB  uint8
	PresetID uint8
	Reserved uint8
}

// AUSamplerInstrumentData
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUSamplerInstrumentData
type AUSamplerInstrumentData struct {
	FileURL        corefoundation.CFURLRef
	InstrumentType uint8
	BankMSB        uint8
	BankLSB        uint8
	PresetID       uint8
}

// AUVoiceIOOtherAudioDuckingConfiguration - A structure that you use to configure ducking of other non-voice audio in a voice chat.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AUVoiceIOOtherAudioDuckingConfiguration
type AUVoiceIOOtherAudioDuckingConfiguration struct {
	MEnableAdvancedDucking bool                            // A Boolean value that specifies whether to enable advanced ducking.
	MDuckingLevel          AUVoiceIOOtherAudioDuckingLevel // The ducking level of other non-voice audio.

}

// AudioBalanceFade - Describes audio left/right balance and front/back fade values.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioBalanceFade
type AudioBalanceFade struct {
	MLeftRightBalance float32                            // The audio left/right balance, where -1 represents full left, 0 represents center, and +1 represents full right.
	MBackFrontFade    float32                            // The audio front/back fade, where -1 represents full rear, 0 represents center, and +1 represents full front.
	MType             AudioBalanceFadeType               // An AudioBalanceFadeType constant. max unity gain, or equal power.
	MChannelLayout    *coreaudiotypes.AudioChannelLayout // The size, in bytes, of the `mMagicCookie` parameter.

}

// AudioBytePacketTranslation - A data structure used by the [kAudioFilePropertyByteToPacket](<https://developer.apple.com/documentation/AudioToolbox/kAudioFilePropertyByteToPacket>) and [kAudioFilePropertyPacketToByte](<https://developer.apple.com/documentation/AudioToolbox/kAudioFilePropertyPacketToByte>) properties.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioBytePacketTranslation
type AudioBytePacketTranslation struct {
	MByte               int64                           // A byte number.
	MPacket             int64                           // A packet number.
	MByteOffsetInPacket uint32                          // A byte offset in a packet.
	MFlags              AudioBytePacketTranslationFlags // A translation flag value.

}

// AudioCodecMagicCookieInfo - A structure holding magic cookie information needed by some codecs.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioCodecMagicCookieInfo
type AudioCodecMagicCookieInfo struct {
	MMagicCookieSize uint32         // The size of the magic cookie.
	MMagicCookie     unsafe.Pointer // Generic constant pointer to the magic cookie.

}

// AudioCodecPrimeInfo - A structure specifying the number of leading and trailing empty frames to be inserted.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioCodecPrimeInfo
type AudioCodecPrimeInfo struct {
	LeadingFrames  uint32 // An unsigned integer specifying the number of leading empty frames.
	TrailingFrames uint32 // An unsigned integer specifying the number of trailing empty frames.

}

// AudioComponentDescription - Identifying information for an audio component.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioComponentDescription
type AudioComponentDescription struct {
	ComponentType         uint32 // A unique 4-byte code identifying the interface for the component.
	ComponentSubType      uint32 // A 4-byte code that you can use to indicate the purpose of a component. For example, you could use `lpas` or `lowp` as a mnemonic indication that an audio unit is a low-pass filter.
	ComponentManufacturer uint32 // The unique vendor identifier, registered with Apple, for the audio component.
	ComponentFlags        uint32 // Set this value to zero.
	ComponentFlagsMask    uint32 // Set this value to zero.

}

// AudioComponentPlugInInterface
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioComponentPlugInInterface
type AudioComponentPlugInInterface struct {
	// C: int (*)(void *, struct ComponentInstanceRecord *)
	Open uintptr
	// C: int (*)(void *)
	Close uintptr
	// C: int (*(*)(short))(void *, ...)
	Lookup   uintptr
	Reserved unsafe.Pointer
}

// AudioConverterPrimeInfo - Specifies priming information for an audio converter.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioConverterPrimeInfo
type AudioConverterPrimeInfo struct {
	LeadingFrames  uint32 // The number of leading frames of input audio data required for the converter to perform high-quality conversion.
	TrailingFrames uint32 // The number of trailing frames of input audio data required by the converter to perform high-quality conversion. Trailing frames follow, in time, the expected final input frame. Your application should be prepared to provide this number of additional input frames except when using the `kConverterPrimeMethod_None` value for the `kAudioConverterPrimeMethod` property. If no additional frames are available in the input stream (because, for example, the desired end frame is at the end of an audio file), then the audio converter synthesizes a sufficient number of silent (`0`-valued) trailing frames.

}

// AudioFileFDFTable
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioFileFDFTable
type AudioFileFDFTable struct {
	MComponentStorage unsafe.Pointer
	// C: ReadBytesFDF (int (*)(void *, unsigned char, long long, unsigned int *, void *))
	MReadBytesFDF uintptr
	// C: WriteBytesFDF (int (*)(void *, unsigned char, long long, unsigned int *, const void *))
	MWriteBytesFDF uintptr
	// C: ReadPacketsFDF (int (*)(void *, unsigned char, unsigned int *, struct AudioStreamPacketDescription *, long long, unsigned int *, void *))
	MReadPacketsFDF uintptr
	// C: WritePacketsFDF (int (*)(void *, unsigned char, unsigned int, const struct AudioStreamPacketDescription *, long long, unsigned int *, const void *))
	MWritePacketsFDF uintptr
	// C: GetPropertyInfoFDF (int (*)(void *, unsigned int, unsigned int *, unsigned int *))
	MGetPropertyInfoFDF uintptr
	// C: GetPropertyFDF (int (*)(void *, unsigned int, unsigned int *, void *))
	MGetPropertyFDF uintptr
	// C: SetPropertyFDF (int (*)(void *, unsigned int, unsigned int, const void *))
	MSetPropertyFDF uintptr
	// C: CountUserDataFDF (int (*)(void *, unsigned int, unsigned int *))
	MCountUserDataFDF uintptr
	// C: GetUserDataSizeFDF (int (*)(void *, unsigned int, unsigned int, unsigned int *))
	MGetUserDataSizeFDF uintptr
	// C: GetUserDataFDF (int (*)(void *, unsigned int, unsigned int, unsigned int *, void *))
	MGetUserDataFDF uintptr
	// C: SetUserDataFDF (int (*)(void *, unsigned int, unsigned int, unsigned int, const void *))
	MSetUserDataFDF uintptr
}

// AudioFileFDFTableExtended
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioFileFDFTableExtended
type AudioFileFDFTableExtended struct {
	MComponentStorage unsafe.Pointer
	// C: ReadBytesFDF (int (*)(void *, unsigned char, long long, unsigned int *, void *))
	MReadBytesFDF uintptr
	// C: WriteBytesFDF (int (*)(void *, unsigned char, long long, unsigned int *, const void *))
	MWriteBytesFDF uintptr
	// C: ReadPacketsFDF (int (*)(void *, unsigned char, unsigned int *, struct AudioStreamPacketDescription *, long long, unsigned int *, void *))
	MReadPacketsFDF uintptr
	// C: WritePacketsFDF (int (*)(void *, unsigned char, unsigned int, const struct AudioStreamPacketDescription *, long long, unsigned int *, const void *))
	MWritePacketsFDF uintptr
	// C: GetPropertyInfoFDF (int (*)(void *, unsigned int, unsigned int *, unsigned int *))
	MGetPropertyInfoFDF uintptr
	// C: GetPropertyFDF (int (*)(void *, unsigned int, unsigned int *, void *))
	MGetPropertyFDF uintptr
	// C: SetPropertyFDF (int (*)(void *, unsigned int, unsigned int, const void *))
	MSetPropertyFDF uintptr
	// C: CountUserDataFDF (int (*)(void *, unsigned int, unsigned int *))
	MCountUserDataFDF uintptr
	// C: GetUserDataSizeFDF (int (*)(void *, unsigned int, unsigned int, unsigned int *))
	MGetUserDataSizeFDF uintptr
	// C: GetUserDataFDF (int (*)(void *, unsigned int, unsigned int, unsigned int *, void *))
	MGetUserDataFDF uintptr
	// C: SetUserDataFDF (int (*)(void *, unsigned int, unsigned int, unsigned int, const void *))
	MSetUserDataFDF uintptr
	// C: ReadPacketDataFDF (int (*)(void *, unsigned char, unsigned int *, struct AudioStreamPacketDescription *, long long, unsigned int *, void *))
	MReadPacketDataFDF uintptr
}

// AudioFileMarker - Annotates a position in an audio file.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioFileMarker
type AudioFileMarker struct {
	MFramePosition float64                    // The frame in the file, counting from the start of the audio data.
	MName          corefoundation.CFStringRef // The name of the marker.
	MMarkerID      int32                      // A unique ID for the marker.
	MSMPTETime     AudioFile_SMPTE_Time       // The SMPTE time for this marker.
	MType          uint32                     // The marker type.
	MReserved      uint16                     // A reserved field. Set to `0`.
	MChannel       uint16                     // The channel number referred to by the marker. Set to `0` if the marker applies to all channels.

}

// AudioFileMarkerList - A list of markers associated with an audio file, including their SMPTE time type, the number of markers, and the markers themselves.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioFileMarkerList
type AudioFileMarkerList struct {
	MSMPTE_TimeType uint32             // The SMPTE time type of the whole list of markers in an audio file.
	MNumberMarkers  uint32             // The number of markers in the list.
	MMarkers        [1]AudioFileMarker // An array of `mNumberMarkers` elements, each of which is an audio file marker.

}

// AudioFilePacketTableInfo - Contains information about the number of valid frames in a file and where they begin and end.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioFilePacketTableInfo
type AudioFilePacketTableInfo struct {
	MNumberValidFrames int64 // The number of valid frames in the file.
	MPrimingFrames     int32 // The number of invalid frames at the beginning of the file.
	MRemainderFrames   int32 // The number of invalid frames at the end of the file.

}

// AudioFileRegion - An audio file region specifies a segment of audio data.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioFileRegion
type AudioFileRegion struct {
	MRegionID      uint32                     // A unique ID associated with the audio file region.
	MName          corefoundation.CFStringRef // The name of the region.
	MFlags         AudioFileRegionFlags       // Audio File Services region flags.
	MNumberMarkers uint32                     // The number of markers in the array specified in the  `mMarkers` parameter.
	MMarkers       [1]AudioFileMarker         // An array of `mNumberMarkers` elements describing where the data in the region starts.

}

// AudioFileRegionList - A list of the audio file regions in a file.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioFileRegionList
type AudioFileRegionList struct {
	MSMPTE_TimeType uint32             // The SMPTE timing scheme used in the file. See Core Audio’s `CAFFile.H()` header file for the values used here. For more information, see Core Audio Overview.
	MNumberRegions  uint32             // The number of regions in the list specified in the  `mRegions` parameter.
	MRegions        [1]AudioFileRegion // A variable length array of audio file regions.

}

// AudioFileTypeAndFormatID - A specifier for the constant[kAudioFileGlobalInfo_AvailableStreamDescriptionsForFormat](<https://developer.apple.com/documentation/AudioToolbox/kAudioFileGlobalInfo_AvailableStreamDescriptionsForFormat>).
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioFileTypeAndFormatID
type AudioFileTypeAndFormatID struct {
	MFileType AudioFileTypeID // A four-character code for the file type.
	MFormatID uint32          // A four-character code for the format ID such as `kAudioFormatLinearPCM`, `kAudioFormatMPEG4AAC`, and so forth. (See the `AudioFormat.H()` header file for declarations.)

}

// AudioFile_SMPTE_Time - A data structure for describing SMPTE (Society of Motion Picture and Television Engineers) time.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioFile_SMPTE_Time
type AudioFile_SMPTE_Time struct {
	MHours                int8   // The hours.
	MMinutes              uint8  // The minutes.
	MSeconds              uint8  // The seconds.
	MFrames               uint8  // The frames.
	MSubFrameSampleOffset uint32 // The sample offset within a frame.

}

// AudioFormatInfo - A structure that specifies an audio format.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioFormatInfo
type AudioFormatInfo struct {
	MASBD            coreaudiotypes.AudioStreamBasicDescription // An [AudioStreamBasicDescription] structure.
	MMagicCookie     unsafe.Pointer                             // A pointer to the decompression information for the data described in the `mASBD` parameter.
	MMagicCookieSize uint32                                     // The size, in bytes, of the `mMagicCookie` parameter.

}

// AudioFormatListItem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreAudioTypes/AudioFormatListItem
type AudioFormatListItem struct {
	MASBD             coreaudiotypes.AudioStreamBasicDescription
	MChannelLayoutTag uint32
}

// AudioFramePacketTranslation - A structure that specifies frame and packet translations.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioFramePacketTranslation
type AudioFramePacketTranslation struct {
	MFrame               int64  // A frame number.
	MPacket              int64  // A packet number.
	MFrameOffsetInPacket uint32 // A frame offset in a packet.

}

// AudioIndependentPacketTranslation
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioIndependentPacketTranslation
type AudioIndependentPacketTranslation struct {
	MPacket                       int64
	MIndependentlyDecodablePacket int64
}

// AudioOutputUnitMIDICallbacks
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioOutputUnitMIDICallbacks
type AudioOutputUnitMIDICallbacks struct {
	UserData unsafe.Pointer
	// C: void (*)(void *, unsigned int, unsigned int, unsigned int, unsigned int)
	MIDIEventProc uintptr
	// C: void (*)(void *, const unsigned char *, unsigned int)
	MIDISysExProc uintptr
}

// AudioOutputUnitStartAtTimeParams - A timestamp for scheduled starting of an I/O audio unit.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioOutputUnitStartAtTimeParams
type AudioOutputUnitStartAtTimeParams struct {
	MTimestamp coreaudiotypes.AudioTimeStamp
	MFlags     uint32
}

// AudioPacketDependencyInfoTranslation
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioPacketDependencyInfoTranslation
type AudioPacketDependencyInfoTranslation struct {
	MPacket                   int64
	MIsIndependentlyDecodable uint32
	MNumberPrerollPackets     uint32
}

// AudioPacketRangeByteCountTranslation
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioPacketRangeByteCountTranslation
type AudioPacketRangeByteCountTranslation struct {
	MPacket              int64
	MPacketCount         int64
	MByteCountUpperBound int64
}

// AudioPacketRollDistanceTranslation
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioPacketRollDistanceTranslation
type AudioPacketRollDistanceTranslation struct {
	MPacket       int64
	MRollDistance int64
}

// AudioPanningInfo - Audio panning information.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioPanningInfo
type AudioPanningInfo struct {
	MPanningMode      AudioPanningMode                   // The mode to use for panning.
	MCoordinateFlags  uint32                             // For the available coordinate flags, see Channel Coordinate Flags.
	MCoordinates      [3]float32                         // For the available coordinate index constants, see Channel Coordinate Index Constants.
	MGainScale        float32                            // A multiplier for audio panning values, typically representing a volume value in the range from 0 to 1. A value of 1 results in audio panning at unity gain. A value of 0 silences all channels.
	MOutputChannelMap *coreaudiotypes.AudioChannelLayout // The channel map used to determine channel volumes for the audio panning.

}

// AudioQueueBuffer - Defines an audio queue buffer.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioQueueBuffer
type AudioQueueBuffer struct {
	MAudioDataBytesCapacity    uint32                                       // The size of the audio queue buffer, in bytes. This size is set when a buffer is allocated and cannot be changed.
	MAudioData                 unsafe.Pointer                               // The audio data owned the audio queue buffer. The buffer address cannot be changed.
	MAudioDataByteSize         uint32                                       // The number of bytes of valid audio data in the audio queue buffer’s `mAudioData` field, initially set to `0`. Your callback must set this value for a playback audio queue; for recording, the recording audio queue sets the value.
	MUserData                  unsafe.Pointer                               // The custom data structure you specify, for use by your callback function, when creating a recording or playback audio queue.
	MPacketDescriptionCapacity uint32                                       // The maximum number of packet descriptions that can be stored in the `mPacketDescriptions` field.
	MPacketDescriptions        *coreaudiotypes.AudioStreamPacketDescription // An array of [AudioStreamPacketDescription] structures for the buffer.
	MPacketDescriptionCount    uint32                                       // The number of valid packet descriptions in the buffer. You set this value when providing buffers for playback. The audio queue sets this value when returning buffers from a recording queue.

}

// AudioQueueChannelAssignment
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioQueueChannelAssignment
type AudioQueueChannelAssignment struct {
	MDeviceUID     corefoundation.CFStringRef
	MChannelNumber uint32
}

// AudioQueueLevelMeterState - Specifies the current level metering information for one channel of an audio queue.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioQueueLevelMeterState
type AudioQueueLevelMeterState struct {
	MAveragePower float32 // The audio channel’s average RMS power.
	MPeakPower    float32 // The audio channel’s peak RMS power.

}

// AudioQueueParameterEvent - Specifies an audio queue parameter and associated value.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioQueueParameterEvent
type AudioQueueParameterEvent struct {
	MID    AudioQueueParameterID    // The parameter.
	MValue AudioQueueParameterValue // The value of the specified parameter.

}

// AudioUnitCocoaViewInfo - The name and number of custom Cocoa views for an audio unit.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitCocoaViewInfo
type AudioUnitCocoaViewInfo struct {
	MCocoaAUViewBundleLocation corefoundation.CFURLRef
	MCocoaAUViewClass          [1]corefoundation.CFStringRef
}

// AudioUnitConnection - An audio unit source-to-destination connection specification.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitConnection
type AudioUnitConnection struct {
	SourceAudioUnit    AudioUnit // The audio unit that is serves as the source in the connection.
	SourceOutputNumber uint32    // The source audio unit’s output element to be used in the connection.
	DestInputNumber    uint32    // The destination audio unit’s input element to be used in the connection.

}

// AudioUnitEvent
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitEvent
type AudioUnitEvent struct {
	MEventType AudioUnitEventType
	MArgument  [3]uint64
}

// AudioUnitExternalBuffer - Allows an audio unit host application to tell an audio unit to use a specified buffer for its input callback.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitExternalBuffer
type AudioUnitExternalBuffer struct {
	Buffer *uint8
	Size   uint32
}

// AudioUnitFrequencyResponseBin - An audio unit’s audio level at a particular frequency.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitFrequencyResponseBin
type AudioUnitFrequencyResponseBin struct {
	MFrequency float64
	MMagnitude float64
}

// AudioUnitMIDIControlMapping
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitMIDIControlMapping
type AudioUnitMIDIControlMapping struct {
	MidiNRPN    uint16
	MidiControl uint8
	Scope       uint8
	Element     AudioUnitElement
	Parameter   AudioUnitParameterID
}

// AudioUnitMeterClipping - Audio clipping that has occurred in a mixer unit.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitMeterClipping
type AudioUnitMeterClipping struct {
	PeakValueSinceLastCall float32 // The maximum value seen on the channel since the last time the property was retrieved.
	SawInfinity            bool    // [TRUE] if there was an infinite value on this channel since the last time the property was retrieved.
	SawNotANumber          bool    // [TRUE] if there was a floating point “not a number” value on this channel since the last time the property was retrieved.

}

// AudioUnitNodeConnection - A connection between two node objects in an audio processing graph.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitNodeConnection
type AudioUnitNodeConnection struct {
	SourceNode         AUNode
	SourceOutputNumber uint32
	DestNode           AUNode
	DestInputNumber    uint32
}

// AudioUnitOtherPluginDesc
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitOtherPluginDesc
type AudioUnitOtherPluginDesc struct {
	Format uint32
	Plugin coreaudiotypes.AudioClassDescription
}

// AudioUnitParameter - An adjustable audio unit attribute such as volume, pitch, or filter cutoff frequency.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitParameter
type AudioUnitParameter struct {
	MAudioUnit   AudioUnit            // The audio unit instance that the parameter applies to.
	MParameterID AudioUnitParameterID // The audio unit parameter identifier.
	MScope       AudioUnitScope       // The audio unit scope for the parameter.
	MElement     AudioUnitElement     // The audio unit element for the parameter.

}

// AudioUnitParameterEvent - A scheduled change to an audio unit parameter’s value.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitParameterEvent
type AudioUnitParameterEvent struct {
	Scope       AudioUnitScope       // The scope for this parameter event.
	Element     AudioUnitElement     // The element for this parameter event.
	Parameter   AudioUnitParameterID // An identifier for this parameter event.
	EventType   AUParameterEventType // The type for this parameter event.
	EventValues [4]uint32            // The values for this parameter event.
	Immediate   unsafe.Pointer
	Ramp        unsafe.Pointer
}

// AudioUnitParameterHistoryInfo - The suggested update rate and history duration for parameters which have the [flag_PlotHistory](<https://developer.apple.com/documentation/AudioToolbox/AudioUnitParameterOptions/flag_PlotHistory>) flag set.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitParameterHistoryInfo
type AudioUnitParameterHistoryInfo struct {
	UpdatesPerSecond         float32
	HistoryDurationInSeconds float32
}

// AudioUnitParameterInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitParameterInfo
type AudioUnitParameterInfo struct {
	Name         [52]int8                   // Must be set to `0`.
	UnitName     corefoundation.CFStringRef // If `kAudioUnitParameterUnit_CustomUnit` is set, this field must contain a valid [CFString] object. Only valid if `kAudioUnitParameterUnit_CustomUnit` is set.
	ClumpID      uint32                     // Only valid if `kAudioUnitParameterFlag_HasClump` is set.
	CfNameString corefoundation.CFStringRef // Only valid if `kAudioUnitParameterFlag_HasCFNameString` is set.
	Unit         AudioUnitParameterUnit     // If the `unit` field contains a value not in the [AudioUnitParameterUnit] enumeration, then assume the unit type is `kAudioUnitParameterUnit_Generic`.
	MinValue     AudioUnitParameterValue
	MaxValue     AudioUnitParameterValue
	DefaultValue AudioUnitParameterValue
	Flags        AudioUnitParameterOptions // The host should check for this flag and, if present, release the parameter name when it is finished with it.

}

// AudioUnitParameterNameInfo - A short version of the name for an audio unit parameter.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitParameterNameInfo
type AudioUnitParameterNameInfo struct {
	InID            AudioUnitParameterID       // The identifier for the audio unit parameter.
	InDesiredLength int32                      // When setting an audio unit property that uses this data structure for its value, the maximum length that you are specifying for the audio unit parameter name.
	OutName         corefoundation.CFStringRef // When getting an audio unit property that uses this data structure for its value, the short version of the parameter name provided by the audio unit. The host application then owns the string and is responsible for releasing it.

}

// AudioUnitParameterStringFromValue - A string representation of a parameter’s value.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitParameterStringFromValue
type AudioUnitParameterStringFromValue struct {
	InParamID AudioUnitParameterID
	InValue   *AudioUnitParameterValue
	OutString corefoundation.CFStringRef
}

// AudioUnitParameterValueFromString - A parameter’s value based on a string representation of the value.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitParameterValueFromString
type AudioUnitParameterValueFromString struct {
	InParamID AudioUnitParameterID
	InString  corefoundation.CFStringRef
	OutValue  AudioUnitParameterValue
}

// AudioUnitParameterValueName
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitParameterValueName
type AudioUnitParameterValueName struct {
	InParamID AudioUnitParameterID
	InValue   *float32
	OutName   corefoundation.CFStringRef
}

// AudioUnitParameterValueTranslation
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitParameterValueTranslation
type AudioUnitParameterValueTranslation struct {
	OtherDesc    AudioUnitOtherPluginDesc
	OtherParamID uint32
	OtherValue   float32
	AuParamID    AudioUnitParameterID
	AuValue      AudioUnitParameterValue
}

// AudioUnitPresetMAS_SettingData
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitPresetMAS_SettingData
type AudioUnitPresetMAS_SettingData struct {
	IsStockSetting uint32
	SettingID      uint32
	DataLen        uint32
	Data           [1]uint8
}

// AudioUnitPresetMAS_Settings
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitPresetMAS_Settings
type AudioUnitPresetMAS_Settings struct {
	ManufacturerID   uint32
	EffectID         uint32
	VariantID        uint32
	SettingsVersion  uint32
	NumberOfSettings uint32
	Settings         [1]AudioUnitPresetMAS_SettingData
}

// AudioUnitProperty - A key-value pair that declares an attribute or behavior for an audio unit.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitProperty
type AudioUnitProperty struct {
	MAudioUnit  AudioUnit           // The audio unit instance that the parameter applies to.
	MPropertyID AudioUnitPropertyID // The audio unit property identifier.
	MScope      AudioUnitScope      // The audio unit scope for the property.
	MElement    AudioUnitElement    // The audio unit element for the property.

}

// AudioUnitRenderContext - A structure that contains thread context information for a real-time rendering operation.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/AudioUnitRenderContext
type AudioUnitRenderContext struct {
	Workgroup os.Os_workgroup_t // The workgroup that manages the rendering threads of the audio unit.
	Reserved  [6]uint32         // System-specific information.

}

// CABarBeatTime
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CABarBeatTime
type CABarBeatTime struct {
	Bar            int32
	Beat           uint16
	Subbeat        uint16
	SubbeatDivisor uint16
	Reserved       uint16
}

// CAClockTime
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAClockTime
type CAClockTime struct {
	Format   CAClockTimeFormat
	Reserved uint32
	Time     [3]uint64
}

// CAFAudioDescription
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFAudioDescription
type CAFAudioDescription struct {
	MSampleRate       float64
	MFormatID         uint32
	MFormatFlags      CAFFormatFlags
	MBytesPerPacket   uint32
	MFramesPerPacket  uint32
	MChannelsPerFrame uint32
	MBitsPerChannel   uint32
}

// CAFAudioFormatListItem
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFAudioFormatListItem
type CAFAudioFormatListItem struct {
	MFormat           CAFAudioDescription
	MChannelLayoutTag uint32
}

// CAFChunkHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFChunkHeader
type CAFChunkHeader struct {
	MChunkType uint32
	MChunkSize int64
}

// CAFDataChunk
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFDataChunk
type CAFDataChunk struct {
	MEditCount uint32
	MData      [1]uint8
}

// CAFFileHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFFileHeader
type CAFFileHeader struct {
	MFileType    uint32
	MFileVersion uint16
	MFileFlags   uint16
}

// CAFInfoStrings
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFInfoStrings
type CAFInfoStrings struct {
	MNumEntries uint32
}

// CAFInstrumentChunk
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFInstrumentChunk
type CAFInstrumentChunk struct {
	MBaseNote         float32
	MMIDILowNote      uint8
	MMIDIHighNote     uint8
	MMIDILowVelocity  uint8
	MMIDIHighVelocity uint8
	MdBGain           float32
	MStartRegionID    uint32
	MSustainRegionID  uint32
	MReleaseRegionID  uint32
	MInstrumentID     uint32
}

// CAFMarker
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFMarker
type CAFMarker struct {
	MType          uint32
	MFramePosition float64
	MMarkerID      uint32
	MSMPTETime     CAF_SMPTE_Time
	MChannel       uint32
}

// CAFMarkerChunk
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFMarkerChunk
type CAFMarkerChunk struct {
	MSMPTE_TimeType uint32
	MNumberMarkers  uint32
	MMarkers        [1]CAFMarker
}

// CAFOverviewChunk
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFOverviewChunk
type CAFOverviewChunk struct {
	MEditCount             uint32
	MNumFramesPerOVWSample uint32
	MData                  [1]CAFOverviewSample
}

// CAFOverviewSample
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFOverviewSample
type CAFOverviewSample struct {
	MMinValue int16
	MMaxValue int16
}

// CAFPacketTableHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFPacketTableHeader
type CAFPacketTableHeader struct {
	MNumberPackets      int64
	MNumberValidFrames  int64
	MPrimingFrames      int32
	MRemainderFrames    int32
	MPacketDescriptions [1]uint8
}

// CAFPeakChunk
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFPeakChunk
type CAFPeakChunk struct {
	MEditCount uint32
	MPeaks     [1]CAFPositionPeak
}

// CAFPositionPeak
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFPositionPeak
type CAFPositionPeak struct {
	MValue       float32
	MFrameNumber uint64
}

// CAFRegion
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFRegion
type CAFRegion struct {
	MRegionID      uint32
	MFlags         CAFRegionFlags
	MNumberMarkers uint32
	MMarkers       [1]CAFMarker
}

// CAFRegionChunk
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFRegionChunk
type CAFRegionChunk struct {
	MSMPTE_TimeType uint32
	MNumberRegions  uint32
	MRegions        [1]CAFRegion
}

// CAFStringID
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFStringID
type CAFStringID struct {
	MStringID              uint32
	MStringStartByteOffset int64
}

// CAFStrings
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFStrings
type CAFStrings struct {
	MNumEntries uint32
	MStringsIDs [1]CAFStringID
}

// CAFUMIDChunk
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAFUMIDChunk
type CAFUMIDChunk struct {
	MBytes [64]uint8
}

// CAF_SMPTE_Time
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAF_SMPTE_Time
type CAF_SMPTE_Time struct {
	MHours                int8
	MMinutes              int8
	MSeconds              int8
	MFrames               int8
	MSubFrameSampleOffset uint32
}

// CAF_UUID_ChunkHeader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAF_UUID_ChunkHeader
type CAF_UUID_ChunkHeader struct {
	MHeader CAFChunkHeader
	MUUID   [16]uint8
}

// CAMeterTrackEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CAMeterTrackEntry
type CAMeterTrackEntry struct {
	Beats      CAClockBeats
	MeterNumer uint16
	MeterDenom uint16
}

// CATempoMapEntry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/CATempoMapEntry
type CATempoMapEntry struct {
	Beats    CAClockBeats
	TempoBPM CAClockTempo
}

// ExtendedAudioFormatInfo - A specifier for the [kAudioFormatProperty_FormatList](<https://developer.apple.com/documentation/AudioToolbox/kAudioFormatProperty_FormatList>) property, including the codec to use.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/ExtendedAudioFormatInfo
type ExtendedAudioFormatInfo struct {
	MASBD             coreaudiotypes.AudioStreamBasicDescription // A format specification for an audio stream.
	MMagicCookie      unsafe.Pointer                             // Decompression information for the audio data format specified in the `mASBD` field.
	MMagicCookieSize  uint32                                     // The size, in bytes, of the `mMagicCookie` field.
	MClassDescription coreaudiotypes.AudioClassDescription       // A structure that describes an audio codec.

}

// ExtendedControlEvent
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/ExtendedControlEvent
type ExtendedControlEvent struct {
	GroupID   MusicDeviceGroupID
	ControlID AudioUnitParameterID
	Value     AudioUnitParameterValue
}

// ExtendedNoteOnEvent - Describes a note-on event with extended parameters.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/ExtendedNoteOnEvent
type ExtendedNoteOnEvent struct {
	InstrumentID   MusicDeviceInstrumentID
	GroupID        MusicDeviceGroupID
	Duration       float32
	ExtendedParams MusicDeviceNoteParams
}

// ExtendedTempoEvent - Describes a music track tempo in beats-per-minute.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/ExtendedTempoEvent
type ExtendedTempoEvent struct {
	Bpm float64 // The number of beats-per-minute.

}

// HostCallbackInfo - The time- and transport-related callback functions for an audio unit.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/HostCallbackInfo
type HostCallbackInfo struct {
	HostUserData unsafe.Pointer // Custom data specified by your application. May be [NULL].
	// C: HostCallback_GetBeatAndTempo (int (*)(void *, double *, double *))
	BeatAndTempoProc uintptr // Your callback function that provides beat and tempo information to an audio unit. May be [NULL].
	// C: HostCallback_GetMusicalTimeLocation (int (*)(void *, unsigned int *, float *, unsigned int *, double *))
	MusicalTimeLocationProc uintptr // Your callback function that provides musical timeline information to an audio unit. May be [NULL].
	// C: HostCallback_GetTransportState (int (*)(void *, unsigned char *, unsigned char *, double *, unsigned char *, double *, double *))
	TransportStateProc uintptr // Your callback function that provides audio transport state information (play, rewind, and so on) to an audio unit. May be [NULL].
	// C: HostCallback_GetTransportState2 (int (*)(void *, unsigned char *, unsigned char *, unsigned char *, double *, unsigned char *, double *, double *))
	TransportStateProc2 uintptr
}

// MIDIChannelMessage - Describes a MIDI channel message.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/MIDIChannelMessage
type MIDIChannelMessage struct {
	Status   uint8 // Data specific to the channel message.
	Data1    uint8
	Data2    uint8
	Reserved uint8
}

// MIDIMetaEvent - Describes a MIDI metaevent such as lyric text, time signature, and so on.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/MIDIMetaEvent
type MIDIMetaEvent struct {
	MetaEventType uint8 // An integer that designates one of the types of MIDI metaevents.
	Unused1       uint8
	Unused2       uint8
	Unused3       uint8
	DataLength    uint32
	Data          [1]uint8
}

// MIDINoteMessage - Describes a MIDI note.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/MIDINoteMessage
type MIDINoteMessage struct {
	Channel         uint8   // The MIDI channel to play the note on.
	Note            uint8   // The note to play.
	Velocity        uint8   // The key-press velocity for the note.
	ReleaseVelocity uint8   // The key-release velocity for the note. Use 0 if you don’t want to specify a particular value.
	Duration        float32 // The duration for the note.

}

// MIDIRawData - Describes a MIDI system-exclusive (SysEx) message.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/MIDIRawData
type MIDIRawData struct {
	Length uint32
	Data   [1]uint8
}

// MixerDistanceParams
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/MixerDistanceParams
type MixerDistanceParams struct {
	MReferenceDistance float32
	MMaxDistance       float32
	MMaxAttenuation    float32
}

// MusicDeviceNoteParams
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/MusicDeviceNoteParams
type MusicDeviceNoteParams struct {
	ArgCount  uint32
	MPitch    float32
	MVelocity float32
	MControls [1]NoteParamsControlValue
}

// MusicDeviceStdNoteParams
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/MusicDeviceStdNoteParams
type MusicDeviceStdNoteParams struct {
	ArgCount  uint32
	MPitch    float32
	MVelocity float32
}

// MusicEventUserData - Describes a user-defined event.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/MusicEventUserData
type MusicEventUserData struct {
	Length uint32   // The size, in bytes, of the user data.
	Data   [1]uint8 // User-defined data.

}

// MusicTrackLoopInfo - Supports control of the looping behavior of a music track.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/MusicTrackLoopInfo
type MusicTrackLoopInfo struct {
	LoopDuration  MusicTimeStamp // The point in a music track, measured in beats from the end of the music track, at which to begin playback during looped playback.
	NumberOfLoops int32          // The number of times to play the designated portion of the music track.

}

// NoteParamsControlValue
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/NoteParamsControlValue
type NoteParamsControlValue struct {
	MID    AudioUnitParameterID
	MValue AudioUnitParameterValue
}

// ParameterEvent - Describes an audio unit parameter automation event.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/ParameterEvent
type ParameterEvent struct {
	ParameterID AudioUnitParameterID
	Scope       AudioUnitScope
	Element     AudioUnitElement
	Value       AudioUnitParameterValue
}

// ScheduledAudioFileRegion
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/ScheduledAudioFileRegion
type ScheduledAudioFileRegion struct {
	MTimeStamp coreaudiotypes.AudioTimeStamp
	// C: ScheduledAudioFileRegionCompletionProc (void (*)(void *, struct ScheduledAudioFileRegion *, int))
	MCompletionProc         uintptr // may be [NULL]
	MCompletionProcUserData unsafe.Pointer
	MAudioFile              *string // Must be a valid and already-open audio file object (of type [AudioFileID]), as declared in `AudioToolbox/AudioFile.h`.
	MLoopCount              uint32  // `0` = do not loop
	MStartFrame             int64   // The frame offset into the file.
	MFramesToPlay           uint32  // The number of frames to play.

}

// ScheduledAudioSlice
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/AudioToolbox/ScheduledAudioSlice
type ScheduledAudioSlice struct {
	MTimeStamp coreaudiotypes.AudioTimeStamp
	// C: ScheduledAudioSliceCompletionProc (void (*)(void *, struct ScheduledAudioSlice *))
	MCompletionProc         uintptr
	MCompletionProcUserData unsafe.Pointer
	MFlags                  AUScheduledAudioSliceFlags
	MReserved               uint32
	MReserved2              unsafe.Pointer
	MNumberFrames           uint32
	MBufferList             *coreaudiotypes.AudioBufferList
}
