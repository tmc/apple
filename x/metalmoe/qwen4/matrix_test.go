package qwen4

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/tmc/apple/x/metalmoe/quant"
)

// TestTrellisDecodeMatchesQuant cross-checks this package's trellis decoder,
// ported from Uzu's Rust reference, against x/metalmoe/quant's decoder.
func TestTrellisDecodeMatchesQuant(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, tc := range []struct{ rows, cols, bits int }{
		{3, 64, 4}, {2, 128, 7}, {2, 512, 10}, {1, 2048, 9}, {2, 96, 5},
	} {
		codes := make([]byte, tc.rows*trellisRowBytes(tc.cols, tc.bits))
		for i := range codes {
			codes[i] = byte(rng.Uint32())
		}
		scales := make([]float32, tc.rows)
		for i := range scales {
			scales[i] = rng.Float32() + 0.5
		}
		cb := quant.DefaultTrellisCodebook()
		qm := &quant.TrellisMatrix{
			Rows: tc.rows, Cols: tc.cols,
			Format:   quant.TrellisFormat{VectorWidth: 2, TransitionBits: tc.bits},
			Codebook: cb, Codes: codes, RowScales: scales,
		}
		want, err := qm.Dequantize()
		if err != nil {
			t.Fatalf("%+v: %v", tc, err)
		}
		tr := &trellisRows{
			codes: codes, rowScales: scales, rows: tc.rows, cols: tc.cols,
			transitionBits: tc.bits, rowBytes: trellisRowBytes(tc.cols, tc.bits),
			codebook: trellisCodebook{Scale: cb.Scale, Offsets: cb.Offsets},
		}
		x := make([]float32, tc.cols)
		for i := range x {
			x[i] = rng.Float32()*2 - 1
		}
		got := make([]float32, tc.cols)
		off := tr.offset(x)
		for r := range tc.rows {
			tr.decodeRow(r, got)
			var dot float64
			for k := range got {
				if got[k] != want[r*tc.cols+k] {
					t.Fatalf("%+v row %d col %d: decodeRow %v, quant %v", tc, r, k, got[k], want[r*tc.cols+k])
				}
				dot += float64(got[k]) * float64(x[k])
			}
			if d := tr.dotRow(r, x, off); math.Abs(float64(d)-dot) > 1e-3*(1+math.Abs(dot)) {
				t.Fatalf("%+v row %d: dotRow %v, want %v", tc, r, d, dot)
			}
		}
	}
}

func TestNGramIDsAtStart(t *testing.T) {
	// With no history every context token is EOS.
	a := ngramIDs(nil, 42)
	b := ngramIDs([]uint32{ngramEOS, ngramEOS}, 42)
	if a != b {
		t.Fatalf("empty history %v != EOS history %v", a, b)
	}
	var off uint64
	for h, id := range a {
		if uint64(id) < off || uint64(id) >= off+ngramHeadVocab[h] {
			t.Fatalf("head %d id %d outside [%d, %d)", h, id, off, off+ngramHeadVocab[h])
		}
		off += ngramHeadVocab[h]
	}
}
