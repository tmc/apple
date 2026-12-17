//go:build darwin

// Code generated from Apple documentation for Dispatch. DO NOT EDIT.

package dispatch

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmc/apple/objc"
)

func waitForSourceContextDeleted(t *testing.T, ctx uintptr) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := sourceWorkMap.Load(ctx); !ok {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("sourceWorkMap still contains entry for context %d", ctx)
}

func TestTimerSource(t *testing.T) {
	var count atomic.Int64
	q := QueueCreate("com.appledocs.dispatch.test.timer")
	s := NewTimerSource(10*time.Millisecond, 0, q, func() {
		count.Add(1)
	})
	defer s.Cancel()
	time.Sleep(100 * time.Millisecond)
	got := count.Load()
	if got < 3 {
		t.Fatalf("timer fired %d times, want >= 3", got)
	}
}

func TestTimerCancel(t *testing.T) {
	var count atomic.Int64
	q := QueueCreate("com.appledocs.dispatch.test.timer-cancel")
	s := NewTimerSource(10*time.Millisecond, 0, q, func() {
		count.Add(1)
	})
	time.Sleep(50 * time.Millisecond)
	s.Cancel()
	// Cancellation is asynchronous: an already-enqueued fire may still run.
	// Let in-flight work drain before snapshotting.
	time.Sleep(50 * time.Millisecond)
	snapshot := count.Load()
	time.Sleep(50 * time.Millisecond)
	if count.Load() != snapshot {
		t.Fatal("timer continued firing after cancel")
	}
}

func TestDataAddSource(t *testing.T) {
	var total atomic.Uint64
	q := QueueCreate("com.appledocs.dispatch.test.data-add")
	s := SourceCreate(SourceTypeDataAdd, 0, 0, q)
	s.SetEventHandler(func() {
		total.Add(uint64(s.GetData()))
	})
	s.Activate()
	s.MergeData(10)
	s.MergeData(20)
	s.MergeData(30)
	time.Sleep(100 * time.Millisecond)
	got := total.Load()
	if got < 30 {
		t.Fatalf("data add total = %d, want >= 30", got)
	}
	s.Cancel()
}

func TestSourceIsCancelled(t *testing.T) {
	q := QueueCreate("com.appledocs.dispatch.test.cancelled")
	s := SourceCreate(SourceTypeDataAdd, 0, 0, q)
	s.SetEventHandler(func() {})
	s.Activate()
	if s.IsCancelled() {
		t.Fatal("source should not be cancelled yet")
	}
	s.Cancel()
	time.Sleep(50 * time.Millisecond)
	if !s.IsCancelled() {
		t.Fatal("source should be cancelled")
	}
}

func TestSourceCancelCleanup(t *testing.T) {
	var cleaned atomic.Bool
	q := QueueCreate("com.appledocs.dispatch.test.cancel-cleanup")
	s := SourceCreate(SourceTypeDataAdd, 0, 0, q)
	s.SetEventHandler(func() {})
	s.SetCancelHandler(func() {
		cleaned.Store(true)
	})
	s.Activate()
	s.Cancel()
	time.Sleep(100 * time.Millisecond)
	if !cleaned.Load() {
		t.Fatal("cancel handler was not called")
	}
}

func TestSourceEventCancelAndRegistrationHandlers(t *testing.T) {
	event := make(chan struct{}, 1)
	cancel := make(chan struct{}, 1)
	registration := make(chan struct{}, 1)
	q := QueueCreate("com.appledocs.dispatch.test.all-source-handlers")
	s := SourceCreate(SourceTypeDataAdd, 0, 0, q)
	s.SetEventHandler(func() { event <- struct{}{} })
	s.SetCancelHandler(func() { cancel <- struct{}{} })
	s.SetRegistrationHandler(func() { registration <- struct{}{} })
	s.Activate()

	select {
	case <-registration:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for registration handler")
	}
	s.MergeData(1)
	select {
	case <-event:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for event handler")
	}
	s.Cancel()
	select {
	case <-cancel:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for cancel handler")
	}
}

func TestSourceBorrowedForeignPreservesOwner(t *testing.T) {
	q := QueueCreate("com.appledocs.dispatch.test.foreign")
	defer q.Release()

	// Keep a Go token live to exercise the case where a foreign context
	// happens to have the same value.
	owner := SourceCreate(SourceTypeDataAdd, 0, 0, q)
	owner.Activate()
	defer func() {
		owner.Cancel()
		waitForSourceContextDeleted(t, owner.context)
		owner.Release()
	}()

	for _, ctx := range []uintptr{0, 1 << 20, owner.context} {
		raw := _dispatch_source_create(uintptr(SourceTypeDataAdd), 0, 0, q.Handle())
		if raw == 0 {
			t.Fatal("dispatch_source_create failed")
		}
		_dispatch_set_context(raw, ctx)
		cancelled := make(chan struct{})
		cancel := objc.NewBlock(func(_ objc.Block) { close(cancelled) })
		_dispatch_source_set_cancel_handler(raw, dispatchPtr(uintptr(cancel)))
		cancel.Release()

		wait := func(ch <-chan struct{}, what string) {
			t.Helper()
			select {
			case <-ch:
			case <-time.After(5 * time.Second):
				t.Errorf("context %#x: missing %s", ctx, what)
			}
		}
		s := SourceFromHandle(raw)
		registered := make(chan struct{})
		event := make(chan struct{}, 1)
		s.SetRegistrationHandler(func() { close(registered) })
		s.SetEventHandler(func() { event <- struct{}{} })
		s.Activate()
		wait(registered, "registration")
		s.MergeData(1)
		wait(event, "event")
		if got := _dispatch_get_context(raw); got != ctx {
			t.Errorf("context changed from %#x to %#x", ctx, got)
		}
		s.Cancel()
		wait(cancelled, "owner cancellation")
		_dispatch_release(raw)
	}
}

func TestSourceBorrowedCancel(t *testing.T) {
	q := QueueCreate("com.appledocs.dispatch.test.borrowed-cancel")
	defer q.Release()
	for _, managed := range []bool{false, true} {
		var owner Source
		if managed {
			owner = SourceCreate(SourceTypeDataAdd, 0, 0, q)
		} else {
			raw := _dispatch_source_create(uintptr(SourceTypeDataAdd), 0, 0, q.Handle())
			owner = Source{source: dispatch_source_t(raw)}
		}
		if owner.Handle() == 0 {
			t.Fatal("dispatch_source_create failed")
		}
		alias := SourceFromHandle(owner.Handle())
		cancelled := make(chan struct{})
		alias.SetCancelHandler(func() { close(cancelled) })
		owner.Activate()
		owner.Cancel()
		select {
		case <-cancelled:
		case <-time.After(5 * time.Second):
			t.Errorf("managed=%t: missing cancellation", managed)
		}
		if managed {
			waitForSourceContextDeleted(t, owner.context)
		}
		owner.Release()
	}
}

func TestSourceCancelDrainsHandlers(t *testing.T) {
	q := QueueCreate("com.appledocs.dispatch.test.source-handler-drain")
	s := SourceCreate(SourceTypeDataAdd, 0, 0, q)
	s.SetEventHandler(func() {})
	if s.context == 0 {
		t.Fatal("expected nonzero source context")
	}
	if _, ok := sourceWorkMap.Load(s.context); !ok {
		t.Fatalf("sourceWorkMap missing entry for context %d after SetEventHandler", s.context)
	}
	s.Activate()
	s.Cancel()
	waitForSourceContextDeleted(t, s.context)
	s.Release()
}

func TestSourceSetEventHandlerReplacesInPlace(t *testing.T) {
	q := QueueCreate("com.appledocs.dispatch.test.source-handler-replace")
	s := SourceCreate(SourceTypeDataAdd, 0, 0, q)
	s.SetEventHandler(func() {})
	firstCtx := s.context
	firstEntry, ok := sourceWorkMap.Load(firstCtx)
	if !ok {
		t.Fatalf("sourceWorkMap missing entry for context %d", firstCtx)
	}
	s.SetEventHandler(func() {})
	if s.context != firstCtx {
		t.Fatalf("source context changed from %d to %d", firstCtx, s.context)
	}
	secondEntry, ok := sourceWorkMap.Load(s.context)
	if !ok || secondEntry != firstEntry {
		t.Fatal("SetEventHandler did not replace handler in place")
	}
	s.Activate()
	s.Cancel()
	waitForSourceContextDeleted(t, s.context)
	s.Release()
}

func TestSourceGetHandleAndMask(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "dispatch-source-*")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	q := QueueCreate("com.appledocs.dispatch.test.handle-mask")
	mask := VnodeWrite | VnodeDelete
	s := SourceCreate(SourceTypeVnode, uintptr(f.Fd()), uintptr(mask), q)
	if got := s.GetHandle(); got != uintptr(f.Fd()) {
		t.Fatalf("GetHandle() = %d, want %d", got, f.Fd())
	}
	if got := s.GetMask(); got != uintptr(mask) {
		t.Fatalf("GetMask() = %#x, want %#x", got, mask)
	}
	s.Cancel()
}

func TestDataReplaceSource(t *testing.T) {
	if SourceTypeDataReplace == 0 {
		t.Skip("dispatch data replace sources unavailable")
	}

	var got atomic.Uint64
	done := make(chan struct{}, 1)
	q := QueueCreate("com.appledocs.dispatch.test.data-replace")
	s := SourceCreate(SourceTypeDataReplace, 0, 0, q)
	s.SetEventHandler(func() {
		got.Store(uint64(s.GetData()))
		select {
		case done <- struct{}{}:
		default:
		}
	})
	s.MergeData(10)
	s.MergeData(20)
	s.Activate()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for data replace source")
	}
	if got.Load() != 20 {
		t.Fatalf("GetData() = %d, want 20", got.Load())
	}
	s.Cancel()
}

func TestReadSource(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	q := QueueCreate("com.appledocs.dispatch.test.read-source")
	done := make(chan uintptr, 1)
	s := NewReadSource(int(r.Fd()), q, func(bytesAvailable uintptr) {
		select {
		case done <- bytesAvailable:
		default:
		}
	})
	defer s.Cancel()
	if _, err := w.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	select {
	case bytesAvailable := <-done:
		if bytesAvailable == 0 {
			t.Fatal("read source reported zero bytes available")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for read source")
	}
}

func TestProcessSource(t *testing.T) {
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()

	q := QueueCreate("com.appledocs.dispatch.test.process-source")
	done := make(chan ProcFlags, 1)
	s := NewProcessSource(cmd.Process.Pid, ProcExit, q, func(events ProcFlags) {
		select {
		case done <- events:
		default:
		}
	})
	defer s.Cancel()
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	select {
	case events := <-done:
		if events&ProcExit == 0 {
			t.Fatalf("process source events = %#x, want %#x", events, ProcExit)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for process source")
	}
}

func TestVnodeSource(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dispatch-vnode.txt")
	if err := os.WriteFile(path, []byte("before"), 0644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	q := QueueCreate("com.appledocs.dispatch.test.vnode-source")
	done := make(chan VnodeFlags, 1)
	s := NewVnodeSource(int(f.Fd()), VnodeWrite, q, func(events VnodeFlags) {
		select {
		case done <- events:
		default:
		}
	})
	defer s.Cancel()
	if err := os.WriteFile(path, []byte("after"), 0644); err != nil {
		t.Fatal(err)
	}
	select {
	case events := <-done:
		if events&VnodeWrite == 0 {
			t.Fatalf("vnode source events = %#x, want %#x", events, VnodeWrite)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for vnode source")
	}
}
