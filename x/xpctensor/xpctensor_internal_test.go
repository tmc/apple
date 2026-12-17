//go:build darwin

package xpctensor

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/xpc"
)

func TestClientInFlightClose(t *testing.T) {
	if err := initRaw(); err != nil {
		t.Fatal(err)
	}
	origCreate := fnXPCDictionaryCreateEmpty
	origSend := fnXPCConnectionSendMessageReplySync
	origCancel := fnXPCConnectionCancel
	origRelease := fnXPCRelease
	defer func() {
		fnXPCDictionaryCreateEmpty = origCreate
		fnXPCConnectionSendMessageReplySync = origSend
		fnXPCConnectionCancel = origCancel
		fnXPCRelease = origRelease
	}()

	const token = 123
	var (
		mu         sync.Mutex
		refs       = 1
		cancelled  int
		refsAtSend = -1
	)
	ready, resume := make(chan struct{}), make(chan struct{})
	fnXPCDictionaryCreateEmpty = func() uintptr {
		close(ready)
		<-resume
		return origCreate()
	}
	fnXPCConnectionCancel = func(h uintptr) {
		if h == token {
			mu.Lock()
			cancelled++
			mu.Unlock()
			return
		}
		origCancel(h)
	}
	fnXPCRelease = func(h uintptr) {
		if h == token {
			mu.Lock()
			refs--
			mu.Unlock()
			return
		}
		origRelease(h)
	}
	fnXPCConnectionSendMessageReplySync = func(conn, req uintptr) uintptr {
		mu.Lock()
		refsAtSend = refs
		mu.Unlock()
		return origCreate()
	}

	c := &Client{conn: token}
	done := make(chan error, 1)
	go func() {
		_, err := c.List(context.Background())
		done <- err
	}()
	<-ready
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	close(resume)
	<-done

	mu.Lock()
	defer mu.Unlock()
	if refsAtSend != 1 {
		t.Fatalf("refsAtSend = %d, want 1", refsAtSend)
	}
	if refs != 0 {
		t.Fatalf("final refs = %d, want 0", refs)
	}
	if cancelled != 1 {
		t.Fatalf("cancelled = %d, want 1", cancelled)
	}
}

func TestBrokerLateAcceptAfterClose(t *testing.T) {
	if err := initRaw(); err != nil {
		t.Fatal(err)
	}
	b := &Broker{peers: make(map[uint64]*peerState)}
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	_ = b.acceptSession(xpc.IncomingSessionRequest{})
	b.mu.Lock()
	nPeers := len(b.peers)
	b.mu.Unlock()
	if nPeers != 0 {
		t.Fatalf("peers after late acceptSession = %d, want 0", nPeers)
	}

	origType := fnXPCGetType
	origPID := fnXPCConnectionGetPID
	origRetain := fnXPCRetain
	origCancel := fnXPCConnectionCancel
	origRelease := fnXPCRelease
	origSetHandler := fnXPCConnectionSetEventHandler
	origActivate := fnXPCConnectionActivate
	defer func() {
		fnXPCGetType = origType
		fnXPCConnectionGetPID = origPID
		fnXPCRetain = origRetain
		fnXPCConnectionCancel = origCancel
		fnXPCRelease = origRelease
		fnXPCConnectionSetEventHandler = origSetHandler
		fnXPCConnectionActivate = origActivate
	}()

	var cancelled, released, activated int
	fnXPCGetType = func(uintptr) uintptr { return xpcTypeConnection }
	fnXPCConnectionGetPID = func(uintptr) int32 { return 42 }
	fnXPCRetain = func(h uintptr) uintptr { return h }
	fnXPCConnectionCancel = func(uintptr) { cancelled++ }
	fnXPCRelease = func(uintptr) { released++ }
	fnXPCConnectionSetEventHandler = func(uintptr, unsafe.Pointer) {}
	fnXPCConnectionActivate = func(uintptr) { activated++ }

	b.handleListenerEvent(1)
	b.mu.Lock()
	nPeers = len(b.peers)
	b.mu.Unlock()
	if nPeers != 0 {
		t.Fatalf("peers after late handleListenerEvent = %d, want 0", nPeers)
	}
	if activated != 0 {
		t.Fatalf("activated = %d, want 0", activated)
	}
	if cancelled != 1 || released != 1 {
		t.Fatalf("cancelled=%d released=%d, want 1, 1", cancelled, released)
	}
}

func TestBrokerDefaultQueueFinalizesOnCreateError(t *testing.T) {
	if err := initRaw(); err != nil {
		t.Fatal(err)
	}
	var setContext func(uintptr, uintptr)
	var setFinalizer func(uintptr, unsafe.Pointer)
	purego.RegisterLibFunc(&setContext, purego.RTLD_DEFAULT, "dispatch_set_context")
	purego.RegisterLibFunc(&setFinalizer, purego.RTLD_DEFAULT, "dispatch_set_finalizer_f")

	var finalized atomic.Int32
	finCB := purego.NewCallback(func(uintptr) {
		finalized.Add(1)
	})
	finPtr := *(*unsafe.Pointer)(unsafe.Pointer(&finCB))

	origCreate := fnXPCConnectionCreate
	defer func() { fnXPCConnectionCreate = origCreate }()
	fnXPCConnectionCreate = func(_ uintptr, q uintptr) uintptr {
		if q != 0 {
			setContext(q, 1)
			setFinalizer(q, finPtr)
		}
		return 0
	}

	const trials = 8
	for i := 0; i < trials; i++ {
		if _, err := NewBroker(BrokerOptions{}); err == nil {
			t.Fatalf("trial %d: NewBroker succeeded unexpectedly", i)
		}
	}

	deadline := time.Now().Add(2 * time.Second)
	for finalized.Load() < trials && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if got := finalized.Load(); got != trials {
		t.Fatalf("finalized default broker queues = %d, want %d", got, trials)
	}
}
