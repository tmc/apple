package linear

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sync"

	"github.com/tmc/apple/x/ane/mil"
	"github.com/tmc/apple/x/ane/model"
)

const defaultQoS = uint32(21)

var errExecutorClosed = errors.New("executor closed")

// Options configures linear execution.
type Options struct {
	QoS uint32
}

// Stats reports cache and compile counters.
type Stats struct {
	Compiles  int
	CacheHits int
	Kernels   int
}

// CallStats reports per-call execution details.
type CallStats struct {
	Compiled      bool
	HWExecutionNS uint64
}

// Executor caches compiled kernels and runs linear forwards.
type Executor struct {
	qos uint32

	mu      sync.Mutex
	gen     uint64
	kernels map[string]*compiledKernel
	pending map[string]*pendingKernel
	stats   Stats

	// Test hooks for deterministic concurrency tests.
	compileFn func(w []float32, batch, inDim, outDim int, qos uint32) (*model.Kernel, error)
	closeFn   func(*model.Kernel)
}

type pendingKernel struct {
	done chan struct{}
	ck   *compiledKernel
	err  error
}

type compiledKernel struct {
	mu     sync.Mutex
	closed bool
	k      *model.Kernel

	inCF  []float32
	outCF []float32
}

// New creates a linear executor.
func New(opts Options) *Executor {
	qos := opts.QoS
	if qos == 0 {
		qos = defaultQoS
	}
	return &Executor{
		qos:     qos,
		kernels: make(map[string]*compiledKernel),
		pending: make(map[string]*pendingKernel),
	}
}

// Stats returns a snapshot of executor counters.
func (e *Executor) Stats() Stats {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.stats
}

// Close releases all cached kernels and fences any in-flight compilations
// started before Close so they cannot repopulate the cache.
func (e *Executor) Close() {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.gen++
	ks := make([]*compiledKernel, 0, len(e.kernels))
	for _, k := range e.kernels {
		ks = append(ks, k)
	}
	e.kernels = make(map[string]*compiledKernel)
	e.pending = make(map[string]*pendingKernel)
	e.stats.Kernels = 0
	e.mu.Unlock()

	for _, ck := range ks {
		e.closeKernel(ck)
	}
}

func (e *Executor) closeKernel(ck *compiledKernel) {
	if ck == nil {
		return
	}
	ck.mu.Lock()
	defer ck.mu.Unlock()
	if ck.closed {
		return
	}
	ck.closed = true
	if e.closeFn != nil {
		e.closeFn(ck.k)
		return
	}
	if ck.k != nil {
		ck.k.Close()
	}
}

// Linear computes x*w^T where x is [batch,inDim] and w is [outDim,inDim].
//
// x and w use row-major layout.
func (e *Executor) Linear(ctx context.Context, x, w []float32, batch, inDim, outDim int) ([]float32, error) {
	out, _, err := e.LinearWithStats(ctx, x, w, batch, inDim, outDim)
	return out, err
}

// LinearWithStats computes x*w^T and returns per-call execution stats.
func (e *Executor) LinearWithStats(ctx context.Context, x, w []float32, batch, inDim, outDim int) ([]float32, CallStats, error) {
	if err := e.checkInputs(ctx, x, w, batch, inDim, outDim); err != nil {
		return nil, CallStats{}, err
	}
	out := make([]float32, batch*outDim)
	st, err := e.linearIntoWithStats(ctx, out, x, w, batch, inDim, outDim)
	if err != nil {
		return nil, st, err
	}
	return out, st, nil
}

// LinearIntoWithStats computes x*w^T into dst and returns per-call execution stats.
//
// dst must have length batch*outDim and uses row-major layout.
func (e *Executor) LinearIntoWithStats(ctx context.Context, dst, x, w []float32, batch, inDim, outDim int) (CallStats, error) {
	if err := e.checkInputs(ctx, x, w, batch, inDim, outDim); err != nil {
		return CallStats{}, err
	}
	if len(dst) != batch*outDim {
		return CallStats{}, fmt.Errorf("output length=%d want=%d", len(dst), batch*outDim)
	}

	return e.linearIntoWithStats(ctx, dst, x, w, batch, inDim, outDim)
}

func (e *Executor) linearIntoWithStats(ctx context.Context, dst, x, w []float32, batch, inDim, outDim int) (CallStats, error) {
	var st CallStats
	ck, compiled, err := e.kernelFor(ctx, w, batch, inDim, outDim)
	if err != nil {
		return st, err
	}
	st.Compiled = compiled
	if err := ctxErr(ctx); err != nil {
		return st, err
	}

	ck.mu.Lock()
	if ck.closed {
		ck.mu.Unlock()
		return st, errExecutorClosed
	}
	est, err := ck.evalInto(dst, x, batch, inDim, outDim)
	ck.mu.Unlock()
	if err != nil {
		return st, fmt.Errorf("linear eval: %w", err)
	}
	st.HWExecutionNS = est.HWExecutionNS
	return st, nil
}

// Prepare compiles and caches a kernel for the provided shape and weights.
func (e *Executor) Prepare(w []float32, batch, inDim, outDim int) error {
	if e == nil {
		return fmt.Errorf("linear executor is nil")
	}
	if err := checkShape(batch, inDim, outDim); err != nil {
		return err
	}
	if len(w) != outDim*inDim {
		return fmt.Errorf("weight length=%d want=%d", len(w), outDim*inDim)
	}
	_, _, err := e.kernelFor(context.Background(), w, batch, inDim, outDim)
	if err != nil {
		return fmt.Errorf("prepare kernel: %w", err)
	}
	return nil
}

func (e *Executor) kernelFor(ctx context.Context, w []float32, batch, inDim, outDim int) (*compiledKernel, bool, error) {
	key := kernelKey(w, batch, inDim, outDim)

	e.mu.Lock()
	gen := e.gen
	if ck := e.kernels[key]; ck != nil {
		e.stats.CacheHits++
		e.mu.Unlock()
		return ck, false, nil
	}
	if p := e.pending[key]; p != nil {
		e.mu.Unlock()
		var ctxDone <-chan struct{}
		if ctx != nil {
			ctxDone = ctx.Done()
		}
		select {
		case <-p.done:
		case <-ctxDone:
			return nil, false, ctx.Err()
		}
		if p.err != nil {
			return nil, false, p.err
		}
		e.mu.Lock()
		if e.gen != gen {
			e.mu.Unlock()
			return nil, false, errExecutorClosed
		}
		e.stats.CacheHits++
		e.mu.Unlock()
		return p.ck, false, nil
	}
	if e.pending == nil {
		e.pending = make(map[string]*pendingKernel)
	}
	p := &pendingKernel{done: make(chan struct{})}
	e.pending[key] = p
	compile := e.compileFn
	if compile == nil {
		compile = compileKernel
	}
	e.mu.Unlock()

	k, err := compile(w, batch, inDim, outDim, e.qos)
	if err != nil {
		e.mu.Lock()
		if e.gen == gen && e.pending[key] == p {
			delete(e.pending, key)
		}
		p.err = err
		close(p.done)
		e.mu.Unlock()
		return nil, false, err
	}
	candidate := &compiledKernel{k: k}

	e.mu.Lock()
	if e.gen != gen {
		p.err = errExecutorClosed
		close(p.done)
		e.mu.Unlock()
		e.closeKernel(candidate)
		return nil, false, errExecutorClosed
	}
	if e.pending[key] == p {
		delete(e.pending, key)
	}
	if ck := e.kernels[key]; ck != nil {
		e.stats.CacheHits++
		p.ck = ck
		close(p.done)
		e.mu.Unlock()
		e.closeKernel(candidate)
		return ck, false, nil
	}
	e.kernels[key] = candidate
	e.stats.Compiles++
	e.stats.Kernels = len(e.kernels)
	p.ck = candidate
	close(p.done)
	e.mu.Unlock()
	return candidate, true, nil
}

func compileKernel(w []float32, batch, inDim, outDim int, qos uint32) (*model.Kernel, error) {
	blob, err := mil.BuildWeightBlob(w, outDim, inDim)
	if err != nil {
		return nil, fmt.Errorf("build weight blob: %w", err)
	}
	// Leave performance counters opt-in. Forcing mask 1 can prevent the
	// driver from mapping the same program again after Close on macOS 27.
	k, err := model.Compile(model.CompileOptions{
		MILText:    mil.GenConv(inDim, outDim, batch),
		WeightBlob: blob,
		QoS:        qos,
	})
	if err != nil {
		return nil, fmt.Errorf("compile kernel: %w", err)
	}
	return k, nil
}

func (ck *compiledKernel) evalInto(dst, x []float32, batch, inDim, outDim int) (model.EvalStats, error) {
	ck.ensureScratch(batch*inDim, batch*outDim)
	toChannelFirst(ck.inCF, x, batch, inDim)
	if err := ck.k.WriteInputF32(0, ck.inCF); err != nil {
		return model.EvalStats{}, fmt.Errorf("write input: %w", err)
	}
	st, err := ck.k.EvalWithStats()
	if err != nil {
		return model.EvalStats{}, fmt.Errorf("eval: %w", err)
	}
	if err := ck.k.ReadOutputF32(0, ck.outCF); err != nil {
		return model.EvalStats{}, fmt.Errorf("read output: %w", err)
	}
	fromChannelFirst(dst, ck.outCF, batch, outDim)
	return st, nil
}

func (ck *compiledKernel) ensureScratch(inElems, outElems int) {
	if cap(ck.inCF) < inElems {
		ck.inCF = make([]float32, inElems)
	} else {
		ck.inCF = ck.inCF[:inElems]
	}
	if cap(ck.outCF) < outElems {
		ck.outCF = make([]float32, outElems)
	} else {
		ck.outCF = ck.outCF[:outElems]
	}
}

func toChannelFirst(dst, src []float32, s, d int) {
	for t := 0; t < s; t++ {
		for i := 0; i < d; i++ {
			dst[i*s+t] = src[t*d+i]
		}
	}
}

func fromChannelFirst(dst, src []float32, s, d int) {
	for t := 0; t < s; t++ {
		for i := 0; i < d; i++ {
			dst[t*d+i] = src[i*s+t]
		}
	}
}

func kernelKey(w []float32, batch, inDim, outDim int) string {
	h := sha256.New()
	// Version prefix: "v1:"
	_, _ = h.Write([]byte("v1:"))
	var header [24]byte
	binary.LittleEndian.PutUint64(header[0:8], uint64(batch))
	binary.LittleEndian.PutUint64(header[8:16], uint64(inDim))
	binary.LittleEndian.PutUint64(header[16:24], uint64(outDim))
	_, _ = h.Write(header[:])

	var b [4]byte
	for _, f := range w {
		u := math.Float32bits(f)
		binary.LittleEndian.PutUint32(b[:], u)
		_, _ = h.Write(b[:])
	}
	return hex.EncodeToString(h.Sum(nil))
}

func ctxErr(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

// checkShape checks the byte counts before computing any float32 slice length.
func checkShape(batch, inDim, outDim int) error {
	const limit = math.MaxInt / 4
	if batch <= 0 || inDim <= 0 || outDim <= 0 ||
		batch > limit/inDim || batch > limit/outDim || outDim > limit/inDim {
		return fmt.Errorf("invalid shape: batch=%d inDim=%d outDim=%d", batch, inDim, outDim)
	}
	return nil
}

func (e *Executor) checkInputs(ctx context.Context, x, w []float32, batch, inDim, outDim int) error {
	if e == nil {
		return fmt.Errorf("linear executor is nil")
	}
	if err := ctxErr(ctx); err != nil {
		return err
	}
	if err := checkShape(batch, inDim, outDim); err != nil {
		return err
	}
	return checkLengths(x, w, batch, inDim, outDim, "weight")
}

func checkLengths(x, w []float32, batch, inDim, outDim int, weightName string) error {
	if len(x) != batch*inDim {
		return fmt.Errorf("input length=%d want=%d", len(x), batch*inDim)
	}
	if len(w) != outDim*inDim {
		return fmt.Errorf("%s length=%d want=%d", weightName, len(w), outDim*inDim)
	}
	return nil
}
