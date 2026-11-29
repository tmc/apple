//go:build darwin

package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/tmc/apple/x/coremlcompiler"
	"github.com/tmc/apple/x/coremlcompiler/nnproto"
)

// specDecWeights holds deterministic weights for the 3-engine speculative
// decode pipeline:
//   - AMX draft block (x/bnnsgraph): 2-layer residual MLP (W1, B1, W2, B2)
//   - ANE verify FFN (x/ane): 1x1 Conv projection (WANE)
//   - Metal 4 verify + LM head (x/metal4): RMSNorm gamma (Gamma) + vocab head (WVocab, BVocab)
//   - Draft LM head (WVocabDraft, BVocabDraft): WVocab perturbed by DraftDelta
type specDecWeights struct {
	Dim        int
	Hidden     int
	Vocab      int
	DraftDelta float32
	Eps        float32

	// AMX draft residual MLP: y = x + W2 * relu(W1 * x + B1) + B2
	W1 []float32 // [Hidden, Dim]
	B1 []float32 // [Hidden]
	W2 []float32 // [Dim, Hidden]
	B2 []float32 // [Dim]

	// ANE parallel K-token Conv1x1 FFN: out = WANE * in (CHW [Dim, 1, Spatial])
	WANE []float32 // [Dim, Dim]

	// Metal 4 target RMSNorm + LM head
	Gamma  []float32 // [Dim]
	WVocab []float32 // [Vocab, Dim]
	BVocab []float32 // [Vocab]

	// Draft LM head (close to target; perturbed by DraftDelta to exercise realistic acceptance)
	WVocabDraft []float32 // [Vocab, Dim]
	BVocabDraft []float32 // [Vocab]
}

func makeSpecDecWeights(dim, hidden, vocab int, draftDelta float32) specDecWeights {
	scale1 := float32(1.0 / math.Sqrt(float64(dim)))
	scale2 := float32(1.0 / math.Sqrt(float64(hidden)))
	scaleV := float32(1.0 / math.Sqrt(float64(dim)))

	w1 := make([]float32, hidden*dim)
	for r := range hidden {
		for c := range dim {
			v := float32(((r*31+c*17)%251)-125) / 125.0
			w1[r*dim+c] = v * scale1 * 0.5
		}
	}
	b1 := make([]float32, hidden)
	for r := range hidden {
		b1[r] = float32(((r*13)%41)-20) * 0.004
	}
	w2 := make([]float32, dim*hidden)
	for r := range dim {
		for c := range hidden {
			v := float32(((r*23+c*29)%251)-125) / 125.0
			w2[r*hidden+c] = v * scale2 * 0.5
		}
	}
	b2 := make([]float32, dim)
	for r := range dim {
		b2[r] = float32(((r*19)%37)-18) * 0.004
	}

	// Well-conditioned diagonally dominant FFN matrix for ANE Conv1x1 so fp16
	// evaluation preserves high signal-to-noise ratio.
	wANE := make([]float32, dim*dim)
	for r := range dim {
		for c := range dim {
			if r == c {
				wANE[r*dim+c] = 0.5
			} else {
				v := float32(((r*11+c*7)%31)-15) / 15.0
				wANE[r*dim+c] = v * scale1 * 0.08
			}
		}
	}

	gamma := make([]float32, dim)
	for i := range dim {
		gamma[i] = 1.0 + float32((i%9)-4)*0.02
	}

	wVocab := make([]float32, vocab*dim)
	wVocabDraft := make([]float32, vocab*dim)
	for v := range vocab {
		for c := range dim {
			base := float32(((v*37+c*13)%251)-125) / 125.0 * scaleV
			wVocab[v*dim+c] = base
			perturb := float32(((v*19+c*43)%211)-105) / 105.0 * draftDelta
			wVocabDraft[v*dim+c] = base + perturb
		}
	}

	bVocab := make([]float32, vocab)
	bVocabDraft := make([]float32, vocab)
	for v := range vocab {
		base := float32(((v*29)%53)-26) * 0.005
		bVocab[v] = base
		bVocabDraft[v] = base + float32(((v*7)%19)-9)*0.002*draftDelta
	}

	return specDecWeights{
		Dim:         dim,
		Hidden:      hidden,
		Vocab:       vocab,
		DraftDelta:  draftDelta,
		Eps:         1e-5,
		W1:          w1,
		B1:          b1,
		W2:          w2,
		B2:          b2,
		WANE:        wANE,
		Gamma:       gamma,
		WVocab:      wVocab,
		BVocab:      bVocab,
		WVocabDraft: wVocabDraft,
		BVocabDraft: bVocabDraft,
	}
}

func makeSeedState(dim, step int) []float32 {
	x := make([]float32, dim)
	phase := float64(step) * 0.31
	for i := range dim {
		x[i] = float32(math.Sin(float64(i)*0.19+phase))*0.6 + float32(math.Cos(float64(i)*0.07-phase))*0.25
	}
	return x
}

// aneSpatialSize rounds K up to a 16-element multiple so ANE Conv1x1 compiles
// cleanly across Apple Silicon generations with 64-byte row alignment.
func aneSpatialSize(k int) int {
	if k <= 16 {
		return 16
	}
	return ((k + 15) / 16) * 16
}

func f32TensorVT(dims ...uint64) *coremlcompiler.ValueType {
	d := make([]coremlcompiler.Dimension, len(dims))
	for i, v := range dims {
		d[i] = coremlcompiler.Dimension{Constant: v}
	}
	return &coremlcompiler.ValueType{
		TensorType: &coremlcompiler.TensorType{
			DataType:   coremlcompiler.DataTypeFloat32,
			Rank:       int64(len(dims)),
			Dimensions: d,
		},
	}
}

func f32Bytes(vals []float32) []byte {
	b := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(v))
	}
	return b
}

func stringVal(s string) *coremlcompiler.Value {
	return &coremlcompiler.Value{
		Type: &coremlcompiler.ValueType{
			TensorType: &coremlcompiler.TensorType{DataType: coremlcompiler.DataTypeString},
		},
		Immediate: &coremlcompiler.ImmediateValue{
			Tensor: &coremlcompiler.TensorValue{Strings: []string{s}},
		},
	}
}

func blobConstOp(name string, vt *coremlcompiler.ValueType, ref coremlcompiler.BlobRef) *coremlcompiler.Operation {
	return &coremlcompiler.Operation{
		Type: "const",
		Attributes: map[string]*coremlcompiler.Value{
			"name": stringVal(name),
			"val": {
				Type:     vt,
				BlobFile: &coremlcompiler.BlobFileValue{FileName: ref.Path, Offset: ref.Offset},
			},
		},
		Outputs: []coremlcompiler.NamedValueType{{Name: name, Type: vt}},
	}
}

func refArg(name string) *coremlcompiler.Argument {
	return &coremlcompiler.Argument{Bindings: []coremlcompiler.Binding{{Name: name}}}
}

// compileDraftMLModelC builds a pure-Go batch=1 residual MLP .mlmodelc bundle
// for x/bnnsgraph (AMX/CPU execution):
//
//	h = relu(linear(x, w1, b1))
//	p = linear(h, w2, b2)
//	y = add(p, x)
func compileDraftMLModelC(dir string, w specDecWeights) (string, error) {
	files, refs, err := coremlcompiler.BuildWeights([]coremlcompiler.WeightTensor{
		{Name: "w1", DType: coremlcompiler.BlobDataTypeFloat32, Data: f32Bytes(w.W1)},
		{Name: "b1", DType: coremlcompiler.BlobDataTypeFloat32, Data: f32Bytes(w.B1)},
		{Name: "w2", DType: coremlcompiler.BlobDataTypeFloat32, Data: f32Bytes(w.W2)},
		{Name: "b2", DType: coremlcompiler.BlobDataTypeFloat32, Data: f32Bytes(w.B2)},
	}, coremlcompiler.BlobLayoutSingleFile)
	if err != nil {
		return "", fmt.Errorf("build draft weights: %w", err)
	}
	weightRoot := filepath.Join(dir, "draft_weights")
	if err := coremlcompiler.WriteWeightRoot(weightRoot, files); err != nil {
		return "", fmt.Errorf("write draft weights: %w", err)
	}

	dim := uint64(w.Dim)
	hid := uint64(w.Hidden)
	prog := &coremlcompiler.Program{
		Functions: map[string]*coremlcompiler.Function{
			"main": {
				Inputs: []coremlcompiler.NamedValueType{
					{Name: "x", Type: f32TensorVT(1, dim)},
				},
				OpSet: "CoreML8",
				BlockSpecializations: map[string]*coremlcompiler.Block{
					"CoreML8": {
						Operations: []*coremlcompiler.Operation{
							blobConstOp("w1", f32TensorVT(hid, dim), refs["w1"]),
							blobConstOp("b1", f32TensorVT(hid), refs["b1"]),
							blobConstOp("w2", f32TensorVT(dim, hid), refs["w2"]),
							blobConstOp("b2", f32TensorVT(dim), refs["b2"]),
							{
								Type: "linear",
								Inputs: map[string]*coremlcompiler.Argument{
									"x":      refArg("x"),
									"weight": refArg("w1"),
									"bias":   refArg("b1"),
								},
								Outputs: []coremlcompiler.NamedValueType{{Name: "h0", Type: f32TensorVT(1, hid)}},
							},
							{
								Type:    "relu",
								Inputs:  map[string]*coremlcompiler.Argument{"x": refArg("h0")},
								Outputs: []coremlcompiler.NamedValueType{{Name: "h", Type: f32TensorVT(1, hid)}},
							},
							{
								Type: "linear",
								Inputs: map[string]*coremlcompiler.Argument{
									"x":      refArg("h"),
									"weight": refArg("w2"),
									"bias":   refArg("b2"),
								},
								Outputs: []coremlcompiler.NamedValueType{{Name: "p", Type: f32TensorVT(1, dim)}},
							},
							{
								Type: "add",
								Inputs: map[string]*coremlcompiler.Argument{
									"x": refArg("p"),
									"y": refArg("x"),
								},
								Outputs: []coremlcompiler.NamedValueType{{Name: "y", Type: f32TensorVT(1, dim)}},
							},
						},
						Outputs: []string{"y"},
					},
				},
			},
		},
	}

	inDesc, err := coremlcompiler.TensorFeatureDescription("x", "fp32", []int64{1, int64(w.Dim)})
	if err != nil {
		return "", err
	}
	outDesc, err := coremlcompiler.TensorFeatureDescription("y", "fp32", []int64{1, int64(w.Dim)})
	if err != nil {
		return "", err
	}
	desc := coremlcompiler.ModelDescription{
		Inputs:  []coremlcompiler.FeatureDescription{inDesc},
		Outputs: []coremlcompiler.FeatureDescription{outDesc},
	}

	bundle := filepath.Join(dir, "draft_mlp.mlmodelc")
	if err := coremlcompiler.CompileProgram(prog, 9, desc, weightRoot, bundle); err != nil {
		return "", fmt.Errorf("compile draft program: %w", err)
	}
	return bundle, nil
}

// compileANEVerifyPackage builds a pure-Go CoreML 1x1 convolution package
// ([Dim, 1, Spatial] -> [Dim, 1, Spatial]) for parallel K-token FFN evaluation
// on the Apple Neural Engine via x/ane.
func compileANEVerifyPackage(dir string, w specDecWeights, spatial int) (string, error) {
	conv, err := nnproto.Conv1x1("verify_ffn", "x", "out", w.Dim, w.Dim, w.WANE)
	if err != nil {
		return "", fmt.Errorf("nnproto conv1x1: %w", err)
	}
	m := nnproto.Model{
		Inputs:  []nnproto.Feature{{Name: "x", Shape: []int64{int64(w.Dim), 1, int64(spatial)}}},
		Outputs: []nnproto.Feature{{Name: "out", Shape: []int64{int64(w.Dim), 1, int64(spatial)}}},
		Layers:  []nnproto.Layer{conv},
	}
	protoBytes, err := m.Encode()
	if err != nil {
		return "", fmt.Errorf("nnproto encode: %w", err)
	}
	mlmodelPath := filepath.Join(dir, "ane_verify_ffn.mlmodel")
	if err := os.WriteFile(mlmodelPath, protoBytes, 0o644); err != nil {
		return "", fmt.Errorf("write mlmodel: %w", err)
	}
	modelcPath, err := coremlcompiler.CompileMLModelAtURL(mlmodelPath)
	if err != nil {
		return "", fmt.Errorf("compile ane mlmodel: %w", err)
	}
	return modelcPath, nil
}

// cpuRoundReference holds the float64 CPU reference outputs for one K-token
// speculative decode round.
type cpuRoundReference struct {
	DraftStates    []float32 // [K, Dim]
	ANEOut         []float32 // [K, Dim]
	VerifiedHidden []float32 // [K, Dim]
	DraftLogits    []float32 // [K, Vocab]
	TargetLogits   []float32 // [K, Vocab]
	DraftTokens    []uint32  // [K]
	TargetTokens   []uint32  // [K]
	Accepted       int
}

// runCPUDraftStep computes one batch=1 residual MLP step in float64 precision.
func runCPUDraftStep(x []float32, w specDecWeights, hBuf []float64, out []float32) {
	for r := range w.Hidden {
		sum := float64(w.B1[r])
		row := w.W1[r*w.Dim : (r+1)*w.Dim]
		for c := range w.Dim {
			sum += float64(x[c]) * float64(row[c])
		}
		if sum < 0 {
			sum = 0
		}
		hBuf[r] = sum
	}
	for r := range w.Dim {
		sum := float64(w.B2[r])
		row := w.W2[r*w.Hidden : (r+1)*w.Hidden]
		for c := range w.Hidden {
			sum += hBuf[c] * float64(row[c])
		}
		out[r] = float32(sum + float64(x[r]))
	}
}

// runCPURound computes the full float64 reference for one K-token speculative
// decode round starting from seed [Dim].
func runCPURound(seed []float32, k int, w specDecWeights) cpuRoundReference {
	hBuf := make([]float64, w.Hidden)
	cur := make([]float32, w.Dim)
	copy(cur, seed)

	draftStates := make([]float32, k*w.Dim)
	for t := range k {
		next := draftStates[t*w.Dim : (t+1)*w.Dim]
		runCPUDraftStep(cur, w, hBuf, next)
		copy(cur, next)
	}

	aneOut := make([]float32, k*w.Dim)
	for t := range k {
		inTok := draftStates[t*w.Dim : (t+1)*w.Dim]
		outTok := aneOut[t*w.Dim : (t+1)*w.Dim]
		for r := range w.Dim {
			var sum float64
			row := w.WANE[r*w.Dim : (r+1)*w.Dim]
			for c := range w.Dim {
				sum += float64(row[c]) * float64(inTok[c])
			}
			outTok[r] = float32(sum)
		}
	}

	verified := cpuVerifyRMSNorm(draftStates, aneOut, k, w)
	draftLogits, draftTokens := cpuLogitsAndArgmax(draftStates, w.WVocabDraft, w.BVocabDraft, k, w.Dim, w.Vocab)
	targetLogits, targetTokens := cpuLogitsAndArgmax(verified, w.WVocab, w.BVocab, k, w.Dim, w.Vocab)

	return cpuRoundReference{
		DraftStates:    draftStates,
		ANEOut:         aneOut,
		VerifiedHidden: verified,
		DraftLogits:    draftLogits,
		TargetLogits:   targetLogits,
		DraftTokens:    draftTokens,
		TargetTokens:   targetTokens,
		Accepted:       countAcceptedPrefix(draftTokens, targetTokens),
	}
}

// cpuVerifyRMSNorm computes verified[t] = rmsnorm(aneOut[t] + draftIn[t]) * gamma.
func cpuVerifyRMSNorm(draftIn, aneOut []float32, k int, w specDecWeights) []float32 {
	out := make([]float32, k*w.Dim)
	for t := range k {
		base := t * w.Dim
		var ss float64
		for c := range w.Dim {
			v := float64(draftIn[base+c]) + float64(aneOut[base+c])
			ss += v * v
		}
		invRMS := 1.0 / math.Sqrt(ss/float64(w.Dim)+float64(w.Eps))
		for c := range w.Dim {
			v := float64(draftIn[base+c]) + float64(aneOut[base+c])
			out[base+c] = float32(v * invRMS * float64(w.Gamma[c]))
		}
	}
	return out
}

func cpuLogitsAndArgmax(hidden, weight, bias []float32, k, dim, vocab int) ([]float32, []uint32) {
	logits := make([]float32, k*vocab)
	tokens := make([]uint32, k)
	for t := range k {
		h := hidden[t*dim : (t+1)*dim]
		bestTok := uint32(0)
		bestVal := float32(math.Inf(-1))
		for v := range vocab {
			sum := float64(bias[v])
			row := weight[v*dim : (v+1)*dim]
			for c := range dim {
				sum += float64(h[c]) * float64(row[c])
			}
			lv := float32(sum)
			logits[t*vocab+v] = lv
			if lv > bestVal {
				bestVal = lv
				bestTok = uint32(v)
			}
		}
		tokens[t] = bestTok
	}
	return logits, tokens
}

// countAcceptedPrefix returns the number of consecutive draft tokens accepted
// under greedy speculative decoding (stops at the first mismatch).
func countAcceptedPrefix(draftTokens, targetTokens []uint32) int {
	n := min(len(draftTokens), len(targetTokens))
	accepted := 0
	for i := range n {
		if draftTokens[i] != targetTokens[i] {
			break
		}
		accepted++
	}
	return accepted
}

func maxAbsDiff(a, b []float32) float64 {
	n := min(len(a), len(b))
	var m float64
	for i := range n {
		d := math.Abs(float64(a[i]) - float64(b[i]))
		if d > m {
			m = d
		}
	}
	return m
}

// float32ToFP16 converts a float32 to IEEE 754 binary16 (round-to-nearest-even).
func float32ToFP16(f float32) uint16 {
	bits := math.Float32bits(f)
	sign := uint16((bits >> 16) & 0x8000)
	exp := int((bits>>23)&0xff) - 127 + 15
	frac := bits & 0x7fffff
	switch {
	case exp <= 0:
		if exp < -10 {
			return sign
		}
		frac = (frac | 0x800000) >> uint(1-exp)
		return sign | uint16((frac+0x1000)>>13)
	case exp >= 31:
		return sign | 0x7c00
	default:
		return sign | uint16(exp<<10) | uint16((frac+0x1000)>>13)
	}
}

// fp16ToFloat32 converts an IEEE 754 binary16 value to float32.
func fp16ToFloat32(h uint16) float32 {
	sign := uint32(h>>15) << 31
	exp := uint32((h >> 10) & 0x1f)
	frac := uint32(h & 0x3ff)
	switch exp {
	case 0:
		if frac == 0 {
			return math.Float32frombits(sign)
		}
		// Subnormal.
		for (frac & 0x400) == 0 {
			frac <<= 1
			exp--
		}
		exp++
		frac &= 0x3ff
		return math.Float32frombits(sign | ((exp + 112) << 23) | (frac << 13))
	case 31:
		return math.Float32frombits(sign | 0x7f800000 | (frac << 13))
	default:
		return math.Float32frombits(sign | ((exp + 112) << 23) | (frac << 13))
	}
}
