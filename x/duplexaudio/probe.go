//go:build darwin

package duplexaudio

import (
	"fmt"
	"unsafe"

	"github.com/tmc/apple/audiotoolbox"
	"github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/avfoundation"
	"github.com/tmc/apple/coreaudio"
	"github.com/tmc/apple/coreaudiotypes"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	appleos "github.com/tmc/apple/os"
	"github.com/tmc/apple/x/workgroup"
)

// PermissionStatus reports the macOS TCC microphone authorization state
// without triggering an interactive permission prompt.
type PermissionStatus int

const (
	PermissionNotDetermined PermissionStatus = iota
	PermissionRestricted
	PermissionDenied
	PermissionAuthorized
)

// String returns a human-readable name for s.
func (s PermissionStatus) String() string {
	switch s {
	case PermissionNotDetermined:
		return "not_determined"
	case PermissionRestricted:
		return "restricted"
	case PermissionDenied:
		return "denied"
	case PermissionAuthorized:
		return "authorized"
	default:
		return fmt.Sprintf("PermissionStatus(%d)", int(s))
	}
}

// DeviceInfo describes a CoreAudio hardware or virtual audio device.
type DeviceInfo struct {
	ID              uint32
	Name            string
	SampleRate      float64
	InputChannels   int
	OutputChannels  int
	IsDefaultInput  bool
	IsDefaultOutput bool
}

// HostCapabilities summarizes the audio hardware, permissions, and macOS
// subsystem features available on the current host.
type HostCapabilities struct {
	Devices                         []DeviceInfo
	DefaultInputID                  uint32
	DefaultOutputID                 uint32
	HasInputDevice                  bool
	HasOutputDevice                 bool
	MicPermission                   PermissionStatus
	VoiceProcessingIOAvailable      bool
	AVAudioVoiceProcessingAvailable bool
	SystemTapAvailable              bool
	ActiveSystemTaps                int
	DeviceWorkgroupAvailable        bool
	WorkgroupAvailable              bool
	MaxParallelThreads              int
}

// Probe inspects host CoreAudio devices, microphone TCC status,
// VoiceProcessingIO availability, CATapDescription support, and x/workgroup
// support. Probe is strictly read-only and never blocks on TCC prompts.
func Probe() HostCapabilities {
	var caps HostCapabilities

	caps.DefaultInputID = defaultAudioDevice(uint32(coreaudio.KAudioHardwarePropertyDefaultInputDevice))
	caps.DefaultOutputID = defaultAudioDevice(uint32(coreaudio.KAudioHardwarePropertyDefaultOutputDevice))
	caps.Devices = listAudioDevices(caps.DefaultInputID, caps.DefaultOutputID)
	for _, d := range caps.Devices {
		if d.InputChannels > 0 {
			caps.HasInputDevice = true
		}
		if d.OutputChannels > 0 {
			caps.HasOutputDevice = true
		}
	}

	caps.MicPermission = probeMicPermission()
	caps.VoiceProcessingIOAvailable = probeVoiceProcessingIO()
	caps.AVAudioVoiceProcessingAvailable = probeAVAudioVoiceProcessing()
	caps.SystemTapAvailable, _, caps.ActiveSystemTaps = ProbeSystemTap()
	caps.DeviceWorkgroupAvailable = defaultOutputWorkgroup().GetID() != 0

	if wg, err := workgroup.New("duplexaudio.probe"); err == nil {
		caps.WorkgroupAvailable = true
		caps.MaxParallelThreads = wg.MaxParallelThreads()
		_ = wg.Close()
	}

	return caps
}

// ProbeSystemTap probes CoreAudio CATapDescription support (macOS 14.2+) and
// queries the current number of active system audio taps without creating a
// live tap or triggering a Screen & System Audio Recording TCC prompt.
func ProbeSystemTap() (available bool, tapUUID string, activeTaps int) {
	activeTaps = countSystemTaps()

	cls := coreaudio.GetCATapDescriptionClass()
	if cls.Class() == 0 {
		return false, "", activeTaps
	}

	pool := foundation.NewNSAutoreleasePool()
	defer pool.Drain()

	desc := coreaudio.NewTapDescriptionStereoGlobalTapButExcludeProcesses(nil)
	if desc.ID == 0 {
		return false, "", activeTaps
	}
	if uuid := desc.UUID(); uuid.ID != 0 {
		tapUUID = uuid.UUIDString()
	}
	return true, tapUUID, activeTaps
}

// EnableAVAudioVoiceProcessing enables or disables hardware voice processing
// (AEC/AGC) on an AVAudioIONode via AVAudioIONode.SetVoiceProcessingEnabledError.
func EnableAVAudioVoiceProcessing(node avfaudio.AVAudioIONode, enabled bool) error {
	if node.ID == 0 {
		return fmt.Errorf("duplexaudio: nil AVAudioIONode")
	}
	ok, err := node.SetVoiceProcessingEnabledError(enabled)
	if err != nil {
		return fmt.Errorf("duplexaudio: set voice processing (%t): %w", enabled, err)
	}
	if !ok {
		return fmt.Errorf("duplexaudio: set voice processing (%t) returned false", enabled)
	}
	return nil
}

func probeMicPermission() PermissionStatus {
	if avfoundation.AVMediaTypes.Audio == "" {
		return PermissionNotDetermined
	}
	status := avfoundation.GetAVCaptureDeviceClass().AuthorizationStatusForMediaType(avfoundation.AVMediaTypes.Audio)
	switch status {
	case avfoundation.AVAuthorizationStatusAuthorized:
		return PermissionAuthorized
	case avfoundation.AVAuthorizationStatusDenied:
		return PermissionDenied
	case avfoundation.AVAuthorizationStatusRestricted:
		return PermissionRestricted
	default:
		return PermissionNotDetermined
	}
}

func probeVoiceProcessingIO() bool {
	desc := audiotoolbox.AudioComponentDescription{
		ComponentType:         uint32(audiotoolbox.KAudioUnitType_Output),
		ComponentSubType:      uint32(audiotoolbox.KAudioUnitSubType_VoiceProcessingIO),
		ComponentManufacturer: uint32(audiotoolbox.KAudioUnitManufacturer_Apple),
	}
	return audiotoolbox.AudioComponentFindNext(0, &desc) != 0
}

func probeAVAudioVoiceProcessing() bool {
	cls := objc.GetClass("AVAudioIONode")
	if cls == 0 {
		return false
	}
	return objc.Send[bool](objc.ID(cls), objc.Sel("instancesRespondToSelector:"), objc.Sel("setVoiceProcessingEnabled:error:"))
}

func defaultAudioDevice(selector uint32) uint32 {
	var id uint32
	size := uint32(unsafe.Sizeof(id))
	addr := coreaudio.AudioObjectPropertyAddress{
		MSelector: selector,
		MScope:    uint32(coreaudio.KAudioObjectPropertyScopeGlobal),
		MElement:  uint32(coreaudio.KAudioObjectPropertyElementMain),
	}
	if rc := coreaudio.AudioObjectGetPropertyData(uint32(coreaudio.KAudioObjectSystemObject), &addr, 0, nil, &size, unsafe.Pointer(&id)); rc != 0 {
		return 0
	}
	return id
}

func defaultOutputWorkgroup() appleos.OSWorkgroup {
	dev := defaultAudioDevice(uint32(coreaudio.KAudioHardwarePropertyDefaultOutputDevice))
	if dev == 0 {
		return appleos.OSWorkgroup{}
	}
	var wg appleos.OSWorkgroup
	size := uint32(unsafe.Sizeof(wg))
	addr := coreaudio.AudioObjectPropertyAddress{
		MSelector: uint32(coreaudio.KAudioDevicePropertyIOThreadOSWorkgroup),
		MScope:    uint32(coreaudio.KAudioObjectPropertyScopeGlobal),
		MElement:  uint32(coreaudio.KAudioObjectPropertyElementMain),
	}
	if rc := coreaudio.AudioObjectGetPropertyData(dev, &addr, 0, nil, &size, unsafe.Pointer(&wg)); rc != 0 {
		return appleos.OSWorkgroup{}
	}
	return wg
}

func countSystemTaps() int {
	addr := coreaudio.AudioObjectPropertyAddress{
		MSelector: uint32(coreaudio.KAudioHardwarePropertyTapList),
		MScope:    uint32(coreaudio.KAudioObjectPropertyScopeGlobal),
		MElement:  uint32(coreaudio.KAudioObjectPropertyElementMain),
	}
	var size uint32
	if rc := coreaudio.AudioObjectGetPropertyDataSize(uint32(coreaudio.KAudioObjectSystemObject), &addr, 0, nil, &size); rc != 0 || size == 0 {
		return 0
	}
	return int(size / uint32(unsafe.Sizeof(uint32(0))))
}

func listAudioDevices(defaultIn, defaultOut uint32) []DeviceInfo {
	addr := coreaudio.AudioObjectPropertyAddress{
		MSelector: uint32(coreaudio.KAudioHardwarePropertyDevices),
		MScope:    uint32(coreaudio.KAudioObjectPropertyScopeGlobal),
		MElement:  uint32(coreaudio.KAudioObjectPropertyElementMain),
	}
	var size uint32
	if rc := coreaudio.AudioObjectGetPropertyDataSize(uint32(coreaudio.KAudioObjectSystemObject), &addr, 0, nil, &size); rc != 0 || size == 0 {
		return nil
	}
	count := int(size / uint32(unsafe.Sizeof(uint32(0))))
	ids := make([]uint32, count)
	if rc := coreaudio.AudioObjectGetPropertyData(uint32(coreaudio.KAudioObjectSystemObject), &addr, 0, nil, &size, unsafe.Pointer(&ids[0])); rc != 0 {
		return nil
	}

	out := make([]DeviceInfo, 0, count)
	for _, id := range ids {
		out = append(out, DeviceInfo{
			ID:              id,
			Name:            deviceName(id),
			SampleRate:      deviceSampleRate(id),
			InputChannels:   deviceChannels(id, uint32(coreaudio.KAudioObjectPropertyScopeInput)),
			OutputChannels:  deviceChannels(id, uint32(coreaudio.KAudioObjectPropertyScopeOutput)),
			IsDefaultInput:  id == defaultIn && defaultIn != 0,
			IsDefaultOutput: id == defaultOut && defaultOut != 0,
		})
	}
	return out
}

func deviceName(id uint32) string {
	var cfStr corefoundation.CFTypeRef
	size := uint32(unsafe.Sizeof(cfStr))
	addr := coreaudio.AudioObjectPropertyAddress{
		MSelector: uint32(coreaudio.KAudioObjectPropertyName),
		MScope:    uint32(coreaudio.KAudioObjectPropertyScopeGlobal),
		MElement:  uint32(coreaudio.KAudioObjectPropertyElementMain),
	}
	if rc := coreaudio.AudioObjectGetPropertyData(id, &addr, 0, nil, &size, unsafe.Pointer(&cfStr)); rc != 0 || cfStr == nil {
		return ""
	}
	defer corefoundation.CFRelease(cfStr)
	return foundation.NSStringFromID(objc.ID(uintptr(cfStr))).String()
}

func deviceSampleRate(id uint32) float64 {
	var rate float64
	size := uint32(unsafe.Sizeof(rate))
	addr := coreaudio.AudioObjectPropertyAddress{
		MSelector: uint32(coreaudio.KAudioDevicePropertyNominalSampleRate),
		MScope:    uint32(coreaudio.KAudioObjectPropertyScopeGlobal),
		MElement:  uint32(coreaudio.KAudioObjectPropertyElementMain),
	}
	if rc := coreaudio.AudioObjectGetPropertyData(id, &addr, 0, nil, &size, unsafe.Pointer(&rate)); rc != 0 {
		return 0
	}
	return rate
}

func deviceChannels(id uint32, scope uint32) int {
	addr := coreaudio.AudioObjectPropertyAddress{
		MSelector: uint32(coreaudio.KAudioDevicePropertyStreamConfiguration),
		MScope:    scope,
		MElement:  uint32(coreaudio.KAudioObjectPropertyElementMain),
	}
	var size uint32
	if rc := coreaudio.AudioObjectGetPropertyDataSize(id, &addr, 0, nil, &size); rc != 0 || size < 4 {
		return 0
	}
	minBytes := unsafe.Sizeof(coreaudiotypes.AudioBufferList{})
	allocBytes := max(uintptr(size), minBytes)
	words := make([]uint64, (allocBytes+7)/8)
	if rc := coreaudio.AudioObjectGetPropertyData(id, &addr, 0, nil, &size, unsafe.Pointer(&words[0])); rc != 0 {
		return 0
	}
	list := (*coreaudiotypes.AudioBufferList)(unsafe.Pointer(&words[0]))
	if list.MNumberBuffers == 0 {
		return 0
	}
	bufs := unsafe.Slice(&list.MBuffers[0], int(list.MNumberBuffers))
	total := 0
	for i := range bufs {
		total += int(bufs[i].MNumberChannels)
	}
	return total
}
