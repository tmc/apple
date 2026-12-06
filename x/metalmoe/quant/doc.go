// Package quant implements reference sub-byte quantization codecs, zero-copy
// mmap safetensors loading, memory footprint modeling, and quality metrics for
// Apple Silicon MoE inference.
//
// It provides five complementary building blocks:
//
//   - Zero-copy, mmap-backed safetensors reading ([OpenSafetensors],
//     [SafetensorsFile], [ParameterTree]) and Uzu MoE layer loading
//     ([LoadUzuMoELayer], [AnalyzeSafetensors]) using only the standard library
//     and syscall.Mmap.
//   - Group-affine quantization ([GroupAffine]) for 2-, 3-, and 4-bit weights
//     with per-group scale and zero-point, plus block-32 randomized Walsh-Hadamard
//     incoherence processing ([Hadamard32]), matching Uzu's Mirai-M 4-bit format.
//   - Zero-LUT hash-trellis quantization ([TrellisMatrix]) implementing the
//     Tape-2 bit-reversed state stream, algebraic Gaussian hash codebook, and
//     Kronecker Walsh-Hadamard rotation ([KroneckerHadamard]) used by Uzu's
//     Mirai-S (QTIP-style) format.
//   - Scalar lookup-table (palettized) quantization ([LUTMatrix]) for comparing
//     codebook-table schemes (such as MPSNDArrayLUTDequantize and ANE palettization)
//     against compute-only dequantization.
//   - MoE memory footprint calculation ([MoESpec.Footprint]) and quality metrics
//     ([MSE], [SQNRdB], [ForwardKL]) aligned with the Phase 0 benchmark protocol.
package quant
