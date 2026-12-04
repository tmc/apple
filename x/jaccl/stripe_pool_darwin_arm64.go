//go:build darwin && arm64

package jaccl

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// stripeContext is a reusable context.Context embedded in stripePool so
// uncancelled dispatches over a non-cancellable parent (context.Background)
// incur zero heap allocations. On error, cancel closes done once; dispatch
// replaces done only after all workers have completed.
type stripeContext struct {
	parent    context.Context
	done      chan struct{}
	cancelled atomic.Bool
}

func (c *stripeContext) Deadline() (time.Time, bool) {
	return c.parent.Deadline()
}

func (c *stripeContext) Done() <-chan struct{} {
	return c.done
}

func (c *stripeContext) Err() error {
	if err := c.parent.Err(); err != nil {
		return err
	}
	if c.cancelled.Load() {
		return context.Canceled
	}
	return nil
}

func (c *stripeContext) Value(key any) any {
	return c.parent.Value(key)
}

func (c *stripeContext) cancel() {
	if c.cancelled.CompareAndSwap(false, true) {
		close(c.done)
	}
}

// stripeJob holds the per-operation arguments shared by all wires in a single
// stripePool dispatch. Storing arguments in a pre-allocated struct on
// stripePool avoids per-op closure allocations.
type stripeJob struct {
	ctx     context.Context
	backend *nativeBackend
	dst     []byte
	src     []byte
	dtype   DType
	op      ReduceOp
	rank    int
	size    int
	arg     any
}

// stripeFunc executes one stripe [lo, hi) on the given wire. Callers should
// pass a non-capturing function so dispatch stays at 0 allocs/op.
type stripeFunc func(ctx context.Context, job *stripeJob, wire, lo, hi int) error

type stripeWorker struct {
	work    chan struct{} // cap 1; signalled by dispatch
	done    chan struct{} // cap 1; signalled by worker on completion
	exited  chan struct{} // closed by worker on exit
	lo      int
	hi      int
	qos     wireQoSScratch
	scratch meshScratch
}

// stripePool manages persistent worker goroutines for multi-wire striped
// collectives. Wire 0 executes inline on the caller goroutine (reusing
// wire0QoS when set); wires 1..W-1 each own a persistent goroutine with its
// own wireQoSScratch so sticky UserInteractive QoS stays cached across ops.
type stripePool struct {
	mu       sync.Mutex
	wires    int
	closed   bool
	stop     chan struct{}
	wire0QoS *wireQoSScratch
	qosMode  WireQoSMode
	workers  [jacclMeshMaxWires]stripeWorker

	// Per-op dispatch state, guarded by mu.
	opCtx     stripeContext
	extCancel context.CancelFunc
	job       stripeJob
	fn        stripeFunc
	errs      [jacclMeshMaxWires]error
}

// ensureStartedLocked lazily starts worker goroutines for wires 1..wires-1.
// Caller must hold p.mu.
func (p *stripePool) ensureStartedLocked(wires int) {
	if p.wires >= wires {
		return
	}
	if p.stop == nil {
		p.stop = make(chan struct{})
	}
	if p.opCtx.done == nil {
		p.opCtx.done = make(chan struct{})
	}
	start := max(1, p.wires)
	for wire := start; wire < wires; wire++ {
		w := &p.workers[wire]
		w.work = make(chan struct{}, 1)
		w.done = make(chan struct{}, 1)
		w.exited = make(chan struct{})
		go p.workerLoop(wire)
	}
	p.wires = wires
}

func (p *stripePool) workerLoop(wire int) {
	w := &p.workers[wire]
	defer close(w.exited)
	for {
		select {
		case <-w.work:
			p.runWorkerStripe(wire, w)
			w.done <- struct{}{}
		case <-p.stop:
			return
		}
	}
}

func (p *stripePool) runWorkerStripe(wire int, w *stripeWorker) {
	wt := lockWireThreadWithMode(&w.qos, p.qosMode)
	defer wt.unlock(&w.qos)
	if err := p.fn(p.job.ctx, &p.job, wire, w.lo, w.hi); err != nil {
		p.errs[wire] = fmt.Errorf("wire %d: %w", wire, err)
		p.cancelOp()
	}
}

func (p *stripePool) runWire0(lo, hi int) {
	qos := p.wire0QoS
	if qos == nil {
		qos = &p.workers[0].qos
	}
	wt := lockWireThreadWithMode(qos, p.qosMode)
	defer wt.unlock(qos)
	if err := p.fn(p.job.ctx, &p.job, 0, lo, hi); err != nil {
		p.errs[0] = fmt.Errorf("wire 0: %w", err)
		p.cancelOp()
	}
}

func (p *stripePool) cancelOp() {
	if p.extCancel != nil {
		p.extCancel()
		return
	}
	p.opCtx.cancel()
}

// dispatch runs fn concurrently across all non-empty stripes of [0, total)
// over wires wires. Wire 0 runs inline on the caller goroutine; wires 1..W-1
// run on persistent workers. The first failure cancels sibling stripes and all
// errors are joined.
func (p *stripePool) dispatch(ctx context.Context, wires, total, elemSize int, fn stripeFunc, job stripeJob) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if wires < 1 || wires > jacclMeshMaxWires {
		return fmt.Errorf("stripe pool wires %d out of range [1,%d]: %w", wires, jacclMeshMaxWires, ErrProtocol)
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}
	if wires > 1 {
		p.ensureStartedLocked(wires)
	}

	var stripeCtx context.Context
	var cancel context.CancelFunc
	useOpCtx := ctx.Done() == nil
	if useOpCtx {
		if p.opCtx.done == nil {
			p.opCtx.done = make(chan struct{})
		}
		p.opCtx.parent = ctx
		stripeCtx = &p.opCtx
		p.extCancel = nil
	} else {
		stripeCtx, cancel = context.WithCancel(ctx)
		defer cancel()
		p.extCancel = cancel
	}

	p.job = job
	p.job.ctx = stripeCtx
	p.fn = fn

	var active [jacclMeshMaxWires]bool
	for wire := 1; wire < wires; wire++ {
		lo, hi := stripeRange(total, elemSize, wires, wire)
		if lo >= hi {
			continue
		}
		w := &p.workers[wire]
		w.lo = lo
		w.hi = hi
		active[wire] = true
		w.work <- struct{}{}
	}

	lo0, hi0 := stripeRange(total, elemSize, wires, 0)
	if lo0 < hi0 {
		p.runWire0(lo0, hi0)
	}

	for wire := 1; wire < wires; wire++ {
		if active[wire] {
			<-p.workers[wire].done
		}
	}

	var errCount int
	var firstErr error
	for wire := range wires {
		if p.errs[wire] != nil {
			if firstErr == nil {
				firstErr = p.errs[wire]
			}
			errCount++
		}
	}
	var err error
	if errCount == 1 {
		err = firstErr
	} else if errCount > 1 {
		err = errors.Join(p.errs[:wires]...)
	}
	if errCount > 0 {
		clear(p.errs[:wires])
	}
	if useOpCtx {
		if p.opCtx.cancelled.Load() {
			p.opCtx.done = make(chan struct{})
			p.opCtx.cancelled.Store(false)
		}
		p.opCtx.parent = nil
	}
	p.extCancel = nil
	p.fn = nil
	p.job = stripeJob{}
	return err
}

// close stops all persistent worker goroutines and waits for them to exit.
// It is idempotent and safe to call even if no workers were ever started.
func (p *stripePool) close() {
	if p == nil {
		return
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	stop := p.stop
	wires := p.wires
	p.mu.Unlock()

	if stop == nil {
		return
	}
	close(stop)
	for wire := 1; wire < wires; wire++ {
		<-p.workers[wire].exited
	}
}

func runTwoRankStripeAllReduce(ctx context.Context, job *stripeJob, wire, lo, hi int) error {
	b := job.backend
	link := b.meshWires[wire][1-job.rank]
	stripeSrc := job.src[lo:hi]
	consumer := reduceChunkConsumer{
		dst:   job.dst[lo:hi],
		src:   stripeSrc,
		dtype: job.dtype,
		op:    job.op,
		rank:  job.rank,
	}
	if addr, length, ok := b.acquireDirectSend(link, stripeSrc); ok {
		defer b.releaseDirectSend(link, addr, length, stripeSrc)
	}
	return driveWire(ctx, link, consumer, stripeSrc, 0)
}

func runMultiRankStripeAllReduce(ctx context.Context, job *stripeJob, wire, lo, hi int) error {
	b := job.backend
	return meshAllReduceWithScratch(ctx, job.rank, job.size, b.meshWires[wire], job.dst[lo:hi], job.src[lo:hi], job.dtype, job.op, &b.stripes.workers[wire].scratch)
}
