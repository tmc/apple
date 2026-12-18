package mil

import (
	"fmt"
	"math"
)

// buildInfo matches the format expected by the ANE MIL parser.
const buildInfo = `[buildInfo = dict<string, string>({{"coremlc-component-MIL", "3510.2.1"}, {"coremlc-version", "3505.4.1"}, {"coremltools-component-milinternal", ""}, {"coremltools-version", "9.0"}})]`

// BuildInfo is the build-information line every generated MIL program carries.
// It is exported for callers that emit their own MIL text, so hand-written
// programs do not drift from the generated ones on parser metadata.
const BuildInfo = buildInfo

// GenConv generates a MIL text for a 1×1 convolution kernel with fp16 internal computation.
// inCh and outCh are channel counts; spatial is the spatial dimension (1 for vectors).
func GenConv(inCh, outCh, spatial int) string {
	return fmt.Sprintf(`program(1.3)
%s
{
    func main<ios18>(tensor<fp32, [1, %d, 1, %d]> x) {
        string c_pad_type = const()[name = string("c_pad_type"), val = string("valid")];
        tensor<int32, [2]> c_strides = const()[name = string("c_strides"), val = tensor<int32, [2]>([1, 1])];
        tensor<int32, [4]> c_pad = const()[name = string("c_pad"), val = tensor<int32, [4]>([0, 0, 0, 0])];
        tensor<int32, [2]> c_dilations = const()[name = string("c_dilations"), val = tensor<int32, [2]>([1, 1])];
        int32 c_groups = const()[name = string("c_groups"), val = int32(1)];
        string to_fp16 = const()[name = string("to_fp16"), val = string("fp16")];
        tensor<fp16, [1, %d, 1, %d]> x16 = cast(dtype = to_fp16, x = x)[name = string("cast_in")];
        tensor<fp16, [%d, %d, 1, 1]> W = const()[name = string("W"), val = tensor<fp16, [%d, %d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/weight.bin"), offset = uint64(64)))];
        tensor<fp16, [1, %d, 1, %d]> y16 = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = W, x = x16)[name = string("conv")];
        string to_fp32 = const()[name = string("to_fp32"), val = string("fp32")];
        tensor<fp32, [1, %d, 1, %d]> y = cast(dtype = to_fp32, x = y16)[name = string("cast_out")];
    } -> (y);
}
`, buildInfo,
		inCh, spatial, // input shape
		inCh, spatial, // x16 shape
		outCh, inCh, // weight shape
		outCh, inCh, // weight shape (repeated in BLOBFILE ref)
		outCh, spatial, // y16 shape
		outCh, spatial, // y shape
	)
}

// GenConvFP32 generates a MIL text for a 1×1 convolution with fp32 weights (no casting).
func GenConvFP32(inCh, outCh, spatial int) string {
	return fmt.Sprintf(`program(1.3)
%s
{
    func main<ios18>(tensor<fp32, [1, %d, 1, %d]> x) {
        string c_pad_type = const()[name = string("c_pad_type"), val = string("valid")];
        tensor<int32, [2]> c_strides = const()[name = string("c_strides"), val = tensor<int32, [2]>([1, 1])];
        tensor<int32, [4]> c_pad = const()[name = string("c_pad"), val = tensor<int32, [4]>([0, 0, 0, 0])];
        tensor<int32, [2]> c_dilations = const()[name = string("c_dilations"), val = tensor<int32, [2]>([1, 1])];
        int32 c_groups = const()[name = string("c_groups"), val = int32(1)];
        tensor<fp16, [%d, %d, 1, 1]> W = const()[name = string("W"), val = tensor<fp16, [%d, %d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/weight.bin"), offset = uint64(64)))];
        string to_fp16 = const()[name = string("to_fp16"), val = string("fp16")];
        tensor<fp16, [1, %d, 1, %d]> x16 = cast(dtype = to_fp16, x = x)[name = string("cast_in")];
        tensor<fp16, [1, %d, 1, %d]> y16 = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = W, x = x16)[name = string("conv")];
        string to_fp32 = const()[name = string("to_fp32"), val = string("fp32")];
        tensor<fp32, [1, %d, 1, %d]> y = cast(dtype = to_fp32, x = y16)[name = string("cast_out")];
    } -> (y);
}
`, buildInfo,
		inCh, spatial, // input
		outCh, inCh, // weight shape
		outCh, inCh, // weight BLOBFILE ref
		inCh, spatial, // x16
		outCh, spatial, // y16
		outCh, spatial, // y
	)
}

// GenMatmul generates a MIL text for a matrix multiplication as a 1×1 convolution.
// This is equivalent to y = x @ W^T for [batch, inCh] -> [batch, outCh].
func GenMatmul(inCh, outCh, spatial int) string {
	return GenConv(inCh, outCh, spatial)
}

// GenIdentity generates a MIL text for an identity operation (1×1 conv with identity weights).
func GenIdentity(channels, spatial int) string {
	return GenConv(channels, channels, spatial)
}

// GenIdentityFP16IO generates a MIL text for an identity operation with fp16 I/O
// (no fp32 casts, the ANE reads and writes fp16 directly).
func GenIdentityFP16IO(channels, spatial int) string {
	return GenConvFP16IO(channels, channels, spatial)
}

// GenConvFP16IO generates a MIL text for a 1×1 convolution with fp16 I/O (no casts).
func GenConvFP16IO(inCh, outCh, spatial int) string {
	return fmt.Sprintf(`program(1.3)
%s
{
    func main<ios18>(tensor<fp16, [1, %d, 1, %d]> x) {
        string c_pad_type = const()[name = string("c_pad_type"), val = string("valid")];
        tensor<int32, [2]> c_strides = const()[name = string("c_strides"), val = tensor<int32, [2]>([1, 1])];
        tensor<int32, [4]> c_pad = const()[name = string("c_pad"), val = tensor<int32, [4]>([0, 0, 0, 0])];
        tensor<int32, [2]> c_dilations = const()[name = string("c_dilations"), val = tensor<int32, [2]>([1, 1])];
        int32 c_groups = const()[name = string("c_groups"), val = int32(1)];
        tensor<fp16, [%d, %d, 1, 1]> W = const()[name = string("W"), val = tensor<fp16, [%d, %d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/weight.bin"), offset = uint64(64)))];
        tensor<fp16, [1, %d, 1, %d]> y = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = W, x = x)[name = string("conv")];
    } -> (y);
}
`, buildInfo,
		inCh, spatial, // input shape
		outCh, inCh, // weight shape
		outCh, inCh, // weight shape (repeated)
		outCh, spatial, // output shape
	)
}

// GenScaleFP16IO generates a MIL text for a simple multiplication (1 channel, S spatial).
// Each spatial element is multiplied by the scalar weight.
func GenScaleFP16IO(spatial int) string {
	return fmt.Sprintf(`program(1.3)
%s
{
    func main<ios18>(tensor<fp16, [1, 1, 1, %d]> x) {
        string c_pad_type = const()[name = string("c_pad_type"), val = string("valid")];
        tensor<int32, [2]> c_strides = const()[name = string("c_strides"), val = tensor<int32, [2]>([1, 1])];
        tensor<int32, [4]> c_pad = const()[name = string("c_pad"), val = tensor<int32, [4]>([0, 0, 0, 0])];
        tensor<int32, [2]> c_dilations = const()[name = string("c_dilations"), val = tensor<int32, [2]>([1, 1])];
        int32 c_groups = const()[name = string("c_groups"), val = int32(1)];
        tensor<fp16, [1, 1, 1, 1]> W = const()[name = string("W"), val = tensor<fp16, [1, 1, 1, 1]>(BLOBFILE(path = string("@model_path/weights/weight.bin"), offset = uint64(64)))];
        tensor<fp16, [1, 1, 1, %d]> y = conv(dilations = c_dilations, groups = c_groups, pad = c_pad, pad_type = c_pad_type, strides = c_strides, weight = W, x = x)[name = string("conv")];
    } -> (y);
}
`, buildInfo, spatial, spatial)
}

// BuildWeightBlob constructs the binary weight blob for MIL compilation.
//
// weights must have exactly outCh*inCh elements (OIHW layout, H=W=1). The
// result is a one-entry MIL Blob Storage v2 file whose BLOBFILE offset is 64.
func BuildWeightBlob(weights []float32, outCh, inCh int) ([]byte, error) {
	expected := outCh * inCh
	if len(weights) != expected {
		return nil, fmt.Errorf("mil: weight count %d != outCh*inCh (%d*%d = %d)", len(weights), outCh, inCh, expected)
	}
	return fp16Blob(fp16Bytes(weights)), nil
}

// BuildIdentityWeightBlob builds weights for an identity convolution (I matrix).
func BuildIdentityWeightBlob(channels int) ([]byte, error) {
	weights := make([]float32, channels*channels)
	for i := range channels {
		weights[i*channels+i] = 1.0
	}
	return BuildWeightBlob(weights, channels, channels)
}

func float32ToFP16(f float32) uint16 {
	b := math.Float32bits(f)
	sign := uint16(b>>16) & 0x8000
	exp := int32((b>>23)&0xFF) - 127
	frac := b & 0x7FFFFF

	switch {
	case exp == 128:
		if frac == 0 {
			return sign | 0x7C00
		}
		// Quiet NaN carrying the high payload bits. The 0x7E00 keeps the
		// mantissa nonzero so a payload that shifts away cannot turn the
		// result into an infinity.
		return sign | 0x7E00 | uint16(frac>>13)&0x01FF
	case exp >= 16:
		return sign | 0x7C00
	case exp >= -14:
		e := uint32(exp + 15)
		m := frac >> 13
		if r := frac & 0x1FFF; r > 0x1000 || (r == 0x1000 && m&1 == 1) {
			m++
			if m == 0x400 {
				// The mantissa carried out; the exponent absorbs it, and
				// may itself overflow to infinity.
				m = 0
				e++
				if e == 31 {
					return sign | 0x7C00
				}
			}
		}
		return sign | uint16(e<<10) | uint16(m)
	case exp >= -25:
		// Gradual underflow. Restore the implicit leading bit and shift
		// down to the fixed subnormal exponent, rounding to nearest even.
		// A mantissa that carries all the way up lands exactly on the
		// smallest normal, which is the correct encoding.
		m := frac | 0x800000
		shift := uint32(-exp - 1)
		q := m >> shift
		half := uint32(1) << (shift - 1)
		if r := m & (half<<1 - 1); r > half || (r == half && q&1 == 1) {
			q++
		}
		return sign | uint16(q)
	default:
		return sign
	}
}

// GenRMSNorm generates an overflow-safe fp16 RMSNorm program.
//
// Divide x and sqrt(eps) by the same per-column scale before squaring.
// This preserves the ratio x/sqrt(mean(x²)+eps) for small inputs too.
//
// The program takes a single fp16 tensor input [1, channels, 1, spatial] and produces
// the same shape output. The weight vector is loaded from a BLOBFILE.
//
// Two spellings here are load-bearing, and getting either wrong fails the whole
// program with ANECCompile() FAILED and no further detail.
//
// Both reductions bind keep_dims to a named const. The ANE compiler rejects a
// reduce whose keep_dims is an inline bool literal; axes may be inline. This
// held for reduce_max, reduce_mean, reduce_min, reduce_sum and reduce_l2_norm,
// each of which compiles with a const keep_dims and fails with an inline one.
// reduce_prod fails either way and is not supported at all.
//
// The weight is declared [1, channels, 1, 1] rather than [channels]. A rank-1
// weight is rejected even though it broadcasts correctly on paper. Rank alone is
// not the criterion: [1, 1, 1, spatial] is rejected too.
func GenRMSNorm(channels, spatial int, eps float64) string {
	return fmt.Sprintf(`program(1.3)
%s
{
    func main<ios18>(tensor<fp16, [1, %d, 1, %d]> x) {
        bool kd = const()[name = string("kd"), val = bool(true)];
        tensor<fp16, [1, %d, 1, %d]> abs_x = abs(x = x)[name = string("abs")];
        tensor<fp16, [1, 1, 1, %d]> max_abs = reduce_max(axes = tensor<int32, [1]>([1]), keep_dims = kd, x = abs_x)[name = string("reduce_max")];
        fp16 c_eps_floor = const()[name = string("c_eps_floor"), val = fp16(%e)];
        tensor<fp16, [1, 1, 1, %d]> safe_max = maximum(x = max_abs, y = c_eps_floor)[name = string("safe_max")];
        tensor<fp16, [1, %d, 1, %d]> x_normed = real_div(x = x, y = safe_max)[name = string("norm_div")];
        tensor<fp16, [1, %d, 1, %d]> x_sq = square(x = x_normed)[name = string("square")];
        tensor<fp16, [1, 1, 1, %d]> mean_sq = reduce_mean(axes = tensor<int32, [1]>([1]), keep_dims = kd, x = x_sq)[name = string("reduce_mean")];
        tensor<fp16, [1, 1, 1, %d]> ratio = real_div(x = c_eps_floor, y = safe_max)[name = string("ratio")];
        tensor<fp16, [1, 1, 1, %d]> c_eps = square(x = ratio)[name = string("scaled_eps")];
        tensor<fp16, [1, 1, 1, %d]> mean_sq_eps = add(x = mean_sq, y = c_eps)[name = string("add_eps")];
        tensor<fp16, [1, 1, 1, %d]> rms_normed = sqrt(x = mean_sq_eps)[name = string("sqrt")];
        tensor<fp16, [1, %d, 1, %d]> x_div_rms = real_div(x = x_normed, y = rms_normed)[name = string("rms_div")];
        tensor<fp16, [1, %d, 1, 1]> W = const()[name = string("W"), val = tensor<fp16, [1, %d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/weight.bin"), offset = uint64(64)))];
        tensor<fp16, [1, %d, 1, %d]> y = mul(x = x_div_rms, y = W)[name = string("mul_weight")];
    } -> (y);
}
`, buildInfo,
		channels, spatial, // input shape
		channels, spatial, // abs shape
		spatial,           // reduce_max output
		math.Sqrt(eps),    // epsilon in input units
		spatial,           // safe_max
		channels, spatial, // x_normed
		channels, spatial, // x_sq
		spatial,          // mean_sq
		spatial, spatial, // ratio, c_eps
		spatial,           // mean_sq_eps
		spatial,           // rms_normed (sqrt output)
		channels, spatial, // x_div_rms
		channels,          // weight shape
		channels,          // weight shape (BLOBFILE)
		channels, spatial, // y
	)
}

// BuildWeightBlobV1 constructs a binary weight blob for a flat 1D weight vector.
// Unlike BuildWeightBlob which reshapes to OIHW, this stores raw 1D data
// suitable for RMSNorm weight vectors and other non-convolution weights.
func BuildWeightBlobV1(data []float32) ([]byte, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("mil: empty weight data")
	}
	return fp16Blob(fp16Bytes(data)), nil
}

// GenSDPA generates a MIL text for scaled dot-product attention using the
// native ios18 scaled_dot_product_attention op.
// Inputs: Q, K, V of shape [1, nHeads, seqLen, headDim]. Scale is 1/sqrt(headDim).
//
// The scale is applied by multiplying it into the query rather than by
// passing it to the operator. The ios18 scaled_dot_product_attention
// takes query, key, value and an optional attention mask; a scale
// argument is not part of its signature and the ANE compiler rejects the
// whole program when one is supplied. Pre-scaling the query is
// equivalent, since softmax(s*QK^T) = softmax((s*Q)K^T).
//
// Native scaled_dot_product_attention lowering on ANE requires macOS 26+;
// the macOS 15 ANE compiler rejects it. Use [GenSDPADecomposed] for
// cross-OS portability across macOS 15 and newer releases.
func GenSDPA(headDim, nHeads, seqLen int) string {
	scale := 1.0 / math.Sqrt(float64(headDim))
	return fmt.Sprintf(`program(1.3)
%s
{
    func main<ios18>(tensor<fp16, [1, %d, %d, %d]> Q, tensor<fp16, [1, %d, %d, %d]> K, tensor<fp16, [1, %d, %d, %d]> V) {
        fp16 c_scale = const()[name = string("c_scale"), val = fp16(%e)];
        tensor<fp16, [1, %d, %d, %d]> Qs = mul(x = Q, y = c_scale)[name = string("qscale")];
        tensor<fp16, [1, %d, %d, %d]> y = scaled_dot_product_attention(query = Qs, key = K, value = V)[name = string("sdpa")];
    } -> (y);
}
`, buildInfo,
		nHeads, seqLen, headDim, // Q shape
		nHeads, seqLen, headDim, // K shape
		nHeads, seqLen, headDim, // V shape
		scale,                   // scale value
		nHeads, seqLen, headDim, // scaled query shape
		nHeads, seqLen, headDim, // output shape
	)
}

// GenSDPADecomposed generates a MIL text for scaled dot-product attention
// decomposed into explicit matmul, scale, softmax, and matmul operations.
// Inputs: Q, K, V of shape [1, nHeads, seqLen, headDim]. Scale is 1/sqrt(headDim).
//
// Unlike [GenSDPA], which relies on native scaled_dot_product_attention
// lowering (unsupported by the ANE compiler on macOS 15), this decomposed
// form compiles and runs across macOS 15 and newer releases.
func GenSDPADecomposed(headDim, nHeads, seqLen int) string {
	scale := 1.0 / math.Sqrt(float64(headDim))
	return fmt.Sprintf(`program(1.3)
%s
{
    func main<ios18>(tensor<fp16, [1, %d, %d, %d]> Q, tensor<fp16, [1, %d, %d, %d]> K, tensor<fp16, [1, %d, %d, %d]> V) {
        bool tx = const()[name = string("tx"), val = bool(false)];
        bool ty = const()[name = string("ty"), val = bool(true)];
        fp16 c_scale = const()[name = string("c_scale"), val = fp16(%e)];
        tensor<fp16, [1, %d, %d, %d]> scores = matmul(transpose_x = tx, transpose_y = ty, x = Q, y = K)[name = string("qk")];
        tensor<fp16, [1, %d, %d, %d]> scaled = mul(x = scores, y = c_scale)[name = string("scale")];
        int32 sax = const()[name = string("sax"), val = int32(-1)];
        tensor<fp16, [1, %d, %d, %d]> attn = softmax(axis = sax, x = scaled)[name = string("softmax")];
        tensor<fp16, [1, %d, %d, %d]> y = matmul(transpose_x = tx, transpose_y = tx, x = attn, y = V)[name = string("av")];
    } -> (y);
}
`, buildInfo,
		nHeads, seqLen, headDim, // Q shape
		nHeads, seqLen, headDim, // K shape
		nHeads, seqLen, headDim, // V shape
		scale,                   // scale value
		nHeads, seqLen, seqLen,  // scores shape
		nHeads, seqLen, seqLen,  // scaled shape
		nHeads, seqLen, seqLen,  // attn shape
		nHeads, seqLen, headDim, // output shape
	)
}

// GenReadState generates a MIL text for reading a named state buffer,
// the iOS 18+ form for stateful inference such as a KV cache.
//
// The public [github.com/tmc/apple/x/ane] route cannot execute this program on
// macOS 26.x: it has no tensor input, so that API rejects it before the
// compiler sees it, with "no LiveInputList in model attributes".
//
// The lower-level e5rt route exposes the state as a named inout port. A caller
// can bind one buffer object to that port, compile this reader and an update
// program separately, and observe the updated values through this reader. The
// e5rt state probe verifies that route in a subprocess and checks that both
// compiled bundles have an ANE backend artifact.
//
// See [GenUpdateState] for the matching writer. The generators emit correct
// MIL; their public-model support remains separate from e5rt support.
func GenReadState(name string, shape [4]int) string {
	return fmt.Sprintf(`program(1.3)
%s
{
    func main<ios18>(state<tensor<fp16, [%d, %d, %d, %d]>> %s) {
        tensor<fp16, [%d, %d, %d, %d]> y = read_state(input = %s)[name = string("read_%s")];
    } -> (y);
}
`, buildInfo,
		shape[0], shape[1], shape[2], shape[3], name, // state parameter
		shape[0], shape[1], shape[2], shape[3], // output shape
		name, name,
	)
}

// GenUpdateState generates a MIL text for updating a named state buffer.
// coreml_update_state is a coreml-dialect op that the CoreML backend decomposes
// into write_state followed by read_state, so a serialized program must already
// carry the decomposed form.
//
// It has a tensor input, so it compiles on both routes. Through the public API
// the model reports one input ("value") and one output ("y@output") — the
// state parameter is not among them — and [github.com/tmc/apple/x/ane].Model.Eval
// reaches the driver and fails with ANEProgramProcessRequestDirect status 0x2,
// statusType 0x9, "Program Inference error". Through e5rt the state is a
// named inout port; binding one buffer object to it lets the program execute on
// an ANE-compiled bundle. The e5rt subprocess probe reads the updated buffer
// through a separately compiled [GenReadState] program.
//
// For an in-place read-modify-write cache operation, use [GenAccumulateState].
func GenUpdateState(name string, shape [4]int) string {
	return fmt.Sprintf(`program(1.3)
%s
{
    func main<ios18>(state<tensor<fp16, [%d, %d, %d, %d]>> %s, tensor<fp16, [%d, %d, %d, %d]> value) {
        write_state(input = %s, data = value)[name = string("update_%s_write_state")];
        tensor<fp16, [%d, %d, %d, %d]> y = read_state(input = %s)[name = string("update_%s")];
    } -> (y);
}
`, buildInfo,
		shape[0], shape[1], shape[2], shape[3], name, // state parameter
		shape[0], shape[1], shape[2], shape[3], // input shape
		name, name, // write_state
		shape[0], shape[1], shape[2], shape[3], // output shape
		name, name,
	)
}

// GenAccumulateState generates a stateful MIL program that adds value to the
// current contents of name, writes the sum back, and returns it.
//
// This is the read-modify-write form needed by an in-place cache. The e5rt
// state probe compiles it for ANE and executes two distinct updates through one
// retained inout buffer, then reads the accumulated values through a separately
// compiled [GenReadState] program.
func GenAccumulateState(name string, shape [4]int) string {
	return fmt.Sprintf(`program(1.3)
%s
{
    func main<ios18>(state<tensor<fp16, [%d, %d, %d, %d]>> %s, tensor<fp16, [%d, %d, %d, %d]> value) {
        tensor<fp16, [%d, %d, %d, %d]> old = read_state(input = %s)[name = string("accumulate_%s_read")];
        tensor<fp16, [%d, %d, %d, %d]> sum = add(x = old, y = value)[name = string("accumulate_%s_add")];
        write_state(input = %s, data = sum)[name = string("accumulate_%s_write")];
        tensor<fp16, [%d, %d, %d, %d]> y = read_state(input = %s)[name = string("accumulate_%s_out")];
    } -> (y);
}
`, buildInfo,
		shape[0], shape[1], shape[2], shape[3], name,
		shape[0], shape[1], shape[2], shape[3],
		shape[0], shape[1], shape[2], shape[3], name, name,
		shape[0], shape[1], shape[2], shape[3], name,
		name, name,
		shape[0], shape[1], shape[2], shape[3], name, name,
	)
}

// GenGQAExpand generates a MIL text for expanding KV heads for grouped-query attention.
// It tiles the KV tensor along the head dimension by a factor of qHeads/kvHeads.
func GenGQAExpand(kvHeads, qHeads, headDim, seqLen int) string {
	if kvHeads == 0 {
		kvHeads = 1
	}
	repeatFactor := qHeads / kvHeads
	return fmt.Sprintf(`program(1.3)
%s
{
    func main<ios18>(tensor<fp16, [1, %d, %d, %d]> x) {
        tensor<int32, [4]> c_reps = const()[name = string("c_reps"), val = tensor<int32, [4]>([1, %d, 1, 1])];
        tensor<fp16, [1, %d, %d, %d]> y = tile(reps = c_reps, x = x)[name = string("tile")];
    } -> (y);
}
`, buildInfo,
		kvHeads, seqLen, headDim, // input shape [1, kvHeads, seqLen, headDim]
		repeatFactor,            // tile repeat factor on head dim
		qHeads, seqLen, headDim, // output shape [1, qHeads, seqLen, headDim]
	)
}

func fp16ToFloat32(h uint16) float32 {
	sign := uint32(h>>15) & 1
	exp := uint32(h>>10) & 0x1F
	frac := uint32(h) & 0x3FF

	switch {
	case exp == 0:
		if frac == 0 {
			return math.Float32frombits(sign << 31)
		}
		for frac&0x400 == 0 {
			frac <<= 1
			exp--
		}
		exp++
		frac &= 0x3FF
		fallthrough
	case exp < 31:
		return math.Float32frombits(sign<<31 | (exp+127-15)<<23 | frac<<13)
	case frac == 0:
		return math.Float32frombits(sign<<31 | 0x7F800000)
	default:
		// Quiet the NaN, as the arm64 FCVTL instruction does.
		return math.Float32frombits(sign<<31 | 0x7FC00000 | frac<<13)
	}
}
