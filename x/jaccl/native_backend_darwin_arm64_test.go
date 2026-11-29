//go:build darwin && arm64

package jaccl

import (
	"context"
	"errors"
	"net"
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
