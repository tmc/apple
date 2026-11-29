//go:build darwin

// Package screentensor converts IOSurface-backed screen frames into normalized
// NCHW Metal tensor buffers for vision-language models without CPU pixel copies.
//
// Each [IOSurface] is bound zero-copy as a [metal.MTLTexture] via
// NewTextureWithDescriptorIosurfacePlane. When [Config.DiffThreshold] is
// positive, a GPU tile-diff compute kernel compares the incoming surface against
// the previous keyframe texture and skips full resize/normalization when no tile
// exceeds the threshold.
//
// Basic usage:
//
//	dev := metal.MTLCreateSystemDefaultDevice()
//	p, err := screentensor.NewPipeline(dev, screentensor.Config{
//		Width:         384,
//		Height:        384,
//		DType:         screentensor.FP16,
//		DiffThreshold: 0.005,
//	})
//	if err != nil {
//		return err
//	}
//	defer p.Close()
//
//	res, err := p.ProcessSurface(surface)
//	if err != nil {
//		return err
//	}
//	if res.Changed {
//		// Read normalized NCHW tensor from res.Buffer.Contents().
//	}
//
// The zero value of [Pipeline] is not usable; create one with [NewPipeline] and
// release its Metal resources with [Pipeline.Close].
package screentensor
