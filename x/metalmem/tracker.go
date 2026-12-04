//go:build darwin

package metalmem

import "sync"

// Tracker accounts explicit Metal buffer allocations. It does not measure
// driver caches, residency, compression, or other opaque device memory.
//
// The zero Tracker is ready for concurrent use. All methods are nil-receiver
// safe.
type Tracker struct {
	mu      sync.Mutex
	current uint64
	peak    uint64
	live    int64
}

type charge struct {
	once    sync.Once
	tracker *Tracker
	bytes   uint64
}

func (t *Tracker) acquire(bytes uint64) *charge {
	if t == nil || bytes == 0 {
		return nil
	}
	t.mu.Lock()
	t.current += bytes
	if t.current > t.peak {
		t.peak = t.current
	}
	t.live++
	t.mu.Unlock()
	return &charge{tracker: t, bytes: bytes}
}

func (c *charge) release() {
	if c == nil {
		return
	}
	c.once.Do(func() {
		c.tracker.mu.Lock()
		c.tracker.current -= c.bytes
		c.tracker.live--
		c.tracker.mu.Unlock()
	})
}

// AllocatedBytes returns the currently live explicitly allocated bytes.
func (t *Tracker) AllocatedBytes() uint64 {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.current
}

// PeakBytes returns the high-water mark of explicitly allocated bytes since
// creation or the last [Tracker.ResetPeak].
func (t *Tracker) PeakBytes() uint64 {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.peak
}

// LiveAllocations returns the number of currently live explicit allocations.
func (t *Tracker) LiveAllocations() int64 {
	if t == nil {
		return 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.live
}

// Snapshot returns the current and high-water explicit allocation byte counts.
func (t *Tracker) Snapshot() (current, peak uint64) {
	if t == nil {
		return 0, 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.current, t.peak
}

// ResetPeak begins a new high-water interval at the current allocation count.
func (t *Tracker) ResetPeak() {
	if t == nil {
		return
	}
	t.mu.Lock()
	t.peak = t.current
	t.mu.Unlock()
}
