package mil

import (
	"fmt"
	"math"
)

// GenLayerNorm generates a MIL text for LayerNorm over the channel axis (axis 1)
// on [1, channels, 1, spatial] FP16 tensors.
//
// Weights live at @model_path/weights/weight.bin (and @model_path/weights/bias.bin
// when withBias is true), each of shape [1, channels, 1, 1].
//
// To avoid FP16 overflow in square() without underflowing on zero or constant
// tokens, centered activations are scaled by safe_max = max(max(|x - mean|), 1.0)
// before squaring.
func GenLayerNorm(channels, spatial int, eps float64, withBias bool) string {
	biasLines := ""
	outVar := "y_scaled"
	if withBias {
		biasLines = fmt.Sprintf(`        tensor<fp16, [1, %d, 1, 1]> B = const()[name = string("B"), val = tensor<fp16, [1, %d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/bias.bin"), offset = uint64(64)))];
        tensor<fp16, [1, %d, 1, %d]> y = add(x = y_scaled, y = B)[name = string("add_bias")];
`, channels, channels, channels, spatial)
		outVar = "y"
	}
	return fmt.Sprintf(`program(1.3)
%s
{
    func main<ios18>(tensor<fp16, [1, %d, 1, %d]> x) {
        bool kd = const()[name = string("kd"), val = bool(true)];
        tensor<int32, [1]> ax = const()[name = string("ax"), val = tensor<int32, [1]>([1])];
        tensor<fp16, [1, 1, 1, %d]> mean = reduce_mean(axes = ax, keep_dims = kd, x = x)[name = string("mean")];
        tensor<fp16, [1, %d, 1, %d]> xc = sub(x = x, y = mean)[name = string("sub_mean")];
        tensor<fp16, [1, %d, 1, %d]> abs_xc = abs(x = xc)[name = string("abs")];
        tensor<fp16, [1, 1, 1, %d]> max_abs = reduce_max(axes = ax, keep_dims = kd, x = abs_xc)[name = string("reduce_max")];
        fp16 c_one = const()[name = string("c_one"), val = fp16(1.0)];
        tensor<fp16, [1, 1, 1, %d]> safe_max = maximum(x = max_abs, y = c_one)[name = string("safe_max")];
        tensor<fp16, [1, %d, 1, %d]> xc_normed = real_div(x = xc, y = safe_max)[name = string("norm_div")];
        tensor<fp16, [1, %d, 1, %d]> xc_sq = square(x = xc_normed)[name = string("square")];
        tensor<fp16, [1, 1, 1, %d]> var_normed = reduce_mean(axes = ax, keep_dims = kd, x = xc_sq)[name = string("var")];
        fp16 c_eps = const()[name = string("c_eps"), val = fp16(%e)];
        tensor<fp16, [1, 1, 1, %d]> var_eps = add(x = var_normed, y = c_eps)[name = string("add_eps")];
        tensor<fp16, [1, 1, 1, %d]> std_normed = sqrt(x = var_eps)[name = string("sqrt")];
        tensor<fp16, [1, 1, 1, %d]> std = mul(x = std_normed, y = safe_max)[name = string("mul_rescale")];
        tensor<fp16, [1, %d, 1, %d]> x_norm = real_div(x = xc, y = std)[name = string("ln_div")];
        tensor<fp16, [1, %d, 1, 1]> W = const()[name = string("W"), val = tensor<fp16, [1, %d, 1, 1]>(BLOBFILE(path = string("@model_path/weights/weight.bin"), offset = uint64(64)))];
        tensor<fp16, [1, %d, 1, %d]> y_scaled = mul(x = x_norm, y = W)[name = string("mul_weight")];
%s    } -> (%s);
}
`, buildInfo,
		channels, spatial,
		spatial,
		channels, spatial,
		channels, spatial,
		spatial,
		spatial,
		channels, spatial,
		channels, spatial,
		spatial,
		eps,
		spatial,
		spatial,
		spatial,
		channels, spatial,
		channels, channels,
		channels, spatial,
		biasLines, outVar,
	)
}

// BuildSlidingWindowMaskBlob builds a bidirectional fp16 additive sliding-window
// mask of shape [1, 1, seq, seq]: 0 where |i - j| <= window/2, -65504 outside.
func BuildSlidingWindowMaskBlob(seq, window int) ([]byte, error) {
	if seq <= 0 {
		return nil, fmt.Errorf("seq=%d must be > 0", seq)
	}
	if window <= 0 {
		return nil, fmt.Errorf("window=%d must be > 0", window)
	}
	hw := window / 2
	mask := make([]float32, seq*seq)
	for i := 0; i < seq; i++ {
		for j := 0; j < seq; j++ {
			d := i - j
			if d < 0 {
				d = -d
			}
			if d > hw {
				mask[i*seq+j] = -65504
			}
		}
	}
	return BuildFP16Blob(mask)
}

// BuildRoPEHalfSplitCosSinBlobsWithTheta builds fp16 cosine/sine tables for
// NeoX / half-split RoPE (pairs (x[i], x[i+headDim/2]), matching MLX fast.Rope
// with Traditional=false). Each output has shape [1, 1, seq, headDim].
func BuildRoPEHalfSplitCosSinBlobsWithTheta(seq, headDim int, theta float64) ([]byte, []byte, error) {
	if seq <= 0 {
		return nil, nil, fmt.Errorf("seq=%d must be > 0", seq)
	}
	if headDim <= 0 || headDim%2 != 0 {
		return nil, nil, fmt.Errorf("headDim=%d must be even and > 0", headDim)
	}
	half := headDim / 2
	cosTbl := make([]float32, seq*headDim)
	sinTbl := make([]float32, seq*headDim)
	for pos := 0; pos < seq; pos++ {
		row := pos * headDim
		for i := 0; i < half; i++ {
			freq := float64(pos) / math.Pow(theta, float64(2*i)/float64(headDim))
			c := float32(math.Cos(freq))
			s := float32(math.Sin(freq))
			cosTbl[row+i] = c
			cosTbl[row+half+i] = c
			sinTbl[row+i] = s
			sinTbl[row+half+i] = s
		}
	}
	cosBlob, err := BuildFP16Blob(cosTbl)
	if err != nil {
		return nil, nil, err
	}
	sinBlob, err := BuildFP16Blob(sinTbl)
	if err != nil {
		return nil, nil, err
	}
	return cosBlob, sinBlob, nil
}
