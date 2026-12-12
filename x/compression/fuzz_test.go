//go:build darwin

package compression_test

import (
	"bytes"
	"compress/flate"
	"io"
	"testing"

	"github.com/tmc/apple/x/compression"
)

func FuzzCodecRoundTrip(f *testing.F) {
	for i := range allAlgorithms {
		f.Add(uint8(i), []byte{}, uint8(0))
		f.Add(uint8(i), []byte("abc\x00\xff"), uint8(13))
	}
	f.Fuzz(func(t *testing.T, index uint8, data []byte, repeats uint8) {
		if len(data) > 4096 {
			return
		}
		alg := allAlgorithms[int(index)%len(allAlgorithms)]
		src := bytes.Repeat(data, 1+int(repeats%32))
		encoded, err := compression.Encode(alg, src)
		if err != nil {
			t.Fatalf("encode %s: %v", alg, err)
		}
		got, err := compression.Decode(alg, encoded)
		if err != nil || !bytes.Equal(got, src) {
			t.Fatalf("decode %s: got %d bytes, want %d: %v", alg, len(got), len(src), err)
		}

		// The Zlib algorithm produces raw DEFLATE, without a zlib header.
		if alg == compression.Zlib {
			r := flate.NewReader(bytes.NewReader(encoded))
			defer r.Close()
			got, err := io.ReadAll(r)
			if err != nil || !bytes.Equal(got, src) {
				t.Fatalf("flate: got %d bytes, want %d: %v", len(got), len(src), err)
			}
		}
	})
}

type chunkReader struct {
	r    io.Reader
	size int
}

func (r chunkReader) Read(p []byte) (int, error) {
	return r.r.Read(p[:min(len(p), r.size)])
}

// Exercise each streaming API against its one-shot counterpart. Compressed
// frame boundaries may differ, but the reconstructed bytes must agree.
func FuzzStreamParity(f *testing.F) {
	for i := range streamAlgorithms {
		f.Add(uint8(i), []byte{}, uint8(0), uint8(0))
		f.Add(uint8(i), []byte("libcompression"), uint8(0), uint8(0))
		f.Add(uint8(i), makePayload(1024), uint8(31), uint8(14))
	}
	f.Fuzz(func(t *testing.T, index uint8, src []byte, writeChunk, readChunk uint8) {
		if len(src) > 4096 {
			return
		}
		alg := streamAlgorithms[int(index)%len(streamAlgorithms)]
		var dst bytes.Buffer
		w, err := compression.NewWriter(&dst, alg)
		if err != nil {
			t.Fatal(err)
		}
		n, err := io.Copy(w, chunkReader{bytes.NewReader(src), 1 + int(writeChunk)})
		closeErr := w.Close()
		if err != nil || closeErr != nil || n != int64(len(src)) {
			t.Fatalf("stream encode %s: wrote %d of %d, write %v, close %v", alg, n, len(src), err, closeErr)
		}
		got, err := compression.Decode(alg, dst.Bytes())
		if err != nil || !bytes.Equal(got, src) {
			t.Fatalf("decode %s stream: got %d bytes, want %d: %v", alg, len(got), len(src), err)
		}

		encoded, err := compression.Encode(alg, src)
		if err != nil {
			t.Fatal(err)
		}
		r, err := compression.NewReader(chunkReader{bytes.NewReader(encoded), 1 + int(readChunk)}, alg)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		got, err = io.ReadAll(chunkReader{r, 1 + int(writeChunk)})
		if err != nil || !bytes.Equal(got, src) {
			t.Fatalf("stream decode %s: got %d bytes, want %d: %v", alg, len(got), len(src), err)
		}
	})
}
