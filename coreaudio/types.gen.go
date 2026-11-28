// Code generated from Apple documentation for CoreAudio. DO NOT EDIT.

package coreaudio

import (
	"unsafe"

	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/corefoundation"
)

// C struct types

// AudioDriverPlugInHostInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreAudio/AudioDriverPlugInHostInfo
type AudioDriverPlugInHostInfo struct {
	MDeviceID      AudioDeviceID
	MIOAudioDevice uint32
	MIOAudioEngine uint32
	// C: AudioDriverPlugInDevicePropertyChangedProc (int (*)(unsigned int, unsigned int, unsigned char, unsigned int))
	MDevicePropertyChangedProc uintptr
	// C: AudioDriverPlugInStreamPropertyChangedProc (int (*)(unsigned int, unsigned int, unsigned int, unsigned int))
	MStreamPropertyChangedProc uintptr
}

// AudioHardwareIOProcStreamUsage - This structure describes which streams a given AudioDeviceIOProc will use. It is used in conjunction with kAudioDevicePropertyIOProcStreamUsage.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreAudio/AudioHardwareIOProcStreamUsage
type AudioHardwareIOProcStreamUsage struct {
	MIOProc        unsafe.Pointer
	MNumberStreams uint32
	MStreamIsOn    [1]uint32
}

// AudioObjectPropertyAddress - An AudioObjectPropertyAddress collects the three parts that identify a specific property together in a struct for easy transmission.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreAudio/AudioObjectPropertyAddress
type AudioObjectPropertyAddress struct {
	MSelector AudioObjectPropertySelector
	MScope    AudioObjectPropertyScope
	MElement  AudioObjectPropertyElement
}

// AudioServerPlugInClientInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreAudio/AudioServerPlugInClientInfo
type AudioServerPlugInClientInfo struct {
	MClientID       uint32
	MProcessID      int32
	MIsNativeEndian bool
	MBundleID       corefoundation.CFStringRef
}

// AudioServerPlugInCustomPropertyInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreAudio/AudioServerPlugInCustomPropertyInfo
type AudioServerPlugInCustomPropertyInfo struct {
	MSelector          AudioObjectPropertySelector
	MPropertyDataType  uint32
	MQualifierDataType uint32
}

// AudioServerPlugInDriverInterface
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreAudio/AudioServerPlugInDriverInterface
type AudioServerPlugInDriverInterface struct {
	_reserved unsafe.Pointer
	// C: int (*)(void *, CFUUIDBytes, void **)
	QueryInterface uintptr
	// C: unsigned int (*)(void *)
	AddRef uintptr
	// C: unsigned int (*)(void *)
	Release uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, const struct AudioServerPlugInHostInterface *)
	Initialize uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, const struct __CFDictionary *, const struct AudioServerPlugInClientInfo *, unsigned int *)
	CreateDevice uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int)
	DestroyDevice uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, const struct AudioServerPlugInClientInfo *)
	AddDeviceClient uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, const struct AudioServerPlugInClientInfo *)
	RemoveDeviceClient uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, unsigned long long, void *)
	PerformDeviceConfigurationChange uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, unsigned long long, void *)
	AbortDeviceConfigurationChange uintptr
	// C: unsigned char (*)(struct AudioServerPlugInDriverInterface **, unsigned int, int, const struct AudioObjectPropertyAddress *)
	HasProperty uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, int, const struct AudioObjectPropertyAddress *, unsigned char *)
	IsPropertySettable uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, int, const struct AudioObjectPropertyAddress *, unsigned int, const void *, unsigned int *)
	GetPropertyDataSize uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, int, const struct AudioObjectPropertyAddress *, unsigned int, const void *, unsigned int, unsigned int *, void *)
	GetPropertyData uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, int, const struct AudioObjectPropertyAddress *, unsigned int, const void *, unsigned int, const void *)
	SetPropertyData uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, unsigned int)
	StartIO uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, unsigned int)
	StopIO uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, unsigned int, double *, unsigned long long *, unsigned long long *)
	GetZeroTimeStamp uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, unsigned int, unsigned int, unsigned char *, unsigned char *)
	WillDoIOOperation uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, unsigned int, unsigned int, unsigned int, const struct AudioServerPlugInIOCycleInfo *)
	BeginIOOperation uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, unsigned int, unsigned int, unsigned int, unsigned int, const struct AudioServerPlugInIOCycleInfo *, void *, void *)
	DoIOOperation uintptr
	// C: int (*)(struct AudioServerPlugInDriverInterface **, unsigned int, unsigned int, unsigned int, unsigned int, const struct AudioServerPlugInIOCycleInfo *)
	EndIOOperation uintptr
}

// AudioServerPlugInHostInterface
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreAudio/AudioServerPlugInHostInterface
type AudioServerPlugInHostInterface struct {
	// C: int (*)(const struct AudioServerPlugInHostInterface *, unsigned int, unsigned int, const struct AudioObjectPropertyAddress *)
	PropertiesChanged uintptr
	// C: int (*)(const struct AudioServerPlugInHostInterface *, const struct __CFString *, const void **)
	CopyFromStorage uintptr
	// C: int (*)(const struct AudioServerPlugInHostInterface *, const struct __CFString *, const void *)
	WriteToStorage uintptr
	// C: int (*)(const struct AudioServerPlugInHostInterface *, const struct __CFString *)
	DeleteFromStorage uintptr
	// C: int (*)(const struct AudioServerPlugInHostInterface *, unsigned int, unsigned long long, void *)
	RequestDeviceConfigurationChange uintptr
}

// AudioServerPlugInIOCycleInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreAudio/AudioServerPlugInIOCycleInfo
type AudioServerPlugInIOCycleInfo struct {
	MIOCycleCounter           uint64
	MNominalIOBufferFrameSize uint32
	MCurrentTime              coreaudiotypes.AudioTimeStamp
	MInputTime                coreaudiotypes.AudioTimeStamp
	MOutputTime               coreaudiotypes.AudioTimeStamp
	MMainHostTicksPerFrame    float64
	MDeviceHostTicksPerFrame  float64
	MMasterHostTicksPerFrame  float64
}

// AudioStreamRangedDescription - This structure allows a specific sample rate range to be associated with an AudioStreamBasicDescription that specifies its sample rate as kAudioStreamAnyRate.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/CoreAudio/AudioStreamRangedDescription
type AudioStreamRangedDescription struct {
	MFormat          coreaudiotypes.AudioStreamBasicDescription
	MSampleRateRange coreaudiotypes.AudioValueRange
}
