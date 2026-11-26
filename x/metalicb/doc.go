//go:build darwin

// Package metalicb provides a zero-cgo wrapper around Metal compute
// [metal.MTLIndirectCommandBuffer] graphs for single-replay N-layer dispatch
// workloads.
//
// Encode a sequence of compute dispatches once on the CPU with
// [Graph.SetComputeDispatch], optionally compact the buffer with
// [Graph.Optimize], and replay the entire graph on subsequent steps with a
// single [Graph.Replay] call:
//
//	dev := metal.MTLCreateSystemDefaultDevice()
//	g, err := metalicb.NewGraph(dev, metalicb.Config{
//		MaxCommands:      32,
//		MaxKernelBuffers: 4,
//	})
//	if err != nil {
//		return err
//	}
//	defer g.Close()
//
//	// Encode dispatches 0..31 once, then replay on each command buffer:
//	//   g.SetComputeDispatch(i, pipe, bindings, grid, tg)
//	//   g.Replay(computeEncoder, resources)
//
// Compute pipelines bound inside a [Graph] must be compiled with
// SupportIndirectCommandBuffers enabled (see [NewComputePipeline]).
//
// The zero value of [Graph] is not usable; construct one with [NewGraph] and
// release the underlying Metal object with [Graph.Close].
package metalicb
