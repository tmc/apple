//go:build darwin

// Package metal4 provides a minimal, zero-cgo discipline layer over the Metal 4
// compute and ML bindings in [github.com/tmc/apple/metal].
//
// Metal 4 separates command memory ownership ([metal.MTL4CommandAllocator]),
// resource binding ([metal.MTL4ArgumentTable]), residency ([metal.MTLResidencySet]),
// and synchronization ([metal.MTLSharedEvent]) so hot compute and decode loops
// can reuse command memory without per-step allocations.
//
// Use [Probe] to inspect Metal 4 support on a device without panicking on older
// GPUs or macOS versions. Use [NewCommandContext] (or [NewAllocatorPool] directly)
// to manage a ring of reusable allocators and command buffers, residency sets,
// pre-populated argument tables, and shared-event synchronization:
//
//	dev := metal.MTLCreateSystemDefaultDevice()
//	if !metal4.Probe(dev).Ready() {
//		return
//	}
//	ctx, err := metal4.NewCommandContext(dev, metal4.Options{RingDepth: 3})
//	if err != nil {
//		return
//	}
//	defer ctx.Close()
//
//	slot, err := ctx.Acquire(metal4.DefaultTimeout)
//	if err != nil {
//		return
//	}
//	slot.Begin()
//	enc := slot.CommandBuffer.ComputeCommandEncoder()
//	// ... encode dispatches and barriers ...
//	enc.EndEncoding()
//	slot.End()
//	_ = ctx.CommitAndWait(slot, metal4.DefaultTimeout)
//
// Use [NewTensor] to allocate resident [metal.MTLTensor] resources (standalone
// or buffer-backed), and [CommandContext.NewMLPipelineFromURL] /
// [CommandContext.NewMLPipeline] with [Slot.NewMLEncoder] or
// [CommandContext.DispatchML] to compile and execute Metal 4 machine learning
// networks via [metal.MTL4MachineLearningCommandEncoder]. On macOS 26.6.2,
// Metal loads compiled .mtlpackage directories produced from Core ML
// .mlpackage inputs by [BuildMLPackage] (xcrun metal-package-builder -ml).
//
// The zero values of [AllocatorPool], [CommandContext], [Tensor], and
// [MLPipeline] are not usable; construct them with their New functions, and
// release residency resources with Close when finished.
package metal4
