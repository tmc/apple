//go:build darwin

package metalmem

import (
	"sync"
	"testing"

	"github.com/tmc/apple/metal"
)

func TestTracker(t *testing.T) {
	var tracker Tracker
	a := tracker.acquire(10)
	b := a
	tracker.acquire(0).release()

	if got := tracker.AllocatedBytes(); got != 10 {
		t.Fatalf("AllocatedBytes = %d, want 10", got)
	}
	if got := tracker.PeakBytes(); got != 10 {
		t.Fatalf("PeakBytes = %d, want 10", got)
	}
	if got := tracker.LiveAllocations(); got != 1 {
		t.Fatalf("LiveAllocations = %d, want 1", got)
	}
	if current, peak := tracker.Snapshot(); current != 10 || peak != 10 {
		t.Fatalf("Snapshot = %d, %d, want 10, 10", current, peak)
	}

	tracker.ResetPeak()
	c := tracker.acquire(7)
	if got := tracker.LiveAllocations(); got != 2 {
		t.Fatalf("LiveAllocations = %d, want 2", got)
	}
	b.release()
	a.release() // duplicate release must not double-decrement
	c.release()

	if got := tracker.AllocatedBytes(); got != 0 {
		t.Fatalf("AllocatedBytes after release = %d, want 0", got)
	}
	if got := tracker.PeakBytes(); got != 17 {
		t.Fatalf("PeakBytes after release = %d, want 17", got)
	}
	if got := tracker.LiveAllocations(); got != 0 {
		t.Fatalf("LiveAllocations after release = %d, want 0", got)
	}
}

func TestTrackerNilSafety(t *testing.T) {
	var nilTracker *Tracker
	if nilTracker.AllocatedBytes() != 0 || nilTracker.PeakBytes() != 0 || nilTracker.LiveAllocations() != 0 {
		t.Fatal("nil Tracker returned non-zero stats")
	}
	if cur, peak := nilTracker.Snapshot(); cur != 0 || peak != 0 {
		t.Fatalf("nil Tracker Snapshot = %d, %d, want 0, 0", cur, peak)
	}
	nilTracker.ResetPeak()
}

func TestTrackedArenaAccounting(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}

	var tracker Tracker
	a, err := NewTrackedArena(dev, &tracker)
	if err != nil {
		t.Fatal(err)
	}
	s1 := AllocIn[float32](a, 32)           // 128 bytes
	s2 := UploadIn(a, []uint64{1, 2, 3, 4}) // 32 bytes
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	if tracker.AllocatedBytes() != 160 || tracker.PeakBytes() != 160 || tracker.LiveAllocations() != 2 {
		t.Fatalf("stats = (%d, %d, %d), want (160, 160, 2)",
			tracker.AllocatedBytes(), tracker.PeakBytes(), tracker.LiveAllocations())
	}

	// Closing an alias of s1 releases its charge once.
	alias := s1
	_ = alias.Close()
	_ = s1.Close()
	if tracker.AllocatedBytes() != 32 || tracker.LiveAllocations() != 1 {
		t.Fatalf("after closing s1: bytes=%d live=%d, want 32, 1",
			tracker.AllocatedBytes(), tracker.LiveAllocations())
	}

	// Closing the arena releases s2 without double-decrementing s1.
	_ = s2
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if tracker.AllocatedBytes() != 0 || tracker.PeakBytes() != 160 || tracker.LiveAllocations() != 0 {
		t.Fatalf("after Arena.Close: bytes=%d peak=%d live=%d, want 0, 160, 0",
			tracker.AllocatedBytes(), tracker.PeakBytes(), tracker.LiveAllocations())
	}
}

func TestTrackerConcurrent(t *testing.T) {
	var tracker Tracker
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := tracker.acquire(8)
			_ = tracker.AllocatedBytes()
			_ = tracker.LiveAllocations()
			c.release()
		}()
	}
	wg.Wait()
	if tracker.AllocatedBytes() != 0 || tracker.LiveAllocations() != 0 || tracker.PeakBytes() == 0 {
		t.Fatalf("after concurrent runs: bytes=%d live=%d peak=%d",
			tracker.AllocatedBytes(), tracker.LiveAllocations(), tracker.PeakBytes())
	}
}
