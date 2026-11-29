//go:build darwin && arm64

package jaccl

import (
	"context"
	"errors"
	"testing"

	"github.com/tmc/apple/rdma"
)

func TestValidateCompletion(t *testing.T) {
	tests := []struct {
		name       string
		completion rdma.IbvWC
		want       error
	}{
		{"send", rdma.IbvWC{WRID: 1, Opcode: rdma.IBV_WC_SEND, Status: rdma.IBV_WC_SUCCESS}, nil},
		{"receive", rdma.IbvWC{WRID: 2, Opcode: rdma.IBV_WC_RECV, Status: rdma.IBV_WC_SUCCESS, ByteLen: 8}, nil},
		{"stale", rdma.IbvWC{WRID: 3, Opcode: rdma.IBV_WC_SEND, Status: rdma.IBV_WC_SUCCESS}, ErrProtocol},
		{"status", rdma.IbvWC{WRID: 1, Opcode: rdma.IBV_WC_SEND, Status: rdma.IBV_WC_LOC_PROT_ERR}, ErrProtocol},
		{"short", rdma.IbvWC{WRID: 2, Opcode: rdma.IBV_WC_RECV, Status: rdma.IBV_WC_SUCCESS, ByteLen: 7}, ErrProtocol},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			wantID, opcode, length := uint64(1), int32(rdma.IBV_WC_SEND), 0
			if test.name == "receive" || test.name == "short" {
				wantID, opcode, length = 2, rdma.IBV_WC_RECV, 8
			}
			err := validateCompletion(test.completion, wantID, opcode, length)
			if !errors.Is(err, test.want) {
				t.Fatalf("validateCompletion error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestNativeMemory(t *testing.T) {
	buffer, err := newNativeMemory(4096)
	if err != nil {
		t.Fatal(err)
	}
	buffer[0] = 1
	buffer[len(buffer)-1] = 2
	if err := releaseNativeMemory(buffer)(); err != nil {
		t.Fatal(err)
	}
}

func TestCompletionFailurePoisonsGroup(t *testing.T) {
	backend := completionFailureBackend{}
	group := &Group{rank: 0, size: 2, backend: backend}
	if err := group.Send(context.Background(), 1, nil); !errors.Is(err, ErrProtocol) {
		t.Fatalf("first send error = %v, want ErrProtocol", err)
	}
	if err := group.Send(context.Background(), 1, nil); !errors.Is(err, ErrPoisoned) {
		t.Fatalf("second send error = %v, want ErrPoisoned", err)
	}
}

func TestCloseNativeLinksDestroysAllQPsBeforeMRsAndCQs(t *testing.T) {
	var events []string
	makeLink := func(name string) *nativeLink {
		var l nativeLink
		l.qpCleanup.add(func() error {
			events = append(events, name+":destroy_qp")
			return nil
		})
		l.resourceCleanup.add(func() error {
			events = append(events, name+":destroy_cq")
			return nil
		})
		l.resourceCleanup.add(func() error {
			events = append(events, name+":dereg_mr")
			return nil
		})
		return &l
	}

	links := map[linkKey]*nativeLink{
		{Peer: 1, Direction: -1, Wire: 0}: makeLink("left"),
		{Peer: 1, Direction: 1, Wire: 0}:  makeLink("right"),
	}
	if err := closeNativeLinks(links); err != nil {
		t.Fatalf("closeNativeLinks: %v", err)
	}
	if len(events) != 6 {
		t.Fatalf("got %d teardown events (%v), want 6", len(events), events)
	}
	// First two events must be destroy_qp for both links before any dereg_mr or destroy_cq.
	if events[0] != "left:destroy_qp" || events[1] != "right:destroy_qp" {
		t.Fatalf("QP teardown order = %v, want both destroy_qp first", events)
	}
	if events[2] != "left:dereg_mr" || events[3] != "left:destroy_cq" ||
		events[4] != "right:dereg_mr" || events[5] != "right:destroy_cq" {
		t.Fatalf("resource teardown order = %v, want dereg_mr then destroy_cq per link after all QPs", events)
	}
}

func TestNativeBackendRingTeardownOrderAndPrimaryDevice(t *testing.T) {
	// Verify 1 ibv_context per physical device + dedicated ibv_pd per link,
	// strict reverse teardown order (QP -> MR -> CQ -> mrCache -> PD -> ctx),
	// and primaryDevice() accepting single physical device while rejecting
	// mixed physical device names.
	var events []string
	dev := &nativeDevice{name: "rdma_en3"}
	dev.cleanup.add(func() error {
		events = append(events, "rdma_en3:close_device")
		return nil
	})
	makeLink := func(tag string, dev *nativeDevice) *nativeLink {
		l := &nativeLink{device: dev}
		l.qpCleanup.add(func() error {
			events = append(events, tag+":destroy_qp")
			return nil
		})
		l.resourceCleanup.add(func() error {
			events = append(events, tag+":destroy_cq")
			return nil
		})
		l.resourceCleanup.add(func() error {
			events = append(events, tag+":dereg_mr")
			return nil
		})
		l.pdCleanup.add(func() error {
			events = append(events, tag+":dealloc_pd")
			return nil
		})
		return l
	}

	leftKey := linkKey{Peer: 1, Direction: -1, Wire: 0}
	rightKey := linkKey{Peer: 1, Direction: 1, Wire: 0}

	cache, err := newMRCache(
		4,
		16<<10,
		func(pd, addr, length uintptr) (mrHandle, error) { return mrHandle{mr: 0x100, lkey: 1}, nil },
		func(mr uintptr) error {
			events = append(events, "mrCache:dereg_mr")
			return nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := cache.Acquire(1, 16<<10, 16<<10); err != nil || !ok {
		t.Fatalf("cache.Acquire: %v %v", ok, err)
	}
	cache.Release(1, 16<<10, 16<<10)

	b := &nativeBackend{
		devices: map[string]*nativeDevice{
			"rdma_en3": dev,
		},
		allLinks: map[linkKey]*nativeLink{
			leftKey:  makeLink("left", dev),
			rightKey: makeLink("right", dev),
		},
		mrCache: cache,
		closed:  make(chan struct{}),
	}

	if got := b.primaryDevice(); got == nil || got.name != "rdma_en3" {
		t.Fatalf("primaryDevice() for rdma_en3 = %+v, want rdma_en3", got)
	}

	// Mixed physical devices must return nil from primaryDevice().
	mixed := &nativeBackend{
		devices: map[string]*nativeDevice{
			"rdma_en3": {name: "rdma_en3"},
			"rdma_en4": {name: "rdma_en4"},
		},
	}
	if got := mixed.primaryDevice(); got != nil {
		t.Fatalf("primaryDevice() for mixed devices = %+v, want nil", got)
	}

	if err := b.close(); err != nil {
		t.Fatalf("b.close(): %v", err)
	}
	want := []string{
		"left:destroy_qp",
		"right:destroy_qp",
		"left:dereg_mr",
		"left:destroy_cq",
		"right:dereg_mr",
		"right:destroy_cq",
		"mrCache:dereg_mr",
		"left:dealloc_pd",
		"right:dealloc_pd",
		"rdma_en3:close_device",
	}
	if len(events) != len(want) {
		t.Fatalf("teardown events = %v (len %d), want %v (len %d)", events, len(events), want, len(want))
	}
	for i := range want {
		if events[i] != want[i] {
			t.Fatalf("teardown event[%d] = %q, want %q\nfull: %v", i, events[i], want[i], events)
		}
	}
}

type completionFailureBackend struct{}

func (completionFailureBackend) beginClose()  {}
func (completionFailureBackend) close() error { return nil }
func (completionFailureBackend) send(context.Context, int, []byte) error {
	return validateCompletion(rdma.IbvWC{WRID: 1, Opcode: rdma.IBV_WC_RECV, Status: rdma.IBV_WC_SUCCESS, ByteLen: 1}, 1, rdma.IBV_WC_RECV, 2)
}
func (completionFailureBackend) recv(context.Context, int, []byte) error { return nil }
func (completionFailureBackend) barrier(context.Context) error           { return nil }
func (completionFailureBackend) allGather(context.Context, []byte, []byte) error {
	return nil
}
func (completionFailureBackend) allReduce(context.Context, []byte, []byte, DType, ReduceOp) error {
	return nil
}
