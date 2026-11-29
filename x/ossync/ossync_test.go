//go:build darwin

package ossync_test

import (
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/tmc/apple/x/ossync"
)

func TestWaitWakeUint32(t *testing.T) {
	t.Run("mismatch-returns-immediately", func(t *testing.T) {
		var v uint32 = 7
		if err := ossync.WaitUint32(&v, 0, ossync.Local); err != nil {
			t.Fatalf("WaitUint32 mismatch: %v", err)
		}
	})

	t.Run("wake-one", func(t *testing.T) {
		var v uint32
		done := make(chan error, 1)
		go func() {
			for atomic.LoadUint32(&v) == 0 {
				err := ossync.WaitUint32(&v, 0, ossync.Local)
				if err != nil && !errors.Is(err, ossync.ErrInterrupted) {
					done <- err
					return
				}
			}
			done <- nil
		}()

		time.Sleep(5 * time.Millisecond)
		atomic.StoreUint32(&v, 1)
		if err := ossync.WakeOne(&v, ossync.Local); err != nil {
			t.Fatalf("WakeOne: %v", err)
		}

		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("waiter error: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("waiter did not wake")
		}
	})

	t.Run("wake-all", func(t *testing.T) {
		const waiters = 4
		var v uint32
		var wg sync.WaitGroup
		errs := make(chan error, waiters)

		for range waiters {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for atomic.LoadUint32(&v) == 0 {
					err := ossync.WaitUint32(&v, 0, ossync.Local)
					if err != nil && !errors.Is(err, ossync.ErrInterrupted) {
						errs <- err
						return
					}
				}
			}()
		}

		time.Sleep(10 * time.Millisecond)
		atomic.StoreUint32(&v, 1)
		if err := ossync.WakeAll(&v, ossync.Local); err != nil {
			t.Fatalf("WakeAll: %v", err)
		}

		finished := make(chan struct{})
		go func() {
			wg.Wait()
			close(finished)
		}()

		select {
		case <-finished:
		case <-time.After(2 * time.Second):
			t.Fatal("not all waiters woke")
		}
		close(errs)
		for err := range errs {
			t.Fatalf("waiter error: %v", err)
		}
	})

	t.Run("wake-no-waiters-is-nil", func(t *testing.T) {
		var v uint32
		if err := ossync.WakeOne(&v, ossync.Local); err != nil {
			t.Fatalf("WakeOne with no waiters: %v", err)
		}
		if err := ossync.WakeAll(&v, ossync.Local); err != nil {
			t.Fatalf("WakeAll with no waiters: %v", err)
		}
	})
}

func TestWaitWakeUint64(t *testing.T) {
	var v uint64 = 1 << 40
	done := make(chan error, 1)

	go func() {
		for atomic.LoadUint64(&v) == (1 << 40) {
			err := ossync.WaitUint64(&v, 1<<40, ossync.Local)
			if err != nil && !errors.Is(err, ossync.ErrInterrupted) {
				done <- err
				return
			}
		}
		done <- nil
	}()

	time.Sleep(5 * time.Millisecond)
	atomic.StoreUint64(&v, (1<<40)|1)
	if err := ossync.WakeOne(&v, ossync.Local); err != nil {
		t.Fatalf("WakeOne(uint64): %v", err)
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("WaitUint64 error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("WaitUint64 did not wake")
	}
}

func TestWaitTimeout(t *testing.T) {
	var v uint32
	start := time.Now()
	err := ossync.WaitTimeout(&v, 0, 15*time.Millisecond, ossync.Local)
	elapsed := time.Since(start)

	if !errors.Is(err, ossync.ErrTimeout) {
		t.Fatalf("WaitTimeout err = %v, want ErrTimeout", err)
	}
	if !errors.Is(err, syscall.ETIMEDOUT) {
		t.Fatalf("WaitTimeout err = %v, want wrapped syscall.ETIMEDOUT", err)
	}
	if elapsed < 10*time.Millisecond {
		t.Fatalf("WaitTimeout returned too early: %v", elapsed)
	}

	if err := ossync.WaitTimeout(&v, 0, 0, ossync.Local); !errors.Is(err, ossync.ErrInvalid) {
		t.Fatalf("WaitTimeout(0) = %v, want ErrInvalid", err)
	}
	if err := ossync.WaitTimeout(&v, 0, -time.Millisecond, ossync.Local); !errors.Is(err, ossync.ErrInvalid) {
		t.Fatalf("WaitTimeout(-1ms) = %v, want ErrInvalid", err)
	}
}

func TestValidateErrors(t *testing.T) {
	if err := ossync.WaitUint32(nil, 0, ossync.Local); !errors.Is(err, ossync.ErrInvalid) {
		t.Fatalf("WaitUint32(nil) = %v, want ErrInvalid", err)
	}
	if err := ossync.WaitUint64(nil, 0, ossync.Local); !errors.Is(err, ossync.ErrInvalid) {
		t.Fatalf("WaitUint64(nil) = %v, want ErrInvalid", err)
	}
	var v uint32
	if err := ossync.WaitUint32(&v, 0, ossync.Flags(99)); !errors.Is(err, ossync.ErrInvalid) {
		t.Fatalf("WaitUint32(bad flags) = %v, want ErrInvalid", err)
	}
	var raw [8]byte
	misaligned := (*uint32)(unsafe.Pointer(&raw[1]))
	if err := ossync.WaitUint32(misaligned, 0, ossync.Local); !errors.Is(err, ossync.ErrInvalid) {
		t.Fatalf("WaitUint32(misaligned) = %v, want ErrInvalid", err)
	}
}

func TestUnfairLock(t *testing.T) {
	var mu ossync.UnfairLock

	if !mu.TryLock() {
		t.Fatal("TryLock on unlocked lock returned false")
	}
	// Verify contention from another goroutine.
	contended := make(chan bool, 1)
	go func() {
		contended <- mu.TryLock()
	}()
	if <-contended {
		t.Fatal("TryLock succeeded while held by another goroutine")
	}
	mu.Unlock()

	mu.LockAdaptive()
	mu.Unlock()

	const (
		goroutines = 8
		iters      = 5000
	)
	var counter int
	var wg sync.WaitGroup
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range iters {
				mu.Lock()
				counter++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if counter != goroutines*iters {
		t.Fatalf("counter = %d, want %d", counter, goroutines*iters)
	}
}

func TestRingInProcess(t *testing.T) {
	const (
		capacity = 16
		slotSize = 8
		count    = 4096
	)
	buf := make([]byte, ossync.RingSize(capacity, slotSize))
	prod, err := ossync.InitRing(buf, capacity, slotSize, ossync.Local)
	if err != nil {
		t.Fatalf("InitRing: %v", err)
	}
	cons, err := ossync.OpenRing(buf)
	if err != nil {
		t.Fatalf("OpenRing: %v", err)
	}

	// Empty ring timeout must classify as ErrTimeout / ETIMEDOUT.
	var tmp [slotSize]byte
	if err := cons.PopTimeout(tmp[:], 10*time.Millisecond); !errors.Is(err, ossync.ErrTimeout) || !errors.Is(err, syscall.ETIMEDOUT) {
		t.Fatalf("PopTimeout on empty ring = %v, want ErrTimeout/ETIMEDOUT", err)
	}

	errCh := make(chan error, 1)
	go func() {
		var dst [slotSize]byte
		for i := range uint64(count) {
			if err := cons.Pop(dst[:]); err != nil {
				errCh <- err
				return
			}
			if got := binary.LittleEndian.Uint64(dst[:]); got != i {
				errCh <- errors.New("sequence mismatch")
				return
			}
		}
		errCh <- nil
	}()

	var src [slotSize]byte
	for i := range uint64(count) {
		binary.LittleEndian.PutUint64(src[:], i)
		if err := prod.Push(src[:]); err != nil {
			t.Fatalf("Push(%d): %v", i, err)
		}
	}

	if err := <-errCh; err != nil {
		t.Fatalf("consumer error: %v", err)
	}

	// Fill ring and verify PushTimeout returns ErrTimeout/ETIMEDOUT.
	for i := range capacity {
		binary.LittleEndian.PutUint64(src[:], uint64(i))
		ok, err := prod.TryPush(src[:])
		if err != nil || !ok {
			t.Fatalf("TryPush(%d) = (%v, %v)", i, ok, err)
		}
	}
	if err := prod.PushTimeout(src[:], 10*time.Millisecond); !errors.Is(err, ossync.ErrTimeout) || !errors.Is(err, syscall.ETIMEDOUT) {
		t.Fatalf("PushTimeout on full ring = %v, want ErrTimeout/ETIMEDOUT", err)
	}
}

func TestRingCrossProcess(t *testing.T) {
	if path := os.Getenv("OSSYNC_TEST_SHM_PATH"); path != "" {
		runCrossProcessConsumer(t, path)
		return
	}

	const (
		capacity = 64
		slotSize = 8
		count    = 1000
	)
	size := ossync.RingSize(capacity, slotSize)
	shmPath := filepath.Join(t.TempDir(), "ring.shm")

	f, err := os.OpenFile(shmPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o600)
	if err != nil {
		t.Fatalf("create shm file: %v", err)
	}
	defer f.Close()
	if err := f.Truncate(int64(size)); err != nil {
		t.Fatalf("truncate shm file: %v", err)
	}

	data, err := syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		t.Fatalf("mmap: %v", err)
	}
	defer syscall.Munmap(data)

	prod, err := ossync.InitRing(data, capacity, slotSize, ossync.Shared)
	if err != nil {
		t.Fatalf("InitRing(Shared): %v", err)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestRingCrossProcess$")
	cmd.Env = append(os.Environ(), "OSSYNC_TEST_SHM_PATH="+shmPath)
	outCh := make(chan []byte, 1)
	errCh := make(chan error, 1)
	go func() {
		out, err := cmd.CombinedOutput()
		outCh <- out
		errCh <- err
	}()

	var src [slotSize]byte
	for i := range uint64(count) {
		binary.LittleEndian.PutUint64(src[:], i)
		if err := prod.PushTimeout(src[:], 5*time.Second); err != nil {
			t.Fatalf("PushTimeout(%d): %v", i, err)
		}
	}

	if err := <-errCh; err != nil {
		t.Fatalf("helper failed: %v\n%s", err, string(<-outCh))
	}
}

func runCrossProcessConsumer(t *testing.T, shmPath string) {
	t.Helper()
	f, err := os.OpenFile(shmPath, os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("open shm: %v", err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		t.Fatalf("stat shm: %v", err)
	}
	data, err := syscall.Mmap(int(f.Fd()), 0, int(info.Size()), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		t.Fatalf("mmap: %v", err)
	}
	defer syscall.Munmap(data)

	cons, err := ossync.OpenRing(data)
	if err != nil {
		t.Fatalf("OpenRing: %v", err)
	}

	var dst [8]byte
	for i := range uint64(1000) {
		if err := cons.PopTimeout(dst[:], 5*time.Second); err != nil {
			t.Fatalf("PopTimeout(%d): %v", i, err)
		}
		if got := binary.LittleEndian.Uint64(dst[:]); got != i {
			t.Fatalf("slot %d = %d, want %d", i, got, i)
		}
	}
}

func BenchmarkWakeLatency(b *testing.B) {
	var ping, pong uint32
	done := make(chan struct{})
	go func() {
		defer close(done)
		var expect uint32
		for {
			for atomic.LoadUint32(&ping) == expect {
				_ = ossync.WaitUint32(&ping, expect, ossync.Local)
			}
			cur := atomic.LoadUint32(&ping)
			if cur == ^uint32(0) {
				return
			}
			expect = cur
			atomic.StoreUint32(&pong, cur)
			_ = ossync.WakeOne(&pong, ossync.Local)
		}
	}()

	b.ResetTimer()
	for i := 1; i <= b.N; i++ {
		v := uint32(i)
		atomic.StoreUint32(&ping, v)
		_ = ossync.WakeOne(&ping, ossync.Local)
		for atomic.LoadUint32(&pong) != v {
			_ = ossync.WaitUint32(&pong, v-1, ossync.Local)
		}
	}
	b.StopTimer()
	atomic.StoreUint32(&ping, ^uint32(0))
	_ = ossync.WakeOne(&ping, ossync.Local)
	<-done
}
