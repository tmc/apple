//go:build darwin

// Command coremidi-dls-synth is a polyphonic General MIDI synthesizer backed by
// CoreMIDI and AVFAudio (AVAudioUnitSampler + AVAudioUnitReverb) using macOS's
// built-in gs_instruments.dls SoundBank.
//
// Usage: coremidi-dls-synth [-program 0] [-reverb 35] [-listen] [-offline [-out file.wav]]
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"os/signal"
	"time"
	"unsafe"

	"github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coremidi"
	"github.com/tmc/apple/foundation"
)

const (
	dlsPath     = "/System/Library/Components/CoreAudio.component/Contents/Resources/gs_instruments.dls"
	sampleRate  = 44100.0
	chunkFrames = 1024
)

var chords = []struct {
	name  string
	notes []uint8
}{{"Cmaj7", []uint8{60, 64, 67, 71}}, {"Am7", []uint8{57, 60, 64, 67}}, {"Fmaj7", []uint8{53, 57, 60, 64}}, {"G7", []uint8{55, 59, 62, 65}}}

func main() {
	program := flag.Int("program", 0, "General MIDI program (0-127)")
	reverbMix := flag.Float64("reverb", 35, "reverb wet/dry mix (0-100)")
	listen := flag.Bool("listen", false, "keep virtual MIDI destination open")
	offline := flag.Bool("offline", false, "render offline and print RMS/peak stats")
	outPath := flag.String("out", "", "optional WAV output path (with -offline)")
	flag.Parse()
	if err := run(*program, *reverbMix, *listen, *offline, *outPath); err != nil {
		fmt.Fprintf(os.Stderr, "coremidi-dls-synth: %v\n", err)
		os.Exit(1)
	}
}

func run(program int, reverbMix float64, listen, offline bool, outPath string) error {
	if program < 0 || program > 127 {
		return fmt.Errorf("program %d out of range [0, 127]", program)
	}
	engine, sampler, reverb := avfaudio.NewAVAudioEngine(), avfaudio.NewAVAudioUnitSampler(), avfaudio.NewAVAudioUnitReverb()
	engine.AttachNode(sampler)
	engine.AttachNode(reverb)
	format := avfaudio.NewAudioFormatStandardFormatWithSampleRateChannels(sampleRate, 2)
	engine.ConnectToFormat(sampler, reverb, format)
	engine.ConnectToFormat(reverb, engine.MainMixerNode(), format)
	reverb.LoadFactoryPreset(avfaudio.AVAudioUnitReverbPresetLargeHall)
	reverb.SetWetDryMix(float32(reverbMix))
	if _, err := sampler.LoadSoundBankInstrumentAtURLProgramBankMSBBankLSBError(foundation.NewNSURLFileURLWithPath(dlsPath), uint8(program), 0x79, 0); err != nil {
		return fmt.Errorf("load DLS soundbank: %w", err)
	}
	if offline {
		return renderOffline(engine, sampler, format, program, reverbMix, outPath)
	}
	if _, err := engine.StartAndReturnError(); err != nil {
		return fmt.Errorf("start audio engine: %w", err)
	}
	defer engine.Stop()
	if listen {
		return runVirtualMIDI(sampler, program, reverbMix)
	}
	fmt.Printf("playing progression (program %d, reverb %.0f%%)...\n", program, reverbMix)
	for _, c := range chords {
		fmt.Printf("  %s %v\n", c.name, c.notes)
		setChord(sampler, c.notes, true)
		time.Sleep(500 * time.Millisecond)
		setChord(sampler, c.notes, false)
	}
	time.Sleep(500 * time.Millisecond)
	return nil
}

func setChord(s avfaudio.AVAudioUnitSampler, notes []uint8, on bool) {
	for _, n := range notes {
		if on {
			s.StartNoteWithVelocityOnChannel(n, 92, 0)
		} else {
			s.StopNoteOnChannel(n, 0)
		}
	}
}

func renderOffline(engine avfaudio.AVAudioEngine, sampler avfaudio.AVAudioUnitSampler, format avfaudio.AVAudioFormat, program int, reverbMix float64, outPath string) error {
	if _, err := engine.EnableManualRenderingModeFormatMaximumFrameCountError(avfaudio.AVAudioEngineManualRenderingModeOffline, format, chunkFrames); err != nil {
		return err
	}
	if _, err := engine.StartAndReturnError(); err != nil {
		return err
	}
	defer engine.Stop()
	var outFile avfaudio.AVAudioFile
	if outPath != "" {
		var err error
		if outFile, err = avfaudio.NewAudioFileForWritingSettingsError(foundation.NewNSURLFileURLWithPath(outPath), format.Settings()); err != nil {
			return err
		}
	}
	buf := avfaudio.NewAudioPCMBufferWithPCMFormatFrameCapacity(format, chunkFrames)
	chordFrames, totalFrames, chordIdx := int(sampleRate*0.5), int(sampleRate*2.5), -1
	var rendered, nSamples int
	var sumSq, peak float64
	for rendered < totalFrames {
		if idx := rendered / chordFrames; idx < len(chords) && idx != chordIdx {
			if chordIdx >= 0 {
				setChord(sampler, chords[chordIdx].notes, false)
			}
			chordIdx = idx
			setChord(sampler, chords[chordIdx].notes, true)
		} else if idx >= len(chords) && chordIdx >= 0 {
			setChord(sampler, chords[chordIdx].notes, false)
			chordIdx = -2
		}
		st, err := engine.RenderOfflineToBufferError(avfaudio.AVAudioFrameCount(min(chunkFrames, totalFrames-rendered)), buf)
		if err != nil || st != avfaudio.AVAudioEngineManualRenderingStatusSuccess {
			return fmt.Errorf("render offline (status=%v): %w", st, err)
		}
		got := int(buf.FrameLength())
		if outPath != "" {
			if _, err := outFile.WriteFromBufferError(buf); err != nil {
				return err
			}
		}
		for _, p := range unsafe.Slice((**float32)(buf.FloatChannelData()), 2) {
			for _, s := range unsafe.Slice(p, got) {
				peak, sumSq, nSamples = max(peak, math.Abs(float64(s))), sumSq+float64(s)*float64(s), nSamples+1
			}
		}
		rendered += got
	}
	rms := math.Sqrt(sumSq / float64(max(nSamples, 1)))
	fmt.Printf("rendered %d frames (%.2fs, program %d, reverb %.0f%%): peak=%.4f rms=%.4f (%.1f dBFS)\n",
		rendered, float64(rendered)/sampleRate, program, reverbMix, peak, rms, 20*math.Log10(max(rms, 1e-12)))
	if outPath != "" {
		fmt.Printf("wrote %s\n", outPath)
	}
	return nil
}

func runVirtualMIDI(sampler avfaudio.AVAudioUnitSampler, program int, reverbMix float64) error {
	name := corefoundation.CFStringRef(foundation.NewStringWithString("coremidi-dls-synth").ID)
	var client coremidi.MIDIClientRef
	if st := coremidi.MIDIClientCreateWithBlock(name, &client, func(*coremidi.MIDINotification) {}); st != 0 {
		return fmt.Errorf("MIDIClientCreateWithBlock: OSStatus %d", st)
	}
	defer coremidi.MIDIClientDispose(client)
	var dest coremidi.MIDIEndpointRef
	if st := coremidi.MIDIDestinationCreateWithProtocol(client, name, 1, &dest, func(list *coremidi.MIDIEventList, _ unsafe.Pointer) {
		handleMIDI(sampler, list)
	}); st != 0 {
		return fmt.Errorf("MIDIDestinationCreateWithProtocol: OSStatus %d", st)
	}
	defer coremidi.MIDIEndpointDispose(dest)
	fmt.Printf("listening on virtual MIDI destination \"coremidi-dls-synth\" (program %d, reverb %.0f%%); press ^C to stop\n", program, reverbMix)
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	<-sig
	return nil
}

func handleMIDI(s avfaudio.AVAudioUnitSampler, list *coremidi.MIDIEventList) {
	if list == nil {
		return
	}
	for i, pkt := uint32(0), &list.Packet[0]; i < list.NumPackets; i++ {
		words := pkt.Words()
		nw := min(pkt.WordCount(), uint32(len(words)))
		for _, w := range words[:nw] {
			if byte(w>>28) != 2 {
				continue
			}
			st, ch, d1, d2 := byte(w>>20)&0x0f, byte(w>>16)&0x0f, byte(w>>8)&0x7f, byte(w)&0x7f
			switch {
			case st == 0x9 && d2 > 0:
				s.StartNoteWithVelocityOnChannel(d1, d2, ch)
			case st == 0x8 || st == 0x9:
				s.StopNoteOnChannel(d1, ch)
			case st == 0xb:
				s.SendControllerWithValueOnChannel(d1, d2, ch)
			case st == 0xc:
				s.SendProgramChangeOnChannel(d1, ch)
			case st == 0xe:
				s.SendPitchBendOnChannel(uint16(d2)<<7|uint16(d1), ch)
			}
		}
		pkt = (*coremidi.MIDIEventPacket)(unsafe.Add(unsafe.Pointer(pkt), 12+4*uintptr(nw)))
	}
}
