//go:build darwin

package compression_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/tmc/apple/x/compression"
)

var allAlgorithms = []compression.Algorithm{
	compression.LZ4,
	compression.LZ4Raw,
	compression.LZFSE,
	compression.Zlib,
	compression.LZMA,
	compression.LZBitmap,
}

var streamAlgorithms = []compression.Algorithm{
	compression.LZ4,
	compression.LZFSE,
	compression.Zlib,
	compression.LZMA,
}

func makePayload(size int) []byte {
	b := make([]byte, size)
	// Structured, partially compressible data resembling quantized weights.
	var state uint32 = 0x9e3779b9
	for i := range b {
		if i%4 == 0 {
			b[i] = 0
			continue
		}
		state ^= state << 13
		state ^= state >> 17
		state ^= state << 5
		b[i] = byte(state & 0x3f)
	}
	return b
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	payloads := []struct {
		name string
		data []byte
	}{
		{"empty", []byte{}},
		{"small", []byte("hello apple libcompression")},
		{"repetitive_64k", bytes.Repeat([]byte("weights-fp16-block-0001"), 3000)},
		{"structured_256k", makePayload(256 * 1024)},
	}

	for _, alg := range allAlgorithms {
		for _, tc := range payloads {
			t.Run(alg.String()+"/"+tc.name, func(t *testing.T) {
				enc, err := compression.Encode(alg, tc.data)
				if err != nil {
					t.Fatalf("Encode(%s): %v", alg, err)
				}
				dec, err := compression.Decode(alg, enc)
				if err != nil {
					t.Fatalf("Decode(%s): %v", alg, err)
				}
				if !bytes.Equal(dec, tc.data) {
					t.Fatalf("round-trip mismatch: got %d bytes, want %d bytes", len(dec), len(tc.data))
				}
			})
		}
	}
}

func TestStreamRoundTrip(t *testing.T) {
	payload := makePayload(512 * 1024)

	for _, alg := range streamAlgorithms {
		t.Run(alg.String(), func(t *testing.T) {
			var buf bytes.Buffer
			w, err := compression.NewWriter(&buf, alg)
			if err != nil {
				t.Fatalf("NewWriter(%s): %v", alg, err)
			}

			// Write in irregular chunk sizes to exercise stream resumption.
			chunkSizes := []int{17, 4093, 65537, 131072}
			off := 0
			for i := 0; off < len(payload); i++ {
				sz := chunkSizes[i%len(chunkSizes)]
				if off+sz > len(payload) {
					sz = len(payload) - off
				}
				n, err := w.Write(payload[off : off+sz])
				if err != nil {
					t.Fatalf("Write: %v", err)
				}
				if n != sz {
					t.Fatalf("short write: got %d, want %d", n, sz)
				}
				off += sz
			}
			if err := w.Close(); err != nil {
				t.Fatalf("Writer.Close: %v", err)
			}
			// Idempotent close.
			if err := w.Close(); err != nil {
				t.Fatalf("second Writer.Close: %v", err)
			}
			// Write after close must fail with ErrClosed.
			if _, err := w.Write([]byte("after")); !errors.Is(err, compression.ErrClosed) {
				t.Fatalf("Write after Close = %v, want ErrClosed", err)
			}

			r, err := compression.NewReader(&buf, alg)
			if err != nil {
				t.Fatalf("NewReader(%s): %v", alg, err)
			}
			// Read in small chunks to exercise output-buffer resumption.
			var out bytes.Buffer
			tmp := make([]byte, 1021)
			for {
				n, err := r.Read(tmp)
				if n > 0 {
					out.Write(tmp[:n])
				}
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatalf("Read: %v", err)
				}
			}
			if err := r.Close(); err != nil {
				t.Fatalf("Reader.Close: %v", err)
			}
			if err := r.Close(); err != nil {
				t.Fatalf("second Reader.Close: %v", err)
			}
			if _, err := r.Read(tmp); !errors.Is(err, compression.ErrClosed) {
				t.Fatalf("Read after Close = %v, want ErrClosed", err)
			}

			if !bytes.Equal(out.Bytes(), payload) {
				t.Fatalf("stream mismatch: got %d bytes, want %d bytes", out.Len(), len(payload))
			}
		})
	}
}

func TestStreamUnsupportedAlgorithms(t *testing.T) {
	for _, alg := range []compression.Algorithm{compression.LZ4Raw, compression.LZBitmap} {
		if _, err := compression.NewWriter(io.Discard, alg); !errors.Is(err, compression.ErrUnsupported) {
			t.Errorf("NewWriter(%s) = %v, want ErrUnsupported", alg, err)
		}
		if _, err := compression.NewReader(bytes.NewReader(nil), alg); !errors.Is(err, compression.ErrUnsupported) {
			t.Errorf("NewReader(%s) = %v, want ErrUnsupported", alg, err)
		}
	}
}

func TestErrorCases(t *testing.T) {
	badAlg := compression.Algorithm(0xdead)
	if _, err := compression.Encode(badAlg, []byte("x")); !errors.Is(err, compression.ErrInvalidAlgorithm) {
		t.Errorf("Encode(invalid) = %v, want ErrInvalidAlgorithm", err)
	}
	if _, err := compression.Decode(badAlg, []byte("x")); !errors.Is(err, compression.ErrInvalidAlgorithm) {
		t.Errorf("Decode(invalid) = %v, want ErrInvalidAlgorithm", err)
	}
	if _, err := compression.NewWriter(nil, compression.LZ4); err == nil {
		t.Error("NewWriter(nil) succeeded, want error")
	}
	if _, err := compression.NewReader(nil, compression.LZ4); err == nil {
		t.Error("NewReader(nil) succeeded, want error")
	}
	if _, err := compression.Decode(compression.LZFSE, []byte("not-a-valid-lzfse-frame")); !errors.Is(err, compression.ErrCorrupt) {
		t.Errorf("Decode(corrupt LZFSE) = %v, want ErrCorrupt", err)
	}
	if _, err := compression.Decode(compression.LZ4, nil); !errors.Is(err, compression.ErrCorrupt) {
		t.Errorf("Decode(empty LZ4) = %v, want ErrCorrupt", err)
	}
}

func BenchmarkEncodeDecodeLZFSE(b *testing.B) {
	payload := makePayload(1 << 20)
	enc, err := compression.Encode(compression.LZFSE, payload)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(payload)))
	b.ResetTimer()
	for range b.N {
		dec, err := compression.Decode(compression.LZFSE, enc)
		if err != nil {
			b.Fatal(err)
		}
		if len(dec) != len(payload) {
			b.Fatalf("len=%d, want %d", len(dec), len(payload))
		}
	}
}
