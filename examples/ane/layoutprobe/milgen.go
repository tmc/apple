package main

import (
	"fmt"

	"github.com/tmc/apple/x/ane/mil"
)

// genConvFP16 emits a 1x1 fp16 convolution: [1, inCh, 1, spatial] -> [1, outCh, 1, spatial].
func genConvFP16(inCh, outCh, spatial int) string {
	return mil.GenConvFP16IO(inCh, outCh, spatial)
}

// genConvSliceWidthFP16 emits a 1x1 fp16 convolution on [1, inCh, 1, inW]
// followed by slice_by_size along the width axis to [1, outCh, 1, outW].
// inW must be >= outW.
func genConvSliceWidthFP16(inCh, outCh, inW, outW int) string {
	return fmt.Sprintf(`program(1.3)
%[1]s
{
    func main<ios18>(tensor<fp16, [1, %[2]d, 1, %[4]d]> x) {
        string c_pad_type = const()[name = string("c_pad_type"), val = string("valid")];
        tensor<int32, [2]> c_strides = const()[name = string("c_strides"), val = tensor<int32, [2]>([1, 1])];
        tensor<int32, [4]> c_pad = const()[name = string("c_pad"), val = tensor<int32, [4]>([0, 0, 0, 0])];
        tensor<int32, [2]> c_dilations = const()[name = string("c_dilations"), val = tensor<int32, [2]>([1, 1])];
        int32 c_groups = const()[name = string("c_groups"), val = int32(1)];
        tensor<fp16, [%[3]d, %[2]d, 1, 1]> W = const()[name = string("W"), val = tensor<fp16, [%[3]d, %[2]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/weight.bin"), offset = uint64(64)))];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> full = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = W, x = x)[name = string("conv")];
        tensor<int32, [4]> s_begin = const()[name = string("s_begin"), val = tensor<int32, [4]>([0, 0, 0, 0])];
        tensor<int32, [4]> s_size = const()[name = string("s_size"), val = tensor<int32, [4]>([1, %[3]d, 1, %[5]d])];
        tensor<fp16, [1, %[3]d, 1, %[5]d]> y = slice_by_size(x = full, begin = s_begin, size = s_size)[name = string("slice_out")];
    } -> (y);
}
`, mil.BuildInfo, inCh, outCh, inW, outW)
}

// genConvPadWidthFP16 emits a 1x1 fp16 convolution on [1, inCh, 1, inW]
// followed by width-axis concat with a constant zero blob to [1, outCh, 1, outW].
// When inW == outW, it emits a plain 1x1 conv without concat.
func genConvPadWidthFP16(inCh, outCh, inW, outW int) string {
	if inW == outW {
		return genConvFP16(inCh, outCh, inW)
	}
	padW := outW - inW
	return fmt.Sprintf(`program(1.3)
%[1]s
{
    func main<ios18>(tensor<fp16, [1, %[2]d, 1, %[4]d]> x) {
        string c_pad_type = const()[name = string("c_pad_type"), val = string("valid")];
        tensor<int32, [2]> c_strides = const()[name = string("c_strides"), val = tensor<int32, [2]>([1, 1])];
        tensor<int32, [4]> c_pad = const()[name = string("c_pad"), val = tensor<int32, [4]>([0, 0, 0, 0])];
        tensor<int32, [2]> c_dilations = const()[name = string("c_dilations"), val = tensor<int32, [2]>([1, 1])];
        int32 c_groups = const()[name = string("c_groups"), val = int32(1)];
        tensor<fp16, [%[3]d, %[2]d, 1, 1]> W = const()[name = string("W"), val = tensor<fp16, [%[3]d, %[2]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/weight.bin"), offset = uint64(64)))];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> y_in = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = W, x = x)[name = string("conv")];
        tensor<fp16, [1, %[3]d, 1, %[6]d]> zpad = const()[name = string("zpad"), val = tensor<fp16, [1, %[3]d, 1, %[6]d]>(BLOBFILE(path = string("@model_path/weights/zpad.bin"), offset = uint64(64)))];
        int32 c_axis = const()[name = string("c_axis"), val = int32(3)];
        bool c_interleave = const()[name = string("c_interleave"), val = bool(false)];
        tensor<fp16, [1, %[3]d, 1, %[5]d]> y = concat(axis = c_axis, interleave = c_interleave, values = (y_in, zpad))[name = string("pad_cat")];
    } -> (y);
}
`, mil.BuildInfo, inCh, outCh, inW, outW, padW)
}

// genFusedQKVFP16 emits three parallel 1x1 projections (Q, K, V) with distinct
// output channel widths concatenated along axis 1:
// [1, inCh, 1, spatial] -> [1, qOut+kOut+vOut, 1, spatial].
func genFusedQKVFP16(inCh, qOut, kOut, vOut, spatial int) string {
	totalOut := qOut + kOut + vOut
	return fmt.Sprintf(`program(1.3)
%[1]s
{
    func main<ios18>(tensor<fp16, [1, %[2]d, 1, %[6]d]> x) {
        string c_pad_type = const()[name = string("c_pad_type"), val = string("valid")];
        tensor<int32, [2]> c_strides = const()[name = string("c_strides"), val = tensor<int32, [2]>([1, 1])];
        tensor<int32, [4]> c_pad = const()[name = string("c_pad"), val = tensor<int32, [4]>([0, 0, 0, 0])];
        tensor<int32, [2]> c_dilations = const()[name = string("c_dilations"), val = tensor<int32, [2]>([1, 1])];
        int32 c_groups = const()[name = string("c_groups"), val = int32(1)];
        tensor<fp16, [%[3]d, %[2]d, 1, 1]> Wq = const()[name = string("Wq"), val = tensor<fp16, [%[3]d, %[2]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/wq.bin"), offset = uint64(64)))];
        tensor<fp16, [%[4]d, %[2]d, 1, 1]> Wk = const()[name = string("Wk"), val = tensor<fp16, [%[4]d, %[2]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/wk.bin"), offset = uint64(64)))];
        tensor<fp16, [%[5]d, %[2]d, 1, 1]> Wv = const()[name = string("Wv"), val = tensor<fp16, [%[5]d, %[2]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/wv.bin"), offset = uint64(64)))];
        tensor<fp16, [1, %[3]d, 1, %[6]d]> q = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = Wq, x = x)[name = string("conv_q")];
        tensor<fp16, [1, %[4]d, 1, %[6]d]> k = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = Wk, x = x)[name = string("conv_k")];
        tensor<fp16, [1, %[5]d, 1, %[6]d]> v = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = Wv, x = x)[name = string("conv_v")];
        int32 c_axis = const()[name = string("c_axis"), val = int32(1)];
        bool c_interleave = const()[name = string("c_interleave"), val = bool(false)];
        tensor<fp16, [1, %[7]d, 1, %[6]d]> y = concat(axis = c_axis, interleave = c_interleave, values = (q, k, v))[name = string("qkv_cat")];
    } -> (y);
}
`, mil.BuildInfo, inCh, qOut, kOut, vOut, spatial, totalOut)
}

// genSwiGLUFFNFP16 emits a SwiGLU FFN without residual add:
// y = Wd(silu(Wg(x)) * Wu(x)).
func genSwiGLUFFNFP16(dim, hidden, spatial int) string {
	return fmt.Sprintf(`program(1.3)
%[1]s
{
    func main<ios18>(tensor<fp16, [1, %[2]d, 1, %[4]d]> x) {
        string c_pad_type = const()[name = string("c_pad_type"), val = string("valid")];
        tensor<int32, [2]> c_strides = const()[name = string("c_strides"), val = tensor<int32, [2]>([1, 1])];
        tensor<int32, [4]> c_pad = const()[name = string("c_pad"), val = tensor<int32, [4]>([0, 0, 0, 0])];
        tensor<int32, [2]> c_dilations = const()[name = string("c_dilations"), val = tensor<int32, [2]>([1, 1])];
        int32 c_groups = const()[name = string("c_groups"), val = int32(1)];
        tensor<fp16, [%[3]d, %[2]d, 1, 1]> Wg = const()[name = string("Wg"), val = tensor<fp16, [%[3]d, %[2]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/wg.bin"), offset = uint64(64)))];
        tensor<fp16, [%[3]d, %[2]d, 1, 1]> Wu = const()[name = string("Wu"), val = tensor<fp16, [%[3]d, %[2]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/wu.bin"), offset = uint64(64)))];
        tensor<fp16, [%[2]d, %[3]d, 1, 1]> Wd = const()[name = string("Wd"), val = tensor<fp16, [%[2]d, %[3]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/wd.bin"), offset = uint64(64)))];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> gate = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = Wg, x = x)[name = string("conv_gate")];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> up = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = Wu, x = x)[name = string("conv_up")];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> sig = sigmoid(x = gate)[name = string("sig")];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> silu = mul(x = gate, y = sig)[name = string("silu")];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> fused = mul(x = silu, y = up)[name = string("fused")];
        tensor<fp16, [1, %[2]d, 1, %[4]d]> y = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = Wd, x = fused)[name = string("conv_down")];
    } -> (y);
}
`, mil.BuildInfo, dim, hidden, spatial)
}

// genSwiGLUFFNResAddFP16 emits a two-input fused SwiGLU FFN + residual add:
// y = xres + Wd(silu(Wg(xnorm)) * Wu(xnorm)).
func genSwiGLUFFNResAddFP16(dim, hidden, spatial int) string {
	return fmt.Sprintf(`program(1.3)
%[1]s
{
    func main<ios18>(tensor<fp16, [1, %[2]d, 1, %[4]d]> xnorm, tensor<fp16, [1, %[2]d, 1, %[4]d]> xres) {
        string c_pad_type = const()[name = string("c_pad_type"), val = string("valid")];
        tensor<int32, [2]> c_strides = const()[name = string("c_strides"), val = tensor<int32, [2]>([1, 1])];
        tensor<int32, [4]> c_pad = const()[name = string("c_pad"), val = tensor<int32, [4]>([0, 0, 0, 0])];
        tensor<int32, [2]> c_dilations = const()[name = string("c_dilations"), val = tensor<int32, [2]>([1, 1])];
        int32 c_groups = const()[name = string("c_groups"), val = int32(1)];
        tensor<fp16, [%[3]d, %[2]d, 1, 1]> Wg = const()[name = string("Wg"), val = tensor<fp16, [%[3]d, %[2]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/wg.bin"), offset = uint64(64)))];
        tensor<fp16, [%[3]d, %[2]d, 1, 1]> Wu = const()[name = string("Wu"), val = tensor<fp16, [%[3]d, %[2]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/wu.bin"), offset = uint64(64)))];
        tensor<fp16, [%[2]d, %[3]d, 1, 1]> Wd = const()[name = string("Wd"), val = tensor<fp16, [%[2]d, %[3]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/wd.bin"), offset = uint64(64)))];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> gate = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = Wg, x = xnorm)[name = string("conv_gate")];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> up = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = Wu, x = xnorm)[name = string("conv_up")];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> sig = sigmoid(x = gate)[name = string("sig")];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> silu = mul(x = gate, y = sig)[name = string("silu")];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> fused = mul(x = silu, y = up)[name = string("fused")];
        tensor<fp16, [1, %[2]d, 1, %[4]d]> ffn = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = Wd, x = fused)[name = string("conv_down")];
        tensor<fp16, [1, %[2]d, 1, %[4]d]> y = add(x = xres, y = ffn)[name = string("res_add")];
    } -> (y);
}
`, mil.BuildInfo, dim, hidden, spatial)
}

// genChunkedFFNAccumFP16 emits one chunk of an accumulator-chain SwiGLU FFN.
// Input packed has shape [1, 2*dim, 1, spatial] = channel-concat(x, acc).
// Output has shape [1, dim, 1, spatial] = acc + Wd_chunk(silu(Wg_chunk(x)) * Wu_chunk(x)).
func genChunkedFFNAccumFP16(dim, chunkHidden, spatial int) string {
	packedCh := 2 * dim
	return fmt.Sprintf(`program(1.3)
%[1]s
{
    func main<ios18>(tensor<fp16, [1, %[5]d, 1, %[4]d]> packed) {
        tensor<int32, [4]> bx = const()[name = string("bx"), val = tensor<int32, [4]>([0, 0, 0, 0])];
        tensor<int32, [4]> ba = const()[name = string("ba"), val = tensor<int32, [4]>([0, %[2]d, 0, 0])];
        tensor<int32, [4]> sz = const()[name = string("sz"), val = tensor<int32, [4]>([1, %[2]d, 1, %[4]d])];
        tensor<fp16, [1, %[2]d, 1, %[4]d]> x = slice_by_size(x = packed, begin = bx, size = sz)[name = string("slice_x")];
        tensor<fp16, [1, %[2]d, 1, %[4]d]> acc = slice_by_size(x = packed, begin = ba, size = sz)[name = string("slice_acc")];
        string c_pad_type = const()[name = string("c_pad_type"), val = string("valid")];
        tensor<int32, [2]> c_strides = const()[name = string("c_strides"), val = tensor<int32, [2]>([1, 1])];
        tensor<int32, [4]> c_pad = const()[name = string("c_pad"), val = tensor<int32, [4]>([0, 0, 0, 0])];
        tensor<int32, [2]> c_dilations = const()[name = string("c_dilations"), val = tensor<int32, [2]>([1, 1])];
        int32 c_groups = const()[name = string("c_groups"), val = int32(1)];
        tensor<fp16, [%[3]d, %[2]d, 1, 1]> Wg = const()[name = string("Wg"), val = tensor<fp16, [%[3]d, %[2]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/wg.bin"), offset = uint64(64)))];
        tensor<fp16, [%[3]d, %[2]d, 1, 1]> Wu = const()[name = string("Wu"), val = tensor<fp16, [%[3]d, %[2]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/wu.bin"), offset = uint64(64)))];
        tensor<fp16, [%[2]d, %[3]d, 1, 1]> Wd = const()[name = string("Wd"), val = tensor<fp16, [%[2]d, %[3]d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/wd.bin"), offset = uint64(64)))];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> gate = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = Wg, x = x)[name = string("conv_gate")];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> up = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = Wu, x = x)[name = string("conv_up")];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> sig = sigmoid(x = gate)[name = string("sig")];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> silu = mul(x = gate, y = sig)[name = string("silu")];
        tensor<fp16, [1, %[3]d, 1, %[4]d]> fused = mul(x = silu, y = up)[name = string("fused")];
        tensor<fp16, [1, %[2]d, 1, %[4]d]> partial = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = Wd, x = fused)[name = string("conv_down")];
        tensor<fp16, [1, %[2]d, 1, %[4]d]> y = add(x = acc, y = partial)[name = string("accum_add")];
    } -> (y);
}
`, mil.BuildInfo, dim, chunkHidden, spatial, packedCh)
}
