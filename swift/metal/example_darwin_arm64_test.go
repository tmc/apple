//go:build darwin && arm64

package metal_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"
	"unsafe"

	applemetal "github.com/tmc/apple/metal"
	"github.com/tmc/apple/swift/metal"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftobjc"
	"github.com/tmc/swiftgo/swiftruntime"
)

func ExampleNewMTLRasterizationRateMapDescriptorScreenSize() {
	desc, err := metal.NewMTLRasterizationRateMapDescriptorScreenSize(applemetal.MTLSize{Width: 32, Height: 24, Depth: 1})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer desc.Close()
	fmt.Println("created rasterization rate map")
	// Output: created rasterization rate map
}

func Example() {
	err := swiftruntime.WithAutoreleasePool(func() error {
		device := applemetal.MTLCreateSystemDefaultDevice()
		if device.GetID() == 0 {
			return errors.New("no Metal device")
		}
		defer swiftobjc.Release(uintptr(device.GetID()))
		queue := device.NewCommandQueue()
		if queue == nil {
			return errors.New("no queue")
		}
		defer swiftobjc.Release(uintptr(queue.GetID()))
		buffer := device.NewBufferWithLengthOptions(16, applemetal.MTLResourceStorageModeShared)
		if buffer == nil {
			return errors.New("no buffer")
		}
		defer swiftobjc.Release(uintptr(buffer.GetID()))

		command := queue.CommandBuffer()
		if command == nil {
			return errors.New("no command buffer")
		}
		encoder := command.BlitCommandEncoder()
		if encoder == nil {
			return errors.New("no encoder")
		}
		err := metal.FillBuffer(encoder, buffer, 0, 16, 0xa5)
		encoder.EndEncoding()
		if err != nil {
			return err
		}
		command.Commit()
		command.WaitUntilCompleted()
		if command.Status() != applemetal.MTLCommandBufferStatusCompleted {
			return errors.New("blit failed")
		}
		fmt.Printf("%x\n", unsafe.Slice((*byte)(buffer.Contents()), 16))
		return nil
	})
	if err != nil {
		panic(err)
	}
	// Output: a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5a5
}

func ExampleFillBuffer() {
	// An absent encoder or buffer is rejected before calling Swift.
	err := metal.FillBuffer(nil, nil, 0, 16, 0)
	fmt.Println(errors.Is(err, swiftgo.ErrClosed))
	// Output: true
}

func ExampleLibrary_MTL4CompilerMakeLibrary() {
	if !swiftgo.MacOSAtLeast(26, 0) {
		log.Print("NOT_RUN: Metal 4 requires macOS 26")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	err := swiftruntime.WithAutoreleasePool(func() error {
		device := applemetal.MTLCreateSystemDefaultDevice()
		if device.GetID() == 0 {
			return errors.New("no Metal device")
		}
		defer swiftobjc.Release(uintptr(device.GetID()))
		desc := applemetal.NewMTL4CompilerDescriptor()
		defer swiftobjc.Release(uintptr(desc.GetID()))
		compiler, err := device.NewCompilerWithDescriptorError(desc)
		if err != nil {
			return err
		}
		if compiler == nil {
			return errors.New("no Metal 4 compiler")
		}
		defer swiftobjc.Release(uintptr(compiler.GetID()))
		input := applemetal.NewMTL4LibraryDescriptor()
		defer swiftobjc.Release(uintptr(input.GetID()))
		input.SetSource("#include <metal_stdlib>\nusing namespace metal; kernel void example() {}")
		library, err := metal.Default().MTL4CompilerMakeLibrary(ctx, compiler, input)
		if err != nil {
			return err
		}
		defer swiftobjc.Release(uintptr(library.GetID()))
		log.Print(library.FunctionNames())
		return nil
	})
	if err != nil {
		panic(err)
	}
	// Output:
}
