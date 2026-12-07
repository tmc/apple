package jaccl

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type testBackend struct {
	closed chan struct{}
	once   sync.Once
}

func newTestBackend() *testBackend {
	return &testBackend{closed: make(chan struct{})}
}

func (b *testBackend) beginClose()  { b.once.Do(func() { close(b.closed) }) }
func (b *testBackend) close() error { return nil }
func (b *testBackend) send(context.Context, int, []byte) error {
	<-b.closed
	return ErrClosed
}
func (b *testBackend) recv(context.Context, int, []byte) error { return nil }
func (b *testBackend) barrier(context.Context) error           { return nil }
func (b *testBackend) allGather(context.Context, []byte, []byte) error {
	return nil
}
func (b *testBackend) allReduce(context.Context, []byte, []byte, DType, ReduceOp) error {
	return nil
}

func TestCloseInterruptsOperation(t *testing.T) {
	backend := newTestBackend()
	g := &Group{rank: 0, size: 2, backend: backend}
	returned := make(chan error, 1)
	go func() { returned <- g.Send(context.Background(), 1, []byte("x")) }()

	select {
	case <-time.After(time.Second):
		t.Fatal("send did not reach backend")
	case <-time.After(time.Millisecond):
	}

	closed := make(chan error, 1)
	go func() { closed <- g.Close() }()
	select {
	case err := <-returned:
		if !errors.Is(err, ErrClosed) {
			t.Fatalf("send error = %v, want ErrClosed", err)
		}
	case <-time.After(time.Second):
		t.Fatal("send did not return after Close")
	}
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("Close did not return")
	}
}

func TestGroupArgumentValidation(t *testing.T) {
	g := &Group{rank: 0, size: 2, backend: newTestBackend()}
	if err := g.Send(context.Background(), 0, nil); !errors.Is(err, ErrProtocol) {
		t.Fatalf("self send error = %v, want ErrProtocol", err)
	}
	if err := g.Recv(context.Background(), 2, nil); !errors.Is(err, ErrProtocol) {
		t.Fatalf("bad receive error = %v, want ErrProtocol", err)
	}
	if err := g.AllGather(context.Background(), make([]byte, 3), make([]byte, 2)); !errors.Is(err, ErrProtocol) {
		t.Fatalf("all gather error = %v, want ErrProtocol", err)
	}
	if err := g.AllReduce(context.Background(), make([]byte, 2), make([]byte, 2), Int32, Sum); !errors.Is(err, ErrProtocol) {
		t.Fatalf("all reduce error = %v, want ErrProtocol", err)
	}
	data := make([]byte, 8)
	if err := g.AllReduce(context.Background(), data[1:5], data[:4], Uint8, Sum); !errors.Is(err, ErrProtocol) {
		t.Fatalf("partially overlapping all reduce error = %v, want ErrProtocol", err)
	}
	if err := g.AllReduce(context.Background(), data[:4], data[:4], Uint8, Sum); err != nil {
		t.Fatalf("in-place all reduce error = %v", err)
	}
	var nilGroup *Group
	if err := nilGroup.Send(context.Background(), 0, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil group send error = %v, want ErrClosed", err)
	}
}

func TestGroupPoisonsAfterBackendFailure(t *testing.T) {
	backend := newTestBackend()
	g := &Group{rank: 0, size: 2, backend: backend}
	backend.beginClose()
	if err := g.Send(context.Background(), 1, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("send error = %v, want ErrClosed", err)
	}

	failed := &failingBackend{}
	g = &Group{rank: 0, size: 2, backend: failed}
	if err := g.Send(context.Background(), 1, nil); !errors.Is(err, ErrProtocol) {
		t.Fatalf("first send error = %v, want ErrProtocol", err)
	}
	if err := g.Send(context.Background(), 1, nil); !errors.Is(err, ErrPoisoned) {
		t.Fatalf("second send error = %v, want ErrPoisoned", err)
	}
}

type failingBackend struct{}

func (failingBackend) beginClose()                                     {}
func (failingBackend) close() error                                    { return nil }
func (failingBackend) send(context.Context, int, []byte) error         { return ErrProtocol }
func (failingBackend) recv(context.Context, int, []byte) error         { return nil }
func (failingBackend) barrier(context.Context) error                   { return nil }
func (failingBackend) allGather(context.Context, []byte, []byte) error { return nil }
func (failingBackend) allReduce(context.Context, []byte, []byte, DType, ReduceOp) error {
	return nil
}

type preWireLockBackend struct {
	mu          sync.Mutex
	entered     chan struct{}
	enteredOnce sync.Once
	release     chan struct{}
	beginClosed bool
}

func (b *preWireLockBackend) beginClose()  { b.beginClosed = true }
func (b *preWireLockBackend) close() error { return nil }
func (b *preWireLockBackend) send(ctx context.Context, _ int, _ []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return preWireError{err}
	}
	b.enteredOnce.Do(func() {
		close(b.entered)
		<-b.release
	})
	return nil
}
func (b *preWireLockBackend) recv(context.Context, int, []byte) error         { return nil }
func (b *preWireLockBackend) barrier(context.Context) error                   { return nil }
func (b *preWireLockBackend) allGather(context.Context, []byte, []byte) error { return nil }
func (b *preWireLockBackend) allReduce(context.Context, []byte, []byte, DType, ReduceOp) error {
	return nil
}

func TestGroupPreWireContextCancelDoesNotPoison(t *testing.T) {
	// H3: If op 2's ctx expires while waiting for operationMu before touching
	// the wire, Group must NOT poison itself or call beginClose(), and op 3
	// must succeed.
	backend := &preWireLockBackend{
		entered: make(chan struct{}),
		release: make(chan struct{}),
	}
	g := &Group{rank: 0, size: 2, backend: backend}

	op1Err := make(chan error, 1)
	go func() {
		op1Err <- g.Send(context.Background(), 1, []byte("op1"))
	}()
	<-backend.entered

	ctx2, cancel2 := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel2()
	op2Err := make(chan error, 1)
	go func() {
		op2Err <- g.Send(ctx2, 1, []byte("op2"))
	}()
	<-ctx2.Done()
	close(backend.release)

	if err := <-op1Err; err != nil {
		t.Fatalf("op1 error = %v, want nil", err)
	}
	if err := <-op2Err; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("op2 error = %v, want context.DeadlineExceeded", err)
	}
	if backend.beginClosed {
		t.Fatal("pre-wire context expiry called backend.beginClose()")
	}
	if err := g.Send(context.Background(), 1, []byte("op3")); err != nil {
		t.Fatalf("op3 after pre-wire expiry error = %v, want nil", err)
	}
}

type zeroAllocBackend struct{}

func (zeroAllocBackend) beginClose()                                                      {}
func (zeroAllocBackend) close() error                                                     { return nil }
func (zeroAllocBackend) send(context.Context, int, []byte) error                          { return nil }
func (zeroAllocBackend) recv(context.Context, int, []byte) error                          { return nil }
func (zeroAllocBackend) barrier(context.Context) error                                    { return nil }
func (zeroAllocBackend) allGather(context.Context, []byte, []byte) error                  { return nil }
func (zeroAllocBackend) allReduce(context.Context, []byte, []byte, DType, ReduceOp) error { return nil }

func TestGroupZeroAllocs(t *testing.T) {
	g := &Group{rank: 0, size: 2, backend: zeroAllocBackend{}}
	ctx := context.Background()
	src := make([]byte, 4096)
	dst := make([]byte, 4096)
	gatherDst := make([]byte, 8192)

	cases := []struct {
		name string
		fn   func()
	}{
		{"Send", func() {
			if err := g.Send(ctx, 1, src); err != nil {
				t.Fatal(err)
			}
		}},
		{"Recv", func() {
			if err := g.Recv(ctx, 1, dst); err != nil {
				t.Fatal(err)
			}
		}},
		{"Barrier", func() {
			if err := g.Barrier(ctx); err != nil {
				t.Fatal(err)
			}
		}},
		{"AllGather", func() {
			if err := g.AllGather(ctx, gatherDst, src); err != nil {
				t.Fatal(err)
			}
		}},
		{"AllReduce", func() {
			if err := g.AllReduce(ctx, dst, src, Float32, Sum); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if allocs := testing.AllocsPerRun(1000, tc.fn); allocs != 0 {
				t.Fatalf("%s allocated %.2f times/op, want 0", tc.name, allocs)
			}
		})
	}

	// nil context normalizes to context.Background().
	if err := g.Send(nil, 1, src); err != nil {
		t.Fatalf("Send(nil ctx) = %v, want nil", err)
	}
	if err := g.AllReduce(nil, dst, src, Float32, Sum); err != nil {
		t.Fatalf("AllReduce(nil ctx) = %v, want nil", err)
	}

	// Canceled context fails before entering backend.
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := g.AllReduce(canceled, dst, src, Float32, Sum); !errors.Is(err, context.Canceled) {
		t.Fatalf("AllReduce(canceled) = %v, want context.Canceled", err)
	}
}

type raceCheckBackend struct {
	closed     chan struct{}
	closeOnce  sync.Once
	active     atomic.Int64
	closeCalls atomic.Int64
	closeSaw   atomic.Int64
	closeErr   error
	state      int // written in close(), read in ops to let -race catch improper overlap
}

func newRaceCheckBackend(closeErr error) *raceCheckBackend {
	return &raceCheckBackend{
		closed:   make(chan struct{}),
		closeErr: closeErr,
	}
}

func (b *raceCheckBackend) beginClose() { b.closeOnce.Do(func() { close(b.closed) }) }

func (b *raceCheckBackend) close() error {
	b.closeCalls.Add(1)
	b.closeSaw.Store(b.active.Load())
	b.state = 1
	return b.closeErr
}

func (b *raceCheckBackend) op() error {
	b.active.Add(1)
	_ = b.state
	select {
	case <-b.closed:
		b.active.Add(-1)
		return ErrClosed
	default:
	}
	b.active.Add(-1)
	return nil
}

func (b *raceCheckBackend) send(context.Context, int, []byte) error         { return b.op() }
func (b *raceCheckBackend) recv(context.Context, int, []byte) error         { return b.op() }
func (b *raceCheckBackend) barrier(context.Context) error                   { return b.op() }
func (b *raceCheckBackend) allGather(context.Context, []byte, []byte) error { return b.op() }
func (b *raceCheckBackend) allReduce(context.Context, []byte, []byte, DType, ReduceOp) error {
	return b.op()
}
func (b *raceCheckBackend) registerBuffer([]byte) error   { return b.op() }
func (b *raceCheckBackend) unregisterBuffer([]byte) error { return b.op() }

func TestGroupConcurrentOpsRaceWithClose(t *testing.T) {
	wantCloseErr := errors.New("close sentinel")
	for iter := 0; iter < 50; iter++ {
		backend := newRaceCheckBackend(wantCloseErr)
		g := &Group{rank: 0, size: 2, backend: backend}
		ctx := context.Background()
		src := make([]byte, 16)
		dst := make([]byte, 16)
		gatherDst := make([]byte, 32)
		regBuf := make([]byte, 64)

		start := make(chan struct{})
		var wg sync.WaitGroup
		const workers = 8
		wg.Add(workers)
		for w := 0; w < workers; w++ {
			w := w
			go func() {
				defer wg.Done()
				<-start
				for {
					var err error
					switch w % 7 {
					case 0:
						err = g.AllReduce(ctx, dst, src, Float32, Sum)
					case 1:
						err = g.AllGather(ctx, gatherDst, src)
					case 2:
						err = g.Send(ctx, 1, src)
					case 3:
						err = g.Recv(ctx, 1, dst)
					case 4:
						err = g.Barrier(ctx)
					case 5:
						err = g.RegisterBuffer(regBuf)
					case 6:
						if err := g.UnregisterBuffer(regBuf); err != nil && !errors.Is(err, ErrClosed) {
							t.Errorf("UnregisterBuffer unexpected err = %v", err)
						}
						if g.state.Load()&groupStateClosing != 0 {
							return
						}
						continue
					}
					if err != nil {
						if !errors.Is(err, ErrClosed) {
							t.Errorf("worker %d unexpected err = %v, want ErrClosed", w, err)
						}
						return
					}
				}
			}()
		}

		var closeWG sync.WaitGroup
		closeErrs := make([]error, 3)
		closeWG.Add(len(closeErrs))
		for i := range closeErrs {
			i := i
			go func() {
				defer closeWG.Done()
				<-start
				if i == 0 {
					time.Sleep(100 * time.Microsecond)
				}
				closeErrs[i] = g.Close()
			}()
		}

		close(start)
		wg.Wait()
		closeWG.Wait()

		if got := backend.closeCalls.Load(); got != 1 {
			t.Fatalf("iter %d: backend.close() called %d times, want 1", iter, got)
		}
		if got := backend.closeSaw.Load(); got != 0 {
			t.Fatalf("iter %d: backend.close() saw %d active ops, want 0", iter, got)
		}
		for i, err := range closeErrs {
			if !errors.Is(err, wantCloseErr) {
				t.Fatalf("iter %d: Close[%d] = %v, want %v", iter, i, err, wantCloseErr)
			}
		}
		if err := g.AllReduce(ctx, dst, src, Float32, Sum); !errors.Is(err, ErrClosed) {
			t.Fatalf("iter %d: post-Close AllReduce = %v, want ErrClosed", iter, err)
		}
		if err := g.RegisterBuffer(regBuf); !errors.Is(err, ErrClosed) {
			t.Fatalf("iter %d: post-Close RegisterBuffer = %v, want ErrClosed", iter, err)
		}
		if err := g.UnregisterBuffer(regBuf); err != nil {
			t.Fatalf("iter %d: post-Close UnregisterBuffer = %v, want nil", iter, err)
		}
	}
}

func TestGroupConcurrentOpsRaceWithPoisonFromPeer(t *testing.T) {
	for iter := 0; iter < 50; iter++ {
		backend := newRaceCheckBackend(nil)
		g := &Group{rank: 0, size: 2, backend: backend}
		ctx := context.Background()
		src := make([]byte, 16)
		dst := make([]byte, 16)
		gatherDst := make([]byte, 32)
		regBuf := make([]byte, 64)

		start := make(chan struct{})
		var wg sync.WaitGroup
		const workers = 6
		wg.Add(workers)
		for w := 0; w < workers; w++ {
			w := w
			go func() {
				defer wg.Done()
				<-start
				for {
					var err error
					switch w % 5 {
					case 0:
						err = g.AllReduce(ctx, dst, src, Float32, Sum)
					case 1:
						err = g.Send(ctx, 1, src)
					case 2:
						err = g.Recv(ctx, 1, dst)
					case 3:
						err = g.AllGather(ctx, gatherDst, src)
					case 4:
						err = g.Barrier(ctx)
					}
					if err != nil {
						if !errors.Is(err, ErrPoisoned) || !errors.Is(err, ErrPeerAborted) {
							t.Errorf("worker %d err = %v, want ErrPoisoned wrapping ErrPeerAborted", w, err)
						}
						return
					}
				}
			}()
		}

		go func() {
			<-start
			time.Sleep(50 * time.Microsecond)
			if iter%2 == 0 {
				g.poisonFromPeer(nil)
			} else {
				g.poisonFromPeer(ErrPeerAborted)
			}
			// Second call must be a no-op.
			g.poisonFromPeer(errors.New("ignored second poison"))
		}()

		close(start)
		wg.Wait()

		if err := g.AllReduce(ctx, dst, src, Float32, Sum); !errors.Is(err, ErrPoisoned) || !errors.Is(err, ErrPeerAborted) {
			t.Fatalf("iter %d: post-poison AllReduce = %v, want ErrPoisoned+ErrPeerAborted", iter, err)
		}
		if err := g.RegisterBuffer(regBuf); !errors.Is(err, ErrPeerAborted) {
			t.Fatalf("iter %d: post-poison RegisterBuffer = %v, want ErrPeerAborted", iter, err)
		}
		if err := g.UnregisterBuffer(regBuf); err != nil {
			t.Fatalf("iter %d: post-poison UnregisterBuffer = %v, want nil", iter, err)
		}
		if err := g.Close(); err != nil {
			t.Fatalf("iter %d: Close after poison = %v, want nil", iter, err)
		}
		if err := g.AllReduce(ctx, dst, src, Float32, Sum); !errors.Is(err, ErrClosed) {
			t.Fatalf("iter %d: post-Close AllReduce = %v, want ErrClosed", iter, err)
		}
	}
}

type abortingBackend struct {
	err             error
	abortCalls      atomic.Int64
	beginCalls      atomic.Int64
	abortEntered    chan struct{}
	abortRelease    chan struct{}
	closeAfterAbort atomic.Bool
}

func (b *abortingBackend) beginClose()                                     { b.beginCalls.Add(1) }
func (b *abortingBackend) close() error                                    { b.closeAfterAbort.Store(b.abortCalls.Load() > 0); return nil }
func (b *abortingBackend) send(context.Context, int, []byte) error         { return b.err }
func (b *abortingBackend) recv(context.Context, int, []byte) error         { return b.err }
func (b *abortingBackend) barrier(context.Context) error                   { return b.err }
func (b *abortingBackend) allGather(context.Context, []byte, []byte) error { return b.err }
func (b *abortingBackend) allReduce(context.Context, []byte, []byte, DType, ReduceOp) error {
	return b.err
}
func (b *abortingBackend) abortPeers(error) {
	b.abortCalls.Add(1)
	if b.abortEntered != nil {
		close(b.abortEntered)
		<-b.abortRelease
	}
}

func TestGroupBackendErrorAbortsPeersBeforeClose(t *testing.T) {
	b := &abortingBackend{
		err:          ErrProtocol,
		abortEntered: make(chan struct{}),
		abortRelease: make(chan struct{}),
	}
	g := &Group{rank: 0, size: 2, backend: b}

	opDone := make(chan error, 1)
	go func() { opDone <- g.Send(context.Background(), 1, []byte("x")) }()
	<-b.abortEntered

	// Close must wait for abortPeers + beginClose to finish before backend.close().
	closeDone := make(chan error, 1)
	go func() { closeDone <- g.Close() }()
	select {
	case err := <-closeDone:
		t.Fatalf("Close returned %v while abortPeers was still running", err)
	case <-time.After(10 * time.Millisecond):
	}

	close(b.abortRelease)
	if err := <-opDone; !errors.Is(err, ErrProtocol) {
		t.Fatalf("Send err = %v, want ErrProtocol", err)
	}
	if err := <-closeDone; err != nil {
		t.Fatalf("Close err = %v, want nil", err)
	}
	if !b.closeAfterAbort.Load() || b.abortCalls.Load() != 1 || b.beginCalls.Load() < 1 {
		t.Fatalf("unexpected backend calls: abort=%d begin=%d closeAfterAbort=%v",
			b.abortCalls.Load(), b.beginCalls.Load(), b.closeAfterAbort.Load())
	}

	// ErrPeerAborted must NOT re-trigger abortPeers.
	b2 := &abortingBackend{err: ErrPeerAborted}
	g2 := &Group{rank: 0, size: 2, backend: b2}
	if err := g2.Recv(context.Background(), 1, nil); !errors.Is(err, ErrPeerAborted) {
		t.Fatalf("Recv err = %v, want ErrPeerAborted", err)
	}
	if b2.abortCalls.Load() != 0 {
		t.Fatalf("ErrPeerAborted triggered %d abortPeers calls, want 0", b2.abortCalls.Load())
	}
	if b2.beginCalls.Load() != 1 {
		t.Fatalf("ErrPeerAborted triggered %d beginClose calls, want 1", b2.beginCalls.Load())
	}
}

func TestGroupNilBackendReturnsUnsupported(t *testing.T) {
	g := &Group{rank: 0, size: 2}
	if err := g.Barrier(context.Background()); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Barrier(nil backend) = %v, want ErrUnsupported", err)
	}
	if err := g.Close(); err != nil {
		t.Fatalf("Close(nil backend) = %v, want nil", err)
	}
}
