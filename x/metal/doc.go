//go:build darwin

// Package metal provides high-level Metal compute ergonomics built on
// [github.com/tmc/apple/metal].
//
// It offers:
//   - [Device] for managing a Metal device and default command queue
//   - [Compiler] for compiling and caching compute pipelines by source digest
//   - [SetScalar], [Threads], and [Threadgroups] for safe kernel dispatch
//   - [WaitCommandBuffer] and [CommandBufferError] for terminal wait handling
//   - [GPUTiming] and [CommandBufferTiming] for zero-overhead GPU timestamps
//   - [StartCapture] and [CaptureSession] for programmatic .gputrace capture
//
// Basic usage:
//
//	dev, err := metal.NewDevice()
//	if err != nil {
//		return err
//	}
//	defer dev.Close()
//
//	compiler, err := metal.NewCompiler(dev.Raw())
//	if err != nil {
//		return err
//	}
//	defer compiler.Close()
//
//	pso, err := compiler.Compile(mslSource, "my_kernel")
//	if err != nil {
//		return err
//	}
//
// The zero values of [Device], [Compiler], and [CaptureSession] are not usable;
// construct them with [NewDevice]/[WrapDevice], [NewCompiler], and
// [StartCapture] respectively.
//
// # Related Packages
//
// Sibling packages under github.com/tmc/apple/x accept [github.com/tmc/apple/metal.MTLDevice]
// directly (obtained via [Device.Raw]) and cover specialized Metal features:
//
//   - github.com/tmc/apple/x/metal4: Metal 4 command buffers, tensors, and residency
//   - github.com/tmc/apple/x/metalcache: on-disk MTLBinaryArchive pipeline caching
//   - github.com/tmc/apple/x/metalcounters: GPU hardware counter sampling
//   - github.com/tmc/apple/x/metalheap: MTLHeap sub-allocation and residency sets
//   - github.com/tmc/apple/x/metalicb: indirect command buffer graphs
//   - github.com/tmc/apple/x/metalio: Metal fast resource loading (MTLIOCommandQueue)
//   - github.com/tmc/apple/x/metalmem: typed unified-memory buffers, arenas, and tracking
//   - github.com/tmc/apple/x/gpureplay: headless MTLReplayer trace profiling
package metal
