//go:build darwin

package mempressure

import (
	"os"
	"runtime/debug"
	"sync"
	"syscall"
	"testing"

	"github.com/tmc/apple/dispatch"
)

func TestSnapshot(t *testing.T) {
	before, err := Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if before.PhysFootprint == 0 || before.ResidentSize == 0 || before.VirtualSize == 0 || before.MaxRSS == 0 {
		t.Fatalf("expected all Snapshot fields > 0, got %+v", before)
	}

	const allocSize = 32 << 20 // 32 MiB
	buf, err := syscall.Mmap(-1, 0, allocSize,
		syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatalf("Mmap: %v", err)
	}
	pageSize := os.Getpagesize()
	for i := 0; i < len(buf); i += pageSize {
		buf[i] = 1
	}

	afterAlloc, err := Snapshot()
	if err != nil {
		_ = syscall.Munmap(buf)
		t.Fatalf("Snapshot after alloc: %v", err)
	}
	delta := int64(afterAlloc.PhysFootprint) - int64(before.PhysFootprint)
	if delta < int64(allocSize/2) {
		_ = syscall.Munmap(buf)
		t.Fatalf("expected PhysFootprint growth >= %d MiB, got %d bytes (%d -> %d)",
			allocSize/(2<<20), delta, before.PhysFootprint, afterAlloc.PhysFootprint)
	}

	if err := syscall.Munmap(buf); err != nil {
		t.Fatalf("Munmap: %v", err)
	}
	afterFree, err := Snapshot()
	if err != nil {
		t.Fatalf("Snapshot after free: %v", err)
	}
	if afterFree.PhysFootprint >= afterAlloc.PhysFootprint {
		t.Fatalf("expected PhysFootprint to drop after Munmap: %d -> %d",
			afterAlloc.PhysFootprint, afterFree.PhysFootprint)
	}
}

func TestLevelString(t *testing.T) {
	tests := []struct {
		level Level
		want  string
	}{
		{Normal, "normal"},
		{Warn, "warn"},
		{Critical, "critical"},
		{Level(99), "level(99)"},
	}
	for _, tt := range tests {
		if got := tt.level.String(); got != tt.want {
			t.Errorf("Level(%d).String() = %q, want %q", tt.level, got, tt.want)
		}
	}
}

func TestLevelFromFlags(t *testing.T) {
	tests := []struct {
		name   string
		flags  dispatch.MemoryPressureFlags
		want   Level
		wantOK bool
	}{
		{"normal", dispatch.MemPressureNormal, Normal, true},
		{"warn", dispatch.MemPressureWarn, Warn, true},
		{"critical", dispatch.MemPressureCritical, Critical, true},
		{"warn+critical", dispatch.MemPressureWarn | dispatch.MemPressureCritical, Critical, true},
		{"normal+warn", dispatch.MemPressureNormal | dispatch.MemPressureWarn, Warn, true},
		{"none", 0, Normal, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := levelFromFlags(tt.flags)
			if got != tt.want || ok != tt.wantOK {
				t.Fatalf("levelFromFlags(%#x) = (%v, %v), want (%v, %v)",
					tt.flags, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestWatcherNotifyAndClose(t *testing.T) {
	var seen []Level
	w := NewWatcher(func(l Level) {
		seen = append(seen, l)
	})
	if got := w.Level(); got != Normal {
		t.Fatalf("initial Level() = %v, want Normal", got)
	}

	w.Notify(Warn)
	w.Notify(Critical)
	w.Notify(Normal)

	want := []Level{Warn, Critical, Normal}
	if len(seen) != len(want) {
		t.Fatalf("seen = %v, want %v", seen, want)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Fatalf("seen[%d] = %v, want %v", i, seen[i], want[i])
		}
	}
	if got := w.Level(); got != Normal {
		t.Fatalf("Level() = %v, want Normal", got)
	}

	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Idempotent second Close.
	if err := w.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	// Notify after Close must be ignored.
	w.Notify(Critical)
	if len(seen) != len(want) {
		t.Fatalf("handler invoked after Close: seen=%v", seen)
	}
}

func TestControllerCoordination(t *testing.T) {
	origLimit := debug.SetMemoryLimit(-1)
	defer debug.SetMemoryLimit(origLimit)

	const baseLimit = int64(512 << 20)
	var reports []Report
	ctrl := NewController(Config{
		BaseLimit:           baseLimit,
		DisableFreeOSMemory: true,
		OnReport: func(rep Report) {
			reports = append(reports, rep)
		},
	})

	if got := ctrl.MemoryLimit(); got != baseLimit {
		t.Fatalf("MemoryLimit() = %d, want %d", got, baseLimit)
	}

	unreg1 := ctrl.Register(func(level Level) uint64 {
		switch level {
		case Warn:
			return 16 << 20
		case Critical:
			return 32 << 20
		default:
			return 0
		}
	})
	ctrl.Register(func(level Level) uint64 {
		if level == Warn || level == Critical {
			return 8 << 20
		}
		return 0
	})

	rep := ctrl.Handle(Warn)
	if rep.FreedBytes != 24<<20 {
		t.Fatalf("WARN FreedBytes = %d, want %d", rep.FreedBytes, 24<<20)
	}
	if rep.OldMemoryLimit != baseLimit || rep.NewMemoryLimit != (baseLimit*3)/4 {
		t.Fatalf("WARN limits = %d -> %d, want %d -> %d",
			rep.OldMemoryLimit, rep.NewMemoryLimit, baseLimit, (baseLimit*3)/4)
	}

	unreg1()
	unreg1() // idempotent

	rep = ctrl.Handle(Critical)
	if rep.FreedBytes != 8<<20 {
		t.Fatalf("CRITICAL FreedBytes = %d, want %d", rep.FreedBytes, 8<<20)
	}
	if rep.NewMemoryLimit != baseLimit/2 {
		t.Fatalf("CRITICAL NewMemoryLimit = %d, want %d", rep.NewMemoryLimit, baseLimit/2)
	}

	rep = ctrl.Handle(Normal)
	if rep.NewMemoryLimit != baseLimit {
		t.Fatalf("NORMAL NewMemoryLimit = %d, want %d", rep.NewMemoryLimit, baseLimit)
	}
	if len(reports) != 3 {
		t.Fatalf("OnReport called %d times, want 3", len(reports))
	}

	if err := ctrl.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if got := debug.SetMemoryLimit(-1); got != origLimit {
		t.Fatalf("Close did not restore original memory limit: got %d, want %d", got, origLimit)
	}
}

func TestControllerUnmanagedLimits(t *testing.T) {
	origLimit := debug.SetMemoryLimit(-1)
	defer debug.SetMemoryLimit(origLimit)

	ctrl := NewController(Config{DisableFreeOSMemory: true})
	defer ctrl.Close()

	var called bool
	ctrl.Register(func(level Level) uint64 {
		called = true
		return 4096
	})

	rep := ctrl.Handle(Warn)
	if !called || rep.FreedBytes != 4096 {
		t.Fatalf("expected callback to run, got called=%v freed=%d", called, rep.FreedBytes)
	}
	if rep.OldMemoryLimit != origLimit || rep.NewMemoryLimit != origLimit {
		t.Fatalf("unmanaged controller altered limit: %d -> %d (orig %d)",
			rep.OldMemoryLimit, rep.NewMemoryLimit, origLimit)
	}
}

func TestWatcherControllerIntegration(t *testing.T) {
	origLimit := debug.SetMemoryLimit(-1)
	defer debug.SetMemoryLimit(origLimit)

	const chunkSize = 16 << 20
	pageSize := os.Getpagesize()

	var mu sync.Mutex
	var chunks [][]byte
	for i := 0; i < 2; i++ {
		b, err := syscall.Mmap(-1, 0, chunkSize,
			syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
		if err != nil {
			t.Fatalf("Mmap %d: %v", i, err)
		}
		for off := 0; off < len(b); off += pageSize {
			b[off] = 1
		}
		chunks = append(chunks, b)
	}
	defer func() {
		mu.Lock()
		defer mu.Unlock()
		for _, b := range chunks {
			_ = syscall.Munmap(b)
		}
	}()

	var lastReport Report
	ctrl := NewController(Config{
		BaseLimit: 512 << 20,
		OnReport: func(rep Report) {
			lastReport = rep
		},
	})
	defer ctrl.Close()

	ctrl.Register(func(level Level) uint64 {
		mu.Lock()
		defer mu.Unlock()
		switch level {
		case Warn:
			if len(chunks) == 0 {
				return 0
			}
			drop := chunks[0]
			chunks = chunks[1:]
			_ = syscall.Munmap(drop)
			return uint64(len(drop))
		case Critical:
			var freed uint64
			for _, b := range chunks {
				freed += uint64(len(b))
				_ = syscall.Munmap(b)
			}
			chunks = nil
			return freed
		default:
			return 0
		}
	})

	w := NewWatcher(func(level Level) {
		ctrl.Handle(level)
	})
	defer w.Close()

	w.Notify(Warn)
	if lastReport.FreedBytes != chunkSize {
		t.Fatalf("WARN FreedBytes = %d, want %d", lastReport.FreedBytes, chunkSize)
	}
	if lastReport.FootprintAfter >= lastReport.FootprintBefore {
		t.Fatalf("WARN did not reduce footprint: %d -> %d",
			lastReport.FootprintBefore, lastReport.FootprintAfter)
	}

	w.Notify(Critical)
	if lastReport.FreedBytes != chunkSize {
		t.Fatalf("CRITICAL FreedBytes = %d, want %d", lastReport.FreedBytes, chunkSize)
	}
	if lastReport.FootprintAfter >= lastReport.FootprintBefore {
		t.Fatalf("CRITICAL did not reduce footprint: %d -> %d",
			lastReport.FootprintBefore, lastReport.FootprintAfter)
	}

	w.Notify(Normal)
	if lastReport.NewMemoryLimit != 512<<20 {
		t.Fatalf("NORMAL limit = %d, want %d", lastReport.NewMemoryLimit, 512<<20)
	}
}
