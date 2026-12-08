//go:build darwin && arm64

package metal_test

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
	"unsafe"

	applemetal "github.com/tmc/apple/metal"
	swiftmetal "github.com/tmc/apple/swift/metal"
	"github.com/tmc/swiftgo/swiftobjc"
	"github.com/tmc/swiftgo/swiftruntime"
)

func TestBlitFillOverlayLive(t *testing.T) {
	lib, err := swiftmetal.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	if err := swiftruntime.WithAutoreleasePool(func() error {
		device := applemetal.MTLCreateSystemDefaultDevice()
		if device.GetID() == 0 {
			return fmt.Errorf("no default Metal device")
		}
		defer swiftobjc.Release(uintptr(device.GetID()))

		queue := device.NewCommandQueue()
		if queue == nil || queue.GetID() == 0 {
			return fmt.Errorf("new command queue returned nil")
		}
		defer swiftobjc.Release(uintptr(queue.GetID()))

		const bufferSize = 32
		buffer := device.NewBufferWithLengthOptions(bufferSize, applemetal.MTLResourceStorageModeShared)
		if buffer == nil || buffer.GetID() == 0 {
			return fmt.Errorf("new shared buffer returned nil")
		}
		defer swiftobjc.Release(uintptr(buffer.GetID()))
		contents := buffer.Contents()
		if contents == nil {
			return fmt.Errorf("shared buffer contents returned nil")
		}
		got := unsafe.Slice((*byte)(contents), bufferSize)
		clear(got)

		command := queue.CommandBuffer()
		if command == nil || command.GetID() == 0 {
			return fmt.Errorf("new command buffer returned nil")
		}
		encoder := command.BlitCommandEncoder()
		if encoder == nil || encoder.GetID() == 0 {
			return fmt.Errorf("new blit encoder returned nil")
		}

		const start, end, fill = 4, 28, 0xa5
		err := lib.MTLBlitCommandEncoderFill(encoder, buffer, [2]int{start, end}, fill)
		encoder.EndEncoding()
		if err != nil {
			return fmt.Errorf("Swift Metal fill: %w", err)
		}
		command.Commit()
		command.WaitUntilCompleted()
		if status := command.Status(); status != applemetal.MTLCommandBufferStatusCompleted {
			return fmt.Errorf("blit command buffer status = %v", status)
		}

		var want [bufferSize]byte
		for i := start; i < end; i++ {
			want[i] = fill
		}
		if !bytes.Equal(got, want[:]) {
			return fmt.Errorf("filled buffer = %x, want %x", got, want)
		}
		runtime.KeepAlive(buffer)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestDeviceSampleTimestampsOverlayLive(t *testing.T) {
	lib, err := swiftmetal.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	if err := swiftruntime.WithAutoreleasePool(func() error {
		device := applemetal.MTLCreateSystemDefaultDevice()
		if device.GetID() == 0 {
			return fmt.Errorf("no default Metal device")
		}
		defer swiftobjc.Release(uintptr(device.GetID()))

		cpu, gpu, err := lib.MTLDeviceSampleTimestamps(device)
		if err != nil {
			return fmt.Errorf("Swift Metal sampleTimestamps: %w", err)
		}
		if cpu == 0 || gpu == 0 {
			return fmt.Errorf("sampleTimestamps = (cpu=%d, gpu=%d), want non-zero", cpu, gpu)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestRenderPassDescriptorSamplePositionsLive(t *testing.T) {
	lib, err := swiftmetal.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	if err := swiftruntime.WithAutoreleasePool(func() error {
		desc := applemetal.NewMTLRenderPassDescriptor()
		if desc.GetID() == 0 {
			return fmt.Errorf("new render pass descriptor returned nil")
		}
		defer swiftobjc.Release(uintptr(desc.GetID()))

		want := []applemetal.MTLSamplePosition{{X: 0.25, Y: 0.75}, {X: 0.75, Y: 0.25}}
		if err := lib.MTLRenderPassDescriptorSetSamplePositions(desc, want); err != nil {
			return fmt.Errorf("setSamplePositions: %w", err)
		}
		got, err := lib.MTLRenderPassDescriptorGetSamplePositions(desc)
		if err != nil {
			return fmt.Errorf("getSamplePositions: %w", err)
		}
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			return fmt.Errorf("samplePositions = %v, want %v", got, want)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
