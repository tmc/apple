//go:build darwin && arm64

package jaccl

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

func TestRingWireRange(t *testing.T) {
	tests := []struct {
		length int
		wires  int
		want   [][2]int
	}{
		{length: 0, wires: 2, want: [][2]int{{0, 0}, {0, 0}}},
		{length: 1, wires: 4, want: [][2]int{{0, 0}, {0, 0}, {0, 0}, {0, 1}}},
		{length: 10, wires: 3, want: [][2]int{{0, 3}, {3, 6}, {6, 10}}},
	}
	for _, test := range tests {
		for wire, want := range test.want {
			start, end := ringWireRange(test.length, wire, test.wires)
			if start != want[0] || end != want[1] {
				t.Fatalf("range(%d, %d, %d) = %d, %d, want %d, %d", test.length, wire, test.wires, start, end, want[0], want[1])
			}
		}
	}
}

func TestPrimaryLinksPreservesTwoRankDirections(t *testing.T) {
	left := &nativeLink{}
	right := &nativeLink{}
	links, ringLeft, ringRight, err := primaryLinks(Config{Rank: 0, Size: 2, GroupID: "test", Coordinator: "127.0.0.1:1", Port: 1, Topology: Ring(2)}, map[linkKey]*nativeLink{
		{Peer: 1, Direction: -1, Wire: 0}: left,
		{Peer: 1, Direction: 1, Wire: 0}:  right,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(ringLeft) != 1 || ringLeft[0] != left || len(ringRight) != 1 || ringRight[0] != right {
		t.Fatalf("ring links = left %#v right %#v", ringLeft, ringRight)
	}
	if links[1] != right {
		t.Fatalf("public two-rank link = %p, want right %p", links[1], right)
	}
	backend := &nativeBackend{cfg: Config{Rank: 0, Size: 2}, ring: true, links: links, ringLeft: ringLeft, ringRight: ringRight}
	if got := backend.pointToPointLinks(1, true); len(got) != 1 || got[0] != left {
		t.Fatalf("two-rank send links = %#v, want left", got)
	}
	if got := backend.pointToPointLinks(1, false); len(got) != 1 || got[0] != right {
		t.Fatalf("two-rank recv links = %#v, want right", got)
	}
}

func TestPointToPointWireRange(t *testing.T) {
	want := [][2]int{{0, 4}, {4, 8}, {8, 10}}
	for wire, bounds := range want {
		start, end := pointToPointWireRange(10, wire, len(want))
		if start != bounds[0] || end != bounds[1] {
			t.Fatalf("range(10, %d, 3) = %d, %d, want %d, %d", wire, start, end, bounds[0], bounds[1])
		}
	}
}

func TestRingStageMidChunkCancelAndPoison(t *testing.T) {
	// H5: Concurrent wireSend / wireRecv in driveRingStage must cancel the
	// sibling direction promptly on mid-chunk error and poison the failed link.
	const slotSize = 256
	sendA, peerRecv := newStrictUCTransportPair(0, 1, slotSize)
	recvA, peerSend := newStrictUCTransportPair(0, 1, slotSize)

	// Inject mid-chunk completion error on sendA after 2 sends.
	sendA.injectStatus = 4 // IBV_WC_LOC_PROT_ERR
	sendA.injectAfter = 2

	payload := bytes.Repeat([]byte{0x42}, 8*slotSize)
	dstA := make([]byte, len(payload))
	dstPeer := make([]byte, len(payload))

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	peerErr := make(chan error, 1)
	go func() {
		peerErr <- driveRingStage(ctx, peerSend, peerRecv, payload, dstPeer)
	}()

	err := driveRingStage(ctx, sendA, recvA, payload, dstA)
	if !errors.Is(err, ErrProtocol) {
		t.Fatalf("driveRingStage error = %v, want ErrProtocol", err)
	}
	// Failed send link must be poisoned for subsequent ops.
	if nextErr := wireSend(context.Background(), sendA, payload[:slotSize]); !errors.Is(nextErr, ErrPoisoned) {
		t.Fatalf("post-failure send link error = %v, want ErrPoisoned", nextErr)
	}
	cancel()
	<-peerErr
}

func TestTwoRankRingPairWiresOrdering(t *testing.T) {
	l0a, r0a := &nativeLink{peer: 1}, &nativeLink{peer: 1}
	l0b, r0b := &nativeLink{peer: 1}, &nativeLink{peer: 1}
	l1a, r1a := &nativeLink{peer: 0}, &nativeLink{peer: 0}
	l1b, r1b := &nativeLink{peer: 0}, &nativeLink{peer: 0}

	b0 := &nativeBackend{
		cfg:       Config{Rank: 0, Size: 2},
		ring:      true,
		ringLeft:  []*nativeLink{l0a, l0b},
		ringRight: []*nativeLink{r0a, r0b},
	}
	b1 := &nativeBackend{
		cfg:       Config{Rank: 1, Size: 2},
		ring:      true,
		ringLeft:  []*nativeLink{l1a, l1b},
		ringRight: []*nativeLink{r1a, r1b},
	}
	w0 := b0.twoRankRingWires()
	w1 := b1.twoRankRingWires()
	want0 := []*nativeLink{r0a, r0b, l0a, l0b}
	want1 := []*nativeLink{l1a, l1b, r1a, r1b}
	if len(w0) != len(want0) || len(w1) != len(want1) {
		t.Fatalf("pair wire counts = (%d, %d), want (%d, %d)", len(w0), len(w1), len(want0), len(want1))
	}
	for i := range want0 {
		if w0[i] != want0[i] || w1[i] != want1[i] {
			t.Fatalf("wire %d mismatch: got (%p, %p), want (%p, %p)", i, w0[i], w1[i], want0[i], want1[i])
		}
	}
}
