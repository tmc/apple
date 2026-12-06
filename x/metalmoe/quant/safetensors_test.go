package quant

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

func TestSafetensorsRoundTripAndZeroCopy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.safetensors")

	f32Vals := []float32{1.5, -2.25, 0.0, 42.125}
	f32Bytes := make([]byte, len(f32Vals)*4)
	for i, v := range f32Vals {
		binary.LittleEndian.PutUint32(f32Bytes[4*i:], math.Float32bits(v))
	}

	bf16Vals := []float32{0.5, -1.0, 3.5, 16.0}
	bf16Bytes := make([]byte, len(bf16Vals)*2)
	for i, v := range bf16Vals {
		binary.LittleEndian.PutUint16(bf16Bytes[2*i:], Float32ToBF16(v))
	}

	i32Vals := []int32{1, -1, 1, -1}
	i32Bytes := make([]byte, len(i32Vals)*4)
	for i, v := range i32Vals {
		binary.LittleEndian.PutUint32(i32Bytes[4*i:], uint32(v))
	}

	meta := map[string]string{
		"layer.0.spec": `{"type":"TestSpec","bits":4}`,
	}
	err := WriteSafetensors(path, meta, []SafetensorsWriteEntry{
		{Name: "layer.0.f32", DType: DTypeF32, Shape: []int{2, 2}, Data: f32Bytes},
		{Name: "layer.0.bf16", DType: DTypeBF16, Shape: []int{4}, Data: bf16Bytes},
		{Name: "layer.0.signs", DType: DTypeI32, Shape: []int{4}, Data: i32Bytes},
	})
	if err != nil {
		t.Fatalf("WriteSafetensors: %v", err)
	}

	sf, err := OpenSafetensors(path)
	if err != nil {
		t.Fatalf("OpenSafetensors: %v", err)
	}
	defer sf.Close()

	if sf.TensorCount() != 3 {
		t.Fatalf("TensorCount = %d, want 3", sf.TensorCount())
	}

	// Verify zero-copy: two calls to TensorBytes return slices pointing to the exact same mmap address.
	b1, m1, err := sf.TensorBytes("layer.0.f32")
	if err != nil {
		t.Fatalf("TensorBytes: %v", err)
	}
	b2, _, err := sf.TensorBytes("layer.0.f32")
	if err != nil {
		t.Fatalf("TensorBytes(2): %v", err)
	}
	if &b1[0] != &b2[0] {
		t.Fatalf("TensorBytes did not return zero-copy mmap alias")
	}
	if cap(b1) != len(b1) {
		t.Fatalf("TensorBytes cap=%d != len=%d (must cap slice to tensor bounds)", cap(b1), len(b1))
	}
	if m1.NumElements() != 4 || m1.NumBytes() != 16 {
		t.Fatalf("TensorMeta elems=%d bytes=%d, want 4, 16", m1.NumElements(), m1.NumBytes())
	}

	// Verify ParameterTree navigation & typed decoding.
	tree := sf.Tree().Subtree("layer").Subtree("0")
	var spec struct {
		Type string `json:"type"`
		Bits int    `json:"bits"`
	}
	if err := tree.MetadataJSON("spec", &spec); err != nil {
		t.Fatalf("MetadataJSON: %v", err)
	}
	if spec.Type != "TestSpec" || spec.Bits != 4 {
		t.Fatalf("decoded spec = %+v, want TestSpec/4", spec)
	}

	gotF32, err := tree.ReadFloat32("f32", []int{2, 2})
	if err != nil {
		t.Fatalf("ReadFloat32(f32): %v", err)
	}
	for i := range f32Vals {
		if gotF32[i] != f32Vals[i] {
			t.Fatalf("f32[%d] = %g, want %g", i, gotF32[i], f32Vals[i])
		}
	}

	gotBF16, err := tree.ReadFloat32("bf16", []int{4})
	if err != nil {
		t.Fatalf("ReadFloat32(bf16): %v", err)
	}
	for i := range bf16Vals {
		if gotBF16[i] != bf16Vals[i] {
			t.Fatalf("bf16[%d] = %g, want %g", i, gotBF16[i], bf16Vals[i])
		}
	}

	gotI32, err := tree.ReadInt32("signs", []int{4})
	if err != nil {
		t.Fatalf("ReadInt32: %v", err)
	}
	for i := range i32Vals {
		if gotI32[i] != i32Vals[i] {
			t.Fatalf("i32[%d] = %d, want %d", i, gotI32[i], i32Vals[i])
		}
	}

	// Close must be idempotent and subsequent TensorBytes must error.
	if err := sf.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := sf.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, _, err := sf.TensorBytes("layer.0.f32"); err == nil {
		t.Fatalf("expected error from TensorBytes after Close")
	}
}

func TestKroneckerHadamardRoundTrip(t *testing.T) {
	for _, n := range []int{32, 64, 512, 2048} {
		rng := rand.New(rand.NewPCG(uint64(n), 0xbeef))
		orig := make([]float32, n)
		signs := make([]int32, n)
		for i := range n {
			orig[i] = float32(rng.NormFloat64())
			if rng.IntN(2) == 0 {
				signs[i] = 1
			} else {
				signs[i] = -1
			}
		}
		buf := append([]float32(nil), orig...)
		if err := KroneckerHadamard(buf, signs, true); err != nil {
			t.Fatalf("n=%d forward: %v", n, err)
		}
		if err := KroneckerHadamard(buf, signs, false); err != nil {
			t.Fatalf("n=%d inverse: %v", n, err)
		}
		maxErr, _ := MaxAbsErr(orig, buf)
		if maxErr > 1e-4 {
			t.Fatalf("n=%d KroneckerHadamard round-trip maxErr = %g, want <= 1e-4", n, maxErr)
		}
	}
}

func TestLoadUzuMoELayerSyntheticTrellisAndMiraiM(t *testing.T) {
	t.Run("MiraiS_Trellis_VariableTransitionBits", func(t *testing.T) {
		const (
			numExperts = 2
			hiddenDim  = 64
			interDim   = 16
		)
		rng := rand.New(rand.NewPCG(11, 22))
		cb := DefaultTrellisCodebook()

		// Build 2 routed experts with different transition_bits (4 and 6).
		upT := []uint32{4, 6}
		dnT := []uint32{5, 4}

		buildTrellisProj := func(rows, cols int, tBits []uint32) (codes []byte, scales []byte, signs []byte, ref [][]float32) {
			scalesF32 := make([]float32, len(tBits)*rows)
			ref = make([][]float32, len(tBits))
			for e, tb := range tBits {
				w := make([]float32, rows*cols)
				for i := range w {
					w[i] = float32(rng.NormFloat64() * 0.05)
				}
				f := TrellisFormat{VectorWidth: 2, TransitionBits: int(tb), RestartColumns: 0}
				tm, err := EncodeTrellis(w, rows, cols, f, cb, 8)
				if err != nil {
					t.Fatalf("EncodeTrellis: %v", err)
				}
				deq, err := tm.Dequantize()
				if err != nil {
					t.Fatalf("Dequantize: %v", err)
				}
				ref[e] = deq
				codes = append(codes, tm.Codes...)
				copy(scalesF32[e*rows:(e+1)*rows], tm.RowScales)
			}
			scales = make([]byte, len(scalesF32)*4)
			for i, v := range scalesF32 {
				binary.LittleEndian.PutUint32(scales[4*i:], math.Float32bits(v))
			}
			signs = make([]byte, cols*4)
			for i := range cols {
				s := int32(1)
				if i%2 == 1 {
					s = -1
				}
				binary.LittleEndian.PutUint32(signs[4*i:], uint32(s))
			}
			return
		}

		upCodes, upScales, upSigns, upRef := buildTrellisProj(2*interDim, hiddenDim, upT)
		dnCodes, dnScales, dnSigns, dnRef := buildTrellisProj(hiddenDim, interDim, dnT)

		orth := make([]byte, 4)
		binary.LittleEndian.PutUint32(orth, math.Float32bits(1.0))

		routerBF16 := make([]byte, numExperts*hiddenDim*2)
		gateBF16 := make([]byte, hiddenDim*2)

		specJSON := func(tBits []uint32) string {
			b, _ := json.Marshal(map[string]any{
				"type": "HybridSpec",
				"incoherence_spec": map[string]any{
					"type":            "KroneckerSpec",
					"processing_mode": "input",
				},
				"quantization_spec": map[string]any{
					"type":            "QtipGaussianExpertsSpec",
					"vector_width":    2,
					"transition_bits": tBits,
					"restart_columns": 0,
					"codebook":        map[string]any{"scale": cb.Scale, "offsets": cb.Offsets},
					"layout":          "output_input",
					"tape":            2,
				},
			})
			return string(b)
		}

		p := "decoder.transformer.layers.0.mlp.body."
		meta := map[string]string{
			p + "routed_experts.up_projection.weights.spec":   specJSON(upT),
			p + "routed_experts.down_projection.weights.spec": specJSON(dnT),
		}
		entries := []SafetensorsWriteEntry{
			{Name: p + "routed_experts.up_projection.weights.quantized.codes", DType: DTypeU8, Shape: []int{len(upCodes)}, Data: upCodes},
			{Name: p + "routed_experts.up_projection.weights.quantized.scales", DType: DTypeF32, Shape: []int{numExperts, 2 * interDim}, Data: upScales},
			{Name: p + "routed_experts.up_projection.weights.incoherence_signs.signs", DType: DTypeI32, Shape: []int{hiddenDim}, Data: upSigns},
			{Name: p + "routed_experts.up_projection.weights.incoherence_signs.orthogonal_factor", DType: DTypeF32, Shape: []int{1, 1}, Data: orth},
			{Name: p + "routed_experts.down_projection.weights.quantized.codes", DType: DTypeU8, Shape: []int{len(dnCodes)}, Data: dnCodes},
			{Name: p + "routed_experts.down_projection.weights.quantized.scales", DType: DTypeF32, Shape: []int{numExperts, hiddenDim}, Data: dnScales},
			{Name: p + "routed_experts.down_projection.weights.incoherence_signs.signs", DType: DTypeI32, Shape: []int{interDim}, Data: dnSigns},
			{Name: p + "routed_experts.down_projection.weights.incoherence_signs.orthogonal_factor", DType: DTypeF32, Shape: []int{1, 1}, Data: orth},
			{Name: p + "router.weights.weights", DType: DTypeBF16, Shape: []int{numExperts, hiddenDim}, Data: routerBF16},
			{Name: p + "gate.weights.weights", DType: DTypeBF16, Shape: []int{1, hiddenDim}, Data: gateBF16},
		}

		path := filepath.Join(t.TempDir(), "moe_trellis.safetensors")
		if err := WriteSafetensors(path, meta, entries); err != nil {
			t.Fatalf("WriteSafetensors: %v", err)
		}
		sf, err := OpenSafetensors(path)
		if err != nil {
			t.Fatalf("OpenSafetensors: %v", err)
		}
		defer sf.Close()

		layer, err := LoadUzuMoELayer(sf, 0)
		if err != nil {
			t.Fatalf("LoadUzuMoELayer: %v", err)
		}
		if layer.Format != UzuMoEMiraiS || layer.HiddenDim != hiddenDim || layer.InterDim != interDim || layer.NumRouted != numExperts {
			t.Fatalf("unexpected layer metadata: %+v", layer)
		}
		for e := range numExperts {
			gotUp, err := layer.TrellisRoutedUp.DequantizeExpert(e)
			if err != nil {
				t.Fatalf("DequantizeExpert(up, %d): %v", e, err)
			}
			if diff, _ := MaxAbsErr(upRef[e], gotUp); diff != 0 {
				t.Fatalf("up expert %d maxErr = %g, want 0", e, diff)
			}
			gotDn, err := layer.TrellisRoutedDown.DequantizeExpert(e)
			if err != nil {
				t.Fatalf("DequantizeExpert(down, %d): %v", e, err)
			}
			if diff, _ := MaxAbsErr(dnRef[e], gotDn); diff != 0 {
				t.Fatalf("down expert %d maxErr = %g, want 0", e, diff)
			}
		}
	})

	t.Run("MiraiM_U4G64_H32_TransposedScales", func(t *testing.T) {
		const (
			numExperts = 2
			hiddenDim  = 64
			interDim   = 16
		)
		rng := rand.New(rand.NewPCG(33, 44))

		buildMiraiMProj := func(rows, cols int) (wBytes, sBytes, zBytes, inSigns, outSigns []byte, ref [][]float32) {
			groups := (cols + 63) / 64
			padded := ((rows + 3) / 4) * 4
			wBytes = make([]byte, numExperts*rows*(cols/2))
			sBytes = make([]byte, numExperts*groups*padded*2)
			zBytes = make([]byte, numExperts*groups*(padded/2))
			ref = make([][]float32, numExperts)

			for e := range numExperts {
				w := make([]float32, rows*cols)
				for i := range w {
					w[i] = float32(rng.NormFloat64() * 0.05)
				}
				q, err := QuantizeGroupAffine(w, rows, cols, 4, 64)
				if err != nil {
					t.Fatalf("QuantizeGroupAffine: %v", err)
				}
				// Quantize scales to BF16 so reference matches Uzu's BF16 scale storage.
				for i, s := range q.Scales {
					q.Scales[i] = BF16ToFloat32(Float32ToBF16(s))
				}
				deq, err := q.Dequantize()
				if err != nil {
					t.Fatalf("Dequantize: %v", err)
				}
				ref[e] = deq
				copy(wBytes[e*rows*(cols/2):], q.Data)
				for g := range groups {
					for r := range rows {
						s := q.Scales[r*groups+g]
						sOff := (e*groups*padded + g*padded + r) * 2
						binary.LittleEndian.PutUint16(sBytes[sOff:], Float32ToBF16(s))
						zp := q.ZeroPoints[r*groups+g] & 0xF
						zOff := e*groups*(padded/2) + g*(padded/2) + r/2
						zBytes[zOff] |= zp << uint((r%2)*4)
					}
				}
			}
			inSigns = make([]byte, cols*4)
			for i := range cols {
				binary.LittleEndian.PutUint32(inSigns[4*i:], uint32(int32(1)))
			}
			outSigns = make([]byte, numExperts*rows*4)
			for i := range numExperts * rows {
				binary.LittleEndian.PutUint32(outSigns[4*i:], uint32(int32(1)))
			}
			return
		}

		upW, upS, upZ, upInS, upOutS, upRef := buildMiraiMProj(2*interDim, hiddenDim)
		dnW, dnS, dnZ, dnInS, dnOutS, dnRef := buildMiraiMProj(hiddenDim, interDim)
		routerBF16 := make([]byte, numExperts*hiddenDim*2)

		specJSON, _ := json.Marshal(map[string]any{
			"type": "HybridSpec",
			"incoherence_spec": map[string]any{
				"type":            "HadamardSpec",
				"block_size":      32,
				"processing_mode": "input_output",
			},
			"quantization_spec": map[string]any{
				"type":         "IntSpec",
				"bits":         4,
				"group_size":   64,
				"is_symmetric": false,
				"layout":       "output_input",
			},
		})
		p := "decoder.transformer.layers.0.mlp.body."
		meta := map[string]string{
			p + "routed_experts.up_projection.weights.spec":   string(specJSON),
			p + "routed_experts.down_projection.weights.spec": string(specJSON),
		}
		entries := []SafetensorsWriteEntry{
			{Name: p + "routed_experts.up_projection.weights.quantized.weights", DType: DTypeU8, Shape: []int{numExperts, 2 * interDim, hiddenDim / 2}, Data: upW},
			{Name: p + "routed_experts.up_projection.weights.quantized.scales", DType: DTypeBF16, Shape: []int{numExperts, 1, 2 * interDim}, Data: upS},
			{Name: p + "routed_experts.up_projection.weights.quantized.zero_points", DType: DTypeU8, Shape: []int{numExperts, 1, interDim}, Data: upZ},
			{Name: p + "routed_experts.up_projection.weights.incoherence_signs.input_signs", DType: DTypeI32, Shape: []int{hiddenDim}, Data: upInS},
			{Name: p + "routed_experts.up_projection.weights.incoherence_signs.output_signs", DType: DTypeI32, Shape: []int{numExperts, 2 * interDim}, Data: upOutS},
			{Name: p + "routed_experts.down_projection.weights.quantized.weights", DType: DTypeU8, Shape: []int{numExperts, hiddenDim, interDim / 2}, Data: dnW},
			{Name: p + "routed_experts.down_projection.weights.quantized.scales", DType: DTypeBF16, Shape: []int{numExperts, 1, hiddenDim}, Data: dnS},
			{Name: p + "routed_experts.down_projection.weights.quantized.zero_points", DType: DTypeU8, Shape: []int{numExperts, 1, hiddenDim / 2}, Data: dnZ},
			{Name: p + "routed_experts.down_projection.weights.incoherence_signs.input_signs", DType: DTypeI32, Shape: []int{interDim}, Data: dnInS},
			{Name: p + "routed_experts.down_projection.weights.incoherence_signs.output_signs", DType: DTypeI32, Shape: []int{numExperts, hiddenDim}, Data: dnOutS},
			{Name: p + "router.weights.quantized.weights", DType: DTypeBF16, Shape: []int{numExperts, hiddenDim}, Data: routerBF16},
		}

		path := filepath.Join(t.TempDir(), "moe_miraim.safetensors")
		if err := WriteSafetensors(path, meta, entries); err != nil {
			t.Fatalf("WriteSafetensors: %v", err)
		}
		sf, err := OpenSafetensors(path)
		if err != nil {
			t.Fatalf("OpenSafetensors: %v", err)
		}
		defer sf.Close()

		layer, err := LoadUzuMoELayer(sf, 0)
		if err != nil {
			t.Fatalf("LoadUzuMoELayer: %v", err)
		}
		if layer.Format != UzuMoEMiraiM {
			t.Fatalf("format = %s, want %s", layer.Format, UzuMoEMiraiM)
		}
		for e := range numExperts {
			gotUp, err := layer.MiraiMRoutedUp.DequantizeExpert(e)
			if err != nil {
				t.Fatalf("DequantizeExpert(up, %d): %v", e, err)
			}
			if diff, _ := MaxAbsErr(upRef[e], gotUp); diff > 1e-6 {
				t.Fatalf("mirai-m up expert %d maxErr = %g, want <= 1e-6", e, diff)
			}
			gotDn, err := layer.MiraiMRoutedDown.DequantizeExpert(e)
			if err != nil {
				t.Fatalf("DequantizeExpert(down, %d): %v", e, err)
			}
			if diff, _ := MaxAbsErr(dnRef[e], gotDn); diff > 1e-6 {
				t.Fatalf("mirai-m down expert %d maxErr = %g, want <= 1e-6", e, diff)
			}
		}
	})
}

func TestSafetensorsMutationTurnsRed(t *testing.T) {
	t.Run("CorruptDataOffsetsRejected", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "corrupt_offsets.safetensors")
		header := `{"bad":{"dtype":"F32","shape":[4],"data_offsets":[0,99999]}}`
		var buf []byte
		var lenBuf [8]byte
		binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(header)))
		buf = append(buf, lenBuf[:]...)
		buf = append(buf, header...)
		buf = append(buf, make([]byte, 16)...)
		if err := os.WriteFile(path, buf, 0o644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		if sf, err := OpenSafetensors(path); err == nil {
			sf.Close()
			t.Fatalf("MUTATION ESCAPED: OpenSafetensors accepted out-of-bounds data_offsets")
		}
	})

	t.Run("CorruptTrellisCodeByteFailsSQNRGate", func(t *testing.T) {
		const rows, cols = 8, 64
		rng := rand.New(rand.NewPCG(777, 888))
		weights := make([]float32, rows*cols)
		for i := range weights {
			weights[i] = float32(rng.NormFloat64() * 0.05)
		}
		cb := DefaultTrellisCodebook()
		f := TrellisFormat{VectorWidth: 2, TransitionBits: 6, RestartColumns: 0}
		tm, err := EncodeTrellis(weights, rows, cols, f, cb, 12)
		if err != nil {
			t.Fatalf("EncodeTrellis: %v", err)
		}
		cleanDeq, _ := tm.Dequantize()
		cleanSQNR, _ := SQNRdB(weights, cleanDeq)
		if cleanSQNR < 12.0 {
			t.Fatalf("unmutated SQNR = %.2f dB, want >= 12.0", cleanSQNR)
		}

		// Serialize with corrupted trellis code bytes into safetensors and reload.
		mutCodes := append([]byte(nil), tm.Codes...)
		for i := range mutCodes {
			mutCodes[i] ^= 0x3C
		}
		scales := make([]byte, rows*4)
		for r, s := range tm.RowScales {
			binary.LittleEndian.PutUint32(scales[4*r:], math.Float32bits(s))
		}
		path := filepath.Join(t.TempDir(), "mut_trellis.safetensors")
		if err := WriteSafetensors(path, nil, []SafetensorsWriteEntry{
			{Name: "codes", DType: DTypeU8, Shape: []int{len(mutCodes)}, Data: mutCodes},
			{Name: "scales", DType: DTypeF32, Shape: []int{1, rows}, Data: scales},
		}); err != nil {
			t.Fatalf("WriteSafetensors: %v", err)
		}
		sf, err := OpenSafetensors(path)
		if err != nil {
			t.Fatalf("OpenSafetensors: %v", err)
		}
		defer sf.Close()
		rawCodes, _, _ := sf.TensorBytes("codes")
		rawScales, _, _ := sf.TensorBytes("scales")
		proj := &UzuTrellisProjection{
			NumExperts:        1,
			Rows:              rows,
			Cols:              cols,
			VectorWidth:       2,
			Codebook:          cb,
			TransitionBits:    []uint32{6},
			ExpertByteOffsets: []uint32{0},
			Codes:             rawCodes,
			ScalesBytes:       rawScales,
		}
		mutDeq, err := proj.DequantizeExpert(0)
		if err != nil {
			t.Fatalf("DequantizeExpert: %v", err)
		}
		mutSQNR, _ := SQNRdB(weights, mutDeq)
		t.Logf("Trellis safetensors mutation: clean SQNR=%.2f dB -> mutated SQNR=%.2f dB", cleanSQNR, mutSQNR)
		if mutSQNR >= 12.0 {
			t.Fatalf("MUTATION ESCAPED: corrupted safetensors trellis still passed 12 dB gate (SQNR=%.2f)", mutSQNR)
		}
	})
}

func logBreakdown(t *testing.T, label string, sf *SafetensorsFile) {
	t.Helper()
	bd := AnalyzeSafetensors(sf)
	const gib = float64(1 << 30)
	const mib = float64(1 << 20)
	t.Logf("%s: file=%.2f MiB (%.3f GiB), header=%d B, tensors=%d, payload=%.2f MiB",
		label, float64(bd.FileSize)/mib, float64(bd.FileSize)/gib, bd.HeaderSize, bd.TotalTensors, float64(bd.TotalTensorBytes)/mib)
	for _, g := range bd.Groups {
		pct := 100.0 * float64(g.Bytes) / float64(max(bd.TotalTensorBytes, 1))
		t.Logf("  %-20s: %4d tensors, %9.2f MiB (%5.2f%%)", g.Group, g.Tensors, float64(g.Bytes)/mib, pct)
	}
}

func checkFiniteWellConditioned(t *testing.T, label string, w []float32) {
	t.Helper()
	if len(w) == 0 {
		t.Fatalf("%s: empty weight slice", label)
	}
	var sum, sumSq float64
	lo, hi := float64(w[0]), float64(w[0])
	nonZero := 0
	for i, v := range w {
		fv := float64(v)
		if math.IsNaN(fv) || math.IsInf(fv, 0) {
			t.Fatalf("%s: non-finite weight at index %d: %v", label, i, v)
		}
		if fv != 0 {
			nonZero++
		}
		sum += fv
		sumSq += fv * fv
		if fv < lo {
			lo = fv
		}
		if fv > hi {
			hi = fv
		}
	}
	mean := sum / float64(len(w))
	std := math.Sqrt(max(sumSq/float64(len(w))-mean*mean, 0))
	t.Logf("%s: n=%d nonZero=%.1f%% mean=%.5f std=%.5f range=[%.4f, %.4f]",
		label, len(w), 100.0*float64(nonZero)/float64(len(w)), mean, std, lo, hi)
	if nonZero == 0 || std == 0 {
		t.Fatalf("%s: degenerate all-zero or constant weights (nonZero=%d, std=%g)", label, nonZero, std)
	}
}

func TestRealWeightsQwen35_4B_M(t *testing.T) {
	snap, err := FindHFSnapshot("trymirai/Qwen3.5-4B-M")
	if err != nil {
		t.Skipf("HF snapshot absent: %v", err)
	}
	sf, err := OpenSafetensors(filepath.Join(snap, "model.safetensors"))
	if err != nil {
		t.Fatalf("OpenSafetensors: %v", err)
	}
	defer sf.Close()
	logBreakdown(t, "trymirai/Qwen3.5-4B-M", sf)

	// Inspect speculator if present.
	specPath := filepath.Join(snap, "speculator", "model.safetensors")
	if ssf, err := OpenSafetensors(specPath); err == nil {
		defer ssf.Close()
		logBreakdown(t, "trymirai/Qwen3.5-4B-M/speculator", ssf)
	}

	// Sanity-dequantize Layer-0 dense MLP up_projection (Mirai-M U4, group_size=32, transposed scales).
	p := sf.Tree().Subtree("decoder").Subtree("transformer").Subtree("layers").Subtree("0").Subtree("mlp").Subtree("body").Subtree("up_projection").Subtree("weights")
	wRaw, wMeta, err := p.Subtree("quantized").TensorBytes("weights", nil, DTypeU8)
	if err != nil {
		t.Fatalf("layer 0 up weights: %v", err)
	}
	sRaw, sMeta, err := p.Subtree("quantized").TensorBytes("scales", nil, DTypeBF16)
	if err != nil {
		t.Fatalf("layer 0 up scales: %v", err)
	}
	zRaw, _, err := p.Subtree("quantized").TensorBytes("zero_points", nil, DTypeU8)
	if err != nil {
		t.Fatalf("layer 0 up zero_points: %v", err)
	}
	rows, cols := wMeta.Shape[0], wMeta.Shape[1]*2
	groups := sMeta.Shape[0]
	groupSize := cols / groups
	t.Logf("Qwen3.5-4B-M Layer 0 up_projection: rows=%d cols=%d groups=%d group_size=%d", rows, cols, groups, groupSize)

	// Dequantize first 16 rows in rotated basis and verify well-conditioned finite values.
	sampleRows := min(16, rows)
	deq := make([]float32, sampleRows*cols)
	for r := range sampleRows {
		wRow := wRaw[r*(cols/2) : (r+1)*(cols/2)]
		for g := range groups {
			sIdx := (g*rows + r) * 2
			scale := BF16ToFloat32(binary.LittleEndian.Uint16(sRaw[sIdx : sIdx+2]))
			zByte := zRaw[g*(rows/2)+r/2]
			zp := float32((zByte >> uint((r%2)*4)) & 0xF)
			for c := g * groupSize; c < min((g+1)*groupSize, cols); c++ {
				code := (wRow[c/2] >> uint((c%2)*4)) & 0xF
				deq[r*cols+c] = scale * (float32(code) - zp)
			}
		}
	}
	checkFiniteWellConditioned(t, "Qwen3.5-4B-M L0 up_projection (16 rows)", deq)
}

func TestRealWeightsQwen35_9B_S(t *testing.T) {
	snap, err := FindHFSnapshot("trymirai/Qwen3.5-9B-S")
	if err != nil {
		t.Skipf("HF snapshot absent: %v", err)
	}
	sf, err := OpenSafetensors(filepath.Join(snap, "model.safetensors"))
	if err != nil {
		t.Fatalf("OpenSafetensors: %v", err)
	}
	defer sf.Close()
	logBreakdown(t, "trymirai/Qwen3.5-9B-S", sf)

	specPath := filepath.Join(snap, "speculator", "model.safetensors")
	if ssf, err := OpenSafetensors(specPath); err == nil {
		defer ssf.Close()
		logBreakdown(t, "trymirai/Qwen3.5-9B-S/speculator", ssf)
	}

	// Sanity-dequantize Layer-0 dense MLP up_projection (QtipGaussianSpec V4, T6, R64).
	p := sf.Tree().Subtree("decoder").Subtree("transformer").Subtree("layers").Subtree("0").Subtree("mlp").Subtree("body").Subtree("up_projection").Subtree("weights")
	// Dense QtipGaussianSpec has scalar transition_bits rather than a slice, so parse directly.
	var denseSpec struct {
		QuantizationSpec struct {
			Type           string                  `json:"type"`
			VectorWidth    int                     `json:"vector_width"`
			TransitionBits int                     `json:"transition_bits"`
			RestartColumns int                     `json:"restart_columns"`
			Codebook       uzuTrellisCodebookJSON  `json:"codebook"`
		} `json:"quantization_spec"`
	}
	if err := p.MetadataJSON("spec", &denseSpec); err != nil {
		t.Fatalf("layer 0 up dense spec: %v", err)
	}
	codesRaw, codesMeta, err := p.Subtree("quantized").TensorBytes("codes", nil, DTypeU8)
	if err != nil {
		t.Fatalf("layer 0 up codes: %v", err)
	}
	scales, err := p.Subtree("quantized").ReadFloat32("scales", nil)
	if err != nil {
		t.Fatalf("layer 0 up scales: %v", err)
	}
	signs, err := p.ReadInt32("incoherence_signs.signs", nil)
	if err != nil {
		t.Fatalf("layer 0 up signs: %v", err)
	}
	qs := denseSpec.QuantizationSpec
	cols := len(signs)
	f := TrellisFormat{VectorWidth: qs.VectorWidth, TransitionBits: qs.TransitionBits, RestartColumns: qs.RestartColumns}
	wantRowBytes := f.RowBytes(cols)
	if codesMeta.Shape[1] != wantRowBytes {
		t.Fatalf("Qwen3.5-9B-S L0 up codes row_bytes=%d, want %d (V%d T%d R%d cols=%d)",
			codesMeta.Shape[1], wantRowBytes, qs.VectorWidth, qs.TransitionBits, qs.RestartColumns, cols)
	}
	sampleRows := min(16, codesMeta.Shape[0])
	tm := &TrellisMatrix{
		Rows:      sampleRows,
		Cols:      cols,
		Format:    f,
		Codebook:  TrellisCodebook{Scale: qs.Codebook.Scale, Offsets: qs.Codebook.Offsets},
		Codes:     codesRaw[:sampleRows*wantRowBytes],
		RowScales: scales[:sampleRows],
	}
	deq, err := tm.Dequantize()
	if err != nil {
		t.Fatalf("Qwen3.5-9B-S L0 up Dequantize: %v", err)
	}
	checkFiniteWellConditioned(t, fmt.Sprintf("Qwen3.5-9B-S L0 up_projection (16 rows, V%d T%d R%d)", qs.VectorWidth, qs.TransitionBits, qs.RestartColumns), deq)
}

func TestRealWeightsQwen4_35B_A3B_S(t *testing.T) {
	snap, err := FindHFSnapshot("trymirai/Qwen4-35B-A3B-S")
	if err != nil {
		t.Skipf("HF snapshot absent: %v", err)
	}
	sf, err := OpenSafetensors(filepath.Join(snap, "model.safetensors"))
	if err != nil {
		t.Fatalf("OpenSafetensors: %v", err)
	}
	defer sf.Close()
	logBreakdown(t, "trymirai/Qwen4-35B-A3B-S", sf)

	specPath := filepath.Join(snap, "speculator", "model.safetensors")
	if ssf, err := OpenSafetensors(specPath); err == nil {
		defer ssf.Close()
		logBreakdown(t, "trymirai/Qwen4-35B-A3B-S/speculator", ssf)
	}

	layer, err := LoadUzuMoELayer(sf, 0)
	if err != nil {
		t.Fatalf("LoadUzuMoELayer(0): %v", err)
	}
	t.Logf("Qwen4-35B-A3B-S Layer 0 MoE: format=%s prefix=%q H=%d MI=%d E_routed=%d E_shared=%d hasSharedGate=%v",
		layer.Format, layer.Prefix, layer.HiddenDim, layer.InterDim, layer.NumRouted, layer.NumShared, len(layer.SharedGateWeightsBF16) > 0)

	if layer.Format != UzuMoEMiraiS {
		t.Fatalf("expected Mirai-S Trellis format, got %s", layer.Format)
	}

	// Histogram of transition_bits across routed experts.
	hist := make(map[uint32]int)
	var sumT float64
	for _, tb := range layer.TrellisRoutedUp.TransitionBits {
		hist[tb]++
		sumT += float64(tb)
	}
	t.Logf("Layer 0 routed_up transition_bits: avg=%.3f hist=%v codebook=%+v",
		sumT/float64(len(layer.TrellisRoutedUp.TransitionBits)), hist, layer.TrellisRoutedUp.Codebook)

	// Verify router, shared gate, and expert 0 dequantization.
	checkFiniteWellConditioned(t, "Qwen4-35B-A3B-S L0 router", layer.RouterFloat32())
	if g := layer.SharedGateFloat32(); g != nil {
		checkFiniteWellConditioned(t, "Qwen4-35B-A3B-S L0 shared_gate", g)
	}

	e0Up, err := layer.TrellisRoutedUp.DequantizeExpert(0)
	if err != nil {
		t.Fatalf("DequantizeExpert(routed_up, 0): %v", err)
	}
	checkFiniteWellConditioned(t, fmt.Sprintf("Qwen4-35B-A3B-S L0 routed_up[0] (T=%d)", layer.TrellisRoutedUp.TransitionBits[0]), e0Up)

	e0UpUnrot, err := layer.TrellisRoutedUp.DequantizeExpertUnrotated(0)
	if err != nil {
		t.Fatalf("DequantizeExpertUnrotated(routed_up, 0): %v", err)
	}
	checkFiniteWellConditioned(t, "Qwen4-35B-A3B-S L0 routed_up[0] unrotated", e0UpUnrot)

	e0Dn, err := layer.TrellisRoutedDown.DequantizeExpert(0)
	if err != nil {
		t.Fatalf("DequantizeExpert(routed_down, 0): %v", err)
	}
	checkFiniteWellConditioned(t, fmt.Sprintf("Qwen4-35B-A3B-S L0 routed_down[0] (T=%d)", layer.TrellisRoutedDown.TransitionBits[0]), e0Dn)

	if layer.TrellisSharedUp != nil {
		s0Up, err := layer.TrellisSharedUp.DequantizeExpert(0)
		if err != nil {
			t.Fatalf("DequantizeExpert(shared_up, 0): %v", err)
		}
		checkFiniteWellConditioned(t, fmt.Sprintf("Qwen4-35B-A3B-S L0 shared_up[0] (T=%d)", layer.TrellisSharedUp.TransitionBits[0]), s0Up)
	}
}
