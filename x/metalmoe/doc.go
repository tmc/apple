// Package metalmoe implements a persistent Mixture-of-Experts (MoE) decode
// megakernel and a multi-dispatch baseline on Apple Silicon using cgo-free
// Metal bindings from [github.com/tmc/apple/metal].
//
// The layer computes one batch-1 MoE feed-forward step with a shared expert
// and a learned scalar gate on the shared expert output (Qwen3-A3B-like shape):
//
//  1. Router projection and top-k softmax routing over NumExperts experts.
//  2. Shared-expert SwiGLU (gate and up projections) and scalar sigmoid gate.
//  3. Routed top-k expert SwiGLU (gate and up projections).
//  4. Down projections, top-k weighted sum, and scalar-gated shared combine.
//
// In [ModePersistent], a single ComputeCommandEncoder dispatch launches a
// fixed grid of hardware-resident threadgroups that specialize into concurrent
// worker groups for stage 1 (router, shared gate+up, and shared scalar gate),
// synchronize via lightweight device-memory sense barriers, and then
// collaborate across routed experts and the fused down-projection combine.
//
// In [ModeBaseline], the same computation executes as seven sequential
// dispatches on a serial compute encoder, providing an apples-to-apples
// baseline for measuring launch-overhead elimination and stage-1 overlap.
//
// Basic usage:
//
//	cfg := metalmoe.SmallConfig()
//	weights, err := metalmoe.NewSyntheticWeights(cfg)
//	if err != nil {
//		return err
//	}
//	engine, err := metalmoe.NewEngine(cfg, weights)
//	if err != nil {
//		return err
//	}
//	defer engine.Close()
//
//	input := metalmoe.NewSyntheticInput(cfg.HiddenDim, cfg.Seed^1)
//	out, stats, err := engine.Run(input, metalmoe.ModePersistent)
package metalmoe
