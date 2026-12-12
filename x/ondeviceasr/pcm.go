//go:build darwin

package ondeviceasr

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"unsafe"

	"github.com/tmc/apple/avfaudio"
)

// PCMBufferFromFloat32 allocates a mono float32 [avfaudio.AVAudioPCMBuffer] at
// sampleRate Hz and copies samples into channel 0. The caller owns the returned
// Objective-C object and should call Release when finished with it.
func PCMBufferFromFloat32(samples []float32, sampleRate float64) (avfaudio.AVAudioPCMBuffer, error) {
	if len(samples) == 0 {
		return avfaudio.AVAudioPCMBuffer{}, ErrEmptyAudio
	}
	if sampleRate <= 0 || math.IsNaN(sampleRate) || math.IsInf(sampleRate, 0) {
		return avfaudio.AVAudioPCMBuffer{}, fmt.Errorf("ondeviceasr: invalid sample rate %v", sampleRate)
	}

	format := avfaudio.NewAudioFormatStandardFormatWithSampleRateChannels(sampleRate, 1)
	if format.ID == 0 {
		return avfaudio.AVAudioPCMBuffer{}, fmt.Errorf("ondeviceasr: failed to create AVAudioFormat for %g Hz", sampleRate)
	}
	defer format.Release()

	frames := avfaudio.AVAudioFrameCount(len(samples))
	buf := avfaudio.NewAudioPCMBufferWithPCMFormatFrameCapacity(format, frames)
	if buf.ID == 0 {
		return avfaudio.AVAudioPCMBuffer{}, fmt.Errorf("ondeviceasr: failed to allocate AVAudioPCMBuffer (%d frames)", len(samples))
	}

	buf.SetFrameLength(frames)
	chPtrs := (*unsafe.Pointer)(buf.FloatChannelData())
	if chPtrs == nil || *chPtrs == nil {
		buf.Release()
		return avfaudio.AVAudioPCMBuffer{}, fmt.Errorf("ondeviceasr: AVAudioPCMBuffer returned nil floatChannelData")
	}

	dst := unsafe.Slice((*float32)(*chPtrs), len(samples))
	copy(dst, samples)
	return buf, nil
}

// Float32FromPCMBuffer extracts mono channel-0 float32 samples and sample rate
// from an [avfaudio.AVAudioPCMBuffer].
func Float32FromPCMBuffer(buf avfaudio.AVAudioPCMBuffer) ([]float32, float64, error) {
	if buf.ID == 0 {
		return nil, 0, fmt.Errorf("ondeviceasr: nil AVAudioPCMBuffer")
	}
	n := int(buf.FrameLength())
	if n == 0 {
		return nil, 0, ErrEmptyAudio
	}
	chPtrs := (*unsafe.Pointer)(buf.FloatChannelData())
	if chPtrs == nil || *chPtrs == nil {
		return nil, 0, fmt.Errorf("ondeviceasr: AVAudioPCMBuffer has no float32 channel data")
	}
	var rate float64
	if format := buf.Format(); format != nil && format.GetID() != 0 {
		rate = format.SampleRate()
	}
	stride := int(buf.Stride())
	if stride < 1 {
		return nil, 0, fmt.Errorf("ondeviceasr: invalid PCM stride %d", stride)
	}
	src := unsafe.Slice((*float32)(*chPtrs), n*stride)
	out := make([]float32, n)
	if stride == 1 {
		copy(out, src)
	} else {
		for i := range out {
			out[i] = src[i*stride]
		}
	}
	return out, rate, nil
}

// WritePCM16WAV writes mono float32 samples in [-1, 1] to path as a standard
// 16-bit signed little-endian PCM RIFF/WAVE file.
func WritePCM16WAV(path string, sampleRate int, samples []float32) error {
	if len(samples) == 0 {
		return ErrEmptyAudio
	}

	const (
		numChannels   = 1
		bitsPerSample = 16
		bytesPerFrame = numChannels * (bitsPerSample / 8)
	)
	if sampleRate <= 0 || sampleRate > math.MaxUint32/bytesPerFrame {
		return fmt.Errorf("ondeviceasr: invalid WAV sample rate %d", sampleRate)
	}
	dataSize := len(samples) * bytesPerFrame
	if dataSize > math.MaxUint32-36 {
		return fmt.Errorf("ondeviceasr: audio too large for WAV (%d bytes)", dataSize)
	}

	buf := make([]byte, 44+dataSize)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataSize))
	copy(buf[8:12], "WAVE")

	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16) // PCM fmt chunk size
	binary.LittleEndian.PutUint16(buf[20:22], 1)  // PCM format tag
	binary.LittleEndian.PutUint16(buf[22:24], numChannels)
	binary.LittleEndian.PutUint32(buf[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(buf[28:32], uint32(sampleRate*bytesPerFrame))
	binary.LittleEndian.PutUint16(buf[32:34], bytesPerFrame)
	binary.LittleEndian.PutUint16(buf[34:36], bitsPerSample)

	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataSize))

	off := 44
	for _, s := range samples {
		if s > 1 {
			s = 1
		} else if s < -1 {
			s = -1
		}
		v := int16(math.Round(float64(s) * 32767.0))
		binary.LittleEndian.PutUint16(buf[off:off+2], uint16(v))
		off += 2
	}

	if err := os.WriteFile(path, buf, 0o600); err != nil {
		return fmt.Errorf("ondeviceasr: write WAV %s: %w", path, err)
	}
	return nil
}

// ReadPCM16WAV reads a 16-bit signed PCM RIFF/WAVE file and returns mono
// float32 samples in [-1, 1] along with its sample rate in Hz. Multi-channel
// WAV inputs are downmixed to mono by averaging channels per frame.
func ReadPCM16WAV(path string) ([]float32, int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, fmt.Errorf("ondeviceasr: read WAV %s: %w", path, err)
	}
	if len(data) < 44 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return nil, 0, fmt.Errorf("ondeviceasr: %s is not a RIFF/WAVE file", path)
	}

	var (
		audioFormat   uint16
		numChannels   uint16
		sampleRate    uint32
		bitsPerSample uint16
		haveFmt       bool
		pcmData       []byte
	)

	pos := 12
	for pos+8 <= len(data) {
		chunkID := string(data[pos : pos+4])
		chunkSize := int(binary.LittleEndian.Uint32(data[pos+4 : pos+8]))
		pos += 8
		if chunkSize < 0 || pos+chunkSize > len(data) {
			return nil, 0, fmt.Errorf("ondeviceasr: truncated WAV chunk %q", chunkID)
		}
		chunk := data[pos : pos+chunkSize]
		switch chunkID {
		case "fmt ":
			if len(chunk) < 16 {
				return nil, 0, fmt.Errorf("ondeviceasr: short WAV fmt chunk (%d bytes)", len(chunk))
			}
			audioFormat = binary.LittleEndian.Uint16(chunk[0:2])
			numChannels = binary.LittleEndian.Uint16(chunk[2:4])
			sampleRate = binary.LittleEndian.Uint32(chunk[4:8])
			bitsPerSample = binary.LittleEndian.Uint16(chunk[14:16])
			haveFmt = true
		case "data":
			pcmData = chunk
		}
		pos += chunkSize
		if chunkSize%2 == 1 && pos < len(data) {
			pos++ // RIFF chunks are word-aligned
		}
	}

	if !haveFmt || len(pcmData) == 0 {
		return nil, 0, fmt.Errorf("ondeviceasr: WAV missing fmt or data chunk")
	}
	if audioFormat != 1 || bitsPerSample != 16 || numChannels == 0 {
		return nil, 0, fmt.Errorf("ondeviceasr: unsupported WAV format=%d bits=%d channels=%d (want PCM16)", audioFormat, bitsPerSample, numChannels)
	}

	frameBytes := int(numChannels) * 2
	if sampleRate == 0 {
		return nil, 0, fmt.Errorf("ondeviceasr: zero WAV sample rate")
	}
	if len(pcmData)%frameBytes != 0 {
		return nil, 0, fmt.Errorf("ondeviceasr: incomplete WAV frame")
	}
	frames := len(pcmData) / frameBytes
	if frames == 0 {
		return nil, 0, ErrEmptyAudio
	}

	out := make([]float32, frames)
	invCh := 1.0 / float32(numChannels)
	for i := 0; i < frames; i++ {
		var sum float32
		base := i * frameBytes
		for ch := 0; ch < int(numChannels); ch++ {
			v := int16(binary.LittleEndian.Uint16(pcmData[base+ch*2 : base+ch*2+2]))
			sum += float32(v) / 32768.0
		}
		out[i] = sum * invCh
	}
	return out, int(sampleRate), nil
}

// ResampleLinear resamples mono float32 audio from srcRate Hz to dstRate Hz
// using linear interpolation. If srcRate == dstRate or samples is empty, a copy
// of samples is returned.
func ResampleLinear(samples []float32, srcRate, dstRate int) []float32 {
	if len(samples) == 0 || srcRate <= 0 || dstRate <= 0 {
		return nil
	}
	if srcRate == dstRate {
		out := make([]float32, len(samples))
		copy(out, samples)
		return out
	}
	outLen := int(math.Round(float64(len(samples)) * float64(dstRate) / float64(srcRate)))
	if outLen <= 0 {
		return nil
	}
	out := make([]float32, outLen)
	ratio := float64(srcRate) / float64(dstRate)
	maxIdx := len(samples) - 1
	for i := range out {
		pos := float64(i) * ratio
		lo := int(pos)
		if lo >= maxIdx {
			out[i] = samples[maxIdx]
			continue
		}
		frac := float32(pos - float64(lo))
		out[i] = samples[lo]*(1-frac) + samples[lo+1]*frac
	}
	return out
}
