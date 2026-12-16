package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/tmc/apple/x/ane/mil"
)

type modelConfig struct {
	Dim        int
	Heads      int
	Hidden     int
	Vocab      int
	PrefillLen int
	DecodeLen  int
}

func (c modelConfig) headDim() int { return c.Dim / c.Heads }

// modelWeights holds deterministic weights for a single-layer transformer block
// with token embeddings and an output LM head.
type modelWeights struct {
	Embed []float32 // [Vocab, Dim]
	RMS1  []float32 // [Dim]
	Wq    []float32 // [Dim, Dim] (outCh, inCh)
	Wk    []float32 // [Dim, Dim]
	Wv    []float32 // [Dim, Dim]
	Wo    []float32 // [Dim, Dim]
	RMS2  []float32 // [Dim]
	W1    []float32 // [Hidden, Dim]
	W2    []float32 // [Dim, Hidden]
	WLm   []float32 // [Vocab, Dim]
}

// newModelWeights creates deterministic, decorrelated weights so attention
// selects specific prompt positions rather than averaging uniformly.
func newModelWeights(cfg modelConfig) *modelWeights {
	dim, hidden, vocab := cfg.Dim, cfg.Hidden, cfg.Vocab
	scaleD := float32(1.0 / math.Sqrt(float64(dim)))
	scaleH := float32(1.0 / math.Sqrt(float64(hidden)))

	fill := func(n int, seed uint64, scale float32) []float32 {
		out := make([]float32, n)
		s := seed
		for i := range out {
			// SplitMix64 for reproducible, decorrelated pseudo-random values.
			s += 0x9e3779b97f4a7c15
			z := s
			z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
			z = (z ^ (z >> 27)) * 0x94d049bb133111eb
			z = z ^ (z >> 31)
			// Map to [-1, 1].
			u := float64(z>>11)*(1.0/float64(1<<53))*2.0 - 1.0
			out[i] = float32(u) * scale
		}
		return out
	}

	ones := func(n int, seed uint64) []float32 {
		out := fill(n, seed, 0.15)
		for i := range out {
			out[i] += 1.0
		}
		return out
	}

	return &modelWeights{
		Embed: fill(vocab*dim, 0x101, 0.8),
		RMS1:  ones(dim, 0x202),
		Wq:    fill(dim*dim, 0x303, scaleD*1.4),
		Wk:    fill(dim*dim, 0x404, scaleD*1.4),
		Wv:    fill(dim*dim, 0x505, scaleD*1.2),
		Wo:    fill(dim*dim, 0x606, scaleD*1.0),
		RMS2:  ones(dim, 0x707),
		W1:    fill(hidden*dim, 0x808, scaleD*1.2),
		W2:    fill(dim*hidden, 0x909, scaleH*1.0),
		WLm:   fill(vocab*dim, 0xa0a, scaleD*1.2),
	}
}

func makePromptTokens(vocab, n, offset int) []int {
	toks := make([]int, n)
	for i := range toks {
		toks[i] = (i*7 + offset*13 + 3) % vocab
	}
	return toks
}

func makeForcedTokens(vocab, n int) []int {
	toks := make([]int, n)
	for i := range toks {
		toks[i] = (i*11 + 5) % vocab
	}
	return toks
}

// embedPromptChannelFirst packs prompt embeddings into [dim, prefillLen]
// channel-first layout for the ANE prefill input IOSurface.
func embedPromptChannelFirst(w *modelWeights, dim int, prompt []int) []float32 {
	seq := len(prompt)
	x := make([]float32, dim*seq)
	for t, tok := range prompt {
		row := w.Embed[tok*dim : (tok+1)*dim]
		for c := 0; c < dim; c++ {
			x[c*seq+t] = row[c]
		}
	}
	return x
}

type weightOffsets struct {
	RMS1 uint64
	Wq   uint64
	Wk   uint64
	Wv   uint64
	Wo   uint64
	Mask uint64
	RMS2 uint64
	W1   uint64
	W2   uint64
}

// buildPrefillWeights packs all prefill weights and the causal mask into a
// single MIL Blob Storage v2 file so the ANE compiler sees one weight file.
func buildPrefillWeights(cfg modelConfig, w *modelWeights) ([]byte, weightOffsets, error) {
	bw := mil.NewBlobWriter()
	iRMS1 := bw.AddFloat16(w.RMS1)
	iWq := bw.AddFloat16(w.Wq)
	iWk := bw.AddFloat16(w.Wk)
	iWv := bw.AddFloat16(w.Wv)
	iWo := bw.AddFloat16(w.Wo)

	mask := make([]float32, cfg.PrefillLen*cfg.PrefillLen)
	for i := 0; i < cfg.PrefillLen; i++ {
		for j := i + 1; j < cfg.PrefillLen; j++ {
			mask[i*cfg.PrefillLen+j] = -65504.0
		}
	}
	iMask := bw.AddFloat16(mask)
	iRMS2 := bw.AddFloat16(w.RMS2)
	iW1 := bw.AddFloat16(w.W1)
	iW2 := bw.AddFloat16(w.W2)

	blob, err := bw.Build()
	if err != nil {
		return nil, weightOffsets{}, fmt.Errorf("build packed weights: %w", err)
	}
	off := weightOffsets{
		RMS1: bw.Offset(iRMS1),
		Wq:   bw.Offset(iWq),
		Wk:   bw.Offset(iWk),
		Wv:   bw.Offset(iWv),
		Wo:   bw.Offset(iWo),
		Mask: bw.Offset(iMask),
		RMS2: bw.Offset(iRMS2),
		W1:   bw.Offset(iW1),
		W2:   bw.Offset(iW2),
	}
	return blob, off, nil
}

// genPrefillMIL emits a MIL 1.3 program for the single-layer prefill block.
// It returns three uniform-shape [1, dim, 1, seq] fp16 outputs in alphabetical
// order (k_cache, out, v_cache) without concat so each maps to its own
// IOSurface for zero-copy Metal handoff.
func genPrefillMIL(cfg modelConfig, off weightOffsets) string {
	dim := cfg.Dim
	heads := cfg.Heads
	headDim := cfg.headDim()
	seq := cfg.PrefillLen
	hidden := cfg.Hidden
	scale := 1.0 / math.Sqrt(float64(headDim))

	const wpath = "@model_path/weights/weights.bin"
	var b strings.Builder
	fmt.Fprintf(&b, "program(1.3)\n%s\n{\n", mil.BuildInfo)
	fmt.Fprintf(&b, "    func main<ios18>(tensor<fp16, [1, %d, 1, %d]> x) {\n", dim, seq)

	// Attention RMSNorm.
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> sq1 = mul(x=x,y=x)[name=string(\"sq1\")];\n", dim, seq)
	b.WriteString("        tensor<int32, [1]> rax = const()[name=string(\"rax\"), val=tensor<int32, [1]>([1])];\n")
	b.WriteString("        bool kd = const()[name=string(\"kd\"), val=bool(true)];\n")
	fmt.Fprintf(&b, "        tensor<fp16, [1,1,1,%d]> ss1 = reduce_sum(x=sq1,axes=rax,keep_dims=kd)[name=string(\"ss1\")];\n", seq)
	fmt.Fprintf(&b, "        fp16 invd = const()[name=string(\"invd\"), val=fp16(%f)];\n", 1.0/float64(dim))
	fmt.Fprintf(&b, "        tensor<fp16, [1,1,1,%d]> ss1b = mul(x=ss1,y=invd)[name=string(\"ss1b\")];\n", seq)
	b.WriteString("        fp16 eps = const()[name=string(\"eps\"), val=fp16(0.00001)];\n")
	fmt.Fprintf(&b, "        tensor<fp16, [1,1,1,%d]> ss1c = add(x=ss1b,y=eps)[name=string(\"ss1c\")];\n", seq)
	b.WriteString("        fp16 nhalf = const()[name=string(\"nhalf\"), val=fp16(-0.5)];\n")
	fmt.Fprintf(&b, "        tensor<fp16, [1,1,1,%d]> rrms1 = pow(x=ss1c,y=nhalf)[name=string(\"rrms1\")];\n", seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> xr1 = mul(x=x,y=rrms1)[name=string(\"xr1\")];\n", dim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,1]> rw1 = const()[name=string(\"rw1\"), val=tensor<fp16, [1,%d,1,1]>(BLOBFILE(path=string(%q), offset=uint64(%d)))];\n", dim, dim, wpath, off.RMS1)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> xn1 = mul(x=xr1,y=rw1)[name=string(\"xn1\")];\n", dim, seq)

	// Shared 1x1 conv constants.
	b.WriteString("        string pt = const()[name=string(\"pt\"), val=string(\"valid\")];\n")
	b.WriteString("        tensor<int32, [2]> st = const()[name=string(\"st\"), val=tensor<int32, [2]>([1,1])];\n")
	b.WriteString("        tensor<int32, [4]> pd = const()[name=string(\"pd\"), val=tensor<int32, [4]>([0,0,0,0])];\n")
	b.WriteString("        tensor<int32, [2]> dl = const()[name=string(\"dl\"), val=tensor<int32, [2]>([1,1])];\n")
	b.WriteString("        int32 gr = const()[name=string(\"gr\"), val=int32(1)];\n")

	// Q, K, V, O weights.
	fmt.Fprintf(&b, "        tensor<fp16, [%d,%d,1,1]> Wq = const()[name=string(\"Wq\"), val=tensor<fp16, [%d,%d,1,1]>(BLOBFILE(path=string(%q), offset=uint64(%d)))];\n", dim, dim, dim, dim, wpath, off.Wq)
	fmt.Fprintf(&b, "        tensor<fp16, [%d,%d,1,1]> Wk = const()[name=string(\"Wk\"), val=tensor<fp16, [%d,%d,1,1]>(BLOBFILE(path=string(%q), offset=uint64(%d)))];\n", dim, dim, dim, dim, wpath, off.Wk)
	fmt.Fprintf(&b, "        tensor<fp16, [%d,%d,1,1]> Wv = const()[name=string(\"Wv\"), val=tensor<fp16, [%d,%d,1,1]>(BLOBFILE(path=string(%q), offset=uint64(%d)))];\n", dim, dim, dim, dim, wpath, off.Wv)
	fmt.Fprintf(&b, "        tensor<fp16, [%d,%d,1,1]> Wo = const()[name=string(\"Wo\"), val=tensor<fp16, [%d,%d,1,1]>(BLOBFILE(path=string(%q), offset=uint64(%d)))];\n", dim, dim, dim, dim, wpath, off.Wo)

	// QKV projections.
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> qf = conv(dilations=dl,groups=gr,pad=pd,pad_type=pt,strides=st,weight=Wq,x=xn1)[name=string(\"cq\")];\n", dim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> k_cache = conv(dilations=dl,groups=gr,pad=pd,pad_type=pt,strides=st,weight=Wk,x=xn1)[name=string(\"k_cache\")];\n", dim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> v_cache = conv(dilations=dl,groups=gr,pad=pd,pad_type=pt,strides=st,weight=Wv,x=xn1)[name=string(\"v_cache\")];\n", dim, seq)

	// Causal SDPA.
	fmt.Fprintf(&b, "        tensor<int32, [4]> qsh = const()[name=string(\"qsh\"), val=tensor<int32, [4]>([1,%d,%d,%d])];\n", heads, headDim, seq)
	b.WriteString("        tensor<int32, [4]> pm = const()[name=string(\"pm\"), val=tensor<int32, [4]>([0,1,3,2])];\n")
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,%d,%d]> q4 = reshape(shape=qsh,x=qf)[name=string(\"rq\")];\n", heads, headDim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,%d,%d]> q = transpose(perm=pm,x=q4)[name=string(\"tq\")];\n", heads, seq, headDim)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,%d,%d]> k4 = reshape(shape=qsh,x=k_cache)[name=string(\"rk\")];\n", heads, headDim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,%d,%d]> k = transpose(perm=pm,x=k4)[name=string(\"tk\")];\n", heads, seq, headDim)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,%d,%d]> v4 = reshape(shape=qsh,x=v_cache)[name=string(\"rv\")];\n", heads, headDim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,%d,%d]> v = transpose(perm=pm,x=v4)[name=string(\"tv\")];\n", heads, seq, headDim)
	b.WriteString("        bool tx = const()[name=string(\"tx\"), val=bool(false)];\n")
	b.WriteString("        bool ty = const()[name=string(\"ty\"), val=bool(true)];\n")
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,%d,%d]> sc1 = matmul(transpose_x=tx,transpose_y=ty,x=q,y=k)[name=string(\"mm1\")];\n", heads, seq, seq)
	fmt.Fprintf(&b, "        fp16 scv = const()[name=string(\"scv\"), val=fp16(%f)];\n", scale)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,%d,%d]> sc2 = mul(x=sc1,y=scv)[name=string(\"scl\")];\n", heads, seq, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,1,%d,%d]> cm = const()[name=string(\"cm\"), val=tensor<fp16, [1,1,%d,%d]>(BLOBFILE(path=string(%q), offset=uint64(%d)))];\n", seq, seq, seq, seq, wpath, off.Mask)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,%d,%d]> ms = add(x=sc2,y=cm)[name=string(\"msk\")];\n", heads, seq, seq)
	b.WriteString("        int32 sax = const()[name=string(\"sax\"), val=int32(-1)];\n")
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,%d,%d]> aw = softmax(axis=sax,x=ms)[name=string(\"sm\")];\n", heads, seq, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,%d,%d]> a4 = matmul(transpose_x=tx,transpose_y=tx,x=aw,y=v)[name=string(\"mm2\")];\n", heads, seq, headDim)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,%d,%d]> at = transpose(perm=pm,x=a4)[name=string(\"ta\")];\n", heads, headDim, seq)
	fmt.Fprintf(&b, "        tensor<int32, [4]> os = const()[name=string(\"os\"), val=tensor<int32, [4]>([1,%d,1,%d])];\n", dim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> af = reshape(shape=os,x=at)[name=string(\"ra\")];\n", dim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> oo = conv(dilations=dl,groups=gr,pad=pd,pad_type=pt,strides=st,weight=Wo,x=af)[name=string(\"co\")];\n", dim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> x2 = add(x=x,y=oo)[name=string(\"x2\")];\n", dim, seq)

	// FFN RMSNorm + ReLU^2 MLP + residual.
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> sq2 = mul(x=x2,y=x2)[name=string(\"sq2\")];\n", dim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,1,1,%d]> ss2 = reduce_sum(x=sq2,axes=rax,keep_dims=kd)[name=string(\"ss2\")];\n", seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,1,1,%d]> ss2b = mul(x=ss2,y=invd)[name=string(\"ss2b\")];\n", seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,1,1,%d]> ss2c = add(x=ss2b,y=eps)[name=string(\"ss2c\")];\n", seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,1,1,%d]> rrms2 = pow(x=ss2c,y=nhalf)[name=string(\"rrms2\")];\n", seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> xr2 = mul(x=x2,y=rrms2)[name=string(\"xr2\")];\n", dim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,1]> rw2 = const()[name=string(\"rw2\"), val=tensor<fp16, [1,%d,1,1]>(BLOBFILE(path=string(%q), offset=uint64(%d)))];\n", dim, dim, wpath, off.RMS2)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> xn2 = mul(x=xr2,y=rw2)[name=string(\"xn2\")];\n", dim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [%d,%d,1,1]> W1 = const()[name=string(\"W1\"), val=tensor<fp16, [%d,%d,1,1]>(BLOBFILE(path=string(%q), offset=uint64(%d)))];\n", hidden, dim, hidden, dim, wpath, off.W1)
	fmt.Fprintf(&b, "        tensor<fp16, [%d,%d,1,1]> W2 = const()[name=string(\"W2\"), val=tensor<fp16, [%d,%d,1,1]>(BLOBFILE(path=string(%q), offset=uint64(%d)))];\n", dim, hidden, dim, hidden, wpath, off.W2)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> h1 = conv(dilations=dl,groups=gr,pad=pd,pad_type=pt,strides=st,weight=W1,x=xn2)[name=string(\"cw1\")];\n", hidden, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> hr = relu(x=h1)[name=string(\"relu\")];\n", hidden, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> h2 = mul(x=hr,y=hr)[name=string(\"sqh\")];\n", hidden, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> ffn = conv(dilations=dl,groups=gr,pad=pd,pad_type=pt,strides=st,weight=W2,x=h2)[name=string(\"cw2\")];\n", dim, seq)
	fmt.Fprintf(&b, "        tensor<fp16, [1,%d,1,%d]> out = add(x=x2,y=ffn)[name=string(\"out\")];\n", dim, seq)

	b.WriteString("    } -> (k_cache, out, v_cache);\n}\n")
	return b.String()
}

type runResult struct {
	// Logits[0] is the prefill->decode boundary (after the last prompt token).
	// Logits[1..DecodeLen] are the forced subsequent decode steps.
	Logits      [][]float32
	PrefillDur  time.Duration
	HandoffDur  time.Duration
	DecodeDur   time.Duration
	TotalDur    time.Duration
}

// cpuRun executes the pure CPU float64 oracle for prefill + boundary logits +
// forced decode steps, keeping an explicit KV cache.
func cpuRun(cfg modelConfig, w *modelWeights, prompt, forced []int) runResult {
	dim := cfg.Dim
	heads := cfg.Heads
	headDim := cfg.headDim()
	hidden := cfg.Hidden
	vocab := cfg.Vocab
	seq := len(prompt)
	maxSeq := seq + len(forced)
	scale := 1.0 / math.Sqrt(float64(headDim))

	kCache := make([]float64, maxSeq*dim)
	vCache := make([]float64, maxSeq*dim)
	logits := make([][]float32, 1+len(forced))

	totalStart := time.Now()
	prefillStart := totalStart

	// Prefill all prompt tokens with causal attention + FFN.
	x := make([]float64, seq*dim)
	for t, tok := range prompt {
		for c := 0; c < dim; c++ {
			x[t*dim+c] = float64(w.Embed[tok*dim+c])
		}
	}
	qBuf := make([]float64, seq*dim)
	for t := 0; t < seq; t++ {
		xn := rmsNorm64(x[t*dim:(t+1)*dim], w.RMS1)
		matVec64(qBuf[t*dim:(t+1)*dim], w.Wq, xn, dim, dim)
		matVec64(kCache[t*dim:(t+1)*dim], w.Wk, xn, dim, dim)
		matVec64(vCache[t*dim:(t+1)*dim], w.Wv, xn, dim, dim)
	}

	var lastOut []float64
	attnOut := make([]float64, dim)
	oo := make([]float64, dim)
	x2 := make([]float64, dim)
	h1 := make([]float64, hidden)
	ffn := make([]float64, dim)
	outPos := make([]float64, dim)
	scores := make([]float64, maxSeq)

	for t := 0; t < seq; t++ {
		causalAttention64(attnOut, qBuf[t*dim:(t+1)*dim], kCache, vCache, t+1, heads, headDim, dim, scale, scores)
		matVec64(oo, w.Wo, attnOut, dim, dim)
		for c := 0; c < dim; c++ {
			x2[c] = x[t*dim+c] + oo[c]
		}
		xn2 := rmsNorm64(x2, w.RMS2)
		matVec64(h1, w.W1, xn2, hidden, dim)
		for j := 0; j < hidden; j++ {
			if h1[j] < 0 {
				h1[j] = 0
			} else {
				h1[j] = h1[j] * h1[j]
			}
		}
		matVec64(ffn, w.W2, h1, dim, hidden)
		for c := 0; c < dim; c++ {
			outPos[c] = x2[c] + ffn[c]
		}
		if t == seq-1 {
			lastOut = append([]float64(nil), outPos...)
		}
	}
	prefillDur := time.Since(prefillStart)

	decodeStart := time.Now()
	// Step 0: boundary logits from last prompt token.
	logits[0] = lmHead64(w.WLm, lastOut, vocab, dim)

	// Forced subsequent decode steps.
	xt := make([]float64, dim)
	qt := make([]float64, dim)
	for step, tok := range forced {
		pos := seq + step
		for c := 0; c < dim; c++ {
			xt[c] = float64(w.Embed[tok*dim+c])
		}
		xn := rmsNorm64(xt, w.RMS1)
		matVec64(qt, w.Wq, xn, dim, dim)
		matVec64(kCache[pos*dim:(pos+1)*dim], w.Wk, xn, dim, dim)
		matVec64(vCache[pos*dim:(pos+1)*dim], w.Wv, xn, dim, dim)

		causalAttention64(attnOut, qt, kCache, vCache, pos+1, heads, headDim, dim, scale, scores)
		matVec64(oo, w.Wo, attnOut, dim, dim)
		for c := 0; c < dim; c++ {
			x2[c] = xt[c] + oo[c]
		}
		xn2 := rmsNorm64(x2, w.RMS2)
		matVec64(h1, w.W1, xn2, hidden, dim)
		for j := 0; j < hidden; j++ {
			if h1[j] < 0 {
				h1[j] = 0
			} else {
				h1[j] = h1[j] * h1[j]
			}
		}
		matVec64(ffn, w.W2, h1, dim, hidden)
		for c := 0; c < dim; c++ {
			outPos[c] = x2[c] + ffn[c]
		}
		logits[step+1] = lmHead64(w.WLm, outPos, vocab, dim)
	}
	decodeDur := time.Since(decodeStart)

	return runResult{
		Logits:     logits,
		PrefillDur: prefillDur,
		DecodeDur:  decodeDur,
		TotalDur:   time.Since(totalStart),
	}
}

func rmsNorm64(x []float64, weight []float32) []float64 {
	var ss float64
	for _, v := range x {
		ss += v * v
	}
	rrms := 1.0 / math.Sqrt(ss/float64(len(x))+1e-5)
	out := make([]float64, len(x))
	for i, v := range x {
		out[i] = v * rrms * float64(weight[i])
	}
	return out
}

func matVec64(dst []float64, mat []float32, vec []float64, rows, cols int) {
	for r := 0; r < rows; r++ {
		var sum float64
		row := mat[r*cols : (r+1)*cols]
		for c := 0; c < cols; c++ {
			sum += float64(row[c]) * vec[c]
		}
		dst[r] = sum
	}
}

func causalAttention64(dst, q, kCache, vCache []float64, seqLen, heads, headDim, dim int, scale float64, scores []float64) {
	for h := 0; h < heads; h++ {
		hOff := h * headDim
		maxScore := math.Inf(-1)
		for t := 0; t < seqLen; t++ {
			var dot float64
			kBase := t*dim + hOff
			for d := 0; d < headDim; d++ {
				dot += q[hOff+d] * kCache[kBase+d]
			}
			s := dot * scale
			scores[t] = s
			if s > maxScore {
				maxScore = s
			}
		}
		var sumExp float64
		for t := 0; t < seqLen; t++ {
			e := math.Exp(scores[t] - maxScore)
			scores[t] = e
			sumExp += e
		}
		invSum := 1.0 / sumExp
		for d := 0; d < headDim; d++ {
			var acc float64
			for t := 0; t < seqLen; t++ {
				acc += (scores[t] * invSum) * vCache[t*dim+hOff+d]
			}
			dst[hOff+d] = acc
		}
	}
}

func lmHead64(wlm []float32, x []float64, vocab, dim int) []float32 {
	out := make([]float32, vocab)
	for v := 0; v < vocab; v++ {
		var sum float64
		row := wlm[v*dim : (v+1)*dim]
		for c := 0; c < dim; c++ {
			sum += float64(row[c]) * x[c]
		}
		out[v] = float32(sum)
	}
	return out
}
