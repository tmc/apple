// Package quant implements reference sub-byte quantization codecs, memory
// footprint modeling, and quality metrics for Apple Silicon MoE inference.
//
// It provides four complementary building blocks:
//
//   - Group-affine quantization ([GroupAffine]) for 2-, 3-, and 4-bit weights
//     with per-group scale and zero-point, plus block-32 randomized Walsh-Hadamard
//     incoherence processing ([Hadamard32]), matching Uzu's Mirai-M 4-bit format.
//   - Zero-LUT hash-trellis quantization ([TrellisMatrix]) implementing the
//     Tape-2 bit-reversed state stream and algebraic Gaussian hash codebook used
//     by Uzu's Mirai-S (QTIP-style) format.
//   - Scalar lookup-table (palettized) quantization ([LUTMatrix]) for comparing
//     codebook-table schemes (such as MPSNDArrayLUTDequantize and ANE palettization)
//     against compute-only dequantization.
//   - MoE memory footprint calculation ([MoESpec.Footprint]) and quality metrics
//     ([MSE], [SQNRdB], [ForwardKL]) aligned with the Phase 0 benchmark protocol.
package quant
