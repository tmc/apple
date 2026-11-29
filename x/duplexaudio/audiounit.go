//go:build darwin

package duplexaudio

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/audiotoolbox"
	"github.com/tmc/apple/coreaudiotypes"
)

const maxLiveEngines = 64

var (
	liveSlots    [maxLiveEngines]atomic.Pointer[Engine]
	callbackOnce sync.Once
	renderCBProc uintptr
	inputCBProc  uintptr
)

type audioBufferC struct {
	channels uint32
	byteSize uint32
	data     unsafe.Pointer
}

type audioBufferListC struct {
	count   uint32
	buffers [1]audioBufferC
}

type auRenderCallbackStructC struct {
	proc   uintptr
	refcon uintptr
}

type audioStreamBasicDescC struct {
	sampleRate       float64
	formatID         uint32
	formatFlags      uint32
	bytesPerPacket   uint32
	framesPerPacket  uint32
	bytesPerFrame    uint32
	channelsPerFrame uint32
	bitsPerChannel   uint32
	reserved         uint32
}

func initAudioUnitCallbacks() {
	callbackOnce.Do(func() {
		renderCBProc = purego.NewCallback(audioUnitRenderCallback)
		inputCBProc = purego.NewCallback(audioUnitInputCallback)
	})
}

func registerLiveEngine(e *Engine) (uintptr, error) {
	for i := range liveSlots {
		if liveSlots[i].CompareAndSwap(nil, e) {
			return uintptr(i + 1), nil
		}
	}
	return 0, fmt.Errorf("duplexaudio: too many concurrent live engines (max %d)", maxLiveEngines)
}

func unregisterLiveEngine(handle uintptr) {
	if handle == 0 || int(handle) > maxLiveEngines {
		return
	}
	liveSlots[handle-1].Store(nil)
}

func lookupLiveEngine(handle uintptr) *Engine {
	if handle == 0 || int(handle) > maxLiveEngines {
		return nil
	}
	return liveSlots[handle-1].Load()
}

// audioUnitRenderCallback runs on Core Audio's real-time IO thread.
// It must not allocate, lock, or block.
func audioUnitRenderCallback(refcon uintptr, _ unsafe.Pointer, _ unsafe.Pointer, _ uint32, _ uint32, ioData unsafe.Pointer) int32 {
	e := lookupLiveEngine(refcon)
	if e == nil || ioData == nil {
		return 0
	}
	list := (*audioBufferListC)(ioData)
	e.renderCallbacks.Add(1)
	bufs := unsafe.Slice(&list.buffers[0], int(list.count))
	for i := range bufs {
		b := &bufs[i]
		if b.data == nil || b.byteSize < 4 {
			continue
		}
		out := unsafe.Slice((*float32)(b.data), b.byteSize/4)
		e.playback.Read(out)
	}
	e.ackBargeIn()
	return 0
}

// audioUnitInputCallback runs on Core Audio's real-time IO thread when mic
// input is available on bus 1. It pulls into a pre-allocated buffer and pushes
// into the lock-free capture ring.
func audioUnitInputCallback(refcon uintptr, flags unsafe.Pointer, ts unsafe.Pointer, bus uint32, frames uint32, _ unsafe.Pointer) int32 {
	e := lookupLiveEngine(refcon)
	if e == nil || e.unit == nil || len(e.liveInputScratch) == 0 {
		return 0
	}
	need := int(frames) * e.cfg.Channels
	if need > len(e.liveInputScratch) {
		need = len(e.liveInputScratch)
		frames = uint32(need / e.cfg.Channels)
	}
	if frames == 0 {
		return 0
	}

	var list coreaudiotypes.AudioBufferList
	list.MNumberBuffers = 1
	list.MBuffers[0] = coreaudiotypes.AudioBuffer{
		MNumberChannels: uint32(e.cfg.Channels),
		MDataByteSize:   uint32(need * 4),
		MData:           unsafe.Pointer(&e.liveInputScratch[0]),
	}
	rc := audiotoolbox.AudioUnitRender(
		e.unit,
		(*audiotoolbox.AudioUnitRenderActionFlags)(flags),
		(*coreaudiotypes.AudioTimeStamp)(ts),
		bus,
		frames,
		&list,
	)
	if rc == 0 {
		e.capture.Write(e.liveInputScratch[:need])
	}
	return rc
}

func (e *Engine) startLiveAudioUnit(caps HostCapabilities) error {
	if !caps.HasOutputDevice && !caps.HasInputDevice {
		return ErrNoDevice
	}
	if caps.HasInputDevice && caps.MicPermission != PermissionAuthorized {
		return fmt.Errorf("%w: microphone authorization status is %s", ErrPermissionDenied, caps.MicPermission)
	}

	initAudioUnitCallbacks()

	subType := uint32(audiotoolbox.KAudioUnitSubType_HALOutput)
	useVPIO := false
	if e.cfg.VoiceProcessing && caps.VoiceProcessingIOAvailable {
		subType = uint32(audiotoolbox.KAudioUnitSubType_VoiceProcessingIO)
		useVPIO = true
	}

	desc := audiotoolbox.AudioComponentDescription{
		ComponentType:         uint32(audiotoolbox.KAudioUnitType_Output),
		ComponentSubType:      subType,
		ComponentManufacturer: uint32(audiotoolbox.KAudioUnitManufacturer_Apple),
	}
	comp := audiotoolbox.AudioComponentFindNext(0, &desc)
	if comp == 0 {
		return fmt.Errorf("%w: audio component subtype 0x%x not found", ErrNoDevice, subType)
	}

	var unit unsafe.Pointer
	if rc := audiotoolbox.AudioComponentInstanceNew(comp, (*audiotoolbox.AudioComponentInstance)(unsafe.Pointer(&unit))); rc != 0 {
		return fmt.Errorf("duplexaudio: AudioComponentInstanceNew: OSStatus %d", rc)
	}
	cleanupUnit := func() {
		audiotoolbox.AudioComponentInstanceDispose(audiotoolbox.AudioComponentInstance(uintptr(unit)))
	}

	// Enable output on bus 0 (output scope) and input on bus 1 (input scope)
	// when an input device is available.
	enable := uint32(1)
	if caps.HasOutputDevice {
		if rc := audiotoolbox.AudioUnitSetProperty(unit,
			uint32(audiotoolbox.KAudioOutputUnitProperty_EnableIO),
			uint32(audiotoolbox.KAudioUnitScope_Output), 0,
			unsafe.Pointer(&enable), uint32(unsafe.Sizeof(enable))); rc != 0 {
			cleanupUnit()
			return fmt.Errorf("duplexaudio: enable output IO: OSStatus %d", rc)
		}
	}
	if caps.HasInputDevice {
		if rc := audiotoolbox.AudioUnitSetProperty(unit,
			uint32(audiotoolbox.KAudioOutputUnitProperty_EnableIO),
			uint32(audiotoolbox.KAudioUnitScope_Input), 1,
			unsafe.Pointer(&enable), uint32(unsafe.Sizeof(enable))); rc != 0 {
			cleanupUnit()
			return fmt.Errorf("duplexaudio: enable input IO: OSStatus %d", rc)
		}
	}

	if useVPIO {
		bypass := uint32(0)
		_ = audiotoolbox.AudioUnitSetProperty(unit,
			uint32(audiotoolbox.KAUVoiceIOProperty_BypassVoiceProcessing),
			uint32(audiotoolbox.KAudioUnitScope_Global), 0,
			unsafe.Pointer(&bypass), uint32(unsafe.Sizeof(bypass)))
		var agc uint32
		if e.cfg.AGC {
			agc = 1
		}
		_ = audiotoolbox.AudioUnitSetProperty(unit,
			uint32(audiotoolbox.KAUVoiceIOProperty_VoiceProcessingEnableAGC),
			uint32(audiotoolbox.KAudioUnitScope_Global), 0,
			unsafe.Pointer(&agc), uint32(unsafe.Sizeof(agc)))
	}

	const lpcm = 'l'<<24 | 'p'<<16 | 'c'<<8 | 'm'
	format := audioStreamBasicDescC{
		sampleRate:       float64(e.cfg.SampleRate),
		formatID:         lpcm,
		formatFlags:      uint32(coreaudiotypes.KAudioFormatFlagIsFloatValue) | uint32(coreaudiotypes.KAudioFormatFlagIsPacked),
		bytesPerPacket:   uint32(4 * e.cfg.Channels),
		framesPerPacket:  1,
		bytesPerFrame:    uint32(4 * e.cfg.Channels),
		channelsPerFrame: uint32(e.cfg.Channels),
		bitsPerChannel:   32,
	}

	if caps.HasOutputDevice {
		if rc := audiotoolbox.AudioUnitSetProperty(unit,
			uint32(audiotoolbox.KAudioUnitProperty_StreamFormat),
			uint32(audiotoolbox.KAudioUnitScope_Input), 0,
			unsafe.Pointer(&format), uint32(unsafe.Sizeof(format))); rc != 0 {
			cleanupUnit()
			return fmt.Errorf("duplexaudio: set playback stream format: OSStatus %d", rc)
		}
	}
	if caps.HasInputDevice {
		if rc := audiotoolbox.AudioUnitSetProperty(unit,
			uint32(audiotoolbox.KAudioUnitProperty_StreamFormat),
			uint32(audiotoolbox.KAudioUnitScope_Output), 1,
			unsafe.Pointer(&format), uint32(unsafe.Sizeof(format))); rc != 0 {
			cleanupUnit()
			return fmt.Errorf("duplexaudio: set capture stream format: OSStatus %d", rc)
		}
	}

	handle, err := registerLiveEngine(e)
	if err != nil {
		cleanupUnit()
		return err
	}

	e.liveInputScratch = make([]float32, 4096*e.cfg.Channels)
	e.unit = unit
	e.liveHandle = handle

	if caps.HasOutputDevice {
		cb := auRenderCallbackStructC{proc: renderCBProc, refcon: handle}
		if rc := audiotoolbox.AudioUnitSetProperty(unit,
			uint32(audiotoolbox.KAudioUnitProperty_SetRenderCallback),
			uint32(audiotoolbox.KAudioUnitScope_Input), 0,
			unsafe.Pointer(&cb), uint32(unsafe.Sizeof(cb))); rc != 0 {
			unregisterLiveEngine(handle)
			e.liveHandle = 0
			e.unit = nil
			cleanupUnit()
			return fmt.Errorf("duplexaudio: set render callback: OSStatus %d", rc)
		}
	}
	if caps.HasInputDevice {
		cb := auRenderCallbackStructC{proc: inputCBProc, refcon: handle}
		if rc := audiotoolbox.AudioUnitSetProperty(unit,
			uint32(audiotoolbox.KAudioOutputUnitProperty_SetInputCallback),
			uint32(audiotoolbox.KAudioUnitScope_Global), 0,
			unsafe.Pointer(&cb), uint32(unsafe.Sizeof(cb))); rc != 0 {
			unregisterLiveEngine(handle)
			e.liveHandle = 0
			e.unit = nil
			cleanupUnit()
			return fmt.Errorf("duplexaudio: set input callback: OSStatus %d", rc)
		}
	}

	if rc := audiotoolbox.AudioUnitInitialize(unit); rc != 0 {
		unregisterLiveEngine(handle)
		e.liveHandle = 0
		e.unit = nil
		cleanupUnit()
		return fmt.Errorf("duplexaudio: AudioUnitInitialize: OSStatus %d", rc)
	}
	if rc := audiotoolbox.AudioOutputUnitStart(unit); rc != 0 {
		audiotoolbox.AudioUnitUninitialize(unit)
		unregisterLiveEngine(handle)
		e.liveHandle = 0
		e.unit = nil
		cleanupUnit()
		return fmt.Errorf("duplexaudio: AudioOutputUnitStart: OSStatus %d", rc)
	}

	e.voiceProcessingActive = useVPIO
	return nil
}

func (e *Engine) stopLiveAudioUnit() {
	if e.unit == nil {
		return
	}
	audiotoolbox.AudioOutputUnitStop(e.unit)
	audiotoolbox.AudioUnitUninitialize(e.unit)
	audiotoolbox.AudioComponentInstanceDispose(audiotoolbox.AudioComponentInstance(uintptr(e.unit)))
	unregisterLiveEngine(e.liveHandle)
	e.liveHandle = 0
	e.unit = nil
	e.voiceProcessingActive = false
}
