//go:build darwin && arm64

package jaccl

import (
	"bytes"
	"context"
	"errors"
	"net"
	"runtime"
	"testing"
	"time"
)

func TestCollectiveWaitsForPeerCompletion(t *testing.T) {
	rootConn, peerConn := net.Pipe()
	defer rootConn.Close()
	defer peerConn.Close()
	configs := []Config{
		{Rank: 0, Size: 2, GroupID: "group", Coordinator: "unused", Port: 1, Topology: Mesh(2)},
		{Rank: 1, Size: 2, GroupID: "group", Coordinator: "unused", Port: 1, Topology: Mesh(2)},
	}
	root := &nativeBackend{
		cfg: configs[0],
		coordinator: &coordinator{incarnation: 1, topology: [][]int{{1}, {0}}, peers: map[int]*controlPeer{
			1: {conn: rootConn, rank: 1, groupID: "group", incarnation: 1},
		}},
		closed: make(chan struct{}),
	}
	peer := &nativeBackend{
		cfg:    configs[1],
		peer:   &controlPeer{conn: peerConn, rank: 0, groupID: "group", incarnation: 1},
		closed: make(chan struct{}),
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	rootResult := make(chan error, 1)
	peerResult := make(chan error, 1)
	go func() {
		rootResult <- root.collective(context.Background(), operation{Name: "barrier"}, func(uint32) error { return nil })
	}()
	go func() {
		peerResult <- peer.collective(context.Background(), operation{Name: "barrier"}, func(uint32) error {
			close(entered)
			<-release
			return nil
		})
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("peer did not enter collective body")
	}
	select {
	case err := <-rootResult:
		t.Fatalf("root returned before peer completion: %v", err)
	default:
	}
	close(release)
	for _, result := range []<-chan error{rootResult, peerResult} {
		select {
		case err := <-result:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(time.Second):
			t.Fatal("collective did not complete")
		}
	}
}

func TestNativeBackendPreWireContextCancelDoesNotPoison(t *testing.T) {
	// H3 on nativeBackend: holding operationMu while op 2's ctx expires returns
	// context.DeadlineExceeded without poisoning Group or closing b.closed.
	b := &nativeBackend{
		cfg:    Config{Rank: 0, Size: 1},
		closed: make(chan struct{}),
	}
	b.bindLinks()
	g := &Group{rank: 0, size: 1, backend: b}

	b.operationMu.Lock()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		errCh <- g.AllGather(ctx, make([]byte, 4), make([]byte, 4))
	}()
	<-ctx.Done()
	b.operationMu.Unlock()

	if err := <-errCh; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("op2 error = %v, want context.DeadlineExceeded", err)
	}
	select {
	case <-b.closed:
		t.Fatal("pre-wire context expiry closed nativeBackend")
	default:
	}
	if err := g.AllGather(context.Background(), make([]byte, 4), make([]byte, 4)); err != nil {
		t.Fatalf("op3 after pre-wire expiry error = %v, want nil", err)
	}
}

func TestNativeBackendConcurrentCloseFirstOp(t *testing.T) {
	// H4: With link.closed and meshPeers eagerly bound, concurrent Close()
	// racing against the first op must be race-free under -race.
	for range 50 {
		closed := make(chan struct{})
		link := &nativeLink{peer: 1, closed: closed}
		b := &nativeBackend{
			cfg:      Config{Rank: 0, Size: 2},
			links:    map[int]*nativeLink{1: link},
			allLinks: map[linkKey]*nativeLink{{Peer: 1}: link},
			closed:   closed,
		}
		b.bindLinks()
		g := &Group{rank: 0, size: 2, backend: b}

		done := make(chan error, 1)
		go func() {
			done <- g.AllGather(context.Background(), make([]byte, 0), make([]byte, 0))
		}()
		if err := g.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if err := <-done; err != nil && !errors.Is(err, ErrClosed) {
			t.Fatalf("concurrent op error = %v, want nil or ErrClosed", err)
		}
	}
}

func TestNativeBackendConcurrentCloseAndAbort(t *testing.T) {
	// Concurrent Group.Close() racing against an op timeout/abort in Group.call
	// must be race-free and panic-free under -race (no nil-deref on coordinator/peer).
	for range 30 {
		rootConn, peerConn := net.Pipe()
		cfg0 := Config{Rank: 0, Size: 2, GroupID: "close-abort", Coordinator: "unused", Port: 1, Topology: Mesh(2)}
		cfg1 := Config{Rank: 1, Size: 2, GroupID: "close-abort", Coordinator: "unused", Port: 1, Topology: Mesh(2)}

		root := &nativeBackend{
			cfg: cfg0,
			coordinator: &coordinator{
				incarnation: 1,
				topology:    [][]int{{1}, {0}},
				peers: map[int]*controlPeer{
					1: {conn: rootConn, rank: 1, groupID: "close-abort", incarnation: 1},
				},
			},
			closed:  make(chan struct{}),
			aborted: make(chan struct{}),
		}
		peer := &nativeBackend{
			cfg:     cfg1,
			peer:    &controlPeer{conn: peerConn, rank: 0, groupID: "close-abort", incarnation: 1},
			closed:  make(chan struct{}),
			aborted: make(chan struct{}),
		}
		g0 := &Group{rank: 0, size: 2, backend: root}
		g1 := &Group{rank: 1, size: 2, backend: peer}
		root.startAbortWatch(g0.poisonFromPeer)
		peer.startAbortWatch(g1.poisonFromPeer)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Millisecond)
		opDone := make(chan error, 1)
		go func() {
			opDone <- g0.Barrier(ctx)
		}()
		closeDone := make(chan error, 1)
		go func() {
			closeDone <- g0.Close()
		}()
		<-opDone
		<-closeDone
		cancel()
		_ = g1.Close()
	}
}

func TestNativeBackendBarrierArrivalSkewSucceeds(t *testing.T) {
	// nativeBackend.collective (Barrier) must not wrap ctx in OpTimeout before
	// agree(), so legitimate arrival skew exceeding OpTimeout succeeds when the
	// caller passes context.Background().
	const opTimeout = 40 * time.Millisecond
	const skew = opTimeout + 40*time.Millisecond

	rootConn, peerConn := net.Pipe()
	cfg0 := Config{Rank: 0, Size: 2, GroupID: "skew", Coordinator: "unused", Port: 1, Topology: Mesh(2), OpTimeout: opTimeout}
	cfg1 := Config{Rank: 1, Size: 2, GroupID: "skew", Coordinator: "unused", Port: 1, Topology: Mesh(2), OpTimeout: opTimeout}

	root := &nativeBackend{
		cfg: cfg0,
		coordinator: &coordinator{
			incarnation: 1,
			topology:    [][]int{{1}, {0}},
			peers: map[int]*controlPeer{
				1: {conn: rootConn, rank: 1, groupID: "skew", incarnation: 1},
			},
		},
		closed:  make(chan struct{}),
		aborted: make(chan struct{}),
	}
	peer := &nativeBackend{
		cfg:     cfg1,
		peer:    &controlPeer{conn: peerConn, rank: 0, groupID: "skew", incarnation: 1},
		closed:  make(chan struct{}),
		aborted: make(chan struct{}),
	}
	g0 := &Group{rank: 0, size: 2, backend: root}
	g1 := &Group{rank: 1, size: 2, backend: peer}
	root.startAbortWatch(g0.poisonFromPeer)
	peer.startAbortWatch(g1.poisonFromPeer)
	defer g0.Close()
	defer g1.Close()

	err0Ch := make(chan error, 1)
	err1Ch := make(chan error, 1)
	go func() { err0Ch <- g0.Barrier(context.Background()) }()
	go func() {
		time.Sleep(skew)
		err1Ch <- g1.Barrier(context.Background())
	}()

	if err := <-err0Ch; err != nil {
		t.Fatalf("nativeBackend barrier arrival skew rank 0 err = %v, want nil", err)
	}
	if err := <-err1Ch; err != nil {
		t.Fatalf("nativeBackend barrier arrival skew rank 1 err = %v, want nil", err)
	}
}

func TestAsyncCopyWorkerCopyAndTeardown(t *testing.T) {
	// Closing a worker that was never started must be safe and idempotent.
	var unused asyncCopyWorker
	unused.close()
	unused.close()

	before := runtime.NumGoroutine()

	var w asyncCopyWorker
	for _, size := range []int{0, 17, 4096, 1 << 20} {
		src := make([]byte, size)
		dst := make([]byte, size)
		for i := range src {
			src[i] = byte(i*31 + 13)
		}
		for round := range 3 {
			for i := range src {
				src[i] ^= byte(round + 1)
			}
			clear(dst)
			w.start(dst, src)
			w.wait()
			if !bytes.Equal(dst, src) {
				t.Fatalf("size=%d round=%d: dst != src", size, round)
			}
		}
	}

	w.close()
	w.close() // idempotent

	// Calling start/wait after close falls back to an inline copy without spawning.
	afterSrc := []byte("fallback-after-close")
	afterDst := make([]byte, len(afterSrc))
	w.start(afterDst, afterSrc)
	w.wait()
	if !bytes.Equal(afterDst, afterSrc) {
		t.Fatalf("post-close copy = %q, want %q", afterDst, afterSrc)
	}

	deadline := time.Now().Add(time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		runtime.Gosched()
		time.Sleep(time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > before {
		t.Fatalf("goroutine leak after asyncCopyWorker.close: got %d, want <= %d", got, before)
	}
}

func TestAsyncCopyWorkerZeroAllocs(t *testing.T) {
	if raceEnabled {
		t.Skip("race detector adds allocations in channel ops")
	}

	var w asyncCopyWorker
	defer w.close()

	const size = 256 << 10
	src := make([]byte, size)
	dst := make([]byte, size)
	for i := range src {
		src[i] = byte(i*17 + 3)
	}

	// Warm up lazy goroutine creation.
	w.start(dst, src)
	w.wait()
	if !bytes.Equal(dst, src) {
		t.Fatal("warmup copy mismatch")
	}

	allocs := testing.AllocsPerRun(200, func() {
		w.start(dst, src)
		w.wait()
	})
	if allocs != 0 {
		t.Fatalf("asyncCopyWorker steady-state allocs/op = %v, want 0", allocs)
	}
}

func TestNativeBackendOperationMuUnlockedOnErrors(t *testing.T) {
	b := &nativeBackend{
		cfg:    Config{Rank: 0, Size: 2},
		links:  map[int]*nativeLink{},
		closed: make(chan struct{}),
	}
	b.bindLinks()
	defer b.close()

	canceled, cancel := context.WithCancel(context.Background())
	cancel()

	buf := make([]byte, 8)
	dst := make([]byte, 16)

	// Pre-wire error paths on allGather, allReduce, and pointToPoint must unlock operationMu.
	if err := b.allGather(canceled, dst, buf); !errors.Is(err, context.Canceled) {
		t.Fatalf("allGather canceled err = %v, want context.Canceled", err)
	}
	if err := b.allReduce(canceled, buf, buf, Float32, Sum); !errors.Is(err, context.Canceled) {
		t.Fatalf("allReduce canceled err = %v, want context.Canceled", err)
	}
	if err := b.pointToPoint(canceled, 1, buf, nil, true); !errors.Is(err, context.Canceled) {
		t.Fatalf("pointToPoint canceled err = %v, want context.Canceled", err)
	}

	// Missing link error paths must also unlock operationMu.
	if err := b.allGather(context.Background(), dst, buf); !errors.Is(err, ErrProtocol) {
		t.Fatalf("allGather missing link err = %v, want ErrProtocol", err)
	}
	if err := b.allReduce(context.Background(), buf, buf, Float32, Sum); !errors.Is(err, ErrProtocol) {
		t.Fatalf("allReduce missing link err = %v, want ErrProtocol", err)
	}
	if err := b.pointToPoint(context.Background(), 1, buf, nil, true); !errors.Is(err, ErrProtocol) {
		t.Fatalf("pointToPoint missing link err = %v, want ErrProtocol", err)
	}

	// Verify operationMu is unlocked (TryLock succeeds).
	if !b.operationMu.TryLock() {
		t.Fatal("operationMu remained locked after error returns")
	}
	b.operationMu.Unlock()
}
