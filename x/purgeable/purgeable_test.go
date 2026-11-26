//go:build darwin

package purgeable_test

import (
	"bytes"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/tmc/apple/x/purgeable"
)

func TestAllocValidation(t *testing.T) {
	tests := []struct {
		name string
		size int
		opts purgeable.Options
	}{
		{name: "zero size", size: 0},
		{name: "negative size", size: -1},
		{name: "negative group", size: 4096, opts: purgeable.Options{Group: -1}},
		{name: "group too high", size: 4096, opts: purgeable.Options{Group: 8}},
		{name: "invalid behavior", size: 4096, opts: purgeable.Options{Behavior: purgeable.Behavior(99)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			slab, err := purgeable.Alloc(tc.size, tc.opts)
			if err == nil {
				_ = slab.Close()
				t.Fatalf("Alloc(%d, %+v) succeeded, want error", tc.size, tc.opts)
			}
		})
	}
}

func TestSlabLifecycleAndStates(t *testing.T) {
	page := os.Getpagesize()
	reqSize := page + 123
	slab, err := purgeable.Alloc(reqSize, purgeable.Options{Behavior: purgeable.FIFO})
	if err != nil {
		t.Fatalf("Alloc: %v", err)
	}
	defer slab.Close()

	if slab.Len() != reqSize {
		t.Fatalf("Len() = %d, want %d", slab.Len(), reqSize)
	}
	if slab.AllocSize() != 2*page {
		t.Fatalf("AllocSize() = %d, want %d", slab.AllocSize(), 2*page)
	}
	if slab.Addr() == 0 || slab.Addr()%uintptr(page) != 0 {
		t.Fatalf("Addr() = %#x, want non-zero page-aligned address", slab.Addr())
	}

	st, err := slab.State()
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if st != purgeable.NonVolatile {
		t.Fatalf("initial State() = %v, want %v", st, purgeable.NonVolatile)
	}

	pattern := bytes.Repeat([]byte("kv-prefix-slab!"), reqSize/15+1)[:reqSize]
	copy(slab.Bytes(), pattern)

	for _, behavior := range []purgeable.Behavior{purgeable.FIFO, purgeable.LIFO} {
		if err := slab.MarkVolatile(behavior); err != nil {
			t.Fatalf("MarkVolatile(%v): %v", behavior, err)
		}
		st, err := slab.State()
		if err != nil {
			t.Fatalf("State after MarkVolatile(%v): %v", behavior, err)
		}
		if st != purgeable.Volatile && st != purgeable.Empty {
			t.Fatalf("State after MarkVolatile(%v) = %v, want volatile or empty", behavior, st)
		}

		purged, err := slab.MarkNonVolatile()
		if err != nil {
			t.Fatalf("MarkNonVolatile(%v): %v", behavior, err)
		}
		st, err = slab.State()
		if err != nil {
			t.Fatalf("State after MarkNonVolatile: %v", err)
		}
		if st != purgeable.NonVolatile {
			t.Fatalf("State after MarkNonVolatile = %v, want %v", st, purgeable.NonVolatile)
		}
		if !purged && !bytes.Equal(slab.Bytes(), pattern) {
			t.Fatalf("slab contents corrupted after %v round-trip", behavior)
		}
		if purged {
			copy(slab.Bytes(), pattern)
		}
	}

	if err := slab.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := slab.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if slab.Bytes() != nil {
		t.Fatalf("Bytes() after Close != nil")
	}
	if slab.Addr() != 0 {
		t.Fatalf("Addr() after Close = %#x, want 0", slab.Addr())
	}
	if err := slab.MarkVolatile(purgeable.FIFO); !errors.Is(err, purgeable.ErrClosed) {
		t.Fatalf("MarkVolatile after Close = %v, want ErrClosed", err)
	}
	if _, err := slab.MarkNonVolatile(); !errors.Is(err, purgeable.ErrClosed) {
		t.Fatalf("MarkNonVolatile after Close = %v, want ErrClosed", err)
	}
	if err := slab.MarkEmpty(); !errors.Is(err, purgeable.ErrClosed) {
		t.Fatalf("MarkEmpty after Close = %v, want ErrClosed", err)
	}
	if _, err := slab.State(); !errors.Is(err, purgeable.ErrClosed) {
		t.Fatalf("State after Close = %v, want ErrClosed", err)
	}
}

func TestMarkEmptyAndErrPurged(t *testing.T) {
	slab, err := purgeable.Alloc(64<<10, purgeable.Options{
		Behavior: purgeable.FIFO,
		Group:    3,
		Obsolete: true,
		NoAging:  true,
	})
	if err != nil {
		t.Fatalf("Alloc: %v", err)
	}
	defer slab.Close()

	// Dirty every page so the kernel allocates physical backing.
	buf := slab.Bytes()
	for i := range buf {
		buf[i] = 0xA5
	}

	// Transition directly to VM_PURGABLE_EMPTY.
	if err := slab.MarkEmpty(); err != nil {
		t.Fatalf("MarkEmpty: %v", err)
	}
	st, err := slab.State()
	if err != nil {
		t.Fatalf("State after MarkEmpty: %v", err)
	}
	if st != purgeable.Empty {
		t.Fatalf("State after MarkEmpty = %v, want %v", st, purgeable.Empty)
	}

	// Pin must return ErrPurged and leave the slab NonVolatile with zeroed pages.
	if err := slab.Pin(); !errors.Is(err, purgeable.ErrPurged) {
		t.Fatalf("Pin after MarkEmpty = %v, want ErrPurged", err)
	}
	st, err = slab.State()
	if err != nil {
		t.Fatalf("State after Pin: %v", err)
	}
	if st != purgeable.NonVolatile {
		t.Fatalf("State after Pin = %v, want %v", st, purgeable.NonVolatile)
	}
	for i, b := range slab.Bytes() {
		if b != 0 {
			t.Fatalf("byte %d = %#x after purge, want 0", i, b)
		}
	}

	// Repopulate and verify Pin succeeds cleanly on a subsequent Volatile -> NonVolatile cycle.
	copy(slab.Bytes(), "repopulated")
	if err := slab.MarkVolatile(purgeable.LIFO); err != nil {
		t.Fatalf("MarkVolatile: %v", err)
	}
	if err := slab.MarkEmpty(); err != nil {
		t.Fatalf("MarkEmpty from Volatile: %v", err)
	}
	purged, err := slab.MarkNonVolatile()
	if err != nil {
		t.Fatalf("MarkNonVolatile after MarkEmpty: %v", err)
	}
	if !purged {
		t.Fatalf("MarkNonVolatile after MarkEmpty reported purged=false, want true")
	}
}

func TestPoolLifecycleAndPurgedDetection(t *testing.T) {
	pool, err := purgeable.NewPool(purgeable.PoolConfig{
		SlabSize:    64 << 10,
		Capacity:    3,
		Preallocate: true,
		Options:     purgeable.Options{Behavior: purgeable.FIFO, Group: 1},
	})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	st := pool.Stats()
	if st.Total != 3 || st.Idle != 3 || st.InUse != 0 || st.Allocations != 3 {
		t.Fatalf("unexpected preallocated stats: %+v", st)
	}

	slabs := make([]*purgeable.Slab, 0, 3)
	for i := range 3 {
		s, _, err := pool.Acquire()
		if err != nil {
			t.Fatalf("Acquire %d: %v", i, err)
		}
		s.Bytes()[0] = byte(i + 1)
		slabs = append(slabs, s)
	}

	if _, _, err := pool.Acquire(); !errors.Is(err, purgeable.ErrPoolExhausted) {
		t.Fatalf("Acquire at capacity = %v, want ErrPoolExhausted", err)
	}

	for _, s := range slabs {
		if err := pool.Release(s, purgeable.FIFO); err != nil {
			t.Fatalf("Release: %v", err)
		}
	}

	// Mark all idle slabs empty and verify accurate purged-slab detection.
	if err := pool.MarkAllEmpty(); err != nil {
		t.Fatalf("MarkAllEmpty: %v", err)
	}
	for i := range 3 {
		s, purged, err := pool.Acquire()
		if err != nil {
			t.Fatalf("re-Acquire %d: %v", i, err)
		}
		if !purged {
			t.Fatalf("re-Acquire %d: purged=false, want true", i)
		}
		slabs[i] = s
	}

	st = pool.Stats()
	if st.Purged != 3 || st.InUse != 3 || st.Idle != 0 {
		t.Fatalf("stats after MarkAllEmpty re-acquire = %+v, want Purged=3 InUse=3 Idle=0", st)
	}

	if err := pool.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, _, err := pool.Acquire(); !errors.Is(err, purgeable.ErrPoolClosed) {
		t.Fatalf("Acquire after Close = %v, want ErrPoolClosed", err)
	}
}

func TestPoolConcurrent(t *testing.T) {
	pool, err := purgeable.NewPool(purgeable.PoolConfig{
		SlabSize: 32 << 10,
		Capacity: 8,
	})
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	defer pool.Close()

	var wg sync.WaitGroup
	for g := range 4 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 25 {
				s, _, err := pool.Acquire()
				if err != nil {
					t.Errorf("goroutine %d iter %d Acquire: %v", id, i, err)
					return
				}
				s.Bytes()[0] = byte(id)
				if err := pool.Release(s, purgeable.LIFO); err != nil {
					t.Errorf("goroutine %d iter %d Release: %v", id, i, err)
					return
				}
			}
		}(g)
	}
	wg.Wait()

	st := pool.Stats()
	if st.Acquires != 100 || st.InUse != 0 {
		t.Fatalf("unexpected concurrent stats: %+v", st)
	}
}

func BenchmarkSlabTransition(b *testing.B) {
	slab, err := purgeable.Alloc(4<<20, purgeable.Options{Behavior: purgeable.FIFO})
	if err != nil {
		b.Fatalf("Alloc: %v", err)
	}
	defer slab.Close()

	// Fault pages in once.
	buf := slab.Bytes()
	for i := 0; i < len(buf); i += 4096 {
		buf[i] = 1
	}

	b.ResetTimer()
	for b.Loop() {
		if err := slab.MarkVolatile(purgeable.FIFO); err != nil {
			b.Fatal(err)
		}
		if _, err := slab.MarkNonVolatile(); err != nil {
			b.Fatal(err)
		}
	}
}
