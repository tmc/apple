package qwen4

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
)

// State is the per-sequence decoder state.
type State struct {
	pos    int
	stream []float32 // [streams][modelDim]

	dnConv [numLayers][]float32 // [dnConvDim][dnKernel-1]
	dnSSM  [numLayers][]float32 // [dnHeads][dnHeadDim(v)][dnHeadDim(k)]

	keys   [numLayers][]float32 // [pos][atKVHeads][atHeadDim]
	values [numLayers][]float32

	history   []uint32  // previous ngramSize-1 tokens, most recent last
	ngramConv []float32 // [ngramKernel-1][streams*modelDim]

	// Trace, when set, receives intermediate activations of each step.
	Trace func(Event)
}

// An Event is an intermediate activation observed during Model.Step.
// Its slices are only valid during the callback.
type Event struct {
	Layer int
	Kind  string // "moe-in", "moe-out", "layer-out"
	Data  []float32
}

// NewState returns an empty decoder state.
func (m *Model) NewState() *State {
	s := &State{
		stream:    make([]float32, streams*modelDim),
		ngramConv: make([]float32, (ngramKernel-1)*streams*modelDim),
	}
	for l := range numLayers {
		if !IsAttention(l) {
			s.dnConv[l] = make([]float32, dnConvDim*(dnKernel-1))
			s.dnSSM[l] = make([]float32, dnHeads*dnHeadDim*dnHeadDim)
		}
	}
	return s
}

// Pos returns the number of tokens consumed.
func (s *State) Pos() int { return s.pos }

// ErrContextTooLong is returned past the length where Uzu's sparse
// attention starts selecting key blocks.
var ErrContextTooLong = errors.New("qwen4: context longer than sparse-attention token budget")

// Step consumes token and, if logits is non-nil, writes the next-token
// logits into it.
func (m *Model) Step(s *State, token uint32, logits []float32) error {
	if s.pos >= tokenBudget {
		return ErrContextTooLong
	}
	if token >= vocabSize {
		return fmt.Errorf("qwen4: token %d out of range", token)
	}
	emb := make([]float32, modelDim)
	m.embed.row(int(token), emb)
	m.bf(emb)
	for st := range streams {
		copy(s.stream[st*modelDim:], emb)
	}
	for l := range numLayers {
		if l == ngramLayer {
			m.ngramInject(s, token)
		}
		ly := &m.layers[l]
		if ly.delta != nil {
			m.sublayer(s, &ly.mixerConn, func(x []float32) []float32 { return m.deltaNet(s, l, x) })
		} else {
			m.sublayer(s, &ly.mixerConn, func(x []float32) []float32 { return m.attention(s, l, x) })
		}
		var moeErr error
		m.sublayer(s, &ly.mlpConn, func(x []float32) []float32 {
			if s.Trace != nil {
				s.Trace(Event{Layer: l, Kind: "moe-in", Data: x})
			}
			out, err := m.MoE.Forward(l, x)
			if err != nil {
				moeErr = err
				return make([]float32, modelDim)
			}
			m.bf(out)
			if s.Trace != nil {
				s.Trace(Event{Layer: l, Kind: "moe-out", Data: out})
			}
			return out
		})
		if moeErr != nil {
			return fmt.Errorf("qwen4: layer %d moe: %w", l, moeErr)
		}
		if s.Trace != nil {
			s.Trace(Event{Layer: l, Kind: "layer-out", Data: s.stream})
		}
	}
	s.history = append(s.history, token)
	if len(s.history) > ngramSize-1 {
		s.history = s.history[1:]
	}
	s.pos++
	if logits != nil {
		_, hidden := m.read(&m.head, s.stream)
		m.mul(m.lmHead, logits, hidden)
	}
	return nil
}

// read applies a gated stream reader to stream, returning the normalized
// streams and their gated mix.
func (m *Model) read(c *connection, stream []float32) (normalized, mixed []float32) {
	normalized = make([]float32, streams*modelDim)
	for st := range streams {
		rmsNorm(normalized[st*modelDim:(st+1)*modelDim], stream[st*modelDim:(st+1)*modelDim], c.norm[st*modelDim:], 1)
	}
	m.bf(normalized)
	low := make([]float32, lowRank)
	m.mul(c.down, low, normalized)
	for i, v := range low {
		x := v / streams
		low[i] = x * sigmoid(x)
	}
	m.bf(low)
	mix := make([]float32, streams*modelDim)
	m.mul(c.up, mix, low)
	mixed = make([]float32, modelDim)
	for ch := range modelDim {
		var sum float32
		for st := range streams {
			i := st*modelDim + ch
			sum += sigmoid(mix[i]) * normalized[i]
		}
		mixed[ch] = sum / streams
	}
	return normalized, m.bf(mixed)
}

// sublayer runs body through gated residual connection c, updating s.stream.
func (m *Model) sublayer(s *State, c *connection, body func([]float32) []float32) {
	normalized, mixed := m.read(c, s.stream)
	inj := make([]float32, streams)
	m.mul(c.injection, inj, normalized)
	update := body(mixed)
	for st := range streams {
		w := 2 * sigmoid(inj[st]/streams)
		row := s.stream[st*modelDim : (st+1)*modelDim]
		for ch := range row {
			row[ch] += w * update[ch]
		}
	}
	m.bf(s.stream)
}

// rmsNorm writes x / rms(x) * (scale + offset) into dst.
func rmsNorm(dst, x, scale []float32, offset float32) {
	var ss float32
	for _, v := range x {
		ss += v * v
	}
	inv := float32(1 / math.Sqrt(float64(ss/float32(len(x))+normEps)))
	for i, v := range x {
		dst[i] = v * inv * (scale[i] + offset)
	}
}

func sigmoid(x float32) float32 { return float32(1 / (1 + math.Exp(-float64(x)))) }
func silu(x float32) float32    { return x * sigmoid(x) }

func (m *Model) deltaNet(s *State, l int, x []float32) []float32 {
	d := m.layers[l].delta
	proj := make([]float32, d.inProj.Rows())
	m.mul(d.inProj, proj, x)

	// Causal depthwise conv over q, k, v with SiLU.
	conv := s.dnConv[l]
	const taps = dnKernel - 1
	for ch := range dnConvDim {
		st := conv[ch*taps : (ch+1)*taps]
		w := d.conv[ch*dnKernel : (ch+1)*dnKernel]
		xv := proj[ch]
		acc := xv * w[taps]
		for t := range taps {
			acc += st[t] * w[t]
		}
		copy(st, st[1:])
		st[taps-1] = xv
		proj[ch] = m.bf1(silu(acc))
	}

	out := make([]float32, dnValueDim)
	ssm := s.dnSSM[l]
	z := proj[dnConvDim : dnConvDim+dnValueDim]
	headFn := func(hv int) {
		hk := hv / (dnHeads / dnGroups)
		q := slices.Clone(proj[hk*dnHeadDim : (hk+1)*dnHeadDim])
		k := slices.Clone(proj[dnKeyDim+hk*dnHeadDim : dnKeyDim+(hk+1)*dnHeadDim])
		l2Normalize(q)
		l2Normalize(k)
		qs := float32(1 / math.Sqrt(dnHeadDim))
		for j := range q {
			q[j] *= qs
		}
		beta := sigmoid(proj[dnConvDim+dnValueDim+hv])
		a := proj[dnConvDim+dnValueDim+dnHeads+hv] + d.dtBias[hv]
		sp := a
		if a <= 20 {
			sp = float32(math.Log1p(math.Exp(float64(a))))
		}
		decay := float32(math.Exp(float64(-float32(math.Exp(float64(d.aLog[hv]))) * sp)))
		var kq float32
		for j := range k {
			kq += k[j] * q[j]
		}
		o := make([]float32, dnHeadDim)
		for i := range dnHeadDim {
			v := proj[2*dnKeyDim+hv*dnHeadDim+i]
			row := ssm[(hv*dnHeadDim+i)*dnHeadDim : (hv*dnHeadDim+i+1)*dnHeadDim]
			var sq, sk float32
			for j, sv := range row {
				sq += sv * q[j]
				sk += sv * k[j]
			}
			delta := beta * (v - decay*sk)
			o[i] = decay*sq + delta*kq
			for j := range row {
				row[j] = decay*row[j] + k[j]*delta
			}
		}
		var ss float32
		for _, v := range o {
			ss += v * v
		}
		inv := float32(1 / math.Sqrt(float64(ss/dnHeadDim+normEps)))
		for i := range dnHeadDim {
			out[hv*dnHeadDim+i] = o[i] * inv * d.norm[i] * sigmoid(z[hv*dnHeadDim+i])
		}
	}
	parallelEach(dnHeads, headFn)
	y := make([]float32, modelDim)
	m.mul(d.outProj, y, m.bf(out))
	return y
}

func l2Normalize(v []float32) {
	var ss float32
	for _, x := range v {
		ss += x * x
	}
	inv := float32(1 / math.Sqrt(float64(ss+1e-6)))
	for i := range v {
		v[i] *= inv
	}
}

func (m *Model) attention(s *State, l int, x []float32) []float32 {
	a := m.layers[l].attn
	proj := make([]float32, a.qkvg.Rows())
	m.mul(a.qkvg, proj, x)
	gate := proj[len(proj)-atHeads*atHeadDim:]

	q := make([]float32, atHeads*atHeadDim)
	for h := range atHeads {
		qh := q[h*atHeadDim : (h+1)*atHeadDim]
		rmsNorm(qh, proj[h*atHeadDim:(h+1)*atHeadDim], a.qNorm, 1)
		m.bf(qh)
		rope(qh, s.pos)
		m.quantKV(m.bf(qh))
	}
	kv := make([]float32, 2*atKVHeads*atHeadDim)
	for h := range atKVHeads {
		kh := kv[h*atHeadDim : (h+1)*atHeadDim]
		off := (atHeads + h) * atHeadDim
		rmsNorm(kh, proj[off:off+atHeadDim], a.kNorm, 1)
		m.bf(kh)
		rope(kh, s.pos)
		m.quantKV(m.bf(kh))
		off = (atHeads + atKVHeads + h) * atHeadDim
		vh := kv[(atKVHeads+h)*atHeadDim : (atKVHeads+h+1)*atHeadDim]
		copy(vh, proj[off:off+atHeadDim])
		m.quantKV(vh)
	}
	s.keys[l] = append(s.keys[l], kv[:atKVHeads*atHeadDim]...)
	s.values[l] = append(s.values[l], kv[atKVHeads*atHeadDim:]...)
	n := s.pos + 1
	keys, values := s.keys[l], s.values[l]

	out := make([]float32, atHeads*atHeadDim)
	scale := float32(1 / math.Sqrt(atHeadDim))
	parallelEach(atHeads, func(h int) {
		g := h / (atHeads / atKVHeads)
		qh := q[h*atHeadDim : (h+1)*atHeadDim]
		scores := make([]float32, n)
		maxs := float32(math.Inf(-1))
		for t := range n {
			kt := keys[(t*atKVHeads+g)*atHeadDim : (t*atKVHeads+g+1)*atHeadDim]
			var dot float32
			for c := range kt {
				dot += qh[c] * kt[c]
			}
			scores[t] = dot * scale
			maxs = max(maxs, scores[t])
		}
		var sum float32
		for t := range scores {
			scores[t] = float32(math.Exp(float64(scores[t] - maxs)))
			sum += scores[t]
		}
		oh := out[h*atHeadDim : (h+1)*atHeadDim]
		for t := range n {
			p := scores[t] / sum
			vt := values[(t*atKVHeads+g)*atHeadDim : (t*atKVHeads+g+1)*atHeadDim]
			for c := range oh {
				oh[c] += p * vt[c]
			}
		}
		if m.Numerics == UzuLike {
			unrotateKV(oh)
			m.bf(oh)
		}
		for c := range oh {
			oh[c] *= sigmoid(gate[h*atHeadDim+c])
		}
	})
	y := make([]float32, modelDim)
	m.mul(a.outProj, y, m.bf(out))
	return y
}

// rope applies half-split rotary embedding to the first ropeDim channels.
func rope(v []float32, pos int) {
	const half = ropeDim / 2
	for i := range half {
		inv := 1 / math.Pow(ropeBase, float64(2*i)/ropeDim)
		ang := float64(pos) * float64(float32(inv))
		sin, cos := math.Sincos(ang)
		a, b := v[i], v[i+half]
		v[i] = a*float32(cos) - b*float32(sin)
		v[i+half] = b*float32(cos) + a*float32(sin)
	}
}

// ngramIDs returns the embedding row of each n-gram head for token given
// the previous tokens in history (most recent last). It follows Uzu's hash
// in encodable_block/stream_op/ngram_injection.rs.
func ngramIDs(history []uint32, token uint32) [ngramHeads]uint32 {
	var ctx [ngramSize - 1]uint64
	for i := range ctx {
		if j := len(history) - 1 - i; j >= 0 {
			ctx[i] = uint64(history[j])
		} else {
			ctx[i] = ngramEOS
		}
	}
	var ids [ngramHeads]uint32
	var headOff uint64
	for h := range ngramHeads {
		order := h/ngramPerOrder + 2
		hash := uint64(token) * ngramMultipliers[0]
		crossed := false
		for shift := 1; shift < order; shift++ {
			t := ctx[shift-1]
			if crossed {
				t = ngramEOS
			}
			crossed = crossed || t == ngramEOS
			hash ^= t * ngramMultipliers[shift]
		}
		ids[h] = uint32(hash%ngramHeadVocab[h] + headOff)
		headOff += ngramHeadVocab[h]
	}
	return ids
}

func (m *Model) ngramInject(s *State, token uint32) {
	g := &m.ngram
	ids := ngramIDs(s.history, token)
	emb := make([]float32, modelDim)
	for h, id := range ids {
		codes := g.embCodes[int(id)*ngramRowDim/2 : (int(id)+1)*ngramRowDim/2]
		scale := bf16(g.embScales[2*int(id):])
		bias := bf16(g.embBiases[2*int(id):])
		for j := range ngramRowDim {
			q := codes[j/2] >> (4 * uint(j%2)) & 15
			emb[h*ngramRowDim+j] = scale*float32(q) + bias
		}
	}
	m.bf(emb)
	keys := make([]float32, streams*modelDim)
	m.mul(g.key, keys, emb)
	values := make([]float32, modelDim)
	m.mul(g.value, values, emb)

	const channels = streams * modelDim
	gated := make([]float32, channels)
	convIn := make([]float32, channels)
	var vss float32
	for _, v := range values {
		vss += v * v
	}
	dim := float32(modelDim)
	for st := range streams {
		var kss, qss, dot float32
		for i := range modelDim {
			k := keys[st*modelDim+i]
			q := s.stream[st*modelDim+i]
			kss += k * k
			qss += q * q
			dot += k * (g.keyNorm[st*modelDim+i] + 1) * q * (g.queryNorm[st*modelDim+i] + 1)
		}
		kinv := float32(1 / math.Sqrt(float64(kss/dim+normEps)))
		qinv := float32(1 / math.Sqrt(float64(qss/dim+normEps)))
		logit := kinv * qinv * dot / float32(math.Sqrt(modelDim))
		var root float32
		if logit != 0 {
			root = float32(math.Copysign(math.Sqrt(float64(max(abs32(logit), 1e-6))), float64(logit)))
		}
		gate := sigmoid(root)
		cinv := float32(1 / math.Sqrt(float64(gate*gate*vss/dim+normEps)))
		for i := range modelDim {
			gv := gate * values[i]
			gated[st*modelDim+i] = m.bf1(gv)
			convIn[st*modelDim+i] = m.bf1(gv * cinv * (g.convNorm[st*modelDim+i] + 1))
		}
	}
	const rows = ngramKernel - 1
	st := s.ngramConv
	for ch := range channels {
		w := g.conv[ch*ngramKernel : (ch+1)*ngramKernel]
		var acc float32
		for t := range rows {
			acc += w[t] * st[t*channels+ch]
		}
		acc += w[rows] * convIn[ch]
		s.stream[ch] += gated[ch] + silu(acc)
		for t := 0; t < rows-1; t++ {
			st[t*channels+ch] = st[(t+1)*channels+ch]
		}
		st[(rows-1)*channels+ch] = convIn[ch]
	}
	m.bf(s.stream)
}

func abs32(x float32) float32 { return math.Float32frombits(math.Float32bits(x) &^ (1 << 31)) }

// Argmax returns the index of the largest logit, the lowest on ties.
func Argmax(logits []float32) int {
	best := 0
	for i, v := range logits {
		if v > logits[best] {
			best = i
		}
	}
	return best
}

// Margin returns the gap between the two largest logits.
func Margin(logits []float32) float32 {
	top := slices.Clone(logits)
	sort.Slice(top, func(i, j int) bool { return top[i] > top[j] })
	return top[0] - top[1]
}

// Generate feeds prompt and then greedily decodes n tokens. If force is
// non-nil, step i is fed force[i] instead of the argmax (teacher forcing).
// It returns the argmax at each generated position and its top-2 margin.
func (m *Model) Generate(prompt []uint32, n int, force []uint32) (ids []uint32, margins []float32, err error) {
	s := m.NewState()
	logits := make([]float32, vocabSize)
	for i, t := range prompt {
		var lg []float32
		if i == len(prompt)-1 {
			lg = logits
		}
		if err := m.Step(s, t, lg); err != nil {
			return nil, nil, err
		}
	}
	for i := range n {
		next := uint32(Argmax(logits))
		ids = append(ids, next)
		margins = append(margins, Margin(logits))
		if i == n-1 {
			break
		}
		feed := next
		if force != nil {
			feed = force[i]
		}
		if err := m.Step(s, feed, logits); err != nil {
			return ids, margins, err
		}
	}
	return ids, margins, nil
}
