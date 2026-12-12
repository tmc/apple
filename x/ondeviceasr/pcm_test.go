//go:build darwin

package ondeviceasr

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/tmc/apple/avfaudio"
)

func TestInterleavedChannelZero(t *testing.T) {
	format := avfaudio.NewAudioFormatWithCommonFormatSampleRateChannelsInterleaved(avfaudio.AVAudioPCMFormatFloat32, 48000, 2, true)
	if format.ID == 0 {
		t.Fatal("no stereo format")
	}
	defer format.Release()
	buf := avfaudio.NewAudioPCMBufferWithPCMFormatFrameCapacity(format, 3)
	if buf.ID == 0 {
		t.Fatal("no stereo buffer")
	}
	defer buf.Release()
	buf.SetFrameLength(3)
	data := *(**float32)(buf.FloatChannelData())
	copy(unsafe.Slice(data, 6), []float32{0.25, -1, 0.5, -1, 0.75, -1})
	got, rate, err := Float32FromPCMBuffer(buf)
	if err != nil {
		t.Fatal(err)
	}
	if rate != 48000 || !slices.Equal(got, []float32{0.25, 0.5, 0.75}) {
		t.Fatalf("channel 0 = %v at %g Hz", got, rate)
	}
}

func TestWAVInvalidRateAndPartialFrame(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audio.wav")
	samples := []float32{0.25, 0.5, 0.75}
	if err := WritePCM16WAV(path, math.MaxUint32/2+1, samples); err == nil {
		t.Fatal("accepted overflowing byte rate")
	}
	if err := WritePCM16WAV(path, 16000, samples); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		rate     uint32
		channels uint16
	}{
		{"zero rate", 0, 1},
		{"partial stereo frame", 16000, 2},
	} {
		binary.LittleEndian.PutUint16(data[22:], tc.channels)
		binary.LittleEndian.PutUint32(data[24:], tc.rate)
		binary.LittleEndian.PutUint32(data[28:], tc.rate*uint32(tc.channels)*2)
		binary.LittleEndian.PutUint16(data[32:], tc.channels*2)
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := ReadPCM16WAV(path); err == nil {
			t.Errorf("accepted %s", tc.name)
		}
	}
}
