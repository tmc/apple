// Package qwen4 runs greedy batch-1 decoding of the hybrid Qwen4-35B-A3B
// model stored in Uzu's Mirai-S safetensors format.
//
// The model has 40 layers: 30 Gated DeltaNet mixers, 10 gated attention
// mixers (layers 3, 7, ..., 39), a 256-expert top-8 MoE with one shared
// expert in every layer, a 4-stream gated residual, and a hashed n-gram
// embedding injected before layer 1. Dense projections are QTIP Gaussian
// trellis codes behind a Kronecker-Hadamard input rotation; the rest is
// BF16 or F32.
//
// [Model.Step] computes everything on the CPU, following the semantics of
// Uzu's kernels. With [FP32] numerics (the default) every activation stays
// float32; with [UzuLike] it also applies Uzu's BF16 activation rounding,
// int8 trellis-input quantization, and int8 KV quantization. An [MoE]
// implementation can replace the CPU expert layer; see [NewGPUMoE] for the
// x/metalmoe megakernel.
//
// Sparse-attention block selection is not implemented: Uzu attends to every
// key until a sequence holds more than token_budget (2048) tokens, and
// [Model.Step] returns an error past that length.
//
// Basic usage:
//
//	m, err := qwen4.Open(path)
//	if err != nil {
//		return err
//	}
//	defer m.Close()
//	ids, err := m.Generate(promptIDs, 64, nil)
package qwen4
