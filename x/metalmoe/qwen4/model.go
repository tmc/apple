package qwen4

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"

	"github.com/tmc/apple/x/metalmoe/quant"
)

// Shape constants of Qwen4-35B-A3B. Open checks them against the file.
const (
	modelDim    = 2048
	streams     = 4
	lowRank     = 256
	numLayers   = 40
	vocabSize   = 248320
	normEps     = 1e-6
	tokenBudget = 2048

	// Gated DeltaNet.
	dnHeads    = 32
	dnGroups   = 16
	dnHeadDim  = 128
	dnKeyDim   = dnGroups * dnHeadDim
	dnValueDim = dnHeads * dnHeadDim
	dnConvDim  = 2*dnKeyDim + dnValueDim
	dnKernel   = 4

	// Gated attention.
	atHeads    = 16
	atKVHeads  = 2
	atHeadDim  = 256
	ropeDim    = 64
	ropeBase   = 10000000.0
	atQKVDim   = (atHeads + 2*atKVHeads) * atHeadDim
	atIndexDim = 4*128 + 128

	// MoE.
	numExperts = 256
	topK       = 8
	expertDim  = 512
	sharedDim  = 512

	// N-gram injection.
	ngramSize      = 3
	ngramHeads     = 16
	ngramPerOrder  = 8
	ngramRowDim    = modelDim / ngramHeads
	ngramKernel    = 10
	ngramEOS       = 248044
	ngramLayer     = 1
	ngramGroupSize = 128
)

var ngramMultipliers = [ngramSize]uint64{23703573157769, 20109073645365, 8052911324071}

var ngramHeadVocab = [ngramHeads]uint64{
	10000019, 10000079, 10000103, 10000121, 10000139, 10000141, 10000169, 10000189,
	10000223, 10000229, 10000247, 10000253, 10000261, 10000271, 10000303, 10000339,
}

// connection is one gated residual connection (or the residual head).
type connection struct {
	norm      []float32 // [streams][modelDim]
	down      matrix    // streams*modelDim -> lowRank
	up        matrix    // lowRank -> streams*modelDim
	injection matrix    // streams*modelDim -> streams; nil for the head
}

type deltaNet struct {
	inProj  matrix    // modelDim -> dnConvDim + dnValueDim + 2*dnHeads
	conv    []float32 // [dnConvDim][dnKernel]
	aLog    []float32
	dtBias  []float32
	norm    []float32 // [dnHeadDim]
	outProj matrix
}

type attention struct {
	qkvg    matrix // modelDim -> atQKVDim + atIndexDim + atHeads*atHeadDim
	qNorm   []float32
	kNorm   []float32
	outProj matrix
}

// moeWeights holds one MoE layer.
type moeWeights struct {
	router     *bf16Matrix // numExperts x modelDim
	sharedGate *bf16Matrix // 1 x modelDim
	layer      *quant.UzuMoELayer
	upSigns    []int32 // routed and shared up input signs [modelDim]
	downSigns  []int32 // [expertDim]
	sharedUp   []int32
	sharedDown []int32
}

type ngramInjection struct {
	embCodes  []byte // [rows][ngramRowDim/2]
	embScales []byte // BF16 [rows]
	embBiases []byte // BF16 [rows]
	key       matrix // modelDim -> streams*modelDim
	value     matrix // modelDim -> modelDim
	keyNorm   []float32
	queryNorm []float32
	convNorm  []float32
	conv      []float32 // [streams*modelDim][ngramKernel]
}

type layer struct {
	mixerConn connection
	mlpConn   connection
	delta     *deltaNet  // nil for attention layers
	attn      *attention // nil for DeltaNet layers
	moe       moeWeights
}

// Model is a loaded Qwen4-35B-A3B decoder. Weights alias the mmap of the
// safetensors file.
type Model struct {
	sf     *quant.SafetensorsFile
	embed  *bf16Matrix // vocabSize x modelDim
	head   connection
	lmHead matrix
	layers [numLayers]layer
	ngram  ngramInjection

	// MoE computes expert layers. Open sets it to the CPU reference.
	MoE MoE

	// Numerics selects activation rounding; the zero value is FP32.
	Numerics Numerics
}

// Open maps the safetensors file at path and loads the decoder weights.
func Open(path string) (*Model, error) {
	sf, err := quant.OpenSafetensors(path)
	if err != nil {
		return nil, err
	}
	m := &Model{sf: sf}
	if err := m.load(); err != nil {
		sf.Close()
		return nil, err
	}
	m.MoE = &CPUMoE{M: m}
	return m, nil
}

// Close unmaps the weights.
func (m *Model) Close() error { return m.sf.Close() }

// IsAttention reports whether layer l uses gated attention.
func IsAttention(l int) bool { return l%4 == 3 }

func (m *Model) load() error {
	root := m.sf.Tree()
	dec := root.Subtree("decoder")
	var err error
	if m.embed, err = loadBF16(dec.Subtree("embedding").Subtree("input_embedding"), "weights", vocabSize, modelDim); err != nil {
		return err
	}
	if m.lmHead, err = loadLinear(dec.Subtree("embedding").Subtree("output_embedding"), vocabSize, modelDim); err != nil {
		return fmt.Errorf("load lm head: %w", err)
	}
	tf := dec.Subtree("transformer")
	if m.head, err = loadConnection(tf.Subtree("residual_head"), false); err != nil {
		return fmt.Errorf("load residual head: %w", err)
	}
	for l := range numLayers {
		if err := m.loadLayer(tf.Subtree("layers").Subtree(fmt.Sprint(l)), l); err != nil {
			return fmt.Errorf("load layer %d: %w", l, err)
		}
	}
	return m.loadNGram(tf.Subtree("layers").Subtree(fmt.Sprint(ngramLayer)).Subtree("prologue").Subtree("0"))
}

func (m *Model) loadLayer(t *quant.ParameterTree, l int) error {
	ly := &m.layers[l]
	var err error
	if ly.mixerConn, err = loadConnection(t.Subtree("mixer").Subtree("connection"), true); err != nil {
		return err
	}
	if ly.mlpConn, err = loadConnection(t.Subtree("mlp").Subtree("connection"), true); err != nil {
		return err
	}
	body := t.Subtree("mixer").Subtree("body")
	if IsAttention(l) {
		a := &attention{}
		at := body.Subtree("attention")
		if a.qkvg, err = loadLinear(at.Subtree("qkvg_projection"), atQKVDim+atIndexDim+atHeads*atHeadDim, modelDim); err != nil {
			return err
		}
		if a.outProj, err = loadLinear(at.Subtree("out_projection"), modelDim, atHeads*atHeadDim); err != nil {
			return err
		}
		if a.qNorm, err = at.ReadFloat32("query_norm.scales", []int{atHeadDim}); err != nil {
			return err
		}
		if a.kNorm, err = at.ReadFloat32("key_norm.scales", []int{atHeadDim}); err != nil {
			return err
		}
		ly.attn = a
	} else {
		d := &deltaNet{}
		if d.inProj, err = loadLinear(body.Subtree("in_proj"), dnConvDim+dnValueDim+2*dnHeads, modelDim); err != nil {
			return err
		}
		if d.outProj, err = loadLinear(body.Subtree("out_proj"), modelDim, dnValueDim); err != nil {
			return err
		}
		if d.conv, err = body.ReadFloat32("conv.weights", []int{dnConvDim, dnKernel}); err != nil {
			return err
		}
		if d.aLog, err = body.ReadFloat32("a_log", []int{dnHeads}); err != nil {
			return err
		}
		if d.dtBias, err = body.ReadFloat32("dt_bias", []int{dnHeads}); err != nil {
			return err
		}
		if d.norm, err = body.ReadFloat32("norm.scales", []int{dnHeadDim}); err != nil {
			return err
		}
		ly.delta = d
	}

	mb := t.Subtree("mlp").Subtree("body")
	mw := &ly.moe
	if mw.router, err = loadBF16(mb.Subtree("router").Subtree("weights"), "weights", numExperts, modelDim); err != nil {
		return err
	}
	if mw.sharedGate, err = loadBF16(mb.Subtree("gate").Subtree("weights"), "weights", 1, modelDim); err != nil {
		return err
	}
	if mw.layer, err = quant.LoadUzuMoELayer(m.sf, l); err != nil {
		return err
	}
	if mw.layer.Format != quant.UzuMoEMiraiS || mw.layer.NumRouted != numExperts ||
		mw.layer.InterDim != expertDim || mw.layer.HiddenDim != modelDim {
		return fmt.Errorf("unexpected MoE layer shape %+v", mw.layer)
	}
	ru, rd := mw.layer.TrellisRoutedUp, mw.layer.TrellisRoutedDown
	su, sd := mw.layer.TrellisSharedUp, mw.layer.TrellisSharedDown
	if ru.Rows != 2*expertDim || rd.Rows != modelDim || su.Rows != 2*sharedDim || sd.Rows != modelDim {
		return fmt.Errorf("unexpected expert shapes up %d down %d shared %d/%d", ru.Rows, rd.Rows, su.Rows, sd.Rows)
	}
	mw.upSigns, mw.downSigns, mw.sharedUp, mw.sharedDown = ru.Signs, rd.Signs, su.Signs, sd.Signs
	return nil
}

func (m *Model) loadNGram(t *quant.ParameterTree) error {
	g := &m.ngram
	var rows uint64
	for _, v := range ngramHeadVocab {
		rows += v
	}
	var spec struct {
		Type      string `json:"type"`
		Bits      int    `json:"bits"`
		GroupSize int    `json:"group_size"`
	}
	if err := t.Subtree("ngram_embedding").MetadataJSON("spec", &spec); err != nil {
		return err
	}
	if spec.Type != "MLXSpec" || spec.Bits != 4 || spec.GroupSize != ngramGroupSize {
		return fmt.Errorf("unexpected n-gram embedding spec %+v", spec)
	}
	var err error
	e := t.Subtree("ngram_embedding")
	if g.embCodes, _, err = e.TensorBytes("weights", []int{int(rows), ngramRowDim / 2}, quant.DTypeU8); err != nil {
		return err
	}
	if g.embScales, _, err = e.TensorBytes("scales", []int{int(rows), 1}, quant.DTypeBF16); err != nil {
		return err
	}
	if g.embBiases, _, err = e.TensorBytes("biases", []int{int(rows), 1}, quant.DTypeBF16); err != nil {
		return err
	}
	if g.key, err = loadLinear(t.Subtree("key_projection"), streams*modelDim, modelDim); err != nil {
		return err
	}
	if g.value, err = loadLinear(t.Subtree("value_projection"), modelDim, modelDim); err != nil {
		return err
	}
	if g.keyNorm, err = t.ReadFloat32("key_norm.scales", []int{streams, modelDim}); err != nil {
		return err
	}
	if g.queryNorm, err = t.ReadFloat32("query_norm.scales", []int{streams, modelDim}); err != nil {
		return err
	}
	if g.convNorm, err = t.ReadFloat32("conv_norm.scales", []int{streams, modelDim}); err != nil {
		return err
	}
	if g.conv, err = t.ReadFloat32("conv.weights", []int{streams * modelDim, ngramKernel}); err != nil {
		return err
	}
	return nil
}

func loadConnection(t *quant.ParameterTree, withInjection bool) (connection, error) {
	var c connection
	r := t.Subtree("reader")
	var err error
	if c.norm, err = r.ReadFloat32("norm.scales", []int{streams, modelDim}); err != nil {
		return c, err
	}
	if c.down, err = loadLinear(r.Subtree("down_projection"), lowRank, streams*modelDim); err != nil {
		return c, err
	}
	if c.up, err = loadLinear(r.Subtree("up_projection"), streams*modelDim, lowRank); err != nil {
		return c, err
	}
	if withInjection {
		if c.injection, err = loadLinear(t.Subtree("injection"), streams, streams*modelDim); err != nil {
			return c, err
		}
	}
	return c, nil
}

// weightSpec is the subset of Uzu's weight spec JSON that qwen4 reads.
type weightSpec struct {
	Type   string `json:"type"`
	Layout string `json:"layout"`
	Parts  []struct {
		Rows int        `json:"rows"`
		Spec weightSpec `json:"spec"`
	} `json:"parts"`
	QuantizationSpec *struct {
		Type           string          `json:"type"`
		VectorWidth    int             `json:"vector_width"`
		TransitionBits json.RawMessage `json:"transition_bits"`
		RestartColumns int             `json:"restart_columns"`
		Tape           int             `json:"tape"`
		Layout         string          `json:"layout"`
		Codebook       struct {
			Scale   float32    `json:"scale"`
			Offsets [4]float32 `json:"offsets"`
		} `json:"codebook"`
	} `json:"quantization_spec"`
	AdapterSpec     json.RawMessage `json:"adapter_spec"`
	IncoherenceSpec *struct {
		Type           string `json:"type"`
		ProcessingMode string `json:"processing_mode"`
	} `json:"incoherence_spec"`
}

// loadLinear loads the linear layer under t, whose weights live in
// t.weights with a spec at t.weights.spec (or t.spec for embeddings).
func loadLinear(t *quant.ParameterTree, rows, cols int) (matrix, error) {
	w := t.Subtree("weights")
	if !w.HasMetadata("spec") && t.HasMetadata("spec") {
		w = t
	}
	var spec weightSpec
	if err := w.MetadataJSON("spec", &spec); err != nil {
		return nil, err
	}
	return loadSpec(w, &spec, rows, cols)
}

func loadSpec(w *quant.ParameterTree, spec *weightSpec, rows, cols int) (matrix, error) {
	switch spec.Type {
	case "FullPrecisionSpec":
		if spec.Layout != "output_input" {
			return nil, fmt.Errorf("%sweights: layout %q", w.Prefix(), spec.Layout)
		}
		return loadBF16(w, "weights", rows, cols)
	case "OutputStackSpec":
		s := &stackMatrix{rows: rows}
		n := 0
		for i, p := range spec.Parts {
			pm, err := loadSpec(w.Subtree("parts").Subtree(fmt.Sprint(i)), &p.Spec, p.Rows, cols)
			if err != nil {
				return nil, err
			}
			s.parts = append(s.parts, pm)
			n += p.Rows
		}
		if n != rows {
			return nil, fmt.Errorf("%s: parts have %d rows, want %d", w.Prefix(), n, rows)
		}
		return s, nil
	case "HybridSpec":
		return loadQTIP(w, spec, rows, cols)
	}
	return nil, fmt.Errorf("%s: unsupported weight spec %q", w.Prefix(), spec.Type)
}

func loadQTIP(w *quant.ParameterTree, spec *weightSpec, rows, cols int) (matrix, error) {
	q := spec.QuantizationSpec
	if q == nil || q.Type != "QtipGaussianSpec" || q.VectorWidth != 2 || q.Tape != 2 || q.RestartColumns != 0 ||
		q.Layout != "output_input" || len(spec.AdapterSpec) > 0 && string(spec.AdapterSpec) != "null" ||
		spec.IncoherenceSpec == nil || spec.IncoherenceSpec.Type != "KroneckerSpec" ||
		spec.IncoherenceSpec.ProcessingMode != "input" {
		return nil, fmt.Errorf("%s: unsupported hybrid spec", w.Prefix())
	}
	var tb int
	if err := json.Unmarshal(q.TransitionBits, &tb); err != nil {
		return nil, fmt.Errorf("%s: transition_bits: %w", w.Prefix(), err)
	}
	rowBytes := trellisRowBytes(cols, tb)
	codes, _, err := w.TensorBytes("quantized.codes", []int{rows, rowBytes}, quant.DTypeU8)
	if err != nil {
		return nil, err
	}
	scales, err := w.ReadFloat32("quantized.scales", []int{rows})
	if err != nil {
		return nil, err
	}
	signs, err := w.ReadInt32("incoherence_signs.signs", []int{cols})
	if err != nil {
		return nil, err
	}
	orth, err := w.ReadFloat32("incoherence_signs.orthogonal_factor", []int{1, 1})
	if err != nil {
		return nil, err
	}
	if cols&(cols-1) != 0 {
		return nil, fmt.Errorf("%s: %d columns is not a power of two", w.Prefix(), cols)
	}
	return &qtipMatrix{
		t: trellisRows{
			codes:          codes,
			rowScales:      scales,
			rows:           rows,
			cols:           cols,
			transitionBits: tb,
			rowBytes:       rowBytes,
			codebook:       trellisCodebook{Scale: q.Codebook.Scale, Offsets: q.Codebook.Offsets},
		},
		signs: signs,
		orth:  orth[0],
	}, nil
}

func loadBF16(t *quant.ParameterTree, name string, rows, cols int) (*bf16Matrix, error) {
	b, _, err := t.TensorBytes(name, []int{rows, cols}, quant.DTypeBF16)
	if err != nil {
		return nil, err
	}
	return &bf16Matrix{data: b, rows: rows, cols: cols}, nil
}

func f32At(b []byte, i int) float32 {
	return math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
}
