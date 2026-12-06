package quant

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestPackUnpackBits(t *testing.T) {
	tests := []struct {
		name  string
		bits  int
		count int
	}{
		{"u2_aligned", 2, 64},
		{"u2_unaligned", 2, 13},
		{"u3_aligned", 3, 64},
		{"u3_unaligned", 3, 19},
		{"u4_aligned", 4, 64},
		{"u4_unaligned", 4, 17},
	}
	rng := rand.New(rand.NewPCG(42, 7))
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			maxVal := (1 << tc.bits) - 1
			in := make([]uint8, tc.count)
			for i := range in {
				in[i] = uint8(rng.IntN(maxVal + 1))
			}
			packed, err := PackBits(in, tc.bits)
			if err != nil {
				t.Fatalf("PackBits: %v", err)
			}
			wantBytes := (tc.count*tc.bits + 7) / 8
			if len(packed) != wantBytes {
				t.Fatalf("packed len = %d, want %d", len(packed), wantBytes)
			}
			got, err := UnpackBits(packed, tc.count, tc.bits)
			if err != nil {
				t.Fatalf("UnpackBits: %v", err)
			}
			for i := range in {
				if got[i] != in[i] {
					t.Fatalf("mismatch at %d: got %d, want %d", i, got[i], in[i])
				}
			}
		})
	}
}

func TestHadamard32RoundTrip(t *testing.T) {
	rng := rand.New(rand.NewPCG(101, 202))
	orig := make([]float32, 128)
	signs := make([]int8, 128)
	for i := range orig {
		orig[i] = float32(rng.NormFloat64())
		if rng.IntN(2) == 0 {
			signs[i] = 1
		} else {
			signs[i] = -1
		}
	}
	buf := append([]float32(nil), orig...)
	if err := Hadamard32(buf, signs, true); err != nil {
		t.Fatalf("forward Hadamard32: %v", err)
	}
	if err := Hadamard32(buf, signs, false); err != nil {
		t.Fatalf("inverse Hadamard32: %v", err)
	}
	maxErr, err := MaxAbsErr(orig, buf)
	if err != nil {
		t.Fatalf("MaxAbsErr: %v", err)
	}
	if maxErr > 1e-5 {
		t.Fatalf("Hadamard32 round-trip maxErr = %g, want <= 1e-5", maxErr)
	}
}

func syntheticMatVec(w []float32, rows, cols int, x []float32) []float32 {
	y := make([]float32, rows)
	for r := range rows {
		var s float64
		for c := range cols {
			s += float64(w[r*cols+c]) * float64(x[c])
		}
		y[r] = float32(s)
	}
	return y
}

func TestGroupAffineSyntheticQuality(t *testing.T) {
	const rows, cols, groupSize = 64, 128, 64
	rng := rand.New(rand.NewPCG(42, 99))
	weights := make([]float32, rows*cols)
	for i := range weights {
		weights[i] = float32(rng.NormFloat64() * 0.05)
	}
	x := make([]float32, cols)
	for i := range x {
		x[i] = float32(rng.NormFloat64())
	}
	refLogits := syntheticMatVec(weights, rows, cols, x)

	tests := []struct {
		bits       int
		minSQNRdB  float64
		maxKLNats  float64
	}{
		{4, 17.0, 0.01},
		{3, 11.0, 0.05},
		{2, 5.0, 0.25},
	}

	var prevSQNR float64 = math.Inf(1)
	for _, tc := range tests {
		q, err := QuantizeGroupAffine(weights, rows, cols, tc.bits, groupSize)
		if err != nil {
			t.Fatalf("QuantizeGroupAffine(bits=%d): %v", tc.bits, err)
		}
		deq, err := q.Dequantize()
		if err != nil {
			t.Fatalf("Dequantize(bits=%d): %v", tc.bits, err)
		}
		sqnr, err := SQNRdB(weights, deq)
		if err != nil {
			t.Fatalf("SQNRdB: %v", err)
		}
		gotLogits, err := q.MatVec(x)
		if err != nil {
			t.Fatalf("MatVec: %v", err)
		}
		// Fused MatVec must match dense MatVec on dequantized weights.
		deqLogits := syntheticMatVec(deq, rows, cols, x)
		mvErr, _ := MaxAbsErr(deqLogits, gotLogits)
		if mvErr > 1e-5 {
			t.Fatalf("bits=%d fused MatVec vs dequant maxErr = %g, want <= 1e-5", tc.bits, mvErr)
		}
		kl, err := ForwardKL(refLogits, gotLogits)
		if err != nil {
			t.Fatalf("ForwardKL: %v", err)
		}
		t.Logf("GroupAffine u%d_g%d: SQNR=%.2f dB, KL=%.6f nats, bytes=%d", tc.bits, groupSize, sqnr, kl, q.StorageBytes())
		if sqnr < tc.minSQNRdB {
			t.Errorf("bits=%d SQNR = %.2f dB, want >= %.2f dB", tc.bits, sqnr, tc.minSQNRdB)
		}
		if kl > tc.maxKLNats {
			t.Errorf("bits=%d KL = %.6f nats, want <= %.6f nats", tc.bits, kl, tc.maxKLNats)
		}
		if sqnr >= prevSQNR {
			t.Errorf("expected SQNR to decrease with fewer bits: bits=%d got %.2f >= prev %.2f", tc.bits, sqnr, prevSQNR)
		}
		prevSQNR = sqnr
	}
}

func TestHadamardIncoherenceReducesOutlierError(t *testing.T) {
	const rows, cols, groupSize = 32, 128, 64
	rng := rand.New(rand.NewPCG(77, 88))
	weights := make([]float32, rows*cols)
	for i := range weights {
		weights[i] = float32(rng.NormFloat64() * 0.02)
	}
	// Inject 1% heavy outliers (25x std) per row, mimicking transformer weight outliers.
	for r := range rows {
		weights[r*cols+5] = 0.65
		weights[r*cols+71] = -0.70
	}
	plainQ, err := QuantizeGroupAffine(weights, rows, cols, 4, groupSize)
	if err != nil {
		t.Fatalf("plain quantize: %v", err)
	}
	plainDeq, _ := plainQ.Dequantize()
	plainSQNR, _ := SQNRdB(weights, plainDeq)

	// Apply block-32 randomized Hadamard rotation per row before 4-bit quantization.
	signs := make([]int8, cols)
	for i := range signs {
		if rng.IntN(2) == 0 {
			signs[i] = 1
		} else {
			signs[i] = -1
		}
	}
	rotated := append([]float32(nil), weights...)
	for r := range rows {
		if err := Hadamard32(rotated[r*cols:(r+1)*cols], signs, true); err != nil {
			t.Fatalf("Hadamard32 forward: %v", err)
		}
	}
	rotQ, err := QuantizeGroupAffine(rotated, rows, cols, 4, groupSize)
	if err != nil {
		t.Fatalf("rotated quantize: %v", err)
	}
	rotDeq, _ := rotQ.Dequantize()
	for r := range rows {
		if err := Hadamard32(rotDeq[r*cols:(r+1)*cols], signs, false); err != nil {
			t.Fatalf("Hadamard32 inverse: %v", err)
		}
	}
	rotSQNR, _ := SQNRdB(weights, rotDeq)
	t.Logf("Heavy-tailed U4_g64: plain SQNR=%.2f dB, H32-rotated SQNR=%.2f dB (+%.2f dB)", plainSQNR, rotSQNR, rotSQNR-plainSQNR)
	if rotSQNR <= plainSQNR+2.0 {
		t.Fatalf("expected H32 incoherence to improve SQNR by >2 dB on outlier weights, got plain=%.2f rot=%.2f", plainSQNR, rotSQNR)
	}
}

func TestTrellisHashAndPairWeights(t *testing.T) {
	rng := rand.New(rand.NewPCG(1234, 5678))
	for range 256 {
		s1 := uint16(rng.Uint32())
		s2 := uint16(rng.Uint32())
		pair := TrellisStatePairWeights(s1, s2)
		w1 := TrellisStateWeightsV2(s1)
		w2 := TrellisStateWeightsV2(s2)

		got0 := int8(int(pair&0xFF) - TrellisWeightBias)
		got1 := int8(int((pair>>8)&0xFF) - TrellisWeightBias)
		got2 := int8(int((pair>>16)&0xFF) - TrellisWeightBias)
		got3 := int8(int((pair>>24)&0xFF) - TrellisWeightBias)
		if got0 != w1[0] || got1 != w1[1] || got2 != w2[0] || got3 != w2[1] {
			t.Fatalf("pair mismatch for (%#x,%#x): got [%d,%d,%d,%d], want [%d,%d,%d,%d]",
				s1, s2, got0, got1, got2, got3, w1[0], w1[1], w2[0], w2[1])
		}
		for shift := range 4 {
			b := (pair >> (8 * shift)) & 0xFF
			if b > 111 {
				t.Fatalf("biased weight %d out of [0, 111]", b)
			}
		}
	}
}

func TestTrellisEncodeDecodeQuality(t *testing.T) {
	const rows, cols = 16, 64
	rng := rand.New(rand.NewPCG(2026, 42))
	weights := make([]float32, rows*cols)
	for i := range weights {
		weights[i] = float32(rng.NormFloat64() * 0.05)
	}
	x := make([]float32, cols)
	for i := range x {
		x[i] = float32(rng.NormFloat64())
	}
	refLogits := syntheticMatVec(weights, rows, cols, x)
	cb := DefaultTrellisCodebook()

	tests := []struct {
		name      string
		format    TrellisFormat
		wantRowB  int
		minSQNRdB float64
		maxKLNats float64
	}{
		{"V2_T4_2bpw", TrellisFormat{VectorWidth: 2, TransitionBits: 4, RestartColumns: 0}, 18, 7.0, 0.05},
		{"V2_T6_3bpw", TrellisFormat{VectorWidth: 2, TransitionBits: 6, RestartColumns: 0}, 26, 12.0, 0.02},
		{"V2_T8_4bpw", TrellisFormat{VectorWidth: 2, TransitionBits: 8, RestartColumns: 0}, 33, 16.0, 0.01},
		{"V4_T8_R64_2bpw", TrellisFormat{VectorWidth: 4, TransitionBits: 8, RestartColumns: 64}, 32, 7.0, 0.05},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if rb := tc.format.RowBytes(cols); rb != tc.wantRowB {
				t.Fatalf("RowBytes(%d) = %d, want %d", cols, rb, tc.wantRowB)
			}
			tm, err := EncodeTrellis(weights, rows, cols, tc.format, cb, 16)
			if err != nil {
				t.Fatalf("EncodeTrellis: %v", err)
			}
			deq, err := tm.Dequantize()
			if err != nil {
				t.Fatalf("Dequantize: %v", err)
			}
			sqnr, _ := SQNRdB(weights, deq)
			gotLogits := syntheticMatVec(deq, rows, cols, x)
			kl, err := ForwardKL(refLogits, gotLogits)
			if err != nil {
				t.Fatalf("ForwardKL: %v", err)
			}
			t.Logf("%s: SQNR=%.2f dB, KL=%.6f nats, bytes=%d", tc.name, sqnr, kl, tm.StorageBytes())
			if sqnr < tc.minSQNRdB {
				t.Errorf("SQNR = %.2f dB, want >= %.2f dB", sqnr, tc.minSQNRdB)
			}
			if kl > tc.maxKLNats {
				t.Errorf("KL = %.6f nats, want <= %.6f nats", kl, tc.maxKLNats)
			}
		})
	}
}

func TestLUTQuantizeQuality(t *testing.T) {
	const rows, cols = 32, 128
	rng := rand.New(rand.NewPCG(55, 66))
	weights := make([]float32, rows*cols)
	for i := range weights {
		weights[i] = float32(rng.NormFloat64() * 0.05)
	}
	for _, tc := range []struct {
		bits      int
		minSQNRdB float64
	}{
		{4, 18.0},
		{3, 13.0},
		{2, 8.0},
	} {
		lm, err := QuantizeLUT(weights, rows, cols, tc.bits, 16)
		if err != nil {
			t.Fatalf("QuantizeLUT(bits=%d): %v", tc.bits, err)
		}
		deq, err := lm.Dequantize()
		if err != nil {
			t.Fatalf("Dequantize: %v", err)
		}
		sqnr, _ := SQNRdB(weights, deq)
		t.Logf("LUT %d-bit: SQNR=%.2f dB, bytes=%d", tc.bits, sqnr, lm.StorageBytes())
		if sqnr < tc.minSQNRdB {
			t.Errorf("LUT bits=%d SQNR=%.2f dB, want >= %.2f dB", tc.bits, sqnr, tc.minSQNRdB)
		}
	}
}

func TestQwen35BA3BFootprint(t *testing.T) {
	spec := Qwen35BA3B()
	const gib = float64(1 << 30)

	plans := []struct {
		plan     PrecisionPlan
		minGiB   float64
		maxGiB   float64
	}{
		{
			plan: PrecisionPlan{
				Name:               "BF16_Reference",
				Embedding:          SchemeBF16,
				LMHead:             SchemeBF16,
				Attention:          SchemeBF16,
				Router:             SchemeBF16,
				SharedExperts:      SchemeBF16,
				RoutedExperts:      SchemeBF16,
				KVCacheBytesPerTok: 65536,
				ContextLen:         2048,
			},
			minGiB: 60.0,
			maxGiB: 72.0,
		},
		{
			plan: PrecisionPlan{
				Name:               "Mirai-M_4bit_g64",
				Embedding:          SchemeQ8G64,
				LMHead:             SchemeQ8G64,
				Attention:          SchemeMiraiM,
				Router:             SchemeBF16,
				SharedExperts:      SchemeMiraiM,
				RoutedExperts:      SchemeMiraiM,
				KVCacheBytesPerTok: 65536,
				ContextLen:         2048,
			},
			minGiB: 17.5,
			maxGiB: 21.0,
		},
		{
			plan: PrecisionPlan{
				Name:               "Mirai-S_Trellis_avgT5.0_2.5bpw",
				Embedding:          SchemeMiraiM,
				LMHead:             SchemeMiraiM,
				Attention:          SchemeMiraiM,
				Router:             SchemeBF16,
				SharedExperts:      SchemeMiraiSTrellis(8.0), // 4.0 bpw shared
				RoutedExperts:      SchemeMiraiSTrellis(5.0), // 2.5 bpw routed
				KVCacheBytesPerTok: 65536,
				ContextLen:         2048,
			},
			minGiB: 10.0,
			maxGiB: 12.9, // < 13 GB target
		},
		{
			plan: PrecisionPlan{
				Name:               "Mixed_U4Shared_U2.5Routed",
				Embedding:          SchemeMiraiM,
				LMHead:             SchemeMiraiM,
				Attention:          SchemeMiraiM,
				Router:             SchemeBF16,
				SharedExperts:      SchemeMiraiM,
				RoutedExperts:      SchemeU2G64, // 2.28125 bpw routed
				KVCacheBytesPerTok: 65536,
				ContextLen:         2048,
			},
			minGiB: 9.0,
			maxGiB: 12.5,
		},
	}

	for _, tc := range plans {
		rep := spec.Footprint(tc.plan)
		wGiB := float64(rep.TotalWeightBytes) / gib
		t.Logf("%-30s: params=%.2fB (active=%.2fB), weights=%.2f GiB, eff_bpw=%.2f, active=%.2f GiB/tok, M4Max_roofline=%.1f tok/s",
			rep.PlanName,
			float64(rep.TotalParams)/1e9,
			float64(rep.ActiveParams)/1e9,
			wGiB,
			rep.EffectiveBPW,
			float64(rep.ActiveBytesPerToken)/gib,
			rep.M4MaxRooflineTokS,
		)
		if wGiB < tc.minGiB || wGiB > tc.maxGiB {
			t.Errorf("%s weight footprint = %.2f GiB, want in [%.2f, %.2f]", rep.PlanName, wGiB, tc.minGiB, tc.maxGiB)
		}
	}
}

// TestMutationTurnsRed satisfies Section 7.3 of the Phase 0 Benchmark Protocol:
// injecting deliberate semantic bugs into group-affine, trellis, and LUT codecs
// must reliably breach the quality gate (SQNR / KL thresholds).
func TestMutationTurnsRed(t *testing.T) {
	const rows, cols, groupSize = 16, 64, 64
	rng := rand.New(rand.NewPCG(9001, 1337))
	weights := make([]float32, rows*cols)
	for i := range weights {
		weights[i] = float32(rng.NormFloat64() * 0.1)
	}
	x := make([]float32, cols)
	for i := range x {
		x[i] = float32(rng.NormFloat64())
	}
	refLogits := syntheticMatVec(weights, rows, cols, x)

	checkGate := func(deq []float32, minSQNR, maxKL float64) (pass bool, sqnr, kl float64) {
		sqnr, _ = SQNRdB(weights, deq)
		gotLogits := syntheticMatVec(deq, rows, cols, x)
		kl, _ = ForwardKL(refLogits, gotLogits)
		return sqnr >= minSQNR && kl <= maxKL, sqnr, kl
	}

	t.Run("GroupAffine_CorruptScaleAndZeroPoint", func(t *testing.T) {
		q, err := QuantizeGroupAffine(weights, rows, cols, 4, groupSize)
		if err != nil {
			t.Fatalf("QuantizeGroupAffine: %v", err)
		}
		deq, _ := q.Dequantize()
		if ok, sqnr, kl := checkGate(deq, 16.0, 0.02); !ok {
			t.Fatalf("unmutated GroupAffine failed gate: SQNR=%.2f dB, KL=%.6f", sqnr, kl)
		}
		// Mutation: corrupt scale and zero-point.
		q.Scales[0] *= 3.0
		for i := range q.ZeroPoints {
			q.ZeroPoints[i] = (q.ZeroPoints[i] + 4) & 0xF
		}
		mutDeq, _ := q.Dequantize()
		ok, sqnr, kl := checkGate(mutDeq, 16.0, 0.02)
		t.Logf("GroupAffine mutated: pass=%v (want false), SQNR=%.2f dB, KL=%.6f", ok, sqnr, kl)
		if ok {
			t.Fatalf("MUTATION ESCAPED: corrupted GroupAffine still passed gate (SQNR=%.2f, KL=%.6f)", sqnr, kl)
		}
	})

	t.Run("Trellis_CorruptTransitionStream", func(t *testing.T) {
		fmtV2T6 := TrellisFormat{VectorWidth: 2, TransitionBits: 6, RestartColumns: 0}
		tm, err := EncodeTrellis(weights, rows, cols, fmtV2T6, DefaultTrellisCodebook(), 16)
		if err != nil {
			t.Fatalf("EncodeTrellis: %v", err)
		}
		deq, _ := tm.Dequantize()
		if ok, sqnr, kl := checkGate(deq, 11.0, 0.05); !ok {
			t.Fatalf("unmutated Trellis failed gate: SQNR=%.2f dB, KL=%.6f", sqnr, kl)
		}
		// Mutation: flip bits in trellis transition stream (breaks state transitions).
		for i := range tm.Codes {
			tm.Codes[i] ^= 0x5A
		}
		mutDeq, _ := tm.Dequantize()
		ok, sqnr, kl := checkGate(mutDeq, 11.0, 0.05)
		t.Logf("Trellis mutated: pass=%v (want false), SQNR=%.2f dB, KL=%.6f", ok, sqnr, kl)
		if ok {
			t.Fatalf("MUTATION ESCAPED: corrupted Trellis still passed gate (SQNR=%.2f, KL=%.6f)", sqnr, kl)
		}
	})

	t.Run("LUT_CorruptCodebookEntry", func(t *testing.T) {
		lm, err := QuantizeLUT(weights, rows, cols, 4, 16)
		if err != nil {
			t.Fatalf("QuantizeLUT: %v", err)
		}
		deq, _ := lm.Dequantize()
		if ok, sqnr, kl := checkGate(deq, 16.0, 0.02); !ok {
			t.Fatalf("unmutated LUT failed gate: SQNR=%.2f dB, KL=%.6f", sqnr, kl)
		}
		// Mutation: invert palette signs.
		for i := range lm.Palette {
			lm.Palette[i] = -lm.Palette[i]
		}
		mutDeq, _ := lm.Dequantize()
		ok, sqnr, kl := checkGate(mutDeq, 16.0, 0.02)
		t.Logf("LUT mutated: pass=%v (want false), SQNR=%.2f dB, KL=%.6f", ok, sqnr, kl)
		if ok {
			t.Fatalf("MUTATION ESCAPED: corrupted LUT still passed gate (SQNR=%.2f, KL=%.6f)", sqnr, kl)
		}
	})
}
