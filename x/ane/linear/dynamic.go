package linear

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/tmc/apple/x/ane/dynamicmatmul"
)

// DynamicExecutor caches compile-once ANE kernels keyed by shape and accepts
// runtime-provided weights on each call.
//
// It preserves the row-major linear API used by Executor:
//   - x is [batch, inDim]
//   - w is [outDim, inDim]
//   - y is [batch, outDim]
type DynamicExecutor struct {
	qos uint32

	mu      sync.Mutex
	gen     uint64
	kernels map[string]*dynamicCompiledKernel
	pending map[string]*pendingDynamicKernel
	stats   Stats

	// Test hooks for deterministic concurrency tests.
	compileFn func(batch, inDim, outDim int, opts dynamicmatmul.Options) (*dynamicmatmul.Executor, error)
	closeFn   func(*dynamicmatmul.Executor)
}

type pendingDynamicKernel struct {
	done chan struct{}
	ck   *dynamicCompiledKernel
	err  error
}

type dynamicCompiledKernel struct {
	mu     sync.Mutex
	closed bool
	k      *dynamicmatmul.Executor

	weightsIO []float32
}

// NewDynamic creates a dynamic linear executor.
func NewDynamic(opts Options) *DynamicExecutor {
	qos := opts.QoS
	if qos == 0 {
		qos = defaultQoS
	}
	return &DynamicExecutor{
		qos:     qos,
		kernels: make(map[string]*dynamicCompiledKernel),
		pending: make(map[string]*pendingDynamicKernel),
	}
}

// Stats returns a snapshot of executor counters.
func (e *DynamicExecutor) Stats() Stats {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.stats
}

// Close releases all cached kernels and fences any in-flight compilations
// started before Close so they cannot repopulate the cache.
func (e *DynamicExecutor) Close() {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.gen++
	ks := make([]*dynamicCompiledKernel, 0, len(e.kernels))
	for _, k := range e.kernels {
		ks = append(ks, k)
	}
	e.kernels = make(map[string]*dynamicCompiledKernel)
	e.pending = make(map[string]*pendingDynamicKernel)
	e.stats.Kernels = 0
	e.mu.Unlock()

	for _, ck := range ks {
		e.closeKernel(ck)
	}
}

func (e *DynamicExecutor) closeKernel(ck *dynamicCompiledKernel) {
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
func (e *DynamicExecutor) Linear(ctx context.Context, x, w []float32, batch, inDim, outDim int) ([]float32, error) {
	out, _, err := e.LinearWithStats(ctx, x, w, batch, inDim, outDim)
	return out, err
}

// LinearWithStats computes x*w^T and returns per-call execution stats.
func (e *DynamicExecutor) LinearWithStats(ctx context.Context, x, w []float32, batch, inDim, outDim int) ([]float32, CallStats, error) {
	if err := e.checkInputs(ctx, x, w, batch, inDim, outDim, "weight"); err != nil {
		return nil, CallStats{}, err
	}
	out := make([]float32, batch*outDim)
	st, err := e.linearIOIntoWithStats(ctx, out, x, w, batch, inDim, outDim, true)
	if err != nil {
		return nil, st, err
	}
	return out, st, nil
}

// LinearIntoWithStats computes x*w^T into dst and returns per-call execution stats.
func (e *DynamicExecutor) LinearIntoWithStats(ctx context.Context, dst, x, w []float32, batch, inDim, outDim int) (CallStats, error) {
	if err := e.checkInputs(ctx, x, w, batch, inDim, outDim, "weight"); err != nil {
		return CallStats{}, err
	}
	if len(dst) != batch*outDim {
		return CallStats{}, fmt.Errorf("output length=%d want=%d", len(dst), batch*outDim)
	}

	return e.linearIOIntoWithStats(ctx, dst, x, w, batch, inDim, outDim, true)
}

// LinearIOIntoWithStats computes x*w where w is already laid out as [inDim,outDim].
//
// This is a fast path for callers that maintain the dynamic kernel's native
// weight layout and want to avoid transposing [outDim,inDim] on every call.
func (e *DynamicExecutor) LinearIOIntoWithStats(ctx context.Context, dst, x, wIO []float32, batch, inDim, outDim int) (CallStats, error) {
	if err := e.checkInputs(ctx, x, wIO, batch, inDim, outDim, "io weight"); err != nil {
		return CallStats{}, err
	}
	if len(dst) != batch*outDim {
		return CallStats{}, fmt.Errorf("output length=%d want=%d", len(dst), batch*outDim)
	}
	return e.linearIOIntoWithStats(ctx, dst, x, wIO, batch, inDim, outDim, false)
}

// LinearOneHotIOIntoWithStats computes y = x*w for one-hot activations encoded
// by xs and a previously primed IO-layout weight matrix.
func (e *DynamicExecutor) LinearOneHotIOIntoWithStats(ctx context.Context, dst []float32, xs []int, batch, inDim, outDim int) (CallStats, error) {
	var st CallStats
	if e == nil {
		return st, fmt.Errorf("linear dynamic executor is nil")
	}
	if err := ctxErr(ctx); err != nil {
		return st, err
	}
	if err := checkDynamicShape(batch, inDim, outDim); err != nil {
		return st, err
	}
	if len(xs) > batch {
		return st, fmt.Errorf("one-hot batch len=%d want <= %d", len(xs), batch)
	}
	if len(dst) != batch*outDim && len(dst) != len(xs)*outDim {
		return st, fmt.Errorf("output length=%d want=%d or %d", len(dst), batch*outDim, len(xs)*outDim)
	}

	ck, compiled, err := e.kernelFor(ctx, batch, inDim, outDim)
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
	hwNS, err := ck.k.EvalOneHotIOIntoHW(dst, xs)
	ck.mu.Unlock()
	if err != nil {
		return st, fmt.Errorf("linear dynamic one-hot eval: %w", err)
	}
	st.HWExecutionNS = hwNS
	return st, nil
}

// PrimeWeightsIO stores an IO-layout weight matrix in the cached dynamic kernel.
func (e *DynamicExecutor) PrimeWeightsIO(batch, inDim, outDim int, wIO []float32) error {
	if e == nil {
		return fmt.Errorf("linear dynamic executor is nil")
	}
	if err := checkDynamicShape(batch, inDim, outDim); err != nil {
		return err
	}
	if len(wIO) != inDim*outDim {
		return fmt.Errorf("io weight length=%d want=%d", len(wIO), inDim*outDim)
	}
	ck, _, err := e.kernelFor(context.Background(), batch, inDim, outDim)
	if err != nil {
		return err
	}
	ck.mu.Lock()
	if ck.closed {
		ck.mu.Unlock()
		return errExecutorClosed
	}
	err = ck.k.PrimeWeightsIO(wIO)
	ck.mu.Unlock()
	if err != nil {
		return fmt.Errorf("prime io weights: %w", err)
	}
	return nil
}

// UpdateWeightsIORows patches a subset of IO-layout weight rows in the cached kernel.
func (e *DynamicExecutor) UpdateWeightsIORows(batch, inDim, outDim int, wIO []float32, rows []int) error {
	if e == nil {
		return fmt.Errorf("linear dynamic executor is nil")
	}
	if err := checkDynamicShape(batch, inDim, outDim); err != nil {
		return err
	}
	if len(wIO) != inDim*outDim {
		return fmt.Errorf("io weight length=%d want=%d", len(wIO), inDim*outDim)
	}
	ck, _, err := e.kernelFor(context.Background(), batch, inDim, outDim)
	if err != nil {
		return err
	}
	ck.mu.Lock()
	if ck.closed {
		ck.mu.Unlock()
		return errExecutorClosed
	}
	err = ck.k.UpdateWeightsIORows(wIO, rows)
	ck.mu.Unlock()
	if err != nil {
		return fmt.Errorf("update io weight rows: %w", err)
	}
	return nil
}

func (e *DynamicExecutor) linearIOIntoWithStats(ctx context.Context, dst, x, w []float32, batch, inDim, outDim int, transpose bool) (CallStats, error) {
	var st CallStats
	ck, compiled, err := e.kernelFor(ctx, batch, inDim, outDim)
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
	weights := w
	if transpose {
		ck.ensureWeightScratch(inDim * outDim)
		transposeWeightsRowMajorOIToIO(ck.weightsIO, w, inDim, outDim)
		weights = ck.weightsIO
	}
	est, err := ck.k.EvalInto(dst, x, weights)
	ck.mu.Unlock()
	if err != nil {
		return st, fmt.Errorf("linear dynamic eval: %w", err)
	}
	st.HWExecutionNS = est.HWExecutionNS
	return st, nil
}

// Prepare compiles and caches a dynamic kernel for the provided shape.
func (e *DynamicExecutor) Prepare(batch, inDim, outDim int) error {
	if e == nil {
		return fmt.Errorf("linear dynamic executor is nil")
	}
	if err := checkDynamicShape(batch, inDim, outDim); err != nil {
		return err
	}
	_, _, err := e.kernelFor(context.Background(), batch, inDim, outDim)
	if err != nil {
		return fmt.Errorf("prepare dynamic kernel: %w", err)
	}
	return nil
}

func (e *DynamicExecutor) kernelFor(ctx context.Context, batch, inDim, outDim int) (*dynamicCompiledKernel, bool, error) {
	key := dynamicKernelKey(batch, inDim, outDim)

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
		e.pending = make(map[string]*pendingDynamicKernel)
	}
	p := &pendingDynamicKernel{done: make(chan struct{})}
	e.pending[key] = p
	compile := e.compileFn
	if compile == nil {
		compile = dynamicmatmul.New
	}
	e.mu.Unlock()

	k, err := compile(batch, inDim, outDim, dynamicmatmul.Options{QoS: e.qos})
	if err != nil {
		err = fmt.Errorf("compile dynamic kernel: %w", err)
		e.mu.Lock()
		if e.gen == gen && e.pending[key] == p {
			delete(e.pending, key)
		}
		p.err = err
		close(p.done)
		e.mu.Unlock()
		return nil, false, err
	}
	candidate := &dynamicCompiledKernel{k: k}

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

func (ck *dynamicCompiledKernel) ensureWeightScratch(n int) {
	if cap(ck.weightsIO) < n {
		ck.weightsIO = make([]float32, n)
	} else {
		ck.weightsIO = ck.weightsIO[:n]
	}
}

func transposeWeightsRowMajorOIToIO(dst, src []float32, inDim, outDim int) {
	for out := 0; out < outDim; out++ {
		row := src[out*inDim : (out+1)*inDim]
		for in := 0; in < inDim; in++ {
			dst[in*outDim+out] = row[in]
		}
	}
}

func dynamicKernelKey(batch, inDim, outDim int) string {
	var b strings.Builder
	b.Grow(32)
	b.WriteString(strconv.Itoa(batch))
	b.WriteByte(':')
	b.WriteString(strconv.Itoa(inDim))
	b.WriteByte(':')
	b.WriteString(strconv.Itoa(outDim))
	return b.String()
}

func checkDynamicShape(batch, inDim, outDim int) error {
	if err := checkShape(batch, inDim, outDim); err != nil {
		return err
	}
	// Dynamic kernels pack the activations and weights into a single input.
	if batch+outDim > (math.MaxInt/4)/inDim {
		return fmt.Errorf("invalid shape: batch=%d inDim=%d outDim=%d", batch, inDim, outDim)
	}
	return nil
}

func (e *DynamicExecutor) checkInputs(ctx context.Context, x, w []float32, batch, inDim, outDim int, weightName string) error {
	if e == nil {
		return fmt.Errorf("linear dynamic executor is nil")
	}
	if err := ctxErr(ctx); err != nil {
		return err
	}
	if err := checkDynamicShape(batch, inDim, outDim); err != nil {
		return err
	}
	return checkLengths(x, w, batch, inDim, outDim, weightName)
}
