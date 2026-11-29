package main

import (
	"fmt"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
)

// checkOffscreen runs the windowed renderer's encoding path without a drawable.
func (r *triangleRenderer) checkOffscreen() error {
	const width, height = 512, 512
	desc := metal.GetMTLTextureDescriptorClass().Texture2DDescriptorWithPixelFormatWidthHeightMipmapped(mtlPixelFormatBGRA8Unorm, width, height, false)
	desc.SetStorageMode(metal.MTLStorageModeShared)
	desc.SetUsage(metal.MTLTextureUsageRenderTarget)
	texture := r.device.NewTextureWithDescriptor(desc)
	if texture == nil || texture.GetID() == 0 {
		return fmt.Errorf("allocate offscreen render target")
	}
	defer objc.Send[struct{}](texture.GetID(), objc.Sel("release"))
	pass := metal.NewMTL4RenderPassDescriptor()
	defer pass.Release()
	pass.SetRenderTargetWidth(width)
	pass.SetRenderTargetHeight(height)
	color := pass.ColorAttachments().ObjectAtIndexedSubscript(0)
	color.SetTexture(texture)
	color.SetLoadAction(mtlLoadActionClear)
	color.SetStoreAction(metal.MTLStoreActionStore)
	color.SetClearColor(metal.MTLClearColor{Alpha: 1})

	residencyDesc := metal.NewMTLResidencySetDescriptor()
	defer residencyDesc.Release()
	residency, err := r.device.NewResidencySetWithDescriptorError(residencyDesc)
	if err != nil {
		return fmt.Errorf("allocate offscreen residency set: %w", err)
	}
	defer objc.Send[struct{}](residency.GetID(), objc.Sel("release"))
	residency.AddAllocation(texture)
	residency.AddAllocation(r.triangleVertexBufs[0])
	residency.AddAllocation(r.viewportSizeBuffer)
	residency.Commit()

	r.commandBuff.BeginCommandBufferWithAllocator(r.commandAllocators[0])
	r.commandBuff.UseResidencySet(residency)
	encoder := r.commandBuff.RenderCommandEncoderWithDescriptor(pass)
	if encoder == nil || encoder.GetID() == 0 {
		r.commandBuff.EndCommandBuffer()
		return fmt.Errorf("create offscreen render encoder")
	}
	r.encodeTriangle(encoder, 0, width, height)
	r.commandBuff.EndCommandBuffer()
	r.queue.CommitCount([]metal.MTL4CommandBuffer{r.commandBuff}, 1)
	r.queue.SignalEventValue(r.event, 1)
	if !r.event.WaitUntilSignaledValueTimeoutMS(1, sharedEventTimeoutMS) {
		return fmt.Errorf("wait for offscreen render completion")
	}

	corner := readPixel(texture, 0, 0)
	if corner != [4]byte{0, 0, 0, 255} {
		return fmt.Errorf("offscreen corner BGRA = %v, want opaque black", corner)
	}
	center := readPixel(texture, width/2, height/2)
	if center[0] == 0 || center[1] == 0 || center[2] == 0 || center[3] != 255 {
		return fmt.Errorf("offscreen center BGRA = %v, want opaque interpolated triangle color", center)
	}
	fmt.Printf("e2e: offscreen corner BGRA=%v center BGRA=%v\n", corner, center)
	return nil
}

func readPixel(texture metal.MTLTexture, x, y uint) [4]byte {
	var pixel [4]byte
	region := metal.MTLRegion{
		Origin: metal.MTLOrigin{X: x, Y: y},
		Size:   metal.MTLSize{Width: 1, Height: 1, Depth: 1},
	}
	texture.GetBytesBytesPerRowFromRegionMipmapLevel(unsafe.Pointer(&pixel[0]), 4, region, 0)
	return pixel
}
