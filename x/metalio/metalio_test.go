//go:build darwin

package metalio_test

import (
	"bytes"
	"context"
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metalio"
)

func testDevice(t *testing.T) metal.MTLDevice {
	t.Helper()
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	return dev
}

func makePattern(n int) []byte {
	data := make([]byte, n)
	var x uint64 = 0x9e3779b97f4a7c15
	for i := range data {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		data[i] = byte(x)
	}
	return data
}

func writeTempFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
	return p
}

func TestLoadBufferRanges(t *testing.T) {
	dev := testDevice(t)
	data := makePattern(1 << 20) // 1 MiB
	path := writeTempFile(t, "weights.bin", data)

	q, err := metalio.NewQueue(dev, metalio.Options{
		Priority: metal.MTLIOPriorityHigh,
		Type:     metal.MTLIOCommandQueueTypeConcurrent,
		Label:    "test-load-buffer",
	})
	if err != nil {
		t.Fatalf("NewQueue: %v", err)
	}
	defer q.Close()

	f, err := metalio.OpenFile(dev, path)
	if err != nil {
		t.Fatalf("OpenFile: %v", err)
	}
	defer f.Close()
	f.SetLabel("test-weights")

	if got := f.Size(); got != int64(len(data)) {
		t.Fatalf("File.Size() = %d, want %d", got, len(data))
	}

	cases := []struct {
		name       string
		fileOffset uint64
		bufLen     uint
		dstOffset  uint64
		size       uint64
	}{
		{name: "full", fileOffset: 0, bufLen: uint(len(data)), dstOffset: 0, size: uint64(len(data))},
		{name: "subrange_aligned", fileOffset: 4096, bufLen: 16384, dstOffset: 4096, size: 8192},
		{name: "subrange_unaligned", fileOffset: 137, bufLen: 4096, dstOffset: 73, size: 1500},
		{name: "zero_size", fileOffset: 0, bufLen: 64, dstOffset: 0, size: 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			buf := dev.NewBufferWithLengthOptions(tc.bufLen, metal.MTLResourceStorageModeShared)
			if buf == nil || buf.GetID() == 0 {
				t.Fatalf("NewBufferWithLengthOptions(%d) returned nil", tc.bufLen)
			}
			defer objectivec.ObjectFromID(buf.GetID()).Release()

			// Pre-fill sentinel pattern to ensure bytes outside [dstOffset, dstOffset+size) stay intact.
			raw := unsafe.Slice((*byte)(buf.Contents()), tc.bufLen)
			for i := range raw {
				raw[i] = 0xA5
			}

			if err := q.LoadBuffer(context.Background(), f, tc.fileOffset, buf, tc.dstOffset, tc.size); err != nil {
				t.Fatalf("LoadBuffer: %v", err)
			}

			want := data[tc.fileOffset : tc.fileOffset+tc.size]
			got := raw[tc.dstOffset : tc.dstOffset+tc.size]
			if crc32.ChecksumIEEE(got) != crc32.ChecksumIEEE(want) || !bytes.Equal(got, want) {
				t.Fatalf("loaded bytes mismatch for range file[%d:%d] -> buf[%d:%d]",
					tc.fileOffset, tc.fileOffset+tc.size, tc.dstOffset, tc.dstOffset+tc.size)
			}
			for i := uint64(0); i < tc.dstOffset; i++ {
				if raw[i] != 0xA5 {
					t.Fatalf("prefix byte %d overwritten: got 0x%02x", i, raw[i])
				}
			}
			for i := tc.dstOffset + tc.size; i < uint64(tc.bufLen); i++ {
				if raw[i] != 0xA5 {
					t.Fatalf("suffix byte %d overwritten: got 0x%02x", i, raw[i])
				}
			}
		})
	}
}

func TestLoadBatch(t *testing.T) {
	dev := testDevice(t)
	data := makePattern(256 * 1024)
	path := writeTempFile(t, "multi.bin", data)

	q, err := metalio.NewQueue(dev, metalio.Options{Label: "test-batch"})
	if err != nil {
		t.Fatalf("NewQueue: %v", err)
	}
	defer q.Close()

	f, err := metalio.OpenFile(dev, path)
	if err != nil {
		t.Fatalf("OpenFile: %v", err)
	}
	defer f.Close()

	// Empty batch is a no-op.
	if err := q.LoadBatch(context.Background(), nil); err != nil {
		t.Fatalf("empty LoadBatch: %v", err)
	}

	const chunk = 32 * 1024
	buf := dev.NewBufferWithLengthOptions(4*chunk, metal.MTLResourceStorageModeShared)
	defer objectivec.ObjectFromID(buf.GetID()).Release()

	reqs := []metalio.LoadRequest{
		{File: f, FileOffset: 3 * chunk, Buffer: buf, BufferOffset: 0, Size: chunk},
		{File: f, FileOffset: 1 * chunk, Buffer: buf, BufferOffset: chunk, Size: chunk, BarrierAfter: true},
		{File: f, FileOffset: 2 * chunk, Buffer: buf, BufferOffset: 2 * chunk, Size: chunk},
		{File: f, FileOffset: 0, Buffer: buf, BufferOffset: 3 * chunk, Size: chunk},
	}
	if err := q.LoadBatch(context.Background(), reqs); err != nil {
		t.Fatalf("LoadBatch: %v", err)
	}

	raw := unsafe.Slice((*byte)(buf.Contents()), 4*chunk)
	for i, r := range reqs {
		got := raw[r.BufferOffset : r.BufferOffset+r.Size]
		want := data[r.FileOffset : r.FileOffset+r.Size]
		if !bytes.Equal(got, want) {
			t.Fatalf("batch item %d mismatch", i)
		}
	}

	if err := q.EnqueueBarrier(); err != nil {
		t.Fatalf("EnqueueBarrier: %v", err)
	}
}

func TestConcurrentLoads(t *testing.T) {
	dev := testDevice(t)
	data := makePattern(512 * 1024)
	path := writeTempFile(t, "concurrent.bin", data)

	q, err := metalio.NewQueue(dev, metalio.Options{
		Type:  metal.MTLIOCommandQueueTypeConcurrent,
		Label: "test-concurrent",
	})
	if err != nil {
		t.Fatalf("NewQueue: %v", err)
	}
	defer q.Close()

	f, err := metalio.OpenFile(dev, path)
	if err != nil {
		t.Fatalf("OpenFile: %v", err)
	}
	defer f.Close()

	const workers = 4
	const sliceSize = 128 * 1024
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			buf := dev.NewBufferWithLengthOptions(sliceSize, metal.MTLResourceStorageModeShared)
			defer objectivec.ObjectFromID(buf.GetID()).Release()

			off := uint64(idx * sliceSize)
			if err := q.LoadBuffer(context.Background(), f, off, buf, 0, sliceSize); err != nil {
				errs <- err
				return
			}
			got := unsafe.Slice((*byte)(buf.Contents()), sliceSize)
			if !bytes.Equal(got, data[off:off+sliceSize]) {
				errs <- errors.New("byte mismatch")
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent worker failed: %v", err)
	}
}

func TestErrorPaths(t *testing.T) {
	dev := testDevice(t)

	if _, err := metalio.NewQueue(nil, metalio.Options{}); err == nil {
		t.Fatal("NewQueue(nil) succeeded, want error")
	}
	if _, err := metalio.OpenFile(nil, "/tmp/x"); err == nil {
		t.Fatal("OpenFile(nil) succeeded, want error")
	}
	if _, err := metalio.OpenFile(dev, ""); err == nil {
		t.Fatal("OpenFile(empty) succeeded, want error")
	}
	if _, err := metalio.OpenFile(dev, filepath.Join(t.TempDir(), "missing.bin")); err == nil {
		t.Fatal("OpenFile(missing) succeeded, want error")
	}
	if _, err := metalio.OpenFile(dev, t.TempDir()); err == nil {
		t.Fatal("OpenFile(dir) succeeded, want error")
	}

	data := makePattern(4096)
	path := writeTempFile(t, "small.bin", data)

	q, err := metalio.NewQueue(dev, metalio.Options{})
	if err != nil {
		t.Fatalf("NewQueue: %v", err)
	}
	defer q.Close()

	f, err := metalio.OpenFile(dev, path)
	if err != nil {
		t.Fatalf("OpenFile: %v", err)
	}
	defer f.Close()

	buf := dev.NewBufferWithLengthOptions(8192, metal.MTLResourceStorageModeShared)
	defer objectivec.ObjectFromID(buf.GetID()).Release()

	// Out-of-bounds buffer offset/size.
	if err := q.LoadBuffer(context.Background(), f, 0, buf, 4096, 8192); err == nil {
		t.Fatal("out-of-bounds buffer write succeeded, want error")
	}

	// Pre-canceled context.
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := q.LoadBuffer(canceled, f, 0, buf, 0, 4096); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled LoadBuffer error = %v, want context.Canceled", err)
	}

	// Invalid compressed payload must surface an MTLIOStatusError.
	badCompressed, err := metalio.OpenCompressedFile(dev, path, metal.MTLIOCompressionMethodLZ4)
	if err == nil {
		defer badCompressed.Close()
		err = q.LoadBuffer(context.Background(), badCompressed, 0, buf, 0, 4096)
		if err == nil {
			t.Fatal("loading invalid LZ4 stream succeeded, want StatusError")
		}
		var se *metalio.StatusError
		if !errors.As(err, &se) {
			t.Fatalf("invalid LZ4 error = %T (%v), want *metalio.StatusError", err, err)
		}
		if se.Status != metal.MTLIOStatusError {
			t.Fatalf("StatusError.Status = %v, want MTLIOStatusError", se.Status)
		}
	}

	// Verify StatusError formatting and ErrCancelled matching.
	cancelErr := &metalio.StatusError{Status: metal.MTLIOStatusCancelled}
	if !errors.Is(cancelErr, metalio.ErrCancelled) {
		t.Fatalf("errors.Is(StatusError{Cancelled}, ErrCancelled) = false, want true")
	}
	if cancelErr.Error() == "" {
		t.Fatal("StatusError.Error() is empty")
	}

	// Closed file and idempotent Close.
	if err := f.Close(); err != nil {
		t.Fatalf("File.Close: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("second File.Close: %v", err)
	}
	if err := q.LoadBuffer(context.Background(), f, 0, buf, 0, 1024); !errors.Is(err, metalio.ErrClosed) {
		t.Fatalf("LoadBuffer on closed file = %v, want ErrClosed", err)
	}

	// Closed queue and idempotent Close.
	if err := q.Close(); err != nil {
		t.Fatalf("Queue.Close: %v", err)
	}
	if err := q.Close(); err != nil {
		t.Fatalf("second Queue.Close: %v", err)
	}
	if err := q.EnqueueBarrier(); !errors.Is(err, metalio.ErrClosed) {
		t.Fatalf("EnqueueBarrier on closed queue = %v, want ErrClosed", err)
	}
}
