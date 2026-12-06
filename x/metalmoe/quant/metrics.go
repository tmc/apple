package quant

import (
	"fmt"
	"math"
)

// MSE returns the mean squared error between ref and got.
func MSE(ref, got []float32) (float64, error) {
	if len(ref) != len(got) {
		return 0, fmt.Errorf("quant: MSE length mismatch: %d vs %d", len(ref), len(got))
	}
	if len(ref) == 0 {
		return 0, fmt.Errorf("quant: MSE on empty slice")
	}
	var sum float64
	for i := range ref {
		d := float64(ref[i]) - float64(got[i])
		sum += d * d
	}
	return sum / float64(len(ref)), nil
}

// RMSE returns the root mean squared error between ref and got.
func RMSE(ref, got []float32) (float64, error) {
	mse, err := MSE(ref, got)
	if err != nil {
		return 0, err
	}
	return math.Sqrt(mse), nil
}

// SQNRdB returns the signal-to-quantization-noise ratio in decibels:
// 10 * log10(sum(ref^2) / sum((ref - got)^2)).
func SQNRdB(ref, got []float32) (float64, error) {
	if len(ref) != len(got) {
		return 0, fmt.Errorf("quant: SQNRdB length mismatch: %d vs %d", len(ref), len(got))
	}
	if len(ref) == 0 {
		return 0, fmt.Errorf("quant: SQNRdB on empty slice")
	}
	var sig, noise float64
	for i := range ref {
		r := float64(ref[i])
		d := r - float64(got[i])
		sig += r * r
		noise += d * d
	}
	if noise == 0 {
		return math.Inf(1), nil
	}
	if sig == 0 {
		return math.Inf(-1), nil
	}
	return 10 * math.Log10(sig/noise), nil
}

// MaxAbsErr returns the maximum absolute elementwise difference between ref and got.
func MaxAbsErr(ref, got []float32) (float64, error) {
	if len(ref) != len(got) {
		return 0, fmt.Errorf("quant: MaxAbsErr length mismatch: %d vs %d", len(ref), len(got))
	}
	if len(ref) == 0 {
		return 0, fmt.Errorf("quant: MaxAbsErr on empty slice")
	}
	var maxErr float64
	for i := range ref {
		if d := math.Abs(float64(ref[i]) - float64(got[i])); d > maxErr {
			maxErr = d
		}
	}
	return maxErr, nil
}

// ForwardKL computes the exact float64 forward KL divergence in nats/token:
//
//	D_KL(P_ref || P_quant) = sum_v P_ref(v) * (log P_ref(v) - log P_quant(v))
//
// where P_ref = softmax(refLogits) and P_quant = softmax(quantLogits).
// This matches Section 6.2 of the Phase 0 Benchmark Protocol.
func ForwardKL(refLogits, quantLogits []float32) (float64, error) {
	if len(refLogits) != len(quantLogits) {
		return 0, fmt.Errorf("quant: ForwardKL length mismatch: %d vs %d", len(refLogits), len(quantLogits))
	}
	if len(refLogits) == 0 {
		return 0, fmt.Errorf("quant: ForwardKL on empty logits")
	}
	logPRef, err := logSoftmax64(refLogits)
	if err != nil {
		return 0, fmt.Errorf("quant: ref logits: %w", err)
	}
	logPQuant, err := logSoftmax64(quantLogits)
	if err != nil {
		return 0, fmt.Errorf("quant: quant logits: %w", err)
	}
	var kl float64
	for i := range logPRef {
		p := math.Exp(logPRef[i])
		kl += p * (logPRef[i] - logPQuant[i])
	}
	if kl < 0 && kl > -1e-12 {
		kl = 0
	}
	return kl, nil
}

func logSoftmax64(logits []float32) ([]float64, error) {
	maxVal := math.Inf(-1)
	for i, v := range logits {
		fv := float64(v)
		if math.IsNaN(fv) || math.IsInf(fv, 0) {
			return nil, fmt.Errorf("non-finite logit at index %d: %v", i, v)
		}
		if fv > maxVal {
			maxVal = fv
		}
	}
	var sumExp float64
	for _, v := range logits {
		sumExp += math.Exp(float64(v) - maxVal)
	}
	lse := maxVal + math.Log(sumExp)
	out := make([]float64, len(logits))
	for i, v := range logits {
		out[i] = float64(v) - lse
	}
	return out, nil
}
