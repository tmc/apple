package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"github.com/tmc/apple/coreaudiotypes"
)

func TestPCMToS16LE(t *testing.T) {
	const (
		signed        = uint32(coreaudiotypes.KAudioFormatFlagIsSignedInteger)
		float         = uint32(coreaudiotypes.KAudioFormatFlagIsFloat)
		bigEndian     = uint32(coreaudiotypes.KAudioFormatFlagIsBigEndian)
		nonInterleave = uint32(coreaudiotypes.KAudioFormatFlagIsNonInterleaved)
	)
	int32Input := make([]byte, 0, 20)
	for _, sample := range []int32{math.MinInt32, -65536, 0, 65536, math.MaxInt32} {
		int32Input = binary.LittleEndian.AppendUint32(int32Input, uint32(sample))
	}
	floatInput := make([]byte, 0, 24)
	for _, sample := range []float32{-1, -0.5, 0, 0.5, 1, 2} {
		floatInput = binary.LittleEndian.AppendUint32(floatInput, math.Float32bits(sample))
	}
	planarInput := make([]byte, 0, 8)
	for _, sample := range []int16{1, 2, 3, 4} {
		planarInput = binary.LittleEndian.AppendUint16(planarInput, uint16(sample))
	}

	tests := []struct {
		name     string
		input    []byte
		frames   int
		channels int
		bits     uint32
		flags    uint32
		want     []byte
		wantErr  bool
	}{
		{name: "int16 interleaved", input: []byte{0x00, 0x80, 0xff, 0x7f}, frames: 2, channels: 1, bits: 16, flags: signed, want: []byte{0x00, 0x80, 0xff, 0x7f}},
		{name: "int32 shifts high word", input: int32Input, frames: 5, channels: 1, bits: 32, flags: signed, want: []byte{0x00, 0x80, 0xff, 0xff, 0, 0, 1, 0, 0xff, 0x7f}},
		{name: "float32 clamps and scales", input: floatInput, frames: 6, channels: 1, bits: 32, flags: float, want: []byte{0x00, 0x80, 0x00, 0xc0, 0, 0, 0x00, 0x40, 0xff, 0x7f, 0xff, 0x7f}},
		{name: "int16 planar to interleaved", input: planarInput, frames: 2, channels: 2, bits: 16, flags: signed | nonInterleave, want: []byte{1, 0, 3, 0, 2, 0, 4, 0}},
		{name: "unsigned rejected", input: []byte{0, 0}, frames: 1, channels: 1, bits: 16, wantErr: true},
		{name: "big endian rejected", input: []byte{0, 0}, frames: 1, channels: 1, bits: 16, flags: signed | bigEndian, wantErr: true},
		{name: "float16 rejected", input: []byte{0, 0}, frames: 1, channels: 1, bits: 16, flags: signed | float, wantErr: true},
		{name: "wrong data length", input: []byte{0, 0}, frames: 2, channels: 1, bits: 16, flags: signed, wantErr: true},
		{name: "invalid dimensions", input: nil, frames: 0, channels: 1, bits: 16, flags: signed, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := pcmToS16LE(tt.input, tt.frames, tt.channels, tt.bits, tt.flags)
			if (err != nil) != tt.wantErr {
				t.Fatalf("pcmToS16LE() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && !bytes.Equal(got, tt.want) {
				t.Fatalf("pcmToS16LE() = % x, want % x", got, tt.want)
			}
		})
	}
}

func TestMakeWAV(t *testing.T) {
	tests := []struct {
		name     string
		channels uint16
		rate     uint32
		pcm      []byte
		want     []byte
	}{
		{
			name:     "mono",
			channels: 1,
			rate:     8000,
			pcm:      []byte{1, 2, 3, 4},
			want: []byte{
				'R', 'I', 'F', 'F', 40, 0, 0, 0, 'W', 'A', 'V', 'E', 'f', 'm', 't', ' ',
				16, 0, 0, 0, 1, 0, 1, 0, 0x40, 0x1f, 0, 0, 0x80, 0x3e, 0, 0,
				2, 0, 16, 0, 'd', 'a', 't', 'a', 4, 0, 0, 0, 1, 2, 3, 4,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := makeWAV(tt.channels, tt.rate, tt.pcm); !bytes.Equal(got, tt.want) {
				t.Fatalf("makeWAV() = % x, want % x", got, tt.want)
			}
		})
	}
}

func TestYCbCr420(t *testing.T) {
	tests := []struct {
		name        string
		yPlane      []byte
		chromaPlane []byte
		width       int
		height      int
		yStride     int
		cStride     int
		videoRange  bool
		wantY       []byte
		wantCb      []byte
		wantCr      []byte
		wantErr     bool
	}{
		{
			name:   "video range expands luma and chroma",
			yPlane: []byte{16, 235, 81, 145}, chromaPlane: []byte{16, 240},
			width: 2, height: 2, yStride: 2, cStride: 2, videoRange: true,
			wantY: []byte{0, 255, 75, 150}, wantCb: []byte{1}, wantCr: []byte{255},
		},
		{
			name:   "full range preserves samples and stride",
			yPlane: []byte{1, 128, 254, 99}, chromaPlane: []byte{12, 240, 90, 90},
			width: 3, height: 1, yStride: 4, cStride: 4,
			wantY: []byte{1, 128, 254}, wantCb: []byte{12, 90}, wantCr: []byte{240, 90},
		},
		{name: "short plane rejected", yPlane: []byte{16}, chromaPlane: []byte{128, 128}, width: 2, height: 2, yStride: 2, cStride: 2, videoRange: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ycbcr420(tt.yPlane, tt.chromaPlane, tt.width, tt.height, tt.yStride, tt.cStride, tt.videoRange)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ycbcr420() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if !bytes.Equal(got.Y, tt.wantY) || !bytes.Equal(got.Cb, tt.wantCb) || !bytes.Equal(got.Cr, tt.wantCr) {
				t.Fatalf("ycbcr420() = Y %v Cb %v Cr %v, want Y %v Cb %v Cr %v", got.Y, got.Cb, got.Cr, tt.wantY, tt.wantCb, tt.wantCr)
			}
		})
	}
}
