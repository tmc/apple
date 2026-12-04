//go:build darwin && arm64

package jaccl

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func testStripeCopy(ctx context.Context, job *stripeJob, wire, lo, hi int) error {
	copy(job.dst[lo:hi], job.src[lo:hi])
	return nil
}

type stripeDispatchTrace struct {
	hits [jacclMeshMaxWires]atomic.Int32
}

func testStripeTraceCopy(ctx context.Context, job *stripeJob, wire, lo, hi int) error {
	tr := job.arg.(*stripeDispatchTrace)
	tr.hits[wire].Add(1)
	copy(job.dst[lo:hi], job.src[lo:hi])
	return nil
}

func TestStripePoolZeroAllocs(t *testing.T) {
	if raceEnabled {
		t.Skip("race detector adds allocations in purego and channel ops")
	}
	for _, wires := range []int{2, 4} {
		t.Run(fmt.Sprintf("wires=%d", wires), func(t *testing.T) {
			var p stripePool
			defer p.close()
			var wire0QoS wireQoSScratch
			p.wire0QoS = &wire0QoS

			const payload = 512 << 10
			src := make([]byte, payload)
			dst := make([]byte, payload)
			for i := range src {
				src[i] = byte(i*31 + 7)
			}
			ctx := context.Background()

			// Warm up lazy worker creation and sticky QoS promotion.
			for range 4 {
				if err := p.dispatch(ctx, wires, payload, 4, testStripeCopy, stripeJob{dst: dst, src: src}); err != nil {
					t.Fatalf("warmup dispatch: %v", err)
				}
			}
			if !bytes.Equal(dst, src) {
				t.Fatal("warmup copy mismatch")
			}

			allocs := testing.AllocsPerRun(200, func() {
				if err := p.dispatch(ctx, wires, payload, 4, testStripeCopy, stripeJob{dst: dst, src: src}); err != nil {
					t.Fatalf("dispatch: %v", err)
				}
			})
			if allocs != 0 {
				t.Fatalf("stripePool.dispatch(wires=%d) allocs/op = %v, want 0", wires, allocs)
			}
		})
	}
}

func TestStripePoolDispatch(t *testing.T) {
	var p stripePool
	defer p.close()

	for _, wires := range []int{1, 2, 3, 4} {
		for _, payload := range []int{0, 16 << 10, meshStripeMinBytes, 528 << 10, 1<<20 + 24} {
			src := make([]byte, payload)
			for i := range src {
				src[i] = byte((i*17 + wires) & 0xff)
			}
			dst := make([]byte, payload)
			var tr stripeDispatchTrace

			err := p.dispatch(context.Background(), wires, payload, 4, testStripeTraceCopy, stripeJob{
				dst: dst,
				src: src,
				arg: &tr,
			})
			if err != nil {
				t.Fatalf("wires=%d payload=%d: %v", wires, payload, err)
			}
			if !bytes.Equal(dst, src) {
				t.Fatalf("wires=%d payload=%d: output mismatch", wires, payload)
			}
			for w := range wires {
				lo, hi := stripeRange(payload, 4, wires, w)
				want := int32(0)
				if lo < hi {
					want = 1
				}
				if got := tr.hits[w].Load(); got != want {
					t.Fatalf("wires=%d payload=%d wire %d hits = %d, want %d", wires, payload, w, got, want)
				}
			}
		}
	}
}

type stripeErrInject struct {
	failWire int
	sentinel error
	canceled atomic.Int32
}

func testStripeErrFn(ctx context.Context, job *stripeJob, wire, lo, hi int) error {
	inj := job.arg.(*stripeErrInject)
	if wire == inj.failWire {
		return inj.sentinel
	}
	<-ctx.Done()
	inj.canceled.Add(1)
	return ctx.Err()
}

func TestStripePoolErrorPropagation(t *testing.T) {
	sentinel := errors.New("injected wire fault")
	for _, tc := range []struct {
		name     string
		wires    int
		failWire int
		withTO   bool
	}{
		{"bg_2wire_w1", 2, 1, false},
		{"bg_4wire_w2", 4, 2, false},
		{"bg_4wire_w0", 4, 0, false},
		{"timeout_4wire_w3", 4, 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p stripePool
			defer p.close()

			ctx := context.Background()
			var cancel context.CancelFunc
			if tc.withTO {
				ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
				defer cancel()
			}

			inj := &stripeErrInject{failWire: tc.failWire, sentinel: sentinel}
			err := p.dispatch(ctx, tc.wires, 512<<10, 4, testStripeErrFn, stripeJob{arg: inj})
			if !errors.Is(err, sentinel) {
				t.Fatalf("err = %v, want wrapping %v", err, sentinel)
			}
			wantWire := fmt.Sprintf("wire %d", tc.failWire)
			if !strings.Contains(err.Error(), wantWire) {
				t.Fatalf("err %q does not name %q", err.Error(), wantWire)
			}
			if got := inj.canceled.Load(); got != int32(tc.wires-1) {
				t.Fatalf("sibling cancellations = %d, want %d", got, tc.wires-1)
			}

			// Pool must recover cleanly on the next dispatch.
			src := bytes.Repeat([]byte{0x5a}, 512<<10)
			dst := make([]byte, len(src))
			if err := p.dispatch(context.Background(), tc.wires, len(src), 4, testStripeCopy, stripeJob{dst: dst, src: src}); err != nil {
				t.Fatalf("post-error dispatch: %v", err)
			}
			if !bytes.Equal(dst, src) {
				t.Fatal("post-error dispatch data mismatch")
			}
		})
	}
}

type stripeCancelProbe struct {
	entered atomic.Int32
}

func testStripeWaitCancel(ctx context.Context, job *stripeJob, wire, lo, hi int) error {
	probe := job.arg.(*stripeCancelProbe)
	probe.entered.Add(1)
	<-ctx.Done()
	return ctx.Err()
}

func TestStripePoolContextCancel(t *testing.T) {
	var p stripePool
	defer p.close()

	const wires = 4
	ctx, cancel := context.WithCancel(context.Background())
	probe := &stripeCancelProbe{}

	errCh := make(chan error, 1)
	go func() {
		errCh <- p.dispatch(ctx, wires, 512<<10, 4, testStripeWaitCancel, stripeJob{arg: probe})
	}()

	deadline := time.Now().Add(2 * time.Second)
	for probe.entered.Load() < wires && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	if probe.entered.Load() != wires {
		cancel()
		t.Fatalf("entered = %d, want %d", probe.entered.Load(), wires)
	}
	cancel()

	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("dispatch err = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("dispatch did not unblock on context cancel")
	}

	// Subsequent dispatch with fresh context must succeed.
	src := bytes.Repeat([]byte{0xa5}, 512<<10)
	dst := make([]byte, len(src))
	if err := p.dispatch(context.Background(), wires, len(src), 4, testStripeCopy, stripeJob{dst: dst, src: src}); err != nil {
		t.Fatalf("post-cancel dispatch: %v", err)
	}
	if !bytes.Equal(dst, src) {
		t.Fatal("post-cancel copy mismatch")
	}
}

func TestStripePoolConcurrentClose(t *testing.T) {
	// Closing an uninitialized pool must be safe and idempotent.
	var empty stripePool
	empty.close()
	empty.close()
	if err := empty.dispatch(context.Background(), 2, 256<<10, 4, testStripeCopy, stripeJob{}); !errors.Is(err, ErrClosed) {
		t.Fatalf("dispatch on closed empty pool = %v, want ErrClosed", err)
	}

	// Stress test concurrent dispatch + close under -race.
	for range 30 {
		var p stripePool
		src := make([]byte, 256<<10)
		dst := make([]byte, 256<<10)

		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			for range 10 {
				err := p.dispatch(context.Background(), 4, len(src), 4, testStripeCopy, stripeJob{dst: dst, src: src})
				if err != nil && !errors.Is(err, ErrClosed) {
					t.Errorf("unexpected dispatch err: %v", err)
					return
				}
			}
		}()
		go func() {
			defer wg.Done()
			runtime.Gosched()
			p.close()
			p.close()
		}()
		wg.Wait()

		if err := p.dispatch(context.Background(), 4, len(src), 4, testStripeCopy, stripeJob{dst: dst, src: src}); !errors.Is(err, ErrClosed) {
			t.Fatalf("post-close dispatch = %v, want ErrClosed", err)
		}
	}
}

func TestStripePoolStickyQoS(t *testing.T) {
	if !loadQoSSyms() || qosSyms.mode != wireQoSSticky {
		t.Skip("requires darwin/arm64 sticky QoS mode")
	}

	var p stripePool
	defer p.close()
	var wire0QoS wireQoSScratch
	p.wire0QoS = &wire0QoS

	const wires = 2
	src := make([]byte, 256<<10)
	dst := make([]byte, 256<<10)
	ctx := context.Background()

	// Warm up worker goroutine and promote once.
	if err := p.dispatch(ctx, wires, len(src), 4, testStripeCopy, stripeJob{dst: dst, src: src}); err != nil {
		t.Fatalf("warmup: %v", err)
	}
	before := wireQoSPromotionCount()

	const iters = 50
	for range iters {
		if err := p.dispatch(ctx, wires, len(src), 4, testStripeCopy, stripeJob{dst: dst, src: src}); err != nil {
			t.Fatalf("dispatch: %v", err)
		}
	}
	delta := wireQoSPromotionCount() - before
	// Without persistent per-worker wireQoSScratch, every op resets
	// stickyThread and can trigger promotions on every op. With persistent
	// scratch, promotions stay bounded well below iters.
	if delta >= iters {
		t.Fatalf("sticky QoS promotions over %d dispatches = %d, want << %d", iters, delta, iters)
	}
}
