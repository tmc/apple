package qwen4

import (
	"fmt"
	"math"
	"sort"

	"github.com/tmc/apple/x/metalmoe/quant"
)

// MoE computes the mixture-of-experts body of a layer for one token.
type MoE interface {
	Forward(layer int, x []float32) ([]float32, error)
}

// CPUMoE is the float32 CPU expert layer. It decodes trellis weights with
// this package's decoder, independent of x/metalmoe.
type CPUMoE struct{ M *Model }

// Route returns the top-k experts of x by router logit (lowest index on
// ties) and their softmax weights over the selected logits.
func Route(logits []float32) (experts [topK]int, weights [topK]float32) {
	idx := make([]int, len(logits))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return logits[idx[a]] > logits[idx[b]] })
	maxl := logits[idx[0]]
	var sum float32
	for i := range topK {
		experts[i] = idx[i]
		weights[i] = float32(math.Exp(float64(logits[idx[i]] - maxl)))
		sum += weights[i]
	}
	for i := range weights {
		weights[i] /= sum
	}
	return experts, weights
}

// Forward implements MoE.
func (c *CPUMoE) Forward(l int, x []float32) ([]float32, error) {
	mw := &c.M.layers[l].moe
	logits := make([]float32, numExperts)
	mw.router.MulVec(logits, x)
	experts, weights := Route(logits)
	gate := make([]float32, 1)
	mw.sharedGate.MulVec(gate, x)

	xr := rotate(x, mw.upSigns, 1)
	xrShared := xr
	if !equalSigns(mw.sharedUp, mw.upSigns) {
		xrShared = rotate(x, mw.sharedUp, 1)
	}
	out := make([]float32, modelDim)
	type job struct {
		up, down *quant.UzuTrellisProjection
		e        int
		w        float32
		xr       []float32
		signs    []int32
	}
	jobs := []job{{mw.layer.TrellisSharedUp, mw.layer.TrellisSharedDown, 0, sigmoid(gate[0]), xrShared, mw.sharedDown}}
	for i, e := range experts {
		jobs = append(jobs, job{mw.layer.TrellisRoutedUp, mw.layer.TrellisRoutedDown, e, weights[i], xr, mw.downSigns})
	}
	results := make([][]float32, len(jobs))
	errs := make([]error, len(jobs))
	parallelEach(len(jobs), func(j int) {
		jb := jobs[j]
		up, err := expertRows(jb.up, jb.e)
		if err != nil {
			errs[j] = err
			return
		}
		h := make([]float32, 2*expertDim)
		off := up.offset(jb.xr)
		for r := range h {
			h[r] = up.dotRow(r, jb.xr, off)
		}
		hidden := make([]float32, expertDim)
		for i := range hidden {
			hidden[i] = h[i] * silu(h[expertDim+i])
		}
		c.M.bf(hidden)
		hr := rotate(hidden, jb.signs, 1)
		down, err := expertRows(jb.down, jb.e)
		if err != nil {
			errs[j] = err
			return
		}
		y := make([]float32, modelDim)
		off = down.offset(hr)
		for r := range y {
			y[r] = jb.w * down.dotRow(r, hr, off)
		}
		results[j] = y
	})
	for j, err := range errs {
		if err != nil {
			return nil, err
		}
		for i, v := range results[j] {
			out[i] += v
		}
	}
	return out, nil
}

func equalSigns(a, b []int32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// expertRows returns expert e of p as trellis rows. Expert byte offsets
// are recomputed from the per-expert transition bits.
func expertRows(p *quant.UzuTrellisProjection, e int) (*trellisRows, error) {
	if p.VectorWidth != 2 || p.RestartColumns != 0 {
		return nil, fmt.Errorf("qwen4: unsupported expert trellis format")
	}
	off := 0
	for i := range e {
		off += p.Rows * trellisRowBytes(p.Cols, int(p.TransitionBits[i]))
	}
	tb := int(p.TransitionBits[e])
	rb := trellisRowBytes(p.Cols, tb)
	if off+p.Rows*rb > len(p.Codes) {
		return nil, fmt.Errorf("qwen4: expert %d codes out of range", e)
	}
	scales := make([]float32, p.Rows)
	for r := range scales {
		scales[r] = f32At(p.ScalesBytes, e*p.Rows+r)
	}
	return &trellisRows{
		codes:          p.Codes[off : off+p.Rows*rb],
		rowScales:      scales,
		rows:           p.Rows,
		cols:           p.Cols,
		transitionBits: tb,
		rowBytes:       rb,
		codebook:       trellisCodebook{Scale: p.Codebook.Scale, Offsets: p.Codebook.Offsets},
	}, nil
}
