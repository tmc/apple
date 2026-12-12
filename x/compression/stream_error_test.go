//go:build darwin

package compression_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/tmc/apple/x/compression"
)

type failOnce struct{ calls int }

func (w *failOnce) Write(p []byte) (int, error) {
	w.calls++
	if w.calls == 1 {
		return 0, io.ErrClosedPipe
	}
	return len(p), nil
}

func TestWriterOutputFailure(t *testing.T) {
	dst := new(failOnce)
	w, err := compression.NewWriter(dst, compression.LZ4)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if _, err := w.Write(makePayload(512 << 10)); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("first write: %v", err)
	}
	if n, err := w.Write([]byte("more")); n != 0 || !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("second write = %d, %v", n, err)
	}
	if err := w.Close(); !errors.Is(err, io.ErrClosedPipe) || dst.calls != 1 {
		t.Errorf("close = %v, writes = %d", err, dst.calls)
	}
}

type finalRead []byte

func (r finalRead) Read(p []byte) (int, error) { return copy(p, r), io.ErrUnexpectedEOF }

func TestReaderFinalDataWithError(t *testing.T) {
	want := bytes.Repeat([]byte("hello"), 20000)
	for _, alg := range streamAlgorithms {
		t.Run(alg.String(), func(t *testing.T) {
			var dst bytes.Buffer
			w, err := compression.NewWriter(&dst, alg)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write(want); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			r, err := compression.NewReader(finalRead(dst.Bytes()), alg)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			got, err := io.ReadAll(r)
			if !bytes.Equal(got, want) || !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("got %d bytes, %v; want %d bytes and source error", len(got), err, len(want))
			}
		})
	}
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestShortOutput(t *testing.T) {
	w, err := compression.NewWriter(shortWriter{}, compression.LZ4)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if n, err := w.Write(nil); n != 0 || err != nil {
		t.Fatalf("empty write = %d, %v", n, err)
	}
	_, err = w.Write([]byte("one frame"))
	if err == nil {
		err = w.Close()
	}
	if !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("got %v, want short write", err)
	}
}
