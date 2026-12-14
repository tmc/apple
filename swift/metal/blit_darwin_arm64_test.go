//go:build darwin && arm64

package metal_test

import (
	"errors"
	"runtime"
	"testing"
	"unsafe"

	applemetal "github.com/tmc/apple/metal"
	"github.com/tmc/apple/swift/metal"
	"github.com/tmc/swiftgo"
)

func TestFillBufferAfterDrain(t *testing.T) {
	const size = 64
	var buffer applemetal.MTLBuffer
	defer func() { release(t, buffer) }()
	pool(t, func() {
		device := applemetal.MTLCreateSystemDefaultDevice()
		if device.GetID() == 0 {
			t.Skip("NOT_RUN: no Metal device")
		}
		defer release(t, device)
		queue := device.NewCommandQueue()
		defer release(t, queue)
		if queue == nil || queue.GetID() == 0 {
			t.Fatal("nil queue")
		}
		buffer = device.NewBufferWithLengthOptions(size, applemetal.MTLResourceStorageModeShared)
		if buffer == nil || buffer.GetID() == 0 {
			t.Fatal("nil buffer")
		}
		cmd := queue.CommandBuffer()
		if cmd == nil || cmd.GetID() == 0 {
			t.Fatal("nil command buffer")
		}
		enc := cmd.BlitCommandEncoder()
		if enc == nil || enc.GetID() == 0 {
			t.Fatal("nil blit encoder")
		}
		func() {
			defer enc.EndEncoding()
			if err := metal.FillBuffer(enc, nil, 0, size, 0); !errors.Is(err, swiftgo.ErrClosed) {
				t.Errorf("nil buffer: %v", err)
			}
			if err := metal.FillBuffer(nil, buffer, 0, size, 0); !errors.Is(err, swiftgo.ErrClosed) {
				t.Errorf("nil encoder: %v", err)
			}
			for _, bounds := range [][2]int{{-4, 4}, {4, 0}, {4, 4}, {1, 4}, {0, 7}, {0, size + 4}} {
				if err := metal.FillBuffer(enc, buffer, bounds[0], bounds[1], 0); err == nil {
					t.Errorf("accepted invalid range %v", bounds)
				}
			}
			lib, err := metal.Open()
			if err != nil {
				t.Fatal(err)
			}
			if err := lib.Close(); err != nil {
				t.Fatal(err)
			}
			if err := lib.MTLBlitCommandEncoderFill(enc, buffer, [2]int{0, 4}, 0); !errors.Is(err, swiftgo.ErrClosed) {
				t.Errorf("closed library: %v", err)
			}
			if err := metal.FillBuffer(enc, buffer, 0, size, 0x5a); err != nil {
				t.Fatal(err)
			}
			if err := metal.FillBuffer(enc, buffer, 4, size-4, 0x37); err != nil {
				t.Fatal(err)
			}
		}()
		cmd.Commit()
		cmd.WaitUntilCompleted()
		if status := cmd.Status(); status != applemetal.MTLCommandBufferStatusCompleted {
			t.Fatalf("blit status %v", status)
		}
	})
	// The +1 buffer must outlive the queue, device and autoreleased command.
	runtime.GC()
	ptr := buffer.Contents()
	if ptr == nil {
		t.Fatal("nil contents after pool drain")
	}
	for i, b := range unsafe.Slice((*byte)(ptr), size) {
		want := byte(0x37)
		if i < 4 || i >= size-4 {
			want = 0x5a
		}
		if b != want {
			t.Fatalf("byte %d = %#x, want %#x", i, b, want)
		}
	}
}
